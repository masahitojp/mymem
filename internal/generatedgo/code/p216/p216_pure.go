package p216

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p215"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn148(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, s, t, w, x, y, z, A, B i
	var C, D, E, F, b, e, G, f, H, J, g, h, K, L, N, O i
	var P, Q, R, S, T, c i
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		c = d
		goto b
	}
	Fn135(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 4)))
	Fn3734(m, l, 531707, 3888)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	Fn4796(m, o, 49)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	Fn3734(m, r, 531707, 3890)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	Fn3736(m, t, w, 531707, 3891)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	Fn3734(m, y, 531707, 3892)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	Fn3734(m, A, 531707, 3893)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	Fn3734(m, C, 531707, 3894)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	Fn3229(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = l0 + 612
	e = 0
c:
	G = *I(p.Add(a, v(u(l0))+636))
	if u(G) <= u(e) {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(l0))+608))
	if H != f {
		goto f
	}
	*I(p.Add(a, v(u(l0))+608)) = 0
f:
	Fn3229(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
e:
	b = b + 4
	e = e + 1
	goto c
b:
	return c
a:
	return 0
d:
	g = 0
	*I(p.Add(a, v(u(l0))+636)) = g
	h = *I(p.Add(a, v(u(l0))+608))
	if h == g {
		goto g
	}
	Fn3229(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+608)) = 0
g:
	Fn137(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+892))
	Fn3734(m, N, 531707, 3915)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+900))
	Fn3734(m, P, 531707, 3916)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+220))
	base.MemoryFill(m, l0+224, i(0), i(700))
	*I(p.Add(a, v(u(l0))+220)) = R & 24576
	S = Fn274(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		c = g
		goto b
	}
	*I(p.Add(a, v(u(l0))+36)) = 768
	c = 1
	goto b
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, d, n, e, b, o, q, r, s, t, w, x, y, f, z i
	var A, g, B, C, h, D, E, c, F, G, H, J, K, L, N, O i
	var P, j, Q i
	if l0 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l3 != 0 {
		goto d
	}
b:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531860, 805, 37941)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	if l1 != 1 {
		goto e
	}
	e = l3 + 4
	b = Fn3730(m, e, 531860, 818)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = -805240832
	if l3 == 0 {
		goto f
	}
	base.MemoryCopy(m, b+4, l2, l3)
f:
	q = Fn438(m, l0, 2, b, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn3734(m, b, 531860, 827)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return q
	}
a:
	return 0
c:
	return 0
e:
	t = Fn439(m, l1, l2, l3, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 531860, 832, 37941)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 388, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if g != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 531860, 836, 37941)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 20, 786691, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	c = Fn3733(m, E, l3, 531860, 840)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+216))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4))) = c
	if l3 == 0 {
		goto i
	}
	base.MemoryCopy(m, c, l2, l3)
i:
	J = *I(p.Add(a, v(u(l0))+216))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4))) = l3
	L = Fn439(m, l1, l2, l3, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		return 1
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531860, 853, 37941)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 20, 388, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
}
func Fn533(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, f, B, C, D, h, n, E, o, F, q, G, K, b, d, L i
	var N, r, O, s, P, t, Q, R, c, S, e, T, w, U, j, x i
	var y, V, W, X, z, Y, Z, aa, ab, k, ac, ad, ae, af, l, ag i
	var g i
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	Fn3734(m, B, 531720, 2954)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 8))) = 0
	D = *I(p.Add(a, v(u(l0))+184))
	h = D << 2
	n = *I(p.Add(a, v(u(l0))+732))
	if n == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	base.MemoryFill(m, n, i(0), h)
i:
	E = *I(p.Add(a, v(u(l0))+732))
	q = E
j:
	if q != 0 {
		goto k
	}
	g = 0
c:
	m.G0 = f + 16
	return g
a:
	return 0
h:
	o = Fn3731(m, h, 531720, 2962)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+732)) = o
	q = o
	goto j
k:
	G = *I(p.Add(a, v(u(l0))+716))
	if G != 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+712))
	if K != 0 {
		goto e
	}
	b = f + 12
	d = *I(p.Add(a, v(u(l0))+1768))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 18, 2))))
	switch L & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	N = *I(p.Add(a, v(u(l0))+60))
	if N != 1 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if r == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	c = O
b:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	e = 0
o:
	T = *I(p.Add(a, v(u(l0))+184))
	if u(T) <= u(e) {
		goto d
	}
	w = Fn519(m, l0, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	j = S
	x = c + 1
p:
	y = x + -1
	if y == 0 {
		goto g
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 2))))
	if V != W {
		j = j + 2
		x = y
		goto p
	}
	X = *I(p.Add(a, v(u(l0))+732))
	z = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(X+e<<(uint(z)%32))), 0, 4))) = z
g:
	e = e + 1
	goto o
q:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 531720, 3000, 140517)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 40, 376, l, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = l
	goto c
d:
	g = 1
	goto c
e:
	Y = Fn534(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 531720, 2992, 140517)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = k
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9370524
	c = 1
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9370522
	c = 1
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9370522
	c = 2
	goto b
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if s != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
		P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
		c = P
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = Q
	R = *I(p.Add(a, v(u(t))+832))
	c = R
	goto b
r:
	ad = *I(p.Add(a, v(u(l0))+3752))
	if ad == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var l, n, d, o, q, b, r, s, t, e, w, c, x, y, z, f i
	var A, B, C, D, E, g, F, G, H, J, K, h, L, N, j, O i
	var P, Q, R, S, k, T i
	if l11 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 527647, 31, 374475)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 786691, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return -2
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = Fn2713(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2476, 4))) = b
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527647, 36, 374475)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 786691, e, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return 0
d:
	c = Fn2607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4))) = c
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 527647, 43, 374475)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 786691, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	B = Fn2614(m, c, l11, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < B {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 527647, 48, 374475)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 786691, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	G = Fn2723(m, b, l8, 0, l2, l4, base.B2i32(q == 1))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 527647, 63, 374475)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 20, 786691, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	if b != 0 {
		goto h
	}
	j = 0
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	if O == 0 {
		goto j
	}
	P = Fn655(m, l0, b, l8, l11)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
j:
	if u(l7) < 65 {
		goto k
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 527647, 78, 374475)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, 786691, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = N
	goto i
k:
	if l7 == 0 {
		goto l
	}
	base.MemoryCopy(m, l0+2520, l6, l7)
l:
	return 1
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, d, o, q, f, A, r, C, s, D, E, F, g, G, h, t i
	var H, J, j, K, c, w, L, N, O, k, P, Q, R, e, S, T i
	var l, x, U, n, V, y, b i
	z = m.G0
	d = z - 16
	m.G0 = d
	o = d + 12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(q) < 2 {
		s = 0
		goto e
	}
	f = *I(p.Add(a, u(l1)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = A << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = r
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = q + -2
	*I(p.Add(a, u(l1))) = f + 2
	*I(p.Add(a, u(o))) = r | C
	s = 1
e:
	if s == 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l1))+4))
	if D == 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 522350, 2127, 314732)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 50, 159, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = g
b:
	m.G0 = d + 16
	return b
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2228, 4)))
	if u(h) < u(t) {
		goto h
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 522350, 2132, 314732)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 47, 114, j, j)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = j
		goto b
	}
a:
	return 0
h:
	c = *I(p.Add(a, v(u(l0))+1884))
	if h != 0 {
		goto i
	}
	if t == 2 {
		goto j
	}
	if c != 0 {
		goto c
	}
j:
	w = 1
	*I(p.Add(a, v(u(l0))+936)) = w
	Fn456(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1884)) = 0
	b = w
	goto b
c:
	Q = *I(p.Add(a, v(u(l0))+164))
	switch Q + -3 {
	case 0, 4:
		goto k
	default:
	}
	R = *I(p.Add(a, v(u(l0))+1880))
	l = R
d:
	base.MemoryCopy(m, l0+1000, c+8, i(64))
	x = l
l:
	Fn456(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 1
	*I(p.Add(a, v(u(l0))+936)) = n
	V = *I(p.Add(a, v(u(l0))+1884))
	y = 0
	*I(p.Add(a, v(u(l0))+1884)) = y
	*I(p.Add(a, v(u(l0))+1880)) = V
	if h == y {
		b = n
		goto b
	}
	*I(p.Add(a, v(u(l0))+2208)) = 0
	b = n
	goto b
i:
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 522350, 2150, 314732)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = k
	goto b
k:
	e = *I(p.Add(a, v(u(l0))+1880))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 748, 4)))
	if S != 0 {
		l = e
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 748, 4)))
	if T != 0 {
		x = e
		goto l
	}
	l = e
	goto d
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, o, ab, b, J, ac, K, q, L, N, d, r, O, P, Q, c i
	var e, ad, ae, R, f, s, af, ag, ah, ai, T, U, t, w, V, W i
	var g, x, h, y, z, A, k, C, D, E, aj, X, Y, l, ak, n i
	var F, al, G, Z, aa i
	H = 0
	if l1 < H {
		aa = H
		goto g
	}
	if l2 != 0 {
		b = l2
		J = 0
		goto h
	}
	o = Fn1365(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	b = o
	J = o
h:
	if l1 != 0 {
		goto i
	}
	Fn1371(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	aa = b
g:
	return aa
c:
	return 0
a:
	return 0
i:
	K = l0 + l1 + -1
	if l3 != 0 {
		goto j
	}
	q = l0
k:
	L = 0
	if l4 != 0 {
		d = L
		r = L
		goto l
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	d = N << 24 >> 31 & 255
	r = i(u(N) >> 7)
l:
	if l3 != 0 {
		goto m
	}
	O = 1
n:
	if l3 != 0 {
		goto o
	}
	P = -1
p:
	if l3 != 0 {
		goto q
	}
	Q = K
r:
	c = l1
	e = q
s:
	if c < 1 {
		goto t
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if d != ad {
		goto u
	}
	c = c + -1
	e = e + O
	goto s
j:
	q = K
	goto k
m:
	O = -1
	goto n
o:
	P = 1
	goto p
q:
	Q = l0
	goto r
b:
	s = i(u(f+-1)>>2) + 1
	af = Fn1370(m, b, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto v
	}
	Fn1363(m, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
e:
	f = R + 1
	goto b
t:
	if d == 255 {
		R = 0
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	goto d
u:
	if d != 255 {
		f = c
		goto b
	}
	ae = i(*S(p.Add(a, u(e))))
	if ae < 0 {
		f = c
		goto b
	}
	R = c
	goto e
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	*I(p.Add(a, v(u(b))+4)) = s
	ai = *I(p.Add(a, u(b)))
	T = f
	U = Q
	t = 0
	w = s
	V = r
w:
	if w == 0 {
		goto x
	}
	W = 0
	x = T
	y = U
	A = W
	C = W
	E = V
	g = x
	h = y
	z = A
	k = C
	D = E
y:
	if g < 1 {
		goto f
	}
	if 31 < u(k) {
		goto f
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	X = d ^ aj
	Y = (X + D) & 255
	x = g + -1
	y = h + P
	A = i(j(Y<<(uint(k)%32)) | j(z))
	C = k + 8
	E = base.B2i32(u(Y) < u(X))
	g = x
	h = y
	z = A
	k = C
	D = E
	goto y
x:
	l = *I(p.Add(a, v(u(b))+4))
	if l < 1 {
		Z = l
		goto z
	}
	ak = *I(p.Add(a, u(b)))
	n = l
	F = l<<2 + ak + -4
A:
	if 1 <= n {
		goto B
	}
	G = 0
C:
	*I(p.Add(a, v(u(b))+4)) = G
	Z = G
z:
	if Z != 0 {
		goto D
	}
	*I(p.Add(a, v(u(b))+12)) = 0
D:
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+t<<2)), 0, 4))) = z
	T = g
	U = h
	t = t + 1
	w = w + -1
	V = D
	goto w
B:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if al != 0 {
		G = n
		goto C
	}
	n = n + -1
	F = F + -4
	goto A
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, H, c, f, h, e, J, b, K, L, o, N, O, q, r, P i
	var s, Q, R, S, T, j, t, U, V, W, X, Y, Z, w, x, aa i
	var ab, ac, y, z, A, ad, ae, af, ag, ah, ai, B, aj, C, ak, k i
	var D, E, F, l, n, al, am, G, an, g i
	d = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = d
	if l0 == d {
		g = d
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f == 0 {
		g = d
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if h == 0 {
		g = d
		goto c
	}
	e = Fn3798(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		g = d
		goto c
	}
	b = Fn1416(m, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	Fn1421(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	N = Fn1907(m, h, e, o, l3, l4, b, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		y = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	r = *I(p.Add(a, v(u(f))+16))
	if r != 0 {
		goto g
	}
	j = 4
h:
	if q == 0 {
		w = j
		goto i
	}
	t = Fn2043(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t < 1 {
		goto b
	}
	V = Fn3808(m, e, 43428, q, i(u(t+7)>>3))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Y = Fn3801(m, e, 356188, i(u(X)>>12)&1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	w = j | 129
i:
	x = Fn3811(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = m.T0[l2].(func(*base.Module, i, i, i) i)(m, l1, w, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = x
	A = ab
j:
	Fn3799(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn3882(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+12))
	Fn3734(m, af, 527305, 601)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+8))
	Fn3734(m, ah, 527305, 602)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if B == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+36)) = B + -1
l:
	Fn1420(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = A
c:
	m.G0 = c + 16
	return g
a:
	return 0
d:
	z = 0
	A = y
	goto j
b:
	y = 0
	goto d
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	s = Fn2093(m, h, r, P, c+12, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(c))+12))
	S = Fn3810(m, e, 532576, R, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	j = 6
	goto h
e:
	goto l
k:
	aj = *I(p.Add(a, v(u(b))+24))
	C = aj + -1
	*I(p.Add(a, v(u(b))+24)) = C
	ak = *I(p.Add(a, v(u(b))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ak+C<<2)), 0, 4)))
	D = *I(p.Add(a, v(u(b))+32))
	if u(D) <= u(k) {
		goto f
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = k - D
	*I(p.Add(a, v(u(b))+12)) = E + F
	l = F
	n = (E + -1) & 15
m:
	if l == 0 {
		goto f
	}
	if n != 0 {
		goto n
	}
	al = *I(p.Add(a, v(u(b))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = am
	G = 15
o:
	l = l + 1
	n = G
	goto m
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = k
	goto e
n:
	G = n + -1
	goto o
}
func Fn1994(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, Z, h, aa, ab, J, x, K, ac, c, y, j, ad, ae, af i
	var L, ag, b, ah, N, z, l, ai, n, O, P, o, Q, R, aj, S i
	var ak, T, q, A, al, am, B, an, C, ao, ap, aq, U, V, ar, r i
	var D, as, at, W, au, X, e, f, s, t, w, av, aw, Y, ax, ay i
	var E, F, G, H, az, aA, aB, aC i
	_, _ = ah, ax
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	h = Fn1418(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h == 0 {
		s = d
		t = d
		w = d
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+36))
	J = *I(p.Add(a, v(u(l0))+20))
	if J != 0 {
		c = J
		goto k
	}
	x = 0
	K = Fn1366(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if K == 0 {
		s = x
		t = x
		w = x
		goto e
	}
	c = K
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if y == 0 {
		goto d
	}
	if ab&4 == 0 {
		goto l
	}
	j = Fn1365(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	ae = Fn1439(m, j, y, 9391864)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		b = j
		goto f
	}
	X = j
m:
	e = X
	f = 0
b:
	s = e
	t = f
	w = c
e:
	av = *I(p.Add(a, v(u(l0))+20))
	Fn1371(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+16))
	if Y == 0 {
		E = d
		F = s
		G = t
		H = w
		goto g
	}
	ax = Fn2064(m, g, Y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = d
	F = s
	G = t
	H = w
g:
	Fn2033(m, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn1360(m, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn1420(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn1363(m, F)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		return E
	}
a:
	return 0
d:
	X = 0
	goto m
f:
	ah = 9391864
	if b == 0 {
		goto n
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if z != 0 {
		goto o
	}
	l = 1
p:
	ai = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if z != ai {
		q = l
		goto c
	}
	n = *I(p.Add(a, v(u(b))+4))
	O = *I(p.Add(a, k[0]))
	if O < n {
		q = l
		goto c
	}
	if z != 0 {
		goto q
	}
	P = -1
r:
	if n < O {
		goto h
	}
	o = n<<2 + -4
	Q = n + 1
s:
	R = Q + -1
	if 1 <= R {
		goto t
	}
	A = 0
i:
	if 1 <= A {
		goto j
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 520677, 303, 27737)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 16, 122, B, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = b
	f = B
	goto b
l:
	L = Fn1368(m, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	b = L
	goto f
j:
	C = 0
	ao = Fn1679(m, c, b, C, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		e = b
		f = C
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if aq == 0 {
		goto j
	}
	U = *I(p.Add(a, v(u(l0))+16))
	if U != 0 {
		r = U
		goto u
	}
	V = Fn2036(m, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if V == 0 {
		e = b
		f = C
		goto b
	}
	r = V
u:
	D = 0
	as = Fn2073(m, g, r, c, D, D, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto v
	}
	e = b
	f = r
	goto b
n:
	if b != 0 {
		goto w
	}
	N = 1
x:
	A = N
	goto i
w:
	N = -1
	goto x
o:
	l = -1
	goto p
c:
	A = q
	goto i
q:
	P = 1
	goto r
h:
	q = P
	goto c
t:
	aj = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aj+o)), 0, 4)))
	ak = *I(p.Add(a, k[1]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ak+o)), 0, 4)))
	if u(T) < u(S) {
		q = l
		goto c
	}
	if u(T) <= u(S) {
		o = o + -4
		Q = R
		goto s
	}
	goto h
v:
	*I(p.Add(a, v(u(l0))+16)) = r
	*I(p.Add(a, v(u(l0))+20)) = c
	W = 1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = au + W
	E = W
	F = b
	G = 0
	H = D
	goto g
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, b, r, s, g, t, h, w, x, f, y, z, A, d, B i
	var j, C, D, E, F, k, G, H, J, K, L, N, l, O, P, Q i
	var n, o, R, S, T, U, V, W, e i
	_, _ = C, P
	q = m.G0
	c = q - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 524202, 760, 26562)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 134, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	e = -1
b:
	m.G0 = c + 16
	return e
h:
	V = Fn3064(m, l0, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
	goto b
f:
	h = *I(p.Add(a, v(u(l0))+12))
	if h&2048 == 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 524202, 765, 26562)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 188, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = f
		goto b
	}
a:
	return 0
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if z != 256 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if A == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(b))+20))
	if d == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if B == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = h | 2048
	j = *I(p.Add(a, v(u(d))+8))
	C = Fn2576(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+24))
	F = *I(p.Add(a, v(u(d))+100))
	k = m.T0[F].(func(*base.Module, i, i, i, i, i) i)(m, E, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < k {
		goto e
	}
	H = Fn2579(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 524202, 781, 26562)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(d))+4))
	if j != 0 {
		goto j
	}
	l = 9359917
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = N
	Fn2574(m, 6, 234, 173780, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = Fn2580(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = k
	goto b
d:
	T = Fn3061(m, l0, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 1 <= T {
		goto h
	}
	goto g
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if n == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	if o == 0 {
		goto d
	}
	R = m.T0[o].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
	goto b
j:
	l = j
	goto k
}
func Fn3260(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l0 != 0 {
		a = Fn3261(m, l0, 3, 0, l1)
		b = m.ExcPending
		if b != 0 {
			return 0
		}
		return a
	}
	return 0
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, f, o, g, q, r, h, s, d, e, t, w, x, y, z i
	var A, j, B, C, k, D, E, F, G, l, H, J, c i
	_, _ = t, z
	n = m.G0
	b = n - 96
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if o != 0 {
		goto f
	}
	c = 0
b:
	m.G0 = b + 96
	return c
c:
	c = -2
	goto b
d:
	c = g
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	if l == 0 {
		goto c
	}
	H = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = H
	goto b
f:
	if l1 != 3 {
		goto c
	}
	base.MemoryFill(m, b+16, i(0), i(80))
	g = Fn3262(m, l0, b+16, 80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g < 1 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+56))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if h != 0 {
		goto g
	}
	d = 0
h:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	t = Fn2576(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn2612(m, d, b+16, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn2578(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn3537(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2603(m, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = Fn3536(m, j, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		c = e
		goto b
	}
	E = Fn3535(m, j, k, 986, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = e
		goto b
	}
	G = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = G
	goto d
a:
	return 0
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	d = s
	goto h
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, q, r, s, e, t, w, x, y, g, d, h, j i
	var k, z, A, f i
	_ = A
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	r = Fn2971(m, o, q, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
b:
	m.G0 = c + 16
	return f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	e = Fn3260(m, l0, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 1 {
		f = e
		goto b
	}
	w = *I(p.Add(a, v(u(c))+12))
	x = Fn4140(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	d = g
d:
	h = x + d
	j = l1 + d
	if l2-base.B2i32(l2 != g) == d {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if k != 0 {
		goto f
	}
g:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(z)
h:
	A = Fn9478(m, h)
	a = m.M
	f = e
	goto b
a:
	return 0
e:
	if l2 == 0 {
		goto h
	}
	goto g
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
	d = d + 1
	goto d
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var U, s, t, g, d, h, j, V, W, X, k, l, n, Y, A, w i
	var C, Z, D, E, F, aa, ab, ac, G, o, e, q, r, ad, H, x i
	var J, ae, K, L, N, f, af, ag, O, ah, P, y, Q, ai, R, S i
	var T, c, aj, ak, al, z i
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	s = l0
	t = l1
	g = l2
	d = U
	h = l1
	j = l0
c:
	if d == 0 {
		goto d
	}
	if g != 0 {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+d)), 0, 1))))
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
		X = V ^ W
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(X)
		k = 1
		s = s + k
		t = t + k
		g = g + -1
		d = (d + k) & 15
		h = h + k
		j = j + k
		goto c
	}
d:
	if (t|l5|s)&3 == 0 {
		goto e
	}
	l = 0
	n = d
f:
	if g == l {
		z = n
		goto a
	}
	if n != 0 {
		goto g
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l5, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = 1
	w = 15
h:
	C = l4 + w
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = A + Z
	*B(p.Add(a, u(C))) = b(D)
	E = -1
	F = w + E
	if F != E {
		A = i(u(D) >> 8)
		w = F
		goto h
	}
g:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+n)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+l)), 0, 1))))
	ac = aa ^ ab
	*B(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 1))) = b(ac)
	G = 1
	l = l + G
	n = (n + G) & 15
	goto f
a:
	*I(p.Add(a, u(l6))) = z
	return
e:
	o = g
	e = d
	q = h
	r = j
i:
	if u(o) < 16 {
		goto j
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l5, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	H = 1
	x = 15
k:
	J = l4 + x
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	K = H + ae
	*B(p.Add(a, u(J))) = b(K)
	L = -1
	N = x + L
	if N != L {
		H = i(u(K) >> 8)
		x = N
		goto k
	}
	f = 0
l:
	if 15 < u(f) {
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5+f)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 4))) = af ^ ag
	f = f + 4
	goto l
b:
	return
j:
	if o == 0 {
		z = e
		goto a
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l5, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	P = 1
	y = 15
n:
	Q = l4 + y
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	R = P + ai
	*B(p.Add(a, u(Q))) = b(R)
	S = -1
	T = y + S
	if T != S {
		P = i(u(R) >> 8)
		y = T
		goto n
	}
	c = 0
o:
	if o == c {
		goto p
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+e+c)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+e+c)), 0, 1))))
	al = aj ^ ak
	*B(p.Add(a, base.MemoryEA(m, v(u(q+e+c)), 0, 1))) = b(al)
	c = c + 1
	goto o
m:
	O = 16
	o = o + -16
	e = 0
	q = q + O
	r = r + O
	goto i
p:
	z = e + c
	goto a
}
func Fn4098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, d, g, h, C, l, n, D, E, F, e, o, q, G, H i
	var K, L, r i
	var s, t, f, k, N, O, w, P, Q, x, R, S, T, U, V, W j
	var X, Y, y, Z, aa, z, ab, ac, ad, ae, af, ag j
	A = m.G0
	c = A - 16
	m.G0 = c
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	t = s + base.I64_extend_i32_u(i(u(l2)>>4))
	d = l1
	f = s + 1
c:
	if v(t) < v(f) {
		goto d
	}
	k = f
	g = 0
e:
	if base.I32_wrap_i64(k)&1 != 0 {
		goto f
	}
	k = j(v(k) >> 1)
	g = g + 1
	goto e
b:
	m.G0 = c + 16
	return r
d:
	e = l2 & 15
	if e == 0 {
		goto g
	}
	X = *J(p.Add(a, v(u(l0))+32))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	y = X ^ Y
	*J(p.Add(a, v(u(l0))+88)) = y
	Z = *J(p.Add(a, v(u(l0))+40))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	z = Z ^ aa
	*J(p.Add(a, v(u(l0))+96)) = z
	o = c + e
	q = 16 - e
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, o, i(0), q)
h:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, c, d, e)
i:
	G = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(G)
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = ab ^ y
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = ac ^ z
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, u(l0)))
	m.T0[K].(func(*base.Module, i, i, i))(m, c, c, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	ae = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+104)) = ad ^ ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	ag = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(l0))+112)) = af ^ ag
g:
	*J(p.Add(a, v(u(l0))+72)) = t
	r = 1
	goto b
j:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	w = N ^ O
	*J(p.Add(a, v(u(l0))+88)) = w
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	x = P ^ Q
	*J(p.Add(a, v(u(l0))+96)) = x
	l = 8
	n = c + l
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = R ^ x
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S ^ w
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, u(l0)))
	m.T0[E].(func(*base.Module, i, i, i))(m, c, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	U = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+104)) = T ^ U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	W = *J(p.Add(a, u(n)))
	*J(p.Add(a, v(u(l0))+112)) = V ^ W
	d = d + 16
	f = f + 1
	goto c
f:
	h = Fn4100(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	r = 0
	goto b
a:
	return 0
}
func Fn4152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, f, t, w, x, y, z, A, B, g, C, h, D, j, E i
	var F, G, k, H, b, K, L, N, O, c, P, l, Q, R, S, T i
	var n, V, d, o, W, X, e, Y, Z, q, aa i
	_ = Z
	if l0 != 0 {
		goto b
	}
	if l1 != 0 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523176, 783, 376620)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 8, 524550, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	if l1 == 0 {
		goto g
	}
	w = Fn4143(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
g:
	if l2 == 0 {
		goto c
	}
	y = Fn4144(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
h:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 523176, 790, 376620)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 8, 102, g, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
c:
	if l0 == 0 {
		goto i
	}
	h = Fn4142(m, l0, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto d
	}
	return 0
d:
	K = Fn4153(m, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 523176, 809, 376620)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 8, 786704, c, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = c
k:
	Fn1109(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return q
i:
	j = Fn1110(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto d
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 523176, 803, 376620)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 8, 524301, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
j:
	if l0 == 0 {
		goto e
	}
	l = 0
	Q = Fn4150(m, b, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 523176, 817, 376620)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 8, 102, n, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = l
f:
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	Z = Fn4028(m, Y)
	a = m.M
	q = e
	goto k
e:
	d = 0
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(14759168), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	if o == d {
		e = d
		goto f
	}
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, u(b))) = l1
	W = Fn4154(m, b, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, u(b))) = 0
	e = W
	goto f
}
func Fn4341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, z, A, B, f, g, C, D, h, E, j, k, F, G, H i
	var l, n, J, K, o, L, q, r, N, O, P, s, t, Q, R, w i
	var S, T, U, V, W, X, x, Y, Z, aa, ab, ac, b, c, ad, d i
	e = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = Fn4149(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch z + -21 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		d = e
	}
d:
	return d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c + 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = ad | 16
	d = 1
	goto d
b:
	if b == 0 {
		d = e
		goto d
	}
	c = b
	goto c
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if s == 0 {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if t != 0 {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 531684, 755, 304094)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 33, 122, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l == 0 {
		goto k
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n != 0 {
		goto l
	}
k:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531684, 743, 304094)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 33, 122, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if f == 0 {
		goto m
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if g != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 531684, 731, 304094)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 33, 122, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = B
	goto b
a:
	return 0
n:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if j != 0 {
		c = j
		goto c
	}
	k = Fn1145(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+20))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4))) = k
	b = k
	goto b
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if q != 0 {
		c = q
		goto c
	}
	r = Fn1145(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = r
	b = r
	goto b
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	U = Fn4149(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 21 {
		goto o
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 531684, 760, 304094)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 33, 112, x, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
o:
	Z = *I(p.Add(a, v(u(l1))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	ab = Fn4321(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = ab
	goto b
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, d, b, D, e, E, f, F, G, H, J, l, K, L, N, n i
	var O, P, Q, o, R, q, S, r, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, s, al, t, am, g, h i
	var j, w, x, y, z, A, k, c i
	C = m.G0
	d = C - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	D = *I(p.Add(a, v(u(l0))+72))
	e = Fn3127(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(b))+20))
	if F != 1 {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = Fn4722(m, G, l3, l4, l1, l2, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = H
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	c = 0
	goto b
e:
	if t != l4 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	g = 0
	if l4 == g {
		k = g
		goto f
	}
	h = l3
	j = am
	w = l4
i:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if x != y {
		goto j
	}
	z = 1
	A = w + -1
	if A != 0 {
		h = h + z
		j = j + z
		w = A
		goto i
	}
	k = g
f:
	c = base.B2i32(k == 0)
	goto b
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	ak = *I(p.Add(a, v(u(b))+20))
	s = Fn4594(m, l2, l1, aj, e, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	t = s
	goto e
d:
	c = -1
	goto b
g:
	ah = Fn4689(m, b, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto k
	}
	goto d
h:
	l = Fn2821(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < l {
		goto l
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 527191, 283, 26421)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 4, 143, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
l:
	if l4 == l {
		goto m
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 527191, 287, 26421)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 4, 143, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
m:
	q = -1
	S = *I(p.Add(a, v(u(b))+20))
	switch S + -5 {
	case 0:
		goto n
	case 1:
	default:
		c = q
		goto b
	}
	W = Fn4689(m, b, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = q
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Z = Fn4594(m, l2, l1, Y, e, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		goto c
	}
	ab = *I(p.Add(a, v(u(b))+24))
	ac = *I(p.Add(a, v(u(b))+28))
	ad = *I(p.Add(a, v(u(b))+40))
	ae = *I(p.Add(a, v(u(b))+32))
	af = Fn4698(m, e, l3, ab, ac, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = base.B2i32(0 < af)
	goto b
n:
	r = 0
	T = Fn4691(m, l0, r, d+12, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		c = r
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = V
	goto e
j:
	k = x - y
	goto f
}
func Fn4743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, C, w, y, z, x, A, g, h, j, k, l, D, n, c i
	var d, e, o, q, r, s i
	f = l1 + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	C = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 1))) = b(C)
	w = t + 1
	if 57 <= u(w) {
		y = 0
		z = 63 - t
		if z == y {
		} else {
			base.MemoryFill(m, f+w, i(0), z)
		}
		Fn4741(m, l1, f, 1)
		a = m.M
		x = y
	} else {
		x = w
	}
	A = 56 - x
	if A == 0 {
	} else {
		base.MemoryFill(m, f+x, i(0), A)
	}
	g = *I(p.Add(a, v(u(l1))+24))
	h = 24
	j = 65280
	k = 8
	*I(p.Add(a, v(u(l1))+84)) = g<<(uint(h)%32) | g&j<<(uint(k)%32) | (i(u(g)>>(uint(k)%32))&j | i(u(g)>>(uint(h)%32)))
	l = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+88)) = l<<(uint(h)%32) | l&j<<(uint(k)%32) | (i(u(l)>>(uint(k)%32))&j | i(u(l)>>(uint(h)%32)))
	Fn4741(m, l1, f, 1)
	a = m.M
	*I(p.Add(a, v(u(l1))+92)) = 0
	Fn3737(m, f, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		return 0
	}
	n = *I(p.Add(a, u(l1)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = n<<(uint(c)%32) | n&d<<(uint(e)%32) | (i(u(n)>>(uint(e)%32))&d | i(u(n)>>(uint(c)%32)))
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o<<(uint(c)%32) | o&d<<(uint(e)%32) | (i(u(o)>>(uint(e)%32))&d | i(u(o)>>(uint(c)%32)))
	q = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q<<(uint(c)%32) | q&d<<(uint(e)%32) | (i(u(q)>>(uint(e)%32))&d | i(u(q)>>(uint(c)%32)))
	r = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = r<<(uint(c)%32) | r&d<<(uint(e)%32) | (i(u(r)>>(uint(e)%32))&d | i(u(r)>>(uint(c)%32)))
	s = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s<<(uint(c)%32) | s&d<<(uint(e)%32) | (i(u(s)>>(uint(e)%32))&d | i(u(s)>>(uint(c)%32)))
	return 1
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, x, j, k, e, y, l, g, z, A, B, c, n, C, h i
	var D, E, F, o, G, H, J, K, L, N, O, P, Q, R, q, f i
	var S, T, r, s, U, V, W, X, Y, Z, aa, ab, t, ac, ad, d i
	w = m.G0
	b = w - 48
	m.G0 = b
	if l1 != 0 {
		goto g
	}
	t = 1861209
h:
	ac = Fn1302(m, l2, t, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = base.B2i32(0 < ac)
b:
	m.G0 = b + 48
	return d
g:
	if l1 != 0 {
		goto i
	}
	j = -1
j:
	if j == 0 {
		t = 1861189
		goto h
	}
	k = l3 + 4
	e = 0
k:
	if l1 != 0 {
		goto l
	}
	l = -1
m:
	if e < l {
		goto n
	}
	d = 1
	goto b
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = x
	goto j
o:
	d = 0
	goto b
n:
	g = 0
	if l1 == g {
		c = g
		goto c
	}
	if e < 0 {
		c = g
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if z <= e {
		c = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+e<<2)), 0, 4)))
	c = B
c:
	n = Fn5334(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = Fn4149(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l3 == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	E = Fn1302(m, l2, 172469, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto d
	}
p:
	if h != 0 {
		goto q
	}
	o = 0
	G = Fn1106(m, l2, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 1 {
		d = o
		goto b
	}
	J = Fn1278(m, l2, 9326364)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 <= J {
		goto e
	}
	d = o
	goto b
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = y
	goto m
a:
	return 0
d:
	goto o
e:
	if c != 0 {
		goto r
	}
	q = 0
s:
	if q == 0 {
		goto t
	}
	f = 0
u:
	if c != 0 {
		goto v
	}
	r = 0
w:
	if r <= f {
		goto f
	}
	s = 0
	U = Fn5333(m, c, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn5578(m, l2, h, U, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 1 {
		d = s
		goto b
	}
	Y = Fn1278(m, l2, 9359890)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		d = s
		goto b
	}
	f = f + 1
	goto u
q:
	L = Fn4141(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = L
	O = Fn1302(m, l2, 9325166, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		goto d
	}
	goto e
f:
	e = e + 1
	goto k
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = k
	aa = Fn1302(m, l2, 1861173, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 1 {
		goto d
	}
	goto f
r:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	R = Fn4797(m, Q)
	a = m.M
	q = R
	goto s
v:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	T = Fn4797(m, S)
	a = m.M
	r = T
	goto w
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, w, h, b, x, y, z, A, B, j, c, C, D, E, k, F i
	var l, G, H, J, K, n, L, o, d, N, q, O, P, Q, R, r i
	var S, T, s, U, V, e, t, W, X, f i
	_ = W
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if g == 0 {
		goto i
	}
	w = *I(p.Add(a, u(l3)))
	if u(g) <= u(w) {
		f = 0
		goto c
	}
i:
	h = 0
	b = Fn3731(m, 12, 529867, 70)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		f = h
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	*I(p.Add(a, u(b))) = l1
	if l0 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn4149(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 746 {
		goto j
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if B != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = b
d:
	if l4 == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if o != 0 {
		q = o
		goto f
	}
	d = Fn4780(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l3))+16)) = d
	if d != 0 {
		q = d
		goto f
	}
	r = 99
k:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 529867, r, 427915)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 34, 524303, s, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if V != b {
		goto l
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
b:
	Fn5454(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = h
c:
	return f
a:
	return 0
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j != 0 {
		l = j
		goto g
	}
	c = Fn5449(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	if c != 0 {
		l = c
		goto g
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 529867, 85, 427915)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 34, 524299, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	G = Fn4792(m, l, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 529867, 89, 427915)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 34, 524303, n, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = Q + 1
	if l2 == 0 {
		goto m
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = R + 1
m:
	return b
f:
	O = Fn4792(m, q, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	r = 103
	goto k
l:
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 0 {
		goto h
	}
	W = Fn4787(m, e, t+-1)
	a = m.M
h:
	goto b
	goto b
}
func Fn6967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, e, j, A, f, B, c, g, C, D, k, E, F, G, H, J i
	var K, L, N, l, O, P, n, Q, o, q, R, S, h, T, r, s i
	var t, U, V, W, w, d, X, Y, Z, aa, x, ab, ac, y, b i
	z = m.G0
	e = z - 16
	m.G0 = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		goto f
	}
	f = 0
g:
	if l1 == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if B == 0 {
		goto c
	}
	c = 0
	g = l0 + 4
	C = Fn5722(m, g, l1, c, c, c, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = Fn3078(m, E, 1035486)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	H = *I(p.Add(a, u(g)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = Fn3078(m, J, 1041577)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 1
d:
	N = Fn3819(m, l1, 66308)
	a = m.M
	if N == 0 {
		goto e
	}
	l = l0 + 8
	O = Fn5717(m, l, l1, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n != 0 {
		goto i
	}
	q = 0
j:
	if q == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 528754, 581, 132402)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 183, h, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = h
b:
	m.G0 = e + 16
	return b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	f = A
	goto g
c:
	b = 1
	goto b
a:
	return 0
e:
	r = l0 + 20
	s = l0 + 24
	t = Fn3872(m, l1, 93195, r, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t != -1 {
		w = t
		goto k
	}
	V = Fn3872(m, l1, 30181, r, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = V
k:
	if w == 0 {
		b = c
		goto b
	}
	d = 0
	X = Fn3873(m, l1, 256168, l0+28, l0+32, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		b = d
		goto b
	}
	Z = Fn3872(m, l1, 84770, l0+36, l0+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = d
		goto b
	}
	x = Fn3819(m, l1, 294413)
	a = m.M
	if x == 0 {
		goto c
	}
	ab = Fn3847(m, x, e+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		b = d
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if y == 0 {
		b = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = y
	goto c
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	o = 1
	q = i(u(Q)>>(uint(o)%32)) & o
	goto j
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, c, k, w, x, y, z, A, B, C, f, D, E, l, F i
	var G, H, J, d, K, L, N, n, O, o, P, Q, R, q, r, S i
	var s, e, T, g, U, V, W, X, Y, Z, aa, ab, h, ac, b i
	_ = P
	j = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = Fn7313(m, l0, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = j
		goto b
	}
	if l1 == 0 {
		goto d
	}
	y = Fn7314(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = j
		goto b
	}
e:
	E = *I(p.Add(a, v(u(l0))+4))
	l = l0 + 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = Fn2614(m, E, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = 0
		goto b
	}
	J = *I(p.Add(a, u(l)))
	d = Fn2820(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < d {
		goto f
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 521300, 332, 86025)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 166, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = 0
b:
	m.G0 = c + 48
	return b
a:
	return 0
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if A != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 521300, 323, 86025)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 114, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = f
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if o != 0 {
		q = o
		goto g
	}
	base.MemoryCopy(m, c, i(9670208), i(40))
	P = Fn7313(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+28))
	q = R
g:
	r = d + q + 7
	S = base.I32_rem_u_s(r, d)
	s = r - S
	e = Fn3730(m, s, 521300, 351)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == 0 {
		b = 0
		goto b
	}
	g = 0
	U = *I(p.Add(a, v(u(l0))+28))
	V = Fn7315(m, e, g, 9670248, 6, l0+708, U, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		h = g
		goto c
	}
	X = Fn2615(m, k, e, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		h = g
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+24))
	aa = Fn2615(m, k, l0+36, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = base.B2i32(aa != 0)
c:
	Fn3734(m, e, 521300, 358)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn8072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, j, k, l, n, o, q, r, s, t, c, e, d, w i
	var f, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, V, W, X, Y, Z i
	_, _, _, _ = w, x, z, B
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, v(u(l1))+4)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = o
	*I(p.Add(a, v(u(l1))+8)) = k
	*I(p.Add(a, v(u(l1))+16)) = n
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = t
	*I(p.Add(a, v(u(l1))+12)) = q
	*I(p.Add(a, v(u(l1))+20)) = s
	c = b + 12
	e = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	if d == 17640232 {
		goto b
	}
	w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
b:
	f = l1 + 28
	x = Fn8424(m, e, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8424(m, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn8423(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = E
		*I(p.Add(a, v(u(l1))+40)) = D
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
		*I(p.Add(a, v(u(l0))+44)) = G
		*I(p.Add(a, v(u(l1))+44)) = F
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
		J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		*I(p.Add(a, v(u(l0))+52)) = J
		*I(p.Add(a, v(u(l1))+52)) = H
		K = *I(p.Add(a, v(u(l0))+32))
		L = *I(p.Add(a, v(u(l1))+32))
		*I(p.Add(a, v(u(l0))+32)) = L
		N = *I(p.Add(a, v(u(l0))+36))
		O = *I(p.Add(a, v(u(l1))+36))
		*I(p.Add(a, v(u(l0))+36)) = O
		P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		*I(p.Add(a, v(u(l0))+56)) = Q
		*I(p.Add(a, v(u(l1))+32)) = K
		*I(p.Add(a, v(u(l1))+36)) = N
		*I(p.Add(a, v(u(l1))+56)) = P
		R = *I(p.Add(a, v(u(l0))+48))
		S = *I(p.Add(a, v(u(l1))+48))
		*I(p.Add(a, v(u(l0))+48)) = S
		T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
		*I(p.Add(a, v(u(l0))+64)) = V
		*I(p.Add(a, v(u(l1))+48)) = R
		*I(p.Add(a, v(u(l1))+64)) = T
		W = *I(p.Add(a, v(u(l0))+60))
		X = *I(p.Add(a, v(u(l1))+60))
		*I(p.Add(a, v(u(l0))+60)) = X
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
		*I(p.Add(a, v(u(l0))+68)) = Z
		*I(p.Add(a, v(u(l1))+60)) = W
		*I(p.Add(a, v(u(l1))+68)) = Y
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn8209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, e, f, g, s, c, t, h, w, x, y, z, A, C, D i
	var E, F, k, l, G, n, o, d i
	var H, q j
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 == l1 {
		goto f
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
	return d & 65535
b:
	q = Fn9458(m, g, b+12, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto g
	}
	l = k
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if G == l1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = z
	Fn8949(m, 17640228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
c:
	s = m.G1
	c = s + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	w = base.AtomicLoad32_8u(m, h, i(17640228))
	if w&1 != 0 {
		goto b
	}
	x = Fn8947(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto j
a:
	return 0
k:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, u(c))) = t
	l = 0
	goto h
i:
	if 65535 < v(q) {
		goto l
	}
	if l != 68 {
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	d = 65535
	goto e
m:
	n = base.I32_wrap_i64(q)
	if e == 45 {
		goto n
	}
	o = n
o:
	d = o
	goto e
n:
	o = 0 - n
	goto o
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, e, f, g, s, c, t, h, w, x, y, z, A, C, D i
	var E, F, k, l, G, n, o, d i
	var H, q j
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 == l1 {
		goto f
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
	q = Fn9458(m, g, b+12, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto g
	}
	l = k
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if G == l1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = z
	Fn8949(m, 17640228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
c:
	s = m.G1
	c = s + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	w = base.AtomicLoad32_8u(m, h, i(17640228))
	if w&1 != 0 {
		goto b
	}
	x = Fn8947(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto j
a:
	return 0
k:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, u(c))) = t
	l = 0
	goto h
i:
	if 4294967295 < v(q) {
		goto l
	}
	if l != 68 {
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	d = -1
	goto e
m:
	n = base.I32_wrap_i64(q)
	if e == 45 {
		goto n
	}
	o = n
o:
	d = o
	goto e
n:
	o = 0 - n
	goto o
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, e, f, g, s, c, t, h, w, x, y, z, A, C, D i
	var E, F, k, l, G, n, o, d i
	var H, q j
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 == l1 {
		goto f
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
	q = Fn9458(m, g, b+12, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto g
	}
	l = k
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if G == l1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = z
	Fn8949(m, 17640228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto d
c:
	s = m.G1
	c = s + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	w = base.AtomicLoad32_8u(m, h, i(17640228))
	if w&1 != 0 {
		goto b
	}
	x = Fn8947(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto j
a:
	return 0
k:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, u(c))) = t
	l = 0
	goto h
i:
	if 4294967295 < v(q) {
		goto l
	}
	if l != 68 {
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	d = -1
	goto e
m:
	n = base.I32_wrap_i64(q)
	if e == 45 {
		goto n
	}
	o = n
o:
	d = o
	goto e
n:
	o = 0 - n
	goto o
}
func Fn8903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, T, U, V, W, X, Y, Z, s, g, t, w, x, h, k, aa i
	var ab, y, z, ac, ad, d, A, e, C, D, E, F, l, n, ae, af i
	var G, K, ag, L, f, N, O, P, Q, o, q, ah, ai, R, S, aj i
	var ak, al i
	var r j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if W&192 == 64 {
		goto c
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(g+1) <= u(t) {
		y = s
		z = g
		goto d
	}
	w = t << 1
	x = g + 993
	if u(x) < u(w) {
		goto e
	}
	h = x
f:
	*I(p.Add(a, v(u(l1))+8)) = h
	k = Fn9061(m, s, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l1))+4))
	y = k
	z = ab
d:
	ac = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 1))) = b(ac)
	ad = *I(p.Add(a, v(u(l1))+4))
	d = ad + 1
	*I(p.Add(a, v(u(l1))+4)) = d
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if v(r) < 4294967296 {
		f = d
		goto g
	}
	A = *I(p.Add(a, u(l1)))
	e = base.I32_wrap_i64(j(v(r) >> 32))
	C = d + e
	D = *I(p.Add(a, v(u(l1))+8))
	if u(C) <= u(D) {
		G = d
		K = A
		goto h
	}
	E = D << 1
	F = C + 992
	if u(F) < u(E) {
		goto i
	}
	l = F
j:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, A, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+4))
	G = af
	K = n
h:
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, K+G, base.I32_wrap_i64(r), e)
k:
	ag = *I(p.Add(a, v(u(l1))+4))
	L = ag + e
	*I(p.Add(a, v(u(l1))+4)) = L
	f = L
g:
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, v(u(l1))+8))
	if u(f+1) <= u(O) {
		R = N
		S = f
		goto l
	}
	P = O << 1
	Q = f + 993
	if u(Q) < u(P) {
		goto m
	}
	o = Q
n:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, N, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l1))+4))
	R = q
	S = ai
l:
	aj = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 1))) = b(aj)
	ak = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ak + 1
	return
a:
	return
b:
	Fn9185(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = w
	goto f
i:
	l = E
	goto j
m:
	o = P
	goto n
}
func Fn9228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var o u
	a := m.M
	var q, D, r, Y, Z, E, F, aa, g, ab, ac, s, G, ad, t, d i
	var e, w, h, b, x, y, z, A, H, J, K, L, N, C, j, ae i
	var O, P, Q, af, l, ag, ah, R, S, f, c, T, V, ai, n, aj i
	var ak, al, W, am, X i
	_, _ = ac, ak
	q = -1
f:
	D = 1
	r = q + D
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+q+D)), 0, 1))))
	if Y == 47 {
		q = r
		goto f
	}
	Fn9501(m, 17643148)
	a = m.M
	Z = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17643152, 4)))
	if E != 0 {
		goto g
	}
	F = 17643148
	aa = *I(p.Add(a, base.MemoryEA(m, 17643148, 0, 4)))
	if -1 < aa {
		goto b
	}
h:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, k[2]))
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(g), base.Ui32(g+2147483647)))
	if g != ab {
		goto h
	}
	if g == -2147483647 {
		goto b
	}
	ac = Fn9368(m, F, 1)
	a = m.M
b:
	al = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(al+28)), 0, 4))) = 44
	return -1
i:
	W = l0 + f
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if am != 0 {
		goto j
	}
	X = 1409169
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = X
	return c
g:
	s = l0 + r
	G = -1
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17643156, 4)))
	t = E
	d = Z
	e = G
l:
	w = ad + t<<3
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 4)))
	b = Fn9478(m, h)
	a = m.M
	if e == -1 {
		goto m
	}
	if u(b) <= u(d) {
		f = d
		c = e
		goto a
	}
m:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if b != 0 {
		goto n
	}
	if x != 47 {
		goto c
	}
n:
	y = 0
	if b == y {
		C = y
		goto d
	}
	z = s
	A = h
	H = b
o:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if J != K {
		goto p
	}
	L = 1
	N = H + -1
	if N != 0 {
		z = z + L
		A = A + L
		H = N
		goto o
	}
	C = y
d:
	if C != 0 {
		f = d
		c = e
		goto a
	}
	if b == 0 {
		goto q
	}
	j = b
r:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-1+j)), 0, 1))))
	if ae != 47 {
		P = j
		goto s
	}
	O = j + -1
	if O != 0 {
		j = O
		goto r
	}
	P = 0
s:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+P)), 0, 1))))
	if Q == 0 {
		goto t
	}
	if Q != 47 {
		f = d
		c = e
		goto a
	}
t:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4)))
	l = r + b + 1
u:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+G+l)), 0, 1))))
	if ag == 47 {
		l = l + 1
		goto u
	}
	R = l + -1
	S = af
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	f = R
	c = S
a:
	T = t + -1
	if T != 0 {
		t = T
		d = f
		e = c
		goto l
	}
	V = 17643148
	ai = *I(p.Add(a, base.MemoryEA(m, 17643148, 0, 4)))
	if -1 < ai {
		goto e
	}
w:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, k[2]))
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(n), base.Ui32(n+2147483647)))
	if n != aj {
		goto w
	}
	if n == -2147483647 {
		goto e
	}
	ak = Fn9368(m, V, 1)
	a = m.M
e:
	if c != -1 {
		goto i
	}
	goto b
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4)))
	R = 0
	S = ah
	goto v
p:
	C = J - K
	goto d
q:
	if x == 0 {
		goto c
	}
	if x != 47 {
		f = d
		c = e
		goto a
	}
	goto c
j:
	X = W
	goto k
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var at, b, o, q, y, ab, g, G, h, j, H, J, ac, K, f, L i
	var z, N, A, O, r, k, s, t, l, P, ad, Q, ae, C, n, w i
	var D, d, R, x, T, U, V, au, af, ag, ah, W, X, ai, aj, ak i
	var E, al, am, Y, F, an, ao, av, Z, ap, c, aq, aw, ar, aa, as i
	var e, ax i
	at = m.G0
	b = at - 1040
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	if l0 != 0 {
		goto i
	}
	q = 256
j:
	if l0 != 0 {
		goto k
	}
	y = b + 16
l:
	ab = 0
	if o != 0 {
		goto m
	}
	r = l2
	k = o
	s = q
	t = y
	l = ab
c:
	if k == 0 {
		e = l
		goto a
	}
	P = r
	ad = k
	Q = s
	ae = t
	C = l
n:
	if Q == 0 {
		e = C
		goto a
	}
	if P == 0 {
		e = C
		goto a
	}
	n = P
	w = ad
	D = C
	d = ae
	R = Q + -1
o:
	if l4 != 0 {
		goto p
	}
	x = 17643896
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != 0 {
		goto r
	}
	if T != 0 {
		goto d
	}
	c = 0
b:
	aq = 2
	if u(aq) < u(c+aq) {
		goto s
	}
	switch c + 1 {
	case 0:
		e = c
		goto a
	case 1:
		goto t
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	e = D
a:
	if l0 == 0 {
		goto u
	}
	ax = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = ax
u:
	m.G0 = b + 1040
	return e
i:
	q = l3
	goto j
k:
	y = l0
	goto l
m:
	if q == 0 {
		r = l2
		k = o
		s = q
		t = y
		l = ab
		goto c
	}
	g = l2
	G = o
	h = q
	j = y
	H = 0
v:
	J = i(u(g) >> 2)
	if 131 < u(g) {
		goto f
	}
	if u(h) <= u(J) {
		goto f
	}
	P = g
	ad = G
	Q = h
	ae = j
	C = H
	goto n
w:
	r = A
	k = f
	s = z
	t = N
	l = O
	goto c
f:
	if u(J) < u(h) {
		goto x
	}
	ac = h
y:
	K = Fn9297(m, j, b+12, ac, l4)
	a = m.M
	f = *I(p.Add(a, v(u(b))+12))
	if K != -1 {
		goto z
	}
	r = g
	k = f
	s = 0
	t = j
	l = -1
	goto c
x:
	ac = J
	goto y
z:
	if j == b+16 {
		goto A
	}
	L = K
B:
	z = h - L
	N = j + L<<2
	if f != 0 {
		goto C
	}
	A = 0
D:
	O = K + H
	if f == 0 {
		r = A
		k = f
		s = z
		t = N
		l = O
		goto c
	}
	if z != 0 {
		g = A
		G = f
		h = z
		j = N
		H = O
		goto v
	}
	goto w
A:
	L = 0
	goto B
C:
	A = g + G - f
	goto D
g:
	e = aa
	goto a
s:
	aw = *I(p.Add(a, v(u(b))+12))
	ar = aw + c
	*I(p.Add(a, v(u(b))+12)) = ar
	aa = D + 1
	if R != 0 {
		goto E
	}
	e = aa
	goto a
p:
	x = l4
	goto q
h:
	*I(p.Add(a, u(x))) = ap
	c = -2
	goto b
e:
	c = Z
	goto b
d:
	*I(p.Add(a, u(x))) = 0
	av = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(av+28)), 0, 4))) = 25
	Z = -1
	goto e
r:
	if n == 0 {
		Z = -2
		goto e
	}
	if T == 0 {
		goto F
	}
	W = w
	X = T
	ai = n
G:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	ak = i(u(aj) >> 3)
	if 7 < u(ak+-16|(X>>26+ak)) {
		goto d
	}
	E = ai + -1
	al = X
	am = aj
	Y = W + 1
H:
	F = am&255 + -128 | al<<6
	if F < 0 {
		goto I
	}
	an = 0
	*I(p.Add(a, u(x))) = an
	if d == an {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
J:
	c = n - E
	goto b
F:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	V = base.I32_extend8_s(U)
	if V < 0 {
		goto K
	}
	if d == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = U
L:
	c = base.B2i32(V != 0)
	goto b
K:
	au = *I(p.Add(a, base.MemoryEA(m, 0, 17643464, 4)))
	if au != 0 {
		goto M
	}
	if d == 0 {
		Z = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = V & 57343
	c = 1
	goto b
M:
	af = U + -194
	if 50 < u(af) {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 9719984, 4)))
	ah = n + -1
	if ah == 0 {
		ap = ag
		goto h
	}
	W = w + 1
	X = ag
	ai = ah
	goto G
I:
	if E == 0 {
		ap = F
		goto h
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if ao < -64 {
		E = E + -1
		al = F
		am = ao
		Y = Y + 1
		goto H
	}
	goto d
t:
	*I(p.Add(a, v(u(b))+12)) = 0
	e = D
	goto a
E:
	as = n - c
	if as != 0 {
		n = as
		w = ar
		D = aa
		d = d + 4
		R = R + -1
		goto o
	}
	goto g
	goto g
}
func Fn9633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, b, G, K, e, w, L, f, x, N, g, h, O, l, y i
	var d, z, n, A, o, P, q, r, Q, s, t, C, D, E, R, S i
	var T, U, V, W, X, Y, Z, aa, ab i
	var ac j
	_, _, _ = U, X, Z
	F = m.G0
	c = F - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	w = Fn64572(m, K, 65536, e, e)
	a = m.M
	if w == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 1
d:
	L = *I(p.Add(a, u(b)))
	f = 0
	x = Fn64572(m, L, 2, f, f)
	a = m.M
	if x == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 10129
e:
	N = *I(p.Add(a, u(b)))
	g = 0
	h = Fn64572(m, N, 512, g, g)
	a = m.M
	if h == g {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 6
	*I(p.Add(a, u(h))) = 224781
f:
	O = *I(p.Add(a, u(b)))
	l = 0
	y = Fn64572(m, O, 128, l, l)
	a = m.M
	if y == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 2977
g:
	d = 26
h:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 1))))
	if z == 47 {
		goto b
	}
	if z == 92 {
		goto b
	}
	n = -1
	A = d + n
	if A != n {
		d = A
		goto h
	}
	o = n
i:
	P = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, P, 64, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 25 - o
	*I(p.Add(a, u(r))) = o + 517038
j:
	Q = *I(p.Add(a, u(b)))
	s = 0
	t = Fn64572(m, Q, 256, s, s)
	a = m.M
	if t == s {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 10
	*I(p.Add(a, u(t))) = 228142
k:
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if C != 0 {
		E = C
		goto l
	}
	D = 17643464
	*I(p.Add(a, k[4])) = D
	E = D
l:
	R = i(*H(p.Add(a, base.MemoryEA(m, 104, 9714976, 2))))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	T = Fn9264(m, R+9713392, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = T
	U = Fn9627(m, b, 10129, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto m
	}
	Z = Fn9629(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9634(m, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.MemoryFill(m, l0, i(0), i(68))
	m.G0 = c + 32
	return
a:
	return
b:
	o = d
	goto i
m:
	W = i(m.ExcTag)
	ac = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn12148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, c, C, D, f, E, F, G, H, K, L, N, O, P, Q i
	var R, g, S, h, T, V, k, W, X, Y, Z, l, aa, n, o, ab i
	var d, q, r, ac, e, ad, ae, s i
	var af, t, w, x, y j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	A = *I(p.Add(a, v(u(l0))+116))
	c = Fn12049(m, z, A, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 84, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch G {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
	case 4:
		goto e
	}
b:
	return c
a:
	return 0
e:
	S = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 208, 4)))
	k = m.T0[V].(func(*base.Module, i) i)(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 246
	*B(p.Add(a, v(u(l0))+98)) = b(X)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 4
	Y = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 104, 1))))
	aa = 0
	*B(p.Add(a, v(u(l0))+104)) = b(aa)
	if l != 0 {
		goto f
	}
	n = k
g:
	o = n & 255
	ab = i(*B(p.Add(a, v(u(l0))+107)))
	d = 1
	q = o + base.B2i32(o != 0)&(ab^d)
	if u(d) < u(q) {
		goto h
	}
	r = d
i:
	ac = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	w = base.I64_extend_i32_u(ac)
	x = base.I64_extend_i32_u(r) * w
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto j
	}
	e = base.I32_wrap_i64(x)
k:
	*I(p.Add(a, v(u(l0))+80)) = e
	if 19 < u(e) {
		goto b
	}
	ad = 0
	*B(p.Add(a, v(u(l0))+104)) = b(ad)
	ae = 8
	*B(p.Add(a, v(u(l0))+98)) = b(ae)
	*I(p.Add(a, v(u(l0))+160)) = 2
	y = w * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto l
	}
	s = base.I32_wrap_i64(y)
m:
	*I(p.Add(a, v(u(l0))+80)) = s
	goto b
d:
	N = 0
	*B(p.Add(a, v(u(l0))+104)) = b(N)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	O = 8
	*B(p.Add(a, v(u(l0))+98)) = b(O)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 2
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(R)
	af = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = af * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto n
	}
	g = base.I32_wrap_i64(t)
o:
	*I(p.Add(a, v(u(l0))+80)) = g
	return c
c:
	K = 31
	*B(p.Add(a, v(u(l0))+104)) = b(K)
	L = 5
	*B(p.Add(a, v(u(l0))+98)) = b(L)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 1
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	return c
n:
	g = -1
	goto o
f:
	n = k - l + 1
	goto g
h:
	r = q
	goto i
j:
	e = -1
	goto k
l:
	s = -1
	goto m
}
func Fn13066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, t, c, k, w, x, g, y, z, A, C, D, E, h, F, G i
	var H, l, n, K, o, L, N, O, e, P, Q, R, S, T, q, U i
	var f, V, W, X, r, Y i
	var s, Z, aa, ab, ac j
	_ = D
	d = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(d)
	*I(p.Add(a, v(u(c))+44)) = d
	k = 15060140
	*I(p.Add(a, v(u(c))+40)) = k
	s = 0
	*J(p.Add(a, v(u(c))+32)) = s
	*B(p.Add(a, v(u(c))+28)) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = k
	*J(p.Add(a, v(u(c))+12)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	g = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	D = Fn28755(m, c+12, z, A, C, l2, c+52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if F != 0 {
		f = h
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, v(u(c))+16))
	n = Fn52155(m, G, H, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		f = h
		goto b
	}
	o = Fn9798(m, 136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o == 0 {
		f = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	O = *I(p.Add(a, v(u(c))+20))
	Z = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = Z
	aa = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(c))) = aa
	e = Fn12941(m, o, c, n, l, O, N, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9940452
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 8))) = ac
	*I(p.Add(a, v(u(e))+36)) = 0
	f = e
b:
	V = i(*B(p.Add(a, v(u(c))+28)))
	if V != 1 {
		goto c
	}
	W = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, W)
	a = m.M
c:
	X = i(*B(p.Add(a, v(u(c))+48)))
	if X != 1 {
		goto d
	}
	r = 0
	*I(p.Add(a, v(u(c))+44)) = r
	*B(p.Add(a, v(u(c))+48)) = b(r)
	Y = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, Y)
	a = m.M
d:
	m.G0 = c + 64
	return f
a:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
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
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if T != 1 {
		goto f
	}
	q = 0
	*I(p.Add(a, v(u(c))+44)) = q
	*B(p.Add(a, v(u(c))+48)) = b(q)
	U = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, U)
	a = m.M
f:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	return 0
}
func Fn15430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, n, o, q, d, r, s, t, w, g, x, y, z, A i
	var B, h, C, D, E, F, G, c, H, K, k, L, N, O, P, Q i
	var R, S, e, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag j
	_, _, _, _ = E, O, W, ab
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 0 {
		goto e
	}
	c = 0
b:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = af
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = H
	K = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+16)) = K
	k = *I(p.Add(a, v(u(l0))+4))
	if k == 0 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		e = c
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = c
	if c == 0 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	m.T0[R].(func(*base.Module, i))(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		e = c
		goto a
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
g:
	m.G0 = b + 16
	return
a:
	T = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto i
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
c:
	return
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, b+12, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		e = 0
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d == 0 {
		c = d
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	m.T0[s].(func(*base.Module, i))(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	h = *I(p.Add(a, v(u(b))+12))
	if h == 0 {
		c = d
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	c = d
	goto b
k:
	w = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto m
	}
	if z == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = 0
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	e = d
	goto a
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		e = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		e = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, N, b, O, P, o, Q, R, S, g, T, V, s, t, W, X i
	var Y, Z, aa, w, ab, x, ac, ad, ae, af, q, ag, ah, ai, d, e i
	var aj, h, ak, l, al, am, an, ao, ap, aq, ar, as, at, au, y, z i
	var n, c i
	var av, aw, A, r, ax, ay, C, az, D, E, F, G, aA, H, K, L j
	_, _ = ad, af
	f = 0
	N = m.G0
	b = N - 192
	m.G0 = b
	if l1 == f {
		c = f
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 1))))
	if O != 0 {
		c = f
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if P == -1 {
		c = f
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+68))
	if o == 441699 {
		goto d
	}
	if o == 441722 {
		goto d
	}
	if o != 441596 {
		c = f
		goto a
	}
d:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 1))))
	if Q != 0 {
		goto e
	}
	R = *I(p.Add(a, v(u(l1))+120))
	if R == 0 {
		c = f
		goto a
	}
e:
	S = m.G0
	g = S - 16
	m.G0 = g
f:
	T = Fn9091(m, g, 0)
	a = m.M
	if T != 0 {
		goto f
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	aw = *J(p.Add(a, u(g)))
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4568, 8))) = A
	r = av + aw*1000000
	*J(p.Add(a, v(u(l0))+v(k[5]))) = r
	ax = *J(p.Add(a, v(u(l0))+v(k[6])))
	ay = *J(p.Add(a, v(u(l0))+v(k[7])))
	if ax|ay == A {
		goto g
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[6]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[8]))), 0, 8))) = C
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[7]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[9]))), 0, 8))) = az
	G = C
h:
	V = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(V+544)), 0, 4)))
	if s == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 2192, 8))) = G
i:
	m.G0 = g + 16
	t = *I(p.Add(a, v(u(l0))+1764))
	aA = *J(p.Add(a, v(u(l0))+v(k[8])))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i, i, j))(m, t, b+96, aA)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.MemoryCopy(m, b+56, l1+80, i(40))
	Z = i(*B(p.Add(a, v(u(l1))+124)))
	if Z != 0 {
		goto j
	}
	aa = *I(p.Add(a, v(u(l1))+120))
	q = aa
k:
	if q != 0 {
		goto l
	}
	c = 0
a:
	m.G0 = b + 192
	return c
g:
	D = 1000000
	E = base.I64_div_u_s(r, D)
	F = base.I64_extend32_s(E)
	*J(p.Add(a, v(u(l0))+v(k[8]))) = F
	*J(p.Add(a, v(u(l0))+v(k[9]))) = r - E*D
	G = F
	goto h
b:
	return 0
j:
	w = 17706096
	ab = i(*B(p.Add(a, base.MemoryEA(m, 17706096, 0, 1))))
	if ab&15 != 0 {
		goto m
	}
	x = 0
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if ac == x {
		goto n
	}
m:
	ad = Fn9547(m, w, 0)
	a = m.M
n:
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17706124, 4)))
	af = Fn9550(m, 17706096)
	a = m.M
	q = ae
	goto k
l:
	base.MemoryFill(m, b+148, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = q
	*J(p.Add(a, v(u(b))+136)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = 0
	base.MemoryCopy(m, b+8, b+136, i(48))
	ag = Fn65708(m, b+56, 4, b+8, b+188)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn27277(m, l0, b+188)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ag != 0 {
		c = 0
		goto a
	}
	d = b + 56
	e = b + 96
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 100
	ak = *I(p.Add(a, u(d)))
	l = 10000
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = 1000000
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	an = *I(p.Add(a, v(u(d))+12))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	K = base.I64_extend_i32_u(aj*h+ak*l+al)*H + base.I64_extend_i32_u(am*h+an*l+ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	at = *I(p.Add(a, v(u(e))+12))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	L = base.I64_extend_i32_u(ap*h+aq*l+ar)*H + base.I64_extend_i32_u(as*h+at*l+au)
	if v(K) < v(L) {
		n = -1
		goto c
	}
	if v(L) < v(K) {
		n = 1
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(y) < u(z) {
		n = -1
		goto c
	}
	n = base.B2i32(u(z) < u(y))
c:
	c = i(u(n) >> 31)
	goto a
}
func Fn16284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, e, d, F, k, l, c, n, G, f, x, y, H, g, z, o i
	var J, s, h, K, t, L, q, N, j, A, O, r, P, w, C, Q i
	var D, R, T, U, V i
	E = m.G0
	e = E - 16
	m.G0 = e
	d = Fn16285(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = *I(p.Add(a, u(d)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = base.I32_popcnt(c)
	if 1 < u(n) {
		goto j
	}
	f = (c + -1) & k
a:
	x = *I(p.Add(a, u(l0)))
	y = x + f<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	g = H
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != d {
		g = z
		goto k
	}
	if g == l0+8 {
		goto l
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(n) {
		goto m
	}
	s = o & (c + -1)
b:
	if s == f {
		q = l
		goto n
	}
l:
	if l == 0 {
		goto o
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if 1 < u(n) {
		goto p
	}
	t = h & (c + -1)
c:
	if t == f {
		j = h
		A = l
		goto d
	}
o:
	*I(p.Add(a, u(y))) = 0
	L = *I(p.Add(a, u(d)))
	q = L
n:
	if q != 0 {
		goto q
	}
	w = 0
e:
	*I(p.Add(a, u(g))) = w
	C = 0
	*I(p.Add(a, u(d))) = C
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = Q + -1
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(D)
	*I(p.Add(a, v(u(e))+8)) = l0
	*I(p.Add(a, v(u(e))+4)) = C
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 4, 1))))
	if R != D {
		goto f
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < T {
		goto f
	}
	U = *I(p.Add(a, v(u(d))+8))
	V = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, U, V&2147483647)
	a = m.M
f:
	Fn9018(m, d, 84)
	a = m.M
i:
	m.G0 = e + 16
	return
h:
	return
j:
	if u(k) < u(c) {
		f = k
		goto a
	}
	G = base.I32_rem_u_s(k, c)
	f = G
	goto a
d:
	if 1 < u(n) {
		goto r
	}
	r = j & (c + -1)
g:
	if r == f {
		w = A
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+r<<2)), 0, 4))) = g
	P = *I(p.Add(a, u(d)))
	w = P
	goto e
m:
	if u(o) < u(c) {
		s = o
		goto b
	}
	J = base.I32_rem_u_s(o, c)
	s = J
	goto b
p:
	if u(h) < u(c) {
		t = h
		goto c
	}
	K = base.I32_rem_u_s(h, c)
	t = K
	goto c
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	j = N
	A = q
	goto d
r:
	if u(j) < u(c) {
		r = j
		goto g
	}
	O = base.I32_rem_u_s(j, c)
	r = O
	goto g
}
func Fn18068(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, C, D, l, E, F, G, H, n, K, o, L, N, g, O i
	var P, q, Q, c, R, h, S, T, U, V, W, k, X, Y, Z, aa i
	var r, ab, d, ac, e, ad, ae, af, f, s i
	var ag, t, w, ah, ai, x, y, aj j
	_, _ = U, Z
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if z != 1 {
		s = 0
		goto f
	}
	A = Fn18080(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if D&1 == 0 {
		goto h
	}
g:
	l = *I(p.Add(a, v(u(l0))+40))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+-96)), 0, 4)))
	F = Fn18121(m, E, l+-104)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if H&1 != 0 {
		goto b
	}
h:
	n = 0
	K = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < K-o {
		g = o
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+64))
	g = N
i:
	*I(p.Add(a, v(u(l0))+64)) = g + 1
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = P + -1
	f = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(f)
	s = f
f:
	return s
b:
	q = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	if q == Q {
		goto j
	}
	c = q
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if R == 0 {
		goto d
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if ag == 0 {
		goto d
	}
	h = 0
	t = 0
l:
	S = *I(p.Add(a, v(u(c))+36))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+h)), 0, 4)))
	U = Fn18068(m, T+-4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = t + 1
	ah = *J(p.Add(a, v(u(c))+40))
	if v(w) < v(ah) {
		h = h + 4
		t = w
		goto l
	}
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if W == 0 {
		goto e
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ai == 0 {
		goto e
	}
	k = 0
	x = 0
m:
	X = *I(p.Add(a, v(u(c))+48))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+k)), 0, 4)))
	Z = Fn18068(m, Y+-4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = x + 1
	aj = *J(p.Add(a, v(u(c))+56))
	if v(y) < v(aj) {
		k = k + 4
		x = y
		goto m
	}
e:
	r = c + 104
	ab = *I(p.Add(a, v(u(l0))+40))
	if r != ab {
		c = r
		goto k
	}
j:
	d = *I(p.Add(a, v(u(l0))+76))
	if d != 0 {
		goto n
	}
	f = 1
	goto c
a:
	return 0
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = ac + 1
	*I(p.Add(a, u(d))) = e
	ad = base.B2i32(u(e) < 101)
	if u(e) < 101 {
		goto o
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[ae].(func(*base.Module, i))(m, d+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(base.B2i32(100 < u(e)))
	f = ad
	goto c
}
func Fn18075(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, C, D, l, E, F, G, H, n, K, o, L, N, g, O i
	var P, q, Q, c, R, h, S, T, U, V, W, k, X, Y, Z, aa i
	var r, ab, d, ac, e, ad, ae, af, f, s i
	var ag, t, w, ah, ai, x, y, aj j
	_, _ = U, Z
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if z != 1 {
		s = 0
		goto f
	}
	A = Fn18080(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if D&1 == 0 {
		goto h
	}
g:
	l = *I(p.Add(a, v(u(l0))+40))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+-96)), 0, 4)))
	F = Fn18124(m, E, l+-104)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if H&1 != 0 {
		goto b
	}
h:
	n = 0
	K = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < K-o {
		g = o
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+64))
	g = N
i:
	*I(p.Add(a, v(u(l0))+64)) = g + 1
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = P + -1
	f = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(f)
	s = f
f:
	return s
b:
	q = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	if q == Q {
		goto j
	}
	c = q
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if R == 0 {
		goto d
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if ag == 0 {
		goto d
	}
	h = 0
	t = 0
l:
	S = *I(p.Add(a, v(u(c))+36))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+h)), 0, 4)))
	U = Fn18075(m, T+-4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = t + 1
	ah = *J(p.Add(a, v(u(c))+40))
	if v(w) < v(ah) {
		h = h + 4
		t = w
		goto l
	}
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if W == 0 {
		goto e
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ai == 0 {
		goto e
	}
	k = 0
	x = 0
m:
	X = *I(p.Add(a, v(u(c))+48))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+k)), 0, 4)))
	Z = Fn18075(m, Y+-4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = x + 1
	aj = *J(p.Add(a, v(u(c))+56))
	if v(y) < v(aj) {
		k = k + 4
		x = y
		goto m
	}
e:
	r = c + 104
	ab = *I(p.Add(a, v(u(l0))+40))
	if r != ab {
		c = r
		goto k
	}
j:
	d = *I(p.Add(a, v(u(l0))+76))
	if d != 0 {
		goto n
	}
	f = 1
	goto c
a:
	return 0
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = ac + 1
	*I(p.Add(a, u(d))) = e
	ad = base.B2i32(u(e) < 101)
	if u(e) < 101 {
		goto o
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[ae].(func(*base.Module, i))(m, d+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(base.B2i32(100 < u(e)))
	f = ad
	goto c
}
func Fn18079(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var z, A, C, D, h, E, F, G, H, k, K, l, L, N, e, O i
	var P, n, Q, c, o, R, S, T, f, U, V, W, X, Y, g, Z i
	var aa, ab, ac, q, ad, ae, af, r, ag, d, s i
	var ah, t, w, ai, aj, x, y, ak j
	_, _, _ = R, W, ab
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if z != 1 {
		s = 0
		goto f
	}
	A = Fn18080(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if D&1 == 0 {
		goto h
	}
g:
	h = *I(p.Add(a, v(u(l0))+40))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h+-96)), 0, 4)))
	F = Fn18094(m, E, h+-104, l1, l2, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if H&1 != 0 {
		goto b
	}
h:
	k = 0
	K = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, v(u(l0))+64))
	if k < K-l {
		e = l
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+64))
	e = N
i:
	*I(p.Add(a, v(u(l0))+64)) = e + 1
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = P + -1
	d = k
c:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	s = d
f:
	return s
b:
	n = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	if n == Q {
		goto j
	}
	c = n
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if o == 0 {
		goto l
	}
	R = Fn18091(m, o, 5, l1, base.I32_wrap_i64(l2))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if T == 0 {
		goto d
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if ah == 0 {
		goto d
	}
	f = 0
	t = 0
m:
	U = *I(p.Add(a, v(u(c))+36))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+f)), 0, 4)))
	W = Fn18079(m, V+-4, l1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = t + 1
	ai = *J(p.Add(a, v(u(c))+40))
	if v(w) < v(ai) {
		f = f + 4
		t = w
		goto m
	}
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if Y == 0 {
		goto e
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if aj == 0 {
		goto e
	}
	g = 0
	x = 0
n:
	Z = *I(p.Add(a, v(u(c))+48))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+g)), 0, 4)))
	ab = Fn18079(m, aa+-4, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = x + 1
	ak = *J(p.Add(a, v(u(c))+56))
	if v(y) < v(ak) {
		g = g + 4
		x = y
		goto n
	}
e:
	q = c + 104
	ad = *I(p.Add(a, v(u(l0))+40))
	if q != ad {
		c = q
		goto k
	}
j:
	ae = Fn18083(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto o
	}
	r = 0
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if ag&1 == r {
		d = r
		goto c
	}
o:
	d = 1
	goto c
a:
	return 0
}
func Fn18104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, c, Z, d, t, aa, w, e, f, x, ab, y, z, A, g, q i
	var C, D, ac, E, r, F, h, k, G, H, ad, s, K, L, N, l i
	var ae, af, ag, O, P, Q, R, ah, S, n, o, T, ai, U, V, W i
	var X, aj i
	var ak, al, am, an j
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	Z = base.I32_div_s(Y-c, i(12))
	if u(Z) < u(l3) {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	t = d - c
	aa = base.I32_div_s(t, i(12))
	if u(l3) <= u(aa) {
		goto c
	}
	w = l1 + t
	if d == c {
		goto d
	}
	e = c
	f = l1
e:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ak
	x = 8
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 1))) = b(ab)
	y = 12
	z = f + y
	if z != w {
		e = e + y
		f = z
		goto e
	}
d:
	if w == l2 {
		F = d
		goto f
	}
	A = l1 - c
	g = d
	q = d
g:
	C = A + q
	al = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = al
	D = 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+D)), 0, 4))) = ac
	E = 12
	r = q + E
	if A+r != l2 {
		g = g + E
		q = r
		goto g
	}
	F = r
f:
	*I(p.Add(a, v(u(l0))+4)) = F
	return
b:
	l = *I(p.Add(a, u(l0)))
	if l == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = l
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, l, ae-l)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
h:
	if 357913942 <= u(l3) {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, u(l0)))
	O = base.I32_div_s(af-ag, i(12))
	P = O << 1
	if u(l3) < u(P) {
		goto j
	}
	Q = l3
k:
	if u(O) < 178956970 {
		goto l
	}
	R = 357913941
m:
	Fn17805(m, l0, R)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+4))
	if l1 == l2 {
		X = S
		goto n
	}
	n = l1
	o = S
o:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = an
	T = 8
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n+T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+T)), 0, 4))) = ai
	U = 12
	V = o + U
	W = n + U
	if W != l2 {
		n = W
		o = V
		goto o
	}
	X = V
n:
	*I(p.Add(a, v(u(l0))+4)) = X
	return
c:
	if l1 == l2 {
		N = c
		goto p
	}
	h = l1
	k = c
	G = c
q:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = am
	H = 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+H)), 0, 1))) = b(ad)
	s = 12
	K = G + s
	L = h + s
	if L != l2 {
		h = L
		k = k + s
		G = K
		goto q
	}
	N = K
p:
	*I(p.Add(a, v(u(l0))+4)) = N
	return
i:
	Fn17806(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = P
	goto k
l:
	R = Q
	goto m
a:
	return
}
func Fn19308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 float32, l8 int32, l9 int64, l10 int32, l11 int32) int32 {
	a := m.M
	var e, z, l, A, c, C, D, E, F, n, o, q, G, g, r, h i
	var s, H, K, L, N, k, t, O, P, Q, R, d i
	var w, S j
	var x, y f
	_, _, _ = C, L, Q
	e = 0
	z = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l4
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, u(l0))) = 10117232
	*I(p.Add(a, v(u(l0))+4)) = l1
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = w
	*J(p.Add(a, v(u(l0))+32)) = 70368744194048
	l = 18399584
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = e
	*J(p.Add(a, v(u(l0))+64)) = w
	*I(p.Add(a, v(u(l0))+52)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 1))) = b(e)
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901664, 4)))
	*I(p.Add(a, v(u(l0))+56)) = A
	c = l0 + 20
	*I(p.Add(a, v(u(l0))+60)) = c
	C = Fn20682(m, l0+80, l3, l8, l9, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))) = l11
	*I(p.Add(a, v(u(l0))+476)) = l10
	*I(p.Add(a, v(u(l0))+472)) = l6
	*I(p.Add(a, v(u(l0))+468)) = l5
	d = 0
	*B(p.Add(a, v(u(l0))+464)) = b(d)
	*I(p.Add(a, v(u(l0))+460)) = d
	*B(p.Add(a, v(u(l0))+452)) = b(d)
	*B(p.Add(a, v(u(l0))+448)) = b(d)
	*I(p.Add(a, v(u(l0))+444)) = d
	*I(p.Add(a, v(u(l0))+440)) = 15060140
	*J(p.Add(a, v(u(l0))+432)) = 0
	x = f(1)
	if base.F32_lt(l7, x) != 0 {
		goto c
	}
	y = l7
d:
	*I(p.Add(a, v(u(l0))+456)) = base.I32_trunc_sat_f32_s(base.F32_nearest(base.F32_mul(y, base.F32_convert_i32_u(l6))))
	return l0
b:
	E = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if F == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == 0 {
		goto f
	}
	o = 0
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = o
	q = 18399584
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = q
	G = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = G
	g = n
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if r != 0 {
		g = r
		goto g
	}
f:
	h = *I(p.Add(a, v(u(l0))+16))
	s = 0
	*I(p.Add(a, v(u(l0))+16)) = s
	if h == s {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	k = *I(p.Add(a, v(u(l0))+12))
	t = 0
	*I(p.Add(a, v(u(l0))+12)) = t
	if k == t {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
a:
	return 0
c:
	y = x
	goto d
}
func Fn20747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, e, f, c, q, d, r, s, g, h, t, w, x i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, k, U, V i
	var W, X, Y, Z, aa j
	_ = C
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	Fn25533(m, W, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+20))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if e < 0 {
		goto d
	}
	f = e
e:
	if f == 0 {
		k = e
		goto f
	}
	c = Fn9646(m, b+4, 125016)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	h = d + 8
	t = i(*S(p.Add(a, v(u(b))+27)))
	if t < g {
		goto h
	}
	X = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = X
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = w
b:
	C = Fn28845(m, l1, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
i:
	T = i(*B(p.Add(a, v(u(b))+27)))
	k = T
f:
	if -1 < base.I32_extend8_s(k) {
		goto j
	}
	U = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, U, V&2147483647)
	a = m.M
j:
	m.G0 = b + 32
	return
a:
	K = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < L {
		goto k
	}
	N = *I(p.Add(a, v(u(b))+16))
	O = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, N, O&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return
d:
	f = o
	goto e
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto l
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
h:
	x = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, h, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
	A = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
}
func Fn20848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, N, O, e, q, P, Q, c, R, r, S, s, t, T, f i
	var w, U, V, W, X, Y, Z, x, aa, g, h, y, ab, ac, k, l i
	var z, ad, n, ae, A, C, D, E, F, af, G, ag, o i
	var H, K, ah j
	_ = Y
	L = m.G0
	d = L - 80
	m.G0 = d
	N = Fn20849(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		o = 1
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	e = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1024, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 76, 4)))
	c = Fn20689(m, d+4, q, Q, e, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = K
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = r
	*I(p.Add(a, v(u(c))+48)) = l0 + 32
	S = base.B2i32(H == 2048) | base.B2i32(H == 16384)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(S)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == r {
		goto c
	}
	T = *I(p.Add(a, v(u(s))+4))
	f = T
	w = t << 2
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	V = Fn20850(m, U, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	if V != 0 {
		goto d
	}
	x = w + -4
	if x == 0 {
		goto c
	}
	f = f + 4
	w = x
	goto f
b:
	m.G0 = d + 80
	return o
a:
	return 0
e:
	h = *I(p.Add(a, v(u(c))+20))
	y = *I(p.Add(a, v(u(c))+24))
	if h == y {
		goto h
	}
	ab = *I(p.Add(a, v(u(c))+16))
	ac = *I(p.Add(a, v(u(c))+36))
	k = h
	l = h * 40
i:
	z = base.I32_div_u_s(k, i(25))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<2+z<<2)), 0, 4)))
	n = ad + (l - z*1000)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4)))
	A = 1
	C = i(u(ae) >> (uint(A) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = C
	D = k + A
	if y != D {
		k = D
		l = l + 40
		goto i
	}
h:
	E = *I(p.Add(a, u(c)))
	F = 0
	*I(p.Add(a, u(c))) = F
	af = *I(p.Add(a, v(u(c))+28))
	G = i(u(af) >> 1)
	*I(p.Add(a, v(u(c))+24)) = G
	*I(p.Add(a, v(u(c))+20)) = G
	if E == F {
		o = g
		goto b
	}
	Fn20692(m, c, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = g
	goto b
c:
	aa = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+292)) = aa
	g = e
	goto e
d:
	g = 1
	goto e
g:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Y = Fn20728(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
	goto d
}
func Fn20899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, h, C, D, E, F, G, H, w, K, x, L, y, c, q i
	var e, N, n, O, r, P, Q, R, k, l, S, T, o, U, s, V i
	var W, X, f, Y, Z, aa, g i
	var z, t, ab j
	A = m.G0
	d = A - 32
	m.G0 = d
	h = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = Fn16390(m, C, 20000, d+31)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = h
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	G = Fn10068(m, F, l1, l0+28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		g = h
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = Fn9693(m, 264, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x == 0 {
		g = h
		goto b
	}
	z = *J(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = z
	y = *I(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, v(u(d))+8)) = z
	c = Fn12990(m, x)
	a = m.M
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = t
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = q
	e = 0
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, v(u(c))+120)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = e
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(e)
	*I(p.Add(a, v(u(c))+180)) = e
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = e
	*J(p.Add(a, v(u(c))+164)) = t
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(N)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(e)
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = ab
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	r = *I(p.Add(a, v(u(n))+4))
	if u(O-r) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(n))+4)) = r + 8
	k = r
d:
	if k == 0 {
		g = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = c
	*I(p.Add(a, u(k))) = 10274252
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1024, 4)))
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	s = *I(p.Add(a, v(u(o))+4))
	if u(U-s) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(o))+4)) = s + 8
	f = s
f:
	if f != 0 {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 412, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
	g = h
b:
	m.G0 = d + 32
	return g
a:
	return 0
c:
	P = Fn52150(m, n, 8)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		k = P
		goto d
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
e:
	V = Fn52150(m, o, 8)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		f = V
		goto f
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = k
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 412, 4)))
	*I(p.Add(a, v(u(l))+412)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = f
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 416, 4)))
	*I(p.Add(a, v(u(l))+416)) = aa + 1
	g = 0
	goto b
}
func Fn22437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, f, o, q, r, k, g, s, t, w, x, L, l, y, N i
	var d, h, n, z, A, C, D, E, O, P, F, G, Q, R, S, T i
	var U, V, W, X, Y, H, j, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, J, e i
	_, _, _ = Q, ae, ag
	K = m.G0
	c = K - 48
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if o == 0 {
		goto c
	}
	q = o
	r = 0
	k = f
f:
	if q&255 == 47 {
		goto g
	}
	g = r
h:
	s = k + 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t != 0 {
		q = t
		r = g
		k = s
		goto f
	}
	if g == 0 {
		goto c
	}
	if g-f != -1 {
		F = f
		G = 17820240
		goto i
	}
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	if w != 0 {
		goto j
	}
	x = 9359917
k:
	*I(p.Add(a, v(u(c))+32)) = x
	L = m.G0
	l = L - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 32
	y = l1 + 511
	N = *I(p.Add(a, v(u(l))+12))
	d = l1
	h = 17820240
	n = N
d:
	if d != y {
		goto l
	}
	E = y
m:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l2))+28))
	F = P
	G = l1
i:
	Q = Fn52070(m, l1, F, G, 9359917, 132)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9750(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 43414
	Fn52178(m, 1290, 0, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = c + 48
	return e
g:
	g = k
	goto h
j:
	x = w
	goto k
o:
	E = d
	goto m
l:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(z)
	if z != 0 {
		A = 1
		d = d + A
		h = h + A
		goto d
	}
	C = n + 4
	*I(p.Add(a, v(u(l))+12)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if D != 0 {
		h = D
		n = C
		goto d
	}
	goto o
a:
	return 0
n:
	V = Fn9211(m, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto p
	}
	X = *I(p.Add(a, v(u(l2))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = X
	Fn52178(m, 1086, 0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = -1
	goto b
p:
	H = -1
	j = Fn52174(m, l1, 416, 268451840, 16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j < 0 {
		e = H
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1956, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 4)))
	ac = Fn52077(m, l3, j, aa, 2, 0, 1, 16, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto q
	}
	ae = Fn52215(m, j, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn52175(m, l1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = H
	goto b
q:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1960, 1))))
	if ai != 1 {
		goto e
	}
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 172, 1))) = b(aj)
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1964, 4)))
	if J == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 176, 4))) = J
e:
	e = j
	goto b
}
func Fn22468(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, H, J, K, g, L, N, O, P, Q, R i
	var h, S, k, T, U, V, l, W, n, o, X, d, q, e, r, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, s, aj, ak, al, am, t i
	var f, an, w, ao, ap, aq, ar, as, at, x, au, av, aw, ax, y, z i
	var A, b i
	C = m.G0
	c = C - 3072
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E == 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 4)))
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+56))
	Fn16211(m, c, G, H, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = Fn22472(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if g == 0 {
		b = g
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 4)))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, v(u(l0))+56))
	Fn16212(m, O, c, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	b = g
a:
	m.G0 = c + 3072
	return b
d:
	h = i(*B(p.Add(a, v(u(l0))+48)))
	S = *I(p.Add(a, v(u(l0))+52))
	if S != 0 {
		goto e
	}
	if h&1 != 0 {
		goto f
	}
e:
	k = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	V = *I(p.Add(a, v(u(l0))+20))
	l = -1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if h&1 != 0 {
		goto g
	}
	n = 6
h:
	o = Fn14719(m, T, U, V, i(j(l<<(uint(W)%32))^j(l)), n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if o != 0 {
		b = o
		goto a
	}
f:
	d = 0
	q = *I(p.Add(a, v(u(l0))+40))
	if q == d {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if r == 0 {
		goto i
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Y&Z != 0 {
		goto c
	}
	b = d
	goto a
b:
	return 0
g:
	n = 0
	goto h
c:
	ae = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 4)))
	ag = *I(p.Add(a, v(u(l0))+16))
	ah = *I(p.Add(a, v(u(l0))+56))
	Fn16211(m, c, af, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+8))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	am = i(*B(p.Add(a, v(u(l0))+48)))
	if am != 0 {
		goto j
	}
	t = 4
k:
	f = Fn14719(m, aj, ak, c, i(j(i(2)<<(uint(al)%32))+j(i(-1))), t)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if f != 0 {
		goto l
	}
	w = 0
	ao = *I(p.Add(a, v(u(l0))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 52, 4)))
	aq = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, v(u(l0))+148))
	as = Fn16217(m, ap, aq, ar, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == 0 {
		b = w
		goto a
	}
	x = 0
	au = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 56, 4)))
	aw = *I(p.Add(a, v(u(l0))+16))
	Fn16212(m, av, c, aw, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	b = x
	goto a
i:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aa != 1 {
		goto m
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if ab != 0 {
		goto c
	}
	b = d
	goto a
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1690, 1))))
	if ad != 1 {
		b = d
		goto a
	}
	goto c
l:
	y = 0
	if f == 137 {
		goto n
	}
	z = f
o:
	if f == 120 {
		goto p
	}
	A = z
q:
	b = A
	goto a
j:
	t = 3
	goto k
n:
	z = y
	goto o
p:
	A = y
	goto q
}
func Fn22474(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, h, w, b, d, x, c, j, y, z, A, B, C, e, k, D i
	var E, F, G, H, J, K, L, f, l, N, O, P, Q, g, n, R i
	var S, T, U, o, q, V, W, r, X, Y, s, Z, aa, ab, ac, ad i
	var ae i
	_, _, _, _, _ = B, F, P, T, V
	t = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10270260
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = h
	d = 0
c:
	if b != h+w<<2 {
		goto d
	}
	if d&1 == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4)))
	if j == 0 {
		goto f
	}
	Fn28420(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+468)) = 0
f:
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 260, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, c, 53)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	e = *I(p.Add(a, v(u(l0))+16))
	k = 0
	*I(p.Add(a, v(u(l0))+16)) = k
	if e == k {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
g:
	H = *I(p.Add(a, v(u(l0))+8))
	Fn23914(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+32))
	if K == 0 {
		goto h
	}
	Fn22475(m, l0+24, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	f = *I(p.Add(a, v(u(l0))+20))
	l = 0
	*I(p.Add(a, v(u(l0))+20)) = l
	if f == l {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
i:
	g = *I(p.Add(a, v(u(l0))+16))
	n = 0
	*I(p.Add(a, v(u(l0))+16)) = n
	if g == n {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
j:
	o = *I(p.Add(a, v(u(l0))+12))
	q = 0
	*I(p.Add(a, v(u(l0))+12)) = q
	if o == q {
		goto k
	}
	V = Fn28404(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	return l0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = 0
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad*112)), 4, 4)))
	b = b + 4
	d = d | i(u(ae&524288)>>19)
	goto c
a:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	s = m.T0[Y].(func(*base.Module, i) i)(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
b:
	return 0
	goto b
}
func Fn23493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, h, A, k, C, l, n, d, D, o, q, E, F, G i
	var H, K, L, r, N, s, O, t, P, w, e, Q, R, S, f, T i
	var U, V, W, g i
	var X, Y, x j
	_ = V
	y = m.G0
	c = y - 16
	m.G0 = c
	if l2 == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	h = base.I32_wrap_i64(j(v(X)>>9))&1073741823 + 5
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if A != 1 {
		goto f
	}
	k = 0
	*I(p.Add(a, v(u(l1))+12)) = k
	*B(p.Add(a, v(u(l1))+16)) = b(k)
	C = *I(p.Add(a, u(l1)))
	Fn9058(m, C)
	a = m.M
f:
	*I(p.Add(a, v(u(l1))+12)) = h
	*I(p.Add(a, u(l1))) = z + -5
	l = 0
	*B(p.Add(a, v(u(l1))+16)) = b(l)
	*I(p.Add(a, v(u(l1))+4)) = h
	*I(p.Add(a, v(u(l1))+8)) = 15060140
	g = l
b:
	m.G0 = c + 16
	return g
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	d = base.I32_wrap_i64(j(v(Y)>>9))&1073741823 + 5
	D = *I(p.Add(a, v(u(l1))+4))
	if u(d+D) <= u(n) {
		goto g
	}
	o = 512
	if u(o) < u(d) {
		goto h
	}
	q = o
i:
	E = Fn28751(m, l1, n+q+-1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
g:
	G = *I(p.Add(a, v(u(l0))+8))
	if G == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, v(u(l1))+4))
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 1))) = b(r)
	N = *I(p.Add(a, v(u(l1))+4))
	s = N + r
	*I(p.Add(a, v(u(l1))+4)) = s
	O = *I(p.Add(a, u(l1)))
	t = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(O+s)), 0, 4))) = i(u(H)>>(uint(t)%32)) & 31
	P = *I(p.Add(a, v(u(l1))+4))
	w = P + t
	*I(p.Add(a, v(u(l1))+4)) = w
	x = *J(p.Add(a, v(u(l0))+16))
	if x&496 == 48 {
		goto j
	}
	e = base.I32_wrap_i64(j(v(x)>>9)) & 1073741823
	if e == 0 {
		goto k
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, Q+w, R, e)
k:
	S = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = S + e
d:
	g = 0
	goto b
c:
	g = 1
	goto b
h:
	q = d
	goto i
a:
	return 0
j:
	f = Fn23494(m, l0, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	V = Fn28764(m, l1, f, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	Fn9058(m, f+-9)
	a = m.M
	goto d
}
func Fn23501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, n, f, o, q, r, s, t, h, w, O, d, P, x, y, z i
	var Q, R, S, A, T, C, U, D, V, W, E, k, F, G, H, X i
	var Y, Z, aa, ab, ac, K, L, c i
	var ad, l, g, N j
	e = 0
	if u(l3) < 5 {
		c = e
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if n == 1 {
		goto e
	}
	if n != 0 {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 4)))
	o = 24
	q = 65280
	r = 8
	s = f<<(uint(o)%32) | f&q<<(uint(r)%32) | (i(u(f)>>(uint(r)%32))&q | i(u(f)>>(uint(o)%32)))
	if 4294967265 <= u(s+-32) {
		h = s
		goto c
	}
	c = e
a:
	return c
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 17902240, 4)))
	if w == 0 {
		c = e
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	d = m.T0[O].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	y = *I(p.Add(a, v(u(l4))+4))
	if u(y+5) <= u(x) {
		A = y
		goto f
	}
	z = 0
	Q = Fn28751(m, l4, x+511, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		c = z
		goto a
	}
	S = *I(p.Add(a, v(u(l4))+4))
	A = S
f:
	T = *I(p.Add(a, u(l4)))
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T+A)), 0, 1))) = b(C)
	U = *I(p.Add(a, v(u(l4))+4))
	D = U + C
	*I(p.Add(a, v(u(l4))+4)) = D
	V = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V+D)), 0, 4))) = h
	W = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = W + 4
	E = 0
	k = l3 + -5
	F = i(*B(p.Add(a, u(l2))))
	G = 2
	if u(F) < u(G) {
		goto g
	}
	H = G
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i, i, i) i)(m, d, l0, l2+5, k, H, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != k {
		c = E
		goto a
	}
	if l5 != 0 {
		goto i
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	g = ad
d:
	if g&496 == 48 {
		goto j
	}
	N = 35184372088832
k:
	*J(p.Add(a, v(u(d))+16)) = N | g
	if k != 0 {
		goto l
	}
	L = 0
m:
	c = L
	goto a
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 4)))
	if u(t+-32) < 4294967265 {
		c = e
		goto a
	}
	h = t
	goto c
b:
	return 0
g:
	H = base.B2i32(F != E)
	goto h
i:
	ab = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = ab + 5
	l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	ac = *I(p.Add(a, v(u(l4))+4))
	K = ac + -5
	if base.I32_wrap_i64(j(v(l)>>9))&1073741823 == K {
		g = l
		goto d
	}
	g = base.I64_extend_i32_u(K&1073741823)<<9 | l&-4947802324481
	goto d
j:
	N = 52776558133248
	goto k
l:
	L = d
	goto m
}
func Fn23910(m *base.Module, l0 int32) {
	a := m.M
	var l, d, n, e, o, q, r, s, t, w, x, b, y, z, A, C i
	var D, E, F, G, f, g, H, J, h, K, L, c, N, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa i
	var ab, ac j
	_, _, _ = z, G, O
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 4)))
	e = n + -1
	*I(p.Add(a, v(u(l0))+576)) = e
	if e != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708504, 4)))
	if o != q {
		goto c
	}
	r = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17903180, 1))))
	if s&1 == r {
		goto d
	}
c:
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	w = *I(p.Add(a, v(u(l0))+188))
	x = *I(p.Add(a, v(u(l0))+192))
	b = Fn9782(m, d+4, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn23897(m, t, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < Y {
		goto a
	}
	Z = *I(p.Add(a, u(b)))
	aa = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
d:
	G = 0
	f = *I(p.Add(a, k[10]))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l0
	*I(p.Add(a, v(u(l0))+104)) = f
	*I(p.Add(a, v(u(l0))+100)) = 17902584
	*I(p.Add(a, k[10])) = l0 + 100
	g = *I(p.Add(a, k[11]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	J = *I(p.Add(a, k[12]))
	if u(H) <= u(J) {
		goto a
	}
	h = *I(p.Add(a, k[13]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 188, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 192, 4)))
	c = Fn9782(m, d+4, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn23897(m, g, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < V {
		goto a
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
	goto a
e:
	C = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
b:
	return
f:
	Q = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
	goto b
}
func Fn24859(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var z, A, C, D, h, E, F, G, H, k, K, l, L, N, e, O i
	var P, n, Q, c, o, R, S, T, f, U, V, W, X, Y, g, Z i
	var aa, ab, ac, q, ad, ae, af, r, ag, d, s i
	var ah, t, w, ai, aj, x, y, ak j
	_, _, _ = R, W, ab
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if z != 1 {
		s = 0
		goto f
	}
	A = Fn24985(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if D&1 == 0 {
		goto h
	}
g:
	h = *I(p.Add(a, v(u(l0))+40))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h+-96)), 0, 4)))
	F = Fn18094(m, E, h+-104, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if H&1 != 0 {
		goto b
	}
h:
	k = 0
	K = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, v(u(l0))+64))
	if k < K-l {
		e = l
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+64))
	e = N
i:
	*I(p.Add(a, v(u(l0))+64)) = e + 1
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = P + -1
	d = k
c:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	s = d
f:
	return s
b:
	n = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	if n == Q {
		goto j
	}
	c = n
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if o == 0 {
		goto l
	}
	R = Fn18091(m, o, 5, l1, base.I32_wrap_i64(l2))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if T == 0 {
		goto d
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if ah == 0 {
		goto d
	}
	f = 0
	t = 0
m:
	U = *I(p.Add(a, v(u(c))+36))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+f)), 0, 4)))
	W = Fn24859(m, V+-4, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = t + 1
	ai = *J(p.Add(a, v(u(c))+40))
	if v(w) < v(ai) {
		f = f + 4
		t = w
		goto m
	}
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if Y == 0 {
		goto e
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if aj == 0 {
		goto e
	}
	g = 0
	x = 0
n:
	Z = *I(p.Add(a, v(u(c))+48))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+g)), 0, 4)))
	ab = Fn24859(m, aa+-4, l1, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = x + 1
	ak = *J(p.Add(a, v(u(c))+56))
	if v(y) < v(ak) {
		g = g + 4
		x = y
		goto n
	}
e:
	q = c + 104
	ad = *I(p.Add(a, v(u(l0))+40))
	if q != ad {
		c = q
		goto k
	}
j:
	ae = Fn24986(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto o
	}
	r = 0
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if ag&1 == r {
		d = r
		goto c
	}
o:
	d = 1
	goto c
a:
	return 0
}
func Fn25204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, A, C, e, D, E, g, k, F, G, J, s, K, l, L, N i
	var O, t, P, c, f, Q, n, w, o, j, x, R, S, T, U, q i
	var V, W, X, y, Y, d, Z, aa, ab, ac, z i
	r = l1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if A != 0 {
		z = 0
	} else {
		C = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if u(e) < u(C+2) {
			g = 1111
		} else {
			D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
			E = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+e+-2)), 0, 2))))
			g = E
		}
		if g != l2 {
			l = e + -4
			*I(p.Add(a, v(u(l0))+8)) = l
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
			if u(L) < u(e+-2) {
				P = 1
				*B(p.Add(a, v(u(l0))+4)) = b(P)
				c = l
				f = g
			} else {
				N = *I(p.Add(a, v(u(l0))+48))
				*H(p.Add(a, base.MemoryEA(m, v(u(N+l)), 0, 2))) = h(r)
				O = *I(p.Add(a, v(u(l0))+8))
				t = O + 2
				*I(p.Add(a, v(u(l0))+8)) = t
				c = t
				f = g
			}
		} else {
			k = e + -2
			*I(p.Add(a, v(u(l0))+8)) = k
			F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
			if u(F) < u(e) {
				K = 1
				*B(p.Add(a, v(u(l0))+4)) = b(K)
				c = k
				f = 1111
			} else {
				G = *I(p.Add(a, v(u(l0))+48))
				*H(p.Add(a, base.MemoryEA(m, v(u(G+k)), 0, 2))) = h(r)
				J = *I(p.Add(a, v(u(l0))+8))
				s = J + 2
				*I(p.Add(a, v(u(l0))+8)) = s
				c = s
				f = 1111
			}
		}
		Q = *I(p.Add(a, u(l0)))
		n = Q + 2
		if u(c) < u(n) {
			d = c
		} else {
			w = c + -2
			if u(w) < u(n) {
				d = c
			} else {
				o = c + -4
				if u(o) < u(n) {
					d = c
				} else {
					j = *I(p.Add(a, v(u(l0))+48))
					x = j + c
					R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-5)), 0, 1))))
					S = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-6)), 0, 1))))
					if R<<8|S&254 != 1100 {
						d = c
					} else {
						T = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+o)), 0, 2))))
						if T != 44 {
							d = c
						} else {
							U = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+w)), 0, 2))))
							if U != 1100 {
								d = c
							} else {
								q = c + -6
								*I(p.Add(a, v(u(l0))+8)) = q
								V = *I(p.Add(a, v(u(l0))+52))
								if u(V) < u(o) {
									Y = 1
									*B(p.Add(a, v(u(l0))+4)) = b(Y)
									d = q
								} else {
									W = 1101
									*H(p.Add(a, base.MemoryEA(m, v(u(j+q)), 0, 2))) = h(W)
									X = *I(p.Add(a, v(u(l0))+8))
									y = X + 2
									*I(p.Add(a, v(u(l0))+8)) = y
									d = y
								}
							}
						}
					}
				}
			}
		}
		if f == 1111 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+52))
			if u(Z) < u(d+2) {
				ac = 1
				*B(p.Add(a, v(u(l0))+4)) = b(ac)
			} else {
				aa = *I(p.Add(a, v(u(l0))+48))
				*H(p.Add(a, base.MemoryEA(m, v(u(aa+d)), 0, 2))) = h(f)
				ab = *I(p.Add(a, v(u(l0))+8))
				*I(p.Add(a, v(u(l0))+8)) = ab + 2
			}
		}
		z = l0
	}
	return z
}
func Fn25669(m *base.Module, l0 int32) {
	a := m.M
	var n, e, o, q, c, r, s, t, w, x, f, y, z, A, C, E i
	var F, G, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, g, ac, ad, ae, af, k, ag, ah, ai, aj, ak i
	var al, l, am j
	var an, ao d
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if r == 0 {
		goto e
	}
	s = *I(p.Add(a, u(l0)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 552, 1))))
	if t&16 != 0 {
		goto f
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 602, 1))))
	if w&1 == 0 {
		goto d
	}
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	if f == 0 {
		goto g
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if y == 17 {
		goto d
	}
g:
	z = Fn25667(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto a
	}
d:
	C = i(*B(p.Add(a, v(u(l0))+388)))
	if C != 1 {
		goto c
	}
	E = i(*B(p.Add(a, v(u(l0))+385)))
	if E&1 != 0 {
		goto c
	}
	al = *J(p.Add(a, v(u(l0))+160))
	F = i(*B(p.Add(a, v(u(l0))+397)))
	if F != 0 {
		goto h
	}
	l = al
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	L = Fn25706(m, c, l0+448, l, 0, K+144, e+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+392)) = 1
c:
	O = *I(p.Add(a, v(u(l0))+392))
	if O == 1 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(l0))+336)))
	if P != 0 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if Q == 0 {
		goto a
	}
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 60, 4)))
	if T != 2 {
		goto a
	}
j:
	U = 1
	*B(p.Add(a, v(u(l0))+397)) = b(U)
	V = 0
	*H(p.Add(a, v(u(l0))+387)) = h(V)
a:
	m.G0 = e + 16
	return
e:
	W = *I(p.Add(a, v(u(l0))+432))
	if W == 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(l0))+387)))
	Y = i(*B(p.Add(a, v(u(l0))+396)))
	if (X|Y)&1 == 0 {
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 1))))
	if Z&1 != 0 {
		goto a
	}
	am = *J(p.Add(a, v(u(l0))+160))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	g = Fn25706(m, c, l0+432, am, 0, ab+152, e+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+396)) = b(g)
	if g == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+392)) = 2
	ad = *I(p.Add(a, v(u(l0))+72))
	if ad != 1 {
		goto a
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 584, 1))))
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(k))+156))
	if ah == 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 8)))
	ao = *D(p.Add(a, v(u(l0))+208))
	*D(p.Add(a, v(u(l0))+192)) = base.F64_add(an, ao)
	goto a
b:
	return
h:
	l = -1
	goto i
}
func Fn25760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ay, b, W, X, Y, Z, e, f, aa, ab, s, ac, t, az, g i
	var aA, h, c, aB, w, x, aC, ad, aD, ae, k, y, z, A, B, C i
	var aE, aF, af, ag, ah, ai, D, E, F, aG, aH, aj, G, H, ak, K i
	var aI, l, aJ, n, d, aK, L, N, aL, al, aM, am, o, O, P, Q i
	var R, S, aN, aO, an, ao, ap, aq, T, U, V, aP, aQ, ar, as i
	var at, au, q, aR, av, aS, aT, aw, aU, aV, aW, aX, ax, aY, aZ, a0 j
	r = 0
	ay = m.G0
	b = ay - 112
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	X = 6
	Y = W + l1<<(uint(X)%32)
	at = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 8)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Z = -1
	e = base.I32_wrap_i64(au) ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = base.I32_wrap_i64(at) & e
	q = 32
	f = base.I32_wrap_i64(j(v(au)>>(uint(q)%64))) ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = base.I32_wrap_i64(j(v(at)>>(uint(q)%64))) & f
	aa = W + l2<<(uint(X)%32)
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 8)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 8)))
	*I(p.Add(a, v(u(b))+72)) = base.I32_wrap_i64(av) & e
	*I(p.Add(a, v(u(b))+76)) = base.I32_wrap_i64(j(v(av)>>(uint(q)%64))) & f
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 8)))
	aT = *J(p.Add(a, v(u(b))+80))
	aw = aR & aT
	*I(p.Add(a, v(u(b))+68)) = base.I32_wrap_i64(j(v(aw)>>(uint(q)%64))) & f
	*I(p.Add(a, v(u(b))+64)) = base.I32_wrap_i64(aw) & e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	*I(p.Add(a, v(u(b))+100)) = r
	*I(p.Add(a, v(u(b))+96)) = b + 72
	*I(p.Add(a, v(u(b))+92)) = r
	*I(p.Add(a, v(u(b))+104)) = b + 64
	aU = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+48)) = aU
	aV = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+40)) = aV
	*I(p.Add(a, v(u(b))+88)) = b + 80
	aW = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+32)) = aW
	ab = 1
	s = b + 48
	ac = b + 40
	t = b + 32
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aA = *I(p.Add(a, u(ac)))
	h = *I(p.Add(a, u(s)))
	c = az - g + (aA-h)<<3
	if c < ab {
		goto c
	}
	if g != 0 {
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	k = c
	y = aB
	z = h
f:
	if 32 <= k {
		goto g
	}
	D = y
	E = z
	F = k
h:
	*I(p.Add(a, u(s))) = E
	*I(p.Add(a, u(t))) = D
	if F < 1 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if (aG^aH)<<(uint(32-F)%32) != 0 {
		goto a
	}
c:
	aj = 1
i:
	if aj == 0 {
		as = ab
		goto j
	}
	aX = *J(p.Add(a, v(u(b))+72))
	ax = aX & aS
	*I(p.Add(a, v(u(b))+56)) = base.I32_wrap_i64(ax) & e
	*I(p.Add(a, v(u(b))+60)) = base.I32_wrap_i64(j(v(ax)>>32)) & f
	G = 0
	*I(p.Add(a, v(u(b))+108)) = G
	*I(p.Add(a, v(u(b))+100)) = G
	*I(p.Add(a, v(u(b))+96)) = b + 64
	*I(p.Add(a, v(u(b))+92)) = G
	*I(p.Add(a, v(u(b))+104)) = b + 56
	aY = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+24)) = aY
	aZ = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+16)) = aZ
	*I(p.Add(a, v(u(b))+88)) = b + 72
	a0 = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+8)) = a0
	H = b + 24
	ak = b + 16
	K = b + 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	aJ = *I(p.Add(a, u(ak)))
	n = *I(p.Add(a, u(H)))
	d = aI - l + (aJ-n)<<3
	if d < 1 {
		goto d
	}
	if l != 0 {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	o = d
	O = aK
	P = n
l:
	if 32 <= o {
		goto m
	}
	T = O
	U = P
	V = o
n:
	*I(p.Add(a, u(H))) = U
	*I(p.Add(a, u(K))) = T
	if V < 1 {
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if (aP^aQ)<<(uint(32-V)%32) != 0 {
		goto b
	}
d:
	ar = 1
o:
	as = ar ^ 1
j:
	m.G0 = b + 112
	return as
a:
	aj = 0
	goto i
e:
	w = 32 - g
	if c < w {
		goto p
	}
	x = w
q:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if i(base.Ui32(i(-1))>>(uint(w-x)%32))&(i(-1)<<(uint(g)%32))&(aC^aD) != 0 {
		goto a
	}
	ae = 4
	k = c - x
	y = ad + ae
	z = h + ae
	goto f
p:
	x = c
	goto q
g:
	A = k
	B = y
	C = z
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aE != aF {
		goto a
	}
	af = 4
	ag = B + af
	ah = C + af
	ai = A + -32
	if 63 < A {
		A = ai
		B = ag
		C = ah
		goto r
	}
	D = ag
	E = ah
	F = ai
	goto h
b:
	ar = 0
	goto o
k:
	L = 32 - l
	if d < L {
		goto s
	}
	N = L
t:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if i(base.Ui32(i(-1))>>(uint(L-N)%32))&(i(-1)<<(uint(l)%32))&(aL^aM) != 0 {
		goto b
	}
	am = 4
	o = d - N
	O = al + am
	P = n + am
	goto l
s:
	N = d
	goto t
m:
	Q = o
	R = O
	S = P
u:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aN != aO {
		goto b
	}
	an = 4
	ao = R + an
	ap = S + an
	aq = Q + -32
	if 63 < Q {
		Q = aq
		R = ao
		S = ap
		goto u
	}
	T = ao
	U = ap
	V = aq
	goto n
}
func Fn25842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, E, c, F, G, K, k, L, N, r, O, f, P, s, Q, l i
	var n, t, R, w, S, T, U i
	var x, o, y, z, e, A, g, C, D, V, W j
	q = 0
	x = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	F = 30
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(F)
	o = -4436860832214679552
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = o
	*J(p.Add(a, v(u(l0))+80)) = x
	*J(p.Add(a, v(u(l0))+72)) = o
	*J(p.Add(a, v(u(l0))+64)) = o
	y = -4616189618054758400
	*J(p.Add(a, v(u(l0))+56)) = y
	*I(p.Add(a, v(u(l0))+48)) = q
	*J(p.Add(a, v(u(l0))+40)) = x
	z = 1
	*J(p.Add(a, v(u(l0))+24)) = z
	*J(p.Add(a, v(u(l0))+16)) = y
	*I(p.Add(a, v(u(l0))+8)) = q
	G = 255
	*B(p.Add(a, v(u(l0))+3)) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l4
	K = i(*B(p.Add(a, v(u(l0))+2)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if e == z {
		goto c
	}
	k = base.I32_wrap_i64(e)
	if e&1 == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1
	g = e
	f = k
a:
	if g&1 == 0 {
		goto e
	}
	*J(p.Add(a, v(u(c))+8)) = g
b:
	l = c + 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if C&1 == 0 {
		goto f
	}
	n = 1
	t = l5 + n
	if t != 64 {
		goto g
	}
	D = j(-1) << (uint(base.I64_extend_i32_u(n)) % 64)
h:
	*J(p.Add(a, u(l))) = C & (D ^ -1)
i:
	V = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(l0))+24)) = V
c:
	R = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 2))) = h(R)
	*I(p.Add(a, v(u(l0))+112)) = l3
	*J(p.Add(a, v(u(l0))+104)) = 0
	w = 0
	*I(p.Add(a, v(u(l0))+100)) = w
	*I(p.Add(a, v(u(l0))+96)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 130, 1))) = b(w)
	*J(p.Add(a, v(u(l0))+120)) = -1
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = W
	S = i(*B(p.Add(a, v(u(l2))+2)))
	T = S&2 | K&252
	*B(p.Add(a, v(u(l0))+2)) = b(T)
	Fn18662(m, l1, l0, d(-1))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	m.G0 = c + 16
	return
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	r = N << 6
	if r == 0 {
		g = e
		f = k
		goto a
	}
	Fn19048(m, c+8, L, r)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		A = *J(p.Add(a, v(u(l2))+24))
		g = A
		f = base.I32_wrap_i64(A)
		goto a
	}
j:
	return
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = P<<3 | 4
	if s == 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+8))
	base.MemoryCopy(m, Q, f, s)
	goto b
f:
	Fn19051(m, l, 0, l5)
	a = m.M
	goto i
g:
	D = j(1)<<(uint(base.I64_extend_i32_u(t))%64) + j(-1)<<(uint(base.I64_extend_i32_u(n))%64)
	goto h
}
func Fn26020(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, g, c, q, r, s, t, d, w, h, x, y, z, A i
	var C, k, D, E, F, G, e, H, l, J, n, K, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag j
	_, _, _, _, _, _ = s, y, H, K, X, Z
	o = m.G0
	b = o - 16
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if f == 3 {
		goto d
	}
	g = 1476967
e:
	c = Fn9646(m, l0, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = i(*B(p.Add(a, v(u(l2))+8)))
	if r != 2 {
		goto f
	}
	s = Fn7953(m, c, 1540081, 8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	d = 0
g:
	w = *I(p.Add(a, v(u(l2))+4))
	if u(d) < u(w) {
		goto h
	}
	if f == 3 {
		goto i
	}
	h = 41
j:
	Fn7959(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	g = 10674
	goto e
c:
	return
a:
	ab = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
h:
	if d == 0 {
		goto l
	}
	y = Fn7953(m, c, 1553880, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = *I(p.Add(a, u(l2)))
	k = d << 3
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+k)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+D*12)), 0, 4)))
	Fn13480(m, b+4, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	H = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	l = b + 4
n:
	J = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto o
	}
	n = e
p:
	K = Fn7953(m, c, l, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto q
	}
	R = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < R {
		goto r
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, T, U&2147483647)
	a = m.M
r:
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+k)), 4, 4)))
	switch W + -2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	d = d + 1
	goto g
i:
	h = 125
	goto j
q:
	N = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < O {
		goto u
	}
	P = *I(p.Add(a, v(u(b))+4))
	Q = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, P, Q&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
m:
	l = G
	goto n
o:
	n = J
	goto p
t:
	Z = Fn7953(m, c, 1002775, 5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	X = Fn7953(m, c, 1002781, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26053(m *base.Module, l0 int32, l1 int64, l2 int64, l3 float64, l4 float64, l5 int32, l6 int32) float64 {
	a := m.M
	var Q, o, R, S, q, r, l, T, s, n, t, w, V, x, f, y i
	var z i
	var A, W, B, C, X, Y, E, F, Z, g, c, aa, ab, e, G d
	var H, K, L, N, O, b, k, P, h j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	switch o {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	if o != 101 {
		g = d(0)
		goto b
	}
d:
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	g = base.F64_mul(base.F64_mul(l3, l4), Z)
b:
	q = *I(p.Add(a, u(l6)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 140, 4)))
	l = *I(p.Add(a, v(u(q))+136))
	if r <= l {
		O = 0
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 320, 4)))
	s = r - l
	n = l*80 + T + 36
	H = 0
i:
	K = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	if K == 4294967295 {
		goto j
	}
	L = j(1) << (uint(K) % 64)
k:
	N = L | H
	t = s + -1
	if t != 0 {
		s = t
		n = n + 80
		H = N
		goto i
	}
	O = N
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 332, 4)))
	if w == 0 {
		G = g
		goto l
	}
	V = *I(p.Add(a, v(u(l5))+320))
	x = w
	f = V + 24
	c = g
	b = O
m:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
	if k&l2 == 0 {
		e = c
		h = b
		goto a
	}
	if k&(l2|l1) != k {
		e = c
		h = b
		goto a
	}
	if k&l1 == 0 {
		e = c
		h = b
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	if y != -1 {
		goto n
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	e = base.F64_mul(c, aa)
	h = b
a:
	z = x + -1
	if z != 0 {
		x = z
		f = f + 80
		c = e
		b = h
		goto m
	}
	G = e
l:
	return G
f:
	Y = Fn18673(m, l0, l4, l6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	E = base.F64_sub(d(1), Y)
	if base.F64_lt(E, d(0.1)) != 0 {
		goto o
	}
	F = E
p:
	g = base.F64_mul(l3, F)
	goto b
g:
	X = Fn18673(m, l0, l4, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	g = base.F64_mul(l3, X)
	goto b
e:
	A = d(1)
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	B = base.F64_mul(l4, W)
	if base.F64_lt(B, A) != 0 {
		goto q
	}
	C = B
r:
	g = base.F64_mul(l3, C)
	goto b
q:
	C = A
	goto r
c:
	return d(0)
o:
	F = d(0.1)
	goto p
j:
	L = 0
	goto k
n:
	P = j(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if P&b != 0 {
		e = c
		h = b
		goto a
	}
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	e = base.F64_mul(c, ab)
	h = P | b
	goto a
}
func Fn26060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, Y, d, Z, A, aa, ab, ac, o, B, C, q, ad, D i
	var E, ae, af, ag, ah, ai, k, F, G, H, aj, r, K i
	var ak, s, c, L, N, t, O, w, P, l, al, Q, n, e, R, f j
	var S, g, h, x, y, T, z, V j
	W = m.G0
	b = W - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	X = Fn26061(m, b+12, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	*I(p.Add(a, v(u(b))+40)) = l0
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	s = ak
e:
	d = base.I32_wrap_i64(s) + -1
	if d < 0 {
		goto f
	}
	Z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = Z + 1
	c = j(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = c
	A = b + 48
	Fn26062(m, b+56, X, A, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = -1
	if d == 64 {
		goto g
	}
	N = c + L
h:
	t = N | c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = *I(p.Add(a, v(u(l0))+4))
	O = 0
	w = O
	P = O
	l = c
i:
	o = ac + base.I32_wrap_i64(base.I64_ctz(l))<<6
	al = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	Q = al | P
	B = *I(p.Add(a, u(o)))
	C = *I(p.Add(a, v(u(o))+4))
	if B == C {
		x = w
		y = Q
		goto j
	}
	q = B
	n = w
	e = Q
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = ab + ad<<4
	R = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	if R&c != R {
		g = n
		h = e
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	if f&t != 0 {
		g = n
		h = e
		goto b
	}
	S = f | n
	if f&e != 0 {
		g = S
		h = e
		goto b
	}
	g = S
	h = f&(0-f) | e
b:
	E = q + 4
	if E != C {
		q = E
		n = g
		e = h
		goto k
	}
	x = g
	y = h
j:
	T = (l + -1) & l
	if base.B2i32(T == 0) == 0 {
		w = x
		P = y
		l = T
		goto i
	}
	z = y & (t ^ -1)
	V = x | z
	ae = Fn26063(m, l0, d, c, V, z, b+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	ag = Fn26064(m, l0, d, c, V, z, t, b+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		s = s + -1
		goto e
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if k == 0 {
		goto d
	}
	F = k + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = 0
	*I(p.Add(a, u(k))) = H
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = aj - F
	if G == H {
		goto d
	}
	r = G
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if K != 0 {
		r = K
		goto l
	}
d:
	m.G0 = b + 64
	return i(u(d) >> 31)
a:
	return 0
f:
	ai = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ai
	goto c
g:
	N = L
	goto h
}
func Fn26092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, w, x, y, z, h, A, l, C, D, E, n, F, o, G i
	var q, c, H, K, L, N, O, P, Q, r, R, s, e, S, T, U i
	var V, W, X i
	var t j
	var f d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if w != 13 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	t = m.T0[x].(func(*base.Module, i) j)(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if t == 2155 {
		goto h
	}
	if t != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2
	return 0
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 84, 4)))
	h = m.T0[z].(func(*base.Module, i) i)(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 4 < u(h) {
		goto b
	}
	if h == 3 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 128, 4)))
	f = m.T0[D].(func(*base.Module, i) d)(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.F64_gt(f, d(2155)) == 0 {
		goto j
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	return n
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 3
	return 0
a:
	return 0
c:
	return 1
b:
	return 0
j:
	if base.F64_lt(f, d(0)) != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
		return 0
	}
	if base.F64_gt(f, d(0)) == 0 {
		goto d
	}
	if base.F64_lt(f, d(1901)) == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 6
	if h == 2 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = Fn9693(m, 128, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_s(f)
	c = Fn12990(m, o)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(q)
	*I(p.Add(a, u(c))) = 9948728
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, v(u(c))+80)) = 11
	if q < 0 {
		goto e
	}
	K = i(*B(p.Add(a, v(u(c))+107)))
	if K&1 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+80)) = 12
e:
	L = 1
	*B(p.Add(a, v(u(c))+103)) = b(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	if O == 3 {
		goto k
	}
	Fn24138(m, l0, l1, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
k:
	*I(p.Add(a, u(l1))) = c
	return 0
d:
	if h == 2 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = Fn9693(m, 128, Q, 9685386)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	s = base.I32_trunc_sat_f64_s(f)
	e = Fn12990(m, r)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = base.I64_extend_i32_s(s)
	*I(p.Add(a, u(e))) = 9948728
	S = 8
	*B(p.Add(a, v(u(e))+98)) = b(S)
	*I(p.Add(a, v(u(e))+80)) = 11
	if s < 0 {
		goto f
	}
	T = i(*B(p.Add(a, v(u(e))+107)))
	if T&1 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(e))+80)) = 12
f:
	U = 1
	*B(p.Add(a, v(u(e))+103)) = b(U)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if W == 3 {
		goto l
	}
	Fn24138(m, l0, l1, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	*I(p.Add(a, u(l1))) = e
	goto b
}
func Fn26504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, n, z, h, k, o, d, A, q, e, f, C, D, E, F i
	var G, H, l, r, K, L, N, O, s, P, Q, R, S, T, t, U i
	var V, W, X, w, Y, Z, aa, ab, ac, ad, g i
	var ae, x j
	y = m.G0
	c = y - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	if l0 != z {
		d = 0
		goto b
	}
	h = 1
	k = *I(p.Add(a, v(u(n))+4))
	if u(k+-4) < 3 {
		d = h
		goto b
	}
	o = k + -30
	if 11 < u(o) {
		goto f
	}
	if i(1)<<(uint(o)%32)&3073 != 0 {
		d = h
		goto b
	}
f:
	if k == 75 {
		d = h
		goto b
	}
	d = 0
b:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 493, 1))))
	q = 0
	*B(p.Add(a, v(u(l0))+493)) = b(q)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if e == q {
		goto g
	}
	f = l0 + 568
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4))) = 381168
	*I(p.Add(a, v(u(l0))+396)) = 2
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if C != 0 {
		l = e
		goto h
	}
	D = *I(p.Add(a, u(e)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, e, l1, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = H
h:
	r = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 544, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		g = r
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 188, 4)))
	ae = m.T0[Q].(func(*base.Module, i) j)(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	S = *I(p.Add(a, v(u(l1))+1024))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1022, 1))))
	if T&2 != 0 {
		goto d
	}
	t = *I(p.Add(a, u(f)))
	x = 4294967656
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 300, 4)))
	*J(p.Add(a, u(c))) = x
	W = m.T0[V].(func(*base.Module, i, i, i, i) i)(m, t, c, 2, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	w = 1
	Y = Fn26510(m, l1, f, w, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		g = w
		goto c
	}
d:
	*I(p.Add(a, v(u(l0))+396)) = 0
g:
	aa = *I(p.Add(a, v(u(l0))+312))
	ab = *I(p.Add(a, v(u(l0))+308))
	if aa == ab {
		goto i
	}
	ac = Fn26526(m, l0, l1, l0+304, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
i:
	*B(p.Add(a, v(u(l0))+493)) = b(A)
	g = 0
c:
	m.G0 = c + 16
	return g
e:
	g = 1
	goto c
a:
	return 0
}
func Fn26576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, y, c, z, A, C, D, E, f, F, G, H, J, K, l, L i
	var N, O, P, Q, R, g, r, S, n, s, T, o, t, d, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, w, af, ag, ah, x, ai, aj i
	var ak, e i
	var h, k j
	_, _, _, _, _, _ = C, H, S, T, Z, ac
	q = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(q)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 668, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 668, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	h = m.T0[N].(func(*base.Module, i) j)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 188, 4)))
	k = m.T0[Q].(func(*base.Module, i) j)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h|k < 0 {
		e = q
		goto b
	}
	g = 0
	if v(h) < 4611686018427387904 {
		goto c
	}
	r = g
d:
	S = base.B2i32(h&-2305843009213693953 == 4611686018427387904)
	if h&-2305843009213693953 == 4611686018427387904 {
		goto e
	}
	n = r
f:
	if v(k) < 4611686018427387904 {
		goto g
	}
	s = n
h:
	T = base.B2i32(k&-2305843009213693953 == 4611686018427387904)
	if k&-2305843009213693953 == 4611686018427387904 {
		goto i
	}
	o = s
j:
	if o == 0 {
		e = g
		goto b
	}
	if h&-2305843009213693953 == 4611686018427387904 {
		goto k
	}
	t = 0
l:
	if k&-2305843009213693953 == 4611686018427387904 {
		goto m
	}
	d = t
n:
	if d == 0 {
		e = g
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 116, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 16 {
		e = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = Fn12335(m, Y, c+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = o
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = Fn12335(m, ab, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l1)))
	if d == f {
		goto o
	}
	w = 736
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+w)), 0, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ag
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == 0 {
		goto q
	}
	ai = Fn26549(m, x, c+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		e = 1
		goto b
	}
q:
	ak = 1
	*B(p.Add(a, u(l2))) = b(ak)
	e = 0
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	r = f
	goto d
e:
	n = g
	goto f
g:
	s = l
	goto h
i:
	o = n
	goto j
k:
	t = f
	goto l
m:
	d = l
	goto n
o:
	w = 672
	goto p
}
func Fn26691(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, n, O, P, w, Q, R, S, T, x, U, y, l, V, W i
	var X, Y, Z, aa, e, ab, ac, z, ad, A, C, ae, af, c, g, ag i
	var o, ah, ai, aj, ak, al, am, q, an, f, d, ao, r, ap, aq, ar i
	var as, s, D, at, E, F, au, av, t i
	var G, K j
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9076, 4)))
	if L != 1 {
		goto d
	}
	N = *I(p.Add(a, v(u(l0))+1024))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 932, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	w = m.T0[P].(func(*base.Module, i, i) i)(m, n, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if w != 0 {
		goto f
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 10, 1))) = b(R)
a:
	al = *I(p.Add(a, v(u(l0))+v(k[14])))
	if al != 1 {
		goto d
	}
	am = *I(p.Add(a, v(u(l0))+1024))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 932, 4)))
	if q == 0 {
		goto d
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if an == 1 {
		f = 0
		*B(p.Add(a, v(u(q))+11)) = b(f)
		d = *I(p.Add(a, v(u(l0))+v(k[15])))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))) = b(f)
		K = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = K
		*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = K
		*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = f
		*I(p.Add(a, v(u(d))+600)) = f
		*I(p.Add(a, v(u(d))+588)) = f
		*I(p.Add(a, v(u(d))+72)) = f
		*H(p.Add(a, v(u(d))+68)) = h(f)
		ao = *I(p.Add(a, v(u(l0))+v(k[15])))
		r = 13775
		ap = *I(p.Add(a, v(u(l0))+1756))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
		ar = Fn11504(m, aq, r)
		a = m.M
		as = Fn26974(m, r)
		a = m.M
		Fn25213(m, ao, r, ar, as)
		a = m.M
		return 1
	}
d:
	s = 0
	D = *I(p.Add(a, v(u(l0))+1024))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 932, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	if E == s {
		t = s
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 388, 4)))
	if F == 0 {
		t = s
		goto e
	}
	au = m.T0[F].(func(*base.Module, i, i) i)(m, l0, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	t = au
e:
	return t
f:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 10, 1))))
	if S != 1 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+1640))
	if T != 1 {
		goto g
	}
	x = 0
	U = *I(p.Add(a, v(u(l0))+1024))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if y == 1 {
		e = x
		goto b
	}
	if y == 6 {
		e = x
		goto b
	}
g:
	l = 0
	V = *I(p.Add(a, v(u(l0))+v(k[14])))
	if V == l {
		e = l
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+1912))
	if W == 0 {
		e = l
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+64))
	if X != 0 {
		e = l
		goto b
	}
	Y = i(*B(p.Add(a, v(u(l0))+1442)))
	if Y&24 == 0 {
		goto h
	}
	Z = *I(p.Add(a, v(u(l0))+1024))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aa != 1 {
		e = l
		goto b
	}
h:
	e = 1
b:
	if e == 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+1024))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 1))))
	if ac != 0 {
		goto i
	}
	z = Fn14657(m, l0, w, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if z == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	if A == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 432, 4)))
	if C == 0 {
		goto a
	}
	ae = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae == 0 {
		goto a
	}
i:
	c = *I(p.Add(a, v(u(l0))+v(k[15])))
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = G
	g = 0
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*H(p.Add(a, v(u(c))+68)) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+600)) = g
	*I(p.Add(a, v(u(c))+588)) = g
	*I(p.Add(a, v(u(c))+72)) = g
	ag = *I(p.Add(a, v(u(l0))+v(k[15])))
	o = 13359
	ah = *I(p.Add(a, v(u(l0))+1756))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 52, 4)))
	aj = Fn11504(m, ai, o)
	a = m.M
	ak = Fn26974(m, o)
	a = m.M
	Fn25213(m, ag, o, aj, ak)
	a = m.M
	return 1
c:
	return 0
}
func Fn27311(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, l, C, n, e, o, f, D, E, F, G, H, c, q, g i
	var J, h, r, s, K, t, w, d, L, N, O, P, Q, x, R, S i
	var T, U, y, V, W, X, Y, Z, aa, z, A, ab, ac, ad i
	_ = X
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 4)))
	if j == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+48)) = l
	r = l
	s = j
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	t = K
	w = r
g:
	d = Fn14665(m, b, 0, w, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	if d != 0 {
		goto h
	}
	return 1
e:
	if l3 != 0 {
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if C&1 != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if n == 512 {
		goto b
	}
	if n == 1024 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+1904))
	if e == 1 {
		goto i
	}
	o = e
j:
	if l4 != 0 {
		goto k
	}
	f = e
l:
	if f != 0 {
		goto m
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 4)))
	if D != 0 {
		goto b
	}
m:
	if l2&8 != 0 {
		goto d
	}
	E = i(*B(p.Add(a, v(u(l0))+1720)))
	if E&1 == 0 {
		goto d
	}
b:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17818896, 4)))
	c = F
c:
	q = 0
	g = Fn14662(m, q, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+320)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+48)) = h
	if g == 0 {
		t = q
		w = h
		goto g
	}
	r = h
	s = g
	goto f
d:
	switch f {
	case 0:
		goto n
	case 1:
		goto o
	default:
		c = 0
		goto c
	}
i:
	o = 0
	goto j
k:
	f = o
	goto l
n:
	H = *I(p.Add(a, k[16]))
	c = H
	goto c
o:
	G = *I(p.Add(a, k[17]))
	c = G
	goto c
a:
	return 0
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	*I(p.Add(a, v(u(b))+336)) = N + 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	m.T0[P].(func(*base.Module, i, i, i))(m, d, l1, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 620, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, x, b+528)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	y = *I(p.Add(a, v(u(l1))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 1
p:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 97, 1))))
	if aa != 0 {
		goto q
	}
	z = 8988
r:
	A = l0 + z
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1812, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1820, 4))) = l1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ac = Fn20586(m, ab, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+1816)) = ac
	return 0
q:
	z = 9000
	goto r
}
func Fn27442(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var g, K, e, c, b, n, L, N, O, P, Q, R, h, o, q, d i
	var S, f, T, U, V, W, X, Y, Z, aa, ab, ac, r, s, ad, ae i
	var af, k, t, ag, w, x, y, ah, ai, aj, ak, z, A, C, al, D i
	var E, am, an, F, G, l i
	var ao, ap j
	g = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	if l0 == g {
		l = g
		goto e
	}
	c = l0
f:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if ao&l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 380, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O == 0 {
		h = 0
		goto g
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 444, 4)))
	h = base.B2i32(R != 64)
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1800, 4)))
	if o != 0 {
		goto h
	}
	if h == 0 {
		goto b
	}
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if q == 0 {
		goto b
	}
	d = q
i:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	if ap&l1 == 0 {
		goto a
	}
	S = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S != T {
		goto a
	}
	if o == 0 {
		goto j
	}
	U = *I(p.Add(a, v(u(b))+344))
	V = Fn26230(m, b, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 344, 4)))
	Y = Fn26230(m, f, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto d
	}
j:
	if h == 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+160))
	ab = *I(p.Add(a, u(b)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 444, 4)))
	r = aa + ac*112
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if s == 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	ae = *I(p.Add(a, v(u(b))+344))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	k = ad + 16
	t = s * 24
k:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	w = ag + -1
	x = i(1) << (uint(w&7) % 32)
	y = i(u(w) >> 3)
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+y)), 0, 1))))
	if x&ah != 0 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 344, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+y)), 0, 1))))
	if x&ak != 0 {
		goto d
	}
	z = t + -24
	if z == 0 {
		goto a
	}
	k = k + 24
	t = z
	goto k
e:
	m.G0 = e + 16
	return l
l:
	l = g
	goto e
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if G != 0 {
		c = G
		goto f
	}
	goto l
c:
	return 0
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4)))
	if F != 0 {
		d = F
		goto i
	}
	goto b
d:
	A = *I(p.Add(a, v(u(c))+192))
	if A != 0 {
		goto m
	}
	C = c
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	if D != 0 {
		goto o
	}
	E = d
p:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = am
	*I(p.Add(a, u(e))) = al
	Fn52178(m, 1706, 0, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	l = 1
	goto e
m:
	C = A
	goto n
o:
	E = D
	goto p
}
func Fn29071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, e, o, g, c, q, h, d, r, s, t, w, x, y, z i
	var A, B, C, D, E, F, k, G, H, J, K, L, l, N, O, P i
	var Q, f, R, T i
	var U, V, W j
	_, _ = P, R
	n = m.G0
	b = n - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(b))+60)) = e
	base.MemoryFill(m, b+64, i(0), i(40))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, v(u(b))+104)) = o
	*I(p.Add(a, v(u(e))+184)) = b + 60
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn11138(m, b+48, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn11138(m, b+36, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = Fn47012(m, e, c, d, b+108)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(a, u(d)))
	Fn9058(m, D)
	a = m.M
f:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(c)))
	Fn9058(m, F)
	a = m.M
g:
	if s != 0 {
		f = 1
		goto b
	}
	k = *I(p.Add(a, v(u(b))+108))
	if k != 0 {
		goto h
	}
	*I(p.Add(a, u(b))) = h
	Fn52178(m, 1539, 0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 1
b:
	R = Fn46843(m, b+60)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	m.G0 = b + 112
	return f
a:
	O = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn46843(m, b+60)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
d:
	return 0
c:
	z = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto i
	}
	B = *I(p.Add(a, u(c)))
	Fn9058(m, B)
	a = m.M
i:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	w = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < x {
		goto j
	}
	y = *I(p.Add(a, u(d)))
	Fn9058(m, y)
	a = m.M
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto c
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l3, l0, k, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	if K == l {
		f = l
		goto b
	}
	*I(p.Add(a, v(u(b))+20)) = 110121
	*I(p.Add(a, v(u(b))+16)) = 305464
	Fn52178(m, 1728, 0, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 1
	goto b
}
func Fn29098(m *base.Module, l0 int32) {
	a := m.M
	var G, c, b, H, K, e, x, L, f, y, N, g, z, d, A, h i
	var C, l, O, n, o, P, q, r, Q, R, S, T, U, V, W, X i
	var Y, s, D, t, w, Z, aa, ab, E, ac, F i
	var ad j
	_, _, _ = S, V, X
	G = m.G0
	c = G - 32
	m.G0 = c
	b = Fn9626(m, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	x = Fn64572(m, K, 65536, e, e)
	a = m.M
	if x == e {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 3
c:
	L = *I(p.Add(a, u(b)))
	f = 0
	y = Fn64572(m, L, 2, f, f)
	a = m.M
	if y == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 10043
d:
	N = *I(p.Add(a, u(b)))
	g = 0
	z = Fn64572(m, N, 128, g, g)
	a = m.M
	if z == g {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 481
e:
	d = 31
f:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 1))))
	if A == 47 {
		goto b
	}
	if A == 92 {
		goto b
	}
	h = -1
	C = d + h
	if C != h {
		d = C
		goto f
	}
	l = h
g:
	O = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, O, 64, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 30 - l
	*I(p.Add(a, u(o))) = l + 514083
h:
	P = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, P, 256, q, q)
	a = m.M
	if r == q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 11
	*I(p.Add(a, u(r))) = 372283
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	R = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = (Q - R) >> 2
	S = Fn9627(m, b, 10043, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	X = Fn9629(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+80))
	D = *I(p.Add(a, v(u(l0))+84))
	if s == D {
		F = s
		goto k
	}
	t = s
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto m
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	E = t + 4
	if E != D {
		t = E
		goto l
	}
	ac = *I(p.Add(a, v(u(l0))+80))
	F = ac
k:
	*I(p.Add(a, v(u(l0))+84)) = F
	m.G0 = c + 32
	return
a:
	return
b:
	l = d
	goto g
j:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn9629(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
}
func Fn30429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, b, j, k, l, n, o, q, r, s, t, w, x, d i
	var y, z, A, B, C, D, E, F, G, H, J, e, K, L, N, O i
	var P, Q, R, S, T, U, V, f, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	c = h
c:
	if c == g {
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l + -1 {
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
	default:
	}
b:
	c = c + 4
	goto c
d:
	return
e:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, l1, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	f = 0
l:
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 44, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if u(Y) <= u(f) {
		goto b
	}
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 68, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, b, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 4)))
	m.T0[af].(func(*base.Module, i, i))(m, l3, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = f + 1
	goto l
i:
	e = 0
m:
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u(N) <= u(e) {
		goto b
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l2, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = e + 1
	goto m
h:
	d = 0
n:
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u(A) <= u(d) {
		goto b
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 68, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, b, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i))(m, l1, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = d + 1
	goto n
k:
	Fn30429(m, b, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, l3, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l2, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
}
func Fn30430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, b, j, k, l, n, o, q, r, s, t, w, x, d i
	var y, z, A, B, C, D, E, F, G, H, J, e, K, L, N, O i
	var P, Q, R, S, T, U, V, f, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	c = h
c:
	if c == g {
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l + -1 {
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
	default:
	}
b:
	c = c + 4
	goto c
d:
	return
e:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, l1, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	f = 0
l:
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 44, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if u(Y) <= u(f) {
		goto b
	}
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 68, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, b, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 4)))
	m.T0[af].(func(*base.Module, i, i))(m, l3, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = f + 1
	goto l
i:
	e = 0
m:
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u(N) <= u(e) {
		goto b
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l2, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = e + 1
	goto m
h:
	d = 0
n:
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u(A) <= u(d) {
		goto b
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 68, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, b, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i))(m, l1, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = d + 1
	goto n
k:
	Fn30430(m, b, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, l3, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l2, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
}
func Fn30881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aM
	d = l2 + 64
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 56
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn30960(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = P
	*I(p.Add(a, v(u(l2))+40)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+28)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 80
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn30961(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn30961(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn29558(m, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 40
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn30961(m, l5)
	a = m.M
	s = Fn29558(m, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = w
	*B(p.Add(a, v(u(l2))+28)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+40)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn29558(m, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn30962(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn29558(m, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 40
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = Y
	*I(p.Add(a, v(u(l2))+40)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn32931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aM
	d = l2 + 64
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 56
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn32994(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = P
	*I(p.Add(a, v(u(l2))+40)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+28)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 80
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn32995(m, l5)
	a = m.M
	am = Fn30039(m, l5, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn32995(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30039(m, l5, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 40
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn32995(m, l5)
	a = m.M
	s = Fn30039(m, l5, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = w
	*B(p.Add(a, v(u(l2))+28)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+40)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn30039(m, l5, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+16))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn32996(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn30039(m, l5, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+16))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn30039(m, l5, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 40
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = Y
	*I(p.Add(a, v(u(l2))+40)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn35165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, k, n, o, t, w, x, d, l, q, r, y, e, z, A i
	var C, f, D, E i
	var g, h j
	s = m.G0
	c = s - 128
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k != n {
		goto d
	}
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = g
	*J(p.Add(a, v(u(c))+80)) = g
	*I(p.Add(a, v(u(c))+64)) = 10841228
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = g
	*J(p.Add(a, v(u(c))+104)) = g
	o = 10841320
	*I(p.Add(a, v(u(c))+72)) = o
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(t)
	*I(p.Add(a, v(u(c))+96)) = o
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = w
e:
	if d == x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l == q {
		goto b
	}
	h = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = h
	*J(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+8)) = 10841228
	*J(p.Add(a, v(u(c))+56)) = h
	*J(p.Add(a, v(u(c))+48)) = h
	r = 10841320
	*I(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+40)) = r
	Fn35150(m, l, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = l + 24
g:
	if e == q {
		goto h
	}
	Fn35164(m, c+8, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = e + 24
	goto g
c:
	m.G0 = c + 128
	return
f:
	Fn35167(m, c+64, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
d:
	Fn35150(m, k, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = k + 24
i:
	if f == n {
		goto c
	}
	Fn35164(m, l1, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = f + 24
	goto i
b:
	d = d + 24
	goto e
a:
	return
h:
	Fn35166(m, c+64, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn35406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aM
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn29563(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+20)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn35447(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn35447(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn29558(m, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn35447(m, l5)
	a = m.M
	s = Fn29558(m, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn29558(m, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35448(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn29558(m, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn35801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aM
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn30044(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+20)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn35836(m, l5)
	a = m.M
	am = Fn30039(m, l5, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn35836(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30039(m, l5, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn35836(m, l5)
	a = m.M
	s = Fn30039(m, l5, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn30039(m, l5, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+16))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35837(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn30039(m, l5, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+16))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn30039(m, l5, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn38090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aM
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn29563(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+20)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn35447(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn35447(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn29558(m, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn35447(m, l5)
	a = m.M
	s = Fn29558(m, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn29558(m, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35448(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn29558(m, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn38399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aM
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn30044(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+20)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn35836(m, l5)
	a = m.M
	am = Fn30039(m, l5, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn35836(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30039(m, l5, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn35836(m, l5)
	a = m.M
	s = Fn30039(m, l5, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn30039(m, l5, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+16))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35837(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn30039(m, l5, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+16))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn30039(m, l5, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn38687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aM
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn29563(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+20)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn35447(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn35447(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn29558(m, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn35447(m, l5)
	a = m.M
	s = Fn29558(m, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn29558(m, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35448(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn29558(m, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn38930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, G, r, e i
	var h, H, ag, ah, ai, s, t, K, L, N, O, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, f, k, l, P, at, w, Q, R, S, au, n i
	var T, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI i
	var aJ, aK, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aL, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = au
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aM
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	E = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aU
	F = 8
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aV
b:
	d = d + 64
	g = g + 4
	goto g
m:
	G = Fn30044(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto c
	}
	f = h
	k = h
	l = h
o:
	if f != 1 {
		goto d
	}
	if k&e != -1 {
		goto d
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	at = 1
	*B(p.Add(a, v(u(l2))+20)) = b(at)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto b
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	aO = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aP
	goto b
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	al = Fn35836(m, l5)
	a = m.M
	am = Fn30039(m, l5, aj, ak, al)
	a = m.M
	an = *I(p.Add(a, v(u(l5))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = Fn35836(m, l5)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30039(m, l5, ao, ap, ar)
	a = m.M
	f = am
	k = s
	l = as
	goto o
c:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ai = Fn35836(m, l5)
	a = m.M
	s = Fn30039(m, l5, ag, ah, ai)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto c
d:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	au = base.B2i32(e != f)
	if e != f {
		goto e
	}
	if e != k {
		goto e
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if r|base.B2i32(l*e != -1) != 0 {
		o = n
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = Fn30039(m, l5, av, aw, ay)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+16))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35837(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn30039(m, l5, aB, aC, aE)
	a = m.M
	if az*aF != 1 {
		o = n
		goto f
	}
	U = *I(p.Add(a, v(u(l5))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+16))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn30039(m, l5, aG, aH, aJ)
	a = m.M
	if aK*l == -1 {
		goto u
	}
	V = n
v:
	o = V
f:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
e:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn39838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, c, r, H, K, e, L, N, O, P, s, t, f, Q, d i
	var R, S, w, T, U, V, g, W, x, y, z, h, q, X, Y i
	var k, Z, aa, ab, ac, l, n, ad, ae, af, ag, A, C, o, ah, ai j
	var aj, ak, D, E j
	F = 0
	G = m.G0
	c = G - 112
	m.G0 = c
	k = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = k
	*J(p.Add(a, v(u(c))+64)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = k
	*J(p.Add(a, v(u(c))+88)) = k
	r = 10841320
	*I(p.Add(a, v(u(c))+56)) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(F)
	*I(p.Add(a, v(u(c))+80)) = r
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = H
	for {
		if e != K {
			N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
			if N != O {
				s = 0
			} else {
				P = Fn31106(m, e+28)
				a = m.M
				s = P
			}
			if s != 0 {
			} else {
				l = 9221120237041090560
				*J(p.Add(a, v(u(c))+24)) = l
				*J(p.Add(a, v(u(c))+16)) = l
				*J(p.Add(a, v(u(c))+48)) = l
				*J(p.Add(a, v(u(c))+40)) = l
				t = 10841320
				*I(p.Add(a, v(u(c))+8)) = t
				*I(p.Add(a, v(u(c))+32)) = t
				f = c + 8
				Q = m.G0
				d = Q - 112
				m.G0 = d
				R = *I(p.Add(a, v(u(e))+8))
				S = *I(p.Add(a, v(u(e))+12))
				if R != S {
					Fn31838(m, e+4, f)
					a = m.M
				} else {
					n = 9221120237041090560
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = n
					*J(p.Add(a, v(u(d))+56)) = n
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = n
					*J(p.Add(a, v(u(d))+80)) = n
					w = 10841320
					*I(p.Add(a, v(u(d))+48)) = w
					T = 0
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 1))) = b(T)
					*I(p.Add(a, v(u(d))+72)) = w
					U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
					V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
					g = U
					for {
						if g != V {
							x = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
							y = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
							if x == y {
							} else {
								o = 9221120237041090560
								*J(p.Add(a, v(u(d))+16)) = o
								*J(p.Add(a, v(u(d))+8)) = o
								*J(p.Add(a, v(u(d))+40)) = o
								*J(p.Add(a, v(u(d))+32)) = o
								z = 10841320
								*I(p.Add(a, u(d))) = z
								*I(p.Add(a, v(u(d))+24)) = z
								*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = y
								*I(p.Add(a, v(u(d))+104)) = x
								Fn37342(m, d+104, d)
								a = m.M
								Fn37343(m, d+48, d)
								a = m.M
							}
							g = g + 24
							continue
						}
						break
						break
					}
					W = i(*B(p.Add(a, v(u(d))+96)))
					if W != 1 {
						A = -4503599627370497
						*J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = A
						C = 9218868437227405311
						*J(p.Add(a, v(u(f))+8)) = C
						*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = A
						*J(p.Add(a, v(u(f))+16)) = C
					} else {
						ad = *J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ad
						ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ae
						af = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = af
						ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ag
					}
				}
				m.G0 = d + 112
				h = c + 56
				q = c + 8
				X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 1))))
				if X != 0 {
					Fn30839(m, h, q)
					a = m.M
				} else {
					ah = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
					*J(p.Add(a, v(u(h))+8)) = ah
					ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ai
					aj = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
					*J(p.Add(a, v(u(h))+32)) = aj
					ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = ak
					Y = 1
					*B(p.Add(a, v(u(h))+48)) = b(Y)
				}
			}
			e = e + 44
			continue
		}
		break
		break
	}
	L = i(*B(p.Add(a, v(u(c))+104)))
	if L != 1 {
		D = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = D
		E = 9218868437227405311
		*J(p.Add(a, v(u(l1))+8)) = E
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = D
		*J(p.Add(a, v(u(l1))+16)) = E
	} else {
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = Z
		aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = aa
		ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = ab
		ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = ac
	}
	m.G0 = c + 112
	return
}
func Fn40147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var I, b, q, r, y, K, g, s, L, t, z i
	var k j
	var N, l, A, O, P, c, w, B, Q, R, n, o, S, T, U, V d
	var e, f, W, X, Y, Z, h, aa, C, E, F, ab, x, G, H d
	I = m.G0
	b = I - 96
	m.G0 = b
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = k
	q = b + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 4607182418800017408
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, v(u(b))+40)) = N
	r = 0
	l = d(-1)
	A = d(0)
d:
	Fn40089(m, b, l0, l1, b+40, l8, l6)
	a = m.M
	base.MemoryCopy(m, b+56, b, i(40))
	y = b + 56
	Fn30096(m, b, y, q, l2, l3, l6)
	a = m.M
	O = *D(p.Add(a, v(u(b))+8))
	Fn40153(m, b, y, q, l4, l5, l6)
	a = m.M
	P = *D(p.Add(a, v(u(b))+8))
	c = base.F64_sub(P, O)
	*D(p.Add(a, v(u(b))+48)) = c
	w = *D(p.Add(a, u(b)))
	B = *D(p.Add(a, v(u(b))+24))
	if base.F64_eq(B, d(0)) != 0 {
		x = A
		G = c
		goto e
	}
	Q = *D(p.Add(a, v(u(b))+32))
	K = m.G0
	g = K - 16
	m.G0 = g
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto f
	}
	if u(s) < 1045430272 {
		e = c
		goto a
	}
	R = Fn11985(m, c, d(0), 0)
	a = m.M
	e = R
a:
	m.G0 = g + 16
	*D(p.Add(a, u(b))) = base.F64_mul(e, base.F64_div(Q, B))
	t = b + 48
	f = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if base.F64_lt(f, d(-3.9269908169872414)) == 0 {
		goto g
	}
	h = base.F64_add(f, d(4.71238898038469))
b:
	aa = *D(p.Add(a, v(u(b))+40))
	C = *D(p.Add(a, u(b)))
	E = d(0)
	if base.F64_ne(C, E) != 0 {
		goto h
	}
	F = E
i:
	*D(p.Add(a, v(u(b))+40)) = base.F64_sub(aa, F)
	ab = *D(p.Add(a, v(u(b))+48))
	x = h
	G = ab
e:
	z = base.F64_eq(l, d(-1)) | base.F64_gt(l, w)
	if z != 0 {
		goto j
	}
	H = l
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8))) = H
	if z == 0 {
		goto c
	}
	if base.F64_eq(G, d(1.5707963267948966)) != 0 {
		goto c
	}
	if base.F64_eq(x, d(0)) != 0 {
		goto c
	}
	if u(r) < 100 {
		r = r + 1
		l = w
		A = x
		goto d
	}
c:
	m.G0 = b + 96
	return
f:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(c, c)
		goto a
	}
	L = Fn11984(m, c, g)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	o = *D(p.Add(a, u(g)))
	switch L & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	S = Fn11985(m, o, n, 1)
	a = m.M
	e = S
	goto a
n:
	V = Fn11982(m, o, n)
	a = m.M
	e = base.F64_neg(V)
	goto a
m:
	U = Fn11985(m, o, n, 1)
	a = m.M
	e = base.F64_neg(U)
	goto a
l:
	T = Fn11982(m, o, n)
	a = m.M
	e = T
	goto a
g:
	if base.F64_gt(f, d(3.9269908169872414)) != 0 {
		W = *D(p.Add(a, u(b)))
		*D(p.Add(a, u(b))) = base.F64_neg(W)
		X = *D(p.Add(a, u(t)))
		h = base.F64_sub(d(4.71238898038469), X)
		goto b
	}
	if base.F64_lt(f, d(0)) == 0 {
		goto o
	}
	if base.F64_gt(f, d(-2.356194490192345)) != 0 {
		Y = *D(p.Add(a, u(b)))
		*D(p.Add(a, u(b))) = base.F64_neg(Y)
		Z = *D(p.Add(a, u(t)))
		h = base.F64_sub(d(-1.5707963267948966), Z)
		goto b
	}
o:
	h = base.F64_add(f, d(-1.5707963267948966))
	goto b
h:
	F = base.F64_div(h, C)
	goto i
j:
	H = w
	goto k
}
func Fn41576(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, k, c, l, n, o, q, r, s, t, w, x, y, z, A, C i
	var E, F, G, H, e, K, L, N, O, P, Q, R, S, T, U, V i
	var f, W, X, Y, h i
	var Z, aa d
	var ab j
	_ = R
	g = l3
	k = m.G0
	c = k - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(r)
b:
	h = 0
g:
	m.G0 = c + 48
	return h
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = O
	if f == 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
a:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto j
	}
	m.ExcPending = 1
	goto c
f:
	if l0 == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	Z = m.T0[z].(func(*base.Module, i) d)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 120, 4)))
	aa = m.T0[E].(func(*base.Module, i) d)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aa
	*D(p.Add(a, v(u(c))+32)) = Z
	*B(p.Add(a, v(u(c))+24)) = b(g)
	*D(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+8)) = 10891172
	G = Fn41568(m, c+8, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G
	if e == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	goto b
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 4708583521799411664
	*J(p.Add(a, v(u(c))+32)) = 4708606483430899712
	*B(p.Add(a, v(u(c))+24)) = b(g)
	*D(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+8)) = 10891172
	O = Fn41568(m, c+8, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
d:
	return 0
j:
	m.G0 = c
	R = Fn9042(m, i(ab))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	Fn25233(m, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	h = 1
	goto g
}
func Fn42206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, a3, g, a4, Y, aB, aC, Z, aa, aD, ab, aE, ac, a5, aF, a6 d
	var h, a7, H, I, a8, a9, ba, bb, l, bc, K, L, bd, be, bf, bg d
	var n, bh, N, O, bi, bj, bk, bl, o, k, bm, P, Q, bn, bo, bp d
	var bq, c, q, t, br, bs, bt, w, bu, ad, e, bv, bw, bx, by, x d
	var ae, bz, af, ag, bA, bB, bC, bD, bE, y, bF, ah, f, bG, bH, bI d
	var ai, R, aj, aG, ak, aH, aI, aJ, aK, aL, aM, bJ, r, al, s, am d
	var aN, an, aO, ao, bK, aP, aQ, bL, bM, aR, bN, bO, bP, aS d
	var bQ, b, aT, S, ap, bR, z, aq, bS, bT, A, ar, bU, bV, B, as i
	var bW, bX, C, at, bY, bZ, au, aU, aV, T, E, U, b0, F, av, b1 i
	var b2, aw, aW, aX, V, G, W, aY, aZ, a0, X, ax i
	var a1, ay, a2, az j
	aA = d(0)
	bQ = m.G0
	b = bQ - 48
	m.G0 = b
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = a3
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	aT = l0 + 64
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 40, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	aB = base.F64_add(Y, Y)
	aC = Fn11986(m, aB)
	a = m.M
	ap = 32
	aa = a4
	ab = aA
	ac = aA
	S = ap
	Z = aa
	aD = ab
	aE = ac
k:
	if S == -8 {
		goto l
	}
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aT+S)), 0, 8)))
	aF = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(aC, aC), Z), aE), a5)
	ap = S + -8
	aa = aF
	ab = aF
	ac = Z
	S = ap
	Z = aa
	aD = ab
	aE = ac
	goto k
m:
	bR = m.G0
	z = bR - 16
	m.G0 = z
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto n
	}
	if u(aq) < 1044816030 {
		l = d(1)
		goto c
	}
	a7 = Fn11982(m, h, d(0))
	a = m.M
	l = a7
c:
	m.G0 = z + 16
	bT = m.G0
	A = bT - 16
	m.G0 = A
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto o
	}
	if u(ar) < 1045430272 {
		n = g
		goto d
	}
	bc = Fn11985(m, g, d(0), 0)
	a = m.M
	n = bc
d:
	m.G0 = A + 16
	bV = m.G0
	B = bV - 16
	m.G0 = B
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto p
	}
	if u(as) < 1044816030 {
		o = d(1)
		goto e
	}
	bh = Fn11982(m, g, d(0))
	a = m.M
	o = bh
e:
	m.G0 = B + 16
	k = base.F64_mul(n, l)
	bX = m.G0
	C = bX - 16
	m.G0 = C
	at = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(at) {
		goto q
	}
	if u(at) < 1045430272 {
		c = h
		goto f
	}
	bm = Fn11985(m, h, d(0), 0)
	a = m.M
	c = bm
f:
	m.G0 = C + 16
	q = base.F64_mul(o, l)
	t = Fn33775(m, c, q)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto h
	}
	if base.F64_eq(t, t)&base.F64_eq(k, k) != 0 {
		goto r
	}
	e = base.F64_add(k, t)
a:
	b0 = m.G0
	F = b0 - 16
	m.G0 = F
	av = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(av) {
		goto s
	}
	if u(av) < 1044381696 {
		x = e
		goto g
	}
	bv = Fn11988(m, e, d(0), 0)
	a = m.M
	x = bv
g:
	m.G0 = F + 16
	ae = base.F64_abs(x)
	bz = Fn33775(m, d(1), ae)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto h
	}
	af = d(1)
	ag = base.F64_mul(ae, base.F64_add(base.F64_div(ae, base.F64_add(bz, af)), af))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_add(ag, af)
	bA = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, v(u(b))+32)) = base.F64_add(bA, d(-1))
	bB = *D(p.Add(a, v(u(b))+32))
	if base.F64_eq(q, q)&base.F64_eq(c, c) != 0 {
		goto t
	}
	f = base.F64_add(c, q)
b:
	if base.F64_eq(bB, d(0)) != 0 {
		ai = ag
		goto u
	}
	bG = *D(p.Add(a, v(u(b))+40))
	bH = Fn9283(m, bG)
	a = m.M
	bI = *D(p.Add(a, v(u(b))+32))
	ai = base.F64_div(base.F64_mul(ag, bH), bI)
u:
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(f, f)
	if base.F64_lt(x, d(0)) != 0 {
		goto v
	}
	R = ai
w:
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(R, R)
	aY = l0 + 160
	aZ = b + 40
	a0 = 32
	aj = d(0)
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	ak = Fn11986(m, aG)
	a = m.M
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	aI = Fn41795(m, aH)
	a = m.M
	aJ = base.F64_mul(base.F64_add(ak, ak), aI)
	aK = Fn11987(m, aG)
	a = m.M
	aL = Fn41796(m, aH)
	a = m.M
	aM = base.F64_mul(base.F64_mul(aK, d(-2)), aL)
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 8)))
	ax = a0
	al = bJ
	am = aj
	an = aj
	ao = aj
	X = ax
	r = al
	s = am
	aN = an
	aO = ao
x:
	if X == -8 {
		goto y
	}
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(aY+X)), 0, 8)))
	ax = X + -8
	al = base.F64_add(base.F64_add(base.F64_mul(base.F64_neg(aM), s), base.F64_sub(base.F64_mul(aJ, r), aO)), bK)
	am = base.F64_add(base.F64_sub(base.F64_mul(aM, r), aN), base.F64_mul(aJ, s))
	an = s
	ao = r
	X = ax
	r = al
	s = am
	aN = an
	aO = ao
	goto x
l:
	a6 = Fn11987(m, aB)
	a = m.M
	h = base.F64_add(base.F64_mul(aD, a6), Y)
	goto m
n:
	if !(u(aq) < 2146435072) {
		l = base.F64_sub(h, h)
		goto c
	}
	bS = Fn11984(m, h, z)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	I = *D(p.Add(a, u(z)))
	switch bS & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	a8 = Fn11982(m, I, H)
	a = m.M
	l = a8
	goto c
B:
	bb = Fn11985(m, I, H, 1)
	a = m.M
	l = bb
	goto c
A:
	ba = Fn11982(m, I, H)
	a = m.M
	l = base.F64_neg(ba)
	goto c
z:
	a9 = Fn11985(m, I, H, 1)
	a = m.M
	l = base.F64_neg(a9)
	goto c
o:
	if !(u(ar) < 2146435072) {
		n = base.F64_sub(g, g)
		goto d
	}
	bU = Fn11984(m, g, A)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	L = *D(p.Add(a, u(A)))
	switch bU & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	bd = Fn11985(m, L, K, 1)
	a = m.M
	n = bd
	goto d
E:
	bg = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(bg)
	goto d
D:
	bf = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(bf)
	goto d
C:
	be = Fn11982(m, L, K)
	a = m.M
	n = be
	goto d
p:
	if !(u(as) < 2146435072) {
		o = base.F64_sub(g, g)
		goto e
	}
	bW = Fn11984(m, g, B)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	O = *D(p.Add(a, u(B)))
	switch bW & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	bi = Fn11982(m, O, N)
	a = m.M
	o = bi
	goto e
H:
	bl = Fn11985(m, O, N, 1)
	a = m.M
	o = bl
	goto e
G:
	bk = Fn11982(m, O, N)
	a = m.M
	o = base.F64_neg(bk)
	goto e
F:
	bj = Fn11985(m, O, N, 1)
	a = m.M
	o = base.F64_neg(bj)
	goto e
q:
	if !(u(at) < 2146435072) {
		c = base.F64_sub(h, h)
		goto f
	}
	bY = Fn11984(m, h, C)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	Q = *D(p.Add(a, u(C)))
	switch bY & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	bn = Fn11985(m, Q, P, 1)
	a = m.M
	c = bn
	goto f
K:
	bq = Fn11982(m, Q, P)
	a = m.M
	c = base.F64_neg(bq)
	goto f
J:
	bp = Fn11985(m, Q, P, 1)
	a = m.M
	c = base.F64_neg(bp)
	goto f
I:
	bo = Fn11982(m, Q, P)
	a = m.M
	c = bo
	goto f
h:
	return
r:
	a1 = base.I64_reinterpret_f64(t)
	au = base.I32_wrap_i64(j(v(a1) >> 32))
	aU = base.I32_wrap_i64(a1)
	if au+-1072693248|aU == 0 {
		br = Fn11980(m, k)
		a = m.M
		e = br
		goto a
	}
	aV = i(u(au)>>30) & 2
	ay = base.I64_reinterpret_f64(k)
	T = aV | base.I32_wrap_i64(j(v(ay)>>63))
	E = base.I32_wrap_i64(j(v(ay)>>32)) & 2147483647
	if E|base.I32_wrap_i64(ay) != 0 {
		goto L
	}
	switch T {
	default:
		ad = k
	case 2:
		goto M
	case 3:
		goto N
	}
i:
	e = ad
	goto a
L:
	U = au & 2147483647
	if U|aU != 0 {
		goto O
	}
	e = base.F64_copysign(d(1.5707963267948966), k)
	goto a
N:
	e = d(-3.141592653589793)
	goto a
M:
	e = d(3.141592653589793)
	goto a
O:
	if U != 2146435072 {
		goto P
	}
	if E == 2146435072 {
		bs = *D(p.Add(a, base.MemoryEA(m, v(u(T<<3)), 9826144, 8)))
		e = bs
		goto a
	}
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(T<<3)), 9826176, 8)))
	ad = bu
	goto i
P:
	if E == 2146435072 {
		goto Q
	}
	if u(E) <= u(U+67108864) {
		goto R
	}
Q:
	e = base.F64_copysign(d(1.5707963267948966), k)
	goto a
R:
	if aV == 0 {
		goto S
	}
	if u(E+67108864) < u(U) {
		w = d(0)
		goto T
	}
S:
	bt = Fn11980(m, base.F64_abs(base.F64_div(k, t)))
	a = m.M
	w = bt
T:
	switch T {
	default:
		ad = w
		goto i
	case 1:
		goto U
	case 2:
		goto V
	case 3:
	}
	e = base.F64_add(base.F64_add(w, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
V:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(w, d(-1.2246467991473532e-16)))
	goto a
U:
	e = base.F64_neg(w)
	goto a
s:
	if !(u(av) < 2146435072) {
		x = base.F64_sub(e, e)
		goto g
	}
	b1 = Fn11984(m, e, F)
	a = m.M
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	by = Fn11988(m, bw, bx, b1&1)
	a = m.M
	x = by
	goto g
t:
	a2 = base.I64_reinterpret_f64(q)
	aw = base.I32_wrap_i64(j(v(a2) >> 32))
	aW = base.I32_wrap_i64(a2)
	if aw+-1072693248|aW == 0 {
		bC = Fn11980(m, c)
		a = m.M
		f = bC
		goto b
	}
	aX = i(u(aw)>>30) & 2
	az = base.I64_reinterpret_f64(c)
	V = aX | base.I32_wrap_i64(j(v(az)>>63))
	G = base.I32_wrap_i64(j(v(az)>>32)) & 2147483647
	if G|base.I32_wrap_i64(az) != 0 {
		goto W
	}
	switch V {
	default:
		ah = c
	case 2:
		goto X
	case 3:
		goto Y
	}
j:
	f = ah
	goto b
W:
	W = aw & 2147483647
	if W|aW != 0 {
		goto Z
	}
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto b
Y:
	f = d(-3.141592653589793)
	goto b
X:
	f = d(3.141592653589793)
	goto b
Z:
	if W != 2146435072 {
		goto aa
	}
	if G == 2146435072 {
		bD = *D(p.Add(a, base.MemoryEA(m, v(u(V<<3)), 9826144, 8)))
		f = bD
		goto b
	}
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(V<<3)), 9826176, 8)))
	ah = bF
	goto j
aa:
	if G == 2146435072 {
		goto ab
	}
	if u(G) <= u(W+67108864) {
		goto ac
	}
ab:
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto b
ac:
	if aX == 0 {
		goto ad
	}
	if u(G+67108864) < u(W) {
		y = d(0)
		goto ae
	}
ad:
	bE = Fn11980(m, base.F64_abs(base.F64_div(c, q)))
	a = m.M
	y = bE
ae:
	switch V {
	default:
		ah = y
		goto j
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
	}
	f = base.F64_add(base.F64_add(y, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
ag:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(y, d(-1.2246467991473532e-16)))
	goto b
af:
	f = base.F64_neg(y)
	goto b
v:
	R = base.F64_neg(ai)
	goto w
ah:
	bM = *D(p.Add(a, v(u(b))+32))
	aR = base.F64_add(R, bM)
	if base.F64_le(base.F64_abs(aR), d(2.623395162778)) == 0 {
		goto ai
	}
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(base.F64_mul(bN, base.F64_add(f, bL)), bO)
	bP = *D(p.Add(a, u(l0)))
	aS = base.F64_mul(aR, bP)
aj:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = aS
	m.G0 = b + 48
	return
y:
	aP = base.F64_mul(aK, aI)
	aQ = base.F64_mul(ak, aL)
	*D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = base.F64_sub(base.F64_mul(aP, r), base.F64_mul(aQ, s))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+a0)), 0, 8))) = base.F64_add(base.F64_mul(aP, s), base.F64_mul(aQ, r))
	bL = *D(p.Add(a, u(aZ)))
	goto ah
ai:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 9218868437227405312
	aS = math.Float64frombits(v(0x7ff0000000000000))
	goto aj
}
func Fn42912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, k, o, c, q, e, r, l, s, t, w, x, y, z, A i
	var B, C, f, E, F, G, H, K, g, L, N, O, P, Q, R, T i
	var U i
	var V, W, X, Y, Z j
	var h d
	_, _, _, _, _ = H, K, P, Q, T
	n = m.G0
	b = n - 32
	m.G0 = b
	k = Fn9012(m, 312)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = Fn41958(m, k, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10975364
	e = Fn9646(m, b+16, 298090)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = c + 296
	s = Fn41895(m, l1, e, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < A {
		goto e
	}
	B = *I(p.Add(a, u(e)))
	C = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_le(h, d(0)) != 0 {
		goto g
	}
	if base.F64_gt(h, d(1)) == 0 {
		goto h
	}
g:
	f = Fn41819(m, b+16, -40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 390842024048
	*I(p.Add(a, v(u(b))+4)) = 563805
	*I(p.Add(a, u(b))) = 242941
	Fn41820(m, f, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	*I(p.Add(a, u(c))) = 10974892
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = base.F64_div(d(1.139753528477), h)
	m.G0 = b + 32
	return c
b:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, k, 312)
	a = m.M
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
c:
	return 0
a:
	R = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	T = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto b
d:
	w = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < x {
		goto k
	}
	y = *I(p.Add(a, u(e)))
	z = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
f:
	g = Fn41819(m, b+16, -40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 373662154866
	*I(p.Add(a, v(u(b))+4)) = 563805
	*I(p.Add(a, u(b))) = 242941
	Fn41820(m, g, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto l
	}
	goto j
i:
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	H = Fn8971(m, f+8)
	a = m.M
	K = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
l:
	O = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	P = Fn8971(m, g+8)
	a = m.M
	Q = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn43723(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, E, F, t, G, w, H, K, L, b, N, O, e, x, P i
	var f, y, Q, g, z, d, A, h, C, l, R, n, o, S, q, r i
	var T, U, V, W, X, Y, Z, s i
	var aa j
	_, _, _ = T, W, Y
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	if E != 0 {
		s = 0
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	t = Fn52214(m, l0+1960, 335581184, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t < 0 {
		goto d
	}
	if F&1 != 0 {
		goto e
	}
	w = 52
f:
	H = *I(p.Add(a, v(u(l0))+1912))
	K = Fn52077(m, l0+1776, t, 4096, 2, 0, 0, w, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		s = 0
		goto b
	}
d:
	b = Fn9626(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	x = Fn64572(m, O, 65536, e, e)
	a = m.M
	if x == e {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 1
g:
	P = *I(p.Add(a, u(b)))
	f = 0
	y = Fn64572(m, P, 2, f, f)
	a = m.M
	if y == f {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 10833
h:
	Q = *I(p.Add(a, u(b)))
	g = 0
	z = Fn64572(m, Q, 128, g, g)
	a = m.M
	if z == g {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 6002
i:
	d = 26
j:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[19]))), 0, 1))))
	if A == 47 {
		goto c
	}
	if A == 92 {
		goto c
	}
	h = -1
	C = d + h
	if C != h {
		d = C
		goto j
	}
	l = h
k:
	R = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, R, 64, n, n)
	a = m.M
	if o == n {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 25 - l
	*I(p.Add(a, u(o))) = l + 513228
l:
	S = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, S, 256, q, q)
	a = m.M
	if r == q {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 26
	*I(p.Add(a, u(r))) = 408352
m:
	T = Fn9627(m, b, 10833, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto n
	}
	Y = Fn9629(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 1
b:
	m.G0 = c + 16
	return s
a:
	return 0
e:
	w = 116
	goto f
c:
	l = d
	goto k
n:
	V = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn9629(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn45320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, C, Y, Z, aa, ab, ac, ad, c, ae, e, af, f, ag, g i
	var D, E, ah, F, n, o, q, r, G, H, K, L, N, s, ai, aj i
	var ak, al, am, an, ao, ap, aq, d, ar, h, as, k, at, l, O, P i
	var au, Q, t, w, x, y, R, T, U, V, W, z, av, aw, ax, A i
	var ay, az j
	_, _, _, _ = ae, ag, ar, at
	X = m.G0
	b = X - 16
	m.G0 = b
	C = l1 + 32
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if Y < 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = Z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ay
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	ae = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	e = c
h:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	g = f
j:
	D = *I(p.Add(a, u(b)))
	if c < 0 {
		goto k
	}
	E = b
l:
	ah = *I(p.Add(a, v(u(l0))+28))
	if f < 0 {
		goto m
	}
	F = l0 + 28
n:
	if u(g) < u(e) {
		goto o
	}
	n = e
p:
	o = 0
	if n == o {
		s = o
		goto b
	}
	q = E
	r = F
	G = n
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if H != K {
		goto r
	}
	L = 1
	N = G + -1
	if N != 0 {
		q = q + L
		r = r + L
		G = N
		goto q
	}
	s = o
b:
	if -1 < c {
		goto s
	}
	ai = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, ai&2147483647)
	a = m.M
s:
	if base.B2i32(e == g)&base.B2i32(s == 0) == 0 {
		goto t
	}
	aj = Fn45314(m, b, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = aj
c:
	m.G0 = b + 16
	return A
e:
	aa = *I(p.Add(a, v(u(l1))+32))
	ab = *I(p.Add(a, v(u(l1))+36))
	Fn7948(m, b, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto f
	}
a:
	return 0
g:
	e = ad
	goto h
i:
	g = af
	goto j
k:
	E = D
	goto l
m:
	F = ah
	goto n
o:
	n = g
	goto p
r:
	s = H - K
	goto b
t:
	al = i(*S(p.Add(a, v(u(l1))+43)))
	if al < 0 {
		goto u
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = am
	az = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(b))) = az
v:
	aq = *I(p.Add(a, v(u(b))+4))
	d = i(*S(p.Add(a, v(u(b))+11)))
	ar = base.B2i32(d < 0)
	if d < 0 {
		goto w
	}
	h = d
x:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	at = base.B2i32(k < 0)
	if k < 0 {
		goto y
	}
	l = k
z:
	O = *I(p.Add(a, u(b)))
	if d < 0 {
		goto A
	}
	P = b
B:
	au = *I(p.Add(a, v(u(l0))+44))
	if k < 0 {
		goto C
	}
	Q = l0 + 44
D:
	if u(l) < u(h) {
		goto E
	}
	t = h
F:
	w = 0
	if t == w {
		z = w
		goto d
	}
	x = P
	y = Q
	R = t
G:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if T != U {
		goto H
	}
	V = 1
	W = R + -1
	if W != 0 {
		x = x + V
		y = y + V
		R = W
		goto G
	}
	z = w
d:
	if -1 < d {
		goto I
	}
	av = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, O, av&2147483647)
	a = m.M
I:
	if base.B2i32(h == l)&base.B2i32(z == 0) == 0 {
		A = 1
		goto c
	}
	aw = Fn45309(m, b, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = aw
	goto c
u:
	an = *I(p.Add(a, v(u(l1))+32))
	ao = *I(p.Add(a, v(u(l1))+36))
	Fn7948(m, b, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto v
w:
	h = aq
	goto x
y:
	l = as
	goto z
A:
	P = O
	goto B
C:
	Q = au
	goto D
E:
	t = l
	goto F
H:
	z = T - U
	goto d
}
func Fn45330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, g, c, h, k, l, n, d, o, q, r, s, t, w, e, x i
	var y, z, A, B, C, f, D, E, F, G, H, K, L, N, O, P i
	var Q, R, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae j
	b = m.G0
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if g < 0 {
		goto c
	}
	Y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = Y
	c = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = h
d:
	d = l0 + 12
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < 0 {
		goto e
	}
	Z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = q
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w
	e = l0 + 28
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if x < 0 {
		goto g
	}
	aa = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = y
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = C
	f = l0 + 44
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if D < 0 {
		goto i
	}
	ab = *J(p.Add(a, u(l6)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ab
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = E
	return l0
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
j:
	return 0
k:
	return l0
a:
	U = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < V {
		goto l
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto j
e:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
b:
	P = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < Q {
		goto m
	}
	R = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, R, T&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
g:
	z = *I(p.Add(a, u(l4)))
	A = *I(p.Add(a, v(u(l4))+4))
	Fn7948(m, e, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto h
i:
	F = *I(p.Add(a, u(l6)))
	G = *I(p.Add(a, v(u(l6))+4))
	Fn7948(m, f, F, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto k
	}
	K = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < L {
		goto n
	}
	N = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, v(u(l0))+36))
	Fn9018(m, N, O&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
}
func Fn45405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, c, f, n, o, q, r, s, t, g, w, x, y, z, A i
	var C, D, h, E, F, G, H, J, K, L, N, O, k, P, e, Q i
	var R i
	var S, T j
	_, _, _ = s, L, Q
	d = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+36)) = 9359917
	*B(p.Add(a, v(u(c))+35)) = b(d)
	*B(p.Add(a, v(u(c))+12)) = b(d)
	*I(p.Add(a, v(u(c))+28)) = c + 36
	*I(p.Add(a, v(u(c))+24)) = c + 44
	*I(p.Add(a, v(u(c))+20)) = c + 40
	*I(p.Add(a, v(u(c))+16)) = c + 35
	f = Fn9012(m, 10296)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn45557(m, f, 17702464, 17702460, 17702468, 17702472, 17702476, 17702504, 17702508, 17702512, 17702516, 17702520, 1, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+44)) = o
	s = Fn45406(m, 18381736, l0, c+40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+40))
	w = *I(p.Add(a, v(u(c))+44))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1512, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, g, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 4 {
		goto e
	}
	D = 1
	*B(p.Add(a, v(u(c))+35)) = b(D)
	*I(p.Add(a, v(u(c))+36)) = 156213
	e = 0
b:
	Q = Fn45407(m, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.G0 = c + 48
	return e
f:
	if H == 0 {
		goto g
	}
	O = 1
	*B(p.Add(a, v(u(c))+35)) = b(O)
	*I(p.Add(a, v(u(c))+36)) = 15387
	e = 0
	goto b
a:
	K = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn45407(m, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
c:
	return 0
d:
	r = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, f, 10296)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
e:
	h = *I(p.Add(a, v(u(c))+44))
	E = *I(p.Add(a, v(u(c))+40))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, h, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	k = *I(p.Add(a, v(u(c))+44))
	P = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 1508, 4))) = P
	e = k
	goto b
}
func Fn45460(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, b, r, c, s, t, w, x, y, d, z, A, g, C, D i
	var E, h, F, k, G, H, K, f, l, L, N, O, P, Q, R, S i
	var T, U, V i
	var n, o, W, X, Y, Z, aa, ab j
	e = 0
	n = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = e
	*J(p.Add(a, v(u(b))+32)) = n
	*I(p.Add(a, v(u(b))+76)) = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = Fn45500(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1440, 8)))
	*J(p.Add(a, v(u(c))+1440)) = o & -262145
	W = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(b))+24)) = W
	X = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(b))+16)) = X
	Y = *J(p.Add(a, v(u(c))+1432))
	t = *I(p.Add(a, v(u(l0))+76))
	w = *I(p.Add(a, v(u(l0))+8))
	Z = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = Z
	aa = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = aa
	x = Fn45044(m, t, c, b+8, b, w, 11, b+92, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+92))
	if x != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+76))
	A = *I(p.Add(a, v(u(l0))+4))
	g = Fn45495(m, z, A, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	h = Fn14822(m, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(d))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, k, h, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	f = 1
d:
	l = *I(p.Add(a, v(u(l0))+76))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	N = Fn45046(m, l, c, d, b+32, f, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+1440)) = o
	*J(p.Add(a, v(u(c))+1432)) = Y
	P = *I(p.Add(a, v(u(l0))+76))
	Fn45501(m, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(b))+36))
	if -1 < U {
		goto e
	}
	V = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, V)
	a = m.M
e:
	m.G0 = b + 96
	return f | N
a:
	R = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < S {
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, T)
	a = m.M
f:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	return 0
b:
	f = base.B2i32(g == 3)
	goto d
}
func Fn45787(m *base.Module, l0 int32) {
	a := m.M
	var V, W, e, d, X, r, Y, C, Z, aa, ab, ac, ad, s, ae, D i
	var af, ag, t, c, n, E, ah, ai, w, aj, o, F, f, G, ak, x i
	var J, y, al, am, an, ao, K, q, L, N, O, z, ap, aq, ar, as i
	var g, l, P, Q, R, A, S, T, U j
	_, _, _, _ = W, X, ab, aq
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 18385180, 1))))
	if V != 1 {
		goto d
	}
	W = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18385184, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18385196, 4)))
	X = base.B2i32(u(d) <= u(e))
	if u(d) <= u(e) {
		goto e
	}
	r = e
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Y != 0 {
		goto a
	}
	C = r + 4
	if u(C) < u(d) {
		r = C
		goto f
	}
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = *I(p.Add(a, k[20]))
	if Z&(aa^-1) != 0 {
		goto a
	}
d:
	ab = 0
	ac = i(*B(p.Add(a, k[21])))
	*B(p.Add(a, k[22])) = b(ac)
	ad = i(*H(p.Add(a, k[23])))
	*H(p.Add(a, k[24])) = h(ad)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 18383984
	return
a:
	if u(d) <= u(e) {
		goto g
	}
	s = e
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ae != -1 {
		goto i
	}
	D = s + 4
	if u(D) < u(d) {
		s = D
		goto h
	}
g:
	af = *I(p.Add(a, k[20]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if af|ag == -1 {
		goto j
	}
i:
	t = e
	c = 18383984
	n = -3000
	g = 0
k:
	E = n + 3000
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(E)>>3))), 0, 1))))
	if i(u(ah)>>(uint(E&7)%32))&1 == 0 {
		K = t
		q = c
		goto l
	}
	if 18385008 <= u(c+10) {
		goto m
	}
	ai = m.G0
	w = ai - 16
	m.G0 = w
	if -1 < g {
		l = g
		o = c
		goto n
	}
	aj = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aj)
	l = 0 - g
	o = c + 1
n:
	F = Fn65655(m, w+15, l)
	a = m.M
	f = o + F
	if F&1 != 0 {
		goto o
	}
	x = f
	R = l
p:
	if u(x) <= u(o) {
		goto q
	}
	J = x
	A = R
r:
	y = J + -2
	S = 100
	T = base.I64_div_u_s(A, S)
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(A-T*S)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(al)
	if u(o) < u(y) {
		J = y
		A = T
		goto r
	}
q:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(am)
	m.G0 = w + 16
	an = 44
	*B(p.Add(a, u(f))) = b(an)
	ao = *I(p.Add(a, k[25]))
	K = ao
	q = f + 1
l:
	U = g + 1
	if U != 14000 {
		t = K
		c = q
		n = n + 1
		g = U
		goto k
	}
	L = 18383984
	if q == L {
		goto s
	}
	N = q + -1
t:
	z = N
c:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ap)
	goto b
j:
	aq = 0
	ar = i(*B(p.Add(a, k[26])))
	*B(p.Add(a, k[22])) = b(ar)
	as = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, k[24])) = h(as)
	goto b
m:
	O = c + -1
	if 4294966295 < u(n) {
		z = O
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 3026478
	z = c + 2
	goto c
o:
	G = f + -1
	P = 10
	Q = base.I64_div_u_s(l, P)
	ak = base.I32_wrap_i64(l-Q*P) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ak)
	x = G
	R = Q
	goto p
s:
	N = L
	goto t
}
func Fn47054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, g, t, d, h, e, w, x, k, y, f i
	var z, A, C, D, E, F, G, H, K, L, N, l, O, P i
	var Q, R j
	_, _ = E, L
	n = m.G0
	c = n - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	*I(p.Add(a, v(u(c))+72)) = 11027416
	o = Fn50428(m, c+72, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if s < 0 {
		goto e
	}
	g = l1
f:
	*I(p.Add(a, u(c))) = g
	Fn52178(m, 3509, 0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 1
g:
	*I(p.Add(a, v(u(c))+72)) = 11027416
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < O {
		goto h
	}
	P = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, P)
	a = m.M
h:
	m.G0 = c + 96
	return l
a:
	*I(p.Add(a, v(u(d))+1764)) = h
	L = Fn46843(m, c+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	l = k
	goto g
b:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 11027416
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, K)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
i:
	return 0
d:
	*I(p.Add(a, v(u(c))+24)) = l0
	base.MemoryFill(m, c+28, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	e = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+68)) = x
	*I(p.Add(a, v(u(l0))+184)) = c + 24
	*I(p.Add(a, v(u(c))+20)) = e
	*B(p.Add(a, v(u(c))+19)) = b(e)
	*B(p.Add(a, v(u(c))+18)) = b(e)
	k = Fn47055(m, l0, c+72, c+20, c+19, c+18)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if k != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	z = i(*B(p.Add(a, v(u(c))+19)))
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+18)))
	if A&1 != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	Fn47056(m, c+24, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto a
e:
	g = r
	goto f
c:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = h
	E = Fn46843(m, c+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
}
func Fn47946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, b, w, x, d, y, h, z, k, A, B, C, D, E, e i
	var F, l, G, n, H, J, K, L, N, f, O, o, P, q, Q, R i
	var T, U, V, g, W, r, X, s, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj i
	var ak j
	_, _, _, _, _, _, _, _ = y, F, O, W, Y, ac, ag, ai
	t = m.G0
	c = t - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	h = l1 + 12
d:
	z = *I(p.Add(a, v(u(l1))+16))
	if d < 0 {
		goto e
	}
	k = d
f:
	A = Fn9639(m, b+8, h, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9639(m, A, 1028868, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	F = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	l = l1 + 28
h:
	G = *I(p.Add(a, v(u(l1))+32))
	if e < 0 {
		goto i
	}
	n = e
j:
	H = Fn9639(m, C, l, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9639(m, H, 1028868, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	O = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	o = l1 + 44
l:
	P = *I(p.Add(a, v(u(l1))+48))
	if f < 0 {
		goto m
	}
	q = f
n:
	Q = Fn9639(m, K, o, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1028868, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 71, 1))))
	W = base.B2i32(g < 0)
	if g < 0 {
		goto o
	}
	r = l1 + 60
p:
	X = *I(p.Add(a, v(u(l1))+64))
	if g < 0 {
		goto q
	}
	s = g
r:
	Y = Fn9639(m, T, r, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	ae = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < ae {
		goto s
	}
	af = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, af)
	a = m.M
s:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	ag = Fn8423(m, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn8075(m, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.G0 = c + 160
	return
a:
	ab = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = Fn23160(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
b:
	return
c:
	h = x
	goto d
e:
	k = z
	goto f
g:
	l = E
	goto h
i:
	n = G
	goto j
k:
	o = N
	goto l
m:
	q = P
	goto n
o:
	r = V
	goto p
q:
	s = X
	goto r
}
func Fn47947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, h, g, D, E, F, G, H, K, k, L, N, O, P, Q i
	var R, l, T, d, U, n, V, o, W, X, Y, Z, aa, ab, q, ac i
	var e, ad, r, ae, s, af, ag, ah, ai, aj, ak, t, al, f, am, w i
	var an, x, ao, ap, aq, ar, as, y, c, at, z, A, au, av i
	var aw j
	_, _, _, _, _, _, _ = O, U, Y, ad, ah, am, aq
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = C + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = h
	*I(p.Add(a, v(u(b))+340)) = h
	g = *I(p.Add(a, v(u(b))+4))
	if g == 0 {
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if D&1 == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 152, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, v(u(b))+48))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H+K<<2)), 0, 4)))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, k, aw, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	U = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	n = l0 + 28
d:
	V = *I(p.Add(a, v(u(l0))+32))
	if d < 0 {
		goto e
	}
	o = d
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, l, n, o, 15060140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+48))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab<<2)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	ad = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	r = l0 + 44
h:
	ae = *I(p.Add(a, v(u(l0))+48))
	if e < 0 {
		goto i
	}
	s = e
j:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, q, r, s, 15060140)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(b))+48))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<2)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	am = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	w = l0 + 60
l:
	an = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto m
	}
	x = f
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i, i) i)(m, t, w, x, 15060140)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(b))+160))
	y = *I(p.Add(a, v(u(l0))+4))
	c = Fn9012(m, 3084)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = y
	z = as + y*112
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = A
	au = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, au, z, A)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return c
	}
a:
	return 0
c:
	n = T
	goto d
e:
	o = V
	goto f
g:
	r = ac
	goto h
i:
	s = ae
	goto j
k:
	w = al
	goto l
m:
	x = an
	goto n
}
func Fn48439(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, d, D, E, F, G, H, J, n, f, K, e, L, N, O i
	var P, Q, R, o, T, U, V, q, W, k, r, h, s, X, t, g i
	var w, Y, x, Z, y, aa, ab, z, ac, ad, ae, af, ag, ah, ai, l i
	var aj, ak, al, A, am, an i
	var ao, ap, aq, ar j
	_, _ = ah, am
	C = m.G0
	c = C - 64
	m.G0 = c
	d = Fn46828(m, c+16, l0, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn49488(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn47146(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		A = 1
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if J < 0 {
		goto f
	}
	n = l2
g:
	f = Fn11138(m, c+4, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = Fn48436(m, l1, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Q {
		goto i
	}
	R = *I(p.Add(a, u(f)))
	Fn9058(m, R)
	a = m.M
i:
	o = Fn48434(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	q = m.T0[V].(func(*base.Module, i) i)(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	k = d + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 4, 4)))
	if r == 0 {
		goto d
	}
	h = r
	s = k
j:
	X = Fn25398(m, h+16, q)
	a = m.M
	t = base.I32_extend8_s(X)
	if t < 0 {
		goto k
	}
	g = h
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(t)>>29)&4)), 0, 4)))
	if w != 0 {
		h = w
		s = g
		goto j
	}
	if g == k {
		goto d
	}
	Y = Fn25398(m, q, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(Y) {
		x = g
		goto m
	}
d:
	x = k
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	y = Fn47999(m, Z, e, c+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	l = *I(p.Add(a, v(u(c))+4))
	if y != 0 {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(l != 0))
o:
	if l == 0 {
		goto p
	}
	Fn9018(m, l, 4)
	a = m.M
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	m.T0[ak].(func(*base.Module, i))(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = y
e:
	am = Fn46829(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = c + 64
	return A
b:
	ag = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn46829(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
a:
	return 0
f:
	n = H
	goto g
h:
	N = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto q
	}
	P = *I(p.Add(a, u(f)))
	Fn9058(m, P)
	a = m.M
q:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
c:
	ac = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto r
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	m.T0[ae].(func(*base.Module, i))(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
r:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto b
k:
	g = s
	goto l
n:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if z == 0 {
		goto s
	}
	Fn9018(m, z, 4)
	a = m.M
s:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn48457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var b, c, g, h, k, l, n, d, o, q, r, s, t, e, w, x i
	var y, z, A, f, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R i
	var T, U, V, W, X, Y, Z j
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 11027720
	c = l0 + 12
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if g < 0 {
		goto c
	}
	T = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = h
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	d = l0 + 28
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if o < 0 {
		goto e
	}
	U = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l6
	e = l0 + 44
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if w < 0 {
		goto g
	}
	V = *J(p.Add(a, u(l7)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = V
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = x
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l8
	f = l0 + 60
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l9)), 11, 1))))
	if B < 0 {
		goto i
	}
	W = *J(p.Add(a, u(l9)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = W
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l9+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = C
	return l0
c:
	k = *I(p.Add(a, u(l3)))
	l = *I(p.Add(a, v(u(l3))+4))
	Fn16351(m, c, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
j:
	return 0
k:
	return l0
a:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < Q {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, R)
	a = m.M
l:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto j
e:
	r = *I(p.Add(a, u(l5)))
	s = *I(p.Add(a, v(u(l5))+4))
	Fn16351(m, d, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
b:
	L = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < N {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, O)
	a = m.M
m:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
g:
	y = *I(p.Add(a, u(l7)))
	z = *I(p.Add(a, v(u(l7))+4))
	Fn16351(m, e, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
i:
	D = *I(p.Add(a, u(l9)))
	E = *I(p.Add(a, v(u(l9))+4))
	Fn16351(m, f, D, E)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto k
	}
	G = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < H {
		goto n
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, K)
	a = m.M
n:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
}
func Fn51947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, d, t, f, g, w, h, x, y, z, l, A, C, D i
	var e, E, F, G, H, K, L, N, O, P, Q, R, n, T, U i
	var o, q, V, W, X j
	_, _ = O, Q
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1716, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	if l2 != 0 {
		goto c
	}
	d = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6232, 1))))
	*B(p.Add(a, v(u(l0))+5)) = b(t)
	if d != 0 {
		goto e
	}
	q = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	*I(p.Add(a, v(u(l0))+24)) = l1
	*J(p.Add(a, v(u(l0))+16)) = q
	f = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	base.MemoryFill(m, l0+36, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = 0
	g = 0
	*B(p.Add(a, v(u(l1))+v(k[28]))) = b(g)
	*B(p.Add(a, v(u(l1))+1716)) = b(g)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, v(u(l0))+76)) = w
	h = l0 + 32
	*I(p.Add(a, v(u(f))+184)) = h
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
	y = Fn46334(m, l1, x, 2, l0+28)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = l0 + 80
	if y != 0 {
		goto g
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1028, 4)))
	D = *I(p.Add(a, k[29]))
	e = Fn11138(m, c+4, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46840(m, C, e, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto i
	}
	U = *I(p.Add(a, u(e)))
	Fn9058(m, U)
	a = m.M
i:
	if F == 0 {
		goto j
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
j:
	m.G0 = c + 16
	return l0
c:
	d = l1
	goto d
e:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1440, 8)))
	*J(p.Add(a, v(u(d))+1440)) = o&-524545 | 524288
	q = o
	goto f
a:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn46843(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn46335(m, l0+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 0 {
		goto k
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 1440, 8))) = X
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
b:
	return 0
h:
	H = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto l
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
l:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn52958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, aL, U, aM, aN, G, aO, V, W, H, x, d, e, f, b, g i
	var J, c, X, aP, aQ, Y, aR, aS, K, aT, aU, aV, h, Z, aa, L i
	var o, N, s, ab, ac, ad, ae, y, z, af, ag, aW, ah, ai, O, q i
	var P, t, aj, ak, al, am, A, C, an, ao, aX, ap, aq, Q, r, R i
	var w, ar, as, at, au, D, E, av, aw, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, ax, a7, ay, az, a8, a9, aA, ba, aB, aC, aD, j, k, l i
	var n, aE, F, bb, aF, aG, aH, T, aI, aJ i
	_ = bb
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+-148)), 0, 4)))
	U = l0 + aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 112, 4)))
	G = m.T0[aN].(func(*base.Module, i) i)(m, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if V != W {
		goto f
	}
	H = 0
	aH = H
	T = H
	aI = H
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = T
	aJ = aI + T
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aJ - aH
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aJ
	return
f:
	x = 0
	d = V
	e = x
	f = x
	b = x
	g = x
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = J + 32
	if J != 0 {
		goto i
	}
	X = 0
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 32, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+-48)), 0, 4)))
	Y = X + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	K = m.T0[aS].(func(*base.Module, i) i)(m, Y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if aV < 0 {
		goto k
	}
	h = K
l:
	Z = 964703
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aa != 0 {
		goto m
	}
	af = Z
	ag = 0
n:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if ag-aW == 0 {
		j = e
		k = f
		l = b
		n = g
		goto b
	}
	ah = 964560
	ai = i(*B(p.Add(a, u(h))))
	if ai != 0 {
		goto o
	}
	an = ah
	ao = 0
p:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if ao-aX == 0 {
		j = e
		k = f
		l = b
		n = g
		goto b
	}
	ap = 810724
	aq = i(*B(p.Add(a, u(h))))
	if aq != 0 {
		goto q
	}
	av = ap
	aw = 0
r:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aw-aY == 0 {
		j = e
		k = f
		l = b
		n = g
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 200, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		j = e
		k = f
		l = b
		n = g
		goto b
	}
	a3 = Fn54099(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	a5 = Fn54098(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ax = Fn54101(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(ax) < u(ay) {
		goto t
	}
	az = ax
u:
	*I(p.Add(a, u(l4))) = az
	j = e
	k = f + 1
	l = b
	n = g + a5
b:
	aE = d + 4
	F = *I(p.Add(a, v(u(G))+4))
	bb = base.B2i32(d == F)
	if d == F {
		goto v
	}
	aF = aE
w:
	if d == F {
		goto x
	}
	aG = aE
y:
	if aG != W {
		d = aF
		e = j
		f = k
		b = l
		g = n
		goto h
	}
	aH = l + n
	T = j
	aI = k
	goto g
a:
	return
i:
	X = c
	goto j
k:
	h = aU
	goto l
m:
	L = h + 1
	o = Z
	N = 8
	s = aa
z:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if s&255 != ab {
		y = o
		z = s
		goto c
	}
	if ab == 0 {
		y = o
		z = s
		goto c
	}
	if N == 0 {
		y = o
		z = s
		goto c
	}
	ac = 1
	ad = o + ac
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if ae != 0 {
		L = L + ac
		o = ad
		N = N + -1
		s = ae
		goto z
	}
	y = ad
	z = 0
c:
	af = y
	ag = z & 255
	goto n
o:
	O = h + 1
	q = ah
	P = 8
	t = ai
A:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&255 != aj {
		A = q
		C = t
		goto d
	}
	if aj == 0 {
		A = q
		C = t
		goto d
	}
	if P == 0 {
		A = q
		C = t
		goto d
	}
	ak = 1
	al = q + ak
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if am != 0 {
		O = O + ak
		q = al
		P = P + -1
		t = am
		goto A
	}
	A = al
	C = 0
d:
	an = A
	ao = C & 255
	goto p
q:
	Q = h + 1
	r = ap
	R = 10
	w = aq
B:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if w&255 != ar {
		D = r
		E = w
		goto e
	}
	if ar == 0 {
		D = r
		E = w
		goto e
	}
	if R == 0 {
		D = r
		E = w
		goto e
	}
	as = 1
	at = r + as
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if au != 0 {
		Q = Q + as
		r = at
		R = R + -1
		w = au
		goto B
	}
	D = at
	E = 0
e:
	av = D
	aw = E & 255
	goto r
s:
	a8 = Fn54098(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		aD = b
		goto C
	}
	aA = Fn54100(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(aA) < u(aB) {
		goto D
	}
	aC = aA
E:
	*I(p.Add(a, u(l4))) = aC
	aD = b + 1
C:
	j = e + 1
	k = f
	l = aD
	n = g
	goto b
t:
	az = ay
	goto u
D:
	aC = aB
	goto E
v:
	aF = d
	goto w
x:
	aG = F
	goto y
}
func Fn52961(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, f, E, F, G, H, n, J, K, o, L, N, g, O i
	var q, r, s, c, P, t, h, k, w, Q, R, x, T, U, l, V i
	var W, X, y, Y, Z, aa, ab, z, e, ac, A, B, ad, ae, af, ag i
	var d, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq j
	_, _ = ac, ai
	C = m.G0
	b = C - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	F = *I(p.Add(a, v(u(f))+48))
	G = *I(p.Add(a, v(u(f))+52))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+-148)), 0, 4)))
	o = n + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	g = m.T0[N].(func(*base.Module, i) i)(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q == r {
		goto b
	}
	if F&32768 != 0 {
		goto d
	}
	s = -72
e:
	c = q
f:
	P = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = h + 32
	if h != 0 {
		goto g
	}
	w = P
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-48)), 0, 4)))
	x = w + R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	l = m.T0[U].(func(*base.Module, i) i)(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if X < 0 {
		goto i
	}
	y = l
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, t, y, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto k
	}
	z = c + 4
	e = *I(p.Add(a, v(u(g))+4))
	ac = base.B2i32(c == e)
	if c == e {
		goto l
	}
	A = z
m:
	if c == e {
		goto n
	}
	B = z
o:
	if B != r {
		c = A
		goto f
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	s = -48
	goto e
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 276, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	d = Fn11138(m, b, 124234)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = Fn46405(m, af, d, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < an {
		goto q
	}
	ao = *I(p.Add(a, u(d)))
	Fn9058(m, ao)
	a = m.M
q:
	ap = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+s+i(u(G)>>10)&1023*24+l1*24+16)), 0, 4))) = ap
	goto b
g:
	w = k
	goto h
i:
	y = W
	goto j
l:
	A = c
	goto m
n:
	B = e
	goto o
p:
	ak = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < al {
		goto r
	}
	am = *I(p.Add(a, u(d)))
	Fn9058(m, am)
	a = m.M
r:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn53385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, l, z, R, T, U, V, W, X i
	var Y, Z, aa, ab, c, A, C, ac, D, E, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq, ar, as j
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294979393
	d = 12097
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
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ap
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
	*I(p.Add(a, u(l0))) = 11150416
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[32]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	aj = i(m.ExcTag)
	as = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(as)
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
	aq = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
k:
	af = i(m.ExcTag)
	ar = j(m.ExcVals[0])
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
func Fn53847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, D, E, c, b, F, l, G, H, J, n, o, e, f, q, g i
	var r, s, t, w, x, y, K, L, N, O, P i
	var h, z, A, d, k j
	_ = E
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 37, 1))))
	if C&16 != 0 {
		goto b
	}
	D = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if D != 1 {
		goto b
	}
	E = 216
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(216), 4)))))
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(216), 4)))))
	if c == 0 {
		goto e
	}
	if l2 != c {
		goto f
	}
e:
	if b == 0 {
		goto g
	}
	if l2 != b {
		goto h
	}
g:
	if b|c == 0 {
		goto b
	}
	F = i(*B(p.Add(a, v(u(l2))+33)))
	if F&2 != 0 {
		goto i
	}
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 55, 1))))
	H = i(*B(p.Add(a, v(u(l))+54)))
	if G|H == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 352, 4)))
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, J, i(32), 8)))))
	z = 48
	n = base.I32_wrap_i64(j(v(h) >> (uint(z) % 64)))
	A = 32
	o = base.I32_wrap_i64(j(v(h) >> (uint(A) % 64)))
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(208), 8)))))
	e = base.I32_wrap_i64(j(v(d) >> (uint(z) % 64)))
	f = base.I32_wrap_i64(j(v(d) >> (uint(A) % 64)))
	q = base.I32_wrap_i64(h)
	g = base.I32_wrap_i64(d)
	if c == 0 {
		goto j
	}
	k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(208), 8)))))
	if base.I32_wrap_i64(k) != g {
		goto a
	}
	r = 65535
	if base.I32_wrap_i64(j(v(k)>>32))&r != f&r {
		goto a
	}
	s = 255
	if base.I32_wrap_i64(j(v(k)>>48))&s != e&s {
		goto a
	}
	if q != g {
		goto a
	}
	t = 65535
	if o&t != f&t {
		goto a
	}
	w = 255
	if n&w == e&w {
		goto d
	}
a:
	Fn53830(m, l1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	return
i:
	Fn58989(m, 1411853, 518928, 1618)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 37059, 518928, 1617)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 37014, 518928, 1616)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(200), 8))), v(d))
	Fn53823(m, l2, l0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto b
j:
	if q != g {
		goto a
	}
	x = 65535
	if o&x != f&x {
		goto a
	}
	y = 255
	if n&y != e&y {
		goto a
	}
	goto d
c:
	return
}
func Fn53852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, V, W, l, x, X, y, z, A, n, B, Y, C, D, o, E j
	var d, f, c, F, G, K, L, N, O, P, Q, q, Z, R, S, aa j
	var ab, e, r, s, t, ac, ad, ae, b, T, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, g i
	_, _, _ = ac, ar, at
	w = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	r = 14870720
	l = w
	x = w
c:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(W)>>(uint(l)%64)))&255<<6)), 0, 8)))
	y = X ^ x
	z = l + 8
	if z != 64 {
		r = r + 8
		l = z
		x = y
		goto c
	}
	A = 0
	s = 14870720
	n = A
	B = A
d:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(y^V)>>(uint(n)%64)))&255<<6)), 0, 8)))
	C = Y ^ B
	D = n + 8
	if D != 64 {
		s = s + 8
		n = D
		B = C
		goto d
	}
	t = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	E = 0
	d = 4294967295
	f = C & d
	c = 32
	F = j(v(f) >> (uint(c) % 64))
	G = j(v(o) >> (uint(c) % 64))
	K = f & d
	L = o & d
	N = K * L
	O = j(v(N)>>(uint(c)%64)) + K*G
	P = O&d + F*L
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = E*o + E*f + F*G + j(v(O)>>(uint(c)%64)) + j(v(P)>>(uint(c)%64))
	*J(p.Add(a, u(e))) = P<<(uint(c)%64) | N&d
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	q = *J(p.Add(a, k[33]))
	Z = *J(p.Add(a, v(u(e))+8))
	R = f - q*Z
	if v(R) < v(q) {
		goto e
	}
	S = q
f:
	b = ae + base.I32_wrap_i64(R-S)*192
	T = 536870912
	af = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(T), base.Ui32(af)))
	if ag != T {
		goto g
	}
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(ai))
	aj = 1
	base.AtomicStore32_8(m, b, i(5), aj)
b:
	aa = j(v(Q) >> 32)
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 2))) = h(aa)
	*I(p.Add(a, v(u(b))+44)) = base.I32_wrap_i64(Q)
	g = 1
a:
	m.G0 = e + 16
	return g
g:
	ak = base.AtomicLoad32_8u(m, b, i(5))
	if ak != 1 {
		g = t
		goto a
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4)))))
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+376)), 0, 4)))
	if al != an {
		g = t
		goto a
	}
	ao = 0
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if ap == ao {
		goto h
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aq != -268435456 {
		goto i
	}
h:
	ar = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto b
e:
	S = 0
	goto f
i:
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if -536870912 < as {
		g = t
		goto a
	}
	at = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn53994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, g, y, z, e, f, h, k, A, d, C, D, E, l, F i
	var G, H, K, L, n, N, O, P, Q, R, S, T, U, V, W, o i
	var q, X, r, s, Y, t, w, c i
	var Z j
	_, _, _, _, _, _, _ = D, G, K, O, Q, T, V
	x = m.G0
	b = x - 160
	m.G0 = b
	g = 5
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if y&64 == 0 {
		c = g
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if z&6 == 0 {
		c = g
		goto a
	}
	if l2 == 0 {
		goto e
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-1)), 0, 1))))
	if e&64 != 0 {
		h = e
		goto d
	}
	r = e
f:
	if 0 <= base.I32_extend8_s(r) {
		goto g
	}
	c = 1
a:
	m.G0 = b + 160
	return c
d:
	if l2 != 0 {
		goto h
	}
	k = -6
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 1))))
	if -1 < base.I32_extend8_s(h) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11200428
	d = Fn15420(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = 11150416
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = 4294979121
	D = Fn9639(m, d, 1497820, 54)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+16))
	F = Fn9478(m, l)
	a = m.M
	G = Fn9639(m, d, l, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = Fn9639(m, d, 1494900, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+12))
	N = Fn9478(m, n)
	a = m.M
	O = Fn9639(m, d, n, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = Fn9639(m, d, 1256746, 90)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	V = Fn59015(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
j:
	o = A & 255
	if 65 <= u(o) {
		goto k
	}
	if o != 0 {
		goto l
	}
	q = 2
m:
	c = q
	goto a
e:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-5)), 0, 1))))
	if f&64 == 0 {
		r = f
		goto f
	}
	h = f
	goto d
h:
	k = -2
	goto i
b:
	return 0
c:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn59015(m, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
k:
	Fn58989(m, 1427535, 340950, 886)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = 4
	goto m
g:
	s = *I(p.Add(a, v(u(l0))+20))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 1))))
	if Y != 0 {
		goto n
	}
	t = *I(p.Add(a, v(u(s))+52))
	w = 1023
	if !(u(i(u(t)>>20)&w) < u(i(u(t)>>10)&w)) {
		c = 3
		goto a
	}
n:
	c = 0
	goto a
}
func Fn54271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, Q, h, n, R, c, S, o, z, q, r, T, d, e, U, A i
	var s, C, D, j, b, E, F, G, t, w, f, x, g, V, W, K i
	var X, Y, Z, k, L, aa, l, N, ab, O, ac, ad, P, ae, af i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 60, 2))))
	if Q&1023 == 0 {
		goto g
	}
	h = y
	n = 0
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	c = R + n*40
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))))
	if S&4 == 0 {
		l = h
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == o {
		l = h
		goto b
	}
	q = o
	r = z
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if T != l0 {
		k = q
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 0 {
		goto j
	}
	e = Fn9055(m, 12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = 0
	*I(p.Add(a, u(l1))) = e
	A = e + 4
	*I(p.Add(a, u(e))) = A
	D = e
	j = A
l:
	t = j
	w = j
	f = D
	x = j
d:
	g = Fn9055(m, 20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if K == 0 {
		goto n
	}
	*I(p.Add(a, u(f))) = K
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn13373(m, X, g)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = Y + 1
	Z = *I(p.Add(a, v(u(c))+36))
	k = Z
c:
	L = *I(p.Add(a, v(u(r))+4))
	if L != k {
		q = k
		r = L
		goto i
	}
	aa = *I(p.Add(a, v(u(l0))+20))
	l = aa
b:
	N = n + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if u(N) < u(ab&1023) {
		h = l
		n = N
		goto h
	}
g:
	return
m:
	P = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 9706628
	Fn9040(m, P, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = Fn9036(m, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 9706628
	Fn9040(m, O, 9706744, 3542)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b = C
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(E) <= u(c) {
		goto p
	}
	F = *I(p.Add(a, u(b)))
	if F != 0 {
		b = F
		goto e
	}
	t = b
	w = b
	f = d
	x = s
	goto d
j:
	s = d + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if C != 0 {
		goto o
	}
	D = d
	j = s
	goto l
a:
	return
f:
	t = b
	w = b + 4
	f = d
	x = s
	goto d
p:
	if u(c) <= u(E) {
		k = q
		goto c
	}
	G = *I(p.Add(a, v(u(b))+4))
	if G != 0 {
		b = G
		goto e
	}
	goto f
	goto f
}
func Fn54328(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T, U, V i
	var W j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	_ = U
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11154416), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	W = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = W
	e = Fn52780(m, 18407352, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23189, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18407372, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23190, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18407384, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23191, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18407396, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23192, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18407408, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23193, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18407420, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23194, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18407432, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23195, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18407444, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23196, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18407456, 4))) = 18407460
	*J(p.Add(a, base.MemoryEA(m, 0, 18407460, 8))) = 0
	U = Fn9255(m, 23197, T, 1024)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, f, E, l, F, G, H, K, c, n, o, g, q, h i
	var d, r, s, t, e, w, x, y, z, L, k, N, O, P, A, Q i
	var R, S, T i
	var U j
	C = m.G0
	b = C - 48
	m.G0 = b
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 1))))
	f = 8
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	l = D<<(uint(f)%32) | E
	F = i(*B(p.Add(a, v(u(l0))+3)))
	G = i(*B(p.Add(a, v(u(l0))+2)))
	H = i(*B(p.Add(a, v(u(l0))+1)))
	K = i(*B(p.Add(a, u(l0))))
	c = *I(p.Add(a, v(u(l0))+10))
	n = 24
	o = 65280
	g = c<<(uint(n)%32) | c&o<<(uint(f)%32) | (i(u(c)>>(uint(f)%32))&o | i(u(c)>>(uint(n)%32)))
	if g == -1 {
		goto b
	}
	if u(l) <= 37 {
		goto c
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((q+-1)&(l0+10)) <= 37 {
		goto d
	}
	if (H|K|G|F)&255 == 0 {
		goto e
	}
	h = (0 - q) & l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	r = 24
	s = 65280
	t = 8
	if g == d<<(uint(r)%32)|d&s<<(uint(t)%32)|(i(u(d)>>(uint(t)%32))&s|i(u(d)>>(uint(r)%32))) {
		A = h
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 34, 4)))
	w = 24
	x = 65280
	y = 8
	z = e<<(uint(w)%32) | e&x<<(uint(y)%32) | (i(u(e)>>(uint(y)%32))&x | i(u(e)>>(uint(w)%32)))
	Fn53413(m, b+20, z, b+31)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = g
	*I(p.Add(a, v(u(b))+32)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	U = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = U
	k = 0
	N = Fn53750(m, b+32, b+20, 4, k, k, b+8, l2, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 184, 4)))
	A = P
f:
	Fn54501(m, l0, A+l, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
d:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn54502(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto g
	}
a:
	return
}
func Fn54715(m *base.Module, l0 int32) {
	a := m.M
	var t, c, w, x, l, b, y, n, f, z, A, B, C, D, d, E i
	var e, F, G, H, K, L, N, O, P, Q, R, S, o, T, g, h i
	var V, W, X, Y, q, r, Z, aa i
	var s, ab j
	_ = R
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if x != 0 {
		goto b
	}
	l = 0
	b = Fn59055(m, l, 1024, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = b + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	f = b + 24
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = z
	*I(p.Add(a, u(n))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	B = A + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(B))
c:
	*J(p.Add(a, v(u(l0))+256)) = 0
	*I(p.Add(a, v(u(l0))+252)) = 0
	C = *I(p.Add(a, v(u(l0))+268))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 516
	*I(p.Add(a, v(u(c))+8)) = 505868
	ab = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ab
	Fn52839(m, l0+176, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+268))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = m.T0[E].(func(*base.Module, i, i) i)(m, d, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 16
	*I(p.Add(a, u(e))) = d
	*J(p.Add(a, v(u(e))+8)) = 17179869184
	G = *I(p.Add(a, u(d)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, d, 64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+240)) = e
	*I(p.Add(a, v(u(e))+4)) = H
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(176), 4))), u(L))
	N = base.AtomicLoad32_8u(m, l0, i(204))
	if N != 1 {
		goto d
	}
	O = 0
	base.AtomicStore32_8(m, l0, i(204), O)
	P = *I(p.Add(a, v(u(l0))+180))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = S + 1
d:
	o = *I(p.Add(a, v(u(l0))+244))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if T == 0 {
		goto e
	}
	g = o
	h = 0
f:
	V = *I(p.Add(a, v(u(l0))+268))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	Fn54716(m, V, W+X*h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = h + 1
	r = *I(p.Add(a, v(u(l0))+244))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if u(q) < u(Z) {
		g = r
		h = q
		goto f
	}
e:
	m.G0 = c + 16
	return
b:
	Fn58989(m, 204432, 505868, 509)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn54759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, w, H, K, h, L, x, y, d, k, l, z, A, B, C i
	var D, n, E, o, N, O, q, r, e, c, P, Q, R, S, T, s i
	var t, V, W i
	var f, g, X, F j
	_ = R
	G = m.G0
	b = G - 16
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if w == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 4294967296
	H = *I(p.Add(a, v(u(l2))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H+K*(w+-1))), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	y = *I(p.Add(a, u(h)))
	if x == y {
		goto e
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = x
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	z = base.B2i32(v(g) < v(f))
	if z == 0 {
		goto g
	}
	A = 8
h:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 4)))
	if B != y {
		d = B
		goto f
	}
	*I(p.Add(a, v(u(b))+4)) = d
	*I(p.Add(a, v(u(b))+8)) = z - base.B2i32(v(f) < v(g))
	if f == g {
		s = k
		t = l
		goto b
	}
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	X = j(*U(p.Add(a, v(u(n))+28)))
	if v(base.I64_extend_i32_u(E)+24) <= v(X) {
		q = n
		r = E
		goto c
	}
	o = Fn59052(m, D, 20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	c = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = l1
	P = Fn58997(m, 16, 23255)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	R = Fn59001(m, h, b+4, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(c)))
	s = c
	t = T
b:
	if t == l1 {
		m.G0 = b + 16
		return s
	}
	Fn58989(m, 418195, 505868, 2630)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if v(g) <= v(f) {
		s = k
		t = l
		goto b
	}
	A = 4
	goto h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = r + 24
	e = q + r
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = 0
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = F
	c = e
	goto j
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	q = o
	r = O
	goto c
a:
	return 0
}
func Fn54804(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var F, d, G, K, k, L, N, O, e, l, P, n, Q, f, g, R i
	var S, o, q, r, T, U, s, V, W, t, X, Y, Z i
	var w, c, x, y, z, A, C, D, E j
	_ = G
	F = m.G0
	d = F - 16
	m.G0 = d
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if w == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = w
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 8
	k = 0
	*I(p.Add(a, v(u(l1))+4)) = k
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	e = L + O*24
	l = *I(p.Add(a, v(u(l0))+100))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	n = P & 1023
	if n != 0 {
		goto c
	}
	r = 65535
d:
	*H(p.Add(a, u(l1))) = h(r)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	s = T&-256 | U
	*I(p.Add(a, v(u(l1))+44)) = s
	V = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(l1))+40)) = V
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 2))))
	t = W<<8 | s&-16776961
	*I(p.Add(a, v(u(l1))+44)) = t
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(l1))+44)) = t&-520093697 | X&520093696
	c = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if c != 0 {
		goto e
	}
	Fn58989(m, 967303, 505868, 5458)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = Fn54762(m, l0, d+8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
f:
	return 0
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	f = Q
	g = k
g:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if R&4095 != 0 {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == e {
		q = g
		goto i
	}
h:
	o = g + 1
	if n != o {
		f = f + 12
		g = o
		goto g
	}
	q = -1
i:
	r = q & 65535
	goto d
e:
	x = 56
	y = 65280
	z = 40
	A = 16711680
	C = 24
	D = 4278190080
	E = 8
	*J(p.Add(a, u(l2))) = c<<(uint(x)%64) | c&y<<(uint(z)%64) | (c&A<<(uint(C)%64) | c&D<<(uint(E)%64)) | (j(v(c)>>(uint(E)%64))&D | j(v(c)>>(uint(C)%64))&A | (j(v(c)>>(uint(z)%64))&y | j(v(c)>>(uint(x)%64))))
	Z = 0
	*B(p.Add(a, v(u(l1))+32)) = b(Z)
	*I(p.Add(a, v(u(l1))+28)) = l2
	m.G0 = d + 16
	return c
}
func Fn54922(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var s, b, t, w, e, c, f, l, x, n, g, y, d, h, o, q i
	var r, z, A, B, C, D, E, F, G, H, K, L i
	var N, O, P, Q, R j
	_, _ = z, K
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 610
	*I(p.Add(a, v(u(b))+8)) = 504076
	N = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = N
	Fn52839(m, l0+8816, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = l2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8912, 4)))
	if w != 0 {
		goto h
	}
	e = *I(p.Add(a, v(u(l0))+v(k[35])))
	if e != 0 {
		goto i
	}
	*J(p.Add(a, v(u(l1))+28)) = 0
b:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = l1
	y = *I(p.Add(a, v(u(l0))+v(k[36])))
	if y != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+v(k[36]))) = l1
c:
	z = 8880
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8880), 4)))))
	B = A + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8880), 4))), u(B))
	C = *I(p.Add(a, v(u(l0))+v(k[37])))
	if C == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+v(k[37]))) = 0
j:
	Q = *J(p.Add(a, v(u(l0))+v(k[38])))
	R = j(*U(p.Add(a, v(u(l1))+8)))
	*J(p.Add(a, v(u(l0))+v(k[38]))) = Q + R&131071
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(D))
	E = base.AtomicLoad32_8u(m, l0, i(8844))
	if E != 1 {
		goto k
	}
	F = 0
	base.AtomicStore32_8(m, l0, i(8844), F)
	G = *I(p.Add(a, v(u(l0))+v(k[39])))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = L + 1
k:
	m.G0 = b + 16
	return
a:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l1
	goto c
e:
	*I(p.Add(a, v(u(l0))+v(k[36]))) = l1
	r = q
	goto d
f:
	*I(p.Add(a, v(u(l1))+28)) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, v(u(l1))+32)) = h
	o = d + 32
	if h == 0 {
		q = o
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = l1
	r = o
	goto d
g:
	n = 0
	*I(p.Add(a, v(u(l1))+28)) = n
	g = *I(p.Add(a, v(u(l0))+v(k[35])))
	*I(p.Add(a, v(u(l1))+32)) = g
	if g == n {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = l1
	goto b
h:
	l = Fn54923(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto f
	}
	goto g
i:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(O) <= v(l2) {
		goto g
	}
	c = e
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		*I(p.Add(a, v(u(l1))+32)) = 0
		*I(p.Add(a, v(u(l1))+28)) = c
		q = c + 32
		goto e
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	if v(l2) < v(P) {
		c = f
		goto l
	}
	d = c
	goto f
}
func Fn55041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, q, r, c, f, s, A, C, t, h, D, E, F i
	var G, l, n, H, K, L, N, O, P, Q i
	var R, S, T, d, W, e, w, X, o, g j
	_ = P
	x = m.G0
	b = x - 16
	m.G0 = b
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if R != 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	S = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(2856), 8)))))
	*J(p.Add(a, u(l1))) = S
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1634
	*I(p.Add(a, v(u(b))+8)) = 339915
	T = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = T
	Fn52839(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = l0 + 36
	if q != r {
		goto e
	}
	*J(p.Add(a, u(l1))) = 9223372036854775807
	n = 0
b:
	H = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(H))
	K = base.AtomicLoad32_8u(m, l0, i(28))
	if K != 1 {
		goto f
	}
	L = 0
	base.AtomicStore32_8(m, l0, i(28), L)
	N = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = Q + 1
f:
	m.G0 = b + 16
	return n
a:
	return 0
e:
	c = q
	d = 9223372036854775807
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	W = *J(p.Add(a, u(l1)))
	s = Fn54999(m, f, W, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *J(p.Add(a, v(u(b))+8))
	if e == 9223372036854775807 {
		g = d
		goto h
	}
	if v(d) < v(e) {
		goto i
	}
	w = d
j:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if C != 0 {
		goto c
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if v(e) < v(X) {
		goto c
	}
	t = *I(p.Add(a, u(c)))
	h = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = t
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = D + -1
	Fn9058(m, c)
	a = m.M
	E = Fn54975(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9058(m, E)
	a = m.M
	l = h
k:
	if d == 9223372036854775807 {
		goto l
	}
	o = w
m:
	if l != r {
		c = l
		d = o
		goto g
	}
	g = o
h:
	*J(p.Add(a, u(l1))) = g
	if g == 9223372036854775807 {
		n = s
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = g
	n = s
	goto b
i:
	w = e
	goto j
c:
	G = *I(p.Add(a, v(u(c))+4))
	l = G
	goto k
l:
	o = e
	goto m
}
func Fn55130(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var A, b, B, C, k, D, E, F, d, G, l, n, o, H, e, K i
	var q, r, s, L, N, O, t, P, Q, R, S, w, T, U, V, c i
	var W, f, X, Y, x, Z, aa, y, g, z, h, ab j
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if B != -1 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	k = Fn55069(m, l1, 1, 9223372036854775807, C, W, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 10 {
		c = k
		goto b
	}
d:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 60, 4)))
	f = l2
	d = l3
e:
	if d != 0 {
		goto f
	}
	c = 10
b:
	m.G0 = b + 16
	return c
a:
	return 0
g:
	c = s
	goto b
f:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	Y = *J(p.Add(a, v(u(l1))+40))
	x = X - Y
	if x != 0 {
		g = x
		goto c
	}
	G = *I(p.Add(a, v(u(l1))+28))
	l = 1
	n = G + l
	*I(p.Add(a, v(u(l1))+28)) = n
	o = Fn55069(m, l1, l, 9223372036854775807, n, 2048, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o != 10 {
		c = o
		goto b
	}
	Z = *J(p.Add(a, v(u(l1))+48))
	aa = *J(p.Add(a, v(u(l1))+40))
	y = Z - aa
	if base.B2i32(y == 0) == 0 {
		g = y
		goto c
	}
	c = 11
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11159520
	*I(p.Add(a, v(u(b))+8)) = 23337
	e = Fn9012(m, 16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0
	*J(p.Add(a, u(e))) = f
	*I(p.Add(a, u(b))) = e
	z = base.I64_extend_i32_u(d)
	if v(g) < v(z) {
		goto h
	}
	h = z
i:
	q = base.I32_wrap_i64(h)
	r = 0
	s = Fn55071(m, F, l1, 0, q, r, r, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	S = *I(p.Add(a, v(u(b))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if w == 0 {
		goto k
	}
	T = *I(p.Add(a, u(b)))
	m.T0[w].(func(*base.Module, i))(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto l
	}
k:
	if s == 10 {
		f = h + f
		d = d - q
		goto e
	}
	goto g
j:
	N = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if t == 0 {
		goto m
	}
	P = *I(p.Add(a, u(b)))
	m.T0[t].(func(*base.Module, i))(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
h:
	h = g
	goto i
n:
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
l:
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
func Fn55269(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, A, b, r, B, s, d, t, w, x, y, C, e, f, D, c i
	var g, h, j, l, n, E, F, G, J, o, z, K, L, N, O, P i
	var Q, R, T i
	_ = F
	q = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
	if B < q {
		goto d
	}
	s = 101
e:
	d = r + s
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	C = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = d & (C - e)
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if D <= -1 {
		goto f
	}
	c = y
b:
	if u(c) < u(e) {
		goto g
	}
	g = *I(p.Add(a, v(u(f))+34))
	h = *I(p.Add(a, v(u(f))+4))
	j = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h<<(uint(j)%32) | h&l<<(uint(n)%32) | (i(u(h)>>(uint(n)%32))&l | i(u(h)>>(uint(j)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, v(u(b))+4)) = (e + -1) & d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g<<(uint(j)%32) | g&l<<(uint(n)%32) | (i(u(g)>>(uint(n)%32))&l | i(u(g)>>(uint(j)%32)))
	E = *I(p.Add(a, k[40]))
	F = Fn9386(m, E, 1557723, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 99
	goto e
f:
	if x&65535 == 0 {
		c = q
		goto b
	}
	c = (e + -1) & (d + y)
	goto b
i:
	m.G0 = b + 32
	return Q
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c != 0 {
		goto k
	}
	o = 0
l:
	z = (e + -1) & o
	switch z + -99 {
	case 0, 2:
		goto c
	case 1:
		goto m
	default:
	}
	switch z + -112 {
	case 0, 4:
		goto c
	default:
	}
m:
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Q = Fn53958(m, L, o, N, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
c:
	Fn58989(m, 1444256, 517310, 603)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
k:
	o = f + c
	goto l
j:
	return 0
}
func Fn55893(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, B, C, D, d, E, F, G, H, J, K, L, N, o i
	var h, O, f, l, n, q, r, P, s, Q, g, t, R, w, T, x i
	var U, V, W, y, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, c i
	var am, an j
	_ = ae
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 76, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = Fn11138(m, b, 459957)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = Fn46405(m, C, d, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto f
	}
	N = *I(p.Add(a, u(d)))
	Fn9058(m, N)
	a = m.M
f:
	if F == 0 {
		goto g
	}
	c = 1
a:
	m.G0 = b + 16
	return c
e:
	H = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < J {
		goto h
	}
	K = *I(p.Add(a, u(d)))
	Fn9058(m, K)
	a = m.M
h:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
b:
	return 0
c:
	goto b
g:
	o = 0
	h = *I(p.Add(a, v(u(b))+12))
	if u(h+50800016) < 50800000 {
		c = o
		goto a
	}
	O = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if f == O {
		g = h
		goto i
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	n = *I(p.Add(a, u(f)))
	if l != n {
		goto j
	}
	s = 0
k:
	if s != 0 {
		c = o
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+12))
	g = Q
i:
	t = 0
	if u(g+51200015) < 399999 {
		c = t
		goto a
	}
	R = *I(p.Add(a, k[41]))
	if g == R {
		c = t
		goto a
	}
	w = Fn55980(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	x = base.B2i32(w != 10)
	if w != 10 {
		c = x
		goto a
	}
	U = 0
	V = *I(p.Add(a, k[42]))
	W = *I(p.Add(a, v(u(b))+12))
	y = Fn53429(m, V, W, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 76, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	e = Fn11138(m, b, 140802)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	ae = Fn46345(m, aa, e, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aj {
		goto m
	}
	ak = *I(p.Add(a, u(e)))
	Fn9058(m, ak)
	a = m.M
m:
	Fn53430(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	c = x
	goto a
j:
	q = Fn9494(m, n, h, (l-n)>>2)
	a = m.M
	if q != 0 {
		goto n
	}
	r = l
o:
	P = *I(p.Add(a, v(u(f))+4))
	s = base.B2i32(r != P)
	goto k
n:
	r = q
	goto o
l:
	ag = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ah {
		goto p
	}
	ai = *I(p.Add(a, u(e)))
	Fn9058(m, ai)
	a = m.M
p:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto b
d:
	goto b
}
func Fn55922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, h, c, H, g, j, s, t, w, k, e, x, l, f, y i
	var z, A, J, K, L, n, N, O, P, o, C, Q, R, q, D, E i
	var S, F, T, r i
	_ = K
	G = m.G0
	d = G - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	h = Fn9478(m, l0)
	a = m.M
	c = Fn9055(m, h+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = h
g:
	j = l0 + g
	s = j + -1
	if u(s) < u(l0) {
		goto h
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 47 {
		goto d
	}
	if t == 92 {
		goto d
	}
	w = g + -1
	if u(l0) < u(l0+w) {
		g = w
		goto g
	}
d:
	if u(j+-1) <= u(l0) {
		goto i
	}
	k = j + -2
	if u(k) < u(l0) {
		f = k
		goto b
	}
	e = k
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if x == 47 {
		f = e
		goto b
	}
	if x == 92 {
		f = e
		goto b
	}
	l = e + -1
	if u(l0) <= u(l) {
		e = l
		goto j
	}
	f = l
b:
	y = 1
	z = f + y
	A = l0 + h - z + y
	if A == 0 {
		goto k
	}
	base.MemoryCopy(m, c, z, A)
k:
	J = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c-f+g+-2)), 0, 1))) = b(J)
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	if L != 2 {
		goto m
	}
	n = Fn54009(m, c, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 50, 1))))
	if O&16 != 0 {
		goto e
	}
	Fn9058(m, c)
	a = m.M
	q = n
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	if D == 0 {
		goto c
	}
	E = Fn55919(m, l2, q, D, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(d))+12))
	if F == 0 {
		r = E
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 4))) = F
	r = E
f:
	m.G0 = d + 16
	return r
a:
	return 0
c:
	r = 31
	goto f
h:
	Fn58989(m, 406307, 512983, 654)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn9465(m, c, l0)
	a = m.M
	goto l
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	o = 0
	C = Fn54127(m, P, d+12, c, o, o, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	if C != 0 {
		q = C
		goto n
	}
	goto c
e:
	Fn9058(m, c)
	a = m.M
	goto c
}
func Fn56177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, s, d, c, D, E, F, G, J, K, L, N, O, P, Q, R i
	var t, f, w, g, h, S, j, x, y, e, b, T, k, z, A, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, B, l, C, n, o i
	var ag, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 188, 4)))
	s = l2 + 192
	if r == s {
		goto e
	}
	d = r
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if D != l1 {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+40))
	F = i(*H(p.Add(a, v(u(c))+8)))
	G = Fn53950(m, l2, l3, E, F&1023, l1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(c))+40))
	L = i(*H(p.Add(a, v(u(c))+8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = *I(p.Add(a, v(u(l0))+28))
	Q = Fn56292(m, K, L&1023, N, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
c:
	t = *I(p.Add(a, v(u(d))+4))
	if t == 0 {
		goto g
	}
	f = t
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w != 0 {
		f = w
		goto h
	}
	j = f
i:
	if j != s {
		d = j
		goto f
	}
e:
	x = *I(p.Add(a, v(u(l2))+176))
	y = l2 + 180
	if x == y {
		goto j
	}
	e = x
k:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if T != l1 {
		goto b
	}
	k = l5
	z = l6 + 1
l:
	A = z + -1
	if A == 0 {
		goto m
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if U != b {
		k = k + 4
		z = A
		goto l
	}
b:
	B = *I(p.Add(a, v(u(e))+4))
	if B == 0 {
		goto n
	}
	l = B
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if C != 0 {
		l = C
		goto o
	}
	q = l
p:
	if q != y {
		e = q
		goto k
	}
j:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 300, 4))) = l1
	return 1
a:
	return 0
g:
	g = d
q:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != S {
		g = h
		goto q
	}
	j = h
	goto i
m:
	V = *I(p.Add(a, v(u(b))+24))
	W = i(*H(p.Add(a, v(u(b))+8)))
	X = Fn53950(m, l2, l3, V, W&1023, l1, 1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+24))
	aa = i(*H(p.Add(a, v(u(b))+8)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ad = *I(p.Add(a, v(u(l0))+28))
	ae = Fn56292(m, Z, aa&1023, ab, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	goto b
n:
	n = e
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ag {
		n = o
		goto r
	}
	q = o
	goto p
}
func Fn56334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, T, l, z, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, A, C, ae, D, E, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at j
	_, _, _, _ = V, ae, af, am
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981383
	d = 14087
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Q
	*I(p.Add(a, v(u(b))+8)) = P
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	R = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(R+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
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
	af = Fn9639(m, n, D, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+16))
	aq = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ap, aq&2147483647)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[32]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	al = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	U = Fn9478(m, z)
	a = m.M
	V = Fn7953(m, b+16, z, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+20))
		ac = *I(p.Add(a, v(u(b))+16))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ad
		A = ab
		C = ac
		goto f
	}
	X = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(b))+16))
	aa = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto d
k:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+16))
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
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
func Fn56395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, A, b, r, B, s, d, t, w, x, y, C, e, f, D, c i
	var g, h, j, l, n, E, F, G, J, o, z, K, L, N, O, P i
	var Q, R i
	_ = F
	q = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
	if B < q {
		goto d
	}
	s = 101
e:
	d = r + s
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	C = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = d & (C - e)
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if D <= -1 {
		goto f
	}
	c = y
b:
	if u(c) < u(e) {
		goto g
	}
	g = *I(p.Add(a, v(u(f))+34))
	h = *I(p.Add(a, v(u(f))+4))
	j = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h<<(uint(j)%32) | h&l<<(uint(n)%32) | (i(u(h)>>(uint(n)%32))&l | i(u(h)>>(uint(j)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, v(u(b))+4)) = (e + -1) & d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g<<(uint(j)%32) | g&l<<(uint(n)%32) | (i(u(g)>>(uint(n)%32))&l | i(u(g)>>(uint(j)%32)))
	E = *I(p.Add(a, k[40]))
	F = Fn9386(m, E, 1557723, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 99
	goto e
f:
	if x&65535 == 0 {
		c = q
		goto b
	}
	c = (e + -1) & (d + y)
	goto b
i:
	m.G0 = b + 32
	return P
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c != 0 {
		goto k
	}
	o = 0
l:
	z = (e + -1) & o
	switch z + -99 {
	case 0, 2:
		goto c
	case 1:
		goto m
	default:
	}
	switch z + -112 {
	case 0, 4:
		goto c
	default:
	}
m:
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	P = Fn53958(m, L, o, N, l1, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
c:
	Fn58989(m, 1444256, 518209, 1315)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
k:
	o = f + c
	goto l
j:
	return 0
}
func Fn56569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, x, e, c, y, f, g, z, A, C, D, h, E, k, F i
	var G, H, K, L, N, O, P, Q, l, n, o, R, S, T, U, q i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, r, ap i
	var aq, ar, as, at, s, d, au, t, av, aw, ax, ay, az, aA, aB j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if x != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(464), 8)))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if ar != base.I64_extend_i32_u(e) {
		goto a
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if aq != as {
		goto a
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if at != base.I64_extend_i32_u(l1) {
		goto a
	}
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	if s == 0 {
		goto d
	}
	d = s
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, j) i)(m, g, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = au
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = t
	k = *I(p.Add(a, v(u(b))+12))
	av = *J(p.Add(a, u(h)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	H = m.T0[G].(func(*base.Module, i, j, j) i)(m, k, av, t)
	a = m.M
	if H == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = l1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Fn56568(m, l1, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	l = *I(p.Add(a, v(u(b))+32))
	n = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = n
	o = *I(p.Add(a, v(u(b))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, o, l, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, v(u(b))+32))
	af = *I(p.Add(a, v(u(b))+36))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = *I(p.Add(a, v(u(b))+8))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = *I(p.Add(a, v(u(b))+16))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	aj = *I(p.Add(a, v(u(b))+20))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	ak = *I(p.Add(a, v(u(b))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 44, 4)))
	m.T0[an].(func(*base.Module, i, i, i, i, i, j, j, j, i, i, i, j, j, j, i))(m, q, 1008265, 6, W, Y, aw, ax, ay, ad, ae, ag, az, aA, aB, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = ap + 1
a:
	return 0
d:
	d = base.I64_extend_i32_u(f) | 281474976710656
	goto e
b:
	return 0
}
func Fn56740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, C, f, D, l, d, n, o, g, E, q, F, G i
	var H, h, K, r, e, s, t, w, L, N, x, O, P, Q, y, R i
	var S, T, U i
	var V j
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	f = 8
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 89, 1))))
	l = C<<(uint(f)%32) | D
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l
	d = *I(p.Add(a, v(u(c))+84))
	n = 24
	o = 65280
	g = d<<(uint(n)%32) | d&o<<(uint(f)%32) | (i(u(d)>>(uint(f)%32))&o | i(u(d)>>(uint(n)%32)))
	*I(p.Add(a, v(u(b))+24)) = g
	if g == -1 {
		goto b
	}
	if u(l) <= 37 {
		goto c
	}
b:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	q = c + 84
	if u((E+-1)&q) <= 37 {
		goto d
	}
	if g != -1 {
		goto e
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, v(u(b))+16)) = V
	F = Fn56673(m, b+12, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	H = i(*B(p.Add(a, v(u(c))+88)))
	h = 8
	K = i(*B(p.Add(a, v(u(c))+89)))
	r = H<<(uint(h)%32) | K
	e = *I(p.Add(a, v(u(c))+84))
	s = 24
	t = 65280
	w = e<<(uint(s)%32) | e&t<<(uint(h)%32) | (i(u(e)>>(uint(h)%32))&t | i(u(e)>>(uint(s)%32)))
	if w == -1 {
		goto g
	}
	if u(r) <= 37 {
		goto h
	}
g:
	L = *I(p.Add(a, k[43]))
	if u((L+-1)&q) <= 37 {
		goto i
	}
	*J(p.Add(a, v(u(b))+24)) = base.I64_extend_i32_u(r)<<32 | base.I64_extend_i32_u(w)
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn56741(m, l0, b+24, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Fn54504(m, c+80, x, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = x
j:
	m.G0 = b + 32
	return y
i:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = 0
	goto j
a:
	return 0
}
func Fn56754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, b, F, G, H, d, k, l, n, K, o, L, N, O, P, Q i
	var R, S, T, U, V, e, q, r, s, W, X, t, w, x, Y, y i
	var Z, z, aa, ab, f, A, B, C, g, c, ac, ad, h, ae, af, D i
	var ag i
	var ah j
	E = m.G0
	b = E - 16
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 39, 4)))
	k = 24
	l = 65280
	n = 8
	if u(d<<(uint(k)%32)|d&l<<(uint(n)%32)|(i(u(d)>>(uint(n)%32))&l|i(u(d)>>(uint(k)%32)))) <= u(F) {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l5
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = K
	o = Fn56755(m, b+4, l5, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 184, 4)))
	P = *I(p.Add(a, v(u(b))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 184, 4)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	Fn56715(m, b+4, ah)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 39, 4)))
	q = 24
	r = 65280
	s = 8
	W = *I(p.Add(a, v(u(b))+8))
	Fn57541(m, T+39, e<<(uint(q)%32)|e&r<<(uint(s)%32)|(i(u(e)>>(uint(s)%32))&r|i(u(e)>>(uint(q)%32))), 4, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 49
	w = Q + t
	x = O + t
	Fn57543(m, w, x, l2, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = w + l2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 184, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 39, 4)))
	A = 24
	B = 65280
	C = 8
	g = f<<(uint(A)%32) | f&B<<(uint(C)%32) | (i(u(f)>>(uint(C)%32))&B | i(u(f)>>(uint(A)%32))) - l2
	if u(z) < u(g) {
		goto e
	}
	c = g
f:
	Fn57543(m, y, Z, c, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = ad + c
	h = *I(p.Add(a, u(l4)))
	if u(g) <= u(h) {
		D = h
		goto g
	}
	Fn57543(m, y+c, x+l2+c, g-h, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l4)))
	D = af
g:
	*I(p.Add(a, u(l4))) = D - c
d:
	m.G0 = b + 16
	return o
c:
	Fn58989(m, 295126, 506875, 55)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	c = z
	goto f
}
func Fn57011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, f, t, w, x, c, g, d, y, h, z, l, A, C, n i
	var D, E, F, G, H, K, L, N, O, P, Q, R, T, U, o, W i
	var X, Y, Z, aa, ab, e i
	var ac, ad, q, r, ae j
	_, _, _, _ = y, N, W, X
	s = m.G0
	b = s - 32
	m.G0 = b
	f = 10
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if t != 0 {
		e = f
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 49, 1))))
	if x&1 != 0 {
		e = f
		goto b
	}
	c = 0
	g = *I(p.Add(a, k[43]))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u((c-g)&l2)), 42, 1))))
	y = base.B2i32(d < c)
	if d < c {
		goto d
	}
	h = -5
e:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 1))))
	if d < c {
		goto f
	}
	l = -4
g:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 1))))
	if l2&(g+-1)&-5 == 112 {
		goto h
	}
	Fn57006(m, l1, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 5484
	*I(p.Add(a, v(u(b))+16)) = 512797
	ac = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ac
	n = Fn54415(m, b+24, b+8, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l0 != 1 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 44, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	G = 1
	base.AtomicStore32_8(m, F, i(196), G)
i:
	H = Fn57009(m, 0, l5, l7|l6, l1, i(u(z<<8|A)>>3), l3, l8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	T = 0
	U = i(*B(p.Add(a, k[44])))
	if U&32 == T {
		goto c
	}
	o = 0
	W = 18428344
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(18428344), 8)))))
	r = q + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(18428344), 8))), v(r))
	ae = *J(p.Add(a, k[45]))
	if q < ae {
		goto c
	}
	*J(p.Add(a, k[45])) = r
c:
	X = Fn56864(m, n+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, k[46]))
	Fn56866(m, Z+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
	e = H
b:
	m.G0 = b + 32
	return e
d:
	h = -4
	goto e
f:
	l = -3
	goto g
a:
	return 0
j:
	L = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn56864(m, n+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, P+64)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		{
			m.ExcTag = u(L)
			m.ExcVals[0] = v(ad)
			m.ExcPending = 1
		}
		goto a
	}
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
k:
	m.ExcPending = 0
	m.G0 = b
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
func Fn57111(m *base.Module, l0 int32) {
	a := m.M
	var D, E, b, F, G, H, K, L, N, O, e, P, Q, R, T, U i
	var W, X, Y, f, Z, aa, ab, o, q, ac, ad, ae, af, ag i
	var ah, g, h, c, ai, aj, ak, r, al, l, am, an, s, ao, t, w j
	var ap, x, aq, y, ar, z, as, at, n, au, A, av, aw j
	var C d
	_, _ = D, ad
	D = 0
	E = m.G0
	b = E - 176
	m.G0 = b
	ah = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1680), 8)))))
	C = base.F64_convert_i64_u(ah)
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18426996, 4)))
	g = base.I64_trunc_sat_f64_u(base.F64_mul(C, d(0.05)))&-512 + base.I64_extend_i32_u(F*(G+10)<<2) + 4096
	h = j(v(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(C, d(55)), d(100))))>>9) * 496
	if v(g) < v(h) {
		goto d
	}
	c = h
e:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2760), 8))), v(c))
	H = base.B2i32(v(g) <= v(h))
	base.AtomicStore32_8(m, l0, i(2768), H)
	K = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427046, 1))))
	if L&4 == K {
		goto c
	}
	N = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, N, i(18447256), 8))), v(c))
	ai = *J(p.Add(a, base.MemoryEA(m, 0, 18447264, 8)))
	if c <= ai {
		goto f
	}
	*J(p.Add(a, k[47])) = c
f:
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 18447272, 8)))
	if aj <= c {
		goto c
	}
	*J(p.Add(a, k[48])) = c
c:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1208, 1))))
	if O != 1 {
		goto g
	}
	ak = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2752), 8))), v(ak))
b:
	m.G0 = b + 176
	return
d:
	c = g
	goto e
h:
	Fn58989(m, 13324, 510257, 1167)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < r {
		l = r
		goto i
	}
	al = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	l = al
i:
	am = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2760), 8)))))
	an = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2776), 8)))))
	s = 496
	ao = base.I64_div_u_s(l, s)
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1680), 8)))))
	w = an + am
	ap = base.I64_div_u_s(w, s)
	x = w + ap<<4 + 12
	if v(t) <= v(x) {
		goto h
	}
	e = Fn57140(m, l0, b+168)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	y = (t - x) & -512
	ar = aq + y
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2752), 8))), v(ar))
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if Q != 0 {
		goto b
	}
	z = l + ao<<4 + 12
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2752), 8)))))
	if v(z) <= v(as) {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	m.T0[T].(func(*base.Module, i, j))(m, e, z-y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	at = Fn7923(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2888), 8)))))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2896, 8)))
	A = base.I64_div_u_s(at, j(1000000000))
	if v(A) <= v(n+au) {
		goto b
	}
	av = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l0, i(2888), 8))), base.Ui64(n), base.Ui64(A)))
	if av != n {
		goto b
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	f = m.T0[Y].(func(*base.Module, i) i)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if ab < 0 {
		goto j
	}
	o = f
k:
	*I(p.Add(a, v(u(b))+12)) = o
	aw = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, u(b))) = aw
	q = Fn57114(m, b+16, 2, 14084, b+12, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150336
	ad = Fn59015(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn57110(m, 229566)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
j:
	o = aa
	goto k
}
func Fn57258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, q, h, e, f, r, s, t, g, k, c, w, x, y i
	var z, A, C, D, E, F, d, G, H, K, L, N, O, P, Q, R i
	var T, U, V, l, W, X, Y, Z, aa i
	var ab, ac, ad j
	_, _ = P, W
	n = m.G0
	b = n - 608
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if o == 1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1660, 4)))
	if q == 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(l0))+1656))
	if h != 0 {
		goto f
	}
	e = l0 + 1656
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e == r {
		e = f
		goto g
	}
	c = f
h:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	Fn57238(m, b+56, l0, ab)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = i(*B(p.Add(a, v(u(c))+33)))
	if x != 1 {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	*I(p.Add(a, v(u(b))+84)) = y | 8
i:
	z = *I(p.Add(a, v(u(c))+28))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[A].(func(*base.Module, i, i, i))(m, l1, z, b+56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(c))+24))
	E = *I(p.Add(a, v(u(c))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	d = Fn57273(m, b, D, E, 2, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if H != 1 {
		l = 65
		goto j
	}
	Fn57285(m, b+56, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = Fn57283(m, d, 0, 512, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	l = L
j:
	W = Fn57280(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < Y {
		goto k
	}
	Z = *I(p.Add(a, v(u(b))+72))
	aa = *I(p.Add(a, v(u(b))+80))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
k:
	m.G0 = b + 608
	return l
f:
	g = h
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k != 0 {
		g = k
		goto l
	}
	c = g
	goto h
e:
	Fn58989(m, 1464681, 507661, 1805)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 427958, 507661, 679)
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
	R = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < T {
		goto m
	}
	U = *I(p.Add(a, v(u(b))+72))
	V = *I(p.Add(a, v(u(b))+80))
	Fn9018(m, U, V&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
c:
	O = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn57280(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
}
func Fn57304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, w, b, l, x, y, z, c, A, B, C, d, D, n, o, q i
	var E, r, s, F, G, e, f, g, h i
	var t, H j
	k = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = k
	t = 0
	*J(p.Add(a, v(u(b))+20)) = t
	*I(p.Add(a, v(u(b))+16)) = k
	*J(p.Add(a, v(u(b))+8)) = t
	l = Fn57294(m, l1, 9359917, b+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 10 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l
b:
	g = *I(p.Add(a, v(u(b))+8))
	if g == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = g
	Fn9058(m, g)
	a = m.M
d:
	h = *I(p.Add(a, v(u(b))+20))
	if h == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+24)) = h
	Fn9058(m, h)
	a = m.M
e:
	m.G0 = b + 32
	return
a:
	G = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	Fn9058(m, f)
	a = m.M
g:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return
c:
	y = *I(p.Add(a, v(u(b))+24))
	z = *I(p.Add(a, v(u(b))+20))
	c = z
h:
	if c == y {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = A
	Fn53938(m, b+8, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(b))+4))
	d = Fn57303(m, l1, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 10 {
		goto j
	}
	if d != 1504 {
		n = d
		goto k
	}
	n = 11
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = n
	o = *I(p.Add(a, v(u(b))+8))
	q = *I(p.Add(a, v(u(b))+12))
	Fn57302(m, l0+4, o, q, (q-o)>>2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	c = c + 4
	goto h
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*J(p.Add(a, u(l0))) = 10
	r = *I(p.Add(a, v(u(b))+8))
	s = *I(p.Add(a, v(u(b))+12))
	Fn57302(m, l0+4, r, s, (s-r)>>2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn57361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, T, l, z, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, A, C, ae, D, E, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at j
	_, _, _, _ = V, ae, af, am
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981192
	d = 13896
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Q
	*I(p.Add(a, v(u(b))+8)) = P
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	R = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(R+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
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
	af = Fn9639(m, n, D, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+16))
	aq = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ap, aq&2147483647)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[32]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	al = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	U = Fn9478(m, z)
	a = m.M
	V = Fn7953(m, b+16, z, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+20))
		ac = *I(p.Add(a, v(u(b))+16))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ad
		A = ab
		C = ac
		goto f
	}
	X = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(b))+16))
	aa = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto d
k:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+16))
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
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
func Fn57494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, T, l, z, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, A, C, ae, D, E, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at j
	_, _, _, _ = V, ae, af, am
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981253
	d = 13957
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Q
	*I(p.Add(a, v(u(b))+8)) = P
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	R = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(R+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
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
	af = Fn9639(m, n, D, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+16))
	aq = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ap, aq&2147483647)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[32]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	al = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	U = Fn9478(m, z)
	a = m.M
	V = Fn7953(m, b+16, z, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+20))
		ac = *I(p.Add(a, v(u(b))+16))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ad
		A = ab
		C = ac
		goto f
	}
	X = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(b))+16))
	aa = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto d
k:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+16))
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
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
func Fn57675(m *base.Module) int32 {
	a := m.M
	var q, r, c, s, t, w, x, y, z, A, g, C, h, D, j, e i
	var E, l, F, G, H, J, K, L, N, O, P, Q, R, S, T, f i
	var U, n, o, d i
	_, _, _, _, _ = z, F, H, K, Q
	q = 0
	r = m.G0
	c = r - 272
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = q
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18424872, 4)))
	if s != 0 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424917, 1))))
	if t != 0 {
		d = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+260)) = 0
	base.MemoryCopy(m, c+160, i(11179385), i(100))
	w = 0
	x = *I(p.Add(a, k[49]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, c+160, w, 11179338, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	C = *I(p.Add(a, k[50]))
	h = Fn52325(m, C, c+160, g, c+268, c+264, c+260, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = base.B2i32(h != -1)
	if h != -1 {
		goto e
	}
	e = Fn52838(m, c+8, 1, 12676)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	l = e + 4
	F = Fn9639(m, l, 421064, 36)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9639(m, l, 1337201, 19)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn59015(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	n = *I(p.Add(a, v(u(c))+260))
	if n == 0 {
		goto g
	}
	Fn9058(m, n)
	a = m.M
g:
	o = *I(p.Add(a, v(u(c))+268))
	if o == 0 {
		d = j
		goto b
	}
	Fn9058(m, o)
	a = m.M
	d = j
b:
	m.G0 = c + 272
	return d
h:
	U = 1
	*B(p.Add(a, k[51])) = b(U)
	goto f
d:
	Fn57667(m, c+8, c+268)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+268))
	if f == 0 {
		goto i
	}
	Fn9058(m, f)
	a = m.M
i:
	d = base.B2i32(f != 0)
	goto b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = 0
	O = *I(p.Add(a, k[52]))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, c+160, N)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
c:
	return 0
}
func Fn57942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, g, y, z, e, f, h, k, A, d, C, D, E, l, F i
	var G, H, K, L, n, N, O, P, Q, R, S, T, U, V, W, o i
	var q, X, r, s, Y, t, w, c i
	var Z j
	_, _, _, _, _, _, _ = D, G, K, O, Q, T, V
	x = m.G0
	b = x - 160
	m.G0 = b
	g = 5
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if y&64 == 0 {
		c = g
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if z&6 == 0 {
		c = g
		goto a
	}
	if l2 == 0 {
		goto e
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-1)), 0, 1))))
	if e&64 != 0 {
		h = e
		goto d
	}
	r = e
f:
	if 0 <= base.I32_extend8_s(r) {
		goto g
	}
	c = 1
a:
	m.G0 = b + 160
	return c
d:
	if l2 != 0 {
		goto h
	}
	k = -6
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 1))))
	if -1 < base.I32_extend8_s(h) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11200428
	d = Fn15420(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = 11150416
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = 4294979121
	D = Fn9639(m, d, 1497820, 54)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+16))
	F = Fn9478(m, l)
	a = m.M
	G = Fn9639(m, d, l, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = Fn9639(m, d, 1494900, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+12))
	N = Fn9478(m, n)
	a = m.M
	O = Fn9639(m, d, n, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = Fn9639(m, d, 1256746, 90)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	V = Fn59015(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
j:
	o = A & 255
	if 65 <= u(o) {
		goto k
	}
	if o != 0 {
		goto l
	}
	q = 2
m:
	c = q
	goto a
e:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-5)), 0, 1))))
	if f&64 == 0 {
		r = f
		goto f
	}
	h = f
	goto d
h:
	k = -2
	goto i
b:
	return 0
c:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn59015(m, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
k:
	Fn58989(m, 1427535, 340950, 886)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = 4
	goto m
g:
	s = *I(p.Add(a, v(u(l0))+20))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 1))))
	if Y != 0 {
		goto n
	}
	t = *I(p.Add(a, v(u(s))+52))
	w = 1023
	if !(u(i(u(t)>>20)&w) < u(i(u(t)>>10)&w)) {
		c = 3
		goto a
	}
n:
	c = 0
	goto a
}
func Fn58152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, T, l, z, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, A, C, ae, D, E, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at j
	_, _, _, _ = V, ae, af, am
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981288
	d = 13992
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Q
	*I(p.Add(a, v(u(b))+8)) = P
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = N
	R = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(R+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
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
	af = Fn9639(m, n, D, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+16))
	aq = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ap, aq&2147483647)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[32]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	al = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	U = Fn9478(m, z)
	a = m.M
	V = Fn7953(m, b+16, z, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+20))
		ac = *I(p.Add(a, v(u(b))+16))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ad
		A = ab
		C = ac
		goto f
	}
	X = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(b))+16))
	aa = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto d
k:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+16))
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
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
func Fn59176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, z, A, d, B, n, C, D, E, F, G, e, c, f i
	var g, o, h, H, J, K, q, L, N, j, r, O, P, Q, s, R i
	var S, t, T, w, U, V, W, X, l i
	_, _, _ = y, P, W
	x = m.G0
	b = x - 112
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 112
	*I(p.Add(a, u(b))) = 878368812
	y = Fn60590(m, b, l1, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < A {
		l = 0
		goto b
	}
	d = l3 << 2
	if d != 0 {
		goto d
	}
	c = 11206224
e:
	if l3 < 1 {
		goto f
	}
	f = l2
	g = c
	o = l3
g:
	h = Fn60590(m, 0, f, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l4)))
	if 0 < J {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(h))+8)) = K | 8
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = h
	q = o + -1
	if q != 0 {
		f = f + 64
		g = g + 4
		o = q
		goto g
	}
	L = Fn59177(m, l0, b, c, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = c
	r = l3
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn60589(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = r + -1
	if s != 0 {
		j = j + 4
		r = s
		goto i
	}
	t = L
j:
	if c == 11206224 {
		goto c
	}
	T = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if w == T {
		goto k
	}
	U = *I(p.Add(a, k[53]))
	m.T0[w].(func(*base.Module, i, i))(m, U, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = Fn60589(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = t
b:
	m.G0 = b + 112
	return l
a:
	return 0
f:
	R = Fn59177(m, l0, b, c, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = R
	goto j
l:
	*I(p.Add(a, u(l4))) = 7
	l = 0
	goto b
d:
	B = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if n == B {
		goto m
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	D = m.T0[n].(func(*base.Module, i, i) i)(m, C, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
n:
	if e == 0 {
		goto l
	}
	c = e
	goto e
m:
	F = Fn9055(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
	goto n
k:
	Fn9058(m, c)
	a = m.M
	goto c
}
func Fn59577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, D, c, t, E, w, F, e, G, x, H, f, J, g, y, h i
	var k, K, l, z, d, L, N, A, n, O, o, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, q, ad, ae, C, af, ag, r i
	var ah, ai, aj j
	_, _, _, _, _ = T, W, Z, ad, af
	s = 0
	D = m.G0
	c = D - 128
	m.G0 = c
	t = l0 + -23
	if 15 < u(t) {
		r = s
		goto c
	}
	if i(1)<<(uint(t)%32)&32803 == 0 {
		r = s
		goto c
	}
	Fn59576(m, c+64, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	w = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w < F {
		C = w
		goto e
	}
	e = c + 8
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(G)
	*I(p.Add(a, v(u(e))+4)) = 40
	*I(p.Add(a, u(e))) = c + 17
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = x
	H = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(x)
	f = Fn59305(m, c+8, c+64, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, v(u(c))+60))
	h = y
f:
	if 1 <= h {
		goto g
	}
	l = -1
h:
	z = 0
	if z < l {
		goto i
	}
	d = z
j:
	if y <= d {
		A = g
		goto k
	}
	*I(p.Add(a, v(u(c))+60)) = d
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 1))) = b(L)
	N = *I(p.Add(a, u(f)))
	A = N
k:
	n = Fn60464(m, 0, 207467, A, 2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	o = 0
	P = *I(p.Add(a, u(l1)))
	if o < P {
		goto l
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	Q = Fn59578(m, n, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	q = Q
d:
	ad = Fn59114(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = q
e:
	af = Fn60353(m, c+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = C
c:
	m.G0 = c + 128
	return r
a:
	return 0
l:
	if n == 0 {
		q = o
		goto d
	}
	Fn60451(m, n, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto n
	}
	q = o
	goto d
o:
	Y = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn60353(m, c+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
b:
	V = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn59114(m, c+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto o
p:
	l = k
	goto h
g:
	k = h + -1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+g)), 0, 1))))
	if K != 46 {
		h = k
		goto f
	}
	goto p
i:
	d = l
	goto j
m:
	S = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn59340(m, c+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto b
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var V, y, z, W, e, k, f, l, A, X, Y, C, D, d, g, Z i
	var aa, n, ab, E, ac, F, G, r, J, K, ad, s, L, N, ae, O i
	var af, P, Q, ag, o, j, b, q, ah, R, c, ai, aj, ak, al, am i
	var S, an, ao, ap, aq, t, w, ar, as, x, U, at, h i
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if 0 < V {
		goto b
	}
	if u(l2) <= u(l1) {
		h = l1
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if l3 == 0 {
		goto j
	}
	z = 65535
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))))
	if u(y&z) < u(W&z) {
		h = l1
		goto a
	}
j:
	e = l1
	k = y
g:
	f = k & 65535
	l = e + 2
	if k&63488 == 55296 {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X+i(u(f)>>5)&2046)), 0, 2))))
	o = A
	j = f
	b = l
	q = f&63 + Y
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+q<<1)), 0, 2))))
	if l3 == 0 {
		goto l
	}
	c = R & 65535
	ai = i(*H(p.Add(a, v(u(l0))+18)))
	if u(c) < u(ai) {
		h = e
		goto a
	}
	aj = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(aj) {
		goto m
	}
	ak = i(*H(p.Add(a, v(u(l0))+26)))
	if u(c) < u(ak&65535) {
		h = e
		goto a
	}
m:
	al = Fn59653(m, l0, j, c, l5, l6)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	if al == 0 {
		goto b
	}
	S = 0
	if c&1 == S {
		t = S
		goto d
	}
	if c != 1 {
		goto n
	}
	w = 1
i:
	if w != 0 {
		goto e
	}
	if u(l2) <= u(b) {
		goto e
	}
o:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if l3 == 0 {
		e = b
		k = x
		goto g
	}
	U = 65535
	at = i(*H(p.Add(a, v(u(l0))+6)))
	if u(at&U) <= u(x&U) {
		e = b
		k = x
		goto g
	}
	h = b
a:
	return h
b:
	return 0
k:
	if f&1024 != 0 {
		goto f
	}
	if l == l2 {
		goto f
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if C&64512 != 56320 {
		goto f
	}
	D = e + 4
	d = f<<10 + C + -56613888
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if d < Z {
		goto p
	}
	aa = *I(p.Add(a, v(u(g))+12))
	o = g
	j = d
	b = D
	q = aa + -2
	goto c
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	o = Q
	j = f
	b = l
	q = ag + -1
	goto c
p:
	n = *I(p.Add(a, u(g)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 1))))
	if ab != 0 {
		goto q
	}
	E = 2040
r:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+d>>14<<1+E)), 0, 2))))
	F = i(*T(p.Add(a, base.MemoryEA(m, v(u(n+i(u(d)>>8)&62+ac<<1)), 0, 2))))
	G = F & 65535
	r = i(u(d) >> 4)
	J = r & 31
	if F < 0 {
		goto s
	}
	K = 1
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+J<<(uint(K)%32)+G<<(uint(K)%32))), 0, 2))))
	P = ad
t:
	o = g
	j = d
	b = D
	q = P + d&15
	goto c
q:
	E = 128
	goto r
s:
	s = 1
	L = 2
	N = n + G&32767<<(uint(s)%32) + r&24<<(uint(s)%32) + i(u(J)>>(uint(L)%32))&6
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	O = r & 7 << (uint(s) % 32)
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+O)), 2, 2))))
	P = ae<<(uint(O+L)%32)&196608 | af
	goto t
e:
	h = b
	goto a
l:
	ar = Fn59653(m, l0, j, R&65535, l5, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto h
	}
	if ar == 0 {
		goto b
	}
	if u(b) < u(l2) {
		goto o
	}
	goto e
h:
	return 0
d:
	w = t
	goto i
n:
	if l4 == 0 {
		t = 1
		goto d
	}
	an = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(an) {
		goto u
	}
	ao = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(ao&65535) <= u(c)) {
		w = base.B2i32(u(c&6) < 3)
		goto i
	}
u:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap+c&65534)), 0, 2))))
	t = base.B2i32(u(aq) < 512)
	goto d
}
func Fn59806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, r, k, f, s, d, t, w, x, y, z, l, n, A, g i
	var B, C, D, E, c, F, G, H, J, K, L, N, O, P, Q, R i
	var o, S, T, V, W, X, Y, b, Z, aa, ab, ac, h i
	var ad, ae, af j
	e = m.G0
	if l1 == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < q {
		goto e
	}
	Fn60173(m, 18525888)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if k != 0 {
		l = k
		goto j
	}
	f = Fn60392(m, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		c = l1
		goto b
	}
	if f == 0 {
		goto k
	}
	d = Fn60621(m, f, 24359, 0, 8, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	z = *I(p.Add(a, u(l2)))
	if 1 <= z {
		goto m
	}
	*I(p.Add(a, v(u(l0))+76)) = d
	l = d
j:
	n = 0
	Fn60634(m, l, l1, n, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		c = n
		goto b
	}
	g = 0
	B = *I(p.Add(a, u(l2)))
	if g < B {
		goto n
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 4)))
	m.T0[D].(func(*base.Module, i))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		c = g
		goto b
	}
n:
	o = 0
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(18525912), 4)))))
	Fn8040(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		b = g
		goto a
	}
	V = *I(p.Add(a, u(l2)))
	if 0 < V {
		h = o
		goto f
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	m.T0[X].(func(*base.Module, i))(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		b = 0
		goto a
	}
	h = l1
f:
	return h
a:
	Z = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if b == 0 {
		goto o
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
o:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
c:
	return 0
g:
	h = 0
	goto f
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto g
d:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		b = l1
		goto a
	}
	goto h
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto d
b:
	F = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		b = c
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	b = c
	goto a
k:
	y = *I(p.Add(a, u(l2)))
	if 0 < y {
		goto d
	}
	*I(p.Add(a, u(l2))) = 7
	goto d
e:
	if l1 == 0 {
		goto g
	}
	goto h
i:
	b = l1
	goto a
l:
	w = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		c = l1
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	c = l1
	goto b
	goto c
}
func Fn60144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, z, d, e, f, A, q, C, D, E, F, G, g, h, r, l i
	var s, t, H, J, n, K, w, L, N, O, c, P, Q, R, S, x i
	var T, U, V, W, X, Y, Z, aa, y, ab i
	var ac, ad j
	_, _ = U, X
	o = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if z != d {
		goto e
	}
	if d == 8 {
		goto f
	}
	e = d << 1
g:
	if e < 1 {
		goto c
	}
	f = e << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if d < 1 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if d < r {
		goto j
	}
	l = r
k:
	if l < e {
		goto l
	}
	s = e
m:
	t = s << 2
	if t == 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, H, t)
d:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if J == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 11206224 {
		goto b
	}
	K = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if w == K {
		goto n
	}
	L = *I(p.Add(a, k[53]))
	m.T0[w].(func(*base.Module, i, i))(m, L, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = 1
	*B(p.Add(a, v(u(l0))+12)) = b(O)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	c = Fn60392(m, 56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(S)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = x
	T = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(x)
	U = Fn59301(m, c, R, Q, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto p
	}
o:
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = y + 1
	ab = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+y<<2)), 0, 4))) = c
	return c
c:
	return 0
f:
	e = 32
	goto g
h:
	A = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == A {
		goto q
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	D = m.T0[q].(func(*base.Module, i, i) i)(m, C, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
r:
	if g == 0 {
		goto c
	}
	h = g
	goto i
q:
	F = Fn9055(m, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = F
		goto r
	}
a:
	return 0
j:
	l = d
	goto k
l:
	s = l
	goto m
n:
	Fn9058(m, n)
	a = m.M
	goto b
s:
	Z = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn60393(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
p:
	W = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	X = Fn59114(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto s
	goto a
}
func Fn60152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, z, d, e, f, A, q, C, D, E, F, G, g, h, r, l i
	var s, t, H, J, n, K, w, L, N, O, c, P, Q, R, S, x i
	var T, U, V, W, X, Y, Z, aa, y, ab i
	var ac, ad j
	_, _ = U, X
	o = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if z != d {
		goto e
	}
	if d == 8 {
		goto f
	}
	e = d << 1
g:
	if e < 1 {
		goto c
	}
	f = e << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if d < 1 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if d < r {
		goto j
	}
	l = r
k:
	if l < e {
		goto l
	}
	s = e
m:
	t = s << 2
	if t == 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, H, t)
d:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if J == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 11206224 {
		goto b
	}
	K = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if w == K {
		goto n
	}
	L = *I(p.Add(a, k[53]))
	m.T0[w].(func(*base.Module, i, i))(m, L, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = 1
	*B(p.Add(a, v(u(l0))+12)) = b(O)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	c = Fn60392(m, 56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(S)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = x
	T = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(x)
	U = Fn59301(m, c, R, Q, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto p
	}
o:
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = y + 1
	ab = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+y<<2)), 0, 4))) = c
	return c
c:
	return 0
f:
	e = 32
	goto g
h:
	A = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == A {
		goto q
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	D = m.T0[q].(func(*base.Module, i, i) i)(m, C, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
r:
	if g == 0 {
		goto c
	}
	h = g
	goto i
q:
	F = Fn9055(m, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = F
		goto r
	}
a:
	return 0
j:
	l = d
	goto k
l:
	s = l
	goto m
n:
	Fn9058(m, n)
	a = m.M
	goto b
s:
	Z = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn60393(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
p:
	W = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	X = Fn59114(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto s
	goto a
}
func Fn60482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, E, c, A, F, G, H, J, K, L, N, l, O, C, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var d, n, ah, e, ai, f, aj, ak, o, q, r, al, am, an, g, s i
	var ao, h, ap, k, aq, ar, t, w, x, y, D, as, at, au, av, aw i
	var ax, ay i
	var az, aA, aB j
	_, _, _, _, _, _, _, _, _, _ = G, K, Y, ab, ae, ak, al, ar, au, ax
	z = 0
	E = m.G0
	c = E - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(z)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = A
	F = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(A)
	G = Fn59301(m, l0, 259288, 4, c+60)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if N == 0 {
		goto c
	}
	l = c + 4
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(l))+4)) = 40
	*I(p.Add(a, u(l))) = c + 13
	C = 0
	*I(p.Add(a, v(u(c))+56)) = C
	P = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(C)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	S = Fn59301(m, c+4, Q, R, c+60)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = Fn59301(m, S, 545311, 1, c+60)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+52))
	Y = Fn59301(m, U, W, X, c+60)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(c))+60))
	if ad < 1 {
		goto h
	}
	ae = Fn59114(m, c+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.G0 = c + 64
	return
g:
	J = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59114(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
a:
	return
e:
	aw = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn59114(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
f:
	D = 0
	*I(p.Add(a, v(u(l0))+52)) = D
	as = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(D)
	at = Fn9478(m, y)
	a = m.M
	au = Fn59301(m, l0, y, at, c+60)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	goto d
c:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = 11524704
	s = 11533064
i:
	ao = base.I32_div_s((s-g)>>2, i(4))
	h = g + ao<<3
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = Fn9471(m, an, 11519888+ap)
	a = m.M
	if k != 0 {
		goto j
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	x = 11524096 + aq
k:
	if x == 0 {
		goto d
	}
	y = x
	goto f
b:
	aa = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = Fn59114(m, c+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto e
h:
	ag = *I(p.Add(a, v(u(c))+4))
	d = 11524704
	n = 11533064
l:
	ah = base.I32_div_s((n-d)>>2, i(4))
	e = d + ah<<3
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = Fn9471(m, ag, 11519888+ai)
	a = m.M
	if f != 0 {
		goto m
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = 11524096 + aj
n:
	al = Fn59114(m, c+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if r != 0 {
		y = r
		goto f
	}
	goto c
o:
	r = 0
	goto n
m:
	ak = base.B2i32(f < 0)
	if f < 0 {
		goto p
	}
	o = e + 8
q:
	if f < 0 {
		goto r
	}
	q = n
s:
	if u(o) < u(q) {
		d = o
		n = q
		goto l
	}
	goto o
p:
	o = d
	goto q
r:
	q = e
	goto s
t:
	x = 0
	goto k
j:
	ar = base.B2i32(k < 0)
	if k < 0 {
		goto u
	}
	t = h + 8
v:
	if k < 0 {
		goto w
	}
	w = s
x:
	if u(t) < u(w) {
		g = t
		s = w
		goto i
	}
	goto t
u:
	t = g
	goto v
w:
	w = h
	goto x
}
func Fn60528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, n, D, o, q, r, s, E, t, f, g, F, d, c, w, x i
	var y, G, I, j, z, k, l, A, J, B, C, e i
	b = l3
	n = -1
	if n < b {
		goto h
	}
	if l7 == 0 {
		goto i
	}
	Fn59312(m, l7, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
i:
	if l6&16384 != 0 {
		goto e
	}
	o = b ^ -1
	if l2 <= l1 {
		goto f
	}
	if u(b) < 4294901760 {
		goto f
	}
	q = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<(uint(q)%32))), 0, 2))) = h(o)
	return l1 + q
e:
	return l1
a:
	return e
b:
	if l1^2147483647 < d {
		e = -1
		goto a
	}
	if l2 <= l1 {
		goto c
	}
	if c < 0 {
		goto j
	}
	if 65535 < u(c) {
		goto k
	}
	w = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<(uint(w)%32))), 0, 2))) = h(c)
	return l1 + w
f:
	d = l5
	c = o
	goto b
h:
	if 32 <= u(b) {
		goto l
	}
	f = b
	g = n
m:
	if l7 == 0 {
		d = f
		c = g
		goto b
	}
	Fn59315(m, l7, l5, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = f
		c = g
		goto b
	}
d:
	return 0
l:
	if l2 <= l1 {
		goto g
	}
	if 65535 < u(b) {
		goto g
	}
	r = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<(uint(r)%32))), 0, 2))) = h(b)
	s = l1 + r
	if l7 == 0 {
		e = s
		goto a
	}
	Fn59315(m, l7, l5, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	return s
g:
	if u(b) < 65536 {
		goto n
	}
	t = 2
o:
	f = t
	g = b
	goto m
n:
	t = 1
	goto o
c:
	e = d + l1
	goto a
j:
	j = d + l1
	if l2 < j {
		e = j
		goto a
	}
	if d < 1 {
		goto e
	}
	z = 1
	k = l0 + l1<<(uint(z)%32)
	l = l4
	A = d + z
p:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(J)
	B = 2
	C = A + -1
	if 1 < u(C) {
		k = k + B
		l = l + B
		A = C
		goto p
	}
	e = j
	goto a
k:
	if 1114111 < u(c) {
		goto c
	}
	x = l1 + 1
	if l2 <= x {
		goto c
	}
	y = 1
	G = c&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+x<<(uint(y)%32))), 0, 2))) = h(G)
	I = i(u(c)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<(uint(y)%32))), 0, 2))) = h(I)
	return l1 + 2
}
func Fn61284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, b, x, af, y, z, A, C, D, g, h, E, F, j, G, H i
	var ag, d, ah, c, e, k, ai, aj, J, ak, K, L, N, O, l, n i
	var P, Q, o, R, f, q, r, S, T, U, V, W, s, t, X, Y i
	var al, Z, am, aa, ab, ac, ad, an, ao, ap, aq, ar, w i
	ae = m.G0
	b = ae - 528
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 4)))
	af = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	z = 0
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if A == z {
		j = z
		goto d
	}
	C = 0
	D = A
	g = l1
e:
	if D&255 == 47 {
		goto f
	}
	h = C
g:
	E = g + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 0 {
		C = h
		D = F
		g = E
		goto e
	}
	j = h
d:
	G = 128
	H = 4
	ag = *I(p.Add(a, v(u(l3))+132))
	d = Fn13858(m, y+H, ag<<2+H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d == 0 {
		w = G
		goto b
	}
	if x == 0 {
		ac = d
		goto h
	}
	if j != 0 {
		goto i
	}
	c = 0
j:
	e = x
	k = d
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	J = Fn26991(m, b, 512, ai, aj, 9359917, 0, b+527)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if L == K {
		o = K
		goto l
	}
	N = 0
	O = L
	l = b
m:
	if O&255 == 47 {
		goto n
	}
	n = N
o:
	P = l + 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 0 {
		N = n
		O = Q
		l = P
		goto m
	}
	o = n
l:
	if o != 0 {
		goto p
	}
	R = 0
q:
	if R != c {
		X = b
		Y = J
		goto r
	}
	f = 0
	if c == f {
		s = f
		goto c
	}
	q = b
	r = l1
	S = c
s:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if T != U {
		goto t
	}
	V = 1
	W = S + -1
	if W != 0 {
		q = q + V
		r = r + V
		S = W
		goto s
	}
	s = f
c:
	if s != 0 {
		goto u
	}
	t = c
v:
	X = b + t
	Y = J - t
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Z = Fn52155(m, al, X, Y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if Z == 0 {
		w = G
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Z
	aa = k + 4
	ab = *I(p.Add(a, u(e)))
	if ab != 0 {
		e = ab
		k = aa
		goto k
	}
	ac = aa
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 0
	ad = 9359917
	an = Fn52070(m, b, l1, ad, ad, 276)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	aq = Fn61304(m, an, d, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = aq
b:
	m.G0 = b + 528
	return w
f:
	h = g
	goto g
a:
	return 0
i:
	c = j - l1 + 1
	goto j
n:
	n = l
	goto o
p:
	R = o - b + 1
	goto q
t:
	s = T - U
	goto c
u:
	t = f
	goto v
}
func Fn61731(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, A, C, n, D, E, o, F, q, r, G, H, s, J, K i
	var L, t, w, N, O, P, d, x, h, j, e, Q, R, y, S, z i
	var T, f, V, W, X, Y, Z, aa, ab, ac, g i
	_, _, _ = D, G, R
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18690432, 4))) = l0
	*B(p.Add(a, k[54])) = b(c)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18690112), 4))), u(c))
	*I(p.Add(a, k[55])) = c
	*I(p.Add(a, k[56])) = c
	*I(p.Add(a, k[57])) = c
	if l0 == c {
		g = c
		goto a
	}
	l = Fn61769(m, 18660480, l0, 1456, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, k[56])) = l
	if l == 0 {
		goto c
	}
	C = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	if n == C {
		goto d
	}
	D = 0
	E = *I(p.Add(a, k[58]))
	o = Fn61769(m, 18660736, E, n, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, k[55])) = o
	if o == 0 {
		goto c
	}
d:
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	if r == q {
		goto e
	}
	G = 0
	H = *I(p.Add(a, k[58]))
	s = Fn61769(m, 18660992, H, r, 32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, k[57])) = s
	if s == 0 {
		goto c
	}
e:
	K = 0
	L = *I(p.Add(a, k[58]))
	if L == K {
		g = q
		goto a
	}
	t = 0
	w = *I(p.Add(a, k[59]))
	N = *I(p.Add(a, k[56]))
	O = *I(p.Add(a, k[57]))
	P = *I(p.Add(a, k[55]))
	d = 876
	x = N
	h = P
	j = t
f:
	e = x + d
	*I(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4))) = h
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 1))) = b(Q)
	base.MemoryFill(m, e+12, i(0), i(40))
	R = 0
	y = *I(p.Add(a, k[56]))
	S = *I(p.Add(a, k[60]))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+d)), 0, 4))) = O + S*j
	z = j + 1
	T = *I(p.Add(a, k[58]))
	if u(z) < u(T) {
		d = d + 1456
		x = y
		h = h + w
		j = z
		goto f
	}
	g = t
a:
	return g
b:
	return 0
c:
	f = 0
	V = *I(p.Add(a, k[58]))
	W = *I(p.Add(a, k[56]))
	Fn61770(m, 18660480, V, 1456, W)
	a = m.M
	X = *I(p.Add(a, k[58]))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	Z = *I(p.Add(a, k[55]))
	Fn61770(m, 18660736, X, Y, Z)
	a = m.M
	aa = *I(p.Add(a, k[58]))
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	ac = *I(p.Add(a, k[57]))
	Fn61770(m, 18660992, aa, ab, ac)
	a = m.M
	*I(p.Add(a, k[55])) = f
	*I(p.Add(a, k[56])) = f
	*I(p.Add(a, k[57])) = f
	*I(p.Add(a, k[58])) = f
	g = 1
	goto a
}
func Fn61942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, e, f, Y, y, g, q, Z, aa, ab, z, ac, A, C, ad i
	var D, ae, af, ag, E, ah, F, ai, G, r, K, s, c, t, d, L i
	var N, O, P, l, n, Q, R, aj, S, ak, al, o, am, an, b, ao i
	var ap, aq, ar, T, as, at, au, V, av, aw, ax, ay, az, w i
	var x j
	_ = av
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18699080, 4)))
	if X == W {
		goto d
	}
	e = 164
	f = 1
e:
	Y = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	g = y + e
	q = g + -8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if Z == Y {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	if z != 0 {
		goto g
	}
	A = 0
h:
	if u(A+-1) < u(aa) {
		C = 136
		goto i
	}
f:
	C = 128
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y+C+e+-140)), 0, 4)))
	if ad != l1 {
		goto j
	}
	D = g + -140
	ae = *I(p.Add(a, u(q)))
	if ae == 0 {
		r = D
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	if E != 0 {
		goto l
	}
	F = 0
m:
	ai = *I(p.Add(a, u(q)))
	if u(F+-1) < u(af) {
		goto n
	}
	G = D
o:
	r = G
k:
	if l1 != 0 {
		goto p
	}
	S = 0
q:
	if S == 0 {
		w = f
		goto a
	}
j:
	ak = *I(p.Add(a, k[61]))
	if u(f) < u(ak) {
		e = e + 256
		f = f + 1
		goto e
	}
d:
	al = 0
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, al, i(18701356), 4))), base.Ui32(i(1))))
	am = *I(p.Add(a, k[61]))
	if u(am) <= u(o) {
		goto r
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = an + o<<8
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn61902(m, b, l0, l1, ao, ap, aq, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = x
	*J(p.Add(a, v(u(b))+192)) = -1
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = T
	*H(p.Add(a, v(u(b))+4)) = h(T)
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18701312, 4)))
	at = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = at & 37
	*I(p.Add(a, v(u(b))+20)) = as + o
	Fn61903(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	V = 1
	av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4))), base.Ui32(V)))
	return o + V
a:
	return w
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1968, 4)))
	A = ac
	goto h
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1968, 4)))
	F = ah
	goto m
n:
	G = ai
	goto o
p:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != 0 {
		goto s
	}
	Q = l0
	R = 0
t:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	S = R - aj
	goto q
s:
	s = r + 1
	c = l0
	t = l1 + -1
	d = K
u:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != L {
		l = c
		n = d
		goto b
	}
	if L == 0 {
		l = c
		n = d
		goto b
	}
	if t == 0 {
		l = c
		n = d
		goto b
	}
	N = 1
	O = c + N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if P != 0 {
		s = s + N
		c = O
		t = t + -1
		d = P
		goto u
	}
	l = O
	n = 0
b:
	Q = l
	R = n & 255
	goto t
r:
	aw = 0
	ax = i(*B(p.Add(a, k[62])))
	if ax != 1 {
		w = aw
		goto a
	}
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18699084, 4)))
	*I(p.Add(a, k[63])) = az + 1
	w = ay
	goto a
c:
	return 0
}
func Fn61943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, e, f, Y, y, g, q, Z, aa, ab, z, ac, A, C, ad i
	var D, ae, af, ag, E, ah, F, ai, G, r, K, s, c, t, d, L i
	var N, O, P, l, n, Q, R, aj, S, ak, al, o, am, an, b, ao i
	var ap, aq, ar, T, as, at, au, V, av, aw, ax, ay, az, w i
	var x j
	_ = av
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18699088, 4)))
	if X == W {
		goto d
	}
	e = 164
	f = 1
e:
	Y = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	g = y + e
	q = g + -8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if Z == Y {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	if z != 0 {
		goto g
	}
	A = 0
h:
	if u(A+-1) < u(aa) {
		C = 136
		goto i
	}
f:
	C = 128
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y+C+e+-140)), 0, 4)))
	if ad != l1 {
		goto j
	}
	D = g + -140
	ae = *I(p.Add(a, u(q)))
	if ae == 0 {
		r = D
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	if E != 0 {
		goto l
	}
	F = 0
m:
	ai = *I(p.Add(a, u(q)))
	if u(F+-1) < u(af) {
		goto n
	}
	G = D
o:
	r = G
k:
	if l1 != 0 {
		goto p
	}
	S = 0
q:
	if S == 0 {
		w = f
		goto a
	}
j:
	ak = *I(p.Add(a, k[64]))
	if u(f) < u(ak) {
		e = e + 256
		f = f + 1
		goto e
	}
d:
	al = 0
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, al, i(18701364), 4))), base.Ui32(i(1))))
	am = *I(p.Add(a, k[64]))
	if u(am) <= u(o) {
		goto r
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = an + o<<8
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn61902(m, b, l0, l1, ao, ap, aq, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = x
	*J(p.Add(a, v(u(b))+192)) = -1
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = T
	*H(p.Add(a, v(u(b))+4)) = h(T)
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18701316, 4)))
	at = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = at & 309
	*I(p.Add(a, v(u(b))+20)) = as + o
	Fn61903(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	V = 1
	av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4))), base.Ui32(V)))
	return o + V
a:
	return w
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1968, 4)))
	A = ac
	goto h
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1968, 4)))
	F = ah
	goto m
n:
	G = ai
	goto o
p:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != 0 {
		goto s
	}
	Q = l0
	R = 0
t:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	S = R - aj
	goto q
s:
	s = r + 1
	c = l0
	t = l1 + -1
	d = K
u:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != L {
		l = c
		n = d
		goto b
	}
	if L == 0 {
		l = c
		n = d
		goto b
	}
	if t == 0 {
		l = c
		n = d
		goto b
	}
	N = 1
	O = c + N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if P != 0 {
		s = s + N
		c = O
		t = t + -1
		d = P
		goto u
	}
	l = O
	n = 0
b:
	Q = l
	R = n & 255
	goto t
r:
	aw = 0
	ax = i(*B(p.Add(a, k[62])))
	if ax != 1 {
		w = aw
		goto a
	}
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18699092, 4)))
	*I(p.Add(a, k[65])) = az + 1
	w = ay
	goto a
c:
	return 0
}
func Fn62112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, af, c, P, ag, ah, C, ai, Q, j, k, D, E, d, F, l i
	var R, n, S, o, e, G, H, q, T, r, V, s, f, J, K, t i
	var W, w, X, x, g, L, N, O, y, Y, z, Z, A, aa, aj, ab i
	var ak, al, am, an, ac, ad, ae i
	h = 0
	af = m.G0
	c = af - 928
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 4))) = h
	*B(p.Add(a, v(u(c))+468)) = b(h)
	*I(p.Add(a, v(u(c))+564)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 924, 4))) = h
	*B(p.Add(a, v(u(c))+568)) = b(h)
	*B(p.Add(a, v(u(c))+828)) = b(h)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	if P != 0 {
		j = P
		goto n
	}
	ag = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if ah == ag {
		goto q
	}
	C = Fn52043(m, 18711016)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+476)) = C
	if C != 0 {
		j = C
		goto n
	}
q:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(Q)
r:
	m.G0 = c + 928
	return
n:
	k = 1
	*I(p.Add(a, v(u(c))+464)) = k
	D = 37
	*B(p.Add(a, v(u(c))+368)) = b(D)
	*I(p.Add(a, v(u(c))+364)) = k
	*B(p.Add(a, v(u(c))+108)) = b(D)
	*I(p.Add(a, v(u(c))+104)) = k
	*B(p.Add(a, v(u(c))+8)) = b(D)
	E = k
s:
	switch E + -1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	}
a:
	aa = Fn52062(m, 18710996, j, c+468, 460)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto o
	}
	if u(aa) < 2 {
		goto x
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(8), 4))), u(ak))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 464, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(al)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 465, 1))))
	ae = am
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ae)
	goto r
o:
	return
p:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ad)
	ae = ad
	goto y
w:
	g = c + 468
	L = c + 368
	N = c + 108
	O = c + 8
	if g == L {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 96, 4)))
	if 95 < u(y+-1) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = y
	if y == 0 {
		goto b
	}
	base.MemoryCopy(m, g, L, y)
b:
	Y = c + 568
	if Y == N {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 256, 4)))
	if 254 < u(z+-1) {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 356, 4))) = z
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, Y, N, z)
c:
	Z = c + 828
	if Z == O {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 4)))
	if 95 < u(A+-1) {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 456, 4))) = A
	if A == 0 {
		goto d
	}
	base.MemoryCopy(m, Z, O, A)
C:
	goto a
v:
	f = c + 468
	J = c + 368
	K = c + 8
	if f == J {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 96, 4)))
	if 95 < u(t+-1) {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = t
	if t == 0 {
		goto e
	}
	base.MemoryCopy(m, f, J, t)
e:
	W = c + 568
	if W == l2 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 256, 4)))
	if 254 < u(w+-1) {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 356, 4))) = w
	if w == 0 {
		goto f
	}
	base.MemoryCopy(m, W, l2, w)
f:
	X = c + 828
	if X == K {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 96, 4)))
	if 95 < u(x+-1) {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 456, 4))) = x
	if x == 0 {
		goto g
	}
	base.MemoryCopy(m, X, K, x)
G:
	goto a
u:
	e = c + 468
	G = c + 108
	H = c + 8
	if e == l1 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 95 < u(q+-1) {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = q
	if q == 0 {
		goto h
	}
	base.MemoryCopy(m, e, l1, q)
h:
	T = c + 568
	if T == G {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 256, 4)))
	if 254 < u(r+-1) {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 356, 4))) = r
	if r == 0 {
		goto i
	}
	base.MemoryCopy(m, T, G, r)
i:
	V = c + 828
	if V == H {
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4)))
	if 95 < u(s+-1) {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 456, 4))) = s
	if s == 0 {
		goto j
	}
	base.MemoryCopy(m, V, H, s)
K:
	goto a
t:
	d = c + 468
	F = c + 8
	if d == l1 {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 95 < u(l+-1) {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = l
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, d, l1, l)
k:
	R = c + 568
	if R == l2 {
		goto l
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 256, 4)))
	if 254 < u(n+-1) {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))) = n
	if n == 0 {
		goto l
	}
	base.MemoryCopy(m, R, l2, n)
l:
	S = c + 828
	if S == F {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 4)))
	if 95 < u(o+-1) {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))) = o
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, S, F, o)
O:
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = 0
	goto k
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))) = 0
	goto l
m:
	goto O
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))) = 0
	goto m
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 0
	goto h
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 356, 4))) = 0
	goto i
j:
	goto K
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 456, 4))) = 0
	goto j
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 0
	goto e
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 356, 4))) = 0
	goto f
g:
	goto G
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 456, 4))) = 0
	goto g
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = 0
	goto b
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 356, 4))) = 0
	goto c
d:
	goto C
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 456, 4))) = 0
	goto d
x:
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(8), 4))), u(an))
	ac = E + 1
	if ac != 5 {
		E = ac
		goto s
	}
	goto p
	goto p
}
func Fn63024(m *base.Module, l0 int32) int32 {
	var Q u
	a := m.M
	var R, S, o, T, V, q, r, C, W, X, d, Y, s, D, t, Z i
	var aa, E, b, ab, F, e, g, G, w, ac, h, x, ad, ae, y, af i
	var ag, ah, H, c, ai, K, f, z, L, aj, A, ak, N, al, am, an i
	var ao i
	var l, O, n, P j
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18695424, 4)))
	if S == R {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, v(u(l0))+184)) = o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+188)) = T
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(V) <= u(o) {
		goto b
	}
	q = o
i:
	Q++
	if Q&2047 == 0 {
		base.SpinRelax()
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(q)>>6)&67108860, i(18574988), 4)))))
	if r == 0 {
		goto b
	}
	C = q & 255
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	if u(W) <= u(C) {
		goto b
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	d = X + C*3904
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if Y&3 != 2 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if D == 0 {
		goto j
	}
	t = s + 40
	l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	Z = base.B2i32(l == 0)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if aa != 1 {
		goto k
	}
	b = Z ^ 1
e:
	ab = *I(p.Add(a, v(u(t))+8))
	switch ab {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
		F = 0
	}
q:
	e = F
c:
	if e == 0 {
		goto a
	}
j:
	g = *I(p.Add(a, v(u(l0))+188))
	G = *I(p.Add(a, k[66]))
	if u(G) <= u(g) {
		goto a
	}
	w = s + 64
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1372, 1))))
	h = g
	x = g * 96
r:
	if ac&1 != 0 {
		goto s
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1376, 4)))
	if u(ad) <= u(h) {
		goto a
	}
s:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1380, 4)))
	y = ae + x
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y+48)), 0, 4)))
	if af == 0 {
		goto a
	}
	if u(D) < 2 {
		N = g
		goto h
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8)))
	ag = base.B2i32(n == 0)
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))))
	if ah != 1 {
		goto t
	}
	c = ag ^ 1
f:
	ai = *I(p.Add(a, v(u(w))+8))
	switch ai {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	default:
		K = 0
	}
z:
	f = K
d:
	if f != 0 {
		goto A
	}
	z = h + 1
	*I(p.Add(a, v(u(l0))+188)) = z
	if u(z) < u(G) {
		h = z
		x = x + 96
		goto r
	}
a:
	L = 0
	*I(p.Add(a, v(u(l0))+188)) = L
	aj = *I(p.Add(a, v(u(l0))+184))
	A = aj + 1
	*I(p.Add(a, v(u(l0))+184)) = A
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(18574848), 4)))))
	if u(ak) <= u(A) {
		goto b
	}
	q = A
	goto i
g:
	return 137
b:
	*I(p.Add(a, v(u(l0))+188)) = 0
	ao = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = ao + 1
	goto g
h:
	*I(p.Add(a, v(u(l0))+196)) = N + 1
	al = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+192)) = al
	am = Fn63011(m, l0, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto B
	}
	return am
A:
	N = h
	goto h
k:
	E = -1
	if l == 0 {
		b = E
		goto e
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	if v(l) < v(O) {
		b = E
		goto e
	}
	b = base.B2i32(v(O) < v(l))
	goto e
o:
	F = base.B2i32(0 < b)
	goto q
p:
	e = i(u(b) >> 31)
	goto c
n:
	e = base.B2i32(b < 1)
	goto c
m:
	e = base.B2i32(-1 < b)
	goto c
l:
	e = base.B2i32(b == 0)
	goto c
t:
	H = -1
	if n == 0 {
		c = H
		goto f
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if v(n) < v(P) {
		c = H
		goto f
	}
	c = base.B2i32(v(P) < v(n))
	goto f
x:
	K = base.B2i32(0 < c)
	goto z
y:
	f = i(u(c) >> 31)
	goto d
w:
	f = base.B2i32(c < 1)
	goto d
v:
	f = base.B2i32(-1 < c)
	goto d
u:
	f = base.B2i32(c == 0)
	goto d
B:
	return 0
}
func Fn63167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, q, L, c, N, g, r, O, h, s, P, Q, t, R, d, w i
	var j, x, S, y, T, z, V, A, l, B, W, X, C, Y, D, n i
	var E, Z, aa, F, ab, G, o, H, ac, ad, J, ae, e, f, af, ag i
	var ah, ai, b i
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if q == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, L, l1, q)
d:
	c = 134
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch N + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		b = c
	case 5:
		goto i
	}
a:
	return b
b:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+f)), 0, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto j
	}
	b = ah
	goto a
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(G)>>6)&67108860, i(18569508), 4)))))
	if o == 0 {
		b = c
		goto a
	}
	H = G & 255
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(ac) <= u(H) {
		b = c
		goto a
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	J = ad + H*224
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J, i(4), 4)))))
	if ae&3 != 2 {
		b = c
		goto a
	}
	e = J
	f = 84
	goto b
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(D)>>10)&4194300, i(18548668), 4)))))
	if n == 0 {
		b = c
		goto a
	}
	E = D & 4095
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(Z) <= u(E) {
		b = c
		goto a
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	F = aa + E*704
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4)))))
	if ab&3 != 2 {
		b = c
		goto a
	}
	e = F
	f = 80
	goto b
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(A)>>6)&67108860, i(18547464), 4)))))
	if l == 0 {
		b = c
		goto a
	}
	B = A & 255
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(W) <= u(B) {
		b = c
		goto a
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	C = X + B<<6
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4)))))
	if Y&3 != 2 {
		b = c
		goto a
	}
	e = C
	f = 76
	goto b
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(w)>>8)&16777212, i(18543188), 4)))))
	if j == 0 {
		b = c
		goto a
	}
	x = w & 1023
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	if u(S) <= u(x) {
		b = c
		goto a
	}
	y = 72
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	z = T + x*y
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(4), 4)))))
	if V&3 == 2 {
		e = z
		f = y
		goto b
	}
	b = c
	goto a
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = 0
	if 33554431 < u(g) {
		d = r
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>22)&1020+i(k[67]))), 0, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+i(u(g)>>8)&65532, i(148), 4)))))
	if h == 0 {
		goto k
	}
	s = g & 1023
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(P) <= u(s) {
		d = r
		goto c
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	t = Q + s*72
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4)))))
	if R&3 == 2 {
		d = t
		goto c
	}
k:
	d = 0
c:
	if d == 0 {
		b = c
		goto a
	}
	e = d
	f = 68
	goto b
j:
	return 0
}
func Fn63592(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e i
	var c, f, g, h, l, n, o, q, r, s, t, w, x, y, z, A j
	var B, C, D, E, F j
	_ = e
	b = Fn9012(m, 232)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = c
	*I(p.Add(a, v(u(b))+4)) = 15049652
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = 4294967296
	*J(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, u(b))) = 11564560
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 2
	*I(p.Add(a, v(u(b))+8)) = b + 24
	e = 0
	f = *J(p.Add(a, base.MemoryEA(m, 0, 18711256, 8)))
	*J(p.Add(a, v(u(b))+40)) = f
	g = *J(p.Add(a, base.MemoryEA(m, 0, 18711264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, 0, 18711272, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = h
	l = *J(p.Add(a, base.MemoryEA(m, 0, 18711280, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, 0, 18711288, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, 0, 18711296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, 0, 18711304, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, 0, 18711312, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = 4
	s = *J(p.Add(a, base.MemoryEA(m, 0, 18711344, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = s
	t = *J(p.Add(a, k[68]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = t
	w = *J(p.Add(a, k[69]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = w
	x = *J(p.Add(a, k[70]))
	*J(p.Add(a, v(u(b))+120)) = x
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18711376, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = y
	z = *J(p.Add(a, k[71]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = z
	A = *J(p.Add(a, k[72]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = A
	B = *J(p.Add(a, k[73]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4))) = 5
	C = *J(p.Add(a, base.MemoryEA(m, 0, 18711440, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+224)), 0, 8))) = C
	D = *J(p.Add(a, k[74]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = D
	E = *J(p.Add(a, k[75]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = E
	F = *J(p.Add(a, k[76]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = F
	return b
}
func Fn64396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, t, c, aG, P, aH, aI, Q, w, R, S, aJ, T, U, V, aK i
	var o, W, q, X, aL, Y, r, aM, aN, Z, aa, ab, x, y, ac, aO i
	var z, ad, d, aP, aQ, A, ae, aR, aS, aT, af, aU, f, ag, g, aV i
	var aW, aX, ah, ai, aY, aZ, aj, a0, C, a1, ak, a2, al, D, E, am i
	var a3, a4, an, ao, ap, aq, k, ar, a5, as, s, a6, a7, at, au, av i
	var F, G, aw, a8, K, ax, e, a9, ba, L, ay, bb, bc, bd, az, be i
	var l, aA, n, bf, bg, bh, aB, aC, bi, bj, aD, bk, N, bl, aE, bm i
	var aF i
	var bn j
	_, _ = aM, a6
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if O == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	if t == 0 {
		goto f
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 2104, 8)))
	*J(p.Add(a, v(u(t))+2104)) = bn + 1
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))))
	if aG != 0 {
		goto h
	}
	P = c + 24
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if aH == 0 {
		goto i
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	Q = 4
	w = aI + Q
	R = *I(p.Add(a, v(u(c))+28))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+R)), 0, 1))))
	if S&Q == 0 {
		q = w
		goto j
	}
	aJ = *I(p.Add(a, v(u(c))+32))
	T = w
	U = S
k:
	V = T + aJ
	if U&2 == 0 {
		o = V
		goto l
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	o = aK + 4
l:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+R)), 0, 1))))
	if W&4 != 0 {
		T = o
		U = W
		goto k
	}
	q = o
j:
	*I(p.Add(a, v(u(l0))+484)) = q
	*I(p.Add(a, v(u(l0))+480)) = P
	X = 1
	*B(p.Add(a, v(u(l0))+488)) = b(X)
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if aL != X {
		goto m
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if Y == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, q, Y)
a:
	return 0
g:
	return 137
i:
	*I(p.Add(a, v(u(l0))+484)) = 0
	*I(p.Add(a, v(u(l0))+480)) = P
	goto g
h:
	D = *I(p.Add(a, v(u(l0))+484))
	E = *I(p.Add(a, v(u(l0))+480))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+am)), 0, 1))))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	an = D
	ao = a3
n:
	ap = an + a4
	if ao&2 == 0 {
		k = ap
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if aq == 0 {
		goto p
	}
	k = aq + 4
o:
	*I(p.Add(a, v(u(l0))+484)) = k
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+am)), 0, 1))))
	if ar&4 != 0 {
		an = k
		ao = ar
		goto n
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if a5 != 1 {
		goto q
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if as == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, k, as)
	goto a
m:
	r = c + 120
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Z = *I(p.Add(a, u(r)))
	if aN == Z {
		goto r
	}
	aa = 0
	ab = Z
	x = aa
	y = 12
	ac = aa
s:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = aO + y
	ad = z + -8
	d = ab + x
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aP != 1 {
		goto t
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	A = l1 + aQ
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aR != 1 {
		goto u
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	af = aS | ae
v:
	*B(p.Add(a, u(A))) = b(af)
t:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	f = l1 + aU
	ag = z + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	switch aV + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
b:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ai = 1
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+ai)), 0, 1))))
	if aY != ai {
		goto A
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	aj = l1 + aZ
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if a0 != 1 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 0
c:
	ak = ac + 1
	a2 = *I(p.Add(a, v(u(r))+4))
	al = *I(p.Add(a, u(r)))
	if u(ak) < u((a2-al)>>4) {
		ab = al
		x = x + 16
		y = y + 12
		ac = ak
		goto s
	}
r:
	goto a
u:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	af = aT & (ae ^ -1)
	goto v
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
	goto b
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	aW = i(u(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(aW)
	aX = i(u(g) >> 8)
	*B(p.Add(a, v(u(f))+1)) = b(aX)
	goto b
x:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(g)
	goto b
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	goto b
A:
	C = *I(p.Add(a, u(ag)))
	if C == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	base.MemoryCopy(m, l1+a1, ah, C)
	goto c
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ah
	goto c
p:
	*I(p.Add(a, v(u(l0))+484)) = D
	*I(p.Add(a, v(u(l0))+480)) = E
	goto g
q:
	s = c + 120
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	at = *I(p.Add(a, u(s)))
	if a7 == at {
		goto C
	}
	au = 0
	av = at
	F = au
	G = 12
	aw = au
D:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	K = a8 + G
	ax = K + -8
	e = av + F
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a9 != 1 {
		goto E
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	L = l1 + ba
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if bb != 1 {
		goto F
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	az = bc | ay
G:
	*B(p.Add(a, u(L))) = b(az)
E:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	l = l1 + be
	aA = K + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	switch bf + -1 {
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
d:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aC = 1
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+aC)), 0, 1))))
	if bi != aC {
		goto L
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	aD = l1 + bj
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if bk != 1 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 0
e:
	aE = aw + 1
	bm = *I(p.Add(a, v(u(s))+4))
	aF = *I(p.Add(a, u(s)))
	if u(aE) < u((bm-aF)>>4) {
		av = aF
		F = F + 16
		G = G + 12
		aw = aE
		goto D
	}
C:
	goto a
F:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	az = bd & (ay ^ -1)
	goto G
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	goto d
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	bg = i(u(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(bg)
	bh = i(u(n) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(bh)
	goto d
I:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(n)
	goto d
H:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	goto d
L:
	N = *I(p.Add(a, u(aA)))
	if N == 0 {
		goto e
	}
	if N == 0 {
		goto e
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	base.MemoryCopy(m, l1+bl, aB, N)
	goto e
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = aB
	goto e
}
func Fn65533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, V, b, e, f, r, c, d, W, X, G, Y, Z, aa, H, ab i
	var s, t, w, x, y, z, J, K, L, N, O, g, P, h, Q, ac i
	var R, ad, A, C, j, ae, S, af, D, E, T, k, l, n, o, U i
	var F i
	q = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	*I(p.Add(a, v(u(b))+8)) = q
	e = l3 + l4
	f = l1 + l2
	if l2 == q {
		n = l1
		o = l3
		goto a
	}
	if l4 == 0 {
		n = l1
		o = l3
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = l1
	d = l3
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	G = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, c, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+108))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	H = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, d, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if G < 1 {
		goto h
	}
	if 0 < H {
		goto i
	}
h:
	s = e - d
	t = f - c
	if s < t {
		goto j
	}
	w = t
k:
	x = 0
	if w == x {
		g = x
		goto c
	}
	y = c
	z = d
	J = w
l:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if K != L {
		goto m
	}
	N = 1
	O = J + -1
	if O != 0 {
		y = y + N
		z = z + N
		J = O
		goto l
	}
	g = x
c:
	if g != 0 {
		goto n
	}
	P = t - s
o:
	F = P
d:
	m.G0 = b + 16
	return F
a:
	if l5 != 0 {
		goto p
	}
	U = f - n
q:
	F = o - e + U
	goto d
r:
	n = l
	o = k
	goto a
b:
	return 0
i:
	h = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(Q) < u(h) {
		A = 65533
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ac+i(u(h)>>6)&67108860)), 0, 4)))
	if R != 0 {
		goto s
	}
	C = h
t:
	j = *I(p.Add(a, v(u(b))+8))
	if u(Q) < u(j) {
		D = 65533
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ae+i(u(j)>>6)&67108860)), 0, 4)))
	if S != 0 {
		goto u
	}
	E = j
v:
	if C == E {
		goto w
	}
	if u(E) < u(C) {
		goto x
	}
	T = -1
y:
	F = T
	goto d
j:
	w = s
	goto k
m:
	g = K - L
	goto c
n:
	P = g
	goto o
e:
	*I(p.Add(a, v(u(b))+12)) = A
	C = A
	goto t
s:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(R+h&255*12)), 8, 4)))
	A = ad
	goto e
f:
	*I(p.Add(a, v(u(b))+8)) = D
	E = D
	goto v
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(S+j&255*12)), 8, 4)))
	D = af
	goto f
w:
	k = d + H
	l = c + G
	if u(f) <= u(l) {
		n = l
		o = k
		goto a
	}
	if u(k) < u(e) {
		c = l
		d = k
		goto g
	}
	goto r
x:
	T = 1
	goto y
p:
	U = 0
	goto q
}
func Fn65573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, F, f, c, q, r, e, G, J, x, K, L, y, N, O, z i
	var P, j, s, d, n, g, Q, A, R, C, S, o, t, h, T, D i
	var U, E, V, k, l i
	w = 0
	F = m.G0
	f = F - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = w
	c = l1 + l2
	if l2 == w {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	q = l3
	r = l4
	e = l1
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	x = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l0, f+12, r, l4+l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	if 1 <= x {
		goto i
	}
	d = e
	n = q
b:
	if l6&128 == 0 {
		goto j
	}
	if u(c) <= u(d) {
		l = d
		goto a
	}
	g = d
k:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Q)
	A = g + 1
	if u(c) <= u(A) {
		o = A
		goto d
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(R)
	C = g + 2
	if u(c) <= u(C) {
		o = C
		goto d
	}
	S = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(S)
	o = g + 3
d:
	if u(o) < u(c) {
		g = o
		goto k
	}
	l = o
a:
	m.G0 = f + 16
	return l - l1
c:
	d = l1
	n = l3
	goto b
i:
	L = i(*H(p.Add(a, v(u(f))+14)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(L)
	y = e + 1
	if u(c) <= u(y) {
		j = y
		goto e
	}
	N = *I(p.Add(a, v(u(f))+12))
	O = i(u(N) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(O)
	z = e + 2
	if u(c) <= u(z) {
		j = z
		goto e
	}
	P = *I(p.Add(a, v(u(f))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(P)
	j = e + 3
e:
	s = q + -1
	if u(c) <= u(j) {
		d = j
		n = s
		goto b
	}
	if q != 1 {
		q = s
		r = r + x
		e = j
		goto g
	}
	d = j
	n = s
	goto b
h:
	return 0
j:
	if u(c) <= u(d) {
		l = d
		goto a
	}
	if n == 0 {
		l = d
		goto a
	}
	t = n + -1
	h = d
l:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(T)
	D = h + 1
	if u(c) <= u(D) {
		k = D
		goto f
	}
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))) = b(U)
	E = h + 2
	if u(c) <= u(E) {
		k = E
		goto f
	}
	V = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(V)
	k = h + 3
f:
	if u(c) <= u(k) {
		l = k
		goto a
	}
	if t != 0 {
		t = t + -1
		h = k
		goto l
	}
	l = k
	goto a
}
func Fn65668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, d, e, h, A, s, f, C, o, j, g, t, k, w, x i
	var l, y, D, E, F, G, H, n, J, K, L, N, O, q, P, r i
	_, _ = E, G
	z = m.G0
	c = z - 96
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	e = *I(p.Add(a, v(u(l0))+272))
	if u(d) <= u(e) {
		f = d
		goto f
	}
	h = d
g:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if A == 47 {
		o = h
		goto h
	}
	s = h + -1
	if u(e) < u(s) {
		h = s
		goto g
	}
	f = e
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if C != 47 {
		goto i
	}
	o = f
h:
	j = o
	g = o ^ -1 + d
j:
	if l1 == 0 {
		goto b
	}
	if l2 == g {
		goto b
	}
	t = 31
	if u(l2) < u(t) {
		goto k
	}
	k = t
l:
	if k == 0 {
		goto m
	}
	base.MemoryCopy(m, c+64, l1, k)
m:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+k)), 0, 1))) = b(w)
	if g == w {
		goto n
	}
	x = 31
	if u(g) < u(x) {
		goto o
	}
	l = x
p:
	if l == 0 {
		goto q
	}
	base.MemoryCopy(m, c+32, j+1, l)
q:
	y = c + 32
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+l)), 0, 1))) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = y
	E = Fn9424(m, l0+8, 1440144, c+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 1
c:
	m.G0 = c + 96
	return r
i:
	j = f
	g = d - f
	goto j
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	J = i(*B(p.Add(a, u(l0))))
	if J&1 == 0 {
		goto r
	}
	if n == 0 {
		goto d
	}
	K = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = K
e:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(P)
	*I(p.Add(a, v(u(l0))+276)) = j
	r = q
	goto c
k:
	k = l2
	goto l
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 64
	G = Fn9424(m, l0+8, 1440076, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 1
	goto c
o:
	l = g
	goto p
a:
	return 0
d:
	q = 0
	goto e
r:
	if n == 0 {
		goto d
	}
	N = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, e, d-e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = N
	goto e
}
func Fn66149(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64) int32 {
	a := m.M
	var q, E, f, F, g, G, h, J, k, K, l, L, n, N, e, O j
	var o, b, c, r, s j
	var t, w, d, x, y, P, z, A, Q, C, D, R i
	q = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if q <= -1 {
		goto b
	}
	s = q
	y = l1 + 1
c:
	Fn66148(m, l0, l3, base.I32_wrap_i64(l2), base.I32_wrap_i64(s))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	if z == 0 {
		goto e
	}
	A = l0 + z
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = Q | base.I32_wrap_i64(l4)
e:
	return y
f:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	if C == 0 {
		goto g
	}
	D = l0 + C
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = R | base.I32_wrap_i64(l4)
g:
	return 0
b:
	E = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	f = E<<7 | 127
	if f <= -1 {
		goto h
	}
	x = l1 + 2
	r = f
i:
	s = r & q
	y = x
	goto c
h:
	F = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	g = F<<14 | 16383
	if g <= -1 {
		goto j
	}
	d = l1 + 3
	b = f
	c = g
a:
	x = d
	r = b & c
	goto i
j:
	G = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	h = (G<<21 | 2097151) & f
	if !(h <= -1) {
		d = l1 + 4
		b = h
		c = g
		goto a
	}
	J = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	k = (J<<28 | 268435455) & g
	if !(k <= -1) {
		d = l1 + 5
		b = h
		c = k
		goto a
	}
	K = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	l = (K<<35 | 34359738367) & h
	if !(l <= -1) {
		d = l1 + 6
		b = l
		c = k
		goto a
	}
	L = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	n = (L<<42 | 4398046511103) & k
	if !(n <= -1) {
		d = l1 + 7
		b = l
		c = n
		goto a
	}
	N = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	e = (N<<49 | 562949953421311) & l
	if !(e <= -1) {
		d = l1 + 8
		b = e
		c = n
		goto a
	}
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	o = (O<<56 | 72057594037927935) & n
	if !(o <= -1) {
		d = l1 + 9
		b = e
		c = o
		goto a
	}
	t = l1 + 10
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	if w == 1 {
		d = t
		b = e
		c = o
		goto a
	}
	if w < 0 {
		goto f
	}
	d = t
	b = e
	c = o
	goto a
d:
	return 0
}
func Fn66444(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var g u
	a := m.M
	var z, h, k, l, A, B, n, e, C, j, f, D, E, o, b, F i
	var q, r, G, H, J, c, s, K, L, t, N, w, d, O, x, y i
	var P, Q, R, S i
	_, _ = G, P
	z = base.I32_rem_u_s(l0, i(1031))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992604), 4)))))
	if h&1 != 0 {
		goto e
	}
	k = 0
	l = 1
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(23992604), 4))), base.Ui32(h), base.Ui32(h|l)))
	if A&l == k {
		goto f
	}
e:
	Fn66496(m, 23992604)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
f:
	n = z << 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 23988480, 4)))
	if e == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if C^l0 != -264609925 {
		goto h
	}
	c = e
	s = n + 23988480
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = K
	L = *I(p.Add(a, u(c)))
	t = L + -1
	*I(p.Add(a, u(c))) = t
	N = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if w&l1 == N {
		goto c
	}
	d = w
j:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	if d&l2 != 0 {
		goto k
	}
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(d&(l1^-1))))
	if O == d {
		goto c
	}
k:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if x&l1 != 0 {
		d = x
		goto j
	}
c:
	y = 0
	P = 23992604
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(23992604), 4)))))
	R = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, y, i(23992604), 4))), base.Ui32(Q&2)))
	if !(u(R) < 8) {
		Fn66506(m, 23992604, 0)
		a = m.M
	}
	if t != 0 {
		goto a
	}
	Fn66476(m, c)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
g:
	return
a:
	return
l:
	c = f
	s = j + 4
	goto i
b:
	E = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if o&l1 == E {
		goto d
	}
	b = o
m:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	if b&l2 != 0 {
		goto n
	}
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(b&(l1^-1))))
	if F == b {
		goto d
	}
n:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if q&l1 != 0 {
		b = q
		goto m
	}
d:
	r = 0
	G = 23992604
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(23992604), 4)))))
	J = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, r, i(23992604), 4))), base.Ui32(H&2)))
	if u(J) < 8 {
		goto a
	}
	Fn66506(m, 23992604, 0)
	a = m.M
	goto a
h:
	j = e
o:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if f == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if D^l0 == -264609925 {
		goto l
	}
	j = f
	goto o
}
