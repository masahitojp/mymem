package p234

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p233"
	"sync/atomic"
	p "unsafe"
)

func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, f, z, A, g, C, n, D, E, o, F, q, r, G, s i
	var h, j, k, t, J, K, L, N, d, l, O, P, w, x, Q, R i
	var e, S, T, U, V, W, X, Y, c i
	y = m.G0
	b = y - 16
	m.G0 = b
	f = 1
	if l2 == -1 {
		c = f
		goto a
	}
	z = Fn5470(m, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z != 0 {
		c = f
		goto a
	}
	g = Fn5663(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	c = base.B2i32(g == l2)
a:
	m.G0 = b + 16
	return c
d:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 1))))
	if E&8 != 0 {
		goto b
	}
	o = *I(p.Add(a, u(n)))
	if o < 772 {
		goto b
	}
	if o == 65536 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	if F == 0 {
		goto b
	}
	q = 724
	r = 0
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4)))
	s = 0
	h = G
	j = s
	k = s
g:
	if h != 0 {
		goto h
	}
	c = 0
	goto a
b:
	q = 3756
	r = 1
	goto f
h:
	if r != 0 {
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+k)), 0, 2))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 828, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 836, 4)))
	d = N
	l = L
j:
	if l != 0 {
		goto k
	}
	x = 0
l:
	e = x
m:
	if e == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if g == S {
		c = f
		goto a
	}
	T = *I(p.Add(a, v(u(e))+20))
	if T != 912 {
		goto c
	}
	U = Fn4168(m, g, b+12, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if W != 6 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Y = *I(p.Add(a, v(u(e))+12))
	if X == Y {
		c = f
		goto a
	}
c:
	h = h + -1
	j = j + 4
	k = k + 2
	goto g
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+j)), 0, 4)))
	e = R
	goto m
k:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 2))))
	if O != K {
		goto n
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	if P != 0 {
		goto o
	}
	w = 0
p:
	x = w
	goto l
n:
	d = d + 60
	l = l + -1
	goto j
o:
	w = d
	goto p
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var B, C, W, D, E, b, X, F, c, Y, G, d, Z, H, I, t i
	var v, J, f, K, L, M, N, g, O, h, w, a, x, P, y, Q i
	var z, aa, k, R, l, q, r, s, e, S, n, o, ab, T, A, U i
	var V i
	_, _, _, _, _ = W, X, Y, Z, ab
	if l2 != 0 {
		if u(l0) < u(l2) {
			B = 0
		} else {
			B = l2
		}
		C = l0 - B
		W = base.B2i32(65535 < u(l2))
		if 65535 < u(l2) {
			D = 16
		} else {
			D = 0
		}
		E = 0
		if 65535 < u(l2) {
			b = i(u(l2) >> 16)
		} else {
			b = l2
		}
		X = base.B2i32(255 < u(b))
		if 255 < u(b) {
			F = 8
		} else {
			F = E
		}
		if 255 < u(b) {
			c = i(u(b) >> 8)
		} else {
			c = b
		}
		Y = base.B2i32(15 < u(c))
		if 15 < u(c) {
			G = 4
		} else {
			G = 0
		}
		if 15 < u(c) {
			d = i(u(c) >> 4)
		} else {
			d = c
		}
		Z = base.B2i32(3 < u(d))
		if 3 < u(d) {
			H = 2
		} else {
			H = 0
		}
		if 3 < u(d) {
			I = i(u(d) >> 2)
		} else {
			I = d
		}
		t = D | base.B2i32(l2 != E) | F | G | H + base.B2i32(1 < u(I))
		if t == 32 {
			J = l1
			f = l2
			K = C
		} else {
			v = 32 - t
			J = l1 << (uint(v) % 32)
			f = l2 << (uint(v) % 32)
			K = i(j(C<<(uint(v)%32)) | j(i(u(l1)>>(uint(t)%32))))
		}
		L = 16
		M = f << (uint(L) % 32)
		N = f & 65535
		g = i(u(f) >> (uint(L) % 32))
		O = 0
		w = J
		x = K
		y = O
		z = O
		h = w
		a = x
		P = y
		Q = z
		for {
			if i(u(a)>>16) == g {
				k = 65535
			} else {
				aa = base.I32_div_u_s(a, g)
				k = aa
			}
			R = k * g
			l = a - R
			q = k * N
			r = M * k
			s = 0 - k
			e = R
			for {
				if 65535 < u(l) {
					break
				}
				S = 16
				if u(q) <= u(l<<(uint(S)%32)|i(u(h)>>(uint(S)%32))) {
					break
				}
				l = l + g
				q = q - N
				r = r - M
				s = s + 1
				e = e - g
				continue
				break
			}
			n = base.B2i32(u(h) < u(r))
			o = i(u(q) >> 16)
			ab = base.B2i32(u(a) < u(n+(e+o)))
			if Q&1 != 0 {
				break
			}
			if u(a) < u(n+(e+o)) {
				T = f
			} else {
				T = 0
			}
			A = 16
			if u(a) < u(n+(e+o)) {
				U = -1
			} else {
				U = 0
			}
			w = h << (uint(A) % 32)
			x = (T-n+(l-o))<<(uint(A)%32) | i(u(h-r)>>(uint(A)%32))
			y = (U - s) << 16
			z = 1
			h = w
			a = x
			P = y
			Q = z
			continue
			break
		}
		if u(a) < u(n+(e+o)) {
			V = -1
		} else {
			V = 0
		}
		return V - s | P
	}
	return -1
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, c, h, k, b, l, n, o, f, q, g, r, s, t, w i
	var d i
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto b
	}
	h = Fn9460(m, l0, c+12, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if b == 0 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l == 0 {
		goto d
	}
	if u(l0+l1) < u(b) {
		d = e
		goto b
	}
d:
	if -1 < h {
		goto g
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 525462, 365, 353705)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 187, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	return d
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	if b == 0 {
		goto e
	}
	if l0-b == 0-l1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch g + -65 {
	case 0:
		goto h
	case 1:
		goto f
	case 2:
		goto i
	default:
	}
	if g == 80 {
		goto j
	}
	if g != 85 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
c:
	d = 1
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 128
	goto c
f:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 525462, 394, 353705)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*S(p.Add(a, u(b))))
	*I(p.Add(a, u(c))) = t
	Fn2574(m, 13, 186, 532493, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 128
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 192
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 64
	goto c
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, n, f, o, q, r, s, t, e, w, g, h, x, y, z i
	var j, A, B, c, d, C, D, k, E, F i
	b = Fn3731(m, 60, 527263, 83)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	n = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(32), 4))), u(n))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l0
	if l1 == 0 {
		goto g
	}
	f = Fn3747(m, l1, 527263, 95)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	if f == 0 {
		goto h
	}
g:
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14758396, 4)))
	*I(p.Add(a, u(b))) = r
	if l2 == q {
		goto i
	}
	s = Fn2429(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto j
	}
	c = 104
	d = 524326
b:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 527263, c, 77504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 16, d, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	Fn1987(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	return 0
c:
	return b
a:
	return 0
d:
	*I(p.Add(a, v(u(b))+28)) = 4
	*I(p.Add(a, v(u(b))+8)) = 1
	x = Fn3573(m, 8, b, b+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
	c = 125
	d = 524303
	goto b
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, u(b))) = h
	if h != 0 {
		goto d
	}
	c = 113
	d = 524326
	goto b
i:
	e = Fn2512(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = e
	if e == 0 {
		goto d
	}
	g = e
	goto e
j:
	*I(p.Add(a, v(u(b))+4)) = l2
	g = l2
	goto e
k:
	z = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if j == 0 {
		goto c
	}
	A = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	c = 131
	d = 786693
	goto b
}
func Fn2029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, o, b, q, l, r, s, n, t, w, x, e, y, z, A, B i
	var C, D, E, F, G, c, f, g, h, j, H, J, d i
	_ = D
	k = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = k
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	if l != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 527263, 156, 27619)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 16, 152, n, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = k
b:
	m.G0 = b + 16
	return d
d:
	if -1 < l1 {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 527263, 160, 27619)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 161, e, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = e
		goto b
	}
a:
	return 0
e:
	z = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, b+8, b+4, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = 0
		goto b
	}
	if l4 == 0 {
		goto f
	}
	B = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, v(u(b))+4))
	D = m.T0[l4].(func(*base.Module, i, i, i, i) i)(m, B, C, l0, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(b))+8))
	h = G
	j = F
c:
	Fn3736(m, h, j, 527263, 172)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+12))
	d = J
	goto b
f:
	c = *I(p.Add(a, v(u(b))+4))
	if u(l1) <= u(c) {
		f = l1
		goto g
	}
	*I(p.Add(a, v(u(b))+12)) = c
	f = c
g:
	g = *I(p.Add(a, v(u(b))+8))
	if f == 0 {
		h = g
		j = c
		goto c
	}
	base.MemoryCopy(m, l0, g, f)
	h = g
	j = c
	goto c
}
func Fn2474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, f, x, y, z, o, A, C, D, E, q, r, c, F, s i
	var G, H, J, d, g, h, K, L, N, b, O, P, Q, R, S, T i
	var U, t, V, W, X, e, j, Y, Z, aa, ab, l i
	_, _, _, _, _ = x, D, V, Z, aa
	n = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	x = Fn3692(m, 64, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z == 0 {
		l = n
		goto d
	}
	o = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	C = Fn9564(m, A)
	a = m.M
	if base.B2i32(C == o) == 0 {
		l = o
		goto d
	}
	D = Fn2576(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, u(l0)))
	if r == q {
		j = q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l1
	c = Fn3458(m, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		j = 0
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s == 0 {
		goto h
	}
	G = Fn2427(m, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if J != 0 {
		goto f
	}
	d = 0
i:
	g = *I(p.Add(a, v(u(c))+4))
	h = 0
	if g == h {
		b = h
		goto c
	}
	if d < 0 {
		b = h
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if K <= d {
		b = 0
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+d<<2)), 0, 4)))
	b = N
c:
	if b != 0 {
		goto j
	}
	e = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1
	j = e
e:
	Y = *I(p.Add(a, k[0]))
	Z = Fn9562(m, Y)
	a = m.M
	aa = Fn2578(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = j
d:
	m.G0 = f + 16
	return l
a:
	return 0
f:
	X = *I(p.Add(a, v(u(c))+8))
	e = X
	goto b
g:
	S = *I(p.Add(a, v(u(c))+8))
	if S == b {
		e = b
		goto b
	}
	T = Fn2427(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		e = b
		goto b
	}
	t = *I(p.Add(a, v(u(c))+8))
	if t == 0 {
		goto k
	}
	V = Fn2428(m, t, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	*I(p.Add(a, v(u(c))+8)) = b
	e = b
	goto b
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if 0 < O {
		goto l
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 17636792, 1))))
	if P&1 != 0 {
		goto m
	}
l:
	Q = Fn2427(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
m:
	d = d + 1
	goto i
	goto g
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, w, b, x, y, g, z, d, A, B, C, h, D, E, F, G i
	var H, j, k, l, n, J, e, o, q, r, s, K, L, N, c, O i
	var P, t i
	_ = O
	f = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	if l2 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 531123, 127, 537508)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 59, 786690, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	t = g
e:
	m.G0 = b + 16
	return t
d:
	d = Fn1259(m, 9376944)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	B = Fn2849(m, l0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = f
		goto b
	}
	h = 0
	D = Fn1277(m, d, 115, h, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		c = h
		goto b
	}
	if l1 != 0 {
		goto f
	}
	F = *I(p.Add(a, v(u(b))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G
c:
	c = 1
b:
	O = Fn1260(m, d)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		t = c
		goto e
	}
a:
	return 0
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if H == 0 {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, v(u(b))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if u(j) < u(l) {
		c = h
		goto b
	}
	e = k
	o = j - l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	if r == 0 {
		goto i
	}
	s = *I(p.Add(a, u(e)))
	if s == 0 {
		goto j
	}
	base.MemoryCopy(m, r, q, s)
j:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, v(u(b))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(l1))) = K + N
	goto c
g:
	n = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = n
	o = J
	goto h
i:
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, v(u(e))+4)) = 0
	goto c
}
func Fn4416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, O, P, q, r, s, e, Q, l, t, w, R, x, y, S, z i
	var c, d, g, n, A, C, D, E, F, G, f, h, k, H, K, T i
	var L, N i
	var U, V, W j
	o = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = O + P
	r = q + -1
	if u(q) < u(r) {
		goto c
	}
	s = r
d:
	e = Fn3730(m, s*24+32, 529284, 549)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if e == 0 {
		goto b
	}
	l = 8
	t = l1 + l
	w = l0 + l
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	x = R & -2
	*B(p.Add(a, v(u(e))+4)) = b(x)
	y = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, u(l0)))
	z = 0
	c = z
	d = o
	g = e + l
	n = z
	A = x
f:
	if d < S {
		goto g
	}
	if y <= c {
		goto h
	}
	f = t + c*24
	h = c + 1
	k = d
a:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = U
	H = 16
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 8))) = V
	K = 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = W
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	L = 1
	N = T&L | A
	*B(p.Add(a, v(u(e))+4)) = b(N)
	c = h
	d = k
	g = g + 24
	n = n + L
	A = N
	goto f
b:
	return e
c:
	s = o
	goto d
e:
	return 0
h:
	*I(p.Add(a, u(e))) = n
	goto b
g:
	if !(c < y) {
		f = w + d*24
		h = c
		k = d + 1
		goto a
	}
	C = 24
	D = w + d*C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = t + c*C
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if !(G < E) {
		f = D
		h = c + base.B2i32(E == G)
		k = d + 1
		goto a
	}
	f = F
	h = c + 1
	k = d
	goto a
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, e, o, d, q, k, g, r, s, t, b, f, w, x, y i
	var z, A, C, D, E, F, G, l, H, J, K, L, N, O, P, h i
	var Q, j i
	n = m.G0
	c = n - 16
	m.G0 = c
	e = Fn4964(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	d = 0
h:
	if l2 != 0 {
		goto i
	}
	k = -1
j:
	if k <= d {
		j = e
		goto e
	}
	g = 0
	if l2 == g {
		b = g
		goto b
	}
	if d < 0 {
		b = g
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r <= d {
		b = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+d<<2)), 0, 4)))
	b = t
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if w != 67 {
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if x != 65 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if y != 0 {
		goto c
	}
	z = Fn5301(m, b, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
f:
	Fn4965(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
e:
	m.G0 = c + 16
	return j
g:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 523503, 64, 792862)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 34, 524301, h, h)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		j = h
		goto e
	}
a:
	return 0
k:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 523503, 76, 792862)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 34, 106, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = K
	*I(p.Add(a, v(u(c))+8)) = 1019130
	*I(p.Add(a, v(u(c))+4)) = J
	*I(p.Add(a, u(c))) = 1019199
	Fn2568(m, 4, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = q
	goto j
d:
	d = d + 1
	goto h
c:
	C = Fn9471(m, f, 294348)
	a = m.M
	if C != 0 {
		goto k
	}
	D = Fn5302(m, b, e+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	goto d
	goto d
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, A, c, f, g, C, D, E, h, j, k, o, q, r, s, t i
	var l, e, F, G, w, H, x, n, J, K, y, L, N, z, O, P i
	var Q, R, S, b i
	d = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == d {
		b = d
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		b = d
		goto a
	}
	if l1 < 1 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+4))
	if l1 != C {
		b = d
		goto a
	}
	if l1 != 22 {
		goto f
	}
	D = m.T0[l2].(func(*base.Module, i, i, i, i, i) i)(m, f, g, l4, l5, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = D
g:
	if l6 == 0 {
		b = e
		goto a
	}
	if e < 1 {
		b = e
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, u(l0)))
	w = Fn3748(m, F, G, 526028, 840)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = w
	if w != 0 {
		goto h
	}
	x = -1
i:
	b = x
a:
	m.G0 = c + 16
	return b
e:
	n = Fn4280(m, c+12, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if n < 0 {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	y = m.T0[l2].(func(*base.Module, i, i, i, i, i) i)(m, K, n, l4, l5, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if l6 == 0 {
		goto c
	}
	if y < 1 {
		goto c
	}
	N = *I(p.Add(a, v(u(c))+12))
	z = Fn3748(m, N, n, 526028, 857)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = z
	if z != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(c))+12))
	Fn3734(m, P, 526028, 859)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
j:
	b = -1
	goto a
f:
	if g != l5 {
		b = d
		goto a
	}
	h = 0
	if l5 == h {
		l = h
		goto d
	}
	j = f
	k = l4
	o = l5
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		j = j + s
		k = k + s
		o = t
		goto k
	}
	l = h
d:
	e = base.B2i32(l == 0)
	goto g
b:
	return 0
l:
	l = q - r
	goto d
h:
	x = e
	goto i
c:
	R = *I(p.Add(a, v(u(c))+12))
	Fn3734(m, R, 526028, 863)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	b = y
	goto a
}
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, n, f, o, g, q, r, s, h, t, w, x, y, z i
	var j, A, k, C, D, E, F, l, G, H, J, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if e&2 == 0 {
		goto h
	}
	c = d + 8
i:
	if l2 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = l1
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = Fn5487(m, n, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 15
	g = 0
	q = *I(p.Add(a, v(u(l0))+28))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	b = g
c:
	return b
b:
	return 0
e:
	b = 1
	goto c
h:
	if e&2097152 != 0 {
		goto e
	}
	c = 0
	goto i
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if y == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l1))+20))
	j = Fn5487(m, z, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 16
	k = 0
	C = *I(p.Add(a, v(u(l0))+28))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, k, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	b = k
	goto c
k:
	if f < 1 {
		goto d
	}
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 11
	h = 0
	t = *I(p.Add(a, v(u(l0))+28))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, h, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = h
		goto c
	}
	goto d
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 0
	goto e
f:
	if l2 == 0 {
		goto e
	}
	goto g
l:
	if -1 < j {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	if F&2 != 0 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 12
	l = 0
	G = *I(p.Add(a, v(u(l0))+28))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	b = l
	goto c
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var o, b, e, f, d, c, q, g, r, s, t, w, x, y, z, A i
	var B, C, D, E, h, F, j, G, H, J, K, k, L, N, O, P i
	var l, Q, R, S, T, n i
	o = m.G0
	b = o - 32
	m.G0 = b
	e = Fn9478(m, l5)
	a = m.M
	f = Fn9478(m, l8)
	a = m.M
	d = l7 + l10 + e + f + 7
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	c = Fn3730(m, d, 526481, 316)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = 0
d:
	m.G0 = b + 32
	return n
c:
	g = 0
	r = Fn3778(m, b, c, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = Fn3792(m, b, 9658072, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn3792(m, b, l5, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn3792(m, b, l6, l7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = Fn3792(m, b, l8, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = Fn3792(m, b, l9, l10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	h = b + 28
	if h != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		goto b
	}
	G = Fn3789(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
b:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 526481, 329, 98658)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 106, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = g
h:
	Fn3797(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+28))
	Fn3737(m, c, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn3734(m, c, 526481, 338)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		n = l
		goto d
	}
a:
	return 0
g:
	N = *I(p.Add(a, v(u(b))+28))
	O = Fn7009(m, l0, l1, l2, l3, l4, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = O
	goto h
e:
	F = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	j = 1
	goto f
}
func Fn7118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, h, j, k, z, l, n, e, o, A, q, B, C, d, r i
	var g, s, D, t, E, F, f, w, x, G, H, c i
	y = m.G0
	b = y - 16
	m.G0 = b
	if l1&7 != 0 {
		goto g
	}
	c = 1
a:
	m.G0 = b + 16
	return c
g:
	if l1&4 == 0 {
		goto h
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	j = l1 & 2
	k = Fn7096(m, l0, l2, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 0
	n = base.B2i32(j == h) & base.B2i32(k != l)
	if j == l {
		d = n
		goto c
	}
	if k != 0 {
		goto e
	}
	d = n
c:
	if l1&1 == 0 {
		f = d
		goto d
	}
	if d != 0 {
		goto f
	}
	c = 0
	goto a
d:
	w = 3
	if l1&w == w {
		goto i
	}
	c = f
	goto a
f:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = g
	s = b + 8
	if s == 0 {
		goto j
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = D
j:
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		f = g
		goto d
	}
	E = Fn7099(m, l0, t, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = base.B2i32(E != 0)
	goto d
k:
	r = 1
	if l1&r == 0 {
		c = r
		goto a
	}
	goto f
e:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = e
	o = b + 8
	if o == e {
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = A
l:
	q = *I(p.Add(a, v(u(b))+8))
	if q == 0 {
		d = e
		goto c
	}
	B = Fn7098(m, l0, q, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = base.B2i32(B != 0)
	goto c
h:
	if l1&2 == 0 {
		goto k
	}
	goto e
b:
	return 0
i:
	x = 0
	if f == x {
		c = x
		goto a
	}
	G = Fn7100(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = base.B2i32(G != 0)
	goto a
}
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, j, s, k, t, w, d, x, y, l, z, n, A, B, o i
	var C, D, E, q, F, G, e, H, J, K, L, N, f, O, r, P i
	var Q, R, g, S, T, U, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = 1
	j = *I(p.Add(a, u(l0)))
	if j != 0 {
		goto e
	}
	k = 0
f:
	if l1 == 0 {
		b = h
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == 0 {
		b = h
		goto b
	}
	if c == 0 {
		goto c
	}
	w = Fn3819(m, l1, 232944)
	a = m.M
	if w == 0 {
		goto d
	}
	d = l0 + 8
	x = Fn5710(m, d, l1, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l != 0 {
		goto g
	}
	n = 0
h:
	if n == 6 {
		goto i
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 521386, 245, 132768)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 125, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = s
	goto f
c:
	return 0
b:
	return b
d:
	e = Fn3819(m, l1, 30181)
	a = m.M
	if e == 0 {
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if H != 5 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	L = Fn7290(m, l0, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
j:
	f = Fn3819(m, l1, 43553)
	a = m.M
	if f == 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if O != 5 {
		b = 0
		goto b
	}
	r = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Q = Fn2721(m, c, 9, P, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 1 {
		b = r
		goto b
	}
	g = 0
	S = *I(p.Add(a, v(u(f))+8))
	T = Fn2735(m, c, g, g, g, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		b = g
		goto b
	}
k:
	b = 1
	goto b
a:
	return 0
i:
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	q = 0
	F = Fn2735(m, c, D, E, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = 0
		goto b
	}
	goto d
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	n = z & 983047
	goto h
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, K, b, q, r, e, s, t, w, L, c, x, N, O, P, y i
	var d i
	var f, k, g, z, Q, A, R, S, B, C, l, D, n, E, F, G j
	o = l1
	K = m.G0
	b = K - 112
	m.G0 = b
	if 1 < u(o) {
		d = 28
		goto a
	}
	q = b + 104
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = f
	r = b + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = f
	*H(p.Add(a, u(q))) = h(o)
	*I(p.Add(a, u(r))) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = f
	e = 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 999999999 < u(s) {
		d = e
		goto a
	}
	k = *J(p.Add(a, u(l2)))
	if k < 0 {
		d = e
		goto a
	}
	t = 0
	*I(p.Add(a, v(u(b))+20)) = t
	g = 0
	z = 1000000000
	w = b + 20
	L = m.G0
	c = L - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = t
	if k|j(-9223372036854775807-1) != g {
		goto c
	}
d:
	*I(p.Add(a, u(w))) = 1
b:
	Fn9611(m, c, z, g, k, g)
	a = m.M
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = R
	S = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = S
	m.G0 = c + 48
	B = 0
	C = *J(p.Add(a, v(u(b))+8))
	l = B - C&1
	N = *I(p.Add(a, v(u(b))+20))
	if base.B2i32(l^C != B)|base.B2i32(N != 0) != 0 {
		d = e
		goto a
	}
	if l < 0 {
		d = e
		goto a
	}
	D = *J(p.Add(a, u(b)))
	n = D + base.I64_extend_i32_u(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = n
	E = 0
	F = base.I64_extend_i32_u(base.B2i32(v(n) < v(D))) + l
	G = E - F&1
	if G^F != E {
		d = e
		goto a
	}
	if G < 0 {
		d = e
		goto a
	}
	if n != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+88)) = 1
e:
	O = Fn9142(m, b+64, b+24, 1, b+60)
	a = m.M
	P = i(*H(p.Add(a, v(u(b))+32)))
	if (O|P)&65535 != 0 {
		goto f
	}
	y = 0
g:
	d = y
a:
	m.G0 = b + 112
	return d
c:
	if v(k) < 2 {
		goto b
	}
	Fn9613(m, c+16, -1, 9223372036854775807, z, g)
	a = m.M
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if g == A {
		goto h
	}
	x = base.B2i32(v(A) < v(g))
i:
	if x != 0 {
		goto d
	}
	goto b
h:
	x = base.B2i32(v(Q) < v(k))
	goto i
f:
	y = 58
	goto g
}
func Fn9832(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, q, d, k, r, s, t, w, x, y, z, A, C, e, D i
	var E, F, l, G, f, n, H, J, K, L, N, O, P, Q, R, g i
	var o, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, h i
	j = l0 + 68
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	q = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if c == k {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	t = Fn9471(m, r, s)
	a = m.M
	if t != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, d, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
e:
	if e != 0 {
		goto f
	}
	D = i(*B(p.Add(a, v(u(l0))+48)))
	if D != 1 {
		h = -1
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+16))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))) = b(F)
	return -1
d:
	A = Fn11996(m, c, d, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = A
		goto e
	}
a:
	return 0
b:
	return h
f:
	l = l0 + 88
	G = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if c == n {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	K = Fn9471(m, H, J)
	a = m.M
	if K != 0 {
		goto h
	}
g:
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, f, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
i:
	o = i(*B(p.Add(a, v(u(l0))+48)))
	if g != 0 {
		goto j
	}
	if o&1 == 0 {
		h = -1
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+16))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 106, 1))) = b(T)
	return -1
h:
	Q = Fn11996(m, c, f, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto i
j:
	if o&1 == 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(l0))+16))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))) = b(V)
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i, i) i)(m, c, W, X, Y, Z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = ac
	goto b
}
func Fn10017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, h, d, k, t, w, x, y, z, A, C, D, E, e i
	var l, n, F, G, H, J, K, L, N, O, P, Q, o, R, f, S i
	var q, T, g i
	var U j
	r = m.G0
	c = r - 112
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if s != 0 {
		g = -1
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+16)) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 29
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if d == k {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	x = Fn9471(m, t, w)
	a = m.M
	if x != 0 {
		goto e
	}
d:
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = A
f:
	if e != 0 {
		goto g
	}
	f = -1
h:
	S = i(*B(p.Add(a, v(u(c))+28)))
	if S != 1 {
		g = f
		goto b
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	T = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, T)
	a = m.M
	g = f
b:
	m.G0 = c + 112
	return g
c:
	f = base.B2i32(N != 0)
	goto h
a:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if Q != 1 {
		goto i
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	R = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, R)
	a = m.M
i:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	return 0
e:
	D = Fn11996(m, d, l1, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto f
g:
	l = *I(p.Add(a, v(u(l0))+112))
	n = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i, i) i)(m, l, F, G, H, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10025(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, l, n, f, o, q, r, d, s, g, t, w, x, c, k i
	var y, z, A, C, D, E, h, F, G, H i
	_ = A
	j = m.G0
	e = Fn10026(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if u(n-f) < 72 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = f + 72
	d = f
e:
	if d == 0 {
		goto c
	}
	base.MemoryFill(m, d, i(0), i(72))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9755556
	s = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, v(u(l0))+4))
	if u(s-g) < 40 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = g + 40
	c = g
g:
	if c == 0 {
		goto h
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(k)
	*I(p.Add(a, v(u(c))+28)) = k
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*J(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, u(c))) = 9731648
	return c
b:
	return 0
a:
	return 0
d:
	o = Fn52150(m, l0, 72)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = o
		goto e
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if D != 1 {
		goto b
	}
	E = i(*B(p.Add(a, v(u(e))+4)))
	if E&1 != 0 {
		goto b
	}
	h = *I(p.Add(a, u(e)))
	if h == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	t = Fn52150(m, l0, 40)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto g
	}
	m.ExcPending = 0
	m.G0 = j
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
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10721(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var c d
	var y, n, g, o, z, A, e, C, D, q, r, E, F, j, G, J i
	var s, K, k, t, L, N, f, O, P, w, x, Q, R, l, S, T i
	_, _, _, _ = z, E, L, Q
	c = base.F64_nearest(l1)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if y != 1 {
		goto c
	}
	if base.F64_lt(c, d(0)) == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+4))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))) = b(g)
	*H(p.Add(a, u(n))) = h(g)
	o = 1
	z = Fn10626(m, l0, o, 1264, o, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 3
b:
	return 0
c:
	if base.F64_lt(c, d(-8.388608e+06)) == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	K = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(K)
	k = 0
	*H(p.Add(a, u(s))) = h(k)
	t = 1
	L = Fn10626(m, l0, t, 1264, t, k, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 3
d:
	e = *I(p.Add(a, v(u(l0))+4))
	if base.F64_ge(c, d(1.6777216e+07)) == 0 {
		goto f
	}
	C = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(C)
	D = 65535
	*H(p.Add(a, u(e))) = h(D)
	q = 1
	r = 0
	E = Fn10626(m, l0, q, 1264, q, r, r)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 3
	}
a:
	return 0
f:
	j = base.I32_trunc_sat_f64_u(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(j)
	G = i(u(j) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(G)
	J = i(u(j) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(J)
	goto b
e:
	f = *I(p.Add(a, v(u(l0))+4))
	if base.F64_gt(c, d(8.388607e+06)) == 0 {
		goto g
	}
	O = 127
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(O)
	P = 65535
	*H(p.Add(a, u(f))) = h(P)
	w = 1
	x = 0
	Q = Fn10626(m, l0, w, 1264, w, x, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 3
g:
	l = base.I32_trunc_sat_f64_s(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	S = i(u(l) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(S)
	T = i(u(l) >> 8)
	*B(p.Add(a, v(u(f))+1)) = b(T)
	goto b
}
func Fn12093(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, e, o, q, r, s, f, t, w, x, y, z, g, A, C, D i
	var E, F, G, H, h, J, K, L, j, N, O, P i
	var Q, k, l, c d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	Q = m.T0[q].(func(*base.Module, i) d)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G1
	f = s + 384
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x != 3 {
		goto d
	}
	y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
b:
	c = d(0)
c:
	return c
a:
	return d(0)
d:
	z = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 128, 4)))
	k = m.T0[C].(func(*base.Module, i) d)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 106, 1))))
	if K != 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		c = d(0)
		goto c
	}
	if base.F64_ne(k, d(0)) != 0 {
		goto f
	}
	Fn12026(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return d(0)
e:
	P = 1
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	goto b
f:
	l = base.F64_div(Q, k)
	if base.I64_reinterpret_f64(l)&9223372036854775807 < 9218868437227405312 {
		c = l
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12163(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, t, l, w, x, y, z, A, C, E, n, F, G, H, e, g i
	var o, K, L, N, f, O, P, c, Q, q, r, h, R i
	var S, T, U j
	var V d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if s == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	S = m.T0[x].(func(*base.Module, i) j)(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if S&-2305843009213693953 != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+160))
	c = A
b:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = base.I32_rem_u_s(Q*3+q, r)
	*I(p.Add(a, u(c))) = h
	R = base.I32_rem_u_s(q+h+33, r)
	*I(p.Add(a, v(u(c))+4)) = R
	V = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	return base.F64_div(base.F64_convert_i32_u(h), V)
c:
	N = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6327, 1))))
	if O != 0 {
		goto f
	}
	P = 1
	*B(p.Add(a, v(u(f))+v(k[1]))) = b(P)
	U = *J(p.Add(a, v(u(f))+1312))
	*J(p.Add(a, v(u(f))+v(k[2]))) = U
f:
	c = f + 1312
	goto b
a:
	E = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	T = m.T0[G].(func(*base.Module, i) j)(m, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 4742290407612743680
		g = 1073741823
		*I(p.Add(a, v(u(e))+8)) = g
		o = base.I32_wrap_i64(T)
		K = base.I32_rem_u_s(o*268435457, g)
		*I(p.Add(a, v(u(e))+4)) = K
		L = base.I32_rem_u_s(o*65537+55555555, g)
		*I(p.Add(a, u(e))) = L
		c = e
		goto b
	}
d:
	return d(0)
e:
	C = 0
	*B(p.Add(a, v(u(l0))+164)) = b(C)
	goto a
}
func Fn12175(m *base.Module, l0 int32) float64 {
	a := m.M
	var t, U, e, w, x, V, W, X, Y, Z, y, z, A, C, D, E i
	var aa, F, g, G, k, H, ab, ac, ad, K, ae, L, af, N, ag i
	var c, ah, l, O, n, P, Q, o, R, f, S, q j
	var r, T, s, h d
	t = 0
	U = m.G0
	e = U - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if w == t {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 98, 1))))
	if 12 < u(x) {
		goto b
	}
	if i(1)<<(uint(x)%32)&5248 != 0 {
		goto e
	}
b:
	V = *I(p.Add(a, v(u(l0))+128))
	if V != 0 {
		goto f
	}
g:
	h = d(0)
a:
	m.G0 = e + 16
	return h
f:
	aa = *I(p.Add(a, v(u(l0))+116))
	F = 0
	g = F
	r = d(0)
	G = aa
	k = F
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+g)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 128, 4)))
	T = m.T0[ac].(func(*base.Module, i) d)(m, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(K+g)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		goto g
	}
	if k == 0 {
		goto i
	}
	af = i(*B(p.Add(a, v(u(l0))+164)))
	if af != base.F64_lt(T, r) {
		s = r
		goto j
	}
i:
	s = T
j:
	N = k + 1
	ag = *I(p.Add(a, v(u(l0))+128))
	if u(N) < u(ag) {
		g = g + 4
		r = s
		G = K
		k = N
		goto h
	}
	h = s
	goto a
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	W = Fn12171(m, l0, e+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W != 0 {
		h = d(0)
		goto a
	}
	c = *J(p.Add(a, v(u(e))+8))
	ah = base.I64_rem_s(c, j(16777216))
	Y = *I(p.Add(a, v(u(l0))+188))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 98, 1))))
	switch Z + -7 {
	case 0, 5:
		goto k
	default:
		S = 0
	case 3:
		goto l
	case 4:
		goto m
	}
n:
	q = S
d:
	h = base.F64_add(base.F64_div(base.F64_convert_i64_s(ah), d(1e+06)), base.F64_convert_i64_u(q))
	goto a
c:
	return d(0)
k:
	o = 63
	R = c >> (uint(o) % 64)
	f = c ^ R - R
	C = base.I32_wrap_i64(j(v(f) >> 46))
	D = 13
	E = base.I32_div_u_s(C, D)
	S = j(v(f)>>36)&31*10000 + j(v(f)>>24)&o + j(v(f)>>30)&o*100 + base.I64_extend_i32_u(E*10000+base.I32_wrap_i64(j(v(f)>>41))&31+(C-E*D)*100)*1000000
	goto n
l:
	P = c >> 63
	Q = c ^ P - P
	y = base.I32_wrap_i64(j(v(Q) >> 46))
	z = 13
	A = base.I32_div_u_s(y, z)
	q = base.I64_extend_i32_u(A*10000 + base.I32_wrap_i64(j(v(Q)>>41))&31 + (y-A*z)*100)
	goto d
m:
	l = 63
	O = c >> (uint(l) % 64)
	n = c ^ O - O
	q = j(v(n)>>36)&1023*10000 + j(v(n)>>24)&l + j(v(n)>>30)&l*100
	goto d
}
func Fn13037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, h, k, l, d, n, s, t, w, x, y, z, A, o, q i
	var B, b, C, D, e, E, f, F, G, H, c, J, K, L i
	var N j
	r = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != l0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = 0
e:
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		b = h
		goto c
	}
	d = l
	n = k
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	N = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if N&4611686018427387904 == 0 {
		goto g
	}
	if d != l0 {
		goto d
	}
a:
	return 0
c:
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(E-f) < 8 {
		goto h
	}
	*I(p.Add(a, v(u(e))+4)) = f + 8
	c = f
i:
	if c != 0 {
		goto j
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 0
	return 1
k:
	B = *I(p.Add(a, v(u(l1))+4))
	b = B
	goto c
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q != 0 {
		d = q
		n = o
		goto f
	}
	goto k
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 80, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, d, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto a
	}
	goto d
b:
	return 0
h:
	F = Fn52150(m, e, 8)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto i
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = L + 1
	goto a
}
func Fn13417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, d, o, q, r, s, t, w, x, e, y, f, g, z i
	var A, C, D, h, E, F, G, H, k, J, K, L, c i
	var N j
	_ = z
	l = m.G0
	b = l - 16
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if n != 0 {
		goto d
	}
	d = 0
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 672, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = d
		goto b
	}
	t = i(*B(p.Add(a, v(u(l0))+106)))
	if t&1 == 0 {
		goto c
	}
	c = d
b:
	m.G0 = b + 16
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	e = *I(p.Add(a, v(u(l0))+136))
	if e != 0 {
		goto e
	}
	f = 1016608
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 16044356
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9780912
	*I(p.Add(a, v(u(b))+8)) = 5069
	*I(p.Add(a, u(b))) = 5070
	g = 0
	z = Fn28891(m, x, l1, 1, g, f, g, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(b))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if k == 0 {
		goto h
	}
	J = *I(p.Add(a, u(b)))
	m.T0[k].(func(*base.Module, i))(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
h:
	c = l1
	goto b
d:
	w = i(*B(p.Add(a, v(u(l0))+106)))
	if w != 0 {
		c = 0
		goto b
	}
	goto c
a:
	return 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4)))
	f = y
	goto f
g:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if h == 0 {
		goto j
	}
	E = *I(p.Add(a, u(b)))
	m.T0[h].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
k:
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
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, H, l, J, K, n, L, d, o, q, N, O, b, r, e, s i
	var t, w, f, P, x, g, Q, y, z, A, C, R, S, D, h, T i
	var j, E, F, G, U, V, c i
	k = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l1 != 0 {
		goto c
	}
	l = 28
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 24, 4)))
	if l1 != 0 {
		goto e
	}
	n = 4
f:
	if K == n {
		c = k
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0+(l1^1)<<3)), 292, 4)))
	d = l0
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if o != 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if q != 0 {
		d = q
		goto g
	}
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if N == 0 {
		c = k
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+112))
	b = L
	r = o + 24
	e = O
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	f = Fn13317(m, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if f != 0 {
		c = f
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))))
	if Q != 1 {
		goto j
	}
	if x&1 == 0 {
		goto k
	}
l:
	G = e + 4
	U = *I(p.Add(a, v(u(l0))+112))
	V = *I(p.Add(a, v(u(l0))+116))
	if G != U+V<<2 {
		b = b + 120
		r = s
		e = G
		goto i
	}
	c = f
a:
	return c
c:
	l = 24
	goto d
e:
	n = 3
	goto f
b:
	return 0
m:
	c = l1 ^ base.B2i32(g != 2)
	goto a
k:
	return l1 ^ base.B2i32(g == 2)
j:
	if x&1 != 0 {
		goto m
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	z = 1
	A = b + y>>(uint(z)%32)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if y&z == 0 {
		D = C
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+C)), 0, 4)))
	D = S
n:
	h = m.T0[D].(func(*base.Module, i) i)(m, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if h == 0 {
		goto l
	}
	if g == 2 {
		goto o
	}
	j = 0 - h
p:
	E = 0
	if l1 != 0 {
		goto q
	}
	F = base.B2i32(E < j)
r:
	return F
o:
	j = h
	goto p
q:
	F = base.B2i32(j < E)
	goto r
}
func Fn14578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, w, x, y, z, f, A, g, h, e, B i
	var C, k, D, E, F, G, l, H, K, L, c i
	var n, o j
	_, _ = B, E
	q = m.G0
	b = q - 32
	m.G0 = b
	Fn14587(m, b+24, l1, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if t == 0 {
		goto c
	}
d:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(b))+16)) = n
	*J(p.Add(a, v(u(b))+8)) = n
	d = Fn14576(m, l0, b+8, l2, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z == 3 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+28))
	if u(f) < u(d) {
		goto e
	}
	Fn14588(m, l1+20, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = L + d
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	c = 1
	goto b
e:
	l = 1
	Fn14587(m, b+24, l1, f+l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+24))
	if K != 0 {
		goto d
	}
	c = l
	goto b
f:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	if g != 0 {
		m.ExcPending = 1
		goto a
	}
	h = i(o)
	m.G0 = b
	e = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 9957192
	*I(p.Add(a, u(e))) = 0
	B = Fn9026(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if D != k {
		goto g
	}
	E = Fn9042(m, h)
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
	c = k
	goto b
g:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn17273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, y, c, z, A, C, D, E, F, G, H, J, K, f, d, L i
	var e, N, g, O, q, h, k, P, r, s, l, t, Q, R, S, w i
	var T, n, U, x, V i
	var W j
	_ = N
	o = 0
	y = m.G0
	c = y - 128
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+120)) = A
	*B(p.Add(a, v(u(c))+36)) = b(o)
	*I(p.Add(a, v(u(c))+32)) = 80
	*I(p.Add(a, v(u(c))+28)) = 16044356
	*I(p.Add(a, v(u(c))+20)) = c + 37
	*I(p.Add(a, v(u(c))+24)) = o
	C = Fn17267(m, l0, c+20, c+124, c+120, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	E = *I(p.Add(a, v(u(c))+120))
	F = *I(p.Add(a, v(u(c))+124))
	G = Fn28993(m, E, F, l2, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	J = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+4)) = 9359917
	*I(p.Add(a, u(c))) = J
	Fn52178(m, 3143, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	n = 1
c:
	U = i(*B(p.Add(a, v(u(c))+36)))
	if U != 1 {
		goto f
	}
	x = 0
	*I(p.Add(a, v(u(c))+32)) = x
	*B(p.Add(a, v(u(c))+36)) = b(x)
	V = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, V)
	a = m.M
f:
	m.G0 = c + 128
	return n
a:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if S != 1 {
		goto g
	}
	w = 0
	*I(p.Add(a, v(u(c))+32)) = w
	*B(p.Add(a, v(u(c))+36)) = b(w)
	T = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, T)
	a = m.M
g:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return 0
e:
	f = 0
	if l1 == f {
		n = f
		goto c
	}
	d = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = *I(p.Add(a, v(u(l2))+4))
	N = base.B2i32(e < d)
	if e < d {
		goto h
	}
	g = e
i:
	if g == 0 {
		l = d
		goto d
	}
	O = *I(p.Add(a, v(u(l2))+8))
	if e < d {
		goto j
	}
	q = l2 + 8
k:
	h = q
	k = g<<2 + -4
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	s = base.B2i32(u(r+-2) < 4)
	if u(r+-2) < 4 {
		l = s
		goto d
	}
	if k != 0 {
		h = h + 4
		k = k + -4
		goto l
	}
	l = s
d:
	if l == 0 {
		n = f
		goto c
	}
	t = 0
	Fn52178(m, 3149, t, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	g = L
	goto i
j:
	q = O
	goto k
}
func Fn17990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, c, q, C, d, D, r, f, E, F, g, e, G, K, s i
	var k, L, t, N, O, P, w, l, Q, x, R, S, T, U, V, W i
	var X, Y, Z, aa, ab, y, z, n, ac, A, ad, ae i
	var o, af j
	_, _, _, _, _ = R, U, X, Z, ad
	B = m.G0
	b = B - 32
	m.G0 = b
	c = l0 + 80
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	C = *I(p.Add(a, u(c)))
	if C == 0 {
		g = q
		goto b
	}
	d = q
d:
	D = Fn17936(m, l1, d)
	a = m.M
	if D != 0 {
		g = d
		goto b
	}
	r = 48
	f = d + r
	E = *I(p.Add(a, v(u(c))+16))
	F = *I(p.Add(a, u(c)))
	if f != E+F*r {
		d = f
		goto d
	}
	g = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	K = *I(p.Add(a, v(u(l0))+80))
	if e != G+K*48 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	k = Fn9012(m, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, v(u(l0))+24)) = k
	t = k
f:
	Fn17920(m, c, l1, l2, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return
e:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 2))))
	if O != 3 {
		y = e
		goto h
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = o
	*J(p.Add(a, u(b))) = o
	P = 4
	*H(p.Add(a, v(u(b))+22)) = h(P)
	w = *I(p.Add(a, v(u(l0))+20))
	if w != 0 {
		x = w
		goto i
	}
	l = Fn9012(m, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = l
	*I(p.Add(a, v(u(l0))+24)) = l
	x = l
i:
	R = Fn17727(m, b, e+24, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(b))+28))
	X = Fn17672(m, W+24, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn17561(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(b))+28))
	y = ab
h:
	z = *I(p.Add(a, v(u(l0))+20))
	if z != 0 {
		A = z
		goto j
	}
	n = Fn9012(m, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = n
	*I(p.Add(a, v(u(l0))+24)) = n
	A = n
j:
	ad = Fn17727(m, y+24, l2, A)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto g
	}
a:
	return
c:
	T = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = Fn17561(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn18177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, k, z, A, e, C, D, E, F, f, G, l, H, n i
	var J, K, o, L, q, N, O, r, P, g, Q, R, S, T, s, U i
	var V, t, W, h, X, Y, Z, aa, ab, d, ac, ad, w i
	var ae j
	_, _ = aa, ac
	x = m.G0
	c = x - 1648
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	e = m.T0[A].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	D = 1
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	w = 0
e:
	m.G0 = c + 1648
	return w
d:
	E = 0
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	F = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	l = Fn18171(m, c+8, f, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	if J == 1 {
		goto f
	}
	K = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = K
	*I(p.Add(a, u(c))) = 55167
	o = 0
	Fn52178(m, 3987, o, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		d = o
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+44))
	O = i(*B(p.Add(a, v(u(l0))+40)))
	if O != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	P = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, P)
	a = m.M
g:
	g = 0
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+28)) = g
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = N
	d = l0 + 24
b:
	ac = Fn18173(m, l)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		w = d
		goto e
	}
a:
	return 0
c:
	Z = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = Fn18173(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
f:
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = Fn18172(m, f, R, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if S == 0 {
		goto h
	}
	s = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 0 {
		d = 0
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+44))
	V = i(*B(p.Add(a, v(u(l0))+40)))
	if V != 1 {
		goto i
	}
	t = 0
	*I(p.Add(a, v(u(l0))+36)) = t
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	W = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, W)
	a = m.M
i:
	h = 0
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = U
	d = l0 + 24
	goto b
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6100, 4)))
	Fn25202(m, X+4, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	d = l1
	goto b
}
func Fn18190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, A, C, c, D, E, F, h, G, j, k, H, l, J, K i
	var n, L, N, o, O, e, P, Q, R, d, S, q, r, T, U, V i
	var s, t, f, W, X, Y, Z, w, x, aa, ab, ac, ad, ae, y i
	_ = X
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	c = m.T0[C].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		E = 1
		*B(p.Add(a, v(u(l0))+106)) = b(E)
		return 0
	}
	F = 0
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if h != 1 {
		goto e
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if G != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	if u(j) < u(k) {
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+4))
	if u(k+H) <= u(j) {
		goto b
	}
	l = l0 + 168
	J = Fn28758(m, l, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = l
		goto c
	}
	n = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		y = 0
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+44))
	N = i(*B(p.Add(a, v(u(l0))+40)))
	if N != 1 {
		goto f
	}
	o = 0
	*I(p.Add(a, v(u(l0))+36)) = o
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	O = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, O)
	a = m.M
f:
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = L
	return l0 + 24
a:
	return 0
d:
	return y
e:
	s = l0 + 168
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = t * h
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if u(f) < u(W) {
		w = t
		goto g
	}
	X = Fn28750(m, s, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+4))
	w = Z
g:
	x = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+176)) = x
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, v(u(l0))+168))
	ac = *I(p.Add(a, v(u(l0))+164))
	ad = m.T0[ac].(func(*base.Module, i, i, i, i, i) i)(m, x, aa, w, ab, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+172)) = ad
	y = s
	goto d
c:
	S = *I(p.Add(a, v(u(l0))+44))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i, i) i)(m, S, q, r, q, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = U
	return d
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Q = Fn28776(m, l1, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto c
}
func Fn18195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, w, x, e, y, z, A, C, D, E, F, d, G, k, H i
	var J, K, L, N, O, l, P, Q, R, S, T, n, U, V, W, X i
	var o, Y, q, Z, r, s, f, aa, ab, ac, g, ad, ae, af i
	var ag, h j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if x == 5 {
		goto d
	}
	e = w
e:
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 84, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		d = e
		goto f
	}
	D = *I(p.Add(a, v(u(c))+44))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 88, 4)))
	F = base.I32_div_u_s(e, E)
	d = F
f:
	G = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 188, 4)))
	ag = m.T0[J].(func(*base.Module, i) j)(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1022, 1))))
	if N&2 == 0 {
		goto g
	}
	O = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 196, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
g:
	T = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 132, 4)))
	h = m.T0[V].(func(*base.Module, i) j)(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if Y != 0 {
		goto b
	}
	if -1 < h {
		goto h
	}
	q = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 107, 1))))
	if Z&1 == q {
		f = q
		goto c
	}
h:
	if 2147483647 < v(h) {
		goto b
	}
	r = base.I32_wrap_i64(h)
	if u(d) < u(r) {
		goto i
	}
	s = r
j:
	f = s
c:
	aa = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aa)
	ab = *I(p.Add(a, v(u(l0))+44))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 88, 4)))
	g = ac * f
	*I(p.Add(a, v(u(l0))+80)) = g
	if 65535 < u(g) {
		goto k
	}
	ad = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ad)
	return
d:
	e = 22
	goto e
a:
	return
b:
	f = d
	goto c
i:
	s = d
	goto j
k:
	if !(16777215 < u(g)) {
		ae = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ae)
		return
	}
	af = 251
	*B(p.Add(a, v(u(l0))+98)) = b(af)
	return
}
func Fn18198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, k, K, L, c, N, l, O, n, o, q, P, Q, R, S, r i
	var s, t, T, U, V, w, W, e, x, y, z, X, Y, A, Z, C i
	var d, D, E, aa, ab, ac, f, ad, ae, af, g, ag, F, ah, ai, G i
	var H i
	var h j
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	c = m.T0[L].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 1 {
		goto e
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o == 0 {
		goto b
	}
f:
	return 0
a:
	return 0
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if v(base.I64_extend_i32_u(x)) <= v(h) {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	A = m.T0[Y].(func(*base.Module, i, i, i) i)(m, y, z, z+x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = base.I32_wrap_i64(h)
	if u(A) <= u(C) {
		goto d
	}
	d = l0 + 160
	D = *I(p.Add(a, v(u(c))+8))
	E = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	f = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, D, E, E+aa, A-C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(c))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if af != 1 {
		goto g
	}
	g = 0
	*I(p.Add(a, v(u(d))+12)) = g
	*B(p.Add(a, v(u(d))+16)) = b(g)
	ag = *I(p.Add(a, u(d)))
	Fn9058(m, ag)
	a = m.M
	*I(p.Add(a, u(d))) = g
g:
	F = 0
	*B(p.Add(a, v(u(d))+16)) = b(F)
	*I(p.Add(a, v(u(d))+4)) = ae - f
	ah = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(d))+8)) = ah
	ai = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(d))) = ai + f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if G != 0 {
		goto h
	}
	H = F
i:
	*I(p.Add(a, v(u(d))+12)) = H
	return d
b:
	U = *I(p.Add(a, v(u(l0))+44))
	V = i(*B(p.Add(a, v(u(l0))+40)))
	if V != 1 {
		goto j
	}
	w = 0
	*I(p.Add(a, v(u(l0))+36)) = w
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	W = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, W)
	a = m.M
j:
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = U
	return l0 + 24
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	h = m.T0[Q].(func(*base.Module, i) j)(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 1 {
		goto k
	}
	t = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		goto f
	}
	goto b
k:
	if 0 < h {
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 107, 1))))
	if T != 0 {
		goto c
	}
	goto b
d:
	return c
h:
	H = G - f
	goto i
}
func Fn18230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, x, y, z, e, A, C, k, D, E, F, G, H, J, K i
	var l, L, f, n, o, N, c, O, P, g, Q, R, S, T, U, V i
	var W, q, r, s, X, t, Y, Z, aa, h, ab, ac, ad, d i
	j = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = Fn9863(m, x, l1, 8, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = 1
		goto b
	}
	e = 1
	A = Fn12006(m, l0, l1, e, -1, e, 15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		d = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 664, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn13022(m, l0+44, G, D+4, k+-1, 11, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = 1
		goto b
	}
	l = k + -2
	L = *I(p.Add(a, v(u(l0))+128))
	if u(L) < 2 {
		t = l
		goto d
	}
	f = 4
	n = l
	o = 1
e:
	N = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(N+f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if P == 5 {
		goto f
	}
	g = O
g:
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 84, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		q = g
		goto h
	}
	U = *I(p.Add(a, v(u(c))+44))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 88, 4)))
	W = base.I32_div_u_s(g, V)
	q = W
h:
	r = q + n
	s = o + 1
	X = *I(p.Add(a, v(u(l0))+128))
	if u(s) < u(X) {
		f = f + 4
		n = r
		o = s
		goto e
	}
	t = r
d:
	Y = 31
	*B(p.Add(a, v(u(l0))+104)) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+44))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 88, 4)))
	h = aa * t
	*I(p.Add(a, v(u(l0))+80)) = h
	if 65535 < u(h) {
		goto i
	}
	ab = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ab)
c:
	d = 0
b:
	return d
a:
	return 0
f:
	g = 22
	goto g
i:
	if !(16777215 < u(h)) {
		ac = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ac)
		goto c
	}
	ad = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ad)
	goto c
}
func Fn18291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, C, c, D, E, e, F, G, H, K, L, N, O, k, P i
	var l, f, g, Q, n, o, q, R, S, r, T, d, U, V, W, X i
	var Y, s i
	var Z, t, w, x, y, z j
	h = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if E == 5 {
		goto d
	}
	e = D
e:
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		k = e
		goto f
	}
	L = *I(p.Add(a, v(u(c))+44))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 88, 4)))
	O = base.I32_div_u_s(e, N)
	k = O
f:
	P = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = f
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	*J(p.Add(a, v(u(l0))+48)) = Z
	t = base.I64_extend_i32_u(k) << 1
	w = 2
	if v(w) < v(t) {
		goto g
	}
	x = w
h:
	if f != 15060140 {
		o = f
		goto i
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = g
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if Q&4096 != 0 {
		goto j
	}
	n = 3
k:
	*I(p.Add(a, v(u(l0))+52)) = n
	o = g
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 4)))
	y = (x + 2) * base.I64_extend_i32_u(q)
	if v(y) < 16777217 {
		z = y
		goto l
	}
	R = 1
	*B(p.Add(a, v(u(l0))+105)) = b(R)
	z = 16777216
l:
	S = 31
	*B(p.Add(a, v(u(l0))+104)) = b(S)
	r = base.I32_wrap_i64(z)
	T = base.I32_rem_u_s(r, q)
	d = r - T
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto m
	}
	U = 15
	*B(p.Add(a, v(u(l0))+98)) = b(U)
b:
	X = i(*B(p.Add(a, v(u(l0))+105)))
	if X != 0 {
		s = 1
		goto n
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	s = base.B2i32(u(Y) < u(d))
n:
	*B(p.Add(a, v(u(l0))+105)) = b(s)
c:
	return h
a:
	return 0
d:
	e = 22
	goto e
g:
	x = t
	goto h
j:
	n = 1
	goto k
m:
	if !(16777215 < u(d)) {
		V = 250
		*B(p.Add(a, v(u(l0))+98)) = b(V)
		goto b
	}
	W = 251
	*B(p.Add(a, v(u(l0))+98)) = b(W)
	goto b
}
func Fn18729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, c, f, F, G, r, H, K, L, N, O, P, Q, R, T, U i
	var V, W, X, Y, s, Z, t, n, w, o, g, d, h, x, aa, y i
	var ab, z, A, l, k, e, C, ac, ad, D, ae, af, ag, ah, q, ai i
	var aj, ak, al i
	var am, an j
	_, _ = K, O
	E = m.G0
	c = E - 16
	m.G0 = c
	f = Fn18759(m, l1, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(G)
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = f
	r = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = Fn9646(m, f+16, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = Y
	s = f
i:
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(Z)
	t = s + 16
	n = l1 + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if w != 0 {
		goto j
	}
	l = n
	k = n
a:
	*I(p.Add(a, u(c))) = l
	e = *I(p.Add(a, v(u(c))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if C != 0 {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = ac
	*I(p.Add(a, u(k))) = e
	ad = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if D == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = D
l:
	ae = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, ae, e)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = af + 1
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ag)
	ah = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l0))) = ah
e:
	m.G0 = c + 16
	return
d:
	return
b:
	T = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if U != 1 {
		goto m
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < V {
		goto f
	}
	W = *I(p.Add(a, v(u(f))+16))
	X = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, W, X&2147483647)
	a = m.M
f:
	Fn9058(m, f)
	a = m.M
n:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto d
h:
	N = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	if N != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	O = Fn9042(m, i(am))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = R
	goto i
m:
	if f == 0 {
		goto n
	}
	goto f
j:
	g = n
	h = w
	o = g
	d = h
g:
	x = d + 16
	aa = Fn15126(m, t, x)
	a = m.M
	if -1 < base.I32_extend8_s(aa) {
		goto o
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != 0 {
		g = d
		h = y
		o = g
		d = h
		goto g
	}
	l = d
	k = d
	goto a
p:
	l = d
	k = z
	goto a
o:
	ab = Fn15126(m, x, t)
	a = m.M
	if -1 < base.I32_extend8_s(ab) {
		l = d
		k = o
		goto a
	}
	z = d + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A != 0 {
		g = z
		h = A
		o = g
		d = h
		goto g
	}
	goto p
k:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(q)
	*I(p.Add(a, u(l0))) = C
	*I(p.Add(a, v(u(c))+4)) = q
	if e == q {
		goto e
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if ai != 1 {
		goto q
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < aj {
		goto c
	}
	ak = *I(p.Add(a, v(u(e))+16))
	al = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, ak, al&2147483647)
	a = m.M
c:
	Fn9058(m, e)
	a = m.M
r:
	goto e
q:
	if e == 0 {
		goto r
	}
	goto c
	goto c
}
func Fn19745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, k, Q, R, l, S, z, f, g, n i
	var e, T, U, A, o j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	k = 0
	*B(p.Add(a, v(u(c))+40)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = k
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = k
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	g = 0
	*I(p.Add(a, v(u(c))+112)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(g)
	*I(p.Add(a, v(u(c))+172)) = g
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = g
	*I(p.Add(a, u(c))) = 10048460
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = l
	goto f
}
func Fn20016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, o, z, q, A, C, D, E, r, F, G, d, H, K i
	var L, c, g, e, h, l, N, n, O, s, P, Q, t, R, S, T i
	var U, f i
	var w j
	x = m.G0
	b = x - 48
	m.G0 = b
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if y != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[3])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = q
c:
	m.G0 = b + 48
	return f
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 3 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = r
		goto c
	}
b:
	return 0
e:
	G = *I(p.Add(a, v(u(l1))+12))
	d = Fn9693(m, 160, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if d == 0 {
		f = d
		goto c
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = w
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	g = K + L<<(uint(c)%32)
	e = *I(p.Add(a, v(u(l3))+24))
	h = 6
	l = 67108860
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(e)>>(uint(h)%32))&l)), 0, 4)))
	n = 255
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+e&n<<(uint(c)%32))), 0, 4)))
	s = e + 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(s)>>(uint(h)%32))&l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+s&n<<(uint(c)%32))), 0, 4)))
	t = e + c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(t)>>(uint(h)%32))&l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+t&n<<(uint(c)%32))), 0, 4)))
	T = Fn19406(m, d, b+32, O, Q, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 10088140
	f = d
	goto c
}
func Fn20020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, o, z, q, A, C, D, E, r, F, G, d, H, K i
	var L, c, g, e, h, l, N, n, O, s, P, Q, t, R, S, T i
	var U, f i
	var w j
	x = m.G0
	b = x - 48
	m.G0 = b
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if y != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[3])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	q = 0
	Fn52178(m, 3566, q, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = q
c:
	m.G0 = b + 48
	return f
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 3 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = r
		goto c
	}
b:
	return 0
e:
	G = *I(p.Add(a, v(u(l1))+12))
	d = Fn9693(m, 160, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if d == 0 {
		f = d
		goto c
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = w
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	g = K + L<<(uint(c)%32)
	e = *I(p.Add(a, v(u(l3))+24))
	h = 6
	l = 67108860
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(e)>>(uint(h)%32))&l)), 0, 4)))
	n = 255
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+e&n<<(uint(c)%32))), 0, 4)))
	s = e + 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(s)>>(uint(h)%32))&l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+s&n<<(uint(c)%32))), 0, 4)))
	t = e + c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(t)>>(uint(h)%32))&l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+t&n<<(uint(c)%32))), 0, 4)))
	T = Fn19406(m, d, b+32, O, Q, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 10088932
	f = d
	goto c
}
func Fn20157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, x, y, f, g, h, z, A, C, D, E i
	var j, F, G, k, H, J, K, l, L, N, O, P, Q, n, R, S i
	var o, T, e, d i
	q = m.G0
	c = q - 32
	m.G0 = c
	Fn20152(m, c+24, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn20153(m, c+16, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn20147(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if x&1 == 0 {
		goto d
	}
	y = i(*B(p.Add(a, v(u(c))+20)))
	if y&1 != 0 {
		goto e
	}
d:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	if f == 0 {
		goto b
	}
f:
	d = 0
c:
	m.G0 = c + 32
	return d
a:
	return 0
g:
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(l == 0))
	d = l
	goto c
b:
	R = *I(p.Add(a, v(u(l0))+44))
	S = i(*B(p.Add(a, v(u(l0))+40)))
	if S != 1 {
		goto h
	}
	o = 0
	*I(p.Add(a, v(u(l0))+36)) = o
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	T = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, T)
	a = m.M
h:
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = R
	d = l0 + 24
	goto c
e:
	g = 0
	h = *I(p.Add(a, v(u(c))+24))
	if g < h {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = C
	Fn52178(m, 1583, 0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(j)
	if j == 0 {
		goto b
	}
	d = g
	goto c
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	k = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	K = *I(p.Add(a, v(u(c))+16))
	l = Fn22692(m, G, H, J, h, K, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	if Q != 3 {
		goto g
	}
	n = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn20406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, A, l, C, g, D, n, E, o, F, G, K, L, N, q i
	var O, P, Q, e, R, S, T, r, U, s, t, V, W, f, k, X i
	var Y, w i
	var c, x, y, Z j
	d = 0
	z = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	A = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	C = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(C)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = c
	D = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if D&4096 != 0 {
		n = g
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = x
	E = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(o))+8)) = l0
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = y
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(G)
	*I(p.Add(a, u(l0))) = 10211612
	K = 243
	*B(p.Add(a, v(u(l0))+98)) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	N = *I(p.Add(a, v(u(l2))+4))
	q = L - N + 1
	*I(p.Add(a, v(u(l0))+136)) = q
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+380)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	e = Fn11998(m, Q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		S = i(m.ExcTag)
		Z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = z
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if T != 1 {
		} else {
			r = 0
			*I(p.Add(a, v(u(l0))+36)) = r
			*B(p.Add(a, v(u(l0))+40)) = b(r)
			U = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, U)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(S)
			m.ExcVals[0] = v(Z)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+112)) = e
	if e != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
		s = *I(p.Add(a, v(u(l2))+4))
		t = *I(p.Add(a, v(u(l2))+8))
		if s == t {
		} else {
			V = *I(p.Add(a, u(l2)))
			W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			f = s
			k = e + 4
			for {
				X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2+i(u(f)>>6)&67108860)), 0, 4)))
				Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+f&255<<2)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Y
				w = f + 1
				if t != w {
					f = w
					k = k + 4
					continue
				}
				break
				break
			}
		}
		return l0
	}
	*I(p.Add(a, v(u(l0))+136)) = 0
	return l0
}
func Fn20695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, B, k, C, D, l, E, F, n, d, o, q, G, K, b, L i
	var e, N, O, P, r, f, s, t, w, Q, R, x, S, T, c, y i
	var U, z, V, W, A i
	var X j
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = B
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = X
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = C
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))) = h(D)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l
	E = Fn20704(m, l, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = E
	n = *I(p.Add(a, v(u(l0))+12))
	if u(n) < 256 {
		goto b
	}
	d = g
	o = n
	q = 0
c:
	G = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+20))
	b = *I(p.Add(a, v(u(l0))+28))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if u(L-e) < 1024 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = e + 1024
	r = e
	f = o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+K<<2+d)), 0, 4))) = r
	s = q + 1
	if u(s) < u(i(u(f)>>8)) {
		d = d + 4
		o = f
		q = s
		goto c
	}
b:
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	if t == w {
		goto f
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+20))
	x = 2
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+20))
	c = t
g:
	y = i(u(c)>>6) & 67108860
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S+T<<(uint(x)%32)+y)), 0, 4)))
	z = c << 2 & 1020
	V = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(x)%32)+y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+z)), 0, 4))) = W
	A = c + 1
	if w != A {
		c = A
		goto g
	}
f:
	return l0
a:
	return 0
d:
	N = Fn52150(m, b, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+12))
	r = N
	f = P
	goto e
}
func Fn20715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, h, s, t, w, d, x, y, z, k, A, l, g, n, f i
	var C, D, E, F, G, H, o, q, e i
	var K j
	r = m.G0
	c = r - 32
	m.G0 = c
	h = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = Fn16390(m, s, 20000, c+31)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		e = h
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 384, 4))) = 18
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = Fn10178(m, x, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		e = h
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+20))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 8)))
	*J(p.Add(a, v(u(d))+156)) = K
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+164)), 0, 4))) = A
	l = *I(p.Add(a, v(u(d))+160))
	if l == 0 {
		goto c
	}
	g = l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 1
	n = *I(p.Add(a, u(g)))
	if n != 0 {
		g = n
		goto d
	}
c:
	f = 0
	*I(p.Add(a, v(u(d))+384)) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = f
	}
a:
	m.G0 = c + 32
	return e
b:
	return 0
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4)))
	if F != 1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 119519
	*I(p.Add(a, u(c))) = 953393
	Fn52178(m, 1221, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = 1
	goto a
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4)))
	if D != 1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 119519
	*I(p.Add(a, v(u(c))+16)) = 834231
	Fn52178(m, 1221, 0, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = 1
	goto a
h:
	*I(p.Add(a, v(u(d))+472)) = 1
	e = f
	goto a
g:
	*I(p.Add(a, v(u(d))+472)) = 2
	H = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 1024, 4)))
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4))) = q
	*B(p.Add(a, v(u(o))+80)) = b(q)
	e = f
	goto a
}
func Fn21957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, O, k, P, Q, R, c, S, T, f, U, o, V, l, W i
	var q, X, r, Y, s, t, Z, aa, g, ab, w, ac, n, ad, x, ae i
	var y, af, z, A, ag, C, D i
	var d, E, F, e, G, K j
	L = Fn13023(m, l0, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		D = 1
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	*I(p.Add(a, v(u(k))+52)) = P | 32
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 17710161, 1))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = Fn9693(m, 160, R, 9685386)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	f = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	U = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	o = 15060140
	*I(p.Add(a, v(u(c))+44)) = o
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	V = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(V)
	*H(p.Add(a, v(u(c))+96)) = h(f)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = d
	W = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if W&4096 != 0 {
		goto e
	}
	q = 3
f:
	*I(p.Add(a, v(u(c))+52)) = q
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = E
	X = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = Y
	*I(p.Add(a, v(u(r))+8)) = c
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	t = 0
	*I(p.Add(a, v(u(c))+128)) = t
	*I(p.Add(a, v(u(c))+112)) = t
	Z = 12
	*B(p.Add(a, v(u(c))+98)) = b(Z)
	*B(p.Add(a, v(u(c))+104)) = b(T)
	*I(p.Add(a, u(c))) = 9805716
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
g:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1040, 1))) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	D = C
c:
	return D
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return 1
a:
	return 0
d:
	if c == 0 {
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	ab = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	*H(p.Add(a, v(u(c))+96)) = h(g)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	n = 1
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = e
	ad = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ad&4096 != 0 {
		goto h
	}
	x = 3
i:
	*I(p.Add(a, v(u(c))+52)) = x
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = G
	ae = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = af
	*I(p.Add(a, v(u(y))+8)) = c
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = K
	z = 1
	*I(p.Add(a, v(u(c))+136)) = z
	*B(p.Add(a, v(u(c))+132)) = b(z)
	A = 0
	*I(p.Add(a, v(u(c))+128)) = A
	*I(p.Add(a, v(u(c))+112)) = A
	*B(p.Add(a, v(u(c))+104)) = b(aa)
	ag = 12
	*B(p.Add(a, v(u(c))+98)) = b(ag)
	*I(p.Add(a, u(c))) = 9804160
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = K
	goto g
e:
	q = l
	goto f
h:
	x = n
	goto i
}
func Fn23017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, D, e, d, f, E, F, G, g, h, H, K, L, l, q i
	var n, N, O, P, o, r, Q, R, S, T, t, U, V, W, w, X i
	var Y, Z, s, aa, ab, ac, ad, x, y, z i
	var ae, af, ag, ah, A j
	C = m.G0
	c = C - 48
	m.G0 = c
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 8))) = ae
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1752, 4))) = D
	e = 1
	d = *I(p.Add(a, v(u(l1))+1736))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if d == f {
		g = e
		goto b
	}
	if f == 0 {
		g = 1
		goto b
	}
	if f == 15060140 {
		g = 1
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	G = Fn9471(m, E, F)
	a = m.M
	g = base.B2i32(d == 15060140) | base.B2i32(G == 0)
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6332, 1))) = b(g)
	h = *I(p.Add(a, v(u(l1))+1752))
	if d == h {
		l = e
		goto c
	}
	if h == 0 {
		l = e
		goto c
	}
	if h == 15060140 {
		l = e
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	L = Fn9471(m, H, K)
	a = m.M
	l = base.B2i32(d == 15060140) | base.B2i32(L == 0)
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6333, 1))) = b(l)
	q = 1
	n = *I(p.Add(a, v(u(l1))+1732))
	if d == n {
		o = q
		goto d
	}
	if n == 0 {
		o = q
		goto d
	}
	if n == 15060140 {
		o = q
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	P = Fn9471(m, N, O)
	a = m.M
	o = base.B2i32(d == 15060140) | base.B2i32(P == 0)
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6334, 1))) = b(o)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9012, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if Q != 1 {
		goto e
	}
	R = *I(p.Add(a, u(r)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	af = *J(p.Add(a, k[6]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = af
	m.T0[S].(func(*base.Module, i, i, i))(m, r, l1, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+v(k[7])))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	ag = *J(p.Add(a, k[8]))
	*J(p.Add(a, v(u(c))+24)) = ag
	m.T0[V].(func(*base.Module, i, i, i))(m, t, l1, c+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+v(k[7])))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	ah = *J(p.Add(a, k[9]))
	*J(p.Add(a, v(u(c))+16)) = ah
	m.T0[Y].(func(*base.Module, i, i, i))(m, w, l1, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9020, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))))
	if aa != 1 {
		goto f
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = A
	ab = *I(p.Add(a, u(s)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	*J(p.Add(a, v(u(c))+8)) = A
	m.T0[ac].(func(*base.Module, i, i, i))(m, s, l1, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	x = *I(p.Add(a, v(u(l1))+v(k[4])))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = l1
	y = l1 + 5824
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = y
	z = *I(p.Add(a, v(u(l1))+v(k[5])))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4))) = y
	m.G0 = c + 48
	return 0
a:
	return 0
}
func Fn23535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, n, b, d, e, o, f, q, r, g, s, t, w, x, y i
	var z, h, A, k, l, B, C j
	_ = x
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10277592
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	*I(p.Add(a, v(u(l0))+8)) = l1
	z = *J(p.Add(a, v(u(l0))+16))
	h = z&-9007199254740992 | base.I64_extend_i32_u(l2&1073741823)<<9 | 11
	*J(p.Add(a, v(u(l0))+16)) = h
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	*I(p.Add(a, u(l0))) = 10279624
	*I(p.Add(a, v(u(l0))+4)) = c
	k = A&496 | h
	if l5 != 0 {
		goto e
	}
	l = 0
f:
	*J(p.Add(a, v(u(l0))+16)) = k | l
	if l5 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = base.I32_wrap_i64(k)
	if l1 == 0 {
		goto c
	}
	if d&464 == 16 {
		goto c
	}
	e = Fn9012(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = Fn23537(m, e, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(b))+12)) = f
c:
	g = i(u(d)>>4) & 31
	if g != 3 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
h:
	if l1 == 0 {
		goto a
	}
	if g == 31 {
		goto a
	}
	Fn23538(m, l0, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return l0
e:
	l = 2199023255552
	goto f
b:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn23539(m, b+12, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = Fn23508(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
d:
	return 0
g:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn23621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, n, b, d, e, o, f, q, r, g, s, t, w, x, y i
	var z, h, A, k, l, B, C j
	_ = x
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10277592
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	*I(p.Add(a, v(u(l0))+8)) = l1
	z = *J(p.Add(a, v(u(l0))+16))
	h = z&-9007199254740992 | base.I64_extend_i32_u(l2&1073741823)<<9 | 11
	*J(p.Add(a, v(u(l0))+16)) = h
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	*I(p.Add(a, u(l0))) = 10278192
	*I(p.Add(a, v(u(l0))+4)) = c
	k = A&496 | h
	if l5 != 0 {
		goto e
	}
	l = 0
f:
	*J(p.Add(a, v(u(l0))+16)) = k | l
	if l5 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = base.I32_wrap_i64(k)
	if l1 == 0 {
		goto c
	}
	if d&464 == 16 {
		goto c
	}
	e = Fn9012(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = Fn23638(m, e, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(b))+12)) = f
c:
	g = i(u(d)>>4) & 31
	if g != 3 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
h:
	if l1 == 0 {
		goto a
	}
	if g == 31 {
		goto a
	}
	Fn23538(m, l0, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return l0
e:
	l = 2199023255552
	goto f
b:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn23652(m, b+12, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = Fn23508(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
d:
	return 0
g:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn23650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, n, b, d, e, o, f, q, r, g, s, t, w, x, y i
	var z, h, A, k, l, B, C j
	_ = x
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10277592
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	*I(p.Add(a, v(u(l0))+8)) = l1
	z = *J(p.Add(a, v(u(l0))+16))
	h = z&-9007199254740992 | base.I64_extend_i32_u(l2&1073741823)<<9 | 11
	*J(p.Add(a, v(u(l0))+16)) = h
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	*I(p.Add(a, u(l0))) = 10278072
	*I(p.Add(a, v(u(l0))+4)) = c
	k = A&496 | h
	if l5 != 0 {
		goto e
	}
	l = 0
f:
	*J(p.Add(a, v(u(l0))+16)) = k | l
	if l5 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = base.I32_wrap_i64(k)
	if l1 == 0 {
		goto c
	}
	if d&464 == 16 {
		goto c
	}
	e = Fn9012(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = Fn23631(m, e, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(b))+12)) = f
c:
	g = i(u(d)>>4) & 31
	if g != 3 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
h:
	if l1 == 0 {
		goto a
	}
	if g == 31 {
		goto a
	}
	Fn23538(m, l0, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return l0
e:
	l = 2199023255552
	goto f
b:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn23651(m, b+12, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = Fn23508(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
d:
	return 0
g:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn23895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, e, h, k, t, f, g, l, n, o, w, x, d, y, q i
	var z, A, C, D, E, F, r, G, H, J i
	var K j
	s = m.G0
	c = s - 416
	m.G0 = c
	e = 0
b:
	h = c + 16 + e
	if e == 192 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(k)
	if k != 0 {
		e = e + 1
		goto b
	}
d:
	f = e + 2
	g = 0
e:
	l = c + 16 + f
	if g == 192 {
		goto f
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-1)), 0, 1))) = b(n)
	o = 1
	if n != 0 {
		f = f + o
		g = g + o
		goto e
	}
g:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	d = Fn9782(m, c+4, c+16, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = Fn23911(m, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if q == 0 {
		r = 0
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	r = F
i:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto j
	}
	H = *I(p.Add(a, u(d)))
	J = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
j:
	m.G0 = c + 416
	return r
c:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(t)
	goto d
f:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-1)), 0, 1))) = b(w)
	goto g
h:
	A = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn24048(m *base.Module, l0 int32) {
	a := m.M
	var z, c, b, A, C, e, s, D, f, t, E, g, w, d, x, h i
	var y, l, F, n, o, G, q, r, H, K, L, N, O, P, Q i
	var R j
	_, _, _ = H, N, P
	z = m.G0
	c = z - 16
	m.G0 = c
	b = Fn9626(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	s = Fn64572(m, C, 65536, e, e)
	a = m.M
	if s == e {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 3
c:
	D = *I(p.Add(a, u(b)))
	f = 0
	t = Fn64572(m, D, 2, f, f)
	a = m.M
	if t == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10456
d:
	E = *I(p.Add(a, u(b)))
	g = 0
	w = Fn64572(m, E, 128, g, g)
	a = m.M
	if w == g {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 209
e:
	d = 34
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 1))))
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
		goto f
	}
	l = h
g:
	F = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, F, 64, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 33 - l
	*I(p.Add(a, u(o))) = l + 513912
h:
	G = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, G, 256, q, q)
	a = m.M
	if r == q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 3
	*I(p.Add(a, u(r))) = 447013
i:
	H = Fn9627(m, b, 10456, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	P = Fn9629(m, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
b:
	l = d
	goto g
j:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn9629(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn24373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, e, f, g, c, d i
	var o, q j
	k = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10715388
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 16384
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(k)
	*I(p.Add(a, u(l0))) = 10224572
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, v(u(l0))+224)) = e
	*I(p.Add(a, v(u(l0))+112)) = e
	*J(p.Add(a, v(u(l0))+104)) = 0
	*I(p.Add(a, v(u(l0))+48)) = l4
	*I(p.Add(a, v(u(l0))+44)) = f
	if f != 0 {
		g = n
	} else {
		g = l0 + 36
	}
	*I(p.Add(a, v(u(l0))+40)) = g
	base.MemoryFill(m, l0+124, i(0), i(97))
	base.MemoryFill(m, l0+240, i(0), i(106))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 8))) = 0
	c = 0
	*I(p.Add(a, v(u(l0))+64)) = c
	*I(p.Add(a, v(u(l0))+352)) = 16843009
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+364)), 0, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+76)) = c
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	d = 14814388
	*I(p.Add(a, v(u(l0))+56)) = d
	*I(p.Add(a, v(u(l0))+88)) = c
	*I(p.Add(a, v(u(l0))+72)) = l0 + 68
	*I(p.Add(a, v(u(l0))+68)) = d
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+84)) = l0 + 80
	*I(p.Add(a, v(u(l0))+80)) = d
	*I(p.Add(a, v(u(l0))+96)) = l0 + 92
	*I(p.Add(a, v(u(l0))+92)) = d
	return l0
}
func Fn24843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, f, r, s j
	var t, b, w, x, y, z, A, g, B, k, c, d, l, C, D, E i
	var F, G, K, L, n, N, o i
	_ = z
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 8589934592
	*J(p.Add(a, v(u(b))+32)) = 256
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(b))+12)) = w
	*I(p.Add(a, v(u(b))+8)) = l0
	Fn24865(m, b, b+12, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	f = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	d = c + -24
	*I(p.Add(a, v(u(l0))+44)) = d
	if l0 == d {
		goto a
	}
	l = c + -2
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	D = 0
	*H(p.Add(a, u(l))) = h(D)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 2))) = h(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = r
	*J(p.Add(a, u(l0))) = s
	*H(p.Add(a, v(u(l0))+22)) = h(C)
a:
	G = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+44)) = G
	Fn17587(m, l0+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	n = b + 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn9058(m, N)
	a = m.M
	o = *I(p.Add(a, v(u(n))+4))
	if o == 0 {
		goto e
	}
	Fn9018(m, o, 1)
	a = m.M
e:
	m.G0 = b + 48
	return l0
c:
	y = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn17586(m, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = b + 12
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn9058(m, B)
	a = m.M
	k = *I(p.Add(a, v(u(g))+4))
	if k == 0 {
		goto f
	}
	Fn9018(m, k, 1)
	a = m.M
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
b:
	return 0
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, c, q, C, d, D, r, f, E, F, g, e, G, K, s i
	var k, L, t, N, O, P, w, l, Q, x, R, S, T, U, V, W i
	var X, Y, Z, aa, ab, y, z, n, ac, A, ad, ae i
	var o, af j
	_, _, _, _, _ = R, U, X, Z, ad
	B = m.G0
	b = B - 32
	m.G0 = b
	c = l0 + 80
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	C = *I(p.Add(a, u(c)))
	if C == 0 {
		g = q
		goto b
	}
	d = q
d:
	D = Fn17936(m, l1, d)
	a = m.M
	if D != 0 {
		g = d
		goto b
	}
	r = 48
	f = d + r
	E = *I(p.Add(a, v(u(c))+16))
	F = *I(p.Add(a, u(c)))
	if f != E+F*r {
		d = f
		goto d
	}
	g = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	K = *I(p.Add(a, v(u(l0))+80))
	if e != G+K*48 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	k = Fn9012(m, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, v(u(l0))+24)) = k
	t = k
f:
	Fn17920(m, c, l1, l2, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return
e:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 2))))
	if O != 3 {
		y = e
		goto h
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = o
	*J(p.Add(a, u(b))) = o
	P = 4
	*H(p.Add(a, v(u(b))+22)) = h(P)
	w = *I(p.Add(a, v(u(l0))+20))
	if w != 0 {
		x = w
		goto i
	}
	l = Fn9012(m, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = l
	*I(p.Add(a, v(u(l0))+24)) = l
	x = l
i:
	R = Fn17727(m, b, e+24, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(b))+28))
	X = Fn17672(m, W+24, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn17561(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(b))+28))
	y = ab
h:
	z = *I(p.Add(a, v(u(l0))+20))
	if z != 0 {
		A = z
		goto j
	}
	n = Fn9012(m, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = n
	*I(p.Add(a, v(u(l0))+24)) = n
	A = n
j:
	ad = Fn17727(m, y+24, l2, A)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto g
	}
a:
	return
c:
	T = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = Fn17561(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn25107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, k, l, n, f, o, c, q, r, s, t, w, x, y i
	var z, g, A, B, C, D, E, F, G, d, H, J, K, L i
	var N, O j
	_, _, _, _ = D, F, H, K
	h = m.G0
	b = h - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 0
	*I(p.Add(a, v(u(b))+72)) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(b))+24)) = e
	base.MemoryFill(m, b+28, i(0), i(40))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, v(u(b))+68)) = k
	*I(p.Add(a, v(u(e))+184)) = b + 24
	*I(p.Add(a, v(u(b))+20)) = 0
	l = Fn46334(m, l0, l1, 2, b+76)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 1
	if l != 0 {
		d = f
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+1028))
	c = Fn11138(m, b+8, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn46840(m, o, c, b+20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, u(c)))
	Fn9058(m, z)
	a = m.M
e:
	if r != 0 {
		d = f
		goto c
	}
	g = *I(p.Add(a, v(u(b))+20))
	if g != 0 {
		goto f
	}
	d = 0
c:
	H = Fn46843(m, b+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = Fn46335(m, b+72)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.G0 = b + 80
	return d
a:
	C = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn46843(m, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn46335(m, b+72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
b:
	return 0
d:
	t = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
f:
	A = Fn25106(m, g, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
}
func Fn25279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, h, C, E, F, G, H, K, L, N, s, c, O, t, P i
	var Q, R, S, T, w, e, U, x, V, W, b, X, f, g i
	var k, Y, l, n, Z, o, aa, q, r, ab, ac, ad j
	var y, ae, af, ag d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 932, 4)))
	if h == 0 {
		g = l1
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 524, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if F != 0 {
		g = l1
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch K + -74 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		g = l1
	}
b:
	return g
c:
	T = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 344, 4)))
	if w != 0 {
		goto e
	}
	r = 0
f:
	V = *I(p.Add(a, v(u(l0))+4))
	ab = Fn25144(m, l0, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = Fn13915(m, V, l1, r, ab)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*D(p.Add(a, v(u(b))+56)) = y
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*D(p.Add(a, v(u(b))+80)) = ae
	af = *D(p.Add(a, v(u(f))+72))
	*D(p.Add(a, v(u(b))+72)) = af
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	ag = *D(p.Add(a, v(u(f))+64))
	*D(p.Add(a, v(u(b))+64)) = base.F64_add(base.F64_mul(y, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(ac&(ad^-1)))), d(0.1))), ag)
	g = b
	goto b
d:
	N = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 344, 4)))
	if s != 0 {
		goto g
	}
	n = 0
h:
	P = *I(p.Add(a, v(u(l0))+4))
	Z = Fn27460(m, l0, base.B2i32(base.I64_popcnt(n) == 1))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn13916(m, P, l1, n, Z)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return R
	}
a:
	return 0
g:
	c = s
	k = 0
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 495, 1))))
	if O != 1 {
		l = k
		goto j
	}
	Y = *J(p.Add(a, v(u(c))+48))
	l = Y | k
j:
	t = *I(p.Add(a, v(u(c))+212))
	if t != 0 {
		c = t
		k = l
		goto i
	}
	n = l
	goto h
e:
	e = w
	o = 0
k:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 495, 1))))
	if U != 1 {
		q = o
		goto l
	}
	aa = *J(p.Add(a, v(u(e))+48))
	q = aa | o
l:
	x = *I(p.Add(a, v(u(e))+212))
	if x != 0 {
		e = x
		o = q
		goto k
	}
	r = q
	goto f
}
func Fn25547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, K, L, o, f, g, c, N, O, t, w, P, Q, R, d i
	var x, S, T, U, q, y, V, z, W, h, k, X, Y, A, Z, r i
	var aa, ab, ac, ad, ae, af, l, C, D, e, ag, ah, E, ai, aj, ak i
	var n, s i
	var F, G, al j
	H = m.G0
	b = H - 32
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 428, 4)))
	if K != 0 {
		s = 0
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = L + 32
	o = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = 32
	G = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(F)%64) | G
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(o))) = base.I64_extend_i32_u(c)<<(uint(F)%64) | G
	if c == g {
		goto c
	}
	N = *I(p.Add(a, u(f)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = 2
	w = N + O<<(uint(t)%32)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(c)>>6)&67108860)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+c&255<<(uint(t)%32))), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 109, 1))))
	if R != 1 {
		q = c
		goto b
	}
	d = c + 1
f:
	if g == d {
		goto g
	}
	x = 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(d)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+d&255<<2)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 109, 1))))
	if U != x {
		goto h
	}
	d = d + x
	goto f
a:
	m.G0 = b + 32
	return s
i:
	y = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+28))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if y == z {
		goto d
	}
	W = *I(p.Add(a, v(u(b))+12))
	h = W
	k = y
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	A = 2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(X+Y<<(uint(A)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Z+k&255<<(uint(A)%32))), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 111, 1))))
	if aa&1 == 0 {
		l = h
		C = k
		goto e
	}
	ab = *I(p.Add(a, u(r)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 188, 4)))
	al = m.T0[ac].(func(*base.Module, i) j)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	if al&-2305843009213693953 == 0 {
		goto l
	}
	s = 0
	goto a
c:
	goto i
b:
	*I(p.Add(a, v(u(o))+4)) = q
	goto c
h:
	q = d + 0
	goto b
g:
	q = g
	goto b
d:
	s = 1
	goto a
e:
	D = *I(p.Add(a, v(u(b))+24))
	e = C + 1
m:
	if D == e {
		n = D
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	E = 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ah<<(uint(E)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+e&255<<(uint(E)%32))), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 109, 1))))
	if ak != 0 {
		e = e + 1
		goto m
	}
	n = e + 0
n:
	*I(p.Add(a, v(u(b))+16)) = n
	if n != z {
		h = l
		k = n
		goto j
	}
	goto d
l:
	ae = *I(p.Add(a, v(u(b))+12))
	af = *I(p.Add(a, v(u(b))+16))
	l = ae
	C = af
	goto e
k:
	return 0
}
func Fn25604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, d, l, n, e, o, q, r, s, f, g, t, w, x, y i
	var z, A, h, C, D, j, E, F, G, H, c i
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	d = 1
	l = Fn46337(m, l0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, u(l3)))
	if e == 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 194, 1))))
	if o&64 != 0 {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 919566
	Fn52178(m, 1235, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 64
	return c
a:
	return 0
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(l1))+156))
	if s != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l1))+100))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 332, 4)))
	if t == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 884355
	Fn52178(m, 1235, 0, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = d
	goto b
g:
	h = *I(p.Add(a, v(u(l1))+100))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1800, 4)))
	if C == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 420389
	Fn52178(m, 1235, 0, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 1
	goto b
d:
	z = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 1000452
	*I(p.Add(a, v(u(b))+32)) = z
	Fn52178(m, 1471, 0, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
	goto b
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 489, 1))))
	if x != 1 {
		goto d
	}
	y = i(*B(p.Add(a, v(u(l1))+488)))
	if y != 0 {
		goto g
	}
	goto d
h:
	j = *I(p.Add(a, v(u(h))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, j, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G ^ 1
	goto b
}
func Fn25607(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, c, d, s, t, w, x, y, z, e, A, C, D, E i
	var F, G, H, K, L, N, O, f, P, Q, R, S, T, V, W, X i
	var Y, Z, aa, ab, ac, g, ad, h, ae, af, ag, ah, l, n, ai, aj i
	var ak, al i
	var am j
	_, _ = V, Z
	o = m.G0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, 0, 14770328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4316, 8))) = am
	d = *I(p.Add(a, v(u(c))+v(k[11])))
	if d == 0 {
		e = c
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3300), 4))), u(w))
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	e = z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6096, 4))) = 0
	Fn23920(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if D != 1 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = Fn28316(m, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+8))
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
c:
	S = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	V = Fn28317(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = Fn28315(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	g = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Fn23896(m, ac, g, ae, af, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 308, 4)))
	if n == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	m.T0[n].(func(*base.Module, i))(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	f = Fn28313(m, O, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	R = f ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	if f == 0 {
		goto f
	}
	goto c
g:
	return 0
}
func Fn25830(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var q, d, b, r, k, s, l, c, f, t, w, x, g, y, z, n i
	var A, B, C, D, E, F, G, J, K, o, L, N, O, P, Q, R i
	var T i
	var e, U j
	_, _ = E, N
	q = m.G0
	d = q - 16
	m.G0 = d
	b = Fn9646(m, d, 10674)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = l2
	k = 1
d:
	if e != 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if l < 0 {
		goto f
	}
	c = l
g:
	f = Fn14961(m, l0, c+1, d+15)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if x < 0 {
		goto h
	}
	g = f
i:
	if c == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	y = *I(p.Add(a, u(b)))
	z = i(*S(p.Add(a, v(u(b))+11)))
	if z < 0 {
		goto j
	}
	n = b
k:
	base.MemoryCopy(m, g, n, c)
c:
	A = 125
	*H(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 2))) = h(A)
	B = i(*S(p.Add(a, v(u(b))+11)))
	if 0 <= B {
		goto l
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
l:
	m.G0 = d + 16
	return
b:
	return
m:
	e = (e + -1) & e
	k = 0
	goto d
a:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < Q {
		goto n
	}
	R = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
e:
	if k&1 != 0 {
		goto o
	}
	E = Fn7953(m, b, 1409934, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 288, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+base.I32_wrap_i64(base.I64_ctz(e))*48)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 232, 4)))
	L = Fn9478(m, o)
	a = m.M
	N = Fn7953(m, b, o, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
f:
	c = s
	goto g
h:
	g = w
	goto i
j:
	n = y
	goto k
}
func Fn26004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, E, k, F, d, G, l, H, e, g, c, h, n, K i
	var s, t, L, N, O, P, Q, f, w, x, y, z, A, C, D i
	var o j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+36))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l0))+8))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	d = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if G != 2 {
		goto a
	}
	o = *J(p.Add(a, u(d)))
	l = base.I32_wrap_i64(j(v(o) >> 32))
	if u(l) < u(b) {
		goto a
	}
	H = i(*B(p.Add(a, v(u(d))+8)))
	if F&255 != H&255 {
		goto a
	}
	if b != 0 {
		goto d
	}
	if 4294967296 <= v(o) {
		goto d
	}
	return 1
e:
	return D
c:
	D = 0
	goto e
a:
	C = d + 40
	if C != r+q*40 {
		d = C
		goto g
	}
	goto c
d:
	e = base.I32_wrap_i64(o)
	g = l
	c = 0
	h = 1
	n = base.B2i32(b != 0)
f:
	if u(g) < u(b-c) {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k+K*12)), 4, 4)))
	if n&1 == 0 {
		goto b
	}
	t = E + c<<3
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k+L*12)), 4, 4)))
	if N != s {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if O != P {
		goto b
	}
	f = c + 1
h:
	w = g + -1
	x = e + 8
	y = 1
	z = h + y
	A = base.B2i32(u(f) < u(b))
	if u(f) < u(b) {
		e = x
		g = w
		c = f
		h = z
		n = A
		goto f
	}
	if u(h) < u(l) {
		e = x
		g = w
		c = f
		h = z
		n = A
		goto f
	}
	D = y
	goto e
b:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+s*12)), 8, 1))))
	if Q != 1 {
		goto a
	}
	f = c
	goto h
}
func Fn26387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, n, b, w, f, o, d, g, q, h, x, y, j, e, r i
	var k, z, s, l i
	t = m.G0
	c = t - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	if l3 != 0 {
		goto c
	}
	q = 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l1 == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	m.T0[x].(func(*base.Module, i, i, i, i))(m, l0, l1, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	j = 0
	if h == j {
		l = j
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+-8)), 0, 4)))
	r = h + -12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if k == 0 {
		s = e
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	s = z
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4))) = s
	Fn9058(m, r)
	a = m.M
	l = j
b:
	m.G0 = c + 16
	return l
c:
	n = Fn9478(m, l3)
	a = m.M
	b = Fn52206(m, n+13, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		l = 1
		goto b
	}
	f = b + 12
	o = n + 1
	if o == 0 {
		goto i
	}
	base.MemoryCopy(m, f, l3, o)
i:
	*I(p.Add(a, v(u(c))+12)) = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if d == 0 {
		goto j
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	*I(p.Add(a, u(d))) = b
l:
	*I(p.Add(a, v(u(l0))+1352)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	q = f
	goto d
a:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	goto l
e:
	*I(p.Add(a, u(l2))) = q
	goto f
}
func Fn26554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, B, k, C, D, l, E, F, n, d, o, q, G, K, b, L i
	var e, N, O, P, r, f, s, t, w, Q, R, x, S, T, c, y i
	var U, z, V, W, A i
	var X j
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = B
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = X
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = C
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))) = h(D)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l
	E = Fn21304(m, l, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = E
	n = *I(p.Add(a, v(u(l0))+12))
	if u(n) < 256 {
		goto b
	}
	d = g
	o = n
	q = 0
c:
	G = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+20))
	b = *I(p.Add(a, v(u(l0))+28))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if u(L-e) < 1024 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = e + 1024
	r = e
	f = o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+K<<2+d)), 0, 4))) = r
	s = q + 1
	if u(s) < u(i(u(f)>>8)) {
		d = d + 4
		o = f
		q = s
		goto c
	}
b:
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	if t == w {
		goto f
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+20))
	x = 2
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+20))
	c = t
g:
	y = i(u(c)>>6) & 67108860
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S+T<<(uint(x)%32)+y)), 0, 4)))
	z = c << 2 & 1020
	V = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(x)%32)+y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+z)), 0, 4))) = W
	A = c + 1
	if w != A {
		c = A
		goto g
	}
f:
	return l0
a:
	return 0
d:
	N = Fn52150(m, b, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+12))
	r = N
	f = P
	goto e
}
func Fn26630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, r, s, f, g, h, t, w, x, y, z, A, C, d, l i
	var D, e, E, n, F, o, G, H, K, L, N, O, P, Q, R, T i
	var U j
	_, _, _, _ = r, x, E, H
	q = m.G0
	c = q - 32
	m.G0 = c
	r = Fn28764(m, l2, 1533579, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if f == 0 {
		goto d
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(g)
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+16)) = f
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	t = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+12)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn44023(m, w, h, c+12, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
a:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17823656, 4)))
	Fn16256(m, A, z, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	l = *I(p.Add(a, k[12]))
	*I(p.Add(a, v(u(c))+20)) = l
	D = *I(p.Add(a, v(u(c))+4))
	e = i(*S(p.Add(a, v(u(c))+11)))
	E = base.B2i32(e < d)
	if e < d {
		goto e
	}
	n = e
f:
	*I(p.Add(a, v(u(c))+16)) = n
	F = *I(p.Add(a, u(c)))
	if e < d {
		goto g
	}
	o = c
h:
	*I(p.Add(a, v(u(c))+12)) = o
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = Fn44023(m, G, l, c+12, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	Q = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < Q {
		goto b
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
	goto b
c:
	L = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
e:
	n = D
	goto f
g:
	o = F
	goto h
}
func Fn27193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, g, k, l, A, B, C, D, n, o, c, E i
	var F, q, G, d, K, L, N, O, r, P, Q, R, S, T, s, e i
	var f, t j
	_ = C
	w = m.G0
	b = w - 48
	m.G0 = b
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	g = b + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 2))) = h(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = 4294967616
	*J(p.Add(a, v(u(b))+8)) = t
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 300, 4)))
	*J(p.Add(a, u(b))) = t
	C = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, l, b, 2, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+20))
	o = *I(p.Add(a, u(g)))
	if n == o {
		e = k
		goto b
	}
	c = n
e:
	E = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, v(u(b))+36))
	q = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G+c&255<<(uint(q)%32))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, r, P, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto c
	}
	e = 1
b:
	m.G0 = b + 48
	return e
a:
	return 0
d:
	e = 0
	goto b
c:
	s = c + 1
	if o != s {
		c = s
		goto e
	}
	goto d
	goto d
}
func Fn27268(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, ad, c, ae, d, A, C, af, D, E, ag, ah, j, e, F, G i
	var ai, H, J, aj, ak, K, L, l, N, O, n, P, Q, o, R, f i
	var S, q, T, U, r, V, W, s, t, al, w, x, y, X, Y, Z i
	var aa, ab, z, ac, am, an, ao, ap, g i
	h = 0
	ad = m.G0
	c = ad - 1024
	m.G0 = c
	if l0 == h {
		g = h
		goto a
	}
	ae = Fn9478(m, l0)
	a = m.M
	if 511 < u(ae) {
		g = h
		goto a
	}
	d = 0
g:
	A = c + d
	if l0+510-l0 == d {
		goto h
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	if C != 0 {
		d = d + 1
		goto g
	}
i:
	if d == 0 {
		goto b
	}
	D = c + d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-1)), 0, 1))))
	if E == 0 {
		goto c
	}
	if E == 47 {
		goto c
	}
	ag = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(ag)
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+1)), 0, 1))) = b(ah)
b:
	j = c + 512
	e = 0
j:
	F = j + e
	if 510 == e {
		goto k
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(G)
	if G != 0 {
		e = e + 1
		goto j
	}
l:
	if e == 0 {
		goto d
	}
	H = j + e
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+-1)), 0, 1))))
	if J == 0 {
		goto e
	}
	if J == 47 {
		goto e
	}
	aj = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aj)
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+1)), 0, 1))) = b(ak)
d:
	K = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 1))))
	if L == K {
		o = K
		goto m
	}
	l = c + 512
	N = L
	O = 0
n:
	if N&255 == 47 {
		goto o
	}
	n = O
p:
	P = l + 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 0 {
		l = P
		N = Q
		O = n
		goto n
	}
	o = n
m:
	R = 1
	if o != 0 {
		goto q
	}
	f = 0
r:
	S = i(*B(p.Add(a, u(c))))
	if S == 0 {
		s = 0
		goto s
	}
	q = c
	T = 0
	U = S
t:
	if U&255 == 47 {
		goto u
	}
	r = T
v:
	V = q + 1
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if W != 0 {
		q = V
		T = r
		U = W
		goto t
	}
	s = r
s:
	if s != 0 {
		goto w
	}
	t = 0
x:
	if u(t) < u(f) {
		g = R
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if al != 0 {
		goto y
	}
	w = 0
	if f == w {
		z = w
		goto f
	}
	x = c + 512
	y = c
	X = f
z:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if Y != Z {
		goto A
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		x = x + aa
		y = y + aa
		X = ab
		goto z
	}
	z = w
f:
	g = base.B2i32(z != 0)
a:
	m.G0 = c + 1024
	return g
h:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(af)
	goto i
c:
	goto b
k:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+e)), 0, 1))) = b(ai)
	goto l
e:
	goto d
o:
	n = l
	goto p
q:
	f = o - (c + 512) + R
	goto r
u:
	r = q
	goto v
w:
	t = s - c + 1
	goto x
y:
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 112, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i, i, i, i) i)(m, ac, c, t, c+512, f, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto B
	}
	g = base.B2i32(ao != 0)
	goto a
A:
	z = Y - Z
	goto f
B:
	return 0
}
func Fn28875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, q, r, s, t, w, e, x, y, z, A i
	var C, f, D, E, F, G, H, g, J, K, L, N, O, h, P, Q i
	var R i
	var S j
	k = m.G0
	c = k - 64
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(d)
	*B(p.Add(a, v(u(c))+36)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = n
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*B(p.Add(a, v(u(c))+4)) = b(d)
	*I(p.Add(a, u(c))) = l
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = Fn28912(m, c+32, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	G = i(*B(p.Add(a, v(u(c))+24)))
	if G != 1 {
		goto b
	}
	H = i(*B(p.Add(a, v(u(c))+4)))
	if H&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = i(*B(p.Add(a, v(u(c))+56)))
	if N != 1 {
		goto c
	}
	O = i(*B(p.Add(a, v(u(c))+36)))
	if O&1 != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(c))+32))
	if h == 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	m.G0 = c + 64
	return base.B2i32(q == 0)
f:
	s = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if t != 1 {
		goto d
	}
	w = i(*B(p.Add(a, v(u(c))+4)))
	if w&1 != 0 {
		goto d
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if A != 1 {
		goto e
	}
	C = i(*B(p.Add(a, v(u(c))+36)))
	if C&1 != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(c))+32))
	if f == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn28956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, h, e, l, z, c, A, B, C, D, n, o, f, q, r i
	var E, s, t, F, G, g, d, H, J, K, L, w, N, O, P, Q i
	var x, R, S, T i
	var U j
	y = m.G0
	b = y - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l1 == h {
		goto d
	}
	e = l1
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	switch A + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		n = 0
	}
b:
	m.G0 = c + 16
	if n == 0 {
		f = e
		goto h
	}
	o = e + 4
	if o != h {
		e = o
		goto e
	}
	f = o
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	q = 10838892
	r = 16046
	if f == h {
		g = q
		d = r
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 5 < u(s) {
		g = q
		d = r
		goto a
	}
	t = s << 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 10839152, 4)))
	G = *I(p.Add(a, v(u(t))+v(k[14])))
	g = F
	d = G
a:
	*I(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+20)) = d
	H = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, b+12, l0, b+28, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(b))+24))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if x == 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(b))+12))
	m.T0[x].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
j:
	m.G0 = b + 32
	return H
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	g = 10838892
	d = 16046
	goto a
g:
	Fn28990(m, c+8, l, 1)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = base.B2i32(u(C) < u(D))
	goto b
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = base.B2i32(B == 0)
	goto b
i:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if w == 0 {
		goto l
	}
	N = *I(p.Add(a, v(u(b))+12))
	m.T0[w].(func(*base.Module, i))(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return 0
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn29674(m, l0, l1, l2, l5)
	z = Fn29673(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn29673(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn29673(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn29685(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn29685(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn29685(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn29685(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn29716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn29714(m, l0, l1, l2, l5)
	z = Fn29713(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn29713(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn29713(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn29723(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn29723(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn29723(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn29723(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn30119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn30117(m, l0, l1, l2, l5)
	z = Fn30116(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn30116(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn30116(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn30126(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn30126(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn30126(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn30126(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn30154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn30152(m, l0, l1, l2, l5)
	z = Fn30151(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn30151(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn30151(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn30161(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn30161(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn30161(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn30161(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn30308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 144
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn30306(m, l0, l1, l2, l5)
	z = Fn30305(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		A = Fn30305(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			B = Fn30305(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn30315(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(144))
		base.MemoryCopy(m, l3, l4, i(144))
		base.MemoryCopy(m, l4, a, i(144))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn30315(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(144))
			base.MemoryCopy(m, l2, l3, i(144))
			base.MemoryCopy(m, l3, a, i(144))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn30315(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn30315(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, l1, i(144))
					base.MemoryCopy(m, l1, a, i(144))
				}
			}
		}
	}
	m.G0 = a + 144
	return
}
func Fn30341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 144
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn30339(m, l0, l1, l2, l5)
	z = Fn30338(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		A = Fn30338(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			B = Fn30338(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	h = 92
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn30348(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(144))
		base.MemoryCopy(m, l3, l4, i(144))
		base.MemoryCopy(m, l4, a, i(144))
		l = 92
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn30348(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(144))
			base.MemoryCopy(m, l2, l3, i(144))
			base.MemoryCopy(m, l3, a, i(144))
			q = 92
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn30348(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				t = 92
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn30348(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, l1, i(144))
					base.MemoryCopy(m, l1, a, i(144))
				}
			}
		}
	}
	m.G0 = a + 144
	return
}
func Fn30754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn30752(m, l0, l1, l2, l5)
	z = Fn30751(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn30751(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn30751(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn30761(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn30761(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn30761(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn30761(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn30972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn30968(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn30978(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn30977(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, o, c, q, Y, Z, aa, ab, b, r, ac, ad, ae, f i
	var s, af, ag, ah, t, ai, aj, ak, al, am, g, an, w, x, e, y i
	var z, A, ao, ap, aq, B, C, ar, as, at, E, F, h, G, H, au i
	var K, L, av, N, O i
	var aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, P, aG, aH, Q, aI, aJ, R, aK, aL, S, T, aM, U, V d
	var W, X d
	_, _, _ = an, au, av
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	l = 16
	n = 24
	o = l3 + k*n
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ax
	c = l3 + k*56
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ay
	q = 72
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = aD
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn31189(m, l5)
	a = m.M
	ab = Fn31190(m, l5)
	a = m.M
	b = Fn29558(m, Z, aa, ab)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ae = Fn31190(m, l5)
	a = m.M
	f = Fn29558(m, ac, ad, ae)
	a = m.M
	s = *I(p.Add(a, v(u(l5))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	ah = Fn31189(m, l5)
	a = m.M
	t = Fn29558(m, af, ag, ah)
	a = m.M
	if f != t {
		goto a
	}
	ai = *I(p.Add(a, v(u(l5))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = Fn31190(m, l5)
	a = m.M
	al = Fn31189(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	if am*b != -1 {
		goto c
	}
	g = 1
	an = base.B2i32(b == g)
	if b == g {
		goto d
	}
	w = g
e:
	*I(p.Add(a, v(u(l2))+144)) = w
	if b == g {
		goto f
	}
	x = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = x
	return
a:
	if t*f == -1 {
		goto h
	}
	au = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	K = 2
j:
	*I(p.Add(a, v(u(l2))+144)) = K
	if b == -1 {
		goto k
	}
	L = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = L
	return
c:
	if b != 0 {
		goto a
	}
	e = 2
	y = Fn30929(m, l0, e)
	a = m.M
	aE = *D(p.Add(a, v(u(l2))+8))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = base.F64_sub(aE, aF)
	aG = *D(p.Add(a, v(u(l2))+16))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	Q = base.F64_sub(aG, aH)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	z = Fn31170(m, l1, e)
	a = m.M
	aI = *D(p.Add(a, v(u(l2))+8))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	R = base.F64_sub(aI, aJ)
	aK = *D(p.Add(a, v(u(l2))+16))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	S = base.F64_sub(aK, aL)
	T = base.F64_add(base.F64_mul(R, R), base.F64_mul(S, S))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = T
	aM = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aM, T) == 0 {
		goto m
	}
	A = 1
	ao = Fn31170(m, l1, A)
	a = m.M
	ap = Fn31170(m, l1, e)
	a = m.M
	aq = Fn30929(m, l0, e)
	a = m.M
	U = Fn30739(m, ao, ap, aq, l6)
	a = m.M
	V = d(0)
	B = base.F64_gt(U, V)
	if B|base.F64_lt(U, V) != A {
		goto b
	}
	h = B
n:
	if h != 0 {
		goto o
	}
	G = 1
p:
	*I(p.Add(a, v(u(l2))+144)) = G
	if h != 0 {
		goto q
	}
	H = 2
r:
	*I(p.Add(a, v(u(l2))+40)) = H
s:
	return
d:
	w = 2
	goto e
f:
	x = 1
	goto g
b:
	F = 4
	*I(p.Add(a, v(u(l2))+144)) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	goto s
m:
	C = 1
	ar = Fn30929(m, l0, C)
	a = m.M
	as = Fn30929(m, l0, e)
	a = m.M
	at = Fn31170(m, l1, e)
	a = m.M
	W = Fn30739(m, ar, as, at, l6)
	a = m.M
	X = d(0)
	E = base.F64_lt(W, X)
	if base.F64_gt(W, X)|E == C {
		h = E
		goto n
	}
	goto b
o:
	G = 2
	goto p
q:
	H = 1
	goto r
h:
	av = base.B2i32(f == -1)
	if f == -1 {
		goto t
	}
	N = 2
u:
	*I(p.Add(a, v(u(l2))+144)) = N
	if f == -1 {
		goto v
	}
	O = 1
w:
	*I(p.Add(a, v(u(l2))+40)) = O
	return
i:
	K = 1
	goto j
k:
	L = 2
	goto l
t:
	N = 1
	goto u
v:
	O = 2
	goto w
}
func Fn31180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31176(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31186(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31185(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, o, c, q, Y, Z, aa, ab, b, r, ac, ad, ae, f i
	var s, af, ag, ah, t, ai, aj, ak, al, am, g, an, w, x, e, y i
	var z, A, ao, ap, aq, B, C, ar, as, at, E, F, h, G, H, au i
	var K, L, av, N, O i
	var aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, P, aG, aH, Q, aI, aJ, R, aK, aL, S, T, aM, U, V d
	var W, X d
	_, _, _ = an, au, av
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	l = 16
	n = 24
	o = l3 + k*n
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ax
	c = l3 + k*56
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ay
	q = 72
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = aD
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn31244(m, l5)
	a = m.M
	ab = Fn31245(m, l5)
	a = m.M
	b = Fn29558(m, Z, aa, ab)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ae = Fn31245(m, l5)
	a = m.M
	f = Fn29558(m, ac, ad, ae)
	a = m.M
	s = *I(p.Add(a, v(u(l5))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	ah = Fn31244(m, l5)
	a = m.M
	t = Fn29558(m, af, ag, ah)
	a = m.M
	if f != t {
		goto a
	}
	ai = *I(p.Add(a, v(u(l5))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = Fn31245(m, l5)
	a = m.M
	al = Fn31244(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	if am*b != -1 {
		goto c
	}
	g = 1
	an = base.B2i32(b == g)
	if b == g {
		goto d
	}
	w = g
e:
	*I(p.Add(a, v(u(l2))+144)) = w
	if b == g {
		goto f
	}
	x = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = x
	return
a:
	if t*f == -1 {
		goto h
	}
	au = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	K = 2
j:
	*I(p.Add(a, v(u(l2))+144)) = K
	if b == -1 {
		goto k
	}
	L = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = L
	return
c:
	if b != 0 {
		goto a
	}
	e = 2
	y = Fn30929(m, l0, e)
	a = m.M
	aE = *D(p.Add(a, v(u(l2))+8))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = base.F64_sub(aE, aF)
	aG = *D(p.Add(a, v(u(l2))+16))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	Q = base.F64_sub(aG, aH)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	z = Fn30929(m, l1, e)
	a = m.M
	aI = *D(p.Add(a, v(u(l2))+8))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	R = base.F64_sub(aI, aJ)
	aK = *D(p.Add(a, v(u(l2))+16))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	S = base.F64_sub(aK, aL)
	T = base.F64_add(base.F64_mul(R, R), base.F64_mul(S, S))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = T
	aM = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aM, T) == 0 {
		goto m
	}
	A = 1
	ao = Fn30929(m, l1, A)
	a = m.M
	ap = Fn30929(m, l1, e)
	a = m.M
	aq = Fn30929(m, l0, e)
	a = m.M
	U = Fn30739(m, ao, ap, aq, l6)
	a = m.M
	V = d(0)
	B = base.F64_gt(U, V)
	if B|base.F64_lt(U, V) != A {
		goto b
	}
	h = B
n:
	if h != 0 {
		goto o
	}
	G = 1
p:
	*I(p.Add(a, v(u(l2))+144)) = G
	if h != 0 {
		goto q
	}
	H = 2
r:
	*I(p.Add(a, v(u(l2))+40)) = H
s:
	return
d:
	w = 2
	goto e
f:
	x = 1
	goto g
b:
	F = 4
	*I(p.Add(a, v(u(l2))+144)) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	goto s
m:
	C = 1
	ar = Fn30929(m, l0, C)
	a = m.M
	as = Fn30929(m, l0, e)
	a = m.M
	at = Fn30929(m, l1, e)
	a = m.M
	W = Fn30739(m, ar, as, at, l6)
	a = m.M
	X = d(0)
	E = base.F64_lt(W, X)
	if base.F64_gt(W, X)|E == C {
		h = E
		goto n
	}
	goto b
o:
	G = 2
	goto p
q:
	H = 1
	goto r
h:
	av = base.B2i32(f == -1)
	if f == -1 {
		goto t
	}
	N = 2
u:
	*I(p.Add(a, v(u(l2))+144)) = N
	if f == -1 {
		goto v
	}
	O = 1
w:
	*I(p.Add(a, v(u(l2))+40)) = O
	return
i:
	K = 1
	goto j
k:
	L = 2
	goto l
t:
	N = 1
	goto u
v:
	O = 2
	goto w
}
func Fn31273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, o, c, q, Y, Z, aa, ab, b, r, ac, ad, ae, f i
	var s, af, ag, ah, t, ai, aj, ak, al, am, g, an, w, x, e, y i
	var z, A, ao, ap, aq, B, C, ar, as, at, E, F, h, G, H, au i
	var K, L, av, N, O i
	var aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, P, aG, aH, Q, aI, aJ, R, aK, aL, S, T, aM, U, V d
	var W, X d
	_, _, _ = an, au, av
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	l = 16
	n = 24
	o = l3 + k*n
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ax
	c = l3 + k*56
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ay
	q = 72
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = aD
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn31293(m, l5)
	a = m.M
	ab = Fn31294(m, l5)
	a = m.M
	b = Fn29558(m, Z, aa, ab)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ae = Fn31294(m, l5)
	a = m.M
	f = Fn29558(m, ac, ad, ae)
	a = m.M
	s = *I(p.Add(a, v(u(l5))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	ah = Fn31293(m, l5)
	a = m.M
	t = Fn29558(m, af, ag, ah)
	a = m.M
	if f != t {
		goto a
	}
	ai = *I(p.Add(a, v(u(l5))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = Fn31294(m, l5)
	a = m.M
	al = Fn31293(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	if am*b != -1 {
		goto c
	}
	g = 1
	an = base.B2i32(b == g)
	if b == g {
		goto d
	}
	w = g
e:
	*I(p.Add(a, v(u(l2))+144)) = w
	if b == g {
		goto f
	}
	x = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = x
	return
a:
	if t*f == -1 {
		goto h
	}
	au = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	K = 2
j:
	*I(p.Add(a, v(u(l2))+144)) = K
	if b == -1 {
		goto k
	}
	L = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = L
	return
c:
	if b != 0 {
		goto a
	}
	e = 2
	y = Fn31170(m, l0, e)
	a = m.M
	aE = *D(p.Add(a, v(u(l2))+8))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = base.F64_sub(aE, aF)
	aG = *D(p.Add(a, v(u(l2))+16))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	Q = base.F64_sub(aG, aH)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	z = Fn31170(m, l1, e)
	a = m.M
	aI = *D(p.Add(a, v(u(l2))+8))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	R = base.F64_sub(aI, aJ)
	aK = *D(p.Add(a, v(u(l2))+16))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	S = base.F64_sub(aK, aL)
	T = base.F64_add(base.F64_mul(R, R), base.F64_mul(S, S))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = T
	aM = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aM, T) == 0 {
		goto m
	}
	A = 1
	ao = Fn31170(m, l1, A)
	a = m.M
	ap = Fn31170(m, l1, e)
	a = m.M
	aq = Fn31170(m, l0, e)
	a = m.M
	U = Fn30739(m, ao, ap, aq, l6)
	a = m.M
	V = d(0)
	B = base.F64_gt(U, V)
	if B|base.F64_lt(U, V) != A {
		goto b
	}
	h = B
n:
	if h != 0 {
		goto o
	}
	G = 1
p:
	*I(p.Add(a, v(u(l2))+144)) = G
	if h != 0 {
		goto q
	}
	H = 2
r:
	*I(p.Add(a, v(u(l2))+40)) = H
s:
	return
d:
	w = 2
	goto e
f:
	x = 1
	goto g
b:
	F = 4
	*I(p.Add(a, v(u(l2))+144)) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	goto s
m:
	C = 1
	ar = Fn31170(m, l0, C)
	a = m.M
	as = Fn31170(m, l0, e)
	a = m.M
	at = Fn31170(m, l1, e)
	a = m.M
	W = Fn30739(m, ar, as, at, l6)
	a = m.M
	X = d(0)
	E = base.F64_lt(W, X)
	if base.F64_gt(W, X)|E == C {
		h = E
		goto n
	}
	goto b
o:
	G = 2
	goto p
q:
	H = 1
	goto r
h:
	av = base.B2i32(f == -1)
	if f == -1 {
		goto t
	}
	N = 2
u:
	*I(p.Add(a, v(u(l2))+144)) = N
	if f == -1 {
		goto v
	}
	O = 1
w:
	*I(p.Add(a, v(u(l2))+40)) = O
	return
i:
	K = 1
	goto j
k:
	L = 2
	goto l
t:
	N = 1
	goto u
v:
	O = 2
	goto w
}
func Fn31529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, z, A, aA, aB, aC, B, b, C, aD, E, n, aE, aF, aG, F i
	var c, G, aH, H, o, aI, K, aJ, h, aK, L, N, r, aL, O, aM i
	var j, aN, P, Q, s, R, S, T, U, V, aO, t, aP, W, aQ, k i
	var aR, X, Y, Z, aS, aa, aT, l, aU, ab, ac, ad, aV, aW, ae, e i
	var af, aX, ag, q, ah, ai, aj, ak, al, aY, w, am, aZ, a0, an, f i
	var ao, a1, ap, x, aq, ar, as, at, au, a2, y, g i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, av, bc, bd, be, bf, bg, aw d
	var bh, bi, bj, bk, bl, ax, bm, bn, bo, bp, bq, ay, br, bs, bt, bu d
	az = m.G0
	z = 16
	A = az - z
	m.G0 = A
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aC = m.G0
	B = 32
	b = aC - B
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	C = b + 24
	a3 = Fn29585(m, aA, aB, l1, C)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = a3
	*J(p.Add(a, v(u(b))+8)) = 0
	aD = Fn29574(m, b+z, b+8, C)
	a = m.M
	a4 = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + B
	if base.F64_gt(a4, d(0)) != 0 {
		goto g
	}
	E = -1
h:
	if aD != 0 {
		goto i
	}
	n = E
j:
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = m.G0
	F = 32
	c = aG - F
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	G = c + 24
	a5 = Fn29585(m, aE, aF, l2, G)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = a5
	*J(p.Add(a, v(u(c))+8)) = 0
	aH = Fn29574(m, c+16, c+8, G)
	a = m.M
	a6 = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + F
	if base.F64_gt(a6, d(0)) != 0 {
		goto k
	}
	H = -1
l:
	if aH != 0 {
		goto m
	}
	o = H
n:
	if n|o != 0 {
		goto o
	}
	aI = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+4))
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	Fn29647(m, h, aI, K, K)
	a = m.M
	aK = Fn29648(m, h)
	a = m.M
	if aK != 0 {
		r = 0
		goto p
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	a8 = *D(p.Add(a, u(h)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bb = *D(p.Add(a, v(u(h))+8))
	av = base.F64_add(a7, base.F64_add(base.F64_mul(a8, a9), base.F64_mul(ba, bb)))
	if base.F64_gt(av, d(0)) != 0 {
		goto q
	}
	L = -1
r:
	if base.F64_eq(av, d(0)) != 0 {
		goto s
	}
	N = L
t:
	r = N
p:
	m.G0 = h + 32
	aL = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+4))
	aM = m.G0
	j = aM - 32
	m.G0 = j
	Fn29647(m, j, aL, O, O)
	a = m.M
	aN = Fn29648(m, j)
	a = m.M
	if aN != 0 {
		s = 0
		goto u
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	bd = *D(p.Add(a, u(j)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	bg = *D(p.Add(a, v(u(j))+8))
	aw = base.F64_add(bc, base.F64_add(base.F64_mul(bd, be), base.F64_mul(bf, bg)))
	if base.F64_gt(aw, d(0)) != 0 {
		goto v
	}
	P = -1
w:
	if base.F64_eq(aw, d(0)) != 0 {
		goto x
	}
	Q = P
y:
	s = Q
u:
	m.G0 = j + 32
	if r == s {
		goto z
	}
	g = base.B2i32(r < s)
a:
	m.G0 = A + 16
	return g
o:
	if n != 0 {
		goto b
	}
	aP = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, v(u(l0))+4))
	aQ = m.G0
	k = aQ - 32
	m.G0 = k
	Fn29647(m, k, aP, W, W)
	a = m.M
	aR = Fn29648(m, k)
	a = m.M
	if aR != 0 {
		Z = 0
		goto A
	}
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	bi = *D(p.Add(a, u(k)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bl = *D(p.Add(a, v(u(k))+8))
	ax = base.F64_add(bh, base.F64_add(base.F64_mul(bi, bj), base.F64_mul(bk, bl)))
	if base.F64_gt(ax, d(0)) != 0 {
		goto B
	}
	X = -1
C:
	if base.F64_eq(ax, d(0)) != 0 {
		goto D
	}
	Y = X
E:
	Z = Y
A:
	m.G0 = k + 32
	if Z != -1 {
		goto b
	}
	g = 1
	goto a
g:
	E = 1
	goto h
i:
	n = 0
	goto j
k:
	H = 1
	goto l
m:
	o = 0
	goto n
z:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if R == S {
		goto F
	}
	t = base.B2i32(R < S)
c:
	g = t
	goto a
q:
	L = 1
	goto r
s:
	N = 0
	goto t
v:
	P = 1
	goto w
x:
	Q = 0
	goto y
F:
	T = *I(p.Add(a, v(u(l1))+32))
	U = *I(p.Add(a, v(u(l2))+32))
	if T != U {
		t = base.B2i32(T < U)
		goto c
	}
	V = 56
	aO = Fn29683(m, l1+V, l2+V)
	a = m.M
	t = aO
	goto c
b:
	if o != 0 {
		goto d
	}
	aS = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+4))
	aT = m.G0
	l = aT - 32
	m.G0 = l
	Fn29647(m, l, aS, aa, aa)
	a = m.M
	aU = Fn29648(m, l)
	a = m.M
	if aU != 0 {
		ad = 0
		goto G
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	bn = *D(p.Add(a, u(l)))
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	bq = *D(p.Add(a, v(u(l))+8))
	ay = base.F64_add(bm, base.F64_add(base.F64_mul(bn, bo), base.F64_mul(bp, bq)))
	if base.F64_gt(ay, d(0)) != 0 {
		goto H
	}
	ab = -1
I:
	if base.F64_eq(ay, d(0)) != 0 {
		goto J
	}
	ac = ab
K:
	ad = ac
G:
	m.G0 = l + 32
	if ad != -1 {
		goto d
	}
	g = 0
	goto a
B:
	X = 1
	goto C
D:
	Y = 0
	goto E
d:
	if n == o {
		goto L
	}
	g = base.B2i32(n < o)
	goto a
H:
	ab = 1
	goto I
J:
	ac = 0
	goto K
L:
	aV = *I(p.Add(a, v(u(l0))+4))
	aW = m.G0
	ae = 32
	e = aW - ae
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	af = e + 24
	br = Fn29585(m, aV, l1, l2, af)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = br
	*J(p.Add(a, v(u(e))+8)) = 0
	aX = Fn29574(m, e+16, e+8, af)
	a = m.M
	bs = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + ae
	if base.F64_gt(bs, d(0)) != 0 {
		goto M
	}
	ag = -1
N:
	if aX != 0 {
		goto O
	}
	q = ag
P:
	if q != 0 {
		goto Q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if ah == ai {
		goto R
	}
	w = base.B2i32(ah < ai)
e:
	g = w
	goto a
Q:
	am = 0
	aZ = *I(p.Add(a, v(u(l0))+4))
	a0 = m.G0
	an = 32
	f = a0 - an
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	ao = f + 24
	bt = Fn29585(m, aZ, l2, l1, ao)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bt
	*J(p.Add(a, v(u(f))+8)) = 0
	a1 = Fn29574(m, f+16, f+8, ao)
	a = m.M
	bu = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + an
	if base.F64_gt(bu, d(0)) != 0 {
		goto S
	}
	ap = -1
T:
	if a1 != 0 {
		goto U
	}
	x = ap
V:
	if q == am-x {
		goto W
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aq == ar {
		goto X
	}
	y = base.B2i32(aq < ar)
f:
	g = y
	goto a
M:
	ag = 1
	goto N
O:
	q = 0
	goto P
R:
	aj = *I(p.Add(a, v(u(l1))+32))
	ak = *I(p.Add(a, v(u(l2))+32))
	if aj != ak {
		w = base.B2i32(aj < ak)
		goto e
	}
	al = 56
	aY = Fn29683(m, l1+al, l2+al)
	a = m.M
	w = aY
	goto e
W:
	g = base.B2i32(x < q)
	goto a
S:
	ap = 1
	goto T
U:
	x = am
	goto V
X:
	as = *I(p.Add(a, v(u(l1))+32))
	at = *I(p.Add(a, v(u(l2))+32))
	if as != at {
		y = base.B2i32(as < at)
		goto f
	}
	au = 56
	a2 = Fn29683(m, l1+au, l2+au)
	a = m.M
	y = a2
	goto f
}
func Fn31616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn31642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var ao, ap, aV j
	var l, aq, z d
	_, _ = aS, aT
	ar = m.G0
	b = ar - 96
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = at + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	Q = av + P&15*248 + 32
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = A + 4
	E = Fn31453(m, A, Q, aw, C)
	a = m.M
	if E == C {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if ay <= ax {
		R = E
		goto j
	}
i:
	R = C
j:
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ao
	*J(p.Add(a, v(u(b))+64)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+48)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+40)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = ap
	*I(p.Add(a, v(u(b))+56)) = 10841320
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn31652(m, l0, b+40, az, T, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		am = S
		goto d
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	e = Fn31653(m, b+8, aC, T, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if aE != 1 {
		n = 0
		goto a
	}
	aF = *I(p.Add(a, v(u(e))+8))
	aG = *I(p.Add(a, v(u(e))+4))
	F = -1
	f = aG
	G = F
	H = F
	g = F
k:
	if f == aF {
		goto l
	}
	aH = *I(p.Add(a, u(e)))
	U = f + 8
	aI = Fn31572(m, aH, U)
	a = m.M
	if aI != 0 {
		X = G
		Y = H
		Z = g
		goto m
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if g < V {
		goto n
	}
	if G != W {
		n = V
		goto a
	}
n:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = W
	Y = aJ
	Z = aK
m:
	f = f + 16
	G = X
	H = Y
	g = Z
	goto k
d:
	aU = m.G0
	an = 16
	y = aU - an
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 40
	Fn31510(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn31662(m, e+16)
	a = m.M
	aT = Fn31662(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 40
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
o:
	al = aj
	goto e
p:
	if n != 0 {
		al = 1
		goto e
	}
	h = b + 40
	K = Fn31658(m, l0, h)
	a = m.M
	if K < 1 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ac = *I(p.Add(a, u(h)))
	aL = base.I32_div_s(ab-ac, i(80))
	ad = 0
	L = ab
	k = ac
	c = aL
	l = d(0)
	N = ad
	o = ad
q:
	ae = base.I32_div_s(L-k, i(80))
	if u(ae) <= u(o) {
		goto g
	}
	af = k + N
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+24)), 0, 4)))
	if K < ag {
		goto g
	}
	if ag != K {
		s = L
		t = k
		w = c
		z = l
		goto b
	}
	ah = Fn31659(m, l0, af)
	a = m.M
	q = *I(p.Add(a, u(h)))
	r = *I(p.Add(a, v(u(h))+4))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 101, 1))))
	if aM != 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
	aq = *D(p.Add(a, v(u(ah))+48))
	aN = base.I32_div_s(r-q, i(80))
	if c == aN {
		goto r
	}
	if base.F64_lt(aq, l) == 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
r:
	s = r
	t = q
	w = o
	z = aq
b:
	L = s
	k = t
	c = w
	l = z
	N = N + 80
	o = o + 1
	goto q
a:
	goto p
l:
	aa = 0
	if g < aa {
		n = aa
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	*I(p.Add(a, u(l1))) = g
	n = 1
	goto a
h:
	goto o
f:
	aj = 0
	goto h
g:
	if c == ae {
		goto f
	}
	ai = k + c*80
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	*I(p.Add(a, u(l1))) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aP
	aj = 1
	goto h
}
func Fn31684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31680(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31690(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31689(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31756(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31766(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31765(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841320
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn31846(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn31847(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn31855(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn31849(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn32066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn32074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var ao, ap, aV j
	var l, aq, z d
	_, _ = aS, aT
	ar = m.G0
	b = ar - 96
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = at + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	Q = av + P&15*248 + 32
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = A + 4
	E = Fn31453(m, A, Q, aw, C)
	a = m.M
	if E == C {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if ay <= ax {
		R = E
		goto j
	}
i:
	R = C
j:
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ao
	*J(p.Add(a, v(u(b))+64)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+48)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+40)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = ap
	*I(p.Add(a, v(u(b))+56)) = 10841320
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn32079(m, l0, b+40, az, T, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		am = S
		goto d
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	e = Fn31653(m, b+8, aC, T, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if aE != 1 {
		n = 0
		goto a
	}
	aF = *I(p.Add(a, v(u(e))+8))
	aG = *I(p.Add(a, v(u(e))+4))
	F = -1
	f = aG
	G = F
	H = F
	g = F
k:
	if f == aF {
		goto l
	}
	aH = *I(p.Add(a, u(e)))
	U = f + 8
	aI = Fn31572(m, aH, U)
	a = m.M
	if aI != 0 {
		X = G
		Y = H
		Z = g
		goto m
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if g < V {
		goto n
	}
	if G != W {
		n = V
		goto a
	}
n:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = W
	Y = aJ
	Z = aK
m:
	f = f + 16
	G = X
	H = Y
	g = Z
	goto k
d:
	aU = m.G0
	an = 16
	y = aU - an
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 40
	Fn31510(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn31662(m, e+16)
	a = m.M
	aT = Fn31662(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 40
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
o:
	al = aj
	goto e
p:
	if n != 0 {
		al = 1
		goto e
	}
	h = b + 40
	K = Fn32082(m, l0, h)
	a = m.M
	if K < 1 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ac = *I(p.Add(a, u(h)))
	aL = base.I32_div_s(ab-ac, i(80))
	ad = 0
	L = ab
	k = ac
	c = aL
	l = d(0)
	N = ad
	o = ad
q:
	ae = base.I32_div_s(L-k, i(80))
	if u(ae) <= u(o) {
		goto g
	}
	af = k + N
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+24)), 0, 4)))
	if K < ag {
		goto g
	}
	if ag != K {
		s = L
		t = k
		w = c
		z = l
		goto b
	}
	ah = Fn32083(m, l0, af)
	a = m.M
	q = *I(p.Add(a, u(h)))
	r = *I(p.Add(a, v(u(h))+4))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 101, 1))))
	if aM != 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
	aq = *D(p.Add(a, v(u(ah))+48))
	aN = base.I32_div_s(r-q, i(80))
	if c == aN {
		goto r
	}
	if base.F64_lt(aq, l) == 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
r:
	s = r
	t = q
	w = o
	z = aq
b:
	L = s
	k = t
	c = w
	l = z
	N = N + 80
	o = o + 1
	goto q
a:
	goto p
l:
	aa = 0
	if g < aa {
		n = aa
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	*I(p.Add(a, u(l1))) = g
	n = 1
	goto a
h:
	goto o
f:
	aj = 0
	goto h
g:
	if c == ae {
		goto f
	}
	ai = k + c*80
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	*I(p.Add(a, u(l1))) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aP
	aj = 1
	goto h
}
func Fn32117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841320
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn31846(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn32118(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn31855(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn32119(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn32436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, o, c, q, Y, Z, aa, ab, b, r, ac, ad, ae, f i
	var s, af, ag, ah, t, ai, aj, ak, al, am, g, an, w, x, e, y i
	var z, A, ao, ap, aq, B, C, ar, as, at, E, F, h, G, H, au i
	var K, L, av, N, O i
	var aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, P, aG, aH, Q, aI, aJ, R, aK, aL, S, T, aM, U, V d
	var W, X d
	_, _, _ = an, au, av
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	l = 16
	n = 24
	o = l3 + k*n
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ax
	c = l3 + k*56
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ay
	q = 72
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = aD
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn31191(m, l5)
	a = m.M
	ab = Fn31192(m, l5)
	a = m.M
	b = Fn29558(m, Z, aa, ab)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ae = Fn31192(m, l5)
	a = m.M
	f = Fn29558(m, ac, ad, ae)
	a = m.M
	s = *I(p.Add(a, v(u(l5))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	ah = Fn31191(m, l5)
	a = m.M
	t = Fn29558(m, af, ag, ah)
	a = m.M
	if f != t {
		goto a
	}
	ai = *I(p.Add(a, v(u(l5))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = Fn31192(m, l5)
	a = m.M
	al = Fn31191(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	if am*b != -1 {
		goto c
	}
	g = 1
	an = base.B2i32(b == g)
	if b == g {
		goto d
	}
	w = g
e:
	*I(p.Add(a, v(u(l2))+144)) = w
	if b == g {
		goto f
	}
	x = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = x
	return
a:
	if t*f == -1 {
		goto h
	}
	au = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	K = 2
j:
	*I(p.Add(a, v(u(l2))+144)) = K
	if b == -1 {
		goto k
	}
	L = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = L
	return
c:
	if b != 0 {
		goto a
	}
	e = 2
	y = Fn31170(m, l0, e)
	a = m.M
	aE = *D(p.Add(a, v(u(l2))+8))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = base.F64_sub(aE, aF)
	aG = *D(p.Add(a, v(u(l2))+16))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	Q = base.F64_sub(aG, aH)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	z = Fn30929(m, l1, e)
	a = m.M
	aI = *D(p.Add(a, v(u(l2))+8))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	R = base.F64_sub(aI, aJ)
	aK = *D(p.Add(a, v(u(l2))+16))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	S = base.F64_sub(aK, aL)
	T = base.F64_add(base.F64_mul(R, R), base.F64_mul(S, S))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = T
	aM = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aM, T) == 0 {
		goto m
	}
	A = 1
	ao = Fn30929(m, l1, A)
	a = m.M
	ap = Fn30929(m, l1, e)
	a = m.M
	aq = Fn31170(m, l0, e)
	a = m.M
	U = Fn30739(m, ao, ap, aq, l6)
	a = m.M
	V = d(0)
	B = base.F64_gt(U, V)
	if B|base.F64_lt(U, V) != A {
		goto b
	}
	h = B
n:
	if h != 0 {
		goto o
	}
	G = 1
p:
	*I(p.Add(a, v(u(l2))+144)) = G
	if h != 0 {
		goto q
	}
	H = 2
r:
	*I(p.Add(a, v(u(l2))+40)) = H
s:
	return
d:
	w = 2
	goto e
f:
	x = 1
	goto g
b:
	F = 4
	*I(p.Add(a, v(u(l2))+144)) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	goto s
m:
	C = 1
	ar = Fn31170(m, l0, C)
	a = m.M
	as = Fn31170(m, l0, e)
	a = m.M
	at = Fn30929(m, l1, e)
	a = m.M
	W = Fn30739(m, ar, as, at, l6)
	a = m.M
	X = d(0)
	E = base.F64_lt(W, X)
	if base.F64_gt(W, X)|E == C {
		h = E
		goto n
	}
	goto b
o:
	G = 2
	goto p
q:
	H = 1
	goto r
h:
	av = base.B2i32(f == -1)
	if f == -1 {
		goto t
	}
	N = 2
u:
	*I(p.Add(a, v(u(l2))+144)) = N
	if f == -1 {
		goto v
	}
	O = 1
w:
	*I(p.Add(a, v(u(l2))+40)) = O
	return
i:
	K = 1
	goto j
k:
	L = 2
	goto l
t:
	N = 1
	goto u
v:
	O = 2
	goto w
}
func Fn32557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn32564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var ao, ap, aV j
	var l, aq, z d
	_, _ = aS, aT
	ar = m.G0
	b = ar - 96
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = at + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	Q = av + P&15*248 + 32
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = A + 4
	E = Fn31453(m, A, Q, aw, C)
	a = m.M
	if E == C {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if ay <= ax {
		R = E
		goto j
	}
i:
	R = C
j:
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ao
	*J(p.Add(a, v(u(b))+64)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+48)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+40)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = ap
	*I(p.Add(a, v(u(b))+56)) = 10841320
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn32569(m, l0, b+40, az, T, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		am = S
		goto d
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	e = Fn31653(m, b+8, aC, T, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if aE != 1 {
		n = 0
		goto a
	}
	aF = *I(p.Add(a, v(u(e))+8))
	aG = *I(p.Add(a, v(u(e))+4))
	F = -1
	f = aG
	G = F
	H = F
	g = F
k:
	if f == aF {
		goto l
	}
	aH = *I(p.Add(a, u(e)))
	U = f + 8
	aI = Fn31572(m, aH, U)
	a = m.M
	if aI != 0 {
		X = G
		Y = H
		Z = g
		goto m
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if g < V {
		goto n
	}
	if G != W {
		n = V
		goto a
	}
n:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = W
	Y = aJ
	Z = aK
m:
	f = f + 16
	G = X
	H = Y
	g = Z
	goto k
d:
	aU = m.G0
	an = 16
	y = aU - an
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 40
	Fn31510(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn31662(m, e+16)
	a = m.M
	aT = Fn31662(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 40
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
o:
	al = aj
	goto e
p:
	if n != 0 {
		al = 1
		goto e
	}
	h = b + 40
	K = Fn32572(m, l0, h)
	a = m.M
	if K < 1 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ac = *I(p.Add(a, u(h)))
	aL = base.I32_div_s(ab-ac, i(80))
	ad = 0
	L = ab
	k = ac
	c = aL
	l = d(0)
	N = ad
	o = ad
q:
	ae = base.I32_div_s(L-k, i(80))
	if u(ae) <= u(o) {
		goto g
	}
	af = k + N
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+24)), 0, 4)))
	if K < ag {
		goto g
	}
	if ag != K {
		s = L
		t = k
		w = c
		z = l
		goto b
	}
	ah = Fn32573(m, l0, af)
	a = m.M
	q = *I(p.Add(a, u(h)))
	r = *I(p.Add(a, v(u(h))+4))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 101, 1))))
	if aM != 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
	aq = *D(p.Add(a, v(u(ah))+48))
	aN = base.I32_div_s(r-q, i(80))
	if c == aN {
		goto r
	}
	if base.F64_lt(aq, l) == 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
r:
	s = r
	t = q
	w = o
	z = aq
b:
	L = s
	k = t
	c = w
	l = z
	N = N + 80
	o = o + 1
	goto q
a:
	goto p
l:
	aa = 0
	if g < aa {
		n = aa
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	*I(p.Add(a, u(l1))) = g
	n = 1
	goto a
h:
	goto o
f:
	aj = 0
	goto h
g:
	if c == ae {
		goto f
	}
	ai = k + c*80
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	*I(p.Add(a, u(l1))) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aP
	aj = 1
	goto h
}
func Fn32577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841320
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn31846(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn32578(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn31855(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn32579(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn32703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn32709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var ao, ap, aV j
	var l, aq, z d
	_, _ = aS, aT
	ar = m.G0
	b = ar - 96
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = at + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	Q = av + P&15*248 + 32
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = A + 4
	E = Fn31453(m, A, Q, aw, C)
	a = m.M
	if E == C {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if ay <= ax {
		R = E
		goto j
	}
i:
	R = C
j:
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ao
	*J(p.Add(a, v(u(b))+64)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+48)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+40)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = ap
	*I(p.Add(a, v(u(b))+56)) = 10841320
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn32714(m, l0, b+40, az, T, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		am = S
		goto d
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	e = Fn31653(m, b+8, aC, T, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if aE != 1 {
		n = 0
		goto a
	}
	aF = *I(p.Add(a, v(u(e))+8))
	aG = *I(p.Add(a, v(u(e))+4))
	F = -1
	f = aG
	G = F
	H = F
	g = F
k:
	if f == aF {
		goto l
	}
	aH = *I(p.Add(a, u(e)))
	U = f + 8
	aI = Fn31572(m, aH, U)
	a = m.M
	if aI != 0 {
		X = G
		Y = H
		Z = g
		goto m
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if g < V {
		goto n
	}
	if G != W {
		n = V
		goto a
	}
n:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = W
	Y = aJ
	Z = aK
m:
	f = f + 16
	G = X
	H = Y
	g = Z
	goto k
d:
	aU = m.G0
	an = 16
	y = aU - an
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 40
	Fn31510(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn31662(m, e+16)
	a = m.M
	aT = Fn31662(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 40
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
o:
	al = aj
	goto e
p:
	if n != 0 {
		al = 1
		goto e
	}
	h = b + 40
	K = Fn32717(m, l0, h)
	a = m.M
	if K < 1 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ac = *I(p.Add(a, u(h)))
	aL = base.I32_div_s(ab-ac, i(80))
	ad = 0
	L = ab
	k = ac
	c = aL
	l = d(0)
	N = ad
	o = ad
q:
	ae = base.I32_div_s(L-k, i(80))
	if u(ae) <= u(o) {
		goto g
	}
	af = k + N
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+24)), 0, 4)))
	if K < ag {
		goto g
	}
	if ag != K {
		s = L
		t = k
		w = c
		z = l
		goto b
	}
	ah = Fn32718(m, l0, af)
	a = m.M
	q = *I(p.Add(a, u(h)))
	r = *I(p.Add(a, v(u(h))+4))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 101, 1))))
	if aM != 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
	aq = *D(p.Add(a, v(u(ah))+48))
	aN = base.I32_div_s(r-q, i(80))
	if c == aN {
		goto r
	}
	if base.F64_lt(aq, l) == 0 {
		s = r
		t = q
		w = c
		z = l
		goto b
	}
r:
	s = r
	t = q
	w = o
	z = aq
b:
	L = s
	k = t
	c = w
	l = z
	N = N + 80
	o = o + 1
	goto q
a:
	goto p
l:
	aa = 0
	if g < aa {
		n = aa
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	*I(p.Add(a, u(l1))) = g
	n = 1
	goto a
h:
	goto o
f:
	aj = 0
	goto h
g:
	if c == ae {
		goto f
	}
	ai = k + c*80
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	*I(p.Add(a, u(l1))) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aP
	aj = 1
	goto h
}
func Fn32723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841320
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn31846(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn32724(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn31855(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn32725(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn32791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn32789(m, l0, l1, l2, l5)
	z = Fn32788(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn32788(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn32788(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn32798(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn32798(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn32798(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn32798(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn33006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33002(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33012(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33011(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, l, n, c, o, N, O, P, Q, b, q, R, S, T, f i
	var r, U, V, W, s, X, Y, Z, aa, ab, g, ac, t, w, e, x i
	var y, ad, ae, af, ag, ah, ai, z, aj, A, B, ak, C, E i
	var al, am, an, ao, ap, aq, ar, as j
	var at, au, F, av, aw, G, ax, ay, H, az, aA, K, L, aB d
	_, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ag, ah, ai, aj, ak
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	k = 16
	l = 24
	n = l3 + h*l
	al = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = am
	c = l3 + h*56
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	o = 72
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = as
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = Fn33218(m, l5)
	a = m.M
	Q = Fn33219(m, l5)
	a = m.M
	b = Fn30039(m, l5, O, P, Q)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	T = Fn33219(m, l5)
	a = m.M
	f = Fn30039(m, l5, R, S, T)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	W = Fn33218(m, l5)
	a = m.M
	s = Fn30039(m, l5, U, V, W)
	a = m.M
	if f != s {
		goto a
	}
	X = *I(p.Add(a, v(u(l5))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn33219(m, l5)
	a = m.M
	aa = Fn33218(m, l5)
	a = m.M
	ab = Fn30039(m, l5, Y, Z, aa)
	a = m.M
	if ab*b != -1 {
		goto b
	}
	g = 1
	ac = base.B2i32(b == g)
	if b == g {
		goto c
	}
	t = g
d:
	*I(p.Add(a, v(u(l2))+144)) = t
	if b == g {
		goto e
	}
	w = 2
f:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if s*f == -1 {
		goto g
	}
	aj = base.B2i32(b == -1)
	if b == -1 {
		goto h
	}
	A = 2
i:
	*I(p.Add(a, v(u(l2))+144)) = A
	if b == -1 {
		goto j
	}
	B = 1
k:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
b:
	if b != 0 {
		goto a
	}
	e = 2
	x = Fn32978(m, l0, e)
	a = m.M
	at = *D(p.Add(a, v(u(l2))+8))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = base.F64_sub(at, au)
	av = *D(p.Add(a, v(u(l2))+16))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	G = base.F64_sub(av, aw)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(G, G))
	y = Fn33199(m, l1, e)
	a = m.M
	ax = *D(p.Add(a, v(u(l2))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = base.F64_sub(ax, ay)
	az = *D(p.Add(a, v(u(l2))+16))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	K = base.F64_sub(az, aA)
	L = base.F64_add(base.F64_mul(H, H), base.F64_mul(K, K))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = L
	aB = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aB, L) == 0 {
		goto l
	}
	ad = Fn33199(m, l1, 1)
	a = m.M
	ae = Fn33199(m, l1, e)
	a = m.M
	af = Fn32978(m, l0, e)
	a = m.M
m:
	z = 4
	*I(p.Add(a, v(u(l2))+144)) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	return
c:
	t = 2
	goto d
e:
	w = 1
	goto f
l:
	ag = Fn32978(m, l0, 1)
	a = m.M
	ah = Fn32978(m, l0, e)
	a = m.M
	ai = Fn33199(m, l1, e)
	a = m.M
	goto m
g:
	ak = base.B2i32(f == -1)
	if f == -1 {
		goto n
	}
	C = 2
o:
	*I(p.Add(a, v(u(l2))+144)) = C
	if f == -1 {
		goto p
	}
	E = 1
q:
	*I(p.Add(a, v(u(l2))+40)) = E
	return
h:
	A = 1
	goto i
j:
	B = 2
	goto k
n:
	C = 1
	goto o
p:
	E = 2
	goto q
}
func Fn33209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33205(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33215(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33214(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, l, n, c, o, N, O, P, Q, b, q, R, S, T, f i
	var r, U, V, W, s, X, Y, Z, aa, ab, g, ac, t, w, e, x i
	var y, ad, ae, af, ag, ah, ai, z, aj, A, B, ak, C, E i
	var al, am, an, ao, ap, aq, ar, as j
	var at, au, F, av, aw, G, ax, ay, H, az, aA, K, L, aB d
	_, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ag, ah, ai, aj, ak
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	k = 16
	l = 24
	n = l3 + h*l
	al = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = am
	c = l3 + h*56
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	o = 72
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = as
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = Fn33269(m, l5)
	a = m.M
	Q = Fn33270(m, l5)
	a = m.M
	b = Fn30039(m, l5, O, P, Q)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	T = Fn33270(m, l5)
	a = m.M
	f = Fn30039(m, l5, R, S, T)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	W = Fn33269(m, l5)
	a = m.M
	s = Fn30039(m, l5, U, V, W)
	a = m.M
	if f != s {
		goto a
	}
	X = *I(p.Add(a, v(u(l5))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn33270(m, l5)
	a = m.M
	aa = Fn33269(m, l5)
	a = m.M
	ab = Fn30039(m, l5, Y, Z, aa)
	a = m.M
	if ab*b != -1 {
		goto b
	}
	g = 1
	ac = base.B2i32(b == g)
	if b == g {
		goto c
	}
	t = g
d:
	*I(p.Add(a, v(u(l2))+144)) = t
	if b == g {
		goto e
	}
	w = 2
f:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if s*f == -1 {
		goto g
	}
	aj = base.B2i32(b == -1)
	if b == -1 {
		goto h
	}
	A = 2
i:
	*I(p.Add(a, v(u(l2))+144)) = A
	if b == -1 {
		goto j
	}
	B = 1
k:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
b:
	if b != 0 {
		goto a
	}
	e = 2
	x = Fn32978(m, l0, e)
	a = m.M
	at = *D(p.Add(a, v(u(l2))+8))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = base.F64_sub(at, au)
	av = *D(p.Add(a, v(u(l2))+16))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	G = base.F64_sub(av, aw)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(G, G))
	y = Fn32978(m, l1, e)
	a = m.M
	ax = *D(p.Add(a, v(u(l2))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = base.F64_sub(ax, ay)
	az = *D(p.Add(a, v(u(l2))+16))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	K = base.F64_sub(az, aA)
	L = base.F64_add(base.F64_mul(H, H), base.F64_mul(K, K))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = L
	aB = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aB, L) == 0 {
		goto l
	}
	ad = Fn32978(m, l1, 1)
	a = m.M
	ae = Fn32978(m, l1, e)
	a = m.M
	af = Fn32978(m, l0, e)
	a = m.M
m:
	z = 4
	*I(p.Add(a, v(u(l2))+144)) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	return
c:
	t = 2
	goto d
e:
	w = 1
	goto f
l:
	ag = Fn32978(m, l0, 1)
	a = m.M
	ah = Fn32978(m, l0, e)
	a = m.M
	ai = Fn32978(m, l1, e)
	a = m.M
	goto m
g:
	ak = base.B2i32(f == -1)
	if f == -1 {
		goto n
	}
	C = 2
o:
	*I(p.Add(a, v(u(l2))+144)) = C
	if f == -1 {
		goto p
	}
	E = 1
q:
	*I(p.Add(a, v(u(l2))+40)) = E
	return
h:
	A = 1
	goto i
j:
	B = 2
	goto k
n:
	C = 1
	goto o
p:
	E = 2
	goto q
}
func Fn33297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, l, n, c, o, N, O, P, Q, b, q, R, S, T, f i
	var r, U, V, W, s, X, Y, Z, aa, ab, g, ac, t, w, e, x i
	var y, ad, ae, af, ag, ah, ai, z, aj, A, B, ak, C, E i
	var al, am, an, ao, ap, aq, ar, as j
	var at, au, F, av, aw, G, ax, ay, H, az, aA, K, L, aB d
	_, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ag, ah, ai, aj, ak
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	k = 16
	l = 24
	n = l3 + h*l
	al = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = am
	c = l3 + h*56
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	o = 72
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = as
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = Fn33315(m, l5)
	a = m.M
	Q = Fn33316(m, l5)
	a = m.M
	b = Fn30039(m, l5, O, P, Q)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	T = Fn33316(m, l5)
	a = m.M
	f = Fn30039(m, l5, R, S, T)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	W = Fn33315(m, l5)
	a = m.M
	s = Fn30039(m, l5, U, V, W)
	a = m.M
	if f != s {
		goto a
	}
	X = *I(p.Add(a, v(u(l5))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn33316(m, l5)
	a = m.M
	aa = Fn33315(m, l5)
	a = m.M
	ab = Fn30039(m, l5, Y, Z, aa)
	a = m.M
	if ab*b != -1 {
		goto b
	}
	g = 1
	ac = base.B2i32(b == g)
	if b == g {
		goto c
	}
	t = g
d:
	*I(p.Add(a, v(u(l2))+144)) = t
	if b == g {
		goto e
	}
	w = 2
f:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if s*f == -1 {
		goto g
	}
	aj = base.B2i32(b == -1)
	if b == -1 {
		goto h
	}
	A = 2
i:
	*I(p.Add(a, v(u(l2))+144)) = A
	if b == -1 {
		goto j
	}
	B = 1
k:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
b:
	if b != 0 {
		goto a
	}
	e = 2
	x = Fn33199(m, l0, e)
	a = m.M
	at = *D(p.Add(a, v(u(l2))+8))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = base.F64_sub(at, au)
	av = *D(p.Add(a, v(u(l2))+16))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	G = base.F64_sub(av, aw)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(G, G))
	y = Fn33199(m, l1, e)
	a = m.M
	ax = *D(p.Add(a, v(u(l2))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = base.F64_sub(ax, ay)
	az = *D(p.Add(a, v(u(l2))+16))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	K = base.F64_sub(az, aA)
	L = base.F64_add(base.F64_mul(H, H), base.F64_mul(K, K))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = L
	aB = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aB, L) == 0 {
		goto l
	}
	ad = Fn33199(m, l1, 1)
	a = m.M
	ae = Fn33199(m, l1, e)
	a = m.M
	af = Fn33199(m, l0, e)
	a = m.M
m:
	z = 4
	*I(p.Add(a, v(u(l2))+144)) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	return
c:
	t = 2
	goto d
e:
	w = 1
	goto f
l:
	ag = Fn33199(m, l0, 1)
	a = m.M
	ah = Fn33199(m, l0, e)
	a = m.M
	ai = Fn33199(m, l1, e)
	a = m.M
	goto m
g:
	ak = base.B2i32(f == -1)
	if f == -1 {
		goto n
	}
	C = 2
o:
	*I(p.Add(a, v(u(l2))+144)) = C
	if f == -1 {
		goto p
	}
	E = 1
q:
	*I(p.Add(a, v(u(l2))+40)) = E
	return
h:
	A = 1
	goto i
j:
	B = 2
	goto k
n:
	C = 1
	goto o
p:
	E = 2
	goto q
}
func Fn33551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn33619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33615(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33625(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33624(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33682(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33692(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33691(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841392
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn33817(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn33818(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn33826(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn33826(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn33820(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn34016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn34067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841392
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn33817(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn34068(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn33826(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn33826(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn34069(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn34424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, l, n, c, o, N, O, P, Q, b, q, R, S, T, f i
	var r, U, V, W, s, X, Y, Z, aa, ab, g, ac, t, w, e, x i
	var y, ad, ae, af, ag, ah, ai, z, aj, A, B, ak, C, E i
	var al, am, an, ao, ap, aq, ar, as j
	var at, au, F, av, aw, G, ax, ay, H, az, aA, K, L, aB d
	_, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ag, ah, ai, aj, ak
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	k = 16
	l = 24
	n = l3 + h*l
	al = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = am
	c = l3 + h*56
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	o = 72
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+176)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+184)), 0, 8))) = as
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = Fn33220(m, l5)
	a = m.M
	Q = Fn33221(m, l5)
	a = m.M
	b = Fn30039(m, l5, O, P, Q)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	T = Fn33221(m, l5)
	a = m.M
	f = Fn30039(m, l5, R, S, T)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	W = Fn33220(m, l5)
	a = m.M
	s = Fn30039(m, l5, U, V, W)
	a = m.M
	if f != s {
		goto a
	}
	X = *I(p.Add(a, v(u(l5))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn33221(m, l5)
	a = m.M
	aa = Fn33220(m, l5)
	a = m.M
	ab = Fn30039(m, l5, Y, Z, aa)
	a = m.M
	if ab*b != -1 {
		goto b
	}
	g = 1
	ac = base.B2i32(b == g)
	if b == g {
		goto c
	}
	t = g
d:
	*I(p.Add(a, v(u(l2))+144)) = t
	if b == g {
		goto e
	}
	w = 2
f:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if s*f == -1 {
		goto g
	}
	aj = base.B2i32(b == -1)
	if b == -1 {
		goto h
	}
	A = 2
i:
	*I(p.Add(a, v(u(l2))+144)) = A
	if b == -1 {
		goto j
	}
	B = 1
k:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
b:
	if b != 0 {
		goto a
	}
	e = 2
	x = Fn33199(m, l0, e)
	a = m.M
	at = *D(p.Add(a, v(u(l2))+8))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = base.F64_sub(at, au)
	av = *D(p.Add(a, v(u(l2))+16))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	G = base.F64_sub(av, aw)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(G, G))
	y = Fn32978(m, l1, e)
	a = m.M
	ax = *D(p.Add(a, v(u(l2))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = base.F64_sub(ax, ay)
	az = *D(p.Add(a, v(u(l2))+16))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	K = base.F64_sub(az, aA)
	L = base.F64_add(base.F64_mul(H, H), base.F64_mul(K, K))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = L
	aB = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aB, L) == 0 {
		goto l
	}
	ad = Fn32978(m, l1, 1)
	a = m.M
	ae = Fn32978(m, l1, e)
	a = m.M
	af = Fn33199(m, l0, e)
	a = m.M
m:
	z = 4
	*I(p.Add(a, v(u(l2))+144)) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	return
c:
	t = 2
	goto d
e:
	w = 1
	goto f
l:
	ag = Fn33199(m, l0, 1)
	a = m.M
	ah = Fn33199(m, l0, e)
	a = m.M
	ai = Fn32978(m, l1, e)
	a = m.M
	goto m
g:
	ak = base.B2i32(f == -1)
	if f == -1 {
		goto n
	}
	C = 2
o:
	*I(p.Add(a, v(u(l2))+144)) = C
	if f == -1 {
		goto p
	}
	E = 1
q:
	*I(p.Add(a, v(u(l2))+40)) = E
	return
h:
	A = 1
	goto i
j:
	B = 2
	goto k
n:
	C = 1
	goto o
p:
	E = 2
	goto q
}
func Fn34541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn34561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841392
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn33817(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn34562(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn33826(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn33826(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn34563(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn34687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, n, d, o, q, r, F, G, s, t, w, H, K, x, y i
	var L, N, z, O, e, P, g, h, Q, k, l, R, A, f, C, S i
	var T, U, V, W, X, D, Y, Z, aa, ab, ac, ad i
	var ae, af j
	E = m.G0
	c = E - 48
	m.G0 = c
	n = c + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(d))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = c + 32
	w = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = H + K
	y = w + i(u(x)>>2)&1073741820
	L = *I(p.Add(a, v(u(d))+8))
	if L != w {
		goto f
	}
	z = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	*I(p.Add(a, u(t))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = O
a:
	P = *I(p.Add(a, v(u(c))+36))
	if e == P {
		goto h
	}
	g = -208
	h = 208
i:
	if g != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+44))
	k = Q + 248
	*I(p.Add(a, v(u(c))+44)) = k
	l = *I(p.Add(a, v(u(c))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k-R != 3968 {
		e = k
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(c))+44)) = A
	e = A
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = N + x&15*248
	goto g
h:
	m.G0 = c + 48
	return
j:
	f = e + g
	C = f + 344
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 2 < u(S+-1) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+260)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = T
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 8)))
	*J(p.Add(a, v(u(c))+20)) = ae
	U = Fn31085(m, l1, c+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4)))
	if X != 4 {
		goto k
	}
	D = e + h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D+-52)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = Y
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D+-60)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = af
	Z = Fn31085(m, l1, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(ab)
k:
	ac = *I(p.Add(a, u(C)))
	if 2 < u(ac+-1) {
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+349)), 0, 1))) = b(ad)
b:
	g = g + 104
	h = h + -104
	goto i
c:
	return
}
func Fn34707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(80))
	if u(z) <= u(l4) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	h = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = h
	o = 10841392
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+24)) = o
	A = m.G0
	q = 32
	c = A - q
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + q
	Fn33817(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn34708(m, b, b+48, 0, l4, l1, l2, l3, b+63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	K = m.G0
	x = 16
	g = K - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
	Fn33826(m, g+12)
	a = m.M
	m.G0 = g + x
	k = C
b:
	m.G0 = b + 64
	return k
d:
	s = l
	e = n
e:
	if e == s {
		k = 1
		goto b
	}
	t = e + 80
	f = t
f:
	w = *I(p.Add(a, v(u(l0))+4))
	if f != w {
		goto g
	}
	s = w
	e = t
	goto e
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = m.G0
	r = 16
	d = F - r
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 48
	Fn33826(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
h:
	return 0
c:
	k = 0
	goto b
g:
	G = Fn34709(m, l1, e, f, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G != 0 {
		f = f + 80
		goto f
	}
	goto c
	goto c
}
func Fn35318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, t, w, h, x, k, y, z, A, C, E i
	var F, G, H, J, K, L, N, O, P, Q, e i
	var l, R, S, f, g d
	var T j
	_ = K
	n = m.G0
	c = n - 64
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(h)
	k = 0
	if h != 0 {
		e = k
		goto c
	}
	if l0 != 0 {
		goto e
	}
	l = d(0)
	f = l
	g = l
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	*D(p.Add(a, v(u(c))+48)) = f
	*D(p.Add(a, v(u(c))+40)) = g
	*D(p.Add(a, v(u(c))+32)) = f
	*D(p.Add(a, v(u(c))+24)) = g
	*D(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+8)) = 10845080
	G = Fn35238(m, c+8, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(G)
	e = k
c:
	m.G0 = c + 64
	return e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(P)
	e = 0
	goto c
a:
	J = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto h
	}
	m.ExcPending = 1
	goto b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	R = m.T0[z].(func(*base.Module, i) d)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 120, 4)))
	S = m.T0[E].(func(*base.Module, i) d)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = R
	g = S
	goto f
h:
	m.G0 = c
	K = Fn9042(m, i(T))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn25233(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 1
	goto c
g:
	return 0
}
func Fn35370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35366(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35376(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35375(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35586(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35596(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35595(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35765(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35775(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35774(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, B i
	var b, C, t, D, n, E, F, o, w, G i
	var H, K, L, N j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35926(m, f+12, l, i(u(l+3)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35936(m, b, t, (D-t)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35935(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, E-n)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+4))
	o = F
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn36246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, z, A, aA, aB, aC, B, b, C, aD, E, n, aE, aF, aG, F i
	var c, G, aH, H, o, aI, K, aJ, h, aK, L, N, r, aL, O, aM i
	var j, aN, P, Q, s, R, S, T, U, V, aO, t, aP, W, aQ, k i
	var aR, X, Y, Z, aS, aa, aT, l, aU, ab, ac, ad, aV, aW, ae, e i
	var af, aX, ag, q, ah, ai, aj, ak, al, aY, w, am, aZ, a0, an, f i
	var ao, a1, ap, x, aq, ar, as, at, au, a2, y, g i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, av, bc, bd, be, bf, bg, aw d
	var bh, bi, bj, bk, bl, ax, bm, bn, bo, bp, bq, ay, br, bs, bt, bu d
	az = m.G0
	z = 16
	A = az - z
	m.G0 = A
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aC = m.G0
	B = 32
	b = aC - B
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	C = b + 24
	a3 = Fn29585(m, aA, aB, l1, C)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = a3
	*J(p.Add(a, v(u(b))+8)) = 0
	aD = Fn29574(m, b+z, b+8, C)
	a = m.M
	a4 = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + B
	if base.F64_gt(a4, d(0)) != 0 {
		goto g
	}
	E = -1
h:
	if aD != 0 {
		goto i
	}
	n = E
j:
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = m.G0
	F = 32
	c = aG - F
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	G = c + 24
	a5 = Fn29585(m, aE, aF, l2, G)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = a5
	*J(p.Add(a, v(u(c))+8)) = 0
	aH = Fn29574(m, c+16, c+8, G)
	a = m.M
	a6 = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + F
	if base.F64_gt(a6, d(0)) != 0 {
		goto k
	}
	H = -1
l:
	if aH != 0 {
		goto m
	}
	o = H
n:
	if n|o != 0 {
		goto o
	}
	aI = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+4))
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	Fn29647(m, h, aI, K, K)
	a = m.M
	aK = Fn29648(m, h)
	a = m.M
	if aK != 0 {
		r = 0
		goto p
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	a8 = *D(p.Add(a, u(h)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bb = *D(p.Add(a, v(u(h))+8))
	av = base.F64_add(a7, base.F64_add(base.F64_mul(a8, a9), base.F64_mul(ba, bb)))
	if base.F64_gt(av, d(0)) != 0 {
		goto q
	}
	L = -1
r:
	if base.F64_eq(av, d(0)) != 0 {
		goto s
	}
	N = L
t:
	r = N
p:
	m.G0 = h + 32
	aL = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+4))
	aM = m.G0
	j = aM - 32
	m.G0 = j
	Fn29647(m, j, aL, O, O)
	a = m.M
	aN = Fn29648(m, j)
	a = m.M
	if aN != 0 {
		s = 0
		goto u
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	bd = *D(p.Add(a, u(j)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	bg = *D(p.Add(a, v(u(j))+8))
	aw = base.F64_add(bc, base.F64_add(base.F64_mul(bd, be), base.F64_mul(bf, bg)))
	if base.F64_gt(aw, d(0)) != 0 {
		goto v
	}
	P = -1
w:
	if base.F64_eq(aw, d(0)) != 0 {
		goto x
	}
	Q = P
y:
	s = Q
u:
	m.G0 = j + 32
	if r == s {
		goto z
	}
	g = base.B2i32(r < s)
a:
	m.G0 = A + 16
	return g
o:
	if n != 0 {
		goto b
	}
	aP = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, v(u(l0))+4))
	aQ = m.G0
	k = aQ - 32
	m.G0 = k
	Fn29647(m, k, aP, W, W)
	a = m.M
	aR = Fn29648(m, k)
	a = m.M
	if aR != 0 {
		Z = 0
		goto A
	}
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	bi = *D(p.Add(a, u(k)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bl = *D(p.Add(a, v(u(k))+8))
	ax = base.F64_add(bh, base.F64_add(base.F64_mul(bi, bj), base.F64_mul(bk, bl)))
	if base.F64_gt(ax, d(0)) != 0 {
		goto B
	}
	X = -1
C:
	if base.F64_eq(ax, d(0)) != 0 {
		goto D
	}
	Y = X
E:
	Z = Y
A:
	m.G0 = k + 32
	if Z != -1 {
		goto b
	}
	g = 1
	goto a
g:
	E = 1
	goto h
i:
	n = 0
	goto j
k:
	H = 1
	goto l
m:
	o = 0
	goto n
z:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if R == S {
		goto F
	}
	t = base.B2i32(R < S)
c:
	g = t
	goto a
q:
	L = 1
	goto r
s:
	N = 0
	goto t
v:
	P = 1
	goto w
x:
	Q = 0
	goto y
F:
	T = *I(p.Add(a, v(u(l1))+32))
	U = *I(p.Add(a, v(u(l2))+32))
	if T != U {
		t = base.B2i32(T < U)
		goto c
	}
	V = 56
	aO = Fn29683(m, l1+V, l2+V)
	a = m.M
	t = aO
	goto c
b:
	if o != 0 {
		goto d
	}
	aS = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+4))
	aT = m.G0
	l = aT - 32
	m.G0 = l
	Fn29647(m, l, aS, aa, aa)
	a = m.M
	aU = Fn29648(m, l)
	a = m.M
	if aU != 0 {
		ad = 0
		goto G
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	bn = *D(p.Add(a, u(l)))
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	bq = *D(p.Add(a, v(u(l))+8))
	ay = base.F64_add(bm, base.F64_add(base.F64_mul(bn, bo), base.F64_mul(bp, bq)))
	if base.F64_gt(ay, d(0)) != 0 {
		goto H
	}
	ab = -1
I:
	if base.F64_eq(ay, d(0)) != 0 {
		goto J
	}
	ac = ab
K:
	ad = ac
G:
	m.G0 = l + 32
	if ad != -1 {
		goto d
	}
	g = 0
	goto a
B:
	X = 1
	goto C
D:
	Y = 0
	goto E
d:
	if n == o {
		goto L
	}
	g = base.B2i32(o < n)
	goto a
H:
	ab = 1
	goto I
J:
	ac = 0
	goto K
L:
	aV = *I(p.Add(a, v(u(l0))+4))
	aW = m.G0
	ae = 32
	e = aW - ae
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	af = e + 24
	br = Fn29585(m, aV, l1, l2, af)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = br
	*J(p.Add(a, v(u(e))+8)) = 0
	aX = Fn29574(m, e+16, e+8, af)
	a = m.M
	bs = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + ae
	if base.F64_gt(bs, d(0)) != 0 {
		goto M
	}
	ag = -1
N:
	if aX != 0 {
		goto O
	}
	q = ag
P:
	if q != 0 {
		goto Q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if ah == ai {
		goto R
	}
	w = base.B2i32(ah < ai)
e:
	g = w
	goto a
Q:
	am = 0
	aZ = *I(p.Add(a, v(u(l0))+4))
	a0 = m.G0
	an = 32
	f = a0 - an
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	ao = f + 24
	bt = Fn29585(m, aZ, l2, l1, ao)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bt
	*J(p.Add(a, v(u(f))+8)) = 0
	a1 = Fn29574(m, f+16, f+8, ao)
	a = m.M
	bu = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + an
	if base.F64_gt(bu, d(0)) != 0 {
		goto S
	}
	ap = -1
T:
	if a1 != 0 {
		goto U
	}
	x = ap
V:
	if q == am-x {
		goto W
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aq == ar {
		goto X
	}
	y = base.B2i32(aq < ar)
f:
	g = y
	goto a
M:
	ag = 1
	goto N
O:
	q = 0
	goto P
R:
	aj = *I(p.Add(a, v(u(l1))+32))
	ak = *I(p.Add(a, v(u(l2))+32))
	if aj != ak {
		w = base.B2i32(aj < ak)
		goto e
	}
	al = 56
	aY = Fn29683(m, l1+al, l2+al)
	a = m.M
	w = aY
	goto e
W:
	g = base.B2i32(q < x)
	goto a
S:
	ap = 1
	goto T
U:
	x = am
	goto V
X:
	as = *I(p.Add(a, v(u(l1))+32))
	at = *I(p.Add(a, v(u(l2))+32))
	if as != at {
		y = base.B2i32(as < at)
		goto f
	}
	au = 56
	a2 = Fn29683(m, l1+au, l2+au)
	a = m.M
	y = a2
	goto f
}
func Fn36710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, e, q, r, s, t, f, w, x, y i
	var z, A, B, C, D, E, F, G, H, J, K, L, d, N, O, h i
	var P j
	_, _ = K, N
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l != 0 {
		goto d
	}
	h = 0
e:
	m.G0 = b + 48
	return h
d:
	n = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	c = Fn9012(m, 48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	base.MemoryFill(m, c+4, i(0), i(40))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = q
	*I(p.Add(a, v(u(e))+184)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = c
	*I(p.Add(a, v(u(b))+40)) = g
	*I(p.Add(a, v(u(b))+36)) = 0
	r = *I(p.Add(a, v(u(l0))+24))
	s = Fn43026(m, b+40, r, b+36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = 1
		goto c
	}
	f = *I(p.Add(a, v(u(b))+36))
	if f != 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, u(b))) = w
	Fn52178(m, 3548, 0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 1
c:
	N = Fn35208(m, b+44)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		h = d
		goto e
	}
b:
	return 0
a:
	J = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn35208(m, b+44)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = 0
		goto c
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = G
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn52178(m, 3618, 0, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 1
	goto c
}
func Fn37232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 144
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn37230(m, l0, l1, l2, l5)
	z = Fn37229(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		A = Fn37229(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			B = Fn37229(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn37239(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(144))
		base.MemoryCopy(m, l3, l4, i(144))
		base.MemoryCopy(m, l4, a, i(144))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn37239(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(144))
			base.MemoryCopy(m, l2, l3, i(144))
			base.MemoryCopy(m, l3, a, i(144))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn37239(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn37239(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, l1, i(144))
					base.MemoryCopy(m, l1, a, i(144))
				}
			}
		}
	}
	m.G0 = a + 144
	return
}
func Fn37254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 144
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn37252(m, l0, l1, l2, l5)
	z = Fn37251(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		A = Fn37251(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			B = Fn37251(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	h = 92
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn37261(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(144))
		base.MemoryCopy(m, l3, l4, i(144))
		base.MemoryCopy(m, l4, a, i(144))
		l = 92
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn37261(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(144))
			base.MemoryCopy(m, l2, l3, i(144))
			base.MemoryCopy(m, l3, a, i(144))
			q = 92
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn37261(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				t = 92
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn37261(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, l1, i(144))
					base.MemoryCopy(m, l1, a, i(144))
				}
			}
		}
	}
	m.G0 = a + 144
	return
}
func Fn39362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, t, w, h, x, k, y, z, A, C, E i
	var F, G, H, J, K, L, N, O, P, Q, e i
	var l, R, S, f, g d
	var T j
	_ = K
	n = m.G0
	c = n - 64
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(h)
	k = 0
	if h != 0 {
		e = k
		goto c
	}
	if l0 != 0 {
		goto e
	}
	l = d(0)
	f = l
	g = l
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	*D(p.Add(a, v(u(c))+48)) = f
	*D(p.Add(a, v(u(c))+40)) = g
	*D(p.Add(a, v(u(c))+32)) = f
	*D(p.Add(a, v(u(c))+24)) = g
	*D(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+8)) = 10889204
	G = Fn39238(m, c+8, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(G)
	e = k
c:
	m.G0 = c + 64
	return e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(P)
	e = 0
	goto c
a:
	J = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto h
	}
	m.ExcPending = 1
	goto b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	R = m.T0[z].(func(*base.Module, i) d)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 120, 4)))
	S = m.T0[E].(func(*base.Module, i) d)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = R
	g = S
	goto f
h:
	m.G0 = c
	K = Fn9042(m, i(T))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn25233(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 1
	goto c
g:
	return 0
}
func Fn39865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, n, y, z, A, e, f, C, h, o, q, r, s, g, D, E i
	var j, d, t, F, G, H, w, x, k, l, J, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	*I(p.Add(a, v(u(c))+12)) = l4
	y = 0
	*B(p.Add(a, v(u(c))+8)) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = A
	*I(p.Add(a, u(c))) = z
	l = c + 20
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn39965(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	f = c - e
	C = base.I32_div_s(f, i(20))
	h = C + 1
	if 214748365 <= u(h) {
		goto e
	}
	o = n - e
	q = base.I32_div_s(o, i(20))
	r = q << 1
	if u(h) < u(r) {
		goto f
	}
	s = h
g:
	if u(q) < 107374182 {
		goto h
	}
	g = 214748364
i:
	if g == 0 {
		j = 0
		goto j
	}
	if 214748365 <= u(g) {
		goto d
	}
	D = Fn9012(m, g*20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
j:
	d = j + f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l3
	*I(p.Add(a, v(u(d))+12)) = l4
	t = 0
	*B(p.Add(a, v(u(d))+8)) = b(t)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(d))) = G
	H = base.I32_div_s(f, i(-20))
	w = d + H*20
	if f == t {
		goto k
	}
	base.MemoryCopy(m, w, e, f)
k:
	x = 20
	*I(p.Add(a, v(u(l0))+8)) = j + g*x
	k = d + x
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = w
	if e == 0 {
		l = k
		goto b
	}
	Fn9018(m, e, o)
	a = m.M
	l = k
	goto b
f:
	s = r
	goto g
h:
	g = s
	goto i
a:
	return
}
func Fn39955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, e, k, g, l, h, t, w, x, y, O, P, z, A, Q, o d
	var R, S, T, q, B, C, E, U, V, W, F, G, X, r, Y, Z d
	var aa, s, H, J, K, ab d
	var n, L, N, ac, b, ad, ae, af, ag, c, ah, ai, aj, ak, al, am i
	var an i
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = *D(p.Add(a, v(u(l2))+8))
	t = base.F64_sub(base.F64_mul(base.F64_sub(f, e), base.F64_sub(k, g)), base.F64_mul(base.F64_sub(l, g), base.F64_sub(h, e)))
	w = base.F64_abs(e)
	x = base.F64_abs(g)
	y = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(f), w), base.F64_add(base.F64_abs(k), x)), base.F64_mul(base.F64_add(base.F64_abs(h), w), base.F64_add(base.F64_abs(l), x))), d(5.551115123125787e-16))
	n = base.F64_gt(t, y) - base.F64_lt(t, base.F64_neg(y))
	L = l4 & base.B2i32(0 < n)
	if L != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 1
a:
	return L ^ 1
e:
	if base.F64_lt(f, h) == 0 {
		goto f
	}
	if base.F64_ge(e, f) == 0 {
		goto d
	}
	if base.F64_le(e, h) == 0 {
		goto d
	}
g:
	if n != 0 {
		goto h
	}
	ag = m.G0
	c = ag - 64
	m.G0 = c
	if l3 != 0 {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	*I(p.Add(a, v(u(l5))+4)) = ah + 1
b:
	m.G0 = c + 64
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	al = *I(p.Add(a, v(u(l5))+4))
	am = *I(p.Add(a, v(u(l5))+8))
	if ak+al != 0-am {
		goto a
	}
	an = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = i(j(an) + j(n<<(uint(base.F64_ne(f, e)&base.F64_ne(h, e))%32)))
	goto a
d:
	if base.F64_ne(f, h) != 0 {
		goto a
	}
	if base.F64_lt(l, k) == 0 {
		goto j
	}
	N = base.F64_ge(g, l) & base.F64_le(g, k)
k:
	if n != 0 {
		goto a
	}
	if N == 0 {
		goto a
	}
	ac = m.G0
	b = ac - 64
	m.G0 = b
	if l3 != 0 {
		goto l
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	*I(p.Add(a, v(u(l5))+4)) = ad + 1
c:
	m.G0 = b + 64
	goto a
f:
	if base.F64_le(e, f) == 0 {
		goto d
	}
	if base.F64_ge(e, h) != 0 {
		goto g
	}
	goto d
j:
	N = base.F64_le(g, l) & base.F64_ge(g, k)
	goto k
l:
	if l3 == 1 {
		goto m
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, v(u(l5))+12)) = ae + 1
	Fn29647(m, b+32, l1, l2, l1)
	a = m.M
	Fn29647(m, b, l2, l1, l2)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	P = *D(p.Add(a, v(u(b))+32))
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, v(u(l0))+16))
	Q = *D(p.Add(a, v(u(b))+40))
	o = base.F64_add(O, base.F64_add(base.F64_mul(P, z), base.F64_mul(A, Q)))
	if base.F64_ge(o, d(0)) == 0 {
		goto c
	}
	R = *D(p.Add(a, v(u(b))+16))
	S = *D(p.Add(a, u(b)))
	T = *D(p.Add(a, v(u(b))+8))
	q = base.F64_add(R, base.F64_add(base.F64_mul(S, z), base.F64_mul(A, T)))
	if base.F64_ge(q, d(0)) == 0 {
		goto c
	}
	B = base.F64_add(o, q)
	if base.F64_gt(B, d(0)) == 0 {
		goto c
	}
	if l3 == 2 {
		goto n
	}
	C = o
o:
	E = base.F64_div(C, B)
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_lt(E, U) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l5))+16)) = E
	goto c
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, v(u(l5))+8)) = af + 1
	goto c
n:
	C = q
	goto o
i:
	if l3 == 1 {
		goto p
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, v(u(l5))+12)) = ai + 1
	Fn29647(m, c+32, l1, l2, l1)
	a = m.M
	Fn29647(m, c, l2, l1, l2)
	a = m.M
	V = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	W = *D(p.Add(a, v(u(c))+32))
	F = *D(p.Add(a, v(u(l0))+8))
	G = *D(p.Add(a, v(u(l0))+16))
	X = *D(p.Add(a, v(u(c))+40))
	r = base.F64_add(V, base.F64_add(base.F64_mul(W, F), base.F64_mul(G, X)))
	if base.F64_ge(r, d(0)) == 0 {
		goto b
	}
	Y = *D(p.Add(a, v(u(c))+16))
	Z = *D(p.Add(a, u(c)))
	aa = *D(p.Add(a, v(u(c))+8))
	s = base.F64_add(Y, base.F64_add(base.F64_mul(Z, F), base.F64_mul(G, aa)))
	if base.F64_ge(s, d(0)) == 0 {
		goto b
	}
	H = base.F64_add(r, s)
	if base.F64_gt(H, d(0)) == 0 {
		goto b
	}
	if l3 == 2 {
		goto q
	}
	J = r
r:
	K = base.F64_div(J, H)
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_lt(K, ab) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(l5))+16)) = K
	goto b
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, v(u(l5))+8)) = aj + 1
	goto b
q:
	J = s
	goto r
}
func Fn40107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, n, y, z, A, e, f, C, h, o, q, r, s, g, D, E i
	var j, d, t, F, G, H, w, x, k, l, J, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	*I(p.Add(a, v(u(c))+12)) = l4
	y = 0
	*B(p.Add(a, v(u(c))+8)) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = A
	*I(p.Add(a, u(c))) = z
	l = c + 20
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn40220(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	f = c - e
	C = base.I32_div_s(f, i(20))
	h = C + 1
	if 214748365 <= u(h) {
		goto e
	}
	o = n - e
	q = base.I32_div_s(o, i(20))
	r = q << 1
	if u(h) < u(r) {
		goto f
	}
	s = h
g:
	if u(q) < 107374182 {
		goto h
	}
	g = 214748364
i:
	if g == 0 {
		j = 0
		goto j
	}
	if 214748365 <= u(g) {
		goto d
	}
	D = Fn9012(m, g*20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
j:
	d = j + f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l3
	*I(p.Add(a, v(u(d))+12)) = l4
	t = 0
	*B(p.Add(a, v(u(d))+8)) = b(t)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(d))) = G
	H = base.I32_div_s(f, i(-20))
	w = d + H*20
	if f == t {
		goto k
	}
	base.MemoryCopy(m, w, e, f)
k:
	x = 20
	*I(p.Add(a, v(u(l0))+8)) = j + g*x
	k = d + x
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = w
	if e == 0 {
		l = k
		goto b
	}
	Fn9018(m, e, o)
	a = m.M
	l = k
	goto b
f:
	s = r
	goto g
h:
	g = s
	goto i
a:
	return
}
func Fn40145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a8, a9, aJ, ba, aK, bb, aL, bc, aM, bd, aN j
	var bp, bq, g, h, br, ae, af, bs, bt, bu, bv, s, bw, ag, ah, bx d
	var by, bz, bA, B, bB, ai, aj, bC, bD, bE, bF, e, F, bG, bH, bI d
	var G, bJ, aO, b, bK, ak, al, bL, bM, bN, bO, t, w, H, bP, bQ d
	var bR, I, bS, aP, c, bT, am, an, bU, bV, bW, bX, r, k, bY, ao d
	var ap, bZ, b0, b1, b2, C, b3, x, b4, aq, ar, b5, b6, b7, b8, f d
	var b9, ca, cb, K, cc, aQ, l, cd, as, at, ce, cf, cg, ch, E, y d
	var ci, au, av, cj, ck, cl, cm, n, cn, co, cp, L, cq, aR, o, aw d
	var cr, ax, ay, cs, ct, cu, cv, z, A, N, cw, cx, cy, O, cz, aS d
	var q, be d
	var cA, P, aT, cB, cC, Q, aU, cD, cE, R, aV, cF, aW, bf, bg, az i
	var S, aA, cG, T, aX, cH, aY, bh, bi, aB, U, aC, cI, V, aZ, cJ i
	var cK, W, a0, cL, cM, X, a1, cN, a2, bj, bk, aD, Y, aE, cO, Z i
	var a3, cP, cQ, aa, a4, cR, a5, bl, bm, aF, ab, aG, cS, ac, a6, cT i
	var a7, bn, bo, aH, ad, aI i
	a8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = a8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = a8
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	cA = m.G0
	P = cA - 16
	m.G0 = P
	aT = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aT) {
		goto u
	}
	if u(aT) < 1044816030 {
		s = d(1)
		goto f
	}
	br = Fn11982(m, h, d(0))
	a = m.M
	s = br
f:
	m.G0 = P + 16
	cC = m.G0
	Q = cC - 16
	m.G0 = Q
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto v
	}
	if u(aU) < 1044816030 {
		B = d(1)
		goto g
	}
	bw = Fn11982(m, g, d(0))
	a = m.M
	B = bw
g:
	m.G0 = Q + 16
	cE = m.G0
	R = cE - 16
	m.G0 = R
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto w
	}
	if u(aV) < 1045430272 {
		e = g
		goto h
	}
	bB = Fn11985(m, g, d(0), 0)
	a = m.M
	e = bB
h:
	m.G0 = R + 16
	F = base.F64_mul(s, B)
	if base.F64_eq(F, F)&base.F64_eq(e, e) != 0 {
		goto x
	}
	b = base.F64_add(e, F)
a:
	cG = m.G0
	T = cG - 16
	m.G0 = T
	aX = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aX) {
		goto y
	}
	if u(aX) < 1045430272 {
		t = h
		goto i
	}
	bK = Fn11985(m, h, d(0), 0)
	a = m.M
	t = bK
i:
	m.G0 = T + 16
	w = base.F64_mul(B, t)
	H = base.F64_sqrt(base.F64_add(base.F64_mul(s, s), base.F64_mul(e, base.F64_mul(e, base.F64_mul(t, t)))))
	if base.F64_eq(H, H)&base.F64_eq(w, w) != 0 {
		goto z
	}
	c = base.F64_add(w, H)
b:
	cI = m.G0
	V = cI - 16
	m.G0 = V
	aZ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aZ) {
		goto A
	}
	if u(aZ) < 1045430272 {
		r = c
		goto j
	}
	bT = Fn11985(m, c, d(0), 0)
	a = m.M
	r = bT
j:
	m.G0 = V + 16
	k = base.F64_add(b, base.F64_div(bq, bp))
	cK = m.G0
	W = cK - 16
	m.G0 = W
	a0 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(a0) {
		goto B
	}
	if u(a0) < 1045430272 {
		C = k
		goto k
	}
	bY = Fn11985(m, k, d(0), 0)
	a = m.M
	C = bY
k:
	m.G0 = W + 16
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	x = base.F64_mul(C, r)
	cM = m.G0
	X = cM - 16
	m.G0 = X
	a1 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(a1) {
		goto C
	}
	if u(a1) < 1044816030 {
		f = d(1)
		goto l
	}
	b4 = Fn11982(m, k, d(0))
	a = m.M
	f = b4
l:
	m.G0 = X + 16
	if base.F64_eq(f, f)&base.F64_eq(x, x) != 0 {
		goto D
	}
	l = base.F64_add(x, f)
c:
	cO = m.G0
	Z = cO - 16
	m.G0 = Z
	a3 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(a3) {
		goto E
	}
	if u(a3) < 1045430272 {
		E = b
		goto m
	}
	cd = Fn11985(m, b, d(0), 0)
	a = m.M
	E = cd
m:
	m.G0 = Z + 16
	y = base.F64_mul(r, E)
	cQ = m.G0
	aa = cQ - 16
	m.G0 = aa
	a4 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(a4) {
		goto F
	}
	if u(a4) < 1044816030 {
		n = d(1)
		goto n
	}
	ci = Fn11982(m, b, d(0))
	a = m.M
	n = ci
n:
	m.G0 = aa + 16
	if base.F64_eq(n, n)&base.F64_eq(y, y) != 0 {
		goto G
	}
	o = base.F64_add(y, n)
d:
	aw = base.F64_sub(base.F64_add(b3, l), o)
	*D(p.Add(a, u(l0))) = aw
	cS = m.G0
	ac = cS - 16
	m.G0 = ac
	a6 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(a6) {
		goto H
	}
	if u(a6) < 1044816030 {
		z = d(1)
		goto o
	}
	cr = Fn11982(m, c, d(0))
	a = m.M
	z = cr
o:
	m.G0 = ac + 16
	A = base.F64_mul(C, z)
	N = base.F64_sqrt(base.F64_add(base.F64_mul(f, base.F64_mul(f, base.F64_mul(z, z))), base.F64_mul(r, r)))
	if base.F64_eq(N, N)&base.F64_eq(A, A) != 0 {
		goto I
	}
	q = base.F64_add(A, N)
e:
	*D(p.Add(a, v(u(l0))+8)) = q
	if base.F64_gt(aw, d(3.141592653589793)) == 0 {
		goto J
	}
	be = d(-6.283185307179586)
K:
	*D(p.Add(a, u(l0))) = base.F64_add(aw, be)
L:
	return
u:
	if !(u(aT) < 2146435072) {
		s = base.F64_sub(h, h)
		goto f
	}
	cB = Fn11984(m, h, P)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	af = *D(p.Add(a, u(P)))
	switch cB & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bs = Fn11982(m, af, ae)
	a = m.M
	s = bs
	goto f
O:
	bv = Fn11985(m, af, ae, 1)
	a = m.M
	s = bv
	goto f
N:
	bu = Fn11982(m, af, ae)
	a = m.M
	s = base.F64_neg(bu)
	goto f
M:
	bt = Fn11985(m, af, ae, 1)
	a = m.M
	s = base.F64_neg(bt)
	goto f
v:
	if !(u(aU) < 2146435072) {
		B = base.F64_sub(g, g)
		goto g
	}
	cD = Fn11984(m, g, Q)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ah = *D(p.Add(a, u(Q)))
	switch cD & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	bx = Fn11982(m, ah, ag)
	a = m.M
	B = bx
	goto g
R:
	bA = Fn11985(m, ah, ag, 1)
	a = m.M
	B = bA
	goto g
Q:
	bz = Fn11982(m, ah, ag)
	a = m.M
	B = base.F64_neg(bz)
	goto g
P:
	by = Fn11985(m, ah, ag, 1)
	a = m.M
	B = base.F64_neg(by)
	goto g
w:
	if !(u(aV) < 2146435072) {
		e = base.F64_sub(g, g)
		goto h
	}
	cF = Fn11984(m, g, R)
	a = m.M
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aj = *D(p.Add(a, u(R)))
	switch cF & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	bC = Fn11985(m, aj, ai, 1)
	a = m.M
	e = bC
	goto h
U:
	bF = Fn11982(m, aj, ai)
	a = m.M
	e = base.F64_neg(bF)
	goto h
T:
	bE = Fn11985(m, aj, ai, 1)
	a = m.M
	e = base.F64_neg(bE)
	goto h
S:
	bD = Fn11982(m, aj, ai)
	a = m.M
	e = bD
	goto h
x:
	a9 = base.I64_reinterpret_f64(F)
	aW = base.I32_wrap_i64(j(v(a9) >> 32))
	bf = base.I32_wrap_i64(a9)
	if aW+-1072693248|bf == 0 {
		bG = Fn11980(m, e)
		a = m.M
		b = bG
		goto a
	}
	bg = i(u(aW)>>30) & 2
	aJ = base.I64_reinterpret_f64(e)
	az = bg | base.I32_wrap_i64(j(v(aJ)>>63))
	S = base.I32_wrap_i64(j(v(aJ)>>32)) & 2147483647
	if S|base.I32_wrap_i64(aJ) != 0 {
		goto V
	}
	switch az {
	default:
		aO = e
	case 2:
		goto W
	case 3:
		goto X
	}
p:
	b = aO
	goto a
V:
	aA = aW & 2147483647
	if aA|bf != 0 {
		goto Y
	}
	b = base.F64_copysign(d(1.5707963267948966), e)
	goto a
X:
	b = d(-3.141592653589793)
	goto a
W:
	b = d(3.141592653589793)
	goto a
Y:
	if aA != 2146435072 {
		goto Z
	}
	if S == 2146435072 {
		bH = *D(p.Add(a, base.MemoryEA(m, v(u(az<<3)), 9826144, 8)))
		b = bH
		goto a
	}
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(az<<3)), 9826176, 8)))
	aO = bJ
	goto p
Z:
	if S == 2146435072 {
		goto aa
	}
	if u(S) <= u(aA+67108864) {
		goto ab
	}
aa:
	b = base.F64_copysign(d(1.5707963267948966), e)
	goto a
ab:
	if bg == 0 {
		goto ac
	}
	if u(S+67108864) < u(aA) {
		G = d(0)
		goto ad
	}
ac:
	bI = Fn11980(m, base.F64_abs(base.F64_div(e, F)))
	a = m.M
	G = bI
ad:
	switch az {
	default:
		aO = G
		goto p
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
	}
	b = base.F64_add(base.F64_add(G, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
af:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(G, d(-1.2246467991473532e-16)))
	goto a
ae:
	b = base.F64_neg(G)
	goto a
y:
	if !(u(aX) < 2146435072) {
		t = base.F64_sub(h, h)
		goto i
	}
	cH = Fn11984(m, h, T)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	al = *D(p.Add(a, u(T)))
	switch cH & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	bL = Fn11985(m, al, ak, 1)
	a = m.M
	t = bL
	goto i
ai:
	bO = Fn11982(m, al, ak)
	a = m.M
	t = base.F64_neg(bO)
	goto i
ah:
	bN = Fn11985(m, al, ak, 1)
	a = m.M
	t = base.F64_neg(bN)
	goto i
ag:
	bM = Fn11982(m, al, ak)
	a = m.M
	t = bM
	goto i
z:
	ba = base.I64_reinterpret_f64(H)
	aY = base.I32_wrap_i64(j(v(ba) >> 32))
	bh = base.I32_wrap_i64(ba)
	if aY+-1072693248|bh == 0 {
		bP = Fn11980(m, w)
		a = m.M
		c = bP
		goto b
	}
	bi = i(u(aY)>>30) & 2
	aK = base.I64_reinterpret_f64(w)
	aB = bi | base.I32_wrap_i64(j(v(aK)>>63))
	U = base.I32_wrap_i64(j(v(aK)>>32)) & 2147483647
	if U|base.I32_wrap_i64(aK) != 0 {
		goto aj
	}
	switch aB {
	default:
		aP = w
	case 2:
		goto ak
	case 3:
		goto al
	}
q:
	c = aP
	goto b
aj:
	aC = aY & 2147483647
	if aC|bh != 0 {
		goto am
	}
	c = base.F64_copysign(d(1.5707963267948966), w)
	goto b
al:
	c = d(-3.141592653589793)
	goto b
ak:
	c = d(3.141592653589793)
	goto b
am:
	if aC != 2146435072 {
		goto an
	}
	if U == 2146435072 {
		bQ = *D(p.Add(a, base.MemoryEA(m, v(u(aB<<3)), 9826144, 8)))
		c = bQ
		goto b
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(aB<<3)), 9826176, 8)))
	aP = bS
	goto q
an:
	if U == 2146435072 {
		goto ao
	}
	if u(U) <= u(aC+67108864) {
		goto ap
	}
ao:
	c = base.F64_copysign(d(1.5707963267948966), w)
	goto b
ap:
	if bi == 0 {
		goto aq
	}
	if u(U+67108864) < u(aC) {
		I = d(0)
		goto ar
	}
aq:
	bR = Fn11980(m, base.F64_abs(base.F64_div(w, H)))
	a = m.M
	I = bR
ar:
	switch aB {
	default:
		aP = I
		goto q
	case 1:
		goto as
	case 2:
		goto at
	case 3:
	}
	c = base.F64_add(base.F64_add(I, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
at:
	c = base.F64_sub(d(3.141592653589793), base.F64_add(I, d(-1.2246467991473532e-16)))
	goto b
as:
	c = base.F64_neg(I)
	goto b
A:
	if !(u(aZ) < 2146435072) {
		r = base.F64_sub(c, c)
		goto j
	}
	cJ = Fn11984(m, c, V)
	a = m.M
	am = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	an = *D(p.Add(a, u(V)))
	switch cJ & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	bU = Fn11985(m, an, am, 1)
	a = m.M
	r = bU
	goto j
aw:
	bX = Fn11982(m, an, am)
	a = m.M
	r = base.F64_neg(bX)
	goto j
av:
	bW = Fn11985(m, an, am, 1)
	a = m.M
	r = base.F64_neg(bW)
	goto j
au:
	bV = Fn11982(m, an, am)
	a = m.M
	r = bV
	goto j
B:
	if !(u(a0) < 2146435072) {
		C = base.F64_sub(k, k)
		goto k
	}
	cL = Fn11984(m, k, W)
	a = m.M
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	ap = *D(p.Add(a, u(W)))
	switch cL & 3 {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	}
	bZ = Fn11985(m, ap, ao, 1)
	a = m.M
	C = bZ
	goto k
az:
	b2 = Fn11982(m, ap, ao)
	a = m.M
	C = base.F64_neg(b2)
	goto k
ay:
	b1 = Fn11985(m, ap, ao, 1)
	a = m.M
	C = base.F64_neg(b1)
	goto k
ax:
	b0 = Fn11982(m, ap, ao)
	a = m.M
	C = b0
	goto k
C:
	if !(u(a1) < 2146435072) {
		f = base.F64_sub(k, k)
		goto l
	}
	cN = Fn11984(m, k, X)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	ar = *D(p.Add(a, u(X)))
	switch cN & 3 {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	}
	b5 = Fn11982(m, ar, aq)
	a = m.M
	f = b5
	goto l
aC:
	b8 = Fn11985(m, ar, aq, 1)
	a = m.M
	f = b8
	goto l
aB:
	b7 = Fn11982(m, ar, aq)
	a = m.M
	f = base.F64_neg(b7)
	goto l
aA:
	b6 = Fn11985(m, ar, aq, 1)
	a = m.M
	f = base.F64_neg(b6)
	goto l
D:
	bb = base.I64_reinterpret_f64(f)
	a2 = base.I32_wrap_i64(j(v(bb) >> 32))
	bj = base.I32_wrap_i64(bb)
	if a2+-1072693248|bj == 0 {
		b9 = Fn11980(m, x)
		a = m.M
		l = b9
		goto c
	}
	bk = i(u(a2)>>30) & 2
	aL = base.I64_reinterpret_f64(x)
	aD = bk | base.I32_wrap_i64(j(v(aL)>>63))
	Y = base.I32_wrap_i64(j(v(aL)>>32)) & 2147483647
	if Y|base.I32_wrap_i64(aL) != 0 {
		goto aD
	}
	switch aD {
	default:
		aQ = x
	case 2:
		goto aE
	case 3:
		goto aF
	}
r:
	l = aQ
	goto c
aD:
	aE = a2 & 2147483647
	if aE|bj != 0 {
		goto aG
	}
	l = base.F64_copysign(d(1.5707963267948966), x)
	goto c
aF:
	l = d(-3.141592653589793)
	goto c
aE:
	l = d(3.141592653589793)
	goto c
aG:
	if aE != 2146435072 {
		goto aH
	}
	if Y == 2146435072 {
		ca = *D(p.Add(a, base.MemoryEA(m, v(u(aD<<3)), 9826144, 8)))
		l = ca
		goto c
	}
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(aD<<3)), 9826176, 8)))
	aQ = cc
	goto r
aH:
	if Y == 2146435072 {
		goto aI
	}
	if u(Y) <= u(aE+67108864) {
		goto aJ
	}
aI:
	l = base.F64_copysign(d(1.5707963267948966), x)
	goto c
aJ:
	if bk == 0 {
		goto aK
	}
	if u(Y+67108864) < u(aE) {
		K = d(0)
		goto aL
	}
aK:
	cb = Fn11980(m, base.F64_abs(base.F64_div(x, f)))
	a = m.M
	K = cb
aL:
	switch aD {
	default:
		aQ = K
		goto r
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
	}
	l = base.F64_add(base.F64_add(K, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
aN:
	l = base.F64_sub(d(3.141592653589793), base.F64_add(K, d(-1.2246467991473532e-16)))
	goto c
aM:
	l = base.F64_neg(K)
	goto c
E:
	if !(u(a3) < 2146435072) {
		E = base.F64_sub(b, b)
		goto m
	}
	cP = Fn11984(m, b, Z)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	at = *D(p.Add(a, u(Z)))
	switch cP & 3 {
	default:
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	}
	ce = Fn11985(m, at, as, 1)
	a = m.M
	E = ce
	goto m
aQ:
	ch = Fn11982(m, at, as)
	a = m.M
	E = base.F64_neg(ch)
	goto m
aP:
	cg = Fn11985(m, at, as, 1)
	a = m.M
	E = base.F64_neg(cg)
	goto m
aO:
	cf = Fn11982(m, at, as)
	a = m.M
	E = cf
	goto m
F:
	if !(u(a4) < 2146435072) {
		n = base.F64_sub(b, b)
		goto n
	}
	cR = Fn11984(m, b, aa)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	av = *D(p.Add(a, u(aa)))
	switch cR & 3 {
	default:
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	}
	cj = Fn11982(m, av, au)
	a = m.M
	n = cj
	goto n
aT:
	cm = Fn11985(m, av, au, 1)
	a = m.M
	n = cm
	goto n
aS:
	cl = Fn11982(m, av, au)
	a = m.M
	n = base.F64_neg(cl)
	goto n
aR:
	ck = Fn11985(m, av, au, 1)
	a = m.M
	n = base.F64_neg(ck)
	goto n
G:
	bc = base.I64_reinterpret_f64(n)
	a5 = base.I32_wrap_i64(j(v(bc) >> 32))
	bl = base.I32_wrap_i64(bc)
	if a5+-1072693248|bl == 0 {
		cn = Fn11980(m, y)
		a = m.M
		o = cn
		goto d
	}
	bm = i(u(a5)>>30) & 2
	aM = base.I64_reinterpret_f64(y)
	aF = bm | base.I32_wrap_i64(j(v(aM)>>63))
	ab = base.I32_wrap_i64(j(v(aM)>>32)) & 2147483647
	if ab|base.I32_wrap_i64(aM) != 0 {
		goto aU
	}
	switch aF {
	default:
		aR = y
	case 2:
		goto aV
	case 3:
		goto aW
	}
s:
	o = aR
	goto d
aU:
	aG = a5 & 2147483647
	if aG|bl != 0 {
		goto aX
	}
	o = base.F64_copysign(d(1.5707963267948966), y)
	goto d
aW:
	o = d(-3.141592653589793)
	goto d
aV:
	o = d(3.141592653589793)
	goto d
aX:
	if aG != 2146435072 {
		goto aY
	}
	if ab == 2146435072 {
		co = *D(p.Add(a, base.MemoryEA(m, v(u(aF<<3)), 9826144, 8)))
		o = co
		goto d
	}
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(aF<<3)), 9826176, 8)))
	aR = cq
	goto s
aY:
	if ab == 2146435072 {
		goto aZ
	}
	if u(ab) <= u(aG+67108864) {
		goto a0
	}
aZ:
	o = base.F64_copysign(d(1.5707963267948966), y)
	goto d
a0:
	if bm == 0 {
		goto a1
	}
	if u(ab+67108864) < u(aG) {
		L = d(0)
		goto a2
	}
a1:
	cp = Fn11980(m, base.F64_abs(base.F64_div(y, n)))
	a = m.M
	L = cp
a2:
	switch aF {
	default:
		aR = L
		goto s
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
	}
	o = base.F64_add(base.F64_add(L, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto d
a4:
	o = base.F64_sub(d(3.141592653589793), base.F64_add(L, d(-1.2246467991473532e-16)))
	goto d
a3:
	o = base.F64_neg(L)
	goto d
H:
	if !(u(a6) < 2146435072) {
		z = base.F64_sub(c, c)
		goto o
	}
	cT = Fn11984(m, c, ac)
	a = m.M
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	ay = *D(p.Add(a, u(ac)))
	switch cT & 3 {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	}
	cs = Fn11982(m, ay, ax)
	a = m.M
	z = cs
	goto o
a7:
	cv = Fn11985(m, ay, ax, 1)
	a = m.M
	z = cv
	goto o
a6:
	cu = Fn11982(m, ay, ax)
	a = m.M
	z = base.F64_neg(cu)
	goto o
a5:
	ct = Fn11985(m, ay, ax, 1)
	a = m.M
	z = base.F64_neg(ct)
	goto o
I:
	bd = base.I64_reinterpret_f64(N)
	a7 = base.I32_wrap_i64(j(v(bd) >> 32))
	bn = base.I32_wrap_i64(bd)
	if a7+-1072693248|bn == 0 {
		cw = Fn11980(m, A)
		a = m.M
		q = cw
		goto e
	}
	bo = i(u(a7)>>30) & 2
	aN = base.I64_reinterpret_f64(A)
	aH = bo | base.I32_wrap_i64(j(v(aN)>>63))
	ad = base.I32_wrap_i64(j(v(aN)>>32)) & 2147483647
	if ad|base.I32_wrap_i64(aN) != 0 {
		goto a8
	}
	switch aH {
	default:
		aS = A
	case 2:
		goto a9
	case 3:
		goto ba
	}
t:
	q = aS
	goto e
a8:
	aI = a7 & 2147483647
	if aI|bn != 0 {
		goto bb
	}
	q = base.F64_copysign(d(1.5707963267948966), A)
	goto e
ba:
	q = d(-3.141592653589793)
	goto e
a9:
	q = d(3.141592653589793)
	goto e
bb:
	if aI != 2146435072 {
		goto bc
	}
	if ad == 2146435072 {
		cx = *D(p.Add(a, base.MemoryEA(m, v(u(aH<<3)), 9826144, 8)))
		q = cx
		goto e
	}
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(aH<<3)), 9826176, 8)))
	aS = cz
	goto t
bc:
	if ad == 2146435072 {
		goto bd
	}
	if u(ad) <= u(aI+67108864) {
		goto be
	}
bd:
	q = base.F64_copysign(d(1.5707963267948966), A)
	goto e
be:
	if bo == 0 {
		goto bf
	}
	if u(ad+67108864) < u(aI) {
		O = d(0)
		goto bg
	}
bf:
	cy = Fn11980(m, base.F64_abs(base.F64_div(A, N)))
	a = m.M
	O = cy
bg:
	switch aH {
	default:
		aS = O
		goto t
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
	}
	q = base.F64_add(base.F64_add(O, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto e
bi:
	q = base.F64_sub(d(3.141592653589793), base.F64_add(O, d(-1.2246467991473532e-16)))
	goto e
bh:
	q = base.F64_neg(O)
	goto e
J:
	if base.F64_le(aw, d(-3.141592653589793)) == 0 {
		goto L
	}
	be = d(6.283185307179586)
	goto K
}
func Fn40207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, e, k, g, l, h, t, w, x, y, O, P, z, A, Q, o d
	var R, S, T, q, B, C, E, U, V, W, F, G, X, r, Y, Z d
	var aa, s, H, J, K, ab d
	var n, L, N, ac, b, ad, ae, af, ag, c, ah, ai, aj, ak, al, am i
	var an i
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = *D(p.Add(a, v(u(l2))+8))
	t = base.F64_sub(base.F64_mul(base.F64_sub(f, e), base.F64_sub(k, g)), base.F64_mul(base.F64_sub(l, g), base.F64_sub(h, e)))
	w = base.F64_abs(e)
	x = base.F64_abs(g)
	y = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(f), w), base.F64_add(base.F64_abs(k), x)), base.F64_mul(base.F64_add(base.F64_abs(h), w), base.F64_add(base.F64_abs(l), x))), d(5.551115123125787e-16))
	n = base.F64_gt(t, y) - base.F64_lt(t, base.F64_neg(y))
	L = l4 & base.B2i32(0 < n)
	if L != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 1
a:
	return L ^ 1
e:
	if base.F64_lt(f, h) == 0 {
		goto f
	}
	if base.F64_ge(e, f) == 0 {
		goto d
	}
	if base.F64_le(e, h) == 0 {
		goto d
	}
g:
	if n != 0 {
		goto h
	}
	ag = m.G0
	c = ag - 64
	m.G0 = c
	if l3 != 0 {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	*I(p.Add(a, v(u(l5))+4)) = ah + 1
b:
	m.G0 = c + 64
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	al = *I(p.Add(a, v(u(l5))+4))
	am = *I(p.Add(a, v(u(l5))+8))
	if ak+al != 0-am {
		goto a
	}
	an = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = i(j(an) + j(n<<(uint(base.F64_ne(f, e)&base.F64_ne(h, e))%32)))
	goto a
d:
	if base.F64_ne(f, h) != 0 {
		goto a
	}
	if base.F64_lt(l, k) == 0 {
		goto j
	}
	N = base.F64_ge(g, l) & base.F64_le(g, k)
k:
	if n != 0 {
		goto a
	}
	if N == 0 {
		goto a
	}
	ac = m.G0
	b = ac - 64
	m.G0 = b
	if l3 != 0 {
		goto l
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	*I(p.Add(a, v(u(l5))+4)) = ad + 1
c:
	m.G0 = b + 64
	goto a
f:
	if base.F64_le(e, f) == 0 {
		goto d
	}
	if base.F64_ge(e, h) != 0 {
		goto g
	}
	goto d
j:
	N = base.F64_le(g, l) & base.F64_ge(g, k)
	goto k
l:
	if l3 == 1 {
		goto m
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, v(u(l5))+12)) = ae + 1
	Fn40218(m, b+32, l1, l2, l1)
	a = m.M
	Fn40218(m, b, l2, l1, l2)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	P = *D(p.Add(a, v(u(b))+32))
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, v(u(l0))+16))
	Q = *D(p.Add(a, v(u(b))+40))
	o = base.F64_add(O, base.F64_add(base.F64_mul(P, z), base.F64_mul(A, Q)))
	if base.F64_ge(o, d(0)) == 0 {
		goto c
	}
	R = *D(p.Add(a, v(u(b))+16))
	S = *D(p.Add(a, u(b)))
	T = *D(p.Add(a, v(u(b))+8))
	q = base.F64_add(R, base.F64_add(base.F64_mul(S, z), base.F64_mul(A, T)))
	if base.F64_ge(q, d(0)) == 0 {
		goto c
	}
	B = base.F64_add(o, q)
	if base.F64_gt(B, d(0)) == 0 {
		goto c
	}
	if l3 == 2 {
		goto n
	}
	C = o
o:
	E = base.F64_div(C, B)
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_lt(E, U) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l5))+16)) = E
	goto c
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, v(u(l5))+8)) = af + 1
	goto c
n:
	C = q
	goto o
i:
	if l3 == 1 {
		goto p
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, v(u(l5))+12)) = ai + 1
	Fn40218(m, c+32, l1, l2, l1)
	a = m.M
	Fn40218(m, c, l2, l1, l2)
	a = m.M
	V = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	W = *D(p.Add(a, v(u(c))+32))
	F = *D(p.Add(a, v(u(l0))+8))
	G = *D(p.Add(a, v(u(l0))+16))
	X = *D(p.Add(a, v(u(c))+40))
	r = base.F64_add(V, base.F64_add(base.F64_mul(W, F), base.F64_mul(G, X)))
	if base.F64_ge(r, d(0)) == 0 {
		goto b
	}
	Y = *D(p.Add(a, v(u(c))+16))
	Z = *D(p.Add(a, u(c)))
	aa = *D(p.Add(a, v(u(c))+8))
	s = base.F64_add(Y, base.F64_add(base.F64_mul(Z, F), base.F64_mul(G, aa)))
	if base.F64_ge(s, d(0)) == 0 {
		goto b
	}
	H = base.F64_add(r, s)
	if base.F64_gt(H, d(0)) == 0 {
		goto b
	}
	if l3 == 2 {
		goto q
	}
	J = r
r:
	K = base.F64_div(J, H)
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_lt(K, ab) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(l5))+16)) = K
	goto b
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, v(u(l5))+8)) = aj + 1
	goto b
q:
	J = s
	goto r
}
func Fn42510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, q, r, s, t, w, x, f, y, z, A, B i
	var C, E, e, h, F i
	var G, H, K, L, N, O, P, c, Q, R, S, T, g, U d
	var V j
	_, _ = B, C
	k = m.G0
	b = k - 32
	m.G0 = b
	l = base.AtomicLoad32_8u(m, i(0), i(18375104))
	if l&1 != 0 {
		goto c
	}
	n = Fn8947(m, 18375104)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375096, 8))) = 4609753056924675352
	Fn8949(m, 18375104)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = base.AtomicLoad32_8u(m, i(0), i(18375120))
	if r&1 != 0 {
		goto d
	}
	s = Fn8947(m, 18375120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375112, 8))) = 4605249457297304856
	Fn8949(m, 18375120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	x = 0
	H = *D(p.Add(a, base.MemoryEA(m, 0, 18375096, 8)))
	if base.F64_le(base.F64_abs(base.F64_sub(base.F64_abs(G), H)), d(1e-10)) == x {
		goto e
	}
	f = Fn41819(m, b+16, -20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860526
	*I(p.Add(a, v(u(b))+4)) = 583375
	*I(p.Add(a, u(b))) = 246601
	Fn41820(m, f, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(K, L)
	N = *D(p.Add(a, v(u(l0))+96))
	O = *D(p.Add(a, u(l2)))
	P = *D(p.Add(a, base.MemoryEA(m, 0, 18375112, 8)))
	c = base.F64_add(base.F64_mul(O, d(0.5)), P)
	E = m.G0
	e = E - 16
	m.G0 = e
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(h) {
		goto g
	}
	if u(h) < 1044381696 {
		g = c
		goto b
	}
	Q = Fn11988(m, c, d(0), 0)
	a = m.M
	g = Q
b:
	m.G0 = e + 16
	U = Fn9283(m, g)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(N, U)
	m.G0 = b + 32
	return
f:
	A = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	B = Fn8971(m, f+8)
	a = m.M
	C = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
g:
	if !(u(h) < 2146435072) {
		g = base.F64_sub(c, c)
		goto b
	}
	F = Fn11984(m, c, e)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	T = Fn11988(m, R, S, F&1)
	a = m.M
	g = T
	goto b
}
func Fn43671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, S, c, T, d, V, l, W, n, X, Y, z, Z, A, aa, o i
	var C, f, D, E, q, F, r, G, H, K, g, e, L, h, s, t i
	var N, O, ab, w, P, ac, ad, ae, af, ag, ah, ai, aj, Q, ak, al i
	var x i
	var R, am, an j
	_, _ = ai, ak
	y = 0
	S = m.G0
	c = S - 528
	m.G0 = c
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18379848), 4)))))
	if T != 1 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(V+-3) < 2 {
		x = y
		goto c
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = R
	l = 0
	*I(p.Add(a, v(u(d))+588)) = l
	*B(p.Add(a, v(u(d))+76)) = b(l)
	*I(p.Add(a, v(u(d))+72)) = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = R
	x = l
c:
	m.G0 = c + 528
	return x
e:
	n = Fn23880(m, c+512, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	switch Y {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	o = 0
	C = i(*B(p.Add(a, base.MemoryEA(m, 18376512, 36, 1))))
	if C == o {
		r = o
		goto h
	}
	f = 18376549
	D = 0
	E = C
i:
	if E&255 == 47 {
		goto j
	}
	q = D
k:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if F != 0 {
		f = f + 1
		D = q
		E = F
		goto i
	}
	r = q
h:
	G = r - 18376548 + 1
	H = 511
	if u(G) < u(H) {
		goto l
	}
	K = H
m:
	if r != 0 {
		goto n
	}
	g = 0
o:
	e = o
p:
	if g == e {
		goto q
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(L)
	if L != 0 {
		e = e + 1
		goto p
	}
q:
	h = c + g
	s = l1
	t = g ^ 511
r:
	if t == 0 {
		goto s
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		h = h + O
		s = s + O
		t = t + -1
		goto r
	}
t:
	w = 0
	P = 1
	ac = Fn43673(m, 18376512, c, w, P, P, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	am = *J(p.Add(a, base.MemoryEA(m, 0, 9958152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 8))) = am
	Fn14770(m, l0, c+520)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn43674(m, l0, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = af
u:
	ak = Fn23882(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	x = Q
	goto c
d:
	Q = 1
	goto u
a:
	ah = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn23882(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
b:
	return 0
g:
	A = 0
	Fn52178(m, 1041, A, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
f:
	z = 0
	Fn52178(m, 4085, z, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
j:
	q = f + -1
	goto k
l:
	K = G
	goto m
n:
	g = K
	goto o
s:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ab)
	goto t
}
func Fn44000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, d, r, s, t, w, e, x i
	var y, z, A, f, B, C, D i
	var E j
	_, _ = h, l
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 11000684
	*I(p.Add(a, v(u(l0))+16)) = 18216
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 10997772
	*I(p.Add(a, v(u(l0))+8)) = 18217
	base.MemoryFill(m, l0+24, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11000684
	*I(p.Add(a, v(u(b))+8)) = 18216
	*I(p.Add(a, u(b))) = 18217
	c = l0 + 8
	h = Fn43824(m, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn43822(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(b))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if f == 0 {
		goto c
	}
	B = *I(p.Add(a, u(b)))
	m.T0[f].(func(*base.Module, i))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return l0
b:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if d == 0 {
		goto e
	}
	r = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if e == 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[e].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, c, T, e, x, l, y, z, A, C, U, d, W, f, X, r i
	var Y, D, s, E, Z, F, aa, G, ab, H, ac, t, ad, ae, g, af i
	var K, n, L, N, O, P, o, w, ag, ah, h, ai, q, aj, ak, Q i
	var al, am, an, ao, ap, aq, R j
	_ = X
	S = m.G0
	c = S - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	Q = 0
d:
	m.G0 = c + 16
	return Q
c:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))))
	if T != 1 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+184))
	if e == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if x == 0 {
		goto g
	}
	l = x
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn44797(m, l+8)
	a = m.M
	Fn9058(m, l)
	a = m.M
	if y != 0 {
		l = y
		goto h
	}
g:
	z = *I(p.Add(a, u(e)))
	A = 0
	*I(p.Add(a, u(e))) = A
	if z == A {
		goto i
	}
	Fn9058(m, z)
	a = m.M
i:
	Fn9018(m, e, 44)
	a = m.M
f:
	C = 0
	*B(p.Add(a, v(u(l0))+480)) = b(C)
	*I(p.Add(a, v(u(l0))+184)) = C
e:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 482, 1))))
	if U != 1 {
		goto j
	}
	d = l0 + 192
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	X = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	r = f
l:
	if r == 0 {
		G = f
		goto m
	}
	Y = *I(p.Add(a, v(u(d))+8))
	if f < 0 {
		goto n
	}
	D = l0 + 200
o:
	s = D
	E = r << 2
p:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
	F = E + -4
	if F != 0 {
		s = s + 4
		E = F
		goto p
	}
	aa = *I(p.Add(a, v(u(d))+4))
	G = aa
m:
	if G < 0 {
		goto q
	}
	*I(p.Add(a, v(u(d))+4)) = 0
r:
	Fn44765(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = 18779
	al = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = al
	H = Fn44798(m, l0, l1, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if H != 0 {
		o = H
		goto b
	}
	t = Fn44773(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*B(p.Add(a, v(u(l0))+480)))
	if ae != 1 {
		o = t
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+184))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if af != 0 {
		o = t
		goto b
	}
	K = *I(p.Add(a, v(u(g))+12))
	if K == 0 {
		goto s
	}
	n = K
t:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn44797(m, n+8)
	a = m.M
	Fn9058(m, n)
	a = m.M
	if L != 0 {
		n = L
		goto t
	}
s:
	N = *I(p.Add(a, u(g)))
	O = 0
	*I(p.Add(a, u(g))) = O
	if N == O {
		goto u
	}
	Fn9058(m, N)
	a = m.M
u:
	Fn9018(m, g, 44)
	a = m.M
	P = 0
	*B(p.Add(a, v(u(l0))+480)) = b(P)
	*I(p.Add(a, v(u(l0))+184)) = P
	o = t
b:
	w = l0 + 8
	am = 0
	ag = m.G0
	ah = 16
	h = ag - ah
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(16), 8))), v(am))
	ai = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	if q != 0 {
		goto v
	}
w:
	aj = Fn9091(m, h, 0)
	a = m.M
	if aj != 0 {
		goto w
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	R = an*1000000 + ao
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = R
	m.G0 = h + 16
	Q = o
	goto d
k:
	r = W
	goto l
n:
	D = Y
	goto o
q:
	*I(p.Add(a, v(u(d))+12)) = 0
	goto r
a:
	return 0
v:
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6326, 1))) = b(ak)
	ap = *J(p.Add(a, v(u(q))+v(k[16])))
	aq = *J(p.Add(a, v(u(q))+v(k[17])))
	R = ap*1000000 + aq
	goto x
}
func Fn44802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, c, T, e, x, l, y, z, A, C, U, d, W, f, X, r i
	var Y, D, s, E, Z, F, aa, G, ab, H, ac, t, ad, ae, g, af i
	var K, n, L, N, O, P, o, w, ag, ah, h, ai, q, aj, ak, Q i
	var al, am, an, ao, ap, aq, R j
	_ = X
	S = m.G0
	c = S - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	Q = 0
d:
	m.G0 = c + 16
	return Q
c:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 481, 1))))
	if T != 1 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+188))
	if e == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if x == 0 {
		goto g
	}
	l = x
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn44797(m, l+8)
	a = m.M
	Fn9058(m, l)
	a = m.M
	if y != 0 {
		l = y
		goto h
	}
g:
	z = *I(p.Add(a, u(e)))
	A = 0
	*I(p.Add(a, u(e))) = A
	if z == A {
		goto i
	}
	Fn9058(m, z)
	a = m.M
i:
	Fn9018(m, e, 44)
	a = m.M
f:
	C = 0
	*B(p.Add(a, v(u(l0))+481)) = b(C)
	*I(p.Add(a, v(u(l0))+188)) = C
e:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 483, 1))))
	if U != 1 {
		goto j
	}
	d = l0 + 264
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	X = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	r = f
l:
	if r == 0 {
		G = f
		goto m
	}
	Y = *I(p.Add(a, v(u(d))+8))
	if f < 0 {
		goto n
	}
	D = l0 + 272
o:
	s = D
	E = r << 2
p:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
	F = E + -4
	if F != 0 {
		s = s + 4
		E = F
		goto p
	}
	aa = *I(p.Add(a, v(u(d))+4))
	G = aa
m:
	if G < 0 {
		goto q
	}
	*I(p.Add(a, v(u(d))+4)) = 0
r:
	Fn44765(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = 18780
	al = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = al
	H = Fn44798(m, l0, l1, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if H != 0 {
		o = H
		goto b
	}
	t = Fn44774(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*B(p.Add(a, v(u(l0))+481)))
	if ae != 1 {
		o = t
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+188))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if af != 0 {
		o = t
		goto b
	}
	K = *I(p.Add(a, v(u(g))+12))
	if K == 0 {
		goto s
	}
	n = K
t:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn44797(m, n+8)
	a = m.M
	Fn9058(m, n)
	a = m.M
	if L != 0 {
		n = L
		goto t
	}
s:
	N = *I(p.Add(a, u(g)))
	O = 0
	*I(p.Add(a, u(g))) = O
	if N == O {
		goto u
	}
	Fn9058(m, N)
	a = m.M
u:
	Fn9018(m, g, 44)
	a = m.M
	P = 0
	*B(p.Add(a, v(u(l0))+481)) = b(P)
	*I(p.Add(a, v(u(l0))+188)) = P
	o = t
b:
	w = l0 + 32
	am = 0
	ag = m.G0
	ah = 16
	h = ag - ah
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(16), 8))), v(am))
	ai = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	if q != 0 {
		goto v
	}
w:
	aj = Fn9091(m, h, 0)
	a = m.M
	if aj != 0 {
		goto w
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	R = an*1000000 + ao
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = R
	m.G0 = h + 16
	Q = o
	goto d
k:
	r = W
	goto l
n:
	D = Y
	goto o
q:
	*I(p.Add(a, v(u(d))+12)) = 0
	goto r
a:
	return 0
v:
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6326, 1))) = b(ak)
	ap = *J(p.Add(a, v(u(q))+v(k[16])))
	aq = *J(p.Add(a, v(u(q))+v(k[17])))
	R = ap*1000000 + aq
	goto x
}
func Fn45177(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, g, q, G, H, K, r, d, h, s, t, f, j, L, e i
	var w, x, N, c, O, P, Q, y, R, S, k, z, T, V, W, A i
	var l, n, X, o, C, D, Y, Z, aa, ab, ac i
	_, _, _, _ = G, L, T, ac
	E = m.G1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+468)), 0, 1))))
	if F != 0 {
		goto d
	}
	g = m.G1
	q = g + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8))) = 0
	*I(p.Add(a, u(q))) = g + 460
	G = Fn9051(m, 18842, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g+468)), 0, 1))) = b(K)
d:
	r = m.G1
	d = r + 456
	h = r + 460
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if s == 0 {
		goto b
	}
	t = h
	f = s
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	L = base.B2i32(u(j) < u(l0))
	if u(j) < u(l0) {
		goto f
	}
	e = f
g:
	if u(j) < u(l0) {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4)))
	if x != 0 {
		t = e
		f = x
		goto e
	}
	if e == h {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if u(N) <= u(l0) {
		c = e
		goto j
	}
b:
	c = h
j:
	O = Fn45172(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	y = Q + -1
	*I(p.Add(a, v(u(c))+20)) = y
	if y != 0 {
		goto c
	}
	R = m.G1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+468)), 0, 1))))
	if S != 0 {
		goto k
	}
	k = m.G1
	z = k + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 8))) = 0
	*I(p.Add(a, u(z))) = k + 460
	T = Fn9051(m, 18842, 0, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+468)), 0, 1))) = b(W)
k:
	A = *I(p.Add(a, v(u(c))+4))
	if A != 0 {
		goto l
	}
	l = c
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != X {
		l = n
		goto m
	}
	D = n
n:
	Y = *I(p.Add(a, u(d)))
	if Y != c {
		goto o
	}
	*I(p.Add(a, u(d))) = D
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = Z + -1
	aa = *I(p.Add(a, v(u(d))+4))
	Fn15374(m, aa, c)
	a = m.M
	Fn9018(m, c, 24)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), base.Ui32(i(1))))
c:
	return l0
a:
	return 0
f:
	e = t
	goto g
h:
	w = 4
	goto i
l:
	o = A
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if C != 0 {
		o = C
		goto p
	}
	D = o
	goto n
}
func Fn45178(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, g, q, H, K, L, r, d, h, s, t, f, j, N, e i
	var w, x, O, c, P, Q, R, y, S, T, k, z, U, V, W, A i
	var l, n, X, o, C, D, Y, Z, aa, ab, E i
	_, _, _ = H, N, U
	F = m.G1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+468)), 0, 1))))
	if G != 0 {
		goto d
	}
	g = m.G1
	q = g + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8))) = 0
	*I(p.Add(a, u(q))) = g + 460
	H = Fn9051(m, 18842, 0, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g+468)), 0, 1))) = b(L)
d:
	r = m.G1
	d = r + 456
	h = r + 460
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if s == 0 {
		goto b
	}
	t = h
	f = s
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = base.B2i32(u(j) < u(l0))
	if u(j) < u(l0) {
		goto f
	}
	e = f
g:
	if u(j) < u(l0) {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4)))
	if x != 0 {
		t = e
		f = x
		goto e
	}
	if e == h {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if u(O) <= u(l0) {
		c = e
		goto j
	}
b:
	c = h
j:
	P = Fn45174(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	y = R + 1
	*I(p.Add(a, v(u(c))+20)) = y
	if y != 0 {
		goto c
	}
	S = m.G1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+468)), 0, 1))))
	if T != 0 {
		goto k
	}
	k = m.G1
	z = k + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 8))) = 0
	*I(p.Add(a, u(z))) = k + 460
	U = Fn9051(m, 18842, 0, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+468)), 0, 1))) = b(W)
k:
	A = *I(p.Add(a, v(u(c))+4))
	if A != 0 {
		goto l
	}
	l = c
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != X {
		l = n
		goto m
	}
	D = n
n:
	Y = *I(p.Add(a, u(d)))
	if Y != c {
		goto o
	}
	*I(p.Add(a, u(d))) = D
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = Z + -1
	aa = *I(p.Add(a, v(u(d))+4))
	Fn15374(m, aa, c)
	a = m.M
	Fn9018(m, c, 24)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	E = 0
	base.AtomicStore32_8(m, ab, E, E)
c:
	return l0
a:
	return 0
f:
	e = t
	goto g
h:
	w = 4
	goto i
l:
	o = A
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if C != 0 {
		o = C
		goto p
	}
	D = o
	goto n
}
func Fn45636(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, D, E, F, G, H, n, K, o, c, L, d, N, q, O, j i
	var r, e, s, P, Q, f, R, t, S, T, w, U, V, W, X, x i
	var Y, y, z, g, A, Z, aa, h, ab, C i
	_ = N
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8272, 4)))
	n = l0 + 8272
	K = *I(p.Add(a, v(u(l0))+v(k[18])))
	if K < 0 {
		goto c
	}
	o = n
d:
	c = o
e:
	L = *I(p.Add(a, v(u(l0))+v(k[19])))
	d = *I(p.Add(a, v(u(l0))+v(k[18])))
	N = base.B2i32(d < 0)
	if d < 0 {
		goto f
	}
	q = n
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8276, 4)))
	if d < 0 {
		goto h
	}
	j = d
i:
	if c != q+j<<2 {
		goto j
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12928, 4)))
	if u(r) <= u(j) {
		h = 0
		goto b
	}
	e = r + -1
k:
	s = 1
	P = *I(p.Add(a, v(u(l0))+v(k[20])))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 10272, 1))))
	f = Fn45411(m, F, e, l0, (Q^-1)&s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		C = s
		goto l
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1508, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	w = m.T0[T].(func(*base.Module, i) i)(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(f)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	m.T0[W].(func(*base.Module, i))(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = base.B2i32(w != 0)
	if w != 0 {
		h = x
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+v(k[21])))
	y = *I(p.Add(a, v(u(l0))+v(k[18])))
	if y < 0 {
		goto m
	}
	z = y
n:
	if u(z) < u(e) {
		e = e + -1
		goto k
	}
	h = x
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12912, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12928, 4))) = ab
	C = h
l:
	return C
a:
	return 0
c:
	o = H
	goto d
o:
	h = 1
	goto b
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 6880, 8))) = 0
	A = 0
	*B(p.Add(a, v(u(g))+v(k[22]))) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6936, 1))) = b(A)
	Z = Fn45709(m, g, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = c + 4
		goto e
	}
	goto o
f:
	q = L
	goto g
h:
	j = O
	goto i
m:
	z = Y
	goto n
}
func Fn46000(m *base.Module, l0 int32) {
	a := m.M
	var E, e, c, F, d, o, q, r, f, s, t, w, x, b, G, y i
	var H, K, z, g, A, B, h, L, N, C, k, l, O, D, P i
	var n j
	E = m.G0
	e = E - 32
	m.G0 = e
	c = Fn9012(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = n
	*I(p.Add(a, u(c))) = 11020812
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(d) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	D = d + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = e + 32
	return
a:
	return
d:
	Fn46008(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, u(l0)))
	r = (d - q) >> 2
	f = r + 1
	if 1073741824 <= u(f) {
		goto d
	}
	s = o - q
	t = s >> 1
	if u(f) < u(t) {
		goto e
	}
	w = f
f:
	if u(s) < 2147483644 {
		goto g
	}
	x = 1073741823
h:
	b = Fn46006(m, e+12, x, r, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = c
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	g = K - z
	A = H - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, g)
i:
	B = y + 4
	*I(p.Add(a, v(u(l0))+4)) = B
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+8)) = h
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = h
	C = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if C == k {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, O-l)
	a = m.M
k:
	D = B
	goto c
e:
	w = t
	goto f
g:
	x = w
	goto h
}
func Fn46001(m *base.Module, l0 int32) {
	a := m.M
	var E, e, c, F, d, o, q, r, f, s, t, w, x, b, G, y i
	var H, K, z, g, A, B, h, L, N, C, k, l, O, D, P i
	var n j
	E = m.G0
	e = E - 32
	m.G0 = e
	c = Fn9012(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = n
	*I(p.Add(a, u(c))) = 11020932
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(d) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	D = d + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = e + 32
	return
a:
	return
d:
	Fn46008(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, u(l0)))
	r = (d - q) >> 2
	f = r + 1
	if 1073741824 <= u(f) {
		goto d
	}
	s = o - q
	t = s >> 1
	if u(f) < u(t) {
		goto e
	}
	w = f
f:
	if u(s) < 2147483644 {
		goto g
	}
	x = 1073741823
h:
	b = Fn46006(m, e+12, x, r, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = c
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	g = K - z
	A = H - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, g)
i:
	B = y + 4
	*I(p.Add(a, v(u(l0))+4)) = B
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+8)) = h
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = h
	C = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if C == k {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, O-l)
	a = m.M
k:
	D = B
	goto c
e:
	w = t
	goto f
g:
	x = w
	goto h
}
func Fn46002(m *base.Module, l0 int32) {
	a := m.M
	var E, e, c, F, d, o, q, r, f, s, t, w, x, b, G, y i
	var H, K, z, g, A, B, h, L, N, C, k, l, O, D, P i
	var n j
	E = m.G0
	e = E - 32
	m.G0 = e
	c = Fn9012(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = n
	*I(p.Add(a, u(c))) = 11021004
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(d) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	D = d + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = e + 32
	return
a:
	return
d:
	Fn46008(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, u(l0)))
	r = (d - q) >> 2
	f = r + 1
	if 1073741824 <= u(f) {
		goto d
	}
	s = o - q
	t = s >> 1
	if u(f) < u(t) {
		goto e
	}
	w = f
f:
	if u(s) < 2147483644 {
		goto g
	}
	x = 1073741823
h:
	b = Fn46006(m, e+12, x, r, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = c
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	g = K - z
	A = H - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, g)
i:
	B = y + 4
	*I(p.Add(a, v(u(l0))+4)) = B
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+8)) = h
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = h
	C = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if C == k {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, O-l)
	a = m.M
k:
	D = B
	goto c
e:
	w = t
	goto f
g:
	x = w
	goto h
}
func Fn46003(m *base.Module, l0 int32) {
	a := m.M
	var E, e, c, F, d, o, q, r, f, s, t, w, x, b, G, y i
	var H, K, z, g, A, B, h, L, N, C, k, l, O, D, P i
	var n j
	E = m.G0
	e = E - 32
	m.G0 = e
	c = Fn9012(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = n
	*I(p.Add(a, u(c))) = 11021076
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(d) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	D = d + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = e + 32
	return
a:
	return
d:
	Fn46008(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, u(l0)))
	r = (d - q) >> 2
	f = r + 1
	if 1073741824 <= u(f) {
		goto d
	}
	s = o - q
	t = s >> 1
	if u(f) < u(t) {
		goto e
	}
	w = f
f:
	if u(s) < 2147483644 {
		goto g
	}
	x = 1073741823
h:
	b = Fn46006(m, e+12, x, r, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = c
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	g = K - z
	A = H - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, g)
i:
	B = y + 4
	*I(p.Add(a, v(u(l0))+4)) = B
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+8)) = h
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = h
	C = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if C == k {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, O-l)
	a = m.M
k:
	D = B
	goto c
e:
	w = t
	goto f
g:
	x = w
	goto h
}
func Fn46004(m *base.Module, l0 int32) {
	a := m.M
	var E, e, c, F, d, o, q, r, f, s, t, w, x, b, G, y i
	var H, K, z, g, A, B, h, L, N, C, k, l, O, D, P i
	var n j
	E = m.G0
	e = E - 32
	m.G0 = e
	c = Fn9012(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = n
	*I(p.Add(a, u(c))) = 11021152
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(d) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	D = d + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = e + 32
	return
a:
	return
d:
	Fn46008(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, u(l0)))
	r = (d - q) >> 2
	f = r + 1
	if 1073741824 <= u(f) {
		goto d
	}
	s = o - q
	t = s >> 1
	if u(f) < u(t) {
		goto e
	}
	w = f
f:
	if u(s) < 2147483644 {
		goto g
	}
	x = 1073741823
h:
	b = Fn46006(m, e+12, x, r, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = c
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	g = K - z
	A = H - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, g)
i:
	B = y + 4
	*I(p.Add(a, v(u(l0))+4)) = B
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+8)) = h
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = h
	C = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if C == k {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, O-l)
	a = m.M
k:
	D = B
	goto c
e:
	w = t
	goto f
g:
	x = w
	goto h
}
func Fn46333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, k, l, n, o, d, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, f, g, H, J, K, L i
	var N, O j
	_, _, _, _ = z, C, H, K
	h = m.G0
	c = h - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*I(p.Add(a, v(u(c))+72)) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+24)) = e
	base.MemoryFill(m, c+28, i(0), i(40))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, v(u(c))+68)) = k
	*I(p.Add(a, v(u(e))+184)) = c + 24
	*I(p.Add(a, v(u(c))+20)) = 0
	l = Fn46334(m, l0, l1, 2, c+76)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto c
	}
	f = 1
	g = 0
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	H = Fn46843(m, c+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn46335(m, c+72)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = c + 80
	return f
e:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(d)))
	Fn9058(m, F)
	a = m.M
f:
	G = *I(p.Add(a, v(u(c))+20))
	f = r
	g = base.B2i32(G != 0)
	goto d
b:
	y = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn46843(m, c+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn46335(m, c+72)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return 0
c:
	o = *I(p.Add(a, v(u(l0))+1028))
	d = Fn11138(m, c+8, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn46840(m, o, d, c+20)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto e
	}
	t = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(d)))
	Fn9058(m, x)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
}
func Fn46922(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var n, c, d, g, h, o, q, k, r, f, s, t, e, w, x, y i
	var l, z, A, C, D, E, F i
	var G j
	_, _ = C, E
	n = m.G0
	c = n - 80
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = l1
	*I(p.Add(a, v(u(c))+56)) = 11027292
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+4)) = l0
	base.MemoryFill(m, c+8, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	h = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+48)) = q
	*I(p.Add(a, v(u(l0))+184)) = c + 4
	*B(p.Add(a, v(u(c))+3)) = b(h)
	*B(p.Add(a, v(u(c))+2)) = b(h)
	k = Fn46917(m, l0, c+56, c+52, c+3, c+2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+52))
	if f != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
b:
	*I(p.Add(a, v(u(d))+1764)) = g
	E = Fn46843(m, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	m.G0 = c + 80
	return k
a:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = g
	C = Fn46843(m, c+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
c:
	return 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 192, 4)))
	e = m.T0[t].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e != 0 {
		goto e
	}
	l = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l
	Fn46851(m, l0, c+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	l = e + y
	goto f
}
func Fn46979(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var n, c, d, g, h, o, q, k, r, f, s, t, e, w, x, y i
	var l, z, A, C, D, E, F i
	var G j
	_, _ = C, E
	n = m.G0
	c = n - 80
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = l1
	*I(p.Add(a, v(u(c))+56)) = 11027292
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+4)) = l0
	base.MemoryFill(m, c+8, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	h = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+48)) = q
	*I(p.Add(a, v(u(l0))+184)) = c + 4
	*B(p.Add(a, v(u(c))+3)) = b(h)
	*B(p.Add(a, v(u(c))+2)) = b(h)
	k = Fn46976(m, l0, c+56, c+52, c+3, c+2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+52))
	if f != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
b:
	*I(p.Add(a, v(u(d))+1764)) = g
	E = Fn46843(m, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	m.G0 = c + 80
	return k
a:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = g
	C = Fn46843(m, c+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
c:
	return 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	e = m.T0[t].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e != 0 {
		goto e
	}
	l = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l
	Fn46851(m, l0, c+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	l = e + y
	goto f
}
func Fn47101(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var g, w, c, x, y, h, k, z, A, l, n, o, C, D, d, E i
	var F, q, G, H, J, K, L, e, N, O, r, P, Q, R, T, U i
	var V, s, W, X, t, Y, Z, aa, ab, ac, ad, f i
	var ae j
	_, _ = U, ac
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = g
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, u(l3)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(l3))+4)) = h
e:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(l4)))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(l4))+4)) = l
g:
	o = 1
	C = Fn47098(m, l0, l1, l2, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		f = o
		goto b
	}
	d = *I(p.Add(a, v(u(c))+12))
	if d == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-148)), 0, 4)))
	q = d + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	ae = m.T0[H].(func(*base.Module, i) j)(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn46900(m, l0, ae, c+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		f = o
		goto b
	}
	e = *I(p.Add(a, v(u(c))+8))
	if e == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	r = e + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12400(m, l3, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-48)), 0, 4)))
	t = s + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn12400(m, l4, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	f = 0
b:
	m.G0 = c + 16
	return f
d:
	k = 0
	*B(p.Add(a, v(u(l3))+11)) = b(k)
	*B(p.Add(a, u(l3))) = b(k)
	goto e
f:
	n = 0
	*B(p.Add(a, v(u(l4))+11)) = b(n)
	*B(p.Add(a, u(l4))) = b(n)
	goto g
a:
	return 0
}
func Fn47865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, e, A, B, f, C, D, E i
	var F, G, c, H, J, g, h, K, L, N, O, l, P, Q, n, R i
	var S, T, U, V, W, X, Y, o, Z, aa, ab, ac, d i
	var ad j
	_, _ = X, ab
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto d
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47866(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = q
c:
	m.G0 = b + 256
	return d
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	e = l1 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn51702(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = b
	K = Fn47146(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		o = 1
		goto f
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	l = l1 + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	n = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	o = U
f:
	Z = *I(p.Add(a, v(u(l0))+v(k[23])))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = aa
	ab = Fn47150(m, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	W = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn47150(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, e, A, B, f, C, D, E i
	var F, G, c, H, J, g, h, K, L, N, O, l, P, Q, n, R i
	var S, T, U, V, W, X, Y, o, Z, aa, ab, ac, d i
	var ad j
	_, _ = X, ab
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto d
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47900(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = q
c:
	m.G0 = b + 256
	return d
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	e = l1 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50490(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = b
	K = Fn47146(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		o = 1
		goto f
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	l = l1 + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	n = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	o = U
f:
	Z = *I(p.Add(a, v(u(l0))+v(k[23])))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = aa
	ab = Fn47150(m, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	W = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn47150(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, e, A, B, f, C, D, E i
	var F, G, c, H, J, g, h, K, L, N, O, l, P, Q, n, R i
	var S, T, U, V, W, X, Y, o, Z, aa, ab, ac, d i
	var ad j
	_, _ = X, ab
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto d
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47902(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = q
c:
	m.G0 = b + 256
	return d
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	e = l1 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50490(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = b
	K = Fn47146(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		o = 1
		goto f
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	l = l1 + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	n = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	o = U
f:
	Z = *I(p.Add(a, v(u(l0))+v(k[23])))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = aa
	ab = Fn47150(m, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	W = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn47150(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, e, A, B, f, C, D, E i
	var F, G, c, H, J, g, h, K, L, N, O, l, P, Q, n, R i
	var S, T, U, V, W, X, Y, o, Z, aa, ab, ac, d i
	var ad j
	_, _ = X, ab
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto d
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47904(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = q
c:
	m.G0 = b + 256
	return d
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	e = l1 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50490(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = b
	K = Fn47146(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		o = 1
		goto f
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	l = l1 + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	n = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	o = U
f:
	Z = *I(p.Add(a, v(u(l0))+v(k[23])))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = aa
	ab = Fn47150(m, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	W = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn47150(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, f, e, t, w, x, y, z, A, g, C, D, E, F, G i
	var H, h, K, L, N, O, P, Q, k, R, d, T, l, V, n, W i
	var X, Y, Z, aa, o, c, ab, q, r, ac, ad i
	var ae, af j
	_, _, _, _ = E, N, T, Y
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = s + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = f
	*I(p.Add(a, v(u(b))+340)) = f
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if t&1 == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 152, 4)))
	m.T0[x].(func(*base.Module, i))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, v(u(b))+48))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<2)), 0, 4)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, g, ae, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+48))
	H = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G+H<<2)), 0, 4)))
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, h, af, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+48))
	Q = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(P+Q<<2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	T = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	l = l0 + 36
d:
	V = *I(p.Add(a, v(u(l0))+40))
	if d < 0 {
		goto e
	}
	n = d
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, k, l, n, 15060140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+160))
	o = *I(p.Add(a, v(u(l0))+4))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = o
	q = aa + o*112
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = r
	ac = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, ac, q, r)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return c
	}
a:
	return 0
c:
	l = R
	goto d
e:
	n = V
	goto f
}
func Fn51577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, K, c, L, N, O, e, P, Q, R, r, f, s, t, T i
	var o, l, w, x, y, U, V, W, X, g, Y, Z, aa, z, j, A i
	var C, ab, q, n, D, E, F, ac, ad, ae, af, ag, ah i
	G = m.G0
	d = G - 16
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16235(m, 424, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
c:
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if N != 2 {
		goto d
	}
	Fn46722(m, d+4, 16043996, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = c + 20
	P = 3
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	if R < 0 {
		goto e
	}
	r = d + 4
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(P)
	f = 0
g:
	s = e + f
	if f == 192 {
		goto h
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+7)), 0, 1))) = b(t)
	if t != 0 {
		f = f + 1
		goto g
	}
i:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	o = 0
	l = f + 8
j:
	w = e + l
	if o == 192 {
		goto k
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[24]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	y = 1
	if x != 0 {
		o = o + y
		l = l + y
		goto j
	}
l:
	V = l + -5
	*H(p.Add(a, u(e))) = h(V)
	W = i(*H(p.Add(a, v(u(e))+2)))
	X = l - W + -8
	*H(p.Add(a, v(u(e))+4)) = h(X)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 4294967296
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = 559
	*I(p.Add(a, v(u(c))+416)) = 511951
	*I(p.Add(a, v(u(c))+16)) = 0
	ag = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < ag {
		goto b
	}
	ah = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, ah)
	a = m.M
b:
	m.G0 = d + 16
	return c
a:
	return 0
d:
	g = c + 20
	Y = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aa < 0 {
		goto m
	}
	z = l1
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(Y)
	j = 0
o:
	A = g + j
	if j == 192 {
		goto p
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+7)), 0, 1))) = b(C)
	if C != 0 {
		j = j + 1
		goto o
	}
q:
	*H(p.Add(a, v(u(g))+2)) = h(j)
	q = 0
	n = j + 8
r:
	D = g + n
	if q == 192 {
		goto s
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[24]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	F = 1
	if E != 0 {
		q = q + F
		n = n + F
		goto r
	}
t:
	ad = n + -5
	*H(p.Add(a, u(g))) = h(ad)
	ae = i(*H(p.Add(a, v(u(g))+2)))
	af = n - ae + -8
	*H(p.Add(a, v(u(g))+4)) = h(af)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = 562
	*I(p.Add(a, v(u(c))+416)) = 511951
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, u(c))) = 4294967296
	goto b
e:
	r = Q
	goto f
h:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+7)), 0, 1))) = b(T)
	goto i
k:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(U)
	goto l
m:
	z = Z
	goto n
p:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+7)), 0, 1))) = b(ab)
	goto q
s:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ac)
	goto t
}
func Fn52052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, r, s, t, w, x, f, y, g, h, z, c, S, T, A i
	var j, B, C, D, E, F, G, l, H, n, J, K, d, V, L, N i
	var O, P, o, Q, R, q, W i
	b = 16
	e = 5
e:
	r = e + -1
	s = b + -4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[25]))), 0, 4)))
	if u(l1) < u(t) {
		b = s
		e = r
		goto e
	}
	w = l1 - t
	x = l0 + s
	if e+-2 < 1 {
		G = w
		l = x
		goto f
	}
	f = w
	y = r
	g = b + 11140556
	h = x
g:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if z != 0 {
		j = z
		goto a
	}
	c = Fn52206(m, 1024, 48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	T = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(T), base.Ui32(c)))
	if A != 0 {
		goto h
	}
	j = c
a:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = base.I32_div_u_s(f, B)
	D = f - C*B
	E = j + C<<2
	F = y + -1
	if 1 < F {
		f = D
		y = F
		g = g + -4
		h = E
		goto g
	}
	G = D
	l = E
f:
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if H != 0 {
		q = H
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = 4
	if u(J) < u(n) {
		goto i
	}
	K = J
j:
	d = Fn52206(m, n<<8+K, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	L = d + 4
	N = *I(p.Add(a, v(u(l0))+16))
	O = base.I32_rem_u_s(L, N)
	if O != 0 {
		goto k
	}
	P = 0
l:
	o = L + P
	*I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4))) = d
	Q = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(Q), base.Ui32(o)))
	if R == Q {
		q = o
		goto d
	}
	Fn9058(m, d)
	a = m.M
	q = R
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	return q + W*G
c:
	return 0
b:
	return 0
h:
	Fn9058(m, c)
	a = m.M
	j = A
	goto a
i:
	K = n
	goto j
k:
	P = N - O
	goto l
}
func Fn52374(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	a := m.M
	var am, c, F, G, K, an, L, N, O, P, Q, ao, ap, R, aq, o i
	var ar, g, S, q, T, as, r, U, s, at, au, V, W, av, t, aw i
	var k, X, w, Y, ax, x, Z, y, ay, az, aA i
	var aB, l, z, aa, n, A, aC, ab, C, d, e, ac, ad, ae, D, af j
	var ag, f, ah, ai, aj, E, ak, al j
	am = m.G0
	c = am - 528
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	G = 1
	if u(G) < u(F) {
		goto b
	}
	K = G
c:
	an = *I(p.Add(a, v(u(l1))+24))
	L = an&127 + -3
	if 5 < u(L) {
		l = 0
		goto d
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 11143848, 8)))
	l = aB
d:
	if 1 <= l0 {
		goto e
	}
	O = 0
	n = l0
f:
	P = base.B2i32(l < n) | O
	if n < l {
		goto g
	}
	A = l
h:
	aC = base.I64_rem_u_s(A, base.I64_extend_i32_s(K))
	ab = A - aC
	C = *J(p.Add(a, v(u(l1))+40))
	if ab < C {
		goto i
	}
	Q = P
	d = ab
j:
	if l2 == 0 {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(l0 != d))
a:
	m.G0 = c + 528
	return d
b:
	K = F
	goto c
e:
	z = *J(p.Add(a, v(u(l1))+48))
	N = base.B2i32(v(z) < v(l0)) & base.B2i32(z != 0)
	if N != 0 {
		goto l
	}
	aa = l0
m:
	O = N
	n = aa
	goto f
l:
	aa = z
	goto m
i:
	Q = base.B2i32(l0 < C) | P
	d = C
	goto j
g:
	A = n
	goto h
k:
	if Q&1 == 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	ap = *I(p.Add(a, u(l1)))
	R = c + 272
	aq = m.G0
	o = aq - 16
	m.G0 = o
	if -1 < l0 {
		e = l0
		g = R
		goto n
	}
	ar = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ar)
	e = 0 - l0
	g = c + 273
n:
	S = Fn65655(m, o+15, e)
	a = m.M
	q = g + S
	if S&1 != 0 {
		goto o
	}
	r = q
	ae = e
p:
	if u(r) <= u(g) {
		goto q
	}
	U = r
	D = ae
r:
	s = U + -2
	af = 100
	ag = base.I64_div_u_s(D, af)
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(D-ag*af)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(at)
	if u(g) < u(s) {
		U = s
		D = ag
		goto r
	}
q:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(au)
	m.G0 = o + 16
	V = 16
	W = c + V
	av = m.G0
	t = av - V
	m.G0 = t
	if -1 < d {
		f = d
		k = W
		goto s
	}
	aw = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(aw)
	f = 0 - d
	k = c + 17
s:
	X = Fn65655(m, t+15, f)
	a = m.M
	w = k + X
	if X&1 != 0 {
		goto t
	}
	x = w
	aj = f
u:
	if u(x) <= u(k) {
		goto v
	}
	Z = x
	E = aj
w:
	y = Z + -2
	ak = 100
	al = base.I64_div_u_s(E, ak)
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(E-al*ak)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(ay)
	if u(k) < u(y) {
		Z = y
		E = al
		goto w
	}
v:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(az)
	m.G0 = t + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 16
	*I(p.Add(a, v(u(c))+4)) = c + 272
	m.T0[ao].(func(*base.Module, i, i, i))(m, 2, 80, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto x
	}
	goto a
o:
	T = q + -1
	ac = 10
	ad = base.I64_div_u_s(e, ac)
	as = base.I32_wrap_i64(e-ad*ac) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(as)
	r = T
	ae = ad
	goto p
t:
	Y = w + -1
	ah = 10
	ai = base.I64_div_u_s(f, ah)
	ax = base.I32_wrap_i64(f-ai*ah) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(ax)
	x = Y
	aj = ai
	goto u
x:
	return 0
}
func Fn52668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, g, e, q, K, d, h, j, r, L, k, s, t, w, l i
	var f, N, O, P, x, y, z, A, Q, C, n, o, R, D, E, F i
	var G, S i
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if u(H-c) < u(l3) {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+4))
	e = g - c
	if u(l3) <= u(e) {
		goto d
	}
	q = l1 + e
	if g == c {
		d = g
		goto e
	}
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, c, l1, e)
f:
	K = *I(p.Add(a, v(u(l0))+4))
	d = K
e:
	if q == l2 {
		w = d
		goto g
	}
	h = d
	j = q
	r = d
h:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(L)
	k = 1
	s = r + k
	t = j + k
	if t != l2 {
		h = h + k
		j = t
		r = s
		goto h
	}
	w = s
g:
	*I(p.Add(a, v(u(l0))+4)) = d + (w - d)
	return
c:
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, f, N-f)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
i:
	if l3 <= -1 {
		goto j
	}
	O = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, u(l0)))
	x = O - P
	y = x << 1
	if u(l3) < u(y) {
		goto k
	}
	z = l3
l:
	if u(x) < 1073741823 {
		goto m
	}
	A = 2147483647
n:
	Fn43584(m, l0, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	if l1 == l2 {
		G = C
		goto o
	}
	n = l1
	o = C
p:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(R)
	D = 1
	E = o + D
	F = n + D
	if F != l2 {
		n = F
		o = E
		goto p
	}
	G = E
o:
	*I(p.Add(a, v(u(l0))+4)) = G
	return
d:
	l = l2 - l1
	if l2 == l1 {
		goto b
	}
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l1, l)
b:
	*I(p.Add(a, v(u(l0))+4)) = c + l
	return
j:
	Fn43585(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = y
	goto l
m:
	A = z
	goto n
a:
	return
}
func Fn52816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d j
	var f, c, g i
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = 9958364
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = e
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = e
	base.MemoryFill(m, l0+80, i(0), i(36))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 4))) = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = d
	*I(p.Add(a, v(u(l0))+280)) = 8
	*J(p.Add(a, v(u(l0))+272)) = 274877907008
	*B(p.Add(a, v(u(l0))+264)) = b(c)
	*I(p.Add(a, v(u(l0))+260)) = c
	*B(p.Add(a, v(u(l0))+257)) = b(c)
	*I(p.Add(a, v(u(l0))+248)) = c
	*I(p.Add(a, v(u(l0))+240)) = c
	*I(p.Add(a, v(u(l0))+220)) = c
	*J(p.Add(a, v(u(l0))+144)) = -4616189618054758400
	*J(p.Add(a, v(u(l0))+284)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4))) = c
	*J(p.Add(a, v(u(l0))+392)) = d
	*I(p.Add(a, v(u(l0))+384)) = c
	*I(p.Add(a, v(u(l0))+368)) = c
	*J(p.Add(a, v(u(l0))+360)) = d
	*I(p.Add(a, v(u(l0))+304)) = 64
	base.MemoryFill(m, l0+312, i(0), i(44))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = g
	*B(p.Add(a, v(u(l0))+464)) = b(g)
	*J(p.Add(a, v(u(l0))+456)) = 2
	return l0
}
func Fn53936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, y, d, z, A, j, k, C, c, b, l, D, n i
	var E, F, o, q, G, H, J, r, s, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = 1
	g = e & f
	h = i(u(e)>>(uint(f)%32)) & 15
	if h == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if u(i(512)<<(uint(h)%32)&130048) < u(y&131071) {
		d = 2
		goto d
	}
c:
	d = 6 - g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	if g == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	j = i(u(z&1023+7) >> 3)
f:
	k = j + d
	*I(p.Add(a, u(l4))) = k
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if C&4 == 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = k + 1
g:
	c = 0
	b = 1
a:
	l = b + -1
	D = *I(p.Add(a, v(u(l1))+40))
	n = i(u(D)>>10) & 1023
	if u(n) <= u(l) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	Fn53934(m, l0, l1, E+c, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	o = *I(p.Add(a, u(l4)))
	if u(l2) <= u(o) {
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+32))
	if q&4096 != 0 {
		t = 1
		goto i
	}
	if q&64 == 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(l1))+36))
	s = i(u(G) >> 13)
k:
	t = s & 1023
i:
	w = b + 1
	x = c + 12
	if u(o+4) < u(l3) {
		c = x
		b = w
		goto a
	}
	if b != t {
		c = x
		b = w
		goto a
	}
b:
	return base.B2i32(u(l) < u(n))
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	j = i(u(A)>>9) & 2046
	goto f
h:
	return 0
j:
	H = *I(p.Add(a, v(u(l1))+40))
	J = i(*B(p.Add(a, v(u(l1))+47)))
	if J&4 != 0 {
		goto l
	}
	r = 10
m:
	s = i(u(H) >> (uint(r) % 32))
	goto k
l:
	r = 20
	goto m
}
func Fn53998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, L, d, q, r, s, N, l, e, n, O, f, g, t, h, w i
	var x, o, y, z, A i
	var c, C, D, E, F, G, H, K j
	k = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = k
	*J(p.Add(a, v(u(d))+4)) = 0
	q = 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn53971(m, d+q, r, s, (s-r)>>(uint(q)%32))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(d))+8))
	e = *I(p.Add(a, v(u(d))+4))
	if l == e {
		goto b
	}
	n = (l - e) >> 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(n)
	O = 1
	*B(p.Add(a, u(l2))) = b(O)
	f = l2 + 2
	g = e
	t = n
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = 24
	x = 65280
	o = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = h<<(uint(w)%32) | h&x<<(uint(o)%32) | (i(u(h)>>(uint(o)%32))&x | i(u(h)>>(uint(w)%32)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 8)))
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	K = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 8))) = c<<(uint(C)%64) | c&D<<(uint(E)%64) | (c&F<<(uint(G)%64) | c&H<<(uint(K)%64)) | (j(v(c)>>(uint(K)%64))&H | j(v(c)>>(uint(G)%64))&F | (j(v(c)>>(uint(E)%64))&D | j(v(c)>>(uint(C)%64))))
	y = t + -1
	if y != 0 {
		f = f + 12
		g = g + 16
		t = y
		goto c
	}
	z = n*12 | 2
d:
	Fn9058(m, e)
	a = m.M
	A = z
e:
	m.G0 = d + 16
	return A
a:
	return 0
b:
	if l == 0 {
		A = k
		goto e
	}
	z = k
	goto d
}
func Fn54578(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, s, c, d, k, t, f, l, n, g, h, o, q, w, x i
	var y, z, A, B, C, D, r, E, F i
	var G, H j
	_ = y
	e = m.G0
	b = Fn9055(m, 272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = c << 3
	k = Fn9055(m, d+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = d
	f = k + 16
	if d == 0 {
		goto b
	}
	l = (d+-1)&-8 + 8
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, f, i(0), l)
b:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = n
	*I(p.Add(a, v(u(b))+136)) = n
	*I(p.Add(a, v(u(b))+64)) = f
	*I(p.Add(a, v(u(b))+68)) = c + -1
	if u(c) < 2 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	g = f
	h = 0
e:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(h))
	o = h + 1
	if c != o {
		g = g + 8
		h = o
		goto e
	}
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(136), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(204), 4))), u(q))
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9706628
	Fn9040(m, r, 9706744, 3542)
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
c:
	Fn58989(m, 1454960, 339206, 47)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto f
	}
	x = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	if x != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = e
	y = Fn9042(m, i(G))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9043(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		{
			m.ExcTag = u(B)
			m.ExcVals[0] = v(H)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, d, j, k, l, n, o, b, q, r, s, f, t, g, w i
	var x, y, z, e, A, B, C, D, E, F, G, H, J, K i
	_ = y
	h = m.G0
	c = h - 672
	m.G0 = c
	d = Fn57816(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l != 1 {
		goto d
	}
	if l0 != 0 {
		b = l0
		goto e
	}
	n = Fn58867(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = 165251
	Fn57828(m, d, 498966, 23228, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn54699(m, l1, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57829(m, d, 1, 404565, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn54700(m, l1, d, 1022504)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn54701(m, b, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn57887(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 10 {
		goto f
	}
	y = Fn54703(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Fn9451(m, A, B, C, 23229)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if l0 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4))) = b
	Fn58874(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn58876(m, c+668)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	m.G0 = c + 672
	return g
a:
	return 0
d:
	Fn58989(m, 938210, 504776, 1000)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 205048, 504776, 999)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58913(m, b, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn58777(m, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, g, E, h, F, k, l, G, n, H, K, f, o, q, L i
	var r, d, s, N, O, t, w, P, Q i
	var c, x, y, z, A, B, C, D j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(g) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, v(u(b))+4))
	f = e
	o = E
c:
	*I(p.Add(a, v(u(b))+8)) = f + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	r = o + L*f
	d = q
	s = 1
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if N == -1 {
		goto f
	}
	if s&1 == 0 {
		goto g
	}
	O = *I(p.Add(a, v(u(d))+12))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = t
	c = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	*J(p.Add(a, u(r))) = c<<(uint(x)%64) | c&y<<(uint(z)%64) | (c&A<<(uint(B)%64) | c&C<<(uint(D)%64)) | (j(v(c)>>(uint(D)%64))&C | j(v(c)>>(uint(B)%64))&A | (j(v(c)>>(uint(z)%64))&y | j(v(c)>>(uint(x)%64))))
	w = *I(p.Add(a, v(u(d))+8))
	if w != 0 {
		d = w
		s = t
		goto e
	}
d:
	return 1
b:
	h = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = g << 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	n = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, h, F, k*e, k*l)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*I(p.Add(a, v(u(b))+12)) = l
		*I(p.Add(a, v(u(b))+4)) = n
		K = *I(p.Add(a, v(u(b))+8))
		f = K
		o = n
		goto c
	}
a:
	return 0
g:
	Fn58989(m, 0, 504776, 979)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 869532, 504776, 969)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55189(m *base.Module, l0 int32, l1 int32) int32 {
	var g u
	a := m.M
	var B, c, C, o, D, q, E, f, F, b, G, H, h, r, s, t i
	var K, w, L, N, d, O, P, Q, R, S, x, T, e, V, W, X i
	var k, y i
	var l, z, Y, n, A, Z j
	_, _ = E, L
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	if o == 10 {
		goto e
	}
	Fn9058(m, l1)
	a = m.M
	y = o
f:
	m.G0 = c + 16
	return y
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = D + 32
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(812), 4))), base.Ui32(q)))
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 792, 4)))
h:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(136), 4)))))
	b = F
i:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	h = G + H&b<<3
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if r != b {
		goto j
	}
	s = b + 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(136), 4))), base.Ui32(b), base.Ui32(s)))
	if t == b {
		goto k
	}
	b = t
	goto i
a:
	y = k
	goto f
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(s))
b:
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(812), 4)))))
	if 1000001 <= u(R) {
		goto l
	}
	k = 10
	goto a
m:
	K = *I(p.Add(a, v(u(l0))+664))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4)))))
	if w == 10 {
		goto n
	}
	Fn9058(m, l1)
	a = m.M
	L = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(812), 4))), base.Ui32(q)))
	k = w
	goto a
j:
	if b <= r {
		goto h
	}
	goto m
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1000000
	N = m.G0
	d = N - 16
	m.G0 = d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if l < 1 {
		goto c
	}
	z = base.I64_div_u_s(l, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = z
	Y = z*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(Y)
	O = m.G1
o:
	P = Fn9094(m, d, d)
	a = m.M
	if P != -1 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+28)), 0, 4)))
	if Q == 27 {
		goto o
	}
c:
	m.G0 = d + 16
	goto g
l:
	S = *I(p.Add(a, v(u(l0))+664))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4)))))
	if x != 10 {
		k = x
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1000000
	T = m.G0
	e = T - 16
	m.G0 = e
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if n < 1 {
		goto d
	}
	A = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = A
	Z = A*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(Z)
	V = m.G1
p:
	W = Fn9094(m, e, e)
	a = m.M
	if W != -1 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+28)), 0, 4)))
	if X == 27 {
		goto p
	}
d:
	m.G0 = e + 16
	goto b
	goto b
}
func Fn55582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, d, r, s, e, t, f, g, w, x, h, y, z, A i
	var C, D, E, F, G, H, K, l i
	var L, N, n, O j
	_ = G
	o = m.G0
	c = o - 64
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 128
	l = l0 + 8
c:
	m.G0 = c + 64
	return l
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 353
	*I(p.Add(a, v(u(c))+16)) = 338043
	L = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = L
	Fn52839(m, d+20, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	e = *I(p.Add(a, v(u(l0))+v(k[26])))
	if e != 0 {
		goto d
	}
	f = 0
	n = 0
e:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(g)
	*I(p.Add(a, v(u(c))+52)) = f
	*J(p.Add(a, v(u(c))+40)) = n
	*J(p.Add(a, v(u(c))+20)) = 4294967330
	w = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(c))+48)) = w
	O = *J(p.Add(a, v(u(l0))+160))
	*J(p.Add(a, v(u(c))+32)) = O
	x = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, v(u(c))+16)) = x
	h = l0 + 136
	Fn55519(m, c+16, h, l0+140, g, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = z
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), u(A))
	C = base.AtomicLoad32_8u(m, d, i(48))
	if C != 1 {
		goto f
	}
	D = 0
	base.AtomicStore32_8(m, d, i(48), D)
	E = *I(p.Add(a, v(u(d))+24))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = H + 1
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = K
	goto c
a:
	return 0
d:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	f = t
	n = N
	goto e
}
func Fn56004(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, d, e, y, b, z, f, A, C, D, g, E, h, F, G, H i
	var K, c, l, L, n, o, q, N, r, O, s, P, Q, R i
	var t, w, S j
	_, _, _ = C, G, P
	Fn22184(m, l0+552)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4)))
	if y != 0 {
		g = d
		goto d
	}
	b = e + 72
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if z&15 != 0 {
		goto e
	}
	f = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if A == f {
		goto f
	}
e:
	C = Fn9547(m, b, 0)
	a = m.M
f:
	D = *I(p.Add(a, v(u(l0))+688))
	g = D
d:
	Fn55996(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 332, 4)))
	if F != 0 {
		goto g
	}
	G = Fn9550(m, h+72)
	a = m.M
g:
	*I(p.Add(a, v(u(l0))+688)) = 0
c:
	Fn56002(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn56005(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+504))
	if c == 0 {
		goto h
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	Fn58087(m, c, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	n = *I(p.Add(a, v(u(l0))+516))
	if n == 0 {
		goto i
	}
	Fn9058(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+516)) = 0
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	q = 0
	*I(p.Add(a, v(u(l0))+692)) = q
	if o == q {
		goto j
	}
	Fn9058(m, o+-16)
	a = m.M
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	Fn9058(m, N)
	a = m.M
	r = 0
	*I(p.Add(a, v(u(l0))+696)) = r
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if O&8 == r {
		goto b
	}
	s = 0
	P = 18427384
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(18427384), 8)))))
	w = t + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(18427384), 8))), v(w))
	S = *J(p.Add(a, base.MemoryEA(m, 0, 18427392, 8)))
	if t < S {
		goto b
	}
	*J(p.Add(a, k[28])) = w
b:
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if Q != 0 {
		goto k
	}
	Fn58504(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	return 0
a:
	return 0
}
func Fn56208(m *base.Module, l0 int32) {
	a := m.M
	var f, d, b, c, g, h, l, n, o, q, r, s, t, e, w, x i
	var y, z, A, B, C, D, E, F, G, H, K i
	var L j
	_, _, _, _ = z, C, G, H
	f = m.G0
	d = f - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 6496
	*I(p.Add(a, v(u(d))+8)) = 508076
	L = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = L
	c = b + 472
	Fn58611(m, c, 0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 356, 4)))
	if h == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+44)) = l & -12582913
	Fn58161(m, b+356)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if o != 0 {
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, b, i(477), q)
d:
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if s == r {
		goto e
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if t != -268435456 {
		goto f
	}
e:
	e = 536870912
	w = 0
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(e)))
	if x+e <= w {
		goto g
	}
	y = base.AtomicLoad32_8u(m, b, i(476))
	if y != 1 {
		goto b
	}
	z = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	Fn57688(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = D + 1
b:
	m.G0 = d + 16
	return
a:
	return
g:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if E == -536870912 {
		goto h
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if F != -805306368 {
		goto i
	}
h:
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
i:
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn56601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, d, f, g, h, r, s, j, c, e, k, t, w, x, y, l i
	var n, o, z, A, C, D i
	q = m.G0
	d = q - 16
	m.G0 = d
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 2))))
	g = (i(u(f)>>9) | f<<7) & 1023
	if u(g) <= 4 {
		goto b
	}
	h = 0
	r = Fn57956(m, h, l0, 3, d+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c = base.I32_rem_u_s(j, i(6))
	if u(c) < 2 {
		goto c
	}
	if c != 4 {
		goto d
	}
	e = l0 + r
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if 3 <= u(k) {
		goto e
	}
	t = i(*B(p.Add(a, u(e))))
	w = i(*B(p.Add(a, v(u(e))+1)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	l = t<<8 | w
	n = k
	o = x
f:
	if j-c != g*6+-24 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
h:
	if l2 == 0 {
		goto i
	}
	z = o & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(z)
i:
	if l3 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
j:
	if l4 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l
k:
	m.G0 = d + 16
	return
g:
	Fn58989(m, 908961, 513745, 1135)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 0, 513745, 1130)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 827833, 513745, 1108)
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
c:
	l = -1
	n = h
	o = base.B2i32(c != 0)
	goto f
e:
	Fn58989(m, 773873, 513745, 1133)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, b, E, n, o, f, c, g, h, F, G, q, K, r, L i
	var s, d, N, O, P, Q, R, t, e, w, x, y, k, z, A, S i
	var T, C i
	var U j
	l = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if E&64 == l {
		C = l
		goto c
	}
	n = 0
	o = *I(p.Add(a, v(u(l2))+4))
	if o == n {
		A = n
		goto d
	}
	f = 0
	c = f
	g = f
	h = f
e:
	if l0 == 0 {
		d = c
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if F&4 == 0 {
		d = c
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	q = G + h
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 2))))
	if L&4095 != 0 {
		goto f
	}
	s = r & 32767
g:
	d = s
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 156
	*I(p.Add(a, v(u(b))+8)) = 340804
	U = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = U
	Fn57954(m, l0, l2, d, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2+12+d<<2)), 0, 4)))
	if O&1073741824 == 0 {
		k = g
		goto h
	}
	P = Fn56642(m, l0, l2, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+P)), 16, 4)))
	w = 24
	x = 65280
	y = 8
	k = (t+(e<<(uint(w)%32)|e&x<<(uint(y)%32)|(i(u(e)>>(uint(y)%32))&x|i(u(e)>>(uint(w)%32))))+-1)&(R-t) + g
h:
	z = c + 1
	if o != z {
		c = z
		g = k
		h = h + 12
		goto e
	}
	A = k
d:
	S = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	T = base.I32_div_u_s(A, S)
	C = T
c:
	m.G0 = b + 16
	return C
f:
	s = i(u(r) >> 16)
	goto g
b:
	return 0
}
func Fn57503(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, n, f, c, x, y, z, d, o, g, q, h, k, A i
	var l, r, e, B, C, D, s i
	var E, F, G, H, K j
	t = m.G0
	b = t - 64
	m.G0 = b
	Fn8039(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = l0 + 64
	if n == f {
		goto b
	}
	c = n
c:
	base.MemoryCopy(m, b+8, c+16, i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = b + 8
	Fn57504(m, b+56, l0+72, b+8, 9958345, b+52, b+51)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = F
	s = 32
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = K
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if o == 0 {
		goto e
	}
	g = o
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q != 0 {
		g = q
		goto f
	}
	l = g
g:
	if l != f {
		c = l
		goto c
	}
b:
	r = l0 + 60
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if e == 0 {
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn57501(m, r, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57501(m, r, C)
	a = m.M
	Fn9018(m, e, 56)
	a = m.M
h:
	*I(p.Add(a, v(u(l0))+60)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = 0
	Fn8040(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
d:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8040(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
e:
	h = c
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != A {
		h = k
		goto i
	}
	l = k
	goto g
}
func Fn57770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, r, s, g, d, Q, R, t, j, w, x, b, S, T, y, U i
	var z, l, A, n, e, o, q, V, W, C, D, E, F, c, X, Y i
	var G, J, K, Z, aa, f, L, ab, N, O, ac i
	P = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = P + -1
	s = r & l1
	switch s + -99 {
	case 0, 2:
		goto c
	default:
	}
	if l2 != 0 {
		goto d
	}
	g = 2
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	t = Q<<9 | R<<1
	if -1 < g-t {
		goto f
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if j != 0 {
		goto g
	}
	w = 0
h:
	x = d + w
	b = x + (0 - t) + g
i:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if s == S<<8&16128|T {
		n = b
		e = d
		o = j
		goto a
	}
	y = b + 2
	if u(y) < u(x) {
		b = y
		goto i
	}
f:
	Fn58989(m, 502160, 510303, 2287)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l2 == 0 {
		goto k
	}
	q = *I(p.Add(a, u(l0)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 54, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 55, 1))))
	C = 0 - (V<<9 | W<<1)
	if -1 < C {
		goto b
	}
	D = i(*B(p.Add(a, v(u(l0))+9)))
	if D != 0 {
		goto l
	}
	E = 0
m:
	F = q + E
	c = F + C
n:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	if r&l2 != X<<8&16128|Y {
		goto o
	}
	J = c
p:
	f = J + 2
q:
	L = n - f
	if L == 0 {
		goto r
	}
	base.MemoryCopy(m, f+-2, f, L)
r:
	ab = *I(p.Add(a, k[29]))
	N = (ab + -1) & l3
	O = 8
	ac = N<<(uint(O)%32) | i(u(N&65280)>>(uint(O)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(n+-2)), 0, 2))) = h(ac)
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if l != 0 {
		goto s
	}
	A = 0
t:
	n = z + A
	e = z
	o = l
	goto a
d:
	g = 0
	goto e
g:
	w = i(512) << (uint(j) % 32)
	goto h
j:
	return
s:
	A = i(512) << (uint(l) % 32)
	goto t
k:
	if o != 0 {
		goto u
	}
	K = 0
v:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	f = e + K - (Z<<8&32512|aa)<<1 + 6
	goto q
b:
	J = 0
	goto p
l:
	E = i(512) << (uint(D) % 32)
	goto m
o:
	G = c + 2
	if u(G) < u(F) {
		c = G
		goto n
	}
	goto b
u:
	K = i(512) << (uint(o) % 32)
	goto v
}
func Fn57869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, r, s, C, D, f, g, c, t, h, w, x, k, E, F i
	var l, n, d, y, z, o, G, H, J, K, A i
	var L, N j
	_ = H
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	L = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(r)+120) <= v(L) {
		f = e
		g = r
		goto d
	}
	s = Fn59052(m, q, 120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	f = s
	g = D
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 120
	c = f + g
	base.MemoryFill(m, c+4, i(0), i(116))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14
	t = *I(p.Add(a, v(u(l0))+44))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	x = l2&-8 + 8
	N = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(N) {
		l = w
		n = h
		goto b
	}
	k = Fn59052(m, t, l2+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	d = 0
f:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l2)), 0, 1))) = b(y)
	if l2 == y {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l1, l2)
c:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = z
	*I(p.Add(a, v(u(c))+76)) = l2
	*I(p.Add(a, v(u(c))+72)) = d
	o = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+104)) = o
	if o == z {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4))) = c
g:
	*I(p.Add(a, v(u(l0))+24)) = c
	G = *I(p.Add(a, v(u(l0))+20))
	if G != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = c
h:
	H = 28
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	K = J + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(K))
	*I(p.Add(a, v(u(c))+100)) = l0
	*I(p.Add(a, v(u(c))+20)) = -1
	A = 0
	*B(p.Add(a, v(u(c))+16)) = b(A)
	*I(p.Add(a, v(u(c))+12)) = A
	return c
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + x
	d = n + l
	goto f
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = F
	n = k
	goto b
}
func Fn58160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, c, q, r, f, e, g, s, h, t, w, x, y, l, z, A i
	var d, n, C j
	o = l2
	c = Fn9060(m, 1, 131208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	Fn53123(m, c+4, 92, 513281, 3142)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = d
	f = 10
	*I(p.Add(a, v(u(c))+60)) = f
	*I(p.Add(a, v(u(c))+56)) = l5
	*I(p.Add(a, v(u(c))+52)) = l4
	*I(p.Add(a, v(u(c))+48)) = l3
	*B(p.Add(a, v(u(c))+44)) = b(o)
	*I(p.Add(a, v(u(c))+40)) = l1
	e = 0
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 65632, 4))) = e
	*J(p.Add(a, v(u(c))+v(k[30]))) = d
	*J(p.Add(a, v(u(c))+v(k[31]))) = d
	*I(p.Add(a, v(u(c))+72)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 131200, 4))) = l6
	*J(p.Add(a, v(u(c))+v(k[32]))) = d
	*J(p.Add(a, v(u(c))+v(k[33]))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	h = 1023
	*I(p.Add(a, v(u(c))+v(k[34]))) = i(u(s)>>(uint(f)%32)) & h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	*I(p.Add(a, v(u(c))+v(k[35]))) = t & h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4))) = c
	w = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = w&-12582913 | 4194304
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427058, 1))))
	if x&32 == e {
		goto b
	}
	y = 0
	n = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, y, i(18456760), 8))), base.Ui64(j(1))))
	C = *J(p.Add(a, base.MemoryEA(m, 0, 18456768, 8)))
	if n < C {
		goto b
	}
	*J(p.Add(a, k[36])) = n + 1
b:
	return 1
c:
	l = Fn9036(m, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706628
	Fn9040(m, l, 9706744, 3542)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn58181(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, d, f, e, g, w, x, h, y i
	var c, z, A, j, C, D, E, F, k, G, H, J, K, L i
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn53150(m, l0+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn57691(m, l0+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	Fn58182(m, l0, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d == f {
		c = d
		goto d
	}
	e = d
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g == 0 {
		goto f
	}
	w = Fn58183(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn9058(m, w)
	a = m.M
f:
	h = e + 4
	if h != f {
		e = h
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+144))
	c = y
d:
	if c == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+148)) = c
	Fn9058(m, c)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 128
	Fn58184(m, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+120))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if j == 0 {
		goto h
	}
	C = *I(p.Add(a, v(u(l0))+108))
	m.T0[j].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
h:
	F = *I(p.Add(a, v(u(l0))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if k == 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+92))
	m.T0[k].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto k
	}
j:
	Fn58185(m, l0+52)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn58186(m, l0+40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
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
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e u
	a := m.M
	var f, q, l, b, g, j, r, s, t, w, x, n, c, k, y, z i
	var A, B, C, D, E, o, F, G, J, K, L, d i
	_, _, _, _ = q, x, B, J
	f = l3
	q = base.AtomicFence(m)
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if l < 268435457 {
		goto d
	}
	b = l
e:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(b+-536870912)))
	if g == b {
		goto f
	}
	if 268435456 < g {
		b = g
		goto e
	}
d:
	j = 0
	if l1 != 0 {
		d = j
		goto a
	}
	r = base.AtomicLoad32_8u(m, l0, i(5))
	if r != 1 {
		d = j
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	if s != w {
		d = j
		goto a
	}
	x = base.AtomicFence(m)
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if n < 1 {
		goto g
	}
	c = n
h:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(c), base.Ui32(c+-536870912)))
	if k == c {
		goto i
	}
	if 0 < k {
		c = k
		goto h
	}
g:
	y = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if z == y {
		goto j
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if A != -268435456 {
		goto k
	}
j:
	B = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(536870912))))
b:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 2))) = h(f)
	*I(p.Add(a, v(u(l0))+44)) = l2
	d = 1
a:
	return d
i:
	Fn58613(m, l0, -268435456, l2, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto b
l:
	Fn58989(m, 1439722, 503721, 459)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	J = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	goto b
f:
	C = base.AtomicLoad32_8u(m, l0, i(5))
	if C == 1 {
		goto l
	}
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(E))
	o = 0
	F = base.B2i32(l1 == o)
	base.AtomicStore32_8(m, l0, i(5), F)
	Fn58613(m, l0, o, l2, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
c:
	return 0
}
func Fn58760(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x i
	a = l1
	if 127 < u(a) {
		if 16383 < u(a) {
			if 2097151 < u(a) {
				if 268435455 < u(a) {
					if u(a) < 4294966272 {
						if u(a) < 4294836224 {
							if u(a) < 4278190080 {
								*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(a)
								s = 240
								*B(p.Add(c, u(l0))) = b(s)
								t = i(u(a) >> 8)
								*B(p.Add(c, v(u(l0))+3)) = b(t)
								w = i(u(a) >> 16)
								*B(p.Add(c, v(u(l0))+2)) = b(w)
								x = i(u(a) >> 24)
								*B(p.Add(c, v(u(l0))+1)) = b(x)
								return 5
							}
							*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(a)
							o = 254
							*B(p.Add(c, u(l0))) = b(o)
							q = i(u(a) >> 8)
							*B(p.Add(c, v(u(l0))+2)) = b(q)
							r = i(u(a) >> 16)
							*B(p.Add(c, v(u(l0))+1)) = b(r)
							return 4
						}
						*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(a)
						l = i(u(a) >> 8)
						*B(p.Add(c, v(u(l0))+1)) = b(l)
						n = i(u(a)>>16) & 253
						*B(p.Add(c, u(l0))) = b(n)
						return 3
					}
					*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(a)
					k = i(u(a)>>8) & 251
					*B(p.Add(c, u(l0))) = b(k)
					return 2
				}
				*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(a)
				g = i(u(a) >> 8)
				*B(p.Add(c, v(u(l0))+2)) = b(g)
				h = i(u(a) >> 16)
				*B(p.Add(c, v(u(l0))+1)) = b(h)
				j = i(u(a)>>24) | 224
				*B(p.Add(c, u(l0))) = b(j)
				return 4
			}
			*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(a)
			e = i(u(a) >> 8)
			*B(p.Add(c, v(u(l0))+1)) = b(e)
			f = i(u(a)>>16) | 192
			*B(p.Add(c, u(l0))) = b(f)
			return 3
		}
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(a)
		d = i(u(a)>>8) | 128
		*B(p.Add(c, u(l0))) = b(d)
		return 2
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	return 1
}
func Fn58813(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, K, L, N, O, P, Q, R, o, S i
	var T, V, W, X, Y, Z i
	var aa, ab j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA32(m, u(x+376), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA32(m, u(c), 68, 72)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA32(m, u(l0), 16, 20)))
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
	X = *I(p.Add(a, v(u(l0))+16))
	Y = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, X, i(0), 4))), u(Y))
	Fn58814(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	return 0
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn58814(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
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
	K = m.ExcPending
	if K != 0 {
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
	L = *I(p.Add(a, v(u(l0))+16))
	N = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(N))
	O = *I(p.Add(a, base.MemoryEA32(m, u(l0), 32, 36)))
	aa = *J(p.Add(a, base.MemoryEA32(m, u(l0), 40, 48)))
	P = *I(p.Add(a, v(u(l0))+28))
	m.T0[P].(func(*base.Module, i, j))(m, O, aa)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if S != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn59100(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, q, r, s, f, g, t, h, w, x, y, c, z, j, A i
	var C, d, D, l, E, F, G, b, H, n, J, K, L i
	o = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto f
	}
	q = Fn59121(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	Fn60393(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
f:
	*I(p.Add(a, v(u(l0))+20)) = 0
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 0 {
		goto b
	}
	g = 1
	t = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g)))
	if t != g {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto g
	}
	w = Fn59196(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn60393(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	c = *I(p.Add(a, v(u(l0))+12))
	if c == 11206224 {
		goto e
	}
	z = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if j == z {
		goto h
	}
	A = *I(p.Add(a, k[37]))
	m.T0[j].(func(*base.Module, i, i))(m, A, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 11206224 {
		goto b
	}
	D = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if l == D {
		goto i
	}
	E = *I(p.Add(a, k[37]))
	m.T0[l].(func(*base.Module, i, i))(m, E, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if G == 0 {
		goto c
	}
	b = *I(p.Add(a, v(u(l0))+24))
	if b == 0 {
		goto c
	}
	if b == 11206224 {
		goto c
	}
	H = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == H {
		goto j
	}
	J = *I(p.Add(a, k[37]))
	m.T0[n].(func(*base.Module, i, i))(m, J, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*I(p.Add(a, u(l0))) = 0
	return l0
d:
	return 0
j:
	Fn9058(m, b)
	a = m.M
	goto c
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9058(m, c)
	a = m.M
	goto e
i:
	Fn9058(m, d)
	a = m.M
	goto b
}
func Fn59121(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, r, b, s, g, t, w, h, x, y, z, d, A i
	var B, C, j, D, E, l, F, G, H, e, K, L, N, f, O, P i
	var Q i
	_, _ = D, F
	n = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if c == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	m.T0[q].(func(*base.Module, i))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if b == l0+160 {
		goto e
	}
	if b == 11206224 {
		goto c
	}
	s = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == s {
		goto f
	}
	t = *I(p.Add(a, k[37]))
	m.T0[g].(func(*base.Module, i, i))(m, t, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	*I(p.Add(a, v(u(l0))+156)) = 0
e:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto g
	}
	x = Fn59196(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn60393(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+4)) = 0
g:
	d = *I(p.Add(a, v(u(l0))+12))
	if d == 0 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	j = *I(p.Add(a, v(u(l0))+16))
	if j == 0 {
		goto i
	}
	D = Fn60589(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
i:
	l = *I(p.Add(a, v(u(l0))+20))
	if l == 0 {
		goto j
	}
	F = Fn60589(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if e == 0 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	return l0
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9058(m, b)
	a = m.M
	goto c
	goto a
}
func Fn59444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if 0 < b {
		goto b
	}
	if 11 < l1 {
		goto c
	}
	if 5 < l3 {
		goto c
	}
	if l5 < 4 {
		goto d
	}
c:
	*I(p.Add(a, u(l11))) = 1
	return
b:
	return
d:
	if l1 < 1 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	m.T0[d].(func(*base.Module, i, i, i))(m, l10, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
e:
	if l3 < 1 {
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, l10, 545311, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l10)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	m.T0[k].(func(*base.Module, i, i, i))(m, l10, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	if l5 < 1 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i, i, i))(m, l10, 545311, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l10)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, l10, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	if l7 < 1 {
		goto h
	}
	if l5 != 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, l10, 545311, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i, i, i))(m, l10, 545311, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l10)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	m.T0[D].(func(*base.Module, i, i, i))(m, l10, l6, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	if l9 < 1 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	m.T0[G].(func(*base.Module, i, i, i))(m, l10, l8, l9)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
}
func Fn60504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, n, b, L, N, o, q, r, s, t, O, P, w, x, y, z i
	var A, Q, R, B, C, D, k, l, E, c, d, e, f, g, h i
	var F, G j
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if !(K < 1) {
		F = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = F
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = F
		return
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = n & 268435455
	switch i(u(n)>>28) + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = G
	*I(p.Add(a, u(l2))) = 17
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	*I(p.Add(a, v(u(l0))+12)) = f
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = h
	return
b:
	c = 0
	d = c
	e = c
	f = c
	g = c
	h = c
	goto a
f:
	Q = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	B = 2
	C = R + b<<(uint(B)%32)
	D = C + B
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	l = 1
	E = 0
	d = E
	e = k
	f = D + k<<(uint(l)%32) + (k^-1)&l<<(uint(l)%32)
	g = E
	h = D
	goto a
d:
	if b == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l1))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	w = 2
	x = P + b<<(uint(w)%32)
	y = x + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	A = 0
	d = y
	e = z
	f = y + z<<(uint(w)%32)
	g = A
	h = A
	goto a
e:
	L = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	o = 1
	q = N + b<<(uint(o)%32)
	r = q + 2
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	t = 0
	d = t
	e = s
	f = t
	g = r + s<<(uint(o)%32)
	h = r
	goto a
c:
	if b != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn60613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, e, b, j, k, r, h, d, l, n, s, o, q, t, f, a i
	if l2 <= l1 {
		a = l2
		goto a
	}
	g = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0+l2)), 0, 1))))
	if -65 < g {
		a = l2
		goto a
	}
	e = l2 + -1
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	if 50 < u((b+62)&255) {
		goto c
	}
	if u(b) < 224 {
		f = e
		goto b
	}
	if 239 < u(b) {
		goto d
	}
	j = i(u(g&224) >> 5)
	k = b&15 + 1081431
e:
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if i(u(r)>>(uint(j)%32))&1 != 0 {
		f = e
		goto b
	}
	a = l2
a:
	return a
b:
	a = f
	goto a
c:
	if e <= l1 {
		a = l2
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		a = l2
		goto a
	}
	h = l2 + -2
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+h)), 0, 1))))
	if 20 < u((d+32)&255) {
		goto f
	}
	if 239 < u(d) {
		goto g
	}
	o = i(u(b) >> 5)
	q = d&15 + 1081431
h:
	t = i(*B(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 1))))
	if i(u(t)>>(uint(o)%32))&1 == 0 {
		a = l2
		goto a
	}
	f = h
	goto b
d:
	j = b & 7
	k = i(u(g&240)>>4) + 11534732
	goto e
g:
	o = d & 7
	q = i(u(b)>>4) + 11534732
	goto h
f:
	if h <= l1 {
		a = l2
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		a = l2
		goto a
	}
	l = l2 + -3
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+l)), 0, 1))))
	if 4 < u((n+16)&255) {
		a = l2
		goto a
	}
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(i(u(d)>>4))), 11534732, 1))))
	if i(u(s)>>(uint(n&7)%32))&1 != 0 {
		f = l
		goto b
	}
	a = l2
	goto a
}
func Fn61002(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, l, w, e, x, y, b, n, h, z, A, o, C, D, E i
	var q, F, G, r, k, K, L, N, O, P, Q, R, S, T, U, V i
	var W, X, Y, Z, f i
	var s, aa, d, ab, t j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1048, 4)))
	if w != 0 {
		goto d
	}
	t = -1
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 124, 4)))
	Z = *I(p.Add(a, v(u(l0))+920))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y+Z<<3)), 0, 8))) = t
	f = 0
b:
	return f
d:
	e = *I(p.Add(a, v(u(l0))+952))
	x = *I(p.Add(a, v(u(g))+52))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 708, 4)))
	b = l
	s = -1
	n = 1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1048)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	o = z<<8&32512 | A
	if n&1 != 0 {
		q = h
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Fn61157(m, c, C, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(b)))
	q = E
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 8)))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 2))))
	r = G - o
	if r == 0 {
		goto h
	}
	base.MemoryFill(m, q+o, i(0), r)
h:
	k = 1
	d = Fn61136(m, c, e, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == -1 {
		f = k
		goto b
	}
	L = *I(p.Add(a, v(u(c))+4))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 8)))
	if aa != ab {
		goto i
	}
	N = *I(p.Add(a, u(b)))
	O = Fn61134(m, c, e, d, 3, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	f = k
	goto b
j:
	t = d
	goto e
a:
	return 0
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b+2100)), 0, 4)))
	if W != 0 {
		b = b + 1052
		s = d
		n = 0
		goto f
	}
	goto j
i:
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 556, 4)))
	S = *I(p.Add(a, u(b)))
	T = i(*H(p.Add(a, v(u(e))+10)))
	U = Fn52217(m, R, S, T, d, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		f = k
		goto b
	}
	goto c
	goto c
}
func Fn61630(m *base.Module, l0 int32, l1 int32) {
	var n u
	a := m.M
	var f, o, W, g, X, w, Y, Z, aa, x, b, h, q, ab, k, ac i
	var y, ad, ae, af, z, c, ag, A, C, ah, ai, r, aj, l, D, ak i
	var al, am, an, ao, E, d, e, F, ap, G, aq, H, ar, as, at, au i
	var K, av, L, aw i
	var ax, ay, az, N, aA, O, aB, aC, aD, P, aE, Q, s, aF, aG, aH j
	var R, aI, S, aJ, aK, aL, T, aM, V, t j
	_, _, _, _, _, _ = X, ac, an, ap, aq, ar
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 804, 4)))
	o = 0
j:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	W = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541796+o, i(0), 4)))))
	if g == W {
		goto a
	}
	X = 68
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(f) < u(w) {
		goto a
	}
	if u(Y+Z*576) <= u(f) {
		goto a
	}
	aa = base.I32_rem_u_s(f-w, i(576))
	if aa == 0 {
		b = f
		goto k
	}
a:
	x = o + 4
	if x != 512 {
		o = x
		goto j
	}
	b = 0
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 808, 4)))
	q = 0
l:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	ab = 0
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18542488+q, i(0), 4)))))
	if k == ab {
		goto b
	}
	ac = 68
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(72), 4)))))
	if u(h) < u(y) {
		goto b
	}
	if u(ad+ae*768) <= u(h) {
		goto b
	}
	af = base.I32_rem_u_s(h-y, i(768))
	if af == 0 {
		c = h
		goto m
	}
b:
	z = q + 4
	if z != 512 {
		q = z
		goto l
	}
	c = 0
m:
	Fn61615(m, l1, b, c)
	a = m.M
	Fn61616(m, l1, b, c)
	a = m.M
	Fn61617(m, l1, b, c)
	a = m.M
	Fn61618(m, l1, b, c)
	a = m.M
	Fn61619(m, l1, b, c)
	a = m.M
	Fn61620(m, l1, 1, b, c)
	a = m.M
	Fn61621(m, l1, b, c)
	a = m.M
	if b == 0 {
		goto f
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 816, 8)))
	*J(p.Add(a, v(u(b))+544)) = ax + ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 552, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 8)))
	if v(N) <= v(az) {
		goto n
	}
	*J(p.Add(a, v(u(b))+552)) = N
n:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 8)))
	if v(O) <= v(aA) {
		goto f
	}
	*J(p.Add(a, v(u(b))+560)) = O
f:
	if c == 0 {
		goto g
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 704, 8)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 816, 8)))
	*J(p.Add(a, v(u(c))+704)) = aB + aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 8)))
	if v(P) <= v(aD) {
		goto o
	}
	*J(p.Add(a, v(u(c))+712)) = P
o:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 8)))
	if v(Q) <= v(aE) {
		goto g
	}
	*J(p.Add(a, v(u(c))+720)) = Q
g:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 816, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+832)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+824)), 0, 8))) = s
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(840), 4)))))
	if ag != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 492, 4)))
	if C != 0 {
		l = C
		goto p
	}
	ah = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 18528064, 1))))
	if ai == ah {
		goto c
	}
	r = Fn52043(m, 18527960)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	*I(p.Add(a, v(u(A))+492)) = r
	if r == 0 {
		goto c
	}
	l = r
p:
	D = l1 + 440
	ak = Fn52062(m, 18527940, l, D, 360)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if u(ak) < 2 {
		goto e
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(840), 4)))))
	if am != 0 {
		goto e
	}
	an = Fn52061(m, 18527940, l, D, 360)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	E = 0
	d = *I(p.Add(a, v(u(l1))+804))
	e = *I(p.Add(a, v(u(l1))+808))
	Fn61615(m, l1, d, e)
	a = m.M
	Fn61616(m, l1, d, e)
	a = m.M
	Fn61617(m, l1, d, e)
	a = m.M
	Fn61618(m, l1, d, e)
	a = m.M
	Fn61619(m, l1, d, e)
	a = m.M
	Fn61620(m, l1, E, d, e)
	a = m.M
	Fn61621(m, l1, d, e)
	a = m.M
	if d == E {
		goto h
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8)))
	aG = *J(p.Add(a, v(u(l1))+816))
	*J(p.Add(a, v(u(d))+544)) = aF + aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 8)))
	if v(R) <= v(aH) {
		goto q
	}
	*J(p.Add(a, v(u(d))+552)) = R
q:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 560, 8)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 8)))
	if v(S) <= v(aI) {
		goto h
	}
	*J(p.Add(a, v(u(d))+560)) = S
h:
	if e == 0 {
		goto i
	}
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 704, 8)))
	aK = *J(p.Add(a, v(u(l1))+816))
	*J(p.Add(a, v(u(e))+704)) = aJ + aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 712, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 8)))
	if v(T) <= v(aL) {
		goto r
	}
	*J(p.Add(a, v(u(e))+712)) = T
r:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 720, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 8)))
	if v(V) <= v(aM) {
		goto i
	}
	*J(p.Add(a, v(u(e))+720)) = V
i:
	t = 0
	*J(p.Add(a, v(u(l1))+816)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+832)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+824)), 0, 8))) = t
	F = *I(p.Add(a, v(u(l1))+804))
	if F == 0 {
		goto s
	}
	ap = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, F, i(568), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l1))+804)) = 0
s:
	G = *I(p.Add(a, v(u(l1))+808))
	if G == 0 {
		goto t
	}
	aq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, G, i(728), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l1))+808)) = 0
t:
	H = *I(p.Add(a, v(u(l1))+432))
	ar = 436
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	at = as & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4))), u(at))
	au = base.AtomicLoad32_8u(m, H, i(0))
	if au != 1 {
		goto u
	}
	K = 0
	base.AtomicStore32_8(m, H, K, K)
u:
	av = base.AtomicLoad32_8u(m, i(0), i(18540961))
	if av != 1 {
		goto e
	}
	L = 0
	base.AtomicStore32_8(m, L, i(18540961), L)
e:
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4))), u(aw))
c:
	return
d:
	return
}
func Fn62343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, c, r, d, s, t, e, w, x, y, z, f j
	var A, g, B, C, h, D, E, F, G, i, H, k, I, K j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if b == 0 {
	} else {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = l + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
		*J(p.Add(a, v(u(l0))+16)) = n + o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		if v(q) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(d) <= v(r) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
		*J(p.Add(a, v(u(l0))+40)) = s + t
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 8)))
	if e == 0 {
	} else {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		*J(p.Add(a, v(u(l0))+48)) = w + e
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
		*J(p.Add(a, v(u(l0))+56)) = x + y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
		if v(z) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+64)) = f
		}
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 8)))
		if v(g) <= v(A) {
		} else {
			*J(p.Add(a, v(u(l0))+72)) = g
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
		*J(p.Add(a, v(u(l0))+80)) = B + C
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 8)))
	if h == 0 {
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
		*J(p.Add(a, v(u(l0))+88)) = D + h
		E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
		F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
		*J(p.Add(a, v(u(l0))+96)) = E + F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 8)))
		if v(G) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+104)) = i
		}
		H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 8)))
		if v(k) <= v(H) {
		} else {
			*J(p.Add(a, v(u(l0))+112)) = k
		}
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 8)))
		*J(p.Add(a, v(u(l0))+120)) = I + K
	}
	return
}
func Fn62347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, c, r, d, s, t, e, w, x, y, z, f j
	var A, g, B, C, h, D, E, F, G, i, H, k, I, K j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	if b == 0 {
	} else {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = l + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		*J(p.Add(a, v(u(l0))+16)) = n + o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(q) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
		if v(d) <= v(r) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 8)))
		*J(p.Add(a, v(u(l0))+40)) = s + t
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
	if e == 0 {
	} else {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		*J(p.Add(a, v(u(l0))+48)) = w + e
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
		*J(p.Add(a, v(u(l0))+56)) = x + y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 8)))
		if v(z) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+64)) = f
		}
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
		if v(g) <= v(A) {
		} else {
			*J(p.Add(a, v(u(l0))+72)) = g
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 8)))
		*J(p.Add(a, v(u(l0))+80)) = B + C
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	if h == 0 {
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
		*J(p.Add(a, v(u(l0))+88)) = D + h
		E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
		F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 8)))
		*J(p.Add(a, v(u(l0))+96)) = E + F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 8)))
		if v(G) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+104)) = i
		}
		H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 8)))
		if v(k) <= v(H) {
		} else {
			*J(p.Add(a, v(u(l0))+112)) = k
		}
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 8)))
		*J(p.Add(a, v(u(l0))+120)) = I + K
	}
	return
}
func Fn62348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, c, r, d, s, t, e, w, x, y, z, f j
	var A, g, B, C, h, D, E, F, G, i, H, k, I, K j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 552, 8)))
	if b == 0 {
	} else {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = l + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 8)))
		*J(p.Add(a, v(u(l0))+16)) = n + o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 568, 8)))
		if v(q) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 576, 8)))
		if v(d) <= v(r) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 584, 8)))
		*J(p.Add(a, v(u(l0))+40)) = s + t
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 592, 8)))
	if e == 0 {
	} else {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		*J(p.Add(a, v(u(l0))+48)) = w + e
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 8)))
		*J(p.Add(a, v(u(l0))+56)) = x + y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 608, 8)))
		if v(z) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+64)) = f
		}
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 8)))
		if v(g) <= v(A) {
		} else {
			*J(p.Add(a, v(u(l0))+72)) = g
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 624, 8)))
		*J(p.Add(a, v(u(l0))+80)) = B + C
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 632, 8)))
	if h == 0 {
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
		*J(p.Add(a, v(u(l0))+88)) = D + h
		E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
		F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 640, 8)))
		*J(p.Add(a, v(u(l0))+96)) = E + F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 8)))
		if v(G) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+104)) = i
		}
		H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 656, 8)))
		if v(k) <= v(H) {
		} else {
			*J(p.Add(a, v(u(l0))+112)) = k
		}
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 664, 8)))
		*J(p.Add(a, v(u(l0))+120)) = I + K
	}
	return
}
func Fn62475(m *base.Module) {
	a := m.M
	var g, h, b, c, l, n, o, q, r, s, t, d, w, x, y, z i
	var A, B, C, D i
	var e, E, f j
	_, _, _, _ = g, o, r, B
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18733528, 8))) = e
	*J(p.Add(a, k[38])) = e
	*J(p.Add(a, k[39])) = e
	*J(p.Add(a, k[40])) = e
	c = Fn9012(m, 24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	f = 0
	*J(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, u(c))) = 11547860
	*J(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c + 12
	Fn62460(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto b
	}
	w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	m.T0[y].(func(*base.Module, i))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = Fn9255(m, 26034, 0, 1024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18733652, 4))) = 1011890
	*I(p.Add(a, k[41])) = 9339052
	*I(p.Add(a, k[42])) = 114245
	*I(p.Add(a, k[43])) = 542566
	*I(p.Add(a, k[44])) = 11543532
	*I(p.Add(a, base.MemoryEA(m, 0, 18733656, 4))) = D
	m.G0 = b + 16
	return
c:
	n = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn8038(m, 18733512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn62457(m, 18733504)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
a:
	return
}
func Fn62641(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, A, B, f, g, o, C, D, c, E, q, F, G, H, K, r i
	var L, s, t, N, O, P, Q, w, R, b, x, S, y, T, h, V i
	var l, W, z, X, n, Y, Z, aa, ab i
	var ac, d, ad, ae, af, ag j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, v(u(l0))+72)) = e
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(l0))+76)) = A
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(B) <= u(e) {
		goto a
	}
	f = e
e:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if g == 0 {
		goto a
	}
	o = f & 255
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(C) <= u(o) {
		goto a
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	c = D + o*3904
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if E&3 != 2 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, q, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if H == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+76))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(L) <= u(r) {
		goto b
	}
	s = r
f:
	t = *I(p.Add(a, v(u(l0))+88))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, t, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+76))
	R = m.G0
	b = R - 48
	m.G0 = b
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = ac
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = w
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = S
	Fn62284(m, b, c)
	a = m.M
	y = 134
	if x&3 != 2 {
		h = y
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if x != T {
		h = y
		goto d
	}
	ad = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+32)) = ad
	*I(p.Add(a, v(u(l0))+48)) = w
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(l0))+40)) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(l0))+56)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, v(u(l0))+64)) = ag
	h = 0
d:
	m.G0 = b + 48
	if h == 0 {
		goto h
	}
g:
	V = *I(p.Add(a, v(u(l0))+76))
	l = V + 1
	*I(p.Add(a, v(u(l0))+76)) = l
	W = *I(p.Add(a, k[45]))
	if u(l) < u(W) {
		s = l
		goto f
	}
b:
	z = 0
	*I(p.Add(a, v(u(l0))+76)) = z
	X = *I(p.Add(a, v(u(l0))+72))
	n = X + 1
	*I(p.Add(a, v(u(l0))+72)) = n
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(18574848), 4)))))
	if !(u(Y) <= u(n)) {
		f = n
		goto e
	}
a:
	*I(p.Add(a, v(u(l0))+76)) = 0
	ab = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+72)) = ab + 1
	return 137
h:
	Z = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = Z
	aa = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = aa + 1
	return 0
c:
	return 0
}
func Fn63123(m *base.Module, l0 int32) int32 {
	var t u
	a := m.M
	var w, j, x, e, y, z, f, g, l, A, C, b, D, c, E, F i
	var G, H, n, J, K, o, q, L, N, O, r, s, P, h, Q, R i
	var d i
	w = 0
	j = 137
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if x == w {
		d = j
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	*I(p.Add(a, v(u(l0))+984)) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 996, 4)))
	*I(p.Add(a, v(u(l0))+988)) = y
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(z) <= u(e) {
		goto b
	}
	f = e
d:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if g == 0 {
		goto b
	}
	l = f & 255
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(A) <= u(l) {
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	b = C + l*3904
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if D&3 != 2 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+988))
	E = *I(p.Add(a, k[46]))
	if u(E) <= u(c) {
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1360, 1))))
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1364, 4)))
	if u(G) <= u(c) {
		goto c
	}
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1368, 4)))
	n = H + c*136
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	if J == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+996)) = c + 1
	K = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+992)) = K
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	q = 134
	L = Fn63115(m, l0, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if L != 0 {
		d = q
		goto a
	}
	if o&3 != 2 {
		d = q
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if o == O {
		goto g
	}
	r = 134
h:
	return r
a:
	return d
b:
	*I(p.Add(a, v(u(l0))+988)) = 0
	R = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+984)) = R + 1
	d = j
	goto a
c:
	s = 0
	*I(p.Add(a, v(u(l0))+988)) = s
	P = *I(p.Add(a, v(u(l0))+984))
	h = P + 1
	*I(p.Add(a, v(u(l0))+984)) = h
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(18574848), 4)))))
	if u(h) < u(Q) {
		f = h
		goto d
	}
	goto b
f:
	return 0
g:
	r = 0
	goto h
}
func Fn63245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, e, y, z, A, h, B, k, l, n, C, D, o, E, q i
	var r, F, G, H i
	var f, g, s, t, c, w, K, d j
	x = m.G0
	b = x - 48
	m.G0 = b
	e = l1 + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if y != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
a:
	r = 128
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = F
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, v(u(b))+8)) = 11545444
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62248(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	g = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = g
	if g == 0 {
		goto b
	}
	s = *J(p.Add(a, v(u(b))+32))
	t = *J(p.Add(a, v(u(b))+40))
	if v(t) < v(s) {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+12))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c * t
	*J(p.Add(a, v(u(l0))+48)) = c * s
	w = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+40)) = c * w
	K = base.I64_div_u_s(w, g)
	*J(p.Add(a, v(u(l0))+56)) = c * K
f:
	m.G0 = b + 48
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	A = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	if h != 0 {
		goto g
	}
	k = 0
h:
	l = *I(p.Add(a, v(u(l1))+156))
	if u(k+-1) < u(z) {
		goto i
	}
	n = e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	if l == 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+164))
	D = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if o != 0 {
		goto k
	}
	q = 0
l:
	if u(q+-1) < u(C) {
		r = 136
		goto d
	}
	goto a
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	k = B
	goto h
i:
	n = l
	goto j
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = E
	goto l
e:
	return
b:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	goto f
}
func Fn63246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, e, y, z, A, h, B, k, l, n, C, D, o, E, q i
	var r, F, G, H i
	var f, g, s, t, c, w, K, d j
	x = m.G0
	b = x - 48
	m.G0 = b
	e = l1 + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if y != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
a:
	r = 128
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = F
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, v(u(b))+8)) = 11545552
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62248(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	g = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = g
	if g == 0 {
		goto b
	}
	s = *J(p.Add(a, v(u(b))+32))
	t = *J(p.Add(a, v(u(b))+40))
	if v(t) < v(s) {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+12))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c * t
	*J(p.Add(a, v(u(l0))+48)) = c * s
	w = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+40)) = c * w
	K = base.I64_div_u_s(w, g)
	*J(p.Add(a, v(u(l0))+56)) = c * K
f:
	m.G0 = b + 48
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	A = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	if h != 0 {
		goto g
	}
	k = 0
h:
	l = *I(p.Add(a, v(u(l1))+156))
	if u(k+-1) < u(z) {
		goto i
	}
	n = e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	if l == 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+164))
	D = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if o != 0 {
		goto k
	}
	q = 0
l:
	if u(q+-1) < u(C) {
		r = 136
		goto d
	}
	goto a
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	k = B
	goto h
i:
	n = l
	goto j
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = E
	goto l
e:
	return
b:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	goto f
}
func Fn63702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, e, z, f, o, c, g, A, C, D, k, E, q, F, G, K i
	var r, L, N, O, P, Q, R, S, T, l, V, W, X, Y, Z, s i
	var n i
	var d, aa, ab, t, w, x j
	_, _ = G, P
	y = m.G0
	e = y - 16
	m.G0 = e
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	if z != 1 {
		n = 134
		goto c
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == f {
		n = f
		goto c
	}
	c = o
	g = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = A
g:
	switch q & 65535 {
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if s != 0 {
		c = s
		g = g + 4
		goto e
	}
	n = f
c:
	m.G0 = e + 16
	return n
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(u(k)>>3))), 0, 1))))
	if i(u(E)>>(uint(k&7)%32))&1 == 0 {
		goto a
	}
	q = k
	goto g
k:
	t = *J(p.Add(a, v(u(l0))+248))
	w = 1000000
	x = base.I64_div_u_s(t, w)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = t - x*w
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto a
j:
	d = j(*U(p.Add(a, v(u(l0))+240)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch R + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	case 7:
		goto p
	}
b:
	goto a
i:
	r = *I(p.Add(a, v(u(l0))+224))
	if r == 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+220))
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, c, L, r, 16044356)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	goto a
h:
	F = *I(p.Add(a, v(u(l0))+216))
	G = Fn10906(m, c, l0+24, F, 16044356)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto a
	}
d:
	return 0
p:
	W = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = d
	goto b
o:
	V = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = u(d)
	goto b
n:
	l = *I(p.Add(a, v(u(c))+4))
	aa = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(aa)
	ab = j(v(d) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(ab)
	*B(p.Add(a, u(l))) = b(d)
	goto b
m:
	T = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))) = h(d)
	goto b
l:
	S = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(d)
	goto b
}
func Fn65602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, D, j, e, h, l, n, o, q, r, s, t, w, x, y i
	var E, z, F, A, C, f, g, b i
	if !(u(l2) < u(l3)) {
		return -101
	}
	c = 0
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if d < c {
		b = c
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14701280, 1))))
	if D == 0 {
		goto e
	}
	f = 1
	g = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	b = f
a:
	return b
e:
	if d != 64 {
		b = c
		goto a
	}
	j = l2 + 3
	if !(u(j) <= u(l3)) {
		return -103
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if e == 0 {
		b = c
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	l = base.I32_extend8_s(e)
	if l < 48 {
		goto b
	}
	n = base.I32_extend8_s(h)
	if n < 48 {
		goto b
	}
	o = e*80 + h + -3840
	if 6041 < o {
		goto d
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o<<1+i(k[47]))), 0, 2))))
	if q == 0 {
		goto d
	}
	f = 3
	g = q
	goto c
b:
	r = l2 + 4
	if u(r) <= u(l3) {
		goto f
	}
	return -104
d:
	if l != 64 {
		goto b
	}
	if n != 64 {
		goto b
	}
	f = 3
	g = 0
	goto c
f:
	s = 0
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 14713408, 1))))
	if t < s {
		b = s
		goto a
	}
	w = 0
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 14713408, 1))))
	if x < w {
		b = w
		goto a
	}
	y = 0
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 14713408, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 14713408, 1))))
	if z|A < y {
		b = y
		goto a
	}
	C = 255
	f = 5
	g = x&C<<8 + t&C<<12 + A<<4 + z
	goto c
}
func Fn66495(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, j, l, c, n, d, o i
	_ = l
	b = 0
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(i(1707250555))))
	if e == b {
		goto b
	}
	f = Fn66507(m, l0, 3, 14736480, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
b:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992968), 4)))))
	if h == 221 {
		goto d
	}
	Fn66498(m, 23992968)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	l = 0
	c = 1
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23992964, 4)))
	if c < n {
		goto e
	}
	d = c
f:
	*I(p.Add(a, k[48])) = d
	o = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(221))))
	if o == 94570706 {
	}
c:
	return
a:
	return
e:
	d = 1000
	goto f
}
func Fn66552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, j, f, q, r, s, k, t, w, x, y, l, a, n, d, z i
	var A, C, D, o, E, F, G, I, J, K, g, L, h, N, Q, O i
	var P i
	e = l1 + l2
	j = l0
	f = l1
b:
	q = j + 1
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = i(u(r) >> 4)
	if s == 15 {
		goto c
	}
	l = q
	a = s
d:
	if u(e-f) < u(a) {
		goto a
	}
	if a == 0 {
		goto e
	}
	base.MemoryCopy(m, f, l, a)
e:
	n = l + a
	d = f + a
	z = e - d
	if 11 < u(z) {
		goto f
	}
	if d != e {
		goto a
	}
	return n - l0
g:
	return -1
c:
	k = q
	t = 0
h:
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	x = t + w
	y = k + 1
	if w == 255 {
		k = y
		t = x
		goto h
	}
	l = y
	a = x + 15
	goto d
a:
	goto g
f:
	A = n + 2
	C = 15
	D = r & C
	if D == C {
		goto i
	}
	J = A
	K = D
j:
	g = K + 4
	if u(z) < u(g) {
		goto a
	}
	L = i(*H(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 2))))
	if u(d-l1) < u(L) {
		goto a
	}
	if g == 0 {
		goto k
	}
	h = d
	N = g
l:
	Q = i(*B(p.Add(c, base.MemoryEA(m, v(u(h+(0-L))), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Q)
	O = N + -1
	if O != 0 {
		h = h + 1
		N = O
		goto l
	}
k:
	P = d + g
	if 5 <= u(e-P) {
		j = J
		f = P
		goto b
	}
	goto a
i:
	o = A
	E = 0
m:
	F = i(*B(p.Add(c, base.MemoryEA(m, v(u(o)), 0, 1))))
	G = E + F
	I = o + 1
	if F == 255 {
		o = I
		E = G
		goto m
	}
	J = I
	K = G + 15
	goto j
}
