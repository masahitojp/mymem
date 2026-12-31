package p230

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p229"
	"sync/atomic"
	p "unsafe"
)

func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, A, d, g, l, n, r, s, e, B, C, D, E, F, G i
	var t, c, o, q, J, K, L, h, w, x, y, N, O, P, z, j i
	var Q, k i
	f = 0
	if l2 == f {
		k = f
		goto c
	}
	if l5 == 0 {
		k = f
		goto c
	}
	b = Fn4783(m, 124)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		k = f
		goto c
	}
	d = l2
	g = 0
h:
	if l3 == g {
		goto i
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4)))
	if l <= l1 {
		goto f
	}
	if l1 < 1 {
		goto f
	}
	if 0 < l {
		goto b
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if n|l < 0 {
		goto b
	}
	r = 0
	if base.B2i32(n < l0)&(base.B2i32(r < l0)&base.B2i32(r < n)) != 0 {
		goto b
	}
	s = 0
	e = Fn3730(m, 8, 531720, 1001)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		j = s
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	*I(p.Add(a, u(e))) = d
	C = Fn4792(m, b, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	Fn3734(m, e, 531720, 1006)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = s
d:
	Fn4796(m, b, 125)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = j
c:
	return k
a:
	return 0
i:
	Fn4800(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	t = -1
k:
	c = 0
	o = 0
l:
	if t == c {
		j = 1
		goto d
	}
	q = 0
	if b == q {
		h = q
		goto e
	}
	if c < 0 {
		h = q
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if J <= c {
		h = 0
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+c<<2)), 0, 4)))
	h = L
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 2))))
	if l4 != 0 {
		goto m
	}
	y = 65535
	if x&y == o&y {
		z = o
		goto g
	}
m:
	N = *I(p.Add(a, u(w)))
	O = Fn4792(m, l5, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 1 <= O {
		z = x
		goto g
	}
	j = 0
	goto d
b:
	d = d + 40
	g = g + 1
	goto h
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = G
	goto k
g:
	c = c + 1
	o = z
	goto l
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32) int32 {
	a := m.M
	var o, e, q, f, r, b, s, t, w, x, g, y, j, c, z, k i
	var A, B, C, l, D, n, E, F, G, d i
	_, _ = s, F
	o = l6
	e = Fn673(m, l0, l1, l2, l3, l4, l5, l15, l16, l18, l19, l21, l22, l23, l26, l27, l28, l29, l31)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 1 {
		d = e
		goto b
	}
	f = Fn126(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l31)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2616, 4))) = f
	if f != 0 {
		goto e
	}
	s = Fn635(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l31))) = 0
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 527452, 603, 216103)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 524308, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return -2
b:
	return d
a:
	return 0
e:
	j = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2656, 4))) = j
	*H(p.Add(a, v(u(b))+32)) = h(o)
	*I(p.Add(a, v(u(b))+8)) = j
	switch l2 + -65277 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	if l2 != 131071 {
		goto f
	}
	c = 9373532
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2684, 4))) = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = m.T0[z].(func(*base.Module, i, i, i, i, i, i, i, i, i, i, i, i, i) i)(m, b, l5, l9, l10, l11, l12, l13, l14, l15, l16, l17, l18, l19)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 1 {
		d = 1
		goto b
	}
	n = k
h:
	E = *I(p.Add(a, u(l31)))
	F = Fn635(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(l31))) = 0
	d = n
	goto b
d:
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 527452, 622, 216103)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 20, 786691, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = -2
	goto h
c:
	c = 9373044
	goto g
f:
	if l2 != 256 {
		goto d
	}
	goto c
	goto c
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, e, F, k, G, c, K, s, L, N, O, l, g, P, t, Q i
	var R, S, w, T, U, x, y, z, V, d, W, X, Y, A, C, f i
	var n, o, q, D, Z, r, aa, ab, ac, j i
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if F != 0 {
		goto b
	}
	k = 0
	G = *I(p.Add(a, v(u(l0))+176))
	c = Fn921(m, G, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		j = k
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+176))
	if s == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	N = *I(p.Add(a, v(u(l0))+168))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	base.MemoryCopy(m, L, O, s)
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 292, 4)))
	if l1 == 0 {
		goto h
	}
	P = *I(p.Add(a, v(u(l0))+36))
	if P == 256 {
		goto i
	}
	t = 1
j:
	Q = *I(p.Add(a, v(u(l0))+176))
	if t+g == Q {
		goto d
	}
k:
	Fn915(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = k
c:
	m.G0 = e + 16
	return j
b:
	j = 0
	goto c
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	S = i(*B(p.Add(a, v(u(l))+288)))
	*B(p.Add(a, u(c))) = b(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l1
	*I(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+12)) = 0
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 296, 2))))
	*H(p.Add(a, v(u(c))+8)) = h(w)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	x = 1
	y = w<<(uint(x)%32) - l1
	*B(p.Add(a, v(u(e))+15)) = b(y)
	z = 8
	V = i(u(y) >> (uint(z) % 32))
	*B(p.Add(a, v(u(e))+14)) = b(V)
	d = Fn124(m, e+z, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	Fn915(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	R = *I(p.Add(a, v(u(l0))+176))
	if g+12 != R {
		goto k
	}
	goto d
i:
	t = 3
	goto j
l:
	Y = *I(p.Add(a, v(u(l0))+924))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 276, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		goto m
	}
	n = C
	q = 0
	f = n
	o = q
n:
	if f == 0 {
		goto o
	}
	D = Fn9463(m, f, d, 8)
	a = m.M
	if D < 1 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	if o != 0 {
		goto e
	}
m:
	*I(p.Add(a, u(A))) = d
	r = d
f:
	if r != 0 {
		j = x
		goto c
	}
	Fn915(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn125(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = d
	r = d
	goto f
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	goto e
p:
	if D == 0 {
		r = 0
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	n = Z
	q = f
	f = n
	o = q
	goto n
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, q, r, s, h, t, w, x, d, k, y, z, A, B i
	var l, C, D, E, e, F, G, H, n, K, L, f, N, c i
	var O, P j
	o = m.G0
	b = o - 16
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
c:
	if l0 != 0 {
		goto d
	}
	c = 0
b:
	m.G0 = b + 16
	return c
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if q != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531277, 340, 261629)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 32, 121, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -2
	goto b
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w != 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto h
	}
g:
	d = 0
	k = Fn1261(m, l0, 3, l1, l2, d, d, 1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k < 1 {
		c = k
		goto b
	}
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if z != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531277, 348, 261629)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 32, 120, l, l)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = -1
		goto b
	}
a:
	return 0
i:
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	e = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e < 1 {
		goto j
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	P = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	*J(p.Add(a, v(u(l0))+64)) = O + P
j:
	G = *I(p.Add(a, v(u(l0))+8))
	if G != 0 {
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+12))
	if H == 0 {
		f = e
		goto l
	}
k:
	n = 0
	K = Fn1261(m, l0, 131, l1, l2, n, n, e, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
l:
	if l3 == 0 {
		c = f
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = N
	c = f
	goto b
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, r, s, h, t, w, x, d, y, z, k, A, B, e, C i
	var l, n, o, q, f, c i
	var D, E, F, G, K, L j
	_ = t
	switch l1 + -2 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 8:
		goto b
	case 6:
		goto f
	case 7:
		goto g
	case 9, 10:
		c = 1
		goto a
	default:
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch l1 + -100 {
	case 0:
		goto h
	case 1, 2, 3:
		goto b
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	if u(l1+-91) < 2 {
		goto k
	}
	if l1 != 123 {
		goto b
	}
	g = 0
	if l2 != 2 {
		c = g
		goto a
	}
	if l3 == 0 {
		c = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	return 1
a:
	return c
b:
	c = 0
	goto a
h:
	e = 0
	if l2 != 2 {
		c = e
		goto a
	}
	if l3 == 0 {
		c = e
		goto a
	}
	base.MemoryFill(m, b, i(0), i(112))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	switch C + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		f = 0
	}
o:
	if f == 0 {
		c = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 1
	return f
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	return i(u(B)>>11) & 1
k:
	z = *I(p.Add(a, v(u(l0))+20))
	if z == 0 {
		goto b
	}
	k = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	A = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = A
	return k
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l2
	return 1
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	return y
j:
	x = *I(p.Add(a, v(u(l0))+20))
	if x != 0 {
		goto p
	}
	return -1
i:
	r = *I(p.Add(a, v(u(l0))+24))
	if r == 0 {
		goto q
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s == 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+36))
	if h < 0 {
		goto d
	}
	t = Fn9096(m, h)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+28)) = 0
q:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+20)) = 1
	base.MemoryFill(m, b, i(0), i(116))
	return 1
p:
	d = *I(p.Add(a, v(u(l0))+36))
	if l3 == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	return d
c:
	f = 1
	goto o
n:
	base.MemoryCopy(m, b, l3, i(112))
	goto c
m:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	n = 24
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l3+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = G
	o = 16
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l3+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = K
	q = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l3+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = L
	goto c
l:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = D
	l = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = E
	goto c
}
func Fn2760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, l, c, n, o, q, r, g, d, s, b, t, w, x, h, y i
	var z, A, B, C, D, j, E, F, G, H, J, K, L, N, O, P i
	var Q, R, e, S, k i
	_, _ = F, O
	f = Fn2755(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn4367(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if l3 == 0 {
		goto d
	}
	o = Fn4368(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	k = 0
e:
	return k
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 528027, 507, 155234)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 786691, e, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = e
	goto e
c:
	g = 0
	d = Fn4418(m, l0, l1, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	b = Fn3730(m, d, 528027, 483)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 528027, 485, 155234)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 786691, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
d:
	Fn4369(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
g:
	z = Fn4418(m, l0, l1, b, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	Fn3734(m, b, 528027, 491)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 528027, 492, 155234)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 786691, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
h:
	F = Fn3970(m, l0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn3734(m, b, 528027, 496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn4415(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = l1
	L = Fn4396(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn2406(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return L
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, w, b, n, x, y, f, z, A, B, h, C, o, d, D, j i
	var q, E, k, F, r, s, G, g, H, J, l, K, L, t, N, O i
	var P, Q, e i
	c = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = c
	*I(p.Add(a, v(u(b))+68)) = c
	*I(p.Add(a, v(u(b))+60)) = c
	if l0 == c {
		e = c
		goto b
	}
	n = b + 60
	if n == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = y
e:
	f = 0
	z = *I(p.Add(a, v(u(b))+60))
	A = Fn4148(m, b, 50, z, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = f
		goto b
	}
	h = Fn1086(m, l0, b+68)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h < 1 {
		e = f
		goto b
	}
	o = *I(p.Add(a, v(u(b))+68))
	if o == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, v(u(b))+64)) = h
	*I(p.Add(a, v(u(b))+72)) = o
	d = Fn2407(m, b+76, 831768, 256934, b, 135, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	l = 0
c:
	K = Fn2904(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+76)) = K
	t = l
g:
	N = *I(p.Add(a, v(u(b))+68))
	Fn3736(m, N, h, 520500, 112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2384(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+76))
	e = Q
b:
	m.G0 = b + 80
	return e
a:
	return 0
f:
	j = 0
	if d == j {
		k = j
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if q == 0 {
		k = j
		goto d
	}
	E = Fn4797(m, q)
	a = m.M
	k = E
d:
	if k != 0 {
		g = d
		goto h
	}
	Fn2384(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	s = Fn2407(m, b+76, 831768, 256934, r, 135, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == 0 {
		l = r
		goto c
	}
	g = s
h:
	H = Fn2340(m, g, b+72, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		t = g
		goto g
	}
	l = g
	goto c
}
func Fn3284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, q, r, s, t, w, x, f, j, y, z, g, A, d, h i
	var B, k, C, D, E, F, G, l, H, n, J, K, b, L, c i
	if l0 == 0 {
		goto c
	}
	Fn3353(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if q == 0 {
		goto e
	}
	switch l1 + -2 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = r
i:
	if j != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 525369, 50, 85750)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 134, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = g
d:
	if l0 == 0 {
		c = b
		goto b
	}
	if 0 < b {
		c = b
		goto b
	}
	Fn3353(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	c = b
b:
	return c
j:
	n = *I(p.Add(a, v(u(d))+20))
	if n == 0 {
		c = h
		goto b
	}
	J = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
	goto d
c:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 525369, 87, 85750)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 150, l, l)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = -2
		goto d
	}
a:
	return 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if d == 0 {
		goto c
	}
	h = 1
	switch l1 + -2 {
	case 0:
		goto k
	default:
		c = h
		goto b
	case 2:
		goto l
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = f
	j = f
	goto i
h:
	w = Fn2989(m, e, 3, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto f
g:
	s = Fn2989(m, e, 132, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto f
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if E != 0 {
		goto j
	}
	goto c
l:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if B == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(d))+28))
	if k == 0 {
		c = h
		goto b
	}
	C = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = C
	goto d
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, f, r, s, t, w, g, x, b, c, y, z, A, B, h i
	var C, j, D, d, e, E, k, l, F, G, n, H, J i
	if l0 == 0 {
		goto c
	}
	if l1|l3 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 523578, 1336, 313344)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 786690, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == l4 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523578, 1340, 313344)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 15, 129, g, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = 0
	y = base.B2i32(b == c)
	if l3 == c {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
f:
	z = *I(p.Add(a, v(u(l0))+8))
	if z != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 523578, 1355, 313344)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
g:
	if l1 == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = D
	l = j
i:
	if u(b) <= u(k) {
		goto j
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 523578, 1372, 313344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 15, 116, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
b:
	return 1
h:
	d = b + (base.B2i32(l4 == 4) | y)
	e = Fn3730(m, d, 523578, 1363)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*I(p.Add(a, u(l1))) = e
	k = d
	l = e
	goto i
j:
	if b == c {
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, l, J, b)
	goto b
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, w, x, h, y, z, A, k, B, C, D, c, d, E i
	var F, G, H, l, e, K, f, L, g, n, N, o, q, O, r, P i
	var Q i
	var R, S j
	_ = Q
	b = Fn3934(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 529502, 362, 387001)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 786690, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 529502, 367, 387001)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 786691, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	D = Fn9564(m, C)
	a = m.M
	if D != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if c != 0 {
		goto f
	}
	d = Fn3731(m, 200, 529502, 375)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = d
	if d == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = 10
	f = d
c:
	L = *I(p.Add(a, v(u(b))+28))
	g = f + L*20
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = R
	n = 16
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 4))) = N
	o = 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 8))) = S
	q = 1
	O = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = O + q
	r = q
g:
	P = *I(p.Add(a, v(u(b))+16))
	Q = Fn9562(m, P)
	a = m.M
	return r
b:
	r = 0
	goto g
f:
	F = *I(p.Add(a, v(u(b))+28))
	if F != c {
		G = *I(p.Add(a, v(u(b))+24))
		f = G
		goto c
	}
	H = *I(p.Add(a, v(u(b))+24))
	l = c + 10
	e = Fn3733(m, H, l*20, 529502, 384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = l
	*I(p.Add(a, v(u(b))+24)) = e
	f = e
	goto c
}
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, l, n, D, o, e, E, F, g, d, q, h, G, b, H i
	var r, K, s, L, t, N, O, w, P, Q, R, S, k, x, y, z i
	var A, f i
	var T, U j
	C = m.G0
	c = C - 32
	m.G0 = c
	l = 58
	n = Fn9470(m, l1, l)
	a = m.M
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if D == l {
		goto e
	}
	o = 0
f:
	if o == 0 {
		goto g
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	*J(p.Add(a, v(u(c))+20)) = -4294967296
	E = Fn1588(m, l1, 58, e, 1631, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if E == 0 {
		f = e
		goto a
	}
	g = *I(p.Add(a, v(u(c))+20))
	d = *I(p.Add(a, v(u(c))+24))
	if d != -1 {
		goto i
	}
	if g != 16 {
		f = e
		goto a
	}
j:
	T = *J(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = U
d:
	f = 16
a:
	m.G0 = c + 32
	return f
c:
	if d < 0 {
		goto j
	}
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, c+4, d)
k:
	y = l0 + d
	z = 16 - g
	if z == 0 {
		goto l
	}
	base.MemoryFill(m, y, i(0), z)
l:
	if g == d {
		goto d
	}
	A = g - d
	if A == 0 {
		goto d
	}
	base.MemoryCopy(m, y-g+16, c+4+d, A)
	goto d
g:
	h = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	H = Fn5321(m, l0, b+12)
	a = m.M
	if H == h {
		k = h
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != 46 {
		k = h
		goto b
	}
	s = 1
	*I(p.Add(a, v(u(b))+12)) = r + s
	L = Fn5321(m, l0+s, b+12)
	a = m.M
	if L == 0 {
		k = h
		goto b
	}
	t = *I(p.Add(a, v(u(b))+12))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if N != 46 {
		k = h
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = t + 1
	O = Fn5321(m, l0+2, b+12)
	a = m.M
	if O == 0 {
		k = h
		goto b
	}
	w = *I(p.Add(a, v(u(b))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if P != 46 {
		k = h
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = w + 1
	Q = Fn5321(m, l0+3, b+12)
	a = m.M
	if Q == 0 {
		k = h
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	k = base.B2i32(S == 0)
b:
	m.G0 = b + 16
	if k != 0 {
		goto m
	}
	x = h
n:
	f = x
	goto a
e:
	o = n
	goto f
h:
	return 0
i:
	if g == 16 {
		f = e
		goto a
	}
	q = *I(p.Add(a, v(u(c))+28))
	if 3 < q {
		f = e
		goto a
	}
	switch q + -2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if d == 0 {
		f = e
		goto a
	}
	if g == d {
		f = e
		goto a
	}
	goto c
p:
	if g <= 0 {
		goto c
	}
	f = e
	goto a
o:
	if d == 0 {
		goto c
	}
	if g == d {
		goto c
	}
	f = e
	goto a
m:
	x = 4
	goto n
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, f, s, t, w, g, x, y, z, A, C, D, E, h i
	var F, G, H, J, j, k, d, l, n, b, c, e i
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if o&8 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 525066, 498, 377027)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 114, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
e:
	if l5 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
b:
	e = 1
c:
	return e
a:
	return 0
f:
	if u(l5) <= u(l3) {
		goto g
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 525066, 508, 377027)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 106, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 525066, 513, 377027)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 102, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
	G = i(*B(p.Add(a, v(u(l0))+80)))
	if G&2 != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+84))
	if H == 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+100))
	if J == 0 {
		d = l5
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l5+-1)), 0, 1))))
	if u(j) < u(l5) {
		goto i
	}
	return 0
d:
	l = 0
	n = *I(p.Add(a, v(u(l0))+104))
	if u(d) < u(n) {
		e = l
		goto c
	}
	b = d - n
	*I(p.Add(a, u(l2))) = b
	c = *I(p.Add(a, v(u(l0))+96))
	if c == 0 {
		goto b
	}
	if u(b) < u(c) {
		e = l
		goto c
	}
	*I(p.Add(a, u(l2))) = b - c
	*I(p.Add(a, v(u(l0))+88)) = l1 + b - c
	goto b
i:
	k = l5 + (j ^ -1)
	*I(p.Add(a, u(l2))) = k
	d = k
	goto d
}
func Fn6831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, h, s, t, f, w, d, x, y, j, e i
	var z, A, C, D, k, E, F, G, H, J, K, L, N, O, P, g i
	var Q, R, c i
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch n {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = 0
	}
b:
	m.G0 = b + 16
	return c
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l1 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	c = 1
	goto b
d:
	o = i(*B(p.Add(a, v(u(l0))+12)))
	q = Fn6832(m, l0, l1, l2, l3, o&1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
a:
	return 0
f:
	if u(h) <= u(l3) {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527936, 228, 368774)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 106, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f
	goto b
g:
	d = 0
	x = Fn6832(m, l0, d, b+12, d, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = Fn3739(m, j, 527936, 233)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	A = Fn6832(m, l0, e, b+12, j, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	g = 0
c:
	Q = *I(p.Add(a, v(u(b))+12))
	Fn3742(m, e, Q, 527936, 252)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = g
	goto b
h:
	D = *I(p.Add(a, v(u(l0))+16))
	if D != 1 {
		goto i
	}
	k = 0
	E = *I(p.Add(a, v(u(l0))+32))
	F = *I(p.Add(a, v(u(b))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	H = *I(p.Add(a, v(u(l0))+24))
	J = *I(p.Add(a, v(u(l0))+28))
	K = *I(p.Add(a, v(u(l0))+20))
	L = *I(p.Add(a, u(l0)))
	N = Fn3299(m, l1, E, e, F, G, H, J, K, L, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		g = k
		goto c
	}
i:
	P = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = P
	g = 1
	goto c
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, w, x, y, l, z, n, A, B, e, g, C, o, f, q, D i
	var E, F, G, h, H, J, r, K, b, L, N, O, P, Q, R, S i
	var c, s, T, U, t, V, j, W, X, d i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w != 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 527889, 477, 368613)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 128, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if n != 0 {
		goto h
	}
	e = 0
i:
	if l1 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	return 1
a:
	return 0
h:
	A = Fn2058(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = i(u(A+7) >> 3)
	goto i
j:
	g = 0
	C = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if o == 0 {
		d = g
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if f == 0 {
		d = g
		goto b
	}
	q = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if D != 1 {
		h = q
		goto d
	}
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F != 1 {
		h = q
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = base.B2i32(G == 0)
d:
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r == -1 {
		goto c
	}
	if r == i(u(J)>>12)&1 {
		goto c
	}
	if h != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+4))
	b = Fn1988(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		d = g
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+12))
	if N != 1 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	*I(p.Add(a, v(u(b))+36)) = O | 4096
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(b))+56)) = P + 1
	c = b
e:
	if u(l3) < u(e) {
		goto l
	}
	s = e
m:
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	t = Fn2029(m, l1, s, U, c, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t < 1 {
		j = 0
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	j = 1
n:
	W = *I(p.Add(a, v(u(l0))+4))
	if c == W {
		d = j
		goto b
	}
	Fn1987(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = j
b:
	return d
c:
	S = *I(p.Add(a, v(u(l0))+4))
	c = S
	goto e
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	*I(p.Add(a, v(u(b))+36)) = Q & -4097
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(b))+56)) = R + 1
	c = b
	goto e
l:
	s = l3
	goto m
}
func Fn7313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, d, q, h, r, s, j, t, w, k, x, y, l, z, e i
	var A, B, C, D, f, n, E, F, g, G, H, J, K, b i
	o = m.G0
	c = o - 16
	m.G0 = c
	d = 1
	if l1 == 0 {
		b = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q == 0 {
		b = d
		goto b
	}
	h = Fn3819(m, l1, 357103)
	a = m.M
	if h == 0 {
		goto e
	}
	r = Fn3822(m, h, l0+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
e:
	j = Fn3819(m, l1, 366773)
	a = m.M
	if j == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	t = Fn3847(m, j, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(c))+12))
	if u(k) < 2097152 {
		goto f
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 521300, 474, 132748)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 217, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	b = 0
b:
	m.G0 = c + 16
	return b
a:
	return 0
d:
	e = Fn3819(m, l1, 30181)
	a = m.M
	if e == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	C = Fn7314(m, l0, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
g:
	f = Fn3819(m, l1, 299278)
	a = m.M
	if f == 0 {
		b = d
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if u(n) < 513 {
		goto h
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 521300, 497, 132748)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 111, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = g
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = k
	goto d
h:
	H = *I(p.Add(a, v(u(f))+8))
	J = Fn7322(m, l0+708, l0+28, H, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = d
		goto b
	}
	goto c
	goto c
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, b, e, f, g, h, j, k, l, n, o, d i
	c = 11
	switch l2 + -1094 {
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
	default:
	}
	switch l2 + -672 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
	switch l2 + -3 {
	case 0:
		a = c
		b = 9683142
		goto a
	case 1:
		goto n
	default:
	}
	if l2 == 64 {
		goto o
	}
	if l2 == 95 {
		goto p
	}
	if l2 == 117 {
		goto q
	}
	if l2 != 257 {
		d = -1
		goto b
	}
	a = c
	b = 9683285
a:
	e = 0
	f = Fn6995(m, l0, l1)
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		d = e
		goto b
	}
	h = Fn6994(m, l0, -1)
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		d = e
		goto b
	}
	k = Fn6986(m, l0, -1, b, a)
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		d = e
		goto b
	}
	n = Fn6996(m, l0, l1)
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	d = base.B2i32(n != 0)
b:
	return d
n:
	a = c
	b = 9683153
	goto a
i:
	a = c
	b = 9683274
	goto a
h:
	a = c
	b = 9683263
	goto a
g:
	a = c
	b = 9683252
	goto a
f:
	a = c
	b = 9683241
	goto a
e:
	a = c
	b = 9683230
	goto a
d:
	a = c
	b = 9683219
	goto a
l:
	a = c
	b = 9683208
	goto a
k:
	a = c
	b = 9683197
	goto a
j:
	a = c
	b = 9683186
	goto a
m:
	a = c
	b = 9683175
	goto a
o:
	a = c
	b = 9683164
	goto a
p:
	a = 7
	b = 9683304
	goto a
q:
	a = 8
	b = 9683296
	goto a
c:
	return 0
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, h, s, e, t, w, x, y, f, z, A, C, j, d i
	var k, l, n, o, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, g i
	q = m.G0
	c = q - 48
	m.G0 = c
	if l2 != 0 {
		h = l2
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = r
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = Fn2612(m, s, l1, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 528226, 475, 447939)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn2574(m, 57, 122, 483470, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = c + 48
	return g
e:
	f = Fn7643(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f < 1 {
		goto f
	}
	A = Fn7674(m, l0, 0, l1, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	j = 49
	d = 0
g:
	k = l1 + d
	l = l0 + 96 + d
	if j == d {
		goto h
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		goto i
	}
	o = d
j:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(D)
	E = Fn9478(m, k)
	a = m.M
	if u(E+o) < 50 {
		goto k
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 528226, 490, 447939)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	Fn2574(m, 57, 122, 330729, c+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	Fn2603(m, e)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = 0
		goto b
	}
a:
	return 0
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn2603(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = f
	*I(p.Add(a, v(u(l0))+88)) = e
	Q = i(*B(p.Add(a, v(u(l0))+16)))
	R = Q | 4
	*B(p.Add(a, v(u(l0))+16)) = b(R)
	g = 1
	goto b
f:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 528226, 483, 447939)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn2574(m, 57, 174, 173148, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
h:
	o = j
	goto j
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	d = d + 1
	goto g
}
func Fn7960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, x, d, y, c, z, q, r, f, A, s, h, t, j, k i
	var l, C, w, g, n, D, E, F, G i
	_ = x
	if l1 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*S(p.Add(a, v(u(l0))+11)))
	x = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	d = 10
e:
	y = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	c = e
g:
	if u(d-c) < u(l1) {
		goto h
	}
	z = *I(p.Add(a, u(l0)))
	if o < 0 {
		goto i
	}
	q = l0
j:
	g = c + l1
	n = q
k:
	if l1 == 0 {
		goto l
	}
	base.MemoryFill(m, n+c, l2, l1)
l:
	D = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < D {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = g
n:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+g)), 0, 1))) = b(F)
c:
	return l0
o:
	Fn9654(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = 2147483639
	f = c + l1
	if u(r-d) < u(f-d) {
		goto o
	}
	A = *I(p.Add(a, u(l0)))
	if 1073741810 < u(d) {
		j = r
		goto p
	}
	s = d << 1
	if u(s) < u(f) {
		goto q
	}
	h = s
r:
	if u(h) < 11 {
		goto s
	}
	t = h | 7 + 1
t:
	j = t
p:
	if e < 0 {
		goto u
	}
	k = l0
v:
	l = Fn9012(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, l, k, c)
b:
	w = d + 1
	if w == 11 {
		goto w
	}
	Fn9018(m, k, w)
	a = m.M
w:
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, v(u(l0))+8)) = j | -2147483648
	g = f
	n = l
	goto k
d:
	d = o&2147483647 + -1
	goto e
f:
	c = y
	goto g
i:
	q = z
	goto j
q:
	h = f
	goto r
s:
	t = 11
	goto t
u:
	k = A
	goto v
a:
	return 0
m:
	E = g & 127
	*B(p.Add(a, v(u(l0))+11)) = b(E)
	goto n
}
func Fn8097(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, c, r, s, t, w, x i
	var y, d, z, A, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S i
	var T, U, V j
	_, _, _, _ = k, D, G, R
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 24, 4)))
	if h == 0 {
		goto b
	}
	k = Fn8111(m, b+8, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if n != 1 {
		goto d
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if t != -1 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	d = l0 + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn8069(m, d, z|1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
d:
	R = Fn8112(m, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l0
c:
	F = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	if F == 0 {
		goto f
	}
	m.ExcPending = 1
a:
	return 0
e:
	C = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn8112(m, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
f:
	m.G0 = b
	G = Fn9042(m, i(U))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+-12)), 0, 4)))
	Fn8073(m, l0+K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	N = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(V)
			m.ExcPending = 1
		}
		goto a
	}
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
}
func Fn8111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l i
	_ = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	e = 0
	*B(p.Add(a, u(l0))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	c = l1 + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if d == 0 {
		goto b
	}
	j = Fn8097(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	l = 1
	*B(p.Add(a, u(l0))) = b(l)
a:
	return l0
c:
	return 0
}
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var c, D, Z, aa, E, ab, F, G, x, ac, n, H, ad, J, o, ae i
	var K, q, af, L, N, r, ag, j, d, e, ah, s, y, ai, O, P i
	var Q, z, A, t, g, h, w, R, aj, T, C, U, l, V, ak, W i
	var al, X, am, an, f, Y i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if c != l2 {
		goto e
	}
	D = l0 & 255
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 24, 1))))
	if D != Z {
		goto i
	}
	E = 43
j:
	*I(p.Add(a, u(l3))) = c + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(E)
k:
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = Y
	return Y
e:
	if l0 != l5 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if F < 0 {
		goto l
	}
	G = F
m:
	if G == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if 159 < x-l7 {
		f = 0
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ac
	*I(p.Add(a, u(l8))) = x + 4
	goto k
i:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 25, 1))))
	if D != aa {
		goto e
	}
	E = 45
	goto j
a:
	return f
f:
	n = -1
	H = 26
	if l9&3 == 0 {
		goto n
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 1))))
	if ad != l0&255 {
		goto o
	}
	g = l9
	h = H
b:
	w = g
	R = h
p:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aj != l0&255 {
		goto q
	}
	C = w
r:
	if C != 0 {
		goto s
	}
	U = l9 + 26
t:
	l = U - l9
	if 23 < l {
		f = n
		goto a
	}
	switch l1 + -8 {
	case 0, 2:
		goto u
	default:
	case 8:
		goto v
	}
g:
	X = 1
	*I(p.Add(a, u(l3))) = c + X
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[0]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = an + X
	f = 0
	goto a
l:
	G = ab
	goto m
d:
	C = 0
	goto r
c:
	if j == 0 {
		goto d
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ah == l0&255 {
		A = d
		t = e
		goto h
	}
	if u(e) < 4 {
		A = d
		t = e
		goto h
	}
	s = d
	y = e
w:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	O = ai ^ l0&255*16843009
	P = -2139062144
	if (16843008-O|O)&P != P {
		g = s
		h = y
		goto b
	}
	Q = s + 4
	z = y + -4
	if 3 < u(z) {
		s = Q
		y = z
		goto w
	}
	A = Q
	t = z
h:
	if t == 0 {
		goto d
	}
	g = A
	h = t
	goto b
n:
	j = 1
	d = l9
	e = H
	goto c
o:
	J = 25
	o = l9 + 1
	if o&3 == 0 {
		j = 1
		d = o
		e = J
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ae == l0&255 {
		g = o
		h = J
		goto b
	}
	K = 24
	q = l9 + 2
	if q&3 == 0 {
		j = 1
		d = q
		e = K
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if af == l0&255 {
		g = q
		h = K
		goto b
	}
	L = 23
	N = 3
	r = l9 + N
	if r&N == 0 {
		j = 1
		d = r
		e = L
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ag == l0&255 {
		g = r
		h = L
		goto b
	}
	j = 1
	d = l9 + 4
	e = 22
	goto c
q:
	T = R + -1
	if T != 0 {
		w = w + 1
		R = T
		goto p
	}
	goto d
s:
	U = C
	goto t
u:
	if l1 <= l {
		f = n
		goto a
	}
	goto g
v:
	if l < 22 {
		goto g
	}
	if c == l2 {
		f = n
		goto a
	}
	if 2 < c-l2 {
		f = n
		goto a
	}
	V = -1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 1))))
	if ak != 48 {
		f = V
		goto a
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = W
	*I(p.Add(a, u(l3))) = c + 1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(al)
	return W
}
func Fn8801(m *base.Module, l0 int32) {
	a := m.M
	var O, e, c, P, o, Q, q, f, r, s, t, w, g, j, R, x i
	var y, z, A, S, T, U, V, W, X, d, C, D, k, Y, E, F i
	var G, l, n, Z, J, K, L, N, aa, ab i
	O = m.G0
	e = O - 16
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	o = 1
	*I(p.Add(a, v(u(c))+20)) = P + o
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(c)))
	f = *I(p.Add(a, v(u(c))+4))
	r = f + o
	s = *I(p.Add(a, v(u(c))+8))
	if u(r) <= u(s) {
		y = q
		z = f
		A = r
		goto c
	}
	t = s << 1
	w = f + 993
	if u(w) < u(t) {
		goto d
	}
	g = w
e:
	*I(p.Add(a, v(u(c))+8)) = g
	j = Fn9061(m, q, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = j
	if j == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+4))
	y = j
	z = x
	A = x + 1
c:
	*I(p.Add(a, v(u(c))+4)) = A
	S = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 1))) = b(S)
	T = 1344
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 2))) = h(T)
	U = 42
	*B(p.Add(a, v(u(e))+8)) = b(U)
	*I(p.Add(a, v(u(e))+4)) = 9700532
	V = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = V
	W = *I(p.Add(a, u(l0)))
	Fn8803(m, e+4, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = Y + -1
	E = k + 1
	if u(E) <= u(D) {
		K = k
		L = C
		N = E
		goto f
	}
	F = D << 1
	G = k + 993
	if u(G) < u(F) {
		goto g
	}
	l = G
h:
	*I(p.Add(a, v(u(d))+8)) = l
	n = Fn9061(m, C, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = n
	if n == 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(d))+4))
	K = J
	L = n
	N = J + 1
f:
	*I(p.Add(a, v(u(d))+4)) = N
	aa = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(L+K)), 0, 1))) = b(aa)
	m.G0 = e + 16
	return
b:
	Fn9185(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = t
	goto e
a:
	return
g:
	l = F
	goto h
}
func Fn8809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, K, L, N, O, c, P, Q, R, S, T, U, V, l, e, n i
	var o, q, r, f, g, W, s, t, w, x, X, Y, y, h, z, A i
	var C, D, j, k, Z, E, F, G, J, aa, ab i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, d, l1, l0+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if S&192 == 64 {
		goto b
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = e + 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(n) <= u(o) {
		t = l
		w = e
		x = n
		goto e
	}
	q = o << 1
	r = e + 993
	if u(r) < u(q) {
		goto f
	}
	f = r
g:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, l, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l1))+4))
	t = g
	w = s
	x = s + 1
e:
	*I(p.Add(a, v(u(l1))+4)) = x
	X = 123
	*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(X)
	Fn8741(m, l0+12, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	z = h + 1
	A = *I(p.Add(a, v(u(l1))+8))
	if u(z) <= u(A) {
		F = y
		G = h
		J = z
		goto h
	}
	C = A << 1
	D = h + 993
	if u(D) < u(C) {
		goto i
	}
	j = D
j:
	*I(p.Add(a, v(u(l1))+8)) = j
	k = Fn9061(m, y, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l1))+4))
	F = k
	G = E
	J = E + 1
h:
	*I(p.Add(a, v(u(l1))+4)) = J
	aa = 125
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(aa)
d:
	return
c:
	Fn9185(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	f = q
	goto g
i:
	j = C
	goto j
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-36)), 0, 4))) = b
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(14761820), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-72)), 0, 4))) = d
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14761816), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-24)), 0, 4))) = 4173
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+-32)), 0, 8))) = 4849336966747728640
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-76)), 0, 4))) = l2
	c = l0 + -80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-68)), 0, 4))) = e
	return c
}
func Fn9279(m *base.Module, l0 float64, l1 float64) float64 {
	var e, f, g, a, r, s, b, c, l, t, u, w, x, h, n, y d
	var k, o, z d
	var D i
	var q, A, B, C j
	_ = D
	e = base.F64_abs(l0)
	f = base.F64_abs(l1)
	D = base.B2i32(v(base.I64_reinterpret_f64(e)) < v(base.I64_reinterpret_f64(f)))
	if v(base.I64_reinterpret_f64(e)) < v(base.I64_reinterpret_f64(f)) {
		goto c
	}
	g = f
d:
	q = base.I64_reinterpret_f64(g)
	A = j(v(q) >> 52)
	if A == 2047 {
		z = g
		goto a
	}
	if v(base.I64_reinterpret_f64(e)) < v(base.I64_reinterpret_f64(f)) {
		goto e
	}
	a = e
f:
	if base.B2i32(q == 0) == 0 {
		goto g
	}
	return a
a:
	return z
c:
	g = e
	goto d
e:
	a = f
	goto f
g:
	B = base.I64_reinterpret_f64(a)
	C = j(v(B) >> 52)
	if C == 2047 {
		return a
	}
	if !(base.I32_wrap_i64(C)-base.I32_wrap_i64(A) < 65) {
		return base.F64_add(e, f)
	}
	if v(B) < 6908521828386340864 {
		goto h
	}
	r = d(1.90109156629516e-211)
	b = base.F64_mul(g, r)
	c = base.F64_mul(a, r)
	l = d(5.260135901548374e+210)
b:
	t = base.F64_mul(c, c)
	u = base.F64_mul(b, b)
	w = d(1.34217729e+08)
	x = base.F64_mul(b, w)
	h = base.F64_add(x, base.F64_sub(b, x))
	n = base.F64_sub(b, h)
	y = base.F64_mul(c, w)
	k = base.F64_add(y, base.F64_sub(c, y))
	o = base.F64_sub(c, k)
	z = base.F64_mul(l, base.F64_sqrt(base.F64_add(t, base.F64_add(u, base.F64_add(base.F64_add(base.F64_mul(n, n), base.F64_add(base.F64_mul(base.F64_add(h, h), n), base.F64_sub(base.F64_mul(h, h), u))), base.F64_add(base.F64_mul(o, o), base.F64_add(base.F64_mul(base.F64_add(k, k), o), base.F64_sub(base.F64_mul(k, k), t))))))))
	goto a
h:
	if 2580562586483294207 < v(q) {
		b = g
		c = a
		l = d(1)
		goto b
	}
	s = d(5.260135901548374e+210)
	b = base.F64_mul(g, s)
	c = base.F64_mul(a, s)
	l = d(1.90109156629516e-211)
	goto b
}
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, C, n, o, q, h, j, r, s, t, c, w, x i
	var k, d, y, z, D, l, A i
	if l3 != 0 {
		goto d
	}
	b = 17643896
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*I(p.Add(a, u(b))) = A
	return -2
b:
	return l
a:
	*I(p.Add(a, u(b))) = 0
	D = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = 25
	l = -1
	goto b
f:
	if l2 == 0 {
		l = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	j = e
	r = l2
h:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = i(u(s) >> 3)
	if 7 < u(t+-16|(j>>26+t)) {
		goto a
	}
	c = r + -1
	w = j
	x = s
	k = h + 1
i:
	d = x&255 + -128 | w<<6
	if d < 0 {
		goto j
	}
	y = 0
	*I(p.Add(a, u(b))) = y
	if l0 == y {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
k:
	return l2 - c
g:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
m:
	return base.B2i32(g != 0)
l:
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17643464, 4)))
	if C != 0 {
		goto n
	}
	if l0 == 0 {
		l = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g & 57343
	return 1
n:
	n = f + -194
	if 50 < u(n) {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 9719984, 4)))
	q = l2 + -1
	if q == 0 {
		A = o
		goto c
	}
	h = l1 + 1
	j = o
	r = q
	goto h
j:
	if c == 0 {
		A = d
		goto c
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z < -64 {
		c = c + -1
		w = d
		x = z
		k = k + 1
		goto i
	}
	goto a
	goto a
}
func Fn9470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, q, F, d, r, e, s, t, f, w, c, h, x, j, y, z i
	var A, k, l, C, n, D, g, E, a i
	o = l1 & 255
	if o == 0 {
		goto d
	}
	if l0&3 == 0 {
		c = l0
		goto b
	}
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q != 0 {
		goto e
	}
	return l0
a:
	return a
b:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = -2139062144
	if (16843008-h|h)&x != x {
		n = c
		goto c
	}
	j = c
	y = h
f:
	z = y ^ o*16843009
	A = -2139062144
	if (16843008-z|z)&A != A {
		n = j
		goto c
	}
	k = j + 4
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = -2139062144
	if (16843008-l|l)&C == C {
		j = k
		y = l
		goto f
	}
	n = k
c:
	D = n + -1
g:
	g = D + 1
	E = i(*B(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 1))))
	if E == 0 {
		a = g
		goto a
	}
	if E != l1&255 {
		D = g
		goto g
	}
	a = g
	goto a
h:
	d = l0 + 1
	if d&3 != 0 {
		goto i
	}
	c = d
	goto b
d:
	F = Fn9478(m, l0)
	b = m.M
	return l0 + F
e:
	if q != l1&255 {
		goto h
	}
	return l0
i:
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r == 0 {
		a = d
		goto a
	}
	if r == l1&255 {
		a = d
		goto a
	}
	e = l0 + 2
	if e&3 == 0 {
		c = e
		goto b
	}
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
	if s == 0 {
		a = e
		goto a
	}
	if s == l1&255 {
		a = e
		goto a
	}
	t = 3
	f = l0 + t
	if f&t == 0 {
		c = f
		goto b
	}
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 1))))
	if w == 0 {
		a = f
		goto a
	}
	if w == l1&255 {
		a = f
		goto a
	}
	c = l0 + 4
	goto b
}
func Fn9547(m *base.Module, l0 int32, l1 int32) int32 {
	var k u
	a := m.M
	var z, l, W, X, f, Y, A, Z, aa, n, d, C, ab, ac, ad, ae i
	var af, ag, D, ah, ai, E, aj, ak, o, g, F, G, al, am, q, an i
	var H, ao, ap, aq, b, ar, K, as, at, au, av, h, L, N, r, O i
	var s, P, Q, R, c, aw, ax, t, ay, az, S, aA, aB, w, e i
	var aC, aD, x, T, y, V j
	_, _, _, _, _ = ad, ag, ap, ar, ax
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z&15 != 0 {
		f = z
		goto f
	}
	l = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if W == l {
		e = l
		goto a
	}
	X = *I(p.Add(a, u(l0)))
	f = X
f:
	Y = i(*B(p.Add(a, u(l0))))
	if Y&15 != 0 {
		goto g
	}
	A = 10
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(0)), base.Ui32(A)))
	n = Z & A
h:
	if n != 10 {
		e = n
		goto a
	}
	d = l0 + 4
	C = -100
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ab == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ac != 0 {
		goto b
	}
	ad = base.AtomicFence(m)
	ae = *I(p.Add(a, u(d)))
	if ae == 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+8))
	if af != 0 {
		goto b
	}
	ag = base.AtomicFence(m)
	D = C + 2
	if D != 0 {
		C = D
		goto i
	}
b:
	ah = m.G1
	ai = i(*B(p.Add(a, u(l0))))
	if ai&15 != 0 {
		goto j
	}
	E = 10
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(0)), base.Ui32(E)))
	o = aj & E
k:
	if o != 10 {
		e = o
		goto a
	}
l:
	g = *I(p.Add(a, u(d)))
	F = g & 1073741823
	if F != 0 {
		goto m
	}
	G = 0
	if base.B2i32(g != G)&base.B2i32(f&4 == 0) == G {
		goto c
	}
m:
	if f&3 != 2 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ah+376)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	if F != am {
		goto d
	}
	return 16
a:
	return e
g:
	aa = Fn9548(m, l0)
	a = m.M
	n = aa
	goto h
j:
	ak = Fn9548(m, l0)
	a = m.M
	o = ak
	goto k
n:
	e = w
	goto a
c:
	az = i(*B(p.Add(a, u(l0))))
	if az&15 != 0 {
		goto o
	}
	S = 10
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(0)), base.Ui32(S)))
	w = aA & S
p:
	if w == 10 {
		goto l
	}
	goto n
d:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(q), base.Ui32(q+1)))
	if q != an {
		goto d
	}
	H = g | -2147483648
	ao = 0
	ap = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(g), base.Ui32(H)))
	aq = m.G0
	b = aq - 32
	m.G0 = b
	ar = Fn9566(m, 1, b+12)
	a = m.M
	if l1 != 0 {
		goto q
	}
	V = -1
r:
	r = 0
	if (f^-1)&128 != 0 {
		goto s
	}
	O = r
t:
	s = Fn9367(m, d, O, H, V)
	a = m.M
	P = r - s
	if s&-17 != -27 {
		goto u
	}
	Q = P
v:
	if s != -73 {
		goto w
	}
	R = P
x:
	c = R
e:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ax = Fn9566(m, aw, 0)
	a = m.M
	m.G0 = b + 32
y:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, v(u(l0))+8))
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(t), base.Ui32(t+-1)))
	if t != ay {
		goto y
	}
	if c == 27 {
		goto c
	}
	if c != 0 {
		e = c
		goto a
	}
	goto c
q:
	K = 28
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 999999999 < u(as) {
		c = K
		goto e
	}
	at = Fn9092(m, ao, b+16)
	a = m.M
	if at != 0 {
		c = K
		goto e
	}
	aC = *J(p.Add(a, u(l1)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	x = aC - aD
	*J(p.Add(a, v(u(b))+16)) = x
	au = *I(p.Add(a, v(u(l1))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	h = au - av
	*I(p.Add(a, v(u(b))+24)) = h
	if -1 < h {
		N = h
		y = x
		goto z
	}
	L = h + 1000000000
	*I(p.Add(a, v(u(b))+24)) = L
	T = x + -1
	*J(p.Add(a, v(u(b))+16)) = T
	N = L
	y = T
z:
	if !(0 <= y) {
		c = 73
		goto e
	}
	V = y*1000000000 + base.I64_extend_i32_s(N)
	goto r
s:
	O = 128
	goto t
u:
	Q = r
	goto v
w:
	R = Q
	goto x
o:
	aB = Fn9548(m, l0)
	a = m.M
	w = aB
	goto p
}
func Fn9951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, f, q, g, r, s, d, t, w, x, y, z, A, C, h i
	var D, E, F, G, k, H, l, K, L, e, N, n, O i
	var P j
	o = m.G0
	c = o - 784
	m.G0 = c
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(f)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = c + 17
	q = m.G1
	g = q + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1752, 4)))
	*I(p.Add(a, v(u(c))+8)) = s
	d = Fn9947(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 152, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(L)
	e = y
a:
	N = i(*B(p.Add(a, v(u(c))+16)))
	if N != 1 {
		goto d
	}
	n = 0
	*I(p.Add(a, v(u(c))+12)) = n
	*B(p.Add(a, v(u(c))+16)) = b(n)
	O = *I(p.Add(a, u(c)))
	Fn9058(m, O)
	a = m.M
d:
	m.G0 = c + 784
	return e
c:
	E = *I(p.Add(a, u(g)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G != 3 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
	if k != 0 {
		e = 0
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = l
	*B(p.Add(a, v(u(l1))+12)) = b(l)
	*J(p.Add(a, u(l1))) = 1
	e = l1
	goto a
b:
	A = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if C != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+12)) = h
	*B(p.Add(a, v(u(c))+16)) = b(h)
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
f:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
e:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(K)
	e = 0
	goto a
}
func Fn9964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, c, n, d, o, q, r, s, t, w, b, e, x, y, z i
	var f, A, B, C, D, E, F, g, G, H, J, K, L, h, N, O i
	var P, Q, R, S, j, T, U, V, W, X, Y, Z i
	_, _, _, _, _, _, _, _ = k, s, x, D, K, P, W, Y
	k = Fn28764(m, l2, 1521696, 6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if c == -1 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+c<<2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 220, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, l2, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if w == 0 {
		goto c
	}
	b = 4
	e = 0
d:
	x = Fn28764(m, l2, 1518021, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z+b+-4)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 220, 4)))
	m.T0[B].(func(*base.Module, i, i, i, i))(m, f, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn28764(m, l2, 1518027, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F+b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 220, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i))(m, g, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9813(m, l2, 32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = e + 2
	N = *I(p.Add(a, v(u(l0))+196))
	if u(h) < u(N) {
		b = b + 8
		e = h
		goto d
	}
c:
	O = *I(p.Add(a, v(u(l0))+164))
	if O == -1 {
		goto e
	}
	P = Fn28764(m, l2, 1521668, 5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+116))
	S = *I(p.Add(a, v(u(l0))+164))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 220, 4)))
	m.T0[U].(func(*base.Module, i, i, i, i))(m, j, l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9813(m, l2, 32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Y = Fn28764(m, l2, 1436443, 4)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return
	}
a:
	return
}
func Fn10135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, k, l, X, d, r, s, t, w, x, y, z, A, C, D, E i
	var Y, Z, F, aa, ab, G, ac, ad, c, ae, e, K, n, L, N, O i
	var P, af, ag, ah, o, Q, R, S, ai, aj, T, ak, al, q, am, U i
	var V, g i
	var f j
	W = m.G0
	k = W - 16
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l2
	l = 1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 305, 1))))
	if X != l {
		goto e
	}
	d = l0 + 184
	r = k + 12
	s = l0 + 176
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 0
	*I(p.Add(a, v(u(d))+4)) = s
	*I(p.Add(a, u(d))) = r
	*I(p.Add(a, v(u(d))+16)) = l0
	t = 4318
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4))) = t
	*I(p.Add(a, v(u(d))+108)) = t
	*I(p.Add(a, v(u(d))+12)) = 0
	*I(p.Add(a, v(u(d))+8)) = 4319
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 98, 1))))
	if 19 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&949376 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(w))+88)) = 2
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 98, 1))))
	if 19 < u(z) {
		goto d
	}
	if i(1)<<(uint(z)%32)&949376 == 0 {
		goto d
	}
	*I(p.Add(a, v(u(y))+88)) = 2
d:
	A = *I(p.Add(a, v(u(l0))+196))
	C = 1
	D = d + A>>(uint(C)%32)
	E = *I(p.Add(a, v(u(l0))+192))
	if A&C == 0 {
		F = E
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+E)), 0, 4)))
	F = Z
f:
	aa = m.T0[F].(func(*base.Module, i) i)(m, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	q = aa
g:
	*B(p.Add(a, v(u(l0))+304)) = b(base.B2i32(q != 0))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 72, 4)))
	V = base.B2i32(U == 3)
	if U == 3 {
		g = V
		goto a
	}
	if q == 0 {
		g = V
		goto a
	}
	*J(p.Add(a, v(u(l0))+144)) = 0
	g = 0
a:
	m.G0 = k + 16
	return g
e:
	G = Fn9798(m, 296)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if G == 0 {
		g = l
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+176))
	c = Fn10571(m, G, l2, ad)
	a = m.M
	ae = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ae)
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	K = 1
	*I(p.Add(a, v(u(c))+80)) = K
	*I(p.Add(a, u(c))) = 9758276
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(e)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = f
	*B(p.Add(a, v(u(c))+272)) = b(e)
	*I(p.Add(a, v(u(c))+268)) = e
	n = 15060140
	*I(p.Add(a, v(u(c))+264)) = n
	*J(p.Add(a, v(u(c))+256)) = f
	*B(p.Add(a, v(u(c))+252)) = b(e)
	*I(p.Add(a, v(u(c))+248)) = e
	*I(p.Add(a, v(u(c))+244)) = n
	*J(p.Add(a, v(u(c))+236)) = f
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = n
	*I(p.Add(a, v(u(c))+220)) = e
	*B(p.Add(a, v(u(c))+216)) = b(K)
	L = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+172)) = L + 4
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = N
	*I(p.Add(a, v(u(c))+136)) = N
	*I(p.Add(a, u(c))) = 9757524
	O = c + 168
	P = *I(p.Add(a, v(u(c))+116))
	af = i(*B(p.Add(a, v(u(c))+105)))
	ag = Fn9831(m, O, c, P, P+4, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		g = l
		goto a
	}
	o = 1
	*B(p.Add(a, v(u(c))+103)) = b(o)
	Q = *I(p.Add(a, v(u(c))+180))
	R = O + Q>>(uint(o)%32)
	S = *I(p.Add(a, v(u(c))+176))
	if Q&o == 0 {
		T = S
		goto h
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+S)), 0, 4)))
	T = aj
h:
	ak = m.T0[T].(func(*base.Module, i) i)(m, R)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		q = ak
		goto g
	}
b:
	return 0
}
func Fn11090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, k, A, l, e, c, n, f, g, C, o, D, E, q, r i
	var s, F, t, G, H, J, K, w, x, L, N, y, z, O, P, Q i
	var R i
	_, _ = L, O
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if l2 != 0 {
		goto c
	}
	e = l1
	c = 0
b:
	n = h & 7
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	g = f - c
	if g < 0 {
		goto d
	}
	if f != c {
		goto a
	}
	if n == 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = h & 7
	if i(u(C)>>(uint(o)%32)) == 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, D, i(255), c)
e:
	q = l0 + 4
	r = o
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	t = -1
	G = F & i(j(t<<(uint(r)%32))^j(t))
	*B(p.Add(a, u(s))) = b(G)
g:
	H = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1434, 1))))
	if K&96 == 0 {
		goto h
	}
	w = 1
	x = 0
	L = Fn10626(m, l0, w, 1406, w, x, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	return 3
c:
	d = l1
	k = l2
j:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if A != 0 {
		e = d
		c = k
		goto b
	}
	l = k + -1
	if l != 0 {
		d = d + 1
		k = l
		goto j
	}
	e = l1 + l2
	c = 0
	goto b
a:
	if g == 0 {
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, Q, i(0), g)
k:
	if c == 0 {
		goto l
	}
	R = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, R+g, e, c)
l:
	return 0
d:
	if f == 0 {
		goto m
	}
	E = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, E, i(255), f)
m:
	if n == 0 {
		goto g
	}
	q = l0 + 4
	r = h & 7
	goto f
h:
	y = 1
	z = 0
	O = Fn10626(m, l0, y, 1264, y, z, z)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return 3
	}
i:
	return 0
}
func Fn13122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, x, y, z, k, A, l, e, c, C, n, d, D, E, o, q i
	var r, F, G, f, K, L, N, s, O, P, t i
	var w, Q j
	g = 0
	x = m.G0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 196, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = e
	*I(p.Add(a, v(u(c))+136)) = l
	*I(p.Add(a, v(u(c))+132)) = k
	*I(p.Add(a, v(u(c))+128)) = l2
	*B(p.Add(a, v(u(c))+124)) = b(g)
	*I(p.Add(a, v(u(c))+120)) = e
	*I(p.Add(a, v(u(c))+116)) = l
	*I(p.Add(a, v(u(c))+112)) = k
	*I(p.Add(a, u(c))) = 9927408
	if e == g {
		n = g
		goto b
	}
	C = Fn9478(m, e)
	a = m.M
	n = C
b:
	*I(p.Add(a, v(u(c))+60)) = n
	*I(p.Add(a, v(u(c))+56)) = e
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 8))) = w
	*I(p.Add(a, v(u(c))+152)) = l3
	*I(p.Add(a, u(c))) = 9921212
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(d)
	*I(p.Add(a, v(u(c))+204)) = d
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*I(p.Add(a, v(u(c))+196)) = d
	D = 65535
	*H(p.Add(a, v(u(c))+192)) = h(D)
	*I(p.Add(a, v(u(c))+188)) = d
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*J(p.Add(a, v(u(c))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 8))) = w
	Fn13124(m, c, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l4))+32))
	if o == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+116)) = o
c:
	q = *I(p.Add(a, v(u(l4))+28))
	if q == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+112)) = q
d:
	r = *I(p.Add(a, v(u(l4))+40))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = Fn9478(m, r)
	a = m.M
	f = Fn52155(m, F, r, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+140)) = f
	*I(p.Add(a, v(u(c))+120)) = f
	if f != 0 {
		goto e
	}
	t = 0
f:
	*I(p.Add(a, v(u(c))+60)) = t
	*I(p.Add(a, v(u(c))+56)) = f
	return c
a:
	L = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if N != 1 {
		goto g
	}
	s = 0
	*I(p.Add(a, v(u(c))+36)) = s
	*B(p.Add(a, v(u(c))+40)) = b(s)
	O = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, O)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
e:
	P = Fn9478(m, f)
	a = m.M
	t = P
	goto f
}
func Fn13299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, A, c, C, D, E, F, G, H, K, L, N, O, P, Q, k i
	var R, l, n, S, o, d, e, f, T, U, q, r, s, t, V, w i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, x, ag, y, ah, z, ai i
	var g i
	var aj j
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 196, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		g = h
		goto c
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if K != P {
		g = h
		goto c
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	R = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 144, 4)))
	if l2 == 0 {
		goto d
	}
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = l0 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if u(d) < u(e) {
		goto e
	}
	f = e
f:
	if f != 0 {
		goto g
	}
	s = e - d
h:
	y = s
i:
	ah = i(*B(p.Add(a, v(u(c))+28)))
	if ah != 1 {
		goto j
	}
	z = 0
	*I(p.Add(a, v(u(c))+24)) = z
	*B(p.Add(a, v(u(c))+28)) = b(z)
	ai = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ai)
	a = m.M
j:
	g = base.B2i32(y == 0)
c:
	m.G0 = c + 32
	return g
a:
	return 0
b:
	ae = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if af != 1 {
		goto k
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	ag = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ag)
	a = m.M
k:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
d:
	t = m.T0[l].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	W = *I(p.Add(a, v(u(l0))+24))
	X = *I(p.Add(a, v(u(l0))+28))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i, i) i)(m, w, W, X, Y, Z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	y = ac
	goto i
g:
	T = *I(p.Add(a, u(o)))
	U = *I(p.Add(a, u(n)))
	q = Fn9463(m, T, U, f)
	a = m.M
	if q != 0 {
		goto l
	}
	r = e - d
m:
	s = r
	goto h
e:
	f = d
	goto f
l:
	r = q
	goto m
}
func Fn13315(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, h, r, s, t, f, j, w, x, y, z, A, C, d, D, k i
	var E, F, G, c, H, J, K, n, L, N, O, o, P, Q, R, g i
	var S, T, l, U, V, W, e i
	q = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if r != 1 {
		goto d
	}
	j = *I(p.Add(a, u(h)))
	if j != 0 {
		goto e
	}
	d = 0
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(D-k) < 32 {
		goto f
	}
	*I(p.Add(a, v(u(f))+4)) = k + 32
	c = k
g:
	if c == 0 {
		goto h
	}
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(H)
	J = 0
	*B(p.Add(a, v(u(c))+4)) = b(J)
	*I(p.Add(a, u(c))) = d
	if d != 0 {
		goto i
	}
	K = 1
	*B(p.Add(a, v(u(c))+4)) = b(K)
i:
	n = Fn9798(m, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	N = Fn13304(m, n, c, l0+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
d:
	A = Fn28850(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = A
	goto c
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, j)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto c
	}
a:
	return 0
f:
	E = Fn52150(m, f, 32)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = E
		goto g
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return e
j:
	g = 0
	S = i(*B(p.Add(a, v(u(c))+24)))
	if S != 1 {
		e = g
		goto b
	}
	T = i(*B(p.Add(a, v(u(c))+4)))
	if T&1 != 0 {
		e = g
		goto b
	}
	l = *I(p.Add(a, u(c)))
	if l == 0 {
		e = g
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	m.T0[V].(func(*base.Module, i))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = g
	goto b
h:
	o = 0
	if d == o {
		e = o
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
}
func Fn14678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, j, l, n, o, c, q, r, d, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, H, J, K, e, L, N, f, O i
	var P, Q, R, S, T, U, V, W, X i
	_, _, _, _, _, _ = s, y, B, O, S, V
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if h == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14776256, 4)))
	if j == -1 {
		goto c
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	o = *I(p.Add(a, k[1]))
	if o < l {
		goto d
	}
	c = 17821000
e:
	q = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q<<2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = Fn9639(m, 17902020, 1517472, 42)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, k[2]))
	if w == -1 {
		goto c
	}
	x = Fn9478(m, d)
	a = m.M
	y = Fn9639(m, 17902020, d, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, k[2]))
	if A == -1 {
		goto c
	}
	B = Fn9639(m, 17902020, 1559716, 13)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *I(p.Add(a, v(u(b))+24))
	m.T0[E].(func(*base.Module, i))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, k[2]))
	if G == -1 {
		goto b
	}
	H = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	K = *I(p.Add(a, k[1]))
	if K < H {
		goto f
	}
	e = 17821000
g:
	L = *I(p.Add(a, v(u(b))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e+L<<2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = Fn9639(m, 17902020, 1517472, 42)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, k[2]))
	if Q == -1 {
		goto b
	}
	R = Fn9478(m, f)
	a = m.M
	S = Fn9639(m, 17902020, f, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, k[2]))
	if U == -1 {
		goto b
	}
	V = Fn9639(m, 17902020, 1572388, 11)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	return 0
d:
	c = n
	goto e
a:
	return 0
f:
	e = J
	goto g
}
func Fn14800(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var c, k, e, y, z, A, B, f, l, b, n, C, E, F, G, H d
	var o, K, g, q, r, s, t d
	var L, N, O, P, w, Q, R, x i
	var S, h j
	if l1 == 0 {
		goto a
	}
	c = d(1)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 8)))
	k = base.F64_ceil(base.F64_mul(base.F64_convert_i64_u(S), d(0.000244140625)))
	if base.F64_lt(k, c) != 0 {
		goto c
	}
	e = k
d:
	y = Fn9793(m, base.F64_sub(c, base.F64_div(c, e)), base.F64_convert_i64_u(l1))
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1820, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	z = Fn14776(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	w = *I(p.Add(a, v(u(l0))+1816))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	f = d(1)
	l = base.F64_mul(e, base.F64_sub(f, y))
	if base.F64_lt(l, f) != 0 {
		goto e
	}
	b = l
f:
	n = base.F64_mul(z, b)
	C = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	*D(p.Add(a, u(l3))) = base.F64_add(A, base.F64_add(base.F64_mul(B, n), base.F64_mul(C, base.F64_sub(b, n))))
	if l2 != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	E = Fn14776(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	F = *D(p.Add(a, u(l3)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	o = base.F64_mul(b, E)
	x = *I(p.Add(a, v(u(l0))+1816))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	g = base.F64_sub(b, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	r = d(1)
	if base.F64_gt(g, r) != 0 {
		goto g
	}
	s = r
h:
	t = base.F64_add(base.F64_add(base.F64_mul(o, K), d(0)), base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(q, d(0.00078125)), base.F64_div(e, s)), base.F64_mul(q, d(0.9)))))
	if base.F64_gt(base.F64_add(base.F64_add(F, G), H), t) == 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8))) = h
	*D(p.Add(a, u(l3))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8))) = h
a:
	return
c:
	e = c
	goto d
b:
	return
e:
	b = f
	goto f
g:
	s = g
	goto h
}
func Fn15246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, r, s, t, k, w, x, e, l, f, y, z, A, C i
	var D, E, F, g, G, H, K, L, N, O, d, P, Q, R, n, S i
	var T, U, V, h i
	var W j
	o = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(o)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 456, 1))))
	if r != 1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 460, 4)))
	e = s
f:
	if e != 0 {
		goto g
	}
	d = 131073
b:
	P = Fn15144(m, l0, d, l1, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		h = 0
		goto d
	}
	R = *I(p.Add(a, v(u(l1))+204))
	n = 0
	*I(p.Add(a, v(u(l1))+204)) = n
	S = Fn15144(m, l0, d, l1, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+204)) = R
	if S == 0 {
		h = n
		goto d
	}
	U = *I(p.Add(a, v(u(l1))+192))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = W
	Fn52178(m, 1356, 0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 1
d:
	m.G0 = c + 16
	return h
e:
	t = *I(p.Add(a, v(u(l1))+12))
	k = Fn15747(m, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 1
		*B(p.Add(a, v(u(l1))+456)) = b(x)
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 460, 4))) = k
		e = k
		goto f
	}
a:
	return 0
g:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	f = 131073
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, e, 131072, c+12, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch A {
	case 0:
	case 1:
		goto h
	case 2:
		goto i
	default:
		d = f
		goto b
	}
c:
	d = 1
	goto b
i:
	E = *I(p.Add(a, v(u(l1))+12))
	F = *I(p.Add(a, v(u(l1))+16))
	g = Fn15129(m, l1+456, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		d = f
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, g, 131072, c+12, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch L {
	case 0:
		goto c
	case 1:
		goto j
	default:
		d = f
		goto b
	}
h:
	D = 1
	*B(p.Add(a, u(l2))) = b(D)
	goto c
j:
	O = 1
	*B(p.Add(a, u(l2))) = b(O)
	goto c
}
func Fn15269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, C, l, n, d, o, D, q, r, s, t, b, E, e, F i
	var w, G, H, K, L, N, O, f, P, Q, R, x, T, U, y, g i
	var V, z, h, A, W, X, Y, k, Z i
	var aa, ab j
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(C-l, i(12))
	d = n + 1
	if 357913942 <= u(d) {
		goto b
	}
	o = 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = base.I32_div_s(D-l, o)
	r = q << 1
	if u(d) < u(r) {
		goto c
	}
	s = d
d:
	if u(q) < 178956970 {
		goto e
	}
	t = 357913941
f:
	b = Fn14963(m, c+o, t, n, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if F < 0 {
		goto g
	}
	aa = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	w = 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4))) = G
h:
	R = *I(p.Add(a, v(u(b))+8))
	x = 12
	*I(p.Add(a, v(u(b))+8)) = R + x
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	g = U - y
	V = base.I32_div_s(g, i(-12))
	z = T + V*x
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, z, y, g)
i:
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = z
	A = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(l0))+4)) = A
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = X
	*I(p.Add(a, v(u(b))+12)) = W
	*I(p.Add(a, u(b))) = h
	Y = *I(p.Add(a, v(u(b))+4))
	Fn14966(m, b, Y)
	a = m.M
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto j
	}
	Z = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, Z-k)
	a = m.M
j:
	m.G0 = c + 32
	return A
b:
	Fn14965(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = r
	goto d
e:
	t = s
	goto f
a:
	return 0
g:
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, e, H, K)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto h
	}
	N = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn14966(m, b, O)
	a = m.M
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, f, P-f)
	a = m.M
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn15331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, aG, r, aH, Y, aI, s, aJ, Z, aK, d, aL, e, aa, ab i
	var ac, t, ad, aM, ae, K, L, aN, aO, w, aP, af, aQ, x, aR, ag i
	var aS, f, aT, g, ah, ai, aj, y, ak, N, O, P, aU, Q, al, h i
	var am, z, aV, A, aW, an, aX, B, aY, ao, aZ, j, a0, k, ap, aq i
	var ar, C, as, a1, at, R, au, T, D, a2, E, a3, av, a4, F, a5 i
	var aw, a6, l, a7, n, ax, ay, az, G, aA, U, a8, V, aB, W, o i
	var b, q, aC, a9, aD, ba, aE, aF, H, J i
	_, _, _, _, _, _, _, _ = aH, aJ, aP, aR, aW, aY, a3, a5
	X = l0 + 4
	if l1 == X {
		goto i
	}
	c = l1 + 16
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	aH = base.B2i32(r < 0)
	if r < 0 {
		goto j
	}
	Y = l4
k:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aJ = base.B2i32(s < 0)
	if s < 0 {
		goto l
	}
	Z = c
m:
	aK = *I(p.Add(a, v(u(c))+4))
	if s < 0 {
		goto n
	}
	d = s
o:
	aL = *I(p.Add(a, v(u(l4))+4))
	if r < 0 {
		goto p
	}
	e = r
q:
	if u(d) < u(e) {
		goto r
	}
	aa = e
s:
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		t = ab
		goto b
	}
	if e == d {
		t = 0
		goto b
	}
	if u(e) < u(d) {
		goto t
	}
	ac = 1
u:
	t = ac
b:
	ad = 0
	if -1 < base.I32_extend8_s(base.B2i32(ad < t)-base.B2i32(t < ad)) {
		goto v
	}
i:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == aM {
		U = l1
		goto w
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ae != 0 {
		goto x
	}
	K = l1
y:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K == aN {
		K = L
		goto y
	}
	T = L
z:
	D = T + 16
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	a3 = base.B2i32(E < 0)
	if E < 0 {
		goto A
	}
	av = D
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	a5 = base.B2i32(F < 0)
	if F < 0 {
		goto C
	}
	aw = l4
D:
	a6 = *I(p.Add(a, v(u(l4))+4))
	if F < 0 {
		goto E
	}
	l = F
F:
	a7 = *I(p.Add(a, v(u(D))+4))
	if E < 0 {
		goto G
	}
	n = E
H:
	if u(l) < u(n) {
		goto I
	}
	ax = n
J:
	ay = Fn9463(m, av, aw, ax)
	a = m.M
	if ay != 0 {
		G = ay
		goto c
	}
	if n == l {
		G = 0
		goto c
	}
	if u(n) < u(l) {
		goto K
	}
	az = 1
L:
	G = az
c:
	aA = 0
	if -1 < base.I32_extend8_s(base.B2i32(aA < G)-base.B2i32(G < aA)) {
		goto d
	}
	U = T
w:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1
d:
	V = l0 + 4
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aB != 0 {
		goto N
	}
	H = V
	J = V
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	return J
x:
	R = ae
O:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if au != 0 {
		R = au
		goto O
	}
	T = R
	goto z
v:
	aO = *I(p.Add(a, u(c)))
	w = i(*S(p.Add(a, v(u(c))+11)))
	aP = base.B2i32(w < 0)
	if w < 0 {
		goto P
	}
	af = c
Q:
	aQ = *I(p.Add(a, u(l4)))
	x = i(*S(p.Add(a, v(u(l4))+11)))
	aR = base.B2i32(x < 0)
	if x < 0 {
		goto R
	}
	ag = l4
S:
	aS = *I(p.Add(a, v(u(l4))+4))
	if x < 0 {
		goto T
	}
	f = x
U:
	aT = *I(p.Add(a, v(u(c))+4))
	if w < 0 {
		goto V
	}
	g = w
W:
	if u(f) < u(g) {
		goto X
	}
	ah = g
Y:
	ai = Fn9463(m, af, ag, ah)
	a = m.M
	if ai != 0 {
		y = ai
		goto e
	}
	if g == f {
		y = 0
		goto e
	}
	if u(g) < u(f) {
		goto Z
	}
	aj = 1
aa:
	y = aj
e:
	ak = 0
	if -1 < base.I32_extend8_s(base.B2i32(ak < y)-base.B2i32(y < ak)) {
		goto ab
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N != 0 {
		goto ac
	}
	O = l1
ad:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aU {
		O = P
		goto ad
	}
	h = P
ae:
	am = l1 + 4
	if h == X {
		at = N
		goto af
	}
	z = h + 16
	aV = *I(p.Add(a, u(l4)))
	A = i(*S(p.Add(a, v(u(l4))+11)))
	aW = base.B2i32(A < 0)
	if A < 0 {
		goto ag
	}
	an = l4
ah:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	aY = base.B2i32(B < 0)
	if B < 0 {
		goto ai
	}
	ao = z
aj:
	aZ = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto ak
	}
	j = B
al:
	a0 = *I(p.Add(a, v(u(l4))+4))
	if A < 0 {
		goto am
	}
	k = A
an:
	if u(j) < u(k) {
		goto ao
	}
	ap = k
ap:
	aq = Fn9463(m, an, ao, ap)
	a = m.M
	if aq != 0 {
		C = aq
		goto f
	}
	if k == j {
		C = 0
		goto f
	}
	if u(k) < u(j) {
		goto aq
	}
	ar = 1
ar:
	C = ar
f:
	as = 0
	if -1 < base.I32_extend8_s(base.B2i32(as < C)-base.B2i32(C < as)) {
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	at = a1
af:
	if at != 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return am
j:
	Y = aG
	goto k
l:
	Z = aI
	goto m
n:
	d = aK
	goto o
p:
	e = aL
	goto q
r:
	aa = d
	goto s
t:
	ac = -1
	goto u
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l3
P:
	af = aO
	goto Q
R:
	ag = aQ
	goto S
T:
	f = aS
	goto U
V:
	g = aT
	goto W
X:
	ah = f
	goto Y
Z:
	aj = -1
	goto aa
ac:
	Q = N
at:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 0 {
		Q = al
		goto at
	}
	h = Q
	goto ae
ag:
	an = aV
	goto ah
ai:
	ao = aX
	goto aj
ak:
	j = aZ
	goto al
am:
	k = a0
	goto an
ao:
	ap = j
	goto ap
aq:
	ar = -1
	goto ar
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	return h
A:
	av = a2
	goto B
C:
	aw = a4
	goto D
E:
	l = a6
	goto F
G:
	n = a7
	goto H
I:
	ax = l
	goto J
K:
	az = -1
	goto L
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = U
	return U + 4
N:
	o = V
	q = aB
	W = o
	b = q
g:
	aC = b + 16
	a9 = Fn15126(m, l4, aC)
	a = m.M
	if -1 < base.I32_extend8_s(a9) {
		goto au
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aD != 0 {
		o = b
		q = aD
		W = o
		b = q
		goto g
	}
	H = b
	J = b
	goto a
h:
	H = b
	J = aE
	goto a
au:
	ba = Fn15126(m, aC, l4)
	a = m.M
	if -1 < base.I32_extend8_s(ba) {
		H = b
		J = W
		goto a
	}
	aE = b + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aF != 0 {
		o = aE
		q = aF
		W = o
		b = q
		goto g
	}
	goto h
	goto h
}
func Fn15367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aR, b, aS, aa, d, c, aT, z, aU, ab, aV, A, aW, ac, aX, g i
	var aY, h, ad, ae, af, B, ag, aZ, e, a0, C, a1, ah, a2, D, a3 i
	var ai, a4, j, a5, k, aj, ak, al, E, am, a6, F, a7, G, a8, an i
	var a9, H, ba, ao, bb, l, bc, n, ap, aq, ar, J, as, bd, K, be i
	var L, bf, at, bg, N, bh, au, bi, o, bj, q, av, aw, ax, O, ay i
	var bk, bl, P, bm, az, bn, Q, bo, aA, bp, r, bq, s, aB, aC, aD i
	var R, aE, br, f, bs, T, bt, aF, bu, U, bv, aG, bw, t, bx, w i
	var aH, aI, aJ, V, aK, by, W, bz, X, bA, aL, bB, Y, bC, aM, bD i
	var x, bE, y, aN, aO, aP, Z, aQ, bF i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, aW, a1, a3, a8, ba, bf, bh, bm, bo, bt, bv, bA, bC
	aR = m.G0
	b = aR - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l0
	*I(p.Add(a, v(u(b))+40)) = l1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l3
	Fn15366(m, l0, l1, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = 24
	d = l3 + aa
	c = l2 + aa
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aU = base.B2i32(z < 0)
	if z < 0 {
		goto k
	}
	ab = d
l:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aW = base.B2i32(A < 0)
	if A < 0 {
		goto m
	}
	ac = c
n:
	aX = *I(p.Add(a, v(u(c))+4))
	if A < 0 {
		goto o
	}
	g = A
p:
	aY = *I(p.Add(a, v(u(d))+4))
	if z < 0 {
		goto q
	}
	h = z
r:
	if u(g) < u(h) {
		goto s
	}
	ad = h
t:
	ae = Fn9463(m, ab, ac, ad)
	a = m.M
	if ae != 0 {
		B = ae
		goto d
	}
	if h == g {
		B = 0
		goto d
	}
	if u(h) < u(g) {
		goto u
	}
	af = 1
v:
	B = af
d:
	ag = 0
	if -1 < base.I32_extend8_s(base.B2i32(ag < B)-base.B2i32(B < ag)) {
		goto c
	}
	Fn15365(m, b+36, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = l1 + 24
	a0 = *I(p.Add(a, u(c)))
	C = i(*S(p.Add(a, v(u(c))+11)))
	a1 = base.B2i32(C < 0)
	if C < 0 {
		goto w
	}
	ah = c
x:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	a3 = base.B2i32(D < 0)
	if D < 0 {
		goto y
	}
	ai = e
z:
	a4 = *I(p.Add(a, v(u(e))+4))
	if D < 0 {
		goto A
	}
	j = D
B:
	a5 = *I(p.Add(a, v(u(c))+4))
	if C < 0 {
		goto C
	}
	k = C
D:
	if u(j) < u(k) {
		goto E
	}
	aj = k
F:
	ak = Fn9463(m, ah, ai, aj)
	a = m.M
	if ak != 0 {
		E = ak
		goto e
	}
	if k == j {
		E = 0
		goto e
	}
	if u(k) < u(j) {
		goto G
	}
	al = 1
H:
	E = al
e:
	am = 0
	if -1 < base.I32_extend8_s(base.B2i32(am < E)-base.B2i32(E < am)) {
		goto c
	}
	Fn15365(m, b+40, b+36)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	F = l0 + 24
	a7 = *I(p.Add(a, u(e)))
	G = i(*S(p.Add(a, v(u(e))+11)))
	a8 = base.B2i32(G < 0)
	if G < 0 {
		goto I
	}
	an = e
J:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	ba = base.B2i32(H < 0)
	if H < 0 {
		goto K
	}
	ao = F
L:
	bb = *I(p.Add(a, v(u(F))+4))
	if H < 0 {
		goto M
	}
	l = H
N:
	bc = *I(p.Add(a, v(u(e))+4))
	if G < 0 {
		goto O
	}
	n = G
P:
	if u(l) < u(n) {
		goto Q
	}
	ap = n
R:
	aq = Fn9463(m, an, ao, ap)
	a = m.M
	if aq != 0 {
		J = aq
		goto f
	}
	if n == l {
		J = 0
		goto f
	}
	if u(n) < u(l) {
		goto S
	}
	ar = 1
T:
	J = ar
f:
	as = 0
	if -1 < base.I32_extend8_s(base.B2i32(as < J)-base.B2i32(J < as)) {
		goto c
	}
	Fn15365(m, b+44, b+40)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	K = l4 + 24
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	bf = base.B2i32(L < 0)
	if L < 0 {
		goto U
	}
	at = K
V:
	bg = *I(p.Add(a, u(d)))
	N = i(*S(p.Add(a, v(u(d))+11)))
	bh = base.B2i32(N < 0)
	if N < 0 {
		goto W
	}
	au = d
X:
	bi = *I(p.Add(a, v(u(d))+4))
	if N < 0 {
		goto Y
	}
	o = N
Z:
	bj = *I(p.Add(a, v(u(K))+4))
	if L < 0 {
		goto aa
	}
	q = L
ab:
	if u(o) < u(q) {
		goto ac
	}
	av = q
ad:
	aw = Fn9463(m, at, au, av)
	a = m.M
	if aw != 0 {
		O = aw
		goto g
	}
	if q == o {
		O = 0
		goto g
	}
	if u(q) < u(o) {
		goto ae
	}
	ax = 1
af:
	O = ax
g:
	ay = 0
	if -1 < base.I32_extend8_s(base.B2i32(ay < O)-base.B2i32(O < ay)) {
		goto b
	}
	Fn15365(m, b+16, b+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, u(d)))
	P = i(*S(p.Add(a, v(u(d))+11)))
	bm = base.B2i32(P < 0)
	if P < 0 {
		goto ag
	}
	az = d
ah:
	bn = *I(p.Add(a, u(c)))
	Q = i(*S(p.Add(a, v(u(c))+11)))
	bo = base.B2i32(Q < 0)
	if Q < 0 {
		goto ai
	}
	aA = c
aj:
	bp = *I(p.Add(a, v(u(c))+4))
	if Q < 0 {
		goto ak
	}
	r = Q
al:
	bq = *I(p.Add(a, v(u(d))+4))
	if P < 0 {
		goto am
	}
	s = P
an:
	if u(r) < u(s) {
		goto ao
	}
	aB = s
ap:
	aC = Fn9463(m, az, aA, aB)
	a = m.M
	if aC != 0 {
		R = aC
		goto h
	}
	if s == r {
		R = 0
		goto h
	}
	if u(s) < u(r) {
		goto aq
	}
	aD = 1
ar:
	R = aD
h:
	aE = 0
	if -1 < base.I32_extend8_s(base.B2i32(aE < R)-base.B2i32(R < aE)) {
		goto b
	}
	Fn15365(m, b+20, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = l1 + 24
	bs = *I(p.Add(a, u(c)))
	T = i(*S(p.Add(a, v(u(c))+11)))
	bt = base.B2i32(T < 0)
	if T < 0 {
		goto as
	}
	aF = c
at:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	bv = base.B2i32(U < 0)
	if U < 0 {
		goto au
	}
	aG = f
av:
	bw = *I(p.Add(a, v(u(f))+4))
	if U < 0 {
		goto aw
	}
	t = U
ax:
	bx = *I(p.Add(a, v(u(c))+4))
	if T < 0 {
		goto ay
	}
	w = T
az:
	if u(t) < u(w) {
		goto aA
	}
	aH = w
aB:
	aI = Fn9463(m, aF, aG, aH)
	a = m.M
	if aI != 0 {
		V = aI
		goto i
	}
	if w == t {
		V = 0
		goto i
	}
	if u(w) < u(t) {
		goto aC
	}
	aJ = 1
aD:
	V = aJ
i:
	aK = 0
	if -1 < base.I32_extend8_s(base.B2i32(aK < V)-base.B2i32(V < aK)) {
		goto b
	}
	Fn15365(m, b+24, b+20)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	W = l0 + 24
	bz = *I(p.Add(a, u(f)))
	X = i(*S(p.Add(a, v(u(f))+11)))
	bA = base.B2i32(X < 0)
	if X < 0 {
		goto aE
	}
	aL = f
aF:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	bC = base.B2i32(Y < 0)
	if Y < 0 {
		goto aG
	}
	aM = W
aH:
	bD = *I(p.Add(a, v(u(W))+4))
	if Y < 0 {
		goto aI
	}
	x = Y
aJ:
	bE = *I(p.Add(a, v(u(f))+4))
	if X < 0 {
		goto aK
	}
	y = X
aL:
	if u(x) < u(y) {
		goto aM
	}
	aN = y
aN:
	aO = Fn9463(m, aL, aM, aN)
	a = m.M
	if aO != 0 {
		Z = aO
		goto j
	}
	if y == x {
		Z = 0
		goto j
	}
	if u(y) < u(x) {
		goto aO
	}
	aP = 1
aP:
	Z = aP
j:
	aQ = 0
	if -1 < base.I32_extend8_s(base.B2i32(aQ < Z)-base.B2i32(Z < aQ)) {
		goto b
	}
	Fn15365(m, b+28, b+24)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
k:
	ab = aT
	goto l
m:
	ac = aV
	goto n
o:
	g = aX
	goto p
q:
	h = aY
	goto r
s:
	ad = g
	goto t
u:
	af = -1
	goto v
w:
	ah = a0
	goto x
y:
	ai = a2
	goto z
A:
	j = a4
	goto B
C:
	k = a5
	goto D
E:
	aj = j
	goto F
G:
	al = -1
	goto H
I:
	an = a7
	goto J
K:
	ao = a9
	goto L
M:
	l = bb
	goto N
O:
	n = bc
	goto P
Q:
	ap = l
	goto R
S:
	ar = -1
	goto T
U:
	at = be
	goto V
W:
	au = bg
	goto X
Y:
	o = bi
	goto Z
aa:
	q = bj
	goto ab
ac:
	av = o
	goto ad
ae:
	ax = -1
	goto af
ag:
	az = bl
	goto ah
ai:
	aA = bn
	goto aj
ak:
	r = bp
	goto al
am:
	s = bq
	goto an
ao:
	aB = r
	goto ap
aq:
	aD = -1
	goto ar
as:
	aF = bs
	goto at
au:
	aG = bu
	goto av
aw:
	t = bw
	goto ax
ay:
	w = bx
	goto az
aA:
	aH = t
	goto aB
aC:
	aJ = -1
	goto aD
aE:
	aL = bz
	goto aF
aG:
	aM = bB
	goto aH
aI:
	x = bD
	goto aJ
aK:
	y = bE
	goto aL
aM:
	aN = x
	goto aN
aO:
	aP = -1
	goto aP
}
func Fn15630(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, s, c, e, t, f, w, g, h, x, d, y, z, j, A i
	var C, k, D, E, l, F, G, n, H, K, o, L i
	q = m.G0
	Fn15631(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = l0 + 860
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == 0 {
		goto c
	}
	t = Fn15674(m, e)
	a = m.M
	Fn9018(m, t, 20)
	a = m.M
c:
	*I(p.Add(a, v(u(c))+4)) = 0
	f = *I(p.Add(a, v(u(c))+4))
	if f == 0 {
		goto d
	}
	w = Fn15674(m, f)
	a = m.M
	Fn9018(m, w, 20)
	a = m.M
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 856, 4)))
	h = 0
	*I(p.Add(a, v(u(l0))+856)) = h
	if g == h {
		goto e
	}
	Fn15632(m, l0+856, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	d = *I(p.Add(a, v(u(l0))+836))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+840)) = d
	y = *I(p.Add(a, v(u(l0))+844))
	Fn9018(m, d, y-d)
	a = m.M
f:
	z = i(*B(p.Add(a, v(u(l0))+96)))
	if z != 1 {
		goto g
	}
	j = 0
	*I(p.Add(a, v(u(l0))+92)) = j
	*B(p.Add(a, v(u(l0))+96)) = b(j)
	A = *I(p.Add(a, v(u(l0))+80))
	Fn9058(m, A)
	a = m.M
	*J(p.Add(a, v(u(l0))+80)) = 0
g:
	C = i(*B(p.Add(a, v(u(l0))+76)))
	if C != 1 {
		goto h
	}
	k = 0
	*I(p.Add(a, v(u(l0))+72)) = k
	*B(p.Add(a, v(u(l0))+76)) = b(k)
	D = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, D)
	a = m.M
	*J(p.Add(a, v(u(l0))+60)) = 0
h:
	E = i(*B(p.Add(a, v(u(l0))+56)))
	if E != 1 {
		goto i
	}
	l = 0
	*I(p.Add(a, v(u(l0))+52)) = l
	*B(p.Add(a, v(u(l0))+56)) = b(l)
	F = *I(p.Add(a, v(u(l0))+40))
	Fn9058(m, F)
	a = m.M
	*J(p.Add(a, v(u(l0))+40)) = 0
i:
	G = i(*B(p.Add(a, v(u(l0))+36)))
	if G != 1 {
		goto j
	}
	n = 0
	*I(p.Add(a, v(u(l0))+32)) = n
	*B(p.Add(a, v(u(l0))+36)) = b(n)
	H = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, H)
	a = m.M
	*J(p.Add(a, v(u(l0))+20)) = 0
j:
	K = i(*B(p.Add(a, v(u(l0))+16)))
	if K != 1 {
		goto k
	}
	o = 0
	*I(p.Add(a, v(u(l0))+12)) = o
	*B(p.Add(a, v(u(l0))+16)) = b(o)
	L = *I(p.Add(a, u(l0)))
	Fn9058(m, L)
	a = m.M
	*J(p.Add(a, u(l0))) = 0
k:
	return l0
b:
	m.ExcPending = 0
	m.G0 = q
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
}
func Fn15709(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, e, t, g, c, w, h, x, k, f, y, z, A, B, C i
	var D, E, F, G, H, J, K, L, l, n, N, O, P, Q, R, T i
	var o, U, q, r, V, d i
	var W j
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if e == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if t == 0 {
		goto a
	}
	g = e + 8
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = c + 8
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if x < 0 {
		goto e
	}
	k = h
f:
	f = Fn9646(m, b+4, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn15705(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, G, H&2147483647)
	a = m.M
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	K = *I(p.Add(a, v(u(c))+8))
	L = i(*S(p.Add(a, v(u(c))+19)))
	if L < 0 {
		goto i
	}
	l = h
j:
	n = Fn9646(m, b+4, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn15703(m, l0, z, J, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < Q {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, R, T&2147483647)
	a = m.M
k:
	if O == 0 {
		g = c
		goto d
	}
	d = 0
c:
	*I(p.Add(a, v(u(l0))+88)) = d
	m.G0 = b + 16
	return d
a:
	o = *I(p.Add(a, v(u(l0))+100))
	if o == 0 {
		goto l
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if U != 0 {
		goto m
	}
l:
	q = 4
	r = *I(p.Add(a, v(u(l0))+108))
	if r == 0 {
		d = q
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if V == 0 {
		d = q
		goto c
	}
m:
	d = 2
	goto c
g:
	B = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < C {
		goto n
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, D, E&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
b:
	return 0
e:
	k = w
	goto f
i:
	l = K
	goto j
}
func Fn16943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, f, o, q, r, s, t, w, x, y, z, A, C, e i
	var D, g, E, h, F, G, H, J, K, L, N, j, O, P, Q, R i
	var S, T, U, k, V, W, X, Y, d i
	_ = R
	l = m.G0
	c = l - 32
	m.G0 = c
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if n != 1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 369, 1))))
	if o != 0 {
		goto f
	}
	q = i(*B(p.Add(a, v(u(f))+272)))
	if q != 1 {
		goto d
	}
	r = i(*B(p.Add(a, v(u(f))+57)))
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 776, 4)))
	m.T0[t].(func(*base.Module, i))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
d:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 780, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto c
	}
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	d = 1
a:
	m.G0 = c + 32
	return d
f:
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	d = 0
	goto a
c:
	e = 0
	D = i(*B(p.Add(a, v(u(l0))+106)))
	if D != 0 {
		d = e
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	if E != 1 {
		goto g
	}
	h = *I(p.Add(a, u(g)))
	if h != 0 {
		goto h
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(F)
	*I(p.Add(a, u(c))) = 0
i:
	Q = 1
	*B(p.Add(a, v(u(c))+4)) = b(Q)
j:
	R = Fn28887(m, l1, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = i(*B(p.Add(a, v(u(c))+24)))
	if T != 1 {
		d = e
		goto a
	}
	U = i(*B(p.Add(a, v(u(c))+4)))
	if U&1 != 0 {
		d = e
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		d = e
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	m.T0[W].(func(*base.Module, i))(m, k)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		d = e
		goto a
	}
b:
	return 0
e:
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(O)
	P = 0
	*B(p.Add(a, v(u(c))+4)) = b(P)
	*I(p.Add(a, u(c))) = j
	if j != 0 {
		goto j
	}
	goto i
g:
	L = Fn28850(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = L
	goto e
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = J
	goto e
}
func Fn18086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, k, l, n, h, o, q, r, s, t, w, c, x, y, z, A i
	var B, C, d, D, E, F, G, H, J, e, K, L, N, O, P, Q i
	var f, R, S, T, U, V, W, g, X, Y, Z, aa, j, ab, ac, ad i
	var ae, af, ag i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if h&1 == 0 {
		c = h
		goto b
	}
	o = Fn17702(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, b, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+196))
	c = w
b:
	if c&2 == 0 {
		d = c
		goto c
	}
	x = Fn17715(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, b, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+196))
	d = C
c:
	if d&4 == 0 {
		e = d
		goto d
	}
	D = Fn17716(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, b, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+196))
	e = J
d:
	if e&8 == 0 {
		f = e
		goto e
	}
	K = Fn17717(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 132, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, b, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+196))
	f = Q
e:
	if f&16 == 0 {
		g = f
		goto f
	}
	R = Fn17718(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 132, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, b, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+196))
	g = W
f:
	if g&32 == 0 {
		goto g
	}
	X = Fn17720(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = X
h:
	ab = *I(p.Add(a, u(b)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 132, 4)))
	m.T0[ac].(func(*base.Module, i, i))(m, b, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 136, 4)))
	m.T0[af].(func(*base.Module, i, i))(m, b, l2)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
a:
	return
g:
	if g&64 == 0 {
		goto i
	}
	Z = Fn17719(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	goto h
}
func Fn18103(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, y, l, f, z, A, B, U, C, D, V, E, F, W, G i
	var b, d, g, X, h, Y, H, Z, aa, n, J, ab, ac, j, e, o i
	var K, L, ad, ae, k, N, O, P, q, r, Q, R, s, af, S, T i
	var t, w, ag i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if x != c {
		goto c
	}
	j = c
	e = c
	o = l0 + 20
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	K = (j - e) >> 2
	if u(K) < 3 {
		q = j
		r = e
		Q = K
		goto d
	}
	L = e
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9018(m, ad, 4056)
	a = m.M
	ae = *I(p.Add(a, v(u(l0))+4))
	k = ae + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	N = *I(p.Add(a, v(u(l0))+8))
	O = 2
	P = (N - k) >> (uint(O) % 32)
	if u(O) < u(P) {
		L = k
		goto e
	}
	q = N
	r = k
	Q = P
d:
	switch Q + -1 {
	case 0:
		R = 39
		goto b
	case 1:
		goto f
	default:
	}
g:
	if r == q {
		goto h
	}
	s = r
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9018(m, af, 4056)
	a = m.M
	S = s + 4
	if S != q {
		s = S
		goto i
	}
h:
	T = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+8))
	if T == t {
		goto j
	}
	*I(p.Add(a, v(u(l0))+8)) = t + (T-t+3)&-4
j:
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, w, ag-w)
	a = m.M
k:
	return l0
c:
	y = l0 + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = 78
	z = base.I32_div_u_s(l, f)
	A = 2
	B = c + z<<(uint(A)%32)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = 52
	D = U + (l-z*f)*C
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = V + l
	F = base.I32_div_u_s(E, f)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+F<<(uint(A)%32))), 0, 4)))
	G = W + (E-F*f)*C
	if D == G {
		j = x
		e = c
		o = y
		goto a
	}
	b = D
	d = B
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if g == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = g
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	Fn9018(m, g, X-g)
	a = m.M
m:
	h = *I(p.Add(a, v(u(b))+16))
	if h == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+20)) = h
	Y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, h, Y-h)
	a = m.M
n:
	H = b + 52
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if H-Z != 4056 {
		n = H
		J = d
		goto o
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = aa
	J = d + 4
o:
	if n != G {
		b = n
		d = J
		goto l
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = *I(p.Add(a, v(u(l0))+8))
	j = ac
	e = ab
	o = y
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = R
	goto g
f:
	R = 78
	goto b
}
func Fn18189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, w, f, x, y, g, z, A, C, h, D, E, F, G, k i
	var H, J, l, K, L, N, O, P, Q, R, S, T, U, V, W, X i
	var Y, n, Z, aa, o, ab, d, ac, ad, ae, af, ag, q, c i
	var r, s j
	e = 1
	t = Fn12006(m, l0, l1, 0, e, e, 15)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = e
		goto b
	}
	f = 1
	x = Fn12006(m, l0, l1, f, 3, f, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = f
		goto b
	}
	g = 1
	z = Fn12006(m, l0, l1, 3, 4, g, 15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = g
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = l0 + 44
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 664, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 1
	H = Fn13022(m, h, F, C, k, 11, k, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		c = 1
		goto b
	}
	l = 1
	K = *I(p.Add(a, v(u(l0))+116))
	L = Fn11992(m, l1, h, K+12, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = l
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, v(u(l0))+44))
	R = Fn18181(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = *I(p.Add(a, v(u(l0))+44))
	W = Fn18181(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+44))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 88, 4)))
	r = (base.I64_extend_i32_u(W) + base.I64_extend_i32_u(R)) * base.I64_extend_i32_u(n)
	if v(r) < 16777217 {
		s = r
		goto d
	}
	Z = 1
	*B(p.Add(a, v(u(l0))+105)) = b(Z)
	s = 16777216
d:
	aa = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aa)
	o = base.I32_wrap_i64(s)
	ab = base.I32_rem_u_s(o, n)
	d = o - ab
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto e
	}
	ac = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ac)
c:
	af = i(*B(p.Add(a, v(u(l0))+105)))
	if af != 0 {
		q = 1
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	q = base.B2i32(u(ag) < u(d))
f:
	*B(p.Add(a, v(u(l0))+105)) = b(q)
	c = 0
b:
	return c
a:
	return 0
e:
	if !(16777215 < u(d)) {
		ad = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ad)
		goto c
	}
	ae = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ae)
	goto c
}
func Fn18669(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var y, b, k, l, n, f, g, z, o, A, B, c, C, q, D, r i
	var E, F, G, H, K, L, N, O, P, Q i
	var h, s, e, R j
	var t, T, w, x d
	_, _ = C, E
	y = m.G0
	b = y - 48
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	if v(h) < 8589934592 {
		x = d(1)
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	s = 32
	l = base.I32_wrap_i64(j(v(h) >> (uint(s) % 64)))
	n = l
	t = d(1)
	e = base.I64_extend_i32_u(l+-1)<<(uint(s)%64) | h&4294967295
d:
	f = n + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 6936, 4)))
	if g == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	if o == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	Fn18676(m, b+36, 9328213, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	C = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	q = b + 36
f:
	D = *I(p.Add(a, v(u(b))+40))
	if c < 0 {
		goto g
	}
	r = c
h:
	E = Fn9639(m, o+56, q, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	N = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < N {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+36))
	P = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, O, P&2147483647)
	a = m.M
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	T = Fn18664(m, k, b+8, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	w = base.F64_add(t, T)
	if 1 < u(f) {
		n = f
		t = w
		e = e + -4294967296
		goto d
	}
	x = w
c:
	m.G0 = b + 48
	return x
b:
	return d(0)
i:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, v(u(b))+36))
	L = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto b
e:
	q = B
	goto f
g:
	r = D
	goto h
}
func Fn20548(m *base.Module, l0 int32, l1 int32) {
	var F u
	a := m.M
	var G, b, H, j, e, l, J, r, K, L, n, N, s, O, P, c i
	var f, Q, d, R, t, g, S, o, T, w, x, V, W, X, y, Y i
	var z, Z, h, aa, ab, ac, A, q, ad, ae, C, af, D, ag, E i
	_, _, _, _, _, _, _, _, _ = L, P, S, Y, Z, ab, ae, af, ag
	G = m.G0
	b = G - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(b))+24)) = 235
	*I(p.Add(a, v(u(b))+20)) = 509096
	j = H & 7
	e = l0 + j*28
	l = e + 6632
	*I(p.Add(a, v(u(b))+16)) = l
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 1))))
	if J&15 != 0 {
		goto a
	}
	r = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if K == r {
		goto b
	}
a:
	L = Fn9547(m, l, 0)
	a = m.M
b:
	*I(p.Add(a, v(u(b))+12)) = 236
	*I(p.Add(a, v(u(b))+8)) = 509096
	n = e + 6408
	*I(p.Add(a, v(u(b))+4)) = n
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 1))))
	if N&15 != 0 {
		goto c
	}
	s = 0
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if O == s {
		goto d
	}
c:
	P = Fn9547(m, n, 0)
	a = m.M
d:
	c = l0 + j*248
	f = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = c + 8
	g = *I(p.Add(a, v(u(c))+4))
	S = base.B2i32(g < f)
	if g < f {
		goto e
	}
	o = t
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g < f {
		goto g
	}
	w = g
h:
	Fn20546(m, d+4, o, o+w<<2, b+28, d+15, d+14)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if x == V {
		z = f
		goto i
	}
	W = *I(p.Add(a, v(u(c))+8))
	X = *I(p.Add(a, v(u(c))+4))
	if X < 0 {
		goto j
	}
	y = t
k:
	Y = Fn20550(m, c, (x-y)>>2)
	a = m.M
	z = 1
i:
	m.G0 = d + 16
	if z != 1 {
		goto l
	}
	Z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17901392), 4))), base.Ui32(i(1))))
l:
	h = l0 + j*52
	E = h + i(k[5])
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aa != 0 {
		goto m
	}
	ab = Fn9521(m, h+5992, -1)
	a = m.M
n:
	C = *I(p.Add(a, v(u(b))+4))
	if C == 0 {
		goto o
	}
	af = Fn9550(m, C)
	a = m.M
o:
	D = *I(p.Add(a, v(u(b))+16))
	if D == 0 {
		goto p
	}
	ag = Fn9550(m, D)
	a = m.M
p:
	m.G0 = b + 32
	return
e:
	o = R
	goto f
g:
	w = T
	goto h
j:
	y = W
	goto k
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	if ac == 0 {
		goto q
	}
	A = h + 6000
r:
	F++
	if F&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[6]))), 0, 4)))
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(q), base.Ui32(q+1)))
	if q != ad {
		goto r
	}
	ae = Fn9368(m, A, 2147483647)
	a = m.M
q:
	goto n
}
func Fn20721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, e, x, l, y, c, z, A, n, o, q, C, g, r, s, f i
	var k, D, E, F, t, G i
	var d, K j
	w = l4
	e = 0
	x = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	*I(p.Add(a, v(u(l0))+4)) = 9761244
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	*I(p.Add(a, v(u(l0))+28)) = l1
	*B(p.Add(a, v(u(l0))+24)) = b(e)
	*I(p.Add(a, v(u(l0))+20)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = d
	*J(p.Add(a, v(u(l0))+52)) = 35184372097024
	l = 18399584
	*I(p.Add(a, v(u(l0))+48)) = l
	*I(p.Add(a, v(u(l0))+44)) = l
	*J(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, u(l0))) = 10275464
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = e
	y = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(y)
	*I(p.Add(a, v(u(l0))+72)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = l0 + 96
	c = l0 + 40
	Fn23264(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, v(u(l0))+88)) = t
	*B(p.Add(a, v(u(l0))+80)) = b(w)
	*I(p.Add(a, v(u(l0))+36)) = l3
	if l3 == t {
		goto b
	}
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1092, 1))) = b(G)
b:
	return l0
a:
	A = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == 0 {
		goto c
	}
	o = 0
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = o
	q = 18399584
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = q
	C = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = C
	g = n
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if r != 0 {
		g = r
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == 0 {
		goto e
	}
	f = s
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	m.T0[E].(func(*base.Module, i))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = k
	if k != 0 {
		f = k
		goto f
	}
e:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
g:
	return 0
}
func Fn22130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, O, s, t, c, n, w, x, e, o, d, y, j, z, A, P i
	var f, C, g, D, E, F, G, k, H, l, Q, b, J, K, q, L i
	var R, N, S, h i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 0 {
		q = l1
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	s = 0
	t = l0
	c = l1
	n = s
	w = s
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if O == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if o == 0 {
		goto c
	}
	d = c
	y = n
	j = 1
	z = e
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	if y&1 != 0 {
		goto i
	}
	C = f
j:
	if l2 != 0 {
		goto k
	}
	g = C
l:
	if l2 == 0 {
		goto m
	}
	D = 1
	if f == 0 {
		goto n
	}
	if f != g {
		h = D
		goto a
	}
n:
	if u(j) < u(o) {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if E != 0 {
		goto o
	}
	b = d
b:
	J = 1
	K = w + J
	if K != r {
		t = x
		c = b
		n = J
		w = K
		goto g
	}
	q = b
f:
	if q != 0 {
		goto p
	}
	L = l1
q:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 193, 1))))
	if R&1 != 0 {
		goto r
	}
	return 0
e:
	return 1
a:
	return h
s:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if Q != f {
		h = F
		goto a
	}
	b = g
	goto b
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if n&1 != 0 {
		goto t
	}
	H = k
u:
	if l2 != 0 {
		goto v
	}
	l = H
w:
	if l2 == 0 {
		goto x
	}
	if k == 0 {
		b = c
		goto b
	}
	if k == l {
		b = c
		goto b
	}
	goto e
o:
	if E == d {
		b = d
		goto b
	}
	h = D
	goto a
i:
	C = d
	goto j
k:
	g = d
	goto l
d:
	G = 1
	d = g
	y = G
	j = j + G
	z = A
	goto h
m:
	F = 1
	if f != g {
		h = F
		goto a
	}
	if u(o) <= u(j) {
		goto s
	}
	goto d
t:
	H = c
	goto u
v:
	l = c
	goto w
x:
	if k != l {
		goto e
	}
	b = l
	goto b
r:
	N = 0
	Fn52178(m, 1572, N, N)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto y
	}
	h = 1
	goto a
p:
	L = q
	goto q
y:
	return 0
}
func Fn22153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, g, w, c, h, d, x, l, y, z, A, C, e, D, n i
	var E, F, G, H, o, K, L, N, O, P, Q, R, S, q, T, r i
	var U, V, f i
	var s, W j
	t = m.G0
	b = t - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	w = *I(p.Add(a, v(u(l1))+1024))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 4)))
	if x != 3 {
		e = d
		goto c
	}
	l = 1
	y = *I(p.Add(a, v(u(d))+200))
	if y != l {
		e = d
		goto c
	}
	z = Fn22151(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = l
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	e = C
c:
	*I(p.Add(a, v(u(c))+264)) = 0
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 308, 1))))
	if D != 0 {
		goto e
	}
	n = 268357
f:
	*I(p.Add(a, v(u(l1))+v(k[7]))) = n
	s = 4294967748
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 300, 4)))
	*J(p.Add(a, u(b))) = s
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l2, b, 2, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	o = 0
	Fn52178(m, 1564, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	f = 1
d:
	m.G0 = b + 16
	return f
a:
	return 0
e:
	n = 64038
	goto f
h:
	Fn22152(m, l0, r, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 0
	goto d
g:
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l2, l1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+264)) = h
	Q = *I(p.Add(a, u(l2)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 188, 4)))
	W = m.T0[R].(func(*base.Module, i) j)(m, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if W == 0 {
		goto j
	}
i:
	*I(p.Add(a, v(u(l1))+v(k[7]))) = g
	*I(p.Add(a, v(u(c))+264)) = h
	q = 0
	Fn52178(m, 1564, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
j:
	*I(p.Add(a, v(u(l1))+v(k[7]))) = g
	r = Fn22149(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn22196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, d, y, z, o, A, e, C, f, D, E, l, F, q, r i
	var G, K, L, g, N, s, O, P, Q, R, S, T, t, U, k, c i
	var n, V, W, X, Y, w i
	var Z j
	_ = X
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 1))))
	if y != 1 {
		goto e
	}
	z = *I(p.Add(a, v(u(d))+244))
	if z == 2 {
		goto f
	}
	o = 264
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	e = 1
h:
	if u(e) < u(A) {
		e = e << 1
		goto h
	}
	C = e + -1
	*H(p.Add(a, v(u(d))+288)) = h(C)
e:
	f = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 476, 4)))
	l = m.T0[E].(func(*base.Module, i, i) i)(m, f, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = q
	if l != 0 {
		goto i
	}
	r = 2
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = r
	if l != 0 {
		w = l
		goto d
	}
c:
	G = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 4)))
	g = Fn14704(m, G, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch g + -134 {
	case 0:
		goto c
	case 1, 2:
		k = g
		goto b
	case 3:
		goto k
	default:
	}
	if g != 0 {
		k = g
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, s, b+12, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto l
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l1))) = Z + 1
	goto c
f:
	o = 260
	goto g
a:
	return 0
i:
	r = q
	goto j
d:
	m.G0 = b + 16
	return w
b:
	c = *I(p.Add(a, v(u(l0))+4))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = n
	*I(p.Add(a, v(u(c))+260)) = n
	*I(p.Add(a, v(u(c))+220)) = n
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 480, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = k
	goto d
k:
	k = 0
	goto b
l:
	R = *I(p.Add(a, v(u(b))+12))
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 136, 4)))
	t = m.T0[T].(func(*base.Module, i, i) i)(m, l0, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	k = t
	goto b
}
func Fn22709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, o, q, r, d, e, s, t, w, f, x, y, z, A, c i
	var H, K, L, N, O, B, g, C, h, D, P, Q, E, k, l, R i
	var n, F, S i
	var T, U j
	G = m.G0
	b = G - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q == r {
		goto b
	}
	d = o
	e = q
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto d
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = T
	n = d + 8
e:
	*I(p.Add(a, v(u(l0))+4)) = n
	F = e + 8
	if F != r {
		d = n
		e = F
		goto c
	}
b:
	m.G0 = b + 32
	return
f:
	Fn22704(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *I(p.Add(a, u(l0)))
	w = (d - t) >> 3
	f = w + 1
	if 536870912 <= u(f) {
		goto f
	}
	x = s - t
	y = x >> 2
	if u(f) < u(y) {
		goto g
	}
	z = f
h:
	if u(x) < 2147483640 {
		goto i
	}
	A = 536870911
j:
	c = Fn22705(m, b+12, A, w, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = U
	L = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = L + 8
	N = *I(p.Add(a, v(u(b))+16))
	O = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, u(l0)))
	g = O - B
	C = N - g
	if g == 0 {
		goto k
	}
	base.MemoryCopy(m, C, B, g)
k:
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = C
	D = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(l0))+4)) = D
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, v(u(l0))+8)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	*I(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(b))+20)) = h
	*I(p.Add(a, v(u(b))+24)) = P
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if E == k {
		goto l
	}
	*I(p.Add(a, v(u(c))+8)) = k + (E-k+7)&-8
l:
	l = *I(p.Add(a, u(c)))
	if l == 0 {
		goto m
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, l, R-l)
	a = m.M
m:
	n = D
	goto e
g:
	z = y
	goto h
i:
	A = z
	goto j
a:
	return
}
func Fn22896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, f, s, t, w, x, e, y, l, g, z, A, d, C, n, c i
	var D, o, k, E, F i
	var G, q j
	_ = t
	r = m.G0
	f = Fn9013(m, 16, 9685386)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	t = Fn22897(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	e = Fn9013(m, 8, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(l)
	*I(p.Add(a, u(e))) = 10272104
	*H(p.Add(a, v(u(e))+4)) = h(l)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	g = Fn9013(m, 8, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10271960
	A = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))) = h(A)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	d = Fn9013(m, 16, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = n
	*I(p.Add(a, v(u(d))+8)) = 10272228
	*I(p.Add(a, u(d))) = 10272184
	*H(p.Add(a, v(u(d))+4)) = h(n)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	c = Fn9013(m, 28, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	*I(p.Add(a, u(c))) = 10271884
	o = 0
	*H(p.Add(a, v(u(c))+4)) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = o
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	k = Fn9013(m, 8, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10272452
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 2))) = h(F)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = k
	return
a:
	return
c:
	x = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	Fn9016(m, f)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn23063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, K, U, V, W, X, Y, Z, aa, ab, L, ac, ad, ae, af i
	var ag, ah, N, ai, aj, c, d, e, ak, D, al, am, an, ao, y, ap i
	var aq, O, ar, as, at, au, av, aw, ax, ay, P, az, f, g, h, aA i
	var E, aB, aC, aD, aE, z, aF, aG, Q, aH, l, n, o, aI, F, aJ i
	var aK, aL, aM, A, aN, aO, R, aP, q, r, s, aQ, G, aR, aS, aT i
	var aU, B, aV, aW, S, aX, aY, aZ, a0, a1, a2, a3, a4, a5, t, w i
	var x, a6, H, a7, a8, a9, ba, C, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm j
	_, _, _, _, _ = ap, aF, aN, aV, bb
	T = m.G0
	b = T - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+4)) = l2
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	U = Fn22967(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn22967(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, K, U, W)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	L = *I(p.Add(a, k[8]))
	ac = Fn22967(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn22967(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	N = m.T0[ah].(func(*base.Module, i, i, i) i)(m, L, ac, ae)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if aa < 0 {
		goto m
	}
	if -1 < N {
		goto b
	}
	aj = m.G0
	c = aj - 416
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = ak
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = bd
	D = *I(p.Add(a, u(e)))
	switch D {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		y = 0
	}
c:
	if d == e {
		goto r
	}
	ap = Fn22966(m, e, d)
	a = m.M
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	be = *J(p.Add(a, v(u(c))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = be
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = aq
	switch D {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
d:
	m.G0 = c + 416
	O = *I(p.Add(a, k[8]))
	ar = Fn22967(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn22967(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, O, ar, at)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if -1 < ax {
		goto b
	}
	P = 12
	az = m.G0
	f = az - 416
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 4))) = aA
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 400, 8))) = bf
	E = *I(p.Add(a, u(h)))
	switch E {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
		z = 0
	}
e:
	if g == h {
		goto A
	}
	aF = Fn22966(m, h, g)
	a = m.M
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = E
	bg = *J(p.Add(a, v(u(f))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = bg
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = aG
	switch E {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
f:
	m.G0 = f + 416
b:
	m.G0 = b + 16
	return
a:
	return
m:
	if -1 < N {
		goto F
	}
	Q = 12
	aH = m.G0
	l = aH - 416
	m.G0 = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+Q)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o+Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 4))) = aI
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 400, 8))) = bh
	F = *I(p.Add(a, u(o)))
	switch F {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
		A = 0
	}
g:
	if n == o {
		goto K
	}
	aN = Fn22966(m, o, n)
	a = m.M
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = F
	bi = *J(p.Add(a, v(u(l))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = bi
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = aO
	switch F {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
h:
	m.G0 = l + 416
	goto b
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(388))
	y = ao
	goto c
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(196))
	y = an
	goto c
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(224))
	y = am
	goto c
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	y = al
	goto c
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = y
	base.MemoryCopy(m, d+20, c+12, i(388))
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = y
	base.MemoryCopy(m, d+20, c+12, i(196))
	goto d
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = y
	base.MemoryCopy(m, d+20, c+12, i(224))
	goto d
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = y
	goto d
z:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(388))
	z = aE
	goto e
y:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(196))
	z = aD
	goto e
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(224))
	z = aC
	goto e
w:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	z = aB
	goto e
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = z
	base.MemoryCopy(m, g+20, f+12, i(388))
	goto f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = z
	base.MemoryCopy(m, g+20, f+12, i(196))
	goto f
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = z
	base.MemoryCopy(m, g+20, f+12, i(224))
	goto f
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = z
	goto f
F:
	R = 12
	aP = m.G0
	q = aP - 416
	m.G0 = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+R)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+408)), 0, 4))) = aQ
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 400, 8))) = bj
	G = *I(p.Add(a, u(s)))
	switch G {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	default:
		B = 0
	}
i:
	if r == s {
		goto T
	}
	aV = Fn22966(m, s, r)
	a = m.M
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = G
	bk = *J(p.Add(a, v(u(q))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 8))) = bk
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 4))) = aW
	switch G {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
	}
j:
	m.G0 = q + 416
	S = *I(p.Add(a, k[8]))
	aX = Fn22967(m, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn22967(m, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 112, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 32, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, S, aX, aZ)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if -1 < a3 {
		goto b
	}
	a5 = m.G0
	t = a5 - 416
	m.G0 = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+408)), 0, 4))) = a6
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 400, 8))) = bl
	H = *I(p.Add(a, u(x)))
	switch H {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	default:
		C = 0
	}
k:
	if w == x {
		goto ac
	}
	bb = Fn22966(m, x, w)
	a = m.M
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = H
	bm = *J(p.Add(a, v(u(t))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 8))) = bm
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(t+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4))) = bc
	switch H {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	default:
	}
l:
	m.G0 = t + 416
	goto b
J:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(388))
	A = aM
	goto g
I:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(196))
	A = aL
	goto g
H:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(224))
	A = aK
	goto g
G:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	A = aJ
	goto g
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = A
	base.MemoryCopy(m, n+20, l+12, i(388))
	goto h
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = A
	base.MemoryCopy(m, n+20, l+12, i(196))
	goto h
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = A
	base.MemoryCopy(m, n+20, l+12, i(224))
	goto h
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = A
	goto h
S:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	base.MemoryCopy(m, q+12, s+20, i(388))
	B = aU
	goto i
R:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	base.MemoryCopy(m, q+12, s+20, i(196))
	B = aT
	goto i
Q:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	base.MemoryCopy(m, q+12, s+20, i(224))
	B = aS
	goto i
P:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	B = aR
	goto i
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = B
	base.MemoryCopy(m, r+20, q+12, i(388))
	goto j
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = B
	base.MemoryCopy(m, r+20, q+12, i(196))
	goto j
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = B
	base.MemoryCopy(m, r+20, q+12, i(224))
	goto j
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = B
	goto j
ab:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	base.MemoryCopy(m, t+12, x+20, i(388))
	C = ba
	goto k
aa:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	base.MemoryCopy(m, t+12, x+20, i(196))
	C = a9
	goto k
Z:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	base.MemoryCopy(m, t+12, x+20, i(224))
	C = a8
	goto k
Y:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	C = a7
	goto k
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4))) = C
	base.MemoryCopy(m, w+20, t+12, i(388))
	goto l
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4))) = C
	base.MemoryCopy(m, w+20, t+12, i(196))
	goto l
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4))) = C
	base.MemoryCopy(m, w+20, t+12, i(224))
	goto l
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4))) = C
	goto l
}
func Fn23075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, aG, r, aH, Y, aI, s, aJ, Z, aK, d, aL, e, aa, ab i
	var ac, t, ad, aM, ae, K, L, aN, aO, w, aP, af, aQ, x, aR, ag i
	var aS, f, aT, g, ah, ai, aj, y, ak, N, O, P, aU, Q, al, h i
	var am, z, aV, A, aW, an, aX, B, aY, ao, aZ, j, a0, k, ap, aq i
	var ar, C, as, a1, at, R, au, T, D, a2, E, a3, av, a4, F, a5 i
	var aw, a6, l, a7, n, ax, ay, az, G, aA, U, a8, V, aB, W, o i
	var b, q, aC, a9, aD, ba, aE, aF, H, J i
	_, _, _, _, _, _, _, _ = aH, aJ, aP, aR, aW, aY, a3, a5
	X = l0 + 4
	if l1 == X {
		goto i
	}
	c = l1 + 16
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	aH = base.B2i32(r < 0)
	if r < 0 {
		goto j
	}
	Y = l4
k:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aJ = base.B2i32(s < 0)
	if s < 0 {
		goto l
	}
	Z = c
m:
	aK = *I(p.Add(a, v(u(c))+4))
	if s < 0 {
		goto n
	}
	d = s
o:
	aL = *I(p.Add(a, v(u(l4))+4))
	if r < 0 {
		goto p
	}
	e = r
q:
	if u(d) < u(e) {
		goto r
	}
	aa = e
s:
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		t = ab
		goto b
	}
	if e == d {
		t = 0
		goto b
	}
	if u(e) < u(d) {
		goto t
	}
	ac = 1
u:
	t = ac
b:
	ad = 0
	if -1 < base.I32_extend8_s(base.B2i32(ad < t)-base.B2i32(t < ad)) {
		goto v
	}
i:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == aM {
		U = l1
		goto w
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ae != 0 {
		goto x
	}
	K = l1
y:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K == aN {
		K = L
		goto y
	}
	T = L
z:
	D = T + 16
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	a3 = base.B2i32(E < 0)
	if E < 0 {
		goto A
	}
	av = D
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	a5 = base.B2i32(F < 0)
	if F < 0 {
		goto C
	}
	aw = l4
D:
	a6 = *I(p.Add(a, v(u(l4))+4))
	if F < 0 {
		goto E
	}
	l = F
F:
	a7 = *I(p.Add(a, v(u(D))+4))
	if E < 0 {
		goto G
	}
	n = E
H:
	if u(l) < u(n) {
		goto I
	}
	ax = n
J:
	ay = Fn9463(m, av, aw, ax)
	a = m.M
	if ay != 0 {
		G = ay
		goto c
	}
	if n == l {
		G = 0
		goto c
	}
	if u(n) < u(l) {
		goto K
	}
	az = 1
L:
	G = az
c:
	aA = 0
	if -1 < base.I32_extend8_s(base.B2i32(aA < G)-base.B2i32(G < aA)) {
		goto d
	}
	U = T
w:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1
d:
	V = l0 + 4
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aB != 0 {
		goto N
	}
	H = V
	J = V
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	return J
x:
	R = ae
O:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if au != 0 {
		R = au
		goto O
	}
	T = R
	goto z
v:
	aO = *I(p.Add(a, u(c)))
	w = i(*S(p.Add(a, v(u(c))+11)))
	aP = base.B2i32(w < 0)
	if w < 0 {
		goto P
	}
	af = c
Q:
	aQ = *I(p.Add(a, u(l4)))
	x = i(*S(p.Add(a, v(u(l4))+11)))
	aR = base.B2i32(x < 0)
	if x < 0 {
		goto R
	}
	ag = l4
S:
	aS = *I(p.Add(a, v(u(l4))+4))
	if x < 0 {
		goto T
	}
	f = x
U:
	aT = *I(p.Add(a, v(u(c))+4))
	if w < 0 {
		goto V
	}
	g = w
W:
	if u(f) < u(g) {
		goto X
	}
	ah = g
Y:
	ai = Fn9463(m, af, ag, ah)
	a = m.M
	if ai != 0 {
		y = ai
		goto e
	}
	if g == f {
		y = 0
		goto e
	}
	if u(g) < u(f) {
		goto Z
	}
	aj = 1
aa:
	y = aj
e:
	ak = 0
	if -1 < base.I32_extend8_s(base.B2i32(ak < y)-base.B2i32(y < ak)) {
		goto ab
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N != 0 {
		goto ac
	}
	O = l1
ad:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aU {
		O = P
		goto ad
	}
	h = P
ae:
	am = l1 + 4
	if h == X {
		at = N
		goto af
	}
	z = h + 16
	aV = *I(p.Add(a, u(l4)))
	A = i(*S(p.Add(a, v(u(l4))+11)))
	aW = base.B2i32(A < 0)
	if A < 0 {
		goto ag
	}
	an = l4
ah:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	aY = base.B2i32(B < 0)
	if B < 0 {
		goto ai
	}
	ao = z
aj:
	aZ = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto ak
	}
	j = B
al:
	a0 = *I(p.Add(a, v(u(l4))+4))
	if A < 0 {
		goto am
	}
	k = A
an:
	if u(j) < u(k) {
		goto ao
	}
	ap = k
ap:
	aq = Fn9463(m, an, ao, ap)
	a = m.M
	if aq != 0 {
		C = aq
		goto f
	}
	if k == j {
		C = 0
		goto f
	}
	if u(k) < u(j) {
		goto aq
	}
	ar = 1
ar:
	C = ar
f:
	as = 0
	if -1 < base.I32_extend8_s(base.B2i32(as < C)-base.B2i32(C < as)) {
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	at = a1
af:
	if at != 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return am
j:
	Y = aG
	goto k
l:
	Z = aI
	goto m
n:
	d = aK
	goto o
p:
	e = aL
	goto q
r:
	aa = d
	goto s
t:
	ac = -1
	goto u
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l3
P:
	af = aO
	goto Q
R:
	ag = aQ
	goto S
T:
	f = aS
	goto U
V:
	g = aT
	goto W
X:
	ah = f
	goto Y
Z:
	aj = -1
	goto aa
ac:
	Q = N
at:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 0 {
		Q = al
		goto at
	}
	h = Q
	goto ae
ag:
	an = aV
	goto ah
ai:
	ao = aX
	goto aj
ak:
	j = aZ
	goto al
am:
	k = a0
	goto an
ao:
	ap = j
	goto ap
aq:
	ar = -1
	goto ar
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	return h
A:
	av = a2
	goto B
C:
	aw = a4
	goto D
E:
	l = a6
	goto F
G:
	n = a7
	goto H
I:
	ax = l
	goto J
K:
	az = -1
	goto L
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = U
	return U + 4
N:
	o = V
	q = aB
	W = o
	b = q
g:
	aC = b + 16
	a9 = Fn15126(m, l4, aC)
	a = m.M
	if -1 < base.I32_extend8_s(a9) {
		goto au
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aD != 0 {
		o = b
		q = aD
		W = o
		b = q
		goto g
	}
	H = b
	J = b
	goto a
h:
	H = b
	J = aE
	goto a
au:
	ba = Fn15126(m, aC, l4)
	a = m.M
	if -1 < base.I32_extend8_s(ba) {
		H = b
		J = W
		goto a
	}
	aE = b + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aF != 0 {
		o = aE
		q = aF
		W = o
		b = q
		goto g
	}
	goto h
	goto h
}
func Fn24515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, l, A, C, D, E, n, b, F, G, H, J, K, L, N i
	var O, P, Q, d, e, o, R, S, f, g, q, T, h, U, r, s i
	var t, w, x, V, y, W, k i
	var X j
	_ = P
	z = m.G0
	c = z - 64
	m.G0 = c
	l = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if A != l {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 287002
	*I(p.Add(a, u(c))) = 780750
	Fn52178(m, 1221, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = l
b:
	m.G0 = c + 64
	return k
d:
	D = *I(p.Add(a, v(u(l1))+4))
	E = *I(p.Add(a, v(u(l1))+12))
	n = 0
	b = Fn20689(m, c+12, D, E, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+4))
	H = Fn16390(m, G, 20000, c+63)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if H != 0 {
		d = 1
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = Fn10068(m, K, b, l0+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	d = L
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == o {
		goto f
	}
	R = *I(p.Add(a, v(u(b))+16))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	f = e * 40
	g = e
g:
	q = base.I32_div_u_s(g, i(25))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<2+q<<2)), 0, 4)))
	h = T + (f - q*1000)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	r = 1
	s = i(u(U) >> (uint(r) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = s
	t = g + r
	if o != t {
		f = f + 40
		g = t
		goto g
	}
f:
	w = *I(p.Add(a, u(b)))
	x = 0
	*I(p.Add(a, u(b))) = x
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	y = i(u(V) >> 1)
	*I(p.Add(a, v(u(b))+24)) = y
	*I(p.Add(a, v(u(b))+20)) = y
	if w == x {
		k = d
		goto b
	}
	Fn20692(m, b, w)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		k = d
		goto b
	}
a:
	return 0
c:
	O = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn20728(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn25625(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, D, o, E, e, F, G, H, J, f, g, q, r, K, c i
	var L, s, N, t, O, h, P, Q, R, T, d, U, w, x, y, z i
	var j, k, V, A, C i
	l = l0 + 72
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	D = *I(p.Add(a, v(u(l0))+60))
	if n == D {
		goto d
	}
	o = n + -4
	*I(p.Add(a, v(u(l0))+64)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = E
e:
	if f != -2147483648 {
		q = f
		goto b
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(g)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 70, 1))) = b(g)
	return g
b:
	r = *I(p.Add(a, v(u(l0))+24))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if base.I32_extend8_s(q) != K {
		goto a
	}
	c = r + 1
f:
	L = *I(p.Add(a, v(u(l0))+28))
	if c != L {
		goto g
	}
	return 0
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if e != F {
		*I(p.Add(a, v(u(l0))+88)) = e + 1
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		q = G
		goto b
	}
	H = Fn52090(m, l)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		f = H
		goto e
	}
h:
	return 0
i:
	w = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = d
	x = w + 4
	*I(p.Add(a, v(u(l0))+64)) = x
	y = c + -1
	z = *I(p.Add(a, v(u(l0))+24))
	if y == z {
		goto a
	}
	j = x
	k = y
j:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = V
	A = j + 4
	*I(p.Add(a, v(u(l0))+64)) = A
	C = k + -1
	if C != z {
		j = A
		k = C
		goto j
	}
	goto a
g:
	s = *I(p.Add(a, v(u(l0))+64))
	N = *I(p.Add(a, v(u(l0))+60))
	if s == N {
		goto k
	}
	t = s + -4
	*I(p.Add(a, v(u(l0))+64)) = t
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	d = O
c:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if base.I32_extend8_s(d) == U {
		c = c + 1
		goto f
	}
	goto i
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if h != P {
		*I(p.Add(a, v(u(l0))+88)) = h + 1
		Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
		d = Q
		goto c
	}
	R = Fn52090(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	d = R
	goto c
}
func Fn26026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, aH, g, n, o, d, h, q, r, s, t, w, aI, x, y i
	var z, A, B, aJ, k, l, aK, C, D, E, F, G, b, H, aL, K i
	var L, N, O, P, Q, R, aM, S, T, U, V, W, X, Y, aN, Z i
	var aa, ab, ac, ad, ae, af, aO, ag, ah, ai, aj, ak, al, am, aP, an i
	var ao, ap, aq, ar, as, at, aQ, au, av, aw, ax, ay, az, aA, aR, aB i
	var aC, aD, aE, aF i
	var aG, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	n = 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+e*n)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+f*n)), 4, 4)))
	if o == d {
		h = base.B2i32(e < f)
	} else {
		h = base.B2i32(o < d)
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+q*12)), 4, 4)))
	if d == r {
		s = base.B2i32(f < q)
	} else {
		s = base.B2i32(d < r)
	}
	if s != 0 {
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		if h == 0 {
			aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = aW
			*J(p.Add(a, u(l1))) = c
			k = *I(p.Add(a, u(l2)))
			l = base.I32_wrap_i64(c)
			aK = *I(p.Add(a, u(l5)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
			D = 12
			E = *I(p.Add(a, base.MemoryEA(m, v(u(C+k*D)), 4, 4)))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(C+l*D)), 4, 4)))
			if E == F {
				G = base.B2i32(k < l)
			} else {
				G = base.B2i32(E < F)
			}
			if G != 1 {
				b = k
			} else {
				aX = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = aX
				*J(p.Add(a, u(l2))) = c
				b = l
			}
		} else {
			aV = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = aV
			*J(p.Add(a, u(l2))) = c
			b = base.I32_wrap_i64(c)
		}
	} else {
		if h == 0 {
			b = e
		} else {
			aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			aS = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = aS
			*J(p.Add(a, u(l2))) = aG
			t = *I(p.Add(a, u(l1)))
			w = *I(p.Add(a, u(l0)))
			aI = *I(p.Add(a, u(l5)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
			y = 12
			z = *I(p.Add(a, base.MemoryEA(m, v(u(x+t*y)), 4, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+w*y)), 4, 4)))
			if z == A {
				B = base.B2i32(t < w)
			} else {
				B = base.B2i32(z < A)
			}
			if B == 1 {
				aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				aU = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aU
				*J(p.Add(a, u(l1))) = aT
				aJ = *I(p.Add(a, u(l2)))
				b = aJ
			} else {
				b = base.I32_wrap_i64(aG)
			}
		}
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aL = *I(p.Add(a, u(l5)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	L = 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+H*L)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K+b*L)), 4, 4)))
	if N == O {
		P = base.B2i32(H < b)
	} else {
		P = base.B2i32(N < O)
	}
	if P != 1 {
	} else {
		aY = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = aZ
		*J(p.Add(a, u(l3))) = aY
		Q = *I(p.Add(a, u(l2)))
		R = *I(p.Add(a, u(l1)))
		aM = *I(p.Add(a, u(l5)))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
		T = 12
		U = *I(p.Add(a, base.MemoryEA(m, v(u(S+Q*T)), 4, 4)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(S+R*T)), 4, 4)))
		if U == V {
			W = base.B2i32(Q < R)
		} else {
			W = base.B2i32(U < V)
		}
		if W != 1 {
		} else {
			a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			a1 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = a1
			*J(p.Add(a, u(l2))) = a0
			X = *I(p.Add(a, u(l1)))
			Y = *I(p.Add(a, u(l0)))
			aN = *I(p.Add(a, u(l5)))
			Z = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
			aa = 12
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+X*aa)), 4, 4)))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+Y*aa)), 4, 4)))
			if ab == ac {
				ad = base.B2i32(X < Y)
			} else {
				ad = base.B2i32(ab < ac)
			}
			if ad != 1 {
			} else {
				a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				a3 = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = a3
				*J(p.Add(a, u(l1))) = a2
			}
		}
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	af = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, u(l5)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	ah = 12
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ae*ah)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ag+af*ah)), 4, 4)))
	if ai == aj {
		ak = base.B2i32(ae < af)
	} else {
		ak = base.B2i32(ai < aj)
	}
	if ak != 1 {
	} else {
		a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		*J(p.Add(a, u(l3))) = a5
		*J(p.Add(a, u(l4))) = a4
		al = *I(p.Add(a, u(l3)))
		am = *I(p.Add(a, u(l2)))
		aP = *I(p.Add(a, u(l5)))
		an = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
		ao = 12
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+al*ao)), 4, 4)))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(an+am*ao)), 4, 4)))
		if ap == aq {
			ar = base.B2i32(al < am)
		} else {
			ar = base.B2i32(ap < aq)
		}
		if ar != 1 {
		} else {
			a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			a7 = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = a7
			*J(p.Add(a, u(l3))) = a6
			as = *I(p.Add(a, u(l2)))
			at = *I(p.Add(a, u(l1)))
			aQ = *I(p.Add(a, u(l5)))
			au = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
			av = 12
			aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+as*av)), 4, 4)))
			ax = *I(p.Add(a, base.MemoryEA(m, v(u(au+at*av)), 4, 4)))
			if aw == ax {
				ay = base.B2i32(as < at)
			} else {
				ay = base.B2i32(aw < ax)
			}
			if ay != 1 {
			} else {
				a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				a9 = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = a9
				*J(p.Add(a, u(l2))) = a8
				az = *I(p.Add(a, u(l1)))
				aA = *I(p.Add(a, u(l0)))
				aR = *I(p.Add(a, u(l5)))
				aB = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
				aC = 12
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB+az*aC)), 4, 4)))
				aE = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aA*aC)), 4, 4)))
				if aD == aE {
					aF = base.B2i32(az < aA)
				} else {
					aF = base.B2i32(aD < aE)
				}
				if aF != 1 {
				} else {
					ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					bb = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = bb
					*J(p.Add(a, u(l1))) = ba
				}
			}
		}
	}
	return
}
func Fn26254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, d, E, t, l, F, G, H, g, K, L, N, O, P, w i
	var Q, x, y, z, h, n, o, q, R, k, r, c, S, e i
	var T, U, f, s, A j
	_ = R
	C = l2
	D = m.G0
	d = D - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(C)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	t = *I(p.Add(a, v(u(l0))+168))
	l = *I(p.Add(a, v(u(l0))+120))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 124, 4)))
	T = m.T0[G].(func(*base.Module, i, i, i) j)(m, l, l1, d+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+120))
	U = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 107, 1))))
	K = i(*B(p.Add(a, v(u(g))+106)))
	if K != 1 {
		goto c
	}
	L = *I(p.Add(a, u(g)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 120, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	w = O + -2
	switch w {
	case 0, 2:
		y = l
		goto d
	default:
	}
	Q = i(*B(p.Add(a, v(u(d))+15)))
	if l1 != 0 {
		goto e
	}
	x = Q
f:
	y = x
d:
	switch w {
	case 0, 2:
		goto c
	default:
		e = y
	}
a:
	m.G0 = d + 16
	return e
b:
	return 0
c:
	z = i(*B(p.Add(a, v(u(d))+15)))
	f = U<<63 ^ T + base.I64_extend_i32_u(l1&(z^1))
	h = E + -1
	if h != 0 {
		goto g
	}
	c = 0
h:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(t+c<<3)), 0, 8)))
	if l1 == 0 {
		goto i
	}
	if f < A {
		e = c
		goto a
	}
	if u(c) < u(h) {
		goto j
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 301, 1))))
	if S != 0 {
		e = c
		goto a
	}
j:
	e = c + 1
	goto a
e:
	x = 0
	goto f
g:
	n = h
	o = 0
k:
	q = i(u(n+o) >> 1)
	s = *J(p.Add(a, base.MemoryEA(m, v(u(t+q<<3)), 0, 8)))
	R = base.B2i32(s < f)
	if s < f {
		goto l
	}
	k = q
m:
	if s < f {
		goto n
	}
	r = o
o:
	if u(r) < u(k) {
		n = k
		o = r
		goto k
	}
	c = k
	goto h
l:
	k = n
	goto m
n:
	r = q + 1
	goto o
i:
	e = c + z&base.B2i32(u(c) < u(h))&base.B2i32(f == A) + 1
	goto a
}
func Fn26681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, e, n, f, g, o, q, r, s, t, w, c, x, y, z i
	var h, A, C, D, E, F, G, H, k, K, L, N, O, P, Q, R i
	var T i
	var d, U j
	_, _, _, _ = q, y, C, E
	l = m.G0
	b = l - 48
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn26678(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 424, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9080, 1))))
	if o != 1 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = d
	q = m.T0[f].(func(*base.Module, i, i) i)(m, g, b+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn26679(m, b+32, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+16)) = t
	Fn52178(m, 3889, 0, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
c:
	c = Fn9646(m, b+32, 1540520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn7953(m, c, 1500790, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = base.I32_wrap_i64(d)
	A = Fn9478(m, h)
	a = m.M
	C = Fn7953(m, c, h, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn7953(m, c, 1500790, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if H < 0 {
		goto e
	}
	k = c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	Fn52178(m, 3889, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Q = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < Q {
		goto d
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
	goto d
a:
	return
b:
	L = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < N {
		goto g
	}
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
e:
	k = G
	goto f
}
func Fn27114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, h, H, J, K, k, L, q, r, l, b, c, N, e, O i
	var P, Q, R, s, T, U, n, V, W, X, t, Y, Z, aa, ab, w i
	var ac, ad, o, ae, af, ag, x, ah, ai, y, z, aj, ak, A, f, C i
	var g, al, D, E, F i
	var am j
	_ = al
	G = m.G0
	d = G - 16
	m.G0 = d
	h = Fn9478(m, l0)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 376, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 316, 4)))
	k = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if q != r {
		goto c
	}
	F = 0
d:
	m.G0 = d + 16
	return F
c:
	if H != 0 {
		goto e
	}
	l = 10818848
f:
	b = q
	c = 0
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = N + 32
	O = Fn46362(m, l0, h, l2, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = c
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-48)), 0, 4)))
	s = e + R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	n = m.T0[U].(func(*base.Module, i) i)(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if X < 0 {
		goto h
	}
	t = n
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+h+Y)), 0, 1))))
	if Z == 48 {
		f = c
		goto b
	}
	aa = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-48)), 0, 4)))
	w = e + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	o = m.T0[ad].(func(*base.Module, i) i)(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if ag < 0 {
		goto j
	}
	x = o
k:
	ah = *I(p.Add(a, v(u(l))+4))
	am = Fn9458(m, x+h+ah, d+12, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = base.I32_wrap_i64(am)
	if u(y) < u(c) {
		goto l
	}
	z = y
m:
	aj = *I(p.Add(a, v(u(d))+12))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if ak != 0 {
		goto n
	}
	A = z
o:
	f = A
b:
	C = b + 4
	g = *I(p.Add(a, v(u(k))+4))
	al = base.B2i32(b == g)
	if b == g {
		goto p
	}
	D = C
q:
	if b == g {
		goto r
	}
	E = C
s:
	if E != r {
		b = D
		c = f
		goto g
	}
	F = f
	goto d
a:
	return 0
e:
	l = l2 + 376
	goto f
h:
	t = W
	goto i
j:
	x = af
	goto k
l:
	z = c
	goto m
n:
	A = c
	goto o
p:
	D = b
	goto q
r:
	E = g
	goto s
}
func Fn28163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, h, G, K, k, l, n, c, d, L, N, O, o, q, P, Q i
	var r, R, e, S, T, V, W, X, f, Y, Z, s, aa, ab, ac, ad i
	var t, w, ae, x, g, af, ag, y, z, ah, ai, A, C, aj, ak, al i
	var am, an i
	var D, ao, E j
	Fn28164(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if h == 0 {
		goto d
	}
	G = Fn28273(m, h, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
d:
	k = *I(p.Add(a, v(u(l0))+4))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if D&64 == 0 {
		E = D
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = k
		goto f
	}
	c = n
	d = l + 4
g:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 101, 1))))
	if L&64 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = O + i(u(o)>>3)
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	Q = i(j(P) | j(i(1)<<(uint(o&7)%32)))
	*B(p.Add(a, u(q))) = b(Q)
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r != 0 {
		c = r
		d = d + 4
		goto g
	}
	R = *I(p.Add(a, v(u(l0))+4))
	e = R
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 152, 4)))
	m.T0[T].(func(*base.Module, i))(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+4))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	E = ao
e:
	if E&524288 == 0 {
		goto i
	}
	X = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 444, 4)))
	if f != 64 {
		goto j
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if Y == 1 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	if Z == 2 {
		goto b
	}
k:
	s = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 448, 4)))
	m.T0[ab].(func(*base.Module, i))(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	C = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 152, 4)))
	m.T0[ak].(func(*base.Module, i))(m, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	am = *I(p.Add(a, v(u(l0))+176))
	if am == 0 {
		goto c
	}
	Fn28165(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	return
a:
	return
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	t = *I(p.Add(a, v(u(l0))+160))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+f*112)), 12, 4)))
	if w == 0 {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t+f*112)), 52, 4)))
	x = w * 24
	g = ae + 16
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	y = ag + -1
	z = af + i(u(y)>>3)
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ai = i(j(ah) | j(i(1)<<(uint(y&7)%32)))
	*B(p.Add(a, u(z))) = b(ai)
	A = x + -24
	if A != 0 {
		x = A
		g = g + 24
		goto m
	}
l:
	goto b
	goto b
}
func Fn28343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, j, o, q, k, f, e, g, r, s, t, w, x, y, z i
	var A, B, C, D, h, E, F, G, b, H, J, K, l, L, N, c i
	n = m.G0
	d = n - 16
	m.G0 = d
	j = 1
	switch l3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	default:
		c = j
	}
a:
	m.G0 = d + 16
	return c
e:
	k = l0
	f = 0
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if g != 0 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	Fn52178(m, 3011, 0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = j
	goto a
d:
	o = Fn28344(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto a
	}
b:
	return 0
h:
	if l3 == 1 {
		l = e
		goto c
	}
	if f != 0 {
		l = f
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(D-h) < 8 {
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 8
	b = h
j:
	if b != 0 {
		goto k
	}
	c = 1
	goto a
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i, i, i) i)(m, 16043876, t, w, x, y, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		k = e
		f = e
		goto f
	}
	goto h
c:
	L = Fn28345(m, l0, l2, l, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = L
	goto a
i:
	E = Fn52150(m, l1, 8)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = E
		goto j
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if J != l0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b
l:
	*I(p.Add(a, u(l0))) = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = K + 1
	c = 0
	goto a
}
func Fn28509(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, k, d, l, e, n, o, q, r, c, s, t, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q j
	_, _, _, _, _ = h, o, x, H, O
	f = m.G0
	b = f - 176
	m.G0 = b
	base.MemoryCopy(m, b+36, l0+40, i(140))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	h = Fn28510(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 108
	*I(p.Add(a, v(u(b))+28)) = 515514
	*I(p.Add(a, v(u(b))+24)) = 18365852
	d = 18365852
	l = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if l&15 != 0 {
		goto d
	}
	e = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if n == e {
		goto e
	}
d:
	o = Fn9547(m, d, 0)
	a = m.M
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	c = Fn9782(m, b+12, b+40, q+r+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = Fn28511(m, 18365904, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn28512(m, 18365904, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn28513(m, b+36, g&1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
f:
	O = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 176
	return z
a:
	return 0
c:
	G = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn12971(m, b+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
b:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn28563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, b, c, r, s, t, w, f, k, l, n, d, x, y, z i
	var A, B, C, o, D, g, h i
	var E, F j
	_ = z
	e = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l0
	*I(p.Add(a, v(u(b))+36)) = e
	*I(p.Add(a, v(u(b))+32)) = e
	*I(p.Add(a, v(u(b))+24)) = 10835104
	*I(p.Add(a, v(u(b))+20)) = 15967
	*I(p.Add(a, v(u(b))+28)) = e
	c = Fn9012(m, 20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + 28
	*I(p.Add(a, v(u(c))+12)) = b + 36
	*I(p.Add(a, v(u(c))+8)) = b + 40
	*I(p.Add(a, v(u(c))+4)) = b + 32
	*I(p.Add(a, u(c))) = b + 44
	*I(p.Add(a, v(u(b))+12)) = c
	s = Fn28545(m, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	Fn9018(m, c, 20)
	a = m.M
	if s != 0 {
		h = 1
		goto c
	}
	f = 0
	k = *I(p.Add(a, v(u(b))+28))
	if k == f {
		g = f
		goto d
	}
	l = 0
	n = *I(p.Add(a, v(u(b))+36))
	if n == l {
		g = l
		goto d
	}
	d = Fn9012(m, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = k
	o = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(d))+4)) = o
	D = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = D
	g = d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	h = f
c:
	m.G0 = b + 48
	return h
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	if y == 0 {
		goto g
	}
	m.ExcPending = 1
	goto b
e:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 20)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
g:
	m.G0 = b
	z = Fn9042(m, i(F))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = 1
	goto c
f:
	return 0
}
func Fn28687(m *base.Module, l0 int32) int32 {
	var a i
	switch l0 {
	case 0:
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
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		a = 782577
		goto q
	default:
	}
	switch l0 + -243 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	default:
	}
	a = 1016445
q:
	return a
r:
	return 1016457
n:
	return 833244
B:
	return 898938
p:
	return 833170
x:
	return 1006222
b:
	return 752759
h:
	return 836674
l:
	return 927860
C:
	return 899512
c:
	return 770952
w:
	return 785449
g:
	return 878768
o:
	return 916940
y:
	return 1006232
z:
	return 1006262
i:
	return 896594
d:
	return 896598
t:
	return 845431
j:
	return 1055306
D:
	return 750210
e:
	return 788572
v:
	return 863237
f:
	return 936065
a:
	return 882979
u:
	return 882976
m:
	return 927802
k:
	return 917621
s:
	return 862577
A:
	return 1006576
}
func Fn28909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, l, g, D, E, h, e, f, n, d, F, G, o, c, q i
	var r, s, t, H, K, L, w, x, N, O, k, P, Q, R, y, S i
	var z, T i
	var U, V, W j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, v(u(l0))+4))
	if -1 < C {
		goto d
	}
	l = A
e:
	if u(l1) <= u(l) {
		goto b
	}
	g = Fn52206(m, l1<<5, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if g != 0 {
		goto f
	}
	return 1
b:
	return 0
d:
	l = 16
	goto e
f:
	E = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, v(u(l0))+4))
	if h < 0 {
		goto g
	}
	e = h
h:
	if e == 0 {
		z = h
		goto i
	}
	f = 0
	n = e
j:
	d = g + f
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	if G < 0 {
		goto k
	}
	o = l0 + 8
l:
	c = o + f
	q = c + 24
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))) = b(r)
	if r != 1 {
		goto m
	}
	s = 4
	t = c + s
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 1))) = b(H)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	L = 1
	*B(p.Add(a, u(t))) = b(L)
a:
	y = n + -1
	if y != 0 {
		f = f + 32
		n = y
		goto j
	}
	S = *I(p.Add(a, v(u(l0))+4))
	z = S
i:
	if -1 < z {
		goto n
	}
	T = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, T)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = e
	goto b
c:
	return 0
g:
	e = E
	goto h
k:
	o = F
	goto l
m:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
	w = 14
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = V
	x = 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 8))) = W
	N = i(*B(p.Add(a, u(q))))
	if N != 1 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if O&1 != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn29135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, A, C, g, c, h, D, f, E, l, F, n, G, H, K i
	var L, o, d, N, q, r, O, s, P, Q, t, R, w, S, e, x i
	var y i
	var T j
	_, _ = G, K
	z = m.G0
	b = z - 176
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6533, 1))))
	if A != 0 {
		goto d
	}
	x = 1
e:
	m.G0 = b + 176
	return x
a:
	x = base.B2i32(e&l2 == 0)
	goto e
c:
	if c&l2 == 0 {
		e = c
		goto a
	}
	h = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6488, 4)))
	y = l0 + i(k[9])
	f = l0 + 6488
	E = *I(p.Add(a, v(u(l0))+v(k[10])))
	if E < h {
		goto f
	}
	l = f
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if F&l2 != 0 {
		e = c
		goto a
	}
	base.MemoryFill(m, b+20, i(0), i(156))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	*I(p.Add(a, v(u(b))+12)) = l1
	n = 8
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 10840096, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = H
	T = *J(p.Add(a, k[11]))
	*J(p.Add(a, u(b))) = T
	K = Fn26360(m, l0, b, 5, n, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	o = *I(p.Add(a, v(u(l0))+v(k[10])))
	d = h
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if o < 0 {
		goto j
	}
	q = f
k:
	r = q + d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = b + 12 + d
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s+60)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 4)))
	*I(p.Add(a, u(r))) = O | P&(Q^-1)
	t = d + 4
	if t != 52 {
		d = t
		goto i
	}
	R = *I(p.Add(a, u(y)))
	if o < 0 {
		goto l
	}
	w = f
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w+l1<<2)), 0, 4)))
	e = S
	goto a
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 18367232, 4)))
	if l0 == 0 {
		e = g
		goto a
	}
	c = g
	goto c
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 18367232, 4)))
	c = C
	goto c
f:
	l = D
	goto g
h:
	return 0
j:
	q = N
	goto k
l:
	w = R
	goto m
}
func Fn29680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn29685(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn29685(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn29685(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn29685(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn29685(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn29685(m, a, v)
	w = ag
	goto f
}
func Fn29720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 100
	z = l1 + -60
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 100
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 100
	G = l + -60
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 100
	L = q + 260
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 100
	N = t + -60
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 100
	E = h + 260
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn29723(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn29723(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn29723(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn29723(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn29723(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn29723(m, a, v)
	w = ag
	goto f
}
func Fn30123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn30126(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn30126(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn30126(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn30126(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn30126(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn30126(m, a, v)
	w = ag
	goto f
}
func Fn30158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 100
	z = l1 + -60
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 100
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 100
	G = l + -60
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 100
	L = q + 260
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 100
	N = t + -60
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 100
	E = h + 260
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn30161(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn30161(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn30161(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn30161(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn30161(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn30161(m, a, v)
	w = ag
	goto f
}
func Fn30312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 288
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(144))
	y = a + 36
	z = l1 + -108
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 144
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 144
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -144
	F = a + 36
	G = l + -108
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 144
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(144))
	J = 144
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 144
	K = a + 36
	L = q + 180
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -144
	M = a + 36
	N = t + -108
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 144
	D = a + 36
	E = h + 180
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn30315(m, a, l1+-144)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn30315(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn30315(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn30315(m, a, n)
	o = aa
	goto d
p:
	x = c + -144
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(144))
w:
	base.MemoryCopy(m, x, a, i(144))
	m.G0 = a + 288
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn30315(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn30315(m, a, v)
	w = ag
	goto f
}
func Fn30345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 288
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(144))
	y = a + 92
	z = l1 + -52
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 144
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 92
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 144
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -144
	F = a + 92
	G = l + -52
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 144
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(144))
	J = 144
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 144
	K = a + 92
	L = q + 236
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -144
	M = a + 92
	N = t + -52
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 144
	D = a + 92
	E = h + 236
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn30348(m, a, l1+-144)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn30348(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn30348(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn30348(m, a, n)
	o = aa
	goto d
p:
	x = c + -144
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(144))
w:
	base.MemoryCopy(m, x, a, i(144))
	m.G0 = a + 288
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn30348(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn30348(m, a, v)
	w = ag
	goto f
}
func Fn30758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn30761(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn30761(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn30761(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn30761(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn30761(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn30761(m, a, v)
	w = ag
	goto f
}
func Fn32795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn32798(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn32798(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn32798(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn32798(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn32798(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn32798(m, a, v)
	w = ag
	goto f
}
func Fn33577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var aV, ao, ap, aW, aX j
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
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aV
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ao
	*J(p.Add(a, v(u(b))+56)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+40)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+32)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ap
	*I(p.Add(a, v(u(b))+48)) = 10841392
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aW
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn33587(m, l0, b+32, az, T, l5)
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
	e = Fn33588(m, b, aC, T, b+32)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 32
	Fn33451(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn33597(m, e+16)
	a = m.M
	aT = Fn33597(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 32
	Fn33451(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aX)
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
	h = b + 32
	K = Fn33593(m, l0, h)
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
	ah = Fn33594(m, l0, af)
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
func Fn34024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var aV, ao, ap, aW, aX j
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
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aV
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ao
	*J(p.Add(a, v(u(b))+56)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+40)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+32)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ap
	*I(p.Add(a, v(u(b))+48)) = 10841392
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aW
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn34029(m, l0, b+32, az, T, l5)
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
	e = Fn33588(m, b, aC, T, b+32)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 32
	Fn33451(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn33597(m, e+16)
	a = m.M
	aT = Fn33597(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 32
	Fn33451(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aX)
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
	h = b + 32
	K = Fn34032(m, l0, h)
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
	ah = Fn34033(m, l0, af)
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
func Fn34548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var aV, ao, ap, aW, aX j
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
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aV
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ao
	*J(p.Add(a, v(u(b))+56)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+40)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+32)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ap
	*I(p.Add(a, v(u(b))+48)) = 10841392
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aW
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn34553(m, l0, b+32, az, T, l5)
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
	e = Fn33588(m, b, aC, T, b+32)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 32
	Fn33451(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn33597(m, e+16)
	a = m.M
	aT = Fn33597(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 32
	Fn33451(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aX)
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
	h = b + 32
	K = Fn34556(m, l0, h)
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
	ah = Fn34557(m, l0, af)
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
func Fn34693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, b, A, O, as, at, au, P, av, Q, aw, C, E, ax, ay, R i
	var S, az, T, aA, aB, aC, e, aD, aE, aF, aG, F, f, G, H, g i
	var aH, U, aI, V, W, aJ, aK, X, Y, Z, aa, n, h, K, ab, ac i
	var aL, ad, L, k, c, N, o, ae, af, ag, ah, q, r, aM, aN, s i
	var t, w, ai, aO, aP, aj, aQ, aR, ak, x, al, aS, aT, am, aU, an i
	var y i
	var aV, ao, ap, aW, aX j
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
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aV
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ao
	*J(p.Add(a, v(u(b))+56)) = ao
	S = 0
	*I(p.Add(a, v(u(b))+40)) = S
	ap = 0
	*J(p.Add(a, v(u(b))+32)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ap
	*I(p.Add(a, v(u(b))+48)) = 10841392
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aW
	az = *I(p.Add(a, u(l1)))
	T = R + 20
	aA = Fn34698(m, l0, b+32, az, T, l5)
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
	e = Fn33588(m, b, aC, T, b+32)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 32
	Fn33451(m, y+12)
	a = m.M
	m.G0 = y + an
	m.G0 = b + 96
	return am
e:
	aS = Fn33597(m, e+16)
	a = m.M
	aT = Fn33597(m, e+4)
	a = m.M
	am = al
	goto d
c:
	aQ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = m.G0
	ak = 16
	x = aR - ak
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 32
	Fn33451(m, x+12)
	a = m.M
	m.G0 = x + ak
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aX)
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
	h = b + 32
	K = Fn34701(m, l0, h)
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
	ah = Fn34702(m, l0, af)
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
func Fn37236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 288
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(144))
	y = a + 36
	z = l1 + -108
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 144
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 144
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -144
	F = a + 36
	G = l + -108
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 144
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(144))
	J = 144
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 144
	K = a + 36
	L = q + 180
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -144
	M = a + 36
	N = t + -108
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 144
	D = a + 36
	E = h + 180
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn37239(m, a, l1+-144)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn37239(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn37239(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn37239(m, a, n)
	o = aa
	goto d
p:
	x = c + -144
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(144))
w:
	base.MemoryCopy(m, x, a, i(144))
	m.G0 = a + 288
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn37239(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn37239(m, a, v)
	w = ag
	goto f
}
func Fn37258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 288
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(144))
	y = a + 92
	z = l1 + -52
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 144
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 92
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 144
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -144
	F = a + 92
	G = l + -52
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 144
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(144))
	J = 144
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 144
	K = a + 92
	L = q + 236
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -144
	M = a + 92
	N = t + -52
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 144
	D = a + 92
	E = h + 236
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn37261(m, a, l1+-144)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn37261(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn37261(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn37261(m, a, n)
	o = aa
	goto d
p:
	x = c + -144
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(144))
w:
	base.MemoryCopy(m, x, a, i(144))
	m.G0 = a + 288
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn37261(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn37261(m, a, v)
	w = ag
	goto f
}
func Fn38133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -132
	H = c + 36
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 204
	O = c + 36
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -132
	Q = c + 36
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38135(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -132
	K = c + 36
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38135(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38135(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38135(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38135(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, y, q, d, L, r, N, O, P, Q, R, z, A, f, S i
	var s, T, U, V, W, X, C, l, g, Y, t, Z, aa, ab, ac, ad i
	var D, n, e, h, E, F, j, ae, w, af, ag, ah, ai, aj, G, H i
	var k, ak, x, al, am, an, ao, ap, J, o i
	K = m.G0
	c = K - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	y = 0
b:
	q = y + 168
	d = q + l1
	L = m.G0
	r = L - 16
	m.G0 = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if N != O {
		goto c
	}
	P = Fn38155(m, r+15, d, c)
	a = m.M
	z = P
d:
	m.G0 = r + 16
	if z != 0 {
		y = q
		goto b
	}
	if q == 168 {
		goto e
	}
	A = l2
f:
	f = A + -168
	S = m.G0
	s = S - 16
	m.G0 = s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	U = *I(p.Add(a, v(u(c))+104))
	if T != U {
		goto g
	}
	V = Fn38155(m, s+15, f, c)
	a = m.M
	C = V
h:
	m.G0 = s + 16
	if C == 0 {
		A = f
		goto f
	}
	n = f
a:
	e = d
	h = n
i:
	if u(h) <= u(e) {
		goto j
	}
	E = 168
	base.MemoryCopy(m, c+E, e, E)
	base.MemoryCopy(m, e, h, i(164))
	base.MemoryCopy(m, h, c+168, i(164))
	F = e
k:
	j = F + 168
	ae = m.G0
	w = ae - 16
	m.G0 = w
	af = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	ag = *I(p.Add(a, v(u(c))+104))
	if af != ag {
		goto l
	}
	ah = Fn38155(m, w+15, j, c)
	a = m.M
	G = ah
m:
	m.G0 = w + 16
	if G != 0 {
		F = j
		goto k
	}
	H = h
n:
	k = H + -168
	ak = m.G0
	x = ak - 16
	m.G0 = x
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	am = *I(p.Add(a, v(u(c))+104))
	if al != am {
		goto o
	}
	an = Fn38155(m, x+15, k, c)
	a = m.M
	J = an
p:
	m.G0 = x + 16
	if J == 0 {
		H = k
		goto n
	}
	e = j
	h = k
	goto i
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	z = base.B2i32(Q < R)
	goto d
e:
	l = l2
q:
	if u(l) <= u(d) {
		n = l
		goto a
	}
	g = l + -168
	Y = m.G0
	t = Y - 16
	m.G0 = t
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aa = *I(p.Add(a, v(u(c))+104))
	if Z != aa {
		goto r
	}
	ab = Fn38155(m, t+15, g, c)
	a = m.M
	D = ab
s:
	m.G0 = t + 16
	if D == 0 {
		l = g
		goto q
	}
	n = g
	goto a
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	C = base.B2i32(W < X)
	goto h
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	D = base.B2i32(ac < ad)
	goto s
j:
	o = e + -168
	if l1 == o {
		goto t
	}
	base.MemoryCopy(m, l1, o, i(164))
t:
	base.MemoryCopy(m, o, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(n) <= u(d)))
	*I(p.Add(a, u(l0))) = o
	m.G0 = c + 336
	return
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	G = base.B2i32(ai < aj)
	goto m
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	J = base.B2i32(ao < ap)
	goto p
}
func Fn38183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 176
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn38207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -68
	H = c + 100
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 268
	O = c + 100
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -68
	Q = c + 100
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38209(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -68
	K = c + 100
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38209(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38209(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38209(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38209(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, h, b, O, c, P, Q, R, j, k, l, S, T, n, o, q i
	var U, V, W, X, Y, d, r, s, t, Z, aa, w, x, y, ab, ac i
	var ad, ae, af, e, z, A, B, ag, ah, C, D, E, ai, aj, ak, al i
	var am, f, F, G, H, an, ao, J, K, L, ap, aq, ar, as, at, g i
	N = m.G0
	h = 176
	b = N - h
	m.G0 = b
	O = m.G0
	c = O - h
	m.G0 = c
	Fn38235(m, l0, l1, l2)
	a = m.M
	P = Fn38231(m, l3, l2)
	a = m.M
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	Q = Fn38231(m, l2, l1)
	a = m.M
	if Q == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	R = Fn38231(m, l1, l0)
	a = m.M
	if R == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	j = 36
	k = l4 + j
	l = l3 + j
	S = Fn29683(m, k, l)
	a = m.M
	if S == 0 {
		goto g
	}
	d = 1
c:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	r = 36
	s = l3 + r
	t = l2 + r
	Z = Fn29683(m, s, t)
	a = m.M
	if Z == 0 {
		goto h
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	z = 36
	A = l2 + z
	B = l1 + z
	ag = Fn29683(m, A, B)
	a = m.M
	if ag == 0 {
		goto i
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	F = 36
	G = l1 + F
	H = l0 + F
	an = Fn29683(m, G, H)
	a = m.M
	if an == 0 {
		goto j
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
g:
	T = Fn29684(m, k, l)
	a = m.M
	if T == 0 {
		d = 0
		goto c
	}
	n = 56
	o = l4 + n
	q = l3 + n
	U = Fn29687(m, o, q)
	a = m.M
	if U == 0 {
		goto k
	}
	V = Fn29651(m, l4, l3)
	a = m.M
	if V != 0 {
		W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
		d = base.B2i32(W < X)
		goto c
	}
k:
	Y = Fn29606(m, o, q)
	a = m.M
	d = Y
	goto c
h:
	aa = Fn29684(m, s, t)
	a = m.M
	if aa == 0 {
		e = 0
		goto d
	}
	w = 56
	x = l3 + w
	y = l2 + w
	ab = Fn29687(m, x, y)
	a = m.M
	if ab == 0 {
		goto l
	}
	ac = Fn29651(m, l3, l2)
	a = m.M
	if ac != 0 {
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		e = base.B2i32(ad < ae)
		goto d
	}
l:
	af = Fn29606(m, x, y)
	a = m.M
	e = af
	goto d
i:
	ah = Fn29684(m, A, B)
	a = m.M
	if ah == 0 {
		f = 0
		goto e
	}
	C = 56
	D = l2 + C
	E = l1 + C
	ai = Fn29687(m, D, E)
	a = m.M
	if ai == 0 {
		goto m
	}
	aj = Fn29651(m, l2, l1)
	a = m.M
	if aj != 0 {
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		f = base.B2i32(ak < al)
		goto e
	}
m:
	am = Fn29606(m, D, E)
	a = m.M
	f = am
	goto e
j:
	ao = Fn29684(m, G, H)
	a = m.M
	if ao == 0 {
		g = 0
		goto f
	}
	J = 56
	K = l1 + J
	L = l0 + J
	ap = Fn29687(m, K, L)
	a = m.M
	if ap == 0 {
		goto n
	}
	aq = Fn29651(m, l1, l0)
	a = m.M
	if aq != 0 {
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		g = base.B2i32(ar < as)
		goto f
	}
n:
	at = Fn29606(m, K, L)
	a = m.M
	g = at
	goto f
}
func Fn38240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, h, b, ai, c, aj, ak, al, am, an, j, k, l, ao, ap, n i
	var o, q, aq, ar, r, s, t, as, at, w, au, av, x, aw, ax, ay i
	var az, aA, d, aB, aC, y, z, A, aD, aE, B, C, D, aF, aG, E i
	var F, G, aH, aI, H, aJ, aK, J, aL, aM, aN, aO, aP, e, aQ, aR i
	var K, L, N, aS, aT, O, P, Q, aU, aV, R, S, T, aW, aX, U i
	var aY, aZ, V, a0, a1, a2, a3, a4, f, a5, a6, W, X, Y, a7, a8 i
	var Z, aa, ab, a9, ba, ac, ad, ae, bb, bc, af, bd, be, ag, bf, bg i
	var bh, bi, bj, g i
	ah = m.G0
	h = 176
	b = ah - h
	m.G0 = b
	ai = m.G0
	c = ai - h
	m.G0 = c
	Fn38242(m, l0, l1, l2)
	a = m.M
	aj = Fn38238(m, l3, l2)
	a = m.M
	if aj == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	ak = Fn38238(m, l2, l1)
	a = m.M
	if ak == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	al = Fn38238(m, l1, l0)
	a = m.M
	if al == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
f:
	m.G0 = c + 176
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if am != an {
		goto k
	}
	j = 36
	k = l4 + j
	l = l3 + j
	ao = Fn29683(m, k, l)
	a = m.M
	if ao == 0 {
		goto l
	}
	d = 1
a:
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	aB = *I(p.Add(a, v(u(l3))+104))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if aB != aC {
		goto m
	}
	y = 36
	z = l3 + y
	A = l2 + y
	aD = Fn29683(m, z, A)
	a = m.M
	if aD == 0 {
		goto n
	}
	e = 1
b:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	aQ = *I(p.Add(a, v(u(l2))+104))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if aQ != aR {
		goto o
	}
	K = 36
	L = l2 + K
	N = l1 + K
	aS = Fn29683(m, L, N)
	a = m.M
	if aS == 0 {
		goto p
	}
	f = 1
c:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	a5 = *I(p.Add(a, v(u(l1))+104))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if a5 != a6 {
		goto q
	}
	W = 36
	X = l1 + W
	Y = l0 + W
	a7 = Fn29683(m, X, Y)
	a = m.M
	if a7 == 0 {
		goto r
	}
	g = 1
d:
	if g == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
e:
	m.G0 = b + 176
	return
k:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	d = base.B2i32(az < aA)
	goto a
l:
	ap = Fn29684(m, k, l)
	a = m.M
	if ap == 0 {
		d = 0
		goto a
	}
	n = 56
	o = l4 + n
	q = l3 + n
	aq = Fn29687(m, o, q)
	a = m.M
	if aq == 0 {
		goto g
	}
	ar = Fn29651(m, l4, l3)
	a = m.M
	if ar == 0 {
		goto g
	}
	r = 32
	s = l3 + r
	t = l4 + r
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if as != at {
		goto s
	}
	w = 18368059
	au = Fn29689(m, w, t)
	a = m.M
	av = Fn29689(m, w, s)
	a = m.M
	d = base.B2i32(au < av)
	goto a
g:
	ay = Fn29606(m, o, q)
	a = m.M
	d = ay
	goto a
s:
	x = 18368060
	aw = Fn38159(m, x, t)
	a = m.M
	ax = Fn38159(m, x, s)
	a = m.M
	d = base.B2i32(aw < ax)
	goto a
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	e = base.B2i32(aO < aP)
	goto b
n:
	aE = Fn29684(m, z, A)
	a = m.M
	if aE == 0 {
		e = 0
		goto b
	}
	B = 56
	C = l3 + B
	D = l2 + B
	aF = Fn29687(m, C, D)
	a = m.M
	if aF == 0 {
		goto h
	}
	aG = Fn29651(m, l3, l2)
	a = m.M
	if aG == 0 {
		goto h
	}
	E = 32
	F = l2 + E
	G = l3 + E
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aH != aI {
		goto t
	}
	H = 18368059
	aJ = Fn29689(m, H, G)
	a = m.M
	aK = Fn29689(m, H, F)
	a = m.M
	e = base.B2i32(aJ < aK)
	goto b
h:
	aN = Fn29606(m, C, D)
	a = m.M
	e = aN
	goto b
t:
	J = 18368060
	aL = Fn38159(m, J, G)
	a = m.M
	aM = Fn38159(m, J, F)
	a = m.M
	e = base.B2i32(aL < aM)
	goto b
o:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	f = base.B2i32(a3 < a4)
	goto c
p:
	aT = Fn29684(m, L, N)
	a = m.M
	if aT == 0 {
		f = 0
		goto c
	}
	O = 56
	P = l2 + O
	Q = l1 + O
	aU = Fn29687(m, P, Q)
	a = m.M
	if aU == 0 {
		goto i
	}
	aV = Fn29651(m, l2, l1)
	a = m.M
	if aV == 0 {
		goto i
	}
	R = 32
	S = l1 + R
	T = l2 + R
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aW != aX {
		goto u
	}
	U = 18368059
	aY = Fn29689(m, U, T)
	a = m.M
	aZ = Fn29689(m, U, S)
	a = m.M
	f = base.B2i32(aY < aZ)
	goto c
i:
	a2 = Fn29606(m, P, Q)
	a = m.M
	f = a2
	goto c
u:
	V = 18368060
	a0 = Fn38159(m, V, T)
	a = m.M
	a1 = Fn38159(m, V, S)
	a = m.M
	f = base.B2i32(a0 < a1)
	goto c
q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = base.B2i32(bi < bj)
	goto d
r:
	a8 = Fn29684(m, X, Y)
	a = m.M
	if a8 == 0 {
		g = 0
		goto d
	}
	Z = 56
	aa = l1 + Z
	ab = l0 + Z
	a9 = Fn29687(m, aa, ab)
	a = m.M
	if a9 == 0 {
		goto j
	}
	ba = Fn29651(m, l1, l0)
	a = m.M
	if ba == 0 {
		goto j
	}
	ac = 32
	ad = l0 + ac
	ae = l1 + ac
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bb != bc {
		goto v
	}
	af = 18368059
	bd = Fn29689(m, af, ae)
	a = m.M
	be = Fn29689(m, af, ad)
	a = m.M
	g = base.B2i32(bd < be)
	goto d
j:
	bh = Fn29606(m, aa, ab)
	a = m.M
	g = bh
	goto d
v:
	ag = 18368060
	bf = Fn38159(m, ag, ae)
	a = m.M
	bg = Fn38159(m, ag, ad)
	a = m.M
	g = base.B2i32(bf < bg)
	goto d
}
func Fn38244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 176
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn38251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, h, b, ai, c, aj, ak, al, j, k, l, am, an, n, o, q i
	var ao, ap, r, s, aq, t, w, ar, x, as, d, y, z, A, at, au i
	var B, C, D, av, aw, E, F, ax, G, H, ay, J, az, e, K, L i
	var N, aA, aB, O, P, Q, aC, aD, R, S, aE, T, U, aF, V, aG i
	var f, W, X, Y, aH, aI, Z, aa, ab, aJ, aK, ac, ad, aL, ae, af i
	var aM, ag, aN, g i
	ah = m.G0
	h = 176
	b = ah - h
	m.G0 = b
	ai = m.G0
	c = ai - h
	m.G0 = c
	Fn38253(m, l0, l1, l2)
	a = m.M
	aj = Fn38249(m, l3, l2)
	a = m.M
	if aj == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	ak = Fn38249(m, l2, l1)
	a = m.M
	if ak == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	al = Fn38249(m, l1, l0)
	a = m.M
	if al == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	j = 100
	k = l4 + j
	l = l3 + j
	am = Fn29683(m, k, l)
	a = m.M
	if am == 0 {
		goto k
	}
	d = 1
c:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	y = 100
	z = l3 + y
	A = l2 + y
	at = Fn29683(m, z, A)
	a = m.M
	if at == 0 {
		goto l
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	K = 100
	L = l2 + K
	N = l1 + K
	aA = Fn29683(m, L, N)
	a = m.M
	if aA == 0 {
		goto m
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	W = 100
	X = l1 + W
	Y = l0 + W
	aH = Fn29683(m, X, Y)
	a = m.M
	if aH == 0 {
		goto n
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
k:
	an = Fn29684(m, k, l)
	a = m.M
	if an == 0 {
		d = 0
		goto c
	}
	n = 120
	o = l4 + n
	q = l3 + n
	ao = Fn29687(m, o, q)
	a = m.M
	if ao == 0 {
		goto g
	}
	ap = Fn29651(m, l4, l3)
	a = m.M
	if ap == 0 {
		goto g
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = aq
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ar
p:
	d = base.B2i32(t < x)
	goto c
g:
	as = Fn29606(m, o, q)
	a = m.M
	d = as
	goto c
l:
	au = Fn29684(m, z, A)
	a = m.M
	if au == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l3 + B
	D = l2 + B
	av = Fn29687(m, C, D)
	a = m.M
	if av == 0 {
		goto h
	}
	aw = Fn29651(m, l3, l2)
	a = m.M
	if aw == 0 {
		goto h
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto q
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ax
q:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = ay
r:
	e = base.B2i32(G < J)
	goto d
h:
	az = Fn29606(m, C, D)
	a = m.M
	e = az
	goto d
m:
	aB = Fn29684(m, L, N)
	a = m.M
	if aB == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l2 + O
	Q = l1 + O
	aC = Fn29687(m, P, Q)
	a = m.M
	if aC == 0 {
		goto i
	}
	aD = Fn29651(m, l2, l1)
	a = m.M
	if aD == 0 {
		goto i
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = aE
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto t
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = aF
t:
	f = base.B2i32(T < V)
	goto e
i:
	aG = Fn29606(m, P, Q)
	a = m.M
	f = aG
	goto e
n:
	aI = Fn29684(m, X, Y)
	a = m.M
	if aI == 0 {
		g = 0
		goto f
	}
	Z = 120
	aa = l1 + Z
	ab = l0 + Z
	aJ = Fn29687(m, aa, ab)
	a = m.M
	if aJ == 0 {
		goto j
	}
	aK = Fn29651(m, l1, l0)
	a = m.M
	if aK == 0 {
		goto j
	}
	ac = -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(ad) {
		ae = ac
		goto u
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 10889172, 4)))
	ae = aL
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(af) {
		ag = ac
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 10889172, 4)))
	ag = aM
v:
	g = base.B2i32(ae < ag)
	goto f
j:
	aN = Fn29606(m, aa, ab)
	a = m.M
	g = aN
	goto f
}
func Fn38440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -132
	H = c + 36
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 204
	O = c + 36
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -132
	Q = c + 36
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38442(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -132
	K = c + 36
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38442(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38442(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38442(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38442(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, y, q, d, L, r, N, O, P, Q, R, z, A, f, S i
	var s, T, U, V, W, X, C, l, g, Y, t, Z, aa, ab, ac, ad i
	var D, n, e, h, E, F, j, ae, w, af, ag, ah, ai, aj, G, H i
	var k, ak, x, al, am, an, ao, ap, J, o i
	K = m.G0
	c = K - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	y = 0
b:
	q = y + 168
	d = q + l1
	L = m.G0
	r = L - 16
	m.G0 = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if N != O {
		goto c
	}
	P = Fn38462(m, r+15, d, c)
	a = m.M
	z = P
d:
	m.G0 = r + 16
	if z != 0 {
		y = q
		goto b
	}
	if q == 168 {
		goto e
	}
	A = l2
f:
	f = A + -168
	S = m.G0
	s = S - 16
	m.G0 = s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	U = *I(p.Add(a, v(u(c))+104))
	if T != U {
		goto g
	}
	V = Fn38462(m, s+15, f, c)
	a = m.M
	C = V
h:
	m.G0 = s + 16
	if C == 0 {
		A = f
		goto f
	}
	n = f
a:
	e = d
	h = n
i:
	if u(h) <= u(e) {
		goto j
	}
	E = 168
	base.MemoryCopy(m, c+E, e, E)
	base.MemoryCopy(m, e, h, i(164))
	base.MemoryCopy(m, h, c+168, i(164))
	F = e
k:
	j = F + 168
	ae = m.G0
	w = ae - 16
	m.G0 = w
	af = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	ag = *I(p.Add(a, v(u(c))+104))
	if af != ag {
		goto l
	}
	ah = Fn38462(m, w+15, j, c)
	a = m.M
	G = ah
m:
	m.G0 = w + 16
	if G != 0 {
		F = j
		goto k
	}
	H = h
n:
	k = H + -168
	ak = m.G0
	x = ak - 16
	m.G0 = x
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	am = *I(p.Add(a, v(u(c))+104))
	if al != am {
		goto o
	}
	an = Fn38462(m, x+15, k, c)
	a = m.M
	J = an
p:
	m.G0 = x + 16
	if J == 0 {
		H = k
		goto n
	}
	e = j
	h = k
	goto i
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	z = base.B2i32(Q < R)
	goto d
e:
	l = l2
q:
	if u(l) <= u(d) {
		n = l
		goto a
	}
	g = l + -168
	Y = m.G0
	t = Y - 16
	m.G0 = t
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aa = *I(p.Add(a, v(u(c))+104))
	if Z != aa {
		goto r
	}
	ab = Fn38462(m, t+15, g, c)
	a = m.M
	D = ab
s:
	m.G0 = t + 16
	if D == 0 {
		l = g
		goto q
	}
	n = g
	goto a
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	C = base.B2i32(W < X)
	goto h
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	D = base.B2i32(ac < ad)
	goto s
j:
	o = e + -168
	if l1 == o {
		goto t
	}
	base.MemoryCopy(m, l1, o, i(164))
t:
	base.MemoryCopy(m, o, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(n) <= u(d)))
	*I(p.Add(a, u(l0))) = o
	m.G0 = c + 336
	return
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	G = base.B2i32(ai < aj)
	goto m
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	J = base.B2i32(ao < ap)
	goto p
}
func Fn38485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 176
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn38509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -68
	H = c + 100
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 268
	O = c + 100
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -68
	Q = c + 100
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38511(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -68
	K = c + 100
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38511(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38511(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38511(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38511(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, h, b, O, c, P, Q, R, j, k, l, S, T, n, o, q i
	var U, V, W, X, Y, d, r, s, t, Z, aa, w, x, y, ab, ac i
	var ad, ae, af, e, z, A, B, ag, ah, C, D, E, ai, aj, ak, al i
	var am, f, F, G, H, an, ao, J, K, L, ap, aq, ar, as, at, g i
	N = m.G0
	h = 176
	b = N - h
	m.G0 = b
	O = m.G0
	c = O - h
	m.G0 = c
	Fn38548(m, l0, l1, l2)
	a = m.M
	P = Fn38544(m, l3, l2)
	a = m.M
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	Q = Fn38544(m, l2, l1)
	a = m.M
	if Q == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	R = Fn38544(m, l1, l0)
	a = m.M
	if R == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	j = 36
	k = l4 + j
	l = l3 + j
	S = Fn29683(m, k, l)
	a = m.M
	if S == 0 {
		goto g
	}
	d = 1
c:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	r = 36
	s = l3 + r
	t = l2 + r
	Z = Fn29683(m, s, t)
	a = m.M
	if Z == 0 {
		goto h
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	z = 36
	A = l2 + z
	B = l1 + z
	ag = Fn29683(m, A, B)
	a = m.M
	if ag == 0 {
		goto i
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	F = 36
	G = l1 + F
	H = l0 + F
	an = Fn29683(m, G, H)
	a = m.M
	if an == 0 {
		goto j
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
g:
	T = Fn29684(m, k, l)
	a = m.M
	if T == 0 {
		d = 0
		goto c
	}
	n = 56
	o = l4 + n
	q = l3 + n
	U = Fn29687(m, o, q)
	a = m.M
	if U == 0 {
		goto k
	}
	V = Fn30112(m, l4, l3)
	a = m.M
	if V != 0 {
		W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
		d = base.B2i32(W < X)
		goto c
	}
k:
	Y = Fn29606(m, o, q)
	a = m.M
	d = Y
	goto c
h:
	aa = Fn29684(m, s, t)
	a = m.M
	if aa == 0 {
		e = 0
		goto d
	}
	w = 56
	x = l3 + w
	y = l2 + w
	ab = Fn29687(m, x, y)
	a = m.M
	if ab == 0 {
		goto l
	}
	ac = Fn30112(m, l3, l2)
	a = m.M
	if ac != 0 {
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		e = base.B2i32(ad < ae)
		goto d
	}
l:
	af = Fn29606(m, x, y)
	a = m.M
	e = af
	goto d
i:
	ah = Fn29684(m, A, B)
	a = m.M
	if ah == 0 {
		f = 0
		goto e
	}
	C = 56
	D = l2 + C
	E = l1 + C
	ai = Fn29687(m, D, E)
	a = m.M
	if ai == 0 {
		goto m
	}
	aj = Fn30112(m, l2, l1)
	a = m.M
	if aj != 0 {
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		f = base.B2i32(ak < al)
		goto e
	}
m:
	am = Fn29606(m, D, E)
	a = m.M
	f = am
	goto e
j:
	ao = Fn29684(m, G, H)
	a = m.M
	if ao == 0 {
		g = 0
		goto f
	}
	J = 56
	K = l1 + J
	L = l0 + J
	ap = Fn29687(m, K, L)
	a = m.M
	if ap == 0 {
		goto n
	}
	aq = Fn30112(m, l1, l0)
	a = m.M
	if aq != 0 {
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		g = base.B2i32(ar < as)
		goto f
	}
n:
	at = Fn29606(m, K, L)
	a = m.M
	g = at
	goto f
}
func Fn38553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, h, b, ai, c, aj, ak, al, am, an, j, k, l, ao, ap, n i
	var o, q, aq, ar, r, s, t, as, at, w, au, av, x, aw, ax, ay i
	var az, aA, d, aB, aC, y, z, A, aD, aE, B, C, D, aF, aG, E i
	var F, G, aH, aI, H, aJ, aK, J, aL, aM, aN, aO, aP, e, aQ, aR i
	var K, L, N, aS, aT, O, P, Q, aU, aV, R, S, T, aW, aX, U i
	var aY, aZ, V, a0, a1, a2, a3, a4, f, a5, a6, W, X, Y, a7, a8 i
	var Z, aa, ab, a9, ba, ac, ad, ae, bb, bc, af, bd, be, ag, bf, bg i
	var bh, bi, bj, g i
	ah = m.G0
	h = 176
	b = ah - h
	m.G0 = b
	ai = m.G0
	c = ai - h
	m.G0 = c
	Fn38555(m, l0, l1, l2)
	a = m.M
	aj = Fn38551(m, l3, l2)
	a = m.M
	if aj == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	ak = Fn38551(m, l2, l1)
	a = m.M
	if ak == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	al = Fn38551(m, l1, l0)
	a = m.M
	if al == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
f:
	m.G0 = c + 176
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if am != an {
		goto k
	}
	j = 36
	k = l4 + j
	l = l3 + j
	ao = Fn29683(m, k, l)
	a = m.M
	if ao == 0 {
		goto l
	}
	d = 1
a:
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	aB = *I(p.Add(a, v(u(l3))+104))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if aB != aC {
		goto m
	}
	y = 36
	z = l3 + y
	A = l2 + y
	aD = Fn29683(m, z, A)
	a = m.M
	if aD == 0 {
		goto n
	}
	e = 1
b:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	aQ = *I(p.Add(a, v(u(l2))+104))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if aQ != aR {
		goto o
	}
	K = 36
	L = l2 + K
	N = l1 + K
	aS = Fn29683(m, L, N)
	a = m.M
	if aS == 0 {
		goto p
	}
	f = 1
c:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	a5 = *I(p.Add(a, v(u(l1))+104))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if a5 != a6 {
		goto q
	}
	W = 36
	X = l1 + W
	Y = l0 + W
	a7 = Fn29683(m, X, Y)
	a = m.M
	if a7 == 0 {
		goto r
	}
	g = 1
d:
	if g == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
e:
	m.G0 = b + 176
	return
k:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	d = base.B2i32(az < aA)
	goto a
l:
	ap = Fn29684(m, k, l)
	a = m.M
	if ap == 0 {
		d = 0
		goto a
	}
	n = 56
	o = l4 + n
	q = l3 + n
	aq = Fn29687(m, o, q)
	a = m.M
	if aq == 0 {
		goto g
	}
	ar = Fn30112(m, l4, l3)
	a = m.M
	if ar == 0 {
		goto g
	}
	r = 32
	s = l3 + r
	t = l4 + r
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if as != at {
		goto s
	}
	w = 18368062
	au = Fn30129(m, w, t)
	a = m.M
	av = Fn30129(m, w, s)
	a = m.M
	d = base.B2i32(au < av)
	goto a
g:
	ay = Fn29606(m, o, q)
	a = m.M
	d = ay
	goto a
s:
	x = 18368063
	aw = Fn38466(m, x, t)
	a = m.M
	ax = Fn38466(m, x, s)
	a = m.M
	d = base.B2i32(aw < ax)
	goto a
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	e = base.B2i32(aO < aP)
	goto b
n:
	aE = Fn29684(m, z, A)
	a = m.M
	if aE == 0 {
		e = 0
		goto b
	}
	B = 56
	C = l3 + B
	D = l2 + B
	aF = Fn29687(m, C, D)
	a = m.M
	if aF == 0 {
		goto h
	}
	aG = Fn30112(m, l3, l2)
	a = m.M
	if aG == 0 {
		goto h
	}
	E = 32
	F = l2 + E
	G = l3 + E
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aH != aI {
		goto t
	}
	H = 18368062
	aJ = Fn30129(m, H, G)
	a = m.M
	aK = Fn30129(m, H, F)
	a = m.M
	e = base.B2i32(aJ < aK)
	goto b
h:
	aN = Fn29606(m, C, D)
	a = m.M
	e = aN
	goto b
t:
	J = 18368063
	aL = Fn38466(m, J, G)
	a = m.M
	aM = Fn38466(m, J, F)
	a = m.M
	e = base.B2i32(aL < aM)
	goto b
o:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	f = base.B2i32(a3 < a4)
	goto c
p:
	aT = Fn29684(m, L, N)
	a = m.M
	if aT == 0 {
		f = 0
		goto c
	}
	O = 56
	P = l2 + O
	Q = l1 + O
	aU = Fn29687(m, P, Q)
	a = m.M
	if aU == 0 {
		goto i
	}
	aV = Fn30112(m, l2, l1)
	a = m.M
	if aV == 0 {
		goto i
	}
	R = 32
	S = l1 + R
	T = l2 + R
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aW != aX {
		goto u
	}
	U = 18368062
	aY = Fn30129(m, U, T)
	a = m.M
	aZ = Fn30129(m, U, S)
	a = m.M
	f = base.B2i32(aY < aZ)
	goto c
i:
	a2 = Fn29606(m, P, Q)
	a = m.M
	f = a2
	goto c
u:
	V = 18368063
	a0 = Fn38466(m, V, T)
	a = m.M
	a1 = Fn38466(m, V, S)
	a = m.M
	f = base.B2i32(a0 < a1)
	goto c
q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = base.B2i32(bi < bj)
	goto d
r:
	a8 = Fn29684(m, X, Y)
	a = m.M
	if a8 == 0 {
		g = 0
		goto d
	}
	Z = 56
	aa = l1 + Z
	ab = l0 + Z
	a9 = Fn29687(m, aa, ab)
	a = m.M
	if a9 == 0 {
		goto j
	}
	ba = Fn30112(m, l1, l0)
	a = m.M
	if ba == 0 {
		goto j
	}
	ac = 32
	ad = l0 + ac
	ae = l1 + ac
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bb != bc {
		goto v
	}
	af = 18368062
	bd = Fn30129(m, af, ae)
	a = m.M
	be = Fn30129(m, af, ad)
	a = m.M
	g = base.B2i32(bd < be)
	goto d
j:
	bh = Fn29606(m, aa, ab)
	a = m.M
	g = bh
	goto d
v:
	ag = 18368063
	bf = Fn38466(m, ag, ae)
	a = m.M
	bg = Fn38466(m, ag, ad)
	a = m.M
	g = base.B2i32(bf < bg)
	goto d
}
func Fn38557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 176
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn38564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, h, b, ai, c, aj, ak, al, j, k, l, am, an, n, o, q i
	var ao, ap, r, s, aq, t, w, ar, x, as, d, y, z, A, at, au i
	var B, C, D, av, aw, E, F, ax, G, H, ay, J, az, e, K, L i
	var N, aA, aB, O, P, Q, aC, aD, R, S, aE, T, U, aF, V, aG i
	var f, W, X, Y, aH, aI, Z, aa, ab, aJ, aK, ac, ad, aL, ae, af i
	var aM, ag, aN, g i
	ah = m.G0
	h = 176
	b = ah - h
	m.G0 = b
	ai = m.G0
	c = ai - h
	m.G0 = c
	Fn38566(m, l0, l1, l2)
	a = m.M
	aj = Fn38562(m, l3, l2)
	a = m.M
	if aj == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	ak = Fn38562(m, l2, l1)
	a = m.M
	if ak == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	al = Fn38562(m, l1, l0)
	a = m.M
	if al == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	j = 100
	k = l4 + j
	l = l3 + j
	am = Fn29683(m, k, l)
	a = m.M
	if am == 0 {
		goto k
	}
	d = 1
c:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	y = 100
	z = l3 + y
	A = l2 + y
	at = Fn29683(m, z, A)
	a = m.M
	if at == 0 {
		goto l
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	K = 100
	L = l2 + K
	N = l1 + K
	aA = Fn29683(m, L, N)
	a = m.M
	if aA == 0 {
		goto m
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	W = 100
	X = l1 + W
	Y = l0 + W
	aH = Fn29683(m, X, Y)
	a = m.M
	if aH == 0 {
		goto n
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
k:
	an = Fn29684(m, k, l)
	a = m.M
	if an == 0 {
		d = 0
		goto c
	}
	n = 120
	o = l4 + n
	q = l3 + n
	ao = Fn29687(m, o, q)
	a = m.M
	if ao == 0 {
		goto g
	}
	ap = Fn30112(m, l4, l3)
	a = m.M
	if ap == 0 {
		goto g
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = aq
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ar
p:
	d = base.B2i32(t < x)
	goto c
g:
	as = Fn29606(m, o, q)
	a = m.M
	d = as
	goto c
l:
	au = Fn29684(m, z, A)
	a = m.M
	if au == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l3 + B
	D = l2 + B
	av = Fn29687(m, C, D)
	a = m.M
	if av == 0 {
		goto h
	}
	aw = Fn30112(m, l3, l2)
	a = m.M
	if aw == 0 {
		goto h
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto q
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ax
q:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = ay
r:
	e = base.B2i32(G < J)
	goto d
h:
	az = Fn29606(m, C, D)
	a = m.M
	e = az
	goto d
m:
	aB = Fn29684(m, L, N)
	a = m.M
	if aB == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l2 + O
	Q = l1 + O
	aC = Fn29687(m, P, Q)
	a = m.M
	if aC == 0 {
		goto i
	}
	aD = Fn30112(m, l2, l1)
	a = m.M
	if aD == 0 {
		goto i
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = aE
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto t
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = aF
t:
	f = base.B2i32(T < V)
	goto e
i:
	aG = Fn29606(m, P, Q)
	a = m.M
	f = aG
	goto e
n:
	aI = Fn29684(m, X, Y)
	a = m.M
	if aI == 0 {
		g = 0
		goto f
	}
	Z = 120
	aa = l1 + Z
	ab = l0 + Z
	aJ = Fn29687(m, aa, ab)
	a = m.M
	if aJ == 0 {
		goto j
	}
	aK = Fn30112(m, l1, l0)
	a = m.M
	if aK == 0 {
		goto j
	}
	ac = -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(ad) {
		ae = ac
		goto u
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 10889172, 4)))
	ae = aL
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(af) {
		ag = ac
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 10889172, 4)))
	ag = aM
v:
	g = base.B2i32(ae < ag)
	goto f
j:
	aN = Fn29606(m, aa, ab)
	a = m.M
	g = aN
	goto f
}
func Fn38725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -132
	H = c + 36
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 204
	O = c + 36
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -132
	Q = c + 36
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38727(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -132
	K = c + 36
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38727(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38727(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38727(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38727(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, y, q, d, L, r, N, O, P, Q, R, z, A, f, S i
	var s, T, U, V, W, X, C, l, g, Y, t, Z, aa, ab, ac, ad i
	var D, n, e, h, E, F, j, ae, w, af, ag, ah, ai, aj, G, H i
	var k, ak, x, al, am, an, ao, ap, J, o i
	K = m.G0
	c = K - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	y = 0
b:
	q = y + 168
	d = q + l1
	L = m.G0
	r = L - 16
	m.G0 = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if N != O {
		goto c
	}
	P = Fn38747(m, r+15, d, c)
	a = m.M
	z = P
d:
	m.G0 = r + 16
	if z != 0 {
		y = q
		goto b
	}
	if q == 168 {
		goto e
	}
	A = l2
f:
	f = A + -168
	S = m.G0
	s = S - 16
	m.G0 = s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	U = *I(p.Add(a, v(u(c))+104))
	if T != U {
		goto g
	}
	V = Fn38747(m, s+15, f, c)
	a = m.M
	C = V
h:
	m.G0 = s + 16
	if C == 0 {
		A = f
		goto f
	}
	n = f
a:
	e = d
	h = n
i:
	if u(h) <= u(e) {
		goto j
	}
	E = 168
	base.MemoryCopy(m, c+E, e, E)
	base.MemoryCopy(m, e, h, i(164))
	base.MemoryCopy(m, h, c+168, i(164))
	F = e
k:
	j = F + 168
	ae = m.G0
	w = ae - 16
	m.G0 = w
	af = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	ag = *I(p.Add(a, v(u(c))+104))
	if af != ag {
		goto l
	}
	ah = Fn38747(m, w+15, j, c)
	a = m.M
	G = ah
m:
	m.G0 = w + 16
	if G != 0 {
		F = j
		goto k
	}
	H = h
n:
	k = H + -168
	ak = m.G0
	x = ak - 16
	m.G0 = x
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	am = *I(p.Add(a, v(u(c))+104))
	if al != am {
		goto o
	}
	an = Fn38747(m, x+15, k, c)
	a = m.M
	J = an
p:
	m.G0 = x + 16
	if J == 0 {
		H = k
		goto n
	}
	e = j
	h = k
	goto i
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	z = base.B2i32(Q < R)
	goto d
e:
	l = l2
q:
	if u(l) <= u(d) {
		n = l
		goto a
	}
	g = l + -168
	Y = m.G0
	t = Y - 16
	m.G0 = t
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aa = *I(p.Add(a, v(u(c))+104))
	if Z != aa {
		goto r
	}
	ab = Fn38747(m, t+15, g, c)
	a = m.M
	D = ab
s:
	m.G0 = t + 16
	if D == 0 {
		l = g
		goto q
	}
	n = g
	goto a
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	C = base.B2i32(W < X)
	goto h
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	D = base.B2i32(ac < ad)
	goto s
j:
	o = e + -168
	if l1 == o {
		goto t
	}
	base.MemoryCopy(m, l1, o, i(164))
t:
	base.MemoryCopy(m, o, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(n) <= u(d)))
	*I(p.Add(a, u(l0))) = o
	m.G0 = c + 336
	return
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	G = base.B2i32(ai < aj)
	goto m
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	J = base.B2i32(ao < ap)
	goto p
}
func Fn38763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 176
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn38787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -68
	H = c + 100
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 268
	O = c + 100
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -68
	Q = c + 100
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38789(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -68
	K = c + 100
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38789(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38789(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38789(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38789(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn38825(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn38825(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn38825(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn38825(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn38825(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn38825(m, a, v)
	w = ag
	goto f
}
func Fn38968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -132
	H = c + 36
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 204
	O = c + 36
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -132
	Q = c + 36
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn38970(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -132
	K = c + 36
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn38970(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn38970(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn38970(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn38970(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn38988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, y, q, d, L, r, N, O, P, Q, R, z, A, f, S i
	var s, T, U, V, W, X, C, l, g, Y, t, Z, aa, ab, ac, ad i
	var D, n, e, h, E, F, j, ae, w, af, ag, ah, ai, aj, G, H i
	var k, ak, x, al, am, an, ao, ap, J, o i
	K = m.G0
	c = K - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	y = 0
b:
	q = y + 168
	d = q + l1
	L = m.G0
	r = L - 16
	m.G0 = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if N != O {
		goto c
	}
	P = Fn38990(m, r+15, d, c)
	a = m.M
	z = P
d:
	m.G0 = r + 16
	if z != 0 {
		y = q
		goto b
	}
	if q == 168 {
		goto e
	}
	A = l2
f:
	f = A + -168
	S = m.G0
	s = S - 16
	m.G0 = s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	U = *I(p.Add(a, v(u(c))+104))
	if T != U {
		goto g
	}
	V = Fn38990(m, s+15, f, c)
	a = m.M
	C = V
h:
	m.G0 = s + 16
	if C == 0 {
		A = f
		goto f
	}
	n = f
a:
	e = d
	h = n
i:
	if u(h) <= u(e) {
		goto j
	}
	E = 168
	base.MemoryCopy(m, c+E, e, E)
	base.MemoryCopy(m, e, h, i(164))
	base.MemoryCopy(m, h, c+168, i(164))
	F = e
k:
	j = F + 168
	ae = m.G0
	w = ae - 16
	m.G0 = w
	af = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	ag = *I(p.Add(a, v(u(c))+104))
	if af != ag {
		goto l
	}
	ah = Fn38990(m, w+15, j, c)
	a = m.M
	G = ah
m:
	m.G0 = w + 16
	if G != 0 {
		F = j
		goto k
	}
	H = h
n:
	k = H + -168
	ak = m.G0
	x = ak - 16
	m.G0 = x
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	am = *I(p.Add(a, v(u(c))+104))
	if al != am {
		goto o
	}
	an = Fn38990(m, x+15, k, c)
	a = m.M
	J = an
p:
	m.G0 = x + 16
	if J == 0 {
		H = k
		goto n
	}
	e = j
	h = k
	goto i
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	z = base.B2i32(Q < R)
	goto d
e:
	l = l2
q:
	if u(l) <= u(d) {
		n = l
		goto a
	}
	g = l + -168
	Y = m.G0
	t = Y - 16
	m.G0 = t
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aa = *I(p.Add(a, v(u(c))+104))
	if Z != aa {
		goto r
	}
	ab = Fn38990(m, t+15, g, c)
	a = m.M
	D = ab
s:
	m.G0 = t + 16
	if D == 0 {
		l = g
		goto q
	}
	n = g
	goto a
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	C = base.B2i32(W < X)
	goto h
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	D = base.B2i32(ac < ad)
	goto s
j:
	o = e + -168
	if l1 == o {
		goto t
	}
	base.MemoryCopy(m, l1, o, i(164))
t:
	base.MemoryCopy(m, o, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(n) <= u(d)))
	*I(p.Add(a, u(l0))) = o
	m.G0 = c + 336
	return
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	G = base.B2i32(ai < aj)
	goto m
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	J = base.B2i32(ao < ap)
	goto p
}
func Fn39006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 176
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn39030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c, C, k, e, D, E, F, S, T, U, l, n, o, G, H i
	var V, W, X, q, f, r, J, K, Y, Z, aa, s, h, d, g, L i
	var t, w, N, O, ab, ac, ad, x, y, z, P, Q, ae, af, ag, A i
	var j i
	R = m.G0
	c = R - 336
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(168))
	C = 0
g:
	k = C + 168
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	S = Fn29683(m, E, F)
	a = m.M
	if S == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 168 {
		goto i
	}
	n = l2
j:
	o = n + -168
	G = n + -68
	H = c + 100
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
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
	L = 168
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, c+168, i(164))
	t = d
n:
	w = t + 168
	N = t + 268
	O = c + 100
	ab = Fn29683(m, N, O)
	a = m.M
	if ab == 0 {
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
	z = y + -168
	P = y + -68
	Q = c + 100
	ae = Fn29683(m, P, Q)
	a = m.M
	if ae == 0 {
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
	T = Fn29684(m, E, F)
	a = m.M
	if T == 0 {
		l = 0
		goto a
	}
	U = Fn39032(m, e, c)
	a = m.M
	l = U
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -168
	J = f + -68
	K = c + 100
	Y = Fn29683(m, J, K)
	a = m.M
	if Y == 0 {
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
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		q = 0
		goto b
	}
	X = Fn39032(m, o, c)
	a = m.M
	q = X
	goto b
s:
	Z = Fn29684(m, J, K)
	a = m.M
	if Z == 0 {
		s = 0
		goto f
	}
	aa = Fn39032(m, r, c)
	a = m.M
	s = aa
	goto f
m:
	j = d + -168
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(164))
t:
	base.MemoryCopy(m, j, c, i(164))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 336
	return
o:
	ac = Fn29684(m, N, O)
	a = m.M
	if ac == 0 {
		x = 0
		goto d
	}
	ad = Fn39032(m, w, c)
	a = m.M
	x = ad
	goto d
q:
	af = Fn29684(m, P, Q)
	a = m.M
	if af == 0 {
		A = 0
		goto e
	}
	ag = Fn39032(m, z, c)
	a = m.M
	A = ag
	goto e
}
func Fn39072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn39075(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn39075(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn39075(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn39075(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn39075(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn39075(m, a, v)
	w = ag
	goto f
}
func Fn39705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 36
	z = l1 + -124
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 36
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 36
	G = l + -124
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 36
	L = q + 196
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 36
	N = t + -124
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 36
	E = h + 196
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn39708(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn39708(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn39708(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn39708(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn39708(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn39708(m, a, v)
	w = ag
	goto f
}
func Fn39724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O, a, y, z, P, Q, R, f, b, A, B, C, S, T, U, g i
	var h, j, D, E, V, W, X, k, e, l, n, F, G, Y, Z, aa i
	var o, H, d, c, I, J, q, r, K, L, ab, ac, ad, s, t, v i
	var M, N, ae, af, ag, w, x i
	O = m.G0
	a = O - 320
	m.G0 = a
	base.MemoryCopy(m, a, l0, i(160))
	y = a + 100
	z = l1 + -60
	P = Fn29683(m, y, z)
	if P == 0 {
		goto h
	}
	f = 1
a:
	if f != 0 {
		goto i
	}
	b = l0 + 160
j:
	if u(l1) <= u(b) {
		e = b
		goto b
	}
	A = 100
	B = a + A
	C = b + A
	S = Fn29683(m, B, C)
	if S == 0 {
		goto k
	}
	g = 1
c:
	if g == 0 {
		b = b + 160
		goto j
	}
	e = b
b:
	if u(l1) <= u(e) {
		H = l1
		goto l
	}
	l = l1
m:
	n = l + -160
	F = a + 100
	G = l + -60
	Y = Fn29683(m, F, G)
	if Y == 0 {
		goto n
	}
	o = 1
d:
	if o != 0 {
		l = n
		goto m
	}
	H = n
l:
	d = H
	c = e
o:
	if u(d) <= u(c) {
		goto p
	}
	I = 160
	base.MemoryCopy(m, a+I, c, I)
	base.MemoryCopy(m, c, d, i(160))
	J = 160
	base.MemoryCopy(m, d, a+J, J)
	q = c
q:
	r = q + 160
	K = a + 100
	L = q + 260
	ab = Fn29683(m, K, L)
	if ab == 0 {
		goto r
	}
	s = 1
e:
	if s == 0 {
		q = r
		goto q
	}
	t = d
s:
	v = t + -160
	M = a + 100
	N = t + -60
	ae = Fn29683(m, M, N)
	if ae == 0 {
		goto t
	}
	w = 1
f:
	if w != 0 {
		t = v
		goto s
	}
	d = v
	c = r
	goto o
i:
	h = l0
u:
	j = h + 160
	D = a + 100
	E = h + 260
	V = Fn29683(m, D, E)
	if V == 0 {
		goto v
	}
	k = 1
g:
	if k == 0 {
		h = j
		goto u
	}
	e = j
	goto b
h:
	Q = Fn29684(m, y, z)
	if Q == 0 {
		f = 0
		goto a
	}
	R = Fn39727(m, a, l1+-160)
	f = R
	goto a
k:
	T = Fn29684(m, B, C)
	if T == 0 {
		g = 0
		goto c
	}
	U = Fn39727(m, a, b)
	g = U
	goto c
v:
	W = Fn29684(m, D, E)
	if W == 0 {
		k = 0
		goto g
	}
	X = Fn39727(m, a, j)
	k = X
	goto g
n:
	Z = Fn29684(m, F, G)
	if Z == 0 {
		o = 0
		goto d
	}
	aa = Fn39727(m, a, n)
	o = aa
	goto d
p:
	x = c + -160
	if l0 == x {
		goto w
	}
	base.MemoryCopy(m, l0, x, i(160))
w:
	base.MemoryCopy(m, x, a, i(160))
	m.G0 = a + 320
	return c
r:
	ac = Fn29684(m, K, L)
	if ac == 0 {
		s = 0
		goto e
	}
	ad = Fn39727(m, a, r)
	s = ad
	goto e
t:
	af = Fn29684(m, M, N)
	if af == 0 {
		w = 0
		goto f
	}
	ag = Fn39727(m, a, v)
	w = ag
	goto f
}
func Fn39768(m *base.Module, l0 int32) {
	a := m.M
	var x, b, q, y, c, h, z, A, r, e, f, g, C, D, E, F i
	var G, H, d, k, l, K, s, t, L, n, o, N, w, O, P, Q i
	var R, S j
	x = m.G0
	b = x - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	q = b + 4
	*I(p.Add(a, u(b))) = q
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = y
	h = 0
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if A != 0 {
		goto a
	}
	r = 0
	e = r
	f = r
e:
	if e == 224 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	g = c + 40 + e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 4294967293 < u(C+-4) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(b))+24)) = D
	R = *J(p.Add(a, v(u(g))+4))
	*J(p.Add(a, v(u(b))+16)) = R
	E = Fn39864(m, b, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn39865(m, E, b+12, b+28, g, c+44+(1-f)*112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	e = e + 112
	f = f + 1
	goto e
b:
	P = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn39972(m, Q)
	a = m.M
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	return
d:
	H = *I(p.Add(a, u(b)))
	d = H
g:
	if d == q {
		goto h
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	K = base.I32_div_s(l-k, i(20))
	if l == k {
		goto i
	}
	s = 62 - base.I32_clz(K)<<1
j:
	Fn39866(m, k, l, s, 1)
	a = m.M
	t = *I(p.Add(a, v(u(d))+4))
	if t == 0 {
		goto k
	}
	L = Fn31424(m, t)
	a = m.M
	w = L
l:
	d = w
	goto g
a:
	c = c + 280
	h = h + 1
	goto c
h:
	O = *I(p.Add(a, v(u(b))+4))
	Fn39972(m, O)
	a = m.M
	m.G0 = b + 32
	return
i:
	s = 0
	goto j
k:
	n = d
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != N {
		n = o
		goto m
	}
	w = o
	goto l
}
func Fn40028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, j, A, c, B, C, k, E, e, F, G, q, H, r, f i
	var J, K, L, s, t, g i
	var N, O, l, P, Q, n, w, o, x, R, h, y, S, T, U, V d
	var W, X d
	z = m.G0
	b = z - 32
	m.G0 = b
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = base.F64_sub(N, O)
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	n = base.F64_sub(P, Q)
	w = base.F64_sqrt(base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = w
	if base.I64_reinterpret_f64(w)&9223372036854775807 <= 9218868437227405311 {
		goto b
	}
	g = 1
a:
	m.G0 = b + 32
	return g
b:
	*I(p.Add(a, v(u(b))+16)) = 0
	j = 16
	A = m.G0
	c = A - j
	m.G0 = c
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b+j)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_s(B)
	C = Fn29441(m, b+24, c+8, c+7)
	a = m.M
	m.G0 = c + j
	if C != 0 {
		g = 2
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	x = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(b))+16)) = base.F64_div(base.F64_neg(n), x)
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(l, x)
	*I(p.Add(a, v(u(b))+4)) = 0
	k = 16
	E = m.G0
	e = E - k
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_convert_i32_s(F)
	G = Fn29441(m, b+k, e+8, e+7)
	a = m.M
	m.G0 = e + k
	if G == 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 0
	q = 8
	H = m.G0
	r = 16
	f = H - r
	m.G0 = f
	J = *I(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_s(J)
	K = Fn29441(m, b+q, f+q, f+7)
	a = m.M
	m.G0 = f + r
	if K != 0 {
		g = 2
		goto a
	}
c:
	Fn40027(m, l3, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	R = *D(p.Add(a, v(u(b))+16))
	if base.F64_lt(o, d(0)) != 0 {
		goto e
	}
	h = o
f:
	y = base.F64_mul(R, h)
	S = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.F64_add(y, S)
	T = *D(p.Add(a, v(u(b))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	U = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8))) = base.F64_add(y, U)
	V = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = base.F64_add(base.F64_mul(T, h), V)
	W = *D(p.Add(a, v(u(b))+8))
	X = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8))) = base.F64_add(base.F64_mul(W, h), X)
	g = 0
	goto a
d:
	return 0
e:
	h = base.F64_abs(o)
	goto f
}
func Fn44057(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, d, q, e, r, s, t, w, x, y, z, A, C i
	var f, D, E, F, G, H, K, g, L, N, O, P, h, Q, k, R i
	var S i
	var T, U, V j
	_, _ = H, R
	l = m.G0
	c = l - 960
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	e = Fn45684(m, c+60, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(d))+64))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1944, 1))))
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 3291, 1))))
	if t == base.B2i32(y != 0) {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 896, 1))))
	if z&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 1
	*I(p.Add(a, v(u(c))+48)) = 32768
	*I(p.Add(a, v(u(c))+52)) = c + 48
	T = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+16)) = T
	A = Fn45687(m, e, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if A != 0 {
		goto d
	}
	f = 22
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = 859316
	*I(p.Add(a, v(u(c))+28)) = f
	*I(p.Add(a, v(u(c))+24)) = 859149
	*I(p.Add(a, v(u(c))+44)) = 2
	*I(p.Add(a, v(u(c))+40)) = c + 24
	U = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = U
	D = Fn45688(m, e, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 859280
	Fn52178(m, 1227, 0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	h = 1
	Q = *I(p.Add(a, v(u(d))+64))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 6330, 1))) = b(h)
	k = h
e:
	R = Fn45685(m, e)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = c + 960
		return k
	}
a:
	return 0
b:
	g = 0
	L = *I(p.Add(a, v(u(d))+64))
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-12)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+O)), 3291, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1944, 1))) = b(base.B2i32(P != g))
	k = g
	goto e
d:
	goto b
c:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = Fn45685(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn44072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, c, Y, Z, d, aa, e, g, y, ab, z, ac, l, n, ad, ae i
	var A, af, ag, C, D, E, o, q, r, s, F, t, ah, G, K, L i
	var ai, N, O, P, aj, ak, al, am, an, ao, w, ap i
	var aq, Q, R, ar, as, at, au, av, x, aw, S, T, V, f, W j
	X = m.G0
	c = X - 112
	m.G0 = c
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(Y)
	base.MemoryCopy(m, c|2, l0+106, i(50))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Z != 1 {
		goto f
	}
	aq = *J(p.Add(a, v(u(l0))+96))
	W = aq
g:
	af = 19
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(af)
	*U(p.Add(a, v(u(c))+52)) = u(W)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	C = *I(p.Add(a, v(u(l0))+160))
	D = ag - C
	E = 42
	if D < E {
		goto h
	}
	o = E
i:
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, c+57, C, o)
j:
	q = l0 + 176
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		goto c
	}
	if s != 255 {
		L = s
		goto k
	}
	F = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17711176, 4)))
	ah = *I(p.Add(a, v(u(l0))+200))
	G = base.B2i32(t != F) & base.B2i32(ah == 3)
	if G != 0 {
		goto l
	}
	K = F
m:
	*I(p.Add(a, u(r))) = K
	if G != 1 {
		goto c
	}
	L = t
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))) = b(L)
	O = 0
n:
	P = 1
	aj = Fn44033(m, q, l1, 100)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		w = P
		goto d
	}
	al = Fn44031(m, q, l1, c, 100)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		w = P
		goto d
	}
	an = Fn44032(m, q, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = an
d:
	if O == 0 {
		goto o
	}
	ap = *I(p.Add(a, v(u(l0))+220))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = 0
o:
	m.G0 = c + 112
	return w
f:
	d = l0 + 176
	aa = m.G0
	e = aa - 16
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if Q != 0 {
		f = Q
		goto b
	}
	R = 0
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if ar != R {
		f = R
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if y != 0 {
		l = g
		n = y
		goto p
	}
	ab = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	if z == 0 {
		goto e
	}
	ac = *I(p.Add(a, v(u(d))+40))
	l = ac
	n = z
p:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(n+i(k[12]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = at
	ad = *I(p.Add(a, v(u(d))+40))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	f = au
b:
	m.G0 = e + 16
	*J(p.Add(a, v(u(l0))+96)) = f
	W = f
	goto g
e:
	ae = Fn9091(m, e, 0)
	a = m.M
	if ae != 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(d))+40))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	x = 1000000
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	S = av*x + aw
	T = base.I64_div_u_s(S, x)
	V = base.I64_extend32_s(T)
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = S - T*x
	f = V
	goto b
h:
	o = D
	goto i
c:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))) = b(ai)
	N = 1
	*I(p.Add(a, u(r))) = N
	O = N
	goto n
l:
	K = t
	goto m
a:
	return 0
}
func Fn44420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, h, c, r, s, k, l, t, e, w, f, x, y, z, A i
	var C, D, E, n, o, F, G, g, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, d, W, X, Y i
	var Z j
	_ = s
	q = m.G0
	b = q - 64
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = Fn9012(m, 8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	s = base.B2i32(h == 40)
	if h == 40 {
		goto e
	}
	k = 11144684
f:
	*I(p.Add(a, u(c))) = k
	if h == 40 {
		goto g
	}
	l = 18244
h:
	m.T0[l].(func(*base.Module, i, i, i, i, i))(m, b+8, c, l0, b+16, 45)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if w != 0 {
		d = e
		goto b
	}
	f = l0 + 128
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	z = Fn44033(m, f, l1, x+y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = e
		goto b
	}
	C = *I(p.Add(a, v(u(b))+8))
	D = Fn44031(m, f, l1, b+16, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = e
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+92))
	if n != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(l0))+96))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	G = *I(p.Add(a, v(u(o))+4))
	g = G
j:
	if g == F {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	K = Fn44031(m, f, l1, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		g = g + 12
		goto j
	}
	d = e
b:
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	m.T0[X].(func(*base.Module, i))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 64
		return d
	}
c:
	return 0
e:
	k = 11144484
	goto f
a:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto c
g:
	l = 18243
	goto h
d:
	Q = Fn44032(m, f, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
i:
	N = *I(p.Add(a, v(u(l0))+104))
	O = Fn44031(m, f, l1, n, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = e
		goto b
	}
	goto d
	goto d
}
func Fn45263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, K, l, n, o, L, N, O, P, q, Q, r, R, S, T i
	var s, U, V, W, X, Y, Z, t, h, d, k, e, w, x, y, z i
	var f, g, A, C, aa, D, E, ab, F, ac, G i
	var ad j
	_ = L
	H = m.G0
	c = H - 32
	m.G0 = c
	K = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	if l1 == l {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4500, 4)))
	if n == 30 {
		goto e
	}
	if n != 18 {
		goto a
	}
e:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	*I(p.Add(a, v(u(c))+24)) = o
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	L = Fn45239(m, l1, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if O == 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(c))+16))
	if P == 0 {
		goto d
	}
	q = Fn9694(m, l0+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	r = Fn9694(m, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t != 0 {
		goto g
	}
	A = r
	C = 0
h:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	D = C - aa
i:
	E = 1
	ab = i(*B(p.Add(a, v(u(c))+28)))
	if ab != E {
		goto j
	}
	F = 0
	*I(p.Add(a, v(u(c))+24)) = F
	*B(p.Add(a, v(u(c))+28)) = b(F)
	ac = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ac)
	a = m.M
j:
	if D == 0 {
		G = E
		goto k
	}
a:
	G = 0
k:
	m.G0 = c + 32
	return G
d:
	Y = i(*B(p.Add(a, v(u(c))+28)))
	if Y != 1 {
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Z)
	a = m.M
	goto a
f:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4512, 4)))
	if V != W {
		goto d
	}
	X = *I(p.Add(a, v(u(c))+16))
	D = X
	goto i
b:
	S = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if T != 1 {
		goto l
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	U = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, U)
	a = m.M
l:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	return 0
g:
	h = q + 1
	d = r
	k = 35
	e = t
m:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e&255 != w {
		f = d
		g = e
		goto c
	}
	if w == 0 {
		f = d
		g = e
		goto c
	}
	if k == 0 {
		f = d
		g = e
		goto c
	}
	x = 1
	y = d + x
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if z != 0 {
		h = h + x
		d = y
		k = k + -1
		e = z
		goto m
	}
	f = y
	g = 0
c:
	A = f
	C = g & 255
	goto h
}
func Fn45486(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, c, o, d, q, r, s, f, t, g, w, x, y, h, z i
	var A, C, D, E, F, G, H, K, L i
	var k, l, N, O, P, Q, R, S j
	e = 0
	k = 0
	n = m.G0
	c = n - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = e
	*J(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+76)) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	d = Fn45500(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1440, 8)))
	*J(p.Add(a, v(u(d))+1440)) = l & -262145
	N = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(c))+24)) = N
	O = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(c))+16)) = O
	P = *J(p.Add(a, v(u(d))+1432))
	r = *I(p.Add(a, v(u(l0))+76))
	s = *I(p.Add(a, v(u(l0))+8))
	Q = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = Q
	R = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = R
	f = Fn45044(m, r, d, c+8, c, s, 2, c+92, c+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+92))
	if f != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	y = (x ^ -1) & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(y)
b:
	h = *I(p.Add(a, v(u(l0))+76))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))))
	A = Fn45046(m, h, d, g, c+32, 0, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*J(p.Add(a, v(u(d))+1440)) = l
	*J(p.Add(a, v(u(d))+1432)) = P
	D = *I(p.Add(a, v(u(l0))+76))
	Fn45501(m, D, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+36))
	if -1 < K {
		goto c
	}
	L = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, L)
	a = m.M
c:
	m.G0 = c + 96
	return f | A
a:
	F = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < G {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, H)
	a = m.M
d:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	return 0
}
func Fn45992(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, c, A, C, e, n, d, l, D, E, F, G, K, L, f, g i
	var N, k, O, o, P, q, Q, R, T, U, r, V, s, t, w, W i
	var X, Y, Z, aa, x, ab, ac, ad, ae, af, ag, y, ah, ai, aj i
	var ak j
	_, _, _, _ = O, T, ae, ah
	z = m.G0
	c = z - 3088
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A+C*1200)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		goto d
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	F = D & (E ^ -1)
	*B(p.Add(a, u(l))) = b(F)
	G = *I(p.Add(a, u(n)))
	f = G
c:
	g = 0
	N = *I(p.Add(a, v(u(l0))+32))
	k = i(*S(p.Add(a, v(u(l0))+43)))
	O = base.B2i32(k < g)
	if k < g {
		goto e
	}
	o = l0 + 32
f:
	P = *I(p.Add(a, v(u(l0))+36))
	if k < g {
		goto g
	}
	q = k
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, f, o, q, 15060140)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3084, 4))) = r
	V = 0
	*H(p.Add(a, v(u(c))+8)) = h(V)
	*J(p.Add(a, u(c))) = 4294967296
	s = 0
	t = 1
	w = Fn45975(m, c, e, s, t, t, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if w == 120 {
		x = g
		goto i
	}
	if w != 0 {
		y = r
		goto j
	}
	X = *I(p.Add(a, v(u(e))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	Z = Fn14822(m, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	x = Z
i:
	ab = Fn45976(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	y = base.B2i32(x|ab != 0)
j:
	ah = Fn45976(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto k
	}
	m.G0 = c + 3088
	return y
d:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if K != 1 {
		f = d
		goto c
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(L)
	f = d
	goto c
e:
	o = N
	goto f
g:
	q = P
	goto h
a:
	return 0
b:
	ad = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn45976(m, c)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		{
			m.ExcTag = u(ad)
			m.ExcVals[0] = v(ak)
			m.ExcPending = 1
		}
		goto a
	}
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
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, aG, r, aH, Y, aI, s, aJ, Z, aK, d, aL, e, aa, ab i
	var ac, t, ad, aM, ae, K, L, aN, aO, w, aP, af, aQ, x, aR, ag i
	var aS, f, aT, g, ah, ai, aj, y, ak, N, O, P, aU, Q, al, h i
	var am, z, aV, A, aW, an, aX, B, aY, ao, aZ, j, a0, k, ap, aq i
	var ar, C, as, a1, at, R, au, T, D, a2, E, a3, av, a4, F, a5 i
	var aw, a6, l, a7, n, ax, ay, az, G, aA, U, a8, V, aB, W, o i
	var b, q, aC, a9, aD, ba, aE, aF, H, J i
	_, _, _, _, _, _, _, _ = aH, aJ, aP, aR, aW, aY, a3, a5
	X = l0 + 4
	if l1 == X {
		goto i
	}
	c = l1 + 16
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	aH = base.B2i32(r < 0)
	if r < 0 {
		goto j
	}
	Y = l4
k:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aJ = base.B2i32(s < 0)
	if s < 0 {
		goto l
	}
	Z = c
m:
	aK = *I(p.Add(a, v(u(c))+4))
	if s < 0 {
		goto n
	}
	d = s
o:
	aL = *I(p.Add(a, v(u(l4))+4))
	if r < 0 {
		goto p
	}
	e = r
q:
	if u(d) < u(e) {
		goto r
	}
	aa = e
s:
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		t = ab
		goto b
	}
	if e == d {
		t = 0
		goto b
	}
	if u(e) < u(d) {
		goto t
	}
	ac = 1
u:
	t = ac
b:
	ad = 0
	if -1 < base.I32_extend8_s(base.B2i32(ad < t)-base.B2i32(t < ad)) {
		goto v
	}
i:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == aM {
		U = l1
		goto w
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ae != 0 {
		goto x
	}
	K = l1
y:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K == aN {
		K = L
		goto y
	}
	T = L
z:
	D = T + 16
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	a3 = base.B2i32(E < 0)
	if E < 0 {
		goto A
	}
	av = D
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	a5 = base.B2i32(F < 0)
	if F < 0 {
		goto C
	}
	aw = l4
D:
	a6 = *I(p.Add(a, v(u(l4))+4))
	if F < 0 {
		goto E
	}
	l = F
F:
	a7 = *I(p.Add(a, v(u(D))+4))
	if E < 0 {
		goto G
	}
	n = E
H:
	if u(l) < u(n) {
		goto I
	}
	ax = n
J:
	ay = Fn9463(m, av, aw, ax)
	a = m.M
	if ay != 0 {
		G = ay
		goto c
	}
	if n == l {
		G = 0
		goto c
	}
	if u(n) < u(l) {
		goto K
	}
	az = 1
L:
	G = az
c:
	aA = 0
	if -1 < base.I32_extend8_s(base.B2i32(aA < G)-base.B2i32(G < aA)) {
		goto d
	}
	U = T
w:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1
d:
	V = l0 + 4
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aB != 0 {
		goto N
	}
	H = V
	J = V
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	return J
x:
	R = ae
O:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if au != 0 {
		R = au
		goto O
	}
	T = R
	goto z
v:
	aO = *I(p.Add(a, u(c)))
	w = i(*S(p.Add(a, v(u(c))+11)))
	aP = base.B2i32(w < 0)
	if w < 0 {
		goto P
	}
	af = c
Q:
	aQ = *I(p.Add(a, u(l4)))
	x = i(*S(p.Add(a, v(u(l4))+11)))
	aR = base.B2i32(x < 0)
	if x < 0 {
		goto R
	}
	ag = l4
S:
	aS = *I(p.Add(a, v(u(l4))+4))
	if x < 0 {
		goto T
	}
	f = x
U:
	aT = *I(p.Add(a, v(u(c))+4))
	if w < 0 {
		goto V
	}
	g = w
W:
	if u(f) < u(g) {
		goto X
	}
	ah = g
Y:
	ai = Fn9463(m, af, ag, ah)
	a = m.M
	if ai != 0 {
		y = ai
		goto e
	}
	if g == f {
		y = 0
		goto e
	}
	if u(g) < u(f) {
		goto Z
	}
	aj = 1
aa:
	y = aj
e:
	ak = 0
	if -1 < base.I32_extend8_s(base.B2i32(ak < y)-base.B2i32(y < ak)) {
		goto ab
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N != 0 {
		goto ac
	}
	O = l1
ad:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aU {
		O = P
		goto ad
	}
	h = P
ae:
	am = l1 + 4
	if h == X {
		at = N
		goto af
	}
	z = h + 16
	aV = *I(p.Add(a, u(l4)))
	A = i(*S(p.Add(a, v(u(l4))+11)))
	aW = base.B2i32(A < 0)
	if A < 0 {
		goto ag
	}
	an = l4
ah:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	aY = base.B2i32(B < 0)
	if B < 0 {
		goto ai
	}
	ao = z
aj:
	aZ = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto ak
	}
	j = B
al:
	a0 = *I(p.Add(a, v(u(l4))+4))
	if A < 0 {
		goto am
	}
	k = A
an:
	if u(j) < u(k) {
		goto ao
	}
	ap = k
ap:
	aq = Fn9463(m, an, ao, ap)
	a = m.M
	if aq != 0 {
		C = aq
		goto f
	}
	if k == j {
		C = 0
		goto f
	}
	if u(k) < u(j) {
		goto aq
	}
	ar = 1
ar:
	C = ar
f:
	as = 0
	if -1 < base.I32_extend8_s(base.B2i32(as < C)-base.B2i32(C < as)) {
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	at = a1
af:
	if at != 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return am
j:
	Y = aG
	goto k
l:
	Z = aI
	goto m
n:
	d = aK
	goto o
p:
	e = aL
	goto q
r:
	aa = d
	goto s
t:
	ac = -1
	goto u
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l3
P:
	af = aO
	goto Q
R:
	ag = aQ
	goto S
T:
	f = aS
	goto U
V:
	g = aT
	goto W
X:
	ah = f
	goto Y
Z:
	aj = -1
	goto aa
ac:
	Q = N
at:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 0 {
		Q = al
		goto at
	}
	h = Q
	goto ae
ag:
	an = aV
	goto ah
ai:
	ao = aX
	goto aj
ak:
	j = aZ
	goto al
am:
	k = a0
	goto an
ao:
	ap = j
	goto ap
aq:
	ar = -1
	goto ar
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	return h
A:
	av = a2
	goto B
C:
	aw = a4
	goto D
E:
	l = a6
	goto F
G:
	n = a7
	goto H
I:
	ax = l
	goto J
K:
	az = -1
	goto L
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = U
	return U + 4
N:
	o = V
	q = aB
	W = o
	b = q
g:
	aC = b + 16
	a9 = Fn25398(m, l4, aC)
	a = m.M
	if -1 < base.I32_extend8_s(a9) {
		goto au
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aD != 0 {
		o = b
		q = aD
		W = o
		b = q
		goto g
	}
	H = b
	J = b
	goto a
h:
	H = b
	J = aE
	goto a
au:
	ba = Fn25398(m, aC, l4)
	a = m.M
	if -1 < base.I32_extend8_s(ba) {
		H = b
		J = W
		goto a
	}
	aE = b + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aF != 0 {
		o = aE
		q = aF
		W = o
		b = q
		goto g
	}
	goto h
	goto h
}
func Fn46691(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var f, l, c, L, n, N, o, O, q, g, P, h, d, r, j, k i
	var Q, s, t, w, x, e, y, z, A, C, D, R, E, F, S, G i
	var H, J, K, T i
	f = base.I32_wrap_i64(l2)
	l = f*6 + 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = *I(p.Add(a, v(u(c))+12))
	if l <= L-n {
		q = c
		g = n
		goto b
	}
	Fn17613(m, c, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = o
	g = O
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = g + 1
	P = 34
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(P)
	if f == 0 {
		goto d
	}
	h = 0
e:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 1))))
	r = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	*I(p.Add(a, v(u(r))+12)) = j + 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11022224, 1))))
	if k == 0 {
		goto f
	}
	Q = 92
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(Q)
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	*I(p.Add(a, v(u(s))+12)) = t + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(k)
	if k != 117 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	e = 1
	*I(p.Add(a, v(u(w))+12)) = x + e
	y = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	*I(p.Add(a, v(u(z))+12)) = A + e
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(y)
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	*I(p.Add(a, v(u(C))+12)) = D + e
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4))), 11022208, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(R)
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	*I(p.Add(a, v(u(E))+12)) = F + e
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d&15)), 11022208, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(S)
a:
	G = h + 1
	if u(G) < u(f) {
		h = G
		goto e
	}
d:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	K = 1
	*I(p.Add(a, v(u(H))+12)) = J + K
	T = 34
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(T)
	return K
c:
	return 0
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(d)
	goto a
}
func Fn46847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn46869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn46877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn46887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn46919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn46938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn46971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn47005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn47026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn47058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, o, w, x, y, g, Q, e, z, A, C, q, R, S, D i
	var T, U, V, c, r, E, F, G, h, W, f, H, K, L, X, N i
	var Y, Z, O, aa, ab, ac, P i
	var k, s, ad, ae, l, t, af, ag j
	_, _ = Q, W
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if o == n {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if w == 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = o + 36
	y = x
	g = w
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(s) < v(k))
	if v(s) < v(k) {
		goto e
	}
	e = g
f:
	if v(s) < v(k) {
		goto g
	}
	z = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	if A != 0 {
		y = e
		g = A
		goto d
	}
	if e == x {
		c = d
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(k) < v(ad) {
		c = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if C == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l2))) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	D = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ae = m.T0[U].(func(*base.Module, i) j)(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = base.B2i32(ae == -1)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if E == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = r + 36
	G = F
	h = E
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	W = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto j
	}
	f = h
k:
	if v(t) < v(l) {
		goto l
	}
	H = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 4)))
	if K != 0 {
		G = f
		h = K
		goto i
	}
	if f == F {
		goto b
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l) < v(af) {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if L != 0 {
		goto n
	}
b:
	X = 0
	*B(p.Add(a, u(l3))) = b(X)
	return
e:
	e = y
	goto f
g:
	z = 4
	goto h
c:
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	O = N + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ag = m.T0[ab].(func(*base.Module, i) j)(m, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	P = c & base.B2i32(ag != -1)
	*B(p.Add(a, u(l3))) = b(P)
	if P != 1 {
		goto o
	}
	*I(p.Add(a, u(l2))) = 0
o:
	return
j:
	f = G
	goto k
l:
	H = 4
	goto m
}
func Fn48847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, aG, r, aH, Y, aI, s, aJ, Z, aK, d, aL, e, aa, ab i
	var ac, t, ad, aM, ae, K, L, aN, aO, w, aP, af, aQ, x, aR, ag i
	var aS, f, aT, g, ah, ai, aj, y, ak, N, O, P, aU, Q, al, h i
	var am, z, aV, A, aW, an, aX, B, aY, ao, aZ, j, a0, k, ap, aq i
	var ar, C, as, a1, at, R, au, T, D, a2, E, a3, av, a4, F, a5 i
	var aw, a6, l, a7, n, ax, ay, az, G, aA, U, a8, V, aB, W, o i
	var b, q, aC, a9, aD, ba, aE, aF, H, J i
	_, _, _, _, _, _, _, _ = aH, aJ, aP, aR, aW, aY, a3, a5
	X = l0 + 4
	if l1 == X {
		goto i
	}
	c = l1 + 16
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	aH = base.B2i32(r < 0)
	if r < 0 {
		goto j
	}
	Y = l4
k:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aJ = base.B2i32(s < 0)
	if s < 0 {
		goto l
	}
	Z = c
m:
	aK = *I(p.Add(a, v(u(c))+4))
	if s < 0 {
		goto n
	}
	d = s
o:
	aL = *I(p.Add(a, v(u(l4))+4))
	if r < 0 {
		goto p
	}
	e = r
q:
	if u(d) < u(e) {
		goto r
	}
	aa = e
s:
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		t = ab
		goto b
	}
	if e == d {
		t = 0
		goto b
	}
	if u(e) < u(d) {
		goto t
	}
	ac = 1
u:
	t = ac
b:
	ad = 0
	if -1 < base.I32_extend8_s(base.B2i32(ad < t)-base.B2i32(t < ad)) {
		goto v
	}
i:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == aM {
		U = l1
		goto w
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ae != 0 {
		goto x
	}
	K = l1
y:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K == aN {
		K = L
		goto y
	}
	T = L
z:
	D = T + 16
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	a3 = base.B2i32(E < 0)
	if E < 0 {
		goto A
	}
	av = D
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	a5 = base.B2i32(F < 0)
	if F < 0 {
		goto C
	}
	aw = l4
D:
	a6 = *I(p.Add(a, v(u(l4))+4))
	if F < 0 {
		goto E
	}
	l = F
F:
	a7 = *I(p.Add(a, v(u(D))+4))
	if E < 0 {
		goto G
	}
	n = E
H:
	if u(l) < u(n) {
		goto I
	}
	ax = n
J:
	ay = Fn9463(m, av, aw, ax)
	a = m.M
	if ay != 0 {
		G = ay
		goto c
	}
	if n == l {
		G = 0
		goto c
	}
	if u(n) < u(l) {
		goto K
	}
	az = 1
L:
	G = az
c:
	aA = 0
	if -1 < base.I32_extend8_s(base.B2i32(aA < G)-base.B2i32(G < aA)) {
		goto d
	}
	U = T
w:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1
d:
	V = l0 + 4
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aB != 0 {
		goto N
	}
	H = V
	J = V
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	return J
x:
	R = ae
O:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if au != 0 {
		R = au
		goto O
	}
	T = R
	goto z
v:
	aO = *I(p.Add(a, u(c)))
	w = i(*S(p.Add(a, v(u(c))+11)))
	aP = base.B2i32(w < 0)
	if w < 0 {
		goto P
	}
	af = c
Q:
	aQ = *I(p.Add(a, u(l4)))
	x = i(*S(p.Add(a, v(u(l4))+11)))
	aR = base.B2i32(x < 0)
	if x < 0 {
		goto R
	}
	ag = l4
S:
	aS = *I(p.Add(a, v(u(l4))+4))
	if x < 0 {
		goto T
	}
	f = x
U:
	aT = *I(p.Add(a, v(u(c))+4))
	if w < 0 {
		goto V
	}
	g = w
W:
	if u(f) < u(g) {
		goto X
	}
	ah = g
Y:
	ai = Fn9463(m, af, ag, ah)
	a = m.M
	if ai != 0 {
		y = ai
		goto e
	}
	if g == f {
		y = 0
		goto e
	}
	if u(g) < u(f) {
		goto Z
	}
	aj = 1
aa:
	y = aj
e:
	ak = 0
	if -1 < base.I32_extend8_s(base.B2i32(ak < y)-base.B2i32(y < ak)) {
		goto ab
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N != 0 {
		goto ac
	}
	O = l1
ad:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aU {
		O = P
		goto ad
	}
	h = P
ae:
	am = l1 + 4
	if h == X {
		at = N
		goto af
	}
	z = h + 16
	aV = *I(p.Add(a, u(l4)))
	A = i(*S(p.Add(a, v(u(l4))+11)))
	aW = base.B2i32(A < 0)
	if A < 0 {
		goto ag
	}
	an = l4
ah:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	aY = base.B2i32(B < 0)
	if B < 0 {
		goto ai
	}
	ao = z
aj:
	aZ = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto ak
	}
	j = B
al:
	a0 = *I(p.Add(a, v(u(l4))+4))
	if A < 0 {
		goto am
	}
	k = A
an:
	if u(j) < u(k) {
		goto ao
	}
	ap = k
ap:
	aq = Fn9463(m, an, ao, ap)
	a = m.M
	if aq != 0 {
		C = aq
		goto f
	}
	if k == j {
		C = 0
		goto f
	}
	if u(k) < u(j) {
		goto aq
	}
	ar = 1
ar:
	C = ar
f:
	as = 0
	if -1 < base.I32_extend8_s(base.B2i32(as < C)-base.B2i32(C < as)) {
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	at = a1
af:
	if at != 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return am
j:
	Y = aG
	goto k
l:
	Z = aI
	goto m
n:
	d = aK
	goto o
p:
	e = aL
	goto q
r:
	aa = d
	goto s
t:
	ac = -1
	goto u
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l3
P:
	af = aO
	goto Q
R:
	ag = aQ
	goto S
T:
	f = aS
	goto U
V:
	g = aT
	goto W
X:
	ah = f
	goto Y
Z:
	aj = -1
	goto aa
ac:
	Q = N
at:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 0 {
		Q = al
		goto at
	}
	h = Q
	goto ae
ag:
	an = aV
	goto ah
ai:
	ao = aX
	goto aj
ak:
	j = aZ
	goto al
am:
	k = a0
	goto an
ao:
	ap = j
	goto ap
aq:
	ar = -1
	goto ar
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	return h
A:
	av = a2
	goto B
C:
	aw = a4
	goto D
E:
	l = a6
	goto F
G:
	n = a7
	goto H
I:
	ax = l
	goto J
K:
	az = -1
	goto L
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = U
	return U + 4
N:
	o = V
	q = aB
	W = o
	b = q
g:
	aC = b + 16
	a9 = Fn25398(m, l4, aC)
	a = m.M
	if -1 < base.I32_extend8_s(a9) {
		goto au
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aD != 0 {
		o = b
		q = aD
		W = o
		b = q
		goto g
	}
	H = b
	J = b
	goto a
h:
	H = b
	J = aE
	goto a
au:
	ba = Fn25398(m, aC, l4)
	a = m.M
	if -1 < base.I32_extend8_s(ba) {
		H = b
		J = W
		goto a
	}
	aE = b + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aF != 0 {
		o = aE
		q = aF
		W = o
		b = q
		goto g
	}
	goto h
	goto h
}
func Fn51897(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var f, l, c, K, n, L, o, N, q, g, O, h, d, r, j, k i
	var P, s, t, w, x, e, y, z, A, C, D, Q, E, F, R, G i
	var H, J, S i
	f = base.I32_wrap_i64(l2)
	l = f*6 + 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = *I(p.Add(a, v(u(c))+12))
	if l <= K-n {
		q = c
		g = n
		goto b
	}
	Fn17613(m, c, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = o
	g = N
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = g + 1
	O = 34
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(O)
	if f == 0 {
		goto d
	}
	h = 0
e:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 1))))
	r = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	*I(p.Add(a, v(u(r))+12)) = j + 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11136496, 1))))
	if k == 0 {
		goto f
	}
	P = 92
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(P)
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	*I(p.Add(a, v(u(s))+12)) = t + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(k)
	if k != 117 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	e = 1
	*I(p.Add(a, v(u(w))+12)) = x + e
	y = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	*I(p.Add(a, v(u(z))+12)) = A + e
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(y)
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	*I(p.Add(a, v(u(C))+12)) = D + e
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4))), 11136480, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(Q)
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	*I(p.Add(a, v(u(E))+12)) = F + e
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d&15)), 11136480, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(R)
a:
	G = h + 1
	if u(G) < u(f) {
		h = G
		goto e
	}
d:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	*I(p.Add(a, v(u(H))+12)) = J + 1
	S = 34
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(S)
	return
c:
	return
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(d)
	goto a
}
func Fn52937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, c, o, q, r, s, t, d, w, x, y, e, f i
	var z, A, B, C, D, g, E, F, G, h, j, H, J, K i
	_, _, _ = q, A, J
	k = m.G0
	b = k - 448
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	base.MemoryCopy(m, b+336, i(11149184), i(105))
	c = b + 336
	o = Fn9478(m, c)
	a = m.M
	q = Fn7953(m, l1, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < 0 {
		goto c
	}
	d = l1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	Fn25222(m, n, 1, 3121, 202486, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l1)))
	y = i(*S(p.Add(a, v(u(l1))+11)))
	if y < 0 {
		goto e
	}
	e = l1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4))) = e
	f = Fn52938(m, b+184, 2, 12390, l0+16, b+180)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150336
	A = Fn59015(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 448
	return
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if D < 0 {
		goto h
	}
	g = l1
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = g
	Fn52179(m, 3121, 202486, 0, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l1)))
	G = i(*S(p.Add(a, v(u(l1))+11)))
	if G < 0 {
		goto j
	}
	h = l1
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4))) = h
	j = Fn52938(m, b+28, 1, 12390, l0+16, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 11150416
	J = Fn59015(m, j)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto g
	}
a:
	return
c:
	d = s
	goto d
e:
	e = x
	goto f
h:
	g = C
	goto i
j:
	h = F
	goto k
}
func Fn52996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, q, r, A, C, c, d, D, E, F, G, H, K, L, N, s i
	var e, t, O, f, w, x, y, P, z, Q, g, R, S, T, U, V i
	var W, X, Y, n, Z, aa i
	var h, o, ab, ac j
	_ = O
	l = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if r != 0 {
		c = r
		goto g
	}
f:
	A = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	c = C
g:
	d = Fn52812(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn52818(m, d, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if F != 1 {
		goto h
	}
	Fn52877(m, c, 1, 1836, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 165
d:
	Fn52819(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	return n
a:
	return 0
b:
	W = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	Fn52819(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 208, 4)))
	h = m.T0[K].(func(*base.Module, i) j)(m, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = 0
	s = *I(p.Add(a, k[13]))
	if s == N {
		goto c
	}
	e = s
	t = 18406848
k:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	O = base.B2i32(v(o) < v(h))
	if v(o) < v(h) {
		goto l
	}
	f = e
m:
	if v(o) < v(h) {
		goto n
	}
	w = 0
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	if x != 0 {
		e = x
		t = f
		goto k
	}
	if f == 18406848 {
		goto c
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(h) < v(ab) {
		goto c
	}
	y = 0
	Fn52178(m, 1148, y, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	n = 138
	goto d
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Q = m.G0
	g = Q - 16
	m.G0 = g
	Fn14679(m, c, 0, z, g+8)
	a = m.M
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 225, 1))))
	if R != 0 {
		goto e
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1442, 1))))
	if S&24 == 0 {
		goto e
	}
	Fn14679(m, c, 1, z, g+8)
	a = m.M
e:
	T = 1
	*B(p.Add(a, v(u(d))+225)) = b(T)
	m.G0 = g + 16
	U = Fn52972(m, c, l1, l2, l3, l4, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	n = U
	goto d
l:
	f = t
	goto m
n:
	w = 4
	goto o
j:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53171(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, o, R i
	var S, T, V, W, X, Y i
	var Z j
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
	W = *I(p.Add(a, v(u(l0))+16))
	X = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(X))
	Fn53172(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	return 0
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn53172(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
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
	O = *I(p.Add(a, v(u(l0))+36))
	m.T0[O].(func(*base.Module, i, i, i, i))(m, l0+28, l0+44, l0+48, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if R != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn53246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var C u
	a := m.M
	var D, E, c, f, F, g, G, h, l, n, H, K, o, q, L, r i
	var N, O, P, Q, R, s, e, d, S, t, T, w, V, W, X, Y i
	var x, y, Z, z, aa, ab, A i
	var ac j
	D = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if f == D {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if F&-3 == 4 {
		goto f
	}
	g = 1
g:
	G = m.G1
	h = base.B2i32(f == 1)
	l = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if h&1 != 0 {
		s = n
		goto i
	}
	H = m.G1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+504)), 0, 1))))
	if K != 0 {
		goto c
	}
	o = m.G1
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+504)), 0, 1))) = b(q)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+512)), 0, 1))))
	if L&q != 0 {
		goto c
	}
	r = m.G1
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+512)), 0, 1))) = b(N)
	O = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r+508)), 0, 4))) = O
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(G+508)), 0, 4)))
	Q = *I(p.Add(a, k[14]))
	R = base.I32_rem_u_s(P, Q)
	s = n + R<<2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	*I(p.Add(a, v(u(c))+24)) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ac = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ac
	d = Fn58592(m, e, l0, g, c+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = l + 1
	T = *I(p.Add(a, k[14]))
	if u(T) <= u(t) {
		goto j
	}
	w = 0
	if d == w {
		h = w
		l = t
		goto h
	}
	*I(p.Add(a, v(u(c))+20)) = d
k:
	W = 1
	base.AtomicStore32_8(m, l0, i(28), W)
	if l3 == 0 {
		goto d
	}
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+376)), 0, 4)))
	x = l3
l:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	y = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(y), base.Ui32(Y)))
	if Z == y {
		goto m
	}
	z = x + -1
	if z == 0 {
		goto d
	}
	x = z
	goto l
b:
	Fn58989(m, 206055, 500973, 69)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 18
	goto g
j:
	*I(p.Add(a, v(u(c))+20)) = d
	if d != 0 {
		goto k
	}
	goto b
a:
	return 0
e:
	m.G0 = c + 32
	return A
d:
	Fn58598(m, e, c+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 0
	goto e
m:
	Fn58593(m, e, c+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 1
	goto e
}
func Fn53309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q, R i
	var S, g, j, k, b, l, n, h, o, c, q, r, s, t, w, x i
	var d, e, f, y i
	z = 0
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	C = i(*B(p.Add(a, v(u(l0))+14)))
	D = i(*B(p.Add(a, v(u(l0))+13)))
	E = i(*B(p.Add(a, v(u(l0))+12)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	G = i(*B(p.Add(a, v(u(l0))+46)))
	H = i(*B(p.Add(a, v(u(l0))+45)))
	J = i(*B(p.Add(a, v(u(l0))+44)))
	K = i(*B(p.Add(a, v(u(l0))+31)))
	L = i(*B(p.Add(a, v(u(l0))+30)))
	N = i(*B(p.Add(a, v(u(l0))+29)))
	O = i(*B(p.Add(a, v(u(l0))+28)))
	P = i(*B(p.Add(a, v(u(l0))+11)))
	Q = i(*B(p.Add(a, v(u(l0))+10)))
	R = i(*B(p.Add(a, v(u(l0))+9)))
	S = i(*B(p.Add(a, v(u(l0))+8)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(g) < 32769 {
		j = 2097152
	} else {
		j = 4194304
	}
	if u(g) < 16385 {
		k = 1048576
	} else {
		k = j
	}
	b = base.I32_div_u_s(k, g)
	if u(b) < 2 {
		x = z
	} else {
		l = 0
		n = l
		h = l0 + 67
		o = l
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(h+-3)), 0, 4)))
			q = 24
			r = 65280
			s = 8
			t = n + base.B2i32(c<<(uint(q)%32)|c&r<<(uint(s)%32)|(i(u(c)>>(uint(s)%32))&r|i(u(c)>>(uint(q)%32))) != -1)
			w = o + 1
			if u(w) < u(i(u(b)>>1)) {
				n = t
				h = h + 4
				o = w
				continue
			}
			break
			break
		}
		x = t
	}
	d = 16
	e = 24
	f = 8
	y = x + (H<<(uint(d)%32)|J<<(uint(e)%32)|G<<(uint(f)%32)|F)*b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = y + (R<<(uint(d)%32) | S<<(uint(e)%32) | Q<<(uint(f)%32) | P)
	return y + (D<<(uint(d)%32)|E<<(uint(e)%32)|C<<(uint(f)%32)|A+(N<<(uint(d)%32)|O<<(uint(e)%32)|L<<(uint(f)%32)|K))*b
}
func Fn53511(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, l, q, O, r, P, n, Q, s, t, z, A, R, B, C, D i
	var E, w, d, S, F, e, b, f, G, T, o, V, H, J, g, h i
	var W, x, X, K, c, L, y, Y, Z, aa, ab, ac, ad, ae, j i
	_ = ad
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
	r = *I(p.Add(a, k[15]))
	if 50799999 < u(l0+50800016) {
		goto h
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	w = P + l0&3<<2 + 256
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn53366(m, d, 8983)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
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
	base.MemoryFill(m, L+212, i(0), i(72))
	y = 10
n:
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(88), 4))), u(Y))
	Z = base.AtomicLoad32_8u(m, d, i(116))
	if Z != 1 {
		j = y
		goto b
	}
	aa = 0
	base.AtomicStore32_8(m, d, i(116), aa)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = ae + 1
	j = y
b:
	m.G0 = l + 16
	return j
h:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if n == 0 {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		w = Q + l0&63<<2
		goto c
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
	goto c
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
d:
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
func Fn53592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, j, q, S, y, T, l, V, r, s, z, A, W, B, C, D i
	var E, F, t, X, Y, n, G, e, b, f, H, Z, o, aa, J, K i
	var g, h, ab, w, ac, L, c, ad, x, d, N, ae, O, af, P, ag i
	var ah, ai, aj, ak, al, am, Q i
	_ = al
	R = m.G0
	j = R - 16
	m.G0 = j
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(S+l0&3<<2)), 256, 4)))
	Fn53366(m, y, 11880)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l0
	G = n + 4
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if b == e {
		c = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	H = base.I32_popcnt(b)
	if 1 < u(H) {
		goto h
	}
	o = (b + -1) & f
c:
	aa = *I(p.Add(a, u(G)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aa+o<<2)), 0, 4)))
	if J == 0 {
		c = e
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		c = e
		goto b
	}
	g = K
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if f == h {
		goto j
	}
	if 1 < u(H) {
		goto k
	}
	w = h & (b + -1)
d:
	if w != o {
		c = e
		goto b
	}
l:
	L = *I(p.Add(a, u(g)))
	if L != 0 {
		g = L
		goto i
	}
	c = e
b:
	if c != 0 {
		goto m
	}
	x = 0
	d = n
e:
	N = Fn53486(m, x, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = Fn53402(m, d, N)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	P = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = P
	ag = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(88), 4))), u(ag))
	ah = base.AtomicLoad32_8u(m, d, i(116))
	if ah != 1 {
		goto p
	}
	ai = 0
	base.AtomicStore32_8(m, d, i(116), ai)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = am + 1
p:
	m.G0 = j + 16
	if O != 0 {
		goto q
	}
	Q = 100
r:
	return Q
f:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l != 0 {
		goto s
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = V + l0&63<<2
t:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn53366(m, t, 11880)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l0 != 0 {
		n = t
		goto g
	}
	Y = *I(p.Add(a, k[17]))
	x = Y
	d = t
	goto e
a:
	return 0
s:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	s = *I(p.Add(a, u(l)))
	if r != s {
		goto u
	}
	B = 0
v:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = 2
	if B != 0 {
		goto w
	}
	E = C + l0&63<<(uint(D)%32)
x:
	F = E
	goto t
u:
	z = Fn9494(m, s, l0, (r-s)>>2)
	a = m.M
	if z != 0 {
		goto y
	}
	A = r
z:
	W = *I(p.Add(a, v(u(l))+4))
	B = base.B2i32(A != W)
	goto v
y:
	A = z
	goto z
w:
	E = C + l0&3<<(uint(D)%32) + 256
	goto x
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	x = ad
	d = n
	goto e
h:
	if u(f) < u(b) {
		o = f
		goto c
	}
	Z = base.I32_rem_u_s(f, b)
	o = Z
	goto c
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if ac != f {
		goto l
	}
	c = g
	goto b
k:
	if u(h) < u(b) {
		w = h
		goto d
	}
	ab = base.I32_rem_u_s(h, b)
	w = ab
	goto d
n:
	P = N
	goto o
q:
	Q = 10
	goto r
}
func Fn53686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var C u
	a := m.M
	var D, E, c, f, F, g, G, h, l, n, H, K, o, q, L, r i
	var N, O, P, Q, R, s, e, d, S, t, T, w, V, W, X, Y i
	var x, y, Z, z, aa, ab, A i
	var ac j
	D = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if f == D {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if F&-3 == 4 {
		goto f
	}
	g = 1
g:
	G = m.G1
	h = base.B2i32(f == 1)
	l = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if h&1 != 0 {
		s = n
		goto i
	}
	H = m.G1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+504)), 0, 1))))
	if K != 0 {
		goto c
	}
	o = m.G1
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+504)), 0, 1))) = b(q)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+512)), 0, 1))))
	if L&q != 0 {
		goto c
	}
	r = m.G1
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+512)), 0, 1))) = b(N)
	O = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r+508)), 0, 4))) = O
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(G+508)), 0, 4)))
	Q = *I(p.Add(a, k[14]))
	R = base.I32_rem_u_s(P, Q)
	s = n + R<<2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	*I(p.Add(a, v(u(c))+24)) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ac = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ac
	d = Fn58592(m, e, l0, g, c+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = l + 1
	T = *I(p.Add(a, k[14]))
	if u(T) <= u(t) {
		goto j
	}
	w = 0
	if d == w {
		h = w
		l = t
		goto h
	}
	*I(p.Add(a, v(u(c))+20)) = d
k:
	W = 1
	base.AtomicStore32_8(m, l0, i(16), W)
	if l3 == 0 {
		goto d
	}
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+376)), 0, 4)))
	x = l3
l:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	y = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(y), base.Ui32(Y)))
	if Z == y {
		goto m
	}
	z = x + -1
	if z == 0 {
		goto d
	}
	x = z
	goto l
b:
	Fn58989(m, 206055, 500973, 69)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 18
	goto g
j:
	*I(p.Add(a, v(u(c))+20)) = d
	if d != 0 {
		goto k
	}
	goto b
a:
	return 0
e:
	m.G0 = c + 32
	return A
d:
	Fn58598(m, e, c+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 0
	goto e
m:
	Fn58593(m, e, c+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 1
	goto e
}
func Fn53838(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, R, r, f, g, S, T, V, h, W, X, Y, Z, aa, ab i
	var ac, ad, ae i
	var af, ag, s, l, t, ah, w, x, y, n, z, ai, A, C, o, D j
	var d, e, c, E, F, G, H, K, L, N, q, aj, O, P j
	_, _, _ = S, Y, ad
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if R != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	ag = j(*U(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))))
	s = 0
	f = 14870720
	l = s
	t = s
b:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(ag)>>(uint(l)%64)))&255<<6)), 0, 8)))
	w = ah ^ t
	x = l + 8
	if x != 64 {
		f = f + 8
		l = x
		t = w
		goto b
	}
	y = 0
	g = 14870720
	n = y
	z = y
c:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(g+base.I32_wrap_i64(j(v(w^af)>>(uint(n)%64)))&255<<6)), 0, 8)))
	A = ai ^ z
	C = n + 8
	if C != 64 {
		g = g + 8
		n = C
		z = A
		goto c
	}
	o = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	D = 0
	d = 4294967295
	e = A & d
	c = 32
	E = j(v(e) >> (uint(c) % 64))
	F = j(v(o) >> (uint(c) % 64))
	G = e & d
	H = o & d
	K = G * H
	L = j(v(K)>>(uint(c)%64)) + G*F
	N = L&d + E*H
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = D*o + D*e + E*F + j(v(L)>>(uint(c)%64)) + j(v(N)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = N<<(uint(c)%64) | K&d
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	q = *J(p.Add(a, k[18]))
	aj = *J(p.Add(a, v(u(b))+8))
	O = e - q*aj
	if v(O) < v(q) {
		goto d
	}
	P = q
e:
	h = V + base.I32_wrap_i64(O-P)*192
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+376)), 0, 4)))
	Y = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, h, i(20), 4))), base.Ui32(X)))
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(i(1))))
	if Z|268435456 != -1 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	Fn57688(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = ae + 1
a:
	m.G0 = b + 16
	return l0
d:
	P = 0
	goto e
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
}
func Fn54514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, d, f, g, j, e, o, q, r, s, k, t, w, x, y i
	var z, A, h, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, l i
	_, _, _, _ = q, t, L, W
	n = m.G0
	c = n - 16
	m.G0 = c
	if l2 == 0 {
		goto c
	}
	d = l1
	f = 0
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = d + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f == 0 {
		k = e
		goto e
	}
	o = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(o)
	q = Fn9639(m, l0, c+10, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(j)))
	k = s
e:
	if k != -1 {
		goto f
	}
	t = Fn9639(m, l0, 878768, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	l = f + 1
	if l2 != l {
		d = d + 20
		f = l
		goto d
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	if x != 1 {
		goto g
	}
	y = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(y)
	z = Fn9639(m, l0, c+11, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = e + -20
	C = Fn8123(m, z, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 43
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(E)
	F = Fn9639(m, C, c+12, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn8119(m, F, 20)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(K)
	L = Fn9639(m, H, c+13, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn59097(m, l0, g, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn59096(m, l0, g+h, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
g:
	Q = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(Q)
	R = Fn9639(m, l0, c+14, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn8123(m, R, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(V)
	W = Fn9639(m, T, c+15, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn59097(m, l0, g, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn55118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, o, b, q, r, s, t, d, w, x, y, e, f, l, z, A i
	var g, h, C, D, E, F, n, G, H, K, L, N, O, P i
	var Q, R, S, T j
	_ = O
	c = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	Q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = Q
	if l3 == c {
		d = c
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57099(m, q, l2, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	R = *J(p.Add(a, u(l2)))
	s = Fn55119(m, l0, R)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1416
	*I(p.Add(a, v(u(b))+24)) = 339915
	S = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = S
	Fn52839(m, l0, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if x == 4 {
		n = c
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = y + -1
	*I(p.Add(a, v(u(l1))+28)) = e
	if e != 0 {
		goto f
	}
	T = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = T
f:
	f = i(*B(p.Add(a, u(l1))))
	if d != 0 {
		g = f
		h = d
		goto c
	}
	if f&1 != 0 {
		g = f
		h = d
		goto c
	}
	*I(p.Add(a, u(b))) = 477143
	l = 1815
	Fn52178(m, l, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, u(l1))))
	g = A
	h = l
c:
	if e != 0 {
		goto b
	}
	if g&1 == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+32))
	if C != 1 {
		goto b
	}
	Fn55120(m, l0, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18408976, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	n = h
e:
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(G))
	H = base.AtomicLoad32_8u(m, l0, i(28))
	if H != 1 {
		goto g
	}
	K = 0
	base.AtomicStore32_8(m, l0, i(28), K)
	L = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = P + 1
g:
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn55551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, t, b, w, o, q, c, x, r, d, y, e, f, z, A, B i
	var C, D, E, F, G, H, K, L, N, O, g, P, h, l, s, Q i
	var R i
	var S, T j
	_, _, _ = E, N, Q
	n = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	o = n
	q = 1
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w+o<<2)), 0, 4)))
	if c == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x == 1 {
		goto f
	}
e:
	r = 1
	d = 0
	if q&r != 0 {
		o = r
		q = d
		goto d
	}
	h = d
	l = d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = h
	s = l
g:
	Q = Fn55545(m, b+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.G0 = b + 32
	return s
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	*I(p.Add(a, v(u(c))+168)) = y + 1
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
	*I(p.Add(a, v(u(b))+28)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6952, 4)))
	if f == e {
		s = e
		goto g
	}
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(z))
	A = base.AtomicLoad32_8u(m, l0, i(60))
	if A != 1 {
		goto h
	}
	B = 0
	base.AtomicStore32_8(m, l0, i(60), B)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = F + 1
h:
	G = Fn55635(m, f, l1, l2, l3, l4, l6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = 609
	*I(p.Add(a, v(u(b))+20)) = 514833
	S = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = S
	Fn52839(m, l0+32, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	if G == g {
		h = g
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	h = P
	l = 1
	goto b
a:
	L = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn55545(m, b+28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn55701(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	var o, d, c, q, r, s, f, t, g, w, x, y, z, A, h, C i
	var D, k, E, e i
	var F, G, l, H, n, K j
	o = m.G0
	d = o - 16
	m.G0 = d
	c = Fn55684(m, l3, l0, l1, l2, d+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	if c != 0 {
		goto c
	}
	e = 1037
b:
	m.G0 = d + 16
	return e
a:
	return 0
c:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 400, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	l = F + (G - l2)
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 420, 4))))
	n = l & (0 - H)
	*J(p.Add(a, v(u(l3))+400)) = l - n
	K = *J(p.Add(a, v(u(l3))+376))
	*J(p.Add(a, v(u(l3))+376)) = j(v(n)>>20) + K
	r = *I(p.Add(a, v(u(l3))+316))
	s = *I(p.Add(a, v(u(l3))+312))
	if r != s {
		goto d
	}
	*J(p.Add(a, v(u(l3))+328)) = l2
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = -16
	*J(p.Add(a, v(u(c))+32)) = 0
	f = 0
	*B(p.Add(a, v(u(c))+44)) = b(f)
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	base.MemoryCopy(m, c+84, t+2412, i(72))
	g = 0
	*I(p.Add(a, v(u(c))+52)) = g
	*B(p.Add(a, v(u(c))+45)) = b(g)
	*I(p.Add(a, v(u(c))+40)) = -1
	w = *I(p.Add(a, v(u(l3))+316))
	x = *I(p.Add(a, v(u(l3))+312))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = (w - x) >> 2
	Fn55653(m, l3+312, d+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l3))+368))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = z + A
	*I(p.Add(a, v(u(l3))+368)) = h
	*I(p.Add(a, v(u(l3))+88)) = h
	C = *I(p.Add(a, v(u(l3))+316))
	D = *I(p.Add(a, v(u(l3))+312))
	if u(C-D) < 4001 {
		e = f
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = 1000
	*I(p.Add(a, u(d))) = 1274650
	k = 1815
	Fn52178(m, k, 0, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn55929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, t, w, g, x, y, z, A, h, j, C, f, l, D, n i
	var E, F, o, G, H, q, K, L, N, O, P, d, Q, R, r, S i
	var T, e, V, W, X i
	_ = Q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 1))))
	if t&64 == 0 {
		goto c
	}
	g = 72
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
	A = *I(p.Add(a, v(u(c))+4))
	h = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(64), 4)))))
	if u(C) <= 1 {
		goto g
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if f != 0 {
		goto h
	}
	l = Fn58097(m, A, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = l
	n = l
i:
	E = Fn57815(m, n, j, h, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(l0))+24)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4))) = 1
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 4)))
	q = Fn55930(m, l0, H, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q != 10 {
		d = q
		goto j
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 1))) = b(N)
	O = Fn55931(m, l0, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
j:
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18409980, 4)))
	r = R + 1
	*I(p.Add(a, k[19])) = r
	if r&31 != 0 {
		e = d
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if S&1 != 0 {
		e = d
		goto b
	}
	Fn58504(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
b:
	return e
g:
	Fn58989(m, 1411545, 512983, 1211)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 764170, 512983, 1450)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 764202, 512983, 1449)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if w&8 == 0 {
		e = 11
		goto b
	}
	g = 76
	goto d
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8))) = 0
	n = f
	goto i
a:
	return 0
}
func Fn56969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, t, w, d, e, f, g, h, x, y, k, l, n i
	var z, A, o, C, q, D, E, F, G, K, L, N, O, P, Q, R i
	var T, U i
	var V, W j
	_, _ = G, P
	r = m.G0
	b = r - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	if -1 < s {
		goto c
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 97, 2))))
	e = 8
	f = (d<<(uint(e)%32) | i(u(d)>>(uint(e)%32))) & 65535
	if f != 0 {
		goto d
	}
	g = t
e:
	h = c + g
	l = h + -3
	n = h + -4
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 2936
	*I(p.Add(a, v(u(b))+12)) = 512797
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	V = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = V
	o = Fn56901(m, b+20, b, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 1
	Fn56970(m, l0, l1, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn56971(m, l1, l0, 1, i(u(A<<8|z)>>3))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	P = Fn56872(m, o+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, R+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	m.G0 = b + 32
	return
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	k = c + x<<8 + y
	l = k + -4
	n = k + -5
	goto f
d:
	g = (w + -1) & (c + 99 + f)
	goto e
a:
	return
b:
	F = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn56872(m, o+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, L+64)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		{
			m.ExcTag = u(F)
			m.ExcVals[0] = v(W)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, n, d, A, o, q, e, h, C, D, k, E, f, r, F, g i
	var G, s, t, w, H i
	var x, K, l, L, c, N, O, y, P j
	Fn57083(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < x {
		l = x
		goto b
	}
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	l = K
b:
	L = base.I64_div_u_s(l, j(496))
	c = l + L<<4 + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if n == 0 {
		goto c
	}
	N = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))))
	O = base.I64_rem_u_s(c&-512, N)
	y = c & 511
	d = base.I32_wrap_i64(y)
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l2, n+base.I32_wrap_i64(O), d)
d:
	Fn57085(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 512 - d
	if o == 0 {
		goto e
	}
	base.MemoryFill(m, l2+d, i(0), o)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))) = b(c)
	P = j(v(y) >> 8)
	*B(p.Add(a, v(u(l2))+4)) = b(P)
	q = 1
	e = base.I32_wrap_i64(j(v(c)>>9))&1073741823 + q
	*B(p.Add(a, v(u(l2))+3)) = b(e)
	h = 8
	C = i(u(e) >> (uint(h) % 32))
	*B(p.Add(a, v(u(l2))+2)) = b(C)
	D = i(u(e) >> 16)
	*B(p.Add(a, v(u(l2))+1)) = b(D)
	k = 24
	E = i(u(e) >> (uint(k) % 32))
	*B(p.Add(a, u(l2))) = b(E)
	f = base.I32_wrap_i64(j(v(c)>>39)) + q
	r = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = f<<(uint(k)%32) | f&r<<(uint(h)%32) | (i(u(f)>>(uint(h)%32))&r | i(u(f)>>(uint(k)%32)))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18411784), 4)))))
	g = m.T0[F].(func(*base.Module, i) i)(m, l2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		s = 24
		t = 65280
		w = 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 508, 4))) = g<<(uint(s)%32) | g&t<<(uint(w)%32) | (i(u(g)>>(uint(w)%32))&t | i(u(g)>>(uint(s)%32)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 512
		return
	}
a:
	return
c:
	Fn58989(m, 206319, 513793, 1235)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, k, l, n, o, q, r, d, e, s, t, w, x, y i
	var z, A, B, C, D, E, F, f i
	var G, H, K, g, L, N, O, P, Q j
	h = m.G0
	b = h - 48
	m.G0 = b
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	c = b + 24
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 27, 1))))
	if l < 0 {
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = n
c:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
	L = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = L
	d = 16
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = g
	e = l0 + 24
	s = i(*S(p.Add(a, v(u(b))+35)))
	if s < 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = g
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	f = 32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = t
a:
	m.G0 = b + 48
	return l0
b:
	o = *I(p.Add(a, v(u(l2))+16))
	q = *I(p.Add(a, v(u(l2))+20))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
e:
	return 0
d:
	w = *I(p.Add(a, v(u(b))+24))
	x = *I(p.Add(a, v(u(b))+28))
	Fn7948(m, e, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	Q = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = Q
	D = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < D {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+24))
	F = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, E, F&2147483647)
	a = m.M
	goto a
f:
	z = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, v(u(b))+24))
	C = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, B, C&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto e
}
func Fn57439(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, j, l, d, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O, f, e, P, Q i
	_ = N
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701464, 1))))
	if j == g {
		goto d
	}
	l = *I(p.Add(a, k[20]))
	if l != 0 {
		goto e
	}
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, 1069568, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, k[20])) = r
	s = *I(p.Add(a, u(l0)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, 1069105, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, k[21])) = x
	y = *I(p.Add(a, u(l0)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, 1069310, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, k[22])) = C
	D = *I(p.Add(a, u(l0)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, 1069131, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, k[23])) = G
	H = *I(p.Add(a, u(l0)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, 1062148, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
b:
	Fn57440(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 16
	return e
e:
	Fn58989(m, 204513, 506742, 391)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 460229, 506742, 389)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 0
	O = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, k[24])) = O
	f = 1
	*B(p.Add(a, k[25])) = b(f)
	e = f
	goto c
a:
	return 0
}
func Fn57623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var G, c, r, d, s, h, H, t, w, k, x, y, z, K, A, f i
	var e, l, g, C, L, D, E, F, N i
	var n, o, q j
	G = m.G0
	c = G - 48
	m.G0 = c
	if l4 == 0 {
		goto d
	}
	r = 1048576
	if u(l4) < u(r) {
		goto e
	}
	d = r
f:
	s = d + l2
	h = Fn9060(m, 1, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		e = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = s + -1
	t = c + 4
	w = c + 44
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(k) < u(d) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	y = (x + l2 + -1) & (0 - l2)
	z = y - x
	if u(k-d) < u(z) {
		goto c
	}
	*I(p.Add(a, u(t))) = y
	*I(p.Add(a, u(w))) = k - z
c:
	A = 0
	f = *I(p.Add(a, v(u(c))+4))
	if f == A {
		e = A
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = f - h
	e = f
b:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+16)) = l
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*J(p.Add(a, v(u(c))+4)) = 8589935104
	n = l3 + base.I64_extend_i32_u(l4)
	if v(n) <= v(l3) {
		goto g
	}
	o = l3
	g = d
h:
	C = Fn57613(m, c+4, l1, l0, e, o, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if C != 10 {
		F = C
		goto i
	}
	q = o + base.I64_extend_i32_u(g)
	D = base.I32_wrap_i64(n - q)
	if u(g) < u(D) {
		goto j
	}
	E = D
k:
	if v(q) < v(n) {
		o = q
		g = E
		goto h
	}
g:
	F = 10
i:
	if e == 0 {
		goto l
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-N)
	a = m.M
l:
	m.G0 = c + 48
	return F
d:
	Fn58989(m, 1083524, 515009, 5833)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = l4
	goto f
a:
	return 0
j:
	E = g
	goto k
}
func Fn57979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, f, b, g, h, d, j, k, l, y, z, A, n, B, c, o i
	var q, r, e, s, t, C, D, E, F, G, H, J, w, K i
	x = m.G0
	f = 32
	b = x - f
	m.G0 = b
	g = 1
	h = l1 & g
	d = i(u(l1)>>(uint(g)%32)) & 15
	if l1&f == 0 {
		goto d
	}
	j = 192
	if l1&j == j {
		goto a
	}
	if h == 0 {
		goto a
	}
	if 5 < u(d) {
		goto a
	}
	if d != 0 {
		goto e
	}
	k = 3
f:
	n = k
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 48, 4)))
	o = c & 192
	q = 1
	r = c & q
	e = i(u(c)>>(uint(q)%32)) & 15
	if c&32 == 0 {
		goto h
	}
	if r == 0 {
		goto b
	}
	if o == 192 {
		goto b
	}
	if 5 < u(e) {
		goto b
	}
	if e != 0 {
		goto i
	}
	s = 3
j:
	t = s
k:
	if t == n {
		w = 10
		goto l
	}
	C = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 264, 4)))
	E = Fn53992(m, c&255)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = Fn53992(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = G
	*I(p.Add(a, v(u(b))+16)) = E
	Fn52998(m, D, 2, 1808, 1138155, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
m:
	w = 39
l:
	m.G0 = b + 32
	return w
b:
	Fn58989(m, 1419036, 500725, 444)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn52998(m, z, 2, 1808, 40195, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto m
d:
	l = 192
	if l1&l == l {
		goto a
	}
	if d == 0 {
		n = h
		goto g
	}
	goto a
e:
	k = 2
	goto f
c:
	return 0
h:
	if o == 192 {
		goto b
	}
	if e != 0 {
		goto b
	}
	t = r
	goto k
i:
	s = 2
	goto j
}
func Fn58702(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, q, E, F, r, G, f, H, K, L, g, N, O, s, d i
	var t, h, P, w, l, x, y, z, e, Q, R, A, n, S, T, U i
	var V, W, X, Y, o i
	var C j
	_, _, _, _ = H, Q, U, W
	D = m.G0
	c = D - 48
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q != 0 {
		f = q
		goto d
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18514344, 4)))
	r = Fn58700(m, c, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = r
	f = r
d:
	H = Fn57601(m, f, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	g = Fn57598(m, f, 52, 101, L, c+43)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if O != 1 {
		o = 100
		goto b
	}
	s = 1
	d = *I(p.Add(a, k[26]))
	t = d << (uint(s) % 32)
	h = Fn9060(m, s, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	*I(p.Add(a, u(c))) = h + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = t + -1
	w = c + 44
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(l) < u(d) {
		goto c
	}
	x = *I(p.Add(a, u(c)))
	y = (x + d + -1) & (0 - d)
	z = y - x
	if u(l-d) < u(z) {
		goto c
	}
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, u(w))) = l - z
c:
	e = *I(p.Add(a, u(c)))
	if e != 0 {
		goto f
	}
e:
	Q = Fn57604(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 13
b:
	m.G0 = c + 48
	return o
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = d
	A = e + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = e - h
	n = 0
	*I(p.Add(a, v(u(c))+36)) = n
	C = 0
	*J(p.Add(a, v(u(c))+28)) = C
	*I(p.Add(a, v(u(c))+12)) = n
	*B(p.Add(a, v(u(c))+8)) = b(n)
	*J(p.Add(a, u(c))) = 2207613190656
	S = Fn57613(m, c, f, g, e, C, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn57595(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn57604(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(A)))
	Fn9058(m, e-Y)
	a = m.M
	o = S
	goto b
}
func Fn59048(m *base.Module) {
	a := m.M
	var l, b, f, n, o, q, r, s, t, g, w, x, h, y, z, k i
	var A, B, d, e, C, c, D, E, F, G, H i
	var K, L j
	_, _, _, _, _, _, _ = n, q, s, w, y, A, G
	l = m.G0
	b = l - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11200652), i(96))
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = f
	*I(p.Add(a, v(u(b))+104)) = b + f
	K = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = K
	n = Fn52780(m, 18517028, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn9255(m, 24282, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn9646(m, 18517056, 1089387)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		d = 18517056
		e = 1
		goto a
	}
	g = 18517068
	w = Fn9646(m, g, 1089408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		d = g
		e = 0
		goto a
	}
	h = 18517080
	y = Fn9646(m, h, 1089435)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		d = h
		e = 0
		goto a
	}
	k = 18517092
	A = Fn9646(m, k, 9359917)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		d = k
		e = 0
		goto a
	}
	G = Fn9255(m, 24283, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
a:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e != 0 {
		goto c
	}
	c = d + -12
d:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	Fn9018(m, E, F&2147483647)
	a = m.M
e:
	if c != 18517056 {
		c = c + -12
		goto d
	}
c:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
}
func Fn59231(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, x, l, b, y, z, d, e, A, B, C, n, o, f, D i
	var E, g, q, F, r, G, H, K, L, s, N, O, P, h, Q, R i
	var S, t, w, T, c i
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	if 10 < k {
		c = j
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+380))
	if k < x {
		c = j
		goto a
	}
	l = 0
	b = Fn59229(m, l0, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	e = *I(p.Add(a, v(u(l0))+384))
	if e != 0 {
		goto e
	}
	Fn60657(m, d, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+372))
	if B < b {
		goto f
	}
	*I(p.Add(a, v(u(l0))+372)) = -1
f:
	C = *I(p.Add(a, v(u(l0))+376))
	if C < b {
		c = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+376)) = -1
	return 1
a:
	return c
b:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	o = n + -1
	if e == 1 {
		goto g
	}
	if b != o {
		c = l
		goto a
	}
g:
	f = 0
	if b < f {
		g = f
		goto d
	}
	if n <= b {
		g = f
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+b<<3)), 0, 4)))
	g = E
d:
	q = 1
	F = *I(p.Add(a, v(u(l0))+380))
	r = Fn59225(m, l0, 6, o+e<<(uint(q)%32)-F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+380))
	if H != 0 {
		goto c
	}
	Fn59230(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if b < 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if N <= b {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+b<<3)), 0, 8))) = base.I64_extend_i32_s(r)
c:
	P = *I(p.Add(a, v(u(l0))+384))
	if P < 2 {
		c = q
		goto a
	}
	h = 1
h:
	Q = *I(p.Add(a, v(u(l0))+380))
	if h < Q {
		goto i
	}
	Fn59223(m, l0, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
i:
	Fn59223(m, l0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	t = 1
	w = h + t
	T = *I(p.Add(a, v(u(l0))+384))
	if w < T {
		h = w
		goto h
	}
	c = t
	goto a
}
func Fn59260(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, E, ah, ai, F, h, G, b, K, aj, L, ak, al, am, k, l i
	var N, e, O, c, P, Q, w, R, S, U, an, V, ao, ap, x, W i
	var X, Y, Z, aq, aa, ar, as, n, ab, d, ac, at, y, z, r, ad i
	var f, o, ae, af, q, s, A, C i
	var t, ag, D j
	g = l0 + 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if E == 0 {
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	y = E
	z = ah
	r = ai
k:
	ad = 1
	f = r + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+r<<(uint(ad)%32))), 0, 2))))
	if o&64512 != 55296 {
		q = o
		s = f
		goto c
	}
	if f == z {
		q = o
		s = f
		goto c
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+f<<1)), 0, 2))))
	if ae&64512 != 56320 {
		q = o
		s = f
		goto c
	}
	af = r + 2
	*I(p.Add(a, v(u(l0))+32)) = af
	q = o<<10 + ae + -56613888
	s = af
c:
	if s < z {
		C = q
		goto f
	}
	A = q
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	C = A
f:
	return C
j:
	t = *J(p.Add(a, v(u(l0))+8))
	ag = *J(p.Add(a, v(u(l0))+16))
	if ag <= t {
		C = -1
		goto f
	}
	D = t + 1
	*J(p.Add(a, v(u(l0))+8)) = D
	F = *I(p.Add(a, u(l0)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(t)<<1)), 0, 2))))
	if h&64512 != 55296 {
		b = h
		goto d
	}
	if D == ag {
		b = h
		goto d
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(D)<<1)), 0, 2))))
	if G&64512 != 56320 {
		b = h
		goto d
	}
	*J(p.Add(a, v(u(l0))+8)) = t + 2
	b = h<<10 + G + -56613888
d:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = K
	if 55295 < u(b) {
		goto l
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&268435454)), 11302144, 2))))
	k = aj<<2 + b&31
b:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k<<1)), 11302144, 2))))
	if l&8 != 0 {
		goto m
	}
	if l&2 == 0 {
		n = b
		goto e
	}
	n = b + base.I32_extend16_s(l)>>7
e:
	if n == b {
		goto n
	}
	ab = 0
o:
	d = n ^ ab
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d
	if u(d) < 31 {
		goto p
	}
	if d <= -1 {
		goto q
	}
	A = d
	goto g
l:
	if 65535 < u(b) {
		goto r
	}
	if u(b) < 56320 {
		goto s
	}
	L = 0
t:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(b)>>4)&268435454)), 11302144, 2))))
	k = ak<<2 + b&31
	goto b
r:
	if u(b) <= 1114111 {
		goto u
	}
	k = 3596
	goto b
s:
	L = 640
	goto t
u:
	if !(u(b) <= 919551) {
		k = 13368
		goto b
	}
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>10)&4194302)), 11306304, 2))))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&126+al<<1)), 11302144, 2))))
	k = am<<2 + b&31
	goto b
v:
	d = 105
	goto a
w:
	d = b ^ -1
	goto a
m:
	N = i(u(l)>>3) & 8190
	e = N + 11298050
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(N)), 11298048, 2))))
	c = O & 65535
	if -1 < O {
		goto x
	}
	if b == 73 {
		goto v
	}
	if b == 304 {
		*I(p.Add(a, u(g))) = 11296400
		d = 2
		goto a
	}
h:
	if c&512 == 0 {
		goto y
	}
	d = b ^ -1
	goto a
x:
	if c&128 == 0 {
		goto h
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&127)), 11296144, 1))))
	Q = 2
	if c&256 != 0 {
		goto z
	}
	w = e + P<<1
A:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	S = i(u(R)>>4) & 15
	if S == 0 {
		goto h
	}
	*I(p.Add(a, u(g))) = w + R&15<<1 + 2
	d = S
	goto a
z:
	w = e + P<<(uint(Q)%32) + Q
	goto A
y:
	if l&2 == 0 {
		goto i
	}
	if c&16 == 0 {
		goto i
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&15)), 11296144, 1))))
	if c&256 != 0 {
		goto B
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+U<<1)), 0, 2))))
	x = an
C:
	if c&1024 != 0 {
		goto D
	}
	W = x
E:
	d = W + b
	goto a
i:
	if c&2 == 0 {
		goto F
	}
	X = 1
G:
	Y = -1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(Y<<(uint(X)%32))^j(Y))&c)), 11296144, 1))))
	if c&256 != 0 {
		goto H
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+Z<<1)), 0, 2))))
	n = aq
	goto e
B:
	V = e + U<<2
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 2))))
	x = ao<<16 | ap
	goto C
D:
	W = 0 - x
	goto E
F:
	if c&1 == 0 {
		goto w
	}
	X = 0
	goto G
H:
	aa = e + Z<<2
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 2))))
	n = ar<<16 | as
	goto e
n:
	ab = -1
	goto o
p:
	at = *I(p.Add(a, u(g)))
	y = at
	z = d
	r = K
	goto k
q:
	ac = d ^ -1
	*I(p.Add(a, v(u(l0))+28)) = ac
	A = ac
	goto g
}
func Fn59728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, ab, c, ac, G, K, z, ad, L, ae, af, ag, ah, ai, N, O i
	var aj, ak, al, am, P, d, an, n, o, ao, Q, f, ap, g, q, aq i
	var A, C, R, r, U, ar, as, at, V, W, e, au, s, t, av, X i
	var k, aw, l, w, ax, D, E, Y, x, Z, ay, az, aA, F i
	var aa, aB j
	_, _ = as, az
	y = 0
	ab = m.G0
	c = ab - 112
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if y < ac {
		F = y
		goto c
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if G&17 != 0 {
		goto d
	}
	if G&2 == 0 {
		goto i
	}
	z = l1 + 6
j:
	ad = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 2))) = h(ad)
	*I(p.Add(a, v(u(c))+48)) = 11515044
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = aa
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(L)
	*J(p.Add(a, v(u(c))+20)) = aa
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ae
	*I(p.Add(a, v(u(c))+16)) = c + 48
	af = Fn59628(m, c+12, 5, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	if af == 0 {
		V = L
		goto k
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = i(*T(p.Add(a, v(u(l1))+4)))
	if N < 0 {
		goto l
	}
	O = N >> 5
m:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	ak = Fn59670(m, ah, z, z+O<<1, aj, 0, c+12, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	V = ak
k:
	W = *I(p.Add(a, v(u(c))+20))
	if W == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+16))
	au = *I(p.Add(a, v(u(c))+28))
	s = (au - W) >> 1
	if s < -1 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	if t&16 == 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	X = t & 2
	if X != 0 {
		goto n
	}
	k = av
o:
	if s != -1 {
		goto p
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if X != 0 {
		goto q
	}
	l = aw
r:
	if k < 1 {
		E = l
		goto f
	}
	w = l
s:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if ax == 0 {
		E = w
		goto f
	}
	D = w + 2
	if u(D) < u(l+k<<1) {
		w = D
		goto s
	}
	E = D
f:
	x = (E - l) >> 1
t:
	if 1023 < x {
		goto u
	}
	Z = x<<5 | t&31
v:
	ay = Z & 65519
	*H(p.Add(a, v(u(e))+4)) = h(ay)
a:
	az = Fn60353(m, c+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	F = V
c:
	m.G0 = c + 112
	return F
d:
	*I(p.Add(a, u(l2))) = 1
	F = y
	goto c
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if K != 0 {
		z = K
		goto j
	}
	goto d
e:
	am = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if P == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+16))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	n = (an - P) >> 1
	if n < -1 {
		goto b
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if o&16 == 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Q = o & 2
	if Q != 0 {
		goto w
	}
	f = ao
x:
	if n != -1 {
		goto y
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if Q != 0 {
		goto z
	}
	g = ap
A:
	if f < 1 {
		C = g
		goto h
	}
	q = g
B:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if aq == 0 {
		C = q
		goto h
	}
	A = q + 2
	if u(A) < u(g+f<<1) {
		q = A
		goto B
	}
	C = A
h:
	r = (C - g) >> 1
C:
	if 1023 < r {
		goto D
	}
	U = r<<5 | o&31
E:
	ar = U & 65519
	*H(p.Add(a, v(u(d))+4)) = h(ar)
b:
	as = Fn60353(m, c+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
g:
	return 0
l:
	O = ai
	goto m
w:
	f = 29
	goto x
y:
	if n < f {
		goto F
	}
	R = f
G:
	r = R
	goto C
z:
	g = d + 6
	goto A
F:
	R = n
	goto G
D:
	*I(p.Add(a, v(u(d))+8)) = r
	U = o | -32
	goto E
n:
	k = 29
	goto o
p:
	if s < k {
		goto H
	}
	Y = k
I:
	x = Y
	goto t
q:
	l = e + 6
	goto r
H:
	Y = s
	goto I
u:
	*I(p.Add(a, v(u(e))+8)) = x
	Z = t | -32
	goto v
}
func Fn61255(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, c, e, g, r, h, s, N, O, P, t, Q, w, R, S, T i
	var U, x, V, W, y, z, X, Y, Z, A, aa, k, C, D, ab, l i
	var E, ac, d, f, n, F, G, H, K, o, ad, ae, q i
	var af, ag j
	L = m.G0
	c = L - 432
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(l0))+8)) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	if g == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 200, 4)))
	if O == s {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
b:
	if r == 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = t
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(l0))+28)) = Q
f:
	if h == 0 {
		goto a
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 488, 8)))
	if af == ag {
		goto g
	}
	R = 1
	*B(p.Add(a, u(l0))) = b(R)
g:
	S = *I(p.Add(a, v(u(w))+332))
	if S == 0 {
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 332, 4)))
	if U == 0 {
		goto a
	}
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if W != 9 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 472, 4)))
	if y != 0 {
		q = y
		goto c
	}
a:
	z = 0
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 6220, 1))))
	if Z&32 == z {
		q = z
		goto c
	}
	A = *I(p.Add(a, v(u(e))+12))
	aa = *I(p.Add(a, v(u(e))+16))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = k
	*I(p.Add(a, v(u(c))+20)) = aa
	*I(p.Add(a, v(u(c))+16)) = 1409169
	C = c + 32
	D = 16
	ab = m.G0
	l = ab - D
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + D
	if A == k {
		o = C
		goto d
	}
	E = c + 417
	ac = *I(p.Add(a, v(u(l))+12))
	d = C
	f = A
	n = ac
e:
	if d != E {
		goto i
	}
	o = E
d:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ad)
	*I(p.Add(a, u(c))) = c + 32
	Fn52178(m, 1472, 0, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto j
	}
	q = k
c:
	m.G0 = c + 432
	return q
k:
	o = d
	goto d
i:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
	if F != 0 {
		G = 1
		d = d + G
		f = f + G
		goto e
	}
	H = n + 4
	*I(p.Add(a, v(u(l))+12)) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if K != 0 {
		f = K
		n = H
		goto e
	}
	goto k
j:
	return 0
}
func Fn62607(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, c, d, h, t, w, e, x, j, y, z, A, B, l i
	var C, n, o, D, E, F, G, H, J, K, L, f, N, q, O, g i
	var P, Q, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	*I(p.Add(a, v(u(l0))+424)) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 4)))
	*I(p.Add(a, v(u(l0))+428)) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(s) <= u(b) {
		goto a
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto a
	}
	h = c & 127
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(t) <= u(h) {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = w + h*896
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if x&3 != 2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, j, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+428))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(C) <= u(l) {
		goto b
	}
	n = l
e:
	o = *I(p.Add(a, v(u(l0))+440))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, o, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+428))
	J = Fn62604(m, l0, e, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto g
	}
f:
	L = *I(p.Add(a, v(u(l0))+428))
	f = L + 1
	*I(p.Add(a, v(u(l0))+428)) = f
	N = *I(p.Add(a, k[27]))
	if u(f) < u(N) {
		n = f
		goto e
	}
b:
	q = 0
	*I(p.Add(a, v(u(l0))+428)) = q
	O = *I(p.Add(a, v(u(l0))+424))
	g = O + 1
	*I(p.Add(a, v(u(l0))+424)) = g
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18540964), 4)))))
	if !(u(P) <= u(g)) {
		c = g
		goto d
	}
a:
	*I(p.Add(a, v(u(l0))+428)) = 0
	S = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+424)) = S + 1
	return 137
g:
	Q = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+432)) = Q
	R = *I(p.Add(a, v(u(l0))+428))
	*I(p.Add(a, v(u(l0))+436)) = R + 1
	return 0
c:
	return 0
}
func Fn62625(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, c, d, h, t, w, e, x, j, y, z, A, B, l i
	var C, n, o, D, E, F, G, H, J, K, L, f, N, q, O, g i
	var P, Q, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	*I(p.Add(a, v(u(l0))+328)) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	*I(p.Add(a, v(u(l0))+332)) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(s) <= u(b) {
		goto a
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto a
	}
	h = c & 127
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(t) <= u(h) {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = w + h*768
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if x&3 != 2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, j, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+332))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(C) <= u(l) {
		goto b
	}
	n = l
e:
	o = *I(p.Add(a, v(u(l0))+344))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, o, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+332))
	J = Fn62622(m, l0, e, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto g
	}
f:
	L = *I(p.Add(a, v(u(l0))+332))
	f = L + 1
	*I(p.Add(a, v(u(l0))+332)) = f
	N = *I(p.Add(a, k[27]))
	if u(f) < u(N) {
		n = f
		goto e
	}
b:
	q = 0
	*I(p.Add(a, v(u(l0))+332)) = q
	O = *I(p.Add(a, v(u(l0))+328))
	g = O + 1
	*I(p.Add(a, v(u(l0))+328)) = g
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18542348), 4)))))
	if !(u(P) <= u(g)) {
		c = g
		goto d
	}
a:
	*I(p.Add(a, v(u(l0))+332)) = 0
	S = *I(p.Add(a, v(u(l0))+328))
	*I(p.Add(a, v(u(l0))+328)) = S + 1
	return 137
g:
	Q = *I(p.Add(a, v(u(l0))+328))
	*I(p.Add(a, v(u(l0))+336)) = Q
	R = *I(p.Add(a, v(u(l0))+332))
	*I(p.Add(a, v(u(l0))+340)) = R + 1
	return 0
c:
	return 0
}
func Fn62657(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, c, d, h, t, w, e, x, j, y, z, A, B, l i
	var C, n, o, D, E, F, G, H, J, K, L, f, N, q, O, g i
	var P, Q, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	*I(p.Add(a, v(u(l0))+168)) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	*I(p.Add(a, v(u(l0))+172)) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(s) <= u(b) {
		goto a
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto a
	}
	h = c & 127
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(t) <= u(h) {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = w + h*576
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if x&3 != 2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, j, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+172))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(C) <= u(l) {
		goto b
	}
	n = l
e:
	o = *I(p.Add(a, v(u(l0))+184))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, o, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+172))
	J = Fn62654(m, l0, e, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto g
	}
f:
	L = *I(p.Add(a, v(u(l0))+172))
	f = L + 1
	*I(p.Add(a, v(u(l0))+172)) = f
	N = *I(p.Add(a, k[27]))
	if u(f) < u(N) {
		n = f
		goto e
	}
b:
	q = 0
	*I(p.Add(a, v(u(l0))+172)) = q
	O = *I(p.Add(a, v(u(l0))+168))
	g = O + 1
	*I(p.Add(a, v(u(l0))+168)) = g
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18541656), 4)))))
	if !(u(P) <= u(g)) {
		c = g
		goto d
	}
a:
	*I(p.Add(a, v(u(l0))+172)) = 0
	S = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, v(u(l0))+168)) = S + 1
	return 137
g:
	Q = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, v(u(l0))+176)) = Q
	R = *I(p.Add(a, v(u(l0))+172))
	*I(p.Add(a, v(u(l0))+180)) = R + 1
	return 0
c:
	return 0
}
func Fn62751(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, af, ag, n, o, K, ah, ai, e, aj, L, ak, q, al, am, N i
	var d, an, O, f, P, r, ao, ap, aq, s, c, t, ar, w, x, Q i
	var as, at, au, R, y, av, aw, S, z, A, ax, ay, az, aA, aB, aC i
	var C, T, aD, D, aE, aF, aG, aH, b, V, E, aI, aJ, aK, W, X i
	var aL, aM, Y, aN, aO, Z, aP, aQ, F, aa, aR i
	var g, ab, aS, G, H, ac, ad, h, ae, aT, k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = l
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+84)) = af
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(ag) <= u(l) {
		goto c
	}
	n = l
j:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>6)&67108860, i(18574988), 4)))))
	if o == 0 {
		goto c
	}
	K = n & 255
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(ah) <= u(K) {
		goto c
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	e = ai + K*3904
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	if aj&3 != 2 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if ak == 0 {
		goto k
	}
	q = L + 40
	g = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	al = base.B2i32(g == 0)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if am != 1 {
		goto l
	}
	d = al ^ 1
d:
	an = *I(p.Add(a, v(u(q))+8))
	switch an {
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
		O = 0
	}
r:
	f = O
b:
	if f == 0 {
		goto a
	}
k:
	P = *I(p.Add(a, v(u(l0))+84))
	if P == 0 {
		goto a
	}
	r = P
s:
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(ao) < u(r) {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	s = aq + r<<8
	c = s + -256
	if c == ap {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+96))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(ar) < 2 {
		goto e
	}
	w = t + 64
	x = s + -232
	Q = 128
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if as != 0 {
		goto t
	}
	z = Q
	A = x
f:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(x+z)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 656, 4)))
	az = i(*B(p.Add(a, v(u(w))+12)))
	aA = *I(p.Add(a, v(u(w))+8))
	aB = Fn63386(m, 0, A, ax, t+77, ay, az, aA)
	a = m.M
	if aB != 0 {
		goto e
	}
	aC = *I(p.Add(a, v(u(l0))+84))
	C = aC + 1
	*I(p.Add(a, v(u(l0))+84)) = C
	if C != 0 {
		r = C
		goto s
	}
a:
	T = 1
	*I(p.Add(a, v(u(l0))+84)) = T
	aD = *I(p.Add(a, v(u(l0))+80))
	D = aD + T
	*I(p.Add(a, v(u(l0))+80)) = D
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(aE) <= u(D)) {
		n = D
		goto j
	}
c:
	aa = 1
	*I(p.Add(a, v(u(l0))+84)) = aa
	aR = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = aR + aa
	return 137
u:
	aF = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+88)) = aF
	aG = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, v(u(l0))+92)) = aG + 1
	aH = m.G0
	b = aH - 48
	m.G0 = b
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = aS
	E = s + -232
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if aI != 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+32)) = E
g:
	Y = 128
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(E+Y)), 0, 4)))
	*I(p.Add(a, v(u(l0))+36)) = aN
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = G
	*I(p.Add(a, v(u(b))+8)) = 11545108
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = G
	*J(p.Add(a, v(u(b))+32)) = -1
	aO = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(b))+12)) = aO
	Fn62263(m, b+8, e)
	a = m.M
	Z = 134
	if V&3 != 2 {
		F = Z
		goto h
	}
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	if V != aP {
		F = Z
		goto h
	}
	H = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+40)) = H
	if H == 0 {
		goto i
	}
	ac = *J(p.Add(a, v(u(b))+32))
	ad = *J(p.Add(a, v(u(b))+40))
	if v(ad) < v(ac) {
		goto i
	}
	aQ = *I(p.Add(a, v(u(l0))+12))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8)))
	*J(p.Add(a, v(u(l0))+72)) = h * ad
	*J(p.Add(a, v(u(l0))+56)) = h * ac
	ae = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+48)) = h * ae
	aT = base.I64_div_u_s(ae, H)
	*J(p.Add(a, v(u(l0))+64)) = h * aT
x:
	F = 0
h:
	m.G0 = b + 48
	return F
e:
	goto u
l:
	N = -1
	if g == 0 {
		d = N
		goto d
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if v(g) < v(ab) {
		d = N
		goto d
	}
	d = base.B2i32(v(ab) < v(g))
	goto d
p:
	O = base.B2i32(0 < d)
	goto r
q:
	f = i(u(d) >> 31)
	goto b
o:
	f = base.B2i32(d < 1)
	goto b
n:
	f = base.B2i32(-1 < d)
	goto b
m:
	f = base.B2i32(d == 0)
	goto b
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	au = Fn27273(m)
	a = m.M
	R = *I(p.Add(a, v(u(c))+156))
	if u(au+-1) < u(at) {
		goto y
	}
	y = x
z:
	if R == 0 {
		z = Q
		A = y
		goto f
	}
	av = *I(p.Add(a, v(u(c))+164))
	aw = Fn27273(m)
	a = m.M
	if u(aw+-1) < u(av) {
		goto A
	}
	S = 128
B:
	z = S
	A = y
	goto f
y:
	y = R
	goto z
A:
	S = 136
	goto B
v:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aK = Fn27273(m)
	a = m.M
	W = *I(p.Add(a, v(u(c))+156))
	if u(aK+-1) < u(aJ) {
		goto C
	}
	X = E
D:
	*I(p.Add(a, v(u(l0))+32)) = X
	if W == 0 {
		goto g
	}
	aL = *I(p.Add(a, v(u(c))+164))
	aM = Fn27273(m)
	a = m.M
	if u(aM+-1) < u(aL) {
		Y = 136
		goto w
	}
	goto g
C:
	X = W
	goto D
i:
	k = 0
	*J(p.Add(a, v(u(l0))+48)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = k
	goto x
}
func Fn62779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, e, A, B, C, k, D, l, n, o, E, F, q, G, r i
	var s, H, K, f, t, L, N i
	var g, h, w, x, c, y, O, d j
	z = m.G0
	b = z - 48
	m.G0 = b
	e = l1 + 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
a:
	s = 128
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = H
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	*I(p.Add(a, v(u(b))+8)) = 11545108
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
	*J(p.Add(a, v(u(b))+32)) = -1
	K = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+12)) = K
	f = 1
	t = 0
	Fn62230(m, f, t, f, f, t, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	h = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = h
	if h == 0 {
		goto b
	}
	w = *J(p.Add(a, v(u(b))+32))
	x = *J(p.Add(a, v(u(b))+40))
	if v(x) < v(w) {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+12))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c * x
	*J(p.Add(a, v(u(l0))+48)) = c * w
	y = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+40)) = c * y
	O = base.I64_div_u_s(y, h)
	*J(p.Add(a, v(u(l0))+56)) = c * O
f:
	m.G0 = b + 48
	return
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	C = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	if k != 0 {
		goto g
	}
	l = 0
h:
	n = *I(p.Add(a, v(u(l1))+156))
	if u(l+-1) < u(B) {
		goto i
	}
	o = e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	if n == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l1))+164))
	F = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	if q != 0 {
		goto k
	}
	r = 0
l:
	if u(r+-1) < u(E) {
		s = 136
		goto d
	}
	goto a
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1968, 4)))
	l = D
	goto h
i:
	o = n
	goto j
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = G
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
func Fn63248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, f, z, A, B, k, C, l, n, o, D, E, q, F, r i
	var s, G, H, c, K i
	var g, h, t, w, d, x, L, e j
	y = m.G0
	b = y - 48
	m.G0 = b
	f = l1 + 24
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if z != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
a:
	s = 128
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = G
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	*I(p.Add(a, v(u(b))+8)) = 11545068
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
	*J(p.Add(a, v(u(b))+32)) = -1
	H = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+12)) = H
	c = 0
	Fn62230(m, c, c, c, 1, c, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	h = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = h
	if h == 0 {
		goto b
	}
	t = *J(p.Add(a, v(u(b))+32))
	w = *J(p.Add(a, v(u(b))+40))
	if v(w) < v(t) {
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, 0, 18718728, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = d * w
	*J(p.Add(a, v(u(l0))+48)) = d * t
	x = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+40)) = d * x
	L = base.I64_div_u_s(x, h)
	*J(p.Add(a, v(u(l0))+56)) = d * L
f:
	m.G0 = b + 48
	return
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	B = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(B+384)), 0, 4)))
	if k != 0 {
		goto g
	}
	l = 0
h:
	n = *I(p.Add(a, v(u(l1))+156))
	if u(l+-1) < u(A) {
		goto i
	}
	o = f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	if n == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l1))+164))
	E = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if q != 0 {
		goto k
	}
	r = 0
l:
	if u(r+-1) < u(D) {
		s = 136
		goto d
	}
	goto a
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1968, 4)))
	l = C
	goto h
i:
	o = n
	goto j
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = F
	goto l
e:
	return
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = e
	goto f
}
func Fn63249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, e, A, B, C, k, D, l, n, o, E, F, q, G, r i
	var s, H, K, t, f, L, N i
	var g, h, w, x, c, y, O, d j
	z = m.G0
	b = z - 48
	m.G0 = b
	e = l1 + 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
a:
	s = 128
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = H
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	*I(p.Add(a, v(u(b))+8)) = 11545068
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
	*J(p.Add(a, v(u(b))+32)) = -1
	K = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+12)) = K
	t = 0
	f = 1
	Fn62230(m, t, f, f, f, t, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	h = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = h
	if h == 0 {
		goto b
	}
	w = *J(p.Add(a, v(u(b))+32))
	x = *J(p.Add(a, v(u(b))+40))
	if v(x) < v(w) {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+12))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c * x
	*J(p.Add(a, v(u(l0))+48)) = c * w
	y = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+40)) = c * y
	O = base.I64_div_u_s(y, h)
	*J(p.Add(a, v(u(l0))+56)) = c * O
f:
	m.G0 = b + 48
	return
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	C = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	if k != 0 {
		goto g
	}
	l = 0
h:
	n = *I(p.Add(a, v(u(l1))+156))
	if u(l+-1) < u(B) {
		goto i
	}
	o = e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	if n == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l1))+164))
	F = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	if q != 0 {
		goto k
	}
	r = 0
l:
	if u(r+-1) < u(E) {
		s = 136
		goto d
	}
	goto a
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1968, 4)))
	l = D
	goto h
i:
	o = n
	goto j
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = G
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
func Fn64458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, e, an, c, b, ao, ap, j, k, z, A, l, C, E, G, n i
	var o, H, aq, K, ar, L, as, N, O, P, Q, R, S, at, q, r i
	var T, U, s, V, W, X, t, w, Y, au, Z, av, aa, aw, ab, ac i
	var ad, ae, af, ag, ax, ah, ay, az, aA, ai, aB, aj, h, aC, x, aD i
	var aE, aF, aG, aH, y, ak, aI, aJ, aK, aL, g i
	var aM f
	var aN, al d
	am = m.G0
	e = am - 16
	m.G0 = e
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if an != 0 {
		g = 1
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if ao != 1 {
		goto i
	}
	if b != 4 {
		goto j
	}
	aM = *F(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	al = base.F64_promote_f32(aM)
k:
	if base.F64_ne(al, d(0)) != 0 {
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 23987720, 4)))
	g = ap
a:
	m.G0 = e + 16
	return g
i:
	at = i(*B(p.Add(a, v(u(l0))+8)))
	switch at {
	case 0:
		goto m
	case 1:
		h = b
		goto c
	case 2:
		goto n
	default:
	}
	Fn52199(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	al = aN
	goto k
l:
	j = 0
	k = b & -4
	if k == j {
		n = j
		goto o
	}
	z = j
	A = k
	l = c
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = base.I32_rotl((i(u(C*-862048943)>>17)|C*380141568)*461845907^z, i(13))*5 + -430675100
	G = A + -4
	if G != 0 {
		z = E
		A = G
		l = l + 4
		goto p
	}
	n = E
o:
	o = c + k
	H = 0
	switch b & 3 {
	default:
		O = n
	case 1:
		L = H
		goto d
	case 2:
		K = H
		goto e
	case 3:
		goto q
	}
r:
	P = O ^ b
	Q = 16
	R = (i(u(P)>>(uint(Q)%32)) ^ P) * -2048144789
	S = (i(u(R)>>13) ^ R) * -1028477387
	g = i(u(S)>>(uint(Q)%32)) ^ S
	goto a
d:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	N = L ^ as
	O = (i(u(N*-862048943)>>17)|N*380141568)*461845907 ^ n
	goto r
e:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	L = ar<<8 | K
	goto d
q:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	K = aq << 16
	goto e
c:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))))
	if aC != 1 {
		y = h
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+4))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	if aD != 1 {
		y = h
		goto f
	}
	aE = *I(p.Add(a, v(u(x))+108))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, x, c, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	y = aG
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*J(p.Add(a, u(e))) = 4
	ak = *I(p.Add(a, v(u(l0))+4))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 112, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	m.T0[aJ].(func(*base.Module, i, i, i, i, i))(m, ak, c, y, e+8, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(e))+8))
	g = aL
	goto a
n:
	ah = *I(p.Add(a, v(u(l0))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 108, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	ai = m.T0[aA].(func(*base.Module, i, i, i, i) i)(m, ah, c, c+b, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if u(ai) < u(b) {
		goto s
	}
	aj = b
t:
	h = aj
	goto c
m:
	q = 0
	r = b & -4
	if r == q {
		t = q
		goto u
	}
	T = q
	U = r
	s = c
v:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	W = base.I32_rotl((i(u(V*-862048943)>>17)|V*380141568)*461845907^T, i(13))*5 + -430675100
	X = U + -4
	if X != 0 {
		T = W
		U = X
		s = s + 4
		goto v
	}
	t = W
u:
	w = c + r
	Y = 0
	switch b & 3 {
	default:
		ac = t
	case 1:
		aa = Y
		goto g
	case 2:
		Z = Y
		goto h
	case 3:
		goto w
	}
x:
	ad = ac ^ b
	ae = 16
	af = (i(u(ad)>>(uint(ae)%32)) ^ ad) * -2048144789
	ag = (i(u(af)>>13) ^ af) * -1028477387
	g = i(u(ag)>>(uint(ae)%32)) ^ ag
	goto a
g:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ab = aa ^ aw
	ac = (i(u(ab*-862048943)>>17)|ab*380141568)*461845907 ^ t
	goto x
h:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	aa = av<<8 | Z
	goto g
w:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	Z = au << 16
	goto h
b:
	return 0
s:
	aj = ai
	goto t
}
func Fn64798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var q, f, g, r, d, h, b, e, s, k, l, n, c, t, w, x i
	var y, z, A, B, C, D i
	var o, E, F, G j
	_, _ = x, B
	q = m.G0
	if l8 != 0 {
		goto c
	}
	c = 0
d:
	if l0 != 1 {
		goto e
	}
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	x = Fn29156(m, w, 1, 882685, l1, l2, l3, l4, l5, l6, c, l8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	if c != 0 {
		Fn9016(m, c)
		a = m.M
	}
	return 0
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = base.I64_extend_i32_u(l8) * 24
	if base.I32_wrap_i64(j(v(o)>>32)) != 0 {
		goto h
	}
	f = base.I32_wrap_i64(o)
i:
	g = Fn9014(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	h = l8
j:
	b = g + d
	e = l7 + d
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	switch s {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	n = h + -1
	if n != 0 {
		d = d + 24
		h = n
		goto j
	}
	c = g
	goto d
h:
	f = -1
	goto i
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 2
	l = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = G
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 1
	k = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = F
	goto b
e:
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	B = Fn29156(m, A, 2, 827793, l1, l2, l3, l4, l5, l6, c, l8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	return 0
}
func Fn64884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, c, n, d, o, e, q, r, s, t, f, w, x, g, y i
	var z, A, B, h, C, D, E, F, j i
	l = m.G0
	b = l - 240
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n == 0 {
		goto d
	}
	d = 0
	Fn52178(m, 3952, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	j = 1
e:
	m.G0 = b + 240
	return j
c:
	j = 0
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, e, 11581624, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	base.MemoryFill(m, b+44, i(0), i(196))
	f = Fn52009(m, l2, 32, 0, b+44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = f
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	Fn52178(m, 3936, 0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	g = *I(p.Add(a, k[8]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, g, 11581636, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	base.MemoryFill(m, b+44, i(0), i(196))
	h = Fn52008(m, l2, 0, b+44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = h
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	Fn52178(m, 3937, 0, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l1
	Fn52178(m, 3938, 0, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	return 0
}
func Fn65173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var o j
	var a, q, r, d, e, f, g, h, k, l, n, s i
	o = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a = Fn65172(m, l2)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if a == 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
		r = l2 & 1
		*B(p.Add(c, v(u(a))+8)) = b(r)
		if l1 != 4 {
			d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 132, 4)))
			if d != 0 {
				e = 28330
			} else {
				e = 28329
			}
			if d != 0 {
				f = 28332
			} else {
				f = 28331
			}
			g = 28333
			h = e
			k = 28334
			l = f
			n = 28335
		} else {
			g = 28325
			h = 28324
			k = 28326
			l = 28327
			n = 28328
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = 28336
		*I(p.Add(c, v(u(a))+156)) = k
		*I(p.Add(c, v(u(a))+152)) = l
		*I(p.Add(c, v(u(a))+148)) = 28337
		*I(p.Add(c, v(u(a))+144)) = n
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 188, 4))) = g
		*I(p.Add(c, v(u(a))+184)) = 28338
		*I(p.Add(c, v(u(a))+180)) = 28339
		*I(p.Add(c, v(u(a))+164)) = 28340
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 4))) = 28341
		*I(p.Add(c, v(u(a))+172)) = 28342
		*I(p.Add(c, v(u(a))+196)) = h
		*I(p.Add(c, v(u(a))+192)) = 28343
		s = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(a)), 332, 1))) = b(s)
		*I(p.Add(c, v(u(a))+328)) = 28344
		*I(p.Add(c, v(u(a))+324)) = 28345
		*I(p.Add(c, v(u(a))+320)) = 28346
		*I(p.Add(c, v(u(a))+160)) = 28347
		*J(p.Add(c, u(a))) = o
	}
	return a
}
func Fn65584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, h, j, k, f, l, g, n, o, e, q, r, s, c i
	if !(u(l2) < u(l3)) {
		return -101
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = b & 255
	if !(b < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		return 1
	}
	if 4294967263 < u(b) {
		goto b
	}
	h = 0
	if u(b) < 4294967234 {
		c = h
		goto a
	}
	if u(l2+2) <= u(l3) {
		goto c
	}
	return -102
a:
	return c
b:
	if 4294967279 < u(b) {
		goto d
	}
	if u(l2+3) <= u(l3) {
		goto e
	}
	return -103
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if j&192 != 128 {
		c = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j&63 | d<<6&1984
	return 2
d:
	if u(l2+4) <= u(l3) {
		goto f
	}
	return -104
e:
	k = 0
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 2))))
	if f&49344 != 32896 {
		c = k
		goto a
	}
	l = d << 12 & 61440
	g = l | f<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g | i(u(f)>>8)&63
	if u(g) < 2048 {
		c = k
		goto a
	}
	if u(l) < 57344 {
		goto g
	}
	n = 3
h:
	if 55295 < u(g) {
		goto i
	}
	o = 3
j:
	return o
g:
	n = 0
	goto h
i:
	o = n
	goto j
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e&-1061109512 != -2139062032 {
		return 0
	}
	q = 4
	r = e<<(uint(q)%32)&258048 | d<<18&1835008
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(e)>>10)&4032 | i(u(e)>>24)&63 | r
	if u(r+-1114112) < 4293918720 {
		goto k
	}
	s = q
l:
	c = s
	goto a
k:
	s = 0
	goto l
}
func Fn65608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, d, s, c, b, O, t, P, w, g, x, Q, R, T, E, U i
	var F, V, W, y, X, Y, Z, e, h, G, j, ap, aq, aa, ab, k i
	var l, ac, ar, z, n, A, ad, ae, af, J, ag, K, ah, ai, C, aj i
	var ak, al, f, o, L, q, as, at, am, au, D, r, an, av, N i
	ao = m.G0
	d = ao - 16
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = l1
	b = l2
j:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if t == 0 {
		goto g
	}
	if O == 0 {
		goto g
	}
	if base.I32_extend8_s(t) < 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t*12)), 14661348, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = P
	k = P
	l = c + 1
c:
	ac = i(*S(p.Add(a, u(b))))
	if ac < 0 {
		goto l
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ac*12)), 14661348, 4)))
	D = b + 1
	r = ar
d:
	if k == r {
		c = l
		b = D
		goto j
	}
	N = k - r
h:
	m.G0 = d + 16
	return N
g:
	N = t - O
	goto h
i:
	av = Fn9471(m, an, b)
	a = m.M
	N = av
	goto h
k:
	w = d + 12
	g = i(*S(p.Add(a, u(c))))
	x = g & 255
	if g < 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = x
	h = 1
e:
	if h == 0 {
		an = c
		goto i
	}
	G = c + h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(ap) < u(j) {
		k = j
		l = G
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(j)>>6)&67108860)), 0, 4)))
	if aa == 0 {
		k = j
		l = G
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+j&255*12)), 4, 4)))
	*I(p.Add(a, v(u(d))+12)) = ab
	k = ab
	l = G
	goto c
m:
	if 4294967263 < u(g) {
		goto n
	}
	Q = 0
	if u(g) < 4294967234 {
		e = Q
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if R&192 != 128 {
		e = Q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = R&63 | x<<6&1984
	h = 2
	goto e
a:
	h = e
	goto e
n:
	if 4294967279 < u(g) {
		goto o
	}
	T = 0
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	if E&49344 != 32896 {
		e = T
		goto a
	}
	U = x << 12 & 61440
	F = U | E<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F | i(u(E)>>8)&63
	if u(F) < 2048 {
		e = T
		goto a
	}
	if u(U) < 57344 {
		goto p
	}
	V = 3
q:
	if 55295 < u(F) {
		goto r
	}
	W = 3
s:
	h = W
	goto e
o:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if y&-1061109512 != -2139062032 {
		e = 0
		goto a
	}
	X = 4
	Y = y<<(uint(X)%32)&258048 | x<<18&1835008
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = i(u(y)>>10)&4032 | i(u(y)>>24)&63 | Y
	if u(Y+-1114112) < 4293918720 {
		goto t
	}
	Z = X
u:
	e = Z
	goto a
p:
	V = 0
	goto q
r:
	W = V
	goto s
t:
	Z = 0
	goto u
l:
	z = d + 8
	n = i(*S(p.Add(a, u(b))))
	A = n & 255
	if n < 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = A
	o = 1
f:
	if o == 0 {
		an = l
		goto i
	}
	L = b + o
	q = *I(p.Add(a, v(u(d))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(as) < u(q) {
		D = L
		r = q
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(q)>>6)&67108860)), 0, 4)))
	if am == 0 {
		D = L
		r = q
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(am+q&255*12)), 4, 4)))
	D = L
	r = au
	goto d
v:
	if 4294967263 < u(n) {
		goto w
	}
	ad = 0
	if u(n) < 4294967234 {
		f = ad
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if ae&192 != 128 {
		f = ad
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ae&63 | A<<6&1984
	o = 2
	goto f
b:
	o = f
	goto f
w:
	if 4294967279 < u(n) {
		goto x
	}
	af = 0
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	if J&49344 != 32896 {
		f = af
		goto b
	}
	ag = A << 12 & 61440
	K = ag | J<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = K | i(u(J)>>8)&63
	if u(K) < 2048 {
		f = af
		goto b
	}
	if u(ag) < 57344 {
		goto y
	}
	ah = 3
z:
	if 55295 < u(K) {
		goto A
	}
	ai = 3
B:
	o = ai
	goto f
x:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if C&-1061109512 != -2139062032 {
		f = 0
		goto b
	}
	aj = 4
	ak = C<<(uint(aj)%32)&258048 | A<<18&1835008
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = i(u(C)>>10)&4032 | i(u(C)>>24)&63 | ak
	if u(ak+-1114112) < 4293918720 {
		goto C
	}
	al = aj
D:
	f = al
	goto b
y:
	ah = 0
	goto z
A:
	ai = ah
	goto B
C:
	al = 0
	goto D
}
func Fn65821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32 {
	a := m.M
	var c, t, k, bF, bG, dE, aP, aQ, e, bH, bI, aR, bJ, bK, w, bL i
	var x, bM, W, dF, bN, bO, F, X, aS, aT, bP, bQ, dG, dH, Y, bR i
	var bS, bT, dI, bU, aU, G, bV, bW, aV, bX, bY, Z, bZ, b0, b1, aa i
	var ab, aW, aX, b2, b3, b4, ac, aY, b5, dJ, dK, b6, ad, dL, ae, b7 i
	var b8, dM, dN, b9, ca, cb, cc, cd, aZ, o, y, a0, af, ce, a1, cf i
	var a2, cg, ch, ci, a3, a4, cj, a5, a6, a7, ck, a8, cl, d, dO, cm i
	var cn, co, l, cp, g, cq, cr, cs, a9, ct, ag, ba, bb, K, ah, ai i
	var aj, bc, ak, dP, cu, bd, cv, L, al, dQ, cw, cx, N, be, am, cy i
	var cz, cA, cB, cC, bf, an, z, ao, cD, ap, dR, dS, dT, q, A, cE i
	var aq, bg, dU, dV, ar, as, bh, cF, at, dW, cG, cH, au, O, cI, bi i
	var P, cJ, bj, bk, bl, Q, cK, av, dX, cL, bm, cM, cN, dY, dZ, aw i
	var bn, cO, cP, cQ, d0, bo, cR, ax, cS, bp, d1, d2, cT, d3, ay, az i
	var cU, cV, d4, R, n, bq, br, f, cW, cX, bs, cY, cZ, C, c0, D i
	var c1, aA, d5, c2, c3, S, aB, bt, bu, c4, c5, d6, d7, aC, c6, c7 i
	var c8, d8, c9, bv, V, da, db, bw, dc, dd, aD, de, df, dg, aE, aF i
	var bx, by, dh, di, dj, aG, bz, dk, d9, ea, dl, aH, eb, aI, dm, dn i
	var ec, ed, do, dp, dq, dr, ds, bA, r, E, bB, aJ, dt, bC, du, bD i
	var dv, aK i
	var dw, aL, ee, s, dx, aM, ef, bE, dy, eg, aN, dz, eh, dA, dB, dC j
	var dD, aO j
	_, _ = dQ, dX
	c = l6
	t = l10
	k = l11
	switch l4 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		aK = -1
	}
c:
	return aK
n:
	ch = 32 - base.I32_clz(l8)
	ci = 33 - base.I32_clz(c)
	if u(ch) < u(ci) {
		goto p
	}
	a3 = ci
q:
	a4 = l8 + -1
	cj = 29 - base.I32_clz(a4)
	if l3 != 0 {
		goto r
	}
	a5 = 11
s:
	if u(cj) < u(a5) {
		goto t
	}
	a6 = a5
u:
	if u(a6) < u(a3) {
		goto v
	}
	a7 = a6
w:
	ck = 5
	if u(ck) < u(a7) {
		goto x
	}
	a8 = ck
y:
	cl = 12
	if u(a8) < u(cl) {
		goto z
	}
	d = cl
A:
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4+l7)), 0, 1))))
	cm = 2
	cn = l5 + dO<<(uint(cm)%32)
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if u(co) < u(cm) {
		l = l8
		goto B
	}
	*I(p.Add(a, u(cn))) = co + -1
	l = a4
B:
	cp = -1
	if d != 0 {
		goto C
	}
	g = 11
D:
	if u(g) < 5 {
		ay = cp
		goto b
	}
	if u(g) <= 12 {
		goto E
	}
	az = -44
d:
	if 4294967176 < u(az) {
		aK = az
		goto c
	}
	if u(d) <= 12 {
		goto F
	}
	R = -44
e:
	if 4294967176 < u(R) {
		aK = R
		goto c
	}
	n = l14 + 108
	dD = 1
	bq = c + 2
	if v((dD<<(uint(base.I64_extend_i32_u(d))%64)+base.I64_extend_i32_u(bq))<<(uint(dD)%64)&-4+8) <= v(base.I64_extend_i32_u(i(1140))) {
		goto G
	}
	bD = -44
H:
	if u(bD) < 4294967177 {
		goto I
	}
	dv = bD
J:
	aK = dv
	goto c
l:
	dw = 1
	aP = k + 2
	if v((dw<<(uint(base.I64_extend_i32_u(t))%64)+base.I64_extend_i32_u(aP))<<(uint(dw)%64)&-4+8) <= v(base.I64_extend_i32_u(l15)) {
		goto K
	}
	a2 = -44
L:
	if u(a2) < 4294967177 {
		goto M
	}
	cg = a2
N:
	return cg
o:
	if l13 == 0 {
		goto O
	}
	base.MemoryCopy(m, l2, l12, l13)
O:
	return 0
m:
	bF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = bF
	*H(p.Add(a, u(l2))) = h(bF)
	bG = c & 255
	*H(p.Add(a, v(u(l2))+2)) = h(bG)
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+bG<<3)), 8, 8))) = 0
	if l1 == 0 {
		return -70
	}
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(dE)
	return 1
K:
	aQ = 1
	e = aQ << (uint(t) % 32)
	bH = 3
	bI = i(u(e) >> (uint(aQ) % 32))
	aR = i(u(e)>>(uint(bH)%32)) + bI + bH
	bJ = l2 + 4
	if t != 0 {
		goto P
	}
	bK = aQ
Q:
	w = i(j(e) + j(i(-1)))
	bL = 1
	x = l14 + k<<(uint(bL)%32) + 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(k)
	*H(p.Add(a, u(l2))) = h(t)
	bM = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 2))) = h(bM)
	W = k + bL
	if W != 0 {
		goto R
	}
	dF = i(j(e) + j(i(1)))
	*H(p.Add(a, u(l14))) = h(dF)
S:
	b3 = 1
	b4 = 0
	ac = b4
	aY = b4
T:
	b5 = l14 + i(j(e)+j(k<<(uint(b3)%32))) + aY
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+ac&w)), 0, 1))) = b(dJ)
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+(ac+aR)&w)), 0, 1))) = b(dK)
	b6 = aY + 2
	if u(b6) < u(e) {
		ac = (ac + aR<<(uint(b3)%32)) & w
		aY = b6
		goto T
	}
U:
	ad = 0
V:
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+ad)), 0, 1))))
	ae = 1
	b7 = l14 + dL<<(uint(ae)%32)
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 2))))
	dM = b8 + ae
	*H(p.Add(a, u(b7))) = h(dM)
	dN = i(j(e) + j(ad))
	*H(p.Add(a, base.MemoryEA(m, v(u(bJ+b8<<(uint(ae)%32))), 0, 2))) = h(dN)
	b9 = ad + ae
	if e != b9 {
		ad = b9
		goto V
	}
	ca = 1
	if u(ca) < u(W) {
		goto W
	}
	cb = ca
X:
	cc = t<<16 - e
	cd = cb
	aZ = l9
	o = bJ + bK<<2
	y = 0
Y:
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 2))))
	switch a0 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	if a0 != 65535 {
		goto ab
	}
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = y + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = cc
	a1 = y + 1
f:
	cf = cd + -1
	if cf != 0 {
		cd = cf
		aZ = aZ + 2
		o = o + 8
		y = a1
		goto Y
	}
	a2 = 0
	goto L
P:
	bK = bI
	goto Q
R:
	bN = 2
	if u(bN) < u(aP) {
		goto ac
	}
	bO = bN
ad:
	F = l14
	X = w
	aS = bM
	aT = l9
ae:
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	if bQ != 65535 {
		goto af
	}
	dG = bP + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(F+2)), 0, 2))) = h(dG)
	*B(p.Add(a, base.MemoryEA(m, v(u(x+X)), 0, 1))) = b(aS)
	Y = X + -1
ag:
	bR = 2
	bS = aS + 1
	if bO+-1 != bS {
		F = F + bR
		X = Y
		aS = bS
		aT = aT + bR
		goto ae
	}
	bT = 1
	dI = i(j(e) + j(bT))
	*H(p.Add(a, base.MemoryEA(m, v(u(l14+W<<(uint(bT)%32))), 0, 2))) = h(dI)
	if Y == w {
		goto ah
	}
	bU = 0
	aU = bU
	G = bU
ai:
	bV = 1
	bW = i(*T(p.Add(a, base.MemoryEA(m, v(u(l9+G<<(uint(bV)%32))), 0, 2))))
	if bW < bV {
		b0 = aU
		goto aj
	}
	aV = aU
	bX = 0
ak:
	*B(p.Add(a, base.MemoryEA(m, v(u(x+aV)), 0, 1))) = b(G)
	bY = aV
al:
	Z = (bY + aR) & w
	if u(Y) < u(Z) {
		bY = Z
		goto al
	}
	bZ = bX + 1
	if bZ != bW {
		aV = Z
		bX = bZ
		goto ak
	}
	b0 = Z
aj:
	if base.B2i32(G == k) == 0 {
		aU = b0
		G = G + 1
		goto ai
	}
	goto U
ac:
	bO = aP
	goto ad
af:
	dH = bP + bQ
	*H(p.Add(a, base.MemoryEA(m, v(u(F+2)), 0, 2))) = h(dH)
	Y = X
	goto ag
ah:
	b1 = 0
	aa = b1
	ab = b1
	aL = 0
am:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(x)+j(e))+ab)), 0, 8))) = aL
	aW = i(*T(p.Add(a, base.MemoryEA(m, v(u(l9+aa<<1)), 0, 2))))
	if aW < 9 {
		goto an
	}
	aX = 8
ao:
	*J(p.Add(a, base.MemoryEA(m, v(u(l14+i(j(e)+j(k<<1))+ab+aX+4)), 0, 8))) = aL
	b2 = aX + 8
	if b2 < aW {
		aX = b2
		goto ao
	}
an:
	if base.B2i32(aa == k) == 0 {
		aa = aa + 1
		ab = ab + aW
		aL = aL + 72340172838076673
		goto am
	}
	goto S
W:
	cb = W
	goto X
ab:
	af = base.I32_extend16_s(a0)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = y - af
	ce = t + -31 + base.I32_clz(af+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = ce<<16 - af<<(uint(ce)%32)
	a1 = y + af
	goto f
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = cc + 65536
	a1 = y
	goto f
M:
	cg = 0
	goto N
p:
	a3 = ch
	goto q
r:
	a5 = l3
	goto s
t:
	a6 = cj
	goto u
v:
	a7 = a3
	goto w
x:
	a8 = a7
	goto y
z:
	d = a8
	goto A
b:
	az = ay
	goto d
C:
	g = d
	goto D
E:
	cq = 32 - base.I32_clz(l)
	cr = 33 - base.I32_clz(c)
	if u(cq) < u(cr) {
		goto ap
	}
	cs = cr
aq:
	if u(g) < u(cs) {
		ay = cp
		goto b
	}
	if 2047 < u(l) {
		goto ar
	}
	a9 = 1
as:
	ct = i(u(l) >> (uint(g) % 32))
	ee = base.I64_div_u_s(j(4611686018427387904), base.I64_extend_i32_u(l))
	s = base.I64_extend_i32_u(62 - g)
	ag = 0
	ba = i(1) << (uint(g) % 32)
	bb = l5
	K = l14
	ah = ba
	ai = ag
	aj = ag
	bc = ag
at:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if ak == l {
		ay = ag
		goto b
	}
	if ak != 0 {
		goto au
	}
	dP = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(dP)
	N = ah
	be = ai
	am = aj
g:
	cy = bc + 1
	if u(cy) <= u(c) {
		bb = bb + 4
		K = K + 2
		ah = N
		ai = be
		aj = am
		bc = cy
		goto at
	}
	cz = 1
	cA = l14 + am<<(uint(cz)%32)
	cB = i(*T(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 2))))
	if 0-N < cB>>(uint(cz)%32) {
		goto av
	}
	cC = i(u(l*3) >> (uint(g+1) % 32))
	bf = l5
	an = l
	z = l14
	ao = 0
	cD = -1
aw:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if ap != 0 {
		goto ax
	}
	dR = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(dR)
	q = an
	A = ao
h:
	cE = cD + 1
	if c != cE {
		bf = bf + 4
		an = q
		z = z + 2
		ao = A
		cD = cE
		goto aw
	}
	aq = ba - A
	if aq == 0 {
		goto a
	}
	bg = c + 1
	dU = base.I32_div_u_s(q, aq)
	if u(dU) <= u(cC) {
		bi = q
		P = aq
		cJ = A
		goto ay
	}
	dV = base.I32_div_u_s(q*3, aq<<1)
	ar = l14
	as = q
	bh = l5
	cF = bg
	at = A
az:
	dW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))))
	if dW != 65534 {
		au = as
		O = at
		goto i
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if u(dV) < u(cG) {
		au = as
		O = at
		goto i
	}
	cH = 1
	*H(p.Add(a, u(ar))) = h(cH)
	au = as - cG
	O = at + cH
i:
	cI = cF + -1
	if cI != 0 {
		ar = ar + 2
		as = au
		bh = bh + 4
		cF = cI
		at = O
		goto az
	}
	bi = au
	P = ba - O
	cJ = O
ay:
	if cJ != bg {
		goto aA
	}
	bj = 0
	bk = bj
	bl = l5
	Q = bj
	cK = bj
aB:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	dX = base.B2i32(u(Q) < u(av))
	if u(Q) < u(av) {
		goto aC
	}
	cL = Q
aD:
	if u(Q) < u(av) {
		goto aE
	}
	bm = cK
aF:
	cM = bk + 1
	if bg != cM {
		bk = cM
		bl = bl + 4
		Q = cL
		cK = bm
		goto aB
	}
	cN = l14 + bm<<1
	dY = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 2))))
	dZ = dY + P
	*H(p.Add(a, u(cN))) = h(dZ)
a:
	ay = g
	goto b
ap:
	cs = cq
	goto aq
ar:
	a9 = -1
	goto as
au:
	if !(u(ct) < u(ak)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(a9)
		N = ah + -1
		be = ai
		am = aj
		goto g
	}
	dx = ee * base.I64_extend_i32_u(ak)
	aM = j(v(dx) >> (uint(s) % 64))
	if v(aM) <= 7 {
		goto aG
	}
	bd = base.I32_wrap_i64(aM)
aH:
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(bd)
	cv = 65535
	L = bd & cv
	al = ai & cv
	dQ = base.B2i32(u(al) < u(L))
	if u(al) < u(L) {
		goto aI
	}
	cw = al
aJ:
	if u(al) < u(L) {
		goto aK
	}
	cx = aj
aL:
	N = ah - L
	be = cw
	am = cx
	goto g
aG:
	cu = base.I32_wrap_i64(aM)
	ef = j(*U(p.Add(a, base.MemoryEA(m, v(u(cu<<2)), 14726016, 4))))
	bd = base.B2i32(v(ef<<(uint(s+-20)%64)) < v(dx-aM<<(uint(s)%64))) + cu
	goto aH
aI:
	cw = L
	goto aJ
aK:
	cx = bc
	goto aL
av:
	d3 = cB + N
	*H(p.Add(a, u(cA))) = h(d3)
	goto a
ax:
	if u(ct) < u(ap) {
		goto aM
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(a9)
aN:
	q = an - ap
	A = ao + 1
	goto h
aM:
	if !(u(cC) < u(ap)) {
		dS = 1
		*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(dS)
		goto aN
	}
	dT = 65534
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(dT)
	q = an
	A = ao
	goto h
aA:
	if bi != 0 {
		goto aO
	}
	if P == 0 {
		goto a
	}
	aw = 0
	bn = P
aP:
	cO = 1
	cP = l14 + aw<<(uint(cO)%32)
	cQ = i(*T(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 2))))
	if cQ < cO {
		bo = bn
		goto aQ
	}
	d0 = cQ + 1
	*H(p.Add(a, u(cP))) = h(d0)
	bo = bn + -1
aQ:
	if aw == c {
		goto aR
	}
	cR = aw + 1
aS:
	if bo != 0 {
		aw = cR
		bn = bo
		goto aP
	}
	goto a
aC:
	cL = av
	goto aD
aE:
	bm = bk
	goto aF
aO:
	bE = -1
	dy = bE<<(uint(s+bE)%64) ^ bE
	eg = base.I64_div_u_s(base.I64_extend_i32_u(P)<<(uint(s)%64)+dy, base.I64_extend_i32_u(bi))
	ax = l14
	cS = 0
	bp = l5
	aN = dy
aT:
	d1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	if d1 != 65534 {
		dC = aN
		goto j
	}
	dz = j(v(aN) >> (uint(s) % 64))
	eh = j(*U(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))))
	dA = eg*eh + aN
	dB = j(v(dA) >> (uint(s) % 64))
	if dz != dB {
		goto aU
	}
	az = -1
	goto d
aR:
	cR = 0
	goto aS
j:
	cT = cS + 1
	if u(cT) <= u(c) {
		ax = ax + 2
		cS = cT
		bp = bp + 4
		aN = dC
		goto aT
	}
	goto a
aU:
	d2 = base.I32_wrap_i64(dB) - base.I32_wrap_i64(dz)
	*H(p.Add(a, u(ax))) = h(d2)
	dC = dA
	goto j
F:
	if !(5 <= u(d)) {
		R = -1
		goto e
	}
	cU = 3
	if c != 0 {
		goto aV
	}
	cV = 512
aW:
	d4 = Fn65805(m, l0, l1, l14, c, d, base.B2i32(u(cV) <= u(l1)))
	a = m.M
	R = d4
	goto e
aV:
	cV = i(u((c+1)*d+6)>>(uint(cU)%32)) + cU
	goto aW
G:
	br = 1
	f = br << (uint(d) % 32)
	cW = 3
	cX = i(u(f) >> (uint(br) % 32))
	bs = i(u(f)>>(uint(cW)%32)) + cX + cW
	cY = l2 + 4
	if d != 0 {
		goto aX
	}
	cZ = br
aY:
	C = i(j(f) + j(i(-1)))
	c0 = 1
	D = n + c<<(uint(c0)%32) + 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(c)
	*H(p.Add(a, u(l2))) = h(d)
	c1 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(c1)
	aA = c + c0
	if aA != 0 {
		goto aZ
	}
	d5 = i(j(f) + j(i(1)))
	*H(p.Add(a, u(n))) = h(d5)
a0:
	di = 1
	dj = 0
	aG = dj
	bz = dj
a1:
	dk = n + i(j(f)+j(c<<(uint(di)%32))) + bz
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+aG&C)), 0, 1))) = b(d9)
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+(aG+bs)&C)), 0, 1))) = b(ea)
	dl = bz + 2
	if u(dl) < u(f) {
		aG = (aG + bs<<(uint(di)%32)) & C
		bz = dl
		goto a1
	}
a2:
	aH = 0
a3:
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+aH)), 0, 1))))
	aI = 1
	dm = n + eb<<(uint(aI)%32)
	dn = i(*H(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 2))))
	ec = dn + aI
	*H(p.Add(a, u(dm))) = h(ec)
	ed = i(j(f) + j(aH))
	*H(p.Add(a, base.MemoryEA(m, v(u(cY+dn<<(uint(aI)%32))), 0, 2))) = h(ed)
	do = aH + aI
	if f != do {
		aH = do
		goto a3
	}
	dp = 1
	if u(dp) < u(aA) {
		goto a4
	}
	dq = dp
a5:
	dr = d<<16 - f
	ds = dq
	bA = l14
	r = cY + cZ<<2
	E = 0
a6:
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 2))))
	switch bB {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	if bB != 65535 {
		goto a9
	}
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = E + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = dr
	bC = E + 1
k:
	du = ds + -1
	if du != 0 {
		ds = du
		bA = bA + 2
		r = r + 8
		E = bC
		goto a6
	}
	bD = 0
	goto H
aX:
	cZ = cX
	goto aY
aZ:
	c2 = 2
	if u(c2) < u(bq) {
		goto ba
	}
	c3 = c2
bb:
	S = n
	aB = C
	bt = c1
	bu = l14
bc:
	c4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	c5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 2))))
	if c5 != 65535 {
		goto bd
	}
	d6 = c4 + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(S+2)), 0, 2))) = h(d6)
	*B(p.Add(a, base.MemoryEA(m, v(u(D+aB)), 0, 1))) = b(bt)
	aC = aB + -1
be:
	c6 = 2
	c7 = bt + 1
	if c3+-1 != c7 {
		S = S + c6
		aB = aC
		bt = c7
		bu = bu + c6
		goto bc
	}
	c8 = 1
	d8 = i(j(f) + j(c8))
	*H(p.Add(a, base.MemoryEA(m, v(u(n+aA<<(uint(c8)%32))), 0, 2))) = h(d8)
	if aC == C {
		goto bf
	}
	c9 = 0
	bv = c9
	V = c9
bg:
	da = 1
	db = i(*T(p.Add(a, base.MemoryEA(m, v(u(l14+V<<(uint(da)%32))), 0, 2))))
	if db < da {
		df = bv
		goto bh
	}
	bw = bv
	dc = 0
bi:
	*B(p.Add(a, base.MemoryEA(m, v(u(D+bw)), 0, 1))) = b(V)
	dd = bw
bj:
	aD = (dd + bs) & C
	if u(aC) < u(aD) {
		dd = aD
		goto bj
	}
	de = dc + 1
	if de != db {
		bw = aD
		dc = de
		goto bi
	}
	df = aD
bh:
	if base.B2i32(V == c) == 0 {
		bv = df
		V = V + 1
		goto bg
	}
	goto a2
ba:
	c3 = bq
	goto bb
bd:
	d7 = c4 + c5
	*H(p.Add(a, base.MemoryEA(m, v(u(S+2)), 0, 2))) = h(d7)
	aC = aB
	goto be
bf:
	dg = 0
	aE = dg
	aF = dg
	aO = 0
bk:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(D)+j(f))+aF)), 0, 8))) = aO
	bx = i(*T(p.Add(a, base.MemoryEA(m, v(u(l14+aE<<1)), 0, 2))))
	if bx < 9 {
		goto bl
	}
	by = 8
bm:
	*J(p.Add(a, base.MemoryEA(m, v(u(n+i(j(f)+j(c<<1))+aF+by+4)), 0, 8))) = aO
	dh = by + 8
	if dh < bx {
		by = dh
		goto bm
	}
bl:
	if base.B2i32(aE == c) == 0 {
		aE = aE + 1
		aF = aF + bx
		aO = aO + 72340172838076673
		goto bk
	}
	goto a0
a4:
	dq = aA
	goto a5
a9:
	aJ = base.I32_extend16_s(bB)
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = E - aJ
	dt = d + -31 + base.I32_clz(aJ+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = dt<<16 - aJ<<(uint(dt)%32)
	bC = E + aJ
	goto k
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = dr + 65536
	bC = E
	goto k
I:
	dv = R
	goto J
}
func Fn66036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, L, N, O, e, P, Q, R, k, T, w, l, V, x, n, o i
	var y, z, q, A, W, C, X, D, Y, E, c, F, f, Z, g, aa i
	var r, ab, ac, d, ad, ae, G i
	var s, h, H, K j
	_ = aa
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t&1 == 0 {
		e = l1
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	N = Fn66024(m, l2, 1, L&-4, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
c:
	if t&2 == 0 {
		o = e
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(e) < u(P) {
		k = e
		goto e
	}
	Q = Fn66231(m, l2, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
e:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	T = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(T)
	w = k + 1
	if 128 <= v(s) {
		goto f
	}
	n = w
	K = s
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(K)
	o = n + 1
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == 0 {
		c = o
		goto h
	}
	z = o
	q = 4
	A = y
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W+q)), 0, 4)))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(12), 4)))))
	D = Fn66321(m, 3, C, X, z, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = A + -1
	if E != 0 {
		z = D
		q = q + 4
		A = E
		goto i
	}
	c = D
h:
	F = *I(p.Add(a, v(u(l0))+4))
	if F&1 == 0 {
		G = c
		goto b
	}
	f = F & -2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))))
	aa = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	r = f + 4
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *I(p.Add(a, v(u(f))+8))
	if g < 0 {
		goto l
	}
	d = g
m:
	if d <= ab-c {
		goto n
	}
	ad = Fn66232(m, l2, r, d, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return ad
	}
a:
	return 0
f:
	l = w
	h = s
o:
	V = base.I32_wrap_i64(h) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(V)
	x = l + 1
	H = j(v(h) >> 7)
	if 16383 < v(h) {
		l = x
		h = H
		goto o
	}
	n = x
	K = H
	goto g
b:
	return G
j:
	r = Z
	goto k
n:
	if d == 0 {
		goto p
	}
	base.MemoryCopy(m, c, r, d)
p:
	G = c + d
	goto b
l:
	d = ac
	goto m
}
func Fn66051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, g, r, c, s, h, t, w, x, d, y, j, z, A, B i
	var e, C, k, D, E, F, f, G, l, H, n, o, J i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b&15 == 0 {
		goto b
	}
	if b&1 == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = 1
	*I(p.Add(a, v(u(l0))+8)) = q | g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c&g == 0 {
		h = c
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c&-2)), 0, 4)))
	h = s
d:
	Fn66129(m, l0+16, r&-4, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	if b&2 == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w | 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d&1 == 0 {
		j = d
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	j = y
f:
	Fn66129(m, l0+20, x&-4, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	if b&4 == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = A | 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e&1 == 0 {
		k = e
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 0, 4)))
	k = C
h:
	Fn66129(m, l0+24, B&-4, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	if b&8 == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E | 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if f&1 == 0 {
		l = f
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f&-2)), 0, 4)))
	l = G
i:
	Fn66129(m, l0+28, F&-4, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, v(u(l1))+4))
	if n&1 == 0 {
		goto j
	}
	o = 4
	Fn66281(m, l0+o, n&-2+o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	return
a:
	return
}
func Fn66060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, L, N, O, e, P, Q, R, k, T, w, l, V, x, n, o i
	var y, z, q, A, W, C, X, D, Y, E, c, F, f, Z, g, aa i
	var r, ab, ac, d, ad, ae, G i
	var s, h, H, K j
	_ = aa
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t&1 == 0 {
		e = l1
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	N = Fn66024(m, l2, 1, L&-4, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
c:
	if t&2 == 0 {
		o = e
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(e) < u(P) {
		k = e
		goto e
	}
	Q = Fn66231(m, l2, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
e:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	T = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(T)
	w = k + 1
	if 128 <= v(s) {
		goto f
	}
	n = w
	K = s
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(K)
	o = n + 1
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == 0 {
		c = o
		goto h
	}
	z = o
	q = 4
	A = y
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W+q)), 0, 4)))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(12), 4)))))
	D = Fn66321(m, 3, C, X, z, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = A + -1
	if E != 0 {
		z = D
		q = q + 4
		A = E
		goto i
	}
	c = D
h:
	F = *I(p.Add(a, v(u(l0))+4))
	if F&1 == 0 {
		G = c
		goto b
	}
	f = F & -2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))))
	aa = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	r = f + 4
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *I(p.Add(a, v(u(f))+8))
	if g < 0 {
		goto l
	}
	d = g
m:
	if d <= ab-c {
		goto n
	}
	ad = Fn66232(m, l2, r, d, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return ad
	}
a:
	return 0
f:
	l = w
	h = s
o:
	V = base.I32_wrap_i64(h) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(V)
	x = l + 1
	H = j(v(h) >> 7)
	if 16383 < v(h) {
		l = x
		h = H
		goto o
	}
	n = x
	K = H
	goto g
b:
	return G
j:
	r = Z
	goto k
n:
	if d == 0 {
		goto p
	}
	base.MemoryCopy(m, c, r, d)
p:
	G = c + d
	goto b
l:
	d = ac
	goto m
}
func Fn66082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, L, N, O, e, P, Q, R, k, T, w, l, V, x, n, o i
	var y, z, q, A, W, C, X, D, Y, E, c, F, f, Z, g, aa i
	var r, ab, ac, d, ad, ae, G i
	var s, h, H, K j
	_ = aa
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t&1 == 0 {
		e = l1
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	N = Fn66024(m, l2, 1, L&-4, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
c:
	if t&2 == 0 {
		o = e
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(e) < u(P) {
		k = e
		goto e
	}
	Q = Fn66231(m, l2, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
e:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	T = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(T)
	w = k + 1
	if 128 <= v(s) {
		goto f
	}
	n = w
	K = s
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(K)
	o = n + 1
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == 0 {
		c = o
		goto h
	}
	z = o
	q = 4
	A = y
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W+q)), 0, 4)))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(12), 4)))))
	D = Fn66321(m, 3, C, X, z, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = A + -1
	if E != 0 {
		z = D
		q = q + 4
		A = E
		goto i
	}
	c = D
h:
	F = *I(p.Add(a, v(u(l0))+4))
	if F&1 == 0 {
		G = c
		goto b
	}
	f = F & -2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))))
	aa = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	r = f + 4
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *I(p.Add(a, v(u(f))+8))
	if g < 0 {
		goto l
	}
	d = g
m:
	if d <= ab-c {
		goto n
	}
	ad = Fn66232(m, l2, r, d, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return ad
	}
a:
	return 0
f:
	l = w
	h = s
o:
	V = base.I32_wrap_i64(h) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(V)
	x = l + 1
	H = j(v(h) >> 7)
	if 16383 < v(h) {
		l = x
		h = H
		goto o
	}
	n = x
	K = H
	goto g
b:
	return G
j:
	r = Z
	goto k
n:
	if d == 0 {
		goto p
	}
	base.MemoryCopy(m, c, r, d)
p:
	G = c + d
	goto b
l:
	d = ac
	goto m
}
func Fn66346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var k, a, d, e, f, l, b, g, h, j, c, n, o i
	_ = n
	k = m.G0
	a = k - 1312
	m.G0 = a
	if 65 <= l1 {
		goto b
	}
	j = a + 32
	c = 0
c:
	if c == 0 {
		goto d
	}
	n = Fn7885(m, j, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	m.G0 = a + 1312
	return
b:
	d = 0
	e = l1 << 2
	f = Fn7882(m, d, e, 3, 34, -1, 0)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == -1 {
		goto e
	}
	b = f
f:
	if b != 0 {
		goto g
	}
	g = 0
h:
	if b != 0 {
		goto i
	}
	h = a + 32
j:
	j = h
	c = g
	goto c
a:
	return
e:
	b = d
	goto f
g:
	g = e
	goto h
i:
	h = b
	goto j
}
func Fn66396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, f, k, g, C, d, D, E, F, G, b, H, l, J, n, o i
	var q, K, L, r, s, h, N, e, O, P, Q, R, c, S, t, T i
	var w, x, y, V, W, z i
	_, _, _, _ = H, J, S, T
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(l1) < u(l2) {
		goto d
	}
	f = A
e:
	if u(f) <= u(l1) {
		goto f
	}
	k = f - l1
	g = l1<<2 + l0 + 28
g:
	C = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+C<<2)), 0, 4)))
	D = 4
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if E == D {
		goto h
	}
	F = 4
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(F)))
	if G&-7 != 0 {
		goto a
	}
h:
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if u(b) < 6 {
		goto i
	}
	H = base.B2i32(u(b) < 187)
	if u(b) < 187 {
		goto j
	}
	l = 12
k:
	J = base.B2i32(u(b) < 67)
	if u(b) < 67 {
		goto l
	}
	n = l
m:
	if u(b) < 187 {
		goto n
	}
	o = -753664
o:
	if u(b) < 67 {
		goto p
	}
	q = o
q:
	Fn9018(m, d, i(j(b<<(uint(n)%32))+j(q)))
	a = m.M
a:
	r = k + -1
	if r != 0 {
		k = r
		g = g + 4
		goto g
	}
f:
	if u(l1) <= u(l2+-1) {
		goto r
	}
	s = l2
	h = l0 + 28
s:
	N = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+N<<2)), 0, 4)))
	O = 4
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	if P == O {
		goto t
	}
	Q = 4
	R = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(Q)))
	if R&-7 != 0 {
		goto b
	}
t:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if u(c) < 6 {
		goto u
	}
	S = base.B2i32(u(c) < 187)
	if u(c) < 187 {
		goto v
	}
	t = 12
w:
	T = base.B2i32(u(c) < 67)
	if u(c) < 67 {
		goto x
	}
	w = t
y:
	if u(c) < 187 {
		goto z
	}
	x = -753664
A:
	if u(c) < 67 {
		goto B
	}
	y = x
C:
	Fn9018(m, e, i(j(c<<(uint(w)%32))+j(y)))
	a = m.M
b:
	z = s + -1
	if z != 0 {
		s = z
		h = h + 4
		goto s
	}
r:
	return
d:
	f = l2
	goto e
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[K].(func(*base.Module, i))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto a
j:
	l = 6
	goto k
l:
	n = 3
	goto m
n:
	o = -3712
	goto o
p:
	q = -16
	goto q
c:
	return
u:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	m.T0[V].(func(*base.Module, i))(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto b
v:
	t = 6
	goto w
x:
	w = 3
	goto y
z:
	x = -3712
	goto A
B:
	y = -16
	goto C
}
func Fn66470(m *base.Module) int32 {
	a := m.M
	var g, o, q, s, t, w, f, x, r, y, z, A, C, D, e, E i
	var l, c, d, F i
	var n j
	_ = y
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992612), 4)))))
	if g&1 != 0 {
		goto b
	}
	o = 0
	q = 1
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(23992612), 4))), base.Ui32(g), base.Ui32(g|q)))
	if s&q == o {
		goto c
	}
b:
	Fn66496(m, 23992612)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 23992608, 4)))
	if f == w {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 320, 4)))
	*I(p.Add(a, k[28])) = x
d:
	r = 0
	y = 23992612
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(23992612), 4)))))
	A = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, r, i(23992612), 4))), base.Ui32(z&2)))
	if u(A) < 8 {
		goto e
	}
	Fn66506(m, 23992612, 0)
	a = m.M
e:
	if f != 0 {
		c = f
		goto f
	}
	C = Fn66482(m, 583)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = (C + 255) & -256
	Fn66460(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(308), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(312), 4))), u(l))
	base.AtomicStore32_8(m, e, i(316), l)
	c = e
f:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	*B(p.Add(a, v(u(c))+12)) = b(d)
	n = 0
	*J(p.Add(a, u(c))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(d))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = d
	*H(p.Add(a, v(u(c))+9)) = h(d)
	*B(p.Add(a, v(u(c))+11)) = b(d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(308), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(312), 4))), u(d))
	base.AtomicStore32_8(m, c, i(316), d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4))) = d
	Fn66499(m, c, 28868)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return c
	}
a:
	return 0
}
