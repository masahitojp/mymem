package p233

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p232"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, j, k, l, n, f, o, q, g, r, s, e, t, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, c i
	h = m.G0
	b = h - 32
	m.G0 = b
	d = -1
	if l0 == 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		c = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if k != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531362, 2327, 313432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 276, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 32
	return c
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if q&2 == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+52)) = 1
	c = 0
	goto b
a:
	return 0
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if g == 8 {
		goto f
	}
	if g != 1 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531362, 2338, 313432)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 786689, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = e
	goto b
g:
	w = Fn868(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1993, 1))))
	if y&1 == 0 {
		goto c
	}
	z = Fn1238(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = l1
	*I(p.Add(a, v(u(b))+12)) = l0
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	E = Fn296(m, l0, b+12, 66)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3704, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = G
	c = E
	goto b
c:
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
}
func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, P, b, Q, l, x, f, n, y, R, o, q, z, r, A, d i
	var g, S, e, T, C, U, D, V, E, W, X, F, G, s, H, Y i
	var Z, h, J, K, L, N, t, aa, ab, j, O, w, ac, ad, ae, c i
	k = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	*I(p.Add(a, v(u(b))+4)) = k
	if l0 == k {
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if Q == 0 {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 80
	c = -1
a:
	m.G0 = b + 32
	return c
f:
	l = 0
	if l2&4096 == l {
		goto g
	}
	if l6 != 0 {
		c = l
		goto a
	}
g:
	x = b + 4
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if n == f {
		o = f
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if y == 0 {
		o = f
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = y
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, u(x))) = R
	o = 1
c:
	if o == 0 {
		c = l
		goto a
	}
	q = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(b))+8))
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	if z == r {
		goto b
	}
	if q < 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = q
	*I(p.Add(a, v(u(b))+24)) = z
	A = q
h:
	if A == 0 {
		goto i
	}
	d = b + 24
	g = b + 12
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(S) < 4 {
		F = 0
		goto j
	}
	e = *I(p.Add(a, u(d)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	C = T << 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = C
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	D = U<<16 | C
	*I(p.Add(a, u(g))) = D
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	E = V<<8 | D
	*I(p.Add(a, u(g))) = E
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	*I(p.Add(a, u(g))) = E | W
	*I(p.Add(a, u(d))) = e + 4
	X = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = X + -4
	F = 1
j:
	if F == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(b))+28))
	if u(G) < 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+28)) = G + -2
	s = *I(p.Add(a, v(u(b))+24))
	H = 2
	*I(p.Add(a, v(u(b))+24)) = s + H
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	Z = i(*B(p.Add(a, u(s))))
	h = b + 24
	J = b + 16
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if u(L) < u(H) {
		w = K
		goto d
	}
	N = L + -2
	t = *I(p.Add(a, u(h)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	j = aa<<8 | ab
	if u(N) < u(j) {
		w = K
		goto d
	}
	*I(p.Add(a, v(u(h))+4)) = N - j
	O = t + 2
	*I(p.Add(a, u(h))) = O + j
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	*I(p.Add(a, u(J))) = O
	w = 1
d:
	if w == 0 {
		goto b
	}
	if Z<<8|Y != l1 {
		ac = *I(p.Add(a, v(u(b))+28))
		A = ac
		goto h
	}
	ad = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, u(l3))) = ad
	ae = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, u(l4))) = ae
	c = 1
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 80
	c = -1
	goto a
i:
	c = 0
	goto a
}
func Fn1063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, r, s, g, x, y, k, h, t, l, d, w, z, c, A, e i
	var n, C, o, j, q i
	f = l2
	if l1 != 0 {
		r = 32
	} else {
		r = 0
	}
	s = l4&192 | r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 30 < l3 {
		y = s | 31
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
		k = l3
		h = 0
		for {
			if 0 < k {
				k = i(u(k) >> 7)
				h = h + 1
				continue
			}
			break
			break
		}
		t = g + h
		l = l3
		d = 0
		for {
			if h+d < 1 {
				break
			}
			if d != 0 {
				w = -128
			} else {
				w = 0
			}
			z = l&127 | w
			*B(p.Add(a, base.MemoryEA(m, v(u(t+d)), 0, 1))) = b(z)
			l = i(u(l) >> 7)
			d = d + -1
			continue
			break
		}
		c = t + 1
	} else {
		x = s | l3&31
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(x)
		c = g + 1
	}
	if l1 != 2 {
		if f < 128 {
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(f)
			q = c + 1
		} else {
			e = 0
			n = f
			for {
				if n == 0 {
					break
				}
				e = e + 1
				n = i(u(n) >> 8)
				continue
				break
			}
			C = e | 128
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(C)
			o = f
			j = e
			for {
				if j < 1 {
					break
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(c+j)), 0, 1))) = b(o)
				o = i(u(o) >> 8)
				j = j + -1
				continue
				break
			}
			q = c + e + 1
		}
	} else {
		A = 128
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(A)
		q = c + 1
	}
	*I(p.Add(a, u(l0))) = q
	return
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, j, r, s, b, t, w, x, k, y, l, z, n, o, e i
	var A, B, C, D, f, E, g, F, G, H, h, J, K, L, d i
	q = m.G0
	c = q - 16
	m.G0 = c
	j = Fn1081(m, 0, l0, l1, l2, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	b = Fn1181(m, 0, c+12, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+12)) = w
	if b != 0 {
		goto d
	}
	k = -1
e:
	if k != 6 {
		goto f
	}
	h = 116
c:
	Fn4796(m, b, 359)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn1079(m, h, l0, l1, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
b:
	m.G0 = c + 16
	return d
a:
	return 0
f:
	if b != 0 {
		goto g
	}
	l = -1
h:
	if l != 4 {
		goto i
	}
	h = 408
	goto c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = x
	goto e
i:
	if b != 0 {
		goto j
	}
	n = -1
k:
	if n == 3 {
		goto l
	}
	h = 6
	goto c
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = y
	goto h
l:
	o = 0
	e = Fn1085(m, o, c+12, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn4796(m, b, 359)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 524138, 220, 31849)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 167, f, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = f
	goto b
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = z
	goto k
m:
	g = Fn2904(m, e, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn1088(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		d = o
		goto b
	}
	H = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = H
	if l0 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
n:
	d = g
	goto b
}
func Fn1232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, f, q, r, d, s, t, b, w, g, x, y, z i
	var h, A, B, C, D, E, j, F, G, H, J, k, K, L, N, O i
	var P, c i
	if u(l1) <= u(l0) {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 530688, 357, 489204)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 51, 103, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	f = 0
	q = Fn3692(m, 256, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = f
		goto b
	}
	d = 0
	s = Fn3725(m, d, d, 380)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = d
		goto b
	}
	b = Fn3731(m, 12, 530688, 367)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	g = Fn4781(m, 0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	if g != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 530688, 373, 489204)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 51, 524303, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn3734(m, b, 530688, 374)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
b:
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	if l1 == 0 {
		goto e
	}
	C = Fn1233(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn1234(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	j = 0
	*I(p.Add(a, v(u(b))+4)) = j
	F = *I(p.Add(a, base.MemoryEA(m, 17636700, 0, 4)))
	G = Fn9568(m, F, b)
	a = m.M
	if G == j {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 530688, 398, 489204)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 51, 101, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn1237(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(b)))
	Fn4778(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn3734(m, b, 530688, 406)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn1604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, l, n, o, D, E, F, e, q, G, f, H, J, K, r i
	var L, s, N, c, O, t, w, x, y, P, d, Q, z, R, g, h i
	var j, k, S, T, A, U, V, W, X, Y, Z, aa, ab, B i
	_ = aa
	C = m.G0
	b = C - 32
	m.G0 = b
	l = b + 28
	n = b + 8
	if l == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = D
	E = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = E
d:
	if n == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = F
e:
	e = b + 16
	q = b + 12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if f != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = -1
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if K == 16 {
		goto h
	}
	t = 77
	w = 105
i:
	x = 0
	g = t
	h = x
	j = w
	k = x
c:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 527284, g, 433415)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 5, j, A, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn1151(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn1721(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = 0
j:
	m.G0 = b + 32
	return B
b:
	goto g
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = H
	if q == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = J
	goto b
k:
	Fn1151(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = Fn3238(m, l0, Z, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = 1
	goto j
l:
	y = 0
	P = *I(p.Add(a, v(u(b))+20))
	d = Fn1148(m, y, b+28, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	g = 91
	h = c
	j = s
	k = y
	goto c
h:
	r = *I(p.Add(a, v(u(b))+12))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = L
	s = 104
	N = *I(p.Add(a, u(r)))
	c = Fn1605(m, l0, b+24, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	t = 86
	w = s
	goto i
a:
	return 0
m:
	z = Fn1027(m, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = z
	if z != 0 {
		goto k
	}
	g = 97
	h = c
	j = 109
	k = d
	goto c
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, x, y, c, z, A, C, D, E, F, G, H, K, L, N, O i
	var P, Q, n, o, q, R, S, r, d, g, s, h, t, e, f, k i
	var T, U, V, w, W, X i
	var Y, Z j
	if l2 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	x = i(*B(p.Add(a, u(l0))))
	y = x | 64
	*B(p.Add(a, u(l0))) = b(y)
	c = l0 + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	m.T0[l].(func(*base.Module, i, i, i))(m, l0, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Y = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = Y + 1
	if 65279 < u(l2) {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	D = C ^ i(u(l2)>>8)
	*B(p.Add(a, u(c))) = b(D)
	n = 2
	o = 17
d:
	q = l0 + o
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	S = R ^ l2
	*B(p.Add(a, u(q))) = b(S)
	r = l1
	d = l2
	g = n
e:
	s = 16 - g
	if u(d) < u(s) {
		goto f
	}
	h = s
g:
	t = d - h
	e = r
	f = l0 + 16 + g
	k = h
h:
	if k == 0 {
		goto i
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	V = T ^ U
	*B(p.Add(a, u(f))) = b(V)
	w = 1
	e = e + w
	f = f + w
	k = k + -1
	goto h
a:
	return
b:
	return
c:
	E = i(*B(p.Add(a, v(u(l0))+16)))
	F = E ^ -1
	*B(p.Add(a, v(u(l0))+16)) = b(F)
	G = i(*B(p.Add(a, v(u(l0))+17)))
	H = G ^ 254
	*B(p.Add(a, v(u(l0))+17)) = b(H)
	K = i(*B(p.Add(a, v(u(l0))+18)))
	L = K ^ i(u(l2)>>24)
	*B(p.Add(a, v(u(l0))+18)) = b(L)
	N = i(*B(p.Add(a, v(u(l0))+19)))
	O = N ^ i(u(l2)>>16)
	*B(p.Add(a, v(u(l0))+19)) = b(O)
	P = i(*B(p.Add(a, v(u(l0))+20)))
	Q = P ^ i(u(l2)>>8)
	*B(p.Add(a, v(u(l0))+20)) = b(Q)
	n = 6
	o = 21
	goto d
f:
	h = d
	goto g
i:
	W = *I(p.Add(a, v(u(l0))+44))
	m.T0[l].(func(*base.Module, i, i, i))(m, c, c, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Z = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = Z + 1
	if t != 0 {
		r = e
		d = t
		g = 0
		goto e
	}
	goto a
	goto a
}
func Fn4080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, f, o, q, r, s i
	var F, G, g, h, H, t, c, I, d, K, e, L, w, N, O, x j
	var P, y, Q, z, R, A, S, C, T, D, V, E, W, X, Y, Z j
	var aa, ab, ac, ad j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	l = l1 + k&15<<4
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	G = *J(p.Add(a, u(l)))
	n = k
	f = 14
	g = F
	h = G
	for {
		o = l1 + n&-16
		H = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
		t = 4
		c = H ^ (h<<60 | j(v(g)>>(uint(t)%64)))
		I = *J(p.Add(a, u(o)))
		d = I ^ j(v(h)>>(uint(t)%64))
		K = j(*U(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(g)&15<<2)), 9518000, 4))))
		e = d ^ K<<32
		if f == -1 {
			break
		}
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
		r = 15
		s = l1 + q&r<<4
		L = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
		w = 4
		N = *J(p.Add(a, u(s)))
		O = j(*U(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(c)&r<<2)), 9518000, 4))))
		n = q
		f = f + -1
		g = L ^ (d<<60 | j(v(c)>>(uint(w)%64)))
		h = N ^ j(v(e)>>(uint(w)%64)) ^ O<<32
		continue
		break
	}
	*B(p.Add(a, v(u(l0))+15)) = b(c)
	*B(p.Add(a, v(u(l0))+7)) = b(d)
	x = 8
	P = j(v(c) >> (uint(x) % 64))
	*B(p.Add(a, v(u(l0))+14)) = b(P)
	y = 16
	Q = j(v(c) >> (uint(y) % 64))
	*B(p.Add(a, v(u(l0))+13)) = b(Q)
	z = 24
	R = j(v(c) >> (uint(z) % 64))
	*B(p.Add(a, v(u(l0))+12)) = b(R)
	A = 32
	S = j(v(c) >> (uint(A) % 64))
	*B(p.Add(a, v(u(l0))+11)) = b(S)
	C = 40
	T = j(v(c) >> (uint(C) % 64))
	*B(p.Add(a, v(u(l0))+10)) = b(T)
	D = 48
	V = j(v(c) >> (uint(D) % 64))
	*B(p.Add(a, v(u(l0))+9)) = b(V)
	E = 56
	W = j(v(c) >> (uint(E) % 64))
	*B(p.Add(a, v(u(l0))+8)) = b(W)
	X = j(v(d) >> (uint(x) % 64))
	*B(p.Add(a, v(u(l0))+6)) = b(X)
	Y = j(v(d) >> (uint(y) % 64))
	*B(p.Add(a, v(u(l0))+5)) = b(Y)
	Z = j(v(d) >> (uint(z) % 64))
	*B(p.Add(a, v(u(l0))+4)) = b(Z)
	aa = j(v(e) >> (uint(A) % 64))
	*B(p.Add(a, v(u(l0))+3)) = b(aa)
	ab = j(v(e) >> (uint(C) % 64))
	*B(p.Add(a, v(u(l0))+2)) = b(ab)
	ac = j(v(e) >> (uint(D) % 64))
	*B(p.Add(a, v(u(l0))+1)) = b(ac)
	ad = j(v(e) >> (uint(E) % 64))
	*B(p.Add(a, u(l0))) = b(ad)
	return
}
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, A, e, n, B, o, f, q, r, g, h, C, D, s, c, d i
	var E, t, w, x, F, k, l, y, G, H, z i
	var K, L j
	b = Fn3730(m, 20, 526813, 90)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l0 != 0 {
		goto e
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, u(b))) = e
f:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	*I(p.Add(a, v(u(b))+4)) = q
	return b
c:
	return z
b:
	Fn4778(m, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		z = 0
		goto c
	}
a:
	return 0
g:
	r = 4
	if r < f {
		goto h
	}
	g = r
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	h = Fn3731(m, g<<2, 526813, 110)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = h
	if h == 0 {
		goto b
	}
	D = *I(p.Add(a, u(b)))
	s = 0
	c = s
	d = s
j:
	if D <= c {
		z = b
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(E+d)), 0, 4)))
	if t == 0 {
		goto d
	}
	w = h + d
	x = m.T0[l1].(func(*base.Module, i) i)(m, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = x
	if x != 0 {
		goto d
	}
	k = c
	l = w + -4
k:
	if k < 1 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if y == 0 {
		goto l
	}
	m.T0[l2].(func(*base.Module, i))(m, y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	k = k + -1
	l = l + -4
	goto k
e:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = K
	n = 16
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = B
	o = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = L
	f = *I(p.Add(a, u(l0)))
	if f != 0 {
		goto g
	}
	goto f
h:
	g = f
	goto i
d:
	c = c + 1
	d = d + 4
	goto j
}
func Fn5194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, b, q, j, d, r, k, g, s, t, w, c, l, x, y i
	var z, A, B, C, D, E, F, G, n, H, J, K, h, L, N, O i
	var P, Q, R, f i
	o = m.G0
	e = o - 16
	m.G0 = e
	b = Fn5195(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	j = b + 4
	d = 0
g:
	if l2 != 0 {
		goto h
	}
	k = -1
i:
	if k <= d {
		goto j
	}
	g = 0
	if l2 == g {
		c = g
		goto b
	}
	if d < 0 {
		c = g
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if s <= d {
		c = 0
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+d<<2)), 0, 4)))
	c = w
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	x = Fn9471(m, l, 31600)
	a = m.M
	if x != 0 {
		goto k
	}
	y = Fn5302(m, c, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
d:
	Fn5196(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 0
e:
	m.G0 = e + 16
	return f
l:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 523457, 76, 792681)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = P
	Fn2574(m, 34, 106, 202486, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
f:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 523457, 64, 792681)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 34, 524301, h, h)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = h
		goto e
	}
a:
	return 0
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if D != 0 {
		f = b
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if E != 0 {
		f = b
		goto e
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 523457, 83, 792681)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 34, 151, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = r
	goto i
c:
	d = d + 1
	goto g
k:
	A = Fn9471(m, l, 349887)
	a = m.M
	if A != 0 {
		goto l
	}
	B = Fn5302(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn7528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, l, n, e, f, o, q, r, s, t, w, g, x i
	var y, h, z, A, d i
	c = 0
	j = m.G0
	b = j - 352
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4))) = c
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == 0 {
		goto c
	}
	l = Fn7549(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	e = Fn3819(m, l1, 66308)
	a = m.M
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, b+288, i(0), i(50))
	*I(p.Add(a, v(u(b))+284)) = b + 288
	base.MemoryFill(m, b+16, i(0), i(256))
	*I(p.Add(a, v(u(b))+12)) = b + 16
	f = Fn3819(m, l1, 155499)
	a = m.M
	o = Fn3856(m, e, b+284, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto d
	}
	if f == 0 {
		goto f
	}
	r = Fn3856(m, f, b+12, 256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto d
	}
f:
	t = Fn7550(m, l0, b+288, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
e:
	g = Fn3819(m, l1, 365885)
	a = m.M
	if g == 0 {
		goto c
	}
	x = Fn3847(m, g, b+348)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		d = c
		goto a
	}
	h = *I(p.Add(a, v(u(b))+348))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if z&2 != 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if h != A {
		d = c
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4))) = h
c:
	d = 1
a:
	m.G0 = b + 352
	return d
b:
	return 0
d:
	d = 0
	goto a
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var x, y, f, g, h, j, k, d, c, b, z, l, n, o, q, r i
	var e, s, t, w, A, B i
	if u(1073741814-l1) < u(l2) {
		goto e
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	y = *I(p.Add(a, u(l0)))
	if 536870898 < u(l1) {
		d = 1073741815
		goto f
	}
	f = l2 + l1
	g = l1 << 1
	if u(g) < u(f) {
		goto g
	}
	h = g
h:
	j = 1
	k = h | j + j
	if 1073741824 <= u(k) {
		goto i
	}
	d = k
f:
	if x < 0 {
		goto j
	}
	c = l0
k:
	b = Fn9012(m, d<<2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	l = l4 << 2
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, b, c, l)
b:
	if l6 == 0 {
		goto c
	}
	n = l6 << 2
	if n == 0 {
		goto c
	}
	base.MemoryCopy(m, b+l4<<2, l7, n)
c:
	o = l5 + l4
	q = l3 - o
	if l3 == o {
		goto d
	}
	r = q << 2
	if r == 0 {
		goto d
	}
	e = 2
	s = l4 << (uint(e) % 32)
	base.MemoryCopy(m, b+s+l6<<(uint(e)%32), c+s+l5<<(uint(e)%32), r)
d:
	t = l1 + 1
	if t == 2 {
		goto l
	}
	Fn9018(m, c, t<<2)
	a = m.M
l:
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, v(u(l0))+8)) = d | -2147483648
	w = l6 + l4 + q
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w<<2)), 0, 4))) = 0
	return
i:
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
	Fn7970(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = f
	goto h
j:
	c = y
	goto k
a:
	return
}
func Fn8749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, k, G, l, c, n, o, q, d, e, J, K, r, s, t i
	var L, N, O, P, Q, R, w, f, x, y, z, g, j, S, T, A i
	var C, D, U, V, W, X, Y, Z, aa i
	_ = U
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = i(*H(p.Add(a, v(u(l0))+5)))
	k = 26
	Fn8730(m, E, l1, F<<(uint(k)%32)>>(uint(k)%32), 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+3) <= u(n) {
		r = l
		s = c
		goto c
	}
	o = n << 1
	q = c + 995
	if u(q) < u(o) {
		goto d
	}
	d = q
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, l, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l1))+4))
	r = e
	s = K
c:
	t = r + s
	L = 0
	N = i(*H(p.Add(a, base.MemoryEA(m, 0, 1535880, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(N)
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 1535882, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+2)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = P + 3
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn8730(m, Q, l1, 19, L)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, v(u(l1))+8))
	if u(f+3) <= u(x) {
		A = w
		C = f
		goto f
	}
	y = x << 1
	z = f + 995
	if u(z) < u(y) {
		goto g
	}
	g = z
h:
	*I(p.Add(a, v(u(l1))+8)) = g
	j = Fn9061(m, w, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	A = j
	C = T
f:
	D = A + C
	U = 0
	V = i(*H(p.Add(a, base.MemoryEA(m, 0, 1550076, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(V)
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 1550078, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+2)), 0, 1))) = b(W)
	X = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = X + 3
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn8730(m, Y, l1, 17, 1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return
	}
a:
	return
b:
	Fn9185(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = o
	goto e
g:
	g = y
	goto h
}
func Fn8785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, k, l, c, n, o, q, d, e, F, G, r, s, t, H, K i
	var L, N, O, w, f, x, y, z, g, h, P, Q, A, C, D, R i
	var S, T, U i
	var V, W, X j
	_, _ = H, R
	E = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = 0
	l = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, v(u(l1))+8))
	if u(c+9) <= u(n) {
		r = l
		s = c
		goto c
	}
	o = n << 1
	q = c + 1001
	if u(q) < u(o) {
		goto d
	}
	d = q
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, l, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l1))+4))
	r = e
	s = G
c:
	t = r + s
	H = 0
	V = *J(p.Add(a, base.MemoryEA(m, 0, 1021252, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = V
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 1021260, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 1))) = b(K)
	L = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = L + 9
	Fn8741(m, l0+12, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	w = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, v(u(l1))+8))
	if u(f+11) <= u(x) {
		A = w
		C = f
		goto g
	}
	y = x << 1
	z = f + 1003
	if u(z) < u(y) {
		goto h
	}
	g = z
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, w, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l1))+4))
	A = h
	C = Q
g:
	D = A + C
	R = 0
	X = *J(p.Add(a, base.MemoryEA(m, 0, 1522130, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = X
	S = *I(p.Add(a, base.MemoryEA(m, 0, 1522137, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+7)), 0, 4))) = S
	*I(p.Add(a, v(u(l1))+20)) = k
	T = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = T + 11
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
	d = o
	goto e
a:
	return
f:
	O = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = k
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
h:
	g = y
	goto i
}
func Fn8935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, d, q, r, s, t, g, h, N, O, w, x, P, y, e i
	var z, A, C, D, E, k, l, Q, F, G, K, L, R, c, S, T i
	var U, V, W, X, Y, Z i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(n) < 4294967296 {
		e = f
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	d = base.I32_wrap_i64(j(v(n) >> 32))
	q = f + d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(q) <= u(r) {
		w = f
		x = o
		goto d
	}
	s = r << 1
	t = q + 992
	if u(t) < u(s) {
		goto e
	}
	g = t
f:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, o, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l1))+4))
	w = O
	x = h
d:
	if d == 0 {
		goto g
	}
	base.MemoryCopy(m, x+w, base.I32_wrap_i64(n), d)
g:
	P = *I(p.Add(a, v(u(l1))+4))
	y = P + d
	*I(p.Add(a, v(u(l1))+4)) = y
	e = y
c:
	z = *I(p.Add(a, u(l1)))
	A = e + 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(A) <= u(C) {
		G = e
		K = A
		L = z
		goto h
	}
	D = C << 1
	E = e + 993
	if u(E) < u(D) {
		goto i
	}
	k = E
j:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, z, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l1))+4))
	G = F
	K = F + 1
	L = l
h:
	*I(p.Add(a, v(u(l1))+4)) = K
	R = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(L+G)), 0, 1))) = b(R)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	m.T0[T].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if V&192 == 64 {
		goto k
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	return
b:
	Fn9185(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = s
	goto f
a:
	return
i:
	k = D
	goto j
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, q, g, e, h, j, f, r, k, l, n, s, o, t, b i
	if l1 == 0 {
		return 0
	}
	if l2 == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = base.I32_extend8_s(c)
	if d < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
d:
	return base.B2i32(d != 0)
b:
	return b
a:
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = 25
	b = -1
	goto b
c:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17643464, 4)))
	if q != 0 {
		goto e
	}
	if l0 == 0 {
		b = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d & 57343
	return 1
e:
	g = c + -194
	if 50 < u(g) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 9719984, 4)))
	if 3 < u(l2) {
		goto f
	}
	if e<<(uint(l2*6+-6)%32) < 0 {
		goto a
	}
f:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	j = i(u(h) >> 3)
	if 7 < u(j+-16|(j+e>>26)) {
		goto a
	}
	f = h + -128 | e<<6
	if f < 0 {
		goto g
	}
	if l0 == 0 {
		b = 2
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	return 2
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	k = r + -128
	if 63 < u(k) {
		goto a
	}
	l = f << 6
	n = k | l
	if l < 0 {
		goto h
	}
	if l0 == 0 {
		b = 3
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = n
	return 3
h:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	o = s + -128
	if 63 < u(o) {
		goto a
	}
	if l0 == 0 {
		b = 4
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o | n<<6
	return 4
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var W u
	a := m.M
	var X, Y, Z, aa, o, w, e, x, ab, y, z, A, d, C, ac, D i
	var ad, E, q, F, G, b, H, K, L, N, r, ae, O, af, P, h i
	var ag, ah, ai, Q, R, aj, f, ak, S, j, al, T, am, an, k, c i
	var l, n, ao, g, s, t, ap, aq, ar, V, as i
	_ = ar
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 4)))
	if 0 <= X {
		goto f
	}
	G = 1
g:
	b = l2 * l1
	H = *I(p.Add(a, v(u(l3))+16))
	if H != 0 {
		P = H
		goto h
	}
	K = 0
	L = *I(p.Add(a, v(u(l3))+68))
	*I(p.Add(a, v(u(l3))+68)) = L + -1 | L
	N = *I(p.Add(a, u(l3)))
	if N&8 == K {
		goto i
	}
	*I(p.Add(a, u(l3))) = N | 32
	O = -1
j:
	if O != 0 {
		g = K
		goto a
	}
	af = *I(p.Add(a, v(u(l3))+16))
	P = af
h:
	h = *I(p.Add(a, v(u(l3))+20))
	if u(b) <= u(P-h) {
		goto k
	}
	ag = *I(p.Add(a, v(u(l3))+32))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, l3, l0, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	g = ah
a:
	if G != 0 {
		goto d
	}
	s = l3 + 72
l:
	W++
	if W&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ap = 0
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(t), base.Ui32(ap)))
	if t != aq {
		goto l
	}
	if t&1073741824 == 0 {
		goto d
	}
	ar = Fn9368(m, s, 1)
	a = m.M
d:
	if g != b {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	V = 0
o:
	return V
f:
	Y = *I(p.Add(a, v(u(l3))+72))
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+376)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	if Y&-1073741825 != o {
		goto p
	}
	F = 0
q:
	G = base.B2i32(F == 0)
	goto g
p:
	w = 1
	e = l3 + 72
	x = 0
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(x), base.Ui32(o)))
	if ab == x {
		q = w
		goto e
	}
	y = 0
	z = o | 1073741824
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(y), base.Ui32(z)))
	if A == y {
		q = w
		goto e
	}
	d = A
r:
	if d&1073741824 == 0 {
		goto s
	}
	D = d
t:
	Fn9503(m, e, 0, D, 1)
	a = m.M
u:
	ad = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(ad), base.Ui32(z)))
	if E != 0 {
		d = E
		goto r
	}
	q = 1
e:
	F = q
	goto q
s:
	C = d | 1073741824
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(C)))
	if ac != d {
		goto u
	}
	D = C
	goto t
i:
	*J(p.Add(a, v(u(l3))+4)) = 0
	r = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(l3))+24)) = r
	*I(p.Add(a, v(u(l3))+20)) = r
	ae = *I(p.Add(a, v(u(l3))+44))
	*I(p.Add(a, v(u(l3))+16)) = r + ae
	O = 0
	goto j
k:
	Q = 0
	if b != 0 {
		goto v
	}
	k = l0
	c = b
	l = h
	n = Q
b:
	if c == 0 {
		goto w
	}
	base.MemoryCopy(m, l, k, c)
w:
	ao = *I(p.Add(a, v(u(l3))+20))
	*I(p.Add(a, v(u(l3))+20)) = ao + c
	g = n + c
	goto a
c:
	return 0
v:
	R = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 4)))
	if !(R <= aj) {
		k = l0
		c = b
		l = h
		n = Q
		goto b
	}
	f = R
x:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+b+f+-1)), 0, 1))))
	if ak == 10 {
		goto y
	}
	S = f + -1
	if b+S != 0 {
		f = S
		goto x
	}
	k = l0
	c = b
	l = h
	n = 0
	goto b
y:
	j = b + f
	al = *I(p.Add(a, v(u(l3))+32))
	T = m.T0[al].(func(*base.Module, i, i, i) i)(m, l3, l0, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if u(T) < u(j) {
		g = T
		goto a
	}
	an = *I(p.Add(a, v(u(l3))+20))
	k = j + l0
	c = 0 - f
	l = an
	n = j
	goto b
m:
	as = base.I32_div_u_s(g, l1)
	return as
n:
	V = l2
	goto o
}
func Fn9598(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var o, a, d, b, k, l, e i
	var c, n, f, g j
	o = m.G0
	a = o - 16
	m.G0 = a
	d = base.I32_wrap_i64(j(v(l1)>>48)) & 32767
	if u(d) < 16383 {
		e = 0
	} else {
		if 4294967263 < u(d+-16415) {
			c = l1&281474976710655 | 281474976710656
			b = 16495 - d
			if b&64 == 0 {
				if b == 0 {
					f = l0
					g = c
				} else {
					n = base.I64_extend_i32_u(b)
					f = c<<(uint(base.I64_extend_i32_u(64-b))%64) | j(v(l0)>>(uint(n)%64))
					g = j(v(c) >> (uint(n) % 64))
				}
			} else {
				f = j(v(c) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
				g = 0
			}
			*J(p.Add(h, base.MemoryEA(m, v(u(a)), 0, 8))) = f
			*J(p.Add(h, base.MemoryEA(m, v(u(a)), 8, 8))) = g
			k = *I(p.Add(h, u(a)))
			if -1 < l1 {
				l = k
			} else {
				l = 0 - k
			}
			e = l
		} else {
			e = base.I32_wrap_i64(l1>>63) ^ 2147483647
		}
	}
	m.G0 = a + 16
	return e
}
func Fn10754(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var c, n, o, q, N, g, r, h, s, t, e, f, w d
	var x, y, z, O, P, Q, R, S, T, U, V, W, X, Y, A, j i
	var C, k, E, F, G, l, H, K, Z, aa, L i
	_ = Z
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_eq(c, c) != 0 {
		goto e
	}
	*J(p.Add(a, u(l1))) = 0
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if y == x {
		goto f
	}
	z = y + x
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	Q = O | P
	*B(p.Add(a, u(z))) = b(Q)
a:
	l = 1
b:
	H = 1
	K = 0
	Z = Fn10626(m, l0, H, 1264, H, K, K)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	L = l
h:
	return L
e:
	if base.F64_lt(c, d(0)) == 0 {
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if W&1 == 0 {
		goto c
	}
	*J(p.Add(a, u(l1))) = 0
	l = 2
	goto b
f:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if R != 1 {
		goto i
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(S)
	T = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = V
i:
	goto a
c:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	if X != 0 {
		e = l2
		f = c
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+96))
	A = i(*B(p.Add(a, v(u(l0))+145)))
	j = Y - A
	if u(j) < 309 {
		E = j
		q = d(1)
		goto j
	}
	C = j
	n = d(1)
k:
	o = base.F64_mul(n, d(1e+308))
	k = C + -308
	if 308 < u(k) {
		C = k
		n = o
		goto k
	}
	E = k
	q = o
j:
	F = 3
	N = *D(p.Add(a, base.MemoryEA(m, v(u(E<<(uint(F)%32))), 9722720, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(F)%32))), 9722720, 8)))
	r = base.F64_add(base.F64_mul(q, N), base.F64_div(d(-1), g))
	if base.F64_lt(l2, r) != 0 {
		goto l
	}
	h = r
m:
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		e = h
		f = c
		goto d
	}
	s = base.F64_floor(c)
	t = base.F64_add(s, base.F64_div(base.F64_nearest(base.F64_mul(base.F64_sub(c, s), g)), g))
	*D(p.Add(a, u(l1))) = t
	e = h
	f = t
d:
	w = base.F64_neg(e)
	if base.F64_lt(f, w) == 0 {
		goto n
	}
	*D(p.Add(a, u(l1))) = w
	l = 2
	goto b
l:
	h = l2
	goto m
n:
	G = 0
	if base.F64_gt(f, e) == G {
		L = G
		goto h
	}
	*D(p.Add(a, u(l1))) = e
	goto a
g:
	return 0
}
func Fn11609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, c, s, f, e, t, h, w, x, g, y, z, l, A, C i
	var D, E, F, G, H, K, L, N i
	var O, n, o, q j
	_ = L
	d = 0
	r = m.G0
	c = r - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(d)
	*I(p.Add(a, v(u(c))+84)) = d
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = -2
	s = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if e == 0 {
		g = d
		goto b
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(t)
	h = *I(p.Add(a, v(u(f))+v(k[0])))
	w = *I(p.Add(a, base.MemoryEA(m, v(u((6-e)<<3)), 14720976, 4)))
	x = base.I32_rem_s(h, w)
	g = h - x
b:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 732, 4)))
	l = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i, i, j))(m, l, c, O)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 2
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+88)) = b(e)
	F = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+16))
	H = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+24)) = g
	n = 0
	*J(p.Add(a, u(c))) = n
	o = base.I64_extend_i32_s(H|(G<<6|F<<12))<<24 + base.I64_extend_i32_u(g)
	K = i(*B(p.Add(a, v(u(c))+28)))
	if K != 0 {
		goto c
	}
	q = o
d:
	*J(p.Add(a, v(u(c))+40)) = q
	L = Fn65686(m, c, c+48, e)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		base.MemoryCopy(m, l1, c, i(40))
		m.G0 = c + 96
		return 0
	}
a:
	return 0
c:
	q = n - o
	goto d
}
func Fn12433(m *base.Module, l0 int32) int64 {
	a := m.M
	var R, S, q, T, U, V, W, r, X, Y, Z, aa, s, ab, ac, ad i
	var ae, t, af, ag, ah, ai, w, aj, ak, al, h, am, an, ao, ap, aq i
	var ar, as, at, au, av, x, aw, e, y, n, f, l, z, A, C, D i
	var E, F, G, H, J, K, o, ax, L, ay, az, N, g, O, aA, aB i
	var P, Q, aC, aD, aE i
	var aF, aG, aH, aI, aJ, d, c j
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(R)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 132, 4)))
	aF = m.T0[U].(func(*base.Module, i) j)(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 132, 4)))
	aG = m.T0[Y].(func(*base.Module, i) j)(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 132, 4)))
	aH = m.T0[ac].(func(*base.Module, i) j)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 132, 4)))
	aI = m.T0[ag].(func(*base.Module, i) j)(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	aJ = m.T0[ak].(func(*base.Module, i) j)(m, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = 0
	h = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 106, 1))))
	if an != 0 {
		c = d
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 106, 1))))
	if ap != 0 {
		c = d
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 106, 1))))
	if ar != 0 {
		c = d
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 106, 1))))
	if at != 0 {
		c = d
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 106, 1))))
	if av != 0 {
		c = d
		goto a
	}
	x = base.I32_wrap_i64(aG) + -1
	if 30 < u(x) {
		e = 3
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 9975628, 4)))
	e = aw
e:
	y = 1
	if u(e+-249) < 7 {
		n = y
		goto d
	}
	if e == 15 {
		n = y
		goto d
	}
	n = 0
d:
	if n == 0 {
		c = d
		goto a
	}
	f = base.I32_wrap_i64(aH)
	l = 0
	switch e + -245 {
	case 0, 4, 5, 6, 7, 10:
		N = l
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 8, 9:
		goto j
	default:
	}
	switch e + -15 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
j:
	az = Fn11093(m, e, f)
	a = m.M
	N = az
f:
	g = N
c:
	O = base.I32_wrap_i64(aI)
	if O != 0 {
		goto m
	}
	P = 15078284
n:
	if base.I32_wrap_i64(aJ) == 4 {
		c = d
		goto a
	}
	Q = base.I32_wrap_i64(aF)
	if g == Q {
		c = d
		goto a
	}
	aC = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	aE = base.I32_div_u_s(Q, aD)
	c = base.I64_extend_i32_u(aE)
a:
	return c
b:
	return 0
g:
	D = f - 0 - base.B2i32(f != 0)&1
	E = 65
	if u(D) < u(E) {
		goto o
	}
	F = E
p:
	G = F - l
	H = 9
	J = base.I32_div_s(G, H)
	K = -9
	o = 2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u((J*K+G)<<(uint(o)%32)+i(k[1]))), 0, 4)))
	L = base.I32_div_s(l, H)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u((L*K+l)<<(uint(o)%32)+i(k[1]))), 0, 4)))
	g = ax + (J+L)<<(uint(o)%32) + ay
	goto c
l:
	g = i(u(f)>>3) + base.B2i32(f&7 != 0)
	goto c
i:
	z = 8
	A = base.I32_div_s(i(7), z)
	if 4 < u(A) {
		goto q
	}
	C = A
r:
	g = C
	goto c
h:
	g = 1
	goto c
k:
	g = f
	goto c
q:
	C = z
	goto r
o:
	F = D
	goto p
m:
	aA = Fn52007(m, O, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	P = aA
	goto n
}
func Fn13297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, q, r, s, t, w, x, y, z, A, C, D, E, F, G i
	var H, d, J, K, L, N, O, P, Q, R, S, T, U, V, W, X i
	var Y, e, Z, f, g, aa, ab, h i
	var k, l, n j
	_, _ = L, aa
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	r = o & (q ^ -1)
	*B(p.Add(a, u(c))) = b(r)
b:
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l1, A, C, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if s != 1 {
		goto b
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(t)
	goto b
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != 0 {
		goto g
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 136, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return 3
	}
a:
	return 0
g:
	if u(d) < 9 {
		goto h
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))))
	if O&32 != 0 {
		goto i
	}
	k = 9223372036854775807
j:
	n = k
k:
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	e = m.T0[Y].(func(*base.Module, i, j, i) i)(m, l1, n, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e != 0 {
		h = e
		goto c
	}
	f = 1
	g = 0
	aa = Fn10626(m, l1, f, 1264, f, g, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
c:
	return h
h:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	l = m.T0[Q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d != 8 {
		goto d
	}
	if -1 < l {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if S&32 == 0 {
		n = 9223372036854775807
		goto k
	}
d:
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, j, i) i)(m, l1, l, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto c
i:
	k = -1
	goto j
}
func Fn15255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, l, n, O, P, Q, t, R, T, U, c, w, V, W i
	var X, f, Y, x, Z, y, aa, ab, ac, ad, g, ae, z, af, A, ag i
	var ah, B, h, d, C, o, ai, D, aj, q, E, ak, F, k, e, G i
	var r, al, H, am, s, K, an i
	var ao j
	_, _, _, _, _ = O, V, Y, ab, ae
	L = m.G0
	b = L - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	Fn15252(m, l0, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+16))
	n = *I(p.Add(a, v(u(b))+12))
	if l != n {
		goto b
	}
	O = Fn28761(m, l1, 925420, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 12
	F = b + 28
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if e == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if e == G {
		s = e
		K = k
		goto e
	}
	r = G + -40
f:
	al = Fn15513(m, r)
	a = m.M
	if e != al {
		r = r + -40
		goto f
	}
	H = *I(p.Add(a, u(F)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	s = am
	K = H
e:
	*I(p.Add(a, v(u(k))+4)) = e
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9018(m, s, an-s)
	a = m.M
d:
	m.G0 = b + 32
	return
a:
	ah = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 12
	B = b + 28
	h = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if d == 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if d == C {
		q = d
		E = h
		goto h
	}
	o = C + -40
i:
	ai = Fn15513(m, o)
	a = m.M
	if d != ai {
		o = o + -40
		goto i
	}
	D = *I(p.Add(a, u(B)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	q = aj
	E = D
h:
	*I(p.Add(a, v(u(h))+4)) = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, q, ak-q)
	a = m.M
g:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	return
b:
	Q = base.I32_div_s(l-n, i(40))
	t = 1
	Fn15217(m, n, l, b+27, 62-base.I32_clz(Q)<<(uint(t)%32), t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, v(u(b))+12))
	c = U
	w = 1
j:
	if c == T {
		goto c
	}
	if w&1 != 0 {
		goto k
	}
	V = Fn9813(m, l1, 44)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	Y = base.B2i32(f < 0)
	if f < 0 {
		goto l
	}
	x = c
m:
	Z = *I(p.Add(a, v(u(c))+4))
	if f < 0 {
		goto n
	}
	y = f
o:
	Fn26873(m, l0, l1, x, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn28764(m, l1, 1015363, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	ae = base.B2i32(g < 0)
	if g < 0 {
		goto p
	}
	z = c + 12
q:
	af = *I(p.Add(a, v(u(c))+16))
	if g < 0 {
		goto r
	}
	A = g
s:
	Fn26873(m, l0, l1, z, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = c + 40
	w = 0
	goto j
l:
	x = X
	goto m
n:
	y = Z
	goto o
p:
	z = ad
	goto q
r:
	A = af
	goto s
}
func Fn15818(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, k, q, r, s, t, l, w, d, n, o i
	var c, x, y, z j
	b = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = b
	*J(p.Add(a, v(u(l0))+120)) = c
	*I(p.Add(a, v(u(l0))+76)) = b
	*I(p.Add(a, v(u(l0))+68)) = b
	*J(p.Add(a, v(u(l0))+60)) = c
	*J(p.Add(a, u(l0))) = c
	e = l0 + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	f = 8
	g = l0 + f
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	h = 16
	k = l0 + h
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c
	q = 28
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(b))
	r = 32
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(b))
	s = 40
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(40), 4))), u(b))
	t = 64
	*I(p.Add(a, v(u(l0))+44)) = t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(60), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(b))
	*I(p.Add(a, v(u(l0))+52)) = l0 + q
	*I(p.Add(a, v(u(l0))+48)) = 8650
	*I(p.Add(a, v(u(l0))+56)) = f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	*J(p.Add(a, v(u(l0))+80)) = c
	*I(p.Add(a, v(u(l0))+72)) = s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(b))
	*I(p.Add(a, v(u(l0))+24)) = 4
	l = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4))), u(b))
	*I(p.Add(a, v(u(l0))+116)) = l
	*J(p.Add(a, v(u(l0))+108)) = 103079215104
	*J(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+88)) = 8917
	*I(p.Add(a, v(u(l0))+96)) = 8918
	*I(p.Add(a, v(u(l0))+156)) = b
	*I(p.Add(a, v(u(l0))+128)) = b
	*I(p.Add(a, v(u(l0))+92)) = 15060140
	w = m.G0
	d = w - r
	n = d + h
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	o = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = c
	x = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = x
	y = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8))) = y
	z = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+148)), 0, 8))) = z
	return l0
}
func Fn15831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, A, j, f, C, k, b, l, n, D, E, o, q, r, s i
	var g, F, t, G, e, H, w, J, x, y, K, c, L, N, O, P i
	var h, Q, R i
	_, _ = A, H
	if l0 == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	A = base.B2i32(d < 0)
	if d < 0 {
		goto e
	}
	j = d
f:
	if j == 0 {
		goto b
	}
	f = l0 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d < 0 {
		goto g
	}
	k = f
h:
	b = k
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+224)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+220)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 4)))
	if n != D {
		goto j
	}
	if l == 0 {
		goto a
	}
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+125)), 0, 1))))
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if o != 0 {
		goto k
	}
	q = 9359917
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4)))
	if r != 0 {
		goto m
	}
	s = 9359917
n:
	g = Fn15790(m, q, s, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if g == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 4))) = l
	*I(p.Add(a, v(u(g))+220)) = n
a:
	t = b + 232
	G = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, v(u(l0))+4))
	H = base.B2i32(e < 0)
	if e < 0 {
		goto o
	}
	w = f
p:
	J = *I(p.Add(a, v(u(l0))+12))
	if e < 0 {
		goto q
	}
	x = e
r:
	if t != w+x*232 {
		b = t
		goto i
	}
b:
	if l1 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = *I(p.Add(a, u(l1)))
	if y == K {
		goto d
	}
	c = y + -16
s:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	h = Fn15790(m, O, P, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if h == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 224, 4))) = L
	*I(p.Add(a, v(u(h))+220)) = N
t:
	R = *I(p.Add(a, u(l1)))
	if c != R {
		c = c + -16
		goto s
	}
d:
	return
e:
	j = z
	goto f
g:
	k = C
	goto h
k:
	q = o
	goto l
m:
	s = r
	goto n
c:
	return
o:
	w = G
	goto p
q:
	x = J
	goto r
}
func Fn15934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var B, c, g, r, d, s, t, e, h, u, j, v, w, a, x, k i
	var b, l, y, z, n, f, o, q, A i
	B = m.G0
	c = B - 64
	g = l1 - l0
	r = 60
	d = base.I32_div_s(g, r)
	s = l2 - l1
	t = base.I32_div_s(s, r)
	if d == t {
		goto b
	}
	h = t
	j = d
	e = h
	u = j
c:
	v = base.I32_rem_s(u, e)
	if v != 0 {
		h = v
		j = e
		e = h
		u = j
		goto c
	}
	w = l0 + e*60
d:
	a = w + -60
	base.MemoryCopy(m, c+4, a, i(60))
	k = a
	l = a + g
	x = k
	b = l
e:
	base.MemoryCopy(m, x, b, i(57))
	y = 60
	z = base.I32_div_s(l2-b, y)
	if d < z {
		goto f
	}
	n = l0 + (d-z)*y
g:
	if n != a {
		k = b
		l = n
		x = k
		b = l
		goto e
	}
	base.MemoryCopy(m, b, c+4, i(57))
	if a != l0 {
		w = a
		goto d
	}
	return l0 + s
b:
	if l0 == l1 {
		goto a
	}
	if l1 == l2 {
		goto a
	}
	f = 0
h:
	o = l0 + f
	base.MemoryCopy(m, c+4, o, i(60))
	q = l1 + f
	base.MemoryCopy(m, o, q, i(57))
	base.MemoryCopy(m, q, c+4, i(57))
	if o+60 == l1 {
		goto a
	}
	A = 60
	if q+A != l2 {
		f = f + A
		goto h
	}
a:
	return l1
f:
	n = b + g
	goto g
}
func Fn15937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var B, c, g, r, d, s, t, e, h, u, j, v, w, a, b, k i
	var x, l, y, z, n, f, o, q, A i
	B = m.G0
	c = B - 48
	g = l1 - l0
	r = 36
	d = base.I32_div_s(g, r)
	s = l2 - l1
	t = base.I32_div_s(s, r)
	if d == t {
		goto b
	}
	h = t
	j = d
	e = h
	u = j
c:
	v = base.I32_rem_s(u, e)
	if v != 0 {
		h = v
		j = e
		e = h
		u = j
		goto c
	}
	w = l0 + e*36
d:
	a = w + -36
	base.MemoryCopy(m, c+12, a, i(36))
	k = a + g
	l = a
	b = k
	x = l
e:
	base.MemoryCopy(m, x, b, i(36))
	y = 36
	z = base.I32_div_s(l2-b, y)
	if d < z {
		goto f
	}
	n = l0 + (d-z)*y
g:
	if n != a {
		k = n
		l = b
		b = k
		x = l
		goto e
	}
	base.MemoryCopy(m, b, c+12, i(36))
	if a != l0 {
		w = a
		goto d
	}
	return l0 + s
b:
	if l0 == l1 {
		goto a
	}
	if l1 == l2 {
		goto a
	}
	f = 0
h:
	o = l0 + f
	base.MemoryCopy(m, c+12, o, i(36))
	q = l1 + f
	base.MemoryCopy(m, o, q, i(36))
	base.MemoryCopy(m, q, c+12, i(36))
	if o+36 == l1 {
		goto a
	}
	A = 36
	if q+A != l2 {
		f = f + A
		goto h
	}
a:
	return l1
f:
	n = b + g
	goto g
}
func Fn16976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, f, t, c, g, h, w, x, y, z, k, A, B, C, D i
	var E, l, n, F, G, H, d, o, K, L, N, q, O, e i
	var P, r, Q j
	s = m.G0
	b = s - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if f == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+116))
	c = t
	g = f << 2
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto d
	}
	k = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 196, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 268697
	Fn52178(m, 1210, 0, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	e = 1
b:
	m.G0 = b + 32
	return e
c:
	n = 1
	F = Fn12002(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = n
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = d
	P = *J(p.Add(a, v(u(l0))+144))
	r = -1
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))))
	*J(p.Add(a, v(u(l0))+144)) = P | (r<<(uint(Q)%64) ^ r)
	o = *I(p.Add(a, v(u(l0))+128))
	if u(o) < 65 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 1054617
	*I(p.Add(a, v(u(b))+4)) = o
	*I(p.Add(a, u(b))) = 899717
	Fn52178(m, 3601, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = n
	goto b
d:
	l = g + -4
	if l != 0 {
		c = c + 4
		g = l
		goto f
	}
	goto c
a:
	return 0
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4)))
	if L == 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(d))+396))
	if 1 < u(N+-1) {
		e = 0
		goto b
	}
h:
	q = 0
	Fn52178(m, 1111, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn17404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, D, e, E, h, F, G, H, f, o, q, K, k, L, N i
	var r, s, g, t, c, d, l, O, P, Q, w, x, y, z, R i
	var n j
	A = m.G0
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	if u(E-h) < 248 {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = h + 248
	f = h
c:
	if f == 0 {
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	q = (o + -10) & 255
	if 3 <= u(q) {
		k = o
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10036496, 4)))
	k = K
e:
	L = *I(p.Add(a, v(u(l0))+80))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	r = *I(p.Add(a, v(u(l0))+44))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	g = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn10646(m, f, g, base.I32_wrap_i64(j(-1)<<(uint(base.I64_extend_i32_u(i(32)))%64))^-1, g, g, g, 9359917, 15060140)
	a = m.M
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8))) = n
	*J(p.Add(a, v(u(c))+180)) = n
	*J(p.Add(a, v(u(c))+160)) = n
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	l = 15060140
	*I(p.Add(a, v(u(c))+212)) = l
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = l
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = l
	*I(p.Add(a, v(u(c))+156)) = 4
	*I(p.Add(a, u(c))) = 9774432
	O = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = O | 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 400, 4)))
	*I(p.Add(a, v(u(t))+400)) = P + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 1))) = b(s)
	*I(p.Add(a, v(u(c))+236)) = r
	*I(p.Add(a, v(u(c))+232)) = N
	*I(p.Add(a, v(u(c))+228)) = k
	*I(p.Add(a, v(u(c))+224)) = 0
	*I(p.Add(a, u(c))) = 9769800
	*I(p.Add(a, v(u(c))+96)) = L
	Q = *I(p.Add(a, v(u(c))+100))
	w = Q | s<<5&32
	x = w | 128
	if r == 15060140 {
		goto f
	}
	y = w
g:
	if k != 15 {
		goto h
	}
	z = y
i:
	*I(p.Add(a, v(u(c))+100)) = z & -17
	Fn11117(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	return f
b:
	F = Fn52150(m, e, 248)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		f = F
		goto c
	}
	m.ExcPending = 0
	m.G0 = A
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	y = x
	goto g
h:
	z = x
	goto i
}
func Fn17597(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, z, f, o, q, A, C, D, E, r, F, G, c, K, L, d i
	var N, e, O, P, s, Q, R, S, T, U, V, t, W, w, x, X i
	var y i
	var g, k, l j
	_, _, _, _ = D, Q, S, U
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 10040884
	*I(p.Add(a, v(u(l0))+4)) = 10040856
	*I(p.Add(a, u(l0))) = 10040640
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = *I(p.Add(a, v(u(l0))+36))
	if n == z {
		goto b
	}
	f = n
c:
	o = f + -104
	*I(p.Add(a, v(u(l0))+40)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+-72)), 0, 4)))
	if q == 0 {
		goto d
	}
	A = Fn17561(m, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9058(m, A)
	a = m.M
d:
	D = Fn17614(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+40))
	F = *I(p.Add(a, v(u(l0))+36))
	if r != F {
		f = r
		goto c
	}
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = G
	c = Fn17561(m, l0+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	L = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 102, 2))) = h(L)
	d = Fn17561(m, l0+104)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = k
	e = Fn17561(m, l0+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))) = b(P)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = l
	s = *I(p.Add(a, v(u(l0))+24))
	if s == 0 {
		goto e
	}
	Fn9018(m, s, 1)
	a = m.M
e:
	Q = Fn17561(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn17561(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn17561(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = l0 + 52
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9058(m, W)
	a = m.M
	w = *I(p.Add(a, v(u(t))+4))
	if w == 0 {
		goto f
	}
	Fn9018(m, w, 1)
	a = m.M
f:
	x = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9058(m, X)
	a = m.M
	y = *I(p.Add(a, v(u(x))+4))
	if y == 0 {
		goto g
	}
	Fn9018(m, y, 1)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn17810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, d, o, c, e, q, r, s, f, t, w, x, y, b, E, z i
	var g, F, G, A, h, B, k, H, C, l, n, K, L i
	var N j
	D = m.G0
	d = D - 32
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u((o-c)>>3) < u(l1) {
		goto b
	}
	if l1 == 0 {
		q = c
		goto c
	}
	e = l1 << 3
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, c, i(0), e)
d:
	q = c + e
c:
	*I(p.Add(a, v(u(l0))+4)) = q
e:
	m.G0 = d + 32
	return
f:
	Fn17819(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *I(p.Add(a, u(l0)))
	s = (c - r) >> 3
	f = s + l1
	if 536870912 <= u(f) {
		goto f
	}
	t = o - r
	w = t >> 2
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483640 {
		goto i
	}
	y = 536870911
j:
	b = Fn17817(m, d+12, y, s, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = l1 << 3
	if g == 0 {
		goto k
	}
	base.MemoryFill(m, z, i(0), g)
k:
	*I(p.Add(a, v(u(b))+8)) = z + g
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	h = G - A
	B = F - h
	if h == 0 {
		goto l
	}
	base.MemoryCopy(m, B, A, h)
l:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(l0))) = B
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = k
	H = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = k
	C = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, v(u(b))+8))
	if C == l {
		goto m
	}
	*I(p.Add(a, v(u(b))+8)) = l + (C-l+7)&-8
m:
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto n
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, K-n)
	a = m.M
n:
	goto e
g:
	x = w
	goto h
i:
	y = x
	goto j
a:
	return
}
func Fn18069(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var C, k, l, c, n, D, E, F, e, G, H, K, L, N, f, O i
	var P, Q, R, o, q, g, S, T, U, r, V, W, X, s, Y, t i
	var h, Z, d, w i
	var aa, x, y, ab, ac, z, A, ad j
	_, _, _ = D, K, Q
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if C != 1 {
		w = 0
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+36))
	l = *I(p.Add(a, v(u(l0))+40))
	if k == l {
		g = l
		goto f
	}
	c = k
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if n == 0 {
		goto h
	}
	D = Fn18122(m, n, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if F == 0 {
		goto c
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if aa == 0 {
		goto c
	}
	e = 0
	x = 0
i:
	G = *I(p.Add(a, v(u(c))+36))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e)), 0, 4)))
	K = Fn18069(m, H+-4, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = x + 1
	ab = *J(p.Add(a, v(u(c))+40))
	if v(y) < v(ab) {
		e = e + 4
		x = y
		goto i
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if N == 0 {
		goto d
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ac == 0 {
		goto d
	}
	f = 0
	z = 0
j:
	O = *I(p.Add(a, v(u(c))+48))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+f)), 0, 4)))
	Q = Fn18069(m, P+-4, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = z + 1
	ad = *J(p.Add(a, v(u(c))+56))
	if v(A) < v(ad) {
		f = f + 4
		z = A
		goto j
	}
d:
	o = c + 104
	q = *I(p.Add(a, v(u(l0))+40))
	if o != q {
		c = o
		goto g
	}
	g = q
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g+-96)), 0, 4)))
	T = Fn18123(m, S, g+-104, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	r = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if V&1 == r {
		d = r
		goto b
	}
k:
	W = Fn18083(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto l
	}
	s = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Y&1 == s {
		d = s
		goto b
	}
l:
	t = 1
	h = *I(p.Add(a, v(u(l0))+76))
	if h == 0 {
		d = t
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = Z + -1
	d = t
b:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	w = d
e:
	return w
a:
	return 0
}
func Fn18076(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var C, k, l, c, n, D, E, F, e, G, H, K, L, N, f, O i
	var P, Q, R, o, q, g, S, T, U, r, V, W, X, s, Y, t i
	var h, Z, d, w i
	var aa, x, y, ab, ac, z, A, ad j
	_, _, _ = D, K, Q
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if C != 1 {
		w = 0
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+36))
	l = *I(p.Add(a, v(u(l0))+40))
	if k == l {
		g = l
		goto f
	}
	c = k
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if n == 0 {
		goto h
	}
	D = Fn18125(m, n, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if F == 0 {
		goto c
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if aa == 0 {
		goto c
	}
	e = 0
	x = 0
i:
	G = *I(p.Add(a, v(u(c))+36))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e)), 0, 4)))
	K = Fn18076(m, H+-4, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = x + 1
	ab = *J(p.Add(a, v(u(c))+40))
	if v(y) < v(ab) {
		e = e + 4
		x = y
		goto i
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if N == 0 {
		goto d
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ac == 0 {
		goto d
	}
	f = 0
	z = 0
j:
	O = *I(p.Add(a, v(u(c))+48))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+f)), 0, 4)))
	Q = Fn18076(m, P+-4, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = z + 1
	ad = *J(p.Add(a, v(u(c))+56))
	if v(A) < v(ad) {
		f = f + 4
		z = A
		goto j
	}
d:
	o = c + 104
	q = *I(p.Add(a, v(u(l0))+40))
	if o != q {
		c = o
		goto g
	}
	g = q
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g+-96)), 0, 4)))
	T = Fn18126(m, S, g+-104, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	r = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if V&1 == r {
		d = r
		goto b
	}
k:
	W = Fn18083(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto l
	}
	s = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Y&1 == s {
		d = s
		goto b
	}
l:
	t = 1
	h = *I(p.Add(a, v(u(l0))+76))
	if h == 0 {
		d = t
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = Z + -1
	d = t
b:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	w = d
e:
	return w
a:
	return 0
}
func Fn18861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, q, g, L, N i
	var O d
	var P j
	r = 0
	s = m.G0
	c = s - 64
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
	m.G0 = c + 64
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
	L = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if N == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(P)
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
	*I(p.Add(a, u(e))) = 10110140
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18862(m, n, A)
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
	if f == o+F*48 {
		goto i
	}
	base.MemoryCopy(m, c+16, f, i(40))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = O
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	Fn18863(m, n, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	f = f + 48
	goto h
i:
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != 0 {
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
func Fn19103(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, c, S, as, at, s, au, T, U, av, aw, k, ax, V, ay, az i
	var t, aA, aB, W, aC, aD, aE, X, aF, Y, Z, aG, w, x, aH, aI i
	var aJ, aa, ab, ac, l, n, ad, ae, F, aK, f, aL, y, d, G, H i
	var aM, g, aN, z, K, e, L, h, af, aO, N, j, ag, aP, A, O i
	var aQ, ah, ai, o, aj, q, ak, C, D, E, r, aR, al, am, aS, P i
	var an, aT, ao, ap, aq, Q, R i
	ar = m.G0
	c = ar - 112
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 536, 4)))
	s = m.T0[at].(func(*base.Module, i, i) i)(m, S, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = T
	*I(p.Add(a, v(u(c))+72)) = c + 76
	*I(p.Add(a, v(u(c))+64)) = 9
	*B(p.Add(a, v(u(c))+68)) = b(T)
	*J(p.Add(a, v(u(c))+56)) = 1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 152, 4)))
	k = m.T0[aw].(func(*base.Module, i, i) i)(m, U, c+56)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	V = 0
	*I(p.Add(a, v(u(c))+20)) = V
	*I(p.Add(a, v(u(c))+16)) = c + 20
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(V)
	*J(p.Add(a, u(c))) = 1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 152, 4)))
	t = m.T0[az].(func(*base.Module, i, i) i)(m, s, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+28))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if W != 0 {
		goto h
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	if aC != 1 {
		goto i
	}
h:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 41, 1))))
	if aD != 0 {
		X = W
		goto j
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	X = aE
j:
	R = X ^ 1
c:
	m.G0 = c + 112
	return R & 1
a:
	return 0
i:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if Y != Z {
		goto k
	}
	aG = *I(p.Add(a, v(u(t))+4))
	w = 8
	x = 9
	aH = base.I32_div_s(aG+w, x)
	aI = *I(p.Add(a, v(u(k))+4))
	aJ = base.I32_div_s(aI+w, x)
	aa = *I(p.Add(a, u(t)))
	ab = base.I32_div_s(aa+w, x)
	ac = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = *I(p.Add(a, u(k)))
	ae = base.I32_div_s(ad+w, x)
	F = n + ae<<(uint(ac)%32)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aK != 0 {
		d = n
		G = ae
		goto l
	}
	if ad < 1 {
		y = n
		goto d
	}
	f = n + 4
m:
	if u(F) <= u(f) {
		y = f
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aL == 0 {
		f = f + 4
		goto m
	}
	y = f
d:
	d = y
	G = (F - y) >> 2
l:
	H = l + ab<<(uint(ac)%32)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aM != 0 {
		K = ab
		e = l
		goto n
	}
	if aa < 1 {
		z = l
		goto e
	}
	g = l + 4
o:
	if u(H) <= u(g) {
		z = g
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aN == 0 {
		g = g + 4
		goto o
	}
	z = g
e:
	K = (H - z) >> 2
	e = z
n:
	if K <= G {
		goto p
	}
	P = 1
f:
	an = P
q:
	aT = i(*B(p.Add(a, v(u(k))+12)))
	if aT == an {
		goto r
	}
	ao = -1
s:
	ap = ao
t:
	Q = ap
u:
	if aF&1 == 0 {
		goto v
	}
	R = base.B2i32(0 < Q)
	goto c
k:
	if u(Z) < u(Y) {
		goto w
	}
	aq = 1
x:
	Q = aq
	goto u
p:
	if K != G {
		goto g
	}
	L = aJ<<2 + -4
y:
	h = F + L
	af = base.B2i32(u(h) < u(d))
	if u(h) < u(d) {
		goto z
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aO == 0 {
		L = L + -4
		goto y
	}
z:
	N = aH<<2 + -4
A:
	j = H + N
	ag = base.B2i32(u(j) < u(e))
	if u(j) < u(e) {
		goto B
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aP == 0 {
		N = N + -4
		goto A
	}
B:
	if u(d) <= u(h) {
		goto C
	}
	C = d
	D = e
	E = af
	r = ag
b:
	if E != 0 {
		goto D
	}
	if r != 0 {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	al = C
	am = aR
E:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	P = base.B2i32(aS < am)
	goto f
g:
	an = 0
	goto q
D:
	if r != 0 {
		goto F
	}
	P = 1
	goto f
C:
	if u(j) < u(e) {
		C = d
		D = e
		E = af
		r = ag
		goto b
	}
	A = d
	O = e
G:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aQ != ah {
		al = A
		am = ah
		goto E
	}
	ai = 4
	o = O + ai
	aj = base.B2i32(u(j) < u(o))
	q = A + ai
	ak = base.B2i32(u(h) < u(q))
	if u(h) < u(q) {
		C = q
		D = o
		E = ak
		r = aj
		goto b
	}
	if u(o) <= u(j) {
		A = q
		O = o
		goto G
	}
	C = q
	D = o
	E = ak
	r = aj
	goto b
F:
	ap = 0
	goto t
r:
	ao = 1
	goto s
w:
	aq = -1
	goto x
v:
	R = i(u(Q) >> 31)
	goto c
}
func Fn19379(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, w, x, c, y, z, e, A, g, C, n, f, o, h, q i
	var r, D, s, E, F, G, H, J, K, L, N, O, P, Q, R, T i
	var U, k, V, W, X, l i
	var Y, Z, aa j
	_, _ = A, L
	t = m.G0
	d = t - 16
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn9782(m, d+4, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	A = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	g = e
e:
	if g == 0 {
		goto f
	}
	C = *I(p.Add(a, u(c)))
	if e < 0 {
		goto g
	}
	n = c
h:
	f = n
	o = g
i:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u(h+-97) < 26 {
		goto j
	}
	q = h
k:
	*B(p.Add(a, u(f))) = b(q)
	r = o + -1
	if r != 0 {
		f = f + 1
		o = r
		goto i
	}
f:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17826108, 4)))
	s = Fn19380(m, D, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	if s != 0 {
		goto m
	}
	k = 0
n:
	V = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < V {
		l = k
		goto c
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
	l = k
c:
	m.G0 = d + 16
	return l
b:
	K = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto o
	}
	m.ExcPending = 1
a:
	return 0
d:
	g = z
	goto e
g:
	n = C
	goto h
j:
	q = h & 95
	goto k
l:
	F = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto p
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto b
o:
	m.G0 = d
	L = Fn9042(m, i(Z))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn25232(m, 235489)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto q
	}
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	goto c
q:
	P = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		{
			m.ExcTag = u(P)
			m.ExcVals[0] = v(aa)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	k = U
	goto n
}
func Fn19487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, F, G, q, H, K, f, L, N, O, g, r, k, s i
	var t, P, w, Q, l, x, R, S, c, y, T, z, n, e, o i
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
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = q
b:
	m.G0 = d + 32
	return o
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn9693(m, 216, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		o = f
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = h
	N = *I(p.Add(a, v(u(l3))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = N + O<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+k&w<<(uint(g)%32))), 0, 4)))
	l = 1
	x = k + l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+x&w<<(uint(g)%32))), 0, 4)))
	c = Fn12992(m, f, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = g
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+124)) = S
	*I(p.Add(a, v(u(c))+120)) = Q
	T = 8
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(y)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	V = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = V * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto e
	}
	z = base.I32_wrap_i64(A)
f:
	*I(p.Add(a, v(u(c))+80)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = 12884901889
	n = 15060140
	*I(p.Add(a, v(u(c))+204)) = n
	e = 0
	*I(p.Add(a, v(u(c))+200)) = e
	*B(p.Add(a, v(u(c))+196)) = b(e)
	*I(p.Add(a, v(u(c))+192)) = e
	*I(p.Add(a, v(u(c))+188)) = n
	C = 0
	*J(p.Add(a, v(u(c))+180)) = C
	*B(p.Add(a, v(u(c))+176)) = b(e)
	*I(p.Add(a, v(u(c))+172)) = e
	*I(p.Add(a, v(u(c))+168)) = n
	*J(p.Add(a, v(u(c))+160)) = C
	*I(p.Add(a, u(c))) = 9864272
	o = f
	goto b
a:
	return 0
e:
	z = -1
	goto f
}
func Fn19676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, o, q, r, A, C, g, D, d, E, F, G, H, h i
	var K, s, e, L, N, O, f, P, Q, R, t, w, S, T, U, V i
	var k i
	var l, n, x j
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto b
	}
	if u(o-q) < 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = z
	r = 0
	Fn52178(m, 1582, r, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = r
c:
	m.G0 = c + 32
	return k
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 128, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l
	d = Fn12992(m, g, c+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = base.I64_extend_i32_u(i(10))
	*I(p.Add(a, u(d))) = 9948728
	E = 8
	*B(p.Add(a, v(u(d))+98)) = b(E)
	*I(p.Add(a, v(u(d))+80)) = 2
	F = i(*B(p.Add(a, v(u(d))+107)))
	if F != 0 {
		goto f
	}
	*I(p.Add(a, v(u(d))+80)) = 3
f:
	G = 1
	*B(p.Add(a, v(u(d))+103)) = b(G)
e:
	H = *I(p.Add(a, v(u(l1))+12))
	h = Fn9693(m, 128, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	s = 8
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	e = Fn12992(m, h, c+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = base.I64_extend_i32_u(s)
	*I(p.Add(a, u(e))) = 9948728
	*B(p.Add(a, v(u(e))+98)) = b(s)
	*I(p.Add(a, v(u(e))+80)) = 1
	L = i(*B(p.Add(a, v(u(e))+107)))
	if L != 0 {
		goto h
	}
	*I(p.Add(a, v(u(e))+80)) = 2
h:
	N = 1
	*B(p.Add(a, v(u(e))+103)) = b(N)
g:
	O = *I(p.Add(a, v(u(l1))+12))
	f = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f == 0 {
		k = f
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	t = 2
	w = *I(p.Add(a, v(u(l3))+24))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(t)%32)+i(u(w)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+w&255<<(uint(t)%32))), 0, 4)))
	U = Fn19406(m, f, c+16, T, g, h)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 10074836
		k = f
		goto c
	}
a:
	return 0
}
func Fn20219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, k, l, n, r, s, t, w, x, y, d, e, f, z, h i
	var A, C, D, E, F, G, H, K, L, o, N, g, O i
	var P, Q, R j
	q = m.G0
	c = q - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 732, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, n, c+20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = w
	x = *I(p.Add(a, v(u(c))+24))
	y = *I(p.Add(a, v(u(c))+20))
	d = y
	e = 0
b:
	if d != x {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+20))
	if f == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = f
	z = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, f, z-f)
	a = m.M
d:
	m.G0 = c + 32
	return
a:
	N = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if g == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn9018(m, g, O-g)
	a = m.M
e:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 8))) = P
	A = 0
	*B(p.Add(a, v(u(h))+164)) = b(A)
	C = *I(p.Add(a, v(u(c))+24))
	D = *I(p.Add(a, v(u(c))+20))
	E = base.I32_div_s(C-D, i(12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 176, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	Q = m.T0[G].(func(*base.Module, i) j)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if Q == 0 {
		o = e
		goto f
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = e
	K = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+8)) = K
	Fn20209(m, l1, c+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = e + 1
f:
	d = d + 12
	e = o
	goto b
}
func Fn20227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, q, c, d, B, g, r, s, t, w, e, C, D, h i
	var f, x, y, E, z, A, k, l, F, G i
	var H, K, L, N, O, P j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(b) {
		goto c
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
	o = 16
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = K
	q = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = L
	l = b + 24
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
	Fn20228(m)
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
	B = base.I32_div_s(d, i(24))
	g = B + 1
	if 178956971 <= u(g) {
		goto e
	}
	r = n - c
	s = base.I32_div_s(r, i(24))
	t = s << 1
	if u(g) < u(t) {
		goto f
	}
	w = g
g:
	if u(s) < 89478485 {
		goto h
	}
	e = 178956970
i:
	if e != 0 {
		goto j
	}
	h = 0
k:
	f = h + d
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = N
	x = 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 8))) = O
	y = 8
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 8))) = P
	E = base.I32_div_s(d, i(-24))
	z = f + E*24
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, z, c, d)
l:
	A = 24
	*I(p.Add(a, v(u(l0))+8)) = h + e*A
	k = f + A
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = z
	if c == 0 {
		l = k
		goto b
	}
	Fn9018(m, c, r)
	a = m.M
	l = k
	goto b
j:
	if 178956971 <= u(e) {
		goto d
	}
	C = Fn9012(m, e*24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
	goto k
f:
	w = t
	goto g
h:
	e = w
	goto i
a:
	return
}
func Fn20405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, y, z, l, A, C, g, D, n, E, F, G, K, o, L, N i
	var O, c, P, Q, R, q, S, r, s, T, U, k, d, V, W, t i
	var X, Y, e, w, x, Z j
	f = 0
	y = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = X
	z = 12
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 8))) = Y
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
	A = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(A)
	C = 256
	*H(p.Add(a, v(u(l0))+96)) = h(C)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	D = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if D&4096 != 0 {
		n = g
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = w
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = x
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(E)
	*I(p.Add(a, u(l0))) = 10211612
	F = 243
	*B(p.Add(a, v(u(l0))+98)) = b(F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	K = *I(p.Add(a, v(u(l3))+4))
	o = G - K + 1
	*I(p.Add(a, v(u(l0))+136)) = o
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+380)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	c = Fn11998(m, O, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		Q = i(m.ExcTag)
		Z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = y
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if R != 1 {
		} else {
			q = 0
			*I(p.Add(a, v(u(l0))+36)) = q
			*B(p.Add(a, v(u(l0))+40)) = b(q)
			S = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, S)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(Q)
			m.ExcVals[0] = v(Z)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+112)) = c
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l2
		r = *I(p.Add(a, v(u(l3))+4))
		s = *I(p.Add(a, v(u(l3))+8))
		if r == s {
		} else {
			T = *I(p.Add(a, u(l3)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
			k = c + 4
			d = r
			for {
				V = *I(p.Add(a, base.MemoryEA(m, v(u(T+U<<2+i(u(d)>>6)&67108860)), 0, 4)))
				W = *I(p.Add(a, base.MemoryEA(m, v(u(V+d&255<<2)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = W
				t = d + 1
				if s != t {
					k = k + 4
					d = t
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
func Fn20902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, B, C, l, D, E, F, G, H, n, b, J, K, L i
	var N, O, P, Q, R, S, T, U, d, e, o, V, W, f, g, q i
	var X, h, Y, r, s, t, w, x, Z, y, aa, k i
	var ab j
	_ = T
	z = m.G0
	c = z - 48
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = Fn16390(m, A, 20000, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		k = 1
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn21341(m, l, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 68, 4)))
	n = *I(p.Add(a, u(l1)))
	b = Fn20689(m, c, F, H, base.B2i32(n != 0), n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	L = Fn10178(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		d = 1
		goto d
	}
	O = *I(p.Add(a, v(u(l1))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Q = Fn21342(m, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	d = Q
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == o {
		goto e
	}
	V = *I(p.Add(a, v(u(b))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	f = e * 40
	g = e
f:
	q = base.I32_div_u_s(g, i(25))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2+q<<2)), 0, 4)))
	h = X + (f - q*1000)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	r = 1
	s = i(u(Y) >> (uint(r) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = s
	t = g + r
	if o != t {
		f = f + 40
		g = t
		goto f
	}
e:
	w = *I(p.Add(a, u(b)))
	x = 0
	*I(p.Add(a, u(b))) = x
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	y = i(u(Z) >> 1)
	*I(p.Add(a, v(u(b))+24)) = y
	*I(p.Add(a, v(u(b))+20)) = y
	if w == x {
		k = d
		goto b
	}
	Fn20692(m, b, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = d
b:
	m.G0 = c + 48
	return k
a:
	return 0
c:
	S = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn20728(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn21461(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, k, s, t, l, w, x, n, e, o, y, z, c, A, C, D i
	var E, F, d, G, f, H, K, L, b, N, O, P, Q, R, g i
	var S, h, T, q, V j
	r = m.G0
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	if S == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 22, 1))))
	if t&64 != 0 {
		goto a
	}
	l = *I(p.Add(a, u(k)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 372, 4)))
	if w == 0 {
		goto a
	}
	x = m.G1
	n = l
	h = 0
	e = 56
d:
	T = *J(p.Add(a, v(u(l0))+64))
	if j(v(T)>>(uint(h)%64))&1 == 0 {
		g = n
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	c = m.T0[z].(func(*base.Module, i) i)(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+36))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 160, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(x+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(G-f) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	b = f
f:
	if b != 0 {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 0
	return 1
a:
	return 0
b:
	q = h + 1
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 372, 4))))
	if v(q) < v(V) {
		n = g
		h = q
		e = e + 112
		goto d
	}
	goto a
c:
	return 0
e:
	H = Fn52150(m, d, 8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = H
		goto f
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = E
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, v(u(c))+60)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	*I(p.Add(a, v(u(c))+64)) = P + 1
	Q = *I(p.Add(a, v(u(l0))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	g = R
	goto b
}
func Fn21979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, y, z, c, A, j, C, k, D, l, n, o, e, g, E i
	var q, F, G, H, r, s, J, K, f, L, h, N, O, P, d, Q i
	var R, S, t i
	w = m.G0
	x = Fn12001(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		t = 1
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1043, 1))))
	if A != 0 {
		goto d
	}
	j = 0
	Fn52178(m, 1351, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 1
b:
	return t
a:
	return 0
d:
	k = 0
	*B(p.Add(a, v(u(c))+1040)) = b(k)
	D = *I(p.Add(a, v(u(c))+76))
	if D == k {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 524, 4)))
	o = *I(p.Add(a, v(u(c))+64))
	if n == o {
		goto c
	}
	e = n
	g = l
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	q = 2
	F = E | q
	*B(p.Add(a, v(u(g))+488)) = b(F)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	H = G | q
	*B(p.Add(a, v(u(e))+56)) = b(H)
	r = *I(p.Add(a, v(u(e))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 524, 4)))
	if s != o {
		e = s
		g = r
		goto e
	}
c:
	J = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(L-h) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	d = h
g:
	if d != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(c))+424))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 0
	return 1
f:
	N = Fn52150(m, f, 8)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		d = N
		goto g
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	R = *I(p.Add(a, v(u(c))+424))
	*I(p.Add(a, v(u(c))+424)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = d
	S = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(c))+428)) = S + 1
	t = 0
	goto b
}
func Fn22929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o, q, r, s, t, w i
	var b, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn22928(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, u(l1)))
	c = Fn22928(m, h, j)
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
	r = Fn22928(m, o, q)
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
	G = Fn22928(m, E, F)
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
	O = Fn22928(m, L, N)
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
	U = Fn22928(m, S, T)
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
	A = Fn22928(m, z, b)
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
func Fn23062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, D, N, O, P, Q, R, S, T, U, E, V, c, d i
	var e, W, z, X, Y, Z, aa, t, ab, ac, F, ad, ae, af, ag, ah i
	var ai, aj, ak, al, f, g, h, am, A, an, ao, ap, aq, w, ar, as i
	var G, at, au, av, aw, ax, ay, az, aA, aB, l, n, o, aC, B, aD i
	var aE, aF, aG, x, aH, aI, H, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var q, r, s, aS, C, aT, aU, aV, aW, y, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6 j
	_, _, _, _ = ab, ar, aH, aX
	K = m.G0
	b = K - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = l4
	Fn23061(m, l0, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	N = Fn22967(m, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn22967(m, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, D, N, P)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if -1 < T {
		goto b
	}
	E = 12
	V = m.G0
	c = V - 416
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = W
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = aZ
	z = *I(p.Add(a, u(e)))
	switch z {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		t = 0
	}
c:
	if d == e {
		goto o
	}
	ab = Fn22966(m, e, d)
	a = m.M
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	a0 = *J(p.Add(a, v(u(c))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = a0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = ac
	switch z {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
d:
	m.G0 = c + 416
	F = *I(p.Add(a, k[2]))
	ad = Fn22967(m, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn22967(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, F, ad, af)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if -1 < aj {
		goto b
	}
	al = m.G0
	f = al - 416
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 4))) = am
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 400, 8))) = a1
	A = *I(p.Add(a, u(h)))
	switch A {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
		w = 0
	}
e:
	if g == h {
		goto x
	}
	ar = Fn22966(m, h, g)
	a = m.M
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = A
	a2 = *J(p.Add(a, v(u(f))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = a2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = as
	switch A {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
f:
	m.G0 = f + 416
	G = *I(p.Add(a, k[2]))
	at = Fn22967(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn22967(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, G, at, av)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if -1 < az {
		goto b
	}
	aB = m.G0
	l = aB - 416
	m.G0 = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 4))) = aC
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 400, 8))) = a3
	B = *I(p.Add(a, u(o)))
	switch B {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		x = 0
	}
g:
	if n == o {
		goto G
	}
	aH = Fn22966(m, o, n)
	a = m.M
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = B
	a4 = *J(p.Add(a, v(u(l))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = a4
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = aI
	switch B {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
	}
h:
	m.G0 = l + 416
	H = *I(p.Add(a, k[2]))
	aJ = Fn22967(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn22967(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, H, aJ, aL)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if -1 < aP {
		goto b
	}
	aR = m.G0
	q = aR - 416
	m.G0 = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+408)), 0, 4))) = aS
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 400, 8))) = a5
	C = *I(p.Add(a, u(s)))
	switch C {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		y = 0
	}
i:
	if r == s {
		goto P
	}
	aX = Fn22966(m, s, r)
	a = m.M
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = C
	a6 = *J(p.Add(a, v(u(q))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 8))) = a6
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(q+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 4))) = aY
	switch C {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	default:
	}
j:
	m.G0 = q + 416
b:
	m.G0 = b + 32
	return
a:
	return
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(388))
	t = aa
	goto c
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(196))
	t = Z
	goto c
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(224))
	t = Y
	goto c
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = X
	goto c
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	base.MemoryCopy(m, d+20, c+12, i(388))
	goto d
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	base.MemoryCopy(m, d+20, c+12, i(196))
	goto d
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	base.MemoryCopy(m, d+20, c+12, i(224))
	goto d
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	goto d
w:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(388))
	w = aq
	goto e
v:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(196))
	w = ap
	goto e
u:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(224))
	w = ao
	goto e
t:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	w = an
	goto e
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = w
	base.MemoryCopy(m, g+20, f+12, i(388))
	goto f
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = w
	base.MemoryCopy(m, g+20, f+12, i(196))
	goto f
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = w
	base.MemoryCopy(m, g+20, f+12, i(224))
	goto f
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = w
	goto f
F:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(388))
	x = aG
	goto g
E:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(196))
	x = aF
	goto g
D:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(224))
	x = aE
	goto g
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	x = aD
	goto g
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = x
	base.MemoryCopy(m, n+20, l+12, i(388))
	goto h
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = x
	base.MemoryCopy(m, n+20, l+12, i(196))
	goto h
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = x
	base.MemoryCopy(m, n+20, l+12, i(224))
	goto h
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = x
	goto h
O:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	base.MemoryCopy(m, q+12, s+20, i(388))
	y = aW
	goto i
N:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	base.MemoryCopy(m, q+12, s+20, i(196))
	y = aV
	goto i
M:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	base.MemoryCopy(m, q+12, s+20, i(224))
	y = aU
	goto i
L:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	y = aT
	goto i
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = y
	base.MemoryCopy(m, r+20, q+12, i(388))
	goto j
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = y
	base.MemoryCopy(m, r+20, q+12, i(196))
	goto j
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = y
	base.MemoryCopy(m, r+20, q+12, i(224))
	goto j
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = y
	goto j
}
func Fn23515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, h, w, x, y, j, z, A, C, E, F, G, k, l, n i
	var H, J, K, L, o, N, O, P, q, r, Q, R, S, T, s, U i
	var V, W, c i
	var g, t d
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = f + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(w) < u(h) {
		c = e
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*I(p.Add(a, u(l2))) = f + 8
	t = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*I(p.Add(a, u(l2))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	y = *I(p.Add(a, v(u(l1))+4))
	j = y + 53
	if u(j) <= u(x) {
		goto d
	}
	z = Fn28751(m, l1, j, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		c = e
		goto a
	}
	if base.I64_reinterpret_f64(g)&9223372036854775807 <= 9218868437227405311 {
		goto c
	}
	c = e
a:
	return c
c:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		c = e
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, v(u(l1))+4))
	F = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(C+E)), 0, 1))) = b(F)
	G = *I(p.Add(a, v(u(l1))+4))
	k = 1
	l = G + k
	*I(p.Add(a, v(u(l1))+4)) = l
	n = 0
	H = *I(p.Add(a, u(l1)))
	J = Fn65639(m, g, k, 25, H+l, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l1))+4))
	o = J + L
	*I(p.Add(a, v(u(l1))+4)) = o
	N = *I(p.Add(a, u(l1)))
	O = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(N+o)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l1))+4))
	q = 1
	r = P + q
	*I(p.Add(a, v(u(l1))+4)) = r
	Q = *I(p.Add(a, u(l1)))
	R = Fn65639(m, t, q, 25, Q+r, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	s = R + T
	*I(p.Add(a, v(u(l1))+4)) = s
	U = *I(p.Add(a, u(l1)))
	V = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(U+s)), 0, 1))) = b(V)
	W = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = W + 1
	c = n
	goto a
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		c = e
		goto a
	}
	goto c
b:
	return 0
}
func Fn24217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, q, r, s, e, G, t, w, f, g, h, b, x, k, y i
	var H, z, A, l, B, n, C, K, L, N, D, o, E, F i
	var O j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q != -1 {
		g = q
	} else {
		r = 0
		if d == c {
			f = r
		} else {
			s = r
			e = d
			for {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
				t = G + s
				w = e + 12
				if w != c {
					s = t
					e = w
					continue
				}
				break
				break
			}
			f = t
		}
		*I(p.Add(a, v(u(l0))+12)) = f
		g = f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if x != -1 {
		B = x
	} else {
		if b != h {
			k = b
			y = 0
			for {
				H = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
				z = H + y
				A = k + 12
				if A != h {
					k = A
					y = z
					continue
				}
				break
				break
			}
			l = z
		} else {
			l = 0
		}
		*I(p.Add(a, v(u(l1))+12)) = l
		B = l
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(l2) < u(n) {
		K = *I(p.Add(a, v(u(b))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
		*I(p.Add(a, v(u(c))+4)) = K
		L = *I(p.Add(a, v(u(b))+4))
		*I(p.Add(a, v(u(b))+4)) = L + l2
		N = *I(p.Add(a, v(u(b))+8))
		D = g + l2
		o = l2
		E = N - l2
		F = b
	} else {
		O = *J(p.Add(a, v(u(b))+4))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = O
		C = 0
		*I(p.Add(a, v(u(b))+4)) = C
		D = n + g
		o = n
		E = C
		F = b + 12
	}
	*I(p.Add(a, v(u(b))+8)) = E
	*I(p.Add(a, v(u(l0))+12)) = D
	*I(p.Add(a, v(u(l0))+8)) = c + 12
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, v(u(l1))+12)) = B - o
	*I(p.Add(a, v(u(l1))+8)) = h
	*I(p.Add(a, v(u(l1))+4)) = F
	return o
}
func Fn24845(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, z, f, o, q, A, C, D, E, r, F, G, c, K, L, d i
	var N, e, O, P, s, Q, R, S, T, U, V, t, W, w, x, X i
	var y i
	var g, k, l j
	_, _, _, _ = D, Q, S, U
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 10738252
	*I(p.Add(a, v(u(l0))+4)) = 10738224
	*I(p.Add(a, u(l0))) = 10738008
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = *I(p.Add(a, v(u(l0))+36))
	if n == z {
		goto b
	}
	f = n
c:
	o = f + -104
	*I(p.Add(a, v(u(l0))+40)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+-72)), 0, 4)))
	if q == 0 {
		goto d
	}
	A = Fn17561(m, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9058(m, A)
	a = m.M
d:
	D = Fn17614(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+40))
	F = *I(p.Add(a, v(u(l0))+36))
	if r != F {
		f = r
		goto c
	}
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = G
	c = Fn17561(m, l0+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	L = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 102, 2))) = h(L)
	d = Fn17561(m, l0+104)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = k
	e = Fn17561(m, l0+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))) = b(P)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = l
	s = *I(p.Add(a, v(u(l0))+24))
	if s == 0 {
		goto e
	}
	Fn9018(m, s, 1)
	a = m.M
e:
	Q = Fn17561(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn17561(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn17561(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = l0 + 52
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9058(m, W)
	a = m.M
	w = *I(p.Add(a, v(u(t))+4))
	if w == 0 {
		goto f
	}
	Fn9018(m, w, 1)
	a = m.M
f:
	x = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9058(m, X)
	a = m.M
	y = *I(p.Add(a, v(u(x))+4))
	if y == 0 {
		goto g
	}
	Fn9018(m, y, 1)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn25238(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, r, b, s, t, w, x, y, z, A, B, C, D, E, F i
	var G, H, J, K, L, N, O, P, Q, h, f, j, R, S, T, U i
	var V, W, g, X, k, Y, Z, aa, ab, ac, ad, l, n, c, o, ae i
	var af, ag, d i
	_ = T
	e = l0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 280, 4)))
	b = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 2 {
		goto c
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 672, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 54 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	E = *I(p.Add(a, v(u(b))+160))
	if E < D {
		goto c
	}
	return 1
f:
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 2 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	if Q == 0 {
		goto d
	}
	h = 0
	f = h
	j = h
h:
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 668, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(b))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+f)), 0, 4)))
	g = Fn25238(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	k = j + 1
	Y = *I(p.Add(a, v(u(b))+128))
	if u(Y) <= u(k) {
		d = g
		goto b
	}
	f = f + 4
	j = k
	goto h
c:
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 17 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	e = K
	goto e
a:
	return 0
d:
	return 0
b:
	return d
g:
	Z = *I(p.Add(a, u(b)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 12 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	n = b + 164
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = base.B2i32(c != l)
	if c == l {
		d = o
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	af = Fn25238(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		n = c
		goto i
	}
	d = o
	goto b
}
func Fn25391(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, c, A, j, g, B, k, b, l, d, n, C, D, o, e, q i
	var E, F, G, H, r, h, s, J, K, L, N, O, P, Q, t, R i
	var f, T, w, U, x, y, V i
	_, _ = A, T
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	A = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	j = c
d:
	if j == 0 {
		y = c
		goto e
	}
	g = l0 + 8
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c < 0 {
		goto f
	}
	k = g
g:
	b = k
h:
	l = b + 48
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = 0
	*I(p.Add(a, u(l))) = n
	if d == n {
		goto a
	}
	if d == 0 {
		goto a
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto i
	}
	D = *I(p.Add(a, u(d)))
	Fn9058(m, D)
	a = m.M
i:
	Fn9018(m, d, 12)
	a = m.M
a:
	o = b + 44
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = 0
	*I(p.Add(a, u(o))) = q
	if e == q {
		goto b
	}
	if e == 0 {
		goto b
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, u(e)))
	Fn9058(m, F)
	a = m.M
j:
	Fn9018(m, e, 12)
	a = m.M
b:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+43)), 0, 1))))
	if -1 < G {
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	Fn9058(m, H)
	a = m.M
k:
	r = b + 28
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = 0
	*I(p.Add(a, u(r))) = s
	if h == s {
		goto l
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	m.T0[K].(func(*base.Module, i))(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto m
	}
l:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+27)), 0, 1))))
	if -1 < N {
		goto n
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	Fn9058(m, O)
	a = m.M
n:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
	if -1 < P {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, Q)
	a = m.M
o:
	t = b + 52
	R = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	T = base.B2i32(f < 0)
	if f < 0 {
		goto p
	}
	w = g
q:
	U = *I(p.Add(a, v(u(l0))+12))
	if f < 0 {
		goto r
	}
	x = f
s:
	if t != w+x*52 {
		b = t
		goto h
	}
	y = f
e:
	if y < 0 {
		goto t
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return l0
c:
	j = z
	goto d
f:
	k = B
	goto g
m:
	return 0
p:
	w = R
	goto q
r:
	x = U
	goto s
t:
	*I(p.Add(a, v(u(l0))+12)) = 0
	V = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, V)
	a = m.M
	return l0
}
func Fn25831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, H, r, s, c, d, K, k, l, L, N, e, O, t, f, w i
	var n, P, o, x, y, q, z, A, Q, B, C, D, g, R, h, E i
	var S i
	var T, U, V, F, W, X, Y, G j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != H {
		g = b
		goto a
	}
	r = b << 1
	s = 20
	if u(s) < u(r) {
		goto b
	}
	c = s
c:
	if u(c) <= u(b) {
		g = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	l = c * 24
	if u(K-k) < u(l) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = k + l
	e = k
e:
	if e == 0 {
		goto f
	}
	O = *I(p.Add(a, v(u(l0))+8))
	if O != 0 {
		goto g
	}
	D = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	g = D
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	R = *I(p.Add(a, v(u(l0))+4))
	h = R + g*24
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = X
	E = l1 + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = Y
	G = 0
	*J(p.Add(a, u(E))) = G
	*J(p.Add(a, v(u(l1))+8)) = G
	S = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(l1))+8)) = S
f:
	return
b:
	c = r
	goto c
d:
	L = Fn52150(m, d, l)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		e = L
		goto e
	}
	return
g:
	t = 0
	f = t
	w = t
i:
	n = e + f
	P = *I(p.Add(a, v(u(l0))+4))
	o = P + f
	T = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = T
	x = 8
	y = n + x
	q = o + x
	U = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = U
	z = 16
	A = o + z
	V = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+z)), 0, 8))) = V
	F = 0
	*J(p.Add(a, u(A))) = F
	*J(p.Add(a, u(q))) = F
	Q = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(q))) = Q
	B = w + 1
	C = *I(p.Add(a, v(u(l0))+8))
	if u(B) < u(C) {
		f = f + 24
		w = B
		goto i
	}
	D = C
	goto h
}
func Fn25872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, h, k, H, K, e, L, o, f, q, b, N, c, r i
	var s, l, t, w, x, y, n, O, z, P, A, B, Q, C, R, S i
	var T, D, E, U i
	var V, W, X, g, Y j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(F) {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = l1 * 48
	if u(G-h) < u(k) {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
c:
	if e != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	H = Fn52150(m, d, k)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		e = H
		goto c
	}
	return 0
d:
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		goto e
	}
	o = 0
	f = o
	q = o
f:
	b = e + f
	N = *I(p.Add(a, v(u(l0))+4))
	c = N + f
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = V
	r = 8
	s = b + r
	l = c + r
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = W
	t = 16
	w = c + t
	X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = X
	g = 0
	*J(p.Add(a, u(w))) = g
	*J(p.Add(a, u(l))) = g
	x = 24
	y = b + x
	n = c + x
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = O
	z = 28
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = P
	A = 32
	B = c + A
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4))) = Q
	C = 36
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 4))) = R
	S = *I(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = g
	*I(p.Add(a, u(l))) = S
	T = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(n))) = T
	D = 40
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8))) = Y
	E = q + 1
	U = *I(p.Add(a, v(u(l0))+8))
	if u(E) < u(U) {
		f = f + 48
		q = E
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	goto a
}
func Fn26038(m *base.Module, l0 int32) {
	a := m.M
	var k, f, w, x, l, y, z, A, b, B, n, C, c, g, D, d i
	var R, S, T, U, E, F, o, G, V, q, e, h, H, K, W, X i
	var Y, L, r, N, Z, O, P, s, t i
	var Q j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = f << 3
	if f == 0 {
		goto c
	}
	x = w
	l = k + 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 1
	y = x + -8
	if y != 0 {
		x = y
		l = l + 8
		goto d
	}
c:
	z = 0
	if f != 0 {
		goto e
	}
	A = z
f:
	Fn26040(m, k, k+w, A, 1)
	a = m.M
	b = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+4))
	n = B << 3
	C = b + n
	if B == 0 {
		s = b
		t = C
		goto a
	}
	c = z
b:
	if n+-8 == c {
		s = b
		t = C
		goto a
	}
	g = b + c
	D = 8
	d = c + D
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g+D)), 0, 4)))
	if R != S {
		c = d
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	if T != U {
		c = d
		goto b
	}
	E = b + d
	F = -8
	o = E + F
	G = n + F
	if G == d {
		O = b
		P = o
		goto g
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = V
	e = o
	h = E + 12
	H = G - d
h:
	K = h + -4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if q != W {
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if X == Y {
		L = q
		r = e
		goto j
	}
i:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = Q
	L = base.I32_wrap_i64(Q)
	r = e + 8
j:
	N = H + -8
	if N != 0 {
		q = L
		e = r
		h = h + 8
		H = N
		goto h
	}
	Z = *I(p.Add(a, u(l0)))
	O = Z
	P = r
g:
	s = O
	t = P + 8
a:
	*I(p.Add(a, v(u(l0))+4)) = (t - s) >> 3
	return
e:
	A = 62 - base.I32_clz(f)<<1
	goto f
}
func Fn26239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, S, b, c, q, r, s, g, T, U, t, V, w, W, X, Y i
	var e, Z, aa, h, j, x, k, ab, y, ac, z, A, ad, C, ae, D i
	var af, d, f, E, ag, F, ah, ai, G, H, J, K, aj, L, N, O i
	var P, ak, l, Q, al, R, n i
	o = 0
	S = m.G0
	b = S - 32
	m.G0 = b
	c = o
	q = l1
	r = o
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 138, 1))))
	if T&8 != 0 {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = U
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = t
	V = *I(p.Add(a, v(u(l0))+152))
	if t != 0 {
		goto h
	}
	w = b + 20
i:
	*I(p.Add(a, v(u(b))+24)) = w
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	X = Fn26240(m, W, b+20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto j
	}
g:
	d = c + 1
	f = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4))) = f
	E = r + 1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	if u(E) < u(ag) {
		c = d
		q = s
		r = E
		goto f
	}
	F = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if d == ah {
		n = F
		goto b
	}
	ai = i(*B(p.Add(a, v(u(l0))+138)))
	if ai&8 != 0 {
		n = F
		goto b
	}
	G = 0
	H = *I(p.Add(a, v(u(l1))+260))
	J = 1
	if u(J) < u(H) {
		goto k
	}
	K = J
l:
	aj = *I(p.Add(a, v(u(l1))+248))
	L = l1
	N = 0
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4))) = G
	if aj == 0 {
		goto d
	}
	ak = *I(p.Add(a, u(P)))
	l = ak
n:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if Q == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 72, 4))) = G
	al = *I(p.Add(a, u(l)))
	l = al
	goto n
j:
	e = 0
	if l3 == e {
		d = c
		f = e
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	if Z == 0 {
		d = c
		f = e
		goto a
	}
	aa = *I(p.Add(a, u(g)))
	h = c
	j = aa
	x = e
o:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		d = h
		f = x
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+148))
	*I(p.Add(a, v(u(b))+8)) = ab
	y = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(b))+16)) = y
	ac = *I(p.Add(a, v(u(l0))+152))
	if y != 0 {
		goto p
	}
	z = b + 8
q:
	*I(p.Add(a, v(u(b))+12)) = z
	A = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	C = Fn26240(m, ad, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if C != 0 {
		goto r
	}
	D = A
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4))) = D
	af = *I(p.Add(a, u(j)))
	h = h + C
	j = af
	x = A
	goto o
h:
	w = V
	goto i
c:
	return 0
p:
	z = ac
	goto q
r:
	D = l2
	goto s
b:
	m.G0 = b + 32
	return n
e:
	n = 1
	goto b
k:
	K = H
	goto l
d:
	R = N + 1
	if R != K {
		L = O
		N = R
		goto m
	}
	goto e
	goto e
}
func Fn26690(m *base.Module, l0 int32) {
	a := m.M
	var F, b, s, e, f, G, t, c, w, H, x, J, K, L, N, y i
	var g, O, z, P, Q, R, A, h, C, l, S i
	var n, o, T, q, r, E d
	var U j
	F = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6940, 4)))
	*I(p.Add(a, v(u(b))+v(k[3]))) = s + 1
	e = *I(p.Add(a, v(u(b))+v(k[4])))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = G + 1
a:
	t = *I(p.Add(a, v(u(l0))+72))
	if t != 0 {
		goto e
	}
	A = s
	h = e
	C = b
	E = d(0)
f:
	*I(p.Add(a, v(u(b))+v(k[3]))) = A
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 3104, 8))) = E
	if h == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if l == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(l))+4)) = S + -1
b:
	return
e:
	c = t
	n = d(0)
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	if w == 0 {
		r = n
		goto h
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 8)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	if x == 0 {
		q = o
		goto c
	}
	J = i(*B(p.Add(a, v(u(c))+488)))
	if J == 0 {
		q = o
		goto c
	}
	T = Fn25721(m, x, b+6936)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	q = base.F64_mul(o, T)
c:
	r = base.F64_add(n, q)
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4)))
	if z != 0 {
		c = z
		n = r
		goto g
	}
	P = *I(p.Add(a, v(u(b))+v(k[3])))
	Q = *I(p.Add(a, v(u(b))+v(k[4])))
	R = *I(p.Add(a, v(u(l0))+228))
	A = P + -1
	h = Q
	C = R
	E = r
	goto f
i:
	L = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = F
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6940, 4)))
	*I(p.Add(a, v(u(b))+v(k[3]))) = N + -1
	y = *I(p.Add(a, v(u(b))+v(k[4])))
	if y == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if g == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = O + -1
d:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	return
}
func Fn26814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, E, c, s, F, G, K, L, l, N, O, o, q, P, Q, R i
	var S, T, t, V, W, X, w, Y, Z, x, aa, d, ab, e, y, z i
	var ac, n, f, A, C, D, ad, ae, af, ag, ah, ai, g i
	var aj j
	r = 0
	E = m.G0
	c = E - 448
	m.G0 = c
	s = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	K = Fn15133(m, l1, s, G, r, -1, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		g = s
		goto b
	}
	l = 1
	N = *I(p.Add(a, v(u(l1))+1024))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 68, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 228, 4)))
	q = 0
	P = Fn15060(m, l1, l, o, c+20, q, q, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		g = l
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if R&233257023 != 0 {
		goto c
	}
	S = Fn15191(m, l1, o, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	*I(p.Add(a, v(u(c))+8)) = o
	*I(p.Add(a, v(u(c))+4)) = t + 564
	*I(p.Add(a, u(c))) = t + 100
	Fn52178(m, 1044, 0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = l
b:
	m.G0 = c + 448
	return g
a:
	return 0
c:
	W = *I(p.Add(a, v(u(l1))+1024))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 68, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 228, 4)))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = Fn9478(m, w)
	a = m.M
	x = Fn52155(m, Y, w, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x == 0 {
		g = l
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	d = c + 44
	ab = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(ab)
	e = 0
d:
	y = d + e
	if e == 192 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+7)), 0, 1))) = b(z)
	if z != 0 {
		e = e + 1
		goto d
	}
f:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	n = 0
	f = e + 8
g:
	A = d + f
	if n == 192 {
		goto h
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[5]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	D = 1
	if C != 0 {
		n = n + D
		f = f + D
		goto g
	}
i:
	ae = f + -5
	*H(p.Add(a, u(d))) = h(ae)
	af = i(*H(p.Add(a, v(u(d))+2)))
	ag = f - af + -8
	*H(p.Add(a, v(u(d))+4)) = h(ag)
	*I(p.Add(a, v(u(c))+444)) = 234
	*I(p.Add(a, v(u(c))+440)) = 503812
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967296
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	ah = Fn15017(m, l1+776, c+24, aj)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto b
e:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+7)), 0, 1))) = b(ac)
	goto f
h:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(ad)
	goto i
}
func Fn27368(m *base.Module, l0 int32) {
	var G u
	a := m.M
	var H, J, f, K, L, N, o, O, P, Q, c, R, g, T, V, W i
	var X, Y, Z, aa, ab, q, ac, ad, d, ae, r, s, af, ag, ah, t i
	var ai, aj, w, h, x, y, ak, z, A, C, al, am, D, e, an, E i
	var l, F, n, ao, ap i
	var aq j
	_, _, _ = L, ae, ap
	H = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906924, 1))))
	if K == H {
		goto a
	}
	L = Fn9563(m, 17906928, 0)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = N + -1
	*I(p.Add(a, v(u(l0))+44)) = o
	if o != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l0))+4))
	c = Fn9782(m, f+4, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	g = Fn27360(m, O, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Z {
		goto g
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	q = 0
	ac = *I(p.Add(a, k[6]))
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn27381(m, d+4, ac, g)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = q
	if r == q {
		goto i
	}
	Fn27363(m, d+8, r)
	a = m.M
i:
	m.G0 = d + 16
h:
	s = 0
	af = *I(p.Add(a, k[6]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	*B(p.Add(a, k[7])) = b(base.B2i32(ag != s))
	ah = *I(p.Add(a, v(u(l0))+20))
	if ah == s {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+16))
	if t == 0 {
		goto c
	}
	ai = 0
	aj = *I(p.Add(a, k[6]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	if w == ai {
		goto c
	}
	h = w
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if y == 0 {
		goto d
	}
	ak = Fn9471(m, t, y)
	a = m.M
	if ak != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if z != 0 {
		C = z
		goto k
	}
d:
	A = *I(p.Add(a, u(h)))
	if A != 0 {
		h = A
		goto j
	}
c:
	C = 0
k:
	if C != 0 {
		goto b
	}
	al = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 52
	am = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(am+428)), 0, 4))) = 1
b:
	D = 17906928
l:
	G++
	if G&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	E = 0
	l = e & 2147483647
	if l == 1 {
		goto m
	}
	F = e + -1
n:
	if l == 2147483647 {
		goto o
	}
	n = F
p:
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), base.Ui32(e), base.Ui32(n)))
	if e != ao {
		goto l
	}
	if n != 0 {
		goto a
	}
	if an != 0 {
		goto q
	}
	if -1 < e {
		goto a
	}
q:
	ap = Fn9368(m, D, l)
	a = m.M
a:
	m.G0 = f + 16
	return
f:
	V = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto r
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
e:
	return
m:
	F = E
	goto n
o:
	n = E
	goto p
}
func Fn27433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, e, f, l, n, c, o, q, r, s, t, w, x, d i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, U, V, g, W, X, Y i
	var Z j
	_, _, _, _ = w, C, E, O
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l != 0 {
		goto e
	}
d:
	d = l0 + 4
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	C = Fn21535(m, b+16, 287294, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn21535(m, b+16, 381747, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = K
	Fn27435(m, b+4, G, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(b))+16)))
	if Q&1 == 0 {
		goto f
	}
	R = *I(p.Add(a, v(u(b))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	U = i(*B(p.Add(a, v(u(b))+18)))
	V = i(*B(p.Add(a, v(u(b))+17)))
	if V != 0 {
		goto g
	}
	g = 2
h:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 10214465, 1))))
	Fn20663(m, R, T, U, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto i
	}
f:
	m.G0 = b + 32
	return
a:
	N = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn10058(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
b:
	return
e:
	Fn20658(m, b+16, e, 1, 0, 128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l0 + 4
	o = i(*B(p.Add(a, v(u(b))+16)))
	if o&1 == 0 {
		d = c
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 220, 4)))
	w = Fn20670(m, b+16, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = c
	goto c
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = 3
	goto h
}
func Fn27619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, d, F, G, o, H, q, K, r, L, N, s, f, O, t i
	var P, Q, w, R, x, S, y, T, g, U, V, h, l, e, z, n i
	var W, A, X, C, D, Y, b i
	var Z, aa, ab j
	E = m.G0
	c = E - 16
	m.G0 = c
	d = 1
	F = Fn27620(m, l2, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		b = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if o&-2 != 2 {
		s = o
		goto f
	}
	H = Fn45384(m)
	a = m.M
	switch H + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	N = *I(p.Add(a, v(u(l2))+8))
	s = N
f:
	f = s + -2
	if u(f) < 3 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if O == 0 {
		goto i
	}
	t = 0
	Fn52178(m, 3745, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	b = d
a:
	m.G0 = c + 16
	return b
b:
	return 0
h:
	r = 0
	Fn52178(m, 3746, r, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	b = d
	goto a
g:
	q = 0
	Fn52178(m, 3747, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = d
	goto a
c:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if Z != 1 {
		b = 0
		goto a
	}
	g = 0
	if 2 < u(f) {
		goto j
	}
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 17710064, 8)))
	if aa != 0 {
		goto k
	}
j:
	if u(f) < 3 {
		b = g
		goto a
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1672, 8)))
	if ab == 0 {
		b = g
		goto a
	}
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	h = 3645
	l = 0
	e = -40
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[9]))), 0, 4)))
	if h < n {
		goto d
	}
	if z+n <= h {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	A = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(h-n)<<(uint(A)%32)+l<<(uint(A)%32))), 0, 4)))
	D = X
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 845127
	*I(p.Add(a, u(c))) = 777784
	Fn25222(m, l1, 1, 3645, D, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = g
	goto a
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if Q == 0 {
		goto n
	}
	w = 0
	Fn52178(m, 1560, w, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	b = d
	goto a
n:
	x = 1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if S&x == 0 {
		goto c
	}
	y = 0
	Fn52178(m, 1679, y, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = x
	goto a
e:
	D = 433701
	goto m
d:
	C = e + 4
	if C != 0 {
		l = z + l
		e = C
		goto l
	}
	goto e
	goto e
}
func Fn27664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad u
	a := m.M
	var ae, af, J, ag, ah, ai, aj, ak, K, al, am, c, t, l, L, n i
	var w, an, e, N, O, ao, ap, o, P, x, aq, f, Q, R, ar, y i
	var as, d, g, z, q, S, T, h, V, at, r, au, W, s, j, av i
	var X, A, Y, C, aw, ax, Z, D, ay, aa, az, aA, aB, aC, E, ab i
	var F, ac, G, H, aD i
	_, _, _, _, _, _, _, _ = ag, ai, al, an, aq, ax, az, aB
	ae = 18376512
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17709644, 4)))
	J = 18376516
	ag = Fn9546(m, J)
	a = m.M
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(3336), 4)))))
	if ah == 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 18376512, 3168, 4))) = af
f:
	ai = Fn9550(m, J)
	a = m.M
	aj = *I(p.Add(a, k[10]))
	if aj != 0 {
		goto a
	}
	ak = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	al = Fn9563(m, K+4, ak)
	a = m.M
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(am)
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if t == c {
		goto b
	}
	l = 18381848
	L = l
	n = t
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	an = base.B2i32(w < c)
	if w < c {
		goto h
	}
	e = n
i:
	if w < c {
		goto j
	}
	N = 0
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n+N)), 0, 4)))
	if O != 0 {
		L = e
		n = O
		goto g
	}
	if e != l {
		goto l
	}
m:
	o = t
	P = l
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aq = base.B2i32(x < c)
	if x < c {
		goto o
	}
	f = o
p:
	if x < c {
		goto q
	}
	Q = 0
r:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o+Q)), 0, 4)))
	if R != 0 {
		o = R
		P = f
		goto n
	}
	if f == l {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if c < ar {
		goto b
	}
	y = f + 24
d:
	as = *I(p.Add(a, k[11]))
	d = y
	g = as
e:
	z = 18382896
	if g == 0 {
		r = z
		goto c
	}
	q = g
	S = 18381848
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if T < 0 {
		goto t
	}
	h = q
u:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(T)>>29)&4)), 0, 4)))
	if V != 0 {
		q = V
		S = h
		goto s
	}
	if h == 18381848 {
		r = z
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if 0 < at {
		r = z
		goto c
	}
	r = h + 24
c:
	if d != r {
		goto v
	}
	au = 0
	W = *I(p.Add(a, k[12]))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(au)
	s = W + 4
w:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	X = 0
	A = j & 2147483647
	if A == 1 {
		goto x
	}
	Y = j + -1
y:
	if A == 2147483647 {
		goto z
	}
	C = Y
A:
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(j), base.Ui32(C)))
	if j != aw {
		goto w
	}
	if C != 0 {
		goto a
	}
	if av != 0 {
		goto B
	}
	if -1 < j {
		goto a
	}
B:
	ax = Fn9368(m, s, A)
	a = m.M
a:
	return 0
b:
	y = 18382896
	goto d
h:
	e = L
	goto i
j:
	N = 4
	goto k
l:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if c < ao {
		goto m
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	y = ap
	goto d
o:
	f = P
	goto p
q:
	Q = 4
	goto r
t:
	h = S
	goto u
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if Z == 0 {
		E = g
		goto C
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 7988, 4)))
	ay = *I(p.Add(a, k[13]))
	aa = D + 1860
	az = Fn9546(m, aa)
	a = m.M
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D+1856, i(3336), 4)))))
	if aA == 1 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[14]))), 3168, 4))) = ay
D:
	aB = Fn9550(m, aa)
	a = m.M
	aC = *I(p.Add(a, k[11]))
	E = aC
C:
	ab = *I(p.Add(a, v(u(d))+4))
	if ab == 0 {
		goto E
	}
	F = ab
F:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ac != 0 {
		F = ac
		goto F
	}
	d = F
	g = E
	goto e
x:
	Y = X
	goto y
z:
	C = X
	goto A
E:
	G = d
G:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if base.B2i32(G == aD) == 0 {
		G = H
		goto G
	}
	d = H
	g = E
	goto e
}
func Fn27729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, e, j, A, C, D, E, F, G, H, J, K, L, k i
	var N, O, P, Q, l, d, n, o, q, r, f, g, s, t, h, w i
	var R, S, x, T, U, V, W, c i
	y = m.G0
	b = y - 704
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if z == 0 {
		goto c
	}
	e = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if j == 0 {
		c = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	C = Fn16025(m, j, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = F
	*I(p.Add(a, v(u(b))+32)) = E
	Fn52178(m, 1231, 0, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = e
a:
	m.G0 = b + 704
	return c
c:
	c = 0
	goto a
e:
	H = *I(p.Add(a, v(u(l2))+20))
	if u(H) < 513 {
		goto f
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	Fn52178(m, 1680, 0, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = e
		goto a
	}
b:
	return 0
f:
	L = *I(p.Add(a, v(u(l2))+16))
	k = Fn52139(m, b+192, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = k
	if k == 0 {
		goto d
	}
	O = Fn52202(m, b+192, b+40, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto g
	}
	Q = *I(p.Add(a, v(u(b))+64))
	c = base.B2i32(Q&57472 != 32896)
	goto a
d:
	c = 1
	goto a
g:
	l = b + 192
	d = *I(p.Add(a, v(u(l2))+16))
	n = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if o == n {
		h = n
		goto h
	}
	q = 0
	r = o
	f = d
i:
	if r&255 == 47 {
		goto j
	}
	g = q
k:
	s = f + 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t != 0 {
		q = g
		r = t
		f = s
		goto i
	}
	h = g
h:
	if h != 0 {
		goto l
	}
	w = 0
m:
	R = Fn52068(m, l, d, d+w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+188)), 0, 4))) = R - l
	S = *I(p.Add(a, v(u(l2))+20))
	x = *I(p.Add(a, v(u(b))+188))
	if u(S-x) < 256 {
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(b))+16)) = T
	Fn52178(m, 1680, 0, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto d
j:
	g = f
	goto k
l:
	w = h - d + 1
	goto m
n:
	if x == 0 {
		goto c
	}
	V = Fn9211(m, b+192, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = base.B2i32(V != 0)
	goto a
}
func Fn28106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, f, g, r, s, t, w, d, x, h, y, z, A, C i
	var D, E, F, k, G, e, H, l, J, K, L, n, N i
	var O j
	_ = t
	o = 0
	q = m.G0
	c = q - 800
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	f = 766
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 32
	g = c + 12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l1, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+16))
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
c:
	L = i(*B(p.Add(a, v(u(c))+28)))
	if L != 1 {
		goto d
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
d:
	m.G0 = c + 800
	return base.B2i32(d == 0)
e:
	if h != 0 {
		goto f
	}
	e = 0
g:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if H != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(l2))+12)) = l
	*B(p.Add(a, v(u(l2))+16)) = b(l)
	J = *I(p.Add(a, u(l2)))
	Fn9058(m, J)
	a = m.M
h:
	*I(p.Add(a, v(u(l2))+12)) = e
	*I(p.Add(a, u(l2))) = h
	K = 0
	*B(p.Add(a, v(u(l2))+16)) = b(K)
	*I(p.Add(a, v(u(l2))+4)) = e
	*I(p.Add(a, v(u(l2))+8)) = C
	goto c
a:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if F != 1 {
		goto i
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	return 0
b:
	x = *I(p.Add(a, v(u(c))+12))
	h = Fn52155(m, l0, x, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 308, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	e = d
	goto g
}
func Fn28136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, z, f, j, A, C, l, D, d, n, o, g, E, F, q, G i
	var r, H, J, K, k, s, t, L, c, N, w, O, x, y, h i
	e = 0
	z = m.G0
	f = z - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if j == e {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 276, 4)))
	l = m.T0[C].(func(*base.Module, i, i) i)(m, j, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = l
	if l == 0 {
		goto b
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if d == 0 {
		h = e
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if n == o {
		h = e
		goto c
	}
	g = n
f:
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	q = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G+g&255<<(uint(q)%32))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 172, 4)))
	if H != 0 {
		goto d
	}
	J = Fn28136(m, l0, r, f+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if k == 0 {
		goto d
	}
	s = *I(p.Add(a, u(l2)))
	if s == 0 {
		x = k
		goto g
	}
	t = Fn9798(m, 200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	c = Fn10092(m, t, s, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = w
	*I(p.Add(a, u(c))) = 9761284
	*I(p.Add(a, v(u(c))+188)) = 14814388
	*I(p.Add(a, v(u(c))+184)) = w
	*I(p.Add(a, v(u(c))+192)) = c + 188
	O = 1
	*B(p.Add(a, v(u(c))+176)) = b(O)
	x = c
g:
	*I(p.Add(a, u(l2))) = x
d:
	y = g + 1
	if o != y {
		g = y
		goto f
	}
	h = 0
c:
	m.G0 = f + 16
	return h
b:
	h = 1
	goto c
a:
	return 0
h:
	*I(p.Add(a, u(l2))) = 0
	goto b
}
func Fn28159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, t, w, d, e, f, x, c, g, y, z, h, k, A, C i
	var D, E, F, G, K, L, l, n, N, O, P, Q, R, o, q, S i
	var T, U, V, W i
	var X, Y, Z, aa, ab j
	switch l2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
a:
	return
b:
	Fn28160(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	goto a
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	q = R + i(u(o)>>3)
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	T = i(j(S) | j(i(1)<<(uint(o&7)%32)))
	*B(p.Add(a, u(q))) = b(T)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if U == 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if V&1 != 0 {
		goto a
	}
	goto b
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	n = L + i(u(l)>>3)
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	O = i(j(N) | j(i(1)<<(uint(l&7)%32)))
	*B(p.Add(a, u(n))) = b(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if P != 0 {
		goto b
	}
	goto a
d:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	e = 3
	f = w + i(u(d)>>(uint(e)%32))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = 1
	g = 7
	y = i(j(x) | j(c<<(uint(d&g)%32)))
	*B(p.Add(a, u(f))) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	h = i(*H(p.Add(a, v(u(l1))+104)))
	k = z + i(u(h)>>(uint(e)%32))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	C = i(j(A) | j(c<<(uint(h&g)%32)))
	*B(p.Add(a, u(k))) = b(C)
	Y = *J(p.Add(a, v(u(l0))+104))
	Z = *J(p.Add(a, v(u(l1))+72))
	*J(p.Add(a, v(u(l0))+104)) = Y & (X | Z)
	aa = *J(p.Add(a, v(u(l0))+120))
	ab = *J(p.Add(a, v(u(l1))+64))
	*J(p.Add(a, v(u(l0))+120)) = aa | ab
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1703, 1))))
	if D != c {
		goto h
	}
	E = *I(p.Add(a, v(u(l1))+100))
	*I(p.Add(a, v(u(l1))+100)) = E | 262144
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if F == 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if G&1 == 0 {
		goto b
	}
	goto a
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1703, 1))))
	if r != 1 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, v(u(l1))+100)) = s | 262144
	return
g:
	return
}
func Fn28526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, k, l, n, e, o, q, r, s, b, F, t, w, G i
	var H, x, f, J, y, g, z, K, L, A, h, B, C, N, j, O i
	var D, P i
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	base.MemoryCopy(m, c, l1, i(140))
	D = c + 140
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn28529(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(c-l, i(140))
	e = n + 1
	if 30678338 <= u(e) {
		goto d
	}
	o = base.I32_div_s(k-l, i(140))
	q = o << 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 15339168 {
		goto g
	}
	s = 30678337
h:
	b = Fn28527(m, d+12, s, n, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, t, l1, i(140))
	w = 140
	*I(p.Add(a, v(u(b))+8)) = t + w
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	f = H - x
	J = base.I32_div_s(f, i(-140))
	y = G + J*w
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
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(b))+12)) = K
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if A == h {
		goto j
	}
	B = -140
	C = h - A + B
	N = base.I32_rem_u_s(C, i(140))
	*I(p.Add(a, v(u(b))+8)) = h + (N - C) + B
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, O-j)
	a = m.M
k:
	D = z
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
func Fn28646(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, c, d, o, q, r, s, t, w, f, l, x, y, z, A i
	var B, g, C, D, E, F, G, J, K, j, e i
	_, _ = r, s
	n = m.G0
	b = n - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 2047
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14842012, 4)))
	r = Fn9465(m, c+85, q)
	a = m.M
	s = 0
	t = i(*H(p.Add(a, k[15])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+601)), 0, 2))) = h(t)
	w = *I(p.Add(a, k[16]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 597, 4))) = w
	e = o
a:
	m.G0 = b + 32
	return e
d:
	f = 1
	l = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, d, l, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	switch y + 1 {
	case 0:
		goto e
	case 1:
		e = l
		goto a
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 15995
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	A = *I(p.Add(a, u(d)))
	B = Fn9082(m, A, 2147483647, 11, b+28, b+24)
	a = m.M
	if B != 0 {
		j = f
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	C = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = g
	if g == 0 {
		j = f
		goto c
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+20))
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(b))) = F
	*I(p.Add(a, v(u(b))+4)) = E
	*I(p.Add(a, v(u(b))+8)) = g
	G = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 14841836, 4)))
	Fn28603(m, D, 2003, 1081172, J, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = G
c:
	e = j
	goto a
e:
	e = 0
	goto a
b:
	return 0
}
func Fn29201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, c, f, l, g, n, w, x, y, z, A, C, D, E, F, G i
	var K, L, d, o, q, r, N, k, s i
	var e, O, P, Q, R j
	_ = C
	t = l4
	c = 0
	f = m.G0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = e
	*J(p.Add(a, v(u(l0))+16)) = 8796093024256
	l = 18399584
	*I(p.Add(a, v(u(l0))+12)) = l
	*I(p.Add(a, v(u(l0))+8)) = l
	*J(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = c
	*I(p.Add(a, v(u(l0))+36)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4))) = c
	*I(p.Add(a, v(u(l0))+72)) = c
	*B(p.Add(a, v(u(l0))+70)) = b(c)
	*H(p.Add(a, v(u(l0))+68)) = h(c)
	*I(p.Add(a, v(u(l0))+56)) = 14814388
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+616)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4))) = c
	*J(p.Add(a, v(u(l0))+644)) = 1
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+44)) = c
	*I(p.Add(a, v(u(l0))+48)) = l0 + 52
	*J(p.Add(a, v(u(l0))+632)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+640)), 0, 4))) = c
	*I(p.Add(a, v(u(l0))+588)) = c
	*B(p.Add(a, v(u(l0))+76)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 668, 4))) = 0
	*I(p.Add(a, v(u(l0))+660)) = l2
	*I(p.Add(a, v(u(l0))+656)) = l1
	*I(p.Add(a, v(u(l0))+664)) = 10840500
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 4))) = l0 + 656
	base.MemoryCopy(m, l0+676, i(10840412), i(80))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 1))) = b(t)
	*I(p.Add(a, v(u(l0))+780)) = l5
	g = 0
	*I(p.Add(a, v(u(l0))+776)) = g
	*I(p.Add(a, v(u(l0))+772)) = l3
	*B(p.Add(a, v(u(l0))+768)) = b(g)
	*I(p.Add(a, v(u(l0))+764)) = 1
	*B(p.Add(a, v(u(l0))+760)) = b(g)
	*I(p.Add(a, v(u(l0))+756)) = g
	if l5 != 0 {
		goto c
	}
	n = Fn9012(m, 9272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn24075(m, n, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+780)) = x
c:
	return l0
a:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	d = l0 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == 0 {
		goto e
	}
	q = 0
	*I(p.Add(a, u(d))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = q
	r = 18399584
	*I(p.Add(a, v(u(d))+8)) = r
	*I(p.Add(a, v(u(d))+4)) = r
	N = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = N
	k = o
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, k)
	a = m.M
	if s != 0 {
		k = s
		goto f
	}
e:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return 0
b:
	A = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	if A == 0 {
		goto g
	}
	m.ExcPending = 1
	goto a
d:
	z = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, n, 9272)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
g:
	m.G0 = f
	C = Fn9042(m, i(P))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9045(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9043(m)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		{
			m.ExcTag = u(F)
			m.ExcVals[0] = v(Q)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = f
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
func Fn31198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn30835(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn31199(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn30847(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn31200(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn31248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn30835(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn31249(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn30847(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn31250(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn31609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn31712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn30835(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn31713(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn30847(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn31714(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn31960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn30835(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn31961(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn30847(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn31962(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn32061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn32088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn30835(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn32089(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn30847(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn32090(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn32453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn30835(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn32454(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn30847(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn32455(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn32552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn32698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn33225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn32890(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn33226(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn32902(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn33227(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn33272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn32890(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn33273(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn32902(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn33274(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn33544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn33638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn32890(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn33639(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn32902(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn33640(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn33910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn32890(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn33911(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn32902(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn33912(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn34011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn34038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn32890(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn34039(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn32902(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn34040(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn34437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, l, n, z, o, A, q, c, B, C, D, E, F, r, d i
	var s, e, t, f, w, G, H, K, x, g, k i
	var h, L j
	y = m.G0
	b = y - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(l-n, i(104))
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
	Fn32890(m, l0, b, b+48, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn34438(m, b, b+48, 0, l4, l1, l2, l3, b+63)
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
	Fn32902(m, g+12)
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
	if e != s {
		goto f
	}
	k = 1
	goto b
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
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + r
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
g:
	return 0
c:
	k = 0
	goto b
f:
	t = e + 104
	f = t
h:
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		s = w
		e = t
		goto e
	}
	G = Fn34439(m, l1, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	if G != 0 {
		f = f + 104
		goto h
	}
	goto c
	goto c
}
func Fn34536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn34682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, o, c, af, ag, e, ah, ai, d, C, q, D, E, aj i
	var ak, F, G, al, g, am, an, H, J, K, L, h, r, ao, s, t i
	var ap, aq, j, ar, as, f, at, N, O, au, av, P, Q, aw, k, ax i
	var ay, R, S, T, U, l, V, az, w, x, aA, W, X, aB, y, z i
	var aC, Y, n, aD, aE, Z, aF, aa, aG, A, B, aH, ab, ac i
	_ = aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ae != 2 {
		ac = 0
		goto d
	}
	o = l2 + 12
	c = Fn31358(m, b+4, l1+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = ag
g:
	if e != o {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ah != 1 {
		n = 0
		goto a
	}
	ai = *I(p.Add(a, v(u(l2))+8))
	d = ai
i:
	C = base.B2i32(d == o)
	if d == o {
		n = C
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if q < 0 {
		goto j
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = ak + q
	G = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(F)>>(uint(G)%32))&1073741820)), 0, 4)))
	g = al + F&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if am != G {
		h = D
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if an != 2 {
		h = D
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	K = *I(p.Add(a, v(u(g))+128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != L {
		goto k
	}
	if J == H {
		h = 1
		goto b
	}
k:
	h = base.B2i32(J == L) & base.B2i32(K == H)
b:
	if h == 0 {
		n = C
		goto a
	}
e:
	X = *I(p.Add(a, v(u(d))+4))
	if X == 0 {
		goto l
	}
	aB = Fn31424(m, X)
	a = m.M
	Y = aB
m:
	d = Y
	goto i
d:
	m.G0 = b + 16
	return ac
f:
	return 0
n:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto o
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
p:
	e = ab
	goto g
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aE
	Z = Fn31447(m, c, b)
	a = m.M
	if Z != c+4 {
		goto q
	}
r:
	goto n
a:
	aD = *I(p.Add(a, v(u(c))+4))
	Fn31411(m, c, aD)
	a = m.M
	ac = n
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0 - q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = r + 4
	t = Fn31453(m, r, b, ao, s)
	a = m.M
	if t == s {
		goto s
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aq <= ap {
		j = t
		goto t
	}
s:
	j = s
t:
	ar = *I(p.Add(a, v(u(l0))+12))
	if j == ar+4 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	f = as
u:
	if f == j+24 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	N = 0
	O = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	P = av + at
	Q = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(P)>>(uint(Q)%32))&1073741820)), 0, 4)))
	k = aw + P&15*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if ax != Q {
		l = N
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if ay != 2 {
		l = N
		goto c
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	T = *I(p.Add(a, v(u(k))+128))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T != U {
		goto v
	}
	if S == R {
		l = 1
		goto c
	}
v:
	l = base.B2i32(S == U) & base.B2i32(T == R)
c:
	if l == 0 {
		goto w
	}
	V = *I(p.Add(a, v(u(f))+4))
	if V == 0 {
		goto x
	}
	az = Fn31424(m, V)
	a = m.M
	W = az
y:
	f = W
	goto u
w:
	n = 0
	goto a
x:
	w = f
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aA {
		w = x
		goto z
	}
	W = x
	goto y
l:
	y = d
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aC {
		y = z
		goto A
	}
	Y = z
	goto m
q:
	aF = Fn31315(m, c, Z)
	a = m.M
	goto r
o:
	A = e
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aH {
		A = B
		goto B
	}
	ab = B
	goto p
}
func Fn36682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, e, l, n, B, o, f, q, g, b, C, D, E, F, r, s i
	var G, t, w, x, h, c, H, K, L, N, O, P, Q, d i
	var y, z j
	A = m.G0
	e = A - 16
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(B) < u(n) {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l0))) = n
	if o == 0 {
		goto c
	}
	f = o
d:
	q = 0
	g = base.B2i32(f != q)
	if f == q {
		d = g
		goto a
	}
	b = Fn28846(m, 24, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if b == 0 {
		d = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10836944
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = y
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = D
	E = Fn36681(m, l1, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		d = g
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = r + 4
	G = *I(p.Add(a, v(u(l0))+4))
	if u(G) < u(s) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(l0))) = s
	if t == 0 {
		goto c
	}
	w = t + 1
e:
	x = w + -1
	if x == 0 {
		f = f + -1
		goto d
	}
	h = 1
	c = Fn28846(m, 24, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c == 0 {
		d = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10836944
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = z
	K = *I(p.Add(a, k[17]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = K
	L = Fn36681(m, b, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		d = h
		goto a
	}
	O = Fn36680(m, l0, c, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		w = x
		goto e
	}
	d = h
a:
	m.G0 = e + 16
	return d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l3
	Fn52178(m, 3037, 0, e)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = 1
		goto a
	}
b:
	return 0
}
func Fn40579(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var C, b, h, w, k, E, c, l, F, e, x, G, y, f, n, H i
	var g i
	var K, L, N, O j
	var P, Q, R, o, S, q, r, T, U, z, V, W, X, Y, s, t d
	var Z, aa, A, B d
	C = m.G0
	b = C - 64
	m.G0 = b
	h = 8
	w = b + 56
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	k = 16
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = N
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = Q
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = O
	E = m.G0
	c = E - k
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b + k
	*I(p.Add(a, v(u(c))+8)) = b + 48
	Fn37553(m, c+h)
	a = m.M
	m.G0 = c + k
	l = 16
	F = m.G0
	e = F - l
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + l
	*I(p.Add(a, v(u(e))+8)) = b + 32
	Fn37553(m, e+8)
	a = m.M
	m.G0 = e + l
	R = *D(p.Add(a, v(u(b))+32))
	o = *D(p.Add(a, v(u(b))+48))
	S = *D(p.Add(a, v(u(b))+40))
	q = *D(p.Add(a, u(w)))
	r = base.F64_add(base.F64_mul(R, o), base.F64_mul(S, q))
	if base.F64_le(r, d(0)) == 0 {
		z = base.F64_add(base.F64_mul(o, o), base.F64_mul(q, q))
		if base.F64_le(z, r) == 0 {
			*D(p.Add(a, v(u(b))+8)) = base.F64_div(r, z)
			x = 8
			G = m.G0
			y = 16
			f = G - y
			m.G0 = f
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + x
			*I(p.Add(a, v(u(f))+8)) = b + 48
			Fn37554(m, f+x)
			a = m.M
			m.G0 = f + y
			n = 16
			H = m.G0
			g = H - n
			m.G0 = g
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
			*I(p.Add(a, v(u(g))+8)) = b + n
			Fn37555(m, g+8)
			a = m.M
			m.G0 = g + n
			X = *D(p.Add(a, v(u(b))+24))
			Y = *D(p.Add(a, v(u(b))+16))
			s = X
			t = Y
		} else {
			V = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			W = *D(p.Add(a, u(l2)))
			s = V
			t = W
		}
	} else {
		T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		U = *D(p.Add(a, u(l1)))
		s = T
		t = U
	}
	Z = *D(p.Add(a, v(u(l0))+8))
	aa = *D(p.Add(a, v(u(l0))+16))
	m.G0 = b + 64
	A = base.F64_sub(aa, s)
	B = base.F64_sub(Z, t)
	return base.F64_add(base.F64_mul(A, A), base.F64_add(base.F64_mul(B, B), d(0)))
}
func Fn41047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, h, k, l, n, e, o, q, d, r, s, t, f, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O i
	var P, Q, R, S j
	_, _ = B, G
	g = m.G0
	b = g - 32
	m.G0 = b
	c = Fn30439(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn41352(m, l0, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	e = n
c:
	if e != l {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = *I(p.Add(a, v(u(c))+4))
	d = q
e:
	if d == o {
		goto f
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, l2, b+8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = d + 24
		goto e
	}
a:
	K = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
b:
	return
h:
	G = Fn30511(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = e + 20
	goto c
f:
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.G0 = b + 32
	return
d:
	f = Fn30512(m, b+8, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l2, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
	A = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn30511(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn41131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, h, k, l, n, e, o, q, d, r, s, t, f, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O i
	var P, Q, R, S j
	_, _ = B, G
	g = m.G0
	b = g - 32
	m.G0 = b
	c = Fn30436(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn30652(m, l0, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	e = n
c:
	if e != l {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = *I(p.Add(a, v(u(c))+4))
	d = q
e:
	if d == o {
		goto f
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, l2, b+8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = d + 24
		goto e
	}
a:
	K = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
b:
	return
h:
	G = Fn30458(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = e + 20
	goto c
f:
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.G0 = b + 32
	return
d:
	f = Fn30459(m, b+8, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l2, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
	A = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn30458(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn42252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aY, r, aZ, O, ah, a0, a1, P, ai, a2, a3, Q, aj, a4, a5, R i
	var ak, a6, Y, a7, a8, a9, ba, bb, bc, bd, F, S, ax, G, T, ay i
	var H, U, az, be, K, V, aA i
	var b, c, bf, Z, aa, bg, bh, bi, bj, s, bk, ab, ac, bl, bm, bn d
	var bo, L, bp, aB, W, bq, ad, ae, br, bs, bt, bu, N, X, bv, af d
	var ag, bw, bx, by, bz, e, aC, bA, t, w, f, al, g, aD, aE, bB d
	var bC, aF, aG, am, an, bD, x, y, h, ao, k, aH, aI, bE, bF, aJ d
	var aK, ap, aq, z, A, l, ar, n, aL, aM, bG, bH, aN, aO, as, at d
	var bI, bJ, C, E, o, au, q, aP, aQ, bK, bL, aR, aS, av, aw, aT d
	var bM, aU, aV, aW, aX j
	_, _ = ba, bb
	aY = m.G0
	r = aY - 32
	m.G0 = r
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aZ = m.G0
	O = aZ - 16
	m.G0 = O
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		goto r
	}
	if u(ah) < 1044816030 {
		s = d(1)
		goto a
	}
	bf = Fn11982(m, c, d(0))
	a = m.M
	s = bf
a:
	m.G0 = O + 16
	a1 = m.G0
	P = a1 - 16
	m.G0 = P
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto s
	}
	if u(ai) < 1044816030 {
		L = d(1)
		goto b
	}
	bk = Fn11982(m, b, d(0))
	a = m.M
	L = bk
b:
	m.G0 = P + 16
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	aB = base.F64_mul(s, L)
	W = base.F64_sub(bp, aB)
	a3 = m.G0
	Q = a3 - 16
	m.G0 = Q
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto t
	}
	if u(aj) < 1045430272 {
		N = b
		goto c
	}
	bq = Fn11985(m, b, d(0), 0)
	a = m.M
	N = bq
c:
	m.G0 = Q + 16
	X = base.F64_mul(s, N)
	a5 = m.G0
	R = a5 - 16
	m.G0 = R
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		goto u
	}
	if u(ak) < 1045430272 {
		e = c
		goto d
	}
	bv = Fn11985(m, c, d(0), 0)
	a = m.M
	e = bv
d:
	m.G0 = R + 16
	if base.F64_lt(base.F64_sub(base.F64_sub(base.F64_mul(W, aB), base.F64_mul(X, X)), base.F64_mul(e, e)), d(0)) == 0 {
		goto v
	}
	Y = Fn41819(m, r+16, -20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = 412316860597
	*I(p.Add(a, v(u(r))+4)) = 581510
	*I(p.Add(a, u(r))) = 243026
	Fn41820(m, Y, r)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if !(u(ah) < 2146435072) {
		s = base.F64_sub(c, c)
		goto a
	}
	a0 = Fn11984(m, c, O)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	aa = *D(p.Add(a, u(O)))
	switch a0 & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	bg = Fn11982(m, aa, Z)
	a = m.M
	s = bg
	goto a
z:
	bj = Fn11985(m, aa, Z, 1)
	a = m.M
	s = bj
	goto a
y:
	bi = Fn11982(m, aa, Z)
	a = m.M
	s = base.F64_neg(bi)
	goto a
x:
	bh = Fn11985(m, aa, Z, 1)
	a = m.M
	s = base.F64_neg(bh)
	goto a
s:
	if !(u(ai) < 2146435072) {
		L = base.F64_sub(b, b)
		goto b
	}
	a2 = Fn11984(m, b, P)
	a = m.M
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ac = *D(p.Add(a, u(P)))
	switch a2 & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	bl = Fn11982(m, ac, ab)
	a = m.M
	L = bl
	goto b
C:
	bo = Fn11985(m, ac, ab, 1)
	a = m.M
	L = bo
	goto b
B:
	bn = Fn11982(m, ac, ab)
	a = m.M
	L = base.F64_neg(bn)
	goto b
A:
	bm = Fn11985(m, ac, ab, 1)
	a = m.M
	L = base.F64_neg(bm)
	goto b
v:
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 1))))
	if bc != 1 {
		goto D
	}
	bA = Fn33775(m, e, W)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto i
	}
	t = base.F64_div(X, bA)
	aU = base.I64_reinterpret_f64(t)
	F = base.I32_wrap_i64(j(v(aU)>>32)) & 2147483647
	if u(F) < 1141899264 {
		goto E
	}
	if base.F64_ne(t, t) != 0 {
		am = t
		goto j
	}
	an = base.F64_copysign(d(1.5707963267948966), t)
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aC, an)
	bD = *D(p.Add(a, v(u(l0))+336))
	x = base.F64_div(e, W)
	aV = base.I64_reinterpret_f64(x)
	G = base.I32_wrap_i64(j(v(aV)>>32)) & 2147483647
	if u(G) < 1141899264 {
		goto F
	}
	if base.F64_ne(x, x) != 0 {
		ap = x
		goto k
	}
	aq = base.F64_copysign(d(1.5707963267948966), x)
o:
	aT = base.F64_mul(bD, aq)
G:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aT
	m.G0 = r + 32
	return
t:
	if !(u(aj) < 2146435072) {
		N = base.F64_sub(b, b)
		goto c
	}
	a4 = Fn11984(m, b, Q)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ae = *D(p.Add(a, u(Q)))
	switch a4 & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	br = Fn11985(m, ae, ad, 1)
	a = m.M
	N = br
	goto c
J:
	bu = Fn11982(m, ae, ad)
	a = m.M
	N = base.F64_neg(bu)
	goto c
I:
	bt = Fn11985(m, ae, ad, 1)
	a = m.M
	N = base.F64_neg(bt)
	goto c
H:
	bs = Fn11982(m, ae, ad)
	a = m.M
	N = bs
	goto c
u:
	if !(u(ak) < 2146435072) {
		e = base.F64_sub(c, c)
		goto d
	}
	a6 = Fn11984(m, c, R)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	ag = *D(p.Add(a, u(R)))
	switch a6 & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	bw = Fn11985(m, ag, af, 1)
	a = m.M
	e = bw
	goto d
M:
	bz = Fn11982(m, ag, af)
	a = m.M
	e = base.F64_neg(bz)
	goto d
L:
	by = Fn11985(m, ag, af, 1)
	a = m.M
	e = base.F64_neg(by)
	goto d
K:
	bx = Fn11982(m, ag, af)
	a = m.M
	e = bx
	goto d
i:
	return
w:
	a9 = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 10891920
	ba = Fn8971(m, Y+8)
	a = m.M
	bb = Fn8959(m, Y)
	a = m.M
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto i
D:
	z = base.F64_div(X, W)
	aW = base.I64_reinterpret_f64(z)
	H = base.I32_wrap_i64(j(v(aW)>>32)) & 2147483647
	if u(H) < 1141899264 {
		goto N
	}
	if base.F64_ne(z, z) != 0 {
		as = z
		goto l
	}
	at = base.F64_copysign(d(1.5707963267948966), z)
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(at, aC)
	bI = *D(p.Add(a, v(u(l0))+336))
	bJ = Fn33775(m, X, W)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto i
	}
	C = base.F64_div(e, bJ)
	aX = base.I64_reinterpret_f64(C)
	K = base.I32_wrap_i64(j(v(aX)>>32)) & 2147483647
	if u(K) < 1141899264 {
		goto O
	}
	if base.F64_ne(C, C) != 0 {
		av = C
		goto m
	}
	aw = base.F64_copysign(d(1.5707963267948966), C)
q:
	aT = base.F64_mul(bI, aw)
	goto G
j:
	an = am
	goto n
E:
	if 1071382527 < u(F) {
		goto P
	}
	if 1044381696 <= u(F) {
		f = t
		S = -1
		goto e
	}
	am = t
	goto j
e:
	al = base.F64_mul(f, f)
	g = base.F64_mul(al, al)
	aD = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aE = base.F64_mul(al, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(F) {
		goto Q
	}
	an = base.F64_sub(f, base.F64_mul(f, base.F64_add(aD, aE)))
	goto n
P:
	w = base.F64_abs(t)
	if 1072889855 < u(F) {
		goto R
	}
	if 1072037887 < u(F) {
		goto S
	}
	f = base.F64_div(base.F64_add(base.F64_add(w, w), d(-1)), base.F64_add(w, d(2)))
	S = 0
	goto e
R:
	if 1073971199 < u(F) {
		goto T
	}
	f = base.F64_div(base.F64_add(w, d(-1.5)), base.F64_add(base.F64_mul(w, d(1.5)), d(1)))
	S = 2
	goto e
S:
	f = base.F64_div(base.F64_add(w, d(-1)), base.F64_add(w, d(1)))
	S = 1
	goto e
T:
	f = base.F64_div(d(-1), w)
	S = 3
	goto e
Q:
	ax = S << 3
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 9826080, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 9826112, 8)))
	aF = base.F64_sub(bB, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(aD, aE)), bC), f))
	if aU < 0 {
		goto U
	}
	aG = aF
V:
	am = aG
	goto j
U:
	aG = base.F64_neg(aF)
	goto V
k:
	aq = ap
	goto o
F:
	if 1071382527 < u(G) {
		goto W
	}
	if 1044381696 <= u(G) {
		h = x
		T = -1
		goto f
	}
	ap = x
	goto k
f:
	ao = base.F64_mul(h, h)
	k = base.F64_mul(ao, ao)
	aH = base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aI = base.F64_mul(ao, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(G) {
		goto X
	}
	aq = base.F64_sub(h, base.F64_mul(h, base.F64_add(aH, aI)))
	goto o
W:
	y = base.F64_abs(x)
	if 1072889855 < u(G) {
		goto Y
	}
	if 1072037887 < u(G) {
		goto Z
	}
	h = base.F64_div(base.F64_add(base.F64_add(y, y), d(-1)), base.F64_add(y, d(2)))
	T = 0
	goto f
Y:
	if 1073971199 < u(G) {
		goto aa
	}
	h = base.F64_div(base.F64_add(y, d(-1.5)), base.F64_add(base.F64_mul(y, d(1.5)), d(1)))
	T = 2
	goto f
Z:
	h = base.F64_div(base.F64_add(y, d(-1)), base.F64_add(y, d(1)))
	T = 1
	goto f
aa:
	h = base.F64_div(d(-1), y)
	T = 3
	goto f
X:
	ay = T << 3
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 9826080, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 9826112, 8)))
	aJ = base.F64_sub(bE, base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_add(aH, aI)), bF), h))
	if aV < 0 {
		goto ab
	}
	aK = aJ
ac:
	ap = aK
	goto k
ab:
	aK = base.F64_neg(aJ)
	goto ac
l:
	at = as
	goto p
N:
	if 1071382527 < u(H) {
		goto ad
	}
	if 1044381696 <= u(H) {
		l = z
		U = -1
		goto g
	}
	as = z
	goto l
g:
	ar = base.F64_mul(l, l)
	n = base.F64_mul(ar, ar)
	aL = base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aM = base.F64_mul(ar, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(H) {
		goto ae
	}
	at = base.F64_sub(l, base.F64_mul(l, base.F64_add(aL, aM)))
	goto p
ad:
	A = base.F64_abs(z)
	if 1072889855 < u(H) {
		goto af
	}
	if 1072037887 < u(H) {
		goto ag
	}
	l = base.F64_div(base.F64_add(base.F64_add(A, A), d(-1)), base.F64_add(A, d(2)))
	U = 0
	goto g
af:
	if 1073971199 < u(H) {
		goto ah
	}
	l = base.F64_div(base.F64_add(A, d(-1.5)), base.F64_add(base.F64_mul(A, d(1.5)), d(1)))
	U = 2
	goto g
ag:
	l = base.F64_div(base.F64_add(A, d(-1)), base.F64_add(A, d(1)))
	U = 1
	goto g
ah:
	l = base.F64_div(d(-1), A)
	U = 3
	goto g
ae:
	az = U << 3
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 9826080, 8)))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 9826112, 8)))
	aN = base.F64_sub(bG, base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_add(aL, aM)), bH), l))
	if aW < 0 {
		goto ai
	}
	aO = aN
aj:
	as = aO
	goto l
ai:
	aO = base.F64_neg(aN)
	goto aj
m:
	aw = av
	goto q
O:
	if 1071382527 < u(K) {
		goto ak
	}
	if 1044381696 <= u(K) {
		o = C
		V = -1
		goto h
	}
	av = C
	goto m
h:
	au = base.F64_mul(o, o)
	q = base.F64_mul(au, au)
	aP = base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aQ = base.F64_mul(au, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(K) {
		goto al
	}
	aw = base.F64_sub(o, base.F64_mul(o, base.F64_add(aP, aQ)))
	goto q
ak:
	E = base.F64_abs(C)
	if 1072889855 < u(K) {
		goto am
	}
	if 1072037887 < u(K) {
		goto an
	}
	o = base.F64_div(base.F64_add(base.F64_add(E, E), d(-1)), base.F64_add(E, d(2)))
	V = 0
	goto h
am:
	if 1073971199 < u(K) {
		goto ao
	}
	o = base.F64_div(base.F64_add(E, d(-1.5)), base.F64_add(base.F64_mul(E, d(1.5)), d(1)))
	V = 2
	goto h
an:
	o = base.F64_div(base.F64_add(E, d(-1)), base.F64_add(E, d(1)))
	V = 1
	goto h
ao:
	o = base.F64_div(d(-1), E)
	V = 3
	goto h
al:
	aA = V << 3
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 9826080, 8)))
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 9826112, 8)))
	aR = base.F64_sub(bK, base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_add(aP, aQ)), bL), o))
	if aX < 0 {
		goto ap
	}
	aS = aR
aq:
	av = aS
	goto m
ap:
	aS = base.F64_neg(aR)
	goto aq
}
func Fn42467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, c, t, z, A, o, h, q, Q, k, w, R, B, C, S, r i
	var T, U, V, W, X i
	var Y, Z, E, e, aa, ab, F, l, ac, ad, ae, n, af, x, b, g d
	var ag, ah, ai, aj, s, G, H, f, K, L, N, ak, al d
	var O, y, am j
	_, _ = W, X
	P = m.G0
	c = P - 32
	m.G0 = c
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	e = base.F64_div(Z, E)
	aa = *D(p.Add(a, v(u(l0))+336))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	F = base.F64_div(ab, E)
	l = base.F64_sub(aa, F)
	if base.F64_eq(l, l)&base.F64_eq(e, e) != 0 {
		goto e
	}
	b = base.F64_add(e, l)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(b, Y)
	g = base.F64_mul(b, d(0.5))
	Q = m.G0
	k = Q - 16
	m.G0 = k
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto f
	}
	if u(w) < 1044381696 {
		s = g
		goto b
	}
	ag = Fn11988(m, g, d(0), 0)
	a = m.M
	s = ag
b:
	m.G0 = k + 16
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	H = base.F64_sub(F, base.F64_mul(e, s))
	B = -11
	f = H
g:
	C = B + 1
	if C == 0 {
		goto h
	}
	K = d(1)
	L = base.F64_div(base.F64_sub(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), G), K)), H), base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, d(3))), G), K))
	N = base.F64_sub(f, L)
	if base.F64_lt(base.F64_abs(L), d(1e-12)) == 0 {
		B = C
		f = N
		goto g
	}
	ak = *D(p.Add(a, v(u(l0))+352))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_add(N, ak)
	al = Fn42001(m, c+16, l1+24, l0+296)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = al
	m.G0 = c + 32
	return
e:
	O = base.I64_reinterpret_f64(l)
	t = base.I32_wrap_i64(j(v(O) >> 32))
	z = base.I32_wrap_i64(O)
	if t+-1072693248|z == 0 {
		ac = Fn11980(m, e)
		a = m.M
		b = ac
		goto a
	}
	A = i(u(t)>>30) & 2
	y = base.I64_reinterpret_f64(e)
	o = A | base.I32_wrap_i64(j(v(y)>>63))
	h = base.I32_wrap_i64(j(v(y)>>32)) & 2147483647
	if h|base.I32_wrap_i64(y) != 0 {
		goto i
	}
	switch o {
	default:
		x = e
	case 2:
		goto j
	case 3:
		goto k
	}
d:
	b = x
	goto a
i:
	q = t & 2147483647
	if q|z != 0 {
		goto l
	}
	b = base.F64_copysign(d(1.5707963267948966), e)
	goto a
k:
	b = d(-3.141592653589793)
	goto a
j:
	b = d(3.141592653589793)
	goto a
l:
	if q != 2146435072 {
		goto m
	}
	if h == 2146435072 {
		ad = *D(p.Add(a, base.MemoryEA(m, v(u(o<<3)), 9826144, 8)))
		b = ad
		goto a
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(o<<3)), 9826176, 8)))
	x = af
	goto d
m:
	if h == 2146435072 {
		goto n
	}
	if u(h) <= u(q+67108864) {
		goto o
	}
n:
	b = base.F64_copysign(d(1.5707963267948966), e)
	goto a
o:
	if A == 0 {
		goto p
	}
	if u(h+67108864) < u(q) {
		n = d(0)
		goto q
	}
p:
	ae = Fn11980(m, base.F64_abs(base.F64_div(e, l)))
	a = m.M
	n = ae
q:
	switch o {
	default:
		x = n
		goto d
	case 1:
		goto r
	case 2:
		goto s
	case 3:
	}
	b = base.F64_add(base.F64_add(n, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
s:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(n, d(-1.2246467991473532e-16)))
	goto a
r:
	b = base.F64_neg(n)
	goto a
f:
	if !(u(w) < 2146435072) {
		s = base.F64_sub(g, g)
		goto b
	}
	R = Fn11984(m, g, k)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	aj = Fn11988(m, ah, ai, R&1)
	a = m.M
	s = aj
	goto b
h:
	r = Fn41819(m, c+16, -20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 412316860580
	*I(p.Add(a, v(u(c))+4)) = 570739
	*I(p.Add(a, u(c))) = 247864
	Fn41820(m, r, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
t:
	V = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10891920
	W = Fn8971(m, r+8)
	a = m.M
	X = Fn8959(m, r)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto c
}
func Fn42611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, g, N, P, c, Q, h, R, T, U, V, W, X, Y, Z, aa i
	var k, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, r, H, al, am, s i
	var J, an, ao, t, K, ap, aq, ar, w, L, as, at, au, av, aw i
	var e, f, ax, x, y, ay, az, aA, aB, l, aC, z, A, aD, aE, aF d
	var aG, n, aH, C, E, aI, aJ, aK, aL, o, aM, F, G, aN, aO, aP d
	var aQ, q d
	var aR, aS, aT, aU j
	_ = av
	O = m.G0
	g = O - 16
	m.G0 = g
	N = Fn9012(m, 400)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	c = Fn41958(m, N, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10947804
	h = Fn9646(m, g+4, 84671)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	e = Fn41900(m, l1, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Y {
		goto i
	}
	Z = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
i:
	k = Fn9646(m, g+4, 322963)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	f = Fn41900(m, l1, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ah {
		goto k
	}
	ai = *I(p.Add(a, u(k)))
	aj = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
k:
	ak = m.G0
	r = ak - 16
	m.G0 = r
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto l
	}
	if u(H) < 1044816030 {
		l = d(1)
		goto a
	}
	ax = Fn11982(m, e, d(0))
	a = m.M
	l = ax
a:
	m.G0 = r + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 8))) = l
	am = m.G0
	s = am - 16
	m.G0 = s
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto m
	}
	if u(J) < 1045430272 {
		n = f
		goto b
	}
	aC = Fn11985(m, f, d(0), 0)
	a = m.M
	n = aC
b:
	m.G0 = s + 16
	*D(p.Add(a, v(u(c))+368)) = n
	ao = m.G0
	t = ao - 16
	m.G0 = t
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto n
	}
	if u(K) < 1044816030 {
		o = d(1)
		goto c
	}
	aH = Fn11982(m, f, d(0))
	a = m.M
	o = aH
c:
	m.G0 = t + 16
	*D(p.Add(a, v(u(c))+360)) = o
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 1))) = b(aq)
	ar = m.G0
	w = ar - 16
	m.G0 = w
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto o
	}
	if u(L) < 1045430272 {
		q = e
		goto d
	}
	aM = Fn11985(m, e, d(0), 0)
	a = m.M
	q = aM
d:
	m.G0 = w + 16
	*D(p.Add(a, v(u(c))+376)) = q
	Fn42602(m, l1, c+8, c+296)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	*I(p.Add(a, u(c))) = 10947436
	m.G0 = g + 16
	return c
f:
	aw = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, N, 400)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
g:
	return 0
e:
	au = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	av = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto f
h:
	U = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < V {
		goto p
	}
	W = *I(p.Add(a, u(h)))
	X = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto e
j:
	ad = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ae {
		goto q
	}
	af = *I(p.Add(a, u(k)))
	ag = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto e
l:
	if !(u(H) < 2146435072) {
		l = base.F64_sub(e, e)
		goto a
	}
	al = Fn11984(m, e, r)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	y = *D(p.Add(a, u(r)))
	switch al & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ay = Fn11982(m, y, x)
	a = m.M
	l = ay
	goto a
t:
	aB = Fn11985(m, y, x, 1)
	a = m.M
	l = aB
	goto a
s:
	aA = Fn11982(m, y, x)
	a = m.M
	l = base.F64_neg(aA)
	goto a
r:
	az = Fn11985(m, y, x, 1)
	a = m.M
	l = base.F64_neg(az)
	goto a
m:
	if !(u(J) < 2146435072) {
		n = base.F64_sub(f, f)
		goto b
	}
	an = Fn11984(m, f, s)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	A = *D(p.Add(a, u(s)))
	switch an & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aD = Fn11985(m, A, z, 1)
	a = m.M
	n = aD
	goto b
w:
	aG = Fn11982(m, A, z)
	a = m.M
	n = base.F64_neg(aG)
	goto b
v:
	aF = Fn11985(m, A, z, 1)
	a = m.M
	n = base.F64_neg(aF)
	goto b
u:
	aE = Fn11982(m, A, z)
	a = m.M
	n = aE
	goto b
n:
	if !(u(K) < 2146435072) {
		o = base.F64_sub(f, f)
		goto c
	}
	ap = Fn11984(m, f, t)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	E = *D(p.Add(a, u(t)))
	switch ap & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aI = Fn11982(m, E, C)
	a = m.M
	o = aI
	goto c
z:
	aL = Fn11985(m, E, C, 1)
	a = m.M
	o = aL
	goto c
y:
	aK = Fn11982(m, E, C)
	a = m.M
	o = base.F64_neg(aK)
	goto c
x:
	aJ = Fn11985(m, E, C, 1)
	a = m.M
	o = base.F64_neg(aJ)
	goto c
o:
	if !(u(L) < 2146435072) {
		q = base.F64_sub(e, e)
		goto d
	}
	as = Fn11984(m, e, w)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	G = *D(p.Add(a, u(w)))
	switch as & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aN = Fn11985(m, G, F, 1)
	a = m.M
	q = aN
	goto d
C:
	aQ = Fn11982(m, G, F)
	a = m.M
	q = base.F64_neg(aQ)
	goto d
B:
	aP = Fn11985(m, G, F, 1)
	a = m.M
	q = base.F64_neg(aP)
	goto d
A:
	aO = Fn11982(m, G, F)
	a = m.M
	q = aO
	goto d
}
func Fn42689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, W, t, w, X, Y, Z, aa, h, P, b, ab, x, y, ac, ad d
	var ae, af, g, ag, z, A, ah, ai, aj, ak, f, Q, R, S, G, al d
	var T, U, c, am, B, C, an, ao, ap, aq, k, ar, E, F, as, at d
	var au, av, l d
	var aw, ax, ay, az, aA, n, H, aB, V, I, aC, o, K, aD, aE, q i
	var L, aF, aG, r, N, aH, aI, s, O, aJ i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aw = base.AtomicLoad32_8u(m, i(0), i(18375776))
	if aw&1 != 0 {
		goto f
	}
	ax = Fn8947(m, 18375776)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	if ax == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375768, 8))) = 4607394977673999206
	Fn8949(m, 18375776)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
f:
	aA = m.G0
	n = aA - 16
	m.G0 = n
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto h
	}
	if u(H) < 1045430272 {
		h = e
		goto a
	}
	W = Fn11985(m, e, d(0), 0)
	a = m.M
	h = W
a:
	m.G0 = n + 16
	P = base.F64_mul(e, e)
	V = -11
	b = base.F64_mul(e, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, d(0.0046292)), d(0.00909953))), d(0.615709)))
i:
	I = V + 1
	if I == 0 {
		G = b
		goto j
	}
	aC = m.G0
	o = aC - 16
	m.G0 = o
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto k
	}
	if u(K) < 1044816030 {
		g = d(1)
		goto b
	}
	ab = Fn11982(m, b, d(0))
	a = m.M
	g = ab
b:
	m.G0 = o + 16
	aE = m.G0
	q = aE - 16
	m.G0 = q
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto l
	}
	if u(L) < 1045430272 {
		f = b
		goto c
	}
	ag = Fn11985(m, b, d(0), 0)
	a = m.M
	f = ag
c:
	m.G0 = q + 16
	Q = base.F64_add(g, d(-1))
	R = base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(f, Q), b), base.F64_mul(h, d(0.6141848493043784))), base.F64_sub(base.F64_add(base.F64_mul(g, Q), d(1)), base.F64_mul(f, f)))
	S = base.F64_sub(b, R)
	if base.F64_lt(base.F64_abs(R), d(1e-10)) == 0 {
		V = I
		b = S
		goto i
	}
	G = S
j:
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, 0, 18375768, 8)))
	if base.F64_lt(G, d(0)) != 0 {
		goto m
	}
	U = T
n:
	if I != 0 {
		goto o
	}
	c = U
p:
	aG = m.G0
	r = aG - 16
	m.G0 = r
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto q
	}
	if u(N) < 1044816030 {
		k = d(1)
		goto d
	}
	am = Fn11982(m, c, d(0))
	a = m.M
	k = am
d:
	m.G0 = r + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(al, d(1.8949)), base.F64_add(k, d(-0.5)))
	aI = m.G0
	s = aI - 16
	m.G0 = s
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto r
	}
	if u(O) < 1045430272 {
		l = c
		goto e
	}
	ar = Fn11985(m, c, d(0), 0)
	a = m.M
	l = ar
e:
	m.G0 = s + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(l, d(1.71848))
	return
g:
	return
h:
	if !(u(H) < 2146435072) {
		h = base.F64_sub(e, e)
		goto a
	}
	aB = Fn11984(m, e, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch aB & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	X = Fn11985(m, w, t, 1)
	a = m.M
	h = X
	goto a
u:
	aa = Fn11982(m, w, t)
	a = m.M
	h = base.F64_neg(aa)
	goto a
t:
	Z = Fn11985(m, w, t, 1)
	a = m.M
	h = base.F64_neg(Z)
	goto a
s:
	Y = Fn11982(m, w, t)
	a = m.M
	h = Y
	goto a
k:
	if !(u(K) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	aD = Fn11984(m, b, o)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	y = *D(p.Add(a, u(o)))
	switch aD & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	ac = Fn11982(m, y, x)
	a = m.M
	g = ac
	goto b
x:
	af = Fn11985(m, y, x, 1)
	a = m.M
	g = af
	goto b
w:
	ae = Fn11982(m, y, x)
	a = m.M
	g = base.F64_neg(ae)
	goto b
v:
	ad = Fn11985(m, y, x, 1)
	a = m.M
	g = base.F64_neg(ad)
	goto b
l:
	if !(u(L) < 2146435072) {
		f = base.F64_sub(b, b)
		goto c
	}
	aF = Fn11984(m, b, q)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	A = *D(p.Add(a, u(q)))
	switch aF & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	ah = Fn11985(m, A, z, 1)
	a = m.M
	f = ah
	goto c
A:
	ak = Fn11982(m, A, z)
	a = m.M
	f = base.F64_neg(ak)
	goto c
z:
	aj = Fn11985(m, A, z, 1)
	a = m.M
	f = base.F64_neg(aj)
	goto c
y:
	ai = Fn11982(m, A, z)
	a = m.M
	f = ai
	goto c
m:
	U = base.F64_neg(T)
	goto n
o:
	c = G
	goto p
q:
	if !(u(N) < 2146435072) {
		k = base.F64_sub(c, c)
		goto d
	}
	aH = Fn11984(m, c, r)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	C = *D(p.Add(a, u(r)))
	switch aH & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	an = Fn11982(m, C, B)
	a = m.M
	k = an
	goto d
D:
	aq = Fn11985(m, C, B, 1)
	a = m.M
	k = aq
	goto d
C:
	ap = Fn11982(m, C, B)
	a = m.M
	k = base.F64_neg(ap)
	goto d
B:
	ao = Fn11985(m, C, B, 1)
	a = m.M
	k = base.F64_neg(ao)
	goto d
r:
	if !(u(O) < 2146435072) {
		l = base.F64_sub(c, c)
		goto e
	}
	aJ = Fn11984(m, c, s)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	F = *D(p.Add(a, u(s)))
	switch aJ & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	as = Fn11985(m, F, E, 1)
	a = m.M
	l = as
	goto e
G:
	av = Fn11982(m, F, E)
	a = m.M
	l = base.F64_neg(av)
	goto e
F:
	au = Fn11985(m, F, E, 1)
	a = m.M
	l = base.F64_neg(au)
	goto e
E:
	at = Fn11982(m, F, E)
	a = m.M
	l = at
	goto e
}
func Fn43333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30373(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+6)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+2)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30373(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+2)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+6)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn29357(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+6)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+2)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, f, y, z, c, A, C, D, E, F, q, d, g, h, G, H i
	var J, r, K, s, l, n, o, t, L, N, k, O, P, Q, R, w i
	var S, T, e, U, V, W, X, Y i
	var Z j
	_, _ = U, X
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, f+4, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = 0
	d = F
	g = q
	h = q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == G {
		goto e
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+4))
	r = Fn30376(m, H, J, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	s = d + 24
	l = 1
	n = r ^ l | g
	o = h | r
	if o&l == 0 {
		d = s
		g = n
		h = o
		goto d
	}
	if n&1 == 0 {
		d = s
		g = n
		h = o
		goto d
	}
	t = l
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((L+-58)&255) {
		goto g
	}
	N = 48
	*B(p.Add(a, u(l2))) = b(N)
g:
	k = 0
	if t&1 == k {
		e = k
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if 245 < u((O+-58)&255) {
		e = k
		goto a
	}
	P = 48
	*B(p.Add(a, v(u(l2))+6)) = b(P)
	e = k
a:
	U = Fn30377(m, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = f + 16
		return e
	}
c:
	W = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	X = Fn30377(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
b:
	return 0
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if 245 < u((Q+-58)&255) {
		goto i
	}
	R = 48
	*B(p.Add(a, v(u(l2))+2)) = b(R)
i:
	w = 1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if 245 < u((S+-58)&255) {
		e = w
		goto a
	}
	T = 48
	*B(p.Add(a, v(u(l2))+6)) = b(T)
	e = w
	goto a
e:
	if h&1 == 0 {
		goto h
	}
	t = g
	goto f
}
func Fn43367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, f, y, z, c, A, C, D, E, F, q, d, g, h, G, H i
	var J, r, K, s, l, n, o, t, L, N, k, O, P, Q, R, w i
	var S, T, e, U, V, W, X, Y i
	var Z j
	_, _ = U, X
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, f+4, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = 0
	d = F
	g = q
	h = q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == G {
		goto e
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+4))
	r = Fn30376(m, H, J, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	s = d + 24
	l = 1
	n = r ^ l | g
	o = h | r
	if o&l == 0 {
		d = s
		g = n
		h = o
		goto d
	}
	if n&1 == 0 {
		d = s
		g = n
		h = o
		goto d
	}
	t = l
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((L+-58)&255) {
		goto g
	}
	N = 48
	*B(p.Add(a, u(l2))) = b(N)
g:
	k = 0
	if t&1 == k {
		e = k
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if 245 < u((O+-58)&255) {
		e = k
		goto a
	}
	P = 48
	*B(p.Add(a, v(u(l2))+2)) = b(P)
	e = k
a:
	U = Fn30377(m, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = f + 16
		return e
	}
c:
	W = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	X = Fn30377(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
b:
	return 0
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if 245 < u((Q+-58)&255) {
		goto i
	}
	R = 48
	*B(p.Add(a, v(u(l2))+6)) = b(R)
i:
	w = 1
	S = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((S+-58)&255) {
		e = w
		goto a
	}
	T = 48
	*B(p.Add(a, v(u(l2))+2)) = b(T)
	e = w
	goto a
e:
	if h&1 == 0 {
		goto h
	}
	t = g
	goto f
}
func Fn43384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn29357(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+2)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+6)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30711(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+6)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+2)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30711(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+2)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+6)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30703(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+6)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+2)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn43443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, f, E, F, c, G, H, J, K, t, l, L, w, d, g, h i
	var N, O, x, P, n, y, Q, o, z, q, r, s, A, R, S, k i
	var T, U, V, W, C, X, Y, e, Z, aa, ab, ac, ad i
	var ae j
	_, _ = Z, ac
	D = m.G0
	f = D - 16
	m.G0 = f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn29796(m, f+4, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = m.G0
	t = 16
	l = K - t
	m.G0 = l
	Fn29801(m, H, J, l+15)
	a = m.M
	m.G0 = l + t
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = 0
	d = L
	g = w
	h = w
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == N {
		goto d
	}
	O = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+4))
	P = m.G0
	n = P - 16
	m.G0 = n
	y = Fn29802(m, O, x, d, n+15)
	a = m.M
	if y != x {
		goto e
	}
	o = 0
f:
	m.G0 = n + 16
	z = d + 24
	q = 1
	r = o ^ q | g
	s = h | o
	if s&q == 0 {
		d = z
		g = r
		h = s
		goto c
	}
	if r&1 == 0 {
		d = z
		g = r
		h = s
		goto c
	}
	A = q
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((R+-58)&255) {
		goto h
	}
	S = 48
	*B(p.Add(a, u(l2))) = b(S)
h:
	k = 0
	if A&1 == k {
		e = k
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if 245 < u((T+-58)&255) {
		e = k
		goto a
	}
	U = 48
	*B(p.Add(a, v(u(l2))+6)) = b(U)
	e = k
a:
	Z = Fn29799(m, c)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = f + 16
		return e
	}
	ab = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ac = Fn29799(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
b:
	return 0
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if 245 < u((V+-58)&255) {
		goto j
	}
	W = 48
	*B(p.Add(a, v(u(l2))+2)) = b(W)
j:
	C = 1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if 245 < u((X+-58)&255) {
		e = C
		goto a
	}
	Y = 48
	*B(p.Add(a, v(u(l2))+6)) = b(Y)
	e = C
	goto a
d:
	if h&1 == 0 {
		goto i
	}
	A = g
	goto g
e:
	Q = Fn29593(m, d, y)
	a = m.M
	o = Q ^ 1
	goto f
}
func Fn43444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, f, E, F, c, G, H, J, K, t, l, L, w, d, g, h i
	var N, O, x, P, n, y, Q, o, z, q, r, s, A, R, S, k i
	var T, U, V, W, C, X, Y, e, Z, aa, ab, ac, ad i
	var ae j
	_, _ = Z, ac
	D = m.G0
	f = D - 16
	m.G0 = f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn29796(m, f+4, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = m.G0
	t = 16
	l = K - t
	m.G0 = l
	Fn29801(m, H, J, l+15)
	a = m.M
	m.G0 = l + t
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = 0
	d = L
	g = w
	h = w
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == N {
		goto d
	}
	O = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+4))
	P = m.G0
	n = P - 16
	m.G0 = n
	y = Fn29802(m, O, x, d, n+15)
	a = m.M
	if y != x {
		goto e
	}
	o = 0
f:
	m.G0 = n + 16
	z = d + 24
	q = 1
	r = o ^ q | g
	s = h | o
	if s&q == 0 {
		d = z
		g = r
		h = s
		goto c
	}
	if r&1 == 0 {
		d = z
		g = r
		h = s
		goto c
	}
	A = q
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((R+-58)&255) {
		goto h
	}
	S = 48
	*B(p.Add(a, u(l2))) = b(S)
h:
	k = 0
	if A&1 == k {
		e = k
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if 245 < u((T+-58)&255) {
		e = k
		goto a
	}
	U = 48
	*B(p.Add(a, v(u(l2))+2)) = b(U)
	e = k
a:
	Z = Fn29799(m, c)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = f + 16
		return e
	}
	ab = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ac = Fn29799(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
b:
	return 0
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if 245 < u((V+-58)&255) {
		goto j
	}
	W = 48
	*B(p.Add(a, v(u(l2))+6)) = b(W)
j:
	C = 1
	X = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((X+-58)&255) {
		e = C
		goto a
	}
	Y = 48
	*B(p.Add(a, v(u(l2))+2)) = b(Y)
	e = C
	goto a
d:
	if h&1 == 0 {
		goto i
	}
	A = g
	goto g
e:
	Q = Fn29593(m, d, y)
	a = m.M
	o = Q ^ 1
	goto f
}
func Fn43461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, d, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var c, E, F, G, g, H, n, J, K, L, o, N, O, P, h, Q i
	var R, q, S i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	d = l2
	e = l2 * 24
d:
	if j == d {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30703(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = c
		goto j
	}
	F = 50
	*B(p.Add(a, u(c))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 50
	*B(p.Add(a, v(u(g))+2)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	q = R
m:
	S = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((N+-58)&255) {
		goto n
	}
	O = 50
	*B(p.Add(a, v(u(c))+6)) = b(O)
n:
	P = *I(p.Add(a, v(u(l0))+20))
	h = P | 2
	goto l
}
func Fn44214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, h, j, A, e, C, D, E, F, G, J, k, l, K, L i
	var n, N, O, o, P, Q, R, d, q, r, s, S, t, c, w, T i
	var U, V, W, X, Y, Z, aa, ab, x, ac, ad, ae, y, f, af, ag i
	var g i
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	if j == 0 {
		x = h
		goto c
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 2))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, b+28, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, b+8, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	K = *I(p.Add(a, v(u(b))+16))
	if l == K {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	o = L
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+l<<2)), 0, 4)))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 2))))
	if A&65535 == R {
		goto d
	}
	d = b + 28
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 364, 4)))
	if s == t {
		goto e
	}
	c = s + 1
i:
	*I(p.Add(a, v(u(d))+8)) = c
	if t == c {
		goto j
	}
	w = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>3)+T)), 0, 1))))
	if i(u(U)>>(uint(c&7)%32))&w != 0 {
		c = c + w
		goto i
	}
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = V + 1
e:
	goto f
b:
	m.G0 = b + 48
	return g & 1
c:
	ac = Fn25460(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto k
	}
	g = 0
	goto b
a:
	return 0
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	X = *I(p.Add(a, v(u(b))+40))
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-12)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0+Z)), 108, 4)))
	if u(W+X) < u(aa) {
		goto l
	}
	g = 1
	goto b
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	N = *I(p.Add(a, v(u(b))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if n == O {
		goto d
	}
	o = n
	goto h
l:
	ab = *I(p.Add(a, v(u(l0))+136))
	x = ab
	goto c
k:
	ae = *I(p.Add(a, v(u(l0))+136))
	y = l1 + 8152
m:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	if af != ae {
		y = f + 4
		goto m
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1238, 1))))
	g = ag ^ 1
	goto b
}
func Fn44221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, H, J, K, n, o, L, q, r, N, O, P, Q, R i
	var S, T, U, V, d, W, X, f, s, t, h, w, k, l, Y, x i
	var y, z, Z, aa, e, ab, A, C, g, D, E i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if u(F) < 64 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	J = Fn14704(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return J
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 356, 4)))
	if o == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	q = -1
	r = L + o + q
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 360, 4)))
	P = i(j(N) | j(q<<(uint(O)%32)))
	*B(p.Add(a, u(r))) = b(P)
d:
	if l1 == 0 {
		goto e
	}
	Q = *I(p.Add(a, v(u(l0))+288))
	y = Q
f:
	z = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	e = Fn14719(m, Z, aa, y, -1, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		g = z
		goto b
	}
	if e == 146 {
		goto g
	}
	A = 120
h:
	if e == 149 {
		goto i
	}
	C = A
j:
	g = C
b:
	return g
a:
	return 0
k:
	if d == 146 {
		goto l
	}
	D = 120
m:
	if d == 149 {
		goto n
	}
	E = D
o:
	return E
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	T = *I(p.Add(a, v(u(l0))+288))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	d = Fn14724(m, R, S, T, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		g = d
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+200))
	if X != 4 {
		g = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if f == l0+304 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(l0))+288)) = s
	t = *I(p.Add(a, v(u(f))+4))
	if t == 0 {
		goto p
	}
	h = t
q:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w != 0 {
		h = w
		goto q
	}
	x = h
r:
	*I(p.Add(a, v(u(l0))+316)) = x
	y = s
	goto f
p:
	k = f
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != Y {
		k = l
		goto s
	}
	x = l
	goto r
g:
	A = e
	goto h
i:
	C = e
	goto j
l:
	D = d
	goto m
n:
	E = d
	goto o
}
func Fn44273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, f, C, D, E, g, h, j, F, k, l, G, n, K, L i
	var N, o, q, O, P, Q, R, S, c, r, T, U, V, W, s, X i
	var Y, Z, aa, ab, t, ac, ad, ae, af, ag, w, d, ah, ai, e, aj i
	var ak, x, al, am, an, y i
	_, _ = Z, ae
	z = Fn44214(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 344, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, v(u(f))+168))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 2))))
	h = 3
	j = D + i(u(g)>>(uint(h)%32))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	k = -2
	l = 7
	G = F & base.I32_rotl(k, g&l)
	*B(p.Add(a, u(j))) = b(G)
	n = *I(p.Add(a, v(u(l0))+136))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 340, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = *I(p.Add(a, v(u(n))+168))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 104, 2))))
	q = L + i(u(o)>>(uint(h)%32))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	P = O & base.I32_rotl(k, o&l)
	*B(p.Add(a, u(q))) = b(P)
	Q = *I(p.Add(a, v(u(l0))+136))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn14731(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(r)
	*I(p.Add(a, v(u(c))+168)) = r
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 320, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if W != 14 {
		w = c
		goto c
	}
	s = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 260, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, s, 26)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+136))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 260, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, t, 37)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+136))
	w = ag
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = 0
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 528, 4)))
	e = m.T0[ai].(func(*base.Module, i) i)(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	ak = *I(p.Add(a, v(u(l0))+136))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 48, 4)))
	m.T0[am].(func(*base.Module, i, i, i))(m, x, e, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 0
	if l2 != 0 {
		goto e
	}
	y = e
f:
	return y
a:
	return 0
e:
	y = l2
	goto f
}
func Fn44827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o, q, r, s, t, w i
	var b, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn44826(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, u(l1)))
	c = Fn44826(m, h, j)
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
	r = Fn44826(m, o, q)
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
	G = Fn44826(m, E, F)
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
	O = Fn44826(m, L, N)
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
	U = Fn44826(m, S, T)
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
	A = Fn44826(m, z, b)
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
func Fn44836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, b, r, s, d, e, t, w, x, y, h, z, f, l, n i
	var g, A, C, D, o, E, F, G, H, K, L, N, O, P, Q, R i
	var T, U j
	q = m.G0
	c = q - 16
	m.G0 = c
	b = Fn9646(m, c+4, 9359917)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	d = l2
e:
	e = d + 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+1+t)), 0, 1))))
	if w&8 != 0 {
		d = e
		goto e
	}
	x = Fn65734(m, b, l1+e+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = x + e
	z = *I(p.Add(a, k[18]))
	f = h + l1 + -1
	l = h + -2
f:
	n = 1
	g = l + n
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1+A)), 0, 1))))
	if C&8 != 0 {
		f = f + n
		l = g
		goto f
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if D < 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
	T = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = T
	o = 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4))) = E
c:
	m.G0 = c + 16
	return
a:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
	P = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < P {
		goto c
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
	goto c
b:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
g:
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, l0, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn45279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, E, F, G, H, b, J, n, K, o, c, g, e, q, r, s i
	var h, L, N, O, P, j, t, Q, w, R, S, T, k i
	var x f
	var y, z, A, B, C, D d
	l = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		k = l
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = b
	if 19 <= u(b) {
		goto d
	}
	n = 2
e:
	K = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = n
	return 1
b:
	return k
a:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(g^-1) < u(b) {
		goto c
	}
	e = g + b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(e) <= u(q) {
		j = c
		goto g
	}
	x = base.F32_convert_i32_u(q)
	y = base.F64_promote_f32(base.F32_add(x, x))
	z = d(4.294967295e+09)
	if base.F64_lt(y, z) != 0 {
		goto h
	}
	A = z
i:
	r = base.I32_trunc_sat_f64_u(A)
	if u(r) < u(e) {
		goto j
	}
	s = r
k:
	h = (s + 7) & -8
	if h == 0 {
		goto c
	}
	L = Fn28751(m, c, h, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	B = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_u(h), f(0.5)))
	C = d(4096)
	if base.F64_gt(B, C) != 0 {
		goto l
	}
	D = C
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 2324, 4))) = (base.I32_trunc_sat_f64_u(D) + 7) & -8
	O = *I(p.Add(a, u(l3)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	j = P
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = e
	t = *I(p.Add(a, u(j)))
	if t != 0 {
		goto n
	}
c:
	Q = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 4
	return 1
d:
	J = *I(p.Add(a, v(u(l0))+32))
	if u(b) <= u(J) {
		goto f
	}
	n = 7
	goto e
n:
	w = t + g
	R = Fn43987(m, l0, w, l4, l5)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		k = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
	T = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = T
	k = 0
	goto b
h:
	A = y
	goto i
j:
	s = e
	goto k
l:
	D = B
	goto m
}
func Fn45779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, k, l, n, o, q, r, s, t, w, c, x i
	var y, z, A, C, D, E, F, G, J, K i
	var L j
	_, _, _, _ = k, q, E, G
	d = m.G0
	b = d - 192
	m.G0 = b
	Fn43630(m, b+12, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 1))))
	if f != 1 {
		goto d
	}
	g = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 2))) = h(g)
	k = Fn7950(m, l0+52, 409136, 28)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	s = i(*S(p.Add(a, v(u(b))+183)))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, v(u(b))+172))
	w = *I(p.Add(a, v(u(b))+180))
	Fn9018(m, t, w&2147483647)
	a = m.M
e:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(b))+24)) = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24+x)), 0, 4))) = y
	*I(p.Add(a, v(u(b))+36)) = 9686584
	z = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(b))+32)) = z
	A = i(*S(p.Add(a, v(u(b))+79)))
	if -1 < A {
		goto f
	}
	C = *I(p.Add(a, v(u(b))+68))
	D = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, C, D&2147483647)
	a = m.M
f:
	*I(p.Add(a, v(u(b))+36)) = 9686480
	E = Fn8423(m, b+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn8075(m, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn43557(m, b+12)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 192
		return
	}
a:
	return
b:
	o = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn43636(m, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
d:
	Fn45780(m, l0, l1, b+12, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn45991(m *base.Module, l0 int32) int64 {
	a := m.M
	var w, c, x, y, l, g, d, k, z, A, C, D, E, F, e, G i
	var f, K, n, L, o, N, O, P, Q, R, q, r, T, U, s, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, t, ai j
	_, _, _, _, _ = K, P, Y, ab, ae
	w = m.G0
	c = w - 3088
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+y*1200)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if k == 0 {
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	C = z & (A ^ -1)
	*B(p.Add(a, u(k))) = b(C)
	D = *I(p.Add(a, u(g)))
	e = D
c:
	G = *I(p.Add(a, v(u(l0))+32))
	f = i(*S(p.Add(a, v(u(l0))+43)))
	K = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	n = l0 + 32
f:
	L = *I(p.Add(a, v(u(l0))+36))
	if f < 0 {
		goto g
	}
	o = f
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, e, n, o, 15060140)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3084, 4))) = 1
	R = 0
	*H(p.Add(a, v(u(c))+8)) = h(R)
	*J(p.Add(a, u(c))) = 4294967296
	q = 0
	r = 1
	T = Fn45975(m, c, l, q, r, r, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		t = 0
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	ah = m.T0[W].(func(*base.Module, i) j)(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	t = ah
i:
	Y = Fn45976(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	ae = Fn45976(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto j
	}
	m.G0 = c + 3088
	return t
d:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if E != 1 {
		e = d
		goto c
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(F)
	e = d
	goto c
e:
	n = G
	goto f
g:
	o = L
	goto h
a:
	return 0
b:
	aa = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = Fn45976(m, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		{
			m.ExcTag = u(aa)
			m.ExcVals[0] = v(ai)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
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
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, Q, c, R, T, t, U, V, w, W, X, Y, Z, d, aa, x i
	var y, ab, z, ac, h, n, o, A, C, ad, ae, af, ag, f, D, ah i
	var E, ai, aj, ak, j, F, al, am, an, e, ao, G, H, ap, J, aq i
	var l, q, r, K, L, ar, as, at, au, g, N, av, O, aw, ax, ay i
	var P i
	_, _ = ae, as
	s = 0
	Q = m.G0
	c = Q - 848
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if T < s {
		goto f
	}
	t = l0
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if V < 0 {
		goto h
	}
	w = l1
i:
	W = Fn26991(m, c+192, 512, t, w, 954014, 0, c+191)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn52202(m, c+192, c+40, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto j
	}
	d = c + 720
	aa = m.G1
	x = aa + 496
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ab)
	z = y + -120
	if 89 < u(z) {
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 11141184, 4)))
	h = d
	n = ac
	o = 127
l:
	if o == 0 {
		goto m
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(A)
	C = 1
	if A != 0 {
		h = h + C
		n = n + C
		o = o + -1
		goto l
	}
b:
	af = i(*B(p.Add(a, u(d))))
	if af == 0 {
		goto n
	}
	ag = Fn9471(m, d, 276951)
	a = m.M
	if ag != 0 {
		goto c
	}
n:
	f = 0
o:
	D = d + f
	if 127 == f {
		goto p
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ah)
	E = f + 1
	if E != 14 {
		f = E
		goto o
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	aj = *I(p.Add(a, u(x)))
	*I(p.Add(a, v(u(c))+4)) = aj
	*I(p.Add(a, u(c))) = c + 192
	Fn52178(m, 1017, 0, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	P = 1
r:
	m.G0 = c + 848
	return P
f:
	t = R
	goto g
h:
	w = U
	goto i
a:
	return 0
j:
	j = c + 192
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W+j+-3)), 0, 1))) = b(F)
	al = Fn9478(m, j)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(j+al)), 0, 4))) = 4806989
	am = Fn52202(m, j, c+40, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		P = s
		goto r
	}
	e = c + 720
	ao = m.G1
	G = ao + 496
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ap)
	J = H + -120
	if 89 < u(J) {
		goto s
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 11141184, 4)))
	l = e
	q = aq
	r = 127
t:
	if r == 0 {
		goto u
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(K)
	L = 1
	if K != 0 {
		l = l + L
		q = q + L
		r = r + -1
		goto t
	}
d:
	at = i(*B(p.Add(a, u(e))))
	if at == 0 {
		goto v
	}
	au = Fn9471(m, e, 276951)
	a = m.M
	if au != 0 {
		goto e
	}
v:
	g = 0
w:
	N = e + g
	if 127 == g {
		goto x
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[19]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(av)
	O = g + 1
	if O != 14 {
		g = O
		goto w
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	ax = *I(p.Add(a, u(G)))
	*I(p.Add(a, v(u(c))+20)) = ax
	*I(p.Add(a, v(u(c))+16)) = c + 192
	Fn52178(m, 1017, 0, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto q
k:
	ae = Fn9475(m, y, d, 128)
	a = m.M
	goto b
m:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ad)
	goto b
p:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ai)
	goto c
s:
	as = Fn9475(m, H, e, 128)
	a = m.M
	goto d
u:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ar)
	goto d
x:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aw)
	goto e
}
func Fn46843(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, b, r, s, t, w, x, y, z, A, B, C, D, E, F i
	var G, H, J, K, L, N, O, P, Q, R, S, T, U, V, W, X i
	var c, h, Y, Z, aa, ab, j, ac, ad, d, e, k, f, g, ae, af i
	var ag, l, ah, n, ai, aj i
	_, _, _, _, _, _, _, _, _, _, _ = r, w, z, C, F, J, N, Q, T, W, ai
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	b = l0 + 4
	r = Fn47076(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = Fn47077(m, t, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = Fn47078(m, y, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = Fn47079(m, B, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = Fn47080(m, E, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	J = Fn47081(m, H, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l0)))
	N = Fn47082(m, L, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = Fn47083(m, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = Fn47084(m, S, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = Fn47085(m, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA32(m, u(l0), 44, 48)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 184, 188))) = h
	if h != c+136 {
		goto c
	}
	Y = *I(p.Add(a, v(u(c))+132))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(Y), 9088, 9092)))
	if Z != 0 {
		j = c
		goto d
	}
	Fn47086(m, c+52)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l0)))
	j = ab
d:
	Fn47086(m, j+92)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA32(m, u(d), 4, 8)))
	if e == k {
		n = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	if g == 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA32(m, u(ae), 8, 12)))
	m.T0[af].(func(*base.Module, i))(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
g:
	l = f + 4
	if l != k {
		f = l
		goto f
	}
	ah = *I(p.Add(a, u(d)))
	n = ah
e:
	*I(p.Add(a, v(u(d))+4)) = n
c:
	ai = Fn47087(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	return l0
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn47858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, e, A, B, f, C, D, E i
	var F, G, c, H, J, K, g, h, L, N, O, P, l, Q, R, n i
	var S, T, U, V, W, X, Y, Z, o, aa, ab, ac, ad, d i
	var ae j
	_, _ = Y, ac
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
	Fn47859(m, t, l0, l1)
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
	Fn51272(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn51702(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	*I(p.Add(a, v(u(l0))+v(k[20]))) = b
	L = Fn47146(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		o = 1
		goto f
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	l = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	n = m.T0[R].(func(*base.Module, i) i)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	o = V
f:
	aa = *I(p.Add(a, v(u(l0))+v(k[20])))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[20]))) = ab
	ac = Fn47150(m, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = Fn47150(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, e, A, B, f, C, D, E i
	var F, G, c, H, J, K, L, g, h, N, O, P, Q, l, R, S i
	var n, T, U, V, W, X, Y, Z, aa, o, ab, ac, ad, ae, d i
	var af j
	_, _ = Z, ad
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
	Fn47882(m, t, l0, l1)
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
	J = Fn48388(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, c, J+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
	*I(p.Add(a, v(u(l0))+v(k[20]))) = b
	N = Fn47146(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		o = 1
		goto f
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	l = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	n = m.T0[S].(func(*base.Module, i) i)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	o = W
f:
	ab = *I(p.Add(a, v(u(l0))+v(k[20])))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[20]))) = ac
	ad = Fn47150(m, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	Y = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn47150(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn48583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, b, f, g, h, k, l, c, n, o, q, r, s, e, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H, K, L, N j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	*J(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 11027784
	b = l0 + 28
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if f < 0 {
		goto b
	}
	G = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = G
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l6
	c = l0 + 44
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if n < 0 {
		goto d
	}
	H = *J(p.Add(a, u(l7)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = H
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l8
	e = l0 + 60
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l9)), 11, 1))))
	if t < 0 {
		goto f
	}
	K = *J(p.Add(a, u(l9)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = K
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l9+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = w
	return l0
b:
	h = *I(p.Add(a, u(l5)))
	k = *I(p.Add(a, v(u(l5))+4))
	Fn16351(m, b, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
g:
	return 0
h:
	return l0
a:
	D = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < E {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, F)
	a = m.M
i:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto g
d:
	q = *I(p.Add(a, u(l7)))
	r = *I(p.Add(a, v(u(l7))+4))
	Fn16351(m, c, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	x = *I(p.Add(a, u(l9)))
	y = *I(p.Add(a, v(u(l9))+4))
	Fn16351(m, e, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, C)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn50236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, s, t, w, x, y, c, k, z, A, C, D, E, F, G, H i
	var f, o, K, L, N, O, q, P, Q, r, R, S, T, U, V, d i
	var l, W, X, Y, Z, aa, ab, ac, ad, g, h, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, e i
	var ao, ap, aq j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	ao = m.T0[t].(func(*base.Module, i) j)(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if k == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	C = z & (A ^ -1)
	*B(p.Add(a, u(k))) = b(C)
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	f = F
c:
	o = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, f, ao, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		e = o
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	r = q + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	ap = m.T0[S].(func(*base.Module, i) j)(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		goto f
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	Y = W & (X ^ -1)
	*B(p.Add(a, u(l))) = b(Y)
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	g = ab
d:
	h = 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, g, ap, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		e = h
		goto b
	}
	ai = Fn47990(m, l1, 2, l0+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		e = h
		goto b
	}
	ak = Fn47990(m, l1, 3, l0+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		e = h
		goto b
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	am = Fn47987(m, l1, 4, aq)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
b:
	return e
a:
	return 0
e:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if G != 1 {
		f = c
		goto c
	}
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(H)
	f = c
	goto c
f:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ac != 1 {
		g = d
		goto d
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(ad)
	g = d
	goto d
}
func Fn50473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, c, G, H, J, K, L, N i
	var O i
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = e
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-20)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = h
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-28)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = l
	n = Fn50474(m, l0+156)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 155, 1))))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+144))
		Fn9058(m, r)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(l0))+143)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+132))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(l0))+131)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(l0))+120))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(l0))+119)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(l0))+108))
		Fn9058(m, z)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(l0))+107)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(l0))+96))
		Fn9058(m, B)
		a = m.M
	}
	C = i(*S(p.Add(a, v(u(l0))+95)))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+84))
		Fn9058(m, D)
		a = m.M
	}
	E = i(*S(p.Add(a, v(u(l0))+83)))
	if -1 < E {
	} else {
		F = *I(p.Add(a, v(u(l0))+72))
		Fn9058(m, F)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
	H = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4))) = H
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+-20)), 0, 4)))
	L = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+K)), 0, 4))) = L
	N = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, O)
		a = m.M
	}
	return l0
}
func Fn52104(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, t, w, ab, x, y, z, A, C, D, E, ac, e, k, F, G i
	var c, ad, ae, af, l, n, ag, H, ah, ai, K, L, N, O, P, f i
	var Q, R, b, o, g, aj, ak, q, S, T, d, al, am, an, r, s i
	var ao, U, ap, aq, V, h, W, ar, X, as i
	var at, Y, Z, au, av j
	_, _ = af, an
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = aa + -1
	*I(p.Add(a, v(u(l1))+28)) = t
	if t != 0 {
		goto a
	}
	w = 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if ab&w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if x == 0 {
		z = w
		goto g
	}
	y = x + -1
	*I(p.Add(a, v(u(l1))+52)) = y
	z = base.B2i32(y == 0)
g:
	A = 0
	if l2 == A {
		e = A
		goto b
	}
	C = 0
	if z == C {
		e = C
		goto b
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if v(base.I64_extend_i32_u(D)) <= v(at) {
		e = 0
		goto b
	}
	E = 1
	ac = *I(p.Add(a, v(u(l1))+48))
	if ac != E {
		goto h
	}
	*I(p.Add(a, v(u(l0))+68)) = D + -1
h:
	*I(p.Add(a, v(u(l1))+48)) = 2
	e = E
b:
	if e != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if k == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 60, 4)))
	c = F
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if ae != G {
		goto j
	}
	af = Fn9517(m, c)
	a = m.M
	l = *I(p.Add(a, v(u(c))+52))
	if l != c {
		goto k
	}
	H = 0
l:
	*I(p.Add(a, v(u(l0))+152)) = H
m:
	*I(p.Add(a, v(u(c))+52)) = 0
	ah = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = ah + 1
j:
	if c != k {
		c = ad
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4))) = l1
	ai = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l1))+44)) = ai | 128
d:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = Y
	Z = Y + 1
	*J(p.Add(a, v(u(l0))+32)) = Z
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if b == 0 {
		goto a
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	av = *J(p.Add(a, v(u(l0))+24))
	if v(Z-au) <= v(av) {
		goto a
	}
	o = *I(p.Add(a, u(b)))
	if o != b {
		goto n
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
e:
	*I(p.Add(a, u(b))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if q == 0 {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 60, 4)))
	d = S
p:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if am != T {
		goto q
	}
	an = Fn9517(m, d)
	a = m.M
	r = *I(p.Add(a, v(u(d))+52))
	if r != d {
		goto r
	}
	U = 0
s:
	*I(p.Add(a, v(u(l0))+152)) = U
t:
	*I(p.Add(a, v(u(d))+52)) = 0
	ap = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = ap + 1
q:
	if d != q {
		d = al
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = b
	aq = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+44)) = aq | 128
u:
	ar = *I(p.Add(a, v(u(b))+48))
	if ar == 1 {
		goto a
	}
	X = 1
	*I(p.Add(a, v(u(b))+48)) = X
	as = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = as + X
a:
	return
c:
	K = 104
	L = l0 + K
	N = 108
	O = l0 + N
	if e != 0 {
		goto v
	}
	P = K
w:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 4)))
	if f == 0 {
		goto x
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l1))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = l1
	*I(p.Add(a, u(f))) = l1
	*I(p.Add(a, v(u(l1))+4)) = f
	if base.B2i32(l2 != 0) == 0 {
		goto f
	}
	if e != 0 {
		goto y
	}
	R = L
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = l1
	goto d
k:
	n = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4))) = n
	ag = *I(p.Add(a, v(u(l0))+152))
	if ag != c {
		goto m
	}
	H = n + -52
	goto l
f:
	goto d
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = l1
	*I(p.Add(a, u(l1))) = l1
	*I(p.Add(a, v(u(l1))+4)) = l1
	goto f
v:
	P = N
	goto w
y:
	R = O
	goto z
n:
	g = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = g
	aj = *I(p.Add(a, v(u(l0))+104))
	if aj != b {
		goto A
	}
	*I(p.Add(a, v(u(l0))+104)) = g
A:
	ak = *I(p.Add(a, v(u(l0))+108))
	if ak != b {
		goto e
	}
	*I(p.Add(a, v(u(l0))+108)) = g
	goto e
o:
	V = 104
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 0, 4)))
	if h == 0 {
		goto B
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = b
	*I(p.Add(a, u(h))) = b
	*I(p.Add(a, v(u(b))+4)) = h
C:
	goto u
r:
	s = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4))) = s
	ao = *I(p.Add(a, v(u(l0))+152))
	if ao != d {
		goto t
	}
	U = s + -52
	goto s
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 0, 4))) = b
	*I(p.Add(a, u(b))) = b
	*I(p.Add(a, v(u(b))+4)) = b
	goto C
}
func Fn52213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, g, e, w, b, l, h, n, x, y, z, o, q, A, c, d i
	var E, F, G, H, r, J, B, K, s, C, t, j, f i
	D = m.G0
	g = D - 16
	m.G0 = g
	e = (l0 + 7) & -8
	w = *I(p.Add(a, base.MemoryEA32(m, 0, 18400688, 18400692)))
	if w != 0 {
		goto d
	}
	y = 18400688
	z = 0
e:
	o = e + 16
	q = *I(p.Add(a, k[21]))
	if u(q) < u(o) {
		goto f
	}
	A = q
g:
	if u(z) < u(q) {
		goto h
	}
	c = o
i:
	d = Fn9055(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if d != 0 {
		goto j
	}
	F = m.G1
	G = m.G4
	H = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(F+496), 0, 4))) = H
	r = 0
	if l1&24 == r {
		f = r
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4))) = c
	Fn52178(m, 5, 1024, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	f = r
a:
	m.G0 = g + 16
	return f
c:
	*I(p.Add(a, base.MemoryEA32(m, u(t), 4, 8))) = s - e
	j = t + (C - s)
	if l1&32 == 0 {
		f = j
		goto a
	}
	if e == 0 {
		f = j
		goto a
	}
	base.MemoryFill(m, j, i(0), e)
	f = j
	goto a
k:
	K = *I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12)))
	s = h
	C = K
	t = b
	goto c
d:
	b = w
	l = 0
l:
	h = *I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8)))
	if u(e) <= u(h) {
		goto k
	}
	if u(l) < u(h) {
		goto m
	}
	n = l
n:
	x = *I(p.Add(a, u(b)))
	if x != 0 {
		b = x
		l = n
		goto l
	}
	y = b
	z = n << 2
	goto e
m:
	n = h
	goto n
j:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 8, 12))) = c
	B = c + -16
	*I(p.Add(a, v(u(d))+4)) = B
	*I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4))) = d
	s = B
	C = c
	t = d
	goto c
f:
	A = o
	goto g
h:
	c = A
	goto i
b:
	return 0
}
func Fn52447(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, n, d, o, f, e, q, r, s, t, w, x, y, z, A i
	var B, C, D, E, g, F, G, H, J, K, h, c i
	var L, N j
	_, _, _ = w, A, H
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	d = m.T0[n].(func(*base.Module, i, i, i) i)(m, 18402752, 509387, 499)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18402788, 4)))
	if f == 18402792 {
		goto e
	}
	e = Fn9012(m, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
	h = 18402752
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	*I(p.Add(a, u(e))) = f
	*I(p.Add(a, u(l0))) = e
	c = 0
c:
	return c
e:
	g = 1
	if d != 0 {
		c = g
		goto c
	}
	F = *I(p.Add(a, k[22]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, 18402752, 512737, 71)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	c = g
	goto c
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	if z == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
f:
	r = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d != 0 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, 18402752, 512737, 71)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b
	A = Fn9042(m, i(N))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn52473(m, 376549)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 1
	goto c
d:
	return 0
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = 0
	goto h
}
func Fn52588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, c, A, C, g, h, s, D, k, E, d, o, q, t, F i
	var G, l, w, K, L, N, n, r, O, P, Q, R, x, S, f i
	var T, U, V, y, W j
	_ = Q
	z = m.G0
	e = z - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l1
	c = Fn52576(m, l0, e+12, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11144848
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))))
	if C != 1 {
		goto e
	}
	g = 0
	*B(p.Add(a, v(u(e))+11)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = g
	*J(p.Add(a, v(u(c))+92)) = 0
	*I(p.Add(a, v(u(e))+4)) = g
	h = *I(p.Add(a, v(u(c))+12))
	s = *I(p.Add(a, v(u(c))+8))
	if u(h) < u(s) {
		goto c
	}
	T = *J(p.Add(a, v(u(c))+24))
	if v(T-base.I64_extend_i32_s(h-s)) < 2 {
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	*I(p.Add(a, v(u(c))+12)) = h + 2
	k = 0
	E = *I(p.Add(a, v(u(c))+32))
	if E != 0 {
		f = k
		goto a
	}
	if D&65535 == 1 {
		goto f
	}
	*I(p.Add(a, v(u(c))+32)) = 779012
	f = k
a:
	*B(p.Add(a, v(u(c))+82)) = b(f)
e:
	m.G0 = e + 16
	return c
b:
	return 0
c:
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = g
	goto a
f:
	*I(p.Add(a, v(u(c))+92)) = 1
	d = c + 8
	o = e + 11
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, u(d)))
	if u(q) < u(t) {
		goto g
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if U != base.I64_extend_i32_s(q-t) {
		goto h
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
d:
	N = *I(p.Add(a, v(u(c))+32))
	if N != 0 {
		f = k
		goto a
	}
	n = i(*B(p.Add(a, v(u(e))+11)))
	r = Fn52206(m, n+1, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+96)) = r
	if r != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+32)) = 19271
	f = k
	goto a
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(F)
	G = *I(p.Add(a, v(u(d))+4))
	l = G + 1
	*I(p.Add(a, v(u(d))+4)) = l
	V = *J(p.Add(a, v(u(d))+16))
	w = *I(p.Add(a, u(d)))
	if u(l) < u(w) {
		goto j
	}
	y = V - base.I64_extend_i32_s(l-w)
k:
	W = j(*B(p.Add(a, u(o))))
	if !(v(W) <= v(y)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = l
	K = *I(p.Add(a, v(u(d))+4))
	L = i(*B(p.Add(a, u(o))))
	*I(p.Add(a, v(u(d))+4)) = K + L
	goto d
j:
	y = 0
	goto k
i:
	P = *I(p.Add(a, v(u(e))+4))
	Q = Fn9466(m, r, P, n)
	a = m.M
	R = *I(p.Add(a, v(u(c))+96))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+n)), 0, 1))) = b(x)
	*I(p.Add(a, v(u(c))+100)) = n
	S = *I(p.Add(a, v(u(c))+32))
	f = base.B2i32(S == x)
	goto a
}
func Fn53045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, d, w, x, y, k, z, g, A, l, n, h, C, e, D i
	var o, E, F, G, q, H, J, K, L, N, O, P i
	var f, r, s, Q j
	_ = A
	t = m.G0
	c = t - 144
	m.G0 = c
	d = Fn52812(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn52818(m, d, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 239, 1))))
	if y != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if k == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6321, 1))))
	if z != 0 {
		goto c
	}
e:
	g = 0
	*B(p.Add(a, v(u(d))+239)) = b(g)
	*I(p.Add(a, v(u(d))+240)) = g
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(18426988), 4))), base.Ui32(i(1))))
c:
	l = c + 129
	n = 0
	f = base.I64_extend_i32_u(l2)
f:
	h = l + -1
	r = 36
	s = base.I64_div_u_s(f, r)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(f-s*r))), 14720596, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(C)
	e = n + 1
	if 35 < v(f) {
		l = h
		n = e
		f = s
		goto f
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, c, h, e)
g:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(D)
	o = Fn58786(m, d, c, c+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if o != 10 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	if F == 0 {
		goto d
	}
	Fn54810(m, d, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	q = 0
	H = Fn52799(m, o, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn52819(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	m.G0 = c + 144
	return H
a:
	return 0
b:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(Q)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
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
}
func Fn53046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, d, x, y, z, k, A, g, C, l, n, h, D, e, E i
	var o, F, q, G, r, H, J, K, L, N, O, P i
	var f, s, t, Q j
	_ = C
	w = m.G0
	c = w - 144
	m.G0 = c
	d = Fn52812(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn52818(m, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 239, 1))))
	if z != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if k == 0 {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6321, 1))))
	if A != 0 {
		goto c
	}
e:
	g = 0
	*B(p.Add(a, v(u(d))+239)) = b(g)
	*I(p.Add(a, v(u(d))+240)) = g
	C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(18426988), 4))), base.Ui32(i(1))))
c:
	l = c + 129
	n = 0
	f = base.I64_extend_i32_u(l2)
f:
	h = l + -1
	s = 36
	t = base.I64_div_u_s(f, s)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(f-t*s))), 14720596, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(D)
	e = n + 1
	if 35 < v(f) {
		l = h
		n = e
		f = t
		goto f
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, c, h, e)
g:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(E)
	o = Fn58787(m, d, c, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if o != 10 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	if q == 0 {
		goto d
	}
	Fn54755(m, q, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	r = 0
	H = Fn52799(m, o, r, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn52819(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	m.G0 = c + 144
	return H
a:
	return 0
b:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(Q)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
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
}
func Fn53558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, q, c, d, B, g, r, s, t, w, e, C, D, h i
	var f, x, y, E, z, A, k, l, F, G i
	var H, K, L, N, O, P j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(b) {
		goto c
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
	o = 16
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = K
	q = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = L
	l = b + 24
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
	Fn53559(m)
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
	B = base.I32_div_s(d, i(24))
	g = B + 1
	if 178956971 <= u(g) {
		goto e
	}
	r = n - c
	s = base.I32_div_s(r, i(24))
	t = s << 1
	if u(g) < u(t) {
		goto f
	}
	w = g
g:
	if u(s) < 89478485 {
		goto h
	}
	e = 178956970
i:
	if e != 0 {
		goto j
	}
	h = 0
k:
	f = h + d
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = N
	x = 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 8))) = O
	y = 8
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 8))) = P
	E = base.I32_div_s(d, i(-24))
	z = f + E*24
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, z, c, d)
l:
	A = 24
	*I(p.Add(a, v(u(l0))+8)) = h + e*A
	k = f + A
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = z
	if c == 0 {
		l = k
		goto b
	}
	Fn9018(m, c, r)
	a = m.M
	l = k
	goto b
j:
	if 178956971 <= u(e) {
		goto d
	}
	C = Fn9012(m, e*24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
	goto k
f:
	w = t
	goto g
h:
	e = w
	goto i
a:
	return
}
func Fn53588(m *base.Module, l0 int32) {
	a := m.M
	var t, c, w, g, x, b, h, y, l, z, n, A, B, o, d, e i
	var q, r, C, f, s, D, E, F, G, H, K, L, N, O i
	var P j
	_ = N
	t = m.G0
	c = t - 16
	m.G0 = c
	Fn53366(m, l0, 855)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if g == x {
		goto b
	}
	b = g
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(28), 4)))))
	if y != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(c))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4)))
	n = *I(p.Add(a, v(u(l))+76))
	if z-n != 96 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if A != 0 {
		goto f
	}
	Fn53393(m, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+48))
	if b+8 != o {
		goto g
	}
	q = b
h:
	r = b + (q - b)
	*I(p.Add(a, v(u(l0))+48)) = r
	f = b
	s = r
i:
	if f != s {
		b = f
		goto c
	}
b:
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(F))
	G = base.AtomicLoad32_8u(m, l0, i(116))
	if G != 1 {
		goto j
	}
	H = 0
	base.AtomicStore32_8(m, l0, i(116), H)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = O + 1
j:
	m.G0 = c + 16
	return
a:
	return
f:
	Fn58989(m, 1085124, 512239, 861)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1076812, 512239, 860)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *I(p.Add(a, v(u(l0))+48))
	f = b + 8
	s = C
	goto i
g:
	d = b
k:
	e = d + 8
	P = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = P
	if d+16 != o {
		d = e
		goto k
	}
	q = e
	goto h
}
func Fn53672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, c, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, f, H, K, L, N, e i
	var O, P j
	_, _ = x, F
	d = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d)
	if l1 == d {
		e = d
		goto b
	}
	if u(l2) < 1024 {
		e = d
		goto b
	}
	h = base.AtomicLoad32_8u(m, l1, i(20))
	if h != 0 {
		e = d
		goto b
	}
	l = Fn53670(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	o = 1
	*B(p.Add(a, u(l3))) = b(o)
	e = d
b:
	m.G0 = c + 32
	return e
c:
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(q))
	r = base.AtomicLoad32_8u(m, l0, i(8844))
	if r != 1 {
		goto d
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(8844), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8820, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = y + 1
d:
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(z))
	A = base.AtomicLoad32_8u(m, l0, i(60))
	if A != 1 {
		goto e
	}
	C = 0
	base.AtomicStore32_8(m, l0, i(60), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = G + 1
e:
	f = Fn9143(m)
	a = m.M
	if f != 0 {
		goto f
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 469
	*I(p.Add(a, v(u(c))+24)) = 504031
	O = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = O
	Fn52839(m, l0+32, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = 470
	*I(p.Add(a, v(u(c))+16)) = 504031
	P = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = P
	Fn52839(m, l0+8816, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn53671(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		e = 1
		goto b
	}
a:
	return 0
f:
	H = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(H+28)), 0, 4))) = f
	goto g
}
func Fn53695(m *base.Module) int64 {
	a := m.M
	var z, c, A, f, B, b, C, l, n, o, D, d, q, r, E, s i
	var F, G, H, K, L, N, O, t, P i
	var w, g, x, Q, R, e, h, y j
	_ = N
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if A != 0 {
		goto b
	}
	y = 0
c:
	m.G0 = c + 16
	return y
b:
	w = 0
	g = w
	x = w
	f = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 443
	*I(p.Add(a, v(u(c))+8)) = 513838
	Q = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = Q
	B = *I(p.Add(a, k[24]))
	b = B + f*9120
	Fn52839(m, b+8816, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8868, 4)))
	if l != 0 {
		o = l
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8876, 4)))
	if n == 0 {
		goto f
	}
	o = n
e:
	D = *I(p.Add(a, k[25]))
	d = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(q+51200015) < 399999 {
		goto h
	}
	if q != D {
		goto i
	}
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if r != 0 {
		d = r
		goto g
	}
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8872, 4)))
	e = x
	s = E
j:
	*I(p.Add(a, v(u(b))+v(k[26]))) = s
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(8816), 4))), u(F))
	G = base.AtomicLoad32_8u(m, b, i(8844))
	if G != 1 {
		goto k
	}
	H = 0
	base.AtomicStore32_8(m, b, i(8844), H)
	K = *I(p.Add(a, v(u(b))+v(k[27])))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = O + 1
k:
	if v(g+-1) < v(e) {
		goto l
	}
	h = e
m:
	t = f + 1
	P = *I(p.Add(a, k[28]))
	if u(t) < u(P) {
		g = h
		x = e
		f = t
		goto d
	}
	y = h
	goto c
a:
	return 0
i:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	e = R
	s = d
	goto j
l:
	h = g
	goto m
}
func Fn53892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, g, h, l, H, n, o, d, q, J, K, L, N, r, s i
	var t, c, j, k, w, O, x, y, e, z, P, Q, R, S, A, B i
	var C, D, f, E, F i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	b = G & 1023
	if u(b) <= u(l2) {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if g == 0 {
		goto h
	}
	if l2 == 0 {
		d = g
		goto i
	}
	h = g
	l = l2
j:
	H = Fn9478(m, h)
	a = m.M
	n = h + H + 1
	o = l + -1
	if o != 0 {
		h = n
		l = o
		goto j
	}
	d = n
i:
	if l1 == 0 {
		r = d
		goto c
	}
	if d == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, q, l1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	t = L
k:
	if t == 0 {
		F = l2
		goto l
	}
a:
	c = 0
m:
	if c == l2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if j == 0 {
		goto n
	}
	if c == 0 {
		e = j
		goto o
	}
	k = j
	w = c
p:
	O = Fn9478(m, k)
	a = m.M
	x = k + O + 1
	y = w + -1
	if y != 0 {
		k = x
		w = y
		goto p
	}
	e = x
o:
	if l1 == 0 {
		A = e
		goto e
	}
	if e == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i) i)(m, z, l1, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	C = R
q:
	if C == 0 {
		f = c
		goto f
	}
b:
	D = c + 1
	if D != b {
		c = D
		goto m
	}
	f = b
f:
	if u(f) < u(b) {
		goto r
	}
	E = b
s:
	F = E
l:
	return F
g:
	if b != 0 {
		goto a
	}
	f = 0
	goto f
c:
	if r != 0 {
		goto t
	}
	s = 0
u:
	t = s
	goto k
h:
	if l1 != 0 {
		goto a
	}
	r = 0
	goto c
d:
	return 0
t:
	s = -1
	goto u
e:
	if A != 0 {
		goto v
	}
	B = 0
w:
	C = B
	goto q
n:
	if l1 != 0 {
		goto b
	}
	A = 0
	goto e
v:
	B = -1
	goto w
r:
	E = f
	goto s
}
func Fn54187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, c, z, A, C, e, D, n, b, E, o, f, F, G, H, K i
	var L, N, q, g, h, O, P, Q, k, r, R, s, d, S, t, T i
	var l, w, V i
	var x, W j
	y = m.G0
	c = y - 16
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if z&64 == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+28))
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+36))
	e = Fn53405(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	n = 0
	b = Fn59055(m, n, 100, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	o = b + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	f = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	*I(p.Add(a, u(o))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	H = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(H))
d:
	if l2 == 0 {
		goto e
	}
	Fn53884(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = Fn54188(m, b, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	h = b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 308
	*I(p.Add(a, v(u(c))+8)) = 505635
	W = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = W
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		s = O
		d = h
		goto g
	}
	k = g
	r = h
h:
	Fn54318(m, l0, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = k
	d = r
g:
	if l2 != 0 {
		goto i
	}
	Fn53884(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	if d == 0 {
		goto j
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	l = t
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn59057(m, d, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto k
	}
b:
	m.G0 = c + 16
	return
c:
	q = 0
	if l2 != 0 {
		k = e
		r = q
		goto h
	}
	g = e
	h = q
	goto f
a:
	return
j:
	Fn9058(m, s)
	a = m.M
	goto b
}
func Fn54189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, c, z, A, C, e, D, n, b, E, o, f, F, G, H, K i
	var L, N, q, g, h, O, P, Q, k, r, R, s, d, S, t, T i
	var l, w, V i
	var x, W j
	y = m.G0
	c = y - 16
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if z&64 == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+28))
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+36))
	e = Fn53405(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	n = 0
	b = Fn59055(m, n, 100, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	o = b + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	f = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	*I(p.Add(a, u(o))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	H = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(H))
d:
	if l2 == 0 {
		goto e
	}
	Fn53884(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = Fn54190(m, b, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	h = b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 308
	*I(p.Add(a, v(u(c))+8)) = 505635
	W = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = W
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		s = O
		d = h
		goto g
	}
	k = g
	r = h
h:
	Fn54318(m, l0, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = k
	d = r
g:
	if l2 != 0 {
		goto i
	}
	Fn53884(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	if d == 0 {
		goto j
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	l = t
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn59057(m, d, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto k
	}
b:
	m.G0 = c + 16
	return
c:
	q = 0
	if l2 != 0 {
		k = e
		r = q
		goto h
	}
	g = e
	h = q
	goto f
a:
	return
j:
	Fn9058(m, s)
	a = m.M
	goto b
}
func Fn54337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, f, D, l, E, F, k, e, n, o, G, K, L, q, r i
	var N, O, P, Q, R, s, T, g, t, w, x, V, W, X, Y, Z i
	var y, aa, z, ab, A, ac, ad, ae i
	var c, af j
	_, _, _ = G, N, Q
	C = m.G0
	d = C - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	switch f + -1 {
	case 0:
		l = 35
		goto c
	case 1:
		goto d
	default:
	}
	Fn58989(m, 0, 507154, 375)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn54330(m, l0, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn57561(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 1
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8))) = c
	n = l1 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1120, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(l1))+1084)) = e
	*J(p.Add(a, v(u(l1))+1076)) = c
	o = l1 + 564
	*I(p.Add(a, v(u(l1))+548)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+560)), 0, 4))) = e
	*I(p.Add(a, u(n))) = o
	G = 556
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(556), 4)))))
	L = K + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(556), 4))), u(L))
	*J(p.Add(a, u(l1))) = c
	q = l1 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = c
	*I(p.Add(a, v(u(l1))+540)) = e
	*J(p.Add(a, v(u(l1))+532)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 4))) = e
	r = l1 + 20
	*I(p.Add(a, v(u(l1))+4)) = r
	*I(p.Add(a, u(q))) = r
	N = 12
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4)))))
	P = O + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), u(P))
	*J(p.Add(a, v(u(l1))+1104)) = 12231
	*J(p.Add(a, v(u(l1))+1096)) = c
	*H(p.Add(a, v(u(l1))+1088)) = h(e)
	*B(p.Add(a, v(u(l1))+1090)) = b(e)
	*I(p.Add(a, v(u(l1))+1112)) = l1
	Fn57559(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 384
	*I(p.Add(a, v(u(d))+8)) = 507154
	af = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = af
	Q = Fn54335(m, l0, l, l1, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	t = 24
	w = 65280
	x = 8
	if g<<(uint(t)%32)|g&w<<(uint(x)%32)|(i(u(g)>>(uint(x)%32))&w|i(u(g)>>(uint(t)%32))) == -1 {
		goto b
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 48, 4)))
	if X&32768 != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	Z = *I(p.Add(a, v(u(l0))+8))
	switch (Y+-1)&Z + -99 {
	case 0, 2:
		goto e
	default:
	}
	ac = *I(p.Add(a, v(u(l0))+24))
	Fn57566(m, l1, ac, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(ae)
	*I(p.Add(a, v(u(l0))+88)) = f
	m.G0 = d + 16
	return
d:
	l = 36
	goto c
a:
	return
e:
	y = *I(p.Add(a, v(u(l0))+24))
	Fn57566(m, l1, s, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ab < 0 {
		goto f
	}
	A = 116
g:
	*I(p.Add(a, v(u(l0))+8)) = z + A
	goto b
f:
	A = 112
	goto g
}
func Fn54476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, D, b, n, E, o, d, q, r, s, t, F, e, f, G, c i
	var g, w, x, y, h, z, A, B, K, L, N, O, C, P, Q i
	var R j
	_ = L
	l = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 184, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if E < l {
		goto c
	}
	o = 101
d:
	d = n + o
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	r = 8
	s = q<<(uint(r)%32) | i(u(q)>>(uint(r)%32))
	t = s & 65535
	F = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = d & (F - e)
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if G <= -1 {
		goto e
	}
	c = t
a:
	if u(c) < u(e) {
		goto f
	}
	g = *I(p.Add(a, v(u(f))+34))
	w = 24
	x = 65280
	y = 8
	h = *I(p.Add(a, v(u(f))+4))
	z = 24
	A = 65280
	B = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = h<<(uint(z)%32) | h&A<<(uint(B)%32) | (i(u(h)>>(uint(B)%32))&A | i(u(h)>>(uint(z)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g<<(uint(w)%32) | g&x<<(uint(y)%32) | (i(u(g)>>(uint(y)%32))&x | i(u(g)>>(uint(w)%32)))
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+20)) = (e + -1) & d
	K = *I(p.Add(a, k[29]))
	L = Fn9386(m, K, 1557723, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 99
	goto d
e:
	if s&65535 == 0 {
		c = l
		goto a
	}
	c = (e + -1) & (d + t)
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = l3
	*I(p.Add(a, u(l5))) = l2
	if c != 0 {
		goto g
	}
	C = 0
h:
	*I(p.Add(a, v(u(l5))+8)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 768
	*I(p.Add(a, v(u(b))+40)) = 507366
	R = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = R
	P = Fn54485(m, l0, l1, l5, 34, b+8, l4)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 48
		return P
	}
b:
	return 0
g:
	C = f + c
	goto h
}
func Fn54680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, b, l, e, n, f, g, o, h, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, d, L, N, O i
	var P, Q, R, S i
	var T, V j
	_, _, _, _, _, _, _, _, _ = n, o, x, A, C, E, G, J, R
	k = m.G0
	c = k - 32
	m.G0 = c
	b = Fn53168(m, c+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	if e == 0 {
		goto e
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	if g == 0 {
		goto f
	}
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
f:
	h = Fn54682(m, c+4, b, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn8050(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if f == 0 {
		goto g
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if s == 1 {
		goto h
	}
g:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	G = Fn8048(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn8028(m, b+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+16))
	if d == 0 {
		goto d
	}
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if L != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	m.T0[O].(func(*base.Module, i))(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	R = Fn8033(m, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = c + 32
	return
b:
	z = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn53173(m, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8033(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn53174(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = Fn8048(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
}
func Fn54945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, b, l, e, n, f, g, o, h, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, d, L, N, O i
	var P, Q, R, S i
	var T, V j
	_, _, _, _, _, _, _, _, _ = n, o, x, A, C, E, G, J, R
	k = m.G0
	c = k - 32
	m.G0 = c
	b = Fn53168(m, c+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	if e == 0 {
		goto e
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	if g == 0 {
		goto f
	}
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
f:
	h = Fn54947(m, c+4, b, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn8050(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if f == 0 {
		goto g
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if s == 1 {
		goto h
	}
g:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	G = Fn8048(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn8028(m, b+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+16))
	if d == 0 {
		goto d
	}
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if L != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	m.T0[O].(func(*base.Module, i))(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	R = Fn8033(m, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = c + 32
	return
b:
	z = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn53173(m, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8033(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn53174(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = Fn8048(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
}
func Fn54951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, b, s, t, w, x, y, z, d, A, C, g, c, h, D i
	var E, F, G, l, H, n, o, K, q, L, N, O, e, P, Q, R i
	var S, T, V, W, X i
	var Y, Z j
	_, _ = T, Z
	f = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408732, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	Fn57679(m, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2983
	*I(p.Add(a, v(u(b))+8)) = 504076
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = Y
	x = *I(p.Add(a, k[30]))
	Fn52839(m, x, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	d = *I(p.Add(a, k[30]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if A == z {
		q = 1
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	g = 1
	c = C
	h = 0
c:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, u(l0))) = D + E
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, u(l1))) = F + G
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = l
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 1))))
	n = g & H
	o = h + 1
	K = *I(p.Add(a, v(u(d))+56))
	if u(o) < u(K) {
		g = n
		c = c + 48
		h = o
		goto c
	}
	q = n
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = 0
	L = *I(p.Add(a, v(u(d))+36))
	Z = Fn57690(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	e = *I(p.Add(a, k[30]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(O))
	P = base.AtomicLoad32_8u(m, e, i(28))
	if P != 1 {
		goto d
	}
	Q = 0
	base.AtomicStore32_8(m, e, i(28), Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = V + 1
d:
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18408828, 4)))
	Fn57688(m, W)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 16
		return q
	}
a:
	return 0
}
func Fn55626(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, l, d, e, n, o, q, r, s, t, w, x, y i
	var z, c, A, B, C, D, E, F, G, H i
	var K, L j
	_, _ = y, G
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 530
	*I(p.Add(a, v(u(b))+8)) = 504916
	K = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, l0+20, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch h + -2 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
		c = 0
	}
b:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(A))
	B = base.AtomicLoad32_8u(m, l0, i(48))
	if B != 1 {
		goto e
	}
	C = 0
	base.AtomicStore32_8(m, l0, i(48), C)
	D = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = H + 1
e:
	m.G0 = b + 16
	return c
a:
	return 0
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if u(e) <= u(d) {
		goto h
	}
	Fn58989(m, 1061959, 338043, 909)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto i
	}
	goto g
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = i(1) << (uint(l) % 32)
	goto b
h:
	c = i(1) << (uint(d-e) % 32)
	goto b
i:
	o = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(q))
	r = base.AtomicLoad32_8u(m, l0, i(48))
	if r != 1 {
		goto j
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(48), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = z + 1
j:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
k:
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
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, c, n, o, d, e, f, g, h, l, k, q, r, s, z i
	var A, C, D, t i
	var E, F, w, G, x, H j
	y = m.G0
	b = y - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	c = l1
	n = 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if o == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = 24
	f = 65280
	g = 8
	h = *I(p.Add(a, u(c)))
	l = h<<(uint(e)%32) | h&f<<(uint(g)%32) | (i(u(h)>>(uint(g)%32))&f | i(u(h)>>(uint(e)%32)))
	k = o
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(l) < u(q) {
		r = k
		goto e
	}
	if u(l) <= u(q) {
		goto f
	}
	r = k + 4
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s != 0 {
		k = s
		goto d
	}
a:
	t = n + 1
	if t != l2 {
		c = c + 8
		n = t
		goto c
	}
b:
	m.G0 = b + 16
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d<<(uint(e)%32) | d&f<<(uint(g)%32) | (i(u(d)>>(uint(g)%32))&f | i(u(d)>>(uint(e)%32)))
	*I(p.Add(a, u(b))) = l
	Fn55695(m, b+8, l0+256, b, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if A != 1 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	*I(p.Add(a, v(u(l0))+280)) = C + 1
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8)))
	F = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	w = E + F
	G = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	x = w & (0 - G)
	*J(p.Add(a, v(u(l0))+400)) = w - x
	H = *J(p.Add(a, v(u(l0))+376))
	*J(p.Add(a, v(u(l0))+376)) = j(v(x)>>20) + H
	goto a
g:
	return 0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	*I(p.Add(a, v(u(l0))+284)) = D + 1
	goto a
}
func Fn55721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, k, l, n, e, o, q, r, s, b, F, t, w, G i
	var H, x, f, J, y, g, z, K, L, A, h, B, C, N, j, O i
	var D, P i
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	base.MemoryCopy(m, c, l1, i(72))
	D = c + 72
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn55726(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(c-l, i(72))
	e = n + 1
	if 59652324 <= u(e) {
		goto d
	}
	o = base.I32_div_s(k-l, i(72))
	q = o << 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 29826161 {
		goto g
	}
	s = 59652323
h:
	b = Fn55724(m, d+12, s, n, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, t, l1, i(72))
	w = 72
	*I(p.Add(a, v(u(b))+8)) = t + w
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	f = H - x
	J = base.I32_div_s(f, i(-72))
	y = G + J*w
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
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(b))+12)) = K
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if A == h {
		goto j
	}
	B = -72
	C = h - A + B
	N = base.I32_rem_u_s(C, i(72))
	*I(p.Add(a, v(u(b))+8)) = h + (N - C) + B
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, O-j)
	a = m.M
k:
	D = z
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
func Fn55738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, b, l, e, n, f, g, o, h, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, d, L, N, O i
	var P, Q, R, S i
	var T, V j
	_, _, _, _, _, _, _, _, _ = n, o, x, A, C, E, G, J, R
	k = m.G0
	c = k - 32
	m.G0 = c
	b = Fn53168(m, c+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	if e == 0 {
		goto e
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	if g == 0 {
		goto f
	}
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
f:
	h = Fn55739(m, c+4, b, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn8050(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if f == 0 {
		goto g
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if s == 1 {
		goto h
	}
g:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	G = Fn8048(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn8028(m, b+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+16))
	if d == 0 {
		goto d
	}
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if L != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	m.T0[O].(func(*base.Module, i))(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	R = Fn8033(m, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = c + 32
	return
b:
	z = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn53173(m, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8033(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn53174(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = Fn8048(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
}
func Fn56292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, z, b, A, C, f, k, g, D, c, l, E, F, n, G, d i
	var J, K, L, N, O, P, o, Q, R, S, T, q, U, V, h, r i
	var s, t, W, X, Y, Z, w, x, y, j i
	if l4 == 0 {
		goto d
	}
	e = 0
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3+e<<2)), 0, 4)))
	b = l2 + z*112
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(A) < u(l1) {
		goto a
	}
	C = i(*B(p.Add(a, v(u(b))+5)))
	if C&4 != 0 {
		goto a
	}
	if l1 == 0 {
		j = b
		goto c
	}
	f = 0
	k = l1
	g = l0
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	c = D + f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	n = m.T0[F].(func(*base.Module, i) i)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if J == 0 {
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 1))))
	if K != 1 {
		goto a
	}
g:
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 168, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 15 {
		q = n
		goto h
	}
	o = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 380, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	q = n - S
h:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	if u(U) < u(q) {
		goto a
	}
	V = *I(p.Add(a, u(c)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	s = 0
k:
	w = s
l:
	if w != 0 {
		goto a
	}
	x = k + -1
	if x == 0 {
		j = b
		goto c
	}
	f = f + 24
	k = x
	g = g + 4
	goto f
c:
	return j
d:
	j = 0
	goto c
a:
	y = e + 1
	if y != l4 {
		e = y
		goto e
	}
	goto d
b:
	return 0
i:
	if h == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, t, r, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	w = Y
	goto l
j:
	s = -1
	goto k
}
func Fn56404(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, d, A, B, q, e, r, C, f, s, D, E, t, F i
	var G, H, J, K, w, L, N, O, b, P, g, x, Q, y, h, z i
	var R, S, j, k, l i
	_ = R
	c = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if n == o {
		goto d
	}
	d = n
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn56380(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = d + 4
	if q != o {
		d = q
		goto e
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if r == 0 {
		goto f
	}
	f = r
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, e, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if s != 0 {
		f = s
		goto g
	}
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if t == 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+320))
	m.T0[t].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
h:
	K = *I(p.Add(a, v(u(l0))+316))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if w == 0 {
		goto j
	}
	L = *I(p.Add(a, v(u(l0))+304))
	m.T0[w].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto k
	}
j:
	b = l0 + 252
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	g = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = x
	if g == b {
		goto c
	}
	h = g
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn9018(m, h, 12)
	a = m.M
	if z != b {
		h = z
		goto l
	}
c:
	R = Fn56365(m, l0+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+96))
	if j == 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+100)) = j
	Fn9058(m, j)
	a = m.M
m:
	k = *I(p.Add(a, v(u(l0))+12))
	if k == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+16)) = k
	Fn9058(m, k)
	a = m.M
n:
	l = *I(p.Add(a, u(l0)))
	if l == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = l
	Fn9058(m, l)
	a = m.M
o:
	return l0
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
k:
	m.ExcPending = 0
	m.G0 = c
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
func Fn56781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, K, t, c, w, x, L, g, h, N, O, P, k, Q, l i
	var R, S, T, U, V, n, W, e, o, X, q, y, z, f, A, r i
	var Y, d, C, D, Z, aa, ab, E, ac, ad, ae, F, af, ag, ah, s i
	var ai, aj, ak, al, am, an, G, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay i
	var az, aA j
	_, _, _ = R, T, Y
	H = m.G0
	b = H - 16
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	c = l0 + 8
	w = 1
	Fn57558(m, c, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	L = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1100, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(x<<2+h)), 14862256, 1))))
	if N != w {
		goto d
	}
	*I(p.Add(a, v(u(l0))+1108)) = h
d:
	if h != 2 {
		k = g
		goto c
	}
	if x != 2 {
		k = g
		goto c
	}
	Fn57556(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+1108)) = 2
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	k = P
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1116, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 183
	*I(p.Add(a, v(u(b))+8)) = 506663
	az = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = az
	l = 0
	R = Fn53750(m, t, t+8, 2, l, l, b, c, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn56777(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 46, 1))))
	if W&192 == 0 {
		E = n
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1152, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 356, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 60, 4)))
	if X != 10 {
		goto b
	}
	q = *I(p.Add(a, v(u(o))+36))
	if q == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if y == 0 {
		goto b
	}
	z = q + 4
	f = y
	A = z
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Y = base.B2i32(u(r) < u(e))
	if u(r) < u(e) {
		goto g
	}
	d = f
h:
	if u(r) < u(e) {
		goto i
	}
	C = 0
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+C)), 0, 4)))
	if D != 0 {
		f = D
		A = d
		goto f
	}
	if d == z {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(e) < u(Z) {
		goto b
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 65624, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = aA
b:
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	E = ab
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1148, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 184, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	if ae&16384 != 0 {
		goto k
	}
	F = 10
l:
	Fn57541(m, ad+24, F, 2, l0+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4))) = ag
	Fn56784(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aj = *I(p.Add(a, v(u(s))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	al = *I(p.Add(a, u(l1)))
	am = Fn56642(m, aj, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = ai + am
	*I(p.Add(a, v(u(b))+8)) = G
	ao = *I(p.Add(a, v(u(l1))+4))
	ap = *I(p.Add(a, v(u(l0))+1168))
	Fn57541(m, G+16, ao-ap, 4, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 24, 4)))
	au = *I(p.Add(a, v(u(l0))+1152))
	Fn56689(m, b+8, at, au, 38, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+1152))
	*I(p.Add(a, v(u(l0))+1144)) = aw
	Fn57561(m, c)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		ay = *I(p.Add(a, v(u(l0))+4))
		m.G0 = b + 16
		return ay
	}
a:
	return 0
g:
	d = A
	goto h
i:
	C = 4
	goto j
k:
	F = 18
	goto l
}
func Fn56892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, d, e, k, g, l, h, o, q, r, s, t, w, x, y i
	var f, z, A, B, C, D, E, F, G, J, K, c, L, N, O i
	var P j
	_, _, _, _ = A, C, F, L
	n = m.G0
	b = n - 160
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 != 0 {
		h = l2
		goto d
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if g != 0 {
		goto e
	}
	l = k
f:
	h = l & 65535
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = h
	switch h + -7 {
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
	f = Fn52838(m, b+4, 1, 12470)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	A = Fn9639(m, f+4, 1514115, 17)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = Fn54464(m, f, b+156)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	L = Fn59015(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn58989(m, 0, 505535, 139)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	return c
e:
	if k&65535 != g {
		c = 0
		goto b
	}
	l = g
	goto f
g:
	J = Fn35211(m, l3, e, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
i:
	x = Fn35215(m, l3, e, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
h:
	t = Fn35213(m, l3, e, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = t
	goto b
k:
	r = Fn35212(m, l3, e, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
j:
	o = Fn35214(m, l3, e, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto b
	}
a:
	return 0
c:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn59015(m, f)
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
func Fn56960(m *base.Module, l0 int32, l1 int32) int32 {
	var K u
	a := m.M
	var L, N, b, g, h, o, O, P, Q, R, q, c, r, S, T, s i
	var t, w i
	var k, x, e, l, y, d, z, A, f, B, C, D, E, F, n, U j
	var G, H, W, X, Y, Z j
	L = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = g + 98408
	*I(p.Add(a, v(u(b))+32)) = g + 98392
	*I(p.Add(a, v(u(b))+28)) = g + 98376
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	x = j(v(k) >> 32)
	e = k&4294967295*1048577 + x ^ 1653893711
	h = L
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+28+h)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn52871(m, b+40, O+16, b+63)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	y = 0
	d = 32
	z = j(v(e) >> (uint(d) % 64))
	A = j(v(l) >> (uint(d) % 64))
	f = 4294967295
	B = e & f
	C = l & f
	D = B * C
	E = j(v(D)>>(uint(d)%64)) + B*A
	F = E&f + z*C
	*J(p.Add(a, v(u(b))+8)) = y*l + y*e + z*A + j(v(E)>>(uint(d)%64)) + j(v(F)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = F<<(uint(d)%64) | D&f
	Q = *I(p.Add(a, u(o)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	n = *J(p.Add(a, v(u(b))+40))
	U = *J(p.Add(a, v(u(b))+8))
	G = e - n*U
	if v(G) < v(n) {
		goto d
	}
	H = n
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R+base.I32_wrap_i64(G-H)<<2)), 0, 4)))
	if q == 0 {
		goto f
	}
	c = q
g:
	K++
	if K&8191 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if S != base.I32_wrap_i64(k) {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if T != base.I32_wrap_i64(x) {
		goto a
	}
	s = *I(p.Add(a, u(c)))
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(464), 8)))))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if X != base.I64_extend_i32_u(s) {
		goto a
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if W != Y {
		goto a
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if Z == base.I64_extend_i32_u(c) {
		w = c
		goto h
	}
a:
	if r != 0 {
		c = r
		goto g
	}
f:
	t = h + 4
	if t != 12 {
		h = t
		goto b
	}
	w = 0
h:
	m.G0 = b + 64
	return w
c:
	return 0
d:
	H = 0
	goto e
}
func Fn56976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, s, t, d, e, f, g, h, w, x, k, l, n i
	var y, z, o, A, C, D, E, F, G, K, L, N, O, P, Q, R i
	var T, U j
	_, _ = E, N
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	if -1 < r {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 97, 2))))
	e = 8
	f = (d<<(uint(e)%32) | i(u(d)>>(uint(e)%32))) & 65535
	if f != 0 {
		goto c
	}
	g = s
d:
	h = c + g
	l = h + -3
	n = h + -4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 3021
	*I(p.Add(a, v(u(b))+12)) = 512797
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	T = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = T
	o = Fn56901(m, b+20, b, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn56971(m, l0, l1, i(u(y|z<<8)>>3), 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	N = Fn56872(m, o+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, P+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	m.G0 = b + 32
	return
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	k = c + w<<8 + x
	l = k + -4
	n = k + -5
	goto e
c:
	g = (t + -1) & (c + 99 + f)
	goto d
a:
	return
f:
	D = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn56872(m, o+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, G+64)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		{
			m.ExcTag = u(D)
			m.ExcVals[0] = v(U)
			m.ExcPending = 1
		}
		goto a
	}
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
g:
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
}
func Fn56977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, s, t, d, e, f, g, h, w, x, k, l, n i
	var y, z, o, A, C, D, E, F, G, K, L, N, O, P, Q, R i
	var T, U j
	_, _ = E, N
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	if -1 < r {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 97, 2))))
	e = 8
	f = (d<<(uint(e)%32) | i(u(d)>>(uint(e)%32))) & 65535
	if f != 0 {
		goto c
	}
	g = s
d:
	h = c + g
	l = h + -3
	n = h + -4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 3037
	*I(p.Add(a, v(u(b))+12)) = 512797
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	T = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = T
	o = Fn56901(m, b+20, b, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn56971(m, l1, l0, 1, i(u(y|z<<8)>>3))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	N = Fn56872(m, o+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, P+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	m.G0 = b + 32
	return
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	k = c + w<<8 + x
	l = k + -4
	n = k + -5
	goto e
c:
	g = (t + -1) & (c + 99 + f)
	goto d
a:
	return
f:
	D = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn56872(m, o+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, G+64)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		{
			m.ExcTag = u(D)
			m.ExcVals[0] = v(U)
			m.ExcPending = 1
		}
		goto a
	}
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
g:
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
}
func Fn57002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, k, l, n, o, q, r, c, s, t, w, d, x, y i
	var z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R, S i
	var e, f j
	_, _, _, _, _, _, _, _, _, _ = k, s, x, z, C, E, G, K, O, Q
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if h&240 != 16 {
		goto c
	}
	k = Fn9391(m, 1524920, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Fn59010(m, l0, n, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l1)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if e == 0 {
		goto d
	}
	f = e
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	s = Fn9386(m, l0, 46588, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+48))
	d = w & 15
	switch d {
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
	}
	*I(p.Add(a, u(b))) = d
	K = Fn9386(m, l0, 49472, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = i(*B(p.Add(a, v(u(l1))+49)))
	if N&1 == 0 {
		goto k
	}
	O = Fn9391(m, 347445, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
k:
	Q = Fn9415(m, 10, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 32
	return
c:
	Fn58989(m, 939111, 512797, 4335)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	f = base.I64_extend_i32_u(c) | 281474976710656
	goto e
j:
	G = Fn9391(m, 1003530, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	E = Fn9391(m, 759948, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	C = Fn9391(m, 801293, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	z = Fn9391(m, 763994, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	x = Fn9391(m, 810487, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn57719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, J, K, d, l, n, o, q, r, s, t, w, x, y, c i
	var f, z, L, N, O, P, Q, A, C, D, E, F, R, T, U, V i
	var G, W, g i
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	e = j & 255
	J = i(*B(p.Add(a, v(u(l0))+40)))
	K = i(*B(p.Add(a, v(u(l0))+41)))
	d = J<<8 | K
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if -1 < j {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
		q = o
		r = d + i(u(o<<1|e<<9)>>2) + -125
		s = -137
	} else {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
		q = n
		r = d + i(u(e<<8&32512|n)>>1) + -120
		s = -132
	}
	t = 0
	w = s + l
	x = w - r
	if u(w) < u(x) {
		y = t
	} else {
		y = x
	}
	if u(y) < u(l2) {
		g = t
	} else {
		if d != 0 {
			c = l0 + d
		} else {
			c = 0
		}
		if c != 0 {
			f = c + l2 - l0
		} else {
			f = 0
		}
		z = 8
		L = f<<(uint(z)%32) | i(u(f&65280)>>(uint(z)%32))
		*H(p.Add(a, v(u(l0))+40)) = h(L)
		if l1 == 0 {
			A = e
			C = q
		} else {
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			O = i(*H(p.Add(a, v(u(l0))+40)))
			*H(p.Add(a, base.MemoryEA(m, v(u(N+(l+-1)&(l0+40))), 0, 2))) = h(O)
			P = i(*B(p.Add(a, v(u(l0))+42)))
			Q = i(*B(p.Add(a, v(u(l0))+43)))
			A = P
			C = Q
		}
		D = 8
		E = A<<(uint(D)%32)&32512 | C&255
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = E
		F = E + 1
		*B(p.Add(a, v(u(l0))+43)) = b(F)
		R = i(*S(p.Add(a, v(u(l0))+42)))
		T = i(u(R&32768|F) >> (uint(D) % 32))
		*B(p.Add(a, v(u(l0))+42)) = b(T)
		if l1 == 0 {
			g = c
		} else {
			U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			V = *I(p.Add(a, k[31]))
			G = l0 + 42
			W = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(U+(V+-1)&G)), 0, 2))) = h(W)
			g = c
		}
	}
	return g
}
func Fn57870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, f, t, E, F, g, w, G, H, x, d, y, l, z, n i
	var K, L, o, q, c, h, A, N, O, C, P, Q, D, r, R, S i
	var T, V, k, W i
	var X j
	_ = S
	e = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s == e {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if f == 0 {
		d = e
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t == 0 {
		d = e
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, v(u(f))+4))
	g = F
	w = t
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = Fn9471(m, G, l1)
	a = m.M
	if H == 0 {
		goto e
	}
	x = w + -1
	if x == 0 {
		d = e
		goto a
	}
	g = g + E
	w = x
	goto d
f:
	Fn58989(m, 453791, 511242, 366)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	X = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(z)+120) <= v(X) {
		o = l
		q = z
		goto c
	}
	n = Fn59052(m, y, 120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if n != 0 {
		goto h
	}
	c = 0
i:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = h
	*I(p.Add(a, u(c))) = 14
	*I(p.Add(a, v(u(c))+68)) = h
	*B(p.Add(a, v(u(c))+64)) = b(h)
	*I(p.Add(a, v(u(c))+36)) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	N = *I(p.Add(a, v(u(l0))+44))
	O = Fn9478(m, A)
	a = m.M
	C = Fn59051(m, N, A, O+1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+72)) = C
	Q = Fn9478(m, C)
	a = m.M
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = D
	*I(p.Add(a, v(u(c))+76)) = Q
	r = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+104)) = r
	if r == D {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4))) = c
j:
	*I(p.Add(a, v(u(l0))+24)) = c
	R = *I(p.Add(a, v(u(l0))+20))
	if R != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+20)) = c
k:
	S = 28
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	V = T + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(V))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = k
	*J(p.Add(a, v(u(c))+88)) = 0
	*I(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+20)) = -1
	*B(p.Add(a, v(u(c))+16)) = b(k)
	*I(p.Add(a, v(u(c))+12)) = k
	*I(p.Add(a, v(u(c))+100)) = l0
	return c
a:
	goto g
e:
	d = g
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + 120
	c = o + q
	goto i
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = n
	q = L
	goto c
b:
	return 0
}
func Fn58302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, c, x, y, h, k, d, z, l, e, A, C, D, E, F, G i
	var H, n, K, L, f, o, N, O, q, r, P, Q, s i
	var g, t j
	w = m.G0
	c = w - 160
	m.G0 = c
	base.MemoryFill(m, c, i(0), i(63))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = g
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))) = b(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 8))) = g
	y = 1
	*B(p.Add(a, v(u(c))+80)) = b(y)
	base.MemoryFill(m, c+96, i(0), i(60))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	k = 0
	d = Fn59055(m, k, 256, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	l = d + 16
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = t
	e = d + 24
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = A
	*I(p.Add(a, u(l))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	D = C + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(D))
b:
	E = Fn58299(m, 2, l2, l1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn58301(m, c, l0, h, E, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn59059(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	f = n
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, d, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto d
	}
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	Fn9058(m, O)
	a = m.M
	q = 0
	*I(p.Add(a, v(u(c))+140)) = q
	r = *I(p.Add(a, v(u(c))+76))
	if r == q {
		goto e
	}
	Fn54401(m, r, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = Q
	m.G0 = c + 160
	if G != 0 {
		goto f
	}
	s = 0
g:
	return s
a:
	return 0
f:
	s = K
	goto g
}
func Fn58573(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, f, w, x, y, z, A, C i
	var e, D, g, E, F, G, H, d, J, h, K, j, L, N, O, P i
	var Q, R, T, U, V, W i
	_, _, _, _, _ = E, J, L, R, U
	k = m.G0
	c = k - 176
	m.G0 = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	Fn53412(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))) = b(q)
	Fn58574(m, c+20, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+20))
	t = i(*S(p.Add(a, v(u(c))+31)))
	if t < 0 {
		goto c
	}
	f = c + 20
d:
	w = Fn57601(m, f, c+175)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, v(u(c))+20))
	A = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, z, A&2147483647)
	a = m.M
e:
	C = i(*B(p.Add(a, v(u(c))+175)))
	if (w|(C^-1))&1 != 0 {
		goto b
	}
	e = Fn52838(m, c+20, 1, 13624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	g = e + 4
	E = Fn9639(m, g, 1522436, 22)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn58574(m, c+8, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+8))
	d = i(*S(p.Add(a, v(u(c))+19)))
	J = base.B2i32(d < 0)
	if d < 0 {
		goto f
	}
	h = c + 8
g:
	K = *I(p.Add(a, v(u(c))+12))
	if d < 0 {
		goto h
	}
	j = d
i:
	L = Fn9639(m, g, h, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < O {
		goto j
	}
	P = *I(p.Add(a, v(u(c))+8))
	Q = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, P, Q&2147483647)
	a = m.M
j:
	R = Fn59015(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn57611(m, 1, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 176
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = s
	goto d
f:
	h = H
	goto g
h:
	j = K
	goto i
k:
	return 0
}
func Fn58742(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, n, o, q, r, s, t, g, h, j, k, w, x, y i
	var z, A, C, l, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = c & 255
	if c < 0 {
		goto b
	}
	d = 1
	e = f
a:
	*I(p.Add(a, u(l0))) = b + d
	return e
b:
	if !(4294967231 < u(c)) {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = 2
		e = f<<8&16128 | n
		goto a
	}
	if !(4294967263 < u(c)) {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		d = 3
		e = o<<8 | f<<16&2031616 | q
		goto a
	}
	if 4294967279 < u(c) {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	l = r<<16 | f<<24&251658240 | s<<8 | t
d:
	d = 4
	e = l
	goto a
c:
	if !(4294967287 < u(c)) {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
		h = 24
		j = 65280
		k = 8
		d = 5
		e = g<<(uint(h)%32) | g&j<<(uint(k)%32) | (i(u(g)>>(uint(k)%32))&j | i(u(g)>>(uint(h)%32)))
		goto a
	}
	if !(4294967291 < u(c)) {
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = 2
		e = f<<8 | w | -1024
		goto a
	}
	if !(4294967293 < u(c)) {
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		d = 3
		e = f<<16 | x<<8 | y | -131072
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	l = z<<16 | A<<8 | C | -16777216
	goto d
}
func Fn58745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, o, aq, ar, A, J, K, W, L, X, Y, as, at, N, O, f i
	var P, au, d, Q, av, aw, R, T, Z, g, x, ax, ay, az, aA, aB i
	var aC, E, aa, ab, ac, aD, aE, aF, aG, aH, aI, ad, q, r, c, C i
	var k, y, aJ, aK, aL, aM, aN, aO, F, ae, af, ag, aP, aQ, aR, aS i
	var aT, aU, ah, s, t, e, l, z, aV, aW, aX, aY, aZ, a0, G, ai i
	var aj, ak, a1, a2, a3, a4, a5, a6, al, n, w, am, D, V, a7, a8 i
	var a9, an, ao, ba i
	var bb j
	ap = m.G0
	o = ap - 16
	m.G0 = o
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aq&64 == 0 {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	A = i(u(ar)>>13) & 1023
	J = A * 20
	K = J + 28
	W = (J + 35) & 65528
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	bb = j(*U(p.Add(a, v(u(L))+28)))
	if v(base.I64_extend_i32_u(W)+base.I64_extend_i32_u(X)) <= v(bb) {
		N = L
		O = X
		goto g
	}
	Y = Fn59052(m, l3, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	N = Y
	O = at
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4))) = O + W
	f = N + O
	if K == 0 {
		goto h
	}
	base.MemoryFill(m, f, i(0), K)
h:
	P = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 2))) = h(P)
	*H(p.Add(a, v(u(f))+2)) = h(A)
	*H(p.Add(a, u(f))) = h(P)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = P
	*I(p.Add(a, v(u(f))+8)) = f + 28
	*H(p.Add(a, v(u(f))+4)) = h(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	Fn53946(m, f, l1, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if A == 0 {
		ao = l0
		goto i
	}
	d = l0
	Q = 0
j:
	av = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	R = o + 12
	T = o + 8
	Z = o + 4
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	x = g & 255
	if g < 0 {
		goto k
	}
	q = 1
	r = x
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 0
	c = d + q
	C = *I(p.Add(a, u(T)))
	if C == -16385 {
		goto l
	}
	if C != -1 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 0
	D = c
e:
	V = aw + Q
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V+8)), 0, 4))) = a7
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V+4)), 0, 1))) = b(a8)
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = a9
	an = Q + 20
	if J != an {
		d = D
		Q = an
		goto j
	}
	ao = D
i:
	m.G0 = o + 16
	return ao
f:
	Fn58989(m, 1471016, 518033, 698)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
k:
	if !(4294967231 < u(g)) {
		ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		q = 2
		r = x<<8&16128 | ax
		goto a
	}
	if !(4294967263 < u(g)) {
		ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		q = 3
		r = ay<<8 | x<<16&2031616 | az
		goto a
	}
	if 4294967279 < u(g) {
		goto n
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	ad = aA<<16 | x<<24&251658240 | aB<<8 | aC
o:
	q = 4
	r = ad
	goto a
n:
	if !(4294967287 < u(g)) {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		aa = 24
		ab = 65280
		ac = 8
		q = 5
		r = E<<(uint(aa)%32) | E&ab<<(uint(ac)%32) | (i(u(E)>>(uint(ac)%32))&ab | i(u(E)>>(uint(aa)%32)))
		goto a
	}
	if !(4294967291 < u(g)) {
		aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		q = 2
		r = x<<8 | aD | -1024
		goto a
	}
	if !(4294967293 < u(g)) {
		aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		q = 3
		r = x<<16 | aE<<8 | aF | -131072
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	ad = aG<<16 | aH<<8 | aI | -16777216
	goto o
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = c
	if u(C) < 4294950911 {
		goto p
	}
	D = c + (C+16385)&-12289
	goto e
l:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	y = k & 255
	if k < 0 {
		goto q
	}
	s = 1
	t = y
b:
	*I(p.Add(a, u(Z))) = t
	e = c + s
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	z = l & 255
	if l < 0 {
		goto r
	}
	n = z
	w = 1
c:
	*I(p.Add(a, u(T))) = n + -16385
	am = e + w
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = am
	D = am + n&-12289
	goto e
q:
	if !(4294967231 < u(k)) {
		aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		s = 2
		t = y<<8&16128 | aJ
		goto b
	}
	if !(4294967263 < u(k)) {
		aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		s = 3
		t = aK<<8 | y<<16&2031616 | aL
		goto b
	}
	if 4294967279 < u(k) {
		goto s
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	ah = aM<<16 | y<<24&251658240 | aN<<8 | aO
t:
	s = 4
	t = ah
	goto b
s:
	if !(4294967287 < u(k)) {
		F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
		ae = 24
		af = 65280
		ag = 8
		s = 5
		t = F<<(uint(ae)%32) | F&af<<(uint(ag)%32) | (i(u(F)>>(uint(ag)%32))&af | i(u(F)>>(uint(ae)%32)))
		goto b
	}
	if !(4294967291 < u(k)) {
		aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		s = 2
		t = y<<8 | aP | -1024
		goto b
	}
	if !(4294967293 < u(k)) {
		aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		s = 3
		t = y<<16 | aQ<<8 | aR | -131072
		goto b
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	ah = aS<<16 | aT<<8 | aU | -16777216
	goto t
r:
	if !(4294967231 < u(l)) {
		aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		n = z<<8&16128 | aV
		w = 2
		goto c
	}
	if !(4294967263 < u(l)) {
		aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		n = aW<<8 | z<<16&2031616 | aX
		w = 3
		goto c
	}
	if 4294967279 < u(l) {
		goto u
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	al = aY<<16 | z<<24&251658240 | aZ<<8 | a0
v:
	n = al
	w = 4
	goto c
u:
	if !(4294967287 < u(l)) {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
		ai = 24
		aj = 65280
		ak = 8
		n = G<<(uint(ai)%32) | G&aj<<(uint(ak)%32) | (i(u(G)>>(uint(ak)%32))&aj | i(u(G)>>(uint(ai)%32)))
		w = 5
		goto c
	}
	if !(4294967291 < u(l)) {
		a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		n = z<<8 | a1 | -1024
		w = 2
		goto c
	}
	if !(4294967293 < u(l)) {
		a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		n = z<<16 | a2<<8 | a3 | -131072
		w = 3
		goto c
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	al = a4<<16 | a5<<8 | a6 | -16777216
	goto v
p:
	D = c + C
	goto e
}
func Fn59107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, O, P, q, Q, r, d, R, s, S, T, t, U, V, W, X i
	var w, f, Y, Z, aa, x, ab, ac, ad, ae, y, z, af, A, b, ag i
	var g, C, ah, k, ai, aj, ak, D, al, am, an, ao, E, F, ap, aq i
	var G, ar, as, at, au, c i
	var av, K, e, aw, L, l, ax, N, n j
	o = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if o < O {
		c = o
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if P == 1919252592 {
		goto k
	}
	r = 1
l:
	*I(p.Add(a, u(l4))) = r
	return 0
a:
	return c
c:
	if l2 != 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = 1
	return 0
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q != 0 {
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if Q != 0 {
		goto c
	}
	r = 66306
	goto l
d:
	d = *I(p.Add(a, v(u(l0))+20))
	R = *I(p.Add(a, u(l4)))
	if 0 < R {
		K = -1
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4)))
	if s < 1 {
		goto m
	}
	*I(p.Add(a, u(l4))) = s
	e = -1
b:
	if l3 == 0 {
		goto n
	}
	if q == 0 {
		goto o
	}
n:
	f = *I(p.Add(a, v(u(l0))+20))
	Y = *I(p.Add(a, u(l4)))
	if 0 < Y {
		L = -1
		goto f
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if Z != 0 {
		goto p
	}
	*I(p.Add(a, u(l4))) = 66306
	l = -1
g:
	z = 0
	af = *I(p.Add(a, u(l4)))
	if z < af {
		c = z
		goto a
	}
	A = base.I32_wrap_i64(e)
	b = base.I32_wrap_i64(l) - A
	if l3 <= b {
		goto q
	}
	ag = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+b<<1)), 0, 2))) = h(ag)
	g = b
h:
	if g < 1 {
		c = b
		goto a
	}
	C = g << 1
	if C == 0 {
		c = b
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+24))
	base.MemoryCopy(m, l2, ah+A<<1, C)
	return b
e:
	e = K
	goto b
m:
	S = i(*B(p.Add(a, v(u(d))+106)))
	if S == 0 {
		*I(p.Add(a, u(l4))) = 66306
		e = -1
		goto b
	}
	if l1 < 0 {
		goto r
	}
	T = *I(p.Add(a, v(u(d))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if l1 <= U {
		goto s
	}
r:
	*I(p.Add(a, u(l4))) = 8
	e = -1
	goto b
s:
	if l1 != 0 {
		goto t
	}
	w = d + 112
u:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	K = av
	goto e
t:
	V = *I(p.Add(a, v(u(d))+152))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+l1<<2+-4)), 0, 4)))
	w = V + X<<3 + 16
	goto u
o:
	k = *I(p.Add(a, v(u(l0))+20))
	ai = *I(p.Add(a, u(l4)))
	if 0 < ai {
		N = -1
		goto i
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	if aj != 0 {
		goto v
	}
	*I(p.Add(a, u(l4))) = 66306
	n = -1
j:
	F = 0
	ap = *I(p.Add(a, u(l4)))
	if F < ap {
		c = F
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 28, 4)))
	at = m.T0[as].(func(*base.Module, i, j, j, i, i, i) i)(m, G, e, n, l2, l3, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto w
	}
	c = at
	goto a
f:
	l = L
	goto g
p:
	if l1 < 0 {
		goto x
	}
	aa = *I(p.Add(a, v(u(f))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 108, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if l1 <= ab {
		goto y
	}
x:
	*I(p.Add(a, u(l4))) = 8
	l = -1
	goto g
y:
	if l1 != 0 {
		goto z
	}
	y = f + 120
A:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	L = aw
	goto f
z:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+l1<<2+-4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 152, 4)))
	y = ad<<3 + ae + 24
	goto A
q:
	if b == l3 {
		*I(p.Add(a, u(l4))) = -124
		g = l3
		goto h
	}
	*I(p.Add(a, u(l4))) = 15
	g = l3
	goto h
i:
	n = N
	goto j
v:
	if l1 < 0 {
		goto B
	}
	ak = *I(p.Add(a, v(u(k))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 108, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if l1 <= al {
		goto C
	}
B:
	*I(p.Add(a, u(l4))) = 8
	n = -1
	goto j
C:
	if l1 != 0 {
		goto D
	}
	E = k + 120
E:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	N = ax
	goto i
D:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+l1<<2+-4)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 152, 4)))
	E = an<<3 + ao + 24
	goto E
w:
	return 0
}
func Fn59463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, c, e, f, n, o, D, q, g, r, E, s, F, d, t, w i
	var G, h, H, x, K, y, L, N, z, O, P, Q, R, T, k, U i
	var V, A, W, X, l, Y, Z, aa, ab, ac, ad, ae i
	var af j
	_, _, _, _ = Q, W, aa, ad
	C = m.G0
	c = C - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = l4
	*J(p.Add(a, u(l0))) = 0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if 9 < u((e+-48)&255) {
		goto d
	}
	f = 0
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 1, 1))))
	if u((n+-58)&255) < 246 {
		d = f
		goto a
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 1))))
	if u((o+-58)&255) < 246 {
		d = f
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 3, 1))))
	if D != 0 {
		d = f
		goto a
	}
	q = 10
	t = (e*q+n)*q + o + -5327
e:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w
	*I(p.Add(a, v(u(l0))+20)) = l5
	*I(p.Add(a, v(u(l0))+16)) = t
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if w < G {
		goto f
	}
	h = c + 8
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(H)
	*I(p.Add(a, v(u(h))+4)) = 40
	*I(p.Add(a, u(h))) = c + 17
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = x
	K = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(x)
	y = Fn59302(m, c+8, l1, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if l2 != 0 {
		goto g
	}
	z = 0
h:
	O = Fn59301(m, y, l2, z, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn59302(m, O, 0, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(c))+60))
	k = Fn59302(m, y, l1, l6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l3 != 0 {
		goto i
	}
	A = 0
j:
	W = Fn59301(m, k, l3, A, l6)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	l = Fn59298(m, k, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = l
	ac = *I(p.Add(a, u(l6)))
	if 0 < ac {
		goto k
	}
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(l0))+4)) = l + T
k:
	ad = Fn59114(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
f:
	m.G0 = c + 64
	return l0
a:
	t = d
	goto e
d:
	g = 0
	r = e + -65
	if 25 < u(r) {
		d = g
		goto a
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 1, 1))))
	s = E + -65
	if 25 < u(s) {
		d = g
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 1))))
	if F != 0 {
		d = g
		goto a
	}
	d = r*26 + s + 1001
	goto a
b:
	Z = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = Fn59114(m, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
c:
	return 0
g:
	N = Fn9478(m, l2)
	a = m.M
	z = N
	goto h
i:
	V = Fn9478(m, l3)
	a = m.M
	A = V
	goto j
}
func Fn59499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, l, b, e, f, y, z, r, s, n, A, c, B, o, t i
	var w, q, g, C, D, E, F, G, K, L i
	var k j
	_, _ = y, K
	d = 0
	x = m.G0
	l = 16
	b = x - l
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 8))) = k
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 2))) = h(d)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = -1
	*I(p.Add(a, v(u(f))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	y = Fn60590(m, l0+l, l1, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = l0 + 168
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	n = base.I32_extend16_s(s)
	if s&17 != 0 {
		c = 0
		goto b
	}
	if n&2 == 0 {
		goto d
	}
	c = l1 + 6
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = c
	*J(p.Add(a, v(u(l0))+176)) = 0
	if n < 0 {
		goto e
	}
	o = n >> 5
f:
	t = 0
	if t < o {
		goto g
	}
	w = t
h:
	if c != 0 {
		goto i
	}
	q = 0
j:
	*I(p.Add(a, v(u(l0))+184)) = q
	*I(p.Add(a, v(u(l0))+172)) = q
	*I(p.Add(a, v(u(b))+8)) = c
	g = *I(p.Add(a, v(u(l0))+164))
	if g == r {
		goto c
	}
	if g == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+164)) = r
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = A
	goto b
e:
	o = B
	goto f
g:
	w = o
	goto h
i:
	q = w
	goto j
}
func Fn59820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, w, k, x, y, d, l, z, n, f, e, o, q, A i
	var g, r, B, c, C, D, E, F, G, J, K, L i
	var N j
	_ = E
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	k = m.T0[w].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = -1
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	n = d
	f = d*12 + 8
d:
	e = n + 1
	if z <= e {
		goto b
	}
	o = *I(p.Add(a, u(l)))
	q = f + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+f+4)), 0, 4)))
	if A < 0 {
		n = e
		f = q
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if y&1 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	*I(p.Add(a, v(u(b))+16)) = g
	Fn60060(m, b+28, r, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
	goto c
b:
	m.G0 = b + 32
	return
a:
	return
e:
	c = Fn60392(m, 64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	D = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(D)
	*I(p.Add(a, u(c))) = 11515044
	E = Fn60348(m, c, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+20)) = l0
	Fn60059(m, b+28, r, b+12, b+8, 3, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if L < 1 {
		d = e
		goto c
	}
	goto b
g:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn59888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, w, j, k, l, c, n, x, o, y, G, z, A, B, J, C i
	var q, D, d, e, E, K, r, F, L, N, O, P, f, g, Q, s i
	var t, b i
	_ = Q
	h = 0
	if l0 == h {
		b = h
		goto a
	}
	if u(l1+-4) < 4294967294 {
		b = h
		goto a
	}
	w = 1
	j = 73
	k = 0
e:
	l = base.I32_div_s(j+k, i(2))
	c = l*10 + 11301402
	n = c
	x = l1 + w
	o = l0
f:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if y != 0 {
		goto g
	}
	f = 1
h:
	g = 0
	Q = base.B2i32(f < g)
	if f < g {
		goto i
	}
	s = l + 1
j:
	if f < g {
		goto k
	}
	t = j
l:
	if s < t {
		j = t
		k = s
		goto e
	}
	b = g
a:
	return b
b:
	D = 1
	d = 3
m:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+d<<1)), 0, 2))))
	if e == 0 {
		b = D
		goto a
	}
	E = d + 1
	if e&64512 != 55296 {
		r = e
		F = E
		goto n
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+E<<1)), 0, 2))))
	r = e<<10 + K + -56613888
	F = d + 2
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, L, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn59886(m, r, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if u(F) < 5 {
		d = 4
		goto m
	}
	b = D
	goto a
d:
	if q != 0 {
		f = q
		goto h
	}
	goto b
o:
	if l1 == 3 {
		goto b
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+l1<<(uint(w)%32))), 0, 2))))
	if J != 0 {
		goto p
	}
	C = 0
q:
	q = C
	goto d
g:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	z = G - y
	if z != 0 {
		q = z
		goto d
	}
	A = 2
	B = x + -1
	if 1 < u(B) {
		n = n + A
		x = B
		o = o + A
		goto f
	}
	goto o
p:
	C = -1
	goto q
c:
	return 0
i:
	s = k
	goto j
k:
	t = l
	goto l
}
func Fn60054(m *base.Module, l0 int32) {
	a := m.M
	var d, t, w, e, f, h, x, j, b, g, y, l, n, z, o, q i
	var A, C, c, D, r, E, F, G, H, s, J, K i
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if t != 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if w == 0 {
		c = d
		goto d
	}
h:
	e = d
	f = -1
i:
	h = 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = f
	b = e + f*h + h
j:
	g = j + 1
	if x <= g {
		c = e
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y < 0 {
		j = g
		b = b + 12
		goto j
	}
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if n == 0 {
		goto e
	}
	m.T0[l].(func(*base.Module, i))(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
e:
	o = *I(p.Add(a, v(u(l0))+20))
	if o == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if q == 0 {
		goto f
	}
	m.T0[o].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
f:
	C = *I(p.Add(a, u(l0)))
	e = C
	f = g
	goto i
a:
	return
c:
	if l0 == 11206224 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if G&255 == 0 {
		goto a
	}
	H = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == H {
		goto k
	}
	J = *I(p.Add(a, k[32]))
	m.T0[s].(func(*base.Module, i, i))(m, J, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
d:
	if c == 11206224 {
		goto g
	}
	D = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if r == D {
		goto l
	}
	E = *I(p.Add(a, k[32]))
	m.T0[r].(func(*base.Module, i, i))(m, E, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
g:
	*I(p.Add(a, u(l0))) = 0
	goto c
b:
	return
l:
	Fn9058(m, c)
	a = m.M
	goto g
k:
	Fn9058(m, l0)
	a = m.M
	goto a
}
func Fn60111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, d, f, y, o, z, A, C, D, E, g, h, q, l, r i
	var s, F, G, n, H, t, K, L, N, e, O, w, P i
	var Q j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x != c {
		goto e
	}
	if c == 8 {
		goto f
	}
	d = c << 1
g:
	if d < 1 {
		goto c
	}
	f = d << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if c < 1 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+8))
	if c < q {
		goto j
	}
	l = q
k:
	if l < d {
		goto l
	}
	r = d
m:
	s = r << 2
	if s == 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, F, s)
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if G == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 11206224 {
		goto a
	}
	H = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if t == H {
		goto n
	}
	K = *I(p.Add(a, k[32]))
	m.T0[t].(func(*base.Module, i, i))(m, K, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	N = 1
	*B(p.Add(a, v(u(l0))+12)) = b(N)
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	e = Fn60392(m, 8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if e == 0 {
		goto o
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Q
o:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 1
	P = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+w<<2)), 0, 4))) = e
	return e
c:
	return 0
f:
	d = 32
	goto g
h:
	y = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if o == y {
		goto p
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	A = m.T0[o].(func(*base.Module, i, i) i)(m, z, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = A
q:
	if g == 0 {
		goto c
	}
	h = g
	goto i
p:
	D = Fn9055(m, f)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = D
		goto q
	}
b:
	return 0
j:
	l = c
	goto k
l:
	r = l
	goto m
n:
	Fn9058(m, n)
	a = m.M
	goto a
}
func Fn60139(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, d, f, x, n, y, z, A, C, D, g, h, o, j, q i
	var r, E, F, l, G, s, H, K, L, e, N, t, O i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w != c {
		goto e
	}
	if c == 8 {
		goto f
	}
	d = c << 1
g:
	if d < 1 {
		goto c
	}
	f = d << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if c < 1 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if c < o {
		goto j
	}
	j = o
k:
	if j < d {
		goto l
	}
	q = d
m:
	r = q << 2
	if r == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, E, r)
d:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if F == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 11206224 {
		goto a
	}
	G = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == G {
		goto n
	}
	H = *I(p.Add(a, k[32]))
	m.T0[s].(func(*base.Module, i, i))(m, H, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	L = 1
	*B(p.Add(a, v(u(l0))+12)) = b(L)
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	e = Fn60392(m, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if e == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
o:
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t + 1
	O = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+t<<2)), 0, 4))) = e
	return e
c:
	return 0
f:
	d = 32
	goto g
h:
	x = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if n == x {
		goto p
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	z = m.T0[n].(func(*base.Module, i, i) i)(m, y, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = z
q:
	if g == 0 {
		goto c
	}
	h = g
	goto i
p:
	C = Fn9055(m, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = C
		goto q
	}
b:
	return 0
j:
	j = c
	goto k
l:
	q = j
	goto m
n:
	Fn9058(m, l)
	a = m.M
	goto a
}
func Fn60146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, b, f, g, h, j, e, o, s, k, l, t, w, q, x i
	var y, z, A, d, r i
	_ = s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		goto g
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = n
	h = 0
	b = f
	g = h
h:
	if l2 == 0 {
		goto i
	}
	j = Fn9478(m, c)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn9478(m, e)
	a = m.M
	s = base.B2i32(j != 1)
	if j != 1 {
		goto d
	}
	if o != 1 {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k == l {
		goto b
	}
	if k == 120 {
		goto c
	}
	if l == 120 {
		goto e
	}
	d = base.I32_extend8_s(k) - base.I32_extend8_s(l)
a:
	if -1 < d {
		goto j
	}
e:
	if g != 0 {
		goto k
	}
	*I(p.Add(a, u(l0))) = l1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = b
f:
	return 1
b:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 0
	*I(p.Add(a, u(l0))) = l1
	goto f
m:
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 0
	goto f
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if r != 0 {
		f = r
		h = b
		b = f
		g = h
		goto h
	}
	goto m
j:
	if d == 0 {
		goto b
	}
	goto c
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = Fn9471(m, c, z)
	a = m.M
	d = A
	goto a
d:
	if j == 1 {
		t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		d = t + -117
		goto a
	}
	if o == 1 {
		w = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		d = 117 - w
		goto a
	}
	q = Fn9471(m, c, e)
	a = m.M
	if q == 0 {
		goto b
	}
	x = Fn9471(m, e, 11485418)
	a = m.M
	if x == 0 {
		goto c
	}
	y = Fn9471(m, c, 11485418)
	a = m.M
	if y != 0 {
		d = q
		goto a
	}
	goto e
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l1
	goto l
}
func Fn60162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, n, o, h, q, r, f, s, j, t, w, x, y, z i
	var d, l, g i
	e = l1 - l2
	if 4094 < e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 17587891077132
	b = 6007
a:
	c = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	if n < b {
		goto e
	}
	l = c
	g = b << 2
f:
	*I(p.Add(a, v(u(l0))+8)) = b
	if g == 0 {
		goto g
	}
	base.MemoryFill(m, l, i(0), g)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l2
	return 1
d:
	if !(32766 < u(e)) {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 140733193388047
		b = 50021
		goto a
	}
	if !(131070 < u(e)) {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 562945658454033
		b = 200003
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 9007194959773717
	b = 1500007
	goto a
e:
	if c == 11206224 {
		goto c
	}
	o = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == o {
		goto h
	}
	q = *I(p.Add(a, k[32]))
	m.T0[h].(func(*base.Module, i, i))(m, q, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	f = b << 2
	s = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if j == s {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	w = m.T0[j].(func(*base.Module, i, i) i)(m, t, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
j:
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto k
	}
	return 0
h:
	Fn9058(m, c)
	a = m.M
	goto c
b:
	return 0
i:
	y = Fn9055(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
	goto j
k:
	*I(p.Add(a, v(u(l0))+4)) = b
	l = d
	g = f
	goto f
}
func Fn60222(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, o, q, r, e, b, s, t, w, x, f, y, z, A i
	var B, C, D, E, F, G, H, K, g, L, N, h i
	var c, O j
	d = 0
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d < n {
		h = d
		goto e
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18527424), 4)))))
	if o == 2 {
		goto b
	}
	q = Fn60174(m, 18527424)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if 0 < e {
		g = e
		goto f
	}
	b = Fn60392(m, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	Fn60223(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18527420, 4))) = b
	z = *I(p.Add(a, u(l0)))
	if z < 1 {
		goto c
	}
	A = Fn60221(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn60393(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, k[33])) = D
c:
	Fn60173(m, 18526348)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, k[34])) = 24852
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(18526372), 4)))))
	Fn8040(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	g = K
f:
	*I(p.Add(a, base.MemoryEA(m, 0, 18527428, 4))) = g
	Fn60175(m, 18527424)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *I(p.Add(a, k[33]))
	h = N
e:
	return h
g:
	*I(p.Add(a, u(l0))) = 7
	y = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18527420, 4))) = y
	goto c
b:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18527428, 4)))
	if f < 1 {
		goto d
	}
	*I(p.Add(a, u(l0))) = f
	goto d
a:
	return 0
h:
	w = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	Fn60393(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn60287(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, c, d, r, g, s, t, b, e, h, w, j, x, y i
	var z, l, A, C, f, D, E, F, G i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if n|o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+20)))
	if q&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+28))
	d = l0 + 52
	if c == d {
		goto f
	}
	if c == 11206224 {
		goto d
	}
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == r {
		goto g
	}
	s = *I(p.Add(a, k[32]))
	m.T0[g].(func(*base.Module, i, i))(m, s, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	*J(p.Add(a, v(u(l0))+28)) = 0
f:
	b = *I(p.Add(a, v(u(l0))+8))
	if b == d {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+16))
	if 25 < e {
		goto h
	}
	h = e << 2
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, d, b, h)
i:
	if b == 11206224 {
		goto e
	}
	w = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if j == w {
		goto j
	}
	x = *I(p.Add(a, k[32]))
	m.T0[j].(func(*base.Module, i, i))(m, x, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = 25
	*I(p.Add(a, v(u(l0))+8)) = d
c:
	f = *I(p.Add(a, v(u(l0))+44))
	if f == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
a:
	return l0
g:
	Fn9058(m, c)
	a = m.M
	goto d
b:
	return 0
h:
	z = *I(p.Add(a, v(u(l0))+12))
	if z <= e+7 {
		goto c
	}
	l = Fn59309(m, b, e<<2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	C = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+12)) = C
	goto c
j:
	Fn9058(m, b)
	a = m.M
	goto e
}
func Fn61871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, h, o, q, r, k, s, t, d, e, b, w, x, y, z i
	var A, B, O, C, D, l, P, f, E, Q i
	var F, R, G, H, K, S, T, U, L, N, V, g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = 0
	h = n
	o = c
d:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	G = R + F
	q = o + -1
	if q != 0 {
		F = G
		h = h + 32
		o = q
		goto d
	}
	if G == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	if k == 0 {
		goto b
	}
	if u(c) < u(k) {
		goto e
	}
	s = k
f:
	t = s
	d = 0
g:
	e = n + d
	H = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	if H|K == 0 {
		goto c
	}
	b = r + d
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(b))) = S + H
	w = b + 8
	T = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(w))) = T + K
	x = 16
	y = b + x
	U = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8)))
	if v(U+-1) < v(L) {
		goto h
	}
	*J(p.Add(a, u(y))) = L
h:
	z = 24
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8)))
	A = b + z
	V = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if v(N) <= v(V) {
		goto c
	}
	*J(p.Add(a, u(A))) = N
c:
	B = t + -1
	if B != 0 {
		t = B
		d = d + 32
		goto g
	}
	O = *I(p.Add(a, u(l0)))
	if O == 0 {
		goto a
	}
b:
	C = 0
	D = C
	l = C
i:
	P = *I(p.Add(a, v(u(l0))+4))
	f = P + l
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = g
	E = D + 1
	Q = *I(p.Add(a, u(l0)))
	if u(E) < u(Q) {
		D = E
		l = l + 32
		goto i
	}
a:
	return
e:
	s = c
	goto f
}
func Fn62936(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, q, c, d, g, r, s, e, t, h, w, x, y, z, A i
	var j, B, C, D, E, F, G, k, l, H, f, J, K, L, n, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4)))
	*I(p.Add(a, v(u(l0))+536)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4)))
	*I(p.Add(a, v(u(l0))+540)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
d:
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
	e = s + g*896
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, h, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+540))
	if A != 1 {
		goto b
	}
e:
	j = *I(p.Add(a, v(u(l0))+552))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, j, 18700992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		goto f
	}
	F = Fn62933(m, l0, e, 18700992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto g
	}
f:
	k = *I(p.Add(a, v(u(l0))+540))
	*I(p.Add(a, v(u(l0))+540)) = k + 1
	if k == 0 {
		goto e
	}
b:
	l = 1
	*I(p.Add(a, v(u(l0))+540)) = l
	H = *I(p.Add(a, v(u(l0))+536))
	f = H + l
	*I(p.Add(a, v(u(l0))+536)) = f
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(J) <= u(f)) {
		c = f
		goto d
	}
a:
	n = 1
	*I(p.Add(a, v(u(l0))+540)) = n
	N = *I(p.Add(a, v(u(l0))+536))
	*I(p.Add(a, v(u(l0))+536)) = N + n
	return 137
g:
	K = *I(p.Add(a, v(u(l0))+536))
	*I(p.Add(a, v(u(l0))+544)) = K
	L = *I(p.Add(a, v(u(l0))+540))
	*I(p.Add(a, v(u(l0))+548)) = L + 1
	return 0
c:
	return 0
}
func Fn62952(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, q, c, d, g, r, s, e, t, h, w, x, y, z, A i
	var j, B, C, D, E, F, G, k, l, H, f, J, K, L, n, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	*I(p.Add(a, v(u(l0))+440)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	*I(p.Add(a, v(u(l0))+444)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
d:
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
	e = s + g*768
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, h, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+444))
	if A != 1 {
		goto b
	}
e:
	j = *I(p.Add(a, v(u(l0))+456))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, j, 18700992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		goto f
	}
	F = Fn62949(m, l0, e, 18700992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto g
	}
f:
	k = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+444)) = k + 1
	if k == 0 {
		goto e
	}
b:
	l = 1
	*I(p.Add(a, v(u(l0))+444)) = l
	H = *I(p.Add(a, v(u(l0))+440))
	f = H + l
	*I(p.Add(a, v(u(l0))+440)) = f
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(J) <= u(f)) {
		c = f
		goto d
	}
a:
	n = 1
	*I(p.Add(a, v(u(l0))+444)) = n
	N = *I(p.Add(a, v(u(l0))+440))
	*I(p.Add(a, v(u(l0))+440)) = N + n
	return 137
g:
	K = *I(p.Add(a, v(u(l0))+440))
	*I(p.Add(a, v(u(l0))+448)) = K
	L = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+452)) = L + 1
	return 0
c:
	return 0
}
func Fn62982(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, q, c, d, g, r, s, e, t, h, w, x, y, z, A i
	var j, B, C, D, E, F, G, k, l, H, f, J, K, L, n, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	*I(p.Add(a, v(u(l0))+280)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	*I(p.Add(a, v(u(l0))+284)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
d:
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
	e = s + g*576
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, h, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+284))
	if A != 1 {
		goto b
	}
e:
	j = *I(p.Add(a, v(u(l0))+296))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, j, 18700992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		goto f
	}
	F = Fn62979(m, l0, e, 18700992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto g
	}
f:
	k = *I(p.Add(a, v(u(l0))+284))
	*I(p.Add(a, v(u(l0))+284)) = k + 1
	if k == 0 {
		goto e
	}
b:
	l = 1
	*I(p.Add(a, v(u(l0))+284)) = l
	H = *I(p.Add(a, v(u(l0))+280))
	f = H + l
	*I(p.Add(a, v(u(l0))+280)) = f
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(J) <= u(f)) {
		c = f
		goto d
	}
a:
	n = 1
	*I(p.Add(a, v(u(l0))+284)) = n
	N = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(l0))+280)) = N + n
	return 137
g:
	K = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(l0))+288)) = K
	L = *I(p.Add(a, v(u(l0))+284))
	*I(p.Add(a, v(u(l0))+292)) = L + 1
	return 0
c:
	return 0
}
func Fn63241(m *base.Module, l0 int32, l1 int32) {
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
	*I(p.Add(a, v(u(b))+8)) = 11545388
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62237(m, l1, b+8)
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
func Fn63242(m *base.Module, l0 int32, l1 int32) {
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
	*I(p.Add(a, v(u(b))+8)) = 11545388
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62239(m, l1, b+8)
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
func Fn63243(m *base.Module, l0 int32, l1 int32) {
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
	*I(p.Add(a, v(u(b))+8)) = 11545388
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62241(m, l1, b+8)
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
func Fn63244(m *base.Module, l0 int32, l1 int32) {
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
	*I(p.Add(a, v(u(b))+8)) = 11545388
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62243(m, l1, b+8)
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
func Fn63247(m *base.Module, l0 int32, l1 int32) {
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
	*I(p.Add(a, v(u(b))+8)) = 11545388
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = -1
	Fn62245(m, l1, b+8)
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
func Fn64393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, e, f, t, w, g, x, b, y, h, z, A, B, C, D i
	var k, l, d, E, F, G, H, J, K, L, N, O, P, n, o, q i
	var Q, r j
	_, _ = E, H
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if f != 0 {
		g = f
		goto d
	}
c:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	g = w
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6208, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = Fn64391(m, x&16383*192+18744832, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = h
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < L {
		n = h
		goto f
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
	P = *I(p.Add(a, v(u(l0))+472))
	n = P
f:
	if n != 0 {
		goto g
	}
	o = 155
h:
	q = o
i:
	m.G0 = c + 16
	return q
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	if k == 0 {
		goto j
	}
	m.ExcPending = 1
a:
	return 0
e:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < B {
		goto k
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
j:
	l = i(r)
	m.G0 = c
	d = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 11577240
	*I(p.Add(a, u(d))) = 0
	E = Fn9026(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if G != 1 {
		goto l
	}
	H = Fn9042(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 128
	goto i
l:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
g:
	o = 0
	goto h
}
func Fn64588(m *base.Module) int32 {
	var l u
	a := m.M
	var N, O, P, b, w, x, y, Q, R, f, z, A, S, T, g, B i
	var C, V, W, X, D, Y, Z, aa, ab, ac, ad, ae, E, c, af, F i
	var n, G, o, ag, ah, ai, aj, H, d, ak, K, q, L, r, al, am i
	var an, ao, e, ap i
	var h, aq, ar, as, at, s, au, av, aw, t, ax, ay, az, aA, aB, aC j
	_, _, _, _ = V, ah, ai, am
	N = 0
	O = m.G0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987788, 4))) = N
	P = m.G0
	b = P - 32
	w = b + 8
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = h
	x = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = h
	y = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	aq = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, 23987756, 0, 8))) = aq
	ar = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, 23987764, 0, 8))) = ar
	as = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, 23987772, 0, 8))) = as
	at = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, 23987780, 0, 8))) = at
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987828, 4))) = Q
	R = m.G0
	f = R - 32
	z = f + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = s
	A = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = s
	au = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, base.MemoryEA(m, 23987804, 0, 8))) = au
	av = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, 23987812, 0, 8))) = av
	aw = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, 23987820, 0, 8))) = aw
	S = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987884, 4))) = S
	T = m.G0
	g = T - 32
	B = g + 16
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = t
	C = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = t
	ax = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, 23987860, 0, 8))) = ax
	ay = *J(p.Add(a, u(B)))
	*J(p.Add(a, base.MemoryEA(m, 23987868, 0, 8))) = ay
	az = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, 23987876, 0, 8))) = az
	V = Fn9563(m, 23987756, 0)
	a = m.M
	W = Fn64649(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	D = Fn9012(m, 44)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *I(p.Add(a, k[2]))
	ab = Fn64589(m, D, aa, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	aj = 0
	*I(p.Add(a, k[38])) = ab
	*I(p.Add(a, k[35])) = aj
	H = 23987756
f:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, k[36]))
	ak = *I(p.Add(a, k[37]))
	K = 0
	q = d & 2147483647
	if q == 1 {
		goto g
	}
	L = d + -1
h:
	if q == 2147483647 {
		goto i
	}
	r = L
j:
	al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), base.Ui32(d), base.Ui32(r)))
	if d != al {
		goto f
	}
	if r != 0 {
		goto b
	}
	if ak != 0 {
		goto k
	}
	if -1 < d {
		goto b
	}
k:
	am = Fn9368(m, H, q)
	a = m.M
b:
	an = 0
	*I(p.Add(a, k[39])) = 27838
	*I(p.Add(a, k[40])) = an
	ao = m.G0
	e = ao - 16
	m.G0 = e
l:
	ap = Fn9091(m, e, 0)
	a = m.M
	if ap != 0 {
		goto l
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	m.G0 = e + 16
	*J(p.Add(a, k[41])) = aC + aB*1000000
	return 0
m:
	return -2
n:
	ai = *I(p.Add(a, k[42]))
	goto m
d:
	ae = 0
	*I(p.Add(a, k[35])) = ae
	E = 23987756
o:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, k[36]))
	af = *I(p.Add(a, k[37]))
	F = 0
	n = c & 2147483647
	if n == 1 {
		goto p
	}
	G = c + -1
q:
	if n == 2147483647 {
		goto r
	}
	o = G
s:
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(c), base.Ui32(o)))
	if c != ag {
		goto o
	}
	if o != 0 {
		goto c
	}
	if af != 0 {
		goto t
	}
	if -1 < c {
		goto c
	}
t:
	ah = Fn9368(m, E, n)
	a = m.M
c:
	goto n
a:
	return 0
e:
	ad = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = O
	Fn9018(m, D, 44)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
p:
	G = F
	goto q
r:
	o = F
	goto s
g:
	L = K
	goto h
i:
	r = K
	goto j
}
func Fn64974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, n, o, c, q, r, s, t, f, w, x, y, z, g, A i
	var B, C, D, h, E, F, G, H, k, K, L, N, O, P, Q, R i
	var S, T, b, U, V, W, l i
	var X, Y j
	_ = P
	d = m.G0
	if l0 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = Fn9478(m, e)
	a = m.M
	r = Fn52155(m, c, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4))) = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = Fn9478(m, f)
	a = m.M
	x = Fn52155(m, c, f, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = Fn9478(m, g)
	a = m.M
	B = Fn52155(m, c, g, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = B
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = Fn9478(m, h)
	a = m.M
	F = Fn52155(m, c, h, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = F
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = Fn9478(m, k)
	a = m.M
	L = Fn52155(m, c, k, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = L
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = V
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, v(u(b))+64)) = Y
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = W
	*I(p.Add(a, v(u(l0))+12)) = b + 84
c:
	l = base.B2i32(l0 == 0)
d:
	return l
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	if O != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = d
	P = Fn9042(m, i(X))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn52473(m, 536848)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	l = 1
	goto d
e:
	return 0
}
func Fn65755(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var az, b, f, aA, c, o, A, B, C, D, q, aB, r, aC, E, F i
	var aD, aE, G, H, K, L, N, O, P, aF, d, aG, g, Q, R, y i
	var S, T, aH, h, l, U, V, W, aI, s, aJ, X, t, w, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, z, aj, ak, al, am, an, aK i
	var ao i
	var ap, aq, e, ar, as, at, x, aL, aM, aN, aO, aP, aQ, aR, aS, aT j
	var aU, aV, aW, au, av, n, aw, ax, ay, aX, aY, aZ j
	az = m.G0
	b = az - 64
	m.G0 = b
	if l2 != -1 {
		e = l2
		goto g
	}
	ap = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))))
	if 0 < ap {
		goto h
	}
	aq = -1
i:
	e = aq
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	aA = m.G0
	c = aA - 64
	m.G0 = c
	if l4 == 1 {
		goto j
	}
	o = l3
k:
	ar = -1
	if e != ar {
		goto l
	}
	if o == 0 {
		x = ar
		goto m
	}
l:
	if o != 0 {
		goto n
	}
	as = 0
o:
	if e == -1 {
		goto p
	}
	at = 0
q:
	x = e + base.I64_extend_i32_u(o) + at
m:
	A = base.B2i32(v(x) < 262145) + base.B2i32(v(x) < 131073) + base.B2i32(v(x) < 16385)
	if f != 0 {
		goto r
	}
	D = 3
s:
	q = A*644 + D*28
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[43]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aB
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(q+i(k[44]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(q+i(k[45]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 14723296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aN
t:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aD
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aS
	aT = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = aT
	Fn65754(m, b+36, c, e, l3, l4, 0)
	a = m.M
	m.G0 = c + 64
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if aE != 1 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 27
u:
	G = *I(p.Add(a, v(u(l1))+4))
	if G == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = G
v:
	H = *I(p.Add(a, v(u(l1))+12))
	if H == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = H
w:
	K = *I(p.Add(a, v(u(l1))+8))
	if K == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = K
x:
	L = *I(p.Add(a, v(u(l1))+16))
	if L == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = L
y:
	N = *I(p.Add(a, v(u(l1))+20))
	if N == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = N
z:
	O = *I(p.Add(a, v(u(l1))+24))
	if O == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = O
A:
	P = *I(p.Add(a, v(u(l1))+28))
	if P == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = P
B:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	d = b + 8
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = aG
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8)))
	*J(p.Add(a, v(u(b))+8)) = aW
	switch l4 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		n = e
		g = l3
	}
c:
	if 536870912 < u(g) {
		goto d
	}
	if 536870912 < v(n) {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = g + base.I32_wrap_i64(n)
	if u(R) < 64 {
		goto E
	}
	y = 32 - base.I32_clz(R+-1)
F:
	if u(Q) < u(y) {
		goto G
	}
	S = y
H:
	h = S
I:
	if g == 0 {
		l = h
		goto a
	}
	aw = j(1) << (uint(base.I64_extend_i32_u(h)) % 64)
	ax = base.I64_extend_i32_u(g)
	if v(n+ax) <= v(aw) {
		l = h
		goto a
	}
	ay = aw + ax
	if 1073741823 < v(ay) {
		l = 30
		goto a
	}
	l = 32 - base.I32_clz(base.I32_wrap_i64(ay)+-1)
a:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	V = l + 1
	if u(U) < u(V) {
		goto J
	}
	W = V
K:
	*I(p.Add(a, v(u(d))+8)) = W
	aI = *I(p.Add(a, v(u(d))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	aJ = base.B2i32(5 < u(s))
	if u(aI-aJ) <= u(l) {
		t = s
		w = h
		goto e
	}
	if 5 < u(s) {
		goto L
	}
	X = 0
M:
	*I(p.Add(a, v(u(d))+4)) = l - X
	t = s
	w = h
e:
	Y = 10
	if u(Y) < u(w) {
		goto N
	}
	Z = Y
O:
	*I(p.Add(a, u(d))) = Z
	if l4 != 2 {
		goto f
	}
	if u(t+-3) < 4294967294 {
		goto f
	}
	aa = *I(p.Add(a, v(u(d))+8))
	ab = 24
	if u(aa) < u(ab) {
		goto P
	}
	ac = ab
Q:
	*I(p.Add(a, v(u(d))+8)) = ac
	ad = *I(p.Add(a, v(u(d))+4))
	ae = 24
	if u(ad) < u(ae) {
		goto R
	}
	af = ae
S:
	*I(p.Add(a, v(u(d))+4)) = af
b:
	aX = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aX
	an = 24
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+an)), 0, 4))) = aK
	ao = 16
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(b+an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ao)), 0, 8))) = aY
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(b+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aZ
	m.G0 = b + 64
	return
h:
	aq = ap
	goto i
j:
	o = 0
	goto k
n:
	as = 500
	goto o
p:
	at = as
	goto q
T:
	r = A * 644
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(r+i(k[44]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aO
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[43]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aC
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(r+i(k[45]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 14723296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aQ
	E = -131072
	if u(E) < u(f) {
		goto U
	}
	F = E
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0 - F
	goto t
r:
	if f < 0 {
		goto T
	}
	B = 22
	if u(f) < u(B) {
		goto W
	}
	C = B
X:
	D = C
	goto s
W:
	C = f
	goto X
U:
	F = f
	goto V
C:
	n = e
	g = 0
	goto c
D:
	if l3 != 0 {
		goto Y
	}
	au = e
Z:
	if e == -1 {
		goto aa
	}
	av = e
ab:
	n = av
	g = l3
	goto c
Y:
	au = 513
	goto Z
aa:
	av = au
	goto ab
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != -1 {
		h = T
		goto I
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	t = aH
	w = T
	goto e
E:
	y = 6
	goto F
G:
	S = Q
	goto H
J:
	W = U
	goto K
L:
	X = -1
	goto M
N:
	Z = w
	goto O
f:
	if 1 < u(aF) {
		goto b
	}
	if u(t+-6) < 4294967293 {
		goto b
	}
	ag = *I(p.Add(a, v(u(d))+8))
	ah = *I(p.Add(a, v(u(d))+12))
	ai = 4
	if u(ai) < u(ah) {
		goto ac
	}
	z = ai
ad:
	aj = 6
	if u(z) < u(aj) {
		goto ae
	}
	ak = aj
af:
	al = ak | 24
	if u(ag) < u(al) {
		goto ag
	}
	am = al
ah:
	*I(p.Add(a, v(u(d))+8)) = am
	goto b
P:
	ac = aa
	goto Q
R:
	af = ad
	goto S
ac:
	z = ah
	goto ad
ae:
	ak = z
	goto af
ag:
	am = ag
	goto ah
}
func Fn66049(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, H, o, J, q, d, r, e, K, s, L, t, f, w, g i
	var N, x, O, y, h, z, j, P, A, Q, B, k, C, c, D, E i
	var R, F, G, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b&15 != 0 {
		n = 0
		if b&1 == n {
			e = n
		} else {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			o = H & -4
			J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
			q = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
			if q < 0 {
				d = J
			} else {
				d = q
			}
			r = 1
			e = d + i(u((base.I32_clz(d|r)^31)*9+73)>>6) + r
		}
		if b&2 == 0 {
			g = e
		} else {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			s = K & -4
			L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
			t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
			if t < 0 {
				f = L
			} else {
				f = t
			}
			w = 1
			g = e + f + i(u((base.I32_clz(f|w)^31)*9+73)>>6) + w
		}
		if b&4 == 0 {
			j = g
		} else {
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			x = N & -4
			O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
			y = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
			if y < 0 {
				h = O
			} else {
				h = y
			}
			z = 1
			j = g + h + i(u((base.I32_clz(h|z)^31)*9+73)>>6) + z
		}
		if b&8 == 0 {
			c = j
		} else {
			P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			A = P & -4
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
			B = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
			if B < 0 {
				k = Q
			} else {
				k = B
			}
			C = 1
			c = j + k + i(u((base.I32_clz(k|C)^31)*9+73)>>6) + C
		}
	} else {
		c = 0
	}
	D = *I(p.Add(a, v(u(l0))+4))
	if D&1 == 0 {
		l = c
	} else {
		E = D & -2
		R = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
		F = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 15, 1))))
		if F < 0 {
			G = R
		} else {
			G = F
		}
		l = G + c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(l))
	return l
}
func Fn66189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, c, d, b, ae, z, af, A, ag, C, ah, ai, aj, f, n, D i
	var e, ak, h, al, E, am, F, o, q, r, G, H, K, L, N, s i
	var O, P, an, g, ao, ap, t, Q, aq, R, ar, k, l, T, as, V i
	var at, W i
	var w, X, x, au, av, aw, y, Y, Z, aa, ab, ax, ac, ay, az j
	_ = al
	ad = m.G0
	c = ad - 32
	m.G0 = c
	w = base.I64_extend_i32_u(i(14735408))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	d = base.I32_wrap_i64(X)
	x = j(v(X) >> 32)
	b = base.I32_wrap_i64(x)
	if u(b) < 9 {
		goto h
	}
	if u(b) < 1025 {
		goto i
	}
	au = Fn66367(m, w, d, b)
	a = m.M
	aa = au
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aj = *I(p.Add(a, v(u(l1))+4))
	ab = (aa + x) * 3432918353
	ax = j(*U(p.Add(a, v(u(l1))+8)))
	ac = 32
	f = (aj + -1) & base.I32_wrap_i64(j(v((ab&4294967295^ax^j(v(ab)>>(uint(ac)%64)))*-7046029254386353131)>>(uint(ac)%64)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ai+f<<2)), 0, 4)))
	D = n & 1
	if n == 0 {
		goto b
	}
	if D != 0 {
		goto b
	}
	e = n
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	al = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	E = h
m:
	if E != b {
		goto c
	}
	am = *I(p.Add(a, v(u(e))+8))
	if h < 0 {
		goto n
	}
	F = e + 8
o:
	o = 0
	if b == o {
		s = o
		goto d
	}
	q = F
	r = d
	G = b
p:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if H != K {
		goto q
	}
	L = 1
	N = G + -1
	if N != 0 {
		q = q + L
		r = r + L
		G = N
		goto p
	}
	s = o
d:
	if s != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
e:
	m.G0 = c + 32
	return
f:
	aa = Z
	goto j
a:
	Y = (y + w) * 3432918353
	Z = j(v(Y)>>32) ^ Y
	goto f
h:
	if u(b) < 4 {
		goto r
	}
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+b+-4)), 0, 4))))
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	y = av<<(uint(base.I64_extend_i32_u(b<<3+-32))%64) | aw
	goto a
i:
	ae = Fn66368(m, d, b)
	a = m.M
	y = base.I64_extend_i32_u(ae)
	goto a
r:
	if b == 0 {
		Z = w
		goto f
	}
	z = i(u(b) >> 1)
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 1))))
	A = 3
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	C = b + -1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 1))))
	y = base.I64_extend_i32_u(i(j(i(j(af<<(uint(z<<(uint(A)%32))%32))|j(ag))) | j(ah<<(uint(C<<(uint(A)%32))%32))))
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = 0
	goto e
b:
	if D == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = x
	*I(p.Add(a, v(u(c))+16)) = d
	if d != 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+16)) = 9359917
s:
	P = 8
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ay
	az = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = az
	an = m.G0
	g = an - 16
	m.G0 = g
	ao = *I(p.Add(a, v(u(l1))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+f<<2)), 0, 4)))
	t = ap + -1
	Fn66262(m, g+P, t, c)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Q == 0 {
		goto t
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	k = Q
	l = aq
u:
	if l3 == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = l
	*I(p.Add(a, u(l3))) = k
v:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if k != T {
		goto w
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 6, 1))))
	if l == as {
		W = 0
		goto x
	}
w:
	V = 24
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k+l&255*V+V)), 0, 4)))
	W = at
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = W
	m.G0 = g + 16
	goto e
c:
	O = *I(p.Add(a, u(e)))
	if O != 0 {
		e = O
		goto k
	}
	goto g
l:
	E = ak
	goto m
n:
	F = am
	goto o
q:
	s = H - K
	goto d
t:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 6, 1))))
	k = R
	l = ar
	goto u
}
func Fn66484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, c, b, f, k, l, n, e, g, y, z, o, q, r, d, A i
	var s, B, C, t, D, h, j, E, w i
	x = m.G0
	c = x - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b < 1 {
		goto c
	}
	f = b
	k = l0
d:
	l = f + -1
	n = l << 2
	e = k
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+n)), 20, 4)))
	if g == 0 {
		goto f
	}
	if u(g) < u(l1) {
		e = g
		goto e
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 4))) = e
	if 1 < u(f) {
		f = l
		k = e
		goto d
	}
c:
	if b != 0 {
		goto g
	}
	o = 0
h:
	if l1 != o {
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if q == 0 {
		goto a
	}
	r = q
	d = 20
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2+d+-20)), 0, 4)))
	s = A + d
	B = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if B != l1 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, u(s))) = C
	t = r + -1
	if t != 0 {
		r = t
		d = d + 4
		goto j
	}
a:
	if b < 1 {
		goto b
	}
	h = b + 1
	j = b<<2 + l0 + 16
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if E != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -2
	w = h + -1
	if 1 < u(w) {
		h = w
		j = j + -4
		goto k
	}
b:
	m.G0 = c + 16
	return
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	o = z
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 62718
	*I(p.Add(a, u(c))) = 445400
	Fn66502(m, 3, 517768, 188, 195844, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	return
}
func Fn66537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, G, f, g, l, J, n, K, L, o, N, O, P, q, r i
	var s, t, Q, R, w, S, T, x, U, V, y, W, z, e, X, A i
	var Y, C, Z, D, aa, E, F, ab, ac, ad, ae, af i
	c = l2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	if d < 14 {
		O = i(*H(p.Add(a, v(u(l0))+v(k[46]))))
		P = i(j(O) | j(l3<<(uint(d)%32)))
		*H(p.Add(a, v(u(l0))+v(k[46]))) = h(P)
		q = d + 3
	} else {
		G = i(*H(p.Add(a, v(u(l0))+v(k[46]))))
		f = i(j(G) | j(l3<<(uint(d)%32)))
		*H(p.Add(a, v(u(l0))+v(k[46]))) = h(f)
		g = *I(p.Add(a, v(u(l0))+20))
		l = 1
		*I(p.Add(a, v(u(l0))+20)) = g + l
		J = *I(p.Add(a, v(u(l0))+8))
		*B(p.Add(a, base.MemoryEA(m, v(u(g+J)), 0, 1))) = b(f)
		n = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = n + l
		K = *I(p.Add(a, v(u(l0))+8))
		L = i(*B(p.Add(a, v(u(l0))+v(k[47]))))
		*B(p.Add(a, base.MemoryEA(m, v(u(n+K)), 0, 1))) = b(L)
		o = *I(p.Add(a, v(u(l0))+v(k[48])))
		N = i(u(l3&65535) >> (uint(16-o) % 32))
		*H(p.Add(a, v(u(l0))+v(k[46]))) = h(N)
		q = o + -13
	}
	*I(p.Add(a, v(u(l0))+v(k[48]))) = q
	r = *I(p.Add(a, v(u(l0))+v(k[48])))
	if r < 9 {
		if r < 1 {
		} else {
			x = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = x + 1
			U = *I(p.Add(a, v(u(l0))+8))
			V = i(*B(p.Add(a, v(u(l0))+v(k[46]))))
			*B(p.Add(a, base.MemoryEA(m, v(u(x+U)), 0, 1))) = b(V)
		}
	} else {
		s = *I(p.Add(a, v(u(l0))+20))
		t = 1
		*I(p.Add(a, v(u(l0))+20)) = s + t
		Q = *I(p.Add(a, v(u(l0))+8))
		R = i(*B(p.Add(a, v(u(l0))+v(k[46]))))
		*B(p.Add(a, base.MemoryEA(m, v(u(s+Q)), 0, 1))) = b(R)
		w = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = w + t
		S = *I(p.Add(a, v(u(l0))+8))
		T = i(*B(p.Add(a, v(u(l0))+v(k[47]))))
		*B(p.Add(a, base.MemoryEA(m, v(u(w+S)), 0, 1))) = b(T)
	}
	y = 0
	*H(p.Add(a, v(u(l0))+v(k[46]))) = h(y)
	W = *I(p.Add(a, v(u(l0))+v(k[48])))
	*I(p.Add(a, v(u(l0))+v(k[48]))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5824, 4))) = (W+-1)&7 + 1
	z = *I(p.Add(a, v(u(l0))+20))
	e = 1
	*I(p.Add(a, v(u(l0))+20)) = z + e
	X = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+X)), 0, 1))) = b(c)
	A = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = A + e
	Y = *I(p.Add(a, v(u(l0))+8))
	C = 8
	Z = i(u(c) >> (uint(C) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+Y)), 0, 1))) = b(Z)
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = D + e
	aa = *I(p.Add(a, v(u(l0))+8))
	E = c ^ 65535
	*B(p.Add(a, base.MemoryEA(m, v(u(D+aa)), 0, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = F + e
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = i(u(E) >> (uint(C) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+ab)), 0, 1))) = b(ac)
	if c == 0 {
	} else {
		if c == 0 {
		} else {
			ad = *I(p.Add(a, v(u(l0))+8))
			ae = *I(p.Add(a, v(u(l0))+20))
			base.MemoryCopy(m, ad+ae, l1, c)
		}
	}
	af = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = af + c
	return
}
