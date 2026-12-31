package p218

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p217"
	"sync/atomic"
	p "unsafe"
)

func Fn147(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, l, e, b, c, n, d, o, q, f, g, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V i
	if l0 == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		goto b
	}
	Fn135(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	Fn3229(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(l0))+916)) = e
	b = l0 + 612
	c = e
c:
	n = *I(p.Add(a, v(u(l0))+636))
	if u(n) <= u(c) {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+608))
	if o != d {
		goto f
	}
	*I(p.Add(a, v(u(l0))+608)) = 0
f:
	Fn3229(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
e:
	b = b + 4
	c = c + 1
	goto c
b:
	return
a:
	return
d:
	f = 0
	*I(p.Add(a, v(u(l0))+636)) = f
	g = *I(p.Add(a, v(u(l0))+608))
	if g == f {
		goto g
	}
	Fn3229(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+608)) = 0
g:
	s = *I(p.Add(a, v(u(l0))+664))
	Fn261(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+668))
	Fn260(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+644))
	Fn3734(m, y, 531707, 3856)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+652))
	Fn4796(m, A, 49)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+688))
	Fn3734(m, C, 531707, 3858)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+696))
	F = *I(p.Add(a, v(u(l0))+700))
	Fn3736(m, E, F, 531707, 3859)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+712))
	Fn3734(m, H, 531707, 3860)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+716))
	Fn3734(m, K, 531707, 3861)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+732))
	Fn3734(m, N, 531707, 3862)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn137(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+892))
	Fn3734(m, Q, 531707, 3864)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+900))
	Fn3734(m, S, 531707, 3865)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+216))
	Fn601(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.MemoryFill(m, l0+220, i(0), i(704))
	goto b
}
func Fn171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, j, c, e, y, k, g, l, n, o, z, f, q, A, B, r i
	var C, D, E, F, b, G, J, K, h, L, N, O, P, Q, s, R i
	var S, T, U, V, W, t, X, Y, Z, aa, ab, w, ac, ad, ae, d i
	var af, ag i
	x = m.G0
	j = 16
	c = x - j
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 848, 4)))
	k = y + 1
	g = j
c:
	l = k + -1
	if l != 0 {
		goto d
	}
	f = 0
e:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	if f != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531707, 5313, 239515)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, 786691, r, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = q
b:
	Fn3351(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(c))+12))
	m.G0 = c + 16
	return ag
g:
	f = n + o + -56
	goto e
d:
	n = *I(p.Add(a, v(u(e))+844))
	o = g + 40
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+g)), 0, 2))))
	if z != l1 {
		k = l
		g = o
		goto c
	}
	goto g
f:
	D = *I(p.Add(a, u(e)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = *I(p.Add(a, v(u(e))+560))
	b = Fn3349(m, D, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531707, 5321, 239515)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 524294, h, h)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = h
		goto b
	}
a:
	return 0
h:
	N = Fn3285(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < N {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531707, 5325, 239515)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 80, 524294, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = b
	goto b
i:
	S = *I(p.Add(a, v(u(f))+4))
	T = Fn2842(m, b, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 < T {
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 531707, 5329, 239515)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 80, 524294, t, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = b
	goto b
j:
	Y = Fn3289(m, b, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		d = b
		goto b
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 531707, 5333, 239515)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 524294, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+12))
	Fn3229(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	d = b
	goto b
}
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, f, q, b, r, s, t, g, w, x, y, z, A, k, B i
	var C, D, E, F, G, H, h, J, K, L, N, O, P, Q, e, l i
	var R, S, j, T, U, V, W, c, d, X, Y i
	_ = X
	if l1 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531860, 400, 408206)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
	d = 0
b:
	X = Fn1260(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return c
d:
	b = Fn1259(m, 9376888)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531860, 406, 408206)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 524295, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = g
		d = 0
		goto b
	}
a:
	return 0
e:
	x = Fn1277(m, b, 108, 3, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < x {
		goto f
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531860, 411, 408206)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, 524290, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	d = b
	goto b
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 531860, 424, 408206)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 20, 124, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = h
	d = b
	goto b
c:
	if e != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 531860, 428, 408206)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 20, l, j, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = j
	d = b
	goto b
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	P = Fn4230(m, b, 0, K, L, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
	l = 524297
	goto c
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	E = Fn5572(m, b, 0, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	l = 524301
	goto c
i:
	U = Fn433(m, l0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn3229(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = U
	d = b
	goto b
}
func Fn585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, s, b, t, w, n, x, e, d, y, z, A, g, B, C, D i
	var E, F, o, h, G, H, j, q, c, J, K, L, N, O, P, Q i
	var R, r, S, T, f, U, V, W, k i
	l = 0
	s = m.G0
	b = s - 176
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = Fn167(m, l0)
	a = m.M
	n = w & 255
	if 13 < u(n) {
		e = l
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+n<<2)), 716, 4)))
	e = x
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 16
	d = Fn2821(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < d {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 530835, 789, 27773)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = g
b:
	m.G0 = b + 176
	return k
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 4)))
	E = *I(p.Add(a, v(u(l0))+668))
	F = *I(p.Add(a, v(u(l0))+60))
	if F == l1 {
		goto f
	}
	o = 1512
g:
	h = l0 + o
	G = Fn584(m, l0, e, C, D, E, h, 0, 9372810, 11, b+48, b+112, b+44, b+12, b+40, b+36)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		f = l
		goto c
	}
	q = 0
	if d == q {
		goto h
	}
	base.MemoryCopy(m, h, b+48, d)
h:
	c = 0
	J = *I(p.Add(a, v(u(l0))+36))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	L = *I(p.Add(a, v(u(b))+40))
	N = *I(p.Add(a, v(u(l0))+664))
	O = *I(p.Add(a, v(u(b))+36))
	P = Fn616(m, l0, J, base.B2i32(l1 != q), 3, h, d, b+112, K, j, L, c, c, N, O, c, c, c, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = c
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+60))
	if R == l1 {
		goto i
	}
	r = 842014
j:
	S = Fn371(m, l0, r, b+48, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = base.B2i32(S != 0)
c:
	Fn3737(m, b+112, 64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn3737(m, b+48, 64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j == b+16 {
		k = f
		goto b
	}
	Fn3734(m, j, 530835, 833)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		k = f
		goto b
	}
a:
	return 0
f:
	o = 1576
	goto g
i:
	r = 842038
	goto j
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, q, r, g, K, s, L, t, N, w, x, h, O, y, P i
	var z, A, C, Q, D, R, S, j, T, U, V, k, W, X, E, F i
	var G, b, Y, d, Z, H, l, aa, ab, ac, e, ad, ae, af, n, ag i
	var ah, ai, o, aj, f i
	J = m.G0
	c = J - 16
	m.G0 = c
	q = c + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(r) < 2 {
		t = 0
		goto g
	}
	g = *I(p.Add(a, u(l1)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = K << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = r + -2
	*I(p.Add(a, u(l1))) = g + 2
	*I(p.Add(a, u(q))) = s | L
	t = 1
g:
	if t == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if N != 2 {
		goto b
	}
	w = c + 12
	x = *I(p.Add(a, v(u(l1))+4))
	if u(x) < 2 {
		z = 0
		goto h
	}
	h = *I(p.Add(a, u(l1)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	y = O << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = x + -2
	*I(p.Add(a, u(l1))) = h + 2
	*I(p.Add(a, u(w))) = y | P
	z = 1
h:
	if z == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+4))
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l1)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = A + -1
	*I(p.Add(a, v(u(l1))+4)) = D
	*I(p.Add(a, u(l1))) = C + 1
	if D == 0 {
		goto i
	}
b:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 522350, 1779, 241386)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 50, 353, j, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = j
c:
	m.G0 = c + 16
	return f
i:
	if Q&255 == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 522350, 1785, 241386)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 47, 352, k, k)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		f = k
		goto c
	}
a:
	return 0
j:
	if l0 == 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if X != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2268, 4)))
	if E != 0 {
		b = E
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+4))
	if F == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 484, 4)))
	if G != 0 {
		b = G
		goto f
	}
d:
	b = 0
f:
	if b == 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = 0
l:
	if b != 0 {
		goto m
	}
	H = -1
n:
	if H <= d {
		goto o
	}
	l = 0
	if b == l {
		e = l
		goto e
	}
	if d < 0 {
		e = l
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aa <= d {
		e = 0
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+d<<2)), 0, 4)))
	e = ac
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ad != Y {
		d = d + 1
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2272, 4))) = e
	f = 1
	goto c
k:
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 522350, 1792, 241386)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 50, 359, o, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = o
	goto c
o:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 522350, 1810, 241386)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 50, 353, n, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = n
	goto c
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	H = Z
	goto n
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ao, j, b, ap, aq, J, ar, c, K, L, N, O, k, h, s i
	var t, w, x, as, l, P, at, Q, au, av, R, S, T, y, aw, ax i
	var U, ay, d, e, f, n, z, o, g, V, W, X, Y, Z, aa, ab i
	var ac, ad, A, ae, B, af, C, ag, D, ah, E, ai, F, aj, ak, q i
	var G, al, az, am, aA, an, aB, r i
	H = 0
	ao = m.G0
	j = ao - 128
	m.G0 = j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ap = Fn1370(m, l0, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		r = H
		goto a
	}
	if u(b) < 33 {
		c = j
		goto c
	}
	J = Fn3730(m, b<<2, 530033, 66)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if J == 0 {
		r = H
		goto a
	}
	c = J
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if K != 0 {
		goto d
	}
	L = c
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if N != 0 {
		goto f
	}
	O = c
g:
	k = 0
	h = k
	s = k
	t = c
	w = k
	x = k
h:
	if b == h {
		goto i
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = 31
	P = 2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(L+w<<(uint(P)%32))), 0, 4)))
	Q = (h - as) >> (uint(l) % 32) & at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O+x<<(uint(P)%32))), 0, 4)))
	R = (h - au) >> (uint(l) % 32) & av
	S = R + s
	T = Q + S
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = T
	y = h + 1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = y
	s = base.B2i32(u(T) < u(Q)) + base.B2i32(u(S) < u(R))
	t = t + 4
	w = i(u(y-aw)>>(uint(l)%32)) + w
	x = i(u(y-ax)>>(uint(l)%32)) + x
	goto h
a:
	m.G0 = j + 128
	return r
b:
	return 0
d:
	L = K
	goto e
f:
	O = N
	goto g
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ay = *I(p.Add(a, u(l3)))
	if 1 <= b {
		goto j
	}
	aj = 0
k:
	ak = s - aj
	q = 0
	G = b
l:
	if G == 0 {
		goto m
	}
	al = U + q
	az = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = c + q
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(al))) = az&(ak^-1) | aA&ak
	*I(p.Add(a, u(am))) = 0
	q = q + 4
	G = G + -1
	goto l
j:
	d = U
	e = c
	f = ay
	n = 0
	z = b
n:
	if 3 < u(z) {
		goto o
	}
	o = n
	g = 0
p:
	if b&3<<2 == g {
		aj = o
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4)))
	W = V - o
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 4))) = W - X
	o = base.B2i32(u(W) < u(X)) + base.B2i32(u(V) < u(o))
	g = g + 4
	goto p
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = Y - n
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z - aa
	if u(Y) < u(n) {
		goto q
	}
	ab = 0
r:
	ac = 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+ac)), 0, 4)))
	A = ab - base.B2i32(u(Z) < u(aa)) + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f+ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = A - ae
	B = 8
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e+B)), 0, 4)))
	C = af - base.B2i32(u(A) < u(ae)) - base.B2i32(u(ad) < u(A))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+B)), 0, 4))) = C - ag
	D = 12
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 4)))
	E = ah - base.B2i32(u(C) < u(ag)) - base.B2i32(u(af) < u(C))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 4))) = E - ai
	F = 16
	d = d + F
	e = e + F
	f = f + F
	n = base.B2i32(u(ah) < u(E)) + base.B2i32(u(E) < u(ai))
	z = z + -4
	goto n
q:
	ab = -1
	goto r
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = b
	an = 1
	if c == j {
		r = an
		goto a
	}
	Fn3734(m, c, 530033, 98)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	r = an
	goto a
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, d, V, D, o, W, X, Y, h, q, E, e, Z, f i
	var F, r, s, aa, G, t, J, ab, K, j, w, L, ac, N, g, O i
	var x, P, ad, Q, k, ae, af, y, z, A, ag, ah, ai, l, n, aj i
	var ak, C, al, R i
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn1530(m, l1, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	l = 172
	n = 32
b:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 530371, n, 86009)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 13, l, C, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = C
f:
	return R
e:
	d = 0
g:
	if c != 0 {
		goto h
	}
	D = -1
i:
	if D <= d {
		R = 1
		goto f
	}
	o = 0
	if c == o {
		h = o
		goto c
	}
	if d < 0 {
		h = o
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if W <= d {
		h = 0
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+d<<2)), 0, 4)))
	h = Y
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	E = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Z = Fn9478(m, e)
	a = m.M
	f = Fn9485(m, e, 44, Z+1)
	a = m.M
	if f != 0 {
		goto j
	}
	y = e
	z = E
	A = q
d:
	ag = Fn4152(m, y, q, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn3734(m, z, 530371, 99)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ag != 0 {
		d = d + 1
		goto g
	}
	l = 171
	n = 38
	goto b
a:
	return 0
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = V
	goto i
j:
	F = f + 1
	if f == e {
		y = F
		z = E
		A = q
		goto d
	}
	r = 171
	s = 38
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aa == 0 {
		l = r
		n = s
		goto b
	}
	G = f
k:
	t = G + 1
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if 127 < u(J) {
		K = 0
		goto l
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(J<<1)), 9500240, 2))))
	K = base.B2i32(8&ab != 0)
l:
	if K != 0 {
		G = t
		goto k
	}
	j = e
	w = f - e
m:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 127 < u(L) {
		N = 0
		goto n
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(L<<1)), 9500240, 2))))
	N = base.B2i32(8&ac != 0)
n:
	if N != 0 {
		j = j + 1
		w = w + -1
		goto m
	}
	g = w
	O = f
o:
	x = O + -1
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if 127 < u(P) {
		Q = 0
		goto p
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(P<<1)), 9500240, 2))))
	Q = base.B2i32(8&ad != 0)
p:
	if Q == 0 {
		goto q
	}
	if x != j {
		g = g + -1
		O = x
		goto o
	}
	l = r
	n = s
	goto b
q:
	k = Fn3730(m, g+1, 530371, 90)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		l = r
		n = s
		goto b
	}
	if g == 0 {
		goto r
	}
	base.MemoryCopy(m, k, j, g)
r:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+g)), 0, 1))) = b(af)
	y = t
	z = k
	A = k
	goto d
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, z, b, h, s, t, A, l, B, n, C, o, D, E, w, j i
	var F, G, H, J, K, c, f, q, L, N, g, O, P, Q, R, S i
	var T, x, U, V, W, X, r, d, e, Y, Z, aa, ab, ac, ad, y i
	k = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*I(p.Add(a, v(u(b))+8)) = k
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		y = k
		goto f
	}
	s = Fn3819(m, l1, 532576)
	a = m.M
	t = 0
	if l2 == t {
		l = t
		goto g
	}
	A = Fn3819(m, l1, 43428)
	a = m.M
	l = A
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	n = Fn1416(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		r = 0
		goto c
	}
	o = 0
	if s == o {
		c = o
		goto e
	}
	D = Fn3858(m, s, b+8, 0, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		r = o
		goto c
	}
	w = 0
	j = Fn2036(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	d = w
	e = 0
b:
	Fn1420(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+12))
	Fn1360(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, ab, 530143, 492)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2033(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = d
f:
	m.G0 = b + 16
	return y
c:
	d = 0
	e = r
	goto b
a:
	return 0
e:
	if l2 == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	f = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if q == 0 {
		d = f
		e = c
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if L == 0 {
		d = f
		e = c
		goto b
	}
	N = *I(p.Add(a, v(u(q))+4))
	g = Fn1366(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = g
	if g == 0 {
		d = f
		e = c
		goto b
	}
	P = Fn1370(m, g, N+2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = f
		e = c
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(g))+16)) = R | 4
	S = Fn3853(m, l, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = f
		e = c
		goto b
	}
	x = *I(p.Add(a, v(u(b))+12))
	if x == 0 {
		goto d
	}
	U = Fn2009(m, l0, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = f
		e = c
		goto b
	}
d:
	if c == 0 {
		goto i
	}
	W = Fn2001(m, l0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		r = c
		goto c
	}
i:
	d = 1
	e = c
	goto b
h:
	G = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+4))
	J = Fn2092(m, h, j, G, H, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = w
		e = j
		goto b
	}
	c = j
	goto e
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, ah, a2, a3, a4, ai, aj, a5, Q, a6, b, ak, a7, q, e, a8 i
	var f, a9, g, ba, h, bb, j, bc, d, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, al, R, r, bm, s, am, an, t, ao, ap, bn, aq, bo, ar i
	var w, S, as, T, x, bp, y, at, au, z, av, aw, bq, ax, br, ay i
	var A, U, az, V, C, bs, D, aA, aB, E, aC, aD, bt, aE, bu, aF i
	var F, W, aG, aH, bv, bw, k, l, aI, X, G, bx, H, aJ, aK, J i
	var aL, aM, by, aN, bz, aO, K, Y, n, Z, o, bA, bB, aP, aa, L i
	var bC, N, aQ, aR, O, aS, aT, bD, aU, bE, aV, P, ab, c, aW, bF i
	var aX, bG, ac, aY, aZ, a0, ad, ae, bH, bI, a1, bJ, af i
	ag = 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if a2 != a4 {
		af = ag
		goto i
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if ai == 0 {
		goto j
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if aj == 0 {
		goto j
	}
	if ai != aj {
		af = ag
		goto i
	}
j:
	a5 = i(*B(p.Add(a, u(ah))))
	if a5&2 == 0 {
		goto x
	}
	return 0
i:
	return af
x:
	if l2 != 0 {
		b = l2
		ak = 0
		goto k
	}
	Q = Fn1417(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if Q != 0 {
		b = Q
		ak = Q
		goto k
	}
	return -1
k:
	Fn1421(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = -1
	e = Fn1423(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = Fn1423(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = Fn1423(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = Fn1423(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = Fn1423(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if d == 0 {
		c = q
		goto b
	}
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 28, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, f, g, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto c
	}
	bi = *I(p.Add(a, u(l1)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 28, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i, i, i, i) i)(m, l1, h, j, d, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto c
	}
	if e == 0 {
		goto y
	}
	if h != 0 {
		goto z
	}
y:
	if e != 0 {
		goto A
	}
	al = base.B2i32(h != 0)
B:
	S = al
l:
	if S != 0 {
		goto c
	}
	if f == 0 {
		goto C
	}
	if j != 0 {
		goto D
	}
C:
	if f != 0 {
		goto E
	}
	as = base.B2i32(j != 0)
F:
	U = as
m:
	if U != 0 {
		goto c
	}
	if g == 0 {
		goto G
	}
	if d != 0 {
		goto H
	}
G:
	if g != 0 {
		goto I
	}
	az = base.B2i32(d != 0)
J:
	W = az
n:
	if W != 0 {
		goto c
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	if aG == 0 {
		c = q
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aH == 0 {
		c = q
		goto b
	}
	bv = Fn2061(m, l0, aG, aH, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if k == 0 {
		c = q
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l == 0 {
		c = q
		goto b
	}
	if k == 0 {
		goto K
	}
	if l != 0 {
		goto L
	}
K:
	if k != 0 {
		goto M
	}
	aI = base.B2i32(l != 0)
N:
	Y = aI
o:
	if Y != 0 {
		c = 1
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Z = 0
	o = *I(p.Add(a, v(u(l0))+12))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bA == Z {
		c = Z
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if bB == 0 {
		c = Z
		goto b
	}
	if o == 0 {
		goto O
	}
	if n != 0 {
		goto P
	}
O:
	if o != 0 {
		goto Q
	}
	aP = base.B2i32(n != 0)
R:
	ab = aP
p:
	c = base.B2i32(ab != 0)
b:
	if b == 0 {
		goto q
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aW == 0 {
		goto S
	}
	*I(p.Add(a, v(u(b))+36)) = aW + -1
T:
	Fn1420(m, ak)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		af = c
		goto i
	}
a:
	return 0
c:
	c = 1
	goto b
z:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if R != 0 {
		goto U
	}
	r = 1
V:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if R != bm {
		w = r
		goto d
	}
	s = *I(p.Add(a, v(u(e))+4))
	am = *I(p.Add(a, v(u(h))+4))
	if am < s {
		w = r
		goto d
	}
	if R != 0 {
		goto W
	}
	an = -1
X:
	if s < am {
		goto r
	}
	t = s<<2 + -4
	ao = s + 1
Y:
	ap = ao + -1
	if 1 <= ap {
		goto Z
	}
	S = 0
	goto l
A:
	al = -1
	goto B
U:
	r = -1
	goto V
d:
	S = w
	goto l
W:
	an = 1
	goto X
r:
	w = an
	goto d
Z:
	bn = *I(p.Add(a, u(e)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bn+t)), 0, 4)))
	bo = *I(p.Add(a, u(h)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bo+t)), 0, 4)))
	if u(ar) < u(aq) {
		w = r
		goto d
	}
	if u(ar) <= u(aq) {
		t = t + -4
		ao = ap
		goto Y
	}
	goto r
D:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if T != 0 {
		goto aa
	}
	x = 1
ab:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if T != bp {
		A = x
		goto e
	}
	y = *I(p.Add(a, v(u(f))+4))
	at = *I(p.Add(a, v(u(j))+4))
	if at < y {
		A = x
		goto e
	}
	if T != 0 {
		goto ac
	}
	au = -1
ad:
	if y < at {
		goto s
	}
	z = y<<2 + -4
	av = y + 1
ae:
	aw = av + -1
	if 1 <= aw {
		goto af
	}
	U = 0
	goto m
E:
	as = -1
	goto F
aa:
	x = -1
	goto ab
e:
	U = A
	goto m
ac:
	au = 1
	goto ad
s:
	A = au
	goto e
af:
	bq = *I(p.Add(a, u(f)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bq+z)), 0, 4)))
	br = *I(p.Add(a, u(j)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(br+z)), 0, 4)))
	if u(ay) < u(ax) {
		A = x
		goto e
	}
	if u(ay) <= u(ax) {
		z = z + -4
		av = aw
		goto ae
	}
	goto s
H:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if V != 0 {
		goto ag
	}
	C = 1
ah:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if V != bs {
		F = C
		goto f
	}
	D = *I(p.Add(a, v(u(g))+4))
	aA = *I(p.Add(a, v(u(d))+4))
	if aA < D {
		F = C
		goto f
	}
	if V != 0 {
		goto ai
	}
	aB = -1
aj:
	if D < aA {
		goto t
	}
	E = D<<2 + -4
	aC = D + 1
ak:
	aD = aC + -1
	if 1 <= aD {
		goto al
	}
	W = 0
	goto n
I:
	az = -1
	goto J
ag:
	C = -1
	goto ah
f:
	W = F
	goto n
ai:
	aB = 1
	goto aj
t:
	F = aB
	goto f
al:
	bt = *I(p.Add(a, u(g)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bt+E)), 0, 4)))
	bu = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bu+E)), 0, 4)))
	if u(aF) < u(aE) {
		F = C
		goto f
	}
	if u(aF) <= u(aE) {
		E = E + -4
		aC = aD
		goto ak
	}
	goto t
L:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if X != 0 {
		goto am
	}
	G = 1
an:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if X != bx {
		K = G
		goto g
	}
	H = *I(p.Add(a, v(u(k))+4))
	aJ = *I(p.Add(a, v(u(l))+4))
	if aJ < H {
		K = G
		goto g
	}
	if X != 0 {
		goto ao
	}
	aK = -1
ap:
	if H < aJ {
		goto u
	}
	J = H<<2 + -4
	aL = H + 1
aq:
	aM = aL + -1
	if 1 <= aM {
		goto ar
	}
	Y = 0
	goto o
M:
	aI = -1
	goto N
am:
	G = -1
	goto an
g:
	Y = K
	goto o
ao:
	aK = 1
	goto ap
u:
	K = aK
	goto g
ar:
	by = *I(p.Add(a, u(k)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(by+J)), 0, 4)))
	bz = *I(p.Add(a, u(l)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bz+J)), 0, 4)))
	if u(aO) < u(aN) {
		K = G
		goto g
	}
	if u(aO) <= u(aN) {
		J = J + -4
		aL = aM
		goto aq
	}
	goto u
P:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if aa != 0 {
		goto as
	}
	L = 1
at:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aa != bC {
		P = L
		goto h
	}
	N = *I(p.Add(a, v(u(o))+4))
	aQ = *I(p.Add(a, v(u(n))+4))
	if aQ < N {
		P = L
		goto h
	}
	if aa != 0 {
		goto au
	}
	aR = -1
av:
	if N < aQ {
		goto v
	}
	O = N<<2 + -4
	aS = N + 1
aw:
	aT = aS + -1
	if 1 <= aT {
		goto ax
	}
	ab = 0
	goto p
Q:
	aP = -1
	goto R
as:
	L = -1
	goto at
h:
	ab = P
	goto p
au:
	aR = 1
	goto av
v:
	P = aR
	goto h
ax:
	bD = *I(p.Add(a, u(o)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(bD+O)), 0, 4)))
	bE = *I(p.Add(a, u(n)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(bE+O)), 0, 4)))
	if u(aV) < u(aU) {
		P = L
		goto h
	}
	if u(aV) <= u(aU) {
		O = O + -4
		aS = aT
		goto aw
	}
	goto v
q:
	goto T
S:
	bF = *I(p.Add(a, v(u(b))+24))
	aX = bF + -1
	*I(p.Add(a, v(u(b))+24)) = aX
	bG = *I(p.Add(a, v(u(b))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bG+aX<<2)), 0, 4)))
	aY = *I(p.Add(a, v(u(b))+32))
	if u(aY) <= u(ac) {
		goto w
	}
	aZ = *I(p.Add(a, v(u(b))+12))
	a0 = ac - aY
	*I(p.Add(a, v(u(b))+12)) = aZ + a0
	ad = a0
	ae = (aZ + -1) & 15
ay:
	if ad == 0 {
		goto w
	}
	if ae != 0 {
		goto az
	}
	bH = *I(p.Add(a, v(u(b))+4))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bI
	a1 = 15
aA:
	ad = ad + 1
	ae = a1
	goto ay
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = ac
	goto q
az:
	a1 = ae + -1
	goto aA
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, Q, n, R, w, S, T, d, o, x, y, z, q, A, f i
	var C, r, U, D, E, j, k, V, W, X, Y, F, s, e, l, Z i
	var t, G, aa, H, ab, ac, ad, J, K, L, ae, af, ag, N, O, P i
	var ah, g, ai i
	h = 0
	if l1 == h {
		g = h
		goto a
	}
	if l2 == 0 {
		g = h
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		g = h
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if Q == 0 {
		g = h
		goto a
	}
	n = l2 + -1
	R = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = R & -16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 1 <= w {
		goto e
	}
	E = l1
	j = 0
	k = n
f:
	V = Fn2317(m, c, k+1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		g = 0
		goto a
	}
	X = *I(p.Add(a, v(u(c))+8))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = 0
	if F < k {
		goto g
	}
	s = F
h:
	e = 0
i:
	l = E + e
	if s == e {
		O = j + s
		P = l
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+44))
	t = X + Y + e
	G = Fn1271(m, Z, t, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 < G {
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+44))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = ab
	ac = *I(p.Add(a, v(u(l0))+28))
	ad = *I(p.Add(a, v(u(H))+28))
	*I(p.Add(a, v(u(l0))+28)) = ac | ad&15
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(J)
	K = j + e
	if J < K {
		goto k
	}
	L = G
l:
	return L
m:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ai)
	return f
a:
	return g
e:
	S = *I(p.Add(a, v(u(c))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	d = 0
	o = w
n:
	x = l1 + d
	y = base.B2i32(d < o) & base.B2i32(d < n)
	if y != 1 {
		f = d
		C = o
		r = x
		goto o
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+T+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(z)
	q = d + 1
	A = *I(p.Add(a, v(u(c))+12))
	if z != 10 {
		d = q
		o = A
		goto n
	}
	f = q
	C = A
	r = l1 + q
o:
	*I(p.Add(a, v(u(c))+12)) = C - f
	U = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = U + f
	D = n - f
	if y|base.B2i32(D == 0) == 1 {
		goto m
	}
	E = r
	j = f
	k = D
	goto f
b:
	return 0
g:
	s = k
	goto h
c:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(ah)
	g = O
	goto a
d:
	N = 1
	O = j + e + N
	P = l + N
	goto c
j:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ae)
	af = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = af + 1
	ag = i(*B(p.Add(a, u(t))))
	if ag == 10 {
		goto d
	}
	e = e + 1
	goto i
k:
	L = K
	goto l
	goto d
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, h, j, k, l, n, e, f, A, C, c, D, E, F, o i
	var q, G, H, J, K, L, r, s, N, O, P, Q, R, t, w, S i
	var T, U, V, W, x, y, X, Y, Z, aa, g i
	d = Fn3239(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	if d == 1172 {
		goto f
	}
	if d != 408 {
		goto b
	}
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if h == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if d != 408 {
		goto g
	}
	k = 1172
	if j == k {
		e = k
		goto d
	}
g:
	if j != 1172 {
		goto h
	}
	l = l1
i:
	if d == 1172 {
		goto j
	}
	n = l1
k:
	e = n
d:
	f = 0
	if l0 == f {
		g = f
		goto e
	}
	A = Fn3224(m, l0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if A == 0 {
		g = f
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l2
	c = *I(p.Add(a, u(l0)))
	if c == 6 {
		goto l
	}
	if c == 28 {
		goto m
	}
	if c == 116 {
		goto n
	}
	if c == 408 {
		goto o
	}
	if c == 1172 {
		goto a
	}
	if c != 912 {
		goto p
	}
l:
	if l2 != 0 {
		goto q
	}
	q = 0
r:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	H = G&254 | q
	*B(p.Add(a, v(u(l0))+44)) = b(H)
a:
	g = base.B2i32(l2 != 0)
e:
	return g
c:
	return 0
b:
	e = l1
	goto d
h:
	l = 408
	goto i
j:
	n = l
	goto k
p:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	aa = Z & 254
	*B(p.Add(a, v(u(l0))+44)) = b(aa)
	goto a
m:
	if l2 != 0 {
		goto s
	}
	y = 0
t:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	Y = X&254 | y
	*B(p.Add(a, v(u(l0))+44)) = b(Y)
	goto a
n:
	if l2 != 0 {
		goto u
	}
	w = 0
v:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	T = S&254 | w
	*B(p.Add(a, v(u(l0))+44)) = b(T)
	goto a
o:
	if l2 != 0 {
		goto w
	}
	s = 0
x:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	O = N&254 | s
	*B(p.Add(a, v(u(l0))+44)) = b(O)
	goto a
q:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if D != 0 {
		o = 1
		goto y
	}
	E = Fn4603(m, l2)
	a = m.M
	F = Fn4662(m)
	a = m.M
	o = base.B2i32(E != F)
y:
	q = base.B2i32(o != 0)
	goto r
w:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if J != 0 {
		r = 1
		goto z
	}
	K = Fn2027(m, l2)
	a = m.M
	L = Fn2026(m)
	a = m.M
	r = base.B2i32(K != L)
z:
	s = base.B2i32(r != 0)
	goto x
u:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if P != 0 {
		t = 1
		goto A
	}
	Q = Fn1781(m, l2)
	a = m.M
	R = Fn1803(m)
	a = m.M
	t = base.B2i32(Q != R)
A:
	w = base.B2i32(t != 0)
	goto v
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if U != 0 {
		x = 1
		goto B
	}
	V = Fn1718(m, l2)
	a = m.M
	W = Fn1708(m)
	a = m.M
	x = base.B2i32(V != W)
B:
	y = base.B2i32(x != 0)
	goto t
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ab, k, l, n, e, ac, ad, ae, t, o, C, D, E, q, r, f i
	var c, F, s, af, w, ag, d, G, H, K, L, x, N, ah, O, P i
	var Q, y, ai, h, R, S, T, U, z, V, aj, W, X, Y, A, g i
	var ak, al, am, Z i
	var aa j
	_ = af
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	k = l0
	l = l1
	n = l2
	e = ab
c:
	if e == 0 {
		goto d
	}
	if n != 0 {
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+e)), 0, 1))))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
		ae = ac ^ ad
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ae)
		t = 1
		k = k + t
		l = l + t
		n = n + -1
		e = (e + t) & 15
		goto c
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	C = 24
	D = 65280
	E = 8
	q = k
	r = l
	f = n
	c = o<<(uint(C)%32) | o&D<<(uint(E)%32) | (i(u(o)>>(uint(E)%32))&D | i(u(o)>>(uint(C)%32)))
e:
	if u(f) < 16 {
		goto f
	}
	F = i(u(f) >> 4)
	s = c + F
	af = base.B2i32(u(s) < u(c))
	if u(s) < u(c) {
		goto g
	}
	w = F
h:
	m.T0[l7].(func(*base.Module, i, i, i, i, i))(m, q, r, w, l3, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if u(s) < u(c) {
		goto i
	}
	d = s
j:
	G = 24
	H = 65280
	K = 8
	*I(p.Add(a, v(u(l4))+12)) = d<<(uint(G)%32) | d&H<<(uint(K)%32) | (i(u(d)>>(uint(K)%32))&H | i(u(d)>>(uint(G)%32)))
	if d != 0 {
		goto k
	}
	L = 1
	x = 11
l:
	N = l4 + x
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	O = L + ah
	*B(p.Add(a, u(N))) = b(O)
	P = -1
	Q = x + P
	if Q != P {
		L = i(u(O) >> 8)
		x = Q
		goto l
	}
k:
	y = w << 4
	q = q + y
	r = r + y
	f = f - y
	c = d
	goto e
f:
	if f == 0 {
		Z = e
		goto b
	}
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8))) = aa
	m.T0[l7].(func(*base.Module, i, i, i, i, i))(m, l5, l5, 1, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = c + 1
	R = 24
	S = 65280
	T = 8
	*I(p.Add(a, v(u(l4))+12)) = h<<(uint(R)%32) | h&S<<(uint(T)%32) | (i(u(h)>>(uint(T)%32))&S | i(u(h)>>(uint(R)%32)))
	if h != 0 {
		goto m
	}
	U = 1
	z = 11
n:
	V = l4 + z
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	W = U + aj
	*B(p.Add(a, u(V))) = b(W)
	X = -1
	Y = z + X
	if Y != X {
		U = i(u(W) >> 8)
		z = Y
		goto n
	}
m:
	A = f
	g = e
o:
	if A == 0 {
		Z = g
		goto b
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+g)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+g)), 0, 1))))
	am = ak ^ al
	*B(p.Add(a, base.MemoryEA(m, v(u(r+g)), 0, 1))) = b(am)
	A = A + -1
	g = g + 1
	goto o
g:
	w = 0 - c
	goto h
a:
	return
i:
	d = 0
	goto j
b:
	*I(p.Add(a, u(l6))) = Z
	return
}
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var x, t, w, g, e, h, j, A, C, D, k, l, n, E, F, G i
	var H, y, o, c, q, r, J, f, K, L, z, N, d, O, P, Q i
	var s i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 <= x {
		goto c
	}
	s = -1
a:
	*I(p.Add(a, u(l5))) = s
	return
c:
	t = l0
	w = l1
	g = l2
	e = x
	h = l1
	j = l0
d:
	if e == 0 {
		goto e
	}
	if g != 0 {
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 1))))
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
		D = A ^ C
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(D)
		k = 1
		t = t + k
		w = w + k
		g = g + -1
		e = (e + k) & 15
		h = h + k
		j = j + k
		goto d
	}
e:
	if (w|l4|t)&3 == 0 {
		goto f
	}
	l = 0
	n = e
g:
	if g == l {
		s = n
		goto a
	}
	if n != 0 {
		goto h
	}
	m.T0[l6].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+n)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+l)), 0, 1))))
	H = F ^ G
	*B(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 1))) = b(H)
	y = 1
	l = l + y
	n = (n + y) & 15
	goto g
f:
	o = g
	c = e
	q = h
	r = j
i:
	if u(o) < 16 {
		goto j
	}
	m.T0[l6].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	f = c
k:
	if 15 < u(f) {
		goto l
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4+f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 4))) = K ^ L
	f = f + 4
	goto k
b:
	return
j:
	if o == 0 {
		s = c
		goto a
	}
	m.T0[l6].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = 0
m:
	if o == d {
		goto n
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+c+d)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+c+d)), 0, 1))))
	Q = O ^ P
	*B(p.Add(a, base.MemoryEA(m, v(u(q+c+d)), 0, 1))) = b(Q)
	d = d + 1
	goto m
l:
	z = 16
	o = o + -16
	c = 0
	q = q + z
	r = r + z
	goto i
n:
	s = c + d
	goto a
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, G, c, J, j, r, s, t, w, K, x, d, y, f, z, k i
	var A, g, e, l, L, C, N, O, D, E, n, P, Q, R, T, F i
	var o, U, V, W, X, Y, Z, aa, ab, q i
	h = 0
	G = m.G0
	c = G - 144
	m.G0 = c
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = J
	r = h
	s = h
	t = h
c:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 127 < u(w) {
		x = 0
		goto d
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(w<<1)), 9500240, 2))))
	x = base.B2i32(3&K != 0)
d:
	if x == 0 {
		goto e
	}
	d = j + 1
	y = r
	f = s
f:
	if u(f) <= 98 {
		goto g
	}
	g = 1
	e = f
h:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l == 95 {
		goto i
	}
	if 127 < u(l) {
		C = 0
		goto j
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l<<1)), 9500240, 2))))
	C = base.B2i32(7&L != 0)
j:
	if C == 0 {
		goto k
	}
i:
	d = d + 1
	y = g
	f = e
	goto f
b:
	m.G0 = c + 144
	return q
e:
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 529284, 67, 404323)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	Fn2574(m, 55, 103, 173074, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	goto b
l:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+e)), 0, 1))) = b(n)
	if g == n {
		goto m
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 529284, 88, 404323)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = R
	Fn2574(m, 55, 100, 173074, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = n
	goto b
k:
	N = i(*B(p.Add(a, u(d))))
	if N != 46 {
		goto l
	}
	if u(e) <= 98 {
		goto n
	}
	D = 1
	E = e
o:
	j = d + 1
	r = D
	s = E
	t = 1
	goto c
g:
	z = 32
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if u(k+-65) < 26 {
		goto p
	}
	A = k
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+z+f)), 0, 1))) = b(A)
	g = y
	e = f + 1
	goto h
p:
	A = k ^ z
	goto q
n:
	O = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+e)), 0, 1))) = b(O)
	D = g
	E = e + 1
	goto o
m:
	F = d + -1
r:
	o = F + 1
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	V = Fn3553(m, U, 8)
	a = m.M
	if V != 0 {
		F = o
		goto r
	}
	*I(p.Add(a, u(l1))) = o
	W = Fn4437(m, l0, c+32, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = W
		q = 1
		goto b
	}
a:
	return 0
}
func Fn4572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, l, n, F, f, G, H, e, K, L, N, o, O, P, g i
	var Q, h, R, S, T, U, q, r, d, V, W, X, Y, Z, aa, s i
	var ab, ac, t, w, x, y, z, A, ad, B, C, ae, D, af, c i
	var ag, ah, ai, aj j
	_ = ab
	E = m.G0
	b = E - 48
	m.G0 = b
	l = b + 8
	n = b + 4
	if l == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = F
d:
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = -1
f:
	e = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	L = Fn4149(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 912 {
		c = e
		goto a
	}
	o = *I(p.Add(a, u(b)))
	if o == -1 {
		c = e
		goto a
	}
	if o == 16 {
		goto g
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn2573(m, 530166, 665, 433313)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 4, 149, g, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 48
	return c
c:
	goto f
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = G
	if n == 0 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	goto c
b:
	return 0
g:
	h = Fn4570(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	S = Fn4628(m, l0, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto i
	}
h:
	Fn4554(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = 0
	goto a
i:
	if l0 == 0 {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if q == 0 {
		c = e
		goto a
	}
	r = l0 + 52
	if r == 0 {
		c = e
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = d
	V = Fn4571(m, q, b+44, b+40, b+36, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		c = d
		goto a
	}
	X = *I(p.Add(a, v(u(b))+44))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, v(u(b))+40))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	s = b + 12
	if s != 0 {
		goto j
	}
	t = 0
k:
	if t == 0 {
		c = d
		goto a
	}
	w = b + 12
	if w != 0 {
		goto l
	}
	x = 0
m:
	if x == 0 {
		c = d
		goto a
	}
	y = b + 12
	if y != 0 {
		goto n
	}
	z = 0
o:
	if z == 0 {
		c = d
		goto a
	}
	A = b + 12
	ad = *I(p.Add(a, v(u(b))+36))
	if A != 0 {
		goto p
	}
	B = 0
q:
	if B == 0 {
		c = d
		goto a
	}
	C = b + 12
	ae = *I(p.Add(a, v(u(b))+32))
	if C != 0 {
		goto r
	}
	D = 0
s:
	if D == 0 {
		c = d
		goto a
	}
	ai = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ai
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = af
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = aj
	c = 1
	goto a
j:
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 9588264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = ac
	ag = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ag
	ah = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ah
	t = 1
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = Y
	x = 1
	goto m
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = aa
	z = 1
	goto o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = ad
	B = 1
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4))) = ae
	D = 1
	goto s
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var H, h, d, I, J, j, K, L, N, O, P, k, Q, l, n, R i
	var S, e, f, g, T, o, q, r, s, t, w, x, U, y, z, A i
	var C, D, E, c, F, V, W, X, Y, G i
	H = m.G0
	h = 48
	d = H - h
	m.G0 = d
	if u(l2) < u(h) {
		goto b
	}
	if 58 < u(l4) {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn2573(m, 532353, 561, 800234)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 4, 159, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	G = -1
e:
	m.G0 = d + 48
	return G
f:
	l = 2
	n = 0
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	e = l3 + l
	f = l4 + -51
	g = n - base.B2i32(R == n)&base.B2i32(S == l)
g:
	if f == 0 {
		goto h
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if T != 0 {
		goto i
	}
	o = -256
j:
	e = e + 1
	f = f + -1
	g = o & g
	goto g
c:
	L = Fn4478(m, l0, d, 48, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < L {
		goto f
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 532353, 572, 800234)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 786691, k, k)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto d
	}
a:
	return 0
h:
	q = l3 + l4
	r = q + -48
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	t = 255
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+-47)), 0, 1))))
	x = base.B2i32(s == i(u(l5)>>8)&t) & base.B2i32(w == l5&t)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+(l4+-49))), 0, 1))))
	if l6 < 1 {
		z = x
		goto k
	}
	y = 255
	z = x | base.B2i32(s == i(u(l6)>>8)&y)&base.B2i32(w == l6&y)
k:
	A = 0
	C = 255
	if U&C != 0 {
		goto l
	}
	D = C
m:
	if z != 0 {
		goto n
	}
	E = 0
o:
	c = A
p:
	F = 48
	if c == F {
		G = F
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))))
	X = Fn4677(m, E&g, V, W)
	a = m.M
	Y = X & 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))) = b(Y)
	c = c + 1
	goto p
i:
	o = -1
	goto j
l:
	D = A
	goto m
n:
	E = D
	goto o
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, s, b, f, t, w, x, y, z, A, n, g, B, C, D, E i
	var F, c, G, H, J, d, K, L, N, h, O, P, o, Q, R, q i
	var r, j, k, l, S, T, U i
	e = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	f = Fn4142(m, l0, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 528577, 259, 284776)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = l0
	Fn2574(m, 34, 115, 173533, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = e
e:
	r = 0
	j = r
	k = r
	l = q
c:
	Fn1109(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn1146(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn3734(m, l, 528577, 289)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 32
	return k
d:
	switch l3 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 528577, 270, 284776)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn2574(m, 34, 116, 173497, b+16)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		q = 0
		goto e
	}
a:
	return 0
i:
	d = Fn1145(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 528577, 276, 284776)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 34, 524301, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = h
	k = 0
	l = c
	goto c
b:
	if c != 0 {
		goto i
	}
	goto h
g:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	g = Fn1556(m, l1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		c = n
		goto b
	}
	C = Fn1172(m, g, b+28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = C
	Fn1174(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(b))+28))
	c = F
	goto b
f:
	z = Fn3758(m, l1, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	P = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, u(d))) = P
	o = 0
	Q = Fn5438(m, o, f, l2, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = d
	k = Q
	l = o
	goto c
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, e, d, s, h, g, t, w, x, c, y, z, A, B, C, D i
	var E, F, G, H, J, K, L, j, k, N, l, O, n, o, P, Q i
	var R, S, T, U, V, W, f, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, q, ah, ai, b i
	r = m.G0
	e = r - 16
	m.G0 = e
	d = 0
f:
	if l1 != 0 {
		goto g
	}
	h = -1
h:
	if d < h {
		goto i
	}
	b = 1
b:
	m.G0 = e + 16
	return b
j:
	b = 0
	goto b
i:
	g = 0
	if l1 == g {
		c = g
		goto d
	}
	if d < 0 {
		c = g
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t <= d {
		c = 0
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+d<<2)), 0, 4)))
	c = x
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 9359917
	*I(p.Add(a, u(e))) = l3
	y = Fn1302(m, l2, 172469, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch A {
	case 0:
		goto k
	case 1:
		goto l
	default:
		b = 0
		goto b
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = s
	goto h
c:
	goto j
a:
	return 0
e:
	if q < 1 {
		b = 0
		goto b
	}
	ah = Fn1278(m, l2, 9359890)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		d = d + 1
		goto f
	}
	b = 0
	goto b
l:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, u(j)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, u(k)))
	o = *I(p.Add(a, u(l)))
	P = Fn4149(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn4149(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn1106(m, l2, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		goto c
	}
	V = Fn1278(m, l2, 1028868)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 1 {
		goto c
	}
	f = 0
	X = Fn5578(m, l2, P, O, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		b = f
		goto b
	}
	Z = Fn1278(m, l2, 1535968)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		b = f
		goto b
	}
	ab = Fn1106(m, l2, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		b = f
		goto b
	}
	ad = Fn1278(m, l2, 1028868)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 1 {
		b = f
		goto b
	}
	af = Fn5578(m, l2, R, N, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = af
	goto e
k:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = Fn1106(m, l2, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		goto c
	}
	F = Fn1278(m, l2, 1535968)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		goto c
	}
	H = *I(p.Add(a, v(u(c))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = Fn1106(m, l2, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = K
	goto e
}
func Fn6321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, t, w, x, y, f, z, g, A, B, n, o, c, d, C i
	var D, E, F, G, h, H, q, J, K, L, j, N, O, P, k, Q i
	var R, S, l, T, r, U, e i
	s = m.G0
	b = s - 48
	m.G0 = b
	t = Fn1271(m, l0, b+16, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 24 {
		goto d
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522781, 960, 255015)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 9, 124, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 48
	return e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 16
	g = 0
	A = Fn6319(m, b+12, 24, g, l1, b+8, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = g
		goto b
	}
	n = *I(p.Add(a, v(u(b))+8))
	o = *I(p.Add(a, v(u(b))+4))
	c = n + o
	d = Fn3730(m, c, 522781, 968)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	D = Fn1271(m, l0, d, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == c {
		goto e
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 522781, 973, 255015)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 9, 124, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = h
f:
	Fn3736(m, d, c, 522781, 979)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		e = r
		goto b
	}
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	q = Fn2713(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 522781, 870, 27155)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 9, 524294, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = j
c:
	Fn2714(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = l
	goto f
g:
	if n == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 522781, 931, 27155)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 9, 113, k, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = k
	goto c
h:
	R = Fn6311(m, b+44, o, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
	goto c
}
func Fn7346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, R, ac, c, ad, ae, af, E, d, S, ag, e, ah, ai, aj i
	var F, f, T, ak, g, al, am, an, G, h, U, ao, k, ap, aq, ar i
	var H, l, V, as, n, at, au, av, K, o, W, aw, q, ax, ay, az i
	var L, r, X, aA, s, aB, aC, aD, N, t, Y, aE, w, aF, aG, aH i
	var O, x, Z, aI, y, aJ, aK, aL, P, z, aa, aM, A, aN, aO, Q i
	var B, ab, aP, C, aQ, aR i
	var aS, aT j
	D = 0
	if l1 == D {
		c = D
		goto c
	}
	b = l1
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if R == 0 {
		c = D
		goto c
	}
	ac = Fn9471(m, 375309, R)
	a = m.M
	if ac != 0 {
		goto o
	}
	c = b
c:
	if c == 0 {
		goto p
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	ae = Fn3825(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
p:
	E = 0
	if l1 == E {
		e = E
		goto d
	}
	d = l1
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if S == 0 {
		e = E
		goto d
	}
	ag = Fn9471(m, 329564, S)
	a = m.M
	if ag != 0 {
		goto r
	}
	e = d
d:
	if e == 0 {
		goto s
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ai = Fn3825(m, e, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
s:
	F = 0
	if l1 == F {
		g = F
		goto e
	}
	f = l1
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if T == 0 {
		g = F
		goto e
	}
	ak = Fn9471(m, 293976, T)
	a = m.M
	if ak != 0 {
		goto u
	}
	g = f
e:
	if g == 0 {
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	am = Fn3848(m, g, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
v:
	G = 0
	if l1 == G {
		k = G
		goto f
	}
	h = l1
w:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if U == 0 {
		k = G
		goto f
	}
	ao = Fn9471(m, 293961, U)
	a = m.M
	if ao != 0 {
		goto x
	}
	k = h
f:
	if k == 0 {
		goto y
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aq = Fn3848(m, k, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
y:
	H = 0
	if l1 == H {
		n = H
		goto g
	}
	l = l1
z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V == 0 {
		n = H
		goto g
	}
	as = Fn9471(m, 294383, V)
	a = m.M
	if as != 0 {
		goto A
	}
	n = l
g:
	if n == 0 {
		goto B
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	au = Fn3848(m, n, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
B:
	K = 0
	if l1 == K {
		q = K
		goto h
	}
	o = l1
C:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W == 0 {
		q = K
		goto h
	}
	aw = Fn9471(m, 294370, W)
	a = m.M
	if aw != 0 {
		goto D
	}
	q = o
h:
	if q == 0 {
		goto E
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	ay = Fn3848(m, q, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
E:
	L = 0
	if l1 == L {
		s = L
		goto i
	}
	r = l1
F:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if X == 0 {
		s = L
		goto i
	}
	aA = Fn9471(m, 294274, X)
	a = m.M
	if aA != 0 {
		goto G
	}
	s = r
i:
	if s == 0 {
		goto H
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	aC = Fn3848(m, s, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
H:
	N = 0
	if l1 == N {
		w = N
		goto j
	}
	t = l1
I:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if Y == 0 {
		w = N
		goto j
	}
	aE = Fn9471(m, 294306, Y)
	a = m.M
	if aE != 0 {
		goto J
	}
	w = t
j:
	if w == 0 {
		goto K
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	aG = Fn3848(m, w, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
K:
	O = 0
	if l1 == O {
		y = O
		goto k
	}
	x = l1
L:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if Z == 0 {
		y = O
		goto k
	}
	aI = Fn9471(m, 105213, Z)
	a = m.M
	if aI != 0 {
		goto M
	}
	y = x
k:
	if y == 0 {
		goto N
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	aK = Fn3832(m, y, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
N:
	P = 0
	if l1 == P {
		A = P
		goto l
	}
	z = l1
O:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == 0 {
		A = P
		goto l
	}
	aM = Fn9471(m, 397197, aa)
	a = m.M
	if aM != 0 {
		goto P
	}
	A = z
l:
	if A == 0 {
		goto Q
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	aN = Fn3851(m, A, aS)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
Q:
	Q = 0
	if l1 == Q {
		C = Q
		goto m
	}
	B = l1
R:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ab == 0 {
		C = Q
		goto m
	}
	aP = Fn9471(m, 312078, ab)
	a = m.M
	if aP != 0 {
		goto S
	}
	C = B
m:
	if C == 0 {
		goto T
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	aQ = Fn3851(m, C, aT)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
T:
	return 1
b:
	return 0
o:
	b = b + 20
	goto n
a:
	return 0
r:
	d = d + 20
	goto q
u:
	f = f + 20
	goto t
x:
	h = h + 20
	goto w
A:
	l = l + 20
	goto z
D:
	o = o + 20
	goto C
G:
	r = r + 20
	goto F
J:
	t = t + 20
	goto I
M:
	x = x + 20
	goto L
P:
	z = z + 20
	goto O
S:
	B = B + 20
	goto R
}
func Fn7380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, ad, d, e, n, H, J, K, ae, af, ag, ah, c, ai, f, L i
	var o, g, aj, ak, al, am, an, ao, ap, aq, N, ar, as, at, au, av i
	var O, P, Q, aw, q, h, z, ax, ay, R, S, az, r, T, aA, A i
	var C, aB, aC, U, V, aD, s, j, D, aE, aF, W, X, aG, t, Y i
	var aH, E, Z, aI, w, k, F, aJ, aK, aa, ab, aL, x, ac, aM, G i
	var l i
	y = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	n = *I(p.Add(a, v(u(l0))+96))
	H = 24
	J = 65280
	K = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 4))) = n<<(uint(H)%32) | n&J<<(uint(K)%32) | (i(u(n)>>(uint(K)%32))&J | i(u(n)>>(uint(H)%32)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ae == y {
		l = y
		goto b
	}
	if l3 == 0 {
		c = e
		goto e
	}
	if l4 == 0 {
		c = e
		goto e
	}
	af = Fn7393(m, l0, 2, l3, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		l = y
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+140))
	c = ah
e:
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(ai)
	if l2 == 0 {
		goto d
	}
	f = c + 242
	L = *I(p.Add(a, v(u(l0))+132))
	if L == 0 {
		goto i
	}
	base.MemoryCopy(m, f, c+20, L)
i:
	o = l1
	g = l2
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ak = *I(p.Add(a, u(c)))
	al = Fn2614(m, aj, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(c))+12))
	ao = *I(p.Add(a, v(u(l0))+132))
	ap = Fn2615(m, an, f, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(c))+12))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(ar) <= u(g) {
		goto k
	}
	as = Fn2616(m, N, f, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, o, f, g)
d:
	C = 0
	aB = Fn7393(m, l0, 3, C, C)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		l = C
		goto b
	}
	U = e + 20
	V = *I(p.Add(a, v(u(l0))+132))
	aD = *I(p.Add(a, v(u(l0))+132))
	s = V
	j = aD + U + -1
	D = 0
l:
	if s == 0 {
		goto m
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+130+s)), 0, 1))))
	W = aE + D&255 + aF
	*B(p.Add(a, u(j))) = b(W)
	X = -1
	s = s + X
	j = j + X
	D = i(u(W) >> 8)
	goto l
b:
	m.G0 = d + 16
	return l
a:
	return 0
c:
	l = 0
	goto b
k:
	au = Fn2616(m, N, o, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(c))+16))
	P = g - O
	if P == 0 {
		goto d
	}
	Q = 1
	aw = *I(p.Add(a, v(u(l0))+132))
	q = Q
	h = aw + f + -1
	z = 0
n:
	if q == 0 {
		goto o
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14+q)), 0, 1))))
	R = ax + z&255 + ay
	*B(p.Add(a, u(h))) = b(R)
	S = -1
	q = q + S
	h = h + S
	z = i(u(R) >> 8)
	goto n
p:
	o = o + O
	g = P
	goto j
o:
	if z&255 == 0 {
		goto f
	}
	az = *I(p.Add(a, v(u(l0))+132))
	r = 0
q:
	if Q-az == r {
		goto f
	}
	T = h + r
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	A = aA + 1
	*B(p.Add(a, u(T))) = b(A)
	if A&255 != A {
		r = r + -1
		goto q
	}
f:
	goto p
r:
	Z = 4
	aI = *I(p.Add(a, v(u(l0))+132))
	w = Z
	k = aI + U + -1
	F = 0
s:
	if w == 0 {
		goto t
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+10+w)), 0, 1))))
	aa = aJ + F&255 + aK
	*B(p.Add(a, u(k))) = b(aa)
	ab = -1
	w = w + ab
	k = k + ab
	F = i(u(aa) >> 8)
	goto s
m:
	if D&255 == 0 {
		goto g
	}
	aG = *I(p.Add(a, v(u(l0))+132))
	t = 0
u:
	if V-aG == t {
		goto g
	}
	Y = j + t
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	E = aH + 1
	*B(p.Add(a, u(Y))) = b(E)
	if E&255 != E {
		t = t + -1
		goto u
	}
g:
	goto r
v:
	l = 1
	goto b
t:
	if F&255 == 0 {
		goto h
	}
	aL = *I(p.Add(a, v(u(l0))+132))
	x = 0
w:
	if Z-aL == x {
		goto h
	}
	ac = k + x
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	G = aM + 1
	*B(p.Add(a, u(ac))) = b(G)
	if G&255 != G {
		x = x + -1
		goto w
	}
h:
	goto v
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, r, s, t, f, w, x, y, z, g, A, e, B, C, h i
	var D, j, E, F, G, k, H, J, K, l, L, b, N, d, O, P i
	var Q, R, S, T, U, V, W, X, Y, Z, c, aa, n i
	o = Fn7836(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		n = 0
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 528793, 145, 368642)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 130, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
c:
	return n
a:
	return 0
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 528793, 150, 368642)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 131, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	if e != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 528793, 156, 368642)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 122, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
f:
	j = Fn2821(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < j {
		goto g
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 528793, 161, 368642)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 142, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
g:
	if u(j) <= u(l2) {
		goto h
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 528793, 165, 368642)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 202, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
h:
	b = Fn2607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	c = 0
b:
	Fn2608(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = c
	goto c
i:
	d = 0
	O = Fn2614(m, b, e, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = d
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = Fn2615(m, b, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		c = d
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, v(u(l0))+8))
	W = Fn2615(m, b, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = d
		goto b
	}
	Y = Fn2617(m, b, l1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = base.B2i32(Y != 0)
	goto b
}
func Fn8218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var o, b, e, f, g, q, c, r, h, s, t, w, x, y, z, A i
	var C, D, k, E, F i
	var G, l, n, d j
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == l1 {
		goto h
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 45 {
		g = l0
		goto c
	}
	f = l0 + 1
	if f != l1 {
		g = f
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
d:
	d = 0
e:
	m.G0 = b + 16
	return d
b:
	l = Fn9458(m, g, b+12, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if F != l1 {
		goto f
	}
	if k != 68 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	d = -1
	goto e
j:
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = x
	Fn8949(m, 17640228)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
c:
	q = m.G1
	c = q + 28
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	s = base.AtomicLoad32_8u(m, h, i(17640228))
	if s&1 != 0 {
		goto b
	}
	t = Fn8947(m, 17640228)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	goto j
a:
	return 0
k:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
g:
	if e == 45 {
		goto l
	}
	n = l
m:
	d = n
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
i:
	*I(p.Add(a, u(c))) = r
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if E == l1 {
		goto g
	}
	goto f
l:
	n = 0 - l
	goto m
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, c, w, l, x, y, z, A, B, C, D, E, F, G i
	var n, H, K i
	var L, o, f, g, q, r, h, k, d, e j
	s = m.G0
	b = s - 32
	m.G0 = b
	if l1 == l2 {
		goto e
	}
	t = m.G1
	c = t + 28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	*I(p.Add(a, u(c))) = l
	x = base.AtomicLoad32_8u(m, l, i(17640228))
	if x&1 != 0 {
		goto c
	}
	y = Fn8947(m, 17640228)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	A = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = A
	Fn8949(m, 17640228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	Fn9457(m, b, l1, b+28, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	g = *J(p.Add(a, u(b)))
	n = *I(p.Add(a, u(c)))
	if n == 0 {
		goto g
	}
	r = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if K != l2 {
		h = r
		k = r
		goto d
	}
	if n != 68 {
		d = g
		e = f
		goto b
	}
	h = g
	k = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 4
	d = h
	e = k
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	m.G0 = b + 32
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 4
	o = 0
	d = o
	e = o
	goto b
a:
	return
f:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, u(c))) = w
	q = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if H == l2 {
		d = g
		e = f
		goto b
	}
	h = q
	k = q
	goto d
}
func Fn8683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, j, c, l, O, q, z, P, A, e, C, D, n, Q, E i
	var o, R, F, r, G, f, T, J, s, t, U, d, K, V, W, X i
	var w, L, N, g, Y i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if x == y {
		return l1
	}
	j = l1
	c = x
	l = y
c:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if O == 66 {
		goto d
	}
	return j
e:
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return g
d:
	q = c + 1
	*I(p.Add(a, u(l0))) = q
	z = 0
	if l == q {
		g = z
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u((P+-58)&255) < 246 {
		g = z
		goto a
	}
	A = 0
	e = A
	C = A
g:
	D = c + e
	n = D + 2
	*I(p.Add(a, u(l0))) = n
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+1)), 0, 1))))
	E = C*10 + Q
	o = E + -48
	if n == l {
		goto h
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if u((R+-48)&255) <= 9 {
		e = e + 1
		C = o
		goto g
	}
h:
	F = 0
	if u(l-c-e+-2) < u(o) {
		g = F
		goto a
	}
	*I(p.Add(a, u(l0))) = c + E + e + -46
	if o == 0 {
		g = F
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if u(G+-4056) <= 4294963207 {
		goto i
	}
	s = G
	t = r
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = s + 32
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 5, 2))))
	d = t + s
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = n
	K = d + 13
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	W = V&61440 | U&4032
	*H(p.Add(a, u(K))) = h(W)
	X = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = j
	w = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9702816
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	if L != N {
		j = w
		c = L
		l = N
		goto c
	}
	g = w
a:
	goto f
i:
	f = Fn9055(m, 4096)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = J
	*I(p.Add(a, u(f))) = r
	*I(p.Add(a, v(u(l0))+v(k[2]))) = f
	s = J
	t = f
	goto j
b:
	return 0
}
func Fn8847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, T, U, V, s, f, t, w, x, g, h, W, X, y, z, A i
	var Y, Z, aa, ab, c, C, d, D, E, F, G, k, l, ac, ad, H i
	var K, ae, L, e, N, O, P, Q, n, o, af, ag, R, S, ah, ai i
	var aj i
	var q j
	_ = Y
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, r, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+5) <= u(t) {
		y = s
		z = f
		goto c
	}
	w = t << 1
	x = f + 997
	if u(x) < u(w) {
		goto d
	}
	g = x
e:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, s, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l1))+4))
	y = h
	z = X
c:
	A = y + z
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 1027653, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, 0, 1027657, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+4)), 0, 1))) = b(aa)
	ab = *I(p.Add(a, v(u(l1))+4))
	c = ab + 5
	*I(p.Add(a, v(u(l1))+4)) = c
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if v(q) < 4294967296 {
		e = c
		goto f
	}
	C = *I(p.Add(a, u(l1)))
	d = base.I32_wrap_i64(j(v(q) >> 32))
	D = c + d
	E = *I(p.Add(a, v(u(l1))+8))
	if u(D) <= u(E) {
		H = c
		K = C
		goto g
	}
	F = E << 1
	G = D + 992
	if u(G) < u(F) {
		goto h
	}
	k = G
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, C, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l1))+4))
	H = ad
	K = l
g:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, K+H, base.I32_wrap_i64(q), d)
j:
	ae = *I(p.Add(a, v(u(l1))+4))
	L = ae + d
	*I(p.Add(a, v(u(l1))+4)) = L
	e = L
f:
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, v(u(l1))+8))
	if u(e+1) <= u(O) {
		R = N
		S = e
		goto k
	}
	P = O << 1
	Q = e + 993
	if u(Q) < u(P) {
		goto l
	}
	n = Q
m:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, N, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+4))
	R = o
	S = ag
k:
	ah = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 1))) = b(ah)
	ai = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ai + 1
	return
a:
	return
b:
	Fn9185(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = w
	goto e
h:
	k = F
	goto i
l:
	n = P
	goto m
}
func Fn9194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, l, f, x, ac, y, ad, ae, z, A, o, B, C, D, E, F j
	var q, n, g, G, af, H, ag, ah, K, L, r, N, O, P, Q, R j
	var ai, b, s, h, S, T, U, aj, d, V, ak, t, k, W, X, Y i
	var al, e, Z, am, aa, ab, an, c i
	w = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch s + 2 {
	case 0:
		t = 4
		q = w
		goto b
	case 1:
		goto e
	default:
	}
	h = -1
	if 999999999 < u(s) {
		c = h
		goto a
	}
	l = *J(p.Add(a, u(l2)))
	if l < 0 {
		c = h
		goto a
	}
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = S
	T = b + 32
	f = 0
	x = 1000000000
	U = b + 60
	aj = m.G0
	d = aj - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = S
	if l|j(-9223372036854775807-1) != f {
		goto f
	}
g:
	*I(p.Add(a, u(U))) = 1
c:
	Fn9611(m, d, x, f, l, f)
	a = m.M
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8))) = ad
	ae = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(T))) = ae
	m.G0 = d + 48
	z = 0
	A = *J(p.Add(a, v(u(b))+40))
	o = z - A&1
	ak = *I(p.Add(a, v(u(b))+60))
	if base.B2i32(o^A != z)|base.B2i32(ak != 0) != 0 {
		c = h
		goto a
	}
	if o < 0 {
		c = h
		goto a
	}
	B = 0
	C = *J(p.Add(a, v(u(b))+32))
	D = C + base.I64_extend_i32_u(s)
	E = base.I64_extend_i32_u(base.B2i32(v(D) < v(C))) + o
	F = B - E&1
	if F^E != B {
		c = h
		goto a
	}
	if F < 0 {
		c = h
		goto a
	}
	t = 5
	q = D
b:
	k = -1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if 999999999 < u(W) {
		c = k
		goto a
	}
	n = *J(p.Add(a, v(u(l2))+16))
	if n < 0 {
		c = k
		goto a
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = X
	g = 0
	G = 1000000000
	Y = b + 28
	al = m.G0
	e = al - 48
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = X
	if n|j(-9223372036854775807-1) != g {
		goto h
	}
i:
	*I(p.Add(a, u(Y))) = 1
d:
	Fn9611(m, e, G, g, n, g)
	a = m.M
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = ag
	ah = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(b))) = ah
	m.G0 = e + 48
	K = 0
	L = *J(p.Add(a, v(u(b))+8))
	r = K - L&1
	am = *I(p.Add(a, v(u(b))+28))
	if base.B2i32(r^L != K)|base.B2i32(am != 0) != 0 {
		c = k
		goto a
	}
	if r < 0 {
		c = k
		goto a
	}
	N = 0
	O = *J(p.Add(a, u(b)))
	P = O + base.I64_extend_i32_u(W)
	Q = base.I64_extend_i32_u(base.B2i32(v(P) < v(O))) + r
	R = N - Q&1
	if R^Q != N {
		c = k
		goto a
	}
	if R < 0 {
		c = k
		goto a
	}
	aa = -1
	ab = Fn9136(m, l0, (l3^aa)&1, l1, q, P, t)
	a = m.M
	if ab != 0 {
		goto j
	}
	c = 0
a:
	m.G0 = b + 64
	return c
e:
	t = 6
	q = w
	goto b
f:
	if v(l) < 2 {
		goto c
	}
	Fn9613(m, d+16, -1, 9223372036854775807, x, f)
	a = m.M
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if f == y {
		goto k
	}
	V = base.B2i32(v(y) < v(f))
l:
	if V != 0 {
		goto g
	}
	goto c
k:
	V = base.B2i32(v(ac) < v(l))
	goto l
h:
	if v(n) < 2 {
		goto d
	}
	Fn9613(m, e+16, -1, 9223372036854775807, G, g)
	a = m.M
	af = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if g == H {
		goto m
	}
	Z = base.B2i32(v(H) < v(g))
n:
	if Z != 0 {
		goto i
	}
	goto d
m:
	Z = base.B2i32(v(af) < v(n))
	goto n
j:
	an = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(an+28)), 0, 4))) = ab
	c = aa
	goto a
}
func Fn9199(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, n, E, g, F, G, H, J, K, L, N, h, j, f, O i
	var P, o, q, r, s, Q, t, R, w, x, l, y, z, d, S, T i
	var U, A, V, W, X, C, Y, Z, aa, e i
	_, _ = V, X
	D = m.G0
	c = D - 160
	m.G0 = c
	n = Fn9200(m, l0, c+156, 17643120, 17643124, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if n == -1 {
		e = -1
		goto a
	}
	g = -1
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17643120, 4)))
	H = Fn9198(m, n, G, c+8, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H == -1 {
		e = g
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if K&57344 == 16384 {
		goto d
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = 54
	e = g
a:
	m.G0 = c + 160
	return e
b:
	return 0
d:
	N = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	j = Fn9478(m, h)
	a = m.M
	f = *I(p.Add(a, k[3]))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O != 46 {
		goto c
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if P != 0 {
		goto c
	}
	o = 1
	q = 0
	r = j + o
	w = r
	x = o
	l = q
	y = r
	z = q
e:
	d = Fn9055(m, w+z+1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if d != 0 {
		goto f
	}
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4))) = 48
	e = g
	goto a
c:
	s = j + 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = base.B2i32(Q != 0)
	R = Fn9478(m, f)
	a = m.M
	w = s + t
	x = N
	l = t
	y = s
	z = R
	goto e
f:
	U = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(U)
	A = d + 1
	V = Fn9465(m, A, h)
	a = m.M
	if l == 0 {
		goto g
	}
	W = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))) = b(W)
g:
	if x == 0 {
		X = Fn9465(m, A+j+l, f)
		a = m.M
	}
	Fn9501(m, 17643144)
	a = m.M
	C = 0
	Y = *I(p.Add(a, k[4]))
	*I(p.Add(a, k[4])) = d
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643128, 1))))
	if Z == C {
		goto h
	}
	Fn9058(m, Y)
	a = m.M
h:
	aa = 1
	*B(p.Add(a, k[5])) = b(aa)
	Fn9502(m, 17643144)
	a = m.M
	e = C
	goto a
}
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cs, l, ct, cu, cv, aH, aI, cw, t, Q, aJ, cx, o, d, cy, n i
	var f, aK, ak, aL, cz, aM, R, C, aN, cA, al, aO, aP, aQ, T, cB i
	var aR, aS, am, aT, cC, aU, V, D, aV, cD, an, aW, aX, aY, W, cE i
	var aZ, a0, ao, a1, cF, a2, X, E, a3, cG, ap, a4, a5, a6, Y, cH i
	var a7, a8, aq, a9, cI, ba, Z, F, bb, cJ, ar, bc, bd, be, cK, cL i
	var bf, cM, bg, k, q, as, s, bh, bi, bj, at, bk, bl, bm, au, cN i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, aa, ab i
	var av, aw, bB, ax, w, x, ac, y, bC, bD, bE, bF, bG, bH, bI, bJ i
	var e, cO, bK, cP, bL, cQ, bM, cR, bN, cS, bO, cT, bP, cU, bQ, cV i
	var cW, bR, bS, bT, g, bU, ay, bV, cX, bW, ad, G, bX, cY, az, bY i
	var bZ, b0, ae, cZ, b1, b2, aA, b3, c0, b4, af, K, b5, c1, aB, b6 i
	var b7, b8, ag, c2, b9, ca, aC, cb, c3, cc, ah, L, cd, c4, aD, ce i
	var cf, cg, ai, c5, ch, ci, aE, cj, c6, ck, aj, N, cl, c7, aF, cm i
	var cn, co, c8, c, z, A, c9, da, db, dc, dd, cp, cq, r i
	var de, df, aG, cr, O, P j
	_, _, _, _, _, _, _, _ = cA, cD, cG, cJ, cY, c1, c4, c7
	cs = m.G0
	l = cs - 112
	m.G0 = l
	ct = Fn9310(m, l1, l+108)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto h
	}
	if ct < 1 {
		goto o
	}
	if l2 == 2 {
		r = -2
		goto b
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = cv
	*J(p.Add(a, u(l0))) = 1
p:
	r = 1
b:
	m.G0 = l + 112
	return r
o:
	aH = 37
	aI = Fn9470(m, l1, aH)
	a = m.M
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if cw == aH {
		goto q
	}
	t = 0
r:
	if t == 0 {
		o = l1
		goto i
	}
	Q = t - l1
	if 63 < Q {
		o = l1
		goto i
	}
	if Q == 0 {
		goto s
	}
	base.MemoryCopy(m, l+16, l1, Q)
s:
	aJ = l + 16
	cx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+Q)), 0, 1))) = b(cx)
	o = aJ
i:
	d = l + 92
	cy = m.G0
	n = cy - 16
	switch i(1) {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	cL = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cL+28)), 0, 4))) = 5
	z = -1
c:
	if 1 <= z {
		goto v
	}
	r = 0
	goto b
h:
	return 0
q:
	t = aI
	goto r
v:
	A = -2
	if l2 == 1 {
		r = A
		goto b
	}
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = de
	*I(p.Add(a, u(l0))) = 2
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = df
	if t != 0 {
		goto w
	}
	P = 0
d:
	*U(p.Add(a, v(u(l0))+4)) = u(P)
	goto p
a:
	z = c
	goto c
u:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bf != 58 {
		bg = o
		goto j
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if cM == 58 {
		goto x
	}
	z = 0
	goto c
t:
	f = 0
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ak = aK + -48
	if 9 < u(ak) {
		c = f
		goto a
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if u(aL+-48) <= 9 {
		goto y
	}
	aP = ak
	aQ = 1
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aP)
	T = o + aQ
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if cB != 46 {
		c = f
		goto a
	}
	aR = T + 1
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	am = aS + -48
	if 9 < u(am) {
		c = f
		goto a
	}
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 2, 1))))
	if u(aT+-48) <= 9 {
		goto A
	}
	aX = 1
	aY = am
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(aY)
	W = aR + aX
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if cE != 46 {
		c = f
		goto a
	}
	aZ = W + 1
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	ao = a0 + -48
	if 9 < u(ao) {
		c = f
		goto a
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 2, 1))))
	if u(a1+-48) <= 9 {
		goto C
	}
	a5 = 1
	a6 = ao
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(a6)
	Y = aZ + a5
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if cH != 46 {
		c = f
		goto a
	}
	a7 = Y + 1
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	aq = a8 + -48
	if 9 < u(aq) {
		c = f
		goto a
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 1))))
	if 9 < u(a9+-48) {
		bd = aq
		be = 1
		goto E
	}
	if a8 == 48 {
		c = f
		goto a
	}
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 3, 1))))
	ba = -48
	Z = cI + ba
	F = 10
	bb = aq*F + a9 + ba
	cJ = base.B2i32(u(Z) < u(F))
	if u(Z) < u(F) {
		goto F
	}
	ar = bb
G:
	if 255 < u(ar) {
		c = f
		goto a
	}
	if u(Z) < u(F) {
		goto H
	}
	bc = 2
I:
	bd = ar
	be = bc
E:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(bd)
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+be)), 0, 1))))
	z = base.B2i32(cK == 0)
	goto c
y:
	if aK == 48 {
		c = f
		goto a
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	aM = -48
	R = cz + aM
	C = 10
	aN = ak*C + aL + aM
	cA = base.B2i32(u(R) < u(C))
	if u(R) < u(C) {
		goto J
	}
	al = aN
K:
	if 255 < u(al) {
		c = f
		goto a
	}
	if u(R) < u(C) {
		goto L
	}
	aO = 2
M:
	aP = al
	aQ = aO
	goto z
J:
	al = R + aN*C
	goto K
L:
	aO = 3
	goto M
A:
	if aS == 48 {
		c = f
		goto a
	}
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 3, 1))))
	aU = -48
	V = cC + aU
	D = 10
	aV = am*D + aT + aU
	cD = base.B2i32(u(V) < u(D))
	if u(V) < u(D) {
		goto N
	}
	an = aV
O:
	if 255 < u(an) {
		c = f
		goto a
	}
	if u(V) < u(D) {
		goto P
	}
	aW = 2
Q:
	aX = aW
	aY = an
	goto B
N:
	an = V + aV*D
	goto O
P:
	aW = 3
	goto Q
C:
	if a0 == 48 {
		c = f
		goto a
	}
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 3, 1))))
	a2 = -48
	X = cF + a2
	E = 10
	a3 = ao*E + a1 + a2
	cG = base.B2i32(u(X) < u(E))
	if u(X) < u(E) {
		goto R
	}
	ap = a3
S:
	if 255 < u(ap) {
		c = f
		goto a
	}
	if u(X) < u(E) {
		goto T
	}
	a4 = 2
U:
	a5 = a4
	a6 = ap
	goto D
R:
	ap = X + a3*E
	goto S
T:
	a4 = 3
	goto U
F:
	ar = Z + bb*F
	goto G
H:
	bc = 3
	goto I
j:
	k = 0
	q = bg
	as = bf
	s = -1
V:
	if as&255 != 58 {
		goto W
	}
	if s < 0 {
		goto X
	}
W:
	bh = base.I32_extend8_s(as)
	bi = bh + -48
	if u(bi) < 10 {
		at = bi
		goto Y
	}
	bj = bh | 32
	if 5 < u(bj+-97) {
		goto k
	}
	at = bj + -87
Y:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	bl = bk + -48
	if u(bl) < 10 {
		bp = bl
		goto l
	}
	bm = bk | 32
	if u(bm+-97) <= 5 {
		goto Z
	}
	aa = at
	ab = 1
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(n|k&7<<1)), 0, 2))) = h(aa)
	av = q + ab
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aw != 0 {
		goto aa
	}
	bB = 1
	if -1 < s {
		w = k
		x = q
		ac = bB
		y = s
		goto e
	}
	if k == 7 {
		w = k
		x = q
		ac = bB
		y = s
		goto e
	}
	z = 0
	goto c
x:
	bg = o + 1
	goto j
ab:
	g = 0
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ay = bU + -48
	if 9 < u(ay) {
		c = g
		goto a
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	if u(bV+-48) <= 9 {
		goto ac
	}
	bZ = ay
	b0 = 1
ad:
	*B(p.Add(a, v(u(d))+12)) = b(bZ)
	ae = x + b0
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if cZ != 46 {
		c = g
		goto a
	}
	b1 = ae + 1
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	aA = b2 + -48
	if 9 < u(aA) {
		c = g
		goto a
	}
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 2, 1))))
	if u(b3+-48) <= 9 {
		goto ae
	}
	b7 = 1
	b8 = aA
af:
	*B(p.Add(a, v(u(d))+13)) = b(b8)
	ag = b1 + b7
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if c2 != 46 {
		c = g
		goto a
	}
	b9 = ag + 1
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 1))))
	aC = ca + -48
	if 9 < u(aC) {
		c = g
		goto a
	}
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 2, 1))))
	if u(cb+-48) <= 9 {
		goto ag
	}
	cf = 1
	cg = aC
ah:
	*B(p.Add(a, v(u(d))+14)) = b(cg)
	ai = b9 + cf
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if c5 != 46 {
		c = g
		goto a
	}
	ch = ai + 1
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 1))))
	aE = ci + -48
	if 9 < u(aE) {
		c = g
		goto a
	}
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 2, 1))))
	if 9 < u(cj+-48) {
		cn = aE
		co = 1
		goto ai
	}
	if ci == 48 {
		c = g
		goto a
	}
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 3, 1))))
	ck = -48
	aj = c6 + ck
	N = 10
	cl = aE*N + cj + ck
	c7 = base.B2i32(u(aj) < u(N))
	if u(aj) < u(N) {
		goto aj
	}
	aF = cl
ak:
	if 255 < u(aF) {
		c = g
		goto a
	}
	if u(aj) < u(N) {
		goto al
	}
	cm = 2
am:
	cn = aF
	co = cm
ai:
	*B(p.Add(a, v(u(d))+15)) = b(cn)
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ch+co)), 0, 1))))
	c = base.B2i32(c8 == 0)
	goto a
m:
	k = k + 1
	q = bS
	as = bR
	s = bT
	goto V
an:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	bR = cW
	bS = av + 1
	bT = s
	goto m
e:
	if y < 0 {
		goto g
	}
	bC = (w-y)<<1 + 2
	if bC == 0 {
		goto ao
	}
	bD = 1
	bE = n + y<<(uint(bD)%32)
	base.MemoryCopy(m, bE-w<<(uint(bD)%32)+14, bE, bC)
ao:
	if 6 < w {
		goto g
	}
	bF = 7 - w
	bG = 1
	if bG < bF {
		goto ap
	}
	bH = bG
aq:
	bI = bH << 1
	if bI == 0 {
		goto g
	}
	base.MemoryFill(m, n+y<<1, i(0), bI)
g:
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	e = 8
	cO = bJ<<(uint(e)%32) | i(u(bJ)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(cO)
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	cP = bK<<(uint(e)%32) | i(u(bK)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))) = h(cP)
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))))
	cQ = bL<<(uint(e)%32) | i(u(bL)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(cQ)
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 2))))
	cR = bM<<(uint(e)%32) | i(u(bM)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))) = h(cR)
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 2))))
	cS = bN<<(uint(e)%32) | i(u(bN)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))) = h(cS)
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 10, 2))))
	cT = bO<<(uint(e)%32) | i(u(bO)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 2))) = h(cT)
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 2))))
	cU = bP<<(uint(e)%32) | i(u(bP)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(cU)
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 14, 2))))
	cV = bQ<<(uint(e)%32) | i(u(bQ)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(cV)
	if ac == 0 {
		goto ab
	}
	z = 1
	goto c
l:
	bq = bp + at<<4
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	bs = br + -48
	if u(bs) < 10 {
		bu = bs
		goto ar
	}
	bt = br | 32
	if 5 < u(bt+-97) {
		goto as
	}
	bu = bt + -87
ar:
	bv = bu + bq<<4
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	bx = bw + -48
	if u(bx) < 10 {
		bz = bx
		goto at
	}
	by = bw | 32
	if 5 < u(by+-97) {
		goto au
	}
	bz = by + -87
at:
	bA = 4
	aa = bz + bv<<(uint(bA)%32)
	ab = bA
	goto f
Z:
	bp = bm + -87
	goto l
k:
	z = 0
	goto c
X:
	au = 1
	cN = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n|k&7<<(uint(au)%32))), 0, 2))) = h(cN)
	bn = q + au
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if bo == 0 {
		w = k
		x = bn
		ac = au
		y = k
		goto e
	}
	if k != 7 {
		bR = bo
		bS = bn
		bT = k
		goto m
	}
	goto k
au:
	aa = bv
	ab = 3
	goto f
as:
	aa = bq
	ab = 2
	goto f
aa:
	ax = 0
	if k == 7 {
		c = ax
		goto a
	}
	if aw == 58 {
		goto an
	}
	if aw != 46 {
		c = ax
		goto a
	}
	if 5 < u(k) {
		goto av
	}
	if s < 0 {
		c = ax
		goto a
	}
av:
	w = k + 1
	x = q
	ac = 0
	y = s
	goto e
ap:
	bH = bF
	goto aq
ac:
	if bU == 48 {
		c = g
		goto a
	}
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	bW = -48
	ad = cX + bW
	G = 10
	bX = ay*G + bV + bW
	cY = base.B2i32(u(ad) < u(G))
	if u(ad) < u(G) {
		goto aw
	}
	az = bX
ax:
	if 255 < u(az) {
		c = g
		goto a
	}
	if u(ad) < u(G) {
		goto ay
	}
	bY = 2
az:
	bZ = az
	b0 = bY
	goto ad
aw:
	az = ad + bX*G
	goto ax
ay:
	bY = 3
	goto az
ae:
	if b2 == 48 {
		c = g
		goto a
	}
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 3, 1))))
	b4 = -48
	af = c0 + b4
	K = 10
	b5 = aA*K + b3 + b4
	c1 = base.B2i32(u(af) < u(K))
	if u(af) < u(K) {
		goto aA
	}
	aB = b5
aB:
	if 255 < u(aB) {
		c = g
		goto a
	}
	if u(af) < u(K) {
		goto aC
	}
	b6 = 2
aD:
	b7 = b6
	b8 = aB
	goto af
aA:
	aB = af + b5*K
	goto aB
aC:
	b6 = 3
	goto aD
ag:
	if ca == 48 {
		c = g
		goto a
	}
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 1))))
	cc = -48
	ah = c3 + cc
	L = 10
	cd = aC*L + cb + cc
	c4 = base.B2i32(u(ah) < u(L))
	if u(ah) < u(L) {
		goto aE
	}
	aD = cd
aF:
	if 255 < u(aD) {
		c = g
		goto a
	}
	if u(ah) < u(L) {
		goto aG
	}
	ce = 2
aH:
	cf = ce
	cg = aD
	goto ah
aE:
	aD = ah + cd*L
	goto aF
aG:
	ce = 3
	goto aH
aj:
	aF = aj + cl*N
	goto ak
al:
	cm = 3
	goto am
w:
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	if 9 < u(c9+-48) {
		goto aI
	}
	aG = Fn9458(m, t+1, l+12, 10)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto h
	}
	db = *I(p.Add(a, v(u(l))+12))
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 1))))
	if dc != 0 {
		O = aG
		goto n
	}
	if v(aG) <= 4294967295 {
		P = aG
		goto d
	}
	r = A
	goto b
n:
	cp = i(*S(p.Add(a, v(u(l))+93)))
	cq = i(*B(p.Add(a, v(u(l))+92)))
	if cq != 254 {
		goto aJ
	}
	if cp < -64 {
		goto aK
	}
aJ:
	if cq != 255 {
		r = A
		goto b
	}
	if cp&15 != 2 {
		r = A
		goto b
	}
	if 18446744069414584321 <= v(O+-4294967296) {
		P = O
		goto d
	}
	r = A
	goto b
aI:
	cr = 0
	dd = i(*B(p.Add(a, u(t))))
	if dd == 0 {
		P = cr
		goto d
	}
	O = cr
	goto n
aK:
	if v(O+-4294967296) < 18446744069414584321 {
		r = A
		goto b
	}
	P = O
	goto d
}
func Fn9548(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, f, c, d, g, z, k, l, A, B, n, o, C, q, D i
	var r, E, s, t, h, w, x, j, e i
	y = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	g = c & 1073741823
	if f != g {
		goto b
	}
	if d&8 == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if -1 < z {
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	r = c & 1073741824
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if E == 0 {
		t = r
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 0
	if d&4 != 0 {
		goto g
	}
	s = 10
h:
	return s
a:
	return e
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	w = b + 72
	*I(p.Add(a, v(u(l0))+12)) = w
	x = l0 + 16
	if h == w {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4))) = x
i:
	*I(p.Add(a, v(u(b))+72)) = x
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = j
	if t == j {
		e = j
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	e = 62
	goto a
b:
	l = 56
	if g == 1073741822 {
		e = l
		goto a
	}
	if g != 0 {
		goto j
	}
	if c == 0 {
		goto e
	}
	if d&4 != 0 {
		goto e
	}
j:
	return 10
c:
	if d&3 != 1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 2147483646 < u(k) {
		e = 6
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = k + 1
	return 0
e:
	if d&128 == 0 {
		o = f
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if A != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+76)) = -12
l:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = l0 + 16
	if B != 0 {
		goto m
	}
	n = f
n:
	o = n
k:
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(c), base.Ui32(o|c&1073741824)))
	if C == c {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 0
	q = 12
	if d&q != q {
		goto p
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D != 0 {
		e = l
		goto a
	}
p:
	return 10
m:
	n = f | -2147483648
	goto n
o:
	if d&8 == 0 {
		t = c
		goto d
	}
	r = c
	goto f
g:
	s = 56
	goto h
}
func Fn9760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, w, E, F, G, H, K, b, L, N, e, x, O, f, y i
	var P, g, h, Q, l, z, d, A, n, C, o, R, q, r, S, s i
	var t, T, U, V, W, X, Y, Z, aa i
	var ab j
	_, _, _ = U, X, Z
	D = m.G0
	c = D - 32
	m.G0 = c
	w = Fn24176(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	x = Fn64572(m, N, 65536, e, e)
	a = m.M
	if x == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 3
d:
	O = *I(p.Add(a, u(b)))
	f = 0
	y = Fn64572(m, O, 2, f, f)
	a = m.M
	if y == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 15025
e:
	P = *I(p.Add(a, u(b)))
	g = 0
	h = Fn64572(m, P, 512, g, g)
	a = m.M
	if h == g {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 6
	*I(p.Add(a, u(h))) = 224781
f:
	Q = *I(p.Add(a, u(b)))
	l = 0
	z = Fn64572(m, Q, 128, l, l)
	a = m.M
	if z == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 2353
g:
	d = 26
h:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 1))))
	if A == 47 {
		goto b
	}
	if A == 92 {
		goto b
	}
	n = -1
	C = d + n
	if C != n {
		d = C
		goto h
	}
	o = n
i:
	R = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, R, 64, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 25 - o
	*I(p.Add(a, u(r))) = o + 517038
j:
	S = *I(p.Add(a, u(b)))
	s = 0
	t = Fn64572(m, S, 256, s, s)
	a = m.M
	if t == s {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 10
	*I(p.Add(a, u(t))) = 1466707
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = T
	U = Fn9627(m, b, 15025, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
	Z = Fn9629(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
a:
	return
b:
	o = d
	goto i
l:
	W = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn9629(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, k, r, s, t, w, x, y, z, l, A, C, D, E, F i
	var g, G, H, J, K, n, L, N, e, O, h, P, Q, R, d, f i
	var S, T, o i
	var U j
	q = m.G0
	c = q - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if k == 245 {
		f = 0
		goto b
	}
	if k == 255 {
		f = 0
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if r == 0 {
		goto d
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	U = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if U != 0 {
		goto e
	}
	x = 1
	*B(p.Add(a, v(u(c))+32)) = b(x)
	y = 0
	*B(p.Add(a, v(u(c))+12)) = b(y)
	z = *I(p.Add(a, u(l4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 64, 4)))
	*I(p.Add(a, v(u(c))+8)) = l
	if l != 0 {
		goto f
	}
	A = 1
	*B(p.Add(a, v(u(c))+12)) = b(A)
f:
	C = Fn28887(m, l3, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, v(u(c))+32)))
	if E != 1 {
		goto c
	}
	F = i(*B(p.Add(a, v(u(c))+12)))
	if F&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+8))
	if g == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 1))) = b(K)
	o = 0
g:
	m.G0 = c + 48
	return o
b:
	S = Fn17338(m, c+44, 0, 1020456, l1, l2, l3, f, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = S
	goto g
d:
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	if u(O-h) < 72 {
		goto h
	}
	*I(p.Add(a, v(u(e))+4)) = h + 72
	d = h
i:
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, i(0), i(72))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9755556
j:
	*I(p.Add(a, u(l4))) = d
	f = d
	goto b
e:
	n = *I(p.Add(a, u(l4)))
	if n != 0 {
		f = n
		goto b
	}
	goto d
a:
	return 0
h:
	P = Fn52150(m, e, 72)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = P
		goto i
	}
	m.ExcPending = 0
	m.G0 = c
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
func Fn9882(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var D, k, e, E, n, q, F, G, K, L, N, r, O, P, Q, R i
	var s, S, T, V, W, X, Y, Z, aa, ab, ac, l, t, ad, w, c i
	var x, ae, af, y, ag, o, ah, ai, aj, ak i
	var z, al, A j
	var C, am d
	var an, g f
	_, _ = K, aa
	D = m.G0
	k = D - 16
	m.G0 = k
	e = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	g = f(1)
b:
	m.G0 = k + 16
	return g
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = 4294967296
	n = 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k+8+n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 668, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N+q<<2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 116, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 9 {
		goto e
	}
	s = n + 4
	if s == 8 {
		goto f
	}
	n = s
	goto d
a:
	return f(0)
f:
	am = Fn9884(m, l1, l0, e, l5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = base.F32_demote_f64(am)
	goto b
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if T == 0 {
		g = f(0)
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	W = Fn9693(m, 168, V, 9685386)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 668, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	l = 1
	t = 2
	ad = base.I32_rem_s(q+l, t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad<<(uint(t)%32))), 0, 4)))
	z = 0
	c = Fn12990(m, W)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = l
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, v(u(c))+120)) = w
	ae = 8
	*B(p.Add(a, v(u(c))+98)) = b(ae)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(x)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(af)
	al = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = al * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto g
	}
	y = base.I32_wrap_i64(A)
h:
	*I(p.Add(a, v(u(c))+80)) = y
	ag = 8
	*B(p.Add(a, v(u(c))+98)) = b(ag)
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(o)
	*B(p.Add(a, v(u(c))+104)) = b(o)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9753244
	*B(p.Add(a, v(u(c))+132)) = b(o)
	ah = *I(p.Add(a, v(u(e))+156))
	C = Fn9879(m, l1, ah, 3, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if base.F64_ge(C, d(0)) == 0 {
		goto i
	}
	g = base.F32_demote_f64(C)
	goto b
g:
	y = -1
	goto h
i:
	an = Fn13329(m, e, l5, f(0.1))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = an
	goto b
}
func Fn12013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, b, e, l, n, f, B, C, o, g, h, D, E, q, F, G i
	var c, r, H, s, K, L, d, N, O, t, P, Q, R, w, x, y i
	var S, T, z, U, V, k i
	var W, X j
	A = m.G0
	b = A - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = 1
	n = l0 + e>>(uint(l)%32)
	f = *I(p.Add(a, u(l1)))
	if e&l == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+f)), 0, 4)))
	o = C
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = *I(p.Add(a, u(l3)))
	D = m.T0[o].(func(*base.Module, i, i) i)(m, n, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		k = l0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if q == 0 {
		goto e
	}
	F = m.G1
	G = *I(p.Add(a, v(u(l0))+116))
	c = G
	r = q << 2
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = H
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = e
	*I(p.Add(a, v(u(b))+36)) = f
	*I(p.Add(a, v(u(b))+32)) = g
	*I(p.Add(a, v(u(b))+28)) = h
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 308, 4)))
	W = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = W
	X = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+16)) = X
	d = m.T0[L].(func(*base.Module, i, i, i, i, i) i)(m, s, b+16, b+44, b+8, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	O = *I(p.Add(a, u(c)))
	if O == d {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 5884, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if Q == 3 {
		goto i
	}
	Fn24138(m, t, c, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	*I(p.Add(a, u(c))) = d
h:
	w = r + -4
	if w != 0 {
		c = c + 4
		r = w
		goto f
	}
e:
	x = 1
	y = l0 + g>>(uint(x)%32)
	if g&x == 0 {
		z = h
		goto j
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+h)), 0, 4)))
	z = T
j:
	U = m.T0[z].(func(*base.Module, i, i) i)(m, y, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = U
b:
	m.G0 = b + 48
	return k
c:
	o = f
	goto d
a:
	return 0
g:
	k = 0
	goto b
}
func Fn13026(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, c, z, A, C, D, E, F, G, H, K, L, N, h, k, O i
	var P, d, Q, R, S, T, U, V, W, X, l, Y, n, o, q, e i
	var f, Z, r, aa, s, t, w, x i
	var ab, g, ac j
	y = m.G0
	c = y - 128
	m.G0 = c
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1024, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1022, 1))))
	if D&2 != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 188, 4)))
	ab = m.T0[F].(func(*base.Module, i) j)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if ab != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 84, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 19 < u(h) {
		goto e
	}
	if i(1)<<(uint(h)%32)&949376 != 0 {
		goto a
	}
e:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(k)
	*I(p.Add(a, v(u(c))+80)) = k
	*I(p.Add(a, v(u(c))+76)) = 15060140
	g = 0
	*J(p.Add(a, v(u(c))+68)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	*J(p.Add(a, u(c))) = g
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 144, 4)))
	d = m.T0[P].(func(*base.Module, i, i) i)(m, l0, c+68)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if d != 0 {
		goto f
	}
	e = d
	f = 1
d:
	Z = i(*B(p.Add(a, v(u(c))+84)))
	if Z != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(c))+80)) = r
	*B(p.Add(a, v(u(c))+84)) = b(r)
	aa = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, aa)
	a = m.M
g:
	if f == 0 {
		x = e
		goto h
	}
a:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	t = 6
	if u(s) < u(t) {
		goto i
	}
	w = t
j:
	x = w
h:
	m.G0 = c + 128
	return x
b:
	return 0
k:
	if U != 0 {
		e = d
		f = 1
		goto d
	}
	n = *I(p.Add(a, v(u(c))+4))
	o = 6
	if u(n) < u(o) {
		goto l
	}
	q = o
m:
	e = q
	f = 0
	goto d
c:
	W = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))))
	if X != 1 {
		goto n
	}
	l = 0
	*I(p.Add(a, v(u(c))+80)) = l
	*B(p.Add(a, v(u(c))+84)) = b(l)
	Y = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, Y)
	a = m.M
n:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	S = *I(p.Add(a, u(d)))
	T = *I(p.Add(a, v(u(d))+4))
	U = Fn27274(m, R, S, T, c+88, 4, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto k
l:
	q = n
	goto m
i:
	w = s
	goto j
}
func Fn13262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, c, h, P, Q, R, S, T, d, s, U, t, w, x, j, y i
	var e, z, A, V, W, C, D, E, l, F, G, X, H, Y, Z, aa i
	var f, ab, ac, n, o, g, J, q, ad, K, ae, L, N, af, ag, r i
	O = m.G0
	c = O - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn28781(m, h, P, Q, c+44, c+43)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		r = l1
		goto c
	}
	T = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	U = m.G1
	if s == d {
		E = c + 36
		goto g
	}
	t = s - d
	w = 3
	if u(t) < u(w) {
		goto h
	}
	x = w
i:
	j = T + d
	y = x
	e = c + 36
j:
	z = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(A&15)), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 1))) = b(V)
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(W)
	C = e + 2
	D = y + -1
	if D != 0 {
		j = j + z
		y = D
		e = C
		goto j
	}
	E = C
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(U+384)), 0, 4)))
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(F)
	G = i(*B(p.Add(a, v(u(c))+43)))
	if l2 == F {
		goto d
	}
	if G&1 == 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, u(c))) = X
	*I(p.Add(a, v(u(c))+4)) = c + 36
	H = 0
	Fn52178(m, 1300, H, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = H
c:
	m.G0 = c + 48
	return r
a:
	return 0
h:
	x = t
	goto i
d:
	if l3 == 0 {
		f = l1
		goto b
	}
	if G&1 == 0 {
		f = l1
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1434, 1))))
	if Z&96 == 0 {
		goto k
	}
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aa)
	f = 0
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1756, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	n = 1300
	o = 0
	g = -40
l:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if n < q {
		goto e
	}
	if J+q <= n {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	K = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(n-q)<<(uint(K)%32)+o<<(uint(K)%32))), 0, 4)))
	N = ae
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = af
	*I(p.Add(a, v(u(c))+20)) = c + 36
	Fn25222(m, l, 1, 1300, N, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = f
	goto c
k:
	*I(p.Add(a, v(u(l1))+4)) = d
	f = l1
	goto b
f:
	N = 433701
	goto m
e:
	L = g + 4
	if L != 0 {
		o = J + o
		g = L
		goto l
	}
	goto f
	goto f
}
func Fn16040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var V u
	a := m.M
	var W, c, w, x, y, d, f, X, n, Y, z, Z, A, aa, ab, ac i
	var ad, ae, af, ag, ah, h, ai, aj, ak, C, al, am, e, an, b, ao i
	var ap, aq, ar, as, at, au, D, E, F, G, av, aw, H, q, K, r i
	var ax, ay, o, az, L, aA, N, aB, aC, aD, aE, aF, O, P, Q, l i
	var aG, R, s, T, t, aH, aI, g i
	var aJ, aK, aL j
	_, _, _, _, _, _ = Y, aa, ai, aw, az, aI
	W = m.G0
	c = W - 528
	m.G0 = c
	if l2 == 21 {
		goto e
	}
	d = l2*12 + 17904752
f:
	f = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	Y = base.B2i32(n < f)
	if n < f {
		goto g
	}
	z = d
h:
	Z = *I(p.Add(a, v(u(d))+4))
	if n < f {
		goto i
	}
	A = n
j:
	aa = Fn29154(m, l1, 1, 894155, f, z, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn16041(m, l1, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		g = f
		goto a
	}
	ae = 0
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818892, 1))))
	if af&1 == ae {
		g = f
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if ag == 0 {
		g = f
		goto a
	}
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if c == 0 {
		goto k
	}
	ai = Fn9092(m, 0, h)
	a = m.M
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aJ
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ak = base.I32_div_s(aj, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(ak)
k:
	m.G0 = h + 16
	C = 0
	al = i(*B(p.Add(a, k[9])))
	if al != 1 {
		g = C
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+60))
	if am == 0 {
		g = C
		goto a
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	an = m.G0
	b = an - 32
	m.G0 = b
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 1))))
	ap = *I(p.Add(a, v(u(e))+4))
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, v(u(e))+24))
	as = *I(p.Add(a, v(u(e))+20))
	at = *I(p.Add(a, v(u(e))+44))
	au = *I(p.Add(a, v(u(e))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 747386
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 747483
	if at != 0 {
		goto l
	}
	D = 9359917
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 1535624
	*I(p.Add(a, u(b))) = 747484
	if ar != 0 {
		goto n
	}
	E = 9359917
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = E
	if ap != 0 {
		goto p
	}
	F = 9359917
q:
	*I(p.Add(a, v(u(b))+4)) = F
	if ao != 0 {
		goto r
	}
	G = 9359917
s:
	av = Fn52297(m, c, 512, G, b)
	a = m.M
	m.G0 = b + 32
	aw = Fn9559(m, l0, 0)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+60))
	if H != 0 {
		goto t
	}
	Q = 0
c:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, v(u(l0))+4))
	R = 0
	s = l & 2147483647
	if s == 1 {
		goto u
	}
	T = l + -1
v:
	if s == 2147483647 {
		goto w
	}
	t = T
x:
	aH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(l), base.Ui32(t)))
	if l != aH {
		goto c
	}
	if t != 0 {
		goto d
	}
	if aG != 0 {
		goto y
	}
	if -1 < l {
		goto d
	}
y:
	aI = Fn9368(m, l0, s)
	a = m.M
d:
	g = Q
a:
	m.G0 = c + 528
	return g & 1
e:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17710360, 4)))
	if w < 2 {
		goto z
	}
	x = 17905004
A:
	if w != 0 {
		goto B
	}
	y = 17905004
C:
	d = y
	goto f
z:
	x = 17905172
	goto A
B:
	y = x
	goto C
g:
	z = X
	goto h
i:
	A = Z
	goto j
b:
	return 0
l:
	D = au
	goto m
n:
	E = as
	goto o
p:
	F = aq
	goto q
r:
	G = e + 100
	goto s
t:
	q = H
	K = 0
	r = l0 + 64
D:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	ay = *I(p.Add(a, u(d)))
	o = i(*S(p.Add(a, v(u(d))+11)))
	az = base.B2i32(o < 0)
	if o < 0 {
		goto E
	}
	L = d
F:
	aA = *I(p.Add(a, v(u(d))+4))
	if o < 0 {
		goto G
	}
	N = o
H:
	aB = *I(p.Add(a, v(u(l1))+1736))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, j, i, i, i, i, i, i, i, i) i)(m, q, l1, aK*1000000+aL, c, av-c, ax, L, N, l3, l4, aB)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	O = K | aE
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if P != 0 {
		q = P
		K = O
		r = r + 4
		goto D
	}
	Q = O
	goto c
E:
	L = ay
	goto F
G:
	N = aA
	goto H
u:
	T = R
	goto v
w:
	t = R
	goto x
}
func Fn16451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, L, h, y, j, k, z, N, l, A, e, B, C, D, n, f i
	var o, E, F, b, O, c, q, G, r, P, H, J, s, g, t, Q i
	var w, R, K, d i
	if l1 == l2 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
		*I(p.Add(a, u(l0))) = l3
		return
	}
	if l2 == l3 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
		*I(p.Add(a, u(l0))) = l1
		return
	}
	x = l1 + 4
	if x != l2 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l3 - l2
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, x, h)
d:
	y = l1 + h
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = L
	d = y
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = d
	return
c:
	if l2+4 != l3 {
		goto e
	}
	j = l3 + -4
	k = j - l1
	z = l3 - k
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if j == l1 {
		goto b
	}
	if k == 0 {
		goto b
	}
	base.MemoryCopy(m, z, l1, k)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = N
	d = z
	goto a
e:
	l = l2 - l1
	A = 2
	e = l >> (uint(A) % 32)
	B = l3 - l2
	C = B >> (uint(A) % 32)
	if e == C {
		goto f
	}
	n = e
	o = C
	D = n
	f = o
g:
	E = base.I32_rem_s(D, f)
	if E != 0 {
		n = f
		o = E
		D = n
		f = o
		goto g
	}
	F = l1 + f<<2
h:
	b = F + -4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = b + l
	r = b
	c = q
	G = r
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = P
	H = 2
	J = (l3 - c) >> (uint(H) % 32)
	if e < J {
		goto j
	}
	s = l1 + (e-J)<<(uint(H)%32)
k:
	if s != b {
		q = s
		r = c
		c = q
		G = r
		goto i
	}
	*I(p.Add(a, u(c))) = O
	if b != l1 {
		F = b
		goto h
	}
	d = l1 + B
	goto a
f:
	g = 0
l:
	t = l1 + g
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = l2 + g
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(t))) = R
	*I(p.Add(a, u(w))) = Q
	if t+4 == l2 {
		d = l2
		goto a
	}
	K = 4
	if w+K != l3 {
		g = g + K
		goto l
	}
	d = l2
	goto a
j:
	s = c + l
	goto k
}
func Fn16676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, r, s, G, H, J, K, L, t, w, N, c, d, g, O i
	var x, y, f, z, h, k, A, C, e, P, Q, l, n, D, o, q i
	var R, S, T i
	var U j
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if F != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+24))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if r != s {
		t = r
		w = s
		goto d
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 188, 4)))
	U = m.T0[H].(func(*base.Module, i) j)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if U&4611686018427387904 != 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+192))
	L = *I(p.Add(a, v(u(l1))+24))
	t = L
	w = K
d:
	if t == w {
		goto f
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 29, 1))) = b(N)
a:
	return 0
g:
	Fn9770(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn16677(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = 1
	*B(p.Add(a, v(u(l1))+28)) = b(R)
	goto a
b:
	return 0
f:
	c = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+4))
	if c == d {
		goto i
	}
	g = c
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if O == l0 {
		goto a
	}
	x = g + 4
	if x != d {
		g = x
		goto j
	}
i:
	y = *I(p.Add(a, v(u(l1))+8))
	if u(y) <= u(d) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l0
	q = d + 4
c:
	*I(p.Add(a, v(u(l1))+4)) = q
	goto a
k:
	f = d - c
	z = f >> 2
	h = z + 1
	if 1073741824 <= u(h) {
		goto h
	}
	k = y - c
	A = k >> 1
	if u(h) < u(A) {
		goto l
	}
	C = h
m:
	if u(k) < 2147483644 {
		goto n
	}
	e = 1073741823
o:
	if e != 0 {
		goto p
	}
	l = 0
q:
	n = l + f
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l0
	D = n - z<<2
	if f == 0 {
		goto r
	}
	base.MemoryCopy(m, D, c, f)
r:
	*I(p.Add(a, v(u(l1))+8)) = l + e<<2
	o = n + 4
	*I(p.Add(a, v(u(l1))+4)) = o
	*I(p.Add(a, u(l1))) = D
	if c == 0 {
		q = o
		goto c
	}
	Fn9018(m, c, k)
	a = m.M
	q = o
	goto c
p:
	if 1073741824 <= u(e) {
		goto g
	}
	P = Fn9012(m, e<<2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	l = P
	goto q
l:
	C = A
	goto m
n:
	e = C
	goto o
}
func Fn17292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, c, g, E, F, G, K, L, N, O, k, P, Q, l, R, S i
	var T, n, U, o, V, W, d, q, X, r, Y, s, Z, aa, ab, t i
	var ac, ad, ae, w, af, x, ag, ah, ai, y, f, aj, z, ak, A, C i
	var al, e i
	var am, an, ao j
	_ = ag
	D = m.G0
	c = D - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 664, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	am = m.T0[N].(func(*base.Module, i) j)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if am != 0 {
		e = 0
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 4)))
	l = m.T0[Q].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 72, 4)))
	if T == 3 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+12))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if U != 1 {
		goto f
	}
	o = Fn9693(m, 120, n, 9685386)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if o != 0 {
		goto g
	}
	*I(p.Add(a, u(l3))) = 0
d:
	z = 1
	ak = i(*B(p.Add(a, v(u(c))+28)))
	if ak == 0 {
		e = z
		goto b
	}
	A = z
h:
	C = 0
	*I(p.Add(a, v(u(c))+24)) = C
	*B(p.Add(a, v(u(c))+28)) = b(C)
	al = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, al)
	a = m.M
	e = A
b:
	m.G0 = c + 32
	return e
a:
	return 0
e:
	f = 0
	aj = i(*B(p.Add(a, v(u(c))+28)))
	if aj == f {
		e = f
		goto b
	}
	A = f
	goto h
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = t
	if x == 0 {
		y = t
		goto j
	}
	ag = Fn17294(m, x+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, u(l2)))
	y = ai
j:
	if y == 0 {
		goto d
	}
	goto e
c:
	ad = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ae != 1 {
		goto k
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	af = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, af)
	a = m.M
k:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	t = Fn17610(m, n, aa, ab, G)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto i
g:
	W = *I(p.Add(a, u(l3)))
	d = Fn12990(m, o)
	a = m.M
	q = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(q)
	*I(p.Add(a, u(d))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*I(p.Add(a, v(u(d))+48)) = q
	*I(p.Add(a, v(u(d))+44)) = 15060140
	X = 257
	*H(p.Add(a, v(u(d))+105)) = h(X)
	*I(p.Add(a, v(u(d))+80)) = 0
	r = 1
	*B(p.Add(a, v(u(d))+103)) = b(r)
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto l
	}
	s = 3
m:
	*I(p.Add(a, v(u(d))+52)) = s
	an = *J(p.Add(a, base.MemoryEA(m, v(u(W+56)), 0, 8)))
	*J(p.Add(a, v(u(d))+56)) = an
	Z = 1
	*B(p.Add(a, v(u(d))+64)) = b(Z)
	*I(p.Add(a, u(l3))) = d
	goto e
l:
	s = r
	goto m
}
func Fn18659(m *base.Module, l0 int32) {
	a := m.M
	var V, W, X, r, Y, Z, s, aa, t, w, c, ab, ac, ad, e, f i
	var g, x, ae, y, z, h, A, d, C, k, l, D, E, F, G, n i
	var H, K, L, af, N, ag, o, q, ah, O, P, Q, R, ai, aj i
	var S, ak, T, U j
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if V == -2147483648 {
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))))
	X = W + -1
	*B(p.Add(a, v(u(l0))+34)) = b(X)
	r = *I(p.Add(a, v(u(l0))+16))
	if r == 0 {
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, r, Y<<3)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = 0
d:
	*J(p.Add(a, v(u(l0))+20)) = 0
	Fn18656(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+20))
	t = aa << 3
	if t == 0 {
		goto b
	}
	base.MemoryFill(m, s, i(0), t)
b:
	w = *I(p.Add(a, v(u(l0))+12))
	if w == 0 {
		goto e
	}
	c = 0
f:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(c)>>7)&33554428)), 0, 4)))
	S = Fn18658(m, ac+c&511<<3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = base.I32_wrap_i64(S)&255 | 256
	f = *I(p.Add(a, v(u(l0))+16))
	ak = j(*B(p.Add(a, v(u(l0))+34)))
	g = base.I32_wrap_i64(j(v(S) >> (uint(ak) % 64)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<3)), 0, 4)))
	if u(x) <= u(e) {
		k = g
		l = e
		D = x
		goto g
	}
	ae = *I(p.Add(a, v(u(l0))+20))
	y = g
	z = e
h:
	h = z + 256
	A = y + 1
	if A == ae {
		goto i
	}
	d = A
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+d<<3)), 0, 4)))
	if u(h) < u(C) {
		y = d
		z = h
		goto h
	}
	k = d
	l = h
	D = C
g:
	E = f + k<<3
	if D != 0 {
		goto k
	}
	O = l
	P = E
	Q = c
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = base.I64_extend_i32_u(Q)<<32 | base.I64_extend_i32_u(O)
	R = c + 1
	if R != w {
		c = R
		goto f
	}
e:
	return
c:
	ai = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ai + -1
	Fn16609(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	d = 0
	goto j
k:
	F = k
	G = l
	n = E
	H = c
m:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	U = 32
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(H)<<(uint(U)%64) | base.I64_extend_i32_u(G)
	K = base.I32_wrap_i64(T) + 256
	L = base.I32_wrap_i64(j(v(T) >> (uint(U) % 64)))
	af = *I(p.Add(a, v(u(l0))+16))
	N = F + 1
	ag = *I(p.Add(a, v(u(l0))+20))
	if N == ag {
		goto n
	}
	o = N
o:
	q = af + o<<3
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ah != 0 {
		F = o
		G = K
		n = q
		H = L
		goto m
	}
	O = K
	P = q
	Q = L
	goto l
n:
	o = 0
	goto o
}
func Fn19483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, K, L, N, s, O, P, c, Q, t, R, S, l, w, n i
	var x, y, T, z, U, k, A, V, W, X, C, o, Y, Z, aa, D i
	var q, e, E, r i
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
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = s
b:
	m.G0 = d + 32
	return r
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 224, P, 9685386)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		r = c
		goto b
	}
	t = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	R = *I(p.Add(a, v(u(l3))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = R + S<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+n&z<<(uint(l)%32))), 0, 4)))
	k = 1
	A = n + k
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ab
	X = 12
	ac = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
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
	D = 3
f:
	*I(p.Add(a, v(u(c))+52)) = D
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
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = g
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = U
	*J(p.Add(a, v(u(c))+160)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(e)
	*I(p.Add(a, v(u(c))+192)) = e
	E = 15060140
	*I(p.Add(a, v(u(c))+188)) = E
	*B(p.Add(a, v(u(c))+105)) = b(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(e)
	*I(p.Add(a, v(u(c))+212)) = e
	*I(p.Add(a, v(u(c))+208)) = E
	*I(p.Add(a, u(c))) = 10183952
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 1))) = b(e)
	r = c
	goto b
a:
	return 0
e:
	D = k
	goto f
}
func Fn20562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, g, d, K, t, L, N, c, w, x, e, O, h, y, o i
	var k, P, Q, R, S, T, q, z, V, W, X, A, f, r, C, l i
	var Y, D, E, F, s, Z, G, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var n, aj, H i
	var ak j
	_, _, _, _, _, _, _ = N, O, Y, ab, ad, ah, aj
	J = m.G0
	b = J - 16
	m.G0 = b
	g = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 337
	*I(p.Add(a, v(u(b))+8)) = 509096
	d = l1 + 6408 + g*28
	*I(p.Add(a, v(u(b))+4)) = d
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if K&15 != 0 {
		goto e
	}
	t = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if L == t {
		goto f
	}
e:
	N = Fn9547(m, d, 0)
	a = m.M
f:
	c = l1 + g*248
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	x = c + 8
	e = *I(p.Add(a, v(u(c))+4))
	O = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	h = x
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e < 0 {
		goto i
	}
	o = e
j:
	if o == 0 {
		A = w
		f = e
		r = h
		C = y
		goto k
	}
	k = h
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, l2, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto m
	}
	if S != 0 {
		z = k
		goto n
	}
	q = k + 4
	if q != h+o<<2 {
		k = q
		goto l
	}
	z = q
n:
	V = *I(p.Add(a, v(u(c))+12))
	W = *I(p.Add(a, v(u(c))+8))
	X = *I(p.Add(a, v(u(c))+4))
	A = W
	f = X
	r = z
	C = V
k:
	l = 0
	Y = base.B2i32(f < l)
	if f < l {
		goto o
	}
	D = x
p:
	if f < l {
		goto q
	}
	E = f
r:
	if r == D+E<<2 {
		n = l
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = F
	s = F + 3128
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if Z&15 != 0 {
		goto s
	}
	G = 0
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if aa == G {
		goto t
	}
s:
	ab = Fn9547(m, s, 0)
	a = m.M
t:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 6536, 4)))
	if ag < 2 {
		n = 1
		goto b
	}
	ah = Fn20563(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	n = 2
b:
	aj = Fn9550(m, d)
	a = m.M
	if n == 0 {
		goto u
	}
	if n == 2 {
		goto a
	}
v:
	m.G0 = b + 16
	return
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	goto v
g:
	h = w
	goto h
m:
	ac = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = Fn12971(m, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
c:
	return
i:
	o = y
	goto j
o:
	D = A
	goto p
q:
	E = C
	goto r
a:
	goto w
u:
	H = g + 1
	if H != 8 {
		g = H
		goto d
	}
	goto a
	goto a
}
func Fn21521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, t, f, g, h, d, w, x, y, z, A, k, e i
	var C, D, E, F, G, H, J, K, L, N, O, P, Q, R, S, T i
	var l, U, V, n, W, o i
	var X j
	_, _, _, _ = s, x, z, Q
	q = m.G0
	c = q - 1056
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r != 14814388 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	s = Fn12334(m, l0, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	o = 0
e:
	m.G0 = c + 1056
	return o
d:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = 1024
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 29
	g = l1
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if d == 0 {
		goto g
	}
	w = Fn9478(m, d)
	a = m.M
	x = Fn28764(m, c+12, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn28764(m, c+12, 1409934, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = h
	goto f
c:
	return 0
b:
	V = i(*B(p.Add(a, v(u(c))+28)))
	if V != 1 {
		goto h
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	W = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, W)
	a = m.M
h:
	o = base.B2i32(e == 0)
	goto e
a:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if T != 1 {
		goto i
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	U = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, U)
	a = m.M
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto c
g:
	k = *I(p.Add(a, v(u(c))+16))
	if k == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+16)) = k + -1
j:
	e = Fn9798(m, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = *I(p.Add(a, v(u(c))+12))
	H = *I(p.Add(a, v(u(c))+16))
	J = Fn52155(m, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+16))
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	O = Fn11994(m, e, J, L, N, 4, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = O
	Q = Fn12334(m, l0, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22512(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, n, o, F, G, H, h, J, K, L, N, O, j, P, Q, R i
	var S, T, U, q, V, W, X, k, Y, c, r, Z, s, aa, t, ab i
	var ac, w, x, ad, y, z, ae, l, A, af, C, e, ag, ah, ai, aj i
	var E, ak, al, f i
	var am d
	_ = W
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 304, 4)))
	if o == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	G = *I(p.Add(a, v(u(n))+128))
	base.MemoryCopy(m, F, G, o)
h:
	H = *I(p.Add(a, u(g)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 356, 4)))
	if h == 0 {
		goto f
	}
	if h == 0 {
		goto f
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 236, 4)))
	base.MemoryFill(m, J, i(255), h)
f:
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 288, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if O != 0 {
		goto i
	}
	j = 1
	P = i(*B(p.Add(a, v(u(l0))+88)))
	if P != j {
		goto j
	}
	Q = Fn22588(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	f = j
c:
	return f
d:
	k = Fn22513(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	if N != 0 {
		f = k
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 288, 4)))
	if Z == 0 {
		goto e
	}
	s = 0
	aa = i(*B(p.Add(a, v(u(l0))+88)))
	if aa != 1 {
		e = s
		goto b
	}
	t = 0
	ab = i(*B(p.Add(a, v(u(r))+18)))
	if ab&1 == t {
		e = t
		goto b
	}
	ac = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 444, 4)))
	if w == 64 {
		e = 0
		goto b
	}
	x = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	y = ad + w*112
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if z == x {
		e = x
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	l = ae + 18
	A = z * 24
k:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if af&32 != 0 {
		goto l
	}
	C = A + -24
	if C != 0 {
		l = l + 24
		A = C
		goto k
	}
	e = 0
b:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	ah = *I(p.Add(a, v(u(l0))+16))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah*112)), 6, 1))))
	if ai&8 == 0 {
		E = s
		goto m
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1697, 1))))
	E = aj
m:
	if E|e != 0 {
		goto e
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	ak = Fn25242(m, c, am)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto e
	}
	return 1
i:
	q = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 288, 4)))
	if V == 0 {
		goto d
	}
	W = Fn13846(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
g:
	U = 1
	*B(p.Add(a, v(u(l0))+96)) = b(U)
	goto d
j:
	S = Fn22507(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		f = j
		goto c
	}
	goto g
a:
	return 0
e:
	f = 0
	goto c
l:
	e = 1
	goto b
}
func Fn23523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, h, l, e, H, n, o, J, K, L, q, N, O, P, r i
	var s, t, f, w, Q, R, S, T, x, U, V, W, y, z, X, Y i
	var Z, aa, A, ab, ac, j, C, E, ad, ae, af, c i
	var F, G d
	g = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = k + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(l) < u(h) {
		c = g
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(l2))) = h
	if e == 0 {
		c = g
		goto a
	}
	if u(i(u(l-h)>>4)) < u(e) {
		c = g
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	o = e*53 + n + 1
	if u(o) <= u(H) {
		q = n
		goto c
	}
	J = Fn28751(m, l1, o, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	return 1
a:
	return c
c:
	N = *I(p.Add(a, u(l1)))
	O = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(N+q)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l1))+4))
	r = P + 1
	*I(p.Add(a, v(u(l1))+4)) = r
	s = e
	t = r
e:
	f = *I(p.Add(a, u(l2)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*I(p.Add(a, u(l2))) = f + 8
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*I(p.Add(a, u(l2))) = f + 16
	w = 1
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		c = w
		goto a
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(G)&9223372036854775807 {
		c = w
		goto a
	}
	Q = *I(p.Add(a, u(l1)))
	R = Fn65639(m, F, 1, 25, Q+t, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	x = R + T
	*I(p.Add(a, v(u(l1))+4)) = x
	U = *I(p.Add(a, u(l1)))
	V = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(U+x)), 0, 1))) = b(V)
	W = *I(p.Add(a, v(u(l1))+4))
	y = 1
	z = W + y
	*I(p.Add(a, v(u(l1))+4)) = z
	X = *I(p.Add(a, u(l1)))
	Y = Fn65639(m, G, y, 25, X+z, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	A = Y + aa
	*I(p.Add(a, v(u(l1))+4)) = A
	ab = *I(p.Add(a, u(l1)))
	ac = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+A)), 0, 1))) = b(ac)
	j = *I(p.Add(a, v(u(l1))+4))
	C = j + 1
	*I(p.Add(a, v(u(l1))+4)) = C
	E = s + -1
	if E != 0 {
		s = E
		t = C
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = j
	ad = *I(p.Add(a, u(l1)))
	ae = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+j)), 0, 1))) = b(ae)
	af = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = af + 1
	c = 0
	goto a
d:
	L = *I(p.Add(a, v(u(l1))+4))
	q = L
	goto c
b:
	return 0
}
func Fn23552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, g, y, z, A, C, D, E, l, F, n, G, H, K, o i
	var q, L, N, O, P, Q, R, S, h, k, T, e, U, V, f, c i
	var r, W, X, Y, Z, aa, ab, ac, ad, d i
	var s, t, w, ae, af j
	_, _, _, _ = P, R, X, Z
	x = m.G0
	b = x - 32
	m.G0 = b
	g = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = Fn16390(m, y, 20000, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = g
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = Fn23741(m, l1, 40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = g
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	F = *I(p.Add(a, v(u(l2))+4))
	n = F + 4
	if u(n) <= u(l) {
		o = n
		goto e
	}
	G = Fn28751(m, l2, l+511, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = g
		goto b
	}
	K = *I(p.Add(a, v(u(l2))+4))
	o = K + 4
e:
	*I(p.Add(a, v(u(l2))+4)) = o
	s = 549755813888
	q = 0
	t = 0
f:
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = w
	*I(p.Add(a, u(b))) = 10278476
	*J(p.Add(a, v(u(b))+16)) = t&-9007199254740992 | s | 43
	L = Fn23521(m, b, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	if L == 0 {
		goto h
	}
	R = Fn23553(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 32
	return d
a:
	return 0
i:
	Z = Fn23553(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+C)), 0, 4))) = r
	ac = Fn23741(m, l1, 41)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
g:
	O = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn23553(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
h:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	if u(k) <= u(h) {
		c = h
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	e = h
j:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+1+U)), 0, 1))))
	if V&8 == 0 {
		c = e
		goto c
	}
	f = e + 1
	*I(p.Add(a, u(l1))) = f
	if f != k {
		e = f
		goto j
	}
	c = f
c:
	r = q + 1
	if u(k) <= u(c) {
		goto d
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if W != 44 {
		goto d
	}
	*I(p.Add(a, u(l1))) = c + 1
	X = Fn23553(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	af = *J(p.Add(a, v(u(b))+16))
	s = 1099511627776
	q = r
	t = af
	goto f
d:
	goto i
}
func Fn24063(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, G, o, H, q, K, r, L, N, s, O, t, P, Q, R i
	var S, T, V, w, W, X, x, Y, y, z, Z, aa, d, A i
	var c, e, ab, C, ac, ad, D, ae, f, g, E, h, F j
	_, _, _, _, _, _ = N, Q, R, S, T, V
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	*I(p.Add(a, v(u(l0))+688)) = l
	c = *J(p.Add(a, v(u(l0))+664))
	*J(p.Add(a, v(u(l0))+672)) = c
	n = *I(p.Add(a, v(u(l0))+4))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1988, 1))))
	if G != 1 {
		goto e
	}
	if l&1 != 0 {
		goto f
	}
e:
	o = l0 + 696
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 1))))
	if H != 0 {
		y = o
		h = c
		z = n
		goto a
	}
	d = o
b:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(A)
	return A
a:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 1976, 8)))
	if v(h) <= v(F) {
		d = y
		goto b
	}
	Z = Fn24062(m, l0, 4082, F, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	return Z
f:
	e = *J(p.Add(a, v(u(l0))+680))
	if v(e) <= v(c) {
		goto g
	}
	q = 17707080
	K = i(*B(p.Add(a, base.MemoryEA(m, 17707080, 0, 1))))
	if K&15 != 0 {
		goto h
	}
	r = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if L == r {
		goto i
	}
h:
	N = Fn9547(m, q, 0)
	a = m.M
i:
	T = 0
	ad = *J(p.Add(a, base.MemoryEA(m, 0, 17704328, 8)))
	D = ad + (c - e)
	*J(p.Add(a, k[10])) = D
	ae = *J(p.Add(a, base.MemoryEA(m, 0, 17707112, 8)))
	V = Fn9550(m, 17707080)
	a = m.M
	f = D
	g = ae
j:
	E = *J(p.Add(a, v(u(l0))+664))
	*J(p.Add(a, v(u(l0))+680)) = E
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 1))))
	if w != 1 {
		goto d
	}
	if v(f) <= v(g) {
		goto d
	}
	W = Fn24062(m, l0, 4081, g, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	return W
g:
	s = 17707080
	O = i(*B(p.Add(a, base.MemoryEA(m, 17707080, 0, 1))))
	if O&15 != 0 {
		goto k
	}
	t = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if P == t {
		goto l
	}
k:
	Q = Fn9547(m, s, 0)
	a = m.M
l:
	R = 0
	ab = *J(p.Add(a, base.MemoryEA(m, 0, 17704328, 8)))
	C = ab + (c - e)
	*J(p.Add(a, k[10])) = C
	ac = *J(p.Add(a, base.MemoryEA(m, 0, 17707112, 8)))
	S = Fn9550(m, 17707080)
	a = m.M
	f = C
	g = ac
	goto j
d:
	x = l0 + 696
	if w == 0 {
		d = x
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	y = x
	h = E
	z = Y
	goto a
c:
	return 0
}
func Fn24155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, e, h, r, s, t, l, w, x, y, z, n, A, C, D i
	var E, o, F, G, H, K, L, N, O, P, Q, R, c, S, T, V i
	var W, d, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, q, ah, ai, aj, ak j
	_ = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		l = f
		goto d
	}
	e = g
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h != 0 {
		e = h
		goto e
	}
	r = Fn14692(m, l0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+v(k[18])))
	l = t
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4))) = w
	x = *I(p.Add(a, v(u(l1))+124))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = x
	aa = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(l0))+1440)) = aa
	y = *I(p.Add(a, v(u(l1))+116))
	*I(p.Add(a, v(u(l0))+v(k[11]))) = y
	z = i(*B(p.Add(a, v(u(l1))+120)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6335, 1))) = b(z)
	ab = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+v(k[12]))) = ab
	ac = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l0))+v(k[13]))) = ac
	ad = *J(p.Add(a, v(u(l1))+72))
	*J(p.Add(a, v(u(l0))+v(k[14]))) = ad
	ae = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, v(u(l0))+v(k[15]))) = ae
	af = *J(p.Add(a, v(u(l1))+96))
	*J(p.Add(a, v(u(l0))+v(k[16]))) = af
	n = *I(p.Add(a, v(u(l0))+v(k[17])))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 1 {
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+v(k[17])))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
f:
	L = Fn24124(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = O
g:
	P = *I(p.Add(a, v(u(l0))+v(k[11])))
	if P != 0 {
		goto h
	}
	Q = 0
	*B(p.Add(a, v(u(l0))+v(k[19]))) = b(Q)
h:
	ag = *J(p.Add(a, v(u(l0))+1440))
	q = ag & 262144
	if q != 0 {
		goto i
	}
	R = *I(p.Add(a, v(u(l0))+v(k[20])))
	d = R
b:
	ah = *J(p.Add(a, v(u(l0))+v(k[21])))
	ai = *J(p.Add(a, v(u(l1))+104))
	*J(p.Add(a, v(u(l0))+v(k[21]))) = ah + ai
	aj = *J(p.Add(a, v(u(l0))+v(k[22])))
	ak = *J(p.Add(a, v(u(l1))+88))
	*J(p.Add(a, v(u(l0))+v(k[22]))) = aj + ak
	if q == 0 {
		goto c
	}
	if d != 2 {
		goto c
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if X == 1 {
		goto c
	}
	Y = *I(p.Add(a, v(u(l0))+v(k[18])))
	Fn22841(m, Y+320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	return
a:
	return
i:
	c = *I(p.Add(a, v(u(l0))+v(k[20])))
	S = *I(p.Add(a, v(u(l0))+1024))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 17905328, 1))))
	if V&1 == 0 {
		d = c
		goto b
	}
	if c == 2 {
		d = c
		goto b
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6368, 1))) = b(W)
	d = c
	goto b
}
func Fn24814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, D, d, q, E, r, b, F, G, H, K, L, N, e, O, f i
	var P, Q, R, c, s, S, g, h, t, T, U, k, l, w, V, n i
	var W, x, y, z, A, B, X, C, Y i
	var Z j
	_ = L
	o = 0
	D = m.G0
	d = D - 48
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 72
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	r = 0
	b = Fn20689(m, d, l1, E, r, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn24813(m, l0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		g = o
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(O-f) < 32 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = f + 32
	c = f
e:
	if c == 0 {
		g = o
		goto b
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = s
	*J(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, u(c))) = 10756552
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(c))+16)) = S
	g = c
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if h == t {
		goto f
	}
	T = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	k = h * 40
	l = h
g:
	w = base.I32_div_u_s(l, i(25))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+U<<2+w<<2)), 0, 4)))
	n = V + (k - w*1000)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4)))
	x = 1
	y = i(u(W) >> (uint(x) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = y
	z = l + x
	if t != z {
		k = k + 40
		l = z
		goto g
	}
f:
	A = *I(p.Add(a, u(b)))
	B = 0
	*I(p.Add(a, u(b))) = B
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	C = i(u(X) >> 1)
	*I(p.Add(a, v(u(b))+24)) = C
	*I(p.Add(a, v(u(b))+20)) = C
	if A == B {
		goto h
	}
	Fn20692(m, b, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	m.G0 = d + 48
	return g
c:
	K = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	L = Fn20728(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
a:
	return 0
d:
	P = Fn52150(m, e, 32)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto e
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
}
func Fn24815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, C, d, q, D, r, b, E, F, G, H, K, L, e, N, f i
	var O, P, Q, c, g, h, s, R, S, k, l, t, T, n, U, w i
	var x, y, z, A, V, B, W i
	var X, Y j
	_ = K
	o = 0
	C = m.G0
	d = C - 48
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 72
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	r = 0
	b = Fn20689(m, d, l1, D, r, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn24813(m, l0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		g = o
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(N-f) < 32 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = f + 32
	c = f
e:
	if c == 0 {
		g = o
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	*I(p.Add(a, u(c))) = 10756552
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*J(p.Add(a, v(u(c))+16)) = base.I64_rotl(Y, j(32))
	g = c
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if h == s {
		goto f
	}
	R = *I(p.Add(a, v(u(b))+16))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	k = h * 40
	l = h
g:
	t = base.I32_div_u_s(l, i(25))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<2+t<<2)), 0, 4)))
	n = T + (k - t*1000)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4)))
	w = 1
	x = i(u(U) >> (uint(w) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = x
	y = l + w
	if s != y {
		k = k + 40
		l = y
		goto g
	}
f:
	z = *I(p.Add(a, u(b)))
	A = 0
	*I(p.Add(a, u(b))) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	B = i(u(V) >> 1)
	*I(p.Add(a, v(u(b))+24)) = B
	*I(p.Add(a, v(u(b))+20)) = B
	if z == A {
		goto h
	}
	Fn20692(m, b, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	m.G0 = d + 48
	return g
c:
	H = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	K = Fn20728(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
a:
	return 0
d:
	O = Fn52150(m, e, 32)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto e
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, c, z, O, P, Q, g, h, e, A, l, R, C, S, D, E i
	var T, d, U, V, n, F, W, o, G, X, q, H, f, K, r, L i
	var s, Y, t, w, Z, x, y, aa, ab, ac, ad, ae, af, ag, ah i
	var ai j
	_, _, _ = aa, ad, af
	N = m.G0
	c = N - 48
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if z != 0 {
		goto d
	}
	O = 1
	*B(p.Add(a, v(u(l0))+8)) = b(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	g = 3607
	h = 0
	e = -40
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if g < l {
		goto b
	}
	if A+l <= g {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	C = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+(g-l)<<(uint(C)%32)+h<<(uint(C)%32))), 0, 4)))
	E = S
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l5
	Fn25222(m, l1, 1, 3607, E, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = Fn9626(m, c+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	F = Fn64572(m, V, 65536, n, n)
	a = m.M
	if F == n {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 2
g:
	W = *I(p.Add(a, u(d)))
	o = 0
	G = Fn64572(m, W, 2, o, o)
	a = m.M
	if G == o {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 11078
h:
	X = *I(p.Add(a, u(d)))
	q = 0
	H = Fn64572(m, X, 128, q, q)
	a = m.M
	if H == q {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 676
i:
	f = 26
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[23]))), 0, 1))))
	if K == 47 {
		goto c
	}
	if K == 92 {
		goto c
	}
	r = -1
	L = f + r
	if L != r {
		f = L
		goto j
	}
	s = r
k:
	Y = *I(p.Add(a, u(d)))
	t = 0
	w = Fn64572(m, Y, 64, t, t)
	a = m.M
	if w == t {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 25 - s
	*I(p.Add(a, u(w))) = s + 518384
l:
	Z = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, Z, 256, x, x)
	a = m.M
	if y == x {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 16
	*I(p.Add(a, u(y))) = 266837
m:
	*I(p.Add(a, u(c))) = l5
	aa = Fn9627(m, d, 11078, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto n
	}
	af = Fn9629(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	*B(p.Add(a, v(u(l0))+8)) = b(ah)
d:
	m.G0 = c + 48
	return z ^ 1
o:
	E = 433701
	goto f
b:
	D = e + 4
	if D != 0 {
		h = A + h
		e = D
		goto e
	}
	goto o
a:
	return 0
c:
	s = f
	goto k
n:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn9629(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
}
func Fn25411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, e, h, l, n, f, b, g, E, o, F, G, K, L, N, O i
	var P, q, c, Q, r, R, S, T, U, V, W, s, X, Y, Z, aa i
	var k, t, ab, ac, ad, ae, w, af, ag, x, y, ah, ai, d, z, A i
	var aj, C, ak, al, am i
	var an j
	_, _ = Z, ah
	D = m.G0
	e = D - 32
	m.G0 = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	l = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto c
	}
	f = n
	b = l2
	g = l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(u(o)>>3))), 0, 1))))
	if i(u(F)>>(uint(o&7)%32))&1 != 0 {
		d = b
		goto a
	}
	G = i(*B(p.Add(a, v(u(f))+101)))
	if G&16 == 0 {
		d = b
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 4)))
	if K != 0 {
		d = b
		goto a
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 172, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 247 {
		d = b
		goto a
	}
	if b != 0 {
		goto e
	}
	k = 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 168, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	w = *I(p.Add(a, u(g)))
	if ad != 255 {
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = af
	Fn52178(m, 1364, 0, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = k
a:
	z = g + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A != 0 {
		f = A
		b = d
		g = z
		goto d
	}
c:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	C = i(u(aj+31)>>3) & 536870908
	if C == 0 {
		goto h
	}
	ak = *I(p.Add(a, u(h)))
	base.MemoryFill(m, ak, i(0), C)
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 72, 4)))
	m.G0 = e + 32
	return base.B2i32(am == 3)
b:
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4)))
	if q != 0 {
		goto i
	}
	c = b
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	if Q == 0 {
		k = c
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 168, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 255 {
		goto k
	}
	an = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = an
	Fn52178(m, 1423, 0, e+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = c
	goto a
i:
	c = q
	goto j
k:
	W = *I(p.Add(a, u(g)))
	s = 1
	X = *I(p.Add(a, v(u(c))+12))
	Y = *I(p.Add(a, v(u(c))+16))
	Z = Fn10626(m, W, s, 1423, s, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = c
	goto a
g:
	x = 1
	y = 0
	ah = Fn10626(m, w, x, 1364, x, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	d = k
	goto a
}
func Fn25428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, f, l, t, w, x, y, z, A, C, n, D, E, F, G, H i
	var K, L, N, O, P, Q, R, d, S, T, o, q, U, V, W, r i
	var g, e, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah, c, ai i
	var aj, ak, al, am j
	_ = ae
	s = m.G0
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6244, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	m.T0[w].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+v(k[24]))) = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z == 3 {
		c = f
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+28))
	Fn25405(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+24))
	if n == 0 {
		goto d
	}
	D = Fn28138(m, n, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch D + -1 {
	case 0:
		goto e
	case 1:
		c = 0
		goto b
	default:
	}
c:
	H = *I(p.Add(a, v(u(l0))+28))
	K = Fn23998(m, l1, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(l1))+v(k[25])))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	c = base.B2i32(O == 3)
b:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1701, 1))) = b(ai)
	return c
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1701, 1))) = b(ah)
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	return 0
d:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if aj != 0 {
		goto c
	}
	F = Fn23955(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = f
		goto b
	}
	goto c
e:
	c = 1
	goto b
f:
	P = *I(p.Add(a, v(u(l0))+28))
	Q = Fn25412(m, l1, P, l0+48, l0+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		c = 1
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+28))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4)))
	if S != 0 {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if T != 2 {
		r = d
		goto h
	}
g:
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 304, 4)))
	if q == 0 {
		goto i
	}
	U = *I(p.Add(a, v(u(d))+56))
	V = *I(p.Add(a, v(u(o))+128))
	base.MemoryCopy(m, U, V, q)
i:
	W = *I(p.Add(a, v(u(l0))+28))
	r = W
h:
	g = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 168, 4)))
	if e == g {
		c = g
		goto b
	}
	ak = *J(p.Add(a, v(u(l1))+v(k[13])))
	if ak != 0 {
		h = e
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	al = m.T0[Y].(func(*base.Module, i) j)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = al
	aa = *I(p.Add(a, v(u(l0))+28))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	h = ab
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 136, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = g
	goto b
}
func Fn25668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, k, E, n, o, l, F, G, K, d, c, e, r, L, s i
	var f, q, t, w, x, y, N, z i
	var A, g j
	C = m.G0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = *I(p.Add(a, v(u(k))+4))
	o = l1 + 1
	A = base.I64_extend_i32_u(o) * 88
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto c
	}
	l = base.I32_wrap_i64(A)
d:
	if u(E-n) < u(l) {
		goto e
	}
	*I(p.Add(a, v(u(k))+4)) = n + l
	d = n
f:
	if d != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
a:
	return base.B2i32(d == 0)
e:
	F = Fn52150(m, k, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	d = F
	goto f
c:
	l = 0
	goto d
h:
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return 0
g:
	if o != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = l1
	f = d
	q = L
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 1712, 4))) = f
l:
	y = 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 4))) = N
	z = s + -1
	if z != 0 {
		s = z
		f = f + 88
		q = q + y
		goto k
	}
	goto a
j:
	c = d
m:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = -2
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = 4294967294
	*I(p.Add(a, base.MemoryEA(m, v(u(c+35)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 2))) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = 3
	r = c + 88
	if r != d+o*88 {
		c = r
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	if l1 == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, o, q, D, E, F, G, H, K, L, e, f, r, s, t, g i
	var N, O, P, h, k, c, l, w, x, d, Q, R, S, T, U, V i
	var W, X, y, Y, Z, aa, ab, ac, ad, ae, af, z, A, ag, n i
	var ah, ai, aj j
	_ = Z
	C = m.G0
	if l1 == 0 {
		goto f
	}
	o = 1
	q = 0
	D = Fn15133(m, l0, o, l1, q, -1, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		n = o
		goto a
	}
f:
	F = Fn23978(m, l0, l1, 512)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		n = 1
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1395, 1))))
	L = K & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 97, 1))) = b(L)
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if r == 3 {
		h = e
		k = e
		c = e
		l = e
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(f))+8))
	if s != t {
		goto g
	}
	g = 0
	h = g
	k = g
	c = g
	l = g
e:
	w = l2
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if d == 0 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, d, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto d
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	m.T0[V].(func(*base.Module, i))(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	w = x
	goto h
a:
	return n
c:
	return 0
g:
	*I(p.Add(a, v(u(l0))+12)) = t
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(l0))+8)) = O
	P = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = r
	h = P
	k = s
	c = f
	l = N
	goto e
d:
	z = 0
	A = base.B2i32(d != z)
	if c == z {
		n = A
		goto a
	}
	aj = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aj
	ag = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+20)) = h
	*I(p.Add(a, v(u(l0))+12)) = k
	n = A
	goto a
b:
	ae = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = C
	if c == 0 {
		goto j
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ai
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = af
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+20)) = h
	*I(p.Add(a, v(u(l0))+12)) = k
j:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
i:
	X = *I(p.Add(a, v(u(l0))+1024))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 64, 4)))
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 1))) = b(Y)
	Z = Fn25548(m, y, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+1024))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 64, 4)))
	Fn27414(m, ac, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn28184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, k, y, d, f, z, A, C, D, E, F, e, G, l i
	var h, H, n, J, K, L, N, o, O, P, Q, R, S, T, U, q i
	var V, W, X, Y, r, Z, aa, ab, ac, s, ad, t, ae, af, ag, ah i
	var ai, aj, ak, g i
	var al j
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if x == 0 {
		goto e
	}
	k = 0
	Fn52178(m, 6108, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = 1
c:
	m.G0 = c + 32
	return g
e:
	d = l0 + 128
	f = *I(p.Add(a, v(u(l0))+128))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 103, 1))))
	if z != 0 {
		e = f
		goto f
	}
	A = *I(p.Add(a, u(f)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, f, l1, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = F
f:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if G != 243 {
		goto g
	}
	l = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = 0
	h = 1
	*B(p.Add(a, v(u(c))+12)) = b(h)
	*I(p.Add(a, v(u(c))+8)) = l
	H = *I(p.Add(a, base.MemoryEA(m, 12, 15078284, 4)))
	if H&4096 != 0 {
		goto h
	}
	n = 3
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	J = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 56, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, e, l1, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		g = h
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 4)))
	m.T0[P].(func(*base.Module, i))(m, o)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		g = 0
		goto c
	}
a:
	return 0
g:
	R = *I(p.Add(a, u(e)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 84, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 84, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 2 {
		goto d
	}
	r = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 84, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 4 {
		goto d
	}
	s = 0
	Fn52178(m, 6107, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	n = h
	goto i
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 188, 4)))
	al = m.T0[af].(func(*base.Module, i) j)(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if al != 0 {
		goto j
	}
	ah = Fn28185(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 72, 4)))
	g = base.B2i32(ak == 3)
	goto c
}
func Fn28317(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, y, z, A, C, D, E, F, G, h, J, K, L, N, O, P i
	var Q, R, q, S, T, U, V, W, c, r, X, s, Y, Z, aa, ab i
	var t, ac, ad, ae, af, l, ag, ah, ai, n, e, aj, w, ak, x, al i
	var am, d, an, ao, ap, aq, ar, as, at, o, g i
	_, _ = C, L
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	z = *I(p.Add(a, v(u(f))+20))
	*I(p.Add(a, v(u(f))+36)) = y | z
	A = *I(p.Add(a, v(u(f))+16))
	if A == 0 {
		goto f
	}
	C = Fn14683(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 1))))
	if E&1 != 0 {
		goto e
	}
	Fn28309(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
e:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6588, 1))))
	if O&2 != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+v(k[27])))
	if P == 0 {
		goto d
	}
	Q = i(*B(p.Add(a, v(u(l0))+v(k[28]))))
	if Q&1 != 0 {
		goto d
	}
	R = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	S = *I(p.Add(a, v(u(l0))+v(k[18])))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 1))))
	if T&1 == R {
		goto g
	}
	Fn28456(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn44974(m, q, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	c = *I(p.Add(a, v(u(l0))+1184))
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+v(k[26])))
	if r == 64 {
		goto h
	}
	if r != 2 {
		goto a
	}
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 14236, 4)))
	if X == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+1508))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+v(k[29])))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 2 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+v(k[29])))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 141, 1))))
	if ag != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14240, 1))))
	if ah != 0 {
		goto a
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6924, 1))))
	if ai != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+1024))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 17905328, 4)))
	if aj&524288 == 0 {
		goto i
	}
	if 52 <= u(e) {
		d = 1
		goto c
	}
	d = base.I32_wrap_i64(j(base.Ui64(j(2216065685782527)) >> (uint(base.I64_extend_i32_u(e)) % 64)))
c:
	if d&1 == 0 {
		goto a
	}
	an = i(*B(p.Add(a, v(u(l0))+v(k[30]))))
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-12)), 0, 4)))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+ap)), 140, 2))))
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+1184))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 14236, 4)))
	at = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 141, 1))) = b(at)
a:
	o = *I(p.Add(a, v(u(l0))+v(k[18])))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = g
	*I(p.Add(a, v(u(o))+12)) = g
	*B(p.Add(a, v(u(o))+8)) = b(g)
	return g
f:
	G = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if h == G {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, h, l0, 0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto e
	}
b:
	return 0
g:
	Fn44975(m, q, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto d
i:
	if e == 9 {
		goto j
	}
	if e != 1 {
		d = 0
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 156, 1))))
	if ak&1 != 0 {
		goto k
	}
	x = 1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 169, 1))))
	if al != x {
		d = x
		goto c
	}
k:
	d = 0
	goto c
j:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1026, 1))))
	d = am ^ 1
	goto c
}
func Fn28523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, w, k, x, l, y, z, n, A, C, c, D, d, E i
	var F, G, H, K, L, N, O, o, f, g, P, Q, q, R, r, T i
	var V, e, W, X, Y, Z, aa, ab, ac, ad, ae, h, af, ag i
	var ah, ai j
	_, _, _, _, _ = t, z, ac, af, ag
	s = m.G0
	b = s - 32
	m.G0 = b
	t = Fn28510(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 202
	*I(p.Add(a, v(u(b))+24)) = 515514
	*I(p.Add(a, v(u(b))+20)) = 18365852
	k = 18365852
	x = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if x&15 != 0 {
		goto g
	}
	l = 0
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if y == l {
		goto h
	}
g:
	z = Fn9547(m, k, 0)
	a = m.M
h:
	n = 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = Fn9782(m, b+n, l1+4, A+C+n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = Fn28511(m, 18365904, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	if d != 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
a:
	ag = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 32
	return
b:
	return
e:
	ae = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = ae
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	if h == 0 {
		goto a
	}
	af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(1))))
	goto a
f:
	if Z != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	goto a
c:
	ab = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn12971(m, b+20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
i:
	F = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = o + 40
	g = 0
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P != Q {
		e = g
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if q != R {
		e = g
		goto d
	}
	r = *I(p.Add(a, v(u(l1))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if r != T {
		e = g
		goto d
	}
	V = Fn9463(m, l1+12, o+52, r+q)
	a = m.M
	e = base.B2i32(V == 0)
d:
	if e == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 1))))
	if X != 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l2))+8))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, l2, d+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn28610(m *base.Module, l0 int32) {
	a := m.M
	var w, J, K, L, f, N, x, O, y, P, z, Q, R, l, A, b i
	var d, g, n, o, e, S, T, U, V, W, X, Y, Z, q, r, s i
	var C, aa, c, D, E, F, ab, t, G, j i
	_, _, _, _ = O, P, V, W
	w = m.G4
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if K == 0 {
		goto d
	}
	L = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	if f == 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6321, 1))))
	if N != 1 {
		goto a
	}
	x = f + 3128
	O = Fn9546(m, x)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(f))+v(k[31]))) = y
	*I(p.Add(a, v(u(f))+v(k[32]))) = y
	P = Fn9550(m, x)
	a = m.M
a:
	z = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	m.T0[Q].(func(*base.Module, i))(m, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	l = 0
	*I(p.Add(a, u(l0))) = l
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4)))
	if A == l {
		C = l
		goto e
	}
	b = A
	d = 0
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		o = g
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = g
	o = b
g:
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
h:
	*I(p.Add(a, v(u(l0))+880)) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if S == 1 {
		goto i
	}
	*I(p.Add(a, v(u(e))+96)) = 2013
	T = 0
	*I(p.Add(a, v(u(e))+16)) = T
	U = *I(p.Add(a, base.MemoryEA(m, 0, 14841876, 4)))
	V = Fn9465(m, e+112, U)
	a = m.M
	W = 0
	X = i(*H(p.Add(a, k[33])))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+628)), 0, 2))) = h(X)
	Y = *I(p.Add(a, k[34]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 624, 4))) = Y
	Z = *I(p.Add(a, v(u(l0))+880))
	r = d
	s = Z
j:
	if s != 0 {
		b = s
		d = r
		goto f
	}
	C = r
e:
	*I(p.Add(a, v(u(l0))+880)) = C
d:
	Fn28731(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	if c == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D == 0 {
		goto c
	}
	E = 0
	*I(p.Add(a, u(c))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E
	F = 18399584
	*I(p.Add(a, v(u(c))+8)) = F
	*I(p.Add(a, v(u(c))+4)) = F
	ab = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = ab
	t = D
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if G != 0 {
		t = G
		goto k
	}
c:
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = j
	*I(p.Add(a, v(u(l0))+704)) = j
	*I(p.Add(a, v(u(l0))+648)) = j
	*I(p.Add(a, v(u(l0))+636)) = j
	*I(p.Add(a, u(w))) = J
	return
b:
	return
i:
	if d == 0 {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = b
m:
	*I(p.Add(a, u(b))) = q
	*I(p.Add(a, u(d))) = b
n:
	*I(p.Add(a, v(u(b))+4)) = d
	r = b
	s = o
	goto j
l:
	*I(p.Add(a, u(b))) = 0
	goto n
}
func Fn29532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, o, q, c, r, s, R, t, S, w, T, U, V, W, f i
	var x, X, Y, Z, aa, g, y, z, e, ab, A, C, E, F, ac, ad i
	var ae, af, ag, h, ah, ai, aj, ak, al, k i
	var am, an, ao, ap, aq, ar, as, at j
	var G, au, H, K, av, L, aw, ax, N, O, ay, P, az, Q d
	_ = ab
	l = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	n = l3 + l<<4
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, u(l2))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = an
	o = 72
	q = 56
	c = l3 + l*q
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = at
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	s = Fn29563(m, l0)
	a = m.M
	R = base.B2i32(s == 2)
	t = Fn29563(m, l1)
	a = m.M
	S = base.B2i32(t == 2)
	if s == 2 {
		f = 0
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		V = Fn29554(m, l5)
		a = m.M
		W = Fn29558(m, T, U, V)
		a = m.M
		f = W
	}
	if t == 2 {
		g = 0
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
		X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		Z = Fn29557(m, l5)
		a = m.M
		aa = Fn29558(m, X, Y, Z)
		a = m.M
		g = aa
	}
	y = 1
	if r == y {
		z = f
	} else {
		z = g
	}
	e = z * r
	ab = base.B2i32(e == 1)
	if e == 1 {
		A = 2
	} else {
		A = y
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = C
	if e == 1 {
		E = 1
	} else {
		E = 2
	}
	if e != 0 {
		F = E
	} else {
		F = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = F
	if R|base.B2i32(f != 0) != 0 {
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = ag
	} else {
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if ac != 0 {
		} else {
			ad = *I(p.Add(a, v(u(l0))+12))
			Fn29650(m, l0, ad, l0+16)
			a = m.M
			ae = 1
			*B(p.Add(a, v(u(l0))+32)) = b(ae)
		}
		af = *I(p.Add(a, v(u(l0))+16))
		h = af
	}
	G = *D(p.Add(a, u(l2)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	H = base.F64_sub(G, au)
	K = *D(p.Add(a, v(u(l2))+8))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	L = base.F64_sub(K, av)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(H, H), base.F64_mul(L, L))
	if S|base.B2i32(g != 0) != 0 {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = al
		N = G
		O = K
	} else {
		ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ah != 0 {
		} else {
			ai = *I(p.Add(a, v(u(l1))+12))
			Fn29650(m, l1, ai, l1+16)
			a = m.M
			aj = 1
			*B(p.Add(a, v(u(l1))+32)) = b(aj)
		}
		ak = *I(p.Add(a, v(u(l1))+16))
		aw = *D(p.Add(a, v(u(l2))+8))
		ax = *D(p.Add(a, u(l2)))
		k = ak
		N = ax
		O = aw
	}
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	P = base.F64_sub(N, ay)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	Q = base.F64_sub(O, az)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	return
}
func Fn29542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l j
	var c, e, ac, ad, ae, af, n, o, q, r, s, t, w, k, x, ag i
	var f, ah, ai, y, z, aj, g, ak, al, A, C, E, F, G, H, K i
	var L, N, O, P, Q, R, S, T, U, V, W, X, h, am, an, Y i
	var Z, aa, ab i
	var ao, ap, aq, ar d
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	e = *I(p.Add(a, v(u(l3))+188))
	ac = *I(p.Add(a, v(u(l3))+164))
	ad = *I(p.Add(a, v(u(l3))+168))
	if ac|ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l3)))
	if ae != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	af = i(*B(p.Add(a, v(u(l3))+153)))
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch e + 1 {
	case 0:
		goto d
	default:
	case 2:
		o = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	n = 1
g:
	o = n
e:
	q = o
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = q
	switch c + 1 {
	case 0:
		goto i
	default:
	case 2:
		s = 3
		goto j
	}
	if l5 != 0 {
		goto k
	}
	r = 1
l:
	s = r
j:
	t = s
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = t
	w = 8
	k = l3 + w
	x = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, u(f))) = ap
	ah = Fn29370(m, f+w, f)
	a = m.M
	if ah == x {
		y = x
		goto n
	}
	ai = Fn29649(m, l1, k)
	a = m.M
	y = ai
n:
	m.G0 = f + 16
	*B(p.Add(a, v(u(l0))+8)) = b(y)
	z = 0
	aj = m.G0
	g = aj - 16
	m.G0 = g
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aq
	ar = *D(p.Add(a, u(k)))
	*D(p.Add(a, u(g))) = ar
	ak = Fn29370(m, g+8, g)
	a = m.M
	if ak == z {
		A = z
		goto o
	}
	al = Fn29649(m, l2, k)
	a = m.M
	A = al
o:
	m.G0 = g + 16
	C = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(c != C))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(e != C))
	*B(p.Add(a, v(u(l0))+10)) = b(A)
	return l0
a:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == X))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(e == X))
	h = 1
	am = base.B2i32(c == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(am)
	an = base.B2i32(e == h)
	*B(p.Add(a, v(u(l0))+9)) = b(an)
	if c == h {
		goto p
	}
	Y = h
q:
	if l5 != 0 {
		goto r
	}
	Z = 1
s:
	*I(p.Add(a, v(u(l0))+4)) = Z
	if e == h {
		goto t
	}
	aa = 1
u:
	if l4 != 0 {
		goto v
	}
	ab = 1
w:
	*I(p.Add(a, u(l0))) = ab
	return l0
b:
	switch e + 1 {
	case 0:
		goto x
	default:
	case 2:
		Q = 3
		goto y
	}
	if l4 != 0 {
		goto z
	}
	P = 1
A:
	Q = P
y:
	R = Q
B:
	*I(p.Add(a, u(l0))) = R
	switch c + 1 {
	case 0:
		goto C
	default:
	case 2:
		T = 3
		goto D
	}
	if l5 != 0 {
		goto E
	}
	S = 1
F:
	T = S
D:
	U = T
G:
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == V))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(e == V))
	*I(p.Add(a, v(u(l0))+4)) = U
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(c == W))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(e == W))
	return l0
c:
	switch c + 1 {
	case 0:
		goto H
	default:
	case 2:
		F = 3
		goto I
	}
	if l5 != 0 {
		goto J
	}
	E = 1
K:
	F = E
I:
	G = F
L:
	*I(p.Add(a, v(u(l0))+4)) = G
	switch e + 1 {
	case 0:
		goto M
	default:
	case 2:
		K = 3
		goto N
	}
	if l4 != 0 {
		goto O
	}
	H = 1
P:
	K = H
N:
	L = K
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = L
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(e != N))
	O = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(e != O))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(c != O))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c != N))
	return l0
d:
	q = 1
	goto h
f:
	n = 3
	goto g
i:
	t = 1
	goto m
k:
	r = 3
	goto l
H:
	G = 1
	goto L
J:
	E = 3
	goto K
M:
	L = 1
	goto Q
O:
	H = 3
	goto P
x:
	R = 1
	goto B
z:
	P = 3
	goto A
C:
	U = 1
	goto G
E:
	S = 3
	goto F
p:
	Y = 3
	goto q
r:
	Z = Y
	goto s
t:
	aa = 3
	goto u
v:
	ab = aa
	goto w
}
func Fn29817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, o, R, b, S, T, q, U, c, V, W, k, r, l, s, t i
	var w, X, e, Y, Z, x, y, z, A, B, h, C, E, F, G, H i
	var aa, f, ab, ac, I, K, L, N, g, n, O, P i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as d
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM j
	Q = m.G0
	o = Q - 112
	m.G0 = o
	R = m.G0
	b = R - 16
	m.G0 = b
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ad
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(b))) = ae
	S = Fn29370(m, b+8, b)
	a = m.M
	if S == 0 {
		af = *D(p.Add(a, v(u(b))+8))
		ag = *D(p.Add(a, u(b)))
		q = base.F64_lt(af, ag)
	} else {
		T = Fn29595(m, l1, l0)
		a = m.M
		q = T
	}
	m.G0 = b + 16
	U = m.G0
	c = U - 16
	m.G0 = c
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ah
	ai = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(c))) = ai
	V = Fn29370(m, c+8, c)
	a = m.M
	if V == 0 {
		aj = *D(p.Add(a, v(u(c))+8))
		ak = *D(p.Add(a, u(c)))
		k = base.F64_lt(aj, ak)
	} else {
		W = Fn29595(m, l2, l1)
		a = m.M
		k = W
	}
	m.G0 = c + 16
	if q != 0 {
		h = l0 + 8
		if k == 0 {
			aF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			aG = *J(p.Add(a, v(u(l1))+8))
			*J(p.Add(a, u(h))) = aG
			n = 16
			F = l0 + n
			aH = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			G = l1 + n
			aI = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
			*J(p.Add(a, u(F))) = aI
			*J(p.Add(a, v(u(l1))+8)) = aF
			*J(p.Add(a, u(G))) = aH
			H = 1
			aa = m.G0
			f = aa - n
			m.G0 = f
			ap = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ap
			aq = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, u(f))) = aq
			ab = Fn29370(m, f+8, f)
			a = m.M
			if ab == 0 {
				ar = *D(p.Add(a, v(u(f))+8))
				as = *D(p.Add(a, u(f)))
				I = base.F64_lt(ar, as)
			} else {
				ac = Fn29595(m, l2, l1)
				a = m.M
				I = ac
			}
			m.G0 = f + 16
			if I == 0 {
				g = H
			} else {
				K = l1 + 8
				aJ = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
				aK = *J(p.Add(a, v(u(l2))+8))
				*J(p.Add(a, u(K))) = aK
				P = 16
				L = l1 + P
				aL = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
				N = l2 + P
				aM = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
				*J(p.Add(a, u(L))) = aM
				*J(p.Add(a, v(u(l2))+8)) = aJ
				*J(p.Add(a, u(N))) = aL
				g = H
			}
		} else {
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			aC = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, u(h))) = aC
			O = 16
			C = l0 + O
			aD = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			E = l2 + O
			aE = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
			*J(p.Add(a, u(C))) = aE
			*J(p.Add(a, v(u(l2))+8)) = aB
			*J(p.Add(a, u(E))) = aD
			g = 1
		}
	} else {
		r = 0
		if k == r {
			g = r
		} else {
			at = *J(p.Add(a, v(u(l1))+8))
			au = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, v(u(l1))+8)) = au
			l = 16
			s = l1 + l
			av = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			t = l2 + l
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			*J(p.Add(a, u(s))) = aw
			*J(p.Add(a, v(u(l2))+8)) = at
			*J(p.Add(a, u(t))) = av
			w = 1
			X = m.G0
			e = X - l
			m.G0 = e
			al = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = al
			am = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, u(e))) = am
			Y = Fn29370(m, e+8, e)
			a = m.M
			if Y == 0 {
				an = *D(p.Add(a, v(u(e))+8))
				ao = *D(p.Add(a, u(e)))
				x = base.F64_lt(an, ao)
			} else {
				Z = Fn29595(m, l1, l0)
				a = m.M
				x = Z
			}
			m.G0 = e + 16
			if x == 0 {
				g = w
			} else {
				ax = *J(p.Add(a, v(u(l0))+8))
				y = l1 + 8
				ay = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = ay
				z = 16
				A = l0 + z
				az = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				B = l1 + z
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				*J(p.Add(a, u(A))) = aA
				*J(p.Add(a, u(y))) = ax
				*J(p.Add(a, u(B))) = az
				g = w
			}
		}
	}
	m.G0 = o + 112
	return g
}
func Fn30015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, o, q, c, r, s, R, t, S, w, T, U, V, W, f i
	var x, X, Y, Z, aa, g, y, z, e, ab, A, C, E, F, ac, ad i
	var ae, af, ag, h, ah, ai, aj, ak, al, k i
	var am, an, ao, ap, aq, ar, as, at j
	var G, au, H, K, av, L, aw, ax, N, O, ay, P, az, Q d
	_ = ab
	l = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	n = l3 + l<<4
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, u(l2))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = an
	o = 72
	q = 56
	c = l3 + l*q
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = at
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	s = Fn30044(m, l0)
	a = m.M
	R = base.B2i32(s == 2)
	t = Fn30044(m, l1)
	a = m.M
	S = base.B2i32(t == 2)
	if s == 2 {
		f = 0
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		V = Fn30035(m, l5)
		a = m.M
		W = Fn30039(m, l5, T, U, V)
		a = m.M
		f = W
	}
	if t == 2 {
		g = 0
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
		X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		Z = Fn30038(m, l5)
		a = m.M
		aa = Fn30039(m, l5, X, Y, Z)
		a = m.M
		g = aa
	}
	y = 1
	if r == y {
		z = f
	} else {
		z = g
	}
	e = z * r
	ab = base.B2i32(e == 1)
	if e == 1 {
		A = 2
	} else {
		A = y
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = C
	if e == 1 {
		E = 1
	} else {
		E = 2
	}
	if e != 0 {
		F = E
	} else {
		F = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = F
	if R|base.B2i32(f != 0) != 0 {
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = ag
	} else {
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if ac != 0 {
		} else {
			ad = *I(p.Add(a, v(u(l0))+12))
			Fn30111(m, l0, ad, l0+16)
			a = m.M
			ae = 1
			*B(p.Add(a, v(u(l0))+32)) = b(ae)
		}
		af = *I(p.Add(a, v(u(l0))+16))
		h = af
	}
	G = *D(p.Add(a, u(l2)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	H = base.F64_sub(G, au)
	K = *D(p.Add(a, v(u(l2))+8))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	L = base.F64_sub(K, av)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(H, H), base.F64_mul(L, L))
	if S|base.B2i32(g != 0) != 0 {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = al
		N = G
		O = K
	} else {
		ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ah != 0 {
		} else {
			ai = *I(p.Add(a, v(u(l1))+12))
			Fn30111(m, l1, ai, l1+16)
			a = m.M
			aj = 1
			*B(p.Add(a, v(u(l1))+32)) = b(aj)
		}
		ak = *I(p.Add(a, v(u(l1))+16))
		aw = *D(p.Add(a, v(u(l2))+8))
		ax = *D(p.Add(a, u(l2)))
		k = ak
		N = ax
		O = aw
	}
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	P = base.F64_sub(N, ay)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	Q = base.F64_sub(O, az)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	return
}
func Fn30023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h j
	var c, d, Z, aa, ab, ac, k, l, n, o, q, r, s, ad, t, e i
	var w, ae, af, x, f, y, ag, z, A, C, D, E, F, G, H, K i
	var L, N, O, P, Q, R, S, T, U, g, ah, ai, V, W, X, Y i
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	d = *I(p.Add(a, v(u(l3))+188))
	Z = *I(p.Add(a, v(u(l3))+164))
	aa = *I(p.Add(a, v(u(l3))+168))
	if Z|aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l3)))
	if ab != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	ac = i(*B(p.Add(a, v(u(l3))+153)))
	if ac != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch d + 1 {
	case 0:
		goto d
	default:
	case 2:
		l = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	k = 1
g:
	l = k
e:
	n = l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	switch c + 1 {
	case 0:
		goto i
	default:
	case 2:
		q = 3
		goto j
	}
	if l5 != 0 {
		goto k
	}
	o = 1
l:
	q = o
j:
	r = q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	s = l3 + 8
	ad = m.G0
	t = 32
	e = ad - t
	m.G0 = e
	w = e + 16
	Fn29839(m, l1, w)
	a = m.M
	Fn29877(m, s, e)
	a = m.M
	ae = Fn29840(m, w, e)
	a = m.M
	m.G0 = e + t
	*B(p.Add(a, v(u(l0))+8)) = b(ae)
	af = m.G0
	x = 32
	f = af - x
	m.G0 = f
	y = f + 16
	Fn29839(m, l2, y)
	a = m.M
	Fn29877(m, s, f)
	a = m.M
	ag = Fn29840(m, y, f)
	a = m.M
	m.G0 = f + x
	z = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(c != z))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(d != z))
	*B(p.Add(a, v(u(l0))+10)) = b(ag)
	return l0
a:
	U = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == U))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d == U))
	g = 1
	ah = base.B2i32(c == g)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(ah)
	ai = base.B2i32(d == g)
	*B(p.Add(a, v(u(l0))+9)) = b(ai)
	if c == g {
		goto n
	}
	V = g
o:
	if l5 != 0 {
		goto p
	}
	W = 1
q:
	*I(p.Add(a, v(u(l0))+4)) = W
	if d == g {
		goto r
	}
	X = 1
s:
	if l4 != 0 {
		goto t
	}
	Y = 1
u:
	*I(p.Add(a, u(l0))) = Y
	return l0
b:
	switch d + 1 {
	case 0:
		goto v
	default:
	case 2:
		N = 3
		goto w
	}
	if l4 != 0 {
		goto x
	}
	L = 1
y:
	N = L
w:
	O = N
z:
	*I(p.Add(a, u(l0))) = O
	switch c + 1 {
	case 0:
		goto A
	default:
	case 2:
		Q = 3
		goto B
	}
	if l5 != 0 {
		goto C
	}
	P = 1
D:
	Q = P
B:
	R = Q
E:
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == S))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d == S))
	*I(p.Add(a, v(u(l0))+4)) = R
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(c == T))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(d == T))
	return l0
c:
	switch c + 1 {
	case 0:
		goto F
	default:
	case 2:
		C = 3
		goto G
	}
	if l5 != 0 {
		goto H
	}
	A = 1
I:
	C = A
G:
	D = C
J:
	*I(p.Add(a, v(u(l0))+4)) = D
	switch d + 1 {
	case 0:
		goto K
	default:
	case 2:
		F = 3
		goto L
	}
	if l4 != 0 {
		goto M
	}
	E = 1
N:
	F = E
L:
	G = F
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = G
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(d != H))
	K = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(d != K))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(c != K))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c != H))
	return l0
d:
	n = 1
	goto h
f:
	k = 3
	goto g
i:
	r = 1
	goto m
k:
	o = 3
	goto l
F:
	D = 1
	goto J
H:
	A = 3
	goto I
K:
	G = 1
	goto O
M:
	E = 3
	goto N
v:
	O = 1
	goto z
x:
	L = 3
	goto y
A:
	R = 1
	goto E
C:
	P = 3
	goto D
n:
	V = 3
	goto o
p:
	W = V
	goto q
r:
	X = 3
	goto s
t:
	Y = X
	goto u
}
func Fn30071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aF, ag, y, aG, z, U, aH, aI, A, V, aJ, o, C, ah, aK, E i
	var W, aL, aM, F, X, aN, ai, Y, aj, ak, aO, al, Z, aP, am, aQ i
	var an, aa, ao, aR, G i
	var aS, aT, q, aU, ap, aq, w, aV, L, N, aW, aX, aY, aZ, r, a0 d
	var a1, a2, a3, H, l, n, f, ab, g, ar, as, a4, a5, at, au, ac d
	var c, a6, O, P, a7, a8, a9, ba, s, bb, Q, R, bc, bd, be, bf d
	var t, S, bg, bh, ad, bi, av, bj, bk, bl, bm, bn, h, k, aw, e d
	var ax, x, ay, az, K, aA, ae, aB, aC, T d
	var aD, aE, af j
	aF = m.G0
	ag = 16
	y = aF - ag
	m.G0 = y
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = aT
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = q
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ap = base.F64_sub(d(1), aU)
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ap
	aq = *D(p.Add(a, u(l4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = base.F64_mul(aq, base.F64_sub(d(2), aq))
	w = *D(p.Add(a, u(l2)))
	aG = m.G0
	z = aG - ag
	m.G0 = z
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto l
	}
	if u(U) < 1045430272 {
		r = q
		goto a
	}
	aV = Fn11985(m, q, d(0), 0)
	a = m.M
	r = aV
a:
	m.G0 = z + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = r
	aI = m.G0
	A = aI - 16
	m.G0 = A
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto m
	}
	if u(V) < 1044381696 {
		H = w
		goto e
	}
	a0 = Fn11988(m, w, d(0), 0)
	a = m.M
	H = a0
e:
	m.G0 = A + 16
	*D(p.Add(a, v(u(l0))+40)) = H
	l = base.F64_mul(ap, H)
	*D(p.Add(a, v(u(l0))+48)) = l
	aD = base.I64_reinterpret_f64(l)
	o = base.I32_wrap_i64(j(v(aD)>>32)) & 2147483647
	if u(o) < 1141899264 {
		goto n
	}
	if base.F64_ne(l, l) != 0 {
		ac = l
		goto f
	}
	c = base.F64_copysign(d(1.5707963267948966), l)
h:
	*D(p.Add(a, v(u(l0))+56)) = c
	aK = m.G0
	E = aK - 16
	m.G0 = E
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto o
	}
	if u(W) < 1045430272 {
		s = c
		goto b
	}
	a6 = Fn11985(m, c, d(0), 0)
	a = m.M
	s = a6
b:
	m.G0 = E + 16
	*D(p.Add(a, v(u(l0))+64)) = s
	aM = m.G0
	F = aM - 16
	m.G0 = F
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto p
	}
	if u(X) < 1044816030 {
		t = d(1)
		goto c
	}
	bb = Fn11982(m, c, d(0))
	a = m.M
	t = bb
c:
	m.G0 = F + 16
	*D(p.Add(a, v(u(l0))+72)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = 0
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	if base.F64_gt(S, d(1.5707963267948966)) == 0 {
		goto i
	}
	if base.F64_lt(S, d(3.141592653589793)) == 0 {
		goto i
	}
	Y = -1
j:
	bg = *D(p.Add(a, v(u(l0))+72))
	bh = *D(p.Add(a, v(u(l0))+80))
	ad = base.F64_mul(base.F64_mul(bg, base.F64_convert_i32_s(Y)), bh)
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = ad
	bi = *D(p.Add(a, v(u(l0))+16))
	if base.F64_ge(bi, d(0)) != 0 {
		goto q
	}
	aj = -1
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = aj
	av = base.F64_mul(ad, ad)
	*D(p.Add(a, v(u(l0))+96)) = av
	*D(p.Add(a, v(u(l0))+104)) = base.F64_sqrt(base.F64_sub(d(1), av))
	ak = l0 + 104
	aO = m.G0
	al = 16
	Z = aO - al
	m.G0 = Z
	aP = Fn29441(m, ak, y+8, Z+15)
	a = m.M
	m.G0 = Z + al
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))) = b(aP)
	am = l0 + 88
	aQ = m.G0
	an = 16
	aa = aQ - an
	m.G0 = aa
	ao = Fn29441(m, am, y+8, aa+15)
	a = m.M
	m.G0 = aa + an
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = aE
	*B(p.Add(a, v(u(l0))+117)) = b(ao)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = aE
	if ao != 0 {
		goto s
	}
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = base.F64_div(bj, bk)
s:
	aR = i(*B(p.Add(a, v(u(l0))+116)))
	if aR != 0 {
		goto t
	}
	bl = *D(p.Add(a, v(u(l0))+48))
	bm = *D(p.Add(a, v(u(l0))+88))
	bn = *D(p.Add(a, v(u(l0))+104))
	h = base.F64_div(base.F64_mul(bl, bm), bn)
	af = base.I64_reinterpret_f64(h)
	G = base.I32_wrap_i64(j(v(af)>>32)) & 2147483647
	if u(G) < 1072693248 {
		goto u
	}
	if G+-1072693248|base.I32_wrap_i64(af) != 0 {
		goto v
	}
	T = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = T
t:
	m.G0 = y + 16
	return l0
l:
	if !(u(U) < 2146435072) {
		r = base.F64_sub(q, q)
		goto a
	}
	aH = Fn11984(m, q, z)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	N = *D(p.Add(a, u(z)))
	switch aH & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aW = Fn11985(m, N, L, 1)
	a = m.M
	r = aW
	goto a
y:
	aZ = Fn11982(m, N, L)
	a = m.M
	r = base.F64_neg(aZ)
	goto a
x:
	aY = Fn11985(m, N, L, 1)
	a = m.M
	r = base.F64_neg(aY)
	goto a
w:
	aX = Fn11982(m, N, L)
	a = m.M
	r = aX
	goto a
m:
	if !(u(V) < 2146435072) {
		H = base.F64_sub(w, w)
		goto e
	}
	aJ = Fn11984(m, w, A)
	a = m.M
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	a3 = Fn11988(m, a1, a2, aJ&1)
	a = m.M
	H = a3
	goto e
f:
	c = ac
	goto h
n:
	if 1071382527 < u(o) {
		goto z
	}
	if 1044381696 <= u(o) {
		f = l
		C = -1
		goto d
	}
	ac = l
	goto f
d:
	ab = base.F64_mul(f, f)
	g = base.F64_mul(ab, ab)
	ar = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	as = base.F64_mul(ab, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(o) {
		goto A
	}
	c = base.F64_sub(f, base.F64_mul(f, base.F64_add(ar, as)))
	goto h
z:
	n = base.F64_abs(l)
	if 1072889855 < u(o) {
		goto B
	}
	if 1072037887 < u(o) {
		goto C
	}
	f = base.F64_div(base.F64_add(base.F64_add(n, n), d(-1)), base.F64_add(n, d(2)))
	C = 0
	goto d
B:
	if 1073971199 < u(o) {
		goto D
	}
	f = base.F64_div(base.F64_add(n, d(-1.5)), base.F64_add(base.F64_mul(n, d(1.5)), d(1)))
	C = 2
	goto d
C:
	f = base.F64_div(base.F64_add(n, d(-1)), base.F64_add(n, d(1)))
	C = 1
	goto d
D:
	f = base.F64_div(d(-1), n)
	C = 3
	goto d
A:
	ah = C << 3
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 9826080, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 9826112, 8)))
	at = base.F64_sub(a4, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(ar, as)), a5), f))
	if aD < 0 {
		goto E
	}
	au = at
F:
	ac = au
	goto f
E:
	au = base.F64_neg(at)
	goto F
o:
	if !(u(W) < 2146435072) {
		s = base.F64_sub(c, c)
		goto b
	}
	aL = Fn11984(m, c, E)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	P = *D(p.Add(a, u(E)))
	switch aL & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	a7 = Fn11985(m, P, O, 1)
	a = m.M
	s = a7
	goto b
I:
	ba = Fn11982(m, P, O)
	a = m.M
	s = base.F64_neg(ba)
	goto b
H:
	a9 = Fn11985(m, P, O, 1)
	a = m.M
	s = base.F64_neg(a9)
	goto b
G:
	a8 = Fn11982(m, P, O)
	a = m.M
	s = a8
	goto b
p:
	if !(u(X) < 2146435072) {
		t = base.F64_sub(c, c)
		goto c
	}
	aN = Fn11984(m, c, F)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	R = *D(p.Add(a, u(F)))
	switch aN & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bc = Fn11982(m, R, Q)
	a = m.M
	t = bc
	goto c
L:
	bf = Fn11985(m, R, Q, 1)
	a = m.M
	t = bf
	goto c
K:
	be = Fn11982(m, R, Q)
	a = m.M
	t = base.F64_neg(be)
	goto c
J:
	bd = Fn11985(m, R, Q, 1)
	a = m.M
	t = base.F64_neg(bd)
	goto c
i:
	if base.F64_gt(S, d(-1.5707963267948966)) == 0 {
		Y = 1
		goto j
	}
	if base.F64_lt(S, d(0)) != 0 {
		goto M
	}
	ai = 1
N:
	Y = ai
	goto j
M:
	ai = -1
	goto N
q:
	aj = 1
	goto r
u:
	if 1071644671 < u(G) {
		goto O
	}
	if u(G+-1048576) < 1044381696 {
		aC = h
		goto k
	}
	k = base.F64_mul(h, h)
	T = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto g
v:
	T = base.F64_div(d(0), base.F64_sub(h, h))
	goto g
k:
	T = aC
	goto g
O:
	aw = d(1)
	e = base.F64_mul(base.F64_sub(aw, base.F64_abs(h)), d(0.5))
	ax = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aw))
	x = base.F64_sqrt(e)
	if u(G) < 1072640819 {
		goto P
	}
	ay = base.F64_add(base.F64_mul(x, ax), x)
	ae = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ay, ay), d(-6.123233995736766e-17)))
Q:
	if af < 0 {
		goto R
	}
	aB = ae
S:
	aC = aB
	goto k
P:
	az = d(0.7853981633974483)
	K = base.F64_reinterpret_i64(base.I64_reinterpret_f64(x) & -4294967296)
	aA = base.F64_div(base.F64_sub(e, base.F64_mul(K, K)), base.F64_add(x, K))
	ae = base.F64_add(base.F64_sub(base.F64_sub(az, base.F64_add(K, K)), base.F64_sub(base.F64_mul(base.F64_add(x, x), ax), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aA, aA)))), az)
	goto Q
R:
	aB = base.F64_neg(ae)
	goto S
}
func Fn30396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, d, G, H, e, I, f, g, h, k, l, K, L, n, o, q i
	var r, c, s, t, w, x, y, N, O, z, A, B, b, C, D, E i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae j
	var af, ag, ah, ai j
	F = m.G0
	d = F - 112
	m.G0 = d
	G = Fn30381(m, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = Fn30381(m, l2, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	f = 0
	if e == f {
		b = f
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = Q
	g = 16
	h = l1 + g
	R = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l2 + g
	S = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = S
	*J(p.Add(a, v(u(l2))+8)) = P
	*J(p.Add(a, u(k))) = R
	l = 1
	K = Fn30381(m, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = l
		goto a
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	n = l1 + 8
	U = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = U
	o = 16
	q = l0 + o
	V = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = l1 + o
	W = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(q))) = W
	*J(p.Add(a, u(n))) = T
	*J(p.Add(a, u(r))) = V
	b = l
a:
	m.G0 = d + 112
	return b
b:
	return 0
c:
	c = l0 + 8
	if e != 0 {
		X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*J(p.Add(a, u(c))) = Y
		D = 16
		s = l0 + D
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		t = l2 + D
		aa = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		*J(p.Add(a, u(s))) = aa
		*J(p.Add(a, v(u(l2))+8)) = X
		*J(p.Add(a, u(t))) = Z
		b = 1
		goto a
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(c))) = ac
	C = 16
	w = l0 + C
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	x = l1 + C
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = ae
	*J(p.Add(a, v(u(l1))+8)) = ab
	*J(p.Add(a, u(x))) = ad
	y = 1
	N = Fn30381(m, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		b = y
		goto a
	}
	z = l1 + 8
	af = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(z))) = ag
	E = 16
	A = l1 + E
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	B = l2 + E
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = ai
	*J(p.Add(a, v(u(l2))+8)) = af
	*J(p.Add(a, u(B))) = ah
	b = y
	goto a
}
func Fn30558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, A, c, o, e, C, q, r, s, D, E, F, G, H, K, L i
	var N, t, f, O, w, g, P, x, h, Q, d, R, S, T, U, V i
	var y, W, k, l, X, z i
	var Y, Z, aa, ab j
	_, _ = H, U
	n = 0
	A = m.G0
	c = A - 112
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = n
	*I(p.Add(a, v(u(c))+104)) = n
	e = Fn33125(m, c+92, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l2
	r = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	s = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = c + 104
	D = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = D
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Z
	aa = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = aa
	Fn34401(m, l3, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+108))
	if F == o {
		goto d
	}
	G = 0
	*B(p.Add(a, v(u(c))+60)) = b(G)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	H = Fn34402(m, e, c+40, c+36, c+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	P = m.G0
	x = 16
	h = P - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn33790(m, h+12)
	a = m.M
	m.G0 = h + x
	Q = *I(p.Add(a, u(l3)))
	d = Q
e:
	if d == l3+4 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if R < 0 {
		goto f
	}
	S = Fn30573(m, l3, d+76)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn31097(m, S+64, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	y = *I(p.Add(a, v(u(d))+4))
	if y == 0 {
		goto g
	}
	W = Fn31424(m, y)
	a = m.M
	z = W
h:
	d = z
	goto e
a:
	return
c:
	m.G0 = c + 112
	return
d:
	O = m.G0
	w = 16
	g = O - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn33790(m, g+12)
	a = m.M
	m.G0 = g + w
	goto c
b:
	L = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = m.G0
	t = 16
	f = N - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	Fn33790(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
g:
	k = d
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto i
	}
	z = l
	goto h
}
func Fn30577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, A, c, o, e, C, q, r, s, D, E, F, G, H, K, L i
	var N, t, f, O, w, g, P, x, h, Q, d, R, S, T, U, V i
	var y, W, k, l, X, z i
	var Y, Z, aa, ab j
	_, _ = H, U
	n = 0
	A = m.G0
	c = A - 112
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = n
	*I(p.Add(a, v(u(c))+104)) = n
	e = Fn33125(m, c+92, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l2
	r = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	s = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = c + 104
	D = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = D
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Z
	aa = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = aa
	Fn34587(m, l3, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+108))
	if F == o {
		goto d
	}
	G = 0
	*B(p.Add(a, v(u(c))+60)) = b(G)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	H = Fn34588(m, e, c+40, c+36, c+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	P = m.G0
	x = 16
	h = P - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn33790(m, h+12)
	a = m.M
	m.G0 = h + x
	Q = *I(p.Add(a, u(l3)))
	d = Q
e:
	if d == l3+4 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if R < 0 {
		goto f
	}
	S = Fn30573(m, l3, d+76)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn31097(m, S+64, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	y = *I(p.Add(a, v(u(d))+4))
	if y == 0 {
		goto g
	}
	W = Fn31424(m, y)
	a = m.M
	z = W
h:
	d = z
	goto e
a:
	return
c:
	m.G0 = c + 112
	return
d:
	O = m.G0
	w = 16
	g = O - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn33790(m, g+12)
	a = m.M
	m.G0 = g + w
	goto c
b:
	L = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = m.G0
	t = 16
	f = N - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	Fn33790(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
g:
	k = d
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto i
	}
	z = l
	goto h
}
func Fn30596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, A, c, o, e, C, q, r, s, D, E, F, G, H, K, L i
	var N, t, f, O, w, g, P, x, h, Q, d, R, S, T, U, V i
	var y, W, k, l, X, z i
	var Y, Z, aa, ab j
	_, _ = H, U
	n = 0
	A = m.G0
	c = A - 112
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = n
	*I(p.Add(a, v(u(c))+104)) = n
	e = Fn33125(m, c+92, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l2
	r = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	s = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = c + 104
	D = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = D
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Z
	aa = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = aa
	Fn33126(m, l3, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+108))
	if F == o {
		goto d
	}
	G = 0
	*B(p.Add(a, v(u(c))+60)) = b(G)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	H = Fn33127(m, e, c+40, c+36, c+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	P = m.G0
	x = 16
	h = P - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn33790(m, h+12)
	a = m.M
	m.G0 = h + x
	Q = *I(p.Add(a, u(l3)))
	d = Q
e:
	if d == l3+4 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if R < 0 {
		goto f
	}
	S = Fn30573(m, l3, d+76)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn31097(m, S+64, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	y = *I(p.Add(a, v(u(d))+4))
	if y == 0 {
		goto g
	}
	W = Fn31424(m, y)
	a = m.M
	z = W
h:
	d = z
	goto e
a:
	return
c:
	m.G0 = c + 112
	return
d:
	O = m.G0
	w = 16
	g = O - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn33790(m, g+12)
	a = m.M
	m.G0 = g + w
	goto c
b:
	L = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = m.G0
	t = 16
	f = N - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	Fn33790(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
g:
	k = d
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto i
	}
	z = l
	goto h
}
func Fn30603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, A, c, o, e, C, q, r, s, D, E, F, G, H, K, L i
	var N, t, f, O, w, g, P, x, h, Q, d, R, S, T, U, V i
	var y, W, k, l, X, z i
	var Y, Z, aa, ab j
	_, _ = H, U
	n = 0
	A = m.G0
	c = A - 112
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = n
	*I(p.Add(a, v(u(c))+104)) = n
	e = Fn33125(m, c+92, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l2
	r = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	s = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = c + 104
	D = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = D
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Z
	aa = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = aa
	Fn33891(m, l3, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+108))
	if F == o {
		goto d
	}
	G = 0
	*B(p.Add(a, v(u(c))+60)) = b(G)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	H = Fn33892(m, e, c+40, c+36, c+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	P = m.G0
	x = 16
	h = P - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn33790(m, h+12)
	a = m.M
	m.G0 = h + x
	Q = *I(p.Add(a, u(l3)))
	d = Q
e:
	if d == l3+4 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if R < 0 {
		goto f
	}
	S = Fn30573(m, l3, d+76)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn31097(m, S+64, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	y = *I(p.Add(a, v(u(d))+4))
	if y == 0 {
		goto g
	}
	W = Fn31424(m, y)
	a = m.M
	z = W
h:
	d = z
	goto e
a:
	return
c:
	m.G0 = c + 112
	return
d:
	O = m.G0
	w = 16
	g = O - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn33790(m, g+12)
	a = m.M
	m.G0 = g + w
	goto c
b:
	L = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = m.G0
	t = 16
	f = N - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	Fn33790(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
g:
	k = d
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto i
	}
	z = l
	goto h
}
func Fn30620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, D, c, r, e, E, s, t, w, F, G, f, l, H, K, L i
	var N, O, P, Q, x, g, R, y, h, S, z, k, T, d, U, V i
	var W, X, Y, A, Z, n, o, aa, C i
	var ab, ac, ad, ae j
	_, _ = N, X
	q = 0
	D = m.G0
	c = D - 112
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = q
	*I(p.Add(a, v(u(c))+104)) = q
	e = Fn31093(m, c+92, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l2
	t = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	w = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c + 104
	F = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = ad
	G = *I(p.Add(a, u(l3)))
	f = G
	l = 0
c:
	if f != l3+4 {
		goto d
	}
	K = *I(p.Add(a, v(u(c))+108))
	if K == r {
		goto e
	}
	L = 0
	*B(p.Add(a, v(u(c))+60)) = b(L)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	N = Fn32414(m, e, c+40, c+36, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	S = m.G0
	z = 16
	k = S - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = e
	Fn31833(m, k+12)
	a = m.M
	m.G0 = k + z
	T = *I(p.Add(a, u(l3)))
	d = T
g:
	if d == l3+4 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if U < 0 {
		goto h
	}
	V = Fn30633(m, l3, d+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn31097(m, V+64, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	A = *I(p.Add(a, v(u(d))+4))
	if A == 0 {
		goto i
	}
	Z = Fn31424(m, A)
	a = m.M
	C = Z
j:
	d = C
	goto g
a:
	return
b:
	m.G0 = c + 112
	return
e:
	R = m.G0
	y = 16
	h = R - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn31833(m, h+12)
	a = m.M
	m.G0 = h + y
	goto b
f:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = m.G0
	x = 16
	g = Q - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn31833(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
d:
	Fn32576(m, c, l, f+16)
	a = m.M
	H = Fn31077(m, f)
	a = m.M
	f = H
	l = l + 1
	goto c
i:
	n = d
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aa {
		n = o
		goto k
	}
	C = o
	goto j
}
func Fn30636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, D, c, r, e, E, s, t, w, F, G, f, l, H, K, L i
	var N, O, P, Q, x, g, R, y, h, S, z, k, T, d, U, V i
	var W, X, Y, A, Z, n, o, aa, C i
	var ab, ac, ad, ae j
	_, _ = N, X
	q = 0
	D = m.G0
	c = D - 112
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = q
	*I(p.Add(a, v(u(c))+104)) = q
	e = Fn31093(m, c+92, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l2
	t = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	w = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c + 104
	F = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = ad
	G = *I(p.Add(a, u(l3)))
	f = G
	l = 0
c:
	if f != l3+4 {
		goto d
	}
	K = *I(p.Add(a, v(u(c))+108))
	if K == r {
		goto e
	}
	L = 0
	*B(p.Add(a, v(u(c))+60)) = b(L)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	N = Fn32604(m, e, c+40, c+36, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	S = m.G0
	z = 16
	k = S - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = e
	Fn31833(m, k+12)
	a = m.M
	m.G0 = k + z
	T = *I(p.Add(a, u(l3)))
	d = T
g:
	if d == l3+4 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if U < 0 {
		goto h
	}
	V = Fn30633(m, l3, d+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn31097(m, V+64, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	A = *I(p.Add(a, v(u(d))+4))
	if A == 0 {
		goto i
	}
	Z = Fn31424(m, A)
	a = m.M
	C = Z
j:
	d = C
	goto g
a:
	return
b:
	m.G0 = c + 112
	return
e:
	R = m.G0
	y = 16
	h = R - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn31833(m, h+12)
	a = m.M
	m.G0 = h + y
	goto b
f:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = m.G0
	x = 16
	g = Q - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn31833(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
d:
	Fn32722(m, c, l, f+16)
	a = m.M
	H = Fn31077(m, f)
	a = m.M
	f = H
	l = l + 1
	goto c
i:
	n = d
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aa {
		n = o
		goto k
	}
	C = o
	goto j
}
func Fn30657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, D, c, r, e, E, s, t, w, F, G, f, l, H, K, L i
	var N, O, P, Q, x, g, R, y, h, S, z, k, T, d, U, V i
	var W, X, Y, A, Z, n, o, aa, C i
	var ab, ac, ad, ae j
	_, _ = N, X
	q = 0
	D = m.G0
	c = D - 112
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = q
	*I(p.Add(a, v(u(c))+104)) = q
	e = Fn31093(m, c+92, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l2
	t = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	w = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c + 104
	F = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = ad
	G = *I(p.Add(a, u(l3)))
	f = G
	l = 0
c:
	if f != l3+4 {
		goto d
	}
	K = *I(p.Add(a, v(u(c))+108))
	if K == r {
		goto e
	}
	L = 0
	*B(p.Add(a, v(u(c))+60)) = b(L)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	N = Fn31095(m, e, c+40, c+36, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	S = m.G0
	z = 16
	k = S - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = e
	Fn31833(m, k+12)
	a = m.M
	m.G0 = k + z
	T = *I(p.Add(a, u(l3)))
	d = T
g:
	if d == l3+4 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if U < 0 {
		goto h
	}
	V = Fn30633(m, l3, d+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn31097(m, V+64, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	A = *I(p.Add(a, v(u(d))+4))
	if A == 0 {
		goto i
	}
	Z = Fn31424(m, A)
	a = m.M
	C = Z
j:
	d = C
	goto g
a:
	return
b:
	m.G0 = c + 112
	return
e:
	R = m.G0
	y = 16
	h = R - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn31833(m, h+12)
	a = m.M
	m.G0 = h + y
	goto b
f:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = m.G0
	x = 16
	g = Q - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn31833(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
d:
	Fn31831(m, c, l, f+16)
	a = m.M
	H = Fn31077(m, f)
	a = m.M
	f = H
	l = l + 1
	goto c
i:
	n = d
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aa {
		n = o
		goto k
	}
	C = o
	goto j
}
func Fn30664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, D, c, r, e, E, s, t, w, F, G, f, l, H, K, L i
	var N, O, P, Q, x, g, R, y, h, S, z, k, T, d, U, V i
	var W, X, Y, A, Z, n, o, aa, C i
	var ab, ac, ad, ae j
	_, _ = N, X
	q = 0
	D = m.G0
	c = D - 112
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = q
	*I(p.Add(a, v(u(c))+104)) = q
	e = Fn31093(m, c+92, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l2
	t = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l4
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+84)) = c + 108
	w = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c + 104
	F = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = ad
	G = *I(p.Add(a, u(l3)))
	f = G
	l = 0
c:
	if f != l3+4 {
		goto d
	}
	K = *I(p.Add(a, v(u(c))+108))
	if K == r {
		goto e
	}
	L = 0
	*B(p.Add(a, v(u(c))+60)) = b(L)
	*I(p.Add(a, v(u(c))+56)) = l4
	*I(p.Add(a, v(u(c))+52)) = l3
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = l4
	*I(p.Add(a, v(u(c))+32)) = l4
	N = Fn31942(m, e, c+40, c+36, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	S = m.G0
	z = 16
	k = S - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = e
	Fn31833(m, k+12)
	a = m.M
	m.G0 = k + z
	T = *I(p.Add(a, u(l3)))
	d = T
g:
	if d == l3+4 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if U < 0 {
		goto h
	}
	V = Fn30633(m, l3, d+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn31097(m, V+64, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	A = *I(p.Add(a, v(u(d))+4))
	if A == 0 {
		goto i
	}
	Z = Fn31424(m, A)
	a = m.M
	C = Z
j:
	d = C
	goto g
a:
	return
b:
	m.G0 = c + 112
	return
e:
	R = m.G0
	y = 16
	h = R - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = e
	Fn31833(m, h+12)
	a = m.M
	m.G0 = h + y
	goto b
f:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = m.G0
	x = 16
	g = Q - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn31833(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
d:
	Fn32116(m, c, l, f+16)
	a = m.M
	H = Fn31077(m, f)
	a = m.M
	f = H
	l = l + 1
	goto c
i:
	n = d
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aa {
		n = o
		goto k
	}
	C = o
	goto j
}
func Fn30902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l j
	var c, e, ac, ad, ae, af, n, o, q, r, s, t, w, k, x, ag i
	var f, ah, ai, y, z, aj, g, ak, al, A, C, E, F, G, H, K i
	var L, N, O, P, Q, R, S, T, U, V, W, X, h, am, an, Y i
	var Z, aa, ab i
	var ao, ap, aq, ar d
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 208, 4)))
	e = *I(p.Add(a, v(u(l3))+204))
	ac = *I(p.Add(a, v(u(l3))+180))
	ad = *I(p.Add(a, v(u(l3))+184))
	if ac|ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l3)))
	if ae != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	af = i(*B(p.Add(a, v(u(l3))+169)))
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch e + 1 {
	case 0:
		goto d
	default:
	case 2:
		o = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	n = 1
g:
	o = n
e:
	q = o
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = q
	switch c + 1 {
	case 0:
		goto i
	default:
	case 2:
		s = 3
		goto j
	}
	if l5 != 0 {
		goto k
	}
	r = 1
l:
	s = r
j:
	t = s
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = t
	w = 8
	k = l3 + w
	x = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(f))) = ap
	ah = Fn29370(m, f+w, f)
	a = m.M
	if ah == x {
		y = x
		goto n
	}
	ai = Fn29440(m, l1, k)
	a = m.M
	y = ai
n:
	m.G0 = f + 16
	*B(p.Add(a, v(u(l0))+8)) = b(y)
	z = 0
	aj = m.G0
	g = aj - 16
	m.G0 = g
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aq
	ar = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(g))) = ar
	ak = Fn29370(m, g+8, g)
	a = m.M
	if ak == z {
		A = z
		goto o
	}
	al = Fn29440(m, l2, k)
	a = m.M
	A = al
o:
	m.G0 = g + 16
	C = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(c != C))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(e != C))
	*B(p.Add(a, v(u(l0))+10)) = b(A)
	return l0
a:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == X))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(e == X))
	h = 1
	am = base.B2i32(c == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(am)
	an = base.B2i32(e == h)
	*B(p.Add(a, v(u(l0))+9)) = b(an)
	if c == h {
		goto p
	}
	Y = h
q:
	if l5 != 0 {
		goto r
	}
	Z = 1
s:
	*I(p.Add(a, v(u(l0))+4)) = Z
	if e == h {
		goto t
	}
	aa = 1
u:
	if l4 != 0 {
		goto v
	}
	ab = 1
w:
	*I(p.Add(a, u(l0))) = ab
	return l0
b:
	switch e + 1 {
	case 0:
		goto x
	default:
	case 2:
		Q = 3
		goto y
	}
	if l4 != 0 {
		goto z
	}
	P = 1
A:
	Q = P
y:
	R = Q
B:
	*I(p.Add(a, u(l0))) = R
	switch c + 1 {
	case 0:
		goto C
	default:
	case 2:
		T = 3
		goto D
	}
	if l5 != 0 {
		goto E
	}
	S = 1
F:
	T = S
D:
	U = T
G:
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == V))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(e == V))
	*I(p.Add(a, v(u(l0))+4)) = U
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(c == W))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(e == W))
	return l0
c:
	switch c + 1 {
	case 0:
		goto H
	default:
	case 2:
		F = 3
		goto I
	}
	if l5 != 0 {
		goto J
	}
	E = 1
K:
	F = E
I:
	G = F
L:
	*I(p.Add(a, v(u(l0))+4)) = G
	switch e + 1 {
	case 0:
		goto M
	default:
	case 2:
		K = 3
		goto N
	}
	if l4 != 0 {
		goto O
	}
	H = 1
P:
	K = H
N:
	L = K
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = L
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(e != N))
	O = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(e != O))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(c != O))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c != N))
	return l0
d:
	q = 1
	goto h
f:
	n = 3
	goto g
i:
	t = 1
	goto m
k:
	r = 3
	goto l
H:
	G = 1
	goto L
J:
	E = 3
	goto K
M:
	L = 1
	goto Q
O:
	H = 3
	goto P
x:
	R = 1
	goto B
z:
	P = 3
	goto A
C:
	U = 1
	goto G
E:
	S = 3
	goto F
p:
	Y = 3
	goto q
r:
	Z = Y
	goto s
t:
	aa = 3
	goto u
v:
	ab = aa
	goto w
}
func Fn32952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h j
	var c, d, Z, aa, ab, ac, k, l, n, o, q, r, s, ad, t, e i
	var w, ae, af, x, f, y, ag, z, A, C, D, E, F, G, H, K i
	var L, N, O, P, Q, R, S, T, U, g, ah, ai, V, W, X, Y i
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 208, 4)))
	d = *I(p.Add(a, v(u(l3))+204))
	Z = *I(p.Add(a, v(u(l3))+180))
	aa = *I(p.Add(a, v(u(l3))+184))
	if Z|aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l3)))
	if ab != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	ac = i(*B(p.Add(a, v(u(l3))+169)))
	if ac != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch d + 1 {
	case 0:
		goto d
	default:
	case 2:
		l = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	k = 1
g:
	l = k
e:
	n = l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	switch c + 1 {
	case 0:
		goto i
	default:
	case 2:
		q = 3
		goto j
	}
	if l5 != 0 {
		goto k
	}
	o = 1
l:
	q = o
j:
	r = q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	s = l3 + 8
	ad = m.G0
	t = 32
	e = ad - t
	m.G0 = e
	w = e + 16
	Fn29839(m, l1, w)
	a = m.M
	Fn29839(m, s, e)
	a = m.M
	ae = Fn29840(m, w, e)
	a = m.M
	m.G0 = e + t
	*B(p.Add(a, v(u(l0))+8)) = b(ae)
	af = m.G0
	x = 32
	f = af - x
	m.G0 = f
	y = f + 16
	Fn29839(m, l2, y)
	a = m.M
	Fn29839(m, s, f)
	a = m.M
	ag = Fn29840(m, y, f)
	a = m.M
	m.G0 = f + x
	z = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(c != z))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(d != z))
	*B(p.Add(a, v(u(l0))+10)) = b(ag)
	return l0
a:
	U = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == U))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d == U))
	g = 1
	ah = base.B2i32(c == g)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(ah)
	ai = base.B2i32(d == g)
	*B(p.Add(a, v(u(l0))+9)) = b(ai)
	if c == g {
		goto n
	}
	V = g
o:
	if l5 != 0 {
		goto p
	}
	W = 1
q:
	*I(p.Add(a, v(u(l0))+4)) = W
	if d == g {
		goto r
	}
	X = 1
s:
	if l4 != 0 {
		goto t
	}
	Y = 1
u:
	*I(p.Add(a, u(l0))) = Y
	return l0
b:
	switch d + 1 {
	case 0:
		goto v
	default:
	case 2:
		N = 3
		goto w
	}
	if l4 != 0 {
		goto x
	}
	L = 1
y:
	N = L
w:
	O = N
z:
	*I(p.Add(a, u(l0))) = O
	switch c + 1 {
	case 0:
		goto A
	default:
	case 2:
		Q = 3
		goto B
	}
	if l5 != 0 {
		goto C
	}
	P = 1
D:
	Q = P
B:
	R = Q
E:
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == S))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d == S))
	*I(p.Add(a, v(u(l0))+4)) = R
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(c == T))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(d == T))
	return l0
c:
	switch c + 1 {
	case 0:
		goto F
	default:
	case 2:
		C = 3
		goto G
	}
	if l5 != 0 {
		goto H
	}
	A = 1
I:
	C = A
G:
	D = C
J:
	*I(p.Add(a, v(u(l0))+4)) = D
	switch d + 1 {
	case 0:
		goto K
	default:
	case 2:
		F = 3
		goto L
	}
	if l4 != 0 {
		goto M
	}
	E = 1
N:
	F = E
L:
	G = F
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = G
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(d != H))
	K = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(d != K))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(c != K))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c != H))
	return l0
d:
	n = 1
	goto h
f:
	k = 3
	goto g
i:
	r = 1
	goto m
k:
	o = 3
	goto l
F:
	D = 1
	goto J
H:
	A = 3
	goto I
K:
	G = 1
	goto O
M:
	E = 3
	goto N
v:
	O = 1
	goto z
x:
	L = 3
	goto y
A:
	R = 1
	goto E
C:
	P = 3
	goto D
n:
	V = 3
	goto o
p:
	W = V
	goto q
r:
	X = 3
	goto s
t:
	Y = X
	goto u
}
func Fn37862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, f, c, h, r, g, s, t, w, x, e, y, z, A, C i
	var D, E, F, G, d, H, j, J, K, L, N, O, P, Q, R, S i
	var T, k, U, V, W, X, l, Y, Z, aa, ab, ac, ad, n i
	o = 0
	q = m.G0
	f = q - 32
	m.G0 = f
	c = Fn29445(m, f+12)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*B(p.Add(a, v(u(c))+9)) = b(o)
	h = Fn30703(m, l0, l1, f+31)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if h < 1 {
		goto h
	}
	g = *I(p.Add(a, v(u(c))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s != 70 {
		goto i
	}
	t = 1
	*B(p.Add(a, v(u(c))+9)) = b(t)
	d = g
a:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	j = H + -48
	if 22 < u(j) {
		goto c
	}
	if i(1)<<(uint(j)%32)&4194307 == 0 {
		goto c
	}
	J = 1
	*B(p.Add(a, v(u(c))+9)) = b(J)
d:
	N = i(*B(p.Add(a, v(u(c))+9)))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(c))+12))
	P = Fn37993(m, O, c)
	a = m.M
	if P != 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(c))+12))
	R = Fn37994(m, Q, c)
	a = m.M
	if R == 0 {
		goto b
	}
j:
	S = *I(p.Add(a, v(u(c))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 1))))
	k = T + -48
	if 22 < u(k) {
		goto e
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto e
	}
	U = 1
	*B(p.Add(a, v(u(c))+9)) = b(U)
f:
	X = *I(p.Add(a, v(u(c))+12))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 7, 1))))
	if l == 70 {
		goto k
	}
	if l != 48 {
		goto l
	}
k:
	Y = 1
	*B(p.Add(a, v(u(c))+9)) = b(Y)
b:
	ab = i(*B(p.Add(a, v(u(c))+9)))
	if ab != 0 {
		n = 0
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+12))
	ad = Fn37966(m, ac, c)
	a = m.M
	n = ad
m:
	m.G0 = f + 32
	return n
h:
	e = *I(p.Add(a, v(u(c))+12))
	if h != 0 {
		goto n
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if y != 70 {
		goto o
	}
	z = 1
	*B(p.Add(a, v(u(c))+9)) = b(z)
	d = e
	goto a
g:
	return 0
i:
	w = i(*B(p.Add(a, u(c))))
	if 245 < u((w+-58)&255) {
		d = g
		goto a
	}
	x = 48
	*B(p.Add(a, u(c))) = b(x)
	d = g
	goto a
n:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if D != 70 {
		goto p
	}
	E = 1
	*B(p.Add(a, v(u(c))+9)) = b(E)
	d = e
	goto a
o:
	A = i(*B(p.Add(a, v(u(c))+1)))
	if 245 < u((A+-58)&255) {
		d = e
		goto a
	}
	C = 48
	*B(p.Add(a, v(u(c))+1)) = b(C)
	d = e
	goto a
p:
	F = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((F+-58)&255) {
		d = e
		goto a
	}
	G = 48
	*B(p.Add(a, v(u(c))+2)) = b(G)
	d = e
	goto a
c:
	K = i(*B(p.Add(a, v(u(c))+8)))
	if 247 < u((K+-58)&255) {
		goto d
	}
	L = 50
	*B(p.Add(a, v(u(c))+8)) = b(L)
	goto d
e:
	V = i(*B(p.Add(a, v(u(c))+6)))
	if 247 < u((V+-58)&255) {
		goto f
	}
	W = 50
	*B(p.Add(a, v(u(c))+6)) = b(W)
	goto f
l:
	Z = i(*B(p.Add(a, v(u(c))+7)))
	if 246 < u((Z+-58)&255) {
		goto q
	}
	aa = 49
	*B(p.Add(a, v(u(c))+7)) = b(aa)
q:
	goto b
}
func Fn38235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, g, h, j, L, N, k, l, n, O, P, Q, R, S, d i
	var o, q, r, T, U, s, t, w, V, W, X, Y, Z, c, x, y i
	var z, aa, ab, A, B, C, ac, ad, ae, af, ag, e, D, E, F, ah i
	var ai, G, H, J, aj, ak, al, am, an, f i
	K = m.G0
	b = K - 176
	m.G0 = b
	g = 36
	h = l1 + g
	j = l0 + g
	L = Fn29683(m, h, j)
	a = m.M
	if L == 0 {
		goto f
	}
	d = 1
b:
	o = 36
	q = l2 + o
	r = l1 + o
	T = Fn29683(m, q, r)
	a = m.M
	if T == 0 {
		goto g
	}
	c = 1
c:
	if d != 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	x = 36
	y = l1 + x
	z = l0 + x
	aa = Fn29683(m, y, z)
	a = m.M
	if aa == 0 {
		goto i
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
f:
	N = Fn29684(m, h, j)
	a = m.M
	if N == 0 {
		d = 0
		goto b
	}
	k = 56
	l = l1 + k
	n = l0 + k
	O = Fn29687(m, l, n)
	a = m.M
	if O == 0 {
		goto j
	}
	P = Fn29651(m, l1, l0)
	a = m.M
	if P != 0 {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		d = base.B2i32(Q < R)
		goto b
	}
j:
	S = Fn29606(m, l, n)
	a = m.M
	d = S
	goto b
g:
	U = Fn29684(m, q, r)
	a = m.M
	if U == 0 {
		c = 0
		goto c
	}
	s = 56
	t = l2 + s
	w = l1 + s
	V = Fn29687(m, t, w)
	a = m.M
	if V == 0 {
		goto k
	}
	W = Fn29651(m, l2, l1)
	a = m.M
	if W != 0 {
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		c = base.B2i32(X < Y)
		goto c
	}
k:
	Z = Fn29606(m, t, w)
	a = m.M
	c = Z
	goto c
h:
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
i:
	ab = Fn29684(m, y, z)
	a = m.M
	if ab == 0 {
		e = 0
		goto d
	}
	A = 56
	B = l1 + A
	C = l0 + A
	ac = Fn29687(m, B, C)
	a = m.M
	if ac == 0 {
		goto m
	}
	ad = Fn29651(m, l1, l0)
	a = m.M
	if ad != 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		e = base.B2i32(ae < af)
		goto d
	}
m:
	ag = Fn29606(m, B, C)
	a = m.M
	e = ag
	goto d
l:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	D = 36
	E = l2 + D
	F = l1 + D
	ah = Fn29683(m, E, F)
	a = m.M
	if ah == 0 {
		goto n
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
n:
	ai = Fn29684(m, E, F)
	a = m.M
	if ai == 0 {
		f = 0
		goto e
	}
	G = 56
	H = l2 + G
	J = l1 + G
	aj = Fn29687(m, H, J)
	a = m.M
	if aj == 0 {
		goto o
	}
	ak = Fn29651(m, l2, l1)
	a = m.M
	if ak != 0 {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		f = base.B2i32(al < am)
		goto e
	}
o:
	an = Fn29606(m, H, J)
	a = m.M
	f = an
	goto e
}
func Fn38242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, g, h, j, ai, aj, k, l, n, ak, al, o, q i
	var r, am, an, s, ao, ap, t, aq, ar, as, at, au, d, av, aw, w i
	var x, y, ax, ay, z, A, B, az, aA, C, D, E, aB, aC, F, aD i
	var aE, G, aF, aG, aH, aI, aJ, c, aK, aL, H, J, K, aM, aN, L i
	var N, O, aO, aP, P, Q, R, aQ, aR, S, aS, aT, T, aU, aV, aW i
	var aX, aY, e, aZ, a0, U, V, W, a1, a2, X, Y, Z, a3, a4, aa i
	var ab, ac, a5, a6, ad, a7, a8, ae, a9, ba, bb, bc, bd, f i
	af = m.G0
	b = af - 176
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag != ah {
		goto j
	}
	g = 36
	h = l1 + g
	j = l0 + g
	ai = Fn29683(m, h, j)
	a = m.M
	if ai == 0 {
		goto k
	}
	d = 1
a:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	aw = *I(p.Add(a, v(u(l1))+104))
	if av != aw {
		goto l
	}
	w = 36
	x = l2 + w
	y = l1 + w
	ax = Fn29683(m, x, y)
	a = m.M
	if ax == 0 {
		goto m
	}
	c = 1
b:
	if d != 0 {
		goto n
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	aK = *I(p.Add(a, v(u(l1))+104))
	aL = *I(p.Add(a, v(u(l0))+104))
	if aK != aL {
		goto o
	}
	H = 36
	J = l1 + H
	K = l0 + H
	aM = Fn29683(m, J, K)
	a = m.M
	if aM == 0 {
		goto p
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
c:
	m.G0 = b + 176
	return
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	d = base.B2i32(at < au)
	goto a
k:
	aj = Fn29684(m, h, j)
	a = m.M
	if aj == 0 {
		d = 0
		goto a
	}
	k = 56
	l = l1 + k
	n = l0 + k
	ak = Fn29687(m, l, n)
	a = m.M
	if ak == 0 {
		goto f
	}
	al = Fn29651(m, l1, l0)
	a = m.M
	if al == 0 {
		goto f
	}
	o = 32
	q = l0 + o
	r = l1 + o
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if am != an {
		goto q
	}
	s = 18368059
	ao = Fn29689(m, s, r)
	a = m.M
	ap = Fn29689(m, s, q)
	a = m.M
	d = base.B2i32(ao < ap)
	goto a
f:
	as = Fn29606(m, l, n)
	a = m.M
	d = as
	goto a
q:
	t = 18368060
	aq = Fn38159(m, t, r)
	a = m.M
	ar = Fn38159(m, t, q)
	a = m.M
	d = base.B2i32(aq < ar)
	goto a
l:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	c = base.B2i32(aI < aJ)
	goto b
m:
	ay = Fn29684(m, x, y)
	a = m.M
	if ay == 0 {
		c = 0
		goto b
	}
	z = 56
	A = l2 + z
	B = l1 + z
	az = Fn29687(m, A, B)
	a = m.M
	if az == 0 {
		goto g
	}
	aA = Fn29651(m, l2, l1)
	a = m.M
	if aA == 0 {
		goto g
	}
	C = 32
	D = l1 + C
	E = l2 + C
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aB != aC {
		goto r
	}
	F = 18368059
	aD = Fn29689(m, F, E)
	a = m.M
	aE = Fn29689(m, F, D)
	a = m.M
	c = base.B2i32(aD < aE)
	goto b
g:
	aH = Fn29606(m, A, B)
	a = m.M
	c = aH
	goto b
r:
	G = 18368060
	aF = Fn38159(m, G, E)
	a = m.M
	aG = Fn38159(m, G, D)
	a = m.M
	c = base.B2i32(aF < aG)
	goto b
n:
	if c == 0 {
		goto s
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
o:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = base.B2i32(aX < aY)
	goto d
p:
	aN = Fn29684(m, J, K)
	a = m.M
	if aN == 0 {
		e = 0
		goto d
	}
	L = 56
	N = l1 + L
	O = l0 + L
	aO = Fn29687(m, N, O)
	a = m.M
	if aO == 0 {
		goto h
	}
	aP = Fn29651(m, l1, l0)
	a = m.M
	if aP == 0 {
		goto h
	}
	P = 32
	Q = l0 + P
	R = l1 + P
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aQ != aR {
		goto t
	}
	S = 18368059
	aS = Fn29689(m, S, R)
	a = m.M
	aT = Fn29689(m, S, Q)
	a = m.M
	e = base.B2i32(aS < aT)
	goto d
h:
	aW = Fn29606(m, N, O)
	a = m.M
	e = aW
	goto d
t:
	T = 18368060
	aU = Fn38159(m, T, R)
	a = m.M
	aV = Fn38159(m, T, Q)
	a = m.M
	e = base.B2i32(aU < aV)
	goto d
s:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	aZ = *I(p.Add(a, v(u(l2))+104))
	a0 = *I(p.Add(a, v(u(l1))+104))
	if aZ != a0 {
		goto u
	}
	U = 36
	V = l2 + U
	W = l1 + U
	a1 = Fn29683(m, V, W)
	a = m.M
	if a1 == 0 {
		goto v
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
u:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	f = base.B2i32(bc < bd)
	goto e
v:
	a2 = Fn29684(m, V, W)
	a = m.M
	if a2 == 0 {
		f = 0
		goto e
	}
	X = 56
	Y = l2 + X
	Z = l1 + X
	a3 = Fn29687(m, Y, Z)
	a = m.M
	if a3 == 0 {
		goto i
	}
	a4 = Fn29651(m, l2, l1)
	a = m.M
	if a4 == 0 {
		goto i
	}
	aa = 32
	ab = l1 + aa
	ac = l2 + aa
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if a5 != a6 {
		goto w
	}
	ad = 18368059
	a7 = Fn29689(m, ad, ac)
	a = m.M
	a8 = Fn29689(m, ad, ab)
	a = m.M
	f = base.B2i32(a7 < a8)
	goto e
i:
	bb = Fn29606(m, Y, Z)
	a = m.M
	f = bb
	goto e
w:
	ae = 18368060
	a9 = Fn38159(m, ae, ac)
	a = m.M
	ba = Fn38159(m, ae, ab)
	a = m.M
	f = base.B2i32(a9 < ba)
	goto e
}
func Fn38253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, g, h, j, ag, ah, k, l, n, ai, aj, o, q, ak, r i
	var s, al, t, am, d, w, x, y, an, ao, z, A, B, ap, aq, C i
	var D, ar, E, F, as, G, at, c, H, J, K, au, av, L, N, O i
	var aw, ax, P, Q, ay, R, S, az, T, aA, e, U, V, W, aB, aC i
	var X, Y, Z, aD, aE, aa, ab, aF, ac, ad, aG, ae, aH, f i
	af = m.G0
	b = af - 176
	m.G0 = b
	g = 100
	h = l1 + g
	j = l0 + g
	ag = Fn29683(m, h, j)
	a = m.M
	if ag == 0 {
		goto j
	}
	d = 1
b:
	w = 100
	x = l2 + w
	y = l1 + w
	an = Fn29683(m, x, y)
	a = m.M
	if an == 0 {
		goto k
	}
	c = 1
c:
	if d != 0 {
		goto l
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	H = 100
	J = l1 + H
	K = l0 + H
	au = Fn29683(m, J, K)
	a = m.M
	if au == 0 {
		goto m
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
j:
	ah = Fn29684(m, h, j)
	a = m.M
	if ah == 0 {
		d = 0
		goto b
	}
	k = 120
	l = l1 + k
	n = l0 + k
	ai = Fn29687(m, l, n)
	a = m.M
	if ai == 0 {
		goto f
	}
	aj = Fn29651(m, l1, l0)
	a = m.M
	if aj == 0 {
		goto f
	}
	o = -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(q) {
		r = o
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10889172, 4)))
	r = ak
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(s) {
		t = o
		goto o
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = al
o:
	d = base.B2i32(r < t)
	goto b
f:
	am = Fn29606(m, l, n)
	a = m.M
	d = am
	goto b
k:
	ao = Fn29684(m, x, y)
	a = m.M
	if ao == 0 {
		c = 0
		goto c
	}
	z = 120
	A = l2 + z
	B = l1 + z
	ap = Fn29687(m, A, B)
	a = m.M
	if ap == 0 {
		goto g
	}
	aq = Fn29651(m, l2, l1)
	a = m.M
	if aq == 0 {
		goto g
	}
	C = -1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(D) {
		E = C
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 10889172, 4)))
	E = ar
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(F) {
		G = C
		goto q
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = as
q:
	c = base.B2i32(E < G)
	goto c
g:
	at = Fn29606(m, A, B)
	a = m.M
	c = at
	goto c
l:
	if c == 0 {
		goto r
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
m:
	av = Fn29684(m, J, K)
	a = m.M
	if av == 0 {
		e = 0
		goto d
	}
	L = 120
	N = l1 + L
	O = l0 + L
	aw = Fn29687(m, N, O)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = Fn29651(m, l1, l0)
	a = m.M
	if ax == 0 {
		goto h
	}
	P = -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(Q) {
		R = P
		goto s
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q<<2)), 10889172, 4)))
	R = ay
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(S) {
		T = P
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = az
t:
	e = base.B2i32(R < T)
	goto d
h:
	aA = Fn29606(m, N, O)
	a = m.M
	e = aA
	goto d
r:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	U = 100
	V = l2 + U
	W = l1 + U
	aB = Fn29683(m, V, W)
	a = m.M
	if aB == 0 {
		goto u
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
u:
	aC = Fn29684(m, V, W)
	a = m.M
	if aC == 0 {
		f = 0
		goto e
	}
	X = 120
	Y = l2 + X
	Z = l1 + X
	aD = Fn29687(m, Y, Z)
	a = m.M
	if aD == 0 {
		goto i
	}
	aE = Fn29651(m, l2, l1)
	a = m.M
	if aE == 0 {
		goto i
	}
	aa = -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(ab) {
		ac = aa
		goto v
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 10889172, 4)))
	ac = aF
v:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(ad) {
		ae = aa
		goto w
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 10889172, 4)))
	ae = aG
w:
	f = base.B2i32(ac < ae)
	goto e
i:
	aH = Fn29606(m, Y, Z)
	a = m.M
	f = aH
	goto e
}
func Fn38548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, g, h, j, L, N, k, l, n, O, P, Q, R, S, d i
	var o, q, r, T, U, s, t, w, V, W, X, Y, Z, c, x, y i
	var z, aa, ab, A, B, C, ac, ad, ae, af, ag, e, D, E, F, ah i
	var ai, G, H, J, aj, ak, al, am, an, f i
	K = m.G0
	b = K - 176
	m.G0 = b
	g = 36
	h = l1 + g
	j = l0 + g
	L = Fn29683(m, h, j)
	a = m.M
	if L == 0 {
		goto f
	}
	d = 1
b:
	o = 36
	q = l2 + o
	r = l1 + o
	T = Fn29683(m, q, r)
	a = m.M
	if T == 0 {
		goto g
	}
	c = 1
c:
	if d != 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	x = 36
	y = l1 + x
	z = l0 + x
	aa = Fn29683(m, y, z)
	a = m.M
	if aa == 0 {
		goto i
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
f:
	N = Fn29684(m, h, j)
	a = m.M
	if N == 0 {
		d = 0
		goto b
	}
	k = 56
	l = l1 + k
	n = l0 + k
	O = Fn29687(m, l, n)
	a = m.M
	if O == 0 {
		goto j
	}
	P = Fn30112(m, l1, l0)
	a = m.M
	if P != 0 {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		d = base.B2i32(Q < R)
		goto b
	}
j:
	S = Fn29606(m, l, n)
	a = m.M
	d = S
	goto b
g:
	U = Fn29684(m, q, r)
	a = m.M
	if U == 0 {
		c = 0
		goto c
	}
	s = 56
	t = l2 + s
	w = l1 + s
	V = Fn29687(m, t, w)
	a = m.M
	if V == 0 {
		goto k
	}
	W = Fn30112(m, l2, l1)
	a = m.M
	if W != 0 {
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		c = base.B2i32(X < Y)
		goto c
	}
k:
	Z = Fn29606(m, t, w)
	a = m.M
	c = Z
	goto c
h:
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
i:
	ab = Fn29684(m, y, z)
	a = m.M
	if ab == 0 {
		e = 0
		goto d
	}
	A = 56
	B = l1 + A
	C = l0 + A
	ac = Fn29687(m, B, C)
	a = m.M
	if ac == 0 {
		goto m
	}
	ad = Fn30112(m, l1, l0)
	a = m.M
	if ad != 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		e = base.B2i32(ae < af)
		goto d
	}
m:
	ag = Fn29606(m, B, C)
	a = m.M
	e = ag
	goto d
l:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	D = 36
	E = l2 + D
	F = l1 + D
	ah = Fn29683(m, E, F)
	a = m.M
	if ah == 0 {
		goto n
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
n:
	ai = Fn29684(m, E, F)
	a = m.M
	if ai == 0 {
		f = 0
		goto e
	}
	G = 56
	H = l2 + G
	J = l1 + G
	aj = Fn29687(m, H, J)
	a = m.M
	if aj == 0 {
		goto o
	}
	ak = Fn30112(m, l2, l1)
	a = m.M
	if ak != 0 {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		f = base.B2i32(al < am)
		goto e
	}
o:
	an = Fn29606(m, H, J)
	a = m.M
	f = an
	goto e
}
func Fn38555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, g, h, j, ai, aj, k, l, n, ak, al, o, q i
	var r, am, an, s, ao, ap, t, aq, ar, as, at, au, d, av, aw, w i
	var x, y, ax, ay, z, A, B, az, aA, C, D, E, aB, aC, F, aD i
	var aE, G, aF, aG, aH, aI, aJ, c, aK, aL, H, J, K, aM, aN, L i
	var N, O, aO, aP, P, Q, R, aQ, aR, S, aS, aT, T, aU, aV, aW i
	var aX, aY, e, aZ, a0, U, V, W, a1, a2, X, Y, Z, a3, a4, aa i
	var ab, ac, a5, a6, ad, a7, a8, ae, a9, ba, bb, bc, bd, f i
	af = m.G0
	b = af - 176
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag != ah {
		goto j
	}
	g = 36
	h = l1 + g
	j = l0 + g
	ai = Fn29683(m, h, j)
	a = m.M
	if ai == 0 {
		goto k
	}
	d = 1
a:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	aw = *I(p.Add(a, v(u(l1))+104))
	if av != aw {
		goto l
	}
	w = 36
	x = l2 + w
	y = l1 + w
	ax = Fn29683(m, x, y)
	a = m.M
	if ax == 0 {
		goto m
	}
	c = 1
b:
	if d != 0 {
		goto n
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	aK = *I(p.Add(a, v(u(l1))+104))
	aL = *I(p.Add(a, v(u(l0))+104))
	if aK != aL {
		goto o
	}
	H = 36
	J = l1 + H
	K = l0 + H
	aM = Fn29683(m, J, K)
	a = m.M
	if aM == 0 {
		goto p
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
c:
	m.G0 = b + 176
	return
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	d = base.B2i32(at < au)
	goto a
k:
	aj = Fn29684(m, h, j)
	a = m.M
	if aj == 0 {
		d = 0
		goto a
	}
	k = 56
	l = l1 + k
	n = l0 + k
	ak = Fn29687(m, l, n)
	a = m.M
	if ak == 0 {
		goto f
	}
	al = Fn30112(m, l1, l0)
	a = m.M
	if al == 0 {
		goto f
	}
	o = 32
	q = l0 + o
	r = l1 + o
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if am != an {
		goto q
	}
	s = 18368062
	ao = Fn30129(m, s, r)
	a = m.M
	ap = Fn30129(m, s, q)
	a = m.M
	d = base.B2i32(ao < ap)
	goto a
f:
	as = Fn29606(m, l, n)
	a = m.M
	d = as
	goto a
q:
	t = 18368063
	aq = Fn38466(m, t, r)
	a = m.M
	ar = Fn38466(m, t, q)
	a = m.M
	d = base.B2i32(aq < ar)
	goto a
l:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	c = base.B2i32(aI < aJ)
	goto b
m:
	ay = Fn29684(m, x, y)
	a = m.M
	if ay == 0 {
		c = 0
		goto b
	}
	z = 56
	A = l2 + z
	B = l1 + z
	az = Fn29687(m, A, B)
	a = m.M
	if az == 0 {
		goto g
	}
	aA = Fn30112(m, l2, l1)
	a = m.M
	if aA == 0 {
		goto g
	}
	C = 32
	D = l1 + C
	E = l2 + C
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aB != aC {
		goto r
	}
	F = 18368062
	aD = Fn30129(m, F, E)
	a = m.M
	aE = Fn30129(m, F, D)
	a = m.M
	c = base.B2i32(aD < aE)
	goto b
g:
	aH = Fn29606(m, A, B)
	a = m.M
	c = aH
	goto b
r:
	G = 18368063
	aF = Fn38466(m, G, E)
	a = m.M
	aG = Fn38466(m, G, D)
	a = m.M
	c = base.B2i32(aF < aG)
	goto b
n:
	if c == 0 {
		goto s
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
o:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = base.B2i32(aX < aY)
	goto d
p:
	aN = Fn29684(m, J, K)
	a = m.M
	if aN == 0 {
		e = 0
		goto d
	}
	L = 56
	N = l1 + L
	O = l0 + L
	aO = Fn29687(m, N, O)
	a = m.M
	if aO == 0 {
		goto h
	}
	aP = Fn30112(m, l1, l0)
	a = m.M
	if aP == 0 {
		goto h
	}
	P = 32
	Q = l0 + P
	R = l1 + P
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aQ != aR {
		goto t
	}
	S = 18368062
	aS = Fn30129(m, S, R)
	a = m.M
	aT = Fn30129(m, S, Q)
	a = m.M
	e = base.B2i32(aS < aT)
	goto d
h:
	aW = Fn29606(m, N, O)
	a = m.M
	e = aW
	goto d
t:
	T = 18368063
	aU = Fn38466(m, T, R)
	a = m.M
	aV = Fn38466(m, T, Q)
	a = m.M
	e = base.B2i32(aU < aV)
	goto d
s:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	aZ = *I(p.Add(a, v(u(l2))+104))
	a0 = *I(p.Add(a, v(u(l1))+104))
	if aZ != a0 {
		goto u
	}
	U = 36
	V = l2 + U
	W = l1 + U
	a1 = Fn29683(m, V, W)
	a = m.M
	if a1 == 0 {
		goto v
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
u:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	f = base.B2i32(bc < bd)
	goto e
v:
	a2 = Fn29684(m, V, W)
	a = m.M
	if a2 == 0 {
		f = 0
		goto e
	}
	X = 56
	Y = l2 + X
	Z = l1 + X
	a3 = Fn29687(m, Y, Z)
	a = m.M
	if a3 == 0 {
		goto i
	}
	a4 = Fn30112(m, l2, l1)
	a = m.M
	if a4 == 0 {
		goto i
	}
	aa = 32
	ab = l1 + aa
	ac = l2 + aa
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if a5 != a6 {
		goto w
	}
	ad = 18368062
	a7 = Fn30129(m, ad, ac)
	a = m.M
	a8 = Fn30129(m, ad, ab)
	a = m.M
	f = base.B2i32(a7 < a8)
	goto e
i:
	bb = Fn29606(m, Y, Z)
	a = m.M
	f = bb
	goto e
w:
	ae = 18368063
	a9 = Fn38466(m, ae, ac)
	a = m.M
	ba = Fn38466(m, ae, ab)
	a = m.M
	f = base.B2i32(a9 < ba)
	goto e
}
func Fn38566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, g, h, j, ag, ah, k, l, n, ai, aj, o, q, ak, r i
	var s, al, t, am, d, w, x, y, an, ao, z, A, B, ap, aq, C i
	var D, ar, E, F, as, G, at, c, H, J, K, au, av, L, N, O i
	var aw, ax, P, Q, ay, R, S, az, T, aA, e, U, V, W, aB, aC i
	var X, Y, Z, aD, aE, aa, ab, aF, ac, ad, aG, ae, aH, f i
	af = m.G0
	b = af - 176
	m.G0 = b
	g = 100
	h = l1 + g
	j = l0 + g
	ag = Fn29683(m, h, j)
	a = m.M
	if ag == 0 {
		goto j
	}
	d = 1
b:
	w = 100
	x = l2 + w
	y = l1 + w
	an = Fn29683(m, x, y)
	a = m.M
	if an == 0 {
		goto k
	}
	c = 1
c:
	if d != 0 {
		goto l
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	H = 100
	J = l1 + H
	K = l0 + H
	au = Fn29683(m, J, K)
	a = m.M
	if au == 0 {
		goto m
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
j:
	ah = Fn29684(m, h, j)
	a = m.M
	if ah == 0 {
		d = 0
		goto b
	}
	k = 120
	l = l1 + k
	n = l0 + k
	ai = Fn29687(m, l, n)
	a = m.M
	if ai == 0 {
		goto f
	}
	aj = Fn30112(m, l1, l0)
	a = m.M
	if aj == 0 {
		goto f
	}
	o = -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(q) {
		r = o
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10889172, 4)))
	r = ak
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(s) {
		t = o
		goto o
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = al
o:
	d = base.B2i32(r < t)
	goto b
f:
	am = Fn29606(m, l, n)
	a = m.M
	d = am
	goto b
k:
	ao = Fn29684(m, x, y)
	a = m.M
	if ao == 0 {
		c = 0
		goto c
	}
	z = 120
	A = l2 + z
	B = l1 + z
	ap = Fn29687(m, A, B)
	a = m.M
	if ap == 0 {
		goto g
	}
	aq = Fn30112(m, l2, l1)
	a = m.M
	if aq == 0 {
		goto g
	}
	C = -1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(D) {
		E = C
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 10889172, 4)))
	E = ar
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(F) {
		G = C
		goto q
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = as
q:
	c = base.B2i32(E < G)
	goto c
g:
	at = Fn29606(m, A, B)
	a = m.M
	c = at
	goto c
l:
	if c == 0 {
		goto r
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
m:
	av = Fn29684(m, J, K)
	a = m.M
	if av == 0 {
		e = 0
		goto d
	}
	L = 120
	N = l1 + L
	O = l0 + L
	aw = Fn29687(m, N, O)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = Fn30112(m, l1, l0)
	a = m.M
	if ax == 0 {
		goto h
	}
	P = -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(Q) {
		R = P
		goto s
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q<<2)), 10889172, 4)))
	R = ay
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(S) {
		T = P
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = az
t:
	e = base.B2i32(R < T)
	goto d
h:
	aA = Fn29606(m, N, O)
	a = m.M
	e = aA
	goto d
r:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	U = 100
	V = l2 + U
	W = l1 + U
	aB = Fn29683(m, V, W)
	a = m.M
	if aB == 0 {
		goto u
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
u:
	aC = Fn29684(m, V, W)
	a = m.M
	if aC == 0 {
		f = 0
		goto e
	}
	X = 120
	Y = l2 + X
	Z = l1 + X
	aD = Fn29687(m, Y, Z)
	a = m.M
	if aD == 0 {
		goto i
	}
	aE = Fn30112(m, l2, l1)
	a = m.M
	if aE == 0 {
		goto i
	}
	aa = -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(ab) {
		ac = aa
		goto v
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 10889172, 4)))
	ac = aF
v:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(ad) {
		ae = aa
		goto w
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 10889172, 4)))
	ae = aG
w:
	f = base.B2i32(ac < ae)
	goto e
i:
	aH = Fn29606(m, Y, Z)
	a = m.M
	f = aH
	goto e
}
func Fn39670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, o, q, c, r, s, R, t, S, w, T, U, V, W, f i
	var x, X, Y, Z, aa, g, y, z, e, ab, A, C, E, F, ac, ad i
	var ae, af, ag, h, ah, ai, aj, ak, al, k i
	var am, an, ao, ap, aq, ar, as, at j
	var G, au, H, K, av, L, aw, ax, N, O, ay, P, az, Q d
	_ = ab
	l = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	n = l3 + l<<4
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, u(l2))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = an
	o = 72
	q = 56
	c = l3 + l*q
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = at
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	s = Fn39690(m, l0)
	a = m.M
	R = base.B2i32(s == 2)
	t = Fn39690(m, l1)
	a = m.M
	S = base.B2i32(t == 2)
	if s == 2 {
		f = 0
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		V = Fn39686(m, l5)
		a = m.M
		W = Fn30039(m, l5, T, U, V)
		a = m.M
		f = W
	}
	if t == 2 {
		g = 0
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
		X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		Z = Fn39688(m, l5)
		a = m.M
		aa = Fn30039(m, l5, X, Y, Z)
		a = m.M
		g = aa
	}
	y = 1
	if r == y {
		z = f
	} else {
		z = g
	}
	e = z * r
	ab = base.B2i32(e == 1)
	if e == 1 {
		A = 2
	} else {
		A = y
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = C
	if e == 1 {
		E = 1
	} else {
		E = 2
	}
	if e != 0 {
		F = E
	} else {
		F = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = F
	if R|base.B2i32(f != 0) != 0 {
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = ag
	} else {
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if ac != 0 {
		} else {
			ad = *I(p.Add(a, v(u(l0))+12))
			Fn39696(m, l0, ad, l0+16)
			a = m.M
			ae = 1
			*B(p.Add(a, v(u(l0))+32)) = b(ae)
		}
		af = *I(p.Add(a, v(u(l0))+16))
		h = af
	}
	G = *D(p.Add(a, u(l2)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	H = base.F64_sub(G, au)
	K = *D(p.Add(a, v(u(l2))+8))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	L = base.F64_sub(K, av)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(H, H), base.F64_mul(L, L))
	if S|base.B2i32(g != 0) != 0 {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = al
		N = G
		O = K
	} else {
		ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ah != 0 {
		} else {
			ai = *I(p.Add(a, v(u(l1))+12))
			Fn39696(m, l1, ai, l1+16)
			a = m.M
			aj = 1
			*B(p.Add(a, v(u(l1))+32)) = b(aj)
		}
		ak = *I(p.Add(a, v(u(l1))+16))
		aw = *D(p.Add(a, v(u(l2))+8))
		ax = *D(p.Add(a, u(l2)))
		k = ak
		N = ax
		O = aw
	}
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	P = base.F64_sub(N, ay)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	Q = base.F64_sub(O, az)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	return
}
func Fn39675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h j
	var c, d, Z, aa, ab, ac, k, l, n, o, q, r, s, ad, t, e i
	var w, ae, af, x, f, y, ag, z, A, C, D, E, F, G, H, K i
	var L, N, O, P, Q, R, S, T, U, g, ah, ai, V, W, X, Y i
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	d = *I(p.Add(a, v(u(l3))+188))
	Z = *I(p.Add(a, v(u(l3))+164))
	aa = *I(p.Add(a, v(u(l3))+168))
	if Z|aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l3)))
	if ab != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	ac = i(*B(p.Add(a, v(u(l3))+153)))
	if ac != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch d + 1 {
	case 0:
		goto d
	default:
	case 2:
		l = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	k = 1
g:
	l = k
e:
	n = l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	switch c + 1 {
	case 0:
		goto i
	default:
	case 2:
		q = 3
		goto j
	}
	if l5 != 0 {
		goto k
	}
	o = 1
l:
	q = o
j:
	r = q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	s = l3 + 8
	ad = m.G0
	t = 32
	e = ad - t
	m.G0 = e
	w = e + 16
	Fn29839(m, l1, w)
	a = m.M
	Fn29877(m, s, e)
	a = m.M
	ae = Fn29840(m, w, e)
	a = m.M
	m.G0 = e + t
	*B(p.Add(a, v(u(l0))+8)) = b(ae)
	af = m.G0
	x = 32
	f = af - x
	m.G0 = f
	y = f + 16
	Fn29839(m, l2, y)
	a = m.M
	Fn29877(m, s, f)
	a = m.M
	ag = Fn29840(m, y, f)
	a = m.M
	m.G0 = f + x
	z = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(c != z))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(d != z))
	*B(p.Add(a, v(u(l0))+10)) = b(ag)
	return l0
a:
	U = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == U))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d == U))
	g = 1
	ah = base.B2i32(c == g)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(ah)
	ai = base.B2i32(d == g)
	*B(p.Add(a, v(u(l0))+9)) = b(ai)
	if c == g {
		goto n
	}
	V = g
o:
	if l5 != 0 {
		goto p
	}
	W = 1
q:
	*I(p.Add(a, v(u(l0))+4)) = W
	if d == g {
		goto r
	}
	X = 1
s:
	if l4 != 0 {
		goto t
	}
	Y = 1
u:
	*I(p.Add(a, u(l0))) = Y
	return l0
b:
	switch d + 1 {
	case 0:
		goto v
	default:
	case 2:
		N = 3
		goto w
	}
	if l4 != 0 {
		goto x
	}
	L = 1
y:
	N = L
w:
	O = N
z:
	*I(p.Add(a, u(l0))) = O
	switch c + 1 {
	case 0:
		goto A
	default:
	case 2:
		Q = 3
		goto B
	}
	if l5 != 0 {
		goto C
	}
	P = 1
D:
	Q = P
B:
	R = Q
E:
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(c == S))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d == S))
	*I(p.Add(a, v(u(l0))+4)) = R
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(c == T))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(d == T))
	return l0
c:
	switch c + 1 {
	case 0:
		goto F
	default:
	case 2:
		C = 3
		goto G
	}
	if l5 != 0 {
		goto H
	}
	A = 1
I:
	C = A
G:
	D = C
J:
	*I(p.Add(a, v(u(l0))+4)) = D
	switch d + 1 {
	case 0:
		goto K
	default:
	case 2:
		F = 3
		goto L
	}
	if l4 != 0 {
		goto M
	}
	E = 1
N:
	F = E
L:
	G = F
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = G
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(d != H))
	K = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(d != K))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(c != K))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c != H))
	return l0
d:
	n = 1
	goto h
f:
	k = 3
	goto g
i:
	r = 1
	goto m
k:
	o = 3
	goto l
F:
	D = 1
	goto J
H:
	A = 3
	goto I
K:
	G = 1
	goto O
M:
	E = 3
	goto N
v:
	O = 1
	goto z
x:
	L = 3
	goto y
A:
	R = 1
	goto E
C:
	P = 3
	goto D
n:
	V = 3
	goto o
p:
	W = V
	goto q
r:
	X = 3
	goto s
t:
	Y = X
	goto u
}
func Fn40420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, c, d, o, E, F, q, h, k, r, l, g, f, G, b, s i
	var n, e, t, w, x, y, z, H, K, A, B, C, L, N, O i
	var P, Q, R j
	D = m.G0
	c = D - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	if u(89478485-d) < u(o-d+1) {
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	F = base.I32_div_u_s(d<<3, i(5))
	h = F
f:
	k = o + 1
	if 89478486 <= u(k) {
		goto b
	}
	r = 89478485
	if u(h) < u(r) {
		goto g
	}
	l = r
h:
	if u(l) < u(k) {
		goto i
	}
	g = l
j:
	f = Fn40417(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = l1
	s = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		e = f
		goto d
	}
	if b == l2 {
		e = f
		goto d
	}
	n = l2 - b
	if n == 0 {
		goto k
	}
	base.MemoryCopy(m, f, b, n)
k:
	e = f + n
d:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	t = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8))) = Q
	w = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 8))) = R
	if l2 == 0 {
		goto a
	}
	x = b + s*24
	if l2 == x {
		goto a
	}
	y = x - l2
	if y == 0 {
		goto a
	}
	base.MemoryCopy(m, e+24, l2, y)
a:
	z = 0
	*I(p.Add(a, v(u(c))+4)) = z
	if b == z {
		A = s
		goto l
	}
	H = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, H*24)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+4))
	A = K
l:
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, v(u(l1))+4)) = A + 1
	B = c + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if C == 0 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	Fn9018(m, C, L*24)
	a = m.M
m:
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = N + (l2 - E)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	q = d << 3
o:
	h = q
	goto f
n:
	q = -1
	goto o
g:
	l = h
	goto h
i:
	g = k
	goto j
c:
	return
}
func Fn40536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, c, d, o, E, F, q, h, k, r, l, g, f, G, b, s i
	var n, e, t, w, x, y, z, H, K, A, B, C, L, N, O i
	var P, Q, R j
	D = m.G0
	c = D - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	if u(89478485-d) < u(o-d+1) {
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	F = base.I32_div_u_s(d<<3, i(5))
	h = F
f:
	k = o + 1
	if 89478486 <= u(k) {
		goto b
	}
	r = 89478485
	if u(h) < u(r) {
		goto g
	}
	l = r
h:
	if u(l) < u(k) {
		goto i
	}
	g = l
j:
	f = Fn40533(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = l1
	s = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		e = f
		goto d
	}
	if b == l2 {
		e = f
		goto d
	}
	n = l2 - b
	if n == 0 {
		goto k
	}
	base.MemoryCopy(m, f, b, n)
k:
	e = f + n
d:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	t = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8))) = Q
	w = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 8))) = R
	if l2 == 0 {
		goto a
	}
	x = b + s*24
	if l2 == x {
		goto a
	}
	y = x - l2
	if y == 0 {
		goto a
	}
	base.MemoryCopy(m, e+24, l2, y)
a:
	z = 0
	*I(p.Add(a, v(u(c))+4)) = z
	if b == z {
		A = s
		goto l
	}
	H = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, H*24)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+4))
	A = K
l:
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, v(u(l1))+4)) = A + 1
	B = c + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if C == 0 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	Fn9018(m, C, L*24)
	a = m.M
m:
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = N + (l2 - E)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	q = d << 3
o:
	h = q
	goto f
n:
	q = -1
	goto o
g:
	l = h
	goto h
i:
	g = k
	goto j
c:
	return
}
func Fn40639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, c, d, o, E, F, q, h, k, r, l, g, f, G, b, s i
	var n, e, t, w, x, y, z, H, K, A, B, C, L, N, O i
	var P, Q, R j
	D = m.G0
	c = D - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	if u(89478485-d) < u(o-d+1) {
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	F = base.I32_div_u_s(d<<3, i(5))
	h = F
f:
	k = o + 1
	if 89478486 <= u(k) {
		goto b
	}
	r = 89478485
	if u(h) < u(r) {
		goto g
	}
	l = r
h:
	if u(l) < u(k) {
		goto i
	}
	g = l
j:
	f = Fn40636(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = l1
	s = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		e = f
		goto d
	}
	if b == l2 {
		e = f
		goto d
	}
	n = l2 - b
	if n == 0 {
		goto k
	}
	base.MemoryCopy(m, f, b, n)
k:
	e = f + n
d:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	t = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8))) = Q
	w = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 8))) = R
	if l2 == 0 {
		goto a
	}
	x = b + s*24
	if l2 == x {
		goto a
	}
	y = x - l2
	if y == 0 {
		goto a
	}
	base.MemoryCopy(m, e+24, l2, y)
a:
	z = 0
	*I(p.Add(a, v(u(c))+4)) = z
	if b == z {
		A = s
		goto l
	}
	H = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, H*24)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+4))
	A = K
l:
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, v(u(l1))+4)) = A + 1
	B = c + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if C == 0 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	Fn9018(m, C, L*24)
	a = m.M
m:
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = N + (l2 - E)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	q = d << 3
o:
	h = q
	goto f
n:
	q = -1
	goto o
g:
	l = h
	goto h
i:
	g = k
	goto j
c:
	return
}
func Fn40790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, c, d, o, E, F, q, h, k, r, l, g, f, G, b, s i
	var n, e, t, w, x, y, z, H, K, A, B, C, L, N, O i
	var P, Q, R j
	D = m.G0
	c = D - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	if u(89478485-d) < u(o-d+1) {
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	F = base.I32_div_u_s(d<<3, i(5))
	h = F
f:
	k = o + 1
	if 89478486 <= u(k) {
		goto b
	}
	r = 89478485
	if u(h) < u(r) {
		goto g
	}
	l = r
h:
	if u(l) < u(k) {
		goto i
	}
	g = l
j:
	f = Fn40787(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = l1
	s = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		e = f
		goto d
	}
	if b == l2 {
		e = f
		goto d
	}
	n = l2 - b
	if n == 0 {
		goto k
	}
	base.MemoryCopy(m, f, b, n)
k:
	e = f + n
d:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	t = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8))) = Q
	w = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 8))) = R
	if l2 == 0 {
		goto a
	}
	x = b + s*24
	if l2 == x {
		goto a
	}
	y = x - l2
	if y == 0 {
		goto a
	}
	base.MemoryCopy(m, e+24, l2, y)
a:
	z = 0
	*I(p.Add(a, v(u(c))+4)) = z
	if b == z {
		A = s
		goto l
	}
	H = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, H*24)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+4))
	A = K
l:
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, v(u(l1))+4)) = A + 1
	B = c + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if C == 0 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	Fn9018(m, C, L*24)
	a = m.M
m:
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = N + (l2 - E)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	q = d << 3
o:
	h = q
	goto f
n:
	q = -1
	goto o
g:
	l = h
	goto h
i:
	g = k
	goto j
c:
	return
}
func Fn42028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, q, s, c, t, w, x, y, z, f, A, B, C, E, F i
	var G, H, K, L, N, O, g, o, P, k, Q, R, T, U, V, W i
	var X, Y i
	var Z, aa, ab, ac j
	var h, ad, l, n, ae, af, ag, ah, e, ai d
	_, _, _ = U, V, X
	r = m.G0
	b = r - 48
	m.G0 = b
	q = Fn9012(m, 312)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	c = Fn41958(m, q, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10897912
	w = base.AtomicLoad32_8u(m, i(0), i(18372576))
	if w&1 != 0 {
		goto d
	}
	x = Fn8947(m, 18372576)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372568, 8))) = 4603909380684499075
	Fn8949(m, 18372576)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = 1
	f = Fn9646(m, b+24, 1071258)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = Fn41899(m, l1, f, b+40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	O = m.G0
	g = O - 16
	m.G0 = g
	o = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(o) {
		goto j
	}
	if u(o) < 1044816030 {
		e = d(1)
		goto a
	}
	ad = Fn11982(m, h, d(0))
	a = m.M
	e = ad
a:
	m.G0 = g + 16
	*D(p.Add(a, v(u(c))+296)) = e
	if base.F64_ne(e, d(0)) != 0 {
		goto e
	}
	k = Fn41819(m, b+24, -22)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*J(p.Add(a, v(u(b))+16)) = 408021893345
	*I(p.Add(a, v(u(b))+12)) = 562825
	*I(p.Add(a, v(u(b))+8)) = 245596
	Fn41820(m, k, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, u(c))) = 10897540
	m.G0 = b + 48
	return c
i:
	ai = *D(p.Add(a, base.MemoryEA(m, 0, 18372568, 8)))
	*D(p.Add(a, v(u(c))+296)) = ai
	goto e
b:
	Y = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, q, 312)
	a = m.M
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
f:
	return 0
c:
	W = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	X = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto b
g:
	E = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto l
	}
	G = *I(p.Add(a, u(f)))
	H = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto c
j:
	if !(u(o) < 2146435072) {
		e = base.F64_sub(h, h)
		goto a
	}
	P = Fn11984(m, h, g)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	n = *D(p.Add(a, u(g)))
	switch P & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	ae = Fn11982(m, n, l)
	a = m.M
	e = ae
	goto a
o:
	ah = Fn11985(m, n, l, 1)
	a = m.M
	e = ah
	goto a
n:
	ag = Fn11982(m, n, l)
	a = m.M
	e = base.F64_neg(ag)
	goto a
m:
	af = Fn11985(m, n, l, 1)
	a = m.M
	e = base.F64_neg(af)
	goto a
k:
	T = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	U = Fn8971(m, k+8)
	a = m.M
	V = Fn8959(m, k)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto c
}
func Fn42602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, e, E, F, G, H, K, L, N, O, P, l, Q, R, T i
	var U, V, W, h, t, X, Y, k, w, Z i
	var aa, z, b, A, ab, n, o, ac, ad, ae, af, f, ag, q, r, ah d
	var ai, aj, ak, g, al, x, s, B, y d
	var am, an j
	_, _ = U, V
	C = m.G0
	c = C - 32
	m.G0 = c
	e = Fn9646(m, c+16, 341085)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	aa = Fn41896(m, l0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = aa
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto f
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
f:
	z = *D(p.Add(a, u(l2)))
	if base.F64_le(z, d(0)) == 0 {
		goto g
	}
	l = Fn41819(m, c+16, -30)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 382252089553
	*I(p.Add(a, v(u(c))+4)) = 564542
	*I(p.Add(a, u(c))) = 243558
	Fn41820(m, l, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
c:
	return
g:
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	A = base.F64_abs(b)
	if base.F64_lt(base.F64_abs(base.F64_add(A, d(-1.5707963267948966))), d(1e-10)) == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = base.F64_lt(b, d(0))
d:
	*J(p.Add(a, v(u(l1))+24)) = 0
	al = *D(p.Add(a, u(l1)))
	x = base.F64_div(z, al)
	*D(p.Add(a, v(u(l2))+40)) = x
	s = d(1)
	B = base.F64_div(s, x)
	*D(p.Add(a, v(u(l2))+56)) = B
	y = base.F64_add(x, s)
	*D(p.Add(a, v(u(l2))+24)) = y
	*D(p.Add(a, v(u(l2))+32)) = base.F64_div(s, y)
	*D(p.Add(a, v(u(l2))+48)) = base.F64_mul(B, base.F64_add(y, s))
	m.G0 = c + 32
	return
h:
	T = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 10891920
	U = Fn8971(m, l+8)
	a = m.M
	V = Fn8959(m, l)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto c
j:
	if base.F64_lt(A, d(1e-10)) != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	W = m.G0
	h = W - 16
	m.G0 = h
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto k
	}
	if u(t) < 1044816030 {
		f = d(1)
		goto a
	}
	ab = Fn11982(m, b, d(0))
	a = m.M
	f = ab
a:
	m.G0 = h + 16
	*D(p.Add(a, v(u(l2))+16)) = f
	Y = m.G0
	k = Y - 16
	m.G0 = k
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto l
	}
	if u(w) < 1045430272 {
		g = b
		goto b
	}
	ag = Fn11985(m, b, d(0), 0)
	a = m.M
	g = ag
b:
	m.G0 = k + 16
	*D(p.Add(a, v(u(l2))+8)) = g
	goto d
k:
	if !(u(t) < 2146435072) {
		f = base.F64_sub(b, b)
		goto a
	}
	X = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch X & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	ac = Fn11982(m, o, n)
	a = m.M
	f = ac
	goto a
o:
	af = Fn11985(m, o, n, 1)
	a = m.M
	f = af
	goto a
n:
	ae = Fn11982(m, o, n)
	a = m.M
	f = base.F64_neg(ae)
	goto a
m:
	ad = Fn11985(m, o, n, 1)
	a = m.M
	f = base.F64_neg(ad)
	goto a
l:
	if !(u(w) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	Z = Fn11984(m, b, k)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	r = *D(p.Add(a, u(k)))
	switch Z & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ah = Fn11985(m, r, q, 1)
	a = m.M
	g = ah
	goto b
r:
	ak = Fn11982(m, r, q)
	a = m.M
	g = base.F64_neg(ak)
	goto b
q:
	aj = Fn11985(m, r, q, 1)
	a = m.M
	g = base.F64_neg(aj)
	goto b
p:
	ai = Fn11982(m, r, q)
	a = m.M
	g = ai
	goto b
}
func Fn43773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, V, b, W, D, g, h, d, E, l, X, F, Y, G, H, n i
	var o, e, K, q, Z, L, aa, N, O, ab, ac, c, ad, ae, r, P i
	var af, s, Q, ag, t, R, f, S, w, T, x, ah, y, z, ai, A i
	var C, aj, ak, al, am, an, ao, ap i
	var aq j
	_, _, _, _ = ab, aj, am, ao
	U = 0
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	g = 1592
	h = U
	d = -40
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
	if g < l {
		goto b
	}
	if E+l <= g {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	F = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+(g-l)<<(uint(F)%32)+h<<(uint(F)%32))), 0, 4)))
	H = Y
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2+i(k[35]))), 0, 4)))
	o = 0
	e = -40
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if n < q {
		goto c
	}
	if K+q <= n {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	L = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(n-q)<<(uint(L)%32)+o<<(uint(L)%32))), 0, 4)))
	O = aa
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = O
	ab = Fn9424(m, l1, H, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = Fn9626(m, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	P = Fn64572(m, ae, 65536, r, r)
	a = m.M
	if P == r {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 2
i:
	af = *I(p.Add(a, u(c)))
	s = 0
	Q = Fn64572(m, af, 2, s, s)
	a = m.M
	if Q == s {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 10908
j:
	ag = *I(p.Add(a, u(c)))
	t = 0
	R = Fn64572(m, ag, 128, t, t)
	a = m.M
	if R == t {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 11468
k:
	f = 26
l:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[36]))), 0, 1))))
	if S == 47 {
		goto d
	}
	if S == 92 {
		goto d
	}
	w = -1
	T = f + w
	if T != w {
		f = T
		goto l
	}
	x = w
m:
	ah = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, ah, 64, y, y)
	a = m.M
	if z == y {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 25 - x
	*I(p.Add(a, u(z))) = x + 513228
n:
	ai = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, ai, 256, A, A)
	a = m.M
	if C == A {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 27
	*I(p.Add(a, u(C))) = 342420
o:
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, u(b))) = l1
	aj = Fn9627(m, c, 10908, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto p
	}
	ao = Fn9629(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.G0 = b + 48
	return
q:
	H = 433701
	goto f
b:
	G = d + 4
	if G != 0 {
		h = E + h
		d = G
		goto e
	}
	goto q
r:
	O = 433701
	goto h
c:
	N = e + 4
	if N != 0 {
		o = K + o
		e = N
		goto g
	}
	goto r
a:
	return
d:
	x = f
	goto m
p:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn9629(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn43781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, G, c, H, K, g, L, N, h, O, P, k, Q, R, e, l i
	var n, o, S, q, T, V, W, r, s, d, X, t, Y, Z, aa, ab i
	var w, ac, ad, x, y, ae, af, ag, z, ah, ai, A, aj, ak, C, D i
	var al, E, am, F, an i
	var ao, ap j
	_, _ = ab, ai
	f = 0
	G = m.G0
	c = G - 3472
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3468, 1))) = b(f)
	*I(p.Add(a, v(u(c))+3464)) = f
	*I(p.Add(a, v(u(c))+3460)) = 15060140
	*J(p.Add(a, v(u(c))+3452)) = 0
	H = Fn28764(m, c+3452, 1529625, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		E = 1
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 148, 4)))
	h = 0
	Fn26823(m, l1, c+3452, L, N, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if P != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	if Q != 3 {
		e = 0
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 600, 4)))
	e = R
e:
	l = 0
	if e == 1317 {
		goto f
	}
	n = e
g:
	if e == 1053 {
		goto h
	}
	o = n
i:
	q = o
j:
	T = Fn11009(m, c+3452)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+3456))
	r = 1
	s = 0
	d = Fn44047(m, c, l1, T, W, r, s, r, q, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = Fn43648(m, 18376512, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if t != 0 {
		goto k
	}
	Fn43740(m, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
k:
	ai = 11010312
	A = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A+-12)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 4))) = ak
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if C == 0 {
		goto l
	}
	Fn9058(m, C)
	a = m.M
l:
	*I(p.Add(a, u(d))) = 11011844
	D = *I(p.Add(a, v(u(d))+4))
	if D == 0 {
		goto m
	}
	al = i(*B(p.Add(a, v(u(d))+8)))
	if al != 1 {
		goto n
	}
	Fn9058(m, D)
	a = m.M
n:
	*I(p.Add(a, v(u(d))+4)) = 0
m:
	E = t
c:
	am = i(*B(p.Add(a, v(u(c))+3468)))
	if am != 1 {
		goto o
	}
	F = 0
	*I(p.Add(a, v(u(c))+3464)) = F
	*B(p.Add(a, v(u(c))+3468)) = b(F)
	an = *I(p.Add(a, v(u(c))+3452))
	Fn9058(m, an)
	a = m.M
o:
	m.G0 = c + 3472
	return E
a:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3468, 1))))
	if ag != 1 {
		goto p
	}
	z = 0
	*I(p.Add(a, v(u(c))+3464)) = z
	*B(p.Add(a, v(u(c))+3468)) = b(z)
	ah = *I(p.Add(a, v(u(c))+3452))
	Fn9058(m, ah)
	a = m.M
p:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	return 0
d:
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	q = S
	goto j
f:
	n = l
	goto g
h:
	o = l
	goto i
b:
	aa = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = 11010312
	w = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 4))) = ad
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if x == 0 {
		goto q
	}
	Fn9058(m, x)
	a = m.M
q:
	*I(p.Add(a, u(d))) = 11011844
	y = *I(p.Add(a, v(u(d))+4))
	if y == 0 {
		goto r
	}
	ae = i(*B(p.Add(a, v(u(d))+8)))
	if ae != 1 {
		goto s
	}
	Fn9058(m, y)
	a = m.M
s:
	*I(p.Add(a, v(u(d))+4)) = 0
r:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
}
func Fn44049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, X, Y, e, D, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, E i
	var f, aj, ak, al, am, c, g, k, F, an, ao, l, G, H, ap, K i
	var aq, ar, n, o, as, L, at, q, t, au, N, av, r, w, aw, O i
	var ax, h, x, ay, y, P, Q, az, s, z, R, aA, d, aB, S, aC i
	var A, aD, aE, T, aF, aG, C, U, V i
	var aH j
	W = m.G0
	X = Fn52688(m, l0+152, l1, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = e
	*I(p.Add(a, v(u(l0))+44)) = l0 + 240
	*I(p.Add(a, v(u(l0))+40)) = l0 + 192
	*I(p.Add(a, v(u(l0))+32)) = e
	*J(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	D = 1
	*B(p.Add(a, v(u(l0))+8)) = b(D)
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = 11001132
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11001236
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = e
	*I(p.Add(a, v(u(l0))+132)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 1))) = b(e)
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	*I(p.Add(a, v(u(l0))+16)) = Z & aa
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 234, 1))))
	if ab != D {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	*I(p.Add(a, v(u(l0))+136)) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	*I(p.Add(a, v(u(l0))+12)) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	af = *I(p.Add(a, v(u(l0))+332))
	ag = *I(p.Add(a, v(u(l0))+264))
	ah = *I(p.Add(a, v(u(l0))+272))
	ai = *I(p.Add(a, v(u(l0))+276))
	E = ae + af + ag + ah + ai + 5
	f = Fn52206(m, E, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+132)) = f
	if f != 0 {
		goto h
	}
	ak = *I(p.Add(a, v(u(l0))+40))
	C = ak
c:
	U = 0
	V = C
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 42, 1))) = b(U)
f:
	return l0
b:
	return 0
d:
	A = *I(p.Add(a, v(u(l0))+40))
	if d == 0 {
		C = A
		goto c
	}
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+-12)), 0, 4)))
	T = l0 + aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 92, 4)))
	if aF == 0 {
		C = A
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	U = base.B2i32(aG != 0)
	V = A
	goto i
g:
	aB = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if S == 0 {
		goto j
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if aC != 1 {
		goto k
	}
	Fn9058(m, S)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto b
h:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-12)), 0, 4)))
	c = l0 + am
	g = 0
	if f == g {
		d = g
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	F = *I(p.Add(a, v(u(c))+180))
	an = *I(p.Add(a, v(u(c))+112))
	ao = *I(p.Add(a, v(u(c))+120))
	l = *I(p.Add(a, v(u(c))+124))
	if u(E) < u(k+F+an+ao+l+4) {
		d = g
		goto a
	}
	if l == 0 {
		goto l
	}
	G = *I(p.Add(a, v(u(c))+136))
	if u(l) < u(G) {
		d = g
		goto a
	}
	H = *I(p.Add(a, v(u(c))+144))
	if u(l) < u(H) {
		d = g
		goto a
	}
	if l != G+H+1 {
		d = g
		goto a
	}
l:
	if k == 0 {
		n = f
		o = F
		goto m
	}
	if k == 0 {
		goto n
	}
	ap = *I(p.Add(a, v(u(c))+100))
	base.MemoryCopy(m, f, ap, k)
n:
	*I(p.Add(a, v(u(c))+100)) = f
	K = f + k
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aq)
	ar = *I(p.Add(a, v(u(c))+180))
	n = K + 1
	o = ar
m:
	if o == 0 {
		q = n
		goto o
	}
	if o == 0 {
		goto p
	}
	as = *I(p.Add(a, v(u(c))+104))
	base.MemoryCopy(m, n, as, o)
p:
	*I(p.Add(a, v(u(c))+104)) = n
	L = n + o
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(at)
	q = L + 1
o:
	t = *I(p.Add(a, v(u(c))+112))
	if t == 0 {
		r = q
		goto q
	}
	if t == 0 {
		goto r
	}
	au = *I(p.Add(a, v(u(c))+108))
	base.MemoryCopy(m, q, au, t)
r:
	*I(p.Add(a, v(u(c))+108)) = q
	N = q + t
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(av)
	r = N + 1
q:
	w = *I(p.Add(a, v(u(c))+120))
	if w == 0 {
		h = r
		goto s
	}
	if w == 0 {
		goto t
	}
	aw = *I(p.Add(a, v(u(c))+116))
	base.MemoryCopy(m, r, aw, w)
t:
	*I(p.Add(a, v(u(c))+116)) = r
	O = r + w
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(ax)
	h = O + 1
s:
	x = 1
	ay = *I(p.Add(a, v(u(c))+124))
	if ay == 0 {
		d = x
		goto a
	}
	y = *I(p.Add(a, v(u(c))+136))
	if y == 0 {
		s = h
		goto e
	}
	P = *I(p.Add(a, v(u(c))+96))
	if P == 0 {
		s = h
		goto e
	}
	if y == 0 {
		goto u
	}
	base.MemoryCopy(m, h, P, y)
u:
	*I(p.Add(a, v(u(c))+96)) = h
	Q = h + y
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(az)
	s = Q + 1
e:
	z = *I(p.Add(a, v(u(c))+144))
	if z == 0 {
		d = x
		goto a
	}
	R = *I(p.Add(a, v(u(c))+92))
	if R == 0 {
		d = x
		goto a
	}
	if z == 0 {
		goto v
	}
	base.MemoryCopy(m, s, R, z)
v:
	*I(p.Add(a, v(u(c))+92)) = s
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+z)), 0, 1))) = b(aA)
	d = x
a:
	goto d
	goto d
}
func Fn45017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, l, t, n, w, x, g, y, z, A, C, D, o, f, E i
	var F, G, K, L, N, q, c, O, e, P, Q i
	var R, r j
	_, _, _ = x, G, Q
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 409
	*I(p.Add(a, v(u(d))+8)) = 510618
	*I(p.Add(a, v(u(d))+4)) = 17711096
	l = 17711096
	t = i(*B(p.Add(a, base.MemoryEA(m, 17711096, 0, 1))))
	if t&15 != 0 {
		goto d
	}
	n = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if w == n {
		goto e
	}
d:
	x = Fn9547(m, l, 0)
	a = m.M
e:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(g)
	y = 1
	*B(p.Add(a, u(l0))) = b(y)
	z = i(*B(p.Add(a, v(u(l0))+2)))
	if z != 0 {
		o = g
		f = g
		goto f
	}
	A = Fn45000(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+32)))
	o = D
	f = A
f:
	if f != 0 {
		goto b
	}
	if o&1 != 0 {
		goto b
	}
	Fn45018(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	if f == 0 {
		goto g
	}
	L = 0
	*B(p.Add(a, u(l0))) = b(L)
c:
	Q = Fn9550(m, 17711096)
	a = m.M
	m.G0 = d + 16
	return f
a:
	F = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	G = Fn12971(m, d+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
h:
	return 0
g:
	N = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if O == 3 {
		goto i
	}
	goto c
j:
	P = 0
	*B(p.Add(a, v(u(q))+v(k[37]))) = b(P)
	goto c
i:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = e
	*I(p.Add(a, v(u(c))+588)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*H(p.Add(a, v(u(c))+68)) = h(e)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = r
	*I(p.Add(a, v(u(c))+72)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = e
	goto j
}
func Fn47871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, g, l, t, w, n, x, y, z, h, A, C, D i
	var E, F, G, H, K, L, N, f, O, o, P, Q, R, S, T, V i
	var W i
	var e, X, q, Y j
	_, _, _, _ = C, Q, T, W
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = e
	g = 1
	*B(p.Add(a, v(u(c))+8)) = b(g)
	*J(p.Add(a, u(c))) = e
	*B(p.Add(a, v(u(c))+32)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+44)) = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	n = l2 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	X = m.T0[y].(func(*base.Module, i) j)(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	h = Fn8999(m, l2, 11026596, 11066436, -2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14843952, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = q
	*J(p.Add(a, k[38])) = q + 1
	D = *I(p.Add(a, u(h)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	m.T0[E].(func(*base.Module, i))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = K
	Fn46882(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	f = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = f
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O&15 != 0 {
		goto c
	}
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if P == o {
		goto d
	}
c:
	Q = Fn9547(m, f, 0)
	a = m.M
d:
	Fn46870(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	W = Fn9550(m, f)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = Fn12971(m, d+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn47876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, g, l, t, w, n, x, y, z, h, A, C, D i
	var E, F, G, H, K, L, N, f, O, o, P, Q, R, S, T, V i
	var W i
	var e, X, q, Y j
	_, _, _, _ = C, Q, T, W
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = e
	g = 1
	*B(p.Add(a, v(u(c))+8)) = b(g)
	*J(p.Add(a, u(c))) = e
	*B(p.Add(a, v(u(c))+32)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+44)) = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	n = l2 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	X = m.T0[y].(func(*base.Module, i) j)(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	h = Fn8999(m, l2, 11026636, 11066436, -2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14843960, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = q
	*J(p.Add(a, k[39])) = q + 1
	D = *I(p.Add(a, u(h)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	m.T0[E].(func(*base.Module, i))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = K
	Fn46896(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	f = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = f
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O&15 != 0 {
		goto c
	}
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if P == o {
		goto d
	}
c:
	Q = Fn9547(m, f, 0)
	a = m.M
d:
	Fn46888(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	W = Fn9550(m, f)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = Fn12971(m, d+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn47882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, h, l, t, w, x, n, y, z, A, f, C, D i
	var E, F, G, H, K, L, N, O, e, P, o, Q, R, S, T, V i
	var W, X i
	var g, Y, q, Z j
	_, _, _, _ = D, R, V, X
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 88)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	h = 1
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*J(p.Add(a, u(c))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	l = 40
	base.MemoryFill(m, c+l, i(0), l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	t = 1
	*B(p.Add(a, v(u(c))+80)) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-48)), 0, 4)))
	n = l2 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Y = m.T0[z].(func(*base.Module, i) j)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if Y != -1 {
		goto b
	}
	f = Fn8999(m, l2, 11027088, 11066436, -2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14843968, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = q
	*J(p.Add(a, k[40])) = q + 1
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 76, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = L
	Fn46948(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = e
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if P&15 != 0 {
		goto c
	}
	o = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if Q == o {
		goto d
	}
c:
	R = Fn9547(m, e, 0)
	a = m.M
d:
	Fn46939(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	X = Fn9550(m, e)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	V = Fn12971(m, d+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn47888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, h, l, t, w, x, n, y, z, A, f, C, D i
	var E, F, G, H, K, L, N, O, e, P, o, Q, R, S, T, V i
	var W, X i
	var g, Y, q, Z j
	_, _, _, _ = D, R, V, X
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 88)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	h = 1
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*J(p.Add(a, u(c))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	l = 40
	base.MemoryFill(m, c+l, i(0), l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	t = 1
	*B(p.Add(a, v(u(c))+80)) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-48)), 0, 4)))
	n = l2 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Y = m.T0[z].(func(*base.Module, i) j)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if Y != -1 {
		goto b
	}
	f = Fn8999(m, l2, 11026676, 11066436, -2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14843976, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = q
	*J(p.Add(a, k[41])) = q + 1
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 276, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = L
	Fn47018(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = e
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if P&15 != 0 {
		goto c
	}
	o = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if Q == o {
		goto d
	}
c:
	R = Fn9547(m, e, 0)
	a = m.M
d:
	Fn47006(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	X = Fn9550(m, e)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	V = Fn12971(m, d+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn47894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, g, l, t, w, n, x, y, z, h, A, C, D i
	var E, F, G, H, K, L, N, f, O, o, P, Q, R, S, T, V i
	var W i
	var e, X, q, Y j
	_, _, _, _ = C, Q, T, W
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = e
	g = 1
	*B(p.Add(a, v(u(c))+8)) = b(g)
	*J(p.Add(a, u(c))) = e
	*B(p.Add(a, v(u(c))+32)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+44)) = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	n = l2 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	X = m.T0[y].(func(*base.Module, i) j)(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	h = Fn8999(m, l2, 11026712, 11066436, -2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14844032, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = q
	*J(p.Add(a, k[42])) = q + 1
	D = *I(p.Add(a, u(h)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	m.T0[E].(func(*base.Module, i))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = K
	Fn47066(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	f = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = f
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O&15 != 0 {
		goto c
	}
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if P == o {
		goto d
	}
c:
	Q = Fn9547(m, f, 0)
	a = m.M
d:
	Fn47059(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	W = Fn9550(m, f)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = Fn12971(m, d+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn47900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, d, c, r, h, s, t, w, l, x, y, z, f, A, C, D i
	var E, F, G, H, K, L, N, e, O, n, P, Q, R, S, T, V i
	var W i
	var g, X, o, Y j
	_, _, _, _ = C, Q, T, W
	q = m.G0
	d = q - 16
	m.G0 = d
	c = Fn9012(m, 104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	h = 1
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*J(p.Add(a, u(c))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	base.MemoryFill(m, c+40, i(0), i(56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027920
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11026808
	s = 1
	*B(p.Add(a, v(u(c))+96)) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	l = l2 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	X = m.T0[y].(func(*base.Module, i) j)(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	f = Fn8999(m, l2, 11026760, 11066436, -2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 14843984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = o
	*J(p.Add(a, k[43])) = o + 1
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	m.T0[E].(func(*base.Module, i))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 196, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = K
	Fn47035(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = e
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if O&15 != 0 {
		goto c
	}
	n = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if P == n {
		goto d
	}
c:
	Q = Fn9547(m, e, 0)
	a = m.M
d:
	Fn47027(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	W = Fn9550(m, e)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = Fn12971(m, d+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn47908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, h, l, t, w, x, n, y, z, A, f, C, D i
	var E, F, G, H, K, L, N, O, e, P, o, Q, R, S, T, V i
	var W, X i
	var g, Y, q, Z j
	_, _, _, _ = D, R, V, X
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 88)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	h = 1
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*J(p.Add(a, u(c))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	l = 40
	base.MemoryFill(m, c+l, i(0), l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	t = 1
	*B(p.Add(a, v(u(c))+80)) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-48)), 0, 4)))
	n = l2 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Y = m.T0[z].(func(*base.Module, i) j)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if Y != -1 {
		goto b
	}
	f = Fn8999(m, l2, 11023136, 11066436, -2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14844008, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = q
	*J(p.Add(a, k[44])) = q + 1
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 144, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = L
	Fn46910(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = e
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if P&15 != 0 {
		goto c
	}
	o = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if Q == o {
		goto d
	}
c:
	R = Fn9547(m, e, 0)
	a = m.M
d:
	Fn46878(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	X = Fn9550(m, e)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	V = Fn12971(m, d+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn47913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, h, l, t, w, x, n, y, z, A, f, C, D i
	var E, F, G, H, K, L, N, O, e, P, o, Q, R, S, T, V i
	var W, X i
	var g, Y, q, Z j
	_, _, _, _ = D, R, V, X
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 88)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	h = 1
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*J(p.Add(a, u(c))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	l = 40
	base.MemoryFill(m, c+l, i(0), l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	t = 1
	*B(p.Add(a, v(u(c))+80)) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-48)), 0, 4)))
	n = l2 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Y = m.T0[z].(func(*base.Module, i) j)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if Y != -1 {
		goto b
	}
	f = Fn8999(m, l2, 11027184, 11066436, -2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14844016, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = q
	*J(p.Add(a, k[45])) = q + 1
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 192, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = L
	Fn46927(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = e
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if P&15 != 0 {
		goto c
	}
	o = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if Q == o {
		goto d
	}
c:
	R = Fn9547(m, e, 0)
	a = m.M
d:
	Fn46920(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	X = Fn9550(m, e)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	V = Fn12971(m, d+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn47917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, c, s, g, l, t, w, n, x, y, z, h, A, C, D i
	var E, F, G, H, K, L, N, f, O, o, P, Q, R, S, T, V i
	var W i
	var e, X, q, Y j
	_, _, _, _ = C, Q, T, W
	r = m.G0
	d = r - 16
	m.G0 = d
	c = Fn9012(m, 72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = e
	g = 1
	*B(p.Add(a, v(u(c))+8)) = b(g)
	*J(p.Add(a, u(c))) = e
	*B(p.Add(a, v(u(c))+32)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+44)) = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	n = l2 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	X = m.T0[y].(func(*base.Module, i) j)(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	h = Fn8999(m, l2, 11023176, 11066436, -2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14844024, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = q
	*J(p.Add(a, k[46])) = q + 1
	D = *I(p.Add(a, u(h)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	m.T0[E].(func(*base.Module, i))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = K
	Fn46986(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	f = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = f
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O&15 != 0 {
		goto c
	}
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if P == o {
		goto d
	}
c:
	Q = Fn9547(m, f, 0)
	a = m.M
d:
	Fn46972(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	W = Fn9550(m, f)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
e:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = Fn12971(m, d+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn49439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A j
	var C, D, c, l, E, F, G, H, J, K, L, N, f, q, O, P i
	var Q, R, r, S, T, V, W, X, d, n, Y, Z, aa, ab, ac, ad i
	var ae, af, g, s, ag, ah, ai, aj, t, ak, al, w, am, an, ao, ap i
	var aq, e, o, ar, as, at, au, av, aw, ax, ay, h, x, az, aA, aB i
	var aC, aD, aE, k i
	y = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l == 0 {
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	G = E & (F ^ -1)
	*B(p.Add(a, u(l))) = b(G)
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	f = K
c:
	q = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, f, y, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		k = q
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 60, 4)))
	z = m.T0[T].(func(*base.Module, i) j)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if n == 0 {
		goto g
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	aa = Y & (Z ^ -1)
	*B(p.Add(a, u(n))) = b(aa)
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	g = ad
d:
	s = 1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, j, i) i)(m, g, z, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		k = s
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+-48)), 0, 4)))
	w = t + al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	A = m.T0[an].(func(*base.Module, i) j)(m, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if o == 0 {
		goto h
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	at = ar & (as ^ -1)
	*B(p.Add(a, u(o))) = b(at)
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	h = aw
e:
	x = 1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, h, A, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		k = x
		goto b
	}
	aD = Fn47988(m, l1, 3, l0+20, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = aD
b:
	return k
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if L != 1 {
		f = c
		goto c
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(N)
	f = c
	goto c
a:
	return 0
g:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ae != 1 {
		g = d
		goto d
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(af)
	g = d
	goto d
h:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ax != 1 {
		h = e
		goto e
	}
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ay)
	h = e
	goto e
}
func Fn50316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, k, l, n, o, q, d, r, e, s, f, t, w, x i
	var y, g, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, T i
	var U, V j
	_, _, _, _, _ = r, x, D, P, R
	h = m.G0
	b = h - 192
	m.G0 = b
	c = Fn23158(m, b+40)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	Fn50485(m, l0, b+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9639(m, c+8, 1509659, 20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+24))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = b + 24
d:
	s = *I(p.Add(a, v(u(b))+28))
	if d < 0 {
		goto e
	}
	f = d
f:
	t = Fn9639(m, n, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9639(m, t, 1509310, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 12
	Fn23159(m, b+g, c+g, b+191)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(l1)))
	Fn9058(m, G)
	a = m.M
g:
	V = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l1))) = V
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = H
	K = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, L)
	a = m.M
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	N = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, O)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	P = Fn8423(m, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn8075(m, c+64)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 192
		return
	}
b:
	return
a:
	A = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, C)
	a = m.M
j:
	D = Fn23160(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
c:
	e = q
	goto d
e:
	f = s
	goto f
}
func Fn52057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, G, c, r, H, s, h, t, J, K, L, w, N, j, x i
	var O, e, P, y, Q, z, f, R, S, T, V, A, k, W, C, D i
	var X, E, Y, Z, aa, ab, ac, ad, ae, l, n, af, ag, o, q, ah i
	var F d
	_ = ag
	g = -1
	b = Fn52050(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		o = g
		goto c
	}
	c = b + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if r == 0 {
		goto e
	}
	m.T0[r].(func(*base.Module, i, i))(m, c, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	h = b + 12
	t = *I(p.Add(a, v(u(l0))+80))
	if t == 0 {
		goto f
	}
	J = m.T0[t].(func(*base.Module, i, i) i)(m, c, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = J
	x = L
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = j
	O = *I(p.Add(a, v(u(l0))+88))
	e = m.T0[O].(func(*base.Module, i, i, i) i)(m, l0, j, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = e & 2147483647
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	z = base.I32_rem_s(y, Q)
	f = Fn52052(m, l0, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		q = g
		goto b
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if S != 0 {
		goto h
	}
	T = Fn52058(m, l0, f, z, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 0 {
		q = g
		goto b
	}
h:
	A = 1
	k = 255
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e&k)), 11140576, 1))))
	C = 24
	D = 8
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>(uint(D)%32))&k)), 11140576, 1))))
	E = 16
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>(uint(E)%32))&k)), 11140576, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>(uint(C)%32)))), 11140576, 1))))
	*I(p.Add(a, v(u(b))+4)) = W<<(uint(C)%32) | X<<(uint(E)%32) | Y<<(uint(D)%32) | Z | A
	aa = *I(p.Add(a, v(u(l0))+92))
	ab = *I(p.Add(a, v(u(l0))+84))
	ac = *I(p.Add(a, v(u(l0))+108))
	ad = Fn52059(m, f, aa, ab, b, l1, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		q = A
		goto b
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	n = 0
	af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(116), 4))), base.Ui32(i(1))))
	F = d(1)
	if base.F64_gt(base.F64_div(base.F64_add(base.F64_convert_i32_s(af), F), base.F64_convert_i32_s(l)), F) == n {
		o = n
		goto c
	}
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(l), base.Ui32(l<<1)))
	o = n
c:
	return o
b:
	Fn52047(m, l1, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return q
	}
a:
	return 0
e:
	s = *I(p.Add(a, v(u(l0))+104))
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, c, l2, s)
	goto d
f:
	w = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = w
	N = *I(p.Add(a, v(u(l0))+96))
	j = c + N
	x = w
	goto g
}
func Fn52105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var X u
	a := m.M
	var A, Y, C, Z, aa, ab, ac, ad, D, ae, E, af, F, c, h, f i
	var ag, ah, k, ai, G, aj, H, l, g, ak, al, am, an, K, L, n i
	var b, N, o, O, q, P, Q, ao, d, ap, R, aq, ar, as, r, s i
	var at, S, au, av, aw, t, w, ax, T, ay, az, aA, x, aB, e, aC i
	var aD, aE, y, z, aF, aG, aH i
	var V, W, aI, aJ, aK, aL, aM, aN, aO, aP j
	_, _, _, _ = aa, as, aD, aG
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if A == 0 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	C = Y | 8
	*I(p.Add(a, v(u(l2))+44)) = C
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if Z == 0 {
		D = C
		goto g
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4))) = l1
	aa = Fn9520(m, l1, l0+112, 0)
	a = m.M
	*I(p.Add(a, v(u(l2))+64)) = 0
	ab = *I(p.Add(a, v(u(l2))+16))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	if ac != 0 {
		goto h
	}
	ad = *I(p.Add(a, v(u(l2))+44))
	D = ad
g:
	*I(p.Add(a, v(u(l2))+44)) = D & -9
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	E = ae + -1
	*I(p.Add(a, v(u(l2))+28)) = E
	if E != 0 {
		goto a
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 1))))
	if af&1 != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if F == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l2))+52)) = F + -1
i:
	Fn52110(m, l0, l2, 0, 0)
	a = m.M
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = V
	W = V + 1
	*J(p.Add(a, v(u(l0))+32)) = W
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if c == 0 {
		goto a
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	aJ = *J(p.Add(a, v(u(l0))+24))
	if v(W-aI) <= v(aJ) {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	if h != c {
		goto j
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
b:
	k = 0
	*I(p.Add(a, u(c))) = k
	Fn52110(m, l0, c, k, k)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+48))
	if ai == 1 {
		goto a
	}
	G = 1
	*I(p.Add(a, v(u(c))+48)) = G
	aj = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = aj + G
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if H&128 != 0 {
		goto c
	}
	if H&1 != 0 {
		goto k
	}
	l = *I(p.Add(a, u(l2)))
	if l != l2 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
d:
	*I(p.Add(a, u(l2))) = 0
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if am != 1 {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = an + -1
m:
	K = 0
	*I(p.Add(a, v(u(l2))+48)) = K
	L = *I(p.Add(a, v(u(l2))+12))
	n = *I(p.Add(a, v(u(l2))+8))
	if n == K {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = L
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = n
	b = *I(p.Add(a, v(u(l2))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = o
	if o == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = N
o:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = O
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if q == O {
		goto p
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 60, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ao
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aK
	d = P
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ar = *I(p.Add(a, v(u(b))+12))
	if aq != ar {
		goto e
	}
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aM = *J(p.Add(a, v(u(b))+16))
	if aL != aM {
		goto e
	}
	as = Fn9517(m, d)
	a = m.M
	r = *I(p.Add(a, v(u(d))+52))
	if r != d {
		goto r
	}
	S = 0
s:
	*I(p.Add(a, v(u(l0))+148)) = S
t:
	*I(p.Add(a, v(u(d))+52)) = 0
e:
	if d != q {
		d = ap
		goto q
	}
	au = *I(p.Add(a, v(u(l0))+80))
	av = *I(p.Add(a, v(u(l0))+40))
	aw = *I(p.Add(a, v(u(b))+12))
	aN = *J(p.Add(a, v(u(b))+16))
	aO = j(*U(p.Add(a, v(u(l0))+8)))
	aP = base.I64_div_u_s(aN, aO)
	t = au + (av+-1)&(aw+base.I32_wrap_i64(aP))<<2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = b
u:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(t))) = b
v:
	T = 0
	*I(p.Add(a, v(u(l2))+16)) = T
	*J(p.Add(a, v(u(l2))+40)) = 0
	ay = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l2))+36)) = ay
	az = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = l2
	*I(p.Add(a, u(l2))) = az
	aA = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = aA + 1
	x = *I(p.Add(a, v(u(l2))+24))
	if x == T {
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	e = aB
w:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aC != 0 {
		goto x
	}
	aD = Fn9521(m, e, 1)
	a = m.M
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	*I(p.Add(a, v(u(e))+52)) = 0
	if e != x {
		e = aH
		goto w
	}
	*I(p.Add(a, v(u(l2))+24)) = 0
c:
	return
j:
	f = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = f
	ag = *I(p.Add(a, v(u(l0))+104))
	if ag != c {
		goto z
	}
	*I(p.Add(a, v(u(l0))+104)) = f
z:
	ah = *I(p.Add(a, v(u(l0))+108))
	if ah != c {
		goto b
	}
	*I(p.Add(a, v(u(l0))+108)) = f
	goto b
l:
	g = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = g
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ak != l2 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+104)) = g
A:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if al != l2 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+108)) = g
	goto d
p:
	ax = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, u(b))) = ax
	*I(p.Add(a, v(u(l0))+88)) = b
	goto v
r:
	s = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4))) = s
	at = *I(p.Add(a, v(u(l0))+148))
	if at != d {
		goto t
	}
	S = s + -52
	goto s
x:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aE == 0 {
		goto B
	}
	y = e + 8
C:
	X++
	if X&16383 == 0 {
		base.SpinRelax()
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(z), base.Ui32(z+1)))
	if z != aF {
		goto C
	}
	aG = Fn9368(m, y, 1)
	a = m.M
B:
	goto y
}
func Fn52549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, H, b, k, q, g, r, l, K, f, s, t, w, L, N, c i
	var O, P, x, y, z, Q, h, A, C, R, D, d, T, U, n, V i
	var W, X, Y, Z, E, aa, ab, ac, ad, ae, af, F, G, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, e i
	var at, au, av, aw j
	_, _ = K, am
	o = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	k = 1
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if q == o {
		c = o
		goto b
	}
	g = q
	r = 18402932
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	K = base.B2i32(u(l) < u(l1))
	if u(l) < u(l1) {
		goto f
	}
	f = g
g:
	if u(l) < u(l1) {
		goto h
	}
	s = 0
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+s)), 0, 4)))
	if t != 0 {
		g = t
		r = f
		goto e
	}
	w = 0
	if f == 18402932 {
		c = w
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(l1) < u(L) {
		c = w
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	c = N
b:
	if c == 0 {
		e = k
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if P < 0 {
		goto j
	}
	x = c + 52
k:
	y = 46
	z = Fn9470(m, x, y)
	a = m.M
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if Q == y {
		goto l
	}
	h = 0
m:
	if h == 0 {
		e = k
		goto a
	}
	A = 46
	C = Fn9470(m, l0, A)
	a = m.M
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if R == A {
		goto n
	}
	D = 0
o:
	if D != 0 {
		e = k
		goto a
	}
	d = Fn9646(m, b+4, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = Fn9478(m, h)
	a = m.M
	n = Fn7953(m, d, h, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto p
	}
	E = n + 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	au = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = au
	*J(p.Add(a, u(n))) = 0
	*I(p.Add(a, u(E))) = 0
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ab {
		goto q
	}
	ac = *I(p.Add(a, u(d)))
	ad = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
q:
	ae = *I(p.Add(a, v(u(b))+16))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if af < 0 {
		goto r
	}
	F = b + 16
s:
	G = Fn52538(m, F, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto t
	}
	aq = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aq {
		e = G
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+16))
	as = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ar, as&2147483647)
	a = m.M
	e = G
a:
	m.G0 = b + 32
	return e
f:
	f = r
	goto g
h:
	s = 4
	goto i
j:
	x = O
	goto k
l:
	h = z
	goto m
n:
	D = C
	goto o
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	if al == 0 {
		goto v
	}
	m.ExcPending = 1
	goto d
p:
	W = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < X {
		goto w
	}
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto c
t:
	ah = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ai {
		goto x
	}
	aj = *I(p.Add(a, v(u(b))+16))
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto c
r:
	F = ae
	goto s
v:
	m.G0 = b
	am = Fn9042(m, i(aw))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	e = 1
	goto a
u:
	return 0
}
func Fn53034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, ah, ai, aj, ak, y, z, E, F, G, H, K, L, N, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, O, aA i
	var j, e, P, aB, l, Q, R, n, aC, o, S, T, q, aD, r, U i
	var V, W, s, aE, X, f, c, d, aF, t, A, aG, Y, Z, aa, C i
	var D, w, g, h, x, ab, aH, ac, ad, ae, aI, af i
	ag = m.G0
	b = ag - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 26848306293272169
	ah = Fn27197(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto l
	}
	*I(p.Add(a, u(b))) = l1
	Fn52179(m, 3119, 1247323, 0, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
m:
	af = 140
n:
	m.G0 = b + 48
	return base.B2i32(af == 0)
l:
	ak = Fn9478(m, l1)
	a = m.M
	if u(ak) < 7 {
		goto f
	}
	y = l1
	z = b + 40
	E = 7
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if F != G {
		goto p
	}
	H = 1
	K = E + -1
	if K != 0 {
		y = y + H
		z = z + H
		E = K
		goto o
	}
	L = 0
q:
	if L != 0 {
		goto f
	}
	N = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
	am = Fn9471(m, l1, al)
	a = m.M
	if am == N {
		goto g
	}
	an = 0
	ao = *I(p.Add(a, k[47]))
	ap = Fn9471(m, l1, ao)
	a = m.M
	if ap == an {
		goto g
	}
	aq = Fn9471(m, l1, 22293)
	a = m.M
	if aq != 0 {
		goto r
	}
g:
	if l0 == -1 {
		j = N
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn52179(m, 3119, 1278793, 0, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
h:
	j = 140
d:
	e = Fn9478(m, l1)
	a = m.M
	P = 0
	if l1&3 == P {
		goto i
	}
	if e == 0 {
		goto i
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aB != 47 {
		goto s
	}
	g = l1
	h = e
c:
	x = g
	ab = h
t:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aH != 47 {
		goto u
	}
	ad = x
v:
	if ad == 0 {
		af = j
		goto n
	}
	ae = 0
	Fn52179(m, 3119, 1407036, ae, ae)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto m
	}
b:
	return 0
f:
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 14853780, 4)))
	az = Fn9471(m, l1, ay)
	a = m.M
	if az|l0&-5 != 0 {
		j = ax
		goto d
	}
	O = 0
	Fn52179(m, 3119, 1278837, O, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto h
p:
	L = F - G
	goto q
r:
	switch l0 + -9 {
	case 0:
		j = 0
		goto d
	case 1:
		goto w
	default:
	}
j:
	*I(p.Add(a, v(u(b))+32)) = b + 40
	Fn52179(m, 3119, 1313180, 0, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto h
w:
	as = Fn9471(m, l1, 1074876)
	a = m.M
	if as == 0 {
		goto j
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 14853768, 4)))
	av = Fn9471(m, l1, au)
	a = m.M
	if av != 0 {
		j = at
		goto d
	}
	goto j
e:
	ad = 0
	goto v
a:
	if f == 0 {
		goto e
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aF == 47 {
		D = c
		w = d
		goto k
	}
	if u(d) < 4 {
		D = c
		w = d
		goto k
	}
	t = c
	A = d
x:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = aG ^ 791621423
	Z = -2139062144
	if (16843008-Y|Y)&Z != Z {
		g = t
		h = A
		goto c
	}
	aa = t + 4
	C = A + -4
	if 3 < u(C) {
		t = aa
		A = C
		goto x
	}
	D = aa
	w = C
k:
	if w == 0 {
		goto e
	}
	g = D
	h = w
	goto c
i:
	f = base.B2i32(e != P)
	c = l1
	d = e
	goto a
s:
	l = e + -1
	Q = 0
	R = base.B2i32(l != Q)
	n = l1 + 1
	if n&3 == Q {
		f = R
		c = n
		d = l
		goto a
	}
	if l == 0 {
		f = R
		c = n
		d = l
		goto a
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aC == 47 {
		g = n
		h = l
		goto c
	}
	o = e + -2
	S = 0
	T = base.B2i32(o != S)
	q = l1 + 2
	if q&3 == S {
		f = T
		c = q
		d = o
		goto a
	}
	if o == 0 {
		f = T
		c = q
		d = o
		goto a
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aD == 47 {
		g = q
		h = o
		goto c
	}
	r = e + -3
	U = 0
	V = base.B2i32(r != U)
	W = 3
	s = l1 + W
	if s&W == U {
		f = V
		c = s
		d = r
		goto a
	}
	if r == 0 {
		f = V
		c = s
		d = r
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aE == 47 {
		g = s
		h = r
		goto c
	}
	X = e + -4
	f = base.B2i32(X != 0)
	c = l1 + 4
	d = X
	goto a
u:
	ac = ab + -1
	if ac != 0 {
		x = x + 1
		ab = ac
		goto t
	}
	goto e
	goto e
}
func Fn53144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, l, z, T, U, V, W, X i
	var Y, Z, aa, ab, ac, c, A, C, ad, D, E, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap i
	var aq, ar, as j
	_, _, _, _ = U, ad, ae, al
	F = m.G0
	b = F - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294980550
	d = 13254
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
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = P
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	Q = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(Q+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ad = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	ae = Fn9639(m, n, D, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, v(u(b))+16))
	ap = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
l:
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[48]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ak = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn15421(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	T = Fn9478(m, z)
	a = m.M
	U = Fn7953(m, b+16, z, T)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		aa = *I(p.Add(a, v(u(b))+20))
		ab = *I(p.Add(a, v(u(b))+16))
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ac
		A = aa
		C = ab
		goto f
	}
	W = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < X {
		goto q
	}
	Y = *I(p.Add(a, v(u(b))+16))
	Z = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
k:
	ag = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ah {
		goto r
	}
	ai = *I(p.Add(a, v(u(b))+16))
	aj = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ag)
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
func Fn53290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, f, t, g, w, x, h, y, l, z, A, B, b, C, n i
	var c, o, q, D, E, F, G, H i
	var d, e j
	Fn57542(m, l0, 0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+20, 1, 4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	f = base.I32_wrap_i64(d)
	if 163208757247 < v(d) {
		goto b
	}
	if f != -1 {
		goto c
	}
b:
	t = *I(p.Add(a, k[49]))
	g = l0 + 8
	if u((t+-1)&g) <= 37 {
		goto d
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn57541(m, l0+12, base.I32_wrap_i64(j(v(d)>>32)), 2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *J(p.Add(a, k[50]))
	h = base.I32_wrap_i64(e)
	if 163208757247 < v(e) {
		goto e
	}
	if h != -1 {
		goto f
	}
e:
	y = *I(p.Add(a, k[49]))
	l = l0 + 14
	if u((y+-1)&l) <= 37 {
		goto g
	}
	Fn57541(m, l, h, 4, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn57541(m, l0+18, base.I32_wrap_i64(j(v(e)>>32)), 2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, k[49]))
	if 4194304 < u(B) {
		goto h
	}
	b = 24
i:
	Fn57541(m, l0+b, -1, 4, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = b + 4
	c = *I(p.Add(a, k[49]))
	if u(c) < 32769 {
		goto j
	}
	o = 4194304
k:
	if u(c) < 16385 {
		goto l
	}
	q = o
m:
	D = base.I32_div_u_s(q, c)
	if u(n) < u(i(u(D<<1+7)>>3)+24) {
		b = n
		goto i
	}
h:
	return
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = 2097152
	goto k
l:
	q = 1048576
	goto m
}
func Fn53890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, e, f, z, A, C, D j
	var E, F, g, h, G, H, c, K, L, l, N, O, P, n, o, Q i
	var q, r, R, S, T, s, W, X, t, w, Y, Z, d, aa, ab, ac i
	var ad, ae, af, ag, ah i
	_, _, _ = A, N, af
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(336), 8)))))
	if x == 0 {
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if E&128 != 0 {
		goto g
	}
	Fn52872(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	g = 0
	if l2 == g {
		c = g
		goto c
	}
	h = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 62, 1))))
	if G&64 == h {
		c = h
		goto c
	}
	y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(336), 8)))))
	if y != 1 {
		c = 0
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	c = base.B2i32(H != 0)
c:
	K = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if L&16 == K {
		goto e
	}
	l = 0
	N = 18427480
	e = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(18427480), 8)))))
	f = e + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l, i(18427480), 8))), v(f))
	z = *J(p.Add(a, base.MemoryEA(m, 0, 18427496, 8)))
	if z < e {
		goto e
	}
	*J(p.Add(a, k[51])) = f
e:
	A = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l0, i(336), 8))), base.Ui64(j(1))))
	O = i(*B(p.Add(a, v(u(l0))+49)))
	if O&128 != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+20))
	n = 47
	o = Fn9470(m, P, n)
	a = m.M
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if Q == n {
		goto h
	}
	q = 0
i:
	if q == 0 {
		goto b
	}
	C = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(336), 8)))))
	if C != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if r&2 != 0 {
		goto j
	}
	if r&4 != 0 {
		goto b
	}
	R = 0
	S = i(*B(p.Add(a, k[52])))
	if S&1 == R {
		goto b
	}
j:
	Fn53886(m, l0, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(l0))+212)))
	if s&1 == 0 {
		goto k
	}
	W = s & 254
	*B(p.Add(a, v(u(l0))+212)) = b(W)
k:
	Fn53889(m, l0, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	t = 1
	if c&(l1^t) != t {
		goto l
	}
	w = 0
	D = *J(p.Add(a, v(u(l0))+8))
	Fn53891(m, w, D, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	Z = i(*B(p.Add(a, v(u(l0))+49)))
	if Z&128 != 0 {
		goto d
	}
	d = *I(p.Add(a, u(l0)))
	aa = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aa))
	ab = base.AtomicLoad32_8u(m, d, i(28))
	if ab != 1 {
		goto d
	}
	ac = 0
	base.AtomicStore32_8(m, d, i(28), ac)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ag + 1
d:
	return
f:
	Fn58989(m, 1084684, 505635, 496)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	q = o
	goto i
}
func Fn54374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, g, L, N, h, O, e, P, Q, R, j, T, l, V, n, o i
	var b, W, X, Y, q, Z, aa, ab, r, ac, ad, ae, d, af, ag, ah i
	var s, t, w, ai, x, y, z, aj, ak, al, am, an, ao, A, C, ap i
	var f, aq, ar, D, as, E, at, F, G, au, av, aw, J, ax, ay, c i
	_ = ah
	K = 0
	g = l3 + -3
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if h == K {
		goto f
	}
	O = i(*H(p.Add(a, v(u(l0))+4)))
	e = *I(p.Add(a, u(l0)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	Q = i(*B(p.Add(a, v(u(e))+42)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if R&64 != 0 {
		goto g
	}
	j = 2
h:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 2))))
	if T != 0 {
		goto i
	}
	l = j
j:
	V = i(*H(p.Add(a, v(u(l0))+6)))
	n = (P|Q<<8&32512+-2)*l + V*20
	if l4 != 0 {
		goto k
	}
	o = n
l:
	if u(g+O+o) < u(i(512)<<(uint(h)%32)) {
		c = 1
		goto a
	}
f:
	b = (0 - L) & N
	W = i(*B(p.Add(a, v(u(l0))+8)))
	if W != 0 {
		goto m
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))))
	if X == 0 {
		goto b
	}
m:
	if l4 == 0 {
		goto c
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 2))))
	if Y != 0 {
		goto c
	}
	q = 0
	Z = i(*B(p.Add(a, v(u(b))+40)))
	aa = i(*B(p.Add(a, v(u(b))+41)))
	ab = i(*S(p.Add(a, v(u(b))+42)))
	if ab < q {
		goto n
	}
	r = -125
o:
	ac = i(*B(p.Add(a, v(u(b))+46)))
	ad = i(*B(p.Add(a, v(u(b))+47)))
	ae = m.G0
	d = ae - 16
	af = *I(p.Add(a, k[55]))
	if af != 0 {
		goto p
	}
	z = 14870640
q:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if u(aj) <= u(Z<<8|aa+l3+r-(ac<<8|ad)) {
		c = q
		goto a
	}
c:
	ak = 0
	al = *I(p.Add(a, k[54]))
	am = Fn54463(m, ak, al, l1, l2, l5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	A = ao & 64
	if am == 0 {
		goto e
	}
	C = i(*B(p.Add(a, v(u(l0))+9)))
	if C == 0 {
		goto e
	}
	ap = i(*H(p.Add(a, v(u(l0))+4)))
	f = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 43, 1))))
	ar = i(*B(p.Add(a, v(u(f))+42)))
	if A != 0 {
		goto r
	}
	D = 2
s:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 2))))
	if as != 0 {
		goto t
	}
	E = D
u:
	at = i(*H(p.Add(a, v(u(l0))+6)))
	F = (aq|ar<<8&32512+-2)*E + at*20
	if l4 != 0 {
		goto v
	}
	G = F
w:
	if u(g+ap+G) < u(i(512)<<(uint(C)%32)) {
		c = 1
		goto a
	}
e:
	if A != 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(l2))+20))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 49, 1))))
	if av&1 != 0 {
		goto b
	}
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 2))))
	if aw != 0 {
		c = 0
		goto a
	}
	J = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn56592(m, ax, J)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	c = J
a:
	return c
b:
	return 0
g:
	j = 15
	goto h
i:
	l = 6
	goto j
k:
	o = n + 2
	goto l
n:
	r = -120
	goto o
p:
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(452), 4)))))
	ah = 0
	s = *I(p.Add(a, k[49]))
	t = s - ag
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = t
	w = 100
	ai = *I(p.Add(a, k[56]))
	x = base.I32_div_u_s(s*(w-ai), w)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = x
	if u(t) < u(x) {
		goto x
	}
	y = d + 8
y:
	z = y
	goto q
x:
	y = d + 12
	goto y
d:
	return 0
r:
	D = 15
	goto s
t:
	E = 6
	goto u
v:
	G = F + 2
	goto w
}
func Fn54383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, R, c, o, q, T, h, r, s, U, V, t, f, W, w, x i
	var y, z, A, X, Y, C, D, E, F, Z, G, aa, n, ab, H, d i
	var K, ac, k, ad i
	var ae, g, e, L, af, N, ag, O, ah, P, ai, Q, aj, ak, al, am j
	var an, ao, ap j
	l = 0
	R = m.G0
	c = R - 448
	m.G0 = c
	o = l0 + 2
	if u(l1) < u(o) {
		k = l
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	T = i(*B(p.Add(a, u(l0))))
	h = Fn58428(m, o, l1, c+444, c+432, c+424)
	a = m.M
	if h == 0 {
		k = l
		goto b
	}
	r = h + 2
	if u(l1) < u(r) {
		k = l
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	t = U<<8 | V
	if u(s) < u(t) {
		goto e
	}
	if l2 == 0 {
		goto c
	}
	f = l2 + t
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f&(0-s))), 42, 1))))
	if -1 < W {
		goto f
	}
	w = f + -5
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	y = x & 208
	z = q & 255
	if z != 0 {
		goto g
	}
	A = y
h:
	X = A | x&15
	*B(p.Add(a, u(w))) = b(X)
	if l3 == 0 {
		goto d
	}
	Fn57768(m, l3, f, base.B2i32(z != 0))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	if T&4 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = 4272
	*I(p.Add(a, v(u(c))+8)) = 507200
	*I(p.Add(a, v(u(c))+16)) = 100
	ae = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ae
	G = Fn59087(m, f, l4, c+16, -1, c, c+420)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	g = *J(p.Add(a, v(u(c))+432))
	e = *J(p.Add(a, v(u(c))+424))
	if l3 == 0 {
		goto i
	}
	Fn57767(m, l3, f, G, n, g, e)
	a = m.M
j:
	K = *I(p.Add(a, v(u(c))+420))
	if K == 0 {
		goto c
	}
	Fn54355(m, K)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	k = r
b:
	m.G0 = c + 448
	return k
e:
	Fn58989(m, 909632, 507200, 4252)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = f + -6
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	E = D & 208
	if q&255 != 0 {
		goto k
	}
	F = E
l:
	Z = F | D&15
	*B(p.Add(a, u(C))) = b(Z)
	goto d
g:
	A = y | 32
	goto h
a:
	return 0
k:
	F = E | 32
	goto l
i:
	if n != 0 {
		goto m
	}
	H = 0
n:
	d = f + H
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(e)
	L = 8
	af = j(v(e) >> (uint(L) % 64))
	*B(p.Add(a, v(u(d))+11)) = b(af)
	N = 16
	ag = j(v(e) >> (uint(N) % 64))
	*B(p.Add(a, v(u(d))+10)) = b(ag)
	O = 24
	ah = j(v(e) >> (uint(O) % 64))
	*B(p.Add(a, v(u(d))+9)) = b(ah)
	P = 32
	ai = j(v(e) >> (uint(P) % 64))
	*B(p.Add(a, v(u(d))+8)) = b(ai)
	Q = 40
	aj = j(v(e) >> (uint(Q) % 64))
	*B(p.Add(a, v(u(d))+7)) = b(aj)
	ak = j(v(e) >> 48)
	*B(p.Add(a, v(u(d))+6)) = b(ak)
	*B(p.Add(a, v(u(d))+5)) = b(g)
	al = j(v(g) >> (uint(L) % 64))
	*B(p.Add(a, v(u(d))+4)) = b(al)
	am = j(v(g) >> (uint(N) % 64))
	*B(p.Add(a, v(u(d))+3)) = b(am)
	an = j(v(g) >> (uint(O) % 64))
	*B(p.Add(a, v(u(d))+2)) = b(an)
	ao = j(v(g) >> (uint(P) % 64))
	*B(p.Add(a, v(u(d))+1)) = b(ao)
	ap = j(v(g) >> (uint(Q) % 64))
	*B(p.Add(a, u(d))) = b(ap)
	goto j
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(G+n<<2)), 8, 4)))
	H = ab & 268435455
	goto n
}
func Fn54728(m *base.Module, l0 int32) {
	a := m.M
	var D, d, q, E, g, h, F, G, c, H, K, f, L, N, O, r i
	var e, P, s, Q, R, S, t, T, V, w, x, y, W, X, l, z i
	var Y, n, A, Z, o, aa, ab, C, ac, ad, ae, af, ag, ah i
	var ai j
	_ = ag
	D = m.G0
	d = D - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if E == 0 {
		goto b
	}
	g = q
	h = 0
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	c = F + G*h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn54731(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	N = *I(p.Add(a, u(f)))
	Fn58995(m, L, N)
	a = m.M
	O = *I(p.Add(a, u(f)))
	Fn9058(m, O)
	a = m.M
	Fn9058(m, f)
	a = m.M
	r = 0
	*I(p.Add(a, v(u(c))+4)) = r
	e = r
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P+e)), 0, 4)))
	if s == 0 {
		goto e
	}
	Fn57887(m, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+e)), 0, 4))) = 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(S+e)), 0, 4)))
	if t == 0 {
		goto f
	}
	Fn57887(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(V+e)), 0, 4))) = 0
f:
	w = e + 4
	if w != 24 {
		e = w
		goto d
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	x = h + 1
	y = *I(p.Add(a, v(u(l0))+244))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if u(x) < u(W) {
		g = y
		h = x
		goto c
	}
b:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Fn59059(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	n = z
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn59057(m, l, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A != 0 {
		n = A
		goto h
	}
g:
	o = 0
	*I(p.Add(a, v(u(l0))+252)) = o
	aa = *I(p.Add(a, v(u(l0))+268))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 995
	*I(p.Add(a, v(u(d))+8)) = 505868
	*B(p.Add(a, base.MemoryEA(m, 0, 18408184, 1))) = b(o)
	ai = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = ai
	Fn52839(m, l0+176, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = 0
	*I(p.Add(a, v(u(l0))+240)) = C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(176), 4))), u(C))
	ac = base.AtomicLoad32_8u(m, l0, i(204))
	if ac != 1 {
		goto i
	}
	ad = 0
	base.AtomicStore32_8(m, l0, i(204), ad)
	ae = *I(p.Add(a, v(u(l0))+180))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ah + 1
i:
	m.G0 = d + 16
	return
a:
	return
}
func Fn54775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, E, F, g, q, r, s, d, e, h, j, k, G, t, w i
	var J, l, K, L, N, O, P, Q, R, f, S, T, U, x, V, W i
	var n, X, Y, o, y, z, Z, A, C, aa i
	_, _, _, _ = L, O, Q, X
	D = m.G0
	c = D - 208
	m.G0 = c
	Fn54773(m, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(F)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q != 0 {
		goto h
	}
	A = g
	C = g
i:
	if A != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l1))+24)) = C
j:
	Fn54774(m, c+8)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = c + 208
		return 0
	}
a:
	return 0
h:
	r = c + 52
	s = 0
	d = q
	e = g
	h = s
	j = s
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if k == -1 {
		o = e
		goto c
	}
	if e != 0 {
		f = e
		goto d
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 26, 2))))
	t = G & 32767
	w = Fn52007(m, t, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto d
	}
	l = Fn52838(m, c+48, 1, 12286)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = 295
	*I(p.Add(a, v(u(c))+200)) = 505868
	L = Fn9639(m, r, 1516771, 33)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	O = Fn8119(m, r, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	X = Fn59017(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *I(p.Add(a, v(u(l1))+24))
	A = Z
	C = z
	goto i
k:
	z = o
	goto f
c:
	y = *I(p.Add(a, v(u(d))+8))
	if y != 0 {
		d = y
		e = o
		goto b
	}
	goto k
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(S)
	T = i(*B(p.Add(a, v(u(d))+16)))
	if T == 1 {
		o = f
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = k
	U = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+8)) = U
	x = *I(p.Add(a, v(u(l1))+28))
	if h != 0 {
		goto l
	}
	Fn54776(m, c+8, l1, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	n = *I(p.Add(a, v(u(d))+8))
	if n != 0 {
		d = n
		e = f
		h = h + 1
		j = k + j + base.B2i32(n != 0)
		goto b
	}
	z = f
	goto f
e:
	m.ExcPending = 0
	m.G0 = c
	Q = Fn59017(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn54777(m, c+8, j, l1, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn54801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var L, b, N, O, q, P, Q, R, S, T, r, U, s, V, t, W i
	var e, k, X, Y, w, x, Z, aa, y, z, ab, f, l, ac, ad, A i
	var g, d, ae, n, C, c, h, D, af, o, E, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, F, G, K j
	L = m.G0
	b = L - 432
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	if O == -1 {
		goto g
	}
	*I(p.Add(a, v(u(b))+24)) = 5273
	*I(p.Add(a, v(u(b))+20)) = 505868
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 100
	aj = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = aj
	q = Fn59087(m, l1, l2, b+32, -1, b+8, b+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+320))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 64, 4)))
	r = T + R*24
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if U&64 == 0 {
		goto h
	}
	s = -1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	t = V & 1023
	if t == 0 {
		g = s
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	e = W
	k = 0
i:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))))
	if X&4095 != 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if Y != r {
		goto d
	}
	d = k
e:
	if d == 0 {
		n = 0
		goto j
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q+d<<2)), 8, 4)))
	n = ae & 268435455
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+d<<2+12)), 0, 4)))
	if C&-1342177280 != 0 {
		goto f
	}
	if C&268435455-n != 8 {
		goto f
	}
	c = l1 + n
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	al = j(*B(p.Add(a, v(u(c))+6)))
	am = j(*B(p.Add(a, v(u(c))+5)))
	an = j(*B(p.Add(a, v(u(c))+4)))
	ao = j(*B(p.Add(a, v(u(c))+3)))
	ap = j(*B(p.Add(a, v(u(c))+2)))
	aq = j(*B(p.Add(a, v(u(c))+1)))
	ar = j(*B(p.Add(a, u(c))))
	if l3 != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+28))
	if h == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Fn59059(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	o = D
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, h, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E != 0 {
		o = E
		goto k
	}
c:
	m.G0 = b + 432
	F = 16
	G = 24
	K = 8
	return am<<(uint(F)%64) | an<<(uint(G)%64) | (aq<<(uint(F)%64)|ar<<(uint(G)%64)|ap<<(uint(K)%64)|ao)<<32 | al<<(uint(K)%64) | ak
f:
	Fn58989(m, 1036513, 505868, 5281)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 983195, 505868, 5268)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	d = l
	goto e
b:
	d = g
	goto e
h:
	x = -1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if aa&4 != 0 {
		goto m
	}
	y = 10
n:
	z = i(u(Z)>>(uint(y)%32)) & 1023
	if z == 0 {
		g = x
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	f = ab
	l = 0
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r != ac {
		goto p
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if ad&4095 == 0 {
		goto l
	}
p:
	A = l + 1
	if z != A {
		f = f + 12
		l = A
		goto o
	}
	g = x
	goto b
d:
	w = k + 1
	if t != w {
		e = e + 12
		k = w
		goto i
	}
	g = s
	goto b
m:
	y = 20
	goto n
}
func Fn54921(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, b, s, t, w, x, y, z, A, B, C, D, e, E, F, f i
	var d, G, H, K, g, L, N, O, P, Q, R, S, T i
	var W, h, l, X, c, n, o, q, Y, Z j
	_, _, _ = B, H, S
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 512
	*I(p.Add(a, v(u(b))+8)) = 504076
	W = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = W
	Fn52839(m, l0+8816, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8912, 4)))
	if t == 0 {
		goto c
	}
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(w))
	x = base.AtomicLoad32_8u(m, l0, i(8844))
	if x != 1 {
		goto d
	}
	y = 0
	base.AtomicStore32_8(m, l0, i(8844), y)
	z = *I(p.Add(a, v(u(l0))+v(k[60])))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = C + 1
d:
	Fn54922(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	if l2 != 0 {
		q = l2
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+v(k[57])))
	if e != 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, E, i(448), 8)))))
	if v(h) < 8192 {
		goto g
	}
	l = h
h:
	c = l
i:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, F, i(896), 8)))))
	if v(n) < v(c) {
		goto j
	}
	o = n
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = o
	q = c
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = q
	d = *I(p.Add(a, v(u(l0))+v(k[57])))
	*I(p.Add(a, v(u(l1))+32)) = d
	if d == f {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = l1
l:
	*I(p.Add(a, v(u(l0))+v(k[57]))) = l1
	G = *I(p.Add(a, v(u(l0))+v(k[58])))
	if G != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+v(k[58]))) = l1
m:
	H = 8880
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8880), 4)))))
	g = 1
	L = K + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8880), 4))), u(L))
	Y = *J(p.Add(a, v(u(l0))+v(k[59])))
	Z = j(*U(p.Add(a, v(u(l1))+8)))
	*J(p.Add(a, v(u(l0))+v(k[59]))) = Y + Z&131071
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(N))
	O = base.AtomicLoad32_8u(m, l0, i(8844))
	if O != g {
		goto b
	}
	P = 0
	base.AtomicStore32_8(m, l0, i(8844), P)
	Q = *I(p.Add(a, v(u(l0))+v(k[60])))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = T + 1
	goto b
f:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	c = X
	goto i
g:
	l = 8204
	goto h
j:
	o = c
	goto k
}
func Fn55069(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64) int32 {
	a := m.M
	var y, c, l, z, A, n, C, D, o, E, k, d, q, r, F, f i
	var G, H, K, s, L, N, g, h, O, t, P, Q, R, S, w, T i
	var U, V, x, e i
	var W j
	_, _ = z, T
	y = m.G0
	c = y - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == -1 {
		goto g
	}
	z = Fn57604(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = -1
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = l4
	*I(p.Add(a, v(u(l0))+28)) = l3
	n = 0
	Fn55073(m, l0, l3, l2, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	o = Fn57587(m, D, c+31, c+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(o)
	k = 65
	if o == 0 {
		e = k
		goto b
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if l1 == 0 {
		goto h
	}
	if d&1 != 0 {
		r = 51
		goto e
	}
	e = k
b:
	m.G0 = c + 32
	return e
a:
	return 0
e:
	F = *I(p.Add(a, u(l0)))
	f = Fn57598(m, F, r, 105, l1, c+23)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = f
	H = i(*B(p.Add(a, v(u(c))+23)))
	if H != 1 {
		e = k
		goto b
	}
	if l1 != 0 {
		g = d
		h = f
		goto c
	}
	if l4 == 0 {
		g = d
		h = f
		goto c
	}
	if d&1 != 0 {
		g = d
		h = f
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	s = Fn57612(m, K, f, 0, l4, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+23)) = b(s)
	if s == 0 {
		goto i
	}
	N = *I(p.Add(a, v(u(l0))+24))
	g = 1
	h = N
c:
	O = *I(p.Add(a, u(l0)))
	t = Fn57616(m, O, h, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+23)) = b(t)
	if l5 != 0 {
		goto f
	}
	if g&1 == 0 {
		goto f
	}
	Q = *I(p.Add(a, u(l0)))
	Fn57606(m, c, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	W = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = W
	S = i(*B(p.Add(a, v(u(c))+23)))
	if S == 0 {
		goto d
	}
j:
	e = 10
	goto b
h:
	if d&1 != 0 {
		goto k
	}
	q = 54
l:
	r = q
	goto e
k:
	q = 51
	goto l
d:
	w = *I(p.Add(a, v(u(l0))+24))
	if w != -1 {
		goto m
	}
	e = 100
	goto b
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l5
	goto d
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l5
	if t != 0 {
		goto j
	}
	goto d
m:
	T = Fn57604(m, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = -1
	V = i(*B(p.Add(a, v(u(c))+23)))
	if V != 0 {
		goto n
	}
	x = 100
o:
	e = x
	goto b
n:
	x = 10
	goto o
}
func Fn55525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, n, h, k, l, o, q, L, r, c, d, e, s, t, w, x i
	var K, N, O, y i
	var f, z, A, C, D, E, F, G, g j
	H = 0
	if u(l2) < 46 {
		y = H
	} else {
		if u(l2) < 12 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			h = 24
			k = 65280
			l = 8
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = n<<(uint(h)%32) | n&k<<(uint(l)%32) | (i(u(n)>>(uint(l)%32))&k | i(u(n)>>(uint(h)%32)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o<<(uint(h)%32) | o&k<<(uint(l)%32) | (i(u(o)>>(uint(l)%32))&k | i(u(o)>>(uint(h)%32)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q<<(uint(h)%32) | q&k<<(uint(l)%32) | (i(u(q)>>(uint(l)%32))&k | i(u(q)>>(uint(h)%32)))
		}
		if base.B2i32(11 < u(l2)) == 0 {
			y = H
		} else {
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			if L != 3 {
				y = H
			} else {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				c = 24
				d = 65280
				e = 8
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = r<<(uint(c)%32) | r&d<<(uint(e)%32) | (i(u(r)>>(uint(e)%32))&d | i(u(r)>>(uint(c)%32)))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s<<(uint(c)%32) | s&d<<(uint(e)%32) | (i(u(s)>>(uint(e)%32))&d | i(u(s)>>(uint(c)%32)))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = t<<(uint(c)%32) | t&d<<(uint(e)%32) | (i(u(t)>>(uint(e)%32))&d | i(u(t)>>(uint(c)%32)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w<<(uint(c)%32) | w&d<<(uint(e)%32) | (i(u(w)>>(uint(e)%32))&d | i(u(w)>>(uint(c)%32)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
				z = 56
				A = 65280
				C = 40
				D = 16711680
				E = 24
				F = 4278190080
				G = 8
				*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = f<<(uint(z)%64) | f&A<<(uint(C)%64) | (f&D<<(uint(E)%64) | f&F<<(uint(G)%64)) | (j(v(f)>>(uint(G)%64))&F | j(v(f)>>(uint(E)%64))&D | (j(v(f)>>(uint(C)%64))&A | j(v(f)>>(uint(z)%64))))
				g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = g<<(uint(z)%64) | g&A<<(uint(C)%64) | (g&D<<(uint(E)%64) | g&F<<(uint(G)%64)) | (j(v(g)>>(uint(G)%64))&F | j(v(g)>>(uint(E)%64))&D | (j(v(g)>>(uint(C)%64))&A | j(v(g)>>(uint(z)%64))))
				x = 1
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 45, 1))))
				N = K & x
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(N)
				O = i(u(K)>>(uint(x)%32)) & x
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(O)
				y = x
			}
		}
	}
	return y
}
func Fn55979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, l, x, c, y, n, z, A, B, o, C, q, D, r, E i
	var e, h, s, F, k, f, G, d, H, K, L, N, O, P, Q, R i
	var S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, g, ah i
	var ai, aj, t i
	var ak, al j
	_, _, _, _, _, _, _, _, _, _, _ = A, H, L, O, Q, V, X, aa, ad, af, ai
	w = m.G0
	b = w - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 0
	l = Fn55972(m, l0, l2, b+156)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 10 {
		t = l
		goto e
	}
	c = *I(p.Add(a, v(u(b))+156))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = Fn55973(m, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1
	A = Fn55964(m, c, 3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = Fn55939(m, c, n, 4, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 10 {
		e = o
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = D | 1
	r = Fn55932(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 10 {
		g = 10
		goto c
	}
	e = r
f:
	h = 0
	if l2 == h {
		k = h
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	if s == 0 {
		k = h
		goto d
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(6288), 4)))))
	k = base.B2i32(F != 0)
d:
	if e == 1500 {
		goto g
	}
	g = e
c:
	Fn55935(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn55920(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = g
e:
	m.G0 = b + 160
	return t
a:
	return 0
g:
	if k != 0 {
		g = e
		goto c
	}
	f = Fn52838(m, b+4, 2, 11836)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150336
	d = f + 4
	H = Fn9639(m, d, 1026778, 40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn9639(m, d, 1546405, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn8119(m, d, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn9639(m, d, 1537028, 6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	V = Fn8119(m, d, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = Fn9639(m, d, 1555618, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, u(l1)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	aa = Fn8127(m, d, ak)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	af = Fn59015(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = 1500
	goto c
b:
	ac = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = Fn59015(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn56301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, y, l, S, e, T, U, z, V, W, A, b, c, n, f, X i
	var Y, o, g, h, q, C, Z, aa, ab, r, ac, ad, D, E, F, s i
	var ae, af, G, t, J, K, w, x, L, ag, N, O, ah, j, k, P i
	var Q, d i
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	y = 1023
	l = R & y
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	e = S & y
	if e == 0 {
		return base.B2i32(l == 0)
	}
	if l == 0 {
		return 1
	}
	T = *I(p.Add(a, v(u(l1))+20))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	z = i(u(U)>>10) & 1023
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	A = 0
	b = A
	c = -1
	n = A
f:
	f = W + n*12
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 2))))
	o = Y & 1023
	g = 0
	h = V + -4
g:
	if e == g {
		goto h
	}
	q = g + 1
	C = h + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 2))))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aa&1023<<2)), 0, 4)))
	if ab != o {
		g = q
		h = C
		goto g
	}
	r = 0
	if c+2 != q {
		d = r
		goto a
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+10)), 0, 1))))
	D = 16
	E = ac | ad<<(uint(D)%32)
	F = 4095
	s = E & F
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+14)), 0, 1))))
	G = ae | af<<(uint(D)%32)
	t = G & F
	if s == t {
		goto i
	}
	J = -1
	if u(s+J) <= u(t+J) {
		w = -2
		goto c
	}
i:
	K = g + 0
	if e == q {
		w = K
		goto c
	}
	if s != t {
		d = r
		goto a
	}
	w = K
c:
	if (G^E)&4194304 != 0 {
		d = r
		goto a
	}
	j = b
	k = w
b:
	P = 1
	Q = n + P
	if Q != l {
		b = j
		c = k
		n = Q
		goto f
	}
	d = P
a:
	return d
h:
	if z == 0 {
		goto d
	}
	x = l0
	L = z
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ag == o {
		goto k
	}
	N = L + -1
	if N == 0 {
		goto d
	}
	x = x + 4
	L = N
	goto j
e:
	d = 0
	goto a
d:
	if l3 != o {
		j = b
		k = c
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 10, 1))))
	if ah&64 != 0 {
		j = b
		k = c
		goto b
	}
	goto e
k:
	O = c + 1
	if O != b+e {
		goto e
	}
	j = b + 1
	k = O
	goto b
}
func Fn56333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, l, z, T, U, V, W, X i
	var Y, Z, aa, ab, ac, c, A, C, ad, D, E, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap i
	var aq, ar, as j
	_, _, _, _ = U, ad, ae, al
	F = m.G0
	b = F - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981382
	d = 14086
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
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = P
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	Q = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(Q+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ad = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	ae = Fn9639(m, n, D, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, v(u(b))+16))
	ap = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
l:
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[48]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ak = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn15421(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	T = Fn9478(m, z)
	a = m.M
	U = Fn7953(m, b+16, z, T)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		aa = *I(p.Add(a, v(u(b))+20))
		ab = *I(p.Add(a, v(u(b))+16))
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ac
		A = aa
		C = ab
		goto f
	}
	W = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < X {
		goto q
	}
	Y = *I(p.Add(a, v(u(b))+16))
	Z = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
k:
	ag = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ah {
		goto r
	}
	ai = *I(p.Add(a, v(u(b))+16))
	aj = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ag)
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
func Fn56640(m *base.Module) {
	a := m.M
	var g, c, f, h, l, n, o, e i
	var q, d j
	_, _ = h, n
	g = m.G0
	c = g - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11174064), i(96))
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = f
	*I(p.Add(a, v(u(c))+104)) = c + f
	q = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = q
	h = Fn52780(m, 18410760, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23863, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, 0, 18410780, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410788, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410793, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410812, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410820, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410825, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410844, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410852, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410857, 8))) = d
		*B(p.Add(a, k[61])) = b(e)
		*I(p.Add(a, k[62])) = e
		*B(p.Add(a, k[63])) = b(e)
		*I(p.Add(a, k[64])) = e
		*B(p.Add(a, base.MemoryEA(m, 0, 18410872, 1))) = b(e)
		*I(p.Add(a, k[65])) = e
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn57085(m *base.Module, l0 int32) {
	var A u
	a := m.M
	var B, C, d, e, b, D, l, o, f, q, E, r, c, s, F, n i
	var t, G, H, J, K, L, N, O, P, Q, R, T, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af i
	var ag, g, w, x, h, y, z j
	_ = ac
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == B {
		goto b
	}
	b = Fn9646(m, d+4, 317372)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = e + 100
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if o == 0 {
		goto c
	}
	f = o
	q = l
d:
	E = Fn15126(m, f+16, b)
	a = m.M
	r = base.I32_extend8_s(E)
	if r < 0 {
		goto e
	}
	c = f
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(r)>>29)&4)), 0, 4)))
	if s != 0 {
		f = s
		q = c
		goto d
	}
	if c == l {
		goto c
	}
	F = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(F) {
		n = c
		goto g
	}
c:
	n = l
g:
	if n == e+100 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	m.T0[H].(func(*base.Module, i))(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
h:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < P {
		goto b
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
b:
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < g {
		goto j
	}
	w = g & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(w))
	x = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), base.Ui64(g), base.Ui64(w)))
	if x == g {
		goto k
	}
	h = x
l:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	y = h & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(y))
	z = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), base.Ui64(h), base.Ui64(y)))
	if z != h {
		h = z
		goto l
	}
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn57688(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), u(X))
	Y = base.AtomicLoad32_8u(m, l0, i(108))
	if Y != 1 {
		goto m
	}
	Z = 0
	base.AtomicStore32_8(m, l0, i(108), Z)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	Fn57688(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ad + 1
m:
	Fn57084(m, 317312)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = d + 16
	return
i:
	K = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < L {
		goto n
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
a:
	return
e:
	c = q
	goto f
j:
	Fn58989(m, 1089031, 513793, 676)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57096(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, o, A, q, C, D, E j
	var F, f, r, s, G, g, c, H, l, t, h, w, J, x, d, y i
	var K, n, z, L, N, O, P, Q, R, T, V, W, X, Y, Z, aa i
	var k, ab, ac, ad, ae i
	e = l1
	F = m.G0
	f = F - 16
	m.G0 = f
	if v(e) < 8192 {
		goto b
	}
	r = base.I32_wrap_i64(e)
	if u(r&508+-508) <= 4294966799 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if s == 0 {
		goto e
	}
	o = e & -512
	A = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))))
	q = base.I64_rem_u_s(o, A)
	G = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if g == G {
		goto c
	}
	c = Fn9646(m, f+4, 377148)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = g + 100
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+96)), 4, 4)))
	if t == 0 {
		goto d
	}
	h = t
	w = l
f:
	J = Fn15126(m, h+16, c)
	a = m.M
	x = base.I32_extend8_s(J)
	if x < 0 {
		goto g
	}
	d = h
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(x)>>29)&4)), 0, 4)))
	if y != 0 {
		h = y
		w = d
		goto f
	}
	if d == l {
		goto d
	}
	K = Fn15126(m, c, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(K) {
		n = d
		goto i
	}
d:
	n = l
i:
	if n == g+100 {
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	m.T0[N].(func(*base.Module, i))(m, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < X {
		goto l
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
l:
	D = j(*U(p.Add(a, v(u(l0))+144)))
	E = base.I64_rem_u_s(o, D)
	if E == q {
		goto c
	}
	Fn58989(m, 207346, 513793, 1183)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = s + base.I32_wrap_i64(q)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 1))))
	ac = i(*B(p.Add(a, v(u(k))+6)))
	if ab|ac != 0 {
		goto m
	}
	*B(p.Add(a, v(u(k))+7)) = b(e)
	ad = i(u(r)>>8) & 1
	*B(p.Add(a, v(u(k))+6)) = b(ad)
	m.G0 = f + 16
	return
e:
	Fn58989(m, 206319, 513793, 1171)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1426960, 513793, 1164)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto n
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
g:
	d = w
	goto h
m:
	Fn58989(m, 1087865, 513793, 1187)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, l, n, o, q, r, s, t, w, x, y, z, A, B, C i
	var D, E, F, G, H, K, L i
	var N, d, O, P, e, Q, c, f, R, g j
	_, _ = A, K
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 127
	*I(p.Add(a, v(u(b))+8)) = 502953
	N = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = N
	Fn52839(m, l0+2688, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1696), 8)))))
	if d != 0 {
		goto d
	}
	Fn58989(m, 1088853, 502953, 130)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	g = -512
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = (f - c) & g
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (d - c) & g
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(C))
	D = base.AtomicLoad32_8u(m, l0, i(2716))
	if D != 1 {
		goto f
	}
	E = 0
	base.AtomicStore32_8(m, l0, i(2716), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = L + 1
f:
	m.G0 = b + 16
	return
b:
	r = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(s))
	t = base.AtomicLoad32_8u(m, l0, i(2716))
	if t != 1 {
		goto h
	}
	w = 0
	base.AtomicStore32_8(m, l0, i(2716), w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = B + 1
h:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
d:
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2760), 8)))))
	P = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2776), 8)))))
	e = O + P
	Q = base.I64_div_u_s(e, j(496))
	c = e + Q<<4 + 12
	if v(c) < v(d) {
		goto j
	}
	Fn58989(m, 427051, 502953, 133)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
j:
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1680), 8)))))
	if v(c) < v(f) {
		goto e
	}
	Fn58989(m, 13324, 510257, 1167)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
i:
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
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, l, z, R, T, U, V, W, X i
	var Y, Z, aa, ab, c, A, C, ac, D, E, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq, ar j
	_, _, _, _ = T, ac, ad, ak
	F = m.G0
	b = F - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294979826
	d = 12530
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
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 307818
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	P = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(P+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ac = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	ad = Fn9639(m, n, D, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, v(u(b))+16))
	ao = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, an, ao&2147483647)
	a = m.M
l:
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[48]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn15421(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	R = Fn9478(m, z)
	a = m.M
	T = Fn7953(m, b+16, z, R)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		Z = *I(p.Add(a, v(u(b))+20))
		aa = *I(p.Add(a, v(u(b))+16))
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ab
		A = Z
		C = aa
		goto f
	}
	V = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, v(u(b))+16))
	Y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
k:
	af = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ag {
		goto r
	}
	ah = *I(p.Add(a, v(u(b))+16))
	ai = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aq)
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
func Fn57389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, e, w, f, g, x, y, h, l, z, A, C, D, E, F i
	var G, H, K, L, N, O, n, o, P, Q, q, R, r, s, d, S i
	var T, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af j
	_, _, _ = F, ab, ae
	t = m.G0
	c = t - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 276
	*I(p.Add(a, v(u(c))+24)) = 518255
	ad = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ad
	e = l0 + 20
	Fn52839(m, e, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+12))
	h = base.I32_rem_s(x+1, y)
	if g != h {
		r = f
		s = g
		d = h
		goto c
	}
e:
	l = 1
	*B(p.Add(a, u(l0))) = b(l)
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(z))
	A = base.AtomicLoad32_8u(m, l0, i(48))
	if A != l {
		goto f
	}
	C = 0
	base.AtomicStore32_8(m, l0, i(48), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = G + 1
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn57679(m, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+52))
	ae = Fn57690(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = 285
	*I(p.Add(a, v(u(c))+16)) = 518255
	af = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = af
	Fn52839(m, e, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, v(u(l0))+12))
	q = base.I32_rem_s(P+1, Q)
	if o != q {
		r = n
		s = o
		d = q
		goto c
	}
	goto e
a:
	return
d:
	W = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(W))
	X = base.AtomicLoad32_8u(m, l0, i(48))
	if X != 1 {
		goto g
	}
	Y = 0
	base.AtomicStore32_8(m, l0, i(48), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ac + 1
g:
	m.G0 = c + 32
	return
c:
	S = 0
	*B(p.Add(a, u(l0))) = b(S)
	if s != -1 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
h:
	*I(p.Add(a, v(u(l0))+8)) = d
	base.MemoryCopy(m, r+d*4108, l1, i(4105))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn57688(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
b:
	R = 0
	*B(p.Add(a, u(l0))) = b(R)
	goto d
}
func Fn57481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, b, l, F, n, o, q, G, H, e, d, r, f, s, t, w i
	var K, x, g, L, N, O, P, Q, h, y, R, T, U, V, W, X i
	var Y, Z, aa, ab, z, c, A, ac, C, D, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq, ar j
	_, _, _, _ = T, ac, ad, ak
	E = m.G0
	b = E - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	l = Fn15420(m, l0+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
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
	H = Fn11504(m, q, l2)
	a = m.M
	g = H
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = O
	*I(p.Add(a, v(u(b))+4)) = N
	*I(p.Add(a, u(b))) = L
	P = Fn9423(m, b+32, 8192, g, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(P+-1) <= 8190 {
		goto e
	}
	h = 0
	z = h
	c = h
	A = h
f:
	ac = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	C = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	D = c & 255
j:
	ad = Fn9639(m, l, C, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, v(u(b))+16))
	ao = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, an, ao&2147483647)
	a = m.M
l:
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	e = n
	d = -40
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
	if l2 < f {
		goto n
	}
	if l2 < r+f {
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
	w = e + l2 - f
	if w < t {
		x = t
		goto p
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w*24+i(k[48]))), 0, 4)))
	x = K
p:
	g = x
	goto c
d:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn15421(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
e:
	y = b + 32
	R = Fn9478(m, y)
	a = m.M
	T = Fn7953(m, b+16, y, R)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		Z = *I(p.Add(a, v(u(b))+20))
		aa = *I(p.Add(a, v(u(b))+16))
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		z = Z
		c = ab
		A = aa
		goto f
	}
	V = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, v(u(b))+16))
	Y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
k:
	af = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ag {
		goto r
	}
	ah = *I(p.Add(a, v(u(b))+16))
	ai = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(af)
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
func Fn57522(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var h, c, d, l, n, o, e, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, f, G, H, K, L, N, O, P, Q, R, S, T i
	var g, W, X j
	_, _, _, _ = r, A, H, R
	h = m.G0
	c = h - 176
	m.G0 = c
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1680), 8)))))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1208, 1))))
	l = base.B2i32(v(g+l1&-512) < v(l2))
	if v(g+l1&-512) < v(l2) {
		goto c
	}
	if d&1 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 1848
	*I(p.Add(a, v(u(c))+168)) = 514185
	W = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = W
	Fn52839(m, l0+2688, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(l0))+1208)) = b(o)
	e = Fn52838(m, c+16, 3, 13868)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	r = Fn59015(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(2716))
	if w != 1 {
		goto d
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(2716), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = C + 1
d:
	Fn57515(m, 289282)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 176
	return l
c:
	if d&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 1838
	*I(p.Add(a, v(u(c))+168)) = 514185
	X = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, u(c))) = X
	Fn52839(m, l0+2688, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 1
	*B(p.Add(a, v(u(l0))+1208)) = b(F)
	f = Fn52838(m, c+16, 2, 13867)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150336
	H = Fn59015(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(L))
	N = base.AtomicLoad32_8u(m, l0, i(2716))
	if N != 1 {
		goto e
	}
	O = 0
	base.AtomicStore32_8(m, l0, i(2716), O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = S + 1
e:
	Fn57519(m, 289313)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	return 0
}
func Fn57665(m *base.Module, l0 int32) {
	a := m.M
	var e, h, b, j, l, n, o, q, r, s, t, w, f, x, y, z i
	var A, d, B, c, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, g i
	_, _, _, _, _, _, _ = n, C, E, G, J, N, P
	e = 0
	h = m.G0
	b = h - 288
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4))) = e
	j = Fn9471(m, 18424880, 17711136)
	a = m.M
	if j == e {
		goto c
	}
	base.MemoryCopy(m, i(18424880), i(17711136), i(36))
c:
	*I(p.Add(a, u(b))) = 11179328
	*I(p.Add(a, v(u(b))+4)) = 18424880
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18424872, 4)))
	*I(p.Add(a, v(u(b))+8)) = l + 1
	n = Fn9423(m, b+176, 100, 51181, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = 0
	r = *I(p.Add(a, k[66]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b+176, q, 11179338, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	x = *I(p.Add(a, k[67]))
	y = Fn52325(m, x, b+176, f, l0, b+284, b+280, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A != 0 {
		goto e
	}
d:
	d = Fn52838(m, b+24, 1, 12656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	c = d + 4
	C = Fn9639(m, c, 1409422, 33)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9639(m, c, 1337184, 36)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9639(m, c, 1018433, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn8113(m, c, base.B2i32(t == 0))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	P = Fn59015(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
f:
	g = *I(p.Add(a, v(u(b))+280))
	if g == 0 {
		goto g
	}
	Fn9058(m, g)
	a = m.M
g:
	m.G0 = b + 288
	return
b:
	return
e:
	N = 0
	O = *I(p.Add(a, k[68]))
	*I(p.Add(a, k[68])) = O + 1
	goto f
a:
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
func Fn57775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, x, f, e, y, c, z, A, d, C, g, h, l, D, E i
	var F, n, G, K, L, N, o, O, q, P, Q, r, R, T, s, U i
	var V, W, X, Y, Z, aa i
	var ab j
	_ = D
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	x = i(*B(p.Add(a, v(u(l0))+23)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1100, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 14862257, 1))))
	if y != 1 {
		goto f
	}
	*I(p.Add(a, v(u(l2))+1100)) = 1
f:
	c = Fn53701(m, w+x*9120)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn53830(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	C = 0
	g = *I(p.Add(a, k[49]))
	if g == C {
		goto g
	}
	base.MemoryCopy(m, d, f, g)
g:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 2))))
	l = 8
	D = Fn57721(m, l0, l2, 1, (h<<(uint(l)%32)|i(u(h)>>(uint(l)%32)))&65535)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 1))))
	if F < 0 {
		goto h
	}
	n = 101
i:
	Fn57724(m, l0, c, d+n, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if K&64 != 0 {
		goto b
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 2))))
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+184))
	ab = *J(p.Add(a, v(u(d))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 8))) = ab
b:
	o = *I(p.Add(a, v(u(l2))+1100))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(o<<2+e)), 14862256, 1))))
	if O != 1 {
		goto j
	}
	*I(p.Add(a, v(u(l2))+1100)) = e
j:
	if t != 0 {
		goto k
	}
	q = 0
l:
	if e != 2 {
		goto c
	}
	if o != 2 {
		goto c
	}
	P = i(*B(p.Add(a, v(u(l2))+1090)))
	if P != 1 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l2))+1092))
	Fn57557(m, 18416520, Q)
	a = m.M
	r = 0
	*I(p.Add(a, v(u(l2))+1092)) = r
	*B(p.Add(a, v(u(l2))+1090)) = b(r)
	R = *I(p.Add(a, v(u(l2))+1100))
	if R != 2 {
		goto d
	}
	*I(p.Add(a, v(u(l2))+1100)) = 0
d:
	*I(p.Add(a, v(u(l2))+1100)) = 2
c:
	T = *I(p.Add(a, k[54]))
	s = Fn57753(m, q, f, l1, T, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if s != 0 {
		goto m
	}
	V = i(*B(p.Add(a, v(u(c))+21)))
	if V != 5 {
		goto e
	}
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	n = 99
	goto i
k:
	q = l0 + 64
	goto l
e:
	Fn53643(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return s
m:
	Fn56963(m, l0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(c))+21)))
	if Y != 5 {
		goto e
	}
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, h, b, j, d, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q, R i
	var S, T, V, W, X, Y, Z, aa, ab, ac, e, ad, f, ae, af, ag i
	var ah i
	_, _, _, _, _, _, _, _, _, _, _, _ = o, t, y, A, F, H, L, S, V, Z, ab, ag
	g = m.G0
	c = g - 32
	m.G0 = c
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if h != 0 {
		goto b
	}
	b = *I(p.Add(a, k[69]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	Fn58036(m, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn58037(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9391(m, 1523265, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Fn59010(m, b, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9391(m, 9326364, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn53956(m, b, d, l2, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9415(m, 10, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9391(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = E
	F = Fn9386(m, b, 176436, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l4 == 0 {
		goto d
	}
	H = Fn9391(m, 9325815, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn54513(m, b, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = Fn9391(m, 1524766, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l2))+12))
	Fn59010(m, b, d, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l2))+44))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	*I(p.Add(a, u(c))) = R
	S = Fn9386(m, b, 176495, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	V = Fn9391(m, 9325999, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l2))+44))
	Fn57948(m, b, l3, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	ab = Fn9415(m, 10, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18406856), 4))), u(e))
	ad = base.AtomicLoad32_8u(m, e, i(18406884))
	if ad != 1 {
		goto b
	}
	f = 0
	base.AtomicStore32_8(m, f, i(18406884), f)
	ae = *I(p.Add(a, k[70]))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ah + 1
b:
	m.G0 = c + 32
	return
a:
	return
e:
	Z = Fn9391(m, 1571561, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn58359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, d, c, h, l, n, e, x, y, z, A, C, o, D, g, q i
	var E, F, G, r, K, k, s, L, N, t, O, P, Q, f, R i
	var S j
	w = m.G0
	d = w - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = 2
	*I(p.Add(a, v(u(c))+88)) = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	n = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, v(u(l1))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 49, 1))))
	if y&128 == 0 {
		goto c
	}
	Fn54359(m, e, l, h, 2, c, 512284, 3732, l4, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	o = 0
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+92)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = 3
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = *I(p.Add(a, v(u(c))+8))
	q = (D + -1) & g
	switch q + -99 {
	case 0, 2:
		f = 2
		goto a
	case 1:
		goto e
	default:
	}
	switch q + -112 {
	case 0, 4:
		f = 2
		goto a
	default:
	}
e:
	E = *I(p.Add(a, v(u(c))+40))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 2))))
	if u(E) < u(F) {
		f = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 3751
	*I(p.Add(a, v(u(d))+8)) = 512284
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	S = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = S
	r = Fn59087(m, g, e, G, -1, d, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if k == 1 {
		goto f
	}
	if k&1 != 0 {
		goto g
	}
	s = k
h:
	L = Fn56923(m, g, e, r, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		f = 2
		goto a
	}
	t = 1
	O = *I(p.Add(a, v(u(e))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+P&t+-6)), 0, 1))))
	if Q&32 != 0 {
		f = t
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	f = 0
a:
	m.G0 = d + 16
	return f
c:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 229, 1))))
	Fn54348(m, e, l, h, 2, 1, c, A, 512284, 3732, l4)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto d
	}
b:
	return 0
f:
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = 0
	goto h
}
func Fn60540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, Y, Z, A, aa, ab, f, ac, ad, ae, C, o, g, D, af, E i
	var d, h, F, ag, G, ah, ai, aj, J, ak, al, am, an, ao, q, K i
	var ap, L, aq, N, O, ar, e, r, P, s, as, t, j, w, Q, c i
	var at, R, S, x, y, U, l, au, V, W, X, av, aw, n i
	z = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	A = m.T0[Z].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A == 0 {
		n = z
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < ab {
		n = z
		goto c
	}
	f = Fn60348(m, l0+4, A, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l2)))
	if 0 < ad {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = i(*T(p.Add(a, v(u(l0))+8)))
	if C < 0 {
		goto f
	}
	o = C >> 5
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if o < g {
		L = g
		goto h
	}
	D = o + 1
	af = base.I32_div_s(g, i(2))
	E = af + g
	if E < D {
		goto i
	}
	d = E
j:
	h = *I(p.Add(a, v(u(l0))+100))
	F = l0 + 68
	if h == F {
		goto d
	}
	if h == 11206224 {
		goto d
	}
	ag = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if G == ag {
		goto k
	}
	ah = *I(p.Add(a, k[71]))
	m.T0[G].(func(*base.Module, i, i))(m, ah, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	if d != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+100)) = 11206224
m:
	*I(p.Add(a, v(u(l0))+104)) = d
	K = 0
	ap = *I(p.Add(a, u(l2)))
	if K < ap {
		n = K
		goto c
	}
	L = d
h:
	if l1 == 0 {
		e = L
		goto n
	}
	aq = *I(p.Add(a, v(u(l0))+12))
	N = i(*T(p.Add(a, v(u(l0))+8)))
	if N < 0 {
		goto o
	}
	O = N >> 5
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = O
	ar = *I(p.Add(a, v(u(l0))+104))
	e = ar
n:
	r = 0
	P = 2147483647
	s = *I(p.Add(a, v(u(l0))+100))
	if e < r {
		goto b
	}
	if s != 0 {
		goto q
	}
	if e != 0 {
		goto b
	}
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	t = i(*T(p.Add(a, v(u(f))+4)))
	if t < 0 {
		goto r
	}
	j = t >> 5
s:
	if r < j {
		goto t
	}
	w = j
u:
	Q = j - w
	if P < Q {
		goto v
	}
	c = Q
w:
	if e < c {
		goto x
	}
	if c < 1 {
		goto y
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if t&2 != 0 {
		goto z
	}
	R = at
A:
	S = 1
	x = s
	y = R + w<<(uint(S)%32)
	U = c + S
B:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if 127 < u(l) {
		goto C
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>3)&8188)), 11477312, 4)))
	if i(u(au)>>(uint(l)%32))&1 != 0 {
		V = l
		goto D
	}
C:
	V = 0
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(V)
	W = 1
	X = U + -1
	if W < X {
		x = x + W
		y = y + 2
		U = X
		goto B
	}
y:
	if c < 0 {
		goto b
	}
x:
	if e <= c {
		goto b
	}
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+c)), 0, 1))) = b(av)
b:
	aw = *I(p.Add(a, v(u(l0))+100))
	n = aw
c:
	return n
e:
	return 0
a:
	return 0
f:
	o = ae
	goto g
i:
	d = D
	goto j
k:
	Fn9058(m, h)
	a = m.M
	goto d
l:
	aj = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if J == aj {
		goto E
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	al = m.T0[J].(func(*base.Module, i, i) i)(m, ak, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = al
F:
	*I(p.Add(a, v(u(l0))+100)) = q
	if q != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+104)) = 32
	*I(p.Add(a, v(u(l0))+100)) = F
	*I(p.Add(a, u(l2))) = 7
	goto e
E:
	an = Fn9055(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = an
	goto F
o:
	O = aq
	goto p
r:
	j = as
	goto s
t:
	w = r
	goto u
v:
	c = P
	goto w
z:
	R = f + 6
	goto A
}
func Fn60609(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, T, z, q, A, B, d, C, U, V, W, X, l, r, c, s i
	var D, Y, Z, e, aa, n, E, F, G, ab, J, ac, K, L, t, w i
	var x, b, N, ad, ae, O, P, Q, f, g, k i
	var o, R, S j
	_, _ = W, ad
	y = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if y < T {
		k = y
		goto b
	}
	z = 0
	q = 1
	if l4 < z {
		f = z
		g = q
		goto a
	}
	A = 0
	if l2 < l1 {
		f = A
		g = q
		goto a
	}
	B = 0
	if base.B2i32(l3 == B)&base.B2i32(l4 != B) != 0 {
		f = A
		g = q
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	o = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))))
	if l1 < o {
		goto d
	}
	R = o
e:
	if l1 < 0 {
		goto f
	}
	C = base.I32_wrap_i64(R)
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, d, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l2 < o {
		goto h
	}
	S = o
i:
	if l2 < 0 {
		goto j
	}
	r = base.I32_wrap_i64(S)
k:
	if l < r {
		goto l
	}
	b = 0
	N = l
m:
	ad = Fn60608(m, l0, base.I64_extend_i32_s(N), 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if b < 0 {
		k = b
		goto b
	}
	O = *I(p.Add(a, u(l5)))
	if 0 < O {
		k = b
		goto b
	}
	if l4 <= b {
		goto n
	}
	P = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+b<<1)), 0, 2))) = h(P)
	if O == -124 {
		f = b
		g = P
		goto a
	}
	k = b
b:
	return k
a:
	*I(p.Add(a, u(l5))) = g
	k = f
	goto b
d:
	R = l1
	goto e
f:
	C = 0
	goto g
c:
	return 0
l:
	c = 0
	s = l
	D = l
o:
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	e = m.T0[Z].(func(*base.Module, i) i)(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if u(e) < 65536 {
		goto p
	}
	n = 2
q:
	E = n + c
	if l4 < E {
		goto r
	}
	if 65535 < u(e) {
		goto s
	}
	F = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+c<<(uint(F)%32))), 0, 2))) = h(e)
	K = c + F
t:
	L = n + s
	t = K
	w = L
	x = L
u:
	if w < r {
		c = t
		s = w
		D = x
		goto o
	}
	b = t
	N = x
	goto m
h:
	S = l2
	goto i
j:
	r = 0
	goto k
r:
	*I(p.Add(a, u(l5))) = 15
	t = E
	w = n + s
	x = D
	goto u
p:
	n = 1
	goto q
s:
	G = l3 + c<<1
	ab = i(u(e)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))) = h(ab)
	J = 2
	ac = e&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(G+J)), 0, 2))) = h(ac)
	K = c + J
	goto t
n:
	if b == l4 {
		goto v
	}
	Q = 15
w:
	f = b
	g = Q
	goto a
v:
	Q = -124
	goto w
}
func Fn60615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, I, J, K, L, N, O, P i
	var c, Q, R, S i
	_, _, _, _, _, _, _, _, _, _, _ = f, k, o, s, x, A, D, G, K, O, R
	d = m.G0
	b = d - 16
	m.G0 = b
	e = 92
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(e)
	f = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if u(l1) < 65536 {
		goto c
	}
	j = 85
	*H(p.Add(a, v(u(b))+14)) = h(j)
	k = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>27)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(n)
	o = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>23)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(r)
	s = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>19)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(w)
	x = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>15)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(z)
	A = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>11)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(F)
	G = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>7)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(J)
	K = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>3)&30)), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(N)
	O = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 1
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1&15<<(uint(c)%32))), 11534784, 2))))
	*H(p.Add(a, v(u(b))+14)) = h(Q)
	R = Fn60342(m, l0, b+14, 0, c)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
c:
	C = 117
	*H(p.Add(a, v(u(b))+14)) = h(C)
	D = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn60872(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, e, A, B, C, D, E, f, F, g, G, H, K, L i
	var N, O, d, P, Q, h, R, S, T, U, k, V, l, W, n, X i
	var Y, Z, o, c, aa, ab, q, ac, ad, ae, af, ag, ah, ai, aj i
	var r, s, ak, t, w, x j
	_, _, _ = C, N, ai
	y = m.G0
	b = y - 1008
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 452, 4)))
	if A != 0 {
		goto c
	}
	base.MemoryFill(m, b, i(0), i(132))
	base.MemoryFill(m, b+136, i(0), i(36))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	C = Fn61060(m, B, b, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	*J(p.Add(a, v(u(l0))+88)) = r
	w = r
	x = -1
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = x
	m.G0 = b + 1008
	return
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	if f == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(e))+448))
	g = f + F*352
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G == 0 {
		goto b
	}
	Fn52310(m, g, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 260, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, 7)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	h = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 448, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 452, 4)))
	Fn16211(m, b, P, Q+R*112, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 1
	U = *I(p.Add(a, v(u(l0))+472))
	k = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	l = *I(p.Add(a, u(k)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 448, 4)))
	n = -1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 456, 4)))
	Y = Fn61144(m, U, V, W, b, i(j(n<<(uint(X)%32))^j(n)), 6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		t = s
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ab = *I(p.Add(a, u(o)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 368, 4)))
	*I(p.Add(a, v(u(c))+4)) = aa + q
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	ak = m.T0[ad].(func(*base.Module, i) j)(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = af - q
	t = ak + 1
e:
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 260, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, l0, 8)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		w = t
		x = s
		goto d
	}
a:
	return
}
func Fn60935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, h, b, x, y, j, k, z, d, A, P, B, Q, R, S, T i
	var U, V, C, W, o, c, X, Y, Z, aa, ab, D, ac, e, E, ad i
	var q, l, F, G, r, s, t, f, w, ae, H, af, ag, ah, ai, g i
	var aj, ak, J, K, L, N, O i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = *I(p.Add(a, v(u(l0))+8))
	y = i(u(x) >> 1)
	if u(l1) <= u(y) {
		goto d
	}
	q = n
	l = l1
e:
	F = i(u(l) >> 1)
	if u(F) <= u(l1) {
		K = q
		L = l
		goto b
	}
	r = q
	t = l
	w = F
	G = r
	s = t
	f = w
f:
	ae = *I(p.Add(a, v(u(l0))+4))
	H = f << 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G+H)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, ae, af+b, h+b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(l0))+20))
	if ah*aj < 0 {
		K = g
		L = s
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+s<<2)), 0, 4))) = ak
	J = i(u(f) >> 1)
	if u(l1) < u(J) {
		r = g
		t = f
		w = J
		G = r
		s = t
		f = w
		goto f
	}
	N = g
	O = f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+O<<2)), 0, 4))) = h
	return
d:
	j = n
	k = l1
	z = 1
h:
	d = k << 1
	if u(x) <= u(d) {
		o = j
		c = d
		goto i
	}
	A = d | 1
	P = *I(p.Add(a, v(u(l0))+4))
	B = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+d<<(uint(B)%32))), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j+A<<(uint(B)%32))), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, P, Q+b, R+b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+20))
	if 0 < T*V {
		goto j
	}
	C = d
k:
	W = *I(p.Add(a, u(l0)))
	o = W
	c = C
i:
	if z&1 == 0 {
		e = o
		goto c
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, X, Y+b, h+b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, v(u(l0))+20))
	if aa*ac < 0 {
		e = D
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D+k<<2)), 0, 4))) = h
	return
l:
	q = e
	l = c
	goto e
a:
	return
j:
	C = A
	goto k
c:
	E = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+c<<(uint(E)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+k<<(uint(E)%32))), 0, 4))) = ad
	if u(c) <= u(y) {
		j = e
		k = c
		z = 0
		goto h
	}
	goto l
b:
	N = K
	O = L
	goto g
}
func Fn61127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var n, A, o, q, C, D, E, r, s, t, k, F, G, K, L, c i
	var b, N, d, l, O, P, Q, R, e, f, S, T, w, U, V, x i
	var g, y, z, h, W i
	var X j
	_ = X
	n = 0
	if l4 < n {
		r = n
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 432, 4)))
	q = 0
	X = Fn52220(m, l4, l5, q, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn52218(m, l4, l2, o, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	r = o
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 436, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 253 < u(k) {
		goto g
	}
	c = k
	b = 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = c
	N = *I(p.Add(a, v(u(s))+312))
	if N == 0 {
		g = b
		goto h
	}
	d = l2 + b
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 253 < u(l) {
		goto i
	}
	e = l
	f = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = e
	S = Fn61095(m, l0, e+c, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l2))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = w
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	V = *I(p.Add(a, v(u(l2))+20))
	x = U + V
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = x + w
	g = f + b
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8))) = l5 + base.I64_extend_i32_u(g)
	if l4 < 1 {
		goto e
	}
	y = r - g
	z = *I(p.Add(a, v(u(l2))+20))
	if u(y) < u(z) {
		goto j
	}
	h = z
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4))) = h
	if h == 0 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	base.MemoryCopy(m, W, l2+g, h)
e:
	return 0
d:
	return 32
a:
	return 0
g:
	if k == 254 {
		F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 2))))
		c = F
		b = 3
		goto b
	}
	if t&255 == 1 {
		G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 2))))
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
		c = G | K<<16
		b = 4
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 4)))
	c = L
	b = 5
	goto b
i:
	if l == 254 {
		O = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
		e = O
		f = 3
		goto c
	}
	if t&255 == 1 {
		P = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
		Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		e = P | Q<<16
		f = 4
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	e = R
	f = 5
	goto c
j:
	h = y
	goto k
}
func Fn61437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, d, W, c, e, f, g, t, w, x, y, z, A, X, Y, C i
	var Z, D, aa, E, ab, F, ac, G, ad, q, H, K, ae, af, ag, ah i
	var ai, o, r, s, h, aj, ak, al, am, an, ao, ap, aq, ar, as, L i
	var N, O, P, Q, R, S, T, at i
	var l, n, au, av, aw, ax, ay, az, aA, aB, aC j
	_, _, _, _, _ = X, aa, ab, ac, ak
	V = m.G0
	d = V - 16
	m.G0 = d
	W = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(W+544)), 0, 4)))
	if c == 0 {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3768, 4)))
	f = *I(p.Add(a, v(u(c))+3764))
	g = *I(p.Add(a, v(u(c))+3760))
	Fn61880(m, c, e, f, g)
	a = m.M
	Fn61878(m, c, e, f, g)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3872, 4)))
	w = *I(p.Add(a, v(u(c))+3864))
	if u(w) < u(t) {
		goto h
	}
	x = w
i:
	l = base.I64_extend_i32_u(x)
	y = *I(p.Add(a, v(u(c))+3856))
	z = *I(p.Add(a, v(u(c))+3848))
	if u(z) < u(y) {
		goto j
	}
	A = z
k:
	n = base.I64_extend_i32_u(A)
	if e == 0 {
		goto l
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 816, 8)))
	*J(p.Add(a, v(u(e))+816)) = au + 1
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 824, 8)))
	if v(n) <= v(av) {
		goto m
	}
	*J(p.Add(a, v(u(e))+824)) = n
m:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 832, 8)))
	if v(l) <= v(aw) {
		goto a
	}
	*J(p.Add(a, v(u(e))+832)) = l
n:
	X = 1408
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	C = Y & -4
	Z = C | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(Z))
	D = *I(p.Add(a, v(u(c))+3768))
	if D == 0 {
		goto o
	}
	aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, D, i(840), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3768)) = 0
o:
	E = *I(p.Add(a, v(u(c))+3764))
	if E == 0 {
		goto p
	}
	ab = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, E, i(568), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3764)) = 0
p:
	F = *I(p.Add(a, v(u(c))+3760))
	if F == 0 {
		goto q
	}
	ac = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, F, i(728), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3760)) = 0
q:
	G = c + 1412
	if 95 < u(l1+-1) {
		goto r
	}
	*I(p.Add(a, v(u(c))+1508)) = l1
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, G, l0, l1)
b:
	Fn61824(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(c))+3768))
	if q == 0 {
		goto s
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 800, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(H)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 801, 1))))
	*B(p.Add(a, v(u(d))+14)) = b(K)
	r = H
	s = K
d:
	*B(p.Add(a, v(u(c))+437)) = b(s)
	*B(p.Add(a, v(u(c))+436)) = b(r)
	h = 0
	aj = i(*B(p.Add(a, v(u(c))+437)))
	if aj != 1 {
		L = h
		N = h
		O = h
		P = h
		Q = h
		R = h
		S = h
		T = h
		goto t
	}
	ak = 0
	al = i(*B(p.Add(a, base.MemoryEA(m, 0, 18690752, 1))))
	am = i(*B(p.Add(a, k[72])))
	an = i(*B(p.Add(a, k[73])))
	ao = i(*B(p.Add(a, k[74])))
	ap = i(*B(p.Add(a, k[75])))
	aq = i(*B(p.Add(a, k[76])))
	ar = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691328, 1))))
	as = i(*B(p.Add(a, k[77])))
	L = as
	N = ar
	O = aq
	P = ap
	Q = ao
	R = an
	S = am
	T = al
t:
	*B(p.Add(a, v(u(c))+445)) = b(T)
	*B(p.Add(a, v(u(c))+444)) = b(S)
	*B(p.Add(a, v(u(c))+443)) = b(R)
	*B(p.Add(a, v(u(c))+442)) = b(Q)
	*B(p.Add(a, v(u(c))+441)) = b(P)
	*B(p.Add(a, v(u(c))+440)) = b(O)
	*B(p.Add(a, v(u(c))+439)) = b(N)
	*B(p.Add(a, v(u(c))+438)) = b(L)
	at = C + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(at))
g:
	m.G0 = d + 16
	return
h:
	x = t
	goto i
j:
	A = y
	goto k
a:
	goto n
l:
	if f == 0 {
		goto e
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8)))
	*J(p.Add(a, v(u(f))+544)) = ax + 1
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 552, 8)))
	if v(n) <= v(ay) {
		goto u
	}
	*J(p.Add(a, v(u(f))+552)) = n
u:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 560, 8)))
	if v(l) <= v(az) {
		goto e
	}
	*J(p.Add(a, v(u(f))+560)) = l
e:
	if g == 0 {
		goto a
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 704, 8)))
	*J(p.Add(a, v(u(g))+704)) = aA + 1
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 712, 8)))
	if v(n) <= v(aB) {
		goto v
	}
	*J(p.Add(a, v(u(g))+712)) = n
v:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 720, 8)))
	if v(l) <= v(aC) {
		goto a
	}
	*J(p.Add(a, v(u(g))+720)) = l
	goto a
r:
	*I(p.Add(a, v(u(c))+1508)) = 0
	goto b
c:
	return
s:
	ae = *I(p.Add(a, v(u(c))+1508))
	if ae == 0 {
		goto f
	}
	af = *I(p.Add(a, v(u(c))+1768))
	if af == 0 {
		goto f
	}
	Fn62112(m, c, G, c+1512, d+15, d+14)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	r = ai
	s = ah
	goto d
f:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(o)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(o)
	r = o
	s = o
	goto d
}
func Fn62717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, o, c, q, d, r, s, e, h, H, K, L, t, N, w i
	var x, y, O, P, z, Q, A, B, R, S, T, C, V, W, k i
	var l, n, D, E, f, F, X, g j
	G = m.G0
	b = G - 48
	m.G0 = b
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	c = l0 + 24
	q = l1 + 440
	if c == q {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if 95 < u(d+-1) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, c, q, d)
a:
	r = l0 + 124
	s = l1 + 540
	if r == s {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	if 254 < u(e+-1) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = e
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, r, s, e)
b:
	h = l2 + 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if H != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = h
c:
	B = 128
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4))) = R
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	*I(p.Add(a, v(u(b))+8)) = 11545108
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l
	*J(p.Add(a, v(u(b))+32)) = -1
	S = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+12)) = S
	Fn62236(m, l1, 1, 0, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	C = 134
	if o&3 != 2 {
		k = C
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if o != V {
		k = C
		goto d
	}
	n = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8))) = n
	if n == 0 {
		goto e
	}
	D = *J(p.Add(a, v(u(b))+32))
	E = *J(p.Add(a, v(u(b))+40))
	if v(E) < v(D) {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+12))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = f * E
	*J(p.Add(a, v(u(l0))+408)) = f * D
	F = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+400)) = f * F
	X = base.I64_div_u_s(F, n)
	*J(p.Add(a, v(u(l0))+416)) = f * X
k:
	k = 0
d:
	m.G0 = b + 48
	return k
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = 0
	goto b
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	L = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	if t != 0 {
		goto l
	}
	w = 0
m:
	x = *I(p.Add(a, v(u(l2))+156))
	if u(w+-1) < u(K) {
		goto n
	}
	y = h
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = y
	if x == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l2))+164))
	P = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	if z != 0 {
		goto p
	}
	A = 0
q:
	if u(A+-1) < u(O) {
		B = 136
		goto i
	}
	goto c
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = N
	goto m
n:
	y = x
	goto o
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1968, 4)))
	A = Q
	goto q
j:
	return 0
e:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+424)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = g
	goto k
}
func Fn63832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, r, s, t, e, w, h, x, y, z, A, C, D i
	var E, F, G, k, J, K, L, N, l, n, o, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, q i
	_, _, _, _, _, _, _, _ = y, C, F, L, X, aa, ad, ag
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
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = r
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
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		c = q
		d = d + 4
		goto d
	}
c:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1300, 4)))
	ag = Fn10906(m, c, l0+1108, af, 16044356)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	ad = Fn10906(m, c, l0+912, ac, 16044356)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 908, 4)))
	aa = Fn10906(m, c, l0+716, Z, 16044356)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	X = Fn10906(m, c, l0+520, W, 16044356)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4)))
	if k == 0 {
		goto o
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, c, base.I64_extend_i32_u(k), 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	F = Fn10906(m, c, l0+256, E, 16044356)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	C = Fn10906(m, c, l0+216, A, 16044356)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	y = Fn10906(m, c, l0+20, x, 16044356)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return 0
o:
	l = 0
	n = *I(p.Add(a, v(u(c))+12))
	if n == l {
		goto p
	}
	o = n + l
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	Q = O | P
	*B(p.Add(a, u(o))) = b(Q)
q:
	goto a
p:
	R = i(*B(p.Add(a, v(u(c))+16)))
	if R != 1 {
		goto r
	}
	S = 1
	*B(p.Add(a, v(u(c))+17)) = b(S)
	T = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = V
r:
	goto q
}
func Fn65319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, e, f, g, j, k, l, n, o, q, r, c, s, t, w, x i
	a = l1
	if !(u(l2) < u(l3)) {
		return -101
	}
	if !(127 < u(a)) {
		*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
		return 1
	}
	e = a + -164
	if 312 < u(e) {
		goto c
	}
	c = e<<1 + 13216304
a:
	s = i(*H(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 2))))
	if s == 0 {
		goto b
	}
	if u(l2+2) <= u(l3) {
		goto d
	}
	return -102
b:
	return 0
c:
	f = a + -711
	if !(394 < u(f)) {
		c = f<<1 + 13216944
		goto a
	}
	g = a + -8213
	if !(765 < u(g)) {
		c = g<<1 + 13217744
		goto a
	}
	j = a + -9312
	if !(482 < u(j)) {
		c = j<<1 + 13219280
		goto a
	}
	k = a + -12288
	if !(297 < u(k)) {
		c = k<<1 + 13220256
		goto a
	}
	l = a + -12832
	if !(9 < u(l)) {
		c = l<<1 + 13220864
		goto a
	}
	n = a + -19968
	if !(19796 < u(n)) {
		c = n<<1 + 13220896
		goto a
	}
	o = a + -40060
	if !(102 < u(o)) {
		c = o<<1 + 13260496
		goto a
	}
	q = a + -40479
	if !(385 < u(q)) {
		c = q<<1 + 13260704
		goto a
	}
	r = a + -65281
	if 228 < u(r) {
		goto b
	}
	c = r<<1 + 13261488
	goto a
d:
	t = s | -32640
	w = 8
	x = t<<(uint(w)%32) | i(u(t&65280)>>(uint(w)%32))
	*H(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(x)
	return 2
}
func Fn65545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, n, y, z, b, e, A, h, C, D, E, f, F, d, G i
	var H, J, o, q, r, s, K, L, N, O, P, j, Q, ab, ac, ad i
	var R, S, T, U, V, ae, W, af, g, ag, X, ah, k, Y, Z, t i
	var w, x, aa i
	l = l3 + l4
	c = l1 + l2
	if l2 == 0 {
		w = l1
		x = l3
		goto a
	}
	if l4 == 0 {
		w = l1
		x = l3
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	y = 0
	z = y
	b = l1
	e = y
e:
	A = b + 4
	if u(c) < u(A) {
		f = z
		F = -104
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = 24
	D = 65280
	E = 8
	f = h<<(uint(C)%32) | h&D<<(uint(E)%32) | (i(u(h)>>(uint(E)%32))&D | i(u(h)>>(uint(C)%32)))
	F = 4
f:
	d = l3 + e
	G = d + 4
	if u(l) < u(G) {
		goto g
	}
	if u(A) <= u(c) {
		goto h
	}
g:
	H = l4 - e
	J = c - b
	if H < J {
		goto i
	}
	o = J
j:
	q = 0
	if o == q {
		j = q
		goto b
	}
	r = b
	s = d
	K = o
k:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if L != N {
		goto l
	}
	O = 1
	P = K + -1
	if P != 0 {
		r = r + O
		s = s + O
		K = P
		goto k
	}
	j = q
b:
	if j != 0 {
		goto m
	}
	Q = c - l4 - b + e
n:
	return Q
a:
	if l5 != 0 {
		goto o
	}
	aa = c - w
p:
	return x - l + aa
q:
	w = t
	x = l3 + Z
	goto a
h:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	R = ab<<16 | ac<<24 | ad<<8
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	T = R | S
	U = 65533
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(V) < u(f) {
		g = U
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(ae+i(u(f)>>6)&67108860)), 0, 4)))
	if W != 0 {
		goto r
	}
	g = f
c:
	if u(V) < u(T) {
		k = U
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ag+i(u(R)>>6))), 0, 4)))
	if X == 0 {
		k = T
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(X+S*12)), 8, 4)))
	k = ah
d:
	if g == k {
		goto s
	}
	if u(k) < u(g) {
		goto t
	}
	Y = -1
u:
	return Y
i:
	o = H
	goto j
l:
	j = L - N
	goto b
m:
	Q = j
	goto n
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(W+f&255*12)), 8, 4)))
	g = af
	goto c
s:
	Z = e + 4
	t = b + F
	if u(c) <= u(t) {
		goto v
	}
	if u(G) < u(l) {
		z = g
		b = t
		e = Z
		goto e
	}
v:
	goto q
t:
	Y = 1
	goto u
o:
	aa = 0
	goto p
}
func Fn65585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var s, g, t, w, x, y, z, q, h, A, r, d, b, B, C, k i
	var a, e, T, D, E, F, G, K, L, N, c, O, P, Q, l, n i
	var o, R i
	var U j
	s = l2 - l1
	if u(l3) < u(s) {
		goto e
	}
	g = s
f:
	t = l1 + g
	if u(t) < u(l2) {
		goto g
	}
	w = l2
h:
	x = 7
	if u(g) < u(x) {
		goto i
	}
	y = x
j:
	z = w - y
	if u(l1) < u(z) {
		goto k
	}
	d = l3
	b = l1
d:
	B = 0
	C = base.B2i32(d != B)
	if d == B {
		n = b
		o = C
		goto c
	}
	if u(l2) <= u(b) {
		n = b
		o = C
		goto c
	}
	k = d + -1
	a = b
l:
	e = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < e {
		goto a
	}
	if 4294967263 < u(e) {
		goto m
	}
	if u(e) < 4294967234 {
		goto a
	}
	if u(l2) < u(a+2) {
		goto a
	}
	T = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 1, 1))))
	if -64 <= T {
		goto a
	}
	c = 2
b:
	O = base.B2i32(k != 0)
	P = 1
	if u(P) < u(c) {
		goto n
	}
	Q = P
o:
	l = a + Q
	if k == 0 {
		n = l
		o = O
		goto c
	}
	if u(l) < u(l2) {
		k = k + -1
		a = l
		goto l
	}
	n = l
	o = O
c:
	if o != 0 {
		goto p
	}
	R = n
q:
	return R - l1
k:
	q = l3
	h = l1
r:
	U = *J(p.Add(f, base.MemoryEA(m, v(u(h)), 0, 8)))
	if U&-9187201950435737472 != 0 {
		d = q
		b = h
		goto d
	}
	A = q + -8
	r = h + 8
	if u(r) < u(z) {
		q = A
		h = r
		goto r
	}
	d = A
	b = r
	goto d
e:
	g = l3
	goto f
g:
	w = t
	goto h
i:
	y = g
	goto j
a:
	c = 0
	goto b
m:
	D = e & 255
	if 4294967279 < u(e) {
		goto s
	}
	if u(l2) < u(a+3) {
		goto a
	}
	E = i(*H(p.Add(f, base.MemoryEA(m, v(u(a)), 1, 2))))
	if E&49344 != 32896 {
		goto a
	}
	F = D << 12 & 61440
	G = F | E<<6&4032
	if u(G) < 2048 {
		goto a
	}
	K = 3
	if u(G) < 55296 {
		c = K
		goto b
	}
	if u(F) < 57344 {
		goto a
	}
	c = K
	goto b
s:
	if u(l2) < u(a+4) {
		goto a
	}
	L = *I(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 4)))
	if L&-1061109512 != -2139062032 {
		goto a
	}
	N = 4
	if 4293918719 < u(D<<18&1835008|L<<(uint(N)%32)&196608+-1114112) {
		c = N
		goto b
	}
	goto a
n:
	Q = c
	goto o
p:
	R = l2 + 2
	goto q
}
func Fn65724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, d, n, o, q, e, r, f, s, g, t, w, x, y, z i
	var A, C, D, E, F, G, H, K, L, h, N, O, P, Q, k, R i
	var T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae j
	_, _, _, _, _ = r, A, P, Y, aa
	l = m.G0
	c = l - 176
	m.G0 = c
	d = Fn15194(m, c+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn65737(m, c+12, l1+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	r = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	f = c + 12
e:
	s = *I(p.Add(a, v(u(c))+16))
	if e < 0 {
		goto f
	}
	g = e
g:
	t = Fn9639(m, d+8, f, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))) = b(x)
	y = Fn9639(m, t, c+175, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	A = Fn8125(m, y, ac)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	H = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < H {
		goto h
	}
	K = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, K, L&2147483647)
	a = m.M
h:
	h = 12
	Fn15195(m, l0, d+h, c+h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+R)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 9686584
	U = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = U
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < V {
		goto i
	}
	W = *I(p.Add(a, v(u(d))+44))
	X = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, W, X&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	Y = Fn8423(m, d+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn8075(m, d+64)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = c + 176
		return
	}
a:
	return
b:
	O = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn15197(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
c:
	D = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, F, G&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
d:
	f = q
	goto e
f:
	g = s
	goto g
}
func Fn65756(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var an, b, g, w, x, y, z, h, ao, l, ap, A, B, aq, c, C i
	var D, s, E, F, ar, d, e, G, H, K, as, n, at, L, o, q i
	var N, O, P, Q, R, S, T, U, V, W, X, t, Y, Z, aa, ab i
	var ac, au, ad, ae i
	var af, ag, ah, r, av, aw, ax, ay, az, aA, aB, aC, aD, ai, aj, f j
	var ak, al, am, aE, aF, aG j
	an = m.G0
	b = an - 64
	m.G0 = b
	if l4 == 1 {
		goto g
	}
	g = l3
h:
	af = -1
	if l2 != af {
		goto i
	}
	if g == 0 {
		r = af
		goto j
	}
i:
	if g != 0 {
		goto k
	}
	ag = 0
l:
	if l2 == -1 {
		goto m
	}
	ah = 0
n:
	r = l2 + base.I64_extend_i32_u(g) + ah
j:
	w = base.B2i32(v(r) < 262145) + base.B2i32(v(r) < 131073) + base.B2i32(v(r) < 16385)
	if l1 != 0 {
		goto o
	}
	z = 3
p:
	h = w*644 + z*28
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[78]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = ao
	av = *J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[79]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[80]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 14723296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ax
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aq
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = aC
	aD = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(b))) = aD
	switch l4 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		f = l2
		c = l3
	}
b:
	if 536870912 < u(c) {
		goto c
	}
	if 536870912 < v(f) {
		goto c
	}
	C = *I(p.Add(a, u(b)))
	D = c + base.I32_wrap_i64(f)
	if u(D) < 64 {
		goto t
	}
	s = 32 - base.I32_clz(D+-1)
u:
	if u(C) < u(s) {
		goto v
	}
	E = s
w:
	d = E
x:
	if c == 0 {
		e = d
		goto a
	}
	ak = j(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	al = base.I64_extend_i32_u(c)
	if v(f+al) <= v(ak) {
		e = d
		goto a
	}
	am = ak + al
	if 1073741823 < v(am) {
		e = 30
		goto a
	}
	e = 32 - base.I32_clz(base.I32_wrap_i64(am)+-1)
a:
	G = *I(p.Add(a, v(u(b))+8))
	H = e + 1
	if u(G) < u(H) {
		goto y
	}
	K = H
z:
	*I(p.Add(a, v(u(b))+8)) = K
	as = *I(p.Add(a, v(u(b))+4))
	n = *I(p.Add(a, v(u(b))+24))
	at = base.B2i32(5 < u(n))
	if u(as-at) <= u(e) {
		o = n
		q = d
		goto d
	}
	if 5 < u(n) {
		goto A
	}
	L = 0
B:
	*I(p.Add(a, v(u(b))+4)) = e - L
	o = n
	q = d
d:
	N = 10
	if u(N) < u(q) {
		goto C
	}
	O = N
D:
	*I(p.Add(a, u(b))) = O
	if l4 != 2 {
		goto e
	}
	if u(o+-3) < 4294967294 {
		goto e
	}
	P = *I(p.Add(a, v(u(b))+8))
	Q = 24
	if u(P) < u(Q) {
		goto E
	}
	R = Q
F:
	*I(p.Add(a, v(u(b))+8)) = R
	S = *I(p.Add(a, v(u(b))+4))
	T = 24
	if u(S) < u(T) {
		goto G
	}
	U = T
H:
	*I(p.Add(a, v(u(b))+4)) = U
f:
	aE = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aE
	ac = 24
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b+ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ac)), 0, 4))) = au
	ad = 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(b+ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ad)), 0, 8))) = aF
	ae = 8
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(b+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ae)), 0, 8))) = aG
	m.G0 = b + 64
	return
g:
	g = 0
	goto h
k:
	ag = 500
	goto l
m:
	ah = ag
	goto n
I:
	l = w * 644
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l+i(k[79]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = ay
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[78]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = ap
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l+i(k[80]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 14723296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aA
	A = -131072
	if u(A) < u(l1) {
		goto J
	}
	B = A
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 0 - B
	goto q
o:
	if l1 < 0 {
		goto I
	}
	x = 22
	if u(l1) < u(x) {
		goto L
	}
	y = x
M:
	z = y
	goto p
L:
	y = l1
	goto M
J:
	B = l1
	goto K
r:
	f = l2
	c = 0
	goto b
s:
	if l3 != 0 {
		goto N
	}
	ai = l2
O:
	if l2 == -1 {
		goto P
	}
	aj = l2
Q:
	f = aj
	c = l3
	goto b
N:
	ai = 513
	goto O
P:
	aj = ai
	goto Q
c:
	F = *I(p.Add(a, u(b)))
	if f != -1 {
		d = F
		goto x
	}
	ar = *I(p.Add(a, v(u(b))+24))
	o = ar
	q = F
	goto d
t:
	s = 6
	goto u
v:
	E = C
	goto w
y:
	K = G
	goto z
A:
	L = -1
	goto B
C:
	O = q
	goto D
e:
	if u(o+-6) < 4294967293 {
		goto f
	}
	V = *I(p.Add(a, v(u(b))+8))
	W = *I(p.Add(a, v(u(b))+12))
	X = 4
	if u(X) < u(W) {
		goto R
	}
	t = X
S:
	Y = 6
	if u(t) < u(Y) {
		goto T
	}
	Z = Y
U:
	aa = Z | 24
	if u(V) < u(aa) {
		goto V
	}
	ab = aa
W:
	*I(p.Add(a, v(u(b))+8)) = ab
	goto f
E:
	R = P
	goto F
G:
	U = S
	goto H
R:
	t = W
	goto S
T:
	Z = t
	goto U
V:
	ab = V
	goto W
}
