package p225

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p224"
	"sync/atomic"
	p "unsafe"
)

func Fn139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, j, z, k, A, B, C, d i
	var D, E, F, l, G, e, H, J, f, K, n, L, N, O, P, Q i
	var R, S, T, U, o, V, q, W, X, Y, b i
	_ = X
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if s != 0 {
		goto c
	}
	g = 0
	t = *I(p.Add(a, v(u(l0))+288))
	h = Fn1277(m, t, 3, g, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < h {
		goto d
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 530822, 281, 163166)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 332, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	q = 1
	if l1 != 0 {
		b = q
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+288))
	X = Fn1260(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+288)) = 0
	b = q
	goto b
d:
	k = Fn2607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+292)) = k
	if k != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 530822, 287, 163166)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 524294, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		b = d
		goto b
	}
a:
	return 0
e:
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn167(m, l0)
	a = m.M
	l = F & 255
	if 13 < u(l) {
		e = 0
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+l<<2)), 716, 4)))
	e = G
f:
	if e != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 530822, 294, 163166)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 297, f, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = f
	goto b
g:
	n = 0
	L = *I(p.Add(a, v(u(l0))+292))
	N = Fn2614(m, L, e, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto h
	}
	P = *I(p.Add(a, v(u(l0))+292))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	R = Fn2615(m, P, Q, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
h:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 530822, 299, 163166)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 80, 786691, o, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = n
	goto b
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, w, x, y, z, k, A, C, d, l, n, D, E, F i
	var G, o, H, J, K, e, q, L, g, f, r, h, N, O, P, Q i
	var s, R, S, c i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2604, 4)))
	if t == 0 {
		goto c
	}
	if j&255 != 21 {
		c = 1
		goto a
	}
c:
	b = 1
	w = Fn3788(m, l2, base.I64_extend_i32_u(j)&255, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn2573(m, 527678, 340, 354309)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 0
	Fn654(m, l0, 80, 786691, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	d = C + 1
	*I(p.Add(a, v(u(l3))+8)) = d
	l = *I(p.Add(a, v(u(l0))+2500))
	if u(l) <= u(d) {
		c = b
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2676, 4)))
	if n == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+2660))
	E = i(*B(p.Add(a, u(l1))))
	F = m.T0[n].(func(*base.Module, i, i, i) i)(m, D, E, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = F
f:
	if f == 0 {
		c = b
		goto a
	}
	r = l - d
	if u(f) < u(r) {
		goto g
	}
	h = r
h:
	N = Fn3791(m, l2, 0, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn2573(m, 527678, 403, 354309)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	s = 0
	Fn654(m, l0, 80, 786691, s, s)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return 0
	}
b:
	return 0
e:
	o = *I(p.Add(a, v(u(l0))+2512))
	if o != 0 {
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+2516))
	if H == 0 {
		c = b
		goto a
	}
j:
	J = i(*B(p.Add(a, u(l1))))
	switch J + -21 {
	case 0, 1:
		goto k
	case 2:
		e = o
	default:
		c = b
		goto a
	}
l:
	if e == 0 {
		c = b
		goto a
	}
	q = e + -1
	if e&q != 0 {
		goto m
	}
	g = q & d
n:
	if g == 0 {
		c = b
		goto a
	}
	f = e - g
	goto f
k:
	K = *I(p.Add(a, v(u(l0))+2516))
	e = K
	goto l
m:
	L = base.I32_rem_u_s(d, e)
	g = L
	goto n
i:
	S = *I(p.Add(a, v(u(l3))+8))
	*I(p.Add(a, v(u(l3))+8)) = S + h
	c = b
	goto a
g:
	h = f
	goto h
}
func Fn906(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, d, j, k, l, s, t, w, n, x, o, y, z, e, A i
	var B, C, D, f, E, F, G, H, g, J, q, K, L, N, O, P i
	var Q, h, R, b i
	r = m.G0
	c = r - 16
	m.G0 = c
	d = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if k&171 == 0 {
		b = d
		goto b
	}
	l = *I(p.Add(a, v(u(j))+16))
	s = Fn939(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	n = Fn221(m, s, c+12, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o&k != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 522379, 3997, 300673)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 40, 221, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
f:
	if l&65 == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if B == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 522379, 4003, 300673)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 40, 169, f, f)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = f
		goto b
	}
a:
	return 0
c:
	if l&2 == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	if F != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 522379, 4008, 300673)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = g
	goto b
d:
	if o&8 == 0 {
		b = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 660, 4)))
	if K != 0 {
		b = d
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	N = Fn334(m, L, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = d
		goto b
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 522379, 4019, 300673)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 40, 304, h, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, d, q, r, e, f, s, g, h, j, t, w, k, x, y i
	var l, z, A, C, n, D, c i
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 1))))
	if r&8 != 0 {
		goto b
	}
	e = *I(p.Add(a, u(d)))
	if e < 772 {
		goto b
	}
	if e == 65536 {
		goto b
	}
	base.MemoryFill(m, l1, i(32), i(64))
	f = l1 + 64
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if 1 < u(s+-43) {
		goto e
	}
	base.MemoryCopy(m, f, i(9375264), i(34))
f:
	g = *I(p.Add(a, v(u(l0))+116))
	if g == 43 {
		goto g
	}
	if g != 33 {
		goto h
	}
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1836, 4)))
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, l1+98, l0+1772, h)
i:
	k = l0 + 1836
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x + 98
	c = 1
d:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto d
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	l = Fn1277(m, y, 3, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l < 1 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	c = 1
	goto d
e:
	base.MemoryCopy(m, f, i(9375312), i(34))
	goto f
h:
	j = b + 12
	t = Fn359(m, l0, l1+98, 64, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	k = j
	goto j
a:
	return 0
k:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531317, 304, 537483)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 80, 786691, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, B, e, C, D, E, F, d, G, H, J, K, k, l, L i
	var N, O, n, o, P, Q, R, S, T, U, V, q, W, X, Y, Z i
	var aa, ab, ac, ad, r, ae, af, ag, ah, ai, aj, f, ak, b, s, al i
	var t, am, g, w, x, y, h, j, an, ao, z i
	_, _ = D, H
	Fn1421(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn1423(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = Fn1423(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
f:
	D = Fn2576(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = Fn1679(m, c, F, 0, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn2578(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if K == 0 {
		goto f
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if l == 0 {
		n = k
		goto h
	}
	L = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, c, c, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		b = d
		goto b
	}
	O = *I(p.Add(a, u(l0)))
	n = O
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i, i, i) i)(m, l0, o, o, c, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		b = d
		goto b
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 132, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, e, c, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		b = d
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+8))
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 128, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, l0, q, q, e, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		b = d
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 128, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, c, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		b = d
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+12))
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 128, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i, i) i)(m, l0, r, r, e, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 0
g:
	b = 1
b:
	if l2 == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if s == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l2))+36)) = s + -1
j:
	return b
a:
	return 0
e:
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 526294, 1438, 144817)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 524291, f, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = f
	goto b
c:
	goto j
i:
	al = *I(p.Add(a, v(u(l2))+24))
	t = al + -1
	*I(p.Add(a, v(u(l2))+24)) = t
	am = *I(p.Add(a, v(u(l2))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(am+t<<2)), 0, 4)))
	w = *I(p.Add(a, v(u(l2))+32))
	if u(w) <= u(g) {
		goto d
	}
	x = *I(p.Add(a, v(u(l2))+12))
	y = g - w
	*I(p.Add(a, v(u(l2))+12)) = x + y
	h = y
	j = (x + -1) & 15
k:
	if h == 0 {
		goto d
	}
	if j != 0 {
		goto l
	}
	an = *I(p.Add(a, v(u(l2))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 320, 4)))
	*I(p.Add(a, v(u(l2))+4)) = ao
	z = 15
m:
	h = h + 1
	j = z
	goto k
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
	*I(p.Add(a, v(u(l2))+32)) = g
	goto c
l:
	z = j + -1
	goto m
}
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, f, k, l, r, s, B, c, d, C, D, n, E, F, G, H j
	var I, t, K, e, L, N, o, O, P, Q, R, S, T, w, U, V j
	var x, af, W, q, ag, X, Y, y, ah, z, Z, ai, A, aj, aa, ab j
	var ak j
	var al, b, g, ac, ad, ae i
	h = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	g = 0
	f = h
	k = h
	l = h
	r = h
	for {
		if g == 32 {
			break
		}
		ac = l1 + g
		s = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
		B = 0
		c = base.I64_extend_i32_u(l2)
		d = 32
		C = j(v(c) >> (uint(d) % 64))
		D = j(v(s) >> (uint(d) % 64))
		n = 4294967295
		E = c & n
		F = s & n
		G = E * F
		H = j(v(G)>>(uint(d)%64)) + E*D
		I = H&n + C*F
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B*s + B*c + C*D + j(v(H)>>(uint(d)%64)) + j(v(I)>>(uint(d)%64))
		*J(p.Add(a, u(b))) = I<<(uint(d)%64) | G&n
		ad = b + 16
		t = *J(p.Add(a, base.MemoryEA(m, v(u(ac+32)), 0, 8)))
		K = 0
		e = 32
		L = j(v(c) >> (uint(e) % 64))
		N = j(v(t) >> (uint(e) % 64))
		o = 4294967295
		O = c & o
		P = t & o
		Q = O * P
		R = j(v(Q)>>(uint(e)%64)) + O*N
		S = R&o + L*P
		*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = K*t + K*c + L*N + j(v(R)>>(uint(e)%64)) + j(v(S)>>(uint(e)%64))
		*J(p.Add(a, u(ad))) = S<<(uint(e)%64) | Q&o
		ae = l0 + g
		T = *J(p.Add(a, u(b)))
		w = T + l
		U = 72057594037927935
		*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = w & U
		V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		x = V + f
		*J(p.Add(a, base.MemoryEA(m, v(u(ae+32)), 0, 8))) = x & U
		af = *J(p.Add(a, v(u(b))+8))
		W = af + r + base.I64_extend_i32_u(base.B2i32(v(w) < v(T)))
		q = 56
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		X = ag + k + base.I64_extend_i32_u(base.B2i32(v(x) < v(V)))
		Y = 8
		g = g + 8
		f = j(v(x)>>(uint(q)%64)) | X<<(uint(Y)%64)
		k = j(v(X) >> (uint(q) % 64))
		l = j(v(w)>>(uint(q)%64)) | W<<(uint(Y)%64)
		r = j(v(W) >> (uint(q) % 64))
		continue
		break
	}
	y = l + f
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	z = y + ah
	Z = 72057594037927935
	*J(p.Add(a, v(u(l0))+32)) = z & Z
	ai = *J(p.Add(a, u(l0)))
	A = f + ai
	*J(p.Add(a, u(l0))) = A & Z
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	aa = 56
	ab = 8
	*J(p.Add(a, v(u(l0))+40)) = aj + (j(v(z)>>(uint(aa)%64)) | (r+k+base.I64_extend_i32_u(base.B2i32(v(y) < v(l)))+base.I64_extend_i32_u(base.B2i32(v(z) < v(y))))<<(uint(ab)%64))
	ak = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = ak + (j(v(A)>>(uint(aa)%64)) | (k+base.I64_extend_i32_u(base.B2i32(v(A) < v(f))))<<(uint(ab)%64))
	m.G0 = b + 32
	return
}
func Fn2791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, e, l, n, o, h, q, D, E, r, s, t, w, j, x, y i
	var F, G, H, J, K, L, k, N, O, f, b, c, d, P, Q, z i
	var R, g, A, B i
	C = m.G0
	e = C - 16
	m.G0 = e
	l = -1
	n = 122
	o = 217
	if l0 == 0 {
		b = l
		c = n
		d = o
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h == 0 {
		b = l
		c = n
		d = o
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if q == 0 {
		goto e
	}
	D = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
f:
	if k != -2 {
		f = k
		goto c
	}
	b = -2
	c = 107
	d = 215
b:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531193, d, 38133)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, c, z, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = b
d:
	m.G0 = e + 16
	A = -1
	if A < g {
		goto g
	}
	B = A
h:
	return B
c:
	if 0 < f {
		g = f
		goto d
	}
	b = f
	c = 122
	d = 217
	goto b
i:
	N = Fn2795(m, j, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto c
e:
	r = *I(p.Add(a, v(u(h))+16))
	if r&16777216 != 0 {
		goto j
	}
	s = -2
	t = 107
	w = 215
	j = 1
	x = r & 983047
	switch x + -65537 {
	case 0, 2:
		b = s
		c = t
		d = w
		goto b
	case 1:
		g = j
		goto d
	default:
	}
	switch x + -6 {
	case 0:
		goto i
	case 1:
		b = s
		c = t
		d = w
		goto b
	default:
	}
	y = Fn2792(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if y != 0 {
		f = y
		goto c
	}
	G = Fn2793(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		g = j
		goto d
	}
	b = 0
	c = 122
	d = 217
	goto b
a:
	return 0
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	if J == 0 {
		b = -2
		c = 107
		d = 215
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l1
	*I(p.Add(a, v(u(e))+8)) = 0
	K = Fn2794(m, l0, e+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = K
	goto f
g:
	B = g
	goto h
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, g, b, h, j, W, w, x, X, Y, Z, y, z, aa, A i
	var ab, C, d, k, ac, l, ad, D, E, ae, F, af, G, ag, e, n i
	var ah, o, ai, H, J, aj, K, ak, L, N, O, P, al, Q, R, f i
	var q, am, r, an, T, U, ao, V, s i
	t = 0
	c = t
	g = t
f:
	if l2*40 == c {
		goto b
	}
	b = l1 + c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	j = -1
	W = base.B2i32(h == j)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if W == base.B2i32(w != j) {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if x == -1 {
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if X&x == 0 {
		goto a
	}
g:
	if h == j {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Y == h {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Z != w {
		goto a
	}
c:
	y = l1 + g*40
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 0 {
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z != aa {
		goto a
	}
	s = y
d:
	return s
b:
	return 0
i:
	s = Q
	goto d
a:
	c = c + 40
	g = g + 1
	goto f
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if A == 0 {
		goto j
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch ab {
	case 0, 2:
		goto k
	default:
		goto a
	}
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if O == 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if P == 0 {
		goto l
	}
	al = *I(p.Add(a, u(l0)))
	if al != P {
		goto a
	}
l:
	Q = l1 + c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+28)), 0, 4)))
	if R == 0 {
		goto i
	}
	f = O
	q = R
m:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = Fn3556(m, am)
	a = m.M
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	T = Fn3556(m, an)
	a = m.M
	if r != T {
		V = T
		goto n
	}
	U = 1
	ao = i(*B(p.Add(a, u(f))))
	if ao != 0 {
		f = f + U
		q = q + U
		goto m
	}
	V = r
n:
	if r-V == 0 {
		s = y
		goto d
	}
	goto a
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	if C == 0 {
		goto e
	}
	d = A
	k = C
o:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	l = Fn3556(m, ac)
	a = m.M
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	D = Fn3556(m, ad)
	a = m.M
	if l != D {
		F = D
		goto p
	}
	E = 1
	ae = i(*B(p.Add(a, u(d))))
	if ae != 0 {
		d = d + E
		k = k + E
		goto o
	}
	F = l
p:
	if l-F != 0 {
		goto e
	}
	af = *I(p.Add(a, v(u(l0))+20))
	L = af
	N = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = N
	*I(p.Add(a, v(u(l0))+20)) = L
	return b
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c+24)), 0, 4)))
	if G == 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = ag
	n = G
r:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = Fn3556(m, ah)
	a = m.M
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	H = Fn3556(m, ai)
	a = m.M
	if o != H {
		K = H
		goto s
	}
	J = 1
	aj = i(*B(p.Add(a, u(e))))
	if aj != 0 {
		e = e + J
		n = n + J
		goto r
	}
	K = o
s:
	if o-K != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+24))
	L = 0
	N = ak
	goto q
}
func Fn3515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, x, e, y, h, f, k, l, n, o, q, r, s, d, z, c i
	var A, t, B, C, w, D, E, F, G, H, g, K, L, N, O i
	var P, Q, R j
	b = Fn3731(m, 48, 529714, 179)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = Fn4025(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	if e == 0 {
		goto b
	}
	h = 8
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(b))) = Q
	f = 16
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = R
	k = *I(p.Add(a, v(u(b))+12))
	if k == 0 {
		d = f
		goto d
	}
	l = k + -1
	n = 1
	o = i(u(l)>>(uint(n)%32)) | l
	q = i(u(o)>>2) | o
	r = i(u(q)>>4) | q
	s = i(u(r)>>8) | r
	d = i(u(s)>>16) | s + n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = d
	z = *I(p.Add(a, v(u(b))+4))
	if z != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = 1041
e:
	c = Fn3731(m, 16, 529714, 207)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = c
	if c == 0 {
		goto b
	}
	t = Fn3517(m, d, c+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
	if t == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_u(d + -1)
	C = *I(p.Add(a, u(l0)))
	w = Fn4023(m, 1, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = w
	if w == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(b))+8))
	if E != 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = 1042
f:
	return b
c:
	return 0
a:
	return 0
b:
	Fn4029(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+24))
	Fn4024(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if g == 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn3734(m, K, 529714, 230)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	Fn3734(m, g, 529714, 231)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn3734(m, b, 529714, 232)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, G, g, k, H, l, J, n, A, K, b, B, L, o, c, q i
	var r, s, N, O, P, h, d, Q, R, t, C, e, j, D, S, w i
	var E, T, U, V, x, y, W, X, Y, Z, F, aa, f i
	_ = R
	z = 0
	G = m.G0
	g = G - 48
	m.G0 = g
	k = Fn3500(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		f = z
		goto b
	}
	l = Fn3568(m, k, l1, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l == 0 {
		f = z
		goto b
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = n
	*I(p.Add(a, u(l3))) = l0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if A != 0 {
		goto g
	}
	b = -1
h:
	if b < 1 {
		d = n
		goto d
	}
	if u(b) < 10 {
		o = g
		goto i
	}
	B = Fn3730(m, b<<2, 531843, 242)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if B == 0 {
		d = 0
		goto d
	}
	o = B
i:
	c = 0
	q = o
j:
	if b != c {
		goto k
	}
	d = o
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = Fn9562(m, Q)
	a = m.M
	if b < 1 {
		goto l
	}
	if d == 0 {
		f = n
		goto b
	}
l:
	t = 0
	if t < b {
		goto m
	}
	C = t
n:
	e = t
	j = d
o:
	if C == e {
		goto p
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if D == 0 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if S == 0 {
		goto e
	}
	w = 0
	E = *I(p.Add(a, v(u(l3))+4))
	if E == w {
		x = w
		goto f
	}
	T = Fn4797(m, E)
	a = m.M
	if T <= e {
		x = w
		goto f
	}
	U = *I(p.Add(a, v(u(l3))+4))
	V = Fn4798(m, U, e)
	a = m.M
	x = V
f:
	y = *I(p.Add(a, u(j)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	m.T0[Y].(func(*base.Module, i, i, i, i, i, i))(m, l2, x, l3, e, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	e = e + 1
	j = j + 4
	goto o
b:
	m.G0 = g + 48
	return f
a:
	return 0
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	b = K
	goto h
k:
	r = *I(p.Add(a, u(l)))
	s = 0
	if r == s {
		h = s
		goto c
	}
	if c < 0 {
		h = s
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if N <= c {
		h = 0
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c<<2)), 0, 4)))
	h = P
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = h
	c = c + 1
	q = q + 4
	goto j
m:
	C = b
	goto n
p:
	F = 1
	if d == g {
		f = F
		goto b
	}
	Fn3734(m, d, 531843, 259)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = F
	goto b
}
func Fn4412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, c, w, x, y, z, A, C, D, E, F, d, G, h i
	var K, k, l, L, N, O, P, n, f, Q, R, o, e i
	var g, q, T, r j
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = t
	g = 0
d:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(w+-48) < 10 {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 529284, 103, 236843)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = z
	Fn2574(m, 55, 105, 173074, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 48
	return e
f:
	h = i(*S(p.Add(a, u(d))))
	if 127 < u(h) {
		k = 0
		goto g
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(h<<1)), 9500240, 2))))
	k = base.B2i32(8&K != 0)
g:
	if k != 0 {
		goto c
	}
	l = i(*B(p.Add(a, u(d))))
	if l == 0 {
		goto c
	}
	if l == 44 {
		goto c
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 529284, 116, 236843)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = O
	Fn2574(m, 55, 105, 173074, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
	goto b
e:
	q = j(*S(p.Add(a, u(c))))
	T = base.I64_div_u_s(-9223372036854775761-q, j(10))
	if g <= T {
		goto h
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 529284, 109, 236843)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = E
	Fn2574(m, 55, 108, 102561, b+16)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		e = 0
		goto b
	}
a:
	return 0
h:
	r = g*10 + q + -48
	d = c + 1
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(G+-48) < 10 {
		c = d
		g = r
		goto d
	}
	goto f
c:
	n = c + 0
i:
	f = n + 1
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	R = Fn3553(m, Q, 8)
	a = m.M
	if R != 0 {
		n = f
		goto i
	}
	*I(p.Add(a, u(l0))) = f
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = r
	e = o
	goto b
}
func Fn4755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, e, h, b, s, k, t, w, l, x, y, z, A, C, n i
	var S, f, T, o, U, q, V, D, E, F, G, H, K, L, N, O i
	var P, Q, R, W, g, c i
	var X j
	r = l1
	d = l2
	for {
		if u(d) < u(l3) {
			break
		}
		e = 0
		h = i(u(l3) >> 3)
		for {
			b = r + e
			if h == 0 {
				break
			}
			s = l0 + e
			k = 4
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4)))
			w = -1431655766
			l = 3
			x = -858993460
			y = 5
			z = -252645136
			A = t & w * l & x * y & z
			C = 17
			n = 1
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 1))))
			f = 8
			T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
			o = 2
			U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 1))))
			q = 16
			V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 1))))
			D = S<<(uint(f)%32) | T | U<<(uint(q)%32) | V<<24
			E = 1431655765
			F = t & E
			G = 858993459
			H = (i(u(F)>>(uint(n)%32)) | F) & G
			K = 252645135
			L = (i(u(H)>>(uint(o)%32)) | H) & K
			N = (i(u(L)>>(uint(k)%32)) | L) & 16711935
			O = D & E
			P = (i(u(O)>>(uint(n)%32)) | O) & G
			Q = (i(u(P)>>(uint(o)%32)) | P) & K
			R = i(u(Q)>>(uint(k)%32)) | Q
			X = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, u(s))) = base.I64_extend_i32_u(A*C&-16777216|i(u(D&w*l&x*y&z*C&-16711936*257)>>(uint(q)%32))|A*4352&16711680)<<32 | base.I64_extend_i32_u((i(u(N)>>(uint(f)%32))|N)<<(uint(q)%32)|(R&255|i(u(R)>>(uint(f)%32))&65280)) ^ X
			e = e + f
			h = h + -1
			continue
			break
		}
		W = m.G0
		g = W - 208
		m.G0 = g
		c = 0
		for {
			if 23 < u(c) {
				break
			}
			Fn4757(m, g, l0, c)
			a = m.M
			Fn4757(m, l0, g, c+1)
			a = m.M
			c = c + 2
			continue
			break
		}
		m.G0 = g + 208
		r = b
		d = d - l3
		continue
		break
	}
	return d
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, o, q, r, d, s, t i
	var w, x, y, z, A, B, C, D, E, F i
	_, _, _, _, _ = h, l, q, w, E
	e = m.G0
	b = e - 80
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto c
	}
	Fn5008(m, l2, c, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g < 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l3
	h = Fn1302(m, l2, 1560109, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k < 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l3
	l = Fn1302(m, l2, 1560168, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if o < 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	q = Fn1302(m, l2, 1574094, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	d = *I(p.Add(a, v(u(l1))+12))
	if d == 0 {
		goto g
	}
	Fn5009(m, l2, 124603, d, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if t < 1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l3
	w = Fn1302(m, l2, 1560136, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	y = *I(p.Add(a, u(l1)))
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+4))
	if 0 < z {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+8))
	if 0 < A {
		goto b
	}
	B = *I(p.Add(a, v(u(l1))+16))
	if 0 < B {
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+12))
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+20))
	if 0 < D {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = l3
	E = Fn1302(m, l2, 1861763, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return 1
a:
	return 0
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, N, f, l, O, x, P, Q, R, S, T, U, y, n, V, h i
	var W, z, X, o, A, c, q, r, Y, Z, aa, b, ab, B, s, ac i
	var C, D, E, F, ad, ae, af, ag, ah, G, d, H, ai, K, t, w i
	var aj, ak, al, g, am, an, ao, ap, aq, L, e i
	var ar, as j
	_ = U
	k = 0
	N = m.G0
	f = N - 48
	m.G0 = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == k {
		e = k
		goto a
	}
	if l != 0 {
		goto g
	}
	x = 1
h:
	if x != 0 {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	Q = Fn9564(m, P)
	a = m.M
	if base.B2i32(Q == 0) == 0 {
		e = k
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+24))
	Fn4800(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+132))
	U = Fn9562(m, T)
	a = m.M
i:
	y = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l2+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = as
	n = 0
	V = *I(p.Add(a, v(u(l0))+24))
	h = Fn4789(m, V, f+y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if h < 0 {
		e = n
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+24))
	if z != 0 {
		goto j
	}
	o = -1
k:
	if o < h {
		goto l
	}
	A = o
m:
	c = h
n:
	if c == A {
		e = n
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+24))
	r = 0
	if q == r {
		b = r
		goto c
	}
	if c < 0 {
		b = r
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if Y <= c {
		b = 0
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+c<<2)), 0, 4)))
	b = aa
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	B = 256
	s = ab & B
	ac = *I(p.Add(a, v(u(l2))+4))
	if s == ac&B {
		goto o
	}
	if s != 0 {
		goto p
	}
	C = 1
q:
	F = C
r:
	if F != 0 {
		e = n
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if ad != 0 {
		goto s
	}
	if l3 == 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	af = Fn5335(m, l3, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto f
	}
e:
	if l1 == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
t:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if aq == 8 {
		goto u
	}
	L = 1
v:
	e = L
a:
	m.G0 = f + 48
	return e
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	x = O
	goto h
b:
	return 0
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	o = X
	goto k
l:
	A = h
	goto m
o:
	D = Fn1076(m, b, l2)
	a = m.M
	if s != 0 {
		goto w
	}
	E = D
x:
	F = E
	goto r
p:
	C = -1
	goto q
w:
	E = 0 - D
	goto x
f:
	c = c + 1
	goto n
s:
	if l3 != 0 {
		G = l3
		goto y
	}
	ah = *I(p.Add(a, v(u(l0))+12))
	G = ah
y:
	d = 0
z:
	H = *I(p.Add(a, v(u(b))+24))
	if H != 0 {
		goto A
	}
	K = -1
B:
	if K <= d {
		goto f
	}
	t = *I(p.Add(a, v(u(b))+24))
	w = 0
	if t == w {
		g = w
		goto d
	}
	if d < 0 {
		g = w
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aj <= d {
		g = 0
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+d<<2)), 0, 4)))
	g = al
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if am != 4 {
		goto C
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ao = Fn5335(m, G, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto e
	}
C:
	d = d + 1
	goto z
A:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = ai
	goto B
u:
	L = 2
	goto v
}
func Fn8099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, o, q, r, s, t, w, d, x, y, z, e, A, C i
	var D, E, F, G, H, J, K, L, N, O, f, g, P, h, Q, k i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, l, ad, ae, af i
	var ag, ah, ai j
	_, _, _, _, _, _ = o, w, E, H, L, Z
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	o = Fn8096(m, b+11, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(b))+11)))
	if r != 1 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	w = Fn8422(m, b+4, l0+t+28)
	a = m.M
	d = Fn8427(m, b+4, 17640080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	e = l0 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i, i, i) i)(m, d, A, 0, e, b+12, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Z = Fn8423(m, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-12)), 0, 4)))
	l = l0 + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ae = *I(p.Add(a, v(u(b))+12))
	Fn8069(m, l, ad|ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return l0
a:
	return 0
c:
	K = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto f
	}
	m.ExcPending = 1
	goto a
b:
	G = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn8423(m, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
f:
	m.G0 = b
	L = Fn9042(m, i(ah))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	f = 1
	g = O | f
	*I(p.Add(a, v(u(b))+12)) = g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = P + -12
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = l0 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = R | g
	S = *I(p.Add(a, u(h)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+S)), 20, 1))))
	if T&f == 0 {
		goto g
	}
	Fn9045(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9043(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
h:
	V = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		{
			m.ExcTag = u(V)
			m.ExcVals[0] = v(ai)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, o, q, r, s, t, w, d, x, y, z, e, A, C i
	var D, E, F, G, H, J, K, L, N, O, f, g, P, h, Q, k i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, l, ad, ae, af i
	var ag, ah, ai j
	_, _, _, _, _, _ = o, w, E, H, L, Z
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	o = Fn8096(m, b+11, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(b))+11)))
	if r != 1 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	w = Fn8422(m, b+4, l0+t+28)
	a = m.M
	d = Fn8427(m, b+4, 17640080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	e = l0 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i, i, i) i)(m, d, A, 0, e, b+12, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Z = Fn8423(m, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-12)), 0, 4)))
	l = l0 + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ae = *I(p.Add(a, v(u(b))+12))
	Fn8069(m, l, ad|ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return l0
a:
	return 0
c:
	K = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto f
	}
	m.ExcPending = 1
	goto a
b:
	G = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn8423(m, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
f:
	m.G0 = b
	L = Fn9042(m, i(ah))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	f = 1
	g = O | f
	*I(p.Add(a, v(u(b))+12)) = g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = P + -12
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = l0 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = R | g
	S = *I(p.Add(a, u(h)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+S)), 20, 1))))
	if T&f == 0 {
		goto g
	}
	Fn9045(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9043(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
h:
	V = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		{
			m.ExcTag = u(V)
			m.ExcVals[0] = v(ai)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var l, b, n, c, o, h, q, r, s, t, w, x, y, z, A, B i
	var k, C, D i
	var E j
	var e, g, d f
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == l1 {
		goto e
	}
	n = m.G1
	c = n + 28
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	q = base.AtomicLoad32_8u(m, h, i(17640228))
	if q&1 != 0 {
		goto c
	}
	r = Fn8947(m, 17640228)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = t
	Fn8949(m, 17640228)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	e = Fn9455(m, l0, b+12, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D == l1 {
		goto h
	}
	g = f(0)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	d = g
b:
	m.G0 = b + 16
	return d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	d = f(0)
	goto b
a:
	return f(0)
f:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, u(c))) = o
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if C == l1 {
		d = e
		goto b
	}
	g = f(0)
	goto d
h:
	if k != 68 {
		d = e
		goto b
	}
	g = e
	goto d
}
func Fn8416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, h, q, j, e, r, k, s, t, w, x, c, z, A, C i
	var D, f, l, n, y, g, E, F, G, H i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if u((o-d)>>2) < u(l1) {
		goto e
	}
	if l1 == 0 {
		q = d
		goto f
	}
	h = l1 << 2
	if h == 0 {
		goto g
	}
	base.MemoryFill(m, d, i(0), h)
g:
	q = d + h
f:
	*I(p.Add(a, v(u(l0))+4)) = q
	return
e:
	j = *I(p.Add(a, u(l0)))
	e = d - j
	r = e >> 2
	k = r + l1
	if 1073741824 <= u(k) {
		goto h
	}
	s = l0 + 12
	t = o - j
	w = t >> 1
	if u(k) < u(w) {
		goto i
	}
	x = k
j:
	if u(t) < 2147483644 {
		goto k
	}
	c = 1073741823
l:
	if c == 0 {
		f = 0
		goto a
	}
	if 30 < u(c) {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))))
	if z&1 != 0 {
		goto b
	}
	A = 1
	*B(p.Add(a, v(u(l0))+132)) = b(A)
	f = s
a:
	l = f + e
	n = l1 << 2
	if n == 0 {
		goto m
	}
	base.MemoryFill(m, l, i(0), n)
m:
	y = l - r<<2
	if e == 0 {
		goto n
	}
	base.MemoryCopy(m, y, j, e)
n:
	*I(p.Add(a, v(u(l0))+4)) = l + n
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = y
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = f + c<<2
	if g == 0 {
		goto c
	}
	if g != s {
		goto o
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(F)
	return
p:
	Fn9770(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8418(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = w
	goto j
k:
	c = x
	goto l
b:
	if 1073741824 <= u(c) {
		goto p
	}
	C = Fn9012(m, c<<2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = C
		goto a
	}
d:
	return
c:
	return
o:
	Fn9018(m, g, E-g)
	a = m.M
	goto c
}
func Fn8772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, f, s, t, w, g, h, R, S, x, y, T, c, z, d, A i
	var C, D, E, k, l, U, V, F, G, W, H, e, K, L, N, O i
	var n, o, X, Y, P, Q, Z, aa, ab i
	var q j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+8) <= u(s) {
		x = r
		y = f
		goto c
	}
	t = s << 1
	w = f + 1000
	if u(w) < u(t) {
		goto d
	}
	g = w
e:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, r, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(l1))+4))
	x = h
	y = S
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8))) = 7234308641672557863
	T = *I(p.Add(a, v(u(l1))+4))
	c = T + 8
	*I(p.Add(a, v(u(l1))+4)) = c
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(q) < 4294967296 {
		e = c
		goto f
	}
	z = *I(p.Add(a, u(l1)))
	d = base.I32_wrap_i64(j(v(q) >> 32))
	A = c + d
	C = *I(p.Add(a, v(u(l1))+8))
	if u(A) <= u(C) {
		F = z
		G = c
		goto g
	}
	D = C << 1
	E = A + 992
	if u(E) < u(D) {
		goto h
	}
	k = E
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, z, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(l1))+4))
	F = l
	G = V
g:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, F+G, base.I32_wrap_i64(q), d)
j:
	W = *I(p.Add(a, v(u(l1))+4))
	H = W + d
	*I(p.Add(a, v(u(l1))+4)) = H
	e = H
f:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, v(u(l1))+8))
	if u(e+1) <= u(L) {
		P = e
		Q = K
		goto k
	}
	N = L << 1
	O = e + 993
	if u(O) < u(N) {
		goto l
	}
	n = O
m:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, K, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	P = Y
	Q = o
k:
	Z = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+P)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aa + 1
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
h:
	k = D
	goto i
l:
	n = N
	goto m
}
func Fn8923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, C, D, E, F, G, K, L, l, e, n, o, q, f, g, N i
	var O, r, s, P, c, Q, R, S, T, U, V, W, t, h, w, x i
	var y, j, k, X, Y, z, A, Z, aa, ab i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if F&192 == 64 {
		goto d
	}
	G = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(e+8) <= u(n) {
		r = l
		s = e
		goto e
	}
	o = n << 1
	q = e + 1000
	if u(q) < u(o) {
		goto f
	}
	f = q
g:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, l, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l1))+4))
	r = g
	s = O
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 8))) = 6589451750470940192
	P = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = P + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if T&192 == 64 {
		goto c
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	t = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	if u(h+1) <= u(w) {
		z = h
		A = t
		goto h
	}
	x = w << 1
	y = h + 993
	if u(y) < u(x) {
		goto i
	}
	j = y
j:
	*I(p.Add(a, v(u(l1))+8)) = j
	k = Fn9061(m, t, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	z = Y
	A = k
h:
	Z = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(A+z)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aa + 1
	return
a:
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
f:
	f = o
	goto g
i:
	j = x
	goto j
}
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, g, h, w, e, x, k, y, f i
	var c, z, A, C, D, l, d, n, o, q, r, s, E, F, G j
	t = m.G0
	b = t - 64
	m.G0 = b
	g = -1
	h = Fn9135(m, l0, (l3^g)&1, l1, b)
	a = m.M
	if h == 0 {
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8))) = c
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		*J(p.Add(a, v(u(l2))+16)) = z
		A = *J(p.Add(a, v(u(b))+8))
		*J(p.Add(a, v(u(l2))+8)) = A
		C = *J(p.Add(a, u(b)))
		*J(p.Add(a, u(l2))) = C
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = c
		D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
		*J(p.Add(a, v(u(l2))+48)) = D
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4))) = e
		*I(p.Add(a, v(u(l2))+84)) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = c
		l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
		d = 1000000000
		n = base.I64_div_u_s(l, d)
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 8))) = n
		o = *J(p.Add(a, v(u(b))+48))
		q = base.I64_div_u_s(o, d)
		*J(p.Add(a, v(u(l2))+88)) = q
		r = *J(p.Add(a, v(u(b))+40))
		s = base.I64_div_u_s(r, d)
		*J(p.Add(a, v(u(l2))+72)) = s
		E = r - s*d
		*U(p.Add(a, v(u(l2))+80)) = u(E)
		F = o - q*d
		*U(p.Add(a, v(u(l2))+96)) = u(F)
		G = l - n*d
		*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4))) = u(G)
		*I(p.Add(a, base.MemoryEA(m, v(u(l2+140)), 0, 4))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+132)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+124)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 8))) = c
		x = i(*B(p.Add(a, v(u(b))+16)))
		k = (x + -1) & 255
		if 8 < u(k) {
			f = e
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 9708300, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 4))) = y
			f = e
		}
	} else {
		w = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4))) = h
		f = g
	}
	m.G0 = b + 64
	return f
}
func Fn10636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, g, q, r, s, t, w, x, y, z, A, C, D, E, F i
	var G, H, h, k, J, K, d, L, N, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, l, aa, e, ab, n, ac, f i
	var ad j
	o = m.G0
	c = o - 800
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto f
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q&r != 0 {
		goto a
	}
d:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 308, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(H)
	h = 766
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = F
	*I(p.Add(a, v(u(c))+16)) = h
	*I(p.Add(a, v(u(c))+12)) = c + 32
	k = c + 12
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 76, 4)))
	d = m.T0[K].(func(*base.Module, i, i, i) i)(m, l0, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if d == 0 {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, l1, N, O, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	e = S
h:
	ab = i(*B(p.Add(a, v(u(c))+28)))
	if ab != 1 {
		f = e
		goto e
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	ac = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ac)
	a = m.M
	f = e
e:
	m.G0 = c + 800
	return f
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = A
	goto e
f:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if s != 1 {
		goto i
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if t == 0 {
		goto d
	}
	goto a
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1690, 1))))
	if x != 1 {
		goto d
	}
	goto a
b:
	return 0
c:
	Y = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if Z != 1 {
		goto j
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	aa = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aa)
	a = m.M
j:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	e = W
	goto h
}
func Fn10890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, h, A, C, D, k, E, c, F, l, G, n, f, o, H, d i
	var K, e, L, q, N, O, P, r, Q, R, S, g, s, T, U, t i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, w i
	var ak, al, am, an, ao, ap, aq, ar i
	var x, y j
	_ = C
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	h = z + 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(h) < u(A) {
		goto a
	}
	C = Fn28750(m, l1, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	k = 19
	*I(p.Add(a, v(u(l1))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	E = *I(p.Add(a, v(u(l0))+4))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	c = *I(p.Add(a, u(l1)))
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))) = b(F)
	l = 58
	*B(p.Add(a, v(u(c))+16)) = b(l)
	*B(p.Add(a, v(u(c))+13)) = b(l)
	G = 32
	*B(p.Add(a, v(u(c))+10)) = b(G)
	n = 45
	*B(p.Add(a, v(u(c))+7)) = b(n)
	*B(p.Add(a, v(u(c))+4)) = b(n)
	y = base.I64_div_s(x, j(1000000))
	f = base.I32_wrap_i64(y)
	o = 100
	H = base.I32_div_s(f, o)
	d = 10
	K = base.I32_rem_s(H, d)
	e = 48
	L = K + e
	*B(p.Add(a, v(u(c))+6)) = b(L)
	q = 1000
	N = base.I32_div_s(f, q)
	O = base.I32_rem_s(N, d)
	P = O + e
	*B(p.Add(a, v(u(c))+5)) = b(P)
	r = 10000
	Q = base.I32_div_s(f, r)
	R = base.I32_rem_s(Q, d)
	S = R + e
	*B(p.Add(a, v(u(c))+3)) = b(S)
	g = base.I32_wrap_i64(x + y*4293967296)
	s = 100000
	T = base.I32_div_s(g, s)
	U = T + e
	*B(p.Add(a, v(u(c))+11)) = b(U)
	t = base.I32_div_s(f, d)
	V = base.I32_rem_s(t, d)
	W = V + e
	*B(p.Add(a, v(u(c))+8)) = b(W)
	X = base.I32_div_s(f, s)
	Y = base.I32_rem_s(base.I32_extend16_s(X), d)
	Z = Y + e
	*B(p.Add(a, v(u(c))+2)) = b(Z)
	aa = base.I32_div_s(g, o)
	ab = base.I32_rem_s(aa, d)
	ac = ab + e
	*B(p.Add(a, v(u(c))+15)) = b(ac)
	ad = base.I32_div_s(g, q)
	ae = base.I32_rem_s(ad, d)
	af = ae + e
	*B(p.Add(a, v(u(c))+14)) = b(af)
	ag = base.I32_div_s(g, r)
	ah = base.I32_rem_s(ag, d)
	ai = ah + e
	*B(p.Add(a, v(u(c))+12)) = b(ai)
	aj = f - t*d + e
	*B(p.Add(a, v(u(c))+9)) = b(aj)
	w = base.I32_div_s(g, d)
	ak = base.I32_rem_s(w, d)
	al = ak + e
	*B(p.Add(a, v(u(c))+17)) = b(al)
	am = g - w*d + e
	*B(p.Add(a, v(u(c))+18)) = b(am)
	an = base.I32_div_s(f, i(10000000))
	ao = an + e
	*B(p.Add(a, u(c))) = b(ao)
	ap = base.I32_div_s(f, i(1000000))
	aq = base.I32_rem_s(base.I32_extend16_s(ap), d)
	ar = aq + e
	*B(p.Add(a, v(u(c))+1)) = b(ar)
	*I(p.Add(a, v(u(l1))+4)) = k
	return l1
b:
	return 0
}
func Fn10916(m *base.Module, l0 int32) int64 {
	a := m.M
	var x, b, y, z, c, A, B, C, D, E, F, G, l, e, n, o i
	var H, J, K, L, N, O, P, Q, R, S, T, U, V, W, q, X i
	var Y, f, g, d, r, h, Z, s, aa, t, w, ab i
	var ac j
	x = m.G0
	b = x - 544
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 308, 4)))
	c = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 84, 4)))
	ac = m.T0[E].(func(*base.Module, i, i, i, i, i, i) j)(m, c, B, C, 10, b+536, b+540)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if G != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+96))
	e = *I(p.Add(a, v(u(b))+536))
	n = *I(p.Add(a, v(u(l0))+4))
	if l == e-n {
		goto b
	}
	o = n + l
	H = *I(p.Add(a, v(u(c))+108))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 104, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, c, e, o, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e+K == o {
		goto b
	}
e:
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, v(u(l0))+96))
	P = *I(p.Add(a, v(u(c))+108))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i) i)(m, c, N, O)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn25226(m, b+20, 512, T, R, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+532)) = U
	W = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	f = 1292
	g = 0
	d = -40
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	if f < h {
		goto c
	}
	if r+h <= f {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	s = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(f-h)<<(uint(s)%32)+g<<(uint(s)%32))), 0, 4)))
	w = aa
g:
	*I(p.Add(a, u(b))) = 830398
	*I(p.Add(a, v(u(b))+4)) = b + 20
	Fn25222(m, q, 1, 1292, w, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 544
	return ac
a:
	return 0
d:
	w = 433701
	goto g
c:
	t = d + 4
	if t != 0 {
		g = r + g
		d = t
		goto f
	}
	goto d
	goto d
}
func Fn12141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, s, G, H, f, K, L, N, O, t, h, k, P, Q, R, S i
	var c, w, l, n, T, x, U, V, y, W, o, X, Y, g, d, z i
	var e, q, r, A, Z, C, aa, D, E, ab i
	var ac j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	f = m.T0[H].(func(*base.Module, i, i) i)(m, s, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	if O&1 == 0 {
		goto e
	}
d:
	t = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t == 0 {
		goto a
	}
f:
	return 0
b:
	if u(c) < 8 {
		e = l
		goto g
	}
	d = 0
h:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(w+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 8))) = ac ^ -1
	z = d + 8
	if u(d+16) <= u(c) {
		d = z
		goto h
	}
	e = z
g:
	if u(c) <= u(e) {
		goto i
	}
	q = w + e
	r = g + e
	A = c - e
j:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	C = -1
	aa = Z ^ C
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aa)
	D = 1
	E = A + C
	if E != 0 {
		q = q + D
		r = r + D
		A = E
		goto j
	}
i:
	ab = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	return h
k:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 1))) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	g = Y
	goto b
a:
	U = *I(p.Add(a, v(u(l0))+44))
	V = i(*B(p.Add(a, v(u(l0))+40)))
	if V != 1 {
		goto l
	}
	y = 0
	*I(p.Add(a, v(u(l0))+36)) = y
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	W = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, W)
	a = m.M
l:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = U
	return l0 + 24
e:
	h = l0 + 164
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(k) < u(P) {
		c = k
		goto m
	}
	Q = Fn28750(m, h, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto n
	}
	S = *I(p.Add(a, v(u(f))+4))
	c = S
m:
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*I(p.Add(a, v(u(l0))+168)) = c
	w = *I(p.Add(a, u(f)))
	l = 0
	n = *I(p.Add(a, v(u(l0))+164))
	if n == l {
		g = l
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+176))
	if u(c) < u(T) {
		goto k
	}
	g = n
	goto b
c:
	return 0
n:
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn12269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn12278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, x, y, f, z, h, A, C, D, j, E, F, G, H, K, k i
	var d, l, L, N, O, P, Q, R, e, S, n, o, c, q, T, V i
	var r, g, W, X, Y, s, Z, aa, ab, ac, ad, ae, t i
	_, _, _ = C, ab, ae
	w = l6
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	f = y + 3128
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if z&15 != 0 {
		goto e
	}
	h = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if A == h {
		goto f
	}
e:
	C = Fn9547(m, f, 0)
	a = m.M
f:
	D = *I(p.Add(a, v(u(l0))+116))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if G != 1 {
		goto g
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	e = base.B2i32(L&N != 0)
b:
	S = e & 1
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	o = e
i:
	c = *I(p.Add(a, v(u(l0))+164))
	q = o & 1
	if q == 0 {
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if T&1 == 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = V
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto d
	}
	if g == c+48 {
		goto d
	}
	Fn9058(m, g)
	a = m.M
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
	*J(p.Add(a, u(c))) = 0
k:
	Z = *I(p.Add(a, v(u(l0))+164))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	ab = Fn9550(m, aa+3128)
	a = m.M
	return 0
a:
	return 0
g:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	o = n
	goto i
h:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if O == 1 {
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
		e = P
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1690, 1))))
	e = R
	goto b
l:
	ac = *I(p.Add(a, v(u(l0))+164))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = Fn9550(m, ad+3128)
	a = m.M
	t = 1
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	return t
m:
	W = Fn12277(m, c, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l5
	*I(p.Add(a, v(u(c))+32)) = l4
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(w)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if Y&4096 != 0 {
		goto n
	}
	s = 3
o:
	*I(p.Add(a, v(u(c))+40)) = s
	goto k
c:
	if q == 0 {
		goto m
	}
	r = l3
	goto j
n:
	s = 1
	goto o
}
func Fn12986(m *base.Module, l0 int32) {
	a := m.M
	var e, t, g, d, w, b, x, c, h, j, y, k, z, A, l, n i
	var C, f, o, q, r, s i
	_ = w
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = e
	t = *I(p.Add(a, v(u(l0))+32))
	g = l0 + 32
	d = i(*S(p.Add(a, v(u(l0))+43)))
	w = base.B2i32(d < e)
	if d < e {
		goto b
	}
	b = g
c:
	x = *I(p.Add(a, v(u(l0))+36))
	if d < e {
		goto d
	}
	c = d
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if h&8 == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	j = b + c
	*I(p.Add(a, v(u(l0))+16)) = j
	*I(p.Add(a, v(u(l0))+44)) = j
f:
	if h&16 == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = b + c
	y = *I(p.Add(a, v(u(l0))+40))
	if d < 0 {
		goto g
	}
	k = 10
h:
	Fn7968(m, g, k, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, v(u(l0))+20)) = b
	A = *I(p.Add(a, v(u(l0))+36))
	l = i(*S(p.Add(a, v(u(l0))+43)))
	if l < 0 {
		goto j
	}
	n = l
k:
	*I(p.Add(a, v(u(l0))+28)) = b + n
	C = i(*B(p.Add(a, v(u(l0))+48)))
	if C&3 == 0 {
		goto a
	}
	if -1 < c {
		goto l
	}
	f = c + -2147483647
	o = b
m:
	q = o + 2147483647
	if f < 0 {
		f = 1
		o = q
		goto m
	}
	r = f
	s = q
n:
	*I(p.Add(a, v(u(l0))+24)) = s + r
a:
	return
b:
	b = t
	goto c
d:
	c = x
	goto e
g:
	k = y&2147483647 + -1
	goto h
i:
	return
j:
	n = A
	goto k
l:
	if c == 0 {
		goto a
	}
	r = c
	s = b
	goto n
}
func Fn13204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, Q, t, R, S, w, T, x, o, y, V, z, W, A, C, X i
	var E, Y, Z, c, aa, ab, ac, ad, F, G, e, f, g, ae, q, H i
	var K, L, af, ag, ah, ai, aj, ak, h i
	var al d
	var k, N, am, O, l, r, an, s, P, ao j
	_ = af
	n = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if Q == 1 {
		h = n
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+240))
	switch t + -5 {
	case 0:
		goto d
	case 1, 2, 4, 8, 9:
		h = n
		goto c
	case 3:
		goto e
	case 5, 6, 7:
		goto f
	case 10:
		goto g
	default:
	}
	if t != 246 {
		h = n
		goto c
	}
	return l0 + 136
a:
	return l1
c:
	return h
f:
	aj = Fn28816(m, l0+192, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	h = aj
	goto c
g:
	ah = Fn13002(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	return ah
e:
	k = *J(p.Add(a, v(u(l0))+192))
	ac = i(*B(p.Add(a, v(u(l0))+244)))
	if ac != 1 {
		goto h
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(ad)
	l = k
i:
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = 1
k:
	*I(p.Add(a, v(u(l1))+4)) = 0
	f = *I(p.Add(a, v(u(l1))+8))
	if e < f {
		goto l
	}
	g = f
m:
	*I(p.Add(a, u(l1))) = g * 9
	if f == 0 {
		goto n
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = l
	q = g<<2 + ae + -4
	H = g
o:
	P = base.I64_div_u_s(s, j(1000000000))
	ao = P*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = u(ao)
	K = H + -1
	if K != 0 {
		s = P
		q = q + -4
		H = K
		goto o
	}
n:
	if f < e {
		goto p
	}
	L = 0
q:
	af = Fn28811(m, l1, 30, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
d:
	al = *D(p.Add(a, v(u(l0))+192))
	R = Fn52026(m, al, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	w = Fn28811(m, l1, 30, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if w&2 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 99
	o = 4
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o)), 0, 4))) = 999999999
	y = o + 4
	if y != 32 {
		o = y
		goto s
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
r:
	if w == 4 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if V != 1 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	W = *I(p.Add(a, u(l1)))
	A = 8
	C = 9
	X = base.I32_div_s(W+A, C)
	E = 2
	Y = *I(p.Add(a, v(u(l1))+4))
	Z = base.I32_div_s(Y+A, C)
	c = z
t:
	if u(z+X<<(uint(E)%32)+Z<<(uint(E)%32)) <= u(c) {
		goto u
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aa != 0 {
		goto a
	}
	c = c + 4
	goto t
b:
	return 0
u:
	ab = 0
	*B(p.Add(a, v(u(l1))+12)) = b(ab)
	goto a
h:
	N = 63
	am = j(v(k) >> (uint(N) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(am)
	O = k >> (uint(N) % 64)
	l = k ^ O - O
	goto i
j:
	F = 0
	r = l
v:
	G = F + 1
	an = base.I64_div_u_s(r, j(1000000000))
	if 999999999 < v(r) {
		F = G
		r = an
		goto v
	}
	e = G
	goto k
l:
	g = e
	goto m
p:
	L = 2
	goto q
}
func Fn13480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, e, q, f, d, r, s, t, w, x, y, z, A i
	var C, D, g, E, F, h, G i
	var k, H j
	_, _ = n, z
	l = m.G0
	c = l - 32
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	n = Fn9646(m, l0, 1431543)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
d:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	q = m.G1
	f = q + 384
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1440, 8)))
	*J(p.Add(a, v(u(d))+1440)) = k & -2049
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	m.T0[s].(func(*base.Module, i, i, i, i))(m, l1, d, c+12, 8208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = *I(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 1440, 8))) = k
	x = *I(p.Add(a, v(u(c))+12))
	y = *I(p.Add(a, v(u(c))+16))
	z = Fn9782(m, l0, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	F = i(*B(p.Add(a, v(u(c))+28)))
	if F != 1 {
		goto b
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
	goto b
a:
	return
c:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if D != 1 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	E = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, E)
	a = m.M
e:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn15161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn15957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn16051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, A, C, f, D, q, E, F, G, c, H, K, L, r, s i
	var t, w, g, N, O, h, l, x, P, d, e, Q, R, S, T, V i
	var n i
	var W, X, Y, Z, aa, o, ab, y, ac, ad, ae, af, ag j
	_, _, _, _ = F, H, R, V
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 912, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 920, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if D&15 != 0 {
		goto d
	}
	q = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if E == q {
		goto e
	}
d:
	F = Fn9547(m, f, 0)
	a = m.M
e:
	W = *J(p.Add(a, v(u(l0))+896))
	X = *J(p.Add(a, v(u(l0))+904))
	G = m.G0
	c = G - 16
	m.G0 = c
	if b == 0 {
		goto f
	}
	H = Fn9092(m, 0, c)
	a = m.M
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = Y
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	L = base.I32_div_s(K, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_s(L)
f:
	m.G0 = c + 16
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	o = Z*1000000 + aa
	ab = *J(p.Add(a, u(l0)))
	if v(o) < v(ab) {
		goto g
	}
	r = 0
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+912))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if u(s) <= u(w) {
		g = r
		goto h
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	g = s - w
h:
	if l2 == 0 {
		d = r
		e = g
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+896)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+904)), 0, 8))) = y
	ac = j(*U(p.Add(a, v(u(l0))+8)))
	*J(p.Add(a, u(l0))) = o + ac
	h = 1
	l = g
	x = t
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = h
	if u(h) <= u(P) {
		d = 0
		e = l
		goto b
	}
	ad = *J(p.Add(a, v(u(l0))+904))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4568, 8)))
	*J(p.Add(a, v(u(l0))+904)) = ad + ae
	af = *J(p.Add(a, v(u(l1))+v(k[2])))
	ag = *J(p.Add(a, v(u(l0))+896))
	*J(p.Add(a, v(u(l0))+896)) = o - af + ag
	d = 1
	e = l
b:
	Q = *I(p.Add(a, v(u(l0))+920))
	R = Fn9550(m, Q)
	a = m.M
	if e == 0 {
		n = d
		goto c
	}
	Fn16052(m, l0, l1, e, X, W)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	n = d
c:
	m.G0 = b + 16
	return n
a:
	n = 0
	goto c
k:
	T = *I(p.Add(a, v(u(l0))+920))
	V = Fn9550(m, T)
	a = m.M
	goto a
g:
	if l2 == 0 {
		goto k
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, v(u(l0))+912))
	h = N + 1
	l = 0
	x = O
	goto i
j:
	return 0
}
func Fn16255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, c, C, f, D, E, n, F, o, G, q, H, K, L, d, r i
	var s, g, N, h, O, P, Q, t, w, x, k, y, e, R, T, U i
	var V, W, X, l, z, A, b, Y, Z, aa, ab, ac, ad i
	var ae, af j
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(C-f, i(24))
	if u(D) < u(l3) {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	n = E - f
	F = base.I32_div_s(n, i(24))
	if u(l3) <= u(F) {
		goto e
	}
	o = l1 + n
	Fn16260(m, c+8, l1, o, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	H = Fn16261(m, o, l2, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = H
b:
	m.G0 = c + 16
	return
e:
	Fn16260(m, c+8, l1, l2, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	if l == z {
		goto g
	}
	A = z
h:
	b = A + -24
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < Y {
		goto i
	}
	Z = *I(p.Add(a, v(u(b))+12))
	aa = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
i:
	ab = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(b)))
	ad = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
j:
	if b != l {
		A = b
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+4)) = l
	goto b
d:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto k
	}
	r = *I(p.Add(a, v(u(l0))+4))
	if d == r {
		h = d
		goto l
	}
	s = r
m:
	g = s + -24
	Fn16156(m, g)
	a = m.M
	if g != d {
		s = g
		goto m
	}
	N = *I(p.Add(a, u(l0)))
	h = N
l:
	*I(p.Add(a, v(u(l0))+4)) = d
	O = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, h, O-h)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
k:
	if 178956971 <= u(l3) {
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(P-Q, i(24))
	w = t << 1
	if u(l3) < u(w) {
		goto n
	}
	x = l3
o:
	if u(t) < 89478485 {
		goto p
	}
	k = 178956970
q:
	if 178956971 <= u(k) {
		goto c
	}
	y = k * 24
	e = Fn9012(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+8)) = e + y
	T = Fn16261(m, l1, l2, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = T
	goto b
a:
	return
f:
	L = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = q
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
c:
	Fn16249(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = w
	goto o
p:
	k = x
	goto q
r:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn16941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, w, x, y, z, A, C, D, g, E, c, F, k, e, G i
	var J, o, q, f, K, L, N, O, P, Q, R, l, S, T, U, V i
	var r, W, X, Y, Z, s, aa, ab, ac, ad, ae, d i
	var af j
	n = 0
	t = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = n
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if w == n {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if x != 0 {
		goto d
	}
	y = Fn13831(m, l1, l0, l0+164)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto e
	}
	A = 1
	*B(p.Add(a, v(u(l0))+168)) = b(A)
d:
	C = Fn16660(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C != 0 {
		goto e
	}
	g = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 76, 4)))
	if c == g {
		k = g
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	*I(p.Add(a, v(u(c))+476)) = 0
	k = F
g:
	e = g
h:
	G = *I(p.Add(a, v(u(l0))+128))
	if u(G) <= u(e) {
		goto i
	}
	J = *I(p.Add(a, v(u(l0))+116))
	o = e << 2
	q = J + o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 103, 1))))
	if K != 0 {
		l = f
		goto f
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, f, l1, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	d = 1
b:
	if c == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = k
k:
	return d
e:
	return 1
c:
	return 0
l:
	if aa != 0 {
		d = s
		goto b
	}
	ad = 1
	*B(p.Add(a, v(u(l0))+103)) = b(ad)
	ae = 257
	*H(p.Add(a, v(u(l0))+105)) = h(ae)
	d = 0
	goto b
a:
	ac = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	if c == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = k
m:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto c
i:
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 660, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 1
	if Y != 0 {
		d = s
		goto b
	}
	aa = Fn16661(m, l0, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto l
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 544, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, l, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 1
	if U == 0 {
		e = e + r
		goto h
	}
	d = r
	goto b
j:
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+o)), 0, 4)))
	l = R
	goto f
}
func Fn16969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, e, t, f, w, g, x, h, y, z, A, c, C, n i
	var D, o, E, k, F, G, H, K, L, N, l, O, P, Q, d i
	var q, R j
	r = m.G0
	b = r - 16
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if s == 0 {
		goto d
	}
	d = l0
b:
	m.G0 = b + 16
	return d
d:
	e = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn10026(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, v(u(g))+4))
	if u(x-h) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = h + 24
	c = h
f:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10836944
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = q
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = C
	n = c + 8
	D = *I(p.Add(a, v(u(l1))+12))
	o = Fn9693(m, 264, D, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, v(u(b))+4)) = l0
	k = Fn16952(m, o, f, b+8, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 256, 4))) = c
	*I(p.Add(a, u(k))) = 9985844
	d = k
	goto b
a:
	return 0
e:
	y = Fn52150(m, g, 24)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto f
	}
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
c:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if L != 1 {
		d = e
		goto b
	}
	N = i(*B(p.Add(a, v(u(f))+4)))
	if N&1 != 0 {
		d = e
		goto b
	}
	l = *I(p.Add(a, u(f)))
	if l == 0 {
		d = e
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = e
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn12948(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn12948(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn17900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, b, h, t, j, w, k, d, x, f, l, y, n, z, e, A i
	var C, o, D, q, g, r, E, c, F, G i
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == l2 {
		c = l1
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if h != 42 {
		goto e
	}
	Fn17777(m, l0, 0, -1, l3, l4, l5, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = l1 + 1
b:
	m.G0 = b + 16
	return c
a:
	Fn17778(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn17779(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = l1 + 1
	if j == l2 {
		c = l1
		goto b
	}
	if h != 92 {
		c = l1
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if w != 123 {
		c = l1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	k = l1 + 2
	d = Fn17776(m, l0, k, l2, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if d == k {
		goto d
	}
	if d == l2 {
		goto a
	}
	f = d + 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l == 44 {
		goto f
	}
	if f == l2 {
		goto a
	}
	if l != 92 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if y != 125 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	Fn17777(m, l0, n, n, l3, l4, l5, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = d + 2
		goto b
	}
c:
	return 0
f:
	*I(p.Add(a, v(u(b))+8)) = -1
	e = Fn17776(m, l0, f, l2, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if e == l2 {
		goto a
	}
	if e+1 == l2 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if C != 92 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	D = base.B2i32(o == 125)
	if D == 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+12))
	g = *I(p.Add(a, v(u(b))+8))
	if g == -1 {
		goto g
	}
	if g < q {
		goto d
	}
g:
	if o == 125 {
		goto h
	}
	r = 0
i:
	Fn17777(m, l0, q, g, l3, l4, l5, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	c = e + r
	goto b
h:
	r = 2
	goto i
}
func Fn18115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, g, c, L, d, e, h, N, x, k, y, O, z, A, l, P i
	var b, Q, n, o, f, B, q, r, C, R, D, E, F, S, T, U i
	var G, s, t, V, W, w, H, X i
	var Y j
	K = m.G0
	g = K - 32
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	if c == L {
		goto b
	}
	w = c
a:
	H = w + -4
	*I(p.Add(a, v(u(l0))+4)) = H
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = X
	m.G0 = g + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	h = 2
	N = base.I32_div_s((e-d)>>(uint(h)%32)+1, h)
	x = N << (uint(h) % 32)
	k = d - c
	y = d + x - k
	if d == c {
		z = d
		goto d
	}
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, y, c, k)
e:
	O = *I(p.Add(a, v(u(l0))+8))
	z = O
d:
	*I(p.Add(a, v(u(l0))+8)) = z + x
	w = y
	goto a
c:
	A = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(A) % 32)
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn18112(m, g+12, l, i(u(l+3)>>2), P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto i
	}
	B = o - f
	q = n
	r = f
	C = B
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = R
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto j
	}
	F = n + B
i:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	Y = *J(p.Add(a, u(b)))
	S = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = S
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = Y
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = U
	*I(p.Add(a, v(u(b))+12)) = T
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
k:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto l
	}
	V = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, V-t)
	a = m.M
l:
	W = *I(p.Add(a, v(u(l0))+4))
	w = W
	goto a
f:
	l = A
	goto g
h:
	return
}
func Fn18116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, g, c, L, d, e, h, N, x, k, y, O, z, A, l, b i
	var P, n, o, f, B, q, r, C, Q, D, E, F, R, S, T, G i
	var s, t, U, V, w, H, W i
	var X j
	K = m.G0
	g = K - 32
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	if c == L {
		goto b
	}
	w = c
a:
	H = w + -4
	*I(p.Add(a, v(u(l0))+4)) = H
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = W
	m.G0 = g + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	h = 2
	N = base.I32_div_s((e-d)>>(uint(h)%32)+1, h)
	x = N << (uint(h) % 32)
	k = d - c
	y = d + x - k
	if d == c {
		z = d
		goto d
	}
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, y, c, k)
e:
	O = *I(p.Add(a, v(u(l0))+8))
	z = O
d:
	*I(p.Add(a, v(u(l0))+8)) = z + x
	w = y
	goto a
c:
	A = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(A) % 32)
g:
	b = Fn18112(m, g+12, l, i(u(l+3)>>2), l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto i
	}
	B = o - f
	q = n
	r = f
	C = B
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = Q
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto j
	}
	F = n + B
i:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	X = *J(p.Add(a, u(b)))
	R = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = R
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = X
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = T
	*I(p.Add(a, v(u(b))+12)) = S
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
k:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto l
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, U-t)
	a = m.M
l:
	V = *I(p.Add(a, v(u(l0))+4))
	w = V
	goto a
f:
	l = A
	goto g
h:
	return
}
func Fn18117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, g, c, L, d, e, h, N, x, k, y, O, z, A, l, b i
	var P, n, o, f, B, q, r, C, Q, D, E, F, R, S, T, G i
	var s, t, U, V, w, H, W i
	var X j
	K = m.G0
	g = K - 32
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	if c == L {
		goto b
	}
	w = c
a:
	H = w + -4
	*I(p.Add(a, v(u(l0))+4)) = H
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = W
	m.G0 = g + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	h = 2
	N = base.I32_div_s((e-d)>>(uint(h)%32)+1, h)
	x = N << (uint(h) % 32)
	k = d - c
	y = d + x - k
	if d == c {
		z = d
		goto d
	}
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, y, c, k)
e:
	O = *I(p.Add(a, v(u(l0))+8))
	z = O
d:
	*I(p.Add(a, v(u(l0))+8)) = z + x
	w = y
	goto a
c:
	A = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(A) % 32)
g:
	b = Fn18112(m, g+12, l, i(u(l+3)>>2), l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto i
	}
	B = o - f
	q = n
	r = f
	C = B
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = Q
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto j
	}
	F = n + B
i:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	X = *J(p.Add(a, u(b)))
	R = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = R
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = X
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = T
	*I(p.Add(a, v(u(b))+12)) = S
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
k:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto l
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, U-t)
	a = m.M
l:
	V = *I(p.Add(a, v(u(l0))+4))
	w = V
	goto a
f:
	l = A
	goto g
h:
	return
}
func Fn19403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, d, G, K, L, s, N, O, c, P, t, Q, R, l, w, n i
	var x, y, S, z, T, f, A, U, V, W, C, o, X, Y, Z, D i
	var q, g, r i
	var e, aa, ab, E, k j
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = s
b:
	m.G0 = d + 32
	return r
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		r = c
		goto b
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = Q + R<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+n&z<<(uint(l)%32))), 0, 4)))
	f = 1
	A = n + f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aa
	W = 12
	ab = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	X = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(X)
	Y = 256
	*H(p.Add(a, v(u(c))+96)) = h(Y)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto e
	}
	D = 3
f:
	*I(p.Add(a, v(u(c))+52)) = D
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = E
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = k
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(c))+112)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = k
	*I(p.Add(a, v(u(c))+124)) = V
	*I(p.Add(a, v(u(c))+120)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(g)
	*I(p.Add(a, v(u(c))+180)) = g
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = q
	*B(p.Add(a, v(u(c))+188)) = b(g)
	*I(p.Add(a, u(c))) = 9812820
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = k
	r = c
	goto b
a:
	return 0
e:
	D = f
	goto f
}
func Fn19928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 192, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = -4582834833314545664
	*J(p.Add(a, v(u(c))+176)) = 4640537203540230144
	*J(p.Add(a, v(u(c))+168)) = -4587338432941916160
	*J(p.Add(a, v(u(c))+160)) = 4636033603912859648
	*I(p.Add(a, u(c))) = 10857920
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, d, G, K, L, r, N, O, c, P, s, Q, R, l, t, n i
	var w, x, S, y, T, f, z, U, V, W, A, o, X, Y, Z, C i
	var D, g, q i
	var e, aa, ab, E, k j
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = r
b:
	m.G0 = d + 32
	return q
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		q = c
		goto b
	}
	s = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	t = Q + R<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	w = 6
	x = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(n)>>(uint(w)%32))&x)), 0, 4)))
	y = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+n&y<<(uint(l)%32))), 0, 4)))
	f = 1
	z = n + f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(z)>>(uint(w)%32))&x)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+z&y<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aa
	W = 12
	ab = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	A = 15060140
	*I(p.Add(a, v(u(c))+44)) = A
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = A
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	X = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(X)
	Y = 256
	*H(p.Add(a, v(u(c))+96)) = h(Y)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto e
	}
	C = 3
f:
	*I(p.Add(a, v(u(c))+52)) = C
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = E
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = k
	D = 1
	*I(p.Add(a, v(u(c))+136)) = D
	*B(p.Add(a, v(u(c))+132)) = b(D)
	*I(p.Add(a, v(u(c))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(c))+112)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = k
	*I(p.Add(a, v(u(c))+124)) = V
	*I(p.Add(a, v(u(c))+120)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(g)
	*I(p.Add(a, v(u(c))+180)) = g
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = -1
	*B(p.Add(a, v(u(c))+188)) = b(g)
	*I(p.Add(a, u(c))) = 9812820
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = k
	q = c
	goto b
a:
	return 0
e:
	C = f
	goto f
}
func Fn19996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, D, s, E, F, g, G, H, K, e, l, h, n i
	var o, L, q, N, t, O, P, w, Q, R, c, S, f, x, T, r i
	var y, k j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C-D == 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = s
b:
	m.G0 = d + 32
	return r
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 224, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		r = g
		goto b
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = y
	H = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	e = 2
	l = H + K<<(uint(e)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	n = 6
	o = 67108860
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(h)>>(uint(n)%32))&o)), 0, 4)))
	q = 255
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+h&q<<(uint(e)%32))), 0, 4)))
	t = h + 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(t)>>(uint(n)%32))&o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+t&q<<(uint(e)%32))), 0, 4)))
	w = h + e
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(w)>>(uint(n)%32))&o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+w&q<<(uint(e)%32))), 0, 4)))
	c = Fn19406(m, g, d+16, N, P, R)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		k = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = k
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(f)
		*I(p.Add(a, v(u(c))+192)) = f
		x = 15060140
		*I(p.Add(a, v(u(c))+188)) = x
		T = 1
		*B(p.Add(a, v(u(c))+105)) = b(T)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(f)
		*I(p.Add(a, v(u(c))+212)) = f
		*I(p.Add(a, v(u(c))+208)) = x
		*J(p.Add(a, v(u(c))+200)) = k
		*I(p.Add(a, u(c))) = 10184736
		*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = k
		*B(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 1))) = b(f)
		r = g
		goto b
	}
a:
	return 0
}
func Fn20024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, d, L, q, N, r, O, P, Q, R, s, S, T, c, U, t i
	var V, W, l, w, n, x, y, X, z, Y, f, A, Z, aa, ab, C i
	var o, ac, ad, ae, D, E, g i
	var e, af, ag, F, G j
	K = m.G0
	d = K - 48
	m.G0 = d
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+v(k[3])))
	if q == 512 {
		goto a
	}
	if q == 1024 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = N
	r = 0
	Fn52178(m, 3566, r, d+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	g = r
b:
	m.G0 = d + 48
	return g
a:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	R = *I(p.Add(a, v(u(l3))+24))
	if Q-R == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		g = s
		goto b
	}
c:
	return 0
e:
	T = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, T, 9685386)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if c == 0 {
		g = c
		goto b
	}
	t = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	V = *I(p.Add(a, v(u(l3))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = V + W<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+n&z<<(uint(l)%32))), 0, 4)))
	f = 1
	A = n + f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = af
	ab = 12
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	ad = 256
	*H(p.Add(a, v(u(c))+96)) = h(ad)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	ae = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ae&4096 != 0 {
		goto f
	}
	D = 3
g:
	*I(p.Add(a, v(u(c))+52)) = D
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = F
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aa
	*I(p.Add(a, v(u(c))+120)) = Y
	*I(p.Add(a, u(c))) = 10091304
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	g = c
	goto b
f:
	D = f
	goto g
}
func Fn20026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, d, L, q, N, r, O, P, Q, R, s, S, T, c, U, t i
	var V, W, l, w, n, x, y, X, z, Y, f, A, Z, aa, ab, C i
	var o, ac, ad, ae, D, E, g i
	var e, af, ag, F, G j
	K = m.G0
	d = K - 48
	m.G0 = d
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+v(k[3])))
	if q == 512 {
		goto a
	}
	if q == 1024 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = N
	r = 0
	Fn52178(m, 3566, r, d+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	g = r
b:
	m.G0 = d + 48
	return g
a:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	R = *I(p.Add(a, v(u(l3))+24))
	if Q-R == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		g = s
		goto b
	}
c:
	return 0
e:
	T = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, T, 9685386)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if c == 0 {
		g = c
		goto b
	}
	t = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	V = *I(p.Add(a, v(u(l3))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = V + W<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+n&z<<(uint(l)%32))), 0, 4)))
	f = 1
	A = n + f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = af
	ab = 12
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	ad = 256
	*H(p.Add(a, v(u(c))+96)) = h(ad)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	ae = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ae&4096 != 0 {
		goto f
	}
	D = 3
g:
	*I(p.Add(a, v(u(c))+52)) = D
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = F
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aa
	*I(p.Add(a, v(u(c))+120)) = Y
	*I(p.Add(a, u(c))) = 10092100
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	g = c
	goto b
f:
	D = f
	goto g
}
func Fn20114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, d, L, q, N, r, O, P, Q, R, s, S, T, c, U, t i
	var V, W, l, w, n, x, y, X, z, Y, f, A, Z, aa, ab, C i
	var o, ac, ad, ae, D, E, g i
	var e, af, ag, F, G j
	K = m.G0
	d = K - 48
	m.G0 = d
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+v(k[3])))
	if q == 512 {
		goto a
	}
	if q == 1024 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = N
	r = 0
	Fn52178(m, 3566, r, d+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	g = r
b:
	m.G0 = d + 48
	return g
a:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	R = *I(p.Add(a, v(u(l3))+24))
	if Q-R == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		g = s
		goto b
	}
c:
	return 0
e:
	T = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, T, 9685386)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if c == 0 {
		g = c
		goto b
	}
	t = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	V = *I(p.Add(a, v(u(l3))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = V + W<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+n&z<<(uint(l)%32))), 0, 4)))
	f = 1
	A = n + f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = af
	ab = 12
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	ad = 256
	*H(p.Add(a, v(u(c))+96)) = h(ad)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	ae = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ae&4096 != 0 {
		goto f
	}
	D = 3
g:
	*I(p.Add(a, v(u(c))+52)) = D
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = F
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aa
	*I(p.Add(a, v(u(c))+120)) = Y
	*I(p.Add(a, u(c))) = 10098440
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	g = c
	goto b
f:
	D = f
	goto g
}
func Fn20116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, d, L, q, N, r, O, P, Q, R, s, S, T, c, U, t i
	var V, W, l, w, n, x, y, X, z, Y, f, A, Z, aa, ab, C i
	var o, ac, ad, ae, D, E, g i
	var e, af, ag, F, G j
	K = m.G0
	d = K - 48
	m.G0 = d
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+v(k[3])))
	if q == 512 {
		goto a
	}
	if q == 1024 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = N
	r = 0
	Fn52178(m, 3566, r, d+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	g = r
b:
	m.G0 = d + 48
	return g
a:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	R = *I(p.Add(a, v(u(l3))+24))
	if Q-R == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		g = s
		goto b
	}
c:
	return 0
e:
	T = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, T, 9685386)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if c == 0 {
		g = c
		goto b
	}
	t = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	V = *I(p.Add(a, v(u(l3))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = V + W<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+n&z<<(uint(l)%32))), 0, 4)))
	f = 1
	A = n + f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = af
	ab = 12
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	ad = 256
	*H(p.Add(a, v(u(c))+96)) = h(ad)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	ae = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ae&4096 != 0 {
		goto f
	}
	D = 3
g:
	*I(p.Add(a, v(u(c))+52)) = D
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = F
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aa
	*I(p.Add(a, v(u(c))+120)) = Y
	*I(p.Add(a, u(c))) = 10099232
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	g = c
	goto b
f:
	D = f
	goto g
}
func Fn20118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, d, L, q, N, r, O, P, Q, R, s, S, T, c, U, t i
	var V, W, l, w, n, x, y, X, z, Y, f, A, Z, aa, ab, C i
	var o, ac, ad, ae, D, E, g i
	var e, af, ag, F, G j
	K = m.G0
	d = K - 48
	m.G0 = d
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+v(k[3])))
	if q == 512 {
		goto a
	}
	if q == 1024 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = N
	r = 0
	Fn52178(m, 3566, r, d+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	g = r
b:
	m.G0 = d + 48
	return g
a:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	R = *I(p.Add(a, v(u(l3))+24))
	if Q-R == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		g = s
		goto b
	}
c:
	return 0
e:
	T = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, T, 9685386)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if c == 0 {
		g = c
		goto b
	}
	t = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	V = *I(p.Add(a, v(u(l3))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	w = V + W<<(uint(l)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+n&z<<(uint(l)%32))), 0, 4)))
	f = 1
	A = n + f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(A)>>(uint(x)%32))&y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+A&z<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = af
	ab = 12
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(c))+44)) = C
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	ad = 256
	*H(p.Add(a, v(u(c))+96)) = h(ad)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	ae = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ae&4096 != 0 {
		goto f
	}
	D = 3
g:
	*I(p.Add(a, v(u(c))+52)) = D
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = F
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aa
	*I(p.Add(a, v(u(c))+120)) = Y
	*I(p.Add(a, u(c))) = 10100020
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	g = c
	goto b
f:
	D = f
	goto g
}
func Fn21412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, x, q, r, g, h, y, z, c, A, B, d, C, j, D i
	var E, F, s, G, H, t, J, K, e, L, k, N, O, P, b, l i
	var Q, R, w, S, n i
	f = 0
	o = m.G0
	if l1 == f {
		n = f
		goto b
	}
	x = m.G1
	q = x + 380
	r = l1
	g = l2
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	c = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	j = *I(p.Add(a, v(u(d))+4))
	if u(C-j) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(d))+4)) = j + 8
	s = j
g:
	b = s
	l = 61807
c:
	if b == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, v(u(c))+96)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(c))+100)) = R + 1
	w = r + -1
	if w != 0 {
		r = w
		g = g + 4
		goto d
	}
	n = f
b:
	return n
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 0
	n = 1
	goto b
a:
	return 0
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	t = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *I(p.Add(a, v(u(e))+4))
	if u(L-k) < 8 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = k + 8
	b = k
	l = t
	goto c
f:
	D = Fn52150(m, d, 8)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		s = D
		goto g
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = Fn52150(m, e, 8)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = N
		l = t
		goto c
	}
	m.ExcPending = 0
	m.G0 = o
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
	goto i
}
func Fn21972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, e, x, E, F, y, G, K, L, q, N, g, n, c, O, z i
	var f, P, Q, r, R, k, o, d, S, A, T, l, U, V, s i
	var t, C, w j
	D = m.G0
	e = D - 16
	m.G0 = e
	x = 1
	E = Fn13023(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		s = x
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 384, 4)))
	if G != 15 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 388, 4)))
	if K == 0 {
		goto e
	}
d:
	L = *I(p.Add(a, v(u(l1))+8))
	q = Fn9693(m, 212, L, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q == 0 {
		l = q
		goto b
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = t
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = Fn12992(m, q, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = t
	*I(p.Add(a, v(u(c))+140)) = n
	*I(p.Add(a, v(u(c))+136)) = g
	*I(p.Add(a, v(u(c))+132)) = g
	*B(p.Add(a, v(u(c))+124)) = b(g)
	*I(p.Add(a, v(u(c))+120)) = n
	*I(p.Add(a, v(u(c))+116)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, u(c))) = 9927408
	if n == g {
		z = g
		goto f
	}
	O = Fn9478(m, n)
	a = m.M
	z = O
f:
	*I(p.Add(a, v(u(c))+60)) = z
	*I(p.Add(a, v(u(c))+56)) = n
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = C
	*I(p.Add(a, u(c))) = 9921212
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(f)
	*I(p.Add(a, v(u(c))+204)) = f
	*B(p.Add(a, v(u(c))+200)) = b(f)
	*I(p.Add(a, v(u(c))+196)) = f
	P = 65535
	*H(p.Add(a, v(u(c))+192)) = h(P)
	*I(p.Add(a, v(u(c))+188)) = f
	*B(p.Add(a, v(u(c))+184)) = b(f)
	*I(p.Add(a, v(u(c))+180)) = f
	*J(p.Add(a, v(u(c))+172)) = -1
	*I(p.Add(a, v(u(c))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = f
	l = q
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	if l == 0 {
		s = x
		goto c
	}
	U = Fn10068(m, l, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = U
c:
	m.G0 = e + 16
	return s
a:
	return 0
e:
	Q = *I(p.Add(a, v(u(l1))+8))
	r = Fn9693(m, 164, Q, 9685386)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r == 0 {
		l = r
		goto b
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = w
	k = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = Fn12992(m, r, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = w
	*I(p.Add(a, v(u(d))+140)) = o
	*I(p.Add(a, v(u(d))+136)) = k
	*I(p.Add(a, v(u(d))+132)) = k
	*B(p.Add(a, v(u(d))+124)) = b(k)
	*I(p.Add(a, v(u(d))+120)) = o
	*I(p.Add(a, v(u(d))+116)) = k
	*I(p.Add(a, v(u(d))+112)) = k
	*I(p.Add(a, u(d))) = 9927408
	if o == k {
		A = k
		goto g
	}
	S = Fn9478(m, o)
	a = m.M
	A = S
g:
	*I(p.Add(a, v(u(d))+60)) = A
	*I(p.Add(a, v(u(d))+56)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 8))) = 0
	T = 0
	*B(p.Add(a, v(u(d))+152)) = b(T)
	*I(p.Add(a, u(d))) = 9924648
	l = r
	goto b
}
func Fn22298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, A, d, w, x, B, e, y, j, C, o, k, D i
	var q, E, r, s, l, F, n, G, t, H, z, c, J, K, L, N i
	var O, P, Q, R, T, U, V, W i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		goto g
	}
	d = (b + -1) & f
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = B
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	o = j & (b + -1)
b:
	if o == d {
		r = g
		goto k
	}
i:
	if g == 0 {
		goto l
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	q = k & (b + -1)
c:
	if q == d {
		s = g
		goto d
	}
l:
	*I(p.Add(a, u(x))) = 0
	E = *I(p.Add(a, u(l1)))
	r = E
k:
	if r != 0 {
		s = r
		goto d
	}
	t = 0
e:
	*I(p.Add(a, u(e))) = t
	*I(p.Add(a, u(l1))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = -1
	*I(p.Add(a, v(u(l0))+20)) = H + z
	c = l1 + 8
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if z < J {
		goto n
	}
	K = *I(p.Add(a, v(u(c))+44))
	L = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, K, L&2147483647)
	a = m.M
n:
	N = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < N {
		goto o
	}
	O = *I(p.Add(a, v(u(c))+32))
	P = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, O, P&2147483647)
	a = m.M
o:
	Q = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < Q {
		goto p
	}
	R = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, R, T&2147483647)
	a = m.M
p:
	U = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
q:
	Fn9058(m, l1)
	a = m.M
	return
g:
	if u(f) < u(b) {
		d = f
		goto a
	}
	A = base.I32_rem_u_s(f, b)
	d = A
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto r
	}
	n = l & (b + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	G = *I(p.Add(a, u(l1)))
	t = G
	goto e
j:
	if u(j) < u(b) {
		o = j
		goto b
	}
	C = base.I32_rem_u_s(j, b)
	o = C
	goto b
m:
	if u(k) < u(b) {
		q = k
		goto c
	}
	D = base.I32_rem_u_s(k, b)
	q = D
	goto c
r:
	if u(l) < u(b) {
		n = l
		goto f
	}
	F = base.I32_rem_u_s(l, b)
	n = F
	goto f
}
func Fn22313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, A, d, w, x, B, e, y, j, C, o, k, D i
	var q, E, r, s, l, F, n, G, t, H, z, b, J, K, L, N i
	var O, P, Q, R, T, U, V, W, X, Y, Z i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & f
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = B
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	o = j & (c + -1)
b:
	if o == d {
		r = g
		goto k
	}
i:
	if g == 0 {
		goto l
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	q = k & (c + -1)
c:
	if q == d {
		s = g
		goto d
	}
l:
	*I(p.Add(a, u(x))) = 0
	E = *I(p.Add(a, u(l1)))
	r = E
k:
	if r != 0 {
		s = r
		goto d
	}
	t = 0
e:
	*I(p.Add(a, u(e))) = t
	*I(p.Add(a, u(l1))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = -1
	*I(p.Add(a, v(u(l0))+20)) = H + z
	b = l1 + 8
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 71, 1))))
	if z < J {
		goto n
	}
	K = *I(p.Add(a, v(u(b))+60))
	L = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, K, L&2147483647)
	a = m.M
n:
	N = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < N {
		goto o
	}
	O = *I(p.Add(a, v(u(b))+48))
	P = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, O, P&2147483647)
	a = m.M
o:
	Q = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < Q {
		goto p
	}
	R = *I(p.Add(a, v(u(b))+28))
	T = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, R, T&2147483647)
	a = m.M
p:
	U = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, v(u(b))+16))
	W = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, V, W&2147483647)
	a = m.M
q:
	X = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < X {
		goto r
	}
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
r:
	Fn9058(m, l1)
	a = m.M
	return
g:
	if u(f) < u(c) {
		d = f
		goto a
	}
	A = base.I32_rem_u_s(f, c)
	d = A
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto s
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	G = *I(p.Add(a, u(l1)))
	t = G
	goto e
j:
	if u(j) < u(c) {
		o = j
		goto b
	}
	C = base.I32_rem_u_s(j, c)
	o = C
	goto b
m:
	if u(k) < u(c) {
		q = k
		goto c
	}
	D = base.I32_rem_u_s(k, c)
	q = D
	goto c
s:
	if u(l) < u(c) {
		n = l
		goto f
	}
	F = base.I32_rem_u_s(l, c)
	n = F
	goto f
}
func Fn22724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn22747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, f, c, e, g, h, o, q, k i
	var d j
	_ = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10271304
	l = Fn9782(m, l0+4, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1620, 4)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = d
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 1))) = b(c)
	e = 18399584
	*I(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = d
	g = 4192
	*I(p.Add(a, v(u(l0))+48)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901704, 4)))
	*I(p.Add(a, v(u(l0))+52)) = h
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+76)) = l1
	*I(p.Add(a, v(u(l0))+72)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 1
	q = *I(p.Add(a, v(u(l1))+1740))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = c
	*I(p.Add(a, v(u(l0))+96)) = q
	*I(p.Add(a, v(u(l0))+104)) = 10271496
	k = *I(p.Add(a, v(u(l1))+1620))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = d
	*I(p.Add(a, v(u(l0))+112)) = l0
	*I(p.Add(a, v(u(l0))+132)) = k
	*I(p.Add(a, v(u(l0))+128)) = k
	*I(p.Add(a, v(u(l0))+124)) = e
	*I(p.Add(a, v(u(l0))+120)) = e
	*I(p.Add(a, v(u(l0))+116)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = d
	*J(p.Add(a, v(u(l0))+156)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = c
	*J(p.Add(a, v(u(l0))+208)) = d
	*J(p.Add(a, v(u(l0))+200)) = 500
	*I(p.Add(a, v(u(l0))+196)) = c
	*I(p.Add(a, v(u(l0))+192)) = l1
	*I(p.Add(a, v(u(l0))+188)) = c
	*B(p.Add(a, v(u(l0))+184)) = b(c)
	*I(p.Add(a, v(u(l0))+148)) = g
	return l0
}
func Fn22758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, r, s, c, h, f, t, w, x, y, j, d, z, A, k, l i
	var n, o, q, C, D, E, F, G, H, J, e i
	g = l2
	r = l4
	s = m.G0
	c = s - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if h == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if f == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	if t != 0 {
		goto f
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 826653
	*I(p.Add(a, v(u(c))+4)) = 308417
	*I(p.Add(a, u(c))) = 4
	Fn52178(m, 1243, 0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 32
	return e
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	if u(l1) < u(x) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 82136
	*I(p.Add(a, v(u(c))+16)) = 36238
	Fn52178(m, 1690, 0, c+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = 1
		goto b
	}
a:
	return 0
g:
	j = l1 * 28
	d = f + j
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = l8
	*I(p.Add(a, v(u(d))+16)) = l6
	*B(p.Add(a, v(u(d))+8)) = b(r)
	*I(p.Add(a, v(u(d))+4)) = l3
	*B(p.Add(a, u(d))) = b(g)
	if l7 == 0 {
		l = f
		goto h
	}
	z = Fn52155(m, l0+228, l7, l8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+j)), 20, 4))) = z
	l = k
h:
	n = 0
	if g != 0 {
		e = n
		goto b
	}
	o = l1 * 28
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l+o)), 12, 4)))
	if q == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+268))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+l1<<2)), 0, 4)))
	if u(D) < u(l6) {
		goto d
	}
	if l6 == 0 {
		goto e
	}
	base.MemoryCopy(m, q, l5, l6)
e:
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))) = b(J)
	e = n
	goto b
d:
	E = Fn52155(m, l0+228, l5, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+o)), 12, 4))) = E
	H = *I(p.Add(a, v(u(l0))+268))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+l1<<2)), 0, 4))) = l6
	goto e
}
func Fn22771(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var k, c, r, d, l, s, t, w, x, y, z, A, C, D, E, F i
	var g, e, G, H, K, h, f, L, N, n, O i
	var P, o, Q, R, q, S j
	k = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, v(u(l0))+16))
	l = r - d
	s = *I(p.Add(a, v(u(l0))+60))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, v(u(l0))+64))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(c-w)>>3)*40+28)), 0, 1))))
	if x&32 == 0 {
		goto c
	}
	if u(l) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = d + 8
	h = d
	f = c
e:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if L == 2 {
		goto f
	}
	N = 2
	*B(p.Add(a, v(u(f))+4)) = b(N)
f:
	*I(p.Add(a, u(f))) = h
	if h == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = l1
	*I(p.Add(a, v(u(l0))+68)) = f + 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	q = R + 8
	*J(p.Add(a, v(u(l0))+104)) = q
	S = *J(p.Add(a, v(u(l0))+96))
	if v(q) < v(S) {
		goto a
	}
g:
	n = 0
	Fn52178(m, 6110, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	return base.B2i32(c == 0)
h:
	K = *I(p.Add(a, v(u(l0))+68))
	h = y
	f = K
	goto e
c:
	if u(l) < 8 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+16)) = d + 8
	g = d
	e = c
j:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if G == 1 {
		goto k
	}
	H = 1
	*B(p.Add(a, v(u(e))+4)) = b(H)
k:
	*I(p.Add(a, u(e))) = g
	if g == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l1
	*I(p.Add(a, v(u(l0))+68)) = e + 8
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	o = P + 8
	*J(p.Add(a, v(u(l0))+104)) = o
	Q = *J(p.Add(a, v(u(l0))+96))
	if v(o) < v(Q) {
		goto a
	}
	goto g
d:
	y = Fn52150(m, l0+12, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
i:
	C = Fn52150(m, l0+12, 8)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		F = *I(p.Add(a, v(u(l0))+68))
		g = C
		e = F
		goto j
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn22980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn23060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, b, c, o, f, q, r, s, t, e, w, g, x, y, z i
	var h, k, l, A i
	var B, C, D j
	n = m.G0
	d = n - 416
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+408)), 0, 4))) = o
	B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 400, 8))) = B
	f = *I(p.Add(a, u(c)))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
		e = 0
	}
b:
	if b == c {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(c))) = w
	g = 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4))) = x
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, v(u(c))+4)) = C
	y = *I(p.Add(a, u(b)))
	switch y {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	D = *J(p.Add(a, v(u(d))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = D
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = A
	switch f {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
c:
	m.G0 = d + 416
	return
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	base.MemoryCopy(m, d+12, c+20, i(388))
	e = t
	goto b
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	base.MemoryCopy(m, d+12, c+20, i(196))
	e = s
	goto b
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	base.MemoryCopy(m, d+12, c+20, i(224))
	e = r
	goto b
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = q
	goto b
k:
	l = 16
	base.MemoryCopy(m, c+l, b+l, i(392))
	goto a
j:
	k = 16
	base.MemoryCopy(m, c+k, b+k, i(200))
	goto a
i:
	h = 16
	base.MemoryCopy(m, c+h, b+h, i(228))
	goto a
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = z
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	base.MemoryCopy(m, b+20, d+12, i(388))
	goto c
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	base.MemoryCopy(m, b+20, d+12, i(196))
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	base.MemoryCopy(m, b+20, d+12, i(224))
	goto c
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	goto c
}
func Fn23187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn23196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn23213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, n, l, x, b, y, z, A, C, D, E, F, G, d, e, o i
	var q, r, f, H, K, L, g, h, c, k, N, O, P, Q, R, s i
	var S, t i
	var T, U, V j
	_ = E
	w = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1256, 4)))
	if n == 0 {
		goto c
	}
	l = n
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	b = x
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	E = Fn23981(m, A, D, 0, b+228)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = l3
	*I(p.Add(a, v(u(b))+232)) = l2
	if l4 == 0 {
		goto b
	}
	G = i(*B(p.Add(a, v(u(b))+103)))
	if G != 0 {
		goto b
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if o == 3 {
		g = d
		h = d
		c = d
		k = d
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+12))
	r = *I(p.Add(a, v(u(e))+8))
	if q != r {
		goto g
	}
	f = 0
	g = f
	h = f
	c = f
	k = f
d:
	N = Fn13380(m, b, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	V = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = V
	R = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = R
	*I(p.Add(a, v(u(l1))+8)) = k
	*I(p.Add(a, v(u(l1))+20)) = g
	*I(p.Add(a, v(u(l1))+12)) = h
i:
	if N == 0 {
		goto b
	}
	return 1
c:
	return 0
j:
	S = *I(p.Add(a, v(u(l))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 224, 4)))
	if t != 0 {
		l = t
		goto e
	}
	goto c
a:
	return 0
b:
	s = *I(p.Add(a, v(u(b))+220))
	if s != 0 {
		b = s
		goto f
	}
	goto j
g:
	*I(p.Add(a, v(u(l1))+12)) = r
	H = *I(p.Add(a, v(u(l1))+8))
	K = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(l1))+8)) = K
	L = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = o
	g = L
	h = q
	c = e
	k = H
	goto d
h:
	P = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	if c == 0 {
		goto k
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = Q
	*I(p.Add(a, v(u(l1))+8)) = k
	*I(p.Add(a, v(u(l1))+20)) = g
	*I(p.Add(a, v(u(l1))+12)) = h
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn23230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn23504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, f, g, F, c, G, h, H, J, K, L, j, N, e, O, k i
	var P, Q, R, S, l, T, U, V, n, o, W, X, Y, Z, q, aa i
	var ab, ac, ad, ae, r, af, ag, ah, s, t, ai, aj, ak, w, al, x i
	var am, an, ao, y, z i
	var A, C d
	_ = H
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = l1
	g = E
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = F + l3
	*I(p.Add(a, u(l2))) = c
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*I(p.Add(a, u(l2))) = c + 8
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*I(p.Add(a, u(l2))) = c + 16
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = g + 51
	if u(h) <= u(G) {
		goto c
	}
	H = Fn28751(m, l0, h, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+4))
	j = K + L
	if l4 == 0 {
		goto d
	}
	N = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(N)
	e = 1
	O = *I(p.Add(a, v(u(l0))+4))
	k = O + e
	*I(p.Add(a, v(u(l0))+4)) = k
	P = *I(p.Add(a, u(l0)))
	Q = Fn65639(m, A, e, 25, P+k, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+4))
	l = Q + S
	*I(p.Add(a, v(u(l0))+4)) = l
	T = *I(p.Add(a, u(l0)))
	U = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(T+l)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+4))
	n = 1
	o = V + n
	*I(p.Add(a, v(u(l0))+4)) = o
	W = *I(p.Add(a, u(l0)))
	X = Fn65639(m, C, n, 25, W+o, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+4))
	q = X + Z
	*I(p.Add(a, v(u(l0))+4)) = q
	aa = *I(p.Add(a, u(l0)))
	ab = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+q)), 0, 1))) = b(ab)
	w = e
e:
	al = *I(p.Add(a, v(u(l0))+4))
	x = al + w
	*I(p.Add(a, v(u(l0))+4)) = x
	am = *I(p.Add(a, u(l0)))
	an = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(am+x)), 0, 1))) = b(an)
	ao = *I(p.Add(a, v(u(l0))+4))
	y = ao + 1
	*I(p.Add(a, v(u(l0))+4)) = y
	z = f + -1
	if z != 0 {
		f = z
		g = y
		goto b
	}
	return
a:
	return
d:
	ac = Fn65639(m, A, 1, 25, j, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+4))
	r = ac + ae
	*I(p.Add(a, v(u(l0))+4)) = r
	af = *I(p.Add(a, u(l0)))
	ag = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(af+r)), 0, 1))) = b(ag)
	ah = *I(p.Add(a, v(u(l0))+4))
	s = 1
	t = ah + s
	*I(p.Add(a, v(u(l0))+4)) = t
	ai = *I(p.Add(a, u(l0)))
	aj = Fn65639(m, C, s, 25, ai+t, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = aj
	goto e
}
func Fn23760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, o, q, r, f, s, t, w, x, y, z, A, C, D, E i
	var F, G, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, d, ad, e, ae, af, ag, ah, ai, g i
	var l j
	_, _, _, _, _, _ = y, D, L, R, X, ab
	c = Fn24176(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 4)))
	m.T0[q].(func(*base.Module, i))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if f == 0 {
		goto b
	}
	s = Fn9478(m, f)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, c, f, s, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	G = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, c, 215244, 6, F)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, k[4]))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, c, 213874, 5, O)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	T = Fn9478(m, l2)
	a = m.M
	U = *I(p.Add(a, k[4]))
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, c, l2, T, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if ad != 3 {
		goto f
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = l
	*I(p.Add(a, v(u(d))+72)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
f:
	ae = 0
	*B(p.Add(a, v(u(l0))+v(k[5]))) = b(ae)
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 92, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto g
	}
	g = 1
h:
	return g
a:
	return 0
b:
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
d:
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
g:
	g = -1
	goto h
}
func Fn24146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn24239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn25062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn25357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn25727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, e, A, g, C, D, d, o, E, F, q, h, f, G, H i
	var K, r, L, k, N, O, P, Q, s, t, R, S, w, x, T, U i
	var y, l i
	var n j
	z = m.G0
	c = z - 80
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(A-g) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 16
	d = g
d:
	if d != 0 {
		goto e
	}
	l = 0
b:
	m.G0 = c + 80
	return l
c:
	C = Fn52150(m, e, 16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = C
		goto d
	}
a:
	return 0
e:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = o
	*J(p.Add(a, v(u(d))+4)) = 0
	E = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(d))) = E
	if l1 == o {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	q = l1
	h = l2
	f = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, u(l3)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	r = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+K<<(uint(r)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(L+f&255<<(uint(r)%32))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = -4294967296
	*J(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = k
	*I(p.Add(a, v(u(c))+8)) = G
	s = 1
	*B(p.Add(a, v(u(c))+24)) = b(s)
	*B(p.Add(a, v(u(c))+25)) = b(base.B2i32(P == s))
	t = 0
	R = Fn25679(m, d, c+8, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		l = t
		goto b
	}
	w = q + -1
	if w != 0 {
		q = w
		h = h + 4
		f = f + 1
		goto g
	}
f:
	base.MemoryFill(m, c+8, i(0), i(41))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = x
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = n
	T = Fn25683(m, d, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto h
	}
	y = d
i:
	l = y
	goto b
h:
	y = x
	goto i
}
func Fn25896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var f, o, b, q, g, r, d, h, e, s, t, w, x, y, c, z i
	var A, B, C, D, E, F, G, k, H, K, L, N, O, P, Q, R i
	var S, l i
	var T, U, V, n, W j
	_, _ = x, N
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	*J(p.Add(a, v(u(l0))+4)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, u(l0))) = q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if g == f {
		goto e
	}
	r = *I(p.Add(a, v(u(l2))+4))
	d = r
	h = g << 2
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	T = m.T0[t].(func(*base.Module, i) j)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
	if 1 < v(base.I64_popcnt(T&2305843009213693951)) {
		goto d
	}
	x = Fn13954(m, l0, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	l = h + -4
	if l != 0 {
		d = d + 4
		h = l
		goto f
	}
e:
	m.G0 = b + 16
	return
a:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if S == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
g:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return
d:
	if l4 == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 2 {
		goto h
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 672, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 19 {
		goto c
	}
h:
	k = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 188, 4)))
	U = m.T0[K].(func(*base.Module, i) j)(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	n = U & 2305843009213693951
	if V&n == n {
		goto c
	}
	N = Fn13954(m, l0, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
c:
	P = *I(p.Add(a, v(u(b))+12))
	Fn25929(m, l1, P, l3, l4, l5, l6, l7, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn26452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn26572(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, k, l, n, o, d, q i
	var b, e, f j
	g = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 2))) = h(l)
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b
	*I(p.Add(a, v(u(l0))+28)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = b
	base.MemoryFill(m, l0+56, i(0), i(40))
	n = *I(p.Add(a, u(c)))
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 2))) = h(o)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = n
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 2))) = h(d)
	*I(p.Add(a, v(u(l0))+160)) = d
	q = *I(p.Add(a, u(c)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 2))) = h(d)
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = f
	*J(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+156)) = q
	base.MemoryFill(m, l0+168, i(0), i(108))
	return l0
}
func Fn26719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, L, f, b, l, n, g, h, o, N, w, O, P, Q, R i
	var S, T, U, V, W, X, q, x, Y, y, Z, aa, ab, ac, ad, j i
	var k, c, d, z, A, ae, af, C, ag, D, ah, E, r, ai, aj, ak i
	var F, G, J, al, e, am, an, K i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	f = 0
	b = t
	l = s + 4
	n = f
	g = f
	h = f
	o = f
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+i(u(w)>>3))), 0, 1))))
	if i(u(O)>>(uint(w&7)%32))&1 == 0 {
		j = n
		k = g
		c = h
		d = o
		goto c
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(b))+100)))
	if T&16 != 0 {
		goto g
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 376, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		q = h
		goto h
	}
g:
	q = h + 1
h:
	x = R + o
	Y = *I(p.Add(a, v(u(b))+100))
	y = (Y^-1)&1 + n
	Z = *I(p.Add(a, u(b)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 168, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 16 {
		j = y
		k = g
		c = q
		d = x
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	j = y
	k = g + base.B2i32(ad != 0)
	c = q
	d = x
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if z != 0 {
		b = z
		l = l + 4
		n = j
		g = k
		h = c
		o = d
		goto f
	}
	if j|k == 0 {
		goto i
	}
	A = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 396, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1688, 1))))
	C = i(u(ae+7)>>3) + d + af
	if c != 0 {
		E = A
		r = C
		goto d
	}
	e = C
b:
	if l1 == 0 {
		K = e
		goto j
	}
	am = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 280, 4)))
	K = an + e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = K
	return
e:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1688, 1))))
	e = al
	goto b
a:
	return
d:
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 112, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 304, 4)))
	F = aj + r - ak
	G = 4
	if u(G) < u(F) {
		goto k
	}
	J = G
l:
	e = J + r
	goto b
i:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1688, 1))))
	D = d + ag
	if c == 0 {
		e = D
		goto b
	}
	ah = *I(p.Add(a, u(l0)))
	E = ah
	r = D
	goto d
k:
	J = F
	goto l
}
func Fn26722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var k, D, f, E, F, G, o, c, d, l, g, q, K, r, s, t i
	var w, L, N, x, y, O, P, Q, R, S, T, U, z, A, V, W i
	var h, n, e, C, X, Y, Z, aa i
	var ab, ac, ad j
	k = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 4)))
	o = G + l2*112 + 52
	c = l0
	d = k
	l = k
	g = k
d:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if ab&(l3^-1) != 0 {
		goto a
	}
	q = c + 20
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if d != K {
		goto a
	}
	r = c + 24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s&g != 0 {
		goto a
	}
	if l4 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+d<<2)), 0, 4))) = c
e:
	t = s | g
	w = d + 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+d*24)), 14, 2))))
	x = l + N
	if l7 == 0 {
		h = x
		n = t
		e = w
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 188, 4)))
	ac = m.T0[P].(func(*base.Module, i) j)(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*J(p.Add(a, u(l7))) = ac | ad
	R = *I(p.Add(a, u(o)))
	S = *I(p.Add(a, u(q)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+S*24)), 21, 1))))
	if T != 0 {
		goto f
	}
	A = 0
g:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))))
	W = V | A
	*B(p.Add(a, u(l8))) = b(W)
	h = x
	n = t
	e = w
b:
	C = c + 72
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if X != Y {
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if Z == l2 {
		c = C
		d = e
		l = h
		g = n
		goto d
	}
h:
	if e != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 444578
	Fn52178(m, 1815, 0, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
j:
	m.G0 = f + 16
	return
a:
	h = l
	n = g
	e = d
	goto b
c:
	return
f:
	U = i(*B(p.Add(a, u(r))))
	z = 1
	A = i(u(U)>>(uint(z)%32)) & z
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = e
	goto j
}
func Fn26798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn26899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, c, D, E, n, o, F, f, q, G, r, s, H, t, K i
	var L, N, e, O, g, P, Q, R, b, w, S, x, T, U, V, W i
	var d, y, X, Y, Z, aa, ab, h i
	var l, z, A, ac j
	_, _ = B, Z
	B = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14840800, 4)))
	o = Fn52155(m, D, E, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = l2 * 24
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 4)))
	G = *I(p.Add(a, v(u(l0))+12))
	r = Fn9478(m, q)
	a = m.M
	s = Fn52155(m, G, q, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l0, f+14839120)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		h = t
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(O-g) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 24
	b = g
d:
	if b == 0 {
		goto e
	}
	w = Fn24176(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	x = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = x
	*I(p.Add(a, v(u(b))+8)) = s
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	if o != 0 {
		goto h
	}
	z = l
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 80, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, w, 16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto j
	}
	A = z | base.I64_extend_i32_u(o)
k:
	*J(p.Add(a, u(b))) = A
e:
	d = 0
	y = Fn26118(m, l1, l0, b, d, d, 2, 3, d, d, d, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y == 0 {
		h = t
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = y
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 336, 4)))
	Z = Fn26137(m, Y, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+12))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 336, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 524, 8))) = base.I64_rotl(ac, j(32))
	h = 0
b:
	m.G0 = c + 16
	return h
a:
	return 0
c:
	P = Fn52150(m, e, 24)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto d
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
f:
	x = r
	goto g
h:
	z = base.I64_extend_i32_u(n) << 32
	goto i
j:
	A = l
	goto k
}
func Fn27081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, c, r, d, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, g, f, H, J, h, K, L, N, k, O, P, Q, R i
	var l, T, U, n, V, W, X, Y, Z, aa, ab, e i
	var ac, ad j
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	c = Fn11138(m, b+16, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn11138(m, b+4, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = Fn46958(m, q, c, d, b+28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
e:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(c)))
	Fn9058(m, G)
	a = m.M
f:
	g = 1
	if t != 0 {
		e = g
		goto b
	}
	f = *I(p.Add(a, v(u(b))+28))
	if f != 0 {
		goto g
	}
	e = 0
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	A = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, u(c)))
	Fn9058(m, C)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
d:
	x = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto i
	}
	z = *I(p.Add(a, u(d)))
	Fn9058(m, z)
	a = m.M
i:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 324, 4)))
	h = m.T0[J].(func(*base.Module, i) i)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	N = *I(p.Add(a, u(h)))
	k = *I(p.Add(a, v(u(b))+28))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 328, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, k, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		e = g
		goto b
	}
	l = *I(p.Add(a, v(u(b))+28))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 324, 4)))
	n = m.T0[U].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if N != L {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if W == X {
		e = 0
		goto b
	}
j:
	Y = *I(p.Add(a, v(u(l0))+1028))
	Z = *I(p.Add(a, v(u(b))+28))
	aa = Fn46964(m, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
	goto b
}
func Fn27356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var t u
	a := m.M
	var h, w, e, x, y, l, z, A, c, C, D, E, F, d, G, H i
	var K, L, N, O, P, Q, R, T, q, f, V, r, n, s, o, W i
	var X, g i
	var Y, Z j
	_, _, _ = x, C, X
	h = 0
	w = m.G0
	e = w - 32
	m.G0 = e
	if l0 == h {
		g = h
		goto a
	}
	if l2 == 0 {
		g = h
		goto a
	}
	if u(l3+-3) < 4294967294 {
		g = h
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17906892, 4)))
	l = *I(p.Add(a, k[8]))
	if u(y-l) < 48 {
		goto d
	}
	*I(p.Add(a, k[8])) = l + 48
	c = l
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = c
	if c == 0 {
		g = c
		goto a
	}
	base.MemoryFill(m, c, i(0), i(48))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*J(p.Add(a, u(c))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = l1
	C = Fn9563(m, 17906928, 0)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+4))
	d = Fn9782(m, e+8, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn27359(m, e+24, D, d, d, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto g
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
g:
	T = 1
	*B(p.Add(a, k[9])) = b(T)
	q = 17906928
h:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	r = 0
	n = f & 2147483647
	if n == 1 {
		goto i
	}
	s = f + -1
j:
	if n == 2147483647 {
		goto k
	}
	o = s
l:
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(f), base.Ui32(o)))
	if f != W {
		goto h
	}
	if o != 0 {
		goto c
	}
	if V != 0 {
		goto m
	}
	if -1 < f {
		goto c
	}
m:
	X = Fn9368(m, q, n)
	a = m.M
c:
	g = c
a:
	m.G0 = e + 32
	return g
d:
	z = Fn52150(m, 17906884, 48)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
b:
	return 0
f:
	K = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto n
	}
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
i:
	s = r
	goto j
k:
	o = r
	goto l
}
func Fn27360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn27549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, k, c, e, d, l, n, o, f, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, g, H, K, L i
	var N, O j
	_, _, _, _, _, _ = l, o, s, D, F, H
	h = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17907324, 4)))
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 5
b:
	F = Fn9466(m, l1, c+16, 1024)
	a = m.M
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1023, 1))) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
c:
	m.G0 = c + 32
	return
d:
	g = *I(p.Add(a, v(u(c))+16))
	H = Fn9466(m, l1, g, 1024)
	a = m.M
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1023, 1))) = b(K)
	*I(p.Add(a, v(u(l0))+4)) = l1
	L = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, g, L&2147483647)
	a = m.M
	goto c
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), base.Ui32(i(1))))
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if f == n {
		goto e
	}
	Fn27522(m, c, f, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
g:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+16))
	A = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = C
	O = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+16)) = O
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 5
	E = i(*S(p.Add(a, v(u(c))+27)))
	if E < 0 {
		goto d
	}
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	goto g
f:
	r = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), base.Ui32(i(1))))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(c))+16))
	x = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return
}
func Fn27829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, c, l, y, n, z, A, C, D, f, o, E, e, F, g i
	var G, H, K, L, N, O, q, P, Q, R, S, T, r, V, s, d i
	var W, t, X i
	var h, Y, Z j
	w = 0
	x = m.G0
	c = x - 112
	m.G0 = c
	l = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l
	*I(p.Add(a, v(u(c))+16)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(w)
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+12)) = c + 32
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l2))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if C != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	e = m.T0[E].(func(*base.Module, i, i) i)(m, f, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 1
	if e == 0 {
		d = g
		goto b
	}
	G = *I(p.Add(a, k[4]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	L = Fn28781(m, G, H, K, c+8, c+7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = g
		goto b
	}
	O = *I(p.Add(a, u(e)))
	q = Fn27758(m, l0, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == -1 {
		d = g
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = base.I64_extend_i32_u(q)
e:
	d = 0
b:
	W = i(*B(p.Add(a, v(u(c))+28)))
	if W != 1 {
		goto f
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	X = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, X)
	a = m.M
f:
	m.G0 = c + 112
	return d
c:
	s = 1
	if h < 0 {
		d = s
		goto b
	}
	Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4))))
	if v(Z) <= v(h) {
		d = s
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = h
	goto e
a:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if T != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	V = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, V)
	a = m.M
g:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	return 0
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	h = m.T0[Q].(func(*base.Module, i) j)(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn28096(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, y, z, h, A, l, C, f, q, g, n, D, E, F, c i
	var G, e, H, K, L, N, o, O, P, Q, R, r, S, d, T, s i
	var U, t, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag j
	w = m.G0
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4))) = h
	*I(p.Add(a, v(u(f))+64)) = 14814388
	*I(p.Add(a, v(u(f))+68)) = f + 64
	q = *I(p.Add(a, v(u(l))+8))
	if q == h {
		goto d
	}
	g = q
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	D = *I(p.Add(a, u(g)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	m.T0[E].(func(*base.Module, i))(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l))+8)) = n
	if n != 0 {
		g = n
		goto e
	}
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, u(c)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if K != 1 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6944, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, v(u(e))+v(k[10]))) = N
	ae = *J(p.Add(a, v(u(e))+1432))
	*J(p.Add(a, v(u(e))+1432)) = ae & -4194305
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	Fn25478(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1084, 4)))
	Fn23201(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	S = *I(p.Add(a, v(u(c))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 8))) = af
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = T
	s = *I(p.Add(a, v(u(c))+16))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 8)))
	*J(p.Add(a, v(u(d))+8)) = ag
	*I(p.Add(a, v(u(o))+1084)) = 0
	U = *I(p.Add(a, v(u(c))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4))) = t
	V = *I(p.Add(a, v(u(c))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 5884, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, v(u(d))+20)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, v(u(d))+1736)) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, v(u(d))+1016)) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 936, 1))) = b(ad)
c:
	return l0
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = w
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
func Fn28097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, t, c, j, l, n, o, q, w, x, y, z, A, C, D, E i
	var F, G, r, e, H, f, J, K, L, N, g, h, O, s i
	d = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	l = *I(p.Add(a, v(u(l0))+12))
	n = l1 + 1724
	*I(p.Add(a, v(u(l0))+12)) = n
	o = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = d
	q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = 9761244
	*I(p.Add(a, v(u(l0))+v(k[11]))) = c + 12
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 516, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 520, 4)))
	y = Fn26237(m, l0, w, x, l1, l4, l3, c+11)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+12)) = l
	*I(p.Add(a, v(u(l0))+v(k[11]))) = j
	*I(p.Add(a, v(u(l0))+20)) = q
	*I(p.Add(a, v(u(l0))+8)) = o
	s = 1
d:
	m.G0 = c + 32
	return s
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1800, 4)))
	C = i(*B(p.Add(a, v(u(l2))+512)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 306, 1))) = b(C)
	D = i(*B(p.Add(a, v(u(c))+11)))
	if D != 0 {
		r = 1
		e = d
		goto e
	}
	E = Fn26185(m, l0, l1, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(c))+11)))
	r = G
	e = E
e:
	*I(p.Add(a, v(u(l0))+v(k[11]))) = j
	H = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = l
	f = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = o
	J = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = q
	*I(p.Add(a, v(u(c))+20)) = H
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+28)) = J
	if e != 0 {
		g = f
		h = e
		goto b
	}
	if r&1 == 0 {
		g = f
		h = e
		goto b
	}
	K = Fn26185(m, l0, l1, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(c))+16))
	g = N
	h = K
b:
	O = *I(p.Add(a, v(u(l1))+1800))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 128, 4))) = g
	s = h
	goto d
a:
	return 0
}
func Fn28188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, d, l, f, n, o, q, b, r, s, t, w, x, e i
	var y, g, z, A, B, c, C, D, E i
	h = m.G0
	if l1 == 0 {
		goto a
	}
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(l-f) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	b = f
e:
	if b != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	return 1
a:
	if l2 == 0 {
		goto b
	}
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(y-g) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	c = g
h:
	if c != 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 0
	return 1
d:
	n = Fn52150(m, d, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto e
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(l0))+132)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	*I(p.Add(a, v(u(l0))+136)) = t + 1
	goto a
b:
	return 0
g:
	z = Fn52150(m, e, 8)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto h
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(l0))+132)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	*I(p.Add(a, v(u(l0))+136)) = E + 1
	goto b
}
func Fn28436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, d, l, n, o, q, r, s, e, t, w, x, y, f, z i
	var A, C, g, h, D, E, F, G, H, c, K, L, N, O, P i
	var Q, R j
	_ = F
	k = m.G0
	b = k - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 164, 4)))
	if d != 0 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if l&1 == 0 {
		goto d
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14841520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	Fn52178(m, 1399, 0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
b:
	m.G0 = b + 32
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10832472
	*I(p.Add(a, v(u(b))+16)) = 15920
	Fn28523(m, b+24, l2, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(b))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if f == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(b))+8))
	m.T0[f].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if g != 0 {
		goto h
	}
	h = 0
	Fn52178(m, 1397, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if c == 0 {
		goto b
	}
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return
e:
	r = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if e == 0 {
		goto j
	}
	t = *I(p.Add(a, v(u(b))+8))
	m.T0[e].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(Q)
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
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = H
	goto b
i:
	E = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn28438(m, b+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn28622(m *base.Module, l0 int32) {
	a := m.M
	var y, g, n, z, c, o, q, r, A, j, s, C, l, d, D, E i
	var F, G, t, w, e, J, K, L, N, O, P, Q, R, x, f, S i
	var T, U, V, W, X, Y i
	_, _, _, _ = K, O, P, U
	y = m.G0
	g = y - 16
	m.G0 = g
	if l0 == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	switch z + -2 {
	case 0, 2:
		goto c
	default:
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	if c == 0 {
		l = n
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
		goto f
	}
	q = 0
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
	r = 18399584
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+4)) = r
	A = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = A
	j = o
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn9058(m, j)
	a = m.M
	if s != 0 {
		j = s
		goto g
	}
f:
	C = *I(p.Add(a, u(l0)))
	l = C
e:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = d
	*I(p.Add(a, v(u(l0))+704)) = d
	*I(p.Add(a, v(u(l0))+648)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4))) = d
	*I(p.Add(a, v(u(l0))+636)) = d
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 857, 1))))
	*B(p.Add(a, v(u(l0))+857)) = b(d)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 320, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	if t == 0 {
		goto i
	}
	w = 1
	e = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, w, e, e, e, e, w, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*B(p.Add(a, v(u(l0))+857)) = b(D)
	Fn28610(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	Fn28673(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn28616(m, l0)
	a = m.M
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 856, 1))))
	if Y != 1 {
		goto b
	}
	Fn9058(m, l0)
	a = m.M
b:
	m.G0 = g + 16
	return
h:
	x = 1
	f = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l0, x, f, f, f, f, x, f, g+15)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto d
	}
a:
	return
i:
	*I(p.Add(a, v(u(l0))+80)) = 2014
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	O = Fn9465(m, l0+85, N)
	a = m.M
	P = 0
	Q = i(*H(p.Add(a, k[12])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(Q)
	R = *I(p.Add(a, k[13]))
	*I(p.Add(a, v(u(l0))+597)) = R
	goto d
}
func Fn28639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, A, c, w, x, B, d, y, j, C, o, k, D i
	var q, E, r, s, l, F, n, G, t, H, z, e, J, K, L, N i
	var O, P i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		goto g
	}
	c = (b + -1) & f
a:
	w = *I(p.Add(a, u(l0)))
	x = w + c<<2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	d = B
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != l1 {
		d = y
		goto h
	}
	if d == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	o = j & (b + -1)
b:
	if o == c {
		r = g
		goto k
	}
i:
	if g == 0 {
		goto l
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	q = k & (b + -1)
c:
	if q == c {
		s = g
		goto d
	}
l:
	*I(p.Add(a, u(x))) = 0
	E = *I(p.Add(a, u(l1)))
	r = E
k:
	if r != 0 {
		s = r
		goto d
	}
	t = 0
e:
	*I(p.Add(a, u(d))) = t
	*I(p.Add(a, u(l1))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = -1
	*I(p.Add(a, v(u(l0))+20)) = H + z
	e = l1 + 8
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if z < J {
		goto n
	}
	K = *I(p.Add(a, v(u(e))+12))
	L = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, K, L&2147483647)
	a = m.M
n:
	N = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < N {
		goto o
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
o:
	Fn9058(m, l1)
	a = m.M
	return
g:
	if u(f) < u(b) {
		c = f
		goto a
	}
	A = base.I32_rem_u_s(f, b)
	c = A
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto p
	}
	n = l & (b + -1)
f:
	if n == c {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = d
	G = *I(p.Add(a, u(l1)))
	t = G
	goto e
j:
	if u(j) < u(b) {
		o = j
		goto b
	}
	C = base.I32_rem_u_s(j, b)
	o = C
	goto b
m:
	if u(k) < u(b) {
		q = k
		goto c
	}
	D = base.I32_rem_u_s(k, b)
	q = D
	goto c
p:
	if u(l) < u(b) {
		n = l
		goto f
	}
	F = base.I32_rem_u_s(l, b)
	n = F
	goto f
}
func Fn28803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, d, l, z, g, A, W, C, X, D, t, n, o, q, w, Y i
	var E, Z, F, aa, e, G, f, J, ab, K, h, r, L, N, ac, O i
	var P, s, x, Q, ad, R, ae, j, S, af, ag, ah, ai, aj, ak, k i
	var y, T, U, c i
	V = m.G0
	d = V - 32
	m.G0 = d
	l = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if g != 0 {
		goto h
	}
	A = 4
i:
	W = *I(p.Add(a, v(u(l0))+8))
	if g != 0 {
		goto j
	}
	C = 4
k:
	X = i(*B(p.Add(a, v(u(l0))+20)))
	if X != 0 {
		goto l
	}
	D = W * C
m:
	if g != 0 {
		goto n
	}
	t = 3
o:
	n = z + A + D + t*l1
	o = *I(p.Add(a, v(u(l0))+12))
	if u(z+o) < u(n+t) {
		c = l
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	switch q + -4 {
	case 0, 1, 2:
		goto c
	case 3, 4:
		goto p
	default:
	}
	E = n + 1
	if g == 0 {
		F = E
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	e = Z
q:
	if u(o) <= u(e) {
		c = l
		goto a
	}
	if 15 < u(q) {
		c = l
		goto a
	}
	G = i(1) << (uint(q) % 32)
	if G&36879 != 0 {
		goto r
	}
	if G&3584 != 0 {
		goto s
	}
	if i(1)<<(uint(q)%32)&384 == 0 {
		c = l
		goto a
	}
	k = e + 4
	y = o
e:
	T = 1
	if u(k) < u(e) {
		c = T
		goto a
	}
	if u(y) < u(k) {
		c = T
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	c = U
a:
	m.G0 = d + 32
	return c
h:
	A = 8
	goto i
j:
	C = 6
	goto k
l:
	D = 0
	goto m
n:
	t = 5
	goto o
d:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	e = aa
	goto q
c:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = w
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = w
	c = w
	goto a
p:
	if g != 0 {
		goto c
	}
	F = n + 1
	goto d
r:
	f = d + 8
	J = *I(p.Add(a, v(u(l0))+8))
	if u(l1) < u(J) {
		goto t
	}
	ab = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))) = b(ab)
	*I(p.Add(a, u(f))) = 0
b:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if ag != 10 {
		goto u
	}
	c = 1
	goto a
s:
	k = e + 8
	y = o
	goto e
t:
	K = *I(p.Add(a, u(l0)))
	h = i(*B(p.Add(a, v(u(l0))+21)))
	if h != 0 {
		goto v
	}
	r = 3
w:
	if h != 0 {
		goto x
	}
	L = 4
y:
	if h != 0 {
		goto z
	}
	N = 4
A:
	ac = i(*B(p.Add(a, v(u(l0))+20)))
	if ac != 0 {
		goto B
	}
	O = N * J
C:
	P = r*l1 + L + O
	s = K + P
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	switch x + -4 {
	case 0, 1, 2:
		goto f
	case 3, 4:
		goto D
	default:
	}
	Q = s + 1
	if h == 0 {
		R = Q
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	j = ad
E:
	S = *I(p.Add(a, v(u(l0))+12))
	if u(S) < u(j) {
		goto F
	}
	if u(P+r) <= u(j) {
		goto G
	}
F:
	af = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))) = b(af)
	*I(p.Add(a, u(f))) = 0
	goto b
g:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	j = ae
	goto E
f:
	Fn28795(m, f, x, s+1, r+-1)
	a = m.M
	goto b
D:
	if h != 0 {
		goto f
	}
	R = s + 1
	goto g
v:
	r = 5
	goto w
x:
	L = 8
	goto y
z:
	N = 6
	goto A
B:
	O = 0
	goto C
G:
	Fn28796(m, f, x, K+j, S-j)
	a = m.M
	goto b
u:
	ah = *I(p.Add(a, v(u(d))+8))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(d))+20))
	ak = *I(p.Add(a, v(u(l0))+12))
	k = ah - ai + aj
	y = ak
	goto e
}
func Fn28879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, k, l, q, s, t, w, x, h, f, d, y, n, r, b, z i
	var A, j, e, C, D, E, F, G, H, J, K, L, N, c, O, P i
	var g i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	k = *I(p.Add(a, v(u(l2))+4))
	l = l1 + 2
	if u(k+l) <= u(o) {
		goto g
	}
	if u(k) < u(l) {
		goto h
	}
	q = k
i:
	s = Fn28751(m, l2, q+o+-1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
g:
	w = Fn9813(m, l2, 34)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
	h = l0 + l1
	f = l0
j:
	if f == h {
		goto k
	}
	d = f
l:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = y & 255
	if u(n) < 32 {
		b = d
		goto e
	}
	if n == 34 {
		b = d
		goto e
	}
	if n == 92 {
		b = d
		goto e
	}
	r = d + 1
	if r != h {
		d = r
		goto l
	}
k:
	b = h
e:
	z = Fn28764(m, l2, f, b-f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	if b == h {
		goto m
	}
	j = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	C = Fn9813(m, l2, 92)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		g = j
		goto c
	}
	switch e + -8 {
	case 0:
		c = 98
		goto b
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if e == 34 {
		goto f
	}
	if e == 92 {
		goto f
	}
p:
	E = Fn28764(m, l2, 1080764, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = j
		goto c
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>4))), 10838267, 1))))
	H = Fn9813(m, l2, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		g = j
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e&15)), 10838267, 1))))
	c = K
b:
	O = Fn9813(m, l2, base.I32_extend8_s(c))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = b + 1
		goto j
	}
	g = j
c:
	return g
d:
	return 1
h:
	q = l
	goto i
a:
	return 0
f:
	c = e
	goto b
m:
	L = Fn9813(m, l2, 34)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto c
r:
	c = 114
	goto b
q:
	c = 102
	goto b
o:
	c = 110
	goto b
n:
	c = 116
	goto b
}
func Fn30239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aT
	e = l2 + 56
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 40
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 56
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn30270(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 32
	K = -1
	L = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 64
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn30270(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30270(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = O
		*I(p.Add(a, v(u(l2))+32)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+20)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = r
	*B(p.Add(a, v(u(l2))+20)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn30271(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 32
	U = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn30268(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, u(l2)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+8))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn30268(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, u(l2)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+8))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = ah
	bb = *D(p.Add(a, v(u(l2))+80))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn30268(m, l1, 1)
	a = m.M
	aN = Fn30268(m, l1, w)
	a = m.M
	aO = Fn30268(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+88)) = X
	*I(p.Add(a, v(u(l2))+32)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, v(u(l2))+32)) = Z
	return
t:
	aP = Fn30268(m, l0, 0)
	a = m.M
	aQ = Fn30268(m, l0, t)
	a = m.M
	aR = Fn30268(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn31014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, l, n, O, o, q, r, P, s, Q, t, w, x, y, z i
	var R, S, T, d, e, A, f, g, h, B, C, D, E, U, F, G i
	var H, V, W, X, k, Y, c i
	var Z, aa, ab, ac, ad, K, ae, L, af, ag j
	_, _ = O, U
	N = m.G0
	b = N - 192
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	l = b + 184
	n = i(u(l3+-2) >> 1)
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = Z
	O = Fn31002(m, l, n)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != P {
		t = q
		goto d
	}
	s = r + -4
	*I(p.Add(a, u(l1))) = s
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = Q + 4032
d:
	*I(p.Add(a, v(u(l1))+4)) = t + -168
	w = *I(p.Add(a, v(u(l1))+4))
	x = 44
	y = o + x
	z = w + x
	R = Fn29683(m, y, z)
	a = m.M
	if R == 0 {
		goto e
	}
	d = 1
b:
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+4))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = aa
	*I(p.Add(a, v(u(b))+16)) = 10841320
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(b))+24)) = ab
	A = b + 40
	base.MemoryCopy(m, A, e+24, i(144))
	f = n
f:
	g = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, v(u(b))+188))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ac
	B = 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(h+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+B)), 0, 8))) = ad
	C = 24
	base.MemoryCopy(m, g+C, h+C, i(144))
	K = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(l1))) = K
	if f == 0 {
		goto g
	}
	D = b + 8
	E = i(u(f+-1) >> 1)
	ae = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ae
	U = Fn31002(m, D, E)
	a = m.M
	L = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+184)) = L
	F = base.I32_wrap_i64(j(v(L) >> 32))
	G = F + 44
	H = b + 60
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
		goto h
	}
	k = 1
c:
	if k != 0 {
		f = E
		goto f
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	c = Y
i:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ag
	base.MemoryCopy(m, c+24, A, i(144))
a:
	m.G0 = b + 192
	return
e:
	S = Fn29684(m, y, z)
	a = m.M
	if S == 0 {
		d = 0
		goto b
	}
	T = Fn31003(m, o, w)
	a = m.M
	d = T
	goto b
g:
	c = base.I32_wrap_i64(j(v(K) >> 32))
	goto i
h:
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		k = 0
		goto c
	}
	X = Fn31003(m, F, b+16)
	a = m.M
	k = X
	goto c
}
func Fn31734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 56
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31293(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31293(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31293(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31294(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn31170(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn31170(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = an
	bl = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn31170(m, l1, Y)
	a = m.M
	aX = Fn31170(m, l1, w)
	a = m.M
	aY = Fn31170(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+96)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+40)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, v(u(l2))+40)) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+96)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn31170(m, l0, 0)
	a = m.M
	a0 = Fn31170(m, l0, t)
	a = m.M
	a1 = Fn31170(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn32116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, K, L, N, o, c, O, P, l, Q, q, r, R, S, T, U i
	var s, t, V, W, X, Y, e, b, g, w, h, x, Z, y, f, z i
	var aa, ab i
	var n, A, C, E, ac d
	var ad, k, F, G j
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	n = *D(p.Add(a, v(u(l2))+48))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	o = l1 * 80
	c = N + o
	ad = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ad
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
	Z = m.G0
	y = 16
	f = Z - y
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = x
	Fn31844(m, f+12)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = x
	Fn31845(m, f+8)
	a = m.M
	m.G0 = f + y
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_gt(ac, d(0)) == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = aa + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = l1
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = *I(p.Add(a, v(u(l2))+4))
	Y = Fn31840(m, W, X)
	a = m.M
	e = Y
	goto a
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+4))
	s = T + U*44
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
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	e = V + t*24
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
func Fn32576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, K, L, N, o, c, O, P, l, Q, R, S, T, q, r, U i
	var s, t, V, W, X, Y, e, b, g, w, h, x, Z, y, f, z i
	var aa, ab i
	var n, A, C, E, ac d
	var ad, k, F, G j
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	n = *D(p.Add(a, v(u(l2))+48))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	o = l1 * 80
	c = N + o
	ad = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ad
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
	Z = m.G0
	y = 16
	f = Z - y
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = x
	Fn31844(m, f+12)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = x
	Fn31845(m, f+8)
	a = m.M
	m.G0 = f + y
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_gt(ac, d(0)) == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = aa + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = l1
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = *I(p.Add(a, v(u(l2))+4))
	Y = Fn31840(m, W, X)
	a = m.M
	e = Y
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
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, v(u(l2))+4))
	q = S + T*44
	r = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < r) {
		e = q + 4
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	e = U + r*24
	goto a
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	e = V + t*24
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
func Fn33046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, l, n, O, o, q, r, P, s, Q, t, w, x, y, z i
	var R, S, T, d, e, A, f, g, h, B, C, D, E, U, F, G i
	var H, V, W, X, k, Y, c i
	var Z, aa, ab, ac, ad, K, ae, L, af, ag j
	_, _ = O, U
	N = m.G0
	b = N - 192
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	l = b + 184
	n = i(u(l3+-2) >> 1)
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = Z
	O = Fn33034(m, l, n)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != P {
		t = q
		goto d
	}
	s = r + -4
	*I(p.Add(a, u(l1))) = s
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = Q + 4032
d:
	*I(p.Add(a, v(u(l1))+4)) = t + -168
	w = *I(p.Add(a, v(u(l1))+4))
	x = 44
	y = o + x
	z = w + x
	R = Fn29683(m, y, z)
	a = m.M
	if R == 0 {
		goto e
	}
	d = 1
b:
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+4))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = aa
	*I(p.Add(a, v(u(b))+16)) = 10841392
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(b))+24)) = ab
	A = b + 40
	base.MemoryCopy(m, A, e+24, i(144))
	f = n
f:
	g = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, v(u(b))+188))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ac
	B = 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(h+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+B)), 0, 8))) = ad
	C = 24
	base.MemoryCopy(m, g+C, h+C, i(144))
	K = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(l1))) = K
	if f == 0 {
		goto g
	}
	D = b + 8
	E = i(u(f+-1) >> 1)
	ae = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ae
	U = Fn33034(m, D, E)
	a = m.M
	L = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+184)) = L
	F = base.I32_wrap_i64(j(v(L) >> 32))
	G = F + 44
	H = b + 60
	V = Fn29683(m, G, H)
	a = m.M
	if V == 0 {
		goto h
	}
	k = 1
c:
	if k != 0 {
		f = E
		goto f
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	c = Y
i:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ag
	base.MemoryCopy(m, c+24, A, i(144))
a:
	m.G0 = b + 192
	return
e:
	S = Fn29684(m, y, z)
	a = m.M
	if S == 0 {
		d = 0
		goto b
	}
	T = Fn33035(m, o, w)
	a = m.M
	d = T
	goto b
g:
	c = base.I32_wrap_i64(j(v(K) >> 32))
	goto i
h:
	W = Fn29684(m, G, H)
	a = m.M
	if W == 0 {
		k = 0
		goto c
	}
	X = Fn33035(m, F, b+16)
	a = m.M
	k = X
	goto c
}
func Fn33660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 56
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33315(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33315(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33315(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33316(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn33199(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn33199(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = ah
	bb = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn33199(m, l1, 1)
	a = m.M
	aN = Fn33199(m, l1, w)
	a = m.M
	aO = Fn33199(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+96)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, v(u(l2))+40)) = Z
	return
t:
	aP = Fn33199(m, l0, 0)
	a = m.M
	aQ = Fn33199(m, l0, t)
	a = m.M
	aR = Fn33199(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn35049(m *base.Module, l0 int32) {
	a := m.M
	var q, d, r, s, b, e, t, c, w, x, g, f, k, y, h, z i
	var l, n, A, B, C, D, E, F, G, H, K, L, N, O, o, P i
	var Q i
	var R j
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	b = s
b:
	e = b + 44
	if e == r {
		goto c
	}
	Fn34749(m, b+8, b+52)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b + 28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4)))
	if w == x {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	k = g - f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(y-h) < u(k) {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	l = z - h
	if u(k) <= u(l) {
		goto f
	}
	n = f + l
	Fn35050(m, d+8, f, n, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn35051(m, c, n, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = e
	goto b
c:
	Fn30493(m, l0+4, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = d + 16
		return
	}
a:
	return
d:
	Fn35052(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 72
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = P
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = 0
	b = e
	goto b
e:
	Fn35052(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = base.I32_div_s(k, i(24))
	H = Fn31900(m, c, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30476(m, c, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn35051(m, c, f, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = e
	goto b
f:
	Fn35050(m, d+8, f, g, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn30489(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = e
	goto b
}
func Fn35054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, g, d, q, h, k, x, y, l, r, e, n, z, A, B i
	var C, D, E, F, G, c, H, s, t, o, f, J, K, L, N, O i
	var P, Q, R i
	var S, T, U j
	_, _ = O, Q
	w = m.G0
	b = w - 32
	m.G0 = b
	g = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	h = d - q
	k = base.I32_div_s(h, i(44))
	if u(l1) <= u(k) {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = base.I32_div_s(x-d, i(44))
	l = l1 - k
	if u(y) < u(l) {
		goto e
	}
	r = 44
	e = d
	n = l1*r - h
f:
	if n == 0 {
		goto g
	}
	Fn35055(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	e = e + 44
	n = n + -44
	goto f
b:
	m.G0 = b + 32
	return
e:
	C = Fn34830(m, g, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, v(u(l0))+4))
	G = base.I32_div_s(E-F, i(44))
	c = Fn34831(m, b+12, C, G, l0+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = 44
	o = l1*t - h
	f = s
i:
	if o == 0 {
		goto j
	}
	Fn35055(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	o = o + -44
	f = f + 44
	goto i
d:
	if u(k) <= u(l1) {
		goto b
	}
	Fn30493(m, g, q+l1*44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	*I(p.Add(a, v(u(l0))+8)) = d + l*r
	goto b
h:
	A = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
a:
	return
l:
	Q = Fn34833(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
c:
	N = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn34833(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
j:
	*I(p.Add(a, v(u(c))+8)) = s + l*t
	Fn34832(m, g, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto l
k:
	K = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
}
func Fn35067(m *base.Module, l0 int32) {
	a := m.M
	var q, d, r, s, b, e, t, c, w, x, g, f, k, y, h, z i
	var l, n, A, B, C, D, E, F, G, H, K, L, N, O, o, P i
	var Q i
	var R j
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	b = s
b:
	e = b + 44
	if e == r {
		goto c
	}
	Fn34759(m, b+8, b+52)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b + 28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4)))
	if w == x {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	k = g - f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(y-h) < u(k) {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	l = z - h
	if u(k) <= u(l) {
		goto f
	}
	n = f + l
	Fn35068(m, d+8, f, n, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn35069(m, c, n, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = e
	goto b
c:
	Fn30546(m, l0+4, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = d + 16
		return
	}
a:
	return
d:
	Fn35070(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 72
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = P
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = 0
	b = e
	goto b
e:
	Fn35070(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = base.I32_div_s(k, i(24))
	H = Fn33861(m, c, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn30529(m, c, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn35069(m, c, f, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = e
	goto b
f:
	Fn35068(m, d+8, f, g, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn30542(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = e
	goto b
}
func Fn35072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, g, d, q, h, k, x, y, l, r, e, n, z, A, B i
	var C, D, E, F, G, c, H, s, t, o, f, J, K, L, N, O i
	var P, Q, R i
	var S, T, U j
	_, _ = O, Q
	w = m.G0
	b = w - 32
	m.G0 = b
	g = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	h = d - q
	k = base.I32_div_s(h, i(44))
	if u(l1) <= u(k) {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = base.I32_div_s(x-d, i(44))
	l = l1 - k
	if u(y) < u(l) {
		goto e
	}
	r = 44
	e = d
	n = l1*r - h
f:
	if n == 0 {
		goto g
	}
	Fn35073(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	e = e + 44
	n = n + -44
	goto f
b:
	m.G0 = b + 32
	return
e:
	C = Fn34840(m, g, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, v(u(l0))+4))
	G = base.I32_div_s(E-F, i(44))
	c = Fn34841(m, b+12, C, G, l0+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = 44
	o = l1*t - h
	f = s
i:
	if o == 0 {
		goto j
	}
	Fn35073(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	o = o + -44
	f = f + 44
	goto i
d:
	if u(k) <= u(l1) {
		goto b
	}
	Fn30546(m, g, q+l1*44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	*I(p.Add(a, v(u(l0))+8)) = d + l*r
	goto b
h:
	A = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
a:
	return
l:
	Q = Fn34843(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
c:
	N = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn34843(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
j:
	*I(p.Add(a, v(u(c))+8)) = s + l*t
	Fn34842(m, g, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto l
k:
	K = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
}
func Fn35174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, g, h, r, k, c, l, s, n, e, o, t, w, x i
	var f, y, z j
	var A, B, C, E, F, G, H, K, L, N, O, P, Q, R, S, T d
	q = m.G0
	b = q - 144
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = f
	*J(p.Add(a, v(u(b))+56)) = f
	g = 10841392
	*I(p.Add(a, v(u(b))+48)) = g
	*J(p.Add(a, v(u(b))+40)) = f
	*J(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+24)) = g
	h = b + 48
	r = m.G0
	k = 16
	c = r - k
	m.G0 = c
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(c))) = B
	Fn29842(m, c+8, c)
	a = m.M
	C = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = C
	E = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = E
	m.G0 = c + k
	l = b + 24
	s = m.G0
	n = 16
	e = s - n
	m.G0 = e
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, u(e))) = G
	Fn29842(m, e+8, e)
	a = m.M
	H = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = H
	K = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = K
	m.G0 = e + n
	o = 8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = z
	L = *D(p.Add(a, v(u(b))+40))
	N = *D(p.Add(a, v(u(b))+32))
	O = *D(p.Add(a, v(u(b))+64))
	P = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = P
	*D(p.Add(a, v(u(b))+88)) = O
	*D(p.Add(a, v(u(b))+80)) = N
	*D(p.Add(a, v(u(b))+72)) = L
	Fn29879(m, b+96, b+88, b+80, b+72, b+o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *D(p.Add(a, v(u(b))+96))
	R = *D(p.Add(a, v(u(b))+88))
	S = *D(p.Add(a, v(u(b))+80))
	T = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = T
	*D(p.Add(a, v(u(b))+120)) = S
	*D(p.Add(a, v(u(b))+112)) = R
	*D(p.Add(a, v(u(b))+104)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = b + 104
	*I(p.Add(a, v(u(b))+136)) = l3
	Fn35176(m, b+140, b+136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+140)) = b + 104
	*I(p.Add(a, v(u(b))+136)) = l3
	Fn35177(m, b+140, b+136)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
}
func Fn35546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a3
	e = l2 + 56
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 40
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 56
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn35579(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 32
	L = -1
	N = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 64
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn35579(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35579(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = P
		*I(p.Add(a, v(u(l2))+32)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+20)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = r
	*B(p.Add(a, v(u(l2))+20)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn35580(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 32
	V = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn35445(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, u(l2)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+8))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn35445(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, u(l2)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+8))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = an
	bl = *D(p.Add(a, v(u(l2))+80))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn35445(m, l1, Y)
	a = m.M
	aX = Fn35445(m, l1, w)
	a = m.M
	aY = Fn35445(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+88)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+32)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, v(u(l2))+32)) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+88)) = ab
	*I(p.Add(a, v(u(l2))+32)) = ab
	goto A
u:
	aZ = Fn35445(m, l0, 0)
	a = m.M
	a0 = Fn35445(m, l0, t)
	a = m.M
	a1 = Fn35445(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn38644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var x, y, c, z, A, C, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, U, g, V, W, X, Y, Z, aa, ab, ac, h, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var j, aK, k, l, aL, e, aM, aN, n, o, aO, aP, aQ, aR, q, aS i
	var r, s, aT, f, aU, aV, t, aW, w, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7 i
	var a8, a9, ba, bb d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	c = x + y*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	switch z {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	aA = *I(p.Add(a, v(u(l2))+88))
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if aC != 70 {
		goto i
	}
	aD = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aD)
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 44, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 2 {
		o = 1
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = aK + -24
	l = 0
	aL = m.G0
	e = aL - 16
	m.G0 = e
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a8
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(e))) = a9
	aM = Fn29370(m, e+8, e)
	a = m.M
	if aM == l {
		n = l
		goto l
	}
	aN = Fn29440(m, j, k)
	a = m.M
	n = aN
l:
	m.G0 = e + 16
	o = n ^ 1
k:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 2 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	r = aS + -24
	s = 0
	aT = m.G0
	f = aT - 16
	m.G0 = f
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ba
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, u(f))) = bb
	aU = Fn29370(m, f+8, f)
	a = m.M
	if aU == s {
		t = s
		goto m
	}
	aV = Fn29440(m, q, r)
	a = m.M
	t = aV
m:
	m.G0 = f + 16
	if o&t != 1 {
		goto a
	}
	aW = *I(p.Add(a, v(u(l1))+12))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 6, 1))))
	if w == 70 {
		goto n
	}
	if w != 48 {
		goto o
	}
n:
	aX = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aX)
p:
	if l7 == 0 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	a1 = Fn29384(m, l5, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 == 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 7, 1))))
	if a4 != 70 {
		goto q
	}
	a5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a5)
r:
	goto c
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 2 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 6, 1))))
	if h == 70 {
		goto s
	}
	if h != 48 {
		goto t
	}
s:
	ad = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ad)
u:
	ag = Fn29383(m, l5, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		goto v
	}
	ai = *I(p.Add(a, v(u(l1))+12))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 1, 1))))
	if aj != 70 {
		goto w
	}
	ak = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ak)
d:
	if l7 == 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	at = Fn29384(m, l5, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l1))+12))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 7, 1))))
	if aw != 70 {
		goto x
	}
	ax = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ax)
y:
	return
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 2 {
		goto a
	}
	G = Fn29383(m, l5, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto z
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1, 1))))
	if K != 70 {
		goto A
	}
	L = 1
	*B(p.Add(a, v(u(l1))+9)) = b(L)
e:
	U = *I(p.Add(a, v(u(l1))+12))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 6, 1))))
	if g == 70 {
		goto B
	}
	if g != 48 {
		goto C
	}
B:
	V = 1
	*B(p.Add(a, v(u(l1))+9)) = b(V)
D:
	goto c
b:
	return
z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 70 {
		goto E
	}
	R = 1
	*B(p.Add(a, v(u(l1))+9)) = b(R)
F:
	goto e
A:
	N = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((N+-58)&255) {
		goto G
	}
	O = 48
	*B(p.Add(a, v(u(l1))+1)) = b(O)
G:
	goto e
E:
	S = i(*B(p.Add(a, u(l1))))
	if 245 < u((S+-58)&255) {
		goto H
	}
	T = 48
	*B(p.Add(a, u(l1))) = b(T)
H:
	goto F
C:
	W = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((W+-58)&255) {
		goto I
	}
	X = 49
	*B(p.Add(a, v(u(l1))+6)) = b(X)
I:
	goto D
t:
	ae = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((ae+-58)&255) {
		goto J
	}
	af = 49
	*B(p.Add(a, v(u(l1))+6)) = b(af)
J:
	goto u
v:
	an = *I(p.Add(a, v(u(l1))+12))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if ao != 70 {
		goto K
	}
	ap = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ap)
L:
	goto d
w:
	al = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((al+-58)&255) {
		goto M
	}
	am = 48
	*B(p.Add(a, v(u(l1))+1)) = b(am)
M:
	goto d
K:
	aq = i(*B(p.Add(a, u(l1))))
	if 245 < u((aq+-58)&255) {
		goto N
	}
	ar = 48
	*B(p.Add(a, u(l1))) = b(ar)
N:
	goto L
x:
	ay = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((ay+-58)&255) {
		goto O
	}
	az = 48
	*B(p.Add(a, v(u(l1))+7)) = b(az)
O:
	goto y
i:
	aE = i(*B(p.Add(a, u(l1))))
	if 245 < u((aE+-58)&255) {
		goto P
	}
	aF = 48
	*B(p.Add(a, u(l1))) = b(aF)
P:
	goto j
o:
	aY = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aY+-58)&255) {
		goto Q
	}
	aZ = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aZ)
Q:
	goto p
q:
	a6 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a6+-58)&255) {
		goto R
	}
	a7 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a7)
R:
	goto r
}
func Fn38843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, g, h, j, ag, ah, k, l, n, ai, aj, o, q, ak, r i
	var s, al, t, am, d, w, x, y, an, ao, z, A, B, ap, aq, C i
	var D, ar, E, F, as, G, at, c, H, J, K, au, av, L, N, O i
	var aw, ax, P, Q, ay, R, S, az, T, aA, e, U, V, W, aB, aC i
	var X, Y, Z, aD, aE, aa, ab, aF, ac, ad, aG, ae, aH, f i
	af = m.G0
	b = af - 160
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
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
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
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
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
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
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
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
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
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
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
func Fn38887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, r, c, s, t, w, x, y, z, A, C, D, E, F, G, H i
	var J, K, L, N, O, f, P, Q, R, S, T, U, V, W, g, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, h, d, j, aH, k, aI, aJ, aK, aL, aM, aN, aO, l i
	var e, n, aP, aQ, o, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	c = q + r*20
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	switch s {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	au = *I(p.Add(a, v(u(l2))+88))
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aw != 70 {
		goto i
	}
	ax = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ax)
j:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 44, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 2 {
		k = 1
		goto k
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aG = m.G0
	h = 32
	d = aG - h
	m.G0 = d
	j = d + 16
	Fn29839(m, aE, j)
	a = m.M
	Fn29839(m, aF+-24, d)
	a = m.M
	aH = Fn29840(m, j, d)
	a = m.M
	m.G0 = d + h
	k = aH ^ 1
k:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 44, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 2 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	aO = m.G0
	l = 32
	e = aO - l
	m.G0 = e
	n = e + 16
	Fn29839(m, aM, n)
	a = m.M
	Fn29839(m, aN+-24, e)
	a = m.M
	aP = Fn29840(m, n, e)
	a = m.M
	m.G0 = e + l
	if k&aP != 1 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(l1))+12))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 6, 1))))
	if o == 70 {
		goto l
	}
	if o != 48 {
		goto m
	}
l:
	aR = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aR)
n:
	if l7 == 0 {
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aV = Fn29337(m, l5, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto c
	}
	aX = *I(p.Add(a, v(u(l1))+12))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 7, 1))))
	if aY != 70 {
		goto o
	}
	aZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aZ)
p:
	goto c
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 2 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 6, 1))))
	if g == 70 {
		goto q
	}
	if g != 48 {
		goto r
	}
q:
	X = 1
	*B(p.Add(a, v(u(l1))+9)) = b(X)
s:
	aa = Fn29336(m, l5, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		goto t
	}
	ac = *I(p.Add(a, v(u(l1))+12))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	if ad != 70 {
		goto u
	}
	ae = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ae)
d:
	if l7 == 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	an = Fn29337(m, l5, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l1))+12))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 7, 1))))
	if aq != 70 {
		goto v
	}
	ar = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ar)
w:
	return
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 2 {
		goto a
	}
	z = Fn29336(m, l5, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto x
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	if D != 70 {
		goto y
	}
	E = 1
	*B(p.Add(a, v(u(l1))+9)) = b(E)
e:
	O = *I(p.Add(a, v(u(l1))+12))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 6, 1))))
	if f == 70 {
		goto z
	}
	if f != 48 {
		goto A
	}
z:
	P = 1
	*B(p.Add(a, v(u(l1))+9)) = b(P)
B:
	goto c
b:
	return
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if J != 70 {
		goto C
	}
	K = 1
	*B(p.Add(a, v(u(l1))+9)) = b(K)
D:
	goto e
y:
	F = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((F+-58)&255) {
		goto E
	}
	G = 48
	*B(p.Add(a, v(u(l1))+1)) = b(G)
E:
	goto e
C:
	L = i(*B(p.Add(a, u(l1))))
	if 245 < u((L+-58)&255) {
		goto F
	}
	N = 48
	*B(p.Add(a, u(l1))) = b(N)
F:
	goto D
A:
	Q = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((Q+-58)&255) {
		goto G
	}
	R = 49
	*B(p.Add(a, v(u(l1))+6)) = b(R)
G:
	goto B
r:
	Y = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((Y+-58)&255) {
		goto H
	}
	Z = 49
	*B(p.Add(a, v(u(l1))+6)) = b(Z)
H:
	goto s
t:
	ah = *I(p.Add(a, v(u(l1))+12))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if ai != 70 {
		goto I
	}
	aj = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aj)
J:
	goto d
u:
	af = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((af+-58)&255) {
		goto K
	}
	ag = 48
	*B(p.Add(a, v(u(l1))+1)) = b(ag)
K:
	goto d
I:
	ak = i(*B(p.Add(a, u(l1))))
	if 245 < u((ak+-58)&255) {
		goto L
	}
	al = 48
	*B(p.Add(a, u(l1))) = b(al)
L:
	goto J
v:
	as = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((as+-58)&255) {
		goto M
	}
	at = 48
	*B(p.Add(a, v(u(l1))+7)) = b(at)
M:
	goto w
i:
	ay = i(*B(p.Add(a, u(l1))))
	if 245 < u((ay+-58)&255) {
		goto N
	}
	az = 48
	*B(p.Add(a, u(l1))) = b(az)
N:
	goto j
m:
	aS = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aS+-58)&255) {
		goto O
	}
	aT = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aT)
O:
	goto n
o:
	a0 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a0+-58)&255) {
		goto P
	}
	a1 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a1)
P:
	goto p
}
func Fn39093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, g, h, j, ag, ah, k, l, n, ai, aj, o, q, ak, r i
	var s, al, t, am, d, w, x, y, an, ao, z, A, B, ap, aq, C i
	var D, ar, E, F, as, G, at, c, H, J, K, au, av, L, N, O i
	var aw, ax, P, Q, ay, R, S, az, T, aA, e, U, V, W, aB, aC i
	var X, Y, Z, aD, aE, aa, ab, aF, ac, ad, aG, ae, aH, f i
	af = m.G0
	b = af - 160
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
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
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
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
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
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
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
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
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
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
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
func Fn39969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, B, C, D, E, r, d, F, h, av, G, aw, ax, H, K i
	var L, ay, N, az, aA, O, aB, aC, aD, aE, l, P, Q, f, R, aF i
	var S, aG, aH, T, U, V, aI, W, aJ, aK, X, aL, aM, aN, aO, s i
	var Y, aP, n, t, c, w, x, y, Z, aQ, aa, ab, ac, z, e, ad i
	var k, aR, ae, aS, aT, af, ag, ah, aU, ai, aV, aW, aj, aX, aY, aZ i
	var a0, o, ak, al, g, am, q, a1, an, a2, a3, ao, ap, aq, a4, ar i
	var a5, a6, as, a7, a8, a9, ba, A, at, bb i
	var bc, bd, be, bf, bg, bh j
	au = m.G0
	b = au - 32
	m.G0 = b
	B = base.I32_div_s(l2-l0, i(20))
	if l1 < 2 {
		goto a
	}
	C = i(u(l1+-2) >> 1)
	if C < B {
		goto a
	}
	D = 1
	E = B << (uint(D) % 32)
	r = E | D
	d = l0 + r*20
	F = E + 2
	if l1 <= F {
		f = d
		R = r
		goto f
	}
	h = d + 20
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	G = 4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ax = Fn29684(m, av+G, aw+G)
	a = m.M
	H = *I(p.Add(a, v(u(h))+16))
	K = *I(p.Add(a, v(u(d))+16))
	if ax != 0 {
		goto g
	}
	L = 4
	ay = Fn29683(m, K+L, H+L)
	a = m.M
	l = ay
b:
	if l != 0 {
		goto h
	}
	P = d
i:
	if l != 0 {
		goto j
	}
	Q = r
k:
	f = P
	R = Q
f:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	S = 4
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aH = Fn29684(m, aF+S, aG+S)
	a = m.M
	T = *I(p.Add(a, v(u(l2))+16))
	U = *I(p.Add(a, v(u(f))+16))
	if aH != 0 {
		goto l
	}
	V = 4
	aI = Fn29683(m, U+V, T+V)
	a = m.M
	s = aI
c:
	if s != 0 {
		goto a
	}
	Y = 16
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2+Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aP
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+Y)), 0, 8))) = bc
	bd = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bd
	t = l2
	w = f
	y = R
	n = t
	c = w
	x = y
m:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = be
	Z = 16
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+Z)), 0, 4))) = aQ
	aa = 8
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+aa)), 0, 8))) = bf
	if C < x {
		goto n
	}
	ab = 1
	ac = x << (uint(ab) % 32)
	z = ac | ab
	e = l0 + z*20
	ad = ac + 2
	if l1 <= ad {
		g = e
		am = z
		goto o
	}
	k = e + 20
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ae = 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	aT = Fn29684(m, aR+ae, aS+ae)
	a = m.M
	af = *I(p.Add(a, v(u(k))+16))
	ag = *I(p.Add(a, v(u(e))+16))
	if aT != 0 {
		goto p
	}
	ah = 4
	aU = Fn29683(m, ag+ah, af+ah)
	a = m.M
	o = aU
d:
	if o != 0 {
		goto q
	}
	ak = e
r:
	if o != 0 {
		goto s
	}
	al = z
t:
	g = ak
	am = al
o:
	q = b + 8
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	an = 4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	a3 = Fn29684(m, a1+an, a2+an)
	a = m.M
	ao = *I(p.Add(a, v(u(q))+16))
	ap = *I(p.Add(a, v(u(g))+16))
	if a3 != 0 {
		goto u
	}
	aq = 4
	a4 = Fn29683(m, ap+aq, ao+aq)
	a = m.M
	A = a4
e:
	if A == 0 {
		t = c
		w = g
		y = am
		n = t
		c = w
		x = y
		goto m
	}
n:
	bg = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bg
	at = 16
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 4))) = bb
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(b+at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bh
a:
	m.G0 = b + 32
	return
g:
	N = 24
	az = Fn29687(m, K+N, H+N)
	a = m.M
	if az == 0 {
		aA = *I(p.Add(a, v(u(d))+16))
		O = 24
		aB = *I(p.Add(a, v(u(h))+16))
		aC = Fn29606(m, aA+O, aB+O)
		a = m.M
		l = aC
		goto b
	}
	aD = *I(p.Add(a, u(d)))
	aE = *I(p.Add(a, u(h)))
	l = base.B2i32(u(aD) < u(aE))
	goto b
h:
	P = h
	goto i
j:
	Q = F
	goto k
l:
	W = 24
	aJ = Fn29687(m, U+W, T+W)
	a = m.M
	if aJ == 0 {
		aK = *I(p.Add(a, v(u(f))+16))
		X = 24
		aL = *I(p.Add(a, v(u(l2))+16))
		aM = Fn29606(m, aK+X, aL+X)
		a = m.M
		s = aM
		goto c
	}
	aN = *I(p.Add(a, u(f)))
	aO = *I(p.Add(a, u(l2)))
	s = base.B2i32(u(aN) < u(aO))
	goto c
p:
	ai = 24
	aV = Fn29687(m, ag+ai, af+ai)
	a = m.M
	if aV == 0 {
		aW = *I(p.Add(a, v(u(e))+16))
		aj = 24
		aX = *I(p.Add(a, v(u(k))+16))
		aY = Fn29606(m, aW+aj, aX+aj)
		a = m.M
		o = aY
		goto d
	}
	aZ = *I(p.Add(a, u(e)))
	a0 = *I(p.Add(a, u(k)))
	o = base.B2i32(u(aZ) < u(a0))
	goto d
q:
	ak = k
	goto r
s:
	al = ad
	goto t
u:
	ar = 24
	a5 = Fn29687(m, ap+ar, ao+ar)
	a = m.M
	if a5 == 0 {
		a6 = *I(p.Add(a, v(u(g))+16))
		as = 24
		a7 = *I(p.Add(a, v(u(q))+16))
		a8 = Fn29606(m, a6+as, a7+as)
		a = m.M
		A = a8
		goto e
	}
	a9 = *I(p.Add(a, u(g)))
	ba = *I(p.Add(a, u(q)))
	A = base.B2i32(u(a9) < u(ba))
	goto e
}
func Fn40224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, B, C, D, E, r, d, F, h, av, G, aw, ax, H, K i
	var L, ay, N, az, aA, O, aB, aC, aD, aE, l, P, Q, f, R, aF i
	var S, aG, aH, T, U, V, aI, W, aJ, aK, X, aL, aM, aN, aO, s i
	var Y, aP, n, t, c, w, x, y, Z, aQ, aa, ab, ac, z, e, ad i
	var k, aR, ae, aS, aT, af, ag, ah, aU, ai, aV, aW, aj, aX, aY, aZ i
	var a0, o, ak, al, g, am, q, a1, an, a2, a3, ao, ap, aq, a4, ar i
	var a5, a6, as, a7, a8, a9, ba, A, at, bb i
	var bc, bd, be, bf, bg, bh j
	au = m.G0
	b = au - 32
	m.G0 = b
	B = base.I32_div_s(l2-l0, i(20))
	if l1 < 2 {
		goto a
	}
	C = i(u(l1+-2) >> 1)
	if C < B {
		goto a
	}
	D = 1
	E = B << (uint(D) % 32)
	r = E | D
	d = l0 + r*20
	F = E + 2
	if l1 <= F {
		f = d
		R = r
		goto f
	}
	h = d + 20
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	G = 4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ax = Fn29684(m, av+G, aw+G)
	a = m.M
	H = *I(p.Add(a, v(u(h))+16))
	K = *I(p.Add(a, v(u(d))+16))
	if ax != 0 {
		goto g
	}
	L = 4
	ay = Fn29683(m, K+L, H+L)
	a = m.M
	l = ay
b:
	if l != 0 {
		goto h
	}
	P = d
i:
	if l != 0 {
		goto j
	}
	Q = r
k:
	f = P
	R = Q
f:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	S = 4
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aH = Fn29684(m, aF+S, aG+S)
	a = m.M
	T = *I(p.Add(a, v(u(l2))+16))
	U = *I(p.Add(a, v(u(f))+16))
	if aH != 0 {
		goto l
	}
	V = 4
	aI = Fn29683(m, U+V, T+V)
	a = m.M
	s = aI
c:
	if s != 0 {
		goto a
	}
	Y = 16
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2+Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aP
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+Y)), 0, 8))) = bc
	bd = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bd
	t = l2
	w = f
	y = R
	n = t
	c = w
	x = y
m:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = be
	Z = 16
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+Z)), 0, 4))) = aQ
	aa = 8
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+aa)), 0, 8))) = bf
	if C < x {
		goto n
	}
	ab = 1
	ac = x << (uint(ab) % 32)
	z = ac | ab
	e = l0 + z*20
	ad = ac + 2
	if l1 <= ad {
		g = e
		am = z
		goto o
	}
	k = e + 20
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ae = 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	aT = Fn29684(m, aR+ae, aS+ae)
	a = m.M
	af = *I(p.Add(a, v(u(k))+16))
	ag = *I(p.Add(a, v(u(e))+16))
	if aT != 0 {
		goto p
	}
	ah = 4
	aU = Fn29683(m, ag+ah, af+ah)
	a = m.M
	o = aU
d:
	if o != 0 {
		goto q
	}
	ak = e
r:
	if o != 0 {
		goto s
	}
	al = z
t:
	g = ak
	am = al
o:
	q = b + 8
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	an = 4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	a3 = Fn29684(m, a1+an, a2+an)
	a = m.M
	ao = *I(p.Add(a, v(u(q))+16))
	ap = *I(p.Add(a, v(u(g))+16))
	if a3 != 0 {
		goto u
	}
	aq = 4
	a4 = Fn29683(m, ap+aq, ao+aq)
	a = m.M
	A = a4
e:
	if A == 0 {
		t = c
		w = g
		y = am
		n = t
		c = w
		x = y
		goto m
	}
n:
	bg = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bg
	at = 16
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 4))) = bb
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(b+at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bh
a:
	m.G0 = b + 32
	return
g:
	N = 24
	az = Fn29687(m, K+N, H+N)
	a = m.M
	if az == 0 {
		aA = *I(p.Add(a, v(u(d))+16))
		O = 24
		aB = *I(p.Add(a, v(u(h))+16))
		aC = Fn29606(m, aA+O, aB+O)
		a = m.M
		l = aC
		goto b
	}
	aD = *I(p.Add(a, u(d)))
	aE = *I(p.Add(a, u(h)))
	l = base.B2i32(u(aD) < u(aE))
	goto b
h:
	P = h
	goto i
j:
	Q = F
	goto k
l:
	W = 24
	aJ = Fn29687(m, U+W, T+W)
	a = m.M
	if aJ == 0 {
		aK = *I(p.Add(a, v(u(f))+16))
		X = 24
		aL = *I(p.Add(a, v(u(l2))+16))
		aM = Fn29606(m, aK+X, aL+X)
		a = m.M
		s = aM
		goto c
	}
	aN = *I(p.Add(a, u(f)))
	aO = *I(p.Add(a, u(l2)))
	s = base.B2i32(u(aN) < u(aO))
	goto c
p:
	ai = 24
	aV = Fn29687(m, ag+ai, af+ai)
	a = m.M
	if aV == 0 {
		aW = *I(p.Add(a, v(u(e))+16))
		aj = 24
		aX = *I(p.Add(a, v(u(k))+16))
		aY = Fn29606(m, aW+aj, aX+aj)
		a = m.M
		o = aY
		goto d
	}
	aZ = *I(p.Add(a, u(e)))
	a0 = *I(p.Add(a, u(k)))
	o = base.B2i32(u(aZ) < u(a0))
	goto d
q:
	ak = k
	goto r
s:
	al = ad
	goto t
u:
	ar = 24
	a5 = Fn29687(m, ap+ar, ao+ar)
	a = m.M
	if a5 == 0 {
		a6 = *I(p.Add(a, v(u(g))+16))
		as = 24
		a7 = *I(p.Add(a, v(u(q))+16))
		a8 = Fn29606(m, a6+as, a7+as)
		a = m.M
		A = a8
		goto e
	}
	a9 = *I(p.Add(a, u(g)))
	ba = *I(p.Add(a, u(q)))
	A = base.B2i32(u(a9) < u(ba))
	goto e
}
func Fn41892(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, c, F, G, H, K, L, N, O, P, Q, r, R, s, t i
	var T, w, U, V, e, d, f, g, x, W, k, l, X, n, y, Y i
	var z, Z, A, aa, B, C, h, ab, ac, ad, ae, af, ag, o, ah, ai i
	var aj, D, q, ak, al, am i
	var an, ao, ap j
	_, _ = ae, af
	E = m.G0
	b = E - 48
	m.G0 = b
	c = Fn9646(m, b+20, 298300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn41878(m, b+36, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto d
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
d:
	r = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if s < r {
		goto e
	}
	t = s
f:
	if t == 0 {
		D = r
		goto g
	}
	Fn41911(m, b+20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+20))
	Fn41911(m, b+20)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(b))+24))
	e = 0
	d = w
	f = -1
h:
	if f != -1 {
		goto i
	}
	if e < V {
		goto j
	}
i:
	if f == -1 {
		goto k
	}
	D = w + f*96
g:
	q = b + 36
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, u(q)))
	am = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
l:
	m.G0 = b + 48
	return D
c:
	H = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
b:
	return 0
e:
	t = R
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ag = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 36
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ah {
		goto o
	}
	ai = *I(p.Add(a, u(o)))
	aj = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto b
k:
	h = Fn41819(m, b+20, -9)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+12)) = 356482285664
	*I(p.Add(a, v(u(b))+8)) = 560251
	*I(p.Add(a, v(u(b))+4)) = 242591
	Fn41820(m, h, b+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto p
	}
	goto n
j:
	g = b + 36
	x = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if k < x {
		goto q
	}
	l = k
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if n < 0 {
		goto s
	}
	y = n
t:
	if l != y {
		B = x
		goto u
	}
	Y = *I(p.Add(a, u(d)))
	if k < 0 {
		goto v
	}
	z = d
w:
	Z = *I(p.Add(a, u(g)))
	if n < 0 {
		goto x
	}
	A = g
y:
	aa = Fn9463(m, z, A, l)
	a = m.M
	B = base.B2i32(aa == 0)
u:
	if B != 0 {
		goto z
	}
	C = -1
A:
	e = e + 1
	d = d + 96
	f = C
	goto h
q:
	l = W
	goto r
s:
	y = X
	goto t
v:
	z = Y
	goto w
x:
	A = Z
	goto y
z:
	C = e
	goto A
p:
	ad = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10891920
	ae = Fn8971(m, h+8)
	a = m.M
	af = Fn8959(m, h)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
}
func Fn42043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, w, x, y, z, A, C, E, F, G, f, l, H, I, K i
	var L, c, N, g, h, O, P, Q, R, b, S, k, T, e, q, U d
	var r, V, n, o, W, s d
	t = base.AtomicLoad32_8u(m, i(0), i(18372592))
	if t&1 != 0 {
		goto c
	}
	w = Fn8947(m, 18372592)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372584, 8))) = 4609753056924675352
	Fn8949(m, 18372592)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	z = base.AtomicLoad32_8u(m, i(0), i(18372608))
	if z&1 != 0 {
		goto d
	}
	A = Fn8947(m, 18372608)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372600, 8))) = 4612738512137897438
	Fn8949(m, 18372608)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if F != 1 {
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, 0, 18372584, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	G = m.G0
	f = G - 16
	m.G0 = f
	l = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(l) {
		goto g
	}
	if u(l) < 1045430272 {
		b = c
		goto a
	}
	N = Fn11985(m, c, d(0), 0)
	a = m.M
	b = N
a:
	m.G0 = f + 16
	k = base.F64_mul(L, b)
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = base.F64_abs(T)
	if base.F64_ge(e, d(1e-10)) == 0 {
		s = d(0)
		goto i
	}
	I = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if I != 1 {
		goto e
	}
	K = 0
	q = *D(p.Add(a, base.MemoryEA(m, 0, 18372584, 8)))
	if base.F64_ge(e, q) == K {
		goto e
	}
	U = *D(p.Add(a, base.MemoryEA(m, 0, 18372600, 8)))
	r = *D(p.Add(a, u(l2)))
	o = base.F64_sub(base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_sub(U, base.F64_mul(r, r)), d(1e-10)))), q)
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = o
	W = *D(p.Add(a, u(l1)))
	if base.F64_lt(W, d(0)) == 0 {
		goto k
	}
	s = base.F64_neg(o)
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = s
k:
	return
b:
	return
f:
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = S
	goto h
g:
	if !(u(l) < 2146435072) {
		b = base.F64_sub(c, c)
		goto a
	}
	H = Fn11984(m, c, f)
	a = m.M
	g = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	h = *D(p.Add(a, u(f)))
	switch H & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	O = Fn11985(m, h, g, 1)
	a = m.M
	b = O
	goto a
n:
	R = Fn11982(m, h, g)
	a = m.M
	b = base.F64_neg(R)
	goto a
m:
	Q = Fn11985(m, h, g, 1)
	a = m.M
	b = base.F64_neg(Q)
	goto a
l:
	P = Fn11982(m, h, g)
	a = m.M
	b = P
	goto a
e:
	V = *D(p.Add(a, base.MemoryEA(m, 0, 18372600, 8)))
	n = base.F64_mul(base.F64_add(e, base.F64_div(V, e)), d(0.5))
	o = base.F64_add(base.F64_sub(e, n), base.F64_sqrt(base.F64_sub(base.F64_mul(n, n), base.F64_mul(k, k))))
	goto j
}
func Fn42502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, K, L, f, N, O, P, Q, R, T, U, V, W i
	var X, Y, q, Z, aa, ab, ac, ad, ae, l, z, af, ag, n, A, ah i
	var ai, o, B, aj i
	var ak, al j
	var c, g, am, C, an, r, s, ao, ap, aq, ar, e, as, t, w, at d
	var au, av, aw, h, ax, x, y, ay, az, aA, aB, k, E d
	_, _ = ac, ad
	F = m.G0
	b = F - 48
	m.G0 = b
	G = base.AtomicLoad32_8u(m, i(0), i(18375072))
	if G&1 != 0 {
		goto e
	}
	H = Fn8947(m, 18375072)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375064, 8))) = 4609753056924675352
	Fn8949(m, 18375072)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	f = Fn9646(m, b+24, 114676)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn41899(m, l0, f, b+40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto h
	}
	W = *I(p.Add(a, u(f)))
	X = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
h:
	if O == 0 {
		goto f
	}
	c = *D(p.Add(a, v(u(b))+40))
	g = base.F64_abs(c)
	Y = 0
	am = *D(p.Add(a, base.MemoryEA(m, 0, 18375064, 8)))
	if base.F64_ge(g, am) == Y {
		goto i
	}
	q = Fn41819(m, b+24, -24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+16)) = 420906795154
	*I(p.Add(a, v(u(b))+12)) = 569269
	*I(p.Add(a, v(u(b))+8)) = 246601
	Fn41820(m, q, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Q = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < R {
		goto k
	}
	T = *I(p.Add(a, u(f)))
	U = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
f:
	m.G0 = b + 48
	return
i:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_eq(C, d(0)) != 0 {
		goto l
	}
	ae = m.G0
	l = ae - 16
	m.G0 = l
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto m
	}
	if u(z) < 1045430272 {
		e = g
		goto b
	}
	an = Fn11985(m, g, d(0), 0)
	a = m.M
	e = an
b:
	m.G0 = l + 16
	ag = m.G0
	n = ag - 16
	m.G0 = n
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto n
	}
	if u(A) < 1044816030 {
		h = d(1)
		goto c
	}
	as = Fn11982(m, c, d(0))
	a = m.M
	h = as
c:
	m.G0 = n + 16
	E = base.F64_div(h, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(e, base.F64_mul(C, e)))))
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8))) = E
	goto f
j:
	ab = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10891920
	ac = Fn8971(m, q+8)
	a = m.M
	ad = Fn8959(m, q)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
l:
	ai = m.G0
	o = ai - 16
	m.G0 = o
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto p
	}
	if u(B) < 1044816030 {
		k = d(1)
		goto d
	}
	ax = Fn11982(m, c, d(0))
	a = m.M
	k = ax
d:
	m.G0 = o + 16
	E = k
	goto o
m:
	if !(u(z) < 2146435072) {
		e = base.F64_sub(g, g)
		goto b
	}
	af = Fn11984(m, g, l)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	s = *D(p.Add(a, u(l)))
	switch af & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ao = Fn11985(m, s, r, 1)
	a = m.M
	e = ao
	goto b
s:
	ar = Fn11982(m, s, r)
	a = m.M
	e = base.F64_neg(ar)
	goto b
r:
	aq = Fn11985(m, s, r, 1)
	a = m.M
	e = base.F64_neg(aq)
	goto b
q:
	ap = Fn11982(m, s, r)
	a = m.M
	e = ap
	goto b
n:
	if !(u(A) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	ah = Fn11984(m, c, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch ah & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	at = Fn11982(m, w, t)
	a = m.M
	h = at
	goto c
v:
	aw = Fn11985(m, w, t, 1)
	a = m.M
	h = aw
	goto c
u:
	av = Fn11982(m, w, t)
	a = m.M
	h = base.F64_neg(av)
	goto c
t:
	au = Fn11985(m, w, t, 1)
	a = m.M
	h = base.F64_neg(au)
	goto c
p:
	if !(u(B) < 2146435072) {
		k = base.F64_sub(c, c)
		goto d
	}
	aj = Fn11984(m, c, o)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	y = *D(p.Add(a, u(o)))
	switch aj & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	ay = Fn11982(m, y, x)
	a = m.M
	k = ay
	goto d
y:
	aB = Fn11985(m, y, x, 1)
	a = m.M
	k = aB
	goto d
x:
	aA = Fn11982(m, y, x)
	a = m.M
	k = base.F64_neg(aA)
	goto d
w:
	az = Fn11985(m, y, x, 1)
	a = m.M
	k = base.F64_neg(az)
	goto d
}
func Fn43228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, w, e, x, f, b, g, y, z, h, k, l, n, o i
	var q, c, A, B, r i
	var C, D, E, F, G, H, I, K, L, N, O, P, Q, R, S, T j
	var U, V, W, X j
	s = m.G0
	d = s - 80
	m.G0 = d
	t = Fn30197(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = Fn30197(m, l2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	if e == 0 {
		goto a
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l1))) = D
	f = 8
	b = l1 + f
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	g = l2 + f
	F = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(b))) = F
	*J(p.Add(a, u(l2))) = C
	*J(p.Add(a, u(g))) = E
	y = Fn30197(m, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	H = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = H
	h = l0 + 8
	I = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	K = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(h))) = K
	*J(p.Add(a, u(l1))) = G
	*J(p.Add(a, u(b))) = I
a:
	m.G0 = d + 80
	return
b:
	return
c:
	if e != 0 {
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, u(l0))) = N
		k = 8
		l = l0 + k
		O = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
		n = l2 + k
		P = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
		*J(p.Add(a, u(l))) = P
		*J(p.Add(a, u(l2))) = L
		*J(p.Add(a, u(n))) = O
		goto a
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = R
	o = 8
	q = l0 + o
	S = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	c = l1 + o
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(q))) = T
	*J(p.Add(a, u(l1))) = Q
	*J(p.Add(a, u(c))) = S
	A = Fn30197(m, l2, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
	U = *J(p.Add(a, u(l1)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l1))) = V
	W = *J(p.Add(a, u(c)))
	r = l2 + 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(c))) = X
	*J(p.Add(a, u(l2))) = U
	*J(p.Add(a, u(r))) = W
	goto a
}
func Fn43711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, c, D, E, F, b, G, H, e, s, K, f, t, L, g i
	var w, d, x, h, y, l, N, n, o, O, q, r, P, Q, R, S i
	var T, U, V, z i
	var W j
	_, _, _ = P, S, U
	A = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14770628, 4)))
	E = Fn52070(m, l0+2656, l1, D, 8654, 70)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		z = A
		goto c
	}
	b = Fn9626(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	s = Fn64572(m, H, 65536, e, e)
	a = m.M
	if s == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 1
d:
	K = *I(p.Add(a, u(b)))
	f = 0
	t = Fn64572(m, K, 2, f, f)
	a = m.M
	if t == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10845
e:
	L = *I(p.Add(a, u(b)))
	g = 0
	w = Fn64572(m, L, 128, g, g)
	a = m.M
	if w == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 6243
f:
	d = 26
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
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
	N = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, N, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 25 - l
	*I(p.Add(a, u(o))) = l + 513228
i:
	O = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, O, 256, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 25
	*I(p.Add(a, u(r))) = 404393
j:
	P = Fn9627(m, b, 10845, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto k
	}
	U = Fn9629(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 1
c:
	m.G0 = c + 16
	return z
a:
	return 0
b:
	l = d
	goto h
k:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn9629(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn43756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, y, e, z, o, g, A, C, D, E, q, f, r, l, F, s i
	var G, K, L, t, n, N, O, w, x, P, Q, R i
	var c, S, T, U j
	_, _ = z, Q
	d = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 2))) = h(d)
	*J(p.Add(a, v(u(l0))+216)) = c
	*I(p.Add(a, v(u(l0))+208)) = d
	*I(p.Add(a, v(u(l0))+200)) = 28
	*J(p.Add(a, v(u(l0))+184)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 8))) = 1095216660480
	*I(p.Add(a, v(u(l0))+144)) = 10997232
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = c
	z = 11011548
	o = *I(p.Add(a, base.MemoryEA(m, 11011548, 0, 4)))
	*I(p.Add(a, u(l0))) = o
	g = -12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 11011548, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+g)), 0, 4)))
	*J(p.Add(a, v(u(l0))+24)) = 4294967297
	*I(p.Add(a, v(u(l0))+64)) = l1
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 11011844
	f = l0 + E
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4))) = r
	*I(p.Add(a, v(u(l0))+44)) = f + 88
	*I(p.Add(a, v(u(l0))+40)) = f + 40
	*I(p.Add(a, v(u(l0))+16)) = r
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[15]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	*J(p.Add(a, v(u(f))+40)) = T
	l = *I(p.Add(a, v(u(l0))+40))
	F = 128
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 2))) = h(F)
	*J(p.Add(a, v(u(l))+32)) = c
	s = *I(p.Add(a, k[16]))
	*I(p.Add(a, u(l0))) = s
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s+g)), 0, 4)))
	K = *I(p.Add(a, k[17]))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4))) = K
	*I(p.Add(a, u(l0))) = 11011420
	*I(p.Add(a, v(u(l0))+136)) = 0
	*I(p.Add(a, v(u(l0))+144)) = 11011536
	*I(p.Add(a, v(u(l0))+132)) = 11011516
	L = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4))) = 29
	t = l3 + 1
	n = Fn52206(m, t, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+136)) = n
	if n == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	Q = Fn9423(m, n, t, 202486, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
b:
	m.G0 = e + 16
	return l0
a:
	O = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 11004292
	*I(p.Add(a, v(u(l0))+132)) = 11004272
	w = *I(p.Add(a, v(u(l0))+136))
	if w == 0 {
		goto d
	}
	Fn9058(m, w)
	a = m.M
d:
	*I(p.Add(a, u(l0))) = 11011844
	x = *I(p.Add(a, v(u(l0))+4))
	if x == 0 {
		goto e
	}
	P = i(*B(p.Add(a, v(u(l0))+8)))
	if P != 1 {
		goto f
	}
	Fn9058(m, x)
	a = m.M
f:
	*I(p.Add(a, v(u(l0))+4)) = 0
e:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn44784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn45702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var s, c, L, o, N, f, O, q, t, w, P, d, x, y, z, A i
	var C, Q, e, D, E, F, G, K i
	var n, r, R, S, T, g, U, V, W, X, Y, Z, l, aa, ab, ac j
	var ad, ae, af j
	s = 1
	c = Fn45626(m, l0, 0, l2, l3, l4, l5, l6, l7, l8, l9, l10+s, l11, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		return 0
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14808, 1))) = b(o)
	*I(p.Add(a, v(u(c))+v(k[18]))) = o
	*I(p.Add(a, u(c))) = 11017768
	n = 0
	*J(p.Add(a, v(u(c))+v(k[19]))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 14904, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 14912, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 15512, 8))) = n
	*I(p.Add(a, v(u(c))+v(k[20]))) = o
	*I(p.Add(a, v(u(c))+v(k[21]))) = l10
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[22]))), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[23]))), 0, 4))) = o
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17901652, 4)))
	*I(p.Add(a, v(u(c))+v(k[24]))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[25]))), 0, 8))) = n
	base.MemoryFill(m, c+16032, i(0), i(44))
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16104, 2))) = h(f)
	*B(p.Add(a, v(u(c))+v(k[26]))) = b(f)
	*I(p.Add(a, v(u(c))+v(k[27]))) = f
	*B(p.Add(a, v(u(c))+v(k[28]))) = b(f)
	*B(p.Add(a, v(u(c))+v(k[29]))) = b(f)
	*I(p.Add(a, v(u(c))+v(k[30]))) = f
	O = m.G0
	q = O - 32
	t = q + 16
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = r
	w = q + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = r
	R = *J(p.Add(a, v(u(q))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[31]))), 0, 8))) = R
	S = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 8))) = S
	T = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 8))) = T
	*I(p.Add(a, v(u(c))+v(k[34]))) = 0
	P = m.G0
	d = P - 48
	x = d + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = g
	y = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = g
	z = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = g
	A = d + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = g
	C = d + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = g
	U = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 8))) = U
	V = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[36]))), 0, 8))) = V
	W = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 8))) = W
	X = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[38]))), 0, 8))) = X
	Y = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[39]))), 0, 8))) = Y
	Z = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 8))) = Z
	*I(p.Add(a, v(u(c))+1844)) = 0
	Q = m.G0
	e = Q - 48
	D = e + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	E = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = l
	F = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = l
	G = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = l
	K = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	aa = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1796)), 0, 8))) = aa
	ab = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1804)), 0, 8))) = ab
	ac = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1812)), 0, 8))) = ac
	ad = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1820)), 0, 8))) = ad
	ae = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1828)), 0, 8))) = ae
	af = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1836)), 0, 8))) = af
	return c
}
func Fn45978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, g, h, k, l, n, f, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, T, U, V j
	_ = y
	d = 0
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 8589934592
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 1))) = b(d)
	e = l0 + 20
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if g < d {
		goto c
	}
	Q = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = h
d:
	f = l0 + 32
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < 0 {
		goto e
	}
	R = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = R
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l3
	w = Fn9646(m, l0+48, 305464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9646(m, l0+60, 283281)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 2
	*J(p.Add(a, v(u(l0))+72)) = 4294967296
	return l0
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, e, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
h:
	return 0
b:
	L = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, v(u(l0))+20))
	P = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, O, P&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto h
e:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, f, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto f
a:
	F = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < G {
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+32))
	K = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, H, K&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
g:
	A = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	E = *I(p.Add(a, v(u(l0))+56))
	Fn9018(m, D, E&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn46009(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, G, H, K i
	var L, N, O j
	f = m.G0
	c = f - 48
	m.G0 = c
	d = Fn9646(m, c+4, 434481)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if h < 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19102
	*I(p.Add(a, v(u(c))+36)) = 19103
	*I(p.Add(a, v(u(c))+32)) = 19104
	*I(p.Add(a, v(u(c))+28)) = 0
	L = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+16)) = L
b:
	e = Fn45995(m, l0, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = e ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(F)
	G = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+16))
	K = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return e
c:
	l = *I(p.Add(a, u(d)))
	n = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19102
	*I(p.Add(a, v(u(c))+36)) = 19103
	*I(p.Add(a, v(u(c))+32)) = 19104
	*I(p.Add(a, v(u(c))+28)) = 0
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
	goto b
a:
	return 0
f:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn46016(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, G, H, K i
	var L, N, O j
	f = m.G0
	c = f - 48
	m.G0 = c
	d = Fn9646(m, c+4, 434411)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if h < 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19109
	*I(p.Add(a, v(u(c))+36)) = 19110
	*I(p.Add(a, v(u(c))+32)) = 19111
	*I(p.Add(a, v(u(c))+28)) = 0
	L = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+16)) = L
b:
	e = Fn45995(m, l0, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = e ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(F)
	G = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+16))
	K = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return e
c:
	l = *I(p.Add(a, u(d)))
	n = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19109
	*I(p.Add(a, v(u(c))+36)) = 19110
	*I(p.Add(a, v(u(c))+32)) = 19111
	*I(p.Add(a, v(u(c))+28)) = 0
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
	goto b
a:
	return 0
f:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn46021(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, G, H, K i
	var L, N, O j
	f = m.G0
	c = f - 48
	m.G0 = c
	d = Fn9646(m, c+4, 484403)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if h < 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19114
	*I(p.Add(a, v(u(c))+36)) = 19115
	*I(p.Add(a, v(u(c))+32)) = 19116
	*I(p.Add(a, v(u(c))+28)) = 0
	L = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+16)) = L
b:
	e = Fn45995(m, l0, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = e ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(F)
	G = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+16))
	K = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return e
c:
	l = *I(p.Add(a, u(d)))
	n = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19114
	*I(p.Add(a, v(u(c))+36)) = 19115
	*I(p.Add(a, v(u(c))+32)) = 19116
	*I(p.Add(a, v(u(c))+28)) = 0
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
	goto b
a:
	return 0
f:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn46026(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, G, H, K i
	var L, N, O j
	f = m.G0
	c = f - 48
	m.G0 = c
	d = Fn9646(m, c+4, 484355)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if h < 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19119
	*I(p.Add(a, v(u(c))+36)) = 19120
	*I(p.Add(a, v(u(c))+32)) = 19121
	*I(p.Add(a, v(u(c))+28)) = 0
	L = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+16)) = L
b:
	e = Fn45995(m, l0, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = e ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(F)
	G = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+16))
	K = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return e
c:
	l = *I(p.Add(a, u(d)))
	n = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19119
	*I(p.Add(a, v(u(c))+36)) = 19120
	*I(p.Add(a, v(u(c))+32)) = 19121
	*I(p.Add(a, v(u(c))+28)) = 0
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
	goto b
a:
	return 0
f:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn46031(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, G, H, K i
	var L, N, O j
	f = m.G0
	c = f - 48
	m.G0 = c
	d = Fn9646(m, c+4, 90817)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if h < 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19124
	*I(p.Add(a, v(u(c))+36)) = 19125
	*I(p.Add(a, v(u(c))+32)) = 19126
	*I(p.Add(a, v(u(c))+28)) = 0
	L = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+16)) = L
b:
	e = Fn45995(m, l0, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = e ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(F)
	G = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+16))
	K = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return e
c:
	l = *I(p.Add(a, u(d)))
	n = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 19124
	*I(p.Add(a, v(u(c))+36)) = 19125
	*I(p.Add(a, v(u(c))+32)) = 19126
	*I(p.Add(a, v(u(c))+28)) = 0
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
	goto b
a:
	return 0
f:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn47950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, n, o, q, r, s, t, w, d, x, f, y, g, z i
	var A, B, C, D, E, F, G, H, J, e, K, h, L, k, N, O i
	var P, Q, R, T, U, V, W, X, Y, Z i
	var aa j
	_, _, _, _, _, _ = x, K, N, R, W, Y
	l = m.G0
	c = l - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = Fn8117(m, b+8, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9639(m, q, 1028868, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	x = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = l1 + 12
d:
	y = *I(p.Add(a, v(u(l1))+16))
	if d < 0 {
		goto e
	}
	g = d
f:
	z = Fn9639(m, s, f, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9639(m, z, 1028868, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	E = Fn8117(m, B, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9639(m, E, 1028868, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	K = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	h = l1 + 28
h:
	L = *I(p.Add(a, v(u(l1))+32))
	if e < 0 {
		goto i
	}
	k = e
j:
	N = Fn9639(m, G, h, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	U = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < U {
		goto k
	}
	V = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, V)
	a = m.M
k:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	W = Fn8423(m, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn8075(m, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	m.G0 = c + 160
	return
a:
	Q = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn23160(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
b:
	return
c:
	f = w
	goto d
e:
	g = y
	goto f
g:
	h = J
	goto h
i:
	k = L
	goto j
}
func Fn48754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, N, aq, O, e, ar, P, k, Q, R, as, at, au, av i
	var aw, r, S, l, T, U, ax, f, V, W, c, ay, X, Y, s, t i
	var az, aA, Z, aB, aC, n, d, w, x, aa, y, ab, ac, g, ad, ae i
	var z, af, ag, A, ah, B, C, aD, h, ai, D, aE, aF, E, aj, o i
	var ak, al, aG, F, q, aH, aI, am, G, an, H, K, aJ, L i
	var aK j
	_, _ = as, aH
	ao = m.G0
	b = ao - 16
	m.G0 = b
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ap != 0 {
		goto g
	}
	F = l1
h:
	if F == l2 {
		goto i
	}
	q = F
j:
	aH = Fn48856(m, l0, q+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if am == 0 {
		goto l
	}
	G = am
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if an != 0 {
		G = an
		goto m
	}
	L = G
n:
	if L != l2 {
		q = L
		goto j
	}
i:
	m.G0 = b + 16
	return
g:
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	aq = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O != 0 {
		goto o
	}
	e = N
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*I(p.Add(a, v(u(b))+4)) = e
	if e == 0 {
		goto q
	}
	ar = Fn48855(m, e)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = ar
q:
	P = *I(p.Add(a, v(u(b))+8))
	if P == 0 {
		goto b
	}
	if l1 == l2 {
		goto b
	}
	k = l1
	Q = P
r:
	R = 16
	as = Fn12400(m, Q+R, k+R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto s
	}
	f = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	if V != 0 {
		goto t
	}
	W = l0 + 4
	s = W
	t = W
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = s
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = f
	aA = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if Z == 0 {
		goto u
	}
	*I(p.Add(a, u(l0))) = Z
u:
	aB = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, aB, f)
	a = m.M
	aC = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = aC + 1
	n = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = n
	if n == 0 {
		goto v
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if d != 0 {
		goto w
	}
	af = 0
x:
	*I(p.Add(a, v(u(b))+4)) = af
v:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if ag == 0 {
		goto y
	}
	A = ag
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ah != 0 {
		A = ah
		goto z
	}
	h = A
A:
	ai = *I(p.Add(a, v(u(b))+8))
	if ai == 0 {
		D = h
		goto d
	}
	if h != l2 {
		k = h
		Q = ai
		goto r
	}
	D = h
d:
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, v(u(b))+8))
	Fn46572(m, aE, aF)
	a = m.M
	E = *I(p.Add(a, v(u(b))+4))
	if E == 0 {
		goto B
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if aj == 0 {
		al = E
		goto C
	}
	o = aj
D:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if ak != 0 {
		o = ak
		goto D
	}
	*I(p.Add(a, v(u(b))+4)) = o
	al = o
C:
	aG = *I(p.Add(a, u(b)))
	Fn46572(m, aG, al)
	a = m.M
B:
	F = D
	goto h
b:
	D = l1
	goto d
o:
	e = O
	goto p
s:
	au = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn46572(m, av, aw)
	a = m.M
	r = *I(p.Add(a, v(u(b))+4))
	if r == 0 {
		goto E
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if S == 0 {
		U = r
		goto F
	}
	l = S
G:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if T != 0 {
		l = T
		goto G
	}
	*I(p.Add(a, v(u(b))+4)) = l
	U = l
F:
	ax = *I(p.Add(a, u(b)))
	Fn46572(m, ax, U)
	a = m.M
E:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
k:
	return
t:
	c = V
e:
	ay = Fn25398(m, f+16, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(ay) {
		goto H
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if X != 0 {
		c = X
		goto e
	}
	s = c
	t = c
	goto c
I:
	s = c
	t = c + 4
	goto c
H:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if Y != 0 {
		c = Y
		goto e
	}
	goto I
w:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != w {
		goto J
	}
	*I(p.Add(a, u(d))) = 0
	x = d
K:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aa == 0 {
		z = x
		goto a
	}
	y = aa
L:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ab != 0 {
		y = ab
		goto L
	}
	x = y
	goto K
a:
	af = z
	goto x
J:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = ac
	if w == ac {
		z = d
		goto a
	}
	g = w
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ad != 0 {
		g = ad
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if ae != 0 {
		g = ae
		goto f
	}
	z = g
	goto a
y:
	B = k
M:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if B != aD {
		B = C
		goto M
	}
	h = C
	goto A
l:
	H = q
N:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != aJ {
		H = K
		goto N
	}
	L = K
	goto n
}
func Fn51974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, U, V, e, W, w, X, D, x, Y, Z, y, aa, E, ab, q i
	var ac, z, ad, ae, n, F, af, ag, ah, G, ai, aj, ak, d, al, r i
	var am, K, an, L, ao, ap, A, aq, N, ar, as, at, au, O, av, aw i
	var c, ax, f, P, C, Q, R, l i
	var ay, az, s, S, aA, aB, aC, aD, t, T, aE, g j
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
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9941168
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = ay
	X = 12
	az = *J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(e))+44)) = D
	x = 0
	*B(p.Add(a, v(u(e))+40)) = b(x)
	*I(p.Add(a, v(u(e))+36)) = x
	*I(p.Add(a, v(u(e))+32)) = D
	*I(p.Add(a, v(u(e))+28)) = x
	s = 0
	*J(p.Add(a, v(u(e))+20)) = s
	*I(p.Add(a, u(e))) = 9948048
	Y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(Y)
	Z = 256
	*H(p.Add(a, v(u(e))+96)) = h(Z)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = s
	y = 1
	*B(p.Add(a, v(u(e))+76)) = b(y)
	*J(p.Add(a, v(u(e))+68)) = s
	*B(p.Add(a, v(u(e))+64)) = b(y)
	*J(p.Add(a, v(u(e))+56)) = s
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
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = aB
	ab = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = *I(p.Add(a, v(u(q))+4))
	if u(ac-z) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(q))+4)) = z + 8
	n = z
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
	r = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aC
	an = 12
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+an)), 0, 8))) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	L = 15060140
	*I(p.Add(a, v(u(d))+44)) = L
	*B(p.Add(a, v(u(d))+40)) = b(r)
	*I(p.Add(a, v(u(d))+36)) = r
	*I(p.Add(a, v(u(d))+32)) = L
	*I(p.Add(a, v(u(d))+28)) = r
	t = 0
	*J(p.Add(a, v(u(d))+20)) = t
	*I(p.Add(a, u(d))) = 9948048
	ao = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(ao)
	ap = 256
	*H(p.Add(a, v(u(d))+96)) = h(ap)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = t
	A = 1
	*B(p.Add(a, v(u(d))+76)) = b(A)
	*J(p.Add(a, v(u(d))+68)) = t
	*B(p.Add(a, v(u(d))+64)) = b(A)
	*J(p.Add(a, v(u(d))+56)) = t
	aq = *I(p.Add(a, k[41]))
	if aq&4096 != 0 {
		goto g
	}
	N = 3
h:
	*I(p.Add(a, v(u(d))+52)) = N
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	ar = 15
	*B(p.Add(a, v(u(d))+98)) = b(ar)
	as = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 2))) = h(as)
	*I(p.Add(a, u(d))) = 10228332
	aE = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4))) = am
	*I(p.Add(a, u(d))) = 10728480
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	O = Fn9693(m, 296, au, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O == 0 {
		l = r
		goto b
	}
	aw = *I(p.Add(a, u(l0)))
	c = Fn17296(m, O, aw, e, d)
	a = m.M
	ax = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ax)
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	P = 1
	*I(p.Add(a, v(u(c))+80)) = P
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
	*B(p.Add(a, v(u(c))+216)) = b(P)
	Q = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+172)) = Q + 4
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = R
	*I(p.Add(a, v(u(c))+136)) = R
	*I(p.Add(a, u(c))) = 9757524
	l = c
b:
	return l
a:
	return 0
c:
	E = y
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
func Fn51979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, b, H, K, L, N, c, O, P i
	var Q, R, S, T, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 8)))
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	m.T0[n].(func(*base.Module, i, j))(m, l1, ad)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(l4)), 64, 4))))
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	m.T0[r].(func(*base.Module, i, j))(m, l1, ae)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	af = *J(p.Add(a, u(l4)))
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	m.T0[w].(func(*base.Module, i, j))(m, l1, af)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ag = *J(p.Add(a, v(u(l4))+8))
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 4)))
	m.T0[z].(func(*base.Module, i, j))(m, l1, ag)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ah = *J(p.Add(a, v(u(l4))+16))
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 88, 4)))
	m.T0[C].(func(*base.Module, i, j))(m, l1, ah)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *J(p.Add(a, v(u(l4))+32))
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	m.T0[F].(func(*base.Module, i, j))(m, l1, ai)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	if b == 0 {
		goto b
	}
	aj = Fn46674(m, base.I64_extend_i32_u(b))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 120, 4)))
	m.T0[L].(func(*base.Module, i, j))(m, l1, aj)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l4))+80))
	if c == 0 {
		goto c
	}
	ak = Fn46674(m, base.I64_extend_i32_u(c))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 128, 4)))
	m.T0[Q].(func(*base.Module, i, j))(m, l1, ak)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if l6 == 0 {
		goto d
	}
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 112, 4)))
	m.T0[T].(func(*base.Module, i, j))(m, l1, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	if l7 == 0 {
		goto e
	}
	al = *J(p.Add(a, v(u(l4))+40))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 104, 4)))
	m.T0[X].(func(*base.Module, i, j))(m, l1, al)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4528, 8)))
	an = Fn46674(m, am)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 136, 4)))
	m.T0[ab].(func(*base.Module, i, j))(m, l1, an)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return
	}
a:
	return
}
func Fn52189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, r, s, K, t, w, L, l, N, O, x, P, f, Q, d i
	var R, y, S, h, n, o, z, A, T, U, V, W, g, C, X, D i
	var Y, E, Z, F, aa, e, ab, ac, ad, G, j, ae, H, af, q i
	_ = U
	J = m.G0
	c = J - 160
	m.G0 = c
	r = l1 & 335544320
	if r == 0 {
		goto g
	}
	if r != 268435456 {
		goto h
	}
	if l1&1 != 0 {
		goto i
	}
	s = 119
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(s)
	l = c + 28
b:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(N)
	O = m.G4
	x = Fn9385(m, l0, c+27)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto k
	}
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if f != 27 {
		goto m
	}
	F = Fn9385(m, l0, c+27)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	e = F
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if -1 < ab {
		goto n
	}
	ac = *I(p.Add(a, v(u(e))+56))
	j = ac
c:
	if -1 < j {
		H = j
		goto o
	}
	ae = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+28)), 0, 4))) = 8
	H = -1
o:
	Fn52184(m, H, l0, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = e
d:
	m.G0 = c + 160
	return q
g:
	L = 114
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(L)
	l = c + 28
	goto b
h:
	K = 43
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(K)
	if l1&1 != 0 {
		goto p
	}
	t = 114
q:
	if l1&36864 != 0 {
		goto r
	}
	w = t
s:
	*B(p.Add(a, v(u(c))+27)) = b(w)
	l = c + 29
	goto b
i:
	s = 97
	goto j
p:
	t = 97
	goto q
r:
	w = 119
	goto s
a:
	return 0
m:
	Q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+496)), 0, 4))) = f
	if l2&24 == 0 {
		q = 0
		goto d
	}
	d = c + 32
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(R)
	y = f + -120
	if 89 < u(y) {
		goto t
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 11141184, 4)))
	h = d
	n = S
	o = 127
u:
	if o == 0 {
		goto v
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		h = h + A
		n = n + A
		o = o + -1
		goto u
	}
e:
	V = i(*B(p.Add(a, u(d))))
	if V == 0 {
		goto w
	}
	W = Fn9471(m, d, 276951)
	a = m.M
	if W != 0 {
		goto f
	}
w:
	g = 0
x:
	C = d + g
	if 127 == g {
		goto y
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[42]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(X)
	D = g + 1
	if D != 14 {
		g = D
		goto x
	}
f:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l0
	if l1&67108864 != 0 {
		goto z
	}
	E = 1
A:
	Fn52178(m, E, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 0
	goto d
t:
	U = Fn9475(m, f, d, 128)
	a = m.M
	goto e
v:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(T)
	goto e
y:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(Y)
	goto f
z:
	E = 29
	goto A
n:
	ad = Fn9369(m, e)
	a = m.M
	G = *I(p.Add(a, v(u(e))+56))
	if ad == 0 {
		j = G
		goto c
	}
	Fn9370(m, e)
	a = m.M
	j = G
	goto c
}
func Fn52204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, n, e, f, o, q, r, s, g, h, t, b, w, x, y i
	var z, A, B, C, D i
	var k, E, F, G, c, H, K, L, N, O, P, Q, R, S j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = Fn9471(m, d, l)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = Fn9471(m, e, d)
	a = m.M
	if n < 0 {
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		if -1 < f {
			K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = K
			*J(p.Add(a, u(l1))) = c
			g = *I(p.Add(a, u(l2)))
			h = base.I32_wrap_i64(c)
			t = Fn9471(m, g, h)
			a = m.M
			if -1 < t {
				b = g
			} else {
				L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = L
				*J(p.Add(a, u(l2))) = c
				b = h
			}
		} else {
			H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = H
			*J(p.Add(a, u(l2))) = c
			b = base.I32_wrap_i64(c)
		}
	} else {
		if -1 < f {
			b = e
		} else {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = E
			*J(p.Add(a, u(l2))) = k
			o = *I(p.Add(a, u(l1)))
			q = *I(p.Add(a, u(l0)))
			r = Fn9471(m, o, q)
			a = m.M
			if r <= -1 {
				F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				G = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = G
				*J(p.Add(a, u(l1))) = F
				s = *I(p.Add(a, u(l2)))
				b = s
			} else {
				b = base.I32_wrap_i64(k)
			}
		}
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = Fn9471(m, w, b)
	a = m.M
	if -1 < x {
	} else {
		N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		O = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = O
		*J(p.Add(a, u(l3))) = N
		y = *I(p.Add(a, u(l2)))
		z = *I(p.Add(a, u(l1)))
		A = Fn9471(m, y, z)
		a = m.M
		if -1 < A {
		} else {
			P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			Q = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = Q
			*J(p.Add(a, u(l2))) = P
			B = *I(p.Add(a, u(l1)))
			C = *I(p.Add(a, u(l0)))
			D = Fn9471(m, B, C)
			a = m.M
			if -1 < D {
			} else {
				R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				S = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = S
				*J(p.Add(a, u(l1))) = R
			}
		}
	}
	return
}
func Fn52810(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	var b, a, f, g, d, c, h, e j
	var k, l, n, o, q, r, s, t i
	if l1 == 0 {
		goto c
	}
	b = l2 * l1
	if b == 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	if v(b) < v(l3) {
		goto f
	}
	a = l3
g:
	if v(l4-a) <= v(a) {
		goto a
	}
	if v(l4) <= v(l0) {
		goto a
	}
	if v(l4) <= v(b) {
		goto a
	}
	if v(l4) < v(a) {
		goto a
	}
	f = l4 - l0
	if v(f) < v(a) {
		goto a
	}
	if v(f-a) <= v(b) {
		goto a
	}
	if v(a) < v(l0) {
		goto h
	}
	g = a - l0
i:
	d = base.I64_div_u_s(g, l2)
	if v(l4) <= v(d) {
		goto j
	}
	c = d * l2
	if v(c) < v(d) {
		goto k
	}
	if v(l4) <= v(c) {
		goto l
	}
	if v(l4-c) < v(b) {
		goto a
	}
	h = c + b
	if v(l4-h) < v(a) {
		goto a
	}
	e = h + a
	if e == 0 {
		goto m
	}
	if v(l4) < v(e) {
		goto n
	}
	return e
a:
	return l4
n:
	Fn58989(m, 369628, 518332, 2735)
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1088815, 518332, 2734)
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 369682, 518332, 2718)
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 56625, 518332, 2717)
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 56608, 518332, 2714)
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1083940, 518332, 2677)
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1083553, 518332, 2676)
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1084252, 518332, 2675)
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a = 0
	goto g
h:
	g = l0 - a
	goto i
b:
	return 0
}
func Fn52943(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, q, c, n, o, r, s, t, w, x, y, z, A, C, f, D i
	var E, F, G, H, J, K, h, d, L, j, N, O, P, Q, R, S i
	var e, T, U, V, W, X, g i
	l = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))) = b(l)
	n = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if r == l {
		g = n
		goto d
	}
	s = *I(p.Add(a, v(u(o))+36))
	t = Fn52807(m, s, c+79)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 48 {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	*I(p.Add(a, u(c))) = z
	Fn25222(m, x, 1, 1112, 1487261, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	g = 0
d:
	m.G0 = c + 80
	return g
e:
	C = i(*B(p.Add(a, v(u(c))+79)))
	if C == 0 {
		g = n
		goto d
	}
	f = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 4)))
	if D != 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 148, 4)))
	if E != 3 {
		goto g
	}
f:
	F = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+16)) = 14845520
	Fn25222(m, F, 1, 1112, 1083776, c+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return 0
g:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 1))))
	if H&1 == 0 {
		goto h
	}
	J = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+64)) = 14845520
	Fn25222(m, J, 1, 138, 152903, c+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	h = 0
	d = *I(p.Add(a, v(u(f))+24))
	if d == h {
		e = h
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if L == 0 {
		e = h
		goto c
	}
	j = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
	O = Fn9471(m, d, N)
	a = m.M
	if O == j {
		e = j
		goto c
	}
	P = Fn9471(m, d, 22293)
	a = m.M
	if P == 0 {
		e = j
		goto c
	}
	Q = 0
	R = *I(p.Add(a, k[43]))
	S = Fn9471(m, d, R)
	a = m.M
	e = base.B2i32(S != Q)
c:
	if e == 0 {
		goto i
	}
	T = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+32)) = 14845520
	Fn25222(m, T, 1, 138, 162212, c+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))))
	if V != 0 {
		g = 1
		goto d
	}
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+48)) = 14845520
	Fn25222(m, W, 1, 138, 438763, c+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn53591(m *base.Module, l0 int32) int32 {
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
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 21:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 26:
		goto A
	case 27:
		goto B
	case 28:
		goto C
	case 29:
		goto D
	default:
	}
	switch l0 + -17853 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		a = 762203
		goto G
	default:
	}
b:
	a = 842672
G:
	return a
u:
	return 810511
v:
	return 758618
D:
	return 750028
C:
	return 903230
B:
	return 762442
A:
	return 1010066
z:
	return 768067
y:
	return 768043
x:
	return 1010034
w:
	return 762418
t:
	return 1006377
s:
	return 1006244
r:
	return 946877
q:
	return 975778
p:
	return 975725
o:
	return 979582
n:
	return 842516
m:
	return 1063878
l:
	return 1006396
k:
	return 1006312
j:
	return 806446
i:
	return 832239
h:
	return 789702
g:
	return 789798
f:
	return 837456
a:
	return 978495
e:
	return 769822
d:
	return 947201
c:
	return 893800
E:
	return 887014
F:
	return 946862
}
func Fn54473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, E, b, F, o, G, q, d, r, s, t, w, K, e, f, L i
	var c, g, x, y, z, h, A, B, C, N, O, P, Q, R, T, l i
	var D, U, V, W, X, Y i
	var Z j
	_ = O
	n = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 42, 1))))
	if G < n {
		goto c
	}
	q = 101
d:
	d = o + q
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	s = 8
	t = r<<(uint(s)%32) | i(u(r)>>(uint(s)%32))
	w = t & 65535
	K = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = d & (K - e)
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if L <= -1 {
		goto e
	}
	c = w
b:
	if u(c) < u(e) {
		goto f
	}
	g = *I(p.Add(a, v(u(f))+34))
	x = 24
	y = 65280
	z = 8
	h = *I(p.Add(a, v(u(f))+4))
	A = 24
	B = 65280
	C = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = h<<(uint(A)%32) | h&B<<(uint(C)%32) | (i(u(h)>>(uint(C)%32))&B | i(u(h)>>(uint(A)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g<<(uint(x)%32) | g&y<<(uint(z)%32) | (i(u(g)>>(uint(z)%32))&y | i(u(g)>>(uint(x)%32)))
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+20)) = (e + -1) & d
	N = *I(p.Add(a, k[44]))
	O = Fn9386(m, N, 1557723, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = 99
	goto d
e:
	if t&65535 == 0 {
		c = n
		goto b
	}
	c = (e + -1) & (d + w)
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 2176
	*I(p.Add(a, v(u(b))+36)) = 507366
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, u(l0)))
	Z = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+8)) = Z
	if c != 0 {
		goto g
	}
	l = 0
h:
	D = Fn59087(m, l, T, R, l3, b+8, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = D
	V = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	X = Fn57923(m, l1, l, V, D, W, b+44)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 48
		return i(u(X) >> 31)
	}
a:
	return 0
g:
	l = f + c
	goto h
}
func Fn54986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, e, c, n, o, q, r, s, f, t, w, x, y, b, N, d i
	var z, A, B, O, P, C, g, Q, D, h, E, R, S, F, k, G i
	var H, T, l, U, K, V i
	var W, X, Y, Z, aa, ab j
	L = m.G0
	e = L - 32
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto b
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = W
	o = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = X
	q = 8
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = Y
	K = c + 24
c:
	*I(p.Add(a, v(u(l0))+4)) = K
	m.G0 = e + 32
	return
d:
	Fn53201(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *I(p.Add(a, u(l0)))
	s = base.I32_div_s(c-r, i(24))
	f = s + 1
	if 178956971 <= u(f) {
		goto d
	}
	t = base.I32_div_s(n-r, i(24))
	w = t << 1
	if u(f) < u(w) {
		goto e
	}
	x = f
f:
	if u(t) < 89478485 {
		goto g
	}
	y = 178956970
h:
	b = Fn54987(m, e+12, y, s, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	z = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aa
	A = 16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = ab
	B = 24
	*I(p.Add(a, v(u(b))+8)) = d + B
	O = *I(p.Add(a, v(u(b))+4))
	P = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, u(l0)))
	g = P - C
	Q = base.I32_div_s(g, i(-24))
	D = O + Q*B
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, D, C, g)
i:
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = D
	E = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(l0))+4)) = E
	R = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	*I(p.Add(a, u(b))) = h
	F = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if F == k {
		goto j
	}
	G = -24
	H = k - F + G
	T = base.I32_rem_u_s(H, i(24))
	*I(p.Add(a, v(u(b))+8)) = k + (T - H) + G
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, U-l)
	a = m.M
k:
	K = E
	goto c
e:
	x = w
	goto f
g:
	y = x
	goto h
a:
	return
}
func Fn55049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, g, c, L, d, e, h, N, x, k, y, O, z, A, l, P i
	var b, Q, n, o, f, B, q, r, C, R, D, E, F, S, T, U i
	var G, s, t, V, W, w, H, X i
	var Y j
	K = m.G0
	g = K - 32
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	if c == L {
		goto b
	}
	w = c
a:
	H = w + -4
	*I(p.Add(a, v(u(l0))+4)) = H
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = X
	m.G0 = g + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	h = 2
	N = base.I32_div_s((e-d)>>(uint(h)%32)+1, h)
	x = N << (uint(h) % 32)
	k = d - c
	y = d + x - k
	if d == c {
		z = d
		goto d
	}
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, y, c, k)
e:
	O = *I(p.Add(a, v(u(l0))+8))
	z = O
d:
	*I(p.Add(a, v(u(l0))+8)) = z + x
	w = y
	goto a
c:
	A = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(A) % 32)
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn55046(m, g+12, l, i(u(l+3)>>2), P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto i
	}
	B = o - f
	q = n
	r = f
	C = B
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = R
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto j
	}
	F = n + B
i:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	Y = *J(p.Add(a, u(b)))
	S = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = S
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = Y
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = U
	*I(p.Add(a, v(u(b))+12)) = T
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
k:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto l
	}
	V = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, V-t)
	a = m.M
l:
	W = *I(p.Add(a, v(u(l0))+4))
	w = W
	goto a
f:
	l = A
	goto g
h:
	return
}
func Fn55050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, g, c, L, d, e, h, N, x, k, y, O, z, A, l, b i
	var P, n, o, f, B, q, r, C, Q, D, E, F, R, S, T, G i
	var s, t, U, V, w, H, W i
	var X j
	K = m.G0
	g = K - 32
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	if c == L {
		goto b
	}
	w = c
a:
	H = w + -4
	*I(p.Add(a, v(u(l0))+4)) = H
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = W
	m.G0 = g + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	h = 2
	N = base.I32_div_s((e-d)>>(uint(h)%32)+1, h)
	x = N << (uint(h) % 32)
	k = d - c
	y = d + x - k
	if d == c {
		z = d
		goto d
	}
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, y, c, k)
e:
	O = *I(p.Add(a, v(u(l0))+8))
	z = O
d:
	*I(p.Add(a, v(u(l0))+8)) = z + x
	w = y
	goto a
c:
	A = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(A) % 32)
g:
	b = Fn55046(m, g+12, l, i(u(l+3)>>2), l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto i
	}
	B = o - f
	q = n
	r = f
	C = B
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = Q
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto j
	}
	F = n + B
i:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	X = *J(p.Add(a, u(b)))
	R = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = R
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = X
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = T
	*I(p.Add(a, v(u(b))+12)) = S
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
k:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto l
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, U-t)
	a = m.M
l:
	V = *I(p.Add(a, v(u(l0))+4))
	w = V
	goto a
f:
	l = A
	goto g
h:
	return
}
func Fn55328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, c, g, s, t, w, x, h, y, z, A, C, D, E, F i
	var G, f, H, k, l, n, o, K, L, N, q, O, P, Q i
	var d, R j
	_ = A
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+l3<<2)), 0, 4)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = e
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = l1
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	*I(p.Add(a, u(l0))) = l3
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	w = *I(p.Add(a, v(u(l1))+64))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = d
	h = l0 + 60
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 4))) = e
	*I(p.Add(a, v(u(l0))+40)) = x
	*I(p.Add(a, v(u(l0))+44)) = w
	*I(p.Add(a, v(u(l0))+48)) = t
	y = Fn55156(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14845372, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14845380, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, y, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f == 0 {
		l = e
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if H != 0 {
		goto d
	}
	k = 0
e:
	l = k
c:
	*I(p.Add(a, v(u(l0))+20)) = l
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+16))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 33, 1))))
	if K&8 == 0 {
		q = o
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	q = N
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = q
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 1))))
	if P&1 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 602
	*I(p.Add(a, v(u(c))+8)) = 509275
	R = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = R
	Fn55168(m, h, 65536, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	k = f
	goto e
}
func Fn55428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, z, c, A, l, n, o, C, g, h, D, d, E, F, q, G i
	var H, J, r, s, t, j, K, L, N, w, e, x, y, O, P, Q i
	var R, S, f, T i
	_ = L
	k = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	*B(p.Add(a, v(u(c))+27)) = b(k)
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n != o {
		goto d
	}
	f = 10
b:
	m.G0 = c + 32
	return f
e:
	Fn58989(m, 205623, 511192, 256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = n
	h = k
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = 11161716
	*I(p.Add(a, v(u(c))+16)) = 23411
	*I(p.Add(a, v(u(c))+12)) = c + 28
	*I(p.Add(a, v(u(c))+8)) = c + 27
	d = Fn55342(m, D, A, l2, C, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if q == 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+8))
	m.T0[q].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
g:
	if d == 10 {
		e = h
		goto c
	}
	if d == 1502 {
		e = h
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == t {
		e = d
		goto c
	}
	j = s
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	L = Fn55336(m, K, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = j + 4
	if w != t {
		j = w
		goto i
	}
	e = d
c:
	if d == 1502 {
		goto j
	}
	if d != 10 {
		f = e
		goto b
	}
j:
	x = g + 4
	if x != o {
		g = x
		h = e
		goto f
	}
	y = 10
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O != 1 {
		f = y
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if P == 0 {
		goto e
	}
	Q = *I(p.Add(a, v(u(c))+28))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	Fn58203(m, R)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = y
		goto b
	}
a:
	return 0
h:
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
}
func Fn55831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, D, d, e, E, s, F, G, H, h, J, K, L, k, t i
	var w, x, N, O, l, n, y, f, P, g, Q, R, S, T, V, W i
	var X, Y, Z, aa, ab, ac, z, o, A, ad, C, q, ae, af i
	var ag j
	_, _ = G, S
	r = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, u(c)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if D == E {
		q = r
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	G = Fn54793(m, F, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+4))
	if l2 == 0 {
		o = h
		goto c
	}
	J = *I(p.Add(a, v(u(e))+8))
	if u(J) <= u(h) {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	L = *I(p.Add(a, v(u(e))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	w = l2&-8 + 8
	ag = j(*U(p.Add(a, v(u(k))+28)))
	if v(base.I64_extend_i32_u(t)+base.I64_extend_i32_u(w)) <= v(ag) {
		l = k
		n = t
		goto e
	}
	x = Fn59052(m, s, l2+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	l = x
	n = O
e:
	y = L + K*h
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + w
	f = l + n
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+l2)), 0, 1))) = b(P)
	g = *I(p.Add(a, v(u(d))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, g, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	X = Fn9478(m, f)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i, i) i)(m, g, V, W, f, X)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		q = r
		goto b
	}
	ac = *I(p.Add(a, v(u(c))+4))
	z = ac + 1
	*I(p.Add(a, v(u(c))+4)) = z
	o = z
c:
	A = *I(p.Add(a, v(u(e))+8))
	if u(A) < u(o) {
		goto g
	}
	if o == A {
		goto h
	}
	ad = i(*B(p.Add(a, u(d))))
	return ad
g:
	Fn58989(m, 1418451, 513946, 1629)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1418531, 513946, 1613)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return q
a:
	return 0
h:
	C = 1
	*B(p.Add(a, u(d))) = b(C)
	q = C
	goto b
}
func Fn55899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, n, e, f, C, D, o, E, F, g, G, H, J, h i
	var K, L, N, q, O, P, Q, R, T, r, U, V, s, W, X, k i
	var Y, Z, aa, t, c, d, ab, ac, w, ad, ae, l, af, ag, ah, x i
	var y, z, ai i
	var aj j
	A = m.G0
	b = A - 32
	m.G0 = b
	B = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(B+384)), 0, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	if l2 == e {
		c = e
		d = e
		goto b
	}
	f = 0
	if n == f {
		c = f
		d = f
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	o = l2 + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	g = m.T0[F].(func(*base.Module, i) i)(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if J < 0 {
		goto c
	}
	h = g
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1028, 4)))
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-148)), 0, 4)))
	q = l2 + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	aj = m.T0[P].(func(*base.Module, i) j)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn46898(m, K, aj, b+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		c = 0
		d = h
		goto b
	}
	r = *I(p.Add(a, v(u(b))+28))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	s = r + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	k = m.T0[X].(func(*base.Module, i) i)(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if aa < 0 {
		goto e
	}
	t = k
f:
	c = t
	d = h
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-48)), 0, 4)))
	w = l3 + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	l = m.T0[ae].(func(*base.Module, i) i)(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if d != 0 {
		goto g
	}
	x = 1017529
h:
	*I(p.Add(a, v(u(b))+8)) = x
	if c != 0 {
		goto i
	}
	y = 1017846
j:
	*I(p.Add(a, v(u(b))+4)) = y
	*I(p.Add(a, u(b))) = l1
	if ah < 0 {
		goto k
	}
	z = l
l:
	*I(p.Add(a, v(u(b))+12)) = z
	Fn52178(m, l0, 0, b)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
c:
	h = H
	goto d
e:
	t = Z
	goto f
g:
	x = d
	goto h
i:
	y = c
	goto j
k:
	z = ag
	goto l
}
func Fn56394(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, w, x, g, y, z, A, C, D, E, F, G, h i
	var J, c, j, k, K, d, L, N, l, n, O, P, Q, e, R, S i
	var f, o, T, q, U i
	r = m.G0
	b = r - 16
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if s != 1 {
		goto f
	}
	Fn58989(m, 482502, 518209, 1282)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if f == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+40))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, u(f)))
	if o+1 == (T-q)>>2 {
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+o<<2)), 0, 4))) = U
d:
	m.G0 = b + 16
	return
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if R != S {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 0
	goto b
h:
	Q = *I(p.Add(a, v(u(l0))+96))
	e = Q
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *I(p.Add(a, v(u(l0))+52))
	if w != 0 {
		goto j
	}
	Fn58989(m, 1083296, 518209, 1284)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
j:
	g = *I(p.Add(a, v(u(l0))+4))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	if y&64 != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(g))+20))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 49, 1))))
	if A&1 != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+28))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 64, 2))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18409292, 4)))
	Fn56637(m, E, base.B2i32(F == 100))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto k
	}
	Fn57561(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if j == k {
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+36))
	d = j
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	if N == K {
		e = c
		goto e
	}
	l = d + 4
	if l != k {
		d = l
		goto m
	}
l:
	n = 12
	Fn56385(m, c+n, b+n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
i:
	return
}
func Fn56521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, x, y, b, e, z, g, A, B, C, D, E, h, F, G, H i
	var K, L, l, N, O, P, Q, R, n, S, T, V, W, X, o, Y i
	var Z, aa, ab, ac, q, ad, ae, af, ag, ah, ai, r, s, t, w i
	var aj, ak, al, am, an, ao, ap, f j
	_, _, _, _, _, _ = C, H, P, V, aa, af
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	x = Fn15245(m, l0, 256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	b = -160
	e = 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	C = m.T0[B].(func(*base.Module, i, d) i)(m, g, base.F64_convert_i32_u(i(1024)<<(uint(e)%32)))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(c))+48))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	s = b + i(k[45])
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	H = m.T0[G].(func(*base.Module, i, j, i) i)(m, h, aj, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[46]))), 0, 4))))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, l, ak, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	t = b + i(k[47])
	al = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	am = base.I64_div_s(al, j(1000000))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	V = m.T0[T].(func(*base.Module, i, j, i) i)(m, n, am, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+48))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	w = b + i(k[48])
	an = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, o, an, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+48))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[49]))), 0, 8)))
	ap = base.I64_div_s(ao, j(1000000))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, j, i) i)(m, q, ap, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = 0
	*J(p.Add(a, u(t))) = f
	*I(p.Add(a, u(w))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[49]))), 0, 8))) = f
e:
	ah = Fn26892(m, l0, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	r = b + 32
	if r != 0 {
		b = r
		e = e + 1
		goto d
	}
c:
	return 0
a:
	return 0
b:
	return 1
	goto b
}
func Fn56638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, j, b, k, e, l, E, F, n, o, f, q, r, s, g i
	var G, H, c, J, K, t, L, w, N, O, x, P, y, h, z, A i
	var C, Q i
	_, _ = E, J
	D = m.G0
	d = D - 16
	m.G0 = d
	if l2 != 0 {
		goto d
	}
	C = 0
e:
	m.G0 = d + 16
	return C
b:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 0
	b = l1
	k = j
	e = j
f:
	l = 4
	E = Fn57956(m, 0, l0, e+l, d+l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if n != -1 {
		h = n
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	q = o
h:
	r = q | f&64<<8
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	if s < 0 {
		goto i
	}
	g = r
j:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	c = f & 63
	J = base.B2i32(u(c) < 6)
	if u(c) < 6 {
		goto k
	}
	if 1 < u(c+-12) {
		x = g
		goto l
	}
k:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	t = s<<8&32512 | K
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18407348, 4)))
	if t != 0 {
		goto m
	}
	w = L
n:
	N = Fn54297(m, g, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = N
l:
	if u(c) < 6 {
		goto o
	}
	if 1 < u(c+-12) {
		goto p
	}
o:
	Fn52803(m, i(u(x)>>16), d+12, d+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
p:
	if 16 < u(c) {
		goto b
	}
	y = i(1) << (uint(c) % 32)
	if y&42828 == 0 {
		goto q
	}
	h = G<<8 | H
c:
	z = h + k
	A = e + 1
	if l2 != A {
		b = b + 6
		k = z
		e = A
		goto f
	}
	C = z
	goto e
a:
	return 0
g:
	q = o | 1024
	goto h
i:
	g = r | 256
	goto j
m:
	w = t
	goto n
q:
	if y&88114 == 0 {
		goto b
	}
	h = 0
	goto c
}
func Fn57007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, q, K, L, N, O, r, b, s, P, Q, R, S, e, T i
	var U, g i
	var l, n, t, f, d, w, h, x, y, z, A, C, D, E, o, V j
	var F, G j
	H = m.G0
	c = H - 48
	m.G0 = c
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 98376, 4)))
	Fn52871(m, c+24, K+16, c+47)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	t = 0
	f = 4294967295
	d = 32
	w = j(v(l) >> (uint(d) % 64))
	h = l&f*1048577 + w ^ 1653893711
	x = j(v(h) >> (uint(d) % 64))
	y = j(v(n) >> (uint(d) % 64))
	z = h & f
	A = n & f
	C = z * A
	D = j(v(C)>>(uint(d)%64)) + z*y
	E = D&f + x*A
	*J(p.Add(a, v(u(c))+8)) = t*n + t*h + x*y + j(v(D)>>(uint(d)%64)) + j(v(E)>>(uint(d)%64))
	*J(p.Add(a, u(c))) = E<<(uint(d)%64) | C&f
	N = *I(p.Add(a, v(u(q))+v(k[50])))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	o = *J(p.Add(a, v(u(c))+24))
	V = *J(p.Add(a, v(u(c))+8))
	F = h - o*V
	if v(F) < v(o) {
		goto e
	}
	G = o
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O+base.I32_wrap_i64(F-G)<<2)), 0, 4)))
	if r == 0 {
		goto c
	}
	b = r
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if P != base.I32_wrap_i64(l) {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if Q != base.I32_wrap_i64(w) {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if u(R) <= u(l2) {
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l2)>>3))), 56, 1))))
	if i(1)<<(uint(l2&7)%32)&S == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if e&256 != 0 {
		goto c
	}
	if e&2048 != 0 {
		goto a
	}
	T = *I(p.Add(a, u(b)))
	if T != l3 {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e&15*5+l0&15)), 11176416, 1))))
	if U == 0 {
		goto a
	}
	if l2 == 1 {
		g = b
		goto b
	}
	if l0&1024 != 0 {
		goto h
	}
	if e&1024 != 0 {
		goto a
	}
h:
	if l0&512 != 0 {
		g = b
		goto b
	}
	if e&512 == 0 {
		g = b
		goto b
	}
a:
	if s != 0 {
		b = s
		goto g
	}
c:
	g = 0
b:
	m.G0 = c + 48
	return g
d:
	return 0
e:
	G = 0
	goto f
}
func Fn57177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, n, f, s, t, w, d, x, y, z, A, o, q, C, D, E i
	var F, h, e, G, H, K, L, N, O, P, Q, R, S, l, T, V i
	var W, c i
	var X, g j
	_ = O
	r = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	if n == 0 {
		return 10
	}
	f = 10
	s = Fn52798(m, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if d == 0 {
		c = f
		goto b
	}
	x = m.G1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+520)), 0, 1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if A != 0 {
		c = f
		goto b
	}
	if y&1 != 0 {
		c = f
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 6224, 4)))
	q = base.I32_rotl(o+-512, i(23))
	if 7 < u(q) {
		goto c
	}
	if i(1)<<(uint(q)%32)&139 == 0 {
		goto c
	}
	if o != 4096 {
		c = f
		goto b
	}
c:
	C = *I(p.Add(a, k[51]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	Fn53896(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, k[51]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 80, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 8)))
	g = X + 1
	if g == 0 {
		goto d
	}
	*J(p.Add(a, v(u(h))+288)) = g
d:
	e = *I(p.Add(a, v(u(h))+284))
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(G))
	H = base.AtomicLoad32_8u(m, e, i(28))
	if H != 1 {
		goto e
	}
	K = 0
	base.AtomicStore32_8(m, e, i(28), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = P + 1
e:
	Q = 1
	*B(p.Add(a, v(u(d))+236)) = b(Q)
	R = *I(p.Add(a, v(u(d))+264))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 6208, 4)))
	l = Fn57178(m, e, g, S, l1, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 10 {
		c = l
		goto b
	}
	V = Fn57174(m, l, d, g, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
b:
	return c
a:
	return 0
}
func Fn57179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, n, s, t, w, x, y, e, z, g, A, o, q, C, D, E i
	var F, h, c, G, H, K, L, N, O, P, Q, R, S, l, T, V i
	var W, d i
	var X, f j
	_ = O
	r = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	if n == 0 {
		return 10
	}
	s = m.G1
	t = Fn52798(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+520)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	g = 10
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if A != 0 {
		d = g
		goto b
	}
	if x&1 != 0 {
		d = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 6224, 4)))
	q = base.I32_rotl(o+-512, i(23))
	if 7 < u(q) {
		goto c
	}
	if i(1)<<(uint(q)%32)&139 == 0 {
		goto c
	}
	if o != 4096 {
		d = g
		goto b
	}
c:
	C = *I(p.Add(a, k[51]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	Fn53896(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, k[51]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 80, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 8)))
	f = X + 1
	if f == 0 {
		goto d
	}
	*J(p.Add(a, v(u(h))+288)) = f
d:
	c = *I(p.Add(a, v(u(h))+284))
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(G))
	H = base.AtomicLoad32_8u(m, c, i(28))
	if H != 1 {
		goto e
	}
	K = 0
	base.AtomicStore32_8(m, c, i(28), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = P + 1
e:
	Q = 1
	*B(p.Add(a, v(u(e))+236)) = b(Q)
	R = *I(p.Add(a, v(u(e))+264))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 6208, 4)))
	l = Fn57180(m, c, f, S, l1, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 10 {
		d = l
		goto b
	}
	V = Fn57174(m, l, e, f, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
b:
	return d
a:
	return 0
}
func Fn57352(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, c, f, l, n, o, q, g, r, s, t, w, x, y i
	var z, A, h, B, C, D, E, F, G, H, J, K, L, d i
	var N j
	_, _, _ = n, s, G
	k = m.G0
	b = k - 480
	m.G0 = b
	e = 10
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2608, 4)))
	if u(c+-1) < 5 {
		goto d
	}
	if c == 6 {
		d = e
		goto b
	}
	if c != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = 0
	f = Fn53425(m, b+328, 1, 13090, b+164)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	n = Fn59015(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	d = 11
b:
	m.G0 = b + 480
	return d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = c
	g = Fn53425(m, b+176, 3, 12529, b+164)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	s = Fn59015(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+2608))
	if 5 < u(w) {
		d = e
		goto b
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if y == x {
		d = e
		goto b
	}
	Fn57278(m, b+164, l0+1632)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+2608))
	*I(p.Add(a, v(u(b))+8)) = A
	h = Fn53425(m, b+12, 1, 13871, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	G = Fn59015(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 175, 1))))
	if -1 < J {
		goto c
	}
	K = *I(p.Add(a, v(u(b))+164))
	L = *I(p.Add(a, v(u(b))+172))
	Fn9018(m, K, L&2147483647)
	a = m.M
	goto c
e:
	Fn58989(m, 0, 513418, 1650)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 175, 1))))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+164))
	F = *I(p.Add(a, v(u(b))+172))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn57864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, w, g, D, E, h, k, c, d, F, G, x, l, y, n i
	var H, K, o, q, r, z, A, C, e, s, L, N, O, P i
	var Q, R j
	_ = N
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	Q = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(w)+120) <= v(Q) {
		h = f
		k = w
		goto a
	}
	g = Fn59052(m, t, 120)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	c = 0
d:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = F&-536870912 | 1030
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = d
	*I(p.Add(a, u(c))) = 14
	*I(p.Add(a, v(u(c))+68)) = 93
	G = 1
	*B(p.Add(a, v(u(c))+64)) = b(G)
	*I(p.Add(a, v(u(c))+36)) = d
	x = *I(p.Add(a, v(u(l0))+44))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	R = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(y)+8) <= v(R) {
		o = l
		q = y
		goto e
	}
	n = Fn59052(m, x, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if n == 0 {
		r = d
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = n
	q = K
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + 8
	r = o + q
f:
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l1<<(uint(z)%32) | l1&A<<(uint(C)%32) | (i(u(l1)>>(uint(C)%32))&A | i(u(l1)>>(uint(z)%32)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	*J(p.Add(a, v(u(c))+88)) = 0
	*I(p.Add(a, v(u(c))+32)) = e
	*I(p.Add(a, v(u(c))+20)) = 4
	*B(p.Add(a, v(u(c))+16)) = b(e)
	*I(p.Add(a, v(u(c))+12)) = r
	s = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+104)) = s
	if s == e {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4))) = c
g:
	*I(p.Add(a, v(u(l0))+24)) = c
	L = *I(p.Add(a, v(u(l0))+20))
	if L != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = c
h:
	N = 28
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	P = O + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(P))
	*I(p.Add(a, v(u(c))+100)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 0
	return c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = k + 120
	c = h + k
	goto d
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	k = E
	goto a
b:
	return 0
}
func Fn57865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, o, f, q, g, x, y, h, k, c, l, r, z, A, C i
	var D, E, s, F, G, H, t, e, n, K, L, N, O i
	var P j
	_ = L
	w = m.G0
	d = w - 16
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	P = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(q)+120) <= v(P) {
		h = f
		k = q
		goto b
	}
	g = Fn59052(m, o, 120)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	c = 0
d:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = l
	*I(p.Add(a, u(c))) = 14
	*I(p.Add(a, v(u(c))+68)) = 93
	r = 1
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+24)) = 4
	z = i(*B(p.Add(a, v(u(c))+31)))
	*I(p.Add(a, v(u(c))+28)) = z<<24 | r
	Fn52803(m, l, d+12, d+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	E = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = (C*5+D)<<24&520093696 | E&-520093697
	s = 0
	if l2 == s {
		t = s
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+44))
	G = Fn59051(m, F, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
e:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	*J(p.Add(a, v(u(c))+88)) = 0
	*I(p.Add(a, v(u(c))+32)) = e
	*I(p.Add(a, v(u(c))+20)) = l2
	*B(p.Add(a, v(u(c))+16)) = b(e)
	*I(p.Add(a, v(u(c))+12)) = t
	n = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+104)) = n
	if n == e {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4))) = c
f:
	*I(p.Add(a, v(u(l0))+24)) = c
	K = *I(p.Add(a, v(u(l0))+20))
	if K != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+20)) = c
g:
	L = 28
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	O = N + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(O))
	*I(p.Add(a, v(u(c))+100)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 0
	m.G0 = d + 16
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = k + 120
	c = h + k
	goto d
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	k = y
	goto b
a:
	return 0
}
func Fn58167(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, z, c, A, C, D, f, E, F, G, l, H, n, o, d, q i
	var K, r, s, L, N, h, t, O, w, x, P, y, Q, R, S, g i
	var T, U, j, e i
	k = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 356, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 100, 4)))
	E = Fn58294(m, l1, k, f, l4, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	l = Fn58047(m, 23, 33, f, i(u(G)>>13)&1023, E, l0, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch l + -9 {
	case 0:
		e = 10
		goto b
	case 1:
		goto e
	default:
	}
	e = l
b:
	m.G0 = c + 32
	return e
a:
	return 0
e:
	n = f
	o = 0
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 348, 4)))
	if d != 0 {
		goto g
	}
	e = 10
	goto b
h:
	e = j
	goto b
g:
	q = o + 1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 33, 1))))
	if K&8 != 0 {
		j = 10
		goto c
	}
	r = 0
	s = Fn58294(m, l1, r, d, l4, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(d))+33)))
	if N&128 == 0 {
		goto i
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h
	*J(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+16)) = s
	*B(p.Add(a, v(u(c))+12)) = b(h)
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = 11194492
	t = Fn58059(m, c+4, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	w = t
k:
	x = Fn58050(m, 23, 33, d, l3, l4, w, l2, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x != 10 {
		g = x
		goto d
	}
	y = Fn58060(m, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		w = y
		goto k
	}
j:
	g = 10
d:
	if g != 19 {
		j = g
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 304, 4))) = q
	e = 19
	goto b
c:
	if j == 10 {
		n = d
		o = q
		goto f
	}
	goto h
i:
	R = Fn58050(m, 23, 33, d, l3, l4, s, l2, l0, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto d
}
func Fn58486(m *base.Module, l0 int32) {
	a := m.M
	var h, l, d, n, c, o, y, z, A, C, e, b i
	var f, q, D, r, s, g, t, E, w, x, F, G, H, K j
	if 337 <= u(l0) {
		goto d
	}
	h = i(u(l0)>>3) & 536870908
	e = h + i(k[53])
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 18427020, 4)))
	d = i(1) << (uint(l0) % 32)
	n = l & d
	if n == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l & i(j(d)^j(i(-1)))
e:
	c = l0 * 96
	b = c + i(k[54])
	o = c + 18427072
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 18427104, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 18427128, 8)))
	if q == j(-9223372036854775807-1) {
		s = f
		goto f
	}
	if f == j(-9223372036854775807-1) {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	r = D + f
	if r <= q {
		goto a
	}
	s = r
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = s
a:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	if t == 9223372036854775807 {
		x = g
		goto g
	}
	if g == 9223372036854775807 {
		goto b
	}
	E = *J(p.Add(a, v(u(b))+48))
	w = E + g
	if t <= w {
		goto b
	}
	x = w
g:
	*J(p.Add(a, v(u(b))+64)) = x
b:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0*24)), 14862396, 1))))
	if y&8 == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0*96)), 18427120, 8))) = 0
i:
	H = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(24), 8))), v(H))
	*J(p.Add(a, v(u(b))+40)) = 9223372036854775807
	*J(p.Add(a, v(u(b))+32)) = j(-9223372036854775807 - 1)
	K = Fn7920(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*J(p.Add(a, v(u(b))+16)) = K
	if n == 0 {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = i(j(A) | j(d))
j:
	return
d:
	Fn12960(m, 424110)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = *J(p.Add(a, v(u(b))+48))
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(24), 8)))))
	*J(p.Add(a, v(u(b))+48)) = F + G
	goto i
c:
	return
}
func Fn59104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, e, x, y, s, z, c, A, C, D, E, F, l, G, H i
	var f, K, n, L, t, N, O, P, Q, R, S, g, o, T, V, W i
	var X, Y, q, r, Z, h i
	var d, aa, ab, ac j
	_ = W
	k = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if k < x {
		h = k
		goto b
	}
	if l0 == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y == 1919252592 {
		goto f
	}
e:
	*I(p.Add(a, u(l2))) = 1
	h = k
b:
	m.G0 = e + 16
	return h
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if s != 0 {
		r = s
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+20))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	d = m.T0[C].(func(*base.Module, i) j)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *J(p.Add(a, v(u(c))+32))
	if aa != 0 {
		goto c
	}
	ab = *J(p.Add(a, v(u(c))+16))
	if d != ab {
		goto c
	}
	ac = j(*I(p.Add(a, v(u(c))+28)))
	if d != ac {
		goto c
	}
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(E)
	*U(p.Add(a, v(u(l0))+28)) = u(d)
	F = *I(p.Add(a, v(u(c))+48))
	q = F
h:
	*I(p.Add(a, v(u(l0))+24)) = q
	r = q
g:
	if l1 == 0 {
		h = r
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = Z
	h = r
	goto b
a:
	return 0
c:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l
	G = *I(p.Add(a, v(u(c))+52))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	f = m.T0[H].(func(*base.Module, i, j, j, i, i, i) i)(m, c, 0, d, l, l, e+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f
	n = f<<1 + 2
	if n != 0 {
		goto i
	}
	g = 11206224
	o = f
d:
	T = *I(p.Add(a, v(u(c))+52))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	W = m.T0[V].(func(*base.Module, i, j, j, i, i, i) i)(m, c, 0, d, g, o+1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(Y)
	q = g
	goto h
i:
	L = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if t == L {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	O = m.T0[t].(func(*base.Module, i, i) i)(m, N, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+28))
	g = O
	o = Q
	goto d
j:
	R = Fn9055(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	o = f
	goto d
}
func Fn60180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, c, D, E, F, k, d, l, n, o, q, e, r, G, aa, J i
	var K, f, L, N, s, g, t, O, w, x, P, Q, y, z, A, R i
	var ab, ac, S, C, T, ad, U, V, W, X, Y, Z, ae, af i
	j = 0
	c = (l1 + -1) & 65535
	if c == j {
		E = j
	} else {
		D = c << 1
		if D == 0 {
		} else {
			base.MemoryFill(m, l3+(c-(l1+-2)&65535)<<1, i(0), D)
		}
		E = c
	}
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(F)
	k = 64
	d = l2
	l = l4
	n = l5
	o = l6
	q = j
	e = F
	for {
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = d
		if q&65535 == 0 {
			f = d
		} else {
			r = d
			G = q
			for {
				aa = Fn9478(m, r)
				a = m.M
				J = r + aa + 1
				K = G + -1
				if K&65535 != 0 {
					r = J
					G = K
					continue
				}
				break
				break
			}
			f = J
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
		L = f + 1
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		if N != 0 {
			s = k
			g = o
			t = L
			O = N
			for {
				if s&65535 != 0 {
					*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(O)
					w = s + -1
					x = g + 1
				} else {
					w = 0
					x = g
				}
				P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
				Q = t + 1
				if P != 0 {
					s = w
					g = x
					t = Q
					O = P
					continue
				}
				break
				break
			}
			y = w
			z = Q
			A = x
		} else {
			y = k
			z = L
			A = o
		}
		if e == E {
			break
		}
		R = e << 1
		ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+R)), 0, 2))))
		ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3+R)), 0, 2))))
		S = ab + (ac ^ -1)
		if S&65535 == 0 {
			W = z
		} else {
			C = z
			T = S
			for {
				ad = Fn9478(m, C)
				a = m.M
				U = C + ad + 1
				V = T + -1
				if V&65535 != 0 {
					C = U
					T = V
					continue
				}
				break
				break
			}
			W = U
		}
		X = 4
		Y = 1
		Z = e + Y
		ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3+Z<<(uint(Y)%32))), 0, 2))))
		k = y
		d = W
		l = l + X
		n = n + X
		o = A
		q = ae
		e = Z
		continue
		break
	}
	if y&65535 == 0 {
	} else {
		af = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(af)
	}
	return
}
func Fn60676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, d, D, E, j, F, q, G, r, H, K, b, f, s, L i
	var k, N, t, w, c, g, O, o, P, Q, l, R, x, T, y, U i
	var n, V, z, W, A, X, Y, Z, B, h i
	_, _, _ = F, R, V
	e = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(j < e)
	if j < e {
		goto e
	}
	q = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if j < e {
		goto g
	}
	r = j
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i))(m, D, q, r, d+8, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(d))+8))
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	k = (b + -1) & f
c:
	N = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4)))
	if t == 0 {
		h = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		h = e
		goto a
	}
	c = w
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == f {
		goto k
	}
	if 1 < u(s) {
		goto l
	}
	o = g & (b + -1)
d:
	if o != k {
		goto m
	}
n:
	B = *I(p.Add(a, u(c)))
	if B != 0 {
		c = B
		goto j
	}
m:
	h = 0
a:
	m.G0 = d + 16
	return h
e:
	q = E
	goto f
g:
	r = G
	goto h
b:
	return 0
i:
	if u(f) < u(b) {
		k = f
		goto c
	}
	L = base.I32_rem_u_s(f, b)
	k = L
	goto c
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	R = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	x = c + 8
p:
	T = *I(p.Add(a, v(u(c))+12))
	if l < 0 {
		goto q
	}
	y = l
r:
	U = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	z = l1
t:
	W = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto u
	}
	A = n
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, P, x, y, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto n
	}
	h = c
	goto a
l:
	if u(g) < u(b) {
		o = g
		goto d
	}
	O = base.I32_rem_u_s(g, b)
	o = O
	goto d
o:
	x = Q
	goto p
q:
	y = T
	goto r
s:
	z = U
	goto t
u:
	A = W
	goto v
}
func Fn60834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, d, q, r, s, t, w, x, f, y, z, A, C, D, g i
	var E, F, G, e i
	var h, l, n j
	_ = z
	o = m.G0
	c = o - 18640
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 4)))
	s = Fn28171(m, r, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = -2
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	x = *I(p.Add(a, v(u(l0))+8))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 136, 8)))
	if h == 0 {
		goto c
	}
	l = h
d:
	f = Fn61068(m, w, l, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	e = 0
b:
	m.G0 = c + 18640
	return e
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	z = Fn9423(m, c+18560, 80, 1443776, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.MemoryFill(m, c+40, i(0), i(18520))
	n = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = n
	*J(p.Add(a, v(u(c))+48)) = n
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(C)
	*J(p.Add(a, v(u(c))+160)) = 1125865547366392
	*J(p.Add(a, v(u(c))+152)) = 520192
	*J(p.Add(a, v(u(c))+32)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 8))) = 223673892864
	*I(p.Add(a, v(u(c))+168)) = 16
	*J(p.Add(a, v(u(c))+64)) = 2097144
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18552, 4))) = 421423
	*I(p.Add(a, v(u(c))+v(k[55]))) = l1
	*I(p.Add(a, v(u(c))+204)) = 1024
	*J(p.Add(a, v(u(c))+56)) = 9223372036854775807
	D = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4)))
	*I(p.Add(a, v(u(c))+v(k[56]))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 204, 4)))
	*I(p.Add(a, v(u(c))+v(k[57]))) = F
	*I(p.Add(a, u(c))) = c + 18560
	Fn60820(m, c+32, 202486, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = -3
	goto b
c:
	l = -1
	goto d
}
func Fn61129(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, w, x, y, d, z i
	var A, C, D, E, F, G, e, H, K, L, c, N, O, P, Q, R i
	var S, f i
	var T, U, V j
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if v(l2) < v(T) {
		goto d
	}
	k = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(k+496)), 0, 4))) = 137
b:
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+496)), 0, 4)))
	f = S
e:
	m.G0 = b + 80
	return f
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if l&2 == 0 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 432, 4)))
	q = Fn61009(m, l0+368, b+8, l2, o, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = Fn61127(m, l0, l0+68, b+8, l0+184, -1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
g:
	if d != 0 {
		goto b
	}
	z = i(*B(p.Add(a, v(u(l0))+296)))
	if z&2 == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+184))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	C = *I(p.Add(a, v(u(b))+28))
	D = Fn61009(m, l0+368, A, U, C, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
c:
	c = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(l0))+284)) = c
	*J(p.Add(a, v(u(l0))+224)) = l2
	V = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(l0))+232)) = V + base.I64_extend_i32_u(c)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = N | 130
	O = *I(p.Add(a, v(u(l0))+184))
	P = Fn61128(m, l0, l0+68, l1, O, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto e
f:
	w = *I(p.Add(a, v(u(l0))+292))
	x = Fn61127(m, l0, l0+68, b+8, l0+184, w, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = x
		goto g
	}
a:
	return 0
h:
	F = *I(p.Add(a, v(u(l0))+292))
	G = *I(p.Add(a, v(u(l0))+184))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	H = *I(p.Add(a, v(u(b))+28))
	K = Fn52218(m, F, G+e, H-e, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn61285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, q, r, N, O, P, s, Q, R, t, S, T, w, U, e, V i
	var W, X, Y, h, Z, aa, ab, ac, ad, x, j, y, z, b, k, l i
	var ae, af, A, n, c, o, d, C, D, E, F, f, g, G, H, ag i
	var J, ah, ai, aj, ak, al, am, K, an, ao, ap, aq i
	_, _, _, _, _, _ = O, W, ab, ae, ai, ap
	L = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if N == 0 {
		h = r
		goto g
	}
	O = Fn28764(m, l1, 1020148, 15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 1016608
	Q = *I(p.Add(a, v(u(l0))+472))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 44, 4)))
	t = R + -1
	S = *I(p.Add(a, base.MemoryEA(m, 0, 14890532, 4)))
	if u(S) <= u(t) {
		e = s
		goto c
	}
	T = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14890540, 4)))
	if w == T {
		e = s
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w+t<<2)), 0, 4)))
	e = U
c:
	V = Fn9478(m, e)
	a = m.M
	W = Fn28764(m, l1, e, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+472))
	h = Y
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if Z == aa {
		goto d
	}
	ab = Fn28764(m, l1, 1476250, 8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 200, 4)))
	y = *I(p.Add(a, v(u(x))+196))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	b = z
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 480, 4)))
	l = *I(p.Add(a, v(u(b))+12))
	if b == z {
		goto i
	}
	ae = Fn9813(m, l1, 44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	if k == 0 {
		goto e
	}
	if j != k {
		goto j
	}
	if j != 0 {
		goto k
	}
	J = 0
l:
	if J == 0 {
		goto e
	}
j:
	Fn26873(m, q, l1, l, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9813(m, l1, 46)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *I(p.Add(a, v(u(b))+16))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 484, 4)))
	Fn26873(m, q, l1, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = b + 4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	if K == an {
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	b = ao
	goto h
a:
	return
d:
	return
f:
	ap = Fn9813(m, l1, 41)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
k:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if A != 0 {
		goto m
	}
	G = l
	H = 0
n:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	J = H - ag
	goto l
m:
	n = y + 1
	c = l
	o = j + -1
	d = A
o:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != C {
		f = c
		g = d
		goto b
	}
	if C == 0 {
		f = c
		g = d
		goto b
	}
	if o == 0 {
		f = c
		g = d
		goto b
	}
	D = 1
	E = c + D
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if F != 0 {
		n = n + D
		c = E
		o = o + -1
		d = F
		goto o
	}
	f = E
	g = 0
b:
	G = f
	H = g & 255
	goto n
	goto f
}
func Fn61903(m *base.Module, l0 int32) {
	a := m.M
	var R, c, S, j, x, T, y, b, l, d, e, U, V, W, z, X i
	var A, B, n, Y, Z, C, aa, D, E, o, F, ab, ac, G, ad, J i
	var K, q, r, s, ae, L, af, ag, ah, ai, aj, N, ak, t, O, w i
	var f, al, g, am, P, an, Q i
	_ = am
	R = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18699068, 4)))
	if c == R {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, v(u(c))+4))
	if j < 0 {
		goto d
	}
	x = j
e:
	if x == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(c))+8))
	if j < 0 {
		goto f
	}
	y = c + 8
g:
	b = l0 + 24
	l = y
	d = 0
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if U == 0 {
		q = b
		r = b
		s = 128
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	W = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	if z != 0 {
		goto i
	}
	A = 0
j:
	B = *I(p.Add(a, v(u(l0))+156))
	if u(A+-1) < u(V) {
		goto k
	}
	n = b
l:
	if B != 0 {
		goto m
	}
	F = b
n:
	q = F
	r = n
	s = 128
b:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, 15078284, r, q+ae, L, L+af, 92, 63, 37)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto o
	}
	if ai != 0 {
		t = d
		goto c
	}
	N = *I(p.Add(a, v(u(e))+4))
	if u(N) < u(d) {
		t = d
		goto c
	}
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))))
	*H(p.Add(a, v(u(l0))+4)) = h(ak)
	t = N
c:
	O = l + 4
	w = 0
	f = *I(p.Add(a, k[58]))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	am = base.B2i32(g < w)
	if g < w {
		goto p
	}
	P = f + 8
q:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if g < w {
		goto r
	}
	Q = g
s:
	if O != P+Q<<2 {
		l = O
		d = t
		goto h
	}
a:
	return
d:
	x = S
	goto e
f:
	y = T
	goto g
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1968, 4)))
	A = X
	goto j
k:
	n = B
	goto l
t:
	ab = *I(p.Add(a, v(u(l0))+164))
	ac = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	if G != 0 {
		goto u
	}
	J = 0
v:
	if u(J+-1) < u(ab) {
		goto w
	}
	K = 128
x:
	q = o
	r = n
	s = K
	goto b
m:
	Y = *I(p.Add(a, v(u(l0))+164))
	Z = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	if C != 0 {
		goto y
	}
	D = 0
z:
	E = *I(p.Add(a, v(u(l0))+156))
	if u(D+-1) < u(Y) {
		goto A
	}
	o = b
B:
	if E != 0 {
		goto t
	}
	F = o
	goto n
y:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1968, 4)))
	D = aa
	goto z
A:
	o = E
	goto B
u:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1968, 4)))
	J = ad
	goto v
w:
	K = 136
	goto x
o:
	return
p:
	P = al
	goto q
r:
	Q = an
	goto s
}
func Fn63493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, t, w, x, e, y, h, k, z, A, C, D, E i
	var F, G, K, L, N, O, P, Q, R, S, T, l, U, V, W, X i
	var n, Y, Z, aa, ab, o, q, r, ac, ad, ae, af, ag, ah, ai, aj i
	var s i
	var ak j
	_, _, _, _ = D, S, W, aa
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
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = t
g:
	k = h & 65535
	switch k {
	case 0, 1, 2, 3:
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
	default:
	}
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		c = s
		d = d + 4
		goto e
	}
d:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(e)>>3))), 0, 1))))
	if i(u(y)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto g
c:
	o = 0
	q = *I(p.Add(a, v(u(c))+12))
	if q == o {
		goto p
	}
	r = q + o
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ae = ac | ad
	*B(p.Add(a, u(r))) = b(ae)
q:
	goto a
o:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if n == 0 {
		goto c
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, c, base.I64_extend_i32_u(n), 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if l == 0 {
		goto c
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	W = m.T0[V].(func(*base.Module, i, j, i) i)(m, c, base.I64_extend_i32_u(l), 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, c, l0+44, P, 16044356)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn63376(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn63375(m, c, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn63374(m, c, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, j, i) i)(m, c, ak, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
h:
	Fn63366(m, l0+120, k, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return 0
p:
	af = i(*B(p.Add(a, v(u(c))+16)))
	if af != 1 {
		goto r
	}
	ag = 1
	*B(p.Add(a, v(u(c))+17)) = b(ag)
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = aj
r:
	goto q
}
func Fn64768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, e j
	var f, b, d, g, c, s, F, h, k, t, G, l, w, x, y, z i
	var n, A, B, H, o, q, C, J, r, K, D, L, N i
	E = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))))
	e = E * base.I64_extend_i32_u(l1)
	if 629145600 < v(e) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = l1
	f = *I(p.Add(a, v(u(l0))+4))
	b = *I(p.Add(a, u(l0)))
	d = f - b
	g = base.I32_div_s(d, i(24))
	if v(e) <= v(base.I64_extend_i32_u(g)) {
		goto a
	}
	c = base.I32_wrap_i64(e)
	if u(c) <= u(g) {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+8))
	F = base.I32_div_s(s-f, i(24))
	h = c - g
	if u(F) < u(h) {
		goto d
	}
	k = 24
	t = h*k + -24
	G = base.I32_rem_u_s(t, k)
	l = t - G + k
	if l == 0 {
		goto e
	}
	base.MemoryFill(m, f, i(0), l)
e:
	*I(p.Add(a, v(u(l0))+4)) = f + l
	return
f:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn64769(m)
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
c:
	if u(g) <= u(c) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = b + c*24
	goto a
d:
	if 178956971 <= v(e) {
		goto g
	}
	w = s - b
	x = base.I32_div_s(w, i(24))
	y = x << 1
	if u(c) < u(y) {
		goto h
	}
	z = c
i:
	if u(x) < 89478485 {
		goto j
	}
	n = 178956970
k:
	if 178956971 <= u(n) {
		goto f
	}
	A = n * 24
	B = Fn9012(m, A)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	o = B + d
	q = 24
	C = h*q + -24
	J = base.I32_rem_u_s(C, q)
	r = C - J + q
	if r == 0 {
		goto l
	}
	base.MemoryFill(m, o, i(0), r)
l:
	K = base.I32_div_s(d, i(-24))
	D = o + K*24
	if d == 0 {
		goto m
	}
	base.MemoryCopy(m, D, b, d)
m:
	*I(p.Add(a, v(u(l0))+8)) = B + A
	*I(p.Add(a, v(u(l0))+4)) = o + r
	*I(p.Add(a, u(l0))) = D
	if b == 0 {
		goto a
	}
	Fn9018(m, b, w)
	a = m.M
	return
h:
	z = y
	goto i
j:
	n = z
	goto k
b:
	return
}
func Fn64796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, w, d, x, l, y, z, A, C, c, D, n, E i
	var F, G, e, f, o, g, H, J, K, L, q, N, h, O, P, Q i
	var R, S, T, V, W i
	var X j
	_, _, _, _, _ = z, C, F, T, W
	r = m.G0
	b = r - 16
	m.G0 = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w == 3 {
		goto a
	}
	d = l1 + 3128
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x&15 != 0 {
		goto e
	}
	l = 0
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if y == l {
		goto f
	}
e:
	z = Fn9547(m, d, 0)
	a = m.M
f:
	A = *I(p.Add(a, v(u(l1))+v(k[59])))
	C = Fn9550(m, d)
	a = m.M
	if 1 < A {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 59
	*I(p.Add(a, v(u(b))+8)) = 516360
	c = l1 + 3156
	*I(p.Add(a, v(u(b))+4)) = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if D&15 != 0 {
		goto g
	}
	n = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if E == n {
		goto h
	}
g:
	F = Fn9547(m, c, 0)
	a = m.M
h:
	G = *I(p.Add(a, v(u(l1))+v(k[60])))
	if G != 0 {
		goto b
	}
	e = 0
	f = *I(p.Add(a, v(u(l1))+1024))
	if f == e {
		h = e
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if o == 160 {
		h = e
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 932, 4)))
	if g == 0 {
		q = o
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	q = K
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 17905328, 4)))
	h = base.B2i32(N&1048769 != 0)
c:
	if h != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if P&3073 == 0 {
		goto j
	}
b:
	Q = *I(p.Add(a, v(u(l1))+v(k[61])))
	*I(p.Add(a, u(b))) = Q
	Fn25975(m, l0+4, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
j:
	W = Fn9550(m, c)
	a = m.M
a:
	m.G0 = b + 16
	return
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn12971(m, b+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto k
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
k:
	return
}
func Fn64973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, d, x, q, y, z, A, B, C, e, b, D, r, E i
	var f, g, h, F, G, H, s, c, t, K, L, N, O, P, Q, R i
	var w, k, S, T i
	var U j
	_, _ = B, N
	l = m.G0
	if l0 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 652, 4)))
	if o != 0 {
		e = n
		b = o
		goto d
	}
	d = Fn52206(m, 8192, 48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 652, 4))) = d
	if d != 0 {
		e = q
		b = d
		goto d
	}
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+496)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	B = Fn7950(m, A, 19271, 13)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	return 1
e:
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 652, 4)))
	Fn9058(m, T)
	a = m.M
	goto c
f:
	if g == 0 {
		goto g
	}
	base.MemoryFill(m, c, i(0), g)
g:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 704, 4))) = l1
	k = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = k
	*J(p.Add(a, v(u(k))+8)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 848, 4))) = 1
	return 0
b:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 696, 4)))
	if D&512 != 0 {
		goto j
	}
	r = 5
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, v(u(b))+4))
	g = l1 * 84
	h = (g + 7) & -8
	if u(E-f) < u(h) {
		goto l
	}
	*I(p.Add(a, v(u(b))+4)) = f + h
	s = e
	c = f
m:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 648, 4))) = c
	if c != 0 {
		goto f
	}
	t = 0
	Fn52178(m, 3950, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
j:
	r = 7
	goto k
l:
	F = Fn52150(m, b, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	s = H
	c = F
	goto m
i:
	m.G0 = l
	N = Fn9042(m, i(U))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn52473(m, 536646)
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
	goto c
h:
	return 0
}
func Fn65067(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, j, n, s, w, A, D, H, K, P, R, V, X, ab, ad, ah
	_, _, _, _, _, _ = aj, an, ap, at, av, az
	c = 0
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 23988228, 1))))
	if d == c {
		goto b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 23988232, 4)))
	g = *I(p.Add(a, k[63]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988236, 4)))
	q = *I(p.Add(a, k[63]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 23988240, 4)))
	y = *I(p.Add(a, k[63]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 23988244, 4)))
	F = *I(p.Add(a, k[63]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 23988248, 4)))
	N = *I(p.Add(a, k[63]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 23988264, 4)))
	T = *I(p.Add(a, k[63]))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, S)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *I(p.Add(a, k[64]))
	Z = *I(p.Add(a, k[63]))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, Y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *I(p.Add(a, k[65]))
	af = *I(p.Add(a, k[63]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, ae)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, k[66]))
	al = *I(p.Add(a, k[63]))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 23988268, 4)))
	ar = *I(p.Add(a, k[63]))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, aq)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 23988272, 4)))
	ax = *I(p.Add(a, k[63]))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, aw)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	aB = 0
	*B(p.Add(a, k[62])) = b(aB)
	return
a:
	return
}
func Fn65324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, f, g, j, k, l, n, o, q, r, c, d, s, t i
	a = l1
	if !(u(l2) < u(l3)) {
		return -101
	}
	if !(127 < u(a)) {
		*B(p.Add(e, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
		return 1
	}
	f = a + -164
	if 941 < u(f) {
		goto c
	}
	c = f<<1 + 13339312
a:
	d = i(*H(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 2))))
	if d == 0 {
		goto b
	}
	if u(l2+2) <= u(l3) {
		goto d
	}
	return -102
b:
	return 0
c:
	g = a + -8208
	if !(770 < u(g)) {
		c = g<<1 + 13341200
		goto a
	}
	j = a + -9312
	if !(482 < u(j)) {
		c = j<<1 + 13342752
		goto a
	}
	k = a + -12288
	if !(297 < u(k)) {
		c = k<<1 + 13343728
		goto a
	}
	l = a + -12832
	if !(131 < u(l)) {
		c = l<<1 + 13344336
		goto a
	}
	n = a + -13198
	if !(71 < u(n)) {
		c = n<<1 + 13344608
		goto a
	}
	o = a + -19968
	if !(20901 < u(o)) {
		c = o<<1 + 13344752
		goto a
	}
	q = a + -63788
	if !(253 < u(q)) {
		c = q<<1 + 13386560
		goto a
	}
	r = a + -65072
	if 437 < u(r) {
		goto b
	}
	c = r<<1 + 13387072
	goto a
d:
	s = 8
	t = d<<(uint(s)%32) | i(u(d)>>(uint(s)%32))
	*H(p.Add(e, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(t)
	return 2
}
func Fn65420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, q, r, s, t, f, d, w, g, h, x, y, z, k, A i
	var l, e, B, n, C, D, E, F, G, H, c i
	var K, L, N j
	_, _, _ = r, E, G
	o = m.G0
	b = o - 48
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q == 5 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 227926
	r = Fn9423(m, l0+124, 128, 468224, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 48
	return c
e:
	if l2 == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = l2
	d = l1
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w == 0 {
		goto g
	}
	g = f + -1
	if g == 0 {
		goto d
	}
	f = g
	d = d + 4
	goto f
a:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l3
	G = Fn9423(m, l0+124, 128, 345331, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = h
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l3
	E = Fn9423(m, l0+124, 128, 345331, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = 0
	goto b
g:
	*I(p.Add(a, u(d))) = t
	h = 0
	x = Fn65419(m, l0, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = h
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	if z != 5 {
		goto c
	}
	k = l0 + 24
i:
	A = *I(p.Add(a, v(u(l0))+20))
	l = l2
	e = l1
j:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if B == 0 {
		goto k
	}
	n = l + -1
	if n == 0 {
		goto h
	}
	l = n
	e = e + 4
	goto j
c:
	c = 1
	goto b
k:
	*I(p.Add(a, u(e))) = A
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(l0))) = N
	Fn65418(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	if D == 5 {
		goto i
	}
	goto c
	goto c
}
func Fn66231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, d, k, c, n, D, e, E, o, q, r, F, G, H, K, g i
	var f, h, s, t, w, L, x, y, z, l, A i
	var N, O, P, Q, R, S j
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l0 + 24
	c = l0 + 8
	n = l1
e:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if D == 0 {
		goto f
	}
	A = c
g:
	m.G0 = d + 16
	return A
h:
	A = l
	goto g
f:
	e = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+40))
	if E == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	if o == 0 {
		goto i
	}
	q = e - c
	if q == 0 {
		goto b
	}
	base.MemoryCopy(m, o, c, q)
b:
	r = *I(p.Add(a, v(u(l0))+40))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, r, d+8, d+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	if H == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if g == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(d))+8))
	h = *I(p.Add(a, u(l0)))
	if g < 17 {
		goto k
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = N
	s = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(h+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 8))) = O
	*I(p.Add(a, v(u(l0))+4)) = 0
	t = f + g + -16
	*I(p.Add(a, u(l0))) = t
	y = f
	z = t
l:
	l = y + (n - e)
	if u(z) <= u(l) {
		n = l
		goto e
	}
	goto h
c:
	y = c
	z = x
	goto l
d:
	x = k
	goto c
a:
	*I(p.Add(a, u(l0))) = k
	L = 1
	*B(p.Add(a, v(u(l0))+44)) = b(L)
	goto d
i:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = S
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = k
	goto d
j:
	return 0
k:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = P
	*I(p.Add(a, v(u(l0))+4)) = f
	w = c + g
	*I(p.Add(a, u(l0))) = w
	x = w
	goto c
}
