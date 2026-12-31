package p227

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p226"
	"sync/atomic"
	p "unsafe"
)

func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, e, o, q, r, s, t, w, f, x, y, z, A, C, D i
	var E, F, G, H, J, g, h, j, K, c, L, N, O, P, Q, R i
	var S, k, T, l, V, W, X, d i
	_, _, _, _, _ = C, F, H, R, W
	n = m.G0
	b = n - 800
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 41, 1))))
	if o&1 != 0 {
		g = e
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = q
	if 32 < u(l2) {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+596, l1, l2)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 592, 4))) = l2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 492, 4)))
	s = Fn9558(m, r)
	a = m.M
	if base.B2i32(s == 0) == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+2264))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	f = Fn3458(m, w, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if f == 0 {
		goto f
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(788), 4))), base.Ui32(i(1))))
	z = *I(p.Add(a, v(u(l0))+2264))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 492, 4)))
	C = Fn9562(m, A)
	a = m.M
	if y < 1 {
		goto a
	}
	d = f
b:
	m.G0 = b + 800
	return d
a:
	d = 0
	goto b
d:
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	if j == h {
		d = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 1
	K = *I(p.Add(a, v(u(l0))+32))
	c = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, K, l1, l2, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if c == 0 {
		d = c
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 656, 4)))
	if N == 0 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+8))
	if O != 0 {
		goto a
	}
	Fn456(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto a
f:
	D = *I(p.Add(a, v(u(l0))+2264))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 492, 4)))
	F = Fn9562(m, E)
	a = m.M
	G = *I(p.Add(a, v(u(l0))+2264))
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, G, i(92), 4))), base.Ui32(i(1))))
	J = *I(p.Add(a, v(u(l0))+2264))
	g = J
	goto d
c:
	return 0
g:
	Q = *I(p.Add(a, v(u(l0))+2264))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Q, i(108), 4))), base.Ui32(i(1))))
	S = *I(p.Add(a, v(u(b))+8))
	if S == 0 {
		goto h
	}
	k = 1
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(788), 4))), base.Ui32(k)))
	if T < k {
		goto a
	}
h:
	l = *I(p.Add(a, v(u(l0))+2264))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 41, 1))))
	if V&2 != 0 {
		d = c
		goto b
	}
	W = Fn462(m, l, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	d = c
	goto b
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, e, o, q, r, s, t, w, g, x, y, z, A, c, j i
	var b, B, l, C, D, E, F, G, H, J, K, L, d, N, O, P i
	var Q, R, S, f i
	_, _, _ = w, H, O
	h = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	o = Fn4030(m, 17636732, 461)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		f = h
		goto b
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17636736, 4)))
	if s == r {
		f = h
		goto b
	}
	t = *I(p.Add(a, k[0]))
	w = Fn9546(m, t+36)
	a = m.M
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(17636720), i(0), 4)))))
	if g != 0 {
		goto e
	}
	x = Fn4780(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	j = 0
	if c == j {
		d = j
		goto c
	}
	b = Fn3731(m, 24, 530052, 358)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		d = 0
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	l = Fn3747(m, l1, 530052, 362)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = l
	if l == 0 {
		goto d
	}
	D = Fn4792(m, c, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(17636720), i(0), 4))), u(F))
	G = *I(p.Add(a, k[0]))
	H = Fn9550(m, G+36)
	a = m.M
	J = *I(p.Add(a, k[0]))
	Fn4018(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn4778(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = b
b:
	m.G0 = e + 16
	return f
a:
	return 0
e:
	z = Fn4777(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto f
c:
	N = *I(p.Add(a, k[0]))
	O = Fn9550(m, N+36)
	a = m.M
	if d == 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn3734(m, P, 530052, 381)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3734(m, d, 530052, 382)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	Fn4778(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	goto b
d:
	d = b
	goto c
}
func Fn1839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, e, w, f, x, d, y, z, A, g i
	var B, C, D, E, h, F, G, H, J, K, L, j, N, O, P, k i
	var l, Q, R, c i
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	base.MemoryCopy(m, b+20, o, i(60))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	q = Fn1835(m, b+12, b+8, b+20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527305, 171, 429488)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 142, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	f = b + 20
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, v(u(f))+24)) = x | 1
	d = Fn1888(m, b+20, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < d {
		goto d
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 527305, 186, 429488)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 524304, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(b))+12))
	k = C
e:
	l = 0
	if k != 16 {
		c = l
		goto b
	}
	Q = *I(p.Add(a, v(u(b))+8))
	Fn1071(m, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = l
		goto b
	}
a:
	return 0
d:
	D = Fn4136(m, 408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, v(u(b))+8))
	G = *I(p.Add(a, v(u(b))+16))
	H = Fn1089(m, l0, D, 0, h, F, G, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 527305, 192, 429488)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 524301, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+16))
	Fn3736(m, O, d, 527305, 193)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = h
	goto e
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var w, b, e, g, h, l, n, x, o, y, c, z, A, C, D, E i
	var F, G, H, I, J, K, L, N, O, P, q, Q, r, R, S, s i
	var f, t, d i
	var T j
	w = m.G0
	b = w - 704
	m.G0 = b
	e = 56
d:
	g = 0
	if e < g {
		d = g
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e+57)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[1]))), 0, 1))))
	if u(l) < u(h) {
		d = g
		goto b
	}
	if u(l) <= u(h) {
		e = e + -1
		goto d
	}
	n = Fn2234(m, b+448, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != -1 {
		d = n
		goto b
	}
	o = Fn2234(m, b+192, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != -1 {
		d = o
		goto b
	}
	c = Fn2607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	A = Fn2249(m, l0, c, l5, l6, l7, l8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	D = Fn2615(m, c, l1, 57)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	F = Fn2615(m, c, l2, 57)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	H = Fn2615(m, c, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	J = Fn2618(m, c, b, 114)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
c:
	Fn2608(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 704
	return d
a:
	return 0
e:
	Fn2608(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2217(m, b+128, b, 114)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn3737(m, b, 114)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = b + 128
	Fn2211(m, q, 9451696, q, 0)
	a = m.M
	Fn2217(m, b, l1+57, 57)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = b + 448
	Fn2238(m, r, b, r, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = m.G0
	s = 128
	f = S - s
	m.G0 = f
	t = f + 64
	Fn2196(m, t, b+512, b+192)
	a = m.M
	Fn2196(m, f, b+256, b+448)
	a = m.M
	T = Fn2206(m, t, f)
	a = m.M
	m.G0 = f + s
	d = base.I32_wrap_i64(T)
	goto b
}
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, y, z, A, n, o, C, D, E, d, h, F, G, H, e, c i
	var J, K, L, b, q, f, r, N, g, j, O, k, P, s, t, Q i
	var w, R, x i
	l = Fn3147(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if l < 1 {
		b = l
		goto a
	}
	if l0 != 1 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if z == 0 {
		goto g
	}
	return 0
e:
	q = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = q
	f = e
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if r == 0 {
		x = q
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	g = N
	j = r
j:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	k = Fn3556(m, O)
	a = m.M
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = Fn3556(m, P)
	a = m.M
	if k != s {
		w = s
		goto k
	}
	t = 1
	Q = i(*B(p.Add(a, u(g))))
	if Q != 0 {
		g = g + t
		j = j + t
		goto j
	}
	w = k
k:
	if k-w != 0 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(l2))+20)) = R
	x = 1
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 0
	return x
a:
	return b
b:
	return 0
d:
	o = Fn3147(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if o < 1 {
		b = o
		goto a
	}
	if l0 != 1 {
		goto m
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if D == 2 {
		goto f
	}
	e = l3
c:
	c = Fn3145(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if c < 1 {
		b = c
		goto a
	}
	if l0 == 7 {
		goto n
	}
	if l0 != 2 {
		b = c
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if K != 1 {
		b = c
		goto a
	}
	goto e
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if A != -2 {
		n = 2
		goto o
	}
	*I(p.Add(a, v(u(l2))+20)) = 50
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = l2 + 40
	n = 1
o:
	*I(p.Add(a, v(u(l2))+4)) = n
	goto d
f:
	d = l3
p:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if h != 0 {
		goto q
	}
	return -2
m:
	if l0 != 8 {
		e = l3
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if E != 1 {
		e = l3
		goto c
	}
	goto f
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = h
	H = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, v(u(l2))+20)) = H
	e = d
	goto c
q:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if F == G {
		goto r
	}
	d = d + 8
	goto p
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	switch L + -1 {
	case 0:
	case 1:
		goto e
	default:
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = -2
	b = c
	goto a
l:
	f = f + 8
	goto h
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, n, o, q, h, r, s, t, w, x, d, y, z, j, A, B i
	var e, C, f, b, D, k, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, l, c i
	g = Fn3147(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g < 1 {
		c = g
		goto b
	}
	if l0 == 8 {
		goto e
	}
	if l0 != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	switch o + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
c:
	b = Fn3145(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b < 1 {
		c = b
		goto b
	}
	if l0 == 7 {
		goto h
	}
	if l0 != 2 {
		c = b
		goto b
	}
	k = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if E != k {
		c = b
		goto b
	}
	F = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	J = m.T0[l4].(func(*base.Module, i, i) i)(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = J
	l = k
i:
	*I(p.Add(a, v(u(l2))+20)) = l
	c = b
b:
	return c
a:
	return 0
d:
	*I(p.Add(a, v(u(l2))+20)) = f
	goto c
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if z != 1 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if j != 0 {
		goto j
	}
	e = 9359917
k:
	*I(p.Add(a, v(u(l2))+24)) = e
	C = Fn9478(m, e)
	a = m.M
	f = C
	goto d
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if h != 0 {
		goto l
	}
	r = *I(p.Add(a, v(u(l2))+20))
	s = Fn4140(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
m:
	*I(p.Add(a, v(u(l2))+24)) = d
	y = Fn9478(m, d)
	a = m.M
	f = y
	goto d
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = q
	*I(p.Add(a, v(u(l2))+24)) = l2 + 40
	f = 50
	goto d
l:
	w = m.T0[l3].(func(*base.Module, i) i)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto m
j:
	A = m.T0[l3].(func(*base.Module, i) i)(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto k
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if N != 2 {
		c = b
		goto b
	}
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	R = m.T0[l4].(func(*base.Module, i, i) i)(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+24)) = R
	l = 0
	goto i
}
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, G, e, H, l, J, s, f, t, g, K, w, L, N, O i
	var P, x, n, o, c, Q, y, h, R, S, T, z, A, q, U, j i
	var B, k, V, C, W, X, Y, D, Z, E, F, aa, ab, ac, d i
	r = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l0 != 0 {
		goto c
	}
	e = 0
d:
	if b == 0 {
		d = r
		goto a
	}
	if e == 0 {
		d = r
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = H & -16
	l = b + 32
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = J - s
	t = s
e:
	if f < 1 {
		goto f
	}
	g = Fn1274(m, e, l+t, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 < g {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = L
	N = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, v(u(w))+28))
	*I(p.Add(a, v(u(l0))+28)) = N | O&15
	return g
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = G
	goto d
a:
	return d
f:
	n = 0
	if l1 == n {
		d = n
		goto a
	}
	if l2 < 1 {
		d = n
		goto a
	}
	o = l1
	c = l2
h:
	*I(p.Add(a, v(u(b))+4)) = 0
	if c < 1 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	y = 4096
	if u(c) < u(y) {
		goto j
	}
	h = y
k:
	R = Fn2724(m, Q, l, b, o, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto l
	}
	T = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = T & -16
	z = 0
	*I(p.Add(a, v(u(b))+16)) = z
	return z
g:
	P = *I(p.Add(a, v(u(b))+4))
	x = P + g
	*I(p.Add(a, v(u(b))+4)) = x
	f = f - g
	t = x
	goto e
b:
	return 0
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = aa
	ab = *I(p.Add(a, v(u(l0))+28))
	ac = *I(p.Add(a, v(u(F))+28))
	*I(p.Add(a, v(u(l0))+28)) = ab | ac&15
	d = l2
	goto a
l:
	A = 0
	*I(p.Add(a, v(u(b))+4)) = A
	q = c - h
	U = *I(p.Add(a, u(b)))
	j = U
	B = A
m:
	if j < 1 {
		goto n
	}
	k = Fn1274(m, e, l+B, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 0 < k {
		goto o
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = W
	X = *I(p.Add(a, v(u(l0))+28))
	Y = *I(p.Add(a, v(u(C))+28))
	*I(p.Add(a, v(u(l0))+28)) = X | Y&15
	if l2 == q {
		goto p
	}
	D = l2 - q
q:
	return D
j:
	h = c
	goto k
n:
	*I(p.Add(a, u(b))) = 0
	o = o + h
	c = q
	goto h
o:
	Z = *I(p.Add(a, v(u(b))+4))
	E = Z + k
	*I(p.Add(a, v(u(b))+4)) = E
	j = j - k
	B = E
	goto m
p:
	D = k
	goto q
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, f, y, z, A, n, B, g, b, C, D, E, d, c, F i
	var o, h, G, H, J, e, q, K, L, N, j, r, O, P, Q, s i
	var R, S, k, T, U, V, t, W, l, X i
	_ = D
	if l2 == 1 {
		goto e
	}
	w = Fn4930(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
e:
	f = Fn1313(m, l1, 238545)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 529670, 248, 38387)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 11, 524320, n, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
f:
	g = 0
	b = Fn4928(m, f, g, g, 9359917, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1260(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	d = 0
	c = g
h:
	if b != 0 {
		goto i
	}
	o = -1
j:
	if o <= c {
		goto k
	}
	h = 0
	if b == h {
		e = h
		goto b
	}
	if c < 0 {
		e = h
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if G <= c {
		e = 0
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+c<<2)), 0, 4)))
	e = J
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q == 0 {
		j = d
		goto l
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	L = Fn5401(m, K, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	j = d + 1
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if r == 0 {
		s = j
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = Fn5404(m, O, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	s = j + 1
m:
	d = s
	c = c + 1
	goto h
c:
	Fn4796(m, b, 1410)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return l
d:
	l = 0
	goto c
g:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 529670, 254, 38387)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 11, 524297, t, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
k:
	if d != 0 {
		l = d
		goto c
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 529670, 275, 38387)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 11, 136, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = k
	goto c
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = F
	goto j
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, f, c, s, b, t, l, h, w, x, y, d, z, e, n, o i
	var A, q, B, C, D, E, F, G, H, j, J, K, L, N, O, P i
	var Q, R, S, T, k, U, g i
	r = m.G0
	f = r - 16
	m.G0 = f
	c = Fn1156(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	b = 0
f:
	if l2 != 0 {
		goto g
	}
	l = -1
h:
	if b < l {
		goto i
	}
	g = c
b:
	m.G0 = f + 16
	return g
e:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 522047, 65, 898741)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 34, 524301, k, k)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		g = k
		goto b
	}
a:
	return 0
j:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 522047, 82, 898741)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = P
	Fn2574(m, 34, 111, 202486, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn1157(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	goto b
i:
	h = 0
	if l2 == h {
		d = h
		goto c
	}
	if b < 0 {
		d = h
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if w <= b {
		d = 0
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b<<2)), 0, 4)))
	d = y
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	e = z
k:
	n = e + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	B = Fn9471(m, A, q)
	a = m.M
	if B == 0 {
		goto l
	}
	C = Fn9471(m, o, q)
	a = m.M
	if C != 0 {
		goto m
	}
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = Fn1102(m, c, D, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 522047, 74, 898741)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 34, 524301, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn1157(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = j
	goto b
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = t
	goto h
d:
	goto j
n:
	L = *I(p.Add(a, u(n)))
	if L != 0 {
		b = b + 1
		goto f
	}
	goto d
m:
	e = e + 12
	goto k
}
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, w, n, x, y, c, z, o, A, B, g, C, D, E, d i
	var F, G, h, H, j, J, e, q, r, s, f, k, K, L, l, N i
	var O, P, Q, R, S, T i
	_, _, _, _, _ = x, A, F, O, S
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	n = -1
e:
	if n < 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l3
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l2
	x = Fn1302(m, l1, 9324965, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	c = 0
g:
	if l0 != 0 {
		goto h
	}
	o = -1
i:
	if o <= c {
		goto j
	}
	if c == 0 {
		goto k
	}
	A = Fn1278(m, l1, 9359890)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
k:
	g = 0
	if l0 == g {
		d = g
		goto b
	}
	if c < 0 {
		d = g
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if C <= c {
		d = 0
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+c<<2)), 0, 4)))
	d = E
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l2 + 2
	F = Fn1302(m, l1, 172469, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if H != 7 {
		goto l
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	e = *I(p.Add(a, u(j)))
	q = 4
	if e < q {
		goto m
	}
	r = q
n:
	s = 16
	if e < s {
		goto o
	}
	f = s
p:
	k = Fn5318(m, J, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(j))+8))
	l = Fn5318(m, L+f, e-f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, u(b))) = k
	O = Fn1302(m, l1, 175010, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Fn3734(m, k, 523480, 247)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3734(m, l, 523480, 248)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
q:
	c = c + 1
	goto g
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = w
	goto e
a:
	return
j:
	m.G0 = b + 48
	return
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = z
	goto i
l:
	S = Fn5241(m, l1, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
m:
	r = e
	goto n
o:
	f = r
	goto p
}
func Fn5171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, T, U, V, W, b, y, c, d, z, X, A, j, k, Y, Z i
	var aa, e, B, ab, ac, C, ad, D, l, ae, E, af, ag, ah, F, G i
	var ai, aj, n, ak, o, al, H, J, f, K, am, L, q, r, an, ao i
	var ap, g, N, aq, ar, O, as, P, s, at, Q, au, av, aw, R, S i
	var ax, ay, az, t, aA, w, h i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if x != 0 {
		b = x
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = Fn4149(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = base.B2i32(V == 1208)
k:
	y = 0
	c = y
	d = y
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if z != 0 {
		goto m
	}
	A = -1
n:
	if A <= c {
		goto o
	}
	j = *I(p.Add(a, u(l1)))
	k = 0
	if j == k {
		e = k
		goto b
	}
	if c < 0 {
		e = k
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if Y <= c {
		e = 0
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+c<<2)), 0, 4)))
	e = aa
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if b != ab {
		goto g
	}
	if b != 0 {
		goto p
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	E = l - ae
	if E != 0 {
		F = E
		goto h
	}
	if l != 0 {
		goto q
	}
	G = 0
r:
	if G != 0 {
		goto g
	}
p:
	ai = Fn5172(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto i
	}
	n = 2
	if d == n {
		h = n
		goto c
	}
	ak = *I(p.Add(a, u(e)))
	o = Fn5173(m, b, l0, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if o == 0 {
		h = n
		goto c
	}
	if o != 47 {
		w = o
		goto d
	}
	H = 1
	if u(H) < u(d) {
		goto s
	}
	J = H
t:
	h = J
c:
	c = c + 1
	d = h
	goto l
a:
	return 0
g:
	h = d
	goto c
i:
	return 49
d:
	return w
o:
	if d != 1 {
		goto u
	}
	return 47
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = X
	goto n
h:
	G = F
	goto r
q:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ah = Fn9463(m, af, ag, l)
	a = m.M
	F = ah
	goto h
s:
	J = d
	goto t
u:
	f = 0
v:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if K != 0 {
		goto w
	}
	L = -1
x:
	if !(f < L) {
		return 0
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = 0
	if q == r {
		g = r
		goto e
	}
	if f < 0 {
		g = r
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if an <= f {
		g = 0
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+f<<2)), 0, 4)))
	g = ap
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if b != aq {
		goto f
	}
	if b != 0 {
		goto y
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	Q = s - at
	if Q != 0 {
		R = Q
		goto j
	}
	if s != 0 {
		goto z
	}
	S = 0
A:
	if S != 0 {
		goto f
	}
y:
	ax = Fn5172(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto i
	}
	az = *I(p.Add(a, u(g)))
	t = Fn5173(m, b, l0, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if t == 47 {
		goto f
	}
	if t != 0 {
		w = t
		goto d
	}
	w = 48
	goto d
w:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = am
	goto x
f:
	f = f + 1
	goto v
j:
	S = R
	goto A
z:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	aw = Fn9463(m, au, av, s)
	a = m.M
	R = aw
	goto j
}
func Fn5634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, e, z, c, A, q, B, r, C, D, E, F, n, G, H, f i
	var J, g, K, h, j, s, L, o, N, O, P, Q, k, d, t, w i
	var x, R, b, S, T, U, l i
	_ = S
	y = m.G0
	e = y - 16
	m.G0 = e
	if l0 != 0 {
		goto g
	}
	l = 0
c:
	m.G0 = e + 16
	return l
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if z == 0 {
		goto h
	}
	c = Fn5623(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = -1
	B = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 4)))
	if r == 0 {
		n = q
		goto e
	}
	C = m.T0[r].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		n = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	E = Fn5622(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	n = E
e:
	Fn5624(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = n
	goto c
d:
	l = -1
	goto c
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if H == 0 {
		goto d
	}
	f = Fn2898(m, l0, 134, 831768, 257349, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = Fn1259(m, 9376944)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = h
	j = -1
	if f == h {
		o = h
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if s == 0 {
		o = h
		goto f
	}
	L = Fn4797(m, s)
	a = m.M
	o = L
f:
	if o == 0 {
		b = j
		goto b
	}
	if g == 0 {
		b = j
		goto b
	}
	N = Fn2849(m, f, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		b = j
		goto b
	}
	P = Fn1277(m, g, 115, 0, e+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 1 {
		b = j
		goto b
	}
	k = *I(p.Add(a, v(u(e))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l1 == 0 {
		b = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w != 0 {
		goto i
	}
	*I(p.Add(a, u(l1))) = t
	x = 0
	*I(p.Add(a, u(k))) = x
	*I(p.Add(a, v(u(k))+4)) = x
	b = d
b:
	S = Fn1260(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2885(m, f)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		l = b
		goto c
	}
a:
	return 0
i:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, w, t, d)
j:
	R = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = R + d
	b = d
	goto b
}
func Fn7148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, D, c, j, e, E, F, b, G, H, J, K, L, r, N, s i
	var t, O, P, g, Q, R, w, k, l, S, T, U, V, h, W, X i
	var Y, Z, aa, x, ab, y, ac, n, z, A, B, o, q, ad, ae, C i
	var af, f i
	d = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = d
	if l1&4 == 0 {
		f = d
		goto b
	}
	if l0 == 0 {
		f = d
		goto b
	}
	j = l1 & 3
	if j == 1 {
		f = d
		goto b
	}
	e = Fn3798(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = Fn1416(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	Fn1421(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+48))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	r = Fn1907(m, J, e, 0, K, L, b, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	t = base.B2i32(j == 0) & base.B2i32(r != s)
	if j == s {
		g = t
		goto e
	}
	if r == 0 {
		g = t
		goto e
	}
	O = Fn7138(m, l0, e, 0, l1&1, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
e:
	if l1&128 == 0 {
		w = g
		goto h
	}
	if g == 0 {
		goto d
	}
	Q = Fn7139(m, l0, e, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = base.B2i32(Q != 0)
h:
	k = 0
	if w == k {
		h = k
		goto c
	}
	l = Fn3811(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l == 0 {
		h = k
		goto c
	}
	T = m.T0[l2].(func(*base.Module, i, i) i)(m, l, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn3882(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = T
c:
	Fn3799(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+12))
	Fn3734(m, X, 522644, 503)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+8))
	Fn3734(m, Z, 522644, 504)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if x == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+36)) = x + -1
j:
	Fn1420(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = h
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	h = 0
	goto c
f:
	goto j
i:
	ab = *I(p.Add(a, v(u(b))+24))
	y = ab + -1
	*I(p.Add(a, v(u(b))+24)) = y
	ac = *I(p.Add(a, v(u(b))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ac+y<<2)), 0, 4)))
	z = *I(p.Add(a, v(u(b))+32))
	if u(z) <= u(n) {
		goto g
	}
	A = *I(p.Add(a, v(u(b))+12))
	B = n - z
	*I(p.Add(a, v(u(b))+12)) = A + B
	o = B
	q = (A + -1) & 15
k:
	if o == 0 {
		goto g
	}
	if q != 0 {
		goto l
	}
	ad = *I(p.Add(a, v(u(b))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = ae
	C = 15
m:
	o = o + 1
	q = C
	goto k
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = n
	goto f
l:
	C = q + -1
	goto m
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e j
	var x, l, n, y, o, z, q, A, r, s, C, D, t, E, F, G i
	var w, f, c, H, d, g, K, L, h, k i
	_, _ = y, H
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = e
	if l2 != 0 {
		goto a
	}
	if l1 != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if x != 32 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+64))
	if l != 0 {
		goto g
	}
	o = 34
h:
	*I(p.Add(a, v(u(l0))+92)) = o
a:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if z != 1 {
		goto i
	}
	q = *I(p.Add(a, v(u(l0))+32))
	if q != 0 {
		Fn9016(m, q)
		a = m.M
	}
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if A != 1 {
		goto j
	}
	r = *I(p.Add(a, v(u(l0))+56))
	if r != 0 {
		Fn9016(m, r)
		a = m.M
	}
j:
	*I(p.Add(a, v(u(l0))+52)) = l2
	if u(l2) < 9 {
		goto k
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if l1 == 0 {
		goto c
	}
	if s&1 == 0 {
		goto c
	}
	C = 0
	*B(p.Add(a, v(u(l0))+96)) = b(C)
	*I(p.Add(a, v(u(l0))+32)) = l1
d:
	f = 0
	*I(p.Add(a, v(u(l0))+60)) = f
	h = f
	k = f
e:
	*B(p.Add(a, v(u(l0))+97)) = b(k)
	*I(p.Add(a, v(u(l0))+56)) = h
	return l0
g:
	n = 0
	y = Fn9422(m, l, n, 2, 1024)
	a = m.M
	o = n
	goto h
b:
	K = Fn9014(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	h = K
	k = 1
	goto e
l:
	c = 8
	H = base.B2i32(c < l2)
	if c < l2 {
		goto m
	}
	d = c
n:
	*I(p.Add(a, v(u(l0))+60)) = d
	if l1 == 0 {
		g = d
		goto b
	}
	if c < l2 {
		h = l1
		k = 0
		goto e
	}
	g = d
	goto b
c:
	F = Fn9014(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	w = 1
	*B(p.Add(a, v(u(l0))+96)) = b(w)
	*I(p.Add(a, v(u(l0))+32)) = F
	if s&w == 0 {
		goto l
	}
	goto d
k:
	D = 0
	*B(p.Add(a, v(u(l0))+96)) = b(D)
	t = 8
	*I(p.Add(a, v(u(l0))+52)) = t
	*I(p.Add(a, v(u(l0))+32)) = l0 + 44
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if E != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+60)) = 8
	g = t
	goto b
f:
	return 0
m:
	d = l2
	goto n
}
func Fn9089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, t, e, w, h, x, f i
	var c, y, z, A, C, k, d, l, n, o, q, r, D, E, F j
	s = m.G0
	b = s - 64
	m.G0 = b
	g = Fn9122(m, l0, b)
	a = m.M
	if g == 0 {
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = c
		y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		*J(p.Add(a, v(u(l1))+16)) = y
		z = *J(p.Add(a, v(u(b))+8))
		*J(p.Add(a, v(u(l1))+8)) = z
		A = *J(p.Add(a, u(b)))
		*J(p.Add(a, u(l1))) = A
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = c
		C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
		*J(p.Add(a, v(u(l1))+48)) = C
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = e
		*I(p.Add(a, v(u(l1))+84)) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = c
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
		d = 1000000000
		l = base.I64_div_u_s(k, d)
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = l
		n = *J(p.Add(a, v(u(b))+48))
		o = base.I64_div_u_s(n, d)
		*J(p.Add(a, v(u(l1))+88)) = o
		q = *J(p.Add(a, v(u(b))+40))
		r = base.I64_div_u_s(q, d)
		*J(p.Add(a, v(u(l1))+72)) = r
		D = q - r*d
		*U(p.Add(a, v(u(l1))+80)) = u(D)
		E = n - o*d
		*U(p.Add(a, v(u(l1))+96)) = u(E)
		F = k - l*d
		*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = u(F)
		*I(p.Add(a, base.MemoryEA(m, v(u(l1+140)), 0, 4))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+132)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+124)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 8))) = c
		w = i(*B(p.Add(a, v(u(b))+16)))
		h = (w + -1) & 255
		if 8 < u(h) {
			f = e
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 9708236, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = x
			f = e
		}
	} else {
		t = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = g
		f = -1
	}
	m.G0 = b + 64
	return f
}
func Fn9376(m *base.Module, l0 int32) int32 {
	var g u
	a := m.M
	var D, ak, al, am, an, h, ao, ap, aq, ar, as, l, E, b, n, at i
	var au, av, aw, o, F, e, G, ax, H, K, L, c, N, ay, O, az i
	var P, q, Q, R, aA, aB, aC, aD, r, s, t, aE, aF, aG, S, T i
	var aH, aI, aJ, aK, w, V, f, W, aL, X, Y, Z, d, aa, aM, ab i
	var aN, ac, x, ad, y, aO, aP, ae, aQ, aR, aS, aT, af, ag, ah, aU i
	var z, ai, A, B, aV, aW, aX, C i
	var aY, aj j
	_, _, _, _ = aG, aR, aX, aY
	if l0 != 0 {
		goto h
	}
	D = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 14762280, 4)))
	if ak == D {
		h = D
		goto i
	}
	al = *I(p.Add(a, k[2]))
	am = Fn9376(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = am
i:
	ao = 0
	ap = *I(p.Add(a, k[3]))
	if ap == ao {
		l = h
		goto j
	}
	aq = *I(p.Add(a, k[3]))
	ar = Fn9376(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = ar | h
j:
	Fn9501(m, 17689320)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, 17689324, 0, 4)))
	if E == 0 {
		T = l
		goto k
	}
	b = E
	n = l
l:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if 0 <= at {
		goto m
	}
	R = 1
n:
	aA = *I(p.Add(a, v(u(b))+20))
	aB = *I(p.Add(a, v(u(b))+24))
	if aA == aB {
		r = n
		goto o
	}
	aC = Fn9376(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = aC | n
o:
	if R != 0 {
		goto b
	}
	s = b + 72
p:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aE = 0
	aF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(t), base.Ui32(aE)))
	if t != aF {
		goto p
	}
	if t&1073741824 == 0 {
		goto b
	}
	aG = Fn9368(m, s, 1)
	a = m.M
b:
	S = *I(p.Add(a, v(u(b))+52))
	if S != 0 {
		b = S
		n = r
		goto l
	}
	T = r
k:
	Fn9502(m, 17689320)
	a = m.M
	return T
h:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if 0 <= aH {
		goto q
	}
	y = 1
r:
	aO = *I(p.Add(a, v(u(l0))+20))
	aP = *I(p.Add(a, v(u(l0))+24))
	if aO == aP {
		goto c
	}
	ae = 0
	aQ = *I(p.Add(a, v(u(l0))+32))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, l0, ae, ae)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+20))
	if aT != 0 {
		goto c
	}
	af = -1
	if y == 0 {
		ai = af
		goto d
	}
	C = af
e:
	return C
a:
	return 0
m:
	au = *I(p.Add(a, v(u(b))+72))
	av = m.G1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+376)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	if au&-1073741825 != o {
		goto s
	}
	Q = 0
t:
	R = base.B2i32(Q == 0)
	goto n
s:
	F = 1
	e = b + 72
	G = 0
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(G), base.Ui32(o)))
	if ax == G {
		q = F
		goto f
	}
	H = 0
	K = o | 1073741824
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(H), base.Ui32(K)))
	if L == H {
		q = F
		goto f
	}
	c = L
u:
	if c&1073741824 == 0 {
		goto v
	}
	O = c
w:
	Fn9503(m, e, 0, O, 1)
	a = m.M
x:
	az = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(az), base.Ui32(K)))
	if P != 0 {
		c = P
		goto u
	}
	q = 1
f:
	Q = q
	goto t
v:
	N = c | 1073741824
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(c), base.Ui32(N)))
	if ay != c {
		goto x
	}
	O = N
	goto w
q:
	aI = *I(p.Add(a, v(u(l0))+72))
	aJ = m.G1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+376)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	if aI&-1073741825 != w {
		goto y
	}
	ad = 0
z:
	y = base.B2i32(ad == 0)
	goto r
y:
	V = 1
	f = l0 + 72
	W = 0
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(W), base.Ui32(w)))
	if aL == W {
		x = V
		goto g
	}
	X = 0
	Y = w | 1073741824
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(X), base.Ui32(Y)))
	if Z == X {
		x = V
		goto g
	}
	d = Z
A:
	if d&1073741824 == 0 {
		goto B
	}
	ab = d
C:
	Fn9503(m, f, 0, ab, 1)
	a = m.M
D:
	aN = 0
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(aN), base.Ui32(Y)))
	if ac != 0 {
		d = ac
		goto A
	}
	x = 1
g:
	ad = x
	goto z
B:
	aa = d | 1073741824
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(aa)))
	if aM != d {
		goto D
	}
	ab = aa
	goto C
d:
	A = l0 + 72
E:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aV = 0
	aW = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(B), base.Ui32(aV)))
	if B != aW {
		goto E
	}
	if B&1073741824 == 0 {
		goto F
	}
	aX = Fn9368(m, A, 1)
	a = m.M
F:
	C = ai
	goto e
c:
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, v(u(l0))+8))
	if ag == ah {
		goto G
	}
	aU = *I(p.Add(a, v(u(l0))+36))
	aY = m.T0[aU].(func(*base.Module, i, j, i) j)(m, l0, base.I64_extend_i32_s(ag-ah), 1)
	a = m.M
G:
	z = 0
	*I(p.Add(a, v(u(l0))+24)) = z
	aj = 0
	*J(p.Add(a, v(u(l0))+16)) = aj
	*J(p.Add(a, v(u(l0))+4)) = aj
	if y != 0 {
		C = z
		goto e
	}
	ai = z
	goto d
}
func Fn9465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, A, C, k, l, D, E, n, o, F, q, r, s, G, H, d i
	var c, f, J, t, K, L, N, O, w, g, P, e, x, h, y, Q i
	var R, z, S, j i
	if (l1^l0)&3 == 0 {
		goto d
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	e = l0
	x = l1
	h = T
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(h)
	if h&255 != 0 {
		goto e
	}
	return e
b:
	return j
d:
	if l1&3 == 0 {
		d = l0
		c = l1
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(A)
	if A != 0 {
		goto f
	}
	return l0
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = -2139062144
	if (16843008-f|f)&J != J {
		e = d
		x = c
		h = f
		goto c
	}
	t = d
	K = c
	L = f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = L
	N = 4
	O = t + N
	w = K + N
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	P = -2139062144
	if (16843008-g|g)&P == P {
		t = O
		K = w
		L = g
		goto g
	}
	e = O
	x = w
	h = g
	goto c
f:
	C = 1
	k = l0 + C
	l = l1 + C
	if l&3 == 0 {
		d = k
		c = l
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(D)
	if D == 0 {
		j = k
		goto b
	}
	E = 2
	n = l0 + E
	o = l1 + E
	if o&3 == 0 {
		d = n
		c = o
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(F)
	if F == 0 {
		j = n
		goto b
	}
	q = 3
	r = l0 + q
	s = l1 + q
	if s&q == 0 {
		d = r
		c = s
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(G)
	if G == 0 {
		j = r
		goto b
	}
	H = 4
	d = l0 + H
	c = l1 + H
	goto a
e:
	y = x + 1
	Q = e
h:
	R = 1
	z = Q + R
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(S)
	if S != 0 {
		y = y + R
		Q = z
		goto h
	}
	j = z
	goto b
}
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var b, z, A, C, D, E, h, F, G, H, K, k, L, N, O, e i
	var P, Q, R, l, S, T i
	var U, V, W j
	var n, o, q, r, s, t, w, x, y, X, g, c d
	var Y f
	b = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		return f(1)
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 97, 1))))
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	l = D
e:
	X = Fn9879(m, l1, l, 7, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = X
f:
	if base.F64_ne(g, d(-1)) != 0 {
		c = g
		goto b
	}
g:
	Y = Fn13329(m, b, l5, f(0.1))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = base.F64_sub(d(1), base.F64_promote_f32(Y))
b:
	return base.F32_demote_f64(c)
a:
	return f(0)
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 188, 4)))
	U = m.T0[G].(func(*base.Module, i) j)(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	V = m.T0[N].(func(*base.Module, i) j)(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	if W != 0 {
		goto h
	}
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	n = Fn9879(m, l1, P, 7, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.F64_ne(n, d(-1)) != 0 {
		g = n
		goto f
	}
	R = *I(p.Add(a, v(u(b))+156))
	o = Fn9880(m, R)
	a = m.M
	if base.F64_eq(o, d(-1)) != 0 {
		goto g
	}
	q = d(0.2)
	r = base.F64_sub(d(1), o)
	if base.F64_lt(r, q) != 0 {
		goto i
	}
	s = r
j:
	c = s
	goto b
h:
	t = Fn9880(m, e)
	a = m.M
	if base.F64_eq(t, d(-1)) != 0 {
		l = e
		goto e
	}
	w = d(0.2)
	x = base.F64_sub(d(1), t)
	if base.F64_lt(x, w) != 0 {
		goto k
	}
	y = x
l:
	c = y
	goto b
i:
	s = q
	goto j
k:
	y = w
	goto l
}
func Fn11019(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, c, h, q, r, s, t, w, x, k, y, z, A, C, D, E i
	var e, F, G, H, J, l, K, L, N, O, P, f, Q, R, S i
	var n, g d
	var T, U j
	o = m.G0
	c = o - 48
	m.G0 = c
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(h)
	*B(p.Add(a, v(u(c))+20)) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 0
	q = Fn11016(m, l0, c+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		g = d(0)
		goto e
	}
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, u(c))) = s
	n = Fn28920(m, c+16, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	J = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if l == 0 {
		g = n
		goto e
	}
	K = *I(p.Add(a, u(c)))
	m.T0[l].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	g = n
e:
	O = i(*B(p.Add(a, v(u(c))+40)))
	if O != 1 {
		goto b
	}
	P = i(*B(p.Add(a, v(u(c))+20)))
	if P&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
b:
	m.G0 = c + 48
	return g
a:
	C = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if D != 1 {
		goto d
	}
	E = i(*B(p.Add(a, v(u(c))+20)))
	if E&1 != 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
d:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return d(0)
f:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if k == 0 {
		goto h
	}
	y = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12029(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var h, G, J, K, L, N, k, f, b, l, c, n, O, o, P, Q i
	var q, R, S, T, r, U, V, s, W, X, Y, Z, t, aa, ab, w i
	var ac, ad, x, ae, af, y, z, d, e, A, ag, C, g i
	var ah, D, E, F j
	h = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 97, 1))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 188, 4)))
	ah = m.T0[L].(func(*base.Module, i) j)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	D = l2 ^ -1
	if J != 0 {
		goto e
	}
	E = D
f:
	if ah&E != l3 {
		g = h
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if k == 0 {
		g = h
		goto b
	}
	f = 0
	b = f
	l = base.B2i32(k == 1)
	c = f
	n = f
g:
	O = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O+b)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 280, 4)))
	q = m.T0[Q].(func(*base.Module, i) i)(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 116, 4)))
	r = m.T0[T].(func(*base.Module, i) i)(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(V+b)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	F = m.T0[X].(func(*base.Module, i) j)(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if r != 15 {
		goto h
	}
	if F&-2305843009213693953 == 0 {
		d = 1
		e = c
		goto c
	}
	return 0
b:
	return g
a:
	return 0
e:
	E = D & 2305843009213693951
	goto f
i:
	if d&1 != 0 {
		goto j
	}
	C = 0
k:
	g = C
	goto b
c:
	A = n + 1
	ag = *I(p.Add(a, v(u(l0))+128))
	if u(A) < u(ag) {
		b = b + 4
		l = d
		c = e
		n = A
		goto g
	}
	goto i
h:
	if r != 1 {
		goto d
	}
	if F != l3 {
		goto d
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Z+b)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 280, 4)))
	w = m.T0[ab].(func(*base.Module, i) i)(m, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 156, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 104, 2))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+i(u(x)>>3))), 0, 1))))
	y = i(1)<<(uint(x&7)%32)&af | c
	if y != 0 {
		goto l
	}
	z = w
m:
	d = base.B2i32(y != 0) | l
	e = z
	goto c
d:
	d = 1
	e = c
	goto c
l:
	z = c
	goto m
j:
	C = e
	goto k
}
func Fn13390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, w, x, y, l, z, f, A, n, C, o, D, E, c, F, G i
	var K, L, N, O, q, P, Q, R, S, T, U, r, V, W, s, X i
	var g, Y i
	var d, t, k, Z, aa j
	e = 0
	w = m.G0
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	y = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	z = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(z)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		goto c
	}
	n = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = n
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = t
	C = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = D
	*I(p.Add(a, v(u(o))+8)) = l0
	E = 257
	*H(p.Add(a, v(u(l0))+105)) = h(E)
	*I(p.Add(a, u(l0))) = 9946024
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+136)) = c
	k = 0
	*J(p.Add(a, v(u(l0))+128)) = k
	*I(p.Add(a, v(u(l0))+120)) = c
	*J(p.Add(a, v(u(l0))+112)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+240)) = c
	*I(p.Add(a, v(u(l0))+236)) = 15060140
	*I(p.Add(a, v(u(l0))+232)) = c
	*J(p.Add(a, v(u(l0))+224)) = k
	F = 1
	*B(p.Add(a, v(u(l0))+103)) = b(F)
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	G = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		g = c
		goto b
	}
	O = i(*B(p.Add(a, v(u(l0))+98)))
	if O&255 != 15 {
		g = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 316, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R ^ 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))) = b(g)
	Y = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l0))+44)) = Y
	aa = *J(p.Add(a, v(u(l1))+48))
	*J(p.Add(a, v(u(l0))+48)) = aa
	return l0
c:
	n = f
	goto d
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if U != 1 {
		goto e
	}
	r = 0
	*I(p.Add(a, v(u(l0))+240)) = r
	*B(p.Add(a, v(u(l0))+244)) = b(r)
	V = *I(p.Add(a, v(u(l0))+228))
	Fn9058(m, V)
	a = m.M
	*J(p.Add(a, v(u(l0))+228)) = 0
e:
	*I(p.Add(a, u(l0))) = 9948048
	W = i(*B(p.Add(a, v(u(l0))+40)))
	if W != 1 {
		goto f
	}
	s = 0
	*I(p.Add(a, v(u(l0))+36)) = s
	*B(p.Add(a, v(u(l0))+40)) = b(s)
	X = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, X)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
f:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	return 0
}
func Fn15055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn15178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn15340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn15341(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn15733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn16414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, N, al, b, d, e, O, am, q, P, f, r, s, an, Q i
	var g, h, R, ao, ap, S, t, aq, w, T, U, x, y, z, c, k i
	var A, C, D, E, V, W, X, Y, Z, l, ar, n, o, aa, ab, ac i
	var ad, F, G, ae, af, ag, ah, ai, aj, ak i
	var H j
	K = 4
	L = l2 + K
	N = l1 + K
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	H = *J(p.Add(a, u(l0)))
	if v(H) < 4294967296 {
		ab = N
		ac = L
		goto d
	}
	b = base.I32_wrap_i64(H) + 16
	d = N
	e = L
	O = base.I32_wrap_i64(j(v(H)>>32)) * 20
e:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if am != 1 {
		g = d
		h = e
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q != P {
		goto f
	}
	f = 1
	r = e + f
	s = d + f
	if u(f) < u((q+f)&255) {
		g = s
		h = r
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if an != 0 {
		n = s
		o = r
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	n = s + Q
	o = r + Q
b:
	aa = O + -20
	if aa != 0 {
		b = b + 20
		d = n
		e = o
		O = aa
		goto e
	}
	ab = n
	ac = o
d:
	ad = 0
	if al&1 == ad {
		ak = ad
		goto g
	}
	F = ab
	G = ac
	ae = 8
h:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if af != ag {
		goto i
	}
	ah = 1
	ai = ae + -1
	if ai != 0 {
		F = F + ah
		G = G + ah
		ae = ai
		goto h
	}
	aj = 0
j:
	ak = i(u(aj) >> 31)
g:
	return ak
k:
	n = y + c
	o = z + c
	goto b
f:
	return base.B2i32(u(q) < u(P))
a:
	R = 1
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+R)), 0, 1))))
	if ao != R {
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = -4
	t = ap + S
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = aq + S
	if u(t) < u(w) {
		goto m
	}
	T = w
n:
	U = 4
	y = g + U
	z = h + U
	c = w
	k = t
	A = T
o:
	C = 0
	if A == C {
		l = C
		goto c
	}
	D = y
	E = z
	V = A
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if W != X {
		goto q
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		D = D + Y
		E = E + Y
		V = Z
		goto p
	}
	l = C
c:
	if l == 0 {
		goto r
	}
	return i(u(l) >> 31)
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	y = g
	z = h
	c = x
	k = x
	A = x
	goto o
m:
	T = t
	goto n
r:
	if c == k {
		goto k
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ar != 1 {
		goto s
	}
	return base.B2i32(u(k) < u(c))
q:
	l = W - X
	goto c
s:
	return base.B2i32(u(c) < u(k))
i:
	aj = af - ag
	goto j
}
func Fn16604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, x, c, y, d, z, e, A, C, l, D, f, E, g, n i
	var o, q, F, G, H, J, K, r, L i
	var N, O, s, P, Q, R, h, T, U, t, V, W, X, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = b + 1
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	N = base.I64_extend_i32_u(x)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x < 0 {
		goto d
	}
	e = w
	h = N & 255
a:
	A = c + 1
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	T = base.I64_extend_i32_u(C)
	l = base.I32_wrap_i64(h)
	if C < 0 {
		goto e
	}
	g = A
	k = T & 255
b:
	if l != base.I32_wrap_i64(k) {
		L = 0
		goto f
	}
	n = 0
	if l == n {
		r = n
		goto c
	}
	o = e
	q = g
	F = l
g:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if G != H {
		goto h
	}
	J = 1
	K = F + -1
	if K != 0 {
		o = o + J
		q = q + J
		F = K
		goto g
	}
	r = n
c:
	L = base.B2i32(r == 0)
f:
	return L
d:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	O = base.I64_extend_i32_u(y)&255<<7 | N&127
	if -1 < y {
		goto i
	}
	d = b + 3
	s = 14
	P = O
j:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	Q = (base.I64_extend_i32_u(z)&255+-1)<<(uint(s)%64) + P
	if 0 <= z {
		e = d
		h = Q
		goto a
	}
	R = s + 7
	if R != 70 {
		d = d + 1
		s = R
		P = Q
		goto j
	}
	e = 0
	h = 0
	goto a
i:
	e = b + 2
	h = O
	goto a
e:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	U = base.I64_extend_i32_u(D)&255<<7 | T&127
	if -1 < D {
		goto k
	}
	f = c + 3
	t = 14
	V = U
l:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+-1)), 0, 1))))
	W = (base.I64_extend_i32_u(E)&255+-1)<<(uint(t)%64) + V
	if 0 <= E {
		g = f
		k = W
		goto b
	}
	X = t + 7
	if X != 70 {
		f = f + 1
		t = X
		V = W
		goto l
	}
	g = 0
	k = 0
	goto b
k:
	g = c + 2
	k = U
	goto b
h:
	r = G - H
	goto c
}
func Fn16757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, y, z, A, d, e, j, k, C, l, D, E, n, F, G, o i
	var J, K, L, N, O, P, Q, R, S, T, q, r, U, V, W, X i
	var Y, Z, c, aa, f, ab, ac, s, ad, ae, af, t, w, ag, ah, x i
	var ai, aj i
	_ = Y
	g = 0
	y = Fn16663(m, l0, g, g, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	d = A + 24
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if j != 0 {
		d = j
		goto c
	}
d:
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 280, 4)))
	n = m.T0[E].(func(*base.Module, i) i)(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 280, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 80, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, n, L, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))))
	if S != 0 {
		goto e
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
	if T != 1 {
		goto b
	}
e:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))) = b(q)
	r = *I(p.Add(a, v(u(l0))+212))
	U = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 664, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, r, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = i(*B(p.Add(a, v(u(l0))+211)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if aa != 2 {
		goto f
	}
	f = 1
	if c&f == 0 {
		s = f
		goto g
	}
	ab = 1
	*B(p.Add(a, v(u(l3))+3)) = b(ab)
	ac = i(*B(p.Add(a, v(u(l3))+4)))
	s = ac
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 231, 1))) = b(c)
	ad = s & 1
	*B(p.Add(a, v(u(l3))+4)) = b(ad)
	x = f
h:
	*B(p.Add(a, v(u(l0))+229)) = b(x)
b:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if ai != 0 {
		goto i
	}
	aj = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 2))) = h(aj)
i:
	return y
a:
	return 0
f:
	if c&1 == 0 {
		t = q
		goto j
	}
	ae = 1
	*B(p.Add(a, v(u(l3))+4)) = b(ae)
	af = i(*B(p.Add(a, v(u(l3))+3)))
	t = af
j:
	w = 1
	ag = t & w
	*B(p.Add(a, v(u(l3))+3)) = b(ag)
	ah = (c ^ -1) & w
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 231, 1))) = b(ah)
	x = 0
	goto h
}
func Fn16811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, bn, c, bo, R, bp, bq, br, ar, bs, bt, as, bu, bv, at, S i
	var au, av, bw, aw, ax, bx, ay, by, bz, F, bA, bB, l, G, bC, bD i
	var T, bE, az, aA, s, U, j, e, bF, aB, bG, aC, q, f, aD, y i
	var t, g, V, W, h, aE, aF, X, aG, Y, aH, Z, bH, bI, aI, aJ i
	var aK, aL, aM, bJ, n, aN, o, aO, aa, aP, ab, bK, aQ, aR, ac, bL i
	var aS, z, aT, bM, ad, ae, bN, r, aU, af, aV, aW, aX, aY, aZ, a0 i
	var a1, ag, w, H, bO, a2, a3, a4, bP, ah, a5, a6, a7, a8, ai, A i
	var a9, bQ, aj, ak, K, ba, al, bb, am, an, bR, L, bc, ao, bd, be i
	var bf, bg, bh, bi, ap, C, E, x, bj, bk, bS, bT, bl, bm, N, O i
	var P, bU, bV, aq i
	var bW d
	_, _, _, _ = bq, bO, bP, bU
	Q = 0
	bn = m.G0
	c = bn - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = Q
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(Q)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	R = Fn13000(m, l0, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 1 {
		goto o
	}
	aq = R
k:
	m.G0 = c + 64
	return aq
a:
	return 0
o:
	if R == 0 {
		aq = Q
		goto k
	}
	bq = Fn52025(m, R, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ar = c + 8
	bW = *D(p.Add(a, u(c)))
	bs = Fn52026(m, base.F64_sqrt(bW), ar)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	as = Fn28811(m, ar, 30, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = i(*B(p.Add(a, v(u(c))+20)))
	if as&2 == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+8)) = 65
	at = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 99
	S = 4
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(at+S)), 0, 4))) = 999999999
	au = S + 4
	if au != 32 {
		S = au
		goto q
	}
	*I(p.Add(a, v(u(c))+12)) = 0
p:
	if as == 4 {
		goto f
	}
	if bv&1 == 0 {
		goto f
	}
	av = *I(p.Add(a, v(u(c))+24))
	bw = *I(p.Add(a, v(u(c))+8))
	aw = 8
	ax = 9
	bx = base.I32_div_s(bw+aw, ax)
	ay = 2
	by = *I(p.Add(a, v(u(c))+12))
	bz = base.I32_div_s(by+aw, ax)
	F = av
r:
	if u(av+bx<<(uint(ay)%32)+bz<<(uint(ay)%32)) <= u(F) {
		goto s
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if bA == 0 {
		F = F + 4
		goto r
	}
f:
	l = c + 8
	G = i(*B(p.Add(a, v(u(l0))+104)))
	if G < 1 {
		goto t
	}
	bC = base.I32_div_u_s(G+8, i(9))
	T = bC
u:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	az = 8
	aA = 9
	s = base.I32_div_s(bE+az, aA)
	U = *I(p.Add(a, u(l)))
	j = base.I32_div_s(U+az, aA)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch i(2) {
	case 0:
		goto v
	case 1, 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	default:
		q = 0
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aD = e - j
	y = j + T
	t = base.B2i32(e < y)
	if e < y {
		goto z
	}
	g = G
A:
	if -1 < g+U {
		goto B
	}
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = V
	*B(p.Add(a, v(u(l1))+12)) = b(V)
	*J(p.Add(a, u(l1))) = 1
	P = V
g:
	bU = Fn28811(m, l, 30, P)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aq = l1
	goto k
s:
	bB = 0
	*B(p.Add(a, v(u(c))+20)) = b(bB)
	goto f
t:
	bD = base.I32_div_s(G+1, i(9))
	T = bD
	goto u
v:
	q = 10
	goto c
y:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bG != 0 {
		goto C
	}
	aC = 10
D:
	q = aC
	goto c
x:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bF != 0 {
		goto E
	}
	aB = 0
F:
	q = aB
	goto c
w:
	q = 5
	goto c
E:
	aB = 10
	goto F
C:
	aC = 0
	goto D
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if e < y {
		goto G
	}
	h = T
H:
	if l1 == l {
		aJ = W
		goto I
	}
	if h < s {
		goto J
	}
	aE = h
K:
	aF = 2
	X = aE<<(uint(aF)%32) + j<<(uint(aF)%32)
	if X < 1 {
		goto L
	}
	aG = X + W
	Y = X + f + -4
M:
	aH = -4
	Z = aG + aH
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = bH
	if u(W) < u(Z) {
		aG = Z
		Y = Y + aH
		goto M
	}
L:
	bI = i(*B(p.Add(a, v(u(l))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(bI)
	if e < j {
		goto N
	}
	aI = j
O:
	*I(p.Add(a, u(l1))) = aI * 9
	aJ = f
I:
	if h <= s {
		goto P
	}
	if e < y {
		goto Q
	}
	aK = y
R:
	aL = (aK - (j + s)) << 2
	if aL == 0 {
		N = t
		O = g
		goto h
	}
	aM = 2
	base.MemoryFill(m, f+j<<(uint(aM)%32)+s<<(uint(aM)%32), i(0), aL)
	N = t
	O = g
h:
	*I(p.Add(a, v(u(l1))+4)) = O
	P = N
	goto g
z:
	g = aD * 9
	goto A
G:
	h = aD
	goto H
J:
	aE = s
	goto K
N:
	aI = e
	goto O
P:
	bJ = *I(p.Add(a, v(u(l))+4))
	if bJ <= g {
		N = t
		O = g
		goto h
	}
	n = h + j
	aN = n<<2 + -4
	o = f + aN
	aO = h * 9
	if g != aO {
		goto S
	}
	aa = aJ + aN
	if q == 5 {
		goto T
	}
	if q != 0 {
		goto d
	}
	aP = s - h
	if aP < 1 {
		goto d
	}
	ab = aa + aP<<2
U:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if bK != 0 {
		goto i
	}
	aQ = ab + -4
	if u(aQ) <= u(aa) {
		goto d
	}
	ab = aQ
	goto U
Q:
	aK = e
	goto R
e:
	if s <= h {
		goto j
	}
	if u(U+16) < 17 {
		goto V
	}
	aU = n
W:
	if g != 0 {
		goto X
	}
	af = aU
Y:
	if e <= af {
		goto j
	}
	aV = 2
	aW = af << (uint(aV) % 32)
	aX = f + aW
	aY = aX + 4
	aZ = e<<(uint(aV)%32) + f
	if u(aZ) < u(aY) {
		goto Z
	}
	a0 = aZ
aa:
	a1 = (f^-1-aW+a0)&-4 + 4
	if a1 == 0 {
		goto j
	}
	base.MemoryFill(m, aX, i(0), a1)
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 999999999 < ag {
		goto ab
	}
	if ag != 0 {
		C = r
		E = t
		x = g
		goto b
	}
	am = r
ac:
	if am == f {
		goto ad
	}
	an = am + -4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if bR != 0 {
		C = an
		E = t
		x = g
		goto b
	}
	am = an
	goto ac
ae:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = bN + 1
	r = o
	goto e
i:
	if 1 <= n {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	r = o + 4
	goto e
S:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u((aO+(g^-1))<<2+i(k[4]))), 0, 4)))
	z = base.I32_div_s(bL, aS)
	aT = 10
	bM = base.I32_div_s(z, aT)
	ad = z - bM*aT
	if q < ad {
		goto af
	}
	if q != 5 {
		ae = z
		goto l
	}
	if ad != 5 {
		ae = z
		goto l
	}
af:
	ae = z + 10
l:
	*I(p.Add(a, u(o))) = (ae - ad) * aS
	r = o
	goto e
d:
	if h != 0-j {
		r = o
		goto e
	}
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ac
	*B(p.Add(a, v(u(l1))+12)) = b(ac)
	*J(p.Add(a, u(l1))) = 1
	P = ac
	goto g
T:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if 599999999 < aR {
		goto i
	}
	if 99999999 < u(aR+-500000000) {
		goto d
	}
	goto i
V:
	aU = 1
	goto W
X:
	af = n
	goto Y
Z:
	a0 = aY
	goto aa
b:
	bj = *I(p.Add(a, u(l1)))
	bk = base.I32_rem_s(bj, i(9))
	if bk == 0 {
		goto m
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bk<<2+i(k[4]))), 0, 4)))
	if bS < bT {
		goto m
	}
	*I(p.Add(a, u(l1))) = bj + 1
m:
	bl = 0
	if bl < x {
		goto ag
	}
	bm = bl
ah:
	N = E
	O = bm
	goto h
ab:
	*I(p.Add(a, u(r))) = ag + -1000000000
	w = r + -4
ai:
	if u(w) < u(f) {
		goto aj
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bO = base.B2i32(999999998 < H)
	if 999999998 < H {
		goto ak
	}
	a2 = 1
al:
	*I(p.Add(a, u(w))) = a2 + H
	if 999999998 < H {
		w = w + -4
		goto ai
	}
	C = w + 0
	E = t
	x = g
	goto b
aj:
	a3 = j << 2
	a4 = h + -1
	bP = base.B2i32(n < e)
	if n < e {
		goto am
	}
	ah = a4
an:
	a5 = 0
	if a5 < ah {
		goto ao
	}
	a6 = a5
ap:
	a7 = a6 << 2
	a8 = f + a3 + a7
	if n < e {
		goto aq
	}
	ai = 1
ar:
	if 1 <= a7+a3 {
		goto as
	}
	K = a8
	ba = ai
at:
	if n < e {
		goto au
	}
	al = a4 * 9
av:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 1
	bb = *I(p.Add(a, u(l1)))
	if bb < e*9 {
		goto aw
	}
	C = K
	E = 2
	x = al
	goto b
ak:
	a2 = -999999999
	goto al
am:
	ah = h
	goto an
ao:
	a6 = ah
	goto ap
aq:
	ai = t
	goto ar
as:
	A = a8
	a9 = ai
ax:
	if u(f+e<<2) <= u(A) {
		aj = 2
		goto ay
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = bQ
	aj = a9
ay:
	ak = A + -4
	if u(f) < u(ak) {
		A = ak
		a9 = aj
		goto ax
	}
	K = ak
	ba = aj
	goto at
au:
	al = g
	goto av
aw:
	*I(p.Add(a, u(l1))) = bb + 1
	C = K
	E = ba
	x = al
	goto b
ad:
	L = 0
	*B(p.Add(a, v(u(l1))+12)) = b(L)
	*I(p.Add(a, u(l1))) = 1
	if L < g {
		goto az
	}
	bc = L
aA:
	*I(p.Add(a, v(u(l1))+4)) = bc
	if h < 0 {
		ap = L
		goto n
	}
	ao = 0
	bd = 2
	be = n << (uint(bd) % 32)
	bf = j << (uint(bd) % 32)
	bg = be - bf
	if u(f-bf+be) < u(bg) {
		goto aB
	}
	bh = bg
aC:
	bi = bh + 4
	if bi == 0 {
		ap = ao
		goto n
	}
	base.MemoryFill(m, f, i(0), bi)
	ap = ao
n:
	P = ap
	goto g
az:
	bc = g
	goto aA
aB:
	bh = ao
	goto aC
ag:
	bm = x
	goto ah
}
func Fn17263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, d, o, e, c, q, f, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, g, K, L, N, O, P, Q, R, T i
	var h, U, V, W i
	var X, Y, Z j
	_, _ = x, A
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if n != 0 {
		goto e
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if X == 0 {
		goto b
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if d == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	c = l1 + 6936
	Fn20658(m, b+16, c, 1, e, 128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[5]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	if f == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		goto d
	}
	Fn20658(m, b, c, 1, 130362, 128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
d:
	Fn17264(m, l0, c, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	D = i(*B(p.Add(a, u(b))))
	if D&1 == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(b))+8))
	G = i(*B(p.Add(a, v(u(b))+2)))
	H = i(*B(p.Add(a, v(u(b))+1)))
	if H != 0 {
		goto h
	}
	g = 2
i:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 10214465, 1))))
	Fn20663(m, E, F, G, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
g:
	O = i(*B(p.Add(a, v(u(b))+16)))
	if O&1 == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	R = i(*B(p.Add(a, v(u(b))+18)))
	T = i(*B(p.Add(a, v(u(b))+17)))
	if T != 0 {
		goto k
	}
	h = 2
l:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 10214465, 1))))
	Fn20663(m, P, Q, R, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto m
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	z = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn10058(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
f:
	w = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn10058(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = 3
	goto i
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = 3
	goto l
}
func Fn17311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, k, q, r, s, t, w, x, l, y, z, f, A, C, D i
	var E, F, G, n, H, J, K, L, N, g, O, P, Q, d, h, R i
	var S, T, e i
	var U j
	_ = J
	o = m.G0
	c = o - 64
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<2)), 0, 4)))
	q = Fn17312(m, k, l4, c+63)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	e = 1
c:
	m.G0 = c + 64
	return e
f:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = 0
	t = Fn17285(m, l0, l1, l2, l3, c+56, 1, c+55)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if t != 0 {
		d = 1
		goto e
	}
	x = i(*B(p.Add(a, v(u(c))+55)))
	if x != 0 {
		goto g
	}
	l = 1
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = l1 + l
	Fn52178(m, 3146, 0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	d = l
e:
	h = *I(p.Add(a, v(u(c))+56))
	if h == 0 {
		e = d
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, h)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = d
		goto c
	}
a:
	return 0
b:
	e = 0
	goto c
g:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	if E != 0 {
		d = 0
		goto e
	}
	F = 1
	*B(p.Add(a, v(u(c))+40)) = b(F)
	G = 0
	*B(p.Add(a, v(u(c))+20)) = b(G)
	n = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+16)) = n
	if n != 0 {
		goto h
	}
	H = 1
	*B(p.Add(a, v(u(c))+20)) = b(H)
h:
	J = Fn28887(m, l4, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(c))+40)))
	if L != 1 {
		goto b
	}
	N = i(*B(p.Add(a, v(u(c))+20)))
	if N&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(c))+16))
	if g == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	z = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if f == 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn17343(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, f, n, o, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, J, K, L, N, d, O, P, Q, g, R, S, e i
	var T, U, V i
	var W, X, Y, h, k j
	_ = s
	l = m.G0
	c = l - 32
	m.G0 = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(f)
	*I(p.Add(a, u(c))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = Fn17311(m, n, 0, l0+160, 329996, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	if F != 1 {
		goto h
	}
g:
	G = i(*B(p.Add(a, v(u(l0))+105)))
	g = G
	h = 0
i:
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	k = h
j:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if R != 1 {
		goto b
	}
	S = i(*B(p.Add(a, v(u(c))+4)))
	if S&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	m.T0[U].(func(*base.Module, i))(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
b:
	m.G0 = c + 32
	return k
e:
	g = 0
	h = base.I64_extend_i32_u(H)
	goto i
a:
	K = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if L != 1 {
		goto c
	}
	N = i(*B(p.Add(a, v(u(c))+4)))
	if N&1 != 0 {
		goto c
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
c:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
d:
	return 0
f:
	r = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	if r != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	s = Fn9042(m, i(W))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn25232(m, 329996)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(A)
	Fn9043(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	goto j
k:
	x = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(X)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = Fn28893(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn17714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, o, Q, R, T, U, aJ, q, V, aK, r, aL, W, E, aM, aN i
	var F, X, aO, aP, Y, c, f, aQ, s, Z, aa, ab, ac, aR, t, ad i
	var aS, aT, ae, aU, af, aV, aW, w, aX, aY, G, aZ, g, ag, a0, a1 i
	var x, a2, e, a3, h, a4, y, ah, ai, aj, ak, a5, z, al, a6, a7 i
	var am, a8, an, a9, ba, A, bb, bc, K, bd, b, be, ao, bf, ap, bg i
	var L, bh, N, bi, O, B, bj, bk, C, bl, bm, k, aq, ar, as i
	var at, bn, au, bo, av, bp, aw, ax, bq, br, bs, ay, bt, az, aA, bu j
	var aB, bv, aC, aD, bw, bx, by, aE, bz, bA, bB, P, bC, bD, aF, aG j
	var aH, bE, bF j
	var bG, bH, bI, bJ, bK, l, bL, n d
	aI = m.G0
	o = aI - 16
	m.G0 = o
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	R = 7
	T = Q & R
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	if T != U&R {
		goto d
	}
	switch T + -3 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		k = 1
	}
a:
	m.G0 = o + 16
	return k
d:
	k = 0
	goto a
i:
	k = 1
	goto a
q:
	if (U|Q)&512 == 0 {
		goto r
	}
	B = i(*H(p.Add(a, v(u(l0))+22)))
	if B&512 == 0 {
		goto s
	}
	bK = *D(p.Add(a, u(l0)))
	l = bK
e:
	C = i(*H(p.Add(a, v(u(l1))+22)))
	if C&512 == 0 {
		goto t
	}
	bL = *D(p.Add(a, u(l1)))
	n = bL
f:
	k = base.F64_eq(l, n)
	goto a
p:
	bA = j(*S(p.Add(a, v(u(l0))+21)))
	bB = *J(p.Add(a, u(l0)))
	be = i(*H(p.Add(a, v(u(l0))+22)))
	ao = be & 4096
	if ao != 0 {
		goto u
	}
	P = bB
v:
	bC = j(*S(p.Add(a, v(u(l1))+21)))
	bD = *J(p.Add(a, u(l1)))
	bf = i(*H(p.Add(a, v(u(l1))+22)))
	ap = bf & 4096
	if ap != 0 {
		goto w
	}
	aF = bD
x:
	if P == aF {
		goto y
	}
	O = 0
j:
	k = O
	goto a
o:
	ay = *J(p.Add(a, u(l0)))
	bt = *J(p.Add(a, u(l1)))
	if ay != bt {
		k = 0
		goto a
	}
	if ay == 0 {
		k = 1
		goto a
	}
	x = 0
	az = 0
z:
	a2 = *I(p.Add(a, v(u(l0))+16))
	e = a2 + x
	a3 = *I(p.Add(a, v(u(l1))+16))
	h = a3 + x
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	ai = 7
	aj = ah & ai
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 2))))
	if aj != ak&ai {
		goto g
	}
	switch aj + -3 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
		b = 1
	}
b:
	m.G0 = y + 16
	if b == 0 {
		k = b
		goto a
	}
	aE = az + 1
	bz = *J(p.Add(a, u(l0)))
	if v(bz) <= v(aE) {
		k = b
		goto a
	}
	x = x + 24
	az = aE
	goto z
n:
	at = *J(p.Add(a, u(l0)))
	bn = *J(p.Add(a, u(l1)))
	if at != bn {
		goto d
	}
	if base.I32_wrap_i64(at) == 0 {
		goto i
	}
	aJ = *I(p.Add(a, v(u(l0))+16))
	q = aJ
E:
	V = *I(p.Add(a, v(u(l1))+16))
	aK = *I(p.Add(a, u(l1)))
	if aK == 0 {
		F = V
		goto k
	}
	r = V
F:
	aL = Fn17640(m, q, r)
	a = m.M
	if aL != 0 {
		F = r
		goto k
	}
	W = 48
	E = r + W
	aM = *I(p.Add(a, v(u(l1))+16))
	aN = *I(p.Add(a, u(l1)))
	if E != aM+aN*W {
		r = E
		goto F
	}
	F = E
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4))) = F
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	aO = *I(p.Add(a, v(u(l1))+16))
	aP = *I(p.Add(a, u(l1)))
	if X == aO+aP*48 {
		goto d
	}
	Y = 24
	c = q + Y
	f = X + Y
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	aa = 7
	ab = Z & aa
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	if ab != ac&aa {
		goto h
	}
	switch ab + -3 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
		g = 1
	}
c:
	m.G0 = s + 16
	if g == 0 {
		goto d
	}
	ar = 48
	ag = q + ar
	a0 = *I(p.Add(a, v(u(l0))+16))
	a1 = *I(p.Add(a, u(l0)))
	if ag == a0+a1*ar {
		goto i
	}
	q = ag
	goto E
h:
	g = 0
	goto c
l:
	g = 1
	goto c
J:
	if (ac|Z)&512 == 0 {
		goto K
	}
	bG = Fn17696(m, c)
	a = m.M
	bH = Fn17696(m, f)
	a = m.M
	g = base.F64_eq(bG, bH)
	goto c
I:
	aZ = Fn17640(m, c, f)
	a = m.M
	g = aZ
	goto c
H:
	av = *J(p.Add(a, u(c)))
	bp = *J(p.Add(a, u(f)))
	if av != bp {
		g = 0
		goto c
	}
	if av == 0 {
		g = 1
		goto c
	}
	w = 0
	aw = 0
L:
	aX = *I(p.Add(a, v(u(c))+16))
	aY = *I(p.Add(a, v(u(f))+16))
	G = Fn17714(m, aX+w, aY+w)
	a = m.M
	if G == 0 {
		g = G
		goto c
	}
	ax = aw + 1
	bq = *J(p.Add(a, u(c)))
	if v(bq) <= v(ax) {
		g = G
		goto c
	}
	w = w + 24
	aw = ax
	goto L
G:
	au = *J(p.Add(a, u(c)))
	bo = *J(p.Add(a, u(f)))
	if au != bo {
		goto h
	}
	if base.I32_wrap_i64(au) == 0 {
		goto l
	}
	aR = *I(p.Add(a, v(u(c))+16))
	t = aR
M:
	Fn17639(m, s+12, f, t)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aS = *I(p.Add(a, v(u(f))+16))
	aT = *I(p.Add(a, u(f)))
	if ad == aS+aT*48 {
		goto h
	}
	ae = 24
	aU = Fn17714(m, t+ae, ad+ae)
	a = m.M
	if aU == 0 {
		goto h
	}
	aq = 48
	af = t + aq
	aV = *I(p.Add(a, v(u(c))+16))
	aW = *I(p.Add(a, u(c)))
	if af == aV+aW*aq {
		goto l
	}
	t = af
	goto M
K:
	br = *J(p.Add(a, u(c)))
	bs = *J(p.Add(a, u(f)))
	g = base.B2i32(br == bs)
	goto c
g:
	b = 0
	goto b
m:
	b = 1
	goto b
D:
	if (ak|ah)&512 == 0 {
		goto N
	}
	bI = Fn17696(m, e)
	a = m.M
	bJ = Fn17696(m, h)
	a = m.M
	b = base.F64_eq(bI, bJ)
	goto b
C:
	bd = Fn17640(m, e, h)
	a = m.M
	b = bd
	goto b
B:
	aB = *J(p.Add(a, u(e)))
	bv = *J(p.Add(a, u(h)))
	if aB != bv {
		b = 0
		goto b
	}
	if aB == 0 {
		b = 1
		goto b
	}
	A = 0
	aC = 0
O:
	bb = *I(p.Add(a, v(u(e))+16))
	bc = *I(p.Add(a, v(u(h))+16))
	K = Fn17714(m, bb+A, bc+A)
	a = m.M
	if K == 0 {
		b = K
		goto b
	}
	aD = aC + 1
	bw = *J(p.Add(a, u(e)))
	if v(bw) <= v(aD) {
		b = K
		goto b
	}
	A = A + 24
	aC = aD
	goto O
A:
	aA = *J(p.Add(a, u(e)))
	bu = *J(p.Add(a, u(h)))
	if aA != bu {
		goto g
	}
	if base.I32_wrap_i64(aA) == 0 {
		goto m
	}
	a5 = *I(p.Add(a, v(u(e))+16))
	z = a5
P:
	Fn17639(m, y+12, h, z)
	a = m.M
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	a6 = *I(p.Add(a, v(u(h))+16))
	a7 = *I(p.Add(a, u(h)))
	if al == a6+a7*48 {
		goto g
	}
	am = 24
	a8 = Fn17714(m, z+am, al+am)
	a = m.M
	if a8 == 0 {
		goto g
	}
	as = 48
	an = z + as
	a9 = *I(p.Add(a, v(u(e))+16))
	ba = *I(p.Add(a, u(e)))
	if an == a9+ba*as {
		goto m
	}
	z = an
	goto P
N:
	bx = *J(p.Add(a, u(e)))
	by = *J(p.Add(a, u(h)))
	b = base.B2i32(bx == by)
	goto b
y:
	bg = *I(p.Add(a, v(u(l0))+16))
	if ao != 0 {
		goto Q
	}
	L = bg
R:
	bh = *I(p.Add(a, v(u(l1))+16))
	if ap != 0 {
		goto S
	}
	N = bh
T:
	if L != N {
		goto U
	}
	O = 1
	goto j
u:
	P = 21 - bA
	goto v
w:
	aF = 21 - bC
	goto x
U:
	bi = Fn9463(m, L, N, base.I32_wrap_i64(P))
	a = m.M
	O = base.B2i32(bi == 0)
	goto j
Q:
	L = l0
	goto R
S:
	N = l1
	goto T
r:
	bE = *J(p.Add(a, u(l0)))
	bF = *J(p.Add(a, u(l1)))
	k = base.B2i32(bE == bF)
	goto a
s:
	if B&32 != 0 {
		bj = *I(p.Add(a, u(l0)))
		l = base.F64_convert_i32_s(bj)
		goto e
	}
	if B&64 != 0 {
		bk = *I(p.Add(a, u(l0)))
		l = base.F64_convert_i32_u(bk)
		goto e
	}
	aG = *J(p.Add(a, u(l0)))
	if B&128 != 0 {
		l = base.F64_convert_i64_s(aG)
		goto e
	}
	l = base.F64_convert_i64_u(aG)
	goto e
t:
	if C&32 != 0 {
		bl = *I(p.Add(a, u(l1)))
		n = base.F64_convert_i32_s(bl)
		goto f
	}
	if C&64 != 0 {
		bm = *I(p.Add(a, u(l1)))
		n = base.F64_convert_i32_u(bm)
		goto f
	}
	aH = *J(p.Add(a, u(l1)))
	if C&128 != 0 {
		n = base.F64_convert_i64_s(aH)
		goto f
	}
	n = base.F64_convert_i64_u(aH)
	goto f
}
func Fn17726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, o, Q, R, T, U, aJ, q, V, aK, r, aL, W, E, aM, aN i
	var F, X, aO, aP, Y, c, f, aQ, s, Z, aa, ab, ac, aR, t, ad i
	var aS, aT, ae, aU, af, aV, aW, w, aX, aY, G, aZ, g, ag, a0, a1 i
	var x, a2, e, a3, h, a4, y, ah, ai, aj, ak, a5, z, al, a6, a7 i
	var am, a8, an, a9, ba, A, bb, bc, K, bd, b, be, ao, bf, ap, bg i
	var L, bh, N, bi, O, B, bj, bk, C, bl, bm, k, aq, ar, as i
	var at, bn, au, bo, av, bp, aw, ax, bq, br, bs, ay, bt, az, aA, bu j
	var aB, bv, aC, aD, bw, bx, by, aE, bz, bA, bB, P, bC, bD, aF, aG j
	var aH, bE, bF j
	var bG, bH, bI, bJ, bK, l, bL, n d
	aI = m.G0
	o = aI - 16
	m.G0 = o
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	R = 7
	T = Q & R
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	if T != U&R {
		goto d
	}
	switch T + -3 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		k = 1
	}
a:
	m.G0 = o + 16
	return k
d:
	k = 0
	goto a
i:
	k = 1
	goto a
q:
	if (U|Q)&512 == 0 {
		goto r
	}
	B = i(*H(p.Add(a, v(u(l0))+22)))
	if B&512 == 0 {
		goto s
	}
	bK = *D(p.Add(a, u(l0)))
	l = bK
e:
	C = i(*H(p.Add(a, v(u(l1))+22)))
	if C&512 == 0 {
		goto t
	}
	bL = *D(p.Add(a, u(l1)))
	n = bL
f:
	k = base.F64_eq(l, n)
	goto a
p:
	bA = j(*S(p.Add(a, v(u(l0))+21)))
	bB = *J(p.Add(a, u(l0)))
	be = i(*H(p.Add(a, v(u(l0))+22)))
	ao = be & 4096
	if ao != 0 {
		goto u
	}
	P = bB
v:
	bC = j(*S(p.Add(a, v(u(l1))+21)))
	bD = *J(p.Add(a, u(l1)))
	bf = i(*H(p.Add(a, v(u(l1))+22)))
	ap = bf & 4096
	if ap != 0 {
		goto w
	}
	aF = bD
x:
	if P == aF {
		goto y
	}
	O = 0
j:
	k = O
	goto a
o:
	ay = *J(p.Add(a, u(l0)))
	bt = *J(p.Add(a, u(l1)))
	if ay != bt {
		k = 0
		goto a
	}
	if ay == 0 {
		k = 1
		goto a
	}
	x = 0
	az = 0
z:
	a2 = *I(p.Add(a, v(u(l0))+16))
	e = a2 + x
	a3 = *I(p.Add(a, v(u(l1))+16))
	h = a3 + x
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	ai = 7
	aj = ah & ai
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 2))))
	if aj != ak&ai {
		goto g
	}
	switch aj + -3 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
		b = 1
	}
b:
	m.G0 = y + 16
	if b == 0 {
		k = b
		goto a
	}
	aE = az + 1
	bz = *J(p.Add(a, u(l0)))
	if v(bz) <= v(aE) {
		k = b
		goto a
	}
	x = x + 24
	az = aE
	goto z
n:
	at = *J(p.Add(a, u(l0)))
	bn = *J(p.Add(a, u(l1)))
	if at != bn {
		goto d
	}
	if base.I32_wrap_i64(at) == 0 {
		goto i
	}
	aJ = *I(p.Add(a, v(u(l0))+16))
	q = aJ
E:
	V = *I(p.Add(a, v(u(l1))+16))
	aK = *I(p.Add(a, u(l1)))
	if aK == 0 {
		F = V
		goto k
	}
	r = V
F:
	aL = Fn17732(m, q, r)
	a = m.M
	if aL != 0 {
		F = r
		goto k
	}
	W = 48
	E = r + W
	aM = *I(p.Add(a, v(u(l1))+16))
	aN = *I(p.Add(a, u(l1)))
	if E != aM+aN*W {
		r = E
		goto F
	}
	F = E
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4))) = F
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	aO = *I(p.Add(a, v(u(l1))+16))
	aP = *I(p.Add(a, u(l1)))
	if X == aO+aP*48 {
		goto d
	}
	Y = 24
	c = q + Y
	f = X + Y
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	aa = 7
	ab = Z & aa
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	if ab != ac&aa {
		goto h
	}
	switch ab + -3 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
		g = 1
	}
c:
	m.G0 = s + 16
	if g == 0 {
		goto d
	}
	ar = 48
	ag = q + ar
	a0 = *I(p.Add(a, v(u(l0))+16))
	a1 = *I(p.Add(a, u(l0)))
	if ag == a0+a1*ar {
		goto i
	}
	q = ag
	goto E
h:
	g = 0
	goto c
l:
	g = 1
	goto c
J:
	if (ac|Z)&512 == 0 {
		goto K
	}
	bG = Fn17733(m, c)
	a = m.M
	bH = Fn17696(m, f)
	a = m.M
	g = base.F64_eq(bG, bH)
	goto c
I:
	aZ = Fn17732(m, c, f)
	a = m.M
	g = aZ
	goto c
H:
	av = *J(p.Add(a, u(c)))
	bp = *J(p.Add(a, u(f)))
	if av != bp {
		g = 0
		goto c
	}
	if av == 0 {
		g = 1
		goto c
	}
	w = 0
	aw = 0
L:
	aX = *I(p.Add(a, v(u(c))+16))
	aY = *I(p.Add(a, v(u(f))+16))
	G = Fn17726(m, aX+w, aY+w)
	a = m.M
	if G == 0 {
		g = G
		goto c
	}
	ax = aw + 1
	bq = *J(p.Add(a, u(c)))
	if v(bq) <= v(ax) {
		g = G
		goto c
	}
	w = w + 24
	aw = ax
	goto L
G:
	au = *J(p.Add(a, u(c)))
	bo = *J(p.Add(a, u(f)))
	if au != bo {
		goto h
	}
	if base.I32_wrap_i64(au) == 0 {
		goto l
	}
	aR = *I(p.Add(a, v(u(c))+16))
	t = aR
M:
	Fn17731(m, s+12, f, t)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aS = *I(p.Add(a, v(u(f))+16))
	aT = *I(p.Add(a, u(f)))
	if ad == aS+aT*48 {
		goto h
	}
	ae = 24
	aU = Fn17726(m, t+ae, ad+ae)
	a = m.M
	if aU == 0 {
		goto h
	}
	aq = 48
	af = t + aq
	aV = *I(p.Add(a, v(u(c))+16))
	aW = *I(p.Add(a, u(c)))
	if af == aV+aW*aq {
		goto l
	}
	t = af
	goto M
K:
	br = *J(p.Add(a, u(c)))
	bs = *J(p.Add(a, u(f)))
	g = base.B2i32(br == bs)
	goto c
g:
	b = 0
	goto b
m:
	b = 1
	goto b
D:
	if (ak|ah)&512 == 0 {
		goto N
	}
	bI = Fn17733(m, e)
	a = m.M
	bJ = Fn17696(m, h)
	a = m.M
	b = base.F64_eq(bI, bJ)
	goto b
C:
	bd = Fn17732(m, e, h)
	a = m.M
	b = bd
	goto b
B:
	aB = *J(p.Add(a, u(e)))
	bv = *J(p.Add(a, u(h)))
	if aB != bv {
		b = 0
		goto b
	}
	if aB == 0 {
		b = 1
		goto b
	}
	A = 0
	aC = 0
O:
	bb = *I(p.Add(a, v(u(e))+16))
	bc = *I(p.Add(a, v(u(h))+16))
	K = Fn17726(m, bb+A, bc+A)
	a = m.M
	if K == 0 {
		b = K
		goto b
	}
	aD = aC + 1
	bw = *J(p.Add(a, u(e)))
	if v(bw) <= v(aD) {
		b = K
		goto b
	}
	A = A + 24
	aC = aD
	goto O
A:
	aA = *J(p.Add(a, u(e)))
	bu = *J(p.Add(a, u(h)))
	if aA != bu {
		goto g
	}
	if base.I32_wrap_i64(aA) == 0 {
		goto m
	}
	a5 = *I(p.Add(a, v(u(e))+16))
	z = a5
P:
	Fn17731(m, y+12, h, z)
	a = m.M
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	a6 = *I(p.Add(a, v(u(h))+16))
	a7 = *I(p.Add(a, u(h)))
	if al == a6+a7*48 {
		goto g
	}
	am = 24
	a8 = Fn17726(m, z+am, al+am)
	a = m.M
	if a8 == 0 {
		goto g
	}
	as = 48
	an = z + as
	a9 = *I(p.Add(a, v(u(e))+16))
	ba = *I(p.Add(a, u(e)))
	if an == a9+ba*as {
		goto m
	}
	z = an
	goto P
N:
	bx = *J(p.Add(a, u(e)))
	by = *J(p.Add(a, u(h)))
	b = base.B2i32(bx == by)
	goto b
y:
	bg = *I(p.Add(a, v(u(l0))+16))
	if ao != 0 {
		goto Q
	}
	L = bg
R:
	bh = *I(p.Add(a, v(u(l1))+16))
	if ap != 0 {
		goto S
	}
	N = bh
T:
	if L != N {
		goto U
	}
	O = 1
	goto j
u:
	P = 21 - bA
	goto v
w:
	aF = 21 - bC
	goto x
U:
	bi = Fn9463(m, L, N, base.I32_wrap_i64(P))
	a = m.M
	O = base.B2i32(bi == 0)
	goto j
Q:
	L = l0
	goto R
S:
	N = l1
	goto T
r:
	bE = *J(p.Add(a, u(l0)))
	bF = *J(p.Add(a, u(l1)))
	k = base.B2i32(bE == bF)
	goto a
s:
	if B&32 != 0 {
		bj = *I(p.Add(a, u(l0)))
		l = base.F64_convert_i32_s(bj)
		goto e
	}
	if B&64 != 0 {
		bk = *I(p.Add(a, u(l0)))
		l = base.F64_convert_i32_u(bk)
		goto e
	}
	aG = *J(p.Add(a, u(l0)))
	if B&128 != 0 {
		l = base.F64_convert_i64_s(aG)
		goto e
	}
	l = base.F64_convert_i64_u(aG)
	goto e
t:
	if C&32 != 0 {
		bl = *I(p.Add(a, u(l1)))
		n = base.F64_convert_i32_s(bl)
		goto f
	}
	if C&64 != 0 {
		bm = *I(p.Add(a, u(l1)))
		n = base.F64_convert_i32_u(bm)
		goto f
	}
	aH = *J(p.Add(a, u(l1)))
	if C&128 != 0 {
		n = base.F64_convert_i64_s(aH)
		goto f
	}
	n = base.F64_convert_i64_u(aH)
	goto f
}
func Fn17791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, d, H, k, e, l, K, L, N, n, c, o, q, f, r, s i
	var O, t, g, P, Q, R, w, x, y, z, S, A, C, D, h, E i
	var T, F, U i
	var V, W j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, u(l0)))
	H = base.I32_div_s(G-d, i(12))
	if u(H) < u(l1) {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	e = base.I32_div_s(k-d, i(12))
	if u(e) < u(l1) {
		goto c
	}
	l = l1
d:
	if l == 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	L = *I(p.Add(a, v(u(l2))+4))
	N = *I(p.Add(a, u(l2)))
	n = l
	c = d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = N
	*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = L
	o = n + -1
	if o != 0 {
		n = o
		c = c + 12
		goto f
	}
e:
	if u(l1) <= u(e) {
		goto g
	}
	q = (l1 - e) * 12
	f = k
	r = q
h:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = V
	s = 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 4))) = O
	t = r + -12
	if t != 0 {
		f = f + 12
		r = t
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = k + q
	return
b:
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	P = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, g, P-g)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
i:
	if 357913942 <= u(l1) {
		goto j
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(Q-R, i(12))
	x = w << 1
	if u(l1) < u(x) {
		goto k
	}
	y = l1
l:
	if u(w) < 178956970 {
		goto m
	}
	z = 357913941
n:
	Fn17805(m, l0, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	C = l1 * 12
	D = C
	h = A
o:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = W
	E = 8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+E)), 0, 4))) = T
	F = D + -12
	if F != 0 {
		D = F
		h = h + 12
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = A + C
	return
c:
	l = e
	goto d
g:
	*I(p.Add(a, v(u(l0))+4)) = d + l1*12
	return
j:
	Fn17806(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = x
	goto l
m:
	z = y
	goto n
a:
	return
}
func Fn17863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, l, n, d, o, q, r, s, e, t, w, x, f, y i
	var g, z, A, C, D, E, F, G i
	if l1 == l2 {
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 97 < c {
		goto d
	}
	switch c + -83 {
	case 0:
		goto e
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if c == 0 {
		goto g
	}
	if c != 68 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	*I(p.Add(a, v(u(l4))+84)) = j | 64
	return l1 + 1
c:
	Fn17824(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = Fn17823(m, l0, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	return E
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	*I(p.Add(a, v(u(l4))+84)) = C | 96
	Fn17872(m, l4, 95)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return l1 + 1
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	*I(p.Add(a, v(u(l4))+80)) = z | 96
	Fn17826(m, l4, 95)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return l1 + 1
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	g = 1
	*I(p.Add(a, v(u(l4))+84)) = y | g
	return l1 + g
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	f = 1
	*I(p.Add(a, v(u(l4))+80)) = x | f
	return l1 + f
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	*I(p.Add(a, v(u(l4))+80)) = w | 64
	return l1 + 1
k:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < q {
		goto l
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	r = *I(p.Add(a, u(l3)))
	e = r
m:
	t = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(t)
	return l1 + 1
g:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < k {
		goto n
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	l = *I(p.Add(a, u(l3)))
	d = l
o:
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(o)
	return l1 + 1
d:
	switch c + -98 {
	case 0:
		goto k
	case 1:
		goto a
	case 2:
		goto j
	default:
	}
	switch c + -115 {
	case 0:
		goto i
	default:
		goto a
	case 4:
		goto h
	}
n:
	n = 1
	*B(p.Add(a, v(u(l3))+11)) = b(n)
	d = l3
	goto o
l:
	s = 1
	*B(p.Add(a, v(u(l3))+11)) = b(s)
	e = l3
	goto m
b:
	return 0
}
func Fn18105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, c, s, t, e, f, w, x, y, g, h, z, k, A, l i
	var B, n, o, C, D, E, d, S, T, U, F, G, H, K, V, L i
	var q, r, N, O, P, Q, W i
	var X, Y, Z, aa j
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, u(l0)))
	if u((R-b)>>3) < u(l3) {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	s = c - b
	if u(l3) <= u(s>>3) {
		goto c
	}
	t = l1 + s
	if c == b {
		goto d
	}
	e = b
	f = l1
e:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = X
	w = 8
	x = f + w
	if x != t {
		e = e + w
		f = x
		goto e
	}
d:
	if t == l2 {
		A = c
		goto f
	}
	y = l1 - b
	g = c
	h = c
g:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(y+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = Y
	z = 8
	k = h + z
	if y+k != l2 {
		g = g + z
		h = k
		goto g
	}
	A = k
f:
	*I(p.Add(a, v(u(l0))+4)) = A
	return
b:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	S = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, d, S-d)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
h:
	if 536870912 <= u(l3) {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, u(l0)))
	F = T - U
	G = F >> 2
	if u(l3) < u(G) {
		goto j
	}
	H = l3
k:
	if u(F) < 2147483640 {
		goto l
	}
	K = 536870911
m:
	Fn17820(m, l0, K)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+4))
	if l1 == l2 {
		Q = L
		goto n
	}
	q = l1
	r = L
o:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aa
	N = 8
	O = r + N
	P = q + N
	if P != l2 {
		q = P
		r = O
		goto o
	}
	Q = O
n:
	*I(p.Add(a, v(u(l0))+4)) = Q
	return
c:
	if l1 == l2 {
		E = b
		goto p
	}
	l = l1
	B = b
	n = b
q:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = Z
	o = 8
	C = B + o
	D = l + o
	if D != l2 {
		l = D
		B = C
		n = n + o
		goto q
	}
	E = C
p:
	*I(p.Add(a, v(u(l0))+4)) = E
	return
i:
	Fn17819(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = G
	goto k
l:
	K = H
	goto m
a:
	return
}
func Fn18110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn18112(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn18111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn18112(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn18183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, C, D, E, g, F, G, H, J, K, L, N, O, P, Q i
	var R, h, d, k, S, l, T, U, V, n, W, X, o, Y, Z, q i
	var aa, c, ab, ac, ad, ae, af, r, e i
	var s, t, w, x, y, z j
	f = 1
	A = Fn12006(m, l0, l1, 0, -1, f, 15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		e = f
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	E = *I(p.Add(a, v(u(l0))+116))
	g = l0 + 44
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 664, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn13022(m, g, H, E, D, 11, 1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = 1
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, v(u(l0))+44))
	Q = Fn18181(m, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+128))
	s = base.I64_extend_i32_u(h+-2) * base.I64_extend_i32_u(Q)
	if u(h) < 2 {
		x = s
		goto d
	}
	d = 4
	k = 1
	t = s
e:
	S = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(S+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4))) = 0
	T = *I(p.Add(a, v(u(l0))+44))
	U = Fn18181(m, l, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = t + base.I64_extend_i32_u(U)
	n = k + 1
	W = *I(p.Add(a, v(u(l0))+128))
	if u(n) < u(W) {
		d = d + 4
		k = n
		t = w
		goto e
	}
	x = w
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 88, 4)))
	y = x * base.I64_extend_i32_u(o)
	if v(y) < 16777217 {
		z = y
		goto f
	}
	Y = 1
	*B(p.Add(a, v(u(l0))+105)) = b(Y)
	z = 16777216
f:
	Z = 31
	*B(p.Add(a, v(u(l0))+104)) = b(Z)
	q = base.I32_wrap_i64(z)
	aa = base.I32_rem_u_s(q, o)
	c = q - aa
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto g
	}
	ab = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ab)
c:
	ae = i(*B(p.Add(a, v(u(l0))+105)))
	if ae != 0 {
		r = 1
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	r = base.B2i32(u(af) < u(c))
h:
	*B(p.Add(a, v(u(l0))+105)) = b(r)
	e = 0
b:
	return e
a:
	return 0
g:
	if !(16777215 < u(c)) {
		ac = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ac)
		goto c
	}
	ad = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ad)
	goto c
}
func Fn18233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, D, c, E, F, h, g, k, G, l, H, J, K, L, N, O i
	var e, n, o, q, r, s, P, Q, t, R, S, w, T, U, x, V i
	var W i
	var d, y, z, A, C j
	_, _ = P, T
	f = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	E = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if F == f {
		w = f
		goto b
	}
	h = 0
	g = h
	k = h
c:
	G = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G+g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 132, 4)))
	d = m.T0[J].(func(*base.Module, i) j)(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+g)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	if O != 0 {
		goto d
	}
	e = base.I32_wrap_i64(d)
	if u(e) < 16777216 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	y = j(v(d) >> 8)
	n = 4
	z = 24
	A = 16
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(y)
	o = base.I32_wrap_i64(j(v(d) >> (uint(A) % 64)))
	q = n
	C = z
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(o)
	r = base.I32_wrap_i64(j(v(d) >> (uint(C) % 64)))
	s = q
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(r)
	P = Fn28767(m, l1, c+12, s, 15060140)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	t = k + 1
	R = *I(p.Add(a, v(u(l0))+128))
	if u(t) < u(R) {
		g = g + 4
		k = t
		goto c
	}
	S = *I(p.Add(a, v(u(l1))+4))
	w = S
b:
	T = Fn28751(m, l1, w, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = Fn13262(m, l0, l1, 0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	W = 1
	*B(p.Add(a, v(u(l0))+106)) = b(W)
i:
	m.G0 = c + 16
	return x
a:
	return 0
e:
	if !(u(e) <= 65535) {
		y = d
		n = 3
		z = 16
		A = 8
		goto f
	}
	if u(e) < 256 {
		r = e
		s = 1
		goto h
	}
	o = e
	q = 2
	C = 8
	goto g
}
func Fn18714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, e, l, n, o, q, r, s, t, w, x, y, z, d i
	var A, C, D, E, F, G, H, K, f, L, N, O, P, Q, g, R i
	var T, U, V j
	_, _, _ = n, r, t
	h = m.G0
	c = h - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = l2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto b
	}
	e = 0
	*B(p.Add(a, v(u(c))+112)) = b(e)
	*I(p.Add(a, v(u(c))+108)) = e
	*I(p.Add(a, v(u(c))+104)) = 15060140
	*J(p.Add(a, v(u(c))+96)) = 0
	Fn28903(m, c+12, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28991(m, c+12, c+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn17281(m, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(c))+96))
	z = *I(p.Add(a, v(u(c))+100))
	d = Fn9782(m, c+12, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn18710(m, c+120, x, d, d, c+116)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < N {
		goto e
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
e:
	Q = i(*B(p.Add(a, v(u(c))+112)))
	if Q != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+108)) = g
	*B(p.Add(a, v(u(c))+112)) = b(g)
	R = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, R)
	a = m.M
b:
	m.G0 = c + 128
	return
a:
	H = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
	if K != 1 {
		goto f
	}
	f = 0
	*I(p.Add(a, v(u(c))+108)) = f
	*B(p.Add(a, v(u(c))+112)) = b(f)
	L = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, L)
	a = m.M
f:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return
c:
	q = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn17281(m, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
d:
	D = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn18817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, K, c, L, l, N, O, P, n, f, Q, s, g, R, S, T i
	var t, U, e, V, W, w, X, Y, x, Z, aa, ab, ac, y, ad, z i
	var A, C, o, E, ae, h, F, af, k, ag, ah, q, G, r i
	var ai d
	var aj j
	H = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(H)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, v(u(l1))+4))
	if u(L-l) < 88 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+4)) = l + 88
	n = l
g:
	if n == 0 {
		goto d
	}
	f = Fn18716(m, n, l1, l0, c+15)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 8))) = 0
	*I(p.Add(a, v(u(f))+72)) = l1
	*I(p.Add(a, u(f))) = 10110020
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4))) = s
	g = f + 72
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	S = Fn18818(m, g, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		r = s
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+76))
	U = *I(p.Add(a, v(u(l0))+80))
	e = t
h:
	if e == t+U<<5 {
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = Fn52155(m, l1, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(Y)
	*I(p.Add(a, v(u(c))+16)) = w
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = ai
	x = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+28)) = x
	Z = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(c))+24)) = Z
	*I(p.Add(a, v(u(c))+20)) = x
	aa = i(*B(p.Add(a, v(u(c))+15)))
	if aa != 0 {
		goto e
	}
	Fn18819(m, g, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = e + 32
	goto h
f:
	N = Fn52150(m, l1, 88)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		n = N
		goto g
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	m.G0 = c + 48
	return r
d:
	r = 0
	goto c
e:
	goto d
b:
	ad = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if z == 0 {
		goto j
	}
	A = 0
	C = z
	o = A
	E = A
k:
	ae = *I(p.Add(a, v(u(g))+4))
	h = ae + o
	F = h + 16
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if af != 1 {
		q = C
		goto l
	}
	k = 0
	*B(p.Add(a, u(F))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4))) = k
	*I(p.Add(a, u(h))) = k
	ah = *I(p.Add(a, v(u(g))+8))
	q = ah
l:
	G = E + 1
	if u(G) < u(q) {
		C = q
		o = o + 32
		E = G
		goto k
	}
	*I(p.Add(a, v(u(g))+8)) = 0
j:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
i:
	ac = i(*B(p.Add(a, v(u(c))+15)))
	if ac != 0 {
		goto m
	}
	y = f
n:
	r = y
	goto c
m:
	y = 0
	goto n
}
func Fn20086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, o, A, q, C, D, E, F, r, G, H, e, K, L i
	var N, c, f, d, g, h, O, l, P, s, Q, R, t, S, T, w i
	var U, V, W, X, n i
	var x j
	y = m.G0
	b = y - 48
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if z != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[6])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = q
c:
	m.G0 = b + 48
	return n
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E-F == 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = D
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		goto c
	}
b:
	return 0
e:
	H = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		n = e
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	f = L + N<<(uint(c)%32)
	d = *I(p.Add(a, v(u(l3))+24))
	g = 6
	h = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(d)>>(uint(g)%32))&h)), 0, 4)))
	l = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d&l<<(uint(c)%32))), 0, 4)))
	s = d + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>(uint(g)%32))&h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+s&l<<(uint(c)%32))), 0, 4)))
	t = d + c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(t)>>(uint(g)%32))&h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+t&l<<(uint(c)%32))), 0, 4)))
	w = d + 3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(w)>>(uint(g)%32))&h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+w&l<<(uint(c)%32))), 0, 4)))
	W = Fn17414(m, e, b+32, P, R, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 10093680
	n = e
	goto c
}
func Fn20088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, o, A, q, C, D, E, F, r, G, H, e, K, L i
	var N, c, f, d, g, h, O, l, P, s, Q, R, t, S, T, w i
	var U, V, W, X, n i
	var x j
	y = m.G0
	b = y - 48
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if z != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[6])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = q
c:
	m.G0 = b + 48
	return n
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E-F == 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = D
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		goto c
	}
b:
	return 0
e:
	H = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		n = e
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	f = L + N<<(uint(c)%32)
	d = *I(p.Add(a, v(u(l3))+24))
	g = 6
	h = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(d)>>(uint(g)%32))&h)), 0, 4)))
	l = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d&l<<(uint(c)%32))), 0, 4)))
	s = d + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>(uint(g)%32))&h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+s&l<<(uint(c)%32))), 0, 4)))
	t = d + c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(t)>>(uint(g)%32))&h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+t&l<<(uint(c)%32))), 0, 4)))
	w = d + 3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(w)>>(uint(g)%32))&h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+w&l<<(uint(c)%32))), 0, 4)))
	W = Fn17414(m, e, b+32, P, R, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 10094472
	n = e
	goto c
}
func Fn20106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, o, A, q, C, D, E, F, r, G, H, e, K, L i
	var N, c, f, d, g, h, O, l, P, s, Q, R, t, S, T, w i
	var U, V, W, X, n i
	var x j
	y = m.G0
	b = y - 48
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if z != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[6])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = q
c:
	m.G0 = b + 48
	return n
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E-F == 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = D
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		goto c
	}
b:
	return 0
e:
	H = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		n = e
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	f = L + N<<(uint(c)%32)
	d = *I(p.Add(a, v(u(l3))+24))
	g = 6
	h = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(d)>>(uint(g)%32))&h)), 0, 4)))
	l = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d&l<<(uint(c)%32))), 0, 4)))
	s = d + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>(uint(g)%32))&h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+s&l<<(uint(c)%32))), 0, 4)))
	t = d + c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(t)>>(uint(g)%32))&h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+t&l<<(uint(c)%32))), 0, 4)))
	w = d + 3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(w)>>(uint(g)%32))&h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+w&l<<(uint(c)%32))), 0, 4)))
	W = Fn17414(m, e, b+32, P, R, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 10096068
	n = e
	goto c
}
func Fn20110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, o, A, q, C, D, E, F, r, G, H, e, K, L i
	var N, c, f, d, g, h, O, l, P, s, Q, R, t, S, T, w i
	var U, V, W, X, n i
	var x j
	y = m.G0
	b = y - 48
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if z != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[6])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = q
c:
	m.G0 = b + 48
	return n
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E-F == 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = D
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		goto c
	}
b:
	return 0
e:
	H = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		n = e
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	f = L + N<<(uint(c)%32)
	d = *I(p.Add(a, v(u(l3))+24))
	g = 6
	h = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(d)>>(uint(g)%32))&h)), 0, 4)))
	l = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d&l<<(uint(c)%32))), 0, 4)))
	s = d + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>(uint(g)%32))&h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+s&l<<(uint(c)%32))), 0, 4)))
	t = d + c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(t)>>(uint(g)%32))&h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+t&l<<(uint(c)%32))), 0, 4)))
	w = d + 3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(w)>>(uint(g)%32))&h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+w&l<<(uint(c)%32))), 0, 4)))
	W = Fn17414(m, e, b+32, P, R, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 10095276
	n = e
	goto c
}
func Fn20112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, o, A, q, C, D, E, F, r, G, H, e, K, L i
	var N, c, f, d, g, h, O, l, P, s, Q, R, t, S, T, w i
	var U, V, W, X, n i
	var x j
	y = m.G0
	b = y - 48
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if z != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[6])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = q
c:
	m.G0 = b + 48
	return n
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E-F == 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = D
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		goto c
	}
b:
	return 0
e:
	H = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		n = e
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	f = L + N<<(uint(c)%32)
	d = *I(p.Add(a, v(u(l3))+24))
	g = 6
	h = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(d)>>(uint(g)%32))&h)), 0, 4)))
	l = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d&l<<(uint(c)%32))), 0, 4)))
	s = d + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>(uint(g)%32))&h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+s&l<<(uint(c)%32))), 0, 4)))
	t = d + c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(t)>>(uint(g)%32))&h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+t&l<<(uint(c)%32))), 0, 4)))
	w = d + 3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(w)>>(uint(g)%32))&h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+w&l<<(uint(c)%32))), 0, 4)))
	W = Fn17414(m, e, b+32, P, R, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 10096864
	n = e
	goto c
}
func Fn20693(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, y, z, A, C, D, f, r, c, E, g, F, G, h, H, k i
	var J, K, s, d, L, t, N, w, O, x, P, e, Q, l, R, S i
	var n, T, U, V, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = Fn20705(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = base.I32_div_u_s(A, i(25))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = C + D
	r = *I(p.Add(a, v(u(l0))+16))
	if u(r) <= u(f) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(E-g) < 1000 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = g + 1000
	h = g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(q+f<<2)), 0, 4))) = h
	if h != 0 {
		goto i
	}
	return 1
a:
	return 0
b:
	return o
c:
	o = 0
	goto b
f:
	k = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	K = i(*B(p.Add(a, v(u(l0))+24)))
	s = i(j(k<<(uint(K)%32)) + j(r))
	d = Fn20706(m, J, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		o = k
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	if u(t) < 25 {
		goto d
	}
	N = base.I32_div_u_s(t, i(25))
	w = N << 2
	if w == 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(l0))+20))
	x = O << 2
	P = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d+x, P+x, w)
d:
	e = *I(p.Add(a, v(u(l0))+28))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	if u(Q-l) < 1000 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = l + 1000
	n = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f<<2)), 0, 4))) = n
	if n == 0 {
		o = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = d
	T = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = T + 25
	U = i(*B(p.Add(a, v(u(l0))+24)))
	V = U + 1
	*B(p.Add(a, v(u(l0))+24)) = b(V)
	goto c
g:
	F = Fn52150(m, c, 1000)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
	goto h
i:
	H = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = H + 25
	goto c
j:
	R = Fn52150(m, e, 1000)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = R
	goto k
}
func Fn20913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, k, G, H, q, r, s, K, L, N, f, g, O, l, P, Q i
	var R, c, d, t, S, w, T, x, U, y, z, A, h, n, V, C i
	var W, X, Y, D, E, e i
	var o j
	F = m.G0
	k = 1
	G = Fn20910(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		e = k
		goto a
	}
	q = l0 + 20
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == 0 {
		goto d
	}
	K = Fn10178(m, s, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		q = r
		goto c
	}
	e = k
a:
	return e
b:
	return 0
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(O-l) < 48 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = l + 48
	c = l
f:
	if c == 0 {
		e = k
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 14814388
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*J(p.Add(a, v(u(c))+24)) = o
	*I(p.Add(a, u(c))) = 10269928
	t = c + 32
	*I(p.Add(a, v(u(c))+36)) = t
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(c))+32)) = S
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(c))+40)) = w
	T = *I(p.Add(a, v(u(l0))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1040, 1))) = b(d)
	*I(p.Add(a, v(u(f))+132)) = c
	if w != 0 {
		goto g
	}
	x = t
h:
	*I(p.Add(a, v(u(c))+36)) = x
	U = *I(p.Add(a, v(u(f))+76))
	if U == 0 {
		e = d
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 524, 4)))
	A = *I(p.Add(a, v(u(f))+64))
	if z == A {
		e = d
		goto a
	}
	h = z
	n = y
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 488, 1))))
	C = 4
	W = V | C
	*B(p.Add(a, v(u(n))+488)) = b(W)
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 1))))
	Y = X | C
	*B(p.Add(a, v(u(h))+56)) = b(Y)
	D = *I(p.Add(a, v(u(h))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 524, 4)))
	if E != A {
		h = E
		n = D
		goto i
	}
	e = d
	goto a
e:
	P = Fn52150(m, g, 48)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto f
	}
	m.ExcPending = 0
	m.G0 = F
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = T
	goto h
}
func Fn22732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn23707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, d, q, g, r, s, f, t, h, w, j, c, x, y, e, k i
	var z, A, l, n, C, D, E, F, G, H, J i
	_, _ = t, x
	o = m.G0
	d = o - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if q != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if g == 2 {
		goto b
	}
	if l1 == g {
		goto b
	}
	r = 0
	*B(p.Add(a, v(u(l0))+56)) = b(r)
a:
	m.G0 = d + 16
	return
b:
	s = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, v(u(l0))+8))
	t = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	h = l0 + 12
e:
	w = *I(p.Add(a, v(u(l0))+16))
	if f < 0 {
		goto f
	}
	j = f
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2+-4)), 0, 4)))
	x = Fn23499(m, l0+4, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	e = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(l0))+44)) = e
	k = -8
	if u(k) < u(e+k) {
		goto i
	}
	z = 0
	*B(p.Add(a, v(u(l0))+56)) = b(z)
	goto a
d:
	h = s
	goto e
f:
	j = w
	goto g
h:
	return
i:
	A = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, v(u(l0))+8))
	if l < 0 {
		goto j
	}
	n = l
k:
	if n != 2 {
		goto l
	}
	if c == 0 {
		goto a
	}
	if e == c {
		goto a
	}
	if c != 7 {
		goto m
	}
	if u(e+-4) < 3 {
		goto a
	}
m:
	C = 0
	*B(p.Add(a, v(u(l0))+56)) = b(C)
	goto a
l:
	if c == 7 {
		goto a
	}
	switch e + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 5, 6:
		goto p
	}
	D = base.B2i32(c != 2)
	if c == 4 {
		goto c
	}
	if l5|D == 0 {
		goto c
	}
	E = 0
	*B(p.Add(a, v(u(l0))+56)) = b(E)
c:
	if c != 2 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = F + 1
	goto a
j:
	n = A
	goto k
p:
	J = 0
	*B(p.Add(a, v(u(l0))+56)) = b(J)
	goto a
o:
	if c == 6 {
		goto a
	}
	H = 0
	*B(p.Add(a, v(u(l0))+56)) = b(H)
	goto a
n:
	if c == 5 {
		goto a
	}
	if l5|base.B2i32(c != 3) == 0 {
		goto a
	}
	G = 0
	*B(p.Add(a, v(u(l0))+56)) = b(G)
	goto a
}
func Fn23740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, o, f, y, g, z, A, l, b, s, q, C, E, F, e i
	var G, K, L, t, N, O, P, Q, r, w, n i
	var R, S, T j
	var U d
	_ = K
	x = m.G0
	c = x - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) <= u(o) {
		b = o
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	g = o
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+1+z)), 0, 1))))
	if A&8 == 0 {
		b = g
		goto d
	}
	l = g + 1
	*I(p.Add(a, u(l0))) = l
	if l != f {
		g = l
		goto f
	}
	b = l
d:
	if u(f) <= u(b) {
		goto a
	}
	if b == 0 {
		goto a
	}
	s = f - b
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if u((q+-48)&255) < 10 {
		goto b
	}
	switch q + -43 {
	case 0, 2:
		goto b
	default:
	}
	if u(s) < 2 {
		goto a
	}
	if q != 46 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if u((C+-48)&255) < 10 {
		goto b
	}
a:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901520, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Fn52207(m, E, F, 26, 64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	K = 0
	L = i(*H(p.Add(a, k[7])))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 2))) = h(L)
	R = *J(p.Add(a, k[8]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = R
	S = *J(p.Add(a, k[9]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = S
	T = *J(p.Add(a, k[10]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = T
	n = 1
c:
	m.G0 = c + 16
	return n
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 92, 4)))
	U = m.T0[O].(func(*base.Module, i, i, i, i, i) d)(m, t, b, s, c+12, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = U
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if Q != 0 {
		n = 1
		goto c
	}
	r = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w == r {
		n = r
		goto c
	}
	*I(p.Add(a, u(l0))) = w
	n = r
	goto c
e:
	return 0
}
func Fn23860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, c, g, C, D, d, E, F, G, k, K, L, N, l, n i
	var o, O, q, r, s, t, w, x, P, Q, R, S, T, U, V, W i
	var y, X, Y, e i
	var z, Z j
	_, _ = V, X
	f = 0
	A = m.G0
	c = A - 432
	m.G0 = c
	g = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 132, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	F = Fn15060(m, l1, 8192, E, d+452, d+456, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = g
		goto b
	}
	k = 0
	K = Fn15134(m, l1, 8192, d, k, -1, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	N = 0
	*B(p.Add(a, v(u(c))+8)) = b(N)
	base.MemoryFill(m, c+20, i(0), i(389))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 654, 1))))
	if u(l+-5) < 4 {
		goto c
	}
	if l != 15 {
		goto d
	}
c:
	n = i(*H(p.Add(a, v(u(d))+648)))
	o = i(*H(p.Add(a, v(u(d))+652)))
	r = n
	s = o
	t = n + o + 1
e:
	w = t & 65535
	if w == 0 {
		goto f
	}
	base.MemoryCopy(m, c+22, d+654, w)
f:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 8))) = z
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = z
	x = 1
	*I(p.Add(a, v(u(c))+412)) = x
	*H(p.Add(a, v(u(c))+20)) = h(s)
	P = i(*H(p.Add(a, v(u(d))+650)))
	*H(p.Add(a, v(u(c))+18)) = h(P)
	Q = Fn23861(m, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		y = x
		goto g
	}
	S = Fn27108(m, l0, l1, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	y = S
g:
	X = Fn23862(m, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = y
b:
	m.G0 = c + 432
	return e
a:
	return 0
d:
	O = i(*H(p.Add(a, v(u(d))+652)))
	q = i(*H(p.Add(a, v(u(d))+648)))
	r = q
	s = O
	t = q
	goto e
h:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn23862(m, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn23924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, s, t, f, g, e, c, w, h, k, l, n, o, x, y i
	var z, q, A, B, b, C, D, E, F, G, H, J, K, L, N, O i
	var P i
	var Q j
	_ = D
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	f = base.I32_div_s(l0-18362016, i(56))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t+f<<2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = *I(p.Add(a, v(u(l1))+16))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if w == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = x + -1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	b = Fn9782(m, d+4, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = Fn24018(m, l0+28, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+f<<2)), 0, 4))) = 0
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < N {
		goto a
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
d:
	if c == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	h = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l1 != l {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if l1 == n {
		goto h
	}
	o = n
i:
	*I(p.Add(a, v(u(l0))+48)) = o
	goto b
h:
	o = 0
	goto i
f:
	F = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < G {
		goto j
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
c:
	return
	goto c
}
func Fn24019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn24241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn24244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn24246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn25110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, G, H, j, J, q, r, K, L, s, N, t, O, P, e i
	var Q, w, x, R, S, y, T, U, V, l, d, W, z, X, h, n i
	var o, A, C, Y, Z, aa, ab, f, D, ac, E, ad, ae, g i
	_, _ = G, Z
	F = m.G0
	c = F - 1552
	m.G0 = c
	G = Fn52139(m, c+1040, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = c + 1040
	J = Fn9478(m, j)
	a = m.M
	q = j + J
	if u(q) <= u(j) {
		goto c
	}
	r = q + -1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != 47 {
		goto c
	}
	L = 0
	*B(p.Add(a, u(r))) = b(L)
c:
	s = Fn52233(m, c+528, c+1040, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s < 0 {
		g = 1
		goto b
	}
	if s == 0 {
		goto g
	}
	e = c + 1040
h:
	Q = Fn9478(m, e)
	a = m.M
	w = e + Q
	if u(w) <= u(e) {
		goto d
	}
	x = w + -1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if R != 47 {
		goto d
	}
	S = 0
	*B(p.Add(a, u(x))) = b(S)
d:
	y = 0
	T = Fn9217(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l1 == 0 {
		g = y
		goto b
	}
	if -1 < T {
		g = y
		goto b
	}
	V = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	d = c + 16
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(W)
	z = l + -120
	if 89 < u(z) {
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 11141184, 4)))
	h = d
	n = X
	o = 511
j:
	if o == 0 {
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(A)
	C = 1
	if A != 0 {
		h = h + C
		n = n + C
		o = o + -1
		goto j
	}
e:
	aa = i(*B(p.Add(a, u(d))))
	if aa == 0 {
		goto l
	}
	ab = Fn9471(m, d, 276951)
	a = m.M
	if ab != 0 {
		goto f
	}
l:
	f = 0
m:
	D = d + f
	if 511 == f {
		goto n
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ac)
	E = f + 1
	if E != 14 {
		f = E
		goto m
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, u(c))) = e
	Fn52178(m, 1010, 0, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 1
b:
	m.G0 = c + 1552
	return g
a:
	return 0
g:
	if l1 != 0 {
		goto o
	}
	t = 0
p:
	O = Fn52175(m, c+1040, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		g = l1
		goto b
	}
	e = c + 528
	goto h
o:
	t = 16
	goto p
i:
	Z = Fn9475(m, l, d, 512)
	a = m.M
	goto e
k:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Y)
	goto e
n:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ad)
	goto f
}
func Fn25422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, F, c, e, k, G, H, K, q, r, l, L, N, O, P, s i
	var Q, R, S, f, n, T, t, w, U, g, V, W, x, X, y, z i
	var Y, Z, o, aa, A, C, d i
	var D, ab, E j
	h = 0
	D = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1166, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = D
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	K = *I(p.Add(a, v(u(k))+8))
	q = *I(p.Add(a, v(u(k))+312))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	*J(p.Add(a, v(u(c))+8)) = D
	r = l0 + 104
	l = l0 + 136
	L = Fn23991(m, l1, e, h, h, h, r, l, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		d = e
		goto a
	}
	O = Fn25419(m, K, l, ab)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		d = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 176, 4)))
	if Q == 0 {
		goto c
	}
	R = Fn26581(m, r, l, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		d = e
		goto a
	}
c:
	f = 0
	n = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1166, 1))) = b(f)
	if H != G {
		d = f
		goto a
	}
	T = i(*B(p.Add(a, v(u(n))+97)))
	if T != 0 {
		d = f
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if t == w {
		d = f
		goto a
	}
	U = *I(p.Add(a, v(u(n))+68))
	g = t
d:
	V = *I(p.Add(a, v(u(l0))+136))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	x = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<(uint(x)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	y = X + g&255<<(uint(x)%32)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	E = 4294967860
	*J(p.Add(a, v(u(c))+16)) = E
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 304, 4)))
	*J(p.Add(a, u(c))) = E
	o = m.T0[Z].(func(*base.Module, i, i, i) i)(m, z, c, U)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	A = base.B2i32(o == 0)
	if o == 0 {
		d = A
		goto a
	}
	*I(p.Add(a, u(y))) = o
	C = g + 1
	if w != C {
		g = C
		goto d
	}
	d = A
a:
	m.G0 = c + 32
	return d
b:
	return 0
}
func Fn25526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, s, b, l, f, g, c, L, N, t, w, O, P, Q, d, x i
	var R, S, T, n, y, U, z, A, V, o, q, C, W, X, D, Y i
	var h, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r, E, e, aj, ak i
	var F, al, am, an, k i
	var G, H j
	_ = Z
	K = m.G0
	s = 32
	b = K - s
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0 + s
	l = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	G = 32
	H = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(G)%64) | H
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(l))) = base.I64_extend_i32_u(c)<<(uint(G)%64) | H
	if c == g {
		goto d
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = 2
	w = L + N<<(uint(t)%32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(c)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c&255<<(uint(t)%32))), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 109, 1))))
	if Q != 1 {
		n = c
		goto b
	}
	d = c + 1
e:
	if g == d {
		goto f
	}
	x = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(d)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+d&255<<2)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 109, 1))))
	if T != x {
		goto g
	}
	d = d + x
	goto e
h:
	y = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, v(u(b))+28))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if y == z {
		goto i
	}
	A = l3 & 512
	V = *I(p.Add(a, v(u(b))+12))
	o = y
	q = V
	C = 1
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	D = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<(uint(D)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Y+o&255<<(uint(D)%32))), 0, 4)))
	if C&1 != 0 {
		goto k
	}
	Z = Fn9813(m, l2, 44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 112, 4)))
	if ac == 0 {
		goto l
	}
	if A != 0 {
		goto a
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 1))))
	if ad&1 != 0 {
		goto a
	}
m:
	Fn13028(m, h, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
n:
	ai = *I(p.Add(a, v(u(b))+16))
	r = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, v(u(b))+24))
	e = ai + 1
o:
	if E == e {
		k = E
		goto p
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	F = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<(uint(F)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+e&255<<(uint(F)%32))), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 109, 1))))
	if an != 0 {
		e = e + 1
		goto o
	}
	k = e + 0
p:
	*I(p.Add(a, v(u(b))+16)) = k
	if k != z {
		o = k
		q = r
		C = 0
		goto j
	}
i:
	m.G0 = b + 32
	return
d:
	goto h
b:
	*I(p.Add(a, v(u(l))+4)) = n
	goto d
g:
	n = d + 0
	goto b
f:
	n = g
	goto b
c:
	return
a:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 220, 4)))
	m.T0[af].(func(*base.Module, i, i, i, i))(m, h, l1, l2, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto n
l:
	if A == 0 {
		goto m
	}
	goto a
	goto a
}
func Fn25653(m *base.Module, l0 int32) {
	a := m.M
	var n, b, g, o, h, q, e, r, s, d, t, f, w, x, y, c i
	var z, A, B, j, C, k, D, l, E, F i
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = b + 4
	if g != h {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
d:
	l = l0 + 8
e:
	*I(p.Add(a, v(u(l0))+12)) = l
	E = *I(p.Add(a, v(u(l0))+4))
	Fn25653(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	q = m.G1
	e = g
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(t-f) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	c = f
h:
	if c != 0 {
		goto i
	}
	z = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 0
j:
	j = *I(p.Add(a, u(e)))
	if j != h {
		e = j
		goto f
	}
	C = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+8)) = C
	k = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = k
	if k == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(b))+8))
	l = D
	goto e
g:
	w = Fn52150(m, d, 8)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto h
	}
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
a:
	return
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	A = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	B = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = B + 1
	goto j
}
func Fn25744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn25745(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn25777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn25796(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var O, P, h, Q, l, R, S, T, c, U, w, V, W, x, y, X i
	var n, Y, Z, aa, ab, f i
	var g, o, z, q, ac, ad, ae, af j
	var k, A, C, E, r, e, ag, s, F, G, H, ah, K, L, N, ai d
	var t d
	O = l4
	P = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = *I(p.Add(a, v(u(h))+4))
	if u(Q-l) < 136 {
		goto c
	}
	*I(p.Add(a, v(u(h))+4)) = l + 136
	c = l
d:
	if c != 0 {
		goto e
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	y = U & -3
f:
	X = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(X)
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = n
	*B(p.Add(a, v(u(c))+121)) = b(n)
	*B(p.Add(a, v(u(c))+120)) = b(O)
	*J(p.Add(a, v(u(c))+112)) = l3
	*J(p.Add(a, v(u(c))+104)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = Z
	aa = i(*B(p.Add(a, v(u(l1))+2)))
	ab = aa&2 | y
	*B(p.Add(a, v(u(c))+2)) = b(ab)
	f = *I(p.Add(a, v(u(c))+96))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	if base.F64_ge(k, d(0)) == n {
		r = d(-1)
		goto a
	}
	ac = *J(p.Add(a, v(u(c))+112))
	A = base.F64_convert_i64_u(ac)
	if base.F64_le(k, A) != 0 {
		r = d(0)
		goto a
	}
	ad = *J(p.Add(a, v(u(c))+104))
	C = base.F64_convert_i64_u(ad)
	if base.F64_gt(k, C) != 0 {
		goto g
	}
	E = k
h:
	r = base.F64_sub(E, A)
a:
	*D(p.Add(a, v(u(c))+56)) = r
	e = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	if base.F64_lt(e, d(0)) == 0 {
		goto i
	}
	ag = *D(p.Add(a, v(u(f))+64))
	*D(p.Add(a, v(u(c))+64)) = ag
	t = d(-1e+12)
b:
	*D(p.Add(a, v(u(c))+72)) = t
	return c
c:
	R = Fn52150(m, h, 136)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		c = R
		goto d
	}
	m.ExcPending = 0
	m.G0 = P
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(w)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = g
	o = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = o
	*J(p.Add(a, v(u(c))+80)) = g
	*J(p.Add(a, v(u(c))+72)) = o
	*J(p.Add(a, v(u(c))+64)) = o
	z = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = z
	*I(p.Add(a, v(u(c))+48)) = w
	*J(p.Add(a, v(u(c))+40)) = g
	q = 1
	*J(p.Add(a, v(u(c))+32)) = q
	*J(p.Add(a, v(u(c))+24)) = q
	*J(p.Add(a, v(u(c))+16)) = z
	*J(p.Add(a, v(u(c))+4)) = g
	V = 255
	*B(p.Add(a, v(u(c))+3)) = b(V)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = g
	W = i(*B(p.Add(a, v(u(c))+2)))
	x = W & -4
	*B(p.Add(a, v(u(c))+2)) = b(x)
	y = x
	goto f
g:
	E = C
	goto h
i:
	s = *D(p.Add(a, v(u(f))+56))
	if base.F64_lt(s, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = e
		t = e
		goto b
	}
	ae = *J(p.Add(a, v(u(c))+104))
	F = base.F64_div(base.F64_convert_i64_u(ae), s)
	G = d(1)
	if base.F64_lt(F, G) != 0 {
		goto k
	}
	H = G
l:
	ah = *D(p.Add(a, v(u(f))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(H, base.F64_sub(ah, e)), e)
	af = *J(p.Add(a, v(u(c))+112))
	K = base.F64_div(base.F64_convert_i64_u(af), s)
	L = d(1)
	if base.F64_lt(K, L) != 0 {
		goto m
	}
	N = L
n:
	ai = *D(p.Add(a, v(u(f))+64))
	t = base.F64_add(base.F64_mul(N, base.F64_sub(ai, e)), e)
	goto b
k:
	H = F
	goto l
m:
	N = K
	goto n
}
func Fn26001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, o, G, q, r, H, g, b, J, h, K, s, t i
	var j, L, k, w, N, x, y, O, z, l, A, P, C, n, D, Q i
	var E, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = c << 3
	e = *I(p.Add(a, u(l2)))
	if c == 0 {
		goto d
	}
	f = e
	o = d
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l1 == G {
		goto b
	}
	q = o + -8
	if q != 0 {
		f = f + 8
		o = q
		goto e
	}
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if u(r) < 2 {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+56))
	g = 1
f:
	b = H + g*20
	if l3 != 0 {
		goto g
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if J != 1 {
		goto a
	}
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	K = *I(p.Add(a, u(b)))
	if K != 1 {
		goto h
	}
	if h != l1 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+8))
	if s == 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	j = t
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = e
	w = d
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L == N {
		goto k
	}
	x = w + -8
	if x == 0 {
		goto a
	}
	k = k + 8
	w = x
	goto j
b:
	return 1
c:
	return 0
a:
	F = g + 1
	if F != r {
		g = F
		goto f
	}
	goto c
h:
	O = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if h != l1 {
		goto l
	}
	if c == 0 {
		goto a
	}
	l = e
	A = d
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if z == P {
		goto b
	}
	C = A + -8
	if C != 0 {
		l = l + 8
		A = C
		goto m
	}
l:
	if c == 0 {
		goto a
	}
	if z != l1 {
		goto a
	}
	n = e
	D = d
n:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if h == Q {
		goto b
	}
	E = D + -8
	if E != 0 {
		n = n + 8
		D = E
		goto n
	}
	goto a
k:
	y = j + 4
	if y == t+s<<2 {
		goto b
	}
	j = y
	goto i
}
func Fn26083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn26124(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, l, o, f, g, q, r, s, h, x, y, z, c, d, b, e i
	var k, A, C, D, E, t, F, G, n, H, K, L i
	var N, O, P, Q j
	w = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 328, 4)))
	if o != 0 {
		n = o
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if q == 3 {
		c = f
		d = f
		b = f
		e = f
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(g))+8))
	if r != s {
		goto d
	}
	h = 0
	c = h
	d = h
	b = h
	e = h
b:
	k = Fn26130(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l))+328)) = k
	if k == 0 {
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if E != 1 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1084, 4)))
	if t == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 216, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4))) = 1
c:
	if b == 0 {
		n = k
		goto a
	}
	P = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = P
	G = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = G
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+12)) = d
	n = k
a:
	H = Fn15298(m, l0, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	return H
f:
	if b == 0 {
		goto h
	}
	Q = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = Q
	L = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = L
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+12)) = d
h:
	return 1
d:
	*I(p.Add(a, v(u(l0))+12)) = s
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(l0))+8)) = y
	z = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = q
	c = z
	d = r
	b = g
	e = x
	goto b
e:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	if b == 0 {
		goto i
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = O
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = D
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+12)) = d
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
g:
	return 0
}
func Fn26312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn26313(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn26528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, d, z, A, e, C, D, E, F, G, H, K, L, N, o, l i
	var O, q, P, Q, c, f, r, s, R, S, t, T, U, V, W, X i
	var Y, w, Z, aa, n, g, ab, h, k, ac, ad, ae, af, ag, ah, ai i
	var aj, ak i
	var x, al, am j
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 280, 4)))
	e = m.T0[A].(func(*base.Module, i) i)(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 2 {
		goto e
	}
	H = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 672, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 54 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = 1
b:
	m.G0 = d + 16
	return
e:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = o
	l = Fn26507(m, l1, l2, d+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	q = Fn9798(m, 168)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	h = 0
	k = o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	*I(p.Add(a, u(l0))) = k
	goto b
a:
	return
f:
	if l3 == 0 {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 116, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 2 {
		goto d
	}
	ag = *I(p.Add(a, u(l3)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 672, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 53 {
		goto d
	}
	*I(p.Add(a, u(d))) = l4 + 1
	Fn52178(m, 3602, 0, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	goto b
g:
	Q = *I(p.Add(a, v(u(d))+12))
	c = Fn12990(m, q)
	a = m.M
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 2147483647
	*I(p.Add(a, v(u(c))+160)) = Q
	*I(p.Add(a, u(c))) = 9917552
	*I(p.Add(a, v(u(c))+116)) = c + 120
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(r)
	al = *J(p.Add(a, v(u(l2))+56))
	*J(p.Add(a, v(u(c))+56)) = al
	s = 64
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(R)
	S = i(*B(p.Add(a, v(u(l2))+98)))
	*B(p.Add(a, v(u(c))+98)) = b(S)
	t = 52
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))) = T
	am = *J(p.Add(a, v(u(l2))+44))
	*J(p.Add(a, v(u(c))+44)) = am
	U = *I(p.Add(a, v(u(l2))+80))
	*I(p.Add(a, v(u(c))+80)) = U
	V = i(*B(p.Add(a, v(u(l2))+104)))
	*B(p.Add(a, v(u(c))+104)) = b(V)
	W = i(*B(p.Add(a, v(u(l2))+107)))
	*B(p.Add(a, v(u(c))+107)) = b(W)
	X = i(*B(p.Add(a, v(u(l2))+109)))
	*B(p.Add(a, v(u(c))+109)) = b(X)
	Y = r | 16
	*B(p.Add(a, v(u(c))+111)) = b(Y)
	*B(p.Add(a, v(u(c))+105)) = b(f)
	*I(p.Add(a, v(u(d))+8)) = c
	w = 0
	Z = Fn25317(m, l1+176, d+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		h = w
		k = w
		goto c
	}
	n = 1
	g = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 103, 1))) = b(n)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if ab != 0 {
		h = g
		k = n
		goto c
	}
	*I(p.Add(a, v(u(l))+16)) = g
	h = g
	k = n
	goto c
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 2
	goto b
}
func Fn26727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, x, y, z, d, A, e, C, D, E i
	var j, F, f, G, H, J, g, K, c, L, N, O, P, Q, R, k i
	var S, T, U, V, W, l, X, h, Y, Z, aa, ab i
	n = 0
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10811816
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l6
	*B(p.Add(a, v(u(l0))+4)) = b(n)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 168, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 252 {
		goto c
	}
	w = *I(p.Add(a, u(l2)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 255 {
		goto d
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(A-e) < 160 {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = e + 160
	j = e
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 308, 4)))
	g = m.T0[J].(func(*base.Module, i) i)(m, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = Fn10623(m, j, l3, l5, l4, 1, 0, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = g
	*I(p.Add(a, u(c))) = 9767332
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if L&16 == 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = N | 128
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 2
	O = *I(p.Add(a, v(u(c))+96))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	Q = base.I32_div_u_s(O, P)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 2
	*I(p.Add(a, u(c))) = 9770204
	if f == 0 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 404, 4)))
	*I(p.Add(a, v(u(f))+404)) = R + 1
h:
	*I(p.Add(a, v(u(l0))+8)) = c
	k = *I(p.Add(a, v(u(l2))+24))
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+36)) = k + 232
	S = *I(p.Add(a, v(u(l0))+8))
	h = S
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 105, 1))))
	if aa != 1 {
		goto b
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))) = b(ab)
b:
	return l0
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 248, 4)))
	l = m.T0[W].(func(*base.Module, i, i, i, i, i, i) i)(m, l2, T, U, l3, l4, 1)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*I(p.Add(a, v(u(l0))+8)) = l
		h = l
		goto i
	}
a:
	return 0
e:
	C = Fn52150(m, d, 160)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		j = C
		goto f
	}
	m.ExcPending = 0
	m.G0 = o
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
func Fn27278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, w, g, P, c, Q, R, S, T, h, j, d, x, l, U i
	var y, V, z, A, W, X, Y, Z, aa, B, ab, C, n, o, e, D i
	var q, ac, E, ad, F, G, ae, af, r, s, f, H, t, ag, J, ah i
	var K, L, ai, aj, N, ak, al, am, an i
	_, _, _, _ = Y, ae, ai, ak
	O = m.G0
	b = O - 560
	m.G0 = b
	if l3 == 2 {
		goto f
	}
	w = 396564
g:
	if l3 != 0 {
		goto h
	}
	g = 378184
i:
	P = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if l4 == P {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 60, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	h = 1366
	j = 0
	d = -40
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 4)))
	if h < l {
		goto b
	}
	if x+l <= h {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	y = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+(h-l)<<(uint(y)%32)+j<<(uint(y)%32))), 0, 4)))
	A = V
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = X
	*I(p.Add(a, v(u(b))+40)) = l4
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = g
	Y = m.T0[R].(func(*base.Module, i, i, i, i, i) i)(m, c, b+48, 512, A, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	if l1 == 2 {
		goto m
	}
	N = l1
n:
	ak = Fn24115(m, l0, 1292, 0, N, b+48, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 72, 4)))
	m.G0 = b + 560
	return base.B2i32(an == 3)
f:
	w = 397532
	goto g
h:
	g = w
	goto i
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 60, 4)))
	if l3 < 0 {
		goto o
	}
	n = 1292
	o = 0
	e = -40
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 4)))
	if n < q {
		goto d
	}
	if D+q <= n {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	E = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+(n-q)<<(uint(E)%32)+o<<(uint(E)%32))), 0, 4)))
	G = ad
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	*I(p.Add(a, u(b))) = g
	ae = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, c, b+48, 512, G, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
r:
	A = 433701
	goto l
b:
	z = d + 4
	if z != 0 {
		j = x + j
		d = z
		goto k
	}
	goto r
a:
	return 0
o:
	r = 1525
	s = 0
	f = -40
s:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 4)))
	if r < t {
		goto e
	}
	if H+t <= r {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	J = 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+(r-t)<<(uint(J)%32)+s<<(uint(J)%32))), 0, 4)))
	L = ah
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l2
	*I(p.Add(a, v(u(b))+16)) = 396564
	ai = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, c, b+48, 512, L, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
u:
	G = 433701
	goto q
d:
	F = e + 4
	if F != 0 {
		o = D + o
		e = F
		goto p
	}
	goto u
v:
	L = 433701
	goto t
e:
	K = f + 4
	if K != 0 {
		s = H + s
		f = K
		goto s
	}
	goto v
m:
	N = 1
	goto n
}
func Fn27293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n j
	var o, c, q, h, d, r, s, t, e, w, x, y, z, A, C, D i
	var E, k, F, G, H, K, L, l, N, O, P, f i
	g = 0
	o = m.G0
	c = o - 592
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = g
	q = m.G1
	h = q + 384
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1432, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	e = Fn27274(m, r, s, t, l1, base.I32_wrap_i64(j(v(n)>>30))&4, c+528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn27277(m, d, c+528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(c))+528))
	if y == 0 {
		goto d
	}
c:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	D = Fn25226(m, c+12, 512, z, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+524)) = D
	k = 1
	F = Fn27278(m, d, k, c+12, 2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = k
		goto b
	}
d:
	H = *I(p.Add(a, u(h)))
	K = *I(p.Add(a, v(u(l0))+8))
	Fn25231(m, H, K, c+528)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6328, 1))) = b(l)
	N = *I(p.Add(a, v(u(d))+1764))
	O = Fn28349(m, N, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = l
		goto b
	}
e:
	f = e
b:
	m.G0 = c + 592
	return f
a:
	return 0
}
func Fn28077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn28128(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, q, g, r, s, t, w, h, x, y, z, A, d, C i
	var D, e, E, f, F, G, H, c, K, L, N i
	var O j
	_ = y
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+120))
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1070, 1))))
	if q&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+100)) = 0
b:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 4))) = g
	*B(p.Add(a, v(u(l0))+625)) = b(g)
	r = i(*B(p.Add(a, v(u(l0))+568)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+172))
	if s == 0 {
		goto a
	}
	O = *J(p.Add(a, v(u(l0))+416))
	if O == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+208))
	if t == 0 {
		goto a
	}
	w = m.G1
	h = w + 384
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = Fn28129(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+208))
	d = *I(p.Add(a, u(h)))
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(E-f) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = f + 8
	c = f
e:
	if c != 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4268, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 0
	return
a:
	return
c:
	return
d:
	F = Fn52150(m, e, 8)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = A
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4268, 4)))
	*I(p.Add(a, v(u(d))+v(k[14]))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4272, 4)))
	*I(p.Add(a, v(u(d))+v(k[15]))) = N + 1
	goto a
}
func Fn29766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, x, z, W, e, X, Y, A, n, B, Z, f, aa, ab, C i
	var E, F, q, ac, g, ad, ae, G, r, H, s, af, h, ag, ah, I i
	var K, o, c, L, N, O, P, Q, R, t, ai, k, aj, ak, S, T i
	var w, al, l, am, an, U, y i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP d
	var aQ, aR, aS, aT, aU, aV, aW, aX d
	V = m.G0
	b = V - 32
	m.G0 = b
	x = 8
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ap
	z = l1 + -16
	W = m.G0
	e = W - 16
	m.G0 = e
	aA = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*D(p.Add(a, u(e))) = aB
	X = Fn29370(m, e+x, e)
	a = m.M
	if X == 0 {
		goto b
	}
	Y = Fn29770(m, b, z)
	a = m.M
	A = Y
c:
	m.G0 = e + 16
	if A != 0 {
		goto d
	}
	n = l0 + 16
e:
	if u(l1) <= u(n) {
		r = n
		goto a
	}
	B = 16
	Z = m.G0
	f = Z - B
	m.G0 = f
	aE = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(f))) = aF
	aa = Fn29370(m, f+8, f)
	a = m.M
	if aa == 0 {
		goto f
	}
	ab = Fn29770(m, b, n)
	a = m.M
	C = ab
g:
	m.G0 = f + 16
	if C == 0 {
		n = n + B
		goto e
	}
	r = n
a:
	if u(l1) <= u(r) {
		K = l1
		goto h
	}
	H = l1
i:
	s = H + -16
	af = m.G0
	h = af - 16
	m.G0 = h
	aM = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aM
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*D(p.Add(a, u(h))) = aN
	ag = Fn29370(m, h+8, h)
	a = m.M
	if ag == 0 {
		goto j
	}
	ah = Fn29770(m, b, s)
	a = m.M
	I = ah
k:
	m.G0 = h + 16
	if I != 0 {
		H = s
		goto i
	}
	K = s
h:
	o = K
	c = r
l:
	if u(o) <= u(c) {
		goto m
	}
	L = 8
	N = b + 24
	O = c + L
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = ar
	P = o + L
	as = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(c))) = at
	au = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(P))) = au
	av = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(o))) = av
	Q = c
n:
	R = 16
	t = Q + R
	ai = m.G0
	k = ai - R
	m.G0 = k
	aQ = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*D(p.Add(a, u(k))) = aR
	aj = Fn29370(m, k+8, k)
	a = m.M
	if aj == 0 {
		goto o
	}
	ak = Fn29770(m, b, t)
	a = m.M
	S = ak
p:
	m.G0 = k + 16
	if S == 0 {
		Q = t
		goto n
	}
	T = o
q:
	w = T + -16
	al = m.G0
	l = al - 16
	m.G0 = l
	aU = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aU
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*D(p.Add(a, u(l))) = aV
	am = Fn29370(m, l+8, l)
	a = m.M
	if am == 0 {
		goto r
	}
	an = Fn29770(m, b, w)
	a = m.M
	U = an
s:
	m.G0 = l + 16
	if U != 0 {
		T = w
		goto q
	}
	o = w
	c = t
	goto l
d:
	E = l0
t:
	F = 16
	q = E + F
	ac = m.G0
	g = ac - F
	m.G0 = g
	aI = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aI
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*D(p.Add(a, u(g))) = aJ
	ad = Fn29370(m, g+8, g)
	a = m.M
	if ad == 0 {
		goto u
	}
	ae = Fn29770(m, b, q)
	a = m.M
	G = ae
v:
	m.G0 = g + 16
	if G == 0 {
		E = q
		goto t
	}
	r = q
	goto a
b:
	aC = *D(p.Add(a, v(u(e))+8))
	aD = *D(p.Add(a, u(e)))
	A = base.F64_lt(aC, aD)
	goto c
f:
	aG = *D(p.Add(a, v(u(f))+8))
	aH = *D(p.Add(a, u(f)))
	C = base.F64_lt(aG, aH)
	goto g
u:
	aK = *D(p.Add(a, v(u(g))+8))
	aL = *D(p.Add(a, u(g)))
	G = base.F64_lt(aK, aL)
	goto v
j:
	aO = *D(p.Add(a, v(u(h))+8))
	aP = *D(p.Add(a, u(h)))
	I = base.F64_lt(aO, aP)
	goto k
m:
	y = c + -16
	if l0 == y {
		goto w
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(l0))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ax
w:
	ay = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = az
	m.G0 = b + 32
	return c
o:
	aS = *D(p.Add(a, v(u(k))+8))
	aT = *D(p.Add(a, u(k)))
	S = base.F64_lt(aS, aT)
	goto p
r:
	aW = *D(p.Add(a, v(u(l))+8))
	aX = *D(p.Add(a, u(l)))
	U = base.F64_lt(aW, aX)
	goto s
}
func Fn30204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, o, C, D, d, E, F, q, g, G, H, f, r, h, I i
	var K, s, e, c, t, w, x, y, z, k, L, N, A, l, O, P i
	var n i
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab j
	B = m.G0
	b = B - 32
	m.G0 = b
	o = 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = R
	C = Fn30197(m, b, l1+-16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	d = l0 + 16
d:
	if u(l1) <= u(d) {
		f = d
		goto b
	}
	E = Fn30197(m, b, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = d + 16
		goto d
	}
	f = d
b:
	if u(l1) <= u(f) {
		s = l1
		goto e
	}
	r = l1
f:
	h = r + -16
	I = Fn30197(m, b, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if I != 0 {
		r = h
		goto f
	}
	s = h
e:
	e = s
	c = f
g:
	if u(e) <= u(c) {
		goto h
	}
	t = 8
	w = b + 24
	x = c + t
	S = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = T
	y = e + t
	U = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(x))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = V
	W = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(y))) = W
	X = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(e))) = X
	z = c
i:
	k = z + 16
	L = Fn30197(m, b, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		z = k
		goto i
	}
	A = e
j:
	l = A + -16
	O = Fn30197(m, b, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		A = l
		goto j
	}
	e = l
	c = k
	goto g
c:
	q = l0
k:
	g = q + 16
	G = Fn30197(m, b, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		q = g
		goto k
	}
	f = g
	goto b
a:
	return 0
h:
	n = c + -16
	if l0 == n {
		goto l
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = Z
l:
	aa = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = ab
	m.G0 = b + 32
	return c
}
func Fn30818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, A, B, C, D, E, F, G, K, b, L, f, g, N, c i
	var k, l, n, o, q, r, s, O, P, t, w, Q, R, x, y, S i
	var T, U, V, W, X, Y, e, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, u(l0)))
	C = base.I32_div_s(A-B, i(104))
	D = Fn30819(m, l0, C+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	K = base.I32_div_s(F-G, i(104))
	b = Fn30820(m, d+12, D, K, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	g = 16
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = k
	*J(p.Add(a, u(c))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = aa
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ac
	l = 40
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = k
	n = 10841320
	*I(p.Add(a, v(u(c))+24)) = n
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ae
	o = 64
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = af
	*I(p.Add(a, v(u(c))+48)) = n
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = ag
	q = 80
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = ah
	r = 88
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = ai
	s = 96
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 2))) = h(O)
	P = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = P + 104
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(b))+4))
	R = base.I32_div_s(w-t, i(-104))
	x = Q + R*104
	Fn30825(m, l0, t, w, x)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = x
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = y
	S = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = S
	*I(p.Add(a, v(u(b))+4)) = y
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = U
	*I(p.Add(a, v(u(b))+8)) = T
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = W
	*I(p.Add(a, v(u(b))+12)) = V
	X = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = X
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn30826(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, Z-e)
	a = m.M
b:
	m.G0 = d + 32
	return Y
a:
	return 0
}
func Fn31134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn31190(m, l5)
	a = m.M
	s = Fn29558(m, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn31189(m, l5)
	a = m.M
	w = Fn29558(m, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn30937(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z + -24
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn31171(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn31223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn31245(m, l5)
	a = m.M
	s = Fn29558(m, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn31244(m, l5)
	a = m.M
	w = Fn29558(m, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn30937(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z + -24
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn30937(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae + -24
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn31271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn31294(m, l5)
	a = m.M
	s = Fn29558(m, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn31293(m, l5)
	a = m.M
	w = Fn29558(m, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn31171(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn31171(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn31738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn31294(m, l5)
	a = m.M
	s = Fn29558(m, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn31293(m, l5)
	a = m.M
	w = Fn29558(m, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn31171(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn31171(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn31831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, K, L, N, o, c, O, P, l, Q, q, r, R, s, t, S i
	var T, U, V, e, b, g, w, h, x, W, y, f, z, X, Y i
	var n, A, C, E, Z d
	var aa, k, F, G j
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	n = *D(p.Add(a, v(u(l2))+48))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	o = l1 * 80
	c = N + o
	aa = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aa
	k = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = k
	*J(p.Add(a, v(u(c))+64)) = k
	*J(p.Add(a, v(u(c))+48)) = k
	*J(p.Add(a, v(u(c))+40)) = k
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(n)
	if K != 0 {
		goto b
	}
	A = n
c:
	*D(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	l = P + o
	Q = *I(p.Add(a, u(l2)))
	switch Q {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	x = l + 32
	W = m.G0
	y = 16
	f = W - y
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = x
	Fn31844(m, f+12)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = x
	Fn31845(m, f+8)
	a = m.M
	m.G0 = f + y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_gt(Z, d(0)) == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = X + 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = l1
h:
	return
b:
	A = base.F64_neg(n)
	goto c
a:
	b = l + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if g != w {
		goto i
	}
	F = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = F
	G = 9218868437227405311
	*J(p.Add(a, v(u(b))+8)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = F
	*J(p.Add(a, v(u(b))+16)) = G
j:
	goto g
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	U = *I(p.Add(a, v(u(l2))+4))
	V = Fn31840(m, T, U)
	a = m.M
	e = V
	goto a
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, v(u(l2))+8))
	if -1 < t {
		goto k
	}
	e = s + 4
	goto a
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < r) {
		e = q + 4
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	e = R + r*24
	goto a
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	e = S + t*24
	goto a
i:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = E
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = E
	*D(p.Add(a, v(u(b))+32)) = C
	h = g + 24
l:
	if h == w {
		goto j
	}
	Fn30812(m, b, h)
	a = m.M
	h = h + 24
	goto l
}
func Fn32434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn31192(m, l5)
	a = m.M
	s = Fn29558(m, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn31191(m, l5)
	a = m.M
	w = Fn29558(m, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn31171(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn30937(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae + -24
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn33166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn33219(m, l5)
	a = m.M
	s = Fn30039(m, l5, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn33218(m, l5)
	a = m.M
	w = Fn30039(m, l5, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn32985(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z + -24
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn33200(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn33250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn33270(m, l5)
	a = m.M
	s = Fn30039(m, l5, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn33269(m, l5)
	a = m.M
	w = Fn30039(m, l5, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn32985(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z + -24
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn32985(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae + -24
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn33295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn33316(m, l5)
	a = m.M
	s = Fn30039(m, l5, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn33315(m, l5)
	a = m.M
	w = Fn30039(m, l5, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+144)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn33200(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn33200(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn33665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, r, P, Q, R, s, t, S, T, U i
	var w, x, e, V, y, z, A, C, W, X, Y, Z, aa, f, ab, ac i
	var ad, ae, af, g i
	var ag, ah, ai, aj, ak, al, am, an j
	var E, ao, F, G, ap, H, aq, ar, K, L, as, N, at, O d
	_ = V
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	k = 16
	l = 24
	n = l3 + h*l
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ah
	c = l3 + h*56
	o = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = an
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn33316(m, l5)
	a = m.M
	s = Fn30039(m, l5, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn33315(m, l5)
	a = m.M
	w = Fn30039(m, l5, S, T, U)
	a = m.M
	if q == 1 {
		x = s
	} else {
		x = w
	}
	e = q * x
	V = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = C
	if s != 0 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = aa
	} else {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if W != 0 {
		} else {
			X = *I(p.Add(a, v(u(l0))+12))
			Fn33200(m, l0, X, l0+16)
			a = m.M
			Y = 1
			*B(p.Add(a, v(u(l0))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l0))+16))
		f = Z
	}
	E = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = base.F64_sub(E, ao)
	G = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	H = base.F64_sub(G, ap)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = af
		K = E
		L = G
	} else {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ab != 0 {
		} else {
			ac = *I(p.Add(a, v(u(l1))+12))
			Fn33200(m, l1, ac, l1+16)
			a = m.M
			ad = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ad)
		}
		ae = *I(p.Add(a, v(u(l1))+16))
		aq = *D(p.Add(a, v(u(l2))+16))
		ar = *D(p.Add(a, v(u(l2))+8))
		g = ae
		K = ar
		L = aq
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	N = base.F64_sub(K, as)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	O = base.F64_sub(L, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn36780(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, w, c, x, l, y, z, n, A, o, C, D, q, g, E, F i
	var r, G, H, K, L, N, O, P, Q, R, S, T, U, V, W, d i
	var X, s, Y, Z, e, aa, t, ab i
	var h, ac, ad, f j
	k = 0
	w = m.G0
	c = w - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*I(p.Add(a, v(u(c))+56)) = k
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	n = m.T0[z].(func(*base.Module, i, i) i)(m, l, c+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, v(u(c))+4)) = o
	if n == o {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	h = 0
	if q != 0 {
		f = h
		goto b
	}
	g = Fn36690(m, c+8, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 664, 4)))
	if g != 0 {
		goto e
	}
	G = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = G
	Fn52178(m, 3037, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	f = h
b:
	e = c + 44
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aa != 1 {
		goto f
	}
	t = 0
	*I(p.Add(a, v(u(e))+12)) = t
	*B(p.Add(a, v(u(e))+16)) = b(t)
	ab = *I(p.Add(a, u(e)))
	Fn9058(m, ab)
	a = m.M
	*J(p.Add(a, u(e))) = 0
f:
	m.G0 = c + 64
	return f
c:
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(U != 0))
	ad = j(*I(p.Add(a, v(u(c))+4)))
	f = ad
	goto b
d:
	Z = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	f = 0
	goto b
a:
	W = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 44
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if X != 1 {
		goto g
	}
	s = 0
	*I(p.Add(a, v(u(d))+12)) = s
	*B(p.Add(a, v(u(d))+16)) = b(s)
	Y = *I(p.Add(a, u(d)))
	Fn9058(m, Y)
	a = m.M
	*J(p.Add(a, u(d))) = 0
g:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return 0
e:
	N = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn36710(m, g, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		R = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(R)
		f = h
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, g, c+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn40039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, S, c, e, f, T, U, o, h, V, W, q, j, X, r i
	var Y, s, t, w, Z, x, aa, y, z, A, ab, C, E, ac, F, ad d
	var ae, af, G, H, k, I, ag, ah, l, J, ai, g, n, K, aj, ak d
	var L, al, am, N, an, O, ao, P, Q d
	R = 0
	S = m.G0
	c = S - 80
	m.G0 = c
	e = c + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(R)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	t = base.F64_sub(Y, s)
	*D(p.Add(a, v(u(e))+8)) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	x = base.F64_sub(w, Z)
	*D(p.Add(a, u(e))) = x
	*D(p.Add(a, v(u(e))+16)) = base.F64_sub(base.F64_mul(s, base.F64_neg(x)), base.F64_mul(t, w))
	f = c + 16
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))) = b(T)
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	z = base.F64_sub(aa, y)
	*D(p.Add(a, v(u(f))+8)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	C = base.F64_sub(A, ab)
	*D(p.Add(a, u(f))) = C
	*D(p.Add(a, v(u(f))+16)) = base.F64_sub(base.F64_mul(y, base.F64_neg(C)), base.F64_mul(z, A))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	ac = *D(p.Add(a, v(u(c))+24))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	ad = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(c))+8)) = base.F64_sub(base.F64_mul(E, ac), base.F64_mul(F, ad))
	ae = *D(p.Add(a, v(u(l1))+8))
	af = *D(p.Add(a, v(u(l2))+8))
	G = d(0.5)
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	k = base.F64_sub(base.F64_mul(base.F64_add(ae, af), G), H)
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	ag = *D(p.Add(a, v(u(l1))+16))
	ah = *D(p.Add(a, v(u(l2))+16))
	l = base.F64_sub(I, base.F64_mul(base.F64_add(ag, ah), G))
	J = base.F64_sub(base.F64_mul(E, k), base.F64_mul(F, l))
	*D(p.Add(a, u(c))) = J
	U = m.G0
	o = 16
	h = U - o
	m.G0 = h
	V = Fn29441(m, c+8, 10889896, h+15)
	a = m.M
	m.G0 = h + o
	if V == 0 {
		g = J
		goto a
	}
	W = m.G0
	q = 16
	j = W - q
	m.G0 = j
	X = Fn29441(m, c, 10889896, j+15)
	a = m.M
	m.G0 = j + q
	if X != 0 {
		r = 0
		goto b
	}
	ai = *D(p.Add(a, u(c)))
	g = ai
a:
	n = *D(p.Add(a, v(u(c))+8))
	if base.F64_gt(base.F64_abs(n), base.F64_abs(g)) == 0 {
		goto c
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	aj = *D(p.Add(a, v(u(c))+16))
	ak = *D(p.Add(a, v(u(c))+48))
	L = *D(p.Add(a, v(u(c))+32))
	al = *D(p.Add(a, v(u(c))+56))
	am = *D(p.Add(a, v(u(c))+24))
	P = base.F64_div(base.F64_sub(base.F64_mul(al, L), base.F64_mul(K, am)), n)
	Q = base.F64_div(base.F64_sub(base.F64_mul(K, aj), base.F64_mul(ak, L)), n)
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8))) = Q
	*D(p.Add(a, v(u(l5))+8)) = P
	r = 1
b:
	m.G0 = c + 80
	return r
c:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	an = *D(p.Add(a, v(u(c))+48))
	O = base.F64_sub(base.F64_mul(base.F64_neg(l), H), base.F64_mul(k, I))
	ao = *D(p.Add(a, v(u(c))+56))
	P = base.F64_div(base.F64_sub(base.F64_mul(ao, O), base.F64_mul(N, k)), g)
	Q = base.F64_div(base.F64_sub(base.F64_mul(N, l), base.F64_mul(an, O)), g)
	goto d
}
func Fn41580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, e, f, x, y, c, g i
	var z j
	var q, h, A, B, k, C, E, F, G, r, H, K, s, l, L, n d
	var t, N, O, P, Q, o d
	w = m.G0
	b = w - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != f {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10890480
	*J(p.Add(a, v(u(b))+20)) = 249108103268
	*I(p.Add(a, v(u(b))+16)) = 743060
	*I(p.Add(a, v(u(b))+12)) = 245681
	Fn40312(m, b+28, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = d(0)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_le(h, q) == 0 {
		goto d
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	o = B
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = o
e:
	m.G0 = b + 32
	return
c:
	y = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return
d:
	c = e
	k = q
f:
	g = c + 24
	if g == f {
		goto g
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	r = base.F64_sub(F, G)
	H = *D(p.Add(a, v(u(c))+8))
	K = *D(p.Add(a, v(u(g))+8))
	s = base.F64_sub(H, K)
	l = base.F64_add(k, base.F64_sqrt(base.F64_add(base.F64_mul(r, r), base.F64_add(base.F64_mul(s, s), d(0)))))
	if base.F64_ge(l, h) == 0 {
		c = g
		k = l
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	n = base.F64_div(base.F64_sub(h, k), base.F64_sub(l, k))
	t = base.F64_sub(d(1), n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = base.F64_add(base.F64_mul(L, n), base.F64_mul(E, t))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	o = base.F64_add(base.F64_mul(N, n), base.F64_mul(C, t))
	goto a
g:
	O = *D(p.Add(a, u(l1)))
	if base.F64_ne(h, O) != 0 {
		goto e
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
	o = Q
	goto a
}
func Fn42317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, k, H, ae, b, af, ag, ah, q, A, ai, aj, r, B, ak, s i
	var al, C j
	var am, E, c, an, w, x, ao, ap, aq, ar, l, as, K, L, F, at d
	var y, z, au, av, aw, ax, f, g, h, N, e, O, n, P, Q, t d
	var R, G, S, T, o, ay, U, V, W, X, az, aA, aB, Y, Z, aa d
	var ab, aC, aD, aE, aF, aG, aH, ac d
	ad = m.G0
	k = ad - 32
	m.G0 = k
	H = Fn9012(m, 352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	b = Fn41958(m, H, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10923200
	am = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = am
	E = *D(p.Add(a, v(u(b))+32))
	c = *D(p.Add(a, v(u(b))+80))
	ah = m.G0
	q = ah - 16
	m.G0 = q
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto g
	}
	if u(A) < 1044816030 {
		l = d(1)
		goto a
	}
	an = Fn11982(m, c, d(0))
	a = m.M
	l = an
a:
	m.G0 = q + 16
	as = Fn9793(m, l, d(4))
	a = m.M
	K = d(1)
	L = base.F64_sub(K, E)
	F = base.F64_sqrt(base.F64_add(base.F64_div(base.F64_mul(E, as), L), K))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = F
	aj = m.G0
	r = aj - 16
	m.G0 = r
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto h
	}
	if u(B) < 1045430272 {
		f = c
		goto b
	}
	at = Fn11985(m, c, d(0), 0)
	a = m.M
	f = at
b:
	m.G0 = r + 16
	g = base.F64_div(f, F)
	C = base.I64_reinterpret_f64(g)
	s = base.I32_wrap_i64(j(v(C)>>32)) & 2147483647
	if u(s) < 1072693248 {
		goto i
	}
	if s+-1072693248|base.I32_wrap_i64(C) != 0 {
		goto j
	}
	o = base.F64_add(base.F64_mul(g, d(1.5707963267948966)), d(7.52316384526264e-37))
c:
	*D(p.Add(a, v(u(b))+304)) = o
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = base.F64_neg(o)
	*J(p.Add(a, v(u(k))+16)) = 0
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8)))
	U = d(1)
	V = *D(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	W = base.F64_mul(d(0), V)
	X = d(0.5)
	az = Fn9793(m, base.F64_div(base.F64_sub(U, W), base.F64_add(W, U)), base.F64_mul(V, X))
	a = m.M
	aA = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), ay), X))
	a = m.M
	*D(p.Add(a, v(u(k))+8)) = base.F64_neg(c)
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	Y = d(1)
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	aa = base.F64_mul(base.F64_neg(f), Z)
	ab = d(0.5)
	aC = Fn9793(m, base.F64_div(base.F64_sub(Y, aa), base.F64_add(aa, Y)), base.F64_mul(Z, ab))
	a = m.M
	aD = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), aB), ab))
	a = m.M
	aE = Fn9283(m, base.F64_div(aD, aC))
	a = m.M
	aF = Fn9283(m, base.F64_div(aA, az))
	a = m.M
	*D(p.Add(a, v(u(b))+312)) = base.F64_sub(aF, base.F64_mul(F, aE))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 8))) = 0
	*I(p.Add(a, u(b))) = 10922724
	aG = *D(p.Add(a, v(u(b))+104))
	aH = *D(p.Add(a, v(u(b))+8))
	ac = base.F64_div(base.F64_mul(base.F64_sqrt(L), base.F64_mul(aG, aH)), base.F64_sub(d(1), base.F64_mul(f, base.F64_mul(E, f))))
	*D(p.Add(a, v(u(b))+328)) = ac
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 8))) = base.F64_mul(o, base.F64_neg(ac))
	m.G0 = k + 32
	return b
f:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn9018(m, H, 352)
	a = m.M
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
e:
	return 0
g:
	if !(u(A) < 2146435072) {
		l = base.F64_sub(c, c)
		goto a
	}
	ai = Fn11984(m, c, q)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	x = *D(p.Add(a, u(q)))
	switch ai & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	ao = Fn11982(m, x, w)
	a = m.M
	l = ao
	goto a
m:
	ar = Fn11985(m, x, w, 1)
	a = m.M
	l = ar
	goto a
l:
	aq = Fn11982(m, x, w)
	a = m.M
	l = base.F64_neg(aq)
	goto a
k:
	ap = Fn11985(m, x, w, 1)
	a = m.M
	l = base.F64_neg(ap)
	goto a
h:
	if !(u(B) < 2146435072) {
		f = base.F64_sub(c, c)
		goto b
	}
	ak = Fn11984(m, c, r)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	z = *D(p.Add(a, u(r)))
	switch ak & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	au = Fn11985(m, z, y, 1)
	a = m.M
	f = au
	goto b
p:
	ax = Fn11982(m, z, y)
	a = m.M
	f = base.F64_neg(ax)
	goto b
o:
	aw = Fn11985(m, z, y, 1)
	a = m.M
	f = base.F64_neg(aw)
	goto b
n:
	av = Fn11982(m, z, y)
	a = m.M
	f = av
	goto b
i:
	if 1071644671 < u(s) {
		goto q
	}
	if u(s+-1048576) < 1044381696 {
		T = g
		goto d
	}
	h = base.F64_mul(g, g)
	o = base.F64_add(base.F64_mul(g, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), g)
	goto c
j:
	o = base.F64_div(d(0), base.F64_sub(g, g))
	goto c
d:
	o = T
	goto c
q:
	N = d(1)
	e = base.F64_mul(base.F64_sub(N, base.F64_abs(g)), d(0.5))
	O = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), N))
	n = base.F64_sqrt(e)
	if u(s) < 1072640819 {
		goto r
	}
	P = base.F64_add(base.F64_mul(n, O), n)
	G = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(P, P), d(-6.123233995736766e-17)))
s:
	if C < 0 {
		goto t
	}
	S = G
u:
	T = S
	goto d
r:
	Q = d(0.7853981633974483)
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	R = base.F64_div(base.F64_sub(e, base.F64_mul(t, t)), base.F64_add(n, t))
	G = base.F64_add(base.F64_sub(base.F64_sub(Q, base.F64_add(t, t)), base.F64_sub(base.F64_mul(base.F64_add(n, n), O), base.F64_sub(d(6.123233995736766e-17), base.F64_add(R, R)))), Q)
	goto s
t:
	S = base.F64_neg(G)
	goto u
}
func Fn44222(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, A, e, C, n, h, o, j, k, D, q, E, F, G, H i
	var J, r, K, L, d, N, O, P, Q, s, R, t, f, S, T, g i
	var U, w, x, y, V, W, X, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if 63 < u(z) {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+200))
	if A != 4 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(l0))+288)) = C
	n = *I(p.Add(a, v(u(e))+4))
	if n == 0 {
		goto e
	}
	h = n
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if o != 0 {
		h = o
		goto f
	}
	q = h
g:
	*I(p.Add(a, v(u(l0))+316)) = q
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 304, 4)))
	if r == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	L = *I(p.Add(a, v(u(c))+56))
	base.MemoryCopy(m, K, L, r)
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	if N != 0 {
		l = 0
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+292))
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 468, 4)))
	s = m.T0[Q].(func(*base.Module, i, i, i) i)(m, d, O, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s != 0 {
		goto j
	}
	*I(p.Add(a, v(u(d))+288)) = 1
j:
	t = 0
	*I(p.Add(a, v(u(d))+260)) = t
	*B(p.Add(a, v(u(d))+177)) = b(t)
	return s
b:
	return l
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 476, 4)))
	g = m.T0[T].(func(*base.Module, i, i) i)(m, f, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = w
	if g != 0 {
		goto k
	}
	x = 2
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = x
	if g == 0 {
		l = 0
		goto b
	}
	y = *I(p.Add(a, v(u(c))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	m.T0[W].(func(*base.Module, i, i, i))(m, y, g, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = g
	goto b
d:
	E = *I(p.Add(a, v(u(l0))+288))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	Fn16211(m, E, F, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
e:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != D {
		j = k
		goto m
	}
	q = k
	goto g
a:
	return 0
k:
	x = w
	goto l
}
func Fn44730(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, k, l, n, o, q, r, s, t, w, x, d, y, e i
	var z, f i
	var A, B, c, C, D, E j
	_ = t
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11012948
	*I(p.Add(a, u(l0))) = 11012504
	g = Fn44732(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), v(A))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11012948
	l = Fn44732(m, l0+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	B = 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), v(B))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 11012948
	q = Fn44732(m, l0+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c
	t = Fn44733(m, l0+80, 1024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return l0
a:
	return 0
b:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11013000
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11012948
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto e
	}
	Fn9058(m, f)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	*J(p.Add(a, v(u(l0))+12)) = 0
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
c:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11013000
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11012948
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 0 {
		goto f
	}
	Fn9058(m, e)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 0
	*J(p.Add(a, v(u(l0))+32)) = 0
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
d:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11013000
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 11012948
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		goto g
	}
	Fn9058(m, d)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 0
	*J(p.Add(a, v(u(l0))+52)) = 0
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto c
}
func Fn44890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var r u
	a := m.M
	var e, s, c, t, w, x, y, g, z, A, d, C, D, E, h, F i
	var k, G, H, K, L, N, O, P, l, f, Q, R, S, T, V, W i
	var X, Y, n, o i
	var q, Z j
	_, _, _, _ = H, O, R, S
	e = 0
	s = m.G0
	c = s - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+76)) = e
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+16)) = 11013200
	*J(p.Add(a, v(u(c))+32)) = q
	*B(p.Add(a, v(u(c))+96)) = b(e)
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = w
	x = Fn44886(m, c+16, c+12, c+108, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+108))
	if x != 0 {
		d = 1
		goto c
	}
	z = Fn44891(m, c, g, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
c:
	C = *I(p.Add(a, v(u(c))+12))
	D = Fn44887(m, c+16, C, g, base.B2i32(d != 0), 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	h = 17710972
	F = i(*B(p.Add(a, base.MemoryEA(m, 17710972, 0, 1))))
	if F&15 != 0 {
		goto d
	}
	k = 0
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if G == k {
		goto e
	}
d:
	H = Fn9547(m, h, 0)
	a = m.M
e:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18380684, 1))) = b(K)
	L = 17711000
	N = *I(p.Add(a, base.MemoryEA(m, 17711000, 0, 4)))
	if N != 0 {
		goto f
	}
	O = Fn9521(m, L, 1)
	a = m.M
g:
	S = Fn9550(m, 17710972)
	a = m.M
b:
	*I(p.Add(a, v(u(c))+16)) = 11013200
	X = *I(p.Add(a, v(u(c))+36))
	if -1 < X {
		goto h
	}
	Y = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, Y)
	a = m.M
h:
	m.G0 = c + 112
	if D != 0 {
		goto i
	}
	n = d
j:
	if d != 0 {
		goto k
	}
	o = n
l:
	return o
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11013200
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, W)
	a = m.M
m:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	return 0
f:
	P = *I(p.Add(a, base.MemoryEA(m, 17711000, 12, 4)))
	if P == 0 {
		goto n
	}
	l = 17711008
o:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, 17711008, 0, 4)))
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != Q {
		goto o
	}
	R = Fn9368(m, l, 1)
	a = m.M
n:
	goto g
i:
	n = -1
	goto j
k:
	o = d
	goto l
}
func Fn44893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, c, h, s, l, t, w, x, y, e, z, A, f, C, D i
	var E, F, n, G, H, g, o, K, L, N, O, P, Q, R, S i
	var q, T, V j
	_, _, _ = w, K, N
	d = 0
	r = m.G0
	c = r - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l1
	*I(p.Add(a, v(u(c))+88)) = d
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, u(c))) = 11013200
	*J(p.Add(a, v(u(c))+16)) = q
	*B(p.Add(a, v(u(c))+80)) = b(d)
	h = 17711052
	s = i(*B(p.Add(a, base.MemoryEA(m, 17711052, 0, 1))))
	if s&15 != 0 {
		goto b
	}
	l = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if t == l {
		goto c
	}
b:
	w = Fn9547(m, h, 0)
	a = m.M
c:
	x = Fn44886(m, c, c+92, c+88, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+92))
	if x == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(c))+88))
	g = 1
	o = z
e:
	K = Fn44887(m, c, e, o, base.B2i32(g != 0), 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9550(m, 17711052)
	a = m.M
	*I(p.Add(a, u(c))) = 11013200
	R = *I(p.Add(a, v(u(c))+20))
	if -1 < R {
		goto f
	}
	S = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, S)
	a = m.M
f:
	m.G0 = c + 96
	return g
a:
	O = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11013200
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if -1 < P {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn9058(m, Q)
	a = m.M
g:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
d:
	A = 0
	T = *J(p.Add(a, base.MemoryEA(m, 0, 14770768, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4316, 8))) = T
	f = *I(p.Add(a, v(u(e))+v(k[16])))
	if f == A {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(3300), 4))), u(E))
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6096, 4))) = 0
	n = *I(p.Add(a, v(u(c))+88))
	G = Fn44894(m, c, n, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
	o = n
	goto e
}
func Fn45019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, f, r, g, s, t, l, w, x, y, z, A, n, c, C i
	var e, D, E, F i
	var G, o j
	_, _, _ = t, y, F
	q = m.G0
	d = q - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 441
	*I(p.Add(a, v(u(d))+8)) = 510618
	*I(p.Add(a, v(u(d))+4)) = 17711096
	f = 17711096
	r = i(*B(p.Add(a, base.MemoryEA(m, 17711096, 0, 1))))
	if r&15 != 0 {
		goto a
	}
	g = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if s == g {
		goto b
	}
a:
	t = Fn9547(m, f, 0)
	a = m.M
b:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*B(p.Add(a, u(l0))) = b(l)
	Fn45018(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	A = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if C == 3 {
		goto d
	}
e:
	E = 0
	*B(p.Add(a, v(u(l0))+2)) = b(E)
	F = Fn9550(m, 17711096)
	a = m.M
	m.G0 = d + 16
	return
c:
	x = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = Fn12971(m, d+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
f:
	return
g:
	D = 0
	*B(p.Add(a, v(u(n))+v(k[17]))) = b(D)
	goto e
d:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = e
	*I(p.Add(a, v(u(c))+588)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*H(p.Add(a, v(u(c))+68)) = h(e)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = o
	*I(p.Add(a, v(u(c))+72)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = e
	goto g
}
func Fn45081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn45201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn46034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, n, c, d, o, q, r, s, t, w, x, y, g, z, A, C i
	var D, E, F, G, H, K, L, N, O, P, Q, h, R, T, U, V i
	var f, W, k, X, Y, l, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak i
	var al, am j
	_, _, _, _ = s, A, W, X
	e = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	d = Fn45321(m, c+12, 11)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		h = e
		goto b
	}
	q = Fn45350(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	s = Fn7950(m, c+64, 1213843, 87)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 1
	*B(p.Add(a, u(l5))) = b(w)
	x = *I(p.Add(a, v(u(c))+64))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if y < 0 {
		goto d
	}
	g = c + 64
e:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = 90817
	Fn52178(m, 3200, 0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	V = *I(p.Add(a, v(u(c))+64))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	W = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	k = c + 64
h:
	X = Fn9465(m, l2, k)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+68))
	if f < 0 {
		goto i
	}
	l = f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < Z {
		goto k
	}
	aa = *I(p.Add(a, v(u(d))+36))
	ab = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
k:
	ac = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < ac {
		goto l
	}
	ad = *I(p.Add(a, v(u(d))+20))
	ae = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
l:
	af = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < af {
		goto m
	}
	ag = *I(p.Add(a, v(u(d))+8))
	ah = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
m:
	ai = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < ai {
		goto n
	}
	aj = *I(p.Add(a, v(u(c))+64))
	ak = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
n:
	m.G0 = c + 80
	return l2
b:
	R = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(h) {
		goto o
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	Fn9018(m, T, U&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	return 0
a:
	D = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < E {
		goto p
	}
	F = *I(p.Add(a, v(u(d))+36))
	G = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, F, G&2147483647)
	a = m.M
p:
	H = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < H {
		goto q
	}
	K = *I(p.Add(a, v(u(d))+20))
	L = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, K, L&2147483647)
	a = m.M
q:
	N = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, v(u(d))+8))
	P = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	h = Q
	goto b
c:
	A = Fn7950(m, c+64, 1102141, 71)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
d:
	g = x
	goto e
g:
	k = V
	goto h
i:
	l = Y
	goto j
}
func Fn46315(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, b, C, D, e, s, E, f, t, F, g, w, d, x, h i
	var y, l, G, n, o, H, q, r, K, L, N, O, P, Q, R, z i
	var S j
	_, _, _ = K, O, Q
	A = m.G0
	c = A - 32
	m.G0 = c
	if u(l0+-1) < 3 {
		z = l0
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	s = Fn64572(m, D, 65536, e, e)
	a = m.M
	if s == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 1
d:
	E = *I(p.Add(a, u(b)))
	f = 0
	t = Fn64572(m, E, 2, f, f)
	a = m.M
	if t == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10004
e:
	F = *I(p.Add(a, u(b)))
	g = 0
	w = Fn64572(m, F, 128, g, g)
	a = m.M
	if w == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 65
f:
	d = 31
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 1))))
	if x == 47 {
		goto b
	}
	if x == 92 {
		goto b
	}
	h = -1
	y = d + h
	if y != h {
		d = y
		goto g
	}
	l = h
h:
	G = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, G, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 30 - l
	*I(p.Add(a, u(o))) = l + 505053
i:
	H = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, H, 256, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 14
	*I(p.Add(a, u(r))) = 103419
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 263571
	K = Fn9627(m, b, 10004, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto k
	}
	Q = Fn9629(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = 2
c:
	m.G0 = c + 32
	return z
a:
	return 0
b:
	l = d
	goto h
k:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn9629(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn46316(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, b, C, D, e, s, E, f, t, F, g, w, d, x, h i
	var y, l, G, n, o, H, q, r, K, L, N, O, P, Q, R, z i
	var S j
	_, _, _ = K, O, Q
	A = m.G0
	c = A - 32
	m.G0 = c
	if u(l0+-1) < 2 {
		z = l0
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	s = Fn64572(m, D, 65536, e, e)
	a = m.M
	if s == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 1
d:
	E = *I(p.Add(a, u(b)))
	f = 0
	t = Fn64572(m, E, 2, f, f)
	a = m.M
	if t == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10004
e:
	F = *I(p.Add(a, u(b)))
	g = 0
	w = Fn64572(m, F, 128, g, g)
	a = m.M
	if w == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 108
f:
	d = 31
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 1))))
	if x == 47 {
		goto b
	}
	if x == 92 {
		goto b
	}
	h = -1
	y = d + h
	if y != h {
		d = y
		goto g
	}
	l = h
h:
	G = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, G, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 30 - l
	*I(p.Add(a, u(o))) = l + 505053
i:
	H = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, H, 256, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 21
	*I(p.Add(a, u(r))) = 267183
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 263571
	K = Fn9627(m, b, 10004, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto k
	}
	Q = Fn9629(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = 1
c:
	m.G0 = c + 32
	return z
a:
	return 0
b:
	l = d
	goto h
k:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn9629(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn46320(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, b, C, D, e, s, E, f, t, F, g, w, d, x, h i
	var y, l, G, n, o, H, q, r, K, L, N, O, P, Q, R, z i
	var S j
	_, _, _ = K, O, Q
	A = m.G0
	c = A - 32
	m.G0 = c
	if u(l0+-1) < 3 {
		z = l0
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	s = Fn64572(m, D, 65536, e, e)
	a = m.M
	if s == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 1
d:
	E = *I(p.Add(a, u(b)))
	f = 0
	t = Fn64572(m, E, 2, f, f)
	a = m.M
	if t == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10004
e:
	F = *I(p.Add(a, u(b)))
	g = 0
	w = Fn64572(m, F, 128, g, g)
	a = m.M
	if w == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 92
f:
	d = 31
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 1))))
	if x == 47 {
		goto b
	}
	if x == 92 {
		goto b
	}
	h = -1
	y = d + h
	if y != h {
		d = y
		goto g
	}
	l = h
h:
	G = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, G, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 30 - l
	*I(p.Add(a, u(o))) = l + 505053
i:
	H = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, H, 256, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 21
	*I(p.Add(a, u(r))) = 102867
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 263571
	K = Fn9627(m, b, 10004, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto k
	}
	Q = Fn9629(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = 2
c:
	m.G0 = c + 32
	return z
a:
	return 0
b:
	l = d
	goto h
k:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn9629(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn46531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, s, c, t, n, w, x, y, z, A, l, C, o, D, E, F i
	var G, H, J, K, d, L, e, N, f, O, P, Q, R, T, U, V i
	var W, X, Y, Z, q, aa, ab, ac, ad, r, g i
	var ae, af j
	_, _ = C, F
	h = 0
	s = m.G0
	c = s - 240
	m.G0 = c
	if l1 == h {
		g = h
		goto b
	}
	if l2 == 0 {
		g = h
		goto b
	}
	t = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	w = *I(p.Add(a, k[19]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, n, w, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		g = t
		goto b
	}
	l = c + 32
	C = Fn9465(m, l, l2)
	a = m.M
	o = *I(p.Add(a, k[20]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, o, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn46588(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, k[19]))
	d = Fn11138(m, c+20, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = Fn11138(m, c+8, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	f = Fn46532(m, H, d, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto e
	}
	X = *I(p.Add(a, u(e)))
	Fn9058(m, X)
	a = m.M
e:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto f
	}
	Z = *I(p.Add(a, u(d)))
	Fn9058(m, Z)
	a = m.M
f:
	q = 0
	if f == q {
		r = q
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = ac
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(r)
	g = base.B2i32(f != 0)
b:
	m.G0 = c + 240
	return g
a:
	return 0
c:
	T = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < U {
		goto h
	}
	V = *I(p.Add(a, u(d)))
	Fn9058(m, V)
	a = m.M
h:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
d:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto i
	}
	R = *I(p.Add(a, u(e)))
	Fn9058(m, R)
	a = m.M
i:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto c
}
func Fn47122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn48527(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var y, b, c, z, A, B, C, d, D, k, E, F, G, l, H, h i
	var n, f, o, K, q, e, r, L, s, N, t, O, g, P, Q, w i
	var R, S, T, U, V, W, X, Y, Z, aa, x, ab, ac i
	var ad, ae, af, ag j
	_, _ = W, ab
	y = m.G0
	b = y - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = -1
	c = Fn46828(m, b+16, l0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn47146(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		x = 1
		goto g
	}
	d = Fn48526(m, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = Fn48523(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	l = m.T0[G].(func(*base.Module, i) i)(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	h = c + 16
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if n == 0 {
		goto d
	}
	f = n
	o = h
h:
	K = Fn25398(m, f+16, l)
	a = m.M
	q = base.I32_extend8_s(K)
	if q < 0 {
		goto i
	}
	e = f
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(q)>>29)&4)), 0, 4)))
	if r != 0 {
		f = r
		o = e
		goto h
	}
	if e == h {
		goto d
	}
	L = Fn25398(m, l, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		s = e
		goto k
	}
d:
	s = h
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	t = Fn47999(m, N, d, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(b))+12))
	if t != 0 {
		goto l
	}
	if g == 0 {
		goto f
	}
	ad = Fn48525(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	*J(p.Add(a, u(l3))) = ad
m:
	Fn9018(m, g, 4)
	a = m.M
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	m.T0[Z].(func(*base.Module, i))(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = t
g:
	ab = Fn46829(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.G0 = b + 64
	return x
l:
	if g == 0 {
		goto f
	}
	goto m
b:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn46829(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
a:
	return 0
c:
	R = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto n
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	m.T0[T].(func(*base.Module, i))(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
i:
	e = o
	goto j
e:
	Q = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if w == 0 {
		goto o
	}
	Fn9018(m, w, 4)
	a = m.M
o:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn51931(m *base.Module) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C i
	var D, E, F j
	_, _, _, _, _, _, _ = d, f, l, q, s, w, B
	c = m.G0
	b = c - 80
	m.G0 = b
	base.MemoryCopy(m, b+24, i(11135332), i(44))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 11
	*I(p.Add(a, v(u(b))+72)) = b + 24
	D = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = D
	d = Fn46662(m, 18389892, b+8, b+23)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn9255(m, 22490, 0, 1024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389908, 8))) = 0
	*I(p.Add(a, k[21])) = 18389908
	l = Fn9255(m, 22491, h, 1024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18389916, 4))) = 18389920
	*J(p.Add(a, base.MemoryEA(m, 0, 18389920, 8))) = 0
	q = Fn9255(m, 22492, o, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn11138(m, 18389932, 9359917)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9255(m, 22493, 0, 1024)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389944, 8))) = 0
	z = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = z
	E = *J(p.Add(a, k[23]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, 0, 18389952, 4))) = y
	F = *J(p.Add(a, k[24]))
	*J(p.Add(a, v(u(b))+24)) = F
	Fn45329(m, 18389944, b+24, b+44, 5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9255(m, 22494, 0, 1024)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn52053(m *base.Module, l0 int32, l1 int32) int32 {
	var B u
	a := m.M
	var b, c, f, g, h, j, l, n, d, o, e, C, q, r, s, t i
	var w, x, y, z, D, A, E i
	b = 16
	c = 5
a:
	f = c + -1
	g = b + -4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[25]))), 0, 4)))
	if u(l1) < u(h) {
		b = g
		c = f
		goto a
	}
	j = l1 - h
	l = l0 + g
	if c+-2 < 1 {
		y = l
		z = j
		goto b
	}
	n = l
	d = j
	o = f
	e = b + 11140556
c:
	B++
	if B&8191 == 0 {
		base.SpinRelax()
	}
	C = 0
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if q == C {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = base.I32_div_u_s(d, r)
	t = d - s*r
	w = q + s<<2
	x = o + -1
	if 1 < x {
		n = w
		d = t
		o = x
		e = e + -4
		goto c
	}
	y = w
	z = t
b:
	D = 0
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	if A != D {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		return A + E*z
	}
d:
	return 0
}
func Fn52132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+12 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn52194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, d, o, s, K, g, t, w, x, L, N, O, P, l, c, Q i
	var y, R, n, q, r, z, A, S, T, U, V, j, C, W, D, X i
	var Y, Z, E, aa, ab, e, F, G, f i
	_ = T
	J = m.G0
	d = J - 144
	m.G0 = d
	o = -1
	if l1 == 0 {
		f = o
		goto a
	}
	s = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18399648, 1))))
	if K == s {
		goto f
	}
	g = s
g:
	t = l0 + g
	if l1+-1 == g {
		goto h
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	if w != 0 {
		g = g + 1
		goto g
	}
i:
	f = 0
a:
	m.G0 = d + 144
	return f
f:
	if l1 == 1 {
		f = o
		goto a
	}
	L = Fn9204(m, l0, l1+-2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if l2&16 == 0 {
		goto c
	}
	if L != 0 {
		goto c
	}
	O = m.G1
	P = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+496)), 0, 4))) = l
	c = d + 16
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	y = l + -120
	if 89 < u(y) {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 11141184, 4)))
	n = c
	q = R
	r = 127
k:
	if r == 0 {
		goto l
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		n = n + A
		q = q + A
		r = r + -1
		goto k
	}
d:
	U = i(*B(p.Add(a, u(c))))
	if U == 0 {
		goto m
	}
	V = Fn9471(m, c, 276951)
	a = m.M
	if V != 0 {
		goto e
	}
m:
	j = 0
n:
	C = c + j
	if 127 == j {
		goto o
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(W)
	D = j + 1
	if D != 14 {
		j = D
		goto n
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	*I(p.Add(a, u(d))) = l
	Fn52178(m, 16, 0, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = o
	goto a
h:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(x)
	f = x
	goto a
b:
	return 0
c:
	Z = Fn9478(m, l0)
	a = m.M
	E = l0 + Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-1)), 0, 1))))
	if aa == 47 {
		goto p
	}
	ab = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))) = h(ab)
p:
	e = 0
q:
	if e == 511 {
		goto r
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[26]))), 0, 1))) = b(F)
	if F == 0 {
		goto i
	}
	e = e + 1
	goto q
j:
	T = Fn9475(m, l, c, 128)
	a = m.M
	goto d
l:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(S)
	goto d
o:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(X)
	goto e
r:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[26]))), 0, 1))) = b(G)
	f = G
	goto a
}
func Fn52195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, r, F, l, s, G, J, K, g, e, L, t, N, j, n i
	var o, w, x, O, P, Q, R, f, y, S, z, T, U, A, q, C i
	var c, D, V, W, X, Y, Z i
	_ = P
	E = m.G0
	d = E - 144
	m.G0 = d
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r == 0 {
		goto g
	}
	if r != 47 {
		l = l0
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if F != 0 {
		l = l0
		goto c
	}
g:
	l = 1089853
c:
	s = Fn9201(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if s == 0 {
		goto h
	}
	J = m.G1
	K = m.G4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J+496)), 0, 4))) = g
	if l1&16 == 0 {
		goto a
	}
	e = d + 16
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(L)
	t = g + -120
	if 89 < u(t) {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11141184, 4)))
	j = e
	n = N
	o = 127
j:
	if o == 0 {
		goto k
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(w)
	x = 1
	if w != 0 {
		j = j + x
		n = n + x
		o = o + -1
		goto j
	}
e:
	Q = i(*B(p.Add(a, u(e))))
	if Q == 0 {
		goto l
	}
	R = Fn9471(m, e, 276951)
	a = m.M
	if R != 0 {
		goto f
	}
l:
	f = 0
m:
	y = e + f
	if 127 == f {
		goto n
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(S)
	z = f + 1
	if z != 14 {
		f = z
		goto m
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	*I(p.Add(a, v(u(d))+4)) = g
	*I(p.Add(a, u(d))) = l0
	Fn52178(m, 17, 0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
a:
	m.G0 = d + 144
	return s
h:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	q = l0
o:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if C == 126 {
		goto p
	}
	if C != 47 {
		goto b
	}
	c = 0
q:
	if c == 511 {
		goto r
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 1))) = b(D)
	if D != 0 {
		c = c + 1
		goto q
	}
s:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 1))))
	if Y == 47 {
		goto a
	}
	Z = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 2))) = h(Z)
	goto a
d:
	return 0
i:
	P = Fn9475(m, g, e, 128)
	a = m.M
	goto e
k:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(O)
	goto e
n:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(T)
	goto f
r:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 1))) = b(X)
	goto s
b:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18399648, 1))) = b(W)
	goto a
p:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if V != 47 {
		goto b
	}
	if A != 0 {
		q = A
		goto o
	}
	goto b
	goto b
}
func Fn52198(m *base.Module, l0 int32) {
	a := m.M
	var z, c, A, C, d, e, n, o, f, D, E, q, F, r, s, G i
	var H, J, K, L, t, g, w, N, O, P, h, Q, R, S, j, x i
	var l, y, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	_, _, _, _, _, _, _, _ = H, X, Y, Z, aa, ab, ac, ad
	z = m.G0
	c = z - 528
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18399592, 1))))
	if A != 1 {
		goto c
	}
	C = 0
	d = *I(p.Add(a, k[28]))
	if d == C {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == n {
		q = e
		goto f
	}
	o = n
g:
	f = o + -8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if f != e {
		o = f
		goto g
	}
	E = *I(p.Add(a, u(d)))
	q = E
f:
	*I(p.Add(a, v(u(d))+4)) = e
	Fn9058(m, q)
	a = m.M
e:
	Fn9018(m, d, 16)
	a = m.M
d:
	if l0&1 == 0 {
		goto b
	}
	F = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18400676, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18400680, 4)))
	if r|s == F {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	G = *I(p.Add(a, k[35]))
	H = Fn9423(m, c+16, 512, G, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn52210(m, 19, c+16, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = 0
	t = *I(p.Add(a, k[29]))
	if t == L {
		goto h
	}
	g = t
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if w != 0 {
		g = w
		goto i
	}
h:
	N = 0
	*I(p.Add(a, k[30])) = 14844556
	*I(p.Add(a, k[29])) = N
	Fn65214(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	h = *I(p.Add(a, k[31]))
	if h == P {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	j = 0
	*I(p.Add(a, k[32])) = j
	*I(p.Add(a, k[31])) = j
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18400688, 4)))
	if x == j {
		goto k
	}
	l = x
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, l)
	a = m.M
	if y != 0 {
		l = y
		goto l
	}
k:
	T = 0
	*I(p.Add(a, k[33])) = T
	U = *I(p.Add(a, k[34]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 92, 4)))
	m.T0[V].(func(*base.Module))(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9544(m, 18400788)
	a = m.M
	Y = Fn9544(m, 18400816)
	a = m.M
	Z = Fn9544(m, 18400844)
	a = m.M
	aa = Fn9544(m, 18400732)
	a = m.M
	ab = Fn9544(m, 18400704)
	a = m.M
	ac = Fn9544(m, 18400760)
	a = m.M
	ad = Fn9544(m, 18400872)
	a = m.M
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))) = b(ae)
	af = 0
	*B(p.Add(a, k[36])) = b(af)
c:
	m.G0 = c + 528
	return
a:
	return
}
func Fn52315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, t, j, k, c, g, w, x, l, y, K, z, L, A, N, B i
	var C, h, d, O, n, o, D, E, q, r, e, F, G, b, H, J i
	var P, s i
	_ = O
	f = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	if t == j {
		q = f
		r = f
		e = f
		goto f
	}
	k = 0
	c = l2 + 4
	g = t
	w = k
	x = k
	l = k
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if y == 0 {
		goto h
	}
	z = g + y
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	A = m.T0[L].(func(*base.Module, i, i, i) i)(m, l5, z, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto j
	}
	if A != 0 {
		h = l
		d = A
		goto b
	}
	if 7 < u(l4) {
		goto c
	}
	B = i(1) << (uint(l4) % 32)
	if B&19 != 0 {
		goto k
	}
	if B&192 != 0 {
		goto l
	}
	if l4 != 3 {
		goto c
	}
	h = l
	d = -1
b:
	O = base.B2i32(d < 0)
	if d < 0 {
		goto m
	}
	n = x
n:
	if d < 0 {
		goto o
	}
	o = c
p:
	D = 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(d)>>29)&D)), 0, 4)))
	if E != j {
		c = c + D
		g = E
		w = o
		x = n
		l = h
		goto g
	}
	q = o
	r = n
	e = h
f:
	switch l4 {
	case 0, 6:
		b = e
		goto a
	case 1:
		goto q
	default:
		s = f
	case 3:
		goto r
	case 4:
		goto s
	case 7:
		goto t
	}
d:
	return s
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = K
	goto i
j:
	return 0
e:
	h = c
	d = C
	goto b
k:
	C = 1
	goto e
c:
	s = 0
	goto d
l:
	C = -1
	goto e
m:
	n = c
	goto n
o:
	o = w
	goto p
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	if b == 0 {
		s = f
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if J == 0 {
		goto u
	}
	return H + J
s:
	b = r
	goto a
t:
	if e != 0 {
		goto v
	}
	G = r
w:
	b = G
	goto a
r:
	b = q
	goto a
q:
	if e != 0 {
		goto x
	}
	F = q
y:
	b = F
	goto a
x:
	F = e
	goto y
v:
	G = e
	goto w
u:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	return P
}
func Fn52409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, b, h, c, C, D, k, o, d, E, e, f, q i
	var r, l, n, F, s, G i
	var t, w, H, g, K, L j
	Fn8039(m, 18402644)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402716, 1))))
	if z == y {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402717, 1))))
	if A&1 != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	h = 18402724
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == 0 {
		goto e
	}
	if c != b {
		h = c + 16
		goto d
	}
e:
	if c == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, u(h))) = C
	*I(p.Add(a, v(u(b))+16)) = 0
f:
	if l1 == 0 {
		goto g
	}
	t = Fn7923(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = 1000000
	H = base.I64_div_u_s(t^9223372036854775807, w)
	if u(base.I32_wrap_i64(H)) < u(l1) {
		goto h
	}
	g = t + base.I64_extend_i32_u(l1)*w
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	k = 0
	o = 18402724
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402724, 4)))
	if d == k {
		l = o
		n = k
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if K <= g {
		goto j
	}
	q = d
	r = o
k:
	l = r
	n = q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = b
g:
	Fn8006(m, 18402668)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
l:
	Fn8040(m, 18402644)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return s
	}
a:
	return 0
j:
	e = d
m:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if f == 0 {
		goto n
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if g < L {
		goto o
	}
	e = f
	goto m
b:
	E = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 28
	s = -1
	goto l
h:
	g = 9223372036854775807
	goto i
o:
	q = f
	r = e + 16
	goto k
n:
	l = e + 16
	n = k
	goto c
}
func Fn52468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn52469(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn52803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, d, o, q, r, f, s, t, c, g, e, h, j, w, x i
	var l, y i
	_ = w
	n = m.G0
	b = n - 64
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 18390048, 4)))
	if d == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
f:
	m.G0 = b + 64
	return
g:
	Fn58989(m, 1085001, 518332, 2330)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	if f == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 9 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	c = 50
h:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 1))))
	if g == 47 {
		goto d
	}
	if g == 92 {
		goto d
	}
	e = -1
	h = c + e
	if h != e {
		c = h
		goto h
	}
	j = e
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 10868
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = j + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 2327
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1
	*I(p.Add(a, u(b))) = 65536
	w = Fn16056(m, 1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	goto f
b:
	if l0 != 0 {
		goto g
	}
	goto c
d:
	j = c
	goto i
a:
	return
}
func Fn53534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, aq, T, ar, as, at, au, av, U, V, g, c, h, W, aw i
	var H, ax, X, Y, y, z, ay, N, az, Z, j, l, aA, aa, d, n i
	var ab, aB, J, aC, ac, ad, A, C, aD, O, aE, ae, o, aF, af, q i
	var e, r, ag, aG, K, aH, ah, ai, D, E, aI, P, aJ, aj, s, aK i
	var aL, Q, t, f, w, ak, aM, L, aN, al, am, F, G, aO, R, aP i
	var an, x, aQ, aR, aS, ao, aT, aU i
	ap = m.G0
	b = ap - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	Fn53443(m, b+12, l0+72, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(b))+24))
	ar = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, v(u(b))+12))
	at = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, as, at&2147483647)
	a = m.M
o:
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if au != 1 {
		goto p
	}
	av = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	if T == av {
		goto q
	}
	V = U + 180
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if c == g {
		j = g
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	W = base.I32_popcnt(c)
	if 1 < u(W) {
		goto r
	}
	H = (c + -1) & h
g:
	ax = *I(p.Add(a, u(V)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ax+H<<2)), 0, 4)))
	if X == 0 {
		j = g
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if Y == 0 {
		j = g
		goto b
	}
	y = Y
s:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if h == z {
		goto t
	}
	if 1 < u(W) {
		goto u
	}
	N = z & (c + -1)
h:
	if N != H {
		j = g
		goto b
	}
v:
	Z = *I(p.Add(a, u(y)))
	if Z != 0 {
		y = Z
		goto s
	}
	j = g
b:
	if j != 0 {
		goto w
	}
	l = 0
	aA = *I(p.Add(a, k[38]))
	aa = aA + 200
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if d == l {
		o = l
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	ab = base.I32_popcnt(d)
	if 1 < u(ab) {
		goto x
	}
	J = (d + -1) & n
i:
	aC = *I(p.Add(a, u(aa)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aC+J<<2)), 0, 4)))
	if ac == 0 {
		o = l
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		o = l
		goto c
	}
	A = ad
y:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if n == C {
		goto z
	}
	if 1 < u(ab) {
		goto A
	}
	O = C & (d + -1)
j:
	if O != J {
		o = l
		goto c
	}
B:
	ae = *I(p.Add(a, u(A)))
	if ae != 0 {
		A = ae
		goto y
	}
	o = l
c:
	if o == 0 {
		goto f
	}
	Fn58989(m, 1088037, 512239, 9863)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
w:
	Fn58989(m, 1087994, 512239, 9859)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 32
	return base.B2i32(T != 0)
C:
	ao = b + 28
	Fn13852(m, b+12, Q, ao, ao)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
p:
	aR = i(*B(p.Add(a, k[39])))
	if aR != 0 {
		goto f
	}
	Fn58989(m, 1465052, 512239, 9875)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	af = U + 200
	q = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if e == q {
		s = q
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	ag = base.I32_popcnt(e)
	if 1 < u(ag) {
		goto D
	}
	K = (e + -1) & r
k:
	aH = *I(p.Add(a, u(af)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aH+K<<2)), 0, 4)))
	if ah == 0 {
		s = q
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ai == 0 {
		s = q
		goto d
	}
	D = ai
E:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if r == E {
		goto F
	}
	if 1 < u(ag) {
		goto G
	}
	P = E & (e + -1)
l:
	if P != K {
		s = q
		goto d
	}
H:
	aj = *I(p.Add(a, u(D)))
	if aj != 0 {
		D = aj
		goto E
	}
	s = q
d:
	aK = 0
	aL = *I(p.Add(a, k[38]))
	Q = aL + 180
	if s == aK {
		goto C
	}
	t = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if f == t {
		x = t
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	ak = base.I32_popcnt(f)
	if 1 < u(ak) {
		goto I
	}
	L = (f + -1) & w
m:
	aN = *I(p.Add(a, u(Q)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aN+L<<2)), 0, 4)))
	if al == 0 {
		x = t
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		x = t
		goto e
	}
	F = am
J:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if w == G {
		goto K
	}
	if 1 < u(ak) {
		goto L
	}
	R = G & (f + -1)
n:
	if R != L {
		x = t
		goto e
	}
M:
	an = *I(p.Add(a, u(F)))
	if an != 0 {
		F = an
		goto J
	}
	x = t
e:
	if x == 0 {
		goto f
	}
	Fn58989(m, 1087994, 512239, 9869)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if u(h) < u(c) {
		H = h
		goto g
	}
	aw = base.I32_rem_u_s(h, c)
	H = aw
	goto g
t:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if az != h {
		goto v
	}
	j = y
	goto b
u:
	if u(z) < u(c) {
		N = z
		goto h
	}
	ay = base.I32_rem_u_s(z, c)
	N = ay
	goto h
x:
	if u(n) < u(d) {
		J = n
		goto i
	}
	aB = base.I32_rem_u_s(n, d)
	J = aB
	goto i
z:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if aE != n {
		goto B
	}
	o = A
	goto c
A:
	if u(C) < u(d) {
		O = C
		goto j
	}
	aD = base.I32_rem_u_s(C, d)
	O = aD
	goto j
D:
	if u(r) < u(e) {
		K = r
		goto k
	}
	aG = base.I32_rem_u_s(r, e)
	K = aG
	goto k
F:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if aJ != r {
		goto H
	}
	s = D
	goto d
G:
	if u(E) < u(e) {
		P = E
		goto l
	}
	aI = base.I32_rem_u_s(E, e)
	P = aI
	goto l
I:
	if u(w) < u(f) {
		L = w
		goto m
	}
	aM = base.I32_rem_u_s(w, f)
	L = aM
	goto m
K:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if aP != w {
		goto M
	}
	x = F
	goto e
L:
	if u(G) < u(f) {
		R = G
		goto n
	}
	aO = base.I32_rem_u_s(G, f)
	R = aO
	goto n
}
func Fn53581(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, R, S i
	var T, o, V, W, X, Y, Z, aa, ab i
	var ac j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if D != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		h = k
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = *I(p.Add(a, v(u(l0))+16))
	aa = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4))), u(aa))
	Fn53582(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	return 0
a:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn53582(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if H != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if E == 2 {
		goto j
	}
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+16))
	L = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(L))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	R = *I(p.Add(a, v(u(l0))+36))
	m.T0[R].(func(*base.Module, i, i, i, i, i, i, i))(m, l0+28, l0+44, l0+48, N, O, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if V != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn53611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn53624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn53946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, C, l, f, D, g, n, o, h, E, F, G, J, K, q i
	var r, j, k, L, c, d, N, O, e, s, t, w, P, x, Q, y i
	var R, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))))
	if C&2 == 0 {
		goto c
	}
	if l2 == 0 {
		goto a
	}
	l = l2
	f = 12
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = D + f
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
	o = 4
	h = g + o
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = E<<24 | o
	Fn52803(m, n, b+12, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = (G*5+J)<<24&520093696 | K&-520093697
	q = l + -1
	if q != 0 {
		l = q
		f = f + 20
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	if l2 == 0 {
		goto a
	}
	r = l2
	j = 0
	k = 12
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = L + k
	d = c + 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(O+j)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	t = N&-256 | s
	*I(p.Add(a, u(d))) = t
	w = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 2))))
	x = P<<8 | t&-16776961
	*I(p.Add(a, u(d))) = x
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	y = w & -8193
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, u(d))) = x&-520093697 | Q&520093696
	R = i(*B(p.Add(a, v(u(l1))+33)))
	if R&16 == 0 {
		goto b
	}
	if 2 < u(s+-14) {
		goto b
	}
	*I(p.Add(a, u(c))) = y | 2048
b:
	z = r + -1
	if z != 0 {
		r = z
		j = j + 12
		k = k + 20
		goto f
	}
	goto a
e:
	return
}
func Fn53976(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, q, r, s, f, c, t, w, x, g, y, z, A, C i
	var D, E, F, G, H, K, d, e i
	var h, L, N, O, l, P, Q, R j
	_, _ = D, G
	n = 0
	h = 0
	o = m.G0
	b = o - 16448
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16424, 8))) = h
	*I(p.Add(a, v(u(b))+v(k[40]))) = n
	*J(p.Add(a, v(u(b))+v(k[41]))) = h
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	*J(p.Add(a, v(u(b))+v(k[42]))) = L
	N = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(b))+v(k[43]))) = N
	s = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(148), 4))), u(s))
	f = *I(p.Add(a, v(u(l0))+100))
	if f == 0 {
		goto b
	}
	c = f
c:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if t&4 == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(c))+24))
	O = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16440, 8))) = O
	*I(p.Add(a, v(u(b))+v(k[44]))) = w
	Fn53975(m, b+16408, b+16432)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if g != 0 {
		c = g
		goto c
	}
b:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	if l == 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+v(k[45]))) = l
e:
	y = *I(p.Add(a, k[46]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	A = Fn53977(m, z, b+16392, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *J(p.Add(a, v(u(l0))+8))
	Q = *J(p.Add(a, v(u(l0))+120))
	D = Fn53978(m, r, P, Q, b, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, k[46]))
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, F, i(44), 4))), base.Ui32(i(1))))
	Fn53901(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+v(k[41])))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+v(k[47]))) = e
	Fn9058(m, e)
	a = m.M
f:
	m.G0 = b + 16448
	return
a:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16408, 4)))
	if d == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16412, 4))) = d
	Fn9058(m, d)
	a = m.M
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
}
func Fn54230(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, f, o, q, r, s, d, t, w, x, g, e, y, z i
	var A, C, c, D, E, F, G, H, K, L, N, O, P, Q, R, h i
	var T, U, k i
	var V, W, X j
	_, _, _ = E, N, T
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = Fn53374(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 113, 1))))
	k = i(u(q&32) >> 5)
d:
	m.G0 = b + 80
	return k
c:
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	base.MemoryFill(m, b+36, i(0), i(40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = t
	*I(p.Add(a, v(u(d))+184)) = b + 32
	*I(p.Add(a, v(u(b))+28)) = 0
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	w = Fn46977(m, d, V, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	e = *I(p.Add(a, v(u(b))+28))
	if w|base.B2i32(e == g) != 0 {
		h = g
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 76, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn11138(m, b+12, 140802)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn46405(m, A, c, b+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < P {
		goto g
	}
	Q = *I(p.Add(a, u(c)))
	Fn9058(m, Q)
	a = m.M
g:
	R = *I(p.Add(a, v(u(b))+24))
	h = i(u(R&8192) >> 13)
e:
	T = Fn46843(m, b+32)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		k = h
		goto d
	}
b:
	return 0
a:
	L = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn46843(m, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
f:
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto h
	}
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
h:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn54520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, c, t, K, d, L, N, e, w, f, O, P, x, b i
	var y, Q, R, S, g, j, k, z, A, C, D, E, l, n, F, o i
	var G, T, J, U, V, W, X i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if q&33554432 == 0 {
		goto d
	}
	if q&67108864 != 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	c = 1023
	t = 10
	K = *I(p.Add(a, v(u(l1))+40))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	if u(d) <= u(i(u(s)>>20)&c-i(u(s)>>(uint(t)%32))&c+i(u(K)>>(uint(t)%32))&c) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = d
	w = d
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12+e*12)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))))
	if u((O+-1)&255) <= 253 {
		goto g
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 21, 1))))
	if u((P+-1)&255) <= 253 {
		goto h
	}
	x = N + e*20
	b = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	y = *I(p.Add(a, u(f)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if b != Q {
		goto b
	}
	if b == -1 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x+-20)), 0, 4)))
	S = *I(p.Add(a, v(u(y))+4))
	g = 0
	if b == g {
		l = g
		goto c
	}
	j = R
	k = S
	z = b
j:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if A != C {
		goto k
	}
	D = 1
	E = z + -1
	if E != 0 {
		j = j + D
		k = k + D
		z = E
		goto j
	}
	l = g
c:
	if l != 0 {
		goto b
	}
i:
	n = w + -1
	*H(p.Add(a, v(u(l0))+2)) = h(n)
	F = *I(p.Add(a, v(u(r))+52))
	o = 1023
	G = 10
	T = *I(p.Add(a, v(u(l1))+40))
	J = n & 65535
	if u(i(u(F)>>20)&o-i(u(F)>>(uint(G)%32))&o+i(u(T)>>(uint(G)%32))&o) < u(J) {
		e = J
		w = n
		goto f
	}
b:
	return
h:
	Fn58989(m, 1471090, 518523, 839)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1471165, 518523, 838)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1466051, 518523, 826)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1466120, 518523, 825)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = A - C
	goto c
a:
	return
}
func Fn54646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, l, n, d, o, q, r, s, e, t, w, x, f, y i
	var g, z, A, C, D, E, F, G i
	if l1 == l2 {
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 97 < c {
		goto d
	}
	switch c + -83 {
	case 0:
		goto e
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if c == 0 {
		goto g
	}
	if c != 68 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	*I(p.Add(a, v(u(l4))+84)) = j | 64
	return l1 + 1
c:
	Fn17824(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = Fn54640(m, l0, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	return E
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	*I(p.Add(a, v(u(l4))+84)) = C | 96
	Fn17872(m, l4, 95)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return l1 + 1
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	*I(p.Add(a, v(u(l4))+80)) = z | 96
	Fn17826(m, l4, 95)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return l1 + 1
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	g = 1
	*I(p.Add(a, v(u(l4))+84)) = y | g
	return l1 + g
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	f = 1
	*I(p.Add(a, v(u(l4))+80)) = x | f
	return l1 + f
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	*I(p.Add(a, v(u(l4))+80)) = w | 64
	return l1 + 1
k:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < q {
		goto l
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	r = *I(p.Add(a, u(l3)))
	e = r
m:
	t = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(t)
	return l1 + 1
g:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < k {
		goto n
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	l = *I(p.Add(a, u(l3)))
	d = l
o:
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(o)
	return l1 + 1
d:
	switch c + -98 {
	case 0:
		goto k
	case 1:
		goto a
	case 2:
		goto j
	default:
	}
	switch c + -115 {
	case 0:
		goto i
	default:
		goto a
	case 4:
		goto h
	}
n:
	n = 1
	*B(p.Add(a, v(u(l3))+11)) = b(n)
	d = l3
	goto o
l:
	s = 1
	*B(p.Add(a, v(u(l3))+11)) = b(s)
	e = l3
	goto m
b:
	return 0
}
func Fn54789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, b, l, t, H, J, K, L, w, x, y, e, z, n, g, f i
	var A, d, o, N, h, O, C, D, P, Q, R, S, j, q, r, T i
	var s, E, F, c i
	G = m.G0
	b = G - 32
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	l = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18408204, 4)))
	if u(t) < u(H) {
		c = l
		goto a
	}
	J = *I(p.Add(a, k[48]))
	if u(J) < u(t) {
		c = l
		goto a
	}
	if l1 == 0 {
		goto g
	}
	K = Fn59005(m, l1, b+20, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		c = l
		goto a
	}
g:
	c = 1
a:
	m.G0 = b + 32
	return c
f:
	w = 1
	if l1 == 0 {
		c = w
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == 0 {
		c = w
		goto a
	}
	y = x
	e = 1
h:
	z = *I(p.Add(a, v(u(l0))+4))
	if z == 0 {
		s = y
		goto i
	}
	n = *I(p.Add(a, u(l0)))
	g = n + z
	f = n
	A = 0
	d = n
j:
	o = Fn65626(m, l3, f, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	h = f + o
	if u(g) < u(h) {
		goto c
	}
	if o != 1 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O != 32 {
		goto d
	}
	C = f + 1
	j = C
	q = 0
	r = C
e:
	if u(j) < u(g) {
		f = j
		A = q
		d = r
		goto j
	}
c:
	T = *I(p.Add(a, v(u(l0))+8))
	s = T
i:
	E = 1
	F = e + E
	if u(F) <= u(s) {
		y = s
		e = F
		goto h
	}
	c = E
	goto a
b:
	return 0
d:
	D = A + 1
	if D != e {
		j = h
		q = D
		r = d
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+24)) = h - d
	P = Fn59005(m, l1, b+12, b+20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		c = 0
		goto a
	}
	R = Fn65626(m, l3, d, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	j = h
	q = e + -1
	r = d + R
	goto e
}
func Fn55017(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, l, n, o, q, r, s, t, w, x, y, z, A, e i
	var C, D, f, E, F, G, H, K, L, N i
	var O, P, Q, c, d j
	_, _, _ = t, x, L
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 235
	*I(p.Add(a, v(u(b))+24)) = 340505
	O = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = O
	Fn52839(m, l0+72, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	A = *I(p.Add(a, v(u(l0))+4))
	e = l0 + 48
	P = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, u(b))) = Q
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	Fn55018(m, C, A, z, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = f
	c = 0
	*J(p.Add(a, v(u(l0))+56)) = c
	*I(p.Add(a, u(e))) = f
	*J(p.Add(a, v(u(l0))+40)) = c
	d = 9223372036854775807
	*J(p.Add(a, v(u(l0))+32)) = d
	*J(p.Add(a, v(u(l0))+24)) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	*J(p.Add(a, u(l0))) = c
c:
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(E))
	F = base.AtomicLoad32_8u(m, l0, i(100))
	if F != 1 {
		goto e
	}
	G = 0
	base.AtomicStore32_8(m, l0, i(100), G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = N + 1
e:
	m.G0 = b + 32
	return
a:
	return
d:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(100))
	if o != 1 {
		goto f
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(100), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = w + 1
f:
	x = Fn55013(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn55018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, c, G, H, K, L, N, O, P, Q, R i
	var S, T j
	_, _, _ = r, E, Q
	d = m.G0
	b = d - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1634
	*I(p.Add(a, v(u(b))+24)) = 339915
	S = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = S
	Fn52839(m, l0, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 1641
	*I(p.Add(a, v(u(b))+24)) = 339915
	T = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = T
	Fn52839(m, l0+88, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l2 != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = g + -1
e:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(h))
	l = base.AtomicLoad32_8u(m, l0, i(116))
	if l != 1 {
		goto f
	}
	n = 0
	base.AtomicStore32_8(m, l0, i(116), n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = s + 1
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if t != 1 {
		goto g
	}
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(w))
	x = base.AtomicLoad32_8u(m, l0, i(28))
	if x != 1 {
		goto b
	}
	y = 0
	base.AtomicStore32_8(m, l0, i(28), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = R + 1
b:
	m.G0 = b + 32
	return
a:
	return
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if C|D != 0 {
		goto d
	}
	E = Fn54974(m, l0+36, b+20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+20))
	if c == 0 {
		goto d
	}
	G = Fn54975(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9058(m, G)
	a = m.M
d:
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(K))
	L = base.AtomicLoad32_8u(m, l0, i(28))
	if L != 1 {
		goto b
	}
	N = 0
	base.AtomicStore32_8(m, l0, i(28), N)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn55046(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn55045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn55046(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn55317(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, q, r, s, g, h, t, c, d, w, x, e, y, z, k i
	var l, A, B, C, f, n, D i
	var E, F j
	o = m.G0
	b = o - 32
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == r {
		goto d
	}
	Fn58989(m, 1464836, 509275, 402)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g != h {
		goto f
	}
	Fn58989(m, 1464433, 509275, 403)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	c = g
g:
	if c == h {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	if d != 0 {
		goto i
	}
	Fn58989(m, 205680, 509275, 407)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
c:
	m.G0 = b + 32
	return n
h:
	B = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, v(u(l0))+24))
	if B == C {
		goto j
	}
	f = 10
k:
	*I(p.Add(a, v(u(l0))+8)) = f
	n = f
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 267
	*I(p.Add(a, v(u(b))+24)) = 509275
	E = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = E
	Fn55168(m, d+16, 2048, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn55368(m, d+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	if e == 1502 {
		goto l
	}
	if e != 10 {
		n = e
		goto c
	}
	Fn55312(m, l0+20, b+20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, v(u(l0))+20))
	F = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(b))+24)) = F
	Fn55316(m, l, k, b+24, (k-l)>>2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
l:
	c = c + 4
	goto g
j:
	f = 1502
	goto k
e:
	return 0
}
func Fn56067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, f, r, s, g, h, t, w, e, x, c, y, z i
	var A, B, C, D, E, F, G, H, J, d, K, L, N, O, P, Q i
	var R, T, k, U, V, l i
	var W, X j
	_ = L
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 344, 4)))
	f = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, u(f)))
	if u((s-g)>>2) <= u(l2) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+l2<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 104, 4)))
	e = m.T0[w].(func(*base.Module, i) i)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = Fn11138(m, b, 100086)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, e, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto e
	}
	J = *I(p.Add(a, u(c)))
	Fn9058(m, J)
	a = m.M
e:
	if B == 0 {
		goto f
	}
	d = Fn11138(m, b, 100086)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn46405(m, e, d, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(d)))
	Fn9058(m, T)
	a = m.M
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(k+-2) < 4 {
		l = k
		goto i
	}
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 328, 4)))
	l = V
i:
	m.G0 = b + 16
	return l
c:
	Fn56068(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	D = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, u(c)))
	Fn9058(m, F)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
g:
	O = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto k
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
k:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn56371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, d, k, e, l, n, o, f, q, r, s, t, w, x, g i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X i
	var Y j
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	k = 1
	*B(p.Add(a, v(u(c))+8)) = b(k)
	e = l0 + 12
	*I(p.Add(a, v(u(c))+4)) = e
	Fn8039(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	f = (n - o) >> 2
	if u(f) < u(d) {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))))
	if r != 0 {
		g = f
		goto e
	}
	s = *I(p.Add(a, v(u(l2))+8))
	m.T0[s].(func(*base.Module, i))(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	g = (w - x) >> 2
e:
	if u(g) < u(d) {
		goto f
	}
g:
	Fn8007(m, l0+36, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	if u(d) <= u((z-A)>>2) {
		goto g
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l3))+8))
	m.T0[E].(func(*base.Module, i))(m, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
c:
	Fn56372(m, l0, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, u(l0)))
	if u((H-J)>>2+1) < u(d) {
		goto d
	}
	K = i(*B(p.Add(a, v(u(c))+8)))
	if K != 0 {
		goto h
	}
	Fn8001(m, 63, 482176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	V = i(*B(p.Add(a, v(u(c))+8)))
	if V != 1 {
		goto i
	}
	W = *I(p.Add(a, v(u(c))+4))
	Fn8040(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	return
h:
	R = *I(p.Add(a, v(u(c))+4))
	Fn8040(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	*B(p.Add(a, v(u(c))+8)) = b(T)
	Fn8005(m, l0+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
b:
	N = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if O != 1 {
		goto j
	}
	P = *I(p.Add(a, v(u(c))+4))
	Fn8040(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn56610(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, n, C, o, q, r, c, s, t, w, D, E, e, f, F i
	var x, G, H, K, L, g, y, h, l, N, O, P, Q, z, R, S i
	var T j
	_ = K
	A = m.G0
	b = A - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870584, 4)))
	if l0 != 0 {
		g = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2418
	*I(p.Add(a, v(u(b))+20)) = 513745
	T = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = T
	Fn52839(m, 18410812, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(n), d(0.05)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = i(u(c) >> 1)
	if u(r) <= u(s) {
		e = o
		goto d
	}
	t = r - s
	if u(c) < u(t) {
		goto e
	}
	w = t
f:
	D = base.I32_div_u_s(w*100, c+1)
	E = *I(p.Add(a, k[50]))
	e = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(D), d(100)), base.F64_convert_i32_u(E))) + o
d:
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18410812), 4))), u(f))
	F = base.AtomicLoad32_8u(m, f, i(18410840))
	if F != 1 {
		g = e
		goto b
	}
	x = 0
	base.AtomicStore32_8(m, x, i(18410840), x)
	G = *I(p.Add(a, k[51]))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = L + 1
	g = e
b:
	y = 0
	h = y
	l = y
g:
	if u(g) <= u(h) {
		goto c
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 1))))
	if P != 1 {
		goto h
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if Q < 5 {
		goto c
	}
h:
	z = Fn56611(m, b+28, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+28))
	if z != 0 {
		h = S + h
		l = z + l
		goto g
	}
c:
	m.G0 = b + 32
	return l
a:
	return 0
e:
	w = c
	goto f
}
func Fn56699(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, A, b, C, D, E, F, G, H, c, g, J, h, j, K, L i
	var N, l, O, n, o, d, q, r, s, t, P, Q, R, S, T, U i
	var V, W, X, w, Y, x, y, Z, aa, z, ab, e, ac i
	f = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 1))))
	D = i(*B(p.Add(a, v(u(b))+45)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if C|D|E|F == f {
		c = f
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 1))))
	c = b + G<<8 + H
c:
	g = 65535
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	h = J << 8
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	if u(h|j+-8) < 3 {
		e = g
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	l = i(u(N)>>1) & 15
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if l != 0 {
		goto d
	}
	n = O & 131071
e:
	o = b + n
	d = o + -10
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-9)), 0, 1))))
	if c+h+j != d-(q<<9|r<<1) {
		e = g
		goto b
	}
	s = q<<8 | r
	if s == 65535 {
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, d, s+1, 2, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(c))+4)))
	R = i(*B(p.Add(a, v(u(c))+5)))
	Fn57541(m, c+4, Q<<8|R+-2, 2, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	V = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 48, 4)))
	w = i(u(X)>>1) & 15
	Y = *I(p.Add(a, k[52]))
	if w != 0 {
		goto g
	}
	x = Y & 131071
h:
	y = U + x
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-10)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-9)), 0, 1))))
	z = Z<<8 | aa + -1
	Fn56702(m, l0, z, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = z
b:
	return e
f:
	Fn58989(m, 870117, 339401, 1499)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = i(512) << (uint(l) % 32) & 130048
	goto e
a:
	return 0
g:
	x = i(512) << (uint(w) % 32) & 130048
	goto h
}
func Fn57008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, b, c, s, d, t, e, w, x, f, y, g, z, A, C, D i
	var E, F, G, H, K, h, L, N, O, P, Q, R, l, n i
	var S, T, o, q, U j
	_, _, _, _ = s, C, L, N
	r = m.G0
	b = r - 32
	m.G0 = b
	if l0&2 != 0 {
		n = 10
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	s = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	d = -4
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	if c < 0 {
		goto f
	}
	e = -5
g:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	Fn57006(m, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 5381
	*I(p.Add(a, v(u(b))+16)) = 512797
	S = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = S
	f = Fn54415(m, b+24, b+8, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn57009(m, 1, 0, 1027, l1, i(u(t|w<<8)>>3), l3, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	H = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427021, 1))))
	if K&32 == H {
		goto b
	}
	h = 0
	L = 18428344
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, h, i(18428344), 8)))))
	q = o + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, h, i(18428344), 8))), v(q))
	U = *J(p.Add(a, base.MemoryEA(m, 0, 18428352, 8)))
	if o < U {
		goto b
	}
	*J(p.Add(a, k[53])) = q
b:
	N = Fn56864(m, f+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, k[54]))
	Fn56866(m, P+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if g == 9 {
		goto j
	}
	l = g
k:
	n = l
c:
	m.G0 = b + 32
	return n
d:
	d = -3
	goto e
f:
	e = -4
	goto g
a:
	return 0
h:
	A = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn56864(m, f+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, E+64)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		{
			m.ExcTag = u(A)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = 10
	goto k
}
func Fn57033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, d, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q i
	var R, T j
	_, _, _, _ = t, F, N, P
	e = m.G0
	b = e - 160
	m.G0 = b
	c = Fn57015(m, b+20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn9639(m, c, 1476962, 6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn8123(m, g, l0+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9639(m, k, 1554748, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9478(m, l1)
	a = m.M
	r = Fn9639(m, n, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, r, 9326364, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn57016(m, b+8, c+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if z < 0 {
		goto c
	}
	d = b + 8
d:
	Fn57031(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	H = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < H {
		goto f
	}
	J = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, J)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 11176476
	*I(p.Add(a, u(c))) = 11176456
	*I(p.Add(a, v(u(c))+4)) = 11176664
	K = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < K {
		goto g
	}
	L = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, L)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	N = Fn8423(m, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn8075(m, c+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.G0 = b + 160
	return
a:
	E = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn57017(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
b:
	return
e:
	B = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, D)
	a = m.M
h:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
c:
	d = y
	goto d
}
func Fn57147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, z, d, s, t, A, e, w, h, C, n, x, j, D i
	var o, y, q, k, E, l, F, r, G, H i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_popcnt(c)
	if 1 < u(g) {
		goto g
	}
	d = (c + -1) & f
a:
	s = *I(p.Add(a, u(l1)))
	t = s + d<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = A
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != l2 {
		e = w
		goto h
	}
	if e == l1+8 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (c + -1)
b:
	if n == d {
		goto c
	}
i:
	x = *I(p.Add(a, u(l2)))
	if x == 0 {
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(g) {
		goto l
	}
	o = j & (c + -1)
d:
	if o == d {
		goto c
	}
k:
	*I(p.Add(a, u(t))) = 0
c:
	y = 0
	q = *I(p.Add(a, u(l2)))
	if q == y {
		r = y
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	l = k & (c + -1)
f:
	if l == d {
		r = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = e
	F = *I(p.Add(a, u(l2)))
	r = F
e:
	*I(p.Add(a, u(e))) = r
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, u(l2))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = H + -1
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	z = base.I32_rem_u_s(f, c)
	d = z
	goto a
j:
	if u(h) < u(c) {
		n = h
		goto b
	}
	C = base.I32_rem_u_s(h, c)
	n = C
	goto b
l:
	if u(j) < u(c) {
		o = j
		goto d
	}
	D = base.I32_rem_u_s(j, c)
	o = D
	goto d
m:
	if u(k) < u(c) {
		l = k
		goto f
	}
	E = base.I32_rem_u_s(k, c)
	l = E
	goto f
}
func Fn57239(m *base.Module, l0 int32) {
	a := m.M
	var w, c, x, f, o, b, q, g, r, h, k, y, d, s, e, z i
	var t, A, C, D, E, F, G, H, l, K, L, N, O, P, Q, R i
	var S, T, U, W, X, Y, Z, aa i
	var n, ab, ac, ad j
	_, _, _ = L, P, W
	w = m.G0
	c = w - 64
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if x == 1 {
		goto d
	}
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(n) <= 8191 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1648)), 4, 4)))
	o = l0 + 1656
	if f == o {
		s = f
		goto b
	}
	b = f
f:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if v(n) < v(ab) {
		goto g
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if v(n) < v(ac) {
		s = b
		goto b
	}
g:
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	g = q
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r != 0 {
		g = r
		goto i
	}
	d = g
j:
	if d != o {
		b = d
		goto f
	}
	e = d
k:
	if e == l0+1656 {
		goto l
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if z == 1 {
		goto m
	}
	t = l0 + 1152
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 1))))
	if A != 1 {
		goto n
	}
	Fn57271(m, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
n:
	D = Fn57284(m, l0+1104, e+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	G = *I(p.Add(a, v(u(l0))+1108))
	H = *I(p.Add(a, v(u(l0))+1144))
	l = Fn57273(m, c+8, F, G, 2, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = Fn57270(m, t, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	W = Fn57280(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(l0))+1168)))
	if Y != 0 {
		goto p
	}
	Fn58989(m, 1467692, 507661, 1891)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 475362, 507661, 1880)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1470324, 507661, 1879)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 843717, 507661, 1876)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = s
	goto k
h:
	h = b
q:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != y {
		h = k
		goto q
	}
	d = k
	goto j
a:
	return
o:
	O = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn57280(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
p:
	Fn57236(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = c + 64
	return
}
func Fn57505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, w, e, x, y, q, K, L, r, z, s i
	var b, A, C, D, E, F, G, H, c, f, g, h, k, l, n, o j
	var d j
	t = 0
	w = l0 + 18
	if u(l1) < u(w) {
		s = t
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		x = 24
		y = 65280
		q = 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e<<(uint(x)%32) | e&y<<(uint(q)%32) | (i(u(e)>>(uint(q)%32))&y | i(u(e)>>(uint(x)%32)))
		b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		A = 56
		C = 65280
		D = 40
		E = 16711680
		F = 24
		G = 4278190080
		H = 8
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = b<<(uint(A)%64) | b&C<<(uint(D)%64) | (b&E<<(uint(F)%64) | b&G<<(uint(H)%64)) | (j(v(b)>>(uint(H)%64))&G | j(v(b)>>(uint(F)%64))&E | (j(v(b)>>(uint(D)%64))&C | j(v(b)>>(uint(A)%64))))
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
		r = w + K<<(uint(q)%32) + L
		z = r + 16
		if u(l1) < u(z) {
			s = t
		} else {
			c = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			f = 56
			g = 65280
			h = 40
			k = 16711680
			l = 24
			n = 4278190080
			o = 8
			*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&k<<(uint(l)%64) | c&n<<(uint(o)%64)) | (j(v(c)>>(uint(o)%64))&n | j(v(c)>>(uint(l)%64))&k | (j(v(c)>>(uint(h)%64))&g | j(v(c)>>(uint(f)%64))))
			d = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = d<<(uint(f)%64) | d&g<<(uint(h)%64) | (d&k<<(uint(l)%64) | d&n<<(uint(o)%64)) | (j(v(d)>>(uint(o)%64))&n | j(v(d)>>(uint(l)%64))&k | (j(v(d)>>(uint(h)%64))&g | j(v(d)>>(uint(f)%64))))
			s = z
		}
	}
	return s
}
func Fn57654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn57655(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn57834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, Z, z, n, aa, A, ab, ac, ad, ae, o, af, d, ag, C, D i
	var q, ah, ai, aj, ak, c, E, al, am, F, an, G, ao, J, ap, e i
	var r, aq, ar, K, L, as, at, N, O, au, f, s, av, aw, P, g i
	var t, ax, ay, az, Q, aA, R, aB, S, aC, h, w, aD, aE, T, V i
	var aF, aG, W, X, aH, j, x, aI, aJ, Y, k, l, aK, aL i
	_ = ah
	y = l0
	if l4 == 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch Z + -14 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	Fn58989(m, 868912, 504821, 773)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 296546, 504821, 816)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 68, 4)))
	if ac != 96 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if ad != ae {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	d = o
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if ag != af {
		goto n
	}
	if d == l4 {
		goto a
	}
	*I(p.Add(a, v(u(l4))+40)) = d
	*I(p.Add(a, v(u(l4))+36)) = d
	return
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 44, 4)))
	if z == 0 {
		goto a
	}
	n = z
o:
	Fn57834(m, y, l1, l2, l3, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if A != 0 {
		n = A
		goto o
	}
	goto a
d:
	return
e:
	D = 0
	*I(p.Add(a, v(u(l4))+48)) = D
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l4))+44)) = q
	if q == D {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4))) = l4
p:
	*I(p.Add(a, v(u(l2))+4)) = l4
	if o != 0 {
		goto q
	}
	*I(p.Add(a, u(l2))) = l4
q:
	ah = 8
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4)))))
	aj = ai + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), u(aj))
	*B(p.Add(a, v(u(l4))+52)) = b(y)
	ak = *I(p.Add(a, v(u(l1))+20))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 100, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 64, 4)))
	F = am + E*24
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if an&64 == 0 {
		goto r
	}
	G = -1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	J = ao & 1023
	if J == 0 {
		g = G
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	e = ap
	r = 0
s:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))))
	if aq&4095 != 0 {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ar != F {
		goto f
	}
	t = r
g:
	*I(p.Add(a, v(u(l4))+56)) = t
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ax&64 != 0 {
		goto a
	}
	if l3 == 0 {
		goto l
	}
	ay = *I(p.Add(a, v(u(l1))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 64, 4)))
	Q = az + E*24
	aA = i(*B(p.Add(a, v(u(l1))+32)))
	if aA&64 == 0 {
		goto t
	}
	R = -1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	S = aB & 1023
	if S == 0 {
		k = R
		goto c
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	h = aC
	w = 0
u:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 2))))
	if aD&4095 != 0 {
		goto h
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aE != Q {
		goto h
	}
	l = w
i:
	if l != -1 {
		goto v
	}
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 244, 1))) = b(aK)
v:
	*I(p.Add(a, v(u(l4))+60)) = l
	goto a
n:
	C = *I(p.Add(a, v(u(d))+48))
	if C != 0 {
		d = C
		goto m
	}
	goto e
w:
	t = s
	goto g
b:
	t = g
	goto g
r:
	L = -1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if at&4 != 0 {
		goto x
	}
	N = 10
y:
	O = i(u(as)>>(uint(N)%32)) & 1023
	if O == 0 {
		g = L
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	f = au
	s = 0
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if F != av {
		goto A
	}
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if aw&4095 == 0 {
		goto w
	}
A:
	P = s + 1
	if O != P {
		f = f + 12
		s = P
		goto z
	}
	g = L
	goto b
f:
	K = r + 1
	if J != K {
		e = e + 12
		r = K
		goto s
	}
	g = G
	goto b
x:
	N = 20
	goto y
B:
	l = x
	goto i
c:
	l = k
	goto i
t:
	V = -1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if aG&4 != 0 {
		goto C
	}
	W = 10
D:
	X = i(u(aF)>>(uint(W)%32)) & 1023
	if X == 0 {
		k = V
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	j = aH
	x = 0
E:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if Q != aI {
		goto F
	}
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 2))))
	if aJ&4095 == 0 {
		goto B
	}
F:
	Y = x + 1
	if X != Y {
		j = j + 12
		x = Y
		goto E
	}
	k = V
	goto c
h:
	T = w + 1
	if S != T {
		h = h + 12
		w = T
		goto u
	}
	k = R
	goto c
C:
	W = 20
	goto D
}
func Fn58249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, z, c, l, n, A, C, o, D, q, r, E, F, G, k, f i
	var s, t, K, L, N, w, x, O, P, Q, R, S, T, V, W, y i
	var X, Y, Z, aa, ab, ac, ad, ae i
	var g, d, af, ag, ah j
	_, _, _, _, _, _ = A, E, K, O, ab, ad
	e = 0
	z = m.G0
	c = z - 1136
	m.G0 = c
	l = c + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	n = c + 20
	*I(p.Add(a, u(l))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = e
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, v(u(c))+4)) = n
	A = 12
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	o = 1
	D = C + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(D))
	q = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = e
	r = c + 564
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = e
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = r
	E = 556
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	G = F + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(G))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = e
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = e
	k = 1
	f = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	s = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = d
	t = c + 564
	*I(p.Add(a, v(u(c))+548)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(s))) = t
	K = 556
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	N = L + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(N))
	*J(p.Add(a, u(c))) = d
	w = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	x = c + 20
	*I(p.Add(a, v(u(c))+4)) = x
	*I(p.Add(a, u(w))) = x
	O = 12
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	Q = P + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(Q))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	R = Fn58250(m, 1, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		y = 1
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	af = *J(p.Add(a, v(u(l0))+40))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8)))
	V = Fn58476(m, 1, T, c, l1, l2, af, ag)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = V ^ 1
d:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if X != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 8
	Fn57561(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 1
b:
	ad = Fn53157(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	m.G0 = c + 1136
	return y
a:
	aa = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = Fn53157(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
c:
	return 0
e:
	Fn57561(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn58599(m *base.Module) {
	a := m.M
	var t, w, f, x, c, l, y, z, n, g, h, A, B, d, b, o i
	var C, D, E, F, G, H, J, K, L, N, O, j, P, q, e, Q i
	var R, r, S, T, s, V, W i
	_, _, _ = E, G, K
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if w == t {
		goto e
	}
	f = 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+f<<2)), 0, 4)))
	l = c + 12
	Fn53125(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if z == 0 {
		goto g
	}
	n = 0
	g = n
	h = n
h:
	A = *I(p.Add(a, v(u(c))+4))
	if u(A) <= u(h) {
		goto i
	}
	B = *I(p.Add(a, v(u(c))+8))
	d = B + g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	switch o + -1 {
	case 0:
		goto j
	case 1, 4:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
	if o != 18 {
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if O != 0 {
		goto a
	}
c:
	j = 4
	P = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 4)))
	switch q + -1 {
	case 0:
		e = j
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if q == 18 {
		e = j
		goto d
	}
n:
	e = 24
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+e)), 0, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	r = h + 1
	S = *I(p.Add(a, v(u(c))+60))
	if u(r) < u(S) {
		g = g + 48
		h = r
		goto h
	}
g:
	Fn53127(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	s = f + 1
	V = *I(p.Add(a, k[55]))
	if u(s) < u(V) {
		f = s
		goto f
	}
e:
	return
i:
	Fn58989(m, 134276, 507439, 148)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
m:
	K = base.AtomicFence(m)
	L = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if L < N {
		goto c
	}
	goto a
l:
	G = base.AtomicFence(m)
	H = 0
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if J == H {
		goto c
	}
	goto a
k:
	E = base.AtomicFence(m)
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if 268435456 < F {
		goto c
	}
	goto a
j:
	C = 0
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if D == C {
		goto c
	}
	goto a
o:
	e = 28
	goto d
}
func Fn58786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, h, k, b, t, w, l, n, o, f, q, x, y, z, A i
	var B, d, C, g, D, E, r, F, G, H, K, L, N, O, P, Q i
	var R, S, e i
	var T, V j
	_, _, _, _, _ = D, G, K, O, R
	s = m.G0
	c = s - 160
	m.G0 = c
	h = 41
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if k == 0 {
		e = h
		goto b
	}
	b = k
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = Fn9471(m, t, l1)
	a = m.M
	if w == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if l != 0 {
		b = l
		goto d
	}
	e = h
b:
	m.G0 = c + 160
	return e
e:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if u(n) < 2 {
		goto f
	}
	if n != 2 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if o == 0 {
		goto h
	}
	f = o
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	Fn58784(m, l0, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if q != 0 {
		f = q
		goto i
	}
h:
	*I(p.Add(a, v(u(l0))+216)) = 76418
	T = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = T
	Fn58913(m, l0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn58777(m, l0, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+296))
	Fn58908(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	e = A
	goto b
j:
	R = Fn59015(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 11
	goto b
g:
	Fn58989(m, 0, 512156, 485)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = Fn52838(m, c+8, 1, 13010)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	g = d + 4
	D = Fn9639(m, g, 1511671, 28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	F = Fn9478(m, r)
	a = m.M
	G = Fn9639(m, g, r, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = Fn9639(m, g, 465484, 25)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto j
a:
	return 0
c:
	N = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn59015(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn58868(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, d, y, g, z, h, e, l, A, B, C, D, E, F, G i
	var H, n, K, L, N, o, O, P, Q, q, R, c, S, T, V, r i
	var s, t i
	var W, f, w, X j
	_, _ = G, P
	x = m.G0
	b = x - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = 1
	d = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 409
	*I(p.Add(a, v(u(b))+168)) = 503479
	W = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, u(b))) = W
	Fn52839(m, l0+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = 2
	e = (z - g) >> (uint(h) % 32)
	l = base.I32_div_u_s(d, e)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+(d-l*e)<<(uint(h)%32))), 0, 4)))
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(B))
	C = base.AtomicLoad32_8u(m, l0, i(44))
	if C != 1 {
		goto e
	}
	D = 0
	base.AtomicStore32_8(m, l0, i(44), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = H + 1
e:
	n = Fn58923(m, A)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	if u(l) < 3 {
		goto b
	}
	L = Fn58924(m, l0, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		t = 1
		goto g
	}
	o = Fn53417(m, b+12, 1, 13250, l0, b+164)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	P = Fn59015(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+164))
	if q != 0 {
		goto h
	}
	s = 0
i:
	t = s << 1
g:
	*I(p.Add(a, v(u(b))+164)) = t
b:
	d = d + 1
	goto d
f:
	m.G0 = b + 176
	return n
a:
	return 0
h:
	*J(p.Add(a, v(u(b))+168)) = base.I64_extend_i32_u(q) * 1000000000
	R = m.G0
	c = R - 16
	m.G0 = c
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8)))
	if f < 1 {
		goto c
	}
	w = base.I64_div_u_s(f, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = w
	X = w*3294967296 + f
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(X)
	S = m.G1
j:
	T = Fn9094(m, c, c)
	a = m.M
	if T != -1 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(S+28)), 0, 4)))
	if V == 27 {
		goto j
	}
c:
	m.G0 = c + 16
	r = *I(p.Add(a, v(u(b))+164))
	if 31 < u(r) {
		goto b
	}
	s = r
	goto i
}
func Fn59631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, D, E, n, o, t, c, b, w, x, y, q, F, z, A i
	var e, f, g, h, G, J, C, K, L, r, N, O, j, k, l i
	s = 0
	d = l2 - l1
	D = base.I32_div_s(d, i(3))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+8))
	o = (E - n) >> 1
	if d < o {
		l = s
		goto a
	}
	if o < D {
		l = s
		goto a
	}
	t = 0
	c = t
	b = t
c:
	if c < o {
		goto d
	}
	return base.B2i32(d <= b)
a:
	return l
e:
	l = w
	goto a
d:
	w = 0
	if d <= b {
		l = w
		goto a
	}
	x = 1
	y = c + x
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+c<<(uint(x)%32))), 0, 2))))
	if q&64512 == 55296 {
		goto f
	}
	z = y
	A = q
g:
	e = b + 1
	f = l1 + b
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	h = g & 255
	if g <= -1 {
		goto h
	}
	j = e
	k = h
b:
	if A == k {
		c = z
		b = j
		goto c
	}
	goto e
f:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+y<<1)), 0, 2))))
	z = c + 2
	A = q<<10 + F + -56613888
	goto g
h:
	if !(4294967263 < u(g)) {
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
		j = b + 2
		k = h<<6&1984 | G&63
		goto b
	}
	if !(4294967279 < u(g)) {
		J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
		C = 63
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
		j = b + 3
		k = J&C<<6 | h<<12&61440 | K&C
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	r = 63
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	j = b + 4
	k = L&r<<12 | h<<18&1835008 | N&r<<6 | O&r
	goto b
}
func Fn59647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, E, d, F, q, r, G, e, b, J, K, L, N, s, t, O i
	var k, P, Q, w, R, h, x, l, c, n, S, T, y, U, f, V i
	var W, X, z, Y, o, A, C, D, Z, g, aa, ab, ac, ad, ae, af i
	var ag, ah, ai i
	j = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = 1
	r = Fn60026(m, F, j, q, q, j, j, d+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r < 0 {
		goto e
	}
	e = r
	b = 0
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, J, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == e {
		goto b
	}
	N = i(*H(p.Add(a, v(u(l0))+22)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = s & 65535
	if u(t) < u(N) {
		goto b
	}
	O = i(*H(p.Add(a, v(u(l0))+26)))
	if u(O&65535) <= u(t) {
		goto b
	}
	if u(s&6) < 3 {
		goto b
	}
	k = 0
	P = i(*H(p.Add(a, v(u(l0))+4)))
	if b < P {
		h = k
		goto c
	}
	if 65535 < u(b) {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(b)>>8))), 0, 1))))
	if w == 0 {
		h = k
		goto c
	}
	if i(1)<<(uint(i(u(b)>>5)&7)%32)&w == 0 {
		h = k
		goto c
	}
g:
	R = Fn59646(m, l0, b)
	a = m.M
	h = R
c:
	if e <= b {
		goto b
	}
	x = b
	l = h
h:
	c = x + 1
	n = 0
	S = i(*H(p.Add(a, v(u(l0))+4)))
	if c < S {
		f = n
		goto d
	}
	if 65535 < u(c) {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(u(c)>>8))), 0, 1))))
	if y == 0 {
		f = n
		goto d
	}
	if i(1)<<(uint(i(u(c)>>5)&7)%32)&y == 0 {
		f = n
		goto d
	}
i:
	U = Fn59646(m, l0, c)
	a = m.M
	f = U
d:
	if f == l&65535 {
		z = l
		goto j
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, v(u(l1))+4))
	m.T0[W].(func(*base.Module, i, i))(m, V, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = f
j:
	if e != c {
		x = c
		l = z
		goto h
	}
b:
	Y = *I(p.Add(a, v(u(l0))+32))
	o = 1
	A = e + o
	C = 0
	D = Fn60026(m, Y, A, o, o, C, C, d+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if -1 < D {
		e = D
		b = A
		goto f
	}
e:
	g = 44032
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[ab].(func(*base.Module, i, i))(m, aa, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, v(u(l1))+4))
	m.T0[ae].(func(*base.Module, i, i))(m, ad, g+1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if u(g) < 55176 {
		g = g + 28
		goto k
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, v(u(l1))+4))
	m.T0[ah].(func(*base.Module, i, i))(m, ag, 55204)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		m.G0 = d + 16
		return
	}
a:
	return
}
func Fn60388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, P, Q, R, g, c, s, d, j, k, t, w, x, S, l i
	var e, f, y, z, A, C, D, E, F, G, n, U, V, W, J, K i
	var L, b, N, O, o i
	if l2 < 2 {
		goto a
	}
	q = -1
	r = 0
	P = Fn60343(m, l0, q, q, 1, r, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = i(*T(p.Add(a, v(u(l0))+4)))
	if g < 0 {
		goto d
	}
	c = g >> 5
e:
	if l1 < c {
		goto f
	}
	s = c
g:
	if l1 < 0 {
		goto h
	}
	d = s
i:
	j = c - d
	if l2 <= j {
		k = l2
		goto j
	}
	if j < 2 {
		goto a
	}
	k = j
j:
	t = 1
	w = d << (uint(t) % 32)
	x = l0 + 6
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g&2 != 0 {
		goto k
	}
	l = S
l:
	e = l + w
	f = w + k<<(uint(t)%32) + l + -4
	y = 0
m:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	A = 2
	C = f + A
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	*H(p.Add(a, u(e))) = h(D)
	*H(p.Add(a, u(C))) = h(z)
	E = 64512
	F = 55296
	G = y | base.B2i32(z&E == F) | base.B2i32(D&E == F)
	n = e + A
	if u(n) < u(f) {
		e = n
		f = f + -2
		y = G
		goto m
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if G|base.B2i32(U&64512 == 55296) == 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+16))
	W = i(*B(p.Add(a, v(u(l0))+4)))
	if W&2 != 0 {
		goto n
	}
	J = V
o:
	K = 1
	L = J + d<<(uint(K)%32)
	b = L
p:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if N&64512 != 56320 {
		goto b
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	if O&64512 != 55296 {
		goto b
	}
	*H(p.Add(a, v(u(b))+2)) = h(N)
	*H(p.Add(a, u(b))) = h(O)
	o = b + 4
q:
	if u(o) < u(L+k<<(uint(K)%32)+-2) {
		b = o
		goto p
	}
a:
	return l0
c:
	return 0
d:
	c = R
	goto e
f:
	s = l1
	goto g
h:
	d = 0
	goto i
k:
	l = x
	goto l
n:
	J = x
	goto o
b:
	o = b + 2
	goto q
}
func Fn60517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ak, g, L, al, N, d, e, r, am, t, an, O, P, ao, h i
	var ap, aq, Q, w, f, s, l, ar, R, S, T, x, y, z, as, at i
	var U, V, W, A, X, C, Y, au, Z, av, aa, ab, ac, D, ad, aw i
	var c, E, ae, j, ax, ay, az, n, F, aA, af, aB, aC, aD, ag, aE i
	var G, ah, aF, ai, k, aj, J, o, aG, q i
	K = 0
	ak = m.G0
	g = ak - 16
	m.G0 = g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = K
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if al == K {
		q = l1
		goto c
	}
	N = i(u(l1) >> 28)
	if l1 < -1610612736 {
		goto d
	}
	if N == 2 {
		goto d
	}
	if l1&-536870912 != 1073741824 {
		goto e
	}
d:
	d = l1
	e = L
	r = N
k:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if am == 0 {
		goto f
	}
	if d == -1 {
		goto f
	}
	t = r & 14
	an = base.B2i32(r == 2)
	if r == 2 {
		goto g
	}
	switch t + -4 {
	case 0, 4:
		goto g
	default:
		q = d
	}
c:
	m.G0 = g + 16
	return q
e:
	q = -1
	goto c
f:
	q = d
	goto c
g:
	O = 47
	P = Fn9470(m, e, O)
	a = m.M
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ao == O {
		goto l
	}
	h = 0
m:
	if h == 0 {
		goto n
	}
	if h == e {
		goto e
	}
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ap)
	Q = h + 1
o:
	*I(p.Add(a, u(l2))) = Q
	if an|base.B2i32(t == 4) == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	w = g + 8
	f = -1
	if l3 == 0 {
		c = f
		goto a
	}
	s = *I(p.Add(a, u(l3)))
	if s == 0 {
		c = f
		goto a
	}
	l = d & 268435455
	switch i(u(d)>>28) + -2 {
	case 0:
		goto q
	default:
		c = f
	case 2:
		goto r
	case 3:
		goto s
	}
a:
	E = c
h:
	o = E
i:
	aG = *I(p.Add(a, u(l2)))
	if h != 0 {
		d = o
		e = aG
		r = i(u(o) >> 28)
		goto k
	}
	q = o
	goto c
n:
	aq = Fn9478(m, e)
	a = m.M
	Q = e + aq
	goto o
l:
	h = P
	goto m
p:
	if t != 8 {
		o = -1
		goto i
	}
	ae = -1
	j = Fn9461(m, e, g+12, 10)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto t
	}
	if j < 0 {
		J = ae
		goto j
	}
	ay = *I(p.Add(a, v(u(g))+12))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if az != 0 {
		J = ae
		goto j
	}
	n = -1
	if j < 0 {
		k = n
		goto b
	}
	F = d & 268435455
	switch i(u(d)>>28) + -8 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		k = n
	}
b:
	aj = k
w:
	J = aj
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	o = J
	goto i
r:
	if l == 0 {
		c = f
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = av + l<<2
	ab = aa + 4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	D = Fn60512(m, l0, ab, ac, s, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = D
	if D < 0 {
		c = f
		goto a
	}
	ad = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(ad)%32)+D<<(uint(ad)%32))), 0, 4)))
	c = aw
	goto a
s:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	U = at + l<<1
	V = U + 2
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	A = Fn60511(m, l0, V, W, s, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = A
	if A < 0 {
		c = f
		goto a
	}
	X = 1
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+A<<(uint(X)%32)+W<<(uint(X)%32))), 0, 2))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if C < Y {
		Z = C
		goto x
	}
	au = *I(p.Add(a, v(u(l0))+28))
	Z = C - Y + au
x:
	E = Z | 1610612736
	goto h
q:
	if l == 0 {
		c = f
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = 2
	S = ar + l<<(uint(R)%32)
	T = S + R
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	y = Fn60511(m, l0, T, x, s, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	if y < 0 {
		c = f
		goto a
	}
	z = 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(T+x<<(uint(z)%32)+(x^-1)&z<<(uint(z)%32)+y<<2)), 0, 4)))
	E = as
	goto h
t:
	return 0
v:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ag = aD + F<<1
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	if u(aE) <= u(j) {
		k = n
		goto b
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+j<<1)), 2, 2))))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if G < ah {
		ai = G
		goto y
	}
	aF = *I(p.Add(a, v(u(l0))+28))
	ai = G - ah + aF
y:
	k = ai | 1610612736
	goto b
u:
	if F == 0 {
		k = n
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	af = aA + F<<2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aB <= j {
		k = n
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(af+j<<2)), 4, 4)))
	aj = aC
	goto w
}
func Fn61690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var G, d, K, e, q, L, N, O, r, f, c, s, P, Q, R, t i
	var S, w, g, h, x, y, k, l, n, z, A, T, C, U, o, D i
	var V, E, F i
	var W j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(G) < u(K) {
		F = -1
		goto b
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(e)
	q = *I(p.Add(a, v(u(l0))+20))
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	if N == e {
		f = e
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if O != 0 {
		goto c
	}
	f = 1
a:
	c = i(*H(p.Add(a, v(u(d))+12)))
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, l3, q+f, c)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	s = *I(p.Add(a, base.MemoryEA(m, 88, 16044356, 4)))
	if u(s) < 2 {
		g = c
		goto e
	}
	P = base.I32_div_u_s(c, s)
	Q = *I(p.Add(a, base.MemoryEA(m, 108, 16044356, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	t = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, 16044356, l3, l3+c, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	if u(t) < u(c) {
		goto g
	}
	w = c
h:
	g = w
e:
	h = g
i:
	if h < 8 {
		k = l3 + g&7
		goto j
	}
	x = h + -8
	y = x + l3
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if W == 2314885530818453536 {
		h = x
		goto i
	}
	k = y + 8
j:
	l = k - l3
	n = k
k:
	if u(n) <= u(l3) {
		goto l
	}
	z = -1
	A = n + z
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if T == 32 {
		l = l + z
		n = A
		goto k
	}
l:
	*I(p.Add(a, u(l4))) = l
	C = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = C + 24
	U = *I(p.Add(a, v(u(l0))+20))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 14, 2))))
	*I(p.Add(a, v(u(l0))+20)) = U + o
	D = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = D - o
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = V + 1
	if D == o {
		goto m
	}
	E = 0
n:
	F = E
b:
	return F
c:
	r = 1
	*B(p.Add(a, u(l2))) = b(r)
	f = r
	goto a
f:
	return 0
g:
	w = t
	goto h
m:
	E = l1
	goto n
}
func Fn61849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t i
	var c, w, x, y, z, d, A, e, f, C, D, E, F, g, G, h j
	var k, H, I, K, L, l, N, n, o, O, P, Q, R, q, S, r j
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if s != 1 {
	} else {
		t = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(t)
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		if c == 0 {
		} else {
			w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*J(p.Add(a, v(u(l0))+8)) = w + c
			x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
			y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
			*J(p.Add(a, v(u(l0))+16)) = x + y
			z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
			d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
			if v(z) <= v(d) {
			} else {
				*J(p.Add(a, v(u(l0))+24)) = d
			}
			A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
			if v(e) <= v(A) {
			} else {
				*J(p.Add(a, v(u(l0))+32)) = e
			}
		}
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
		if f == 0 {
		} else {
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			*J(p.Add(a, v(u(l0))+40)) = C + f
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
			*J(p.Add(a, v(u(l0))+48)) = D + E
			F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
			g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
			if v(F) <= v(g) {
			} else {
				*J(p.Add(a, v(u(l0))+56)) = g
			}
			G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
			h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
			if v(h) <= v(G) {
			} else {
				*J(p.Add(a, v(u(l0))+64)) = h
			}
		}
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
		if k == 0 {
		} else {
			H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
			*J(p.Add(a, v(u(l0))+72)) = H + k
			I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
			K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
			*J(p.Add(a, v(u(l0))+80)) = I + K
			L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
			l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
			if v(L) <= v(l) {
			} else {
				*J(p.Add(a, v(u(l0))+88)) = l
			}
			N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
			n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
			if v(n) <= v(N) {
			} else {
				*J(p.Add(a, v(u(l0))+96)) = n
			}
		}
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
		if o == 0 {
		} else {
			O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
			*J(p.Add(a, v(u(l0))+104)) = O + o
			P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
			*J(p.Add(a, v(u(l0))+112)) = P + Q
			R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
			q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
			if v(R) <= v(q) {
			} else {
				*J(p.Add(a, v(u(l0))+120)) = q
			}
			S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
			r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
			if v(r) <= v(S) {
			} else {
				*J(p.Add(a, v(u(l0))+128)) = r
			}
		}
	}
	return
}
func Fn61897(m *base.Module) {
	var E u
	a := m.M
	var F, c, b, G, j, H, J, l, d, n, o, K, q, r, e, s i
	var L, t, w, f, x, N, y, z, g, A, O, B, C, h, D i
	_ = G
	Fn61715(m, 18574840, 25675)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return
	}
	c = 0
	for {
		E++
		if E&8191 == 0 {
			base.SpinRelax()
		}
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c<<2, i(18570712), 4)))))
		if b == 0 {
		} else {
			G = 68
			j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
			l = H + J<<9
			if u(l) <= u(j) {
			} else {
				d = j
				for {
					*I(p.Add(a, base.MemoryEA(m, v(u(d+432)), 0, 4))) = 0
					n = d + 512
					if u(n) < u(l) {
						d = n
						continue
					}
					break
					break
				}
			}
		}
		o = c + 1
		if o != 1024 {
			c = o
			continue
		}
		break
		break
	}
	K = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if q == K {
	} else {
		r = *I(p.Add(a, k[56]))
		e = r
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 4))) = 0
			s = e + 136
			if u(s) < u(r+q*136) {
				e = s
				continue
			}
			break
			break
		}
	}
	L = 0
	t = *I(p.Add(a, k[57]))
	if t == L {
	} else {
		w = *I(p.Add(a, k[58]))
		f = w
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(f+72)), 0, 4))) = 0
			x = f + 96
			if u(x) < u(w+t*96) {
				f = x
				continue
			}
			break
			break
		}
	}
	N = 0
	y = *I(p.Add(a, k[59]))
	if y == N {
	} else {
		z = *I(p.Add(a, k[60]))
		g = z
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(g+72)), 0, 4))) = 0
			A = g + 1456
			if u(A) < u(z+y*1456) {
				g = A
				continue
			}
			break
			break
		}
	}
	O = 0
	B = *I(p.Add(a, k[61]))
	if B == O {
	} else {
		C = *I(p.Add(a, k[62]))
		h = C
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(h+72)), 0, 4))) = 0
			D = h + 400
			if u(D) < u(C+B*400) {
				h = D
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var c u
	a := m.M
	var aL, b, aM, aN, aO, Q, d, z, R, e, aP, f, aQ, aR, S, T i
	var V, aS, aT, W, A, g, aU, aV, X, Y, Z, aa, aW, ab, B, C i
	var aX, aY, aZ, a0, ac, D, ad, h, a1, j, a2, a3, ae, af, ag, a4 i
	var a5, ah, E, k, a6, a7, ai, aj, ak, al, a8, am, F, an, l, G i
	var ao, n, a9, o, ba, bb, ap, aq, ar, bc, bd, as, H, q, be, bf i
	var at, au, av, aw, bg, ax, J, r, s, K, bh, t, bi, ay, bj, bk i
	var bl, az, L, bm, bn, bo, bp, bq, aA, N, aB, w, br, x, bs, bt i
	var aC, aD, aE, bu, bv, aF, O, y, bw, bx, aG, aH, aI, aJ, by, aK i
	var P, bz, bA i
	_, _, _, _, _ = aQ, a2, ba, bi, bs
	aL = m.G0
	b = aL - 16
	m.G0 = b
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, l4, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	Q = 18540956
	*I(p.Add(a, u(b))) = Q
	d = b + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16383 < u(z) {
		goto b
	}
	R = z & 127
	e = i(u(z) >> 7)
m:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aP = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+e<<2, i(0), 4)))))
	if f == aP {
		goto b
	}
	aQ = 68
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	S = 896
	T = R * S
	V = aR + T
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	W = aS + aT*S
	if u(W) <= u(V) {
		goto i
	}
	A = T
	g = V
n:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if aU&3 != 2 {
		goto o
	}
	aV = base.I32_div_s(A, i(896))
	X = aV + e<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = X
	ab = X + 1
	B = g
p:
	*I(p.Add(a, u(d))) = ab
	if B == 0 {
		goto h
	}
	C = B
q:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 808, 4)))
	if aX != l0 {
		goto r
	}
	aY = *I(p.Add(a, u(l4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, l4, C)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
r:
	ac = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, u(d)))
	if 16383 < u(D) {
		goto c
	}
	ad = D & 127
	h = i(u(D) >> 7)
s:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	a1 = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac+148+h<<2, i(0), 4)))))
	if j == a1 {
		goto c
	}
	a2 = 68
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	ae = 896
	af = ad * ae
	ag = a3 + af
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	ah = a4 + a5*ae
	if u(ah) <= u(ag) {
		goto j
	}
	E = af
	k = ag
t:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+436, i(0), 4)))))
	if a6&3 != 2 {
		goto u
	}
	a7 = base.I32_div_s(E, i(896))
	ai = a7 + h<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = ai
	am = ai + 1
	F = k
v:
	*I(p.Add(a, u(d))) = am
	if F != 0 {
		C = F
		goto q
	}
h:
	if l2 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	an = 18574840
	*I(p.Add(a, u(b))) = an
	l = b + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if 65535 < u(G) {
		goto d
	}
	ao = G & 255
	n = i(u(G) >> 8)
w:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	a9 = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+n<<2, i(0), 4)))))
	if o == a9 {
		goto d
	}
	ba = 68
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	ap = 3904
	aq = ao * ap
	ar = bb + aq
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	as = bc + bd*ap
	if u(as) <= u(ar) {
		goto l
	}
	H = aq
	q = ar
x:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+464, i(0), 4)))))
	if be&3 != 2 {
		goto y
	}
	bf = base.I32_div_s(H, i(3904))
	at = bf + n<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = at
	ax = at + 1
	J = q
z:
	*I(p.Add(a, u(l))) = ax
	if J == 0 {
		goto k
	}
	r = J
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 3768, 4)))
	K = 0
B:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	bh = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+K, i(0), 4)))))
	if t == bh {
		goto e
	}
	bi = 68
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	if u(s) < u(ay) {
		goto e
	}
	if u(bj+bk*896) <= u(s) {
		goto e
	}
	bl = base.I32_rem_u_s(s-ay, i(896))
	if bl == 0 {
		L = s
		goto C
	}
e:
	az = K + 4
	if az != 512 {
		K = az
		goto B
	}
	L = 0
C:
	if L == 0 {
		goto D
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 808, 4)))
	if bm == l0 {
		goto E
	}
D:
	bn = *I(p.Add(a, v(u(r))+3760))
	if bn != l0 {
		goto F
	}
E:
	bo = *I(p.Add(a, u(l4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 24, 4)))
	m.T0[bp].(func(*base.Module, i, i))(m, l4, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
F:
	aA = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, u(l)))
	if 65535 < u(N) {
		goto f
	}
	aB = N & 255
	w = i(u(N) >> 8)
G:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	br = 0
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aA+148+w<<2, i(0), 4)))))
	if x == br {
		goto f
	}
	bs = 68
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	aC = 3904
	aD = aB * aC
	aE = bt + aD
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(72), 4)))))
	aF = bu + bv*aC
	if u(aF) <= u(aE) {
		goto g
	}
	O = aD
	y = aE
H:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y+464, i(0), 4)))))
	if bw&3 != 2 {
		goto I
	}
	bx = base.I32_div_s(O, i(3904))
	aG = bx + w<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = aG
	aK = aG + 1
	P = y
J:
	*I(p.Add(a, u(l))) = aK
	if P != 0 {
		r = P
		goto A
	}
k:
	if l3 == 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*I(p.Add(a, v(u(b))+4)) = l4
	*I(p.Add(a, u(b))) = 11546608
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, bz, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
K:
	m.G0 = b + 16
	return
a:
	return
b:
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aW
	B = 0
	goto p
i:
	aa = e + 1
	if aa != 128 {
		R = 0
		e = aa
		goto m
	}
	goto b
o:
	Y = 896
	Z = g + Y
	if u(Z) < u(W) {
		A = A + Y
		g = Z
		goto n
	}
	goto i
c:
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(8), 4)))))
	am = a8
	F = 0
	goto v
j:
	al = h + 1
	if al != 128 {
		ad = 0
		h = al
		goto s
	}
	goto c
u:
	aj = 896
	ak = k + aj
	if u(ak) < u(ah) {
		E = E + aj
		k = ak
		goto t
	}
	goto j
d:
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an, i(8), 4)))))
	ax = bg
	J = 0
	goto z
l:
	aw = n + 1
	if aw != 256 {
		ao = 0
		n = aw
		goto w
	}
	goto d
y:
	au = 3904
	av = q + au
	if u(av) < u(as) {
		H = H + au
		q = av
		goto x
	}
	goto l
f:
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aA, i(8), 4)))))
	aK = by
	P = 0
	goto J
g:
	aJ = w + 1
	if aJ != 256 {
		aB = 0
		w = aJ
		goto G
	}
	goto f
I:
	aH = 3904
	aI = y + aH
	if u(aI) < u(aF) {
		O = O + aH
		y = aI
		goto H
	}
	goto g
	goto g
}
func Fn62235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var c u
	a := m.M
	var aL, b, aM, aN, aO, Q, d, z, R, e, aP, f, aQ, aR, S, T i
	var V, aS, aT, W, A, g, aU, aV, X, Y, Z, aa, aW, ab, B, C i
	var aX, aY, aZ, a0, ac, D, ad, h, a1, j, a2, a3, ae, af, ag, a4 i
	var a5, ah, E, k, a6, a7, ai, aj, ak, al, a8, am, F, an, l, G i
	var ao, n, a9, o, ba, bb, ap, aq, ar, bc, bd, as, H, q, be, bf i
	var at, au, av, aw, bg, ax, J, r, s, K, bh, t, bi, ay, bj, bk i
	var bl, az, L, bm, bn, bo, bp, bq, aA, N, aB, w, br, x, bs, bt i
	var aC, aD, aE, bu, bv, aF, O, y, bw, bx, aG, aH, aI, aJ, by, aK i
	var P, bz, bA i
	_, _, _, _, _ = aQ, a2, ba, bi, bs
	aL = m.G0
	b = aL - 16
	m.G0 = b
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, l4, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	Q = 18540956
	*I(p.Add(a, u(b))) = Q
	d = b + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16383 < u(z) {
		goto b
	}
	R = z & 127
	e = i(u(z) >> 7)
m:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aP = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+e<<2, i(0), 4)))))
	if f == aP {
		goto b
	}
	aQ = 68
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	S = 896
	T = R * S
	V = aR + T
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	W = aS + aT*S
	if u(W) <= u(V) {
		goto i
	}
	A = T
	g = V
n:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if aU&3 != 2 {
		goto o
	}
	aV = base.I32_div_s(A, i(896))
	X = aV + e<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = X
	ab = X + 1
	B = g
p:
	*I(p.Add(a, u(d))) = ab
	if B == 0 {
		goto h
	}
	C = B
q:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 804, 4)))
	if aX != l0 {
		goto r
	}
	aY = *I(p.Add(a, u(l4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, l4, C)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
r:
	ac = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, u(d)))
	if 16383 < u(D) {
		goto c
	}
	ad = D & 127
	h = i(u(D) >> 7)
s:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	a1 = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac+148+h<<2, i(0), 4)))))
	if j == a1 {
		goto c
	}
	a2 = 68
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	ae = 896
	af = ad * ae
	ag = a3 + af
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	ah = a4 + a5*ae
	if u(ah) <= u(ag) {
		goto j
	}
	E = af
	k = ag
t:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+436, i(0), 4)))))
	if a6&3 != 2 {
		goto u
	}
	a7 = base.I32_div_s(E, i(896))
	ai = a7 + h<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = ai
	am = ai + 1
	F = k
v:
	*I(p.Add(a, u(d))) = am
	if F != 0 {
		C = F
		goto q
	}
h:
	if l2 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	an = 18574840
	*I(p.Add(a, u(b))) = an
	l = b + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if 65535 < u(G) {
		goto d
	}
	ao = G & 255
	n = i(u(G) >> 8)
w:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	a9 = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+n<<2, i(0), 4)))))
	if o == a9 {
		goto d
	}
	ba = 68
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	ap = 3904
	aq = ao * ap
	ar = bb + aq
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	as = bc + bd*ap
	if u(as) <= u(ar) {
		goto l
	}
	H = aq
	q = ar
x:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+464, i(0), 4)))))
	if be&3 != 2 {
		goto y
	}
	bf = base.I32_div_s(H, i(3904))
	at = bf + n<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = at
	ax = at + 1
	J = q
z:
	*I(p.Add(a, u(l))) = ax
	if J == 0 {
		goto k
	}
	r = J
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 3768, 4)))
	K = 0
B:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	bh = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+K, i(0), 4)))))
	if t == bh {
		goto e
	}
	bi = 68
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	if u(s) < u(ay) {
		goto e
	}
	if u(bj+bk*896) <= u(s) {
		goto e
	}
	bl = base.I32_rem_u_s(s-ay, i(896))
	if bl == 0 {
		L = s
		goto C
	}
e:
	az = K + 4
	if az != 512 {
		K = az
		goto B
	}
	L = 0
C:
	if L == 0 {
		goto D
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 804, 4)))
	if bm == l0 {
		goto E
	}
D:
	bn = *I(p.Add(a, v(u(r))+3764))
	if bn != l0 {
		goto F
	}
E:
	bo = *I(p.Add(a, u(l4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 24, 4)))
	m.T0[bp].(func(*base.Module, i, i))(m, l4, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
F:
	aA = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, u(l)))
	if 65535 < u(N) {
		goto f
	}
	aB = N & 255
	w = i(u(N) >> 8)
G:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	br = 0
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aA+148+w<<2, i(0), 4)))))
	if x == br {
		goto f
	}
	bs = 68
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	aC = 3904
	aD = aB * aC
	aE = bt + aD
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(72), 4)))))
	aF = bu + bv*aC
	if u(aF) <= u(aE) {
		goto g
	}
	O = aD
	y = aE
H:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y+464, i(0), 4)))))
	if bw&3 != 2 {
		goto I
	}
	bx = base.I32_div_s(O, i(3904))
	aG = bx + w<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = aG
	aK = aG + 1
	P = y
J:
	*I(p.Add(a, u(l))) = aK
	if P != 0 {
		r = P
		goto A
	}
k:
	if l3 == 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*I(p.Add(a, v(u(b))+4)) = l4
	*I(p.Add(a, u(b))) = 11546672
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, bz, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
K:
	m.G0 = b + 16
	return
a:
	return
b:
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aW
	B = 0
	goto p
i:
	aa = e + 1
	if aa != 128 {
		R = 0
		e = aa
		goto m
	}
	goto b
o:
	Y = 896
	Z = g + Y
	if u(Z) < u(W) {
		A = A + Y
		g = Z
		goto n
	}
	goto i
c:
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(8), 4)))))
	am = a8
	F = 0
	goto v
j:
	al = h + 1
	if al != 128 {
		ad = 0
		h = al
		goto s
	}
	goto c
u:
	aj = 896
	ak = k + aj
	if u(ak) < u(ah) {
		E = E + aj
		k = ak
		goto t
	}
	goto j
d:
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an, i(8), 4)))))
	ax = bg
	J = 0
	goto z
l:
	aw = n + 1
	if aw != 256 {
		ao = 0
		n = aw
		goto w
	}
	goto d
y:
	au = 3904
	av = q + au
	if u(av) < u(as) {
		H = H + au
		q = av
		goto x
	}
	goto l
f:
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aA, i(8), 4)))))
	aK = by
	P = 0
	goto J
g:
	aJ = w + 1
	if aJ != 256 {
		aB = 0
		w = aJ
		goto G
	}
	goto f
I:
	aH = 3904
	aI = y + aH
	if u(aI) < u(aF) {
		O = O + aH
		y = aI
		goto H
	}
	goto g
	goto g
}
func Fn62720(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, d, k, w, x, e, y, l, z, A, B, C, n i
	var f, D, E, F, g, o, G, H, J, K, L, N, O, h, q, P i
	var j, Q, R, S, r, T i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	*I(p.Add(a, v(u(l0))+432)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	*I(p.Add(a, v(u(l0))+436)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(t) <= u(b) {
		goto b
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(w) <= u(k) {
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = x + k*896
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if y&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+436))
	if n == 0 {
		goto a
	}
	f = n
e:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(D) < u(f) {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	g = F + f<<8 + -256
	if g == E {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+448))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto f
	}
	L = Fn62717(m, l0, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto g
	}
f:
	O = *I(p.Add(a, v(u(l0))+436))
	h = O + 1
	*I(p.Add(a, v(u(l0))+436)) = h
	if h != 0 {
		f = h
		goto e
	}
a:
	q = 1
	*I(p.Add(a, v(u(l0))+436)) = q
	P = *I(p.Add(a, v(u(l0))+432))
	j = P + q
	*I(p.Add(a, v(u(l0))+432)) = j
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(Q) <= u(j)) {
		c = j
		goto d
	}
b:
	r = 1
	*I(p.Add(a, v(u(l0))+436)) = r
	T = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+432)) = T + r
	return 137
g:
	R = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+440)) = R
	S = *I(p.Add(a, v(u(l0))+436))
	*I(p.Add(a, v(u(l0))+444)) = S + 1
	return 0
c:
	return 0
}
func Fn62737(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, d, k, w, x, e, y, l, z, A, B, C, n i
	var f, D, E, F, g, o, G, H, J, K, L, N, O, h, q, P i
	var j, Q, R, S, r, T i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	*I(p.Add(a, v(u(l0))+336)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	*I(p.Add(a, v(u(l0))+340)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(t) <= u(b) {
		goto b
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(w) <= u(k) {
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = x + k*768
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if y&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+340))
	if n == 0 {
		goto a
	}
	f = n
e:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(D) < u(f) {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	g = F + f<<8 + -256
	if g == E {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+352))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto f
	}
	L = Fn62734(m, l0, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto g
	}
f:
	O = *I(p.Add(a, v(u(l0))+340))
	h = O + 1
	*I(p.Add(a, v(u(l0))+340)) = h
	if h != 0 {
		f = h
		goto e
	}
a:
	q = 1
	*I(p.Add(a, v(u(l0))+340)) = q
	P = *I(p.Add(a, v(u(l0))+336))
	j = P + q
	*I(p.Add(a, v(u(l0))+336)) = j
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(Q) <= u(j)) {
		c = j
		goto d
	}
b:
	r = 1
	*I(p.Add(a, v(u(l0))+340)) = r
	T = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+336)) = T + r
	return 137
g:
	R = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+344)) = R
	S = *I(p.Add(a, v(u(l0))+340))
	*I(p.Add(a, v(u(l0))+348)) = S + 1
	return 0
c:
	return 0
}
func Fn62767(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, d, k, w, x, e, y, l, z, A, B, C, n i
	var f, D, E, F, g, o, G, H, J, K, L, N, O, h, q, P i
	var j, Q, R, S, r, T i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(l0))+176)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+180)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(t) <= u(b) {
		goto b
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(w) <= u(k) {
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = x + k*576
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if y&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+180))
	if n == 0 {
		goto a
	}
	f = n
e:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(D) < u(f) {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	g = F + f<<8 + -256
	if g == E {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+192))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto f
	}
	L = Fn62764(m, l0, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto g
	}
f:
	O = *I(p.Add(a, v(u(l0))+180))
	h = O + 1
	*I(p.Add(a, v(u(l0))+180)) = h
	if h != 0 {
		f = h
		goto e
	}
a:
	q = 1
	*I(p.Add(a, v(u(l0))+180)) = q
	P = *I(p.Add(a, v(u(l0))+176))
	j = P + q
	*I(p.Add(a, v(u(l0))+176)) = j
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(Q) <= u(j)) {
		c = j
		goto d
	}
b:
	r = 1
	*I(p.Add(a, v(u(l0))+180)) = r
	T = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+176)) = T + r
	return 137
g:
	R = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+184)) = R
	S = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+188)) = S + 1
	return 0
c:
	return 0
}
func Fn62830(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, d, k, w, x, e, y, l, z, A, B, C, n i
	var f, D, E, F, g, o, G, H, J, K, L, N, O, h, q, P i
	var j, Q, R, S, r, T i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	*I(p.Add(a, v(u(l0))+616)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	*I(p.Add(a, v(u(l0))+620)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(t) <= u(b) {
		goto b
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(w) <= u(k) {
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = x + k*896
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if y&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+620))
	if n == 0 {
		goto a
	}
	f = n
e:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(D) < u(f) {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	g = F + f*192 + -192
	if g == E {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+632))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto f
	}
	L = Fn62827(m, l0, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto g
	}
f:
	O = *I(p.Add(a, v(u(l0))+620))
	h = O + 1
	*I(p.Add(a, v(u(l0))+620)) = h
	if h != 0 {
		f = h
		goto e
	}
a:
	q = 1
	*I(p.Add(a, v(u(l0))+620)) = q
	P = *I(p.Add(a, v(u(l0))+616))
	j = P + q
	*I(p.Add(a, v(u(l0))+616)) = j
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(Q) <= u(j)) {
		c = j
		goto d
	}
b:
	r = 1
	*I(p.Add(a, v(u(l0))+620)) = r
	T = *I(p.Add(a, v(u(l0))+616))
	*I(p.Add(a, v(u(l0))+616)) = T + r
	return 137
g:
	R = *I(p.Add(a, v(u(l0))+616))
	*I(p.Add(a, v(u(l0))+624)) = R
	S = *I(p.Add(a, v(u(l0))+620))
	*I(p.Add(a, v(u(l0))+628)) = S + 1
	return 0
c:
	return 0
}
func Fn62861(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, d, k, w, x, e, y, l, z, A, B, C, n i
	var f, D, E, F, g, o, G, H, J, K, L, N, O, h, q, P i
	var j, Q, R, S, r, T i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	*I(p.Add(a, v(u(l0))+520)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	*I(p.Add(a, v(u(l0))+524)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(t) <= u(b) {
		goto b
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(w) <= u(k) {
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = x + k*768
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if y&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+524))
	if n == 0 {
		goto a
	}
	f = n
e:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(D) < u(f) {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	g = F + f*192 + -192
	if g == E {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+536))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto f
	}
	L = Fn62858(m, l0, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto g
	}
f:
	O = *I(p.Add(a, v(u(l0))+524))
	h = O + 1
	*I(p.Add(a, v(u(l0))+524)) = h
	if h != 0 {
		f = h
		goto e
	}
a:
	q = 1
	*I(p.Add(a, v(u(l0))+524)) = q
	P = *I(p.Add(a, v(u(l0))+520))
	j = P + q
	*I(p.Add(a, v(u(l0))+520)) = j
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(Q) <= u(j)) {
		c = j
		goto d
	}
b:
	r = 1
	*I(p.Add(a, v(u(l0))+524)) = r
	T = *I(p.Add(a, v(u(l0))+520))
	*I(p.Add(a, v(u(l0))+520)) = T + r
	return 137
g:
	R = *I(p.Add(a, v(u(l0))+520))
	*I(p.Add(a, v(u(l0))+528)) = R
	S = *I(p.Add(a, v(u(l0))+524))
	*I(p.Add(a, v(u(l0))+532)) = S + 1
	return 0
c:
	return 0
}
func Fn62905(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, d, k, w, x, e, y, l, z, A, B, C, n i
	var f, D, E, F, g, o, G, H, J, K, L, N, O, h, q, P i
	var j, Q, R, S, r, T i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	*I(p.Add(a, v(u(l0))+360)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	*I(p.Add(a, v(u(l0))+364)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(t) <= u(b) {
		goto b
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(w) <= u(k) {
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = x + k*576
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if y&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+364))
	if n == 0 {
		goto a
	}
	f = n
e:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(D) < u(f) {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	g = F + f*192 + -192
	if g == E {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+376))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto f
	}
	L = Fn62902(m, l0, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto g
	}
f:
	O = *I(p.Add(a, v(u(l0))+364))
	h = O + 1
	*I(p.Add(a, v(u(l0))+364)) = h
	if h != 0 {
		f = h
		goto e
	}
a:
	q = 1
	*I(p.Add(a, v(u(l0))+364)) = q
	P = *I(p.Add(a, v(u(l0))+360))
	j = P + q
	*I(p.Add(a, v(u(l0))+360)) = j
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(Q) <= u(j)) {
		c = j
		goto d
	}
b:
	r = 1
	*I(p.Add(a, v(u(l0))+364)) = r
	T = *I(p.Add(a, v(u(l0))+360))
	*I(p.Add(a, v(u(l0))+360)) = T + r
	return 137
g:
	R = *I(p.Add(a, v(u(l0))+360))
	*I(p.Add(a, v(u(l0))+368)) = R
	S = *I(p.Add(a, v(u(l0))+364))
	*I(p.Add(a, v(u(l0))+372)) = S + 1
	return 0
c:
	return 0
}
func Fn62966(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, L, N, f, g, w, O, P, h, Q, x, R, l, S, T, y i
	var b, V, z, c, W, X, n, Y, o, Z, A, C, aa, ab, ac, D i
	var q, ad, ae, E, r, s, af, ag, ah, ai, aj, ak, F, G, al, t i
	var am, an, ao, H, ap i
	var d, K j
	_ = Z
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, v(u(l0))+184)) = e
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+188)) = L
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(N) <= u(e) {
		goto c
	}
	f = e
g:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if g == 0 {
		goto c
	}
	w = f & 255
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(O) <= u(w) {
		goto c
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	h = P + w*3904
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(464), 4)))))
	if Q&3 != 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if R == 0 {
		goto h
	}
	l = x + 40
	d = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 504, 8)))
	S = base.B2i32(d == 0)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if T != 1 {
		goto i
	}
	b = S ^ 1
d:
	V = *I(p.Add(a, v(u(l))+8))
	switch V {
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
		z = 0
	}
o:
	c = z
b:
	if c == 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+188))
	if W != 1 {
		goto a
	}
e:
	n = *I(p.Add(a, v(u(l0))+200))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if u(Y) < 2 {
		goto p
	}
	o = n + 64
	Z = 18700992
	A = 18701016
	C = 128
	aa = *I(p.Add(a, base.MemoryEA(m, 18700992, 156, 4)))
	if aa != 0 {
		goto q
	}
	r = C
	s = A
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[63]))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 656, 4)))
	ah = i(*B(p.Add(a, v(u(o))+12)))
	ai = *I(p.Add(a, v(u(o))+8))
	aj = Fn63386(m, 0, s, af, n+77, ag, ah, ai)
	a = m.M
	if aj == 0 {
		goto r
	}
p:
	ak = Fn62963(m, l0, h, 18700992)
	a = m.M
	if ak == 0 {
		goto s
	}
r:
	F = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(l0))+188)) = F + 1
	if F == 0 {
		goto e
	}
a:
	G = 1
	*I(p.Add(a, v(u(l0))+188)) = G
	al = *I(p.Add(a, v(u(l0))+184))
	t = al + G
	*I(p.Add(a, v(u(l0))+184)) = t
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(am) <= u(t)) {
		f = t
		goto g
	}
c:
	H = 1
	*I(p.Add(a, v(u(l0))+188)) = H
	ap = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = ap + H
	return 137
s:
	an = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+192)) = an
	ao = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(l0))+196)) = ao + 1
	return 0
h:
	X = *I(p.Add(a, v(u(l0))+188))
	if X != 1 {
		goto a
	}
	goto e
i:
	y = -1
	if d == 0 {
		b = y
		goto d
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if v(d) < v(K) {
		b = y
		goto d
	}
	b = base.B2i32(v(K) < v(d))
	goto d
m:
	z = base.B2i32(0 < b)
	goto o
n:
	c = i(u(b) >> 31)
	goto b
l:
	c = base.B2i32(b < 1)
	goto b
k:
	c = base.B2i32(-1 < b)
	goto b
j:
	c = base.B2i32(b == 0)
	goto b
q:
	ab = *I(p.Add(a, base.MemoryEA(m, 18700992, 164, 4)))
	ac = Fn27273(m)
	a = m.M
	D = *I(p.Add(a, k[64]))
	if u(ac+-1) < u(ab) {
		goto t
	}
	q = A
u:
	if D == 0 {
		r = C
		s = q
		goto f
	}
	ad = *I(p.Add(a, k[65]))
	ae = Fn27273(m)
	a = m.M
	if u(ae+-1) < u(ad) {
		goto v
	}
	E = 128
w:
	r = E
	s = q
	goto f
t:
	q = D
	goto u
v:
	E = 136
	goto w
}
func Fn63164(m *base.Module) int64 {
	var H u
	a := m.M
	var k, l, n, o, q, d, r, s, J, K, e, t, w, b, x, y i
	var L, N, f, z, A, B, O, P, g, c, C, D, Q, R, h, E i
	var F, G, S, T, j i
	k = 0
	l = k
	n = 1
	o = k
	for {
		H++
		if H&8191 == 0 {
			base.SpinRelax()
		}
		q = 0
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 18543032, 4)))
		r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(76), 4)))))
		if r == q {
			e = q
		} else {
			s = r << 10
			J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(144), 4)))))
			if J == 1024 {
				e = s
			} else {
				K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(144), 4)))))
				e = s + K + -1024
			}
		}
		t = e + o
		w = 1
		if n&w != 0 {
			l = w
			n = 0
			o = t
			continue
		}
		break
		break
	}
	b = 0
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18543116), 4)))))
	if x == b {
		f = b
	} else {
		y = x << 10
		L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18543184), 4)))))
		if L == 1024 {
			f = y
		} else {
			N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18543184), 4)))))
			f = y + N + -1024
		}
	}
	z = 0
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(18547392), 4)))))
	if A == z {
		g = b
	} else {
		B = A << 8
		O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18547460), 4)))))
		if O == 256 {
			g = B
		} else {
			P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18547460), 4)))))
			g = B + P + -256
		}
	}
	c = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(18548596), 4)))))
	if C == c {
		h = c
	} else {
		D = C << 12
		Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18548664), 4)))))
		if Q == 4096 {
			h = D
		} else {
			R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18548664), 4)))))
			h = D + R + -4096
		}
	}
	E = 0
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(18569436), 4)))))
	if F == E {
		j = c
	} else {
		G = F << 8
		S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18569504), 4)))))
		if S == 256 {
			j = G
		} else {
			T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18569504), 4)))))
			j = G + T + -256
		}
	}
	return base.I64_extend_i32_u(f + t + g + h + j)
}
func Fn63864(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, y, z, f, A, C, g, n, o, D, K, L, q, E, c, N i
	var O, P, Q, R, S, T, r, h, d, s, F, e, G, t, H, U i
	var V, J, w, W, j, X, x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297228, 4)))
	*I(p.Add(a, v(u(l0))+v(k[66]))) = l
	y = 137
	z = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	if f < 0 {
		goto d
	}
	A = f
e:
	if u(A) <= u(l) {
		x = y
		goto a
	}
	C = l0 + 64
	g = l
	n = z
	o = f
	D = i(u(f) >> 31)
f:
	K = i(*B(p.Add(a, v(u(l0))+v(k[67]))))
	if K != 1 {
		r = g
		h = n
		d = o
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D&1 != 0 {
		goto g
	}
	q = C
h:
	if q == 0 {
		r = g
		h = n
		d = o
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297232, 4)))
	c = q + g*1056
	N = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, E, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if P != 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(l0))+68))
	S = *I(p.Add(a, v(u(l0))+60))
	T = *I(p.Add(a, v(u(l0))+v(k[66])))
	r = T
	h = R
	d = S
b:
	s = r + 1
	*I(p.Add(a, v(u(l0))+v(k[66]))) = s
	if d < 0 {
		goto k
	}
	F = d
l:
	if u(s) < u(F) {
		g = s
		n = h
		o = d
		D = i(u(d) >> 31)
		goto f
	}
	x = y
a:
	return x
d:
	A = z
	goto e
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = 64
	if u(e) < u(G) {
		goto m
	}
	t = G
n:
	*I(p.Add(a, v(u(l0))+v(k[68]))) = t
	H = l0 + 296120
	if e == 0 {
		J = t
		goto o
	}
	if e == 0 {
		goto p
	}
	U = *I(p.Add(a, u(c)))
	base.MemoryCopy(m, H, U, e)
p:
	V = *I(p.Add(a, v(u(l0))+v(k[68])))
	J = V
o:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+J)), 0, 1))) = b(w)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1048, 4)))
	j = *I(p.Add(a, v(u(c))+1036))
	if j == w {
		goto c
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+296192, c+8, j)
c:
	*I(p.Add(a, v(u(l0))+v(k[69]))) = W
	*I(p.Add(a, v(u(l0))+v(k[70]))) = j
	X = *I(p.Add(a, v(u(l0))+v(k[66])))
	*I(p.Add(a, v(u(l0))+v(k[71]))) = X + 1
	x = w
	goto a
g:
	q = L
	goto h
i:
	return 0
k:
	F = h
	goto l
m:
	t = e
	goto n
}
func Fn64061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, e, y, f, z, A, C, c i
	var d, g i
	var k j
	_ = s
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211264, 1))))
	if n != 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296101, 1))) = b(o)
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(y-f) < 2168 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2168
	c = f
d:
	if c == 0 {
		goto e
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11572116
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2164, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 930576
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11561408
	*B(p.Add(a, v(u(c))+1841)) = b(d)
e:
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297592, 4))) = c
	return 0
a:
	return 0
c:
	z = Fn52150(m, e, 2168)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, x, y, z, e, A, h, k, C, D, E, F, G i
	var l, K, L, N, O, P, Q, n, R, S, T, U, V, W, o, q i
	var X, Y, Z, aa, r, s, t, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, w i
	var ao j
	_, _, _, _, _ = F, P, V, Z, am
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
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = x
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
	case 4:
		goto k
	default:
	}
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w != 0 {
		c = w
		d = d + 4
		goto d
	}
c:
	return 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(e)>>3))), 0, 1))))
	if i(u(A)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 1120, 8)))
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, j, i) i)(m, c, ao, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1112, 4)))
	if q == 0 {
		goto l
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, c, o+88, q, 16044356)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, c, R, S, 16044356)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, c, K, L, 16044356)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, c, k, C, 16044356)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto a
	}
b:
	return 0
l:
	r = 0
	s = *I(p.Add(a, v(u(c))+12))
	if s == r {
		goto m
	}
	t = s + r
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ad = ab | ac
	*B(p.Add(a, u(t))) = b(ad)
n:
	goto a
m:
	ae = i(*B(p.Add(a, v(u(c))+16)))
	if ae != 1 {
		goto o
	}
	af = 1
	*B(p.Add(a, v(u(c))+17)) = b(af)
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = ai
o:
	goto n
}
func Fn64366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, o, q, r, f, d, c, s, t, w, e, x, g, y, z i
	var A, C, D, E, F, G, J, K, L, N, O, P, Q, R, S, T i
	var V, W, h, k i
	var X, Y j
	_, _, _, _, _, _ = z, D, J, N, R, V
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	q = *I(p.Add(a, v(u(l0))+948))
	r = base.I32_div_s(o-q, i(56))
	if u(r) <= u(n) {
		k = 137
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
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	g = s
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
	case 4:
		goto l
	case 5:
		goto m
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
	k = 0
c:
	return k
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(e)>>3))), 0, 1))))
	if i(u(x)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	g = e
	goto g
m:
	T = *I(p.Add(a, v(u(l0))+936))
	V = Fn10906(m, c, l0+680, T, 16044356)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
l:
	Y = j(*U(p.Add(a, v(u(l0))+676)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, c, Y, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
k:
	L = *I(p.Add(a, v(u(l0))+672))
	N = Fn10906(m, c, l0+480, L, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
j:
	X = j(*U(p.Add(a, v(u(l0))+476)))
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	J = m.T0[G].(func(*base.Module, i, j, i) i)(m, c, X, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
i:
	C = *I(p.Add(a, v(u(l0))+472))
	D = Fn10906(m, c, l0+216, C, 16044356)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
h:
	y = *I(p.Add(a, v(u(l0))+212))
	z = Fn10906(m, c, l0+20, y, 16044356)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto a
	}
b:
	return 0
}
func Fn65549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, e, f, F, G, H, s, K, L, b, N, O, P, t, w, x i
	var Q, y, R, c, l, z i
	var S, T, d, g, h, k, n, o, q, A, C, U, V, D, E j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	e = l2
c:
	if e < 4 {
		goto d
	}
	f = l1 + e
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-1)), 0, 1))))
	if F != 32 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 1))))
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-3)), 0, 1))))
	if H != 0 {
		goto a
	}
	s = e + -4
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+l1)), 0, 1))))
	if K == 0 {
		e = s
		goto c
	}
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b = l1
	d = S
	g = T
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	t = N<<16 | O<<24 | P<<8
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	x = t | w
	if u(L) < u(x) {
		c = 65533
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>6))), 0, 4)))
	if y == 0 {
		c = x
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y+w*12)), 8, 4)))
	c = R
b:
	h = 63
	k = 8
	n = (d+g&h)*base.I64_extend_i32_u(i(u(c)>>24)) + g<<(uint(k)%64) ^ g
	l = 255
	o = (d+n&h+3)*base.I64_extend_i32_u(i(u(c)>>16)&l) + n<<(uint(k)%64) ^ n
	z = 8
	q = (d+o&h+6)*base.I64_extend_i32_u(i(u(c)>>(uint(z)%32))&l) + o<<(uint(k)%64) ^ o
	A = (d+q&h+9)*base.I64_extend_i32_u(c&l) + q<<(uint(k)%64) ^ q
	C = d + 12
	if u(b+z) <= u(f) {
		b = b + 4
		d = C
		g = A
		goto e
	}
	D = C
	E = A
f:
	*J(p.Add(a, u(l3))) = E
	*J(p.Add(a, u(l4))) = D
	return
d:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	D = U
	E = V
	goto f
}
func Fn65562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, c, d, A, C, k, D, E, F, G, s, H, J, K, L i
	var t, N, l, e, O, n, P, o, Q, w, f, g, R, S, x, T i
	var U, y, h, j, z i
	if l2 == 0 {
		z = l3
		goto d
	}
	q = l1 + l2
	if l5 != 0 {
		goto e
	}
	r = 4
f:
	c = l1
	d = l3
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	k = m.T0[C].(func(*base.Module, i, i, i) i)(m, l0, c, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	switch k {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	J = *I(p.Add(a, v(u(l0))+64))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<2)), 1024, 4)))
	if t == 0 {
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	l = t + N*12
k:
	if l == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l+r)), 0, 4)))
	if e < 65536 {
		goto l
	}
	O = i(u(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(O)
	n = d + 1
m:
	P = i(u(e) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(P)
	o = n + 1
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(e)
	h = c + k
	j = o + 1
c:
	if u(h) < u(q) {
		c = h
		d = j
		goto g
	}
	z = j
d:
	return z - l3
e:
	r = 0
	goto f
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+T)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(U)
	y = 1
	h = c + y
	j = d + y
	goto c
a:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(R)
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(S)
	x = 2
	h = f + x
	j = g + x
	goto c
b:
	if k != 3 {
		f = c
		g = d
		goto a
	}
	Q = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
	w = 1
	f = c + w
	g = d + w
	goto a
j:
	E = *I(p.Add(a, v(u(l0))+64))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F+G<<2)), 0, 4)))
	if s == 0 {
		f = c
		g = d
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	l = s + H*12
	goto k
h:
	return 0
l:
	if e < 256 {
		o = d
		goto n
	}
	n = d
	goto m
}
func Fn65642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, P, c, Q, n, o, y, b, R, d, S, e, z, A, B i
	var C, T, q, D, E, r, f, s, F, g, G, t, H, J, V, K i
	var w, h, W, x i
	var L, X, Y, N, O j
	_ = P
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	P = base.B2i32(k < l)
	if k < l {
		goto b
	}
	c = l0
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if k < l {
		goto d
	}
	n = l1
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	b = o + y
	R = *I(p.Add(a, v(u(c))+8))
	d = Fn65647(m, Q+base.B2i32(R < b), l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 1 {
		q = e
		goto g
	}
	z = b<<2 + e
	A = e + 4
	if u(A) < u(z) {
		goto h
	}
	B = A
i:
	C = (B+(e^-1))&-4 + 4
	if C == 0 {
		goto j
	}
	base.MemoryFill(m, e, i(0), C)
j:
	T = *I(p.Add(a, u(d)))
	q = T
g:
	if o < 1 {
		K = q
		goto k
	}
	D = *I(p.Add(a, u(n)))
	E = 2
	r = *I(p.Add(a, u(c)))
	f = q
	s = D
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if F == 0 {
		goto m
	}
	g = 0
	L = 0
n:
	G = f + g
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))))
	Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(r+g)), 0, 4))))
	N = L + X + Y*base.I64_extend_i32_u(F)
	*U(p.Add(a, u(G))) = u(N)
	O = j(v(N) >> 32)
	t = g + 4
	if u(r+t) < u(r+y<<(uint(E)%32)) {
		g = t
		L = O
		goto n
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 4))) = u(O)
m:
	H = 4
	J = s + H
	if u(J) < u(D+o<<(uint(E)%32)) {
		f = f + H
		s = J
		goto l
	}
	V = *I(p.Add(a, u(d)))
	K = V
k:
	if b < 1 {
		x = b
		goto a
	}
	w = b<<2 + K + -4
	h = b
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if W != 0 {
		x = h
		goto a
	}
	if 1 < h {
		w = w + -4
		h = h + -1
		goto o
	}
	x = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = x
	return d
b:
	c = l1
	goto c
d:
	n = l0
	goto e
f:
	return 0
h:
	B = z
	goto i
}
func Fn65677(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var w, e, f, x, g, h, y, c, k, l, n, o, q, z, d, A i
	var r i
	var C, s, D, t j
	if l0 < 8385960 {
		goto b
	}
	if v(l0) < 10000000000 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = 0
	C = Fn65678(m, l0, l1, e, l2)
	a = m.M
	if C != -1 {
		r = e
		goto a
	}
	*I(p.Add(a, u(l2))) = w
c:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	f = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = x | f
	return 1
a:
	return r
b:
	if !(-8385960 < l0) {
		base.MemoryFill(m, l1, i(0), i(40))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 59
		*J(p.Add(a, v(u(l1))+12)) = 253403071302
		g = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = g
		h = 1
		*B(p.Add(a, v(u(l1))+28)) = b(h)
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = y | g
		return h
	}
	s = 63
	D = j(v(l0) >> (uint(s) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(D)
	t = l0 >> (uint(s) % 64)
	c = base.I32_wrap_i64(l0 ^ t - t)
	k = 100
	l = base.I32_div_u_s(c, k)
	n = c - l*k
	if 59 < u(n) {
		goto d
	}
	o = base.I32_rem_u_s(l, i(100))
	if u(o) < 60 {
		goto e
	}
d:
	base.MemoryFill(m, l1, i(0), i(40))
	q = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = q
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = z | q
	return 1
e:
	d = 0
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, v(u(l1))+20)) = n
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(l1))+16)) = o
	*I(p.Add(a, v(u(l1))+24)) = d
	A = base.I32_div_u_s(c, i(10000))
	*I(p.Add(a, v(u(l1))+12)) = A
	r = d
	goto a
}
func Fn66190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, t, e, C, k, Z, l, aa, D, ab, E, g, ac i
	var c, n, w, ad, ae, o, x, F, d, af, q, ag, G, ah, H, ai i
	var K, aj, r, L, s, f, N, ak, O, al, am, h, an, ao, P, ap i
	var y, Q, aq, z i
	var ar, R, A, B, as, T, at, au, av, V j
	_, _ = aa, ag
	W = m.G0
	b = W - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -4294967296
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = *I(p.Add(a, v(u(l0))+4))
	t = (Y + -1) & l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(X+t<<2)), 0, 4)))
	if e == l2 {
		s = t
		f = e
		goto b
	}
	if e == 0 {
		goto c
	}
	if e&1 != 0 {
		goto c
	}
	C = e
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if k == l2 {
		goto i
	}
	if k != 0 {
		C = k
		goto h
	}
i:
	if k != 0 {
		s = t
		f = e
		goto b
	}
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 19, 1))))
	aa = base.B2i32(l < 0)
	if l < 0 {
		goto j
	}
	D = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = D
	ab = *I(p.Add(a, v(u(l2))+8))
	if l < 0 {
		goto l
	}
	E = l2 + 8
m:
	*I(p.Add(a, v(u(b))+32)) = E
	ar = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = ar
	g = b + 40
	ac = m.G0
	c = ac - 32
	m.G0 = c
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	n = base.I32_wrap_i64(R)
	A = 32
	B = j(v(R) >> (uint(A) % 64))
	w = base.I32_wrap_i64(B)
	as = Fn66222(m, base.I64_extend_i32_u(i(14735408)), n, w)
	a = m.M
	ad = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, v(u(l0))+4))
	T = (as + B) * 3432918353
	at = j(*U(p.Add(a, v(u(l0))+8)))
	o = (ae + -1) & base.I32_wrap_i64(j(v((T&4294967295^at^j(v(T)>>(uint(A)%64)))*-7046029254386353131)>>(uint(A)%64)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ad+o<<2)), 0, 4)))
	F = x & 1
	if x == 0 {
		goto d
	}
	if F != 0 {
		goto d
	}
	d = x
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	ag = base.B2i32(q < 0)
	if q < 0 {
		goto o
	}
	G = q
p:
	if G != w {
		goto e
	}
	ah = *I(p.Add(a, v(u(d))+8))
	if q < 0 {
		goto q
	}
	H = d + 8
r:
	ai = Fn9463(m, H, n, w)
	a = m.M
	if ai != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = o
	*I(p.Add(a, u(g))) = d
f:
	m.G0 = c + 32
	aj = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aj+r<<2)), 0, 4)))
	if L&1 != 0 {
		goto s
	}
	s = r
	f = L
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if f != l2 {
		goto t
	}
	O = N
u:
	al = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(al+s<<2)), 0, 4))) = O
	h = s
v:
	an = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = an + -1
	ao = *I(p.Add(a, v(u(l0))+12))
	if h != ao {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+4))
	if u(P) <= u(h) {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+16))
	y = ap + h<<2
	Q = h
w:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if aq != 0 {
		goto a
	}
	z = Q + 1
	*I(p.Add(a, v(u(l0))+12)) = z
	if P != z {
		y = y + 4
		Q = z
		goto w
	}
a:
	m.G0 = b + 48
	return
s:
	V = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = V
	*J(p.Add(a, u(b))) = V
	Fn66250(m, l0, r, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto x
	}
	h = r
	goto v
j:
	D = Z
	goto k
l:
	E = ab
	goto m
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = o
	*I(p.Add(a, u(g))) = 0
	goto f
d:
	if F == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = B
	*I(p.Add(a, v(u(c))+16)) = n
	if n != 0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+16)) = 9359917
y:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = au
	av = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = av
	Fn66261(m, g, l0, o, c, b+24)
	a = m.M
	goto f
e:
	K = *I(p.Add(a, u(d)))
	if K != 0 {
		d = K
		goto n
	}
	goto g
o:
	G = af
	goto p
q:
	H = ah
	goto r
t:
	ak = Fn66217(m, l2, N)
	a = m.M
	*I(p.Add(a, u(f))) = ak
	O = f
	goto u
x:
	return
}
