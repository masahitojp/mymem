package p195

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p194"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, e, x, y, z, A, B, C, D, E, F, G, f, H, o i
	var q, r, s, t, J, K, L, N, g, h, O, P, Q, R, j, S i
	var d, T, U, V, k, W, X, Y, Z, aa, l, ab, ac, ad, n, ae i
	var b i
	_, _, _ = E, K, N
	w = m.G0
	c = w - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(e+-768) < 5 {
		goto c
	}
	switch e + -65277 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	if e != 256 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 584, 4))) = 32
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+584)) = 0
e:
	b = 1
b:
	m.G0 = c + 16
	return b
d:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 523323, 366, 455594)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 80, 259, n, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = n
	goto b
g:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 523323, 428, 455594)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 80, 302, l, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = l
	goto b
f:
	y = *I(p.Add(a, v(u(l0))+20))
	z = Fn9558(m, y)
	a = m.M
	if z != 0 {
		b = 0
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 492, 4)))
	C = Fn9558(m, B)
	a = m.M
	if C == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(l0))+20))
	E = Fn9562(m, D)
	a = m.M
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 523323, 396, 455594)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 277, f, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = f
	goto b
h:
	o = *I(p.Add(a, v(u(l0))+2264))
	q = *I(p.Add(a, v(u(l0))+1896))
	if q != 0 {
		t = q
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 280, 4)))
	if r != 0 {
		goto j
	}
	s = 117
k:
	t = s
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 492, 4)))
	K = Fn9562(m, J)
	a = m.M
	L = *I(p.Add(a, v(u(l0))+20))
	N = Fn9562(m, L)
	a = m.M
	g = l1 + 588
	h = *I(p.Add(a, v(u(l1))+584))
	if h == 0 {
		goto l
	}
	base.MemoryFill(m, g, i(0), h)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	O = m.T0[t].(func(*base.Module, i, i, i) i)(m, l0, g, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 523323, 411, 455594)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 301, j, j)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		b = j
		goto b
	}
a:
	return 0
j:
	s = r
	goto k
m:
	d = *I(p.Add(a, v(u(c))+12))
	if d == 0 {
		goto n
	}
	T = *I(p.Add(a, v(u(l1))+584))
	if u(d) <= u(T) {
		goto o
	}
n:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 523323, 421, 455594)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 303, k, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = k
	goto b
o:
	*I(p.Add(a, v(u(l1))+584)) = d
	X = Fn268(m, l0, g, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, d, E, F, G, k, H, r, s, l, J, K, e, t, f i
	var g, w, L, N, h, O, P, n, Q, x, j, R, S, T, o, U i
	var V, y, W, X, z, Y, Z, aa, ab, ac, A, ad, ae, af, ag, ah i
	var q, ai, b, aj, ak, C i
	D = m.G0
	c = D - 16
	m.G0 = c
	d = Fn4783(m, 340)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531317, 2722, 150190)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 524303, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = k
b:
	Fn4796(m, d, 49)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn5604(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
e:
	m.G0 = c + 16
	return C
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(r) < 2 {
		goto c
	}
	s = r + -2
	l = *I(p.Add(a, u(l1)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	e = J<<8 | K
	if u(s) < u(e) {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = s - e
	t = l + 2
	*I(p.Add(a, u(l1))) = t + e
	f = e
	g = t
f:
	if f == 0 {
		goto g
	}
	if f == 1 {
		goto h
	}
	w = f + -2
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	h = L<<8 | N
	if u(h) <= u(w) {
		goto i
	}
h:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531317, 2737, 150190)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 50, 159, n, n)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = n
		goto b
	}
a:
	return 0
c:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531317, 2727, 150190)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 50, 159, q, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = q
	goto b
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	Fn4796(m, ae, 49)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+652)) = d
	C = 1
	goto e
i:
	x = g + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	j = Fn5601(m, 0, c+12, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 531317, 2743, 150190)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 50, 524301, o, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = o
	goto b
j:
	V = *I(p.Add(a, v(u(c))+12))
	y = x + h
	if V == y {
		goto k
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 531317, 2747, 150190)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 50, 131, z, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = j
	goto b
k:
	Z = Fn4792(m, d, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 531317, 2752, 150190)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	Fn863(m, l0, 80, 524303, A, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = j
	goto b
l:
	f = w - h
	g = y
	goto f
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, Z, C, aa, f, o, D, E, F, c, g, G, H, q, J, K i
	var L, N, d, r, h, O, P, e, Q, b, j, ab, R, s, T, k i
	var t, w, ac, U, x, l, y, z, A, n, ad, ae, V, af, W, ag i
	var ah, X, ai i
	if 0 < l4 {
		goto e
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 531733, 56, 97841)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 13, 224, C, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	return 128
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	D = 31
	E = o & D
	if E != D {
		goto g
	}
	if l4 == 1 {
		goto b
	}
	F = 0
	c = l4 + -2
	g = f + 2
h:
	G = F << 7
	H = -1
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 1))))
	if H < q {
		goto i
	}
	if c == 0 {
		goto b
	}
	J = G | q&127
	if J <= 16777215 {
		F = J
		c = c + -1
		g = g + 1
		goto h
	}
b:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531733, 105, 97841)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 13, 123, X, X)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto f
	}
a:
	return 0
c:
	r = o & 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o & 192
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h != -128 {
		goto j
	}
	O = 1
	x = O
	l = 0
	y = d + O
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	if r != 0 {
		z = x
		A = l
		n = y
		goto d
	}
	if h == -128 {
		goto b
	}
	z = x
	A = l
	n = y
d:
	if A <= l4+f-n {
		W = r
		goto l
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531733, 95, 97841)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 13, 155, V, V)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	W = r | 128
l:
	*I(p.Add(a, u(l0))) = n
	return W | z
g:
	K = l4 + -1
	if K == 0 {
		goto b
	}
	L = E
	N = K
	d = f + 1
	goto c
i:
	if c == 0 {
		goto b
	}
	L = G | q
	N = c
	d = g
	goto c
j:
	P = d + 1
	e = h & 127
	Q = 0
	if !(h < Q) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
		z = Q
		A = e
		n = P
		goto d
	}
	if u(N) <= u(e) {
		goto b
	}
	b = 0 - e
	j = P
m:
	if b != 0 {
		goto n
	}
	s = d + e + 1
o:
	T = 0
	k = T
	t = s
	w = T - b
p:
	if w < 1 {
		goto q
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	k = k<<8 | ac
	t = t + 1
	w = w + -1
	goto p
r:
	if 4 < u(0-b) {
		goto b
	}
	s = j
	goto o
n:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if ab != 0 {
		goto r
	}
	R = 1
	b = b + R
	j = j + R
	goto m
q:
	U = 0
	if k < U {
		goto b
	}
	x = U
	l = k
	y = s - b
	goto k
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, c, y, z, j, A, C, D, E, k, F, G, d, l, H, J i
	var K, L, n, N, o, q, O, P, Q, R, S, T, r, U, V, W i
	var e, s, X, Y, t, Z, aa, ab, f, ac, ad, ae, g, af, ag, ah i
	var ai, w, aj, ak, al, am, h, an, b i
	_, _ = H, V
	x = m.G0
	c = x - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 524254, 251, 70403)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 150, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = c + 16
	return b
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if C == 512 {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 524254, 256, 70403)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 151, k, k)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto b
	}
a:
	return 0
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if G == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = Fn2576(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	n = 0
	if l1 == n {
		o = n
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = N
h:
	q = m.T0[L].(func(*base.Module, i, i, i, i, i, i) i)(m, K, l1, l2, o, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < q {
		goto c
	}
	P = Fn2579(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 524254, 268, 70403)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(d))+4))
	if l != 0 {
		goto i
	}
	r = 9359917
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = T
	Fn2574(m, 6, 232, 173845, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = Fn2580(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = q
	goto b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if e == 0 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if s != 0 {
		goto l
	}
k:
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 524254, 275, 70403)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 150, t, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = -2
	goto b
i:
	r = l
	goto j
l:
	aa = i(*B(p.Add(a, v(u(e))+4)))
	if aa&2 == 0 {
		w = s
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	f = Fn3275(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 524254, 278, 70403)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 163, g, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = g
	goto b
n:
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 524254, 278, 70403)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 155, h, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = h
	goto b
d:
	aj = m.T0[w].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = aj
	goto b
m:
	if l1 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
		b = 1
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(ag) < u(f) {
		goto n
	}
	ah = *I(p.Add(a, v(u(l0))+64))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 80, 4)))
	w = ai
	goto d
}
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, c, y, z, j, A, C, D, E, k, F, G, d, l, H, J i
	var K, L, n, N, o, q, O, P, Q, R, S, T, r, U, V, W i
	var e, s, X, Y, t, Z, aa, ab, f, ac, ad, ae, g, af, ag, ah i
	var ai, w, aj, ak, al, am, h, an, b i
	_, _ = H, V
	x = m.G0
	c = x - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 524254, 300, 70509)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 150, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = c + 16
	return b
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if C == 1024 {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 524254, 305, 70509)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 151, k, k)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto b
	}
a:
	return 0
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if G == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = Fn2576(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	n = 0
	if l1 == n {
		o = n
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = N
h:
	q = m.T0[L].(func(*base.Module, i, i, i, i, i, i) i)(m, K, l1, l2, o, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < q {
		goto c
	}
	P = Fn2579(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 524254, 317, 70509)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(d))+4))
	if l != 0 {
		goto i
	}
	r = 9359917
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = T
	Fn2574(m, 6, 232, 173859, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = Fn2580(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = q
	goto b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if e == 0 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if s != 0 {
		goto l
	}
k:
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 524254, 325, 70509)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 150, t, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = -2
	goto b
i:
	r = l
	goto j
l:
	aa = i(*B(p.Add(a, v(u(e))+4)))
	if aa&2 == 0 {
		w = s
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	f = Fn3275(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 524254, 328, 70509)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 163, g, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = g
	goto b
n:
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 524254, 328, 70509)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 155, h, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = h
	goto b
d:
	aj = m.T0[w].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = aj
	goto b
m:
	if l1 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
		b = 1
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(ag) < u(f) {
		goto n
	}
	ah = *I(p.Add(a, v(u(l0))+64))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 88, 4)))
	w = ai
	goto d
}
func Fn2869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, Q, q, R, S, d, T, r, U, V, z, W, h, A, l i
	var X, C, Y, Z, e, s, D, aa, ab, ac, ad, t, ae, af, ag, ah i
	var w, E, ai, aj, ak, F, al, G, f, H, x, g, am, an, ao, K i
	var ap, L, aq, ar, n, y, as, at, au, av, aw, N, O, ax, ay, o i
	var az, aA, aB j
	_, _ = aj, ar
	P = m.G0
	c = P - 64
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = Fn2871(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	d = Fn3537(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = r
	if q == r {
		goto e
	}
	if d != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 527483, 362, 334468)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 59, 524550, z, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = r
b:
	m.G0 = c + 64
	return o
a:
	return 0
f:
	if l2 != 0 {
		goto g
	}
	h = 9359917
h:
	A = 1
	if l1 != 0 {
		goto i
	}
	e = 0
	s = A
d:
	D = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 9490672, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aa
	az = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = az
	aA = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aA
	aB = *J(p.Add(a, k[2]))
	*J(p.Add(a, v(u(c))+32)) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	ac = ab & 254
	*B(p.Add(a, v(u(l0))+20)) = b(ac)
	*I(p.Add(a, v(u(c))+28)) = D
	ad = *I(p.Add(a, u(l0)))
	t = Fn3508(m, ad, 20, c+28, D, c+32, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = t
	if t == 0 {
		F = e
		goto j
	}
	if s == 0 {
		w = e
		E = t
		goto k
	}
	af = Fn3536(m, d, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+60))
	w = af
	E = ah
k:
	ai = *I(p.Add(a, v(u(c))+28))
	aj = Fn4399(m, q, ai, w, h, E, 834, 835)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = w
j:
	al = i(*B(p.Add(a, v(u(l0))+20)))
	if al&1 != 0 {
		goto l
	}
	G = 524556
m:
	f = F
	H = G
n:
	x = *I(p.Add(a, v(u(c))+60))
	if l1|f == 0 {
		o = x
		goto b
	}
	if x != 0 {
		o = x
		goto b
	}
	if l1 != 0 {
		y = l1
		goto o
	}
	g = 0
	if d == g {
		n = g
		goto c
	}
	if f < 1 {
		n = g
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	an = Fn4026(m, am)
	a = m.M
	if an == 0 {
		n = g
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	K = Fn4798(m, ao, f+-1)
	a = m.M
	if K != 0 {
		goto p
	}
	L = 0
q:
	aq = *I(p.Add(a, v(u(d))+8))
	ar = Fn4028(m, aq)
	a = m.M
	n = L
c:
	y = n
o:
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 527483, 419, 334468)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l0)))
	av = Fn3501(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 != 0 {
		goto r
	}
	N = 1017381
s:
	*I(p.Add(a, v(u(c))+12)) = N
	*I(p.Add(a, v(u(c))+8)) = f
	if y != 0 {
		goto t
	}
	O = 1017381
u:
	*I(p.Add(a, v(u(c))+4)) = O
	*I(p.Add(a, u(c))) = av
	Fn2574(m, 59, H, 1422224, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(c))+60))
	o = ay
	goto b
g:
	h = l2
	goto h
i:
	l = Fn3536(m, d, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l == 0 {
		e = 0
		s = A
		goto d
	}
	C = 0
	Y = Fn4398(m, q, C, l, h, c+60)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = l
		H = 524557
		goto n
	}
	e = l
	s = C
	goto d
l:
	G = 524557
	goto m
p:
	ap = Fn4798(m, K, g)
	a = m.M
	L = ap
	goto q
r:
	N = l2
	goto s
t:
	O = y
	goto u
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, c, d, h, n, W, D, E, k, o, F, X, Y, Z, aa, G i
	var ab, H, e, q, f, K, ac, r, L, N, O, P, Q, s, R, t i
	var S, g, T, ad, ae, af, ag, ah, w, x, y, z, ai, aj, ak, A i
	var l, al, am, C i
	var an, ao, U, ap, aq, ar, as j
	V = m.G0
	c = V - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	h = *I(p.Add(a, v(u(l0))+40))
	n = i(*B(p.Add(a, u(l0))))
	if n&64 != 0 {
		goto e
	}
	m.T0[h].(func(*base.Module, i, i, i))(m, l0, l0+16, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	an = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = an + 1
e:
	D = n & 7
	*B(p.Add(a, u(l0))) = b(D)
	E = D ^ 15
	k = E
	o = 0
f:
	if k == 15 {
		goto g
	}
	F = l0 + k
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	Y = 0
	*B(p.Add(a, u(F))) = b(Y)
	k = k + 1
	o = (o | X) << 8
	goto f
a:
	return 0
g:
	Z = i(*B(p.Add(a, v(u(l0))+15)))
	aa = 1
	*B(p.Add(a, v(u(l0))+15)) = b(aa)
	if o|Z == l3 {
		goto h
	}
	C = -1
c:
	m.G0 = c + 16
	return C
h:
	ao = *J(p.Add(a, v(u(l0))+32))
	U = ao + base.I64_extend_i32_u(i(u(l3+15)>>3)|1)
	*J(p.Add(a, v(u(l0))+32)) = U
	if !(v(U) <= 2305843009213693952) {
		C = -2
		goto c
	}
	if u(l3) < 16 {
		goto i
	}
	G = i(u(l3) >> 4)
	m.T0[l4].(func(*base.Module, i, i, i, i, i, i))(m, l1, l2, G, d, l0, l0+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = l3 & 15
	if H == 0 {
		goto b
	}
	e = G
	q = 0
	f = 15
d:
	K = l0 + f
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	r = q + e&255 + ac
	*B(p.Add(a, u(K))) = b(r)
	if f == 8 {
		goto j
	}
	L = f + -1
	N = 8
	O = i(u(r) >> (uint(N) % 32))
	P = i(u(e) >> (uint(N) % 32))
	if 255 < u(e) {
		e = P
		q = O
		f = L
		goto d
	}
	if 255 < u(r) {
		e = P
		q = O
		f = L
		goto d
	}
j:
	Q = l3 & -16
	s = l1 + Q
	R = l2 + Q
	t = H
k:
	S = l0 + 16
	g = 0
l:
	if t == g {
		goto m
	}
	T = l0 + g + 16
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+g)), 0, 1))))
	af = ad ^ ae
	*B(p.Add(a, u(T))) = b(af)
	g = g + 1
	goto l
b:
	l = E
n:
	if l == 16 {
		goto o
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 1))) = b(al)
	l = l + 1
	goto n
i:
	if l3 == 0 {
		goto b
	}
	s = l1
	R = l2
	t = l3
	goto k
m:
	m.T0[h].(func(*base.Module, i, i, i))(m, S, S, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, i, i, i))(m, l0, c, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = s
	x = R
	y = t
	z = c
p:
	if y == 0 {
		goto b
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ak = ai ^ aj
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ak)
	A = 1
	w = w + A
	x = x + A
	y = y + -1
	z = z + A
	goto p
o:
	m.T0[h].(func(*base.Module, i, i, i))(m, l0, c, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*B(p.Add(a, u(l0))) = b(n)
	ap = *J(p.Add(a, v(u(l0))+16))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ap ^ aq
	ar = *J(p.Add(a, v(u(l0))+24))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+24)) = ar ^ as
	C = 0
	goto c
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, ax, q, ay, az, aA, Z, aB, aC, aD, aE, aF, r, aG, aH, aI i
	var aJ, aK, f, aL, aa, aM, F, G, aN, aO, ab, h, ac, aP, ad, H i
	var K, aQ, aR, aS, g, L, aT, s, y, aU, ae, k, t, w, c, af i
	var aV, ag, N, O, aW, aX, aY, d, aZ, ah, P, ai, z, aj, ak, Q i
	var e, x, al, l, b, A, a0, am, an, a1, a2, ao, a3, a4, a5, a6 i
	var a7, a8, R, n, ap, aq, ar, S, a9, T, U, as, C, D, E, V i
	var o, ba, bb, bc, bd, be, at, bf, W, X, au, av, bg, bh, bi, aw i
	var bj, bk j
	_, _ = aH, bh
	Y = 0
	if l3 == Y {
		q = Y
		goto v
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = ax
v:
	if l0 == 0 {
		goto b
	}
	if l1 < 1 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = Fn3492(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto w
	}
	Z = 0
	aB = Fn3692(m, 64, Z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		aw = Z
		goto j
	}
w:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aE = Fn4026(m, aD)
	a = m.M
	if aE == 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+4))
	r = Fn4362(m, aF, base.I64_extend_i32_u(l1))
	a = m.M
	if r != 0 {
		goto x
	}
	if l0 == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+8))
	aH = Fn4028(m, aG)
	a = m.M
b:
	return 0
j:
	return aw
a:
	return 0
x:
	if l2 != 0 {
		goto y
	}
	f = 0
z:
	aL = *I(p.Add(a, u(l0)))
	aa = Fn3499(m, aL, 14)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aa == 0 {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if F == 0 {
		goto k
	}
	if f != 0 {
		goto A
	}
	s = F
	y = 0
l:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))))
	ae = 0
	k = ae
	t = ae
	w = 0
	c = -1
B:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if af != 0 {
		goto C
	}
	ag = -1
D:
	if ag <= k {
		goto E
	}
	N = *I(p.Add(a, v(u(r))+4))
	O = 0
	if N == O {
		d = O
		goto e
	}
	if k < 0 {
		d = O
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if aW <= k {
		d = 0
		goto e
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+k<<2)), 0, 4)))
	d = aY
e:
	if d == 0 {
		C = t
		D = w
		E = c
		goto c
	}
	if q == 0 {
		goto F
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aZ != q {
		C = t
		D = w
		E = c
		goto c
	}
F:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	P = 0
	ai = *I(p.Add(a, u(s)))
	z = P
	aj = P
	ak = P
G:
	Q = ah + 8 + z*24
	e = aj
	x = ak
H:
	if ai < x {
		goto I
	}
	al = ai
J:
	l = x
	b = s + x*24
K:
	if al == l {
		n = e
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if A != 2 {
		goto L
	}
	l = l + 1
	b = b + 24
	goto K
y:
	aI = *I(p.Add(a, u(l0)))
	aJ = Fn4413(m, aI, l2, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = aJ
	goto z
n:
	if l0 == 0 {
		goto M
	}
	bg = *I(p.Add(a, v(u(l0))+8))
	bh = Fn4028(m, bg)
	a = m.M
M:
	Fn4415(m, av)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = au
	goto j
f:
	au = 0
	av = X
	goto n
g:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, ba)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto N
	}
	W = 0
o:
	au = W
	av = V
	goto n
k:
	if f != 0 {
		s = f
		y = f
		goto l
	}
	ab = 0
	h = ab
O:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if ac != 0 {
		goto P
	}
	ad = -1
Q:
	if ad <= h {
		X = ab
		goto f
	}
	H = *I(p.Add(a, v(u(r))+4))
	K = 0
	if H == K {
		g = K
		goto h
	}
	if h < 0 {
		g = K
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aQ <= h {
		g = 0
		goto h
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+h<<2)), 0, 4)))
	g = aS
h:
	if g == 0 {
		goto R
	}
	L = 0
	if q == L {
		V = L
		o = g
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aT == q {
		V = L
		o = g
		goto g
	}
R:
	h = h + 1
	goto O
A:
	G = Fn4416(m, f, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn4415(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if G != 0 {
		s = G
		y = G
		goto l
	}
	X = 0
	goto f
P:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = aP
	goto Q
c:
	k = k + 1
	t = C
	w = D
	c = E
	goto B
p:
	V = y
	o = as
	goto g
E:
	if w == 0 {
		X = y
		goto f
	}
	as = t
	goto p
C:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = aV
	goto D
S:
	if c < n {
		goto T
	}
	S = c
U:
	a9 = base.B2i32(n <= c)
	if n <= c {
		goto V
	}
	T = d
W:
	if n <= c {
		goto X
	}
	U = 1
Y:
	if a9 == 0 {
		goto Z
	}
	C = T
	D = U
	E = S
	goto c
q:
	z = z + 1
	aj = aq
	ak = ar
	goto G
r:
	aq = ap
	ar = l + 1
	goto q
m:
	goto S
aa:
	n = -1
	goto m
I:
	al = x
	goto J
L:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if a0 <= z {
		goto s
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if an < am {
		aq = e
		ar = l
		goto q
	}
	if am != an {
		goto s
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if a1 != a2 {
		ao = 1
		goto ab
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	ao = base.B2i32(bj != bk)
ab:
	if A != ao {
		goto ac
	}
	ap = e + 1
	goto r
i:
	goto aa
s:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	switch a4 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
t:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if a8&1 == 0 {
		goto i
	}
	R = e
u:
	e = R
	x = l + 1
	goto H
ac:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if a3&1 != 0 {
		ap = e
		goto r
	}
	goto i
d:
	R = e + 1
	goto u
ad:
	switch A {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		goto d
	}
ae:
	if A == 1 {
		goto d
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if a5&1 == 0 {
		goto i
	}
	R = e
	goto u
af:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	if a7 != 2 {
		goto t
	}
	goto d
ag:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	if a6 != 2 {
		goto d
	}
	goto t
T:
	S = n
	goto U
V:
	T = t
	goto W
X:
	U = w
	goto Y
Z:
	if aU&1 != 0 {
		C = T
		D = U
		E = S
		goto c
	}
	as = d
	goto p
N:
	be = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = be
	at = 1
	if l3 == 0 {
		W = at
		goto o
	}
	bf = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bf
	W = at
	goto o
}
func Fn4753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, cU, f8, cV, dC, dD, f9, c, ga, gb, gc, gd, ge, gf, gg, gh i
	var j, cW, cX, bV, bL, S, cY, bW, bC, L, ce, e, l, f, dE, gi i
	var cZ, gj, gk, gl, dF, gm, gn, gp, gq, dG, gr, gs, gt, gu, dH, cf i
	var dI, cg, dJ, ch, dK, ci, dL, cj, dM, ck, dN, cl, dO, cm, dP, cn i
	var dQ, co, dR, cp, dS, cq, dT, t, w, x, y, z, A, dU, ae, aO i
	var dV, af, aP, dW, ag, aQ, dX, ah, aR, dY, ai, aS, dZ, aj, aT, d0 i
	var ak, aU, d1, al, aV, d2, am, aW, d3, an, aX, d4, ao, aY, d5, ap i
	var aZ, d6, aq, a0, d7, bD, bM, d8, bX, bY, d9, r, N, T, bE, U i
	var bZ, bN, c0, c1, b0, ea, c2, eb, C, O, ec, ed, cr, a1, V, a2 i
	var gv, gw, cs, W, X, o, bO, gx, c3, ct, ee, ef, eg, gy, gz, c4 i
	var eh, ei, ej, c5, ek, gA, gB, c6, el, em, en, c7, gC, gD, c8, eo i
	var ep, gE, c9, da, eq, er, gF, db, dc, es, et, gG, dd, de, eu, a3 i
	var a4, a5, a6, a7, gH, ev, ar, gI, a8, ew, as, gJ, a9, ex, at, gK i
	var ba, ey, au, gL, bb, ez, av, gM, bc, eA, bF, gN, bP, eB, b1, gO i
	var b2, eC, eD, eE, eF, eG, eH, eI, eJ, eK, df, eL, cu, cv, cw, cx i
	var cy, gP, d, gQ, gR, gS, gT, gU, gV, gW, gX, k, dg, dh, b3, bQ i
	var Y, di, b4, bG, P, cz, g, n, h, eM, gY, dj, gZ, g0, g1, eN i
	var g2, g3, g4, g5, eO, g6, g7, g8, g9, eP, cA, eQ, cB, eR, cC, eS i
	var cD, eT, cE, eU, cF, eV, cG, eW, cH, eX, cI, eY, cJ, eZ, cK, e0 i
	var cL, e1, D, E, F, G, H, J, e2, aw, bd, e3, ax, be, e4, ay i
	var bf, e5, az, bg, e6, aA, bh, e7, aB, bi, e8, aC, bj, e9, aD, bk i
	var fa, aE, bl, fb, aF, bm, fc, aG, bn, fd, aH, bo, fe, aI, bp, ff i
	var bH, bR, fg, b5, b6, fh, s, Q, Z, bI, aa, b7, bS, dk, dl, b8 i
	var fi, dm, fj, K, R, fk, fl, cM, bq, ab, br, ha, hb, cN, ac, ad i
	var q, bT, hc, dn, cO, fm, fn, fo, hd, he, do, fp, fq, fr, dp, fs i
	var hf, hg, dq, ft, fu, fv, dr, hh, hi, ds, fw, fx, hj, dt, du, fy i
	var fz, hk, dv, dw, fA, fB, hl, dx, dy, fC, bs, bt, bu, bv, bw, hm i
	var fD, aJ, hn, bx, fE, aK, ho, by, fF, aL, hp, bz, fG, aM, hq, bA i
	var fH, aN, hr, bB, fI, bJ, hs, bU, fJ, b9, ht, ca, fK, fL, fM, fN i
	var fO, fP, fQ, fR, fS, hu, cP, cb, cQ, fT, fU, fV, cc, cR, fW, fX i
	var fY, dz, fZ, dA, dB, cS, f0, f1, f2, f3, hv, cd, cT, f4, f5, f6 i
	var f7 i
	bK = l1 + 40
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f8 = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(bK+cU)), 0, 1))) = b(f8)
	cV = cU + 1
	if 57 <= u(cV) {
		goto c
	}
	df = cV
d:
	eL = 56 - df
	if eL == 0 {
		goto e
	}
	base.MemoryFill(m, bK+df, i(0), eL)
e:
	cu = *I(p.Add(a, v(u(l1))+36))
	cv = 24
	cw = 65280
	cx = 8
	*I(p.Add(a, v(u(l1))+96)) = cu<<(uint(cv)%32) | cu&cw<<(uint(cx)%32) | (i(u(cu)>>(uint(cx)%32))&cw | i(u(cu)>>(uint(cv)%32)))
	cy = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l1))+100)) = cy<<(uint(cv)%32) | cy&cw<<(uint(cx)%32) | (i(u(cy)>>(uint(cx)%32))&cw | i(u(cy)>>(uint(cv)%32)))
	gP = m.G0
	d = gP - 64
	gQ = *I(p.Add(a, v(u(l1))+28))
	gR = *I(p.Add(a, v(u(l1))+24))
	gS = *I(p.Add(a, v(u(l1))+20))
	gT = *I(p.Add(a, v(u(l1))+16))
	gU = *I(p.Add(a, v(u(l1))+12))
	gV = *I(p.Add(a, v(u(l1))+8))
	gW = *I(p.Add(a, v(u(l1))+4))
	gX = *I(p.Add(a, u(l1)))
	k = bK
	dg = 1
	dh = gQ
	b3 = gR
	bQ = gS
	Y = gT
	di = gU
	b4 = gV
	bG = gW
	P = gX
f:
	if dg == 0 {
		goto g
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	g = 24
	n = 65280
	h = 8
	eM = cz<<(uint(g)%32) | cz&n<<(uint(h)%32) | (i(u(cz)>>(uint(h)%32))&n | i(u(cz)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = eM
	gY = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	dj = 16
	gZ = i(*B(p.Add(a, v(u(k))+4)))
	g0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	g1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 1))))
	eN = gY<<(uint(dj)%32) | gZ<<(uint(g)%32) | g0<<(uint(h)%32) | g1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = eN
	g2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))))
	g3 = i(*B(p.Add(a, v(u(k))+8)))
	g4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 10, 1))))
	g5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	eO = g2<<(uint(dj)%32) | g3<<(uint(g)%32) | g4<<(uint(h)%32) | g5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = eO
	g6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 13, 1))))
	g7 = i(*B(p.Add(a, v(u(k))+12)))
	g8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 1))))
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 15, 1))))
	eP = g6<<(uint(dj)%32) | g7<<(uint(g)%32) | g8<<(uint(h)%32) | g9
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = eP
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	eQ = cA<<(uint(g)%32) | cA&n<<(uint(h)%32) | (i(u(cA)>>(uint(h)%32))&n | i(u(cA)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = eQ
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	eR = cB<<(uint(g)%32) | cB&n<<(uint(h)%32) | (i(u(cB)>>(uint(h)%32))&n | i(u(cB)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = eR
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	eS = cC<<(uint(g)%32) | cC&n<<(uint(h)%32) | (i(u(cC)>>(uint(h)%32))&n | i(u(cC)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = eS
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	eT = cD<<(uint(g)%32) | cD&n<<(uint(h)%32) | (i(u(cD)>>(uint(h)%32))&n | i(u(cD)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = eT
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	eU = cE<<(uint(g)%32) | cE&n<<(uint(h)%32) | (i(u(cE)>>(uint(h)%32))&n | i(u(cE)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = eU
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	eV = cF<<(uint(g)%32) | cF&n<<(uint(h)%32) | (i(u(cF)>>(uint(h)%32))&n | i(u(cF)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = eV
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	eW = cG<<(uint(g)%32) | cG&n<<(uint(h)%32) | (i(u(cG)>>(uint(h)%32))&n | i(u(cG)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = eW
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	eX = cH<<(uint(g)%32) | cH&n<<(uint(h)%32) | (i(u(cH)>>(uint(h)%32))&n | i(u(cH)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = eX
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	eY = cI<<(uint(g)%32) | cI&n<<(uint(h)%32) | (i(u(cI)>>(uint(h)%32))&n | i(u(cI)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = eY
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	eZ = cJ<<(uint(g)%32) | cJ&n<<(uint(h)%32) | (i(u(cJ)>>(uint(h)%32))&n | i(u(cJ)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = eZ
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	e0 = cK<<(uint(g)%32) | cK&n<<(uint(h)%32) | (i(u(cK)>>(uint(h)%32))&n | i(u(cK)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = e0
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	e1 = cL<<(uint(g)%32) | cL&n<<(uint(h)%32) | (i(u(cL)>>(uint(h)%32))&n | i(u(cL)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = e1
	D = 30
	E = 19
	F = 10
	G = 26
	H = 21
	J = 7
	e2 = base.I32_rotl(Y, G) ^ base.I32_rotl(Y, H) ^ base.I32_rotl(Y, J) + dh + ((bQ^b3)&Y ^ b3) + eM + 1116352408
	aw = (b4^bG)&P ^ b4&bG + (base.I32_rotl(P, D) ^ base.I32_rotl(P, E) ^ base.I32_rotl(P, F)) + e2
	bd = e2 + di
	e3 = b3 + ((Y^bQ)&bd ^ bQ) + (base.I32_rotl(bd, G) ^ base.I32_rotl(bd, H) ^ base.I32_rotl(bd, J)) + eN + 1899447441
	ax = base.I32_rotl(aw, D) ^ base.I32_rotl(aw, E) ^ base.I32_rotl(aw, F) + (aw&(bG^P) ^ bG&P) + e3
	be = e3 + b4
	e4 = bQ + eO + ((bd^Y)&be ^ Y) + (base.I32_rotl(be, G) ^ base.I32_rotl(be, H) ^ base.I32_rotl(be, J)) + -1245643825
	ay = base.I32_rotl(ax, D) ^ base.I32_rotl(ax, E) ^ base.I32_rotl(ax, F) + (ax&(aw^P) ^ aw&P) + e4
	bf = e4 + bG
	e5 = Y + eP + ((be^bd)&bf ^ bd) + (base.I32_rotl(bf, G) ^ base.I32_rotl(bf, H) ^ base.I32_rotl(bf, J)) + -373957723
	az = base.I32_rotl(ay, D) ^ base.I32_rotl(ay, E) ^ base.I32_rotl(ay, F) + (ay&(ax^aw) ^ ax&aw) + e5
	bg = e5 + P
	e6 = bd + eQ + ((bf^be)&bg ^ be) + (base.I32_rotl(bg, G) ^ base.I32_rotl(bg, H) ^ base.I32_rotl(bg, J)) + 961987163
	aA = base.I32_rotl(az, D) ^ base.I32_rotl(az, E) ^ base.I32_rotl(az, F) + (az&(ay^ax) ^ ay&ax) + e6
	bh = e6 + aw
	e7 = be + eR + ((bg^bf)&bh ^ bf) + (base.I32_rotl(bh, G) ^ base.I32_rotl(bh, H) ^ base.I32_rotl(bh, J)) + 1508970993
	aB = base.I32_rotl(aA, D) ^ base.I32_rotl(aA, E) ^ base.I32_rotl(aA, F) + (aA&(az^ay) ^ az&ay) + e7
	bi = e7 + ax
	e8 = bf + eS + ((bh^bg)&bi ^ bg) + (base.I32_rotl(bi, G) ^ base.I32_rotl(bi, H) ^ base.I32_rotl(bi, J)) + -1841331548
	aC = base.I32_rotl(aB, D) ^ base.I32_rotl(aB, E) ^ base.I32_rotl(aB, F) + (aB&(aA^az) ^ aA&az) + e8
	bj = e8 + ay
	e9 = bg + eT + ((bi^bh)&bj ^ bh) + (base.I32_rotl(bj, G) ^ base.I32_rotl(bj, H) ^ base.I32_rotl(bj, J)) + -1424204075
	aD = base.I32_rotl(aC, D) ^ base.I32_rotl(aC, E) ^ base.I32_rotl(aC, F) + (aC&(aB^aA) ^ aB&aA) + e9
	bk = e9 + az
	fa = bh + eU + ((bj^bi)&bk ^ bi) + (base.I32_rotl(bk, G) ^ base.I32_rotl(bk, H) ^ base.I32_rotl(bk, J)) + -670586216
	aE = base.I32_rotl(aD, D) ^ base.I32_rotl(aD, E) ^ base.I32_rotl(aD, F) + (aD&(aC^aB) ^ aC&aB) + fa
	bl = fa + aA
	fb = bi + eV + ((bk^bj)&bl ^ bj) + (base.I32_rotl(bl, G) ^ base.I32_rotl(bl, H) ^ base.I32_rotl(bl, J)) + 310598401
	aF = base.I32_rotl(aE, D) ^ base.I32_rotl(aE, E) ^ base.I32_rotl(aE, F) + (aE&(aD^aC) ^ aD&aC) + fb
	bm = fb + aB
	fc = bj + eW + ((bl^bk)&bm ^ bk) + (base.I32_rotl(bm, G) ^ base.I32_rotl(bm, H) ^ base.I32_rotl(bm, J)) + 607225278
	aG = base.I32_rotl(aF, D) ^ base.I32_rotl(aF, E) ^ base.I32_rotl(aF, F) + (aF&(aE^aD) ^ aE&aD) + fc
	bn = fc + aC
	fd = eX + bk + ((bm^bl)&bn ^ bl) + (base.I32_rotl(bn, G) ^ base.I32_rotl(bn, H) ^ base.I32_rotl(bn, J)) + 1426881987
	aH = base.I32_rotl(aG, D) ^ base.I32_rotl(aG, E) ^ base.I32_rotl(aG, F) + (aG&(aF^aE) ^ aF&aE) + fd
	bo = fd + aD
	fe = eY + bl + ((bn^bm)&bo ^ bm) + (base.I32_rotl(bo, G) ^ base.I32_rotl(bo, H) ^ base.I32_rotl(bo, J)) + 1925078388
	aI = base.I32_rotl(aH, D) ^ base.I32_rotl(aH, E) ^ base.I32_rotl(aH, F) + (aH&(aG^aF) ^ aG&aF) + fe
	bp = fe + aE
	ff = eZ + bm + ((bo^bn)&bp ^ bn) + (base.I32_rotl(bp, G) ^ base.I32_rotl(bp, H) ^ base.I32_rotl(bp, J)) + -2132889090
	bH = base.I32_rotl(aI, D) ^ base.I32_rotl(aI, E) ^ base.I32_rotl(aI, F) + (aI&(aH^aG) ^ aH&aG) + ff
	bR = ff + aF
	fg = e0 + bn + ((bp^bo)&bR ^ bo) + (base.I32_rotl(bR, G) ^ base.I32_rotl(bR, H) ^ base.I32_rotl(bR, J)) + -1680079193
	b5 = base.I32_rotl(bH, D) ^ base.I32_rotl(bH, E) ^ base.I32_rotl(bH, F) + (bH&(aI^aH) ^ aI&aH) + fg
	b6 = fg + aG
	fh = e1 + bo + ((bR^bp)&b6 ^ bp) + (base.I32_rotl(b6, G) ^ base.I32_rotl(b6, H) ^ base.I32_rotl(b6, J)) + -1046744716
	s = 31
	Q = base.I32_rotl(b5, D) ^ base.I32_rotl(b5, E) ^ base.I32_rotl(b5, F) + (b5&(bH^aI) ^ bH&aI) + fh
	Z = 9588800
	bI = b5
	aa = fh + aH
	b7 = bR
	bS = b6
	dk = bp
	dl = aI
	b8 = bH
h:
	fi = s + -15
	if 63 < u(fi) {
		goto i
	}
	dm = 8
	fj = fi & dm
	K = 2
	R = d + fj<<(uint(K)%32)
	fk = 9
	fl = d + (s+-14)&fk<<(uint(K)%32)
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 4)))
	bq = 25
	ab = 14
	br = 3
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(d+(s+-6)&fk<<(uint(K)%32))), 0, 4)))
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d+(s+-1)&ab<<(uint(K)%32))), 0, 4)))
	ac = 15
	ad = 13
	q = 10
	bT = base.I32_rotl(cM, bq) ^ base.I32_rotl(cM, ab) ^ i(u(cM)>>(uint(br)%32)) + ha + hb + (base.I32_rotl(cN, ac) ^ base.I32_rotl(cN, ad) ^ i(u(cN)>>(uint(q)%32)))
	*I(p.Add(a, u(R))) = bT
	hc = *I(p.Add(a, base.MemoryEA(m, v(u(d+(s+-5)&q<<(uint(K)%32))), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(d+s&ac<<(uint(K)%32))), 0, 4)))
	fm = cM + hc + (base.I32_rotl(dn, bq) ^ base.I32_rotl(dn, ab) ^ i(u(dn)>>(uint(br)%32))) + (base.I32_rotl(cO, ac) ^ base.I32_rotl(cO, ad) ^ i(u(cO)>>(uint(q)%32)))
	*I(p.Add(a, u(fl))) = fm
	fn = d + (s+-13)&q<<(uint(K)%32)
	fo = 11
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(d+(s+-4)&fo<<(uint(K)%32))), 0, 4)))
	he = *I(p.Add(a, base.MemoryEA(m, v(u(fn)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	fp = hd + (base.I32_rotl(bT, ac) ^ base.I32_rotl(bT, ad) ^ i(u(bT)>>(uint(q)%32))) + he + (base.I32_rotl(do, bq) ^ base.I32_rotl(do, ab) ^ i(u(do)>>(uint(br)%32)))
	*I(p.Add(a, u(fn))) = fp
	fq = d + (s+-12)&fo<<(uint(K)%32)
	fr = R + 16
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 4)))
	fs = 12
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(d+(s+-3)&fs<<(uint(K)%32))), 0, 4)))
	hg = *I(p.Add(a, base.MemoryEA(m, v(u(fq)), 0, 4)))
	dq = *I(p.Add(a, v(u(R))+4))
	ft = base.I32_rotl(dp, bq) ^ base.I32_rotl(dp, ab) ^ i(u(dp)>>(uint(br)%32)) + hf + hg + (base.I32_rotl(dq, ac) ^ base.I32_rotl(dq, ad) ^ i(u(dq)>>(uint(q)%32)))
	*I(p.Add(a, u(fq))) = ft
	fu = d + (s+-11)&fs<<(uint(K)%32)
	fv = R + 20
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 4)))
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(d+(s+-2)&ad<<(uint(K)%32))), 0, 4)))
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 4)))
	ds = *I(p.Add(a, v(u(R))+8))
	fw = base.I32_rotl(dr, bq) ^ base.I32_rotl(dr, ab) ^ i(u(dr)>>(uint(br)%32)) + hh + hi + (base.I32_rotl(ds, ac) ^ base.I32_rotl(ds, ad) ^ i(u(ds)>>(uint(q)%32)))
	*I(p.Add(a, u(fu))) = fw
	fx = d + (s+-10)&ad<<(uint(K)%32)
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(R+24)), 0, 4)))
	du = *I(p.Add(a, v(u(R))+12))
	fy = cN + hj + (base.I32_rotl(dt, bq) ^ base.I32_rotl(dt, ab) ^ i(u(dt)>>(uint(br)%32))) + (base.I32_rotl(du, ac) ^ base.I32_rotl(du, ad) ^ i(u(du)>>(uint(q)%32)))
	*I(p.Add(a, u(fx))) = fy
	fz = d + (s+-9)&ab<<(uint(K)%32)
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(fz)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(R+28)), 0, 4)))
	dw = *I(p.Add(a, u(fr)))
	fA = cO + hk + (base.I32_rotl(dv, bq) ^ base.I32_rotl(dv, ab) ^ i(u(dv)>>(uint(br)%32))) + (base.I32_rotl(dw, ac) ^ base.I32_rotl(dw, ad) ^ i(u(dw)>>(uint(q)%32)))
	*I(p.Add(a, u(fz))) = fA
	fB = d + (s+-8)&ac<<(uint(K)%32)
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(fB)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(d+(fj^dm)<<(uint(K)%32))), 0, 4)))
	dy = *I(p.Add(a, u(fv)))
	fC = hl + bT + (base.I32_rotl(dx, bq) ^ base.I32_rotl(dx, ab) ^ i(u(dx)>>(uint(br)%32))) + (base.I32_rotl(dy, ac) ^ base.I32_rotl(dy, ad) ^ i(u(dy)>>(uint(q)%32)))
	*I(p.Add(a, u(fB))) = fC
	bs = 30
	bt = 19
	bu = 26
	bv = 21
	bw = 7
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(Z+64)), 0, 4)))
	fD = dk + (base.I32_rotl(aa, bu) ^ base.I32_rotl(aa, bv) ^ base.I32_rotl(aa, bw)) + ((bS^b7)&aa ^ b7) + hm + bT
	aJ = base.I32_rotl(Q, bs) ^ base.I32_rotl(Q, bt) ^ base.I32_rotl(Q, q) + (Q&(bI^b8) ^ bI&b8) + fD
	hn = *I(p.Add(a, base.MemoryEA(m, v(u(Z+68)), 0, 4)))
	bx = fD + dl
	fE = hn + b7 + ((aa^bS)&bx ^ bS) + (base.I32_rotl(bx, bu) ^ base.I32_rotl(bx, bv) ^ base.I32_rotl(bx, bw)) + fm
	aK = base.I32_rotl(aJ, bs) ^ base.I32_rotl(aJ, bt) ^ base.I32_rotl(aJ, q) + (aJ&(Q^bI) ^ Q&bI) + fE
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(Z+72)), 0, 4)))
	by = fE + b8
	fF = ho + bS + fp + ((bx^aa)&by ^ aa) + (base.I32_rotl(by, bu) ^ base.I32_rotl(by, bv) ^ base.I32_rotl(by, bw))
	aL = base.I32_rotl(aK, bs) ^ base.I32_rotl(aK, bt) ^ base.I32_rotl(aK, q) + (aK&(aJ^Q) ^ aJ&Q) + fF
	hp = *I(p.Add(a, base.MemoryEA(m, v(u(Z+76)), 0, 4)))
	bz = fF + bI
	fG = hp + aa + ft + ((by^bx)&bz ^ bx) + (base.I32_rotl(bz, bu) ^ base.I32_rotl(bz, bv) ^ base.I32_rotl(bz, bw))
	aM = base.I32_rotl(aL, bs) ^ base.I32_rotl(aL, bt) ^ base.I32_rotl(aL, q) + (aL&(aK^aJ) ^ aK&aJ) + fG
	hq = *I(p.Add(a, base.MemoryEA(m, v(u(Z+80)), 0, 4)))
	bA = fG + Q
	fH = hq + bx + fw + ((bz^by)&bA ^ by) + (base.I32_rotl(bA, bu) ^ base.I32_rotl(bA, bv) ^ base.I32_rotl(bA, bw))
	aN = base.I32_rotl(aM, bs) ^ base.I32_rotl(aM, bt) ^ base.I32_rotl(aM, q) + (aM&(aL^aK) ^ aL&aK) + fH
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(Z+84)), 0, 4)))
	bB = fH + aJ
	fI = hr + by + fy + ((bA^bz)&bB ^ bz) + (base.I32_rotl(bB, bu) ^ base.I32_rotl(bB, bv) ^ base.I32_rotl(bB, bw))
	bJ = base.I32_rotl(aN, bs) ^ base.I32_rotl(aN, bt) ^ base.I32_rotl(aN, q) + (aN&(aM^aL) ^ aM&aL) + fI
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(Z+88)), 0, 4)))
	bU = fI + aK
	fJ = hs + bz + fA + ((bB^bA)&bU ^ bA) + (base.I32_rotl(bU, bu) ^ base.I32_rotl(bU, bv) ^ base.I32_rotl(bU, bw))
	b9 = base.I32_rotl(bJ, bs) ^ base.I32_rotl(bJ, bt) ^ base.I32_rotl(bJ, q) + (bJ&(aN^aM) ^ aN&aM) + fJ
	ht = *I(p.Add(a, base.MemoryEA(m, v(u(Z+92)), 0, 4)))
	ca = fJ + aL
	fK = ht + bA + fC + ((bU^bB)&ca ^ bB) + (base.I32_rotl(ca, bu) ^ base.I32_rotl(ca, bv) ^ base.I32_rotl(ca, bw))
	s = s + dm
	Q = base.I32_rotl(b9, bs) ^ base.I32_rotl(b9, bt) ^ base.I32_rotl(b9, q) + (b9&(bJ^aN) ^ bJ&aN) + fK
	Z = Z + 32
	bI = b9
	aa = fK + aM
	b7 = bU
	bS = ca
	dk = bB
	dl = aN
	b8 = bJ
	goto h
c:
	dC = 0
	dD = 63 - cU
	if dD == dC {
		goto j
	}
	base.MemoryFill(m, bK+cV, i(0), dD)
j:
	f9 = m.G0
	c = f9 - 64
	ga = *I(p.Add(a, v(u(l1))+28))
	gb = *I(p.Add(a, v(u(l1))+24))
	gc = *I(p.Add(a, v(u(l1))+20))
	gd = *I(p.Add(a, v(u(l1))+16))
	ge = *I(p.Add(a, v(u(l1))+12))
	gf = *I(p.Add(a, v(u(l1))+8))
	gg = *I(p.Add(a, v(u(l1))+4))
	gh = *I(p.Add(a, u(l1)))
	j = bK
	cW = 1
	cX = ga
	bV = gb
	bL = gc
	S = gd
	cY = ge
	bW = gf
	bC = gg
	L = gh
k:
	if cW == 0 {
		goto l
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = 24
	l = 65280
	f = 8
	dE = ce<<(uint(e)%32) | ce&l<<(uint(f)%32) | (i(u(ce)>>(uint(f)%32))&l | i(u(ce)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = dE
	gi = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 5, 1))))
	cZ = 16
	gj = i(*B(p.Add(a, v(u(j))+4)))
	gk = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))))
	gl = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 7, 1))))
	dF = gi<<(uint(cZ)%32) | gj<<(uint(e)%32) | gk<<(uint(f)%32) | gl
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = dF
	gm = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 9, 1))))
	gn = i(*B(p.Add(a, v(u(j))+8)))
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 10, 1))))
	gq = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	dG = gm<<(uint(cZ)%32) | gn<<(uint(e)%32) | gp<<(uint(f)%32) | gq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = dG
	gr = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 13, 1))))
	gs = i(*B(p.Add(a, v(u(j))+12)))
	gt = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 14, 1))))
	gu = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 15, 1))))
	dH = gr<<(uint(cZ)%32) | gs<<(uint(e)%32) | gt<<(uint(f)%32) | gu
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = dH
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	dI = cf<<(uint(e)%32) | cf&l<<(uint(f)%32) | (i(u(cf)>>(uint(f)%32))&l | i(u(cf)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = dI
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	dJ = cg<<(uint(e)%32) | cg&l<<(uint(f)%32) | (i(u(cg)>>(uint(f)%32))&l | i(u(cg)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = dJ
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	dK = ch<<(uint(e)%32) | ch&l<<(uint(f)%32) | (i(u(ch)>>(uint(f)%32))&l | i(u(ch)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = dK
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	dL = ci<<(uint(e)%32) | ci&l<<(uint(f)%32) | (i(u(ci)>>(uint(f)%32))&l | i(u(ci)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = dL
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	dM = cj<<(uint(e)%32) | cj&l<<(uint(f)%32) | (i(u(cj)>>(uint(f)%32))&l | i(u(cj)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = dM
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	dN = ck<<(uint(e)%32) | ck&l<<(uint(f)%32) | (i(u(ck)>>(uint(f)%32))&l | i(u(ck)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = dN
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	dO = cl<<(uint(e)%32) | cl&l<<(uint(f)%32) | (i(u(cl)>>(uint(f)%32))&l | i(u(cl)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = dO
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	dP = cm<<(uint(e)%32) | cm&l<<(uint(f)%32) | (i(u(cm)>>(uint(f)%32))&l | i(u(cm)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = dP
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	dQ = cn<<(uint(e)%32) | cn&l<<(uint(f)%32) | (i(u(cn)>>(uint(f)%32))&l | i(u(cn)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = dQ
	co = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	dR = co<<(uint(e)%32) | co&l<<(uint(f)%32) | (i(u(co)>>(uint(f)%32))&l | i(u(co)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = dR
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	dS = cp<<(uint(e)%32) | cp&l<<(uint(f)%32) | (i(u(cp)>>(uint(f)%32))&l | i(u(cp)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = dS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	dT = cq<<(uint(e)%32) | cq&l<<(uint(f)%32) | (i(u(cq)>>(uint(f)%32))&l | i(u(cq)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = dT
	t = 30
	w = 19
	x = 10
	y = 26
	z = 21
	A = 7
	dU = base.I32_rotl(S, y) ^ base.I32_rotl(S, z) ^ base.I32_rotl(S, A) + cX + ((bL^bV)&S ^ bV) + dE + 1116352408
	ae = (bW^bC)&L ^ bW&bC + (base.I32_rotl(L, t) ^ base.I32_rotl(L, w) ^ base.I32_rotl(L, x)) + dU
	aO = dU + cY
	dV = bV + ((S^bL)&aO ^ bL) + (base.I32_rotl(aO, y) ^ base.I32_rotl(aO, z) ^ base.I32_rotl(aO, A)) + dF + 1899447441
	af = base.I32_rotl(ae, t) ^ base.I32_rotl(ae, w) ^ base.I32_rotl(ae, x) + (ae&(bC^L) ^ bC&L) + dV
	aP = dV + bW
	dW = bL + dG + ((aO^S)&aP ^ S) + (base.I32_rotl(aP, y) ^ base.I32_rotl(aP, z) ^ base.I32_rotl(aP, A)) + -1245643825
	ag = base.I32_rotl(af, t) ^ base.I32_rotl(af, w) ^ base.I32_rotl(af, x) + (af&(ae^L) ^ ae&L) + dW
	aQ = dW + bC
	dX = S + dH + ((aP^aO)&aQ ^ aO) + (base.I32_rotl(aQ, y) ^ base.I32_rotl(aQ, z) ^ base.I32_rotl(aQ, A)) + -373957723
	ah = base.I32_rotl(ag, t) ^ base.I32_rotl(ag, w) ^ base.I32_rotl(ag, x) + (ag&(af^ae) ^ af&ae) + dX
	aR = dX + L
	dY = aO + dI + ((aQ^aP)&aR ^ aP) + (base.I32_rotl(aR, y) ^ base.I32_rotl(aR, z) ^ base.I32_rotl(aR, A)) + 961987163
	ai = base.I32_rotl(ah, t) ^ base.I32_rotl(ah, w) ^ base.I32_rotl(ah, x) + (ah&(ag^af) ^ ag&af) + dY
	aS = dY + ae
	dZ = aP + dJ + ((aR^aQ)&aS ^ aQ) + (base.I32_rotl(aS, y) ^ base.I32_rotl(aS, z) ^ base.I32_rotl(aS, A)) + 1508970993
	aj = base.I32_rotl(ai, t) ^ base.I32_rotl(ai, w) ^ base.I32_rotl(ai, x) + (ai&(ah^ag) ^ ah&ag) + dZ
	aT = dZ + af
	d0 = aQ + dK + ((aS^aR)&aT ^ aR) + (base.I32_rotl(aT, y) ^ base.I32_rotl(aT, z) ^ base.I32_rotl(aT, A)) + -1841331548
	ak = base.I32_rotl(aj, t) ^ base.I32_rotl(aj, w) ^ base.I32_rotl(aj, x) + (aj&(ai^ah) ^ ai&ah) + d0
	aU = d0 + ag
	d1 = aR + dL + ((aT^aS)&aU ^ aS) + (base.I32_rotl(aU, y) ^ base.I32_rotl(aU, z) ^ base.I32_rotl(aU, A)) + -1424204075
	al = base.I32_rotl(ak, t) ^ base.I32_rotl(ak, w) ^ base.I32_rotl(ak, x) + (ak&(aj^ai) ^ aj&ai) + d1
	aV = d1 + ah
	d2 = aS + dM + ((aU^aT)&aV ^ aT) + (base.I32_rotl(aV, y) ^ base.I32_rotl(aV, z) ^ base.I32_rotl(aV, A)) + -670586216
	am = base.I32_rotl(al, t) ^ base.I32_rotl(al, w) ^ base.I32_rotl(al, x) + (al&(ak^aj) ^ ak&aj) + d2
	aW = d2 + ai
	d3 = aT + dN + ((aV^aU)&aW ^ aU) + (base.I32_rotl(aW, y) ^ base.I32_rotl(aW, z) ^ base.I32_rotl(aW, A)) + 310598401
	an = base.I32_rotl(am, t) ^ base.I32_rotl(am, w) ^ base.I32_rotl(am, x) + (am&(al^ak) ^ al&ak) + d3
	aX = d3 + aj
	d4 = aU + dO + ((aW^aV)&aX ^ aV) + (base.I32_rotl(aX, y) ^ base.I32_rotl(aX, z) ^ base.I32_rotl(aX, A)) + 607225278
	ao = base.I32_rotl(an, t) ^ base.I32_rotl(an, w) ^ base.I32_rotl(an, x) + (an&(am^al) ^ am&al) + d4
	aY = d4 + ak
	d5 = dP + aV + ((aX^aW)&aY ^ aW) + (base.I32_rotl(aY, y) ^ base.I32_rotl(aY, z) ^ base.I32_rotl(aY, A)) + 1426881987
	ap = base.I32_rotl(ao, t) ^ base.I32_rotl(ao, w) ^ base.I32_rotl(ao, x) + (ao&(an^am) ^ an&am) + d5
	aZ = d5 + al
	d6 = dQ + aW + ((aY^aX)&aZ ^ aX) + (base.I32_rotl(aZ, y) ^ base.I32_rotl(aZ, z) ^ base.I32_rotl(aZ, A)) + 1925078388
	aq = base.I32_rotl(ap, t) ^ base.I32_rotl(ap, w) ^ base.I32_rotl(ap, x) + (ap&(ao^an) ^ ao&an) + d6
	a0 = d6 + am
	d7 = dR + aX + ((aZ^aY)&a0 ^ aY) + (base.I32_rotl(a0, y) ^ base.I32_rotl(a0, z) ^ base.I32_rotl(a0, A)) + -2132889090
	bD = base.I32_rotl(aq, t) ^ base.I32_rotl(aq, w) ^ base.I32_rotl(aq, x) + (aq&(ap^ao) ^ ap&ao) + d7
	bM = d7 + an
	d8 = dS + aY + ((a0^aZ)&bM ^ aZ) + (base.I32_rotl(bM, y) ^ base.I32_rotl(bM, z) ^ base.I32_rotl(bM, A)) + -1680079193
	bX = base.I32_rotl(bD, t) ^ base.I32_rotl(bD, w) ^ base.I32_rotl(bD, x) + (bD&(aq^ap) ^ aq&ap) + d8
	bY = d8 + ao
	d9 = dT + aZ + ((bM^a0)&bY ^ a0) + (base.I32_rotl(bY, y) ^ base.I32_rotl(bY, z) ^ base.I32_rotl(bY, A)) + -1046744716
	r = 31
	N = base.I32_rotl(bX, t) ^ base.I32_rotl(bX, w) ^ base.I32_rotl(bX, x) + (bX&(bD^aq) ^ bD&aq) + d9
	T = 9588800
	bE = bX
	U = d9 + ap
	bZ = bM
	bN = bY
	c0 = a0
	c1 = aq
	b0 = bD
m:
	ea = r + -15
	if 63 < u(ea) {
		goto n
	}
	c2 = 8
	eb = ea & c2
	C = 2
	O = c + eb<<(uint(C)%32)
	ec = 9
	ed = c + (r+-14)&ec<<(uint(C)%32)
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4)))
	a1 = 25
	V = 14
	a2 = 3
	gv = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-6)&ec<<(uint(C)%32))), 0, 4)))
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-1)&V<<(uint(C)%32))), 0, 4)))
	W = 15
	X = 13
	o = 10
	bO = base.I32_rotl(cr, a1) ^ base.I32_rotl(cr, V) ^ i(u(cr)>>(uint(a2)%32)) + gv + gw + (base.I32_rotl(cs, W) ^ base.I32_rotl(cs, X) ^ i(u(cs)>>(uint(o)%32)))
	*I(p.Add(a, u(O))) = bO
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-5)&o<<(uint(C)%32))), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(c+r&W<<(uint(C)%32))), 0, 4)))
	ee = cr + gx + (base.I32_rotl(c3, a1) ^ base.I32_rotl(c3, V) ^ i(u(c3)>>(uint(a2)%32))) + (base.I32_rotl(ct, W) ^ base.I32_rotl(ct, X) ^ i(u(ct)>>(uint(o)%32)))
	*I(p.Add(a, u(ed))) = ee
	ef = c + (r+-13)&o<<(uint(C)%32)
	eg = 11
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-4)&eg<<(uint(C)%32))), 0, 4)))
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	eh = gy + (base.I32_rotl(bO, W) ^ base.I32_rotl(bO, X) ^ i(u(bO)>>(uint(o)%32))) + gz + (base.I32_rotl(c4, a1) ^ base.I32_rotl(c4, V) ^ i(u(c4)>>(uint(a2)%32)))
	*I(p.Add(a, u(ef))) = eh
	ei = c + (r+-12)&eg<<(uint(C)%32)
	ej = O + 16
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	ek = 12
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-3)&ek<<(uint(C)%32))), 0, 4)))
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	c6 = *I(p.Add(a, v(u(O))+4))
	el = base.I32_rotl(c5, a1) ^ base.I32_rotl(c5, V) ^ i(u(c5)>>(uint(a2)%32)) + gA + gB + (base.I32_rotl(c6, W) ^ base.I32_rotl(c6, X) ^ i(u(c6)>>(uint(o)%32)))
	*I(p.Add(a, u(ei))) = el
	em = c + (r+-11)&ek<<(uint(C)%32)
	en = O + 20
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4)))
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-2)&X<<(uint(C)%32))), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 4)))
	c8 = *I(p.Add(a, v(u(O))+8))
	eo = base.I32_rotl(c7, a1) ^ base.I32_rotl(c7, V) ^ i(u(c7)>>(uint(a2)%32)) + gC + gD + (base.I32_rotl(c8, W) ^ base.I32_rotl(c8, X) ^ i(u(c8)>>(uint(o)%32)))
	*I(p.Add(a, u(em))) = eo
	ep = c + (r+-10)&X<<(uint(C)%32)
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(O+24)), 0, 4)))
	da = *I(p.Add(a, v(u(O))+12))
	eq = cs + gE + (base.I32_rotl(c9, a1) ^ base.I32_rotl(c9, V) ^ i(u(c9)>>(uint(a2)%32))) + (base.I32_rotl(da, W) ^ base.I32_rotl(da, X) ^ i(u(da)>>(uint(o)%32)))
	*I(p.Add(a, u(ep))) = eq
	er = c + (r+-9)&V<<(uint(C)%32)
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(O+28)), 0, 4)))
	dc = *I(p.Add(a, u(ej)))
	es = ct + gF + (base.I32_rotl(db, a1) ^ base.I32_rotl(db, V) ^ i(u(db)>>(uint(a2)%32))) + (base.I32_rotl(dc, W) ^ base.I32_rotl(dc, X) ^ i(u(dc)>>(uint(o)%32)))
	*I(p.Add(a, u(er))) = es
	et = c + (r+-8)&W<<(uint(C)%32)
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(c+(eb^c2)<<(uint(C)%32))), 0, 4)))
	de = *I(p.Add(a, u(en)))
	eu = gG + bO + (base.I32_rotl(dd, a1) ^ base.I32_rotl(dd, V) ^ i(u(dd)>>(uint(a2)%32))) + (base.I32_rotl(de, W) ^ base.I32_rotl(de, X) ^ i(u(de)>>(uint(o)%32)))
	*I(p.Add(a, u(et))) = eu
	a3 = 30
	a4 = 19
	a5 = 26
	a6 = 21
	a7 = 7
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(T+64)), 0, 4)))
	ev = c0 + (base.I32_rotl(U, a5) ^ base.I32_rotl(U, a6) ^ base.I32_rotl(U, a7)) + ((bN^bZ)&U ^ bZ) + gH + bO
	ar = base.I32_rotl(N, a3) ^ base.I32_rotl(N, a4) ^ base.I32_rotl(N, o) + (N&(bE^b0) ^ bE&b0) + ev
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(T+68)), 0, 4)))
	a8 = ev + c1
	ew = gI + bZ + ((U^bN)&a8 ^ bN) + (base.I32_rotl(a8, a5) ^ base.I32_rotl(a8, a6) ^ base.I32_rotl(a8, a7)) + ee
	as = base.I32_rotl(ar, a3) ^ base.I32_rotl(ar, a4) ^ base.I32_rotl(ar, o) + (ar&(N^bE) ^ N&bE) + ew
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(T+72)), 0, 4)))
	a9 = ew + b0
	ex = gJ + bN + eh + ((a8^U)&a9 ^ U) + (base.I32_rotl(a9, a5) ^ base.I32_rotl(a9, a6) ^ base.I32_rotl(a9, a7))
	at = base.I32_rotl(as, a3) ^ base.I32_rotl(as, a4) ^ base.I32_rotl(as, o) + (as&(ar^N) ^ ar&N) + ex
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(T+76)), 0, 4)))
	ba = ex + bE
	ey = gK + U + el + ((a9^a8)&ba ^ a8) + (base.I32_rotl(ba, a5) ^ base.I32_rotl(ba, a6) ^ base.I32_rotl(ba, a7))
	au = base.I32_rotl(at, a3) ^ base.I32_rotl(at, a4) ^ base.I32_rotl(at, o) + (at&(as^ar) ^ as&ar) + ey
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(T+80)), 0, 4)))
	bb = ey + N
	ez = gL + a8 + eo + ((ba^a9)&bb ^ a9) + (base.I32_rotl(bb, a5) ^ base.I32_rotl(bb, a6) ^ base.I32_rotl(bb, a7))
	av = base.I32_rotl(au, a3) ^ base.I32_rotl(au, a4) ^ base.I32_rotl(au, o) + (au&(at^as) ^ at&as) + ez
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(T+84)), 0, 4)))
	bc = ez + ar
	eA = gM + a9 + eq + ((bb^ba)&bc ^ ba) + (base.I32_rotl(bc, a5) ^ base.I32_rotl(bc, a6) ^ base.I32_rotl(bc, a7))
	bF = base.I32_rotl(av, a3) ^ base.I32_rotl(av, a4) ^ base.I32_rotl(av, o) + (av&(au^at) ^ au&at) + eA
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(T+88)), 0, 4)))
	bP = eA + as
	eB = gN + ba + es + ((bc^bb)&bP ^ bb) + (base.I32_rotl(bP, a5) ^ base.I32_rotl(bP, a6) ^ base.I32_rotl(bP, a7))
	b1 = base.I32_rotl(bF, a3) ^ base.I32_rotl(bF, a4) ^ base.I32_rotl(bF, o) + (bF&(av^au) ^ av&au) + eB
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(T+92)), 0, 4)))
	b2 = eB + at
	eC = gO + bb + eu + ((bP^bc)&b2 ^ bc) + (base.I32_rotl(b2, a5) ^ base.I32_rotl(b2, a6) ^ base.I32_rotl(b2, a7))
	r = r + c2
	N = base.I32_rotl(b1, a3) ^ base.I32_rotl(b1, a4) ^ base.I32_rotl(b1, o) + (b1&(bF^av) ^ bF&av) + eC
	T = T + 32
	bE = b1
	U = eC + au
	bZ = bP
	bN = b2
	c0 = bc
	c1 = av
	b0 = bF
	goto m
l:
	df = dC
	goto d
n:
	eD = c0 + cX
	*I(p.Add(a, v(u(l1))+28)) = eD
	eE = bZ + bV
	*I(p.Add(a, v(u(l1))+24)) = eE
	eF = bN + bL
	*I(p.Add(a, v(u(l1))+20)) = eF
	eG = U + S
	*I(p.Add(a, v(u(l1))+16)) = eG
	eH = c1 + cY
	*I(p.Add(a, v(u(l1))+12)) = eH
	eI = b0 + bW
	*I(p.Add(a, v(u(l1))+8)) = eI
	eJ = bE + bC
	*I(p.Add(a, v(u(l1))+4)) = eJ
	eK = N + L
	*I(p.Add(a, u(l1))) = eK
	j = j + 64
	cW = cW + -1
	cX = eD
	bV = eE
	bL = eF
	S = eG
	cY = eH
	bW = eI
	bC = eJ
	L = eK
	goto k
g:
	*I(p.Add(a, v(u(l1))+104)) = 0
	Fn3737(m, bK, 64)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto o
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	switch cP + -28 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	if cP == 24 {
		goto s
	}
q:
	if u(cP) <= 32 {
		goto t
	}
	return 0
i:
	fL = dk + dh
	*I(p.Add(a, v(u(l1))+28)) = fL
	fM = b7 + b3
	*I(p.Add(a, v(u(l1))+24)) = fM
	fN = bS + bQ
	*I(p.Add(a, v(u(l1))+20)) = fN
	fO = aa + Y
	*I(p.Add(a, v(u(l1))+16)) = fO
	fP = dl + di
	*I(p.Add(a, v(u(l1))+12)) = fP
	fQ = b8 + b4
	*I(p.Add(a, v(u(l1))+8)) = fQ
	fR = bI + bG
	*I(p.Add(a, v(u(l1))+4)) = fR
	fS = Q + P
	*I(p.Add(a, u(l1))) = fS
	k = k + 64
	dg = dg + -1
	dh = fL
	b3 = fM
	bQ = fN
	Y = fO
	di = fP
	b4 = fQ
	bG = fR
	P = fS
	goto f
o:
	return 0
b:
	return f7
a:
	f7 = 1
	goto b
s:
	cd = 0
u:
	if cd == 24 {
		goto a
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l1+cd)), 0, 4)))
	f4 = 24
	f5 = 65280
	f6 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+cd)), 0, 4))) = cT<<(uint(f4)%32) | cT&f5<<(uint(f6)%32) | (i(u(cT)>>(uint(f6)%32))&f5 | i(u(cT)>>(uint(f4)%32)))
	cd = cd + 4
	goto u
r:
	cc = 0
v:
	if cc == 32 {
		goto a
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l1+cc)), 0, 4)))
	fW = 24
	fX = 65280
	fY = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+cc)), 0, 4))) = cR<<(uint(fW)%32) | cR&fX<<(uint(fY)%32) | (i(u(cR)>>(uint(fY)%32))&fX | i(u(cR)>>(uint(fW)%32)))
	cc = cc + 4
	goto v
p:
	cb = 0
w:
	if cb == 28 {
		goto a
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1+cb)), 0, 4)))
	fT = 24
	fU = 65280
	fV = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+cb)), 0, 4))) = cQ<<(uint(fT)%32) | cQ&fU<<(uint(fV)%32) | (i(u(cQ)>>(uint(fV)%32))&fU | i(u(cQ)>>(uint(fT)%32)))
	cb = cb + 4
	goto w
t:
	dz = l0
	fZ = cP
	dA = 0
	dB = l1
x:
	if u(i(u(fZ)>>2)) <= u(dA) {
		f7 = 1
		goto b
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4)))
	f0 = 24
	f1 = 65280
	f2 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4))) = cS<<(uint(f0)%32) | cS&f1<<(uint(f2)%32) | (i(u(cS)>>(uint(f2)%32))&f1 | i(u(cS)>>(uint(f0)%32)))
	f3 = 4
	hv = *I(p.Add(a, v(u(l1))+108))
	dz = dz + f3
	fZ = hv
	dA = dA + 1
	dB = dB + f3
	goto x
}
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, R, q, j, S, C, D, E, d, t, T, U, V, e, W, F i
	var X, b, Y, f, Z, g, aa, G, w, ab, ac, ad, c, H, ae, J i
	var af, ag, ah, ai, aj, ak, K, al, r, am, h, an, ao, ap, L, s i
	var aq, ar, as, x, at, au, av, y, aw, N, ax, ay, O, k, l, n i
	var o, az, aA, P, aB, z, A, aC, aD, aE, Q i
	_, _ = ar, ax
	B = 524303
	if l2 != 0 {
		goto i
	}
	q = -1
j:
	j = Fn4781(m, 0, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
	C = 0
	k = B
	l = C
	n = 254
	o = C
b:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 530282, n, 448094)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 34, k, P, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = l
	A = o
g:
	Fn4988(m, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn4991(m, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn4796(m, j, 1448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = 0
l:
	return Q
k:
	D = 0
	if D < q {
		goto m
	}
	E = D
n:
	d = 0
o:
	if d == E {
		Q = j
		goto l
	}
	t = 0
	if l2 == t {
		e = t
		goto d
	}
	if d < 0 {
		e = t
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if T <= d {
		e = 0
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+d<<2)), 0, 4)))
	e = V
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if W != 0 {
		goto p
	}
	F = 0
	X = *I(p.Add(a, v(u(e))+4))
	b = Fn4952(m, l1, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		O = F
		goto h
	}
	f = Fn5001(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	g = 0
q:
	if b != 0 {
		goto r
	}
	G = -1
s:
	if G <= g {
		y = f
		goto t
	}
	w = 0
	if b == w {
		c = w
		goto f
	}
	if g < 0 {
		c = w
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ab <= g {
		c = 0
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g<<2)), 0, 4)))
	c = ad
f:
	H = Fn5002(m, f, l1, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < H {
		goto c
	}
	if H < 0 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	af = Fn9471(m, J, 124595)
	a = m.M
	if af != 0 {
		goto u
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ah = Fn5003(m, f+4, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
e:
	Fn5006(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
t:
	Fn4953(m, l1, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 0
	if y == N {
		z = N
		A = F
		goto g
	}
	ax = Fn4792(m, j, y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
v:
	d = d + 1
	goto o
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = R
	goto j
a:
	return 0
m:
	E = q
	goto n
w:
	z = 0
	A = O
	goto g
h:
	goto w
p:
	r = Fn5239(m, l0, l1, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if r != 0 {
		goto x
	}
	O = 0
	goto h
r:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = aa
	goto s
c:
	g = g + 1
	goto q
u:
	aj = Fn9471(m, J, 225445)
	a = m.M
	if aj != 0 {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	K = Fn5004(m, l1, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = K
	if K == 0 {
		goto e
	}
	goto c
x:
	h = Fn4990(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if h == 0 {
		k = 524301
		l = 0
		n = 275
		o = r
		goto b
	}
	ao = Fn4792(m, h, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		k = B
		l = h
		n = 279
		o = r
		goto b
	}
	L = 0
	s = Fn5001(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if s == 0 {
		k = 524301
		l = h
		n = 284
		o = L
		goto b
	}
	ar = Fn4792(m, j, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = Fn5005(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = x
	if x == 0 {
		k = 524301
		l = h
		n = 289
		o = L
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = h
	au = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = 0
	goto v
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, E, F, k, e, G, s, l, H, J, K, f, g, t, L i
	var N, w, O, P, x, Q, y, z, A, R, S, d, B, T, C, n i
	var o, U, V, W, h, X, Y, Z, aa, q, j, ab, ac, ad, ae, af i
	var ag, ah, ai, r, aj, ak, al, am, an, ao, c i
	D = m.G0
	b = D - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l3
	E = Fn1302(m, l2, 9324903, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto c
	}
	k = l3 + 4
	e = 0
g:
	if l1 != 0 {
		goto h
	}
	s = -1
i:
	if e < s {
		goto j
	}
	c = 1
b:
	m.G0 = b + 64
	return c
c:
	c = 0
	goto b
a:
	return 0
j:
	l = 0
	if l1 == l {
		f = l
		goto d
	}
	if e < 0 {
		f = l
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if H <= e {
		f = 0
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+e<<2)), 0, 4)))
	f = K
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(b))+44)) = N
	*I(p.Add(a, v(u(b))+40)) = L
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = k
	w = 0
	O = Fn1302(m, l2, 1561149, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		c = w
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if x != 0 {
		goto k
	}
	y = -1
l:
	*I(p.Add(a, v(u(b))+16)) = k
	z = 9359917
	*I(p.Add(a, v(u(b))+20)) = z
	if 1 < y {
		goto m
	}
	A = z
n:
	*I(p.Add(a, v(u(b))+24)) = A
	R = Fn1302(m, l2, 1538986, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 1 {
		c = w
		goto b
	}
	d = 0
o:
	B = *I(p.Add(a, v(u(g))+4))
	if B != 0 {
		goto p
	}
	C = -1
q:
	if C <= d {
		goto r
	}
	n = *I(p.Add(a, v(u(g))+4))
	o = 0
	if n == o {
		h = o
		goto f
	}
	if d < 0 {
		h = o
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if U <= d {
		h = 0
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+d<<2)), 0, 4)))
	h = W
f:
	if d == 0 {
		goto s
	}
	X = Fn1278(m, l2, 1553880)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		goto c
	}
s:
	if h != 0 {
		goto t
	}
	Z = Fn1278(m, l2, 1428874)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		goto c
	}
t:
	q = 0
	j = Fn5298(m, q, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j == 0 {
		c = q
		goto b
	}
	ac = Fn1278(m, l2, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < ac {
		goto u
	}
	Fn3734(m, j, 529939, 48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = q
	goto b
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = G
	goto i
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if r == 0 {
		goto v
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = ak
	*I(p.Add(a, v(u(b))+8)) = aj
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = k
	al = Fn1302(m, l2, 172396, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 0 {
		c = 0
		goto b
	}
v:
	an = Fn1278(m, l2, 9359889)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 < an {
		e = e + 1
		goto g
	}
	c = 0
	goto b
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = Q
	goto l
m:
	A = 202487
	goto n
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ag == 0 {
		goto e
	}
	ah = Fn1278(m, l2, 9359890)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 1 {
		goto c
	}
	goto e
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = T
	goto q
u:
	Fn3734(m, j, 529939, 51)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = d + 1
	goto o
}
func Fn5628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, g, z, A, c, B, C, D, h, E, F, n, G i
	var H, J, K, o, L, N, f, q, O, P, Q, R, S, T, V, j i
	var W, X, Y, Z, aa, k, ab, d, ac, ad, ae, af, ag, r, ah, s i
	var ai, aj, ak, t, al, e, am, l i
	w = m.G0
	b = w - 16
	m.G0 = b
	if l0 == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 520594, 331, 91197)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 11, 786690, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = g
c:
	m.G0 = b + 16
	return l
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if A == 0 {
		goto g
	}
	c = Fn5623(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 520594, 337, 91197)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 11, 524301, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = h
b:
	Fn5624(m, e)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		l = 0
		goto c
	}
a:
	return 0
i:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 520594, 346, 91197)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 11, 124, t, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = c
	goto b
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn5624(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(i(1))))
	if 0 < ae {
		goto j
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 520594, 373, 91197)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 11, 786691, r, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	goto b
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if N == 0 {
		goto k
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = f
	q = Fn2898(m, l1, 134, 831768, 257349, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn2852(m, q, b+12, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		j = f
		goto l
	}
	R = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+4)) = R
	S = *I(p.Add(a, v(u(b))+8))
	T = Fn5621(m, 0, b+4, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = T
l:
	Fn2885(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, X, 520594, 363)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto d
	}
k:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 520594, 367, 91197)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 11, 111, k, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = k
	goto b
h:
	F = *I(p.Add(a, v(u(l1))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if n == 0 {
		goto i
	}
	G = m.T0[n].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = c
		goto d
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 520594, 342, 91197)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 11, 126, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c
	goto b
j:
	*I(p.Add(a, u(l0))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if s == 0 {
		goto m
	}
	Fn3229(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(d))+8)) = l1
	l = 1
	goto c
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, N, b, O, P, Q, k, w, l, x, d, R, n, g, y, z i
	var A, f, S, T, U, V, W, C, X, Y, Z, o, aa, D, ab, ac i
	var ad, ae, q, af, E, F, r, h, e, G, ag, ah, s, ai, aj, ak i
	var al, am, an, t, ao, ap, aq, H, ar, J, K, as, at, au, L, c i
	j = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 1))))
	if O&1 == j {
		c = j
		goto b
	}
	P = Fn5866(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = j
		goto b
	}
	if l5 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	*I(p.Add(a, v(u(b))+8)) = l5
	if l1 != 0 {
		goto f
	}
	k = 1869
g:
	if l1 != 0 {
		goto h
	}
	w = 828
i:
	l = l0 + w
	if l1 != 0 {
		goto j
	}
	x = 792
k:
	d = l0 + x
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if R != 0 {
		goto l
	}
	r = l1
	h = 0
	e = l5 & -16
c:
	if e == 0 {
		goto m
	}
	G = h + e
	if u(G) <= u(l3) {
		goto n
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531769, 188, 313383)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 106, s, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = s
	goto b
f:
	k = 1868
	goto g
h:
	w = 812
	goto i
l:
	n = b + 12
	g = b + 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, u(d)))
	A = 16 - z
	if u(y) < u(A) {
		goto o
	}
	f = A
p:
	if f == 0 {
		goto q
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	base.MemoryCopy(m, l+z, S, f)
q:
	T = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = T - f
	U = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = U + f
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = V + f
	W = *I(p.Add(a, u(g)))
	C = W & -16
	X = *I(p.Add(a, u(d)))
	if X != 16 {
		r = l1
		h = 0
		e = C
		goto c
	}
	if 15 < u(l3) {
		goto r
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 531769, 173, 313383)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 106, o, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = o
	goto b
j:
	x = 788
	goto k
o:
	f = y
	goto p
r:
	D = 16
	ab = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, l, l1, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531769, 177, 313383)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 102, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = q
	goto b
s:
	E = 0
	*I(p.Add(a, u(d))) = E
	if l1 != 0 {
		goto t
	}
	F = E
u:
	r = F
	h = D
	e = C
	goto c
t:
	F = l1 + 16
	goto u
d:
	if J != 0 {
		goto v
	}
	L = 1
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = K
	c = L
	goto b
m:
	ar = *I(p.Add(a, v(u(b))+8))
	J = ar
	K = h
	goto d
n:
	aj = *I(p.Add(a, v(u(b))+12))
	ak = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, aj, r, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 531769, 192, 313383)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 102, t, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = t
	goto b
x:
	ap = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = ap + e
	aq = *I(p.Add(a, v(u(b))+8))
	H = aq - e
	*I(p.Add(a, v(u(b))+8)) = H
	J = H
	K = G
	goto d
v:
	as = Fn7858(m, l, d, 16, b+12, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		c = 0
		goto b
	}
	au = *I(p.Add(a, v(u(b))+8))
	L = base.B2i32(au == 0)
	goto w
}
func Fn6084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, h, j, t, w, x, y, z, A, k, l, C, D, E, n i
	var F, G, H, J, K, L, N, O, P, f, g, o, Q, R, S, T i
	var q, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag, ah i
	var c, d, ai, aj, s, ak i
	e = l0 + 53
	b = l1
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h != 0 {
		goto g
	}
	return 1
c:
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 525803, d, 133030)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, c, s, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
h:
	return 0
g:
	j = Fn6078(m, h)
	a = m.M
	switch j + -35 {
	case 0:
		goto i
	case 1, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 17:
		goto n
	case 18:
		goto o
	case 19:
		goto p
	default:
	}
	if j != 75 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ab == 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if u(r) <= u(ac) {
		goto q
	}
	c = 109
	d = 210
	goto c
d:
	goto h
b:
	b = b + 20
	goto f
i:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	Z = Fn3832(m, b, i(u(Y)>>3)&1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	goto b
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if q == 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if U != 5 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	W = Fn6085(m, l0, q, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
e:
	return 0
j:
	f = 110
	g = 233
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if u(o+-17) < 4294967280 {
		c = f
		d = g
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if Q&1 == 0 {
		c = f
		d = g
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+12))
	if R == -1 {
		c = f
		d = g
		goto c
	}
	S = Fn3861(m, b, l0+181, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	c = 104
	d = 237
	goto c
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	O = Fn3848(m, b, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	c = 104
	d = 222
	goto c
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if E == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if u(n) <= u(F) {
		goto r
	}
	c = 109
	d = 196
	goto c
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k == -1 {
		goto s
	}
	l = k
t:
	C = Fn3848(m, b, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	c = 104
	d = 187
	goto c
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = Fn3848(m, b, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	c = 104
	d = 178
	goto c
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = Fn3848(m, b, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	c = 104
	d = 171
	goto c
a:
	return 0
s:
	l = 16
	goto t
r:
	G = Fn3861(m, b, e, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+8))
	K = Fn3869(m, b, e, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	c = 104
	d = 201
	goto c
q:
	ad = Fn3861(m, b, e, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = Fn3869(m, b, e, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	c = 104
	d = 215
	goto c
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var D, b, x, f, o, c, E, F, y, G, J, K, L, N, O, z i
	var P, Q, R, r, d, g, S, q, T, U, V, W, e, X, j, A i
	var B, Y, C, Z, aa, ab, ac, ad, ae, s, t, w, k, l, n, af i
	var ag i
	_ = S
	D = m.G0
	b = D - 784
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	E = Fn7033(m, l2, l3, b+416, 132, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	s = 0
c:
	t = 0
	w = s
d:
	k = t
	l = 0
	n = w
b:
	Fn3737(m, b+416, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2927(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 784
	return l
f:
	y = o << 1
	if x != 0 {
		goto g
	}
	r = y
	d = c
h:
	if 399 < u(r) {
		t = 0
		w = d
		goto d
	}
	g = *I(p.Add(a, v(u(f))+24))
	S = base.B2i32(g == 0)
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, b+16, l6, g)
i:
	if g == 0 {
		goto j
	}
	base.MemoryCopy(m, b+16+g, l7, g)
j:
	if x == 0 {
		goto e
	}
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, b+16+y, b+560, o)
e:
	q = 0
	T = *I(p.Add(a, v(u(l0))+32))
	U = *I(p.Add(a, v(u(f))+12))
	V = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+12))
	e = Fn7014(m, T, U, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	k = 0
	l = q
	n = d
	goto b
a:
	return 0
g:
	G = *I(p.Add(a, v(u(l0))+4))
	J = Fn7021(m, G, b+560, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		s = c
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if L == o {
		goto l
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 525656, 592, 93080)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 158, 29505, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = z
	w = c
	goto d
l:
	Q = Fn7033(m, l4, l5, b+416+c, 132-c, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		s = c
		goto c
	}
	r = o * 3
	d = c << 1
	goto h
k:
	j = *I(p.Add(a, v(u(f))+16))
	if 64 < u(j) {
		k = e
		l = q
		n = d
		goto b
	}
	A = i(*H(p.Add(a, u(f))))
	B = 8
	Y = A<<(uint(B)%32) | i(u(A&65280)>>(uint(B)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 782, 2))) = h(Y)
	C = 0
	Z = Fn7012(m, e, b+704, j, C, C, 9658260, b+782, 2, 315463, b+416, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto m
	}
	ab = Fn7013(m, e, l1, j, b+704, j, 9658260, b+782, 2, 93116, b+16, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn3737(m, b+704, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ab == 0 {
		k = e
		l = q
		n = d
		goto b
	}
	k = e
	l = 1
	n = d
	goto b
m:
	Fn3737(m, b+704, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = e
	l = q
	n = d
	goto b
}
func Fn7451(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, b, N, au, av, f, O, P, Q, aw, ax, ay, R, az, aA, aB i
	var aC, aD, S, T, aE, V, W, s, aF, aG, aH, X, aI, aJ, aK, Y i
	var A, aL, aM, n, o, t, aN, h, Z, aO, aP, aQ, q, aR, C, aS i
	var aT, d, aa, aU, w, aV, ab, aW, D, aX, ac, x, ad, E, y, F i
	var aY, aZ, a0, l, G, a1, ae, a2, e, a3, a4, a5, H, a6, af, a7 i
	var a8, a9, ba, bb, ag, bc, bd, be, ah, K, ai, bf, bg, bh, aj, ak i
	var bi, al, bj, z, L, c, am i
	var bk, bl, bm, bn, bo, bp, g, bq, br, bs, bt, an, r, ao, ap, aq j
	var ar, as, bu, bv, bw, bx, by, bz j
	_, _, _, _, _ = ax, aA, aF, a3, a9
	at = m.G0
	b = at - 144
	m.G0 = b
	N = m.G4
	au = Fn4510(m, l0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
k:
	O = 4
l:
	if f == 0 {
		goto d
	}
	P = O + -1
	if P < 1 {
		goto d
	}
	Q = Fn4513(m, l0, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn2576(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = Fn1831(m, 23246)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn2578(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if R == 0 {
		goto m
	}
	aC = m.T0[R].(func(*base.Module, i, i) i)(m, Q, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = aC
n:
	if W != 0 {
		goto o
	}
	s = f
p:
	if s < 1 {
		goto q
	}
	aF = Fn4514(m, l0, s, s<<3)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		f = f - s
		goto k
	}
a:
	return 0
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if u(X) < u(aI) {
		A = 0
		goto s
	}
	aJ = *I(p.Add(a, v(u(l0))+4))
	aK = *I(p.Add(a, v(u(l0))+16))
	if u(aJ) < u(aK) {
		goto t
	}
	Y = X
u:
	A = Y
s:
	if A != 0 {
		L = A
		goto e
	}
	aL = Fn4510(m, l0, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = aL
	o = 0
v:
	if n == 0 {
		goto g
	}
	if 3 < u(o) {
		goto g
	}
	c = o*40 + i(k[3])
	t = 0
	aN = m.G0
	h = aN - 144
	m.G0 = h
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Z == -1 {
		q = t
		goto b
	}
	aO = Fn9089(m, Z, h)
	a = m.M
	if aO == -1 {
		q = t
		goto b
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if bk != bl {
		q = t
		goto b
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if bm != bn {
		q = t
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if 511 < u(aP^aQ) {
		q = t
		goto b
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	q = base.B2i32(bo == bp)
b:
	m.G0 = h + 144
	if q != 0 {
		goto w
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 9672880, 4)))
	C = Fn9209(m, aR, 67108864, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = C
	if C == -1 {
		z = n
		goto c
	}
	aT = m.G0
	d = aT - 64
	m.G0 = d
	aa = Fn9122(m, C, d)
	a = m.M
	if aa == 0 {
		goto x
	}
	aU = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+28)), 0, 4))) = aa
	D = -1
h:
	m.G0 = d + 64
	if D == -1 {
		goto y
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bx
	by = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = by
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aX
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = bz
w:
	ac = *I(p.Add(a, u(c)))
	if ac == -1 {
		z = n
		goto c
	}
	x = n
	ad = 0
z:
	E = 4
	y = ad
i:
	if x == 0 {
		H = y
		goto f
	}
	F = E + -1
	if F < 1 {
		H = y
		goto f
	}
	aY = Fn4513(m, l0, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = x
	*I(p.Add(a, v(u(l))+8)) = aY
	G = Fn9128(m, ac, l+8, 1, l+4)
	a = m.M
	if G == 0 {
		goto A
	}
	a1 = m.G1
	if G == 76 {
		goto B
	}
	ae = G
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(a1+28)), 0, 4))) = ae
	e = -1
D:
	m.G0 = l + 16
	if e < 1 {
		goto E
	}
	a3 = Fn4514(m, l0, e, e<<3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = x - e
	ad = e
	goto z
d:
	goto r
m:
	if 256 < u(f) {
		T = 29
		goto j
	}
	S = Fn9144(m, Q, f)
	a = m.M
	if S != 0 {
		T = S
		goto j
	}
	V = 0
F:
	W = V
	goto n
j:
	aE = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+28)), 0, 4))) = T
	V = -1
	goto F
q:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if aH == 27 {
		O = P
		goto l
	}
	goto d
o:
	s = -1
	goto p
e:
	m.G0 = b + 144
	return L
t:
	Y = 0
	goto u
c:
	n = z
	o = o + 1
	goto v
y:
	bi = *I(p.Add(a, u(c)))
	al = Fn9118(m, bi)
	a = m.M
	if al != 0 {
		goto G
	}
H:
	*I(p.Add(a, u(c))) = -1
	z = n
	goto c
g:
	ag = *I(p.Add(a, v(u(l0))+28))
	bc = *I(p.Add(a, v(u(l0))+32))
	if u(ag) < u(bc) {
		K = 0
		goto I
	}
	bd = *I(p.Add(a, v(u(l0))+4))
	be = *I(p.Add(a, v(u(l0))+16))
	if u(bd) < u(be) {
		goto J
	}
	ah = ag
K:
	K = ah
I:
	if K != 0 {
		L = K
		goto e
	}
	ai = *I(p.Add(a, v(u(l0))+28))
	bf = *I(p.Add(a, v(u(l0))+32))
	if u(ai) < u(bf) {
		ak = 0
		goto L
	}
	bg = *I(p.Add(a, v(u(l0))+4))
	bh = *I(p.Add(a, v(u(l0))+16))
	if u(bg) < u(bh) {
		goto M
	}
	aj = ai
N:
	ak = aj
L:
	L = ak
	goto e
x:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, v(u(b))+16)) = bq
	br = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(b))+8)) = br
	bs = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(b))) = bs
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(b))+48)) = bt
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = w
	*I(p.Add(a, v(u(b))+84)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	r = 1000000000
	ao = base.I64_div_u_s(an, r)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = ao
	ap = *J(p.Add(a, v(u(d))+48))
	aq = base.I64_div_u_s(ap, r)
	*J(p.Add(a, v(u(b))+88)) = aq
	ar = *J(p.Add(a, v(u(d))+40))
	as = base.I64_div_u_s(ar, r)
	*J(p.Add(a, v(u(b))+72)) = as
	bu = ar - as*r
	*U(p.Add(a, v(u(b))+80)) = u(bu)
	bv = ap - aq*r
	*U(p.Add(a, v(u(b))+96)) = u(bv)
	bw = an - ao*r
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = u(bw)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = g
	aV = i(*B(p.Add(a, v(u(d))+16)))
	ab = (aV + -1) & 255
	if 8 < u(ab) {
		D = w
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 9708236, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aW
	D = w
	goto h
O:
	if H < 0 {
		goto P
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 14761736, 4)))
	if a6 != 0 {
		goto Q
	}
P:
	af = o * 40
	am = af + i(k[3])
	a7 = Fn7450(m, af+17639776)
	a = m.M
	if a7 == 0 {
		goto R
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	a9 = Fn9096(m, a8)
	a = m.M
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = -1
Q:
	ba = Fn4510(m, l0, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	z = ba
	goto c
f:
	goto O
S:
	H = e
	goto f
E:
	if e == 0 {
		E = F
		y = e
		goto i
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if a5 == 27 {
		E = F
		y = e
		goto i
	}
	goto S
A:
	a2 = *I(p.Add(a, v(u(l))+4))
	e = a2
	goto D
B:
	ae = 8
	goto C
J:
	ah = 0
	goto K
M:
	aj = 0
	goto N
G:
	bj = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+28)), 0, 4))) = al
	goto H
}
func Fn8145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, g, W, l, X, c, w, n, Y, Z, f, x, y, z, o, aa i
	var ab, q, A, C, D, E, ac, ad, ae, r, af, h, ag, ah, e, ai i
	var F, G, H, K, L, N, O, aj, P, ak, al, d, k, s, am, an i
	var ao, ap, aq, ar, as, Q, R, t, at, au, av, aw, ax, ay, az, T i
	var aA, aB j
	_, _, _, _, _, _, _ = ai, am, ar, at, au, aw, ay
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	l = l1 + 32
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if X < 0 {
		goto b
	}
	c = l
c:
	w = *I(p.Add(a, v(u(l1))+8))
	if w != 0 {
		goto d
	}
	n = -1
	f = n
	x = n
	y = n
e:
	z = *I(p.Add(a, v(u(l1))+20))
	if z != 0 {
		goto f
	}
	o = -1
	q = o
	A = o
	C = o
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	E = l0 + 32
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < ac {
		goto h
	}
	ad = *I(p.Add(a, v(u(l0))+32))
	ae = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
h:
	if D != 0 {
		goto i
	}
	r = -1
j:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = aA
	T = 40
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1+T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 4))) = af
	h = 0
	*B(p.Add(a, v(u(l1))+43)) = b(h)
	*B(p.Add(a, v(u(l1))+32)) = b(h)
	ag = *I(p.Add(a, v(u(l0))+32))
	ah = i(*S(p.Add(a, v(u(l0))+43)))
	if ah < h {
		goto k
	}
	e = E
l:
	ai = base.B2i32(f == -1)
	if f == -1 {
		goto m
	}
	F = e + y
n:
	*I(p.Add(a, v(u(l0))+16)) = F
	if f == -1 {
		goto o
	}
	G = e + x
p:
	*I(p.Add(a, v(u(l0))+12)) = G
	if f == -1 {
		goto q
	}
	H = e + f
r:
	*I(p.Add(a, v(u(l0))+8)) = H
	if q == -1 {
		goto s
	}
	K = e + q
	*I(p.Add(a, v(u(l0))+24)) = K + A
	N = e + C
	O = K
t:
	*I(p.Add(a, v(u(l0))+28)) = N
	*I(p.Add(a, v(u(l0))+20)) = O
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = aj
	if r == -1 {
		goto u
	}
	P = e + r
v:
	*I(p.Add(a, v(u(l0))+44)) = P
	ak = *I(p.Add(a, v(u(l1))+32))
	al = i(*S(p.Add(a, v(u(l1))+43)))
	if al < 0 {
		goto w
	}
	d = l
x:
	*I(p.Add(a, v(u(l1))+28)) = d
	*I(p.Add(a, v(u(l1))+44)) = d
	*I(p.Add(a, v(u(l1))+24)) = d
	*I(p.Add(a, v(u(l1))+16)) = d
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, v(u(l1))+20)) = d
	k = g + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = s
	if s == 17640232 {
		goto y
	}
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(i(1))))
y:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l0, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto z
	}
	Q = g + 12
	R = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = t
	if t == 17640232 {
		goto A
	}
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(i(1))))
A:
	au = Fn8424(m, R, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn8423(m, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn8423(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = g + 16
	return l0
b:
	c = W
	goto c
d:
	Y = *I(p.Add(a, v(u(l1))+16))
	Z = *I(p.Add(a, v(u(l1))+12))
	f = w - c
	x = Z - c
	y = Y - c
	goto e
f:
	aa = *I(p.Add(a, v(u(l1))+28))
	ab = *I(p.Add(a, v(u(l1))+24))
	q = z - c
	A = ab - c
	C = aa - c
	goto g
i:
	r = D - c
	goto j
k:
	e = ag
	goto l
m:
	F = h
	goto n
o:
	G = 0
	goto p
q:
	H = 0
	goto r
s:
	L = 0
	*I(p.Add(a, v(u(l0))+24)) = L
	N = L
	O = h
	goto t
u:
	P = 0
	goto v
w:
	d = ak
	goto x
z:
	aq = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ar = Fn8423(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	c := m.M
	var C, a, e, D, f, l, g, h, n, o, q, r, s, t, w, k i
	var E, F, G, H, K, L, N, O, x, P, y, Q, z, R, A, S i
	var d, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af j
	_, _, _ = T, W, Y
	C = m.G0
	a = C - 112
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 8))) = 37
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&512 != 0 {
		goto f
	}
	f = a + 104 | 1
g:
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if l == 0 {
		s = f
		goto h
	}
	g = l5 + 1
	h = f
	n = l
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))) = b(n)
	o = 1
	q = h + o
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != 0 {
		g = g + o
		h = q
		n = r
		goto i
	}
	s = q
h:
	t = e & 74
	if t != 64 {
		goto j
	}
	k = 111
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 1))) = b(k)
	E = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if E&1 != 0 {
		goto e
	}
	F = Fn8947(m, 17640228)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	H = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = H
	Fn8949(m, 17640228)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	*J(p.Add(c, u(a))) = l4
	x = a + 80
	P = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	y = Fn8261(m, x, 24, P, a+104, a)
	c = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = x + y
	R = *I(p.Add(c, v(u(l2))+4))
	switch R&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		d = z
		goto b
	}
c:
	d = a + 80
b:
	T = Fn8422(m, a+20, l2+28)
	c = m.M
	Fn8262(m, a+80, d, z, a+32, a+28, a+24, a+20)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto m
	}
	Y = Fn8423(m, a+20)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(c, v(u(a))+28))
	ab = *I(p.Add(c, v(u(a))+24))
	ac = Fn9780(m, l1, a+32, aa, ab, l2, l3)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = a + 112
	return ac
f:
	D = 35
	*B(p.Add(c, v(u(a))+105)) = b(D)
	f = a + 104 | 2
	goto g
j:
	if t != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	w = 120
p:
	k = w
	goto d
n:
	k = 117
	goto d
o:
	w = 88
	goto p
a:
	return 0
k:
	L = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
l:
	A = i(*B(p.Add(c, v(u(a))+80)))
	switch A + -43 {
	case 0, 2:
		goto q
	default:
	}
	if y < 2 {
		goto c
	}
	if A != 48 {
		goto c
	}
	S = i(*B(p.Add(c, v(u(a))+81)))
	if S|32 != 120 {
		goto c
	}
	d = a + 80 | 2
	goto b
q:
	d = a + 80 | 1
	goto b
m:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	W = Fn8423(m, a+20)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, w, x, y, z, A, C, D, E, h, F, d, G, e, H i
	var k, J, c, K, l, L, N, O, n, P, o, f, Q, R, S, T i
	var V, W, X, Y, Z, aa, g, q, r, s, ab, ac i
	var ad, ae j
	_, _, _, _ = K, S, V, Z
	t = m.G0
	b = t - 208
	m.G0 = b
	w = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if w&1 != 0 {
		goto d
	}
	x = Fn8947(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	z = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = z
	Fn8949(m, 17640228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l4
	h = b + 176
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	d = Fn8261(m, h, 20, F, 253055, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = h + d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	switch H&176 + -16 {
	case 0:
		goto g
	default:
	case 16:
		c = e
		goto b
	}
c:
	c = b + 176
b:
	K = Fn8422(m, b+12, l2+28)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = 17640408
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if L == -1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = b + 196
	*I(p.Add(a, v(u(b))+200)) = b + 204
	Fn7918(m, 17640408, b+200, 3642)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
h:
	O = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	n = O + -1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = *I(p.Add(a, v(u(l))+8))
	if u((P-o)>>2) <= u(n) {
		goto i
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o+n<<2)), 0, 4)))
	if f != 0 {
		goto j
	}
i:
	Fn8163(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	C = i(m.ExcTag)
	ad = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
g:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 1))))
	switch k + -43 {
	case 0, 2:
		goto k
	default:
	}
	if d < 2 {
		goto c
	}
	if k != 48 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 177, 1))))
	if J|32 != 120 {
		goto c
	}
	c = b + 176 | 2
	goto b
k:
	c = b + 176 | 1
	goto b
j:
	V = Fn8423(m, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, f, b+176, e, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = b + 16
	q = 2
	r = g + d<<(uint(q)%32)
	if c == e {
		goto l
	}
	s = g + (c-(b+176))<<(uint(q)%32)
m:
	ab = Fn8280(m, l1, g, s, r, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.G0 = b + 208
	return ab
e:
	R = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn8423(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
l:
	s = r
	goto m
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, d, l, f, g, n, E, e, F, o, h, G, q, H, k, K i
	var r, L, N, s, O, t, P, w, Q, x, R, S, T, y, c i
	var V, z, A, C, W j
	D = m.G0
	d = D - 16
	m.G0 = d
	l = base.B2i32(l1 == 41) & base.B2i32(l2 == 26)
	if l != 0 {
		goto c
	}
	f = l1
d:
	if l != 0 {
		goto e
	}
	g = l2
f:
	n = base.B2i32(f == 6) & base.B2i32(g == 1)
	if f == 2147483647 {
		goto b
	}
	if n != 0 {
		goto b
	}
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4))) = 52
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	f = 2147483647
	goto d
e:
	g = 5
	goto f
b:
	if n != 0 {
		goto g
	}
	e = g
h:
	switch e + -1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 9, 11, 13:
		goto i
	default:
	case 12:
		goto j
	case 14, 15, 22, 23:
		goto k
	case 18, 19, 20, 21:
		goto l
	}
	S = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(S+28)), 0, 4))) = 50
	c = -1
	goto a
m:
	T = m.G1
	y = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(T+y)), 0, 4))) = y
	c = -1
	goto a
k:
	if u(l4) < 4 {
		goto n
	}
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))))
	w = Fn9177(m, l0, e, W)
	a = m.M
	if w != 0 {
		goto o
	}
	c = 0
	goto a
l:
	if u(l4) < 16 {
		goto p
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	A = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z*1000 + A*1000000000
	C = 0
	N = base.B2i32(C < A) | base.B2i32(C < z)
	*B(p.Add(a, u(d))) = b(N)
	s = Fn9175(m, l0, e, d)
	a = m.M
	if s != 0 {
		goto q
	}
	c = 0
	goto a
j:
	if u(l4) < 8 {
		goto m
	}
	k = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(base.B2i32(k < K))
	V = j(*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = V * 1000000000
	r = Fn9175(m, l0, 13, d)
	a = m.M
	if r == k {
		c = k
		goto a
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = r
	c = -1
	goto a
i:
	if 3 < u(l4) {
		goto r
	}
	F = m.G1
	o = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(F+o)), 0, 4))) = o
	c = -1
	goto a
g:
	e = 3
	goto h
r:
	h = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = Fn9173(m, l0, e, base.B2i32(G != h))
	a = m.M
	if q == h {
		c = h
		goto a
	}
	H = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(H+28)), 0, 4))) = q
	c = -1
	goto a
q:
	P = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+28)), 0, 4))) = s
	c = -1
	goto a
p:
	O = m.G1
	t = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(O+t)), 0, 4))) = t
	c = -1
	goto a
o:
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+28)), 0, 4))) = w
	c = -1
	goto a
n:
	Q = m.G1
	x = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+x)), 0, 4))) = x
	c = -1
	goto a
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c8, bu, c, c9, d, bv, bw, da, bx, db, dc, by, bz, dd, bA, de i
	var df, bB, bC, dg, bD, dh, di, bE, bF, dj, ak, al, dk, dl, dm, bG i
	var bH, bI, L, N, bJ, bK, aY, dn, q, do, am, e, aZ, a0, dp, r i
	var dq, an, a1, f, a2, s, bL, dr, a3, t, bM, ds, ao, a4, dt, bN i
	var bO, O, bP, P, bQ, ap, aq, ar, Q, du, bR, bS, dv, a5, bT, dw i
	var bU, bV, bW, dx, dy, bX, as, dz, bY, R, dA, dB, bZ, at, dC, b0 i
	var b1, b2, dD, au, av, dE, dF, dG, b3, b4, b5, S, T, b6, b7, a6 i
	var dH, w, dI, aw, g, a7, a8, dJ, x, dK, ax, a9, h, ba, y, b8 i
	var dL, bb, z, b9, dM, ay, bc, dN, ca, cb, U, cc, V, cd, az, aA i
	var aB, W, dO, ce, cf, dP, bd, cg, dQ, ch, ci, cj, dR, dS, ck, aC i
	var dT, cl, X, dU, dV, cm, aD, dW, cn, co, cp, dX, aE, aF, dY, dZ i
	var d0, cq, cr, cs, Y, Z, ct, cu, be, d1, A, d2, aG, k, bf, bg i
	var d3, C, d4, aH, bh, l, bi, D, cv, d5, bj, E, cw, d6, aI, bk i
	var d7, cx, cy, aa, cz, ab, cA, aJ, aK, aL, ac, d8, cB, cC, d9, bl i
	var cD, ea, cE, cF, cG, eb, ec, cH, aM, ed, cI, ad, ee, ef, cJ, aN i
	var eg, cK, cL, cM, eh, aO, aP, ei, ej, ek, cN, cO, cP, ae, af, cQ i
	var cR, bm, el, F, em, aQ, n, bn, bo, en, G, eo, aR, bp, o, bq i
	var H, cS, ep, br, K, cT, eq, aS, bs, er, cU, cV, ag, cW, ah, cX i
	var aT, aU, aV, ai, es, cY, cZ, et, bt, c0, eu, c1, c2, c3, ev, ew i
	var c4, aW, ex, c5, aj, ey, ez, c6, aX, eA, c7 i
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ j
	var eR, eS, eT, eU, eV, eW j
	_, _, _, _, _, _ = db, dc, de, df, dh, di
	c8 = m.G0
	bu = 64
	c = c8 - bu
	m.G0 = c
	c9 = m.G0
	d = c9 - bu
	m.G0 = d
	Fn10583(m, l0, l1, l2)
	a = m.M
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if bv == bw {
		goto D
	}
	if u(bw) < u(bv) {
		goto g
	}
b:
	m.G0 = d + 64
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))))
	bF = i(*B(p.Add(a, v(u(l3))+12)))
	if bE == bF {
		goto E
	}
	if u(bF) < u(bE) {
		goto h
	}
a:
	m.G0 = c + 64
	return
g:
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = eB
	eC = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = eC
	bx = d + 28
	base.MemoryCopy(m, bx, l2+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = bx
	db = Fn9901(m, l2, l3)
	a = m.M
	dc = Fn9901(m, l3, d+8)
	a = m.M
	by = i(*B(p.Add(a, v(u(l2))+12)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if by == bz {
		goto F
	}
	if u(bz) < u(by) {
		goto i
	}
	goto b
D:
	da = Fn52037(m, l3, l2, 0)
	a = m.M
	if -1 < da {
		goto b
	}
	goto g
i:
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = eD
	eE = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(d))+8)) = eE
	bA = d + 28
	base.MemoryCopy(m, bA, l1+20, i(36))
	*I(p.Add(a, v(u(d))+24)) = bA
	de = Fn9901(m, l1, l2)
	a = m.M
	df = Fn9901(m, l2, d+8)
	a = m.M
	bB = i(*B(p.Add(a, v(u(l1))+12)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if bB == bC {
		goto G
	}
	if u(bC) < u(bB) {
		goto j
	}
	goto b
F:
	dd = Fn52037(m, l2, l1, 0)
	a = m.M
	if -1 < dd {
		goto b
	}
	goto i
j:
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = eF
	eG = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(d))+8)) = eG
	bD = d + 28
	base.MemoryCopy(m, bD, l0+20, i(36))
	*I(p.Add(a, v(u(d))+24)) = bD
	dh = Fn9901(m, l0, l1)
	a = m.M
	di = Fn9901(m, l1, d+8)
	a = m.M
	goto b
G:
	dg = Fn52037(m, l1, l0, 0)
	a = m.M
	if -1 < dg {
		goto b
	}
	goto j
h:
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eH
	eI = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eI
	bW = c + 28
	base.MemoryCopy(m, bW, l3+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = bW
	if l3 == l4 {
		goto H
	}
	eJ = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(l3))) = eJ
	dx = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l3))+8)) = dx
	dy = i(*B(p.Add(a, v(u(l4))+12)))
	*B(p.Add(a, v(u(l3))+12)) = b(dy)
	bX = 20
	as = bX
I:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l4+as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+as)), 0, 4))) = dz
	bY = as + 4
	if bY != 56 {
		as = bY
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = l3 + bX
H:
	R = c + 8
	if l4 == R {
		goto J
	}
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(l4))) = eK
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, v(u(l4))+8)) = dA
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 1))))
	*B(p.Add(a, v(u(l4))+12)) = b(dB)
	bZ = 20
	at = bZ
K:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(R+at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+at)), 0, 4))) = dC
	b0 = at + 4
	if b0 != 56 {
		at = b0
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4))) = l4 + bZ
J:
	b1 = i(*B(p.Add(a, v(u(l3))+12)))
	b2 = i(*B(p.Add(a, v(u(l2))+12)))
	if b1 == b2 {
		goto L
	}
	if u(b2) < u(b1) {
		goto k
	}
	goto a
E:
	dj = *I(p.Add(a, v(u(l3))+4))
	ak = 8
	al = 9
	dk = base.I32_div_s(dj+ak, al)
	dl = *I(p.Add(a, v(u(l4))+4))
	dm = base.I32_div_s(dl+ak, al)
	bG = *I(p.Add(a, u(l3)))
	bH = base.I32_div_s(bG+ak, al)
	bI = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	bJ = *I(p.Add(a, u(l4)))
	bK = base.I32_div_s(bJ+ak, al)
	aY = N + bK<<(uint(bI)%32)
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if dn != 0 {
		e = N
		aZ = bK
		goto M
	}
	if bJ < 1 {
		am = N
		goto l
	}
	q = N + 4
N:
	if u(aY) <= u(q) {
		am = q
		goto l
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if do == 0 {
		q = q + 4
		goto N
	}
	am = q
l:
	e = am
	aZ = (aY - am) >> 2
M:
	a0 = L + bH<<(uint(bI)%32)
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if dp != 0 {
		a1 = bH
		f = L
		goto O
	}
	if bG < 1 {
		an = L
		goto m
	}
	r = L + 4
P:
	if u(a0) <= u(r) {
		an = r
		goto m
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if dq == 0 {
		r = r + 4
		goto P
	}
	an = r
m:
	a1 = (a0 - an) >> 2
	f = an
O:
	if a1 <= aZ {
		goto Q
	}
	a5 = 1
n:
	bT = a5
R:
	dw = i(*B(p.Add(a, v(u(l4))+12)))
	if dw == bT {
		goto S
	}
	bU = -1
T:
	bV = bU
U:
	if -1 < bV {
		goto a
	}
	goto h
Q:
	if a1 != aZ {
		goto o
	}
	a2 = dm<<2 + -4
V:
	s = aY + a2
	bL = base.B2i32(u(s) < u(e))
	if u(s) < u(e) {
		goto W
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if dr == 0 {
		a2 = a2 + -4
		goto V
	}
W:
	a3 = dk<<2 + -4
X:
	t = a0 + a3
	bM = base.B2i32(u(t) < u(f))
	if u(t) < u(f) {
		goto Y
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ds == 0 {
		a3 = a3 + -4
		goto X
	}
Y:
	if u(e) <= u(s) {
		goto Z
	}
	ap = e
	aq = f
	ar = bL
	Q = bM
c:
	if ar != 0 {
		goto aa
	}
	if Q != 0 {
		goto o
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bR = ap
	bS = du
ab:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	a5 = base.B2i32(dv < bS)
	goto n
o:
	bT = 0
	goto R
aa:
	if Q != 0 {
		goto ac
	}
	a5 = 1
	goto n
Z:
	if u(t) < u(f) {
		ap = e
		aq = f
		ar = bL
		Q = bM
		goto c
	}
	ao = e
	a4 = f
ad:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if dt != bN {
		bR = ao
		bS = bN
		goto ab
	}
	bO = 4
	O = a4 + bO
	bP = base.B2i32(u(t) < u(O))
	P = ao + bO
	bQ = base.B2i32(u(s) < u(P))
	if u(s) < u(P) {
		ap = P
		aq = O
		ar = bQ
		Q = bP
		goto c
	}
	if u(O) <= u(t) {
		ao = P
		a4 = O
		goto ad
	}
	ap = P
	aq = O
	ar = bQ
	Q = bP
	goto c
ac:
	bV = 0
	goto U
S:
	bU = 1
	goto T
k:
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eL
	eM = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+8)) = eM
	cj = c + 28
	base.MemoryCopy(m, cj, l2+20, i(36))
	*I(p.Add(a, v(u(c))+24)) = cj
	if l2 == l3 {
		goto ae
	}
	eN = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = eN
	dR = *I(p.Add(a, v(u(l3))+8))
	*I(p.Add(a, v(u(l2))+8)) = dR
	dS = i(*B(p.Add(a, v(u(l3))+12)))
	*B(p.Add(a, v(u(l2))+12)) = b(dS)
	ck = 20
	aC = ck
af:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aC)), 0, 4))) = dT
	cl = aC + 4
	if cl != 56 {
		aC = cl
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + ck
ae:
	X = c + 8
	if l3 == X {
		goto ag
	}
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(l3))) = eO
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(l3))+8)) = dU
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))))
	*B(p.Add(a, v(u(l3))+12)) = b(dV)
	cm = 20
	aD = cm
ah:
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(X+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+aD)), 0, 4))) = dW
	cn = aD + 4
	if cn != 56 {
		aD = cn
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = l3 + cm
ag:
	co = i(*B(p.Add(a, v(u(l2))+12)))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if co == cp {
		goto ai
	}
	if u(cp) < u(co) {
		goto p
	}
	goto a
L:
	dD = *I(p.Add(a, v(u(l2))+4))
	au = 8
	av = 9
	dE = base.I32_div_s(dD+au, av)
	dF = *I(p.Add(a, v(u(l3))+4))
	dG = base.I32_div_s(dF+au, av)
	b3 = *I(p.Add(a, u(l2)))
	b4 = base.I32_div_s(b3+au, av)
	b5 = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	b6 = *I(p.Add(a, u(l3)))
	b7 = base.I32_div_s(b6+au, av)
	a6 = T + b7<<(uint(b5)%32)
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if dH != 0 {
		g = T
		a7 = b7
		goto aj
	}
	if b6 < 1 {
		aw = T
		goto q
	}
	w = T + 4
ak:
	if u(a6) <= u(w) {
		aw = w
		goto q
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if dI == 0 {
		w = w + 4
		goto ak
	}
	aw = w
q:
	g = aw
	a7 = (a6 - aw) >> 2
aj:
	a8 = S + b4<<(uint(b5)%32)
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if dJ != 0 {
		a9 = b4
		h = S
		goto al
	}
	if b3 < 1 {
		ax = S
		goto r
	}
	x = S + 4
am:
	if u(a8) <= u(x) {
		ax = x
		goto r
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if dK == 0 {
		x = x + 4
		goto am
	}
	ax = x
r:
	a9 = (a8 - ax) >> 2
	h = ax
al:
	if a9 <= a7 {
		goto an
	}
	bd = 1
s:
	cg = bd
ao:
	dQ = i(*B(p.Add(a, v(u(l3))+12)))
	if dQ == cg {
		goto ap
	}
	ch = -1
aq:
	ci = ch
ar:
	if -1 < ci {
		goto a
	}
	goto k
an:
	if a9 != a7 {
		goto t
	}
	ba = dG<<2 + -4
as:
	y = a6 + ba
	b8 = base.B2i32(u(y) < u(g))
	if u(y) < u(g) {
		goto at
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if dL == 0 {
		ba = ba + -4
		goto as
	}
at:
	bb = dE<<2 + -4
au:
	z = a8 + bb
	b9 = base.B2i32(u(z) < u(h))
	if u(z) < u(h) {
		goto av
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if dM == 0 {
		bb = bb + -4
		goto au
	}
av:
	if u(g) <= u(y) {
		goto aw
	}
	az = g
	aA = h
	aB = b8
	W = b9
d:
	if aB != 0 {
		goto ax
	}
	if W != 0 {
		goto t
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	ce = az
	cf = dO
ay:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	bd = base.B2i32(dP < cf)
	goto s
t:
	cg = 0
	goto ao
ax:
	if W != 0 {
		goto az
	}
	bd = 1
	goto s
aw:
	if u(z) < u(h) {
		az = g
		aA = h
		aB = b8
		W = b9
		goto d
	}
	ay = g
	bc = h
aA:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if dN != ca {
		ce = ay
		cf = ca
		goto ay
	}
	cb = 4
	U = bc + cb
	cc = base.B2i32(u(z) < u(U))
	V = ay + cb
	cd = base.B2i32(u(y) < u(V))
	if u(y) < u(V) {
		az = V
		aA = U
		aB = cd
		W = cc
		goto d
	}
	if u(U) <= u(z) {
		ay = V
		bc = U
		goto aA
	}
	az = V
	aA = U
	aB = cd
	W = cc
	goto d
az:
	ci = 0
	goto ar
ap:
	ch = 1
	goto aq
p:
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eP
	eQ = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+8)) = eQ
	cG = c + 28
	base.MemoryCopy(m, cG, l1+20, i(36))
	*I(p.Add(a, v(u(c))+24)) = cG
	if l1 == l2 {
		goto aB
	}
	eR = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = eR
	eb = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(l1))+8)) = eb
	ec = i(*B(p.Add(a, v(u(l2))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(ec)
	cH = 20
	aM = cH
aC:
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+aM)), 0, 4))) = ed
	cI = aM + 4
	if cI != 56 {
		aM = cI
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + cH
aB:
	ad = c + 8
	if l2 == ad {
		goto aD
	}
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(l2))) = eS
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = ee
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))))
	*B(p.Add(a, v(u(l2))+12)) = b(ef)
	cJ = 20
	aN = cJ
aE:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aN)), 0, 4))) = eg
	cK = aN + 4
	if cK != 56 {
		aN = cK
		goto aE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + cJ
aD:
	cL = i(*B(p.Add(a, v(u(l1))+12)))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if cL == cM {
		goto aF
	}
	if u(cM) < u(cL) {
		goto u
	}
	goto a
ai:
	dX = *I(p.Add(a, v(u(l1))+4))
	aE = 8
	aF = 9
	dY = base.I32_div_s(dX+aE, aF)
	dZ = *I(p.Add(a, v(u(l2))+4))
	d0 = base.I32_div_s(dZ+aE, aF)
	cq = *I(p.Add(a, u(l1)))
	cr = base.I32_div_s(cq+aE, aF)
	cs = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ct = *I(p.Add(a, u(l2)))
	cu = base.I32_div_s(ct+aE, aF)
	be = Z + cu<<(uint(cs)%32)
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if d1 != 0 {
		k = Z
		bf = cu
		goto aG
	}
	if ct < 1 {
		aG = Z
		goto v
	}
	A = Z + 4
aH:
	if u(be) <= u(A) {
		aG = A
		goto v
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if d2 == 0 {
		A = A + 4
		goto aH
	}
	aG = A
v:
	k = aG
	bf = (be - aG) >> 2
aG:
	bg = Y + cr<<(uint(cs)%32)
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if d3 != 0 {
		bh = cr
		l = Y
		goto aI
	}
	if cq < 1 {
		aH = Y
		goto w
	}
	C = Y + 4
aJ:
	if u(bg) <= u(C) {
		aH = C
		goto w
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if d4 == 0 {
		C = C + 4
		goto aJ
	}
	aH = C
w:
	bh = (bg - aH) >> 2
	l = aH
aI:
	if bh <= bf {
		goto aK
	}
	bl = 1
x:
	cD = bl
aL:
	ea = i(*B(p.Add(a, v(u(l2))+12)))
	if ea == cD {
		goto aM
	}
	cE = -1
aN:
	cF = cE
aO:
	if -1 < cF {
		goto a
	}
	goto p
aK:
	if bh != bf {
		goto y
	}
	bi = d0<<2 + -4
aP:
	D = be + bi
	cv = base.B2i32(u(D) < u(k))
	if u(D) < u(k) {
		goto aQ
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if d5 == 0 {
		bi = bi + -4
		goto aP
	}
aQ:
	bj = dY<<2 + -4
aR:
	E = bg + bj
	cw = base.B2i32(u(E) < u(l))
	if u(E) < u(l) {
		goto aS
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d6 == 0 {
		bj = bj + -4
		goto aR
	}
aS:
	if u(k) <= u(D) {
		goto aT
	}
	aJ = k
	aK = l
	aL = cv
	ac = cw
e:
	if aL != 0 {
		goto aU
	}
	if ac != 0 {
		goto y
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cB = aJ
	cC = d8
aV:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	bl = base.B2i32(d9 < cC)
	goto x
y:
	cD = 0
	goto aL
aU:
	if ac != 0 {
		goto aW
	}
	bl = 1
	goto x
aT:
	if u(E) < u(l) {
		aJ = k
		aK = l
		aL = cv
		ac = cw
		goto e
	}
	aI = k
	bk = l
aX:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if d7 != cx {
		cB = aI
		cC = cx
		goto aV
	}
	cy = 4
	aa = bk + cy
	cz = base.B2i32(u(E) < u(aa))
	ab = aI + cy
	cA = base.B2i32(u(D) < u(ab))
	if u(D) < u(ab) {
		aJ = ab
		aK = aa
		aL = cA
		ac = cz
		goto e
	}
	if u(aa) <= u(E) {
		aI = ab
		bk = aa
		goto aX
	}
	aJ = ab
	aK = aa
	aL = cA
	ac = cz
	goto e
aW:
	cF = 0
	goto aO
aM:
	cE = 1
	goto aN
u:
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eT
	eU = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+8)) = eU
	c3 = c + 28
	base.MemoryCopy(m, c3, l0+20, i(36))
	*I(p.Add(a, v(u(c))+24)) = c3
	if l0 == l1 {
		goto aY
	}
	eV = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = eV
	ev = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = ev
	ew = i(*B(p.Add(a, v(u(l1))+12)))
	*B(p.Add(a, v(u(l0))+12)) = b(ew)
	c4 = 20
	aW = c4
aZ:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aW)), 0, 4))) = ex
	c5 = aW + 4
	if c5 != 56 {
		aW = c5
		goto aZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + c4
aY:
	aj = c + 8
	if l1 == aj {
		goto a0
	}
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(l1))) = eW
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ey
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))))
	*B(p.Add(a, v(u(l1))+12)) = b(ez)
	c6 = 20
	aX = c6
a1:
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(aj+aX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+aX)), 0, 4))) = eA
	c7 = aX + 4
	if c7 != 56 {
		aX = c7
		goto a1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + c6
a0:
	goto a
aF:
	eh = *I(p.Add(a, v(u(l0))+4))
	aO = 8
	aP = 9
	ei = base.I32_div_s(eh+aO, aP)
	ej = *I(p.Add(a, v(u(l1))+4))
	ek = base.I32_div_s(ej+aO, aP)
	cN = *I(p.Add(a, u(l0)))
	cO = base.I32_div_s(cN+aO, aP)
	cP = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	cQ = *I(p.Add(a, u(l1)))
	cR = base.I32_div_s(cQ+aO, aP)
	bm = af + cR<<(uint(cP)%32)
	el = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if el != 0 {
		n = af
		bn = cR
		goto a2
	}
	if cQ < 1 {
		aQ = af
		goto z
	}
	F = af + 4
a3:
	if u(bm) <= u(F) {
		aQ = F
		goto z
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if em == 0 {
		F = F + 4
		goto a3
	}
	aQ = F
z:
	n = aQ
	bn = (bm - aQ) >> 2
a2:
	bo = ae + cO<<(uint(cP)%32)
	en = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if en != 0 {
		bp = cO
		o = ae
		goto a4
	}
	if cN < 1 {
		aR = ae
		goto A
	}
	G = ae + 4
a5:
	if u(bo) <= u(G) {
		aR = G
		goto A
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if eo == 0 {
		G = G + 4
		goto a5
	}
	aR = G
A:
	bp = (bo - aR) >> 2
	o = aR
a4:
	if bp <= bn {
		goto a6
	}
	bt = 1
B:
	c0 = bt
a7:
	eu = i(*B(p.Add(a, v(u(l1))+12)))
	if eu == c0 {
		goto a8
	}
	c1 = -1
a9:
	c2 = c1
ba:
	if -1 < c2 {
		goto a
	}
	goto u
a6:
	if bp != bn {
		goto C
	}
	bq = ek<<2 + -4
bb:
	H = bm + bq
	cS = base.B2i32(u(H) < u(n))
	if u(H) < u(n) {
		goto bc
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if ep == 0 {
		bq = bq + -4
		goto bb
	}
bc:
	br = ei<<2 + -4
bd:
	K = bo + br
	cT = base.B2i32(u(K) < u(o))
	if u(K) < u(o) {
		goto be
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if eq == 0 {
		br = br + -4
		goto bd
	}
be:
	if u(n) <= u(H) {
		goto bf
	}
	aT = n
	aU = o
	aV = cS
	ai = cT
f:
	if aV != 0 {
		goto bg
	}
	if ai != 0 {
		goto C
	}
	es = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	cY = aT
	cZ = es
bh:
	et = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	bt = base.B2i32(et < cZ)
	goto B
C:
	c0 = 0
	goto a7
bg:
	if ai != 0 {
		goto bi
	}
	bt = 1
	goto B
bf:
	if u(K) < u(o) {
		aT = n
		aU = o
		aV = cS
		ai = cT
		goto f
	}
	aS = n
	bs = o
bj:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	if er != cU {
		cY = aS
		cZ = cU
		goto bh
	}
	cV = 4
	ag = bs + cV
	cW = base.B2i32(u(K) < u(ag))
	ah = aS + cV
	cX = base.B2i32(u(H) < u(ah))
	if u(H) < u(ah) {
		aT = ah
		aU = ag
		aV = cX
		ai = cW
		goto f
	}
	if u(ag) <= u(K) {
		aS = ah
		bs = ag
		goto bj
	}
	aT = ah
	aU = ag
	aV = cX
	ai = cW
	goto f
bi:
	c2 = 0
	goto ba
a8:
	c1 = 1
	goto a9
}
func Fn12352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var E, c, F, q, G, d, r, f, H, s, J, K, l, g, h, e i
	var L, N, k, t, O, P, Q, w, R, S, T, n, U, x, V, W i
	var o, X, y, Y, Z, aa, ab, z, ac, A, ad, ae, af, C, ag, ah i
	var D, ai, aj i
	var ak, al, am j
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	q = *I(p.Add(a, u(l3)))
	G = *I(p.Add(a, v(u(l3))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		l = q
		goto d
	}
	f = m.T0[r].(func(*base.Module, i) i)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *I(p.Add(a, u(d)))
	if s == 0 {
		l = f
		goto d
	}
	J = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		o = f
		goto b
	}
	g = f
	h = J
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 9916532
	*I(p.Add(a, v(u(c))+20)) = 6326
	e = Fn9012(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		n = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = F
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 31
	*I(p.Add(a, v(u(c))+12)) = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if N != 0 {
		goto f
	}
	k = d
g:
	t = Fn22968(m, l1, l2, c+12, l4, l5, l6, l7)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	aa = t ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(aa)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if t != 0 {
		goto i
	}
	z = ab
j:
	*B(p.Add(a, u(l0))) = b(z)
	ac = *I(p.Add(a, v(u(c))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if A == 0 {
		goto k
	}
	ad = *I(p.Add(a, v(u(c))+12))
	m.T0[A].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if C == 0 {
		goto m
	}
	m.T0[C].(func(*base.Module, i))(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
m:
	D = *I(p.Add(a, v(u(d))+4))
	if D == 0 {
		goto o
	}
	m.T0[D].(func(*base.Module, i))(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
o:
	m.G0 = c + 32
	return
b:
	X = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if y == 0 {
		goto q
	}
	m.T0[y].(func(*base.Module, i))(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
a:
	return
d:
	g = l
	h = l
	goto e
c:
	U = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if x == 0 {
		goto s
	}
	m.T0[x].(func(*base.Module, i))(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	o = g
	goto b
f:
	k = 9916788
	goto g
h:
	P = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if w == 0 {
		goto u
	}
	R = *I(p.Add(a, v(u(c))+12))
	m.T0[w].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	n = k
	goto c
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		n = k
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		o = g
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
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
	z = 0
	goto j
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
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
func Fn16445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, d, f, w, x, y, z, g, A, C, D, E, F, h, G i
	var H, J, K, j, L, N, O, P, k, Q, R, S, b, T, U, l i
	var V, W, X, Y, Z, n, aa, ab, ac, ad, ae, o, af, ag, ah, ai i
	var aj, q, ak, al, am, an, ao, r, ap, aq, ar, as, at, s, au, av i
	var aw, ax, ay, t, az, aA, aB i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 0
h:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	if w != x {
		goto i
	}
	y = f + 1
	if c == y {
		goto d
	}
	f = y
	goto h
e:
	b = *I(p.Add(a, u(l5)))
	if b == 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = 0
j:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+l)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+l)), 0, 1))))
	if V != W {
		goto k
	}
	X = l + 1
	if b == X {
		goto c
	}
	l = X
	goto j
b:
	goto e
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = 0
m:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+j)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if L != N {
		goto n
	}
	O = j + 1
	if c == O {
		goto f
	}
	j = O
	goto m
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = 0
o:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+g)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))))
	if A != C {
		goto p
	}
	D = g + 1
	if c == D {
		goto b
	}
	g = D
	goto o
i:
	if u(w) < u(x) {
		goto l
	}
	goto d
p:
	if u(C) <= u(A) {
		goto b
	}
	*I(p.Add(a, u(l1))) = z
	*I(p.Add(a, u(l2))) = d
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, u(l1)))
	h = 0
q:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+h)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+h)), 0, 1))))
	if G != H {
		goto r
	}
	J = h + 1
	if c == J {
		goto b
	}
	h = J
	goto q
r:
	if u(H) <= u(G) {
		goto b
	}
	*I(p.Add(a, u(l0))) = F
	*I(p.Add(a, u(l1))) = E
	goto e
g:
	*I(p.Add(a, u(l2))) = e
	goto b
f:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, u(l1))) = e
	P = *I(p.Add(a, u(l2)))
	k = 0
s:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+k)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 1))))
	if Q != R {
		goto t
	}
	S = k + 1
	if c == S {
		goto b
	}
	k = S
	goto s
n:
	if u(N) <= u(L) {
		goto f
	}
	*I(p.Add(a, u(l0))) = K
	goto g
t:
	if u(R) <= u(Q) {
		goto b
	}
	*I(p.Add(a, u(l1))) = P
	goto g
a:
	return
c:
	ai = *I(p.Add(a, u(l3)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = 0
u:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+q)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+q)), 0, 1))))
	if ak != al {
		goto v
	}
	am = q + 1
	if b == am {
		goto a
	}
	q = am
	goto u
k:
	if u(W) <= u(V) {
		goto c
	}
	*I(p.Add(a, u(l2))) = U
	*I(p.Add(a, u(l3))) = T
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = *I(p.Add(a, u(l2)))
	n = 0
w:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+n)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+n)), 0, 1))))
	if aa != ab {
		goto x
	}
	ac = n + 1
	if b == ac {
		goto c
	}
	n = ac
	goto w
x:
	if u(ab) <= u(aa) {
		goto c
	}
	*I(p.Add(a, u(l1))) = Z
	*I(p.Add(a, u(l2))) = Y
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, u(l1)))
	o = 0
y:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+o)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+o)), 0, 1))))
	if af != ag {
		goto z
	}
	ah = o + 1
	if b == ah {
		goto c
	}
	o = ah
	goto y
z:
	if u(ag) <= u(af) {
		goto c
	}
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
	goto c
v:
	if u(al) <= u(ak) {
		goto a
	}
	*I(p.Add(a, u(l3))) = aj
	*I(p.Add(a, u(l4))) = ai
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, u(l3)))
	r = 0
A:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+r)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+r)), 0, 1))))
	if ap != aq {
		goto B
	}
	ar = r + 1
	if b == ar {
		goto a
	}
	r = ar
	goto A
B:
	if u(aq) <= u(ap) {
		goto a
	}
	*I(p.Add(a, u(l2))) = ao
	*I(p.Add(a, u(l3))) = an
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	at = *I(p.Add(a, u(l2)))
	s = 0
C:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+s)), 0, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+s)), 0, 1))))
	if au != av {
		goto D
	}
	aw = s + 1
	if b == aw {
		goto a
	}
	s = aw
	goto C
D:
	if u(av) <= u(au) {
		goto a
	}
	*I(p.Add(a, u(l1))) = at
	*I(p.Add(a, u(l2))) = as
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ay = *I(p.Add(a, u(l1)))
	t = 0
E:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+t)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+t)), 0, 1))))
	if az != aA {
		goto F
	}
	aB = t + 1
	if b == aB {
		goto a
	}
	t = aB
	goto E
F:
	if u(aA) <= u(az) {
		goto a
	}
	*I(p.Add(a, u(l0))) = ay
	*I(p.Add(a, u(l1))) = ax
	goto a
}
func Fn16715(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, e, N, l, n, O, P, g, Q, R, S, T, U, o, V, W i
	var X, Y, q, r, s, c, h, Z, aa, ab, ac, t, ad, ae, w, x i
	var j, y, z, A, af, C, E, ag, F, ah, ai, f, aj, ak, al, am i
	var G, an, ao, ap, aq, ar, as, at, H, au, av, aw, ax, K, k i
	var ay, az d
	L = m.G0
	e = L - 64
	m.G0 = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if N != 4 {
		goto g
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = l
	*I(p.Add(a, v(u(e))+16)) = 9
	*B(p.Add(a, v(u(e))+20)) = b(l)
	*J(p.Add(a, v(u(e))+8)) = 1
	*I(p.Add(a, v(u(e))+24)) = e + 28
	n = *I(p.Add(a, v(u(l0))+160))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	g = m.T0[P].(func(*base.Module, i, i) i)(m, n, e+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8964, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 72, 4)))
	if U == 3 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+160))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 36, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, o, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
	q = l0 + 224
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	s = 56
	c = q + (r^1)*s
	h = q + r*s
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if Z != aa {
		goto h
	}
	ab = Fn52036(m, g, h, c)
	a = m.M
	t = ab
i:
	ad = Fn28811(m, c, 30, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if ad&2 != 0 {
		goto j
	}
	if w&1 != 0 {
		goto e
	}
b:
	al = 0
	*B(p.Add(a, v(u(l0))+106)) = b(al)
	am = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+336)) = am ^ 1
d:
	k = 0
f:
	m.G0 = e + 64
	return k
k:
	H = *I(p.Add(a, v(u(l0))+160))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 36, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, H, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto d
	}
	K = 0
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	k = K
	goto f
c:
	k = 1
	goto f
g:
	G = *I(p.Add(a, v(u(l0))+160))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ay = m.T0[ao].(func(*base.Module, i) d)(m, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*D(p.Add(a, v(u(l0))+216)) = base.F64_add(ay, az)
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+384)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8964, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 72, 4)))
	if at != 3 {
		goto k
	}
	goto c
a:
	return 0
h:
	ac = Fn52037(m, g, h, c)
	a = m.M
	t = ac
	goto i
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	af = *I(p.Add(a, u(c)))
	C = 8
	E = 9
	ag = base.I32_div_s(af+C, E)
	F = 2
	ah = *I(p.Add(a, v(u(c))+4))
	ai = base.I32_div_s(ah+C, E)
	f = A
l:
	if u(A+ag<<(uint(F)%32)+ai<<(uint(F)%32)) <= u(f) {
		goto m
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aj == 0 {
		f = f + 4
		goto l
	}
	goto b
j:
	*I(p.Add(a, u(c))) = 65
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 99
	j = 4
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(x+j)), 0, 4))) = 999999999
	y = j + 4
	if y != 32 {
		j = y
		goto n
	}
	z = 0
	*I(p.Add(a, v(u(c))+4)) = z
	if w&1 == z {
		goto b
	}
	goto e
m:
	ak = 0
	*B(p.Add(a, v(u(c))+12)) = b(ak)
	goto b
}
func Fn16797(m *base.Module, l0 int32) {
	a := m.M
	var y, c, n, z, o, A, C, D, E, F, G, H, d, e, q, r i
	var J, K, L, N, O, P, s, Q, R, t, S, T, U, V, f, W i
	var X, Y, w, Z, x, aa, ab, g, ac, ad, ae, af, ag, h, ah, ai i
	var aj, ak, al, am, an, ao, k, ap, aq, ar, as, at, l, au, av, aw i
	var ax, ay j
	_ = ak
	y = m.G0
	c = y - 64
	m.G0 = c
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(n)
	*B(p.Add(a, v(u(c))+36)) = b(n)
	*I(p.Add(a, v(u(c))+32)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, o, c+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))))
	if H != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+112))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if e == 0 {
		goto k
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q&r&255 == 0 {
		goto e
	}
	J = r & (q ^ -1)
	*B(p.Add(a, u(e))) = b(J)
b:
	ak = Fn11014(m, d, c+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
a:
	as = i(*B(p.Add(a, v(u(c))+56)))
	if as != 1 {
		goto f
	}
	at = i(*B(p.Add(a, v(u(c))+36)))
	if at&1 != 0 {
		goto f
	}
	l = *I(p.Add(a, v(u(c))+32))
	if l == 0 {
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	m.T0[av].(func(*base.Module, i))(m, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
f:
	m.G0 = c + 64
	return
d:
	am = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if an != 1 {
		goto g
	}
	ao = i(*B(p.Add(a, v(u(c))+36)))
	if ao&1 != 0 {
		goto g
	}
	k = *I(p.Add(a, v(u(c))+32))
	if k == 0 {
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	m.T0[aq].(func(*base.Module, i))(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
g:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
c:
	return
e:
	s = 1
	*B(p.Add(a, v(u(c))+24)) = b(s)
	*B(p.Add(a, v(u(c))+4)) = b(s)
	*I(p.Add(a, u(c))) = 0
	Q = Fn11016(m, d, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	if Q != 0 {
		goto j
	}
	t = Fn28912(m, c+32, c, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	w = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211, 1))))
	if Z != 0 {
		goto l
	}
	x = base.B2i32(w < t)
m:
	if x != 1 {
		goto j
	}
	aa = i(*B(p.Add(a, v(u(c))+24)))
	if aa != 1 {
		goto b
	}
	ab = i(*B(p.Add(a, v(u(c))+4)))
	if ab&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto b
k:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if K != 1 {
		goto n
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	if L == 0 {
		goto e
	}
	N = 0
	*B(p.Add(a, v(u(d))+17)) = b(N)
	goto b
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1690, 1))))
	if P != 0 {
		goto b
	}
	goto e
j:
	af = i(*B(p.Add(a, v(u(c))+24)))
	if af != 1 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(c))+4)))
	if ag&1 != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	if h == 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	m.T0[ai].(func(*base.Module, i))(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto a
i:
	T = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if U != 1 {
		goto h
	}
	V = i(*B(p.Add(a, v(u(c))+4)))
	if V&1 != 0 {
		goto h
	}
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
h:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto d
l:
	x = base.B2i32(t < w)
	goto m
	goto c
}
func Fn17323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, g, s, t, w, x, y, z, A, C, D, E, F, h, G i
	var H, K, k, L, N, O, P, l, Q, R, S, T, U, V, d, W i
	var X, Y, Z, n, aa, ab, ac, ad, o, ae, af, ag, e, ah, ai, f i
	var aj, ak, al i
	var q, am, an j
	r = m.G0
	c = r - 64
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(g)
	*B(p.Add(a, v(u(c))+36)) = b(g)
	*I(p.Add(a, v(u(c))+32)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 160, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, c+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if y != 0 {
		goto e
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 9780968
	*I(p.Add(a, v(u(c))+24)) = 5071
	*I(p.Add(a, v(u(c))+16)) = C
	*I(p.Add(a, v(u(c))+12)) = 9781020
	*I(p.Add(a, v(u(c))+8)) = 5072
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 1432, 8)))
	h = Fn28922(m, c+32, c+16, c, l1, i(u(base.I32_wrap_i64(q))>>19)&112|base.I32_wrap_i64(j(v(q)>>30))&4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	Z = *I(p.Add(a, v(u(c))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if n == 0 {
		goto h
	}
	aa = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto i
	}
h:
	ad = *I(p.Add(a, v(u(c))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if o == 0 {
		e = h
		goto f
	}
	ae = *I(p.Add(a, v(u(c))+16))
	m.T0[o].(func(*base.Module, i))(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto j
	}
	e = h
f:
	ah = i(*B(p.Add(a, v(u(c))+56)))
	if ah != 1 {
		goto c
	}
	ai = i(*B(p.Add(a, v(u(c))+36)))
	if ai&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+32))
	if f == 0 {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
c:
	m.G0 = c + 64
	return e
e:
	e = 1
	goto f
a:
	T = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if U != 1 {
		goto d
	}
	V = i(*B(p.Add(a, v(u(c))+36)))
	if V&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+32))
	if d == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
b:
	return 0
g:
	H = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if k == 0 {
		goto k
	}
	L = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto l
	}
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if l == 0 {
		goto m
	}
	Q = *I(p.Add(a, v(u(c))+16))
	m.T0[l].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
l:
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
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	ac = m.ExcPending
	if ac != 0 {
		goto b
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
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, t, V, W, g, X, w, x, Y, y, Z, aa, l, ab, n, ac i
	var ad, z, ae, af, A, ag, o, C, c, ah, D, h, e, q, ai, d i
	var E, r, aj, F, ak, G, H, al, f, am, an, J, k, ao, K, ap i
	var L, N, O, P, Q i
	var R, aq, S, ar, s, as j
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 144, 4)))
	g = m.T0[W].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w == 0 {
		goto b
	}
e:
	return 0
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = *I(p.Add(a, v(u(g))+4))
	if c == 0 {
		P = C
		goto f
	}
	ah = *I(p.Add(a, u(g)))
	D = 0
	h = C
	e = D
	q = D
g:
	if q != 76 {
		d = h
		E = q
		goto h
	}
	ai = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ai)
	d = h + 1
	E = 0
h:
	r = ah + e
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	F = aj << 8
	if u(c) <= u(e+1) {
		G = F
		goto i
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+1)), 0, 1))))
	G = F | ak
i:
	H = G << 8
	if u(c) <= u(e+2) {
		f = H
		goto j
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+2)), 0, 1))))
	f = H | al
j:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>18))), 10104784, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(am)
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>12)&63)), 10104784, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(an)
	J = 61
	k = e + 3
	if u(c+1) < u(k) {
		K = J
		goto k
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>6)&63)), 10104784, 1))))
	K = ao
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(K)
	if u(c) < u(k) {
		L = J
		goto l
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f&63)), 10104784, 1))))
	L = ap
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(L)
	N = 4
	O = d + N
	if u(k) < u(c) {
		h = O
		e = k
		q = E + N
		goto g
	}
	P = O
f:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(Q)
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	*I(p.Add(a, v(u(l0))+184)) = n + -1
	return l
b:
	ae = *I(p.Add(a, v(u(l0))+44))
	af = i(*B(p.Add(a, v(u(l0))+40)))
	if af != 1 {
		goto m
	}
	A = 0
	*I(p.Add(a, v(u(l0))+36)) = A
	*B(p.Add(a, v(u(l0))+40)) = b(A)
	ag = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ag)
	a = m.M
m:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ae
	return l0 + 24
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if x != 0 {
		goto n
	}
	s = 1
o:
	Y = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	as = j(*U(p.Add(a, base.MemoryEA(m, v(u(y)), 1504, 4))))
	if v(as) < v(s) {
		goto p
	}
	l = l0 + 180
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	n = base.I32_wrap_i64(s)
	if u(n) < u(ab) {
		goto c
	}
	ac = Fn28750(m, l, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		goto e
	}
	goto b
a:
	return 0
n:
	R = 2
	aq = base.I64_div_u_s(base.I64_extend_i32_u(x)+R, j(3))
	S = aq << (uint(R) % 64)
	ar = base.I64_div_u_s(S+-1, j(76))
	s = ar + S + 1
	goto o
p:
	Z = Fn18164(m, l0, y, 1054352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return Z
}
func Fn20454(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var l, t, a, d, e, w, f, n, x, o, y, z, A, C, D, q i
	var E, F, G, H, K, L, N, O, P, g, r, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, s, ac, h, ad, ae, af, ag, ah, ai, aj i
	var ak, al, k i
	var am, an, ao, ap j
	_, _, _, _, _ = z, O, Q, Y, ah
	l = 0
	t = m.G0
	a = t - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a+32)), 0, 4))) = l
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	d = l0
	e = l
g:
	if u(e) < u(l1) {
		goto h
	}
	*I(p.Add(c, v(u(a))+20)) = 0
	w = m.G1
	f = *I(p.Add(c, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	*I(p.Add(c, v(u(a))+16)) = f
	if f != 0 {
		o = f
		goto i
	}
	n = Fn27255(m)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(c, v(u(a))+20)) = n
	o = n
i:
	y = 0
	*B(p.Add(c, v(u(a))+12)) = b(y)
	*I(p.Add(c, v(u(a))+8)) = 2
	*I(p.Add(c, v(u(a))+4)) = o
	z = Fn15792(m, a+4, 1)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = Fn15171(m, 17823784, a+24)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		h = 0
		goto j
	}
	q = a + 24
	Fn20455(m, a+36, 17823784, q, q)
	c = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	ac = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 1))))
	h = ac ^ 1
j:
	ad = i(*B(p.Add(c, v(u(a))+12)))
	if ad != 1 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 4))) = 9969724
	ae = *I(p.Add(c, v(u(a))+4))
	Fn15035(m, ae+776, a+36)
	c = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
k:
	ah = Fn20456(m, a+16)
	c = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 35, 1))))
	if -1 < aj {
		k = h
		goto e
	}
	ak = *I(p.Add(c, v(u(a))+24))
	al = *I(p.Add(c, v(u(a))+32))
	Fn9018(m, ak, al&2147483647)
	c = m.M
	k = h
e:
	m.G0 = a + 48
	return k
m:
	s = 1
	d = d + s
	e = e + s
	goto g
d:
	T = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	U = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 35, 1))))
	if -1 < U {
		goto n
	}
	V = *I(p.Add(c, v(u(a))+24))
	W = *I(p.Add(c, v(u(a))+32))
	Fn9018(m, V, W&2147483647)
	c = m.M
n:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	X = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto o
	}
	m.ExcPending = 1
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = i(*S(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(g+-97) < 26 {
		goto p
	}
	r = g
q:
	Q = Fn7960(m, a+24, 1, base.I32_extend8_s(r))
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto m
a:
	N = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	O = Fn20456(m, a+16)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto d
b:
	F = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	G = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))))
	if G != 1 {
		goto r
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 9969724
	H = *I(p.Add(c, v(u(a))+4))
	Fn15035(m, H+776, a+44)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r = g & 95
	goto q
o:
	m.G0 = a
	Y = Fn9042(m, i(ap))
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	Fn9043(m)
	c = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	k = 1
	goto e
c:
	return 0
l:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, G, c, t, w, H, K, L, f, b, N, k, x, O, P, Q i
	var R, S, T, U, V, W, X, g, Y, l, Z, aa, ab, d, h, n i
	var y, ac, ad, o, q, z, ae, r, af, A, B, C, D, E, ag, F i
	var ah, s i
	var ai, aj, ak, al, am, an j
	_ = V
	e = 0
	G = m.G0
	c = G - 96
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	K = Fn26118(m, w, l1, H, e, 1, 5, 6, e, e, e, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		s = e
		goto b
	}
	f = 0
	b = Fn20689(m, c+36, l1, w, f, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = k
	*J(p.Add(a, v(u(l0))+160)) = 8
	x = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = x + 528
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 524, 4)))
	*I(p.Add(a, v(u(b))+48)) = O
	ai = *J(p.Add(a, v(u(l0))+220))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ai
	P = *I(p.Add(a, v(u(l0))+216))
	Q = *I(p.Add(a, v(u(l0))+228))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	aj = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	*J(p.Add(a, u(c))) = al
	S = Fn20764(m, P, c+16, Q, R, c, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if S != 0 {
		h = f
		goto c
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	*J(p.Add(a, v(u(l0))+188)) = an
	X = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 1048, 4))) = k
	g = *I(p.Add(a, v(u(l1))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(Y-l) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = l + 24
	d = l
f:
	if d == 0 {
		h = f
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = k
	*I(p.Add(a, v(u(d))+12)) = 0
	*J(p.Add(a, v(u(d))+4)) = 281474976710656
	*I(p.Add(a, u(d))) = 10738976
	h = d
c:
	n = *I(p.Add(a, v(u(b))+20))
	y = *I(p.Add(a, v(u(b))+24))
	if n == y {
		goto g
	}
	ac = *I(p.Add(a, v(u(b))+16))
	ad = *I(p.Add(a, v(u(b))+36))
	o = n
	q = n * 40
h:
	z = base.I32_div_u_s(o, i(25))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad<<2+z<<2)), 0, 4)))
	r = ae + (q - z*1000)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 4)))
	A = 1
	B = i(u(af) >> (uint(A) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 4))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4))) = B
	C = o + A
	if y != C {
		o = C
		q = q + 40
		goto h
	}
g:
	D = *I(p.Add(a, u(b)))
	E = 0
	*I(p.Add(a, u(b))) = E
	ag = *I(p.Add(a, v(u(b))+28))
	F = i(u(ag) >> 1)
	*I(p.Add(a, v(u(b))+24)) = F
	*I(p.Add(a, v(u(b))+20)) = F
	if D == E {
		s = h
		goto b
	}
	Fn20692(m, b, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = h
b:
	m.G0 = c + 96
	return s
a:
	return 0
d:
	U = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn20728(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
e:
	Z = Fn52150(m, g, 24)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = Z
		goto f
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, f, F, G, H, K, L, N, q, O, P, Q, g, h, R i
	var S, k, T, U, V, W, r, X, s, l, Y, Z, t, aa, ab, ac i
	var ad, ae, n, af, w, x, ag, y, ah, ai, o, aj, ak, al, am, an i
	var z, ao, ap, aq, ar, A, as, at, au, av, C, aw, ax, ay, az, aA i
	var D, aB, aC, aD, aE, d, aF, aG, e i
	var aH j
	_ = aF
	E = m.G0
	c = E - 48
	m.G0 = c
	f = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = Fn16390(m, F, 20000, c+44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = f
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	L = Fn10178(m, K, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = f
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 228, 4)))
	P = Fn10068(m, O, l1, q+228)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = f
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	if h == 0 {
		goto c
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 98, 1))))
	if R == 15 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 282187
	Fn52178(m, 1235, 0, c+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 48
	return e
a:
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	if k == 0 {
		goto d
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))))
	if T == 15 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 282187
	Fn52178(m, 1235, 0, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = f
	goto b
d:
	if h == 0 {
		s = g
		l = k
		goto e
	}
	V = Fn10068(m, h, l1, g+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		e = f
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+20))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	s = r
	l = X
e:
	if l == 0 {
		goto f
	}
	Y = Fn10068(m, l, l1, s+184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = f
		goto b
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	t = *I(p.Add(a, v(u(l0))+28))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = Fn26157(m, ac, ae, c+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, v(u(c))+44))
	if x != 0 {
		y = x
		goto g
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1752, 4)))
	y = ag
g:
	ah = *I(p.Add(a, v(u(l0))+24))
	ai = *I(p.Add(a, v(u(l0))+20))
	o = *I(p.Add(a, v(u(l0))+28))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	ak = *I(p.Add(a, u(o)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 24, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+28))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 28, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+28))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+28))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+32))
	D = *I(p.Add(a, v(u(l0))+28))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 36, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, v(u(c))+40)) = b(d)
	*B(p.Add(a, v(u(c))+36)) = b(d)
	aH = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+8)) = aH
	aF = Fn16371(m, ai, w, ah, aj, am, aq, au, d, d, 10214672, d, ay, y, base.B2i32(aA != d), aD, d, d, c+8, 1, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = n
	goto b
}
func Fn20883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, e, d, P, Q, w, x, R, h, S, T, U, l, y, V, n i
	var z, A, C, f, W, X, Y, Z, aa, ab, ac, o, D, c, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, g, q, E, an, ao, r, s, F i
	var ap, t, aq, G, H, J, K, L, ar, N, as, k i
	var at j
	_ = al
	O = m.G0
	e = O - 64
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	if P == 0 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if Q != 0 {
		goto h
	}
	w = 1010820
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = w
	x = 0
	Fn52178(m, 1314, x, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = x
b:
	m.G0 = e + 64
	return k
g:
	h = *I(p.Add(a, v(u(d))+76))
	*I(p.Add(a, v(u(d))+4)) = 30
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	switch S {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
c:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 1))))
	if U == 0 {
		goto m
	}
	A = 10
	C = 11
n:
	f = 0
	W = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, v(u(l0))+120))
	Y = Fn26118(m, h, l1, W, f, 1, C, A, f, X, f, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		k = f
		goto b
	}
	aa = i(*B(p.Add(a, v(u(l0))+84)))
	if aa != 1 {
		goto f
	}
	ab = *I(p.Add(a, v(u(d))+972))
	if ab != 0 {
		goto f
	}
	ac = 1
	*B(p.Add(a, v(u(d))+1042)) = b(ac)
f:
	o = 0
	D = 0
	c = Fn20689(m, e+16, l1, h, D, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn20884(m, c, l0+124)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if ae != 0 {
		g = o
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 384, 4))) = 4
	ag = Fn20884(m, c, l0+156)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if ag != 0 {
		g = o
		goto e
	}
	ai = Fn20884(m, c, l0+188)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if ai != 0 {
		g = o
		goto e
	}
	*I(p.Add(a, v(u(h))+384)) = 0
	g = l0 + 24
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if q == E {
		goto o
	}
	an = *I(p.Add(a, v(u(c))+16))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	r = q
	s = q * 40
p:
	F = base.I32_div_u_s(r, i(25))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<2+F<<2)), 0, 4)))
	t = ap + (s - F*1000)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 4)))
	G = 1
	H = i(u(aq) >> (uint(G) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 4))) = H
	J = r + G
	if E != J {
		r = J
		s = s + 40
		goto p
	}
o:
	K = *I(p.Add(a, u(c)))
	L = 0
	*I(p.Add(a, u(c))) = L
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	N = i(u(ar) >> 1)
	*I(p.Add(a, v(u(c))+24)) = N
	*I(p.Add(a, v(u(c))+20)) = N
	if K == L {
		k = g
		goto b
	}
	Fn20692(m, c, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = g
	goto b
h:
	w = 869114
	goto i
a:
	return 0
l:
	*I(p.Add(a, v(u(d))+972)) = 1
	goto c
k:
	T = 1
	*B(p.Add(a, v(u(d))+1042)) = b(T)
	goto c
j:
	*I(p.Add(a, v(u(d))+972)) = 0
	goto c
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if l == 8 {
		goto q
	}
	y = l
r:
	V = *I(p.Add(a, v(u(d))+972))
	if V == 1 {
		goto s
	}
	n = l
t:
	if n == 10 {
		goto u
	}
	z = 4
v:
	A = z
	C = n
	goto n
q:
	y = 9
	goto r
s:
	n = y
	goto t
u:
	z = 5
	goto v
d:
	ak = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	al = Fn20728(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn20889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, n, c, o, q, d, r, s, t, f, w, x, y, z, A, C i
	var D, E, F, G, H, K, L, N, O, e, P, g, Q, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj i
	var l, ak i
	var al, am, an, ao, ap j
	_, _, _, _ = y, C, U, X
	h = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn20799(m, 0, o, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = Fn9646(m, c, 83478)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+16))
	t = *I(p.Add(a, v(u(c))+12))
	f = Fn52206(m, 20, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	y = Fn9782(m, f+8, t, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
f:
	C = Fn28845(m, l1, d, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if O == 0 {
		goto c
	}
	e = Fn9646(m, c, 168059)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = Fn52206(m, 20, 16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	T = *I(p.Add(a, v(u(l0))+32))
	U = Fn9646(m, g+8, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto k
	}
j:
	X = Fn28845(m, l1, e, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto c
	}
	ah = *I(p.Add(a, u(e)))
	ai = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
c:
	aj = i(*B(p.Add(a, v(u(c))+28)))
	if aj != 1 {
		goto l
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	ak = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ak)
	a = m.M
l:
	m.G0 = c + 32
	return
a:
	ad = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ae != 1 {
		goto m
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	af = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, af)
	a = m.M
m:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	return
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto n
	}
	G = *I(p.Add(a, u(d)))
	H = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
g:
	A = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, f)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
i:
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
d:
	Z = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aa {
		goto o
	}
	ab = *I(p.Add(a, u(e)))
	ac = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
k:
	W = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto d
}
func Fn21547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, f, d, E, g, F, G, h, H, K, L, N, O, k, P i
	var Q, l, R, T, U, V, W, n, e, X, o, Y, Z, q, aa, ab i
	var ac, ad, r, s, ae, af, t, w, c, x, ag, ah, ai, aj, y, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, aD, aE, aF, aG, A, aH, aI, aJ, C i
	var aK, aL j
	_, _ = ap, as
	D = m.G0
	b = D - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = l0 + 112
	E = *I(p.Add(a, v(u(l0))+112))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-12)), 0, 4)))
	h = g + G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 1 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-12)), 0, 4)))
	l = k + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 4 {
		n = f
		e = d
		goto f
	}
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = f + -1
	e = W
f:
	if n != 1 {
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-12)), 0, 4)))
	q = o + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, q, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = ac
h:
	m.G0 = b + 32
	return C
a:
	return 0
g:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s == r {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ae == 0 {
		goto c
	}
	Fn20658(m, b+16, l1, 0, 10231523, 128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	t = e
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if c == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	x = *I(p.Add(a, u(l1)))
	if x == 0 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ag == 0 {
		goto d
	}
	Fn20658(m, b, l1, 1, 0, 128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-12)), 0, 4)))
	y = c + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, y, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto k
	}
	au = i(*B(p.Add(a, u(b))))
	if au&1 == 0 {
		goto l
	}
	av = *I(p.Add(a, v(u(b))+4))
	aw = *I(p.Add(a, v(u(b))+8))
	ax = i(*B(p.Add(a, v(u(b))+2)))
	ay = i(*B(p.Add(a, v(u(b))+1)))
	if ay != 0 {
		goto m
	}
	z = 2
n:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 10214465, 1))))
	Fn20663(m, av, aw, ax, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
l:
	if am == 0 {
		t = w
		goto i
	}
j:
	aC = i(*B(p.Add(a, v(u(b))+16)))
	if aC&1 == 0 {
		goto p
	}
	aD = *I(p.Add(a, v(u(b))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aF = i(*B(p.Add(a, v(u(b))+18)))
	aG = i(*B(p.Add(a, v(u(b))+17)))
	if aG != 0 {
		goto q
	}
	A = 2
r:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 10214465, 1))))
	Fn20663(m, aD, aE, aF, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto s
	}
p:
	C = base.B2i32(c != 0)
	goto h
b:
	ar = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn10058(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
k:
	ao = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = Fn10058(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = 3
	goto n
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	A = 3
	goto r
}
func Fn25139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, j, k, K, L, N, O, P, l, Q, R, S, T, U, V, W i
	var X, Y, Z, aa, ab, n, ac, ad, o, q, ae, d, r, s, af, t i
	var w, x, ag, e, y, ah, z, A, C, ai, f, D, aj, E, F, G i
	var ak, g, H, al, J, h, am i
	c = l0
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch j {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if W != 0 {
		goto a
	}
	switch j + -13 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	case 12:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		h = 96
		goto c
	case 19:
		goto n
	case 21:
		goto o
	case 22:
		goto p
	case 29:
		goto b
	}
a:
	return
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 220, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 495, 1))))
	U = Q | T
	*B(p.Add(a, u(l))) = b(U)
	return
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 220, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 495, 1))))
	P = K | O
	*B(p.Add(a, u(k))) = b(P)
	return
c:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	c = am
	goto d
b:
	h = 100
	goto c
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(F))+4))
	g = ak
	H = G << 2
q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25139(m, al, l1, l2)
	a = m.M
	J = H + -4
	if J != 0 {
		g = g + 4
		H = J
		goto q
	}
	goto a
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(A))+4))
	f = ai
	D = C << 2
r:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25139(m, aj, l1, l2)
	a = m.M
	E = D + -4
	if E != 0 {
		f = f + 4
		D = E
		goto r
	}
	goto a
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(w))+4))
	e = ag
	y = x << 2
s:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25139(m, ah, l1, l2)
	a = m.M
	z = y + -4
	if z != 0 {
		e = e + 4
		y = z
		goto s
	}
	goto a
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25139(m, ad, l1, l2)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if q == 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(o))+4))
	d = ae
	r = q * 36
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if s != l1 {
		goto u
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn25140(m, af, s, l2)
	a = m.M
u:
	t = r + -36
	if t != 0 {
		d = d + 36
		r = t
		goto t
	}
	goto a
o:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if n != l1 {
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+96))
	Fn25140(m, ac, n, l2)
	a = m.M
	return
n:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25139(m, ab, l1, l2)
	a = m.M
	h = 108
	goto c
m:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25139(m, aa, l1, l2)
	a = m.M
	goto b
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25139(m, Z, l1, l2)
	a = m.M
	goto b
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25139(m, Y, l1, l2)
	a = m.M
	goto b
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25139(m, X, l1, l2)
	a = m.M
	goto b
}
func Fn25587(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, U, f, V, o, h, D, d, e, g, b, w, W, X, x, E i
	var F, Y, G, Z, aa, y, ab, ac, H, z, K, ad, L, ae, q, af i
	var ag, A, ah, ai, N, O, P, k, Q, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, R, S, at, au, av, aw, r, T, s, l, n, t, c i
	var ax j
	C = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = C
	V = *I(p.Add(a, v(u(l0))+28))
	o = V + 1
	*I(p.Add(a, v(u(l0))+44)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	h = 1038
	D = *I(p.Add(a, v(u(l0))+24))
	if u(D) <= u(o) {
		c = h
		goto a
	}
	d = C
	e = o
	g = D
	b = 0
i:
	w = *I(p.Add(a, v(u(l0))+16))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+W)), 0, 1))))
	switch X {
	case 0:
		goto j
	default:
	case 7:
		c = h
		goto a
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
	r = e + 1
d:
	*I(p.Add(a, v(u(l0))+28)) = r
	T = d + 1
	*I(p.Add(a, v(u(l0))+48)) = T
	s = T
	l = r
	n = g
	t = b
c:
	if u(l) < u(n) {
		d = s
		e = l
		g = n
		b = t
		goto i
	}
	c = h
a:
	m.G0 = f + 16
	return c
e:
	c = 1038
	goto a
m:
	A = e + 1
	if u(g) <= u(A) {
		goto f
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+ah)), 0, 1))))
	if ai != 11 {
		goto f
	}
	N = 2
	O = e + N
	*I(p.Add(a, v(u(l0))+28)) = O
	P = d + N
	*I(p.Add(a, v(u(l0))+48)) = P
	s = P
	l = O
	n = g
	t = b + 1
	goto c
j:
	q = e + 1
	if u(g) <= u(q) {
		r = q
		goto d
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+af)), 0, 1))))
	if ag != 12 {
		r = q
		goto d
	}
	c = h
	goto a
k:
	G = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	y = m.T0[aa].(func(*base.Module, i, i, i) i)(m, G, e, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+28))
	H = 1
	if u(H) < u(y) {
		goto n
	}
	z = H
o:
	K = ac + z
	*I(p.Add(a, v(u(l0))+28)) = K
	ad = *I(p.Add(a, v(u(l0))+48))
	L = ad + z
	*I(p.Add(a, v(u(l0))+48)) = L
	if y == 0 {
		c = h
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+24))
	s = L
	l = K
	n = ae
	t = b
	goto c
l:
	x = 1
	E = e + x
	*I(p.Add(a, v(u(l0))+28)) = E
	F = d + x
	*I(p.Add(a, v(u(l0))+48)) = F
	Y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Y + x
	s = F
	l = E
	n = g
	t = b
	goto c
b:
	return 0
n:
	z = y
	goto o
f:
	if d == 0 {
		c = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = A
	k = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6332, 1))))
	if Q != 1 {
		goto g
	}
	if b != 0 {
		goto g
	}
	aj = *I(p.Add(a, v(u(k))+12))
	ak = *I(p.Add(a, v(u(l0))+44))
	al = Fn52155(m, aj, ak, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = al
	c = 1035
	goto a
g:
	if Q != 0 {
		goto p
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ap = *I(p.Add(a, v(u(l0))+44))
	aq = *I(p.Add(a, v(u(k))+1736))
	ar = Fn24136(m, k, f+8, ao, ap, d, aq, an)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto e
	}
h:
	if b == 0 {
		goto q
	}
	au = *I(p.Add(a, v(u(l0))+44))
	av = *I(p.Add(a, v(u(l0))+48))
	Fn25593(m, l0, f+8, au, av, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
q:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(l0))+44)) = ax
	c = 1035
	goto a
p:
	R = d - b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = R
	S = Fn13858(m, k+4, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, v(u(f))+8)) = S
	if S == 0 {
		goto e
	}
	goto h
	goto h
}
func Fn25588(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, U, f, V, o, h, D, d, e, g, b, w, W, X, x, E i
	var F, Y, G, Z, aa, y, ab, ac, H, z, K, ad, L, ae, q, af i
	var ag, A, ah, ai, N, O, P, k, Q, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, R, S, at, au, av, aw, r, T, s, l, n, t, c i
	var ax j
	C = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = C
	V = *I(p.Add(a, v(u(l0))+28))
	o = V + 1
	*I(p.Add(a, v(u(l0))+44)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	h = 1038
	D = *I(p.Add(a, v(u(l0))+24))
	if u(D) <= u(o) {
		c = h
		goto a
	}
	d = C
	e = o
	g = D
	b = 0
i:
	w = *I(p.Add(a, v(u(l0))+16))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+W)), 0, 1))))
	switch X {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 7:
		c = h
		goto a
	case 9:
		goto l
	case 10:
		goto m
	}
	r = e + 1
d:
	*I(p.Add(a, v(u(l0))+28)) = r
	T = d + 1
	*I(p.Add(a, v(u(l0))+48)) = T
	s = T
	l = r
	n = g
	t = b
c:
	if u(l) < u(n) {
		d = s
		e = l
		g = n
		b = t
		goto i
	}
	c = h
a:
	m.G0 = f + 16
	return c
e:
	c = 1038
	goto a
k:
	A = e + 1
	if u(g) <= u(A) {
		goto f
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+ah)), 0, 1))))
	if ai != 2 {
		goto f
	}
	N = 2
	O = e + N
	*I(p.Add(a, v(u(l0))+28)) = O
	P = d + N
	*I(p.Add(a, v(u(l0))+48)) = P
	s = P
	l = O
	n = g
	t = b + 1
	goto c
j:
	q = e + 1
	if u(g) <= u(q) {
		r = q
		goto d
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+af)), 0, 1))))
	if ag != 12 {
		r = q
		goto d
	}
	c = h
	goto a
l:
	G = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	y = m.T0[aa].(func(*base.Module, i, i, i) i)(m, G, e, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+28))
	H = 1
	if u(H) < u(y) {
		goto n
	}
	z = H
o:
	K = ac + z
	*I(p.Add(a, v(u(l0))+28)) = K
	ad = *I(p.Add(a, v(u(l0))+48))
	L = ad + z
	*I(p.Add(a, v(u(l0))+48)) = L
	if y == 0 {
		c = h
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+24))
	s = L
	l = K
	n = ae
	t = b
	goto c
m:
	x = 1
	E = e + x
	*I(p.Add(a, v(u(l0))+28)) = E
	F = d + x
	*I(p.Add(a, v(u(l0))+48)) = F
	Y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Y + x
	s = F
	l = E
	n = g
	t = b
	goto c
b:
	return 0
n:
	z = y
	goto o
f:
	if d == 0 {
		c = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = A
	k = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6332, 1))))
	if Q != 1 {
		goto g
	}
	if b != 0 {
		goto g
	}
	aj = *I(p.Add(a, v(u(k))+12))
	ak = *I(p.Add(a, v(u(l0))+44))
	al = Fn52155(m, aj, ak, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = al
	c = 1033
	goto a
g:
	if Q != 0 {
		goto p
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ap = *I(p.Add(a, v(u(l0))+44))
	aq = *I(p.Add(a, v(u(k))+1736))
	ar = Fn24136(m, k, f+8, ao, ap, d, aq, an)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto e
	}
h:
	if b == 0 {
		goto q
	}
	au = *I(p.Add(a, v(u(l0))+44))
	av = *I(p.Add(a, v(u(l0))+48))
	Fn25594(m, l0, f+8, au, av, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
q:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(l0))+44)) = ax
	c = 1033
	goto a
p:
	R = d - b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = R
	S = Fn13858(m, k+4, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, v(u(f))+8)) = S
	if S == 0 {
		goto e
	}
	goto h
	goto h
}
func Fn25735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, P, Q, R, S, T, o, f, U, g, V, W, X, h, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, q, r, s, d, ai, aj, t, w i
	var x, y, e, ak, al, z, A, C, am, j, D, an, E, F, G, ao i
	var k, H, ap, J, K, L, aq, l, N, ar, O, n, as i
	c = l0
e:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch P {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18:
		goto f
	case 12:
		goto g
	default:
		o = 0
	}
h:
	f = o
i:
	if f != 0 {
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = U
d:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if Y != 0 {
		goto a
	}
	Z = i(*B(p.Add(a, u(c))))
	switch Z + -13 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 12:
		goto n
	case 13:
		goto o
	case 14:
		goto p
	case 15:
		goto q
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		n = 96
		goto c
	case 19:
		goto r
	case 21:
		goto s
	case 22:
		goto t
	case 24:
		goto u
	case 29:
		goto b
	}
a:
	return
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 584, 1))))
	if W != 1 {
		h = g
		goto d
	}
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(X)
	h = g
	goto d
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	o = T
	goto h
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	f = S
	goto i
c:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4)))
	c = as
	goto e
b:
	n = 100
	goto c
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if L == 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(K))+4))
	l = aq
	N = L << 2
v:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn25735(m, ar, l1)
	a = m.M
	O = N + -4
	if O != 0 {
		l = l + 4
		N = O
		goto v
	}
	goto a
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(F))+4))
	k = ao
	H = G << 2
w:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn25735(m, ap, l1)
	a = m.M
	J = H + -4
	if J != 0 {
		k = k + 4
		H = J
		goto w
	}
	goto a
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(A))+4))
	j = am
	D = C << 2
x:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn25735(m, an, l1)
	a = m.M
	E = D + -4
	if E != 0 {
		j = j + 4
		D = E
		goto x
	}
	goto a
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(w))+4))
	e = y
y:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	Fn25755(m, ak, al, l1)
	a = m.M
	z = e + 8
	if z != y+x<<3 {
		e = z
		goto y
	}
	goto a
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25735(m, ah, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(q))+4))
	d = s
z:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	Fn25755(m, ai, aj, l1)
	a = m.M
	t = d + 36
	if t != s+r*36 {
		d = t
		goto z
	}
	goto a
s:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	Fn25755(m, af, ag, l1)
	a = m.M
	return
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25735(m, ae, l1)
	a = m.M
	n = 108
	goto c
q:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25735(m, ad, l1)
	a = m.M
	goto b
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25735(m, ac, l1)
	a = m.M
	goto b
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25735(m, ab, l1)
	a = m.M
	goto b
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25735(m, aa, l1)
	a = m.M
	goto b
}
func Fn25752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, G, e, K, L, s, N, O, n, P, Q, k, R, S, T, l i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai i
	var aj, ak, w, al, am, x, an, c, ao, d, y, q, z, A, C, ap i
	var aq, ar, as, at, o, au, r, av, aw, ax, g, ay, az, aA, D, aB i
	var E i
	var f j
	F = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(F)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 532, 4)))
	s = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	O = m.G1
	n = 0
f:
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 536, 4)))
	k = m.T0[Q].(func(*base.Module, i, i) i)(m, l1, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 536, 4)))
	l = m.T0[T].(func(*base.Module, i, i) i)(m, l2, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 116, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 16 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 16 {
		goto d
	}
	ad = Fn25752(m, l0, k, l, l3, l4, e+15)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 76, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 412, 4)))
	*I(p.Add(a, v(u(t))+412)) = ah + 1
g:
	x = Fn9798(m, 296)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn10571(m, x, k, l)
	a = m.M
	ao = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ao)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	y = 1
	*I(p.Add(a, v(u(c))+80)) = y
	*I(p.Add(a, u(c))) = 9758276
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = f
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	q = 15060140
	*I(p.Add(a, v(u(c))+264)) = q
	*J(p.Add(a, v(u(c))+256)) = f
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = q
	*J(p.Add(a, v(u(c))+236)) = f
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = q
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(y)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+172)) = z + 4
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = A
	*I(p.Add(a, v(u(c))+136)) = A
	*I(p.Add(a, u(c))) = 9757524
	C = *I(p.Add(a, v(u(c))+116))
	ap = i(*B(p.Add(a, v(u(c))+105)))
	aq = Fn9831(m, c+168, c, C, C+4, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	as = 1
	*B(p.Add(a, v(u(c))+103)) = b(as)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = *I(p.Add(a, v(u(o))+4))
	if u(au-r) < 8 {
		goto h
	}
	*I(p.Add(a, v(u(o))+4)) = r + 8
	g = r
i:
	if g != 0 {
		goto j
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 0
c:
	D = n + 1
	if s != D {
		n = D
		goto f
	}
e:
	aB = 1
	*B(p.Add(a, u(l5))) = b(aB)
	E = 0
k:
	m.G0 = e + 16
	return E
b:
	E = 1
	goto k
a:
	return 0
d:
	ai = Fn25753(m, l0, k, l, 0, l3, e+15)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 76, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 412, 4)))
	*I(p.Add(a, v(u(w))+412)) = al + 1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if am != 0 {
		goto c
	}
	goto g
h:
	av = Fn52150(m, o, 8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		g = av
		goto i
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = g
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(l4))+8)) = aA + 1
	goto c
}
func Fn25765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, g, P, j, D, Q, R, y, k, b, l, S, z, A i
	var B, T, U, e, n, o, E, V, q, G, d, r, s, t, W, h i
	var w, X, Y, Z, aa, ab, x, C, H, K, ac, ad, L, ae, af i
	var ag f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(c) {
		b = c
		goto i
	}
	if u(g) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), ag)))
	if u(g) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(g)) {
		goto d
	}
	if u(j) < 2 {
		goto j
	}
	D = i(1) << (uint(32-base.I32_clz(j+-1)) % 32)
k:
	y = D
l:
	if u(y) < u(c) {
		goto m
	}
	k = y
n:
	if u(g) <= u(k) {
		goto b
	}
	if k == 0 {
		goto o
	}
	b = k
i:
	if 1073741824 <= u(b) {
		goto p
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, v(u(l))+4))
	A = b << 2
	B = (A + 7) & -8
	if u(S-z) < u(B) {
		goto q
	}
	*I(p.Add(a, v(u(l))+4)) = z + B
	e = z
r:
	if e == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = e
	if A == 0 {
		goto t
	}
	base.MemoryFill(m, e, i(0), A)
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto u
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+q<<2)), 0, 4))) = l0 + 12
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto w
	}
	h = t & (b + -1)
f:
	if h != s {
		goto x
	}
	x = d
	C = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = C
		goto v
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
s:
	L = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*J(p.Add(a, u(l0))) = 0
	goto b
d:
	Q = Fn7927(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = Q
	goto l
j:
	D = j
	goto k
m:
	k = c
	goto n
q:
	T = Fn52150(m, l, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto r
u:
	if u(o) < u(b) {
		q = o
		goto e
	}
	V = base.I32_rem_u_s(o, b)
	q = V
	goto e
w:
	if u(t) < u(b) {
		h = t
		goto f
	}
	W = base.I32_rem_u_s(t, b)
	h = W
	goto f
x:
	w = e + h<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if X == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		C = h
		goto g
	}
	Y = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = Y
	Z = *I(p.Add(a, u(w)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(d))) = aa
	ab = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = d
	x = r
	C = s
	goto g
}
func Fn26009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, c, C, aI, aJ, D, E, w, d, e, aK, aL, F, G, X, Y i
	var h, k, aM, Z, aa, aN, H, ab, aO, aP, aQ, aR, aS, l, ac, K i
	var aT, x, ad, L, aU, aV, ae, af, ag, ah, aW, aX, aY, ai, aj, n i
	var ak, aZ, al, am, o, q, N, an, ao, ap, a0, O, a1, aq, a2, a3 i
	var P, Q, ar, as, at, y, R, au, av, f, a4, S, a5, r, a6, T i
	var a7, s, z, g, A, U, a8, aw, ax, a9, ba, bb, bc, bd, t, ay i
	var az, aA, aB, aC, aD, aE, aF, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, V, aG i
	var bo, W, bp j
	_, _, _ = aM, bi, bl
	aH = m.G0
	c = aH - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	if aJ <= C {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(C) < u(D) {
		goto b
	}
	E = C
	w = D
	d = D << 3
j:
	e = *I(p.Add(a, u(l0)))
	if u(E) <= u(w) {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aK != 1 {
		goto e
	}
	aL = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aL+d)), 0, 4)))
	G = *I(p.Add(a, v(u(l0))+28))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Y = 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(X+F*Y)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(X+G*Y)), 4, 4)))
	aM = base.B2i32(h == k)
	if h == k {
		goto k
	}
	Z = base.B2i32(h < k)
l:
	if Z != 0 {
		V = E
		goto m
	}
	if h == k {
		goto n
	}
	aa = base.B2i32(k < h)
o:
	if aa != 1 {
		goto b
	}
e:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4)))
	if H != 0 {
		goto p
	}
	ab = *I(p.Add(a, v(u(e))+48))
	aO = Fn25997(m, aN, ab)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	l = aO
	ac = ab
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ac
	*I(p.Add(a, v(u(c))+24)) = l
	K = i(*B(p.Add(a, v(u(l0))+20)))
	if w != 0 {
		goto r
	}
	x = 0
s:
	if 1 < u(K) {
		goto t
	}
	ad = 1
u:
	L = l + d
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if u(K) < 2 {
		goto v
	}
	ae = 1
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(L+4)), 0, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+16))
	ag = af << 3
	if ag == x {
		ai = l
		aj = af
		goto x
	}
	ah = ag - x
	if ah == 0 {
		goto y
	}
	aW = *I(p.Add(a, v(u(l0))+12))
	base.MemoryCopy(m, L+8, aW+x, ah)
y:
	aX = *I(p.Add(a, v(u(l0))+16))
	aY = *I(p.Add(a, v(u(c))+24))
	ai = aY
	aj = aX
x:
	*B(p.Add(a, v(u(c))+16)) = b(ad)
	*I(p.Add(a, v(u(c))+8)) = ai
	*I(p.Add(a, v(u(c))+12)) = aj + 1
	n = c + 8
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if ak != 0 {
		goto z
	}
	at = 0
A:
	*I(p.Add(a, v(u(n))+4)) = at
	y = *I(p.Add(a, u(l0)))
	R = c + 8
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	if au == 0 {
		goto f
	}
	av = *I(p.Add(a, v(u(y))+36))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	a4 = *I(p.Add(a, u(R)))
	S = *I(p.Add(a, v(u(y))+8))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 1))))
	r = av
B:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if a6 != 2 {
		goto a
	}
	W = *J(p.Add(a, u(r)))
	T = base.I32_wrap_i64(j(v(W) >> 32))
	if u(T) < u(f) {
		goto a
	}
	a7 = i(*B(p.Add(a, v(u(r))+8)))
	if a5&255 != a7&255 {
		goto a
	}
	if f != 0 {
		goto g
	}
	if 4294967296 <= v(W) {
		goto g
	}
	aF = 1
C:
	if aF == 0 {
		goto D
	}
	be = *I(p.Add(a, v(u(l0))+4))
	bf = *I(p.Add(a, v(u(l0))+8))
	Fn26008(m, y, l1, be, bf, c+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto E
	}
D:
	bk = *I(p.Add(a, v(u(l0))+32))
	bl = Fn25999(m, c+20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if bk == 1 {
		goto b
	}
	bn = *I(p.Add(a, v(u(l0))+16))
	V = bn
m:
	aG = w + 1
	if u(aG) <= u(V) {
		E = V
		w = aG
		d = d + 8
		goto j
	}
b:
	m.G0 = c + 32
	return
k:
	Z = base.B2i32(F < G)
	goto l
n:
	aa = base.B2i32(G < F)
	goto o
p:
	*I(p.Add(a, v(u(e))+140)) = H + -1
	aQ = *I(p.Add(a, v(u(e))+136))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+H<<2+-4)), 0, 4)))
	aS = *I(p.Add(a, v(u(e))+48))
	l = aR
	ac = aS
	goto q
c:
	return
r:
	if d == 0 {
		goto F
	}
	aT = *I(p.Add(a, v(u(l0))+12))
	base.MemoryCopy(m, l, aT, d)
F:
	x = d
	goto s
t:
	ad = K
	goto u
v:
	ae = aV
	goto w
z:
	aZ = *I(p.Add(a, u(n)))
	al = 0
	am = ak
	o = al
	q = aZ
	N = al
G:
	an = 3
	ao = o << (uint(an) % 32)
	ap = q + N<<(uint(an)%32)
	if o == 0 {
		goto H
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	O = 0
I:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q+O)), 0, 4)))
	if a0 == a1 {
		P = am
		Q = o
		ar = q
		goto J
	}
	aq = O + 8
	if ao != aq {
		O = aq
		goto I
	}
H:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ao)), 0, 8))) = bo
	a2 = *I(p.Add(a, u(n)))
	a3 = *I(p.Add(a, v(u(n))+4))
	P = a3
	Q = o + 1
	ar = a2
J:
	as = N + 1
	if u(as) < u(P) {
		am = P
		o = Q
		q = ar
		N = as
		goto G
	}
	at = Q
	goto A
h:
	aF = aE
	goto C
f:
	aE = 0
	goto h
a:
	aD = r + 40
	if aD != av+au*40 {
		r = aD
		goto B
	}
	goto f
g:
	s = base.I32_wrap_i64(W)
	z = T
	g = 0
	A = 1
	U = base.B2i32(f != 0)
i:
	if u(z) < u(f-g) {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S+a8*12)), 4, 4)))
	if U&1 == 0 {
		goto d
	}
	ax = a4 + g<<3
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(S+a9*12)), 4, 4)))
	if ba != aw {
		goto d
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4)))
	if bb != bc {
		goto d
	}
	t = g + 1
K:
	ay = z + -1
	az = s + 8
	aA = 1
	aB = A + aA
	aC = base.B2i32(u(t) < u(f))
	if u(t) < u(f) {
		s = az
		z = ay
		g = t
		A = aB
		U = aC
		goto i
	}
	if u(A) < u(T) {
		s = az
		z = ay
		g = t
		A = aB
		U = aC
		goto i
	}
	aE = aA
	goto h
d:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+aw*12)), 8, 1))))
	if bd != 1 {
		goto a
	}
	t = g
	goto K
E:
	bh = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn25999(m, c+20)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto c
}
func Fn26013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, g, P, j, D, Q, R, y, k, b, l, S, z, A i
	var B, T, U, e, n, o, E, V, q, G, d, r, s, t, W, h i
	var w, X, Y, Z, aa, ab, x, C, H, K, ac, ad, L, ae, af i
	var ag f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(c) {
		b = c
		goto i
	}
	if u(g) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), ag)))
	if u(g) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(g)) {
		goto d
	}
	if u(j) < 2 {
		goto j
	}
	D = i(1) << (uint(32-base.I32_clz(j+-1)) % 32)
k:
	y = D
l:
	if u(y) < u(c) {
		goto m
	}
	k = y
n:
	if u(g) <= u(k) {
		goto b
	}
	if k == 0 {
		goto o
	}
	b = k
i:
	if 1073741824 <= u(b) {
		goto p
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, v(u(l))+4))
	A = b << 2
	B = (A + 7) & -8
	if u(S-z) < u(B) {
		goto q
	}
	*I(p.Add(a, v(u(l))+4)) = z + B
	e = z
r:
	if e == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = e
	if A == 0 {
		goto t
	}
	base.MemoryFill(m, e, i(0), A)
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto u
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+q<<2)), 0, 4))) = l0 + 12
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto w
	}
	h = t & (b + -1)
f:
	if h != s {
		goto x
	}
	x = d
	C = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = C
		goto v
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
s:
	L = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*J(p.Add(a, u(l0))) = 0
	goto b
d:
	Q = Fn7927(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = Q
	goto l
j:
	D = j
	goto k
m:
	k = c
	goto n
q:
	T = Fn52150(m, l, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto r
u:
	if u(o) < u(b) {
		q = o
		goto e
	}
	V = base.I32_rem_u_s(o, b)
	q = V
	goto e
w:
	if u(t) < u(b) {
		h = t
		goto f
	}
	W = base.I32_rem_u_s(t, b)
	h = W
	goto f
x:
	w = e + h<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if X == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		C = h
		goto g
	}
	Y = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = Y
	Z = *I(p.Add(a, u(w)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(d))) = aa
	ab = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = d
	x = r
	C = s
	goto g
}
func Fn26223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, H, c, w, K, x, L, y, N, O, h, f, z, k, d, l i
	var n, P, g, Q, R, S, T, U, V, o, A, W, X, Y, Z, aa i
	var ab, C, ac, ad, q, ae, af, ag, ah, ai, aj, ak, al, D, am, an i
	var E, ao, e, ap, aq, r, F, s, ar, as, G i
	var at j
	t = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	if K != 3 {
		h = t
		f = t
		goto c
	}
	x = 0
	L = *I(p.Add(a, v(u(l1))+200))
	if u(L) < 2 {
		h = x
		f = x
		goto c
	}
	y = 1
	N = Fn52246(m, l0, 1476967, y, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = y
	f = base.B2i32(N != 0)
c:
	if w == 0 {
		s = f
		goto e
	}
	z = 0
	k = w
	d = f
	l = z
	n = z
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	g = P + l
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))))
	if Q != 1 {
		goto g
	}
	R = Fn52246(m, l0, 913602, 8, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = d + base.B2i32(R != 0)
b:
	if k == 1 {
		r = e
		goto h
	}
	ap = Fn52246(m, l0, 1409934, 1, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = e + base.B2i32(ap != 0)
h:
	F = k + -1
	if F != 0 {
		k = F
		d = r
		l = l + 20
		n = n + 4
		goto f
	}
	s = r
e:
	if h == 0 {
		G = s
		goto i
	}
	ar = Fn52246(m, l0, 1475708, 1, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = s + base.B2i32(ar != 0)
i:
	m.G0 = c + 32
	return G
a:
	return 0
g:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+17)), 0, 1))))
	if T != 1 {
		goto j
	}
	U = Fn52246(m, l0, 878768, 4, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = d + base.B2i32(U != 0)
	goto b
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	if o != 0 {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	W = Fn9478(m, A)
	a = m.M
	X = Fn52246(m, l0, A, W, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = d + base.B2i32(X != 0)
	goto b
k:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if Z != 1 {
		goto l
	}
	aa = Fn52246(m, l0, 878768, 4, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = d + base.B2i32(aa != 0)
	goto b
l:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(C)
	*I(p.Add(a, v(u(c))+24)) = C
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	ac = *I(p.Add(a, v(u(l1))+68))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+n)), 0, 4)))
	q = 0
	ae = Fn26213(m, c+12, o, ad, q, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	ag = *I(p.Add(a, v(u(c))+12))
	ah = *I(p.Add(a, v(u(c))+16))
	ai = Fn52246(m, l0, ag, ah, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	an = i(*B(p.Add(a, v(u(c))+28)))
	if an != 1 {
		goto m
	}
	E = 0
	*I(p.Add(a, v(u(c))+24)) = E
	*B(p.Add(a, v(u(c))+28)) = b(E)
	ao = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ao)
	a = m.M
m:
	e = ae + d + base.B2i32(ai != 0)
	goto b
d:
	ak = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if al != 1 {
		goto n
	}
	D = 0
	*I(p.Add(a, v(u(c))+24)) = D
	*B(p.Add(a, v(u(c))+28)) = b(D)
	am = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, am)
	a = m.M
n:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
}
func Fn26594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, g, P, j, D, Q, R, y, k, b, l, S, z, A i
	var B, T, U, e, n, o, E, V, q, G, d, r, s, t, W, h i
	var w, X, Y, Z, aa, ab, x, C, H, K, ac, ad, L, ae, af i
	var ag f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(c) {
		b = c
		goto i
	}
	if u(g) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), ag)))
	if u(g) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(g)) {
		goto d
	}
	if u(j) < 2 {
		goto j
	}
	D = i(1) << (uint(32-base.I32_clz(j+-1)) % 32)
k:
	y = D
l:
	if u(y) < u(c) {
		goto m
	}
	k = y
n:
	if u(g) <= u(k) {
		goto b
	}
	if k == 0 {
		goto o
	}
	b = k
i:
	if 1073741824 <= u(b) {
		goto p
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, v(u(l))+4))
	A = b << 2
	B = (A + 7) & -8
	if u(S-z) < u(B) {
		goto q
	}
	*I(p.Add(a, v(u(l))+4)) = z + B
	e = z
r:
	if e == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = e
	if A == 0 {
		goto t
	}
	base.MemoryFill(m, e, i(0), A)
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto u
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+q<<2)), 0, 4))) = l0 + 12
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto w
	}
	h = t & (b + -1)
f:
	if h != s {
		goto x
	}
	x = d
	C = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = C
		goto v
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
s:
	L = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*J(p.Add(a, u(l0))) = 0
	goto b
d:
	Q = Fn7927(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = Q
	goto l
j:
	D = j
	goto k
m:
	k = c
	goto n
q:
	T = Fn52150(m, l, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto r
u:
	if u(o) < u(b) {
		q = o
		goto e
	}
	V = base.I32_rem_u_s(o, b)
	q = V
	goto e
w:
	if u(t) < u(b) {
		h = t
		goto f
	}
	W = base.I32_rem_u_s(t, b)
	h = W
	goto f
x:
	w = e + h<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if X == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		C = h
		goto g
	}
	Y = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = Y
	Z = *I(p.Add(a, u(w)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(d))) = aa
	ab = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = d
	x = r
	C = s
	goto g
}
func Fn26603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, g, P, j, D, Q, R, y, k, b, l, S, z, A i
	var B, T, U, e, n, o, E, V, q, G, d, r, s, t, W, h i
	var w, X, Y, Z, aa, ab, x, C, H, K, ac, ad, L, ae, af i
	var ag f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(c) {
		b = c
		goto i
	}
	if u(g) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), ag)))
	if u(g) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(g)) {
		goto d
	}
	if u(j) < 2 {
		goto j
	}
	D = i(1) << (uint(32-base.I32_clz(j+-1)) % 32)
k:
	y = D
l:
	if u(y) < u(c) {
		goto m
	}
	k = y
n:
	if u(g) <= u(k) {
		goto b
	}
	if k == 0 {
		goto o
	}
	b = k
i:
	if 1073741824 <= u(b) {
		goto p
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, v(u(l))+4))
	A = b << 2
	B = (A + 7) & -8
	if u(S-z) < u(B) {
		goto q
	}
	*I(p.Add(a, v(u(l))+4)) = z + B
	e = z
r:
	if e == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = e
	if A == 0 {
		goto t
	}
	base.MemoryFill(m, e, i(0), A)
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto u
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+q<<2)), 0, 4))) = l0 + 12
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto w
	}
	h = t & (b + -1)
f:
	if h != s {
		goto x
	}
	x = d
	C = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = C
		goto v
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
s:
	L = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*J(p.Add(a, u(l0))) = 0
	goto b
d:
	Q = Fn7927(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = Q
	goto l
j:
	D = j
	goto k
m:
	k = c
	goto n
q:
	T = Fn52150(m, l, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto r
u:
	if u(o) < u(b) {
		q = o
		goto e
	}
	V = base.I32_rem_u_s(o, b)
	q = V
	goto e
w:
	if u(t) < u(b) {
		h = t
		goto f
	}
	W = base.I32_rem_u_s(t, b)
	h = W
	goto f
x:
	w = e + h<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if X == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		C = h
		goto g
	}
	Y = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = Y
	Z = *I(p.Add(a, u(w)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(d))) = aa
	ab = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = d
	x = r
	C = s
	goto g
}
func Fn26997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, c, bF, bG, aI, bH, aJ, aK, N, ab, E, D, bI, bJ, f, ac i
	var aL, ad, aM, ae, aN, af, aO, ag, aP, aQ, ah, aR, ai, aS, s, j i
	var l, F, bK, O, aj, P, ak, aT, aU, aV, aW, al, am, Q, R, aX i
	var aY, aZ, an, ao, T, a0, a1, a2, a3, ap, t, n, bL, bM, g, aq i
	var a4, a5, ar, a6, as, a7, a8, at, a9, au, ba, av, aw, bb, ax, bc i
	var bd, w, o, q, G, bN, U, ay, V, az, be, bf, bg, bh, aA, aB i
	var W, X, bi, bj, bk, aC, aD, Y, bl, bm, bn, bo, aE, x, r, bO i
	var bp, bP, bQ, bR, bS, bq, bT, bU, bV, bW, bX, d, bY, y, bZ, z i
	var br, bs, b0, Z, K, bt, bu, bv, b1, b2, b3, b4, aF, aG, b5, b6 i
	var e, b7, A, b8, C, bw, bx, b9, aa, L, by, bz, bA, ca, cb, cc i
	var cd, bB, aH, ce, bC, bD i
	_, _ = bR, bV
	bE = m.G0
	c = bE - 416
	m.G0 = c
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 324, 4)))
	aI = m.T0[bG].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if aJ == aK {
		goto h
	}
	N = l3 + 4
	ab = aJ
m:
	E = c + 208
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if bJ < 0 {
		goto n
	}
	f = D
o:
	ac = 192
	if (f^E)&3 == 0 {
		goto p
	}
	am = f
	Q = ac
	R = E
i:
	if Q == 0 {
		ap = R
		goto f
	}
	aX = am
	aY = Q
	aZ = R
q:
	an = aX
	ao = aY
	T = aZ
r:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a0)
	if a0 != 0 {
		goto s
	}
	t = T
	n = ao
a:
	if n == 0 {
		goto t
	}
	base.MemoryFill(m, t, i(0), n)
t:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 23, 1))))
	if bM < 0 {
		goto u
	}
	g = D + 12
v:
	aq = 192
	if (g^c)&3 == 0 {
		goto w
	}
	aB = g
	W = aq
	X = c
j:
	if W == 0 {
		aE = X
		goto g
	}
	bi = aB
	bj = W
	bk = X
x:
	aC = bi
	aD = bj
	Y = bk
y:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(bl)
	if bl != 0 {
		goto z
	}
	x = Y
	r = aD
b:
	if r == 0 {
		goto A
	}
	base.MemoryFill(m, x, i(0), r)
A:
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if bO != 2 {
		goto B
	}
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 108, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 48, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i) i)(m, bp, c+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	bq = *I(p.Add(a, k[4]))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 108, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 48, 4)))
	bV = m.T0[bU].(func(*base.Module, i, i) i)(m, bq, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
B:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn16235(m, 424, bX, 9685386)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	if d == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	y = d + 20
	bZ = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 6, 1))) = b(bZ)
	z = 0
C:
	br = y + z
	if z == 192 {
		goto D
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+208+z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(br+7)), 0, 1))) = b(bs)
	if bs != 0 {
		z = z + 1
		goto C
	}
E:
	*H(p.Add(a, v(u(y))+2)) = h(z)
	Z = 0
	K = z + 8
F:
	bt = y + K
	if Z == 192 {
		goto G
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))) = b(bu)
	bv = 1
	if bu != 0 {
		Z = Z + bv
		K = K + bv
		goto F
	}
H:
	b2 = K + -5
	*H(p.Add(a, u(y))) = h(b2)
	b3 = i(*H(p.Add(a, v(u(y))+2)))
	b4 = K - b3 + -8
	*H(p.Add(a, v(u(y))+4)) = h(b4)
	*I(p.Add(a, v(u(d))+420)) = 1390
	*I(p.Add(a, v(u(d))+416)) = 515174
	aF = 0
	*I(p.Add(a, v(u(d))+16)) = aF
	*I(p.Add(a, v(u(d))+4)) = aF
	*I(p.Add(a, u(d))) = l2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = aG
	if aG == aF {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4))) = d + 8
I:
	*I(p.Add(a, v(u(d))+12)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = d
	b5 = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = b5 + 1
	b6 = *I(p.Add(a, v(u(l0))+12))
	e = Fn16235(m, 424, b6, 9685386)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	if e == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 8))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	A = e + 20
	b8 = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 6, 1))) = b(b8)
	C = 0
J:
	bw = A + C
	if C == 192 {
		goto K
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+208+C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bw+7)), 0, 1))) = b(bx)
	if bx != 0 {
		C = C + 1
		goto J
	}
L:
	*H(p.Add(a, v(u(A))+2)) = h(C)
	aa = 0
	L = C + 8
M:
	by = A + L
	if aa == 192 {
		goto N
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(k[5]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))) = b(bz)
	bA = 1
	if bz != 0 {
		aa = aa + bA
		L = L + bA
		goto M
	}
O:
	cb = L + -5
	*H(p.Add(a, u(A))) = h(cb)
	cc = i(*H(p.Add(a, v(u(A))+2)))
	cd = L - cc + -8
	*H(p.Add(a, v(u(A))+4)) = h(cd)
	*I(p.Add(a, v(u(e))+420)) = 1398
	*I(p.Add(a, v(u(e))+416)) = 515174
	bB = 0
	*I(p.Add(a, v(u(e))+16)) = bB
	*J(p.Add(a, u(e))) = 0
	aH = *I(p.Add(a, u(N)))
	*I(p.Add(a, v(u(e))+8)) = aH
	if aH == bB {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4))) = e + 8
P:
	*I(p.Add(a, v(u(e))+12)) = N
	*I(p.Add(a, v(u(l3))+4)) = e
	ce = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = ce + 1
	bC = ab + 4
	if bC == aK {
		goto h
	}
	ab = bC
	goto m
l:
	m.G0 = c + 416
	return bD
h:
	bD = 0
	goto l
c:
	return 0
Q:
	bD = 1
	goto l
n:
	f = bI
	goto o
f:
	t = ap
	n = 0
	goto a
p:
	if f&3 != 0 {
		goto R
	}
	s = f
	j = ac
	l = E
	F = 1
d:
	if F == 0 {
		ap = l
		goto f
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if bK != 0 {
		goto S
	}
	t = l
	n = j
	goto a
R:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aL)
	if aL == 0 {
		t = E
		n = ac
		goto a
	}
	ad = c + 209
	aM = 191
	ae = f + 1
	if ae&3 == 0 {
		goto T
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(aN)
	if aN == 0 {
		t = ad
		n = aM
		goto a
	}
	af = c + 210
	aO = 190
	ag = f + 2
	if ag&3 == 0 {
		goto U
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(aP)
	if aP == 0 {
		t = af
		n = aO
		goto a
	}
	aQ = 3
	ah = c + 211
	aR = 189
	ai = f + aQ
	if ai&aQ == 0 {
		goto V
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aS)
	if aS == 0 {
		t = ah
		n = aR
		goto a
	}
	s = f + 4
	j = 188
	l = c + 212
	F = 1
	goto d
T:
	s = ae
	j = aM
	l = ad
	F = 1
	goto d
U:
	s = ag
	j = aO
	l = af
	F = 1
	goto d
V:
	s = ai
	j = aR
	l = ah
	F = 1
	goto d
S:
	if u(j) < 4 {
		am = s
		Q = j
		R = l
		goto i
	}
	O = s
	aj = j
	P = l
W:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aT = -2139062144
	if (16843008-ak|ak)&aT != aT {
		aX = O
		aY = aj
		aZ = P
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ak
	aU = 4
	aV = P + aU
	aW = O + aU
	al = aj + -4
	if 3 < u(al) {
		O = aW
		aj = al
		P = aV
		goto W
	}
	am = aW
	Q = al
	R = aV
	goto i
X:
	ap = a2
	goto f
s:
	a1 = 1
	a2 = T + a1
	a3 = ao + -1
	if a3 != 0 {
		an = an + a1
		ao = a3
		T = a2
		goto r
	}
	goto X
u:
	g = bL
	goto v
g:
	x = aE
	r = 0
	goto b
w:
	if g&3 != 0 {
		goto Y
	}
	w = g
	o = aq
	q = c
	G = 1
e:
	if G == 0 {
		aE = q
		goto g
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if bN != 0 {
		goto Z
	}
	x = q
	r = o
	goto b
Y:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a4)
	if a4 == 0 {
		x = c
		r = aq
		goto b
	}
	a5 = 1
	ar = c + a5
	a6 = 191
	as = g + a5
	if as&3 == 0 {
		goto aa
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(a7)
	if a7 == 0 {
		x = ar
		r = a6
		goto b
	}
	a8 = 2
	at = c + a8
	a9 = 190
	au = g + a8
	if au&3 == 0 {
		goto ab
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(ba)
	if ba == 0 {
		x = at
		r = a9
		goto b
	}
	av = 3
	aw = c + av
	bb = 189
	ax = g + av
	if ax&av == 0 {
		goto ac
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(bc)
	if bc == 0 {
		x = aw
		r = bb
		goto b
	}
	bd = 4
	w = g + bd
	o = 188
	q = c + bd
	G = 1
	goto e
aa:
	w = as
	o = a6
	q = ar
	G = 1
	goto e
ab:
	w = au
	o = a9
	q = at
	G = 1
	goto e
ac:
	w = ax
	o = bb
	q = aw
	G = 1
	goto e
Z:
	if u(o) < 4 {
		aB = w
		W = o
		X = q
		goto j
	}
	U = w
	ay = o
	V = q
ad:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	be = -2139062144
	if (16843008-az|az)&be != be {
		bi = U
		bj = ay
		bk = V
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = az
	bf = 4
	bg = V + bf
	bh = U + bf
	aA = ay + -4
	if 3 < u(aA) {
		U = bh
		ay = aA
		V = bg
		goto ad
	}
	aB = bh
	W = aA
	X = bg
	goto j
ae:
	aE = bn
	goto g
z:
	bm = 1
	bn = Y + bm
	bo = aD + -1
	if bo != 0 {
		aC = aC + bm
		aD = bo
		Y = bn
		goto y
	}
	goto ae
k:
	goto Q
D:
	b0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(br+7)), 0, 1))) = b(b0)
	goto E
G:
	b1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))) = b(b1)
	goto H
K:
	b9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bw+7)), 0, 1))) = b(b9)
	goto L
N:
	ca = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))) = b(ca)
	goto O
}
func Fn27124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, d, O, P, Q, R, g, h, w, x, y, S, T, z i
	var U, V, A, W, X, Y, Z, l, n, e, C, o, aa, D, ab, E i
	var F, ac, ad, ae, af, G, q, ag, r, f, H, ah, ai, aj, ak, K i
	var al, am, an, s i
	var ao, ap, t j
	_ = ae
	L = m.G0
	c = L - 48
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 113, 1))))
	if N&16 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if d == l2 {
		goto b
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	O = Fn14661(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	g = 10818552
	h = 15221
	w = 15222
	x = 10818456
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = w
	*I(p.Add(a, v(u(c))+20)) = h
	*I(p.Add(a, v(u(c))+24)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = g
	y = 0
	*B(p.Add(a, v(u(c))+8)) = b(y)
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	T = *I(p.Add(a, k[6]))
	if T < y {
		goto j
	}
	z = 17821000
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z+U<<2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if l2 == 0 {
		goto l
	}
	if ao&1073741824 == 0 {
		goto m
	}
l:
	m.T0[h].(func(*base.Module, i, i))(m, c+8|4, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(c))+40))
	r = X
	f = 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == 0 {
		goto n
	}
	ah = *I(p.Add(a, v(u(c))+28))
	m.T0[H].(func(*base.Module, i))(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
n:
	ak = *I(p.Add(a, v(u(c))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if K == 0 {
		s = f
		goto e
	}
	al = *I(p.Add(a, v(u(c))+12))
	m.T0[K].(func(*base.Module, i))(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto p
	}
	s = f
e:
	m.G0 = c + 48
	return s
b:
	s = l2
	goto e
f:
	G = c + 24
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	q = 9916788
	*I(p.Add(a, u(G))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = q
	*I(p.Add(a, v(u(c))+36)) = 15225
	ag = 1
	*B(p.Add(a, v(u(c))+8)) = b(ag)
	*I(p.Add(a, v(u(c))+20)) = 15226
	r = q
	f = d
	goto d
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))))
	if Q&1 == 0 {
		goto f
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 1))))
	if R&64 == 0 {
		goto f
	}
	g = 10818744
	h = 15223
	w = 15224
	x = 10818648
	goto i
a:
	return 0
j:
	z = S
	goto k
c:
	ad = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn26986(m, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	l = 1286
	n = 0
	e = -40
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if l < o {
		goto g
	}
	if C+o <= l {
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	D = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+(l-o)<<(uint(D)%32)+n<<(uint(D)%32))), 0, 4)))
	F = ab
r:
	*I(p.Add(a, u(c))) = A
	Fn25222(m, l0, 1, 1286, F, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	r = g
	f = l2
	goto d
s:
	F = 433701
	goto r
g:
	E = e + 4
	if E != 0 {
		n = C + n
		e = E
		goto q
	}
	goto s
o:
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
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27701(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.M
	var W, f, g, G, X, Y, o, h, H, q, Z, K, aa, L, N, ab i
	var ac, b, ad, ae, r, O, af, s, P, c, Q, t, ag, ah, ai, R i
	var d, aj, w, x, ak, al, y, S, l, T, z, U, A, am, C, D i
	var an, E, F, ao, ap, aq, ar, as, at, au i
	var n, e, V, av j
	_, _, _, _ = ab, ao, ar, at
	W = m.G0
	f = W - 16
	m.G0 = f
	if l0&262144 == 0 {
		goto h
	}
	n = l0 | 47
i:
	if n&134217728 == 0 {
		goto j
	}
	e = n | 1172307968
k:
	if e&98566144 == 0 {
		goto b
	}
	V = 92274688
	if e&V != V {
		goto l
	}
	if e&6291456 != 0 {
		goto b
	}
l:
	if l1 == 0 {
		goto m
	}
	g = 3135
	G = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	o = G
	h = -40
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[7]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[8]))), 0, 4)))
	if g < q {
		goto d
	}
	if H+q <= g {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	K = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(g-q)<<(uint(K)%32)+o<<(uint(K)%32))), 0, 4)))
	N = aa
o:
	ab = Fn24115(m, l1, g, G, 1, N, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return e
h:
	n = l0
	goto i
j:
	e = n
	goto k
m:
	b = Fn9626(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = 0
	O = Fn64572(m, ae, 65536, r, r)
	a = m.M
	if O == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 2
p:
	af = *I(p.Add(a, u(b)))
	s = 0
	P = Fn64572(m, af, 2, s, s)
	a = m.M
	if P == s {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10915
q:
	c = 0
r:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 1))))
	if Q == 47 {
		goto e
	}
	if Q == 92 {
		goto e
	}
	c = c + -1
	goto r
s:
	N = 433701
	goto o
d:
	L = h + 4
	if L != 0 {
		o = H + o
		h = L
		goto n
	}
	goto s
a:
	return 0
e:
	t = 0
	if c != -6 {
		d = t
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 1))))
	if ag != 112 {
		d = t
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 1))))
	if ah != 108 {
		d = t
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 1))))
	if ai == 95 {
		goto t
	}
	R = 0
u:
	d = R
c:
	if d == 0 {
		goto f
	}
	aj = *I(p.Add(a, u(b)))
	w = 0
	x = Fn64572(m, aj, 512, w, w)
	a = m.M
	if x == w {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = d
	ak = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = ak
f:
	al = *I(p.Add(a, u(b)))
	y = 0
	S = Fn64572(m, al, 128, y, y)
	a = m.M
	if S == y {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 4670
v:
	l = 28
w:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[13]))), 0, 1))))
	if T == 47 {
		goto g
	}
	if T == 92 {
		goto g
	}
	z = -1
	U = l + z
	if U != z {
		l = U
		goto w
	}
	A = z
x:
	am = *I(p.Add(a, u(b)))
	C = 0
	D = Fn64572(m, am, 64, C, C)
	a = m.M
	if D == C {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 27 - A
	*I(p.Add(a, u(D))) = A + 506343
y:
	an = *I(p.Add(a, u(b)))
	E = 0
	F = Fn64572(m, an, 256, E, E)
	a = m.M
	if F == E {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 30
	*I(p.Add(a, u(F))) = 428066
z:
	ao = Fn9627(m, b, 10915, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto A
	}
	at = Fn9629(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	R = 305676
	goto u
A:
	aq = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ar = Fn9629(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
g:
	A = l
	goto x
}
func Fn28186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, S, T, c, U, o, q, V, W, X, z, d, A, C, Y i
	var e, Z, r, s, aa, ab, ac, D, f, E, F, ad, g, ae, t, w i
	var af, ag, ah, G, k, K, L, ai, l, aj, x, y, ak, al, am, N i
	var n, O, P, an i
	var ao, ap j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = Q
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 53, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 53, 2))) = h(R)
	ao = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(l0))+40)) = ao
	S = i(*B(p.Add(a, v(u(l1))+52)))
	*B(p.Add(a, v(u(l0))+52)) = b(S)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))) = b(T)
	c = *I(p.Add(a, v(u(l1))+4))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	o = *I(p.Add(a, v(u(l2))+4))
	q = c&-8 + 8
	if u(U-o) < u(q) {
		goto f
	}
	*I(p.Add(a, v(u(l2))+4)) = o + q
	z = c
	d = o
g:
	*I(p.Add(a, u(l0))) = d
	A = z + 1
	if A == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), A)
h:
	C = *I(p.Add(a, v(u(l1))+4))
	if C == 0 {
		goto b
	}
	Y = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, d, Y, C)
b:
	e = *I(p.Add(a, v(u(l1))+12))
	if e == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	r = *I(p.Add(a, v(u(l2))+4))
	s = e&-8 + 8
	if u(Z-r) < u(s) {
		goto j
	}
	*I(p.Add(a, v(u(l2))+4)) = r + s
	D = e
	f = r
k:
	*I(p.Add(a, v(u(l0))+8)) = f
	E = D + 1
	if E == 0 {
		goto l
	}
	base.MemoryFill(m, f, i(0), E)
l:
	F = *I(p.Add(a, v(u(l1))+12))
	if F == 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(l1))+8))
	base.MemoryCopy(m, f, ad, F)
c:
	g = *I(p.Add(a, v(u(l1))+28))
	if g == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+28)) = g
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	t = *I(p.Add(a, v(u(l2))+4))
	w = g&-8 + 8
	if u(ae-t) < u(w) {
		goto m
	}
	*I(p.Add(a, v(u(l2))+4)) = t + w
	G = g
	k = t
n:
	*I(p.Add(a, v(u(l0))+24)) = k
	K = G + 1
	if K == 0 {
		goto o
	}
	base.MemoryFill(m, k, i(0), K)
o:
	L = *I(p.Add(a, v(u(l1))+28))
	if L == 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(l1))+24))
	base.MemoryCopy(m, k, ai, L)
d:
	l = *I(p.Add(a, v(u(l1))+20))
	if l == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+20)) = l
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	x = *I(p.Add(a, v(u(l2))+4))
	y = l&-8 + 8
	if u(aj-x) < u(y) {
		goto p
	}
	*I(p.Add(a, v(u(l2))+4)) = x + y
	N = l
	n = x
q:
	*I(p.Add(a, v(u(l0))+16)) = n
	O = N + 1
	if O == 0 {
		goto r
	}
	base.MemoryFill(m, n, i(0), O)
r:
	P = *I(p.Add(a, v(u(l1))+20))
	if P == 0 {
		goto e
	}
	an = *I(p.Add(a, v(u(l1))+16))
	base.MemoryCopy(m, n, an, P)
e:
	return
f:
	V = Fn52150(m, l2, q)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *I(p.Add(a, v(u(l0))+4))
		z = X
		d = V
		goto g
	}
a:
	return
i:
	ap = *J(p.Add(a, base.MemoryEA(m, 0, 10830296, 8)))
	*J(p.Add(a, v(u(l0))+8)) = ap
	goto c
j:
	aa = Fn52150(m, l2, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+12))
	D = ac
	f = aa
	goto k
m:
	af = Fn52150(m, l2, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+28))
	G = ah
	k = af
	goto n
p:
	ak = Fn52150(m, l2, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+20))
	N = am
	n = ak
	goto q
}
func Fn31536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, ae, af, k, l, aL, C, aM, aN, K, aO, aP, L, aQ, aR i
	var ag, aS, aT, ah, aU, aV, aW, aX, aY, aZ, a0, a1, Y, a2, a3, ai i
	var a4, n, d, o, a5, D, a6, a7, N, a8, a9, O, ba, bb, aj, bc i
	var bd, ak, be, bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, al, bo, q i
	var am, r, e, bp, E, bq, br, P, bs, bt, Q, bu, bv, an, bw, bx i
	var ao, by, bz, bA, bB, bC, bD, bE, bF, aa, bG, bH, ap, bI, s, R i
	var aq, t, f, bJ, F, bK, bL, S, bM, bN, T, bO, bP, ar, bQ, bR i
	var as, bS, bT, bU, bV, bW, bX, bY, bZ, ab, b0, b1, at, b2, w, au i
	var av, aw, B, c, ax, ay, az, aA, aB, x, g, b3, G, b4, b5, U i
	var b6, b7, V, b8, b9, aC, ca, cb, aD, cc, cd, ce, cf, cg, ch, ci i
	var cj, ac, ck, cl, aE, cm, y, aF, z, h, cn, H, co, cp, W, cq i
	var cr, X, cs, ct, aG, cu, cv, aH, cw, cx, cy, cz, cA, cB, cC, cD i
	var ad, cE, cF, aI, cG, A, aJ i
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS j
	aK = m.G0
	b = aK - 160
	m.G0 = b
	aJ = 24
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8))) = cH
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = cI
	ae = l0 + aJ
	af = b + 32
	base.MemoryCopy(m, af, ae, i(52))
	k = b + 8
	l = l1 + -80
	aL = m.G0
	C = aL - 16
	m.G0 = C
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	K = Fn29558(m, aM, aN, k)
	a = m.M
	aO = *I(p.Add(a, u(l2)))
	aP = *I(p.Add(a, v(u(l2))+4))
	L = Fn29558(m, aO, aP, l)
	a = m.M
	if K|L != 0 {
		goto n
	}
	aQ = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, v(u(l2))+4))
	ag = Fn29555(m, aQ, aR, k)
	a = m.M
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, v(u(l2))+4))
	ah = Fn29555(m, aS, aT, l)
	a = m.M
	if ag == ah {
		goto o
	}
	n = base.B2i32(ag < ah)
a:
	m.G0 = C + 16
	if n != 0 {
		goto p
	}
	d = l0 + 80
q:
	if u(l1) <= u(d) {
		R = d
		goto g
	}
	o = b + 8
	a5 = m.G0
	D = a5 - 16
	m.G0 = D
	a6 = *I(p.Add(a, u(l2)))
	a7 = *I(p.Add(a, v(u(l2))+4))
	N = Fn29558(m, a6, a7, o)
	a = m.M
	a8 = *I(p.Add(a, u(l2)))
	a9 = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, a8, a9, d)
	a = m.M
	if N|O != 0 {
		goto r
	}
	ba = *I(p.Add(a, u(l2)))
	bb = *I(p.Add(a, v(u(l2))+4))
	aj = Fn29555(m, ba, bb, o)
	a = m.M
	bc = *I(p.Add(a, u(l2)))
	bd = *I(p.Add(a, v(u(l2))+4))
	ak = Fn29555(m, bc, bd, d)
	a = m.M
	if aj == ak {
		goto s
	}
	q = base.B2i32(aj < ak)
b:
	m.G0 = D + 16
	if q == 0 {
		d = d + 80
		goto q
	}
	R = d
g:
	if u(l1) <= u(R) {
		au = l1
		goto t
	}
	aq = l1
u:
	t = b + 8
	f = aq + -80
	bJ = m.G0
	F = bJ - 16
	m.G0 = F
	bK = *I(p.Add(a, u(l2)))
	bL = *I(p.Add(a, v(u(l2))+4))
	S = Fn29558(m, bK, bL, t)
	a = m.M
	bM = *I(p.Add(a, u(l2)))
	bN = *I(p.Add(a, v(u(l2))+4))
	T = Fn29558(m, bM, bN, f)
	a = m.M
	if S|T != 0 {
		goto v
	}
	bO = *I(p.Add(a, u(l2)))
	bP = *I(p.Add(a, v(u(l2))+4))
	ar = Fn29555(m, bO, bP, t)
	a = m.M
	bQ = *I(p.Add(a, u(l2)))
	bR = *I(p.Add(a, v(u(l2))+4))
	as = Fn29555(m, bQ, bR, f)
	a = m.M
	if ar == as {
		goto w
	}
	w = base.B2i32(ar < as)
c:
	m.G0 = F + 16
	if w != 0 {
		aq = f
		goto u
	}
	au = f
t:
	av = b + 144
	aw = b + 152
	B = au
	c = R
x:
	if u(B) <= u(c) {
		goto y
	}
	ax = c + 16
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = cJ
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = cK
	ay = c + 24
	base.MemoryCopy(m, b+88, ay, i(52))
	az = B + 16
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(ax))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = cM
	aA = B + 24
	base.MemoryCopy(m, ay, aA, i(52))
	cN = *J(p.Add(a, u(aw)))
	*J(p.Add(a, u(az))) = cN
	cO = *J(p.Add(a, u(av)))
	*J(p.Add(a, v(u(B))+8)) = cO
	base.MemoryCopy(m, aA, b+88, i(52))
	aB = c
z:
	x = b + 8
	g = aB + 80
	b3 = m.G0
	G = b3 - 16
	m.G0 = G
	b4 = *I(p.Add(a, u(l2)))
	b5 = *I(p.Add(a, v(u(l2))+4))
	U = Fn29558(m, b4, b5, x)
	a = m.M
	b6 = *I(p.Add(a, u(l2)))
	b7 = *I(p.Add(a, v(u(l2))+4))
	V = Fn29558(m, b6, b7, g)
	a = m.M
	if U|V != 0 {
		goto A
	}
	b8 = *I(p.Add(a, u(l2)))
	b9 = *I(p.Add(a, v(u(l2))+4))
	aC = Fn29555(m, b8, b9, x)
	a = m.M
	ca = *I(p.Add(a, u(l2)))
	cb = *I(p.Add(a, v(u(l2))+4))
	aD = Fn29555(m, ca, cb, g)
	a = m.M
	if aC == aD {
		goto B
	}
	y = base.B2i32(aC < aD)
d:
	m.G0 = G + 16
	if y == 0 {
		aB = g
		goto z
	}
	aF = B
C:
	z = b + 8
	h = aF + -80
	cn = m.G0
	H = cn - 16
	m.G0 = H
	co = *I(p.Add(a, u(l2)))
	cp = *I(p.Add(a, v(u(l2))+4))
	W = Fn29558(m, co, cp, z)
	a = m.M
	cq = *I(p.Add(a, u(l2)))
	cr = *I(p.Add(a, v(u(l2))+4))
	X = Fn29558(m, cq, cr, h)
	a = m.M
	if W|X != 0 {
		goto D
	}
	cs = *I(p.Add(a, u(l2)))
	ct = *I(p.Add(a, v(u(l2))+4))
	aG = Fn29555(m, cs, ct, z)
	a = m.M
	cu = *I(p.Add(a, u(l2)))
	cv = *I(p.Add(a, v(u(l2))+4))
	aH = Fn29555(m, cu, cv, h)
	a = m.M
	if aG == aH {
		goto E
	}
	A = base.B2i32(aG < aH)
e:
	m.G0 = H + 16
	if A != 0 {
		aF = h
		goto C
	}
	B = h
	c = g
	goto x
p:
	am = l0
F:
	r = b + 8
	e = am + 80
	bp = m.G0
	E = bp - 16
	m.G0 = E
	bq = *I(p.Add(a, u(l2)))
	br = *I(p.Add(a, v(u(l2))+4))
	P = Fn29558(m, bq, br, r)
	a = m.M
	bs = *I(p.Add(a, u(l2)))
	bt = *I(p.Add(a, v(u(l2))+4))
	Q = Fn29558(m, bs, bt, e)
	a = m.M
	if P|Q != 0 {
		goto G
	}
	bu = *I(p.Add(a, u(l2)))
	bv = *I(p.Add(a, v(u(l2))+4))
	an = Fn29555(m, bu, bv, r)
	a = m.M
	bw = *I(p.Add(a, u(l2)))
	bx = *I(p.Add(a, v(u(l2))+4))
	ao = Fn29555(m, bw, bx, e)
	a = m.M
	if an == ao {
		goto H
	}
	s = base.B2i32(an < ao)
f:
	m.G0 = E + 16
	if s == 0 {
		am = e
		goto F
	}
	R = e
	goto g
n:
	if K != 0 {
		goto h
	}
	aV = *I(p.Add(a, u(l2)))
	aW = *I(p.Add(a, v(u(l2))+4))
	aX = Fn29555(m, aV, aW, k)
	a = m.M
	if aX != -1 {
		goto h
	}
	n = 1
	goto a
o:
	aU = Fn31539(m, C+15, k, l)
	a = m.M
	n = aU
	goto a
h:
	if L != 0 {
		goto I
	}
	aY = *I(p.Add(a, u(l2)))
	aZ = *I(p.Add(a, v(u(l2))+4))
	a0 = Fn29555(m, aY, aZ, l)
	a = m.M
	if a0 == -1 {
		n = 0
		goto a
	}
I:
	if K != L {
		n = base.B2i32(K < L)
		goto a
	}
	a1 = *I(p.Add(a, v(u(l2))+4))
	Y = Fn29558(m, a1, k, l)
	a = m.M
	if Y == 0 {
		a2 = Fn31539(m, C+15, k, l)
		a = m.M
		n = a2
		goto a
	}
	a3 = *I(p.Add(a, v(u(l2))+4))
	ai = Fn29558(m, a3, l, k)
	a = m.M
	if Y != 0-ai {
		a4 = Fn31539(m, C+15, k, l)
		a = m.M
		n = a4
		goto a
	}
	n = base.B2i32(ai < Y)
	goto a
r:
	if N != 0 {
		goto i
	}
	bf = *I(p.Add(a, u(l2)))
	bg = *I(p.Add(a, v(u(l2))+4))
	bh = Fn29555(m, bf, bg, o)
	a = m.M
	if bh != -1 {
		goto i
	}
	q = 1
	goto b
s:
	be = Fn31539(m, D+15, o, d)
	a = m.M
	q = be
	goto b
i:
	if O != 0 {
		goto J
	}
	bi = *I(p.Add(a, u(l2)))
	bj = *I(p.Add(a, v(u(l2))+4))
	bk = Fn29555(m, bi, bj, d)
	a = m.M
	if bk == -1 {
		q = 0
		goto b
	}
J:
	if N != O {
		q = base.B2i32(N < O)
		goto b
	}
	bl = *I(p.Add(a, v(u(l2))+4))
	Z = Fn29558(m, bl, o, d)
	a = m.M
	if Z == 0 {
		bm = Fn31539(m, D+15, o, d)
		a = m.M
		q = bm
		goto b
	}
	bn = *I(p.Add(a, v(u(l2))+4))
	al = Fn29558(m, bn, d, o)
	a = m.M
	if Z != 0-al {
		bo = Fn31539(m, D+15, o, d)
		a = m.M
		q = bo
		goto b
	}
	q = base.B2i32(al < Z)
	goto b
G:
	if P != 0 {
		goto j
	}
	bz = *I(p.Add(a, u(l2)))
	bA = *I(p.Add(a, v(u(l2))+4))
	bB = Fn29555(m, bz, bA, r)
	a = m.M
	if bB != -1 {
		goto j
	}
	s = 1
	goto f
H:
	by = Fn31539(m, E+15, r, e)
	a = m.M
	s = by
	goto f
j:
	if Q != 0 {
		goto K
	}
	bC = *I(p.Add(a, u(l2)))
	bD = *I(p.Add(a, v(u(l2))+4))
	bE = Fn29555(m, bC, bD, e)
	a = m.M
	if bE == -1 {
		s = 0
		goto f
	}
K:
	if P != Q {
		s = base.B2i32(P < Q)
		goto f
	}
	bF = *I(p.Add(a, v(u(l2))+4))
	aa = Fn29558(m, bF, r, e)
	a = m.M
	if aa == 0 {
		bG = Fn31539(m, E+15, r, e)
		a = m.M
		s = bG
		goto f
	}
	bH = *I(p.Add(a, v(u(l2))+4))
	ap = Fn29558(m, bH, e, r)
	a = m.M
	if aa != 0-ap {
		bI = Fn31539(m, E+15, r, e)
		a = m.M
		s = bI
		goto f
	}
	s = base.B2i32(ap < aa)
	goto f
v:
	if S != 0 {
		goto k
	}
	bT = *I(p.Add(a, u(l2)))
	bU = *I(p.Add(a, v(u(l2))+4))
	bV = Fn29555(m, bT, bU, t)
	a = m.M
	if bV != -1 {
		goto k
	}
	w = 1
	goto c
w:
	bS = Fn31539(m, F+15, t, f)
	a = m.M
	w = bS
	goto c
k:
	if T != 0 {
		goto L
	}
	bW = *I(p.Add(a, u(l2)))
	bX = *I(p.Add(a, v(u(l2))+4))
	bY = Fn29555(m, bW, bX, f)
	a = m.M
	if bY == -1 {
		w = 0
		goto c
	}
L:
	if S != T {
		w = base.B2i32(S < T)
		goto c
	}
	bZ = *I(p.Add(a, v(u(l2))+4))
	ab = Fn29558(m, bZ, t, f)
	a = m.M
	if ab == 0 {
		b0 = Fn31539(m, F+15, t, f)
		a = m.M
		w = b0
		goto c
	}
	b1 = *I(p.Add(a, v(u(l2))+4))
	at = Fn29558(m, b1, f, t)
	a = m.M
	if ab != 0-at {
		b2 = Fn31539(m, F+15, t, f)
		a = m.M
		w = b2
		goto c
	}
	w = base.B2i32(at < ab)
	goto c
y:
	if l0 == c+-80 {
		goto M
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = cQ
	base.MemoryCopy(m, ae, c+-56, i(52))
M:
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8))) = cR
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8))) = cS
	base.MemoryCopy(m, c+-56, af, i(52))
	m.G0 = b + 160
	return c
A:
	if U != 0 {
		goto l
	}
	cd = *I(p.Add(a, u(l2)))
	ce = *I(p.Add(a, v(u(l2))+4))
	cf = Fn29555(m, cd, ce, x)
	a = m.M
	if cf != -1 {
		goto l
	}
	y = 1
	goto d
B:
	cc = Fn31539(m, G+15, x, g)
	a = m.M
	y = cc
	goto d
l:
	if V != 0 {
		goto N
	}
	cg = *I(p.Add(a, u(l2)))
	ch = *I(p.Add(a, v(u(l2))+4))
	ci = Fn29555(m, cg, ch, g)
	a = m.M
	if ci == -1 {
		y = 0
		goto d
	}
N:
	if U != V {
		y = base.B2i32(U < V)
		goto d
	}
	cj = *I(p.Add(a, v(u(l2))+4))
	ac = Fn29558(m, cj, x, g)
	a = m.M
	if ac == 0 {
		ck = Fn31539(m, G+15, x, g)
		a = m.M
		y = ck
		goto d
	}
	cl = *I(p.Add(a, v(u(l2))+4))
	aE = Fn29558(m, cl, g, x)
	a = m.M
	if ac != 0-aE {
		cm = Fn31539(m, G+15, x, g)
		a = m.M
		y = cm
		goto d
	}
	y = base.B2i32(aE < ac)
	goto d
D:
	if W != 0 {
		goto m
	}
	cx = *I(p.Add(a, u(l2)))
	cy = *I(p.Add(a, v(u(l2))+4))
	cz = Fn29555(m, cx, cy, z)
	a = m.M
	if cz != -1 {
		goto m
	}
	A = 1
	goto e
E:
	cw = Fn31539(m, H+15, z, h)
	a = m.M
	A = cw
	goto e
m:
	if X != 0 {
		goto O
	}
	cA = *I(p.Add(a, u(l2)))
	cB = *I(p.Add(a, v(u(l2))+4))
	cC = Fn29555(m, cA, cB, h)
	a = m.M
	if cC == -1 {
		A = 0
		goto e
	}
O:
	if W != X {
		A = base.B2i32(W < X)
		goto e
	}
	cD = *I(p.Add(a, v(u(l2))+4))
	ad = Fn29558(m, cD, z, h)
	a = m.M
	if ad == 0 {
		cE = Fn31539(m, H+15, z, h)
		a = m.M
		A = cE
		goto e
	}
	cF = *I(p.Add(a, v(u(l2))+4))
	aI = Fn29558(m, cF, h, z)
	a = m.M
	if ad != 0-aI {
		cG = Fn31539(m, H+15, z, h)
		a = m.M
		A = cG
		goto e
	}
	A = base.B2i32(aI < ad)
	goto e
}
func Fn31537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, c, ab, ac, ad, V, e, l, aF, A, aG, aH, G, aI, aJ, H i
	var aK, aL, ae, aM, aN, af, aO, aP, aQ, aR, aS, aT, aU, aV, W, aW i
	var aX, ag, aY, n, ah, f, o, aZ, C, a0, a1, K, a2, a3, L, a4 i
	var a5, ai, a6, a7, aj, a8, a9, ba, bb, bc, bd, be, bf, X, bg, bh i
	var ak, bi, q, N, g, r, bj, D, bk, bl, O, bm, bn, P, bo, bp i
	var al, bq, br, am, bs, bt, bu, bv, bw, bx, by, bz, Y, bA, bB, an i
	var bC, s, Q, ao, ap, d, z, aq, ar, as, at, au, h, t, bD, E i
	var bE, bF, R, bG, bH, S, bI, bJ, av, bK, bL, aw, bM, bN, bO, bP i
	var bQ, bR, bS, bT, Z, bU, bV, ax, bW, w, ay, k, x, bX, F, bY i
	var bZ, T, b0, b1, U, b2, b3, az, b4, b5, aA, b6, b7, b8, b9, ca i
	var cb, cc, cd, aa, ce, cf, aB, cg, y, aC, aD i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs j
	aE = m.G0
	c = aE - 160
	m.G0 = c
	aD = 24
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aD)), 0, 8))) = ch
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841320
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ci
	ab = l1 + aD
	ac = c + 32
	base.MemoryCopy(m, ac, ab, i(52))
	ad = 0
l:
	V = ad + 80
	e = V + l1
	l = c + 8
	aF = m.G0
	A = aF - 16
	m.G0 = A
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	G = Fn29558(m, aG, aH, e)
	a = m.M
	aI = *I(p.Add(a, u(l3)))
	aJ = *I(p.Add(a, v(u(l3))+4))
	H = Fn29558(m, aI, aJ, l)
	a = m.M
	if G|H != 0 {
		goto m
	}
	aK = *I(p.Add(a, u(l3)))
	aL = *I(p.Add(a, v(u(l3))+4))
	ae = Fn29555(m, aK, aL, e)
	a = m.M
	aM = *I(p.Add(a, u(l3)))
	aN = *I(p.Add(a, v(u(l3))+4))
	af = Fn29555(m, aM, aN, l)
	a = m.M
	if ae == af {
		goto n
	}
	n = base.B2i32(ae < af)
a:
	m.G0 = A + 16
	if n != 0 {
		ad = V
		goto l
	}
	if V == 80 {
		goto o
	}
	ah = l2
p:
	f = ah + -80
	o = c + 8
	aZ = m.G0
	C = aZ - 16
	m.G0 = C
	a0 = *I(p.Add(a, u(l3)))
	a1 = *I(p.Add(a, v(u(l3))+4))
	K = Fn29558(m, a0, a1, f)
	a = m.M
	a2 = *I(p.Add(a, u(l3)))
	a3 = *I(p.Add(a, v(u(l3))+4))
	L = Fn29558(m, a2, a3, o)
	a = m.M
	if K|L != 0 {
		goto q
	}
	a4 = *I(p.Add(a, u(l3)))
	a5 = *I(p.Add(a, v(u(l3))+4))
	ai = Fn29555(m, a4, a5, f)
	a = m.M
	a6 = *I(p.Add(a, u(l3)))
	a7 = *I(p.Add(a, v(u(l3))+4))
	aj = Fn29555(m, a6, a7, o)
	a = m.M
	if ai == aj {
		goto r
	}
	q = base.B2i32(ai < aj)
b:
	m.G0 = C + 16
	if q == 0 {
		ah = f
		goto p
	}
	Q = f
f:
	ao = c + 144
	ap = c + 152
	d = e
	z = Q
s:
	if u(z) <= u(d) {
		goto t
	}
	aq = d + 16
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = ck
	ar = d + 24
	base.MemoryCopy(m, c+88, ar, i(52))
	as = z + 16
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(aq))) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = cm
	at = z + 24
	base.MemoryCopy(m, ar, at, i(52))
	cn = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(as))) = cn
	co = *J(p.Add(a, u(ao)))
	*J(p.Add(a, v(u(z))+8)) = co
	base.MemoryCopy(m, at, c+88, i(52))
	au = d
u:
	h = au + 80
	t = c + 8
	bD = m.G0
	E = bD - 16
	m.G0 = E
	bE = *I(p.Add(a, u(l3)))
	bF = *I(p.Add(a, v(u(l3))+4))
	R = Fn29558(m, bE, bF, h)
	a = m.M
	bG = *I(p.Add(a, u(l3)))
	bH = *I(p.Add(a, v(u(l3))+4))
	S = Fn29558(m, bG, bH, t)
	a = m.M
	if R|S != 0 {
		goto v
	}
	bI = *I(p.Add(a, u(l3)))
	bJ = *I(p.Add(a, v(u(l3))+4))
	av = Fn29555(m, bI, bJ, h)
	a = m.M
	bK = *I(p.Add(a, u(l3)))
	bL = *I(p.Add(a, v(u(l3))+4))
	aw = Fn29555(m, bK, bL, t)
	a = m.M
	if av == aw {
		goto w
	}
	w = base.B2i32(av < aw)
c:
	m.G0 = E + 16
	if w != 0 {
		au = h
		goto u
	}
	ay = z
x:
	k = ay + -80
	x = c + 8
	bX = m.G0
	F = bX - 16
	m.G0 = F
	bY = *I(p.Add(a, u(l3)))
	bZ = *I(p.Add(a, v(u(l3))+4))
	T = Fn29558(m, bY, bZ, k)
	a = m.M
	b0 = *I(p.Add(a, u(l3)))
	b1 = *I(p.Add(a, v(u(l3))+4))
	U = Fn29558(m, b0, b1, x)
	a = m.M
	if T|U != 0 {
		goto y
	}
	b2 = *I(p.Add(a, u(l3)))
	b3 = *I(p.Add(a, v(u(l3))+4))
	az = Fn29555(m, b2, b3, k)
	a = m.M
	b4 = *I(p.Add(a, u(l3)))
	b5 = *I(p.Add(a, v(u(l3))+4))
	aA = Fn29555(m, b4, b5, x)
	a = m.M
	if az == aA {
		goto z
	}
	y = base.B2i32(az < aA)
d:
	m.G0 = F + 16
	if y == 0 {
		ay = k
		goto x
	}
	d = h
	z = k
	goto s
m:
	if G != 0 {
		goto g
	}
	aP = *I(p.Add(a, u(l3)))
	aQ = *I(p.Add(a, v(u(l3))+4))
	aR = Fn29555(m, aP, aQ, e)
	a = m.M
	if aR != -1 {
		goto g
	}
	n = 1
	goto a
n:
	aO = Fn31539(m, A+15, e, l)
	a = m.M
	n = aO
	goto a
g:
	if H != 0 {
		goto A
	}
	aS = *I(p.Add(a, u(l3)))
	aT = *I(p.Add(a, v(u(l3))+4))
	aU = Fn29555(m, aS, aT, l)
	a = m.M
	if aU == -1 {
		n = 0
		goto a
	}
A:
	if G != H {
		n = base.B2i32(G < H)
		goto a
	}
	aV = *I(p.Add(a, v(u(l3))+4))
	W = Fn29558(m, aV, e, l)
	a = m.M
	if W == 0 {
		aW = Fn31539(m, A+15, e, l)
		a = m.M
		n = aW
		goto a
	}
	aX = *I(p.Add(a, v(u(l3))+4))
	ag = Fn29558(m, aX, l, e)
	a = m.M
	if W != 0-ag {
		aY = Fn31539(m, A+15, e, l)
		a = m.M
		n = aY
		goto a
	}
	n = base.B2i32(ag < W)
	goto a
o:
	N = l2
B:
	if u(N) <= u(e) {
		Q = N
		goto f
	}
	g = N + -80
	r = c + 8
	bj = m.G0
	D = bj - 16
	m.G0 = D
	bk = *I(p.Add(a, u(l3)))
	bl = *I(p.Add(a, v(u(l3))+4))
	O = Fn29558(m, bk, bl, g)
	a = m.M
	bm = *I(p.Add(a, u(l3)))
	bn = *I(p.Add(a, v(u(l3))+4))
	P = Fn29558(m, bm, bn, r)
	a = m.M
	if O|P != 0 {
		goto C
	}
	bo = *I(p.Add(a, u(l3)))
	bp = *I(p.Add(a, v(u(l3))+4))
	al = Fn29555(m, bo, bp, g)
	a = m.M
	bq = *I(p.Add(a, u(l3)))
	br = *I(p.Add(a, v(u(l3))+4))
	am = Fn29555(m, bq, br, r)
	a = m.M
	if al == am {
		goto D
	}
	s = base.B2i32(al < am)
e:
	m.G0 = D + 16
	if s == 0 {
		N = g
		goto B
	}
	Q = g
	goto f
q:
	if K != 0 {
		goto h
	}
	a9 = *I(p.Add(a, u(l3)))
	ba = *I(p.Add(a, v(u(l3))+4))
	bb = Fn29555(m, a9, ba, f)
	a = m.M
	if bb != -1 {
		goto h
	}
	q = 1
	goto b
r:
	a8 = Fn31539(m, C+15, f, o)
	a = m.M
	q = a8
	goto b
h:
	if L != 0 {
		goto E
	}
	bc = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l3))+4))
	be = Fn29555(m, bc, bd, o)
	a = m.M
	if be == -1 {
		q = 0
		goto b
	}
E:
	if K != L {
		q = base.B2i32(K < L)
		goto b
	}
	bf = *I(p.Add(a, v(u(l3))+4))
	X = Fn29558(m, bf, f, o)
	a = m.M
	if X == 0 {
		bg = Fn31539(m, C+15, f, o)
		a = m.M
		q = bg
		goto b
	}
	bh = *I(p.Add(a, v(u(l3))+4))
	ak = Fn29558(m, bh, o, f)
	a = m.M
	if X != 0-ak {
		bi = Fn31539(m, C+15, f, o)
		a = m.M
		q = bi
		goto b
	}
	q = base.B2i32(ak < X)
	goto b
C:
	if O != 0 {
		goto i
	}
	bt = *I(p.Add(a, u(l3)))
	bu = *I(p.Add(a, v(u(l3))+4))
	bv = Fn29555(m, bt, bu, g)
	a = m.M
	if bv != -1 {
		goto i
	}
	s = 1
	goto e
D:
	bs = Fn31539(m, D+15, g, r)
	a = m.M
	s = bs
	goto e
i:
	if P != 0 {
		goto F
	}
	bw = *I(p.Add(a, u(l3)))
	bx = *I(p.Add(a, v(u(l3))+4))
	by = Fn29555(m, bw, bx, r)
	a = m.M
	if by == -1 {
		s = 0
		goto e
	}
F:
	if O != P {
		s = base.B2i32(O < P)
		goto e
	}
	bz = *I(p.Add(a, v(u(l3))+4))
	Y = Fn29558(m, bz, g, r)
	a = m.M
	if Y == 0 {
		bA = Fn31539(m, D+15, g, r)
		a = m.M
		s = bA
		goto e
	}
	bB = *I(p.Add(a, v(u(l3))+4))
	an = Fn29558(m, bB, r, g)
	a = m.M
	if Y != 0-an {
		bC = Fn31539(m, D+15, g, r)
		a = m.M
		s = bC
		goto e
	}
	s = base.B2i32(an < Y)
	goto e
t:
	aC = d + -80
	if l1 == aC {
		goto G
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = cq
	base.MemoryCopy(m, ab, d+-56, i(52))
G:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8))) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8))) = cs
	base.MemoryCopy(m, d+-56, ac, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(Q) <= u(e)))
	*I(p.Add(a, u(l0))) = aC
	m.G0 = c + 160
	return
v:
	if R != 0 {
		goto j
	}
	bN = *I(p.Add(a, u(l3)))
	bO = *I(p.Add(a, v(u(l3))+4))
	bP = Fn29555(m, bN, bO, h)
	a = m.M
	if bP != -1 {
		goto j
	}
	w = 1
	goto c
w:
	bM = Fn31539(m, E+15, h, t)
	a = m.M
	w = bM
	goto c
j:
	if S != 0 {
		goto H
	}
	bQ = *I(p.Add(a, u(l3)))
	bR = *I(p.Add(a, v(u(l3))+4))
	bS = Fn29555(m, bQ, bR, t)
	a = m.M
	if bS == -1 {
		w = 0
		goto c
	}
H:
	if R != S {
		w = base.B2i32(R < S)
		goto c
	}
	bT = *I(p.Add(a, v(u(l3))+4))
	Z = Fn29558(m, bT, h, t)
	a = m.M
	if Z == 0 {
		bU = Fn31539(m, E+15, h, t)
		a = m.M
		w = bU
		goto c
	}
	bV = *I(p.Add(a, v(u(l3))+4))
	ax = Fn29558(m, bV, t, h)
	a = m.M
	if Z != 0-ax {
		bW = Fn31539(m, E+15, h, t)
		a = m.M
		w = bW
		goto c
	}
	w = base.B2i32(ax < Z)
	goto c
y:
	if T != 0 {
		goto k
	}
	b7 = *I(p.Add(a, u(l3)))
	b8 = *I(p.Add(a, v(u(l3))+4))
	b9 = Fn29555(m, b7, b8, k)
	a = m.M
	if b9 != -1 {
		goto k
	}
	y = 1
	goto d
z:
	b6 = Fn31539(m, F+15, k, x)
	a = m.M
	y = b6
	goto d
k:
	if U != 0 {
		goto I
	}
	ca = *I(p.Add(a, u(l3)))
	cb = *I(p.Add(a, v(u(l3))+4))
	cc = Fn29555(m, ca, cb, x)
	a = m.M
	if cc == -1 {
		y = 0
		goto d
	}
I:
	if T != U {
		y = base.B2i32(T < U)
		goto d
	}
	cd = *I(p.Add(a, v(u(l3))+4))
	aa = Fn29558(m, cd, k, x)
	a = m.M
	if aa == 0 {
		ce = Fn31539(m, F+15, k, x)
		a = m.M
		y = ce
		goto d
	}
	cf = *I(p.Add(a, v(u(l3))+4))
	aB = Fn29558(m, cf, x, k)
	a = m.M
	if aa != 0-aB {
		cg = Fn31539(m, F+15, k, x)
		a = m.M
		y = cg
		goto d
	}
	y = base.B2i32(aB < aa)
	goto d
}
func Fn33476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, n, o, F, G, e, H, K, q, g, L, N, f, r, h i
	var O, P, s, t, w, d, c, x, y, z, A, B, k, Q, R, C i
	var l, S, T, D i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af j
	E = m.G0
	b = E - 160
	m.G0 = b
	D = 24
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = V
	n = l0 + D
	o = b + 32
	base.MemoryCopy(m, o, n, i(52))
	F = Fn33469(m, l2, b+8, l1+-80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	e = l0 + 80
d:
	if u(l1) <= u(e) {
		f = e
		goto b
	}
	H = Fn33469(m, l2, b+8, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		e = e + 80
		goto d
	}
	f = e
b:
	if u(l1) <= u(f) {
		s = l1
		goto e
	}
	r = l1
f:
	h = r + -80
	O = Fn33469(m, l2, b+8, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		r = h
		goto f
	}
	s = h
e:
	t = b + 144
	w = b + 152
	d = s
	c = f
g:
	if u(d) <= u(c) {
		goto h
	}
	x = c + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = X
	y = c + 24
	base.MemoryCopy(m, b+88, y, i(52))
	z = d + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(x))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = Z
	A = d + 24
	base.MemoryCopy(m, y, A, i(52))
	aa = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(z))) = aa
	ab = *J(p.Add(a, u(t)))
	*J(p.Add(a, v(u(d))+8)) = ab
	base.MemoryCopy(m, A, b+88, i(52))
	B = c
i:
	k = B + 80
	Q = Fn33469(m, l2, b+8, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		B = k
		goto i
	}
	C = d
j:
	l = C + -80
	S = Fn33469(m, l2, b+8, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		C = l
		goto j
	}
	d = l
	c = k
	goto g
c:
	q = l0
k:
	g = q + 80
	L = Fn33469(m, l2, b+8, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		q = g
		goto k
	}
	f = g
	goto b
a:
	return 0
h:
	if l0 == c+-80 {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ad
	base.MemoryCopy(m, n, c+-56, i(52))
l:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8))) = af
	base.MemoryCopy(m, c+-56, o, i(52))
	m.G0 = b + 160
	return c
}
func Fn33477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, r, s, t, k, f, L, N, w, l, O, P, g, n, Q i
	var R, h, x, y, d, e, z, A, C, D, E, o, S, T, F, q i
	var U, V, G, H i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah j
	K = m.G0
	c = K - 160
	m.G0 = c
	H = 24
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841392
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = X
	r = l1 + H
	s = c + 32
	base.MemoryCopy(m, s, r, i(52))
	t = 0
c:
	k = t + 80
	f = k + l1
	L = Fn33469(m, l3, f, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		t = k
		goto c
	}
	if k == 80 {
		goto d
	}
	w = l2
e:
	l = w + -80
	O = Fn33469(m, l3, l, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		w = l
		goto e
	}
	h = l
b:
	x = c + 144
	y = c + 152
	d = f
	e = h
f:
	if u(e) <= u(d) {
		goto g
	}
	z = d + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = Z
	A = d + 24
	base.MemoryCopy(m, c+88, A, i(52))
	C = e + 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(z))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = ab
	D = e + 24
	base.MemoryCopy(m, A, D, i(52))
	ac = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(C))) = ac
	ad = *J(p.Add(a, u(x)))
	*J(p.Add(a, v(u(e))+8)) = ad
	base.MemoryCopy(m, D, c+88, i(52))
	E = d
h:
	o = E + 80
	S = Fn33469(m, l3, o, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		E = o
		goto h
	}
	F = e
i:
	q = F + -80
	U = Fn33469(m, l3, q, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		F = q
		goto i
	}
	d = o
	e = q
	goto f
a:
	return
d:
	g = l2
j:
	if u(g) <= u(f) {
		h = g
		goto b
	}
	n = g + -80
	Q = Fn33469(m, l3, n, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		g = n
		goto j
	}
	h = n
	goto b
g:
	G = d + -80
	if l1 == G {
		goto k
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = af
	base.MemoryCopy(m, r, d+-56, i(52))
k:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8))) = ah
	base.MemoryCopy(m, d+-56, s, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(f)))
	*I(p.Add(a, u(l0))) = G
	m.G0 = c + 160
	return
}
func Fn36253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, ae, af, k, l, aL, C, aM, aN, K, aO, aP, L, aQ, aR i
	var ag, aS, aT, ah, aU, aV, aW, aX, aY, aZ, a0, a1, Y, a2, a3, ai i
	var a4, n, d, o, a5, D, a6, a7, N, a8, a9, O, ba, bb, aj, bc i
	var bd, ak, be, bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, al, bo, q i
	var am, r, e, bp, E, bq, br, P, bs, bt, Q, bu, bv, an, bw, bx i
	var ao, by, bz, bA, bB, bC, bD, bE, bF, aa, bG, bH, ap, bI, s, R i
	var aq, t, f, bJ, F, bK, bL, S, bM, bN, T, bO, bP, ar, bQ, bR i
	var as, bS, bT, bU, bV, bW, bX, bY, bZ, ab, b0, b1, at, b2, w, au i
	var av, aw, B, c, ax, ay, az, aA, aB, x, g, b3, G, b4, b5, U i
	var b6, b7, V, b8, b9, aC, ca, cb, aD, cc, cd, ce, cf, cg, ch, ci i
	var cj, ac, ck, cl, aE, cm, y, aF, z, h, cn, H, co, cp, W, cq i
	var cr, X, cs, ct, aG, cu, cv, aH, cw, cx, cy, cz, cA, cB, cC, cD i
	var ad, cE, cF, aI, cG, A, aJ i
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS j
	aK = m.G0
	b = aK - 160
	m.G0 = b
	aJ = 24
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8))) = cH
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = cI
	ae = l0 + aJ
	af = b + 32
	base.MemoryCopy(m, af, ae, i(52))
	k = b + 8
	l = l1 + -80
	aL = m.G0
	C = aL - 16
	m.G0 = C
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	K = Fn29558(m, aM, aN, k)
	a = m.M
	aO = *I(p.Add(a, u(l2)))
	aP = *I(p.Add(a, v(u(l2))+4))
	L = Fn29558(m, aO, aP, l)
	a = m.M
	if K|L != 0 {
		goto n
	}
	aQ = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, v(u(l2))+4))
	ag = Fn29555(m, aQ, aR, k)
	a = m.M
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, v(u(l2))+4))
	ah = Fn29555(m, aS, aT, l)
	a = m.M
	if ag == ah {
		goto o
	}
	n = base.B2i32(ag < ah)
a:
	m.G0 = C + 16
	if n != 0 {
		goto p
	}
	d = l0 + 80
q:
	if u(l1) <= u(d) {
		R = d
		goto g
	}
	o = b + 8
	a5 = m.G0
	D = a5 - 16
	m.G0 = D
	a6 = *I(p.Add(a, u(l2)))
	a7 = *I(p.Add(a, v(u(l2))+4))
	N = Fn29558(m, a6, a7, o)
	a = m.M
	a8 = *I(p.Add(a, u(l2)))
	a9 = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, a8, a9, d)
	a = m.M
	if N|O != 0 {
		goto r
	}
	ba = *I(p.Add(a, u(l2)))
	bb = *I(p.Add(a, v(u(l2))+4))
	aj = Fn29555(m, ba, bb, o)
	a = m.M
	bc = *I(p.Add(a, u(l2)))
	bd = *I(p.Add(a, v(u(l2))+4))
	ak = Fn29555(m, bc, bd, d)
	a = m.M
	if aj == ak {
		goto s
	}
	q = base.B2i32(aj < ak)
b:
	m.G0 = D + 16
	if q == 0 {
		d = d + 80
		goto q
	}
	R = d
g:
	if u(l1) <= u(R) {
		au = l1
		goto t
	}
	aq = l1
u:
	t = b + 8
	f = aq + -80
	bJ = m.G0
	F = bJ - 16
	m.G0 = F
	bK = *I(p.Add(a, u(l2)))
	bL = *I(p.Add(a, v(u(l2))+4))
	S = Fn29558(m, bK, bL, t)
	a = m.M
	bM = *I(p.Add(a, u(l2)))
	bN = *I(p.Add(a, v(u(l2))+4))
	T = Fn29558(m, bM, bN, f)
	a = m.M
	if S|T != 0 {
		goto v
	}
	bO = *I(p.Add(a, u(l2)))
	bP = *I(p.Add(a, v(u(l2))+4))
	ar = Fn29555(m, bO, bP, t)
	a = m.M
	bQ = *I(p.Add(a, u(l2)))
	bR = *I(p.Add(a, v(u(l2))+4))
	as = Fn29555(m, bQ, bR, f)
	a = m.M
	if ar == as {
		goto w
	}
	w = base.B2i32(ar < as)
c:
	m.G0 = F + 16
	if w != 0 {
		aq = f
		goto u
	}
	au = f
t:
	av = b + 144
	aw = b + 152
	B = au
	c = R
x:
	if u(B) <= u(c) {
		goto y
	}
	ax = c + 16
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = cJ
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = cK
	ay = c + 24
	base.MemoryCopy(m, b+88, ay, i(52))
	az = B + 16
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(ax))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = cM
	aA = B + 24
	base.MemoryCopy(m, ay, aA, i(52))
	cN = *J(p.Add(a, u(aw)))
	*J(p.Add(a, u(az))) = cN
	cO = *J(p.Add(a, u(av)))
	*J(p.Add(a, v(u(B))+8)) = cO
	base.MemoryCopy(m, aA, b+88, i(52))
	aB = c
z:
	x = b + 8
	g = aB + 80
	b3 = m.G0
	G = b3 - 16
	m.G0 = G
	b4 = *I(p.Add(a, u(l2)))
	b5 = *I(p.Add(a, v(u(l2))+4))
	U = Fn29558(m, b4, b5, x)
	a = m.M
	b6 = *I(p.Add(a, u(l2)))
	b7 = *I(p.Add(a, v(u(l2))+4))
	V = Fn29558(m, b6, b7, g)
	a = m.M
	if U|V != 0 {
		goto A
	}
	b8 = *I(p.Add(a, u(l2)))
	b9 = *I(p.Add(a, v(u(l2))+4))
	aC = Fn29555(m, b8, b9, x)
	a = m.M
	ca = *I(p.Add(a, u(l2)))
	cb = *I(p.Add(a, v(u(l2))+4))
	aD = Fn29555(m, ca, cb, g)
	a = m.M
	if aC == aD {
		goto B
	}
	y = base.B2i32(aC < aD)
d:
	m.G0 = G + 16
	if y == 0 {
		aB = g
		goto z
	}
	aF = B
C:
	z = b + 8
	h = aF + -80
	cn = m.G0
	H = cn - 16
	m.G0 = H
	co = *I(p.Add(a, u(l2)))
	cp = *I(p.Add(a, v(u(l2))+4))
	W = Fn29558(m, co, cp, z)
	a = m.M
	cq = *I(p.Add(a, u(l2)))
	cr = *I(p.Add(a, v(u(l2))+4))
	X = Fn29558(m, cq, cr, h)
	a = m.M
	if W|X != 0 {
		goto D
	}
	cs = *I(p.Add(a, u(l2)))
	ct = *I(p.Add(a, v(u(l2))+4))
	aG = Fn29555(m, cs, ct, z)
	a = m.M
	cu = *I(p.Add(a, u(l2)))
	cv = *I(p.Add(a, v(u(l2))+4))
	aH = Fn29555(m, cu, cv, h)
	a = m.M
	if aG == aH {
		goto E
	}
	A = base.B2i32(aG < aH)
e:
	m.G0 = H + 16
	if A != 0 {
		aF = h
		goto C
	}
	B = h
	c = g
	goto x
p:
	am = l0
F:
	r = b + 8
	e = am + 80
	bp = m.G0
	E = bp - 16
	m.G0 = E
	bq = *I(p.Add(a, u(l2)))
	br = *I(p.Add(a, v(u(l2))+4))
	P = Fn29558(m, bq, br, r)
	a = m.M
	bs = *I(p.Add(a, u(l2)))
	bt = *I(p.Add(a, v(u(l2))+4))
	Q = Fn29558(m, bs, bt, e)
	a = m.M
	if P|Q != 0 {
		goto G
	}
	bu = *I(p.Add(a, u(l2)))
	bv = *I(p.Add(a, v(u(l2))+4))
	an = Fn29555(m, bu, bv, r)
	a = m.M
	bw = *I(p.Add(a, u(l2)))
	bx = *I(p.Add(a, v(u(l2))+4))
	ao = Fn29555(m, bw, bx, e)
	a = m.M
	if an == ao {
		goto H
	}
	s = base.B2i32(an < ao)
f:
	m.G0 = E + 16
	if s == 0 {
		am = e
		goto F
	}
	R = e
	goto g
n:
	if K != 0 {
		goto h
	}
	aV = *I(p.Add(a, u(l2)))
	aW = *I(p.Add(a, v(u(l2))+4))
	aX = Fn29555(m, aV, aW, k)
	a = m.M
	if aX != -1 {
		goto h
	}
	n = 1
	goto a
o:
	aU = Fn31539(m, C+15, k, l)
	a = m.M
	n = aU
	goto a
h:
	if L != 0 {
		goto I
	}
	aY = *I(p.Add(a, u(l2)))
	aZ = *I(p.Add(a, v(u(l2))+4))
	a0 = Fn29555(m, aY, aZ, l)
	a = m.M
	if a0 == -1 {
		n = 0
		goto a
	}
I:
	if K != L {
		n = base.B2i32(L < K)
		goto a
	}
	a1 = *I(p.Add(a, v(u(l2))+4))
	Y = Fn29558(m, a1, k, l)
	a = m.M
	if Y == 0 {
		a2 = Fn31539(m, C+15, k, l)
		a = m.M
		n = a2
		goto a
	}
	a3 = *I(p.Add(a, v(u(l2))+4))
	ai = Fn29558(m, a3, l, k)
	a = m.M
	if Y != 0-ai {
		a4 = Fn31539(m, C+15, k, l)
		a = m.M
		n = a4
		goto a
	}
	n = base.B2i32(Y < ai)
	goto a
r:
	if N != 0 {
		goto i
	}
	bf = *I(p.Add(a, u(l2)))
	bg = *I(p.Add(a, v(u(l2))+4))
	bh = Fn29555(m, bf, bg, o)
	a = m.M
	if bh != -1 {
		goto i
	}
	q = 1
	goto b
s:
	be = Fn31539(m, D+15, o, d)
	a = m.M
	q = be
	goto b
i:
	if O != 0 {
		goto J
	}
	bi = *I(p.Add(a, u(l2)))
	bj = *I(p.Add(a, v(u(l2))+4))
	bk = Fn29555(m, bi, bj, d)
	a = m.M
	if bk == -1 {
		q = 0
		goto b
	}
J:
	if N != O {
		q = base.B2i32(O < N)
		goto b
	}
	bl = *I(p.Add(a, v(u(l2))+4))
	Z = Fn29558(m, bl, o, d)
	a = m.M
	if Z == 0 {
		bm = Fn31539(m, D+15, o, d)
		a = m.M
		q = bm
		goto b
	}
	bn = *I(p.Add(a, v(u(l2))+4))
	al = Fn29558(m, bn, d, o)
	a = m.M
	if Z != 0-al {
		bo = Fn31539(m, D+15, o, d)
		a = m.M
		q = bo
		goto b
	}
	q = base.B2i32(Z < al)
	goto b
G:
	if P != 0 {
		goto j
	}
	bz = *I(p.Add(a, u(l2)))
	bA = *I(p.Add(a, v(u(l2))+4))
	bB = Fn29555(m, bz, bA, r)
	a = m.M
	if bB != -1 {
		goto j
	}
	s = 1
	goto f
H:
	by = Fn31539(m, E+15, r, e)
	a = m.M
	s = by
	goto f
j:
	if Q != 0 {
		goto K
	}
	bC = *I(p.Add(a, u(l2)))
	bD = *I(p.Add(a, v(u(l2))+4))
	bE = Fn29555(m, bC, bD, e)
	a = m.M
	if bE == -1 {
		s = 0
		goto f
	}
K:
	if P != Q {
		s = base.B2i32(Q < P)
		goto f
	}
	bF = *I(p.Add(a, v(u(l2))+4))
	aa = Fn29558(m, bF, r, e)
	a = m.M
	if aa == 0 {
		bG = Fn31539(m, E+15, r, e)
		a = m.M
		s = bG
		goto f
	}
	bH = *I(p.Add(a, v(u(l2))+4))
	ap = Fn29558(m, bH, e, r)
	a = m.M
	if aa != 0-ap {
		bI = Fn31539(m, E+15, r, e)
		a = m.M
		s = bI
		goto f
	}
	s = base.B2i32(aa < ap)
	goto f
v:
	if S != 0 {
		goto k
	}
	bT = *I(p.Add(a, u(l2)))
	bU = *I(p.Add(a, v(u(l2))+4))
	bV = Fn29555(m, bT, bU, t)
	a = m.M
	if bV != -1 {
		goto k
	}
	w = 1
	goto c
w:
	bS = Fn31539(m, F+15, t, f)
	a = m.M
	w = bS
	goto c
k:
	if T != 0 {
		goto L
	}
	bW = *I(p.Add(a, u(l2)))
	bX = *I(p.Add(a, v(u(l2))+4))
	bY = Fn29555(m, bW, bX, f)
	a = m.M
	if bY == -1 {
		w = 0
		goto c
	}
L:
	if S != T {
		w = base.B2i32(T < S)
		goto c
	}
	bZ = *I(p.Add(a, v(u(l2))+4))
	ab = Fn29558(m, bZ, t, f)
	a = m.M
	if ab == 0 {
		b0 = Fn31539(m, F+15, t, f)
		a = m.M
		w = b0
		goto c
	}
	b1 = *I(p.Add(a, v(u(l2))+4))
	at = Fn29558(m, b1, f, t)
	a = m.M
	if ab != 0-at {
		b2 = Fn31539(m, F+15, t, f)
		a = m.M
		w = b2
		goto c
	}
	w = base.B2i32(ab < at)
	goto c
y:
	if l0 == c+-80 {
		goto M
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = cQ
	base.MemoryCopy(m, ae, c+-56, i(52))
M:
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8))) = cR
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8))) = cS
	base.MemoryCopy(m, c+-56, af, i(52))
	m.G0 = b + 160
	return c
A:
	if U != 0 {
		goto l
	}
	cd = *I(p.Add(a, u(l2)))
	ce = *I(p.Add(a, v(u(l2))+4))
	cf = Fn29555(m, cd, ce, x)
	a = m.M
	if cf != -1 {
		goto l
	}
	y = 1
	goto d
B:
	cc = Fn31539(m, G+15, x, g)
	a = m.M
	y = cc
	goto d
l:
	if V != 0 {
		goto N
	}
	cg = *I(p.Add(a, u(l2)))
	ch = *I(p.Add(a, v(u(l2))+4))
	ci = Fn29555(m, cg, ch, g)
	a = m.M
	if ci == -1 {
		y = 0
		goto d
	}
N:
	if U != V {
		y = base.B2i32(V < U)
		goto d
	}
	cj = *I(p.Add(a, v(u(l2))+4))
	ac = Fn29558(m, cj, x, g)
	a = m.M
	if ac == 0 {
		ck = Fn31539(m, G+15, x, g)
		a = m.M
		y = ck
		goto d
	}
	cl = *I(p.Add(a, v(u(l2))+4))
	aE = Fn29558(m, cl, g, x)
	a = m.M
	if ac != 0-aE {
		cm = Fn31539(m, G+15, x, g)
		a = m.M
		y = cm
		goto d
	}
	y = base.B2i32(ac < aE)
	goto d
D:
	if W != 0 {
		goto m
	}
	cx = *I(p.Add(a, u(l2)))
	cy = *I(p.Add(a, v(u(l2))+4))
	cz = Fn29555(m, cx, cy, z)
	a = m.M
	if cz != -1 {
		goto m
	}
	A = 1
	goto e
E:
	cw = Fn31539(m, H+15, z, h)
	a = m.M
	A = cw
	goto e
m:
	if X != 0 {
		goto O
	}
	cA = *I(p.Add(a, u(l2)))
	cB = *I(p.Add(a, v(u(l2))+4))
	cC = Fn29555(m, cA, cB, h)
	a = m.M
	if cC == -1 {
		A = 0
		goto e
	}
O:
	if W != X {
		A = base.B2i32(X < W)
		goto e
	}
	cD = *I(p.Add(a, v(u(l2))+4))
	ad = Fn29558(m, cD, z, h)
	a = m.M
	if ad == 0 {
		cE = Fn31539(m, H+15, z, h)
		a = m.M
		A = cE
		goto e
	}
	cF = *I(p.Add(a, v(u(l2))+4))
	aI = Fn29558(m, cF, h, z)
	a = m.M
	if ad != 0-aI {
		cG = Fn31539(m, H+15, z, h)
		a = m.M
		A = cG
		goto e
	}
	A = base.B2i32(ad < aI)
	goto e
}
func Fn36254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, c, ab, ac, ad, V, e, l, aF, A, aG, aH, G, aI, aJ, H i
	var aK, aL, ae, aM, aN, af, aO, aP, aQ, aR, aS, aT, aU, aV, W, aW i
	var aX, ag, aY, n, ah, f, o, aZ, C, a0, a1, K, a2, a3, L, a4 i
	var a5, ai, a6, a7, aj, a8, a9, ba, bb, bc, bd, be, bf, X, bg, bh i
	var ak, bi, q, N, g, r, bj, D, bk, bl, O, bm, bn, P, bo, bp i
	var al, bq, br, am, bs, bt, bu, bv, bw, bx, by, bz, Y, bA, bB, an i
	var bC, s, Q, ao, ap, d, z, aq, ar, as, at, au, h, t, bD, E i
	var bE, bF, R, bG, bH, S, bI, bJ, av, bK, bL, aw, bM, bN, bO, bP i
	var bQ, bR, bS, bT, Z, bU, bV, ax, bW, w, ay, k, x, bX, F, bY i
	var bZ, T, b0, b1, U, b2, b3, az, b4, b5, aA, b6, b7, b8, b9, ca i
	var cb, cc, cd, aa, ce, cf, aB, cg, y, aC, aD i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs j
	aE = m.G0
	c = aE - 160
	m.G0 = c
	aD = 24
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aD)), 0, 8))) = ch
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841320
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ci
	ab = l1 + aD
	ac = c + 32
	base.MemoryCopy(m, ac, ab, i(52))
	ad = 0
l:
	V = ad + 80
	e = V + l1
	l = c + 8
	aF = m.G0
	A = aF - 16
	m.G0 = A
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	G = Fn29558(m, aG, aH, e)
	a = m.M
	aI = *I(p.Add(a, u(l3)))
	aJ = *I(p.Add(a, v(u(l3))+4))
	H = Fn29558(m, aI, aJ, l)
	a = m.M
	if G|H != 0 {
		goto m
	}
	aK = *I(p.Add(a, u(l3)))
	aL = *I(p.Add(a, v(u(l3))+4))
	ae = Fn29555(m, aK, aL, e)
	a = m.M
	aM = *I(p.Add(a, u(l3)))
	aN = *I(p.Add(a, v(u(l3))+4))
	af = Fn29555(m, aM, aN, l)
	a = m.M
	if ae == af {
		goto n
	}
	n = base.B2i32(ae < af)
a:
	m.G0 = A + 16
	if n != 0 {
		ad = V
		goto l
	}
	if V == 80 {
		goto o
	}
	ah = l2
p:
	f = ah + -80
	o = c + 8
	aZ = m.G0
	C = aZ - 16
	m.G0 = C
	a0 = *I(p.Add(a, u(l3)))
	a1 = *I(p.Add(a, v(u(l3))+4))
	K = Fn29558(m, a0, a1, f)
	a = m.M
	a2 = *I(p.Add(a, u(l3)))
	a3 = *I(p.Add(a, v(u(l3))+4))
	L = Fn29558(m, a2, a3, o)
	a = m.M
	if K|L != 0 {
		goto q
	}
	a4 = *I(p.Add(a, u(l3)))
	a5 = *I(p.Add(a, v(u(l3))+4))
	ai = Fn29555(m, a4, a5, f)
	a = m.M
	a6 = *I(p.Add(a, u(l3)))
	a7 = *I(p.Add(a, v(u(l3))+4))
	aj = Fn29555(m, a6, a7, o)
	a = m.M
	if ai == aj {
		goto r
	}
	q = base.B2i32(ai < aj)
b:
	m.G0 = C + 16
	if q == 0 {
		ah = f
		goto p
	}
	Q = f
f:
	ao = c + 144
	ap = c + 152
	d = e
	z = Q
s:
	if u(z) <= u(d) {
		goto t
	}
	aq = d + 16
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = ck
	ar = d + 24
	base.MemoryCopy(m, c+88, ar, i(52))
	as = z + 16
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(aq))) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = cm
	at = z + 24
	base.MemoryCopy(m, ar, at, i(52))
	cn = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(as))) = cn
	co = *J(p.Add(a, u(ao)))
	*J(p.Add(a, v(u(z))+8)) = co
	base.MemoryCopy(m, at, c+88, i(52))
	au = d
u:
	h = au + 80
	t = c + 8
	bD = m.G0
	E = bD - 16
	m.G0 = E
	bE = *I(p.Add(a, u(l3)))
	bF = *I(p.Add(a, v(u(l3))+4))
	R = Fn29558(m, bE, bF, h)
	a = m.M
	bG = *I(p.Add(a, u(l3)))
	bH = *I(p.Add(a, v(u(l3))+4))
	S = Fn29558(m, bG, bH, t)
	a = m.M
	if R|S != 0 {
		goto v
	}
	bI = *I(p.Add(a, u(l3)))
	bJ = *I(p.Add(a, v(u(l3))+4))
	av = Fn29555(m, bI, bJ, h)
	a = m.M
	bK = *I(p.Add(a, u(l3)))
	bL = *I(p.Add(a, v(u(l3))+4))
	aw = Fn29555(m, bK, bL, t)
	a = m.M
	if av == aw {
		goto w
	}
	w = base.B2i32(av < aw)
c:
	m.G0 = E + 16
	if w != 0 {
		au = h
		goto u
	}
	ay = z
x:
	k = ay + -80
	x = c + 8
	bX = m.G0
	F = bX - 16
	m.G0 = F
	bY = *I(p.Add(a, u(l3)))
	bZ = *I(p.Add(a, v(u(l3))+4))
	T = Fn29558(m, bY, bZ, k)
	a = m.M
	b0 = *I(p.Add(a, u(l3)))
	b1 = *I(p.Add(a, v(u(l3))+4))
	U = Fn29558(m, b0, b1, x)
	a = m.M
	if T|U != 0 {
		goto y
	}
	b2 = *I(p.Add(a, u(l3)))
	b3 = *I(p.Add(a, v(u(l3))+4))
	az = Fn29555(m, b2, b3, k)
	a = m.M
	b4 = *I(p.Add(a, u(l3)))
	b5 = *I(p.Add(a, v(u(l3))+4))
	aA = Fn29555(m, b4, b5, x)
	a = m.M
	if az == aA {
		goto z
	}
	y = base.B2i32(az < aA)
d:
	m.G0 = F + 16
	if y == 0 {
		ay = k
		goto x
	}
	d = h
	z = k
	goto s
m:
	if G != 0 {
		goto g
	}
	aP = *I(p.Add(a, u(l3)))
	aQ = *I(p.Add(a, v(u(l3))+4))
	aR = Fn29555(m, aP, aQ, e)
	a = m.M
	if aR != -1 {
		goto g
	}
	n = 1
	goto a
n:
	aO = Fn31539(m, A+15, e, l)
	a = m.M
	n = aO
	goto a
g:
	if H != 0 {
		goto A
	}
	aS = *I(p.Add(a, u(l3)))
	aT = *I(p.Add(a, v(u(l3))+4))
	aU = Fn29555(m, aS, aT, l)
	a = m.M
	if aU == -1 {
		n = 0
		goto a
	}
A:
	if G != H {
		n = base.B2i32(H < G)
		goto a
	}
	aV = *I(p.Add(a, v(u(l3))+4))
	W = Fn29558(m, aV, e, l)
	a = m.M
	if W == 0 {
		aW = Fn31539(m, A+15, e, l)
		a = m.M
		n = aW
		goto a
	}
	aX = *I(p.Add(a, v(u(l3))+4))
	ag = Fn29558(m, aX, l, e)
	a = m.M
	if W != 0-ag {
		aY = Fn31539(m, A+15, e, l)
		a = m.M
		n = aY
		goto a
	}
	n = base.B2i32(W < ag)
	goto a
o:
	N = l2
B:
	if u(N) <= u(e) {
		Q = N
		goto f
	}
	g = N + -80
	r = c + 8
	bj = m.G0
	D = bj - 16
	m.G0 = D
	bk = *I(p.Add(a, u(l3)))
	bl = *I(p.Add(a, v(u(l3))+4))
	O = Fn29558(m, bk, bl, g)
	a = m.M
	bm = *I(p.Add(a, u(l3)))
	bn = *I(p.Add(a, v(u(l3))+4))
	P = Fn29558(m, bm, bn, r)
	a = m.M
	if O|P != 0 {
		goto C
	}
	bo = *I(p.Add(a, u(l3)))
	bp = *I(p.Add(a, v(u(l3))+4))
	al = Fn29555(m, bo, bp, g)
	a = m.M
	bq = *I(p.Add(a, u(l3)))
	br = *I(p.Add(a, v(u(l3))+4))
	am = Fn29555(m, bq, br, r)
	a = m.M
	if al == am {
		goto D
	}
	s = base.B2i32(al < am)
e:
	m.G0 = D + 16
	if s == 0 {
		N = g
		goto B
	}
	Q = g
	goto f
q:
	if K != 0 {
		goto h
	}
	a9 = *I(p.Add(a, u(l3)))
	ba = *I(p.Add(a, v(u(l3))+4))
	bb = Fn29555(m, a9, ba, f)
	a = m.M
	if bb != -1 {
		goto h
	}
	q = 1
	goto b
r:
	a8 = Fn31539(m, C+15, f, o)
	a = m.M
	q = a8
	goto b
h:
	if L != 0 {
		goto E
	}
	bc = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l3))+4))
	be = Fn29555(m, bc, bd, o)
	a = m.M
	if be == -1 {
		q = 0
		goto b
	}
E:
	if K != L {
		q = base.B2i32(L < K)
		goto b
	}
	bf = *I(p.Add(a, v(u(l3))+4))
	X = Fn29558(m, bf, f, o)
	a = m.M
	if X == 0 {
		bg = Fn31539(m, C+15, f, o)
		a = m.M
		q = bg
		goto b
	}
	bh = *I(p.Add(a, v(u(l3))+4))
	ak = Fn29558(m, bh, o, f)
	a = m.M
	if X != 0-ak {
		bi = Fn31539(m, C+15, f, o)
		a = m.M
		q = bi
		goto b
	}
	q = base.B2i32(X < ak)
	goto b
C:
	if O != 0 {
		goto i
	}
	bt = *I(p.Add(a, u(l3)))
	bu = *I(p.Add(a, v(u(l3))+4))
	bv = Fn29555(m, bt, bu, g)
	a = m.M
	if bv != -1 {
		goto i
	}
	s = 1
	goto e
D:
	bs = Fn31539(m, D+15, g, r)
	a = m.M
	s = bs
	goto e
i:
	if P != 0 {
		goto F
	}
	bw = *I(p.Add(a, u(l3)))
	bx = *I(p.Add(a, v(u(l3))+4))
	by = Fn29555(m, bw, bx, r)
	a = m.M
	if by == -1 {
		s = 0
		goto e
	}
F:
	if O != P {
		s = base.B2i32(P < O)
		goto e
	}
	bz = *I(p.Add(a, v(u(l3))+4))
	Y = Fn29558(m, bz, g, r)
	a = m.M
	if Y == 0 {
		bA = Fn31539(m, D+15, g, r)
		a = m.M
		s = bA
		goto e
	}
	bB = *I(p.Add(a, v(u(l3))+4))
	an = Fn29558(m, bB, r, g)
	a = m.M
	if Y != 0-an {
		bC = Fn31539(m, D+15, g, r)
		a = m.M
		s = bC
		goto e
	}
	s = base.B2i32(Y < an)
	goto e
t:
	aC = d + -80
	if l1 == aC {
		goto G
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = cq
	base.MemoryCopy(m, ab, d+-56, i(52))
G:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8))) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8))) = cs
	base.MemoryCopy(m, d+-56, ac, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(Q) <= u(e)))
	*I(p.Add(a, u(l0))) = aC
	m.G0 = c + 160
	return
v:
	if R != 0 {
		goto j
	}
	bN = *I(p.Add(a, u(l3)))
	bO = *I(p.Add(a, v(u(l3))+4))
	bP = Fn29555(m, bN, bO, h)
	a = m.M
	if bP != -1 {
		goto j
	}
	w = 1
	goto c
w:
	bM = Fn31539(m, E+15, h, t)
	a = m.M
	w = bM
	goto c
j:
	if S != 0 {
		goto H
	}
	bQ = *I(p.Add(a, u(l3)))
	bR = *I(p.Add(a, v(u(l3))+4))
	bS = Fn29555(m, bQ, bR, t)
	a = m.M
	if bS == -1 {
		w = 0
		goto c
	}
H:
	if R != S {
		w = base.B2i32(S < R)
		goto c
	}
	bT = *I(p.Add(a, v(u(l3))+4))
	Z = Fn29558(m, bT, h, t)
	a = m.M
	if Z == 0 {
		bU = Fn31539(m, E+15, h, t)
		a = m.M
		w = bU
		goto c
	}
	bV = *I(p.Add(a, v(u(l3))+4))
	ax = Fn29558(m, bV, t, h)
	a = m.M
	if Z != 0-ax {
		bW = Fn31539(m, E+15, h, t)
		a = m.M
		w = bW
		goto c
	}
	w = base.B2i32(Z < ax)
	goto c
y:
	if T != 0 {
		goto k
	}
	b7 = *I(p.Add(a, u(l3)))
	b8 = *I(p.Add(a, v(u(l3))+4))
	b9 = Fn29555(m, b7, b8, k)
	a = m.M
	if b9 != -1 {
		goto k
	}
	y = 1
	goto d
z:
	b6 = Fn31539(m, F+15, k, x)
	a = m.M
	y = b6
	goto d
k:
	if U != 0 {
		goto I
	}
	ca = *I(p.Add(a, u(l3)))
	cb = *I(p.Add(a, v(u(l3))+4))
	cc = Fn29555(m, ca, cb, x)
	a = m.M
	if cc == -1 {
		y = 0
		goto d
	}
I:
	if T != U {
		y = base.B2i32(U < T)
		goto d
	}
	cd = *I(p.Add(a, v(u(l3))+4))
	aa = Fn29558(m, cd, k, x)
	a = m.M
	if aa == 0 {
		ce = Fn31539(m, F+15, k, x)
		a = m.M
		y = ce
		goto d
	}
	cf = *I(p.Add(a, v(u(l3))+4))
	aB = Fn29558(m, cf, x, k)
	a = m.M
	if aa != 0-aB {
		cg = Fn31539(m, F+15, k, x)
		a = m.M
		y = cg
		goto d
	}
	y = base.B2i32(aa < aB)
	goto d
}
func Fn36427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, n, o, F, G, e, H, K, q, g, L, N, f, r, h i
	var O, P, s, t, w, d, c, x, y, z, A, B, k, Q, R, C i
	var l, S, T, D i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af j
	E = m.G0
	b = E - 160
	m.G0 = b
	D = 24
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = V
	n = l0 + D
	o = b + 32
	base.MemoryCopy(m, o, n, i(52))
	F = Fn36420(m, l2, b+8, l1+-80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	e = l0 + 80
d:
	if u(l1) <= u(e) {
		f = e
		goto b
	}
	H = Fn36420(m, l2, b+8, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		e = e + 80
		goto d
	}
	f = e
b:
	if u(l1) <= u(f) {
		s = l1
		goto e
	}
	r = l1
f:
	h = r + -80
	O = Fn36420(m, l2, b+8, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		r = h
		goto f
	}
	s = h
e:
	t = b + 144
	w = b + 152
	d = s
	c = f
g:
	if u(d) <= u(c) {
		goto h
	}
	x = c + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = X
	y = c + 24
	base.MemoryCopy(m, b+88, y, i(52))
	z = d + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(x))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = Z
	A = d + 24
	base.MemoryCopy(m, y, A, i(52))
	aa = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(z))) = aa
	ab = *J(p.Add(a, u(t)))
	*J(p.Add(a, v(u(d))+8)) = ab
	base.MemoryCopy(m, A, b+88, i(52))
	B = c
i:
	k = B + 80
	Q = Fn36420(m, l2, b+8, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		B = k
		goto i
	}
	C = d
j:
	l = C + -80
	S = Fn36420(m, l2, b+8, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		C = l
		goto j
	}
	d = l
	c = k
	goto g
c:
	q = l0
k:
	g = q + 80
	L = Fn36420(m, l2, b+8, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		q = g
		goto k
	}
	f = g
	goto b
a:
	return 0
h:
	if l0 == c+-80 {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ad
	base.MemoryCopy(m, n, c+-56, i(52))
l:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8))) = af
	base.MemoryCopy(m, c+-56, o, i(52))
	m.G0 = b + 160
	return c
}
func Fn36428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, r, s, t, k, f, L, N, w, l, O, P, g, n, Q i
	var R, h, x, y, d, e, z, A, C, D, E, o, S, T, F, q i
	var U, V, G, H i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah j
	K = m.G0
	c = K - 160
	m.G0 = c
	H = 24
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841392
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = X
	r = l1 + H
	s = c + 32
	base.MemoryCopy(m, s, r, i(52))
	t = 0
c:
	k = t + 80
	f = k + l1
	L = Fn36420(m, l3, f, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		t = k
		goto c
	}
	if k == 80 {
		goto d
	}
	w = l2
e:
	l = w + -80
	O = Fn36420(m, l3, l, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		w = l
		goto e
	}
	h = l
b:
	x = c + 144
	y = c + 152
	d = f
	e = h
f:
	if u(e) <= u(d) {
		goto g
	}
	z = d + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = Z
	A = d + 24
	base.MemoryCopy(m, c+88, A, i(52))
	C = e + 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(z))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = ab
	D = e + 24
	base.MemoryCopy(m, A, D, i(52))
	ac = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(C))) = ac
	ad = *J(p.Add(a, u(x)))
	*J(p.Add(a, v(u(e))+8)) = ad
	base.MemoryCopy(m, D, c+88, i(52))
	E = d
h:
	o = E + 80
	S = Fn36420(m, l3, o, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		E = o
		goto h
	}
	F = e
i:
	q = F + -80
	U = Fn36420(m, l3, q, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		F = q
		goto i
	}
	d = o
	e = q
	goto f
a:
	return
d:
	g = l2
j:
	if u(g) <= u(f) {
		h = g
		goto b
	}
	n = g + -80
	Q = Fn36420(m, l3, n, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		g = n
		goto j
	}
	h = n
	goto b
g:
	G = d + -80
	if l1 == G {
		goto k
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = af
	base.MemoryCopy(m, r, d+-56, i(52))
k:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 8))) = ah
	base.MemoryCopy(m, d+-56, s, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(f)))
	*I(p.Add(a, u(l0))) = G
	m.G0 = c + 160
	return
}
func Fn40756(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var aq, b, ar, as, g, at, r, L, N, au, O, k, av, P, f, Q i
	var R, y, l, S, s, h, T, U, z, A, aw, n, V, ax, B, ay i
	var az, aA, aB, aC, aD, C, E, W, X, aE, c, Y, Z, aa, ab, t i
	var ac, ad, aF, ae, e, af, ag, ah, aG, ai, F, aH, aI, aJ, aK, aL i
	var aM i
	var aN, aO, aP j
	var aQ, aR, aS, aT, o, aU, aV, G, aW, H, aj, ak, q, aX, aY, aZ d
	var a0, a1, w, a2, a3, a4, a5, a6, K, al, am, x, an, ao, ap d
	_, _ = aI, aL
	aq = m.G0
	b = aq - 64
	m.G0 = b
	ar = Fn40761(m, l1, l0, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		ap = d(0)
		goto c
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = aO
	g = Fn40762(m, b+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = aR
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8))) = aT
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = 1
	k = au
	o = d(0)
e:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k == av {
		goto f
	}
	P = b + 48
	f = *I(p.Add(a, u(g)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	R = 24
	y = b + R
	l = b + 56
	S = f + R
	if S != Q {
		goto g
	}
	aU = Fn40730(m, y, k, f, f)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aU
	z = f
	A = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = A
	*I(p.Add(a, u(P))) = z
	H = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if base.F64_lt(H, o) != 0 {
		goto h
	}
	aj = o
i:
	if O&1 != 0 {
		goto j
	}
	ak = aj
k:
	O = 0
	k = k + 24
	o = ak
	goto e
c:
	m.G0 = b + 64
	return ap
a:
	return d(0)
l:
	ap = am
	goto c
b:
	aK = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn30377(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
f:
	aw = *I(p.Add(a, u(g)))
	n = aw
	q = d(0)
	V = 1
m:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if n == ax {
		goto n
	}
	B = *I(p.Add(a, v(u(l1))+4))
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 44, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Fn34156(m, b, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	*I(p.Add(a, v(u(b))+48)) = B
	if u(aA) < 2 {
		goto o
	}
	C = 24
p:
	*I(p.Add(a, v(u(b))+52)) = B + C
	E = 48
	W = b + E
	X = 24
	aE = m.G0
	c = aE - E
	m.G0 = c
	Y = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = Y
	*I(p.Add(a, u(c))) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = aX
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = aY
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aZ
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = a0
	a1 = Fn40730(m, b+X, n, c, c+X)
	a = m.M
	m.G0 = c + E
	ab = B
	w = a1
q:
	t = ab + 24
	if t != aD {
		goto r
	}
	x = w
s:
	if base.F64_lt(x, q) != 0 {
		goto t
	}
	an = q
u:
	if V&1 != 0 {
		goto v
	}
	ao = an
w:
	n = n + 24
	q = ao
	V = 0
	goto m
g:
	aV = Fn40730(m, y, k, f, S)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aV
	s = f
	h = f + 48
x:
	if h == Q {
		goto y
	}
	T = h + -24
	G = Fn40730(m, y, k, T, h)
	a = m.M
	if base.F64_eq(G, d(0)) != 0 {
		goto z
	}
	aW = *D(p.Add(a, u(l)))
	if base.F64_lt(G, aW) == 0 {
		U = s
		goto A
	}
	*D(p.Add(a, u(l))) = G
	U = T
A:
	s = U
	h = h + 24
	goto x
z:
	*J(p.Add(a, u(l))) = 0
	z = h + -24
	A = h
	goto d
y:
	z = s
	A = s + 24
	goto d
h:
	aj = H
	goto i
j:
	ak = H
	goto k
n:
	aI = Fn30377(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if base.F64_lt(q, o) != 0 {
		goto B
	}
	am = o
C:
	goto l
o:
	C = 0
	goto p
r:
	*I(p.Add(a, v(u(b))+40)) = t
	*I(p.Add(a, v(u(b))+44)) = t + C
	ac = b + 40
	ad = 24
	aF = m.G0
	ae = 48
	e = aF - ae
	m.G0 = e
	af = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = af
	*I(p.Add(a, u(e))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = a3
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = a4
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = a5
	a6 = Fn40730(m, b+ad, n, e, e+ad)
	a = m.M
	m.G0 = e + ae
	*D(p.Add(a, v(u(b))+48)) = a6
	aG = m.G0
	ai = 16
	F = aG - ai
	m.G0 = F
	aH = Fn29441(m, b+48, b+56, F+15)
	a = m.M
	m.G0 = F + ai
	K = *D(p.Add(a, v(u(b))+48))
	if aH != 0 {
		x = K
		goto s
	}
	if base.F64_lt(K, w) != 0 {
		goto D
	}
	al = w
E:
	ab = t
	w = al
	goto q
D:
	al = K
	goto E
B:
	am = q
	goto C
t:
	an = x
	goto u
v:
	ao = x
	goto w
}
func Fn41996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, f, Z, aa, ab, ac, h, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, y, L, N, an, l, z, ao, ap, n, A, aq, B, o, b, O i
	var ar, c, P, Q, R, C, as, r, s, at, au, av, aw, g, ax, t d
	var w, ay, az, aA, aB, k, x, q, e, T, U, V, aC, aD, E, aE d
	var aF, aG, aH, F, aI, aJ, G, aK, aL, aM, aN, H, aO, aP, K, aQ d
	var aR, aS, aT, W, aU, X d
	var aV j
	Y = m.G0
	f = Y - 48
	m.G0 = f
	Z = base.AtomicLoad32_8u(m, i(0), i(18372448))
	if Z&1 != 0 {
		goto d
	}
	aa = Fn8947(m, 18372448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372440, 8))) = 4609753056924675352
	Fn8949(m, 18372448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
d:
	h = Fn9646(m, f+8, 1077510)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ar = Fn41900(m, l0, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto g
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = ar
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto h
	}
	ak = *I(p.Add(a, u(h)))
	al = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
h:
	c = *D(p.Add(a, v(u(l1))+72))
	P = base.F64_abs(c)
	am = 0
	Q = *D(p.Add(a, base.MemoryEA(m, 0, 18372440, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(P, Q)), d(1e-10)) == am {
		goto i
	}
	R = d(0)
	y = base.F64_lt(c, R)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4))) = y
	if y != 0 {
		goto j
	}
	C = d(1)
k:
	*D(p.Add(a, u(l2))) = C
	B = y
	x = R
	q = C
e:
	*D(p.Add(a, v(u(l2))+8)) = x
	if l3 != 0 {
		goto l
	}
	o = f + 8
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	T = base.F64_mul(e, e)
	U = base.F64_mul(e, T)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(e, d(-0.005696614583333333)), d(0.3645833333333333)), U)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = base.F64_mul(base.F64_mul(e, U), d(0.3076171875))
	*D(p.Add(a, v(u(o))+16)) = base.F64_mul(T, base.F64_sub(d(0.46875), base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.007120768229166667)), d(0.013020833333333334)))))
	V = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(o))+8)) = base.F64_mul(e, base.F64_sub(d(0.75), V))
	*D(p.Add(a, u(o))) = base.F64_sub(d(1), base.F64_mul(e, base.F64_add(V, d(0.25))))
	b = l2 + 16
	base.MemoryCopy(m, b, f+8, i(40))
	if l4 == 0 {
		goto m
	}
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8)))
	E = base.F64_mul(q, q)
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	aF = *D(p.Add(a, v(u(b))+24))
	aG = *D(p.Add(a, v(u(b))+16))
	aH = *D(p.Add(a, v(u(b))+8))
	O = 56
	X = base.F64_sub(base.F64_mul(aC, aD), base.F64_mul(base.F64_mul(q, x), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, aE), aF)), aG)), aH)))
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2+O)), 0, 8))) = X
l:
	m.G0 = f + 48
	return
c:
	return
g:
	af = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ag {
		goto o
	}
	ah = *I(p.Add(a, u(h)))
	ai = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
i:
	if base.F64_lt(P, d(1e-10)) == 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	L = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4))) = L
	B = L
	x = d(1)
	q = d(0)
	goto e
j:
	C = d(-1)
	goto k
p:
	N = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4))) = N
	an = m.G0
	l = an - 16
	m.G0 = l
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto q
	}
	if u(z) < 1045430272 {
		g = c
		goto a
	}
	as = Fn11985(m, c, d(0), 0)
	a = m.M
	g = as
a:
	m.G0 = l + 16
	*D(p.Add(a, u(l2))) = g
	ap = m.G0
	n = ap - 16
	m.G0 = n
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto r
	}
	if u(A) < 1044816030 {
		k = d(1)
		goto b
	}
	ax = Fn11982(m, c, d(0))
	a = m.M
	k = ax
b:
	m.G0 = n + 16
	B = N
	x = k
	q = g
	goto e
q:
	if !(u(z) < 2146435072) {
		g = base.F64_sub(c, c)
		goto a
	}
	ao = Fn11984(m, c, l)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	s = *D(p.Add(a, u(l)))
	switch ao & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	at = Fn11985(m, s, r, 1)
	a = m.M
	g = at
	goto a
u:
	aw = Fn11982(m, s, r)
	a = m.M
	g = base.F64_neg(aw)
	goto a
t:
	av = Fn11985(m, s, r, 1)
	a = m.M
	g = base.F64_neg(av)
	goto a
s:
	au = Fn11982(m, s, r)
	a = m.M
	g = au
	goto a
r:
	if !(u(A) < 2146435072) {
		k = base.F64_sub(c, c)
		goto b
	}
	aq = Fn11984(m, c, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch aq & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	ay = Fn11982(m, w, t)
	a = m.M
	k = ay
	goto b
x:
	aB = Fn11985(m, w, t, 1)
	a = m.M
	k = aB
	goto b
w:
	aA = Fn11982(m, w, t)
	a = m.M
	k = base.F64_neg(aA)
	goto b
v:
	az = Fn11985(m, w, t, 1)
	a = m.M
	k = base.F64_neg(az)
	goto b
m:
	switch B {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
f:
	W = *D(p.Add(a, u(l1)))
	aU = *D(p.Add(a, v(u(l1))+24))
	O = 72
	X = base.F64_sqrt(base.F64_mul(base.F64_mul(W, W), base.F64_sub(d(1), aU)))
	goto n
z:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_neg(Q)
	H = d(-1)
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	K = base.F64_mul(H, H)
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	aR = *D(p.Add(a, v(u(b))+24))
	aS = *D(p.Add(a, v(u(b))+16))
	aT = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(l2))+64)) = base.F64_sub(base.F64_mul(aO, aP), base.F64_mul(base.F64_mul(H, d(0)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, aQ), aR)), aS)), aT)))
	goto f
y:
	F = d(1)
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, 18372440, 0, 8)))
	G = base.F64_mul(F, F)
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	aL = *D(p.Add(a, v(u(b))+24))
	aM = *D(p.Add(a, v(u(b))+16))
	aN = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(l2))+64)) = base.F64_sub(base.F64_mul(aI, aJ), base.F64_mul(base.F64_mul(F, d(0)), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, aK), aL)), aM)), aN)))
	goto f
}
func Fn42326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, l, s, c, t, e, w, x, y, z, A, B, C, E, F i
	var G, g, H, K, L, N, O, f, P, Q, R, T, U, V, W, X i
	var Y, Z, h, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an j
	var n, o, q, k, ao d
	_, _, _, _, _ = N, O, ad, ae, ag
	r = m.G0
	b = r - 48
	m.G0 = b
	l = Fn9012(m, 320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	c = Fn41958(m, l, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10923840
	e = Fn9646(m, b+24, 765064)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41895(m, l1, e, b+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = base.F64_abs(n)
	if base.F64_ne(n, d(0)) != 0 {
		goto c
	}
	g = Fn41819(m, b+24, -27)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+16)) = 412316860530
	*I(p.Add(a, v(u(b))+12)) = 564777
	*I(p.Add(a, v(u(b))+8)) = 243642
	Fn41820(m, g, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*J(p.Add(a, v(u(c))+32)) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = base.F64_div(d(1), k)
	ao = *D(p.Add(a, v(u(c))+296))
	*D(p.Add(a, v(u(c))+304)) = base.F64_div(k, ao)
	*I(p.Add(a, u(c))) = 10923368
	m.G0 = b + 48
	return c
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = 4607182418800017408
	k = d(1)
	goto d
b:
	ah = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, l, 320)
	a = m.M
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
e:
	return 0
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	ag = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
f:
	z = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < A {
		goto l
	}
	B = *I(p.Add(a, u(e)))
	C = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
c:
	f = Fn9646(m, b+24, 867394)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn41895(m, l1, f, b+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto n
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
n:
	if Q == 0 {
		goto k
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	q = base.F64_abs(o)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = q
	if base.F64_ne(o, d(0)) != 0 {
		k = q
		goto d
	}
	h = Fn41819(m, b+24, -27)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+16)) = 412316860535
	*I(p.Add(a, v(u(b))+12)) = 564777
	*I(p.Add(a, v(u(b))+8)) = 243642
	Fn41820(m, h, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	goto j
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = 4602678819172646912
	goto c
i:
	L = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	N = Fn8971(m, g+8)
	a = m.M
	O = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
m:
	T = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < U {
		goto p
	}
	V = *I(p.Add(a, u(f)))
	W = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
o:
	ac = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10891920
	ad = Fn8971(m, h+8)
	a = m.M
	ae = Fn8959(m, h)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn42656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, e, av, aw, ax, ay, az, n, V, aA, W, aB, o, K, aC, X i
	var aD, x, aE, aF, aG, aH, aI, aJ, q, L, aK, N, Y, Z, y, r i
	var z i
	var aL, aM, aa, ab, ac, ad, aN, O, ae, af, A, aO, aP, aQ, ag, ah d
	var ai, aR, aS, s, P, aT, aU, aV, aW, aX, aj, aY, ak, f, aZ, a0 d
	var l, a1, C, E, a2, a3, a4, a5, h, al, am, an, F, ao, ap, a6 d
	var Q, aq, a7, a8, ar, a9, ba, bb, g, bc, t, bd, G, H, be, bf d
	var bg, bh, b, bi, bj, bk, w, bl, R, c d
	var S, T, bm, as, bn, at, U j
	_, _, _ = aA, aH, aI
	au = m.G0
	e = au - 32
	m.G0 = e
	av = base.AtomicLoad32_8u(m, i(0), i(18375536))
	if av&1 != 0 {
		goto f
	}
	aw = Fn8947(m, 18375536)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	if aw == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375528, 8))) = 4609753056924675352
	Fn8949(m, 18375536)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
f:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	if az != 1 {
		goto h
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	O = aL
	ae = aM
i:
	af = *D(p.Add(a, v(u(l0))+336))
	A = base.F64_mul(ae, base.F64_neg(af))
	S = base.I64_reinterpret_f64(A)
	n = base.I32_wrap_i64(j(v(S)>>52)) & 2047
	if 63 <= u(n+-969) {
		goto j
	}
	V = n
k:
	aA = 0
	aQ = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	ag = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	ah = base.F64_add(base.F64_mul(A, aQ), ag)
	ai = base.F64_sub(ah, ag)
	aR = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	aS = *D(p.Add(a, k[14]))
	s = base.F64_add(base.F64_mul(ai, aR), base.F64_add(base.F64_mul(ai, aS), A))
	P = base.F64_mul(s, s)
	aT = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	aU = *D(p.Add(a, k[15]))
	aV = *D(p.Add(a, k[16]))
	aW = *D(p.Add(a, k[17]))
	T = base.I64_reinterpret_f64(ah)
	W = base.I32_wrap_i64(T) << 4 & 2032
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 9729496, 8)))
	aj = base.F64_add(base.F64_mul(base.F64_mul(P, P), base.F64_add(base.F64_mul(s, aT), aU)), base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(s, aV), aW)), base.F64_add(aX, s)))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(W+i(k[18]))), 0, 8)))
	as = bm + T<<45
	if V != 0 {
		goto l
	}
	aY = Fn11977(m, aj, as, T)
	a = m.M
	f = aY
b:
	aZ = *D(p.Add(a, v(u(l0))+352))
	a0 = *D(p.Add(a, v(u(l0))+360))
	l = base.F64_mul(O, af)
	aB = m.G0
	o = aB - 16
	m.G0 = o
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto m
	}
	if u(K) < 1045430272 {
		h = l
		goto c
	}
	a1 = Fn11985(m, l, d(0), 0)
	a = m.M
	h = a1
c:
	m.G0 = o + 16
	al = base.F64_div(d(1), f)
	am = d(0.5)
	an = base.F64_mul(base.F64_sub(f, al), am)
	F = base.F64_div(base.F64_add(base.F64_mul(a0, h), base.F64_mul(aZ, an)), base.F64_mul(base.F64_add(f, al), am))
	if base.F64_lt(base.F64_abs(base.F64_add(base.F64_abs(F), d(-1))), d(1e-10)) == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	ao = *D(p.Add(a, base.MemoryEA(m, 0, 18375528, 8)))
	if base.F64_lt(F, d(0)) != 0 {
		goto o
	}
	ap = ao
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ap
q:
	m.G0 = e + 32
	return
e:
	return
h:
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ab = *D(p.Add(a, v(u(l0))+376))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ad = *D(p.Add(a, v(u(l0))+368))
	aN = *D(p.Add(a, v(u(l0))+400))
	O = base.F64_add(aN, base.F64_add(base.F64_mul(ac, ab), base.F64_mul(aa, ad)))
	ae = base.F64_sub(base.F64_mul(aa, ab), base.F64_mul(ac, ad))
	goto i
j:
	if !(969 <= u(n)) {
		f = d(1)
		goto b
	}
	if u(n) < 1033 {
		V = 0
		goto k
	}
	if S == -4503599627370496 {
		f = d(0)
		goto b
	}
	if n == 2047 {
		f = base.F64_add(A, d(1))
		goto b
	}
	if !(-1 < S) {
		aO = Fn9792(m, 0)
		a = m.M
		f = aO
		goto b
	}
	aP = Fn9791(m, 0)
	a = m.M
	f = aP
	goto b
l:
	ak = base.F64_reinterpret_i64(as)
	f = base.F64_add(base.F64_mul(ak, aj), ak)
	goto b
r:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = *D(p.Add(a, v(u(l0))+312))
	Q = d(1)
	aq = base.F64_div(a6, base.F64_sqrt(base.F64_div(base.F64_add(F, Q), base.F64_sub(Q, F))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aq
	a7 = *D(p.Add(a, v(u(l0))+304))
	a8 = Fn9793(m, aq, base.F64_div(Q, a7))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = a8
	X = 16
	ar = Fn42322(m, e+X, l1+X)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	*D(p.Add(a, u(l5))) = ar
	if base.F64_ne(ar, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto s
	}
	x = Fn41819(m, e+16, -20)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	*J(p.Add(a, v(u(e))+8)) = 429496729751
	*I(p.Add(a, v(u(e))+4)) = 576955
	*I(p.Add(a, u(e))) = 246517
	Fn41820(m, x, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto t
	}
	goto r
m:
	if !(u(K) < 2146435072) {
		h = base.F64_sub(l, l)
		goto c
	}
	aC = Fn11984(m, l, o)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	E = *D(p.Add(a, u(o)))
	switch aC & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	a2 = Fn11985(m, E, C, 1)
	a = m.M
	h = a2
	goto c
w:
	a5 = Fn11982(m, E, C)
	a = m.M
	h = base.F64_neg(a5)
	goto c
v:
	a4 = Fn11985(m, E, C, 1)
	a = m.M
	h = base.F64_neg(a4)
	goto c
u:
	a3 = Fn11982(m, E, C)
	a = m.M
	h = a3
	goto c
o:
	ap = base.F64_neg(ao)
	goto p
s:
	a9 = *D(p.Add(a, v(u(l0))+344))
	ba = *D(p.Add(a, v(u(l0))+360))
	bb = *D(p.Add(a, v(u(l0))+352))
	g = base.F64_sub(base.F64_mul(an, ba), base.F64_mul(h, bb))
	bc = *D(p.Add(a, v(u(l0))+336))
	t = base.F64_mul(O, bc)
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto x
	}
	if u(L) < 1044816030 {
		b = d(1)
		goto d
	}
	bd = Fn11982(m, t, d(0))
	a = m.M
	b = bd
d:
	m.G0 = q + 16
	if base.F64_eq(b, b)&base.F64_eq(g, g) != 0 {
		goto y
	}
	c = base.F64_add(g, b)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, base.F64_neg(a9))
	goto q
t:
	aG = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10891920
	aH = Fn8971(m, x+8)
	a = m.M
	aI = Fn8959(m, x)
	a = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto e
x:
	if !(u(L) < 2146435072) {
		b = base.F64_sub(t, t)
		goto d
	}
	aK = Fn11984(m, t, q)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	H = *D(p.Add(a, u(q)))
	switch aK & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	be = Fn11982(m, H, G)
	a = m.M
	b = be
	goto d
B:
	bh = Fn11985(m, H, G, 1)
	a = m.M
	b = bh
	goto d
A:
	bg = Fn11982(m, H, G)
	a = m.M
	b = base.F64_neg(bg)
	goto d
z:
	bf = Fn11985(m, H, G, 1)
	a = m.M
	b = base.F64_neg(bf)
	goto d
y:
	at = base.I64_reinterpret_f64(b)
	N = base.I32_wrap_i64(j(v(at) >> 32))
	Y = base.I32_wrap_i64(at)
	if N+-1072693248|Y == 0 {
		bi = Fn11980(m, g)
		a = m.M
		c = bi
		goto a
	}
	Z = i(u(N)>>30) & 2
	U = base.I64_reinterpret_f64(g)
	y = Z | base.I32_wrap_i64(j(v(U)>>63))
	r = base.I32_wrap_i64(j(v(U)>>32)) & 2147483647
	if r|base.I32_wrap_i64(U) != 0 {
		goto C
	}
	switch y {
	default:
		R = g
	case 2:
		goto D
	case 3:
		goto E
	}
g:
	c = R
	goto a
C:
	z = N & 2147483647
	if z|Y != 0 {
		goto F
	}
	c = base.F64_copysign(d(1.5707963267948966), g)
	goto a
E:
	c = d(-3.141592653589793)
	goto a
D:
	c = d(3.141592653589793)
	goto a
F:
	if z != 2146435072 {
		goto G
	}
	if r == 2146435072 {
		bj = *D(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 9826144, 8)))
		c = bj
		goto a
	}
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 9826176, 8)))
	R = bl
	goto g
G:
	if r == 2146435072 {
		goto H
	}
	if u(r) <= u(z+67108864) {
		goto I
	}
H:
	c = base.F64_copysign(d(1.5707963267948966), g)
	goto a
I:
	if Z == 0 {
		goto J
	}
	if u(r+67108864) < u(z) {
		w = d(0)
		goto K
	}
J:
	bk = Fn11980(m, base.F64_abs(base.F64_div(g, b)))
	a = m.M
	w = bk
K:
	switch y {
	default:
		R = w
		goto g
	case 1:
		goto L
	case 2:
		goto M
	case 3:
	}
	c = base.F64_add(base.F64_add(w, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
M:
	c = base.F64_sub(d(3.141592653589793), base.F64_add(w, d(-1.2246467991473532e-16)))
	goto a
L:
	c = base.F64_neg(w)
	goto a
}
func Fn42678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, b, s, aa, ab, aq, t, R, ar, B, as, at, au, av, aw, C i
	var ax, ay, az, aA, aB, aC, w, S, aD, aE, x, T, aF, aG, y, U i
	var aH, z i
	var V, aI, aJ, o, ac, e, aK, E, F, aL, aM, aN, aO, h, ad, aP d
	var G, H, aQ, aR, aS, aT, f, K, L, aU, aV, W, aW, aX, aY, aZ d
	var q, ae, af, a0, X, ag, ah, c, a1, a2, a3, a4, a5, N, a6, a7 d
	var O, P, a8, a9, ba, bb, n, k, l, ai, g, aj, r, ak, al, A d
	var am, Y, an, ao, Q d
	var bc, bd, Z j
	_, _, _, _ = av, aw, aA, aB
	ap = m.G0
	b = ap - 32
	m.G0 = b
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	o = base.F64_add(aI, aJ)
	if base.F64_le(base.F64_abs(o), d(1e-10)) == 0 {
		goto i
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = 0
j:
	m.G0 = b + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	ac = base.F64_mul(o, d(-2))
	s = l0 + 304
	aa = -21
	e = o
k:
	ab = aa + 1
	if ab == 0 {
		goto l
	}
	aq = m.G0
	t = aq - 16
	m.G0 = t
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto m
	}
	if u(R) < 1044816030 {
		h = d(1)
		goto a
	}
	aK = Fn11982(m, e, d(0))
	a = m.M
	h = aK
a:
	m.G0 = t + 16
	if base.F64_lt(base.F64_abs(h), d(1e-12)) == 0 {
		goto n
	}
	B = Fn41819(m, b+16, -20)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 446676598895
	*I(p.Add(a, v(u(b))+4)) = 572498
	*I(p.Add(a, u(b))) = 241894
	Fn41820(m, B, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
	goto g
p:
	a1 = *D(p.Add(a, u(l2)))
	aE = m.G0
	x = aE - 16
	m.G0 = x
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto q
	}
	if u(T) < 1044381696 {
		N = c
		goto e
	}
	a2 = Fn11988(m, c, d(0), 0)
	a = m.M
	N = a2
e:
	m.G0 = x + 16
	a6 = *D(p.Add(a, v(u(l1))+24))
	aG = m.G0
	y = aG - 16
	m.G0 = y
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto r
	}
	if u(U) < 1045430272 {
		n = c
		goto b
	}
	a7 = Fn11985(m, c, d(0), 0)
	a = m.M
	n = a7
b:
	m.G0 = y + 16
	k = base.F64_mul(base.F64_mul(a1, N), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(base.F64_mul(a6, n), n))))
	Z = base.I64_reinterpret_f64(k)
	z = base.I32_wrap_i64(j(v(Z)>>32)) & 2147483647
	if u(z) < 1072693248 {
		goto s
	}
	if z+-1072693248|base.I32_wrap_i64(Z) != 0 {
		goto t
	}
	Q = base.F64_add(base.F64_mul(k, d(1.5707963267948966)), d(7.52316384526264e-37))
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(Q, n)
	goto j
n:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	aC = m.G0
	w = aC - 16
	m.G0 = w
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto u
	}
	if u(S) < 1045430272 {
		f = e
		goto c
	}
	aP = Fn11985(m, e, d(0), 0)
	a = m.M
	f = aP
c:
	m.G0 = w + 16
	K = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(f, base.F64_mul(ad, f))))
	L = base.F64_div(base.F64_mul(f, K), h)
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	aV = *D(p.Add(a, u(l5)))
	W = base.F64_mul(f, f)
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 8)))
	aX = *D(p.Add(a, v(u(s))+24))
	aY = *D(p.Add(a, v(u(s))+16))
	aZ = *D(p.Add(a, v(u(s))+8))
	q = base.F64_sub(base.F64_mul(aU, aV), base.F64_mul(base.F64_mul(f, h), base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, aW), aX)), aY)), aZ)))
	ae = base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(o, o), base.F64_mul(V, V)))
	af = base.F64_sub(o, q)
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	X = base.F64_div(a0, base.F64_mul(K, base.F64_mul(K, K)))
	ag = base.F64_mul(f, h)
	ah = base.F64_div(base.F64_add(base.F64_mul(ac, base.F64_add(base.F64_mul(L, q), d(1))), base.F64_add(base.F64_mul(L, ae), base.F64_add(q, q))), base.F64_sub(base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(af, af), base.F64_add(base.F64_mul(L, X), base.F64_div(d(-1), ag))), base.F64_div(base.F64_mul(base.F64_mul(ag, ad), base.F64_add(base.F64_mul(ac, q), ae)), L)), X), X))
	c = base.F64_add(e, ah)
	*D(p.Add(a, u(l5))) = c
	if base.F64_le(base.F64_abs(ah), d(1e-12)) == 0 {
		aa = ab
		e = c
		goto k
	}
	goto p
l:
	C = Fn41819(m, b+16, -20)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729725
	*I(p.Add(a, v(u(b))+4)) = 572498
	*I(p.Add(a, u(b))) = 241894
	Fn41820(m, C, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto v
	}
	goto g
m:
	if !(u(R) < 2146435072) {
		h = base.F64_sub(e, e)
		goto a
	}
	ar = Fn11984(m, e, t)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	F = *D(p.Add(a, u(t)))
	switch ar & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aL = Fn11982(m, F, E)
	a = m.M
	h = aL
	goto a
y:
	aO = Fn11985(m, F, E, 1)
	a = m.M
	h = aO
	goto a
x:
	aN = Fn11982(m, F, E)
	a = m.M
	h = base.F64_neg(aN)
	goto a
w:
	aM = Fn11985(m, F, E, 1)
	a = m.M
	h = base.F64_neg(aM)
	goto a
d:
	return
o:
	au = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 10891920
	av = Fn8971(m, B+8)
	a = m.M
	aw = Fn8959(m, B)
	a = m.M
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto d
v:
	az = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 10891920
	aA = Fn8971(m, C+8)
	a = m.M
	aB = Fn8959(m, C)
	a = m.M
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto d
u:
	if !(u(S) < 2146435072) {
		f = base.F64_sub(e, e)
		goto c
	}
	aD = Fn11984(m, e, w)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = *D(p.Add(a, u(w)))
	switch aD & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aQ = Fn11985(m, H, G, 1)
	a = m.M
	f = aQ
	goto c
B:
	aT = Fn11982(m, H, G)
	a = m.M
	f = base.F64_neg(aT)
	goto c
A:
	aS = Fn11985(m, H, G, 1)
	a = m.M
	f = base.F64_neg(aS)
	goto c
z:
	aR = Fn11982(m, H, G)
	a = m.M
	f = aR
	goto c
q:
	if !(u(T) < 2146435072) {
		N = base.F64_sub(c, c)
		goto e
	}
	aF = Fn11984(m, c, x)
	a = m.M
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	a5 = Fn11988(m, a3, a4, aF&1)
	a = m.M
	N = a5
	goto e
r:
	if !(u(U) < 2146435072) {
		n = base.F64_sub(c, c)
		goto b
	}
	aH = Fn11984(m, c, y)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = *D(p.Add(a, u(y)))
	switch aH & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	a8 = Fn11985(m, P, O, 1)
	a = m.M
	n = a8
	goto b
E:
	bb = Fn11982(m, P, O)
	a = m.M
	n = base.F64_neg(bb)
	goto b
D:
	ba = Fn11985(m, P, O, 1)
	a = m.M
	n = base.F64_neg(ba)
	goto b
C:
	a9 = Fn11982(m, P, O)
	a = m.M
	n = a9
	goto b
s:
	if 1071644671 < u(z) {
		goto F
	}
	if u(z+-1048576) < 1044381696 {
		ao = k
		goto h
	}
	l = base.F64_mul(k, k)
	Q = base.F64_add(base.F64_mul(k, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), k)
	goto f
t:
	Q = base.F64_div(d(0), base.F64_sub(k, k))
	goto f
h:
	Q = ao
	goto f
F:
	ai = d(1)
	g = base.F64_mul(base.F64_sub(ai, base.F64_abs(k)), d(0.5))
	aj = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ai))
	r = base.F64_sqrt(g)
	if u(z) < 1072640819 {
		goto G
	}
	ak = base.F64_add(base.F64_mul(r, aj), r)
	Y = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ak, ak), d(-6.123233995736766e-17)))
H:
	if Z < 0 {
		goto I
	}
	an = Y
J:
	ao = an
	goto h
G:
	al = d(0.7853981633974483)
	A = base.F64_reinterpret_i64(base.I64_reinterpret_f64(r) & -4294967296)
	am = base.F64_div(base.F64_sub(g, base.F64_mul(A, A)), base.F64_add(r, A))
	Y = base.F64_add(base.F64_sub(base.F64_sub(al, base.F64_add(A, A)), base.F64_sub(base.F64_mul(base.F64_add(r, r), aj), base.F64_sub(d(6.123233995736766e-17), base.F64_add(am, am)))), al)
	goto H
I:
	an = base.F64_neg(Y)
	goto J
}
func Fn44783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, c, g, am, aW, o, an, d, aX, ao, J, K, ap, L, N, aq i
	var ar, O, P, as, l, h, t, at, Q, au, av, aw, ax, R, w, ay i
	var q, T, x, U, az, aA, W, aB, y, f, aY, r, e, aZ, aC, X i
	var Y, aD, Z, aa, aE, aF, ab, ac, aG, n, k, z, aH, ad, aI, aJ i
	var aK, aL, ae, A, aM, s, af, C, ag, aN, aO, ah, aP, D, ai, E i
	var a0, a1, aj, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ak i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, al, br, bs i
	var bt, F, G, H, aQ, aR, bu, aS, bv, aT, aU i
	var bw, bx, by j
	_ = by
	aV = m.G0
	c = aV - 416
	m.G0 = c
	if l2 != 0 {
		goto o
	}
	aR = 0
p:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))))
	aS = 1
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 1))))
	aT = aR & (bu ^ aS) & (bv ^ aS)
q:
	m.G0 = c + 416
	return aT & 1
o:
	g = l2
	am = 0
r:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 495, 1))))
	if aW != 1 {
		H = am
		goto f
	}
	o = c + 16
	an = *I(p.Add(a, v(u(g))+12))
	if an != 0 {
		goto s
	}
	d = l1
t:
	if (d^o)&3 == 0 {
		goto u
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = o
	T = d
	x = aX
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(x)
	if x&255 != 0 {
		goto v
	}
	f = q
i:
	aY = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aY)
	r = f + 1
	e = *I(p.Add(a, v(u(g))+16))
	if (e^r)&3 == 0 {
		goto w
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = r
	af = e
	C = aZ
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(C)
	if C&255 != 0 {
		goto x
	}
	ai = s
k:
	E = ai - (c + 16)
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))))
	if a0 != 1 {
		goto l
	}
	a1 = *I(p.Add(a, v(u(l0))+184))
	aj = Fn9782(m, c+4, c+16, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn44784(m, a1, aj)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto y
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < a9 {
		goto z
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bb = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
z:
	if a3 == 0 {
		goto l
	}
	F = 1
	G = 24
g:
	by = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0+G, i(0), 8))), base.Ui64(j(1))))
	aT = F
	goto q
A:
	aR = H
	goto p
f:
	aQ = *I(p.Add(a, v(u(g))+4))
	if aQ != 0 {
		g = aQ
		am = H
		goto r
	}
	goto A
s:
	d = an
	goto t
d:
	f = y
	goto i
u:
	if d&3 == 0 {
		l = o
		h = d
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ao)
	if ao != 0 {
		goto B
	}
	f = o
	goto i
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	at = -2139062144
	if (16843008-t|t)&at != at {
		q = l
		T = h
		x = t
		goto h
	}
	Q = l
	au = h
	av = t
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = av
	aw = 4
	ax = Q + aw
	R = au + aw
	w = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ay = -2139062144
	if (16843008-w|w)&ay == ay {
		Q = ax
		au = R
		av = w
		goto C
	}
	q = ax
	T = R
	x = w
	goto h
B:
	J = c + 17
	K = d + 1
	if K&3 == 0 {
		l = J
		h = K
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(ap)
	if ap == 0 {
		y = J
		goto d
	}
	L = c + 18
	N = d + 2
	if N&3 == 0 {
		l = L
		h = N
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aq)
	if aq == 0 {
		y = L
		goto d
	}
	ar = 3
	O = c + 19
	P = d + ar
	if P&ar == 0 {
		l = O
		h = P
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(as)
	if as == 0 {
		y = O
		goto d
	}
	l = c + 20
	h = d + 4
	goto b
v:
	U = T + 1
	az = q
D:
	aA = 1
	W = az + aA
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(aB)
	if aB != 0 {
		U = U + aA
		az = W
		goto D
	}
	y = W
	goto d
e:
	ai = D
	goto k
w:
	if e&3 == 0 {
		n = r
		k = e
		goto c
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aC)
	if aC != 0 {
		goto E
	}
	ai = r
	goto k
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aH = -2139062144
	if (16843008-z|z)&aH != aH {
		s = n
		af = k
		C = z
		goto j
	}
	ad = n
	aI = k
	aJ = z
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = aJ
	aK = 4
	aL = ad + aK
	ae = aI + aK
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aM = -2139062144
	if (16843008-A|A)&aM == aM {
		ad = aL
		aI = ae
		aJ = A
		goto F
	}
	s = aL
	af = ae
	C = A
	goto j
E:
	X = f + 2
	Y = e + 1
	if Y&3 == 0 {
		n = X
		k = Y
		goto c
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(aD)
	if aD == 0 {
		D = X
		goto e
	}
	aU = 3
	Z = f + aU
	aa = e + 2
	if aa&aU == 0 {
		n = Z
		k = aa
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aE)
	if aE == 0 {
		D = Z
		goto e
	}
	aF = 3
	ab = f + 4
	ac = e + aF
	if ac&aF == 0 {
		n = ab
		k = ac
		goto c
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aG)
	if aG == 0 {
		D = ab
		goto e
	}
	n = f + 5
	k = e + 4
	goto c
x:
	ag = af + 1
	aN = s
G:
	aO = 1
	ah = aN + aO
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aP)
	if aP != 0 {
		ag = ag + aO
		aN = ah
		goto G
	}
	D = ah
	goto e
l:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 481, 1))))
	if bc != 1 {
		goto m
	}
	bd = *I(p.Add(a, v(u(l0))+188))
	ak = Fn9782(m, c+4, c+16, E)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn44784(m, bd, ak)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto H
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < bl {
		goto I
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bn = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
I:
	if bf == 0 {
		goto m
	}
	F = 0
	G = 48
	goto g
y:
	a5 = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < a6 {
		goto J
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	a8 = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
a:
	return 0
m:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 1))))
	if bo != 1 {
		goto n
	}
	bp = Fn44785(m, g, l0+336, c+16, E)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto n
	}
	F = 1
	G = 72
	goto g
H:
	bh = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < bi {
		goto K
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bk = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
n:
	al = 1
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 485, 1))))
	if br != al {
		H = al
		goto f
	}
	bs = Fn44785(m, g, l0+408, c+16, E)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		H = al
		goto f
	}
	F = 0
	G = 96
	goto g
}
func Fn46087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, g, c, B, C, n, o, D, E, F, G i
	var d, e, H, J, K, L, N, O, P, Q, R, q, h, k, r, S i
	var T, U, V, W, s, X, Y, Z, aa, ab, ac, ad, ae, af, f, t i
	var w, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar j
	_ = T
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	y = Fn48002(m, l3, l4, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
	A = *I(p.Add(a, v(u(b))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 256, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	T = Fn50112(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
g:
	*I(p.Add(a, v(u(b))+4)) = c
	Fn46090(m, l0, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto i
	}
	ab = *I(p.Add(a, v(u(b))+12))
	ac = Fn47997(m, ab, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto j
	}
i:
	Fn46088(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+12))
	w = 0
	*I(p.Add(a, v(u(b))+12)) = w
	if t == w {
		goto k
	}
	ag = Fn47998(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9018(m, ag, 12)
	a = m.M
k:
	if l4 == 0 {
		goto l
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	m.T0[aj].(func(*base.Module, i))(m, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
l:
	m.G0 = b + 16
	return f
a:
	al = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if l4 == 0 {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	m.T0[ao].(func(*base.Module, i))(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
m:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+12))
	o = 0
	*I(p.Add(a, v(u(b))+12)) = o
	if n == o {
		goto n
	}
	D = Fn47998(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9018(m, D, 12)
	a = m.M
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, u(l0)))
	d = G
o:
	if d == F {
		goto p
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto q
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = d + 4
		goto o
	}
q:
	Fn46088(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
	goto c
f:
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
p:
	q = 0
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	if k == h {
		goto r
	}
	r = 62 - base.I32_clz((k-h)>>2)<<1
s:
	Fn46089(m, h, k, r, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
	goto c
r:
	r = q
	goto s
h:
	V = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
j:
	af = *I(p.Add(a, v(u(b))+8))
	g = af
	goto d
	goto b
}
func Fn46354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, d, y, z, A, C i
	var D, E, F, G, h, K, e, L, N, O, P, Q, R, T, U, V i
	var k, W, f, X, Y, Z, aa, ab, ac, ad, ae, af, ag, g, ah, ai i
	var aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay j
	_, _, _, _, _ = o, z, O, Z, aj
	l = m.G0
	b = l - 16
	m.G0 = b
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if aq == 0 {
		goto d
	}
	c = Fn11138(m, b+4, 101519)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	ar = *J(p.Add(a, v(u(l0))+24))
	o = Fn27204(m, l1, c, ar)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto d
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
d:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if at == 0 {
		goto e
	}
	d = Fn11138(m, b+4, 101559)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	au = *J(p.Add(a, v(u(l0))+32))
	z = Fn27204(m, l1, d, au)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(d)))
	Fn9058(m, G)
	a = m.M
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if h == 0 {
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if K == 0 {
		goto b
	}
	e = Fn11138(m, b+4, 404450)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+60))
	O = Fn27220(m, l1, e, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < U {
		goto b
	}
	V = *I(p.Add(a, u(e)))
	Fn9058(m, V)
	a = m.M
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if k == 0 {
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if W == 0 {
		goto c
	}
	f = Fn11138(m, b+4, 404434)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+64))
	Z = Fn27220(m, l1, f, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto j
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ae {
		goto c
	}
	af = *I(p.Add(a, u(f)))
	Fn9058(m, af)
	a = m.M
c:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 2))))
	if ag == 65535 {
		goto f
	}
	g = Fn11138(m, b+4, 454617)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(*H(p.Add(a, v(u(l0))+76)))
	aj = Fn46384(m, l1, g, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ao {
		goto f
	}
	ap = *I(p.Add(a, u(g)))
	Fn9058(m, ap)
	a = m.M
f:
	m.G0 = b + 16
	return
g:
	r = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto l
	}
	t = *I(p.Add(a, u(c)))
	Fn9058(m, t)
	a = m.M
l:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
a:
	return
h:
	C = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto m
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
m:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
i:
	Q = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto n
	}
	T = *I(p.Add(a, u(e)))
	Fn9058(m, T)
	a = m.M
n:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
j:
	ab = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto o
	}
	ad = *I(p.Add(a, u(f)))
	Fn9058(m, ad)
	a = m.M
o:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
k:
	al = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto p
	}
	an = *I(p.Add(a, u(g)))
	Fn9058(m, an)
	a = m.M
p:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn46961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, y, Q, R, T, l, U, h, o, z, A, n, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, af, ag, K, s, L, ah, d, ai, t, aj, ak i
	var al, w, am, an, ao, ap, aq i
	var ar, x j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ar = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = ar
	*I(p.Add(a, v(u(e))+16)) = 11027292
	l = 0
	*I(p.Add(a, v(u(e))+12)) = l
	*B(p.Add(a, v(u(e))+11)) = b(l)
	Fn46847(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if o == 0 {
		f = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = l
		goto b
	}
	A = o + 4
	n = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = n
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+D)), 0, 4)))
	if E != 0 {
		n = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn46849(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-148)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1 + af
	Fn46858(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if s == 0 {
		goto c
	}
	L = Fn46846(m, s+64, g+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if d == 0 {
		goto c
	}
	Fn46849(m, K, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	m.T0[ak].(func(*base.Module, i))(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 11027536
	w = 1
	*B(p.Add(a, v(u(d))+80)) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, v(u(d))+100))
	Fn9058(m, an)
	a = m.M
l:
	*I(p.Add(a, v(u(d))+40)) = 11027476
	ao = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < ao {
		goto m
	}
	ap = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, ap)
	a = m.M
m:
	Fn9018(m, d, 128)
	a = m.M
c:
	Fn46848(m, K, g)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(ad)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = 0
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn46985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, d, O, P, z, Q, R, T, n, U, k, q, A, C, o, D i
	var r, V, l, E, F, G, W, X, f, Y, s, Z, aa, ab, c, ac i
	var t, H, g, ad, K, w, L, ae, e, af, x, ag, ah, ai, y, aj i
	var ak, al i
	var am, h j
	_ = V
	N = m.G0
	d = N - 32
	m.G0 = d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	z = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	am = m.T0[R].(func(*base.Module, i) j)(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = am
	*I(p.Add(a, v(u(d))+16)) = 11027292
	n = 0
	*I(p.Add(a, v(u(d))+12)) = n
	*B(p.Add(a, v(u(d))+11)) = b(n)
	Fn46971(m, l0, d+16, d+12, d+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(d))+12))
	if k == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if q == 0 {
		f = n
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if A == 0 {
		f = n
		goto b
	}
	C = q + 4
	o = A
	D = C
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	V = base.B2i32(u(r) < u(k))
	if u(r) < u(k) {
		goto g
	}
	l = o
h:
	if u(r) < u(k) {
		goto i
	}
	E = 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o+E)), 0, 4)))
	if F != 0 {
		o = F
		D = l
		goto f
	}
	G = 0
	if l == C {
		f = G
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(k) < u(W) {
		f = G
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	f = X
b:
	Fn46973(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46986(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = l0 + 92
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if w == 0 {
		goto c
	}
	L = Fn46970(m, w+64, g+36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if L == w+68 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	if e == 0 {
		goto c
	}
	Fn46973(m, K, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if x == 0 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))) = b(y)
	*B(p.Add(a, v(u(e))+32)) = b(y)
	*B(p.Add(a, v(u(e))+8)) = b(y)
	*I(p.Add(a, v(u(e))+36)) = 11027416
	aj = i(*S(p.Add(a, v(u(e))+55)))
	if -1 < aj {
		goto l
	}
	ak = *I(p.Add(a, v(u(e))+44))
	Fn9058(m, ak)
	a = m.M
l:
	Fn9018(m, e, 72)
	a = m.M
c:
	Fn46972(m, K, g)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = d + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	t = 1
	*B(p.Add(a, v(u(c))+8)) = b(t)
	*J(p.Add(a, u(c))) = h
	*B(p.Add(a, v(u(c))+32)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = H
	*J(p.Add(a, v(u(c))+44)) = h
	g = c
	goto d
g:
	l = D
	goto h
i:
	E = 4
	goto j
}
func Fn46997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, y, Q, R, T, l, U, h, o, z, A, n, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, af, ag, K, s, L, ah, d, ai, t, aj, ak i
	var al, w, am, an, ao, ap, aq i
	var ar, x j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ar = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = ar
	*I(p.Add(a, v(u(e))+16)) = 11027292
	l = 0
	*I(p.Add(a, v(u(e))+12)) = l
	*B(p.Add(a, v(u(e))+11)) = b(l)
	Fn46847(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if o == 0 {
		f = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = l
		goto b
	}
	A = o + 4
	n = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = n
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+D)), 0, 4)))
	if E != 0 {
		n = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn46849(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-148)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1 + af
	Fn46858(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if s == 0 {
		goto c
	}
	L = Fn46846(m, s+64, g+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if d == 0 {
		goto c
	}
	Fn46849(m, K, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	m.T0[ak].(func(*base.Module, i))(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 11027536
	w = 1
	*B(p.Add(a, v(u(d))+80)) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, v(u(d))+100))
	Fn9058(m, an)
	a = m.M
l:
	*I(p.Add(a, v(u(d))+40)) = 11027476
	ao = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < ao {
		goto m
	}
	ap = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, ap)
	a = m.M
m:
	Fn9018(m, d, 128)
	a = m.M
c:
	Fn46848(m, K, g)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(ad)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = 0
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn47148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, D, aQ, aR, r, aS, E, aT, aU, aV, t, aW, e, f, aX, aY i
	var aZ, a0, l, K, L, o, a1, c, N, O, a2, P, Q, R, S, a3 i
	var T, U, w, V, x, W, y, a4, X, Y, Z, aa, ab, ac, a5, ad i
	var ae, af, s, q, a6, d, ag, ah, a7, ai, aj, ak, al, a8, am, an i
	var z, ao, A, ap, C, a9, aq, ar, as, at, au, av, ba, aw, ax, ay i
	var bb, az, aA, F, aB, aC, aD, G, aE, bc, bd, be, bf, bg, bh, bi i
	var bj, H, aF, g, aG, aH, aI, h, aJ, aK, aL i
	var n, bk, aM, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx j
	var by, bz, bA, bB, bC, bD, aN, aO, bE, bF j
	_, _ = bf, bi
	aP = 0
	D = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	*B(p.Add(a, v(u(l0))+8)) = b(aP)
	*I(p.Add(a, v(u(l0))+4)) = 11
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	*I(p.Add(a, v(u(l0))+12)) = l0 + 16
	aQ = Fn27221(m, l0+28, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = Fn9012(m, 60)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	base.MemoryFill(m, r, i(0), i(60))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = n
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = E
	*I(p.Add(a, v(u(l0))+48)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4))) = r + 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1464, 4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 1))))
	aV = *I(p.Add(a, v(u(l1))+v(k[19])))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 4))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = n
	*J(p.Add(a, v(u(l0))+152)) = n
	*I(p.Add(a, v(u(l0))+140)) = aV
	*B(p.Add(a, v(u(l0))+144)) = b(aU)
	*I(p.Add(a, v(u(l0))+148)) = aT
	base.MemoryFill(m, l0+184, i(0), i(44))
	t = *I(p.Add(a, v(u(l0))+24))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6244, 4)))
	*I(p.Add(a, v(u(l0))+136)) = aW
	bk = *J(p.Add(a, v(u(t))+1432))
	*J(p.Add(a, v(u(t))+1432)) = 0
	*J(p.Add(a, v(u(l0))+120)) = bk
	e = l0 + 200
	f = l0 + 152
	aX = *I(p.Add(a, v(u(t))+1024))
	Fn25558(m, aX, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = *I(p.Add(a, v(u(l0))+24))
	Fn24066(m, aZ, l0+52, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 5180, 4)))
	L = 2
	*B(p.Add(a, v(u(l0))+108)) = b(base.B2i32(K == L))
	if K != L {
		goto f
	}
	*I(p.Add(a, v(u(l))+v(k[20]))) = 1
f:
	aM = *J(p.Add(a, v(u(l))+1440))
	*J(p.Add(a, v(u(l0))+112)) = aM
	*J(p.Add(a, v(u(l))+1440)) = aM&-274878169089 | 274877906944
	g = l + i(k[21])
	o = l + 5936
	a1 = m.G0
	c = a1 - 48
	m.G0 = c
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = bm
	N = c + 24
	O = l0 + 176
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = a2
	P = c + 16
	Q = l0 + 168
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = bn
	R = c + 8
	S = l0 + 160
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = bo
	aG = l + i(k[22])
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, u(S))) = bp
	aH = l + i(k[23])
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	*J(p.Add(a, u(Q))) = bq
	aI = l + i(k[24])
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, u(O))) = a3
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bl
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = T
	U = *I(p.Add(a, v(u(f))+32))
	if U == f {
		goto g
	}
	w = U
h:
	*I(p.Add(a, v(u(c))+32)) = w
	V = *I(p.Add(a, v(u(f))+40))
	if V == f {
		goto i
	}
	x = V
j:
	*I(p.Add(a, v(u(c))+40)) = x
	W = *I(p.Add(a, v(u(f))+36))
	if W == f {
		goto k
	}
	y = W
l:
	*I(p.Add(a, v(u(c))+36)) = y
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	*I(p.Add(a, v(u(f))+44)) = a4
	X = *I(p.Add(a, v(u(g))+32))
	if X == o {
		goto m
	}
	Y = X
n:
	*I(p.Add(a, v(u(f))+32)) = Y
	Z = *I(p.Add(a, v(u(g))+36))
	if Z == o {
		goto o
	}
	aa = Z
p:
	*I(p.Add(a, v(u(f))+36)) = aa
	ab = *I(p.Add(a, v(u(g))+40))
	if ab == o {
		goto q
	}
	ac = ab
r:
	*I(p.Add(a, v(u(f))+40)) = ac
	*I(p.Add(a, v(u(g))+44)) = T
	a5 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(aI))) = a5
	br = *J(p.Add(a, u(P)))
	*J(p.Add(a, u(aH))) = br
	bs = *J(p.Add(a, u(R)))
	*J(p.Add(a, u(aG))) = bs
	bt = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(g))) = bt
	if y == c {
		goto s
	}
	ad = y
t:
	*I(p.Add(a, v(u(g))+36)) = ad
	if x == c {
		goto u
	}
	ae = x
v:
	*I(p.Add(a, v(u(g))+40)) = ae
	if w == c {
		goto w
	}
	af = w
x:
	*I(p.Add(a, v(u(g))+32)) = af
	Fn12365(m, c)
	a = m.M
	m.G0 = c + 48
	s = *I(p.Add(a, v(u(l0))+24))
	h = s + i(k[25])
	q = s + 5984
	a6 = m.G0
	d = a6 - 48
	m.G0 = d
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(e))) = bv
	ag = d + 24
	ah = l0 + 224
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = a7
	ai = d + 16
	aj = l0 + 216
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = bw
	ak = d + 8
	al = l0 + 208
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = bx
	aJ = s + i(k[26])
	by = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(al))) = by
	aK = s + i(k[27])
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
	*J(p.Add(a, u(aj))) = bz
	aL = s + i(k[28])
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	*I(p.Add(a, u(ah))) = a8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = bu
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = am
	an = *I(p.Add(a, v(u(e))+32))
	if an == e {
		goto y
	}
	z = an
z:
	*I(p.Add(a, v(u(d))+32)) = z
	ao = *I(p.Add(a, v(u(e))+40))
	if ao == e {
		goto A
	}
	A = ao
B:
	*I(p.Add(a, v(u(d))+40)) = A
	ap = *I(p.Add(a, v(u(e))+36))
	if ap == e {
		goto C
	}
	C = ap
D:
	*I(p.Add(a, v(u(d))+36)) = C
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	*I(p.Add(a, v(u(e))+44)) = a9
	aq = *I(p.Add(a, v(u(h))+32))
	if aq == q {
		goto E
	}
	ar = aq
F:
	*I(p.Add(a, v(u(e))+32)) = ar
	as = *I(p.Add(a, v(u(h))+36))
	if as == q {
		goto G
	}
	at = as
H:
	*I(p.Add(a, v(u(e))+36)) = at
	au = *I(p.Add(a, v(u(h))+40))
	if au == q {
		goto I
	}
	av = au
J:
	*I(p.Add(a, v(u(e))+40)) = av
	*I(p.Add(a, v(u(h))+44)) = am
	ba = *I(p.Add(a, u(ag)))
	*I(p.Add(a, u(aL))) = ba
	bA = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(aK))) = bA
	bB = *J(p.Add(a, u(ak)))
	*J(p.Add(a, u(aJ))) = bB
	bC = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(h))) = bC
	if C == d {
		goto K
	}
	aw = C
L:
	*I(p.Add(a, v(u(h))+36)) = aw
	if A == d {
		goto M
	}
	ax = A
N:
	*I(p.Add(a, v(u(h))+40)) = ax
	if z == d {
		goto O
	}
	ay = z
P:
	*I(p.Add(a, v(u(h))+32)) = ay
	Fn12365(m, d)
	a = m.M
	m.G0 = d + 48
	H = *I(p.Add(a, v(u(l0))+24))
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 6328, 1))) = b(aF)
	*I(p.Add(a, v(u(H))+v(k[19]))) = aF
	*I(p.Add(a, v(u(H))+1464)) = 1
	return l0
a:
	bh = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	bi = Fn47142(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto Q
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
Q:
	return 0
b:
	be = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	bf = Fn27222(m, aQ)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
c:
	bb = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if az == 0 {
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	if aA == 0 {
		goto d
	}
	F = aA
R:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	Fn9018(m, F, 32)
	a = m.M
	if aB != 0 {
		F = aB
		goto R
	}
d:
	aN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = aN
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = aN
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if aC == 0 {
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 24, 4)))
	if aD == 0 {
		goto e
	}
	G = aD
S:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	Fn9018(m, G, 32)
	a = m.M
	if aE != 0 {
		G = aE
		goto S
	}
e:
	aO = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = aO
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = aO
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if -1 < bc {
		goto T
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn9058(m, bd)
	a = m.M
T:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto b
g:
	w = c
	goto h
i:
	x = c
	goto j
k:
	y = c
	goto l
m:
	Y = f
	goto n
o:
	aa = f
	goto p
q:
	ac = f
	goto r
s:
	ad = o
	goto t
u:
	ae = o
	goto v
w:
	af = o
	goto x
y:
	z = d
	goto z
A:
	A = d
	goto B
C:
	C = d
	goto D
E:
	ar = e
	goto F
G:
	at = e
	goto H
I:
	av = e
	goto J
K:
	aw = q
	goto L
M:
	ax = q
	goto N
O:
	ay = q
	goto P
}
func Fn52583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, c, f, k, l, d, D, n, o, T, E, F, G, H, q, J i
	var K, r, s, U, L, N, O, P, t, e, w, x, y, Q, R, j i
	var V, W, g, z, S, A, h, X i
	if l4 < 1 {
		h = l1
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if C-c < l4 {
		goto f
	}
	f = c - l1
	if l4 <= f {
		goto g
	}
	k = l2 + f
	l = l3 - k
	if l3 == k {
		goto b
	}
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, c, k, l)
b:
	d = c + l
	*I(p.Add(a, v(u(l0))+4)) = d
	if f < 1 {
		h = l1
		goto a
	}
	D = l1 + l4
	if u(c) <= u(d-l4) {
		H = d
		goto h
	}
	n = l3 - (l4 + l2)
	o = l3 - l2
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+l1)), 0, 1))) = b(T)
	E = 1
	F = o + E
	G = n + E
	if u(G+l1) < u(c) {
		n = G
		o = F
		goto i
	}
	H = F + l1
h:
	*I(p.Add(a, v(u(l0))+4)) = H
	if d == D {
		goto c
	}
	q = d - D
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, d-q, l1, q)
c:
	if f == 0 {
		h = l1
		goto a
	}
	base.MemoryCopy(m, l1, l2, f)
	return l1
j:
	Fn43585(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return h
f:
	e = *I(p.Add(a, u(l0)))
	w = c - e + l4
	if w <= -1 {
		goto j
	}
	x = l1 - e
	y = C - e
	Q = y << 1
	if u(w) < u(Q) {
		goto k
	}
	R = w
l:
	if u(y) < 1073741823 {
		goto m
	}
	j = 2147483647
n:
	if j != 0 {
		goto o
	}
	g = 0
p:
	z = g + x
	if l4 == 0 {
		goto q
	}
	base.MemoryCopy(m, z, l2, l4)
q:
	S = z + l4
	A = c - l1
	if A == 0 {
		goto r
	}
	base.MemoryCopy(m, S, l1, A)
r:
	*I(p.Add(a, v(u(l0))+4)) = l1
	if x == 0 {
		goto s
	}
	base.MemoryCopy(m, g, e, x)
s:
	*I(p.Add(a, v(u(l0))+8)) = g + j
	*I(p.Add(a, v(u(l0))+4)) = S + A
	*I(p.Add(a, u(l0))) = g
	if e == 0 {
		goto t
	}
	Fn9018(m, e, y)
	a = m.M
t:
	h = z
	goto a
g:
	J = l1 + l4
	K = c - l4
	if u(c) <= u(K) {
		P = c
		goto u
	}
	r = K
	s = c
v:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(U)
	L = 1
	N = s + L
	O = r + L
	if O != c {
		r = O
		s = N
		goto v
	}
	P = N
u:
	*I(p.Add(a, v(u(l0))+4)) = P
	if c == J {
		goto e
	}
	t = c - J
	if t == 0 {
		goto e
	}
	base.MemoryCopy(m, c-t, l1, t)
e:
	if l4 == 0 {
		h = l1
		goto a
	}
	base.MemoryCopy(m, l1, l2, l4)
	return l1
o:
	V = Fn9012(m, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	g = V
	goto p
k:
	R = Q
	goto l
m:
	j = R
	goto n
d:
	return 0
}
func Fn53007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, D, E, d, F, G, H, K, L, N, O, n, P, Q, R i
	var T, U, e, o, V, q, W, g, h, l, r, s, X, Y, Z, aa i
	var f, t, ab, w, ac, ad, ae, af, ag, ah, ai, x, aj, ak, y, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, z, ax, ay, az, aA i
	var aB, aC, aD, aE, aF i
	var A, aG, aH j
	_, _, _, _, _, _ = Y, ag, al, as, aC, aE
	C = m.G0
	c = C - 304
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = Fn53318(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if A != -1 {
		goto e
	}
	d = Fn15420(m, c+20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn9639(m, d, 1523900, 47)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn54262(m, G, l0+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9639(m, K, 1540141, 108)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = m.G4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Q = Fn8117(m, N, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1553613, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = c + 160
	o = *I(p.Add(a, u(n)))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(V)
	q = o + -120
	if 89 < u(q) {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 11141184, 4)))
	g = e
	h = W
	l = 127
g:
	if l == 0 {
		goto h
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		h = h + s
		l = l + -1
		goto g
	}
c:
	Z = i(*B(p.Add(a, u(e))))
	if Z == 0 {
		goto i
	}
	aa = Fn9471(m, e, 276951)
	a = m.M
	if aa != 0 {
		goto d
	}
i:
	f = 0
j:
	t = e + f
	if 127 == f {
		goto k
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[29]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
	w = f + 1
	if w != 14 {
		f = w
		goto j
	}
d:
	ad = Fn9478(m, e)
	a = m.M
	ae = Fn9639(m, T, e, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1475708, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15195(m, c+8, d+4, c+303)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if ak < x {
		goto l
	}
	y = c + 8
m:
	al = Fn24115(m, l2, 1013, x, 1, y, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
	au = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < au {
		goto o
	}
	av = *I(p.Add(a, v(u(c))+8))
	aw = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, av, aw&2147483647)
	a = m.M
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+ax)), 0, 4))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < az {
		goto p
	}
	aA = *I(p.Add(a, v(u(d))+36))
	aB = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
p:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	aC = Fn8423(m, d+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn8075(m, d+56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
q:
	m.G0 = c + 304
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = A << 10
	goto q
b:
	return
a:
	ar = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn15421(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto b
f:
	Y = Fn9475(m, o, e, 128)
	a = m.M
	goto c
h:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(X)
	goto c
k:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ac)
	goto d
n:
	an = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ao {
		goto r
	}
	ap = *I(p.Add(a, v(u(c))+8))
	aq = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
l:
	y = aj
	goto m
}
func Fn53042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, c, t, w, x, y, h, z, f, A, C, l, D, E, F i
	var G, H, K, e, n, g, o, q, L, N, O, P, Q, R, S, T i
	var V, W, X, Y, Z, aa, ab, r, ac, ad i
	var ae j
	_, _, _, _ = A, E, L, R
	s = m.G0
	d = s - 64
	m.G0 = d
	c = Fn52812(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	base.MemoryCopy(m, w, x+40, i(140))
	y = i(*B(p.Add(a, v(u(c))+239)))
	if y != 1 {
		goto c
	}
	h = *I(p.Add(a, v(u(c))+264))
	if h == 0 {
		goto i
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6321, 1))))
	if z != 0 {
		goto c
	}
i:
	f = 0
	*B(p.Add(a, v(u(c))+239)) = b(f)
	*I(p.Add(a, v(u(c))+240)) = f
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(18426988), 4))), base.Ui32(i(1))))
c:
	Fn52818(m, c, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if l == 0 {
		goto d
	}
	if l == 1 {
		goto j
	}
	D = i(*B(p.Add(a, v(u(c))+40)))
	if D&1 == 0 {
		goto d
	}
j:
	E = Fn52900(m, c, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+v(k[19])))
	if G == 0 {
		goto e
	}
k:
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6325, 1))) = b(aa)
e:
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6324, 1))) = b(ab)
l:
	r = 149
m:
	Fn52819(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto n
	}
	m.G0 = d + 64
	return r
b:
	return 0
f:
	r = 0
	goto m
a:
	X = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto o
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto b
d:
	H = i(*B(p.Add(a, v(u(c))+225)))
	if H != 0 {
		goto g
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if u(K) < 2 {
		goto g
	}
	e = 50
p:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 1))))
	if n == 47 {
		goto h
	}
	if n == 92 {
		goto h
	}
	g = -1
	o = e + g
	if o != g {
		e = o
		goto p
	}
	q = g
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = 10876
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4))) = q + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = 20297
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*I(p.Add(a, u(d))) = 65536
	L = Fn16056(m, 1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	if l2 != 0 {
		goto r
	}
	O = i(*B(p.Add(a, v(u(l1))+1442)))
	if O&24 != 0 {
		goto s
	}
r:
	P = Fn58912(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 108 {
		goto f
	}
	R = Fn52900(m, c, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	T = *I(p.Add(a, v(u(l1))+v(k[19])))
	if T != 0 {
		goto k
	}
	goto e
h:
	q = e
	goto q
s:
	Fn57027(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn58908(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
o:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, e, c, x, U, g, V, y, z, l, n, W, s, X, A, o i
	var d, Y, C, Z, aa, D, E, G, ab, ac, h, ad, k, q, H, K i
	var t, ae, L, r, N, af, w, ag, O, ah, P, Q i
	var ai, aj j
	var R, S f
	T = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	d = Fn9012(m, 20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	C = 0
	*I(p.Add(a, u(d))) = C
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ai
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = Z
	R = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aa = *I(p.Add(a, v(u(l1))+12))
	S = base.F32_convert_i32_u(aa + 1)
	if c == C {
		goto i
	}
	if base.F32_lt(base.F32_mul(R, base.F32_convert_i32_u(c)), S) == 0 {
		k = c
		q = o
		goto b
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(S, R)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn53794(m, l1, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto m
	}
	k = h
	q = (h + -1) & e
b:
	H = *I(p.Add(a, u(l1)))
	K = H + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if t != 0 {
		goto n
	}
	ae = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = ae
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(K))) = l1 + 8
	L = *I(p.Add(a, u(d)))
	if L == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = k + -1
	if k&N != 0 {
		goto o
	}
	w = r & N
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+w<<2)), 0, 4))) = d
d:
	O = 1
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ah + O
	P = d
	Q = O
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = P
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto q
	}
	g = (c + -1) & e
f:
	V = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	l = z
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto s
	}
	if 1 < u(x) {
		goto t
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
u:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto r
	}
	o = g
	goto a
q:
	if u(e) < u(c) {
		g = e
		goto f
	}
	U = base.I32_rem_u_s(e, c&255)
	g = U
	goto f
s:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	if X != e {
		goto u
	}
	P = l
	Q = 0
	goto p
t:
	if u(n) < u(c) {
		s = n
		goto g
	}
	W = base.I32_rem_u_s(n, c)
	s = W
	goto g
c:
	return
l:
	ac = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = T
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
j:
	G = D
	goto k
m:
	if !(u(h) <= u(e)) {
		k = h
		q = e
		goto b
	}
	ad = base.I32_rem_u_s(e, h)
	k = h
	q = ad
	goto b
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(d))) = ag
	*I(p.Add(a, u(t))) = d
	goto d
o:
	if u(r) < u(k) {
		w = r
		goto e
	}
	af = base.I32_rem_u_s(r, k)
	w = af
	goto e
}
func Fn53713(m *base.Module, l0 int32) {
	a := m.M
	var H, b, K, L, N, O, P, Q, R, o, e, q, S, T, V, W i
	var r, s, t, c, h, w, l, x, X, d, y, Y, Z, aa, z, ab i
	var A, n, ac, C, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, f i
	var D, E, g, F, G i
	var ao j
	_, _ = Z, aj
	H = m.G0
	b = H - 16
	m.G0 = b
	Fn53150(m, l0+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn53150(m, l0+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn53150(m, l0+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn53150(m, l0+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn53150(m, l0+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn57691(m, l0+196)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 8))) = 0
	Fn53150(m, l0+8816)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9012, 4)))
	if o == 0 {
		goto b
	}
	e = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	S = i(*B(p.Add(a, v(u(e))+21)))
	if S == 5 {
		goto d
	}
	Fn53709(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	if q != 0 {
		e = q
		goto c
	}
b:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9112, 4)))
	Fn9058(m, V)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1464
	*I(p.Add(a, v(u(b))+8)) = 513838
	ao = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ao
	Fn52839(m, l0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+224))
	if r == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+232))
	t = s + r*12
	h = t + -12
	l = t
	c = h
	w = l
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x == 0 {
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4)))
	d = X + 244
	y = x
h:
	Fn57691(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	Z = Fn58607(m, d+-132)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = y + -1
	if z != 0 {
		d = d + 264
		y = z
		goto h
	}
g:
	Fn53703(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = c + -12
	if u(s) <= u(A) {
		h = A
		l = c
		c = h
		w = l
		goto f
	}
e:
	n = 8900
i:
	Fn57691(m, l0+n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = n + 4
	if C != 8912 {
		n = C
		goto i
	}
	ad = *I(p.Add(a, v(u(l0))+232))
	Fn9058(m, ad)
	a = m.M
	ae = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ae))
	af = base.AtomicLoad32_8u(m, l0, i(28))
	if af != 1 {
		goto j
	}
	ag = 0
	base.AtomicStore32_8(m, l0, i(28), ag)
	ah = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = ak + 1
j:
	Fn53150(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+252))
	Fn53861(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+252))
	if f == 0 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	E = 0
	*I(p.Add(a, v(u(f))+40)) = E
	if D == E {
		goto l
	}
	Fn9058(m, D+-16)
	a = m.M
l:
	Fn9058(m, f)
	a = m.M
k:
	g = *I(p.Add(a, v(u(l0))+256))
	if g == 0 {
		goto m
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	G = 0
	*I(p.Add(a, v(u(g))+40)) = G
	if F == G {
		goto n
	}
	Fn9058(m, F+-16)
	a = m.M
n:
	Fn9058(m, g)
	a = m.M
m:
	m.G0 = b + 16
	return
a:
	return
}
func Fn53932(m *base.Module, l0 int32) {
	a := m.M
	var O, b, P, d, Q, n, R, T, V, W, X, z, A, Y, Z, aa i
	var ab, ac, e, ad, o, q, r, h, C, ae, af, ag, ah, ai, aj, c i
	var s, ak, t, D, w, f, x, g, E, F, G, H, k, l, K, L i
	var al, N, y, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA i
	var aB, aC, aD, aE j
	_ = ad
	O = m.G0
	b = O - 32
	m.G0 = b
	P = Fn9478(m, l0)
	a = m.M
	d = Fn9782(m, b+16, l0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	n = Fn7953(m, d, 11153132, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = 0
	z = 8
	A = n + z
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aC
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto f
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
f:
	ac = *I(p.Add(a, v(u(b))+4))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	ad = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	o = e
h:
	q = *I(p.Add(a, u(b)))
	if e < 0 {
		goto i
	}
	r = b
j:
	h = 0
k:
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(4), 4)))))
	if u(h) < u(af) {
		goto l
	}
	if -1 < e {
		goto m
	}
	ag = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, ag&2147483647)
	a = m.M
m:
	m.G0 = b + 32
	return
e:
	T = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < V {
		goto n
	}
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
d:
	return
g:
	o = ac
	goto h
i:
	r = q
	goto j
a:
	az = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if -1 < e {
		goto o
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9018(m, q, aA&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto d
l:
	ah = *I(p.Add(a, v(u(C))+40))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+h<<2)), 0, 4)))
	c = aj
b:
	if c == 0 {
		goto p
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 1))))
	if ak != 0 {
		c = s
		goto b
	}
	t = *I(p.Add(a, v(u(c))+20))
	if o != 0 {
		goto q
	}
	N = 0
r:
	if N != 0 {
		c = s
		goto b
	}
	y = Fn9646(m, b+16, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn54129(m, y, 0, b+28)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto s
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < at {
		goto t
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	av = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, au, av&2147483647)
	a = m.M
t:
	if an != 0 {
		goto u
	}
	Fn58989(m, 1433716, 505635, 2008)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = h + 1
	goto k
q:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if D != 0 {
		goto v
	}
	K = t
	L = 0
w:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	N = L - al
	goto r
v:
	w = r + 1
	f = t
	x = o + -1
	g = D
x:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if g&255 != E {
		k = f
		l = g
		goto c
	}
	if E == 0 {
		k = f
		l = g
		goto c
	}
	if x == 0 {
		k = f
		l = g
		goto c
	}
	F = 1
	G = f + F
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if H != 0 {
		w = w + F
		f = G
		x = x + -1
		g = H
		goto x
	}
	k = G
	l = 0
c:
	K = k
	L = l & 255
	goto w
s:
	ap = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aq {
		goto y
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ar, as&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
u:
	Fn53842(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn53918(m, c, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = s
	goto b
}
func Fn54228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var J, f, e, K, s, L, N, O, P, Q, R, T, V, t, w, W i
	var h, x, k, d, l, y, z, A, n, X, Y, o, q, c, Z, r i
	var aa, C, D, g, ab, ac, E, ad, ae, af, ag, ah, ai, F, aj, ak i
	var al, G, am, an, ao, ap, aq, ar, H, as, at i
	var au, av j
	_, _, _, _ = Z, ab, af, ao
	J = m.G0
	f = J - 16
	m.G0 = f
	e = Fn9646(m, f, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = Fn54129(m, e, 0, f+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto e
	}
	T = *I(p.Add(a, u(e)))
	V = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, V&2147483647)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	if l1 != 0 {
		k = l1
		d = l2
		goto f
	}
	t = 47
	w = Fn9470(m, l0, t)
	a = m.M
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if W == t {
		goto g
	}
	h = 0
h:
	if h != 0 {
		goto i
	}
	x = 0
j:
	k = l0
	d = x
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	z = d + l4
	A = (z + 9) & -8
	av = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(y)+base.I64_extend_i32_u(A)) <= v(av) {
		o = l
		q = y
		goto c
	}
	n = Fn59052(m, l7, z+2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n != 0 {
		goto k
	}
	c = 0
l:
	Z = base.B2i32(d == 0)
	if d == 0 {
		goto m
	}
	base.MemoryCopy(m, c, k, d)
m:
	r = c + d
	aa = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aa)
	C = 1
	D = r + C
	g = l4 + C
	ab = base.B2i32(g == 0)
	if g == 0 {
		goto n
	}
	base.MemoryCopy(m, D, l3, g)
n:
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	switch ac + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
q:
	if s != 0 {
		goto b
	}
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+384)), 0, 4)))
	H = 0
	as = Fn54127(m, ar, l6, c, 1, H, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, u(l5))) = as
b:
	m.G0 = f + 16
	return c
d:
	N = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto r
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
a:
	return 0
g:
	h = w
	goto h
i:
	x = h - l0
	goto j
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + A
	c = o + q
	goto l
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = n
	q = Y
	goto c
o:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 48, 4)))
	ao = m.T0[an].(func(*base.Module, i, i) i)(m, G, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
p:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, E, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if s != 0 {
		goto s
	}
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	F = 0
	aj = Fn54127(m, ai, l6, c, 1, F, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, u(l5))) = aj
s:
	if d == 0 {
		goto t
	}
	base.MemoryCopy(m, c, k, d)
t:
	al = 47
	*B(p.Add(a, u(r))) = b(al)
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, D, l3, g)
	goto b
}
func Fn54502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, z, A, C, g, b, h, l, n, c, o, d, q, D, E i
	var F, r, G, H, s, K, L, N, t, O, w, P, Q, R, S, T i
	var U, V, W, X, Y, Z i
	var e, f j
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	y = i(*B(p.Add(a, u(l0))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if x|y|z|A != 0 {
		goto b
	}
	C = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u((C-g)&l1)), 4, 4)))
	h = 24
	l = 65280
	n = 8
	c = b<<(uint(h)%32) | b&l<<(uint(n)%32) | (i(u(b)>>(uint(n)%32))&l | i(u(b)>>(uint(h)%32)))
	o = g + -1
	d = o & l1
	if 37 < u(d) {
		goto c
	}
	if c != -1 {
		goto d
	}
c:
	q = l0 + 4
	if u(o&q) <= 37 {
		goto e
	}
	Fn57541(m, q, c, 4, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn57541(m, l0+8, d, 2, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, k[33]))
	r = l0 + 10
	if u((F+-1)&r) <= 37 {
		goto f
	}
	Fn57541(m, r, c, 4, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn57541(m, l0+14, d, 2, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	s = base.I32_wrap_i64(e)
	if 163208757247 < v(e) {
		goto g
	}
	if s != -1 {
		goto h
	}
g:
	K = *I(p.Add(a, k[33]))
	if u((K+-1)&l1) <= 37 {
		goto i
	}
	Fn57541(m, l1, s, 4, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn57541(m, l1+4, base.I32_wrap_i64(j(v(e)>>32)), 2, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *J(p.Add(a, k[34]))
	t = base.I32_wrap_i64(f)
	if 163208757247 < v(f) {
		goto j
	}
	if t != -1 {
		goto k
	}
j:
	O = *I(p.Add(a, k[33]))
	w = l1 + 6
	if u((O+-1)&w) <= 37 {
		goto l
	}
	Fn57541(m, w, t, 4, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn57541(m, l1+10, base.I32_wrap_i64(j(v(f)>>32)), 2, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn57541(m, l0, 1, 4, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
l:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1085617, 504351, 57)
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
}
func Fn54753(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, P, A, g, Q, R, S, T, h, B, k, V, W, l, n i
	var d, o, C, q, X, Y, r, s, c, D, t, E, F, Z, aa, ab i
	var w, G, x, e, ac, ad, ae, f, af, ag, ah, ai, aj, H, ak, al i
	var am, K, an, ao, L, y, ap, aq, N, ar i
	var O, as, at, au j
	_, _ = ak, an
	z = 0
	b = Fn59055(m, z, 1024, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	A = b + 16
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	g = b + 24
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = Q
	*I(p.Add(a, u(A))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	S = R + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(S))
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if T != 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	as = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(B)+16) <= v(as) {
		l = B
		n = h
		goto b
	}
	k = Fn59052(m, b, 16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	d = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	*I(p.Add(a, u(d))) = l0
	o = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	at = j(*U(p.Add(a, v(u(o))+28)))
	if v(base.I64_extend_i32_u(C)+16) <= v(at) {
		r = o
		s = C
		goto c
	}
	q = Fn59052(m, b, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	c = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 23251
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	*I(p.Add(a, v(u(c))+8)) = 23252
	D = 23253
	*I(p.Add(a, u(c))) = D
	t = *I(p.Add(a, v(u(b))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	au = j(*U(p.Add(a, v(u(t))+28)))
	if v(base.I64_extend_i32_u(E)+24) <= v(au) {
		w = t
		G = D
		x = E
		goto j
	}
	F = Fn59052(m, b, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	ab = *I(p.Add(a, u(c)))
	w = F
	G = ab
	x = aa
j:
	e = w + x
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 17179869184
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = x + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 8
	*I(p.Add(a, u(e))) = c
	ac = m.T0[G].(func(*base.Module, i, i) i)(m, c, 32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e
	*I(p.Add(a, v(u(e))+4)) = ac
	ae = *I(p.Add(a, u(c)))
	f = m.T0[ae].(func(*base.Module, i, i) i)(m, c, 20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 8
	*I(p.Add(a, u(f))) = c
	*J(p.Add(a, v(u(f))+8)) = 17179869184
	ag = *I(p.Add(a, u(c)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, c, 32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = f
	*I(p.Add(a, v(u(f))+4)) = ah
	aj = *I(p.Add(a, v(u(d))+4))
	H = 0
	ak = Fn54754(m, aj, H, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(d))+8))
	K = 0
	an = Fn54754(m, am, K, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+316))
	if L == 0 {
		goto k
	}
	y = L
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn54755(m, d, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	if N != 0 {
		y = N
		goto l
	}
k:
	return d
a:
	return 0
e:
	Fn58989(m, 203242, 505868, 2527)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + 16
	d = n + l
	goto g
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = W
	n = k
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = s + 16
	c = r + s
	goto i
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = q
	s = Y
	goto c
}
func Fn55465(m *base.Module) {
	a := m.M
	var k, b, l, n, c, o, q, r, s, t, w, x, e, y, z, A i
	var B, C, f, D, E, F, G, H, d, J, K, L, g, N, O, P i
	var Q, R, T, U, V, h, W, X, Y, Z, aa, ab i
	var ac, ad j
	k = m.G0
	b = k - 32
	m.G0 = b
	l = Fn57620(m, 1089394)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto d
	}
	c = Fn9646(m, b+20, 11162480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn55447(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto e
	}
	Fn55464(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11162780
	*I(p.Add(a, v(u(b))+12)) = 23428
	*I(p.Add(a, v(u(b))+4)) = 23429
	Fn55469(m, 11162352, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 23428
	w = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = 11162780
	x = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = 23430
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if e == 0 {
		goto f
	}
	m.T0[e].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
f:
	Fn55469(m, 11162384, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 23428
	B = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = 11162780
	C = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = 23431
	f = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if f == 0 {
		goto h
	}
	m.T0[f].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
h:
	Fn55469(m, 11162320, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn55469(m, 11162448, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn55445(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 1
	Fn55471(m, d, d, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(b))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if h == 0 {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+4))
	m.T0[h].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto k
	}
j:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Z {
		goto d
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
d:
	m.G0 = b + 32
	return
b:
	return
c:
	Q = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < R {
		goto l
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
a:
	K = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if g == 0 {
		goto m
	}
	N = *I(p.Add(a, v(u(b))+4))
	m.T0[g].(func(*base.Module, i))(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
g:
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
n:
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
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, y, z, h, A, C, D, E, l, F, G, n, o, H i
	var J, K, d, L, q, N, O, P, Q, r, R, S, f, e, T, c i
	var V, W, s, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, t, g, al, am, an, ao, ap, aq, ar, as i
	var at j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, A, D, J, O, Q, S, V, Y, aa, ac, ae, ag, ai, am, ap
	_ = ar
	w = m.G0
	b = w - 768
	m.G0 = b
	if l4 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l4
	x = Fn9423(m, b+192, 576, 544893, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if F != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+v(k[35]))) = 512
	n = 0
g:
	o = Fn55497(m, l1, b+192, l5, n&1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l1))+v(k[35]))) = l
c:
	m.G0 = b + 768
	return o
e:
	if l3 == 0 {
		goto i
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l3
	*I(p.Add(a, v(u(b))+20)) = l2
	if z != 0 {
		goto j
	}
	h = 917774
k:
	*I(p.Add(a, v(u(b))+16)) = h
	A = Fn9423(m, b+192, 576, 544754, b+16)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto d
	}
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	D = Fn9423(m, b+192, 576, 544914, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
j:
	h = 835893
	goto k
f:
	G = i(*B(p.Add(a, v(u(l0))+8)))
	n = G
	goto g
h:
	*I(p.Add(a, v(u(l1))+v(k[35]))) = l
	K = i(*B(p.Add(a, v(u(l0))+9)))
	if K != 1 {
		goto c
	}
	d = l1 + 3128
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if L&15 != 0 {
		goto l
	}
	q = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if N == q {
		goto m
	}
l:
	O = Fn9547(m, d, 0)
	a = m.M
m:
	P = *I(p.Add(a, v(u(l1))+v(k[36])))
	Q = Fn9550(m, d)
	a = m.M
	if P != 0 {
		goto c
	}
	r = 0
	Fn52178(m, 1317, r, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	e = Fn52838(m, b+40, 3, 11977)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	c = e + 4
	V = Fn9639(m, c, 1516073, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	s = b + 192
	X = Fn9478(m, s)
	a = m.M
	Y = Fn9639(m, c, s, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = Fn9639(m, c, 1542108, 7)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn8123(m, c, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn9639(m, c, 1545920, 7)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn8117(m, c, 1317)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn9639(m, c, 1550077, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if f != 0 {
		goto n
	}
	g = 9359917
o:
	al = Fn9478(m, g)
	a = m.M
	am = Fn9639(m, c, g, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ar = Fn59015(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
b:
	ao = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = Fn59015(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
n:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if ak == 3 {
		goto p
	}
	t = 9359917
q:
	g = t
	goto o
p:
	t = f + 76
	goto q
}
func Fn55659(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, K, c, L, N, o, O, q, r, s, t, P, w, l, x, Q i
	var R, T, V, y, W, n, X, Y, z, A, Z, aa, C, ab, D, E i
	var ac, ad, ae, af, ag, ah, F, G, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, e, aB, aC, aD, d i
	var f i
	var aE, aF, aG j
	_ = Z
	g = 0
	K = m.G0
	c = K - 4128
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if L == g {
		d = g
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if u(N+-5) < 2 {
		d = g
		goto a
	}
	f = c + i(k[37])
	o = *I(p.Add(a, v(u(l0))+40))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[38]))), 0, 1))))
	q = i(u(o)>>6) & 15
	if q != 0 {
		goto e
	}
	r = 16384
f:
	s = r & 130560
	t = O<<16&-131072 | s
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = i(u(o)>>1) & 15
	if w != 0 {
		goto g
	}
	l = t & 16645632
	x = s
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(l)
	Q = i(u(l) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[38]))), 0, 1))) = b(Q)
	*I(p.Add(a, u(f))) = x | P&-131072
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	if R&2 != 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(T<<1) <= u(V) {
		goto j
	}
i:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))) = b(y)
	d = y
a:
	m.G0 = c + 4128
	return d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	Fn55634(m, l0, c+40)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	n = 0
	X = *I(p.Add(a, v(u(c))+40))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if Y < n {
		goto k
	}
	z = c + 40
l:
	A = 0
	Z = Fn57622(m, z, c+56, A, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	C = 0
	*B(p.Add(a, v(u(l0))+45)) = b(C)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if ab == C {
		e = n
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+52))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4080, 4)))
	if D == E {
		e = n
		goto c
	}
	Fn7986(m, c+28, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn7985(m, c+16, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(c))+28))
	af = i(*S(p.Add(a, v(u(c))+39)))
	ag = *I(p.Add(a, v(u(c))+16))
	ah = i(*S(p.Add(a, v(u(c))+27)))
	*I(p.Add(a, u(c))) = 367315
	if ah < 0 {
		goto m
	}
	F = c + 16
n:
	*I(p.Add(a, v(u(c))+8)) = F
	if af < 0 {
		goto o
	}
	G = c + 28
p:
	*I(p.Add(a, v(u(c))+4)) = G
	Fn52178(m, 3868, 0, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
	av = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < av {
		goto r
	}
	aw = *I(p.Add(a, v(u(c))+16))
	ax = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
r:
	ay = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < ay {
		goto s
	}
	az = *I(p.Add(a, v(u(c))+28))
	aA = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, az, aA&2147483647)
	a = m.M
s:
	e = 3868
c:
	aB = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < aB {
		d = e
		goto a
	}
	aC = *I(p.Add(a, v(u(c))+40))
	aD = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
	d = e
	goto a
e:
	r = i(512) << (uint(q) % 32)
	goto f
g:
	l = t | 131072
	x = i(512) << (uint(w) % 32) & 130048
	goto h
b:
	ar = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < as {
		goto t
	}
	at = *I(p.Add(a, v(u(c))+40))
	au = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, at, au&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
k:
	z = X
	goto l
d:
	an = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < ao {
		goto u
	}
	ap = *I(p.Add(a, v(u(c))+28))
	aq = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
m:
	F = ag
	goto n
o:
	G = ae
	goto p
q:
	aj = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ak {
		goto v
	}
	al = *I(p.Add(a, v(u(c))+16))
	am = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, al, am&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto d
}
func Fn55855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, q, C, aC, N, r, ae, s, aD, O, aE, D, af, ag, ah, ai i
	var P, E, aj, ak, Q, R, t, l, F, aF, al, G, aG, U, w, am i
	var x, aH, V, aI, W, an, c, d, ao, X, ap, aq, g, h, f, ar i
	var H, aJ, as, at, au, aK, e, n, J, Y, av, aL, aw, K, aM, y i
	var z, ax, o, aN, Z, aO, A, ay, aP, aa, az, ab, ac, ad, L i
	var aA j
	aB = m.G0
	q = aB - 32
	m.G0 = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2+i(k[39]))), 0, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aC != 34 {
		goto b
	}
	N = 0
	r = C
n:
	ae = r + 1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	if 91 < s {
		goto o
	}
	if s == 34 {
		goto p
	}
	if s == 39 {
		goto b
	}
	if s != 44 {
		O = ae
		goto c
	}
b:
	aE = Fn9478(m, C)
	a = m.M
	D = aE
q:
	af = 211184
	if l3 != -2 {
		goto r
	}
	g = 0
	h = D
	f = af
a:
	ar = Fn9478(m, f)
	a = m.M
	H = ar + h
	if u(H) < u(ar) {
		L = 2
		goto d
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(H) <= u(aJ) {
		goto s
	}
	as = 1
	at = -1
	if at < H {
		goto t
	}
	au = at
u:
	*I(p.Add(a, u(l0))) = au
	L = as
d:
	m.G0 = q + 32
	return L
p:
	D = N
	goto q
c:
	N = N + 1
	r = O
	goto n
o:
	if s != 92 {
		O = ae
		goto c
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	if aD != 92 {
		goto b
	}
	O = r + 2
	goto c
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = C
	ag = 1
	ah = i(*T(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	aA = j(1) << (uint(base.I64_extend_i32_u(ah)) % 64)
	if aA&7871717369 != 0 {
		X = ag
		goto k
	}
	ai = 0
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah+i(k[40]))), 0, 1))))
	if aA&524288 == 0 {
		goto v
	}
	E = ai - P
w:
	aj = 53 - P
	ak = 16
	if aj < ak {
		goto x
	}
	Q = ak
y:
	if Q <= E {
		X = ag
		goto k
	}
	R = E<<2 + 11166800
	t = E
	l = 1
	F = D
z:
	if t == 1 {
		c = l
		d = F
		goto e
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(P+11166544+t)), 0, 1))))
	if t != aF {
		c = l
		d = F
		goto e
	}
	if l != 5 {
		goto A
	}
	X = 1
k:
	ap = X
	aq = D
B:
	g = ap
	h = aq
	f = 184342
	goto a
v:
	E = ai
	goto w
x:
	Q = aj
	goto y
C:
	switch c {
	default:
		g = c
		h = d
		f = af
		goto a
	case 1:
		ap = c
		aq = d
		goto B
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	}
e:
	ao = t + 1
	if Q != ao {
		R = R + 4
		t = ao
		l = c
		F = d
		goto z
	}
	goto C
A:
	al = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+l<<(uint(al)%32))), 0, 4))) = G
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aG != 34 {
		goto f
	}
	U = 0
	w = G
H:
	am = w + 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	if 91 < x {
		goto I
	}
	if x == 34 {
		goto J
	}
	if x == 39 {
		goto f
	}
	if x != 44 {
		V = am
		goto g
	}
f:
	aI = Fn9478(m, G)
	a = m.M
	W = aI
K:
	an = W + F
	if u(an) < u(W) {
		L = al
		goto d
	}
	c = l + 1
	d = an
	goto e
J:
	W = U
	goto K
g:
	U = U + 1
	w = V
	goto H
I:
	if x != 92 {
		V = am
		goto g
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if aH != 92 {
		goto f
	}
	V = w + 2
	goto g
G:
	g = c
	h = d
	f = 179218
	goto a
F:
	g = c
	h = d
	f = 179278
	goto a
E:
	g = c
	h = d
	f = 179332
	goto a
D:
	g = c
	h = d
	f = 182740
	goto a
s:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = aK
	n = 0
	J = f
L:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(Y)
	if Y == 37 {
		goto M
	}
	av = 1
	if Y != 0 {
		ab = av
		ac = n
		ad = av
		goto h
	}
	L = 0
	goto d
t:
	au = H << (uint(as) % 32)
	goto u
h:
	e = e + ab
	n = ac
	J = J + ad
	goto L
M:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1, 1))))
	if aL != 115 {
		goto l
	}
	if g <= n {
		goto l
	}
	aw = 2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q+n<<(uint(aw)%32))), 0, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aM != 34 {
		goto i
	}
	y = 0
	z = K
N:
	ax = z + 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
	if 91 < o {
		goto O
	}
	if o == 34 {
		goto P
	}
	if o == 39 {
		goto i
	}
	if o != 44 {
		Z = ax
		goto j
	}
i:
	if e == 0 {
		goto Q
	}
	A = 0
R:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 1))) = b(ay)
	if ay != 0 {
		A = A + 1
		goto R
	}
	aa = A + 0
m:
	ab = aa
	ac = n + 1
	ad = aw
	goto h
l:
	az = 1
	ab = az
	ac = n
	ad = az
	goto h
P:
	if e == 0 {
		goto S
	}
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 1))) = b(aO)
S:
	aa = y
	goto m
j:
	if e == 0 {
		goto T
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 1))) = b(o)
T:
	y = y + 1
	z = Z
	goto N
O:
	if o != 92 {
		Z = ax
		goto j
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 2, 1))))
	if aN != 92 {
		goto i
	}
	Z = z + 2
	goto j
Q:
	aP = Fn9478(m, K)
	a = m.M
	aa = aP
	goto m
}
func Fn56200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, c, x, d, y, e, z, f, A, g, B, C, D, h, E i
	var j, F, k, G, l, H, n, J, K, o, q, r, L, s, N, t i
	var O, P, Q, R i
	w = m.G0
	b = w - 128
	m.G0 = b
	if 53 < l0 {
		goto d
	}
	switch l0 + -34 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3, 4, 6, 7, 9, 10, 12, 14:
		goto c
	case 5:
		goto g
	case 8:
		goto h
	case 11:
		goto i
	case 13:
		goto j
	case 15:
		goto k
	default:
	}
	switch l0 + -12 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	case 5:
		goto p
	case 8:
		goto q
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 213836
	*I(p.Add(a, u(b))) = l0
	Fn52178(m, 1030, 0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	Fn52178(m, 1032, 0, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
s:
	if l0 == 1500 {
		goto r
	}
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = l1
	Fn52178(m, 1813, 0, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
t:
	t = 0
	Fn52178(m, 1416, t, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	s = 0
	Fn52178(m, 1138, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if o == 65536 {
		r = 16383
		goto u
	}
	if l2&1 != 0 {
		goto v
	}
	q = -137
w:
	r = i(u(o+q) >> 1)
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = r
	Fn52178(m, 1118, 0, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = l1
	Fn52178(m, 1034, 0, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
x:
	n = 0
	Fn52178(m, 1713, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	l = 0
	Fn52178(m, 1206, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	k = 0
	Fn52178(m, 1637, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
y:
	if l2&32 != 0 {
		goto z
	}
	j = 767
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = j
	Fn52178(m, 1709, 0, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
B:
	h = 0
	Fn52178(m, 1878, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l1
	Fn52178(m, 3675, 0, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l1
	Fn52178(m, 1114, 0, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
m:
	g = 0
	Fn52178(m, 1041, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	f = 0
	Fn52178(m, 1317, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	e = 0
	Fn52178(m, 1205, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
p:
	d = 0
	Fn52178(m, 1213, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
q:
	c = 0
	Fn52178(m, 1412, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	switch l0 + -54 {
	case 0:
		goto y
	case 1:
		goto c
	case 2:
		goto x
	default:
	}
	switch l0 + -63 {
	case 0:
		goto B
	case 1:
		goto t
	default:
		goto s
	}
a:
	return
z:
	j = 3072
	goto A
v:
	q = -132
	goto w
}
func Fn56290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, Q, F, R, aE, aF, T, aG, aH, j, aI, aJ, aK, U, aL, aM i
	var k, aN, aO, l, aP, V, aQ, n, aR, W, aS, c, aT, d, X, Y i
	var Z, o, aa, aU, aV, aW, aX, aY, ab, aZ, ac, ad, ae, G, b, H i
	var J, K, L, N, af, ag, a0, a1, ah, a2, a3, q, a4, a5, a6, ai i
	var a7, a8, r, a9, ba, s, bb, aj, bc, t, bd, ak, be, e, bf, f i
	var al, am, an, w, ao, O, x, P, bg, ap, aq, bh, bi, ar, bj, bk i
	var y, bl, bm, bn, as, bo, bp, z, bq, br, A, bs, at, bt, B, bu i
	var au, bv, g, bw, h, av, aw, ax, C, ay, az, aA, aB, aC, aD, D i
	_, _, _, _, _, _ = aP, aR, bb, bd, bs, bu
	E = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		D = E
		goto b
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	ab = l0 + 8
	Fn56289(m, l0, l0+4, ab)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = l0 + 12
	if ac == l1 {
		D = E
		goto b
	}
	ad = 0
	G = ab
	H = ac
	K = ad
	N = ad
	ae = G
	b = H
	J = K
	L = N
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+-48)), 0, 4)))
	ah = ag + a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 20, 4)))
	q = m.T0[a3].(func(*base.Module, i) i)(m, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+-48)), 0, 4)))
	ai = af + a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 20, 4)))
	r = m.T0[a8].(func(*base.Module, i) i)(m, ai)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	bb = base.B2i32(s < 0)
	if s < 0 {
		goto l
	}
	aj = q
m:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	bd = base.B2i32(t < 0)
	if t < 0 {
		goto n
	}
	ak = r
o:
	be = *I(p.Add(a, v(u(r))+4))
	if t < 0 {
		goto p
	}
	e = t
q:
	bf = *I(p.Add(a, v(u(q))+4))
	if s < 0 {
		goto r
	}
	f = s
s:
	if u(e) < u(f) {
		goto t
	}
	al = f
u:
	am = Fn9463(m, aj, ak, al)
	a = m.M
	if am != 0 {
		w = am
		goto c
	}
	if f == e {
		w = 0
		goto c
	}
	if u(f) < u(e) {
		goto v
	}
	an = 1
w:
	w = an
c:
	ao = 0
	if -1 < base.I32_extend8_s(base.B2i32(ao < w)-base.B2i32(w < ao)) {
		aB = L
		goto d
	}
	O = *I(p.Add(a, u(b)))
	x = J
x:
	P = l0 + x
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+12)), 0, 4))) = bg
	if x != -8 {
		goto y
	}
	az = l0
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = O
	aA = L + 1
	if aA != 8 {
		aB = aA
		goto d
	}
	return base.B2i32(b+4 == l1)
b:
	return D
j:
	Fn56288(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return 1
i:
	Fn56287(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return 1
h:
	Fn56289(m, l0, l0+4, l1+-4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return 1
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = l1 + -4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+-48)), 0, 4)))
	T = R + aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	j = m.T0[aH].(func(*base.Module, i) i)(m, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+-48)), 0, 4)))
	U = Q + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 20, 4)))
	k = m.T0[aM].(func(*base.Module, i) i)(m, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	aP = base.B2i32(l < 0)
	if l < 0 {
		goto A
	}
	V = j
B:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	aR = base.B2i32(n < 0)
	if n < 0 {
		goto C
	}
	W = k
D:
	aS = *I(p.Add(a, v(u(k))+4))
	if n < 0 {
		goto E
	}
	c = n
F:
	aT = *I(p.Add(a, v(u(j))+4))
	if l < 0 {
		goto G
	}
	d = l
H:
	if u(c) < u(d) {
		goto I
	}
	X = d
J:
	Y = Fn9463(m, V, W, X)
	a = m.M
	if Y != 0 {
		o = Y
		goto e
	}
	if d == c {
		o = 0
		goto e
	}
	if u(d) < u(c) {
		goto K
	}
	Z = 1
L:
	o = Z
e:
	aa = 0
	if -1 < base.I32_extend8_s(base.B2i32(aa < o)-base.B2i32(o < aa)) {
		D = E
		goto b
	}
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(l0))) = aV
	*I(p.Add(a, u(F))) = aU
	return 1
a:
	return 0
A:
	V = aO
	goto B
C:
	W = aQ
	goto D
E:
	c = aS
	goto F
G:
	d = aT
	goto H
I:
	X = c
	goto J
K:
	Z = -1
	goto L
M:
	D = 1
	goto b
d:
	aC = 4
	aD = b + aC
	if aD != l1 {
		G = b
		H = aD
		K = J + aC
		N = aB
		ae = G
		b = H
		J = K
		L = N
		goto k
	}
	goto M
l:
	aj = ba
	goto m
n:
	ak = bc
	goto o
p:
	e = be
	goto q
r:
	f = bf
	goto s
t:
	al = e
	goto u
v:
	an = -1
	goto w
N:
	az = l0 + aq + 12
	goto z
y:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P+4)), 0, 4)))
	aq = x + -4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh+-48)), 0, 4)))
	ar = O + bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	y = m.T0[bk].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm+-48)), 0, 4)))
	as = ap + bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	z = m.T0[bp].(func(*base.Module, i) i)(m, as)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	bs = base.B2i32(A < 0)
	if A < 0 {
		goto O
	}
	at = y
P:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	bu = base.B2i32(B < 0)
	if B < 0 {
		goto Q
	}
	au = z
R:
	bv = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto S
	}
	g = B
T:
	bw = *I(p.Add(a, v(u(y))+4))
	if A < 0 {
		goto U
	}
	h = A
V:
	if u(g) < u(h) {
		goto W
	}
	av = h
X:
	aw = Fn9463(m, at, au, av)
	a = m.M
	if aw != 0 {
		C = aw
		goto f
	}
	if h == g {
		C = 0
		goto f
	}
	if u(h) < u(g) {
		goto Y
	}
	ax = 1
Z:
	C = ax
f:
	ay = 0
	if base.I32_extend8_s(base.B2i32(ay < C)-base.B2i32(C < ay)) < 0 {
		x = aq
		goto x
	}
	goto N
O:
	at = br
	goto P
Q:
	au = bt
	goto R
S:
	g = bv
	goto T
U:
	h = bw
	goto V
W:
	av = g
	goto X
Y:
	ax = -1
	goto Z
}
func Fn56339(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, d, H, J, o, K, L, g, N, q, r, c, O, s, h, k i
	var t, P, Q, w, R, T, l, V, W, X, x, Y, Z, aa, ab, y i
	var f, ac, z, A, ad, ae, B, af, ag, b, ah, ai, aj, ak, al, am i
	var C, e, an, ao, ap, aq, ar, as, at, au, av, D, aw, ax, n, ay i
	var az, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, F i
	var aQ, aR j
	_ = ac
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-148)), 0, 4)))
	o = l0 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	g = m.T0[L].(func(*base.Module, i) i)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q == r {
		goto b
	}
	c = q
c:
	O = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = h + 32
	if h != 0 {
		goto d
	}
	t = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	w = t + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	l = m.T0[T].(func(*base.Module, i) i)(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if X < 0 {
		goto f
	}
	x = l
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, s, x, 967292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	y = c + 4
	f = *I(p.Add(a, v(u(g))+4))
	ac = base.B2i32(c == f)
	if c == f {
		goto i
	}
	z = y
j:
	if c == f {
		goto k
	}
	A = y
l:
	if A != r {
		c = z
		goto c
	}
b:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-148)), 0, 4)))
	B = l0 + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 104, 4)))
	b = m.T0[ag].(func(*base.Module, i) i)(m, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 260, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, b, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-48)), 0, 4)))
	C = b + am
	e = Fn11138(m, d+4, 967292)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, C, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto n
	}
	aD = *I(p.Add(a, u(e)))
	Fn9058(m, aD)
	a = m.M
n:
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, b, 9)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(b)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 72, 4)))
	m.T0[aI].(func(*base.Module, i, i))(m, b, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 108, 4)))
	m.T0[aL].(func(*base.Module, i, i))(m, b, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aR = j(*U(p.Add(a, base.MemoryEA(m, 0, 15060140, 4))))
	aN = *I(p.Add(a, u(b)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	m.T0[aO].(func(*base.Module, i, j))(m, b, aR)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = b
o:
	m.G0 = d + 16
	return F
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-48)), 0, 4)))
	D = k + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	n = m.T0[ax].(func(*base.Module, i) i)(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if aA < 0 {
		goto p
	}
	E = n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	Fn52178(m, 1166, 0, d)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		F = 0
		goto o
	}
a:
	return 0
d:
	t = k
	goto e
f:
	x = W
	goto g
i:
	z = c
	goto j
k:
	A = f
	goto l
m:
	ar = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < as {
		goto r
	}
	at = *I(p.Add(a, u(e)))
	Fn9058(m, at)
	a = m.M
r:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
p:
	E = az
	goto q
}
func Fn56628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, c, w, P, Q, R, S, T, V, W, X, Y, Z, l, e, x i
	var y, aa, ab, ac, z, A, ad, ae, af, ag, ah, ai, aj, r, ak, C i
	var al, am, an, ao, n, ap, g, aq, ar, as, o, q, D, E, s, F i
	var at, au, av, t, aw, G, ax, ay, az, aA, aB, aC, aD, aE, aF, K i
	var L, aG, f, aH i
	var d, aI, N j
	_, _, _, _, _ = aa, ad, an, aq, az
	O = m.G0
	c = O - 32
	m.G0 = c
	w = Fn54389(m, l2, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 184, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 54, 2))))
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 1))) = b(V)
b:
	m.G0 = c + 32
	return w ^ 1
e:
	Fn58989(m, 795263, 513745, 3924)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn54388(m, W, 0, 1, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn54330(m, l2, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = 8
	Fn57561(m, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 4))) = l
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 544, 8))) = d
	x = l4 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 1128, 1))) = b(l)
	*I(p.Add(a, v(u(l4))+1084)) = e
	*J(p.Add(a, v(u(l4))+1076)) = d
	y = l4 + 564
	*I(p.Add(a, v(u(l4))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+560)), 0, 4))) = e
	*I(p.Add(a, u(x))) = y
	aa = 556
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l4, i(556), 4)))))
	ac = ab + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(556), 4))), u(ac))
	*J(p.Add(a, u(l4))) = d
	z = l4 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = d
	*I(p.Add(a, v(u(l4))+540)) = e
	*J(p.Add(a, v(u(l4))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+16)), 0, 4))) = e
	A = l4 + 20
	*I(p.Add(a, v(u(l4))+4)) = A
	*I(p.Add(a, u(z))) = A
	ad = 12
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l4, i(12), 4)))))
	af = ae + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(12), 4))), u(af))
	*J(p.Add(a, v(u(l4))+1104)) = 12231
	*J(p.Add(a, v(u(l4))+1096)) = d
	*H(p.Add(a, v(u(l4))+1088)) = h(e)
	*B(p.Add(a, v(u(l4))+1090)) = b(e)
	*I(p.Add(a, v(u(l4))+1112)) = l4
	Fn57559(m, l4)
	a = m.M
	ag = 1
	*B(p.Add(a, v(u(l4))+1088)) = b(ag)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 3911
	*I(p.Add(a, v(u(c))+20)) = 513745
	aI = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = aI
	Fn52839(m, 18410812, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn56627(m, l0, l1, l3, 65569, l2, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto f
	}
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(18410812), 4))), u(r))
	ak = base.AtomicLoad32_8u(m, r, i(18410840))
	if ak != 1 {
		goto c
	}
	C = 0
	base.AtomicStore32_8(m, C, i(18410840), C)
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18410816, 4)))
	Fn57688(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = ao + 1
c:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4)))
	Fn9058(m, aF)
	a = m.M
	K = 0
	*I(p.Add(a, v(u(l2))+140)) = K
	L = *I(p.Add(a, v(u(l2))+76))
	if L == K {
		goto g
	}
	Fn54401(m, L, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+76)) = 0
g:
	f = 0
	*I(p.Add(a, v(u(l2))+96)) = f
	*I(p.Add(a, v(u(l2))+16)) = f
	*I(p.Add(a, v(u(l2))+8)) = f
	*B(p.Add(a, v(u(l2))+92)) = b(f)
	*I(p.Add(a, v(u(l2))+136)) = f
	*I(p.Add(a, v(u(l2))+128)) = f
	*I(p.Add(a, v(u(l2))+88)) = 8
	goto b
a:
	return 0
f:
	n = Fn56604(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = 0
	N = 0
	aq = Fn54390(m, c+28, 1, l2, g, g, N, N, g, l4, g, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if as != 10 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 74, 4)))
	D = 24
	E = 65280
	s = 8
	F = q<<(uint(D)%32) | q&E<<(uint(s)%32) | (i(u(q)>>(uint(s)%32))&E | i(u(q)>>(uint(D)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = F
	at = i(*B(p.Add(a, v(u(n))+65)))
	au = i(*B(p.Add(a, v(u(n))+64)))
	av = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, u(o))) = av + (F ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = at | au<<(uint(s)%32) + 1
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(18410812), 4))), u(t))
	aw = base.AtomicLoad32_8u(m, t, i(18410840))
	if aw != 1 {
		goto h
	}
	G = 0
	base.AtomicStore32_8(m, G, i(18410840), G)
	ax = *I(p.Add(a, k[41]))
	Fn57688(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = aA + 1
h:
	*I(p.Add(a, v(u(l2))+88)) = 8
	aB = 0
	aC = *I(p.Add(a, k[42]))
	aD = i(*H(p.Add(a, v(u(n))+54)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 1))) = b(base.B2i32(aD == aB))
	Fn57561(m, l4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+128)) = 1
	goto c
}
func Fn56968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, c, ab, ac, ad, h, x, ae, y, af, ag, ah, ai, z, aj, l i
	var n, d, A, ak, al, am, o, an, q, C, ao, ap, r, D, aq, ar i
	var E, F, G, H, as, at, K, au, av, aw, ax, ay, az, aA, aB, aC i
	var L, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, s, t, N, f, e, O, g, P, Q, R, T, V, W, X, w j
	var aP, Y, Z, aQ j
	_, _, _, _ = aj, au, aD, aJ
	aa = m.G0
	c = aa - 80
	m.G0 = c
	if l3 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 2882
	*I(p.Add(a, v(u(c))+36)) = 512797
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u((ab-ac)&ad)), 42, 1))))
	aO = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+24)) = aO
	x = Fn56901(m, c+44, c+24, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 98376, 4)))
	Fn52871(m, c+56, af+16, c+79)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	N = 0
	f = 4294967295
	e = 32
	O = j(v(s) >> (uint(e) % 64))
	g = s&f*1048577 + O ^ 1653893711
	P = j(v(g) >> (uint(e) % 64))
	Q = j(v(t) >> (uint(e) % 64))
	R = g & f
	T = t & f
	V = R * T
	W = j(v(V)>>(uint(e)%64)) + R*Q
	X = W&f + P*T
	*J(p.Add(a, v(u(c))+8)) = N*t + N*g + P*Q + j(v(W)>>(uint(e)%64)) + j(v(X)>>(uint(e)%64))
	*J(p.Add(a, u(c))) = X<<(uint(e)%64) | V&f
	ah = *I(p.Add(a, v(u(y))+v(k[43])))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	w = *J(p.Add(a, v(u(c))+56))
	aP = *J(p.Add(a, v(u(c))+8))
	Y = g - w*aP
	if v(Y) < v(w) {
		goto g
	}
	Z = w
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ai+base.I32_wrap_i64(Y-Z)<<2)), 0, 4)))
	if z == 0 {
		goto i
	}
	aj = base.B2i32(h < 0)
	if h < 0 {
		goto j
	}
	l = -4
k:
	if h < 0 {
		goto l
	}
	n = -5
m:
	d = z
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if ak != base.I32_wrap_i64(s) {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if al != base.I32_wrap_i64(O) {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	o = 0
o:
	an = *I(p.Add(a, v(u(d))+28))
	q = l2 + o*12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+n)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+l)), 0, 1))))
	r = i(u((ao<<8|ap)&65528) >> 3)
	if u(an) <= u(r) {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+n)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+l)), 0, 1))))
	E = i(1) << (uint(r&7) % 32)
	F = d + i(u(r)>>3)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 1))))
	H = E & G
	if H == 0 {
		goto e
	}
	as = G & i(j(E)^j(i(-1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+56)), 0, 1))) = b(as)
	at = *I(p.Add(a, u(d)))
	K = 1
	au = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, at, i(192), 4))), base.Ui32(K)))
	av = i(*B(p.Add(a, v(u(d))+49)))
	if av&K == 0 {
		goto e
	}
	aw = *I(p.Add(a, u(d)))
	ax = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aw, i(116), 4))), u(ax))
	ay = *I(p.Add(a, v(u(d))+48))
	*I(p.Add(a, v(u(d))+48)) = ay & -257
e:
	if base.B2i32(H != 0) == 0 {
		goto d
	}
	az = *I(p.Add(a, v(u(d))+12))
	aA = *I(p.Add(a, u(d)))
	Fn56964(m, am, l0, i(u(aq<<8|ar)>>3), az, aA, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(aC)
d:
	L = o + 1
	if u(L) < u(l3) {
		o = L
		goto o
	}
c:
	if A != 0 {
		d = A
		goto n
	}
i:
	aD = Fn56872(m, x+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *I(p.Add(a, k[44]))
	Fn56866(m, aF+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto p
	}
f:
	m.G0 = c + 80
	return
a:
	return
b:
	aI = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn56872(m, x+4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aL+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto q
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
g:
	Z = 0
	goto h
j:
	l = -3
	goto k
l:
	n = -4
	goto m
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, c, l, z, A, C, D, E, F, G, K, L, N, O, d i
	var n, o, f, P, Q, R, T, q, r, s, t, e, w, x, g, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, h, al, am, an, ao j
	_, _ = aa, af
	y = m.G0
	b = y - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 3120
	*I(p.Add(a, v(u(b))+60)) = 512797
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	ak = *J(p.Add(a, v(u(b))+60))
	*J(p.Add(a, v(u(b))+24)) = ak
	l = Fn56901(m, b+68, b+24, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(b))+48)) = h
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	al = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = al
	C = Fn56946(m, A+98376, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	*J(p.Add(a, v(u(b))+40)) = h
	E = *I(p.Add(a, k[44]))
	am = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = am
	F = Fn56946(m, E+98408, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	*J(p.Add(a, v(u(b))+32)) = h
	K = *I(p.Add(a, k[44]))
	an = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(b))) = an
	L = Fn56946(m, K+98392, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
c:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	if -1 < O {
		goto e
	}
	d = c + 99
f:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	o = 8
	f = i(u((n<<(uint(o)%32)|i(u(n)>>(uint(o)%32)))&65528) >> 3)
	Fn56971(m, l0, l2, l1, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn56980(m, l2, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	T = *I(p.Add(a, k[33]))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	r = 8
	s = (q<<(uint(r)%32) | i(u(q)>>(uint(r)%32))) & 65535
	if s != 0 {
		goto g
	}
	t = R
h:
	if f != 1 {
		d = c + t
		goto f
	}
i:
	Fn56961(m, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	af = Fn56872(m, l+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, k[44]))
	Fn56866(m, ah+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto j
	}
	m.G0 = b + 80
	return
b:
	return
a:
	Z = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn56872(m, l+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, ac+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
e:
	e = c + 101
l:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-5)), 0, 2))))
	x = 8
	g = i(u((w<<(uint(x)%32)|i(u(w)>>(uint(x)%32)))&65528) >> 3)
	Fn56971(m, l0, l2, l1, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn56980(m, l2, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if g != 1 {
		e = c + W<<8 + X
		goto l
	}
	goto i
g:
	t = (T + -1) & (d + s)
	goto h
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, d, c, h, j, e, k, l, n, o, q, f, r, s, t i
	var w, x, y, z, A, C, D, E, F, G, H, J i
	g = m.G0
	b = g - 16
	m.G0 = b
	if l4 != 0 {
		goto c
	}
	d = 0
d:
	if l3 != 0 {
		goto e
	}
	c = d
f:
	if l1 != 14862332 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = h&-536870912 | 2054
b:
	m.G0 = b + 16
	return
c:
	d = 256
	goto d
e:
	c = d | 512
	goto f
i:
	Fn58989(m, 0, 506371, 1250)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1085617, 506371, 1246)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1088791, 506371, 1241)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1085617, 506371, 1232)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1085617, 506371, 1228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 != 14862328 {
		goto m
	}
	if l2 != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = j&-536870912 | 1030
	goto b
m:
	if l1 != 14862336 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c | 4
	e = 8
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	*I(p.Add(a, v(u(l0))+16)) = l2<<(uint(e)%32)&16776960 | k<<24 | 1
	Fn52803(m, 0, b+12, b+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	q = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = (n*5+o)<<24&520093696 | q&-520093697
	goto b
n:
	if l1 != 14862320 {
		goto o
	}
	if l2 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c | 1024
	f = 8
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	*I(p.Add(a, v(u(l0))+16)) = l2<<(uint(f)%32)&16776960 | r<<24 | 3
	Fn52803(m, 0, b+12, b+f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		x = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = (t*5+w)<<24&520093696 | x&-520093697
		goto b
	}
a:
	return
o:
	if l1 != 14862324 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c | 1024
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	*I(p.Add(a, v(u(l0))+16)) = y<<24 | 5
	Fn52803(m, 0, b+12, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = (A*5+C)<<24&520093696 | D&-520093697
	goto b
}
func Fn57875(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, h, c, g, n, C, D, E, F, G, J, e, K, o, k, L i
	var j, q, r, s, t, N, w, l, O, P, Q, R, S, T, U, V i
	var W, f, X, x, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, d, y, an, ao, z, ap, aq, ar i
	_, _, _, _ = Y, aa, ac, aq
	A = m.G0
	h = A - 160
	m.G0 = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = *I(p.Add(a, v(u(l0))+36))
	if u(n+-268) < 3 {
		goto c
	}
	if 2 < u(n+-60) {
		goto d
	}
c:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	D = *I(p.Add(a, v(u(c))+24))
	E = *I(p.Add(a, v(u(c))+12))
	F = *I(p.Add(a, v(u(c))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	e = Fn57921(m, C, D, 1, E, F, G, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+36))
	switch o + -60 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	switch o + -268 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		d = 0
	}
b:
	y = *I(p.Add(a, v(u(l0))+12))
	if y != 0 {
		z = y
		goto k
	}
	an = Fn57873(m, l0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = an
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(d)
	m.G0 = h + 160
	return d
l:
	aq = Fn59017(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1057604, 512488, 132)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = i(u(e) >> 31)
	goto b
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	if k == 0 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	q = 24
	r = 65280
	s = 8
	switch j<<(uint(q)%32) | j&r<<(uint(s)%32) | (i(u(j)>>(uint(s)%32))&r | i(u(j)>>(uint(q)%32))) {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	Fn58989(m, 0, 512488, 149)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	d = base.B2i32(-1 < e)
	goto b
j:
	d = base.B2i32(e != 0)
	goto b
i:
	d = base.B2i32(e < 1)
	goto b
g:
	d = base.B2i32(0 < e)
	goto b
f:
	d = base.B2i32(e == 0)
	goto b
n:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	af = *I(p.Add(a, v(u(c))+24))
	ag = *I(p.Add(a, v(u(c))+12))
	ah = *I(p.Add(a, v(u(c))+20))
	ai = *I(p.Add(a, v(u(g))+12))
	aj = *I(p.Add(a, v(u(g))+20))
	ak = Fn57921(m, ae, af, 1, ag, ah, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = base.B2i32(ak == 0)
	goto b
o:
	t = *I(p.Add(a, v(u(k))+8))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 2))))
	w = N & 32767
	l = Fn52007(m, w, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		goto p
	}
	P = *I(p.Add(a, v(u(c))+12))
	Q = *I(p.Add(a, v(u(c))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i, i, i) i)(m, l, P, Q, R, S, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = base.B2i32(V == 0)
	goto b
p:
	f = Fn52838(m, h, 1, 12452)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 162
	*I(p.Add(a, v(u(f))+152)) = 501072
	*I(p.Add(a, u(f))) = 11200404
	x = f + 4
	Y = Fn9639(m, x, 1516771, 33)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
	aa = Fn8119(m, x, w)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto l
	}
q:
	m.ExcPending = 0
	m.G0 = h
	ac = Fn59017(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58103(m *base.Module, l0 int32) {
	a := m.M
	var G, c, K, n, L, N, O, P, Q, R, r, s, t, e, S, w i
	var g, T, W, x, X, Y, Z, aa, d, q, k, y, z, ab, ac, ad i
	var A, C, ae, af, ag, D, ah, ai, aj, o, ak, E, al, am, an, ao i
	var ap, aq, ar, as, at, au, F, av i
	var aw, l, f, ax, ay, az, aA, aB, aC, aD j
	_, _, _, _, _, _, _, _, _, _, _ = T, Y, ab, ae, ar, at, ax, ay, az, aA, aB
	G = m.G0
	c = G - 1168
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 380, 4)))
	if n == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1112, 4)))
	if L != 12231 {
		goto e
	}
	Fn57561(m, n+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1145, 1))) = b(O)
	*J(p.Add(a, u(n))) = 0
d:
	P = *I(p.Add(a, v(u(l0))+36))
	Fn53413(m, c+1156, P, c+1167)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1167, 1))))
	if R == 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+100))
	if r == 0 {
		goto g
	}
	s = c + 572
	t = c + 28
	e = r
h:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+1148)) = aw
	Fn54460(m, c+1148, c+1156)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = l
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	*I(p.Add(a, u(w))) = t
	*J(p.Add(a, v(u(c))+8)) = l
	*I(p.Add(a, v(u(c))+548)) = g
	*J(p.Add(a, v(u(c))+540)) = l
	*I(p.Add(a, v(u(c))+12)) = t
	T = 20
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	x = 1
	X = W + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(X))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+1092)) = g
	*J(p.Add(a, v(u(c))+1084)) = l
	*I(p.Add(a, v(u(c))+560)) = s
	*I(p.Add(a, v(u(c))+556)) = s
	Y = 564
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	aa = Z + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(aa))
	*I(p.Add(a, v(u(c))+1100)) = g
	*B(p.Add(a, v(u(c))+1098)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = g
	d = c + 8
	q = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	y = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	z = c + 572
	*I(p.Add(a, v(u(d))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = k
	*I(p.Add(a, u(y))) = z
	ab = 556
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ad = ac + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ad))
	*J(p.Add(a, u(d))) = f
	A = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	C = c + 28
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(A))) = C
	ae = 12
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ag = af + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ag))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	D = *I(p.Add(a, v(u(c))+1108))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 14862258, 1))))
	if ah != 1 {
		goto i
	}
	*I(p.Add(a, v(u(c))+1108)) = 2
i:
	if D != 2 {
		goto j
	}
	ai = i(*B(p.Add(a, v(u(c))+1098)))
	if ai != 1 {
		goto k
	}
	aj = *I(p.Add(a, v(u(c))+1100))
	o = aj<<6&8128 + 18416584
	ak = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ak + -1 {
	case 0, 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	default:
	}
	ax = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
b:
	E = 0
	*I(p.Add(a, v(u(c))+1100)) = E
	*B(p.Add(a, v(u(c))+1098)) = b(E)
k:
	*I(p.Add(a, v(u(c))+1108)) = 2
j:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	am = *I(p.Add(a, v(u(e))+24))
	aC = *J(p.Add(a, u(e)))
	an = Fn54455(m, i(u(al)>>6)&1023, am, aC, e, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*I(p.Add(a, v(u(e))+28)) = an
	Fn57561(m, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	at = Fn53157(m, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	if F != 0 {
		e = F
		goto h
	}
g:
	m.G0 = c + 1168
	return
a:
	return
f:
	Fn58989(m, 445405, 511683, 2473)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn53157(m, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
o:
	aB = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
n:
	aA = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
m:
	az = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
l:
	ay = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
}
func Fn58104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, c, N, O, r, P, s, f, t, Q, R, w, S, x, y, T i
	var V, W, d, o, g, z, A, X, Y, Z, C, D, aa, ab, ac, q i
	var ad, ae, af, ag, l, ah, ai, aj, ak, n, al, E, am, an, ao, ap i
	var aq, F, ar, G, as, at, au, av, aw, ax, ay, az, aA, aB, aC, K i
	var k, e, aD, aE, aF j
	_, _, _, _, _, _, _, _ = Q, T, X, aa, ae, ai, ay, aA
	L = m.G0
	c = L - 1168
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 33, 1))))
	if O&16 != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 216, 4))) = 40450
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if P&3 == 0 {
		K = r
		goto f
	}
	s = c + 40
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = k
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = f
	t = c + 52
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4))) = f
	*J(p.Add(a, v(u(c))+564)) = k
	*I(p.Add(a, v(u(c))+36)) = t
	Q = 44
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4)))))
	w = 1
	S = R + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(S))
	x = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = f
	y = c + 596
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*J(p.Add(a, v(u(c))+1108)) = k
	*I(p.Add(a, v(u(c))+580)) = y
	T = 588
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4)))))
	W = V + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4))), u(W))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1124, 4))) = f
	*B(p.Add(a, v(u(c))+1122)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1136, 4))) = f
	d = c + 32
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	z = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	A = c + 596
	*I(p.Add(a, v(u(d))+548)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = g
	*I(p.Add(a, u(z))) = A
	X = 556
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	Z = Y + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(Z))
	*J(p.Add(a, u(d))) = e
	C = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = g
	D = c + 52
	*I(p.Add(a, v(u(d))+4)) = D
	*I(p.Add(a, u(C))) = D
	aa = 12
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ac = ab + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ac))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if l1 != 0 {
		l = q
		goto b
	}
	if q&1 == 0 {
		l = q
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = 2513
	*I(p.Add(a, v(u(c))+24)) = 511683
	ad = *I(p.Add(a, v(u(l0))+72))
	aD = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aD
	ae = Fn54335(m, ad, 1, c+32, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+192))
	l = ag
b:
	if l1 != 0 {
		n = l
		goto c
	}
	if l&2 == 0 {
		n = l
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = 2521
	*I(p.Add(a, v(u(c))+16)) = 511683
	ah = *I(p.Add(a, v(u(l0))+76))
	aE = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aE
	ai = Fn54335(m, ah, 1, c+32, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+192))
	n = ak
c:
	if n&1 == 0 {
		F = n
		goto g
	}
	al = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, v(u(l0))+72))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	an = *I(p.Add(a, v(u(E))+8))
	ao = *I(p.Add(a, v(u(l0))+116))
	Fn56992(m, al, am, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+192))
	F = aq
g:
	if F&2 == 0 {
		goto h
	}
	ar = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, v(u(l0))+76))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	at = *I(p.Add(a, v(u(G))+8))
	au = *I(p.Add(a, v(u(l0))+116))
	Fn56992(m, ar, as, at, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	Fn57561(m, c+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aA = Fn53157(m, c+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	aC = *I(p.Add(a, v(u(l0))+12))
	K = aC
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 216, 4))) = 9359917
e:
	m.G0 = c + 1168
	return
a:
	ax = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn53157(m, c+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
d:
	return
}
func Fn58542(m *base.Module) int32 {
	a := m.M
	var L, b, f, g, l, N, O, P, n, Q, R, S, o, q, T, U i
	var V, r, s, t, d, c, W, w, X, Y, Z, aa, ab, x, ac, y i
	var ad, z, A, ae, af, ag, ah, ai, aj, ak, al, B, C, D, E, e i
	var am, an, F, ao, G, ap, aq, ar i
	var K, as j
	_, _, _, _, _ = R, U, ag, ai, ak
	L = m.G0
	b = L - 496
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == l {
		goto c
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 49856, 4)))
	if P == N {
		goto d
	}
	n = Fn52838(m, b+344, 2, 12919)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150336
	R = Fn59015(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = b + 496
	return 10
c:
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn58821(m, aq+68)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
d:
	o = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = (l - g) >> (uint(o) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = o
	q = Fn53387(m, b+192, 3, 12920, b+156, b+188)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	U = Fn59015(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *I(p.Add(a, k[45]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == t {
		goto f
	}
	d = s
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(b))+156)) = c
	if 50799999 < u(c+50800016) {
		w = c
		goto h
	}
	W = base.I32_rem_u_s(-17-c, i(127))
	w = W + 1
h:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = 0
	X = 1
	*H(p.Add(a, v(u(b))+164)) = h(X)
	*I(p.Add(a, v(u(b))+160)) = w
	Fn53412(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+156))
	aa = Fn53453(m, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 10 {
		goto i
	}
	x = *I(p.Add(a, v(u(b))+168))
	if x != 0 {
		z = x
		goto j
	}
	ac = *I(p.Add(a, v(u(b))+156))
	y = Fn58696(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+168)) = y
	z = y
j:
	*I(p.Add(a, v(u(b))+188)) = z
	A = Fn57682(m, b+4, 2, 13530, b+188)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150336
	ai = Fn59015(m, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	ak = Fn52847(m, b+156)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = d + 4
	if B != t {
		d = B
		goto g
	}
f:
	C = *I(p.Add(a, k[46]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == E {
		goto k
	}
	e = D
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn53588(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = e + 4
	if F != E {
		e = F
		goto l
	}
k:
	Fn58828(m)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		G = *I(p.Add(a, k[45]))
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = ap
		goto c
	}
a:
	return 0
b:
	af = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn52847(m, b+156)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
}
func Fn59080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, f, c, g, j, l, n, F, am, G, J, K, o, q i
	var an, r, L, s, ao, N, ap, O, P, Q, aq, t, R, w, T, ar i
	var U, as, V, x, at, au, W, X, Y, av, Z, aa, ab, aw, ax, ac i
	var ad, y, ae, d, af, ag, ah, ay, ai, aj, ak, az, aA, e, aB, aC i
	var z, al, aD, aE, A i
	C = l1 + 99
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 1))))
	E = D << 8
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	c = E | f
	if c != 0 {
		goto b
	}
	w = C
	T = 1
c:
	ar = 0
	U = -2
	as = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	V = 112 - (as+-1)&w
	x = 8
	at = V<<(uint(x)%32) | i(u(V&65280)>>(uint(x)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(w+U)), 0, 2))) = h(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))) = b(T)
	au = i(*B(p.Add(a, v(u(l1))+42)))
	W = au << (uint(x) % 32) & 32512
	X = i(*B(p.Add(a, v(u(l1))+43)))
	Y = W | X + U
	if u(c) < u(Y) {
		goto d
	}
	return base.B2i32(c == Y)
b:
	g = l2
	j = C
	l = 1
	n = -1
	F = c
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if G != 0 {
		goto f
	}
	J = 0
g:
	K = am + J + n
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(K+-1)), 0, 1))))
	if o < 0 {
		goto h
	}
	q = g
i:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if o&64 == 0 {
		goto j
	}
	r = 1
	L = q | l
k:
	s = o&255<<8&16128 | an
	if 125 <= u(s) {
		goto l
	}
	return 0
m:
	w = t
	T = r
	goto c
f:
	J = i(512) << (uint(G) % 32)
	goto g
h:
	q = g | 32
	goto i
j:
	r = l + 1
	L = q
	goto k
l:
	ao = 0
	N = -2
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	O = -1
	P = s - (ap+O)&j
	Q = 8
	aq = P<<(uint(Q)%32) | i(u(P&65280)>>(uint(Q)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(j+N)), 0, 2))) = h(aq)
	t = l1 + s
	*B(p.Add(a, base.MemoryEA(m, v(u(t+-5)), 0, 1))) = b(L)
	R = F + O
	if R != 0 {
		g = ao
		j = t
		l = r
		n = n + N
		F = R
		goto e
	}
	goto m
d:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if Z != 0 {
		goto n
	}
	aa = 0
o:
	ab = av + aa - c<<1 + -2
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1, 1))))
	ac = aw<<8 | ax
	if 16382 < u(ac+-1) {
		A = ar
		goto a
	}
	ad = ac
	y = -4 - (f<<1 | D<<9)
	ae = W + X - f - E + -2
p:
	d = l1 + ad
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-5)), 0, 1))) = b(af)
	ag = ae + -1
	if ag == af {
		goto q
	}
	ah = 0
	ay = *I(p.Add(a, u(l0)))
	ai = i(*B(p.Add(a, v(u(l0))+9)))
	if ai != 0 {
		goto r
	}
	aj = ah
s:
	ak = ay + aj + y
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+1)), 0, 1))))
	e = az<<8 | aA
	aB = 0
	aC = *I(p.Add(a, k[33]))
	if e != 0 {
		goto t
	}
	z = aB
u:
	al = 8
	aD = z<<(uint(al)%32) | i(u(z&65280)>>(uint(al)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))) = h(aD)
	if u(e+-1) < 16383 {
		ad = e
		y = y + -2
		ae = ag
		goto p
	}
	A = ah
a:
	return A
n:
	aa = i(512) << (uint(Z) % 32)
	goto o
q:
	aE = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))) = h(aE)
	A = 1
	goto a
r:
	aj = i(512) << (uint(ai) % 32)
	goto s
t:
	z = e - (aC+-1)&d
	goto u
}
func Fn59457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, c, t, J, K, l, L, N, O, P, Q, R, S, w, T, d i
	var e, n, U, x, V, W, X, Y, Z, o, q, y, r, z, A, aa i
	var ab, s, ac, C, ad, ae, af, f, ag, D, ah, ai, E, aj, ak, al i
	var F, am, an, ao, ap, aq, g i
	var ar j
	G = m.G0
	c = G - 16
	m.G0 = c
	t = -1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < J {
		g = t
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if K != 1 {
		goto f
	}
	*I(p.Add(a, u(l2))) = 30
	g = t
b:
	m.G0 = c + 16
	return g
f:
	l = Fn60379(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = l
	N = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+4)) = l
	O = m.T0[N].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(c))) = Q
	R = Fn60056(m, l0, c, O)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if w != 0 {
		g = w
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+56))
	d = *I(p.Add(a, v(u(l0))+64))
	if T != d {
		goto g
	}
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e < 1 {
		goto d
	}
	n = e << 2
	if n != 0 {
		goto j
	}
	q = 11206224
k:
	if d < 1 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+64))
	if d < y {
		goto l
	}
	r = y
m:
	if r < e {
		goto n
	}
	z = e
o:
	A = z << 2
	if A == 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+60))
	base.MemoryCopy(m, q, aa, A)
e:
	ab = i(*B(p.Add(a, v(u(l0))+68)))
	if ab == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+60))
	if s == 11206224 {
		goto c
	}
	ac = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if C == ac {
		goto p
	}
	ad = *I(p.Add(a, k[47]))
	m.T0[C].(func(*base.Module, i, i))(m, ad, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = 1
	*B(p.Add(a, v(u(l0))+68)) = b(af)
	*I(p.Add(a, v(u(l0))+64)) = e
	*I(p.Add(a, v(u(l0))+60)) = q
g:
	f = Fn60392(m, 64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if f != 0 {
		goto q
	}
	D = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = D + 1
	ah = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+D<<2)), 0, 4))) = f
d:
	*I(p.Add(a, u(l2))) = 7
	g = -1
	goto b
a:
	return 0
q:
	ai = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(ai)
	*I(p.Add(a, u(f))) = 11515044
	E = Fn60348(m, f, l1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto r
	}
	F = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = F + 1
	am = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(am+F<<2)), 0, 4))) = E
	an = Fn60379(m, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn59426(m, l0, an, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = ap
	goto b
h:
	e = 32
	goto i
j:
	U = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if x == U {
		goto s
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	W = m.T0[x].(func(*base.Module, i, i) i)(m, V, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
t:
	if o == 0 {
		goto d
	}
	q = o
	goto k
s:
	Y = Fn9055(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = Y
	goto t
l:
	r = d
	goto m
n:
	z = r
	goto o
p:
	Fn9058(m, s)
	a = m.M
	goto c
r:
	ak = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
}
func Fn59527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, L, b, N, O, P, s, t, Q, d, R, S, g, w, e, T i
	var U, V, W, X, Y, x, Z, y, aa, ab, ac, k, ad, ae, z, af i
	var ag, n, f, l, A, B, ah, ai, aj, ak, C, D, al, am, o, an i
	var ao, ap, aq, E, F, ar, q, as, G, K, at, c i
	var au, av j
	_ = ap
	r = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r < L {
		c = r
		goto b
	}
	b = l0 + 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+N<<2)), 0, 4)))
	if l1 <= O+-15 {
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+P<<2)), 0, 4)))
	if l1 < s+15 {
		l = s
		goto c
	}
f:
	t = 0
	if l1 < 16 {
		n = t
		f = t
		goto e
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	d = Fn59512(m, Q, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+S<<2)), 0, 4)))
	if l1 <= g {
		goto g
	}
	if d+-15 <= g {
		l = g
		goto c
	}
g:
	if d < 15 {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 136, 4))) = d
	e = Fn59511(m, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == -1 {
		goto i
	}
	if d+4 < e {
		k = e
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+4))
	Fn60583(m, U+16, base.I64_extend_i32_s(e))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+4))
	au = Fn60584(m, W+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if au != base.I64_extend_i32_u(d) {
		k = e
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	x = Fn59511(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != -1 {
		k = x
		goto d
	}
i:
	y = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 68, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	av = m.T0[ab].(func(*base.Module, i) j)(m, y+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = base.I32_wrap_i64(av)
d:
	ad = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 140, 4)))
	n = ae
	f = k
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 2))) = h(n)
	*I(p.Add(a, v(u(l0))+24)) = f
	*I(p.Add(a, v(u(l0))+20)) = 0
	*I(p.Add(a, v(u(l0))+16)) = f
	*J(p.Add(a, v(u(l0))+8)) = 0
	l = f
c:
	if l1 <= l {
		goto j
	}
k:
	A = *I(p.Add(a, v(u(l0))+12))
	B = b + A<<2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if l1 <= ah {
		goto l
	}
	ai = Fn59528(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto k
	}
	Fn9185(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return c
a:
	return 0
h:
	z = 0
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b+af<<2)), 0, 4)))
	if ag <= l1+15 {
		l = g
		goto c
	}
	n = z
	f = z
	goto e
j:
	o = 1
	an = *I(p.Add(a, v(u(l0))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b+an<<2)), 0, 4)))
	if ao <= l1 {
		c = o
		goto b
	}
m:
	ap = Fn59530(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	F = b + E<<2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if l1 < ar {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = E
	q = *I(p.Add(a, u(F)))
	*I(p.Add(a, v(u(l0))+16)) = q
	if l1 <= q {
		K = q
		goto n
	}
o:
	Fn59505(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+16))
	if G < l1 {
		goto o
	}
	K = G
n:
	if K <= l1 {
		c = o
		goto b
	}
	Fn59529(m, l0, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = o
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = A
	C = *I(p.Add(a, u(B)))
	*I(p.Add(a, v(u(l0))+16)) = C
	D = 1
	if C <= l1 {
		c = D
		goto b
	}
p:
	Fn59529(m, l0, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+16))
	if l1 < am {
		goto p
	}
	c = D
	goto b
}
func Fn59834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var F, ad, b, ae, G, J, n, af, ag, ah, ai, aj, ak, al, K, L i
	var s, d, t, e, N, O, P, Q, o, q, R, S, am, T, an, ao i
	var U, ap, w, aq, ar, as, at, au, av, aw, ax, ay, x, az, aA, y i
	var aB, r, f, g, z, V, aC, A, C, D, E, W, aD, X, Y, Z i
	var c, k, aa, ab, ac, l i
	var aE, aF j
	_, _, _ = ak, av, ax
	F = 0
	ad = m.G0
	b = ad - 208
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if F < ae {
		l = F
		goto b
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = G
	if l4 != 0 {
		goto j
	}
	J = 0
	n = Fn60464(m, J, l0, l1, J, l8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = n
	ag = *I(p.Add(a, u(l8)))
	if 0 < ag {
		x = G
		goto k
	}
	ah = Fn60471(m, n, l2, b+204, l8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto l
	}
	x = ah
k:
	if n == 0 {
		y = x
		goto e
	}
	Fn60451(m, n, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto m
	}
	y = x
e:
	aB = *I(p.Add(a, u(l8)))
	r = y
	f = aB
f:
	if 0 < f {
		goto g
	}
	g = *I(p.Add(a, v(u(b))+204))
	if g < l7 {
		goto n
	}
	z = l7
o:
	if z < 1 {
		c = g
		k = f
		goto c
	}
	if r == 0 {
		c = g
		k = f
		goto c
	}
	V = z << 1
	if V == 0 {
		goto p
	}
	base.MemoryCopy(m, l6, r, V)
p:
	aC = *I(p.Add(a, u(l8)))
	c = g
	k = aC
c:
	if 0 < k {
		l = c
		goto b
	}
	if c < 0 {
		l = c
		goto b
	}
	if u(l7) <= u(c) {
		goto q
	}
	aa = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l6+c<<1)), 0, 2))) = h(aa)
	if k == -124 {
		ac = aa
		goto h
	}
	l = c
b:
	m.G0 = b + 208
	return l
g:
	A = Fn9478(m, l5)
	a = m.M
	if A < l7 {
		goto r
	}
	C = l7
s:
	if C < 1 {
		goto t
	}
	D = l6
	E = l5
	W = C + 1
u:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(aD)
	X = 1
	Y = W + -1
	if u(X) < u(Y) {
		D = D + 2
		E = E + X
		W = Y
		goto u
	}
t:
	Z = -127
	*I(p.Add(a, u(l8))) = Z
	c = A
	k = Z
	goto c
j:
	K = 11295232
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if L != 0 {
		goto v
	}
	R = K
	S = 0
w:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	T = S - am
	if T != 0 {
		goto i
	}
	an = Fn9461(m, l4, 0, 10)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto i
	}
	*I(p.Add(a, u(l8))) = 2
	goto g
a:
	return 0
l:
	aj = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn59340(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
i:
	U = Fn59835(m, l0, l1, l2, l3, l4, b+204, l8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l8)))
	if T != 0 {
		r = U
		f = w
		goto f
	}
	if w < 1 {
		r = U
		f = w
		goto f
	}
	*I(p.Add(a, u(l8))) = 0
	Fn59410(m, b, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+32))
	as = Fn59835(m, l0, l1, l2, l3, ar, b+204, l8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto x
	}
	ax = Fn59370(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = as
	goto e
v:
	s = l2 + 1
	d = K
	t = 8
	e = L
y:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e&255 != N {
		o = d
		q = e
		goto d
	}
	if N == 0 {
		o = d
		q = e
		goto d
	}
	if t == 0 {
		o = d
		q = e
		goto d
	}
	O = 1
	P = d + O
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if Q != 0 {
		s = s + O
		d = P
		t = t + -1
		e = Q
		goto y
	}
	o = P
	q = 0
d:
	R = o
	S = q & 255
	goto w
x:
	au = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn59370(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	z = g
	goto o
r:
	C = A
	goto s
h:
	*I(p.Add(a, u(l8))) = ac
	l = c
	goto b
q:
	if c == l7 {
		goto z
	}
	ab = 15
A:
	ac = ab
	goto h
z:
	ab = -124
	goto A
}
func Fn60343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, d, g, t, w, x, c, O, P, Q, R, y, z, A, n, j i
	var o, S, B, k, f, C, D, T, b, V, W, X, Y, l, Z, E i
	var q, e, F, aa, G, ab, r, J, ac, ad, ae, s, K, af, ag, ah i
	var L i
	N = m.G0
	d = N - 64
	m.G0 = d
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if g&17 != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = g & 2
	if w != 0 {
		goto i
	}
	x = t
j:
	if l1 == -1 {
		goto k
	}
	c = l1
l:
	if l5 != 0 {
		goto d
	}
	if g&8 != 0 {
		goto d
	}
	if g&4 == 0 {
		y = t
		z = w
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+-4, i(0), 4)))))
	if 1 < P {
		goto d
	}
	Q = i(*H(p.Add(a, v(u(l0))+4)))
	R = *I(p.Add(a, v(u(l0))+12))
	y = R
	z = Q & 2
m:
	if z != 0 {
		goto n
	}
	A = y
o:
	if c <= A {
		goto b
	}
d:
	if l2 < 0 {
		n = c
		goto p
	}
	if u(l2) < 30 {
		goto q
	}
	if c < 30 {
		j = 29
		goto r
	}
q:
	if l2 < c {
		goto e
	}
	n = l2
p:
	if 2147483638 <= n {
		goto e
	}
	j = n
r:
	o = 0
	S = *I(p.Add(a, v(u(l0))+8))
	B = i(*H(p.Add(a, v(u(l0))+4)))
	k = base.I32_extend16_s(B)
	if k < o {
		goto s
	}
	f = k >> 5
t:
	C = B & 2
	if C == 0 {
		goto u
	}
	if l3 == 0 {
		b = o
		goto a
	}
	if j < 30 {
		b = o
		goto a
	}
	if f < 1 {
		b = d
		goto a
	}
	D = f << 1
	if D == 0 {
		b = d
		goto a
	}
	base.MemoryCopy(m, d, l0+6, D)
	b = d
a:
	V = Fn60340(m, l0, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto v
	}
	if j <= c {
		goto g
	}
	X = Fn60340(m, l0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto g
	}
v:
	l = i(*H(p.Add(a, v(u(l0))+4)))
	if l3 == 0 {
		goto w
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	E = l & 2
	if E != 0 {
		goto x
	}
	q = Z
y:
	if q < f {
		goto z
	}
	e = f
A:
	if b == 0 {
		r = l
		goto B
	}
	if e < 1 {
		J = l
		goto C
	}
	F = e << 1
	if F == 0 {
		goto D
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if E != 0 {
		goto E
	}
	G = aa
F:
	base.MemoryCopy(m, G, b, F)
D:
	ab = i(*H(p.Add(a, v(u(l0))+4)))
	r = ab
B:
	if 1023 < e {
		goto G
	}
	J = r
C:
	ac = J&31 | e<<5
	*H(p.Add(a, v(u(l0))+4)) = h(ac)
h:
	if k&4 == 0 {
		goto b
	}
	s = b + -4
	K = 1
	af = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(K)))
	if af != K {
		goto b
	}
	if l4 != 0 {
		goto H
	}
	Fn59310(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
b:
	L = 1
I:
	m.G0 = d + 64
	return L
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = s
	goto b
f:
	L = 0
	goto I
i:
	x = 29
	goto j
k:
	c = x
	goto l
n:
	A = 29
	goto o
e:
	Fn60339(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	goto f
s:
	f = S
	goto t
u:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = T
	goto a
g:
	if C != 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
J:
	*H(p.Add(a, v(u(l0))+4)) = h(k)
	goto e
c:
	return 0
w:
	ae = l & 31
	*H(p.Add(a, v(u(l0))+4)) = h(ae)
	goto h
x:
	q = 29
	goto y
z:
	e = q
	goto A
G:
	*I(p.Add(a, v(u(l0))+8)) = e
	ad = r | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(ad)
	goto h
E:
	G = l0 + 6
	goto F
}
func Fn60588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, s, t, l, E, w, F, G, H, K, L, c, e, N, n, O i
	var x, P, Q, f, y, R, o, S, z, T, U, V, A, W, X, Y i
	var Z, aa, q, ab, B, b, g, ac, C, r, d i
	var h j
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < D {
		d = l0
		goto a
	}
	if l0 != 0 {
		goto f
	}
	s = 0
	if s < l1 {
		goto g
	}
	t = s
h:
	l = t + 112
	E = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if w == E {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	G = m.T0[w].(func(*base.Module, i, i) i)(m, F, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
j:
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, c, i(11534424), i(112))
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	if l < e {
		b = c
		g = e
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = c + 112
	b = c
	g = e
c:
	ac = *I(p.Add(a, u(l2)))
	if 0 < ac {
		d = b
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = h
	*I(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, v(u(b))+4)) = g | 4
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = h
	base.MemoryFill(m, b+60, i(0), i(52))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if C == 0 {
		d = b
		goto a
	}
	r = *I(p.Add(a, v(u(b))+24))
	if r < 1 {
		d = b
		goto a
	}
	if r == 0 {
		d = b
		goto a
	}
	base.MemoryFill(m, C, i(0), r)
	return b
a:
	return d
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if N == 878368812 {
		goto l
	}
	*I(p.Add(a, u(l2))) = 1
	return l0
g:
	t = l1
	goto h
i:
	K = Fn9055(m, l)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto j
	}
b:
	return 0
k:
	*I(p.Add(a, u(l2))) = 7
	return 0
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n&4 == 0 {
		f = n
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	if x == 0 {
		f = n
		goto d
	}
	m.T0[x].(func(*base.Module, i))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	f = Q
d:
	y = f & -5
	*I(p.Add(a, v(u(l0))+4)) = y
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l1 <= R {
		b = l0
		g = y
		goto c
	}
	if f&2 == 0 {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if o == 11206224 {
		goto e
	}
	S = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if z == S {
		goto n
	}
	T = *I(p.Add(a, k[47]))
	m.T0[z].(func(*base.Module, i, i))(m, T, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
e:
	*I(p.Add(a, v(u(l0))+24)) = 0
m:
	if l1 != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 11206224
p:
	*I(p.Add(a, v(u(l0))+24)) = l1
	ab = *I(p.Add(a, v(u(l0))+4))
	B = ab | 2
	*I(p.Add(a, v(u(l0))+4)) = B
	b = l0
	g = B
	goto c
n:
	Fn9058(m, o)
	a = m.M
	goto e
o:
	V = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if A == V {
		goto q
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	X = m.T0[A].(func(*base.Module, i, i) i)(m, W, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	q = X
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = q
	if q != 0 {
		goto p
	}
	*I(p.Add(a, u(l2))) = 7
	d = l0
	goto a
q:
	Z = Fn9055(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	q = Z
	goto r
}
func Fn61000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var X, l, n, e, Y, Z, aa, h, t, d, c, D, ab, E, ac, ad i
	var F, ae, af, w, x, G, ag, ah, y, ai, K, aj, ak, al, am, z i
	var an, ao, ap, aq, ar, A, as, k, o, L, at, N, g, O, au, av i
	var P, Q, aw, q, R, ax, S, T, ay, C, U, az, aA, V, W, aB i
	var r, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, f i
	var aQ, s, aR j
	X = m.G0
	l = X - 48
	m.G0 = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	if l1 != Y {
		goto f
	}
	h = 0
g:
	t = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, v(u(l0))+952))
	D = *I(p.Add(a, v(u(n))+52))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1048, 4)))
	if ab != 0 {
		goto h
	}
	E = 1
	*I(p.Add(a, v(u(l1))+1048)) = E
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	if l1 != ac {
		goto i
	}
	Fn60820(m, D, 136935, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = E
b:
	m.G0 = l + 48
	return f
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 300, 4)))
	h = aa
	goto g
d:
	G = 0
	if h == G {
		y = G
		goto j
	}
	ag = *I(p.Add(a, v(u(l1))+4))
	Fn61157(m, e, ag, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = 32768
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	K = m.T0[ai].(func(*base.Module, i, i, i, i, i, i, i) i)(m, c, h, 0, w, w, l2, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l1))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	m.T0[al].(func(*base.Module, i, i, i))(m, c, ak+h, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = K + x
	an = i(u(z+y) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(an)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(z)
	ao = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = K + ao
	ap = i(*H(p.Add(a, v(u(c))+10)))
	if u(ap) < u(z) {
		goto k
	}
	aq = i(*B(p.Add(a, v(u(c))+6)))
	if aq&40 != 0 {
		goto l
	}
	ar = i(*H(p.Add(a, v(u(c))+14)))
	C = ar
m:
	if C == 0 {
		goto n
	}
	base.MemoryCopy(m, t, l2, C)
n:
	*I(p.Add(a, v(u(l1))+1044)) = x
	f = 0
	goto b
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	w = t
	x = ae<<8&32512 | af
	goto d
i:
	F = 2
	*I(p.Add(a, v(u(l1))+4)) = d + F
	w = 0
	x = h + F
	goto d
a:
	return 0
k:
	U = *I(p.Add(a, v(u(l1))+1044))
	*B(p.Add(a, v(u(d))+1)) = b(U)
	az = i(u(U+y) >> 8)
	*B(p.Add(a, u(d))) = b(az)
	aA = i(*H(p.Add(a, v(u(c))+10)))
	V = *I(p.Add(a, v(u(l1))+1044))
	W = aA - V
	if W == 0 {
		goto o
	}
	base.MemoryFill(m, d+V, i(0), W)
o:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 8)))
	r = 1
	s = Fn61136(m, e, c, 3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if s == -1 {
		f = r
		goto b
	}
	aD = *I(p.Add(a, v(u(e))+4))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 8)))
	if aQ != aR {
		goto p
	}
	aE = Fn61134(m, e, c, s, 3, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	f = r
	goto b
l:
	A = *I(p.Add(a, v(u(c))+32))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 1))))
	if as != 0 {
		goto q
	}
	S = A
	T = l2
r:
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 2))))
	C = T - l2 + ay
	goto m
q:
	k = A
	o = l2
s:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+14)), 0, 2))))
	if L&16 != 0 {
		goto t
	}
	g = o
u:
	if L&41 == 0 {
		goto v
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if O == 255 {
		goto w
	}
	P = O
	Q = 1
x:
	q = g + Q + P
e:
	R = k + 28
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 1))))
	if ax != 0 {
		k = R
		o = q
		goto s
	}
	S = R
	T = q
	goto r
t:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	N = o + 1
	if at == 0 {
		q = N
		goto e
	}
	g = N
	goto u
v:
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 2))))
	q = g + aw
	goto e
w:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	P = au<<8 | av
	Q = 3
	goto x
c:
	aM = Fn61000(m, l0, l1+1052, t, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		f = r
		goto b
	}
	*I(p.Add(a, v(u(l1))+1048)) = 0
	aO = Fn61000(m, l0, l1, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = aO
	goto b
p:
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 556, 4)))
	aI = i(*H(p.Add(a, v(u(c))+10)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 708, 4)))
	aK = Fn52217(m, aH, d, aI, s, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		f = r
		goto b
	}
	goto c
	goto c
}
func Fn61056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, c, N, ax, ay, az, aA, O, aB, P, Q, aC, aD, aE, R, aF i
	var g, S, T, aG, h, aH, aI, aJ, aK, aL, aM, f, U, V, W, X i
	var aN, d, s, Y, Z, o, q, aO, aa, aP, aQ, aR, ab, k, ac, ad i
	var e, t, aS, aT, w, x, y, ae, af, ag, ah, ai, z, aj, A, ak i
	var r, al, aU, aV, C, D, E, am, an, ao, ap, aq, F, aW, ar, as i
	var l, n, aX, G, aY, aZ, a0, at i
	var a1, a2, K, L, au, av j
	aw = m.G0
	c = aw - 8272
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if N&16 == 0 {
		O = N
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = ax & -2305
	ay = Fn52085(m, l0+368, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto e
	}
	aA = *I(p.Add(a, v(u(l0))+296))
	O = aA
h:
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(aB)
	P = *I(p.Add(a, v(u(l0))+184))
	if O&4 != 0 {
		goto i
	}
	l = 0
	n = P
c:
	aX = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aX+496)), 0, 4))) = l
	G = n
j:
	aY = *I(p.Add(a, v(u(l0))+184))
	if G == aY {
		goto k
	}
	Fn9058(m, G)
	a = m.M
k:
	aZ = m.G1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+496)), 0, 4)))
	at = a0
l:
	m.G0 = c + 8272
	return at
e:
	at = -1
	goto l
a:
	return 0
i:
	Q = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 312, 4)))
	if aC == 0 {
		d = P
		goto m
	}
	aD = *I(p.Add(a, v(u(Q))+272))
	aE = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 312, 4)))
	if R != 0 {
		goto n
	}
	W = 0
o:
	X = Fn52206(m, aD+W, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	d = X
m:
	s = 0
	Y = Fn61038(m, l0, d, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = s
	a1 = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, v(u(c))+56)) = a1
	if Y == s {
		l = s
		n = d
		goto c
	}
	Z = 1
	o = Y
	q = d
p:
	aO = *I(p.Add(a, v(u(l0))+292))
	a2 = *J(p.Add(a, v(u(c))+56))
	aa = Fn61044(m, c+8, aO, a2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if u(aa) < 4 {
		goto q
	}
	if aa&20 == 0 {
		G = d
		goto j
	}
b:
	l = 123
	n = d
	goto c
n:
	aF = *I(p.Add(a, v(u(l0))+64))
	g = aF
	S = R * 12
	T = 0
r:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = l1 + aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	switch aH + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		f = 0
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = f
	U = f + T
	V = S + -12
	if V != 0 {
		g = g + 12
		S = V
		T = U
		goto r
	}
	W = U
	goto o
v:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = aM
	goto d
u:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	f = aK | aL<<16
	goto d
t:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	f = aJ
	goto d
s:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	f = aI
	goto d
q:
	if Z&1 == 0 {
		goto w
	}
	aQ = *I(p.Add(a, v(u(c))+28))
	if o != aQ {
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+32))
	k = aR
x:
	ac = *I(p.Add(a, v(u(l0))+292))
	K = *J(p.Add(a, v(u(c))+48))
	if 8193 <= u(k) {
		goto y
	}
	r = k
	av = K
	al = q
z:
	aU = Fn52216(m, ac, c+80, r, av, 4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto b
	}
	C = 0
	if r == C {
		F = C
		goto f
	}
	D = al
	E = c + 80
	am = r
A:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if an != ao {
		goto B
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		D = D + ap
		E = E + ap
		am = aq
		goto A
	}
	F = C
f:
	if F != 0 {
		goto b
	}
	aW = *I(p.Add(a, v(u(c))+32))
	ar = 0
	as = o - k
	if as != 0 {
		Z = ar
		o = as
		q = q + aW
		goto p
	}
	l = ar
	n = d
	goto c
w:
	ab = *I(p.Add(a, v(u(c))+32))
	if u(ab) <= u(o) {
		k = ab
		goto x
	}
	l = 127
	n = d
	goto c
y:
	ad = k
	e = 8192 - base.I32_wrap_i64(K)&4095
	L = K
	t = q
C:
	aS = Fn52216(m, ac, c+80, e, L, 4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto b
	}
	w = 0
	if e == w {
		z = w
		goto g
	}
	x = t
	y = c + 80
	ae = e
D:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if af != ag {
		goto E
	}
	ah = 1
	ai = ae + -1
	if ai != 0 {
		x = x + ah
		y = y + ah
		ae = ai
		goto D
	}
	z = w
g:
	if z != 0 {
		goto b
	}
	aj = t + e
	au = L + base.I64_extend_i32_u(e)
	A = ad - e
	ak = 8192
	if u(ak) < u(A) {
		ad = A
		e = ak
		L = au
		t = aj
		goto C
	}
	r = A
	av = au
	al = aj
	goto z
E:
	z = af - ag
	goto g
B:
	F = an - ao
	goto f
}
func Fn61213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var hq, k2, hr, k3, k4, O, k5, cx, hs, k6, k7, ht, hu, k8, cF, hv i
	var k9, gF, la, lb, hw, hx, hy, cG, gG, cy, hz, gH, dq, h, hA, hB i
	var lc, ld, le, lf, hC, dr, hD, hE, ds, hF, hG, hH, lg, lh, hI, hJ i
	var hK, li, lj, hL, hM, lk, hN, ll, lm, hO, ln, lo, lp, dt, du, dv i
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, hP, lq, hQ, hR i
	var lr, dI, k, l, hS, x, ls, lt, lu, lv, lw, lx, ly, lz, lA, hT i
	var hU, hV, P, hW, hX, hY, hZ, Q, h0, h1, h2, h3, h4, h5, lB, lC i
	var h6, h7, h8, lD, lE, h9, ia, ib, lF, lG, ic, id, ie, lH, lI, ig i
	var ih, lJ, dJ, lK, lL, dK, lM, lN, lO, lP, lQ, lR, lS, lT, lU, dL i
	var R, T, U, dM, dN, dO, dP, V, W, X, dQ, dR, dS, dT, Y, Z i
	var aa, dU, dV, dW, lV, gI, ii, t, lW, dX, n, o, ij, lX, ik, il i
	var gJ, im, in, gK, io, ip, gL, iq, ir, gM, is, dY, it, iu, iv, gN i
	var iw, dZ, ix, iy, iz, gO, iA, d0, iB, iC, iD, iE, gP, iF, d1, iG i
	var iH, iI, iJ, gQ, iK, lY, lZ, iL, gR, iM, l5, l6, iN, gS, gT, iO i
	var l7, l8, iP, gU, iQ, l9, ma, iR, gV, gW, mb, iS, mc, md, iT, iU i
	var me, mf, mg, iV, gX, mh, iW, mi, mj, iX, iY, mk, ml, mm, iZ, gY i
	var d2, d3, d4, d5, i0, d6, i1, gZ, d7, d8, d9, ea, i2, eb, i3, g0 i
	var ec, ed, ee, ef, i4, eg, i5, g1, eh, ei, ej, ek, i6, el, i7, g2 i
	var em, en, eo, ep, eq, er, es, et, eu, ev, mn, g3, i8, mo, ew, q i
	var r, i9, y, mp, mq, mr, ms, mt, mu, mv, mw, mx, ja, jb, jc, ab i
	var jd, je, jf, jg, ac, jh, ji, jj, jk, jl, jm, my, mz, jn, jo, jp i
	var mA, mB, jq, jr, js, mC, mD, jt, ju, jv, mE, mF, jw, jx, mG, ex i
	var mH, mI, ey, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, ez, ad, ae, af i
	var eA, eB, eC, eD, ag, ah, ai, eE, eF, eG, eH, aj, ak, al, eI, eJ i
	var eK, mS, g4, jy, w, mT, eL, s, jz, jA, mU, mV, mW, mX, jB, eM i
	var jC, jD, eN, jE, jF, jG, mY, mZ, jH, jI, jJ, m0, m1, jK, jL, m2 i
	var jM, m3, m4, jN, m5, m6, m7, eO, eP, eQ, eR, eS, eT, eU, eV, eW i
	var eX, eY, eZ, e0, e1, e2, jO, m8, jP, jQ, g5, jR, m9, C, D, E i
	var F, G, cH, e, g, jS, c, na, cI, cJ, cK, cL, cM, cN, cO, cP i
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, am, cQ, j4, cR, j5 i
	var cS, j6, cT, j7, an, cU, j8, cV, j9, cW, ka, cX, kb, kc, kd, ke i
	var kf, kg, kh, ki, kj, kk, kl, nb, nc, km, cz, kn, nd, ne, ko, cA i
	var kp, nf, ng, kq, cB, kr, nh, ni, ks, cC, nj, e3, nk, nl, e4, cY i
	var nm, nn, no, cZ, np, nq, nr, c0, ns, nt, nu, c1, e5, ao, ap, aq i
	var c2, e6, c3, e7, c4, e8, c5, e9, ar, as, at, c6, fa, c7, fb, c8 i
	var fc, c9, fd, au, av, aw, fe, ff, fg, kt, nv, g6, ku, kv, kw, g7 i
	var g8, g9, ha, nw, hb, hc, kx, ky, kz, kA, kB, b, nx, ny, kC i
	var nz, kD, kE, ax, fh, fi, fj, fk, fl, fm, fn, ay, az, fo, fp, fq j
	var fr, fs, ft, fu, aA, aB, fv, fw, fx, fy, fz, fA, fB, aC, aD, aE j
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU j
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba j
	var fC, fD, fE, fF, fG, fH, fI, kF, bb, kG, hd, bc, fJ, fK, fL, fM j
	var fN, fO, fP, kH, bd, kI, he, be, fQ, fR, fS, fT, fU, fV, fW, kJ j
	var bf, kK, hf, bg, fX, fY, fZ, f0, f1, f2, f3, kL, bh, kM, hg, bi j
	var f4, f5, f6, f7, f8, f9, ga, bj, bk, gb, gc, gd, ge, gf, gg, gh j
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA j
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ j
	var bR, bS, bT, gi, gj, gk, gl, gm, gn, gp, bU, bV, gq, gr, gs, gt j
	var gu, gv, gw, bW, bX, gx, gy, gz, gA, gB, gC, gD, bY, nA, bZ, b0 j
	var b1, b2, b3, b4, b5, b6, da, b7, db, b8, dc, b9, dd, ca, cb, cc j
	var cd, ce, cf, cg, ch, de, ci, df, cj, dg, ck, dh, cl, cm, cn, co j
	var cp, cq, cr, cs, ct, cu, cv, kN, kO, cD j
	var cw, z, K, hh, kP, gE, kQ, hi, kR, kS, hj, kT, kU, hk, L, kV d
	var hl, hm, A, N, hn, kW, kX, cE, di, dj, dk, dl d
	var kY, kZ, ho, k0, k1, hp, dm, dn, do, dp f
	hq = m.G0
	if l4&4096 == 0 {
		goto u
	}
	k2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	nz = *J(p.Add(a, base.MemoryEA(m, v(u(k2)), 0, 8)))
	cD = nz
k:
	m.G0 = hq
	return cD
u:
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k3 = *I(p.Add(a, base.MemoryEA(m, v(u(hr)), 124, 4)))
	kD = *J(p.Add(a, base.MemoryEA(m, v(u(k3+l1<<3)), 0, 8)))
	if kD == -1 {
		goto l
	}
	k4 = *I(p.Add(a, base.MemoryEA(m, v(u(hr)), 412, 4)))
	O = k4 + l1*68
	k5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 10, 2))))
	cx = hq - (k5+15)&131056
	m.G0 = cx
	hs = 0
	k6 = Fn61133(m, l0, O, kD, 3, cx, hs)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto v
	}
	if k6 == 0 {
		goto l
	}
	ht = i(*S(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	hu = *I(p.Add(a, u(l0)))
	if -1 < ht {
		cF = hs
		goto w
	}
	k8 = *I(p.Add(a, base.MemoryEA(m, v(u(hu)), 300, 4)))
	cF = k8
w:
	hv = cx + cF + 2
	k9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 1, 1))))
	gF = cx + ht&255<<8&32512 + k9
	if u(gF) <= u(hv) {
		goto x
	}
	la = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 14, 2))))
	lb = *I(p.Add(a, base.MemoryEA(m, v(u(hu)), 296, 4)))
	hw = la - lb
	hx = l4 & 10240
	hy = l4 & 1536
	kE = 0
	cG = hv
	gG = 0
y:
	cy = cG
	hz = gG
	cw = d(0)
z:
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	if cF == 0 {
		goto A
	}
	if 1 <= l3 {
		goto B
	}
	gE = d(1)
C:
	if base.F64_ne(gE, d(0)) != 0 {
		goto D
	}
	if hy == 0 {
		goto E
	}
	cE = base.F64_add(cw, d(1))
m:
	g5 = hz + 1
	jR = cy + hw + cF
	if u(jR) < u(gF) {
		cy = jR
		hz = g5
		cw = cE
		goto z
	}
	if g5 == 0 {
		cD = -1
		goto k
	}
	m9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	nA = *J(p.Add(a, base.MemoryEA(m, v(u(m9)), 0, 8)))
	cD = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_div(cE, base.F64_convert_i32_u(g5)), base.F64_convert_i64_u(nA)))
	goto k
l:
	cD = -1
	goto k
v:
	return 0
x:
	if cF != 0 {
		goto F
	}
	kO = 0
G:
	cD = kO
	goto k
A:
	if l3 < 1 {
		g7 = gH
		g8 = l2
		g9 = cG
		goto n
	}
	C = l4 & 4096
	D = l4 & 8192
	E = l4 & 2048
	F = l4 & 512
	G = l4 & 1024
	cH = gH
	e = l2
	g = cG
	jS = l3
H:
	c = 1
	na = i(*B(p.Add(a, base.MemoryEA(m, v(u(cH+20)), 0, 1))))
	switch na {
	case 0:
		goto I
	default:
		b = c
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
		goto S
	case 13:
		goto T
	case 14:
		goto U
	}
a:
	kN = kE + base.I64_extend_i32_u(base.B2i32(b == 0))
	nx = *I(p.Add(a, u(l0)))
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(nx)), 296, 4)))
	kC = cG + hw + ny
	if u(kC) < u(gF) {
		kE = kN
		cG = kC
		gG = gG + 1
		goto y
	}
	cD = kN
	goto k
D:
	if hy == 0 {
		goto V
	}
	lW = *I(p.Add(a, v(u(O))+32))
	if 1 <= l3 {
		goto W
	}
	hm = d(1)
q:
	cE = base.F64_add(cw, base.F64_div(hm, gE))
	goto m
B:
	dq = gH + 16
	h = cy
	hA = l3
	z = d(1)
X:
	hB = i(*B(p.Add(a, base.MemoryEA(m, v(u(dq+4)), 0, 1))))
	switch hB {
	case 0:
		hh = z
		hP = hB
		goto r
	default:
		kP = d(-1)
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	}
ak:
	gE = kP
	goto C
al:
	kP = hh
	goto ak
r:
	lq = i(*H(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 2))))
	hQ = lq << 1
	hR = hP - hQ
	if 0 < hR {
		dq = dq + 56
		h = h + hQ
		hA = hR
		z = hh
		goto X
	}
	goto al
e:
	hh = K
	hP = hA
	goto r
ac:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	fv = 56
	fw = 65280
	fx = 40
	fy = 16711680
	fz = 24
	fA = 4278190080
	fB = 8
	aC = *J(p.Add(a, u(h)))
	K = base.F64_mul(z, base.F64_sub(base.F64_reinterpret_i64(aB<<(uint(fv)%64)|aB&fw<<(uint(fx)%64)|(aB&fy<<(uint(fz)%64)|aB&fA<<(uint(fB)%64))|(j(v(aB)>>(uint(fB)%64))&fA|j(v(aB)>>(uint(fz)%64))&fy|(j(v(aB)>>(uint(fx)%64))&fw|j(v(aB)>>(uint(fv)%64))))), base.F64_reinterpret_i64(aC<<(uint(fv)%64)|aC&fw<<(uint(fx)%64)|(aC&fy<<(uint(fz)%64)|aC&fA<<(uint(fB)%64))|(j(v(aC)>>(uint(fB)%64))&fA|j(v(aC)>>(uint(fz)%64))&fy|(j(v(aC)>>(uint(fx)%64))&fw|j(v(aC)>>(uint(fv)%64)))))))
	goto e
ab:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	dE = 24
	dF = 65280
	dG = 8
	dH = *I(p.Add(a, u(h)))
	K = base.F64_mul(z, base.F64_sub(base.F64_promote_f32(base.F32_reinterpret_i32(dD<<(uint(dE)%32)|dD&dF<<(uint(dG)%32)|(i(u(dD)>>(uint(dG)%32))&dF|i(u(dD)>>(uint(dE)%32))))), base.F64_promote_f32(base.F32_reinterpret_i32(dH<<(uint(dE)%32)|dH&dF<<(uint(dG)%32)|(i(u(dH)>>(uint(dG)%32))&dF|i(u(dH)>>(uint(dE)%32)))))))
	goto e
ag:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	fo = 56
	fp = 65280
	fq = 40
	fr = 16711680
	fs = 24
	ft = 4278190080
	fu = 8
	aA = *J(p.Add(a, u(h)))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i64_u(az<<(uint(fo)%64)|az&fp<<(uint(fq)%64)|(az&fr<<(uint(fs)%64)|az&ft<<(uint(fu)%64))|(j(v(az)>>(uint(fu)%64))&ft|j(v(az)>>(uint(fs)%64))&fr|(j(v(az)>>(uint(fq)%64))&fp|j(v(az)>>(uint(fo)%64))))), base.F64_convert_i64_u(aA<<(uint(fo)%64)|aA&fp<<(uint(fq)%64)|(aA&fr<<(uint(fs)%64)|aA&ft<<(uint(fu)%64))|(j(v(aA)>>(uint(fu)%64))&ft|j(v(aA)>>(uint(fs)%64))&fr|(j(v(aA)>>(uint(fq)%64))&fp|j(v(aA)>>(uint(fo)%64)))))))
	goto e
af:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	fh = 56
	fi = 65280
	fj = 40
	fk = 16711680
	fl = 24
	fm = 4278190080
	fn = 8
	ay = *J(p.Add(a, u(h)))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i64_s(ax<<(uint(fh)%64)|ax&fi<<(uint(fj)%64)|(ax&fk<<(uint(fl)%64)|ax&fm<<(uint(fn)%64))|(j(v(ax)>>(uint(fn)%64))&fm|j(v(ax)>>(uint(fl)%64))&fk|(j(v(ax)>>(uint(fj)%64))&fi|j(v(ax)>>(uint(fh)%64))))), base.F64_convert_i64_s(ay<<(uint(fh)%64)|ay&fi<<(uint(fj)%64)|(ay&fk<<(uint(fl)%64)|ay&fm<<(uint(fn)%64))|(j(v(ay)>>(uint(fn)%64))&fm|j(v(ay)>>(uint(fl)%64))&fk|(j(v(ay)>>(uint(fj)%64))&fi|j(v(ay)>>(uint(fh)%64)))))))
	goto e
ae:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	dz = 24
	dA = 65280
	dB = 8
	dC = *I(p.Add(a, u(h)))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i32_u(dy<<(uint(dz)%32)|dy&dA<<(uint(dB)%32)|(i(u(dy)>>(uint(dB)%32))&dA|i(u(dy)>>(uint(dz)%32)))), base.F64_convert_i32_u(dC<<(uint(dz)%32)|dC&dA<<(uint(dB)%32)|(i(u(dC)>>(uint(dB)%32))&dA|i(u(dC)>>(uint(dz)%32))))))
	goto e
aa:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	du = 24
	dv = 65280
	dw = 8
	dx = *I(p.Add(a, u(h)))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i32_s(dt<<(uint(du)%32)|dt&dv<<(uint(dw)%32)|(i(u(dt)>>(uint(dw)%32))&dv|i(u(dt)>>(uint(du)%32)))), base.F64_convert_i32_s(dx<<(uint(du)%32)|dx&dv<<(uint(dw)%32)|(i(u(dx)>>(uint(dw)%32))&dv|i(u(dx)>>(uint(du)%32))))))
	goto e
ai:
	lk = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	hN = 8
	ll = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	lm = i(*B(p.Add(a, v(u(h))+3)))
	hO = 16
	ln = i(*B(p.Add(a, v(u(h))+1)))
	lo = i(*B(p.Add(a, v(u(h))+2)))
	lp = i(*B(p.Add(a, u(h))))
	K = base.F64_mul(z, base.F64_convert_i32_s(lk<<(uint(hN)%32)|ll|lm<<(uint(hO)%32)-(ln<<(uint(hN)%32)|lo|lp<<(uint(hO)%32))))
	goto e
ah:
	hH = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	lg = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	lh = i(*B(p.Add(a, v(u(h))+4)))
	hI = hH&255<<16 | lg | lh<<8
	if hH < 0 {
		goto am
	}
	hJ = hI
an:
	hK = i(*S(p.Add(a, u(h))))
	li = i(*B(p.Add(a, v(u(h))+2)))
	lj = i(*B(p.Add(a, v(u(h))+1)))
	hL = hK&255<<16 | li | lj<<8
	if hK < 0 {
		goto ao
	}
	hM = hL
ap:
	K = base.F64_mul(z, base.F64_convert_i32_s(hJ-hM))
	goto e
ad:
	hE = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 2))))
	ds = 8
	hF = 65535
	hG = i(*H(p.Add(a, u(h))))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i32_u((hE<<(uint(ds)%32)|i(u(hE)>>(uint(ds)%32)))&hF), base.F64_convert_i32_u((hG<<(uint(ds)%32)|i(u(hG)>>(uint(ds)%32)))&hF)))
	goto e
Z:
	hC = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 2))))
	dr = 8
	hD = i(*H(p.Add(a, u(h))))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i32_s(base.I32_extend16_s(hC<<(uint(dr)%32)|i(u(hC)>>(uint(dr)%32)))), base.F64_convert_i32_s(base.I32_extend16_s(hD<<(uint(dr)%32)|i(u(hD)>>(uint(dr)%32))))))
	goto e
Y:
	le = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	lf = i(*B(p.Add(a, u(h))))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i32_u(le), base.F64_convert_i32_u(lf)))
	goto e
aj:
	lc = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	ld = i(*S(p.Add(a, u(h))))
	K = base.F64_mul(z, base.F64_sub(base.F64_convert_i32_s(lc), base.F64_convert_i32_s(ld)))
	goto e
am:
	hJ = hI | -16777216
	goto an
ao:
	hM = hL | -16777216
	goto ap
E:
	if hx == 0 {
		goto l
	}
	lr = *I(p.Add(a, v(u(O))+32))
	if l3 < 1 {
		goto o
	}
	dI = lr
	k = l2
	l = cy
	hS = l3
aq:
	x = 1
	ls = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI+20)), 0, 1))))
	switch ls {
	case 0:
		goto o
	default:
		t = x
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 8:
		goto aw
	case 9:
		goto ax
	case 10:
		goto ay
	case 11:
		goto az
	case 12:
		goto aA
	case 13:
		goto aB
	case 14:
		goto aC
	}
c:
	if t != 0 {
		goto aD
	}
	kQ = base.F64_add(cw, d(1))
aE:
	cE = kQ
	goto m
o:
	t = 0
	goto c
f:
	lV = i(*H(p.Add(a, base.MemoryEA(m, v(u(dI+16)), 0, 2))))
	gI = lV << 1
	ii = hS - gI
	if 0 < ii {
		dI = dI + 56
		k = k + gI
		l = l + gI
		hS = ii
		goto aq
	}
	goto o
av:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	a0 = 56
	a1 = 65280
	a2 = 40
	a3 = 16711680
	a4 = 24
	a5 = 4278190080
	a6 = 8
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	a8 = *J(p.Add(a, u(k)))
	a9 = *J(p.Add(a, u(l)))
	if base.F64_gt(base.F64_reinterpret_i64(a9<<(uint(a0)%64)|a9&a1<<(uint(a2)%64)|(a9&a3<<(uint(a4)%64)|a9&a5<<(uint(a6)%64))|(j(v(a9)>>(uint(a6)%64))&a5|j(v(a9)>>(uint(a4)%64))&a3|(j(v(a9)>>(uint(a2)%64))&a1|j(v(a9)>>(uint(a0)%64))))), base.F64_reinterpret_i64(a8<<(uint(a0)%64)|a8&a1<<(uint(a2)%64)|(a8&a3<<(uint(a4)%64)|a8&a5<<(uint(a6)%64))|(j(v(a8)>>(uint(a6)%64))&a5|j(v(a8)>>(uint(a4)%64))&a3|(j(v(a8)>>(uint(a2)%64))&a1|j(v(a8)>>(uint(a0)%64)))))) != 0 {
		t = x
		goto c
	}
	if base.F64_lt(base.F64_reinterpret_i64(a7<<(uint(a0)%64)|a7&a1<<(uint(a2)%64)|(a7&a3<<(uint(a4)%64)|a7&a5<<(uint(a6)%64))|(j(v(a7)>>(uint(a6)%64))&a5|j(v(a7)>>(uint(a4)%64))&a3|(j(v(a7)>>(uint(a2)%64))&a1|j(v(a7)>>(uint(a0)%64))))), base.F64_reinterpret_i64(aZ<<(uint(a0)%64)|aZ&a1<<(uint(a2)%64)|(aZ&a3<<(uint(a4)%64)|aZ&a5<<(uint(a6)%64))|(j(v(aZ)>>(uint(a6)%64))&a5|j(v(aZ)>>(uint(a4)%64))&a3|(j(v(aZ)>>(uint(a2)%64))&a1|j(v(aZ)>>(uint(a0)%64)))))) == 0 {
		goto f
	}
	t = x
	goto c
au:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Y = 24
	Z = 65280
	aa = 8
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	dV = *I(p.Add(a, u(k)))
	dW = *I(p.Add(a, u(l)))
	if base.F32_gt(base.F32_reinterpret_i32(dW<<(uint(Y)%32)|dW&Z<<(uint(aa)%32)|(i(u(dW)>>(uint(aa)%32))&Z|i(u(dW)>>(uint(Y)%32)))), base.F32_reinterpret_i32(dV<<(uint(Y)%32)|dV&Z<<(uint(aa)%32)|(i(u(dV)>>(uint(aa)%32))&Z|i(u(dV)>>(uint(Y)%32))))) != 0 {
		t = x
		goto c
	}
	if base.F32_lt(base.F32_reinterpret_i32(dU<<(uint(Y)%32)|dU&Z<<(uint(aa)%32)|(i(u(dU)>>(uint(aa)%32))&Z|i(u(dU)>>(uint(Y)%32)))), base.F32_reinterpret_i32(dT<<(uint(Y)%32)|dT&Z<<(uint(aa)%32)|(i(u(dT)>>(uint(aa)%32))&Z|i(u(dT)>>(uint(Y)%32))))) == 0 {
		goto f
	}
	t = x
	goto c
az:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	aP = 56
	aQ = 65280
	aR = 40
	aS = 16711680
	aT = 24
	aU = 4278190080
	aV = 8
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aX = *J(p.Add(a, u(k)))
	aY = *J(p.Add(a, u(l)))
	if v(aX<<(uint(aP)%64)|aX&aQ<<(uint(aR)%64)|(aX&aS<<(uint(aT)%64)|aX&aU<<(uint(aV)%64))|(j(v(aX)>>(uint(aV)%64))&aU|j(v(aX)>>(uint(aT)%64))&aS|(j(v(aX)>>(uint(aR)%64))&aQ|j(v(aX)>>(uint(aP)%64))))) < v(aY<<(uint(aP)%64)|aY&aQ<<(uint(aR)%64)|(aY&aS<<(uint(aT)%64)|aY&aU<<(uint(aV)%64))|(j(v(aY)>>(uint(aV)%64))&aU|j(v(aY)>>(uint(aT)%64))&aS|(j(v(aY)>>(uint(aR)%64))&aQ|j(v(aY)>>(uint(aP)%64))))) {
		t = x
		goto c
	}
	if v(aO<<(uint(aP)%64)|aO&aQ<<(uint(aR)%64)|(aO&aS<<(uint(aT)%64)|aO&aU<<(uint(aV)%64))|(j(v(aO)>>(uint(aV)%64))&aU|j(v(aO)>>(uint(aT)%64))&aS|(j(v(aO)>>(uint(aR)%64))&aQ|j(v(aO)>>(uint(aP)%64))))) <= v(aW<<(uint(aP)%64)|aW&aQ<<(uint(aR)%64)|(aW&aS<<(uint(aT)%64)|aW&aU<<(uint(aV)%64))|(j(v(aW)>>(uint(aV)%64))&aU|j(v(aW)>>(uint(aT)%64))&aS|(j(v(aW)>>(uint(aR)%64))&aQ|j(v(aW)>>(uint(aP)%64))))) {
		goto f
	}
	t = x
	goto c
ay:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aM = *J(p.Add(a, u(k)))
	aN = *J(p.Add(a, u(l)))
	if aM<<(uint(aE)%64)|aM&aF<<(uint(aG)%64)|(aM&aH<<(uint(aI)%64)|aM&aJ<<(uint(aK)%64))|(j(v(aM)>>(uint(aK)%64))&aJ|j(v(aM)>>(uint(aI)%64))&aH|(j(v(aM)>>(uint(aG)%64))&aF|j(v(aM)>>(uint(aE)%64)))) < aN<<(uint(aE)%64)|aN&aF<<(uint(aG)%64)|(aN&aH<<(uint(aI)%64)|aN&aJ<<(uint(aK)%64))|(j(v(aN)>>(uint(aK)%64))&aJ|j(v(aN)>>(uint(aI)%64))&aH|(j(v(aN)>>(uint(aG)%64))&aF|j(v(aN)>>(uint(aE)%64)))) {
		t = x
		goto c
	}
	if aD<<(uint(aE)%64)|aD&aF<<(uint(aG)%64)|(aD&aH<<(uint(aI)%64)|aD&aJ<<(uint(aK)%64))|(j(v(aD)>>(uint(aK)%64))&aJ|j(v(aD)>>(uint(aI)%64))&aH|(j(v(aD)>>(uint(aG)%64))&aF|j(v(aD)>>(uint(aE)%64)))) <= aL<<(uint(aE)%64)|aL&aF<<(uint(aG)%64)|(aL&aH<<(uint(aI)%64)|aL&aJ<<(uint(aK)%64))|(j(v(aL)>>(uint(aK)%64))&aJ|j(v(aL)>>(uint(aI)%64))&aH|(j(v(aL)>>(uint(aG)%64))&aF|j(v(aL)>>(uint(aE)%64)))) {
		goto f
	}
	t = x
	goto c
ax:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	V = 24
	W = 65280
	X = 8
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	dR = *I(p.Add(a, u(k)))
	dS = *I(p.Add(a, u(l)))
	if u(dR<<(uint(V)%32)|dR&W<<(uint(X)%32)|(i(u(dR)>>(uint(X)%32))&W|i(u(dR)>>(uint(V)%32)))) < u(dS<<(uint(V)%32)|dS&W<<(uint(X)%32)|(i(u(dS)>>(uint(X)%32))&W|i(u(dS)>>(uint(V)%32)))) {
		t = x
		goto c
	}
	if u(dP<<(uint(V)%32)|dP&W<<(uint(X)%32)|(i(u(dP)>>(uint(X)%32))&W|i(u(dP)>>(uint(V)%32)))) <= u(dQ<<(uint(V)%32)|dQ&W<<(uint(X)%32)|(i(u(dQ)>>(uint(X)%32))&W|i(u(dQ)>>(uint(V)%32)))) {
		goto f
	}
	t = x
	goto c
at:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	R = 24
	T = 65280
	U = 8
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	dN = *I(p.Add(a, u(k)))
	dO = *I(p.Add(a, u(l)))
	if dN<<(uint(R)%32)|dN&T<<(uint(U)%32)|(i(u(dN)>>(uint(U)%32))&T|i(u(dN)>>(uint(R)%32))) < dO<<(uint(R)%32)|dO&T<<(uint(U)%32)|(i(u(dO)>>(uint(U)%32))&T|i(u(dO)>>(uint(R)%32))) {
		t = x
		goto c
	}
	if dL<<(uint(R)%32)|dL&T<<(uint(U)%32)|(i(u(dL)>>(uint(U)%32))&T|i(u(dL)>>(uint(R)%32))) <= dM<<(uint(R)%32)|dM&T<<(uint(U)%32)|(i(u(dM)>>(uint(U)%32))&T|i(u(dM)>>(uint(R)%32))) {
		goto f
	}
	t = x
	goto c
aB:
	lJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	dJ = 8
	lK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	lL = i(*B(p.Add(a, v(u(k))+3)))
	dK = 16
	lM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	lN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	lO = i(*B(p.Add(a, v(u(l))+3)))
	lP = i(*B(p.Add(a, v(u(k))+1)))
	lQ = i(*B(p.Add(a, v(u(k))+2)))
	lR = i(*B(p.Add(a, u(k))))
	lS = i(*B(p.Add(a, v(u(l))+1)))
	lT = i(*B(p.Add(a, v(u(l))+2)))
	lU = i(*B(p.Add(a, u(l))))
	if u(lP<<(uint(dJ)%32)|lQ|lR<<(uint(dK)%32)) < u(lS<<(uint(dJ)%32)|lT|lU<<(uint(dK)%32)) {
		t = x
		goto c
	}
	if u(lJ<<(uint(dJ)%32)|lK|lL<<(uint(dK)%32)) <= u(lM<<(uint(dJ)%32)|lN|lO<<(uint(dK)%32)) {
		goto f
	}
	t = x
	goto c
aA:
	h5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	lB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	lC = i(*B(p.Add(a, v(u(k))+4)))
	h6 = h5&255<<16 | lB | lC<<8
	if h5 < 0 {
		goto aF
	}
	h7 = h6
aG:
	h8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	lD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	lE = i(*B(p.Add(a, v(u(l))+4)))
	h9 = h8&255<<16 | lD | lE<<8
	if h8 < 0 {
		goto aH
	}
	ia = h9
aI:
	ib = i(*S(p.Add(a, u(k))))
	lF = i(*B(p.Add(a, v(u(k))+2)))
	lG = i(*B(p.Add(a, v(u(k))+1)))
	ic = ib&255<<16 | lF | lG<<8
	if ib < 0 {
		goto aJ
	}
	id = ic
aK:
	ie = i(*S(p.Add(a, u(l))))
	lH = i(*B(p.Add(a, v(u(l))+2)))
	lI = i(*B(p.Add(a, v(u(l))+1)))
	ig = ie&255<<16 | lH | lI<<8
	if ie < 0 {
		goto aL
	}
	ih = ig
aM:
	if id < ih {
		t = x
		goto c
	}
	if h7 <= ia {
		goto f
	}
	t = x
	goto c
aw:
	hZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	Q = 8
	h0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	h1 = i(*H(p.Add(a, u(k))))
	h2 = i(*H(p.Add(a, u(l))))
	h3 = 65535
	if u((h1<<(uint(Q)%32)|i(u(h1)>>(uint(Q)%32)))&h3) < u((h2<<(uint(Q)%32)|i(u(h2)>>(uint(Q)%32)))&h3) {
		t = x
		goto c
	}
	h4 = 65535
	if u((hZ<<(uint(Q)%32)|i(u(hZ)>>(uint(Q)%32)))&h4) <= u((h0<<(uint(Q)%32)|i(u(h0)>>(uint(Q)%32)))&h4) {
		goto f
	}
	t = x
	goto c
as:
	hV = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	P = 8
	hW = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	hX = i(*H(p.Add(a, u(k))))
	hY = i(*H(p.Add(a, u(l))))
	if base.I32_extend16_s(hX<<(uint(P)%32)|i(u(hX)>>(uint(P)%32))) < base.I32_extend16_s(hY<<(uint(P)%32)|i(u(hY)>>(uint(P)%32))) {
		t = x
		goto c
	}
	if base.I32_extend16_s(hV<<(uint(P)%32)|i(u(hV)>>(uint(P)%32))) <= base.I32_extend16_s(hW<<(uint(P)%32)|i(u(hW)>>(uint(P)%32))) {
		goto f
	}
	t = x
	goto c
ar:
	lx = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	ly = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	lz = i(*B(p.Add(a, u(k))))
	lA = i(*B(p.Add(a, u(l))))
	hT = 255
	if u(lz&hT) < u(lA&hT) {
		t = x
		goto c
	}
	hU = 255
	if u(lx&hU) <= u(ly&hU) {
		goto f
	}
	t = x
	goto c
aC:
	lt = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	lu = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	lv = i(*S(p.Add(a, u(k))))
	lw = i(*S(p.Add(a, u(l))))
	if lv < lw {
		t = x
		goto c
	}
	if lt <= lu {
		goto f
	}
	t = x
	goto c
aF:
	h7 = h6 | -16777216
	goto aG
aH:
	ia = h9 | -16777216
	goto aI
aJ:
	id = ic | -16777216
	goto aK
aL:
	ih = ig | -16777216
	goto aM
aD:
	kQ = cw
	goto aE
V:
	if hx == 0 {
		goto l
	}
	mo = *I(p.Add(a, v(u(O))+32))
	if l3 < 1 {
		goto p
	}
	ew = mo
	q = l2
	r = cy
	i9 = l3
aN:
	y = 1
	mp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ew+20)), 0, 1))))
	switch mp {
	case 0:
		goto p
	default:
		w = y
	case 2:
		goto aO
	case 3:
		goto aP
	case 4:
		goto aQ
	case 5:
		goto aR
	case 6:
		goto aS
	case 8:
		goto aT
	case 9:
		goto aU
	case 10:
		goto aV
	case 11:
		goto aW
	case 12:
		goto aX
	case 13:
		goto aY
	case 14:
		goto aZ
	}
d:
	if w != 0 {
		cE = cw
		goto m
	}
	mT = *I(p.Add(a, v(u(O))+32))
	if 1 <= l3 {
		goto a0
	}
	kX = d(1)
a1:
	cE = base.F64_add(cw, base.F64_div(kX, gE))
	goto m
W:
	dX = lW + 16
	n = l2
	o = cy
	ij = l3
	hi = d(1)
a2:
	lX = i(*B(p.Add(a, base.MemoryEA(m, v(u(dX+4)), 0, 1))))
	switch lX {
	case 0:
		hl = hi
		goto s
	default:
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
		goto a5
	case 5:
		goto a6
	case 6:
		goto a7
	case 8:
		goto a8
	case 9:
		goto a9
	case 10:
		goto ba
	case 11:
		goto bb
	case 12:
		goto bc
	case 13:
		goto bd
	case 14:
		goto be
	}
	hl = d(-1)
s:
	hm = hl
	goto q
g:
	hm = d(0)
	goto q
h:
	kV = base.F64_mul(hi, L)
	mn = i(*H(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 2))))
	g3 = mn << 1
	i8 = ij - g3
	if 0 < i8 {
		dX = dX + 56
		n = n + g3
		o = o + g3
		ij = i8
		hi = kV
		goto a2
	}
	hl = kV
	goto s
a7:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	f4 = 56
	f5 = 65280
	f6 = 40
	f7 = 16711680
	f8 = 24
	f9 = 4278190080
	ga = 8
	kR = base.F64_reinterpret_i64(bi<<(uint(f4)%64) | bi&f5<<(uint(f6)%64) | (bi&f7<<(uint(f8)%64) | bi&f9<<(uint(ga)%64)) | (j(v(bi)>>(uint(ga)%64))&f9 | j(v(bi)>>(uint(f8)%64))&f7 | (j(v(bi)>>(uint(f6)%64))&f5 | j(v(bi)>>(uint(f4)%64)))))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	kS = base.F64_reinterpret_i64(bj<<(uint(f4)%64) | bj&f5<<(uint(f6)%64) | (bj&f7<<(uint(f8)%64) | bj&f9<<(uint(ga)%64)) | (j(v(bj)>>(uint(ga)%64))&f9 | j(v(bj)>>(uint(f8)%64))&f7 | (j(v(bj)>>(uint(f6)%64))&f5 | j(v(bj)>>(uint(f4)%64)))))
	if base.F64_lt(kS, kR) != 0 {
		goto bf
	}
	hj = kS
bg:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	gb = 56
	gc = 65280
	gd = 40
	ge = 16711680
	gf = 24
	gg = 4278190080
	gh = 8
	kT = base.F64_reinterpret_i64(bk<<(uint(gb)%64) | bk&gc<<(uint(gd)%64) | (bk&ge<<(uint(gf)%64) | bk&gg<<(uint(gh)%64)) | (j(v(bk)>>(uint(gh)%64))&gg | j(v(bk)>>(uint(gf)%64))&ge | (j(v(bk)>>(uint(gd)%64))&gc | j(v(bk)>>(uint(gb)%64)))))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	kU = base.F64_reinterpret_i64(bl<<(uint(gb)%64) | bl&gc<<(uint(gd)%64) | (bl&ge<<(uint(gf)%64) | bl&gg<<(uint(gh)%64)) | (j(v(bl)>>(uint(gh)%64))&gg | j(v(bl)>>(uint(gf)%64))&ge | (j(v(bl)>>(uint(gd)%64))&gc | j(v(bl)>>(uint(gb)%64)))))
	if base.F64_lt(kT, kU) != 0 {
		goto bh
	}
	hk = kU
bi:
	if base.F64_ge(hj, hk) != 0 {
		goto g
	}
	L = base.F64_sub(hk, hj)
	goto h
a6:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	en = 24
	eo = 65280
	ep = 8
	kY = base.F32_reinterpret_i32(em<<(uint(en)%32) | em&eo<<(uint(ep)%32) | (i(u(em)>>(uint(ep)%32))&eo | i(u(em)>>(uint(en)%32))))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	kZ = base.F32_reinterpret_i32(eq<<(uint(en)%32) | eq&eo<<(uint(ep)%32) | (i(u(eq)>>(uint(ep)%32))&eo | i(u(eq)>>(uint(en)%32))))
	if base.F32_lt(kZ, kY) != 0 {
		goto bj
	}
	ho = kZ
bk:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	es = 24
	et = 65280
	eu = 8
	k0 = base.F32_reinterpret_i32(er<<(uint(es)%32) | er&et<<(uint(eu)%32) | (i(u(er)>>(uint(eu)%32))&et | i(u(er)>>(uint(es)%32))))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	k1 = base.F32_reinterpret_i32(ev<<(uint(es)%32) | ev&et<<(uint(eu)%32) | (i(u(ev)>>(uint(eu)%32))&et | i(u(ev)>>(uint(es)%32))))
	if base.F32_lt(k0, k1) != 0 {
		goto bl
	}
	hp = k1
bm:
	if base.F32_ge(ho, hp) != 0 {
		goto g
	}
	L = base.F64_promote_f32(base.F32_sub(hp, ho))
	goto h
bb:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	fQ = 56
	fR = 65280
	fS = 40
	fT = 16711680
	fU = 24
	fV = 4278190080
	fW = 8
	kJ = be<<(uint(fQ)%64) | be&fR<<(uint(fS)%64) | (be&fT<<(uint(fU)%64) | be&fV<<(uint(fW)%64)) | (j(v(be)>>(uint(fW)%64))&fV | j(v(be)>>(uint(fU)%64))&fT | (j(v(be)>>(uint(fS)%64))&fR | j(v(be)>>(uint(fQ)%64))))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	kK = bf<<(uint(fQ)%64) | bf&fR<<(uint(fS)%64) | (bf&fT<<(uint(fU)%64) | bf&fV<<(uint(fW)%64)) | (j(v(bf)>>(uint(fW)%64))&fV | j(v(bf)>>(uint(fU)%64))&fT | (j(v(bf)>>(uint(fS)%64))&fR | j(v(bf)>>(uint(fQ)%64))))
	if kJ < kK {
		goto bn
	}
	hf = kK
bo:
	bg = *J(p.Add(a, u(n)))
	fX = 56
	fY = 65280
	fZ = 40
	f0 = 16711680
	f1 = 24
	f2 = 4278190080
	f3 = 8
	kL = bg<<(uint(fX)%64) | bg&fY<<(uint(fZ)%64) | (bg&f0<<(uint(f1)%64) | bg&f2<<(uint(f3)%64)) | (j(v(bg)>>(uint(f3)%64))&f2 | j(v(bg)>>(uint(f1)%64))&f0 | (j(v(bg)>>(uint(fZ)%64))&fY | j(v(bg)>>(uint(fX)%64))))
	bh = *J(p.Add(a, u(o)))
	kM = bh<<(uint(fX)%64) | bh&fY<<(uint(fZ)%64) | (bh&f0<<(uint(f1)%64) | bh&f2<<(uint(f3)%64)) | (j(v(bh)>>(uint(f3)%64))&f2 | j(v(bh)>>(uint(f1)%64))&f0 | (j(v(bh)>>(uint(fZ)%64))&fY | j(v(bh)>>(uint(fX)%64))))
	if kM < kL {
		goto bp
	}
	hg = kM
bq:
	if hf <= hg {
		goto g
	}
	L = base.F64_convert_i64_s(hf - hg)
	goto h
ba:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	fC = 56
	fD = 65280
	fE = 40
	fF = 16711680
	fG = 24
	fH = 4278190080
	fI = 8
	kF = ba<<(uint(fC)%64) | ba&fD<<(uint(fE)%64) | (ba&fF<<(uint(fG)%64) | ba&fH<<(uint(fI)%64)) | (j(v(ba)>>(uint(fI)%64))&fH | j(v(ba)>>(uint(fG)%64))&fF | (j(v(ba)>>(uint(fE)%64))&fD | j(v(ba)>>(uint(fC)%64))))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	kG = bb<<(uint(fC)%64) | bb&fD<<(uint(fE)%64) | (bb&fF<<(uint(fG)%64) | bb&fH<<(uint(fI)%64)) | (j(v(bb)>>(uint(fI)%64))&fH | j(v(bb)>>(uint(fG)%64))&fF | (j(v(bb)>>(uint(fE)%64))&fD | j(v(bb)>>(uint(fC)%64))))
	if kF < kG {
		goto br
	}
	hd = kG
bs:
	bc = *J(p.Add(a, u(n)))
	fJ = 56
	fK = 65280
	fL = 40
	fM = 16711680
	fN = 24
	fO = 4278190080
	fP = 8
	kH = bc<<(uint(fJ)%64) | bc&fK<<(uint(fL)%64) | (bc&fM<<(uint(fN)%64) | bc&fO<<(uint(fP)%64)) | (j(v(bc)>>(uint(fP)%64))&fO | j(v(bc)>>(uint(fN)%64))&fM | (j(v(bc)>>(uint(fL)%64))&fK | j(v(bc)>>(uint(fJ)%64))))
	bd = *J(p.Add(a, u(o)))
	kI = bd<<(uint(fJ)%64) | bd&fK<<(uint(fL)%64) | (bd&fM<<(uint(fN)%64) | bd&fO<<(uint(fP)%64)) | (j(v(bd)>>(uint(fP)%64))&fO | j(v(bd)>>(uint(fN)%64))&fM | (j(v(bd)>>(uint(fL)%64))&fK | j(v(bd)>>(uint(fJ)%64))))
	if kI < kH {
		goto bt
	}
	he = kI
bu:
	if hd <= he {
		goto g
	}
	L = base.F64_convert_i64_s(hd - he)
	goto h
a9:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ed = 24
	ee = 65280
	ef = 8
	i4 = ec<<(uint(ed)%32) | ec&ee<<(uint(ef)%32) | (i(u(ec)>>(uint(ef)%32))&ee | i(u(ec)>>(uint(ed)%32)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	i5 = eg<<(uint(ed)%32) | eg&ee<<(uint(ef)%32) | (i(u(eg)>>(uint(ef)%32))&ee | i(u(eg)>>(uint(ed)%32)))
	if u(i4) < u(i5) {
		goto bv
	}
	g1 = i5
bw:
	eh = *I(p.Add(a, u(n)))
	ei = 24
	ej = 65280
	ek = 8
	i6 = eh<<(uint(ei)%32) | eh&ej<<(uint(ek)%32) | (i(u(eh)>>(uint(ek)%32))&ej | i(u(eh)>>(uint(ei)%32)))
	el = *I(p.Add(a, u(o)))
	i7 = el<<(uint(ei)%32) | el&ej<<(uint(ek)%32) | (i(u(el)>>(uint(ek)%32))&ej | i(u(el)>>(uint(ei)%32)))
	if u(i7) < u(i6) {
		goto bx
	}
	g2 = i7
by:
	if u(g1) <= u(g2) {
		goto g
	}
	L = base.F64_convert_i32_u(g1 - g2)
	goto h
a5:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	d3 = 24
	d4 = 65280
	d5 = 8
	i0 = d2<<(uint(d3)%32) | d2&d4<<(uint(d5)%32) | (i(u(d2)>>(uint(d5)%32))&d4 | i(u(d2)>>(uint(d3)%32)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	i1 = d6<<(uint(d3)%32) | d6&d4<<(uint(d5)%32) | (i(u(d6)>>(uint(d5)%32))&d4 | i(u(d6)>>(uint(d3)%32)))
	if i0 < i1 {
		goto bz
	}
	gZ = i1
bA:
	d7 = *I(p.Add(a, u(n)))
	d8 = 24
	d9 = 65280
	ea = 8
	i2 = d7<<(uint(d8)%32) | d7&d9<<(uint(ea)%32) | (i(u(d7)>>(uint(ea)%32))&d9 | i(u(d7)>>(uint(d8)%32)))
	eb = *I(p.Add(a, u(o)))
	i3 = eb<<(uint(d8)%32) | eb&d9<<(uint(ea)%32) | (i(u(eb)>>(uint(ea)%32))&d9 | i(u(eb)>>(uint(d8)%32)))
	if i3 < i2 {
		goto bB
	}
	g0 = i3
bC:
	if gZ <= g0 {
		goto g
	}
	L = base.F64_convert_i32_s(gZ - g0)
	goto h
bd:
	mb = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	iS = 8
	mc = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	md = i(*B(p.Add(a, v(u(o))+3)))
	iT = 16
	iU = mb<<(uint(iS)%32) | mc | md<<(uint(iT)%32)
	me = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	mf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	mg = i(*B(p.Add(a, v(u(n))+3)))
	iV = me<<(uint(iS)%32) | mf | mg<<(uint(iT)%32)
	if u(iU) < u(iV) {
		goto bD
	}
	gX = iV
bE:
	mh = i(*B(p.Add(a, v(u(n))+1)))
	iW = 8
	mi = i(*B(p.Add(a, v(u(n))+2)))
	mj = i(*B(p.Add(a, u(n))))
	iX = 16
	iY = mh<<(uint(iW)%32) | mi | mj<<(uint(iX)%32)
	mk = i(*B(p.Add(a, v(u(o))+1)))
	ml = i(*B(p.Add(a, v(u(o))+2)))
	mm = i(*B(p.Add(a, u(o))))
	iZ = mk<<(uint(iW)%32) | ml | mm<<(uint(iX)%32)
	if u(iZ) < u(iY) {
		goto bF
	}
	gY = iZ
bG:
	if u(gX) <= u(gY) {
		goto g
	}
	L = base.F64_convert_i32_u(gX - gY)
	goto h
bc:
	iK = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	lY = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	lZ = i(*B(p.Add(a, v(u(o))+4)))
	iL = iK&255<<16 | lY | lZ<<8
	if iK < 0 {
		goto bH
	}
	gR = iL
bI:
	iM = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	l5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	l6 = i(*B(p.Add(a, v(u(n))+4)))
	iN = iM&255<<16 | l5 | l6<<8
	if iM < 0 {
		goto bJ
	}
	gS = iN
bK:
	if gR < gS {
		goto bL
	}
	gT = gS
bM:
	iO = i(*S(p.Add(a, u(n))))
	l7 = i(*B(p.Add(a, v(u(n))+2)))
	l8 = i(*B(p.Add(a, v(u(n))+1)))
	iP = iO&255<<16 | l7 | l8<<8
	if iO < 0 {
		goto bN
	}
	gU = iP
bO:
	iQ = i(*S(p.Add(a, u(o))))
	l9 = i(*B(p.Add(a, v(u(o))+2)))
	ma = i(*B(p.Add(a, v(u(o))+1)))
	iR = iQ&255<<16 | l9 | ma<<8
	if iQ < 0 {
		goto bP
	}
	gV = iR
bQ:
	if gV < gU {
		goto bR
	}
	gW = gV
bS:
	if gT <= gW {
		goto g
	}
	L = base.F64_convert_i32_s(gT - gW)
	goto h
a8:
	iA = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))))
	d0 = 8
	iB = 65535
	iC = (iA<<(uint(d0)%32) | i(u(iA)>>(uint(d0)%32))) & iB
	iD = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	iE = (iD<<(uint(d0)%32) | i(u(iD)>>(uint(d0)%32))) & iB
	if u(iC) < u(iE) {
		goto bT
	}
	gP = iE
bU:
	iF = i(*H(p.Add(a, u(n))))
	d1 = 8
	iG = 65535
	iH = (iF<<(uint(d1)%32) | i(u(iF)>>(uint(d1)%32))) & iG
	iI = i(*H(p.Add(a, u(o))))
	iJ = (iI<<(uint(d1)%32) | i(u(iI)>>(uint(d1)%32))) & iG
	if u(iJ) < u(iH) {
		goto bV
	}
	gQ = iJ
bW:
	if u(gP) <= u(gQ) {
		goto g
	}
	L = base.F64_convert_i32_u((gP - gQ) & 65535)
	goto h
a4:
	is = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))))
	dY = 8
	it = base.I32_extend16_s(is<<(uint(dY)%32) | i(u(is)>>(uint(dY)%32)))
	iu = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	iv = base.I32_extend16_s(iu<<(uint(dY)%32) | i(u(iu)>>(uint(dY)%32)))
	if it < iv {
		goto bX
	}
	gN = iv
bY:
	iw = i(*H(p.Add(a, u(n))))
	dZ = 8
	ix = base.I32_extend16_s(iw<<(uint(dZ)%32) | i(u(iw)>>(uint(dZ)%32)))
	iy = i(*H(p.Add(a, u(o))))
	iz = base.I32_extend16_s(iy<<(uint(dZ)%32) | i(u(iy)>>(uint(dZ)%32)))
	if iz < ix {
		goto bZ
	}
	gO = iz
b0:
	if gN <= gO {
		goto g
	}
	L = base.F64_convert_i32_s(gN - gO)
	goto h
a3:
	io = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	ip = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if u(io) < u(ip) {
		goto b1
	}
	gL = ip
b2:
	iq = i(*B(p.Add(a, u(n))))
	ir = i(*B(p.Add(a, u(o))))
	if u(ir) < u(iq) {
		goto b3
	}
	gM = ir
b4:
	if u(gL) <= u(gM) {
		goto g
	}
	L = base.F64_convert_i32_u((gL - gM) & 255)
	goto h
be:
	ik = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	il = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if ik < il {
		goto b5
	}
	gJ = il
b6:
	im = i(*S(p.Add(a, u(n))))
	in = i(*S(p.Add(a, u(o))))
	if in < im {
		goto b7
	}
	gK = in
b8:
	if gJ <= gK {
		goto g
	}
	L = base.F64_convert_i32_s(gJ - gK)
	goto h
b5:
	gJ = ik
	goto b6
b7:
	gK = im
	goto b8
b1:
	gL = io
	goto b2
b3:
	gM = iq
	goto b4
bX:
	gN = it
	goto bY
bZ:
	gO = ix
	goto b0
bT:
	gP = iC
	goto bU
bV:
	gQ = iH
	goto bW
bH:
	gR = iL | -16777216
	goto bI
bJ:
	gS = iN | -16777216
	goto bK
bL:
	gT = gR
	goto bM
bN:
	gU = iP | -16777216
	goto bO
bP:
	gV = iR | -16777216
	goto bQ
bR:
	gW = gU
	goto bS
bD:
	gX = iU
	goto bE
bF:
	gY = iY
	goto bG
bz:
	gZ = i0
	goto bA
bB:
	g0 = i2
	goto bC
bv:
	g1 = i4
	goto bw
bx:
	g2 = i6
	goto by
br:
	hd = kF
	goto bs
bt:
	he = kH
	goto bu
bn:
	hf = kJ
	goto bo
bp:
	hg = kL
	goto bq
bj:
	ho = kY
	goto bk
bl:
	hp = k0
	goto bm
bf:
	hj = kR
	goto bg
bh:
	hk = kT
	goto bi
p:
	w = 0
	goto d
i:
	mS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ew+16)), 0, 2))))
	g4 = mS << 1
	jy = i9 - g4
	if 0 < jy {
		ew = ew + 56
		q = q + g4
		r = r + g4
		i9 = jy
		goto aN
	}
	goto p
aS:
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	bJ = 56
	bK = 65280
	bL = 40
	bM = 16711680
	bN = 24
	bO = 4278190080
	bP = 8
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	bR = *J(p.Add(a, u(q)))
	bS = *J(p.Add(a, u(r)))
	if base.F64_gt(base.F64_reinterpret_i64(bS<<(uint(bJ)%64)|bS&bK<<(uint(bL)%64)|(bS&bM<<(uint(bN)%64)|bS&bO<<(uint(bP)%64))|(j(v(bS)>>(uint(bP)%64))&bO|j(v(bS)>>(uint(bN)%64))&bM|(j(v(bS)>>(uint(bL)%64))&bK|j(v(bS)>>(uint(bJ)%64))))), base.F64_reinterpret_i64(bR<<(uint(bJ)%64)|bR&bK<<(uint(bL)%64)|(bR&bM<<(uint(bN)%64)|bR&bO<<(uint(bP)%64))|(j(v(bR)>>(uint(bP)%64))&bO|j(v(bR)>>(uint(bN)%64))&bM|(j(v(bR)>>(uint(bL)%64))&bK|j(v(bR)>>(uint(bJ)%64)))))) != 0 {
		w = y
		goto d
	}
	if base.F64_lt(base.F64_reinterpret_i64(bQ<<(uint(bJ)%64)|bQ&bK<<(uint(bL)%64)|(bQ&bM<<(uint(bN)%64)|bQ&bO<<(uint(bP)%64))|(j(v(bQ)>>(uint(bP)%64))&bO|j(v(bQ)>>(uint(bN)%64))&bM|(j(v(bQ)>>(uint(bL)%64))&bK|j(v(bQ)>>(uint(bJ)%64))))), base.F64_reinterpret_i64(bI<<(uint(bJ)%64)|bI&bK<<(uint(bL)%64)|(bI&bM<<(uint(bN)%64)|bI&bO<<(uint(bP)%64))|(j(v(bI)>>(uint(bP)%64))&bO|j(v(bI)>>(uint(bN)%64))&bM|(j(v(bI)>>(uint(bL)%64))&bK|j(v(bI)>>(uint(bJ)%64)))))) == 0 {
		goto i
	}
	w = y
	goto d
aR:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aj = 24
	ak = 65280
	al = 8
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	eJ = *I(p.Add(a, u(q)))
	eK = *I(p.Add(a, u(r)))
	if base.F32_gt(base.F32_reinterpret_i32(eK<<(uint(aj)%32)|eK&ak<<(uint(al)%32)|(i(u(eK)>>(uint(al)%32))&ak|i(u(eK)>>(uint(aj)%32)))), base.F32_reinterpret_i32(eJ<<(uint(aj)%32)|eJ&ak<<(uint(al)%32)|(i(u(eJ)>>(uint(al)%32))&ak|i(u(eJ)>>(uint(aj)%32))))) != 0 {
		w = y
		goto d
	}
	if base.F32_lt(base.F32_reinterpret_i32(eI<<(uint(aj)%32)|eI&ak<<(uint(al)%32)|(i(u(eI)>>(uint(al)%32))&ak|i(u(eI)>>(uint(aj)%32)))), base.F32_reinterpret_i32(eH<<(uint(aj)%32)|eH&ak<<(uint(al)%32)|(i(u(eH)>>(uint(al)%32))&ak|i(u(eH)>>(uint(aj)%32))))) == 0 {
		goto i
	}
	w = y
	goto d
aW:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	by = 56
	bz = 65280
	bA = 40
	bB = 16711680
	bC = 24
	bD = 4278190080
	bE = 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	bG = *J(p.Add(a, u(q)))
	bH = *J(p.Add(a, u(r)))
	if v(bG<<(uint(by)%64)|bG&bz<<(uint(bA)%64)|(bG&bB<<(uint(bC)%64)|bG&bD<<(uint(bE)%64))|(j(v(bG)>>(uint(bE)%64))&bD|j(v(bG)>>(uint(bC)%64))&bB|(j(v(bG)>>(uint(bA)%64))&bz|j(v(bG)>>(uint(by)%64))))) < v(bH<<(uint(by)%64)|bH&bz<<(uint(bA)%64)|(bH&bB<<(uint(bC)%64)|bH&bD<<(uint(bE)%64))|(j(v(bH)>>(uint(bE)%64))&bD|j(v(bH)>>(uint(bC)%64))&bB|(j(v(bH)>>(uint(bA)%64))&bz|j(v(bH)>>(uint(by)%64))))) {
		w = y
		goto d
	}
	if v(bx<<(uint(by)%64)|bx&bz<<(uint(bA)%64)|(bx&bB<<(uint(bC)%64)|bx&bD<<(uint(bE)%64))|(j(v(bx)>>(uint(bE)%64))&bD|j(v(bx)>>(uint(bC)%64))&bB|(j(v(bx)>>(uint(bA)%64))&bz|j(v(bx)>>(uint(by)%64))))) <= v(bF<<(uint(by)%64)|bF&bz<<(uint(bA)%64)|(bF&bB<<(uint(bC)%64)|bF&bD<<(uint(bE)%64))|(j(v(bF)>>(uint(bE)%64))&bD|j(v(bF)>>(uint(bC)%64))&bB|(j(v(bF)>>(uint(bA)%64))&bz|j(v(bF)>>(uint(by)%64))))) {
		goto i
	}
	w = y
	goto d
aV:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	bn = 56
	bo = 65280
	bp = 40
	bq = 16711680
	br = 24
	bs = 4278190080
	bt = 8
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	bv = *J(p.Add(a, u(q)))
	bw = *J(p.Add(a, u(r)))
	if bv<<(uint(bn)%64)|bv&bo<<(uint(bp)%64)|(bv&bq<<(uint(br)%64)|bv&bs<<(uint(bt)%64))|(j(v(bv)>>(uint(bt)%64))&bs|j(v(bv)>>(uint(br)%64))&bq|(j(v(bv)>>(uint(bp)%64))&bo|j(v(bv)>>(uint(bn)%64)))) < bw<<(uint(bn)%64)|bw&bo<<(uint(bp)%64)|(bw&bq<<(uint(br)%64)|bw&bs<<(uint(bt)%64))|(j(v(bw)>>(uint(bt)%64))&bs|j(v(bw)>>(uint(br)%64))&bq|(j(v(bw)>>(uint(bp)%64))&bo|j(v(bw)>>(uint(bn)%64)))) {
		w = y
		goto d
	}
	if bm<<(uint(bn)%64)|bm&bo<<(uint(bp)%64)|(bm&bq<<(uint(br)%64)|bm&bs<<(uint(bt)%64))|(j(v(bm)>>(uint(bt)%64))&bs|j(v(bm)>>(uint(br)%64))&bq|(j(v(bm)>>(uint(bp)%64))&bo|j(v(bm)>>(uint(bn)%64)))) <= bu<<(uint(bn)%64)|bu&bo<<(uint(bp)%64)|(bu&bq<<(uint(br)%64)|bu&bs<<(uint(bt)%64))|(j(v(bu)>>(uint(bt)%64))&bs|j(v(bu)>>(uint(br)%64))&bq|(j(v(bu)>>(uint(bp)%64))&bo|j(v(bu)>>(uint(bn)%64)))) {
		goto i
	}
	w = y
	goto d
aU:
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ag = 24
	ah = 65280
	ai = 8
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	eF = *I(p.Add(a, u(q)))
	eG = *I(p.Add(a, u(r)))
	if u(eF<<(uint(ag)%32)|eF&ah<<(uint(ai)%32)|(i(u(eF)>>(uint(ai)%32))&ah|i(u(eF)>>(uint(ag)%32)))) < u(eG<<(uint(ag)%32)|eG&ah<<(uint(ai)%32)|(i(u(eG)>>(uint(ai)%32))&ah|i(u(eG)>>(uint(ag)%32)))) {
		w = y
		goto d
	}
	if u(eD<<(uint(ag)%32)|eD&ah<<(uint(ai)%32)|(i(u(eD)>>(uint(ai)%32))&ah|i(u(eD)>>(uint(ag)%32)))) <= u(eE<<(uint(ag)%32)|eE&ah<<(uint(ai)%32)|(i(u(eE)>>(uint(ai)%32))&ah|i(u(eE)>>(uint(ag)%32)))) {
		goto i
	}
	w = y
	goto d
aQ:
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ad = 24
	ae = 65280
	af = 8
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	eB = *I(p.Add(a, u(q)))
	eC = *I(p.Add(a, u(r)))
	if eB<<(uint(ad)%32)|eB&ae<<(uint(af)%32)|(i(u(eB)>>(uint(af)%32))&ae|i(u(eB)>>(uint(ad)%32))) < eC<<(uint(ad)%32)|eC&ae<<(uint(af)%32)|(i(u(eC)>>(uint(af)%32))&ae|i(u(eC)>>(uint(ad)%32))) {
		w = y
		goto d
	}
	if ez<<(uint(ad)%32)|ez&ae<<(uint(af)%32)|(i(u(ez)>>(uint(af)%32))&ae|i(u(ez)>>(uint(ad)%32))) <= eA<<(uint(ad)%32)|eA&ae<<(uint(af)%32)|(i(u(eA)>>(uint(af)%32))&ae|i(u(eA)>>(uint(ad)%32))) {
		goto i
	}
	w = y
	goto d
aY:
	mG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	ex = 8
	mH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))))
	mI = i(*B(p.Add(a, v(u(q))+3)))
	ey = 16
	mJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	mK = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	mL = i(*B(p.Add(a, v(u(r))+3)))
	mM = i(*B(p.Add(a, v(u(q))+1)))
	mN = i(*B(p.Add(a, v(u(q))+2)))
	mO = i(*B(p.Add(a, u(q))))
	mP = i(*B(p.Add(a, v(u(r))+1)))
	mQ = i(*B(p.Add(a, v(u(r))+2)))
	mR = i(*B(p.Add(a, u(r))))
	if u(mM<<(uint(ex)%32)|mN|mO<<(uint(ey)%32)) < u(mP<<(uint(ex)%32)|mQ|mR<<(uint(ey)%32)) {
		w = y
		goto d
	}
	if u(mG<<(uint(ex)%32)|mH|mI<<(uint(ey)%32)) <= u(mJ<<(uint(ex)%32)|mK|mL<<(uint(ey)%32)) {
		goto i
	}
	w = y
	goto d
aX:
	jm = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	my = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))))
	mz = i(*B(p.Add(a, v(u(q))+4)))
	jn = jm&255<<16 | my | mz<<8
	if jm < 0 {
		goto b9
	}
	jo = jn
ca:
	jp = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
	mA = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	mB = i(*B(p.Add(a, v(u(r))+4)))
	jq = jp&255<<16 | mA | mB<<8
	if jp < 0 {
		goto cb
	}
	jr = jq
cc:
	js = i(*S(p.Add(a, u(q))))
	mC = i(*B(p.Add(a, v(u(q))+2)))
	mD = i(*B(p.Add(a, v(u(q))+1)))
	jt = js&255<<16 | mC | mD<<8
	if js < 0 {
		goto cd
	}
	ju = jt
ce:
	jv = i(*S(p.Add(a, u(r))))
	mE = i(*B(p.Add(a, v(u(r))+2)))
	mF = i(*B(p.Add(a, v(u(r))+1)))
	jw = jv&255<<16 | mE | mF<<8
	if jv < 0 {
		goto cf
	}
	jx = jw
cg:
	if ju < jx {
		w = y
		goto d
	}
	if jo <= jr {
		goto i
	}
	w = y
	goto d
aT:
	jg = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 2))))
	ac = 8
	jh = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 2))))
	ji = i(*H(p.Add(a, u(q))))
	jj = i(*H(p.Add(a, u(r))))
	jk = 65535
	if u((ji<<(uint(ac)%32)|i(u(ji)>>(uint(ac)%32)))&jk) < u((jj<<(uint(ac)%32)|i(u(jj)>>(uint(ac)%32)))&jk) {
		w = y
		goto d
	}
	jl = 65535
	if u((jg<<(uint(ac)%32)|i(u(jg)>>(uint(ac)%32)))&jl) <= u((jh<<(uint(ac)%32)|i(u(jh)>>(uint(ac)%32)))&jl) {
		goto i
	}
	w = y
	goto d
aP:
	jc = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 2))))
	ab = 8
	jd = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 2))))
	je = i(*H(p.Add(a, u(q))))
	jf = i(*H(p.Add(a, u(r))))
	if base.I32_extend16_s(je<<(uint(ab)%32)|i(u(je)>>(uint(ab)%32))) < base.I32_extend16_s(jf<<(uint(ab)%32)|i(u(jf)>>(uint(ab)%32))) {
		w = y
		goto d
	}
	if base.I32_extend16_s(jc<<(uint(ab)%32)|i(u(jc)>>(uint(ab)%32))) <= base.I32_extend16_s(jd<<(uint(ab)%32)|i(u(jd)>>(uint(ab)%32))) {
		goto i
	}
	w = y
	goto d
aO:
	mu = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	mv = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	mw = i(*B(p.Add(a, u(q))))
	mx = i(*B(p.Add(a, u(r))))
	ja = 255
	if u(mw&ja) < u(mx&ja) {
		w = y
		goto d
	}
	jb = 255
	if u(mu&jb) <= u(mv&jb) {
		goto i
	}
	w = y
	goto d
aZ:
	mq = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	mr = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	ms = i(*S(p.Add(a, u(q))))
	mt = i(*S(p.Add(a, u(r))))
	if ms < mt {
		w = y
		goto d
	}
	if mq <= mr {
		goto i
	}
	w = y
	goto d
b9:
	jo = jn | -16777216
	goto ca
cb:
	jr = jq | -16777216
	goto cc
cd:
	ju = jt | -16777216
	goto ce
cf:
	jx = jw | -16777216
	goto cg
a0:
	eL = mT + 16
	s = l2
	jz = l3
	A = d(1)
ch:
	jA = i(*B(p.Add(a, base.MemoryEA(m, v(u(eL+4)), 0, 1))))
	switch jA {
	case 0:
		hn = A
		jO = jA
		goto t
	default:
		kW = d(-1)
	case 2:
		goto ci
	case 3:
		goto cj
	case 4:
		goto ck
	case 5:
		goto cl
	case 6:
		goto cm
	case 8:
		goto cn
	case 9:
		goto co
	case 10:
		goto cp
	case 11:
		goto cq
	case 12:
		goto cr
	case 13:
		goto cs
	case 14:
		goto ct
	}
cu:
	kX = kW
	goto a1
cv:
	kW = hn
	goto cu
t:
	m8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 2))))
	jP = m8 << 1
	jQ = jO - jP
	if 0 < jQ {
		eL = eL + 56
		s = s + jP
		jz = jQ
		A = hn
		goto ch
	}
	goto cv
j:
	hn = N
	jO = jz
	goto t
cm:
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	gx = 56
	gy = 65280
	gz = 40
	gA = 16711680
	gB = 24
	gC = 4278190080
	gD = 8
	bY = *J(p.Add(a, u(s)))
	N = base.F64_mul(A, base.F64_sub(base.F64_reinterpret_i64(bX<<(uint(gx)%64)|bX&gy<<(uint(gz)%64)|(bX&gA<<(uint(gB)%64)|bX&gC<<(uint(gD)%64))|(j(v(bX)>>(uint(gD)%64))&gC|j(v(bX)>>(uint(gB)%64))&gA|(j(v(bX)>>(uint(gz)%64))&gy|j(v(bX)>>(uint(gx)%64))))), base.F64_reinterpret_i64(bY<<(uint(gx)%64)|bY&gy<<(uint(gz)%64)|(bY&gA<<(uint(gB)%64)|bY&gC<<(uint(gD)%64))|(j(v(bY)>>(uint(gD)%64))&gC|j(v(bY)>>(uint(gB)%64))&gA|(j(v(bY)>>(uint(gz)%64))&gy|j(v(bY)>>(uint(gx)%64)))))))
	goto j
cl:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	eZ = 24
	e0 = 65280
	e1 = 8
	e2 = *I(p.Add(a, u(s)))
	N = base.F64_mul(A, base.F64_sub(base.F64_promote_f32(base.F32_reinterpret_i32(eY<<(uint(eZ)%32)|eY&e0<<(uint(e1)%32)|(i(u(eY)>>(uint(e1)%32))&e0|i(u(eY)>>(uint(eZ)%32))))), base.F64_promote_f32(base.F32_reinterpret_i32(e2<<(uint(eZ)%32)|e2&e0<<(uint(e1)%32)|(i(u(e2)>>(uint(e1)%32))&e0|i(u(e2)>>(uint(eZ)%32)))))))
	goto j
cq:
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	gq = 56
	gr = 65280
	gs = 40
	gt = 16711680
	gu = 24
	gv = 4278190080
	gw = 8
	bW = *J(p.Add(a, u(s)))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i64_u(bV<<(uint(gq)%64)|bV&gr<<(uint(gs)%64)|(bV&gt<<(uint(gu)%64)|bV&gv<<(uint(gw)%64))|(j(v(bV)>>(uint(gw)%64))&gv|j(v(bV)>>(uint(gu)%64))&gt|(j(v(bV)>>(uint(gs)%64))&gr|j(v(bV)>>(uint(gq)%64))))), base.F64_convert_i64_u(bW<<(uint(gq)%64)|bW&gr<<(uint(gs)%64)|(bW&gt<<(uint(gu)%64)|bW&gv<<(uint(gw)%64))|(j(v(bW)>>(uint(gw)%64))&gv|j(v(bW)>>(uint(gu)%64))&gt|(j(v(bW)>>(uint(gs)%64))&gr|j(v(bW)>>(uint(gq)%64)))))))
	goto j
cp:
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	gi = 56
	gj = 65280
	gk = 40
	gl = 16711680
	gm = 24
	gn = 4278190080
	gp = 8
	bU = *J(p.Add(a, u(s)))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i64_s(bT<<(uint(gi)%64)|bT&gj<<(uint(gk)%64)|(bT&gl<<(uint(gm)%64)|bT&gn<<(uint(gp)%64))|(j(v(bT)>>(uint(gp)%64))&gn|j(v(bT)>>(uint(gm)%64))&gl|(j(v(bT)>>(uint(gk)%64))&gj|j(v(bT)>>(uint(gi)%64))))), base.F64_convert_i64_s(bU<<(uint(gi)%64)|bU&gj<<(uint(gk)%64)|(bU&gl<<(uint(gm)%64)|bU&gn<<(uint(gp)%64))|(j(v(bU)>>(uint(gp)%64))&gn|j(v(bU)>>(uint(gm)%64))&gl|(j(v(bU)>>(uint(gk)%64))&gj|j(v(bU)>>(uint(gi)%64)))))))
	goto j
co:
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	eU = 24
	eV = 65280
	eW = 8
	eX = *I(p.Add(a, u(s)))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i32_u(eT<<(uint(eU)%32)|eT&eV<<(uint(eW)%32)|(i(u(eT)>>(uint(eW)%32))&eV|i(u(eT)>>(uint(eU)%32)))), base.F64_convert_i32_u(eX<<(uint(eU)%32)|eX&eV<<(uint(eW)%32)|(i(u(eX)>>(uint(eW)%32))&eV|i(u(eX)>>(uint(eU)%32))))))
	goto j
ck:
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	eP = 24
	eQ = 65280
	eR = 8
	eS = *I(p.Add(a, u(s)))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i32_s(eO<<(uint(eP)%32)|eO&eQ<<(uint(eR)%32)|(i(u(eO)>>(uint(eR)%32))&eQ|i(u(eO)>>(uint(eP)%32)))), base.F64_convert_i32_s(eS<<(uint(eP)%32)|eS&eQ<<(uint(eR)%32)|(i(u(eS)>>(uint(eR)%32))&eQ|i(u(eS)>>(uint(eP)%32))))))
	goto j
cs:
	m2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))))
	jM = 8
	m3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 5, 1))))
	m4 = i(*B(p.Add(a, v(u(s))+3)))
	jN = 16
	m5 = i(*B(p.Add(a, v(u(s))+1)))
	m6 = i(*B(p.Add(a, v(u(s))+2)))
	m7 = i(*B(p.Add(a, u(s))))
	N = base.F64_mul(A, base.F64_convert_i32_s(m2<<(uint(jM)%32)|m3|m4<<(uint(jN)%32)-(m5<<(uint(jM)%32)|m6|m7<<(uint(jN)%32))))
	goto j
cr:
	jG = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 1))))
	mY = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 5, 1))))
	mZ = i(*B(p.Add(a, v(u(s))+4)))
	jH = jG&255<<16 | mY | mZ<<8
	if jG < 0 {
		goto cw
	}
	jI = jH
cx:
	jJ = i(*S(p.Add(a, u(s))))
	m0 = i(*B(p.Add(a, v(u(s))+2)))
	m1 = i(*B(p.Add(a, v(u(s))+1)))
	jK = jJ&255<<16 | m0 | m1<<8
	if jJ < 0 {
		goto cy
	}
	jL = jK
cz:
	N = base.F64_mul(A, base.F64_convert_i32_s(jI-jL))
	goto j
cn:
	jD = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 2))))
	eN = 8
	jE = 65535
	jF = i(*H(p.Add(a, u(s))))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i32_u((jD<<(uint(eN)%32)|i(u(jD)>>(uint(eN)%32)))&jE), base.F64_convert_i32_u((jF<<(uint(eN)%32)|i(u(jF)>>(uint(eN)%32)))&jE)))
	goto j
cj:
	jB = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 2))))
	eM = 8
	jC = i(*H(p.Add(a, u(s))))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i32_s(base.I32_extend16_s(jB<<(uint(eM)%32)|i(u(jB)>>(uint(eM)%32)))), base.F64_convert_i32_s(base.I32_extend16_s(jC<<(uint(eM)%32)|i(u(jC)>>(uint(eM)%32))))))
	goto j
ci:
	mW = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	mX = i(*B(p.Add(a, u(s))))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i32_u(mW), base.F64_convert_i32_u(mX)))
	goto j
ct:
	mU = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	mV = i(*S(p.Add(a, u(s))))
	N = base.F64_mul(A, base.F64_sub(base.F64_convert_i32_s(mU), base.F64_convert_i32_s(mV)))
	goto j
cw:
	jI = jH | -16777216
	goto cx
cy:
	jL = jK | -16777216
	goto cz
n:
	ha = 0
	if l4&16384 == ha {
		b = ha
		goto a
	}
	nw = i(*H(p.Add(a, base.MemoryEA(m, v(u(g7)), 16, 2))))
	hb = g8
	hc = g9
	kx = nw
cA:
	ky = i(*B(p.Add(a, base.MemoryEA(m, v(u(hc)), 0, 1))))
	kz = i(*B(p.Add(a, base.MemoryEA(m, v(u(hb)), 0, 1))))
	if ky != kz {
		goto cB
	}
	kA = 1
	kB = kx + -1
	if kB != 0 {
		hb = hb + kA
		hc = hc + kA
		kx = kB
		goto cA
	}
	b = ha
	goto a
I:
	g7 = cH
	g8 = e
	g9 = g
	goto n
b:
	kt = cH + 56
	nv = i(*H(p.Add(a, base.MemoryEA(m, v(u(cH+16)), 0, 2))))
	g6 = nv << 1
	ku = e + g6
	kv = g + g6
	kw = jS - g6
	if 0 < kw {
		cH = kt
		e = ku
		g = kv
		jS = kw
		goto H
	}
	g7 = kt
	g8 = ku
	g9 = kv
	goto n
N:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	cm = 56
	cn = 65280
	co = 40
	cp = 16711680
	cq = 24
	cr = 4278190080
	cs = 8
	di = base.F64_reinterpret_i64(cl<<(uint(cm)%64) | cl&cn<<(uint(co)%64) | (cl&cp<<(uint(cq)%64) | cl&cr<<(uint(cs)%64)) | (j(v(cl)>>(uint(cs)%64))&cr | j(v(cl)>>(uint(cq)%64))&cp | (j(v(cl)>>(uint(co)%64))&cn | j(v(cl)>>(uint(cm)%64)))))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	dj = base.F64_reinterpret_i64(ct<<(uint(cm)%64) | ct&cn<<(uint(co)%64) | (ct&cp<<(uint(cq)%64) | ct&cr<<(uint(cs)%64)) | (j(v(ct)>>(uint(cs)%64))&cr | j(v(ct)>>(uint(cq)%64))&cp | (j(v(ct)>>(uint(co)%64))&cn | j(v(ct)>>(uint(cm)%64)))))
	cu = *J(p.Add(a, u(e)))
	dk = base.F64_reinterpret_i64(cu<<(uint(cm)%64) | cu&cn<<(uint(co)%64) | (cu&cp<<(uint(cq)%64) | cu&cr<<(uint(cs)%64)) | (j(v(cu)>>(uint(cs)%64))&cr | j(v(cu)>>(uint(cq)%64))&cp | (j(v(cu)>>(uint(co)%64))&cn | j(v(cu)>>(uint(cm)%64)))))
	cv = *J(p.Add(a, u(g)))
	dl = base.F64_reinterpret_i64(cv<<(uint(cm)%64) | cv&cn<<(uint(co)%64) | (cv&cp<<(uint(cq)%64) | cv&cr<<(uint(cs)%64)) | (j(v(cv)>>(uint(cs)%64))&cr | j(v(cv)>>(uint(cq)%64))&cp | (j(v(cv)>>(uint(co)%64))&cn | j(v(cv)>>(uint(cm)%64)))))
	if G == 0 {
		goto cC
	}
	if base.F64_gt(dk, dj) != 0 {
		b = c
		goto a
	}
	if base.F64_gt(dl, di) == 0 {
		goto b
	}
	b = c
	goto a
M:
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	au = 24
	av = 65280
	aw = 8
	dm = base.F32_reinterpret_i32(fd<<(uint(au)%32) | fd&av<<(uint(aw)%32) | (i(u(fd)>>(uint(aw)%32))&av | i(u(fd)>>(uint(au)%32))))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	dn = base.F32_reinterpret_i32(fe<<(uint(au)%32) | fe&av<<(uint(aw)%32) | (i(u(fe)>>(uint(aw)%32))&av | i(u(fe)>>(uint(au)%32))))
	ff = *I(p.Add(a, u(e)))
	do = base.F32_reinterpret_i32(ff<<(uint(au)%32) | ff&av<<(uint(aw)%32) | (i(u(ff)>>(uint(aw)%32))&av | i(u(ff)>>(uint(au)%32))))
	fg = *I(p.Add(a, u(g)))
	dp = base.F32_reinterpret_i32(fg<<(uint(au)%32) | fg&av<<(uint(aw)%32) | (i(u(fg)>>(uint(aw)%32))&av | i(u(fg)>>(uint(au)%32))))
	if G == 0 {
		goto cD
	}
	if base.F32_gt(do, dn) != 0 {
		b = c
		goto a
	}
	if base.F32_gt(dp, dm) == 0 {
		goto b
	}
	b = c
	goto a
R:
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	cb = 56
	cc = 65280
	cd = 40
	ce = 16711680
	cf = 24
	cg = 4278190080
	ch = 8
	de = ca<<(uint(cb)%64) | ca&cc<<(uint(cd)%64) | (ca&ce<<(uint(cf)%64) | ca&cg<<(uint(ch)%64)) | (j(v(ca)>>(uint(ch)%64))&cg | j(v(ca)>>(uint(cf)%64))&ce | (j(v(ca)>>(uint(cd)%64))&cc | j(v(ca)>>(uint(cb)%64))))
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	df = ci<<(uint(cb)%64) | ci&cc<<(uint(cd)%64) | (ci&ce<<(uint(cf)%64) | ci&cg<<(uint(ch)%64)) | (j(v(ci)>>(uint(ch)%64))&cg | j(v(ci)>>(uint(cf)%64))&ce | (j(v(ci)>>(uint(cd)%64))&cc | j(v(ci)>>(uint(cb)%64))))
	cj = *J(p.Add(a, u(e)))
	dg = cj<<(uint(cb)%64) | cj&cc<<(uint(cd)%64) | (cj&ce<<(uint(cf)%64) | cj&cg<<(uint(ch)%64)) | (j(v(cj)>>(uint(ch)%64))&cg | j(v(cj)>>(uint(cf)%64))&ce | (j(v(cj)>>(uint(cd)%64))&cc | j(v(cj)>>(uint(cb)%64))))
	ck = *J(p.Add(a, u(g)))
	dh = ck<<(uint(cb)%64) | ck&cc<<(uint(cd)%64) | (ck&ce<<(uint(cf)%64) | ck&cg<<(uint(ch)%64)) | (j(v(ck)>>(uint(ch)%64))&cg | j(v(ck)>>(uint(cf)%64))&ce | (j(v(ck)>>(uint(cd)%64))&cc | j(v(ck)>>(uint(cb)%64))))
	if G == 0 {
		goto cE
	}
	if v(df) < v(dg) {
		b = c
		goto a
	}
	if v(dh) <= v(de) {
		goto b
	}
	b = c
	goto a
Q:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	b0 = 56
	b1 = 65280
	b2 = 40
	b3 = 16711680
	b4 = 24
	b5 = 4278190080
	b6 = 8
	da = bZ<<(uint(b0)%64) | bZ&b1<<(uint(b2)%64) | (bZ&b3<<(uint(b4)%64) | bZ&b5<<(uint(b6)%64)) | (j(v(bZ)>>(uint(b6)%64))&b5 | j(v(bZ)>>(uint(b4)%64))&b3 | (j(v(bZ)>>(uint(b2)%64))&b1 | j(v(bZ)>>(uint(b0)%64))))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	db = b7<<(uint(b0)%64) | b7&b1<<(uint(b2)%64) | (b7&b3<<(uint(b4)%64) | b7&b5<<(uint(b6)%64)) | (j(v(b7)>>(uint(b6)%64))&b5 | j(v(b7)>>(uint(b4)%64))&b3 | (j(v(b7)>>(uint(b2)%64))&b1 | j(v(b7)>>(uint(b0)%64))))
	b8 = *J(p.Add(a, u(e)))
	dc = b8<<(uint(b0)%64) | b8&b1<<(uint(b2)%64) | (b8&b3<<(uint(b4)%64) | b8&b5<<(uint(b6)%64)) | (j(v(b8)>>(uint(b6)%64))&b5 | j(v(b8)>>(uint(b4)%64))&b3 | (j(v(b8)>>(uint(b2)%64))&b1 | j(v(b8)>>(uint(b0)%64))))
	b9 = *J(p.Add(a, u(g)))
	dd = b9<<(uint(b0)%64) | b9&b1<<(uint(b2)%64) | (b9&b3<<(uint(b4)%64) | b9&b5<<(uint(b6)%64)) | (j(v(b9)>>(uint(b6)%64))&b5 | j(v(b9)>>(uint(b4)%64))&b3 | (j(v(b9)>>(uint(b2)%64))&b1 | j(v(b9)>>(uint(b0)%64))))
	if G == 0 {
		goto cF
	}
	if db < dc {
		b = c
		goto a
	}
	if dd <= da {
		goto b
	}
	b = c
	goto a
P:
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ar = 24
	as = 65280
	at = 8
	c6 = e9<<(uint(ar)%32) | e9&as<<(uint(at)%32) | (i(u(e9)>>(uint(at)%32))&as | i(u(e9)>>(uint(ar)%32)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	c7 = fa<<(uint(ar)%32) | fa&as<<(uint(at)%32) | (i(u(fa)>>(uint(at)%32))&as | i(u(fa)>>(uint(ar)%32)))
	fb = *I(p.Add(a, u(e)))
	c8 = fb<<(uint(ar)%32) | fb&as<<(uint(at)%32) | (i(u(fb)>>(uint(at)%32))&as | i(u(fb)>>(uint(ar)%32)))
	fc = *I(p.Add(a, u(g)))
	c9 = fc<<(uint(ar)%32) | fc&as<<(uint(at)%32) | (i(u(fc)>>(uint(at)%32))&as | i(u(fc)>>(uint(ar)%32)))
	if G == 0 {
		goto cG
	}
	if u(c7) < u(c8) {
		b = c
		goto a
	}
	if u(c9) <= u(c6) {
		goto b
	}
	b = c
	goto a
L:
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ao = 24
	ap = 65280
	aq = 8
	c2 = e5<<(uint(ao)%32) | e5&ap<<(uint(aq)%32) | (i(u(e5)>>(uint(aq)%32))&ap | i(u(e5)>>(uint(ao)%32)))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	c3 = e6<<(uint(ao)%32) | e6&ap<<(uint(aq)%32) | (i(u(e6)>>(uint(aq)%32))&ap | i(u(e6)>>(uint(ao)%32)))
	e7 = *I(p.Add(a, u(e)))
	c4 = e7<<(uint(ao)%32) | e7&ap<<(uint(aq)%32) | (i(u(e7)>>(uint(aq)%32))&ap | i(u(e7)>>(uint(ao)%32)))
	e8 = *I(p.Add(a, u(g)))
	c5 = e8<<(uint(ao)%32) | e8&ap<<(uint(aq)%32) | (i(u(e8)>>(uint(aq)%32))&ap | i(u(e8)>>(uint(ao)%32)))
	if G == 0 {
		goto cH
	}
	if c3 < c4 {
		b = c
		goto a
	}
	if c5 <= c2 {
		goto b
	}
	b = c
	goto a
T:
	nj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	e3 = 8
	nk = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	nl = i(*B(p.Add(a, v(u(e))+3)))
	e4 = 16
	cY = nj<<(uint(e3)%32) | nk | nl<<(uint(e4)%32)
	nm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	nn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	no = i(*B(p.Add(a, v(u(g))+3)))
	cZ = nm<<(uint(e3)%32) | nn | no<<(uint(e4)%32)
	np = i(*B(p.Add(a, v(u(e))+1)))
	nq = i(*B(p.Add(a, v(u(e))+2)))
	nr = i(*B(p.Add(a, u(e))))
	c0 = np<<(uint(e3)%32) | nq | nr<<(uint(e4)%32)
	ns = i(*B(p.Add(a, v(u(g))+1)))
	nt = i(*B(p.Add(a, v(u(g))+2)))
	nu = i(*B(p.Add(a, u(g))))
	c1 = ns<<(uint(e3)%32) | nt | nu<<(uint(e4)%32)
	if G == 0 {
		goto cI
	}
	if u(cY) < u(c1) {
		b = c
		goto a
	}
	if u(c0) <= u(cZ) {
		goto b
	}
	b = c
	goto a
S:
	kl = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	nb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	nc = i(*B(p.Add(a, v(u(e))+4)))
	km = kl&255<<16 | nb | nc<<8
	if kl < 0 {
		goto cJ
	}
	cz = km
cK:
	kn = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	nd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	ne = i(*B(p.Add(a, v(u(g))+4)))
	ko = kn&255<<16 | nd | ne<<8
	if kn < 0 {
		goto cL
	}
	cA = ko
cM:
	kp = i(*S(p.Add(a, u(e))))
	nf = i(*B(p.Add(a, v(u(e))+2)))
	ng = i(*B(p.Add(a, v(u(e))+1)))
	kq = kp&255<<16 | nf | ng<<8
	if kp < 0 {
		goto cN
	}
	cB = kq
cO:
	kr = i(*S(p.Add(a, u(g))))
	nh = i(*B(p.Add(a, v(u(g))+2)))
	ni = i(*B(p.Add(a, v(u(g))+1)))
	ks = kr&255<<16 | nh | ni<<8
	if kr < 0 {
		goto cP
	}
	cC = ks
cQ:
	if G == 0 {
		goto cR
	}
	if cA < cB {
		b = c
		goto a
	}
	if cC <= cz {
		goto b
	}
	b = c
	goto a
O:
	j7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	an = 8
	cU = j7<<(uint(an)%32) | i(u(j7)>>(uint(an)%32))
	j8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	cV = j8<<(uint(an)%32) | i(u(j8)>>(uint(an)%32))
	j9 = i(*H(p.Add(a, u(e))))
	cW = j9<<(uint(an)%32) | i(u(j9)>>(uint(an)%32))
	ka = i(*H(p.Add(a, u(g))))
	cX = ka<<(uint(an)%32) | i(u(ka)>>(uint(an)%32))
	if G == 0 {
		goto cS
	}
	kb = 65535
	if u(cV&kb) < u(cW&kb) {
		b = c
		goto a
	}
	kc = 65535
	if u(cX&kc) <= u(cU&kc) {
		goto b
	}
	b = c
	goto a
K:
	j3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	am = 8
	cQ = base.I32_extend16_s(j3<<(uint(am)%32) | i(u(j3)>>(uint(am)%32)))
	j4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	cR = base.I32_extend16_s(j4<<(uint(am)%32) | i(u(j4)>>(uint(am)%32)))
	j5 = i(*H(p.Add(a, u(e))))
	cS = base.I32_extend16_s(j5<<(uint(am)%32) | i(u(j5)>>(uint(am)%32)))
	j6 = i(*H(p.Add(a, u(g))))
	cT = base.I32_extend16_s(j6<<(uint(am)%32) | i(u(j6)>>(uint(am)%32)))
	if G == 0 {
		goto cT
	}
	if cR < cS {
		b = c
		goto a
	}
	if cT <= cQ {
		goto b
	}
	b = c
	goto a
J:
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	cO = i(*B(p.Add(a, u(e))))
	cP = i(*B(p.Add(a, u(g))))
	if G == 0 {
		goto cU
	}
	jT = 255
	if u(cN&jT) < u(cO&jT) {
		b = c
		goto a
	}
	jU = 255
	if u(cP&jU) <= u(cM&jU) {
		goto b
	}
	b = c
	goto a
U:
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	cK = i(*S(p.Add(a, u(e))))
	cL = i(*S(p.Add(a, u(g))))
	if G == 0 {
		goto cV
	}
	if cJ < cK {
		b = c
		goto a
	}
	if cL <= cI {
		goto b
	}
	b = c
	goto a
cV:
	if F == 0 {
		goto cW
	}
	if cL < cK {
		b = c
		goto a
	}
	if cJ <= cI {
		goto b
	}
	b = c
	goto a
cW:
	if E == 0 {
		goto cX
	}
	if cK < cL {
		b = c
		goto a
	}
	if cI <= cJ {
		goto b
	}
	b = c
	goto a
cX:
	if D == 0 {
		goto cY
	}
	if cL != cK {
		b = c
		goto a
	}
	if cJ == cI {
		goto b
	}
	b = c
	goto a
cY:
	if C == 0 {
		goto b
	}
	if cJ < cK {
		goto b
	}
	if cI < cL {
		goto b
	}
	b = c
	goto a
cU:
	if F == 0 {
		goto cZ
	}
	jV = 255
	if u(cP&jV) < u(cO&jV) {
		b = c
		goto a
	}
	jW = 255
	if u(cN&jW) <= u(cM&jW) {
		goto b
	}
	b = c
	goto a
cZ:
	if E == 0 {
		goto c0
	}
	jX = 255
	if u(cO&jX) < u(cP&jX) {
		b = c
		goto a
	}
	jY = 255
	if u(cM&jY) <= u(cN&jY) {
		goto b
	}
	b = c
	goto a
c0:
	if D == 0 {
		goto c1
	}
	jZ = 255
	if cP&jZ != cO&jZ {
		b = c
		goto a
	}
	j0 = 255
	if cN&j0 == cM&j0 {
		goto b
	}
	b = c
	goto a
c1:
	if C == 0 {
		goto b
	}
	j1 = 255
	if u(cN&j1) < u(cO&j1) {
		goto b
	}
	j2 = 255
	if u(cM&j2) < u(cP&j2) {
		goto b
	}
	b = c
	goto a
cT:
	if F == 0 {
		goto c2
	}
	if cT < cS {
		b = c
		goto a
	}
	if cR <= cQ {
		goto b
	}
	b = c
	goto a
c2:
	if E == 0 {
		goto c3
	}
	if cS < cT {
		b = c
		goto a
	}
	if cQ <= cR {
		goto b
	}
	b = c
	goto a
c3:
	if D == 0 {
		goto c4
	}
	if cT != cS {
		b = c
		goto a
	}
	if cR == cQ {
		goto b
	}
	b = c
	goto a
c4:
	if C == 0 {
		goto b
	}
	if cR < cS {
		goto b
	}
	if cQ < cT {
		goto b
	}
	b = c
	goto a
cS:
	if F == 0 {
		goto c5
	}
	kd = 65535
	if u(cX&kd) < u(cW&kd) {
		b = c
		goto a
	}
	ke = 65535
	if u(cV&ke) <= u(cU&ke) {
		goto b
	}
	b = c
	goto a
c5:
	if E == 0 {
		goto c6
	}
	kf = 65535
	if u(cW&kf) < u(cX&kf) {
		b = c
		goto a
	}
	kg = 65535
	if u(cU&kg) <= u(cV&kg) {
		goto b
	}
	b = c
	goto a
c6:
	if D == 0 {
		goto c7
	}
	kh = 65535
	if cX&kh != cW&kh {
		b = c
		goto a
	}
	ki = 65535
	if cV&ki == cU&ki {
		goto b
	}
	b = c
	goto a
c7:
	if C == 0 {
		goto b
	}
	kj = 65535
	if u(cV&kj) < u(cW&kj) {
		goto b
	}
	kk = 65535
	if u(cU&kk) < u(cX&kk) {
		goto b
	}
	b = c
	goto a
cJ:
	cz = km | -16777216
	goto cK
cL:
	cA = ko | -16777216
	goto cM
cN:
	cB = kq | -16777216
	goto cO
cP:
	cC = ks | -16777216
	goto cQ
cR:
	if F == 0 {
		goto c8
	}
	if cC < cB {
		b = c
		goto a
	}
	if cA <= cz {
		goto b
	}
	b = c
	goto a
c8:
	if E == 0 {
		goto c9
	}
	if cB < cC {
		b = c
		goto a
	}
	if cz <= cA {
		goto b
	}
	b = c
	goto a
c9:
	if D == 0 {
		goto da
	}
	if cC != cB {
		b = c
		goto a
	}
	if cA == cz {
		goto b
	}
	b = c
	goto a
da:
	if C == 0 {
		goto b
	}
	if cA < cB {
		goto b
	}
	if cz < cC {
		goto b
	}
	b = c
	goto a
cI:
	if F == 0 {
		goto db
	}
	if u(c1) < u(c0) {
		b = c
		goto a
	}
	if u(cZ) <= u(cY) {
		goto b
	}
	b = c
	goto a
db:
	if E == 0 {
		goto dc
	}
	if u(c0) < u(c1) {
		b = c
		goto a
	}
	if u(cY) <= u(cZ) {
		goto b
	}
	b = c
	goto a
dc:
	if D == 0 {
		goto dd
	}
	if c1 != c0 {
		b = c
		goto a
	}
	if cZ == cY {
		goto b
	}
	b = c
	goto a
dd:
	if C == 0 {
		goto b
	}
	if u(cY) < u(c1) {
		goto b
	}
	if u(cZ) < u(c0) {
		goto b
	}
	b = c
	goto a
cH:
	if F == 0 {
		goto de
	}
	if c5 < c4 {
		b = c
		goto a
	}
	if c3 <= c2 {
		goto b
	}
	b = c
	goto a
de:
	if E == 0 {
		goto df
	}
	if c4 < c5 {
		b = c
		goto a
	}
	if c2 <= c3 {
		goto b
	}
	b = c
	goto a
df:
	if D == 0 {
		goto dg
	}
	if c5 != c4 {
		b = c
		goto a
	}
	if c3 == c2 {
		goto b
	}
	b = c
	goto a
dg:
	if C == 0 {
		goto b
	}
	if c3 < c4 {
		goto b
	}
	if c2 < c5 {
		goto b
	}
	b = c
	goto a
cG:
	if F == 0 {
		goto dh
	}
	if u(c9) < u(c8) {
		b = c
		goto a
	}
	if u(c7) <= u(c6) {
		goto b
	}
	b = c
	goto a
dh:
	if E == 0 {
		goto di
	}
	if u(c8) < u(c9) {
		b = c
		goto a
	}
	if u(c6) <= u(c7) {
		goto b
	}
	b = c
	goto a
di:
	if D == 0 {
		goto dj
	}
	if c9 != c8 {
		b = c
		goto a
	}
	if c7 == c6 {
		goto b
	}
	b = c
	goto a
dj:
	if C == 0 {
		goto b
	}
	if u(c7) < u(c8) {
		goto b
	}
	if u(c6) < u(c9) {
		goto b
	}
	b = c
	goto a
cF:
	if F == 0 {
		goto dk
	}
	if dd < dc {
		b = c
		goto a
	}
	if db <= da {
		goto b
	}
	b = c
	goto a
dk:
	if E == 0 {
		goto dl
	}
	if dc < dd {
		b = c
		goto a
	}
	if da <= db {
		goto b
	}
	b = c
	goto a
dl:
	if D == 0 {
		goto dm
	}
	if dd != dc {
		b = c
		goto a
	}
	if db == da {
		goto b
	}
	b = c
	goto a
dm:
	if C == 0 {
		goto b
	}
	if db < dc {
		goto b
	}
	if da < dd {
		goto b
	}
	b = c
	goto a
cE:
	if F == 0 {
		goto dn
	}
	if v(dh) < v(dg) {
		b = c
		goto a
	}
	if v(df) <= v(de) {
		goto b
	}
	b = c
	goto a
dn:
	if E == 0 {
		goto do
	}
	if v(dg) < v(dh) {
		b = c
		goto a
	}
	if v(de) <= v(df) {
		goto b
	}
	b = c
	goto a
do:
	if D == 0 {
		goto dp
	}
	if dh != dg {
		b = c
		goto a
	}
	if df == de {
		goto b
	}
	b = c
	goto a
dp:
	if C == 0 {
		goto b
	}
	if v(df) < v(dg) {
		goto b
	}
	if v(de) < v(dh) {
		goto b
	}
	b = c
	goto a
cD:
	if F == 0 {
		goto dq
	}
	if base.F32_gt(do, dp) != 0 {
		b = c
		goto a
	}
	if base.F32_lt(dm, dn) == 0 {
		goto b
	}
	b = c
	goto a
dq:
	if E == 0 {
		goto dr
	}
	if base.F32_gt(dp, do) != 0 {
		b = c
		goto a
	}
	if base.F32_lt(dn, dm) == 0 {
		goto b
	}
	b = c
	goto a
dr:
	if D == 0 {
		goto ds
	}
	if base.F32_ne(dp, do) != 0 {
		b = c
		goto a
	}
	if base.F32_eq(dn, dm) != 0 {
		goto b
	}
	b = c
	goto a
ds:
	if C == 0 {
		goto b
	}
	if base.F32_le(do, dn) == 0 {
		goto b
	}
	if base.F32_le(dp, dm) == 0 {
		goto b
	}
	b = c
	goto a
cC:
	if F == 0 {
		goto dt
	}
	if base.F64_gt(dk, dl) != 0 {
		b = c
		goto a
	}
	if base.F64_lt(di, dj) == 0 {
		goto b
	}
	b = c
	goto a
dt:
	if E == 0 {
		goto du
	}
	if base.F64_gt(dl, dk) != 0 {
		b = c
		goto a
	}
	if base.F64_lt(dj, di) == 0 {
		goto b
	}
	b = c
	goto a
du:
	if D == 0 {
		goto dv
	}
	if base.F64_ne(dl, dk) != 0 {
		b = c
		goto a
	}
	if base.F64_eq(dj, di) != 0 {
		goto b
	}
	b = c
	goto a
dv:
	if C == 0 {
		goto b
	}
	if base.F64_le(dk, dj) == 0 {
		goto b
	}
	if base.F64_le(dl, di) != 0 {
		b = c
		goto a
	}
	goto b
cB:
	b = ky - kz
	goto a
F:
	kO = -1
	goto G
}
func Fn61561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, o, E, F, G, q, r, e, s, H, d, l, K, L, t i
	var w, N, x, y, O, z, P, Q, R, S, T, V, A, W, X, C i
	var Y, Z i
	var aa, D, g, f, n, ab, ac, ad, ae, af, ag, ah, ai, aj j
	_, _ = E, Z
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	o = h & 1
	if o != 0 {
		goto f
	}
	if h&2 != 0 {
		f = 0
		goto b
	}
	E = 0
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 18699776, 8)))
	*J(p.Add(a, k[48])) = aa + 1
	return
a:
	return
g:
	Z = 0
	ag = *J(p.Add(a, base.MemoryEA(m, 0, 18699776, 8)))
	*J(p.Add(a, k[48])) = ag + 1
	ah = *J(p.Add(a, base.MemoryEA(m, 0, 18699784, 8)))
	*J(p.Add(a, k[49])) = ah - D
	ai = *J(p.Add(a, base.MemoryEA(m, 0, 18699792, 8)))
	if v(ai) <= v(g) {
		goto h
	}
	*J(p.Add(a, k[50])) = g
h:
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 18699800, 8)))
	if v(g) <= v(aj) {
		goto a
	}
	*J(p.Add(a, k[51])) = g
	goto a
b:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if F != 0 {
		goto i
	}
	G = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if q == G {
		goto j
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = r
k:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = -1
	s = e + 32
	if u(s) < u(r+q<<5) {
		e = s
		goto k
	}
j:
	H = 1
	*B(p.Add(a, v(u(c))+1)) = b(H)
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	*J(p.Add(a, v(u(d))+96)) = ab + 1
	if o == 0 {
		goto c
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	*J(p.Add(a, v(u(d))+104)) = ac + f
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	if v(ad) <= v(f) {
		goto l
	}
	*J(p.Add(a, v(u(d))+112)) = f
l:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	if v(f) <= v(ae) {
		goto c
	}
	*J(p.Add(a, v(u(d))+120)) = f
c:
	if h&4 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = 0
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
	*J(p.Add(a, v(u(l))+16)) = af
	K = i(*B(p.Add(a, v(u(c))+438)))
	if K != 1 {
		goto d
	}
	L = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if t == L {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
	x = 136
	base.MemoryCopy(m, N+w*x, l, x)
	y = w + 1
	if u(y) < u(t) {
		z = y
		goto m
	}
	O = 1
	*B(p.Add(a, v(u(c))+1360)) = b(O)
	z = 0
m:
	*I(p.Add(a, v(u(c))+1364)) = z
d:
	P = i(*B(p.Add(a, v(u(c))+439)))
	if P != 1 {
		goto e
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if R == Q {
		goto e
	}
	S = 0
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, S, i(18691008), 4))), base.Ui32(i(1))))
	V = *I(p.Add(a, k[52]))
	A = base.I32_rem_u_s(T, V)
	if A != 0 {
		goto n
	}
	W = 1
	*B(p.Add(a, k[53])) = b(W)
n:
	X = *I(p.Add(a, k[54]))
	C = 136
	base.MemoryCopy(m, X+A*C, l, C)
e:
	Y = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+448)) = Y + -136
	return
f:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	g = 0 - D
	if h&2 == 0 {
		goto g
	}
	f = g
	goto b
}
func Fn63362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, G, J, s, K, t, L, w, d, e, f, h, o, q, j i
	var x, N, O, y, z, A, l, C, D, n, P, g, E, F, r i
	_ = P
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4))) = c
	*I(p.Add(a, v(u(l0))+392)) = c
	*I(p.Add(a, v(u(l0))+196)) = c
	k = l1 + 6
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	switch G {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		o = 11
		goto c
	case 3:
		d = c
		e = 8
		f = c
		goto a
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	default:
	}
	w = 0
	*B(p.Add(a, u(l0))) = b(w)
	return w
d:
	return 1
e:
	return r
b:
	r = 0
	goto e
f:
	A = 0
	l = i(*H(p.Add(a, u(l1))))
	C = i(*H(p.Add(a, v(u(l1))+4)))
	D = i(*H(p.Add(a, v(u(l1))+2)))
	n = C + D
	P = base.B2i32(u(n+3) < u(l))
	if u(n+3) < u(l) {
		goto A
	}
	g = A
B:
	*I(p.Add(a, v(u(l0))+588)) = g
	if 192 < u(g) {
		goto d
	}
	if g == 0 {
		r = A
		goto e
	}
	E = 0
	if g == E {
		r = E
		goto e
	}
	if u(n+3) < u(l) {
		goto C
	}
	F = 0
D:
	base.MemoryCopy(m, l0+396, F, g)
	return 0
g:
	if z == 0 {
		goto b
	}
	goto f
h:
	j = i(*H(p.Add(a, v(u(l1))+4)))
	*I(p.Add(a, v(u(l0))+392)) = j
	if 192 < u(j) {
		goto d
	}
	if j == 0 {
		z = q
		goto g
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if u(x+-5) < 4 {
		goto i
	}
	if x == 15 {
		goto i
	}
	N = i(*H(p.Add(a, v(u(l1))+2)))
	y = k + N + 2
E:
	if j == 0 {
		goto F
	}
	base.MemoryCopy(m, l0+200, y, j)
F:
	if q != 0 {
		goto f
	}
	goto b
c:
	*B(p.Add(a, u(l0))) = b(o)
	q = 0
	goto h
s:
	o = 10
	goto c
a:
	*B(p.Add(a, u(l0))) = b(e)
	h = i(*H(p.Add(a, v(u(l1))+2)))
	*I(p.Add(a, v(u(l0))+196)) = h
	if 192 < u(h) {
		goto d
	}
	if h == 0 {
		goto j
	}
	if h == 0 {
		goto j
	}
	base.MemoryCopy(m, l0+1, l1+7, h)
j:
	if f != 0 {
		q = d
		goto h
	}
	z = d
	goto g
m:
	d = c
	e = 4
	f = 1
	goto a
z:
	d = c
	e = 19
	f = 1
	goto a
y:
	d = c
	e = 18
	f = 1
	goto a
x:
	d = c
	e = 17
	f = 1
	goto a
l:
	L = 16
	*B(p.Add(a, u(l0))) = b(L)
	goto b
w:
	t = 1
	d = t
	e = 15
	f = t
	goto a
v:
	d = c
	e = 14
	f = 1
	goto a
u:
	o = 13
	goto c
t:
	d = c
	e = 12
	f = 1
	goto a
r:
	K = 9
	*B(p.Add(a, u(l0))) = b(K)
	goto b
q:
	s = 1
	d = c
	e = s
	f = s
	goto a
p:
	d = c
	e = 5
	f = 1
	goto a
o:
	d = c
	e = 3
	f = 1
	goto a
n:
	d = c
	e = 2
	f = 1
	goto a
k:
	J = 7
	*B(p.Add(a, u(l0))) = b(J)
	goto b
i:
	O = i(*H(p.Add(a, u(l1))))
	y = k + O
	goto E
A:
	g = l - n + -4
	goto B
C:
	F = k + D + C + 3
	goto D
}
func Fn64492(m *base.Module, l0 int32) {
	a := m.M
	var W, e, X, Y, j, f, Z, q, r, aa, ab, s, k, t, w, c i
	var ac, x, y, z, A, ad, C, ae, af, D, ag, E, F, G, l, H i
	var K, L, d, ah, N, O, ai, g, n, P, Q, R, aj, S, ak, al i
	var am, h, T, an, o, ao, U, V, ap, aq, ar i
	W = m.G0
	e = W - 16
	m.G0 = e
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = X + -1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = Y
c:
	f = *I(p.Add(a, v(u(l0))+24))
	if j == f+4 {
		goto d
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	q = j - Z
	*I(p.Add(a, v(u(l0))+28)) = q
	o = q
e:
	ao = *I(p.Add(a, v(u(l0))+4))
	U = o + ao
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if V&4 != 0 {
		j = o
		goto c
	}
	ap = V | 2
	*B(p.Add(a, u(U))) = b(ap)
	aq = *I(p.Add(a, v(u(l0))+28))
	ar = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+ar)), 0, 4))) = 0
f:
	m.G0 = e + 16
	return
d:
	r = *I(p.Add(a, v(u(l0))+20))
	if r != f {
		goto g
	}
	if f == 0 {
		goto h
	}
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, v(u(l0))+8))
	s = aa * ab
	k = *I(p.Add(a, u(l0)))
	t = r + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c = t - w
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	x = ac + -1
	*I(p.Add(a, v(u(c))+8)) = x
	if x == 0 {
		goto i
	}
	y = (s+11)&-4 + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w+y != z {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = z - y
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, v(u(D))+4)) = ag - s + -8
h:
	*I(p.Add(a, v(u(l0))+28)) = 0
	*J(p.Add(a, v(u(l0))+20)) = 0
	goto f
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(l0))+24)) = E
	F = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, v(u(l0))+8))
	l = F * G
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E+l)), 4, 4))) = H
	K = f + -4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	d = K - L
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	N = -1
	O = ah + N
	*I(p.Add(a, v(u(d))+8)) = O
	ai = *I(p.Add(a, v(u(l0))+24))
	g = ai + G*(F+N) + 4
	*I(p.Add(a, v(u(l0))+28)) = g
	n = *I(p.Add(a, u(l0)))
	if O == H {
		goto j
	}
	P = (l+11)&-4 + 4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if L+P != Q {
		h = g
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = Q - P
	h = g
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	*I(p.Add(a, v(u(T))+4)) = an - l + -8
	o = h
	goto e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if A == 0 {
		goto k
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if c == ad {
		goto a
	}
k:
	C = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c == ae {
		goto a
	}
	Fn64412(m, C, e+8)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto a
	}
l:
	return
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if R == 0 {
		goto m
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if d == aj {
		h = g
		goto b
	}
m:
	S = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if d == ak {
		h = g
		goto b
	}
	Fn64412(m, S, e+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	am = *I(p.Add(a, v(u(l0))+28))
	h = am
	goto b
}
func Fn64861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, c, q, r, O, s, P, Q, R, t, l, S, w, n, g, T i
	var f, x, U, y, V, W, X, Y, Z, z, aa, ab, o, h, A, ac i
	var ad, ae, af, C, ag, D, ah, ai, E, aj, F, ak, al, am, an, ao i
	var G, ap, H, e, aq, ar, J, as, K, L, j, at, d i
	N = m.G0
	c = N - 416
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = c + 208
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = Fn65624(m, r, 192, O, l2, l3, 16044356, c+412)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if R != 0 {
		d = 138
		goto a
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = t
	l = 159
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 372, 4)))
	if S == t {
		d = l
		goto a
	}
	w = 0
	n = w
	g = w
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	f = T + n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 4)))
	U = 0
	y = *I(p.Add(a, k[4]))
	V = Fn9478(m, x)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i, i) i)(m, y, c+208, s, x, V, U)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto f
	}
	z = g + 1
	aa = *I(p.Add(a, v(u(q))+372))
	if u(z) < u(aa) {
		n = n + 112
		g = z
		goto e
	}
	d = l
a:
	m.G0 = c + 416
	return d
b:
	return 0
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if ab != l5 {
		d = l
		goto a
	}
	if l5 == 0 {
		goto c
	}
	o = 0
	h = l4
	A = l5
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	ad = *I(p.Add(a, k[4]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	C = Fn65624(m, c, 192, ad, ae, af, 16044356, c+412)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 1))) = b(D)
	ah = *I(p.Add(a, v(u(c))+412))
	if ah == D {
		goto h
	}
	d = 138
	goto a
d:
	d = 159
	goto a
c:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+92)), 0, 1))))
	if ap != 1 {
		goto d
	}
	H = 0
	e = *I(p.Add(a, v(u(l1))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 468, 4)))
	J = m.T0[ar].(func(*base.Module, i, i, i) i)(m, e, g, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if J == 0 {
		goto i
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = K
	*B(p.Add(a, v(u(e))+177)) = b(K)
	d = J
	goto a
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ac+o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	aj = 0
	F = *I(p.Add(a, k[4]))
	ak = Fn9478(m, E)
	a = m.M
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i, i, i, i) i)(m, F, c, C, E, ak, aj)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto d
	}
	G = A + -1
	if G != 0 {
		o = o + 24
		h = h + 12
		A = G
		goto g
	}
	goto c
i:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = L
	*B(p.Add(a, v(u(e))+177)) = b(L)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4))) = 1
	j = Fn9012(m, 3084)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.MemoryFill(m, j+8, i(0), i(3076))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = f
	*I(p.Add(a, u(j))) = g
	*I(p.Add(a, u(l6))) = j
	d = H
	goto a
}
func Fn65818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var S, e, o, q, r, j, s, t, d, w, x, y, T, z, A, C i
	var D, c, U, E, F, V, k, G, W, J, f, K, l, X, Y, Z i
	var L, N, aa, ab, ac, O, n, P, ad, Q, ae, R, g i
	_ = T
	S = m.G0
	e = S - 16
	m.G0 = e
	base.MemoryCopy(m, l7, l6, i(1032))
	if l9 != 0 {
		goto c
	}
	o = 9 - l8
	q = 3
	if o < q {
		goto h
	}
	r = q
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 1028, 4)))
	if j != 2 {
		goto j
	}
	s = 6
k:
	if u(l3) < u(s) {
		goto c
	}
	if 1023 < u(l3) {
		goto l
	}
	t = 3
m:
	d = t + base.B2i32(16383 < u(l3))
	if u(l1) <= u(d) {
		g = -70
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = j
	w = 4
	if u(l8) < u(w) {
		goto n
	}
	x = 0
o:
	if u(l3) < 1025 {
		goto p
	}
	y = 0
q:
	T = base.B2i32(7 < u(l8))
	if 7 < u(l8) {
		goto r
	}
	z = 0
s:
	if l10 != 0 {
		goto t
	}
	A = 0
u:
	C = base.B2i32(255 < u(l3)) & (base.B2i32(j != 2) | base.B2i32(d != 3))
	if C != 0 {
		goto v
	}
	D = 28715
w:
	c = m.T0[D].(func(*base.Module, i, i, i, i, i, i, i, i, i, i, i) i)(m, l0+d, l1-d, l2, l3, 255, 11, l4, l5, l7, e+12, y|z|A|base.B2i32(l11 != 0))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto x
	}
	if 4294967175 < u(c+-1) {
		goto y
	}
	if 7 < u(l8) {
		goto z
	}
	E = 7
A:
	if u(c) < u(l3-i(u(l3)>>(uint(E+-1)%32))+-2) {
		goto B
	}
y:
	base.MemoryCopy(m, l7, l6, i(1032))
c:
	if 31 < u(l3) {
		goto C
	}
	O = 1
D:
	n = O + base.B2i32(4095 < u(l3))
	P = n + l3
	if u(l1) < u(P) {
		R = -70
		goto E
	}
	switch n + -1 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	ad = l3 << 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(ad)
d:
	if l3 == 0 {
		goto H
	}
	base.MemoryCopy(m, l0+n, l2, l3)
H:
	R = P
E:
	g = R
a:
	m.G0 = e + 16
	return g
h:
	r = o
	goto i
j:
	s = i(8) << (uint(r) % 32)
	goto k
l:
	t = 4
	goto m
B:
	F = *I(p.Add(a, v(u(e))+12))
	if c != 1 {
		goto e
	}
	if 7 < u(l3) {
		goto f
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	k = l2 + 1
	G = l3 + -1
I:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if W != V&255 {
		goto e
	}
	J = G + -1
	if J == 0 {
		goto f
	}
	k = k + 1
	G = J
	goto I
n:
	x = w
	goto o
p:
	y = x
	goto q
r:
	z = 2
	goto s
t:
	A = 8
	goto u
v:
	D = 28714
	goto w
x:
	return 0
z:
	E = l8
	goto A
b:
	g = c + d
	goto a
J:
	ac = i(u(c) >> 10)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ac)
	*I(p.Add(a, u(l0))) = c<<22 + l3<<4 | f | 12
	goto b
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c<<18 + l3<<4 | f | 8
	goto b
L:
	if C != 0 {
		goto M
	}
	L = 0
N:
	N = L | l3<<4 + c<<14
	aa = i(u(N) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(aa)
	ab = f | N
	*H(p.Add(a, u(l0))) = h(ab)
	goto b
f:
	base.MemoryCopy(m, l7, l6, i(1032))
	if 31 < u(l3) {
		goto O
	}
	K = 1
P:
	l = K + base.B2i32(4095 < u(l3))
	switch l + -1 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	}
	X = l3<<3 | 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(X)
g:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 1))) = b(Z)
	g = l + 1
	goto a
e:
	if F != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 1028, 4))) = 1
S:
	if F != 0 {
		goto T
	}
	f = 2
U:
	switch d + -3 {
	default:
		goto L
	case 1:
		goto K
	case 2:
		goto J
	}
T:
	f = 3
	goto U
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l3<<4 | 13
	goto g
Q:
	Y = l3<<4 | 5
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(Y)
	goto g
O:
	K = 2
	goto P
M:
	L = 4
	goto N
C:
	O = 2
	goto D
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l3<<4 | 12
	goto d
F:
	Q = 4
	ae = l3<<(uint(Q)%32) | Q
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(ae)
	goto d
}
func Fn66347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aF, d, z, A, aG, aH, n, C, aI, D, aJ, E, aK, F, o, aL i
	var G, K, L, N, O, P, Q, s, R, S, f, aM, g, aN, T, V i
	var aO, aP, e, c, W, t, X, aQ, Y, Z, aa, ab, ac, ad, ae, af i
	var q, ag, ah, w, ai, aR, aj, ak, al, am, k, aS, aT, aU, x, aV i
	var an, r, ao, ap, aq, ar, l, aW, aX, as i
	var y, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	_ = aI
	aF = m.G0
	d = aF - 32
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	if 33 < u(z) {
		goto b
	}
	A = 0
	*I(p.Add(a, v(u(l6))+4)) = A
	aG = *I(p.Add(a, u(l6)))
	L = A
	N = aG
c:
	Q = 0
	s = L
	R = N
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	S = base.I32_wrap_i64(j(v(au) >> 32))
	if u(S) < u(s) {
		goto e
	}
	f = s
f:
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, R, base.I32_wrap_i64(au), f)
g:
	aM = *I(p.Add(a, u(l6)))
	g = aM + f
	*I(p.Add(a, u(l6))) = g
	aN = *I(p.Add(a, v(u(l6))+4))
	T = aN - f
	*I(p.Add(a, v(u(l6))+4)) = T
	if 14 <= u(T) {
		goto h
	}
	V = 0
	r = V
	ao = g
	ap = V
i:
	*I(p.Add(a, v(u(l6))+4)) = r
	aq = f + Q + ap
	if l5 != 1 {
		as = aq
		goto j
	}
	ar = 5
	if u(r) < u(ar) {
		goto k
	}
	l = ar
l:
	if l == 0 {
		goto m
	}
	base.MemoryCopy(m, ao, i(1547194), l)
m:
	aW = *I(p.Add(a, u(l6)))
	*I(p.Add(a, u(l6))) = aW + l
	aX = *I(p.Add(a, v(u(l6))+4))
	*I(p.Add(a, v(u(l6))+4)) = aX - l
	as = aq + l
j:
	m.G0 = d + 32
	return as
n:
	O = K - o
	*I(p.Add(a, v(u(l6))+4)) = O
	P = G + o
	*I(p.Add(a, u(l6))) = P
	Q = o
	s = O
	R = P
	goto d
b:
	aH = *I(p.Add(a, u(l6)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	y = *J(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 27
	*I(p.Add(a, v(u(d))+24)) = 1528514
	if -1 < y {
		goto o
	}
	C = 0
p:
	aI = base.B2i32(n == -1)
	if n == -1 {
		goto q
	}
	D = i(u(n) >> 2)
r:
	aJ = base.I32_div_u_s(D, i(1000))
	if n == -1 {
		goto s
	}
	at = y
t:
	if u(l0) < 3 {
		goto u
	}
	if l0 == 3 {
		goto v
	}
	E = 842672
w:
	F = E
x:
	*U(p.Add(a, v(u(d))+20)) = u(at)
	*I(p.Add(a, v(u(d))+16)) = aJ
	*I(p.Add(a, v(u(d))+12)) = l2
	o = Fn66348(m, aH, z, d+24, F, d+20, d+16, d+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto y
	}
	G = *I(p.Add(a, u(l6)))
	K = *I(p.Add(a, v(u(l6))+4))
	if 0 <= o {
		goto n
	}
	L = K
	N = G
	goto c
o:
	C = 999999992
	goto p
q:
	D = C
	goto r
s:
	at = y>>63 ^ -1
	goto t
u:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 14735108, 4)))
	F = aK
	goto x
v:
	E = 882525
	goto w
y:
	return 0
e:
	f = S
	goto f
h:
	aO = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aO)
	if l4 <= -1 {
		goto z
	}
	e = g + 1
	c = l4
A:
	if 99 < u(c) {
		goto B
	}
	W = i(u(c*103) >> 10)
	t = 8
	X = (c + -10) >> (uint(t) % 32)
	aQ = i(u((W*16777206+c)<<(uint(t)%32)+W+12336) >> (uint(X&t) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(aQ)
	k = e + X + 2
a:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(aS)
	aT = 8285
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(aT)
	aU = *I(p.Add(a, u(l6)))
	x = k + 2
	*I(p.Add(a, u(l6))) = x
	aV = *I(p.Add(a, v(u(l6))+4))
	an = x - aU
	r = aV - an
	ao = x
	ap = an
	goto i
z:
	aP = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(aP)
	e = g + 2
	c = 0 - l4
	goto A
B:
	if !(9999 < u(c)) {
		Y = i(u(c*10486) >> 20)
		Z = (Y*-100+c)<<16 | Y
		aa = i(u(Z*103)>>10) & 983055
		ab = (aa*16777206+Z)<<8 + aa
		ac = base.I32_ctz(ab)
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = i(u(ab+808464432) >> (uint(ac&24) % 32))
		k = e - i(u(ac)>>3) + 4
		goto a
	}
	if !(99999999 < u(c)) {
		ad = 10000
		ae = base.I32_div_u_s(c, ad)
		av = base.I64_extend_i32_u(c-ae*ad)<<32 | base.I64_extend_i32_u(ae)
		aw = j(v(av*10486)>>20) & 545460846719
		ax = (aw*281474976710556+av)<<16 + aw
		ay = j(v(ax*103)>>10) & 4222189076152335
		az = (ay*72057594037927926+ax)<<8 + ay
		aA = base.I64_ctz(az)
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = j(v(az+3472328296227680304) >> (uint(aA&56) % 64))
		k = e - i(u(base.I32_wrap_i64(aA))>>3) + 8
		goto a
	}
	af = 100000000
	q = base.I32_div_u_s(c, af)
	ag = 10
	ah = i(u(q*103) >> (uint(ag) % 32))
	w = 8
	ai = (q + -10) >> (uint(w) % 32)
	aR = i(u((ah*16777206+q)<<(uint(w)%32)|ah+12336) >> (uint(ai&w) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(aR)
	aj = e + ai
	ak = c - q*af
	al = 10000
	am = base.I32_div_u_s(ak, al)
	aB = base.I64_extend_i32_u(ak-am*al)<<32 | base.I64_extend_i32_u(am)
	aC = j(v(aB*10486)>>20) & 545460846719
	aD = (aC*281474976710556+aB)<<16 + aC
	aE = j(v(aD*103)>>10) & 4222189076152335
	*J(p.Add(a, base.MemoryEA(m, v(u(aj+2)), 0, 8))) = (aE*72057594037927926+aD)<<8 + aE + 3472328296227680304
	k = aj + ag
	goto a
k:
	l = r
	goto l
}
func Fn66467(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o i
	var q j
	_, _ = k, n
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn66465(m, b+12, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = f + 1
	Fn66468(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = Fn66466(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = Fn66466(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
