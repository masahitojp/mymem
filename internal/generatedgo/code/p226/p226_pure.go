package p226

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p225"
	"sync/atomic"
	p "unsafe"
)

func Fn3363(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, y, k, z, l, A, B, C, D, E, f, F, n, G, o i
	var H, J, K, L, N, g, O, q, P, r, Q, R, S, T, U, h i
	var V, s, W, t, X, Y, Z, aa, ab, c, j, ac, w, ad, x, ae i
	var af, ag, ah, ai, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b&2048 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if y == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(e))+12))
	if k != 0 {
		goto g
	}
	l = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	B = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 56, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, A, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
b:
	if b&49648 == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	if F == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(f))+12))
	if n != 0 {
		goto i
	}
	o = 0
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	J = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, H, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	l = z
	goto h
a:
	return 0
c:
	if b&1536 == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	if O == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(g))+12))
	if q != 0 {
		goto k
	}
	r = 0
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	R = *I(p.Add(a, v(u(l0))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 52, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, Q, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	o = G
	goto j
d:
	if b&12288 == 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	if V == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(h))+12))
	if s != 0 {
		goto m
	}
	t = 0
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Y = *I(p.Add(a, v(u(l0))+20))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, X, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return aa
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	r = P
	goto l
e:
	c = 0
	if b&6 == c {
		d = c
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j == 0 {
		d = c
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 64, 4)))
	if ac == 0 {
		d = c
		goto f
	}
	w = *I(p.Add(a, v(u(j))+20))
	if w != 0 {
		goto o
	}
	x = 0
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *I(p.Add(a, v(u(l0))+16))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 64, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
f:
	return d
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	t = W
	goto n
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	x = ad
	goto p
}
func Fn3364(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, y, k, z, l, A, B, C, D, E, f, F, n, G, o i
	var H, J, K, L, N, g, O, q, P, r, Q, R, S, T, U, h i
	var V, s, W, t, X, Y, Z, aa, ab, c, j, ac, w, ad, x, ae i
	var af, ag, ah, ai, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b&2048 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if y == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(e))+12))
	if k != 0 {
		goto g
	}
	l = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	B = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 48, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, A, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
b:
	if b&49648 == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	if F == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(f))+12))
	if n != 0 {
		goto i
	}
	o = 0
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	J = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 124, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, H, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	l = z
	goto h
a:
	return 0
c:
	if b&1536 == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	if O == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(g))+12))
	if q != 0 {
		goto k
	}
	r = 0
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	R = *I(p.Add(a, v(u(l0))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 60, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, Q, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	o = G
	goto j
d:
	if b&6 == 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if V == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(h))+20))
	if s != 0 {
		goto m
	}
	t = 0
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 72, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, X, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return aa
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	r = P
	goto l
e:
	c = 0
	if b&12288 == c {
		d = c
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == 0 {
		d = c
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	if ac == 0 {
		d = c
		goto f
	}
	w = *I(p.Add(a, v(u(j))+12))
	if w != 0 {
		goto o
	}
	x = 0
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	af = *I(p.Add(a, v(u(l0))+20))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 60, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
f:
	return d
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	t = W
	goto n
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	x = ad
	goto p
}
func Fn4414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, f, o, q, k, c, e, r, d, b, g, C, s, t, D i
	var E, w, F, G, H, K, L, N, l, x, y, z, A i
	var O, P j
	h = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = h
	o = h
	q = h
i:
	k = l1 + 8 + f*24
	c = o
	e = q
j:
	if n < e {
		goto k
	}
	r = n
l:
	d = e
	b = l0 + e*24
m:
	if r == d {
		x = c
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if g != 2 {
		goto n
	}
	d = d + 1
	b = b + 24
	goto m
e:
	f = f + 1
	o = z
	q = A
	goto i
f:
	z = y
	A = d + 1
	goto e
d:
	return x
o:
	x = -1
	goto d
k:
	r = e
	goto l
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if C <= f {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if t < s {
		z = c
		A = d
		goto e
	}
	if s != t {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if D != E {
		w = 1
		goto p
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	w = base.B2i32(O != P)
p:
	if g != w {
		goto q
	}
	y = c + 1
	goto f
b:
	goto o
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	switch G {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
c:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if N&1 == 0 {
		goto b
	}
	l = c
h:
	c = l
	e = d + 1
	goto j
q:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if F&1 != 0 {
		y = c
		goto f
	}
	goto b
a:
	l = c + 1
	goto h
r:
	switch g {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
s:
	if g == 1 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if H&1 == 0 {
		goto b
	}
	l = c
	goto h
t:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	if L != 2 {
		goto c
	}
	goto a
u:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	if K != 2 {
		goto a
	}
	goto c
	goto c
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, k, y, q, z, r, g, h, s, j, A, B, d, C, D i
	var E, F, c, G, H, J, K, L, t, N, w, l, n, O, P, Q i
	var e, R, o, S, f i
	x = m.G0
	b = x - 32
	m.G0 = b
	k = l0 + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	q = y & 61440
	if q == 4096 {
		goto g
	}
	if q != 0 {
		f = 0
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 5
	f = 1
c:
	m.G0 = b + 32
	return f
g:
	if k != 0 {
		goto h
	}
	r = 1
i:
	if r != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = -1
		f = 1
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	h = g
	s = g
	j = g
j:
	if h == 2 {
		l = j
		goto d
	}
	if h&1 != 0 {
		goto k
	}
	A = Fn3784(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = j
		goto e
	}
	o = j
f:
	Fn3734(m, o, 520283, 976)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	goto c
h:
	z = Fn9463(m, k, 17638484, 20)
	a = m.M
	r = base.B2i32(z == 0)
	goto i
b:
	Fn3797(m, b+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = e
	goto f
d:
	n = Fn1070(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n == 0 {
		o = l
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 16
	P = *I(p.Add(a, u(b)))
	Fn1074(m, n, l, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = n
	f = 1
	goto c
l:
	l = c
	goto d
e:
	G = Fn7845(m, b+4, -1, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = c
		goto b
	}
	J = Fn3789(m, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		e = c
		goto b
	}
	if b != 0 {
		goto m
	}
	t = 0
n:
	if t == 0 {
		e = c
		goto b
	}
	Fn3797(m, b+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *I(p.Add(a, u(b)))
	if w != 0 {
		h = h + 1
		s = w
		j = c
		goto j
	}
	goto l
k:
	d = Fn3730(m, s, 520283, 943)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		e = d
		goto b
	}
	D = *I(p.Add(a, u(b)))
	E = Fn3780(m, b+4, d, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = d
		goto b
	}
	c = d
	goto e
a:
	return 0
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 12, 4)))
	*I(p.Add(a, u(b))) = L
	t = 1
	goto n
}
func Fn7070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, g, C, n, o, D, b, q, E, F, G, h, H, J, r i
	var K, s, j, L, t, w, d, x, N, O, e, P, l, Q, R, y i
	var S, z, T, U, A, V, W, f i
	c = 0
	if l0 == c {
		f = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if B == 0 {
		goto c
	}
	g = Fn3819(m, l1, 392301)
	a = m.M
	if g == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if C != 4 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	D = Fn9471(m, o, 84561)
	a = m.M
	if D != 0 {
		goto i
	}
	s = base.B2i32(n == 4096)
j:
	*I(p.Add(a, v(u(l0))+36)) = s
h:
	j = Fn3819(m, l1, 240467)
	a = m.M
	if j == 0 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if L != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if t == 0 {
		goto d
	}
	w = 0
	d = w
k:
	x = d + 28
	if x == 420 {
		e = w
		goto l
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	O = Fn3764(m, N, t)
	a = m.M
	if O != 0 {
		d = x
		goto k
	}
	e = d + 9499808
l:
	if e == 0 {
		goto d
	}
	if e != 0 {
		goto m
	}
	l = 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l
	if l != 0 {
		goto f
	}
d:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 522599, 555, 133284)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 524550, y, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
b:
	return f
c:
	f = 1
	goto b
e:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 522599, 541, 133284)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 524550, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
i:
	b = -48
o:
	if b == 0 {
		h = -1
		goto p
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	if q == -1 {
		goto q
	}
	if n != q {
		goto g
	}
q:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	F = Fn9471(m, E, o)
	a = m.M
	if F != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	h = G
p:
	if h != -1 {
		s = h
		goto j
	}
	goto e
g:
	b = b + 12
	goto o
a:
	return 0
f:
	z = Fn3819(m, l1, 111941)
	a = m.M
	if z == 0 {
		goto r
	}
	T = Fn3847(m, z, l0+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		f = c
		goto b
	}
r:
	A = Fn3819(m, l1, 294488)
	a = m.M
	if A == 0 {
		goto c
	}
	V = Fn3822(m, A, l0+52)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = c
		goto b
	}
	goto c
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = P
	goto n
}
func Fn7248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, W, s, t, w, d, G, X, e, x, Y, Z, aa, ab, y, f i
	var H, ac, g, z, ad, J, ae, K, af, L, ag, ah, A, ai, aj, B i
	var h, N, ak, j, C, al, am, an, ao, ap, D, l, O, aq, n, ar i
	var P, as, at, E, o, Q, au, q, av, R, S, aw, T, r, U, ax i
	var ay, F, az, aA, V, aB, aC, aD, aE, b i
	c = l0 + 52
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	s = W & 61440
	t = *I(p.Add(a, v(u(l0))+20))
	w = 0
	if l1 == w {
		e = w
		goto e
	}
	d = l1
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if G == 0 {
		e = w
		goto e
	}
	X = Fn9471(m, 112312, G)
	a = m.M
	if X != 0 {
		goto o
	}
	e = d
e:
	if e == 0 {
		goto p
	}
	x = 0
	if t == x {
		b = x
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+20))
	Z = Fn1358(m, Y)
	a = m.M
	aa = Fn3825(m, e, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		b = x
		goto a
	}
p:
	y = 0
	if l1 == y {
		g = y
		goto f
	}
	f = l1
q:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H == 0 {
		g = y
		goto f
	}
	ac = Fn9471(m, 112143, H)
	a = m.M
	if ac != 0 {
		goto r
	}
	g = f
f:
	if g == 0 {
		goto s
	}
	z = 0
	if t == z {
		b = z
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+20))
	J = Fn1358(m, ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l0))+8))
	if ae != 1 {
		goto t
	}
	K = 0
	af = *I(p.Add(a, v(u(l0))+76))
	L = Fn4797(m, af)
	a = m.M
	if L < 1 {
		A = K
		goto g
	}
	ag = Fn4652(m, J)
	a = m.M
	if ag < L+2 {
		A = K
		goto g
	}
t:
	ah = Fn4608(m, J)
	a = m.M
	A = ah
g:
	ai = Fn3825(m, g, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		b = z
		goto a
	}
s:
	B = 0
	if l1 == B {
		j = B
		goto h
	}
	h = l1
u:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if N == 0 {
		j = B
		goto h
	}
	ak = Fn9471(m, 365876, N)
	a = m.M
	if ak != 0 {
		goto v
	}
	j = h
h:
	if j == 0 {
		goto w
	}
	C = 0
	if t == C {
		b = C
		goto a
	}
	al = *I(p.Add(a, v(u(l0))+20))
	am = Fn1358(m, al)
	a = m.M
	an = base.I32_div_s(am+7, i(8))
	ao = Fn3825(m, j, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		b = C
		goto a
	}
w:
	D = 0
	if l1 == D {
		n = D
		goto i
	}
	l = l1
x:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if O == 0 {
		n = D
		goto i
	}
	aq = Fn9471(m, 66000, O)
	a = m.M
	if aq != 0 {
		goto y
	}
	n = l
i:
	if n == 0 {
		goto c
	}
	if s != 4096 {
		goto z
	}
	if c != 0 {
		goto A
	}
	P = 1
B:
	if P == 0 {
		goto c
	}
z:
	as = Fn3859(m, n, 1044931)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto c
	}
	return 0
a:
	return b
o:
	d = d + 20
	goto n
b:
	return 0
r:
	f = f + 20
	goto q
v:
	h = h + 20
	goto u
c:
	E = 0
	if l1 == E {
		q = E
		goto j
	}
	o = l1
C:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if Q == 0 {
		q = E
		goto j
	}
	au = Fn9471(m, 65983, Q)
	a = m.M
	if au != 0 {
		goto D
	}
	q = o
j:
	if q == 0 {
		goto k
	}
	if s != 4096 {
		goto k
	}
	if c != 0 {
		goto E
	}
	R = 1
F:
	if R != 0 {
		goto d
	}
	S = 0
	if c != 0 {
		goto G
	}
	T = 64
H:
	r = -64
I:
	U = r + 8
	if U != 0 {
		goto J
	}
	F = 0
K:
	if F == 0 {
		b = S
		goto a
	}
	az = Fn3859(m, q, F)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		goto d
	}
	b = S
	goto a
y:
	l = l + 20
	goto x
A:
	ar = Fn9463(m, c, 17638484, 20)
	a = m.M
	P = base.B2i32(ar == 0)
	goto B
l:
	aD = Fn4564(m, l0, 0, l1, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	b = base.B2i32(aD != 0)
	goto a
d:
	V = 0
	aB = Fn4565(m, c, V, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		b = V
		goto a
	}
	goto l
k:
	if s != 4096 {
		goto l
	}
	goto d
D:
	o = o + 20
	goto C
E:
	av = Fn9463(m, c, 17638484, 20)
	a = m.M
	R = base.B2i32(av == 0)
	goto F
G:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	T = aw
	goto H
m:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[4]))), 0, 4)))
	F = ay
	goto K
J:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[5]))), 0, 4)))
	if T != ax {
		r = U
		goto I
	}
	goto m
	goto m
}
func Fn7433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, e, r, f, s, t, g, h, w, x, y, z, j, A i
	var B, k, l, C, D, E, F, G, H, n, J, K, o, L, N, c i
	d = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = d
	e = 1
	if l1 == d {
		c = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		c = e
		goto b
	}
	f = Fn3819(m, l1, 329564)
	a = m.M
	if f == 0 {
		goto d
	}
	s = Fn3829(m, f, l0+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
d:
	g = Fn3819(m, l1, 23257)
	a = m.M
	if g == 0 {
		goto e
	}
	h = 0
	w = Fn3858(m, g, b+12, h, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = h
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3734(m, y, 528096, 244)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = j
	A = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+20)) = A
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+28)) = B
	*I(p.Add(a, v(u(b))+12)) = j
e:
	k = Fn3819(m, l1, 435851)
	a = m.M
	if k == 0 {
		goto f
	}
	l = 0
	C = Fn3858(m, k, b+12, l, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		c = l
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, E, 528096, 255)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+24)) = G
	H = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = H
f:
	n = Fn3819(m, l1, 64852)
	a = m.M
	if n == 0 {
		goto g
	}
	J = Fn3847(m, n, l0+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
g:
	o = Fn3819(m, l1, 375519)
	a = m.M
	if o == 0 {
		goto h
	}
	L = Fn3829(m, o, l0+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
h:
	c = 1
b:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto b
a:
	return 0
}
func Fn7669(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, c, g, x, y, h, d, z, A, B, k, e, C, D, E i
	var l, F, f, G, H, K, L, n, o, N, q, O, r, P, Q, s i
	var t j
	_, _ = A, D
	b = Fn3731(m, 168, 528226, 1360)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		s = 0
		goto d
	}
	base.MemoryCopy(m, b, l0, i(164))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = c
	t = 0
	*J(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = c
	*J(p.Add(a, v(u(b))+20)) = t
	*I(p.Add(a, v(u(b))+156)) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == c {
		h = c
		goto e
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(88), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < x) == 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+8))
	h = y
e:
	*I(p.Add(a, v(u(b))+8)) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		k = c
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if z != 0 {
		goto g
	}
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
g:
	B = *I(p.Add(a, v(u(l0))+20))
	k = B
f:
	*I(p.Add(a, v(u(b))+20)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if e != 0 {
		goto h
	}
	l = 0
i:
	*I(p.Add(a, v(u(b))+88)) = l
	F = *I(p.Add(a, v(u(l0))+24))
	if F == 0 {
		goto j
	}
	f = Fn2607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = f
	if f == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+24))
	K = Fn2621(m, f, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
j:
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 0 {
		goto k
	}
	o = Fn3747(m, n, 528226, 1393)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = o
	if o == 0 {
		goto b
	}
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if q == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	r = Fn3750(m, q, O, 528226, 1399)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+156)) = r
	if r != 0 {
		goto c
	}
b:
	Fn7667(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
d:
	return s
c:
	return b
a:
	return 0
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if C != 0 {
		goto l
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4))), base.Ui32(i(1))))
l:
	E = *I(p.Add(a, v(u(l0))+88))
	l = E
	goto i
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.M
	var o, e, a, c, t, w, q, r, s, x, y, z, k, l, A, C i
	var D, E, j, n, f, g, h i
	o = 0
	if u(l3) <= u(l2) {
		f = l2
		g = l5
		h = o
		goto a
	}
	e = l2
	a = l5
c:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(c) <= 1114111 {
		goto d
	}
	f = e
	g = a
	h = 2
a:
	*I(p.Add(d, base.MemoryEA(m, v(u(l7)), 0, 4))) = g
	*I(p.Add(d, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	return h
e:
	f = n
	g = j
	h = o
	goto a
d:
	if c&-2048 == 55296 {
		f = e
		g = a
		h = 2
		goto a
	}
	if 127 < u(c) {
		goto f
	}
	if 1 <= l6-a {
		goto g
	}
	f = e
	g = a
	h = 1
	goto a
b:
	n = e + 4
	if u(n) < u(l3) {
		e = n
		a = j
		goto c
	}
	goto e
f:
	if 2047 < u(c) {
		goto h
	}
	if 2 <= l6-a {
		goto i
	}
	f = e
	g = a
	h = 1
	goto a
g:
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(c)
	j = a + 1
	goto b
h:
	q = l6 - a
	if 65535 < u(c) {
		goto j
	}
	if 3 <= q {
		goto k
	}
	f = e
	g = a
	h = 1
	goto a
i:
	t = c&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))) = b(t)
	w = i(u(c)>>6) | 192
	*B(p.Add(d, u(a))) = b(w)
	j = a + 2
	goto b
j:
	if 4 <= q {
		goto l
	}
	f = e
	g = a
	h = 1
	goto a
k:
	r = 63
	s = 128
	x = c&r | s
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))) = b(x)
	y = i(u(c)>>12) | 224
	*B(p.Add(d, u(a))) = b(y)
	z = i(u(c)>>6)&r | s
	*B(p.Add(d, v(u(a))+1)) = b(z)
	j = a + 3
	goto b
l:
	k = 63
	l = 128
	A = c&k | l
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 3, 1))) = b(A)
	C = i(u(c)>>18) | 240
	*B(p.Add(d, u(a))) = b(C)
	D = i(u(c)>>6)&k | l
	*B(p.Add(d, v(u(a))+2)) = b(D)
	E = i(u(c)>>12)&k | l
	*B(p.Add(d, v(u(a))+1)) = b(E)
	j = a + 4
	goto b
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.M
	var o, e, a, c, t, w, q, r, s, x, y, z, k, l, A, C i
	var D, E, j, n, f, g, h i
	o = 0
	if u(l3) <= u(l2) {
		f = l2
		g = l5
		h = o
		goto a
	}
	e = l2
	a = l5
c:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(c) <= 1114111 {
		goto d
	}
	f = e
	g = a
	h = 2
a:
	*I(p.Add(d, base.MemoryEA(m, v(u(l7)), 0, 4))) = g
	*I(p.Add(d, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	return h
e:
	f = n
	g = j
	h = o
	goto a
d:
	if c&-2048 == 55296 {
		f = e
		g = a
		h = 2
		goto a
	}
	if 127 < u(c) {
		goto f
	}
	if 1 <= l6-a {
		goto g
	}
	f = e
	g = a
	h = 1
	goto a
b:
	n = e + 4
	if u(n) < u(l3) {
		e = n
		a = j
		goto c
	}
	goto e
f:
	if 2047 < u(c) {
		goto h
	}
	if 2 <= l6-a {
		goto i
	}
	f = e
	g = a
	h = 1
	goto a
g:
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(c)
	j = a + 1
	goto b
h:
	q = l6 - a
	if 65535 < u(c) {
		goto j
	}
	if 3 <= q {
		goto k
	}
	f = e
	g = a
	h = 1
	goto a
i:
	t = c&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))) = b(t)
	w = i(u(c)>>6) | 192
	*B(p.Add(d, u(a))) = b(w)
	j = a + 2
	goto b
j:
	if 4 <= q {
		goto l
	}
	f = e
	g = a
	h = 1
	goto a
k:
	r = 63
	s = 128
	x = c&r | s
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))) = b(x)
	y = i(u(c)>>12) | 224
	*B(p.Add(d, u(a))) = b(y)
	z = i(u(c)>>6)&r | s
	*B(p.Add(d, v(u(a))+1)) = b(z)
	j = a + 3
	goto b
l:
	k = 63
	l = 128
	A = c&k | l
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 3, 1))) = b(A)
	C = i(u(c)>>18) | 240
	*B(p.Add(d, u(a))) = b(C)
	D = i(u(c)>>6)&k | l
	*B(p.Add(d, v(u(a))+2)) = b(D)
	E = i(u(c)>>12)&k | l
	*B(p.Add(d, v(u(a))+1)) = b(E)
	j = a + 4
	goto b
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, d, s, f, g, t, w, x, k, l, y, z, n, A, C i
	var e, D, o, E, F, q i
	var G, K j
	r = m.G0
	c = r - 112
	m.G0 = c
	base.MemoryFill(m, c+2, i(0), i(110))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if u(l2) < 16 {
		goto b
	}
	if d&65535 != 1 {
		goto b
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(s)
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	g = 8
	t = (f<<(uint(g)%32) | i(u(f)>>(uint(g)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 4))) = w
c:
	o = Fn9179(m, l0, c+2)
	a = m.M
	if o != 0 {
		goto e
	}
	q = 0
f:
	m.G0 = c + 112
	return q
d:
	q = -1
	goto f
a:
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = 65535
	goto d
b:
	if u(l2) < 32 {
		goto g
	}
	if d&65535 == 2 {
		x = 2
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(x)
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 8))) = G
		l = 8
		y = (k<<(uint(l)%32) | i(u(k)>>(uint(l)%32))) & 65535
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(y)
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 8))) = K
		z = *I(p.Add(a, v(u(l1))+4))
		n = 16
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 4))) = base.I32_rotr(z, n)
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 4))) = base.I32_rotr(A, n)
		goto c
	}
g:
	if u(l2) < 3 {
		goto a
	}
	if d&65535 != 3 {
		goto a
	}
	C = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(C)
	e = l2 + -2
	if 107 < u(e) {
		goto a
	}
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, c+4, l1+2, e)
h:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2+l2)), 0, 1))) = b(D)
	goto c
e:
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4))) = o
	goto d
}
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, d, s, f, g, t, w, x, k, l, y, z, n, A, C i
	var e, D, o, E, F, q i
	var G, K j
	r = m.G0
	c = r - 112
	m.G0 = c
	base.MemoryFill(m, c+2, i(0), i(110))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if u(l2) < 16 {
		goto b
	}
	if d&65535 != 1 {
		goto b
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(s)
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	g = 8
	t = (f<<(uint(g)%32) | i(u(f)>>(uint(g)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 4))) = w
c:
	o = Fn9182(m, l0, c+2)
	a = m.M
	if o != 0 {
		goto e
	}
	q = 0
f:
	m.G0 = c + 112
	return q
d:
	q = -1
	goto f
a:
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = 65535
	goto d
b:
	if u(l2) < 32 {
		goto g
	}
	if d&65535 == 2 {
		x = 2
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(x)
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 8))) = G
		l = 8
		y = (k<<(uint(l)%32) | i(u(k)>>(uint(l)%32))) & 65535
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(y)
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 8))) = K
		z = *I(p.Add(a, v(u(l1))+4))
		n = 16
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 4))) = base.I32_rotr(z, n)
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 4))) = base.I32_rotr(A, n)
		goto c
	}
g:
	if u(l2) < 3 {
		goto a
	}
	if d&65535 != 3 {
		goto a
	}
	C = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(C)
	e = l2 + -2
	if 107 < u(e) {
		goto a
	}
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, c+4, l1+2, e)
h:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2+l2)), 0, 1))) = b(D)
	goto c
e:
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4))) = o
	goto d
}
func Fn9671(m *base.Module) int32 {
	a := m.M
	var l, b, e, n, o, c, q, d, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, N, O, f, g, P, Q, h i
	var R, T, U j
	l = m.G0
	b = l - 32
	m.G0 = b
	e = Fn9013(m, 52, 9685386)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	c = Fn9646(m, b+20, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = Fn9646(m, b+8, 17820240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = Fn24828(m, e, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	*I(p.Add(a, k[6])) = s
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < H {
		goto g
	}
	J = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
g:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	f = 0
	g = *I(p.Add(a, k[6]))
	if g == f {
		goto d
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 1))))
	if P != 0 {
		h = f
		goto i
	}
d:
	Q = 0
	*I(p.Add(a, k[6])) = Q
	h = 1
i:
	m.G0 = b + 32
	return h
e:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17692644, 4))) = G
	goto d
a:
	return 0
b:
	F = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, e)
	a = m.M
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
c:
	A = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
f:
	w = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < x {
		goto k
	}
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto c
}
func Fn10578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, r, s, e, t, w, x, y, z, A, f, g, B, C, h i
	var D, E, F, G, j, H, J, K, k, l, L, N, n, O, P, Q i
	var R, S, T, U, V, b, W, X, o, q, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i, i) i)(m, c, r, s, t, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l3)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	j = m.T0[G].(func(*base.Module, i, i, i, i, i) i)(m, f, B, C, D, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if z < 0 {
		goto c
	}
	if -1 < j {
		goto b
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = K
	*I(p.Add(a, u(l2))) = J
	k = *I(p.Add(a, u(l3)))
	l = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i, i) i)(m, k, L, N, O, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if -1 < S {
		goto b
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = V
	*I(p.Add(a, u(l1))) = U
	return
a:
	return
b:
	return
c:
	b = *I(p.Add(a, u(l0)))
	if !(-1 < j) {
		W = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = W
		*I(p.Add(a, u(l2))) = b
		return
	}
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(l1))) = b
	o = *I(p.Add(a, u(l3)))
	q = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i, i) i)(m, o, Y, Z, aa, ab)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if -1 < ae {
		goto b
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ah
	*I(p.Add(a, u(l2))) = ag
	goto b
}
func Fn10915(m *base.Module, l0 int32) float64 {
	a := m.M
	var x, b, y, z, c, A, B, C, D, E, F, G, l, f, n, o i
	var H, J, K, L, N, O, P, Q, R, S, T, U, V, W, q, X i
	var Y, g, h, e, r, j, Z, s, aa, t, w, ab i
	var ac d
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
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 92, 4)))
	ac = m.T0[E].(func(*base.Module, i, i, i, i, i) d)(m, c, B, C, b+536, b+540)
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
	f = *I(p.Add(a, v(u(b))+536))
	n = *I(p.Add(a, v(u(l0))+4))
	if l == f-n {
		goto b
	}
	o = n + l
	H = *I(p.Add(a, v(u(c))+108))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 104, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, c, f, o, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f+K == o {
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
	g = 1292
	h = 0
	e = -40
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if g < j {
		goto c
	}
	if r+j <= g {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	s = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(g-j)<<(uint(s)%32)+h<<(uint(s)%32))), 0, 4)))
	w = aa
g:
	*I(p.Add(a, u(b))) = 936065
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
	return d(0)
d:
	w = 433701
	goto g
c:
	t = e + 4
	if t != 0 {
		h = r + h
		e = t
		goto f
	}
	goto d
	goto d
}
func Fn12203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, H, J, K, L, N, O, P, o, Q, R, c, S, q, T, U i
	var V, W, r, X, Y, Z, aa, ab, ac, ad, s, ae, af, ag, ah, ai i
	var aj, d, ak, al, t, am, an, ao, ap, aq, ar, w, as, at, g, au i
	var av, aw, ax, ay, h, x, y, az, e, f, z, k, A, l, aA, aB i
	var aC, aD, C, D, E, aE, F, G, b i
	var aF j
	n = 1
	H = Fn12006(m, l0, l1, 0, -1, n, 15)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		b = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 3
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 1
	Q = Fn13022(m, l0+204, O, K, 2, 7, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		b = 1
		goto b
	}
	c = 0
	S = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 188, 4)))
	aF = m.T0[U].(func(*base.Module, i) j)(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if aF != 0 {
		b = c
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 1 {
		b = c
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1022, 1))))
	if ac&2 == 0 {
		goto e
	}
	ad = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 196, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = c
		goto b
	}
e:
	ai = *I(p.Add(a, v(u(l0))+116))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 156, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	t = m.T0[al].(func(*base.Module, i) i)(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	an = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 172, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 248 {
		b = c
		goto b
	}
	ar = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 144, 4)))
	g = m.T0[at].(func(*base.Module, i, i) i)(m, w, l0+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 72, 4)))
	if aw == 3 {
		goto c
	}
	if g == 0 {
		b = c
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y != 0 {
		goto f
	}
d:
	G = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = G
	return 0
b:
	return b
a:
	return 0
c:
	b = t ^ 1
	goto b
f:
	az = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = y
	f = 1
h:
	if h == 0 {
		E = e
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 44, 4)))
	k = e
	A = h
	l = ay
j:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+aA)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+aC)), 0, 1))))
	if aB != aD {
		goto k
	}
	C = 1
	D = A + -1
	if D != 0 {
		k = k + C
		A = D
		l = l + C
		goto j
	}
	E = e + h
i:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aE == 0 {
		G = f
		goto g
	}
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(x+f<<2)), 0, 4)))
	if F != 0 {
		e = F
		f = f + 1
		goto h
	}
	goto d
	goto d
}
func Fn12336(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, y, z, A, C, f, r, c, D, g, E, F, h, G, k, H i
	var J, s, d, K, t, w, L, x, N, e, O, l, P, Q, n, R i
	var S, T, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = Fn10615(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = i(u(A)>>8) + C
	r = *I(p.Add(a, v(u(l0))+16))
	if u(r) <= u(f) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(D-g) < 1024 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = g + 1024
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
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = i(*B(p.Add(a, v(u(l0))+24)))
	s = i(j(k<<(uint(J)%32)) + j(r))
	d = Fn10616(m, H, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		o = k
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	if u(t) < 256 {
		goto d
	}
	w = i(u(t)>>6) & 67108860
	if w == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+20))
	x = L << 2
	N = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d+x, N+x, w)
d:
	e = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	if u(O-l) < 1024 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = l + 1024
	n = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f<<2)), 0, 4))) = n
	if n == 0 {
		o = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = d
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R + 256
	S = i(*B(p.Add(a, v(u(l0))+24)))
	T = S + 1
	*B(p.Add(a, v(u(l0))+24)) = b(T)
	goto c
g:
	E = Fn52150(m, c, 1024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto h
i:
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G + 256
	goto c
j:
	P = Fn52150(m, e, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto k
}
func Fn12954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn12955(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn12966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn12967(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn13036(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, y, z, A, C, f, r, c, D, g, E, F, h, G, k, H i
	var J, s, d, K, t, w, L, x, N, e, O, l, P, Q, n, R i
	var S, T, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = Fn13794(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = i(u(A)>>8) + C
	r = *I(p.Add(a, v(u(l0))+16))
	if u(r) <= u(f) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(D-g) < 1024 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = g + 1024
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
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = i(*B(p.Add(a, v(u(l0))+24)))
	s = i(j(k<<(uint(J)%32)) + j(r))
	d = Fn13795(m, H, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		o = k
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	if u(t) < 256 {
		goto d
	}
	w = i(u(t)>>6) & 67108860
	if w == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+20))
	x = L << 2
	N = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d+x, N+x, w)
d:
	e = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	if u(O-l) < 1024 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = l + 1024
	n = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f<<2)), 0, 4))) = n
	if n == 0 {
		o = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = d
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R + 256
	S = i(*B(p.Add(a, v(u(l0))+24)))
	T = S + 1
	*B(p.Add(a, v(u(l0))+24)) = b(T)
	goto c
g:
	E = Fn52150(m, c, 1024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto h
i:
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G + 256
	goto c
j:
	P = Fn52150(m, e, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto k
}
func Fn13067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, z, c, A, C, D, E, F, G, H, K, L, N, O, P, h i
	var Q, R, n, S, o, d, e, k, T, U, q, r, s, V, W, X i
	var Y, t, Z, w, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, x, ak i
	var f, al, y, am, g i
	var an j
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if D != H {
		g = l
		goto b
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 196, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		g = l
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	if l2 == 0 {
		goto e
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 144, 4)))
	n = m.T0[R].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	o = l0 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if u(d) < u(e) {
		goto f
	}
	k = e
g:
	if k != 0 {
		goto h
	}
	s = e - d
i:
	f = base.B2i32(s == 0)
d:
	al = i(*B(p.Add(a, v(u(c))+28)))
	if al != 1 {
		g = f
		goto b
	}
	y = 0
	*I(p.Add(a, v(u(c))+24)) = y
	*B(p.Add(a, v(u(c))+28)) = b(y)
	am = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, am)
	a = m.M
	g = f
b:
	m.G0 = c + 32
	return g
a:
	return 0
j:
	f = base.B2i32(ag == 0)
	goto d
c:
	ai = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aj != 1 {
		goto k
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	ak = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ak)
	a = m.M
k:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if V != W {
		f = h
		goto d
	}
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	t = m.T0[Y].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+44))
	aa = *I(p.Add(a, v(u(l0))+24))
	ab = *I(p.Add(a, v(u(l0))+28))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i, i) i)(m, w, aa, ab, ac, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	goto j
h:
	T = *I(p.Add(a, u(o)))
	U = *I(p.Add(a, u(n)))
	q = Fn9463(m, T, U, k)
	a = m.M
	if q != 0 {
		goto l
	}
	r = e - d
m:
	s = r
	goto i
f:
	k = d
	goto g
l:
	r = q
	goto m
}
func Fn14613(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, A, f, C, r, D, d, s, g, c, E, F, t, G, H i
	var K, L, N, h, O, P, Q, R, S, T, k, U, V, e, W, X i
	var Y, Z, aa, ab, ac, w, ad, x, y, z, l, n i
	var ae j
	o = -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q == A {
		n = o
		goto a
	}
	f = q
f:
	C = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+36)) = f + C
	r = *I(p.Add(a, v(u(l0))+20))
	if r == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(l0))+16))
	d = f
	s = r << 2
	g = D
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if E != 1 {
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 1))))
	if F != 1 {
		goto b
	}
	t = d + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if G == 0 {
		goto i
	}
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(H)
	K = i(*B(p.Add(a, v(u(c))+1689)))
	L = K | 32
	*B(p.Add(a, v(u(c))+1689)) = b(L)
	N = *I(p.Add(a, u(c)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 356, 4)))
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, O, i(255), h)
c:
	P = *I(p.Add(a, v(u(c))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 280, 4)))
	x = t + Q
j:
	y = s + -4
	if y != 0 {
		d = x
		s = y
		g = g + 4
		goto h
	}
g:
	z = 0
	l = *I(p.Add(a, v(u(l0))+32))
	if l == z {
		n = z
		goto a
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l))) = ae + 1
	return 0
a:
	return n
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	e = Fn14705(m, U, V, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	if e != 0 {
		goto l
	}
	X = *I(p.Add(a, v(u(c))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 280, 4)))
	x = k + Y
	goto j
b:
	k = d
	goto d
i:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(R)
	S = i(*B(p.Add(a, v(u(c))+1689)))
	T = S & 223
	*B(p.Add(a, v(u(c))+1689)) = b(T)
	k = t
	goto d
l:
	if e == 134 {
		goto e
	}
	if e != 120 {
		goto m
	}
	Z = i(*B(p.Add(a, v(u(l0))+44)))
	if Z != 0 {
		goto e
	}
m:
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = Fn14609(m, aa, c, e)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return ab
	}
k:
	return 0
e:
	w = *I(p.Add(a, v(u(l0))+36))
	ad = *I(p.Add(a, v(u(l0))+40))
	if w != ad {
		f = w
		goto f
	}
	n = o
	goto a
}
func Fn15008(m *base.Module, l0 int32, l1 int32) int32 {
	var C u
	a := m.M
	var D, e, q, E, F, r, G, c, H, K, L, s, g, N, O, h i
	var d, P, Q, R, S, T, t, U, W, X, k, Y, w, Z, aa, ab i
	var ac, ad, ae i
	var af, l, n, x, y, f, o, z, A j
	_, _, _ = S, W, X
	D = m.G0
	e = D - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	q = Fn15009(m, l0, l1, e+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if F != 0 {
		goto d
	}
	r = 0
	G = *I(p.Add(a, v(u(e))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	K = *I(p.Add(a, u(l1)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(H+K<<3)), 112, 8)))
	if af != 0 {
		g = r
		goto f
	}
	L = *I(p.Add(a, v(u(c))+524))
	s = L + -1
	*I(p.Add(a, v(u(c))+524)) = s
	g = base.B2i32(s == 0)
f:
	N = *I(p.Add(a, v(u(c))+492))
	if N != 0 {
		h = r
		goto g
	}
	O = *I(p.Add(a, v(u(c))+504))
	h = base.B2i32(O == 0)
g:
	if (h|g)&1 == 0 {
		goto e
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(528), 8)))))
	if h != 0 {
		goto h
	}
	n = l
i:
	if g != 0 {
		goto j
	}
	x = n
k:
	y = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, c, i(528), 8))), base.Ui64(l), base.Ui64(x)))
	if l == y {
		goto e
	}
	f = y
l:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	if h != 0 {
		goto m
	}
	o = f
n:
	if g != 0 {
		goto o
	}
	z = o
p:
	A = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, c, i(528), 8))), base.Ui64(f), base.Ui64(z)))
	if A != f {
		f = A
		goto l
	}
e:
	d = c + 396
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if P != 1 {
		goto q
	}
	Q = 0
	*B(p.Add(a, v(u(d))+80)) = b(Q)
	R = *I(p.Add(a, v(u(d))+76))
	if R != 0 {
		goto b
	}
c:
	X = Fn9550(m, d)
	a = m.M
	k = *I(p.Add(a, v(u(e))+12))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 33, 1))))
	if Y != 1 {
		goto r
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, w, l1+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4))) = 0
	ac = *I(p.Add(a, u(k)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	return q
a:
	return 0
h:
	n = l & -1152921504606846977
	goto i
j:
	x = n & -2305843009213693953
	goto k
m:
	o = f & -1152921504606846977
	goto n
o:
	z = o & -2305843009213693953
	goto p
b:
	W = Fn9517(m, c+420)
	a = m.M
	goto c
q:
	S = Fn9546(m, d)
	a = m.M
	T = *I(p.Add(a, v(u(d))+72))
	t = T + -1
	*I(p.Add(a, v(u(d))+72)) = t
	if t != 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(d))+76))
	if U == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn15208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, h, c, e, g, d, o, j, q, k, r, s, l, t, w i
	var A, n, x, y, B, C, z, D, E i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = *I(p.Add(a, u(b)))
	e = h - c
	g = e >> 2
	if u(f) < u(g) {
		z = c
		goto c
	}
	d = f + 1
	if u(d) <= u(g) {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = d - g
	if u((o-h)>>2) < u(j) {
		goto e
	}
	q = (f<<2-e)&-4 + 4
	if q == 0 {
		goto f
	}
	base.MemoryFill(m, h, i(0), q)
f:
	*I(p.Add(a, v(u(b))+4)) = h + j<<2
a:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	z = C
c:
	return z + f<<2
g:
	Fn9770(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn15201(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u(g) <= u(d) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = c + d<<2
	goto a
e:
	if 1073741824 <= u(d) {
		goto h
	}
	k = o - c
	r = k >> 1
	if u(d) < u(r) {
		goto i
	}
	s = d
j:
	if u(k) < 2147483644 {
		goto k
	}
	l = 1073741823
l:
	if 1073741824 <= u(l) {
		goto g
	}
	t = l << 2
	w = Fn9012(m, t)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = w + e
	x = (f<<2-e)&-4 + 4
	if x == 0 {
		goto m
	}
	base.MemoryFill(m, n, i(0), x)
m:
	y = n - g<<2
	if e == 0 {
		goto n
	}
	base.MemoryCopy(m, y, c, e)
n:
	*I(p.Add(a, v(u(b))+8)) = w + t
	*I(p.Add(a, v(u(b))+4)) = n + j<<2
	*I(p.Add(a, u(b))) = y
	if c == 0 {
		goto a
	}
	Fn9018(m, c, k)
	a = m.M
	goto a
i:
	s = r
	goto j
k:
	l = s
	goto l
b:
	return 0
}
func Fn15646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, o, d, c, w, x, e, f, y, q, r, g, z, h, A i
	var B, C, D, E, F, k i
	var l, n, s, G, H, K, L j
	t = m.G0
	b = t - 96
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4)))
	d = *I(p.Add(a, v(u(l0))+836))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = n
	if d == o {
		f = d
		goto b
	}
	c = d
e:
	w = Fn15295(m, c, b+72)
	a = m.M
	if w == 0 {
		goto f
	}
	x = Fn15295(m, c+8, b+80)
	a = m.M
	if x != 0 {
		f = c
		goto b
	}
f:
	e = c + 16
	if e != o {
		c = e
		goto e
	}
	f = e
b:
	y = *I(p.Add(a, v(u(l0))+840))
	if f != y {
		k = 0
		goto c
	}
	s = 32
	q = base.I32_wrap_i64(j(v(n) >> (uint(s) % 64)))
	r = base.I32_wrap_i64(j(v(l) >> (uint(s) % 64)))
	g = Fn52209(m, 0, base.I32_wrap_i64(l), 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = Fn52209(m, 0, base.I32_wrap_i64(n), 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+52)) = r
	*I(p.Add(a, v(u(b))+48)) = g
	*I(p.Add(a, v(u(b))+44)) = q
	*I(p.Add(a, v(u(b))+40)) = h
	*I(p.Add(a, v(u(b))+64)) = l0 + 100
	B = *I(p.Add(a, v(u(l0))+196))
	*I(p.Add(a, v(u(b))+68)) = B
	*I(p.Add(a, v(u(b))+56)) = l0 + 564
	C = *I(p.Add(a, v(u(l0))+820))
	*I(p.Add(a, v(u(b))+60)) = C
	G = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = G
	H = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = H
	K = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+32)) = K
	L = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = L
	D = Fn15247(m, b+32, b+24, b+16, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	Fn9058(m, g)
	a = m.M
	Fn9058(m, h)
	a = m.M
	k = 1045
c:
	m.G0 = b + 96
	return k
a:
	return 0
d:
	*I(p.Add(a, v(u(b))+84)) = q
	*I(p.Add(a, v(u(b))+80)) = h
	*I(p.Add(a, v(u(b))+76)) = r
	*I(p.Add(a, v(u(b))+72)) = g
	Fn15647(m, l0+836, b+72)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	goto c
}
func Fn15717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, f, O, P, g, Q, z, R, h, T, n, b, U, k, V i
	var o, W, l, q, r, s, t, A, C, D, E, F, w, X, c, Y i
	var G, Z, x, aa, ab, ac, ad, ae, af, ag, ah, ai, H, J, d, aj i
	var K, ak, al, am, y, L, an i
	var ao j
	_, _ = Q, V
	N = m.G0
	e = N - 16
	m.G0 = e
	f = Fn15676(m, l1, l0+104)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	Q = base.B2i32(g < 0)
	if g < 0 {
		goto f
	}
	z = l0 + 132
g:
	R = *I(p.Add(a, v(u(l0))+136))
	if g < 0 {
		goto h
	}
	h = g
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	n = T + 8
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b != 0 {
		goto j
	}
	L = -1
k:
	*I(p.Add(a, v(u(l0))+88)) = 3
	an = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, v(u(l0))+92)) = an & L
	m.G0 = e + 16
	return
a:
	return
f:
	z = P
	goto g
h:
	h = R
	goto i
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	c = Fn9646(m, e+4, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(f))+4))
	if G == 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+84))
	x = Fn15680(m, G, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	if x == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	*I(p.Add(a, v(u(x))+20)) = af & (Z ^ -1)
c:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
n:
	H = *I(p.Add(a, v(u(f))+4))
	if H == 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if J == 0 {
		goto d
	}
	d = J
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	K = aj & -1
	*I(p.Add(a, v(u(d))+20)) = K
	if K != 0 {
		goto p
	}
	ak = *I(p.Add(a, v(u(f))+4))
	al = Fn15686(m, ak, d)
	a = m.M
	y = al
q:
	if y != 0 {
		d = y
		goto o
	}
d:
	L = X ^ -1
	goto k
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	V = base.B2i32(k < 0)
	if k < 0 {
		goto r
	}
	o = b + 8
s:
	W = *I(p.Add(a, v(u(b))+12))
	if k < 0 {
		goto t
	}
	l = k
u:
	if u(l) < u(h) {
		goto v
	}
	q = h
w:
	r = 0
	if q == r {
		w = r
		goto e
	}
	s = z
	t = o
	A = q
x:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if C != D {
		goto y
	}
	E = 1
	F = A + -1
	if F != 0 {
		s = s + E
		t = t + E
		A = F
		goto x
	}
	w = r
e:
	if h != l {
		n = b
		goto b
	}
	if w != 0 {
		n = b
		goto b
	}
	goto l
r:
	o = U
	goto s
t:
	l = W
	goto u
v:
	q = l
	goto w
y:
	w = C - D
	goto e
m:
	ab = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ac {
		goto z
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
p:
	am = *I(p.Add(a, u(d)))
	y = am
	goto q
}
func Fn15915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var C, a, h, s, e, t, u, f, j, v, k, w, x, b, c, l i
	var y, n, z, A, o, g, q, r, B, d i
	C = m.G0
	a = C - 240
	m.G0 = a
	h = l1 - l0
	s = 232
	e = base.I32_div_s(h, s)
	t = l2 - l1
	u = base.I32_div_s(t, s)
	if e == u {
		goto b
	}
	j = u
	k = e
	f = j
	v = k
c:
	w = base.I32_rem_s(v, f)
	if w != 0 {
		j = w
		k = f
		f = j
		v = k
		goto c
	}
	x = l0 + f*232
d:
	b = x + -232
	base.MemoryCopy(m, a+8, b, i(232))
	l = b + h
	n = b
	c = l
	y = n
e:
	base.MemoryCopy(m, y, c, i(232))
	z = 232
	A = base.I32_div_s(l2-c, z)
	if e < A {
		goto f
	}
	o = l0 + (e-A)*z
g:
	if o != b {
		l = o
		n = c
		c = l
		y = n
		goto e
	}
	base.MemoryCopy(m, c, a+8, i(232))
	if b != l0 {
		x = b
		goto d
	}
	d = l0 + t
a:
	m.G0 = a + 240
	return d
b:
	if l0 == l1 {
		d = l1
		goto a
	}
	if l1 == l2 {
		d = l1
		goto a
	}
	g = 0
h:
	q = l0 + g
	base.MemoryCopy(m, a+8, q, i(232))
	r = l1 + g
	base.MemoryCopy(m, q, r, i(232))
	base.MemoryCopy(m, r, a+8, i(232))
	if q+232 == l1 {
		d = l1
		goto a
	}
	B = 232
	if r+B != l2 {
		g = g + B
		goto h
	}
	d = l1
	goto a
f:
	o = c + h
	goto g
}
func Fn15940(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn16135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, c, k, x, y, z, A, C, d, e, l, n, f, o, D i
	var E, F, q, r, g, h, G, H, J, s, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z i
	var aa j
	_ = O
	t = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(t)
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = l0
	k = Fn15792(m, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = *I(p.Add(a, u(l1)))
	A = Fn15790(m, y, z, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 228, 4)))
	if e == d {
		g = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == n {
		g = d
		goto b
	}
	f = l
	o = 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 1))))
	q = o | F
	r = f + 4
	if r != n {
		f = r
		o = q
		goto e
	}
	g = q
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, u(l1)))
	J = Fn9471(m, G, H)
	a = m.M
	if J != 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, s, K, h+564)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	V = g & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 868, 1))) = b(V)
d:
	W = i(*B(p.Add(a, v(u(c))+8)))
	if W != 1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	X = *I(p.Add(a, u(c)))
	Fn15035(m, X+776, c+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto h
	}
g:
	m.G0 = c + 16
	return k ^ 1
a:
	Q = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if R != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	S = *I(p.Add(a, u(c)))
	Fn15035(m, S+776, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
c:
	return 0
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16163(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn16164(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn16241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, C, b, D, E, e, s, F, t, f, G, g, w, c, h, x i
	var j, k, y, z, d, H, J, l, n, A, o, q, K, L, B, N i
	var O i
	r = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if E < r {
		goto c
	}
	e = l1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	s = 0
	if e == s {
		t = s
		goto e
	}
	F = Fn9478(m, e)
	a = m.M
	t = F
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t
	f = Fn26321(m, 0, b+8, 7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		B = r
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(w) <= u(g) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = f
	q = g + 4
b:
	*I(p.Add(a, v(u(l0))+40)) = q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	B = L
f:
	m.G0 = b + 16
	return B
c:
	e = D
	goto d
h:
	Fn9770(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn16242(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	c = *I(p.Add(a, v(u(l0))+36))
	h = g - c
	x = h >> 2
	j = x + 1
	if 1073741824 <= u(j) {
		goto i
	}
	k = w - c
	y = k >> 1
	if u(j) < u(y) {
		goto j
	}
	z = j
k:
	if u(k) < 2147483644 {
		goto l
	}
	d = 1073741823
m:
	if d != 0 {
		goto n
	}
	l = 0
o:
	n = l + h
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	A = n - x<<2
	if h == 0 {
		goto p
	}
	base.MemoryCopy(m, A, c, h)
p:
	*I(p.Add(a, v(u(l0))+44)) = l + d<<2
	o = n + 4
	*I(p.Add(a, v(u(l0))+40)) = o
	*I(p.Add(a, v(u(l0))+36)) = A
	if c == 0 {
		q = o
		goto b
	}
	Fn9018(m, c, k)
	a = m.M
	q = o
	goto b
n:
	if 1073741824 <= u(d) {
		goto h
	}
	H = Fn9012(m, d<<2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = H
	goto o
j:
	z = y
	goto k
l:
	d = z
	goto m
}
func Fn16395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, A, C, l, D, n, E, o, F, d, e, f, q, g, r i
	var s, G, K, t, L, w, h, N, O, x, P, Q, R, T, U, V i
	var W, y i
	var X j
	_ = Q
	c = 0
	z = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = -1
	*B(p.Add(a, v(u(l0))+24)) = b(c)
	*I(p.Add(a, v(u(l0))+20)) = l2
	*I(p.Add(a, u(l0))) = 9975824
	*I(p.Add(a, v(u(l0))+4)) = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if A != 3 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if C == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 6944, 4)))
	if l == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = l
c:
	D = 1
	*B(p.Add(a, v(u(l0))+24)) = b(D)
	*I(p.Add(a, v(u(l2))+v(k[9]))) = l0
	n = *I(p.Add(a, v(u(l1))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 372, 4)))
	if o == 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	d = 0
d:
	e = F + d*112
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if f == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	g = q
	r = f
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if G != 3 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	if K != 0 {
		goto g
	}
f:
	t = r + -1
	if t == 0 {
		goto b
	}
	g = g + 24
	r = t
	goto e
a:
	return l0
b:
	y = d + 1
	if y != o {
		d = y
		goto d
	}
	goto a
g:
	L = i(*H(p.Add(a, v(u(l1))+104)))
	w = f
	h = q
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 104, 2))))
	if O == L&65535 {
		goto i
	}
	x = w + -1
	if x == 0 {
		goto b
	}
	w = x
	h = h + 24
	goto h
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	Q = Fn7951(m, l0+8, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto a
	}
	T = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, V, W&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	return 0
}
func Fn16477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, n, o, q, r, c, h, s, k, t, w, x, d, y, e, z i
	var A, B, b, C, D, E, F, f, l, G, H, K, L i
	var N j
	_ = K
	g = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, u(l0))) = 9976572
	*I(p.Add(a, v(u(l0))+4)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = Fn16478(m, n, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = l5
	*I(p.Add(a, v(u(l0))+12)) = o
	r = m.G1
	c = 0
b:
	if l5 <= c {
		goto c
	}
	h = c << 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4+h)), 0, 4)))
	k = Fn13873(m, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+h)), 0, 4))) = k
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(y-e) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
e:
	if b != 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 256, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 0
g:
	c = c + 1
	goto b
a:
	F = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = 0
	*I(p.Add(a, v(u(l0))+8)) = l
	if f == l {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
i:
	return 0
c:
	return l0
d:
	z = Fn52150(m, d, 8)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		b = z
		goto e
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 256, 4)))
	*I(p.Add(a, v(u(l3))+256)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 260, 4)))
	*I(p.Add(a, v(u(l3))+260)) = E + 1
	goto g
}
func Fn18113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, O i
	var b, P, n, o, f, B, q, r, C, Q, D, E, F, R, S, T i
	var G, s, t, U, V, g, W i
	var X j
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = W
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn18112(m, h+12, l, i(u(l)>>2), O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = Q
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
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, U-t)
	a = m.M
k:
	V = *I(p.Add(a, v(u(l0))+8))
	g = V
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn18118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, O i
	var b, P, n, o, f, B, q, r, C, Q, D, E, F, R, S, T i
	var G, s, t, U, V, g, W i
	var X j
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = W
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn18112(m, h+12, l, i(u(l)>>2), O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = Q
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
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, U-t)
	a = m.M
k:
	V = *I(p.Add(a, v(u(l0))+8))
	g = V
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn18241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, E, F, f, G, J, K, g, L, N, O, P, k, Q, R, l i
	var S, T, U, V, n, W, X, Y, Z, aa, ab, o, ac, ad, ae, af i
	var ag, q, ah, ai, aj, ak, al, am, an, r, ao, ap, s, aq, e, ar i
	var as, at, au, av, aw, t, ax, ay, az, w, x, c i
	var aA, y, z, A, C, D j
	d = 1
	E = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = d
		goto b
	}
	f = 1
	G = Fn12006(m, l0, l1, 0, -1, f, 15)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		c = f
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = l0 + 44
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 1
	Q = Fn13022(m, g, O, K, k, 11, k, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		c = 1
		goto b
	}
	l = 1
	S = *I(p.Add(a, v(u(l0))+116))
	T = Fn11992(m, l1, g, S+8, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = l
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	aA = m.T0[X].(func(*base.Module, i) j)(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if aA != 0 {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1022, 1))))
	if aa&2 == 0 {
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 196, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
e:
	ag = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 132, 4)))
	y = m.T0[ai].(func(*base.Module, i) j)(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+116))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 106, 1))))
	if am != 0 {
		goto c
	}
	z = 2147483647
	if v(y) < v(z) {
		goto f
	}
	A = z
g:
	an = *I(p.Add(a, v(u(l0))+44))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 88, 4)))
	C = A * base.I64_extend_i32_u(r)
	if v(C) < 16777217 {
		D = C
		goto h
	}
	ao = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ao)
	D = 16777216
h:
	ap = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ap)
	s = base.I32_wrap_i64(D)
	aq = base.I32_rem_u_s(s, r)
	e = s - aq
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto i
	}
	ar = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ar)
d:
	au = i(*B(p.Add(a, v(u(l0))+105)))
	if au != 0 {
		t = 1
		goto j
	}
	av = *I(p.Add(a, v(u(l0))+80))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	t = base.B2i32(u(aw) < u(av))
j:
	*B(p.Add(a, v(u(l0))+105)) = b(t)
k:
	c = 0
b:
	return c
a:
	return 0
c:
	ax = 287
	*H(p.Add(a, v(u(l0))+104)) = h(ax)
	ay = *I(p.Add(a, v(u(l0))+44))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 88, 4)))
	w = az << 24
	*I(p.Add(a, v(u(l0))+80)) = w
	if w != 0 {
		goto l
	}
	x = 15
m:
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	goto k
f:
	A = y
	goto g
i:
	if !(16777215 < u(e)) {
		as = 250
		*B(p.Add(a, v(u(l0))+98)) = b(as)
		goto d
	}
	at = 251
	*B(p.Add(a, v(u(l0))+98)) = b(at)
	goto d
l:
	x = -5
	goto m
}
func Fn18244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, E, F, f, G, J, K, g, L, N, O, P, k, Q, R, l i
	var S, T, U, V, n, W, X, Y, Z, aa, ab, o, ac, ad, ae, af i
	var ag, q, ah, ai, aj, ak, al, am, an, r, ao, ap, s, aq, e, ar i
	var as, at, au, av, aw, t, ax, ay, az, w, x, c i
	var aA, y, z, A, C, D j
	d = 1
	E = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = d
		goto b
	}
	f = 1
	G = Fn12006(m, l0, l1, 0, -1, f, 15)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		c = f
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = l0 + 44
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 1
	Q = Fn13022(m, g, O, K, k, 11, k, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		c = 1
		goto b
	}
	l = 1
	S = *I(p.Add(a, v(u(l0))+116))
	T = Fn11992(m, l1, g, S+8, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = l
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	aA = m.T0[X].(func(*base.Module, i) j)(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if aA != 0 {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1022, 1))))
	if aa&2 == 0 {
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 196, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
e:
	ag = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 132, 4)))
	y = m.T0[ai].(func(*base.Module, i) j)(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+116))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 106, 1))))
	if am != 0 {
		goto c
	}
	z = 2147483647
	if v(y) < v(z) {
		goto f
	}
	A = z
g:
	an = *I(p.Add(a, v(u(l0))+44))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 88, 4)))
	C = A * base.I64_extend_i32_u(r)
	if v(C) < 16777217 {
		D = C
		goto h
	}
	ao = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ao)
	D = 16777216
h:
	ap = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ap)
	s = base.I32_wrap_i64(D)
	aq = base.I32_rem_u_s(s, r)
	e = s - aq
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto i
	}
	ar = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ar)
d:
	au = i(*B(p.Add(a, v(u(l0))+105)))
	if au != 0 {
		t = 1
		goto j
	}
	av = *I(p.Add(a, v(u(l0))+80))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	t = base.B2i32(u(aw) < u(av))
j:
	*B(p.Add(a, v(u(l0))+105)) = b(t)
k:
	c = 0
b:
	return c
a:
	return 0
c:
	ax = 287
	*H(p.Add(a, v(u(l0))+104)) = h(ax)
	ay = *I(p.Add(a, v(u(l0))+44))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 88, 4)))
	w = az << 24
	*I(p.Add(a, v(u(l0))+80)) = w
	if w != 0 {
		goto l
	}
	x = 15
m:
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	goto k
f:
	A = y
	goto g
i:
	if !(16777215 < u(e)) {
		as = 250
		*B(p.Add(a, v(u(l0))+98)) = b(as)
		goto d
	}
	at = 251
	*B(p.Add(a, v(u(l0))+98)) = b(at)
	goto d
l:
	x = -5
	goto m
}
func Fn19055(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var w, b, x, y, l, z, A, C, n, E, F, G, H, g, K, o i
	var L, N, f, O, q, P, r, Q, R, T, U, V, W, X, Y, Z i
	var h, k, s, t, e, c d
	var aa, ab, ac j
	_, _ = O, Q
	w = m.G0
	b = w - 32
	m.G0 = b
	h = d(1)
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if j(v(aa)>>(uint(base.I64_extend_i32_u(l2))%64))&1 == 0 {
		c = h
		goto a
	}
	x = *I(p.Add(a, v(u(l1))+24))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 160, 4)))
	l = y + l2*112
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1394, 1))))
	if C&1 != 0 {
		goto c
	}
	n = 4
d:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))))
	if E&1 == 0 {
		c = h
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if F != 1 {
		c = h
		goto a
	}
	k = d(1)
	G = *I(p.Add(a, v(u(l1))+24))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 8)))
	s = base.F64_convert_i64_u(ab)
	if base.F64_gt(s, k) != 0 {
		goto e
	}
	t = k
f:
	e = base.F64_div(k, t)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if g == 0 {
		c = e
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if K == 0 {
		c = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	if o == 0 {
		c = e
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	Fn18676(m, b+20, 1570746, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	O = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	q = b + 20
h:
	P = *I(p.Add(a, v(u(b))+24))
	if f < 0 {
		goto i
	}
	r = f
j:
	Q = Fn9639(m, o+56, q, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	X = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < X {
		c = e
		goto a
	}
	Y = *I(p.Add(a, v(u(b))+20))
	Z = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
	c = e
a:
	m.G0 = b + 32
	return c
c:
	n = 8
	goto d
e:
	t = s
	goto f
b:
	return d(0)
k:
	T = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < U {
		goto l
	}
	V = *I(p.Add(a, v(u(b))+20))
	W = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, V, W&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
g:
	q = N
	goto h
i:
	r = P
	goto j
}
func Fn19393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, x, y, k, z, f, A, l, C, n, D, o, c, q, r, E i
	var F, G, K, L, N, O, P, s, Q, t, R i
	var d, w, g, S j
	e = 0
	x = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	y = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = k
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
		l = f
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = w
	C = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = D
	*I(p.Add(a, v(u(n))+8)) = l0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = g
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	c = 0
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+112)) = c
	q = 10
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+80)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+244)) = c
	*J(p.Add(a, v(u(l0))+200)) = g
	*I(p.Add(a, u(l0))) = 9797840
	*B(p.Add(a, v(u(l0))+208)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = -2
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = g
	r = l0 + 160
	base.MemoryCopy(m, r, l1, i(40))
	E = 0
	*B(p.Add(a, v(u(l0))+248)) = b(E)
	F = *I(p.Add(a, v(u(l0))+160))
	G = *I(p.Add(a, v(u(l0))+164))
	K = *I(p.Add(a, v(u(l0))+168))
	*J(p.Add(a, v(u(l0))+200)) = base.I64_extend_i32_u((F*13+G)<<5|K) << 41
	L = Fn65686(m, r, l0+208, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		O = i(m.ExcTag)
		S = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = x
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if P != 1 {
		} else {
			s = 0
			*I(p.Add(a, v(u(l0))+36)) = s
			*B(p.Add(a, v(u(l0))+40)) = b(s)
			Q = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, Q)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(O)
			m.ExcVals[0] = v(S)
			m.ExcPending = 1
		}
		return 0
	}
	t = 10
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	*I(p.Add(a, v(u(l0))+244)) = L
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	R = 1
	*H(p.Add(a, v(u(l0))+103)) = h(R)
	*I(p.Add(a, v(u(l0))+80)) = t
	return l0
}
func Fn20578(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var c, e, f, g, h, j, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, E, F, G, H, J, K, L, N, O, P, Q, R i
	var b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		b = c
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		b = c
		goto c
	}
	if base.F64_le(l2, d(0)) != 0 {
		b = 3
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, 16043876, 768350, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l2
b:
	b = 0
c:
	return b
d:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, k[10]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, 16043876, 768424, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = l2
	goto b
a:
	return 0
e:
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, k[10]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, 16043876, 768368, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = l2
		goto b
	}
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, k[10]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	E = m.T0[C].(func(*base.Module, i, i, i) i)(m, 16043876, 768300, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = l2
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, k[10]))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, 16043876, 768397, G)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = l2
		goto b
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, k[10]))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, 16043876, 768326, N)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		b = 1
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = l2
	goto b
}
func Fn20733(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, y, z, A, C, f, r, c, D, g, E, F, h, G, k, H i
	var J, s, d, K, t, w, L, x, N, e, O, l, P, Q, n, R i
	var S, T, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = Fn21303(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = i(u(A)>>8) + C
	r = *I(p.Add(a, v(u(l0))+16))
	if u(r) <= u(f) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(D-g) < 1024 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = g + 1024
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
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = i(*B(p.Add(a, v(u(l0))+24)))
	s = i(j(k<<(uint(J)%32)) + j(r))
	d = Fn21304(m, H, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		o = k
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	if u(t) < 256 {
		goto d
	}
	w = i(u(t)>>6) & 67108860
	if w == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+20))
	x = L << 2
	N = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d+x, N+x, w)
d:
	e = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	if u(O-l) < 1024 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = l + 1024
	n = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f<<2)), 0, 4))) = n
	if n == 0 {
		o = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = d
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R + 256
	S = i(*B(p.Add(a, v(u(l0))+24)))
	T = S + 1
	*B(p.Add(a, v(u(l0))+24)) = b(T)
	goto c
g:
	E = Fn52150(m, c, 1024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto h
i:
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G + 256
	goto c
j:
	P = Fn52150(m, e, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto k
}
func Fn20746(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, y, z, A, C, f, r, c, D, g, E, F, h, G, k, H i
	var J, s, d, K, t, w, L, x, N, e, O, l, P, Q, n, R i
	var S, T, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = Fn20758(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = i(u(A)>>8) + C
	r = *I(p.Add(a, v(u(l0))+16))
	if u(r) <= u(f) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(D-g) < 1024 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = g + 1024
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
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = i(*B(p.Add(a, v(u(l0))+24)))
	s = i(j(k<<(uint(J)%32)) + j(r))
	d = Fn20704(m, H, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		o = k
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	if u(t) < 256 {
		goto d
	}
	w = i(u(t)>>6) & 67108860
	if w == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+20))
	x = L << 2
	N = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d+x, N+x, w)
d:
	e = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	if u(O-l) < 1024 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = l + 1024
	n = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f<<2)), 0, 4))) = n
	if n == 0 {
		o = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = d
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R + 256
	S = i(*B(p.Add(a, v(u(l0))+24)))
	T = S + 1
	*B(p.Add(a, v(u(l0))+24)) = b(T)
	goto c
g:
	E = Fn52150(m, c, 1024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto h
i:
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G + 256
	goto c
j:
	P = Fn52150(m, e, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto k
}
func Fn21305(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, y, z, A, C, f, r, c, D, g, E, F, h, G, k, H i
	var J, s, d, K, t, w, L, x, N, e, O, l, P, Q, n, R i
	var S, T, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = Fn21306(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = i(u(A)>>8) + C
	r = *I(p.Add(a, v(u(l0))+16))
	if u(r) <= u(f) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(D-g) < 1024 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = g + 1024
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
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = i(*B(p.Add(a, v(u(l0))+24)))
	s = i(j(k<<(uint(J)%32)) + j(r))
	d = Fn21307(m, H, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		o = k
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	if u(t) < 256 {
		goto d
	}
	w = i(u(t)>>6) & 67108860
	if w == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+20))
	x = L << 2
	N = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d+x, N+x, w)
d:
	e = *I(p.Add(a, v(u(l0))+28))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	if u(O-l) < 1024 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = l + 1024
	n = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f<<2)), 0, 4))) = n
	if n == 0 {
		o = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = d
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R + 256
	S = i(*B(p.Add(a, v(u(l0))+24)))
	T = S + 1
	*B(p.Add(a, v(u(l0))+24)) = b(T)
	goto c
g:
	E = Fn52150(m, c, 1024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto h
i:
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G + 256
	goto c
j:
	P = Fn52150(m, e, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto k
}
func Fn21342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, d, c, C, D, t, l, w, f, E, x, n, o, g, y i
	var q, F, h, G, r, H, J, K, s, z, L, N, e, O, P, Q i
	var R, S, T, U, V, j i
	k = 0
	A = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	if c == k {
		j = k
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if C&32 != 0 {
		j = k
		goto b
	}
	D = *I(p.Add(a, v(u(d))+408))
	if D == 14814388 {
		goto d
	}
	t = 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	w = l1 - l
	f = Fn13858(m, l0+t, w+t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	x = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 5522771
	n = l - l1
	o = l
	g = f + x
e:
	if n == 0 {
		goto f
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
	q = 1
	if y != 0 {
		n = n + q
		o = o + q
		g = g + q
		goto e
	}
g:
	h = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	r = *I(p.Add(a, v(u(h))+4))
	if u(G-r) < 120 {
		goto h
	}
	*I(p.Add(a, v(u(h))+4)) = r + 120
	s = r
i:
	if s == 0 {
		goto c
	}
	z = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1108, 4)))
	e = Fn20721(m, s, L, N, d, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 1))) = b(P)
	*I(p.Add(a, v(u(e))+108)) = w + x
	*I(p.Add(a, v(u(e))+104)) = f
	*I(p.Add(a, u(e))) = 10275572
	Q = Fn23236(m, c, l0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		j = z
		goto b
	}
d:
	S = *I(p.Add(a, v(u(d))+980))
	T = Fn23229(m, c, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 980, 4))) = S
	j = 0
b:
	return j
c:
	return 1
a:
	return 0
f:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(F)
	goto g
h:
	H = Fn52150(m, h, 120)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		s = H
		goto i
	}
	m.ExcPending = 0
	m.G0 = A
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
func Fn21511(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, c, t, w, f, x, y, g, h, z, A, C, l, D, E i
	var F, d, G, H, J, K, L, n, N, O, P, Q, R, S, T, U i
	var V, W, o, X, q, Y, r, Z i
	var aa j
	e = 0
	s = m.G0
	c = s - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = c + 29
	t = Fn28764(m, c+12, 1522106, 23)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 842672
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 932, 4)))
	if g == 0 {
		d = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if h == 0 {
		d = f
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	C = *I(p.Add(a, k[11]))
	if C < z {
		goto c
	}
	l = 17821000
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+D<<2)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	d = F
b:
	G = Fn9478(m, d)
	a = m.M
	H = Fn28764(m, c+12, d, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn28764(m, c+12, 1230475, 43)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t|H|K != 0 {
		q = 1
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+12))
	S = *I(p.Add(a, v(u(c))+16))
	T = Fn21516(m, P+124, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = T
e:
	Y = i(*B(p.Add(a, v(u(c))+28)))
	if Y != 1 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	Z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Z)
	a = m.M
f:
	m.G0 = c + 112
	return q
a:
	V = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if W != 1 {
		goto g
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	X = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, X)
	a = m.M
g:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return 0
c:
	l = A
	goto d
}
func Fn22163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn22164(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn22168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn22164(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn22189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, r, s, g, t, w, x, e, y, h, z, A, C, D i
	var E, j, F, G, J, k, K, L, N, O, P, Q, R, d, f, l i
	var S, T, U, V, W, n, X, Y, c i
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	s = *I(p.Add(a, v(u(l0))+12))
	g = Fn26181(m, l1, l2, r, s, b+8, b+12, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 148, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(e)>>3))), 0, 1))))
	if i(u(y)>>(uint(e&7)%32))&1 != 0 {
		goto d
	}
	c = 178
a:
	m.G0 = b + 16
	return c
b:
	return 0
d:
	h = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, v(u(l0))+24))
	if h != z {
		*I(p.Add(a, v(u(l0))+28)) = l1
		c = 186
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = e
	if e != h {
		goto e
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, l0, e, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = D
c:
	f = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	if l == 0 {
		c = d
		goto a
	}
	S = *I(p.Add(a, v(u(f))+56))
	if l2 != S {
		c = d
		goto a
	}
	T = *I(p.Add(a, u(f)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 456, 4)))
	if U != 0 {
		c = d
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 344, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 2))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+i(u(n)>>3))), 0, 1))))
	if i(u(X)>>(uint(n&7)%32))&1 == 0 {
		c = d
		goto a
	}
	Fn22188(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = d
	goto a
e:
	j = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4)))
	*I(p.Add(a, v(u(j))+168)) = 0
	G = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	k = m.T0[J].(func(*base.Module, i, i, i) i)(m, l0, e, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 168, 4))) = F
	if k != 0 {
		d = k
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, l0, N, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = Q
	goto c
}
func Fn22514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, g, h, D, E, k, F, G, K, L, l, N, n, O, P, Q i
	var R, S, T, o, U, q, c, V, W, X, Y, Z, d, aa, r, s i
	var ab, t, e, ac, ad, w, x, ae, af, y, f, z, A, ag, ah i
	var ai j
	_, _, _ = Q, X, ag
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1698, 1))))
	if C != 0 {
		goto e
	}
	g = 1
	ai = *J(p.Add(a, v(u(l0))+104))
	if base.I32_wrap_i64(j(v(ai)>>(uint(base.I64_extend_i32_u(l2))%64)))&g != 0 {
		h = g
		goto f
	}
e:
	h = 0
f:
	Fn28122(m, l0, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 4)))
	if E != 0 {
		goto b
	}
	k = l3 & 8
	if l4 == 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+344))
	G = *I(p.Add(a, v(u(l0))+340))
	*I(p.Add(a, v(u(l0))+344)) = l5
	*I(p.Add(a, v(u(l0))+340)) = l5
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 468, 4)))
	l = m.T0[L].(func(*base.Module, i, i, i) i)(m, l1, l2, base.B2i32(k != 0))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l != 0 {
		z = l
		goto c
	}
	n = 0
	*I(p.Add(a, v(u(l1))+260)) = n
	*B(p.Add(a, v(u(l1))+177)) = b(n)
	*I(p.Add(a, v(u(l1))+288)) = 1
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 260, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l1, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+344)) = F
	*I(p.Add(a, v(u(l0))+340)) = G
b:
	c = 0
	V = *I(p.Add(a, v(u(l0))+160))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+l2*112)), 6, 1))))
	if W&8 == c {
		f = c
		goto d
	}
	X = Fn14790(m, l1, 52)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 444, 4)))
	if d == 64 {
		f = c
		goto d
	}
	aa = *I(p.Add(a, v(u(l0))+340))
	r = *I(p.Add(a, v(u(l0))+160))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+d*112)), 12, 4)))
	if s == 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r+d*112)), 52, 4)))
	t = s * 24
	e = ab + 16
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	w = ad + -1
	x = ac + i(u(w)>>3)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	af = i(j(ae) | j(i(1)<<(uint(w&7)%32)))
	*B(p.Add(a, u(x))) = b(af)
	y = t + -24
	if y != 0 {
		t = y
		e = e + 24
		goto i
	}
h:
	f = 0
d:
	return f
a:
	return 0
c:
	A = 0
	*I(p.Add(a, v(u(l1))+260)) = A
	*B(p.Add(a, v(u(l1))+177)) = b(A)
	ag = Fn25295(m, l0, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 1
g:
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 468, 4)))
	o = m.T0[T].(func(*base.Module, i, i, i) i)(m, l1, l2, base.B2i32(k != 0))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o != 0 {
		z = o
		goto c
	}
	q = 0
	*I(p.Add(a, v(u(l1))+260)) = q
	*B(p.Add(a, v(u(l1))+177)) = b(q)
	*I(p.Add(a, v(u(l1))+288)) = 1
	goto b
}
func Fn22652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	if l0 == l1 {
		return 1
	}
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 2 {
		goto b
	}
	if d != 2 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn22658(m, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return h
a:
	return c
b:
	c = base.B2i32(e == d)
	goto a
c:
	return 0
}
func Fn22658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, t, w, x, y, z, A, C, D, E, F, G, H, J i
	var K, d, h, e, o, L, N, O, f, j, q, P, Q, l, n, g i
	var R, S, b i
	if l0 == l1 {
		b = 1
		goto a
	}
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if r != s {
		b = c
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	y = i(*B(p.Add(a, u(l0))))
	z = i(*B(p.Add(a, u(l1))))
	A = Fn22637(m, t, w, x, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		b = c
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	G = i(*B(p.Add(a, v(u(l0))+1)))
	H = i(*B(p.Add(a, v(u(l1))+1)))
	J = Fn22637(m, D, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		b = c
		goto a
	}
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	if e == o {
		goto d
	}
	if h == o {
		b = d
		goto a
	}
	L = Fn22658(m, e, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = d
		goto a
	}
	O = *I(p.Add(a, k[12]))
	f = O
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == f {
		goto f
	}
	if j == f {
		b = d
		goto a
	}
	P = Fn22658(m, q, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto c
	}
	b = d
a:
	return b
b:
	return 0
d:
	if h != e {
		b = d
		goto a
	}
	f = e
	goto e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if l == n {
		goto g
	}
	g = 0
	if base.B2i32(l == g) == base.B2i32(n != g) {
		b = g
		goto a
	}
	R = Fn22652(m, l, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		b = g
		goto a
	}
g:
	b = 1
	goto a
f:
	if j != f {
		b = d
		goto a
	}
	goto c
	goto c
}
func Fn22952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, c, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, f, H, e i
	var J j
	g = m.G0
	b = g - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l1 != 0 {
		goto d
	}
	c = Fn9646(m, b+36, 9359917)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 825, 1))))
	if k&128 != 0 {
		goto e
	}
	Fn15659(m, b+34, d, 859149, 22)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 1))))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	f = 1
	if D&f == 0 {
		goto h
	}
b:
	e = 0
c:
	m.G0 = b + 48
	return e
h:
	*I(p.Add(a, v(u(b))+16)) = 859092
	Fn52178(m, 1227, 0, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = f
	goto c
d:
	Fn15659(m, b+36, d, 859149, 22)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if y != 1 {
		goto i
	}
	Fn15659(m, b+34, d, 858949, 26)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(b))+34)))
	if A != 0 {
		goto b
	}
i:
	*I(p.Add(a, u(b))) = 858922
	Fn52178(m, 3630, 0, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = 1
		goto c
	}
a:
	return 0
e:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto b
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
	goto b
f:
	n = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < o {
		goto j
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn23066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn23067(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn23074(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, f, l, n, z, o, A, C, D, E, F, G, H, g, K i
	var h, L, N, O, d, P, Q, R, S, T, U, q, c, V, W, r i
	var X, Y, k, Z, s, aa, t, w i
	var x j
	y = m.G0
	e = y - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	f = l1
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	n = Fn9478(m, l)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	o = Fn9478(m, z)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = Fn52155(m, A, l, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(f))+16))
	G = Fn52155(m, E, F, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, v(u(g))+4))
	if u(K-h) < 32 {
		goto d
	}
	*I(p.Add(a, v(u(g))+4)) = h + 32
	d = h
e:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(P)
	*I(p.Add(a, v(u(d))+12)) = o
	*I(p.Add(a, v(u(d))+8)) = G
	*I(p.Add(a, v(u(d))+4)) = n
	*I(p.Add(a, u(d))) = C
	*J(p.Add(a, v(u(d))+16)) = 0
	Fn23200(m, d, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	R = Fn23098(m, l0, 2, d, l0+6344, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = R
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	V = *I(p.Add(a, v(u(l0))+1024))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1096, 4)))
	if W != 2 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = r
	X = *I(p.Add(a, v(u(c))+632))
	Y = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = r + X + Y
h:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = k
	*I(p.Add(a, v(u(c))+44)) = k
	*I(p.Add(a, v(u(c))+52)) = k
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	if q != 0 {
		goto i
	}
	Z = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = Z
	if l2 != 0 {
		goto j
	}
	s = 849189
k:
	*I(p.Add(a, u(e))) = s
	Fn52178(m, 1305, 0, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 1
l:
	m.G0 = e + 16
	return w
b:
	w = 0
	goto l
a:
	return 0
d:
	L = Fn52150(m, g, 32)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		d = L
		goto e
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = Fn23098(m, l0, 1, d, l0+6348, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = T
	goto g
i:
	t = *I(p.Add(a, v(u(f))+4))
	if t != 0 {
		f = t
		goto c
	}
	goto b
j:
	s = 921903
	goto k
}
func Fn23129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn23130(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn23133(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23198(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, e, f, q, g, r, s, t, c, d, w, x, y, z, A, C i
	var h, k i
	var D, l, n j
	o = m.G0
	e = o - 16
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(q-g) < 160 {
		goto b
	}
	*I(p.Add(a, v(u(f))+4)) = g + 160
	c = g
c:
	if c != 0 {
		goto d
	}
	k = 0
e:
	m.G0 = e + 16
	return k
b:
	r = Fn52150(m, f, 160)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto c
	}
	m.ExcPending = 0
	m.G0 = e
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
d:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = d
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+12)) = l4
	*I(p.Add(a, v(u(c))+8)) = l3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(d)
	*B(p.Add(a, v(u(c))+128)) = b(d)
	*I(p.Add(a, v(u(c))+120)) = d
	*I(p.Add(a, v(u(c))+92)) = d
	*B(p.Add(a, v(u(c))+88)) = b(d)
	*I(p.Add(a, v(u(c))+72)) = 14814388
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	x = *I(p.Add(a, v(u(l0))+16))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(c))) = D
	*B(p.Add(a, v(u(c))+124)) = b(d)
	*I(p.Add(a, v(u(c))+76)) = c + 72
	*I(p.Add(a, v(u(c))+16)) = w + x
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+109)), 0, 8))) = l
	*J(p.Add(a, v(u(c))+104)) = l
	n = *J(p.Add(a, base.MemoryEA(m, 0, 10277400, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(d)
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	z = Fn23437(m, l0+32, e+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(e))+12))
	if z != 0 {
		goto f
	}
	h = C
g:
	k = h
	goto e
f:
	h = 0
	goto g
}
func Fn23722(m *base.Module, l0 int32) {
	a := m.M
	var F, d, G, f, H, e, o, q, r, g, J, s, t, w, x, c i
	var K, L, N, O, P, Q, y, R, S, z, h, A, k, C, T, U i
	var D, l, n, V, E i
	var W j
	_ = N
	F = m.G0
	d = F - 32
	m.G0 = d
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if G != 0 {
		goto b
	}
	f = Fn52206(m, 512, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+8))
	if u(o) <= u(e) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	E = e + 4
e:
	*I(p.Add(a, v(u(l0))+4)) = E
b:
	m.G0 = d + 32
	return
a:
	return
d:
	q = *I(p.Add(a, u(l0)))
	r = (e - q) >> 2
	g = r + 1
	if u(g) < 1073741824 {
		goto f
	}
	Fn23723(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = y + 4
	R = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	h = S - z
	A = R - h
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, A, z, h)
h:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(l0))) = A
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(l0))+4)) = C
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	*I(p.Add(a, u(c))) = k
	D = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, v(u(c))+8))
	if D == l {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = l + (D-l+3)&-4
i:
	n = *I(p.Add(a, u(c)))
	if n == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, n, V-n)
	a = m.M
j:
	E = C
	goto e
c:
	L = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
f:
	s = o - q
	t = s >> 1
	if u(g) < u(t) {
		goto l
	}
	w = g
m:
	if u(s) < 2147483644 {
		goto n
	}
	x = 1073741823
o:
	c = Fn23645(m, d+12, x, r, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto g
l:
	w = t
	goto m
n:
	x = w
	goto o
k:
	m.G0 = d
	N = Fn9042(m, i(W))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(P)
	Fn9058(m, f)
	a = m.M
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23725(m *base.Module, l0 int32) {
	a := m.M
	var F, d, G, f, H, e, o, q, r, g, J, s, t, w, x, c i
	var K, L, N, O, P, Q, y, R, S, z, h, A, k, C, T, U i
	var D, l, n, V, E i
	var W j
	_ = N
	F = m.G0
	d = F - 32
	m.G0 = d
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if G != 0 {
		goto b
	}
	f = Fn52206(m, 512, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+8))
	if u(o) <= u(e) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	E = e + 4
e:
	*I(p.Add(a, v(u(l0))+4)) = E
b:
	m.G0 = d + 32
	return
a:
	return
d:
	q = *I(p.Add(a, u(l0)))
	r = (e - q) >> 2
	g = r + 1
	if u(g) < 1073741824 {
		goto f
	}
	Fn23726(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = y + 4
	R = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	h = S - z
	A = R - h
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, A, z, h)
h:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(l0))) = A
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(l0))+4)) = C
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	*I(p.Add(a, u(c))) = k
	D = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, v(u(c))+8))
	if D == l {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = l + (D-l+3)&-4
i:
	n = *I(p.Add(a, u(c)))
	if n == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, n, V-n)
	a = m.M
j:
	E = C
	goto e
c:
	L = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
f:
	s = o - q
	t = s >> 1
	if u(g) < u(t) {
		goto l
	}
	w = g
m:
	if u(s) < 2147483644 {
		goto n
	}
	x = 1073741823
o:
	c = Fn23727(m, d+12, x, r, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto g
l:
	w = t
	goto m
n:
	x = w
	goto o
k:
	m.G0 = d
	N = Fn9042(m, i(W))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(P)
	Fn9058(m, f)
	a = m.M
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23730(m *base.Module, l0 int32) {
	a := m.M
	var F, d, G, f, H, e, o, q, r, g, J, s, t, w, x, c i
	var K, L, N, O, P, Q, y, R, S, z, h, A, k, C, T, U i
	var D, l, n, V, E i
	var W j
	_ = N
	F = m.G0
	d = F - 32
	m.G0 = d
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if G != 0 {
		goto b
	}
	f = Fn52206(m, 512, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+8))
	if u(o) <= u(e) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	E = e + 4
e:
	*I(p.Add(a, v(u(l0))+4)) = E
b:
	m.G0 = d + 32
	return
a:
	return
d:
	q = *I(p.Add(a, u(l0)))
	r = (e - q) >> 2
	g = r + 1
	if u(g) < 1073741824 {
		goto f
	}
	Fn23731(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = y + 4
	R = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	h = S - z
	A = R - h
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, A, z, h)
h:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(l0))) = A
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(l0))+4)) = C
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	*I(p.Add(a, u(c))) = k
	D = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, v(u(c))+8))
	if D == l {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = l + (D-l+3)&-4
i:
	n = *I(p.Add(a, u(c)))
	if n == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, n, V-n)
	a = m.M
j:
	E = C
	goto e
c:
	L = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
f:
	s = o - q
	t = s >> 1
	if u(g) < u(t) {
		goto l
	}
	w = g
m:
	if u(s) < 2147483644 {
		goto n
	}
	x = 1073741823
o:
	c = Fn23641(m, d+12, x, r, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto g
l:
	w = t
	goto m
n:
	x = w
	goto o
k:
	m.G0 = d
	N = Fn9042(m, i(W))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(P)
	Fn9058(m, f)
	a = m.M
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23733(m *base.Module, l0 int32) {
	a := m.M
	var F, d, G, f, H, e, o, q, r, g, J, s, t, w, x, c i
	var K, L, N, O, P, Q, y, R, S, z, h, A, k, C, T, U i
	var D, l, n, V, E i
	var W j
	_ = N
	F = m.G0
	d = F - 32
	m.G0 = d
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if G != 0 {
		goto b
	}
	f = Fn52206(m, 512, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+8))
	if u(o) <= u(e) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	E = e + 4
e:
	*I(p.Add(a, v(u(l0))+4)) = E
b:
	m.G0 = d + 32
	return
a:
	return
d:
	q = *I(p.Add(a, u(l0)))
	r = (e - q) >> 2
	g = r + 1
	if u(g) < 1073741824 {
		goto f
	}
	Fn23734(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = y + 4
	R = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	h = S - z
	A = R - h
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, A, z, h)
h:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(l0))) = A
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(l0))+4)) = C
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	*I(p.Add(a, u(c))) = k
	D = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, v(u(c))+8))
	if D == l {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = l + (D-l+3)&-4
i:
	n = *I(p.Add(a, u(c)))
	if n == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, n, V-n)
	a = m.M
j:
	E = C
	goto e
c:
	L = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
f:
	s = o - q
	t = s >> 1
	if u(g) < u(t) {
		goto l
	}
	w = g
m:
	if u(s) < 2147483644 {
		goto n
	}
	x = 1073741823
o:
	c = Fn23735(m, d+12, x, r, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto g
l:
	w = t
	goto m
n:
	x = w
	goto o
k:
	m.G0 = d
	N = Fn9042(m, i(W))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(P)
	Fn9058(m, f)
	a = m.M
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, D, ae, af, e, ag, ah, g, f, ai, h, c, aj, d, E i
	var F, G, t, ak, al, H, K, am, w, x, k, an, y, l, ao, ap i
	var aq, ar, as, at, au, av, n, L, z, N, O, P, aw, o, Q, A i
	var R, S, T, ax, ay, az, U, aA, aB, q, V, B, W, X, Y, aC i
	var r, Z, C, aa, ab, ac, aD, aE i
	var s, aF j
	_ = ap
	ad = m.G0
	b = ad - 64
	m.G0 = b
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	D = 1065353216
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = s
	*J(p.Add(a, v(u(b))+16)) = s
	*I(p.Add(a, v(u(b))+32)) = D
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	af = *I(p.Add(a, v(u(l0))+56))
	e = af
d:
	if e != ae {
		goto e
	}
	ag = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+60)) = ag
	ah = *I(p.Add(a, v(u(b))+48))
	g = ah
f:
	if g != 0 {
		goto g
	}
	f = l1 + 84
	ai = *I(p.Add(a, v(u(b))+24))
	h = ai
h:
	if h == 0 {
		goto i
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	aj = m.G0
	d = aj - 16
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	F = E + -1
	*I(p.Add(a, v(u(f))+32)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = G
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = t
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1+92)), 4, 4)))
	if ak != c {
		goto k
	}
	al = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 4))) = al
k:
	H = *I(p.Add(a, v(u(f))+24))
	if u(F) < u(H+-1) {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if E != H {
		goto l
	}
	Fn15029(m, K)
	a = m.M
b:
	m.G0 = d + 16
	Fn15012(m, f, 2, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15036(m, c, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(h)))
	h = as
	goto h
m:
	Fn23845(m, b+40, U)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto n
	}
	e = e + 8
	goto d
a:
	aB = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = b + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if V == 0 {
		goto o
	}
	B = V
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	Fn9018(m, B, 12)
	a = m.M
	if W != 0 {
		B = W
		goto p
	}
o:
	X = *I(p.Add(a, u(q)))
	Y = 0
	*I(p.Add(a, u(q))) = Y
	if X == Y {
		goto q
	}
	aC = *I(p.Add(a, v(u(q))+4))
	Fn9018(m, X, aC<<2)
	a = m.M
q:
	r = b + 40
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if Z == 0 {
		goto r
	}
	C = Z
s:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9018(m, C, 12)
	a = m.M
	if aa != 0 {
		C = aa
		goto s
	}
r:
	ab = *I(p.Add(a, u(r)))
	ac = 0
	*I(p.Add(a, u(r))) = ac
	if ab == ac {
		goto t
	}
	aD = *I(p.Add(a, v(u(r))+4))
	Fn9018(m, ab, aD<<2)
	a = m.M
t:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
n:
	return
e:
	Fn23844(m, b+8, b+40, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn23845(m, b+16, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = e + 4
	Fn23844(m, b+8, b+16, U)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto m
i:
	n = b + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if L == 0 {
		goto u
	}
	z = L
v:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9018(m, z, 12)
	a = m.M
	if N != 0 {
		z = N
		goto v
	}
u:
	O = *I(p.Add(a, u(n)))
	P = 0
	*I(p.Add(a, u(n))) = P
	if O == P {
		goto w
	}
	aw = *I(p.Add(a, v(u(n))+4))
	Fn9018(m, O, aw<<2)
	a = m.M
w:
	o = b + 40
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if Q == 0 {
		goto x
	}
	A = Q
y:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9018(m, A, 12)
	a = m.M
	if R != 0 {
		A = R
		goto y
	}
x:
	S = *I(p.Add(a, u(o)))
	T = 0
	*I(p.Add(a, u(o))) = T
	if S == T {
		goto z
	}
	ax = *I(p.Add(a, v(u(o))+4))
	Fn9018(m, S, ax<<2)
	a = m.M
z:
	m.G0 = b + 64
	return
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn15034(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(g)))
	g = av
	goto f
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = am
	Fn15030(m, d+8, K, d+4)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w == x {
		l = w
		goto c
	}
	k = w
A:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if an == c {
		l = k
		goto c
	}
	y = *I(p.Add(a, u(k)))
	if y != x {
		k = y
		goto A
	}
	l = y
c:
	if l == x {
		goto b
	}
	ao = *I(p.Add(a, v(u(f))+36))
	ap = Fn15031(m, ao, l)
	a = m.M
	goto b
}
func Fn24035(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn24225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn24226(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn24237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn24238(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn25083(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn25167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, e, w, x, f, g, y, l, z, A, c, d, C, D, E, F i
	var j, G, n, J, o, K, q, L, N, O, P, Q, R, S, T, U i
	var V, r, s, W, X, Y, Z, aa, k i
	_ = Z
	t = m.G0
	e = t - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	l = *I(p.Add(a, v(u(g))+12))
	if u(y-l) < 1840 {
		goto c
	}
	*I(p.Add(a, v(u(g))+12)) = l + 1840
	c = l
d:
	if c != 0 {
		goto e
	}
	k = 0
a:
	m.G0 = e + 16
	return k
c:
	z = Fn52150(m, g+8, 1840)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto d
	}
b:
	return 0
e:
	d = 0
	C = *I(p.Add(a, u(f)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	E = Fn28098(m, l1, C, D, d, 4104, d, c, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		k = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 576, 4)))
	n = 1
	*I(p.Add(a, v(u(j))+576)) = G + n
	J = *I(p.Add(a, v(u(j))+336))
	*I(p.Add(a, v(u(j))+336)) = J + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = i(u(K+31)>>3) & 536870908
	if q == 0 {
		goto f
	}
	L = *I(p.Add(a, u(o)))
	base.MemoryFill(m, L, i(255), q)
f:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1691, 1))) = b(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1716, 4))) = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4))) = c
	*I(p.Add(a, v(u(c))+220)) = l2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	if O == 0 {
		goto g
	}
	P = *I(p.Add(a, v(u(c))+48))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, v(u(c))+184)) = Q
g:
	R = 3
	*H(p.Add(a, v(u(c))+1689)) = h(R)
	S = *I(p.Add(a, v(u(f))+52))
	*I(p.Add(a, v(u(c))+52)) = S
	T = Fn25168(m, l0+20, e+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		k = d
		goto a
	}
	V = *I(p.Add(a, v(u(e))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 112, 4)))
	if r == 0 {
		goto h
	}
	s = 24
	W = *I(p.Add(a, v(u(l0))+24))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 112, 4)))
	Z = Fn25169(m, r+s, Y+s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
h:
	k = c
	goto a
}
func Fn25378(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn25516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, l, n, d, o, q, r, s, e, t, w, x, y, f, z i
	var A, C, D, E, F, G, H, J, K, L, N, g, O, P, h, Q i
	var R j
	_, _, _ = C, G, J
	k = m.G0
	c = k - 224
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 232, 4)))
	if n == 0 {
		goto d
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 192
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, v(u(c))+16)) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	*I(p.Add(a, v(u(c))+12)) = c + 32
	switch q + -1 {
	case 0:
		goto b
	case 1:
		goto f
	default:
	}
g:
	f = *I(p.Add(a, v(u(l0))+224))
	if f == 0 {
		goto c
	}
	Fn25532(m, f, l1, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *I(p.Add(a, v(u(c))+16))
	if A == 0 {
		goto h
	}
	C = Fn28764(m, l2, 1553884, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(c))+12))
	F = *I(p.Add(a, v(u(c))+16))
	G = Fn28764(m, l2, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn28764(m, l2, 1550322, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	P = i(*B(p.Add(a, v(u(c))+28)))
	if P != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	Q = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Q)
	a = m.M
d:
	m.G0 = c + 224
	return
a:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if N != 1 {
		goto i
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	O = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, O)
	a = m.M
i:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
b:
	if l3&2048 != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+224))
	if e == 0 {
		goto e
	}
	Fn25532(m, e, l1, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	if l3&4096 != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l1))+1024))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 232, 4)))
	Fn20597(m, x, l1, c+12, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
f:
	r = *I(p.Add(a, v(u(l0))+236))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s != 24 {
		goto g
	}
	goto b
	goto b
}
func Fn25951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, A, B, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, k, ab, f, l, n, ac i
	var ad, ae, o, g, d, h, q, b i
	var af, ag, r, s, ah, t, w, ai, x, e, y j
	c = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 2 {
		b = c
		goto b
	}
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 188, 4)))
	af = m.T0[E].(func(*base.Module, i) j)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 2305843009213693951 < v(af) {
		b = c
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 2 {
		goto c
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 672, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 19 {
		goto d
	}
c:
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 724, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		b = c
		goto b
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 188, 4)))
	ag = m.T0[W].(func(*base.Module, i) j)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.I64_popcnt(ag) != 2 {
		b = c
		goto b
	}
d:
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 188, 4)))
	r = m.T0[Z].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if k == 0 {
		w = r
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+60))
	f = ab
	s = r
	l = k << 2
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 188, 4)))
	ah = m.T0[ad].(func(*base.Module, i) j)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = ah | s
	o = l + -4
	if o != 0 {
		f = f + 4
		s = t
		l = o
		goto f
	}
	w = t
e:
	ai = *J(p.Add(a, v(u(l0))+8))
	x = w & ai & 2305843009213693951
	if x == 0 {
		b = c
		goto b
	}
	g = 0
	d = g
	e = x
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2+base.I32_wrap_i64(base.I64_ctz(e))<<2)), 0, 4)))
	if h == 0 {
		b = g
		goto b
	}
	if d != 0 {
		goto h
	}
	q = h
i:
	y = (e + -1) & e
	if base.B2i32(y == 0) == 0 {
		d = q
		e = y
		goto g
	}
	b = 1
b:
	return b
a:
	return 0
h:
	if d != h {
		b = g
		goto b
	}
	q = d
	goto i
}
func Fn26361(m *base.Module, l0 int32, l1 int32) {
	var E u
	a := m.M
	var F, l, G, n, H, K, L, N, O, P, o, Q, R, T, e, q i
	var V, W, X, r, f, c, Y, Z, aa, d, ab, ac, ad, ae, af, s i
	var ag, t, ah, ai, w, aj, ak, x, y, al, am, an, z, ao, ap, aq i
	var A, b, ar, C, g, D, h, as, at i
	var au j
	_, _, _, _, _, _, _ = F, K, L, am, ao, ap, at
	F = Fn9559(m, 17820816, 0)
	a = m.M
	if l1 == 0 {
		goto c
	}
	l = 17820852
	G = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if G&15 != 0 {
		goto e
	}
	n = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if H == n {
		goto c
	}
e:
	K = Fn9547(m, l, 0)
	a = m.M
c:
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17901616, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1340, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17906168, 4)))
	o = Fn52207(m, N, O, P, 88)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1340)) = o
	R = 0
	T = *I(p.Add(a, k[13]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1348, 4)))
	q = T - e
	if q == R {
		goto f
	}
	V = *I(p.Add(a, k[14]))
	base.MemoryCopy(m, o+e, V+e, q)
f:
	W = 0
	X = *I(p.Add(a, k[15]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	if r == W {
		goto g
	}
	f = r
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Z = *I(p.Add(a, v(u(l0))+1336))
	if u(Y) <= u(Z) {
		goto b
	}
	aa = *I(p.Add(a, u(c)))
	d = Fn22986(m, c+13, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	ac = Fn22970(m, d, l0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	s = m.T0[af].(func(*base.Module, i) i)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 968, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if ah&127 != ai {
		goto b
	}
	w = 0
	aj = *I(p.Add(a, k[14]))
	ak = *I(p.Add(a, v(u(l0))+1340))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	y = ak + x
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = w
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+x)), 0, 4)))
	am = Fn26387(m, l0, w, y, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, u(f)))
	if z != 0 {
		f = z
		goto h
	}
g:
	if l1 == 0 {
		goto i
	}
	ao = Fn9550(m, 17820852)
	a = m.M
i:
	ap = 0
	aq = *I(p.Add(a, k[16]))
	*I(p.Add(a, v(u(l0))+1336)) = aq
	au = *J(p.Add(a, k[17]))
	*J(p.Add(a, v(u(l0))+1344)) = au
	A = 17820816
j:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	C = 0
	g = b & 2147483647
	if g == 1 {
		goto k
	}
	D = b + -1
l:
	if g == 2147483647 {
		goto m
	}
	h = D
n:
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(b), base.Ui32(h)))
	if b != as {
		goto j
	}
	if h != 0 {
		goto d
	}
	if ar != 0 {
		goto o
	}
	if -1 < b {
		goto d
	}
o:
	at = Fn9368(m, A, g)
	a = m.M
d:
	return
a:
	return
k:
	D = C
	goto l
m:
	h = C
	goto n
}
func Fn26363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, c, A, S, T, C, V, D, W, X, o, g, Y, Z, E, aa i
	var ab, h, ac, ad, F, ae, af, k, ag, q, r, ah, G, H, s, d i
	var ai, aj, K, e, ak, al, l, am, n, an, L, t, w, ao, ap, aq i
	var N, ar, as, at, au, av, aw, x, ax, ay, f, O, az, P, y, Q i
	var z, aA, aB, aC i
	var aD j
	_, _, _, _, _, _, _, _ = S, X, am, ap, av, ay, az, aB
	R = m.G0
	c = R - 16
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = A
	*I(p.Add(a, v(u(c))+4)) = 14972
	S = Fn26360(m, l0, c+4, 1, 8, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 3086
	*I(p.Add(a, v(u(c))+8)) = 511113
	*I(p.Add(a, v(u(c))+4)) = 17906692
	C = 17906692
	V = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if V&15 != 0 {
		goto h
	}
	D = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if W == D {
		goto i
	}
h:
	X = Fn9547(m, C, 0)
	a = m.M
i:
	o = l0 + 1336
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 388, 4)))
	if g == 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if Y == 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	E = Z + -1
	*I(p.Add(a, v(u(g))+20)) = E
	aa = *I(p.Add(a, v(u(g))+16))
	if aa != 2 {
		goto a
	}
	if E != 0 {
		goto a
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(ab)
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 392, 4)))
	if h == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ac == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	F = ad + -1
	*I(p.Add(a, v(u(h))+20)) = F
	ae = *I(p.Add(a, v(u(h))+16))
	if ae != 2 {
		goto b
	}
	if F != 0 {
		goto b
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(af)
b:
	*J(p.Add(a, v(u(o))+388)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 248, 4)))
	q = *I(p.Add(a, v(u(k))+240))
	if q < 0 {
		goto j
	}
	r = q
k:
	if r == 0 {
		goto f
	}
	ah = *I(p.Add(a, v(u(k))+244))
	if q < 0 {
		goto l
	}
	G = k + 244
m:
	H = G + r<<2
n:
	s = H + -4
	d = *I(p.Add(a, v(u(l0))+1024))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 4)))
	aj = *I(p.Add(a, v(u(d))+240))
	if aj < 0 {
		goto o
	}
	K = d + 244
p:
	if u(s) < u(K) {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if e == 0 {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ak == 0 {
		goto c
	}
	if d == 0 {
		goto g
	}
	al = *I(p.Add(a, v(u(d))+244))
	l = *I(p.Add(a, v(u(d))+240))
	am = base.B2i32(l < 0)
	if l < 0 {
		goto q
	}
	n = d + 244
r:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 4)))
	if l < 0 {
		goto s
	}
	L = l
t:
	t = L << 2
u:
	if u(n+t) < u(n) {
		goto g
	}
	w = t + -4
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w+n)), 0, 4)))
	if e != ao {
		t = w
		goto u
	}
	ap = Fn26324(m, d+236, w>>2)
	a = m.M
g:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	N = aq + -1
	*I(p.Add(a, v(u(e))+20)) = N
	ar = *I(p.Add(a, v(u(e))+16))
	if ar != 2 {
		goto c
	}
	if N != 0 {
		goto c
	}
	as = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(as)
c:
	H = s
	goto n
e:
	f = l0 + 1336
	if l0 == 0 {
		goto v
	}
	O = l0 + 3128
	az = Fn9546(m, O)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if P == 0 {
		goto w
	}
	y = P
x:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn9058(m, y)
	a = m.M
	if Q != 0 {
		y = Q
		goto x
	}
w:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1872, 4))) = z
	*I(p.Add(a, v(u(l0))+1352)) = z
	Fn28071(m, l0+9036)
	a = m.M
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn9058(m, aA)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = z
	*J(p.Add(a, u(f))) = 0
	aB = Fn9550(m, O)
	a = m.M
y:
	m.G0 = c + 16
	return
d:
	return
z:
	x = *I(p.Add(a, v(u(l0))+1024))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 240, 4)))
	if ax < 0 {
		goto A
	}
	*I(p.Add(a, v(u(x))+240)) = 0
B:
	ay = Fn9550(m, 17906692)
	a = m.M
	goto e
C:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn12971(m, c+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto d
f:
	Fn26326(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto C
	}
	goto z
j:
	r = ag
	goto k
l:
	G = ah
	goto m
o:
	K = ai
	goto p
q:
	n = al
	goto r
s:
	L = an
	goto t
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 248, 4))) = 0
	goto B
v:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn9058(m, aC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*J(p.Add(a, u(f))) = 0
	goto y
}
func Fn26488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, j, y, c, s, t, z, d, w, k, A, o, e, B i
	var q, C, l, D, x, f, E, n, F, r, G i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(b)
	if 1 < u(j) {
		goto g
	}
	c = (b + -1) & g
a:
	s = *I(p.Add(a, u(l0)))
	t = s + c<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	d = z
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w != l1 {
		d = w
		goto h
	}
	if d == l0+12 {
		goto i
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(j) {
		goto j
	}
	o = k & (b + -1)
b:
	if o == c {
		l = h
		goto k
	}
i:
	if h == 0 {
		goto l
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(j) {
		goto m
	}
	q = e & (b + -1)
c:
	if q == c {
		x = h
		f = e
		goto d
	}
l:
	*I(p.Add(a, u(t))) = 0
	C = *I(p.Add(a, u(l1)))
	l = C
k:
	if l != 0 {
		goto n
	}
	r = 0
e:
	*I(p.Add(a, u(d))) = r
	*I(p.Add(a, u(l1))) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = G + -1
	Fn9058(m, l1)
	a = m.M
	return
g:
	if u(g) < u(b) {
		c = g
		goto a
	}
	y = base.I32_rem_u_s(g, b)
	c = y
	goto a
d:
	if 1 < u(j) {
		goto o
	}
	n = f & (b + -1)
f:
	if n == c {
		r = x
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+n<<2)), 0, 4))) = d
	F = *I(p.Add(a, u(l1)))
	r = F
	goto e
j:
	if u(k) < u(b) {
		o = k
		goto b
	}
	A = base.I32_rem_u_s(k, b)
	o = A
	goto b
m:
	if u(e) < u(b) {
		q = e
		goto c
	}
	B = base.I32_rem_u_s(e, b)
	q = B
	goto c
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	x = l
	f = D
	goto d
o:
	if u(f) < u(b) {
		n = f
		goto f
	}
	E = base.I32_rem_u_s(f, b)
	n = E
	goto f
}
func Fn26967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, o, c, E, g, l, q, e, F, G, x, K, L, s, N i
	var O, P, Q, R, S, y, T, U, V, W, z, X, n, Y, t, Z i
	var r, aa i
	var f, w, A, ab, C j
	_, _ = W, aa
	d = 0
	D = m.G0
	o = D - 256
	m.G0 = o
	c = o + 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4))) = E
	*I(p.Add(a, v(u(c))+232)) = 2
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(d)
	*I(p.Add(a, v(u(c))+212)) = d
	*I(p.Add(a, v(u(c))+208)) = 15060140
	f = 0
	*J(p.Add(a, v(u(c))+200)) = f
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	g = 16044116
	*I(p.Add(a, v(u(c))+188)) = g
	*J(p.Add(a, v(u(c))+180)) = f
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = g
	*J(p.Add(a, v(u(c))+160)) = f
	*B(p.Add(a, v(u(c))+156)) = b(d)
	*I(p.Add(a, v(u(c))+152)) = d
	*I(p.Add(a, v(u(c))+148)) = g
	*J(p.Add(a, v(u(c))+140)) = f
	*B(p.Add(a, v(u(c))+136)) = b(d)
	*I(p.Add(a, v(u(c))+132)) = d
	*I(p.Add(a, v(u(c))+128)) = g
	*J(p.Add(a, v(u(c))+120)) = f
	*B(p.Add(a, v(u(c))+116)) = b(d)
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+108)) = g
	*J(p.Add(a, v(u(c))+100)) = f
	*B(p.Add(a, v(u(c))+96)) = b(d)
	*I(p.Add(a, v(u(c))+92)) = d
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
	*H(p.Add(a, base.MemoryEA(m, v(u(o+236)), 0, 2))) = h(d)
	*I(p.Add(a, v(u(c))+224)) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 608, 8))) = w
	q = 0
	*B(p.Add(a, v(u(l))+76)) = b(q)
	*H(p.Add(a, v(u(l))+68)) = h(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(l+616)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l+624)), 0, 4))) = q
	*I(p.Add(a, v(u(l))+600)) = q
	*I(p.Add(a, v(u(l))+588)) = q
	*I(p.Add(a, v(u(l))+72)) = q
	*J(p.Add(a, v(u(l1))+v(k[18]))) = w
	e = *I(p.Add(a, v(u(l1))+v(k[19])))
	F = *I(p.Add(a, v(u(l1))+1024))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1096, 4)))
	if G != 2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 648, 4))) = x
	K = *I(p.Add(a, v(u(e))+632))
	L = *I(p.Add(a, v(u(e))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 652, 4))) = x + K + L
d:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = s
	*I(p.Add(a, v(u(e))+44)) = s
	*I(p.Add(a, v(u(e))+52)) = s
	*I(p.Add(a, v(u(e))+56)) = 14814388
	*I(p.Add(a, v(u(e))+48)) = e + 52
	*I(p.Add(a, v(u(e))+60)) = e + 56
	Fn52153(m, e+4)
	a = m.M
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+636)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 644, 4))) = 1
	Fn26964(m, l0, l1, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26965(m, l0, l1, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	r = 1
b:
	aa = Fn26968(m, c)
	a = m.M
	m.G0 = o + 256
	return r
c:
	z = 1
	X = *I(p.Add(a, v(u(c))+232))
	if X != z {
		r = z
		goto b
	}
	*J(p.Add(a, v(u(l1))+v(k[18]))) = 0
	n = *I(p.Add(a, v(u(l1))+v(k[19])))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if 2 <= u(Y+-3) {
		goto f
	}
	r = 0
	goto b
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	W = Fn26968(m, c)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	return 0
e:
	Q = *I(p.Add(a, v(u(c))+220))
	R = *I(p.Add(a, v(u(c))+232))
	S = *I(p.Add(a, v(u(c))+200))
	y = Fn24115(m, l1, Q, o+232, R, S, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	Fn25208(m, y, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
f:
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 608, 8))) = C
	t = 0
	*I(p.Add(a, v(u(n))+588)) = t
	*B(p.Add(a, v(u(n))+76)) = b(t)
	*I(p.Add(a, v(u(n))+72)) = 1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 628, 4)))
	*I(p.Add(a, v(u(n))+624)) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(n+616)), 0, 8))) = C
	r = t
	goto b
}
func Fn27061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var r, b, d, s, t, c, g, h, e, k, w, x, y, z, A, B i
	var C, D, E, l, F, G, H, K, L, N, O, P, n, Q, R, S i
	var T, U, o, V, W, f, X, Y, q i
	var Z j
	r = m.G0
	b = r - 64
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 4)))
	if s == 0 {
		f = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	if t == 0 {
		f = d
		goto b
	}
	c = 0
d:
	g = l2 + 112
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if e == 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c<<3)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, k, x, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = h
		goto e
	}
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	E = *I(p.Add(a, v(u(l8))+4))
	if E < 0 {
		goto g
	}
	l = l8 + 8
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4)))
	Fn27062(m, b+40, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn27062(m, b+16, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	K = *I(p.Add(a, v(u(l1))+144))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 372, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, b+40, b+16, base.B2i32(Z&67108864 == 0))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 12, 4)))
	n = c << 3
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+n)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+n)), 0, 4)))
	T = *I(p.Add(a, u(l7)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = T
	*I(p.Add(a, v(u(b))+4)) = S
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 3780, 0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 1
j:
	m.G0 = b + 64
	return q
b:
	X = Fn27064(m, l0, f, l2, l3, l4, l5, l6, l7)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = X
	goto j
c:
	W = *I(p.Add(a, v(u(l1))+144))
	f = W
	goto b
a:
	return 0
g:
	l = D
	goto h
i:
	o = c + 1
	V = *I(p.Add(a, v(u(l7))+8))
	if u(o) < u(V) {
		c = o
		goto d
	}
	goto c
	goto c
}
func Fn27381(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn28169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, N, q, e, O, g, r, s, P, t, w, f, x, y, z, b i
	var h, Q, A, R, S, k, T i
	var B, l, C, D, E, d, U, V, F, W, X, G, n, o, H, K j
	var L j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4)))
	f = N
b:
	l = -1
	C = base.I64_extend_i32_u(f)
	if u(f) < 64 {
		goto c
	}
	D = l
d:
	x = base.B2i32(f == 0)
	E = C
	d = D
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto f
	}
	b = z
	h = y + 4
g:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, v(u(b))+56)) = U & d
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	F = V & d
	*J(p.Add(a, v(u(b))+64)) = F
	if F != 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	*I(p.Add(a, v(u(b))+100)) = Q & -16385
h:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, v(u(b))+80)) = W & d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A != 0 {
		b = A
		h = h + 4
		goto g
	}
f:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	G = X & d
	*J(p.Add(a, v(u(l0))+104)) = G
	if x != 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	S = *I(p.Add(a, v(u(c))+364))
	k = R + 16
	n = 0
	o = G
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if T != S {
		K = o
		goto k
	}
	H = o | j(1)<<(uint(n)%64)
	*J(p.Add(a, v(u(l0))+104)) = H
	K = H
k:
	L = n + 1
	if E != L {
		k = k + 112
		n = L
		o = K
		goto j
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = d
	*J(p.Add(a, v(u(l0))+144)) = d
	return
a:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 4))) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4)))
	*I(p.Add(a, v(u(c))+372)) = e
	if e == 0 {
		B = 0
		x = 1
		E = B
		d = B
		goto e
	}
	O = *I(p.Add(a, v(u(c))+120))
	g = O + 12
	r = q
	s = e
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = P + r
	w = s + -1
	if w != 0 {
		g = g + 112
		r = t
		s = w
		goto l
	}
	*I(p.Add(a, v(u(c))+376)) = t
	f = e
	goto b
c:
	D = l<<(uint(C)%64) ^ l
	goto d
}
func Fn28320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, l, s, t, c, w, x, n, y, z, o, A, e, C, D i
	var E, F, g, G, H, q, K, L, N, O, f, P, Q, R, S, T i
	var d i
	var h j
	r = m.G0
	b = r - 48
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = h
	*J(p.Add(a, v(u(b))+32)) = h
	l = base.I32_wrap_i64(h)
	s = Fn28319(m, l0, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if c != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, u(b))) = 774517
	Fn52178(m, 1305, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 48
	return d
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 204, 4)))
	if 2 < u(n+-2) {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 14841520, 4)))
	*I(p.Add(a, v(u(b))+16)) = y
	Fn52178(m, 1399, 0, b+16)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = 1
		goto b
	}
a:
	return 0
f:
	o = Fn14689(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+v(k[20])))
	if o != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	if C == 0 {
		g = e
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if D != 0 {
		g = e
		goto c
	}
	Fn28323(m, e, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+v(k[20])))
	g = F
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	G = Fn14688(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	q = l0 + 776
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn15023(m, q, 0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn15023(m, q, 1, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	f = base.B2i32(o != 0)
	P = *I(p.Add(a, v(u(l0))+v(k[21])))
	if P != 2 {
		d = f
		goto b
	}
	Q = i(*B(p.Add(a, v(u(l0))+1442)))
	if Q&4 == 0 {
		d = f
		goto b
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if R == 1 {
		d = f
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+v(k[20])))
	Fn22838(m, S+320, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = f
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	goto d
}
func Fn28535(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn28958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, U, c, V, y, W, l, z, A, X, Y, C, D, Z, aa, n i
	var o, q, f, ab, E, ac, F, d, g, G, J, ad, K, L, h, r i
	var N, ae, O, af, e, P, ag, ah, ai, aj, ak, al, Q, am, an, ao i
	var R, S, s, t, ap, T, aq, ar, as, w i
	var at j
	x = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if V != 0 {
		w = x
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+8))
	if y == 0 {
		w = x
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = W + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l
	z = 10838892
	A = 16046
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l == X {
		n = z
		o = A
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if 5 < u(C) {
		n = z
		o = A
		goto c
	}
	D = C << 2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 10839152, 4)))
	aa = *I(p.Add(a, v(u(D))+v(k[22])))
	n = Z
	o = aa
c:
	*I(p.Add(a, v(u(c))+40)) = n
	*I(p.Add(a, v(u(c))+36)) = o
	q = 0
	f = q
h:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 10, 1))))
	if ab != 0 {
		s = q
		t = 1
		goto d
	}
	E = *I(p.Add(a, v(u(l1))+8))
	if u(f) < u(E) {
		goto i
	}
	ac = 10
	*B(p.Add(a, v(u(c))+20)) = b(ac)
	*I(p.Add(a, u(c))) = 0
a:
	ah = *I(p.Add(a, v(u(c))+36))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, c+28, c, c+44, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto j
	}
	if ai != 0 {
		goto k
	}
	R = f + 1
	if y != R {
		f = R
		goto h
	}
	s = q
	t = 0
d:
	ap = *I(p.Add(a, v(u(c))+40))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if T == 0 {
		goto l
	}
	aq = *I(p.Add(a, v(u(c))+28))
	m.T0[T].(func(*base.Module, i))(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto m
	}
l:
	w = t & s
b:
	m.G0 = c + 48
	return w
k:
	S = 1
	s = S
	t = S
	goto d
i:
	F = *I(p.Add(a, u(l1)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if d != 0 {
		goto n
	}
	g = 3
o:
	if d != 0 {
		goto p
	}
	G = 4
q:
	if d != 0 {
		goto r
	}
	J = 4
s:
	ad = i(*B(p.Add(a, v(u(l1))+20)))
	if ad != 0 {
		goto t
	}
	K = J * E
u:
	L = g*f + G + K
	h = F + L
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch r + -4 {
	case 0, 1, 2:
		goto e
	case 3, 4:
		goto v
	default:
	}
	N = h + 1
	if d == 0 {
		O = N
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	e = ae
w:
	P = *I(p.Add(a, v(u(l1))+12))
	if u(P) < u(e) {
		goto x
	}
	if u(L+g) <= u(e) {
		goto y
	}
x:
	ag = 10
	*B(p.Add(a, v(u(c))+20)) = b(ag)
	*I(p.Add(a, u(c))) = 0
	goto a
f:
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	e = af
	goto w
e:
	Fn28795(m, c, r, h+1, g+-1)
	a = m.M
	goto a
v:
	if d != 0 {
		goto e
	}
	O = h + 1
	goto f
n:
	g = 5
	goto o
p:
	G = 8
	goto q
r:
	J = 6
	goto s
t:
	K = 0
	goto u
y:
	Fn28796(m, c, r, F+e, P-e)
	a = m.M
	goto a
j:
	ak = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if Q == 0 {
		goto z
	}
	am = *I(p.Add(a, v(u(c))+28))
	m.T0[Q].(func(*base.Module, i))(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto A
	}
z:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
g:
	return 0
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn31619(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn31619(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn31629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn31641(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn31642(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn31656(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn31657(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn32065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn32068(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn32068(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn32071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn32073(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn32074(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn32080(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn32081(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn32556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn32559(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn32559(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn32561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn32563(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn32564(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn32570(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn32571(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn32702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn32705(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn32705(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn32706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn32708(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn32709(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn32715(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn32716(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn32857(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn32858(m, l0, C+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	K = base.I32_div_s(F-G, i(104))
	b = Fn32859(m, d+12, D, K, l0)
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
	n = 10841392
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
	Fn32864(m, l0, t, w, x)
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
	Fn32865(m, b)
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
func Fn33548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn33554(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+56))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn33554(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn33564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn33576(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn33577(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn33591(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn33592(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn33788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, z, A, k, b, C, E, g, F, l, n, G, o, q, H i
	var K, L, N, e, O, P, r, Q, s, c, t, R, S i
	var h, w, T d
	var U, f j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	h = *D(p.Add(a, v(u(l2))+48))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	k = l1 * 80
	b = A + k
	U = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = U
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = f
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+48)) = f
	*J(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+24)) = base.F64_abs(h)
	if y != 0 {
		goto b
	}
	w = h
c:
	*D(p.Add(a, v(u(b))+16)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = x
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g = E + k
	F = *I(p.Add(a, u(l2)))
	switch F {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	r = g + 32
	Q = m.G0
	s = 16
	c = Q - s
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	Fn33815(m, c+12)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = r
	Fn33816(m, c+8)
	a = m.M
	m.G0 = c + s
	T = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(T, d(0)) == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = R + 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = l1
h:
	return
b:
	w = base.F64_neg(h)
	goto c
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn33795(m, e, g+32, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	goto g
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	L = *I(p.Add(a, v(u(l2))+4))
	N = Fn33797(m, K, L)
	a = m.M
	e = N
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, v(u(l2))+8))
	if -1 < q {
		goto j
	}
	e = o + 4
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < n) {
		e = l + 4
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	e = G + n*24
	goto a
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	e = H + q*24
	goto a
i:
	return
}
func Fn34015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn34018(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+56))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn34018(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn34021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn34023(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn34024(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn34030(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn34031(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn34422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	R = Fn33221(m, l5)
	a = m.M
	s = Fn30039(m, l5, P, Q, R)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = Fn33220(m, l5)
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
func Fn34540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn34543(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+56))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn34543(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn34545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn34547(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn34548(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn34554(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn34555(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn34686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, k, A, B, l, C, d, D, E, F, n, G, o, q, e i
	var r, H, J, s, K, t, L, N, f, O, w, x, P, g, h, y i
	var Q, R, S, j, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = B + l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l)>>2)&1073741820)), 0, 4)))
	d = C + l&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l1, d, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	n = Fn34689(m, l0, l2, l3, b+12, b+8, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	o = d + l3*104 + 40
	q = *I(p.Add(a, v(u(b))+12))
	if q == l2 {
		j = o
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+56))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if r < 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = J + q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(s)>>2)&1073741820)), 0, 4)))
	t = K + s&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if L != r {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	f = t + N*104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if w == -1 {
		goto g
	}
	x = w
h:
	if x != l2 {
		goto c
	}
	j = f + 40
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = 3
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = P<<1 + 4
e:
	h = g + -1
	if h != 0 {
		goto i
	}
	c = 6
	goto b
g:
	x = O
	goto h
f:
	j = o
	goto d
i:
	y = Fn34689(m, l0, l2, l3, b+12, b+8, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	R = *I(p.Add(a, v(u(b))+12))
	if R != l2 {
		g = h
		goto e
	}
	S = *I(p.Add(a, v(u(b))+8))
	if S != l3 {
		g = h
		goto e
	}
	goto f
	goto f
}
func Fn34690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, h, j, k, l, t, b, d, n, w, x, o, y, z, A, B i
	var C, D, E, F, e, q, G, r, H, f, J, K, L, N, O, P i
	var Q, s, c i
	_ = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = j + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l)>>2)&1073741820)), 0, 4)))
	b = t + l&15*248
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l9 == 0 {
		goto e
	}
	if 1 <= d {
		goto h
	}
	o = 0
i:
	if k == l1 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	c = 1
b:
	return c
e:
	if 0 < d {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if y != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if z != 2 {
		goto c
	}
	A = Fn34692(m, l0, l3, l4, b, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if A != 0 {
		c = 1
		goto b
	}
	C = *I(p.Add(a, v(u(b))+32))
	if C < 1 {
		goto c
	}
k:
	D = Fn34693(m, l0, l3, l4, l1, l2, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if D == 0 {
		c = 0
		goto b
	}
	if l8 == 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	if F != l6 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l5
	goto a
h:
	n = j + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(n)>>2)&1073741820)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+n&15*248)), 32, 4)))
	o = base.B2i32(x == d)
	goto i
c:
	e = 0
	q = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	if G == q {
		goto l
	}
	r = -1
m:
	H = *I(p.Add(a, v(u(b))+136))
	if H == 1 {
		goto n
	}
	f = r
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if f != -1 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+136))
	if J != 3 {
		goto p
	}
	K = *I(p.Add(a, v(u(b))+240))
	if K == 3 {
		c = e
		goto b
	}
p:
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l4))) = -1
	N = *I(p.Add(a, v(u(b))+40))
	if N != 4 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+144))
	if O != 4 {
		goto g
	}
	P = Fn34699(m, l0, b, l1, l4)
	a = m.M
	if P != 0 {
		goto d
	}
q:
	s = 0
r:
	if s == 0 {
		c = e
		goto b
	}
	goto a
f:
	return 0
l:
	r = q
	goto m
n:
	f = e
	goto o
d:
	s = 1
	goto r
g:
	Q = Fn34700(m, l0, b, l7, l4)
	a = m.M
	if Q == 0 {
		goto q
	}
	goto d
	goto d
}
func Fn42072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var R, e, S, T, U, V, W, G, X, Y, A, H, K, r, l, s i
	var Z, n, B, aa, ab, o, C, ac, t, ad, ae, af, ag, ah i
	var ai, aj, ak, k, L, al, am, b, N, O, f, an, ao, ap, q, aq d
	var E, c, ar, as, w, x, at, au, av, aw, g, ax, y, z, ay, az d
	var aA, aB, h, P d
	var Q, F, aC j
	_, _ = ag, ah
	R = m.G0
	e = R - 32
	m.G0 = e
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	S = base.AtomicLoad32_8u(m, i(0), i(18372704))
	if S&1 != 0 {
		goto e
	}
	T = Fn8947(m, 18372704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372696, 8))) = 4609753056924675352
	Fn8949(m, 18372704)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
e:
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	k = base.F64_sub(ak, ai)
	L = Fn33775(m, aj, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	al = *D(p.Add(a, v(u(l0))+312))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = base.F64_sub(base.F64_add(al, am), L)
	G = l1 + 24
	b = Fn42001(m, e+16, G, l0+328)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	N = base.F64_abs(b)
	Y = 0
	O = *D(p.Add(a, base.MemoryEA(m, 0, 18372696, 8)))
	if base.F64_lt(N, O) == Y {
		goto g
	}
	f = *D(p.Add(a, u(l2)))
	if base.F64_eq(k, k)&base.F64_eq(f, f) != 0 {
		goto h
	}
	c = base.F64_add(f, k)
a:
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	Z = m.G0
	n = Z - 16
	m.G0 = n
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto i
	}
	if u(B) < 1045430272 {
		g = b
		goto c
	}
	as = Fn11985(m, b, d(0), 0)
	a = m.M
	g = as
c:
	m.G0 = n + 16
	ab = m.G0
	o = ab - 16
	m.G0 = o
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto j
	}
	if u(C) < 1044816030 {
		h = d(1)
		goto d
	}
	ax = Fn11982(m, b, d(0))
	a = m.M
	h = ax
d:
	m.G0 = o + 16
	P = base.F64_div(base.F64_mul(base.F64_mul(L, c), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(base.F64_mul(ar, g), g)))), h)
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = P
	m.G0 = e + 32
	return
b:
	return
g:
	if base.F64_le(base.F64_abs(base.F64_sub(N, O)), d(1e-10)) != 0 {
		P = d(0)
		goto k
	}
	t = Fn41819(m, e+16, -20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*J(p.Add(a, v(u(e))+8)) = 412316860525
	*I(p.Add(a, v(u(e))+4)) = 572756
	*I(p.Add(a, u(e))) = 245850
	Fn41820(m, t, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = base.I64_reinterpret_f64(k)
	A = base.I32_wrap_i64(j(v(Q) >> 32))
	H = base.I32_wrap_i64(Q)
	if A+-1072693248|H == 0 {
		an = Fn11980(m, f)
		a = m.M
		c = an
		goto a
	}
	K = i(u(A)>>30) & 2
	F = base.I64_reinterpret_f64(f)
	r = K | base.I32_wrap_i64(j(v(F)>>63))
	l = base.I32_wrap_i64(j(v(F)>>32)) & 2147483647
	if l|base.I32_wrap_i64(F) != 0 {
		goto m
	}
	switch r {
	default:
		E = f
	case 2:
		goto n
	case 3:
		goto o
	}
f:
	c = E
	goto a
m:
	s = A & 2147483647
	if s|H != 0 {
		goto p
	}
	c = base.F64_copysign(d(1.5707963267948966), f)
	goto a
o:
	c = d(-3.141592653589793)
	goto a
n:
	c = d(3.141592653589793)
	goto a
p:
	if s != 2146435072 {
		goto q
	}
	if l == 2146435072 {
		ao = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826144, 8)))
		c = ao
		goto a
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826176, 8)))
	E = aq
	goto f
q:
	if l == 2146435072 {
		goto r
	}
	if u(l) <= u(s+67108864) {
		goto s
	}
r:
	c = base.F64_copysign(d(1.5707963267948966), f)
	goto a
s:
	if K == 0 {
		goto t
	}
	if u(l+67108864) < u(s) {
		q = d(0)
		goto u
	}
t:
	ap = Fn11980(m, base.F64_abs(base.F64_div(f, k)))
	a = m.M
	q = ap
u:
	switch r {
	default:
		E = q
		goto f
	case 1:
		goto v
	case 2:
		goto w
	case 3:
	}
	c = base.F64_add(base.F64_add(q, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
w:
	c = base.F64_sub(d(3.141592653589793), base.F64_add(q, d(-1.2246467991473532e-16)))
	goto a
v:
	c = base.F64_neg(q)
	goto a
i:
	if !(u(B) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	aa = Fn11984(m, b, n)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	x = *D(p.Add(a, u(n)))
	switch aa & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	at = Fn11985(m, x, w, 1)
	a = m.M
	g = at
	goto c
z:
	aw = Fn11982(m, x, w)
	a = m.M
	g = base.F64_neg(aw)
	goto c
y:
	av = Fn11985(m, x, w, 1)
	a = m.M
	g = base.F64_neg(av)
	goto c
x:
	au = Fn11982(m, x, w)
	a = m.M
	g = au
	goto c
j:
	if !(u(C) < 2146435072) {
		h = base.F64_sub(b, b)
		goto d
	}
	ac = Fn11984(m, b, o)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	z = *D(p.Add(a, u(o)))
	switch ac & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	ay = Fn11982(m, z, y)
	a = m.M
	h = ay
	goto d
C:
	aB = Fn11985(m, z, y, 1)
	a = m.M
	h = aB
	goto d
B:
	aA = Fn11982(m, z, y)
	a = m.M
	h = base.F64_neg(aA)
	goto d
A:
	az = Fn11985(m, z, y, 1)
	a = m.M
	h = base.F64_neg(az)
	goto d
l:
	af = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 10891920
	ag = Fn8971(m, t+8)
	a = m.M
	ah = Fn8959(m, t)
	a = m.M
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
}
func Fn42339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, h, t, k, w, c, B, C, E, F, G i
	var H, e, l, n, f, o, q, g, K, L, r, N, x, y, O, z d
	var s d
	var P, Q, R, S j
	_, _ = F, G
	A = m.G0
	b = A - 48
	m.G0 = b
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_eq(H, d(0)) != 0 {
		goto a
	}
	h = b + 8
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	l = base.F64_mul(e, e)
	n = base.F64_mul(e, l)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = base.F64_mul(n, d(0.016415012942191543))
	*D(p.Add(a, v(u(h))+8)) = base.F64_add(base.F64_mul(n, d(0.0664021164021164)), base.F64_mul(l, d(0.06388888888888888)))
	*D(p.Add(a, u(h))) = base.F64_add(base.F64_mul(n, d(0.10257936507936508)), base.F64_add(base.F64_mul(l, d(0.17222222222222222)), base.F64_mul(e, d(0.3333333333333333))))
	t = 24
	k = 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = R
	*J(p.Add(a, v(u(b))+8)) = 4607182418800017408
	w = l0 + k
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_ge(o, d(1e-07)) == 0 {
		goto c
	}
	q = d(1)
	g = base.F64_mul(o, f)
	K = Fn9283(m, base.F64_div(base.F64_sub(q, g), base.F64_add(g, q)))
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	r = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), o), K), base.F64_div(f, base.F64_sub(q, base.F64_mul(g, g)))), L)
d:
	*D(p.Add(a, u(l1))) = r
	N = *D(p.Add(a, u(l0)))
	x = base.F64_mul(base.F64_sqrt(base.F64_mul(r, d(0.5))), N)
	*D(p.Add(a, u(l0))) = x
	y = *D(p.Add(a, v(u(l0))+24))
	O = *D(p.Add(a, v(u(l0))+16))
	if base.F64_ne(O, d(0)) != 0 {
		goto e
	}
	*D(p.Add(a, u(w))) = base.F64_sqrt(y)
e:
	z = d(1)
	s = base.F64_sub(z, y)
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = s
	*D(p.Add(a, v(u(l0))+8)) = base.F64_div(z, x)
	if base.F64_ne(s, d(0)) != 0 {
		goto f
	}
	c = Fn41819(m, b+8, -6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 343597384271
	*I(p.Add(a, v(u(b))+36)) = 560609
	*I(p.Add(a, v(u(b))+32)) = 242682
	Fn41820(m, c, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
c:
	r = base.F64_add(f, f)
	goto d
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = base.F64_div(d(1), s)
	goto a
b:
	return
g:
	E = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10891920
	F = Fn8971(m, c+8)
	a = m.M
	G = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
}
func Fn42683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, h, C, X, q, E, Y, x, Z, aa, ab, ac, ad, ae, r, F i
	var af, s, ag, t, G, ah i
	var ai, aj, k, ak, L, c, al, am, an, ao, n, N, b, O, ap, aq d
	var ar, as, at, y, f, g, P, e, Q, o, R, S, w, T, H, U d
	var V, z, au, A, B, av, aw, ax, ay, l d
	var az, K j
	_, _ = ac, ad
	W = m.G0
	h = W - 32
	m.G0 = h
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	k = base.F64_add(ai, aj)
	if base.F64_le(base.F64_abs(k), d(1e-10)) == 0 {
		goto g
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = 0
h:
	m.G0 = h + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	C = -9
	c = k
j:
	X = m.G0
	q = X - 16
	m.G0 = q
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto k
	}
	if u(E) < 1044381696 {
		n = c
		goto b
	}
	al = Fn11988(m, c, d(0), 0)
	a = m.M
	n = al
b:
	m.G0 = q + 16
	N = base.F64_div(base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(base.F64_mul(c, c), base.F64_add(base.F64_mul(L, L), base.F64_mul(k, k))), d(-0.5)), n), base.F64_sub(base.F64_mul(k, base.F64_add(base.F64_mul(c, n), d(1))), c)), base.F64_add(base.F64_div(base.F64_sub(c, k), n), d(-1)))
	b = base.F64_sub(c, N)
	O = base.F64_abs(N)
	if base.F64_gt(O, d(1e-10)) == 0 {
		goto l
	}
	if C != 0 {
		C = C + 1
		c = b
		goto j
	}
l:
	*D(p.Add(a, u(l5))) = b
	if base.F64_gt(O, d(1e-10)) == 0 {
		goto m
	}
	x = Fn41819(m, h+16, -20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 429496729781
	*I(p.Add(a, v(u(h))+4)) = 573016
	*I(p.Add(a, u(h))) = 241894
	Fn41820(m, x, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	goto i
k:
	if !(u(E) < 2146435072) {
		n = base.F64_sub(c, c)
		goto b
	}
	Y = Fn11984(m, c, q)
	a = m.M
	am = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	ao = Fn11988(m, am, an, Y&1)
	a = m.M
	n = ao
	goto b
m:
	ap = *D(p.Add(a, u(l2)))
	ae = m.G0
	r = ae - 16
	m.G0 = r
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto o
	}
	if u(F) < 1044381696 {
		y = b
		goto c
	}
	aq = Fn11988(m, b, d(0), 0)
	a = m.M
	y = aq
c:
	m.G0 = r + 16
	f = base.F64_mul(ap, y)
	K = base.I64_reinterpret_f64(f)
	s = base.I32_wrap_i64(j(v(K)>>32)) & 2147483647
	if u(s) < 1072693248 {
		goto p
	}
	if s+-1072693248|base.I32_wrap_i64(K) != 0 {
		goto q
	}
	z = base.F64_add(base.F64_mul(f, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	ag = m.G0
	t = ag - 16
	m.G0 = t
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto r
	}
	if u(G) < 1045430272 {
		l = b
		goto a
	}
	au = Fn11985(m, b, d(0), 0)
	a = m.M
	l = au
a:
	m.G0 = t + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(z, l)
	goto h
e:
	return
n:
	ab = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10891920
	ac = Fn8971(m, x+8)
	a = m.M
	ad = Fn8959(m, x)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto e
o:
	if !(u(F) < 2146435072) {
		y = base.F64_sub(b, b)
		goto c
	}
	af = Fn11984(m, b, r)
	a = m.M
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	at = Fn11988(m, ar, as, af&1)
	a = m.M
	y = at
	goto c
p:
	if 1071644671 < u(s) {
		goto s
	}
	if u(s+-1048576) < 1044381696 {
		V = f
		goto f
	}
	g = base.F64_mul(f, f)
	z = base.F64_add(base.F64_mul(f, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), f)
	goto d
q:
	z = base.F64_div(d(0), base.F64_sub(f, f))
	goto d
f:
	z = V
	goto d
s:
	P = d(1)
	e = base.F64_mul(base.F64_sub(P, base.F64_abs(f)), d(0.5))
	Q = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), P))
	o = base.F64_sqrt(e)
	if u(s) < 1072640819 {
		goto t
	}
	R = base.F64_add(base.F64_mul(o, Q), o)
	H = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(R, R), d(-6.123233995736766e-17)))
u:
	if K < 0 {
		goto v
	}
	U = H
w:
	V = U
	goto f
t:
	S = d(0.7853981633974483)
	w = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & -4294967296)
	T = base.F64_div(base.F64_sub(e, base.F64_mul(w, w)), base.F64_add(o, w))
	H = base.F64_add(base.F64_sub(base.F64_sub(S, base.F64_add(w, w)), base.F64_sub(base.F64_mul(base.F64_add(o, o), Q), base.F64_sub(d(6.123233995736766e-17), base.F64_add(T, T)))), S)
	goto u
v:
	U = base.F64_neg(H)
	goto w
r:
	if !(u(G) < 2146435072) {
		l = base.F64_sub(b, b)
		goto a
	}
	ah = Fn11984(m, b, t)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	B = *D(p.Add(a, u(t)))
	switch ah & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	av = Fn11985(m, B, A, 1)
	a = m.M
	l = av
	goto a
z:
	ay = Fn11982(m, B, A)
	a = m.M
	l = base.F64_neg(ay)
	goto a
y:
	ax = Fn11985(m, B, A, 1)
	a = m.M
	l = base.F64_neg(ax)
	goto a
x:
	aw = Fn11982(m, B, A)
	a = m.M
	l = aw
	goto a
}
func Fn42903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ax, r, ay, az, w, ac, aA, aB, aC, x, ad, aD, ae, ap, aq, L i
	var y, N, aE, aF, aG, z, af, aH, aI, A, ag, aJ, aK, B, ah, aL i
	var aM, aN, C, ai, aO, aj, ar, as, O, E, P i
	var aP, aQ, aR, F, aS, aT, aU, aV, Q, R, aW, aX, aY, aZ, k, G d
	var a0, S, T, a1, a2, a3, a4, l, f, a5, at, H, a6, a7, a8, I d
	var a9, ak, c, ba, bb, bc, al, bd, au, b, be, bf, bg, bh, s, bi d
	var U, V, bj, bk, bl, bm, g, bn, W, X, bo, bp, bq, br, n, bs d
	var Y, Z, bt, bu, bv, bw, o, bx, by, bz, t, bA, aa, ab, bB, bC d
	var bD, bE, q, bF, h, J, bG, bH, bI, K, bJ, am, e d
	var av, an, aw, ao j
	ax = m.G0
	r = ax - 16
	m.G0 = r
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	F = Fn33775(m, aP, base.F64_add(aQ, aR))
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto i
	}
	aS = *D(p.Add(a, v(u(l0))+376))
	aT = *D(p.Add(a, u(l2)))
	aU = *D(p.Add(a, u(l3)))
	az = m.G0
	w = az - 16
	m.G0 = w
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto l
	}
	if u(ac) < 1044816030 {
		k = d(1)
		goto c
	}
	aV = Fn11982(m, F, d(0))
	a = m.M
	k = aV
c:
	m.G0 = w + 16
	G = Fn33775(m, aU, base.F64_sub(aT, aS))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto i
	}
	aC = m.G0
	x = aC - 16
	m.G0 = x
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto m
	}
	if u(ad) < 1044816030 {
		l = d(1)
		goto d
	}
	a0 = Fn11982(m, G, d(0))
	a = m.M
	l = a0
d:
	m.G0 = x + 16
	f = base.F64_sub(k, l)
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 8)))
	at = base.F64_add(k, l)
	H = base.F64_mul(a5, at)
	if base.F64_eq(H, H)&base.F64_eq(f, f) != 0 {
		goto n
	}
	c = base.F64_add(f, H)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_neg(c)
	ba = *D(p.Add(a, v(u(l0))+384))
	bb = Fn33775(m, base.F64_mul(at, ba), f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_mul(bb, bc)
	al = Fn42122(m, r+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto i
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = al
	bd = *D(p.Add(a, u(l3)))
	if base.F64_lt(bd, d(0)) == 0 {
		b = al
		goto o
	}
	au = base.F64_neg(al)
	*D(p.Add(a, u(l5))) = au
	b = au
o:
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8)))
	bf = *D(p.Add(a, v(u(l0))+400))
	bg = *D(p.Add(a, u(l4)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 8)))
	s = base.F64_sub(bg, bh)
	*D(p.Add(a, u(l4))) = s
	aG = m.G0
	z = aG - 16
	m.G0 = z
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto p
	}
	if u(af) < 1044816030 {
		g = d(1)
		goto e
	}
	bi = Fn11982(m, b, d(0))
	a = m.M
	g = bi
e:
	m.G0 = z + 16
	aI = m.G0
	A = aI - 16
	m.G0 = A
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto q
	}
	if u(ag) < 1044816030 {
		n = d(1)
		goto f
	}
	bn = Fn11982(m, s, d(0))
	a = m.M
	n = bn
f:
	m.G0 = A + 16
	aK = m.G0
	B = aK - 16
	m.G0 = B
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		goto r
	}
	if u(ah) < 1045430272 {
		o = b
		goto g
	}
	bs = Fn11985(m, b, d(0), 0)
	a = m.M
	o = bs
g:
	m.G0 = B + 16
	*D(p.Add(a, v(u(r))+8)) = base.F64_add(base.F64_mul(be, o), base.F64_mul(n, base.F64_mul(g, bf)))
	bx = Fn42012(m, r+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto i
	}
	*D(p.Add(a, u(l5))) = bx
	by = *D(p.Add(a, v(u(l0))+408))
	bz = *D(p.Add(a, v(u(l0))+400))
	t = *D(p.Add(a, u(l4)))
	aN = m.G0
	C = aN - 16
	m.G0 = C
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto s
	}
	if u(ai) < 1045430272 {
		q = t
		goto h
	}
	bA = Fn11985(m, t, d(0), 0)
	a = m.M
	q = bA
h:
	m.G0 = C + 16
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	h = base.F64_mul(g, q)
	J = base.F64_sub(base.F64_mul(n, base.F64_mul(g, by)), base.F64_mul(bz, o))
	if base.F64_eq(J, J)&base.F64_eq(h, h) != 0 {
		goto t
	}
	e = base.F64_add(h, J)
b:
	*D(p.Add(a, u(l4))) = base.F64_add(bF, e)
	m.G0 = r + 16
	return
i:
	return
l:
	if !(u(ac) < 2146435072) {
		k = base.F64_sub(F, F)
		goto c
	}
	aA = Fn11984(m, F, w)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	R = *D(p.Add(a, u(w)))
	switch aA & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aW = Fn11982(m, R, Q)
	a = m.M
	k = aW
	goto c
w:
	aZ = Fn11985(m, R, Q, 1)
	a = m.M
	k = aZ
	goto c
v:
	aY = Fn11982(m, R, Q)
	a = m.M
	k = base.F64_neg(aY)
	goto c
u:
	aX = Fn11985(m, R, Q, 1)
	a = m.M
	k = base.F64_neg(aX)
	goto c
m:
	if !(u(ad) < 2146435072) {
		l = base.F64_sub(G, G)
		goto d
	}
	aD = Fn11984(m, G, x)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	T = *D(p.Add(a, u(x)))
	switch aD & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	a1 = Fn11982(m, T, S)
	a = m.M
	l = a1
	goto d
z:
	a4 = Fn11985(m, T, S, 1)
	a = m.M
	l = a4
	goto d
y:
	a3 = Fn11982(m, T, S)
	a = m.M
	l = base.F64_neg(a3)
	goto d
x:
	a2 = Fn11985(m, T, S, 1)
	a = m.M
	l = base.F64_neg(a2)
	goto d
n:
	av = base.I64_reinterpret_f64(H)
	ae = base.I32_wrap_i64(j(v(av) >> 32))
	ap = base.I32_wrap_i64(av)
	if ae+-1072693248|ap == 0 {
		a6 = Fn11980(m, f)
		a = m.M
		c = a6
		goto a
	}
	aq = i(u(ae)>>30) & 2
	an = base.I64_reinterpret_f64(f)
	L = aq | base.I32_wrap_i64(j(v(an)>>63))
	y = base.I32_wrap_i64(j(v(an)>>32)) & 2147483647
	if y|base.I32_wrap_i64(an) != 0 {
		goto A
	}
	switch L {
	default:
		ak = f
	case 2:
		goto B
	case 3:
		goto C
	}
j:
	c = ak
	goto a
A:
	N = ae & 2147483647
	if N|ap != 0 {
		goto D
	}
	c = base.F64_copysign(d(1.5707963267948966), f)
	goto a
C:
	c = d(-3.141592653589793)
	goto a
B:
	c = d(3.141592653589793)
	goto a
D:
	if N != 2146435072 {
		goto E
	}
	if y == 2146435072 {
		a7 = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826144, 8)))
		c = a7
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826176, 8)))
	ak = a9
	goto j
E:
	if y == 2146435072 {
		goto F
	}
	if u(y) <= u(N+67108864) {
		goto G
	}
F:
	c = base.F64_copysign(d(1.5707963267948966), f)
	goto a
G:
	if aq == 0 {
		goto H
	}
	if u(y+67108864) < u(N) {
		I = d(0)
		goto I
	}
H:
	a8 = Fn11980(m, base.F64_abs(base.F64_div(f, H)))
	a = m.M
	I = a8
I:
	switch L {
	default:
		ak = I
		goto j
	case 1:
		goto J
	case 2:
		goto K
	case 3:
	}
	c = base.F64_add(base.F64_add(I, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
K:
	c = base.F64_sub(d(3.141592653589793), base.F64_add(I, d(-1.2246467991473532e-16)))
	goto a
J:
	c = base.F64_neg(I)
	goto a
p:
	if !(u(af) < 2146435072) {
		g = base.F64_sub(b, b)
		goto e
	}
	aH = Fn11984(m, b, z)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	V = *D(p.Add(a, u(z)))
	switch aH & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	bj = Fn11982(m, V, U)
	a = m.M
	g = bj
	goto e
N:
	bm = Fn11985(m, V, U, 1)
	a = m.M
	g = bm
	goto e
M:
	bl = Fn11982(m, V, U)
	a = m.M
	g = base.F64_neg(bl)
	goto e
L:
	bk = Fn11985(m, V, U, 1)
	a = m.M
	g = base.F64_neg(bk)
	goto e
q:
	if !(u(ag) < 2146435072) {
		n = base.F64_sub(s, s)
		goto f
	}
	aJ = Fn11984(m, s, A)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	X = *D(p.Add(a, u(A)))
	switch aJ & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	bo = Fn11982(m, X, W)
	a = m.M
	n = bo
	goto f
Q:
	br = Fn11985(m, X, W, 1)
	a = m.M
	n = br
	goto f
P:
	bq = Fn11982(m, X, W)
	a = m.M
	n = base.F64_neg(bq)
	goto f
O:
	bp = Fn11985(m, X, W, 1)
	a = m.M
	n = base.F64_neg(bp)
	goto f
r:
	if !(u(ah) < 2146435072) {
		o = base.F64_sub(b, b)
		goto g
	}
	aL = Fn11984(m, b, B)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	Z = *D(p.Add(a, u(B)))
	switch aL & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	bt = Fn11985(m, Z, Y, 1)
	a = m.M
	o = bt
	goto g
T:
	bw = Fn11982(m, Z, Y)
	a = m.M
	o = base.F64_neg(bw)
	goto g
S:
	bv = Fn11985(m, Z, Y, 1)
	a = m.M
	o = base.F64_neg(bv)
	goto g
R:
	bu = Fn11982(m, Z, Y)
	a = m.M
	o = bu
	goto g
s:
	if !(u(ai) < 2146435072) {
		q = base.F64_sub(t, t)
		goto h
	}
	aO = Fn11984(m, t, C)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	ab = *D(p.Add(a, u(C)))
	switch aO & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	bB = Fn11985(m, ab, aa, 1)
	a = m.M
	q = bB
	goto h
W:
	bE = Fn11982(m, ab, aa)
	a = m.M
	q = base.F64_neg(bE)
	goto h
V:
	bD = Fn11985(m, ab, aa, 1)
	a = m.M
	q = base.F64_neg(bD)
	goto h
U:
	bC = Fn11982(m, ab, aa)
	a = m.M
	q = bC
	goto h
t:
	aw = base.I64_reinterpret_f64(J)
	aj = base.I32_wrap_i64(j(v(aw) >> 32))
	ar = base.I32_wrap_i64(aw)
	if aj+-1072693248|ar == 0 {
		bG = Fn11980(m, h)
		a = m.M
		e = bG
		goto b
	}
	as = i(u(aj)>>30) & 2
	ao = base.I64_reinterpret_f64(h)
	O = as | base.I32_wrap_i64(j(v(ao)>>63))
	E = base.I32_wrap_i64(j(v(ao)>>32)) & 2147483647
	if E|base.I32_wrap_i64(ao) != 0 {
		goto X
	}
	switch O {
	default:
		am = h
	case 2:
		goto Y
	case 3:
		goto Z
	}
k:
	e = am
	goto b
X:
	P = aj & 2147483647
	if P|ar != 0 {
		goto aa
	}
	e = base.F64_copysign(d(1.5707963267948966), h)
	goto b
Z:
	e = d(-3.141592653589793)
	goto b
Y:
	e = d(3.141592653589793)
	goto b
aa:
	if P != 2146435072 {
		goto ab
	}
	if E == 2146435072 {
		bH = *D(p.Add(a, base.MemoryEA(m, v(u(O<<3)), 9826144, 8)))
		e = bH
		goto b
	}
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(O<<3)), 9826176, 8)))
	am = bJ
	goto k
ab:
	if E == 2146435072 {
		goto ac
	}
	if u(E) <= u(P+67108864) {
		goto ad
	}
ac:
	e = base.F64_copysign(d(1.5707963267948966), h)
	goto b
ad:
	if as == 0 {
		goto ae
	}
	if u(E+67108864) < u(P) {
		K = d(0)
		goto af
	}
ae:
	bI = Fn11980(m, base.F64_abs(base.F64_div(h, J)))
	a = m.M
	K = bI
af:
	switch O {
	default:
		am = K
		goto k
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
	}
	e = base.F64_add(base.F64_add(K, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
ah:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(K, d(-1.2246467991473532e-16)))
	goto b
ag:
	e = base.F64_neg(K)
	goto b
}
func Fn43040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, g, K, z, h, j, A, L, k, B, d, C, D, e, l, E i
	var n, F, o, c, N, b, q, G, r, O, H, J, s, f, t, w i
	var P, Q, x i
	y = l0 + 4
	if y != l1 {
		if l1+4 != l2 {
			k = l1 - l0
			B = 2
			d = k >> (uint(B) % 32)
			C = l2 - l1
			D = C >> (uint(B) % 32)
			if d == D {
				f = 0
				for {
					t = l0 + f
					if t == l1 {
						x = l1
						break
					}
					w = l1 + f
					if w == l2 {
						x = l1
						break
					}
					P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					*I(p.Add(a, u(t))) = Q
					*I(p.Add(a, u(w))) = P
					f = f + 4
					continue
					break
				}
			} else {
				l = D
				n = d
				e = l
				E = n
				for {
					F = base.I32_rem_s(E, e)
					if F != 0 {
						l = F
						n = e
						e = l
						E = n
						continue
					}
					break
					break
				}
				o = l0 + e<<2
				for {
					if o != l0 {
						c = o + -4
						N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
						q = c + k
						r = c
						b = q
						G = r
						for {
							O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
							*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = O
							H = 2
							J = (l2 - b) >> (uint(H) % 32)
							if d < J {
								s = b + k
							} else {
								s = l0 + (d-J)<<(uint(H)%32)
							}
							if s != c {
								q = s
								r = b
								b = q
								G = r
								continue
							}
							break
							break
						}
						*I(p.Add(a, u(b))) = N
						o = c
						continue
					}
					break
					break
				}
				x = l0 + C
			}
			return x
		}
		h = l2 + -4
		j = h - l0
		A = l2 - j
		L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if h == l0 {
		} else {
			if j == 0 {
			} else {
				base.MemoryCopy(m, A, l0, j)
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = L
		return A
	}
	g = l2 - l1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == l1 {
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, l0, y, g)
		}
	}
	z = l0 + g
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = K
	return z
}
func Fn44178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, y, z, n, o, A, C, D, E, q, e, F, d, r, g, s i
	var t, G, K, L, N, O, P, w, Q, x, R, S, T, l, V, W i
	var X i
	var c, Y, Z j
	_, _, _, _ = z, S, T, V
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 2))) = h(f)
	c = 0
	*J(p.Add(a, v(u(l0))+208)) = c
	*I(p.Add(a, v(u(l0))+200)) = f
	*I(p.Add(a, v(u(l0))+192)) = 9
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = l2
	*I(p.Add(a, v(u(l0))+232)) = l4
	*I(p.Add(a, v(u(l0))+228)) = l3
	*I(p.Add(a, v(u(l0))+136)) = 11009564
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+144)) = c
	*J(p.Add(a, v(u(l0))+176)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = c
	*I(p.Add(a, v(u(l0))+236)) = y
	z = 11001932
	n = *I(p.Add(a, base.MemoryEA(m, 11001932, 0, 4)))
	*I(p.Add(a, u(l0))) = n
	o = -12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 11001932, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+o)), 0, 4)))
	*J(p.Add(a, v(u(l0))+28)) = 1
	*I(p.Add(a, v(u(l0))+64)) = l1
	if l5 != 0 {
		goto a
	}
	q = 1
b:
	*I(p.Add(a, v(u(l0))+24)) = q
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	F = 1
	*B(p.Add(a, v(u(l0))+8)) = b(F)
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = 11011844
	d = l0 + E
	r = *I(p.Add(a, v(u(l1))+v(k[23])))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = r
	*I(p.Add(a, v(u(l0))+44)) = d + 88
	*I(p.Add(a, v(u(l0))+40)) = d + 40
	*I(p.Add(a, v(u(l0))+16)) = r
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[24]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	*J(p.Add(a, v(u(d))+40)) = Z
	g = *I(p.Add(a, v(u(l0))+40))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 2))) = h(e)
	*J(p.Add(a, v(u(g))+32)) = 0
	s = *I(p.Add(a, k[25]))
	*I(p.Add(a, u(l0))) = s
	t = -12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 4)))
	K = *I(p.Add(a, k[26]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4))) = K
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0+N)), 92, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))) = b(base.B2i32(O != e))
	*I(p.Add(a, v(u(l0))+136)) = 11001920
	*I(p.Add(a, u(l0))) = 11001800
	*I(p.Add(a, v(u(l0))+132)) = 11001900
	P = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4))) = 17
	w = 18376516
	Q = i(*B(p.Add(a, base.MemoryEA(m, 18376516, 0, 1))))
	if Q&15 != 0 {
		goto c
	}
	x = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if R == x {
		goto d
	}
c:
	S = Fn9547(m, w, 0)
	a = m.M
d:
	T = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18379684, 4)))
	*I(p.Add(a, k[27])) = l + 1
	V = Fn9550(m, 18376516)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[28]))) = l
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+X)), 100, 4))) = l
	return l0
a:
	q = 2
	goto b
}
func Fn44216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, Y, Z, o, aa, y, z, ab, ac, A, ad, C, ae, af, ag, q i
	var r, s, ah, ai, aj, ak, al, am, t, an, ao, ap, D, aq, E, ar i
	var F, as, at, au, G, c, av, aw, K, ax, ay, w, L, d, az, f i
	var g, N, aA, aB, aC, O, l, aD, P, Q, aE, aF, R, n, T, aG i
	var x, aH, aI, U, aJ, V i
	var W, X j
	_, _, _, _ = aA, aB, aG, aH
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	o = Fn44217(m, e, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if 150 < e {
		goto h
	}
	if u(e+-120) < 2 {
		goto d
	}
	switch e + -137 {
	case 0, 4:
		goto d
	case 1, 2, 3:
		goto a
	default:
	}
	if e != 123 {
		goto a
	}
d:
	z = 1
	ab = *I(p.Add(a, v(u(l0))+20))
	if ab != z {
		goto a
	}
	q = 0
	r = z
	s = 2
e:
	ah = *I(p.Add(a, v(u(l0))+64))
	ai = *I(p.Add(a, v(u(l0))+136))
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	t = Fn52568(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if ap < 0 {
		goto i
	}
	D = t
j:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6368, 1))))
	if aq != 0 {
		goto k
	}
	E = 768086
l:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 1))))
	if ar != 0 {
		goto m
	}
	F = E
n:
	as = *I(p.Add(a, v(u(l0))+40))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	Fn44218(m, s, e, l1, ah, ai, D, F, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+64))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8964, 4)))
	av = *I(p.Add(a, v(u(G))+1024))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 1096, 4)))
	if aw != 2 {
		goto o
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = K
	ax = *I(p.Add(a, v(u(c))+632))
	ay = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = K + ax + ay
o:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = w
	*I(p.Add(a, v(u(c))+44)) = w
	*I(p.Add(a, v(u(c))+52)) = w
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	L = *I(p.Add(a, v(u(l0))+64))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8964, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if az != 3 {
		goto p
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = f
	*I(p.Add(a, v(u(d))+588)) = f
	*B(p.Add(a, v(u(d))+76)) = b(f)
	*H(p.Add(a, v(u(d))+68)) = h(f)
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = X
	*I(p.Add(a, v(u(d))+72)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = f
p:
	g = 0
	*B(p.Add(a, v(u(L))+v(k[29]))) = b(g)
	N = l1 + 4
	aA = Fn9546(m, N)
	a = m.M
	*B(p.Add(a, v(u(l1))+1060)) = b(g)
	*B(p.Add(a, v(u(l1))+36)) = b(g)
	*I(p.Add(a, v(u(l1))+32)) = g
	aB = Fn9550(m, N)
	a = m.M
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8412, 1))))
	if aC != 1 {
		goto f
	}
	O = 1
	l = 0
q:
	if O&1 == 0 {
		goto r
	}
	aD = *I(p.Add(a, v(u(l1))+v(k[30])))
	P = *I(p.Add(a, v(u(l1))+v(k[31])))
	if P < 0 {
		goto s
	}
	Q = P
t:
	R = Q
u:
	if u(R) <= u(l) {
		goto f
	}
	n = Fn44061(m, l1, l)
	a = m.M
	T = n + 4
	aG = Fn9546(m, T)
	a = m.M
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1060, 1))) = b(x)
	*B(p.Add(a, v(u(n))+36)) = b(x)
	*I(p.Add(a, v(u(n))+32)) = x
	aH = Fn9550(m, T)
	a = m.M
	aI = i(*B(p.Add(a, v(u(l1))+v(k[32]))))
	O = aI
	l = l + 1
	goto q
g:
	return V
b:
	aJ = *I(p.Add(a, u(l2)))
	V = aJ
	goto g
c:
	return 0
a:
	if o != 1237 {
		goto v
	}
	q = 1
	r = 0
	s = 3
	goto e
h:
	y = e + -151
	if 12 < u(y) {
		goto a
	}
	if i(1)<<(uint(y)%32)&4099 == 0 {
		goto a
	}
	goto d
v:
	ac = 0
	A = 1
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 18385180, 1))))
	if ad != A {
		goto b
	}
	C = 3
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18385184, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+i(u(o)>>(uint(C)%32)))), 0, 1))))
	if i(u(ag)>>(uint(o&7)%32))&1 == ae {
		goto b
	}
	q = A
	r = ac
	s = C
	goto e
i:
	D = ao
	goto j
k:
	E = l1 + 6368
	goto l
m:
	F = 970390
	goto n
w:
	U = 0
	*I(p.Add(a, u(l2))) = U
	if r == U {
		V = q
		goto g
	}
	goto b
f:
	goto w
r:
	aE = *I(p.Add(a, v(u(l1))+v(k[33])))
	aF = *I(p.Add(a, v(u(l1))+v(k[34])))
	R = (aE - aF) >> 2
	goto u
s:
	Q = aD
	goto t
}
func Fn44719(m *base.Module, l0 int32, l1 int32) {
	var r u
	a := m.M
	var s, c, t, w, x, y, e, z, n, A, C, f, D, E, F, G i
	var H, d, K, o, L, N, g, O, P, Q, h, l, R, S, T, W i
	var X, Y, q, Z, aa, ab, ac, ad, ae, af j
	_, _, _, _, _ = F, N, P, S, T
	s = m.G0
	c = s - 32
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6864, 1))))
	if t != 0 {
		goto c
	}
	X = *J(p.Add(a, v(u(l1))+v(k[35])))
	w = Fn44729(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8)))))
	q = 9223372036854775807
	if v(X&q) <= v(Y&q) {
		goto b
	}
	e = Fn44729(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn44757(m, c+16, e+24, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	*J(p.Add(a, v(u(e))+72)) = aa + 1
	C = *I(p.Add(a, v(u(e))+40))
	ab = Z & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), v(ab))
	f = Fn44729(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	F = 0
	ac = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, E, i(0), 8)))))
	G = *I(p.Add(a, v(u(f))+20))
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8)))))
	if (ac^ad)&9223372036854775807 == 0 {
		goto b
	}
	Fn44728(m, c+16, f, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *J(p.Add(a, v(u(c))+24))
	af = *J(p.Add(a, v(u(c))+16))
	if (ae^af)&9223372036854775807 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = 526
	*I(p.Add(a, v(u(c))+8)) = 509051
	d = l0 + 432
	*I(p.Add(a, v(u(c))+4)) = d
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if K&15 != 0 {
		goto d
	}
	o = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if L == o {
		goto e
	}
d:
	N = Fn9547(m, d, 0)
	a = m.M
e:
	g = l0 + 380
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if O != 0 {
		goto f
	}
	P = Fn9521(m, g, -1)
	a = m.M
g:
	T = Fn9550(m, d)
	a = m.M
b:
	W = 1
	*B(p.Add(a, v(u(l1))+v(k[36]))) = b(W)
c:
	m.G0 = c + 32
	return
a:
	return
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if Q == 0 {
		goto h
	}
	h = l0 + 388
i:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(l), base.Ui32(l+1)))
	if l != R {
		goto i
	}
	S = Fn9368(m, h, 2147483647)
	a = m.M
h:
	goto g
}
func Fn44841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z u
	a := m.M
	var aa, c, g, z, ab, A, ac, ad, d, C, ae, af, ag, ah, ai, aj i
	var k, e, ak, D, o, E, q, al, am, r, an, ao, F, G, K, ap i
	var L, aq, s, N, ar, l, as, t, O, n, P, at, w, Q, x, au i
	var av, aw, ax, ay, az, R i
	var aA, aB, aC, f, T, V, W, y, X, Y j
	_, _, _ = ab, am, an
	aa = m.G0
	c = aa - 32
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = l3 & base.B2i32(g != 0)
	if z == 1 {
		ab = Fn9559(m, g+4, 0)
		a = m.M
	}
	A = 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad<<2+-4)), 0, 4)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aB
	C = c + 16
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if ae < 0 {
		goto c
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aC
	R = 24
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 4))) = af
d:
	if z == 0 {
		goto a
	}
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aj)
	k = g + 4
e:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	D = 0
	o = e & 2147483647
	if o == 1 {
		goto f
	}
	E = e + -1
g:
	if o == 2147483647 {
		goto h
	}
	q = E
i:
	al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(e), base.Ui32(q)))
	if e != al {
		goto e
	}
	if q != 0 {
		goto a
	}
	if ak != 0 {
		goto j
	}
	if -1 < e {
		goto a
	}
j:
	am = Fn9368(m, k, o)
	a = m.M
a:
	r = 1028868
	an = Fn65747(m, c, l2)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if F < 0 {
		goto k
	}
	G = F
l:
	if G != 0 {
		goto m
	}
	s = 36
n:
	N = l2 + s
	ar = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(ar)
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = N + 1
	as = m.G0
	t = as - 16
	m.G0 = t
	if !(-1 < f) {
	}
	O = Fn65655(m, t+15, f)
	a = m.M
	n = l + O
	if O&1 != 0 {
		goto o
	}
	w = n
	W = f
p:
	if u(w) <= u(l) {
		goto q
	}
	Q = w
	y = W
r:
	x = Q + -2
	X = 100
	Y = base.I64_div_u_s(y, X)
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(y-Y*X)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(au)
	if u(l) < u(x) {
		Q = x
		y = Y
		goto r
	}
q:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(av)
	m.G0 = t + 16
	ax = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ax {
		goto s
	}
	ay = *I(p.Add(a, v(u(c))+16))
	az = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ay, az&2147483647)
	a = m.M
s:
	m.G0 = c + 32
	return s - l + n + 1
b:
	Fn52199(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *I(p.Add(a, v(u(d))+16))
	ah = *I(p.Add(a, v(u(d))+20))
	Fn7948(m, C, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto d
	}
t:
	return 0
f:
	E = D
	goto g
h:
	q = D
	goto i
m:
	K = Fn9478(m, r)
	a = m.M
	if K == 0 {
		goto u
	}
	base.MemoryCopy(m, l2+36, r, K)
u:
	ap = Fn9478(m, r)
	a = m.M
	L = ap + 36
	aq = Fn65732(m, c+16, l2+L)
	a = m.M
	s = L + aq
	goto n
k:
	G = ao
	goto l
o:
	P = n + -1
	T = 10
	V = base.I64_div_u_s(f, T)
	at = base.I32_wrap_i64(f-V*T) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(at)
	w = P
	W = V
	goto p
}
func Fn44883(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn44927(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, n, o, q, r, s, d, t, G, e, H, w, K, x, y i
	var L, z, N, O, c, P, Q, R, T, U, V, f, A, W, X, B i
	var g, C, h, k, Y, l, D, E i
	var Z, aa, ab j
	_ = H
	F = m.G0
	b = F - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = n + 52
	if o == q {
		goto b
	}
	r = l0 + 44
	s = b + 16
	d = o
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, v(u(l0))+40))
	H = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	w = e
e:
	if w < t {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if e < 0 {
		goto f
	}
	x = r
g:
	y = t << 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x+y+-4)), 0, 4)))
	if L == 0 {
		goto a
	}
	z = 8
	N = *I(p.Add(a, v(u(l0))+32))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(O+y+-4)), 0, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aa
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if P < 0 {
		goto h
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ab
	E = 24
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 4))) = Q
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if f < 0 {
		goto j
	}
	A = f
k:
	if -1 < f {
		goto l
	}
	W = *I(p.Add(a, v(u(b))+16))
	X = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, W, X&2147483647)
	a = m.M
l:
	if A == 0 {
		goto a
	}
	D = 1
m:
	m.G0 = b + 32
	return D
b:
	D = 0
	goto m
a:
	B = *I(p.Add(a, v(u(d))+4))
	if B == 0 {
		goto n
	}
	g = B
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C != 0 {
		g = C
		goto o
	}
	l = g
p:
	if l != q {
		d = l
		goto c
	}
	goto b
d:
	w = G
	goto e
f:
	x = K
	goto g
h:
	R = *I(p.Add(a, v(u(c))+16))
	T = *I(p.Add(a, v(u(c))+20))
	Fn7948(m, s, R, T)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto i
	}
	return 0
j:
	A = V
	goto k
n:
	h = d
q:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != Y {
		h = k
		goto q
	}
	l = k
	goto p
}
func Fn45266(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn45698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, r, B, d, s, e, f, t, C, g, w, b, h, j, k i
	var D, c, l, E, F, G, H, J, n, o, x, y, z i
	if l1 == 0 {
		goto e
	}
	q = Fn45699(m, l0+8, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	if r == 0 {
		d = q
		goto g
	}
	Fn9058(m, r)
	a = m.M
	B = *I(p.Add(a, u(l0)))
	d = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	s = l1 << 2
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), s)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	b = w
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	n = b
	o = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		b = x
		h = n
		j = o
		goto j
	}
a:
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto m
	}
	Fn9058(m, y)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
f:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	C = base.I32_rem_u_s(f, l1)
	g = C
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	D = base.I32_rem_u_s(k, l1)
	c = D
	goto c
l:
	l = d + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	F = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = F
	G = *I(p.Add(a, u(l)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	J = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn45854(m *base.Module) int32 {
	var af u
	a := m.M
	var ag, ah, o, ai, aj, x, c, y, q, O, r, z, ak, f, P, Q i
	var al, am, s, R, A, an, g, S, T, ao, C, ap, d, e, D, V i
	var t, E, aq, h, W, X, ar, j, Y, F, as, at, au, av, l, Z i
	var G, aa, H, K, aw, ab, ax, ac, w, n, ay, ad, L, ae, N, az i
	var aA i
	_, _, _, _, _ = aj, ak, an, aq, aA
	ag = 0
	ah = m.G0
	o = ah - 16
	m.G0 = o
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	aj = Fn9559(m, ai+4, ag)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = 4294967296
	x = 0
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+8+x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if y == 0 {
		goto a
	}
	q = 18381848
	O = q
	r = y
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	ak = base.B2i32(z < c)
	if z < c {
		goto j
	}
	f = r
k:
	if z < c {
		goto l
	}
	P = 0
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r+P)), 0, 4)))
	if Q != 0 {
		O = f
		r = Q
		goto i
	}
	if f != q {
		goto n
	}
o:
	s = y
	R = q
p:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	an = base.B2i32(A < c)
	if A < c {
		goto q
	}
	g = s
r:
	if A < c {
		goto s
	}
	S = 0
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s+S)), 0, 4)))
	if T != 0 {
		s = T
		R = g
		goto p
	}
	if g == q {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if c < ao {
		goto a
	}
	C = g + 24
d:
	ap = *I(p.Add(a, k[37]))
	d = C
	e = ap
e:
	D = 18382896
	if e == 0 {
		j = D
		goto b
	}
	V = 18381848
	t = e
u:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	aq = base.B2i32(E < c)
	if E < c {
		goto v
	}
	h = t
w:
	if E < c {
		goto x
	}
	W = 0
y:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t+W)), 0, 4)))
	if X != 0 {
		V = h
		t = X
		goto u
	}
	if h == 18381848 {
		j = D
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if c < ar {
		j = D
		goto b
	}
	j = h + 24
b:
	if d == j {
		goto z
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if Y == 0 {
		l = e
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 7988, 4)))
	if F == 0 {
		l = e
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1496, 1))))
	if as != 1 {
		l = e
		goto c
	}
	at = Fn43638(m, F+1856)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto A
	}
	if at != 0 {
		goto f
	}
	av = *I(p.Add(a, k[37]))
	l = av
c:
	Z = *I(p.Add(a, v(u(d))+4))
	if Z == 0 {
		goto B
	}
	G = Z
C:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aa != 0 {
		G = aa
		goto C
	}
	d = G
	e = l
	goto e
D:
	ax = 0
	ac = *I(p.Add(a, k[38]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ax)
	w = ac + 4
E:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ad = 0
	L = n & 2147483647
	if L == 1 {
		goto F
	}
	ae = n + -1
G:
	if L == 2147483647 {
		goto H
	}
	N = ae
I:
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(n), base.Ui32(N)))
	if n != az {
		goto E
	}
	if N != 0 {
		goto g
	}
	if ay != 0 {
		goto J
	}
	if -1 < n {
		goto g
	}
J:
	aA = Fn9368(m, w, L)
	a = m.M
g:
	m.G0 = o + 16
	return base.B2i32(d != j)
a:
	C = 18382896
	goto d
j:
	f = O
	goto k
l:
	P = 4
	goto m
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if c < al {
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	C = am
	goto d
q:
	g = R
	goto r
s:
	S = 4
	goto t
f:
	goto D
z:
	ab = x + 4
	if ab != 8 {
		x = ab
		goto h
	}
	goto f
v:
	h = V
	goto w
x:
	W = 4
	goto y
A:
	return 0
B:
	H = d
K:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if base.B2i32(H == aw) == 0 {
		H = K
		goto K
	}
	d = K
	e = l
	goto e
F:
	ae = ad
	goto G
H:
	N = ad
	goto I
}
func Fn46549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, D, l, n, E, o, q, F, G, H, r, J, K, L, N i
	var O, s, P, t, d, w, Q, R, x, T, y, e, f, z, g, A i
	var h, k, U i
	var V j
	_, _ = D, L
	C = m.G0
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	D = base.B2i32(c < 0)
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+8))
	if 10 < u(l1) {
		goto d
	}
	E = *I(p.Add(a, u(l0)))
	y = 1
	e = i(u(n) >> 24)
	f = E
	z = l
	g = l0
e:
	if base.I32_extend8_s(e) < 0 {
		goto f
	}
	A = e & 255
g:
	h = A + 1
	if h == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, h)
b:
	if y == 0 {
		goto h
	}
	Fn9058(m, f)
	a = m.M
h:
	if c < 0 {
		goto i
	}
	k = c
j:
	if u(l1) < 11 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l0))+8)) = l1 + 1 | -2147483648
	return
c:
	return
d:
	o = l1 + 1
	if c < 0 {
		goto l
	}
	q = 10
m:
	if u(l1) <= u(q) {
		goto n
	}
	F = Fn11139(m, l0, o, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, v(u(l0))+11)))
	d = H
	w = F
o:
	Q = *I(p.Add(a, u(l0)))
	R = base.B2i32(base.I32_extend8_s(d) < 0)
	if base.I32_extend8_s(d) < 0 {
		goto p
	}
	x = l0
q:
	T = *I(p.Add(a, v(u(l0))+4))
	y = R
	e = d
	f = x
	z = T
	g = w
	goto e
n:
	r = Fn11139(m, l0, o, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto r
	}
	s = *I(p.Add(a, v(u(l0))+8))
	P = i(*S(p.Add(a, v(u(l0))+11)))
	if P < 0 {
		goto s
	}
	t = 10
t:
	if u(t) < u(l1) {
		goto u
	}
	d = i(u(s) >> 24)
	w = r
	goto o
l:
	q = n&2147483647 + -1
	goto m
a:
	return
r:
	K = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if K != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = C
	L = Fn9042(m, i(V))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
u:
	Fn9058(m, r)
	a = m.M
	return
s:
	t = s&2147483647 + -1
	goto t
p:
	x = Q
	goto q
f:
	A = z
	goto g
i:
	k = l
	goto j
k:
	U = k & 127
	*B(p.Add(a, v(u(l0))+11)) = b(U)
	goto c
}
func Fn48006(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, k, d, l, c, o, q, r, s, t, f, w, x, y, z, A i
	var C, D, g, E, F, G, H, K, L, N, e, O, P, Q, R, T i
	var U, V, W i
	var h, X, Y, Z j
	_ = r
	n = m.G0
	k = 16
	d = n - k
	m.G0 = d
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = h
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	l = l0 + 44
	base.MemoryFill(m, l, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11028328
	c = l0 + 4
	o = Fn46604(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn12400(m, l0+8, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))) = b(t)
	f = Fn11138(m, d+4, 803318)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn25388(m, l, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, u(f)))
	Fn9058(m, D)
	a = m.M
c:
	g = Fn11138(m, d+4, 1493330)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn25388(m, l0+56, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < V {
		goto e
	}
	W = *I(p.Add(a, u(g)))
	Fn9058(m, W)
	a = m.M
e:
	m.G0 = d + 16
	return l0
a:
	L = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11028376
	N = m.G0
	e = N - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < O {
		goto f
	}
	P = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, P)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 44
	Fn23093(m, e+12)
	a = m.M
	Q = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, Q)
	a = m.M
	R = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, R)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	T = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < T {
		goto g
	}
	U = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, U)
	a = m.M
g:
	m.G0 = e + 16
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	return 0
b:
	y = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(f)))
	Fn9058(m, A)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
d:
	G = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, u(g)))
	Fn9058(m, K)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn50966(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c j
	var f, e i
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = d
	*J(p.Add(a, v(u(l0))+48)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8))) = d
	f = 0
	*B(p.Add(a, v(u(l0))+96)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = d
	base.MemoryFill(m, l0+104, i(0), i(57))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 4))) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 8))) = c
	*B(p.Add(a, v(u(l0))+216)) = b(e)
	*J(p.Add(a, v(u(l0))+208)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+236)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+256)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 8))) = c
	*B(p.Add(a, v(u(l0))+272)) = b(e)
	*J(p.Add(a, v(u(l0))+264)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 8))) = c
	*B(p.Add(a, v(u(l0))+304)) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+313)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+329)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = c
	*B(p.Add(a, v(u(l0))+340)) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+352)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+360)), 0, 8))) = c
	return l0
}
func Fn51689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, N, O, r, s, P, Q, R, t, S, h, w, f, x, T, y i
	var b, z, U, k, A, V, B, W, X, Y, c, Z, aa, ab, C, ac i
	var ad, ae, D, af, ag, E, ah, l, F, g, G, ai, H, d, K, aj i
	var n, ak, L, al, am, an, e, ao, ap, aq, o i
	var ar, as j
	q = 1
	N = Fn48757(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		o = q
		goto b
	}
	r = l1 + 12
	s = Fn48589(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	t = m.T0[R].(func(*base.Module, i) i)(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = l1 + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if w == 0 {
		goto c
	}
	f = w
	x = h
e:
	T = Fn25398(m, f+16, t)
	a = m.M
	y = base.I32_extend8_s(T)
	if y < 0 {
		goto f
	}
	b = f
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(y)>>29)&4)), 0, 4)))
	if z != 0 {
		f = z
		x = b
		goto e
	}
	if b == h {
		goto c
	}
	U = Fn25398(m, t, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(U) {
		k = b
		goto h
	}
c:
	k = h
h:
	A = l1 + 16
	if k != A {
		goto i
	}
	B = 0
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 60, 4)))
	ar = m.T0[X].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ar
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
k:
	aa = Fn46120(m, l0+232, l0, l1, B, c, 22303)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		o = q
		goto b
	}
	C = Fn48580(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-60)), 0, 4)))
	D = C + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	E = m.T0[ag].(func(*base.Module, i) i)(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = l1 + 16
	F = *I(p.Add(a, v(u(r))+4))
	if F == 0 {
		goto d
	}
	g = F
	G = l
l:
	ai = Fn25398(m, g+16, E)
	a = m.M
	H = base.I32_extend8_s(ai)
	if H < 0 {
		goto m
	}
	d = g
n:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(H)>>29)&4)), 0, 4)))
	if K != 0 {
		g = K
		G = d
		goto l
	}
	if d == l {
		goto d
	}
	aj = Fn25398(m, E, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(aj) {
		n = d
		goto o
	}
d:
	n = l
o:
	if n != A {
		goto p
	}
	L = 0
q:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 60, 4)))
	as = m.T0[am].(func(*base.Module, i) j)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = Fn9013(m, 24, 9685386)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = as
	*J(p.Add(a, v(u(e))+4)) = 0
	*I(p.Add(a, u(e))) = 11027352
r:
	ap = Fn46115(m, l0+256, l0, l1, L, e, 22304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = ap
b:
	return o
a:
	return 0
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	B = V
	goto j
f:
	b = x
	goto g
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	L = ak
	goto q
m:
	d = G
	goto n
}
func Fn53388(m *base.Module, l0 int32) {
	a := m.M
	var h, b, l, g, c, n, o, q, r, s, t, w, x, y, d, e i
	var z, A, C, D, E, F, G, H, K, L, N, O, P, Q, f i
	var R j
	_, _ = t, K
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn53366(m, l0, 8175)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = l0 + 68
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c != 0 {
		goto d
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(116))
	if o != 1 {
		goto e
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(116), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = w + 1
e:
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, v(u(b))+4))
	d = y
f:
	if d != x {
		goto g
	}
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+8)) = e
	Fn9058(m, e)
	a = m.M
h:
	m.G0 = b + 16
	return
a:
	Q = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	Fn9058(m, f)
	a = m.M
i:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
d:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if N&4 == 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(c))+72)))
	if O != 0 {
		goto b
	}
	Fn53491(m, b+4, c+20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	g = c + 204
	goto c
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn53366(m, l0, 8189)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn53465(m, l0, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(D))
	E = base.AtomicLoad32_8u(m, l0, i(116))
	if E != 1 {
		goto j
	}
	F = 0
	base.AtomicStore32_8(m, l0, i(116), F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = L + 1
j:
	d = d + 4
	goto f
}
func Fn53482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, j, r, P, z, Q, l, R, s, t, A, B, S, C, D, E i
	var F, G, w, T, V, n, H, d, b, e, J, W, o, X, K, L i
	var g, h, Y, x, Z, N, c, aa, q, f, ab, y, ac, ad, ae, af i
	var ag, ah, ai, aj i
	_ = ah
	O = m.G0
	j = O - 16
	m.G0 = j
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(P+l0&3<<2)), 256, 4)))
	Fn53366(m, z, 7358)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	n = z
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l0
	H = n + 4
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	J = base.I32_popcnt(b)
	if 1 < u(J) {
		goto h
	}
	o = (b + -1) & e
c:
	X = *I(p.Add(a, u(H)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X+o<<2)), 0, 4)))
	if K == 0 {
		c = d
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		c = d
		goto a
	}
	g = L
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == h {
		goto j
	}
	if 1 < u(J) {
		goto k
	}
	x = h & (b + -1)
d:
	if x != o {
		c = d
		goto a
	}
l:
	N = *I(p.Add(a, u(g)))
	if N != 0 {
		g = N
		goto i
	}
	c = d
a:
	if c != 0 {
		goto m
	}
	q = 0
	f = n
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	y = ab + l2
	if u(l1) < u(y) {
		goto n
	}
	if l2 == -1 {
		goto o
	}
	*I(p.Add(a, v(u(q))+116)) = y
n:
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(88), 4))), u(ac))
	ad = base.AtomicLoad32_8u(m, f, i(116))
	if ad != 1 {
		goto p
	}
	ae = 0
	base.AtomicStore32_8(m, f, i(116), ae)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = ai + 1
p:
	m.G0 = j + 16
	return base.B2i32(u(y) <= u(l1))
f:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l != 0 {
		goto q
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = R + l0&63<<2
r:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn53366(m, w, 7358)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if l0 != 0 {
		n = w
		goto g
	}
	V = *I(p.Add(a, k[40]))
	q = V
	f = w
	goto e
b:
	return 0
q:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	t = *I(p.Add(a, u(l)))
	if s != t {
		goto s
	}
	C = 0
t:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = 2
	if C != 0 {
		goto u
	}
	F = D + l0&63<<(uint(E)%32)
v:
	G = F
	goto r
s:
	A = Fn9494(m, t, l0, (s-t)>>2)
	a = m.M
	if A != 0 {
		goto w
	}
	B = s
x:
	S = *I(p.Add(a, v(u(l))+4))
	C = base.B2i32(B != S)
	goto t
w:
	B = A
	goto x
u:
	F = D + l0&3<<(uint(E)%32) + 256
	goto v
m:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = aa
	f = n
	goto e
h:
	if u(e) < u(b) {
		o = e
		goto c
	}
	W = base.I32_rem_u_s(e, b)
	o = W
	goto c
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Z != e {
		goto l
	}
	c = g
	goto a
k:
	if u(h) < u(b) {
		x = h
		goto d
	}
	Y = base.I32_rem_u_s(h, b)
	x = Y
	goto d
o:
	Fn58989(m, 1465420, 512239, 7367)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, J, b, K, q, r, s, L, t, w, N, O, P, Q, R, T i
	var U, V, W, X, Y, x, Z, c, y, aa, d, e, ab, z, ac, A i
	var g, h, k, C, D, E, F, G, l, n, ad, ae, af, H, ag, ah i
	var f i
	var ai, aj j
	o = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if q < o {
		goto e
	}
	r = q
f:
	if r == 0 {
		f = o
		goto a
	}
	s = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < s {
		goto g
	}
	w = t
h:
	if w == 0 {
		f = s
		goto a
	}
	Fn53197(m, b+20, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn53197(m, b+8, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn53433(m, b+20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	x = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if c < x {
		goto j
	}
	y = c
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if d < 0 {
		goto l
	}
	e = d
m:
	if u(y) <= u(e) {
		n = x
		goto n
	}
	ab = *I(p.Add(a, v(u(b))+20))
	if d < 0 {
		goto o
	}
	z = b + 20
p:
	ac = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto q
	}
	A = b + 8
r:
	g = 0
	if e == g {
		l = g
		goto d
	}
	h = z
	k = A
	C = e
s:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if D != E {
		goto t
	}
	F = 1
	G = C + -1
	if G != 0 {
		h = h + F
		k = k + F
		C = G
		goto s
	}
	l = g
d:
	n = base.B2i32(l == 0)
n:
	if -1 < c {
		H = d
		goto u
	}
	ad = *I(p.Add(a, v(u(b))+8))
	ae = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
	af = i(*B(p.Add(a, v(u(b))+31)))
	H = af
u:
	if -1 < base.I32_extend8_s(H) {
		f = n
		goto a
	}
	ag = *I(p.Add(a, v(u(b))+20))
	ah = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
	f = n
a:
	m.G0 = b + 32
	return f
e:
	r = K
	goto f
g:
	w = L
	goto h
b:
	return 0
c:
	V = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < W {
		goto v
	}
	X = *I(p.Add(a, v(u(b))+20))
	Y = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, X, Y&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
i:
	Q = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < R {
		goto w
	}
	T = *I(p.Add(a, v(u(b))+8))
	U = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
j:
	y = Z
	goto k
l:
	e = aa
	goto m
o:
	z = ab
	goto p
q:
	A = ac
	goto r
t:
	l = D - E
	goto d
}
func Fn53633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, D, q, r, E, s, t, f, w, x, y, c, F, G, g i
	var z, A, K, B, d, L, N, e, k, C, l, O, n, P, Q i
	var R, S j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(b) {
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(D)
	q = 12
	r = l1 + q
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4))) = E
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = R
	*I(p.Add(a, u(r))) = 0
	*J(p.Add(a, v(u(l1))+4)) = 0
	n = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = n
	return
d:
	Fn9770(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn53634(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *I(p.Add(a, u(l0)))
	t = b - s
	f = t>>4 + 1
	if 268435456 <= u(f) {
		goto e
	}
	w = o - s
	x = w >> 3
	if u(f) < u(x) {
		goto f
	}
	y = f
g:
	if u(w) < 2147483632 {
		goto h
	}
	c = 268435455
i:
	if c == 0 {
		g = 0
		goto j
	}
	if 268435456 <= u(c) {
		goto d
	}
	F = Fn9012(m, c<<4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
j:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, v(u(l1))+4)) = 0
	z = 12
	A = l1 + z
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	B = 0
	*I(p.Add(a, u(A))) = B
	d = g + t
	L = i(*H(p.Add(a, u(l1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(L)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 4))) = K
	N = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	k = N - e
	C = d - k
	if k == B {
		goto k
	}
	base.MemoryCopy(m, C, e, k)
k:
	l = d + 16
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = C
	O = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = g + c<<4
	if e == 0 {
		n = l
		goto b
	}
	Fn9018(m, e, O-e)
	a = m.M
	n = l
	goto b
f:
	y = x
	goto g
h:
	c = y
	goto i
a:
	return
}
func Fn53983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, c, j, l, w, f, e, n, x, y, z, A, o, C, g, d i
	var h, D, q, r, E, s, F, G, H, J, K, L, N i
	_, _, _ = z, G, K
	t = m.G0
	c = t - 1968
	m.G0 = c
	j = 47
	l = Fn9470(m, l0, j)
	a = m.M
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if w == j {
		goto b
	}
	f = 0
c:
	if f != 0 {
		goto d
	}
	e = 0
e:
	if 322 <= u(e) {
		goto f
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, c+1632, l0, e)
g:
	n = c + 1632
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+e)), 0, 1))) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = Fn27606(m, 16043552, n, y, l1, l2, c+1628)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = Fn53883(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = o
	d = c + 16
h:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if h == 35 {
		goto i
	}
	if h == 0 {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(h)
	q = 1
k:
	r = d + q
	if u(r-(c+16)) < 1601 {
		g = g + 1
		d = r
		goto h
	}
	Fn58989(m, 1430105, 505635, 4722)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1444490, 505635, 4697)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = l
	goto c
d:
	e = f - l0
	goto e
a:
	return
j:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1628, 4))) = s
	F = *I(p.Add(a, k[41]))
	G = Fn27606(m, 16043552, c+16, F, l3, l4, c+1628)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(c))+1628))
	if J == 0 {
		goto l
	}
	*I(p.Add(a, u(c))) = o
	K = Fn9423(m, l3, l4, 202486, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	m.G0 = c + 1968
	return
i:
	D = 51
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(D)
	*I(p.Add(a, u(d))) = 842018880
	q = 5
	goto k
}
func Fn54367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, c, d, C, q, D, r, s, b, E, t, e, F, G, K, f i
	var g, w, x, h, L, N, k, l, y, n, O, P, o, Q, R, S i
	var T, V, W, X, Y, z i
	var A, Z, aa j
	B = m.G0
	c = B - 16
	m.G0 = c
	d = Fn54365(m, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		f = q
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	r = d + D<<2 + 24
	if r != 0 {
		goto d
	}
	s = 64
e:
	b = Fn59055(m, 0, s, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = b + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	e = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
	*I(p.Add(a, u(t))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	K = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(K))
f:
	*I(p.Add(a, u(l4))) = b
	f = b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	x = (d + 7) & -8
	Z = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(Z) {
		k = w
		l = g
		goto b
	}
	h = Fn59052(m, f, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	y = 0
h:
	n = Fn57936(m, y, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 207
	*I(p.Add(a, v(u(c))+8)) = 500825
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aa
	o = Fn59087(m, n, l2, P, -1, c, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = o
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 4)))
	if S == 0 {
		goto i
	}
	T = Fn57703(m, l0, l2, n, o, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = T
j:
	m.G0 = c + 16
	return z
a:
	return 0
d:
	s = r
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = k + x
	y = l + k
	goto h
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = N
	l = h
	goto b
i:
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn57704(m, W, l2, n, o, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto j
}
func Fn54429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, c, d, C, q, D, r, s, b, E, t, e, F, G, K, f i
	var g, w, x, h, L, N, k, l, y, n, O, P, o, Q, R, S i
	var T, V, W, X, Y, z i
	var A, Z, aa j
	B = m.G0
	c = B - 16
	m.G0 = c
	d = Fn54427(m, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		f = q
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	r = d + D<<2 + 24
	if r != 0 {
		goto d
	}
	s = 64
e:
	b = Fn59055(m, 0, s, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = b + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	e = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
	*I(p.Add(a, u(t))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	K = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(K))
f:
	*I(p.Add(a, u(l4))) = b
	f = b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	x = (d + 7) & -8
	Z = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(Z) {
		k = w
		l = g
		goto b
	}
	h = Fn59052(m, f, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	y = 0
h:
	n = Fn57936(m, y, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 207
	*I(p.Add(a, v(u(c))+8)) = 500825
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aa
	o = Fn59087(m, n, l2, P, -1, c, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = o
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 4)))
	if S == 0 {
		goto i
	}
	T = Fn57703(m, l0, l2, n, o, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = T
j:
	m.G0 = c + 16
	return z
a:
	return 0
d:
	s = r
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = k + x
	y = l + k
	goto h
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = N
	l = h
	goto b
i:
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn57704(m, W, l2, n, o, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto j
}
func Fn54468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, c, d, C, q, D, r, s, b, E, t, e, F, G, K, f i
	var g, w, x, h, L, N, k, l, y, n, O, P, o, Q, R, S i
	var T, V, W, X, Y, z i
	var A, Z, aa j
	B = m.G0
	c = B - 16
	m.G0 = c
	d = Fn54471(m, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		f = q
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	r = d + D<<2 + 24
	if r != 0 {
		goto d
	}
	s = 64
e:
	b = Fn59055(m, 0, s, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = b + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	e = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
	*I(p.Add(a, u(t))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	K = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(K))
f:
	*I(p.Add(a, u(l4))) = b
	f = b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	x = (d + 7) & -8
	Z = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(Z) {
		k = w
		l = g
		goto b
	}
	h = Fn59052(m, f, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	y = 0
h:
	n = Fn57936(m, y, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 207
	*I(p.Add(a, v(u(c))+8)) = 500825
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aa
	o = Fn59087(m, n, l2, P, -1, c, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = o
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 4)))
	if S == 0 {
		goto i
	}
	T = Fn57703(m, l0, l2, n, o, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = T
j:
	m.G0 = c + 16
	return z
a:
	return 0
d:
	s = r
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = k + x
	y = l + k
	goto h
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = N
	l = h
	goto b
i:
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn57704(m, W, l2, n, o, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto j
}
func Fn55047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, O i
	var b, P, n, o, f, B, q, r, C, Q, D, E, F, R, S, T i
	var G, s, t, U, V, g, W i
	var X j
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = W
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn55046(m, h+12, l, i(u(l)>>2), O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = Q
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
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, U-t)
	a = m.M
k:
	V = *I(p.Add(a, v(u(l0))+8))
	g = V
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn55114(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, q, f, g, r, s, t, h, w, x, y, z, k i
	var A, C, D, E, d, F, G, H, J, K, L, N, O, e i
	var P, Q j
	_, _, _ = G, K, N
	l = m.G0
	c = l - 160
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if n != 2 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18408976, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))) = b(f)
	*I(p.Add(a, v(u(c))+152)) = f
	*I(p.Add(a, v(u(c))+12)) = 11159596
	*I(p.Add(a, v(u(c))+8)) = 23335
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(c))+4)) = c + 152
	g = Fn55003(m, 100, 1800, 5, c, l0, c+159)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if k == 0 {
		goto f
	}
	A = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
f:
	if g != 0 {
		goto c
	}
	E = i(*B(p.Add(a, v(u(c))+159)))
	if E&1 == 0 {
		goto c
	}
	d = Fn52838(m, c, 3, 11850)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	G = Fn9639(m, d+4, 58420, 50)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	N = Fn59015(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = 0
d:
	m.G0 = c + 160
	return e
b:
	e = 1
	goto d
a:
	return 0
e:
	s = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if h == 0 {
		goto i
	}
	w = *I(p.Add(a, u(c)))
	m.T0[h].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
j:
	m.ExcPending = 0
	m.G0 = c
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
	m.G0 = c
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if g != 0 {
		e = 0
		goto d
	}
	goto b
h:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn55611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, d, o, c, q, N, r, e, s, t, w, x, f, y, z, A i
	var B, b, O, C, D, P, E, g, F, Q, R, G, h, H, k, S i
	var K, l, n, T, U i
	var V j
	L = m.G0
	d = L - 32
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u((o-c)>>2) < u(l1) {
		goto b
	}
	if l1 == 0 {
		t = c
		goto c
	}
	q = l1 << 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = q
	e = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = N
	s = r + -4
	if s != 0 {
		r = s
		e = e + 4
		goto d
	}
	t = c + q
c:
	*I(p.Add(a, v(u(l0))+4)) = t
e:
	m.G0 = d + 32
	return
f:
	Fn55643(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *I(p.Add(a, u(l0)))
	x = (c - w) >> 2
	f = x + l1
	if 1073741824 <= u(f) {
		goto f
	}
	y = o - w
	z = y >> 1
	if u(f) < u(z) {
		goto g
	}
	A = f
h:
	if u(y) < 2147483644 {
		goto i
	}
	B = 1073741823
j:
	b = Fn55641(m, d+12, B, x, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	D = l1 << 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = D
	g = C
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = P
	F = E + -4
	if F != 0 {
		E = F
		g = g + 4
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = C + D
	Q = *I(p.Add(a, v(u(b))+4))
	R = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	h = R - G
	H = Q - h
	if h == 0 {
		goto l
	}
	base.MemoryCopy(m, H, G, h)
l:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(l0))) = H
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = k
	S = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = V
	*I(p.Add(a, v(u(b))+12)) = S
	*I(p.Add(a, u(b))) = k
	K = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, v(u(b))+8))
	if K == l {
		goto m
	}
	*I(p.Add(a, v(u(b))+8)) = l + (K-l+3)&-4
m:
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto n
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, T-n)
	a = m.M
n:
	goto e
g:
	A = z
	goto h
i:
	B = A
	goto j
a:
	return
}
func Fn55759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K u
	a := m.M
	var L, b, q, r, s, t, w, c, N, x, O, g, P, Q, R, h i
	var S, f, e, y, z, A, d, l, B, C, n, D, T, V, W, X i
	var Y, o, E, Z, F, aa, ab, ac, ad, ae, af, ag, ah, G, ai, H i
	var aj, ak j
	_, _, _ = V, Z, ag
	L = m.G0
	b = L - 32
	m.G0 = b
	if u(l2) < 1025 {
		c = 0
		goto c
	}
	q = 0
	r = 1024
d:
	s = 1
	t = q + s
	w = r << (uint(s) % 32)
	if u(w) < u(l2) {
		q = t
		r = w
		goto d
	}
	c = t
c:
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	if u(N+-10) <= u(c) {
		goto e
	}
	x = Fn55753(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
e:
	g = Fn53648(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	H = 0
h:
	m.G0 = b + 32
	return H
b:
	E = 1
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0+c*24, i(280), 4))), base.Ui32(E)))
	F = Fn55758(m, l0, l1, o, c, E)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, l0, i(124))
	if ac != 1 {
		goto i
	}
	ad = 0
	base.AtomicStore32_8(m, l0, i(124), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = ah + 1
i:
	if F != 0 {
		goto j
	}
	G = o
k:
	Fn55757(m, l0, G, c, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = F
	goto h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 740
	*I(p.Add(a, v(u(b))+16)) = 503253
	ak = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ak
	Fn52839(m, l0+96, b+8)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		o = x
		goto b
	}
a:
	return 0
g:
	Fn55754(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 736
	*I(p.Add(a, v(u(b))+24)) = 503253
	aj = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = aj
	Fn52839(m, l0+96, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	S = *I(p.Add(a, k[42]))
	f = S + -10
	if u(f) <= u(c) {
		goto l
	}
	e = f*12 + l0 + 9036
	y = f
	z = i(1024) << (uint(f) % 32)
m:
	K++
	if K&8191 == 0 {
		base.SpinRelax()
	}
	A = i(u(z) >> 1)
	d = h + A
	l = y + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 34, 4))) = -251658241
	B = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4))) = B
	C = e + -8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = n
	if n == B {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4))) = d
n:
	*I(p.Add(a, u(C))) = d
	D = e + -4
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if T != 0 {
		goto o
	}
	*I(p.Add(a, u(D))) = d
o:
	V = 0
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	X = W + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(X))
	if u(c) < u(l) {
		e = e + -12
		y = l
		z = A
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 34, 4))) = -1
	o = h
	goto b
j:
	G = l1
	goto k
}
func Fn55939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var z, b, e, A, C, f, n, D, o, q, c, d, E, g, F, G i
	var k, r, K, s, t, L, N, O, l, P, Q, R, w, x, S, T i
	var U, V, W, X, y, Y, Z i
	var aa, ab j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if z != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	A = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(f)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 2))))
	*H(p.Add(a, v(u(n))+2)) = h(f)
	q = C & 1023
	if u(q) < u(o) {
		goto c
	}
	c = o
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(c)
	*H(p.Add(a, v(u(e))+2)) = h(c)
	if c == 0 {
		goto e
	}
	d = f
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = E + d
	F = *I(p.Add(a, v(u(l1))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	k = G + d
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aa
	r = 16
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 4))) = K
	s = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(k+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+s)), 0, 8))) = ab
	t = d + 20
	if c*20 != t {
		d = t
		goto f
	}
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	if 6 <= u(L) {
		goto g
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = Fn9055(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(b))+236)))
	if Q&1 == 0 {
		goto h
	}
	R = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+28)) = R
h:
	w = base.I32_wrap_i64(l3)
	x = *I(p.Add(a, v(u(l0))+32))
	S = *I(p.Add(a, v(u(b))+4))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 49, 1))))
	if T&128 != 0 {
		goto i
	}
	U = Fn58354(m, l, l2, b, x, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = U
j:
	Fn9058(m, l)
	a = m.M
	return y
g:
	Fn58989(m, 863179, 512983, 1760)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 756314, 512983, 1742)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = q
	goto d
a:
	return 0
i:
	W = Fn58349(m, l, l2, b, x, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = W
	goto j
}
func Fn56392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, q, e, h, r, k, B, C, l, n, s, D, t, E, F i
	var G, H, w, K, f, o, g, x, d, L, y, N, b, O, z, P i
	var Q, R i
	var S, T j
	A = m.G0
	c = A - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	r = (l2 + 7) & -8
	S = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(r)) <= v(S) {
		l = h
		n = e
		goto c
	}
	k = Fn59052(m, q, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	s = 0
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = Fn57936(m, s, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1211
	*I(p.Add(a, v(u(c))+8)) = 518209
	F = *I(p.Add(a, v(u(l0))+4))
	T = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = T
	G = Fn59087(m, t, F, 0, -1, c, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = Fn56391(m, l0, t, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 10 {
		goto b
	}
	f = e + h
	o = 0
	g = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if x == o {
		b = o
		goto d
	}
	d = x
h:
	if u(f) < u(d) {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(d+L) < u(f) {
		goto e
	}
	b = d
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if f == b+O {
		goto b
	}
	z = f - b
	*I(p.Add(a, v(u(b))+40)) = z
	if g == b {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if z != P {
		goto b
	}
	Fn59057(m, g, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return w
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + r
	s = n + l
	goto g
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = C
	n = k
	goto c
j:
	b = o
	goto d
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, g, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto h
	}
	goto j
i:
	return 0
}
func Fn56427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, c, d, C, q, D, r, s, b, E, t, e, F, G, K, f i
	var g, w, x, h, L, N, k, l, y, n, O, P, o, Q, R, S i
	var T, V, W, X, Y, z i
	var A, Z, aa j
	B = m.G0
	c = B - 16
	m.G0 = c
	d = Fn56402(m, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		f = q
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	r = d + D<<2 + 24
	if r != 0 {
		goto d
	}
	s = 64
e:
	b = Fn59055(m, 0, s, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = b + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	e = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
	*I(p.Add(a, u(t))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	K = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(K))
f:
	*I(p.Add(a, u(l4))) = b
	f = b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	x = (d + 7) & -8
	Z = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(Z) {
		k = w
		l = g
		goto b
	}
	h = Fn59052(m, f, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	y = 0
h:
	n = Fn57936(m, y, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 207
	*I(p.Add(a, v(u(c))+8)) = 500825
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aa
	o = Fn59087(m, n, l2, P, -1, c, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = o
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 4)))
	if S == 0 {
		goto i
	}
	T = Fn57703(m, l0, l2, n, o, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = T
j:
	m.G0 = c + 16
	return z
a:
	return 0
d:
	s = r
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = k + x
	y = l + k
	goto h
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = N
	l = h
	goto b
i:
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn57704(m, W, l2, n, o, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto j
}
func Fn56639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, c, d, C, q, D, r, s, b, E, t, e, F, G, K, f i
	var g, w, x, h, L, N, k, l, y, n, O, P, o, Q, R, S i
	var T, V, W, X, Y, z i
	var A, Z, aa j
	B = m.G0
	c = B - 16
	m.G0 = c
	d = Fn56615(m, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		f = q
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	r = d + D<<2 + 24
	if r != 0 {
		goto d
	}
	s = 64
e:
	b = Fn59055(m, 0, s, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = b + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	e = b + 24
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
	*I(p.Add(a, u(t))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	K = G + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(K))
f:
	*I(p.Add(a, u(l4))) = b
	f = b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	x = (d + 7) & -8
	Z = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(Z) {
		k = w
		l = g
		goto b
	}
	h = Fn59052(m, f, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	y = 0
h:
	n = Fn57936(m, y, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 207
	*I(p.Add(a, v(u(c))+8)) = 500825
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aa
	o = Fn59087(m, n, l2, P, -1, c, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = o
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 4)))
	if S == 0 {
		goto i
	}
	T = Fn57703(m, l0, l2, n, o, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = T
j:
	m.G0 = c + 16
	return z
a:
	return 0
d:
	s = r
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = k + x
	y = l + k
	goto h
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = N
	l = h
	goto b
i:
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn57704(m, W, l2, n, o, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto j
}
func Fn57766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, P, au, D, av, aw, Q, A, R, S, T, U, V, E, W, X i
	var ax, ay, Y, Z, aa, ab, az, aA, ac, ad, ae, c, aB, C, g, s i
	var af, w, ag, F, j, ah, G, e, J, t, x, K, l, L, f, ai i
	var aj, ak, al, n, N, aC, aD, aE, aF, aG, am, aH, aI, o, q, d i
	var aJ, aK, aL, aM, aN, an, aO, aP, r, aQ, y, aR, ao, z, ap, aS i
	var aT, aq, aU, aV, O, aW, ar, aX, as i
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	P = l1 + -4
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 43, 1))))
	aw = i(*B(p.Add(a, v(u(D))+42)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	A = P + l2
	R = 24
	S = 65280
	T = 8
	U = l3<<(uint(R)%32) | l3&S<<(uint(T)%32) | (i(u(l3)>>(uint(T)%32))&S | i(u(l3)>>(uint(R)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = U
	if Q != 0 {
		goto d
	}
	V = 0
e:
	E = 8
	W = 1
	X = D + (V - (av|aw<<(uint(E)%32)&32512)<<(uint(W)%32)) - i(u(at|au<<(uint(E)%32))>>(uint(W)%32))&32764 + E
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = U
	if l4 == 0 {
		goto c
	}
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 1089, 1))) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1100, 4)))
	Y = -3
	if u(Y) < u(ay+Y) {
		goto c
	}
	Z = *I(p.Add(a, v(u(l4))+552))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 520, 4)))
	if u(aa+19) < 513 {
		ac = Z
		ad = aa
		goto f
	}
	ab = Fn53450(m, l4+544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 520, 4)))
	ac = ab
	ad = aA
f:
	ae = 48
	c = ac + ad
	aB = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = (aB - C) & A
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	af = 16
	w = i(*B(p.Add(a, v(u(g))+4)))
	ag = 24
	F = s<<(uint(af)%32) | w<<(uint(ag)%32)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	ah = 8
	G = F | j<<(uint(ah)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	J = G | e
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	x = i(*B(p.Add(a, v(u(g))+34)))
	K = t<<(uint(af)%32) | x<<(uint(ag)%32)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	L = K | l<<(uint(ah)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	ai = L | f
	if ai != 0 {
		goto h
	}
	if u(C) < 32769 {
		goto i
	}
	aj = 4194304
j:
	if u(C) < 16385 {
		goto k
	}
	ak = aj
l:
	al = base.I32_div_u_s(ak, C)
	if u(J) < u(al) {
		goto m
	}
	if u(J) < u(al*3) {
		y = c
		goto n
	}
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ae)
	N = c + 1
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(f)
	o = N
	q = 1
a:
	d = o + q
	if 127 < u(J) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	r = 1
b:
	aQ = *I(p.Add(a, v(u(l4))+1096))
	*I(p.Add(a, v(u(l4))+1096)) = aQ + 1
	y = d + r
n:
	aR = *I(p.Add(a, k[43]))
	ao = (aR + -1) & A
	z = 8
	ap = 65280
	aS = ao<<(uint(z)%32) | i(u(ao&ap)>>(uint(z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(aS)
	aT = *I(p.Add(a, u(l0)))
	aq = X - aT
	aU = aq<<(uint(z)%32) | i(u(aq&ap)>>(uint(z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 2))) = h(aU)
	aV = *I(p.Add(a, u(A)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aV
	O = *I(p.Add(a, v(u(l4))+552))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 520, 4)))
	ar = y - O + z
	*I(p.Add(a, v(u(O))+520)) = ar
	aX = *I(p.Add(a, v(u(l4))+560))
	as = -16777217
	*I(p.Add(a, v(u(l4))+560)) = aX - aW&as + ar&as
c:
	return
d:
	V = i(512) << (uint(Q) % 32)
	goto e
g:
	return
q:
	if 16383 < u(L) {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	aC = l | 128
	*B(p.Add(a, v(u(c))+1)) = b(aC)
	o = n
	q = 2
	goto a
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ae)
	n = c + 1
	if 127 < u(ai) {
		goto q
	}
	N = n
	goto o
i:
	aj = 2097152
	goto j
k:
	ak = 1048576
	goto l
r:
	if !(2097151 < u(K)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(l)
		aD = t | 192
		*B(p.Add(a, v(u(c))+1)) = b(aD)
		o = n
		q = 3
		goto a
	}
	if !(15 < u(x&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(l)
		*B(p.Add(a, v(u(c))+2)) = b(t)
		aE = x | 224
		*B(p.Add(a, v(u(c))+1)) = b(aE)
		o = n
		q = 4
		goto a
	}
	if !(u(L) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		aF = l & 251
		*B(p.Add(a, v(u(c))+1)) = b(aF)
		o = n
		q = 2
		goto a
	}
	if !(u(K) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(l)
		aG = t & 253
		*B(p.Add(a, v(u(c))+1)) = b(aG)
		o = n
		q = 3
		goto a
	}
	am = 255
	if x&am == am {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(l)
		*B(p.Add(a, v(u(c))+2)) = b(t)
		aH = 254
		*B(p.Add(a, v(u(c))+1)) = b(aH)
		o = n
		q = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(l)
	*B(p.Add(a, v(u(c))+3)) = b(t)
	*B(p.Add(a, v(u(c))+2)) = b(x)
	aI = 240
	*B(p.Add(a, v(u(c))+1)) = b(aI)
	o = n
	q = 5
	goto a
p:
	if !(16383 < u(G)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		aJ = j | 128
		*B(p.Add(a, u(d))) = b(aJ)
		r = 2
		goto b
	}
	if !(2097151 < u(F)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(j)
		aK = s | 192
		*B(p.Add(a, u(d))) = b(aK)
		r = 3
		goto b
	}
	if !(15 < u(w&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(j)
		*B(p.Add(a, v(u(d))+1)) = b(s)
		aL = w | 224
		*B(p.Add(a, u(d))) = b(aL)
		r = 4
		goto b
	}
	if !(u(G) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		aM = j & 251
		*B(p.Add(a, u(d))) = b(aM)
		r = 2
		goto b
	}
	if !(u(F) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(j)
		aN = s & 253
		*B(p.Add(a, u(d))) = b(aN)
		r = 3
		goto b
	}
	an = 255
	if w&an == an {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(j)
		*B(p.Add(a, v(u(d))+1)) = b(s)
		aO = 254
		*B(p.Add(a, u(d))) = b(aO)
		r = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(j)
	*B(p.Add(a, v(u(d))+2)) = b(s)
	*B(p.Add(a, v(u(d))+1)) = b(w)
	aP = 240
	*B(p.Add(a, u(d))) = b(aP)
	r = 5
	goto b
}
func Fn57932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, d, R, S, t, T, U, w, x, V, W, k, X, Y, y, z i
	var l, Z, aa, A, C, D, E, n, ab, ac, ad, ae, F, h, j, G i
	var e, c, o, q, J, K, af, ag, L, N, r, f, g, O, P, s i
	_, _ = T, ab
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 128, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(S)
	if l2 != 0 {
		goto g
	}
	t = 0
	T = Fn54281(m, l0, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	P = t
	s = 5
h:
	if l3 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = s
i:
	m.G0 = d + 16
	return s + P
g:
	w = d + 15
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if u(x) < 65 {
		goto j
	}
	V = 0
	*B(p.Add(a, u(w))) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	n = W
d:
	ab = Fn54281(m, l0, l2&65535)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	ae = i(*B(p.Add(a, v(u(d))+15)))
	F = ae & 255
	h = ad
	j = l1 + 4
	G = l2
	e = 0
	c = i(u(n+7)>>3) + 5
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 1))))
	if u(J) <= u(F) {
		goto l
	}
	if u((J+-1)&255) < 254 {
		f = e
		g = c
		goto b
	}
l:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 21, 1))))
	if base.B2i32(u(K) <= u(F))&base.B2i32(u((K+-1)&255) < 254) != 0 {
		f = e
		g = c
		goto b
	}
	if o == -1 {
		f = e
		g = c
		goto b
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+9)), 0, 2))))
	if af&16368 != 0 {
		r = c
		goto e
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if ag == 1 {
		goto a
	}
	if u(o) < 128 {
		goto f
	}
	L = *I(p.Add(a, v(u(q))+8))
	if L&16711680 != 0 {
		goto a
	}
	N = L & 255
	switch N + -14 {
	case 0, 2:
		goto a
	case 1:
		goto f
	default:
	}
	if N == 5 {
		goto a
	}
f:
	r = c + 1
e:
	f = o + e
	g = r
b:
	O = G + -1
	if O != 0 {
		h = h + 12
		j = j + 20
		G = O
		e = f
		c = g
		goto k
	}
	P = f
	s = g
	goto h
c:
	return 0
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if k&67108864 != 0 {
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x<<2)), 76, 4)))
		n = X
		goto d
	}
	if k&33554432 == 0 {
		goto m
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	y = 0
	z = l2
	l = Y
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	A = -1
	C = i(u(aa^A)>>8)&1 + y
	D = z + A
	if D != 0 {
		y = C
		z = D
		l = l + 12
		goto n
	}
	E = C
o:
	n = E
	goto d
m:
	E = k & 1023
	goto o
a:
	r = c + 2
	goto e
}
func Fn58061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, g, o, d, q, e, r, s, t, w, x, y, b, z, A i
	var C, D, E, F, G, J, K, L, N, O, P, Q, R, S, T, U i
	var V, W, h, X, Y, f, Z, k, aa, ab, l, ac i
	var ad j
	_, _, _, _, _, _, _, _, _, _ = r, t, x, A, E, G, N, P, S, U
	n = m.G0
	c = n - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1 & 65535
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	if u(l1) < u(o&1023) {
		h = g
		goto c
	}
	d = Fn52838(m, c+8, 1, 12454)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	e = d + 4
	r = Fn9639(m, e, 1527437, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8123(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9639(m, e, 1517922, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = Fn54261(m, e, l2+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, b, 1524434, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l2))+20))
	E = Fn54262(m, b, D+20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9639(m, b, 1509902, 21)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l2))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 60, 4)))
	N = Fn8119(m, b, L&1023)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9639(m, b, 130718, 16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	U = Fn59015(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l2))+20))
	h = W
c:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	f = Y + l1*40
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	k = X&-256 | Z
	*I(p.Add(a, v(u(l0))+44)) = k
	aa = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(l0))+40)) = aa
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 2))))
	l = ab<<8 | k&-16776961
	*I(p.Add(a, v(u(l0))+44)) = l
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(l0))+44)) = l&-520093697 | ac&520093696
	m.G0 = c + 160
	return
b:
	return
a:
	R = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn59015(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
}
func Fn58218(m *base.Module, l0 int32) int32 {
	var x u
	a := m.M
	var y, z, A, d, C, D, c, E, e, F, G, H, f, g, h, J i
	var k, l, K, L, N, n, O, P, Q, R, S, T, o, q, r, s i
	var V, W, t, X, Y, Z, w, aa, ab, ac, ad, ae, af, ag i
	var ah j
	y = m.G0
	z = Fn8053(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	D = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D+376)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = E + C<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if F == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	G = i(*B(p.Add(a, v(u(c))+38)))
	H = G | 1
	*B(p.Add(a, v(u(c))+38)) = b(H)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if J != 1 {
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
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ae = *I(p.Add(a, v(u(l0))+16))
	af = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), u(af))
	Fn58219(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	return 0
a:
	ac = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	if l0 == 0 {
		goto i
	}
	Fn58219(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if O != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if K == 2 {
		goto j
	}
	goto b
l:
	Q = *I(p.Add(a, v(u(l0))+16))
	R = 3
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), u(R))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, v(u(l0))+32))
	q = 1
	r = T + o>>(uint(q)%32)
	s = *I(p.Add(a, v(u(l0))+28))
	if o&q == S {
		t = s
		goto m
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+s)), 0, 4)))
	t = W
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, r, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+16))
	if w == 0 {
		goto n
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	if aa != 0 {
		goto h
	}
n:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn58366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var l, n, c, o, q, r, e, s, t, w, x, f, y, z, A, C i
	var D, g, d, E, j, k, F, G, J, K, L, N, O i
	_ = w
	l = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(l)
	o = 257
	*H(p.Add(a, u(l0))) = h(o)
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if l6&(q+-1)&-5 == 112 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 220, 4)))
	if u(r) < 2 {
		goto c
	}
	if l3 == 0 {
		goto e
	}
	if l7 != 0 {
		goto f
	}
	e = -6
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6+e)), 0, 1))))
	if s&32 == 0 {
		goto c
	}
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 33, 1))))
	if t&16 != 0 {
		goto c
	}
	w = base.B2i32(l4 != l5)
	if l4 != l5 {
		goto b
	}
	if l8 != 2 {
		goto b
	}
	if l9 != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 2))))
	if i(u(x)>>13)&1023 != f {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	y = Fn57923(m, l10, l6, l4, l11, f, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		goto b
	}
c:
	A = 0
	*B(p.Add(a, v(u(l0))+1)) = b(A)
a:
	m.G0 = c + 16
	return
b:
	if l4 != l5 {
		goto a
	}
	if 1 < u(l9|(l8+-1)) {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 16, 4)))
	if C&16 != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l12)), 93, 1))))
	if D != 1 {
		goto a
	}
	g = *I(p.Add(a, v(u(l12))+88))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))))
	if d == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	j = i(u(E)>>13) & 1023
	if u(j) < u(d) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	k = Fn57923(m, g, l6, l4, l11, d, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if -1 < k {
		goto h
	}
	G = 0
	*B(p.Add(a, u(l0))) = b(G)
	J = i(*B(p.Add(a, v(u(l12))+92)))
	if J != 1 {
		goto a
	}
	K = 0
	*B(p.Add(a, v(u(l0))+1)) = b(K)
	goto a
f:
	e = -5
	goto g
d:
	return
h:
	if k != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+2)) = b(base.B2i32(j == d))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 292, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 260, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	*B(p.Add(a, u(l0))) = b(base.B2i32(O != 4))
	goto a
}
func Fn58514(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, l, n, o, q, r, s, t, c, w, x, y i
	var z, A, d, B, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S j
	_, _, _, _, _ = t, E, H, O, P
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406892, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 2008
	*I(p.Add(a, v(u(b))+24)) = 503904
	R = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = R
	Fn58611(m, g, e, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 308
	*I(p.Add(a, v(u(b))+24)) = 505635
	S = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = S
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, l, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, k[44]))
	q = Fn53917(m, o, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn53884(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	c = *I(p.Add(a, k[45]))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if w != 0 {
		goto c
	}
	x = 0
	base.AtomicStore32_8(m, c, i(5), x)
c:
	y = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if z == y {
		goto d
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if A != -268435456 {
		goto e
	}
d:
	d = 536870912
	B = 0
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d)))
	if C+d <= B {
		goto f
	}
	D = base.AtomicLoad32_8u(m, c, i(4))
	if D != 1 {
		goto b
	}
	E = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = K + 1
b:
	m.G0 = b + 32
	return q
a:
	return 0
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if L == -536870912 {
		goto g
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if N != -805306368 {
		goto h
	}
g:
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
h:
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn59027(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, g, c, a, j, d, e, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, h, D, E, F, G, H, I, J i
	f = 0
	g = -8
	for {
		c = l0 + g
		a = 8
		j = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+a)), 0, 1))))
		d = -1804972288
		e = 1463735687
		k = (f^j)<<(uint(a)%32) ^ d + f ^ e + j
		l = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+9)), 0, 1))))
		n = (k^l)<<(uint(a)%32) ^ d + k ^ e + l
		o = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+10)), 0, 1))))
		q = (n^o)<<(uint(a)%32) ^ d + n ^ e + o
		r = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+11)), 0, 1))))
		s = (q^r)<<(uint(a)%32) ^ d + q ^ e + r
		t = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+12)), 0, 1))))
		w = (s^t)<<(uint(a)%32) ^ d + s ^ e + t
		x = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+13)), 0, 1))))
		y = (w^x)<<(uint(a)%32) ^ d + w ^ e + x
		z = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+14)), 0, 1))))
		A = (y^z)<<(uint(a)%32) ^ d + y ^ e + z
		C = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+15)), 0, 1))))
		h = (A^C)<<(uint(a)%32) ^ d + A ^ e + C
		D = g + a
		if u(D) < 16 {
			f = h
			g = D
			continue
		}
		break
		break
	}
	E = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 1))))
	F = 8
	G = -1804972288
	H = 1463735687
	I = (h^E)<<(uint(F)%32) ^ G + h ^ H + E
	J = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 25, 1))))
	return (I^J)<<(uint(F)%32) ^ G + I ^ H + J
}
func Fn59833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, s, b, t, l, w, x, y, d, z, A, B, C, D, E, n i
	var o, F, G, K, L, N, q, r, e, f, c, O, P, g i
	var Q, R j
	_, _, _ = D, L, O
	k = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if k < t {
		g = k
		goto c
	}
	l = 0
	if l3 < l {
		goto g
	}
	if l2 != 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
g:
	*I(p.Add(a, u(l6))) = 1
	g = l
c:
	m.G0 = b + 80
	return g
d:
	if l0 != 0 {
		d = l0
		goto h
	}
	w = Fn59366(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	d = y
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 0
	z = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, v(u(b))+16)) = z
	Q = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = Q
	m.T0[l4].(func(*base.Module, i, i, i))(m, b+20, b, b+76)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+76))
	if B <= 0 {
		goto i
	}
	f = 1
e:
	*I(p.Add(a, u(l6))) = f
	c = 0
b:
	O = Fn59114(m, b+20)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		g = c
		goto c
	}
a:
	return 0
i:
	C = *I(p.Add(a, v(u(b))+72))
	if C != 0 {
		goto j
	}
	if l4 != 24704 {
		goto k
	}
	D = Fn59301(m, b+20, 445426, 3, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
j:
	if l5 == 11295250 {
		goto l
	}
	n = 354697
m:
	o = *I(p.Add(a, v(u(b))+20))
	F = Fn59834(m, n, l1, l5, 0, o, o, l2, l3, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	c = F
	goto b
k:
	q = 0
	r = *I(p.Add(a, u(l6)))
	if q < r {
		c = q
		goto b
	}
	if l3 != 0 {
		goto n
	}
	f = -124
	goto e
f:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn59114(m, b+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
l:
	n = 286417
	goto m
n:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(e)
	if r != -124 {
		c = e
		goto b
	}
	f = e
	goto e
}
func Fn59899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, J, c, K, s, L, N, O, d, l, P, t, Q, w, R, S i
	var T, e, U, V, x, W, X, Y, f, Z, aa, y, ab, ac, ad, g i
	var n, ae, z, af, A, ag, ah, ai, h, aj, ak, B, al, am, an, j i
	var ao, C, ap, aq, D, E, ar, as, o, at, au, F, G, av, aw, q i
	var I, ax, ay, r, az, aA, b i
	k = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	if 48 < l1 {
		goto i
	}
	switch l1 + -30 {
	case 0:
		goto j
	case 1, 2, 3:
		b = k
		goto a
	case 4:
		goto k
	default:
	}
	if l1 == 22 {
		goto l
	}
	if l1 != 27 {
		b = k
		goto a
	}
	if 55295 < u(l0) {
		goto m
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = K<<2 + l0&31
c:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1)), 11302144, 2))))
	if l&8 != 0 {
		goto n
	}
	t = l & 96
o:
	b = base.B2i32(t == 32)
a:
	m.G0 = c + 16
	return b
p:
	F = 1
	G = 0
	av = Fn59894(m, l0, G, G, c+12, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if -1 < av {
		b = F
		goto a
	}
	q = 1
	I = 0
	ax = Fn59896(m, l0, I, I, c+12, q, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if -1 < ax {
		b = q
		goto a
	}
	r = 0
	az = Fn59896(m, l0, r, r, c+12, 1, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	b = i(u(az^-1) >> 31)
	goto a
q:
	o = 0
	at = Fn59896(m, l0, o, o, c+12, 1, o)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	b = i(u(at^-1) >> 31)
	goto a
r:
	D = 0
	E = 1
	ar = Fn59896(m, l0, D, D, c+12, E, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	b = i(u(ar^-1) >> 31)
	goto a
s:
	C = 0
	ap = Fn59894(m, l0, C, C, c+12, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	b = i(u(ap^-1) >> 31)
	goto a
t:
	if 55295 < u(l0) {
		goto u
	}
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	j = ak<<2 + l0&31
d:
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 11302144, 2))))
	b = i(u(ao&7) >> 2)
	goto a
v:
	if 55295 < u(l0) {
		goto w
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	h = af<<2 + l0&31
e:
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(h<<1)), 11302144, 2))))
	b = base.B2i32(aj&3 != 0)
	goto a
k:
	if 55295 < u(l0) {
		goto x
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	g = aa<<2 + l0&31
f:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(g<<1)), 11302144, 2))))
	if n&8 != 0 {
		goto y
	}
	z = i(u(n&240) >> 4)
z:
	b = z & 1
	goto a
j:
	if 55295 < u(l0) {
		goto A
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	f = V<<2 + l0&31
g:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(f<<1)), 11302144, 2))))
	b = base.B2i32(Z&3 == 2)
	goto a
l:
	if 55295 < u(l0) {
		goto B
	}
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	e = Q<<2 + l0&31
h:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(e<<1)), 11302144, 2))))
	b = base.B2i32(U&3 == 1)
	goto a
i:
	switch l1 + -49 {
	case 0:
		goto v
	case 1:
		goto t
	case 2:
		goto s
	case 3:
		goto r
	case 4:
		goto q
	default:
		b = k
		goto a
	case 6:
		goto p
	}
m:
	if 65535 < u(l0) {
		goto C
	}
	if u(l0) < 56320 {
		goto D
	}
	s = 0
E:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = L<<2 + l0&31
	goto c
C:
	if u(l0) <= 1114111 {
		goto F
	}
	d = 3596
	goto c
D:
	s = 640
	goto E
F:
	if !(u(l0) <= 919551) {
		d = 13368
		goto c
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+N<<1)), 11302144, 2))))
	d = O<<2 + l0&31
	goto c
n:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>3)&8190)), 11298048, 2))))
	t = i(u(P)>>7) & 96
	goto o
B:
	if 65535 < u(l0) {
		goto G
	}
	if u(l0) < 56320 {
		goto H
	}
	w = 0
I:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+i(u(l0)>>4)&268435454)), 11302144, 2))))
	e = R<<2 + l0&31
	goto h
G:
	if u(l0) <= 1114111 {
		goto J
	}
	e = 3596
	goto h
H:
	w = 640
	goto I
J:
	if !(u(l0) <= 919551) {
		e = 13368
		goto h
	}
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+S<<1)), 11302144, 2))))
	e = T<<2 + l0&31
	goto h
A:
	if 65535 < u(l0) {
		goto K
	}
	if u(l0) < 56320 {
		goto L
	}
	x = 0
M:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+i(u(l0)>>4)&268435454)), 11302144, 2))))
	f = W<<2 + l0&31
	goto g
K:
	if u(l0) <= 1114111 {
		goto N
	}
	f = 3596
	goto g
L:
	x = 640
	goto M
N:
	if !(u(l0) <= 919551) {
		f = 13368
		goto g
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+X<<1)), 11302144, 2))))
	f = Y<<2 + l0&31
	goto g
x:
	if 65535 < u(l0) {
		goto O
	}
	if u(l0) < 56320 {
		goto P
	}
	y = 0
Q:
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+i(u(l0)>>4)&268435454)), 11302144, 2))))
	g = ab<<2 + l0&31
	goto f
O:
	if u(l0) <= 1114111 {
		goto R
	}
	g = 3596
	goto f
P:
	y = 640
	goto Q
R:
	if !(u(l0) <= 919551) {
		g = 13368
		goto f
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+ac<<1)), 11302144, 2))))
	g = ad<<2 + l0&31
	goto f
y:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>3)&8190)), 11298048, 2))))
	z = i(u(ae) >> 11)
	goto z
w:
	if 65535 < u(l0) {
		goto S
	}
	if u(l0) < 56320 {
		goto T
	}
	A = 0
U:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l0)>>4)&268435454)), 11302144, 2))))
	h = ag<<2 + l0&31
	goto e
S:
	if u(l0) <= 1114111 {
		goto V
	}
	h = 3596
	goto e
T:
	A = 640
	goto U
V:
	if !(u(l0) <= 919551) {
		h = 13368
		goto e
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+ah<<1)), 11302144, 2))))
	h = ai<<2 + l0&31
	goto e
u:
	if 65535 < u(l0) {
		goto W
	}
	if u(l0) < 56320 {
		goto X
	}
	B = 0
Y:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+i(u(l0)>>4)&268435454)), 11302144, 2))))
	j = al<<2 + l0&31
	goto d
W:
	if u(l0) <= 1114111 {
		goto Z
	}
	j = 3596
	goto d
X:
	B = 640
	goto Y
Z:
	if !(u(l0) <= 919551) {
		j = 13368
		goto d
	}
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+am<<1)), 11302144, 2))))
	j = an<<2 + l0&31
	goto d
b:
	return 0
}
func Fn60140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, c, d, f, z, o, A, C, D, E, F, g, h, q, l i
	var r, s, G, H, n, J, t, K, L, N, e, O, P, Q, R, S i
	var w, T i
	var U j
	_ = P
	x = m.G0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != c {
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
	G = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, G, s)
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if H == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 11206224 {
		goto b
	}
	J = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if t == J {
		goto n
	}
	K = *I(p.Add(a, k[46]))
	m.T0[t].(func(*base.Module, i, i))(m, K, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = 1
	*B(p.Add(a, v(u(l0))+12)) = b(N)
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	e = Fn60392(m, 56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	P = Fn59361(m, e, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto p
	}
o:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 1
	T = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(T+w<<2)), 0, 4))) = e
	return e
c:
	return 0
f:
	d = 32
	goto g
h:
	z = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if o == z {
		goto q
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	C = m.T0[o].(func(*base.Module, i, i) i)(m, A, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
r:
	if g == 0 {
		goto c
	}
	h = g
	goto i
q:
	E = Fn9055(m, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = E
		goto r
	}
a:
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
	goto b
p:
	R = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	Fn60393(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn60142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, c, d, f, z, o, A, C, D, E, F, g, h, q, l i
	var r, s, G, H, n, J, t, K, L, N, e, O, P, Q, R, S i
	var w, T i
	var U j
	_ = P
	x = m.G0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != c {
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
	G = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, G, s)
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if H == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 11206224 {
		goto b
	}
	J = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if t == J {
		goto n
	}
	K = *I(p.Add(a, k[46]))
	m.T0[t].(func(*base.Module, i, i))(m, K, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = 1
	*B(p.Add(a, v(u(l0))+12)) = b(N)
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	e = Fn60392(m, 56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	P = Fn59361(m, e, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto p
	}
o:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 1
	T = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(T+w<<2)), 0, 4))) = e
	return e
c:
	return 0
f:
	d = 32
	goto g
h:
	z = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if o == z {
		goto q
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	C = m.T0[o].(func(*base.Module, i, i) i)(m, A, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
r:
	if g == 0 {
		goto c
	}
	h = g
	goto i
q:
	E = Fn9055(m, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = E
		goto r
	}
a:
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
	goto b
p:
	R = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	Fn60393(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn60291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, q, r, s, g, c, t, j, w, k, x, l, b, y, z, d i
	var A, G, B, e, f, n, J, K, L, N, O, P, Q, C, D, E i
	var R, S, o i
	_, _ = N, P
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if F == 0 {
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q < 1 {
		o = l1
		goto f
	}
	r = 0
	s = q
	g = r
	c = r
j:
	t = 1
	j = c + t
	w = *I(p.Add(a, v(u(l0))+36))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+c<<(uint(t)%32))), 0, 2))))
	if k&64512 != 55296 {
		goto c
	}
	if j == s {
		goto c
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+j<<1)), 0, 2))))
	if x&64512 != 56320 {
		goto c
	}
	l = c + 2
	b = k<<10 + x + -56613888
k:
	if l2 == 0 {
		goto l
	}
	if 95 <= u(b+-32) {
		goto g
	}
m:
	P = Fn60361(m, l1, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if b == 92 {
		goto n
	}
	C = 0
o:
	D = C
p:
	E = *I(p.Add(a, v(u(l0))+40))
	if l < E {
		s = E
		g = D
		c = l
		goto j
	}
	o = l1
f:
	return o
i:
	R = Fn60292(m, l0, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	o = R
	goto f
c:
	l = j
	b = k
	goto k
g:
	if g&-2147483647 != 1 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	B = i(*H(p.Add(a, v(u(l1))+4)))
	e = base.I32_extend16_s(B)
	if e < 0 {
		goto q
	}
	f = e >> 5
r:
	n = f + -1
	if B&1 == 0 {
		goto h
	}
	if n != 0 {
		goto h
	}
	J = 2
	*H(p.Add(a, v(u(l1))+4)) = h(J)
a:
	N = Fn60615(m, l1, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	D = 0
	goto p
l:
	if b < 32 {
		goto b
	}
	y = 0
	if u(b) < 127 {
		d = y
		goto e
	}
	if u(b) < 160 {
		goto b
	}
	if u(b) < 55296 {
		d = y
		goto e
	}
	z = 65534
	if b&z == z {
		goto b
	}
	if u(b) < 57344 {
		goto b
	}
	if u(b+-64976) < 32 {
		d = 1
		goto e
	}
	d = base.B2i32(1114111 < u(b))
e:
	A = d
s:
	if A == 0 {
		goto m
	}
	goto g
b:
	A = 1
	goto s
q:
	f = G
	goto r
h:
	if f == 0 {
		goto a
	}
	if !(1024 < f) {
		K = n<<5 | e&31
		*H(p.Add(a, v(u(l1))+4)) = h(K)
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = n
	L = e | 65504
	*H(p.Add(a, v(u(l1))+4)) = h(L)
	goto a
d:
	return 0
n:
	C = g + 1
	goto o
}
func Fn60317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H i
	_, _, _ = x, B, D
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < d {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if e|f != 0 {
		goto b
	}
	switch l1 + -28672 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if l1 != 8192 {
		goto e
	}
	g = Fn60202(m, 8192, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn60316(m, l0, 24900, b+12, g, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l0
e:
	if 75 < u(l1) {
		goto f
	}
	if 1 < u(l2) {
		goto g
	}
	s = Fn60209(m, l1, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l3)))
	if 0 < w {
		goto b
	}
	x = Fn60239(m, l0, s, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	z = Fn60286(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn60282(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	o = Fn60202(m, 28673, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = l2
	Fn60316(m, l0, 24902, b+4, o, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	k = Fn60202(m, 28672, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = l2
	Fn60316(m, l0, 24901, b+4, k, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return 0
f:
	if 26 < u(l1+-4096) {
		goto h
	}
	F = Fn60202(m, l1, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	Fn60316(m, l0, 24903, b+4, F, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	D = Fn60243(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, u(l3))) = 1
	goto b
}
func Fn60598(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, S, e, U, b, w, V, x, f, c, d, y, W, l, z, X i
	var A, B, Y, Z, C, D, n, E, aa, o, F, ab, G, K, ac, ad i
	var L, N, q, ae, af, ag, ah, O, r, g, ai, s, P, t i
	var h, Q, R, aj j
	_ = ae
	k = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if k < U {
		t = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	*I(p.Add(a, u(l5))) = 1
b:
	if l1 <= l2 {
		goto f
	}
	*I(p.Add(a, u(l5))) = 8
	t = k
a:
	m.G0 = e + 16
	return t
f:
	w = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	x = i(*T(p.Add(a, v(u(b))+4)))
	if x < w {
		goto g
	}
	f = x >> 5
h:
	h = base.I64_extend_i32_s(f)
	if l2 < h {
		goto i
	}
	Q = h
j:
	if l2 < 0 {
		goto k
	}
	c = base.I32_wrap_i64(Q)
l:
	if l1 < h {
		goto m
	}
	R = h
n:
	if l1 < 0 {
		goto o
	}
	d = base.I32_wrap_i64(R)
p:
	if f <= d {
		n = d
		goto q
	}
	y = 0
	W = *I(p.Add(a, v(u(b))+8))
	l = i(*T(p.Add(a, v(u(b))+4)))
	if l < y {
		goto r
	}
	z = l >> 5
s:
	if u(z) <= u(d) {
		C = y
		goto t
	}
	if d < 1 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l&2 != 0 {
		goto u
	}
	A = X
v:
	B = A + d<<1
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 2))))
	if Y&-1024&65535 != 56320 {
		goto c
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+-2)), 0, 2))))
	C = d - base.B2i32(Z&64512 == 55296)
t:
	D = C
w:
	n = D
q:
	if f <= c {
		q = c
		goto x
	}
	E = 0
	aa = *I(p.Add(a, v(u(b))+8))
	o = i(*T(p.Add(a, v(u(b))+4)))
	if o < E {
		goto y
	}
	F = o >> 5
z:
	if u(F) <= u(c) {
		L = E
		goto A
	}
	if c < 1 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if o&2 != 0 {
		goto B
	}
	G = ab
C:
	K = G + c<<1
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if ac&-1024&65535 != 56320 {
		goto d
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+-2)), 0, 2))))
	L = c - base.B2i32(ad&64512 == 55296)
A:
	N = L
D:
	q = N
x:
	ae = Fn60381(m, b, n, q-n, l3, 0, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l3
	ah = *I(p.Add(a, v(u(b))+8))
	O = i(*H(p.Add(a, v(u(b))+4)))
	r = base.I32_extend16_s(O)
	if r < 0 {
		goto F
	}
	g = r >> 5
G:
	if O&17 != 0 {
		s = 0
		goto e
	}
	if r&2 == 0 {
		goto H
	}
	s = b + 6
e:
	*I(p.Add(a, v(u(l0))+44)) = g
	*I(p.Add(a, v(u(l0))+48)) = s
	*I(p.Add(a, v(u(l0))+28)) = g
	*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_s(g)
	P = g - f
	*I(p.Add(a, v(u(l0))+40)) = P + q
	t = P
	goto a
g:
	f = V
	goto h
i:
	Q = l2
	goto j
k:
	c = w
	goto l
m:
	R = l1
	goto n
o:
	d = 0
	goto p
c:
	D = d
	goto w
r:
	z = W
	goto s
u:
	A = b + 6
	goto v
d:
	N = c
	goto D
y:
	F = aa
	goto z
B:
	G = b + 6
	goto C
E:
	ag = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l3
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
F:
	g = ah
	goto G
H:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	s = ai
	goto e
}
func Fn60784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, c, J, K, o, f, g, h, q, r, s, t, w, j, L i
	var x, y, N, z, O, A, d, C, D, E, P, e, k, Q, R, S i
	var F, T, l, U, V, W, X, Y, n, Z i
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if G&2 == 0 {
		H = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(H+496)), 0, 4))) = 133
		return -1
	}
	c = *I(p.Add(a, u(l0)))
	J = i(*B(p.Add(a, v(u(l0))+32)))
	if J&4 == 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	f = 0
	if o == f {
		j = f
		goto a
	}
	g = K
	h = l1
	q = o
d:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != s {
		goto e
	}
	t = 1
	w = q + -1
	if w != 0 {
		g = g + t
		h = h + t
		q = w
		goto d
	}
	j = f
a:
	if j != 0 {
		L = m.G1
		x = 123
		*I(p.Add(a, base.MemoryEA(m, v(u(L+496)), 0, 4))) = x
		return x
	}
c:
	y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = y
	N = *I(p.Add(a, v(u(c))+124))
	z = N + -1
	*I(p.Add(a, v(u(c))+124)) = z
	O = *I(p.Add(a, v(u(c))+128))
	A = i(u(O) >> (uint(y) % 32))
	if u(A) <= u(z) {
		goto f
	}
	*I(p.Add(a, v(u(c))+128)) = A
f:
	d = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if C == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(c))+80))
	E = 480
	P = *I(p.Add(a, v(u(l0))+20))
	e = D
	k = P * E
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+468)), 0, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, l1, d, base.B2i32(k == 0))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	if R != 0 {
		goto i
	}
	F = e + 480
	if u(D+C*E) <= u(F) {
		goto b
	}
	e = F
	k = k + -480
	goto g
e:
	j = r - s
	goto a
b:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 8
	*I(p.Add(a, v(u(c))+160)) = d
	Y = *I(p.Add(a, v(u(c))+136))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+8)) = n
	Z = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(c))+132)) = Z + 1
	return n
i:
	T = *I(p.Add(a, v(u(c))+124))
	l = T + 1
	*I(p.Add(a, v(u(c))+124)) = l
	U = *I(p.Add(a, v(u(c))+128))
	if l != U {
		goto j
	}
	*I(p.Add(a, v(u(c))+128)) = l << 1
j:
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+496)), 0, 4)))
	return W
h:
	return 0
}
func Fn60953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, z, h, b, j, A, k, c, B, C, D, l, E, F, G, H i
	var J, K, n, d, o, L, q, e, N, O, P, r, Q, R, S, T i
	var U, V, s, f, t, W, w, g, X, Y, Z, x, aa, ab, ac, ad i
	var ae i
	Fn60955(m, l0, l1, l2, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	j = 58
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	k = -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	l = m.T0[D].(func(*base.Module, i, i, i, i, i) i)(m, h, b+j, A+k, c+j, B+k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l == 0 {
		goto f
	}
	if l < 0 {
		goto d
	}
a:
	return
b:
	return
d:
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = J
	*I(p.Add(a, u(l3))) = H
	K = *I(p.Add(a, u(l4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	d = *I(p.Add(a, u(l2)))
	o = 58
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	q = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	r = m.T0[P].(func(*base.Module, i, i, i, i, i) i)(m, n, d+o, L+q, e+o, N+q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if r == 0 {
		goto g
	}
	if r < 0 {
		goto e
	}
	goto a
f:
	F = *I(p.Add(a, v(u(b))+48))
	G = *I(p.Add(a, v(u(c))+48))
	if u(G) <= u(F) {
		goto a
	}
	goto d
e:
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = U
	*I(p.Add(a, u(l2))) = T
	V = *I(p.Add(a, u(l4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	f = *I(p.Add(a, u(l1)))
	t = 58
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	w = -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	x = m.T0[Z].(func(*base.Module, i, i, i, i, i) i)(m, s, f+t, W+w, g+t, X+w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	if x < 0 {
		goto c
	}
	goto a
g:
	R = *I(p.Add(a, v(u(d))+48))
	S = *I(p.Add(a, v(u(e))+48))
	if u(S) <= u(R) {
		goto a
	}
	goto e
c:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
	goto a
h:
	ab = *I(p.Add(a, v(u(f))+48))
	ac = *I(p.Add(a, v(u(g))+48))
	if u(ac) <= u(ab) {
		goto a
	}
	goto c
	goto c
}
func Fn61121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, X, Y, y, aM, n, Z, aa, ab, ac, ad, k, z, ae, af, o i
	var aN, ag, aO, A, aP, q, ah, ai, aj, ak, aQ, al, am, c, an, r i
	var ao, ap, aR, aq, ar, C, aS, s, t, aT, l, aU, aV, aW, aX, aY i
	var as, at, D, E, au, av, F, aw, ax, G, w, x, aZ, a0, a1, ay i
	var az, J, d, K, e, aA, L, aB, N, aC, O, aD, P, aE, aF, Q i
	var aG, aH, R, aI, S, aJ, aK, U, f, g, V, aL, a2, a3, a4, a5 i
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if W == 0 {
		goto d
	}
	X = *I(p.Add(a, u(l1)))
	Y = W + -1
	k = Y
	z = X
	ae = X & (i(1) << (uint(Y) % 32))
e:
	*I(p.Add(a, v(u(l1))+4)) = k
	if ae == 0 {
		goto f
	}
	af = l3 - l2
	if af == 0 {
		goto c
	}
	base.MemoryFill(m, l2, i(0), af)
	return
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(y) < u(aM) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ac = 0
h:
	*I(p.Add(a, u(l1))) = ac
	ad = *I(p.Add(a, u(l1)))
	k = 31
	z = ad
	ae = ad & -2147483648
	goto e
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 4
	Z = 24
	aa = 65280
	ab = 8
	ac = n<<(uint(Z)%32) | n&aa<<(uint(ab)%32) | (i(u(n)>>(uint(ab)%32))&aa | i(u(n)>>(uint(Z)%32)))
	goto h
c:
	return
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(k) < u(o) {
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11538256, 4)))
	ag = k - o
	c = aN & i(u(z)>>(uint(ag)%32))
	an = ag
j:
	*I(p.Add(a, v(u(l1))+4)) = an
	r = l3 - l2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ap = ao + c
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if u(ap) <= u(aR) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	if r == 0 {
		goto c
	}
	base.MemoryFill(m, l2, i(0), r)
	return
i:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 11538256, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(A) < u(aP) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ak = 0
m:
	*I(p.Add(a, u(l1))) = ak
	aQ = *I(p.Add(a, u(l1)))
	al = o - k
	am = 32 - al
	c = i(j(i(u(aQ)>>(uint(am)%32))) | j(aO&z<<(uint(al)%32)))
	an = am
	goto j
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + 4
	ah = 24
	ai = 65280
	aj = 8
	ak = q<<(uint(ah)%32) | q&ai<<(uint(aj)%32) | (i(u(q)>>(uint(aj)%32))&ai | i(u(q)>>(uint(ah)%32)))
	goto m
k:
	aq = -1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	aS = *I(p.Add(a, v(u(l1))+4))
	s = ao
	t = aS
n:
	if u(t) < u(C) {
		goto o
	}
	aT = *I(p.Add(a, u(l1)))
	D = t
	E = aT
p:
	au = *I(p.Add(a, u(ar)))
	av = D - C
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(au+i(u(E)>>(uint(av)%32))&i(j(aq<<(uint(C)%32))^j(aq))<<1)), 0, 2))))
	aw = base.I32_extend16_s(F)
	if -1 < aw {
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aw)
	V = D - i(u(F)>>8)&31
r:
	aL = s + 1
	if aL != ap {
		s = aL
		t = V
		goto n
	}
	*I(p.Add(a, v(u(l1))+4)) = V
s:
	switch r + -9 {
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
b:
	a4 = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+r+-8)), 0, 4))) = a4
	a5 = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l1))+16)) = a5 + c
	goto c
o:
	l = *I(p.Add(a, v(u(l1))+8))
	aU = *I(p.Add(a, v(u(l1))+12))
	if !(u(l) <= u(aU+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto s
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	aX = i(*B(p.Add(a, v(u(l))+1)))
	*I(p.Add(a, v(u(l1))+8)) = l + 3
	aY = *I(p.Add(a, u(l1)))
	as = 24
	at = aW | aY<<(uint(as)%32) | aX<<8 | aV<<16
	*I(p.Add(a, u(l1))) = at
	D = t + as
	E = at
	goto p
q:
	ax = au + F<<1
	G = E
	w = av
x:
	if u(w) <= 7 {
		goto y
	}
	J = G
	d = w
z:
	K = d + -8
	e = i(u(J) >> (uint(K) % 32))
	aA = ax + i(u(e)>>6)&2
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if -1 < L {
		goto A
	}
	f = L
	g = d + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(f)
	V = g
	goto r
B:
	f = U
	g = K
	goto a
y:
	x = *I(p.Add(a, v(u(l1))+8))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = x + 3
	ay = 24
	az = a0<<8 | (a1 | G<<(uint(ay)%32)) | aZ<<16
	*I(p.Add(a, u(l1))) = az
	J = az
	d = w | ay
	goto z
A:
	aB = aA + L<<1 + i(u(e)>>5)&2
	N = i(*T(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	if !(-1 < N) {
		f = N
		g = d + -2
		goto a
	}
	aC = aB + N<<1 + i(u(e)>>4)&2
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if !(-1 < O) {
		f = O
		g = d + -3
		goto a
	}
	aD = aC + O<<1 + i(u(e)>>3)&2
	P = i(*T(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))))
	if !(-1 < P) {
		f = P
		g = d + -4
		goto a
	}
	aE = 2
	aF = aD + P<<1 + i(u(e)>>(uint(aE)%32))&aE
	Q = i(*T(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if !(-1 < Q) {
		f = Q
		g = d + -5
		goto a
	}
	aG = 1
	aH = aF + Q<<(uint(aG)%32) + i(u(e)>>(uint(aG)%32))&2
	R = i(*T(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))))
	if !(-1 < R) {
		f = R
		g = d + -6
		goto a
	}
	aI = aH + R<<1 + e&2
	S = i(*T(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 2))))
	if !(-1 < S) {
		f = S
		g = d + -7
		goto a
	}
	aJ = 1
	aK = aI + S<<(uint(aJ)%32) + e<<(uint(aJ)%32)&2
	U = i(*T(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 2))))
	if U < 0 {
		goto B
	}
	ax = aK + U<<1
	G = J
	w = K
	goto x
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	goto b
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	a2 = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(a2)
	a3 = i(u(c) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(a3)
	goto b
u:
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(c)
	goto b
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	goto b
}
func Fn61185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var c, f, q, r, s, d, t, w, x, y, z, A, C, D, E, F i
	var G, H, K, L, g, h, N, k, O, P, Q, R, S, T, U, V i
	var W, l, X, n, Y, Z, aa, ab, ac, ad, ae, e, af i
	var ag, ah, o, ai, aj j
	_ = K
	c = l3
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	f = *I(p.Add(a, v(u(l0))+172))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 412, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	d = r + s*68
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+w)), 3, 1))) = b(c)
	x = *I(p.Add(a, v(u(d))+32))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = i(u(c) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+y)), 2, 1))) = b(z)
	A = *I(p.Add(a, v(u(d))+32))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	D = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+C)), 1, 1))) = b(D)
	E = *I(p.Add(a, v(u(d))+32))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	G = i(u(c) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+F)), 0, 1))) = b(G)
	H = i(*B(p.Add(a, v(u(l1))+2)))
	K = Fn61062(m, l0, H, f, l2, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	h = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 412, 4)))
	k = i(*B(p.Add(a, v(u(l1))+2)))
	O = *I(p.Add(a, v(u(h))+124))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(O+k<<3)), 0, 8)))
	P = Fn61151(m, l0, N+k*68, f, 4, 1, ah)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = g
		goto b
	}
e:
	o = *J(p.Add(a, v(u(l0))+224))
	if o == l4 {
		goto c
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 504, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, j) i)(m, l0, l1, l2, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	V = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(V+496)), 0, 4))) = 141
	W = i(*B(p.Add(a, v(u(l1))+2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = W
	ai = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, v(u(l0))+272)) = ai
	e = 1
b:
	*J(p.Add(a, v(u(l0))+224)) = ag
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(af)
	return e
a:
	return 0
d:
	e = g
	goto b
c:
	l = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 412, 4)))
	n = i(*B(p.Add(a, v(u(l1))+2)))
	Y = *I(p.Add(a, v(u(l0))+168))
	Z = *I(p.Add(a, v(u(l))+124))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(Z+n<<3)), 0, 8)))
	aa = Fn61167(m, l0, X+n*68, Y, 4, 8, aj)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		e = g
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+168))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ad == ae {
		goto e
	}
	goto d
	goto d
}
func Fn61608(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18528064, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18527960
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527960), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527964), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527968), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527972), 4))), u(c))
			*I(p.Add(a, k[47])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527992), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527996), 4))), u(c))
			*I(p.Add(a, k[48])) = h
			*I(p.Add(a, k[49])) = 8650
			*I(p.Add(a, k[50])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18528000), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18528008), 4))), u(c))
			e = 0
			*J(p.Add(a, k[51])) = e
			*I(p.Add(a, k[52])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527940), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527944), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527948), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18527952), 4))), u(c))
			*I(p.Add(a, k[53])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18528052), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18528056), 4))), u(c))
			*J(p.Add(a, k[54])) = e
			*J(p.Add(a, k[55])) = 4294967300
			*I(p.Add(a, k[56])) = 25622
			*I(p.Add(a, k[57])) = 25623
			*I(p.Add(a, k[58])) = 25624
			*B(p.Add(a, k[59])) = b(d)
			*I(p.Add(a, k[60])) = c
			*I(p.Add(a, k[61])) = c
		}
	}
	return 0
}
func Fn61649(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18667092, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18666980
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666980), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666984), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666988), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666992), 4))), u(c))
			*I(p.Add(a, k[62])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18667012), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18667016), 4))), u(c))
			*I(p.Add(a, k[63])) = h
			*I(p.Add(a, k[64])) = 8650
			*I(p.Add(a, k[65])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18667020), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18667028), 4))), u(c))
			e = 0
			*J(p.Add(a, k[66])) = e
			*I(p.Add(a, k[67])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666960), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666964), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666968), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18666972), 4))), u(c))
			*I(p.Add(a, k[68])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18667072), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18667076), 4))), u(c))
			*J(p.Add(a, k[69])) = e
			*J(p.Add(a, k[70])) = 4294967300
			*I(p.Add(a, k[71])) = 25631
			*I(p.Add(a, k[72])) = 25632
			*I(p.Add(a, k[73])) = 25633
			*B(p.Add(a, k[74])) = b(d)
			*I(p.Add(a, k[75])) = c
			*I(p.Add(a, k[76])) = c
		}
	}
	return 0
}
func Fn61775(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18695196, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18695092
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695092), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695096), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695100), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695104), 4))), u(c))
			*I(p.Add(a, k[77])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695124), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695128), 4))), u(c))
			*I(p.Add(a, k[78])) = h
			*I(p.Add(a, k[79])) = 8650
			*I(p.Add(a, k[80])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695132), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695140), 4))), u(c))
			e = 0
			*J(p.Add(a, k[81])) = e
			*I(p.Add(a, k[82])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695072), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695076), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695080), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695084), 4))), u(c))
			*I(p.Add(a, k[83])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695184), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695188), 4))), u(c))
			*J(p.Add(a, k[84])) = e
			*J(p.Add(a, k[85])) = 4294967300
			*I(p.Add(a, k[86])) = 25665
			*I(p.Add(a, k[87])) = 25666
			*I(p.Add(a, k[88])) = 25667
			*B(p.Add(a, k[89])) = b(d)
			*I(p.Add(a, k[90])) = c
			*I(p.Add(a, k[91])) = c
		}
	}
	return 0
}
func Fn61804(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18695388, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18695284
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695284), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695288), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695292), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695296), 4))), u(c))
			*I(p.Add(a, k[92])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695316), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695320), 4))), u(c))
			*I(p.Add(a, k[93])) = h
			*I(p.Add(a, k[94])) = 8650
			*I(p.Add(a, k[95])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695324), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695332), 4))), u(c))
			e = 0
			*J(p.Add(a, k[96])) = e
			*I(p.Add(a, k[97])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695264), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695268), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695272), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695276), 4))), u(c))
			*I(p.Add(a, k[98])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695376), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695380), 4))), u(c))
			*J(p.Add(a, k[99])) = e
			*J(p.Add(a, k[100])) = 4294967300
			*I(p.Add(a, k[101])) = 25671
			*I(p.Add(a, k[102])) = 25672
			*I(p.Add(a, k[103])) = 25673
			*B(p.Add(a, k[104])) = b(d)
			*I(p.Add(a, k[105])) = c
			*I(p.Add(a, k[106])) = c
		}
	}
	return 0
}
func Fn61915(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701336, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18701204
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701204), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701208), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701212), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701216), 4))), u(c))
			*I(p.Add(a, k[107])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701236), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701240), 4))), u(c))
			*I(p.Add(a, k[108])) = h
			*I(p.Add(a, k[109])) = 8650
			*I(p.Add(a, k[110])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701244), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701252), 4))), u(c))
			e = 0
			*J(p.Add(a, k[111])) = e
			*I(p.Add(a, k[112])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701184), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701188), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701192), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701196), 4))), u(c))
			*I(p.Add(a, k[113])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701296), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701300), 4))), u(c))
			*J(p.Add(a, k[114])) = e
			*J(p.Add(a, k[115])) = 4294967300
			*I(p.Add(a, k[116])) = 25676
			*I(p.Add(a, k[117])) = 25677
			*I(p.Add(a, k[118])) = 25678
			*B(p.Add(a, k[119])) = b(d)
			*I(p.Add(a, k[120])) = c
			*I(p.Add(a, k[121])) = c
		}
	}
	return 0
}
func Fn62071(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701592, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18701488
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701488), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701492), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701496), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701500), 4))), u(c))
			*I(p.Add(a, k[122])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701520), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701524), 4))), u(c))
			*I(p.Add(a, k[123])) = h
			*I(p.Add(a, k[124])) = 8650
			*I(p.Add(a, k[125])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701528), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701536), 4))), u(c))
			e = 0
			*J(p.Add(a, k[126])) = e
			*I(p.Add(a, k[127])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701468), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701472), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701476), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701480), 4))), u(c))
			*I(p.Add(a, k[128])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701580), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701584), 4))), u(c))
			*J(p.Add(a, k[129])) = e
			*J(p.Add(a, k[130])) = 4294967300
			*I(p.Add(a, k[131])) = 25769
			*I(p.Add(a, k[132])) = 25770
			*I(p.Add(a, k[133])) = 25771
			*B(p.Add(a, k[134])) = b(d)
			*I(p.Add(a, k[135])) = c
			*I(p.Add(a, k[136])) = c
		}
	}
	return 0
}
func Fn62100(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18711016
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711016), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711020), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711024), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711028), 4))), u(c))
			*I(p.Add(a, k[137])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711048), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711052), 4))), u(c))
			*I(p.Add(a, k[138])) = h
			*I(p.Add(a, k[139])) = 8650
			*I(p.Add(a, k[140])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711056), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711064), 4))), u(c))
			e = 0
			*J(p.Add(a, k[141])) = e
			*I(p.Add(a, k[142])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18710996), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711000), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711004), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711008), 4))), u(c))
			*I(p.Add(a, k[143])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711108), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711112), 4))), u(c))
			*J(p.Add(a, k[144])) = e
			*J(p.Add(a, k[145])) = 4294967300
			*I(p.Add(a, k[146])) = 25772
			*I(p.Add(a, k[147])) = 25773
			*I(p.Add(a, k[148])) = 25774
			*B(p.Add(a, k[149])) = b(d)
			*I(p.Add(a, k[150])) = c
			*I(p.Add(a, k[151])) = c
		}
	}
	return 0
}
func Fn62118(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18711148
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711148), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711152), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711156), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711160), 4))), u(c))
			*I(p.Add(a, k[152])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711180), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711184), 4))), u(c))
			*I(p.Add(a, k[153])) = h
			*I(p.Add(a, k[154])) = 8650
			*I(p.Add(a, k[155])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711188), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711196), 4))), u(c))
			e = 0
			*J(p.Add(a, k[156])) = e
			*I(p.Add(a, k[157])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711128), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711132), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711136), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711140), 4))), u(c))
			*I(p.Add(a, k[158])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711240), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18711244), 4))), u(c))
			*J(p.Add(a, k[159])) = e
			*J(p.Add(a, k[160])) = 4294967300
			*I(p.Add(a, k[161])) = 25778
			*I(p.Add(a, k[162])) = 25779
			*I(p.Add(a, k[163])) = 25780
			*B(p.Add(a, k[164])) = b(d)
			*I(p.Add(a, k[165])) = c
			*I(p.Add(a, k[166])) = c
		}
	}
	return 0
}
func Fn62148(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d i
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18733392, 1))))
	if f != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
		if g == 0 {
		} else {
			c = 0
			h = 18733288
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733288), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733292), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733296), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733300), 4))), u(c))
			*I(p.Add(a, k[167])) = 64
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733320), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733324), 4))), u(c))
			*I(p.Add(a, k[168])) = h
			*I(p.Add(a, k[169])) = 8650
			*I(p.Add(a, k[170])) = 8
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733328), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733336), 4))), u(c))
			e = 0
			*J(p.Add(a, k[171])) = e
			*I(p.Add(a, k[172])) = 20
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733268), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733272), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733276), 4))), u(c))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733280), 4))), u(c))
			*I(p.Add(a, k[173])) = 4
			d = 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733380), 4))), u(d))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18733384), 4))), u(c))
			*J(p.Add(a, k[174])) = e
			*J(p.Add(a, k[175])) = 4294967300
			*I(p.Add(a, k[176])) = 25785
			*I(p.Add(a, k[177])) = 25786
			*I(p.Add(a, k[178])) = 25787
			*B(p.Add(a, k[179])) = b(d)
			*I(p.Add(a, k[180])) = c
			*I(p.Add(a, k[181])) = c
		}
	}
	return 0
}
func Fn62568(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, s, k, t, b, w, x, c, y, d, l, e, f, z, g, A i
	var n, B, o, C, D, E, F, G, H, J, h, K, q, L, r i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+24)) = j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+28)) = s
	if j != 0 {
		goto c
	}
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if k != 0 {
		d = k
		goto f
	}
	t = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	if b == t {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	c = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+228)) = c
	if c == 0 {
		goto a
	}
	d = c
f:
	l = 0
g:
	e = *I(p.Add(a, v(u(l0))+28))
	f = *I(p.Add(a, v(u(l0))+176))
	if u(e) < u(f) {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+184))
	g = *I(p.Add(a, v(u(l0))+180))
	A = base.I32_div_s(z-g, i(232))
	if g == 0 {
		goto d
	}
	n = e - f
	if u(n) < u(A) {
		goto h
	}
d:
	if l&1 != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+184))
	o = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+184)) = o
	C = base.I32_div_s(B-o, i(232))
	*I(p.Add(a, v(u(l0))+176)) = C + f
	Fn62547(m, l0+196)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, d, l0+172, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	l = G
	goto g
c:
	return 137
a:
	q = 0
	*I(p.Add(a, v(u(l0))+28)) = q
	L = *I(p.Add(a, v(u(l0))+24))
	r = L + 1
	*I(p.Add(a, v(u(l0))+24)) = r
	if r == q {
		goto e
	}
	goto c
b:
	return 0
h:
	*I(p.Add(a, v(u(l0))+36)) = e + 1
	J = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = J
	h = g + n*232
	*I(p.Add(a, v(u(l0))+20)) = h
	base.MemoryCopy(m, l0+40, h+4, i(128))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	*I(p.Add(a, v(u(l0))+168)) = K
	return 0
}
func Fn62815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, o, e, k, c, f, q, r, s, g, t, l, w, x, y, z i
	var A, C, E, F, G, K, L, N, O, P, Q, R, S, T, V, W i
	var X, Y, Z, n i
	var aa, ab, ac, ad, ae j
	var af, ag d
	_, _, _, _, _, _ = y, E, L, Q, V, X
	h = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == h {
		goto c
	}
	c = k
	f = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = q
f:
	switch l & 65535 {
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
	}
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != 0 {
		c = n
		f = f + 4
		goto d
	}
c:
	m.G0 = e + 16
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(g)>>3))), 0, 1))))
	if i(u(t)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	l = g
	goto f
l:
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 7264, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = af
	X = Fn10754(m, c, e+8, d(1.7976931348623157e+308))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(c))+4))
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = ag
	goto a
k:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7256, 8)))
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	V = m.T0[T].(func(*base.Module, i, j, i) i)(m, c, ae, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
j:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7248, 8)))
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, c, ad, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
i:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7240, 8)))
	G = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, c, ac, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
h:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7232, 8)))
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	E = m.T0[C].(func(*base.Module, i, j, i) i)(m, c, ab, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
g:
	aa = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 7224, 4))))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, c, aa, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return 0
}
func Fn63566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, e, G, H, J, h, K, j, k, l, L, N, n, O, o i
	var q, P, d, c, Q, R, r, S, s, T, t, V, w, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, x, ar, as, at, y, z, au, A, f, B, C, av, D, g i
	var E i
	_, _, _, _ = R, S, T, V
	F = m.G0
	b = F - 64
	m.G0 = b
	e = l1 + 24
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if G != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = e
a:
	q = 128
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = P
	base.MemoryFill(m, b+8, i(0), i(56))
	d = l1 + 192
	c = b + 8
	Q = base.AtomicLoad32_8u(m, d, i(0))
	if Q != 1 {
		goto b
	}
	R = 4
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	S = 8
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	T = 12
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	V = 16
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = W + X
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = Y + Z
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = aa + ab
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = ac + ad
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4)))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = ae + af
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4)))))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = ag + ah
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(28), 4)))))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = ai + aj
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4)))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak + al
	if u(s) <= u(r) {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = s - r + am
e:
	if u(w) <= u(t) {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = w - t + an
b:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ap = *I(p.Add(a, v(u(b))+8))
	aq = *I(p.Add(a, v(u(b))+12))
	x = ap - aq
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = ao + x
	ar = *I(p.Add(a, v(u(b))+32))
	as = *I(p.Add(a, v(u(b))+16))
	at = *I(p.Add(a, v(u(b))+20))
	y = as - at
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = ar + y
	z = *I(p.Add(a, v(u(b))+36))
	au = *I(p.Add(a, v(u(b))+44))
	A = z - au
	if u(z) < u(A) {
		goto f
	}
	f = A
g:
	*I(p.Add(a, v(u(b))+36)) = f
	B = y - f
	*I(p.Add(a, v(u(b))+56)) = B
	C = *I(p.Add(a, v(u(b))+28))
	av = *I(p.Add(a, v(u(b))+40))
	D = C - av
	if u(C) < u(D) {
		goto h
	}
	g = D
i:
	*I(p.Add(a, v(u(b))+28)) = g
	E = x - g
	*I(p.Add(a, v(u(b))+48)) = E
	if -1 < E {
		goto j
	}
	*I(p.Add(a, v(u(b))+48)) = 0
j:
	if -1 < B {
		goto k
	}
	*I(p.Add(a, v(u(b))+56)) = 0
k:
	base.MemoryCopy(m, l0+28, b+8, i(56))
	m.G0 = b + 64
	return
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	J = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	if h != 0 {
		goto l
	}
	j = 0
m:
	k = *I(p.Add(a, v(u(l1))+156))
	if u(j+-1) < u(H) {
		goto n
	}
	l = e
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l
	if k == 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l1))+164))
	N = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if n != 0 {
		goto p
	}
	o = 0
q:
	if u(o+-1) < u(L) {
		q = 136
		goto d
	}
	goto a
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	j = K
	goto m
n:
	l = k
	goto o
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1968, 4)))
	o = O
	goto q
f:
	f = 0
	goto g
h:
	g = 0
	goto i
}
func Fn64232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, aU, e, ap, aq, aV, aW, ar, x, n, aX, as, at, y, au, av i
	var z, aY, aZ, a0, c, g, d, aa, a1, s i
	var f, A, C, ab, ac, D, ad, a2, o, aw, ax, a3, a4, a5, q, h j
	var k, r, ae, ay, az, E, aA, a6, F, af, aB, aC, G, aD, a7, H j
	var ag, aE, aF, K, aG, a8, L, ah, aH, a9, ba, bb, N, ai, O, aI j
	var aJ, aK, aL, aM, bc, P, aj, ak, Q, aN, aO, aP, aQ, aR, bd, t j
	var l, R, w, aS, aT, S, al, am, an, T, be, V, W, bf, X, Y j
	var bg, Z j
	_ = a1
	ao = 0
	aU = m.G0
	e = aU - 160
	m.G0 = e
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = f
	*I(p.Add(a, u(e))) = 11545516
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = f
	A = -1
	*J(p.Add(a, v(u(e))+32)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = f
	*J(p.Add(a, v(u(e))+64)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8))) = f
	*J(p.Add(a, v(u(e))+96)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8))) = f
	*J(p.Add(a, v(u(e))+128)) = A
	*B(p.Add(a, v(u(e))+8)) = b(ao)
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1+l2<<2, i(420), 4)))))
	if aq == ao {
		goto l
	}
	Fn61849(m, e+8, aq+200)
	a = m.M
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = l2
	*I(p.Add(a, v(u(e))+152)) = l1
	*I(p.Add(a, v(u(e))+144)) = 11547028
	*I(p.Add(a, v(u(e))+148)) = e
	Fn62249(m, 18565084, e+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	aW = i(*B(p.Add(a, v(u(e))+8)))
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1+l2<<2, i(420), 4)))))
	x = 134
	if aW != 0 {
		goto m
	}
	if ar == 0 {
		s = x
		goto a
	}
m:
	n = l0 + 24
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aX)
	as = l0 + 28
	at = l1 + 12
	if as == at {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	if 191 < u(y+-1) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 196, 4))) = y
	if y == 0 {
		goto b
	}
	base.MemoryCopy(m, as, at, y)
b:
	au = l0 + 224
	av = l1 + 208
	if au == av {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	if 191 < u(z+-1) {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 392, 4))) = z
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, au, av, z)
c:
	aY = Fn63367(m, n, ar, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	if aY != 0 {
		s = x
		goto a
	}
	if ap&3 != 2 {
		s = x
		goto a
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if ap != a0 {
		s = x
		goto a
	}
	c = l0 + 616
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = e + 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = C
	if C == 0 {
		goto e
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	if v(ac) < v(ab) {
		goto e
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = D * ac
	*J(p.Add(a, v(u(c))+136)) = D * ab
	ad = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(c))+128)) = D * ad
	a2 = base.I64_div_u_s(ad, C)
	*J(p.Add(a, v(u(c))+144)) = D * a2
	q = C
	h = ab
	k = ac
	r = ad
	aa = 0
f:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = ae
	if ae == 0 {
		goto g
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	if v(az) < v(ay) {
		goto g
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = E * az
	*J(p.Add(a, v(u(c))+176)) = E * ay
	aA = *J(p.Add(a, v(u(d))+48))
	*J(p.Add(a, v(u(c))+168)) = E * aA
	a6 = base.I64_div_u_s(aA, ae)
	*J(p.Add(a, v(u(c))+184)) = E * a6
p:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = af
	if af == 0 {
		goto h
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	if v(aC) < v(aB) {
		goto h
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = G * aC
	*J(p.Add(a, v(u(c))+216)) = G * aB
	aD = *J(p.Add(a, v(u(d))+80))
	*J(p.Add(a, v(u(c))+208)) = G * aD
	a7 = base.I64_div_u_s(aD, af)
	*J(p.Add(a, v(u(c))+224)) = G * a7
q:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8))) = ag
	if ag == 0 {
		goto i
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if v(aF) < v(aE) {
		goto i
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 8))) = K * aF
	*J(p.Add(a, v(u(c))+256)) = K * aE
	aG = *J(p.Add(a, v(u(d))+112))
	*J(p.Add(a, v(u(c))+248)) = K * aG
	a8 = base.I64_div_u_s(aG, ag)
	*J(p.Add(a, v(u(c))+264)) = K * a8
r:
	ah = *J(p.Add(a, v(u(d))+40))
	if base.B2i32(ah == 0) == 0 {
		goto s
	}
	aH = 0
	N = -1
	ai = aH
	O = aH
t:
	aI = *J(p.Add(a, v(u(d))+72))
	if aI == 0 {
		P = N
		aj = ah
		ak = ai
		Q = O
		goto u
	}
	aJ = *J(p.Add(a, v(u(d))+96))
	if v(aJ) < v(O) {
		goto v
	}
	aK = aJ
w:
	aL = *J(p.Add(a, v(u(d))+88))
	if v(N) < v(aL) {
		goto x
	}
	aM = aL
y:
	bc = *J(p.Add(a, v(u(d))+80))
	P = aM
	aj = aI + ah
	ak = bc + ai
	Q = aK
u:
	aN = *J(p.Add(a, v(u(d))+104))
	if aN == 0 {
		t = P
		l = aj
		R = ak
		w = Q
		goto z
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if v(aO) < v(Q) {
		goto A
	}
	aP = aO
B:
	aQ = *J(p.Add(a, v(u(d))+120))
	if v(P) < v(aQ) {
		goto C
	}
	aR = aQ
D:
	bd = *J(p.Add(a, v(u(d))+112))
	t = aR
	l = aN + aj
	R = bd + ak
	w = aP
z:
	a1 = base.B2i32(l == 0)
	if l == 0 {
		S = q
		al = k
		am = h
		an = r
		goto E
	}
	if v(w) < v(k) {
		goto F
	}
	aS = w
G:
	if v(h) < v(t) {
		goto H
	}
	aT = t
I:
	S = l + q
	al = aS
	am = aT
	an = R + r
E:
	*J(p.Add(a, v(u(c))+40)) = q
	if aa|base.B2i32(v(k) < v(h)) != 0 {
		goto J
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(c))+72)) = T * k
	*J(p.Add(a, v(u(c))+56)) = T * h
	*J(p.Add(a, v(u(c))+48)) = T * r
	be = base.I64_div_u_s(r, q)
	*J(p.Add(a, v(u(c))+64)) = T * be
K:
	*J(p.Add(a, v(u(c))+80)) = l
	if l == 0 {
		goto j
	}
	if v(w) < v(t) {
		goto j
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(c))+112)) = W * w
	*J(p.Add(a, v(u(c))+96)) = W * t
	*J(p.Add(a, v(u(c))+88)) = W * R
	bf = base.I64_div_u_s(R, l)
	*J(p.Add(a, v(u(c))+104)) = W * bf
L:
	*J(p.Add(a, u(c))) = S
	if S == 0 {
		goto k
	}
	if v(al) < v(am) {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(c))+32)) = Y * al
	*J(p.Add(a, v(u(c))+16)) = Y * am
	*J(p.Add(a, v(u(c))+8)) = Y * an
	bg = base.I64_div_u_s(an, S)
	*J(p.Add(a, v(u(c))+24)) = Y * bg
M:
	s = 0
a:
	m.G0 = e + 160
	return s
d:
	return 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 196, 4))) = 0
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 392, 4))) = 0
	goto c
e:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+768)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+760)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+752)), 0, 8))) = o
	aw = *J(p.Add(a, v(u(d))+8))
	if base.B2i32(aw == o) != 0 {
		ax = 0
		q = o
		h = -1
		k = ax
		r = ax
		aa = 1
		goto f
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	a4 = *J(p.Add(a, v(u(d))+24))
	a5 = *J(p.Add(a, v(u(d))+16))
	q = aw
	h = a4
	k = a3
	r = a5
	aa = 0
	goto f
g:
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+808)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+800)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+792)), 0, 8))) = F
	goto p
h:
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+848)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+840)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+832)), 0, 8))) = H
	goto q
i:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+888)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+880)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 8))) = L
	goto r
s:
	a9 = *J(p.Add(a, v(u(d))+64))
	ba = *J(p.Add(a, v(u(d))+56))
	bb = *J(p.Add(a, v(u(d))+48))
	N = ba
	ai = bb
	O = a9
	goto t
v:
	aK = O
	goto w
x:
	aM = N
	goto y
A:
	aP = Q
	goto B
C:
	aR = P
	goto D
F:
	aS = k
	goto G
H:
	aT = h
	goto I
J:
	V = 0
	*J(p.Add(a, v(u(c))+48)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+688)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+680)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 8))) = V
	goto K
j:
	X = 0
	*J(p.Add(a, v(u(c))+88)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+728)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+720)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+712)), 0, 8))) = X
	goto L
k:
	Z = 0
	*J(p.Add(a, v(u(c))+8)) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+648)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+640)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+632)), 0, 8))) = Z
	goto M
}
func Fn64525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, y, c, t, w, z, d, x, h, A, n, j, B i
	var o, C, q, r, k, D, l, E, s, F, G i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = base.I32_popcnt(b)
	if 1 < u(g) {
		goto g
	}
	c = (b + -1) & e
a:
	t = *I(p.Add(a, u(l0)))
	w = t + c<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	d = z
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x != l1 {
		d = x
		goto h
	}
	if d == l0+24 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(g) {
		goto j
	}
	n = h & (b + -1)
b:
	if n == c {
		q = f
		goto k
	}
i:
	if f == 0 {
		goto l
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(g) {
		goto m
	}
	o = j & (b + -1)
c:
	if o == c {
		r = f
		goto d
	}
l:
	*I(p.Add(a, u(w))) = 0
	C = *I(p.Add(a, u(l1)))
	q = C
k:
	if q != 0 {
		r = q
		goto d
	}
	s = 0
e:
	*I(p.Add(a, u(d))) = s
	*I(p.Add(a, u(l1))) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = F + -1
	Fn64520(m, l0+28, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto n
	}
	return
g:
	if u(e) < u(b) {
		c = e
		goto a
	}
	y = base.I32_rem_u_s(e, b)
	c = y
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 < u(g) {
		goto o
	}
	l = k & (b + -1)
f:
	if l == c {
		s = r
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t+l<<2)), 0, 4))) = d
	E = *I(p.Add(a, u(l1)))
	s = E
	goto e
j:
	if u(h) < u(b) {
		n = h
		goto b
	}
	A = base.I32_rem_u_s(h, b)
	n = A
	goto b
m:
	if u(j) < u(b) {
		o = j
		goto c
	}
	B = base.I32_rem_u_s(j, b)
	o = B
	goto c
o:
	if u(k) < u(b) {
		l = k
		goto f
	}
	D = base.I32_rem_u_s(k, b)
	l = D
	goto f
n:
	return
}
func Fn64746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, g, h, d, k, x, l, y, z, A, C, e, D, E, F i
	var G, n, o, H, K, L, q, N, O, P, Q, r, R, T, s, U i
	var t, f i
	var V j
	_ = N
	w = m.G0
	c = w - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == h {
		goto c
	}
	d = g
d:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if x < 0 {
		goto e
	}
	l = 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = y
	V = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = V
f:
	e = Fn64747(m, l0, c, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	if e != 0 {
		goto h
	}
	n = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, v(u(c))+16))
	H = *I(p.Add(a, v(u(c))+24))
	if u(H) <= u(o) {
		q = n
		goto i
	}
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))) = b(K)
	L = *I(p.Add(a, v(u(c))+12))
	q = L
i:
	N = Fn7951(m, d+12, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(c))+28)))
	if T != 1 {
		goto j
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	U = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, U)
	a = m.M
j:
	t = d + 24
	if t != h {
		d = t
		goto d
	}
c:
	f = 0
b:
	m.G0 = c + 32
	return f
h:
	Q = i(*B(p.Add(a, v(u(c))+28)))
	if Q != 1 {
		f = e
		goto b
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	R = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, R)
	a = m.M
	f = e
	goto b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn7948(m, c, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
k:
	return 0
}
func Fn65203(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, R, c, S, T, U, V, z, W, X, Y, A, C, l, D, q i
	var Z, d, aa, E, ab, r, ac, ad, e, F, s, G, H, K, L, ae i
	var af, ag, ah, ai, aj, N, t, w, O, n, x, ak, f, al, P, am i
	var y, an, ao, g, Q, h i
	var ap, aq j
	_ = X
	o = 0
	R = m.G0
	c = R - 304
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = o
	ap = *J(p.Add(a, base.MemoryEA(m, 0, 11582312, 8)))
	*J(p.Add(a, v(u(c))+280)) = ap
	aq = *J(p.Add(a, k[182]))
	*J(p.Add(a, v(u(c))+272)) = aq
	base.MemoryFill(m, c+16, i(0), i(256))
	if l0 == 0 {
		h = o
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, 15078284, l0, c+272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		h = o
		goto a
	}
	z = -1
	W = Fn9478(m, l0)
	a = m.M
	if u(W+-256) < 4294967039 {
		h = z
		goto a
	}
	*I(p.Add(a, u(c))) = l0
	X = Fn9423(m, c+16, 256, 202486, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = c + 16
	C = 1409934
	l = c + 300
	if A != 0 {
		q = A
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if D != 0 {
		q = D
		goto e
	}
	e = 0
c:
	if e == 0 {
		h = z
		goto a
	}
	F = e
	s = 1040187392
	G = 0
f:
	H = 0
	K = 1
g:
	L = H << 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 11582284, 4)))
	af = *I(p.Add(a, k[183]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, 15078284, ae, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto h
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 11582320, 4)))
	t = s & (aj ^ -1)
	w = 1
i:
	O = 1409934
	n = c + 300
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		goto j
	}
	g = 0
d:
	if g != 0 {
		F = g
		s = t
		G = w
		goto f
	}
	if w != 0 {
		goto k
	}
	Q = -1
l:
	h = Q
a:
	m.G0 = c + 304
	return h
b:
	return 0
e:
	Z = Fn9488(m, q, C)
	a = m.M
	d = q + Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aa == 0 {
		E = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = E
		e = E
		goto c
	}
	ab = Fn9473(m, d, C)
	a = m.M
	r = d + ab
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ac != 0 {
		ad = 0
		*B(p.Add(a, u(r))) = b(ad)
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = r + 1
		e = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	e = d
	goto c
m:
	t = s
	w = G
	goto i
h:
	N = 1
	if K&N != 0 {
		H = N
		K = 0
		goto g
	}
	goto m
j:
	ak = Fn9488(m, x, O)
	a = m.M
	f = x + ak
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if al == 0 {
		P = 0
		*I(p.Add(a, u(n))) = P
		g = P
		goto d
	}
	am = Fn9473(m, f, O)
	a = m.M
	y = f + am
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if an != 0 {
		ao = 0
		*B(p.Add(a, u(y))) = b(ao)
		*I(p.Add(a, u(n))) = y + 1
		g = f
		goto d
	}
	*I(p.Add(a, u(n))) = 0
	g = f
	goto d
k:
	Q = t
	goto l
}
func Fn65415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, P, d, Q, y, z, A, R, S, T, U, C, o, f, g, q i
	var h, V, j, r, s, t, D, E, w, W, b, x, X, Y, Z, k i
	var l, aa, ab, F, ac, G, H, c, e, J, ad, ae, af, K, L, N i
	var O i
	_ = W
	n = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z == A {
		c = n
		e = n
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = *I(p.Add(a, v(u(l0))+12))
	C = 0
	o = z
	f = C
	g = C
	q = A
	h = U
b:
	V = base.I32_div_s(q-o, i(84))
	j = *I(p.Add(a, v(u(d))+12))
	r = o
	s = V
c:
	t = i(u(s) >> 1)
	D = 84
	E = r + t*D
	w = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	W = base.B2i32(u(w) < u(j))
	if u(w) < u(j) {
		goto d
	}
	b = r
e:
	if u(w) < u(j) {
		goto f
	}
	x = t
g:
	if x != 0 {
		r = b
		s = x
		goto c
	}
	if b == q {
		c = f
		e = g
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if X != j {
		c = f
		e = g
		goto a
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 78, 1))))
	if Y != 1 {
		k = f
		l = g
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Z + -1
	k = b
	l = h
h:
	aa = *I(p.Add(a, v(u(l0))+48))
	ab = *I(p.Add(a, v(u(l0))+16))
	F = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, aa, d+12, h, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	if F < 1 {
		c = k
		e = l
		goto a
	}
	G = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+4))
	if G != H {
		o = H
		f = k
		g = l
		q = G
		h = h + F
		goto b
	}
	c = k
	e = l
a:
	if c == 0 {
		O = n
		goto j
	}
	J = c + 28
	ad = *I(p.Add(a, v(u(l0))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae != 2 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 7
	af = *I(p.Add(a, u(l0)))
	K = J + af<<1
	L = K + 6
	N = K
l:
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+8)) = 3
	*I(p.Add(a, v(u(l0))+4)) = L
	O = N
j:
	m.G0 = d + 16
	return O
d:
	b = E + D
	goto e
f:
	x = s + (t ^ -1)
	goto g
i:
	return 0
k:
	L = c + 30
	N = J
	goto l
}
func Fn66481(m *base.Module, l0 int32) {
	a := m.M
	var C, b, e, q, h, D, c, E, F, G, H, K, L, f, j, r i
	var s, t, g, k, w, x, l, n, y, o, z, d, A, N, O, P i
	var B i
	C = m.G0
	b = C - 128
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	if l0+q != e {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = 0
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = D + q
	c = h + 4
	Fn66484(m, c, e, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn66484(m, c, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
	K = Fn66479(m, G, H, h+164)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = K
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if f < 1 {
		goto c
	}
	j = f
	r = c
d:
	s = j + -1
	t = s << 2
	g = r
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+t)), 20, 4)))
	if k == 0 {
		goto f
	}
	if u(k) < u(l0) {
		g = k
		goto e
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = g
	if 1 < u(j) {
		j = s
		r = g
		goto d
	}
c:
	w = *I(p.Add(a, v(u(l0))+16))
	if w <= f {
		o = w
		goto g
	}
	x = f
	l = b + f<<2
h:
	n = x + 1
	*I(p.Add(a, v(u(c))+16)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = c
	y = *I(p.Add(a, v(u(l0))+16))
	if n < y {
		x = n
		l = l + 4
		goto h
	}
	o = y
g:
	if o == 0 {
		goto a
	}
	z = o
	d = 20
i:
	A = b + d + -20
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = O
	P = *I(p.Add(a, u(A)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+d)), 0, 4))) = l0
	B = z + -1
	if B != 0 {
		z = B
		d = d + 4
		goto i
	}
a:
	m.G0 = b + 128
	return
b:
	return
}
