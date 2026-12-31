package p217

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p216"
	"sync/atomic"
	p "unsafe"
)

func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, d, o, q, r, e, s, t, w, x, y, f, z, h, A i
	var B, C, j, D, k, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, V, W, X, Y, Z, aa, ab, ac, l, ad, ae, g, af i
	var c i
	_ = E
	n = m.G0
	b = n - 16
	m.G0 = b
	d = Fn5349(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531860, 265, 68516)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 268, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 16
	return c
d:
	t = Fn221(m, d, b+12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 531860, 270, 68516)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 247, f, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = f
		goto b
	}
a:
	return 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h != 3 {
		j = h
		goto f
	}
	A = Fn3259(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+12))
	j = C
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(D+j*20)), 4, 4)))
	if k == 0 {
		goto c
	}
	E = Fn3222(m, d, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2549(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+20))
	J = *I(p.Add(a, v(u(b))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+J*20)), 4, 4)))
	L = Fn5350(m, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+20))
	P = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P*20)), 4, 4)))
	Fn3229(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+20))
	T = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(S+T*20)), 4, 4))) = 0
	Fn2549(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	if 0 < W {
		goto h
	}
	c = 0
	goto b
g:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531860, 275, 68516)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 318, g, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = g
	goto b
h:
	X = *I(p.Add(a, v(u(l0))+20))
	Y = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(X+Y*20)), 0, 4)))
	Fn5659(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+20))
	ac = *I(p.Add(a, v(u(b))+12))
	l = ab + ac*20
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = l1
	*I(p.Add(a, u(l0))) = l
	c = 1
	goto b
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, x, y, k, z, c, A, B, f, g, d, l, C, n, e i
	var D, E, F, G, H, K, L, N, o, O, P, Q, h, R, S, q i
	var T, U, V, W, r, X, Y, Z, s i
	var t, aa, ab j
	w = m.G0
	b = w - 176
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = Fn167(m, l0)
	a = m.M
	k = y & 255
	if 13 < u(k) {
		c = 0
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+k<<2)), 716, 4)))
	c = z
d:
	A = Fn2817(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = f
	if c == f {
		s = f
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 560, 4)))
	if d != 0 {
		goto f
	}
	e = b
g:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = t
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = D
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ab
	E = Fn359(m, l0, b+112, 64, b+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4)))
	if l1 != K {
		goto h
	}
	h = l0 + 1320
c:
	R = *I(p.Add(a, u(g)))
	S = *I(p.Add(a, v(u(g))+560))
	q = *I(p.Add(a, v(u(b))+40))
	T = Fn3079(m, R, 1005045, S, A, b, h, q, b+112, q, l3, 128, b+44)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 530835, 310, 519891)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, 786691, r, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Fn3737(m, b+48, 64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+44))
	s = Z
e:
	m.G0 = b + 176
	return s
a:
	return 0
f:
	l = 0
	if d == l {
		n = l
		goto i
	}
	C = Fn9478(m, d)
	a = m.M
	n = C
i:
	*I(p.Add(a, v(u(b))+16)) = -1
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = 4
	*I(p.Add(a, u(b))) = 155499
	e = b + 20
	goto g
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if L == 0 {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 4)))
	if N != 0 {
		goto k
	}
j:
	h = l0 + 1256
	goto c
k:
	o = b + 48
	O = *I(p.Add(a, v(u(b))+40))
	P = Fn574(m, l0, c, l0+1512, o, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	h = o
	goto c
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, x, b, y, z, n, A, B, f, C, o, D, c, q, E i
	var r, s, F, G, J, K, L, t, w, N, O, g, j, P, Q, k i
	var R, S, T, U, V, e i
	d = l2
	l = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 636, 4)))
	if u(y) <= u(l3) {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if z != 1 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l3<<2)), 612, 4)))
	if n != 0 {
		c = n
		goto c
	}
f:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522350, 649, 388121)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 786691, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 16
	return e
c:
	q = Fn3271(m, c, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	g = 668
	j = 524304
d:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 522350, g, 388121)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, j, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l3<<2)), 612, 4)))
	if c == S {
		goto h
	}
	Fn3229(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	U = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, U, 522350, 696)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = k
	goto b
e:
	o = Fn171(m, l0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		e = l
		goto b
	}
	c = o
	goto c
a:
	return 0
g:
	r = 786691
	s = 675
	F = Fn3788(m, l1, base.I64_extend_i32_u(d), 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = s
		j = r
		goto d
	}
	J = *I(p.Add(a, v(u(b))+12))
	K = Fn3793(m, l1, J, q, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		g = s
		j = r
		goto d
	}
	if l3 != 0 {
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 914, 2))) = h(d)
	*I(p.Add(a, v(u(l0))+608)) = c
i:
	t = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+l3<<(uint(t)%32))), 628, 2))) = h(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l3<<2)), 612, 4))) = c
	w = *I(p.Add(a, v(u(l0))+636))
	if u(l3) < u(w) {
		goto j
	}
	*I(p.Add(a, v(u(l0))+636)) = w + 1
j:
	N = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, N, 522350, 690)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = t
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ab, j, ac, z, A, C, q, g, k, D, E, r, ad, F, ae, G i
	var f, H, J, af, K, L, N, b, ag, O, s, P, Q, R, S, t i
	var l, T, U, ah, ai, c, w, aj, ak, al, h, am, V, W, n, o i
	var X, Y, Z, aa, d, e, an, ao, x, ap, y i
	ab = m.G0
	j = ab - 16
	m.G0 = j
	if l0 == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ac != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2268, 4)))
	if z != 0 {
		q = z
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+4))
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 484, 4)))
	if C != 0 {
		q = C
		goto f
	}
b:
	q = 0
f:
	if q != 0 {
		goto i
	}
	y = 1
g:
	m.G0 = j + 16
	return y
i:
	g = 353
	k = 505
	D = j + 12
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(E) < 2 {
		G = 0
		goto j
	}
	r = *I(p.Add(a, u(l1)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	F = ad << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = F
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = E + -2
	*I(p.Add(a, u(l1))) = r + 2
	*I(p.Add(a, u(D))) = F | ae
	G = 1
j:
	if G == 0 {
		d = g
		e = k
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if f&1 != 0 {
		d = g
		e = k
		goto a
	}
	if f < 0 {
		d = g
		e = k
		goto a
	}
	H = *I(p.Add(a, v(u(l1))+4))
	if u(H) < u(f) {
		d = g
		e = k
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = H - f
	J = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = J + f
	if l0 == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if af != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2268, 4)))
	if K != 0 {
		b = K
		goto h
	}
	L = *I(p.Add(a, v(u(l0))+4))
	if L == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 484, 4)))
	if N != 0 {
		b = N
		goto h
	}
c:
	b = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2272, 4))) = 0
	if b != 0 {
		goto k
	}
	O = -1
l:
	s = O
	P = f
	Q = J
m:
	R = 0
	if R < s {
		goto n
	}
	S = R
o:
	t = P
	l = Q
p:
	if t == 0 {
		goto q
	}
	T = t + -2
	U = l + 2
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	c = 0
r:
	if S != c {
		goto s
	}
	t = T
	l = U
	goto p
a:
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	Fn2573(m, 523925, e, 241334)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	x = 0
	Fn863(m, l0, 50, d, x, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	y = x
	goto g
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = ag
	goto l
q:
	V = *I(p.Add(a, v(u(l1))+4))
	if V != 0 {
		goto t
	}
	d = g
	e = 541
	goto a
n:
	S = s
	goto o
s:
	w = 0
	if b == w {
		h = w
		goto e
	}
	if c < 0 {
		h = w
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aj <= c {
		h = 0
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+c<<2)), 0, 4)))
	h = al
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if am == ah<<8|ai {
		*I(p.Add(a, v(u(l0))+2272)) = h
		s = c
		P = T
		Q = U
		goto m
	}
	c = c + 1
	goto r
t:
	W = *I(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	o = V + -1
	*I(p.Add(a, v(u(l1))+4)) = o
	X = 1
	Y = W + X
	*I(p.Add(a, u(l1))) = Y
	Z = 352
	aa = 547
	if u(o) < u(n) {
		d = Z
		e = aa
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = o - n
	*I(p.Add(a, u(l1))) = Y + n
	if o == n {
		y = X
		goto g
	}
	d = Z
	e = aa
	goto a
d:
	return 0
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, k, o, g, af, D, E, F, l i
	var d, q, r, G, ag, s, ah, ai, aj, H, J, ak, al, am, t, an i
	var ao, ap, aq, ar, as, w, h, at, K, L, N, n, e, x, y, O i
	var au, z, av, aw, ax, P, Q, ay, az, aA, A, aB, R, f, aC, S i
	var aD, T, aE, aF, U, V, aG, W, X, aH, aI, C, aJ, j i
	_, _ = ag, au
	Y = m.G0
	c = Y - 64
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	j = 1
b:
	m.G0 = c + 64
	return j
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aa = Fn1280(m, l0, l4, 128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		j = 0
		goto b
	}
	ac = *I(p.Add(a, v(u(l2))+4))
	if base.B2i32(ac == 0) == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l1
	ad = Fn1302(m, l0, 9326975, c+48)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		j = base.B2i32(0 < ad)
		goto b
	}
a:
	return 0
g:
	if Z != 0 {
		goto h
	}
	k = 9359917
i:
	o = *I(p.Add(a, v(u(l2))+4))
	g = o + -1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if af&4 == 0 {
		goto j
	}
	D = *I(p.Add(a, v(u(l2))+8))
	E = 0
	if E < D {
		goto k
	}
	F = E
l:
	l = 0
	d = l
	q = l
	r = l
	G = l
m:
	if F == d {
		goto n
	}
	ag = base.B2i32(g == d)
	if g == d {
		goto o
	}
	s = G
p:
	ah = *I(p.Add(a, u(l2)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+q)), 0, 4)))
	aj = Fn1357(m, ai)
	a = m.M
	if g == d {
		goto q
	}
	H = 0
r:
	d = d + 1
	q = q + 4
	r = (s^-1)&32 + r + H
	G = s
	goto m
h:
	k = 1409390
	goto i
s:
	w = *I(p.Add(a, v(u(l2))+4))
	h = w + -1
	at = i(*B(p.Add(a, v(u(l2))+16)))
	if at&4 == 0 {
		goto t
	}
	K = *I(p.Add(a, v(u(l2))+8))
	L = 0
	if L < K {
		goto u
	}
	N = L
v:
	n = 0
	e = n
	x = n
	y = n
	O = n
w:
	if N == e {
		goto x
	}
	au = base.B2i32(h == e)
	if h == e {
		goto y
	}
	z = O
z:
	av = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+x)), 0, 4)))
	ax = Fn1357(m, aw)
	a = m.M
	if h == e {
		goto A
	}
	P = 0
B:
	e = e + 1
	x = x + 4
	y = (z^-1)&32 + y + P
	O = z
	goto w
c:
	if 32 < t {
		goto s
	}
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, u(l2)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
	*I(p.Add(a, v(u(c))+8)) = ao
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(c))) = l1
	ar = Fn1302(m, l0, 9330716, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = base.B2i32(0 < ar)
	goto b
j:
	if o != 0 {
		goto C
	}
	t = 0
	goto c
k:
	F = D
	goto l
n:
	if o != 0 {
		goto D
	}
	J = 0
E:
	t = J
	goto c
o:
	s = -1
	goto p
q:
	H = aj
	goto r
D:
	J = r
	goto E
C:
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+g<<2)), 0, 4)))
	am = Fn1357(m, al)
	a = m.M
	t = am + g<<5
	goto c
d:
	Fn3736(m, f, R, 520407, 94)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = C
	goto b
F:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aD == 45 {
		goto G
	}
	T = 9359917
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = T
	aE = Fn1302(m, l0, 1561288, c+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 1 {
		C = S
		goto d
	}
	U = 1
	V = f + U
	aG = Fn1378(m, l2, V, -1, 0, U)
	a = m.M
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if base.I32_extend8_s(W) < 0 {
		goto I
	}
	X = V
J:
	aH = Fn1600(m, l0, X, aG+i(u(W)>>7), l4+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = aH
	goto d
e:
	aB = base.I32_div_s(A+7, i(8))
	R = aB + 1
	f = Fn3730(m, R, 520407, 75)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if f != 0 {
		goto F
	}
	C = 0
	goto d
t:
	if w != 0 {
		goto K
	}
	A = 0
	goto e
u:
	N = K
	goto v
x:
	if w != 0 {
		goto L
	}
	Q = 0
M:
	A = Q
	goto e
y:
	z = -1
	goto z
A:
	P = ax
	goto B
L:
	Q = y
	goto M
K:
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+h<<2)), 0, 4)))
	aA = Fn1357(m, az)
	a = m.M
	A = aA + h<<5
	goto e
G:
	T = 1430383
	goto H
I:
	X = f
	goto J
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, l, n, B, C, D, E, F, f, o, G, g, H, J, K i
	var q, L, d, N, r, O, s, P, Q, t, R, S, T, U, V, c i
	var e, W, X, Y, Z, aa, w, ab, ac, ad, ae, af, ag, h, ah, ai i
	var x, aj, j, k, ak, y, z, al i
	A = m.G0
	b = A - 32
	m.G0 = b
	l = b + 28
	n = b + 8
	if l == 0 {
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = Fn1078(m, B)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = C
	D = *I(p.Add(a, v(u(l0))+8))
	E = Fn1077(m, D)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = E
g:
	if n == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = F
h:
	f = b + 16
	o = b + 12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if g != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = -1
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if K != 16 {
		h = 0
		goto c
	}
	q = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = Fn1148(m, q, b+28, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		h = q
		goto c
	}
	r = *I(p.Add(a, v(u(b))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = O
	s = *I(p.Add(a, u(r)))
	P = *I(p.Add(a, v(u(b))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	t = Fn4149(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t == 920 {
		goto k
	}
	if t != 28 {
		goto d
	}
	S = Fn1643(m, 0, b+24, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
l:
	if c == 0 {
		goto d
	}
	e = Fn1366(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	X = Fn1027(m, d, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 530120, 222, 1031562)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 5, 106, w, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn1360(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	j = d
	k = c
f:
	Fn1721(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = j
	z = 0
o:
	Fn1075(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = b + 32
	return z
b:
	goto j
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = H
	if o == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = J
	goto b
c:
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 530120, 235, 1031562)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 5, 104, x, x)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		j = h
		k = 0
		goto f
	}
a:
	return 0
d:
	h = d
	goto c
k:
	U = Fn1647(m, 0, b+24, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto l
p:
	af = Fn1710(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		y = d
		z = c
		goto o
	}
	j = d
	k = c
	goto f
n:
	ad = Fn1733(m, c, 0, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto p
	}
	goto e
	goto e
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, d, r, s, t, w, e, x, f, y, z, A, g, C, D i
	var b, h, E, F, j, G, H, J, c, K, L, N, k, O, P, Q i
	var R, l, S, T, U, V, n, W i
	if l0 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 529822, 521, 368871)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 786690, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -1
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if s&8 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 529822, 526, 368871)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 151, e, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return -1
	}
a:
	return 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	if l1 != 0 {
		goto g
	}
	g = 0
h:
	C = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, f, l1, l2, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if h != 0 {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 529822, 539, 368871)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 150, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return -2
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = A
	goto h
j:
	H = i(*B(p.Add(a, v(u(b))+4)))
	if H&2 == 0 {
		l = h
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = Fn3275(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 529822, 543, 368871)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 163, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
l:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 529822, 543, 368871)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 155, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
b:
	S = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return S
k:
	if l1 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
		return 1
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(P) < u(c) {
		goto l
	}
	Q = *I(p.Add(a, v(u(l0))+64))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 96, 4)))
	l = R
	goto b
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, j, k, f, l, g, n, h, o, q, r, s, t, w, x i
	var y, z, A, e i
	d = l2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	switch l1 + -4097 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	default:
	}
	if l1 == 2 {
		e = 1
		goto a
	}
b:
	e = -2
a:
	return e
c:
	*I(p.Add(a, v(u(c))+24)) = d
	return 1
r:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = A
	return 1
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn1109(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+40)) = l3
	return 1
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	return x
o:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn3734(m, s, 527149, 194)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+48)) = l3
	if l3 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = d
	return 1
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	return 1
m:
	if d < 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	return 1
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	return 1
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	return 1
j:
	h = -2
	if d != h {
		goto v
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	return o
s:
	g = -2
	if d < 1 {
		e = g
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if n == 0 {
		goto c
	}
	e = g
	goto a
g:
	f = -2
	if u(d+-4) < 4294967293 {
		e = f
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if l != 0 {
		e = f
		goto a
	}
	goto c
i:
	if 2 < u(d) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	return 1
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = d
	return 1
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	return 1
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if j == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	return 1
e:
	if d < 256 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	return 1
v:
	if u(d+-3) < 4294967294 {
		e = h
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(d)
	return 1
d:
	return 0
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	return 1
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bh, e, bi, N, C, D, E, h, k, c, O, o, P, Q, R, S i
	var T, U, q, V, W, r, X, Y, Z, aa, ab, ac, ad, ae, f, af i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, s, t, ax, bj, ay, bk, az, bl, bm, bn, bo, aA, bp, aB, bq i
	var F, G, H, K, l, n, d, aC, w, aD, aE, aF, aG, aH, aI, x i
	var aJ, aK, y, aL, aM, aN, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, z, A i
	var bb, br, bc, bs, bd, bt, bu, bv, bw, be, bx, by, bf, L, bg i
	var bz, bA j
	bh = m.G0
	e = bh - 16
	m.G0 = e
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	N = bi & 7
	if l8 != 0 {
		G = l0
		H = l1
		K = l2
		l = N
		for {
			if K == 0 {
				bg = l
				break
			}
			if l != 0 {
			} else {
				bA = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bA
				n = 8
				d = e + n
				aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				w = 4
				aD = *I(p.Add(a, u(d)))
				aE = 252645135
				aF = (i(u(aC)>>(uint(w)%32)) ^ aD) & aE
				aG = aF<<(uint(w)%32) ^ aC
				aH = 65535
				aI = aF ^ aD
				x = 16
				aJ = aG&aH ^ i(u(aI)>>(uint(x)%32))
				aK = aJ ^ aG
				y = 2
				aL = aJ<<(uint(x)%32) ^ aI
				aM = 858993459
				aN = (i(u(aK)>>(uint(y)%32)) ^ aL) & aM
				aO = aN ^ aL
				aP = aN<<(uint(y)%32) ^ aK
				aQ = 16711935
				aR = (i(u(aO)>>(uint(n)%32)) ^ aP) & aQ
				aS = aR ^ aP
				g = 1
				aT = aR<<(uint(n)%32) ^ aO
				aU = 1431655765
				aV = (i(u(aS)>>(uint(g)%32)) ^ aT) & aU
				*I(p.Add(a, u(d))) = aV ^ aT
				*I(p.Add(a, v(u(d))+4)) = aV<<(uint(g)%32) ^ aS
				Fn3607(m, d, l3, g)
				a = m.M
				Fn3607(m, d, l4, 0)
				a = m.M
				Fn3607(m, d, l5, g)
				a = m.M
				aW = *I(p.Add(a, v(u(d))+4))
				aX = *I(p.Add(a, u(d)))
				aY = (i(u(aW)>>(uint(g)%32)) ^ aX) & aU
				aZ = aY ^ aX
				a0 = aY<<(uint(g)%32) ^ aW
				a1 = (i(u(aZ)>>(uint(n)%32)) ^ a0) & aQ
				a2 = a1 ^ a0
				a3 = a1<<(uint(n)%32) ^ aZ
				a4 = (i(u(a2)>>(uint(y)%32)) ^ a3) & aM
				a5 = a4<<(uint(y)%32) ^ a2
				a6 = a4 ^ a3
				a7 = a5&aH ^ i(u(a6)>>(uint(x)%32))
				a8 = a7 ^ a5
				a9 = a7<<(uint(x)%32) ^ a6
				ba = (i(u(a8)>>(uint(w)%32)) ^ a9) & aE
				*I(p.Add(a, u(d))) = ba ^ a9
				*I(p.Add(a, v(u(d))+4)) = ba<<(uint(w)%32) ^ a8
				z = *I(p.Add(a, v(u(e))+12))
				*B(p.Add(a, v(u(l6))+4)) = b(z)
				A = *I(p.Add(a, v(u(e))+8))
				*B(p.Add(a, u(l6))) = b(A)
				bb = 24
				br = i(u(z) >> (uint(bb) % 32))
				*B(p.Add(a, v(u(l6))+7)) = b(br)
				bc = 16
				bs = i(u(z) >> (uint(bc) % 32))
				*B(p.Add(a, v(u(l6))+6)) = b(bs)
				bd = 8
				bt = i(u(z) >> (uint(bd) % 32))
				*B(p.Add(a, v(u(l6))+5)) = b(bt)
				bu = i(u(A) >> (uint(bb) % 32))
				*B(p.Add(a, v(u(l6))+3)) = b(bu)
				bv = i(u(A) >> (uint(bc) % 32))
				*B(p.Add(a, v(u(l6))+2)) = b(bv)
				bw = i(u(A) >> (uint(bd) % 32))
				*B(p.Add(a, v(u(l6))+1)) = b(bw)
			}
			be = l6 + l
			bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
			by = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
			bf = bx ^ by
			*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(bf)
			*B(p.Add(a, u(be))) = b(bf)
			L = 1
			G = G + L
			H = H + L
			K = K + -1
			l = (l + L) & 7
			continue
			break
		}
	} else {
		C = l0
		D = l1
		E = l2
		h = N
		for {
			if E == 0 {
				bg = h
				break
			}
			if h != 0 {
			} else {
				bz = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bz
				k = 8
				c = e + k
				O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				o = 4
				P = *I(p.Add(a, u(c)))
				Q = 252645135
				R = (i(u(O)>>(uint(o)%32)) ^ P) & Q
				S = R<<(uint(o)%32) ^ O
				T = 65535
				U = R ^ P
				q = 16
				V = S&T ^ i(u(U)>>(uint(q)%32))
				W = V ^ S
				r = 2
				X = V<<(uint(q)%32) ^ U
				Y = 858993459
				Z = (i(u(W)>>(uint(r)%32)) ^ X) & Y
				aa = Z ^ X
				ab = Z<<(uint(r)%32) ^ W
				ac = 16711935
				ad = (i(u(aa)>>(uint(k)%32)) ^ ab) & ac
				ae = ad ^ ab
				f = 1
				af = ad<<(uint(k)%32) ^ aa
				ag = 1431655765
				ah = (i(u(ae)>>(uint(f)%32)) ^ af) & ag
				*I(p.Add(a, u(c))) = ah ^ af
				*I(p.Add(a, v(u(c))+4)) = ah<<(uint(f)%32) ^ ae
				Fn3607(m, c, l3, f)
				a = m.M
				Fn3607(m, c, l4, 0)
				a = m.M
				Fn3607(m, c, l5, f)
				a = m.M
				ai = *I(p.Add(a, v(u(c))+4))
				aj = *I(p.Add(a, u(c)))
				ak = (i(u(ai)>>(uint(f)%32)) ^ aj) & ag
				al = ak ^ aj
				am = ak<<(uint(f)%32) ^ ai
				an = (i(u(al)>>(uint(k)%32)) ^ am) & ac
				ao = an ^ am
				ap = an<<(uint(k)%32) ^ al
				aq = (i(u(ao)>>(uint(r)%32)) ^ ap) & Y
				ar = aq<<(uint(r)%32) ^ ao
				as = aq ^ ap
				at = ar&T ^ i(u(as)>>(uint(q)%32))
				au = at ^ ar
				av = at<<(uint(q)%32) ^ as
				aw = (i(u(au)>>(uint(o)%32)) ^ av) & Q
				*I(p.Add(a, u(c))) = aw ^ av
				*I(p.Add(a, v(u(c))+4)) = aw<<(uint(o)%32) ^ au
				s = *I(p.Add(a, v(u(e))+12))
				*B(p.Add(a, v(u(l6))+4)) = b(s)
				t = *I(p.Add(a, v(u(e))+8))
				*B(p.Add(a, u(l6))) = b(t)
				ax = 24
				bj = i(u(s) >> (uint(ax) % 32))
				*B(p.Add(a, v(u(l6))+7)) = b(bj)
				ay = 16
				bk = i(u(s) >> (uint(ay) % 32))
				*B(p.Add(a, v(u(l6))+6)) = b(bk)
				az = 8
				bl = i(u(s) >> (uint(az) % 32))
				*B(p.Add(a, v(u(l6))+5)) = b(bl)
				bm = i(u(t) >> (uint(ax) % 32))
				*B(p.Add(a, v(u(l6))+3)) = b(bm)
				bn = i(u(t) >> (uint(ay) % 32))
				*B(p.Add(a, v(u(l6))+2)) = b(bn)
				bo = i(u(t) >> (uint(az) % 32))
				*B(p.Add(a, v(u(l6))+1)) = b(bo)
			}
			aA = l6 + h
			bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
			aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
			*B(p.Add(a, u(aA))) = b(aB)
			bq = bp ^ aB
			*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(bq)
			F = 1
			C = C + F
			D = D + F
			E = E + -1
			h = (h + F) & 7
			continue
			break
		}
	}
	*I(p.Add(a, u(l7))) = bg
	m.G0 = e + 16
	return
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, q, j, ar, S, C, as, e, T, r, k, h, c, s, U i
	var D, V, at, E, W, au, F, av, X, aw, ax, ay, t, az, aA, aB i
	var Y, aC, aD, G, aE, aF, Z, H, aa, aG, ab, ac, ad, ae, J, w i
	var g, l, x, aH, f, af, y, n, o, d, z, ag, K, ah, aI, L i
	var ai, aJ, N, aK, aj, aL, aM, aN, A, aO, aP, aQ, ak, aR, aS, al i
	var O, am, aT, aU, an, P, ao, aV, ap, aq, aW i
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Q
	if l4 < 1 {
		aq = Q
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 81 <= R {
		goto d
	}
	q = *I(p.Add(a, u(l0)))
	j = R - q
	if j <= l4 {
		goto e
	}
	if l4 == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+q+8, l3, l4)
f:
	ar = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = ar + l4
g:
	aq = 1
c:
	return aq
d:
	Fn3552(m, 1446022, 529890, 162)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if q != 0 {
		goto i
	}
	ab = l1
	ac = l3
	ad = l4
	ae = 0
j:
	J = ab
	w = ac
	g = ad
	l = ae
k:
	x = *I(p.Add(a, v(u(l0))+4))
	if g < x {
		goto a
	}
	if l < 0 {
		goto a
	}
	if l0 == 0 {
		goto l
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if aH&2 != 0 {
		f = 9582096
		goto m
	}
l:
	f = 9582176
m:
	af = 0
	y = x
	n = af
	o = af
n:
	d = J + o
	if y < 1 {
		goto o
	}
	z = w + n
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	K = ag << 16
	if u(y) < 3 {
		goto p
	}
	ah = 1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+ah)), 0, 1))))
	L = 2
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+L)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(ag)>>(uint(L)%32)))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aJ)
	N = 63
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+ai&N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(aK)
	aj = aI << 8
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(ai|aj)>>6)&N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 1))) = b(aL)
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(aj|K)>>12)&N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+ah)), 0, 1))) = b(aM)
q:
	y = y + -3
	n = n + 3
	o = o + 4
	goto n
i:
	S = l0 + 8
	if j == 0 {
		goto r
	}
	base.MemoryCopy(m, S+q, l3, j)
r:
	C = *I(p.Add(a, v(u(l0))+4))
	if l0 == 0 {
		goto s
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if as&2 != 0 {
		e = 9582096
		goto t
	}
s:
	e = 9582176
t:
	T = 0
	r = C
	k = T
	h = T
u:
	c = l1 + h
	if r < 1 {
		goto v
	}
	s = S + k
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	D = U << 16
	if u(r) < 3 {
		goto w
	}
	V = 1
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+V)), 0, 1))))
	E = 2
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+E)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(U)>>(uint(E)%32)))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(au)
	F = 63
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+W&F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(av)
	X = at << 8
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(W|X)>>6)&F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 1))) = b(aw)
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(X|D)>>12)&F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 1))) = b(ax)
x:
	r = r + -3
	k = k + 3
	h = h + 4
	goto u
y:
	*I(p.Add(a, u(l0))) = 0
	G = l1 + h
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if aE&1 != 0 {
		H = G
		aa = h
		goto z
	}
	aF = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aF)
	Z = 1
	H = G + Z
	aa = h + Z
z:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(aG)
	ab = H
	ac = l3 + j
	ad = l4 - j
	ae = aa
	goto j
v:
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aD)
	goto y
w:
	if C+-2 != k {
		t = D
		goto A
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+1)), 0, 1))))
	t = ay<<8 | D
A:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(t)>>18))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(az)
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(t)>>12)&63)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))) = b(aA)
	if C+-1 == k {
		Y = 61
		goto B
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(t)>>6)&63)), 0, 1))))
	Y = aB
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(Y)
	aC = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(aC)
	goto x
a:
	if -1 < l {
		goto C
	}
	ap = 0
	*I(p.Add(a, u(l2))) = ap
	return ap
D:
	al = o + l
	O = J + o
	am = *I(p.Add(a, v(u(l0))+4))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if aT&1 != 0 {
		P = O
		ao = al
		goto E
	}
	aU = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aU)
	an = 1
	P = O + an
	ao = al + an
E:
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(aV)
	J = P
	w = w + am
	g = g - am
	l = ao
	goto k
o:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aS)
	goto D
p:
	if x+-2 != n {
		A = K
		goto F
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1)), 0, 1))))
	A = aN<<8 | K
F:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(A)>>18))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aO)
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(A)>>12)&63)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(aP)
	if x+-1 == n {
		ak = 61
		goto G
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(A)>>6)&63)), 0, 1))))
	ak = aQ
G:
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(ak)
	aR = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(aR)
	goto q
C:
	if g == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+8, w, g)
b:
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, u(l2))) = l
	goto g
h:
	return 0
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, b, f, o, q, r, s, d, t, h, w, x, y, z, A, B i
	var C, D, E, F, G, e, H, g, K, L, k, N, O, P, Q, R i
	var c i
	var l, S, T j
	n = m.G0
	b = n - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = l3
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = Fn4638(m, f, b+212)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o < 1 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+212))
	if r == 6 {
		goto f
	}
	c = 2
b:
	m.G0 = b + 224
	return c
c:
	c = 0
	goto b
a:
	return 0
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if s != 0 {
		goto g
	}
	d = Fn4518(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		c = 0
		goto b
	}
	if l4 == 0 {
		goto d
	}
	h = Fn1069(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	x = Fn4136(m, 912)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn1200(m, l4, x, 16, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	Fn1071(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn1071(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
e:
	Fn1071(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
g:
	e = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = 128
	*I(p.Add(a, v(u(e))+8)) = b + 80
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 459334
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = l
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = H
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = S
	T = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = T
	g = 0
	K = Fn3362(m, f, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		c = g
		goto b
	}
	k = *I(p.Add(a, v(u(b))+48))
	if k == 0 {
		c = g
		goto b
	}
	if l3 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = b + 80
	N = Fn1197(m, b+220, b+12, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = g
		goto b
	}
h:
	if l4 == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+12)) = b + 80
	P = Fn1197(m, b+216, b+12, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = g
		goto b
	}
i:
	c = 3
	goto b
d:
	D = Fn4136(m, 912)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn1200(m, l3, D, 16, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	c = 3
	goto b
}
func Fn4608(m *base.Module, l0 int32) int32 {
	var r, b, k, c, s, l, t, a, d, w, x, y, e, f, z, A j
	var F j
	var n, o, g, G, B, h, H, C, D, q, E i
	_, _ = G, H
	if l0 != 2048 {
		if l0 == 15360 {
			return 256
		}
		if l0 == 4096 {
			return 152
		}
		if l0 == 6144 {
			return 176
		}
		if l0 == 7680 {
			return 192
		}
		if l0 == 8192 {
			return 200
		}
		if l0 != 3072 {
			if l0 <= 687736 {
				if 8 <= l0 {
					r = base.I64_extend_i32_u(l0) * 181704
					n = 0
					b = r
					for {
						if 524287 < v(b) {
							n = n + 262144
							b = j(v(b) >> 1)
							continue
						}
						break
						break
					}
					o = n
					k = b
					g = 131072
					for {
						if g == 0 {
							break
						}
						c = k * k
						G = base.B2i32(137438953471 < v(c))
						if 137438953471 < v(c) {
							B = g
						} else {
							B = 0
						}
						if 137438953471 < v(c) {
							s = 19
						} else {
							s = 18
						}
						o = B + o
						k = j(v(c) >> (uint(s) % 64))
						g = i(u(g) >> 1)
						continue
						break
					}
					l = 18
					t = base.I64_div_u_s(base.I64_extend_i32_u(o)<<(uint(l)%64), j(378193))
					h = 63
					a = j(v(j(v(t*r)>>(uint(l)%64))*t) >> (uint(l) % 64))
					d = 0
					for {
						if h < 0 {
							break
						}
						w = 1
						x = d << (uint(w) % 64)
						y = x | w
						e = base.I64_extend_i32_u(h)
						f = d * y * 6
						H = base.B2i32(v(f) < v(j(v(a)>>(uint(e)%64))))
						if v(f) < v(j(v(a)>>(uint(e)%64))) {
							z = y
						} else {
							z = x
						}
						if v(f) < v(j(v(a)>>(uint(e)%64))) {
							A = (f ^ -1) << (uint(e) % 64)
						} else {
							A = 0
						}
						h = h + -3
						a = A + a
						d = z
						continue
						break
					}
					F = base.I64_div_u_s(j(v(d*2064801792)>>18)+-1229455, j(181704))
					C = (base.I32_wrap_i64(F) + 4) & 65528
					if u(l0) < 15361 {
						D = 256
					} else {
						D = 1200
					}
					if u(l0) < 7681 {
						q = 192
					} else {
						q = D
					}
					if u(C) < u(q) {
						E = C
					} else {
						E = q
					}
					return E
				}
				return 0
			}
			return 1200
		}
		return 128
	}
	return 112
}
func Fn5692(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, R, S, T, U, V, W, X, Y, Z, B, b, c, d, e i
	var f, g, h, j, l, n, C, D, E, F, G, H, J, K, L, N i
	var O, o, q, r, s, t, w, x, y, z, A i
	_ = P
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17639696, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17639700, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17639704, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17639708, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17639712, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17639716, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17639720, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17639724, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17639728, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17639732, 4)))
	B = l0
	b = Q
	c = R
	d = S
	e = T
	f = U
	g = V
	h = W
	j = X
	l = Y
	n = Z
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	switch C + -40 {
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
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	default:
	}
	if C != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	return 1
a:
	B = B + 8
	b = o
	c = q
	d = r
	e = s
	f = t
	g = w
	h = x
	j = y
	l = z
	n = A
	goto b
i:
	if n != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[2])) = O
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = O
	goto a
h:
	if l != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[3])) = N
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = N
	A = n
	goto a
g:
	if j != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[4])) = L
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = L
	z = l
	A = n
	goto a
l:
	if h != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[5])) = K
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = K
	y = j
	z = l
	A = n
	goto a
j:
	if g != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[6])) = J
	o = b
	q = c
	r = d
	s = e
	t = f
	w = J
	x = h
	y = j
	z = l
	A = n
	goto a
k:
	if f != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[7])) = H
	o = b
	q = c
	r = d
	s = e
	t = H
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
f:
	if e != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[8])) = G
	o = b
	q = c
	r = d
	s = G
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
e:
	if d != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[9])) = F
	o = b
	q = c
	r = F
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
d:
	if c != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[1])) = E
	o = b
	q = E
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
c:
	if b != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[0])) = D
	o = D
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
}
func Fn6954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, e, h, z, j, A, C, k, D, E, l, F, n, o, G i
	var H, f, J, q, K, L, r, N, O, s, P, Q, g, R, S, t i
	var T, w, U, V, x, W, c i
	y = m.G0
	d = y - 16
	m.G0 = d
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		goto e
	}
	j = 0
f:
	if l1 == 0 {
		c = e
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if A == 0 {
		c = e
		goto c
	}
	C = Fn3819(m, l1, 66308)
	a = m.M
	if C == 0 {
		goto d
	}
	k = l0 + 4
	D = Fn5717(m, k, l1, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l != 0 {
		goto g
	}
	o = 0
h:
	if o == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 528833, 238, 132573)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 183, f, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = f
c:
	m.G0 = d + 16
	return c
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = z
	goto f
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(w)
	c = 1
	goto c
b:
	c = 0
	goto c
d:
	q = Fn3819(m, l1, 30181)
	a = m.M
	if q == 0 {
		goto j
	}
	K = Fn6956(m, l0+16, l0+20, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
j:
	r = Fn3819(m, l1, 333515)
	a = m.M
	if r == 0 {
		goto k
	}
	N = Fn6956(m, l0+24, l0+28, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
k:
	s = Fn3819(m, l1, 455607)
	a = m.M
	if s == 0 {
		goto l
	}
	P = Fn6956(m, l0+36, l0+40, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
l:
	g = Fn3819(m, l1, 392301)
	a = m.M
	if g == 0 {
		c = e
		goto c
	}
	R = Fn3876(m, g, d+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if t == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if T != 1 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if 249 < u((w+-71)&255) {
		goto i
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 528833, 278, 132573)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 138, x, x)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return 0
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = 1
	o = i(u(F)>>(uint(n)%32)) & n
	goto h
}
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, j, F, w, U, b, V, G, f, x, k, H, W, l, y, n i
	var J, X, o, z, q, K, Y, r, L, N, O, Z, P, aa, ab, ac i
	var ad, g, h, A, Q, ae, B, R, af, C, D, ag, ah, ai, aj, ak i
	var al, e, S, T, am, an, ao, s, c, d, ap, E i
	t = 0
	if l0 == t {
		E = t
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j == 0 {
		E = t
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = *I(p.Add(a, v(u(l0))+16))
	if w != 0 {
		goto i
	}
	e = 0
c:
	S = 1
	if l3 == 0 {
		c = S
		d = e
		goto b
	}
	if F == 0 {
		c = S
		d = e
		goto b
	}
	T = Fn2043(m, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if T < 1 {
		s = e
		goto d
	}
	an = Fn3816(m, l1, l2, 43428, F, i(u(T+7)>>3))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = 1
		d = e
		goto b
	}
	s = e
d:
	c = 0
	d = s
b:
	Fn1420(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = c
e:
	return E
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = Fn1416(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b == 0 {
		G = 0
		c = G
		d = G
		goto b
	}
	f = 0
	if l1 != 0 {
		L = f
		N = f
		O = f
		goto j
	}
	x = 0
	if l2 == x {
		l = x
		goto f
	}
	k = l2
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if H == 0 {
		l = x
		goto f
	}
	W = Fn9471(m, 532576, H)
	a = m.M
	if W != 0 {
		goto l
	}
	l = k
f:
	y = 0
	if l2 == y {
		o = y
		goto g
	}
	n = l2
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if J == 0 {
		o = y
		goto g
	}
	X = Fn9471(m, 34203, J)
	a = m.M
	if X != 0 {
		goto n
	}
	o = n
g:
	z = 0
	if l2 == z {
		r = z
		goto h
	}
	q = l2
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if K == 0 {
		r = z
		goto h
	}
	Y = Fn9471(m, 23243, K)
	a = m.M
	if Y != 0 {
		goto p
	}
	r = q
h:
	if l == 0 {
		g = r
		h = o
		goto q
	}
	L = r
	N = o
	O = l
j:
	Z = *I(p.Add(a, v(u(l0))+28))
	P = Fn2093(m, j, w, Z, l4, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if P == 0 {
		c = f
		d = b
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ac = Fn3815(m, l1, O, 532576, ab, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		c = f
		d = b
		goto b
	}
	g = L
	h = N
q:
	if h|g == 0 {
		e = b
		goto c
	}
	A = 0
	if h == A {
		B = A
		goto r
	}
	Q = Fn1423(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if Q == 0 {
		s = b
		goto d
	}
	B = Q
r:
	if g == 0 {
		C = A
		goto s
	}
	R = Fn1423(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if R == 0 {
		s = b
		goto d
	}
	C = R
s:
	D = 0
	ag = Fn2068(m, j, w, B, C, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = D
		d = b
		goto b
	}
	if h == 0 {
		goto t
	}
	ai = Fn3817(m, l1, h, 34203, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		c = D
		d = b
		goto b
	}
t:
	if g == 0 {
		e = b
		goto c
	}
	ak = Fn3817(m, l1, g, 23243, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		c = D
		d = b
		goto b
	}
	e = b
	goto c
a:
	return 0
l:
	k = k + 20
	goto k
n:
	n = n + 20
	goto m
p:
	q = q + 20
	goto o
}
func Fn7173(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, d, o, q, r, e, s, t, c, w, x, y, f, z i
	var g, h, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, j, ae, af i
	if l0 == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	d = Fn2254(m, k, l, 0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 522553, 719, 295901)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 524304, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = 0
g:
	return j
b:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	af = ae | 1
	*B(p.Add(a, v(u(d))+8)) = b(af)
	return d
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if t&3 == 0 {
		j = d
		goto g
	}
	c = Fn2258(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522553, 728, 295901)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 524304, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	Fn2255(m, d)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto d
	}
a:
	return 0
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+8))
	if A&-2 == 2 {
		goto c
	}
	C = Fn7034(m, d, c, g, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
i:
	J = *I(p.Add(a, v(u(l0))+8))
	switch J {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		goto b
	}
e:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	G = Fn4478(m, E, c, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 1 {
		goto c
	}
	goto i
l:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = Fn2190(m, Z, d+9, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	goto c
m:
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn2253(m, V, d+9, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto c
	}
	goto b
k:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	R = Q & 252
	*B(p.Add(a, u(c))) = b(R)
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	T = S | 128
	*B(p.Add(a, v(u(c))+55)) = b(T)
	Fn2245(m, d+9, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	L = K & 248
	*B(p.Add(a, u(c))) = b(L)
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	O = N&63 | 64
	*B(p.Add(a, v(u(c))+31)) = b(O)
	Fn2193(m, d+9, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var V u
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, f, t, d, w, ad, x, y, z i
	var c, A, ae, B, af, C, g, D, E, F, ag, ah, ai, G, aj, h i
	var H, K, L, k, ak, N, O, al, am, l, n, P, an, ao, ap, Q i
	var aq, R, S, T, o, q, r, ar, as, at, s i
	var e j
	_, _ = ao, at
	W = m.G0
	b = W - 288
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 284, 288))) = l2
	e = 0
	*J(p.Add(a, base.MemoryEA32(m, u(b+272), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(b+264), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(b+256), 0, 8))) = e
	*J(p.Add(a, v(u(b))+248)) = e
	*J(p.Add(a, v(u(b))+240)) = e
	*I(p.Add(a, v(u(b))+280)) = l2
	X = Fn9431(m, 0, l1, b+280, b+80, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto d
	}
	s = -1
b:
	m.G0 = b + 288
	return s
d:
	Z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 72, 76)))
	if 0 <= Z {
		goto e
	}
	E = 1
f:
	F = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, v(u(l0))+68))
	if 0 < ag {
		goto g
	}
	*I(p.Add(a, u(l0))) = F & -33
g:
	ah = *I(p.Add(a, v(u(l0))+44))
	if ah != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+44)) = 80
	*I(p.Add(a, v(u(l0))+24)) = 0
	*J(p.Add(a, v(u(l0))+16)) = 0
	ai = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = b
	h = ai
i:
	H = -1
	K = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = K + H | K
	L = *I(p.Add(a, u(l0)))
	if L&8 == 0 {
		goto j
	}
	*I(p.Add(a, u(l0))) = L | 32
	N = -1
k:
	if N != 0 {
		l = H
		n = h
		goto l
	}
	O = h
m:
	al = Fn9431(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = al
	n = O
l:
	if n == 0 {
		S = l
		goto n
	}
	P = 0
	an = *I(p.Add(a, v(u(l0))+32))
	ao = m.T0[an].(func(*base.Module, i, i, i) i)(m, l0, P, P)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+44)) = Q
	*I(p.Add(a, v(u(l0))+40)) = n
	*I(p.Add(a, v(u(l0))+24)) = Q
	aq = *I(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, v(u(l0))+16)) = 0
	if aq != 0 {
		goto o
	}
	R = -1
p:
	S = R
n:
	T = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = T | F&32
	if T&32 != 0 {
		goto q
	}
	o = S
r:
	if E != 0 {
		s = o
		goto b
	}
	q = l0 + 72
s:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	ar = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(r), base.Ui32(ar)))
	if r != as {
		goto s
	}
	if r&1073741824 == 0 {
		goto t
	}
	at = Fn9368(m, q, 1)
	a = m.M
t:
	s = o
	goto b
a:
	return 0
e:
	aa = *I(p.Add(a, v(u(l0))+72))
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA32(m, u(ab+376), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA32(m, u(ac), 20, 24)))
	if aa&-1073741825 != f {
		goto u
	}
	D = 0
v:
	E = base.B2i32(D == 0)
	goto f
u:
	t = 1
	d = l0 + 72
	w = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(w), base.Ui32(f)))
	if ad == w {
		g = t
		goto c
	}
	x = 0
	y = f | 1073741824
	z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(x), base.Ui32(y)))
	if z == x {
		g = t
		goto c
	}
	c = z
w:
	if c&1073741824 == 0 {
		goto x
	}
	B = c
y:
	Fn9503(m, d, 0, B, 1)
	a = m.M
z:
	af = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(af), base.Ui32(y)))
	if C != 0 {
		c = C
		goto w
	}
	g = 1
c:
	D = g
	goto v
x:
	A = c | 1073741824
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(A)))
	if ae != c {
		goto z
	}
	B = A
	goto y
h:
	G = 0
	aj = *I(p.Add(a, v(u(l0))+16))
	if aj != 0 {
		O = G
		goto m
	}
	h = G
	goto i
j:
	*J(p.Add(a, v(u(l0))+4)) = 0
	k = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+24)) = k
	*I(p.Add(a, v(u(l0))+20)) = k
	ak = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+16)) = k + ak
	N = 0
	goto k
o:
	R = l
	goto p
q:
	o = -1
	goto r
}
func Fn10772(m *base.Module, l0 int32) int64 {
	a := m.M
	var z, c, A, C, q, E, F, r, G, H, J, K, L, s, N, O i
	var f, g, e, t, h, P, w, Q, x, y, R, S, T, U, V i
	var l d
	var n, W, o j
	z = m.G0
	c = z - 896
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_le(l, d(-9.223372036854776e+18)) == 0 {
		goto e
	}
	n = j(-9223372036854775807 - 1)
f:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))) = b(C)
	q = 342
	*I(p.Add(a, v(u(c))+536)) = q
	*I(p.Add(a, v(u(c))+532)) = 15078284
	*I(p.Add(a, v(u(c))+528)) = q
	*I(p.Add(a, v(u(c))+524)) = c + 544
	E = Fn10773(m, l0, c+524, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, v(u(c))+528))
	H = *I(p.Add(a, v(u(c))+532))
	J = Fn25226(m, c+8, 512, r, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+520)) = J
	L = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1756, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	f = 1292
	g = 0
	e = -40
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	if f < h {
		goto b
	}
	if t+h <= f {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	w = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+(f-h)<<(uint(w)%32)+g<<(uint(w)%32))), 0, 4)))
	y = Q
h:
	*I(p.Add(a, u(c))) = 830398
	*I(p.Add(a, v(u(c))+4)) = c + 8
	Fn25222(m, s, 1, 1292, y, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(c))+540)))
	if V != 1 {
		o = n
		goto c
	}
	Fn9058(m, r)
	a = m.M
	o = n
c:
	m.G0 = c + 896
	return o
i:
	o = base.I64_trunc_sat_f64_s(base.F64_nearest(l))
	goto c
e:
	if base.F64_ge(l, d(9.223372036854775e+18)) == 0 {
		goto i
	}
	n = 9223372036854775807
	goto f
a:
	S = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))))
	if T != 1 {
		goto j
	}
	U = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, U)
	a = m.M
j:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return 0
d:
	y = 433701
	goto h
b:
	x = e + 4
	if x != 0 {
		g = t + g
		e = x
		goto g
	}
	goto d
	goto d
}
func Fn11532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, e, r, s, t, w, x, y, g, z, A, C, D, E i
	var d, F, G, H, J, K, h, f, L, N, O, P, Q, k, R, S i
	var l, T, n i
	var U j
	o = m.G0
	c = o - 64
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if r&254 == 6 {
		goto b
	}
	s = *I(p.Add(a, u(e)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 2 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 672, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 113 {
		goto b
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 925019
	Fn52178(m, 3998, 0, c+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	n = 1
g:
	m.G0 = c + 64
	return n
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	F = Fn9471(m, d, 1080800)
	a = m.M
	if F == 0 {
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if G != 0 {
		goto h
	}
	H = Fn9471(m, d, 1002733)
	a = m.M
	if H == 0 {
		goto c
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	Fn52178(m, 1298, 0, c+16)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto f
	}
a:
	return 0
c:
	K = Fn9478(m, d)
	a = m.M
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(h)
	*I(p.Add(a, v(u(c))+56)) = h
	*I(p.Add(a, v(u(c))+52)) = 16044116
	*I(p.Add(a, v(u(c))+48)) = K
	*I(p.Add(a, v(u(c))+44)) = d
	f = Fn28376(m, l1, c+44)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+160)) = f
	if f != 0 {
		goto i
	}
	N = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, u(c))) = N
	Fn52178(m, 1298, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
i:
	S = i(*B(p.Add(a, v(u(c))+60)))
	if S != 1 {
		goto j
	}
	l = 0
	*I(p.Add(a, v(u(c))+56)) = l
	*B(p.Add(a, v(u(c))+60)) = b(l)
	T = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, T)
	a = m.M
j:
	n = base.B2i32(f == 0)
	goto g
d:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if Q != 1 {
		goto k
	}
	k = 0
	*I(p.Add(a, v(u(c))+56)) = k
	*B(p.Add(a, v(u(c))+60)) = b(k)
	R = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, R)
	a = m.M
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, s, t, w, x, y, d, z, g, e, A, l, C, D i
	var h, E, F, n, G, H, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, aa i
	var ab, o, q j
	r = m.G0
	c = r - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f == 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	w = s & (t ^ -1)
	*B(p.Add(a, u(f))) = b(w)
b:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(d)
	*I(p.Add(a, v(u(c))+84)) = d
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = -2
	z = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 4528, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if e == 0 {
		h = d
		goto d
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6326, 1))) = b(A)
	l = *I(p.Add(a, v(u(g))+v(k[12])))
	C = *I(p.Add(a, base.MemoryEA(m, v(u((6-e)<<3)), 14720976, 4)))
	D = base.I32_rem_s(l, C)
	h = l - D
d:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 732, 4)))
	n = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	m.T0[K].(func(*base.Module, i, i, j))(m, n, c, ab)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+88)) = b(e)
	N = *I(p.Add(a, v(u(c))+12))
	O = *I(p.Add(a, v(u(c))+16))
	P = *I(p.Add(a, v(u(c))+20))
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+24)) = h
	o = base.I64_extend_i32_u(P|(O<<6|N<<12))<<24 | base.I64_extend_i32_u(S|(R+Q*13)<<5)<<41 + base.I64_extend_i32_u(h)
	T = i(*B(p.Add(a, v(u(c))+28)))
	if T != 0 {
		goto e
	}
	q = o
f:
	*J(p.Add(a, v(u(c))+40)) = q
	U = Fn65686(m, c, c+48, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = U
	W = i(*B(p.Add(a, v(u(l0))+104)))
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, l1, c, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = c + 96
	return Z
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if x != 1 {
		goto b
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(y)
	goto b
a:
	return 0
e:
	q = 0 - o
	goto f
}
func Fn12071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, q, h, c, r, k, e, s, t, g, w, x, y, z i
	var A, C, D, E, F, d, G, l, f, H, K, L, N, O, P, Q i
	var R, T, U, V i
	var W, X, Y j
	_, _ = w, L
	n = m.G0
	b = n - 16
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	q = i(*B(p.Add(a, v(u(l0))+104)))
	h = *I(p.Add(a, v(u(l0))+80))
	c = Fn9646(m, b+4, 285975)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 16
	e = Fn52206(m, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9823668
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.I64_extend_i32_u(h - base.B2i32(q&255 != g) - base.B2i32(h != g)&(o^1))
c:
	w = Fn28845(m, l1, c, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
e:
	d = Fn9646(m, b+4, 420448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 16
	f = Fn52206(m, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9823668
	X = j(*B(p.Add(a, v(u(l0))+104)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = X
	*I(p.Add(a, v(u(f))+4)) = 0
g:
	L = Fn28845(m, l1, d, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto i
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
i:
	m.G0 = b + 16
	return
a:
	return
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
d:
	y = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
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
h:
	O = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto k
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn12101(m *base.Module, l0 int32) int64 {
	a := m.M
	var D, l, E, F, G, H, n, J, K, L, N, O, o, P, Q, R i
	var S, T, U, V, q, r, W, s, t, X, Y, f, Z, h, w, aa i
	var ab i
	var c, d, k, x, y, z, A, C, e, g j
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4)))
	c = m.T0[F].(func(*base.Module, i) j)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = m.G1
	n = H + 384
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L != 3 {
		goto e
	}
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
b:
	g = 0
c:
	return g
a:
	return 0
e:
	O = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	d = m.T0[Q].(func(*base.Module, i) j)(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(n)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8964, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 72, 4)))
	if U == 3 {
		V = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(V)
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	if W != 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		g = 0
		goto c
	}
	if d != 0 {
		goto g
	}
	Fn12026(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
f:
	ab = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	goto b
g:
	k = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 107, 1))))
	f = base.B2i32(c < k) & (Y ^ 1)
	if f != 0 {
		goto h
	}
	x = c
i:
	if c != j(-9223372036854775807-1) {
		goto j
	}
	y = c
k:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 107, 1))))
	if Z != 0 {
		goto l
	}
	z = 0 - d
m:
	if v(d) < 9223372036854775809 {
		goto n
	}
	A = z
o:
	C = base.I64_rem_u_s(y, A)
	if f != 0 {
		goto p
	}
	e = C
q:
	h = i(*B(p.Add(a, v(u(l0))+107)))
	if f != 1 {
		goto d
	}
	if -1 < e {
		goto d
	}
	if h&1 != 0 {
		goto r
	}
d:
	if -1 < e {
		g = e
		goto c
	}
	if (f|h)&1 != 0 {
		g = e
		goto c
	}
r:
	if h&1 != 0 {
		goto s
	}
	w = 774777
t:
	Fn13471(m, l0, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
h:
	x = k - c
	goto i
j:
	y = x
	goto k
l:
	z = d
	goto m
n:
	A = d
	goto o
p:
	e = k - C
	goto q
s:
	w = 984066
	goto t
}
func Fn12283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, t, w, x, y, z, f, A, C, E, F, G, H, g, K i
	var L, N, O, P, h, Q, R, S, T, U, V, k, W, l, X, Y i
	var Z, aa, ab, n, ac, ad, ae, af, o, ag, ah, ai, aj, ak, q, al i
	var am, an, ao, r i
	var ap, aq, s d
	var ar, as j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = l1 & base.B2i32(c != 0)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch t {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 4:
		goto e
	}
f:
	return 0
e:
	if e == 0 {
		goto g
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 72, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, c, l0+188)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = ai
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = r
	goto f
b:
	if e == 0 {
		goto i
	}
	l = l0 + 168
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 76, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, c, l, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = o
	return 0
d:
	if e == 0 {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	ar = m.T0[G].(func(*base.Module, i) j)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = ar
	g = *I(p.Add(a, v(u(l0))+112))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
l:
	W = k & 1
	*B(p.Add(a, v(u(l0))+107)) = b(W)
	return 0
c:
	if e == 0 {
		goto m
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	ap = m.T0[x].(func(*base.Module, i) d)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = ap
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = s
	return 0
m:
	z = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 128, 4)))
	aq = m.T0[C].(func(*base.Module, i) d)(m, f)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		s = aq
		goto n
	}
a:
	return 0
k:
	P = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 132, 4)))
	as = m.T0[R].(func(*base.Module, i) j)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = as
	T = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 107, 1))))
	k = V
	goto l
i:
	ab = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 144, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, n, l0+168)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = ae
	goto j
g:
	ak = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 152, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, q, l0+188)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = an
	goto h
}
func Fn12392(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, s, c, t, h, w, x, d, y, z, A, C, D, l, E, F i
	var G, n, H, K, L, N, O, P, Q, o, R, S, T, U, V, W i
	var e, X, Y, Z, aa, q, ab, ac, r, ad i
	var ae, f j
	_, _, _ = A, G, U
	g = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(g)
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	d = m.T0[x].(func(*base.Module, i, i) i)(m, h, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	z = 1
	*B(p.Add(a, v(u(l0))+106)) = b(z)
e:
	f = 0
b:
	ac = i(*B(p.Add(a, v(u(c))+28)))
	if ac != 1 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	ad = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ad)
	a = m.M
f:
	m.G0 = c + 32
	return f
c:
	f = base.I64_extend_i32_u(X ^ 1)
	goto b
a:
	Z = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aa != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	ab = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ab)
	a = m.M
g:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return 0
h:
	G = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	H = *I(p.Add(a, k[13]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, n, H, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
	f = 1
	goto b
d:
	A = Fn11009(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	E = Fn12385(m, l, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	goto e
i:
	Q = *I(p.Add(a, k[14]))
	if Q != 2 {
		goto j
	}
	o = *I(p.Add(a, k[15]))
	R = *I(p.Add(a, u(d)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, o, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	W = *I(p.Add(a, u(d)))
	e = 0
	X = Fn15060(m, l, 67108864, W, e, e, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var x, b, y, z, A, B, d, C, D, E, F, G, H, J, h, K i
	var L, e, f, c, l, g, N, n, O, o, q, P, r, s, Q, R i
	var t, S, T i
	var w j
	_ = S
	x = m.G0
	b = x - 544
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 4))) = l2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	w = m.T0[z].(func(*base.Module, i, i, i, i) j)(m, l0, l1, b+536, b+540)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if 0 < B {
		goto f
	}
	d = *I(p.Add(a, v(u(b))+536))
	if l2 == d {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+108))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l0, d, l2, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d+E == l2 {
		goto b
	}
f:
	G = Fn25226(m, b+20, 512, l1, l2-l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+532)) = G
	J = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1756, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	e = 1292
	f = 0
	c = -40
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	if e < g {
		goto c
	}
	if l+g <= e {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	n = 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+(e-g)<<(uint(n)%32)+f<<(uint(n)%32))), 0, 4)))
	q = O
h:
	*I(p.Add(a, u(b))) = 830398
	*I(p.Add(a, v(u(b))+4)) = b + 20
	Fn25222(m, h, 1, 1292, q, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, v(u(b))+540))
	if l3 != 1 {
		goto d
	}
	if -1 < r {
		goto d
	}
	s = 82296
i:
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	t = 0
	S = Fn24115(m, R, 1105, t, 1, s, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	m.G0 = b + 544
	return w
a:
	return 0
j:
	q = 433701
	goto h
c:
	o = c + 4
	if o != 0 {
		f = l + f
		c = o
		goto g
	}
	goto j
d:
	if -1 < w {
		goto e
	}
	if r|l3 != 0 {
		goto e
	}
	s = 82367
	goto i
}
func Fn13151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, h, f, C, c, o, q, r, k, g, d, s, t, w, D i
	var E, F, G, l, e i
	var H, x, K, y, z, n, L, N, A j
	_ = F
	B = m.G0
	b = B - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if h == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if C != l1 {
		goto d
	}
	if l1 != f {
		c = f
		goto b
	}
	*I(p.Add(a, v(u(l0))+148)) = 0
	*I(p.Add(a, v(u(l0))+128)) = l1 + 256
a:
	m.G0 = b + 32
	return
b:
	if c == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(h))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r != c {
		goto e
	}
	w = o + 524
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	*I(p.Add(a, v(u(b))+16)) = c
	z = 4294967676
	*J(p.Add(a, v(u(b))+8)) = z
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 300, 4)))
	*J(p.Add(a, u(b))) = z
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, l0, b, 6, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	n = *J(p.Add(a, v(u(b))+24))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	if e == 0 {
		goto h
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, v(u(e))+136)) = L | n
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8)))
	*J(p.Add(a, v(u(e))+144)) = N | n
	goto a
d:
	if l2 != f {
		c = f
		goto b
	}
	*I(p.Add(a, v(u(l0))+148)) = l1
	c = l1
	goto b
e:
	k = r
	g = q
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	if d == 0 {
		goto j
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	x = 4611686018427387904
	*J(p.Add(a, v(u(d))+136)) = H | x
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8)))
	*J(p.Add(a, v(u(d))+144)) = K | x
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 524, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t != c {
		k = t
		g = s
		goto i
	}
	w = k + 524
	goto f
j:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 128, 8)))
	if y == 0 {
		goto c
	}
	*J(p.Add(a, v(u(g))+128)) = y | 4611686018427387904
	goto c
g:
	return
h:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8)))
	if A == 0 {
		goto a
	}
	*J(p.Add(a, v(u(l))+128)) = A | n
	goto a
}
func Fn13209(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, V, o, W, t, X, g, w, Y, x, Z, y, aa, ab, q, ac i
	var z, e, ad, ae, A, af, C, f, ag, ah, E, c, ai, aj, ak, r i
	var al, F, am, s, an, G, ao, K, ap, aq, L, N, ar, as, at, au i
	var av, aw, k i
	var ax, O, P, ay, Q, R, az, S, n, T, U j
	var aA d
	l = 0
	V = m.G0
	o = V - 16
	m.G0 = o
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	switch W + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3, 5:
		goto h
	default:
		k = l
	}
a:
	m.G0 = o + 16
	return k
h:
	N = Fn9798(m, 128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if N == 0 {
		k = l
		goto a
	}
	U = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = U
	as = *I(p.Add(a, v(u(l0))+24))
	at = *I(p.Add(a, v(u(l0))+28))
	au = *I(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, u(o))) = U
	av = Fn12941(m, N, o, as, at, au, 4, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	k = av
	goto a
g:
	c = Fn9798(m, 136)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if c == 0 {
		k = l
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+80))
	ak = i(*B(p.Add(a, v(u(l0))+104)))
	S = *J(p.Add(a, v(u(l0))+56))
	aA = *D(p.Add(a, v(u(l0))+192))
	r = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = n
	al = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	F = 15060140
	*I(p.Add(a, v(u(c))+44)) = F
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = F
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, u(c))) = 9948048
	am = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(am)
	*H(p.Add(a, v(u(c))+96)) = h(r)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = n
	s = 1
	*B(p.Add(a, v(u(c))+76)) = b(s)
	*J(p.Add(a, v(u(c))+68)) = n
	*B(p.Add(a, v(u(c))+64)) = b(s)
	*J(p.Add(a, v(u(c))+56)) = n
	an = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if an&4096 != 0 {
		goto i
	}
	G = 3
j:
	*I(p.Add(a, v(u(c))+52)) = G
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = T
	ao = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ao+384)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = ap
	*I(p.Add(a, v(u(K))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = aA
	*I(p.Add(a, u(c))) = 9950068
	*J(p.Add(a, v(u(c))+120)) = S
	*B(p.Add(a, v(u(c))+104)) = b(ak)
	aq = 5
	*B(p.Add(a, v(u(c))+98)) = b(aq)
	L = 1
	*B(p.Add(a, v(u(c))+64)) = b(L)
	*J(p.Add(a, v(u(c))+56)) = S
	*B(p.Add(a, v(u(c))+103)) = b(L)
	*I(p.Add(a, v(u(c))+80)) = aj
	k = c
	goto a
f:
	ab = i(*B(p.Add(a, v(u(l0))+244)))
	q = Fn9798(m, 128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 1 {
		goto k
	}
	if q == 0 {
		k = l
		goto a
	}
	O = *J(p.Add(a, v(u(l0))+192))
	z = *I(p.Add(a, v(u(l0))+80))
	e = Fn12990(m, q)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = O
	*I(p.Add(a, u(e))) = 9948728
	ad = 8
	*B(p.Add(a, v(u(e))+98)) = b(ad)
	*I(p.Add(a, v(u(e))+80)) = z
	if O < P {
		goto c
	}
	ae = i(*B(p.Add(a, v(u(e))+107)))
	if ae&1 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(e))+80)) = z + 1
c:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	A = 1
	*B(p.Add(a, v(u(e))+103)) = b(A)
	*B(p.Add(a, v(u(e))+64)) = b(A)
	*J(p.Add(a, v(u(e))+56)) = ay
	af = 1
	*B(p.Add(a, v(u(e))+107)) = b(af)
	*I(p.Add(a, u(e))) = 9928940
	k = e
	goto a
e:
	t = Fn9798(m, 120)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if t == 0 {
		k = l
		goto a
	}
	g = Fn12990(m, t)
	a = m.M
	w = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))) = b(w)
	*I(p.Add(a, u(g))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 8))) = 0
	*I(p.Add(a, v(u(g))+48)) = w
	*I(p.Add(a, v(u(g))+44)) = 15060140
	Y = 257
	*H(p.Add(a, v(u(g))+105)) = h(Y)
	*I(p.Add(a, v(u(g))+80)) = 0
	x = 1
	*B(p.Add(a, v(u(g))+103)) = b(x)
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto l
	}
	y = 3
m:
	*I(p.Add(a, v(u(g))+52)) = y
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	*J(p.Add(a, v(u(g))+56)) = ax
	aa = 1
	*B(p.Add(a, v(u(g))+64)) = b(aa)
	k = g
	goto a
b:
	return 0
l:
	y = x
	goto m
k:
	if q == 0 {
		k = l
		goto a
	}
	Q = *J(p.Add(a, v(u(l0))+192))
	C = *I(p.Add(a, v(u(l0))+80))
	f = Fn12990(m, q)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = Q
	*I(p.Add(a, u(f))) = 9948728
	ag = 8
	*B(p.Add(a, v(u(f))+98)) = b(ag)
	*I(p.Add(a, v(u(f))+80)) = C
	if Q < R {
		goto d
	}
	ah = i(*B(p.Add(a, v(u(f))+107)))
	if ah&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(f))+80)) = C + 1
d:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	E = 1
	*B(p.Add(a, v(u(f))+103)) = b(E)
	*B(p.Add(a, v(u(f))+64)) = b(E)
	*J(p.Add(a, v(u(f))+56)) = az
	k = f
	goto a
i:
	G = s
	goto j
}
func Fn13422(m *base.Module, l0 int32) int64 {
	a := m.M
	var r, c, g, s, t, w, x, y, z, h, A, k, l, C, D, E i
	var n, F, G, H, J, K, L, e, N, O, P, Q, o, R, S, T i
	var U, V, f, W, X, Y i
	var q, Z, aa, d j
	r = m.G0
	c = r - 48
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 160, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(y)
	d = 0
b:
	U = i(*B(p.Add(a, v(u(c))+40)))
	if U != 1 {
		goto c
	}
	V = i(*B(p.Add(a, v(u(c))+20)))
	if V&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
c:
	m.G0 = c + 48
	return d
g:
	Q = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if o == 0 {
		d = q
		goto b
	}
	R = *I(p.Add(a, u(c)))
	m.T0[o].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	d = q
	goto b
a:
	J = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if K != 1 {
		goto e
	}
	L = i(*B(p.Add(a, v(u(c))+20)))
	if L&1 != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i))(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
e:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
d:
	return 0
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if z != 0 {
		d = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if h != 0 {
		goto i
	}
	k = 1016608
j:
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = k
	l = 0
	q = Fn28919(m, c+16, c, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	goto g
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 140, 4)))
	k = A
	goto j
k:
	D = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if n == 0 {
		goto l
	}
	F = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14608(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, q, e, A, C, D, E, F, r, G, H, f, h, s, c i
	var K, L, t, N, O, P, Q, R, k, S, T, U, V, W, X, l i
	var Y, Z, g, aa, ab, ac, ad, ae, af, ag, w, x, y, n, z i
	var ah j
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if u(A) < u(q+e) {
		goto g
	}
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, o, q, e)
h:
	C = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+16)) = C + e
i:
	r = *I(p.Add(a, v(u(l0))+24))
	if r == 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+20))
	H = *I(p.Add(a, v(u(l0))+32))
	f = H
	h = G
	s = r << 2
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = i(*B(p.Add(a, v(u(l0))+37)))
	if K != 1 {
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 1))))
	if L != 1 {
		goto c
	}
	t = f + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if N == 0 {
		goto l
	}
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(O)
	P = i(*B(p.Add(a, v(u(c))+1689)))
	Q = P | 32
	*B(p.Add(a, v(u(c))+1689)) = b(Q)
	R = *I(p.Add(a, u(c)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 356, 4)))
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	S = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, S, i(255), k)
d:
	T = *I(p.Add(a, v(u(c))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 280, 4)))
	w = t + U
m:
	x = s + -4
	if x != 0 {
		f = w
		h = h + 4
		s = x
		goto k
	}
j:
	y = 0
	n = *I(p.Add(a, v(u(l0))+12))
	if n == y {
		z = y
		goto e
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = ah + 1
	return 0
e:
	return z
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, d, o, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	return -1
a:
	return 0
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	g = Fn14705(m, Y, Z, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	ab = *I(p.Add(a, v(u(c))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 280, 4)))
	w = l + ac
	goto m
c:
	l = f
	goto f
l:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(V)
	W = i(*B(p.Add(a, v(u(c))+1689)))
	X = W & 223
	*B(p.Add(a, v(u(c))+1689)) = b(X)
	l = t
	goto f
n:
	if g == 134 {
		goto b
	}
	if g != 120 {
		goto o
	}
	ad = i(*B(p.Add(a, v(u(l0))+36)))
	if ad != 0 {
		goto b
	}
o:
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn14609(m, ae, c, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = af
	goto e
}
func Fn14631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, J, q, r, s, K, j, t, e, d, L, N, O, P, Q, R i
	var S, k, T, U, V, W, w, x, y, X, g, z, A, C, Y, f i
	var h, c, D, Z, aa, E, F, G, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, l, al, am, an, ao, ap, aq, ar, as, at, au, n, H i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	q = J << 2 & 4
	r = l2 + q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if s == 0 {
		g = o
		z = q
		goto e
	}
	K = *I(p.Add(a, v(u(l1))+4))
	j = K
	t = s << 2
	e = 0
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1688, 1))))
	if L != 1 {
		w = e
		goto g
	}
	N = base.I32_div_s(e, i(8))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+N)), 0, 1))))
	if i(u(O)>>(uint(e&7)%32))&1 == 0 {
		goto h
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))) = b(P)
	Q = i(*B(p.Add(a, v(u(d))+1689)))
	R = Q | 32
	*B(p.Add(a, v(u(d))+1689)) = b(R)
	S = *I(p.Add(a, u(d)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 356, 4)))
	if k == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(d))+236))
	base.MemoryFill(m, T, i(255), k)
a:
	w = e + 1
g:
	x = t + -4
	if x != 0 {
		j = j + 4
		t = x
		e = w
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+60))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	g = y
	z = X << 2 & 4
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if A == 0 {
		goto i
	}
	C = *I(p.Add(a, u(g)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	f = C
	h = l2 + Y + z
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))))
	if D == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+Z)), 0, 1))))
	if aa&D == 0 {
		goto b
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if F == E {
		goto k
	}
	G = F + E
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ad = ab | ac
	*B(p.Add(a, u(G))) = b(ad)
l:
	n = h
c:
	H = f + 16
	if H != C+A<<4 {
		f = H
		h = n
		goto j
	}
i:
	return
h:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))) = b(U)
	V = i(*B(p.Add(a, v(u(d))+1689)))
	W = V & 223
	*B(p.Add(a, v(u(d))+1689)) = b(W)
	goto a
b:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1690, 1))))
	if ak != 0 {
		n = h
		goto c
	}
	l = *I(p.Add(a, v(u(c))+12))
	if l == 0 {
		goto m
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	an = al & (am ^ -1)
	*B(p.Add(a, u(l))) = b(an)
d:
	aq = *I(p.Add(a, v(u(c))+4))
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 284, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i) i)(m, c, aq, h, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto n
	}
	n = at
	goto c
k:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ae != 1 {
		goto o
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(af)
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = ai
o:
	goto l
m:
	ao = i(*B(p.Add(a, v(u(c))+16)))
	if ao != 1 {
		goto d
	}
	ap = 0
	*B(p.Add(a, v(u(c))+17)) = b(ap)
	goto d
n:
	return
}
func Fn15661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, T, e, c, g, A, o, q, C, r, s, t, k, D, E, U i
	var F, w, G, x, K, L, y, l, z, N, O, V, P, W, X, Y i
	var n, Z, Q, aa, R, ab, ac, ad, ae, af, ag, ah i
	var f, ai j
	_, _, _ = Z, ad, ag
	d = 0
	T = m.G0
	e = T - 880
	m.G0 = e
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(d)
	c = e + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4))) = d
	*I(p.Add(a, v(u(c))+864)) = d
	*I(p.Add(a, v(u(c))+860)) = 9968728
	*I(p.Add(a, v(u(c))+856)) = d
	*I(p.Add(a, v(u(c))+844)) = d
	f = 0
	*J(p.Add(a, v(u(c))+836)) = f
	*B(p.Add(a, v(u(c))+96)) = b(d)
	*I(p.Add(a, v(u(c))+92)) = d
	g = 15060140
	*I(p.Add(a, v(u(c))+88)) = g
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+68)) = g
	*J(p.Add(a, v(u(c))+60)) = f
	*B(p.Add(a, v(u(c))+56)) = b(d)
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = g
	*J(p.Add(a, v(u(c))+40)) = f
	*B(p.Add(a, v(u(c))+36)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = f
	*B(p.Add(a, v(u(c))+16)) = b(d)
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = g
	*J(p.Add(a, u(c))) = f
	Fn15629(m, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if A != 0 {
		goto e
	}
	o = 9359917
f:
	q = Fn9478(m, o)
	a = m.M
	if q == 0 {
		goto g
	}
	C = 95
	if u(q) < u(C) {
		goto h
	}
	r = C
i:
	*I(p.Add(a, v(u(c))+196)) = r
	s = o
	t = r
	k = e + 104
j:
	if t == 0 {
		goto k
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(D)
	E = 1
	if D != 0 {
		s = s + E
		t = t + -1
		k = k + E
		goto j
	}
b:
	w = *I(p.Add(a, v(u(l2))+4))
	if w == 0 {
		goto l
	}
	G = 255
	if u(w) < u(G) {
		goto m
	}
	x = G
n:
	*I(p.Add(a, v(u(c))+820)) = x
	K = *I(p.Add(a, u(l2)))
	if K != 0 {
		goto o
	}
	L = 9359917
p:
	y = x
	l = e + 568
	z = L
q:
	if y == 0 {
		goto r
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		y = y + -1
		l = l + O
		z = z + O
		goto q
	}
c:
	if l4 == 0 {
		goto s
	}
	Fn15249(m, l2, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15648(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
s:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	Z = base.B2i32(n < 0)
	if n < 0 {
		goto t
	}
	Q = l3
u:
	aa = *I(p.Add(a, v(u(l3))+4))
	if n < 0 {
		goto v
	}
	R = n
w:
	Fn15659(m, e+2, c, Q, R)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	*H(p.Add(a, u(l0))) = h(af)
	ag = Fn15630(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	m.G0 = e + 880
	return
g:
	F = 0
	*I(p.Add(a, v(u(c))+196)) = F
	*B(p.Add(a, v(u(c))+100)) = b(F)
	goto b
e:
	o = A
	goto f
h:
	r = q
	goto i
k:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(U)
	goto b
l:
	P = 0
	*I(p.Add(a, v(u(c))+820)) = P
	*B(p.Add(a, v(u(c))+564)) = b(P)
	goto c
m:
	x = w
	goto n
o:
	L = K
	goto p
r:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(V)
	goto c
a:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ad = Fn15630(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
d:
	return
t:
	Q = Y
	goto u
v:
	R = aa
	goto w
}
func Fn16082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, c, V, W, X, Y, d, y, z, Z, b, j, l, aa, A, n i
	var ab, e, ac, C, ad, D, ae, af, ag, ah, ai, f, E, F, aj, o i
	var q, r, G, H, g, ak, J, K, L, s, N, al, am, t, w, h i
	var O, x, an, P, ao, Q, R, ap, aq, T i
	_ = ac
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, c+30, V, 858882, 27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Y + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != z {
		goto i
	}
	r = d
	G = 2
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if r == H {
		goto b
	}
	g = r
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	if J < 0 {
		goto l
	}
	K = J
m:
	if K != 0 {
		s = G
		goto c
	}
	L = g + 24
	if L == H {
		goto b
	}
	g = L
	goto k
a:
	return 0
d:
	m.G0 = c + 32
	return T
b:
	T = 0
	goto d
c:
	N = 1
	if X&N == 0 {
		goto n
	}
	al = *I(p.Add(a, v(u(l1))+1756))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 52, 4)))
	t = 4058
	w = 0
	h = -40
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[10]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[11]))), 0, 4)))
	if t < x {
		goto e
	}
	if O+x <= t {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	P = 2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+(t-x)<<(uint(P)%32)+w<<(uint(P)%32))), 0, 4)))
	R = ao
p:
	*I(p.Add(a, u(c))) = s
	Fn25222(m, l1, 1, 4058, R, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if d != Z {
		goto q
	}
	o = d
	q = 1
f:
	r = o
	G = q + 1
	goto j
q:
	b = d
	j = y
	l = z
r:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
	ac = base.B2i32(e < 0)
	if e < 0 {
		goto s
	}
	C = e
t:
	switch C {
	case 0:
		f = l
		goto g
	case 1:
		goto u
	default:
	}
v:
	af = *I(p.Add(a, u(A)))
	ag = Fn7962(m, b, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		s = n
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	f = ai
g:
	E = j + 4
	if E == f {
		goto w
	}
	F = b + 24
	aj = *I(p.Add(a, v(u(l2))+4))
	if F != aj {
		b = F
		j = E
		l = f
		goto r
	}
	o = b + 24
	q = n
	goto f
w:
	o = b + 24
	q = n
	goto f
u:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e < 0 {
		goto x
	}
	D = b
y:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ae == 42 {
		f = l
		goto g
	}
	goto v
s:
	C = ab
	goto t
x:
	D = ad
	goto y
l:
	K = ak
	goto m
n:
	*I(p.Add(a, v(u(c))+16)) = s
	Fn52178(m, 4058, 0, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = N
	goto d
h:
	R = 433701
	goto p
e:
	Q = h + 4
	if Q != 0 {
		w = O + w
		h = Q
		goto o
	}
	goto h
	goto h
}
func Fn16206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
	} else {
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
		if -1 < c {
		} else {
			d = *I(p.Add(a, v(u(l1))+20))
			e = *I(p.Add(a, v(u(l1))+28))
			Fn9018(m, d, e&2147483647)
			a = m.M
		}
	}
	Fn9018(m, l1, 32)
	a = m.M
	return
}
func Fn16595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, d, D, g, E, h, F, k, l, G, H, K, n, L, N, o i
	var O, P, q, Q, R, S, T, c, r, U, V, W, X, s, t, Y i
	var w, e, Z, f, aa, ab, ac, ad, x, y, ae, af, ag, z, A i
	var ah, ai, aj j
	_ = ac
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 4)))
	g = l3 << 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+g)), 4, 4)))
	h = l2 << 3
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+h)), 0, 4)))
	if F == 0 {
		goto d
	}
	k = 0
g:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l
	G = *I(p.Add(a, v(u(l0))+456))
	H = Fn18649(m, G+l3*1120+560, l0+432, l, d+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	o = Fn14820(m, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(l5))) = ah + 1
c:
	y = k + 1
	ae = *I(p.Add(a, v(u(l0))+1044))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+g)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+h)), 0, 4)))
	if u(ag) <= u(y) {
		goto d
	}
	k = y
	goto g
e:
	m.G0 = d + 16
	return A
d:
	A = 0
	goto e
b:
	A = 1
	goto e
i:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = z
	*B(p.Add(a, v(u(c))+177)) = b(z)
	goto b
a:
	return 0
h:
	P = *I(p.Add(a, v(u(l0))+8))
	q = 1
	Q = Fn27328(m, l1, P, o, q, q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	S = i(*B(p.Add(a, v(u(l0))+5)))
	if S != 1 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	r = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 468, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, c, r, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto i
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = s
	*B(p.Add(a, v(u(c))+177)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
j:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(l5))) = ai + 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if t == 0 {
		goto c
	}
	Y = *I(p.Add(a, v(u(l4))+4))
	w = t * 56
	e = Y + 44
k:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 1))))
	if Z != 1 {
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if aa != 1 {
		goto f
	}
	ab = *I(p.Add(a, v(u(f))+8))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	ac = Fn27329(m, ab, aj)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	x = w + -56
	if x != 0 {
		w = x
		e = e + 56
		goto k
	}
	goto c
	goto c
}
func Fn17395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, A, C, D, g, e, n, h, E, F, G, o, k, q, r i
	var f, d, s, H, l, K, L, N, b, O, t, P, Q, w, R, S i
	var T, x i
	var y, U j
	z = m.G0
	c = z - 16
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))))
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 129499
	Fn52178(m, 1235, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	x = 1
e:
	m.G0 = c + 16
	return x
b:
	S = Fn12002(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = S
	goto e
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if D != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if n == 3 {
		o = 0
		goto f
	}
	h = *I(p.Add(a, v(u(e))+8))
	if g != h {
		goto g
	}
	o = 0
f:
	k = 0
	q = k
	r = o
	f = k
	d = g
	s = k
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, v(u(d))+4))
	if u(H-l) < 24 {
		goto i
	}
	*I(p.Add(a, v(u(d))+4)) = l + 24
	b = l
j:
	if b == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10836944
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = y
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = O
k:
	t = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, v(u(l0))+164)) = b
	if t == 0 {
		w = b
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t + 8
	Fn12948(m, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+164))
	w = Q
l:
	if f == 0 {
		goto m
	}
	U = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = U
	R = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = R
	*I(p.Add(a, v(u(l1))+8)) = s
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
m:
	if w != 0 {
		goto b
	}
	goto d
a:
	return 0
g:
	*I(p.Add(a, v(u(l1))+12)) = h
	E = *I(p.Add(a, v(u(l1))+8))
	F = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(l1))+8)) = F
	G = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = n
	q = g
	r = G
	f = e
	d = h
	s = E
	goto h
i:
	K = Fn52150(m, d, 24)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		b = K
		goto j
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
}
func Fn17413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var y, z, A, c, C, n, o, e, q, D, E, F, f, r, g, s i
	var G, K, L, k, t, l, w, N, O, P, Q, R, S, x, T i
	var d, U j
	_ = Q
	y = l7
	z = l9
	A = m.G0
	c = Fn17414(m, l0, l1, l2, l3, l8, l10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 8))) = d
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 1))) = b(n)
	*I(p.Add(a, u(c))) = 10012592
	*J(p.Add(a, v(u(c))+212)) = 1099511628032
	o = 18399584
	*I(p.Add(a, v(u(c))+208)) = o
	*I(p.Add(a, v(u(c))+204)) = o
	*I(p.Add(a, v(u(c))+200)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = d
	*H(p.Add(a, v(u(c))+246)) = h(z)
	*H(p.Add(a, v(u(c))+244)) = h(y)
	*I(p.Add(a, v(u(c))+232)) = 4192
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+160)) = e
	*I(p.Add(a, v(u(c))+236)) = e
	*I(p.Add(a, v(u(c))+240)) = e
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 1))) = b(q)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn17390(m, c, q, l5, l6, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	return c
a:
	return 0
d:
	F = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4)))
	r = 0
	*I(p.Add(a, v(u(c))+252)) = r
	if f == r {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	s = 0
	*I(p.Add(a, v(u(f))+24)) = s
	if g == s {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	k = *I(p.Add(a, v(u(c))+248))
	t = 0
	*I(p.Add(a, v(u(c))+248)) = t
	if k == t {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	w = 0
	*I(p.Add(a, v(u(k))+24)) = w
	if l == w {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i))(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = Fn17281(m, c+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 9948048
	S = i(*B(p.Add(a, v(u(c))+40)))
	if S != 1 {
		goto e
	}
	x = 0
	*I(p.Add(a, v(u(c))+36)) = x
	*B(p.Add(a, v(u(c))+40)) = b(x)
	T = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, T)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
e:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn18674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, H, K, L, N, O, P, Q, R, S, T, b, U, g, c, V i
	var h, q, d, W, r, x, X, Y, y, Z, z, A, k, aa, l, ab i
	var e, ac, f, n, B, ad, C, ae, D, af, E, ag, o, F, s, t i
	var G i
	var ah, ai j
	_, _ = V, ac
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 1 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 188, 4)))
	ah = m.T0[P].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 36, 4)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	if ah&ai == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = b + 8
	c = *I(p.Add(a, v(u(b))+4))
	V = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	h = g
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c < 0 {
		goto g
	}
	d = c
h:
	if d == 0 {
		goto i
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	r = h
	x = d << 2
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 156, 4)))
	if Y == W {
		goto a
	}
	y = x + -4
	if y != 0 {
		r = r + 4
		x = y
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = base.B2i32(-1 < c)
	if -1 < c {
		goto k
	}
	A = Z
l:
	if d != A {
		o = z
		goto b
	}
	if d < 1 {
		o = z
		goto b
	}
	k = Fn52206(m, d<<3, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	l = 0
	ab = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, v(u(b))+4))
	ac = base.B2i32(e < l)
	if e < l {
		goto m
	}
	f = e
n:
	if f == 0 {
		goto o
	}
	n = l
	B = f
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e < l {
		goto q
	}
	C = g
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 4))) = ae
	D = B + -1
	if D != 0 {
		n = n + 4
		B = D
		goto p
	}
o:
	if -1 < e {
		goto s
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, af)
	a = m.M
s:
	*I(p.Add(a, v(u(b))+16)) = d << 1
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, v(u(b))+4)) = -1
	s = k + f<<2
	t = f
d:
	*I(p.Add(a, v(u(b))+12)) = t + 1
	G = s
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = l0
a:
	return 0
c:
	return 0
e:
	h = U
	goto f
b:
	F = h + d<<2
	if o == 0 {
		s = F
		t = q
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = c + 1
	G = F
	goto t
i:
	E = base.B2i32(-1 < c)
	if -1 < c {
		o = E
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if ag == 0 {
		s = h
		t = q
		goto d
	}
	o = E
	goto b
g:
	d = q
	goto h
k:
	A = 6
	goto l
m:
	f = ab
	goto n
q:
	C = ad
	goto r
}
func Fn18864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, w, e, x, f, y, h, z, k, l, R, n, S i
	var T, U, A, B, c, V, C, o, E, q, r, W, s, g i
	var X, F, G d
	var H, Y, t, Z, K, L, aa, N j
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
c:
	*I(p.Add(a, v(u(l0))+28)) = l2
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = X
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = Q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	e = l1 + 80
	if w == e {
		goto d
	}
	x = l0 + 72
	f = w
	H = 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if y == 0 {
		goto f
	}
	h = y
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z != 0 {
		h = z
		goto g
	}
	n = h
h:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	t = Y + H
	if n != e {
		f = n
		H = t
		goto e
	}
	if base.B2i32(t == 0) == 0 {
		goto i
	}
d:
	Z = *J(p.Add(a, v(u(l1))+24))
	if Z == 0 {
		goto j
	}
	F = d(1)
k:
	*D(p.Add(a, v(u(l0))+16)) = F
	g = 0
a:
	m.G0 = b + 48
	return g
i:
	K = *J(p.Add(a, v(u(l1))+24))
	G = base.F64_convert_i64_u(K + t)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(K), G)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	T = Fn18862(m, x, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		g = 1
		goto a
	}
	A = 0
	B = *I(p.Add(a, v(u(l1))+76))
	if B == e {
		g = A
		goto a
	}
	L = 0
	c = B
l:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	base.MemoryCopy(m, b, c+16, i(40))
	N = aa + L
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_div(base.F64_convert_i64_u(N), G)
	Fn18863(m, x, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto m
	}
	o = C
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if E != 0 {
		o = E
		goto n
	}
	s = o
o:
	if s != e {
		L = N
		c = s
		goto l
	}
	g = A
	goto a
f:
	k = f
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != R {
		k = l
		goto p
	}
	n = l
	goto h
j:
	F = d(0)
	goto k
b:
	return 0
m:
	q = c
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != W {
		q = r
		goto q
	}
	s = r
	goto o
}
func Fn19510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, K, L, N, t, O, P, c, Q, w, R, S, l, x, n i
	var y, z, T, A, U, k, C, V, W, X, D, o, Y, Z, aa, E i
	var q, e, r, s i
	var f, ab, ac, F, g j
	G = m.G0
	d = G - 32
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	N = *I(p.Add(a, v(u(l3))+24))
	if L-N == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	t = 0
	Fn52178(m, 1582, t, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = t
b:
	m.G0 = d + 32
	return s
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 224, P, 9685386)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		s = c
		goto b
	}
	w = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	R = *I(p.Add(a, v(u(l3))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	x = R + S<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+n&A<<(uint(l)%32))), 0, 4)))
	k = 1
	C = n + k
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(C)>>(uint(y)%32))&z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+C&A<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ab
	X = 12
	ac = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(c))+44)) = D
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	Y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Y)
	Z = 256
	*H(p.Add(a, v(u(c))+96)) = h(Z)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = f
	aa = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aa&4096 != 0 {
		goto e
	}
	E = 3
f:
	*I(p.Add(a, v(u(c))+52)) = E
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = F
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = 2
	e = 0
	*I(p.Add(a, v(u(c))+112)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(e)
	*I(p.Add(a, v(u(c))+172)) = e
	r = 15060140
	*I(p.Add(a, v(u(c))+168)) = r
	*J(p.Add(a, v(u(c))+160)) = g
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = U
	*I(p.Add(a, v(u(c))+52)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(e)
	*I(p.Add(a, v(u(c))+212)) = e
	*I(p.Add(a, v(u(c))+208)) = r
	*J(p.Add(a, v(u(c))+200)) = g
	*B(p.Add(a, v(u(c))+196)) = b(e)
	*I(p.Add(a, v(u(c))+192)) = e
	*I(p.Add(a, v(u(c))+188)) = r
	*J(p.Add(a, v(u(c))+180)) = g
	*I(p.Add(a, u(c))) = 10204488
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	s = c
	goto b
a:
	return 0
e:
	E = k
	goto f
}
func Fn19946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, e, V, s, t, w, x, W, X, c, Y, Z, aa, y, z, ab i
	var ac, d, n, A, ad, C, D, ae, af, o, E, q, F, G, ag, K i
	var ah, k, L, ai, aj, ak, N, r, al, am, an, O, P, g i
	var l, ao, Q, f, ap, aq, R, S j
	T = m.G0
	e = T - 32
	m.G0 = e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	t = *I(p.Add(a, v(u(l3))+24))
	if s == t {
		goto b
	}
	w = s - t
	if u(w) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = V
	x = 0
	Fn52178(m, 1582, x, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	g = x
a:
	m.G0 = e + 32
	return g
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, X, 9685386)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if w != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = l
	Z = *I(p.Add(a, v(u(l3))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	y = 2
	z = *I(p.Add(a, v(u(l3))+24))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+aa<<(uint(y)%32)+i(u(z)>>6)&67108860)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+z&255<<(uint(y)%32))), 0, 4)))
	d = Fn12992(m, c, e+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = l
	n = 1
	*I(p.Add(a, v(u(d))+136)) = n
	*B(p.Add(a, v(u(d))+132)) = b(n)
	*I(p.Add(a, v(u(d))+128)) = n
	A = 0
	*I(p.Add(a, v(u(d))+112)) = A
	*I(p.Add(a, v(u(d))+120)) = ac
	ad = 8
	*B(p.Add(a, v(u(d))+98)) = b(ad)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(A)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = l
	ao = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Q = ao * 21
	if base.I32_wrap_i64(j(v(Q)>>32)) != 0 {
		goto f
	}
	C = base.I32_wrap_i64(Q)
g:
	*I(p.Add(a, v(u(d))+80)) = C
	*I(p.Add(a, u(d))) = 10877524
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	D = e + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = f
	ae = *I(p.Add(a, v(u(l3))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	E = ae + af<<(uint(o)%32)
	q = *I(p.Add(a, v(u(l3))+24))
	F = 6
	G = 67108860
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(q)>>(uint(F)%32))&G)), 0, 4)))
	K = 255
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+q&K<<(uint(o)%32))), 0, 4)))
	k = 1
	L = q + k
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(L)>>(uint(F)%32))&G)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+L&K<<(uint(o)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ap
	ak = 12
	aq = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	r = 0
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	al = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(al)
	am = 256
	*H(p.Add(a, v(u(c))+96)) = h(am)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = f
	an = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if an&4096 != 0 {
		goto h
	}
	O = 3
i:
	*I(p.Add(a, v(u(c))+52)) = O
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = R
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = S
	P = 1
	*I(p.Add(a, v(u(c))+136)) = P
	*B(p.Add(a, v(u(c))+132)) = b(P)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aj
	*I(p.Add(a, v(u(c))+120)) = ah
	*I(p.Add(a, u(c))) = 10876744
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = S
	g = c
	goto a
f:
	C = -1
	goto g
h:
	O = k
	goto i
}
func Fn21960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, c, g, n, o, q, r, s, t, w, d, x, y, z, e i
	var A, C, D, E, F, G, H, K, L, N, O, P, Q, h, R, T i
	var U, V, W, k, X i
	var Y, Z, aa j
	_, _, _ = q, D, G
	f = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if g == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+112))
	Fn26874(m, c+12, n, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9813(m, c+12, 46)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	Fn26874(m, c+12, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = Fn9646(m, c, 404805)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+16))
	z = *I(p.Add(a, v(u(c))+12))
	e = Fn52206(m, 20, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	D = Fn9782(m, e+8, z, y)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
e:
	G = Fn28845(m, l1, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto g
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
g:
	W = i(*B(p.Add(a, v(u(c))+28)))
	if W != 1 {
		goto h
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	X = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, X)
	a = m.M
h:
	m.G0 = c + 32
	return
a:
	P = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if Q != 1 {
		goto i
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	R = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, R)
	a = m.M
i:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
f:
	F = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto b
}
func Fn22513(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, C, D, E, F, G, H, K, e, n, o, c, q, r i
	var L, N, s, t, w, d, g, f, O, P, x, Q, R, S, T, h i
	var U, V, W, X, Y, y, Z, aa, ab, l i
	var ac j
	_, _ = O, W
	z = m.G0
	b = z - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+52)) = A
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	G = i(*B(p.Add(a, v(u(l0))+20)))
	H = Fn22514(m, C, D, E, F, G, l0+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		l = 1
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	n = *I(p.Add(a, v(u(l0))+76))
	if n == 0 {
		goto e
	}
	if e != 0 {
		f = e
		goto b
	}
	o = l0 + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
	c = n
f:
	q = 16
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4))) = r
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(b))+4)) = 12
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+8)) = b + 36
	L = Fn52147(m, r, q, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto g
	}
	w = c
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if d == 0 {
		goto i
	}
	g = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = g
	*I(p.Add(a, u(d))) = g
	*I(p.Add(a, v(u(d))+4)) = g + w
	f = d
b:
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 10270412, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = P
	ac = *J(p.Add(a, k[16]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = ac
	x = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l0))+44))
	R = *I(p.Add(a, v(u(l0))+72))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 108, 4)))
	h = m.T0[T].(func(*base.Module, i, i, i, i, i, i) i)(m, x, b+24, l0, Q, R, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(l0))+8))
	W = Fn25295(m, V, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	l = base.B2i32(h != 0)
c:
	m.G0 = b + 48
	return l
a:
	return 0
i:
	Y = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	m.T0[aa].(func(*base.Module, i, i, i))(m, y, 128, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 1
	goto c
e:
	if e != 0 {
		f = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	f = b + 36
	goto b
d:
	w = t
	goto h
g:
	s = 1
	t = i(u(c) >> (uint(s) % 32))
	if u(s) < u(c) {
		c = t
		goto f
	}
	goto d
	goto d
}
func Fn22519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, c, k, b, P, Q, R, l, n, o, q, r, s, S, T i
	var U, t, w, x, y, z, V, A, W, X, Y, Z, aa, ab, C, D i
	var ac, ad, E, F, G, K, L, d, f, N, ae, af, g, O, ag, ah i
	var ai, aj, ak, al, am, an i
	var ao, ap j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	h = 5
	c = l0 + e<<(uint(h)%32)
	k = e + 1
	b = l0 + k<<(uint(h)%32)
	if k != 0 {
		ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ao
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = ap
		s = *I(p.Add(a, v(u(c))+8))
		S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
		if S != 1 {
			t = i(*B(p.Add(a, u(l1))))
			w = 1
			x = i(*B(p.Add(a, v(u(l1))+1)))
			y = x&245 | i(u(x)>>(uint(w)%32))&5 | s
			z = t<<(uint(w)%32)&10 | t&250
		} else {
			T = i(*B(p.Add(a, u(l1))))
			U = i(*B(p.Add(a, v(u(l1))+1)))
			y = s | T
			z = U
		}
		*I(p.Add(a, v(u(b))+8)) = y
		V = *I(p.Add(a, v(u(c))+12))
		A = V | z
	} else {
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
		if P != 1 {
			l = i(*B(p.Add(a, u(l1))))
			n = 1
			o = i(*B(p.Add(a, v(u(l1))+1)))
			q = l<<(uint(n)%32)&10 | l&250
			r = i(u(o)>>(uint(n)%32))&5 | o&245
		} else {
			Q = i(*B(p.Add(a, v(u(l1))+1)))
			R = i(*B(p.Add(a, u(l1))))
			q = Q
			r = R
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = r
		A = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	W = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(b))+16)) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	Z = *I(p.Add(a, v(u(l0))+516))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y+Z<<2)), 0, 4)))
	ab = i(*B(p.Add(a, v(u(l1))+3)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa+ab*20)), 4, 2))))
	if e != -1 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		ad = *I(p.Add(a, v(u(c))+8))
		E = ac
		F = ad
	} else {
		D = 0
		E = D
		F = D
	}
	G = b + 4
	K = b + 20
	L = b + 24
	d = i(*B(p.Add(a, v(u(l1))+48)))
	if d != 0 {
		f = K
	} else {
		f = L
	}
	if d != 0 {
		N = b
	} else {
		N = G
	}
	ae = Fn22521(m, l1, C, N, F)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = ae + af
	if d != 0 {
		g = L
	} else {
		g = K
	}
	if d != 0 {
		O = G
	} else {
		O = b
	}
	ag = Fn22522(m, l1, C, O, E)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = ag + ah
	ai = *I(p.Add(a, v(u(l1))+8))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	if aj == 0 {
	} else {
		ak = *I(p.Add(a, v(u(l1))+16))
		al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
		if al != 1 {
		} else {
			am = *I(p.Add(a, v(u(b))+8))
			*I(p.Add(a, v(u(b))+8)) = am | 64
		}
	}
	an = *I(p.Add(a, v(u(l0))+512))
	*I(p.Add(a, v(u(l0))+512)) = an + 1
	return
}
func Fn23932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, n, d, o, c, q, r, L, N, O, P, s, Q, R, S i
	var T, U, V, t, W, X, Y, Z, aa, ab, w, x, y, z, j, e i
	var l, f, A, C, D, E, g, h, F, G, ac, ad, H, ae, J, af i
	var ag, ah, ai, aj, ak, al, am, an i
	K = m.G0
	b = K - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 4)))
	if n != 0 {
		goto g
	}
	d = l2
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if o != 0 {
		goto i
	}
	c = l0
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	if q == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if r == 0 {
		goto b
	}
	if q == r {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4)))
	if L != N {
		goto b
	}
	O = *I(p.Add(a, v(u(c))+480))
	P = *I(p.Add(a, v(u(d))+480))
	if O != P {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	Q = *I(p.Add(a, v(u(c))+16))
	R = *I(p.Add(a, v(u(d))+16))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, s, Q, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	t = *I(p.Add(a, k[17]))
	W = *I(p.Add(a, v(u(c))+12))
	X = *I(p.Add(a, v(u(d))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, t, W, X)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto f
	}
b:
	w = *I(p.Add(a, v(u(c))+172))
	if w == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(d))+172))
	if w != x {
		goto k
	}
	y = 771508
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if z != 0 {
		goto l
	}
	F = y
	G = 0
m:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ad = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l1
	*I(p.Add(a, v(u(b))+32)) = ad
	if G-ac != 0 {
		goto n
	}
	H = 1471
o:
	Fn52178(m, H, 0, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = b + 64
	return
g:
	d = n
	goto h
f:
	am = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = am
	Fn52178(m, 1093, 0, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if ai == 0 {
		goto f
	}
	aj = *I(p.Add(a, v(u(d))+20))
	ak = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = ak
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = aj
	Fn52178(m, 1443, 0, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
i:
	c = o
	goto j
a:
	return
k:
	if x != 0 {
		goto p
	}
	J = c
q:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	ag = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = ag
	*I(p.Add(a, v(u(b))+52)) = l1
	*I(p.Add(a, v(u(b))+48)) = af
	Fn52178(m, 1443, 0, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
l:
	j = l1 + 1
	e = y
	l = 5
	f = z
r:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f&255 != A {
		g = e
		h = f
		goto d
	}
	if A == 0 {
		g = e
		h = f
		goto d
	}
	if l == 0 {
		g = e
		h = f
		goto d
	}
	C = 1
	D = e + C
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if E != 0 {
		j = j + C
		e = D
		l = l + -1
		f = E
		goto r
	}
	g = D
	h = 0
d:
	F = g
	G = h & 255
	goto m
n:
	H = 1288
	goto o
p:
	J = d
	goto q
}
func Fn23942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, d, t, g, B, C, D, w, k, l, n, c, x, o, y i
	var E, z, F, G, K, e, L, q, N, O, P, b, Q, R, A, S i
	var T, U, r, V j
	s = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if t == 3 {
		w = 0
		goto b
	}
	g = *I(p.Add(a, v(u(d))+8))
	if f != g {
		goto c
	}
	w = 0
b:
	k = 0
	l = k
	n = w
	c = k
	x = f
	o = k
d:
	y = Fn18598(m, 1496, x, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	A = 1
f:
	if c == 0 {
		goto g
	}
	V = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = V
	S = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = S
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+20)) = n
	*I(p.Add(a, v(u(l0))+12)) = l
g:
	return A
c:
	*I(p.Add(a, v(u(l0))+12)) = g
	B = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(l0))+8)) = C
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = t
	l = f
	n = D
	c = d
	x = g
	o = B
	goto d
e:
	z = Fn25539(m, y)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10108392
	e = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	q = *I(p.Add(a, v(u(e))+4))
	if u(L-q) < 32 {
		goto i
	}
	*I(p.Add(a, v(u(e))+4)) = q + 32
	b = q
j:
	if b == 0 {
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 2))) = h(R)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = Q
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4))) = b
	A = base.B2i32(b == 0)
	goto f
a:
	return 0
h:
	G = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	if c == 0 {
		goto l
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = K
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+20)) = n
	*I(p.Add(a, v(u(l0))+12)) = l
l:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
i:
	N = Fn52150(m, e, 32)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = N
		goto j
	}
	m.ExcPending = 0
	m.G0 = s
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
func Fn25074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, c, l, z, n, A, C, g, f, D, o, E, q, r, F, d i
	var G, s, H, K, L, N, O, P, Q, t, h, e, R, T, V, w i
	var W, X, Y, k, x, Z, aa, ab i
	var ac j
	_, _ = C, ab
	y = m.G0
	c = y - 384
	m.G0 = c
	l = 17704344
	z = i(*B(p.Add(a, base.MemoryEA(m, 17704344, 0, 1))))
	if z&15 != 0 {
		goto c
	}
	n = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if A == n {
		goto d
	}
c:
	C = Fn9547(m, l, 0)
	a = m.M
d:
	if l1 == 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto f
	}
	D = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, c+16, D, f)
f:
	o = c + 16 + f
	if g == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l1))+8))
	base.MemoryCopy(m, o+1, E, g)
g:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(q)
	r = g + f
	*B(p.Add(a, base.MemoryEA(m, v(u(r+(c+16)+1)), 0, 1))) = b(q)
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4)))
	d = Fn9782(m, c+4, c+16, r+2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = Fn25062(m, F, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto i
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
i:
	if s == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 0
	x = c + 16
	Z = *I(p.Add(a, v(u(l1))+4))
	Fn15873(m, l0, x, Z+x+1, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*J(p.Add(a, v(u(k))+24)) = 0
b:
	ab = Fn9550(m, 17704344)
	a = m.M
	m.G0 = c + 384
	return
e:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	if t == P {
		goto b
	}
	h = t
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if l2 == 0 {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn15873(m, l0, R, T, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = 0
	*J(p.Add(a, v(u(e))+24)) = 0
	w = *I(p.Add(a, u(h)))
	if w != 0 {
		h = w
		goto j
	}
	goto b
h:
	K = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto l
	}
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn25500(m *base.Module, l0 int32) {
	a := m.M
	var n, D, b, o, c, g, h, j, q, d, r, s, E, e, F, G i
	var H, J, K, L, N, O, P, Q, R, S, T, U, t, V, f, w i
	var x, y, k, W, z, X, A, l, B, C, Y, Z i
	_ = S
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o == n {
		goto b
	}
	c = o
	g = b + 12
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if h == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(c))+532))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	if j == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 536, 4))) = h
c:
	q = *I(p.Add(a, v(u(c))+528))
	if q == 0 {
		f = g
		goto d
	}
	d = q
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	s = 0
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, v(u(b))+4)) = r
	if r == s {
		goto e
	}
	Fn13779(m, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 256, 4)))
	if K != c+256 {
		goto k
	}
	L = *I(p.Add(a, v(u(c))+524))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 256, 4))) = N + 256
k:
	S = Fn13780(m, b+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
f:
	Fn27414(m, l0, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn27415(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.G0 = b + 16
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4))) = C
	goto f
b:
	A = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = l
	if l == 0 {
		goto f
	}
	B = l
	C = A
	goto g
l:
	x = *I(p.Add(a, v(u(b))+12))
	if x == 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = x
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
	if k == 0 {
		z = y
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = f
	W = *I(p.Add(a, v(u(l0))+4))
	z = W
m:
	X = *I(p.Add(a, v(u(b))+12))
	B = X
	C = z
	goto g
d:
	w = *I(p.Add(a, v(u(c))+520))
	if w != 0 {
		c = w
		g = f
		goto h
	}
	goto l
n:
	V = *I(p.Add(a, v(u(c))+528))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	*I(p.Add(a, v(u(c))+528)) = 0
	f = d
	goto d
e:
	U = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(d))+8)) = U
	t = *I(p.Add(a, u(d)))
	if t != 0 {
		d = t
		goto i
	}
	goto n
a:
	return
}
func Fn25661(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, D, d, E, l, n, F, G, H, b, K, L, N, e, c, O i
	var P, Q, R, S, o, T, U, V, W, X, f, Y, Z, aa, q, ab i
	var ac, ad, r, ae, s, af, ag, ah, ai, t, aj, g, ak, al, am, w i
	var an, ao, ap, x, y, aq, ar, as, at, z, au, h, av, aw, ax, ay i
	var A, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, C j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	D = *I(p.Add(a, v(u(l0))+68))
	if u(D) <= u(k) {
		goto f
	}
	d = k
l:
	E = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E+d<<2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	if F != 8 {
		goto c
	}
	G = *I(p.Add(a, v(u(n))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 76, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	e = N
m:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto n
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
	if aE&aF == 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	if P != 0 {
		goto b
	}
	if c != b {
		goto o
	}
b:
	ay = *I(p.Add(a, u(e)))
	e = ay
	goto m
f:
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = *I(p.Add(a, u(l0)))
	aC = Fn24006(m, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	return aC
c:
	A = d + 1
	az = *I(p.Add(a, v(u(l0))+68))
	if u(A) < u(az) {
		d = A
		goto l
	}
	goto f
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if an&2 != 0 {
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 249, 1))))
	if ao&1 == 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ap != 1 {
		goto b
	}
	x = 8
	if l0 != 0 {
		goto p
	}
	y = *I(p.Add(a, v(u(c))+244))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = aq | x
h:
	goto b
n:
	Q = *I(p.Add(a, v(u(l0))+76))
	if d != Q {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if S&1 != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if o == 0 {
		goto q
	}
	T = Fn25708(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto g
	}
	if b != T {
		goto a
	}
q:
	V = i(*B(p.Add(a, v(u(l0))+384)))
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(l0))+385)))
	if X&1 != 0 {
		goto a
	}
	aG = *J(p.Add(a, v(u(l0))+160))
	f = *I(p.Add(a, v(u(b))+244))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = Y | 2
	Z = *I(p.Add(a, v(u(l0))+72))
	if Z != 1 {
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 1))))
	if aa&1 == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aG
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ab&2 != 0 {
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 249, 1))))
	if ac&1 == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if ad != 1 {
		goto c
	}
	r = 8
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if ae != 0 {
		goto r
	}
	C = aH
s:
	if l0 != 0 {
		goto t
	}
	s = *I(p.Add(a, v(u(b))+244))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = af | r
i:
	goto c
g:
	return 0
r:
	C = -1
	goto s
t:
	ag = i(*B(p.Add(a, v(u(l0))+384)))
	if ag != 0 {
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if ah != 0 {
		goto j
	}
	ai = i(*B(p.Add(a, v(u(l0))+385)))
	if ai != 1 {
		goto u
	}
j:
	t = *I(p.Add(a, v(u(b))+244))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = aj | 8
	goto i
d:
	goto i
u:
	g = *I(p.Add(a, v(u(b))+244))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = ak | r
	al = *I(p.Add(a, v(u(l0))+72))
	if al != 1 {
		goto d
	}
	am = i(*B(p.Add(a, v(u(b))+248)))
	if (0|am)&1 == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = C
	goto d
p:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 1))))
	if ar != 0 {
		goto k
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if as != 0 {
		goto k
	}
	at = i(*B(p.Add(a, v(u(l0))+385)))
	if at != 1 {
		goto v
	}
k:
	z = *I(p.Add(a, v(u(c))+244))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = au | 8
	goto h
e:
	goto h
v:
	h = *I(p.Add(a, v(u(c))+244))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = av | x
	aw = *I(p.Add(a, v(u(l0))+72))
	if aw != 1 {
		goto e
	}
	ax = i(*B(p.Add(a, v(u(c))+248)))
	if (0|ax)&1 == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = -1
	goto e
}
func Fn25823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, F, f, G, l, K, L, N, c, O, P, r, s, Q, R, S i
	var T, U, V, e, t, W, w, x, X, y, Y, Z, g, aa, ab, n i
	var o, k, q, z, ac j
	var ad, ae, A, C d
	E = m.G0
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 33, 1))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = *I(p.Add(a, v(u(f))+4))
	if u(G-l) < 136 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = l + 136
	c = l
e:
	o = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = o
	k = 0
	*J(p.Add(a, v(u(c))+80)) = k
	*J(p.Add(a, v(u(c))+32)) = o
	*J(p.Add(a, v(u(c))+24)) = o
	O = 38
	*H(p.Add(a, u(c))) = h(O)
	P = i(*B(p.Add(a, v(u(c))+2)))
	r = P & -4
	*B(p.Add(a, v(u(c))+2)) = b(r)
	q = -4436860832214679552
	*J(p.Add(a, v(u(c))+72)) = q
	*J(p.Add(a, v(u(c))+64)) = q
	z = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = z
	*J(p.Add(a, v(u(c))+40)) = k
	*J(p.Add(a, v(u(c))+88)) = q
	s = 0
	*I(p.Add(a, v(u(c))+48)) = s
	*J(p.Add(a, v(u(c))+16)) = z
	*J(p.Add(a, v(u(c))+4)) = k
	Q = 255
	*B(p.Add(a, v(u(c))+3)) = b(Q)
	*B(p.Add(a, v(u(c))+116)) = b(F)
	*I(p.Add(a, v(u(c))+112)) = -1
	*J(p.Add(a, v(u(c))+104)) = k
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = ad
	ae = *D(p.Add(a, v(u(l1))+72))
	*D(p.Add(a, v(u(c))+72)) = ae
	A = *D(p.Add(a, v(u(l1))+64))
	*D(p.Add(a, v(u(c))+64)) = A
	C = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, v(u(c))+56)) = C
	ac = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(c))+40)) = ac
	R = i(*B(p.Add(a, v(u(l1))+1)))
	*B(p.Add(a, v(u(c))+1)) = b(R)
	S = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+4)) = S
	T = i(*B(p.Add(a, v(u(l1))+2)))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(A, base.F64_mul(C, d(0.1)))
	U = T&2 | r
	*B(p.Add(a, v(u(c))+2)) = b(U)
	V = m.G0
	e = V - 16
	m.G0 = e
	t = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 932, 4)))
	if w == s {
		g = t
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if x == 0 {
		g = t
		goto a
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(X)
	*I(p.Add(a, v(u(e))+8)) = e + 15
	Fn25735(m, c, e+8)
	a = m.M
	y = 1
	Y = i(*B(p.Add(a, v(u(e))+15)))
	if Y != y {
		g = y
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 400, 1))))
	g = base.B2i32(Z&8 == 0)
a:
	m.G0 = e + 16
	if l4 == 0 {
		n = c
		goto b
	}
	if g == 0 {
		n = c
		goto b
	}
	aa = Fn25797(m, l0, l3, c, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	n = aa
b:
	return n
d:
	K = Fn52150(m, f, 136)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto e
	}
	m.ExcPending = 0
	m.G0 = E
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn25917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, d, aj, b, ak, w, al, am, an, x, l, n, e, o, y, z i
	var A, B, C, q, D, ao, ap, E, aq, F, G, H, K, r, L, ar i
	var as, N, f, at, c, au, O, av, P, s, Q, aw, ax, ay, R, S i
	var az, T, t, U, aA, aB, aC, V, W, X, aD, Y, aE, Z, aF i
	var aa, g, ab, h, ac, ad, aG, ae, k, af, ag, ah j
	ai = m.G0
	d = ai - 16
	m.G0 = d
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	if aj == 0 {
		goto f
	}
	b = 0
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 304, 4)))
	w = i(u(b)>>1) * 56
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+w)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(l4))+20))
	x = an + b<<4
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if aa == 0 {
		goto b
	}
	g = aa
h:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if ab == 0 {
		goto i
	}
	l = base.I32_wrap_i64(base.I64_ctz(g))
	h = ab
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	n = base.I32_wrap_i64(base.I64_ctz(h))
	e = d + 8
	o = 1
	if l == n {
		f = o
		goto c
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	ad = j(1) << (uint(base.I64_extend_i32_u(l)) % 64)
	if ac&ad != 0 {
		goto d
	}
	*J(p.Add(a, u(e))) = ac | ad
	y = *I(p.Add(a, v(u(l4))+4))
	z = l << 6
	A = y + z
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if B == C {
		F = y
		goto k
	}
	q = B
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == b {
		goto m
	}
	ao = *I(p.Add(a, v(u(l4))+20))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(ao+D<<4)), 8, 8)))
	ap = Fn25936(m, l4, base.I32_wrap_i64(base.I64_ctz(aG)), n, b, e)
	a = m.M
	if ap != 0 {
		f = o
		goto c
	}
m:
	E = q + 4
	if E != C {
		q = E
		goto l
	}
	aq = *I(p.Add(a, v(u(l4))+4))
	F = aq
k:
	G = F + z
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H == K {
		goto d
	}
	r = H
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if L == b {
		goto e
	}
	ar = *I(p.Add(a, v(u(l4))+20))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(ar+L<<4)), 8, 8)))
	if ae == 0 {
		goto e
	}
	k = ae
o:
	as = Fn25936(m, l4, base.I32_wrap_i64(base.I64_ctz(k)), n, b, e)
	a = m.M
	if as != 0 {
		f = o
		goto c
	}
	af = (k + -1) & k
	if af != 0 {
		k = af
		goto o
	}
e:
	N = r + 4
	if N != K {
		r = N
		goto n
	}
d:
	f = 0
c:
	if f != 0 {
		goto p
	}
	ag = (h + -1) & h
	if ag != 0 {
		h = ag
		goto j
	}
i:
	ah = (g + -1) & g
	if base.B2i32(ah == 0) == 0 {
		g = ah
		goto h
	}
b:
	Z = b + 2
	aF = *I(p.Add(a, v(u(l4))+24))
	if u(Z) < u(aF) {
		b = Z
		goto g
	}
f:
	m.G0 = d + 16
	return
p:
	at = *I(p.Add(a, v(u(l4))+304))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(at+w)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 324, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = au
	O = *I(p.Add(a, v(u(c))+80))
	if O == 0 {
		goto q
	}
	av = *I(p.Add(a, v(u(c))+76))
	P = O << 2
	s = av
r:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = Fn25937(m, Q, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn25887(m, l0, Q, 1, aw, l1, l3, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = P + -4
	if R != 0 {
		P = R
		s = s + 4
		goto r
	}
q:
	S = *I(p.Add(a, v(u(c))+64))
	if S == 0 {
		goto s
	}
	az = *I(p.Add(a, v(u(c))+60))
	T = S << 2
	t = az
t:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aA = Fn25937(m, U, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn25887(m, l0, U, 1, aA, l1, l3, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = T + -4
	if V != 0 {
		T = V
		t = t + 4
		goto t
	}
s:
	W = *I(p.Add(a, v(u(l4))+324))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = W
	X = *I(p.Add(a, v(u(l4))+320))
	aD = *I(p.Add(a, v(u(c))+136))
	Y = 80
	Fn25888(m, X+aD*Y, X+W*Y)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto b
	}
a:
	return
}
func Fn26105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n u
	a := m.M
	var E, f, c, F, G, o, g, K, x, q, y, r, L, N, O, P i
	var Q, R, l, S, z, s, A, t, T, V, d, e, W, X, w, Y i
	var Z, aa, ab, ac, ad, ae, af, C, ag, ah, ai, aj, ak, al, am i
	var D, an j
	_, _, _, _ = G, N, V, ak
	E = m.G0
	f = E - 1088
	m.G0 = f
	c = Fn24124(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9559(m, l2, 0)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto d
	}
e:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = 0
	q = g & 2147483647
	if q == 1 {
		goto f
	}
	y = g + -1
g:
	if q == 2147483647 {
		goto h
	}
	r = y
i:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l2, i(0), 4))), base.Ui32(g), base.Ui32(r)))
	if g != L {
		goto e
	}
	if r != 0 {
		goto b
	}
	if K != 0 {
		goto j
	}
	if -1 < g {
		goto b
	}
j:
	N = Fn9368(m, l2, q)
	a = m.M
b:
	m.G0 = f + 1088
	return
a:
	return
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	P = *I(p.Add(a, u(l1)))
	Q = Fn52155(m, O, P, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = 0
	s = l & 2147483647
	if s == 1 {
		goto l
	}
	A = l + -1
m:
	if s == 2147483647 {
		goto n
	}
	t = A
o:
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l2, i(0), 4))), base.Ui32(l), base.Ui32(t)))
	if l != T {
		goto k
	}
	if t != 0 {
		goto c
	}
	if S != 0 {
		goto p
	}
	if -1 < l {
		goto c
	}
p:
	V = Fn9368(m, l2, s)
	a = m.M
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*B(p.Add(a, v(u(d))+76)) = b(e)
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = D
	*I(p.Add(a, v(u(d))+72)) = e
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(l0))+3080)) = e
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 17710416, 1))))
	if W != 1 {
		goto q
	}
	base.MemoryCopy(m, f+8, l0+2024, i(1056))
	*I(p.Add(a, v(u(l0))+3080)) = f + 8
q:
	X = 0
	an = *J(p.Add(a, k[18]))
	*J(p.Add(a, v(u(l0))+v(k[19]))) = an
	w = *I(p.Add(a, v(u(l0))+v(k[20])))
	if w == X {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(aa))
r:
	*I(p.Add(a, v(u(l0))+v(k[21]))) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 76, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = Q
	*I(p.Add(a, v(u(c))+56)) = o
	C = *I(p.Add(a, v(u(c))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 5216, 4)))
	*I(p.Add(a, v(u(C))+v(k[22]))) = 0
	ah = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = ah&-134283265 | 65536
	ai = Fn22363(m, c, f+1068, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto s
	}
	ak = Fn26106(m, l0, f+1068, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
s:
	*I(p.Add(a, v(u(c))+8)) = ae
	am = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 5216, 4))) = ag
	goto b
f:
	y = x
	goto g
h:
	r = x
	goto i
l:
	A = z
	goto m
n:
	t = z
	goto o
}
func Fn26179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, D, f, E, F, G, H, J, K, L, N, O, P, Q, q, R i
	var r, s, t, g, b, h, j, k, l, n, S, T, U, V, W, X i
	var Y, w, c, o, Z, x, aa, ab, ac, ad, ae, af, y, z, A, B i
	var C, d i
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto b
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	q = l0 + 8
	Fn26178(m, l0, l0+4, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = l0 + 12
	if r == l1 {
		d = e
		goto b
	}
	s = 0
	g = q
	h = r
	k = s
	n = s
	t = g
	b = h
	j = k
	l = n
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	U = Fn9694(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9694(m, S)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9471(m, U, W)
	a = m.M
	if -1 < Y {
		A = l
		goto c
	}
	w = *I(p.Add(a, u(b)))
	c = j
j:
	o = l0 + c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4))) = Z
	if c != -8 {
		goto k
	}
	y = l0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = w
	z = l + 1
	if z != 8 {
		A = z
		goto c
	}
	return base.B2i32(b+4 == l1)
b:
	return d
h:
	Fn26177(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 1
g:
	Fn26176(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 1
f:
	Fn26178(m, l0, l0+4, l1+-4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 1
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = l1 + -4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = Fn9694(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9694(m, D)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9471(m, F, H)
	a = m.M
	if -1 < K {
		d = e
		goto b
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = N
	*I(p.Add(a, u(f))) = L
	return 1
a:
	return 0
m:
	d = 1
	goto b
c:
	B = 4
	C = b + B
	if C != l1 {
		g = b
		h = C
		k = j + B
		n = A
		t = g
		b = h
		j = k
		l = n
		goto i
	}
	goto m
d:
	y = l0 + x + 12
	goto l
k:
	x = c + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	ab = Fn9694(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9694(m, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9471(m, ab, ad)
	a = m.M
	if af < 0 {
		c = x
		goto j
	}
	goto d
	goto d
}
func Fn26299(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var f, t, c, d, g, w, x, h, e, y, z, k, l, A, C, D i
	var E, F, n, G, H, K, o, L, N, O, P, q, Q, r, R, T i
	var U, V, W, s, X, Y, Z i
	var aa, ab j
	_ = N
	f = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6936, 4)))
	if g == f {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w == 0 {
		goto b
	}
	Fn20658(m, c+64, d+6936, 0, 34538, 128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	if l1 == 0 {
		goto e
	}
	h = l1
	e = 40
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	if aa&l2 != 0 {
		goto c
	}
	l = 0
	*B(p.Add(a, v(u(c))+28)) = b(l)
	*I(p.Add(a, v(u(c))+24)) = 32
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+12)) = c + 29
	*I(p.Add(a, v(u(c))+16)) = l
	Fn25514(m, k, d, c+12, 57)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = i(*B(p.Add(a, v(u(c))+64)))
	if C&1 == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(c))+68))
	E = *I(p.Add(a, v(u(c))+12))
	F = *I(p.Add(a, v(u(c))+16))
	n = 1
	Fn20661(m, D, 0, E, F, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
g:
	P = i(*B(p.Add(a, v(u(c))+28)))
	if P != 1 {
		goto c
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	Q = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Q)
	a = m.M
c:
	r = h + -1
	if r != 0 {
		h = r
		e = e + 176
		goto f
	}
e:
	R = i(*B(p.Add(a, v(u(c))+64)))
	if R&1 == 0 {
		goto h
	}
	T = *I(p.Add(a, v(u(c))+68))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	V = i(*B(p.Add(a, v(u(c))+66)))
	W = i(*B(p.Add(a, v(u(c))+65)))
	if W != 0 {
		goto i
	}
	s = 2
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 10214465, 1))))
	Fn20663(m, T, U, V, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
h:
	m.G0 = c + 80
	return
a:
	return
d:
	H = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if K != 1 {
		goto l
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	L = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, L)
	a = m.M
l:
	N = Fn10058(m, c+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = 3
	goto j
}
func Fn26333(m *base.Module) int32 {
	var q u
	a := m.M
	var E, af, F, ag, G, ah, ai, e, f, aj, g, ak, r, s, H, J i
	var al, K, t, b, h, am, an, ao, j, L, w, l, ap, n, aq, N i
	var ar, O, x, P, y, Q, o, as, R, c, at, S, z, T, A, au i
	var av, aw, ax, V, ay, W, az, aA, aB, X, aC, Y, aD, aE, aF, aG i
	var Z, aa, ab, aH, ac, d, aI, ad, C, ae, D, aJ, aK i
	_, _, _, _, _, _, _, _, _, _, _, _ = af, ai, ak, aq, as, av, aA, aB, aE, aG, aH, aK
	E = m.G0
	af = Fn9563(m, 17820816, 0)
	a = m.M
	F = 17906692
	ag = i(*B(p.Add(a, base.MemoryEA32(m, 17906692, 0, 1))))
	if ag&15 != 0 {
		goto e
	}
	G = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if ah == G {
		goto f
	}
e:
	ai = Fn9547(m, F, 0)
	a = m.M
f:
	e = 0
	f = *I(p.Add(a, base.MemoryEA32(m, 0, 17906100, 17906104)))
	aj = *I(p.Add(a, base.MemoryEA32(m, u(f), 12, 16)))
	g = *I(p.Add(a, v(u(f))+4))
	ak = base.B2i32(g < e)
	if g < e {
		goto g
	}
	r = g
h:
	s = E - (r<<2+19)&-16
	m.G0 = s
	H = 0
	*I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4))) = H
	J = s + 4
	if r == H {
		x = J
		goto i
	}
	al = *I(p.Add(a, v(u(f))+8))
	if g < e {
		goto j
	}
	K = f + 8
k:
	t = K
	b = J
l:
	h = *I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA32(m, u(h), 16, 20)))
	if am != 4 {
		j = b
		goto b
	}
	an = Fn26340(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		j = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4))) = h
	*I(p.Add(a, v(u(h))+16)) = 16
	j = b + 4
b:
	L = t + 4
	w = 0
	l = *I(p.Add(a, k[23]))
	ap = *I(p.Add(a, base.MemoryEA32(m, u(l), 8, 12)))
	n = *I(p.Add(a, v(u(l))+4))
	aq = base.B2i32(n < w)
	if n < w {
		goto m
	}
	N = l + 8
n:
	ar = *I(p.Add(a, base.MemoryEA32(m, u(l), 12, 16)))
	if n < w {
		goto o
	}
	O = n
p:
	if L != N+O<<2 {
		t = L
		b = j
		goto l
	}
	x = j
i:
	P = *I(p.Add(a, base.MemoryEA32(m, u(x+-4), 0, 4)))
	if P == 0 {
		ab = e
		goto q
	}
	y = x + -8
	Q = 0
	o = P
r:
	as = Fn9550(m, 17906692)
	a = m.M
	R = 17820816
s:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA32(m, 17820816, 0, 4)))
	at = *I(p.Add(a, base.MemoryEA32(m, 17820816, 4, 8)))
	S = 0
	z = c & 2147483647
	if z == 1 {
		goto t
	}
	T = c + -1
u:
	if z == 2147483647 {
		goto v
	}
	A = T
w:
	au = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), base.Ui32(c), base.Ui32(A)))
	if c != au {
		goto s
	}
	if A != 0 {
		goto c
	}
	if at != 0 {
		goto x
	}
	if -1 < c {
		goto c
	}
x:
	av = Fn9368(m, R, z)
	a = m.M
c:
	aw = *I(p.Add(a, base.MemoryEA32(m, u(o), 72, 76)))
	Fn26327(m, o, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	V = 17905996
	ay = i(*B(p.Add(a, base.MemoryEA32(m, 17905996, 0, 1))))
	if ay&15 != 0 {
		goto y
	}
	W = 0
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if az == W {
		goto z
	}
y:
	aA = Fn9547(m, V, 0)
	a = m.M
z:
	aB = Fn9563(m, 17820816, 0)
	a = m.M
	X = 17906692
	aC = i(*B(p.Add(a, k[24])))
	if aC&15 != 0 {
		goto A
	}
	Y = 0
	aD = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, X, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if aD == Y {
		goto B
	}
A:
	aE = Fn9547(m, X, 0)
	a = m.M
B:
	Fn26328(m, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9550(m, 17905996)
	a = m.M
	Z = base.B2i32(aw&-2 == 2) | Q
	aa = *I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4)))
	if aa != 0 {
		y = y + -4
		Q = Z
		o = aa
		goto r
	}
	ab = Z
q:
	aH = Fn9550(m, 17906692)
	a = m.M
	ac = 17820816
C:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA32(m, 17820816, 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA32(m, 17820816, 4, 8)))
	ad = 0
	C = d & 2147483647
	if C == 1 {
		goto D
	}
	ae = d + -1
E:
	if C == 2147483647 {
		goto F
	}
	D = ae
G:
	aJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(d), base.Ui32(D)))
	if d != aJ {
		goto C
	}
	if D != 0 {
		goto d
	}
	if aI != 0 {
		goto H
	}
	if -1 < d {
		goto d
	}
H:
	aK = Fn9368(m, ac, C)
	a = m.M
d:
	m.G0 = E
	return ab & 1
g:
	r = aj
	goto h
j:
	K = al
	goto k
a:
	return 0
m:
	N = ap
	goto n
o:
	O = ar
	goto p
t:
	T = S
	goto u
v:
	A = S
	goto w
D:
	ae = ad
	goto E
F:
	D = ad
	goto G
}
func Fn26700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, E, c, F, o, G, f, H, q, d, J, r, K, L, N, O i
	var P, g, Q, s, h, R, S, T, t, U, w, x, y, z, V, W i
	var X, A, Y, Z, l, aa, ab, C, ac, ad, D, n i
	var ae j
	e = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if o == e {
		f = e
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = G
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if q == f {
		n = e
		goto b
	}
	d = q
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	r = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if base.B2i32(J != r)&base.B2i32(K == r) != 0 {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if L&1 != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(d))+120))
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(d))+490)))
	P = i(*B(p.Add(a, v(u(d))+491)))
	g = 1
	Q = i(*B(p.Add(a, v(u(d))+492)))
	s = (O<<2 | P<<(uint(g)%32) | Q<<3) & 14
	if u(g) < u(s) {
		goto f
	}
	h = g
g:
	R = *I(p.Add(a, v(u(d))+196))
	if R != 0 {
		goto h
	}
	S = Fn15144(m, l1, h, d, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if S == 0 {
		goto a
	}
i:
	n = 1
b:
	m.G0 = c + 32
	return n
j:
	n = 0
	goto b
a:
	D = *I(p.Add(a, v(u(d))+4))
	if D != f {
		d = D
		goto e
	}
	goto j
f:
	h = s
	goto g
h:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = t
	U = 1
	*B(p.Add(a, v(u(c))+16)) = b(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+20)) = 9975944
	*I(p.Add(a, v(u(c))+12)) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if w == t {
		goto k
	}
	*I(p.Add(a, v(u(c))+24)) = w
k:
	*I(p.Add(a, v(u(l1))+v(k[25]))) = c + 20
	x = d
	y = d + 196
l:
	z = Fn15144(m, l1, h, x, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto m
	}
	if z != 0 {
		goto n
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 196, 4)))
	if aa != 0 {
		x = l
		y = l + 196
		goto l
	}
n:
	ab = i(*B(p.Add(a, v(u(c))+16)))
	if ab != 1 {
		goto o
	}
	C = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 6944, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(C))+v(k[25]))) = ad
o:
	if z != 0 {
		goto i
	}
	goto a
c:
	return 0
m:
	W = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if X != 1 {
		goto p
	}
	A = *I(p.Add(a, v(u(c))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6944, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, v(u(A))+v(k[25]))) = Z
p:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto c
}
func Fn27060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, g, r, s, b, d, c, L, t, N, k, O, l, P, w, Q i
	var R, n, x, y, z, o, A, C, S, T, U, V, W, X, Y, D i
	var E, Z, h, j, aa, ab, F, G, ac, ad, ae, e, f, J, q i
	_ = ab
	K = m.G0
	g = K - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l4
	if l3 != 0 {
		goto e
	}
	q = 0
d:
	m.G0 = g + 16
	return q
e:
	r = 112
	s = 0
	b = l2
	d = s
	c = s
f:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	if L&1152 != 0 {
		e = d
		f = c
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if N != 3 {
		goto g
	}
	if t&2 == 0 {
		e = d
		f = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	O = *I(p.Add(a, v(u(b))+12))
	if k != O {
		e = d
		f = c
		goto a
	}
	if k == 0 {
		goto b
	}
	l = 0
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	w = P + l*24
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 18, 1))))
	if Q&4 != 0 {
		e = d
		f = c
		goto a
	}
	R = i(*H(p.Add(a, v(u(w))+16)))
	n = 0
	x = l1 + r
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z == 0 {
		goto j
	}
	if u(n) < u(R) {
		n = n + 1
		x = y
		goto i
	}
j:
	o = 0
	A = k
k:
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+o)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, C, S, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto l
	}
	D = A + -1
	if D != 0 {
		o = o + 8
		A = D
		goto k
	}
	e = d
	f = c
a:
	J = b + 112
	if u(J) < u(l2+l3*r) {
		b = J
		d = e
		c = f
		goto f
	}
	q = e
	goto d
b:
	q = b
	goto d
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if t&4 == 0 {
		goto m
	}
	j = Fn27170(m, l1, h, g+12, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = base.B2i32(u(c) < u(j))
	if u(c) < u(j) {
		goto n
	}
	F = c
o:
	if u(c) < u(j) {
		goto p
	}
	G = d
q:
	e = G
	f = F
	goto a
l:
	E = l + 1
	Z = *I(p.Add(a, v(u(b))+12))
	if u(Z) <= u(E) {
		goto b
	}
	l = E
	goto h
c:
	return 0
m:
	ac = *I(p.Add(a, v(u(b))+12))
	if u(ac) < u(h) {
		e = d
		f = c
		goto a
	}
	ad = Fn27170(m, l1, h, g+12, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != h {
		e = d
		f = c
		goto a
	}
	goto b
n:
	F = j
	goto o
p:
	G = b
	goto q
}
func Fn27201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, C, b, D, o, E, F, g, G, q, H, J, r, d, K, L i
	var N, h, j, e, s, l, O, t, P, w, x, Q, R, S, y, T i
	var U, V, z, W, c, X, Y, Z, aa, ab, A, ac, ad, ae, af, ag i
	var ah, ai, aj, B, ak, al, am, an, f i
	n = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if D == n {
		goto c
	}
	o = 0
	E = Fn21343(m, l0, l1, o, o, b+44)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		f = 1
		goto b
	}
	g = *I(p.Add(a, v(u(b))+44))
	if g == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G == 0 {
		c = g
		goto d
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if q != 0 {
		r = q
		goto f
	}
	H = Fn26320(m, l0, 17710116)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = H
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	K = *I(p.Add(a, u(l1)))
	if K == 0 {
		c = d
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	h = 1266
	j = 0
	e = -40
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	if h < l {
		goto e
	}
	if s+l <= h {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	t = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+(h-l)<<(uint(t)%32)+j<<(uint(t)%32))), 0, 4)))
	x = P
h:
	if d != 0 {
		goto i
	}
	z = 842672
j:
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = z
	Fn25222(m, l0, 1, 1266, x, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
d:
	X = Fn14661(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto k
	}
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	ab = *I(p.Add(a, k[26]))
	if ab < Z {
		goto l
	}
	A = 17821000
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A+ac<<2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(b))) = ae
	Fn52178(m, 3161, 0, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = b + 48
	return f
a:
	return 0
n:
	x = 433701
	goto h
e:
	w = e + 4
	if w != 0 {
		j = s + j
		e = w
		goto g
	}
	goto n
i:
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	S = *I(p.Add(a, k[26]))
	if S < Q {
		goto o
	}
	y = 17821000
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y+T<<2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	z = V
	goto j
o:
	y = R
	goto p
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	if ag != 0 {
		goto q
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	aj = *I(p.Add(a, k[26]))
	if aj < ah {
		goto r
	}
	B = 17821000
s:
	ak = *I(p.Add(a, v(u(c))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(B+ak<<2)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = am
	*I(p.Add(a, v(u(b))+20)) = l3
	Fn52178(m, 1478, 0, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 1
	goto b
l:
	A = aa
	goto m
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	f = 0
	goto b
r:
	B = ai
	goto s
}
func Fn27334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, c, s, d, t, w, x, y, z, A, C, D, E, F, G i
	var J, e, f, g, K, k, l, n, o, q, L, N, O i
	var P, Q, R j
	r = m.G0
	b = r - 832
	m.G0 = b
	base.MemoryFill(m, b+438, i(0), i(393))
	c = Fn11138(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn11138(m, b+424, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn51641(m, c, d, b+438)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto d
	}
	F = *I(p.Add(a, u(d)))
	Fn9058(m, F)
	a = m.M
d:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto e
	}
	J = *I(p.Add(a, u(c)))
	Fn9058(m, J)
	a = m.M
e:
	base.MemoryFill(m, b+8, i(0), i(405))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 444, 1))))
	if u(e+-5) < 4 {
		goto f
	}
	if e != 15 {
		goto g
	}
f:
	f = i(*H(p.Add(a, v(u(b))+438)))
	g = i(*H(p.Add(a, v(u(b))+442)))
	l = f
	n = g
	o = f + g + 1
h:
	q = o & 65535
	if q == 0 {
		goto i
	}
	base.MemoryCopy(m, b+26, b+444, q)
i:
	*H(p.Add(a, v(u(b))+20)) = h(l)
	*H(p.Add(a, v(u(b))+24)) = h(n)
	*I(p.Add(a, v(u(b))+420)) = 200
	*I(p.Add(a, v(u(b))+416)) = 508874
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+4)) = 1
	*I(p.Add(a, u(b))) = l3
	L = i(*H(p.Add(a, v(u(b))+440)))
	*H(p.Add(a, v(u(b))+22)) = h(L)
	R = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	N = Fn15017(m, l0+776, b, R)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 832
		return N
	}
a:
	return 0
b:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
c:
	x = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto k
	}
	z = *I(p.Add(a, u(d)))
	Fn9058(m, z)
	a = m.M
k:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
g:
	K = i(*H(p.Add(a, v(u(b))+442)))
	k = i(*H(p.Add(a, v(u(b))+438)))
	l = k
	n = K
	o = k
	goto h
}
func Fn28132(m *base.Module, l0 int32) {
	a := m.M
	var t, c, w, x, y, e, f, X, z, A, C, D, E, Y, g, k i
	var Z, F, G, K, L, aa, l, n, ab, N, O, ac, ad, ae, af, d i
	var P, Q, ag, o, q, ah, R, S, T, U, ai, r, s, aj, V, W i
	var ak, al, am, an, ao j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1148, 4)))
	if t == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+100))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		if u(y) < u(x) {
		} else {
			e = t
			f = x
			for {
				X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = X
				z = 4
				A = f + z
				if u(A) <= u(y) {
					e = e + z
					f = A
					continue
				}
				break
				break
			}
		}
		C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
		if u(E) < u(D) {
		} else {
			Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1164, 4)))
			g = D
			k = Y
			for {
				Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = Z
				F = 4
				G = g + F
				if u(G) <= u(E) {
					g = G
					k = k + F
					continue
				}
				break
				break
			}
		}
		K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
		L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 4)))
		if u(L) < u(K) {
		} else {
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1180, 4)))
			l = K
			n = aa
			for {
				ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
				N = 4
				O = l + N
				if u(O) <= u(L) {
					l = O
					n = n + N
					continue
				}
				break
				break
			}
		}
		ak = *J(p.Add(a, v(u(l0))+1088))
		*J(p.Add(a, v(u(c))+104)) = ak
		al = *J(p.Add(a, v(u(l0))+1096))
		*J(p.Add(a, v(u(c))+120)) = al
		am = *J(p.Add(a, v(u(l0))+1104))
		*J(p.Add(a, v(u(c))+136)) = am
		an = *J(p.Add(a, v(u(l0))+1112))
		*J(p.Add(a, v(u(c))+144)) = an
		ao = *J(p.Add(a, v(u(l0))+1120))
		*J(p.Add(a, v(u(c))+152)) = ao
		ac = i(*B(p.Add(a, v(u(l0))+1128)))
		if ac != 1 {
		} else {
			ad = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 1))) = b(ad)
		}
		ae = i(*B(p.Add(a, v(u(l0))+1129)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1692, 1))) = b(ae)
		af = i(*H(p.Add(a, v(u(l0))+1130)))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1693, 2))) = h(af)
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1800, 4)))
		if d == 0 {
		} else {
			P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
			if u(Q) < u(P) {
			} else {
				ag = *I(p.Add(a, v(u(l0))+1132))
				o = P
				q = ag
				for {
					ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = ah
					R = 4
					S = o + R
					if u(S) <= u(Q) {
						o = S
						q = q + R
						continue
					}
					break
					break
				}
			}
			T = *I(p.Add(a, v(u(d))+132))
			U = *I(p.Add(a, v(u(d))+144))
			if u(U) < u(T) {
			} else {
				ai = *I(p.Add(a, v(u(l0))+1132))
				r = T
				s = ai
				for {
					aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = aj
					V = 4
					W = r + V
					if u(W) <= u(U) {
						r = W
						s = s + V
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn28985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, d, F, G, H, J, j, K, s, L, t, w, n, N, e i
	var o, g, x, y, k, O, c, P, Q, R, T, U, V, z, A, C i
	var D, W, h, X, l, Y, q, Z, r, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, b i
	_, _, _, _ = K, P, T, Y
	E = m.G0
	f = E - 16
	m.G0 = f
	d = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch F {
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
	case 5:
		goto l
	default:
		b = d
	}
a:
	m.G0 = f + 16
	return b
l:
	aK = Fn9813(m, l1, 42)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		b = d
		goto a
	}
	aM = Fn9813(m, l1, 42)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	b = aM
	goto a
k:
	aE = Fn9813(m, l1, 91)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		b = d
		goto a
	}
	aG = Fn9813(m, l1, 42)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		b = d
		goto a
	}
	aI = Fn9813(m, l1, 93)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	b = aI
	goto a
j:
	aA = Fn9813(m, l1, 46)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		b = d
		goto a
	}
	aC = Fn9813(m, l1, 42)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	b = aC
	goto a
i:
	am = Fn9813(m, l1, 91)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		b = d
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	aq = Fn28987(m, l1, ao, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		b = d
		goto a
	}
	as = Fn28764(m, l1, 1516141, 4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		b = d
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	aw = Fn28987(m, l1, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		b = d
		goto a
	}
	ay = Fn9813(m, l1, 93)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	b = ay
	goto a
h:
	ae = Fn9813(m, l1, 91)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		b = d
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	ai = Fn28987(m, l1, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		b = d
		goto a
	}
	ak = Fn9813(m, l1, 93)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	b = ak
	goto a
g:
	G = Fn9813(m, l1, 46)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		b = 1
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	K = base.B2i32(j < 0)
	if j < 0 {
		goto m
	}
	s = j
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	L = *I(p.Add(a, v(u(l0))+20))
	t = l0 + 20
	if j < 0 {
		goto o
	}
	w = t
p:
	*I(p.Add(a, v(u(f))+8)) = w
	n = f + 8
	N = m.G0
	e = N - 32
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 0 {
		goto q
	}
	h = 0
d:
	m.G0 = e + 32
	X = *I(p.Add(a, v(u(l0))+20))
	l = i(*S(p.Add(a, v(u(l0))+31)))
	Y = base.B2i32(l < 0)
	if l < 0 {
		goto r
	}
	q = t
s:
	Z = *I(p.Add(a, v(u(l0))+24))
	if l < 0 {
		goto t
	}
	r = l
u:
	if h == 0 {
		goto v
	}
	aa = Fn28764(m, l1, q, r)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		b = aa
		goto a
	}
b:
	return 0
m:
	s = J
	goto n
o:
	w = L
	goto p
q:
	g = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = g
	*I(p.Add(a, v(u(e))+16)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = o
	*I(p.Add(a, v(u(e))+24)) = g + o
	x = g
	y = g
w:
	k = 0
	O = Fn28988(m, e+16, e+12)
	a = m.M
	if O == k {
		h = k
		goto d
	}
	c = *I(p.Add(a, v(u(e))+12))
	P = base.B2i32(u(c+-768) < 112)
	if u(c+-768) < 112 {
		goto x
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+c&255)), 1, 1))))
	if R&3 != 0 {
		goto c
	}
x:
	if c == 36 {
		goto c
	}
	T = base.B2i32(c == 95)
	if c == 95 {
		goto c
	}
	if y == x {
		h = k
		goto d
	}
	if u(c+-768) < 112 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+c&255)), 1, 1))))
	if V&4 != 0 {
		goto c
	}
	if 65074 < c {
		goto y
	}
	z = c + -8255
	if 21 < u(z) {
		goto e
	}
	if i(1)<<(uint(z)%32)&2097155 == 0 {
		goto e
	}
c:
	C = *I(p.Add(a, v(u(e))+16))
	D = *I(p.Add(a, v(u(e))+20))
	W = *I(p.Add(a, v(u(n))+4))
	if u(C-D) < u(W) {
		x = D
		y = C
		goto w
	}
	h = 1
	goto d
f:
	if c&-2 != 8204 {
		h = k
		goto d
	}
	goto c
e:
	if c == 95 {
		goto c
	}
	goto f
y:
	A = c + -65075
	if 28 < u(A) {
		goto z
	}
	if i(1)<<(uint(A)%32)&469762051 != 0 {
		goto c
	}
z:
	if c == 65343 {
		goto c
	}
	goto f
r:
	q = X
	goto s
t:
	r = Z
	goto u
v:
	ac = Fn28879(m, q, r, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	b = ac
	goto a
}
func Fn29056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, q, b, k, l, r, s, t, w, x, d, y, z, A, C, D i
	var E, F, G, H, K, L, N, O, e, n, P, Q, R, S, T, U i
	var V, W, f, X, Y, g i
	var h, o, Z, aa, ab, ac, ad j
	_, _, _, _ = Q, S, V, X
	c = 0
	q = m.G0
	b = q - 128
	m.G0 = b
	k = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = Fn15060(m, l0, 67108864, l, c, c, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		g = k
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = Fn23147(m, l0, 8, l, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		g = k
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = d
	base.MemoryFill(m, b+84, i(0), i(40))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = y
	*I(p.Add(a, v(u(d))+184)) = b + 80
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = h
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+56)) = o
	Z = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+32)) = Z
	aa = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = aa
	z = Fn29069(m, l0, b+32, b+24, l3, b+79)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	Fn43759(m, l0, base.I32_wrap_i64(h))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	F = i(*B(p.Add(a, v(u(b))+79)))
	G = Fn26993(m, l0, 1, D, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	K = Fn28316(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	N = Fn28312(m, l0, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18367188, 4)))
	if n == e {
		f = e
		goto e
	}
	*J(p.Add(a, v(u(b))+40)) = o
	*J(p.Add(a, v(u(b))+48)) = h
	ab = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = ab
	ac = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = ac
	Fn29109(m, n, l0, b+16, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = e
e:
	X = Fn46843(m, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	g = f
d:
	m.G0 = b + 128
	return g
b:
	return 0
a:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn46843(m, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
c:
	Q = Fn28317(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn28314(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 1
	goto e
}
func Fn29629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var q, ao, k, H, r, ap, aq, ar, as, at, au, av, K, c, L, aw i
	var N, z, ax, ay, az, aA, O, e, P, aB, Q, t, aC, aD, aE, aF i
	var aG, aH, aI, R, f, S, aJ, T, A, aK, aL, aM, aN, C, aO, w i
	var aP, aQ, aR, U, V, aS, W, aT, aU, aV, aW, l, X, aX, Y, Z i
	var s, aY, aZ, a0, a1, a2, a3, a4, aa, g, ab, a5, ac, E, a6, a7 i
	var a8, a9, ad, h, ae, ba, af, x, bb, bc, bd, be, bf, bg, bh, ag i
	var j, ah, bi, ai, F, bj, bk, bl, bm, G, bn, y, bo, bp, bq, aj i
	var ak, br, al, bs, bt, bu, bv, n, am, bw, an, o i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI d
	q = 0
	ao = m.G0
	k = ao - 16
	m.G0 = k
	if l4 != 0 {
		o = q
		goto b
	}
	if l5 != 0 {
		o = q
		goto b
	}
	if l2 == 0 {
		goto k
	}
	if l6 == 0 {
		goto l
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = H
a:
	o = 1
b:
	m.G0 = k + 16
	return o
k:
	if l3 == 0 {
		o = q
		goto b
	}
	if l6 == 0 {
		goto m
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Z
	goto a
l:
	if l7 == 0 {
		o = q
		goto b
	}
	r = k + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aq != 0 {
		goto n
	}
	ar = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, ar, l1+16)
	a = m.M
	as = 1
	*B(p.Add(a, v(u(l1))+32)) = b(as)
n:
	at = *I(p.Add(a, v(u(l1))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	av = m.G0
	K = 32
	c = av - K
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	L = c + 24
	bx = Fn29585(m, ap, at, au, L)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = bx
	*J(p.Add(a, v(u(c))+8)) = 0
	aw = Fn29574(m, c+16, c+8, L)
	a = m.M
	by = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + K
	if base.F64_gt(by, d(0)) != 0 {
		goto o
	}
	N = -1
p:
	if aw != 0 {
		goto q
	}
	z = N
r:
	ax = *I(p.Add(a, v(u(l1))+8))
	ay = *I(p.Add(a, v(u(l1))+12))
	az = *I(p.Add(a, v(u(l0))+12))
	aA = m.G0
	O = 32
	e = aA - O
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	P = e + 24
	bz = Fn29585(m, ax, ay, az, P)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = bz
	*J(p.Add(a, v(u(e))+8)) = 0
	aB = Fn29574(m, e+16, e+8, P)
	a = m.M
	bA = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + O
	if base.F64_gt(bA, d(0)) != 0 {
		goto s
	}
	Q = -1
t:
	if aB != 0 {
		goto u
	}
	t = Q
v:
	aC = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	aE = i(*B(p.Add(a, v(u(l1))+32)))
	if aE != 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, aF, l1+16)
	a = m.M
	aG = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aG)
w:
	aH = *I(p.Add(a, v(u(l1))+16))
	aI = m.G0
	R = 32
	f = aI - R
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	S = f + 24
	bB = Fn29585(m, aC, aD, aH, S)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bB
	*J(p.Add(a, v(u(f))+8)) = 0
	aJ = Fn29574(m, f+16, f+8, S)
	a = m.M
	bC = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + R
	if base.F64_gt(bC, d(0)) != 0 {
		goto x
	}
	T = -1
y:
	if aJ != 0 {
		goto z
	}
	A = T
A:
	if z != 0 {
		goto g
	}
	if t != A {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 17179869188
e:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aK != 4 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aL != 4 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aM != 1 {
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aN != 1 {
		goto h
	}
	C = 0
	aO = Fn29553(m, l9)
	a = m.M
	if aO != 0 {
		l = C
		goto c
	}
	w = l9 + 8
	aP = Fn29524(m, w)
	a = m.M
	if aP != 0 {
		l = C
		goto c
	}
	aQ = Fn29556(m, l9)
	a = m.M
	if aQ == 0 {
		l = C
		goto c
	}
	aR = Fn29551(m, l9)
	a = m.M
	if aR != 0 {
		goto B
	}
	U = 0
	V = Fn29523(m, w)
	a = m.M
	aS = Fn29525(m, w)
	a = m.M
	if V != U-aS {
		l = U
		goto c
	}
	if V != 0 {
		l = 1
		goto c
	}
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 16, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aV = Fn29557(m, w)
	a = m.M
	aW = Fn29555(m, aT, aU, aV)
	a = m.M
	l = base.B2i32(aW == -1)
c:
	if l != 0 {
		goto a
	}
h:
	X = 2
	*I(p.Add(a, u(l11))) = X
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 185, 1))))
	if aX != 0 {
		goto C
	}
	Y = X
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Y
	goto a
o:
	N = 1
	goto p
q:
	z = 0
	goto r
s:
	Q = 1
	goto t
u:
	t = 0
	goto v
x:
	T = 1
	goto y
z:
	A = 0
	goto A
g:
	if A*t == -1 {
		goto E
	}
	if z == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
E:
	if t == -1 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
C:
	Y = 1
	goto D
m:
	if l7 == 0 {
		o = q
		goto b
	}
	s = k + 8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aZ != 0 {
		goto H
	}
	a0 = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, a0, l1+16)
	a = m.M
	a1 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a1)
H:
	a2 = *I(p.Add(a, v(u(l1))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a4 = m.G0
	aa = 32
	g = a4 - aa
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
	ab = g + 24
	bD = Fn29585(m, aY, a2, a3, ab)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = bD
	*J(p.Add(a, v(u(g))+8)) = 0
	a5 = Fn29574(m, g+16, g+8, ab)
	a = m.M
	bE = *D(p.Add(a, v(u(g))+16))
	m.G0 = g + aa
	if base.F64_gt(bE, d(0)) != 0 {
		goto I
	}
	ac = -1
J:
	if a5 != 0 {
		goto K
	}
	E = ac
L:
	a6 = *I(p.Add(a, v(u(l1))+8))
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = *I(p.Add(a, v(u(l0))+8))
	a9 = m.G0
	ad = 32
	h = a9 - ad
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ae = h + 24
	bF = Fn29585(m, a6, a7, a8, ae)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bF
	*J(p.Add(a, v(u(h))+8)) = 0
	ba = Fn29574(m, h+16, h+8, ae)
	a = m.M
	bG = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ad
	if base.F64_gt(bG, d(0)) != 0 {
		goto M
	}
	af = -1
N:
	if ba != 0 {
		goto O
	}
	x = af
P:
	bb = *I(p.Add(a, v(u(l1))+8))
	bc = *I(p.Add(a, v(u(l1))+12))
	bd = i(*B(p.Add(a, v(u(l1))+32)))
	if bd != 0 {
		goto Q
	}
	be = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, be, l1+16)
	a = m.M
	bf = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bf)
Q:
	bg = *I(p.Add(a, v(u(l1))+16))
	bh = m.G0
	ag = 32
	j = bh - ag
	m.G0 = j
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8))) = 4607182418800017408
	ah = j + 24
	bH = Fn29585(m, bb, bc, bg, ah)
	a = m.M
	*D(p.Add(a, v(u(j))+16)) = bH
	*J(p.Add(a, v(u(j))+8)) = 0
	bi = Fn29574(m, j+16, j+8, ah)
	a = m.M
	bI = *D(p.Add(a, v(u(j))+16))
	m.G0 = j + ag
	if base.F64_gt(bI, d(0)) != 0 {
		goto R
	}
	ai = -1
S:
	if bi != 0 {
		goto T
	}
	F = ai
U:
	if E != 0 {
		goto i
	}
	if x != F {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
f:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if bk != 4 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bl != 3 {
		goto j
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bm != 1 {
		goto j
	}
	G = 0
	bn = Fn29553(m, l9)
	a = m.M
	if bn != 0 {
		n = G
		goto d
	}
	y = l9 + 8
	bo = Fn29524(m, y)
	a = m.M
	if bo != 0 {
		n = G
		goto d
	}
	bp = Fn29556(m, l9)
	a = m.M
	if bp == 0 {
		n = G
		goto d
	}
	bq = Fn29551(m, l9)
	a = m.M
	if bq != 0 {
		goto V
	}
	aj = 0
	ak = Fn29523(m, y)
	a = m.M
	br = Fn29525(m, y)
	a = m.M
	if ak != aj-br {
		n = aj
		goto d
	}
	if ak != 0 {
		n = 1
		goto d
	}
V:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 16, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	bu = Fn29557(m, y)
	a = m.M
	bv = Fn29555(m, bs, bt, bu)
	a = m.M
	n = base.B2i32(bv == -1)
d:
	if n != 0 {
		goto a
	}
j:
	*I(p.Add(a, u(l11))) = 3
	am = 1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 32, 4)))
	if u(am) < u(bw) {
		goto W
	}
	an = 2
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = an
	goto a
I:
	ac = 1
	goto J
K:
	E = 0
	goto L
M:
	af = 1
	goto N
O:
	x = 0
	goto P
R:
	ai = 1
	goto S
T:
	F = 0
	goto U
i:
	if F*x == -1 {
		goto Y
	}
	if E == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Y:
	if x == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
W:
	an = am
	goto X
}
func Fn29630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var q, ao, k, H, r, ap, aq, ar, as, at, au, av, K, c, L, aw i
	var N, z, ax, ay, az, aA, O, e, P, aB, Q, t, aC, aD, aE, aF i
	var aG, aH, aI, R, f, S, aJ, T, A, aK, aL, aM, aN, C, aO, w i
	var aP, aQ, aR, U, V, aS, W, aT, aU, aV, aW, l, X, aX, Y, Z i
	var s, aY, aZ, a0, a1, a2, a3, a4, aa, g, ab, a5, ac, E, a6, a7 i
	var a8, a9, ad, h, ae, ba, af, x, bb, bc, bd, be, bf, bg, bh, ag i
	var j, ah, bi, ai, F, bj, bk, bl, bm, G, bn, y, bo, bp, bq, aj i
	var ak, br, al, bs, bt, bu, bv, n, am, bw, an, o i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI d
	q = 0
	ao = m.G0
	k = ao - 16
	m.G0 = k
	if l4 != 0 {
		o = q
		goto b
	}
	if l5 != 0 {
		o = q
		goto b
	}
	if l2 == 0 {
		goto k
	}
	if l6 == 0 {
		goto l
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = H
a:
	o = 1
b:
	m.G0 = k + 16
	return o
k:
	if l3 == 0 {
		o = q
		goto b
	}
	if l6 == 0 {
		goto m
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Z
	goto a
l:
	if l7 == 0 {
		o = q
		goto b
	}
	r = k + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aq != 0 {
		goto n
	}
	ar = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, ar, l1+16)
	a = m.M
	as = 1
	*B(p.Add(a, v(u(l1))+32)) = b(as)
n:
	at = *I(p.Add(a, v(u(l1))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	av = m.G0
	K = 32
	c = av - K
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	L = c + 24
	bx = Fn29585(m, ap, at, au, L)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = bx
	*J(p.Add(a, v(u(c))+8)) = 0
	aw = Fn29574(m, c+16, c+8, L)
	a = m.M
	by = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + K
	if base.F64_gt(by, d(0)) != 0 {
		goto o
	}
	N = -1
p:
	if aw != 0 {
		goto q
	}
	z = N
r:
	ax = *I(p.Add(a, v(u(l1))+8))
	ay = *I(p.Add(a, v(u(l1))+12))
	az = *I(p.Add(a, v(u(l0))+12))
	aA = m.G0
	O = 32
	e = aA - O
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	P = e + 24
	bz = Fn29585(m, ax, ay, az, P)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = bz
	*J(p.Add(a, v(u(e))+8)) = 0
	aB = Fn29574(m, e+16, e+8, P)
	a = m.M
	bA = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + O
	if base.F64_gt(bA, d(0)) != 0 {
		goto s
	}
	Q = -1
t:
	if aB != 0 {
		goto u
	}
	t = Q
v:
	aC = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	aE = i(*B(p.Add(a, v(u(l1))+32)))
	if aE != 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, aF, l1+16)
	a = m.M
	aG = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aG)
w:
	aH = *I(p.Add(a, v(u(l1))+16))
	aI = m.G0
	R = 32
	f = aI - R
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	S = f + 24
	bB = Fn29585(m, aC, aD, aH, S)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bB
	*J(p.Add(a, v(u(f))+8)) = 0
	aJ = Fn29574(m, f+16, f+8, S)
	a = m.M
	bC = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + R
	if base.F64_gt(bC, d(0)) != 0 {
		goto x
	}
	T = -1
y:
	if aJ != 0 {
		goto z
	}
	A = T
A:
	if z != 0 {
		goto g
	}
	if t != A {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 17179869188
e:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aK != 4 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aL != 4 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aM != 1 {
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aN != 1 {
		goto h
	}
	C = 0
	aO = Fn29551(m, l9)
	a = m.M
	if aO != 0 {
		l = C
		goto c
	}
	w = l9 + 8
	aP = Fn29550(m, w)
	a = m.M
	if aP != 0 {
		l = C
		goto c
	}
	aQ = Fn29552(m, l9)
	a = m.M
	if aQ == 0 {
		l = C
		goto c
	}
	aR = Fn29553(m, l9)
	a = m.M
	if aR != 0 {
		goto B
	}
	U = 0
	V = Fn29522(m, w)
	a = m.M
	aS = Fn29526(m, w)
	a = m.M
	if V != U-aS {
		l = U
		goto c
	}
	if V != 0 {
		l = 1
		goto c
	}
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aV = Fn29554(m, w)
	a = m.M
	aW = Fn29555(m, aT, aU, aV)
	a = m.M
	l = base.B2i32(aW == -1)
c:
	if l != 0 {
		goto a
	}
h:
	X = 2
	*I(p.Add(a, u(l11))) = X
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 185, 1))))
	if aX != 0 {
		goto C
	}
	Y = X
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Y
	goto a
o:
	N = 1
	goto p
q:
	z = 0
	goto r
s:
	Q = 1
	goto t
u:
	t = 0
	goto v
x:
	T = 1
	goto y
z:
	A = 0
	goto A
g:
	if A*t == -1 {
		goto E
	}
	if z == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
E:
	if t == -1 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
C:
	Y = 1
	goto D
m:
	if l7 == 0 {
		o = q
		goto b
	}
	s = k + 8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aZ != 0 {
		goto H
	}
	a0 = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, a0, l1+16)
	a = m.M
	a1 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a1)
H:
	a2 = *I(p.Add(a, v(u(l1))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a4 = m.G0
	aa = 32
	g = a4 - aa
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
	ab = g + 24
	bD = Fn29585(m, aY, a2, a3, ab)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = bD
	*J(p.Add(a, v(u(g))+8)) = 0
	a5 = Fn29574(m, g+16, g+8, ab)
	a = m.M
	bE = *D(p.Add(a, v(u(g))+16))
	m.G0 = g + aa
	if base.F64_gt(bE, d(0)) != 0 {
		goto I
	}
	ac = -1
J:
	if a5 != 0 {
		goto K
	}
	E = ac
L:
	a6 = *I(p.Add(a, v(u(l1))+8))
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = *I(p.Add(a, v(u(l0))+8))
	a9 = m.G0
	ad = 32
	h = a9 - ad
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ae = h + 24
	bF = Fn29585(m, a6, a7, a8, ae)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bF
	*J(p.Add(a, v(u(h))+8)) = 0
	ba = Fn29574(m, h+16, h+8, ae)
	a = m.M
	bG = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ad
	if base.F64_gt(bG, d(0)) != 0 {
		goto M
	}
	af = -1
N:
	if ba != 0 {
		goto O
	}
	x = af
P:
	bb = *I(p.Add(a, v(u(l1))+8))
	bc = *I(p.Add(a, v(u(l1))+12))
	bd = i(*B(p.Add(a, v(u(l1))+32)))
	if bd != 0 {
		goto Q
	}
	be = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, be, l1+16)
	a = m.M
	bf = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bf)
Q:
	bg = *I(p.Add(a, v(u(l1))+16))
	bh = m.G0
	ag = 32
	j = bh - ag
	m.G0 = j
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8))) = 4607182418800017408
	ah = j + 24
	bH = Fn29585(m, bb, bc, bg, ah)
	a = m.M
	*D(p.Add(a, v(u(j))+16)) = bH
	*J(p.Add(a, v(u(j))+8)) = 0
	bi = Fn29574(m, j+16, j+8, ah)
	a = m.M
	bI = *D(p.Add(a, v(u(j))+16))
	m.G0 = j + ag
	if base.F64_gt(bI, d(0)) != 0 {
		goto R
	}
	ai = -1
S:
	if bi != 0 {
		goto T
	}
	F = ai
U:
	if E != 0 {
		goto i
	}
	if x != F {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
f:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if bk != 4 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bl != 3 {
		goto j
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bm != 1 {
		goto j
	}
	G = 0
	bn = Fn29551(m, l9)
	a = m.M
	if bn != 0 {
		n = G
		goto d
	}
	y = l9 + 8
	bo = Fn29550(m, y)
	a = m.M
	if bo != 0 {
		n = G
		goto d
	}
	bp = Fn29552(m, l9)
	a = m.M
	if bp == 0 {
		n = G
		goto d
	}
	bq = Fn29553(m, l9)
	a = m.M
	if bq != 0 {
		goto V
	}
	aj = 0
	ak = Fn29522(m, y)
	a = m.M
	br = Fn29526(m, y)
	a = m.M
	if ak != aj-br {
		n = aj
		goto d
	}
	if ak != 0 {
		n = 1
		goto d
	}
V:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 12, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	bu = Fn29554(m, y)
	a = m.M
	bv = Fn29555(m, bs, bt, bu)
	a = m.M
	n = base.B2i32(bv == -1)
d:
	if n != 0 {
		goto a
	}
j:
	*I(p.Add(a, u(l11))) = 3
	am = 1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 32, 4)))
	if u(am) < u(bw) {
		goto W
	}
	an = 2
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = an
	goto a
I:
	ac = 1
	goto J
K:
	E = 0
	goto L
M:
	af = 1
	goto N
O:
	x = 0
	goto P
R:
	ai = 1
	goto S
T:
	F = 0
	goto U
i:
	if F*x == -1 {
		goto Y
	}
	if E == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Y:
	if x == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
W:
	an = am
	goto X
}
func Fn29633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var q, ao, k, H, r, ap, aq, ar, as, at, au, av, K, c, L, aw i
	var N, z, ax, ay, az, aA, O, e, P, aB, Q, t, aC, aD, aE, aF i
	var aG, aH, aI, R, f, S, aJ, T, A, aK, aL, aM, aN, C, aO, w i
	var aP, aQ, aR, U, V, aS, W, aT, aU, aV, aW, l, X, aX, Y, Z i
	var s, aY, aZ, a0, a1, a2, a3, a4, aa, g, ab, a5, ac, E, a6, a7 i
	var a8, a9, ad, h, ae, ba, af, x, bb, bc, bd, be, bf, bg, bh, ag i
	var j, ah, bi, ai, F, bj, bk, bl, bm, G, bn, y, bo, bp, bq, aj i
	var ak, br, al, bs, bt, bu, bv, n, am, bw, an, o i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI d
	q = 0
	ao = m.G0
	k = ao - 16
	m.G0 = k
	if l4 != 0 {
		o = q
		goto b
	}
	if l5 != 0 {
		o = q
		goto b
	}
	if l2 == 0 {
		goto k
	}
	if l6 == 0 {
		goto l
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = H
a:
	o = 1
b:
	m.G0 = k + 16
	return o
k:
	if l3 == 0 {
		o = q
		goto b
	}
	if l6 == 0 {
		goto m
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Z
	goto a
l:
	if l7 == 0 {
		o = q
		goto b
	}
	r = k + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aq != 0 {
		goto n
	}
	ar = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, ar, l1+16)
	a = m.M
	as = 1
	*B(p.Add(a, v(u(l1))+32)) = b(as)
n:
	at = *I(p.Add(a, v(u(l1))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	av = m.G0
	K = 32
	c = av - K
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	L = c + 24
	bx = Fn29585(m, ap, at, au, L)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = bx
	*J(p.Add(a, v(u(c))+8)) = 0
	aw = Fn29574(m, c+16, c+8, L)
	a = m.M
	by = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + K
	if base.F64_gt(by, d(0)) != 0 {
		goto o
	}
	N = -1
p:
	if aw != 0 {
		goto q
	}
	z = N
r:
	ax = *I(p.Add(a, v(u(l1))+8))
	ay = *I(p.Add(a, v(u(l1))+12))
	az = *I(p.Add(a, v(u(l0))+12))
	aA = m.G0
	O = 32
	e = aA - O
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	P = e + 24
	bz = Fn29585(m, ax, ay, az, P)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = bz
	*J(p.Add(a, v(u(e))+8)) = 0
	aB = Fn29574(m, e+16, e+8, P)
	a = m.M
	bA = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + O
	if base.F64_gt(bA, d(0)) != 0 {
		goto s
	}
	Q = -1
t:
	if aB != 0 {
		goto u
	}
	t = Q
v:
	aC = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	aE = i(*B(p.Add(a, v(u(l1))+32)))
	if aE != 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, aF, l1+16)
	a = m.M
	aG = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aG)
w:
	aH = *I(p.Add(a, v(u(l1))+16))
	aI = m.G0
	R = 32
	f = aI - R
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	S = f + 24
	bB = Fn29585(m, aC, aD, aH, S)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bB
	*J(p.Add(a, v(u(f))+8)) = 0
	aJ = Fn29574(m, f+16, f+8, S)
	a = m.M
	bC = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + R
	if base.F64_gt(bC, d(0)) != 0 {
		goto x
	}
	T = -1
y:
	if aJ != 0 {
		goto z
	}
	A = T
A:
	if z != 0 {
		goto g
	}
	if t != A {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 17179869188
e:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aK != 4 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aL != 4 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aM != 1 {
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aN != 1 {
		goto h
	}
	C = 0
	aO = Fn29553(m, l9)
	a = m.M
	if aO != 0 {
		l = C
		goto c
	}
	w = l9 + 8
	aP = Fn29524(m, w)
	a = m.M
	if aP != 0 {
		l = C
		goto c
	}
	aQ = Fn29556(m, l9)
	a = m.M
	if aQ == 0 {
		l = C
		goto c
	}
	aR = Fn29551(m, l9)
	a = m.M
	if aR != 0 {
		goto B
	}
	U = 0
	V = Fn29523(m, w)
	a = m.M
	aS = Fn29525(m, w)
	a = m.M
	if V != U-aS {
		l = U
		goto c
	}
	if V != 0 {
		l = 1
		goto c
	}
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 16, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aV = Fn29557(m, w)
	a = m.M
	aW = Fn29555(m, aT, aU, aV)
	a = m.M
	l = base.B2i32(aW == -1)
c:
	if l != 0 {
		goto a
	}
h:
	X = 2
	*I(p.Add(a, u(l11))) = X
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 185, 1))))
	if aX != 0 {
		goto C
	}
	Y = X
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Y
	goto a
o:
	N = 1
	goto p
q:
	z = 0
	goto r
s:
	Q = 1
	goto t
u:
	t = 0
	goto v
x:
	T = 1
	goto y
z:
	A = 0
	goto A
g:
	if A*t == -1 {
		goto E
	}
	if z == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
E:
	if t == -1 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
C:
	Y = 1
	goto D
m:
	if l7 == 0 {
		o = q
		goto b
	}
	s = k + 8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aZ != 0 {
		goto H
	}
	a0 = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, a0, l1+16)
	a = m.M
	a1 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a1)
H:
	a2 = *I(p.Add(a, v(u(l1))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a4 = m.G0
	aa = 32
	g = a4 - aa
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
	ab = g + 24
	bD = Fn29585(m, aY, a2, a3, ab)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = bD
	*J(p.Add(a, v(u(g))+8)) = 0
	a5 = Fn29574(m, g+16, g+8, ab)
	a = m.M
	bE = *D(p.Add(a, v(u(g))+16))
	m.G0 = g + aa
	if base.F64_gt(bE, d(0)) != 0 {
		goto I
	}
	ac = -1
J:
	if a5 != 0 {
		goto K
	}
	E = ac
L:
	a6 = *I(p.Add(a, v(u(l1))+8))
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = *I(p.Add(a, v(u(l0))+8))
	a9 = m.G0
	ad = 32
	h = a9 - ad
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ae = h + 24
	bF = Fn29585(m, a6, a7, a8, ae)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bF
	*J(p.Add(a, v(u(h))+8)) = 0
	ba = Fn29574(m, h+16, h+8, ae)
	a = m.M
	bG = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ad
	if base.F64_gt(bG, d(0)) != 0 {
		goto M
	}
	af = -1
N:
	if ba != 0 {
		goto O
	}
	x = af
P:
	bb = *I(p.Add(a, v(u(l1))+8))
	bc = *I(p.Add(a, v(u(l1))+12))
	bd = i(*B(p.Add(a, v(u(l1))+32)))
	if bd != 0 {
		goto Q
	}
	be = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, be, l1+16)
	a = m.M
	bf = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bf)
Q:
	bg = *I(p.Add(a, v(u(l1))+16))
	bh = m.G0
	ag = 32
	j = bh - ag
	m.G0 = j
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8))) = 4607182418800017408
	ah = j + 24
	bH = Fn29585(m, bb, bc, bg, ah)
	a = m.M
	*D(p.Add(a, v(u(j))+16)) = bH
	*J(p.Add(a, v(u(j))+8)) = 0
	bi = Fn29574(m, j+16, j+8, ah)
	a = m.M
	bI = *D(p.Add(a, v(u(j))+16))
	m.G0 = j + ag
	if base.F64_gt(bI, d(0)) != 0 {
		goto R
	}
	ai = -1
S:
	if bi != 0 {
		goto T
	}
	F = ai
U:
	if E != 0 {
		goto i
	}
	if x != F {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
f:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if bk != 4 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bl != 3 {
		goto j
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bm != 1 {
		goto j
	}
	G = 0
	bn = Fn29553(m, l9)
	a = m.M
	if bn != 0 {
		n = G
		goto d
	}
	y = l9 + 8
	bo = Fn29524(m, y)
	a = m.M
	if bo != 0 {
		n = G
		goto d
	}
	bp = Fn29556(m, l9)
	a = m.M
	if bp == 0 {
		n = G
		goto d
	}
	bq = Fn29551(m, l9)
	a = m.M
	if bq != 0 {
		goto V
	}
	aj = 0
	ak = Fn29523(m, y)
	a = m.M
	br = Fn29525(m, y)
	a = m.M
	if ak != aj-br {
		n = aj
		goto d
	}
	if ak != 0 {
		n = 1
		goto d
	}
V:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 16, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	bu = Fn29557(m, y)
	a = m.M
	bv = Fn29555(m, bs, bt, bu)
	a = m.M
	n = base.B2i32(bv == -1)
d:
	if n != 0 {
		goto a
	}
j:
	*I(p.Add(a, u(l11))) = 3
	am = 1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 32, 4)))
	if u(am) < u(bw) {
		goto W
	}
	an = 2
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = an
	goto a
I:
	ac = 1
	goto J
K:
	E = 0
	goto L
M:
	af = 1
	goto N
O:
	x = 0
	goto P
R:
	ai = 1
	goto S
T:
	F = 0
	goto U
i:
	if F*x == -1 {
		goto Y
	}
	if E == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Y:
	if x == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
W:
	an = am
	goto X
}
func Fn29634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var q, ao, k, H, r, ap, aq, ar, as, at, au, av, K, c, L, aw i
	var N, z, ax, ay, az, aA, O, e, P, aB, Q, t, aC, aD, aE, aF i
	var aG, aH, aI, R, f, S, aJ, T, A, aK, aL, aM, aN, C, aO, w i
	var aP, aQ, aR, U, V, aS, W, aT, aU, aV, aW, l, X, aX, Y, Z i
	var s, aY, aZ, a0, a1, a2, a3, a4, aa, g, ab, a5, ac, E, a6, a7 i
	var a8, a9, ad, h, ae, ba, af, x, bb, bc, bd, be, bf, bg, bh, ag i
	var j, ah, bi, ai, F, bj, bk, bl, bm, G, bn, y, bo, bp, bq, aj i
	var ak, br, al, bs, bt, bu, bv, n, am, bw, an, o i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI d
	q = 0
	ao = m.G0
	k = ao - 16
	m.G0 = k
	if l4 != 0 {
		o = q
		goto b
	}
	if l5 != 0 {
		o = q
		goto b
	}
	if l2 == 0 {
		goto k
	}
	if l6 == 0 {
		goto l
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = H
a:
	o = 1
b:
	m.G0 = k + 16
	return o
k:
	if l3 == 0 {
		o = q
		goto b
	}
	if l6 == 0 {
		goto m
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Z
	goto a
l:
	if l7 == 0 {
		o = q
		goto b
	}
	r = k + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aq != 0 {
		goto n
	}
	ar = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, ar, l1+16)
	a = m.M
	as = 1
	*B(p.Add(a, v(u(l1))+32)) = b(as)
n:
	at = *I(p.Add(a, v(u(l1))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	av = m.G0
	K = 32
	c = av - K
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	L = c + 24
	bx = Fn29585(m, ap, at, au, L)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = bx
	*J(p.Add(a, v(u(c))+8)) = 0
	aw = Fn29574(m, c+16, c+8, L)
	a = m.M
	by = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + K
	if base.F64_gt(by, d(0)) != 0 {
		goto o
	}
	N = -1
p:
	if aw != 0 {
		goto q
	}
	z = N
r:
	ax = *I(p.Add(a, v(u(l1))+8))
	ay = *I(p.Add(a, v(u(l1))+12))
	az = *I(p.Add(a, v(u(l0))+12))
	aA = m.G0
	O = 32
	e = aA - O
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	P = e + 24
	bz = Fn29585(m, ax, ay, az, P)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = bz
	*J(p.Add(a, v(u(e))+8)) = 0
	aB = Fn29574(m, e+16, e+8, P)
	a = m.M
	bA = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + O
	if base.F64_gt(bA, d(0)) != 0 {
		goto s
	}
	Q = -1
t:
	if aB != 0 {
		goto u
	}
	t = Q
v:
	aC = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	aE = i(*B(p.Add(a, v(u(l1))+32)))
	if aE != 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, aF, l1+16)
	a = m.M
	aG = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aG)
w:
	aH = *I(p.Add(a, v(u(l1))+16))
	aI = m.G0
	R = 32
	f = aI - R
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	S = f + 24
	bB = Fn29585(m, aC, aD, aH, S)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bB
	*J(p.Add(a, v(u(f))+8)) = 0
	aJ = Fn29574(m, f+16, f+8, S)
	a = m.M
	bC = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + R
	if base.F64_gt(bC, d(0)) != 0 {
		goto x
	}
	T = -1
y:
	if aJ != 0 {
		goto z
	}
	A = T
A:
	if z != 0 {
		goto g
	}
	if t != A {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 17179869188
e:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aK != 4 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aL != 4 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aM != 1 {
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aN != 1 {
		goto h
	}
	C = 0
	aO = Fn29551(m, l9)
	a = m.M
	if aO != 0 {
		l = C
		goto c
	}
	w = l9 + 8
	aP = Fn29550(m, w)
	a = m.M
	if aP != 0 {
		l = C
		goto c
	}
	aQ = Fn29552(m, l9)
	a = m.M
	if aQ == 0 {
		l = C
		goto c
	}
	aR = Fn29553(m, l9)
	a = m.M
	if aR != 0 {
		goto B
	}
	U = 0
	V = Fn29522(m, w)
	a = m.M
	aS = Fn29526(m, w)
	a = m.M
	if V != U-aS {
		l = U
		goto c
	}
	if V != 0 {
		l = 1
		goto c
	}
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aV = Fn29554(m, w)
	a = m.M
	aW = Fn29555(m, aT, aU, aV)
	a = m.M
	l = base.B2i32(aW == -1)
c:
	if l != 0 {
		goto a
	}
h:
	X = 2
	*I(p.Add(a, u(l11))) = X
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 185, 1))))
	if aX != 0 {
		goto C
	}
	Y = X
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Y
	goto a
o:
	N = 1
	goto p
q:
	z = 0
	goto r
s:
	Q = 1
	goto t
u:
	t = 0
	goto v
x:
	T = 1
	goto y
z:
	A = 0
	goto A
g:
	if A*t == -1 {
		goto E
	}
	if z == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
E:
	if t == -1 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 8589934593
	goto e
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4294967298
	goto e
C:
	Y = 1
	goto D
m:
	if l7 == 0 {
		o = q
		goto b
	}
	s = k + 8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aZ != 0 {
		goto H
	}
	a0 = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, a0, l1+16)
	a = m.M
	a1 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a1)
H:
	a2 = *I(p.Add(a, v(u(l1))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a4 = m.G0
	aa = 32
	g = a4 - aa
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
	ab = g + 24
	bD = Fn29585(m, aY, a2, a3, ab)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = bD
	*J(p.Add(a, v(u(g))+8)) = 0
	a5 = Fn29574(m, g+16, g+8, ab)
	a = m.M
	bE = *D(p.Add(a, v(u(g))+16))
	m.G0 = g + aa
	if base.F64_gt(bE, d(0)) != 0 {
		goto I
	}
	ac = -1
J:
	if a5 != 0 {
		goto K
	}
	E = ac
L:
	a6 = *I(p.Add(a, v(u(l1))+8))
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = *I(p.Add(a, v(u(l0))+8))
	a9 = m.G0
	ad = 32
	h = a9 - ad
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ae = h + 24
	bF = Fn29585(m, a6, a7, a8, ae)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bF
	*J(p.Add(a, v(u(h))+8)) = 0
	ba = Fn29574(m, h+16, h+8, ae)
	a = m.M
	bG = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ad
	if base.F64_gt(bG, d(0)) != 0 {
		goto M
	}
	af = -1
N:
	if ba != 0 {
		goto O
	}
	x = af
P:
	bb = *I(p.Add(a, v(u(l1))+8))
	bc = *I(p.Add(a, v(u(l1))+12))
	bd = i(*B(p.Add(a, v(u(l1))+32)))
	if bd != 0 {
		goto Q
	}
	be = *I(p.Add(a, v(u(l1))+12))
	Fn29650(m, l1, be, l1+16)
	a = m.M
	bf = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bf)
Q:
	bg = *I(p.Add(a, v(u(l1))+16))
	bh = m.G0
	ag = 32
	j = bh - ag
	m.G0 = j
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8))) = 4607182418800017408
	ah = j + 24
	bH = Fn29585(m, bb, bc, bg, ah)
	a = m.M
	*D(p.Add(a, v(u(j))+16)) = bH
	*J(p.Add(a, v(u(j))+8)) = 0
	bi = Fn29574(m, j+16, j+8, ah)
	a = m.M
	bI = *D(p.Add(a, v(u(j))+16))
	m.G0 = j + ag
	if base.F64_gt(bI, d(0)) != 0 {
		goto R
	}
	ai = -1
S:
	if bi != 0 {
		goto T
	}
	F = ai
U:
	if E != 0 {
		goto i
	}
	if x != F {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
f:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if bk != 4 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bl != 3 {
		goto j
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bm != 1 {
		goto j
	}
	G = 0
	bn = Fn29551(m, l9)
	a = m.M
	if bn != 0 {
		n = G
		goto d
	}
	y = l9 + 8
	bo = Fn29550(m, y)
	a = m.M
	if bo != 0 {
		n = G
		goto d
	}
	bp = Fn29552(m, l9)
	a = m.M
	if bp == 0 {
		n = G
		goto d
	}
	bq = Fn29553(m, l9)
	a = m.M
	if bq != 0 {
		goto V
	}
	aj = 0
	ak = Fn29522(m, y)
	a = m.M
	br = Fn29526(m, y)
	a = m.M
	if ak != aj-br {
		n = aj
		goto d
	}
	if ak != 0 {
		n = 1
		goto d
	}
V:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 12, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	bu = Fn29554(m, y)
	a = m.M
	bv = Fn29555(m, bs, bt, bu)
	a = m.M
	n = base.B2i32(bv == -1)
d:
	if n != 0 {
		goto a
	}
j:
	*I(p.Add(a, u(l11))) = 3
	am = 1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 32, 4)))
	if u(am) < u(bw) {
		goto W
	}
	an = 2
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = an
	goto a
I:
	ac = 1
	goto J
K:
	E = 0
	goto L
M:
	af = 1
	goto N
O:
	x = 0
	goto P
R:
	ai = 1
	goto S
T:
	F = 0
	goto U
i:
	if F*x == -1 {
		goto Y
	}
	if E == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Y:
	if x == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto f
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto f
W:
	an = am
	goto X
}
func Fn30803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn30836(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn30838(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn31054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn31055(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn31056(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn31074(m *base.Module, l0 int32) {
	a := m.M
	var X, b, k, l, n, o, Y, Z, q, r, aa, ab, s, t, ac, ad i
	var w, x, y, ae, af, ag, e, h, j, c, z, A, ah, B, f, ai i
	var C, g, E, F, G, aj, H, J, K, L, ak, N, O, al, P, Q i
	var am, an, R, ao, S, T, ap, U, aq, V, ar, W d
	X = m.G0
	b = X - 16
	m.G0 = b
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = l + i(u(n)>>2)&1073741820
	Y = *I(p.Add(a, v(u(l0))+8))
	if Y != l {
		goto b
	}
	q = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = q
	*I(p.Add(a, u(k))) = o
	r = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, v(u(l0))+16))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = aa + ab
	t = r + i(u(s)>>2)&1073741820
	ac = *I(p.Add(a, v(u(l0))+8))
	if ac != r {
		goto d
	}
	w = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = w
	*I(p.Add(a, u(b))) = t
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	af = *I(p.Add(a, v(u(b))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = ae
	h = ag
f:
	j = 0
g:
	c = h + j
	if c == af {
		goto h
	}
	z = c + 88
	am = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if base.F64_ne(am, d(0)) != 0 {
		goto a
	}
	A = c + 192
	an = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_ne(an, d(0)) != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	if B == -1 {
		goto i
	}
	f = B
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	if C == -1 {
		goto k
	}
	g = C
l:
	if f == g {
		goto a
	}
	if g|f < 0 {
		goto a
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	E = y + f
	F = 2
	G = 1073741820
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(E)>>(uint(F)%32))&G)), 0, 4)))
	H = 15
	J = 248
	K = aj + E&H*J
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	S = base.F64_sub(R, ao)
	T = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	U = base.F64_sub(T, ap)
	*D(p.Add(a, u(z))) = base.F64_add(base.F64_mul(S, S), base.F64_mul(U, U))
	L = y + g
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(L)>>(uint(F)%32))&G)), 0, 4)))
	N = ak + L&H*J
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	V = base.F64_sub(R, aq)
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	W = base.F64_sub(T, ar)
	*D(p.Add(a, u(A))) = base.F64_add(base.F64_mul(V, V), base.F64_mul(W, W))
a:
	O = 248
	*I(p.Add(a, v(u(b))+12)) = c + O
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = j + O
	if 3968-h+al != P {
		j = P
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = Q
	e = e + 4
	h = Q
	goto f
b:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = Z + n&15*248
	goto c
d:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = ad + s&15*248
	goto e
h:
	m.G0 = b + 16
	return
i:
	f = ah
	goto j
k:
	g = ai
	goto l
}
func Fn31112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn31114(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn31115(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn31542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, T, b, U, V, W, X, G, c, Y, g, aA, r, aB, aC, x i
	var aD, aE, y, aF, aG, Z, aH, aI, aa, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, H, aR, aS, ab, aT, h, ac, ad, e, ae, aU, s, aV, aW, z i
	var aX, aY, A, aZ, a0, af, a1, a2, ag, a3, a4, a5, a6, a7, a8, a9 i
	var ba, K, bb, bc, ah, bd, n, ai, aj, B, L, q, N, O, P, ak i
	var al, am, an, Q, d, ao, k, be, t, bf, bg, C, bh, bi, D, bj i
	var bk, ap, bl, bm, aq, bn, bo, bp, bq, br, bs, bt, bu, R, bv, bw i
	var ar, bx, l, as, at, f, au, by, w, bz, bA, E, bB, bC, F, bD i
	var bE, av, bF, bG, aw, bH, bI, bJ, bK, bL, bM, bN, bO, S, bP, bQ i
	var ax, bR, o, ay i
	var bS, bT, bU, bV, bW, bX j
	az = m.G0
	T = 80
	b = az - T
	m.G0 = b
	U = base.I32_div_s(l3-l0, T)
	if l2 < 2 {
		goto e
	}
	V = i(u(l2+-2) >> 1)
	if V < U {
		goto e
	}
	W = 1
	X = U << (uint(W) % 32)
	G = X | W
	c = l0 + G*80
	Y = X + 2
	if l2 <= Y {
		e = c
		ae = G
		goto j
	}
	g = c + 80
	aA = m.G0
	r = aA - 16
	m.G0 = r
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = Fn29558(m, aB, aC, c)
	a = m.M
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, v(u(l1))+4))
	y = Fn29558(m, aD, aE, g)
	a = m.M
	if x|y != 0 {
		goto k
	}
	aF = *I(p.Add(a, u(l1)))
	aG = *I(p.Add(a, v(u(l1))+4))
	Z = Fn29555(m, aF, aG, c)
	a = m.M
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, v(u(l1))+4))
	aa = Fn29555(m, aH, aI, g)
	a = m.M
	if Z == aa {
		goto l
	}
	h = base.B2i32(Z < aa)
a:
	m.G0 = r + 16
	if h != 0 {
		goto m
	}
	ac = c
n:
	if h != 0 {
		goto o
	}
	ad = G
p:
	e = ac
	ae = ad
j:
	aU = m.G0
	s = aU - 16
	m.G0 = s
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn29558(m, aV, aW, e)
	a = m.M
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+4))
	A = Fn29558(m, aX, aY, l3)
	a = m.M
	if z|A != 0 {
		goto q
	}
	aZ = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+4))
	af = Fn29555(m, aZ, a0, e)
	a = m.M
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, v(u(l1))+4))
	ag = Fn29555(m, a1, a2, l3)
	a = m.M
	if af == ag {
		goto r
	}
	n = base.B2i32(af < ag)
b:
	m.G0 = s + 16
	if n != 0 {
		goto e
	}
	ai = 16
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(l3+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+ai)), 0, 8))) = bS
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bT
	aj = b + 24
	base.MemoryCopy(m, aj, l3+24, i(52))
	L = l3
	N = e
	P = ae
	B = L
	q = N
	O = P
s:
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8))) = bU
	ak = 16
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(q+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B+ak)), 0, 8))) = bV
	al = q + 24
	base.MemoryCopy(m, B+24, al, i(52))
	if V < O {
		goto t
	}
	am = 1
	an = O << (uint(am) % 32)
	Q = an | am
	d = l0 + Q*80
	ao = an + 2
	if l2 <= ao {
		f = d
		au = Q
		goto u
	}
	k = d + 80
	be = m.G0
	t = be - 16
	m.G0 = t
	bf = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, v(u(l1))+4))
	C = Fn29558(m, bf, bg, d)
	a = m.M
	bh = *I(p.Add(a, u(l1)))
	bi = *I(p.Add(a, v(u(l1))+4))
	D = Fn29558(m, bh, bi, k)
	a = m.M
	if C|D != 0 {
		goto v
	}
	bj = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, v(u(l1))+4))
	ap = Fn29555(m, bj, bk, d)
	a = m.M
	bl = *I(p.Add(a, u(l1)))
	bm = *I(p.Add(a, v(u(l1))+4))
	aq = Fn29555(m, bl, bm, k)
	a = m.M
	if ap == aq {
		goto w
	}
	l = base.B2i32(ap < aq)
c:
	m.G0 = t + 16
	if l != 0 {
		goto x
	}
	as = d
y:
	if l != 0 {
		goto z
	}
	at = Q
A:
	f = as
	au = at
u:
	by = m.G0
	w = by - 16
	m.G0 = w
	bz = *I(p.Add(a, u(l1)))
	bA = *I(p.Add(a, v(u(l1))+4))
	E = Fn29558(m, bz, bA, f)
	a = m.M
	bB = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, v(u(l1))+4))
	F = Fn29558(m, bB, bC, b)
	a = m.M
	if E|F != 0 {
		goto B
	}
	bD = *I(p.Add(a, u(l1)))
	bE = *I(p.Add(a, v(u(l1))+4))
	av = Fn29555(m, bD, bE, f)
	a = m.M
	bF = *I(p.Add(a, u(l1)))
	bG = *I(p.Add(a, v(u(l1))+4))
	aw = Fn29555(m, bF, bG, b)
	a = m.M
	if av == aw {
		goto C
	}
	o = base.B2i32(av < aw)
d:
	m.G0 = w + 16
	if o == 0 {
		L = q
		N = f
		P = au
		B = L
		q = N
		O = P
		goto s
	}
t:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = bW
	ay = 16
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(b+ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ay)), 0, 8))) = bX
	base.MemoryCopy(m, al, aj, i(52))
e:
	m.G0 = b + 80
	return
k:
	if x != 0 {
		goto f
	}
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, v(u(l1))+4))
	aM = Fn29555(m, aK, aL, c)
	a = m.M
	if aM != -1 {
		goto f
	}
	h = 1
	goto a
l:
	aJ = Fn31539(m, r+15, c, g)
	a = m.M
	h = aJ
	goto a
f:
	if y != 0 {
		goto D
	}
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+4))
	aP = Fn29555(m, aN, aO, g)
	a = m.M
	if aP == -1 {
		h = 0
		goto a
	}
D:
	if x != y {
		h = base.B2i32(x < y)
		goto a
	}
	aQ = *I(p.Add(a, v(u(l1))+4))
	H = Fn29558(m, aQ, c, g)
	a = m.M
	if H == 0 {
		aR = Fn31539(m, r+15, c, g)
		a = m.M
		h = aR
		goto a
	}
	aS = *I(p.Add(a, v(u(l1))+4))
	ab = Fn29558(m, aS, g, c)
	a = m.M
	if H != 0-ab {
		aT = Fn31539(m, r+15, c, g)
		a = m.M
		h = aT
		goto a
	}
	h = base.B2i32(ab < H)
	goto a
m:
	ac = g
	goto n
o:
	ad = Y
	goto p
q:
	if z != 0 {
		goto g
	}
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, v(u(l1))+4))
	a6 = Fn29555(m, a4, a5, e)
	a = m.M
	if a6 != -1 {
		goto g
	}
	n = 1
	goto b
r:
	a3 = Fn31539(m, s+15, e, l3)
	a = m.M
	n = a3
	goto b
g:
	if A != 0 {
		goto E
	}
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, v(u(l1))+4))
	a9 = Fn29555(m, a7, a8, l3)
	a = m.M
	if a9 == -1 {
		n = 0
		goto b
	}
E:
	if z != A {
		n = base.B2i32(z < A)
		goto b
	}
	ba = *I(p.Add(a, v(u(l1))+4))
	K = Fn29558(m, ba, e, l3)
	a = m.M
	if K == 0 {
		bb = Fn31539(m, s+15, e, l3)
		a = m.M
		n = bb
		goto b
	}
	bc = *I(p.Add(a, v(u(l1))+4))
	ah = Fn29558(m, bc, l3, e)
	a = m.M
	if K != 0-ah {
		bd = Fn31539(m, s+15, e, l3)
		a = m.M
		n = bd
		goto b
	}
	n = base.B2i32(ah < K)
	goto b
v:
	if C != 0 {
		goto h
	}
	bo = *I(p.Add(a, u(l1)))
	bp = *I(p.Add(a, v(u(l1))+4))
	bq = Fn29555(m, bo, bp, d)
	a = m.M
	if bq != -1 {
		goto h
	}
	l = 1
	goto c
w:
	bn = Fn31539(m, t+15, d, k)
	a = m.M
	l = bn
	goto c
h:
	if D != 0 {
		goto F
	}
	br = *I(p.Add(a, u(l1)))
	bs = *I(p.Add(a, v(u(l1))+4))
	bt = Fn29555(m, br, bs, k)
	a = m.M
	if bt == -1 {
		l = 0
		goto c
	}
F:
	if C != D {
		l = base.B2i32(C < D)
		goto c
	}
	bu = *I(p.Add(a, v(u(l1))+4))
	R = Fn29558(m, bu, d, k)
	a = m.M
	if R == 0 {
		bv = Fn31539(m, t+15, d, k)
		a = m.M
		l = bv
		goto c
	}
	bw = *I(p.Add(a, v(u(l1))+4))
	ar = Fn29558(m, bw, k, d)
	a = m.M
	if R != 0-ar {
		bx = Fn31539(m, t+15, d, k)
		a = m.M
		l = bx
		goto c
	}
	l = base.B2i32(ar < R)
	goto c
x:
	as = k
	goto y
z:
	at = ao
	goto A
B:
	if E != 0 {
		goto i
	}
	bI = *I(p.Add(a, u(l1)))
	bJ = *I(p.Add(a, v(u(l1))+4))
	bK = Fn29555(m, bI, bJ, f)
	a = m.M
	if bK != -1 {
		goto i
	}
	o = 1
	goto d
C:
	bH = Fn31539(m, w+15, f, b)
	a = m.M
	o = bH
	goto d
i:
	if F != 0 {
		goto G
	}
	bL = *I(p.Add(a, u(l1)))
	bM = *I(p.Add(a, v(u(l1))+4))
	bN = Fn29555(m, bL, bM, b)
	a = m.M
	if bN == -1 {
		o = 0
		goto d
	}
G:
	if E != F {
		o = base.B2i32(E < F)
		goto d
	}
	bO = *I(p.Add(a, v(u(l1))+4))
	S = Fn29558(m, bO, f, b)
	a = m.M
	if S == 0 {
		bP = Fn31539(m, w+15, f, b)
		a = m.M
		o = bP
		goto d
	}
	bQ = *I(p.Add(a, v(u(l1))+4))
	ax = Fn29558(m, bQ, b, f)
	a = m.M
	if S != 0-ax {
		bR = Fn31539(m, w+15, f, b)
		a = m.M
		o = bR
		goto d
	}
	o = base.B2i32(ax < S)
	goto d
}
func Fn31660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, h, j, N, c, y, O, P, f, z, k, l, n, Q, R i
	var S, d, o, q, r, T, A, e, U, V, W, C, X, D, E, Y i
	var F, s, g, G, H, Z, aa, ab, J, ac, t, w, ad, K, x i
	_, _ = V, aa
	L = m.G0
	b = L - 32
	m.G0 = b
	h = 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = N
e:
	y = base.B2i32(c == j+h)
	if c == j+h {
		x = y
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = P + f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(z)>>2)&1073741820)), 0, 4)))
	l = z & 15 * 248
	n = k + l
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))))
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if R != 2 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if S == 2 {
		x = y
		goto b
	}
f:
	d = 0
	o = k
	q = k
g:
	if d == 2 {
		goto c
	}
	r = o + l
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+100)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r+104)), 0, 4)))
	if A == -1 {
		goto h
	}
	e = A
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	case 1:
		goto k
	default:
	}
a:
	d = d + 1
	o = o + 104
	q = q + -104
	goto g
b:
	m.G0 = b + 32
	return x
l:
	x = 0
	goto b
c:
	J = *I(p.Add(a, v(u(c))+4))
	if J == 0 {
		goto m
	}
	ac = Fn31424(m, J)
	a = m.M
	K = ac
n:
	c = K
	goto e
h:
	e = T
	goto i
k:
	C = q + l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C+204)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+208)), 0, 4)))
	if D == -1 {
		goto o
	}
	E = D
p:
	if e == E {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	s = Y + 4
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if g != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	Z = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+20)) = Z
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	aa = Fn31663(m, l0+16, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto s
	}
	goto a
j:
	if e == f {
		goto l
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	V = Fn31663(m, l0+h, b+12)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto a
	}
s:
	return 0
o:
	E = X
	goto p
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if F < G {
		s = g
		goto d
	}
	if !(G < F) {
		H = 1
		goto r
	}
	s = g + 4
	goto d
m:
	t = c
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t != ad {
		t = w
		goto t
	}
	K = w
	goto n
}
func Fn31949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn31950(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn31951(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn32189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, b, G, ax, H, n, ay, az, aA, K, o, aB, aC, x, aD, q i
	var aE, aF, L, N, O, P, Q, R, g, S, h, aG, c, aH, T, aI i
	var U, aJ, V, W, X, Y, Z, aa, r, t i
	var ab j
	var ac, ad, y, k, z, ae, A, aK, w, B, af, ag, C, ah, ai, E d
	var l, e, aj, f, aL, aM, ak, al, am, s, an, F, ao, ap, aN, aq d
	var ar, as, aO, aP, aQ, at, au, av d
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ab
	*J(p.Add(a, v(u(b))+24)) = ab
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	ad = *D(p.Add(a, v(u(l2))+8))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(y, k) == 0 {
		goto d
	}
	z = base.F64_sub(ad, k)
	ae = base.F64_sub(y, k)
	A = base.F64_sub(ac, k)
e:
	*D(p.Add(a, v(u(b))+32)) = z
	*D(p.Add(a, v(u(b))+8)) = ae
	*D(p.Add(a, v(u(b))+16)) = A
	*I(p.Add(a, v(u(b))+4)) = 0
	G = 8
	ax = m.G0
	H = 16
	n = ax - H
	m.G0 = n
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.F64_convert_i32_s(ay)
	az = Fn29441(m, b+G, n+G, n+7)
	a = m.M
	m.G0 = n + H
	if az == 0 {
		af = z
		ag = A
		goto f
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	aA = m.G0
	K = 16
	o = aA - K
	m.G0 = o
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.F64_convert_i32_s(aB)
	aC = Fn29441(m, b+32, o+8, o+7)
	a = m.M
	m.G0 = o + K
	if aC == 0 {
		goto g
	}
	*J(p.Add(a, v(u(b))+32)) = -4616189618054758400
g:
	*I(p.Add(a, v(u(b))+4)) = 0
	x = 16
	aD = m.G0
	q = aD - x
	m.G0 = q
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = base.F64_convert_i32_s(aE)
	aF = Fn29441(m, b+x, q+8, q+7)
	a = m.M
	m.G0 = q + x
	if aF != 0 {
		goto h
	}
	aK = *D(p.Add(a, v(u(b))+16))
	w = aK
i:
	L = 1
	B = *D(p.Add(a, v(u(b))+32))
	if base.F64_lt(B, d(0)) != 0 {
		goto j
	}
	N = 0
k:
	if base.F64_gt(B, d(0)) != 0 {
		goto l
	}
	O = N
m:
	if base.F64_lt(w, d(0)) != 0 {
		goto n
	}
	P = 0
o:
	if base.F64_gt(w, d(0)) != 0 {
		goto p
	}
	Q = P
q:
	if 0 < O*Q {
		t = L
		goto b
	}
	af = B
	ag = w
f:
	R = 1
	C = *D(p.Add(a, v(u(b))+8))
	if base.F64_gt(af, C) != 0 {
		t = R
		goto b
	}
	if base.F64_lt(ag, d(0)) != 0 {
		t = R
		goto b
	}
	*D(p.Add(a, v(u(b))+40)) = C
	*D(p.Add(a, v(u(b))+24)) = C
	g = b + 32
	S = 16
	h = b + S
	aG = m.G0
	c = aG - S
	m.G0 = c
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	ai = *D(p.Add(a, v(u(l2))+16))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ge(E, l) == 0 {
		goto r
	}
	e = base.F64_sub(ai, l)
	aj = base.F64_sub(E, l)
	f = base.F64_sub(ah, l)
s:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aj
	*I(p.Add(a, v(u(c))+4)) = 0
	aH = Fn32190(m, c+8, c+4)
	a = m.M
	if aH != 0 {
		goto t
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	al = aL
u:
	aa = 1
	am = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	s = *D(p.Add(a, v(u(c))+8))
	an = base.F64_mul(am, s)
	F = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_gt(an, base.F64_mul(f, F)) != 0 {
		r = aa
		goto a
	}
	ao = base.F64_mul(s, al)
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(ao, base.F64_mul(e, ap)) != 0 {
		r = aa
		goto a
	}
	if base.F64_gt(base.F64_mul(e, F), an) == 0 {
		aq = F
		ar = ap
		as = am
		goto v
	}
	*D(p.Add(a, v(u(g))+8)) = s
	*D(p.Add(a, u(g))) = e
	aN = *D(p.Add(a, v(u(h))+8))
	aq = s
	ar = aN
	as = e
v:
	if base.F64_lt(base.F64_mul(f, ar), ao) != 0 {
		goto w
	}
	aO = *D(p.Add(a, u(h)))
	at = aq
	au = aO
	av = as
x:
	r = base.F64_gt(av, at) | base.F64_lt(au, d(0))
a:
	m.G0 = c + 16
	t = r
b:
	m.G0 = b + 48
	return t
d:
	z = base.F64_sub(k, ac)
	ae = base.F64_sub(k, y)
	A = base.F64_sub(k, ad)
	goto e
h:
	*J(p.Add(a, v(u(b))+16)) = 4607182418800017408
	w = d(1)
	goto i
j:
	N = -1
	goto k
l:
	O = L
	goto m
n:
	P = -1
	goto o
p:
	Q = 1
	goto q
r:
	e = base.F64_sub(l, ah)
	aj = base.F64_sub(l, E)
	f = base.F64_sub(l, ai)
	goto s
c:
	r = 1
	goto a
t:
	T = 0
	*I(p.Add(a, v(u(c))+4)) = T
	aI = Fn32190(m, b+40, c+4)
	a = m.M
	if aI == T {
		goto y
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_gt(aM, f) != 0 {
		goto c
	}
y:
	U = 0
	*I(p.Add(a, u(c))) = U
	aJ = Fn32190(m, b+24, c)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if aJ == U {
		goto z
	}
	if base.F64_lt(ak, e) != 0 {
		goto c
	}
z:
	V = 1
	if base.F64_lt(f, d(0)) != 0 {
		goto A
	}
	W = 0
B:
	if base.F64_gt(f, d(0)) != 0 {
		goto C
	}
	X = W
D:
	if base.F64_lt(e, d(0)) != 0 {
		goto E
	}
	Y = 0
F:
	if base.F64_gt(e, d(0)) != 0 {
		goto G
	}
	Z = Y
H:
	if 0 < X*Z {
		r = V
		goto a
	}
	al = ak
	goto u
A:
	W = -1
	goto B
C:
	X = V
	goto D
E:
	Y = -1
	goto F
G:
	Z = 1
	goto H
w:
	*D(p.Add(a, v(u(h))+8)) = s
	*D(p.Add(a, u(h))) = f
	aP = *D(p.Add(a, v(u(g))+8))
	aQ = *D(p.Add(a, u(g)))
	at = aP
	au = f
	av = aQ
	goto x
}
func Fn32417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn32418(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn32419(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn32607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn32608(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn32609(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn32840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn32891(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn32893(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn33087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn33088(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn33089(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn33108(m *base.Module, l0 int32) {
	a := m.M
	var X, b, k, l, n, o, Y, Z, q, r, aa, ab, s, t, ac, ad i
	var w, x, y, ae, af, ag, e, h, j, c, z, A, ah, B, f, ai i
	var C, g, E, F, G, aj, H, J, K, L, ak, N, O, al, P, Q i
	var am, an, R, ao, S, T, ap, U, aq, V, ar, W d
	X = m.G0
	b = X - 16
	m.G0 = b
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = l + i(u(n)>>2)&1073741820
	Y = *I(p.Add(a, v(u(l0))+8))
	if Y != l {
		goto b
	}
	q = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = q
	*I(p.Add(a, u(k))) = o
	r = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, v(u(l0))+16))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = aa + ab
	t = r + i(u(s)>>2)&1073741820
	ac = *I(p.Add(a, v(u(l0))+8))
	if ac != r {
		goto d
	}
	w = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = w
	*I(p.Add(a, u(b))) = t
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	af = *I(p.Add(a, v(u(b))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = ae
	h = ag
f:
	j = 0
g:
	c = h + j
	if c == af {
		goto h
	}
	z = c + 88
	am = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if base.F64_ne(am, d(0)) != 0 {
		goto a
	}
	A = c + 192
	an = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_ne(an, d(0)) != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	if B == -1 {
		goto i
	}
	f = B
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	if C == -1 {
		goto k
	}
	g = C
l:
	if f == g {
		goto a
	}
	if g|f < 0 {
		goto a
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	E = y + f
	F = 2
	G = 1073741820
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(E)>>(uint(F)%32))&G)), 0, 4)))
	H = 15
	J = 248
	K = aj + E&H*J
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	S = base.F64_sub(R, ao)
	T = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	U = base.F64_sub(T, ap)
	*D(p.Add(a, u(z))) = base.F64_add(base.F64_mul(S, S), base.F64_mul(U, U))
	L = y + g
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(L)>>(uint(F)%32))&G)), 0, 4)))
	N = ak + L&H*J
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	V = base.F64_sub(R, aq)
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	W = base.F64_sub(T, ar)
	*D(p.Add(a, u(A))) = base.F64_add(base.F64_mul(V, V), base.F64_mul(W, W))
a:
	O = 248
	*I(p.Add(a, v(u(b))+12)) = c + O
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = j + O
	if 3968-h+al != P {
		j = P
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = Q
	e = e + 4
	h = Q
	goto f
b:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = Z + n&15*248
	goto c
d:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = ad + s&15*248
	goto e
h:
	m.G0 = b + 16
	return
i:
	f = ah
	goto j
k:
	g = ai
	goto l
}
func Fn33143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn33145(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn33146(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn33482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, s, b, t, w, x, y, g, d, z, A, B, W, C, D, h i
	var E, X, Y, F, G, e, k, c, l, n, o, H, K, L, N, q i
	var f, O, P, Q, Z, R, S, r, T, aa, ab, U i
	var ac, ad, ae, af, ag, ah j
	V = m.G0
	s = 80
	b = V - s
	m.G0 = b
	t = base.I32_div_s(l3-l0, s)
	if l2 < 2 {
		goto b
	}
	w = i(u(l2+-2) >> 1)
	if w < t {
		goto b
	}
	x = 1
	y = t << (uint(x) % 32)
	g = y | x
	d = l0 + g*80
	z = y + 2
	if l2 <= z {
		h = d
		E = g
		goto c
	}
	A = d + 80
	B = Fn33469(m, l1, d, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	C = d
e:
	if B != 0 {
		goto f
	}
	D = g
g:
	h = C
	E = D
c:
	X = Fn33469(m, l1, h, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	F = 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l3+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841392
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ad
	G = b + 24
	base.MemoryCopy(m, G, l3+24, i(52))
	k = l3
	l = h
	o = E
	e = k
	c = l
	n = o
h:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ae
	H = 16
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+H)), 0, 8))) = af
	K = c + 24
	base.MemoryCopy(m, e+24, K, i(52))
	if w < n {
		goto i
	}
	L = 1
	N = n << (uint(L) % 32)
	q = N | L
	f = l0 + q*80
	O = N + 2
	if l2 <= O {
		r = f
		T = q
		goto j
	}
	P = f + 80
	Q = Fn33469(m, l1, f, P)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	R = f
l:
	if Q != 0 {
		goto m
	}
	S = q
n:
	r = R
	T = S
j:
	aa = Fn33469(m, l1, r, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		k = c
		l = r
		o = T
		e = k
		c = l
		n = o
		goto h
	}
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ag
	U = 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ah
	base.MemoryCopy(m, K, G, i(52))
b:
	m.G0 = b + 80
	return
a:
	return
d:
	C = A
	goto e
f:
	D = z
	goto g
k:
	R = P
	goto l
m:
	S = O
	goto n
}
func Fn33595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, h, j, N, c, y, O, P, f, z, k, l, n, Q, R i
	var S, d, o, q, r, T, A, e, U, V, W, C, X, D, E, Y i
	var F, s, g, G, H, Z, aa, ab, J, ac, t, w, ad, K, x i
	_, _ = V, aa
	L = m.G0
	b = L - 32
	m.G0 = b
	h = 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = N
e:
	y = base.B2i32(c == j+h)
	if c == j+h {
		x = y
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = P + f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(z)>>2)&1073741820)), 0, 4)))
	l = z & 15 * 248
	n = k + l
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))))
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if R != 2 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if S == 2 {
		x = y
		goto b
	}
f:
	d = 0
	o = k
	q = k
g:
	if d == 2 {
		goto c
	}
	r = o + l
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+100)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r+104)), 0, 4)))
	if A == -1 {
		goto h
	}
	e = A
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	case 1:
		goto k
	default:
	}
a:
	d = d + 1
	o = o + 104
	q = q + -104
	goto g
b:
	m.G0 = b + 32
	return x
l:
	x = 0
	goto b
c:
	J = *I(p.Add(a, v(u(c))+4))
	if J == 0 {
		goto m
	}
	ac = Fn31424(m, J)
	a = m.M
	K = ac
n:
	c = K
	goto e
h:
	e = T
	goto i
k:
	C = q + l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C+204)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+208)), 0, 4)))
	if D == -1 {
		goto o
	}
	E = D
p:
	if e == E {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	s = Y + 4
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if g != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	Z = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+20)) = Z
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	aa = Fn33598(m, l0+16, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto s
	}
	goto a
j:
	if e == f {
		goto l
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	V = Fn33598(m, l0+h, b+12)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto a
	}
s:
	return 0
o:
	E = X
	goto p
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if F < G {
		s = g
		goto d
	}
	if !(G < F) {
		H = 1
		goto r
	}
	s = g + 4
	goto d
m:
	t = c
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t != ad {
		t = w
		goto t
	}
	K = w
	goto n
}
func Fn33899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn33900(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn33901(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn34405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn34406(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn34407(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn34591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn34592(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn34593(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn35574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, e, f, n, B, C, D, E, g, o, q, F, G, r, H i
	var K, L, s, N, O, P, Q, h, t, w, R, S, x, T, U, V i
	var y, c, d, k, W, l, X, Y, z i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao j
	var ap, aq, ar, as, at, au, av, aw j
	A = m.G0
	b = A - 144
	m.G0 = b
	base.MemoryCopy(m, b, l2, i(144))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	f = *I(p.Add(a, v(u(l4))+220))
	if f != 1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	D = Fn35580(m, l5)
	a = m.M
	E = Fn29558(m, B, C, D)
	a = m.M
	g = l4 + 32
	o = E + 1
	if 2 < u(o) {
		r = 3
		goto d
	}
	q = o << 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10845148, 4)))
	r = G
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = r
	z = 64
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l4+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	*J(p.Add(a, u(b))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 8)))
	*J(p.Add(a, v(u(b))+56)) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = ag
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35547(m, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	if e != 1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	P = Fn35579(m, l5)
	a = m.M
	Q = Fn29558(m, N, O, P)
	a = m.M
	h = l4 + 32
	t = Q + 1
	if 2 < u(t) {
		x = 3
		goto f
	}
	w = t << 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 10845148, 4)))
	x = S
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = x
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, u(b))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = ao
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35547(m, U, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
a:
	return
e:
	if f != 0 {
		goto g
	}
	if e == -1 {
		goto h
	}
g:
	if f != -1 {
		goto b
	}
	if e != 0 {
		goto b
	}
h:
	y = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = y
	*I(p.Add(a, v(u(b))+32)) = y
	c = l4 + 96
	d = l4 + 40
	k = 0
i:
	W = *I(p.Add(a, v(u(l4))+32))
	if u(W) <= u(k) {
		goto b
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = ap
	l = 8
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = av
	*I(p.Add(a, v(u(b))+16)) = 5
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(b))) = aw
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35547(m, X, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = c + 56
	d = d + 16
	k = k + 1
	goto i
}
func Fn35920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, e, f, n, C, D, E, F, g, o, q, G, H, r, K i
	var L, N, s, O, P, Q, R, h, t, w, S, T, x, U, V, W i
	var y, c, d, k, X, l, Y, Z, z, A i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	var aq, ar, as, at, au, av, aw, ax j
	B = m.G0
	b = B - 144
	m.G0 = b
	base.MemoryCopy(m, b, l2, i(144))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	f = *I(p.Add(a, v(u(l4))+244))
	if f != 1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	E = Fn30271(m, l5)
	a = m.M
	F = Fn30039(m, l5, C, D, E)
	a = m.M
	g = l4 + 56
	o = F + 1
	if 2 < u(o) {
		r = 3
		goto d
	}
	q = o << 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10845148, 4)))
	r = H
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = r
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	*J(p.Add(a, u(b))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 8)))
	*J(p.Add(a, v(u(b))+56)) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = ah
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35915(m, L, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	if e != 1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	Q = Fn30270(m, l5)
	a = m.M
	R = Fn30039(m, l5, O, P, Q)
	a = m.M
	h = l4 + 56
	t = R + 1
	if 2 < u(t) {
		x = 3
		goto f
	}
	w = t << 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 10845148, 4)))
	x = T
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = x
	z = 72
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, u(b))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = an
	A = 128
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 8))) = ap
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35915(m, V, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
a:
	return
e:
	if f != 0 {
		goto g
	}
	if e == -1 {
		goto h
	}
g:
	if f != -1 {
		goto b
	}
	if e != 0 {
		goto b
	}
h:
	y = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = y
	*I(p.Add(a, v(u(b))+32)) = y
	c = l4 + 120
	d = l4 + 64
	k = 0
i:
	X = *I(p.Add(a, v(u(l4))+56))
	if u(X) <= u(k) {
		goto b
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = aq
	l = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = aw
	*I(p.Add(a, v(u(b))+16)) = 5
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(b))) = ax
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35915(m, Y, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = c + 56
	d = d + 16
	k = k + 1
	goto i
}
func Fn36188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn36189(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn36190(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn36238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, h, j, N, c, y, O, P, f, z, k, l, n, Q, R i
	var S, d, o, q, r, T, A, e, U, V, W, C, X, D, E, Y i
	var F, s, g, G, H, Z, aa, ab, J, ac, t, w, ad, K, x i
	_, _ = V, aa
	L = m.G0
	b = L - 32
	m.G0 = b
	h = 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = N
e:
	y = base.B2i32(c == j+h)
	if c == j+h {
		x = y
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = P + f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(z)>>2)&1073741820)), 0, 4)))
	l = z & 15 * 248
	n = k + l
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))))
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if R != 1 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if S == 1 {
		x = y
		goto b
	}
f:
	d = 0
	o = k
	q = k
g:
	if d == 2 {
		goto c
	}
	r = o + l
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+100)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r+104)), 0, 4)))
	if A == -1 {
		goto h
	}
	e = A
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 4)))
	switch U + -1 {
	case 0, 3:
		goto j
	default:
	case 2:
		goto k
	}
a:
	d = d + 1
	o = o + 104
	q = q + -104
	goto g
b:
	m.G0 = b + 32
	return x
l:
	x = 0
	goto b
c:
	J = *I(p.Add(a, v(u(c))+4))
	if J == 0 {
		goto m
	}
	ac = Fn31424(m, J)
	a = m.M
	K = ac
n:
	c = K
	goto e
h:
	e = T
	goto i
k:
	C = q + l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C+204)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+208)), 0, 4)))
	if D == -1 {
		goto o
	}
	E = D
p:
	if e == E {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	s = Y + 4
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if g != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	Z = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+20)) = Z
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	aa = Fn36263(m, l0+16, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto s
	}
	goto a
j:
	if e == f {
		goto l
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	V = Fn36263(m, l0+h, b+12)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto a
	}
s:
	return 0
o:
	E = X
	goto p
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if F < G {
		s = g
		goto d
	}
	if !(G < F) {
		H = 1
		goto r
	}
	s = g + 4
	goto d
m:
	t = c
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t != ad {
		t = w
		goto t
	}
	K = w
	goto n
}
func Fn36258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, T, b, U, V, W, X, G, c, Y, g, aA, r, aB, aC, x i
	var aD, aE, y, aF, aG, Z, aH, aI, aa, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, H, aR, aS, ab, aT, h, ac, ad, e, ae, aU, s, aV, aW, z i
	var aX, aY, A, aZ, a0, af, a1, a2, ag, a3, a4, a5, a6, a7, a8, a9 i
	var ba, K, bb, bc, ah, bd, n, ai, aj, B, L, q, N, O, P, ak i
	var al, am, an, Q, d, ao, k, be, t, bf, bg, C, bh, bi, D, bj i
	var bk, ap, bl, bm, aq, bn, bo, bp, bq, br, bs, bt, bu, R, bv, bw i
	var ar, bx, l, as, at, f, au, by, w, bz, bA, E, bB, bC, F, bD i
	var bE, av, bF, bG, aw, bH, bI, bJ, bK, bL, bM, bN, bO, S, bP, bQ i
	var ax, bR, o, ay i
	var bS, bT, bU, bV, bW, bX j
	az = m.G0
	T = 80
	b = az - T
	m.G0 = b
	U = base.I32_div_s(l3-l0, T)
	if l2 < 2 {
		goto e
	}
	V = i(u(l2+-2) >> 1)
	if V < U {
		goto e
	}
	W = 1
	X = U << (uint(W) % 32)
	G = X | W
	c = l0 + G*80
	Y = X + 2
	if l2 <= Y {
		e = c
		ae = G
		goto j
	}
	g = c + 80
	aA = m.G0
	r = aA - 16
	m.G0 = r
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = Fn29558(m, aB, aC, c)
	a = m.M
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, v(u(l1))+4))
	y = Fn29558(m, aD, aE, g)
	a = m.M
	if x|y != 0 {
		goto k
	}
	aF = *I(p.Add(a, u(l1)))
	aG = *I(p.Add(a, v(u(l1))+4))
	Z = Fn29555(m, aF, aG, c)
	a = m.M
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, v(u(l1))+4))
	aa = Fn29555(m, aH, aI, g)
	a = m.M
	if Z == aa {
		goto l
	}
	h = base.B2i32(Z < aa)
a:
	m.G0 = r + 16
	if h != 0 {
		goto m
	}
	ac = c
n:
	if h != 0 {
		goto o
	}
	ad = G
p:
	e = ac
	ae = ad
j:
	aU = m.G0
	s = aU - 16
	m.G0 = s
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn29558(m, aV, aW, e)
	a = m.M
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+4))
	A = Fn29558(m, aX, aY, l3)
	a = m.M
	if z|A != 0 {
		goto q
	}
	aZ = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+4))
	af = Fn29555(m, aZ, a0, e)
	a = m.M
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, v(u(l1))+4))
	ag = Fn29555(m, a1, a2, l3)
	a = m.M
	if af == ag {
		goto r
	}
	n = base.B2i32(af < ag)
b:
	m.G0 = s + 16
	if n != 0 {
		goto e
	}
	ai = 16
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(l3+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+ai)), 0, 8))) = bS
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bT
	aj = b + 24
	base.MemoryCopy(m, aj, l3+24, i(52))
	L = l3
	N = e
	P = ae
	B = L
	q = N
	O = P
s:
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8))) = bU
	ak = 16
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(q+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B+ak)), 0, 8))) = bV
	al = q + 24
	base.MemoryCopy(m, B+24, al, i(52))
	if V < O {
		goto t
	}
	am = 1
	an = O << (uint(am) % 32)
	Q = an | am
	d = l0 + Q*80
	ao = an + 2
	if l2 <= ao {
		f = d
		au = Q
		goto u
	}
	k = d + 80
	be = m.G0
	t = be - 16
	m.G0 = t
	bf = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, v(u(l1))+4))
	C = Fn29558(m, bf, bg, d)
	a = m.M
	bh = *I(p.Add(a, u(l1)))
	bi = *I(p.Add(a, v(u(l1))+4))
	D = Fn29558(m, bh, bi, k)
	a = m.M
	if C|D != 0 {
		goto v
	}
	bj = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, v(u(l1))+4))
	ap = Fn29555(m, bj, bk, d)
	a = m.M
	bl = *I(p.Add(a, u(l1)))
	bm = *I(p.Add(a, v(u(l1))+4))
	aq = Fn29555(m, bl, bm, k)
	a = m.M
	if ap == aq {
		goto w
	}
	l = base.B2i32(ap < aq)
c:
	m.G0 = t + 16
	if l != 0 {
		goto x
	}
	as = d
y:
	if l != 0 {
		goto z
	}
	at = Q
A:
	f = as
	au = at
u:
	by = m.G0
	w = by - 16
	m.G0 = w
	bz = *I(p.Add(a, u(l1)))
	bA = *I(p.Add(a, v(u(l1))+4))
	E = Fn29558(m, bz, bA, f)
	a = m.M
	bB = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, v(u(l1))+4))
	F = Fn29558(m, bB, bC, b)
	a = m.M
	if E|F != 0 {
		goto B
	}
	bD = *I(p.Add(a, u(l1)))
	bE = *I(p.Add(a, v(u(l1))+4))
	av = Fn29555(m, bD, bE, f)
	a = m.M
	bF = *I(p.Add(a, u(l1)))
	bG = *I(p.Add(a, v(u(l1))+4))
	aw = Fn29555(m, bF, bG, b)
	a = m.M
	if av == aw {
		goto C
	}
	o = base.B2i32(av < aw)
d:
	m.G0 = w + 16
	if o == 0 {
		L = q
		N = f
		P = au
		B = L
		q = N
		O = P
		goto s
	}
t:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = bW
	ay = 16
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(b+ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ay)), 0, 8))) = bX
	base.MemoryCopy(m, al, aj, i(52))
e:
	m.G0 = b + 80
	return
k:
	if x != 0 {
		goto f
	}
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, v(u(l1))+4))
	aM = Fn29555(m, aK, aL, c)
	a = m.M
	if aM != -1 {
		goto f
	}
	h = 1
	goto a
l:
	aJ = Fn31539(m, r+15, c, g)
	a = m.M
	h = aJ
	goto a
f:
	if y != 0 {
		goto D
	}
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+4))
	aP = Fn29555(m, aN, aO, g)
	a = m.M
	if aP == -1 {
		h = 0
		goto a
	}
D:
	if x != y {
		h = base.B2i32(y < x)
		goto a
	}
	aQ = *I(p.Add(a, v(u(l1))+4))
	H = Fn29558(m, aQ, c, g)
	a = m.M
	if H == 0 {
		aR = Fn31539(m, r+15, c, g)
		a = m.M
		h = aR
		goto a
	}
	aS = *I(p.Add(a, v(u(l1))+4))
	ab = Fn29558(m, aS, g, c)
	a = m.M
	if H != 0-ab {
		aT = Fn31539(m, r+15, c, g)
		a = m.M
		h = aT
		goto a
	}
	h = base.B2i32(H < ab)
	goto a
m:
	ac = g
	goto n
o:
	ad = Y
	goto p
q:
	if z != 0 {
		goto g
	}
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, v(u(l1))+4))
	a6 = Fn29555(m, a4, a5, e)
	a = m.M
	if a6 != -1 {
		goto g
	}
	n = 1
	goto b
r:
	a3 = Fn31539(m, s+15, e, l3)
	a = m.M
	n = a3
	goto b
g:
	if A != 0 {
		goto E
	}
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, v(u(l1))+4))
	a9 = Fn29555(m, a7, a8, l3)
	a = m.M
	if a9 == -1 {
		n = 0
		goto b
	}
E:
	if z != A {
		n = base.B2i32(A < z)
		goto b
	}
	ba = *I(p.Add(a, v(u(l1))+4))
	K = Fn29558(m, ba, e, l3)
	a = m.M
	if K == 0 {
		bb = Fn31539(m, s+15, e, l3)
		a = m.M
		n = bb
		goto b
	}
	bc = *I(p.Add(a, v(u(l1))+4))
	ah = Fn29558(m, bc, l3, e)
	a = m.M
	if K != 0-ah {
		bd = Fn31539(m, s+15, e, l3)
		a = m.M
		n = bd
		goto b
	}
	n = base.B2i32(K < ah)
	goto b
v:
	if C != 0 {
		goto h
	}
	bo = *I(p.Add(a, u(l1)))
	bp = *I(p.Add(a, v(u(l1))+4))
	bq = Fn29555(m, bo, bp, d)
	a = m.M
	if bq != -1 {
		goto h
	}
	l = 1
	goto c
w:
	bn = Fn31539(m, t+15, d, k)
	a = m.M
	l = bn
	goto c
h:
	if D != 0 {
		goto F
	}
	br = *I(p.Add(a, u(l1)))
	bs = *I(p.Add(a, v(u(l1))+4))
	bt = Fn29555(m, br, bs, k)
	a = m.M
	if bt == -1 {
		l = 0
		goto c
	}
F:
	if C != D {
		l = base.B2i32(D < C)
		goto c
	}
	bu = *I(p.Add(a, v(u(l1))+4))
	R = Fn29558(m, bu, d, k)
	a = m.M
	if R == 0 {
		bv = Fn31539(m, t+15, d, k)
		a = m.M
		l = bv
		goto c
	}
	bw = *I(p.Add(a, v(u(l1))+4))
	ar = Fn29558(m, bw, k, d)
	a = m.M
	if R != 0-ar {
		bx = Fn31539(m, t+15, d, k)
		a = m.M
		l = bx
		goto c
	}
	l = base.B2i32(R < ar)
	goto c
x:
	as = k
	goto y
z:
	at = ao
	goto A
B:
	if E != 0 {
		goto i
	}
	bI = *I(p.Add(a, u(l1)))
	bJ = *I(p.Add(a, v(u(l1))+4))
	bK = Fn29555(m, bI, bJ, f)
	a = m.M
	if bK != -1 {
		goto i
	}
	o = 1
	goto d
C:
	bH = Fn31539(m, w+15, f, b)
	a = m.M
	o = bH
	goto d
i:
	if F != 0 {
		goto G
	}
	bL = *I(p.Add(a, u(l1)))
	bM = *I(p.Add(a, v(u(l1))+4))
	bN = Fn29555(m, bL, bM, b)
	a = m.M
	if bN == -1 {
		o = 0
		goto d
	}
G:
	if E != F {
		o = base.B2i32(F < E)
		goto d
	}
	bO = *I(p.Add(a, v(u(l1))+4))
	S = Fn29558(m, bO, f, b)
	a = m.M
	if S == 0 {
		bP = Fn31539(m, w+15, f, b)
		a = m.M
		o = bP
		goto d
	}
	bQ = *I(p.Add(a, v(u(l1))+4))
	ax = Fn29558(m, bQ, b, f)
	a = m.M
	if S != 0-ax {
		bR = Fn31539(m, w+15, f, b)
		a = m.M
		o = bR
		goto d
	}
	o = base.B2i32(S < ax)
	goto d
}
func Fn36277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn36278(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn36279(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn36320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841320
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn30835(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30835(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn36321(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn30847(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn36322(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn36362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn36363(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn36364(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn36412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, h, j, N, c, y, O, P, f, z, k, l, n, Q, R i
	var S, d, o, q, r, T, A, e, U, V, W, C, X, D, E, Y i
	var F, s, g, G, H, Z, aa, ab, J, ac, t, w, ad, K, x i
	_, _ = V, aa
	L = m.G0
	b = L - 32
	m.G0 = b
	h = 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = N
e:
	y = base.B2i32(c == j+h)
	if c == j+h {
		x = y
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = P + f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(z)>>2)&1073741820)), 0, 4)))
	l = z & 15 * 248
	n = k + l
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))))
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if R != 1 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if S == 1 {
		x = y
		goto b
	}
f:
	d = 0
	o = k
	q = k
g:
	if d == 2 {
		goto c
	}
	r = o + l
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+100)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r+104)), 0, 4)))
	if A == -1 {
		goto h
	}
	e = A
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 4)))
	switch U + -1 {
	case 0, 3:
		goto j
	default:
	case 2:
		goto k
	}
a:
	d = d + 1
	o = o + 104
	q = q + -104
	goto g
b:
	m.G0 = b + 32
	return x
l:
	x = 0
	goto b
c:
	J = *I(p.Add(a, v(u(c))+4))
	if J == 0 {
		goto m
	}
	ac = Fn31424(m, J)
	a = m.M
	K = ac
n:
	c = K
	goto e
h:
	e = T
	goto i
k:
	C = q + l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C+204)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+208)), 0, 4)))
	if D == -1 {
		goto o
	}
	E = D
p:
	if e == E {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	s = Y + 4
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if g != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	Z = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+20)) = Z
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	aa = Fn36437(m, l0+16, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto s
	}
	goto a
j:
	if e == f {
		goto l
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+12)) = f
	V = Fn36437(m, l0+h, b+12)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto a
	}
s:
	return 0
o:
	E = X
	goto p
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if F < G {
		s = g
		goto d
	}
	if !(G < F) {
		H = 1
		goto r
	}
	s = g + 4
	goto d
m:
	t = c
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t != ad {
		t = w
		goto t
	}
	K = w
	goto n
}
func Fn36432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, s, b, t, w, x, y, g, d, z, A, B, W, C, D, h i
	var E, X, Y, F, G, e, k, c, l, n, o, H, K, L, N, q i
	var f, O, P, Q, Z, R, S, r, T, aa, ab, U i
	var ac, ad, ae, af, ag, ah j
	V = m.G0
	s = 80
	b = V - s
	m.G0 = b
	t = base.I32_div_s(l3-l0, s)
	if l2 < 2 {
		goto b
	}
	w = i(u(l2+-2) >> 1)
	if w < t {
		goto b
	}
	x = 1
	y = t << (uint(x) % 32)
	g = y | x
	d = l0 + g*80
	z = y + 2
	if l2 <= z {
		h = d
		E = g
		goto c
	}
	A = d + 80
	B = Fn36420(m, l1, d, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	C = d
e:
	if B != 0 {
		goto f
	}
	D = g
g:
	h = C
	E = D
c:
	X = Fn36420(m, l1, h, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	F = 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l3+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841392
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ad
	G = b + 24
	base.MemoryCopy(m, G, l3+24, i(52))
	k = l3
	l = h
	o = E
	e = k
	c = l
	n = o
h:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ae
	H = 16
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+H)), 0, 8))) = af
	K = c + 24
	base.MemoryCopy(m, e+24, K, i(52))
	if w < n {
		goto i
	}
	L = 1
	N = n << (uint(L) % 32)
	q = N | L
	f = l0 + q*80
	O = N + 2
	if l2 <= O {
		r = f
		T = q
		goto j
	}
	P = f + 80
	Q = Fn36420(m, l1, f, P)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	R = f
l:
	if Q != 0 {
		goto m
	}
	S = q
n:
	r = R
	T = S
j:
	aa = Fn36420(m, l1, r, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		k = c
		l = r
		o = T
		e = k
		c = l
		n = o
		goto h
	}
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ag
	U = 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ah
	base.MemoryCopy(m, K, G, i(52))
b:
	m.G0 = b + 80
	return
a:
	return
d:
	C = A
	goto e
f:
	D = z
	goto g
k:
	R = P
	goto l
m:
	S = O
	goto n
}
func Fn36451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn36452(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn36453(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn36494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, o, q, D, E, F, G, r, s, H, t, c, K, L, N i
	var O, P, Q, w, d, R, x, e, y, f, S, g, T, U, V, W i
	var X, z, h, Y, A, k, n i
	var B, l, Z j
	C = m.G0
	b = C - 80
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(o-q, i(104))
	if u(D) <= u(l7) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, u(l1)))
	G = base.I32_div_s(E-F, i(104))
	if u(G) <= u(l7) {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = r
	B = 0
	*J(p.Add(a, v(u(b))+64)) = B
	*I(p.Add(a, v(u(b))+60)) = r
	*J(p.Add(a, v(u(b))+52)) = B
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	s = 10841392
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+24)) = s
	H = m.G0
	t = 32
	c = H - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + t
	Fn32890(m, l0, b, b+64, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn32890(m, l1, b, b+52, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn36495(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	X = m.G0
	z = 16
	h = X - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 52
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	Y = m.G0
	A = 16
	k = Y - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 64
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + A
	n = N
c:
	m.G0 = b + 80
	return n
b:
	y = o
	f = q
d:
	if f != y {
		goto e
	}
	n = 1
	goto c
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = m.G0
	w = 16
	d = Q - w
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32902(m, d+12)
	a = m.M
	m.G0 = d + w
	R = m.G0
	x = 16
	e = R - x
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
f:
	return 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn36496(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		g = g + 104
		goto g
	}
	n = 0
	goto c
h:
	W = *I(p.Add(a, v(u(l0))+4))
	y = W
	f = f + 104
	goto d
}
func Fn38835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, d, b, y, c, e, f, z, A, g, h, B, C, j, k, D i
	var E, l, n, F, G, o, q, H, J, r, s, K, L, t, w, N i
	var O i
	x = m.G0
	d = 160
	b = x - d
	m.G0 = b
	y = m.G0
	c = y - d
	m.G0 = c
	Fn38836(m, l0, l1, l2)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < f {
		goto c
	}
	if e != f {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if A <= z {
		goto b
	}
c:
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	g = *I(p.Add(a, v(u(l2))+104))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if g < h {
		goto d
	}
	if g != h {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto b
	}
d:
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	j = *I(p.Add(a, v(u(l1))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j < k {
		goto e
	}
	if j != k {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto b
	}
e:
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
b:
	m.G0 = c + 160
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	n = *I(p.Add(a, v(u(l3))+104))
	if l < n {
		goto f
	}
	if l != n {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if G <= F {
		goto a
	}
f:
	base.MemoryCopy(m, b, l3, i(160))
	base.MemoryCopy(m, l3, l4, i(160))
	base.MemoryCopy(m, l4, b, i(160))
	o = *I(p.Add(a, v(u(l3))+104))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto g
	}
	if o != q {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if J <= H {
		goto a
	}
g:
	base.MemoryCopy(m, b, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, b, i(160))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if r < s {
		goto h
	}
	if r != s {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if L <= K {
		goto a
	}
h:
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t < w {
		goto i
	}
	if t != w {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if O <= N {
		goto a
	}
i:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	return
}
func Fn39085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, d, b, y, c, e, f, z, A, g, h, B, C, j, k, D i
	var E, l, n, F, G, o, q, H, J, r, s, K, L, t, w, N i
	var O i
	x = m.G0
	d = 160
	b = x - d
	m.G0 = b
	y = m.G0
	c = y - d
	m.G0 = c
	Fn39086(m, l0, l1, l2)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < f {
		goto c
	}
	if e != f {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if A <= z {
		goto b
	}
c:
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	g = *I(p.Add(a, v(u(l2))+104))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if g < h {
		goto d
	}
	if g != h {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto b
	}
d:
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	j = *I(p.Add(a, v(u(l1))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j < k {
		goto e
	}
	if j != k {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto b
	}
e:
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
b:
	m.G0 = c + 160
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	n = *I(p.Add(a, v(u(l3))+104))
	if l < n {
		goto f
	}
	if l != n {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if G <= F {
		goto a
	}
f:
	base.MemoryCopy(m, b, l3, i(160))
	base.MemoryCopy(m, l3, l4, i(160))
	base.MemoryCopy(m, l4, b, i(160))
	o = *I(p.Add(a, v(u(l3))+104))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto g
	}
	if o != q {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if J <= H {
		goto a
	}
g:
	base.MemoryCopy(m, b, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, b, i(160))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if r < s {
		goto h
	}
	if r != s {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if L <= K {
		goto a
	}
h:
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t < w {
		goto i
	}
	if t != w {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if O <= N {
		goto a
	}
i:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	return
}
func Fn39776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, q, r, s, t, w, x, e, y, z, A, B i
	var C, E, F i
	var c, f d
	var g, h, G, H, K j
	_, _, _, _ = t, y, B, E
	k = m.G0
	a = k - 48
	m.G0 = a
	Fn39791(m, l1, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 0
	*J(p.Add(b, v(u(a))+12)) = 0
	c = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(c, d(0)) != 0 {
		goto c
	}
	f = c
d:
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = f
	g = -4616189618054758400
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = g
	*J(p.Add(b, v(u(a))+32)) = g
	Fn40024(m, l0, a+24, a+40, a+32, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(b, v(u(a))+40)) = -4616189618054758400
	*J(p.Add(b, v(u(a))+32)) = 4607182418800017408
	Fn40024(m, l0, a+24, a+40, a+32, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 4607182418800017408
	*J(p.Add(b, v(u(a))+40)) = h
	*J(p.Add(b, v(u(a))+32)) = h
	Fn40024(m, l0, a+24, a+40, a+32, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*J(p.Add(b, v(u(a))+40)) = 4607182418800017408
	*J(p.Add(b, v(u(a))+32)) = -4616189618054758400
	Fn40024(m, l0, a+24, a+40, a+32, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(b, v(u(a))+12))
	t = Fn32201(m, a+12, s)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn39895(m, l1, 4, a+12, 0)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(e+-16)), 0, 8))) = G
	H = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(e+-8)), 0, 8))) = H
	y = Fn39794(m, l1, 0)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	E = Fn29799(m, a+12)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = a + 48
		return
	}
b:
	return
c:
	f = base.F64_abs(c)
	goto d
a:
	A = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	B = Fn29799(m, a+12)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn40389(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	c := m.M
	var o, a, q, r, s, g, h, k, e, l, t i
	var f, w, x, y, z, A, C j
	var E, n d
	o = m.G0
	a = o - 336
	m.G0 = a
	q = Fn40742(m, l0, l1, l2)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		n = d(0)
		goto b
	}
	Fn40408(m, a+128, l1)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = a + 328
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 8))) = f
	h = a + 312
	*J(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 323, 8))) = f
	*J(p.Add(c, v(u(a))+307)) = f
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *J(p.Add(c, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+120)), 0, 8))) = w
	x = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(c, v(u(a))+112)) = x
	y = *J(p.Add(c, u(g)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+277)), 0, 8))) = y
	z = *J(p.Add(c, u(h)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+293)), 0, 8))) = z
	e = 0
	*B(p.Add(c, v(u(a))+268)) = b(e)
	*I(p.Add(c, v(u(a))+264)) = e
	*B(p.Add(c, v(u(a))+260)) = b(e)
	*I(p.Add(c, v(u(a))+256)) = e
	*I(p.Add(c, v(u(a))+252)) = k
	*I(p.Add(c, v(u(a))+248)) = k
	A = *J(p.Add(c, v(u(a))+320))
	*J(p.Add(c, v(u(a))+269)) = A
	C = *J(p.Add(c, v(u(a))+304))
	*J(p.Add(c, v(u(a))+285)) = C
	*B(p.Add(c, v(u(a))+204)) = b(e)
	*I(p.Add(c, v(u(a))+200)) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+213)), 0, 8))) = f
	*J(p.Add(c, v(u(a))+208)) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+229)), 0, 8))) = f
	*J(p.Add(c, v(u(a))+224)) = f
	*B(p.Add(c, base.MemoryEA(m, v(u(a+196)), 0, 1))) = b(e)
	*I(p.Add(c, v(u(a))+192)) = e
	l = 56
	base.MemoryCopy(m, a+l, a+128, l)
	base.MemoryCopy(m, a, a+248, i(56))
	Fn40743(m, l0, a+56, a, a+112, a+184, a+240)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *D(p.Add(c, v(u(a))+240))
	n = E
b:
	m.G0 = a + 336
	return n
a:
	return d(0)
}
func Fn40572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) float64 {
	a := m.M
	var ae, h, af, b, ag, F, q, ah, c, ai, G, r, s, aj, ak, H i
	var al, e, am, K, t, an, f, ao, L, w, x, ap, aq, N i
	var y, z, O, P, ar, as, Q, at, au, av, aw, ax, ay, az, aA, aB d
	var aC, aD, k, aE, aF, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP d
	var aQ, l, aR, aS, aT, aU, aV, S, aW, T, aX, aY, aZ, a0, a1, U d
	var a2, A, a3, a4, a5, a6, V, a7, B, W, a8, a9, ba, bb, bc, X d
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, n, bo, bp, Y, bq d
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, o, bB, bC, bD, bE, bF d
	var bG, Z, bH, aa, bI, bJ, bK, bL, bM, bN, ab, bO, C, bP, bQ, bR d
	var bS, ac, bT, E, ad, bU, bV, bW, bX, g d
	var bY, bZ, b0, b1, b2, b3, b4, b5 j
	ae = m.G0
	h = ae - 16
	m.G0 = h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(y, z) == 0 {
		goto f
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_gt(O, P) == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_ge(y, ar) == 0 {
		goto l
	}
	af = m.G0
	b = af - 32
	m.G0 = b
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	Q = *D(p.Add(a, v(u(l0))+16))
	if base.F64_ge(as, Q) == 0 {
		goto m
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	if base.F64_ge(Q, at) == 0 {
		goto g
	}
	au = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = au
	av = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = av
	ag = Fn29370(m, b, b+24)
	a = m.M
	if ag == 0 {
		goto n
	}
	F = b + 16
	aw = *D(p.Add(a, v(u(l1))+16))
	ax = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(aw, ax) != 0 {
		goto o
	}
	q = l0
p:
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = bY
	*I(p.Add(a, u(b))) = 10841320
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = bZ
	ay = *D(p.Add(a, u(F)))
	az = *D(p.Add(a, v(u(l5))+8))
	if base.F64_ge(ay, az) == 0 {
		goto g
	}
	aA = Fn40579(m, b, l3, l5)
	a = m.M
	k = aA
b:
	m.G0 = b + 32
	g = k
a:
	m.G0 = h + 16
	return g
h:
	bX = *D(p.Add(a, v(u(h))+8))
	g = bX
	goto a
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_ge(y, bb) == 0 {
		goto q
	}
	al = m.G0
	e = al - 32
	m.G0 = e
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(bc, X) == 0 {
		goto r
	}
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_le(X, bd) == 0 {
		goto i
	}
	be = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = be
	bf = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = bf
	am = Fn29370(m, e, e+24)
	a = m.M
	if am == 0 {
		goto s
	}
	K = e + 16
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bh = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(bg, bh) != 0 {
		goto t
	}
	t = l0
u:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = b2
	*I(p.Add(a, u(e))) = 10841320
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = b3
	bi = *D(p.Add(a, u(K)))
	bj = *D(p.Add(a, v(u(l3))+8))
	if base.F64_le(bi, bj) == 0 {
		goto i
	}
	bk = Fn40579(m, e, l5, l3)
	a = m.M
	n = bk
c:
	m.G0 = e + 32
	g = n
	goto a
l:
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_le(z, aE) == 0 {
		goto v
	}
	ah = m.G0
	c = ah - 32
	m.G0 = c
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	R = *D(p.Add(a, v(u(l1))+16))
	if base.F64_le(aF, R) == 0 {
		goto w
	}
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if base.F64_le(R, aG) == 0 {
		goto j
	}
	aH = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aH
	aI = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = aI
	ai = Fn29370(m, c, c+24)
	a = m.M
	if ai == 0 {
		goto x
	}
	G = c + 16
	aJ = *D(p.Add(a, v(u(l0))+16))
	aK = *D(p.Add(a, v(u(l1))+16))
	if base.F64_gt(aJ, aK) != 0 {
		goto y
	}
	r = l1
z:
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = b0
	*I(p.Add(a, u(c))) = 10841320
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b1
	aL = *D(p.Add(a, u(G)))
	aM = *D(p.Add(a, v(u(l2))+8))
	if base.F64_le(aL, aM) == 0 {
		goto j
	}
	aN = Fn40579(m, c, l4, l2)
	a = m.M
	l = aN
d:
	m.G0 = c + 32
	g = l
	goto a
m:
	aD = Fn40578(m, l3, l0, l1)
	a = m.M
	k = aD
	goto b
g:
	aC = Fn40578(m, l5, l0, l1)
	a = m.M
	k = aC
	goto b
n:
	aB = Fn40579(m, l0, l3, l5)
	a = m.M
	k = aB
	goto b
o:
	q = l1
	goto p
v:
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	if base.F64_lt(O, aR) == 0 {
		goto A
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aT = *D(p.Add(a, v(u(l0))+8))
	if base.F64_le(aS, aT) == 0 {
		goto B
	}
	aU = *D(p.Add(a, v(u(l0))+16))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	S = base.F64_sub(aU, aV)
	T = base.F64_mul(S, S)
C:
	g = T
	goto a
w:
	aQ = Fn40578(m, l4, l1, l0)
	a = m.M
	l = aQ
	goto d
j:
	aP = Fn40578(m, l2, l1, l0)
	a = m.M
	l = aP
	goto d
x:
	aO = Fn40579(m, l1, l4, l2)
	a = m.M
	l = aO
	goto d
y:
	r = l0
	goto z
A:
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if base.F64_gt(P, aX) == 0 {
		goto D
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aZ = *D(p.Add(a, v(u(l1))+8))
	if base.F64_ge(aY, aZ) == 0 {
		goto E
	}
	a0 = *D(p.Add(a, v(u(l1))+16))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	U = base.F64_sub(a0, a1)
	A = base.F64_mul(U, U)
F:
	a3 = *D(p.Add(a, u(l2)))
	a4 = *D(p.Add(a, v(u(l0))+8))
	if base.F64_ge(a3, a4) == 0 {
		goto G
	}
	a5 = *D(p.Add(a, v(u(l0))+16))
	a6 = *D(p.Add(a, v(u(l2))+8))
	V = base.F64_sub(a5, a6)
	B = base.F64_mul(V, V)
H:
	if base.F64_lt(B, A) != 0 {
		goto I
	}
	W = A
J:
	g = W
	goto a
B:
	aW = Fn40578(m, l4, l0, l1)
	a = m.M
	T = aW
	goto C
D:
	a8 = *D(p.Add(a, v(u(l1))+16))
	a9 = *D(p.Add(a, v(u(l0))+16))
	if base.F64_lt(a8, a9) != 0 {
		goto K
	}
	s = 1
L:
	aj = Fn35455(m, l0, l1, l4)
	a = m.M
	if s*aj < 0 {
		H = l4
		goto M
	}
	ak = Fn35455(m, l0, l1, l3)
	a = m.M
	if ak*s < 1 {
		goto N
	}
	H = l3
M:
	ba = Fn40578(m, H, l0, l1)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = ba
N:
	goto h
E:
	a2 = Fn40578(m, l3, l1, l0)
	a = m.M
	A = a2
	goto F
G:
	a7 = Fn40578(m, l2, l0, l1)
	a = m.M
	B = a7
	goto H
I:
	W = B
	goto J
K:
	s = -1
	goto L
q:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if base.F64_le(z, bo) == 0 {
		goto O
	}
	an = m.G0
	f = an - 32
	m.G0 = f
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_ge(bp, Y) == 0 {
		goto P
	}
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	if base.F64_ge(Y, bq) == 0 {
		goto k
	}
	br = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = br
	bs = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = bs
	ao = Fn29370(m, f, f+24)
	a = m.M
	if ao == 0 {
		goto Q
	}
	L = f + 16
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bu = *D(p.Add(a, v(u(l1))+16))
	if base.F64_gt(bt, bu) != 0 {
		goto R
	}
	w = l1
S:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = b4
	*I(p.Add(a, u(f))) = 10841320
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(f))+8)) = b5
	bv = *D(p.Add(a, u(L)))
	bw = *D(p.Add(a, v(u(l4))+8))
	if base.F64_ge(bv, bw) == 0 {
		goto k
	}
	bx = Fn40579(m, f, l2, l4)
	a = m.M
	o = bx
e:
	m.G0 = f + 32
	g = o
	goto a
r:
	bn = Fn40578(m, l5, l0, l1)
	a = m.M
	n = bn
	goto c
i:
	bm = Fn40578(m, l3, l0, l1)
	a = m.M
	n = bm
	goto c
s:
	bl = Fn40579(m, l0, l5, l3)
	a = m.M
	n = bl
	goto c
t:
	t = l1
	goto u
O:
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	if base.F64_lt(bB, bC) == 0 {
		goto T
	}
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	bE = *D(p.Add(a, v(u(l1))+8))
	if base.F64_ge(bD, bE) == 0 {
		goto U
	}
	bF = *D(p.Add(a, v(u(l1))+16))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	Z = base.F64_sub(bF, bG)
	aa = base.F64_mul(Z, Z)
V:
	g = aa
	goto a
P:
	bA = Fn40578(m, l2, l1, l0)
	a = m.M
	o = bA
	goto e
k:
	bz = Fn40578(m, l4, l1, l0)
	a = m.M
	o = bz
	goto e
Q:
	by = Fn40579(m, l1, l2, l4)
	a = m.M
	o = by
	goto e
R:
	w = l0
	goto S
T:
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_gt(bI, bJ) == 0 {
		goto W
	}
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bL = *D(p.Add(a, v(u(l0))+8))
	if base.F64_le(bK, bL) == 0 {
		goto X
	}
	bM = *D(p.Add(a, v(u(l0))+16))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	ab = base.F64_sub(bM, bN)
	C = base.F64_mul(ab, ab)
Y:
	bP = *D(p.Add(a, u(l3)))
	bQ = *D(p.Add(a, v(u(l1))+8))
	if base.F64_ge(bP, bQ) == 0 {
		goto Z
	}
	bR = *D(p.Add(a, v(u(l1))+16))
	bS = *D(p.Add(a, v(u(l3))+8))
	ac = base.F64_sub(bR, bS)
	E = base.F64_mul(ac, ac)
aa:
	if base.F64_lt(E, C) != 0 {
		goto ab
	}
	ad = C
ac:
	g = ad
	goto a
U:
	bH = Fn40578(m, l5, l1, l0)
	a = m.M
	aa = bH
	goto V
W:
	bU = *D(p.Add(a, v(u(l1))+16))
	bV = *D(p.Add(a, v(u(l0))+16))
	if base.F64_lt(bU, bV) != 0 {
		goto ad
	}
	x = 1
ae:
	ap = Fn35455(m, l0, l1, l2)
	a = m.M
	if x*ap < 0 {
		N = l2
		goto af
	}
	aq = Fn35455(m, l0, l1, l5)
	a = m.M
	if aq*x < 1 {
		goto ag
	}
	N = l5
af:
	bW = Fn40578(m, N, l0, l1)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = bW
ag:
	goto h
X:
	bO = Fn40578(m, l2, l0, l1)
	a = m.M
	C = bO
	goto Y
Z:
	bT = Fn40578(m, l3, l1, l0)
	a = m.M
	E = bT
	goto aa
ab:
	ad = E
	goto ac
ad:
	x = -1
	goto ae
}
func Fn42248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aN, l, aO, aP, E, ad, aQ, aR, F, ae, aS, aT, aU, G, af, aV i
	var aW, H, ag, aX, aY, T, aZ, a0, a1, a2, a3, ah, av, aw, U, K i
	var V, a4, L, ai, a5, s, N, ax, a6, O, aj, a7, t, P, ay i
	var W, a8, a9, x, ba, bb, bc, bd, Q, y, be, bf, bg, bh, X, bi d
	var bj, bk, z, bl, bm, bn, bo, R, A, bp, bq, br, bs, Y, bt, Z d
	var ak, az, al, bu, aA, am, bv, aB, an, h, C, bw, bx, by, S, bz d
	var ao, b, bA, aa, ab, bB, bC, bD, bE, w, n, o, c, ap, e, aC d
	var aD, bF, bG, aE, aF, aq, k, bH, bI, bJ, bK, bL, ac, q, r, f d
	var ar, g, aG, aH, bM, bN, aI, aJ, as, at d
	var bO, aK, au, aL, aM j
	_, _ = a2, a3
	aN = m.G0
	l = aN - 32
	m.G0 = l
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 1))))
	if aO != 1 {
		goto p
	}
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	x = base.F64_div(a9, W)
	aP = m.G0
	E = aP - 16
	m.G0 = E
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto q
	}
	if u(ad) < 1044381696 {
		Q = x
		goto f
	}
	ba = Fn11988(m, x, d(0), 0)
	a = m.M
	Q = ba
f:
	m.G0 = E + 16
	y = base.F64_div(a8, W)
	aR = m.G0
	F = aR - 16
	m.G0 = F
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto r
	}
	if u(ae) < 1044381696 {
		X = y
		goto g
	}
	be = Fn11988(m, y, d(0), 0)
	a = m.M
	X = be
g:
	m.G0 = F + 16
	bi = Fn33775(m, d(1), Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	Z = base.F64_mul(X, bi)
	ak = Q
s:
	az = *D(p.Add(a, v(u(l0))+328))
	al = base.F64_mul(az, d(-2))
	bu = *D(p.Add(a, v(u(l0))+304))
	aA = base.F64_div(ak, bu)
	am = base.F64_add(base.F64_add(base.F64_mul(Z, Z), base.F64_mul(aA, aA)), d(1))
	bv = *D(p.Add(a, v(u(l0))+344))
	aB = base.F64_add(base.F64_mul(al, al), base.F64_mul(base.F64_mul(am, d(-4)), bv))
	if base.F64_lt(aB, d(0)) == 0 {
		goto t
	}
	T = Fn41819(m, l+16, -20)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = 412316860554
	*I(p.Add(a, v(u(l))+4)) = 576419
	*I(p.Add(a, u(l))) = 243026
	Fn41820(m, T, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = base.F64_div(bk, W)
	aU = m.G0
	G = aU - 16
	m.G0 = G
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto v
	}
	if u(af) < 1044381696 {
		R = z
		goto h
	}
	bl = Fn11988(m, z, d(0), 0)
	a = m.M
	R = bl
h:
	m.G0 = G + 16
	A = base.F64_div(bj, W)
	aW = m.G0
	H = aW - 16
	m.G0 = H
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto w
	}
	if u(ag) < 1044381696 {
		Y = A
		goto i
	}
	bp = Fn11988(m, A, d(0), 0)
	a = m.M
	Y = bp
i:
	m.G0 = H + 16
	bt = Fn33775(m, d(1), R)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	Z = R
	ak = base.F64_mul(Y, bt)
	goto s
q:
	if !(u(ad) < 2146435072) {
		Q = base.F64_sub(x, x)
		goto f
	}
	aQ = Fn11984(m, x, E)
	a = m.M
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	bd = Fn11988(m, bb, bc, aQ&1)
	a = m.M
	Q = bd
	goto f
r:
	if !(u(ae) < 2146435072) {
		X = base.F64_sub(y, y)
		goto g
	}
	aS = Fn11984(m, y, F)
	a = m.M
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	bh = Fn11988(m, bf, bg, aS&1)
	a = m.M
	X = bh
	goto g
e:
	return
v:
	if !(u(af) < 2146435072) {
		R = base.F64_sub(z, z)
		goto h
	}
	aV = Fn11984(m, z, G)
	a = m.M
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	bo = Fn11988(m, bm, bn, aV&1)
	a = m.M
	R = bo
	goto h
w:
	if !(u(ag) < 2146435072) {
		Y = base.F64_sub(A, A)
		goto i
	}
	aX = Fn11984(m, A, H)
	a = m.M
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	br = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	bs = Fn11988(m, bq, br, aX&1)
	a = m.M
	Y = bs
	goto i
t:
	an = base.F64_div(base.F64_sub(base.F64_neg(al), base.F64_sqrt(aB)), base.F64_add(am, am))
	h = base.F64_mul(Z, an)
	C = base.F64_sub(az, an)
	if base.F64_eq(C, C)&base.F64_eq(h, h) != 0 {
		goto x
	}
	b = base.F64_add(h, C)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	a4 = m.G0
	L = a4 - 16
	m.G0 = L
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto y
	}
	if u(ai) < 1044816030 {
		w = d(1)
		goto b
	}
	bA = Fn11982(m, b, d(0))
	a = m.M
	w = bA
b:
	m.G0 = L + 16
	n = base.F64_div(base.F64_mul(base.F64_mul(ak, an), w), C)
	aL = base.I64_reinterpret_f64(n)
	s = base.I32_wrap_i64(j(v(aL)>>32)) & 2147483647
	if u(s) < 1141899264 {
		goto z
	}
	if base.F64_ne(n, n) != 0 {
		aq = n
		goto j
	}
	k = base.F64_copysign(d(1.5707963267948966), n)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	bH = *D(p.Add(a, v(u(l0))+320))
	a6 = m.G0
	O = a6 - 16
	m.G0 = O
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto A
	}
	if u(aj) < 1044381696 {
		ac = k
		goto k
	}
	bI = Fn11988(m, k, d(0), 0)
	a = m.M
	ac = bI
k:
	m.G0 = O + 16
	q = base.F64_mul(bH, ac)
	aM = base.I64_reinterpret_f64(q)
	t = base.I32_wrap_i64(j(v(aM)>>32)) & 2147483647
	if u(t) < 1141899264 {
		goto B
	}
	if base.F64_ne(q, q) != 0 {
		as = q
		goto l
	}
	at = base.F64_copysign(d(1.5707963267948966), q)
n:
	*D(p.Add(a, u(l5))) = at
	m.G0 = l + 32
	return
u:
	a1 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 10891920
	a2 = Fn8971(m, T+8)
	a = m.M
	a3 = Fn8959(m, T)
	a = m.M
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto e
x:
	aK = base.I64_reinterpret_f64(C)
	ah = base.I32_wrap_i64(j(v(aK) >> 32))
	av = base.I32_wrap_i64(aK)
	if ah+-1072693248|av == 0 {
		bw = Fn11980(m, h)
		a = m.M
		b = bw
		goto a
	}
	aw = i(u(ah)>>30) & 2
	au = base.I64_reinterpret_f64(h)
	U = aw | base.I32_wrap_i64(j(v(au)>>63))
	K = base.I32_wrap_i64(j(v(au)>>32)) & 2147483647
	if K|base.I32_wrap_i64(au) != 0 {
		goto C
	}
	switch U {
	default:
		ao = h
	case 2:
		goto D
	case 3:
		goto E
	}
o:
	b = ao
	goto a
C:
	V = ah & 2147483647
	if V|av != 0 {
		goto F
	}
	b = base.F64_copysign(d(1.5707963267948966), h)
	goto a
E:
	b = d(-3.141592653589793)
	goto a
D:
	b = d(3.141592653589793)
	goto a
F:
	if V != 2146435072 {
		goto G
	}
	if K == 2146435072 {
		bx = *D(p.Add(a, base.MemoryEA(m, v(u(U<<3)), 9826144, 8)))
		b = bx
		goto a
	}
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(U<<3)), 9826176, 8)))
	ao = bz
	goto o
G:
	if K == 2146435072 {
		goto H
	}
	if u(K) <= u(V+67108864) {
		goto I
	}
H:
	b = base.F64_copysign(d(1.5707963267948966), h)
	goto a
I:
	if aw == 0 {
		goto J
	}
	if u(K+67108864) < u(V) {
		S = d(0)
		goto K
	}
J:
	by = Fn11980(m, base.F64_abs(base.F64_div(h, C)))
	a = m.M
	S = by
K:
	switch U {
	default:
		ao = S
		goto o
	case 1:
		goto L
	case 2:
		goto M
	case 3:
	}
	b = base.F64_add(base.F64_add(S, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
M:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(S, d(-1.2246467991473532e-16)))
	goto a
L:
	b = base.F64_neg(S)
	goto a
y:
	if !(u(ai) < 2146435072) {
		w = base.F64_sub(b, b)
		goto b
	}
	a5 = Fn11984(m, b, L)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ab = *D(p.Add(a, u(L)))
	switch a5 & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bB = Fn11982(m, ab, aa)
	a = m.M
	w = bB
	goto b
P:
	bE = Fn11985(m, ab, aa, 1)
	a = m.M
	w = bE
	goto b
O:
	bD = Fn11982(m, ab, aa)
	a = m.M
	w = base.F64_neg(bD)
	goto b
N:
	bC = Fn11985(m, ab, aa, 1)
	a = m.M
	w = base.F64_neg(bC)
	goto b
j:
	k = aq
	goto m
z:
	if 1071382527 < u(s) {
		goto Q
	}
	if 1044381696 <= u(s) {
		c = n
		N = -1
		goto c
	}
	aq = n
	goto j
c:
	ap = base.F64_mul(c, c)
	e = base.F64_mul(ap, ap)
	aC = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aD = base.F64_mul(ap, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(s) {
		goto R
	}
	k = base.F64_sub(c, base.F64_mul(c, base.F64_add(aC, aD)))
	goto m
Q:
	o = base.F64_abs(n)
	if 1072889855 < u(s) {
		goto S
	}
	if 1072037887 < u(s) {
		goto T
	}
	c = base.F64_div(base.F64_add(base.F64_add(o, o), d(-1)), base.F64_add(o, d(2)))
	N = 0
	goto c
S:
	if 1073971199 < u(s) {
		goto U
	}
	c = base.F64_div(base.F64_add(o, d(-1.5)), base.F64_add(base.F64_mul(o, d(1.5)), d(1)))
	N = 2
	goto c
T:
	c = base.F64_div(base.F64_add(o, d(-1)), base.F64_add(o, d(1)))
	N = 1
	goto c
U:
	c = base.F64_div(d(-1), o)
	N = 3
	goto c
R:
	ax = N << 3
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 9826080, 8)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 9826112, 8)))
	aE = base.F64_sub(bF, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(aC, aD)), bG), c))
	if aL < 0 {
		goto V
	}
	aF = aE
W:
	aq = aF
	goto j
V:
	aF = base.F64_neg(aE)
	goto W
A:
	if !(u(aj) < 2146435072) {
		ac = base.F64_sub(k, k)
		goto k
	}
	a7 = Fn11984(m, k, O)
	a = m.M
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	bL = Fn11988(m, bJ, bK, a7&1)
	a = m.M
	ac = bL
	goto k
l:
	at = as
	goto n
B:
	if 1071382527 < u(t) {
		goto X
	}
	if 1044381696 <= u(t) {
		f = q
		P = -1
		goto d
	}
	as = q
	goto l
d:
	ar = base.F64_mul(f, f)
	g = base.F64_mul(ar, ar)
	aG = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aH = base.F64_mul(ar, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(t) {
		goto Y
	}
	at = base.F64_sub(f, base.F64_mul(f, base.F64_add(aG, aH)))
	goto n
X:
	r = base.F64_abs(q)
	if 1072889855 < u(t) {
		goto Z
	}
	if 1072037887 < u(t) {
		goto aa
	}
	f = base.F64_div(base.F64_add(base.F64_add(r, r), d(-1)), base.F64_add(r, d(2)))
	P = 0
	goto d
Z:
	if 1073971199 < u(t) {
		goto ab
	}
	f = base.F64_div(base.F64_add(r, d(-1.5)), base.F64_add(base.F64_mul(r, d(1.5)), d(1)))
	P = 2
	goto d
aa:
	f = base.F64_div(base.F64_add(r, d(-1)), base.F64_add(r, d(1)))
	P = 1
	goto d
ab:
	f = base.F64_div(d(-1), r)
	P = 3
	goto d
Y:
	ay = P << 3
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 9826080, 8)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 9826112, 8)))
	aI = base.F64_sub(bM, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(aG, aH)), bN), f))
	if aM < 0 {
		goto ac
	}
	aJ = aI
ad:
	as = aJ
	goto l
ac:
	aJ = base.F64_neg(aI)
	goto ad
}
func Fn42373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a3, y, bv, aj, ak, bw, bx, by, bz, z, aH, bA, L, bB, bC, bD d
	var bE, al, bF, a4, a5, bG, t, w, k, aI, l, a6, a7, bH, bI, a8 d
	var a9, aJ, aK, e, ba, f, bJ, am, an, bK, bL, bM, bN, A, bO, ao d
	var ap, bP, bQ, bR, bS, B, bT, aq, ar, bU, bV, bW, bX, x, bY, as d
	var at, bZ, b0, b1, b2, C, b3, g, b4, au, av, b5, b6, b7, b8, E d
	var n, o, bb, b, bc, N, bd, be, R, bf, aL, bg, bh, s, aM, b9 d
	var O, ca, cb, cc, cd, aw, ce, P, cf, cg, ch, ci, ax, cj, bi, ck d
	var ay, az, cl, cm, cn, co, F, cp, aA, aB, cq, cr, cs, ct, G, q d
	var r, bj, c, bk, Q, bl, bm, S, bn, aN, bo, bp, aC, h, cu, aD d
	var aE, cv, cw, cx, cy, H, cz, aF, aG, cA, cB, cC, cD, J, cE, bq d
	var cF, br, cG d
	var cH, T, aO, cI, cJ, U, aP, cK, K, V, bs, cL, W, aQ, cM, cN i
	var X, aR, cO, cP, Y, aS, cQ, cR, Z, aT, cS, cT, aa, aU, cU, ab i
	var cV, ac, aV, cW, cX, ad, aW, cY, cZ, ae, aX, c0, c1, af, aY, c2 i
	var ag, c3, ah, aZ, c4, c5, ai, a0, c6, bt i
	var bu, a1, a2 j
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	cH = m.G0
	T = cH - 16
	m.G0 = T
	aO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(aO) {
		goto u
	}
	if u(aO) < 1045430272 {
		z = y
		goto a
	}
	bv = Fn11985(m, y, d(0), 0)
	a = m.M
	z = bv
a:
	m.G0 = T + 16
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	L = base.F64_add(base.F64_mul(y, d(0.5)), d(0.785398163397448))
	cJ = m.G0
	U = cJ - 16
	m.G0 = U
	aP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(L))>>32)) & 2147483647
	if 1072243195 < u(aP) {
		goto v
	}
	if u(aP) < 1044381696 {
		al = L
		goto l
	}
	bB = Fn11988(m, L, d(0), 0)
	a = m.M
	al = bB
l:
	m.G0 = U + 16
	bF = Fn9793(m, al, aH)
	a = m.M
	a4 = base.F64_mul(a3, z)
	a5 = d(1)
	bG = Fn9793(m, base.F64_div(base.F64_add(a4, a5), base.F64_sub(a5, a4)), base.F64_mul(base.F64_mul(a3, aH), d(0.5)))
	a = m.M
	t = base.F64_div(base.F64_mul(bA, bF), bG)
	bu = base.I64_reinterpret_f64(t)
	K = base.I32_wrap_i64(j(v(bu)>>32)) & 2147483647
	if u(K) < 1141899264 {
		goto w
	}
	if base.F64_ne(t, t) != 0 {
		aJ = t
		goto m
	}
	aK = base.F64_copysign(d(1.5707963267948966), t)
r:
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	ba = base.F64_add(aK, d(-0.785398163397448))
	f = base.F64_add(ba, ba)
	cL = m.G0
	W = cL - 16
	m.G0 = W
	aQ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aQ) {
		goto x
	}
	if u(aQ) < 1045430272 {
		A = f
		goto b
	}
	bJ = Fn11985(m, f, d(0), 0)
	a = m.M
	A = bJ
b:
	m.G0 = W + 16
	cN = m.G0
	X = cN - 16
	m.G0 = X
	aR = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aR) {
		goto y
	}
	if u(aR) < 1044816030 {
		B = d(1)
		goto c
	}
	bO = Fn11982(m, e, d(0))
	a = m.M
	B = bO
c:
	m.G0 = X + 16
	cP = m.G0
	Y = cP - 16
	m.G0 = Y
	aS = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aS) {
		goto z
	}
	if u(aS) < 1044816030 {
		x = d(1)
		goto d
	}
	bT = Fn11982(m, f, d(0))
	a = m.M
	x = bT
d:
	m.G0 = Y + 16
	cR = m.G0
	Z = cR - 16
	m.G0 = Z
	aT = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aT) {
		goto A
	}
	if u(aT) < 1045430272 {
		C = e
		goto e
	}
	bY = Fn11985(m, e, d(0), 0)
	a = m.M
	C = bY
e:
	m.G0 = Z + 16
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = base.F64_mul(aH, base.F64_neg(b3))
	cT = m.G0
	aa = cT - 16
	m.G0 = aa
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto B
	}
	if u(aU) < 1044816030 {
		E = d(1)
		goto f
	}
	b4 = Fn11982(m, g, d(0))
	a = m.M
	E = b4
f:
	m.G0 = aa + 16
	n = base.F64_add(base.F64_mul(B, A), base.F64_mul(E, base.F64_mul(C, x)))
	a1 = base.I64_reinterpret_f64(n)
	ab = base.I32_wrap_i64(j(v(a1)>>32)) & 2147483647
	if u(ab) < 1072693248 {
		goto C
	}
	if ab+-1072693248|base.I32_wrap_i64(a1) != 0 {
		goto D
	}
	s = base.F64_add(base.F64_mul(n, d(1.5707963267948966)), d(7.52316384526264e-37))
n:
	aM = *D(p.Add(a, v(u(l0))+312))
	b9 = *D(p.Add(a, v(u(l0))+320))
	O = d(1.470439894805223)
	cV = m.G0
	ac = cV - 16
	m.G0 = ac
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(O))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto E
	}
	if u(aV) < 1044381696 {
		aw = O
		goto o
	}
	ca = Fn11988(m, O, d(0), 0)
	a = m.M
	aw = ca
o:
	m.G0 = ac + 16
	ce = Fn9793(m, aw, aM)
	a = m.M
	P = base.F64_add(base.F64_mul(s, d(0.5)), d(0.785398163397448))
	cX = m.G0
	ad = cX - 16
	m.G0 = ad
	aW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(P))>>32)) & 2147483647
	if 1072243195 < u(aW) {
		goto F
	}
	if u(aW) < 1044381696 {
		ax = P
		goto p
	}
	cf = Fn11988(m, P, d(0), 0)
	a = m.M
	ax = cf
p:
	m.G0 = ad + 16
	cj = Fn9793(m, ax, aM)
	a = m.M
	bi = base.F64_div(base.F64_mul(b9, ce), cj)
	cZ = m.G0
	ae = cZ - 16
	m.G0 = ae
	aX = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aX) {
		goto G
	}
	if u(aX) < 1045430272 {
		F = g
		goto g
	}
	ck = Fn11985(m, g, d(0), 0)
	a = m.M
	F = ck
g:
	m.G0 = ae + 16
	c1 = m.G0
	af = c1 - 16
	m.G0 = af
	aY = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aY) {
		goto H
	}
	if u(aY) < 1044816030 {
		G = d(1)
		goto h
	}
	cp = Fn11982(m, s, d(0))
	a = m.M
	G = cp
h:
	m.G0 = af + 16
	q = base.F64_div(base.F64_mul(x, F), G)
	a2 = base.I64_reinterpret_f64(q)
	ag = base.I32_wrap_i64(j(v(a2)>>32)) & 2147483647
	if u(ag) < 1072693248 {
		goto I
	}
	if ag+-1072693248|base.I32_wrap_i64(a2) != 0 {
		goto J
	}
	aC = base.F64_add(base.F64_mul(q, d(1.5707963267948966)), d(7.52316384526264e-37))
q:
	h = base.F64_mul(aM, aC)
	c3 = m.G0
	ah = c3 - 16
	m.G0 = ah
	aZ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aZ) {
		goto K
	}
	if u(aZ) < 1044816030 {
		H = d(1)
		goto i
	}
	cu = Fn11982(m, h, d(0))
	a = m.M
	H = cu
i:
	m.G0 = ah + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(bi, H)
	c5 = m.G0
	ai = c5 - 16
	m.G0 = ai
	a0 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(a0) {
		goto L
	}
	if u(a0) < 1045430272 {
		J = h
		goto j
	}
	cz = Fn11985(m, h, d(0), 0)
	a = m.M
	J = cz
j:
	m.G0 = ai + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(bi, J)
	cE = *D(p.Add(a, u(l5)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	bq = base.F64_convert_i32_s(bt)
	*D(p.Add(a, u(l5))) = base.F64_mul(cE, bq)
	cF = *D(p.Add(a, u(l4)))
	br = base.F64_mul(cF, bq)
	*D(p.Add(a, u(l4))) = br
	if bt != 1 {
		goto M
	}
	cG = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l4))) = cG
	*D(p.Add(a, u(l5))) = br
M:
	return
u:
	if !(u(aO) < 2146435072) {
		z = base.F64_sub(y, y)
		goto a
	}
	cI = Fn11984(m, y, T)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	ak = *D(p.Add(a, u(T)))
	switch cI & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bw = Fn11985(m, ak, aj, 1)
	a = m.M
	z = bw
	goto a
P:
	bz = Fn11982(m, ak, aj)
	a = m.M
	z = base.F64_neg(bz)
	goto a
O:
	by = Fn11985(m, ak, aj, 1)
	a = m.M
	z = base.F64_neg(by)
	goto a
N:
	bx = Fn11982(m, ak, aj)
	a = m.M
	z = bx
	goto a
v:
	if !(u(aP) < 2146435072) {
		al = base.F64_sub(L, L)
		goto l
	}
	cK = Fn11984(m, L, U)
	a = m.M
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	bE = Fn11988(m, bC, bD, cK&1)
	a = m.M
	al = bE
	goto l
m:
	aK = aJ
	goto r
w:
	if 1071382527 < u(K) {
		goto Q
	}
	if 1044381696 <= u(K) {
		k = t
		V = -1
		goto k
	}
	aJ = t
	goto m
k:
	aI = base.F64_mul(k, k)
	l = base.F64_mul(aI, aI)
	a6 = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	a7 = base.F64_mul(aI, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(K) {
		goto R
	}
	aK = base.F64_sub(k, base.F64_mul(k, base.F64_add(a6, a7)))
	goto r
Q:
	w = base.F64_abs(t)
	if 1072889855 < u(K) {
		goto S
	}
	if 1072037887 < u(K) {
		goto T
	}
	k = base.F64_div(base.F64_add(base.F64_add(w, w), d(-1)), base.F64_add(w, d(2)))
	V = 0
	goto k
S:
	if 1073971199 < u(K) {
		goto U
	}
	k = base.F64_div(base.F64_add(w, d(-1.5)), base.F64_add(base.F64_mul(w, d(1.5)), d(1)))
	V = 2
	goto k
T:
	k = base.F64_div(base.F64_add(w, d(-1)), base.F64_add(w, d(1)))
	V = 1
	goto k
U:
	k = base.F64_div(d(-1), w)
	V = 3
	goto k
R:
	bs = V << 3
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(bs)), 9826080, 8)))
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(bs)), 9826112, 8)))
	a8 = base.F64_sub(bH, base.F64_sub(base.F64_sub(base.F64_mul(k, base.F64_add(a6, a7)), bI), k))
	if bu < 0 {
		goto V
	}
	a9 = a8
W:
	aJ = a9
	goto m
V:
	a9 = base.F64_neg(a8)
	goto W
x:
	if !(u(aQ) < 2146435072) {
		A = base.F64_sub(f, f)
		goto b
	}
	cM = Fn11984(m, f, W)
	a = m.M
	am = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	an = *D(p.Add(a, u(W)))
	switch cM & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	bK = Fn11985(m, an, am, 1)
	a = m.M
	A = bK
	goto b
Z:
	bN = Fn11982(m, an, am)
	a = m.M
	A = base.F64_neg(bN)
	goto b
Y:
	bM = Fn11985(m, an, am, 1)
	a = m.M
	A = base.F64_neg(bM)
	goto b
X:
	bL = Fn11982(m, an, am)
	a = m.M
	A = bL
	goto b
y:
	if !(u(aR) < 2146435072) {
		B = base.F64_sub(e, e)
		goto c
	}
	cO = Fn11984(m, e, X)
	a = m.M
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	ap = *D(p.Add(a, u(X)))
	switch cO & 3 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	bP = Fn11982(m, ap, ao)
	a = m.M
	B = bP
	goto c
ac:
	bS = Fn11985(m, ap, ao, 1)
	a = m.M
	B = bS
	goto c
ab:
	bR = Fn11982(m, ap, ao)
	a = m.M
	B = base.F64_neg(bR)
	goto c
aa:
	bQ = Fn11985(m, ap, ao, 1)
	a = m.M
	B = base.F64_neg(bQ)
	goto c
z:
	if !(u(aS) < 2146435072) {
		x = base.F64_sub(f, f)
		goto d
	}
	cQ = Fn11984(m, f, Y)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	ar = *D(p.Add(a, u(Y)))
	switch cQ & 3 {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	}
	bU = Fn11982(m, ar, aq)
	a = m.M
	x = bU
	goto d
af:
	bX = Fn11985(m, ar, aq, 1)
	a = m.M
	x = bX
	goto d
ae:
	bW = Fn11982(m, ar, aq)
	a = m.M
	x = base.F64_neg(bW)
	goto d
ad:
	bV = Fn11985(m, ar, aq, 1)
	a = m.M
	x = base.F64_neg(bV)
	goto d
A:
	if !(u(aT) < 2146435072) {
		C = base.F64_sub(e, e)
		goto e
	}
	cS = Fn11984(m, e, Z)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	at = *D(p.Add(a, u(Z)))
	switch cS & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	bZ = Fn11985(m, at, as, 1)
	a = m.M
	C = bZ
	goto e
ai:
	b2 = Fn11982(m, at, as)
	a = m.M
	C = base.F64_neg(b2)
	goto e
ah:
	b1 = Fn11985(m, at, as, 1)
	a = m.M
	C = base.F64_neg(b1)
	goto e
ag:
	b0 = Fn11982(m, at, as)
	a = m.M
	C = b0
	goto e
B:
	if !(u(aU) < 2146435072) {
		E = base.F64_sub(g, g)
		goto f
	}
	cU = Fn11984(m, g, aa)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	av = *D(p.Add(a, u(aa)))
	switch cU & 3 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	}
	b5 = Fn11982(m, av, au)
	a = m.M
	E = b5
	goto f
al:
	b8 = Fn11985(m, av, au, 1)
	a = m.M
	E = b8
	goto f
ak:
	b7 = Fn11982(m, av, au)
	a = m.M
	E = base.F64_neg(b7)
	goto f
aj:
	b6 = Fn11985(m, av, au, 1)
	a = m.M
	E = base.F64_neg(b6)
	goto f
C:
	if 1071644671 < u(ab) {
		goto am
	}
	if u(ab+-1048576) < 1044381696 {
		bh = n
		goto s
	}
	o = base.F64_mul(n, n)
	s = base.F64_add(base.F64_mul(n, base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), n)
	goto n
D:
	s = base.F64_div(d(0), base.F64_sub(n, n))
	goto n
s:
	s = bh
	goto n
am:
	bb = d(1)
	b = base.F64_mul(base.F64_sub(bb, base.F64_abs(n)), d(0.5))
	bc = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bb))
	N = base.F64_sqrt(b)
	if u(ab) < 1072640819 {
		goto an
	}
	bd = base.F64_add(base.F64_mul(N, bc), N)
	aL = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bd, bd), d(-6.123233995736766e-17)))
ao:
	if a1 < 0 {
		goto ap
	}
	bg = aL
aq:
	bh = bg
	goto s
an:
	be = d(0.7853981633974483)
	R = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & -4294967296)
	bf = base.F64_div(base.F64_sub(b, base.F64_mul(R, R)), base.F64_add(N, R))
	aL = base.F64_add(base.F64_sub(base.F64_sub(be, base.F64_add(R, R)), base.F64_sub(base.F64_mul(base.F64_add(N, N), bc), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bf, bf)))), be)
	goto ao
ap:
	bg = base.F64_neg(aL)
	goto aq
E:
	if !(u(aV) < 2146435072) {
		aw = base.F64_sub(O, O)
		goto o
	}
	cW = Fn11984(m, O, ac)
	a = m.M
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	cd = Fn11988(m, cb, cc, cW&1)
	a = m.M
	aw = cd
	goto o
F:
	if !(u(aW) < 2146435072) {
		ax = base.F64_sub(P, P)
		goto p
	}
	cY = Fn11984(m, P, ad)
	a = m.M
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	ci = Fn11988(m, cg, ch, cY&1)
	a = m.M
	ax = ci
	goto p
G:
	if !(u(aX) < 2146435072) {
		F = base.F64_sub(g, g)
		goto g
	}
	c0 = Fn11984(m, g, ae)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	az = *D(p.Add(a, u(ae)))
	switch c0 & 3 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	}
	cl = Fn11985(m, az, ay, 1)
	a = m.M
	F = cl
	goto g
at:
	co = Fn11982(m, az, ay)
	a = m.M
	F = base.F64_neg(co)
	goto g
as:
	cn = Fn11985(m, az, ay, 1)
	a = m.M
	F = base.F64_neg(cn)
	goto g
ar:
	cm = Fn11982(m, az, ay)
	a = m.M
	F = cm
	goto g
H:
	if !(u(aY) < 2146435072) {
		G = base.F64_sub(s, s)
		goto h
	}
	c2 = Fn11984(m, s, af)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	aB = *D(p.Add(a, u(af)))
	switch c2 & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	cq = Fn11982(m, aB, aA)
	a = m.M
	G = cq
	goto h
aw:
	ct = Fn11985(m, aB, aA, 1)
	a = m.M
	G = ct
	goto h
av:
	cs = Fn11982(m, aB, aA)
	a = m.M
	G = base.F64_neg(cs)
	goto h
au:
	cr = Fn11985(m, aB, aA, 1)
	a = m.M
	G = base.F64_neg(cr)
	goto h
I:
	if 1071644671 < u(ag) {
		goto ax
	}
	if u(ag+-1048576) < 1044381696 {
		bp = q
		goto t
	}
	r = base.F64_mul(q, q)
	aC = base.F64_add(base.F64_mul(q, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), q)
	goto q
J:
	aC = base.F64_div(d(0), base.F64_sub(q, q))
	goto q
t:
	aC = bp
	goto q
ax:
	bj = d(1)
	c = base.F64_mul(base.F64_sub(bj, base.F64_abs(q)), d(0.5))
	bk = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bj))
	Q = base.F64_sqrt(c)
	if u(ag) < 1072640819 {
		goto ay
	}
	bl = base.F64_add(base.F64_mul(Q, bk), Q)
	aN = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bl, bl), d(-6.123233995736766e-17)))
az:
	if a2 < 0 {
		goto aA
	}
	bo = aN
aB:
	bp = bo
	goto t
ay:
	bm = d(0.7853981633974483)
	S = base.F64_reinterpret_i64(base.I64_reinterpret_f64(Q) & -4294967296)
	bn = base.F64_div(base.F64_sub(c, base.F64_mul(S, S)), base.F64_add(Q, S))
	aN = base.F64_add(base.F64_sub(base.F64_sub(bm, base.F64_add(S, S)), base.F64_sub(base.F64_mul(base.F64_add(Q, Q), bk), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bn, bn)))), bm)
	goto az
aA:
	bo = base.F64_neg(aN)
	goto aB
K:
	if !(u(aZ) < 2146435072) {
		H = base.F64_sub(h, h)
		goto i
	}
	c4 = Fn11984(m, h, ah)
	a = m.M
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	aE = *D(p.Add(a, u(ah)))
	switch c4 & 3 {
	default:
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	}
	cv = Fn11982(m, aE, aD)
	a = m.M
	H = cv
	goto i
aE:
	cy = Fn11985(m, aE, aD, 1)
	a = m.M
	H = cy
	goto i
aD:
	cx = Fn11982(m, aE, aD)
	a = m.M
	H = base.F64_neg(cx)
	goto i
aC:
	cw = Fn11985(m, aE, aD, 1)
	a = m.M
	H = base.F64_neg(cw)
	goto i
L:
	if !(u(a0) < 2146435072) {
		J = base.F64_sub(h, h)
		goto j
	}
	c6 = Fn11984(m, h, ai)
	a = m.M
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aG = *D(p.Add(a, u(ai)))
	switch c6 & 3 {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	}
	cA = Fn11985(m, aG, aF, 1)
	a = m.M
	J = cA
	goto j
aH:
	cD = Fn11982(m, aG, aF)
	a = m.M
	J = base.F64_neg(cD)
	goto j
aG:
	cC = Fn11985(m, aG, aF, 1)
	a = m.M
	J = base.F64_neg(cC)
	goto j
aF:
	cB = Fn11982(m, aG, aF)
	a = m.M
	J = cB
	goto j
}
func Fn42471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, w, y, c, z, A, B, C, E, f, F, G, H, K, L i
	var N, O, P, Q, R, k, s, T, n, U, V, W, X, Y, Z, aa i
	var ab, ac, l, t, ad i
	var ae, g, af, o, q, ag, ah, ai, aj, e, ak, h, al, am, an, ao d
	var r d
	var ap, aq, ar, as j
	_, _, _ = X, Y, aa
	x = m.G0
	b = x - 32
	m.G0 = b
	w = Fn9012(m, 320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	c = Fn41958(m, w, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10935184
	A = base.AtomicLoad32_8u(m, i(0), i(18374736))
	if A&1 != 0 {
		goto e
	}
	B = Fn8947(m, 18374736)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374728, 8))) = 4605249457297304856
	Fn8949(m, 18374736)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
e:
	f = Fn9646(m, b+16, 1071258)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	ae = Fn41900(m, l1, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = ae
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto h
	}
	P = *I(p.Add(a, u(f)))
	Q = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
h:
	g = *D(p.Add(a, v(u(c))+296))
	R = m.G0
	k = R - 16
	m.G0 = k
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto i
	}
	if u(s) < 1044816030 {
		e = d(1)
		goto a
	}
	af = Fn11982(m, g, d(0))
	a = m.M
	e = af
a:
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = e
	if base.F64_lt(e, d(1e-08)) == 0 {
		goto j
	}
	n = Fn41819(m, b+16, -22)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 390842024064
	*I(p.Add(a, v(u(b))+4)) = 565268
	*I(p.Add(a, u(b))) = 244652
	Fn41820(m, n, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, u(c))) = 10934720
	ak = *D(p.Add(a, base.MemoryEA(m, 0, 18374728, 8)))
	h = base.F64_add(base.F64_mul(g, d(0.5)), ak)
	ac = m.G0
	l = ac - 16
	m.G0 = l
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto l
	}
	if u(t) < 1044381696 {
		r = h
		goto d
	}
	al = Fn11988(m, h, d(0), 0)
	a = m.M
	r = al
d:
	m.G0 = l + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = r
	m.G0 = b + 32
	return c
b:
	ab = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, w, 320)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
f:
	return 0
c:
	Z = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	aa = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto b
g:
	H = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
i:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(g, g)
		goto a
	}
	T = Fn11984(m, g, k)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	q = *D(p.Add(a, u(k)))
	switch T & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	ag = Fn11982(m, q, o)
	a = m.M
	e = ag
	goto a
p:
	aj = Fn11985(m, q, o, 1)
	a = m.M
	e = aj
	goto a
o:
	ai = Fn11982(m, q, o)
	a = m.M
	e = base.F64_neg(ai)
	goto a
n:
	ah = Fn11985(m, q, o, 1)
	a = m.M
	e = base.F64_neg(ah)
	goto a
k:
	W = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10891920
	X = Fn8971(m, n+8)
	a = m.M
	Y = Fn8959(m, n)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto c
l:
	if !(u(t) < 2146435072) {
		r = base.F64_sub(h, h)
		goto d
	}
	ad = Fn11984(m, h, l)
	a = m.M
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	ao = Fn11988(m, am, an, ad&1)
	a = m.M
	r = ao
	goto d
}
func Fn43890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, n, f, g, o, q, r, s, h, k, t, w, x, y, z i
	var l, A, C, D, E, F, G, H, K i
	var d, L, N, O, P j
	c = 0
	e = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*I(p.Add(a, v(u(l0))+24)) = c
	*B(p.Add(a, v(u(l0))+4)) = b(c)
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = c
	*J(p.Add(a, v(u(l0))+72)) = d
	*I(p.Add(a, v(u(l0))+64)) = c
	*J(p.Add(a, v(u(l0))+56)) = 4398046512128
	*J(p.Add(a, v(u(l0))+48)) = 4611686018427387904
	*I(p.Add(a, v(u(l0))+44)) = 1073741824
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = d
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = L
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = n
	*I(p.Add(a, v(u(l0))+40)) = 11015168
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l2)))
	q = m.T0[g].(func(*base.Module, i) i)(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+84)) = q
b:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 8))) = N
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l2))+16))
	w = m.T0[k].(func(*base.Module, i) i)(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+100)) = w
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = 10998392
	*I(p.Add(a, v(u(l0))+124)) = 18154
	*I(p.Add(a, v(u(l0))+116)) = l0
	return l0
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn43830(m, l0+64, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, H, K&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
e:
	return 0
d:
	y = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if l == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+84))
	m.T0[l].(func(*base.Module, i))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
h:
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
func Fn44992(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, q, r, H, K, c, f, g, L, N, O, h, l, P, Q i
	var s, R, t, T, e, U, d, V, w, W, X, Y, Z, aa, x, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, y, aq i
	var z, n, A, C, D, E, ar, o i
	var F, as, at, au, av, aw j
	G = m.G0
	b = G - 64
	m.G0 = b
	q = b + 48
	r = b + 56
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = F
	H = 17711136
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = H
	*I(p.Add(a, v(u(c))+8)) = q
	if q != 0 {
		goto h
	}
	f = 0
i:
	g = 1
	switch i(4) {
	case 0:
		goto j
	default:
		e = g
	case 4:
		goto b
	case 6:
		goto k
	}
a:
	m.G0 = c + 16
	if e != 0 {
		o = 1
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	d = Fn9646(m, b, 9359917)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	as = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = as
	at = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = at
	w = b + 32
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if W < 0 {
		goto l
	}
	au = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = au
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = X
m:
	x = Fn44950(m, U, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto n
	}
	ak = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < ak {
		goto o
	}
	al = *I(p.Add(a, v(u(b))+32))
	am = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, al, am&2147483647)
	a = m.M
o:
	an = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < an {
		goto p
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
p:
	y = 1
	if x < y {
		o = y
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4))) = x
	aq = *I(p.Add(a, v(u(l0))+12))
	if aq == 0 {
		goto q
	}
	z = *I(p.Add(a, v(u(l0))+8))
	if z == 0 {
		goto r
	}
	n = z
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9018(m, n, 24)
	a = m.M
	if A != 0 {
		n = A
		goto s
	}
r:
	C = 0
	*I(p.Add(a, v(u(l0))+8)) = C
	D = *I(p.Add(a, v(u(l0))+4))
	if D == C {
		goto e
	}
	E = D << 2
	if E == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, ar, i(0), E)
e:
	*I(p.Add(a, v(u(l0))+12)) = 0
q:
	o = 0
c:
	m.G0 = b + 64
	return o
h:
	f = c + 8
	goto i
f:
	e = 0
	goto a
b:
	h = 1
	l = -16
t:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 4)))
	Q = Fn65746(m, P, c+12, f)
	a = m.M
	if Q != 0 {
		e = h
		goto a
	}
	s = *I(p.Add(a, v(u(c))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if R != 45 {
		e = h
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = s + 1
	t = l + 4
	if t != 0 {
		l = t
		goto t
	}
	T = Fn65746(m, 6, c+12, f)
	a = m.M
	if T != 0 {
		e = h
		goto a
	}
	goto f
k:
	N = i(*B(p.Add(a, base.MemoryEA(m, 17711136, 0, 1))))
	if N != 123 {
		e = g
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, 17711136, 37, 1))))
	if O != 125 {
		e = g
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 17711137
	goto b
j:
	L = Fn65746(m, 16, c+12, f)
	a = m.M
	if L == 0 {
		goto f
	}
	e = g
	goto a
d:
	return 0
g:
	ag = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ah {
		goto u
	}
	ai = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto d
l:
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, w, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	goto m
n:
	ac = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ad {
		goto v
	}
	ae = *I(p.Add(a, v(u(b))+32))
	af = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ae, af&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto g
}
func Fn45455(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, b, q, c, r, s, t, w, x, g, e, y, z, A, C i
	var h, D, E, F, G, H, K, L, d, k, N, O, P, Q, R, S i
	var T, U, V, W i
	var l, n, X, Y, Z, aa, ab, ac j
	f = 0
	l = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = f
	*J(p.Add(a, v(u(b))+32)) = l
	*I(p.Add(a, v(u(b))+76)) = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = Fn45500(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1440, 8)))
	*J(p.Add(a, v(u(c))+1440)) = n & -262145
	X = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(b))+24)) = X
	Y = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(b))+16)) = Y
	Z = *J(p.Add(a, v(u(c))+1432))
	s = *I(p.Add(a, v(u(l0))+76))
	t = *I(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = aa
	ab = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = ab
	w = Fn45044(m, s, c, b+8, b, t, 11, b+92, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 1
	e = *I(p.Add(a, v(u(b))+92))
	if w != 0 {
		d = g
		goto b
	}
	y = Fn45456(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = g
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+76))
	C = *I(p.Add(a, v(u(l0))+4))
	h = Fn45495(m, A, C, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 1 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	H = *I(p.Add(a, v(u(l0))+4))
	K = Fn45498(m, E, F, G, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = 1
		goto b
	}
c:
	d = base.B2i32(h == 3)
b:
	k = *I(p.Add(a, v(u(l0))+76))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))))
	O = Fn45046(m, k, c, e, b+32, d, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+1440)) = n
	*J(p.Add(a, v(u(c))+1432)) = Z
	Q = *I(p.Add(a, v(u(l0))+76))
	Fn45501(m, Q, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(b))+36))
	if -1 < V {
		goto d
	}
	W = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, W)
	a = m.M
d:
	m.G0 = b + 96
	return d | O
a:
	S = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < T {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, U)
	a = m.M
e:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return 0
}
func Fn45536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, n, o, q, d, g, r, s, t, w, x, y, z, A i
	var C, e, D, E, F, G, f, H, K, L, N, O, P, Q, R, T i
	var V, W, X, Y, Z, h, aa, ab, ac, ad, ae i
	var af, ag, ah, ai j
	k = m.G0
	c = k - 32
	m.G0 = c
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if g == 0 {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	t = r & (s ^ -1)
	*B(p.Add(a, u(g))) = b(t)
b:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, d, af, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, u(l1)))
	f = F + G*12
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if H < 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = K
	ag = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ag
f:
	Fn45987(m, c+20, D, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto h
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
h:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, u(e))) = ai
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = Z
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(h)
	*B(p.Add(a, v(u(c))+20)) = b(h)
	aa = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aa {
		goto i
	}
	ab = *I(p.Add(a, v(u(c))+8))
	ac = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(ae)
d:
	m.G0 = c + 32
	return
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if w != 1 {
		goto b
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(x)
	goto b
a:
	return
e:
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, v(u(f))+4))
	Fn7948(m, c+8, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
g:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(c))+8))
	V = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, T, V&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
}
func Fn46288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, c, B, C, q, d, D, E, r, F, G, H, J, e, f i
	var K, L, s, g, N, O, t, P, Q, R, S, h, j, T, U, w i
	var k, V, W, x, X, Y, Z, aa, l, n, ab, ac, y, o, ad, ae i
	var z, af, ag, ah, ai i
	Fn46287(m, l0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if c == b {
		q = b
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+-164)), 0, 4)))
	q = c + C
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if d == 0 {
		r = b
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-164)), 0, 4)))
	r = d + E
d:
	F = Fn46286(m, q, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = *I(p.Add(a, u(l3)))
	J = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = J
	*I(p.Add(a, u(l4))) = H
	e = 0
	f = *I(p.Add(a, u(l3)))
	if f == e {
		s = e
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-164)), 0, 4)))
	s = f + L
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == 0 {
		t = e
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-164)), 0, 4)))
	t = g + O
f:
	P = Fn46286(m, s, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = S
	*I(p.Add(a, u(l3))) = R
	h = 0
	j = *I(p.Add(a, u(l2)))
	if j == h {
		w = h
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-164)), 0, 4)))
	w = j + U
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == 0 {
		x = h
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+-164)), 0, 4)))
	x = k + W
h:
	X = Fn46286(m, w, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = aa
	*I(p.Add(a, u(l2))) = Z
	l = 0
	n = *I(p.Add(a, u(l1)))
	if n == l {
		y = l
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-164)), 0, 4)))
	y = n + ac
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		z = l
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-164)), 0, 4)))
	z = o + ae
j:
	af = Fn46286(m, y, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ai
	*I(p.Add(a, u(l1))) = ah
b:
	return
a:
	return
}
func Fn47102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, y, z, A, k, C, D, E, F, l, G, H, K, L, N i
	var O, P, f, Q, R, T, n, e, U, o, V, W, X, g, Y, Z i
	var aa, q, ab, r, ac, ad, s, ae, af, ag, ah, ai, aj, t, w, h i
	var ak, al, am, d i
	var an, ao j
	_, _ = O, ai
	x = m.G0
	c = x - 48
	m.G0 = c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < y {
		goto d
	}
	*I(p.Add(a, v(u(l3))+4)) = 0
	z = *I(p.Add(a, u(l3)))
	k = z
e:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	l = l1 + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	an = m.T0[H].(func(*base.Module, i) j)(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn48574(m, D, an, l2, c+40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = 1
		goto b
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(c))+32)) = ao
	*I(p.Add(a, v(u(c))+24)) = 11027292
	*I(p.Add(a, v(u(c))+20)) = 0
	O = Fn47833(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 1
	Q = *I(p.Add(a, v(u(l0))+132))
	R = Fn47852(m, Q, c+24, f, 0, c+20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		d = f
		goto b
	}
	n = *I(p.Add(a, v(u(c))+20))
	if n != 0 {
		goto f
	}
	d = 0
b:
	m.G0 = c + 48
	return d
d:
	A = 0
	*B(p.Add(a, v(u(l3))+11)) = b(A)
	k = l3
	goto e
a:
	return 0
f:
	e = Fn8999(m, n, 10282704, 10282752, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	o = Fn48549(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	g = m.T0[X].(func(*base.Module, i) i)(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	*I(p.Add(a, v(u(c))+4)) = 1138042
	if aa < 0 {
		goto h
	}
	q = g
i:
	*I(p.Add(a, u(c))) = q
	Fn52178(m, 3506, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+20))
	if r != 0 {
		h = r
		goto c
	}
	d = f
	goto b
c:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	m.T0[al].(func(*base.Module, i))(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = base.B2i32(e == 0)
	goto b
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-48)), 0, 4)))
	s = e + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn12400(m, l3, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, v(u(c))+20))
	if w == t {
		d = t
		goto b
	}
	h = w
	goto c
h:
	q = Z
	goto i
}
func Fn47146(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, c, P, x, f, g, Q, h, y, j, z, d, e, R, S i
	var A, k, C, l, n, T, D, E, o, F, q, r, U, s, V, W i
	var G, H, X, Y, J, t, Z, K, aa, ab, ac, ad, L, ae, N, af i
	var ag, ah, ai, w i
	O = m.G0
	b = O - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA32(m, u(l0), 12, 16)))
	P = *I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12))) = P + 8
	x = *I(p.Add(a, v(u(c))+4))
	if x != 0 {
		goto c
	}
	f = c
d:
	g = *I(p.Add(a, base.MemoryEA32(m, u(f), 8, 12)))
	Q = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	if f != Q {
		f = g
		goto d
	}
	j = g
e:
	z = l0 + 16
	if j == z {
		goto f
	}
	d = c
	e = j
g:
	R = *I(p.Add(a, base.MemoryEA32(m, u(d), 28, 32)))
	S = *I(p.Add(a, base.MemoryEA32(m, u(e), 28, 32)))
	*I(p.Add(a, base.MemoryEA32(m, u(R), 12, 16))) = S + 8
	A = *I(p.Add(a, v(u(d))+4))
	if A == 0 {
		goto h
	}
	k = A
i:
	C = *I(p.Add(a, base.MemoryEA32(m, u(k), 0, 4)))
	if C != 0 {
		k = C
		goto i
	}
	D = k
j:
	E = *I(p.Add(a, v(u(e))+4))
	if E == 0 {
		goto k
	}
	o = E
l:
	F = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	if F != 0 {
		o = F
		goto l
	}
	s = o
m:
	if s != z {
		d = D
		e = s
		goto g
	}
f:
	V = i(*B(p.Add(a, v(u(l0))+8)))
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = 10282684
	G = 1
	H = V | 18434
	X = Fn23960(m, W, b+8, b+4, H, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		w = G
		goto b
	}
	J = *I(p.Add(a, v(u(b))+8))
	if J != 0 {
		goto n
	}
	N = 0
o:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, v(u(b))+4))
	ah = Fn23979(m, af, N, ag, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = ah
b:
	m.G0 = b + 16
	return w
c:
	h = x
p:
	y = *I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4)))
	if y != 0 {
		h = y
		goto p
	}
	j = h
	goto e
h:
	l = d
q:
	n = *I(p.Add(a, base.MemoryEA32(m, u(l), 8, 12)))
	T = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	if l != T {
		l = n
		goto q
	}
	D = n
	goto j
k:
	q = e
r:
	r = *I(p.Add(a, base.MemoryEA32(m, u(q), 8, 12)))
	U = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	if q != U {
		q = r
		goto r
	}
	s = r
	goto m
a:
	return 0
n:
	t = J
s:
	Z = *I(p.Add(a, base.MemoryEA32(m, u(t), 100, 104)))
	K = *I(p.Add(a, base.MemoryEA32(m, u(Z), 4, 8)))
	aa = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa), 260, 264)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, K, 51)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		w = G
		goto b
	}
	L = *I(p.Add(a, v(u(t))+4))
	if L != 0 {
		t = L
		goto s
	}
	ae = *I(p.Add(a, v(u(b))+8))
	N = ae
	goto o
}
func Fn47953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, q, h, D, E, F, G, H, K, r, L, N, O, P, k i
	var Q, f, l, R, S, T, U, V, W, n, X, d, s, t, w, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, g, o, am i
	var an, ao, ap, aq, ar, x, e, as, y, z, at, au i
	var av, A j
	_, _ = O, ai
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = C + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = q
	*I(p.Add(a, v(u(c))+340)) = q
	h = *I(p.Add(a, v(u(c))+4))
	if h == 0 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if D&1 == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 152, 4)))
	m.T0[F].(func(*base.Module, i))(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, v(u(c))+48))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(H+K<<2)), 0, 4)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, r, av, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+48))
	Q = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+Q<<2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if l == 0 {
		goto e
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	T = R & (S ^ -1)
	*B(p.Add(a, u(l))) = b(T)
	U = *I(p.Add(a, v(u(c))+48))
	n = U
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+X<<2)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if A != -1 {
		goto f
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if t == s {
		goto g
	}
	w = t + s
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	aa = Y | Z
	*B(p.Add(a, u(w))) = b(aa)
b:
	ar = *I(p.Add(a, v(u(c))+160))
	x = *I(p.Add(a, v(u(l0))+4))
	e = Fn9013(m, 3084, 9685386)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 3080, 4))) = 3
	*I(p.Add(a, v(u(e))+3072)) = x
	y = ar + x*112
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(e))+3076)) = z
	at = *I(p.Add(a, v(u(c))+56))
	Fn16211(m, e, at, y, z)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		return e
	}
a:
	return 0
e:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if V != 1 {
		n = k
		goto d
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(W)
	n = k
	goto d
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, j, i) i)(m, d, A, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+48))
	al = *I(p.Add(a, v(u(l0))+24))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ak+al<<2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if o == 0 {
		goto h
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	ao = am & (an ^ -1)
	*B(p.Add(a, u(o))) = b(ao)
	goto b
g:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ab != 1 {
		goto i
	}
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(ac)
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = af
i:
	goto b
h:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ap != 1 {
		goto b
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(aq)
	goto b
}
func Fn49012(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, f, b, w, x, y, z, g, d i
	var A, B, h, c, C, D, E, F, j, e, G, H, J, K, L, N i
	var O, P, Q, R, T, U, V, W, X, Y, Z, aa i
	_ = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11063908
	*I(p.Add(a, u(l0))) = 11063464
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 299, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+288))
		Fn9058(m, l)
		a = m.M
	}
	n = Fn49013(m, l0+264)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = i(*S(p.Add(a, v(u(l0))+259)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+248))
		Fn9058(m, r)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(l0))+247)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, t)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+204)) = 11021644
	f = l0 + 220
	b = *I(p.Add(a, v(u(l0))+224))
	if b == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, f, w)
		a = m.M
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, f, x)
		a = m.M
		y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < y {
		} else {
			z = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, z)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	g = l0 + 208
	d = *I(p.Add(a, v(u(l0))+212))
	if d == 0 {
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46564(m, g, A)
		a = m.M
		B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46564(m, g, B)
		a = m.M
		Fn46582(m, d+16)
		a = m.M
		Fn9018(m, d, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+172)) = 11021644
	h = l0 + 188
	c = *I(p.Add(a, v(u(l0))+192))
	if c == 0 {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, h, C)
		a = m.M
		D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, h, D)
		a = m.M
		E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < E {
		} else {
			F = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, F)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	j = l0 + 176
	e = *I(p.Add(a, v(u(l0))+180))
	if e == 0 {
	} else {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46564(m, j, G)
		a = m.M
		H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46564(m, j, H)
		a = m.M
		Fn46582(m, e+16)
		a = m.M
		Fn9018(m, e, 40)
		a = m.M
	}
	J = i(*S(p.Add(a, v(u(l0))+171)))
	if -1 < J {
	} else {
		K = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, K)
		a = m.M
	}
	L = i(*S(p.Add(a, v(u(l0))+159)))
	if -1 < L {
	} else {
		N = *I(p.Add(a, v(u(l0))+148))
		Fn9058(m, N)
		a = m.M
	}
	O = i(*S(p.Add(a, v(u(l0))+147)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(l0))+136))
		Fn9058(m, P)
		a = m.M
	}
	Q = i(*S(p.Add(a, v(u(l0))+135)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, v(u(l0))+124))
		Fn9058(m, R)
		a = m.M
	}
	T = i(*S(p.Add(a, v(u(l0))+123)))
	if -1 < T {
	} else {
		U = *I(p.Add(a, v(u(l0))+112))
		Fn9058(m, U)
		a = m.M
	}
	V = i(*S(p.Add(a, v(u(l0))+111)))
	if -1 < V {
	} else {
		W = *I(p.Add(a, v(u(l0))+100))
		Fn9058(m, W)
		a = m.M
	}
	X = i(*S(p.Add(a, v(u(l0))+95)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+84))
		Fn9058(m, Y)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11064464
	*I(p.Add(a, u(l0))) = 11064336
	Z = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < Z {
	} else {
		aa = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, aa)
		a = m.M
	}
	return l0
}
func Fn51569(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, D, q, l, f, e, n, g, c, d, r, E, F, s, G i
	var t, w, H, K, x, L, y, N, o, z, A i
	var O, P, Q, C, R, T, U j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = base.I32_div_s(k-h, i(48))
	if k == h {
		goto b
	}
	q = 62 - base.I32_clz(D)<<1
c:
	Fn51575(m, h, k, q, 1)
	a = m.M
	l = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	if l == f {
		n = l
		goto a
	}
	e = l + 48
d:
	if e == f {
		n = e
		goto a
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(e+-48)), 0, 8)))
	if O != P {
		e = e + 48
		goto d
	}
	g = e + -48
e:
	if g+96 != f {
		goto f
	}
	z = g
g:
	A = z + 48
h:
	return A
b:
	q = 0
	goto c
a:
	if n == f {
		A = f
		goto h
	}
	g = n
	goto e
f:
	c = g
	d = g
i:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	if Q == C {
		o = c
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = C
	r = c + 56
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < E {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, F)
	a = m.M
k:
	s = d + 104
	R = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = R
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = G
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+115)), 0, 1))) = b(t)
	*B(p.Add(a, u(s))) = b(t)
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = T
	w = c + 80
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < H {
		goto l
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, K)
	a = m.M
l:
	x = d + 128
	U = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = U
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = L
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+139)), 0, 1))) = b(y)
	*B(p.Add(a, u(x))) = b(y)
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(N)
	o = c + 48
j:
	if d+144 != f {
		c = o
		d = d + 48
		goto i
	}
	z = o
	goto g
}
func Fn52010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, j, s, G, H, e, d, J, K, k, L, t, w, l, x, n i
	var N, y, z, A, O, P, Q, R, S, T, U, V, W, c, C, g i
	var D, f, E, X, o, h, F, q, Y, Z i
	if l4 == 0 {
		q = l1
		goto h
	}
	if l2 != 0 {
		goto i
	}
	r = l4 << 1
j:
	j = l1 + r
	s = l3 + l4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	e = l3
	d = l1
k:
	if H == 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l0))+108))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	k = m.T0[K].(func(*base.Module, i, i, i) i)(m, l0, e, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if k == 0 {
		goto l
	}
	if u(j) < u(d+k) {
		goto e
	}
	t = e + -1
	w = k
	l = d
m:
	x = 1
	n = t + x
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(N)
	y = l + x
	z = w + -1
	if z != 0 {
		t = n
		w = z
		l = y
		goto m
	}
	o = n
	h = y
f:
	F = o + 1
	if u(F) < u(s) {
		e = F
		d = h
		goto k
	}
	q = h
h:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(Y)
	return q - l1
e:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Z)
	return -1
i:
	r = l2 + -1
	goto j
a:
	E = d + 2
	if u(j) < u(E) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(f)
	X = 92
	*B(p.Add(a, u(d))) = b(X)
	o = e
	h = E
	goto f
n:
	f = 90
	goto a
b:
	D = d + 1
	if u(j) < u(D) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	o = e
	h = D
	goto f
o:
	if c == 26 {
		goto n
	}
	g = c
	goto b
p:
	f = 110
	goto a
g:
	C = i(*B(p.Add(a, u(e))))
	if C != 0 {
		f = C
		goto a
	}
	g = 0
	goto b
c:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 33 < c {
		goto q
	}
	switch c + -10 {
	case 0:
		goto p
	case 1, 2:
		g = c
		goto b
	case 3:
		goto r
	default:
	}
	if c != 0 {
		goto o
	}
	f = 48
	goto a
l:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	O = *I(p.Add(a, v(u(l0))+108))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if 1 < u(Q) {
		goto g
	}
	S = *I(p.Add(a, v(u(l0))+92))
	if S != 2 {
		goto c
	}
	T = *I(p.Add(a, v(u(l0))+108))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l0, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V == 0 {
		goto g
	}
	goto c
d:
	return 0
r:
	f = 114
	goto a
q:
	if c == 34 {
		f = c
		goto a
	}
	if c == 39 {
		f = c
		goto a
	}
	if c == 92 {
		f = c
		goto a
	}
	g = c
	goto b
}
func Fn52232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, y, d, z, A, C, D, E, F, G, f i
	var H, J, K, L, g, h, N, j, O, l, P, n, Q, R, S, T i
	var U, o, V, W, X, Y, Z, aa, ab, ac, q, ad, ae, af, ag, ah i
	var ai, e i
	_, _, _, _, _, _ = z, A, J, W, ae, ah
	r = m.G0
	c = r - 1168
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400693, 1))))
	if s != 1 {
		goto f
	}
	t = Fn52233(m, c+528, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
f:
	x = Fn52219(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.G0 = c + 1168
	return e
g:
	d = c + 16
	z = Fn9465(m, d, l1)
	a = m.M
	A = Fn52140(m, d, c+528, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9471(m, c+528, d)
	a = m.M
	if D == 0 {
		goto h
	}
	E = Fn9211(m, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+496)), 0, 4))) = 20
	if l2&16 == 0 {
		goto c
	}
	f = c + 1040
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
	J = Fn9475(m, 20, f, 128)
	a = m.M
	K = i(*B(p.Add(a, u(f))))
	if K == 0 {
		goto j
	}
	L = Fn9471(m, f, 276951)
	a = m.M
	if L != 0 {
		goto d
	}
j:
	g = 0
k:
	h = f + g
	if 127 == g {
		goto l
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(N)
	j = g + 1
	if j != 14 {
		g = j
		goto k
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	*I(p.Add(a, v(u(c))+4)) = 20
	*I(p.Add(a, u(c))) = d
	l = 1
	Fn52178(m, l, 0, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		e = l
		goto b
	}
a:
	return 0
c:
	e = 1
	goto b
e:
	aa = Fn52175(m, l0, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto m
	}
	e = 0
	goto b
h:
	Y = Fn52234(m, d, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = 1
		goto b
	}
	goto e
i:
	n = 1
	Q = Fn52234(m, d, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		e = n
		goto b
	}
	S = Fn52219(m, c+528, d, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto e
	}
	U = m.G1
	o = U + 496
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	W = Fn52175(m, l1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(o))) = V
	e = n
	goto b
l:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(O)
	goto d
m:
	ac = m.G1
	q = ac + 496
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ae = Fn52175(m, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9471(m, c+528, d)
	a = m.M
	if ag == 0 {
		goto n
	}
	ah = Fn52219(m, d, c+528, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(q))) = ad
	goto c
}
func Fn52290(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var z, o, d, A, e, C, f, g, q, r, a, h, s i
	var t, w, x, y, l, n j
	z = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(z)
	o = base.B2i32(l0 == 16) & base.B2i32(l1 < 0)
	if o == 1 {
		goto c
	}
	t = l1 >> 63
	x = l1 ^ t - t
d:
	y = base.I64_extend_i32_s(l0)
	l = x
	d = l2 + -1
e:
	n = base.I64_div_s(l, y)
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(base.I32_wrap_i64(l-n*y)+i(k[29]))), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(A)
	e = d + -1
	if n != 0 {
		l = n
		d = e
		goto e
	}
	if l0 != 10 {
		f = e
		goto b
	}
	if -1 < l1 {
		f = e
		goto b
	}
	C = 45
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(C)
	f = d + -2
b:
	if o == 0 {
		s = f
		goto f
	}
	g = -1
g:
	q = l2 + g
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 1))))
	switch r + -48 {
	case 0:
		a = 102
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	default:
	}
	switch r + -97 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	default:
	}
w:
	h = g + -1
	if h != -17 {
		g = h
		goto g
	}
	s = l2 + h
f:
	return s + 1
c:
	w = 3472328296227680304
	*J(p.Add(c, base.MemoryEA(m, v(u(l2+-16)), 0, 8))) = w
	*J(p.Add(c, base.MemoryEA(m, v(u(l2+-8)), 0, 8))) = w
	x = l1 ^ -1
	goto d
a:
	*B(p.Add(c, u(q))) = b(a)
	goto w
v:
	a = 48
	goto a
u:
	a = 49
	goto a
t:
	a = 50
	goto a
s:
	a = 51
	goto a
r:
	a = 52
	goto a
q:
	a = 53
	goto a
p:
	a = 54
	goto a
o:
	a = 55
	goto a
n:
	a = 56
	goto a
m:
	a = 57
	goto a
l:
	a = 97
	goto a
k:
	a = 98
	goto a
j:
	a = 99
	goto a
i:
	a = 100
	goto a
h:
	a = 101
	goto a
}
func Fn54105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, b, k, l, n, N, c, o, O, P, q, Q, R, T, U, V i
	var r, W, X, s, Y, Z, d, aa, ab, ac, t, w, ad, ae, x, af i
	var ag, y, ah, ai, z, A, C, D, aj, ak, E, al, am, e, an, ao i
	var ap, F, aq, ar, as, at, au, G, av, aw, f, ax, ay, az, H, g i
	var J, aA, K, aB, h i
	var aC j
	L = m.G0
	b = L - 16
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 47
	n = Fn9470(m, l3, l)
	a = m.M
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if N == l {
		goto d
	}
	c = k
e:
	if c != 0 {
		goto f
	}
	o = 0
g:
	C = l3
	D = o
h:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+-48)), 0, 4)))
	E = l2 + ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	e = m.T0[am].(func(*base.Module, i) i)(m, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if ap < 0 {
		goto i
	}
	F = e
j:
	Fn28087(m, l0, l4, C, D, F, 9359917, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn16360(m, l0, l4, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		K = 1
		goto k
	}
	at = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+-48)), 0, 4)))
	G = l2 + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	f = m.T0[aw].(func(*base.Module, i) i)(m, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if az < 0 {
		goto l
	}
	H = f
m:
	g = 0
	J = Fn28098(m, l0, l4, H, g, 32768, g, l5, g, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if J == 0 {
		h = 0
		goto b
	}
	K = J
k:
	Fn28089(m, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = K
b:
	m.G0 = b + 16
	return h
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-148)), 0, 4)))
	q = l2 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	aC = m.T0[R].(func(*base.Module, i) j)(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn46900(m, l1, aC, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		h = 1
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-48)), 0, 4)))
	s = r + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	d = m.T0[Z].(func(*base.Module, i) i)(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if ac < 0 {
		goto n
	}
	t = d
o:
	w = *I(p.Add(a, v(u(b))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-48)), 0, 4)))
	x = w + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	y = m.T0[ag].(func(*base.Module, i) i)(m, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if z < 0 {
		goto p
	}
	A = z
q:
	C = t
	D = A
	goto h
d:
	c = n
	goto e
f:
	o = c - l3
	goto g
a:
	return 0
n:
	t = ab
	goto o
p:
	A = ai
	goto q
i:
	F = ao
	goto j
l:
	H = ay
	goto m
}
func Fn54557(m *base.Module) int32 {
	a := m.M
	var o, b, q, r, s, t, w, x, y, d, z, g, A, B, h, e i
	var C, j, D, l, E, F, G, c, H, f, K, L, N, O, n i
	_ = q
	o = m.G0
	b = o - 16
	m.G0 = b
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18407728, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18407732, 4)))
	if r != s {
		goto e
	}
	Fn58989(m, 1464606, 507107, 1403)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 16
	return n
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18407784, 4)))
	if x == w {
		goto f
	}
	Fn58989(m, 203720, 507107, 1404)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	d = Fn9055(m, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	g = Fn9036(m, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706628
	Fn9040(m, g, 9706744, 3542)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = h
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, k[30])) = d
	e = h
h:
	C = *I(p.Add(a, k[31]))
	if u(e) < u(C) {
		goto i
	}
	n = 10
	goto d
c:
	return 0
i:
	j = Fn9055(m, 96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	l = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706628
	Fn9040(m, l, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	G = *I(p.Add(a, k[32]))
	c = Fn54551(m, j, e&65535, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, u(c))) = 11155652
	f = Fn9060(m, 1, 16384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+88)) = f
	if f == 0 {
		n = 13
		goto d
	}
	*I(p.Add(a, v(u(c))+92)) = (f + 8191) & -8192
	L = *I(p.Add(a, k[30]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn54558(m, L, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = e + 1
	goto h
}
func Fn55119(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, c, q, r, h, d, s, g, t, w, x, k, y, z, A, C i
	var l, D, E, F, G, e, H, K, L, N, O, P, Q, R, n, S i
	var f i
	var T, U, W, X j
	_, _, _ = K, O, Q
	o = m.G0
	c = o - 176
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = l1 & -512
	T = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	U = *J(p.Add(a, v(u(c))+168))
	if v(U) <= v(T) {
		f = 0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18408976, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(c))+167)) = b(h)
	*I(p.Add(a, v(u(c))+160)) = h
	*I(p.Add(a, v(u(c))+20)) = 11159656
	*I(p.Add(a, v(u(c))+16)) = 23336
	d = Fn9012(m, 12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c + 160
	*I(p.Add(a, v(u(d))+4)) = c + 168
	*I(p.Add(a, v(u(c))+8)) = d
	g = Fn55003(m, 100, 1800, 5, c+8, 0, c+167)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(c))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if l == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(c))+8))
	m.T0[l].(func(*base.Module, i))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
d:
	if g != 0 {
		f = g
		goto b
	}
	G = i(*B(p.Add(a, v(u(c))+167)))
	if G&1 == 0 {
		f = g
		goto b
	}
	e = Fn52838(m, c+8, 3, 11844)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	K = Fn9639(m, e+4, 57839, 51)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	Q = Fn59015(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 345232
	n = 1815
	Fn52178(m, n, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = n
b:
	m.G0 = c + 176
	return f
a:
	return 0
c:
	w = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if k == 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(c))+8))
	m.T0[k].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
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
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn59015(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn55554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, K, t, L, w, f, x, y, z, A, g, N, O, B, P i
	var h, C, c, D, l, E, n, Q, R, o, q, r, d, S, T, V i
	var W, X, Y, Z, F, G, aa, s, ab, ac, e i
	var ad, ae j
	_ = Y
	H = m.G0
	b = H - 32
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if K != 0 {
		e = 0
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 353
	*I(p.Add(a, v(u(b))+24)) = 338043
	ad = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = ad
	Fn52839(m, t+20, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4)))
	f = *I(p.Add(a, v(u(l0))+v(k[33])))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	y = 4000
	if u(y) < u(x) {
		goto c
	}
	z = y
d:
	A = z + 256
	*I(p.Add(a, v(u(l1))+20)) = A
	g = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	O = *I(p.Add(a, v(u(f))+4))
	if O != 0 {
		goto e
	}
	B = g
f:
	P = *I(p.Add(a, u(f)))
	if P != 1 {
		goto g
	}
	h = B
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4))) = h
	C = h + A
	c = C + 4096
	D = (C + 4103) & -8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	ae = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(D)+base.I64_extend_i32_u(E)) <= v(ae) {
		o = l
		q = E
		goto i
	}
	n = Fn59052(m, w, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		r = g
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = n
	q = R
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + D
	r = o + q
j:
	if c == 0 {
		goto k
	}
	base.MemoryFill(m, r, i(0), c)
k:
	*I(p.Add(a, v(u(l1))+16)) = r
	d = *I(p.Add(a, v(u(l0))+v(k[33])))
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), u(S))
	T = base.AtomicLoad32_8u(m, d, i(48))
	if T != 1 {
		goto l
	}
	V = 0
	base.AtomicStore32_8(m, d, i(48), V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn57688(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = Z + 1
l:
	F = *I(p.Add(a, v(u(l1))+16))
	if F != 0 {
		goto m
	}
	*I(p.Add(a, u(b))) = c
	G = 1037
	Fn52178(m, G, 0, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = G
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	z = x
	goto d
e:
	B = N << 1
	goto f
g:
	h = g
	goto h
m:
	s = 0
	ab = *I(p.Add(a, v(u(l1))+44))
	if ab == s {
		e = s
		goto b
	}
	ac = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+40)) = (F + ac + 4095) & -4096
	e = s
	goto b
}
func Fn55720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, q, r, s, t, e, w, d, x, f, g, y, z, A i
	var C, D, E, h, F, G, H, K, k, L, N, O, c, P, Q, R i
	var S, T, U, V, W i
	var X, l, Y, Z j
	_, _, _ = Q, T, V
	n = m.G0
	b = n - 176
	m.G0 = b
	o = base.AtomicLoad32_8u(m, l0, i(86))
	if o != 1 {
		goto b
	}
	X = Fn55722(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	if e == 0 {
		d = l2
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6588, 1))))
	d = l2 & base.B2i32(w&8 == 0)
c:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = x
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto d
	}
	y = m.T0[g].(func(*base.Module, i) i)(m, base.I32_wrap_i64(l))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+160)) = y
d:
	A = Fn55723(m, l0, 0, 1, X, l1, d, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(b))+172))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if k == 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(b))+160))
	m.T0[k].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
f:
	if d|A != 0 {
		goto b
	}
	c = Fn52838(m, b+8, 1, 11975)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	Q = Fn9639(m, c+4, 58185, 39)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	V = Fn59015(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
a:
	return
e:
	D = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if h == 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+160))
	m.T0[h].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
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
g:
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
h:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn59015(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn56217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, f, o, q, g, r, c, s, t, w, x, y, z, A i
	var B, C, D, E, h, F, G, H, J, d, K, L, N, O, P, Q i
	var R, T, U, k, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af i
	var ag, ah i
	var ai, aj, ak j
	_, _ = L, ab
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 276, 4)))
	g = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = Fn11138(m, b+4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, g, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
g:
	if x == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 276, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	d = Fn11138(m, b+4, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = Fn46405(m, H, d, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < R {
		goto i
	}
	T = *I(p.Add(a, u(d)))
	Fn9058(m, T)
	a = m.M
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 280, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	e = Fn11138(m, b+4, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = Fn46345(m, X, e, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto c
	}
	ah = *I(p.Add(a, u(e)))
	Fn9058(m, ah)
	a = m.M
c:
	m.G0 = b + 16
	return
f:
	z = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto k
	}
	B = *I(p.Add(a, u(c)))
	Fn9058(m, B)
	a = m.M
k:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
h:
	O = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
l:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
j:
	ad = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto m
	}
	af = *I(p.Add(a, u(e)))
	Fn9058(m, af)
	a = m.M
m:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
}
func Fn56229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, f, o, q, g, r, c, s, t, w, x, y, z, A i
	var B, C, D, E, h, F, G, H, J, d, K, L, N, O, P, Q i
	var R, T, U, k, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af i
	var ag, ah i
	var ai, aj, ak j
	_, _ = L, ab
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 276, 4)))
	g = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = Fn11138(m, b+4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, g, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
g:
	if x == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 276, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	d = Fn11138(m, b+4, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = Fn46405(m, H, d, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < R {
		goto i
	}
	T = *I(p.Add(a, u(d)))
	Fn9058(m, T)
	a = m.M
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 280, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	e = Fn11138(m, b+4, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = Fn46345(m, X, e, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto c
	}
	ah = *I(p.Add(a, u(e)))
	Fn9058(m, ah)
	a = m.M
c:
	m.G0 = b + 16
	return
f:
	z = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto k
	}
	B = *I(p.Add(a, u(c)))
	Fn9058(m, B)
	a = m.M
k:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
h:
	O = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
l:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
j:
	ad = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto m
	}
	af = *I(p.Add(a, u(e)))
	Fn9058(m, af)
	a = m.M
m:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
}
func Fn57363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, l, F, n, o, q, G, H, e, d, r, f, s, t, w i
	var K, x, g, L, N, O, h, y, P, Q, R, T, U, V, W, X i
	var Y, Z, c, z, A, aa, C, D, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq, ar j
	_, _, _, _ = Q, aa, ab, ai
	E = m.G0
	b = E - 8240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	l = Fn15420(m, l0+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = 1
	*I(p.Add(a, v(u(l0))+144)) = l1
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if o == n {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if G == 0 {
		goto b
	}
	H = Fn11504(m, q, l1)
	a = m.M
	g = H
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = an
	*I(p.Add(a, u(b))) = L
	N = Fn9423(m, b+48, 8192, g, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	if u(N+-1) <= 8190 {
		goto e
	}
	h = 0
	c = h
	z = h
	A = h
f:
	aa = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	C = b + 32
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	D = c & 255
j:
	ab = Fn9639(m, l, C, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(b))+32))
	am = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, al, am&2147483647)
	a = m.M
l:
	m.G0 = b + 8240
	return l0
a:
	return 0
b:
	e = n
	d = -40
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 4)))
	if l1 < f {
		goto n
	}
	if l1 < r+f {
		goto o
	}
n:
	s = d + 4
	if s != 0 {
		e = r + e
		d = s
		goto m
	}
	g = 0
	goto c
o:
	t = 0
	w = e + l1 - f
	if w < t {
		x = t
		goto p
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w*24+i(k[35]))), 0, 4)))
	x = K
p:
	g = x
	goto c
d:
	ah = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn15421(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
e:
	y = b + 48
	P = Fn9478(m, y)
	a = m.M
	Q = Fn7953(m, b+32, y, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		X = *I(p.Add(a, v(u(b))+36))
		Y = *I(p.Add(a, v(u(b))+32))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
		c = Z
		z = X
		A = Y
		goto f
	}
	T = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, v(u(b))+32))
	W = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, V, W&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
k:
	ad = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ae {
		goto r
	}
	af = *I(p.Add(a, v(u(b))+32))
	ag = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, af, ag&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
g:
	C = A
	goto h
i:
	D = z
	goto j
}
func Fn57383(m *base.Module) {
	a := m.M
	var q, c, r, e, s, t, w, x, y, z, A, C, D, g, E, h i
	var F, l, G, n, d, H, f, K, o, L, N, O, P, Q i
	var R j
	_, _, _ = y, A, O
	q = m.G0
	c = q - 16
	m.G0 = c
	r = base.AtomicLoad32_8u(m, i(0), i(18416196))
	if r != 1 {
		goto b
	}
	e = 0
	base.AtomicStore32_8(m, e, i(18416196), e)
	*B(p.Add(a, base.MemoryEA(m, 0, 18416168, 1))) = b(e)
	Fn53359(m, 14862156)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 737
	*I(p.Add(a, v(u(c))+8)) = 518255
	R = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = R
	Fn52839(m, 18411944, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416169, 1))))
	if x == w {
		goto c
	}
	y = Fn57385(m, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = Fn57386(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*S(p.Add(a, k[36])))
	if -1 < D {
		goto d
	}
	g = 0
	E = *I(p.Add(a, k[37]))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(g)
	*I(p.Add(a, k[38])) = g
e:
	F = i(*S(p.Add(a, k[39])))
	if -1 < F {
		goto f
	}
	l = 0
	G = *I(p.Add(a, k[40]))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(l)
	*I(p.Add(a, k[41])) = l
g:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18416176, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, 0, 18416180, 1))) = b(d)
	*I(p.Add(a, k[42])) = d
	*B(p.Add(a, k[43])) = b(d)
	Fn57387(m, 18416108)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18411944), 4))), u(f))
	K = base.AtomicLoad32_8u(m, f, i(18411972))
	if K != 1 {
		goto h
	}
	o = 0
	base.AtomicStore32_8(m, o, i(18411972), o)
	L = *I(p.Add(a, k[44]))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = P + 1
h:
	Fn53150(m, 18411944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
d:
	h = 0
	*B(p.Add(a, k[36])) = b(h)
	*B(p.Add(a, k[37])) = b(h)
	goto e
f:
	n = 0
	*B(p.Add(a, k[39])) = b(n)
	*B(p.Add(a, k[40])) = b(n)
	goto g
}
func Fn57449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o j
	var q, r, s, t, w, x, y i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	k = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = b<<(uint(c)%64) | b&d<<(uint(e)%64) | (b&f<<(uint(g)%64) | b&h<<(uint(k)%64)) | (j(v(b)>>(uint(k)%64))&h | j(v(b)>>(uint(g)%64))&f | (j(v(b)>>(uint(e)%64))&d | j(v(b)>>(uint(c)%64))))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = l<<(uint(c)%64) | l&d<<(uint(e)%64) | (l&f<<(uint(g)%64) | l&h<<(uint(k)%64)) | (j(v(l)>>(uint(k)%64))&h | j(v(l)>>(uint(g)%64))&f | (j(v(l)>>(uint(e)%64))&d | j(v(l)>>(uint(c)%64))))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(k)%64)) | (j(v(n)>>(uint(k)%64))&h | j(v(n)>>(uint(g)%64))&f | (j(v(n)>>(uint(e)%64))&d | j(v(n)>>(uint(c)%64))))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(k)%64)) | (j(v(o)>>(uint(k)%64))&h | j(v(o)>>(uint(g)%64))&f | (j(v(o)>>(uint(e)%64))&d | j(v(o)>>(uint(c)%64))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	r = 24
	s = 65280
	t = 8
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0, 508)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return 0
	}
	return base.B2i32(q<<(uint(r)%32)|q&s<<(uint(t)%32)|(i(u(q)>>(uint(t)%32))&s|i(u(q)>>(uint(r)%32))) == x)
}
func Fn57487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, l, z, P, Q, R, T, U, V, W, X i
	var Y, Z, c, A, C, aa, D, E, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq, ar, as j
	_, _, _, _ = Q, aa, ab, ai
	F = m.G0
	b = F - 8240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294979858
	d = 12562
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if q == o {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == 0 {
		goto b
	}
	K = Fn11504(m, r, d)
	a = m.M
	h = K
c:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ao
	*J(p.Add(a, u(b))) = an
	N = Fn9423(m, b+48, 8192, h, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	if u(N+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	aa = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 32
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	ab = Fn9639(m, n, D, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(b))+32))
	am = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, al, am&2147483647)
	a = m.M
l:
	m.G0 = b + 8240
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	if d < g {
		goto n
	}
	if d < s+g {
		goto o
	}
n:
	t = e + 4
	if t != 0 {
		f = s + f
		e = t
		goto m
	}
	h = 0
	goto c
o:
	w = 0
	x = f + d - g
	if x < w {
		y = w
		goto p
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[35]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn15421(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 48
	P = Fn9478(m, z)
	a = m.M
	Q = Fn7953(m, b+32, z, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		X = *I(p.Add(a, v(u(b))+36))
		Y = *I(p.Add(a, v(u(b))+32))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
		c = Z
		A = X
		C = Y
		goto f
	}
	T = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, v(u(b))+32))
	W = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, V, W&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
k:
	ad = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ae {
		goto r
	}
	af = *I(p.Add(a, v(u(b))+32))
	ag = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, af, ag&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto d
g:
	D = C
	goto h
i:
	E = A
	goto j
}
func Fn57670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, E, F, e, f, l, n, o, q, r, s, t, G, w, H i
	var g, x, y, z, K, L, N, d, O, A, h, C, P, Q, R, S i
	var T, U, V, W, X, k i
	var Y, Z, aa, ab, ac j
	D = m.G0
	c = D - 32
	m.G0 = c
	if l1 != l2 {
		goto e
	}
	Fn58989(m, 207286, 517944, 781)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	return k
d:
	k = 1
	goto b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if F != 0 {
		goto g
	}
	e = l1
	f = l1 + 1
	l = 11
h:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n != o {
		goto i
	}
	q = 1
	r = l + -1
	if r != 0 {
		e = e + q
		f = f + q
		l = r
		goto h
	}
	s = 0
j:
	if s == 0 {
		base.MemoryFill(m, l2, i(0), i(512))
		goto d
	}
g:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = Y
	t = 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 4))) = G
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w == 1 {
		goto k
	}
	if w != 0 {
		goto l
	}
	Fn58989(m, 0, 517944, 823)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	s = n - o
	goto j
l:
	Fn58989(m, 0, 517944, 870)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
k:
	g = 0
	x = 12
	y = l1 + x
	z = l2 + x
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn52390(m, y, 496, z, K, L, 5, N, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == -1 {
		k = g
		goto b
	}
	A = 500 - d
	if A == 0 {
		goto m
	}
	base.MemoryCopy(m, z+d, y+d, A)
m:
	h = 0
	C = l2 + 480
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+12))
	S = Fn52390(m, C, 32, c, P, Q, 5, R, h, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		k = h
		goto b
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+488)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+504)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+496)), 0, 8))) = ac
	U = i(*B(p.Add(a, v(u(l2))+4)))
	V = U | 128
	*B(p.Add(a, v(u(l2))+4)) = b(V)
	goto d
f:
	return 0
}
func Fn57701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, c, f, Q, R, T, r, s, t, U, V, W, X, Y, w, Z i
	var n, x, d, o, y, z, A, C, g, aa, e, q, h, D, E, F i
	var l, G, K, L, ab, ac, ad, ae i
	var af, ag, ah, N, O, ai j
	_ = ac
	P = m.G0
	c = P - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	R = i(*B(p.Add(a, v(u(f))+54)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = l0
	T = i(*S(p.Add(a, v(u(f))+42)))
	if T < 0 {
		goto c
	}
	r = 101
d:
	s = f + r
	*I(p.Add(a, v(u(l1))+4)) = s
	t = Q | R<<8
	if t == 0 {
		goto e
	}
	U = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424968, 1))))
	if V == U {
		goto f
	}
	af = *J(p.Add(a, k[45]))
	w = s
	N = af
g:
	Z = 0
	O = N*1103515245 + 12345
	*J(p.Add(a, k[45])) = O
	n = *I(p.Add(a, k[46]))
	x = n + -1
	ai = base.I64_rem_u_s(O, base.I64_extend_i32_u(t))
	d = w
	o = base.I32_wrap_i64(ai)
h:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	z = 8
	A = y<<(uint(z)%32) | i(u(y)>>(uint(z)%32))
	C = A & 65535
	g = d & (Z - n)
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if -1 < aa {
		e = C
		goto a
	}
	if A&65535 != 0 {
		goto i
	}
	e = 0
a:
	if u(n) <= u(e) {
		goto j
	}
	if e != 0 {
		goto k
	}
	q = 0
l:
	*I(p.Add(a, v(u(l1))+4)) = q
	if o != 0 {
		d = q
		o = o + -1
		goto h
	}
e:
	m.G0 = c + 32
	return
c:
	r = 99
	goto d
j:
	h = *I(p.Add(a, v(u(g))+34))
	D = 24
	E = 65280
	F = 8
	l = *I(p.Add(a, v(u(g))+4))
	G = 24
	K = 65280
	L = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = l<<(uint(G)%32) | l&K<<(uint(L)%32) | (i(u(l)>>(uint(L)%32))&K | i(u(l)>>(uint(G)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h<<(uint(D)%32) | h&E<<(uint(F)%32) | (i(u(h)>>(uint(F)%32))&E | i(u(h)>>(uint(D)%32)))
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = x & d
	ab = *I(p.Add(a, k[47]))
	ac = Fn9386(m, ab, 1557723, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = Fn7923(m)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = 1
		*B(p.Add(a, k[48])) = b(X)
		ah = base.I64_div_s(ag, j(1000))
		Y = *I(p.Add(a, v(u(l1))+4))
		w = Y
		N = ah
		goto g
	}
b:
	return
i:
	e = x & (d + C)
	goto a
k:
	q = g + e
	goto l
}
func Fn58051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var F u
	a := m.M
	var e, G, c, k, l, q, r, K, L, N, s, t, O, P, Q, w i
	var R, S, T, x, V, y, f, W, z, g, n, X, Y, Z, aa, ab i
	var ac, A, C, ad, ae, D, af, o i
	var d, E, ag j
	_, _, _, _ = K, O, W, ac
	e = 0
	d = 0
	G = m.G0
	c = G - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4)))
	l = 1
	*J(p.Add(a, v(u(l0))+544)) = d
	q = l0 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1128, 1))) = b(l)
	*I(p.Add(a, v(u(l0))+1084)) = e
	*J(p.Add(a, v(u(l0))+1076)) = d
	r = l0 + 564
	*I(p.Add(a, v(u(l0))+548)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 4))) = e
	*I(p.Add(a, u(q))) = r
	K = 556
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4)))))
	N = L + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4))), u(N))
	*J(p.Add(a, u(l0))) = d
	s = l0 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	*I(p.Add(a, v(u(l0))+540)) = e
	*J(p.Add(a, v(u(l0))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = e
	t = l0 + 20
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, u(s))) = t
	O = 12
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	Q = P + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(Q))
	*J(p.Add(a, v(u(l0))+1104)) = 12231
	*J(p.Add(a, v(u(l0))+1096)) = d
	*H(p.Add(a, v(u(l0))+1088)) = h(e)
	*B(p.Add(a, v(u(l0))+1090)) = b(e)
	*I(p.Add(a, v(u(l0))+1112)) = l0
	Fn57559(m, l0)
	a = m.M
	w = *I(p.Add(a, v(u(l0))+1100))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+w<<2)), 14862256, 1))))
	if R != 1 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+1100)) = k
e:
	if k != 2 {
		goto b
	}
	if w != 2 {
		goto b
	}
	S = i(*B(p.Add(a, v(u(l0))+1090)))
	if S != 1 {
		goto c
	}
	T = *I(p.Add(a, v(u(l0))+1092))
	Fn57557(m, 18416520, T)
	a = m.M
	x = 0
	*I(p.Add(a, v(u(l0))+1092)) = x
	*B(p.Add(a, v(u(l0))+1090)) = b(x)
	V = *I(p.Add(a, v(u(l0))+1100))
	if V != 2 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1100)) = 0
c:
	*I(p.Add(a, v(u(l0))+1100)) = 2
b:
	y = 0
	if l2 == y {
		o = y
		goto d
	}
	f = l1 + 472
	if l3&16384 == 0 {
		goto f
	}
	W = base.AtomicFence(m)
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if z < 1 {
		goto g
	}
	g = z
h:
	F++
	if F&16383 == 0 {
		base.SpinRelax()
	}
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(g+-1)))
	if n == g {
		goto i
	}
	if 0 < n {
		g = n
		goto h
	}
g:
	E = base.I64_extend_i32_u(i(506572)) | 11991548690432
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = E
	Fn58609(m, f, 0, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	A = 64
k:
	C = Fn53755(m, l0, 8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = A
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	D = i(u(ae)>>22) & 3
	if u(D+-2) < 2 {
		o = 1
		goto d
	}
	switch D {
	default:
	case 1:
		goto l
	}
	o = 0
d:
	m.G0 = c + 32
	return o
i:
	Z = 2792
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 522, 2))) = h(Z)
	*I(p.Add(a, v(u(l1))+512)) = 506572
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+376)), 0, 4)))
	ac = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(492), 4))), base.Ui32(ab)))
	goto j
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 2794
	*I(p.Add(a, v(u(c))+24)) = 506572
	ag = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ag
	Fn58614(m, f, 0, c+8)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		A = 256
		goto k
	}
a:
	return 0
l:
	Fn58989(m, 0, 506572, 2808)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, n, o, q, r, f, s, t, w, x, y, e, z, A i
	var C, D, E, F, G, H, K, L i
	var g, N, h, O, P j
	_ = H
	l = m.G0
	c = l - 48
	m.G0 = c
	if u(l1) < u(l2) {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+20)) = d
	*B(p.Add(a, v(u(c))+16)) = b(d)
	*J(p.Add(a, v(u(c))+8)) = 6605659701760
	g = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870568, 4))))
	N = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 65612, 4))))
	h = g * N
	O = *J(p.Add(a, base.MemoryEA(m, 0, 18459624, 8)))
	if v(O) <= v(h+g) {
		goto d
	}
	if l1 == l2 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+72))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 65616, 4)))
	base.MemoryCopy(m, n+o, l0+76, l2)
b:
	q = Fn58147(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	f = *I(p.Add(a, u(l0)))
	if f == -1 {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+72))
	t = *I(p.Add(a, k[51]))
	w = Fn57613(m, c+8, 1429907, f, s, h, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+v(k[52])))
	*I(p.Add(a, v(u(l0))+v(k[52]))) = y + 1
	if w == 10 {
		goto g
	}
d:
	*I(p.Add(a, v(u(l0))+60)) = 60
g:
	e = l1 - l2
	if e == 0 {
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+72))
	base.MemoryCopy(m, z, l0+l2+76, e)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 65616, 4))) = e
i:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 65624, 8)))
	*J(p.Add(a, v(u(l0))+v(k[50]))) = P + base.I64_extend_i32_u(l1)
j:
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(C))
	D = base.AtomicLoad32_8u(m, l0, i(32))
	if D != 1 {
		goto k
	}
	E = 0
	base.AtomicStore32_8(m, l0, i(32), E)
	F = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = K + 1
k:
	m.G0 = c + 48
	return
f:
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 65616, 4)))
	*I(p.Add(a, v(u(l0))+v(k[49]))) = A + l1
	goto i
e:
	*I(p.Add(a, v(u(l0))+60)) = 13
	goto j
a:
	return
}
func Fn58867(m *base.Module) int32 {
	a := m.M
	var G, d, H, g, K, c, L, s, k, N, O, P, h, t, w, Q i
	var R, x, l, n, o, e, y, z, A, S, T, V, q, r, C, f i
	var W, X, Y, Z, aa i
	var D, E, ab, F j
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516768, 4)))
	d = Fn58868(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 488, 4))) = 65536
	g = 0
	*B(p.Add(a, v(u(d))+453)) = b(g)
	K = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, v(u(d))+36)) = K | 536870912
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4))), u(g))
	c = Fn59055(m, g, 52, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	s = c + 16
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	k = c + 24
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = N
	*I(p.Add(a, u(s))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	P = O + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), u(P))
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	E = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(t)+16) <= v(E) {
		l = h
		n = h
		o = t
		F = E
		goto c
	}
	w = Fn59052(m, c, 16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	x = *I(p.Add(a, v(u(c))+20))
	ab = j(*U(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4))))
	l = w
	n = x
	o = R
	F = ab
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = o + 16
	e = l + o
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	*I(p.Add(a, v(u(e))+4)) = 24253
	*I(p.Add(a, v(u(e))+8)) = 24254
	y = 24255
	*I(p.Add(a, u(e))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if v(base.I64_extend_i32_u(z)+24) <= v(F) {
		q = n
		r = z
		C = y
		goto d
	}
	A = Fn59052(m, c, 20)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	V = *I(p.Add(a, u(e)))
	q = A
	r = T
	C = V
d:
	f = q + r
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 17179869184
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = r + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 4
	*I(p.Add(a, u(f))) = e
	W = m.T0[C].(func(*base.Module, i, i) i)(m, e, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+188)) = f
	*I(p.Add(a, v(u(f))+4)) = W
	Y = *I(p.Add(a, v(u(d))+484))
	if Y == 0 {
		goto e
	}
	Fn58989(m, 1088487, 503479, 486)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18516796, 4)))
	*I(p.Add(a, v(u(d))+308)) = aa
	return d
}
func Fn58964(m *base.Module, l0 int32) {
	a := m.M
	var h, l, c, n, f, g, o, q, r, s, t, w, d, x, y, z i
	var A, C, D, E, F, G, H, K, L, e, N, O, P, Q, R, S i
	var T, V j
	_, _ = C, R
	h = 0
	l = m.G0
	c = l - 96
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	f = n + 80
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if g&4 == h {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 186, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = o
	base.MemoryCopy(m, c+16|1, l0+251, i(64))
	q = 1
	*B(p.Add(a, v(u(c))+16)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 617
	*I(p.Add(a, v(u(c))+88)) = 338297
	T = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+8)) = T
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, r+256, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn55719(m, f, c+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	d = *I(p.Add(a, k[53]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(256), 4))), u(w))
	x = base.AtomicLoad32_8u(m, d, i(284))
	if x != 1 {
		goto b
	}
	y = 0
	base.AtomicStore32_8(m, d, i(284), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = D + 1
b:
	if g&2 == 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 186, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = E
	base.MemoryCopy(m, c+16|1, l0+187, i(64))
	F = 1
	*B(p.Add(a, v(u(c))+16)) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 617
	*I(p.Add(a, v(u(c))+88)) = 338297
	V = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(c))) = V
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, G+256, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn55719(m, f, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	e = *I(p.Add(a, k[53]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(256), 4))), u(L))
	N = base.AtomicLoad32_8u(m, e, i(284))
	if N != 1 {
		goto c
	}
	O = 0
	base.AtomicStore32_8(m, e, i(284), O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = S + 1
c:
	m.G0 = c + 96
	return
a:
	return
}
func Fn59687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, e, d, r, h, s, t, w, x, k, y, g, f, z, A, c i
	var C, D, E, F, G, H, K, L, o, N, O, P, Q, R, S, T i
	var l, U, V, W, X, Y, Z i
	var n, aa j
	_, _, _ = N, Q, U
	q = m.G0
	e = q - 16
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(l2) < 1114112 {
		goto g
	}
	g = d + 36
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l1 == 0 {
		goto e
	}
	if f&4194303 != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < z {
		goto a
	}
	Fn60158(m, d, l2, f|l1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if !(l2 < r) {
		g = d + 44
		goto c
	}
	h = i(u(l2) >> 4)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+h)), 52, 1))))
	if s == 0 {
		t = *I(p.Add(a, u(d)))
		g = t + h<<2
		goto c
	}
	w = *I(p.Add(a, v(u(d))+12))
	x = *I(p.Add(a, u(d)))
	k = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+h<<(uint(k)%32))), 0, 4)))
	g = w + y<<(uint(k)%32) + l2&15<<(uint(k)%32)
	goto c
e:
	if f&2097152 != 0 {
		goto h
	}
	c = Fn60392(m, 152)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	D = 0
	*B(p.Add(a, v(u(c))+20)) = b(D)
	*J(p.Add(a, v(u(c))+12)) = 4294967321
	*I(p.Add(a, v(u(c))+8)) = c + 52
	*I(p.Add(a, v(u(c))+4)) = 11514844
	*I(p.Add(a, u(c))) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = 4785074604081152
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 1 <= E {
		goto j
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn60158(m, F, l2, f&-4194304|G|2097152, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+12)) = 0
	Fn60631(m, l0+8, c, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = *I(p.Add(a, u(l3)))
	if 0 < L {
		goto a
	}
	o = f & 2097151
	if o == 0 {
		l = c
		goto f
	}
	N = Fn60237(m, c, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	l = c
f:
	U = Fn60237(m, l, l1)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto a
	}
b:
	return
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < Z {
		goto a
	}
	*I(p.Add(a, u(l3))) = 7
	goto a
j:
	W = Fn60245(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Fn60393(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+f&2097151<<2)), 0, 4)))
	l = T
	goto f
d:
	P = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Q = Fn59239(m, e+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto b
}
func Fn59969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, n, o, D, q, f, d, g, E, F, G, J, r i
	var c, s, K, L, N, O, P, Q, R, S, T, U, V, t, W, h i
	var e, w, x, y, X, Y, z, A, Z, aa, ab, ac, ad, ae, af, B i
	var ag, C i
	_, _ = O, ab
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = j<<2 + l0
	l = 12
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 4)))
	n = l0 + l
	if b != 0 {
		goto c
	}
	o = n
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = j
	f = k + 8
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if -1 < g {
		goto b
	}
	if g < D {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g <= E {
		goto b
	}
f:
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	r = q + -1
	if 1 < r {
		q = r
		f = f + -4
		goto e
	}
	c = *I(p.Add(a, v(u(l0))+36))
	s = c + -1
	if b != 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0+s<<2+40)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 68, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l1, K, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+s<<1+60)), 0, 2))))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 60, 4)))
	t = m.T0[V].(func(*base.Module, i, i) i)(m, l1, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = t
	if c < 2 {
		goto i
	}
	h = c<<1 + l0 + 56
	e = c<<2 + l0 + 32
	w = c + -1
	x = t
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 4)))
	if y != 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = 1
	A = X
l:
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 68, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, l1, A, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 60, 4)))
	B = m.T0[af].(func(*base.Module, i, i) i)(m, l1, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = B
	C = w + -1
	if 0 < C {
		h = h + -2
		e = e + -4
		w = C
		x = B
		goto j
	}
i:
	return
c:
	o = b + 8
	goto d
a:
	return
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = 0
	A = x - Y
	goto l
}
func Fn60273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, H, K, L, N, O, s, j, t, P, l, n, Q, w, x, o i
	var b, q, r, y, c, d, f, g, e, z, A, R, S, T, U, h i
	var V, C, W, X, D, E, F, Y i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if G|H != 0 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(l0))+20)))
	if K&1 != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+16))
	N = Fn60274(m, l0, L+l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, v(u(l0))+8))
	if u((l3+-1)&255) <= 1 {
		goto e
	}
	l = s
	n = 1
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, v(u(l0))+28))
	x = l
	o = n
	b = Q
	q = 0
	r = 1
f:
	y = 2
	c = x
	d = w + q<<(uint(y)%32)
	f = l1 + o<<(uint(y)%32)
	g = o
	e = q
g:
	if c <= b {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
	D = c
	E = g
	F = e + 1
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j+r<<2)), 0, 4)))
	x = D
	o = E
	b = Y
	q = F
	r = r + 1
	goto f
a:
	return
b:
	return
e:
	t = 0
	if s != 0 {
		l = t
		n = t
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = P
	n = 1
	goto c
j:
	if b == 1114112 {
		goto k
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = S
	E = g + 1
	F = e
	goto i
h:
	if b <= c {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	z = 4
	A = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = R
	d = d + z
	f = f + z
	g = g + A
	e = e + A
	goto g
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1114112
	*I(p.Add(a, v(u(l0))+28)) = j
	*I(p.Add(a, v(u(l0))+8)) = w
	*I(p.Add(a, v(u(l0))+16)) = e + 1
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+12)) = U
	*I(p.Add(a, v(u(l0))+32)) = T
	h = *I(p.Add(a, v(u(l0))+36))
	if h == 0 {
		goto a
	}
	if h == 11206224 {
		goto d
	}
	V = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if C == V {
		goto l
	}
	W = *I(p.Add(a, k[54]))
	m.T0[C].(func(*base.Module, i, i))(m, W, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	*J(p.Add(a, v(u(l0))+36)) = 0
	goto a
l:
	Fn9058(m, h)
	a = m.M
	goto d
}
func Fn61139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	var K u
	a := m.M
	var s, t, w, x, L, c, N, O, d, y, z, A, C, D, f, g j
	var b, P, Q, R, S, T, l, V, W, X, Y, n, Z, aa, ab, ac i
	var E, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, o, at, au, h, e, av, F, q, G, r, aw, ax, ay, H, az i
	var aA, aB i
	_, _, _ = X, ax, aA
	s = -1
	b = Fn61150(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b < 0 {
		g = s
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if Q != 2 {
		goto e
	}
	R = Fn61077(m, l0, 0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		g = s
		goto b
	}
e:
	T = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = T & 1025
	l = *I(p.Add(a, u(l0)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 602, 1))))
	if V != 1 {
		n = l
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 732, 4)))
	X = Fn9559(m, W+b*36, 0)
	a = m.M
	Y = *I(p.Add(a, u(l0)))
	n = Y
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 412, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+b*68)), 8, 1))))
	if aa != 2 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	f = -1
c:
	o = *I(p.Add(a, u(l0)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 602, 1))))
	if at != 1 {
		H = o
		goto i
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 732, 4)))
	h = au + b*36
j:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = 0
	q = e & 2147483647
	if q == 1 {
		goto k
	}
	G = e + -1
l:
	if q == 2147483647 {
		goto m
	}
	r = G
n:
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(r)))
	if e != aw {
		goto j
	}
	if r != 0 {
		goto d
	}
	if av != 0 {
		goto o
	}
	if -1 < e {
		goto d
	}
o:
	ax = Fn9368(m, h, q)
	a = m.M
d:
	ay = *I(p.Add(a, u(l0)))
	H = ay
i:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 580, 4)))
	if az != 0 {
		g = f
		goto b
	}
	aA = Fn61078(m, l0, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = f
b:
	return g
a:
	return 0
g:
	if l2 != 0 {
		goto p
	}
	c = 0
q:
	if l3 == 0 {
		goto r
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	N = Fn61140(m, l0, ao, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = N
s:
	y = -1
	if d == c {
		goto t
	}
	z = d - c
u:
	if v(d) < v(c) {
		goto v
	}
	A = z
w:
	if d == -1 {
		goto x
	}
	C = A
y:
	if c == -1 {
		goto z
	}
	D = C
A:
	f = D
	goto c
h:
	ab = *I(p.Add(a, v(u(l0))+168))
	ac = *I(p.Add(a, v(u(n))+324))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	af = Fn61063(m, l0, b, E, ad, ae, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah<<2+i(k[55]))), 0, 4)))
	t = Fn61213(m, l0, b, E, af, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = 1
	if v(w) < v(t) {
		goto B
	}
	x = w
C:
	f = x
	goto c
B:
	x = t
	goto C
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	L = Fn61140(m, l0, ak, al, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = L
	goto q
r:
	as = *I(p.Add(a, v(u(l0))+4))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	d = O + 1
	goto s
t:
	z = 1
	goto u
v:
	A = 0
	goto w
x:
	C = y
	goto y
z:
	D = y
	goto A
k:
	G = F
	goto l
m:
	r = F
	goto n
}
func Fn61252(m *base.Module, l0 int32) {
	c := m.M
	var V, a, e, y, z, W, A, k, l, C, D, g, E, F, G, H i
	var f, n, J, o, K, L, q, N, O, r, s, d, t, w, h, P i
	var j, Q, X, R, S, Y, x, T, U, Z i
	V = m.G0
	a = V - 528
	m.G0 = a
	e = 0
b:
	y = a + 16 + e
	if e == 511 {
		goto c
	}
	z = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 0, 1))) = b(z)
	if z != 0 {
		e = e + 1
		goto b
	}
d:
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 1))))
	if A != 0 {
		goto e
	}
	k = 0
	d = k
	t = k
	w = k
a:
	h = l0 + t
	P = Fn9486(m, h, 47)
	c = m.M
	if P != 0 {
		goto f
	}
	j = h
g:
	Q = Fn9486(m, j, 46)
	c = m.M
	if Q != 0 {
		R = Q
		goto h
	}
	X = Fn9478(m, j)
	c = m.M
	R = j + X
h:
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, a+16, w, d)
i:
	S = a + 16 + d
	Y = 46
	*B(p.Add(c, base.MemoryEA(m, v(u(S)), 0, 1))) = b(Y)
	x = R - h
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, S+1, h, x)
j:
	T = a + 16
	U = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(d+x+T+1)), 0, 1))) = b(U)
	*I(p.Add(c, u(a))) = T
	Fn52178(m, 1472, U, a)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
	m.G0 = a + 528
	return
c:
	W = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 0, 1))) = b(W)
	goto d
e:
	l = a + 16
	C = 0
	D = A
l:
	if D&255 == 47 {
		goto m
	}
	g = C
n:
	E = l + 1
	F = i(*B(p.Add(c, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 0 {
		l = E
		C = g
		D = F
		goto l
	}
	G = 0
	H = g - (a + 16) + 1
	if g != 0 {
		goto o
	}
	f = G
p:
	if 2 <= u(f) {
		goto q
	}
	d = 0
	t = f
	w = G
	goto a
m:
	g = l
	goto n
q:
	n = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(f+(a+16)+-1)), 0, 1))) = b(n)
	J = i(*B(p.Add(c, v(u(a))+16)))
	if J == n {
		r = n
		goto r
	}
	o = a + 16
	K = 0
	L = J
s:
	if L&255 == 47 {
		goto t
	}
	q = K
u:
	N = o + 1
	O = i(*B(p.Add(c, base.MemoryEA(m, v(u(N)), 0, 1))))
	if O != 0 {
		o = N
		K = q
		L = O
		goto s
	}
	r = q
r:
	if r != 0 {
		goto v
	}
	s = 0
w:
	d = f + (s ^ -1)
	t = H
	w = l0 + s
	goto a
o:
	f = H
	goto p
t:
	q = o
	goto u
v:
	s = r - (a + 16) + 1
	goto w
f:
	j = P
	goto g
k:
	return
}
func Fn61304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, c, T, U, d, V, W, q, r, s, t, j, w, e, X, Y i
	var Z, x, aa, ab, ac, y, z, A, ad, ae, C, af, k, D, E, ag i
	var l, ah, f, g, n, F, G, J, K, ai, aj, ak, L, al, am, an i
	var N, O, ao, ap, P, Q, o, R i
	_, _, _ = X, Y, ao
	S = m.G0
	c = S - 528
	m.G0 = c
	T = Fn52070(m, c+16, l0, 9359917, 892623, 260)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = Fn52174(m, T, 0, 352337920, 16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if -1 < d {
		goto g
	}
	W = m.G1
	q = W + 496
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != 0 {
		goto h
	}
	s = -1
i:
	Q = q
	o = s
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = o
	R = o
k:
	m.G0 = c + 528
	return R
g:
	if l1 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == 0 {
		goto c
	}
	j = l1 + 4
	w = t
l:
	e = c + 16
	X = Fn9465(m, e, w)
	a = m.M
	if l3 == 0 {
		goto m
	}
	Y = Fn52140(m, e, l0, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
m:
	x = Fn9478(m, e)
	a = m.M
	aa = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 2))) = h(aa)
	ab = Fn52246(m, d, e, x+1, 20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if y != 0 {
		j = j + 4
		w = y
		goto l
	}
c:
	if l2 == 0 {
		goto d
	}
	z = 1016608
	A = l2 + -1
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 14890532, 4)))
	if u(ad) <= u(A) {
		k = z
		goto e
	}
	ae = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14890540, 4)))
	if C == ae {
		k = z
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C+A<<2)), 0, 4)))
	k = af
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = 9359890
	*I(p.Add(a, u(c))) = k
	D = 16
	E = c + D
	ag = m.G0
	l = ag - D
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c
	ah = *I(p.Add(a, v(u(l))+12))
	f = E
	g = 1020132
	n = ah
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(F)
	if F == 0 {
		goto n
	}
	G = 1
	f = f + G
	g = g + G
	goto f
a:
	return 0
h:
	s = r
	goto i
b:
	an = m.G1
	N = an + 496
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ao = Fn52215(m, d, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O != 0 {
		goto o
	}
	P = -1
p:
	Q = N
	o = P
	goto j
d:
	L = 0
	al = Fn52215(m, d, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		R = L
		goto k
	}
	goto b
q:
	aj = Fn52246(m, d, E, f-(c+16), 20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	goto d
r:
	ai = 0
	*B(p.Add(a, u(f))) = b(ai)
	goto q
n:
	J = n + 4
	*I(p.Add(a, v(u(l))+12)) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if K != 0 {
		g = K
		n = J
		goto f
	}
	goto r
o:
	P = O
	goto p
}
func Fn63153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, b, e, q, c, ag, ah, r, E, ai, aj, ak, F, G, al, am i
	var H, an, ao, ap, aq, K, L, d i
	var f, N, g, s, h, t, O, P, l, w, x, Q, y, ar, z, A j
	var B, C, R, S, T, V, W, X, Y, Z, as, aa, ab, at, D, ac j
	var ad, n, ae, au, o j
	af = m.G0
	b = af - 32
	m.G0 = b
	e = 134
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	if u(c) < u(q) {
		d = e
		goto a
	}
	ag = *I(p.Add(a, k[56]))
	if u(q+ag*320) <= u(c) {
		d = e
		goto a
	}
	ah = base.I32_rem_u_s(c-q, i(320))
	if c == 0 {
		d = e
		goto a
	}
	if ah != 0 {
		d = e
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	N = -1
	*J(p.Add(a, v(u(b))+16)) = N
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 552, 8)))
	if base.B2i32(g == f) == 0 {
		goto f
	}
	O = N
	P = 0
g:
	l = O
	w = P
	x = 0
h:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 592, 8)))
	if Q == 0 {
		R = l
		S = g
		T = w
		goto b
	}
	y = Q + g
	*J(p.Add(a, u(b))) = y
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 8)))
	z = ar + w
	*J(p.Add(a, v(u(b))+8)) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 608, 8)))
	if v(l) <= v(A) {
		B = l
		goto i
	}
	*J(p.Add(a, v(u(b))+16)) = A
	B = A
i:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 8)))
	if v(C) <= v(x) {
		R = B
		S = y
		T = z
		goto b
	}
	*J(p.Add(a, v(u(b))+24)) = C
	V = B
	W = y
	X = z
	Y = C
j:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 632, 8)))
	if Z == 0 {
		goto c
	}
	*J(p.Add(a, u(b))) = Z + W
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 640, 8)))
	*J(p.Add(a, v(u(b))+8)) = as + X
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 8)))
	if v(V) <= v(aa) {
		goto k
	}
	*J(p.Add(a, v(u(b))+16)) = aa
k:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 656, 8)))
	if v(ab) <= v(Y) {
		goto c
	}
	*J(p.Add(a, v(u(b))+24)) = ab
c:
	at = *J(p.Add(a, v(u(l1))+16))
	r = c + 24
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if ai != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = r
d:
	H = 128
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = at
	D = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = D
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r+H)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = an
	if D == 0 {
		goto e
	}
	ac = *J(p.Add(a, v(u(b))+16))
	ad = *J(p.Add(a, v(u(b))+24))
	if v(ad) < v(ac) {
		goto e
	}
	ao = *I(p.Add(a, v(u(l0))+12))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = n * ad
	*J(p.Add(a, v(u(l0))+72)) = n * ac
	ae = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l0))+64)) = n * ae
	au = base.I64_div_u_s(ae, D)
	*J(p.Add(a, v(u(l0))+80)) = n * au
n:
	if E&3 != 2 {
		L = 134
		goto o
	}
	ap = 0
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if E == aq {
		goto p
	}
	K = 134
q:
	L = K
o:
	d = L
a:
	m.G0 = b + 32
	return d
r:
	*J(p.Add(a, v(u(b))+24)) = t
	l = h
	w = s
	x = t
	goto h
f:
	*J(p.Add(a, u(b))) = g
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 8)))
	*J(p.Add(a, v(u(b))+8)) = s
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 568, 8)))
	if h == -1 {
		goto s
	}
	*J(p.Add(a, v(u(b))+16)) = h
s:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 576, 8)))
	if base.B2i32(t == 0) == 0 {
		goto r
	}
	O = h
	P = s
	goto g
b:
	V = R
	W = S
	X = T
	Y = x
	goto j
l:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	ak = Fn27273(m)
	a = m.M
	F = *I(p.Add(a, v(u(c))+156))
	if u(ak+-1) < u(aj) {
		goto t
	}
	G = r
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = G
	if F == 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(c))+164))
	am = Fn27273(m)
	a = m.M
	if u(am+-1) < u(al) {
		H = 136
		goto m
	}
	goto d
t:
	G = F
	goto u
e:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = o
	goto n
p:
	K = ap
	goto q
}
func Fn63373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, j, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, c, d, e, ab, ac, ad, ae, af i
	var ag, ah, ai i
	_, _, _, _, _, _, _, _, _, _ = h, n, s, y, D, H, N, R, V, Z
	switch l1 {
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
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	default:
	}
	if l1 != 99 {
		goto b
	}
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == c {
		goto m
	}
	e = d + c
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	ad = ab | ac
	*B(p.Add(a, u(e))) = b(ad)
b:
	return
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l0, 882555, 14, 16044356)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, l0, 882570, 13, 16044356)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, l0, 914917, 5, 16044356)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l0, 749284, 18, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, l0, 771476, 23, 16044356)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, l0, 914893, 17, 16044356)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, 771500, 14, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, 749303, 18, 16044356)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, 800935, 22, 16044356)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, 1002294, 4, 16044356)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if ae != 1 {
		goto n
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(af)
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = ai
n:
	goto b
}
func Fn63567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, d, F, G, H, h, J, j, k, l, K, L, n, N, o i
	var q, O, P, r, Q, c, R, e, s, S, T, U, V, t, W, X i
	var Y, w, x, Z, y, f, z, A, aa, C, g, D i
	E = m.G0
	b = E - 64
	m.G0 = b
	d = l1 + 24
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if F != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
a:
	q = 128
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11545308
	P = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = P
	r = b + 8
	base.MemoryFill(m, r, i(0), i(56))
	Q = i(*B(p.Add(a, v(u(l1))+8)))
	if Q&128 == 0 {
		goto d
	}
	c = 0
	Fn62230(m, c, c, c, c, c, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(b))+12))
	t = U - V
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = T + t
	W = *I(p.Add(a, v(u(b))+32))
	X = *I(p.Add(a, v(u(b))+16))
	Y = *I(p.Add(a, v(u(b))+20))
	w = X - Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = W + w
	x = *I(p.Add(a, v(u(b))+36))
	Z = *I(p.Add(a, v(u(b))+44))
	y = x - Z
	if u(x) < u(y) {
		goto g
	}
	f = y
h:
	*I(p.Add(a, v(u(b))+36)) = f
	z = w - f
	*I(p.Add(a, v(u(b))+56)) = z
	A = *I(p.Add(a, v(u(b))+28))
	aa = *I(p.Add(a, v(u(b))+40))
	C = A - aa
	if u(A) < u(C) {
		goto i
	}
	g = C
j:
	*I(p.Add(a, v(u(b))+28)) = g
	D = t - g
	*I(p.Add(a, v(u(b))+48)) = D
	if -1 < D {
		goto k
	}
	*I(p.Add(a, v(u(b))+48)) = 0
k:
	if -1 < z {
		goto l
	}
	*I(p.Add(a, v(u(b))+56)) = 0
l:
	base.MemoryCopy(m, l0+28, r, i(56))
	m.G0 = b + 64
	return
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	H = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	if h != 0 {
		goto m
	}
	j = 0
n:
	k = *I(p.Add(a, v(u(l1))+156))
	if u(j+-1) < u(G) {
		goto o
	}
	l = d
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l
	if k == 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+164))
	L = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	if n != 0 {
		goto q
	}
	o = 0
r:
	if u(o+-1) < u(K) {
		q = 136
		goto c
	}
	goto a
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	j = J
	goto n
o:
	l = k
	goto p
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1968, 4)))
	o = N
	goto r
d:
	e = 1
	s = 0
	Fn62230(m, e, s, e, e, s, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto f
	}
e:
	return
g:
	f = 0
	goto h
i:
	g = 0
	goto j
}
func Fn63588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, e, c, q, r, s, f, t, k, w, d, l, n, x, y i
	var z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, o i
	var ae, af, ag, ah, ai j
	_, _, _, _, _, _ = C, L, Q, U, Y, ac
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	e = l3
	c = h
d:
	if l4 == 0 {
		goto e
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = q
f:
	switch k & 65535 {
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
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if o != 0 {
		e = e + 4
		c = o
		goto d
	}
c:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(f)>>3))), 0, 1))))
	if i(u(t)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	k = f
	goto f
n:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 8)))
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j, i) i)(m, c, ai, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
m:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, c, ah, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
l:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, j, i) i)(m, c, ag, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
k:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8)))
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, c, af, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
j:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	G = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, c, ae, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	Fn63350(m, c, l0+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	Fn63348(m, c, l0+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
g:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	d = 11561752
o:
	l = d + 12
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))))
	if n == 0 {
		goto p
	}
	if n != w&255 {
		d = l
		goto o
	}
p:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, x, y, 16044356)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return 0
}
func Fn65244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var a, g, j, k, l, n, o, q, r, s, t, c, w, d, x, y i
	var e i
	a = l1
	g = -101
	if u(l3) <= u(l2) {
		e = g
		goto b
	}
	if 127 < a {
		goto d
	}
	*B(p.Add(f, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
	return 1
c:
	return 0
b:
	return e
d:
	j = a + -162
	if 85 < u(j) {
		goto e
	}
	c = j<<1 + 11639936
a:
	w = i(*H(p.Add(f, base.MemoryEA(m, v(u(c)), 0, 2))))
	if w == 0 {
		goto c
	}
	d = w
f:
	if u(l3) < u(l2+2) {
		e = g
		goto b
	}
	x = 8
	y = d<<(uint(x)%32) | i(u(d)>>(uint(x)%32))
	*H(p.Add(f, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(y)
	e = 2
	goto b
e:
	k = a + -711
	if !(394 < u(k)) {
		c = k<<1 + 11640112
		goto a
	}
	l = a + -8211
	if !(684 < u(l)) {
		c = l<<1 + 11640912
		goto a
	}
	n = a + -9312
	if !(482 < u(n)) {
		c = n<<1 + 11642288
		goto a
	}
	o = a + -12288
	if !(297 < u(o)) {
		c = o<<1 + 11643264
		goto a
	}
	if a == 12963 {
		d = 41408
		goto f
	}
	q = a + -13198
	if !(71 < u(q)) {
		c = q<<1 + 11643872
		goto a
	}
	r = a + -19968
	if !(18051 < u(r)) {
		c = r<<1 + 11644016
		goto a
	}
	s = a + -38263
	if !(2605 < u(s)) {
		c = s<<1 + 11680128
		goto a
	}
	if a&2147483646 == 64012 {
		c = a<<1 + 11557316
		goto a
	}
	t = a + -65072
	if 461 < u(t) {
		goto c
	}
	c = t<<1 + 11685344
	goto a
}
func Fn65373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, d, J, f, K, L, l, b, g, n, o, y, h, q, c, e i
	var z, r, s, A, j, k, C, D, E, F, G, t, w, H i
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = x
	d = l1 + l2
	if l2 == x {
		b = l1
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = l1
f:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+1+K)), 0, 1))))
	if L&8 == 0 {
		b = f
		goto a
	}
	l = f + 1
	if u(l) < u(d) {
		f = l
		goto f
	}
	b = l
a:
	if b == d {
		goto b
	}
	g = base.I32_div_u_s(i(-1), l3)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	o = b + (base.B2i32(n == 45) | base.B2i32(n == 43))
	if o != d {
		goto g
	}
	G = 1
	t = d
	w = 0
h:
	if t == o {
		goto b
	}
	if l4 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
i:
	if G != 0 {
		goto j
	}
	*I(p.Add(a, u(l5))) = 68
	return -1
b:
	*I(p.Add(a, u(l5))) = 18
	if l4 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l1
k:
	return 0
g:
	y = 0
	h = o
	q = y
	c = y
l:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	z = e + -48
	if u(z&255) < 10 {
		r = z
		goto c
	}
	if 25 < u((e+-65)&255) {
		goto m
	}
	r = e + -55
c:
	s = r & 255
	if l3 <= s {
		goto d
	}
	A = 1
	if u(c) <= u(g) {
		goto n
	}
	j = A
	k = c
e:
	C = h + 1
	if C != d {
		h = C
		q = j
		c = k
		goto l
	}
	D = b + (l1 + l2 - b)
	E = k
	F = j
o:
	G = base.B2i32(F == 0)
	t = D
	w = E
	goto h
d:
	D = h
	E = c
	F = q
	goto o
m:
	if 25 < u((e+-97)&255) {
		goto d
	}
	r = e + -87
	goto c
n:
	if c != g {
		goto p
	}
	if u(g*l3^-1) < u(s) {
		j = A
		k = g
		goto e
	}
p:
	j = q
	k = c*l3 + s
	goto e
j:
	if n == 45 {
		goto q
	}
	H = w
r:
	return H
q:
	H = 0 - w
	goto r
}
func Fn65594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var x, n, y, f, a, j, o, z, r, A, s, C, D, q, E, F i
	var g, k, N, O, G, P, e, h, Q, t, R, w, T, J, l, K i
	var L, c i
	if l2 == 0 {
		c = l3
		goto a
	}
	x = l3 + l4
	n = l1 + l2
	y = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 64, 4)))
	f = l1
	a = l3
h:
	j = i(*S(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = j & 255
	if j <= -1 {
		goto i
	}
	g = o
	k = 1
b:
	N = *I(p.Add(d, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(N) < u(g) {
		e = g
		goto e
	}
	O = *I(p.Add(d, base.MemoryEA(m, v(u(y)), 4, 4)))
	G = *I(p.Add(d, base.MemoryEA(m, v(u(O+i(u(g)>>6)&32764)), 0, 4)))
	if G == 0 {
		e = g
		goto e
	}
	P = *I(p.Add(d, base.MemoryEA(m, v(u(G+g&255*12)), 0, 4)))
	e = P
e:
	if u(a) < u(x) {
		goto j
	}
	l = -101
c:
	if l < 1 {
		c = a
		goto a
	}
	K = a + l
	L = f + k
	if u(L) < u(n) {
		f = L
		a = K
		goto h
	}
	c = K
a:
	return c - l3
i:
	if 4294967263 < u(j) {
		goto k
	}
	if u(j) < 4294967234 {
		c = a
		goto a
	}
	if u(n) < u(f+2) {
		c = a
		goto a
	}
	z = i(*B(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 1))))
	if z&192 != 128 {
		c = a
		goto a
	}
	g = z&63 | o<<6&1984
	k = 2
	goto b
k:
	if 4294967279 < u(j) {
		goto l
	}
	if u(n) < u(f+3) {
		c = a
		goto a
	}
	r = i(*H(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 2))))
	if r&49344 != 32896 {
		c = a
		goto a
	}
	A = o << 12 & 61440
	s = A | r<<6&4032
	if u(s) < 2048 {
		c = a
		goto a
	}
	C = s | i(u(r)>>8)&63
	D = 3
	if u(s) < 55296 {
		g = C
		k = D
		goto b
	}
	if 57344 <= u(A) {
		g = C
		k = D
		goto b
	}
	c = a
	goto a
l:
	if u(n) < u(f+4) {
		c = a
		goto a
	}
	q = *I(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q&-1061109512 != -2139062032 {
		c = a
		goto a
	}
	E = 4
	F = q<<(uint(E)%32)&258048 | o<<18&1835008
	if u(F+-1114112) < 4293918720 {
		c = a
		goto a
	}
	g = i(u(q)>>10)&4032 | i(u(q)>>24)&63 | F
	k = E
	goto b
j:
	if 128 <= u(e) {
		goto m
	}
	h = 1
d:
	if u(a+h) <= u(x) {
		goto n
	}
	l = -100 - h
	goto c
m:
	if !(2048 <= u(e)) {
		h = 2
		goto d
	}
	if !(65536 <= u(e)) {
		h = 3
		goto d
	}
	if !(u(e) <= 2097151) {
		l = 0
		goto c
	}
	h = 4
	goto d
n:
	switch h + -1 {
	default:
		J = e
	case 1:
		w = e
		goto f
	case 2:
		t = e
		goto g
	case 3:
		goto o
	}
p:
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(J)
	l = h
	goto c
f:
	T = w&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))) = b(T)
	J = i(u(w)>>6) | 192
	goto p
g:
	R = t&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))) = b(R)
	w = i(u(t)>>6) | 2048
	goto f
o:
	Q = e&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 3, 1))) = b(Q)
	t = i(u(e)>>6) | 65536
	goto g
}
func Fn65595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var x, n, y, f, a, j, o, z, r, A, s, C, D, q, E, F i
	var g, k, N, O, G, P, e, h, Q, t, R, w, T, J, l, K i
	var L, c i
	if l2 == 0 {
		c = l3
		goto a
	}
	x = l3 + l4
	n = l1 + l2
	y = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 64, 4)))
	f = l1
	a = l3
h:
	j = i(*S(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = j & 255
	if j <= -1 {
		goto i
	}
	g = o
	k = 1
b:
	N = *I(p.Add(d, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(N) < u(g) {
		e = g
		goto e
	}
	O = *I(p.Add(d, base.MemoryEA(m, v(u(y)), 4, 4)))
	G = *I(p.Add(d, base.MemoryEA(m, v(u(O+i(u(g)>>6)&32764)), 0, 4)))
	if G == 0 {
		e = g
		goto e
	}
	P = *I(p.Add(d, base.MemoryEA(m, v(u(G+g&255*12)), 4, 4)))
	e = P
e:
	if u(a) < u(x) {
		goto j
	}
	l = -101
c:
	if l < 1 {
		c = a
		goto a
	}
	K = a + l
	L = f + k
	if u(L) < u(n) {
		f = L
		a = K
		goto h
	}
	c = K
a:
	return c - l3
i:
	if 4294967263 < u(j) {
		goto k
	}
	if u(j) < 4294967234 {
		c = a
		goto a
	}
	if u(n) < u(f+2) {
		c = a
		goto a
	}
	z = i(*B(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 1))))
	if z&192 != 128 {
		c = a
		goto a
	}
	g = z&63 | o<<6&1984
	k = 2
	goto b
k:
	if 4294967279 < u(j) {
		goto l
	}
	if u(n) < u(f+3) {
		c = a
		goto a
	}
	r = i(*H(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 2))))
	if r&49344 != 32896 {
		c = a
		goto a
	}
	A = o << 12 & 61440
	s = A | r<<6&4032
	if u(s) < 2048 {
		c = a
		goto a
	}
	C = s | i(u(r)>>8)&63
	D = 3
	if u(s) < 55296 {
		g = C
		k = D
		goto b
	}
	if 57344 <= u(A) {
		g = C
		k = D
		goto b
	}
	c = a
	goto a
l:
	if u(n) < u(f+4) {
		c = a
		goto a
	}
	q = *I(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q&-1061109512 != -2139062032 {
		c = a
		goto a
	}
	E = 4
	F = q<<(uint(E)%32)&258048 | o<<18&1835008
	if u(F+-1114112) < 4293918720 {
		c = a
		goto a
	}
	g = i(u(q)>>10)&4032 | i(u(q)>>24)&63 | F
	k = E
	goto b
j:
	if 128 <= u(e) {
		goto m
	}
	h = 1
d:
	if u(a+h) <= u(x) {
		goto n
	}
	l = -100 - h
	goto c
m:
	if !(2048 <= u(e)) {
		h = 2
		goto d
	}
	if !(65536 <= u(e)) {
		h = 3
		goto d
	}
	if !(u(e) <= 2097151) {
		l = 0
		goto c
	}
	h = 4
	goto d
n:
	switch h + -1 {
	default:
		J = e
	case 1:
		w = e
		goto f
	case 2:
		t = e
		goto g
	case 3:
		goto o
	}
p:
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(J)
	l = h
	goto c
f:
	T = w&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))) = b(T)
	J = i(u(w)>>6) | 192
	goto p
g:
	R = t&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))) = b(R)
	w = i(u(t)>>6) | 2048
	goto f
o:
	Q = e&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 3, 1))) = b(Q)
	t = i(u(e)>>6) | 65536
	goto g
}
func Fn66352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, l, R, n, T, U, o, q, V, r, W, X, s, b, Y, Z i
	var aa, t, w, x, ab, y, ac, ad, z, A, az, ae, c, aA, aB, d i
	var af, ag, ah, ai, C, D, E, F, aC, aj, ak, al, G i
	var am, e, H, an, K, L, ao, f, N, ap, aq, ar, O, g, aD, as j
	var at, au, av, h, P, aw, k, ax, ay j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if Q == 0 {
		goto a
	}
	am = 0
	l = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, u(l1)))
	e = am
	H = am
	n = 0
b:
	if base.I64_extend_i32_u(l)*7 != e {
		goto c
	}
	K = H
	o = l
d:
	*I(p.Add(a, v(u(l1))+4)) = l - o
	*I(p.Add(a, u(l1))) = R + o
	L = K & 7
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = L
	*J(p.Add(a, u(l0))) = j(v(K) >> 3)
	if 5 < v(L) {
		goto a
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3, 4:
		goto a
	case 5:
		goto g
	}
	ao = 0
	q = *I(p.Add(a, v(u(l1))+4))
	V = *I(p.Add(a, u(l1)))
	f = ao
	N = ao
	r = 0
h:
	if base.I64_extend_i32_u(q)*7 != f {
		goto i
	}
	aq = N
	s = q
j:
	*I(p.Add(a, v(u(l1))+4)) = q - s
	*I(p.Add(a, u(l1))) = V + s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = aq
a:
	return base.B2i32(Q != 0)
k:
	K = an
	o = U
	goto d
c:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(R+n)), 0, 1))))
	an = base.I64_extend_i32_u(T&127)<<(uint(e&4294967295)%64) | H
	U = n + 1
	if T < 0 {
		e = e + 7
		H = an
		n = U
		goto b
	}
	goto k
g:
	d = *I(p.Add(a, v(u(l1))+4))
	af = 3
	if u(d) < u(af) {
		goto l
	}
	ag = af
m:
	ah = 0
	ai = *I(p.Add(a, u(l1)))
	C = ah
	D = ai
	E = ah
	F = d
n:
	if F == 0 {
		al = E
		G = ag
		goto o
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aj = i(j(aC<<(uint(C)%32)) | j(E))
	ak = C + 8
	if ak != 32 {
		C = ak
		D = D + 1
		E = aj
		F = F + -1
		goto n
	}
	al = aj
	G = 4
o:
	*I(p.Add(a, v(u(l1))+4)) = d - G
	*I(p.Add(a, u(l1))) = ai + G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = base.I64_extend_i32_u(al)
	goto a
f:
	av = 0
	x = *I(p.Add(a, v(u(l1))+4))
	ab = *I(p.Add(a, u(l1)))
	h = av
	P = av
	y = 0
p:
	if base.I64_extend_i32_u(x)*7 != h {
		goto q
	}
	k = P
	z = x
r:
	*I(p.Add(a, v(u(l1))+4)) = x - z
	*I(p.Add(a, u(l1))) = ab + z
	A = *I(p.Add(a, v(u(l1))+4))
	az = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = az
	ax = base.I64_extend_i32_u(A)
	if v(k) < v(ax) {
		goto s
	}
	ay = ax
t:
	ae = base.I32_wrap_i64(ay)
	if u(ae) < u(A) {
		goto u
	}
	c = A
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	*J(p.Add(a, v(u(l0))+16)) = k
	aA = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aA + c
	aB = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aB - c
	goto a
e:
	b = *I(p.Add(a, v(u(l1))+4))
	Y = 7
	if u(b) < u(Y) {
		goto w
	}
	Z = Y
x:
	ar = 0
	aa = *I(p.Add(a, u(l1)))
	O = ar
	g = ar
	t = aa
y:
	if base.I64_extend_i32_u(b)<<3 == g {
		au = O
		w = Z
		goto z
	}
	aD = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	as = aD<<(uint(g)%64) | O
	at = g + 8
	if at != 64 {
		O = as
		g = at
		t = t + 1
		goto y
	}
	au = as
	w = 8
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = au
	*I(p.Add(a, v(u(l1))+4)) = b - w
	*I(p.Add(a, u(l1))) = aa + w
	goto a
A:
	aq = ap
	s = X
	goto j
i:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(V+r)), 0, 1))))
	ap = base.I64_extend_i32_u(W&127)<<(uint(f&4294967295)%64) | N
	X = r + 1
	if W < 0 {
		f = f + 7
		N = ap
		r = X
		goto h
	}
	goto A
w:
	Z = b
	goto x
B:
	k = aw
	z = ad
	goto r
q:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab+y)), 0, 1))))
	aw = base.I64_extend_i32_u(ac&127)<<(uint(h&4294967295)%64) | P
	ad = y + 1
	if ac < 0 {
		h = h + 7
		P = aw
		y = ad
		goto p
	}
	goto B
s:
	ay = k
	goto t
u:
	c = ae
	goto v
l:
	ag = d
	goto m
}
