package p239

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p238"
	"sync/atomic"
	p "unsafe"
)

func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, d, q, g, b, r, h, s, j, t, f, k, w, x, y i
	var z, l, A, B, C, D, n, E, c i
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == e {
		c = e
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		c = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3700, 4)))
	if g != 0 {
		f = g
		goto d
	}
	b = Fn1239(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+3700)) = b
	h = -1
	if b == 0 {
		c = h
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3744, 4)))
	if s == 0 {
		f = b
		goto d
	}
	if b != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		c = h
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+3700))
	f = t
d:
	*I(p.Add(a, v(u(l0))+52)) = 1
	k = l0 + 3696
	w = Fn1229(m, k, f, d+12, l2, l1, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch w {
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
	*I(p.Add(a, v(u(l0))+52)) = 1
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 531362, 2282, 533169)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 20, 786691, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = -1
b:
	m.G0 = d + 16
	return c
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = 65
	j = 1
	goto f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c = B
	goto b
h:
	*I(p.Add(a, v(u(l0))+52)) = 6
	goto c
i:
	*I(p.Add(a, v(u(l0))+52)) = 5
	goto c
g:
	*I(p.Add(a, v(u(l0))+52)) = 1
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531362, 2269, 533169)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 20, 405, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, x, f, n, d, y, z, A, o, C, q, D, c, g, h, r i
	var E, F, G, e, j, k, s, H, J, t, w, K, L, N i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 496, 4)))
	if x == 0 {
		goto b
	}
	f = Fn9478(m, l0)
	a = m.M
	n = (l5+l3)<<1 + f + 3
	d = Fn3730(m, n, 531362, 7052)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531362, 7053, 77454)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	Fn863(m, l1, 80, 524303, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
b:
	return 1
c:
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l0, f)
d:
	q = d + f
	D = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(D)
	c = q + 1
	g = l2
	h = l3
e:
	if h == 0 {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r&15)), 9367184, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(E)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>4))), 9367184, 1))))
	*B(p.Add(a, u(c))) = b(F)
	c = c + 2
	g = g + 1
	h = h + -1
	goto e
a:
	return 0
f:
	G = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
	e = c + 1
	j = l4
	k = l5
g:
	if k != 0 {
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(s&15)), 9367184, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(H)
		J = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>4))), 9367184, 1))))
		*B(p.Add(a, u(e))) = b(J)
		e = e + 2
		j = j + 1
		k = k + -1
		goto g
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(t)
	w = *I(p.Add(a, v(u(l))+496))
	if w == t {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, K, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	Fn3736(m, d, n, 531362, 7075)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, c, g, L, s, t, N, d, j, O, w, P, Q, x, R i
	var S, T, U, y, k, l, z, A, C, D, E, V, h, n, o, q i
	var W, F, G, H, r, J, e, X i
	f = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = f
	g = Fn3747(m, l1, 528562, 673)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if g == 0 {
		e = f
		goto a
	}
	s = 44
	t = Fn9470(m, g, s)
	a = m.M
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if N == s {
		goto f
	}
	d = 0
g:
	if d == 0 {
		goto h
	}
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(j)
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if O == j {
		e = j
		goto a
	}
	w = 0
	P = Fn3753(m, d+1, c+4, w, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		e = w
		goto a
	}
h:
	x = 0
	R = Fn3753(m, g, c+4, x, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		e = x
		goto a
	}
	if d != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+8)) = T
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if U != 0 {
		goto j
	}
	E = 0
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if V == 0 {
		e = E
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, v(u(c))+8))
	q = 0
	if h == q {
		r = q
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if W != 0 {
		r = q
		goto c
	}
	F = 0
	if n == 1 {
		G = F
		goto l
	}
	if 16384 < u(n) {
		goto d
	}
	G = n
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 2392, 4))) = G
	if o == 1 {
		H = F
		goto m
	}
	if 16384 < u(o) {
		goto d
	}
	H = o
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 2396, 4))) = H
	r = 1
c:
	J = r
n:
	e = J
a:
	Fn3734(m, g, 528562, 718)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = c + 16
		return e
	}
b:
	return 0
f:
	d = t
	goto g
j:
	y = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, v(u(c))+8))
	z = 0
	if k == 1 {
		A = z
		goto o
	}
	if 16384 < u(k) {
		goto e
	}
	A = k
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 516, 4))) = A
	if l == 1 {
		C = z
		goto p
	}
	if 16384 < u(l) {
		goto e
	}
	C = l
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 520, 4))) = C
	D = 1
q:
	E = D
	goto k
e:
	D = 0
	goto q
d:
	J = 0
	goto n
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, w, c, g, d, o, x, e, f, y, q, z, A, r, s i
	var C, h, j, D, E, t, F, k, G, H i
	if 1 <= l2 {
		goto d
	}
	h = 152
	j = 0
b:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 524003, 139, 898761)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 13, h, t, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = j
e:
	if l0 == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G == k {
		goto c
	}
f:
	Fn1157(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	return 0
d:
	if l0 == 0 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 0 {
		c = l
		goto h
	}
g:
	n = Fn1156(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	c = n
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u(d) <= 7 {
		goto i
	}
	h = 220
	j = c
	goto b
a:
	return 0
i:
	o = g + 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = d&7 | x&-16 | 8
	e = l2 + -1
	if l2 == 1 {
		r = o
		s = 0
		goto j
	}
	f = Fn3730(m, e, 524003, 121)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, f, o, e)
l:
	q = f + l2 + -2
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	A = z & (i(255) << (uint(d) % 32))
	*B(p.Add(a, u(q))) = b(A)
	r = g + l2
	s = f
j:
	Fn1074(m, c, s, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = 3
	if l0 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
m:
	*I(p.Add(a, u(l1))) = r
	return c
k:
	if d == 0 {
		k = c
		goto e
	}
	h = d
	j = c
	goto b
}
func Fn1583(m *base.Module) int32 {
	a := m.M
	var f, s, d, t, w, x, y, j, l, z, c, A, B, C, D, E i
	var F, n, g, o, G, b, q, r, H, J, h, K, L, N, O, P i
	var Q, R, e i
	_, _ = z, C
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	t = Fn4030(m, 17636732, 461)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		e = f
		goto b
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17636736, 4)))
	if y == x {
		e = f
		goto b
	}
	j = 0
	l = *I(p.Add(a, k[0]))
	if l == j {
		e = j
		goto b
	}
	z = Fn9546(m, l+36)
	a = m.M
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(17636740), i(0), 4)))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(17636740), i(0), 4))), u(A))
	B = *I(p.Add(a, k[0]))
	C = Fn9550(m, B+36)
	a = m.M
	D = *I(p.Add(a, k[0]))
	Fn4018(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if c != 0 {
		goto e
	}
	n = -1
f:
	if n < 1 {
		goto g
	}
	g = 0
	if c == g {
		b = g
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
		b = g
		goto d
	}
	G = Fn4787(m, c, o+-1)
	a = m.M
	b = G
d:
	if b == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if r == 0 {
		h = q
		goto h
	}
	m.T0[r].(func(*base.Module, i))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(b)))
	h = J
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = K + -1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn3734(m, L, 530052, 611)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn3734(m, O, 530052, 612)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn3734(m, b, 530052, 613)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
b:
	m.G0 = d + 16
	return e
a:
	return 0
g:
	Fn4778(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 1
	goto b
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = F
	goto f
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var o, P, c, x, y, e, d, b, Q, z, A, R, C, f i
	var h, q, D, k, E, g, l, n, F, G, r, s, S, T, t, H j
	var U, I, K, V, L, w, N, O j
	o = 0
	h = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	x = o
	y = o
	q = h
	D = h
	k = h
	E = h
	e = o
	for {
		if e == 8 {
			break
		}
		d = x
		b = y
		g = q
		l = D
		for {
			if 55 < u(b) {
				break
			}
			if 55 < u(d) {
				break
			}
			Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
			if d == 55 {
				z = l3 ^ -1
			} else {
				z = -1
			}
			n = base.I64_extend_i32_u(Q&z) & 255
			F = 0
			if b&64 == 0 {
				if b == 0 {
					r = n
					s = F
				} else {
					G = base.I64_extend_i32_u(b)
					r = n << (uint(G) % 64)
					s = j(v(n)>>(uint(base.I64_extend_i32_u(64-b))%64)) | F<<(uint(G)%64)
				}
			} else {
				r = 0
				s = n << (uint(base.I64_extend_i32_u(b+-64)) % 64)
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
			S = *J(p.Add(a, v(u(c))+8))
			T = *J(p.Add(a, u(c)))
			d = d + 1
			b = b + 8
			g = T | g
			l = S | l
			continue
			break
		}
		A = e << 3
		if e == 7 {
			t = g
		} else {
			t = g & 72057594037927935
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 8))) = t
		H = k + t
		U = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 9451504, 8)))
		I = E + base.I64_extend_i32_u(base.B2i32(v(H) < v(k))) - base.I64_extend_i32_u(base.B2i32(v(H) < v(U)))
		K = 56
		x = d
		y = b + -56
		q = j(v(g)>>(uint(K)%64)) | l<<8
		D = j(v(l) >> (uint(K) % 64))
		k = I
		E = I >> 63
		e = e + 1
		continue
		break
	}
	if l2 != 0 {
		L = -1
	} else {
		R = m.G0
		C = 64
		f = R - C
		m.G0 = f
		Fn2202(m, f, l0, l0)
		a = m.M
		Fn2200(m, f)
		a = m.M
		V = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		m.G0 = f + C
		L = 0 - V&1 ^ -1
	}
	m.G0 = c + 16
	w = 0
	if q == w {
		N = L
	} else {
		N = w
	}
	if k == 0 {
		O = w
	} else {
		O = N
	}
	return O
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, g, h, e, q, C, c, r, d, f, s, D i
	var E, l, F, G, t, n, H, J, w, K, x, o, L, N, y, z j
	var O, A j
	B = m.G0
	b = B - 64
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(60))
	g = 0
	h = 0
	for {
		if g == 14 {
			break
		}
		E = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1+g<<2)), 0, 4))))
		l = 0
		e = 0
		for {
			if e == 56 {
				break
			}
			q = b + e
			F = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
			G = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4))))
			t = l + F + G*E
			*U(p.Add(a, u(q))) = u(t)
			l = j(v(t) >> 32)
			e = e + 4
			continue
			break
		}
		*U(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = u(l)
		C = *I(p.Add(a, u(b)))
		n = 0
		c = 0
		for {
			if c == 56 {
				break
			}
			r = b + c
			H = j(*U(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))))
			J = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4))))
			w = n + H + J*base.I64_extend_i32_u(C*-1366193211)
			if c == 0 {
			} else {
				*U(p.Add(a, base.MemoryEA(m, v(u(r+-4)), 0, 4))) = u(w)
			}
			n = j(v(w) >> 32)
			c = c + 4
			continue
			break
		}
		K = j(*U(p.Add(a, v(u(b))+56)))
		x = n + base.I64_extend_i32_u(h) + K
		*U(p.Add(a, v(u(b))+52)) = u(x)
		g = g + 1
		h = base.I32_wrap_i64(j(v(x) >> 32))
		continue
		break
	}
	o = 0
	d = 0
	for {
		if d == 56 {
			break
		}
		L = j(*U(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))))
		N = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4))))
		y = o + L - N
		*U(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = u(y)
		o = y >> 32
		d = d + 4
		continue
		break
	}
	z = 0
	f = 0
	for {
		if f == 56 {
			break
		}
		s = l0 + f
		O = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[1]))), 0, 4)))
		A = z + O + base.I64_extend_i32_u(D&(h+base.I32_wrap_i64(o)))
		*U(p.Add(a, u(s))) = u(A)
		z = j(v(A) >> 32)
		f = f + 4
		continue
		break
	}
	m.G0 = b + 64
	return
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, g, r, c, C j
	var h, k, l, d, a, D, s, t, e, n, w, o, x, y, z, A i
	var f, q i
	B = j(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 2))))
	h = 1
	k = base.I32_div_u_s(i(446), (l2+h)&65535)
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+k<<3)), 16, 8))) = 4294967295
	l = i(2) << (uint(l2) % 32)
	g = B
	d = k + h
	a = h
	for {
		if a == 30 {
			break
		}
		if u(a) < 28 {
			D = *I(p.Add(b, base.MemoryEA(m, v(u(l1+a<<1&-4)), 0, 4)))
			s = a << 4
			t = s
			r = g + base.I64_extend_i32_u(i(u(D)>>(uint(s)%32))<<16)
		} else {
			t = a << 4
			r = g
		}
		e = l0 + d<<3
		c = r
		n = d
		for {
			if c&65535 == 0 {
				break
			}
			w = base.I32_wrap_i64(c)
			o = base.I32_ctz(w)
			*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = t + -16 + o
			x = i(u(w) >> (uint(o) % 32))
			if x&l != 0 {
				y = l
			} else {
				y = 0
			}
			z = x&i(j(l)+j(i(-1))) - y
			*I(p.Add(b, base.MemoryEA(m, v(u(e+4)), 0, 4))) = z
			e = e + -8
			c = c - base.I64_extend_i32_s(z<<(uint(o)%32))
			n = n + -1
			continue
			break
		}
		g = j(v(c) >> 16)
		d = n
		a = a + 1
		continue
		break
	}
	A = 3
	f = l0
	q = k + (d ^ -1) + A
	for {
		if q == 0 {
			break
		}
		C = *J(p.Add(b, base.MemoryEA(m, v(u(f+(d<<(uint(A)%32)+8))), 0, 8)))
		*J(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 8))) = C
		f = f + 8
		q = q + -1
		continue
		break
	}
	return
}
func Fn2569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, L, r, s, t, N, w, x, y, z, O, A, j, P, Q, C i
	var k, R, l, n, D, g, c, E, o, S, q, F, G, T, U, V i
	var H, W, h, d, e, J, X, K, Y i
	_ = Y
	f = Fn2550(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 576, 4)))
	s = f + r<<2
	t = s + 320
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = 3
	if N&w != w {
		goto c
	}
	x = s + 192
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		goto c
	}
	z = 0
	*I(p.Add(a, u(x))) = z
	*I(p.Add(a, u(t))) = z
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+r<<2+256)), 0, 4)))
	C = O
	k = y
f:
	R = Fn9478(m, k)
	a = m.M
	l = l0
	n = l1
	D = R
	g = C
	c = k
g:
	if l < 1 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if E != 0 {
		goto i
	}
	o = 1017876
j:
	S = Fn9478(m, o)
	a = m.M
	q = S + D
	if g <= q {
		goto k
	}
	h = c
	d = g
l:
	e = 0
m:
	if d != e {
		goto n
	}
	K = h + d
o:
	Y = Fn3751(m, K, o, d-e)
	a = m.M
	l = l + -1
	n = n + 4
	D = q
	g = d
	c = h
	goto g
b:
	return
a:
	return
c:
	A = 81
	j = Fn3730(m, A, 524106, 855)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(Q)
	C = A
	k = j
	goto f
d:
	Fn3734(m, c, 524106, H)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	U = Fn2567(m, c, g, 3, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	H = 881
	goto d
k:
	F = q + 20
	G = Fn3733(m, c, F, 524106, 871)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if G != 0 {
		h = G
		d = F
		goto l
	}
	H = 873
	goto d
i:
	o = E
	goto j
e:
	K = J
	goto o
n:
	J = h + e
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if X == 0 {
		goto e
	}
	e = e + 1
	goto m
	goto e
}
func Fn2957(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, f, c, d, g, o, h, e, q, r, s, t, w, x i
	var y, z, A i
	var B, C, D, E, k, F, G j
	l = m.G0
	b = l - 128
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if n == 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = f
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+116)) = f
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 124
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 112312
	d = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 120
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 112143
	g = b + 28
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = o
	h = b + 20
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = B
	C = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = C
	e = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(e))+8)) = b + 116
	*I(p.Add(a, v(u(e))+4)) = 1
	*I(p.Add(a, u(e))) = 365876
	q = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = q
	D = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = D
	E = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = E
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = k
	r = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = r
	F = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = F
	G = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+92)) = G
	s = *I(p.Add(a, v(u(l0))+56))
	t = *I(p.Add(a, v(u(l0))+60))
	w = Fn2997(m, s, t, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = y
	z = *I(p.Add(a, v(u(b))+124))
	*I(p.Add(a, v(u(l0))+76)) = z
	A = *I(p.Add(a, v(u(b))+120))
	*I(p.Add(a, v(u(l0))+80)) = A
a:
	m.G0 = b + 128
	return
b:
	return
}
func Fn3344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, h, j, G, k, H, I, J, l, K, d, L, N, O, P, Q i
	var n, R, T, U, o, V, W, X, q, Y, Z, aa, ab, b, e, c i
	var r, s, ac, t, w, x, y, f, z, A, B, C, ad, D, g, E i
	var ae, af i
	F = Fn9471(m, l1, 367595)
	a = m.M
	if F != 0 {
		goto f
	}
	h = Fn2706(m, l2)
	a = m.M
	if h != 0 {
		d = h
		goto b
	}
	j = Fn4143(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	k = Fn4144(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	Fn2571(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn2573(m, 527170, 388, 203063)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 16, 141, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
f:
	O = Fn9471(m, l1, 499391)
	a = m.M
	if O != 0 {
		goto g
	}
	P = Fn9471(m, l2, 87522)
	a = m.M
	if P != 0 {
		goto h
	}
	n = 0
i:
	R = Fn3332(m, l0, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return R
b:
	L = Fn3331(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return L
	}
a:
	return 0
c:
	return -2
g:
	U = Fn9471(m, l1, 447881)
	a = m.M
	if U != 0 {
		goto j
	}
	o = Fn3098(m, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 527170, 404, 203063)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 16, 151, q, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
h:
	Q = Fn9471(m, l2, 367676)
	a = m.M
	if Q != 0 {
		goto c
	}
	n = 1
	goto i
j:
	ab = Fn9471(m, l1, 428137)
	a = m.M
	if ab != 0 {
		goto c
	}
	b = l2
d:
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = b + 1
	r = e & 255
	if r == 32 {
		b = c
		goto d
	}
	if 4294967290 < u(e+-14) {
		b = c
		goto d
	}
	switch r + -43 {
	case 0:
		s = 1
		goto e
	default:
	case 2:
		goto l
	}
	t = e
	w = b + 0
	x = 1
m:
	y = t + -48
	if 9 < u(y) {
		g = 0
		goto n
	}
	f = w + 1
	z = y
	A = 0
o:
	B = 10
	C = A*B - z
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	D = ad + -48
	if u(D) < u(B) {
		f = f + 1
		z = D
		A = C
		goto o
	}
	g = C
n:
	if x != 0 {
		goto p
	}
	E = g
q:
	ae = Fn3328(m, l0, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
k:
	Z = Fn3330(m, l0, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return Z
e:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	t = ac
	w = c
	x = s
	goto m
l:
	s = 0
	goto e
p:
	E = 0 - g
	goto q
}
func Fn4057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, c, e, ah, aT, aU, ai, aj, f, C, ak, al, aV, am, D, ab i
	var an, E, F, h, aW, ao, w, aX, aY, b, G, j, ap, aq, aZ, ar i
	var H, ac, as, J, K, k, a0, at, x, a1, a2, a3, a4, au, av, a5 i
	var a6, aw, ax, g, L, ay, az, a7, aA, N, ad, aB, O, P, l, a8 i
	var aC, y, Q, n, aD, aE, a9, aF, R, ae, aG, S, T, o, ba, aH i
	var z, U, q, aI, aJ, bb, aK, V, af, aL, W, X, r, bc, aM, A i
	var s, aN, aO, bd, aP, Y, ag, aQ, Z, aa, t, be, aR, B, bf, bg i
	var d i
	aS = m.G0
	c = aS - 96
	m.G0 = c
	if l1 != 29 {
		d = -2
		goto a
	}
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	if l2 != 48 {
		d = e
		goto a
	}
	ah = 48
	aT = Fn4049(m, l0, l3, ah)
	a = m.M
	if aT != 0 {
		goto i
	}
	ai = 0
j:
	if ai < 1 {
		d = e
		goto a
	}
	aj = 48
	base.MemoryFill(m, c+aj, i(54), aj)
	f = 48
	C = c + f
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	al = ak + 384
	*I(p.Add(a, v(u(l0))+16)) = al
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = 0
	*I(p.Add(a, v(u(l0))+20)) = aV + base.B2i32(u(al) < u(ak)) + am
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if D == am {
		F = C
		h = f
		goto k
	}
	ab = l0 + 24
	an = ab + D
	if u(D+f|f) < 64 {
		goto l
	}
	E = 64 - D
	if E == 0 {
		goto m
	}
	base.MemoryCopy(m, an, C, E)
m:
	Fn4050(m, l0, ab, 1)
	a = m.M
	base.MemoryFill(m, ab, i(0), i(68))
	F = C + E
	h = f - E
k:
	if 64 <= u(h) {
		goto n
	}
	ao = F
	w = h
o:
	if w == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+88)) = w
	if w == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+24, ao, w)
c:
	aX = Fn4052(m, c+32, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		d = e
		goto a
	}
	b = l0 + 92
	G = c + 48
	j = 40
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aq = ap + 320
	*I(p.Add(a, v(u(b))+20)) = aq
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ar = 0
	*I(p.Add(a, v(u(b))+24)) = aZ + base.B2i32(u(aq) < u(ap)) + ar
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if H == ar {
		K = G
		k = j
		goto p
	}
	ac = l0 + 120
	as = ac + H
	if u(H+j|j) < 64 {
		goto q
	}
	J = 64 - H
	if J == 0 {
		goto r
	}
	base.MemoryCopy(m, as, G, J)
r:
	Fn4741(m, b, ac, 1)
	a = m.M
	base.MemoryFill(m, ac, i(0), i(68))
	K = G + J
	k = j - J
p:
	if 64 <= u(k) {
		goto s
	}
	at = K
	x = k
t:
	if x == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+92)) = x
	if x == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+120, at, x)
d:
	a1 = Fn4743(m, c, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 == 0 {
		d = e
		goto a
	}
	a3 = Fn4053(m, l0)
	a = m.M
	if a3 != 0 {
		goto u
	}
	au = 0
v:
	if au == 0 {
		d = e
		goto a
	}
	av = 48
	a5 = Fn4049(m, l0, l3, av)
	a = m.M
	if a5 != 0 {
		goto w
	}
	aw = 0
x:
	if aw < 1 {
		d = e
		goto a
	}
	ax = 48
	base.MemoryFill(m, c+ax, i(92), ax)
	g = 48
	L = c + g
	ay = *I(p.Add(a, v(u(l0))+16))
	az = ay + 384
	*I(p.Add(a, v(u(l0))+16)) = az
	a7 = *I(p.Add(a, v(u(l0))+20))
	aA = 0
	*I(p.Add(a, v(u(l0))+20)) = a7 + base.B2i32(u(az) < u(ay)) + aA
	N = *I(p.Add(a, v(u(l0))+88))
	if N == aA {
		P = L
		l = g
		goto y
	}
	ad = l0 + 24
	aB = ad + N
	if u(N+g|g) < 64 {
		goto z
	}
	O = 64 - N
	if O == 0 {
		goto A
	}
	base.MemoryCopy(m, aB, L, O)
A:
	Fn4050(m, l0, ad, 1)
	a = m.M
	base.MemoryFill(m, ad, i(0), i(68))
	P = L + O
	l = g - O
y:
	if 64 <= u(l) {
		goto B
	}
	aC = P
	y = l
C:
	if y == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+88)) = y
	if y == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+24, aC, y)
e:
	Q = c + 32
	n = 16
	aD = *I(p.Add(a, v(u(l0))+16))
	aE = aD + 128
	*I(p.Add(a, v(u(l0))+16)) = aE
	a9 = *I(p.Add(a, v(u(l0))+20))
	aF = 0
	*I(p.Add(a, v(u(l0))+20)) = a9 + base.B2i32(u(aE) < u(aD)) + aF
	R = *I(p.Add(a, v(u(l0))+88))
	if R == aF {
		T = Q
		o = n
		goto D
	}
	ae = l0 + 24
	aG = ae + R
	if u(R+n|n) < 64 {
		goto E
	}
	S = 64 - R
	if S == 0 {
		goto F
	}
	base.MemoryCopy(m, aG, Q, S)
F:
	Fn4050(m, l0, ae, 1)
	a = m.M
	base.MemoryFill(m, ae, i(0), i(68))
	T = Q + S
	o = n - S
D:
	if 64 <= u(o) {
		goto G
	}
	aH = T
	z = o
H:
	if z == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+88)) = z
	if z == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+24, aH, z)
f:
	U = c + 48
	q = 40
	aI = *I(p.Add(a, v(u(b))+20))
	aJ = aI + 320
	*I(p.Add(a, v(u(b))+20)) = aJ
	bb = *I(p.Add(a, v(u(b))+24))
	aK = 0
	*I(p.Add(a, v(u(b))+24)) = bb + base.B2i32(u(aJ) < u(aI)) + aK
	V = *I(p.Add(a, v(u(b))+92))
	if V == aK {
		X = U
		r = q
		goto I
	}
	af = l0 + 120
	aL = af + V
	if u(V+q|q) < 64 {
		goto J
	}
	W = 64 - V
	if W == 0 {
		goto K
	}
	base.MemoryCopy(m, aL, U, W)
K:
	Fn4741(m, b, af, 1)
	a = m.M
	base.MemoryFill(m, af, i(0), i(68))
	X = U + W
	r = q - W
I:
	if 64 <= u(r) {
		goto L
	}
	aM = X
	A = r
M:
	if A == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+92)) = A
	if A == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+120, aM, A)
g:
	s = 20
	aN = *I(p.Add(a, v(u(b))+20))
	aO = aN + 160
	*I(p.Add(a, v(u(b))+20)) = aO
	bd = *I(p.Add(a, v(u(b))+24))
	aP = 0
	*I(p.Add(a, v(u(b))+24)) = bd + base.B2i32(u(aO) < u(aN)) + aP
	Y = *I(p.Add(a, v(u(b))+92))
	if Y == aP {
		aa = c
		t = s
		goto N
	}
	ag = l0 + 120
	aQ = ag + Y
	if u(Y+s|s) < 64 {
		goto O
	}
	Z = 64 - Y
	if Z == 0 {
		goto P
	}
	base.MemoryCopy(m, aQ, c, Z)
P:
	Fn4741(m, b, ag, 1)
	a = m.M
	base.MemoryFill(m, ag, i(0), i(68))
	aa = c + Z
	t = s - Z
N:
	if 64 <= u(t) {
		goto Q
	}
	aR = aa
	B = t
R:
	if B == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+92)) = B
	if B == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+120, aR, B)
h:
	Fn3737(m, c+32, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	Fn3737(m, c, 20)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = c + 96
	return d
i:
	aU = Fn4740(m, l0+92, l3, ah)
	a = m.M
	ai = aU
	goto j
n:
	Fn4050(m, l0, F, i(u(h)>>6))
	a = m.M
	ao = F + h&-64
	w = h & 63
	goto o
l:
	base.MemoryCopy(m, an, C, f)
	aW = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = aW + f
	goto c
b:
	return 0
s:
	Fn4741(m, b, K, i(u(k)>>6))
	a = m.M
	at = K + k&-64
	x = k & 63
	goto t
q:
	base.MemoryCopy(m, as, G, j)
	a0 = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, v(u(b))+92)) = a0 + j
	goto d
u:
	a4 = Fn4744(m, l0+92)
	a = m.M
	au = a4
	goto v
w:
	a6 = Fn4740(m, l0+92, l3, av)
	a = m.M
	aw = a6
	goto x
B:
	Fn4050(m, l0, P, i(u(l)>>6))
	a = m.M
	aC = P + l&-64
	y = l & 63
	goto C
z:
	base.MemoryCopy(m, aB, L, g)
	a8 = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = a8 + g
	goto e
G:
	Fn4050(m, l0, T, i(u(o)>>6))
	a = m.M
	aH = T + o&-64
	z = o & 63
	goto H
E:
	base.MemoryCopy(m, aG, Q, n)
	ba = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = ba + n
	goto f
L:
	Fn4741(m, b, X, i(u(r)>>6))
	a = m.M
	aM = X + r&-64
	A = r & 63
	goto M
J:
	base.MemoryCopy(m, aL, U, q)
	bc = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, v(u(b))+92)) = bc + q
	goto g
Q:
	Fn4741(m, b, aa, i(u(t)>>6))
	a = m.M
	aR = aa + t&-64
	B = t & 63
	goto R
O:
	base.MemoryCopy(m, aQ, c, s)
	be = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, v(u(b))+92)) = be + s
	goto h
}
func Fn4108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, r, c, n, o, q, g, h, e, f, s, t, d, w, x, y i
	var z, A, C, D, k i
	var E, F, G, H j
	l = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l4&7 != 0 {
		k = l
		goto a
	}
	if u(l4+2147483647) < 2147483663 {
		k = l
		goto a
	}
	n = l2 + 8
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, n, l3, l4)
b:
	if l1 != 0 {
		goto c
	}
	o = 9518064
d:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	q = i(u(l4) >> 3)
	g = 0
	h = 1
e:
	if g == 6 {
		goto f
	}
	e = n
	f = 0
g:
	if q == f {
		goto h
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	m.T0[l5].(func(*base.Module, i, i, i))(m, c, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	t = i(*B(p.Add(a, v(u(c))+7)))
	d = h + f
	w = t ^ d
	*B(p.Add(a, v(u(c))+7)) = b(w)
	if u(d) < 256 {
		goto j
	}
	x = i(*B(p.Add(a, v(u(c))+6)))
	y = x ^ i(u(d)>>8)
	*B(p.Add(a, v(u(c))+6)) = b(y)
	z = i(*B(p.Add(a, v(u(c))+5)))
	A = z ^ i(u(d)>>16)
	*B(p.Add(a, v(u(c))+5)) = b(A)
	C = i(*B(p.Add(a, v(u(c))+4)))
	D = C ^ i(u(d)>>24)
	*B(p.Add(a, v(u(c))+4)) = b(D)
j:
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(e))) = G
	e = e + 8
	f = f + 1
	goto g
a:
	m.G0 = c + 16
	return k
c:
	o = l1
	goto d
f:
	H = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = H
	k = l4 + 8
	goto a
h:
	g = g + 1
	h = h + q
	goto e
i:
	return 0
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, q, r, b, s, t, w, x, y, z, c, A, B, f, C, n i
	var d, g, h, D, E, F, e, G, H, J, K, L, N, O, P, Q i
	var R, o, S, T, j i
	_ = T
	l = 0
	q = Fn4114(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		j = l
		goto b
	}
	b = Fn3730(m, 16, 523765, 200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		j = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+4)) = l1 & 32768
	*I(p.Add(a, u(b))) = l1 & -32769
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17638404, 4)))
	x = Fn9564(m, w)
	a = m.M
	if x == t {
		goto e
	}
	Fn3734(m, b, 523765, 210)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	return j
a:
	return 0
e:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17638412, 4)))
	c = Fn3455(m, z, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	B = 0
	f = *I(p.Add(a, k[2]))
	if f == B {
		goto d
	}
	if f != 0 {
		goto g
	}
	n = -1
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n <= d {
		goto d
	}
	g = 0
	h = *I(p.Add(a, k[2]))
	if h == g {
		e = g
		goto c
	}
	if d < 0 {
		e = g
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if D <= d {
		e = 0
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+d<<2)), 0, 4)))
	e = F
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[K].(func(*base.Module, i, i, i))(m, G, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	Fn3734(m, c, 523765, 228)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	o = 1
j:
	S = *I(p.Add(a, k[3]))
	T = Fn9562(m, S)
	a = m.M
	j = o
	goto b
k:
	Fn3734(m, b, 523765, 232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = O
	goto j
f:
	O = 0
	P = *I(p.Add(a, k[4]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 56, 4)))
	if Q != 0 {
		goto k
	}
	goto i
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = C
	goto h
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	var h, j, c, k, l, n, o, q, b, r, s, t, u, v, w, d i
	var x, y, z, A, B, C, D, a, E, F, e, G, f, H, I, g i
	_, _, _ = o, t, A
	if l0 != -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 530009, 27, 37620)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 35, 786690, c, c)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	if a != 0 {
		goto e
	}
	Fn2571(m)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 530009, 48, 37620)
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 35, 524301, e, e)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
c:
	o = Fn2576(m)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	r = Fn3090(m, 1, l0, b, b, b)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	t = Fn2580(m)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	Fn2571(m)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn2573(m, 530009, 37, 37620)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 35, 786690, d, d)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
d:
	l = Fn3117(m, l1, l6, l4, l5, 0, -1, l8)
	n = m.ExcPending
	if n == 0 {
		a = l
		goto b
	}
a:
	return 0
f:
	A = Fn2578(m)
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn3106(m, l0, l6, l4, l5, l8)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	a = C
	goto b
g:
	y = Fn3117(m, l1, l6, l4, l5, 0, l0, l8)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	a = y
	goto b
e:
	f = Fn4251(m, l2, l3, l7, a, l8, l9)
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto h
	}
	Fn1199(m, a)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
h:
	return g
}
func Fn4564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, n, c, e, o, f, q, g, r, h, j, k, s, t, w, x i
	var y, z, A, B, C, D, E, l, F, G, H, J, K, L, N, O i
	var d, P, Q, R i
	_ = x
	b = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	*I(p.Add(a, v(u(c))+8)) = b
	*I(p.Add(a, v(u(c))+4)) = b
	e = Fn4780(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn4780(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = Fn4780(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l0 == 0 {
		d = b
		goto b
	}
	if e == 0 {
		d = b
		goto b
	}
	if f == 0 {
		d = b
		goto b
	}
	if g == 0 {
		d = b
		goto b
	}
	h = c + 8
	j = c + 4
	k = c + 12
	if h == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = s
d:
	if j == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = t
e:
	if k == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = w
f:
	x = Fn4635(m, l0, e, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+8))
	A = Fn3817(m, l1, l2, 298090, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = b
		goto b
	}
	C = *I(p.Add(a, v(u(c))+4))
	D = Fn3817(m, l1, l2, 441262, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = b
		goto b
	}
	if l3 == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(c))+12))
	if l == 0 {
		goto c
	}
	F = Fn3817(m, l1, l2, 497850, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = b
		goto b
	}
	H = Fn3818(m, l1, l2, 14759232, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		d = b
		goto b
	}
	K = Fn3818(m, l1, l2, 14759280, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = b
		goto b
	}
	N = Fn3818(m, l1, l2, 14759328, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = b
		goto b
	}
c:
	d = 1
b:
	Fn4778(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn4778(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn4778(m, g)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, r, e, s, h, j, t, w, d, x, y, z, k, l i
	var A, C, f, D, E, F, n, G, H, J, g, K, L, N, c, O i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 530075, 96, 377299)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 3, 107, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = e
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if O != 32 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
g:
	return c
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h != -1 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 1
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if z&1 != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if k == 0 {
		goto i
	}
	l = 0
	A = Fn1456(m, b, b, b, k, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		c = l
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+28))
	E = Fn1456(m, f, f, f, D, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	c = l
	goto b
a:
	return 0
c:
	c = 1
	goto b
h:
	j = h + 1
	*I(p.Add(a, v(u(l0))+20)) = j
	if j != 32 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	if t == 0 {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if w&2 != 0 {
		goto d
	}
	d = 0
	x = Fn4583(m, l0, d, d, l1, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	c = d
	goto b
i:
	n = 0
	G = *I(p.Add(a, v(u(l0))+12))
	H = Fn1447(m, b, b, b, G, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		c = n
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+12))
	L = Fn1447(m, g, g, g, K, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = n
		goto b
	}
	goto c
	goto c
}
func Fn4697(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, b, q, r, d, s, e, t, j, w, x, y, k, z, A i
	var B, l, C, D, E, F, G, H, n, f, J, K, g, L, N, O i
	var c i
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != 912 {
		c = h
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	s = *I(p.Add(a, v(u(l0))+72))
	e = Fn3127(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if j != 0 {
		goto c
	}
	c = 1
b:
	m.G0 = b + 16
	return c
c:
	w = Fn4520(m, j, b+12, b+8, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = h
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	k = Fn2821(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < k {
		goto d
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 527191, 883, 85538)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 4, 143, l, l)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = 0
		goto b
	}
a:
	return 0
d:
	D = *I(p.Add(a, v(u(e))+20))
	E = Fn1358(m, D)
	a = m.M
	F = base.I32_div_s(E+7, i(8))
	G = *I(p.Add(a, v(u(e))+20))
	H = Fn1358(m, G)
	a = m.M
	n = 1
	f = *I(p.Add(a, v(u(b))+4))
	if f <= F-k-base.B2i32(H&7 == n) {
		goto e
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 527191, 890, 85538)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 4, 150, g, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = g
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = f
	N = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(d))+24)) = N
	*I(p.Add(a, v(u(d))+32)) = f
	O = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(d))+28)) = O
	c = n
	goto b
}
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, r, s, O, P, q, Q, R, S, T, U, t, V, w, c i
	var d, W, x, f, y, z, A, X, Y, g, C, Z, D, aa, j, E i
	var ab, F, ac, l, G, ad, J, ae, n, K, af, L, ag, o i
	_, _, _, _, _ = Y, aa, ac, ae, ag
	N = m.G0
	e = N - 32
	m.G0 = e
	if l0 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if s == 0 {
		goto a
	}
	O = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	o = O
b:
	m.G0 = e + 32
	return o
a:
	q = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 1515076, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 4))) = Q
	R = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(e))+24)) = R
	S = i(*H(p.Add(a, k[6])))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 2))) = h(S)
	T = *I(p.Add(a, k[7]))
	*I(p.Add(a, v(u(e))+16)) = T
	U = 58
	*H(p.Add(a, v(u(e))+14)) = h(U)
	if l1 == q {
		o = q
		goto b
	}
	t = Fn9478(m, l1)
	a = m.M
	if l2 != 0 {
		goto e
	}
	w = t + 6
f:
	c = w + 2
	d = Fn3730(m, c, 531401, 383)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if d == 0 {
		o = q
		goto b
	}
	x = 0
	f = x
g:
	y = e + 24 + f
	z = d + f
	if c-base.B2i32(c != x) == f {
		goto h
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if A != 0 {
		goto i
	}
j:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(X)
k:
	Y = Fn9478(m, y)
	a = m.M
	g = 0
l:
	if c != g {
		goto m
	}
	D = d + c
n:
	aa = Fn3751(m, D, l1, c-g)
	a = m.M
	if l2 == 0 {
		goto o
	}
	j = 0
p:
	if c != j {
		goto q
	}
	F = d + c
r:
	ac = Fn3751(m, F, e+16, c-j)
	a = m.M
	l = 0
s:
	if c != l {
		goto t
	}
	J = d + c
u:
	ae = Fn3751(m, J, l2, c-l)
	a = m.M
o:
	n = 0
v:
	if c != n {
		goto w
	}
	L = d + c
x:
	ag = Fn3751(m, L, e+14, c-n)
	a = m.M
	o = d
	goto b
c:
	return 0
e:
	V = Fn9478(m, l2)
	a = m.M
	w = t + V + 11
	goto f
h:
	if c == 0 {
		goto k
	}
	goto j
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	f = f + 1
	goto g
y:
	D = C
	goto n
m:
	C = d + g
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if Z == 0 {
		goto y
	}
	g = g + 1
	goto l
z:
	F = E
	goto r
q:
	E = d + j
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ab == 0 {
		goto z
	}
	j = j + 1
	goto p
A:
	J = G
	goto u
t:
	G = d + l
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ad == 0 {
		goto A
	}
	l = l + 1
	goto s
d:
	L = K
	goto x
w:
	K = d + n
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if af == 0 {
		goto d
	}
	n = n + 1
	goto v
	goto d
}
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, n, h, o, q, r, s, d, t, w, j, b, x, y, z i
	var A, B, e, C, D, E, F, G, H, J, K, k, l, L, N, O i
	var P, Q, f i
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		c = l0
		goto c
	case 1:
		goto g
	default:
		f = 0
	}
d:
	return f
b:
	f = 0
	goto d
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if n == 1 {
		goto e
	}
	goto b
g:
	c = l0 + 4
	goto c
e:
	b = Fn5078(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = Fn4784(m, z, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	if l3 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	k = l2
	l = b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = k
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	O = Fn4792(m, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = 1
		goto d
	}
f:
	Fn5079(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	h = Fn5080(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = h
	if h == 0 {
		goto b
	}
	q = Fn4783(m, 1492)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = q
	d = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t != 0 {
		goto k
	}
	Fn5081(m, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		*I(p.Add(a, u(c))) = j
		return j
	}
a:
	return 0
k:
	*I(p.Add(a, u(d))) = 1
	goto e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 1
	e = Fn5077(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn1151(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = l2
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Fn1151(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+4))
	k = l3
	l = K
	goto j
}
func Fn7034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, c, r, s, t, w, x, y, j, z, A, B, d, C, k i
	var l, D, e, E, F, G, J, K, n, L, N, f, g, O, P, o i
	q = m.G0
	b = q - 80
	m.G0 = b
	c = Fn7035(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(s) <= u(l3) {
		goto c
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 525616, 350, 374242)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = x
	*I(p.Add(a, u(b))) = l3
	Fn2574(m, 57, 230, 44837, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	f = j
	g = j
b:
	Fn3737(m, b+16, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2927(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = g
d:
	m.G0 = b + 80
	return o
c:
	z = *I(p.Add(a, v(u(c))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn7014(m, 905907, z, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	o = 0
	goto d
a:
	return 0
e:
	k = i(*H(p.Add(a, u(c))))
	l = 8
	D = k<<(uint(l)%32) | i(u(k)>>(uint(l)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(D)
	e = 0
	E = *I(p.Add(a, v(u(c))+16))
	F = Fn7012(m, d, b+16, E, e, e, 9658428, b+14, 2, 315455, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		f = d
		g = e
		goto b
	}
	J = *I(p.Add(a, v(u(c))+28))
	K = *I(p.Add(a, v(u(c))+16))
	n = 0
	L = Fn7013(m, d, l1, J, b+16, K, 9658428, b+14, 2, 315452, n, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = d
	g = base.B2i32(L != 0)
	goto b
}
func Fn8169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, r, c, s, t, w, x, d, y, f, g, z, A, C i
	var D, h, E, k, F, G, H, l, K, L, N i
	var e j
	_ = q
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn8427(m, l1, 17640424)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	d = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+98)) = b(d)
	if t == d {
		goto b
	}
	e = 0
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = e
	f = i(*B(p.Add(a, v(u(l0))+96)))
	if d == 0 {
		goto d
	}
	if f&1 == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+32))
	if g != 0 {
		Fn9016(m, g)
		a = m.M
	}
e:
	z = i(*B(p.Add(a, v(u(l0))+97)))
	*B(p.Add(a, v(u(l0))+96)) = b(z)
	A = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+52)) = A
	C = *I(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(l0))+56)) = 0
	*I(p.Add(a, v(u(l0))+32)) = C
	D = 0
	*B(p.Add(a, v(u(l0))+97)) = b(D)
	return
a:
	return
b:
	return
d:
	if f&1 != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+32))
	if h == l0+44 {
		goto c
	}
	E = 0
	*B(p.Add(a, v(u(l0))+97)) = b(E)
	*I(p.Add(a, v(u(l0))+56)) = h
	k = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+60)) = k
	F = Fn9014(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 1
	*B(p.Add(a, v(u(l0))+96)) = b(H)
	*I(p.Add(a, v(u(l0))+32)) = F
	return
c:
	l = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+60)) = l
	K = Fn9014(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 1
	*B(p.Add(a, v(u(l0))+97)) = b(N)
	*I(p.Add(a, v(u(l0))+56)) = K
	goto b
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, b, l, d, n, o, q, e, r, f, g, s, t, w, x, y i
	var z, A, B, c, C, D, E, h, F, G, H i
	var J j
	_, _, _ = l, w, y
	k = m.G0
	b = k - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	l = Fn8422(m, b+12, l3+28)
	a = m.M
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 17640416
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if n == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 20
	*I(p.Add(a, v(u(b))+24)) = b + 28
	Fn7918(m, 17640416, b+24, 3642)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	e = q + -1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((r-f)>>2) <= u(e) {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if g != 0 {
		goto e
	}
d:
	Fn8163(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = Fn8423(m, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c = m.T0[B].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8198(m, b+16, l2, c, c+168, g, l4, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = D - c
	if 167 < h {
		goto f
	}
	F = base.I32_div_s(h, i(12))
	G = base.I32_rem_s(F, i(7))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = G
f:
	H = *I(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	return H
b:
	t = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn8423(m, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, n, d, o, q, r, e, s, f, g, t, w, x, y, z i
	var A, B, C, c, D, E, F, h, k, G, H, J i
	var K j
	_, _, _ = n, x, z
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	n = Fn8422(m, b+12, l3+28)
	a = m.M
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 17640416
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if o == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 20
	*I(p.Add(a, v(u(b))+24)) = b + 28
	Fn7918(m, 17640416, b+24, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	e = r + -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((s-f)>>2) <= u(e) {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if g != 0 {
		goto e
	}
d:
	Fn8163(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = Fn8423(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	c = m.T0[C].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8198(m, b+16, l2, c, c+288, g, l4, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E - c
	if 287 < h {
		goto f
	}
	k = 12
	G = base.I32_div_s(h, k)
	H = base.I32_rem_s(G, k)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = H
f:
	J = *I(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	return J
b:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn8423(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn8308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, b, l, d, n, o, q, e, r, f, g, s, t, w, x, y i
	var z, A, B, c, C, D, E, h, F, G, H i
	var J j
	_, _, _ = l, w, y
	k = m.G0
	b = k - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	l = Fn8422(m, b+12, l3+28)
	a = m.M
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 17640408
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if n == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 20
	*I(p.Add(a, v(u(b))+24)) = b + 28
	Fn7918(m, 17640408, b+24, 3642)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	e = q + -1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((r-f)>>2) <= u(e) {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if g != 0 {
		goto e
	}
d:
	Fn8163(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = Fn8423(m, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c = m.T0[B].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8233(m, b+16, l2, c, c+168, g, l4, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = D - c
	if 167 < h {
		goto f
	}
	F = base.I32_div_s(h, i(12))
	G = base.I32_rem_s(F, i(7))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = G
f:
	H = *I(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	return H
b:
	t = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn8423(m, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, n, d, o, q, r, e, s, f, g, t, w, x, y, z i
	var A, B, C, c, D, E, F, h, k, G, H, J i
	var K j
	_, _, _ = n, x, z
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	n = Fn8422(m, b+12, l3+28)
	a = m.M
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 17640408
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if o == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 20
	*I(p.Add(a, v(u(b))+24)) = b + 28
	Fn7918(m, 17640408, b+24, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	e = r + -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((s-f)>>2) <= u(e) {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if g != 0 {
		goto e
	}
d:
	Fn8163(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = Fn8423(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	c = m.T0[C].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8233(m, b+16, l2, c, c+288, g, l4, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E - c
	if 287 < h {
		goto f
	}
	k = 12
	G = base.I32_div_s(h, k)
	H = base.I32_rem_s(G, k)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = H
f:
	J = *I(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	return J
b:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn8423(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, q, r, h, e, s, k, l, f, t, w, x, n, y, g i
	var z i
	var d j
	o = m.G0
	c = o - 80
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != r {
		goto c
	}
	g = 1
b:
	m.G0 = c + 80
	return g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 1015647
	*I(p.Add(a, v(u(c))+4)) = 487
	*I(p.Add(a, u(c))) = 248221
	Fn8984(m, 196563, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 0
	e = Fn8999(m, l1, 9707264, 9707312, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if k == 0 {
		goto d
	}
	l = c + 32
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*I(p.Add(a, u(l))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = d
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))) = b(f)
	*I(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, v(u(c))+28)) = l0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	m.T0[w].(func(*base.Module, i, i, i, i))(m, e, c+20, k, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+44))
	if n != 1 {
		goto e
	}
	y = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, u(l2))) = y
e:
	g = base.B2i32(n == 1)
	goto b
a:
	return 0
}
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, j, k, l, n, f, g, o, q, r, d, e, s, t, w, x i
	var y, h i
	a = l1
	if l0 == 0 {
		h = 1
		goto a
	}
	if 127 < u(a) {
		goto b
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	return 1
a:
	return h
b:
	j = *I(p.Add(c, base.MemoryEA(m, 0, 17643464, 4)))
	if j != 0 {
		goto c
	}
	if a&-128 == 57216 {
		goto d
	}
	k = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(k+28)), 0, 4))) = 25
e:
	h = -1
	goto a
c:
	if 2047 < u(a) {
		goto f
	}
	l = a&63 | 128
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(l)
	n = i(u(a)>>6) | 192
	*B(p.Add(c, u(l0))) = b(n)
	return 2
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	return 1
f:
	if u(a) < 55296 {
		goto g
	}
	if a&-8192 != 57344 {
		goto h
	}
g:
	f = 63
	g = 128
	o = a&f | g
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(o)
	q = i(u(a)>>12) | 224
	*B(p.Add(c, u(l0))) = b(q)
	r = i(u(a)>>6)&f | g
	*B(p.Add(c, v(u(l0))+1)) = b(r)
	return 3
h:
	if !(1048575 < u(a+-65536)) {
		d = 63
		e = 128
		s = a&d | e
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(s)
		t = i(u(a)>>18) | 240
		*B(p.Add(c, u(l0))) = b(t)
		w = i(u(a)>>6)&d | e
		*B(p.Add(c, v(u(l0))+2)) = b(w)
		x = i(u(a)>>12)&d | e
		*B(p.Add(c, v(u(l0))+1)) = b(x)
		return 4
	}
	y = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(y+28)), 0, 4))) = 25
	goto e
}
func Fn9400(m *base.Module, l0 int32) int64 {
	var J u
	a := m.M
	var l, K, L, N, O, e, n, c, o, P, q, r, s, b, t, Q i
	var w, R, x, f, y, z, S, T, V, W, A, C, D, E, F, G i
	var X, g, h, Y, Z, aa i
	var H, d, k j
	_ = aa
	l = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if K < 0 {
		z = l
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+72))
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+376)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if L&-1073741825 != e {
		goto e
	}
	y = 0
f:
	z = base.B2i32(y == 0)
d:
	S = *I(p.Add(a, v(u(l0))+36))
	T = i(*B(p.Add(a, u(l0))))
	if T&128 == 0 {
		C = l
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+20))
	W = *I(p.Add(a, v(u(l0))+24))
	if V == W {
		goto h
	}
	A = 2
i:
	C = A
g:
	H = 0
	d = m.T0[S].(func(*base.Module, i, j, i) j)(m, l0, H, C)
	a = m.M
	if d < H {
		k = d
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	if D == 0 {
		goto j
	}
	F = D
	G = 4
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4)))
	k = d + base.I64_extend_i32_s(X-F)
a:
	if z != 0 {
		goto b
	}
	g = l0 + 72
l:
	J++
	if J&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(Y)))
	if h != Z {
		goto l
	}
	if h&1073741824 == 0 {
		goto b
	}
	aa = Fn9368(m, g, 1)
	a = m.M
b:
	return k
e:
	n = 1
	c = l0 + 72
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(o), base.Ui32(e)))
	if P == o {
		f = n
		goto c
	}
	q = 0
	r = e | 1073741824
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(q), base.Ui32(r)))
	if s == q {
		f = n
		goto c
	}
	b = s
m:
	if b&1073741824 == 0 {
		goto n
	}
	w = b
o:
	Fn9503(m, c, 0, w, 1)
	a = m.M
p:
	R = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(R), base.Ui32(r)))
	if x != 0 {
		b = x
		goto m
	}
	f = 1
c:
	y = f
	goto f
n:
	t = b | 1073741824
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(t)))
	if Q != b {
		goto p
	}
	w = t
	goto o
h:
	A = 1
	goto i
j:
	E = *I(p.Add(a, v(u(l0))+24))
	if E == 0 {
		k = d
		goto a
	}
	F = E
	G = 20
	goto k
}
func Fn10013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bd, c, be, K, bf, bg, d, bh, bi, ad, ae, af, ag, ah, j, aB i
	var aC, bj, L, N, bk, bl, bm, aD, aE, aF, x, y, aG, aH, ai, bn i
	var k, bo, O, e, aj, ak, bp, l, bq, P, al, f, am, n, aI, br i
	var an, o, aJ, bs, Q, ao, bt, aK, aL, z, aM, A, aN, R, S, T i
	var C, bu, aO, aP, bv, ap, aQ, bw, aR, aS, aq, ar, as, q, aT, aU i
	var bx, U, V, by, bz, bA, aV, aW, aX, D, E, aY, aZ, at, bB, r i
	var bC, W, g, au, av, bD, s, bE, X, aw, h, ax, t, a0, bF, ay i
	var w, a1, bG, Y, az, bH, a2, a3, F, a4, G, a5, Z, aa, ab, H i
	var bI, a6, a7, bJ, aA, a8, bK, a9, ba, bb, bc, ac i
	bd = m.G0
	c = bd - 64
	m.G0 = c
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if be != 0 {
		goto l
	}
	ac = 0
a:
	m.G0 = c + 64
	return ac
l:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = K
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(K)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 152, 4)))
	d = m.T0[bg].(func(*base.Module, i, i) i)(m, l1, c+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto m
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if bi != 0 {
		ac = K
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ae = *I(p.Add(a, v(u(l0))+8))
	if ae == 0 {
		q = ad
		goto n
	}
	af = ae
	ag = ad
o:
	ah = i(u(af) >> 1)
	j = ag + ah*56
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aB != aC {
		goto p
	}
	bj = *I(p.Add(a, v(u(d))+4))
	L = 8
	N = 9
	bk = base.I32_div_s(bj+L, N)
	bl = *I(p.Add(a, v(u(j))+4))
	bm = base.I32_div_s(bl+L, N)
	aD = *I(p.Add(a, u(d)))
	aE = base.I32_div_s(aD+L, N)
	aF = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	aG = *I(p.Add(a, u(j)))
	aH = base.I32_div_s(aG+L, N)
	ai = y + aH<<(uint(aF)%32)
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if bn != 0 {
		e = y
		aj = aH
		goto q
	}
	if aG < 1 {
		O = y
		goto d
	}
	k = y + 4
r:
	if u(ai) <= u(k) {
		O = k
		goto d
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bo == 0 {
		k = k + 4
		goto r
	}
	O = k
d:
	e = O
	aj = (ai - O) >> 2
q:
	ak = x + aE<<(uint(aF)%32)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bp != 0 {
		al = aE
		f = x
		goto s
	}
	if aD < 1 {
		P = x
		goto e
	}
	l = x + 4
t:
	if u(ak) <= u(l) {
		P = l
		goto e
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bq == 0 {
		l = l + 4
		goto t
	}
	P = l
e:
	al = (ak - P) >> 2
	f = P
s:
	if al <= aj {
		goto u
	}
	ap = 1
f:
	aQ = ap
v:
	bw = i(*B(p.Add(a, v(u(j))+12)))
	if bw == aQ {
		goto w
	}
	aR = -1
x:
	aS = aR
y:
	aq = i(u(aS) >> 31)
z:
	if aq != 0 {
		goto A
	}
	ar = ag
B:
	if aq != 0 {
		goto C
	}
	as = ah
D:
	if as != 0 {
		af = as
		ag = ar
		goto o
	}
	q = ar
n:
	if q == ad+ae*56 {
		ac = K
		goto a
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if aT != aU {
		goto E
	}
	bx = *I(p.Add(a, v(u(q))+4))
	U = 8
	V = 9
	by = base.I32_div_s(bx+U, V)
	bz = *I(p.Add(a, v(u(d))+4))
	bA = base.I32_div_s(bz+U, V)
	aV = *I(p.Add(a, u(q)))
	aW = base.I32_div_s(aV+U, V)
	aX = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aY = *I(p.Add(a, u(d)))
	aZ = base.I32_div_s(aY+U, V)
	at = E + aZ<<(uint(aX)%32)
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bB != 0 {
		g = E
		au = aZ
		goto F
	}
	if aY < 1 {
		W = E
		goto g
	}
	r = E + 4
G:
	if u(at) <= u(r) {
		W = r
		goto g
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bC == 0 {
		r = r + 4
		goto G
	}
	W = r
g:
	g = W
	au = (at - W) >> 2
F:
	av = D + aW<<(uint(aX)%32)
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if bD != 0 {
		aw = aW
		h = D
		goto H
	}
	if aV < 1 {
		X = D
		goto h
	}
	s = D + 4
I:
	if u(av) <= u(s) {
		X = s
		goto h
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bE == 0 {
		s = s + 4
		goto I
	}
	X = s
h:
	aw = (av - X) >> 2
	h = X
H:
	if aw <= au {
		goto J
	}
	aA = 1
i:
	a8 = aA
K:
	bK = i(*B(p.Add(a, v(u(d))+12)))
	if bK == a8 {
		goto L
	}
	a9 = -1
M:
	ba = a9
N:
	bc = ba
O:
	ac = base.B2i32(-1 < bc)
	goto a
m:
	return 0
p:
	aq = base.B2i32(u(aC) < u(aB))
	goto z
u:
	if al != aj {
		goto j
	}
	am = bm<<2 + -4
P:
	n = ai + am
	aI = base.B2i32(u(n) < u(e))
	if u(n) < u(e) {
		goto Q
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if br == 0 {
		am = am + -4
		goto P
	}
Q:
	an = bk<<2 + -4
R:
	o = ak + an
	aJ = base.B2i32(u(o) < u(f))
	if u(o) < u(f) {
		goto S
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bs == 0 {
		an = an + -4
		goto R
	}
S:
	if u(e) <= u(n) {
		goto T
	}
	R = e
	S = f
	T = aI
	C = aJ
b:
	if T != 0 {
		goto U
	}
	if C != 0 {
		goto j
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aO = R
	aP = bu
V:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ap = base.B2i32(bv < aP)
	goto f
j:
	aQ = 0
	goto v
U:
	if C != 0 {
		goto W
	}
	ap = 1
	goto f
T:
	if u(o) < u(f) {
		R = e
		S = f
		T = aI
		C = aJ
		goto b
	}
	Q = e
	ao = f
X:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if bt != aK {
		aO = Q
		aP = aK
		goto V
	}
	aL = 4
	z = ao + aL
	aM = base.B2i32(u(o) < u(z))
	A = Q + aL
	aN = base.B2i32(u(n) < u(A))
	if u(n) < u(A) {
		R = A
		S = z
		T = aN
		C = aM
		goto b
	}
	if u(z) <= u(o) {
		Q = A
		ao = z
		goto X
	}
	R = A
	S = z
	T = aN
	C = aM
	goto b
W:
	aS = 0
	goto y
w:
	aR = 1
	goto x
A:
	ar = j + 56
	goto B
C:
	as = af + (ah ^ -1)
	goto D
E:
	if u(aU) < u(aT) {
		goto Y
	}
	bb = 1
Z:
	bc = bb
	goto O
J:
	if aw != au {
		goto k
	}
	ax = bA<<2 + -4
aa:
	t = at + ax
	a0 = base.B2i32(u(t) < u(g))
	if u(t) < u(g) {
		goto ab
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bF == 0 {
		ax = ax + -4
		goto aa
	}
ab:
	ay = by<<2 + -4
ac:
	w = av + ay
	a1 = base.B2i32(u(w) < u(h))
	if u(w) < u(h) {
		goto ad
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bG == 0 {
		ay = ay + -4
		goto ac
	}
ad:
	if u(g) <= u(t) {
		goto ae
	}
	Z = g
	aa = h
	ab = a0
	H = a1
c:
	if ab != 0 {
		goto af
	}
	if H != 0 {
		goto k
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a6 = Z
	a7 = bI
ag:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	aA = base.B2i32(bJ < a7)
	goto i
k:
	a8 = 0
	goto K
af:
	if H != 0 {
		goto ah
	}
	aA = 1
	goto i
ae:
	if u(w) < u(h) {
		Z = g
		aa = h
		ab = a0
		H = a1
		goto c
	}
	Y = g
	az = h
ai:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if bH != a2 {
		a6 = Y
		a7 = a2
		goto ag
	}
	a3 = 4
	F = az + a3
	a4 = base.B2i32(u(w) < u(F))
	G = Y + a3
	a5 = base.B2i32(u(t) < u(G))
	if u(t) < u(G) {
		Z = G
		aa = F
		ab = a5
		H = a4
		goto c
	}
	if u(F) <= u(w) {
		Y = G
		az = F
		goto ai
	}
	Z = G
	aa = F
	ab = a5
	H = a4
	goto c
ah:
	ba = 0
	goto N
L:
	a9 = 1
	goto M
Y:
	bb = -1
	goto Z
}
func Fn10057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, h, y, z, k, e, l, A, n, o, q, C, D, E, g i
	var F, d, r, G, s, f, H, t, w i
	var K, L j
	x = m.G0
	c = x - 64
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == h {
		goto a
	}
	if u(l1) <= u(h) {
		goto c
	}
	y = Fn10593(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 == k {
		goto a
	}
	e = k
d:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(l)
	*J(p.Add(a, v(u(c))+8)) = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != A {
		g = e
		goto e
	}
	n = e << 1
	o = 20
	if u(o) < u(n) {
		goto f
	}
	q = o
g:
	C = Fn10593(m, l0, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(l0))+8))
	g = E
e:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	F = *I(p.Add(a, v(u(l0))+4))
	d = F + g*56
	K = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = K
	r = 16
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 4))) = G
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = L
	s = 20
	f = s
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+8+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4))) = H
	t = f + 4
	if t != 56 {
		f = t
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = d + s
h:
	w = *I(p.Add(a, v(u(l0))+8))
	if l1 != w {
		e = w
		goto d
	}
a:
	m.G0 = c + 64
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
f:
	q = n
	goto g
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, d, e, r, s, t, w, x, y, z, A, C, D, E, F i
	var G, H, J, K, L, N, O, P, Q, R, S, T, j, U, k, V i
	var f, g, W, X, l, Y, Z, aa, ab, ac, h, ad, ae, n, c i
	o = l2
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == l1 {
		goto c
	}
	e = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 12 {
		c = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 672, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 672, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if z != E {
		c = e
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if G != H {
		c = e
		goto b
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 664, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 664, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9471(m, L, Q)
	a = m.M
	if S != 0 {
		c = e
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+164))
	j = *I(p.Add(a, v(u(l0))+164))
	U = *I(p.Add(a, v(u(l0))+168))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(o)
	if j == k {
		goto c
	}
	V = i(*B(p.Add(a, v(u(d))+15)))
	f = j
	g = T
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = Fn13483(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn13483(m, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 4)))
	h = m.T0[ac].(func(*base.Module, i, i, i) i)(m, l, Z, V&1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h == 0 {
		c = h
		goto b
	}
	ae = *I(p.Add(a, u(g)))
	n = *I(p.Add(a, u(f)))
	if n != k {
		f = n
		g = ae
		goto d
	}
	c = h
b:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto b
a:
	return 0
}
func Fn11023(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var l, w, x, y, z, A, C, n, g, D, e, E, F, G, J, K i
	var L, o, b, N, j, O, k, P, Q, h, R, S, T, q, f, U i
	var V, W, r, X, s, t, c, d i
	_ = X
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto g
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if w&x != 0 {
		goto b
	}
d:
	g = 0
	D = *I(p.Add(a, v(u(l0))+4))
	e = D + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch E + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		o = g
	}
l:
	b = o
c:
	if l1&1 == 0 {
		c = b
		d = g
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+24))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1828, 4)))
	if j == 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	k = i(*H(p.Add(a, v(u(l0))+104)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(u(k)>>3))), 0, 1))))
	if i(u(P)>>(uint(k&7)%32))&1 == 0 {
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q+k<<2)), 0, 4)))
	if h != 0 {
		goto m
	}
e:
	R = Fn11024(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	if R == 0 {
		c = b
		d = g
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18366896, 4)))
	c = T + 4
	d = 18366880
a:
	if l2 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
n:
	return base.I64_extend_i32_u(c)
b:
	n = 0
	c = n
	d = n
	goto a
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if y != 1 {
		goto o
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if z == 0 {
		goto d
	}
	goto b
o:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1690, 1))))
	if C != 1 {
		goto d
	}
	goto b
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = L
	goto l
j:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	b = J | K<<16
	goto c
i:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	b = G
	goto c
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	b = F
	goto c
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	f = q + 4
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18366896, 4)))
	if q != U {
		goto p
	}
	r = h
q:
	c = f
	d = r
	goto a
f:
	return 0
r:
	X = base.B2i32(u(f) < u(b))
	if u(f) < u(b) {
		goto s
	}
	s = b
t:
	if u(f) < u(b) {
		goto u
	}
	t = 0
v:
	c = s
	d = t
	goto a
p:
	V = Fn11024(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	if V == 0 {
		goto r
	}
	r = 18366880
	goto q
s:
	s = f
	goto t
u:
	t = h
	goto v
}
func Fn11052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, c, g, t, w, x, h, y, z, k, f, d, l, n, A i
	var C, D, E, F, G, o, H, J, K, L, N, q, O, P, r, Q i
	var R, S i
	var T j
	_, _, _, _ = w, A, E, L
	e = 0
	s = m.G0
	c = s - 288
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	g = 255
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+16)) = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+12)) = c + 32
	w = Fn28764(m, l1, 1475780, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = e
	f = z
	d = y
	l = c + 32
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != 0 {
		goto c
	}
	A = Fn9813(m, l1, 41)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(c))+28)))
	if D != 1 {
		goto d
	}
	Fn9058(m, l)
	a = m.M
d:
	m.G0 = c + 288
	return
a:
	Q = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, S)
	a = m.M
e:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return
c:
	if k&1 == 0 {
		o = n
		goto f
	}
	E = Fn9813(m, l1, 44)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(d)))
	o = G
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = *I(p.Add(a, v(u(l0))+144))
	K = *I(p.Add(a, v(u(l1))+8))
	L = Fn28755(m, c+12, o, H, J, K, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+12))
	O = *I(p.Add(a, v(u(c))+16))
	Fn28103(m, l1, q, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 4
	k = 1
	f = f + r
	d = d + r
	l = q
	goto b
}
func Fn11535(m *base.Module, l0 int32) int64 {
	a := m.M
	var C, f, D, k, E, F, G, l, H, n, o, J, K, L, N, O i
	var q, P, Q i
	var c, g, R, r, h, s, t, w, d, x, y, z, A, e j
	C = m.G0
	f = C - 16
	m.G0 = f
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4)))
	c = m.T0[F].(func(*base.Module, i) j)(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	g = 0
	if n != 0 {
		e = g
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 132, 4)))
	R = m.T0[K].(func(*base.Module, i) j)(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		e = g
		goto a
	}
	if c < 1 {
		goto c
	}
	r = 100
	h = base.I64_div_u_s(c, r)
	s = h*r ^ -1 + c
	if v(s) < 12 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 487660
	Fn52178(m, 1210, 0, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	e = g
a:
	m.G0 = f + 16
	return e
b:
	return 0
d:
	if v(c) < 10000 {
		goto e
	}
	t = h
f:
	if v(c) < 7000 {
		goto g
	}
	w = t
h:
	d = s + w*12 + R
	if d == 0 {
		e = g
		goto a
	}
	x = 12
	y = base.I64_div_u_s(d, x)
	if v(d) < 840 {
		goto i
	}
	z = 1900
j:
	if v(d) < 1200 {
		goto k
	}
	A = 0
l:
	e = d - y*x + (A+y)*100 + 1
	goto a
e:
	t = h + 1900
	goto f
g:
	w = h + 2000
	goto h
i:
	z = 2000
	goto j
k:
	A = z
	goto l
}
func Fn11997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, l, y, z, A, e, C, f, n, o, D, E, d, g i
	var F, G, q, H, h, r, s, J, K, t, w, L, x i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	c = j - k
	if 2 < u(c) {
		goto b
	}
	l = l0 + 120
	*I(p.Add(a, v(u(l0))+116)) = l
	f = l
c:
	*I(p.Add(a, v(u(l0))+128)) = c
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, v(u(l1))+8))
	if n == o {
		goto d
	}
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = n
	g = f
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<2+i(u(d)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+d&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = G
	q = d + 1
	if o != q {
		d = q
		g = g + 4
		goto e
	}
d:
	if l2 != 0 {
		goto a
	}
	if j == k {
		goto a
	}
	H = i(*B(p.Add(a, v(u(l0))+111)))
	h = f
	r = c << 2
	s = H
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 111, 1))))
	t = K | s
	*B(p.Add(a, v(u(l0))+111)) = b(t)
	w = r + -4
	if w != 0 {
		h = h + 4
		r = w
		s = t
		goto f
	}
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = i(u(L) >> 1)
	*I(p.Add(a, v(u(l1))+8)) = x
	*I(p.Add(a, v(u(l1))+4)) = x
	return 0
b:
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+380)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	e = Fn11998(m, A, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+116)) = e
	if e != 0 {
		f = e
		goto c
	}
	*I(p.Add(a, v(u(l0))+128)) = 0
	return 1
g:
	return 0
}
func Fn12102(m *base.Module, l0 int32) float64 {
	a := m.M
	var an, G, ao, ap, aq, ar, H, as, at, au, av, aw, J, ax, ay, az i
	var aA, aB, aC, aD, K, aE, aF, aG, L, aH, N, q, O, P, Q, R i
	var r, k, S, T, U, s, l, V, W, t, X, Y, n, aI i
	var c, f, Z, aa, g, ab d
	var h, w, e, ac, ad, ae, af, x, ag, ah, ai, y, z, A, aj, ak j
	var C, D, o, E, al, F, am j
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 128, 4)))
	c = m.T0[ap].(func(*base.Module, i) d)(m, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = m.G1
	H = ar + 384
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8964, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 72, 4)))
	if au != 3 {
		goto h
	}
	av = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(av)
	return d(0)
b:
	return d(0)
h:
	aw = *I(p.Add(a, v(u(l0))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 128, 4)))
	f = m.T0[ay].(func(*base.Module, i) d)(m, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, u(H)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8964, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 72, 4)))
	if aC == 3 {
		aD = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(aD)
		return d(0)
	}
	K = *I(p.Add(a, v(u(l0))+116))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 106, 1))))
	if aF != 0 {
		goto i
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		ab = d(0)
		goto c
	}
	if base.F64_ne(f, d(0)) != 0 {
		goto j
	}
	Fn12026(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	return d(0)
i:
	aI = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aI)
	return d(0)
c:
	return ab
j:
	h = base.I64_reinterpret_f64(f)
	w = h << 1
	if w == 0 {
		goto d
	}
	if base.F64_ne(f, f) != 0 {
		goto d
	}
	e = base.I64_reinterpret_f64(c)
	N = 2047
	q = base.I32_wrap_i64(j(v(e)>>52)) & N
	if q != N {
		goto k
	}
d:
	Z = base.F64_mul(c, f)
	g = base.F64_div(Z, Z)
a:
	ab = g
	goto c
k:
	ac = e << 1
	if v(w) < v(ac) {
		goto l
	}
	if ac == w {
		goto m
	}
	aa = c
n:
	g = aa
	goto a
l:
	O = base.I32_wrap_i64(j(v(h)>>52)) & 2047
	if q != 0 {
		goto o
	}
	P = 0
	ad = e << 12
	if ad < 0 {
		r = P
		goto p
	}
	ae = ad
	Q = P
q:
	R = Q + -1
	af = ae << 1
	if -1 < af {
		ae = af
		Q = R
		goto q
	}
	r = R
p:
	x = e << (uint(base.I64_extend_i32_u(1-r)) % 64)
	k = r
r:
	if O != 0 {
		goto s
	}
	S = 0
	ag = h << 12
	if ag < 0 {
		s = S
		goto t
	}
	ah = ag
	T = S
u:
	U = T + -1
	ai = ah << 1
	if -1 < ai {
		ah = ai
		T = U
		goto u
	}
	s = U
t:
	y = h << (uint(base.I64_extend_i32_u(1-s)) % 64)
	l = s
v:
	if k <= l {
		C = x
		t = k
		goto e
	}
	z = x
	V = k
w:
	A = z - y
	if A < 0 {
		aj = z
		goto f
	}
	if A != 0 {
		aj = A
		goto f
	}
	g = base.F64_mul(c, d(0))
	goto a
m:
	aa = base.F64_mul(c, d(0))
	goto n
o:
	x = e&4503599627370495 | 4503599627370496
	k = q
	goto r
s:
	y = h&4503599627370495 | 4503599627370496
	l = O
	goto v
e:
	D = C - y
	if D < 0 {
		o = C
		goto g
	}
	if D != 0 {
		o = D
		goto g
	}
	g = base.F64_mul(c, d(0))
	goto a
x:
	C = ak
	t = l
	goto e
f:
	ak = aj << 1
	W = V + -1
	if l < W {
		z = ak
		V = W
		goto w
	}
	goto x
g:
	if v(o) <= 4503599627370495 {
		goto y
	}
	n = t
	F = o
z:
	if n < 1 {
		goto A
	}
	am = F + -4503599627370496 | base.I64_extend_i32_u(n)<<52
B:
	g = base.F64_reinterpret_i64(am | e&j(-9223372036854775807-1))
	goto a
y:
	E = o
	X = t
C:
	Y = X + -1
	al = E << 1
	if v(E) < 2251799813685248 {
		E = al
		X = Y
		goto C
	}
	n = Y
	F = al
	goto z
A:
	am = j(v(F) >> (uint(base.I64_extend_i32_u(1-n)) % 64))
	goto B
}
func Fn14657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, e, s, t, w, x, y, z, f, A, C, g, D, E, h, F i
	var b, G, j, H, J, K, L, N, O, P, Q, l, n, o, R, d i
	var q, S, T, c i
	if l0 == 0 {
		goto d
	}
	r = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, e, s, t, 780750, 7, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	if l2 == 0 {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if f != 0 {
		c = f
		goto b
	}
	A = Fn26320(m, l0, 17710116)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return A
b:
	return c
d:
	h = Fn26321(m, l0, l1, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto e
	}
	b = 0
h:
	G = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[8]))), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[9]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i, i, i) i)(m, j, H, J, K, L, G)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	l = b + 16
	if l == 64 {
		goto c
	}
	b = l
	goto h
a:
	return 0
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1728, 4)))
	if g != 0 {
		c = g
		goto b
	}
	D = Fn26320(m, l0, 17710120)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
c:
	c = 0
	goto b
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if q == 0 {
		goto f
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 1))))
	if S&32 != 0 {
		goto f
	}
	return d
i:
	n = 0
	if b == 64 {
		c = n
		goto b
	}
	o = Fn26321(m, l0, b+9958064, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o == 0 {
		c = n
		goto b
	}
	d = o
	goto e
f:
	Fn26325(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14742(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, d, t, w, k, x, y, z, A, l, B, C, D, E i
	var F, e, G, H, J, K, n, L, N, O, P, f, Q, g, R, S i
	var T, U, o, V, W, X, Y, q, Z, aa, ab, ac, r, s, c i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == 0 {
		goto c
	}
	b = h
	d = j
d:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 300, 4)))
	if w != 0 {
		e = d
		goto e
	}
	k = -11
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 168, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 246 {
		c = k
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 168, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 253 {
		c = k
		goto b
	}
	F = *I(p.Add(a, u(b)))
	e = F
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 168, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	return -14
c:
	return 0
b:
	return c
a:
	return 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 168, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *I(p.Add(a, u(b)))
	if O != 13 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if Q == 2 {
		return -11
	}
g:
	g = -11
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 172, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 11 {
		c = g
		goto b
	}
	o = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 172, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 12 {
		c = g
		goto b
	}
	q = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 172, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 7 {
		c = g
		goto b
	}
	r = b + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		goto c
	}
	b = r
	d = s
	goto d
}
func Fn14764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, d, D, j, k, l, b, c, f, n, e, o, E, q, r, s i
	var g, t, F, w, G, H, J, K, L, N, O, P, Q, R, S, T i
	var U, x, y, V, W, z, h, A, B i
	_, _ = P, S
	C = m.G0
	d = C - 144
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if D == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		goto a
	}
	l = j
	b = k
	c = l2
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn9486(m, f, 47)
	a = m.M
	if n != 0 {
		goto g
	}
	e = f
h:
	o = Fn9486(m, e, 46)
	a = m.M
	if o != 0 {
		q = o
		goto i
	}
	E = Fn9478(m, e)
	a = m.M
	q = e + E
i:
	r = *I(p.Add(a, v(u(l0))+252))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		goto d
	}
	g = r + 4
	t = s
j:
	F = Fn9471(m, q, t)
	a = m.M
	if F == 0 {
		goto k
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w == 0 {
		goto d
	}
	g = g + 4
	t = w
	goto j
a:
	m.G0 = d + 144
	return 0
g:
	e = n
	goto h
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if B != 0 {
		l = A
		b = B
		c = h
		goto f
	}
	goto a
d:
	h = l
	goto e
k:
	G = Fn9214(m, f, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if J&57344 != 40960 {
		goto c
	}
	K = *I(p.Add(a, u(b)))
	L = Fn26155(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto c
	}
	O = *I(p.Add(a, u(b)))
	P = Fn52175(m, O, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	x = U + -1
	*I(p.Add(a, v(u(l2))+8)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x == 0 {
		z = l2
		goto m
	}
	W = *I(p.Add(a, v(u(l2))+4))
	if W != y {
		goto n
	}
	z = c
m:
	*I(p.Add(a, v(u(l2))+4)) = z
n:
	*I(p.Add(a, u(c))) = V
	h = c
	goto e
c:
	R = *I(p.Add(a, u(b)))
	S = Fn52231(m, R, 0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto l
	}
b:
	return 0
}
func Fn15660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, k, l, n, o, q, r, s, d, t, w, e, f, x, y i
	var z, A, C, D, E, F, G, J, K, L i
	var N j
	g = m.G0
	c = g - 16
	m.G0 = c
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+4)) = 1
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	*I(p.Add(a, u(c))) = n
	o = Fn15792(m, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 23, 1))))
	if s < 0 {
		goto d
	}
	d = l2 + 12
e:
	t = *I(p.Add(a, u(l2)))
	w = i(*S(p.Add(a, v(u(l2))+11)))
	if w < 0 {
		goto f
	}
	e = l2
g:
	f = Fn15790(m, d, e, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	Fn15661(m, l0, c, f, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	G = i(*B(p.Add(a, v(u(c))+8)))
	if G != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	J = *I(p.Add(a, u(c)))
	Fn15035(m, J+776, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
i:
	m.G0 = c + 16
	return
b:
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(F)
	goto h
a:
	z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if A != 1 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	C = *I(p.Add(a, u(c)))
	Fn15035(m, C+776, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
c:
	return
d:
	d = r
	goto e
f:
	e = t
	goto g
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15718(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, q, b, r, e, s, h, c, t, f, w, k, x, y, z, A i
	var B, C, l, n, o, D, E, F, G, H, J, K, L, N, O, d i
	var P j
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	e = l0 + 132
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if s < g {
		goto f
	}
	h = e
g:
	c = Fn9646(m, b+4, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+108))
	if f == 0 {
		l = g
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if w == 0 {
		goto c
	}
	k = Fn15680(m, f, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if k == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = C
	o = 1
i:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	if o == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+124))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = G
	Fn15706(m, l0, e, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+4))
	K = Fn15703(m, l0, J, n, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	d = 0
e:
	*I(p.Add(a, v(u(l0))+88)) = d
	m.G0 = b + 16
	return d
f:
	h = r
	goto g
a:
	return 0
b:
	n = l
	o = 0
	goto i
c:
	l = 0
	goto b
h:
	y = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto k
	}
	A = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
d:
	N = *I(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+124))
	if N|O == 0 {
		d = 4
		goto e
	}
	d = 2
	goto e
}
func Fn15788(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, b, o, q, f, r, s, c, t, g, w, x, y, z i
	var A, B, C, D, E, F, G, H, h, l, J, K, L i
	var N, O j
	n = m.G0
	d = n - 32
	m.G0 = d
	if l0 != 0 {
		goto c
	}
	e = 9359917
d:
	b = Fn9646(m, d+20, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17821864, 4)))
	f = Fn15789(m, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	l = f + 20
f:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < J {
		goto g
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
g:
	m.G0 = d + 32
	return l
c:
	e = l0
	goto d
b:
	return 0
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto i
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
i:
	if g != 0 {
		goto j
	}
	h = 0
k:
	l = h
	goto f
a:
	B = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto l
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
e:
	s = *I(p.Add(a, k[10]))
	c = Fn9646(m, d+8, 9359917)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn15789(m, s, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto h
	}
	x = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto m
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
j:
	h = g + 20
	goto k
}
func Fn15794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, L, N, O, P, e, s, f, Q, n, t, R, w, c, g, S i
	var T, o, U, V, x, y, q, W, X, Y, d, z, Z, A, r, C i
	var aa, D, E, ab, ac, ad, ae, af, ag, h, F, j, ah, l, ai, G i
	var aj, H, J i
	_, _ = af, ai
	K = Fn9471(m, l3, l0)
	a = m.M
	if K == 0 {
		return 0
	}
	L = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706314, 1))))
	if N != 1 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if O != 0 {
		goto c
	}
	e = 1
f:
	s = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17822324, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	n = *I(p.Add(a, v(u(f))+4))
	if n < s {
		goto g
	}
	t = n
h:
	if t == 0 {
		J = s
		goto d
	}
	R = *I(p.Add(a, v(u(f))+8))
	if n < 0 {
		goto i
	}
	w = f + 8
j:
	c = w
k:
	g = 0
	S = Fn15752(m, c, l1, l2)
	a = m.M
	if S == g {
		d = g
		goto a
	}
	T = Fn15752(m, c+32, l1, l2)
	a = m.M
	if T == 0 {
		d = g
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if o == 0 {
		goto l
	}
	if l0 == 0 {
		d = g
		goto a
	}
	U = Fn9478(m, l0)
	a = m.M
	V = Fn9478(m, o)
	a = m.M
	x = Fn52146(m, l0, U, o, V, 1, 92, 95, 37)
	a = m.M
	y = base.B2i32(x == 0)
	if e != 0 {
		d = y
		goto a
	}
	if x != 0 {
		d = y
		goto a
	}
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if q == 0 {
		goto e
	}
	W = Fn9478(m, l3)
	a = m.M
	X = Fn9478(m, q)
	a = m.M
	Y = Fn52146(m, l3, W, q, X, 1, 92, 95, 37)
	a = m.M
	z = base.B2i32(Y == 0)
n:
	if z == 0 {
		goto b
	}
	if e != 0 {
		goto o
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(Z)
p:
	return c
c:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	e = L
	goto f
d:
	return J
g:
	t = Q
	goto h
i:
	w = R
	goto j
q:
	J = h
	goto d
b:
	h = 0
	F = c + 60
	j = *I(p.Add(a, k[11]))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	l = *I(p.Add(a, v(u(j))+4))
	ai = base.B2i32(l < h)
	if l < h {
		goto r
	}
	G = j + 8
s:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if l < h {
		goto t
	}
	H = l
u:
	if F != G+H*60 {
		c = F
		goto k
	}
	goto q
a:
	z = d
	goto n
e:
	d = 1
	goto a
l:
	if e != 0 {
		goto e
	}
	goto m
o:
	A = c + 52
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if r != 0 {
		goto v
	}
	C = 9359917
w:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aa == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if D != 0 {
		goto x
	}
	E = 9359917
y:
	ab = Fn15790(m, E, r, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto z
	}
	if ab != 0 {
		ad = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ad)
		ae = *I(p.Add(a, u(A)))
		af = Fn9465(m, l3, ae)
		a = m.M
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if ag == 0 {
		goto b
	}
	goto p
v:
	C = r
	goto w
x:
	E = D
	goto y
z:
	return 0
r:
	G = ah
	goto s
t:
	H = aj
	goto u
}
func Fn16211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, k, D, g, c, l, t, E, F, d, e, G, w, n, x, o i
	var J, K, L, N, y, f, h, O, P, z, Q, R, S, q, T, U i
	var V, W, r, s, j, A i
	_ = L
	if l3 != 0 {
		k = l3
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = C
c:
	if k < 1 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	g = l0
	c = D
	l = k
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 1))))
	if t == 0 {
		d = g
		e = l
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(base.B2i32(F&t != 0))
	d = g + 1
	e = l + -1
f:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))))
	if G&40 == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = e + -2
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	if u(n) < u(x) {
		goto h
	}
	o = x
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 268, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, w, d, o, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = d + 2
	s = n
	j = o
b:
	A = s - j
	if 0 < A {
		g = r + j
		c = c + 24
		l = A
		goto e
	}
d:
	return
g:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	if u(e) < u(y) {
		goto j
	}
	f = y
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 308, 4)))
	z = m.T0[P].(func(*base.Module, i) i)(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(h)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 268, 4)))
	q = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, h, d, f, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if u(f) <= u(q) {
		r = d
		s = e
		j = f
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 72, 4)))
	m.T0[V].(func(*base.Module, i, i, i, i))(m, z, d+q, f-q, 32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = d
	s = e
	j = f
	goto b
h:
	o = n
	goto i
a:
	return
j:
	f = e
	goto k
}
func Fn16660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, b, d, s, t, w, x, y, z, k, A, C, e, D, E i
	var f i
	var l, F, n, o, G, K, q, g j
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 912, 8)))
	s = i(*B(p.Add(a, v(u(l0))+108)))
	if s != 1 {
		goto d
	}
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4))))
	n = j(1) << (uint(F) % 64)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 920, 8)))
	if n&(o|(l^-1)) == 0 {
		goto e
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 664, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	Fn52178(m, 3593, 0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = c + 16
	return f
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = g
	e = 0
	*I(p.Add(a, v(u(l0))+192)) = e
	*I(p.Add(a, v(u(l0))+172)) = e
	*J(p.Add(a, v(u(b))+920)) = g | q
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 489, 1))))
	if D != 1 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+176)) = 0
f:
	*J(p.Add(a, v(u(l0))+144)) = 0
	E = 65535
	*H(p.Add(a, v(u(l0))+196)) = h(E)
	f = e
	goto b
d:
	if l != 0 {
		goto g
	}
	k = 0
	Fn52178(m, 1111, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 1
	goto b
e:
	*I(p.Add(a, v(u(l0))+184)) = 0
	q = n
	g = o
	goto c
a:
	return 0
g:
	C = *I(p.Add(a, v(u(b))+460))
	*I(p.Add(a, v(u(l0))+184)) = C
	*I(p.Add(a, v(u(b))+460)) = l0
	G = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4))))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 920, 8)))
	q = j(1) << (uint(G) % 64)
	g = K
	goto c
}
func Fn18166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, t, w, f, x, g, y, z, h, A, c, C, D, E, F i
	var k, G, H, l, J, d, K, L, N, O i
	var n, o, q, r j
	e = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if e != 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 4)))
		if u(f) < 2863311531 {
			F = *I(p.Add(a, v(u(l0))+44))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
			q = j(v(base.I64_extend_i32_u(f)*3)>>2) * base.I64_extend_i32_u(k)
			if v(q) < 16777217 {
				r = q
			} else {
				G = 1
				*B(p.Add(a, v(u(l0))+105)) = b(G)
				r = 16777216
			}
			H = 31
			*B(p.Add(a, v(u(l0))+104)) = b(H)
			l = base.I32_wrap_i64(r)
			J = base.I32_rem_u_s(l, k)
			d = l - J
			*I(p.Add(a, v(u(l0))+80)) = d
			if 65535 < u(d) {
				if 16777215 < u(d) {
					N = 251
					*B(p.Add(a, v(u(l0))+98)) = b(N)
				} else {
					L = 250
					*B(p.Add(a, v(u(l0))+98)) = b(L)
				}
			} else {
				K = 15
				*B(p.Add(a, v(u(l0))+98)) = b(K)
			}
		} else {
			x = *I(p.Add(a, v(u(l0))+44))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
			n = base.I64_extend_i32_u(g) * 3074457345618258602
			if v(n) < 16777217 {
				o = n
			} else {
				y = 1
				*B(p.Add(a, v(u(l0))+105)) = b(y)
				o = 16777216
			}
			z = 31
			*B(p.Add(a, v(u(l0))+104)) = b(z)
			h = base.I32_wrap_i64(o)
			A = base.I32_rem_u_s(h, g)
			c = h - A
			*I(p.Add(a, v(u(l0))+80)) = c
			if 65535 < u(c) {
				if 16777215 < u(c) {
					E = 251
					*B(p.Add(a, v(u(l0))+98)) = b(E)
				} else {
					D = 250
					*B(p.Add(a, v(u(l0))+98)) = b(D)
				}
			} else {
				C = 15
				*B(p.Add(a, v(u(l0))+98)) = b(C)
			}
		}
		O = 1
		*B(p.Add(a, v(u(l0))+105)) = b(O)
	}
	return e
}
func Fn18655(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, e, n, f, t, w, R, S, d, x, y, z, T, o, A, C i
	var k, l, D, E, F, U, q, G, V, W, c, X, Y, Z, aa, r i
	var H, s, ab, J, ac, g, ad, K, ae, L, h, N, af, ag, ah, ai i
	var O, P i
	var aj j
	Q = m.G0
	e = Q - 16
	m.G0 = e
	n = l0 + 448
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if f == 0 {
		goto b
	}
	t = 0
	*I(p.Add(a, v(u(l0))+448)) = t
	if f == t {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if w == 0 {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn9018(m, w, R<<3)
	a = m.M
f:
	S = Fn16576(m, f)
	a = m.M
	Fn9018(m, S, 36)
	a = m.M
e:
	d = l0 + 368
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		goto g
	}
	y = 0
	*I(p.Add(a, u(d))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = y
	z = 18399584
	*I(p.Add(a, v(u(d))+8)) = z
	*I(p.Add(a, v(u(d))+4)) = z
	T = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = T
	o = x
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if A != 0 {
		o = A
		goto h
	}
g:
	C = 0
	*I(p.Add(a, v(u(l0))+388)) = C
	k = l0 + 408
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == C {
		goto b
	}
	D = l + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = 0
	*I(p.Add(a, u(l))) = F
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = U - D
	if E == F {
		goto b
	}
	q = E
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, q)
	a = m.M
	if G != 0 {
		q = G
		goto i
	}
b:
	V = Fn20684(m, l0+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = V
	c = Fn9012(m, 36)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.MemoryFill(m, c, i(0), i(36))
	Y = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 1))) = b(Y)
	*I(p.Add(a, v(u(c))+28)) = 1061997773
	Fn18656(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto j
	}
	K = *I(p.Add(a, v(u(c))+16))
	if K == 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(c))+20))
	L = ae << 3
	if L == 0 {
		goto c
	}
	base.MemoryFill(m, K, i(0), L)
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = c
	if h == 0 {
		goto d
	}
	if h == 0 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if N == 0 {
		goto l
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Fn9018(m, N, af<<3)
	a = m.M
l:
	ag = Fn16576(m, h)
	a = m.M
	Fn9018(m, ag, 36)
	a = m.M
k:
	ah = *I(p.Add(a, u(n)))
	if ah != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 36
	Fn52178(m, 1037, 1024, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = 1
m:
	m.G0 = e + 16
	return P
a:
	return 0
j:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	r = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+4))
	if r == H {
		g = r
		goto n
	}
	s = r
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9018(m, ab, 4096)
	a = m.M
	J = s + 4
	if J != H {
		s = J
		goto o
	}
	ac = *I(p.Add(a, u(c)))
	g = ac
n:
	if g == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+4)) = g
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, g, ad-g)
	a = m.M
p:
	Fn9018(m, c, 36)
	a = m.M
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
d:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))) = O
	P = O
	goto m
}
func Fn19047(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var bO, b, aU, as, bP, U, V, bQ, bR, bS, aV, aW, aX, C, E, aY i
	var aZ, at, bT, l, bU, W, e, au, av, bV, n, bW, X, aw, f, ax i
	var o, a0, bX, ay, q, a1, bY, Y, az, bZ, a2, a3, F, a4, G, a5 i
	var Z, aa, ab, H, b0, a6, a7, b1, aA, a8, b2, a9, ba, b3, aB, c i
	var bb, aC, b4, ac, ad, b5, b6, b7, bc, bd, be, J, K, bf, bg, aD i
	var b8, r, b9, ae, g, aE, aF, ca, s, cb, af, aG, h, aH, t, bh i
	var cc, aI, w, bi, cd, ag, aJ, ce, bj, bk, L, bl, N, bm, ah, ai i
	var aj, O, cf, bn, bo, cg, aK, bp, ch, bq, br, ci, cj, bs, bt, bu i
	var bv, bw, ck, ak, al, cl, cm, cn, bx, by, bz, P, Q, bA, bB, aL i
	var co, x, cp, am, j, aM, aN, cq, y, cr, an, aO, k, aP, z, bC i
	var cs, aQ, A, bD, ct, ao, aR, cu, bE, bF, R, bG, S, bH, ap, aq i
	var ar, T, cv, bI, bJ, cw, aS, bK, cx, bL, bM, cy, cz, cA, cB, cC i
	var cD i
	var cE, bN, cF, aT d
	_, _, _ = cy, cA, cC
	bO = m.G0
	b = bO - 32
	m.G0 = b
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if aU != as {
		goto t
	}
	bP = *I(p.Add(a, v(u(l0))+4))
	U = 8
	V = 9
	bQ = base.I32_div_s(bP+U, V)
	bR = *I(p.Add(a, v(u(l1))+4))
	bS = base.I32_div_s(bR+U, V)
	aV = *I(p.Add(a, u(l0)))
	aW = base.I32_div_s(aV+U, V)
	aX = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aY = *I(p.Add(a, u(l1)))
	aZ = base.I32_div_s(aY+U, V)
	at = E + aZ<<(uint(aX)%32)
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bT != 0 {
		e = E
		au = aZ
		goto u
	}
	if aY < 1 {
		W = E
		goto f
	}
	l = E + 4
v:
	if u(at) <= u(l) {
		W = l
		goto f
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bU == 0 {
		l = l + 4
		goto v
	}
	W = l
f:
	e = W
	au = (at - W) >> 2
u:
	av = C + aW<<(uint(aX)%32)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bV != 0 {
		aw = aW
		f = C
		goto w
	}
	if aV < 1 {
		X = C
		goto g
	}
	n = C + 4
x:
	if u(av) <= u(n) {
		X = n
		goto g
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bW == 0 {
		n = n + 4
		goto x
	}
	X = n
g:
	aw = (av - X) >> 2
	f = X
w:
	if aw <= au {
		goto y
	}
	aA = 1
h:
	a8 = aA
z:
	b2 = i(*B(p.Add(a, v(u(l1))+12)))
	if b2 == a8 {
		goto A
	}
	a9 = -1
B:
	ba = a9
C:
	if 0 <= ba {
		goto D
	}
E:
	aT = d(0)
i:
	m.G0 = b + 32
	return aT
j:
	c = l0 + 56
	bb = aB & 255
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if bb != aC {
		goto F
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ac = 8
	ad = 9
	b5 = base.I32_div_s(b4+ac, ad)
	b6 = *I(p.Add(a, v(u(l0))+4))
	b7 = base.I32_div_s(b6+ac, ad)
	bc = *I(p.Add(a, u(c)))
	bd = base.I32_div_s(bc+ac, ad)
	be = 2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	K = *I(p.Add(a, v(u(l0))+16))
	bf = *I(p.Add(a, u(l0)))
	bg = base.I32_div_s(bf+ac, ad)
	aD = K + bg<<(uint(be)%32)
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if b8 != 0 {
		g = K
		aE = bg
		goto G
	}
	if bf < 1 {
		ae = K
		goto k
	}
	r = K + 4
H:
	if u(aD) <= u(r) {
		ae = r
		goto k
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if b9 == 0 {
		r = r + 4
		goto H
	}
	ae = r
k:
	g = ae
	aE = (aD - ae) >> 2
G:
	aF = J + bd<<(uint(be)%32)
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if ca != 0 {
		aG = bd
		h = J
		goto I
	}
	if bc < 1 {
		af = J
		goto l
	}
	s = J + 4
J:
	if u(aF) <= u(s) {
		af = s
		goto l
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if cb == 0 {
		s = s + 4
		goto J
	}
	af = s
l:
	aG = (aF - af) >> 2
	h = af
I:
	if aG <= aE {
		goto K
	}
	aK = 1
m:
	bp = aK
L:
	ch = i(*B(p.Add(a, v(u(l0))+12)))
	if ch == bp {
		goto M
	}
	bq = -1
N:
	br = bq
O:
	if br < 0 {
		goto a
	}
	ci = i(*B(p.Add(a, v(u(l0))+12)))
	cj = i(*B(p.Add(a, v(u(l0))+68)))
	bs = ci
	bt = cj
P:
	bu = 255
	bv = bt & bu
	bw = bs & bu
	if bv != bw {
		goto Q
	}
	ck = *I(p.Add(a, v(u(l0))+4))
	ak = 8
	al = 9
	cl = base.I32_div_s(ck+ak, al)
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cn = base.I32_div_s(cm+ak, al)
	bx = *I(p.Add(a, u(l0)))
	by = base.I32_div_s(bx+ak, al)
	bz = 2
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bA = *I(p.Add(a, u(c)))
	bB = base.I32_div_s(bA+ak, al)
	aL = Q + bB<<(uint(bz)%32)
	co = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if co != 0 {
		j = Q
		aM = bB
		goto R
	}
	if bA < 1 {
		am = Q
		goto n
	}
	x = Q + 4
S:
	if u(aL) <= u(x) {
		am = x
		goto n
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if cp == 0 {
		x = x + 4
		goto S
	}
	am = x
n:
	j = am
	aM = (aL - am) >> 2
R:
	aN = P + by<<(uint(bz)%32)
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if cq != 0 {
		aO = by
		k = P
		goto T
	}
	if bx < 1 {
		an = P
		goto o
	}
	y = P + 4
U:
	if u(aN) <= u(y) {
		an = y
		goto o
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if cr == 0 {
		y = y + 4
		goto U
	}
	an = y
o:
	aO = (aN - an) >> 2
	k = an
T:
	if aO <= aM {
		goto V
	}
	aS = 1
p:
	bK = aS
W:
	cx = i(*B(p.Add(a, v(u(c))+12)))
	if cx == bK {
		goto X
	}
	bL = -1
Y:
	bM = bL
Z:
	if bM < 0 {
		goto a
	}
aa:
	aT = d(1)
	goto i
D:
	b3 = i(*B(p.Add(a, v(u(l0))+12)))
	aB = b3
	goto j
t:
	if u(as) < u(aU) {
		goto E
	}
	aB = as
	goto j
y:
	if aw != au {
		goto q
	}
	ax = bS<<2 + -4
ab:
	o = at + ax
	a0 = base.B2i32(u(o) < u(e))
	if u(o) < u(e) {
		goto ac
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bX == 0 {
		ax = ax + -4
		goto ab
	}
ac:
	ay = bQ<<2 + -4
ad:
	q = av + ay
	a1 = base.B2i32(u(q) < u(f))
	if u(q) < u(f) {
		goto ae
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bY == 0 {
		ay = ay + -4
		goto ad
	}
ae:
	if u(e) <= u(o) {
		goto af
	}
	Z = e
	aa = f
	ab = a0
	H = a1
b:
	if ab != 0 {
		goto ag
	}
	if H != 0 {
		goto q
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a6 = Z
	a7 = b0
ah:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	aA = base.B2i32(b1 < a7)
	goto h
q:
	a8 = 0
	goto z
ag:
	if H != 0 {
		goto ai
	}
	aA = 1
	goto h
af:
	if u(q) < u(f) {
		Z = e
		aa = f
		ab = a0
		H = a1
		goto b
	}
	Y = e
	az = f
aj:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if bZ != a2 {
		a6 = Y
		a7 = a2
		goto ah
	}
	a3 = 4
	F = az + a3
	a4 = base.B2i32(u(q) < u(F))
	G = Y + a3
	a5 = base.B2i32(u(o) < u(G))
	if u(o) < u(G) {
		Z = G
		aa = F
		ab = a5
		H = a4
		goto b
	}
	if u(F) <= u(q) {
		Y = G
		az = F
		goto aj
	}
	Z = G
	aa = F
	ab = a5
	H = a4
	goto b
ai:
	ba = 0
	goto C
A:
	a9 = 1
	goto B
a:
	cy = Fn52025(m, l0, b+24)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	cA = Fn52025(m, c, b+16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	cC = Fn52025(m, l1, b+8)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	cF = *D(p.Add(a, v(u(b))+16))
	aT = base.F64_div(base.F64_sub(cE, bN), base.F64_sub(cF, bN))
	goto i
F:
	if u(aC) < u(bb) {
		goto a
	}
	bs = aB
	bt = aC
	goto P
K:
	if aG != aE {
		goto r
	}
	aH = b7<<2 + -4
ak:
	t = aD + aH
	bh = base.B2i32(u(t) < u(g))
	if u(t) < u(g) {
		goto al
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cc == 0 {
		aH = aH + -4
		goto ak
	}
al:
	aI = b5<<2 + -4
am:
	w = aF + aI
	bi = base.B2i32(u(w) < u(h))
	if u(w) < u(h) {
		goto an
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cd == 0 {
		aI = aI + -4
		goto am
	}
an:
	if u(g) <= u(t) {
		goto ao
	}
	ah = g
	ai = h
	aj = bh
	O = bi
d:
	if aj != 0 {
		goto ap
	}
	if O != 0 {
		goto r
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bn = ah
	bo = cf
aq:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	aK = base.B2i32(cg < bo)
	goto m
r:
	bp = 0
	goto L
ap:
	if O != 0 {
		goto ar
	}
	aK = 1
	goto m
ao:
	if u(w) < u(h) {
		ah = g
		ai = h
		aj = bh
		O = bi
		goto d
	}
	ag = g
	aJ = h
as:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if ce != bj {
		bn = ag
		bo = bj
		goto aq
	}
	bk = 4
	L = aJ + bk
	bl = base.B2i32(u(w) < u(L))
	N = ag + bk
	bm = base.B2i32(u(t) < u(N))
	if u(t) < u(N) {
		ah = N
		ai = L
		aj = bm
		O = bl
		goto d
	}
	if u(L) <= u(w) {
		ag = N
		aJ = L
		goto as
	}
	ah = N
	ai = L
	aj = bm
	O = bl
	goto d
ar:
	br = 0
	goto O
M:
	bq = 1
	goto N
Q:
	if u(bv) <= u(bw) {
		goto aa
	}
	goto a
V:
	if aO != aM {
		goto s
	}
	aP = cn<<2 + -4
at:
	z = aL + aP
	bC = base.B2i32(u(z) < u(j))
	if u(z) < u(j) {
		goto au
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if cs == 0 {
		aP = aP + -4
		goto at
	}
au:
	aQ = cl<<2 + -4
av:
	A = aN + aQ
	bD = base.B2i32(u(A) < u(k))
	if u(A) < u(k) {
		goto aw
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ct == 0 {
		aQ = aQ + -4
		goto av
	}
aw:
	if u(j) <= u(z) {
		goto ax
	}
	ap = j
	aq = k
	ar = bC
	T = bD
e:
	if ar != 0 {
		goto ay
	}
	if T != 0 {
		goto s
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bI = ap
	bJ = cv
az:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	aS = base.B2i32(cw < bJ)
	goto p
s:
	bK = 0
	goto W
ay:
	if T != 0 {
		goto aA
	}
	aS = 1
	goto p
ax:
	if u(A) < u(k) {
		ap = j
		aq = k
		ar = bC
		T = bD
		goto e
	}
	ao = j
	aR = k
aB:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if cu != bE {
		bI = ao
		bJ = bE
		goto az
	}
	bF = 4
	R = aR + bF
	bG = base.B2i32(u(A) < u(R))
	S = ao + bF
	bH = base.B2i32(u(z) < u(S))
	if u(z) < u(S) {
		ap = S
		aq = R
		ar = bH
		T = bG
		goto e
	}
	if u(R) <= u(A) {
		ao = S
		aR = R
		goto aB
	}
	ap = S
	aq = R
	ar = bH
	T = bG
	goto e
aA:
	bM = 0
	goto Z
X:
	bL = 1
	goto Y
c:
	return d(0)
}
func Fn19399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, g, P, Q, k, R, x, f, l i
	var e, S, T, y, z j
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
	c = Fn9693(m, 168, E, 9685386)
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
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
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = f
	*I(p.Add(a, v(u(c))+120)) = N
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9841620
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = k
	goto f
}
func Fn19432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, g, P, Q, k, R, x, f, l i
	var e, S, T, y, z j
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
	c = Fn9693(m, 168, E, 9685386)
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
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
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = f
	*I(p.Add(a, v(u(c))+120)) = N
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9853252
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = k
	goto f
}
func Fn19489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, g, P, Q, k, R, x, f, l i
	var e, S, T, y, z j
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
	c = Fn9693(m, 168, E, 9685386)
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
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
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = f
	*I(p.Add(a, v(u(c))+120)) = N
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9854052
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = k
	goto f
}
func Fn19769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, o, q, r, D, E, c, F, s, G, K, t, w, L i
	var N, O, x, g, P, Q, k, R, y, l, n i
	var e, S, T, z, f j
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
	n = r
c:
	m.G0 = d + 32
	return n
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 432, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(c))+44)) = x
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = x
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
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
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = l
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = f
	*I(p.Add(a, u(c))) = 10852488
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = f
	n = c
	goto c
b:
	return 0
e:
	y = k
	goto f
}
func Fn20416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, c, d, g, h, x, y, k, z, A, B, l, f, n, C i
	var o, D, E, F, G, q, H, r, s, K, L, t, N, O, e i
	var P j
	w = m.G0
	b = w - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto c
	}
	g = 1
	h = l0 + c>>(uint(g)%32)
	if c&g == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+d)), 0, 4)))
	k = y
e:
	z = m.T0[k].(func(*base.Module, i, i) i)(m, h, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	e = 1
b:
	m.G0 = b + 16
	return e
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if B == 0 {
		goto f
	}
	l = 0
	f = l
	n = l
g:
	C = *I(p.Add(a, v(u(l0))+112))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 300, 4)))
	P = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = P
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, o, b, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = 1
		goto b
	}
	q = n + 1
	H = *I(p.Add(a, v(u(l0))+136))
	if u(q) < u(H) {
		f = f + 4
		n = q
		goto g
	}
f:
	if l2&2 != 0 {
		goto h
	}
	e = 0
	goto b
d:
	k = d
	goto e
a:
	return 0
h:
	r = 1
	s = l0 + c>>(uint(r)%32)
	if c&r == 0 {
		t = d
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+d)), 0, 4)))
	t = L
i:
	N = m.T0[t].(func(*base.Module, i, i) i)(m, s, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto b
}
func Fn21293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, e, g, c, d, k, l, z, n, o, q, A, r, s i
	var f, B, t, C, D, E, w, F, h, G, H, K, L, N i
	var O j
	x = m.G0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = y + (b - e)
	if b == e {
		h = b
		goto a
	}
	c = b
	d = g
b:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = O
	k = 8
	l = c + k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 4))) = z
	n = 12
	o = c + n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = q
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if A == 0 {
		goto c
	}
	*I(p.Add(a, u(l))) = 12061
	*I(p.Add(a, u(o))) = 9916788
c:
	r = 16
	s = c + r
	if s != e {
		c = s
		d = d + r
		goto b
	}
	f = b
d:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if t == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	m.T0[t].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
e:
	w = f + 16
	if w != e {
		f = w
		goto d
	}
	F = *I(p.Add(a, u(l0)))
	h = F
a:
	*I(p.Add(a, v(u(l1))+4)) = g
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l1))+4)) = h
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = H
	*I(p.Add(a, v(u(l1))+8)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(l1))+12)) = K
	N = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = N
	return
f:
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
}
func Fn21472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, e, o, g, q, r, s, c, k, t, w, d, x, y, z i
	var f, A, h, B, C, D, b, E, F, G, l i
	j = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(o-g) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	c = g
d:
	if c == 0 {
		l = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	d = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(A-h) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	b = h
f:
	if b != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 0
	return 1
c:
	q = Fn52150(m, e, 8)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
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
b:
	return l
e:
	B = Fn52150(m, f, 8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = B
		goto f
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	*I(p.Add(a, v(u(d))+116)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	*I(p.Add(a, v(u(d))+120)) = G + 1
	l = 0
	goto b
}
func Fn21473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, e, o, g, q, r, s, c, k, t, w, d, x, y, z i
	var f, A, h, B, C, D, b, E, F, G, l i
	j = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(o-g) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	c = g
d:
	if c == 0 {
		l = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	*I(p.Add(a, u(c))) = l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	d = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(A-h) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	b = h
f:
	if b != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 0
	return 1
c:
	q = Fn52150(m, e, 8)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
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
b:
	return l
e:
	B = Fn52150(m, f, 8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = B
		goto f
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	*I(p.Add(a, v(u(d))+116)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	*I(p.Add(a, v(u(d))+120)) = G + 1
	l = 0
	goto b
}
func Fn22891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, k, z, l, A, C, n, c, d, o, e, h, f, g i
	var q, r, D, E, s, t, F, G, H i
	var K, w j
	x = m.G0
	b = x - 16
	m.G0 = b
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 1))))
	if y&1 != 0 {
		goto c
	}
	if l2 == 2048 {
		goto d
	}
	k = 1
	if l2 != k {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 1
	z = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = z | 2
	f = k
	g = l0 + 12
a:
	q = f | l2
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = q
	r = q
f:
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = 0
	t = D&-2 | base.B2i32((E^r)&-3073 != s)
	*I(p.Add(a, v(u(l0))+8)) = t
	if t == s {
		goto c
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	*J(p.Add(a, u(b))) = w
	m.T0[G].(func(*base.Module, i, i, i))(m, l0, l1, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
c:
	m.G0 = b + 16
	return
b:
	if l2 == 1024 {
		f = e
		g = h
		goto a
	}
	if l2&512 == 0 {
		r = e
		goto f
	}
	f = e
	g = h
	goto a
e:
	c = l0 + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d&3 != 0 {
		f = d
		g = c
		goto a
	}
	if l2&60 == 0 {
		e = d
		h = c
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	if K&524288 == 0 {
		e = d
		h = c
		goto b
	}
	o = d | 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	f = o
	g = c
	goto a
d:
	l = l0 + 12
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if A&1 == 0 {
		goto h
	}
	C = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = C | 2
h:
	n = 2048
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	e = n
	h = l
	goto b
g:
	return
}
func Fn22939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, g, L, n, N, y, O, o, z, A, w, q, P, k, Q, C i
	var D, r, E, x, F, R, S, d, T, U, V, s, G, W, X, Y i
	var e, Z, aa, ab, t, K, ac, ad i
	var f, c, ae, af, ag, ah, ai j
	_, _ = N, ac
	l = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6616, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	n = *I(p.Add(a, v(u(g))+40))
	N = base.B2i32(n < l)
	if n < l {
		goto g
	}
	y = g + 44
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if n < l {
		goto i
	}
	o = n
j:
	z = 0
	if z < o {
		goto k
	}
	A = z
l:
	w = y
	q = l
m:
	if A == q {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if P == 0 {
		w = w + 4
		q = q + 1
		goto m
	}
	if o <= q+0 {
		goto d
	}
	k = Fn44924(m, g, 11013292)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = base.I64_extend_i32_u(k)
	C = 1
	if u(k) < 251 {
		r = C
		goto e
	}
	if u(k) < 65536 {
		r = 3
		goto e
	}
	if u(k) < 16777216 {
		goto n
	}
	D = 9
o:
	r = D
e:
	c = f + base.I64_extend_i32_u(r) + 1
	if v(c) < 251 {
		x = C
		goto f
	}
	if v(c) < 65536 {
		x = 3
		goto f
	}
	if v(c) < 16777216 {
		goto p
	}
	E = 9
q:
	x = E
f:
	F = Fn22387(m, l2, k+r+x+2, 1024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(S)
	d = F + 1
	if 250 < v(c) {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	s = 1
b:
	G = d + s
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	ag = m.T0[X].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ag)
	e = G + 1
	if 250 < v(f) {
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	t = 1
c:
	K = 0
	ac = Fn44925(m, g, e+t, K, K)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	return 0
g:
	y = L
	goto h
i:
	o = O
	goto j
k:
	A = o
	goto l
a:
	return 0
n:
	D = 4
	goto o
p:
	E = 4
	goto q
r:
	if !(65535 < v(c)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(c)
		T = 252
		*B(p.Add(a, u(d))) = b(T)
		s = 3
		goto b
	}
	if !(16777215 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
		U = 253
		*B(p.Add(a, u(d))) = b(U)
		ae = j(v(c) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(ae)
		af = j(v(c) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(af)
		s = 4
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = c
	V = 254
	*B(p.Add(a, u(d))) = b(V)
	s = 9
	goto b
s:
	if !(65535 < v(f)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(f)
		Z = 252
		*B(p.Add(a, u(e))) = b(Z)
		t = 3
		goto c
	}
	if !(16777215 < v(f)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(f)
		aa = 253
		*B(p.Add(a, u(e))) = b(aa)
		ah = j(v(f) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(ah)
		ai = j(v(f) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(ai)
		t = 4
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = f
	ab = 254
	*B(p.Add(a, u(e))) = b(ab)
	t = 9
	goto c
}
func Fn22958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, c, k, l, n, o, q, e, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, d i
	var H, K, L, f j
	g = m.G0
	b = g - 32
	m.G0 = b
	if l3&-2 == 2 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if h&1023 != 1 {
		goto d
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if c == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = H
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	K = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = K
	e = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if c == 0 {
		d = e
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	m.T0[E].(func(*base.Module, i))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	d = e
b:
	m.G0 = b + 32
	return d
d:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 124, 4)))
	*J(p.Add(a, v(u(b))+8)) = f
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, b+8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = B
		goto b
	}
a:
	return 0
f:
	s = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
i:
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
g:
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
}
func Fn22997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, f, g, c, q, r, s, h, t, w, x, y, z, A i
	var k, C, D, E, d, F, G, H, l, J, K, L, N, e i
	var O j
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10274076
	*I(p.Add(a, v(u(b))+16)) = 13555
	*I(p.Add(a, v(u(b))+12)) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	f = 24
	g = l0 + f
	c = 0
	Fn22995(m, b+f, g, l1, b+8, c, c, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	z = *I(p.Add(a, v(u(b))+24))
	A = *I(p.Add(a, v(u(b))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if k == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(b))+8))
	m.T0[k].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
e:
	if y != 0 {
		goto g
	}
	d = -1
h:
	if d != 0 {
		e = d
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if 2 < u(F+-2) {
		goto b
	}
	G = Fn22967(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	L = Fn29155(m, l1, 2, 784128, G, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
c:
	m.G0 = b + 32
	return e
b:
	e = 0
	goto c
d:
	r = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if h == 0 {
		goto i
	}
	t = *I(p.Add(a, v(u(b))+8))
	m.T0[h].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return 0
j:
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
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = z
	goto h
}
func Fn23238(m *base.Module, l0 int32) {
	a := m.M
	var k, r, b, s, l, t, n, c, e, o, d, w, x, y, z, A i
	var C, f, g, D, E, F, G, H, J, K, h, q, L, j, N i
	_ = z
	k = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*I(p.Add(a, v(u(b))+8)) = b + 4
	Fn23239(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 14814388
	l = 0
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(b))+8)) = b + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if t == l {
		j = k
		goto b
	}
	n = 0
	c = n
	e = n
d:
	o = *I(p.Add(a, v(u(l0))+1348))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+e<<2)), 0, 4)))
	if d == 0 {
		j = c
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if w != 0 {
		goto e
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = c
f:
	q = e + 1
	L = *I(p.Add(a, v(u(l0))+1352))
	if u(q) < u(L) {
		c = h
		e = q
		goto d
	}
	j = h
b:
	Fn23240(m, l0+1344, j)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
e:
	if e == c {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = d
	C = *I(p.Add(a, v(u(b))+4))
	f = C
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	m.T0[E].(func(*base.Module, i, i, i))(m, g, e, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(f)))
	f = G
	goto g
c:
	H = *I(p.Add(a, u(d)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	m.T0[J].(func(*base.Module, i, i, i))(m, d, c, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = c + 1
	goto f
}
func Fn23270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, k, l, G, J, K, n, L, N, o, O, q, P, Q, r, R i
	var s, S, t, T, U, c, d, e, w, f, V, W, x, y, X, z i
	var g, A, Y, j, C, Z, aa, D, E, ab, ac, ad i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	k = *I(p.Add(a, v(u(l2))+4))
	l = k + 56
	if u(l) <= u(F) {
		n = k
		goto a
	}
	G = Fn28751(m, l2, l, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l2))+4))
	n = K
a:
	L = 0
	N = *I(p.Add(a, u(l2)))
	o = N + n
	O = *I(p.Add(a, base.MemoryEA(m, 0, 83920, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = O
	q = 4
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 83924, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 1))) = b(P)
	Q = *I(p.Add(a, v(u(l2))+4))
	r = Q + q
	*I(p.Add(a, v(u(l2))+4)) = r
	R = *I(p.Add(a, u(l2)))
	s = R + r
	S = i(*H(p.Add(a, base.MemoryEA(m, 0, 1500789, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(S)
	t = 2
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 1500791, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))) = b(T)
	U = *I(p.Add(a, v(u(l2))+4))
	c = U + t
	*I(p.Add(a, v(u(l2))+4)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if 40 < u(d) {
		goto d
	}
	e = d
e:
	if e == 0 {
		j = c
		C = d
		goto f
	}
	w = c
	f = L
g:
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, v(u(l0))+104))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+f)), 0, 1))))
	if x == 10 {
		goto h
	}
	y = x
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(V+w)), 0, 1))) = b(y)
	X = *I(p.Add(a, v(u(l2))+4))
	z = 1
	g = X + z
	*I(p.Add(a, v(u(l2))+4)) = g
	A = f + z
	if e != A {
		w = g
		f = A
		goto g
	}
	Y = *I(p.Add(a, v(u(l0))+108))
	j = g
	C = Y
f:
	if u(C) <= 40 {
		E = j
		goto j
	}
	Z = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+j)), 0, 4))) = 3026478
	aa = *I(p.Add(a, v(u(l2))+4))
	D = aa + 3
	*I(p.Add(a, v(u(l2))+4)) = D
	E = D
j:
	ab = *I(p.Add(a, u(l2)))
	ac = 34
	*H(p.Add(a, base.MemoryEA(m, v(u(ab+E)), 0, 2))) = h(ac)
	ad = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = ad + 1
c:
	return
b:
	return
d:
	e = 37
	goto e
h:
	y = 32
	goto i
}
func Fn23311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, X, c, k, Y, x, y, z, Z, A, C, l, aa, D, E, ab i
	var ac, ad, F, ae, af, n, G, K, ag, ah, ai, L, aj, ak, al, N i
	var O, am, o, an, q, ao, e, P, f, Q, ap, r, R, s, aq, ar i
	var as i
	var t, d, S, T, U, w, V, W j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	X = *I(p.Add(a, v(u(l0))+32))
	c = X
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(g) < u(k) {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(g) < u(Y+k) {
		goto c
	}
b:
	x = *I(p.Add(a, v(u(c))+12))
	if x != 0 {
		c = x
		goto a
	}
d:
	A = 16
	C = 1
	l = 0
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	D = *I(p.Add(a, v(u(l2))+4))
	E = D + A
	if u(E) <= u(aa) {
		F = D
		goto f
	}
	ab = Fn28751(m, l2, E, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	if ab != 0 {
		goto h
	}
	ad = *I(p.Add(a, v(u(l2))+4))
	F = ad
f:
	ae = *I(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+F)), 0, 8))) = 9118745719759715
	af = *I(p.Add(a, v(u(l2))+4))
	n = af + 7
	*I(p.Add(a, v(u(l2))+4)) = n
	if C != 0 {
		O = n
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	K = G + 1
	if K == 0 {
		goto j
	}
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, u(l)))
	base.MemoryCopy(m, ag+n, ah, K)
j:
	ai = *I(p.Add(a, v(u(l2))+4))
	L = ai + G
	*I(p.Add(a, v(u(l2))+4)) = L
	aj = *I(p.Add(a, u(l2)))
	ak = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+L)), 0, 1))) = b(ak)
	al = *I(p.Add(a, v(u(l2))+4))
	N = al + 1
	*I(p.Add(a, v(u(l2))+4)) = N
	O = N
i:
	t = j(*I(p.Add(a, v(u(l0))+36)))
	am = *I(p.Add(a, u(l2)))
	o = am + O
	an = m.G0
	q = an - 16
	m.G0 = q
	if -1 < t {
		d = t
		e = o
		goto k
	}
	ao = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ao)
	d = 0 - t
	e = o + 1
k:
	P = Fn65655(m, q+15, d)
	a = m.M
	f = e + P
	if P&1 != 0 {
		goto l
	}
	r = f
	U = d
m:
	if u(r) <= u(e) {
		goto n
	}
	R = r
	w = U
o:
	s = R + -2
	V = 100
	W = base.I64_div_u_s(w, V)
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(aq)
	if u(e) < u(s) {
		R = s
		w = W
		goto o
	}
n:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
	m.G0 = q + 16
	as = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = f - as
h:
	return
c:
	y = *I(p.Add(a, v(u(c))+84))
	if y == 0 {
		goto d
	}
	z = y + (g-k)<<3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = Z + 16
	C = 0
	l = z
	goto e
g:
	return
l:
	Q = f + -1
	S = 10
	T = base.I64_div_u_s(d, S)
	ap = base.I32_wrap_i64(d-T*S) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ap)
	r = Q
	U = T
	goto m
}
func Fn23449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, q, r, g, d, h, s, t, w, c, x, e, y, z, A, b i
	var B, C, D, j, E, F, k, l, f, G, H, J, n, K i
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q == 0 {
		goto b
	}
	r = m.G1
	g = 0
	d = g
	h = g
c:
	s = *I(p.Add(a, v(u(l0))+36))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(x-e) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = e + 8
	b = e
e:
	if b != 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 0
g:
	j = h + 1
	E = *I(p.Add(a, v(u(l0))+40))
	if u(j) < u(E) {
		d = d + 4
		h = j
		goto c
	}
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if F == 0 {
		goto h
	}
	k = 0
	l = k
	f = k
i:
	G = *I(p.Add(a, v(u(l0))+128))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+f)), 0, 4)))
	Fn23449(m, H, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = l + 1
	K = *I(p.Add(a, v(u(l0))+132))
	if u(n) < u(K) {
		l = n
		f = f + 4
		goto i
	}
h:
	return
d:
	y = Fn52150(m, c, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto e
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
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
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t + 24
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = D + 1
	goto g
}
func Fn23562(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, E, c, F, G, H, J, q, r, s, e, j, t, k, f, w i
	var l, x, y, z, g i
	var n, A, C, o d
	h = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(h)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if H == 0 {
		goto e
	}
	g = 1
a:
	m.G0 = c + 16
	return g
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = q + 1
	*I(p.Add(a, v(u(c))+12)) = r
	if r == 0 {
		g = h
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = 4
	j = 0
f:
	t = e + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+e)), 0, 4)))
	if k != 0 {
		goto g
	}
	z = t
h:
	if j != q {
		e = z
		j = j + 1
		goto f
	}
	g = 0
	goto a
d:
	return 0
g:
	f = s + 12 + e
	w = k
i:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
	A = base.F64_mul(l1, n)
	if base.F64_le(A, d(-3.141592653589793)) != 0 {
		l = l2
		o = n
		goto b
	}
	if base.F64_gt(A, d(3.141592653589793)) != 0 {
		l = l2
		o = n
		goto b
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_mul(l1, C)), d(1.5707963267948966)) == 0 {
		goto j
	}
	l = l3
	o = C
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = o
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(x)
	g = x
	goto a
c:
	z = k<<4 + t
	goto h
j:
	y = w + -1
	if y != 0 {
		f = f + 16
		w = y
		goto i
	}
	goto c
	goto c
}
func Fn23937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, h, c, A, l, C, D, d, e, n, q, E, f, o, k, r i
	var s, F, G, H, t, w, J, x, K, L, y, g, N, O, P, Q i
	var R, T, U, V, W i
	var X j
	z = m.G0
	h = z - 16
	m.G0 = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = *I(p.Add(a, v(u(c))+12))
	if u(A-l) < 400 {
		goto c
	}
	*I(p.Add(a, v(u(c))+12)) = l + 400
	d = l
d:
	if d == 0 {
		goto b
	}
	e = 0
e:
	n = d + e
	if e == 192 {
		goto f
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(q)
	if q != 0 {
		e = e + 1
		goto e
	}
g:
	f = 0
	o = -10 - e
h:
	k = n + f
	if f == 192 {
		goto i
	}
	r = 1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 1))) = b(s)
	if s != 0 {
		f = f + r
		o = o + -1
		goto h
	}
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+2)), 0, 4))) = G
	H = *I(p.Add(a, v(u(l0))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+6)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = d
	*I(p.Add(a, v(u(c))+192)) = 0 - o
	*I(p.Add(a, v(u(c))+188)) = d
	t = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = t
	w = d + t + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = w
	J = Fn9478(m, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = J
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-48)), 0, 4)))
	y = x + L
	g = Fn11138(m, h+4, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, y, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto k
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < V {
		goto b
	}
	W = *I(p.Add(a, u(g)))
	Fn9058(m, W)
	a = m.M
b:
	m.G0 = h + 16
	return base.B2i32(d == 0)
c:
	C = Fn52150(m, c+8, 400)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = C
		goto d
	}
a:
	return 0
f:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(E)
	goto g
i:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+1)), 0, 1))) = b(F)
	goto j
k:
	R = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < T {
		goto l
	}
	U = *I(p.Add(a, u(g)))
	Fn9058(m, U)
	a = m.M
l:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn24061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, e, f, g, h, l, n, y, z, c, d, o, q, r j
	var A, C, D, E, F, s, G, t, H, w, K, L, N, O, P, Q i
	_, _, _, _, _ = D, L, N, O, P
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8)))
	b = x + base.I64_extend_i32_u(l1)
	*J(p.Add(a, v(u(l0))+664)) = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 8)))
	if v(b) < v(e) {
		goto c
	}
	f = b
d:
	*J(p.Add(a, v(u(l0))+672)) = f
	A = i(*B(p.Add(a, u(l0))))
	if A != 1 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 1976, 8)))
	if v(b) <= v(g) {
		goto e
	}
	D = Fn24062(m, l0, 4082, g, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
e:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 1))))
	if F&1 == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1988, 1))))
	if G != 1 {
		goto a
	}
	h = *J(p.Add(a, v(u(l0))+672))
	l = *J(p.Add(a, v(u(l0))+680))
	if v(h) <= v(l) {
		goto a
	}
	n = j(*U(p.Add(a, v(u(s))+1984)))
	y = base.I64_div_u_s(h, n)
	t = 17707080
	H = i(*B(p.Add(a, base.MemoryEA(m, 17707080, 0, 1))))
	if H&15 != 0 {
		goto f
	}
	w = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if K == w {
		goto g
	}
f:
	L = Fn9547(m, t, 0)
	a = m.M
g:
	N = 0
	z = *J(p.Add(a, base.MemoryEA(m, 0, 17704328, 8)))
	c = (y + 1) * n
	d = z + (c - l)
	*J(p.Add(a, k[12])) = d
	o = *J(p.Add(a, base.MemoryEA(m, 0, 17707112, 8)))
	O = Fn9550(m, 17707080)
	a = m.M
	*J(p.Add(a, v(u(l0))+680)) = c
	q = *J(p.Add(a, v(u(l0))+672))
	if v(c) < v(q) {
		goto h
	}
	r = c
i:
	*J(p.Add(a, v(u(l0))+672)) = r
	if v(d) <= v(o) {
		goto a
	}
	P = Fn24062(m, l0, 4081, o, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	return
c:
	f = e
	goto d
b:
	return
h:
	r = q
	goto i
}
func Fn25533(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var f, k, l, n, o, q, r, s, t, w, x, y, z, A, g, C i
	var D, E, c, d, h, e, F, G, j, H i
	_, _, _, _, _, _, _ = l, o, r, t, x, z, C
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	k = *I(p.Add(a, v(u(l1))+4))
	if l0&2 == 0 {
		goto b
	}
	l = Fn7953(m, l1, 1517421, 14)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	if l0&17179869184 == 0 {
		goto c
	}
	o = Fn7953(m, l1, 1509851, 14)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	if l0&1 == 0 {
		goto d
	}
	r = Fn7953(m, l1, 1512272, 9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	if l0&8 == 0 {
		goto e
	}
	t = Fn7953(m, l1, 1511858, 17)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	if l0&16 == 0 {
		goto f
	}
	x = Fn7953(m, l1, 1511876, 15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	if l0&131072 == 0 {
		goto g
	}
	z = Fn7953(m, l1, 1511839, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	if f < 0 {
		goto h
	}
	g = f
i:
	if l0&32 == 0 {
		goto j
	}
	C = Fn7953(m, l1, 1512446, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	E = *I(p.Add(a, v(u(l1))+4))
	c = i(*S(p.Add(a, v(u(l1))+11)))
	if c < 0 {
		goto k
	}
	d = c
l:
	if u(d) <= u(g) {
		goto m
	}
	h = -1
	e = d + h
	if h < c {
		goto n
	}
	*I(p.Add(a, v(u(l1))+4)) = e
	F = *I(p.Add(a, u(l1)))
	j = F
o:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+e)), 0, 1))) = b(H)
m:
	return
a:
	return
h:
	g = k
	goto i
k:
	d = E
	goto l
n:
	G = e & 127
	*B(p.Add(a, v(u(l1))+11)) = b(G)
	j = l1
	goto o
}
func Fn25705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, k, f, g, c, L, N, t, w, O, P, Q, d, x, R i
	var S, T, l, y, z, U, A, V, n, o, W, X, C, Y, q, Z i
	var aa, ab, ac, D, ad, ae, af, ag, ah, r, E, e, ai, aj, F, ak i
	var al, am, h, s i
	var G, H j
	K = m.G0
	b = K - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	k = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	G = 32
	H = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(G)%64) | H
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(k))) = base.I64_extend_i32_u(c)<<(uint(G)%64) | H
	if c == g {
		goto b
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = 2
	w = L + N<<(uint(t)%32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(c)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c&255<<(uint(t)%32))), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 109, 1))))
	if Q != 1 {
		l = c
		goto a
	}
	d = c + 1
f:
	if g == d {
		goto g
	}
	x = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(d)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+d&255<<2)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 109, 1))))
	if T != x {
		goto h
	}
	d = d + x
	goto f
i:
	y = 0
	z = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, v(u(b))+28))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if z == A {
		s = y
		goto c
	}
	V = *I(p.Add(a, v(u(b))+12))
	n = z
	o = V
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	C = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<(uint(C)%32)+i(u(n)>>6)&67108860)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Y+n&255<<(uint(C)%32))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	if ab != 1 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 100, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, D, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af == 0 {
		goto e
	}
	s = 1
c:
	m.G0 = b + 32
	return s
b:
	goto i
a:
	*I(p.Add(a, v(u(k))+4)) = l
	goto b
h:
	l = d + 0
	goto a
g:
	l = g
	goto a
k:
	s = y
	goto c
e:
	ah = *I(p.Add(a, v(u(b))+16))
	r = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, v(u(b))+24))
	e = ah + 1
l:
	if E == e {
		h = E
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	F = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<(uint(F)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+e&255<<(uint(F)%32))), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 109, 1))))
	if am != 0 {
		e = e + 1
		goto l
	}
	h = e + 0
m:
	*I(p.Add(a, v(u(b))+16)) = h
	if h != A {
		n = h
		o = r
		goto j
	}
	goto k
d:
	return 0
}
func Fn25776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, l, x, c, y, n, z, o, A, h, O, B, k, d, C, e j
	var D, f, g, q, r, E, s, F j
	var b, P, Q, R, S, t, G, H, w, T, K, L, V, W, X, Y i
	N = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	l = N
d:
	b = base.I32_wrap_i64(l) + -1
	if b < 0 {
		goto a
	}
	P = Fn25775(m, l1, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	x = -1
	c = j(1) << (uint(base.I64_extend_i32_u(b)) % 64)
	if b == 64 {
		goto e
	}
	y = c + x
f:
	n = y | c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	S = *I(p.Add(a, v(u(l0))+4))
	z = 0
	o = z
	A = z
	h = c
g:
	t = S + base.I32_wrap_i64(base.I64_ctz(h))<<6
	O = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	B = O | A
	G = *I(p.Add(a, u(t)))
	H = *I(p.Add(a, v(u(t))+4))
	if G == H {
		q = o
		r = B
		goto h
	}
	k = o
	d = B
	w = G
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = R + T<<4
	C = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if C&c != C {
		f = k
		g = d
		goto c
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	if e&n != 0 {
		f = k
		g = d
		goto c
	}
	D = e | k
	if e&d != 0 {
		f = D
		g = d
		goto c
	}
	f = D
	g = e&(0-e) | d
c:
	L = w + 4
	if L != H {
		k = f
		d = g
		w = L
		goto i
	}
	q = f
	r = g
h:
	E = (h + -1) & h
	if base.B2i32(E == 0) == 0 {
		o = q
		A = r
		h = E
		goto g
	}
	s = r & (n ^ -1)
	F = q | s
	V = Fn25811(m, l0, b, c, F, s, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto a
	}
	X = Fn25812(m, l0, b, c, F, s, n, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		l = l + -1
		goto d
	}
a:
	return i(u(b^-1) >> 31)
b:
	return 0
e:
	y = x
	goto f
}
func Fn26073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, w, x, y, z, A, B, C, g, D, b, c, h i
	var k, l, E, d, e, n, o, f, F i
	var G j
	_ = z
	q = m.G0
	r = Fn25991(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = r
	t = Fn25991(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	*I(p.Add(a, v(u(l0))+8)) = t
	x = Fn19156(m, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
	*J(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, v(u(l0))+24)) = l1
	*I(p.Add(a, v(u(l0))+20)) = l2
	*I(p.Add(a, v(u(l0))+16)) = x
	z = Fn26074(m, l0+40, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		goto d
	}
	D = *I(p.Add(a, u(l0)))
	b = 0
	c = D
	h = g << 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = b
	k = h + -4
	if k != 0 {
		b = b + 1
		c = c + 4
		h = k
		goto e
	}
d:
	l = *I(p.Add(a, v(u(l0))+12))
	if l == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(l0))+8))
	d = 0
	e = E
	n = l << 2
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	o = n + -4
	if o != 0 {
		d = d + 1
		e = e + 4
		n = o
		goto g
	}
f:
	f = *I(p.Add(a, v(u(l0))+20))
	if f < 1 {
		goto b
	}
	if f == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+16))
	base.MemoryFill(m, F, i(0), f)
b:
	return l0
a:
	return 0
c:
	B = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if C == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
h:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn26173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, k, l, n, o, q, c, r, g, s, t, w, x, e, y i
	var f, z, A, C, d, D, E, F, G, H, K, L i
	_ = t
	h = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = m.G1
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16850(m, 20, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(g)
	*I(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*J(p.Add(a, u(c))) = 0
d:
	s = *I(p.Add(a, v(u(l0))+12))
	t = Fn28106(m, s, l2, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(y-f) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(e))+4)) = f + 8
	d = f
f:
	if d != 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 0
h:
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
b:
	return
a:
	return
e:
	z = Fn52150(m, e, 8)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		d = z
		goto f
	}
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
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(l3))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, v(u(l3))+8)) = F + 1
	goto h
}
func Fn26199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, e, C, D, E, d, o, F, G, H, K, q, L, N, O i
	var P, r, s, f, g, t, h, w, k, l, Q, b, c i
	var R, n, S, x, y j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	A = *I(p.Add(a, v(u(l0))+168))
	e = *I(p.Add(a, v(u(l0))+120))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	R = m.T0[D].(func(*base.Module, i) j)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = 160
	o = 0
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8964, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 4)))
	if K == 3 {
		b = d
		c = o
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+120))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	if L != 1 {
		goto c
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 307, 1))))
	if N != 1 {
		b = d
		c = o
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+284))
	b = 0
	c = O
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	return b
b:
	return 0
c:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	if P != 0 {
		goto d
	}
	n = R
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
	r = 0
	s = z + -1
	if s < r {
		b = d
		c = r
		goto a
	}
	S = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 107, 1))))
	x = n ^ S<<63
	f = s
	g = 0
f:
	t = f + g
	h = i(u(t) >> 1)
	w = A + h<<4
	y = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if x <= y {
		goto g
	}
	k = f
	l = h + 1
h:
	if l <= k {
		f = k
		g = l
		goto f
	}
i:
	b = d
	c = 0
	goto a
d:
	n = j(-9223372036854775807 - 1)
	goto e
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	b = 0
	c = Q
	goto a
g:
	if y <= x {
		goto j
	}
	if u(t) < 2 {
		goto i
	}
	k = h + -1
	l = g
	goto h
}
func Fn26229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, s, f, t, w, x, y, z, A i
	var C, D, g, E, F, h, G, e i
	var H j
	d = 0
	k = m.G0
	c = k - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = Fn9478(m, l1)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = n
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	o = Fn52246(m, l0, 1498852, 1, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28782(m, c+8, c+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn11009(m, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9478(m, f)
	a = m.M
	x = Fn52246(m, l0, f, w, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn52246(m, l0, 1498852, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(c))+24)))
	if F != 1 {
		goto b
	}
	h = 0
	*I(p.Add(a, v(u(c))+20)) = h
	*B(p.Add(a, v(u(c))+24)) = b(h)
	G = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, G)
	a = m.M
b:
	m.G0 = c + 48
	e = 0
	return r + base.B2i32(o != e) + base.B2i32(x != e) + base.B2i32(z != e)
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if D != 1 {
		goto c
	}
	g = 0
	*I(p.Add(a, v(u(c))+20)) = g
	*B(p.Add(a, v(u(c))+24)) = b(g)
	E = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, E)
	a = m.M
c:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
}
func Fn26515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, g, w, x, y, z, A, C, D, E i
	var F, G, e, h, f, H, c, K, L, N, O, P, Q, R, S, T i
	var U, k, d i
	var l j
	n = m.G0
	b = n - 32
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 1))))
	if o != 1 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+156))
	if q != 0 {
		goto c
	}
	r = Fn26535(m, l0, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	m.G0 = b + 32
	return d
c:
	t = *I(p.Add(a, v(u(l0))+524))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+524))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	Fn22033(m, b+30, C, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if E != 1 {
		goto d
	}
	F = Fn26535(m, l0, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
d:
	e = 0
	h = *I(p.Add(a, v(u(l0))+144))
	if h == e {
		d = e
		goto b
	}
	f = h
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 3 {
		goto h
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
	if P != 1 {
		goto f
	}
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if Q&12 == 0 {
		goto f
	}
	l = *J(p.Add(a, v(u(l0))+364))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 228, 4)))
	*J(p.Add(a, v(u(b))+8)) = l
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, c, l1, b+8, l0+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
f:
	k = *I(p.Add(a, u(f)))
	if k != 0 {
		f = k
		goto g
	}
	d = e
	goto b
a:
	return 0
e:
	d = 1
	goto b
}
func Fn26565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, k, c, w, x, y, z, A, B, C, D, E, F, G i
	var l, d, n, e, o, f, H, K, q, r, g i
	var h j
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 4)))
	if t == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+344))
	if k == 0 {
		goto d
	}
	c = k
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if w == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 4)))
	if x != 1 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if y == 0 {
		goto a
	}
	z = Fn25185(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1 + 6936
	*I(p.Add(a, v(u(b))+40)) = l1
	B = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(b))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = c
	C = *I(p.Add(a, v(u(c))+144))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(b))+32)) = D
	E = Fn25186(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(l0))+568)) = G
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if l != 0 {
		c = l
		goto f
	}
d:
	d = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if n == d {
		g = d
		goto c
	}
	e = n
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if o == 0 {
		goto h
	}
	f = o
i:
	H = Fn26565(m, f, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	if q != 0 {
		f = q
		goto i
	}
h:
	r = *I(p.Add(a, u(e)))
	if r == 0 {
		g = d
		goto c
	}
	e = r
	goto g
c:
	m.G0 = b + 48
	return g
e:
	g = 1
	goto c
b:
	return 0
}
func Fn26683(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, s, c, n, t, w, x, y, z, l, A, C, D, d, o, E i
	var e, F, G, K, g i
	var q, r j
	f = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	if n == f {
		g = f
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if t == 0 {
		goto d
	}
	w = Fn26676(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		g = f
		goto a
	}
	Fn26680(m, c+24, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, v(u(c))+16)) = q
	*J(p.Add(a, v(u(c))+8)) = q
	Fn26681(m, l0, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	g = 1
a:
	m.G0 = c + 32
	return g
d:
	l = *I(p.Add(a, v(u(l0))+228))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 9076, 4)))
	if A != 2 {
		g = f
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9080, 1))))
	if C != 1 {
		g = f
		goto a
	}
	Fn26679(m, c+24, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l))+v(k[13])))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if E == 0 {
		goto e
	}
	if o != 3 {
		goto f
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	*B(p.Add(a, v(u(l))+v(k[14]))) = b(e)
f:
	F = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(c))) = F
	Fn52178(m, 3889, 0, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
b:
	return 0
e:
	if o == 3 {
		g = f
		goto a
	}
	Fn26682(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn26740(m *base.Module, l0 int32) {
	a := m.M
	var C, D, E, n, c, o, d, e, f, q, r, F, G, g, H, s i
	var J, K, h, t, L, N, O, P, w, j, Q, R, x, S, b, T i
	var k, U, y, l, z, V, W, A i
	_ = T
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if E == 0 {
		goto e
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if n == 0 {
		goto a
	}
	c = 0
	o = n
	d = c
	e = c
	f = c
f:
	q = *I(p.Add(a, v(u(l0))+12))
	if q == 0 {
		goto g
	}
	g = q + f*88
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if s == 0 {
		h = o
		goto h
	}
	Fn26741(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+68))
	h = K
h:
	t = f + 1
	if u(t) < u(h) {
		o = h
		d = d + 136
		e = e + 4
		f = t
		goto f
	}
a:
	return
e:
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1024, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 97, 1))))
	if O != 1 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 344, 4)))
	if w == 0 {
		goto i
	}
	j = w
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	Fn26741(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 212, 4)))
	if x != 0 {
		j = x
		goto j
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = *I(p.Add(a, v(u(l0))+32))
	T = base.B2i32(b < 0)
	if b < 0 {
		goto k
	}
	k = b
l:
	if k == 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+36))
	if b < 0 {
		goto m
	}
	y = l0 + 36
n:
	l = y
	z = k << 3
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn26741(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	A = z + -8
	if A != 0 {
		l = l + 8
		z = A
		goto o
	}
	goto a
g:
	r = *I(p.Add(a, v(u(l0))+8))
	if r != 0 {
		g = r + d
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+e)), 0, 4)))
	g = G
	goto d
b:
	return
k:
	k = S
	goto l
m:
	y = U
	goto n
}
func Fn26976(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, e, J, r, b, s, t, f, w, ad, ae, K, L, N, O, g i
	var h, af, ag, ah, P, x, y, z, Q, R, S, j, T, A, U, C i
	var d, D, E, F, ai, aj, V, W, X, l, n, ak, al, am, Y, an i
	var Z, c, ao, ap, aq, G, o, aa, H, ab, q i
	ac = m.G0
	e = ac - 16
	m.G0 = e
	J = i(*B(p.Add(a, base.MemoryEA(m, 1409258, 0, 1))))
	if J == 0 {
		O = l0
		goto e
	}
	r = 1409259
	b = l0
	s = 2
	t = J
f:
	f = t & 255
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if w == 0 {
		g = b
		h = f
		goto c
	}
	if s == 0 {
		g = b
		h = f
		goto c
	}
	if t&255 == w {
		goto g
	}
	ad = Fn9245(m, f)
	a = m.M
	ae = Fn9245(m, w)
	a = m.M
	if ad != ae {
		g = b
		h = f
		goto c
	}
g:
	K = 1
	L = b + K
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if N != 0 {
		r = r + K
		b = L
		s = s + -1
		t = N
		goto f
	}
	O = L
e:
	g = O
	h = 0
c:
	af = Fn9245(m, h)
	a = m.M
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ah = Fn9245(m, ag)
	a = m.M
	if af-ah == 0 {
		goto h
	}
	P = 0
	x = P
	y = P
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 10818416, 4)))
	Q = 1
	if Q < z {
		goto j
	}
	R = Q
k:
	S = R
	j = y*24 + 14892684
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	A = 0
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if U == A {
		l = T
		n = A
		goto d
	}
	C = l0 + 1
	d = T
	D = U
m:
	E = D & 255
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if F != 0 {
		goto n
	}
	l = d
	n = E
d:
	ak = Fn9245(m, n)
	a = m.M
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	am = Fn9245(m, al)
	a = m.M
	if ak-am == 0 {
		goto o
	}
	Y = S + -1
	if Y == 0 {
		goto p
	}
	S = Y
	j = j + 24
	goto l
b:
	m.G0 = e + 16
	return q
a:
	q = -1
	goto b
h:
	c = Fn9461(m, l0+3, e+12, 10)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto q
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if aq != 0 {
		goto a
	}
	if u(c+-1) < 93 {
		q = c
		goto b
	}
	G = 0
	o = -40
r:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[15]))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[16]))), 0, 4)))
	if c < H {
		goto s
	}
	if c < aa+H {
		goto t
	}
s:
	ab = o + 4
	if ab != 0 {
		G = aa + G
		o = ab
		goto r
	}
	goto a
j:
	R = z
	goto k
p:
	Z = x + 1
	if Z != 10 {
		x = Z
		y = z + y
		goto i
	}
	goto a
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	q = an
	goto b
u:
	l = W
	n = A
	goto d
n:
	if D&255 == F {
		goto v
	}
	ai = Fn9245(m, E)
	a = m.M
	aj = Fn9245(m, F)
	a = m.M
	if ai != aj {
		l = d
		n = E
		goto d
	}
v:
	V = 1
	W = d + V
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if X != 0 {
		C = C + V
		d = W
		D = X
		goto m
	}
	goto u
q:
	return 0
t:
	if -1 < G+c-H {
		q = c
		goto b
	}
	goto a
	goto a
}
func Fn27174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, j, l, n, o, q, r, s, t, c, w, x, y i
	var z, A, B, C, D, E, F, d, G, H, J, K, L, N, O, P i
	var Q, R, e, S, T, U, V, W, X, Y, Z, aa, ab i
	Fn27176(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, b, h, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if -1 < q {
		goto b
	}
	s = *I(p.Add(a, u(l3)))
	t = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = t
	*I(p.Add(a, u(l4))) = s
	c = *I(p.Add(a, k[17]))
	w = *I(p.Add(a, u(l3)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i) i)(m, c, x, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if -1 < C {
		goto b
	}
	E = *I(p.Add(a, u(l2)))
	F = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = F
	*I(p.Add(a, u(l3))) = E
	d = *I(p.Add(a, k[17]))
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, d, H, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if -1 < O {
		goto b
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = R
	*I(p.Add(a, u(l2))) = Q
	e = *I(p.Add(a, k[17]))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, e, T, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if -1 < Y {
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ab
	*I(p.Add(a, u(l1))) = aa
b:
	return
a:
	return
}
func Fn27345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, j, d, e, r, s, t, w, f, x, y, z, g i
	var A, C, h, D, E, F, k, G, H, J, l, K, L, N, O, P i
	var c i
	n = m.G0
	b = n - 400
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 4))) = 0
	*I(p.Add(a, v(u(l1))+544)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10282684
	o = Fn23974(m, l0, l1, 2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	c = 3
b:
	m.G0 = b + 400
	return c
d:
	j = *I(p.Add(a, v(u(l1))+100))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(d))+188))
	base.MemoryCopy(m, b, r, e)
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 4)))
	Fn23900(m, l0, b, e, b, b+s+1, 0, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+100))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Fn14698(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 576, 4)))
	g = m.T0[z].(func(*base.Module, i, i) i)(m, f, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+100))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if g == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4)))
	m.T0[E].(func(*base.Module, i, i, i))(m, h, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 131 {
		goto c
	}
	k = 1
	G = *I(p.Add(a, v(u(l1))+100))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 1))))
	if J&k != 0 {
		goto g
	}
	l = 2
h:
	c = l
	goto b
a:
	return 0
c:
	c = 2
	goto b
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 193, 1))))
	if L&16 == 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	O = Fn46964(m, N, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
i:
	c = 0
	goto b
g:
	l = k
	goto h
}
func Fn27512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, k, l, n, o, d, q, r, s, t, w, e, x, y i
	var z, A, B, C, D, E, F, G, H, K, L, f, g i
	var N, O, P, Q, R j
	b = m.G0
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if h < 0 {
		goto b
	}
	N = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = N
	c = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = k
c:
	d = l0 + 12
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if q < 0 {
		goto d
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = O
	f = 20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = r
e:
	e = l0 + 24
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if x < 0 {
		goto f
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	g = 32
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = y
	return l0
b:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
g:
	return 0
h:
	return l0
a:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto g
d:
	s = *I(p.Add(a, v(u(l1))+12))
	t = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, d, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	z = *I(p.Add(a, v(u(l1))+24))
	A = *I(p.Add(a, v(u(l1))+28))
	Fn7948(m, e, z, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto h
	}
	C = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn27774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, q, D, E, F, G, H, K, L, N, O, P, e, f, c i
	var r, g, Q, s, R, t, w, S, h, T, V, l, n, d, x, o i
	var W, y, X, z, A, Y i
	var Z j
	C = m.G0
	b = C - 32
	m.G0 = b
	q = Fn27755(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if Z == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if E != 1 {
		goto i
	}
	h = 471190
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	l = 3645
	n = 0
	d = -40
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 4)))
	if l < o {
		goto d
	}
	if x+o <= l {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	y = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(l-o)<<(uint(y)%32)+n<<(uint(y)%32))), 0, 4)))
	A = X
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 845127
	*I(p.Add(a, u(b))) = h
	Fn25222(m, l1, 1, 3645, A, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return q
b:
	return 0
i:
	F = *I(p.Add(a, v(u(l2))+8))
	if u(F+-2) < 3 {
		goto l
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1680, 1))))
	if G == 1 {
		goto m
	}
	h = 480862
	goto c
e:
	h = 777784
	goto c
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 52, 4)))
	e = 3647
	f = 0
	c = -40
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	if e < g {
		goto g
	}
	if r+g <= e {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	s = 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+(e-g)<<(uint(s)%32)+f<<(uint(s)%32))), 0, 4)))
	w = R
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 845127
	*I(p.Add(a, v(u(b))+16)) = 879036
	Fn25222(m, l1, 1, 3647, w, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
p:
	N = *I(p.Add(a, v(u(l1))+1652))
	if N != 2 {
		goto a
	}
	goto f
l:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17710032, 4)))
	if K == 1 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17710044, 4)))
	if L == 2 {
		goto f
	}
	goto a
m:
	H = *I(p.Add(a, v(u(l1))+1640))
	if H != 1 {
		goto p
	}
	goto e
q:
	w = 433701
	goto o
g:
	t = c + 4
	if t != 0 {
		f = r + f
		c = t
		goto n
	}
	goto q
h:
	A = 433701
	goto k
d:
	z = d + 4
	if z != 0 {
		n = x + n
		d = z
		goto j
	}
	goto h
	goto h
}
func Fn27999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, c, f, g, q, r, d, s, h, t, w, x, y, z, A i
	var C, D, E, k, F, e, G, l, H i
	var J j
	n = 0
	o = m.G0
	c = o - 752
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))) = b(n)
	f = 193
	*I(p.Add(a, v(u(c))+536)) = f
	*I(p.Add(a, v(u(c))+532)) = 15078284
	*I(p.Add(a, v(u(c))+528)) = f
	*I(p.Add(a, v(u(c))+524)) = c + 544
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	d = m.T0[r].(func(*base.Module, i, i) i)(m, g, c+524)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		e = 1
		goto b
	}
	h = Fn28376(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = h
	if h != 0 {
		e = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	z = Fn25226(m, c+8, 512, w, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+520)) = z
	*I(p.Add(a, u(c))) = c + 8
	Fn52178(m, 1298, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 1
b:
	G = i(*B(p.Add(a, v(u(c))+540)))
	if G != 1 {
		goto c
	}
	l = 0
	*I(p.Add(a, v(u(c))+536)) = l
	*B(p.Add(a, v(u(c))+540)) = b(l)
	H = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, H)
	a = m.M
c:
	m.G0 = c + 752
	return e
a:
	D = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))))
	if E != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+536)) = k
	*B(p.Add(a, v(u(c))+540)) = b(k)
	F = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, F)
	a = m.M
d:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	return 0
}
func Fn28091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, r, s, f, t, w, x, c, y, g, d, z, A, C i
	var D, E, F, j, G, J, K, L, k, N, O, P, Q, R, S, T i
	var l, U, V, e, W, X i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(n)
	o = i(*H(p.Add(a, v(u(l1))+104)))
	q = o + 1
	*H(p.Add(a, v(u(l0))+16)) = h(q)
	r = *I(p.Add(a, v(u(l1))+12))
	s = *I(p.Add(a, v(u(l1))+24))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r - f
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = t - f
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 164, 4)))
	c = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*H(p.Add(a, v(u(l0))+18)) = h(g)
	*H(p.Add(a, v(u(l0))+14)) = h(c)
	*H(p.Add(a, v(u(l0))+12)) = h(c)
	d = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if z == g {
		goto c
	}
	A = c + 1
	*H(p.Add(a, v(u(l0))+14)) = h(A)
c:
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 168, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 252 {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 172, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 15 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 168, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 255 {
		goto d
	}
b:
	R = i(*H(p.Add(a, v(u(l0))+14)))
	S = R + 2
	*H(p.Add(a, v(u(l0))+14)) = h(S)
d:
	Fn28090(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 160, 4)))
	e = m.T0[V].(func(*base.Module, i) i)(m, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		*B(p.Add(a, v(u(l0))+20)) = b(e)
		X = (base.B2i32(17 < u(e)) | i(base.Ui32(i(98301))>>(uint(e&262143)%32))) & 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(X)
		return
	}
a:
	return
}
func Fn28349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, r, s, f, c, t, w, x, y, z, A, B, d, g i
	var e, C, D, E, F, G, H, J, K, L, N, O, P, Q, h, R i
	var S, T, l i
	var V, n, W j
	_ = R
	o = m.G0
	b = o - 96
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if q != 3 {
		goto c
	}
	r = Fn28348(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(l1))+24))
	c = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	x = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, v(u(l1))+16))
	z = *I(p.Add(a, v(u(l1))+20))
	if c&3 == 0 {
		goto f
	}
	d = 0
d:
	g = -1
	e = c + g
	C = base.I32_div_s(e, i(4))
	D = base.I32_div_s(e, i(-100))
	E = base.I32_div_s(e, i(400))
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(t<<2+d*48+i(k[18]))), 0, 4))))
	n = 60
	W = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i, i, j))(m, l0, b+8, (((base.I64_extend_i32_s(c*365+C+D+E+-719527)+base.I64_extend_i32_s(w+g)+V)*24+base.I64_extend_i32_s(x))*n+base.I64_extend_i32_s(y))*n+base.I64_extend_i32_s(z)-W)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = f
	J = *I(p.Add(a, v(u(b))+8))
	if 9999 < u(J) {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+12))
	if 12 < u(K) {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+16))
	if 31 < u(L) {
		goto a
	}
	N = *I(p.Add(a, v(u(b))+24))
	if 59 < u(N) {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+28))
	if 59 < u(O) {
		goto a
	}
	if 999999 < u(f) {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if Q == 2 {
		goto g
	}
	h = 23
h:
	if u(P) <= u(h) {
		goto i
	}
a:
	R = Fn65685(m, b+8, b+48, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*I(p.Add(a, u(b))) = 312805
	*I(p.Add(a, v(u(b))+4)) = b + 48
	Fn52178(m, 1292, 0, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
e:
	l = 1
j:
	m.G0 = b + 96
	return l
c:
	l = 0
	goto j
b:
	return 0
f:
	A = base.I32_rem_s(c, i(100))
	if A != 0 {
		d = 1
		goto d
	}
	B = base.I32_rem_s(c, i(400))
	d = base.B2i32(B == 0)
	goto d
i:
	base.MemoryCopy(m, l1, b+8, i(40))
	goto c
g:
	h = 838
	goto h
}
func Fn28517(m *base.Module, l0 int32) {
	a := m.M
	var h, b, k, l, e, n, f, o, q, g, r, s, c, t, d, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, N i
	var O, P j
	_, _, _, _, _ = k, q, y, G, N
	h = m.G0
	b = h - 32
	m.G0 = b
	k = Fn28510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 122
	*I(p.Add(a, v(u(b))+24)) = 515514
	*I(p.Add(a, v(u(b))+20)) = 18365852
	e = 18365852
	n = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if n&15 != 0 {
		goto e
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto f
	}
e:
	q = Fn9547(m, e, 0)
	a = m.M
f:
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
		goto c
	}
	if d == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if x != l0 {
		goto d
	}
	y = Fn28512(m, 18365904, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
d:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < J {
		goto g
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
g:
	N = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 32
	return
a:
	return
b:
	F = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn12971(m, b+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
c:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
}
func Fn28841(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, b, q, r, s, f, t, w, x, y, d i
	var z, A, B, C, D, E, F, G, e i
	var g, H, K j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		d = l0
		goto a
	}
	if n == 7 {
		e = l0
		goto c
	}
	b = Fn52206(m, 24, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10836944
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = g
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = s
	f = b + 8
	t = Fn28843(m, b, 0, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if t != 0 {
		goto h
	}
	e = b
c:
	m.G0 = c + 16
	return e
d:
	e = 0
	goto c
f:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
a:
	z = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
i:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
b:
	return 0
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		d = l0
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	Fn12948(m, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		d = l0
		goto a
	}
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	d = 0
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	Fn12948(m, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn9058(m, b)
	a = m.M
	goto d
}
func Fn28959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, d, g, h, t, w, l, n, x, y, e, f, z, A i
	var C, D, E, o, F, G, H, J, K, q, L, N, O i
	var P j
	_ = A
	r = m.G0
	c = r - 48
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = s + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	g = 10838892
	h = 16046
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if d == t {
		e = g
		f = h
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 5 < u(l) {
		e = g
		f = h
		goto a
	}
	n = l << 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 10839152, 4)))
	y = *I(p.Add(a, v(u(n))+v(k[19])))
	e = x
	f = y
a:
	*I(p.Add(a, v(u(c))+40)) = e
	*I(p.Add(a, v(u(c))+36)) = f
	z = 0
	*B(p.Add(a, v(u(c))+27)) = b(z)
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = c + 44
	*I(p.Add(a, v(u(c))+12)) = c + 28
	*I(p.Add(a, v(u(c))+8)) = c + 27
	A = Fn28960(m, l1, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	J = i(*B(p.Add(a, v(u(c))+27)))
	K = *I(p.Add(a, v(u(c))+40))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if q == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(c))+28))
	m.T0[q].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	m.G0 = c + 48
	return J & 1
c:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if o == 0 {
		goto f
	}
	F = *I(p.Add(a, v(u(c))+28))
	m.T0[o].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, A, C, k, D, E, F, l, G, H, n, d, c, o, q i
	var e, K, L, N, O, f, g, r, s, P, Q, R, S, h, T, t i
	var V, W i
	var w, x j
	_, _ = E, W
	y = 109293
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(y))
	z = 330
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(z))
	A = 1
	base.AtomicStore32_8(m, l0, i(137), A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if C&15 != 0 {
		goto b
	}
	k = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if D == k {
		goto c
	}
b:
	E = Fn9547(m, l0, 0)
	a = m.M
c:
	F = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(F))
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(l))
	base.AtomicStore32_8(m, l0, i(137), l)
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+112)) = 330
	*I(p.Add(a, v(u(l0))+124)) = 109293
	H = *I(p.Add(a, v(u(l0))+84))
	n = *I(p.Add(a, v(u(l0))+80))
	if H == n {
		goto d
	}
	d = l0 + 80
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = 0
	o = n
e:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 8)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i, i) i)(m, q, base.I32_wrap_i64(x), base.I32_wrap_i64(j(v(x)>>32)), base.I32_wrap_i64(w), base.I32_wrap_i64(j(v(w)>>32)))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = *I(p.Add(a, u(d)))
	r = (f-g)>>2 + -1
	if c != r {
		goto g
	}
	*I(p.Add(a, v(u(d))+4)) = f + -4
h:
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = c
i:
	T = *I(p.Add(a, v(u(l0))+84))
	t = *I(p.Add(a, v(u(l0))+80))
	if u(h) < u((T-t)>>2) {
		c = h
		o = t
		goto e
	}
d:
	V = 0
	*B(p.Add(a, v(u(l0))+136)) = b(V)
	*I(p.Add(a, v(u(l0))+116)) = 332
	*I(p.Add(a, v(u(l0))+128)) = 109293
	W = Fn9550(m, l0)
	a = m.M
	return
f:
	h = c + 1
	goto i
a:
	return
g:
	*I(p.Add(a, v(u(d))+4)) = f + -4
	s = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g+r<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+c<<(uint(s)%32))), 0, 4))) = P
	Fn29110(m, d, c)
	a = m.M
	goto h
}
func Fn29123(m *base.Module, l0 int32) {
	a := m.M
	var D, c, h, E, F, G, l, H, n, K, L, N, O, P, d, o i
	var q, Q, R, r, s, S, T, U, V, W, X, Y, Z, f, aa, ab i
	var e, ac, ad, t i
	var ae, af, ag, w, g, ah, ai, x, aj, y, z, A, C j
	_, _ = D, O
	D = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14770308, 4)))
	E = Fn9478(m, h)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	G = i(*B(p.Add(a, v(u(c))+76)))
	if G != 1 {
		goto b
	}
	l = 0
	*I(p.Add(a, v(u(c))+72)) = l
	*B(p.Add(a, v(u(c))+76)) = b(l)
	H = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, H)
	a = m.M
b:
	n = 0
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*I(p.Add(a, v(u(c))+72)) = n
	*I(p.Add(a, v(u(c))+64)) = E
	*I(p.Add(a, v(u(c))+60)) = h
	*I(p.Add(a, v(u(c))+68)) = F
	K = Fn24124(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	O = Fn28729(m, N+5216, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+v(k[20])))
	o = 229720
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == q {
		goto c
	}
	Q = *I(p.Add(a, k[17]))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if R != 1 {
		goto d
	}
	r = 0
	*I(p.Add(a, v(u(d))+12)) = r
	*B(p.Add(a, v(u(d))+16)) = b(r)
	Fn9058(m, q)
	a = m.M
d:
	s = 0
	*B(p.Add(a, v(u(d))+16)) = b(s)
	*I(p.Add(a, v(u(d))+12)) = s
	*I(p.Add(a, v(u(d))+4)) = 15
	*I(p.Add(a, u(d))) = o
	*I(p.Add(a, v(u(d))+8)) = Q
c:
	S = *I(p.Add(a, k[21]))
	T = Fn24124(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 5276, 4))) = S
	ae = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = ae | 16384
	X = Fn24124(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = 131072
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	f = Fn20551(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[22]))) = 460581
	*I(p.Add(a, v(u(l0))+3124)) = l0 + 4444
	*I(p.Add(a, v(u(l0))+3120)) = f
	*I(p.Add(a, v(u(l0))+1712)) = f
	*I(p.Add(a, v(u(l0))+v(k[23]))) = f
	ab = m.G0
	e = ab - 16
	m.G0 = e
e:
	ac = Fn9091(m, e, 0)
	a = m.M
	if ac != 0 {
		goto e
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	ag = *J(p.Add(a, u(e)))
	w = 0
	*J(p.Add(a, v(u(l0))+v(k[24]))) = w
	g = af + ag*1000000
	*J(p.Add(a, v(u(l0))+v(k[25]))) = g
	ah = *J(p.Add(a, v(u(l0))+v(k[26])))
	ai = *J(p.Add(a, v(u(l0))+v(k[27])))
	if ah|ai == w {
		goto f
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[26]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[28]))), 0, 8))) = x
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[27]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[29]))), 0, 8))) = aj
	C = x
g:
	ad = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ad+544)), 0, 4)))
	if t == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 2192, 8))) = C
h:
	m.G0 = e + 16
	*I(p.Add(a, v(u(l0))+1500)) = 31536000
	return
a:
	return
f:
	y = 1000000
	z = base.I64_div_u_s(g, y)
	A = base.I64_extend32_s(z)
	*J(p.Add(a, v(u(l0))+v(k[28]))) = A
	*J(p.Add(a, v(u(l0))+v(k[29]))) = g - z*y
	C = A
	goto g
}
func Fn31506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, O, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, P, n, Q, R, S, D, o, y, E, F, G, q, T i
	var U, H, V, J, z, K, L, N i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(O-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			T = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if T != 1 {
				z = j
			} else {
				U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if U != 0 {
					H = q + 1
				} else {
					H = j
				}
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if V != 0 {
					J = j
				} else {
					J = H
				}
				z = J
			}
			if e < q {
				K = q
			} else {
				K = e
			}
			if d != 0 {
				L = d
			} else {
				L = k
			}
			if q == z {
				N = L
			} else {
				N = d
			}
			d = N
			b = b + 80
			j = z
			k = k + 1
			e = K
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			P = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if Q != 1 {
				o = n
			} else {
				R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if R != 0 {
					o = n
				} else {
					S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if S == 0 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + P
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn31533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, y, z, t, c, d, P, k, Q, R, n, S, T, o, U i
	var V, A, W, X, B, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah i
	var C, ai, e, D, q, h, E, F, G, H, f, aj, l, ak, al, r i
	var am, an, s, ao, ap, K, aq, ar, L, as, at, au, av, aw, ax, ay i
	var az, x, aA, aB, N, aC, g i
	var aD, aE, aF, aG, aH, aI j
	O = m.G0
	b = O - 80
	m.G0 = b
	if l0 == l1 {
		goto c
	}
	y = b + 24
	z = b + 8
	t = 0
	c = l0
f:
	d = c + 80
	if d == l1 {
		goto c
	}
	P = m.G0
	k = P - 16
	m.G0 = k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = Fn29558(m, Q, R, d)
	a = m.M
	S = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, v(u(l2))+4))
	o = Fn29558(m, S, T, c)
	a = m.M
	if n|o != 0 {
		goto g
	}
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, v(u(l2))+4))
	A = Fn29555(m, U, V, d)
	a = m.M
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+4))
	B = Fn29555(m, W, X, c)
	a = m.M
	if A == B {
		goto h
	}
	e = base.B2i32(A < B)
a:
	m.G0 = k + 16
	if e == 0 {
		goto i
	}
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = aD
	D = b + 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	base.MemoryCopy(m, y, c+104, i(52))
	q = t
j:
	h = l0 + q
	E = h + 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+96)), 0, 8))) = aF
	F = h + 8
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 8))) = aG
	G = h + 24
	base.MemoryCopy(m, h+104, G, i(52))
	if q == 0 {
		goto k
	}
	H = q + -80
	f = H + l0
	aj = m.G0
	l = aj - 16
	m.G0 = l
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, v(u(l2))+4))
	r = Fn29558(m, ak, al, b)
	a = m.M
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, v(u(l2))+4))
	s = Fn29558(m, am, an, f)
	a = m.M
	if r|s != 0 {
		goto l
	}
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, v(u(l2))+4))
	K = Fn29555(m, ao, ap, b)
	a = m.M
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, v(u(l2))+4))
	L = Fn29555(m, aq, ar, f)
	a = m.M
	if K == L {
		goto m
	}
	g = base.B2i32(K < L)
b:
	m.G0 = l + 16
	if g != 0 {
		q = H
		goto j
	}
k:
	aH = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(E))) = aH
	aI = *J(p.Add(a, u(z)))
	*J(p.Add(a, u(F))) = aI
	base.MemoryCopy(m, G, y, i(52))
i:
	t = t + 80
	c = d
	goto f
c:
	m.G0 = b + 80
	return
g:
	if n != 0 {
		goto d
	}
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = Fn29555(m, Z, aa, d)
	a = m.M
	if ab != -1 {
		goto d
	}
	e = 1
	goto a
h:
	Y = Fn31539(m, k+15, d, c)
	a = m.M
	e = Y
	goto a
d:
	if o != 0 {
		goto n
	}
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, v(u(l2))+4))
	ae = Fn29555(m, ac, ad, c)
	a = m.M
	if ae == -1 {
		e = 0
		goto a
	}
n:
	if n != o {
		e = base.B2i32(n < o)
		goto a
	}
	af = *I(p.Add(a, v(u(l2))+4))
	w = Fn29558(m, af, d, c)
	a = m.M
	if w == 0 {
		ag = Fn31539(m, k+15, d, c)
		a = m.M
		e = ag
		goto a
	}
	ah = *I(p.Add(a, v(u(l2))+4))
	C = Fn29558(m, ah, c, d)
	a = m.M
	if w != 0-C {
		ai = Fn31539(m, k+15, d, c)
		a = m.M
		e = ai
		goto a
	}
	e = base.B2i32(C < w)
	goto a
l:
	if r != 0 {
		goto e
	}
	at = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, v(u(l2))+4))
	av = Fn29555(m, at, au, b)
	a = m.M
	if av != -1 {
		goto e
	}
	g = 1
	goto b
m:
	as = Fn31539(m, l+15, b, f)
	a = m.M
	g = as
	goto b
e:
	if s != 0 {
		goto o
	}
	aw = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, v(u(l2))+4))
	ay = Fn29555(m, aw, ax, f)
	a = m.M
	if ay == -1 {
		g = 0
		goto b
	}
o:
	if r != s {
		g = base.B2i32(r < s)
		goto b
	}
	az = *I(p.Add(a, v(u(l2))+4))
	x = Fn29558(m, az, b, f)
	a = m.M
	if x == 0 {
		aA = Fn31539(m, l+15, b, f)
		a = m.M
		g = aA
		goto b
	}
	aB = *I(p.Add(a, v(u(l2))+4))
	N = Fn29558(m, aB, f, b)
	a = m.M
	if x != 0-N {
		aC = Fn31539(m, l+15, b, f)
		a = m.M
		g = aC
		goto b
	}
	g = base.B2i32(N < x)
	goto b
}
func Fn31534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, c, w, x, d, r, e, G, h, H, K, l, L, N, n, O i
	var P, y, Q, R, z, S, T, U, V, W, X, Y, Z, s, aa, ab i
	var A, ac, f, B, b, ad, k, ae, af, o, ag, ah, q, ai, aj, C i
	var ak, al, D, am, an, ao, ap, aq, ar, as, at, t, au, av, E, aw i
	var g i
	var ax, ay, az, aA, aB, aC j
	F = m.G0
	c = F - 80
	m.G0 = c
	if l0 == l1 {
		goto c
	}
	w = c + 24
	x = c + 8
	d = l0
	r = l0 + -80
f:
	e = d + 80
	if e == l1 {
		goto c
	}
	G = m.G0
	h = G - 16
	m.G0 = h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = Fn29558(m, H, K, e)
	a = m.M
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, v(u(l2))+4))
	n = Fn29558(m, L, N, d)
	a = m.M
	if l|n != 0 {
		goto g
	}
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, v(u(l2))+4))
	y = Fn29555(m, O, P, e)
	a = m.M
	Q = *I(p.Add(a, u(l2)))
	R = *I(p.Add(a, v(u(l2))+4))
	z = Fn29555(m, Q, R, d)
	a = m.M
	if y == z {
		goto h
	}
	f = base.B2i32(y < z)
a:
	m.G0 = h + 16
	if f == 0 {
		goto i
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ax
	B = c + 16
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	base.MemoryCopy(m, w, d+104, i(52))
	b = r
j:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = aA
	base.MemoryCopy(m, b+184, b+104, i(52))
	ad = m.G0
	k = ad - 16
	m.G0 = k
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, v(u(l2))+4))
	o = Fn29558(m, ae, af, c)
	a = m.M
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, v(u(l2))+4))
	q = Fn29558(m, ag, ah, b)
	a = m.M
	if o|q != 0 {
		goto k
	}
	ai = *I(p.Add(a, u(l2)))
	aj = *I(p.Add(a, v(u(l2))+4))
	C = Fn29555(m, ai, aj, c)
	a = m.M
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, v(u(l2))+4))
	D = Fn29555(m, ak, al, b)
	a = m.M
	if C == D {
		goto l
	}
	g = base.B2i32(C < D)
b:
	m.G0 = k + 16
	if g != 0 {
		b = b + -80
		goto j
	}
	aB = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aB
	aC = *J(p.Add(a, u(B)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = aC
	base.MemoryCopy(m, b+104, w, i(52))
i:
	d = e
	r = r + 80
	goto f
c:
	m.G0 = c + 80
	return
g:
	if l != 0 {
		goto d
	}
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, v(u(l2))+4))
	V = Fn29555(m, T, U, e)
	a = m.M
	if V != -1 {
		goto d
	}
	f = 1
	goto a
h:
	S = Fn31539(m, h+15, e, d)
	a = m.M
	f = S
	goto a
d:
	if n != 0 {
		goto m
	}
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+4))
	Y = Fn29555(m, W, X, d)
	a = m.M
	if Y == -1 {
		f = 0
		goto a
	}
m:
	if l != n {
		f = base.B2i32(l < n)
		goto a
	}
	Z = *I(p.Add(a, v(u(l2))+4))
	s = Fn29558(m, Z, e, d)
	a = m.M
	if s == 0 {
		aa = Fn31539(m, h+15, e, d)
		a = m.M
		f = aa
		goto a
	}
	ab = *I(p.Add(a, v(u(l2))+4))
	A = Fn29558(m, ab, d, e)
	a = m.M
	if s != 0-A {
		ac = Fn31539(m, h+15, e, d)
		a = m.M
		f = ac
		goto a
	}
	f = base.B2i32(A < s)
	goto a
k:
	if o != 0 {
		goto e
	}
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, v(u(l2))+4))
	ap = Fn29555(m, an, ao, c)
	a = m.M
	if ap != -1 {
		goto e
	}
	g = 1
	goto b
l:
	am = Fn31539(m, k+15, c, b)
	a = m.M
	g = am
	goto b
e:
	if q != 0 {
		goto n
	}
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, v(u(l2))+4))
	as = Fn29555(m, aq, ar, b)
	a = m.M
	if as == -1 {
		g = 0
		goto b
	}
n:
	if o != q {
		g = base.B2i32(o < q)
		goto b
	}
	at = *I(p.Add(a, v(u(l2))+4))
	t = Fn29558(m, at, c, b)
	a = m.M
	if t == 0 {
		au = Fn31539(m, k+15, c, b)
		a = m.M
		g = au
		goto b
	}
	av = *I(p.Add(a, v(u(l2))+4))
	E = Fn29558(m, av, b, c)
	a = m.M
	if t != 0-E {
		aw = Fn31539(m, k+15, c, b)
		a = m.M
		g = aw
		goto b
	}
	g = base.B2i32(E < t)
	goto b
}
func Fn31544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, c, ac, f, h, t, w, x, y, z, k, A, B, C, D, E i
	var l, b, F, G, H, K, L, N, O, n, P, ad, d, Q, R, S i
	var ae, T, U, o, q, e, r, g, s, V, W, X, Y, af, Z, aa i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av j
	ab = m.G0
	c = ab - 80
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	base.MemoryCopy(m, c+8, l0+24, i(52))
	ac = base.I32_div_s(l3+-2, i(2))
	f = l0
	h = 0
c:
	t = 1
	w = h << (uint(t) % 32)
	x = w | t
	y = 80
	z = f + h*y
	k = z + y
	A = w + 2
	if A < l3 {
		goto d
	}
	l = x
	b = k
e:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ai
	F = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = aj
	G = 24
	base.MemoryCopy(m, f+G, b+G, i(52))
	if l <= ac {
		f = b
		h = l
		goto c
	}
	H = b + 8
	K = c + 64
	if b != l1+-80 {
		goto f
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = al
	base.MemoryCopy(m, b+24, c+8, i(52))
a:
	m.G0 = c + 80
	return
d:
	B = z + 160
	C = Fn31529(m, l2, k, B)
	a = m.M
	if C != 0 {
		goto g
	}
	D = k
h:
	if C != 0 {
		goto i
	}
	E = x
j:
	l = E
	b = D
	goto e
g:
	D = B
	goto h
i:
	E = A
	goto j
f:
	L = l1 + -72
	am = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = am
	N = l1 + -64
	an = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = an
	O = l1 + -56
	base.MemoryCopy(m, b+24, O, i(52))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, u(N))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(L))) = ap
	base.MemoryCopy(m, O, c+8, i(52))
	n = 80
	P = base.I32_div_s(b+n-l0, n)
	ad = m.G0
	d = ad - n
	m.G0 = d
	if P < 2 {
		goto b
	}
	Q = i(u(P+-2) >> 1)
	R = l0 + Q*80
	Z = 0
	S = b + Z
	ae = Fn31529(m, l2, R, S)
	a = m.M
	if ae == Z {
		goto b
	}
	T = 16
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+T)), 0, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10841320
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ar
	U = d + 24
	base.MemoryCopy(m, U, b+24, i(52))
	q = Q
	r = R
	s = S
	o = q
	e = r
	g = s
k:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = as
	V = 16
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 8))) = at
	W = e + 24
	base.MemoryCopy(m, g+24, W, i(52))
	if o == 0 {
		goto l
	}
	X = i(u(o+-1) >> 1)
	Y = l0 + X*80
	af = Fn31529(m, l2, Y, d)
	a = m.M
	if af != 0 {
		q = X
		r = Y
		s = e
		o = q
		e = r
		g = s
		goto k
	}
l:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = au
	aa = 16
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = av
	base.MemoryCopy(m, W, U, i(52))
b:
	m.G0 = d + 80
	goto a
	goto a
}
func Fn33447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, O, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, P, n, Q, R, S, D, o, y, E, F, G, q, T i
	var U, H, V, J, z, K, L, N i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(O-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			T = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if T != 1 {
				z = j
			} else {
				U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if U != 0 {
					H = q + 1
				} else {
					H = j
				}
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if V != 0 {
					J = j
				} else {
					J = H
				}
				z = J
			}
			if e < q {
				K = q
			} else {
				K = e
			}
			if d != 0 {
				L = d
			} else {
				L = k
			}
			if q == z {
				N = L
			} else {
				N = d
			}
			d = N
			b = b + 80
			j = z
			k = k + 1
			e = K
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			P = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if Q != 1 {
				o = n
			} else {
				R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if R != 0 {
					o = n
				} else {
					S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if S == 0 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + P
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn33473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, h, k, f, c, g, t, w, l, e, d, n, o, q, r i
	var x, y i
	var z, A, B, C, D, E j
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == l1 {
		goto a
	}
	h = b + 24
	k = b + 8
	f = 0
	c = l0
c:
	g = c + 80
	if g == l1 {
		goto a
	}
	t = Fn33469(m, l2, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	l = b + 16
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841392
	base.MemoryCopy(m, h, c+104, i(52))
	e = f
e:
	d = l0 + e
	n = d + 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = B
	o = d + 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = C
	q = d + 24
	base.MemoryCopy(m, d+104, q, i(52))
	if e == 0 {
		goto f
	}
	r = e + -80
	x = Fn33469(m, l2, b, r+l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		e = r
		goto e
	}
f:
	D = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(n))) = D
	E = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(o))) = E
	base.MemoryCopy(m, q, h, i(52))
d:
	f = f + 80
	c = g
	goto c
a:
	m.G0 = b + 80
	return
b:
	return
}
func Fn33474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, g, h, d, e, f, n, o, k, b, q, r i
	var s, t, w, x, y, z j
	l = m.G0
	c = l - 80
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	g = c + 24
	h = c + 8
	d = l0
	e = l0 + -80
c:
	f = d + 80
	if f == l1 {
		goto a
	}
	n = Fn33469(m, l2, f, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto d
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = s
	k = c + 16
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841392
	base.MemoryCopy(m, g, d+104, i(52))
	b = e
e:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = x
	base.MemoryCopy(m, b+184, b+104, i(52))
	q = Fn33469(m, l2, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		b = b + -80
		goto e
	}
	y = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = y
	z = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = z
	base.MemoryCopy(m, b+104, g, i(52))
d:
	d = f
	e = e + 80
	goto c
a:
	m.G0 = c + 80
	return
b:
	return
}
func Fn33484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, c, o, d, e, f, g, h, k, l, q, r i
	var s, t, w, x, y, z, A, B j
	n = m.G0
	b = n - 80
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = t
	base.MemoryCopy(m, b+8, l0+24, i(52))
	c = Fn33485(m, l0, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c + 8
	e = b + 64
	if c != l1+-80 {
		goto c
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
	base.MemoryCopy(m, c+24, b+8, i(52))
a:
	m.G0 = b + 80
	return
b:
	return
c:
	f = l1 + -72
	y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	g = l1 + -64
	z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = z
	h = l1 + -56
	base.MemoryCopy(m, c+24, h, i(52))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	*J(p.Add(a, u(g))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(f))) = B
	base.MemoryCopy(m, h, b+8, i(52))
	k = 80
	l = c + k
	q = base.I32_div_s(l-l0, k)
	Fn33486(m, l0, l, l2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn36217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, O, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, P, n, Q, R, S, D, o, y, E, F, G, q, T i
	var U, H, V, J, z, K, L, N i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(O-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			T = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if T != 1 {
				z = j
			} else {
				U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if U != 0 {
					H = q + 1
				} else {
					H = j
				}
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if V != 0 {
					J = j
				} else {
					J = H
				}
				z = J
			}
			if e < q {
				K = q
			} else {
				K = e
			}
			if d != 0 {
				L = d
			} else {
				L = k
			}
			if q == z {
				N = L
			} else {
				N = d
			}
			d = N
			b = b + 80
			j = z
			k = k + 1
			e = K
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			P = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if Q != 1 {
				o = n
			} else {
				R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if R != 0 {
					o = n
				} else {
					S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if S == 0 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + P
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn36250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, y, z, t, c, d, P, k, Q, R, n, S, T, o, U i
	var V, A, W, X, B, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah i
	var C, ai, e, D, q, h, E, F, G, H, f, aj, l, ak, al, r i
	var am, an, s, ao, ap, K, aq, ar, L, as, at, au, av, aw, ax, ay i
	var az, x, aA, aB, N, aC, g i
	var aD, aE, aF, aG, aH, aI j
	O = m.G0
	b = O - 80
	m.G0 = b
	if l0 == l1 {
		goto c
	}
	y = b + 24
	z = b + 8
	t = 0
	c = l0
f:
	d = c + 80
	if d == l1 {
		goto c
	}
	P = m.G0
	k = P - 16
	m.G0 = k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = Fn29558(m, Q, R, d)
	a = m.M
	S = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, v(u(l2))+4))
	o = Fn29558(m, S, T, c)
	a = m.M
	if n|o != 0 {
		goto g
	}
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, v(u(l2))+4))
	A = Fn29555(m, U, V, d)
	a = m.M
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+4))
	B = Fn29555(m, W, X, c)
	a = m.M
	if A == B {
		goto h
	}
	e = base.B2i32(A < B)
a:
	m.G0 = k + 16
	if e == 0 {
		goto i
	}
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = aD
	D = b + 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	base.MemoryCopy(m, y, c+104, i(52))
	q = t
j:
	h = l0 + q
	E = h + 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+96)), 0, 8))) = aF
	F = h + 8
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 8))) = aG
	G = h + 24
	base.MemoryCopy(m, h+104, G, i(52))
	if q == 0 {
		goto k
	}
	H = q + -80
	f = H + l0
	aj = m.G0
	l = aj - 16
	m.G0 = l
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, v(u(l2))+4))
	r = Fn29558(m, ak, al, b)
	a = m.M
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, v(u(l2))+4))
	s = Fn29558(m, am, an, f)
	a = m.M
	if r|s != 0 {
		goto l
	}
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, v(u(l2))+4))
	K = Fn29555(m, ao, ap, b)
	a = m.M
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, v(u(l2))+4))
	L = Fn29555(m, aq, ar, f)
	a = m.M
	if K == L {
		goto m
	}
	g = base.B2i32(K < L)
b:
	m.G0 = l + 16
	if g != 0 {
		q = H
		goto j
	}
k:
	aH = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(E))) = aH
	aI = *J(p.Add(a, u(z)))
	*J(p.Add(a, u(F))) = aI
	base.MemoryCopy(m, G, y, i(52))
i:
	t = t + 80
	c = d
	goto f
c:
	m.G0 = b + 80
	return
g:
	if n != 0 {
		goto d
	}
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = Fn29555(m, Z, aa, d)
	a = m.M
	if ab != -1 {
		goto d
	}
	e = 1
	goto a
h:
	Y = Fn31539(m, k+15, d, c)
	a = m.M
	e = Y
	goto a
d:
	if o != 0 {
		goto n
	}
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, v(u(l2))+4))
	ae = Fn29555(m, ac, ad, c)
	a = m.M
	if ae == -1 {
		e = 0
		goto a
	}
n:
	if n != o {
		e = base.B2i32(o < n)
		goto a
	}
	af = *I(p.Add(a, v(u(l2))+4))
	w = Fn29558(m, af, d, c)
	a = m.M
	if w == 0 {
		ag = Fn31539(m, k+15, d, c)
		a = m.M
		e = ag
		goto a
	}
	ah = *I(p.Add(a, v(u(l2))+4))
	C = Fn29558(m, ah, c, d)
	a = m.M
	if w != 0-C {
		ai = Fn31539(m, k+15, d, c)
		a = m.M
		e = ai
		goto a
	}
	e = base.B2i32(w < C)
	goto a
l:
	if r != 0 {
		goto e
	}
	at = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, v(u(l2))+4))
	av = Fn29555(m, at, au, b)
	a = m.M
	if av != -1 {
		goto e
	}
	g = 1
	goto b
m:
	as = Fn31539(m, l+15, b, f)
	a = m.M
	g = as
	goto b
e:
	if s != 0 {
		goto o
	}
	aw = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, v(u(l2))+4))
	ay = Fn29555(m, aw, ax, f)
	a = m.M
	if ay == -1 {
		g = 0
		goto b
	}
o:
	if r != s {
		g = base.B2i32(s < r)
		goto b
	}
	az = *I(p.Add(a, v(u(l2))+4))
	x = Fn29558(m, az, b, f)
	a = m.M
	if x == 0 {
		aA = Fn31539(m, l+15, b, f)
		a = m.M
		g = aA
		goto b
	}
	aB = *I(p.Add(a, v(u(l2))+4))
	N = Fn29558(m, aB, f, b)
	a = m.M
	if x != 0-N {
		aC = Fn31539(m, l+15, b, f)
		a = m.M
		g = aC
		goto b
	}
	g = base.B2i32(x < N)
	goto b
}
func Fn36251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, c, w, x, d, r, e, G, h, H, K, l, L, N, n, O i
	var P, y, Q, R, z, S, T, U, V, W, X, Y, Z, s, aa, ab i
	var A, ac, f, B, b, ad, k, ae, af, o, ag, ah, q, ai, aj, C i
	var ak, al, D, am, an, ao, ap, aq, ar, as, at, t, au, av, E, aw i
	var g i
	var ax, ay, az, aA, aB, aC j
	F = m.G0
	c = F - 80
	m.G0 = c
	if l0 == l1 {
		goto c
	}
	w = c + 24
	x = c + 8
	d = l0
	r = l0 + -80
f:
	e = d + 80
	if e == l1 {
		goto c
	}
	G = m.G0
	h = G - 16
	m.G0 = h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = Fn29558(m, H, K, e)
	a = m.M
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, v(u(l2))+4))
	n = Fn29558(m, L, N, d)
	a = m.M
	if l|n != 0 {
		goto g
	}
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, v(u(l2))+4))
	y = Fn29555(m, O, P, e)
	a = m.M
	Q = *I(p.Add(a, u(l2)))
	R = *I(p.Add(a, v(u(l2))+4))
	z = Fn29555(m, Q, R, d)
	a = m.M
	if y == z {
		goto h
	}
	f = base.B2i32(y < z)
a:
	m.G0 = h + 16
	if f == 0 {
		goto i
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ax
	B = c + 16
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	base.MemoryCopy(m, w, d+104, i(52))
	b = r
j:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = aA
	base.MemoryCopy(m, b+184, b+104, i(52))
	ad = m.G0
	k = ad - 16
	m.G0 = k
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, v(u(l2))+4))
	o = Fn29558(m, ae, af, c)
	a = m.M
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, v(u(l2))+4))
	q = Fn29558(m, ag, ah, b)
	a = m.M
	if o|q != 0 {
		goto k
	}
	ai = *I(p.Add(a, u(l2)))
	aj = *I(p.Add(a, v(u(l2))+4))
	C = Fn29555(m, ai, aj, c)
	a = m.M
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, v(u(l2))+4))
	D = Fn29555(m, ak, al, b)
	a = m.M
	if C == D {
		goto l
	}
	g = base.B2i32(C < D)
b:
	m.G0 = k + 16
	if g != 0 {
		b = b + -80
		goto j
	}
	aB = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aB
	aC = *J(p.Add(a, u(B)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = aC
	base.MemoryCopy(m, b+104, w, i(52))
i:
	d = e
	r = r + 80
	goto f
c:
	m.G0 = c + 80
	return
g:
	if l != 0 {
		goto d
	}
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, v(u(l2))+4))
	V = Fn29555(m, T, U, e)
	a = m.M
	if V != -1 {
		goto d
	}
	f = 1
	goto a
h:
	S = Fn31539(m, h+15, e, d)
	a = m.M
	f = S
	goto a
d:
	if n != 0 {
		goto m
	}
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+4))
	Y = Fn29555(m, W, X, d)
	a = m.M
	if Y == -1 {
		f = 0
		goto a
	}
m:
	if l != n {
		f = base.B2i32(n < l)
		goto a
	}
	Z = *I(p.Add(a, v(u(l2))+4))
	s = Fn29558(m, Z, e, d)
	a = m.M
	if s == 0 {
		aa = Fn31539(m, h+15, e, d)
		a = m.M
		f = aa
		goto a
	}
	ab = *I(p.Add(a, v(u(l2))+4))
	A = Fn29558(m, ab, d, e)
	a = m.M
	if s != 0-A {
		ac = Fn31539(m, h+15, e, d)
		a = m.M
		f = ac
		goto a
	}
	f = base.B2i32(s < A)
	goto a
k:
	if o != 0 {
		goto e
	}
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, v(u(l2))+4))
	ap = Fn29555(m, an, ao, c)
	a = m.M
	if ap != -1 {
		goto e
	}
	g = 1
	goto b
l:
	am = Fn31539(m, k+15, c, b)
	a = m.M
	g = am
	goto b
e:
	if q != 0 {
		goto n
	}
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, v(u(l2))+4))
	as = Fn29555(m, aq, ar, b)
	a = m.M
	if as == -1 {
		g = 0
		goto b
	}
n:
	if o != q {
		g = base.B2i32(q < o)
		goto b
	}
	at = *I(p.Add(a, v(u(l2))+4))
	t = Fn29558(m, at, c, b)
	a = m.M
	if t == 0 {
		au = Fn31539(m, k+15, c, b)
		a = m.M
		g = au
		goto b
	}
	av = *I(p.Add(a, v(u(l2))+4))
	E = Fn29558(m, av, b, c)
	a = m.M
	if t != 0-E {
		aw = Fn31539(m, k+15, c, b)
		a = m.M
		g = aw
		goto b
	}
	g = base.B2i32(t < E)
	goto b
}
func Fn36260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, c, ac, f, h, t, w, x, y, z, k, A, B, C, D, E i
	var l, b, F, G, H, K, L, N, O, n, P, ad, d, Q, R, S i
	var ae, T, U, o, q, e, r, g, s, V, W, X, Y, af, Z, aa i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av j
	ab = m.G0
	c = ab - 80
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	base.MemoryCopy(m, c+8, l0+24, i(52))
	ac = base.I32_div_s(l3+-2, i(2))
	f = l0
	h = 0
c:
	t = 1
	w = h << (uint(t) % 32)
	x = w | t
	y = 80
	z = f + h*y
	k = z + y
	A = w + 2
	if A < l3 {
		goto d
	}
	l = x
	b = k
e:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ai
	F = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = aj
	G = 24
	base.MemoryCopy(m, f+G, b+G, i(52))
	if l <= ac {
		f = b
		h = l
		goto c
	}
	H = b + 8
	K = c + 64
	if b != l1+-80 {
		goto f
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = al
	base.MemoryCopy(m, b+24, c+8, i(52))
a:
	m.G0 = c + 80
	return
d:
	B = z + 160
	C = Fn36246(m, l2, k, B)
	a = m.M
	if C != 0 {
		goto g
	}
	D = k
h:
	if C != 0 {
		goto i
	}
	E = x
j:
	l = E
	b = D
	goto e
g:
	D = B
	goto h
i:
	E = A
	goto j
f:
	L = l1 + -72
	am = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = am
	N = l1 + -64
	an = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = an
	O = l1 + -56
	base.MemoryCopy(m, b+24, O, i(52))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, u(N))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(L))) = ap
	base.MemoryCopy(m, O, c+8, i(52))
	n = 80
	P = base.I32_div_s(b+n-l0, n)
	ad = m.G0
	d = ad - n
	m.G0 = d
	if P < 2 {
		goto b
	}
	Q = i(u(P+-2) >> 1)
	R = l0 + Q*80
	Z = 0
	S = b + Z
	ae = Fn36246(m, l2, R, S)
	a = m.M
	if ae == Z {
		goto b
	}
	T = 16
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+T)), 0, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10841320
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ar
	U = d + 24
	base.MemoryCopy(m, U, b+24, i(52))
	q = Q
	r = R
	s = S
	o = q
	e = r
	g = s
k:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = as
	V = 16
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 8))) = at
	W = e + 24
	base.MemoryCopy(m, g+24, W, i(52))
	if o == 0 {
		goto l
	}
	X = i(u(o+-1) >> 1)
	Y = l0 + X*80
	af = Fn36246(m, l2, Y, d)
	a = m.M
	if af != 0 {
		q = X
		r = Y
		s = e
		o = q
		e = r
		g = s
		goto k
	}
l:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = au
	aa = 16
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = av
	base.MemoryCopy(m, W, U, i(52))
b:
	m.G0 = d + 80
	goto a
	goto a
}
func Fn36391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, O, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, P, n, Q, R, S, D, o, y, E, F, G, q, T i
	var U, H, V, J, z, K, L, N i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(O-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			T = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if T != 1 {
				z = j
			} else {
				U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if U != 0 {
					H = q + 1
				} else {
					H = j
				}
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if V != 0 {
					J = j
				} else {
					J = H
				}
				z = J
			}
			if e < q {
				K = q
			} else {
				K = e
			}
			if d != 0 {
				L = d
			} else {
				L = k
			}
			if q == z {
				N = L
			} else {
				N = d
			}
			d = N
			b = b + 80
			j = z
			k = k + 1
			e = K
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			P = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if Q != 1 {
				o = n
			} else {
				R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if R != 0 {
					o = n
				} else {
					S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if S == 0 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + P
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn36424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, h, k, f, c, g, t, w, l, e, d, n, o, q, r i
	var x, y i
	var z, A, B, C, D, E j
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == l1 {
		goto a
	}
	h = b + 24
	k = b + 8
	f = 0
	c = l0
c:
	g = c + 80
	if g == l1 {
		goto a
	}
	t = Fn36420(m, l2, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	l = b + 16
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841392
	base.MemoryCopy(m, h, c+104, i(52))
	e = f
e:
	d = l0 + e
	n = d + 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = B
	o = d + 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = C
	q = d + 24
	base.MemoryCopy(m, d+104, q, i(52))
	if e == 0 {
		goto f
	}
	r = e + -80
	x = Fn36420(m, l2, b, r+l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		e = r
		goto e
	}
f:
	D = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(n))) = D
	E = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(o))) = E
	base.MemoryCopy(m, q, h, i(52))
d:
	f = f + 80
	c = g
	goto c
a:
	m.G0 = b + 80
	return
b:
	return
}
func Fn36425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, g, h, d, e, f, n, o, k, b, q, r i
	var s, t, w, x, y, z j
	l = m.G0
	c = l - 80
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	g = c + 24
	h = c + 8
	d = l0
	e = l0 + -80
c:
	f = d + 80
	if f == l1 {
		goto a
	}
	n = Fn36420(m, l2, f, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto d
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = s
	k = c + 16
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841392
	base.MemoryCopy(m, g, d+104, i(52))
	b = e
e:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = x
	base.MemoryCopy(m, b+184, b+104, i(52))
	q = Fn36420(m, l2, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		b = b + -80
		goto e
	}
	y = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = y
	z = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = z
	base.MemoryCopy(m, b+104, g, i(52))
d:
	d = f
	e = e + 80
	goto c
a:
	m.G0 = c + 80
	return
b:
	return
}
func Fn36434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, c, o, d, e, f, g, h, k, l, q, r i
	var s, t, w, x, y, z, A, B j
	n = m.G0
	b = n - 80
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = t
	base.MemoryCopy(m, b+8, l0+24, i(52))
	c = Fn36435(m, l0, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c + 8
	e = b + 64
	if c != l1+-80 {
		goto c
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
	base.MemoryCopy(m, c+24, b+8, i(52))
a:
	m.G0 = b + 80
	return
b:
	return
c:
	f = l1 + -72
	y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	g = l1 + -64
	z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = z
	h = l1 + -56
	base.MemoryCopy(m, c+24, h, i(52))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	*J(p.Add(a, u(g))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(f))) = B
	base.MemoryCopy(m, h, b+8, i(52))
	k = 80
	l = c + k
	q = base.I32_div_s(l-l0, k)
	Fn36436(m, l0, l, l2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn37245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 144
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*144
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 144
	B = b + 36
	C = b + 180
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(144))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(144))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*144
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 144
	O = c + 36
	P = c + 180
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(144))
a:
	m.G0 = a + 144
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn37239(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn37239(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn37239(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn37239(m, h, a)
	s = ai
	goto e
}
func Fn37265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 144
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*144
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 144
	B = b + 92
	C = b + 236
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 92
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(144))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(144))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*144
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 144
	O = c + 92
	P = c + 236
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 92
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(144))
a:
	m.G0 = a + 144
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn37261(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn37261(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn37261(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn37261(m, h, a)
	s = ai
	goto e
}
func Fn38197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var x, c, q, k, r, d, y, z, s, l, t, h, e, a, f, n i
	var g, o, j, w, A i
	x = m.G0
	c = x - 160
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	q = i(u(l3+-2) >> 1)
	k = l0 + q*168
	r = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 104, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if d <= r {
		goto d
	}
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	l = y
e:
	t = l1 + -168
	base.MemoryCopy(m, c+56, t, i(104))
	base.MemoryCopy(m, c, l1+-56, i(56))
	e = q
	f = k
	g = t
	h = e
	a = f
	n = g
b:
	base.MemoryCopy(m, n, a, i(164))
	if h == 0 {
		goto c
	}
	o = i(u(h+-1) >> 1)
	j = l0 + o*168
	w = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 104, 4)))
	if w < d {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
	if w != d {
		goto c
	}
	A = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 108, 4)))
	if A < l {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
c:
	base.MemoryCopy(m, a, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = l
	*I(p.Add(b, v(u(a))+104)) = d
	base.MemoryCopy(m, a+112, c, i(52))
a:
	m.G0 = c + 160
	return
d:
	if r != d {
		goto a
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 108, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if s <= z {
		goto a
	}
	l = s
	goto e
}
func Fn38499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var x, c, q, k, r, d, y, z, s, l, t, h, e, a, f, n i
	var g, o, j, w, A i
	x = m.G0
	c = x - 160
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	q = i(u(l3+-2) >> 1)
	k = l0 + q*168
	r = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 104, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if d <= r {
		goto d
	}
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	l = y
e:
	t = l1 + -168
	base.MemoryCopy(m, c+56, t, i(104))
	base.MemoryCopy(m, c, l1+-56, i(56))
	e = q
	f = k
	g = t
	h = e
	a = f
	n = g
b:
	base.MemoryCopy(m, n, a, i(164))
	if h == 0 {
		goto c
	}
	o = i(u(h+-1) >> 1)
	j = l0 + o*168
	w = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 104, 4)))
	if w < d {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
	if w != d {
		goto c
	}
	A = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 108, 4)))
	if A < l {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
c:
	base.MemoryCopy(m, a, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = l
	*I(p.Add(b, v(u(a))+104)) = d
	base.MemoryCopy(m, a+112, c, i(52))
a:
	m.G0 = c + 160
	return
d:
	if r != d {
		goto a
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 108, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if s <= z {
		goto a
	}
	l = s
	goto e
}
func Fn38777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var x, c, q, k, r, d, y, z, s, l, t, h, e, a, f, n i
	var g, o, j, w, A i
	x = m.G0
	c = x - 160
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	q = i(u(l3+-2) >> 1)
	k = l0 + q*168
	r = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 104, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if d <= r {
		goto d
	}
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	l = y
e:
	t = l1 + -168
	base.MemoryCopy(m, c+56, t, i(104))
	base.MemoryCopy(m, c, l1+-56, i(56))
	e = q
	f = k
	g = t
	h = e
	a = f
	n = g
b:
	base.MemoryCopy(m, n, a, i(164))
	if h == 0 {
		goto c
	}
	o = i(u(h+-1) >> 1)
	j = l0 + o*168
	w = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 104, 4)))
	if w < d {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
	if w != d {
		goto c
	}
	A = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 108, 4)))
	if A < l {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
c:
	base.MemoryCopy(m, a, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = l
	*I(p.Add(b, v(u(a))+104)) = d
	base.MemoryCopy(m, a+112, c, i(52))
a:
	m.G0 = c + 160
	return
d:
	if r != d {
		goto a
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 108, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if s <= z {
		goto a
	}
	l = s
	goto e
}
func Fn38829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn38825(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn38825(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn38825(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn38825(m, h, a)
	s = ai
	goto e
}
func Fn39020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var x, c, q, k, r, d, y, z, s, l, t, h, e, a, f, n i
	var g, o, j, w, A i
	x = m.G0
	c = x - 160
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	q = i(u(l3+-2) >> 1)
	k = l0 + q*168
	r = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 104, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if d <= r {
		goto d
	}
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	l = y
e:
	t = l1 + -168
	base.MemoryCopy(m, c+56, t, i(104))
	base.MemoryCopy(m, c, l1+-56, i(56))
	e = q
	f = k
	g = t
	h = e
	a = f
	n = g
b:
	base.MemoryCopy(m, n, a, i(164))
	if h == 0 {
		goto c
	}
	o = i(u(h+-1) >> 1)
	j = l0 + o*168
	w = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 104, 4)))
	if w < d {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
	if w != d {
		goto c
	}
	A = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 108, 4)))
	if A < l {
		e = o
		f = j
		g = a
		h = e
		a = f
		n = g
		goto b
	}
c:
	base.MemoryCopy(m, a, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = l
	*I(p.Add(b, v(u(a))+104)) = d
	base.MemoryCopy(m, a+112, c, i(52))
a:
	m.G0 = c + 160
	return
d:
	if r != d {
		goto a
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 108, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if s <= z {
		goto a
	}
	l = s
	goto e
}
func Fn39079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn39075(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn39075(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn39075(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn39075(m, h, a)
	s = ai
	goto e
}
func Fn39711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn39708(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn39708(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn39708(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn39708(m, h, a)
	s = ai
	goto e
}
func Fn39730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 100
	C = b + 260
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 100
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 100
	P = c + 260
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 100
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn39727(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn39727(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn39727(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn39727(m, h, a)
	s = ai
	goto e
}
func Fn40525(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var K, aA, b, L, N, O, P, c, aB, s, aC, aD, Q, R, S, aE i
	var j, aF, aG, T, e, k, l, U, t, aH, n, f, o, q, V, w i
	var aI, r i
	var aJ, aK, aL, aM, aN, aO, W, x, X, Y, Z, aa, y, ab, ac, ad d
	var ae, z, A, B, af, ag, ah, ai, aj, aP, aQ, aR, aS, C, E, ak d
	var al, aT, aU, aV, aW, aX, aY, aZ, am, an, ao, a0, a1, a2, a3, a4 d
	var a5, a6, a7, a8, ap, aq, ar, a9, g, F, G, as, at, ba, bb, bc d
	var bd, be, bf, bg, au, av, aw, bh, bi, bj, bk, bl, bm, bn, bo, bp d
	var ax, ay, az, bq, h, H d
	K = 0
	aA = m.G0
	b = aA - 112
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aK
	N = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = N
	*I(p.Add(a, v(u(b))+64)) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = aL
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = aM
	P = b + 64
	c = b + 88
	aB = m.G0
	s = aB - 16
	m.G0 = s
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = aN
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(s))) = aO
	aC = Fn29370(m, s+8, s)
	a = m.M
	if aC == K {
		Q = K
		goto h
	}
	aD = Fn29440(m, P, c)
	a = m.M
	Q = aD
h:
	m.G0 = s + 16
	if Q == 0 {
		goto i
	}
	R = b + 64
	W = d(0)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	Y = base.F64_sub(x, X)
	Z = *D(p.Add(a, u(l1)))
	aa = base.F64_sub(Z, x)
	y = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ac = base.F64_sub(y, ab)
	ad = *D(p.Add(a, v(u(l1))+8))
	ae = base.F64_sub(ad, y)
	if base.F64_lt(y, ad) != 0 {
		goto j
	}
	z = W
k:
	if base.F64_gt(y, ab) != 0 {
		goto l
	}
	A = z
m:
	if base.F64_lt(x, Z) != 0 {
		goto n
	}
	B = A
o:
	if base.F64_gt(x, X) != 0 {
		goto p
	}
	af = B
q:
	H = af
c:
	m.G0 = b + 112
	return H
i:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = ag
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+24)) = ah
	*D(p.Add(a, v(u(b))+8)) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = ai
	*D(p.Add(a, v(u(b))+48)) = ag
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, v(u(b))+56)) = aj
	*D(p.Add(a, v(u(b))+40)) = aj
	*D(p.Add(a, v(u(b))+32)) = ai
	S = b + 64
	aE = m.G0
	j = aE - 16
	m.G0 = j
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = aP
	aQ = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(j))) = aQ
	aF = Fn29370(m, j+8, j)
	a = m.M
	if aF == 0 {
		goto r
	}
	aG = Fn29595(m, S, c)
	a = m.M
	T = aG
s:
	m.G0 = j + 16
	if T == 0 {
		goto t
	}
	e = b + 64
	k = b + 48
	l = b + 32
	U = 16
	t = b + U
	aH = m.G0
	n = aH - U
	m.G0 = n
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	E = *D(p.Add(a, v(u(c))+8))
	if base.F64_lt(C, E) == 0 {
		goto d
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_gt(ak, al) == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = 0
	aT = *D(p.Add(a, u(b)))
	if base.F64_ge(C, aT) == 0 {
		goto u
	}
	aU = Fn40573(m, e, c, l, b)
	a = m.M
	g = aU
a:
	m.G0 = n + 16
	H = g
	goto c
j:
	z = base.F64_add(base.F64_mul(ae, ae), W)
	goto k
l:
	A = base.F64_add(base.F64_mul(ac, ac), z)
	goto m
n:
	B = base.F64_add(base.F64_mul(aa, aa), A)
	goto o
p:
	af = base.F64_add(base.F64_mul(Y, Y), B)
	goto q
t:
	f = b + 64
	o = b + 48
	q = b + 32
	V = 16
	w = b + V
	aI = m.G0
	r = aI - V
	m.G0 = r
	F = *D(p.Add(a, v(u(c))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		goto e
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(as, at) == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = 0
	ba = *D(p.Add(a, u(b)))
	if base.F64_ge(F, ba) == 0 {
		goto v
	}
	bb = Fn40573(m, c, f, q, b)
	a = m.M
	h = bb
b:
	m.G0 = r + 16
	H = h
	goto c
r:
	aR = *D(p.Add(a, v(u(j))+8))
	aS = *D(p.Add(a, u(j)))
	T = base.F64_lt(aR, aS)
	goto s
f:
	a9 = *D(p.Add(a, v(u(n))+8))
	g = a9
	goto a
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = 0
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_ge(C, a0) == 0 {
		goto w
	}
	a1 = Fn40574(m, e, c, b, l)
	a = m.M
	g = a1
	goto a
u:
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_le(E, aV) != 0 {
		aW = Fn40574(m, c, e, t, k)
		a = m.M
		g = aW
		goto a
	}
	aX = *D(p.Add(a, v(u(b))+8))
	if base.F64_lt(ak, aX) != 0 {
		aY = Fn40575(m, e, c, t)
		a = m.M
		g = aY
		goto a
	}
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_gt(al, aZ) == 0 {
		goto x
	}
	am = Fn40576(m, c, e, l)
	a = m.M
	an = Fn40576(m, e, c, k)
	a = m.M
	if base.F64_lt(an, am) != 0 {
		goto y
	}
	ao = am
z:
	g = ao
	goto a
x:
	Fn40577(m, e, c, t, l, n+8)
	a = m.M
	goto f
y:
	ao = an
	goto z
w:
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if base.F64_le(E, a2) != 0 {
		a3 = Fn40573(m, c, e, k, t)
		a = m.M
		g = a3
		goto a
	}
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	if base.F64_lt(a4, a5) != 0 {
		a6 = Fn40576(m, c, e, b)
		a = m.M
		g = a6
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_gt(a7, a8) == 0 {
		goto A
	}
	ap = Fn40575(m, e, c, k)
	a = m.M
	aq = Fn40576(m, c, e, l)
	a = m.M
	if base.F64_lt(aq, ap) != 0 {
		goto B
	}
	ar = ap
C:
	g = ar
	goto a
A:
	Fn40577(m, e, c, k, b, n+8)
	a = m.M
	goto f
B:
	ar = aq
	goto C
g:
	bq = *D(p.Add(a, v(u(r))+8))
	h = bq
	goto b
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = 0
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_ge(F, bh) == 0 {
		goto D
	}
	bi = Fn40574(m, c, f, b, q)
	a = m.M
	h = bi
	goto b
v:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if base.F64_le(G, bc) != 0 {
		bd = Fn40574(m, f, c, w, o)
		a = m.M
		h = bd
		goto b
	}
	be = *D(p.Add(a, v(u(b))+8))
	if base.F64_lt(as, be) != 0 {
		bf = Fn40575(m, c, f, w)
		a = m.M
		h = bf
		goto b
	}
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_gt(at, bg) == 0 {
		goto E
	}
	au = Fn40576(m, f, c, q)
	a = m.M
	av = Fn40576(m, c, f, o)
	a = m.M
	if base.F64_lt(av, au) != 0 {
		goto F
	}
	aw = au
G:
	h = aw
	goto b
E:
	Fn40577(m, c, f, w, q, r+8)
	a = m.M
	goto g
F:
	aw = av
	goto G
D:
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_le(G, bj) != 0 {
		bk = Fn40573(m, f, c, o, w)
		a = m.M
		h = bk
		goto b
	}
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_lt(bl, bm) != 0 {
		bn = Fn40576(m, f, c, b)
		a = m.M
		h = bn
		goto b
	}
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_gt(bo, bp) == 0 {
		goto H
	}
	ax = Fn40575(m, c, f, o)
	a = m.M
	ay = Fn40576(m, f, c, q)
	a = m.M
	if base.F64_lt(ay, ax) != 0 {
		goto I
	}
	az = ax
J:
	h = az
	goto b
H:
	Fn40577(m, c, f, o, b, r+8)
	a = m.M
	goto g
I:
	az = ay
	goto J
}
func Fn41805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, q, r, g, h, s, c, e, k, t, w, x, y, z i
	var A, l, f, B, C, E, F, G, H, J, K, L, N i
	var O, P d
	var Q, R j
	_, _, _ = y, B, F
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	m.T0[q].(func(*base.Module, i))(m, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	s = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(s) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	k = 8
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = P
	t = *I(p.Add(a, u(l5)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = c + 24
		e = e + 1
		goto c
	}
a:
	return
b:
	y = Fn41849(m, l0, l1, l2, l3, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	return
d:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	if A != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(Q)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891432
	*I(p.Add(a, u(f))) = 0
	B = Fn9026(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = Fn9042(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
f:
	Fn9045(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(R)
			m.ExcPending = 1
		}
		goto a
	}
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
}
func Fn41813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, q, r, g, h, s, c, e, k, t, w, x, y, z i
	var A, l, f, B, C, E, F, G, H, J, K, L, N i
	var O, P d
	var Q, R j
	_, _, _ = y, B, F
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	m.T0[q].(func(*base.Module, i))(m, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	s = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(s) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	k = 8
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = P
	t = *I(p.Add(a, u(l5)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = c + 24
		e = e + 1
		goto c
	}
a:
	return
b:
	y = Fn41850(m, l0, l1, l2, l3, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	return
d:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	if A != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(Q)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891392
	*I(p.Add(a, u(f))) = 0
	B = Fn9026(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = Fn9042(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
f:
	Fn9045(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(R)
			m.ExcPending = 1
		}
		goto a
	}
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
}
func Fn42473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, r, s, t, w, x, y, c, g, z i
	var A, B, h, C, E, F, G, b, k, l, H, I, K, L, N, O d
	var P, Q, e, R, f d
	n = base.AtomicLoad32_8u(m, i(0), i(18374752))
	if n&1 != 0 {
		goto d
	}
	o = Fn8947(m, 18374752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374744, 8))) = 4605249457297304856
	Fn8949(m, 18374752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = base.AtomicLoad32_8u(m, i(0), i(18374768))
	if s&1 != 0 {
		goto e
	}
	t = Fn8947(m, 18374768)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374760, 8))) = 4609753056924675352
	Fn8949(m, 18374768)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	h = base.F64_sub(A, B)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = h
	if base.F64_lt(base.F64_abs(h), d(1e-08)) == 0 {
		goto f
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	f = base.F64_mul(C, E)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = f
	return
a:
	return
f:
	F = *D(p.Add(a, u(l3)))
	G = *D(p.Add(a, base.MemoryEA(m, 0, 18374744, 8)))
	b = base.F64_add(base.F64_mul(F, d(0.5)), G)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	k = d(0)
	l = base.F64_abs(b)
	if base.F64_lt(l, d(1e-08)) != 0 {
		f = k
		goto b
	}
	H = *D(p.Add(a, base.MemoryEA(m, 0, 18374760, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(l, H)), d(1e-08)) != 0 {
		f = k
		goto b
	}
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	L = *D(p.Add(a, u(l5)))
	y = m.G0
	c = y - 16
	m.G0 = c
	g = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(g) {
		goto g
	}
	if u(g) < 1044381696 {
		e = b
		goto c
	}
	N = Fn11988(m, b, d(0), 0)
	a = m.M
	e = N
c:
	m.G0 = c + 16
	R = Fn9283(m, base.F64_div(e, I))
	a = m.M
	f = base.F64_div(base.F64_mul(K, L), R)
	goto b
g:
	if !(u(g) < 2146435072) {
		e = base.F64_sub(b, b)
		goto c
	}
	z = Fn11984(m, b, c)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	Q = Fn11988(m, O, P, z&1)
	a = m.M
	e = Q
	goto c
}
func Fn42474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, r, s, t, w, x, y, c, g, z i
	var A, B, h, C, E, F, G, b, k, l, H, I, K, L, N, O d
	var e, P, Q, R, f d
	n = base.AtomicLoad32_8u(m, i(0), i(18374784))
	if n&1 != 0 {
		goto d
	}
	o = Fn8947(m, 18374784)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374776, 8))) = 4605249457297304856
	Fn8949(m, 18374784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = base.AtomicLoad32_8u(m, i(0), i(18374800))
	if s&1 != 0 {
		goto e
	}
	t = Fn8947(m, 18374800)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374792, 8))) = 4609753056924675352
	Fn8949(m, 18374800)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	h = base.F64_add(A, B)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = h
	C = *D(p.Add(a, u(l3)))
	if base.F64_lt(base.F64_abs(C), d(1e-08)) == 0 {
		goto f
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	f = base.F64_div(E, F)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = f
	return
a:
	return
f:
	G = *D(p.Add(a, base.MemoryEA(m, 0, 18374776, 8)))
	b = base.F64_add(base.F64_mul(h, d(0.5)), G)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	k = d(0)
	l = base.F64_abs(b)
	if base.F64_lt(l, d(1e-08)) != 0 {
		f = k
		goto b
	}
	H = *D(p.Add(a, base.MemoryEA(m, 0, 18374792, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(l, H)), d(1e-08)) != 0 {
		f = k
		goto b
	}
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	y = m.G0
	c = y - 16
	m.G0 = c
	g = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(g) {
		goto g
	}
	if u(g) < 1044381696 {
		e = b
		goto c
	}
	K = Fn11988(m, b, d(0), 0)
	a = m.M
	e = K
c:
	m.G0 = c + 16
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Q = Fn9283(m, base.F64_div(e, I))
	a = m.M
	R = *D(p.Add(a, u(l3)))
	f = base.F64_div(base.F64_mul(P, Q), R)
	goto b
g:
	if !(u(g) < 2146435072) {
		e = base.F64_sub(b, b)
		goto c
	}
	z = Fn11984(m, b, c)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	O = Fn11988(m, L, N, z&1)
	a = m.M
	e = O
	goto c
}
func Fn43569(m *base.Module) int32 {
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
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, f, 10996116)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, k[30]))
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
func Fn43627(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, g, x, y, z, A, C, D, l, n, c, o, q, h, k, d i
	var E, r, F, s, G, K, e i
	var t, w j
	if l1 == 0 {
		goto c
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 2))))
	g = 1
	x = i(u(f)>>8) & g
	y = i(u(f&128) >> 7)
	z = i(u(f)>>6) & g
	A = i(u(f)>>4) & g
	C = i(u(f)>>5) & g
	D = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, v(u(l0))+8))
	if l != 0 {
		goto d
	}
	n = l0 + 8
	h = n
	k = n
a:
	d = Fn9012(m, 40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = w
	*J(p.Add(a, u(d))) = w
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = d
	*J(p.Add(a, v(u(d))+16)) = l1
	*I(p.Add(a, v(u(d))+8)) = h
	F = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if s == r {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = s
f:
	G = *I(p.Add(a, v(u(l0))+8))
	Fn13373(m, G, d)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = K + 1
	e = d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = D
	*B(p.Add(a, v(u(e))+28)) = b(x)
	*B(p.Add(a, v(u(e))+27)) = b(y)
	*B(p.Add(a, v(u(e))+26)) = b(z)
	*B(p.Add(a, v(u(e))+25)) = b(C)
	*B(p.Add(a, v(u(e))+24)) = b(A)
c:
	return
d:
	c = l
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(t) <= v(l1) {
		goto h
	}
	o = *I(p.Add(a, u(c)))
	if o != 0 {
		c = o
		goto b
	}
	h = c
	k = c
	goto a
i:
	h = c
	k = c + 4
	goto a
h:
	if !(v(t) < v(l1)) {
		e = c
		goto g
	}
	q = *I(p.Add(a, v(u(c))+4))
	if q != 0 {
		c = q
		goto b
	}
	goto i
e:
	return
}
func Fn44035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, c, n, F, ag, ah, G, ai, K, aj, o, ak, f, L, q, N i
	var al, r, O, s, am, an, ao, ap, aq, ar, t, as, at, au, P, av i
	var Q, aw, w, ax, g, R, x, T, ay, y, U, z, az, aA, aB, aC i
	var aD, l i
	var A, d, V, W, X, C, Y, Z, D, e, aa, ab, ac, E, ad, ae j
	_ = aB
	af = m.G0
	c = af - 736
	m.G0 = c
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14164, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	G = m.T0[ah].(func(*base.Module, i, i, i) i)(m, F, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	switch G + -1755 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if G == -1 {
		l = n
		goto b
	}
	l = 0
b:
	m.G0 = c + 736
	return l
d:
	D = *J(p.Add(a, v(u(l1))+v(k[31])))
	Q = c + 704
	aw = m.G0
	w = aw - 16
	m.G0 = w
	if -1 < D {
		e = D
		g = Q
		goto e
	}
	ax = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ax)
	e = 0 - D
	g = c + 705
e:
	R = Fn65655(m, w+15, e)
	a = m.M
	x = g + R
	if R&1 != 0 {
		goto f
	}
	y = x
	ac = e
g:
	if u(y) <= u(g) {
		goto h
	}
	U = y
	E = ac
i:
	z = U + -2
	ad = 100
	ae = base.I64_div_u_s(E, ad)
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(E-ae*ad)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(az)
	if u(g) < u(z) {
		U = z
		E = ae
		goto i
	}
h:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aA)
	m.G0 = w + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1 + 5808
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = c + 704
	aB = Fn9424(m, c+48, 11006192, c+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = c + 48
	Fn52178(m, 1756, 0, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = n
	goto b
c:
	A = *J(p.Add(a, v(u(l1))+v(k[31])))
	K = c + 704
	aj = m.G0
	o = aj - 16
	m.G0 = o
	if -1 < A {
		d = A
		f = K
		goto j
	}
	ak = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ak)
	d = 0 - A
	f = c + 705
j:
	L = Fn65655(m, o+15, d)
	a = m.M
	q = f + L
	if L&1 != 0 {
		goto k
	}
	r = q
	X = d
l:
	if u(r) <= u(f) {
		goto m
	}
	O = r
	C = X
n:
	s = O + -2
	Y = 100
	Z = base.I64_div_u_s(C, Y)
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(C-Z*Y)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(am)
	if u(f) < u(s) {
		O = s
		C = Z
		goto n
	}
m:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(an)
	m.G0 = o + 16
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = Fn52568(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1100285
	*I(p.Add(a, v(u(c))+4)) = l1 + 5808
	if au < 0 {
		goto o
	}
	P = t
p:
	*I(p.Add(a, u(c))) = P
	*I(p.Add(a, v(u(c))+8)) = c + 704
	Fn52178(m, 1755, 0, c)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		l = n
		goto b
	}
a:
	return 0
k:
	N = q + -1
	V = 10
	W = base.I64_div_u_s(d, V)
	al = base.I32_wrap_i64(d-W*V) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(al)
	r = N
	X = W
	goto l
o:
	P = at
	goto p
f:
	T = x + -1
	aa = 10
	ab = base.I64_div_u_s(e, aa)
	ay = base.I32_wrap_i64(e-ab*aa) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(ay)
	y = T
	ac = ab
	goto g
}
func Fn44058(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, f, r, d, s, t, w, x, e, y, c, g, h i
	var k, z, A, C, D, E, l, F, G i
	var H, K j
	_, _ = D, F
	n = m.G0
	b = n - 928
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	d = Fn45684(m, b+28, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 896, 1))))
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 1
	*I(p.Add(a, v(u(b))+16)) = 32768
	*I(p.Add(a, v(u(b))+20)) = b + 16
	H = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = H
	w = Fn45687(m, d, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(f))+64))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if 88 < c {
		goto f
	}
	g = c + -36
	if u(g) <= 28 {
		goto g
	}
h:
	if 10 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&1806 == 0 {
		goto a
	}
b:
	k = 1
	z = Fn25120(m, e, e+1072, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z != 0 {
		l = k
		goto i
	}
a:
	l = 0
i:
	F = Fn45685(m, d)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 928
		return l
	}
c:
	return 0
d:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn45685(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto c
e:
	if u(c+-122) < 3 {
		goto b
	}
	goto a
g:
	if i(1)<<(uint(g)%32)&268468943 == 0 {
		goto h
	}
	goto b
f:
	h = c + -89
	if 16 < u(h) {
		goto e
	}
	if i(1)<<(uint(h)%32)&122939 == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn45361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, K, k, l, d, L, n, o, q, r, b, N, O, P, Q i
	var R, s, t, w, x, y, e, S, T, U, z, V, W, A, f, X i
	var B, g, C, Y, Z, D, E, F, G, H, h, aa i
	var ab j
	_ = P
	J = m.G0
	c = J - 32
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	l = base.I32_div_s(K-k, i(56))
	d = l + 1
	if 76695845 <= u(d) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = base.I32_div_s(L-k, i(56))
	o = n << 1
	if u(d) < u(o) {
		goto c
	}
	q = d
d:
	if u(n) < 38347922 {
		goto e
	}
	r = 76695844
f:
	b = Fn45376(m, c+12, r, l, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = Fn45317(m, O, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+8))
	z = 56
	*I(p.Add(a, v(u(b))+8)) = U + z
	V = *I(p.Add(a, v(u(b))+4))
	W = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	f = W - A
	X = base.I32_div_s(f, i(-56))
	B = V + X*z
	if f == 0 {
		goto h
	}
	base.MemoryCopy(m, B, A, f)
h:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = B
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = C
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = Z
	*I(p.Add(a, v(u(b))+12)) = Y
	*I(p.Add(a, u(b))) = g
	D = *I(p.Add(a, v(u(b))+4))
	E = *I(p.Add(a, v(u(b))+8))
	if D == E {
		goto i
	}
	F = E
j:
	G = F + -56
	*I(p.Add(a, v(u(b))+8)) = G
	Fn45325(m, G)
	a = m.M
	H = *I(p.Add(a, v(u(b))+8))
	if D != H {
		F = H
		goto j
	}
i:
	h = *I(p.Add(a, u(b)))
	if h == 0 {
		goto k
	}
	aa = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, h, aa-h)
	a = m.M
k:
	m.G0 = c + 32
	return C
b:
	Fn45375(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if s == t {
		goto l
	}
	w = t
m:
	x = w + -56
	*I(p.Add(a, v(u(b))+8)) = x
	Fn45325(m, x)
	a = m.M
	y = *I(p.Add(a, v(u(b))+8))
	if s != y {
		w = y
		goto m
	}
l:
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto n
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, e, S-e)
	a = m.M
n:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
a:
	return 0
c:
	q = o
	goto d
e:
	r = q
	goto f
}
func Fn45615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, N, c, O, t, d, P, Q, f, g, w, x, R, S, T, n i
	var U, h, V, W, y, X, z, A, o, Y, C, q, D, E, Z, aa i
	var k, l, e, F, G, r, H, ab, s, K, ac i
	var ad, ae j
	L = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(L)
	*I(p.Add(a, u(c))) = l0
	if l3 == 0 {
		goto b
	}
	if u(l3) < 357913942 {
		goto d
	}
	Fn45616(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Z = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = m.G0
	k = aa - 16
	m.G0 = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == F {
		s = e
		K = l
		goto f
	}
	G = F
g:
	r = G + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = r
	Fn14656(m, k+12)
	a = m.M
	if r != e {
		G = r
		goto g
	}
	H = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	s = ab
	K = H
f:
	*I(p.Add(a, v(u(l))+4)) = e
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9018(m, s, ac-s)
	a = m.M
e:
	m.G0 = k + 16
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return
b:
	m.G0 = c + 32
	return
d:
	t = l3 * 12
	d = Fn9012(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d + t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+24)) = d
	Q = 0
	*B(p.Add(a, v(u(c))+20)) = b(Q)
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	if l1 != l2 {
		goto h
	}
	E = d
i:
	*I(p.Add(a, v(u(l0))+4)) = E
	goto b
h:
	f = l1
	g = d
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	R = base.I32_div_s(x-w, i(12))
	Fn22263(m, g, w, x, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
	Y = *I(p.Add(a, v(u(c))+28))
	C = 12
	q = Y + C
	*I(p.Add(a, v(u(c))+28)) = q
	D = f + C
	if D != l2 {
		f = D
		g = q
		goto j
	}
	E = q
	goto i
k:
	T = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 8
	U = m.G0
	h = U - 16
	m.G0 = h
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(n))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, v(u(n))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if y == z {
		goto c
	}
	A = y
l:
	o = A + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = o
	Fn14656(m, h+12)
	a = m.M
	if o != z {
		A = o
		goto l
	}
c:
	m.G0 = h + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
}
func Fn46361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, d, k, e, l, f, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H i
	var J, K, L j
	_, _ = y, G
	g = m.G0
	c = g - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l0
	base.MemoryFill(m, c+36, i(0), i(40))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = h
	*I(p.Add(a, v(u(l0))+184)) = c + 32
	*I(p.Add(a, v(u(c))+28)) = 0
	d = Fn11138(m, c+16, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn11138(m, c+4, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = Fn46839(m, l0, d, e, c+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < A {
		goto e
	}
	C = *I(p.Add(a, u(e)))
	Fn9058(m, C)
	a = m.M
e:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
f:
	if f != 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(c))+28))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(F != 0))
g:
	G = Fn46843(m, c+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.G0 = c + 80
	return f
a:
	x = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn46843(m, c+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
c:
	return 0
b:
	s = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(a, u(d)))
	Fn9058(m, w)
	a = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
d:
	o = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < q {
		goto i
	}
	r = *I(p.Add(a, u(e)))
	Fn9058(m, r)
	a = m.M
i:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto b
}
func Fn46992(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var g, q, c, r, s, h, j, t, w, k, x, y, z, l, A, C i
	var D, n, e, E, f, o, F, G, H, K, d i
	_ = A
	g = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l1
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*I(p.Add(a, v(u(c))+12)) = g
	*B(p.Add(a, v(u(c))+11)) = b(g)
	Fn46847(m, l0, c+16, c+12, c+11)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+11)))
	if s != 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = g
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	h = *I(p.Add(a, v(u(c))+12))
	if h == 0 {
		goto d
	}
	j = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 124, 4)))
	k = m.T0[w].(func(*base.Module, i) i)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		l = j
		goto e
	}
	y = Fn8999(m, k, 10282704, 10282788, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = y
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	d = j
	goto b
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	A = Fn47833(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	n = 0
	e = Fn47852(m, D, c+16, n, n, c+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	f = *I(p.Add(a, v(u(c))+4))
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		d = e
		goto b
	}
	o = Fn8999(m, f, 10282704, 10282788, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	if o != 0 {
		d = e
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	m.T0[H].(func(*base.Module, i))(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn47943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, g, f, w, x, y, z, A, C, h, D, d, E, j, F i
	var k, G, H, J, K, L, N, l, O, e, P, n, Q, o, R, T i
	var U, V, W, q, c, X, r, s, Y, Z i
	_, _, _, _ = E, J, P, U
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = t + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = g
	*I(p.Add(a, v(u(b))+340)) = g
	f = *I(p.Add(a, v(u(b))+4))
	if f == 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if w&1 == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	m.T0[y].(func(*base.Module, i))(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *I(p.Add(a, v(u(b))+48))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<2)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	j = l0 + 12
d:
	F = *I(p.Add(a, v(u(l0))+16))
	if d < 0 {
		goto e
	}
	k = d
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, h, j, k, 15060140)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+48))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	P = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	n = l0 + 28
h:
	Q = *I(p.Add(a, v(u(l0))+32))
	if e < 0 {
		goto i
	}
	o = e
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l, n, o, 15060140)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+160))
	q = *I(p.Add(a, v(u(l0))+4))
	c = Fn9012(m, 3084)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = q
	r = W + q*112
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = s
	Y = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, Y, r, s)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return c
	}
a:
	return 0
c:
	j = D
	goto d
e:
	k = F
	goto f
g:
	n = O
	goto h
i:
	o = Q
	goto j
}
func Fn47955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, j, g, t, w, x, y, z, A, k, C, e, D, l, E i
	var n, F, G, H, J, K, L, f, h, N, O, P, Q, R, T, o i
	var d, U, q, r, V, W i
	_, _ = D, H
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = s + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = j
	*I(p.Add(a, v(u(c))+340)) = j
	g = *I(p.Add(a, v(u(c))+4))
	if g == 0 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if t&1 == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 152, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, v(u(c))+48))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	l = l0 + 12
e:
	E = *I(p.Add(a, v(u(l0))+16))
	if e < 0 {
		goto f
	}
	n = e
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, k, l, n, 15060140)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+48))
	L = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if h == 0 {
		goto h
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	P = N & (O ^ -1)
	*B(p.Add(a, u(h))) = b(P)
c:
	T = *I(p.Add(a, v(u(c))+160))
	o = *I(p.Add(a, v(u(l0))+4))
	d = Fn9013(m, 3084, 9685386)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3080, 4))) = 1
	*I(p.Add(a, v(u(d))+3072)) = o
	q = T + o*112
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(d))+3076)) = r
	V = *I(p.Add(a, v(u(c))+56))
	Fn16211(m, d, V, q, r)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		return d
	}
a:
	return 0
d:
	l = C
	goto e
f:
	n = E
	goto g
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if Q != 1 {
		goto c
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(R)
	goto c
}
func Fn49206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, d, j, k, z, e, c, l, n, A, o, q, C, g, f, r i
	var s, D, E, F, t, w, x, G i
	y = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))) = b(y)
	d = 0
a:
	j = l0 + d
	if d == 192 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+7)), 0, 1))) = b(k)
	if k != 0 {
		d = d + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(l0))+2)) = h(d)
	e = j + 8
	c = 0
d:
	if c == 192 {
		goto e
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
	n = 1
	if l != 0 {
		e = e + n
		c = c + n
		goto d
	}
f:
	*H(p.Add(a, v(u(l0))+4)) = h(c)
	o = i(*H(p.Add(a, v(u(l0))+2)))
	q = 384 - (o + c)
	C = Fn9478(m, l4)
	a = m.M
	if u(C+1) <= u(q) {
		goto g
	}
	t = c
	w = o
	x = 3
h:
	G = w + t + x
	*H(p.Add(a, u(l0))) = h(G)
	return
b:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+7)), 0, 1))) = b(z)
	goto c
e:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(A)
	goto f
g:
	g = e + 1
	f = 0
i:
	if q == f {
		goto j
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		f = f + s
		goto i
	}
k:
	E = i(*H(p.Add(a, v(u(l0))+4)))
	F = i(*H(p.Add(a, v(u(l0))+2)))
	t = E
	w = F
	x = f + 4
	goto h
j:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(D)
	goto k
}
func Fn50981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, c, d, e, k, g, l, n, o, q, r, s, t, w, x i
	var y, z, f, A, B, C, D, E i
	var F, G, H j
	_, _, _ = r, A, D
	h = m.G0
	b = h - 784
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 780, 4))) = l1
	c = l2 + -1
e:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(c) <= u(l1) {
		goto f
	}
	if base.B2i32(d == 32)|base.B2i32(u(d+-9) < 5) != 0 {
		c = c + -1
		goto e
	}
f:
	e = Fn50982(m, b+28, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = Fn50983(m, b+780, l2, e, 11089168, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+780))
	if g&base.B2i32(n == l2) == 0 {
		goto g
	}
	f = g ^ 1
d:
	A = Fn50984(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 784
		return f
	}
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn50984(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
b:
	return 0
c:
	q = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	if q == 0 {
		goto h
	}
	m.ExcPending = 1
	goto a
g:
	*I(p.Add(a, v(u(b))+16)) = l0
	Fn52178(m, 3517, 0, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = 1
	goto d
h:
	m.G0 = b
	r = Fn9042(m, i(F))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	Fn52178(m, 3517, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	Fn9043(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 1
	goto d
i:
	w = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		{
			m.ExcTag = u(w)
			m.ExcVals[0] = v(G)
			m.ExcPending = 1
		}
		goto a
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
}
func Fn52107(m *base.Module, l0 int32, l1 int32) {
	var w u
	a := m.M
	var n, c, o, d, q, r, x, b, y, s, z, A, B, C, D, e i
	var f, E, F, g, h, G, t, H, K, L, k, l, N i
	var O, P, Q, R, S, T j
	_, _ = C, F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = c
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
b:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d == o {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = x
	O = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = O
	b = q
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	A = *I(p.Add(a, v(u(l1))+12))
	if z != A {
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	Q = *J(p.Add(a, v(u(l1))+16))
	if P != Q {
		goto a
	}
	B = *I(p.Add(a, u(b)))
	if B != 0 {
		goto e
	}
	C = Fn9521(m, b, 1)
	a = m.M
f:
	g = *I(p.Add(a, v(u(b))+52))
	if g != b {
		goto g
	}
	t = 0
h:
	*I(p.Add(a, v(u(l0))+148)) = t
i:
	*I(p.Add(a, v(u(b))+52)) = 0
a:
	if b != d {
		b = y
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+80))
	K = *I(p.Add(a, v(u(l0))+40))
	L = *I(p.Add(a, v(u(l1))+12))
	R = *J(p.Add(a, v(u(l1))+16))
	S = j(*U(p.Add(a, v(u(l0))+8)))
	T = base.I64_div_u_s(R, S)
	k = H + (K+-1)&(L+base.I32_wrap_i64(T))<<2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = l1
j:
	*I(p.Add(a, u(l1))) = l
	*I(p.Add(a, v(u(l1))+4)) = k
	*I(p.Add(a, u(k))) = l1
	return
c:
	N = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, u(l1))) = N
	*I(p.Add(a, v(u(l0))+88)) = l1
	return
e:
	D = *I(p.Add(a, v(u(b))+12))
	if D == 0 {
		goto k
	}
	e = b + 8
l:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != E {
		goto l
	}
	F = Fn9368(m, e, 1)
	a = m.M
k:
	goto f
g:
	h = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4))) = h
	G = *I(p.Add(a, v(u(l0))+148))
	if G != b {
		goto i
	}
	t = h + -52
	goto h
}
func Fn52375(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	a := m.M
	var ae, c, af, E, F, G, K, L, ag, ah, k, ai, l, N, n, O i
	var aj, o, P, q, ak, al, Q, r, am, s, R, t, S, an, w, T i
	var x, ao, ap, aq i
	var ar, e, y, f, g, as, z, A, d, U, V, W, C, X, Y, Z j
	var aa, ab, D, ac, ad j
	ae = m.G0
	c = ae - 528
	m.G0 = c
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	E = af&127 + -3
	if 5 < u(E) {
		e = 0
		goto b
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 11143848, 8)))
	e = ar
b:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	F = base.B2i32(v(y) < v(l0)) & base.B2i32(y != 0)
	if F != 0 {
		goto c
	}
	f = l0
d:
	if v(f) < v(e) {
		goto e
	}
	g = e
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if G < 2 {
		z = g
		goto g
	}
	as = base.I64_rem_u_s(g, base.I64_extend_i32_u(G))
	z = g - as
g:
	K = F | base.B2i32(v(e) < v(f))
	A = *J(p.Add(a, v(u(l1))+40))
	if v(z) < v(A) {
		goto h
	}
	d = z
	L = K
i:
	if l2 == 0 {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(l0 != d))
a:
	m.G0 = c + 528
	return d
c:
	f = y
	goto d
e:
	g = f
	goto f
h:
	d = A
	L = base.B2i32(v(l0) < v(A)) | K
	goto i
j:
	if L&1 == 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	ah = *I(p.Add(a, u(l1)))
	k = c + 272
	ai = m.G0
	l = ai - 16
	m.G0 = l
	if !(-1 < l0) {
	}
	N = Fn65655(m, l+15, l0)
	a = m.M
	n = k + N
	if N&1 != 0 {
		goto k
	}
	o = n
	W = l0
l:
	if u(o) <= u(k) {
		goto m
	}
	P = o
	C = W
n:
	q = P + -2
	X = 100
	Y = base.I64_div_u_s(C, X)
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(C-Y*X)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(ak)
	if u(k) < u(q) {
		P = q
		C = Y
		goto n
	}
m:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(al)
	m.G0 = l + 16
	Q = 16
	r = c + Q
	am = m.G0
	s = am - Q
	m.G0 = s
	if !(-1 < d) {
	}
	R = Fn65655(m, s+15, d)
	a = m.M
	t = r + R
	if R&1 != 0 {
		goto o
	}
	w = t
	ab = d
p:
	if u(w) <= u(r) {
		goto q
	}
	T = w
	D = ab
r:
	x = T + -2
	ac = 100
	ad = base.I64_div_u_s(D, ac)
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(D-ad*ac)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(ao)
	if u(r) < u(x) {
		T = x
		D = ad
		goto r
	}
q:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ap)
	m.G0 = s + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 16
	*I(p.Add(a, v(u(c))+4)) = c + 272
	m.T0[ag].(func(*base.Module, i, i, i))(m, 2, 81, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto s
	}
	goto a
k:
	O = n + -1
	U = 10
	V = base.I64_div_u_s(l0, U)
	aj = base.I32_wrap_i64(l0-V*U) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aj)
	o = O
	W = V
	goto l
o:
	S = t + -1
	Z = 10
	aa = base.I64_div_u_s(d, Z)
	an = base.I32_wrap_i64(d-aa*Z) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(an)
	w = S
	ab = aa
	goto p
s:
	return 0
}
func Fn52411(m *base.Module, l0 int32) {
	a := m.M
	var j, c, l, f, n, d, g, e, o, q, r, s, t, w, x, y i
	var z, A, C, h, D i
	j = m.G0
	c = j - 16
	m.G0 = c
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(l)
	f = 18402644
	*I(p.Add(a, v(u(c))+8)) = f
	Fn8039(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		h = f
		goto c
	}
	g = 18402724
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto e
	}
	if e != d {
		g = e + 16
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, u(g))) = o
	*I(p.Add(a, v(u(d))+16)) = 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18402728, 4)))
	if q != l0 {
		goto b
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+376)), 0, 4)))
	t = *I(p.Add(a, k[32]))
	if s == t {
		goto b
	}
	w = *I(p.Add(a, k[33]))
	if w != l0 {
		goto b
	}
g:
	Fn8007(m, 18402668, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, k[33]))
	if y == l0 {
		goto g
	}
b:
	*I(p.Add(a, u(l0))) = 0
	Fn9018(m, d, 24)
	a = m.M
	Fn8006(m, 18402668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+12)))
	if A != 1 {
		goto h
	}
	C = *I(p.Add(a, v(u(c))+8))
	h = C
c:
	Fn8040(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
a:
	return
}
func Fn52756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, q, r, f, c, g, s, t, w, x, k, l, y, z, A i
	var C, D, n, E, F, G i
	var o, K, L, N j
	d = 0
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = -1
	q = 256
	*H(p.Add(a, v(u(l0))+4)) = h(q)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 12884901888
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 1))) = b(d)
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = K
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = r
	*I(p.Add(a, u(l0))) = 11148780
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = f
	c = l0 + 40
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == d {
		goto b
	}
	s = *I(p.Add(a, u(l1)))
	t = m.T0[g].(func(*base.Module, i) i)(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
b:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = L
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l1))+16))
	z = m.T0[l].(func(*base.Module, i) i)(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+56)) = z
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = c
	*I(p.Add(a, v(u(l0))+76)) = 22735
	*I(p.Add(a, v(u(l0))+72)) = 22736
	return l0
a:
	return 0
d:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if n == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[n].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53374(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, j, q, O, y, P, l, Q, r, s, z, A, R, B, C, D i
	var E, F, t, S, T, n, G, d, b, e, H, V, o, W, J, K i
	var g, h, X, w, Y, L, c, Z, x, f, aa, ab, ac, ad, ae, af i
	var ag i
	_ = af
	N = m.G0
	j = N - 16
	m.G0 = j
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O+l0&3<<2)), 256, 4)))
	Fn53366(m, y, 2233)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	n = y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l0
	G = n + 4
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	H = base.I32_popcnt(b)
	if 1 < u(H) {
		goto h
	}
	o = (b + -1) & e
c:
	W = *I(p.Add(a, u(G)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(W+o<<2)), 0, 4)))
	if J == 0 {
		c = d
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		c = d
		goto a
	}
	g = K
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == h {
		goto j
	}
	if 1 < u(H) {
		goto k
	}
	w = h & (b + -1)
d:
	if w != o {
		c = d
		goto a
	}
l:
	L = *I(p.Add(a, u(g)))
	if L != 0 {
		g = L
		goto i
	}
	c = d
a:
	if c != 0 {
		goto m
	}
	x = 0
	f = n
e:
	aa = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(88), 4))), u(aa))
	ab = base.AtomicLoad32_8u(m, f, i(116))
	if ab != 1 {
		goto n
	}
	ac = 0
	base.AtomicStore32_8(m, f, i(116), ac)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	Fn57688(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = ag + 1
n:
	m.G0 = j + 16
	return x
f:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l != 0 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = Q + l0&63<<2
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn53366(m, t, 2233)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if l0 != 0 {
		n = t
		goto g
	}
	T = *I(p.Add(a, k[35]))
	x = T
	f = t
	goto e
b:
	return 0
o:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	s = *I(p.Add(a, u(l)))
	if r != s {
		goto q
	}
	B = 0
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = 2
	if B != 0 {
		goto s
	}
	E = C + l0&63<<(uint(D)%32)
t:
	F = E
	goto p
q:
	z = Fn9494(m, s, l0, (r-s)>>2)
	a = m.M
	if z != 0 {
		goto u
	}
	A = r
v:
	R = *I(p.Add(a, v(u(l))+4))
	B = base.B2i32(A != R)
	goto r
u:
	A = z
	goto v
s:
	E = C + l0&3<<(uint(D)%32) + 256
	goto t
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	x = Z
	f = n
	goto e
h:
	if u(e) < u(b) {
		o = e
		goto c
	}
	V = base.I32_rem_u_s(e, b)
	o = V
	goto c
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Y != e {
		goto l
	}
	c = g
	goto a
k:
	if u(h) < u(b) {
		w = h
		goto d
	}
	X = base.I32_rem_u_s(h, b)
	w = X
	goto d
}
func Fn53439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, b, d, o, e, q, r, s, f, t, g, z, h, w, k i
	var l, A, x, B, C, y, D, E i
	var F, G j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = F
	l = c + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	y = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9706628
	Fn9040(m, y, 9706744, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = Fn9036(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706648
	Fn9040(m, x, 9706704, 3542)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn53452(m)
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
	d = c - b
	o = d >> 3
	e = o + 1
	if 536870912 <= u(e) {
		goto f
	}
	q = n - b
	r = q >> 2
	if u(e) < u(r) {
		goto g
	}
	s = e
h:
	if u(q) < 2147483640 {
		goto i
	}
	f = 536870911
j:
	if 536870912 <= u(f) {
		goto e
	}
	t = f << 3
	g = Fn9055(m, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = g + d
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = G
	w = h - o<<3
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, w, b, d)
k:
	*I(p.Add(a, v(u(l0))+8)) = g + t
	k = h + 8
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = w
	if b == 0 {
		l = k
		goto b
	}
	Fn9058(m, b)
	a = m.M
	l = k
	goto b
g:
	s = r
	goto h
i:
	f = s
	goto j
a:
	return
}
func Fn53518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, c, q, h, r, e, s, g, t, k, l, f, w, x, n i
	var y, z, A, C, D, E, F, G, H, K, L, N i
	var O, P j
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	c = Fn9782(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = h
	if l3 == h {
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
func Fn53961(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, k, N, l, O, P, n, b, c, o, q, r, Q, d, s, R i
	var t, S, w, e, T, x, y, z, U, V, A, f, g, C, D, W i
	var X, Y, Z, E, F, aa, ab, G, J, h, K i
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if L&4 != 0 {
		goto c
	}
	k = 1047552
d:
	N = *I(p.Add(a, v(u(l0))+40))
	l = k & N
	O = *I(p.Add(a, v(u(l0))+20))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 1))))
	if P&1 == 0 {
		goto e
	}
	if l != 0 {
		goto f
	}
	return 5
c:
	k = 1072693248
	goto d
a:
	return i(j(h)+j(K<<(uint(base.B2i32(127 < u(h)))%32))) + 6
g:
	f = 0
	g = f
	C = f
	D = f
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+g)), 0, 4)))
	Y = Fn53940(m, X, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	E = Y + C
	F = D + 1
	aa = *I(p.Add(a, v(u(l0))+40))
	ab = i(*B(p.Add(a, v(u(l0))+47)))
	if ab&4 != 0 {
		goto i
	}
	G = 10
j:
	J = i(u(aa)>>(uint(G)%32)) & 1023
	if u(F) < u(J) {
		g = g + 12
		C = E
		D = F
		goto h
	}
	h = E
	K = J
	goto a
f:
	b = 0
	c = b
	o = 5
	q = b
	r = b
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Q+c)), 0, 4)))
	s = Fn53940(m, d, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	t = s + o
	if s != 0 {
		e = t
		goto l
	}
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 2))))
	if S&65408 != 0 {
		goto m
	}
	w = 1
n:
	e = w + t
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	x = 1
	y = i(u(T^-1)>>8)&x + q
	z = r + x
	U = *I(p.Add(a, v(u(l0))+40))
	V = i(*B(p.Add(a, v(u(l0))+47)))
	if V&4 != 0 {
		goto o
	}
	A = 10
p:
	if u(z) < u(i(u(U)>>(uint(A)%32))&1023) {
		c = c + 12
		o = e
		q = y
		r = z
		goto k
	}
	return i(u(y+7)>>3) + e
e:
	if l != 0 {
		goto g
	}
	n = 0
	h = n
	K = n
	goto a
b:
	return 0
m:
	w = 2
	goto n
o:
	A = 20
	goto p
i:
	G = 20
	goto j
}
func Fn54199(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, c, r, s, t, w, x, y, f, z, A, B, C i
	var D, g, d, E, F, h, G, H, e, J, K, L, N, O, P, k i
	var l, Q, R i
	var T, U j
	_, _ = L, Q
	n = m.G0
	b = n - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1028, 4)))
	*I(p.Add(a, v(u(b))+12)) = c
	base.MemoryFill(m, b+16, i(0), i(40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, v(u(c))+184)) = b + 12
	*I(p.Add(a, v(u(b))+56)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 304, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 4)))
	T = m.T0[A].(func(*base.Module, i) j)(m, f+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn46977(m, c, T, b+60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	d = *I(p.Add(a, v(u(b))+60))
	if C|base.B2i32(d == g) != 0 {
		l = g
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	h = d + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	e = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if P < 0 {
		goto d
	}
	k = e
e:
	l = k
c:
	Q = Fn46843(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.G0 = b + 64
	return l
a:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn46843(m, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
b:
	return 0
d:
	k = O
	goto e
}
func Fn54204(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, c, r, s, t, w, x, y, f, z, A, B, C i
	var D, g, d, E, F, h, G, H, e, J, K, L, N, O, P, k i
	var l, Q, R i
	var T, U j
	_, _ = L, Q
	n = m.G0
	b = n - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1028, 4)))
	*I(p.Add(a, v(u(b))+12)) = c
	base.MemoryFill(m, b+16, i(0), i(40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, v(u(c))+184)) = b + 12
	*I(p.Add(a, v(u(b))+56)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	T = m.T0[A].(func(*base.Module, i) j)(m, f+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn46977(m, c, T, b+60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	d = *I(p.Add(a, v(u(b))+60))
	if C|base.B2i32(d == g) != 0 {
		l = g
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	h = d + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	e = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if P < 0 {
		goto d
	}
	k = e
e:
	l = k
c:
	Q = Fn46843(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.G0 = b + 64
	return l
a:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn46843(m, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
b:
	return 0
d:
	k = O
	goto e
}
func Fn54491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, c, q, l, r, s, d, t, w, x, y, z, A, B, C i
	var e, f, g, h, k, n, D, E, F, G, H, J, K, L, N, O i
	var P i
	var Q j
	_, _, _, _, _, _, _, _ = r, w, z, B, E, H, L, O
	o = m.G0
	b = o - 160
	m.G0 = b
	c = Fn52838(m, b+8, 3, 11860)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	l = c + 4
	r = Fn9639(m, l, 1510634, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn54261(m, l, l2+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9639(m, d, 1524434, 10)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	z = Fn54262(m, d, y+20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9639(m, d, 1526006, 7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = 24
	g = 65280
	h = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e<<(uint(f)%32) | e&g<<(uint(h)%32) | (i(u(e)>>(uint(h)%32))&g | i(u(e)>>(uint(f)%32)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 4)))
	*I(p.Add(a, u(b))) = k<<(uint(f)%32) | k&g<<(uint(h)%32) | (i(u(k)>>(uint(h)%32))&g | i(u(k)>>(uint(f)%32)))
	n = Fn59032(m, d, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9639(m, n, 1512023, 12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	H = Fn8123(m, n, (G+-1)&l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	O = Fn59015(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = b + 160
		return
	}
b:
	return
a:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn59015(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
}
func Fn54949(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var t, c, l, w, n, o, e, x, y, q, d, h, z, f, r, s i
	var A, C, D, g, E, F, G, H, K, L i
	var N j
	_ = K
	t = m.G0
	c = t - 16
	m.G0 = c
	l = -2
	if l0 == l {
		e = l
		goto b
	}
	w = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	o = base.I32_div_u_s(l0, n)
	e = o + base.B2i32(l0-o*n != w)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2839
	*I(p.Add(a, v(u(c))+8)) = 504076
	N = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = N
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18408732, 4)))
	Fn52839(m, x, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = 0
	d = *I(p.Add(a, k[36]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = l1
	*B(p.Add(a, v(u(d))+40)) = b(base.B2i32(e != q))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if h == q {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = z
	r = h
d:
	switch e + 2 {
	case 0, 2:
		goto e
	default:
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 1
	s = r + -1
	if s != 0 {
		f = f + 48
		r = s
		goto d
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = 0
	*I(p.Add(a, v(u(d))+60)) = h
	A = *I(p.Add(a, v(u(d))+32))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	g = *I(p.Add(a, k[36]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(D))
	E = base.AtomicLoad32_8u(m, g, i(28))
	if E != 1 {
		goto g
	}
	F = 0
	base.AtomicStore32_8(m, g, i(28), F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = L + 1
g:
	m.G0 = c + 16
	return
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4))) = e
	goto f
}
func Fn55257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, d, o, e, f, q, g, r, s, t, c, C, D, E, w i
	var x, h, y, z, j, k, l, A, B, F i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u((n-b)>>2) < u(l1) {
		goto b
	}
	if l1 == 0 {
		o = b
		goto c
	}
	d = l1 << 2
	if d == 0 {
		goto d
	}
	base.MemoryFill(m, b, i(0), d)
d:
	o = b + d
c:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
b:
	e = *I(p.Add(a, u(l0)))
	f = b - e
	q = f >> 2
	g = q + l1
	if 1073741824 <= u(g) {
		goto e
	}
	r = n - e
	s = r >> 1
	if u(g) < u(s) {
		goto f
	}
	t = g
g:
	if u(r) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c == 0 {
		h = 0
		y = e
		z = q
		j = f
		goto j
	}
	C = Fn55195(m, l0, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	x = E - w
	h = C
	y = w
	z = x >> 2
	j = x
j:
	k = h + f
	l = l1 << 2
	if l == 0 {
		goto k
	}
	base.MemoryFill(m, k, i(0), l)
k:
	A = k - z<<2
	if j == 0 {
		goto l
	}
	base.MemoryCopy(m, A, y, j)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	*I(p.Add(a, v(u(l0))+4)) = k + l
	B = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	if B == 0 {
		goto m
	}
	Fn9058(m, B)
	a = m.M
m:
	return
e:
	Fn55196(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = s
	goto g
h:
	c = t
	goto i
a:
	return
}
func Fn55355(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, l, n, c, o, q, r, s, t, w i
	var x, y, z, A, C, d, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R, S, T i
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = base.AtomicLoad32_8u(m, f, i(4))
	switch g + -2 {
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
	default:
	case 6:
		goto k
	}
	Fn58989(m, 0, 509275, 2185)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = Fn55350(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	return S
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	return P
j:
	J = *I(p.Add(a, u(l0)))
	K = Fn55351(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
i:
	d = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 33, 1))))
	if E&8 != 0 {
		goto l
	}
	Fn58989(m, 1465141, 509275, 2169)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	z = *I(p.Add(a, u(l0)))
	A = Fn55343(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return A
g:
	c = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 1))))
	if q != 1 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if s&64 == 0 {
		goto e
	}
	Fn58989(m, 1465697, 509275, 2160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	b = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 1))))
	if j != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 1))))
	if l&64 == 0 {
		goto c
	}
	Fn58989(m, 1465697, 509275, 2155)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn55349(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
l:
	G = Fn55348(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
d:
	return 0
}
func Fn55372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, d, o, e, f, q, g, r, s, t, c, C, D, E, w i
	var x, h, y, z, j, k, l, A, B, F i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u((n-b)>>2) < u(l1) {
		goto b
	}
	if l1 == 0 {
		o = b
		goto c
	}
	d = l1 << 2
	if d == 0 {
		goto d
	}
	base.MemoryFill(m, b, i(0), d)
d:
	o = b + d
c:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
b:
	e = *I(p.Add(a, u(l0)))
	f = b - e
	q = f >> 2
	g = q + l1
	if 1073741824 <= u(g) {
		goto e
	}
	r = n - e
	s = r >> 1
	if u(g) < u(s) {
		goto f
	}
	t = g
g:
	if u(r) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c == 0 {
		h = 0
		y = e
		z = q
		j = f
		goto j
	}
	C = Fn54017(m, l0, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	x = E - w
	h = C
	y = w
	z = x >> 2
	j = x
j:
	k = h + f
	l = l1 << 2
	if l == 0 {
		goto k
	}
	base.MemoryFill(m, k, i(0), l)
k:
	A = k - z<<2
	if j == 0 {
		goto l
	}
	base.MemoryCopy(m, A, y, j)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	*I(p.Add(a, v(u(l0))+4)) = k + l
	B = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	if B == 0 {
		goto m
	}
	Fn9058(m, B)
	a = m.M
m:
	return
e:
	Fn54018(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = s
	goto g
h:
	c = t
	goto i
a:
	return
}
func Fn55622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, f, c, o, q, g, r, s, t, w, x, y, z i
	var A, B, C, h, d, D, E, F, G, H, K, L, N i
	var O, P j
	_, _ = B, L
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 329
	*I(p.Add(a, v(u(b))+8)) = 504916
	O = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = O
	Fn52839(m, l0+20, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if e == f {
		d = 0
		goto b
	}
	c = e
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = m.T0[q].(func(*base.Module, i, i) i)(m, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if g != 0 {
		d = g
		goto b
	}
	h = c + 4
	if h != f {
		c = h
		goto c
	}
	d = 0
b:
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(D))
	E = base.AtomicLoad32_8u(m, l0, i(48))
	if E != 1 {
		goto e
	}
	F = 0
	base.AtomicStore32_8(m, l0, i(48), F)
	G = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = N + 1
e:
	m.G0 = b + 16
	return d
a:
	return 0
d:
	s = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(48))
	if w != 1 {
		goto g
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(48), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = C + 1
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, y, b, d, n, e, o, q, r, f, s, g, z, h, A i
	var t, j, k, B, w, C, D, x, E, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	k = c + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	x = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706648
	Fn9040(m, w, 9706704, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn56237(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	d = c - b
	n = d >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto f
	}
	o = l - b
	q = o >> 1
	if u(e) < u(q) {
		goto g
	}
	r = e
h:
	if u(o) < 2147483644 {
		goto i
	}
	f = 1073741823
j:
	if 1073741824 <= u(f) {
		goto e
	}
	s = f << 2
	g = Fn9055(m, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = g + d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	t = h - n<<2
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, t, b, d)
k:
	*I(p.Add(a, v(u(l0))+8)) = g + s
	j = h + 4
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = t
	if b == 0 {
		k = j
		goto b
	}
	Fn9058(m, b)
	a = m.M
	k = j
	goto b
g:
	r = q
	goto h
i:
	f = r
	goto j
a:
	return
}
func Fn56782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, k, c, l, n, t, d, e, w, x, y, f, z, A i
	var g, C, D, E, F, G, H, K, L, o, N, O, P, Q, R, S i
	var q, T, U, h, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah j
	_, _ = C, E
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	c = l0 + 8
	l = 1
	Fn57558(m, c, l)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	t = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1100, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n<<2+e)), 14862256, 1))))
	if w != l {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1108)) = e
c:
	if e != 2 {
		f = d
		goto b
	}
	if n != 2 {
		f = d
		goto b
	}
	Fn57556(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+1108)) = 2
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	f = y
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1116, 4))) = z
	if l2 != 0 {
		goto d
	}
	Fn58989(m, 1084014, 506663, 215)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 218
	*I(p.Add(a, v(u(b))+8)) = 506663
	ah = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ah
	g = 0
	C = Fn53750(m, k, k+8, 2, g, g, b, c, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn56777(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn56778(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1152, 4)))
	o = l0 + 8
	Fn57541(m, K+42, L, 4, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+1148))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	if S&16384 != 0 {
		goto e
	}
	q = 10
f:
	Fn57541(m, P+24, q, 2, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn56784(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	W = *I(p.Add(a, v(u(h))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = Fn56642(m, W, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	Fn57541(m, V+Z+16, ab-ac, 4, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+1152))
	*I(p.Add(a, v(u(l0))+1144)) = ae
	Fn57561(m, c)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		ag = *I(p.Add(a, v(u(l0))+4))
		m.G0 = b + 16
		return ag
	}
a:
	return 0
e:
	q = 18
	goto f
}
func Fn56792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, y, b, d, n, e, o, q, r, f, s, g, z, h, A i
	var t, j, k, B, w, C, D, x, E, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	k = c + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	x = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706648
	Fn9040(m, w, 9706704, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn56796(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	d = c - b
	n = d >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto f
	}
	o = l - b
	q = o >> 1
	if u(e) < u(q) {
		goto g
	}
	r = e
h:
	if u(o) < 2147483644 {
		goto i
	}
	f = 1073741823
j:
	if 1073741824 <= u(f) {
		goto e
	}
	s = f << 2
	g = Fn9055(m, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = g + d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	t = h - n<<2
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, t, b, d)
k:
	*I(p.Add(a, v(u(l0))+8)) = g + s
	j = h + 4
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = t
	if b == 0 {
		k = j
		goto b
	}
	Fn9058(m, b)
	a = m.M
	k = j
	goto b
g:
	r = q
	goto h
i:
	f = r
	goto j
a:
	return
}
func Fn57035(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, e, o, c, q, f, g, r, d, s, h, t, w, x i
	var y, z, A, B, C, D i
	var E j
	_ = A
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 6261
	*I(p.Add(a, v(u(b))+24)) = 512797
	E = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = E
	Fn52839(m, l0, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = Fn9055(m, 2496)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e&7 != 0 {
		goto b
	}
	c = 0
c:
	*I(p.Add(a, v(u(b))+20)) = e + c
	Fn57036(m, l0+140, b+20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 312
	if f != 2496 {
		c = f
		goto c
	}
	g = Fn9055(m, 448)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g&7 != 0 {
		goto d
	}
	d = 0
e:
	*I(p.Add(a, v(u(b))+20)) = g + d
	Fn57036(m, l0+152, b+20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = d + 56
	if h != 448 {
		d = h
		goto e
	}
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(28))
	if w != 1 {
		goto f
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(28), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = B + 1
f:
	m.G0 = b + 32
	return
a:
	return
b:
	Fn58989(m, 1425640, 512797, 6271)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1425640, 512797, 6280)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, f, g, b, h, k, l, n, o, q, r, s, t, w, d i
	var x, y, z, A, B, C, D, E, F i
	var G j
	_, _, _, _ = n, s, C, E
	e = m.G0
	c = e - 144
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn58989(m, 0, 510431, 723)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 144
	return
f:
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < z {
		goto g
	}
	A = *I(p.Add(a, v(u(b))+36))
	B = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, A, B&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	C = Fn8423(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8075(m, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	Fn57450(m, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
e:
	b = Fn15420(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn9639(m, b, 257865, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn8123(m, k, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn15195(m, l0, b+4, c+143)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto f
a:
	return
b:
	r = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = Fn15421(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn57336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, F i
	var d, G, c, H, K, L j
	_, _ = w, D
	e = m.G0
	b = e - 32
	m.G0 = b
	Fn57083(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < d {
		c = d
		goto b
	}
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	c = G
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1306
	*I(p.Add(a, v(u(b))+24)) = 513418
	H = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = H
	Fn52839(m, l0+2820, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1307
	*I(p.Add(a, v(u(b))+16)) = 513418
	K = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, l0+1224, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	L = base.I64_div_u_s(c, j(496))
	l = Fn57333(m, l0, l1, c+L<<4+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(1252))
	if q != 1 {
		goto c
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(1252), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = x + 1
c:
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2820), 4))), u(y))
	z = base.AtomicLoad32_8u(m, l0, i(2848))
	if z != 1 {
		goto d
	}
	A = 0
	base.AtomicStore32_8(m, l0, i(2848), A)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2824, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = E + 1
d:
	Fn57085(m, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn57747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, y, b, z, A, C, h, D, E, j, F, G, H, J, K i
	var c, k, l, n, d, o, q, r, L, N, e, s, t, w, O, P i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f&1073741824 != 0 {
		goto a
	}
	g = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 41, 1))))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	if C < g {
		goto c
	}
	h = -125
d:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	E = i(*B(p.Add(a, v(u(b))+46)))
	j = 8
	F = *I(p.Add(a, v(u(l2))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2+j+F<<2)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	K = base.I32_div_u_s(H&63*J, i(100))
	if u(z<<8|A+h-(f&1073741823+D+E<<(uint(j)%32)+G&268435455)) < u(K) {
		goto b
	}
	c = *I(p.Add(a, v(u(b))+12))
	k = 24
	l = 65280
	n = 8
	if c<<(uint(k)%32)|c&l<<(uint(n)%32)|(i(u(c)>>(uint(n)%32))&l|i(u(c)>>(uint(k)%32))) != -1 {
		goto e
	}
	d = *I(p.Add(a, v(u(b))+8))
	o = 24
	q = 65280
	r = 8
	if d<<(uint(o)%32)|d&q<<(uint(r)%32)|(i(u(d)>>(uint(r)%32))&q|i(u(d)>>(uint(o)%32))) == -1 {
		goto b
	}
e:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 54, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if 1 < u(L<<8|N) {
		goto a
	}
b:
	e = *I(p.Add(a, v(u(b))+4))
	s = 24
	t = 65280
	w = 8
	O = *I(p.Add(a, v(u(l0))+28))
	if e<<(uint(s)%32)|e&t<<(uint(w)%32)|(i(u(e)>>(uint(w)%32))&t|i(u(e)>>(uint(s)%32))) != O {
		x = g
		goto f
	}
a:
	Fn57713(m, l1, l0, l2, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	x = 1
f:
	return x
c:
	h = -120
	goto d
g:
	return 0
}
func Fn57882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, q, h, c, r, s, f, t, g, w, l, x, e, y i
	var z, A, C, D, E, F, G, H i
	var K j
	_ = E
	n = m.G0
	d = n - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 237
	*I(p.Add(a, v(u(d))+8)) = 513991
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	K = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = K
	Fn52839(m, o, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	h = l0 + 60
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 0
	*I(p.Add(a, v(u(l0))+52)) = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if r&-2 != 2 {
		goto e
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if s == 1 {
		goto f
	}
	f = 1
	*B(p.Add(a, v(u(c))+52)) = b(f)
	*I(p.Add(a, v(u(c))+48)) = 0
	t = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = t
	g = *I(p.Add(a, v(u(c))+44))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	*I(p.Add(a, v(u(g))+44)) = w + f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	*I(p.Add(a, v(u(l))+96)) = x + f
	*I(p.Add(a, v(u(c))+56)) = c
d:
	e = *I(p.Add(a, v(u(l0))+48))
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(y))
	z = base.AtomicLoad32_8u(m, e, i(28))
	if z != 1 {
		goto g
	}
	A = 0
	base.AtomicStore32_8(m, e, i(28), A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = F + 1
g:
	m.G0 = d + 16
	return c
a:
	return 0
e:
	Fn58989(m, 0, 513991, 261)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 368105, 513991, 254)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = l1 + 80
	goto c
}
func Fn57916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, n, a, e, o, f, g, q, r, s, j, h, w, k, l, t i
	var x, c i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a = n & 255
	if u(a) < 6 {
		goto d
	}
	if u(a+-12) < 2 {
		goto d
	}
	g = a + -3
b:
	if u(g) < 2 {
		goto c
	}
	q = i(u(d&1024) >> 10)
g:
	if a != 5 {
		goto h
	}
	if q != 0 {
		goto c
	}
h:
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = r & 255
	l = r
e:
	t = 0
	if a != k {
		c = t
		goto a
	}
	if a != 6 {
		goto f
	}
	x = *I(p.Add(b, v(u(l1))+4))
	if (x^d)&512 != 0 {
		c = t
		goto a
	}
	c = base.B2i32((l^n)&16776960 == 0)
a:
	return c
f:
	return 1
c:
	s = 1
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = j & 255
	if u(h+-3) < 2 {
		c = s
		goto a
	}
	if h != 5 {
		k = h
		l = j
		goto e
	}
	w = *I(p.Add(b, v(u(l1))+4))
	if w&1024 != 0 {
		c = s
		goto a
	}
	k = h
	l = j
	goto e
d:
	e = a + -3
	if u(e) < 2 {
		goto c
	}
	if a != 5 {
		goto i
	}
	if d&1024 != 0 {
		q = 1
		goto g
	}
i:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if u(f) < 6 {
		goto j
	}
	if 1 < u(f+-12) {
		g = e
		goto b
	}
j:
	if u(f+-3) < 2 {
		g = e
		goto b
	}
	if f != 5 {
		goto k
	}
	if o&1024 != 0 {
		g = e
		goto b
	}
k:
	if l2 == 0 {
		goto f
	}
	return base.B2i32((o^d)&2147418112 == 0)
}
func Fn58263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, n, o, q, b, e, f, g, r, h, s, t, w, x, k i
	var y, z, A, B, l, C, D, E, F i
	var G j
	_ = n
	c = m.G0
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = d
	*I(p.Add(a, v(u(l0))+44)) = 24134
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+28)) = 24135
	*I(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, v(u(l0))+12)) = 24136
	*I(p.Add(a, u(l0))) = 0
	base.MemoryFill(m, l0+56, i(0), i(52))
	n = Fn58196(m, l0+112, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		F = base.I32_div_u_s(i(2097152), l2)
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = base.I64_extend_i32_u(F)
		return l0
	}
	q = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b = l0 + 64
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	Fn9058(m, e)
	a = m.M
b:
	f = *I(p.Add(a, v(u(b))+12))
	if f == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+16)) = f
	Fn9058(m, f)
	a = m.M
c:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = g
	Fn9058(m, g)
	a = m.M
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+36))
	m.T0[h].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
e:
	x = *I(p.Add(a, v(u(l0))+32))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if k == 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(l0))+20))
	m.T0[k].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
g:
	B = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if l == 0 {
		goto i
	}
	C = *I(p.Add(a, v(u(l0))+4))
	m.T0[l].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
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
func Fn58558(m *base.Module) {
	a := m.M
	var g, c, h, l, n, o, q, r, s, e, t, w, x, y, z, A i
	var C, D, E, f, F, d, G, H, K, L, N, O, P, Q i
	var R j
	_, _ = A, L
	g = m.G0
	c = g - 16
	m.G0 = c
	Fn58886(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 2 < u(l) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 599
	*I(p.Add(a, v(u(c))+8)) = 338297
	R = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = R
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, n+440, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, k[37]))
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(544), 4)))))
	e = *I(p.Add(a, k[37]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 49856, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(440), 4))), u(q))
	w = base.AtomicLoad32_8u(m, e, i(468))
	if w != 1 {
		goto c
	}
	x = 0
	base.AtomicStore32_8(m, e, i(468), x)
	y = *I(p.Add(a, v(u(e))+444))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = C + 1
c:
	if s == t {
		goto b
	}
	Fn58789(m, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	Fn58886(m, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 18516756
	F = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18516760, 4)))
	if d == F {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn58860(m, f, G)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn58860(m, f, H)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn58932(m, d+20, K)
	a = m.M
	Fn9058(m, d)
	a = m.M
d:
	L = 0
	*I(p.Add(a, k[38])) = 18516760
	*J(p.Add(a, base.MemoryEA(m, 0, 18516760, 8))) = 0
	N = *I(p.Add(a, k[39]))
	Fn58559(m, N, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, k[40]))
	if 3 < u(P) {
		goto e
	}
	Q = 1
	*B(p.Add(a, k[41])) = b(Q)
e:
	m.G0 = c + 16
	return
a:
	return
}
func Fn58731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, l, n, o, q, D, d, r, s, t, e, w, E, c, x i
	var y, F, z, f, G, A, B, g, C, h, H i
	var K, L, N, O, P, Q j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(b) {
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = K
	l = 16
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = L
	n = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = N
	h = b + 24
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn58733(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *I(p.Add(a, u(l0)))
	q = b - o
	D = base.I32_div_s(q, i(24))
	d = D + 1
	if 178956971 <= u(d) {
		goto d
	}
	r = base.I32_div_s(k-o, i(24))
	s = r << 1
	if u(d) < u(s) {
		goto e
	}
	t = d
f:
	if u(r) < 89478485 {
		goto g
	}
	e = 178956970
h:
	w = Fn58732(m, l0, e, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = w + q
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
	x = 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = P
	y = 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = Q
	F = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	f = F - z
	G = base.I32_div_s(f, i(-24))
	A = c + G*24
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, f)
i:
	B = 24
	*I(p.Add(a, v(u(l0))+8)) = w + e*B
	g = c + B
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	if C == 0 {
		h = g
		goto a
	}
	Fn9058(m, C)
	a = m.M
	h = g
	goto a
e:
	t = s
	goto f
g:
	e = t
	goto h
b:
	return
}
func Fn58899(m *base.Module, l0 int32) {
	c := m.M
	var e, z, a, l, n, A, C, o, D, q, r, E, F, G, K, L i
	var N, O, k, f, s, t, P, Q, R, w, x, S, T, V, y, W i
	var X, Y, Z, aa, ab i
	var g, d, ac j
	_, _, _, _, _, _ = A, E, P, S, Y, aa
	e = 0
	z = m.G0
	a = z - 1136
	m.G0 = a
	l = a + 8
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a+16)), 0, 4))) = e
	n = a + 20
	*I(p.Add(c, u(l))) = n
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 540, 4))) = e
	*J(p.Add(c, v(u(a))+532)) = g
	*I(p.Add(c, v(u(a))+4)) = n
	A = 12
	C = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, a, i(12), 4)))))
	o = 1
	D = C + o
	atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a, i(12), 4))), u(D))
	q = a + 552
	*J(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a+560)), 0, 4))) = e
	r = a + 564
	*I(p.Add(c, u(q))) = r
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 544, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1084, 4))) = e
	*J(p.Add(c, v(u(a))+1076)) = g
	*I(p.Add(c, v(u(a))+548)) = r
	E = 556
	F = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, a, i(556), 4)))))
	G = F + o
	atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a, i(556), 4))), u(G))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1092, 4))) = e
	*B(p.Add(c, v(u(a))+1090)) = b(e)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1104, 4))) = e
	K = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if K != 0 {
		goto a
	}
	L = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if L != 0 {
		goto a
	}
	N = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if N != 0 {
		goto a
	}
	O = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if O != 0 {
		goto a
	}
	y = 0
c:
	Fn58897(m, l0, y)
	c = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	aa = Fn53157(m, a)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.G0 = a + 1136
	return
d:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Y = Fn53157(m, a)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
b:
	return
a:
	k = 1
	f = 0
	d = 0
	*J(p.Add(c, v(u(a))+544)) = d
	s = a + 552
	*J(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 1120, 8))) = d
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1128, 1))) = b(k)
	*I(p.Add(c, v(u(a))+1084)) = f
	*J(p.Add(c, v(u(a))+1076)) = d
	t = a + 564
	*I(p.Add(c, v(u(a))+548)) = t
	*I(p.Add(c, base.MemoryEA(m, v(u(a+560)), 0, 4))) = f
	*I(p.Add(c, u(s))) = t
	P = 556
	Q = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, a, i(556), 4)))))
	R = Q + k
	atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a, i(556), 4))), u(R))
	*J(p.Add(c, u(a))) = d
	w = a + 8
	*J(p.Add(c, base.MemoryEA(m, v(u(w)), 0, 8))) = d
	*I(p.Add(c, v(u(a))+540)) = f
	*J(p.Add(c, v(u(a))+532)) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a+16)), 0, 4))) = f
	x = a + 20
	*I(p.Add(c, v(u(a))+4)) = x
	*I(p.Add(c, u(w))) = x
	S = 12
	T = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, a, i(12), 4)))))
	V = T + k
	atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a, i(12), 4))), u(V))
	*J(p.Add(c, v(u(a))+1104)) = 12231
	*J(p.Add(c, v(u(a))+1096)) = d
	*H(p.Add(c, v(u(a))+1088)) = h(f)
	*B(p.Add(c, v(u(a))+1090)) = b(f)
	*I(p.Add(c, v(u(a))+1112)) = a
	Fn57559(m, a)
	c = m.M
	y = a
	goto c
}
func Fn58916(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, t, e, f, b, w, x, y, g, h, l, z, n i
	var A, B, C, o, D, d, E, F, G, H, K, L, N, O i
	var P j
	_, _ = B, L
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 599
	*I(p.Add(a, v(u(c))+8)) = 338297
	P = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = P
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, r+440, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	e = *I(p.Add(a, k[37]))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 4)))
	if f == t {
		d = e
		goto c
	}
	b = f
d:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(64), 4)))))
	if 3 <= u(w+-2) {
		goto e
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(64), 4)))))
	if x != 3 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	if y == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 388, 4)))
	if g != 0 {
		l = g
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 392, 4)))
	if h == 0 {
		goto b
	}
	l = h
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if z&-3 == 5 {
		n = 1
		goto h
	}
b:
	n = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	B = Fn14836(m, l0, A, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if o != 0 {
		b = o
		goto d
	}
	D = *I(p.Add(a, k[37]))
	d = D
c:
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(440), 4))), u(E))
	F = base.AtomicLoad32_8u(m, d, i(468))
	if F != 1 {
		goto i
	}
	G = 0
	base.AtomicStore32_8(m, d, i(468), G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = N + 1
i:
	m.G0 = c + 16
	return 0
a:
	return 0
e:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, y, b, d, n, e, o, q, r, f, s, g, z, h, A i
	var t, j, k, B, w, C, D, x, E, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	k = c + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	x = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706648
	Fn9040(m, w, 9706704, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58931(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	d = c - b
	n = d >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto f
	}
	o = l - b
	q = o >> 1
	if u(e) < u(q) {
		goto g
	}
	r = e
h:
	if u(o) < 2147483644 {
		goto i
	}
	f = 1073741823
j:
	if 1073741824 <= u(f) {
		goto e
	}
	s = f << 2
	g = Fn9055(m, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = g + d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	t = h - n<<2
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, t, b, d)
k:
	*I(p.Add(a, v(u(l0))+8)) = g + s
	j = h + 4
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = t
	if b == 0 {
		k = j
		goto b
	}
	Fn9058(m, b)
	a = m.M
	k = j
	goto b
g:
	r = q
	goto h
i:
	f = r
	goto j
a:
	return
}
func Fn58928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, y, b, d, n, e, o, q, r, f, s, g, z, h, A i
	var t, j, k, B, w, C, D, x, E, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	k = c + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	x = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706648
	Fn9040(m, w, 9706704, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58929(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	d = c - b
	n = d >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto f
	}
	o = l - b
	q = o >> 1
	if u(e) < u(q) {
		goto g
	}
	r = e
h:
	if u(o) < 2147483644 {
		goto i
	}
	f = 1073741823
j:
	if 1073741824 <= u(f) {
		goto e
	}
	s = f << 2
	g = Fn9055(m, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = g + d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	t = h - n<<2
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, t, b, d)
k:
	*I(p.Add(a, v(u(l0))+8)) = g + s
	j = h + 4
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = t
	if b == 0 {
		k = j
		goto b
	}
	Fn9058(m, b)
	a = m.M
	k = j
	goto b
g:
	r = q
	goto h
i:
	f = r
	goto j
a:
	return
}
func Fn59156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, l, s, t, w, x, n, y, z, A, o, f, C, D, E i
	var F, g i
	var c, d, k, G, q, K, L, N j
	e = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < r {
		g = e
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if l < 1 {
		goto e
	}
	*I(p.Add(a, u(l1))) = l
	g = e
c:
	return base.I32_extend8_s(g)
e:
	s = i(*B(p.Add(a, v(u(l0))+256)))
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn59157(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	n = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	c = m.T0[z].(func(*base.Module, i) j)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+96)) = c
	d = 0
	*J(p.Add(a, v(u(l0))+88)) = d
	*J(p.Add(a, v(u(l0))+48)) = c
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, v(u(l0))+24)) = c
	*J(p.Add(a, v(u(l0))+80)) = c
	*J(p.Add(a, v(u(l0))+72)) = d
	*J(p.Add(a, v(u(l0))+64)) = c
	*J(p.Add(a, v(u(l0))+56)) = d
f:
	k = 0
	*J(p.Add(a, v(u(l0))+112)) = k
	*J(p.Add(a, v(u(l0))+136)) = k
	*J(p.Add(a, v(u(l0))+128)) = -1
	*J(p.Add(a, v(u(l0))+228)) = 42949672960000
	o = 0
	*H(p.Add(a, v(u(l0))+144)) = h(o)
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = k
g:
	f = *I(p.Add(a, v(u(l0))+16))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if G != 0 {
		goto b
	}
	q = *J(p.Add(a, v(u(l0))+24))
	K = *J(p.Add(a, v(u(f))+16))
	if q != K {
		goto b
	}
	L = j(*I(p.Add(a, v(u(f))+28)))
	if q != L {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+88))
	Fn59135(m, l0, C, 0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	F = i(*B(p.Add(a, v(u(l0))+106)))
	g = F
	goto c
a:
	return 0
b:
	N = *J(p.Add(a, v(u(l0))+88))
	Fn59134(m, l0, N, 0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn59159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, l, s, t, w, x, n, y, z, A, o, f, C, D, E i
	var F, g i
	var c, d, k, G, q, K, L, N j
	e = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < r {
		g = e
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if l < 1 {
		goto e
	}
	*I(p.Add(a, u(l1))) = l
	g = e
c:
	return base.I32_extend8_s(g)
e:
	s = i(*B(p.Add(a, v(u(l0))+256)))
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn59157(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	n = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	c = m.T0[z].(func(*base.Module, i) j)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+96)) = c
	d = 0
	*J(p.Add(a, v(u(l0))+88)) = d
	*J(p.Add(a, v(u(l0))+48)) = c
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, v(u(l0))+24)) = c
	*J(p.Add(a, v(u(l0))+80)) = c
	*J(p.Add(a, v(u(l0))+72)) = d
	*J(p.Add(a, v(u(l0))+64)) = c
	*J(p.Add(a, v(u(l0))+56)) = d
f:
	k = 0
	*J(p.Add(a, v(u(l0))+112)) = k
	*J(p.Add(a, v(u(l0))+136)) = k
	*J(p.Add(a, v(u(l0))+128)) = -1
	*J(p.Add(a, v(u(l0))+228)) = 42949672960000
	o = 0
	*H(p.Add(a, v(u(l0))+144)) = h(o)
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = k
g:
	f = *I(p.Add(a, v(u(l0))+16))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if G != 0 {
		goto b
	}
	q = *J(p.Add(a, v(u(l0))+24))
	K = *J(p.Add(a, v(u(f))+16))
	if q != K {
		goto b
	}
	L = j(*I(p.Add(a, v(u(f))+28)))
	if q != L {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+88))
	Fn59135(m, l0, C, 1, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	F = i(*B(p.Add(a, v(u(l0))+106)))
	g = F
	goto c
a:
	return 0
b:
	N = *J(p.Add(a, v(u(l0))+88))
	Fn59134(m, l0, N, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn59254(m *base.Module, l0 int32) {
	a := m.M
	var o, q, r, s, t, w, x, y, z, c, A, d, B, C, D, e i
	var E, f, g, F, G, H, h, l, n, b, J i
	var K j
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 0 < q {
		goto b
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525380), 4)))))
	if r == 2 {
		goto d
	}
	s = Fn60174(m, 18525380)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	Fn60173(m, 18526348)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18525416, 4))) = 24376
	*I(p.Add(a, base.MemoryEA(m, 0, 18526044, 4))) = 24377
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(18526372), 4)))))
	Fn8040(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn60392(m, 3012)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	d = Fn59251(m, c, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*I(p.Add(a, k[42])) = d
	g = *I(p.Add(a, u(l0)))
	if g < 1 {
		b = g
		goto c
	}
	F = Fn59253(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn60393(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, k[42])) = h
	l = *I(p.Add(a, u(l0)))
	if h < l {
		b = l
		goto c
	}
g:
	n = 7
	*I(p.Add(a, u(l0))) = n
	b = n
c:
	*I(p.Add(a, k[43])) = b
	Fn60175(m, 18525380)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
e:
	E = 0
	*I(p.Add(a, k[42])) = E
	f = *I(p.Add(a, u(l0)))
	if f < 1 {
		goto g
	}
	b = f
	goto c
b:
	return
d:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525384, 4)))
	if e < 1 {
		goto b
	}
	*I(p.Add(a, u(l0))) = e
	goto b
a:
	return
f:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn60393(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn59273(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, l, d, n, o, q, r, s, t, w, c, x, f, g i
	var y, z, A, B, C, D, E i
	var F, G, J j
	_, _, _, _ = q, t, A, D
	k = m.G0
	b = k - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11205916
	e = Fn60344(m, b+16, 1, b+12, 14)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = Fn59836(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	t = Fn60353(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 11205916
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11205772
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	c = Fn60392(m, 136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	base.MemoryFill(m, c+8, i(0), i(128))
	f = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(f)
	g = 11515044
	*I(p.Add(a, v(u(c))+72)) = g
	*H(p.Add(a, v(u(c))+8)) = h(f)
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = 11205680
d:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, d, c, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.G0 = b + 80
	return d
b:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11205916
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return 0
c:
	o = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn60353(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto b
e:
	C = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn59837(m, d)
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
}
func Fn59380(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, l, n, o, c, q, r, d, e, s, t, w, x, y i
	var z, A, f, B, C i
	var D j
	_ = z
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn60173(m, 18526348)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526080, 4))) = 24478
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18526372), 4)))))
	Fn8040(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn60051(m, 24460, 24461, 0, 4, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 0 < r {
		goto b
	}
	d = 11206704
	e = 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = s
	*I(p.Add(a, v(u(b))+20)) = 1
	t = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+12)) = t
	w = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+8)) = w
	Fn60059(m, b+28, c, b+12, b+8, 1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	f = *I(p.Add(a, u(l0)))
	if 0 < f {
		goto f
	}
	if u(e) < 177 {
		d = d + 4
		e = e + 1
		goto d
	}
f:
	if 1 <= f {
		goto b
	}
	*I(p.Add(a, k[44])) = c
c:
	m.G0 = b + 32
	return
a:
	return
b:
	if c == 0 {
		goto c
	}
	Fn60054(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	goto c
e:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn59428(m, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = b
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
func Fn60484(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, q, g, r, s, c, t, h, w, x, e, y, j, d i
	var l, z, A, n, B, C i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f == 0 {
		goto e
	}
	Fn60048(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
e:
	b = *I(p.Add(a, u(l0)))
	if b == 11206224 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if b == l0+60 {
		goto a
	}
	q = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == q {
		goto f
	}
	r = *I(p.Add(a, k[45]))
	m.T0[g].(func(*base.Module, i, i))(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto c
	}
	if c == 11206224 {
		goto c
	}
	t = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == t {
		goto g
	}
	w = *I(p.Add(a, k[45]))
	m.T0[h].(func(*base.Module, i, i))(m, w, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	e = *I(p.Add(a, v(u(l0))+16))
	if e == 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	*I(p.Add(a, v(u(e))+64)) = y + -1
h:
	j = *I(p.Add(a, v(u(l0))+12))
	if j == 0 {
		goto i
	}
	d = j
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l != 0 {
		d = l
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, v(u(d))+64)) = z + -1
i:
	if l0 == 11206224 {
		goto d
	}
	A = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == A {
		goto k
	}
	B = *I(p.Add(a, k[45]))
	m.T0[n].(func(*base.Module, i, i))(m, B, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
b:
	return
f:
	Fn9058(m, b)
	a = m.M
	goto a
g:
	Fn9058(m, c)
	a = m.M
	goto c
d:
	return
k:
	Fn9058(m, l0)
	a = m.M
	goto d
}
func Fn61204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cJ, cK, cL, cM, cN, by, cO, bz, cP, bJ, cQ, az, bK, bL, bM, l i
	var n, o, q, r, aA, g, h, bN, e, cR, aB, aC, aD, aE, aF, aG i
	var aH, aI, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, t, aJ, bZ i
	var aK, b0, aL, b1, aM, b2, w, aN, b3, aO, b4, aP, b5, aQ, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, cS, cT, ch, av, ci, cU, cV i
	var cj, aw, ck, cW, cX, cl, ax, cm, cY, cZ, cn, ay, c0, bk, c1, c2 i
	var bl, aR, c3, c4, c5, aS, c6, c7, c8, aT, c9, da, db, aU, bm, x i
	var y, z, aV, bn, aW, bo, aX, bp, aY, bq, A, C, D, aZ, br, a0 i
	var bs, a1, bt, a2, bu, E, F, G, bv, bw, bx, co, dc, bA, cp, cq i
	var cr, bB, bC, bD, bE, dd, bF, bG, cs, ct, cu, cv, cw, c, de, a3 i
	var bH, cx, k, df, cy, dg, dh, di, dj, dk, bI, dl, dm, cz, dn, do i
	var K, L, N, O, P, Q, R, T, a4, V, a5, W, a6, X, a7, Y j
	var Z, aa, ab, ac, ad, ae, af, a8, ag, a9, ah, ba, ai, bb, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, cA, cB, cC, cD, cE, cF j
	var cG, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD j
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, s, dQ, cH, cI j
	var bc, bd, be, bf f
	var bg, bh, bi, bj d
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 1))))
	if cJ&8 == 0 {
		goto g
	}
	cK = *I(p.Add(a, v(u(l0))+168))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	cM = Fn61202(m, l0, l1, cK, cL, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto f
	}
	return cM
g:
	by = *I(p.Add(a, u(l0)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 412, 4)))
	bz = cO + l1*68
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))))
	if cP != 0 {
		bI = by
		goto d
	}
	bJ = *I(p.Add(a, v(u(l0))+188))
	cQ = *I(p.Add(a, v(u(l0))+192))
	if u(cQ) <= u(bJ) {
		bI = by
		goto d
	}
	az = bJ
h:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 32, 4)))
	bL = *I(p.Add(a, v(u(l0))+180))
	bM = *I(p.Add(a, v(u(l0))+312))
	if bM < 1 {
		bB = bK
		bC = bL
		bD = az
		goto e
	}
	l = l2 & 4096
	n = l2 & 8192
	o = l2 & 2048
	q = l2 & 512
	r = l2 & 1024
	aA = bK
	g = bL
	h = az
	bN = bM
i:
	e = 1
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+20)), 0, 1))))
	switch cR {
	case 0:
		goto j
	default:
		c = e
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
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	}
a:
	de = i(*H(p.Add(a, v(u(bz))+14)))
	a3 = az + de
	if c != 0 {
		goto w
	}
	bH = *I(p.Add(a, u(l0)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 544, 4)))
	k = a3 - (0 + cx)
	switch cx + -2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	default:
		s = 0
	}
c:
	df = i(*B(p.Add(a, v(u(bH))+528)))
	if df&5 != 0 {
		cH = s
		goto E
	}
	dQ = j(*U(p.Add(a, v(u(bH))+272)))
	cH = s * dQ
E:
	*J(p.Add(a, v(u(l0))+224)) = cH
	cy = *I(p.Add(a, v(u(l0))+308))
	if cy == 0 {
		goto F
	}
	dg = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, dg, az, cy)
F:
	dh = *I(p.Add(a, v(u(l0))+192))
	if u(dh) <= u(a3) {
		goto G
	}
	*I(p.Add(a, v(u(l0))+188)) = a3
	return 0
f:
	return 0
d:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 124, 4)))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(dl+l1<<3)), 0, 8)))
	if cI != -1 {
		goto H
	}
	dm = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(dm+496)), 0, 4))) = 137
	return -1
I:
	dk = *I(p.Add(a, u(l0)))
	bI = dk
	goto d
e:
	bE = 0
	if l2&16384 == bE {
		c = bE
		goto a
	}
	dd = i(*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 2))))
	bF = bC
	bG = bD
	cs = dd
J:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if ct != cu {
		goto K
	}
	cv = 1
	cw = cs + -1
	if cw != 0 {
		bF = bF + cv
		bG = bG + cv
		cs = cw
		goto J
	}
	c = bE
	goto a
j:
	bB = aA
	bC = g
	bD = h
	goto e
b:
	co = aA + 56
	dc = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA+16)), 0, 2))))
	bA = dc << 1
	cp = g + bA
	cq = h + bA
	cr = bN - bA
	if 0 < cr {
		aA = co
		g = cp
		h = cq
		bN = cr
		goto i
	}
	bB = co
	bC = cp
	bD = cq
	goto e
o:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	bg = base.F64_reinterpret_i64(aj<<(uint(ak)%64) | aj&al<<(uint(am)%64) | (aj&an<<(uint(ao)%64) | aj&ap<<(uint(aq)%64)) | (j(v(aj)>>(uint(aq)%64))&ap | j(v(aj)>>(uint(ao)%64))&an | (j(v(aj)>>(uint(am)%64))&al | j(v(aj)>>(uint(ak)%64)))))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	bh = base.F64_reinterpret_i64(ar<<(uint(ak)%64) | ar&al<<(uint(am)%64) | (ar&an<<(uint(ao)%64) | ar&ap<<(uint(aq)%64)) | (j(v(ar)>>(uint(aq)%64))&ap | j(v(ar)>>(uint(ao)%64))&an | (j(v(ar)>>(uint(am)%64))&al | j(v(ar)>>(uint(ak)%64)))))
	as = *J(p.Add(a, u(g)))
	bi = base.F64_reinterpret_i64(as<<(uint(ak)%64) | as&al<<(uint(am)%64) | (as&an<<(uint(ao)%64) | as&ap<<(uint(aq)%64)) | (j(v(as)>>(uint(aq)%64))&ap | j(v(as)>>(uint(ao)%64))&an | (j(v(as)>>(uint(am)%64))&al | j(v(as)>>(uint(ak)%64)))))
	at = *J(p.Add(a, u(h)))
	bj = base.F64_reinterpret_i64(at<<(uint(ak)%64) | at&al<<(uint(am)%64) | (at&an<<(uint(ao)%64) | at&ap<<(uint(aq)%64)) | (j(v(at)>>(uint(aq)%64))&ap | j(v(at)>>(uint(ao)%64))&an | (j(v(at)>>(uint(am)%64))&al | j(v(at)>>(uint(ak)%64)))))
	if r == 0 {
		goto L
	}
	if base.F64_gt(bi, bh) != 0 {
		c = e
		goto a
	}
	if base.F64_gt(bj, bg) == 0 {
		goto b
	}
	c = e
	goto a
n:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	E = 24
	F = 65280
	G = 8
	bc = base.F32_reinterpret_i32(bu<<(uint(E)%32) | bu&F<<(uint(G)%32) | (i(u(bu)>>(uint(G)%32))&F | i(u(bu)>>(uint(E)%32))))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bd = base.F32_reinterpret_i32(bv<<(uint(E)%32) | bv&F<<(uint(G)%32) | (i(u(bv)>>(uint(G)%32))&F | i(u(bv)>>(uint(E)%32))))
	bw = *I(p.Add(a, u(g)))
	be = base.F32_reinterpret_i32(bw<<(uint(E)%32) | bw&F<<(uint(G)%32) | (i(u(bw)>>(uint(G)%32))&F | i(u(bw)>>(uint(E)%32))))
	bx = *I(p.Add(a, u(h)))
	bf = base.F32_reinterpret_i32(bx<<(uint(E)%32) | bx&F<<(uint(G)%32) | (i(u(bx)>>(uint(G)%32))&F | i(u(bx)>>(uint(E)%32))))
	if r == 0 {
		goto M
	}
	if base.F32_gt(be, bd) != 0 {
		c = e
		goto a
	}
	if base.F32_gt(bf, bc) == 0 {
		goto b
	}
	c = e
	goto a
s:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	a8 = Y<<(uint(Z)%64) | Y&aa<<(uint(ab)%64) | (Y&ac<<(uint(ad)%64) | Y&ae<<(uint(af)%64)) | (j(v(Y)>>(uint(af)%64))&ae | j(v(Y)>>(uint(ad)%64))&ac | (j(v(Y)>>(uint(ab)%64))&aa | j(v(Y)>>(uint(Z)%64))))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	a9 = ag<<(uint(Z)%64) | ag&aa<<(uint(ab)%64) | (ag&ac<<(uint(ad)%64) | ag&ae<<(uint(af)%64)) | (j(v(ag)>>(uint(af)%64))&ae | j(v(ag)>>(uint(ad)%64))&ac | (j(v(ag)>>(uint(ab)%64))&aa | j(v(ag)>>(uint(Z)%64))))
	ah = *J(p.Add(a, u(g)))
	ba = ah<<(uint(Z)%64) | ah&aa<<(uint(ab)%64) | (ah&ac<<(uint(ad)%64) | ah&ae<<(uint(af)%64)) | (j(v(ah)>>(uint(af)%64))&ae | j(v(ah)>>(uint(ad)%64))&ac | (j(v(ah)>>(uint(ab)%64))&aa | j(v(ah)>>(uint(Z)%64))))
	ai = *J(p.Add(a, u(h)))
	bb = ai<<(uint(Z)%64) | ai&aa<<(uint(ab)%64) | (ai&ac<<(uint(ad)%64) | ai&ae<<(uint(af)%64)) | (j(v(ai)>>(uint(af)%64))&ae | j(v(ai)>>(uint(ad)%64))&ac | (j(v(ai)>>(uint(ab)%64))&aa | j(v(ai)>>(uint(Z)%64))))
	if r == 0 {
		goto N
	}
	if v(a9) < v(ba) {
		c = e
		goto a
	}
	if v(bb) <= v(a8) {
		goto b
	}
	c = e
	goto a
r:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	T = 8
	a4 = K<<(uint(L)%64) | K&N<<(uint(O)%64) | (K&P<<(uint(Q)%64) | K&R<<(uint(T)%64)) | (j(v(K)>>(uint(T)%64))&R | j(v(K)>>(uint(Q)%64))&P | (j(v(K)>>(uint(O)%64))&N | j(v(K)>>(uint(L)%64))))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	a5 = V<<(uint(L)%64) | V&N<<(uint(O)%64) | (V&P<<(uint(Q)%64) | V&R<<(uint(T)%64)) | (j(v(V)>>(uint(T)%64))&R | j(v(V)>>(uint(Q)%64))&P | (j(v(V)>>(uint(O)%64))&N | j(v(V)>>(uint(L)%64))))
	W = *J(p.Add(a, u(g)))
	a6 = W<<(uint(L)%64) | W&N<<(uint(O)%64) | (W&P<<(uint(Q)%64) | W&R<<(uint(T)%64)) | (j(v(W)>>(uint(T)%64))&R | j(v(W)>>(uint(Q)%64))&P | (j(v(W)>>(uint(O)%64))&N | j(v(W)>>(uint(L)%64))))
	X = *J(p.Add(a, u(h)))
	a7 = X<<(uint(L)%64) | X&N<<(uint(O)%64) | (X&P<<(uint(Q)%64) | X&R<<(uint(T)%64)) | (j(v(X)>>(uint(T)%64))&R | j(v(X)>>(uint(Q)%64))&P | (j(v(X)>>(uint(O)%64))&N | j(v(X)>>(uint(L)%64))))
	if r == 0 {
		goto O
	}
	if a5 < a6 {
		c = e
		goto a
	}
	if a7 <= a4 {
		goto b
	}
	c = e
	goto a
q:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = 24
	C = 65280
	D = 8
	aZ = bq<<(uint(A)%32) | bq&C<<(uint(D)%32) | (i(u(bq)>>(uint(D)%32))&C | i(u(bq)>>(uint(A)%32)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	a0 = br<<(uint(A)%32) | br&C<<(uint(D)%32) | (i(u(br)>>(uint(D)%32))&C | i(u(br)>>(uint(A)%32)))
	bs = *I(p.Add(a, u(g)))
	a1 = bs<<(uint(A)%32) | bs&C<<(uint(D)%32) | (i(u(bs)>>(uint(D)%32))&C | i(u(bs)>>(uint(A)%32)))
	bt = *I(p.Add(a, u(h)))
	a2 = bt<<(uint(A)%32) | bt&C<<(uint(D)%32) | (i(u(bt)>>(uint(D)%32))&C | i(u(bt)>>(uint(A)%32)))
	if r == 0 {
		goto P
	}
	if u(a0) < u(a1) {
		c = e
		goto a
	}
	if u(a2) <= u(aZ) {
		goto b
	}
	c = e
	goto a
m:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = 24
	y = 65280
	z = 8
	aV = bm<<(uint(x)%32) | bm&y<<(uint(z)%32) | (i(u(bm)>>(uint(z)%32))&y | i(u(bm)>>(uint(x)%32)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aW = bn<<(uint(x)%32) | bn&y<<(uint(z)%32) | (i(u(bn)>>(uint(z)%32))&y | i(u(bn)>>(uint(x)%32)))
	bo = *I(p.Add(a, u(g)))
	aX = bo<<(uint(x)%32) | bo&y<<(uint(z)%32) | (i(u(bo)>>(uint(z)%32))&y | i(u(bo)>>(uint(x)%32)))
	bp = *I(p.Add(a, u(h)))
	aY = bp<<(uint(x)%32) | bp&y<<(uint(z)%32) | (i(u(bp)>>(uint(z)%32))&y | i(u(bp)>>(uint(x)%32)))
	if r == 0 {
		goto Q
	}
	if aW < aX {
		c = e
		goto a
	}
	if aY <= aV {
		goto b
	}
	c = e
	goto a
u:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	bk = 8
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	c2 = i(*B(p.Add(a, v(u(g))+3)))
	bl = 16
	aR = c0<<(uint(bk)%32) | c1 | c2<<(uint(bl)%32)
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	c5 = i(*B(p.Add(a, v(u(h))+3)))
	aS = c3<<(uint(bk)%32) | c4 | c5<<(uint(bl)%32)
	c6 = i(*B(p.Add(a, v(u(g))+1)))
	c7 = i(*B(p.Add(a, v(u(g))+2)))
	c8 = i(*B(p.Add(a, u(g))))
	aT = c6<<(uint(bk)%32) | c7 | c8<<(uint(bl)%32)
	c9 = i(*B(p.Add(a, v(u(h))+1)))
	da = i(*B(p.Add(a, v(u(h))+2)))
	db = i(*B(p.Add(a, u(h))))
	aU = c9<<(uint(bk)%32) | da | db<<(uint(bl)%32)
	if r == 0 {
		goto R
	}
	if u(aR) < u(aU) {
		c = e
		goto a
	}
	if u(aT) <= u(aS) {
		goto b
	}
	c = e
	goto a
t:
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	cT = i(*B(p.Add(a, v(u(g))+4)))
	ch = cg&255<<16 | cS | cT<<8
	if cg < 0 {
		goto S
	}
	av = ch
T:
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	cV = i(*B(p.Add(a, v(u(h))+4)))
	cj = ci&255<<16 | cU | cV<<8
	if ci < 0 {
		goto U
	}
	aw = cj
V:
	ck = i(*S(p.Add(a, u(g))))
	cW = i(*B(p.Add(a, v(u(g))+2)))
	cX = i(*B(p.Add(a, v(u(g))+1)))
	cl = ck&255<<16 | cW | cX<<8
	if ck < 0 {
		goto W
	}
	ax = cl
X:
	cm = i(*S(p.Add(a, u(h))))
	cY = i(*B(p.Add(a, v(u(h))+2)))
	cZ = i(*B(p.Add(a, v(u(h))+1)))
	cn = cm&255<<16 | cY | cZ<<8
	if cm < 0 {
		goto Y
	}
	ay = cn
Z:
	if r == 0 {
		goto aa
	}
	if aw < ax {
		c = e
		goto a
	}
	if ay <= av {
		goto b
	}
	c = e
	goto a
p:
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	w = 8
	aN = b2<<(uint(w)%32) | i(u(b2)>>(uint(w)%32))
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 2))))
	aO = b3<<(uint(w)%32) | i(u(b3)>>(uint(w)%32))
	b4 = i(*H(p.Add(a, u(g))))
	aP = b4<<(uint(w)%32) | i(u(b4)>>(uint(w)%32))
	b5 = i(*H(p.Add(a, u(h))))
	aQ = b5<<(uint(w)%32) | i(u(b5)>>(uint(w)%32))
	if r == 0 {
		goto ab
	}
	b6 = 65535
	if u(aO&b6) < u(aP&b6) {
		c = e
		goto a
	}
	b7 = 65535
	if u(aQ&b7) <= u(aN&b7) {
		goto b
	}
	c = e
	goto a
l:
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	t = 8
	aJ = base.I32_extend16_s(bY<<(uint(t)%32) | i(u(bY)>>(uint(t)%32)))
	bZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 2))))
	aK = base.I32_extend16_s(bZ<<(uint(t)%32) | i(u(bZ)>>(uint(t)%32)))
	b0 = i(*H(p.Add(a, u(g))))
	aL = base.I32_extend16_s(b0<<(uint(t)%32) | i(u(b0)>>(uint(t)%32)))
	b1 = i(*H(p.Add(a, u(h))))
	aM = base.I32_extend16_s(b1<<(uint(t)%32) | i(u(b1)>>(uint(t)%32)))
	if r == 0 {
		goto ac
	}
	if aK < aL {
		c = e
		goto a
	}
	if aM <= aJ {
		goto b
	}
	c = e
	goto a
k:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	aH = i(*B(p.Add(a, u(g))))
	aI = i(*B(p.Add(a, u(h))))
	if r == 0 {
		goto ad
	}
	bO = 255
	if u(aG&bO) < u(aH&bO) {
		c = e
		goto a
	}
	bP = 255
	if u(aI&bP) <= u(aF&bP) {
		goto b
	}
	c = e
	goto a
v:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	aD = i(*S(p.Add(a, u(g))))
	aE = i(*S(p.Add(a, u(h))))
	if r == 0 {
		goto ae
	}
	if aC < aD {
		c = e
		goto a
	}
	if aE <= aB {
		goto b
	}
	c = e
	goto a
ae:
	if q == 0 {
		goto af
	}
	if aE < aD {
		c = e
		goto a
	}
	if aC <= aB {
		goto b
	}
	c = e
	goto a
af:
	if o == 0 {
		goto ag
	}
	if aD < aE {
		c = e
		goto a
	}
	if aB <= aC {
		goto b
	}
	c = e
	goto a
ag:
	if n == 0 {
		goto ah
	}
	if aE != aD {
		c = e
		goto a
	}
	if aC == aB {
		goto b
	}
	c = e
	goto a
ah:
	if l == 0 {
		goto b
	}
	if aC < aD {
		goto b
	}
	if aB < aE {
		goto b
	}
	c = e
	goto a
ad:
	if q == 0 {
		goto ai
	}
	bQ = 255
	if u(aI&bQ) < u(aH&bQ) {
		c = e
		goto a
	}
	bR = 255
	if u(aG&bR) <= u(aF&bR) {
		goto b
	}
	c = e
	goto a
ai:
	if o == 0 {
		goto aj
	}
	bS = 255
	if u(aH&bS) < u(aI&bS) {
		c = e
		goto a
	}
	bT = 255
	if u(aF&bT) <= u(aG&bT) {
		goto b
	}
	c = e
	goto a
aj:
	if n == 0 {
		goto ak
	}
	bU = 255
	if aI&bU != aH&bU {
		c = e
		goto a
	}
	bV = 255
	if aG&bV == aF&bV {
		goto b
	}
	c = e
	goto a
ak:
	if l == 0 {
		goto b
	}
	bW = 255
	if u(aG&bW) < u(aH&bW) {
		goto b
	}
	bX = 255
	if u(aF&bX) < u(aI&bX) {
		goto b
	}
	c = e
	goto a
ac:
	if q == 0 {
		goto al
	}
	if aM < aL {
		c = e
		goto a
	}
	if aK <= aJ {
		goto b
	}
	c = e
	goto a
al:
	if o == 0 {
		goto am
	}
	if aL < aM {
		c = e
		goto a
	}
	if aJ <= aK {
		goto b
	}
	c = e
	goto a
am:
	if n == 0 {
		goto an
	}
	if aM != aL {
		c = e
		goto a
	}
	if aK == aJ {
		goto b
	}
	c = e
	goto a
an:
	if l == 0 {
		goto b
	}
	if aK < aL {
		goto b
	}
	if aJ < aM {
		goto b
	}
	c = e
	goto a
ab:
	if q == 0 {
		goto ao
	}
	b8 = 65535
	if u(aQ&b8) < u(aP&b8) {
		c = e
		goto a
	}
	b9 = 65535
	if u(aO&b9) <= u(aN&b9) {
		goto b
	}
	c = e
	goto a
ao:
	if o == 0 {
		goto ap
	}
	ca = 65535
	if u(aP&ca) < u(aQ&ca) {
		c = e
		goto a
	}
	cb = 65535
	if u(aN&cb) <= u(aO&cb) {
		goto b
	}
	c = e
	goto a
ap:
	if n == 0 {
		goto aq
	}
	cc = 65535
	if aQ&cc != aP&cc {
		c = e
		goto a
	}
	cd = 65535
	if aO&cd == aN&cd {
		goto b
	}
	c = e
	goto a
aq:
	if l == 0 {
		goto b
	}
	ce = 65535
	if u(aO&ce) < u(aP&ce) {
		goto b
	}
	cf = 65535
	if u(aN&cf) < u(aQ&cf) {
		goto b
	}
	c = e
	goto a
S:
	av = ch | -16777216
	goto T
U:
	aw = cj | -16777216
	goto V
W:
	ax = cl | -16777216
	goto X
Y:
	ay = cn | -16777216
	goto Z
aa:
	if q == 0 {
		goto ar
	}
	if ay < ax {
		c = e
		goto a
	}
	if aw <= av {
		goto b
	}
	c = e
	goto a
ar:
	if o == 0 {
		goto as
	}
	if ax < ay {
		c = e
		goto a
	}
	if av <= aw {
		goto b
	}
	c = e
	goto a
as:
	if n == 0 {
		goto at
	}
	if ay != ax {
		c = e
		goto a
	}
	if aw == av {
		goto b
	}
	c = e
	goto a
at:
	if l == 0 {
		goto b
	}
	if aw < ax {
		goto b
	}
	if av < ay {
		goto b
	}
	c = e
	goto a
R:
	if q == 0 {
		goto au
	}
	if u(aU) < u(aT) {
		c = e
		goto a
	}
	if u(aS) <= u(aR) {
		goto b
	}
	c = e
	goto a
au:
	if o == 0 {
		goto av
	}
	if u(aT) < u(aU) {
		c = e
		goto a
	}
	if u(aR) <= u(aS) {
		goto b
	}
	c = e
	goto a
av:
	if n == 0 {
		goto aw
	}
	if aU != aT {
		c = e
		goto a
	}
	if aS == aR {
		goto b
	}
	c = e
	goto a
aw:
	if l == 0 {
		goto b
	}
	if u(aR) < u(aU) {
		goto b
	}
	if u(aS) < u(aT) {
		goto b
	}
	c = e
	goto a
Q:
	if q == 0 {
		goto ax
	}
	if aY < aX {
		c = e
		goto a
	}
	if aW <= aV {
		goto b
	}
	c = e
	goto a
ax:
	if o == 0 {
		goto ay
	}
	if aX < aY {
		c = e
		goto a
	}
	if aV <= aW {
		goto b
	}
	c = e
	goto a
ay:
	if n == 0 {
		goto az
	}
	if aY != aX {
		c = e
		goto a
	}
	if aW == aV {
		goto b
	}
	c = e
	goto a
az:
	if l == 0 {
		goto b
	}
	if aW < aX {
		goto b
	}
	if aV < aY {
		goto b
	}
	c = e
	goto a
P:
	if q == 0 {
		goto aA
	}
	if u(a2) < u(a1) {
		c = e
		goto a
	}
	if u(a0) <= u(aZ) {
		goto b
	}
	c = e
	goto a
aA:
	if o == 0 {
		goto aB
	}
	if u(a1) < u(a2) {
		c = e
		goto a
	}
	if u(aZ) <= u(a0) {
		goto b
	}
	c = e
	goto a
aB:
	if n == 0 {
		goto aC
	}
	if a2 != a1 {
		c = e
		goto a
	}
	if a0 == aZ {
		goto b
	}
	c = e
	goto a
aC:
	if l == 0 {
		goto b
	}
	if u(a0) < u(a1) {
		goto b
	}
	if u(aZ) < u(a2) {
		goto b
	}
	c = e
	goto a
O:
	if q == 0 {
		goto aD
	}
	if a7 < a6 {
		c = e
		goto a
	}
	if a5 <= a4 {
		goto b
	}
	c = e
	goto a
aD:
	if o == 0 {
		goto aE
	}
	if a6 < a7 {
		c = e
		goto a
	}
	if a4 <= a5 {
		goto b
	}
	c = e
	goto a
aE:
	if n == 0 {
		goto aF
	}
	if a7 != a6 {
		c = e
		goto a
	}
	if a5 == a4 {
		goto b
	}
	c = e
	goto a
aF:
	if l == 0 {
		goto b
	}
	if a5 < a6 {
		goto b
	}
	if a4 < a7 {
		goto b
	}
	c = e
	goto a
N:
	if q == 0 {
		goto aG
	}
	if v(bb) < v(ba) {
		c = e
		goto a
	}
	if v(a9) <= v(a8) {
		goto b
	}
	c = e
	goto a
aG:
	if o == 0 {
		goto aH
	}
	if v(ba) < v(bb) {
		c = e
		goto a
	}
	if v(a8) <= v(a9) {
		goto b
	}
	c = e
	goto a
aH:
	if n == 0 {
		goto aI
	}
	if bb != ba {
		c = e
		goto a
	}
	if a9 == a8 {
		goto b
	}
	c = e
	goto a
aI:
	if l == 0 {
		goto b
	}
	if v(a9) < v(ba) {
		goto b
	}
	if v(a8) < v(bb) {
		goto b
	}
	c = e
	goto a
M:
	if q == 0 {
		goto aJ
	}
	if base.F32_gt(be, bf) != 0 {
		c = e
		goto a
	}
	if base.F32_lt(bc, bd) == 0 {
		goto b
	}
	c = e
	goto a
aJ:
	if o == 0 {
		goto aK
	}
	if base.F32_gt(bf, be) != 0 {
		c = e
		goto a
	}
	if base.F32_lt(bd, bc) == 0 {
		goto b
	}
	c = e
	goto a
aK:
	if n == 0 {
		goto aL
	}
	if base.F32_ne(bf, be) != 0 {
		c = e
		goto a
	}
	if base.F32_eq(bd, bc) != 0 {
		goto b
	}
	c = e
	goto a
aL:
	if l == 0 {
		goto b
	}
	if base.F32_le(be, bd) == 0 {
		goto b
	}
	if base.F32_le(bf, bc) == 0 {
		goto b
	}
	c = e
	goto a
L:
	if q == 0 {
		goto aM
	}
	if base.F64_gt(bi, bj) != 0 {
		c = e
		goto a
	}
	if base.F64_lt(bg, bh) == 0 {
		goto b
	}
	c = e
	goto a
aM:
	if o == 0 {
		goto aN
	}
	if base.F64_gt(bj, bi) != 0 {
		c = e
		goto a
	}
	if base.F64_lt(bh, bg) == 0 {
		goto b
	}
	c = e
	goto a
aN:
	if n == 0 {
		goto aO
	}
	if base.F64_ne(bj, bi) != 0 {
		c = e
		goto a
	}
	if base.F64_eq(bh, bg) != 0 {
		goto b
	}
	c = e
	goto a
aO:
	if l == 0 {
		goto b
	}
	if base.F64_le(bi, bh) == 0 {
		goto b
	}
	if base.F64_le(bj, bg) != 0 {
		c = e
		goto a
	}
	goto b
K:
	c = ct - cu
	goto a
w:
	dj = *I(p.Add(a, v(u(l0))+192))
	if u(a3) < u(dj) {
		az = a3
		goto h
	}
	goto I
x:
	dO = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	dP = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	s = dO<<8 | dP
	goto c
y:
	dL = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	dM = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	dN = j(*B(p.Add(a, u(k))))
	s = dL<<8 | dM | dN<<16
	goto c
z:
	dH = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	dI = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	dJ = j(*B(p.Add(a, v(u(k))+1)))
	dK = j(*B(p.Add(a, u(k))))
	s = dH<<8 | dI | dJ<<16 | dK<<24
	goto c
A:
	dC = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	dD = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	dE = j(*B(p.Add(a, v(u(k))+2)))
	dF = j(*B(p.Add(a, v(u(k))+1)))
	dG = j(*B(p.Add(a, u(k))))
	s = dC<<8 | dD | dE<<16 | dF<<24 | dG<<32
	goto c
B:
	dw = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	dx = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	dy = j(*B(p.Add(a, v(u(k))+3)))
	dz = j(*B(p.Add(a, v(u(k))+2)))
	dA = j(*B(p.Add(a, v(u(k))+1)))
	dB = j(*B(p.Add(a, u(k))))
	s = dw<<8 | dx | dy<<16 | dz<<24 | dA<<32 | dB<<40
	goto c
C:
	dp = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	dq = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	dr = j(*B(p.Add(a, v(u(k))+4)))
	ds = j(*B(p.Add(a, v(u(k))+3)))
	dt = j(*B(p.Add(a, v(u(k))+2)))
	du = j(*B(p.Add(a, v(u(k))+1)))
	dv = j(*B(p.Add(a, u(k))))
	s = dp<<8 | dq | dr<<16 | ds<<24 | dt<<32 | du<<40 | dv<<48
	goto c
D:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	cA = 56
	cB = 65280
	cC = 40
	cD = 16711680
	cE = 24
	cF = 4278190080
	cG = 8
	s = au<<(uint(cA)%64) | au&cB<<(uint(cC)%64) | (au&cD<<(uint(cE)%64) | au&cF<<(uint(cG)%64)) | (j(v(au)>>(uint(cG)%64))&cF | j(v(au)>>(uint(cE)%64))&cD | (j(v(au)>>(uint(cC)%64))&cB | j(v(au)>>(uint(cA)%64))))
	goto c
G:
	di = 1
	*B(p.Add(a, v(u(l0))+564)) = b(di)
	return 0
H:
	if l2&10240 != 0 {
		goto aP
	}
	cz = 1024
aQ:
	dn = Fn61203(m, l0, bz, l2, cz, cI, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto f
	}
	return dn
aP:
	cz = 2048
	goto aQ
}
func Fn61843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, c, s, e, n, o, t, w, f, x, q, y, z, A, C i
	var D, E, g, l, F, G, K, L, N, O, P i
	var Q, R j
	_ = N
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn61844(m, 18565084, d+12, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if c == 0 {
	} else {
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = Q
		*I(p.Add(a, v(u(c))+24)) = l0
		e = 0
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		if n != 1 {
			f = e
		} else {
			o = 0
			t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
			if t&1 == o {
				f = o
			} else {
				w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
				f = w
			}
		}
		x = f & 1
		*B(p.Add(a, u(c))) = b(x)
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
		y = 0
		z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700037, 1))))
		A = q & z
		*B(p.Add(a, v(u(c))+2)) = b(A)
		if n == y {
			g = e
		} else {
			C = 0
			D = i(*B(p.Add(a, k[46])))
			if D&1 == C {
				g = e
			} else {
				E = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
				g = E
			}
		}
		l = 1
		F = g & l
		*B(p.Add(a, v(u(c))+1)) = b(F)
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 9200, 8))) = 425201762403
		G = 0
		K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700229, 1))))
		*H(p.Add(a, v(u(c))+4)) = h(G)
		L = q & K & l
		*B(p.Add(a, v(u(c))+3)) = b(L)
		N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(412), 4))), base.Ui32(l)))
		base.MemoryCopy(m, c+40, i(18701832), i(9160))
		*I(p.Add(a, v(u(c))+12)) = l1
		R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 456, 8)))
		*J(p.Add(a, v(u(c))+16)) = R
		O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		P = O&-4 + 6
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), u(P))
	}
	m.G0 = d + 16
	return c
}
func Fn62467(m *base.Module) {
	a := m.M
	var h, b, l, c, n, f, o, q, r, s, t, w, x, y, d, z i
	var A, B, C, D, e, E, F, G, H, K, L i
	var g, N, O j
	_, _ = r, x
	h = m.G0
	b = h - 16
	m.G0 = b
	Fn8039(m, 18733512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn9012(m, 24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	g = 0
	*J(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, u(c))) = 11547860
	*J(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = c + 12
	*I(p.Add(a, v(u(b))+8)) = f
	Fn43859(m, 18379904, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18733504, 4))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18733508, 4)))
	*I(p.Add(a, k[47])) = c
	if d == y {
		goto c
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[B].(func(*base.Module, i))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto d
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if E != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	m.T0[G].(func(*base.Module, i))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	Fn8040(m, 18733512)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	O = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn62457(m, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
}
func Fn62606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 1848 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 1848
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11550416
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = e
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1844, 4))) = e
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 831835
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11550536
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 1848)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 736 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 736
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11554420
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = e
	*I(p.Add(a, v(u(c))+56)) = 1011325
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, v(u(c))+36)) = 11561704
	*H(p.Add(a, v(u(c))+64)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = e
	*B(p.Add(a, v(u(c))+404)) = b(g)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(e)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 736)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63056(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var o, q, d, r, s, e, f, h, t, w, b, x, c, y, z, A i
	var C, j, D, l, E, g, F, G, H, J, K i
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18695436, 4)))
	if q == o {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050368, 4)))
	*I(p.Add(a, v(u(l0))+v(k[48]))) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050372, 4)))
	*I(p.Add(a, v(u(l0))+v(k[49]))) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(s) <= u(d) {
		goto a
	}
	e = d
d:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>6)&67108860, i(18574988), 4)))))
	if f == 0 {
		goto a
	}
	h = e & 255
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(t) <= u(h) {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	b = w + h*3904
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if x&3 != 2 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+v(k[49])))
	y = *I(p.Add(a, k[50]))
	if u(y) <= u(c) {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1384, 1))))
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1388, 4)))
	if u(A) <= u(c) {
		goto b
	}
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1392, 4)))
	j = C + c*1456
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	if D != 0 {
		goto f
	}
b:
	l = 0
	*I(p.Add(a, v(u(l0))+v(k[49]))) = l
	E = *I(p.Add(a, v(u(l0))+v(k[48])))
	g = E + 1
	*I(p.Add(a, v(u(l0))+v(k[48]))) = g
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18574848), 4)))))
	if u(F) <= u(g) {
		goto a
	}
	e = g
	goto d
c:
	return 137
a:
	*I(p.Add(a, v(u(l0))+v(k[49]))) = 0
	K = *I(p.Add(a, v(u(l0))+v(k[48])))
	*I(p.Add(a, v(u(l0))+v(k[48]))) = K + 1
	goto c
f:
	*I(p.Add(a, v(u(l0))+v(k[51]))) = c + 1
	G = *I(p.Add(a, v(u(l0))+v(k[48])))
	*I(p.Add(a, v(u(l0))+v(k[52]))) = G
	H = Fn63057(m, l0, b, j)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
	return 0
}
func Fn63263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, h, d, f, b, z, A, j, l, e, g, B, C, D, n, E i
	var o, q, r, F, G, s, H, t, w, J, K, L, N, x, c i
	_ = y
	y = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	d = 134
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	if u(b) < u(f) {
		c = d
		goto a
	}
	z = *I(p.Add(a, k[53]))
	if u(f+z*320) <= u(b) {
		c = d
		goto a
	}
	A = base.I32_rem_u_s(b-f, i(320))
	if b == 0 {
		c = d
		goto a
	}
	if A != 0 {
		c = d
		goto a
	}
	j = l0 + 20
	l = l1 + 24
	if j == l {
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+536))
	if 511 < u(e+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4))) = e
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, j, l, e)
b:
	g = b + 24
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if B != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4))) = g
c:
	w = 128
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = K
	if h&3 != 2 {
		c = d
		goto a
	}
	L = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if h == N {
		goto g
	}
	x = 134
h:
	c = x
a:
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4))) = 0
	goto b
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	D = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if n != 0 {
		goto i
	}
	o = 0
j:
	q = *I(p.Add(a, v(u(b))+156))
	if u(o+-1) < u(C) {
		goto k
	}
	r = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4))) = r
	if q == 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(b))+164))
	G = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	if s != 0 {
		goto m
	}
	t = 0
n:
	if u(t+-1) < u(F) {
		w = 136
		goto f
	}
	goto c
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1968, 4)))
	o = E
	goto j
k:
	r = q
	goto l
m:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1968, 4)))
	t = H
	goto n
g:
	x = L
	goto h
}
func Fn63366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, A, C, D, E, F, G, g, h, j, H, J, K i
	var L, N, O, P, Q, k, R, S, T, U, l, n, o, V, W, X i
	var Y, Z, aa, ab, ac, q, ad, ae, af, ag, r, s, t, ah, ai, aj i
	var ak, al, am, an, ao, w, ap, aq, ar, as, x, y, z, at, au, av i
	var aw, ax, ay, az, aA i
	_, _, _, _ = F, T, af, ar
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
f:
	return
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4)))
	if w == 0 {
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, l2, l0+396, w, 16044356)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if q == 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, l2, l0+200, q, 16044356)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if k == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l2, l0+1, k, 16044356)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
b:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d == 0 {
		goto j
	}
	c = 11561752
k:
	e = c + 12
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	if f == 0 {
		goto l
	}
	if f != d {
		c = e
		goto k
	}
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, l2, A, C, 16044356)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
j:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if h == g {
		goto m
	}
	j = h + g
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	K = H | J
	*B(p.Add(a, u(j))) = b(K)
n:
	return
a:
	return
m:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if L != 1 {
		goto o
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(N)
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = Q
o:
	goto n
i:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if n == l {
		goto p
	}
	o = n + l
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	X = V | W
	*B(p.Add(a, u(o))) = b(X)
q:
	return
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if Y != 1 {
		goto r
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(Z)
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = ac
r:
	goto q
h:
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if s == r {
		goto s
	}
	t = s + r
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	aj = ah | ai
	*B(p.Add(a, u(t))) = b(aj)
t:
	return
s:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if ak != 1 {
		goto u
	}
	al = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(al)
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = ao
u:
	goto t
g:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if y == x {
		goto v
	}
	z = y + x
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	av = at | au
	*B(p.Add(a, u(z))) = b(av)
w:
	goto f
v:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if aw != 1 {
		goto x
	}
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(ax)
	ay = m.G1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+384)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = aA
x:
	goto w
}
func Fn63586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 736 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 736
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11564448
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = e
	*I(p.Add(a, v(u(c))+56)) = 1011325
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, v(u(c))+36)) = 11561648
	*H(p.Add(a, v(u(c))+64)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = e
	*B(p.Add(a, v(u(c))+404)) = b(g)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(e)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 736)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, s, t, w, e, x, h, k, y, z, A, C, D i
	var E, F, G, J, l, K, L, N, O, n, o, q, P, Q, R, S i
	var T, V, W, X, Y, Z, aa, ab, r i
	var ac j
	_, _, _, _ = A, G, N, aa
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto d
	}
	c = g
	d = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = s
g:
	switch h & 65535 {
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r != 0 {
		c = r
		d = d + 4
		goto e
	}
d:
	return 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(e)>>3))), 0, 1))))
	if i(u(x)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto g
k:
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4272, 4))))
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, c, ac, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
c:
	n = 0
	o = *I(p.Add(a, v(u(c))+12))
	if o == n {
		goto l
	}
	q = o + n
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	R = P | Q
	*B(p.Add(a, u(q))) = b(R)
m:
	goto a
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4268, 4)))
	if l == 0 {
		goto c
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, c, l0+172, l, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, c, l0+40, D, 16044356)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if k == 0 {
		goto c
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, c, base.I64_extend_i32_u(k), 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return 0
l:
	S = i(*B(p.Add(a, v(u(c))+16)))
	if S != 1 {
		goto n
	}
	T = 1
	*B(p.Add(a, v(u(c))+17)) = b(T)
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+384)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = X
n:
	goto m
}
func Fn63976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 736 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 736
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11570640
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = e
	*I(p.Add(a, v(u(c))+56)) = 1011325
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, v(u(c))+36)) = 11561704
	*H(p.Add(a, v(u(c))+64)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = e
	*B(p.Add(a, v(u(c))+404)) = b(g)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(e)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 736)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, c, g, C, D, E, k, F, s, G, K, L, l, N, O i
	var t, P, Q, R, T, w, V, W, X, Y, x, y, z, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap, aq i
	var ar, as, o, at, au, A i
	var f, av, aw, d, ax, ay, e, az, aA j
	_, _ = R, X
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if r == q {
		goto g
	}
	c = r
	g = l3 + 4
h:
	if l4 == 0 {
		goto i
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	s = C
j:
	switch s & 65535 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	default:
	}
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A != 0 {
		c = A
		g = g + 4
		goto h
	}
g:
	return 0
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(u(k)>>3))), 0, 1))))
	if i(u(F)>>(uint(k&7)%32))&1 == 0 {
		goto a
	}
	s = k
	goto j
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if ap != 0 {
		goto p
	}
	e = 2
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aq + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	case 7:
		goto v
	}
b:
	goto a
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if ai != 0 {
		goto w
	}
	d = 2
x:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aj + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	case 7:
		goto C
	}
c:
	goto a
e:
	x = 0
	y = *I(p.Add(a, v(u(c))+12))
	if y == x {
		goto D
	}
	z = y + x
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ab = Z | aa
	*B(p.Add(a, u(z))) = b(ab)
E:
	goto a
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	if w == 0 {
		goto e
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, c, l0+220, w, 16044356)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	goto a
l:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if t == 0 {
		goto e
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, c, l0+24, t, 16044356)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto a
k:
	f = j(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch G + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	case 7:
		goto J
	}
d:
	goto a
J:
	O = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	goto d
I:
	N = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = u(f)
	goto d
H:
	l = *I(p.Add(a, v(u(c))+4))
	av = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(av)
	aw = j(v(f) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(aw)
	*B(p.Add(a, u(l))) = b(f)
	goto d
G:
	L = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(f)
	goto d
F:
	K = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(f)
	goto d
f:
	return 0
D:
	ac = i(*B(p.Add(a, v(u(c))+16)))
	if ac != 1 {
		goto K
	}
	ad = 1
	*B(p.Add(a, v(u(c))+17)) = b(ad)
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = ag
K:
	goto E
w:
	d = 1
	goto x
C:
	an = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = d
	goto c
B:
	am = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = u(d)
	goto c
A:
	n = *I(p.Add(a, v(u(c))+4))
	ax = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))) = b(ax)
	ay = j(v(d) >> 8)
	*B(p.Add(a, v(u(n))+1)) = b(ay)
	*B(p.Add(a, u(n))) = b(d)
	goto c
z:
	al = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))) = h(d)
	goto c
y:
	ak = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))) = b(d)
	goto c
p:
	e = 1
	goto q
v:
	au = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = e
	goto b
u:
	at = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = u(e)
	goto b
t:
	o = *I(p.Add(a, v(u(c))+4))
	az = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(az)
	aA = j(v(e) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(aA)
	*B(p.Add(a, u(o))) = b(e)
	goto b
s:
	as = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))) = h(e)
	goto b
r:
	ar = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(e)
	goto b
}
func Fn64251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 736 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 736
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11575260
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = e
	*I(p.Add(a, v(u(c))+56)) = 1011325
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, v(u(c))+36)) = 11561648
	*H(p.Add(a, v(u(c))+64)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = e
	*B(p.Add(a, v(u(c))+404)) = b(g)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(e)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 736)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 736 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 736
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11575552
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = e
	*I(p.Add(a, v(u(c))+56)) = 1011325
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, v(u(c))+36)) = 11561648
	*H(p.Add(a, v(u(c))+64)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = e
	*B(p.Add(a, v(u(c))+404)) = b(g)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(e)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 736)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, n, b, o, d, e, q, f, r, g, s, h, t i
	var w j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if c == 0 {
	} else {
		base.MemoryCopy(m, l0+1003360, l1, c)
	}
	l = *I(p.Add(a, v(u(l1))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003424, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003428, 4))) = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2148, 4)))
	if b != 0 {
		if b == 0 {
		} else {
			base.MemoryCopy(m, l0+1003432, l1+1120, b)
		}
		o = *I(p.Add(a, v(u(l1))+2148))
		d = o
	} else {
		d = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004456, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3180, 4)))
	if e == 0 {
	} else {
		base.MemoryCopy(m, l0+1004460, l1+2152, e)
	}
	q = *I(p.Add(a, v(u(l1))+3180))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004524, 4))) = q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4212, 4)))
	if f == 0 {
	} else {
		base.MemoryCopy(m, l0+1004528, l1+3184, f)
	}
	r = *I(p.Add(a, v(u(l1))+v(k[54])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004592, 4))) = r
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004600, 8))) = w
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4320, 4)))
	if g == 0 {
	} else {
		base.MemoryCopy(m, l0+1004608, l1+4224, g)
	}
	s = *I(p.Add(a, v(u(l1))+v(k[22])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004704, 4))) = s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4580, 4)))
	if h == 0 {
	} else {
		base.MemoryCopy(m, l0+1004708, l1+4324, h)
	}
	t = *I(p.Add(a, v(u(l1))+v(k[55])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004964, 4))) = t
	return
}
func Fn64471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, l, n, c, o, w, x, y, z, A, d, B, C, D i
	var E, F, G, H, h, j, K, q, L, e, k, r, s, N, t, O i
	var P i
	b = l1 << 4
	if b == 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g != 0 {
		goto d
	}
	l = (b + 23) & -12
	n = 1048576
	if u(n) < u(l) {
		goto e
	}
	c = n
f:
	o = Fn64461(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 1 {
		goto g
	}
	x = Fn64462(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 68719476736
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, u(d))) = o
	B = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = d
	C = *I(p.Add(a, v(u(l0))+8))
	h = C
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	q = K + b
	L = *I(p.Add(a, u(j)))
	if u(L) < u(q) {
		goto i
	}
	*I(p.Add(a, v(u(j))+4)) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = e + k
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = k
	s = 4
	*I(p.Add(a, v(u(e))+12)) = k + b + s
	N = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = N + 1
	return r + s
b:
	F = *I(p.Add(a, u(l0)))
	G = Fn64464(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	E = *I(p.Add(a, v(u(g))+4))
	if u(D+b+4) <= u(E) {
		h = f
		goto c
	}
	goto b
g:
	z = Fn64463(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto h
e:
	c = l
	goto f
a:
	return 0
i:
	t = Fn9036(m, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 135
	Fn9040(m, t, 11578000, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, l, n, c, o, w, x, y, z, A, d, B, C, D i
	var E, F, G, H, h, j, K, q, L, e, k, r, s, N, t, O i
	var P i
	b = l1 << 3
	if b == 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g != 0 {
		goto d
	}
	l = (b + 23) & -4
	n = 1048576
	if u(n) < u(l) {
		goto e
	}
	c = n
f:
	o = Fn64461(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 1 {
		goto g
	}
	x = Fn64462(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 68719476736
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, u(d))) = o
	B = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = d
	C = *I(p.Add(a, v(u(l0))+8))
	h = C
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	q = K + b
	L = *I(p.Add(a, u(j)))
	if u(L) < u(q) {
		goto i
	}
	*I(p.Add(a, v(u(j))+4)) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = e + k
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = k
	s = 4
	*I(p.Add(a, v(u(e))+12)) = k + b + s
	N = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = N + 1
	return r + s
b:
	F = *I(p.Add(a, u(l0)))
	G = Fn64464(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	E = *I(p.Add(a, v(u(g))+4))
	if u(D+b+4) <= u(E) {
		h = f
		goto c
	}
	goto b
g:
	z = Fn64463(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto h
e:
	c = l
	goto f
a:
	return 0
i:
	t = Fn9036(m, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 135
	Fn9040(m, t, 11578000, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, l, n, c, o, w, x, y, z, A, d, B, C, D i
	var E, F, G, H, h, j, K, q, L, e, k, r, s, N, t, O i
	var P i
	b = l1 * 12
	if b == 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g != 0 {
		goto d
	}
	l = (b + 23) & -4
	n = 1048576
	if u(n) < u(l) {
		goto e
	}
	c = n
f:
	o = Fn64461(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 1 {
		goto g
	}
	x = Fn64462(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 68719476736
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, u(d))) = o
	B = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = d
	C = *I(p.Add(a, v(u(l0))+8))
	h = C
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	q = K + b
	L = *I(p.Add(a, u(j)))
	if u(L) < u(q) {
		goto i
	}
	*I(p.Add(a, v(u(j))+4)) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = e + k
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = k
	s = 4
	*I(p.Add(a, v(u(e))+12)) = b + k + s
	N = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = N + 1
	return r + s
b:
	F = *I(p.Add(a, u(l0)))
	G = Fn64464(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	E = *I(p.Add(a, v(u(g))+4))
	if u(b+D+4) <= u(E) {
		h = f
		goto c
	}
	goto b
g:
	z = Fn64463(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto h
e:
	c = l
	goto f
a:
	return 0
i:
	t = Fn9036(m, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 135
	Fn9040(m, t, 11578000, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, l, n, c, o, w, x, y, z, A, d, B, C, D i
	var E, F, G, H, h, j, K, q, L, e, k, r, s, N, t, O i
	var P i
	b = l1 << 2
	if b == 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g != 0 {
		goto d
	}
	l = (b + 23) & -4
	n = 1048576
	if u(n) < u(l) {
		goto e
	}
	c = n
f:
	o = Fn64461(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 1 {
		goto g
	}
	x = Fn64462(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 68719476736
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, u(d))) = o
	B = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = d
	C = *I(p.Add(a, v(u(l0))+8))
	h = C
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	q = K + b
	L = *I(p.Add(a, u(j)))
	if u(L) < u(q) {
		goto i
	}
	*I(p.Add(a, v(u(j))+4)) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = e + k
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = k
	s = 4
	*I(p.Add(a, v(u(e))+12)) = b + k + s
	N = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = N + 1
	return r + s
b:
	F = *I(p.Add(a, u(l0)))
	G = Fn64464(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	E = *I(p.Add(a, v(u(g))+4))
	if u(b+D+4) <= u(E) {
		h = f
		goto c
	}
	goto b
g:
	z = Fn64463(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto h
e:
	c = l
	goto f
a:
	return 0
i:
	t = Fn9036(m, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 135
	Fn9040(m, t, 11578000, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, q, f, r, s, g, d, c, t, w, h, x, k, l i
	var y, n, z, A, C, D, E, F i
	var G j
	_, _, _, _ = s, t, y, A
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 374
	*I(p.Add(a, v(u(b))+24)) = 509324
	*I(p.Add(a, v(u(b))+20)) = 23988000
	e = 23988000
	q = i(*B(p.Add(a, base.MemoryEA(m, 23988000, 0, 1))))
	if q&15 != 0 {
		goto a
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto b
	}
a:
	s = Fn9547(m, e, 0)
	a = m.M
b:
	g = 0
	d = g
	c = g
c:
	if !(c < l1) {
		t = Fn9550(m, 23988000)
		a = m.M
		m.G0 = b + 32
		return d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c<<2)), 0, 4)))
	h = Fn9646(m, b+8, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	k = 23988032
	l = Fn64696(m, k, h)
	a = m.M
	if l != 23988036 {
		goto e
	}
	n = 0
f:
	D = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	d = n + d
	c = c + 1
	goto c
d:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn12971(m, b+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
h:
	return 0
e:
	y = Fn64697(m, k, l)
	a = m.M
	n = 1
	goto f
}
func Fn64715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, k, r, s, e, l, t, w, x, f, y, z, A, C i
	var n, g, D, E, F, G, o, H, J, K, L, N, O, P, Q, R i
	var S, T, U, q i
	var V j
	_, _, _, _ = r, A, E, Q
	h = m.G0
	if l1 == 0 {
		return 1
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 81, 1))))
	if k != 1 {
		goto d
	}
	r = Fn28758(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != 0 {
		goto e
	}
	f = 0
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, d, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*I(p.Add(a, u(l0))) = c
	q = 0
g:
	return q
h:
	*I(p.Add(a, v(u(c))+4)) = N
	goto f
b:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto h
a:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto k
	}
	m.ExcPending = 1
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	n = *I(p.Add(a, v(u(l1))+4))
	g = n * k
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(g) < u(D) {
		o = n
		goto l
	}
	E = Fn28750(m, c, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+4))
	o = G
l:
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i, i) i)(m, d, H, o, J, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(t) <= u(l) {
		f = e
		goto c
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 1))) = b(w)
	x = *I(p.Add(a, u(c)))
	f = x
	goto c
k:
	m.G0 = h
	Q = Fn9042(m, i(V))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn52473(m, 216181)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	q = 1
	goto g
i:
	return 0
}
func Fn64716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, k, r, s, e, l, t, w, x, f, y, z, A, C i
	var n, g, D, E, F, G, o, H, J, K, L, N, O, P, Q, R i
	var S, T, U, q i
	var V j
	_, _, _, _ = r, A, E, Q
	h = m.G0
	if l1 == 0 {
		return 1
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if k != 1 {
		goto d
	}
	r = Fn28758(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != 0 {
		goto e
	}
	f = 0
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, d, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*I(p.Add(a, u(l0))) = c
	q = 0
g:
	return q
h:
	*I(p.Add(a, v(u(c))+4)) = N
	goto f
b:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto h
a:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto k
	}
	m.ExcPending = 1
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	n = *I(p.Add(a, v(u(l1))+4))
	g = n * k
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(g) < u(D) {
		o = n
		goto l
	}
	E = Fn28750(m, c, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+4))
	o = G
l:
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i, i) i)(m, d, H, o, J, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(t) <= u(l) {
		f = e
		goto c
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 1))) = b(w)
	x = *I(p.Add(a, u(c)))
	f = x
	goto c
k:
	m.G0 = h
	Q = Fn9042(m, i(V))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn52473(m, 228780)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	q = 1
	goto g
i:
	return 0
}
func Fn64751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, l, D, E, F, G, K, n, o, L, q, N, O, r, s, P i
	var d, Q, e, R, c, S, T, V, t, W, X, g, w, x, Y, Z i
	var f, y i
	var z, A j
	C = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if l != 0 {
		y = l
		goto d
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 85, 1))) = b(D)
	*J(p.Add(a, v(u(l1))+48)) = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 1081420, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 597, 4))) = E
	F = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081424, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+601)), 0, 2))) = h(F)
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+12)) = G
	if l2 == 0 {
		goto c
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if K == 0 {
		goto c
	}
	n = 1317
	o = 0
	Fn52178(m, n, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = n
a:
	y = f
d:
	return y
b:
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = 0
	N = Fn28740(m, l1, l3, q, q, l4, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	r = 0
	if N == r {
		f = r
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+80))
	if l2 == 0 {
		f = s
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if P == 0 {
		f = s
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if Q != 3 {
		c = d
		goto f
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = z
	e = 0
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	R = *I(p.Add(a, v(u(l0))+v(k[13])))
	c = R
f:
	S = 0
	*B(p.Add(a, v(u(l0))+v(k[14]))) = b(S)
	T = *I(p.Add(a, v(u(l0))+1024))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1096, 4)))
	if V != 2 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = t
	W = *I(p.Add(a, v(u(c))+632))
	X = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = t + W + X
g:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = g
	*I(p.Add(a, v(u(c))+44)) = g
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	w = 1317
	x = 0
	Fn52178(m, w, x, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = w
	goto a
e:
	return 0
}
func Fn64929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var w, d, f, x, y, z, A, C, c, D, g, E, l, F, k, G i
	var n, K, o, L, q, N, O, P, Q, R, S, T, U, V, W, X i
	var Y, Z, r, aa, ab, s i
	var e, t, ac, ad j
	_, _, _ = S, V, aa
	w = m.G0
	d = w - 1536
	m.G0 = d
	f = Fn65061(m, d, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn64926(m, f, l1, l3, d+1532)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		r = 1
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	c = Fn9693(m, 128, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if c == 0 {
		goto f
	}
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	E = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(c))+44)) = l
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	F = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(F)
	*H(p.Add(a, v(u(c))+96)) = h(g)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	G = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if G&4096 != 0 {
		goto g
	}
	n = 3
h:
	*I(p.Add(a, v(u(c))+52)) = n
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = t
	K = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = L
	*I(p.Add(a, v(u(o))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l4
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, v(u(c))+112)) = 0
	q = 1
	*B(p.Add(a, v(u(c))+107)) = b(q)
	N = 8
	*B(p.Add(a, v(u(c))+98)) = b(N)
	*B(p.Add(a, v(u(c))+103)) = b(q)
	*I(p.Add(a, v(u(c))+80)) = 10
	*I(p.Add(a, u(c))) = 9928940
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1532, 4)))
	P = Fn64927(m, f, O, l2, l3, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	r = P
e:
	aa = Fn65062(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	s = r
i:
	m.G0 = d + 1536
	return s
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	S = Fn65062(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
g:
	n = k
	goto h
j:
	m.G0 = d
	V = Fn9042(m, i(ad))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn52473(m, 475083)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = 1
	goto i
d:
	return 0
}
func Fn65291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, o, f, q, g, h, j, r, s, k, t, l, n, b i
	if !(u(l2) < u(l3)) {
		return -101
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = base.I32_extend8_s(c)
	if !(d < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		return 1
	}
	if 93 < u((d+95)&255) {
		goto c
	}
	e = 2
	if u(l3) < u(l2+e) {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<9|o<<1)), 12164448, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	if f != 0 {
		b = e
		goto a
	}
	q = i(*B(p.Add(a, v(u(l2))+1)))
	if u((q+1)&255) < 162 {
		goto d
	}
	g = -2
e:
	return g
b:
	return -102
a:
	return b
c:
	switch c + -142 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = 0
		goto a
	}
d:
	g = 0
	goto e
g:
	j = 3
	if u(l2+j) <= u(l3) {
		goto h
	}
	return -103
f:
	if u(l3) < u(l2+2) {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if u((h+32)&255) < 193 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h + 65216
	return 2
h:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(r<<9|s<<1)), 12295520, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	if k != 0 {
		b = j
		goto a
	}
	t = i(*B(p.Add(a, v(u(l2))+1)))
	if !(162 <= u((t+1)&255)) {
		return 0
	}
	l = i(*B(p.Add(a, v(u(l2))+2)))
	if u(l) < 161 {
		b = 0
		goto a
	}
	if l == 255 {
		goto i
	}
	n = -3
j:
	b = n
	goto a
i:
	n = 0
	goto j
}
func Fn65553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, E, b, c, d, o, F, g, q, r, G, s, t, w, x i
	var y, H, h, z, A, J, j, C, k, l, n, D i
	e = l3 + l4
	f = l1 + l2
	if l2 == 0 {
		l = l1
		n = l3
		goto a
	}
	if l4 == 0 {
		l = l1
		n = l3
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = 0
b:
	c = l3 + b
	d = l1 + b
	o = d + 2
	if u(o) <= u(f) {
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = F
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	return G - r&255
a:
	if l5 != 0 {
		goto e
	}
	D = f - l
f:
	return n - e + D
g:
	l = l1 + k
	n = l3 + k
	goto a
h:
	s = 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+x<<2)), 0, 4)))
	if y != 0 {
		goto i
	}
	h = x<<8 | t
j:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4)))
	if A != 0 {
		goto k
	}
	j = g<<8 | z
l:
	if h == j {
		goto m
	}
	if u(j) < u(h) {
		goto n
	}
	C = -1
o:
	return C
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = c + 2
	if u(q) <= u(e) {
		goto h
	}
	r = g
	goto d
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y+t*12)), 8, 4)))
	h = H
	goto j
k:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(A+z*12)), 8, 4)))
	j = J
	goto l
m:
	k = b + 2
	if u(f) <= u(o) {
		goto p
	}
	if u(q) < u(e) {
		b = k
		goto b
	}
p:
	goto g
n:
	C = 1
	goto o
e:
	D = 0
	goto f
}
func Fn65568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, o, f, q, g, h, j, r, s, k, t, l, n, b i
	if !(u(l2) < u(l3)) {
		return -101
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = base.I32_extend8_s(c)
	if !(d < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		return 1
	}
	if 93 < u((d+95)&255) {
		goto c
	}
	e = 2
	if u(l3) < u(l2+e) {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<9|o<<1)), 14080192, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	if f != 0 {
		b = e
		goto a
	}
	q = i(*B(p.Add(a, v(u(l2))+1)))
	if u((q+1)&255) < 162 {
		goto d
	}
	g = -2
e:
	return g
b:
	return -102
a:
	return b
c:
	switch c + -142 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = 0
		goto a
	}
d:
	g = 0
	goto e
g:
	j = 3
	if u(l2+j) <= u(l3) {
		goto h
	}
	return -103
f:
	if u(l3) < u(l2+2) {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if u((h+32)&255) < 193 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h + 65216
	return 2
h:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(r<<9|s<<1)), 14211264, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	if k != 0 {
		b = j
		goto a
	}
	t = i(*B(p.Add(a, v(u(l2))+1)))
	if !(162 <= u((t+1)&255)) {
		return 0
	}
	l = i(*B(p.Add(a, v(u(l2))+2)))
	if u(l) < 161 {
		b = 0
		goto a
	}
	if l == 255 {
		goto i
	}
	n = -3
j:
	b = n
	goto a
i:
	n = 0
	goto j
}
func Fn65996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, f, g, E, q, r, s, t, h, c, d, w, x, y, z i
	var k, A, l, n, F, C, D i
	var G, H, I, K, L, N j
	e = l0 + l2
	if l2 < 8 {
		goto c
	}
	o = l0 - l1
	if o < -7 {
		goto d
	}
c:
	if l2 < 1 {
		goto a
	}
	f = l0
	g = l1
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(E)
	q = 1
	r = f + q
	if u(r) < u(e) {
		f = r
		g = g + q
		goto e
	}
a:
	return
d:
	if u(l2) < 32 {
		goto b
	}
	if 4294967279 < u(o) {
		goto b
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	s = 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = G
	t = -32
	h = l2 + t
	if u(h) < 17 {
		goto f
	}
	c = l0 + 16
	d = l1 + 32
g:
	I = *J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8)))
	w = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = I
	L = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
	x = 32
	y = c + x
	if u(y) < u(l0+h) {
		c = y
		d = d + x
		goto g
	}
f:
	z = l1 + h
	k = e + t
h:
	A = e - k
	l = z
	n = k
i:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(F)
	C = 1
	D = A + -1
	if D != 0 {
		A = D
		l = l + C
		n = n + C
		goto i
	}
	goto a
b:
	z = l1
	k = l0
	goto h
}
func Fn66071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, A, C, D, k, E, F, G, e, H, J, K, l, n, L, s i
	var o, f, N, t, w, q, x, c, y, g, O, h, P, r, Q, R i
	var d, T, U, z i
	_ = P
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j&1 == 0 {
		k = l1
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = Fn66024(m, l2, 1, A&-4, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
c:
	if j&2 == 0 {
		e = k
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = Fn66024(m, l2, 2, E&-4, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
d:
	if j&4 == 0 {
		c = e
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(e) < u(H) {
		l = e
		goto f
	}
	J = Fn66231(m, l2, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	L = 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(L)
	s = l + 1
	if 128 <= u(n) {
		goto g
	}
	q = s
	x = n
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(x)
	c = q + 1
e:
	y = *I(p.Add(a, v(u(l0))+4))
	if y&1 == 0 {
		z = c
		goto b
	}
	g = y & -2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))))
	P = base.B2i32(h < 0)
	if h < 0 {
		goto i
	}
	r = g + 4
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, v(u(g))+8))
	if h < 0 {
		goto k
	}
	d = h
l:
	if d <= Q-c {
		goto m
	}
	T = Fn66232(m, l2, r, d, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return T
	}
a:
	return 0
g:
	o = s
	f = n
n:
	N = f | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(N)
	t = o + 1
	w = i(u(f) >> 7)
	if 16383 < u(f) {
		o = t
		f = w
		goto n
	}
	q = t
	x = w
	goto h
b:
	return z
i:
	r = O
	goto j
m:
	if d == 0 {
		goto o
	}
	base.MemoryCopy(m, c, r, d)
o:
	z = c + d
	goto b
k:
	d = R
	goto l
}
func Fn66197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var b, d, c, r, s, e, f, g, t, w, x, y, z, A, h, k i
	var B, C, D, E, l, F, n, o, q, G i
	var K j
	_ = C
	b = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 2))))
	c = d & 48
	if c != 32 {
		goto d
	}
	r = Fn66154(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
d:
	e = base.I32_wrap_i64(l3)
	f = e & 7
	g = d & 448
	if g != 192 {
		goto e
	}
	if f == 1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
b:
	if c == 48 {
		goto f
	}
	if c != 16 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+4))
	k = l0 + i(u(h)>>3)&536870908
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = i(j(i(1)<<(uint(h)%32)) | j(B))
c:
	E = *I(p.Add(a, u(b)))
	l = l0 + E
	if g != 192 {
		goto g
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = K
	n = 8
h:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if o == 0 {
		goto i
	}
	q = l0 + o
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = G | base.I32_wrap_i64(l5)
i:
	return l1 + n
e:
	if f == 5 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
f:
	C = Fn66152(m, l4, b, i(u(e)>>3), l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = F
	n = 4
	goto h
}
func Fn66284(m *base.Module, l0 int32, l1 int32) {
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
	Fn66287(m)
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
	b = Fn66285(m, d+12, t, o, l0)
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
