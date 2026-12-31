package p202

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p201"
	"sync/atomic"
	p "unsafe"
)

func Fn211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, b, d, y, z, A, g, B, C, h, q, r, c, j, D i
	var E, F, G, H, s, J, K, L, N, O, P, Q, R, t, S, T i
	var U, V, W, X, Y, k, Z, l, aa, ab, ac, e, ad, ae, f, af i
	var n, w, ag, ah, ai, aj, ak i
	_ = ad
	o = 0
	x = m.G0
	b = x - 1216
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1212, 4))) = o
	d = Fn202(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 522226, 933, 321567)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 524303, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = g
b:
	af = *I(p.Add(a, v(u(b))+1212))
	if af == 0 {
		goto c
	}
	n = b + 1212
	if n == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if w == 0 {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ah = Fn9066(m, ag)
	a = m.M
	ai = *I(p.Add(a, u(n)))
	Fn9058(m, ai)
	a = m.M
	switch ah + 1 {
	case 0:
		goto c
	case 1:
		goto c
	default:
	}
e:
	aj = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 28
c:
	Fn3453(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.G0 = b + 1216
	return f
h:
	if l0 != 0 {
		goto i
	}
	h = -1
j:
	q = 0
	if q < h {
		goto k
	}
	r = q
l:
	c = o
m:
	if r != c {
		goto n
	}
f:
	j = Fn3744(m, b+1212, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	E = Fn9478(m, l1)
	a = m.M
	F = Fn9478(m, j)
	a = m.M
	if 4294966270 < u(E+F+-1023) {
		goto p
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 522226, 961, 321567)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 20, 270, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	f = 0
	goto b
a:
	return 0
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = C
	goto j
k:
	r = h
	goto l
n:
	l = 0
	if l0 == l {
		e = l
		goto d
	}
	if c < 0 {
		e = l
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aa <= c {
		e = 0
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+c<<2)), 0, 4)))
	e = ac
d:
	ad = Fn3455(m, d, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = c + 1
	goto m
o:
	t = m.G4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if S != 0 {
		goto q
	}
	f = 1
	goto b
p:
	*I(p.Add(a, v(u(b))+20)) = j
	*I(p.Add(a, v(u(b))+16)) = l1
	K = Fn1308(m, b+176, 1024, 175013, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9213(m, b+176, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto r
	}
	P = *I(p.Add(a, v(u(b))+56))
	if P&57344 == 16384 {
		goto f
	}
r:
	if u(K+-1024) < 4294966273 {
		goto g
	}
	Q = Fn210(m, l0, b+176, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto f
	}
	goto g
q:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 522226, 981, 321567)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(b))) = l1
	Fn2574(m, 2, V, 1422045, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 522226, 983, 321567)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, 524290, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = k
	goto b
}
func Fn941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, h, j, y, k, z, A, C, D, E, F, G, H, d, l i
	var n, o, J, f, K, L, e, N, b, O, P, Q, R, S, q, T i
	var r, U, V, s, t, W, X, Y, Z, aa, w, ab, ac, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if c != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if x == 4 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+136)) = 1
e:
	h = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 1))))
	if y&8 != 0 {
		d = c
		goto b
	}
	if c != 0 {
		d = c
		goto b
	}
	k = *I(p.Add(a, u(h)))
	if k < 772 {
		d = c
		goto b
	}
	if k == 65536 {
		d = c
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if z&32 != 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+164))
	if A != 0 {
		goto h
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if C&16 == 0 {
		goto c
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(j))+8))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l0, 146)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
	return 0
f:
	o = 0
	J = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 4)))
	e = l0 + 332
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	b = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, l0, K, L, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		g = o
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = b
	P = Fn3792(m, l1, e, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 531317, 667, 483248)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 80, 786691, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
c:
	l = 20
	n = 16
	goto f
b:
	if d == 0 {
		goto c
	}
	l = 28
	n = 24
	goto f
i:
	H = *I(p.Add(a, v(u(l0))+60))
	d = H
	goto b
a:
	return 0
d:
	return g
j:
	r = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 1))))
	if V&8 != 0 {
		goto g
	}
	s = *I(p.Add(a, u(r)))
	if s < 772 {
		goto g
	}
	if s != 65536 {
		goto k
	}
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	X = Fn371(m, l0, 864209, t+72, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		g = o
		goto d
	}
k:
	if u(b) < 65 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 531317, 686, 483248)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
l:
	ac = *I(p.Add(a, v(u(l0))+60))
	if ac != 0 {
		goto m
	}
	if b == 0 {
		goto n
	}
	base.MemoryCopy(m, l0+752, e, b)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 4))) = b
o:
	g = 1
	goto d
m:
	if b == 0 {
		goto p
	}
	base.MemoryCopy(m, l0+820, e, b)
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4))) = b
	goto o
}
func Fn1003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, D, c, E, F, j, G, k, H, J, d, K, L, N, O, P i
	var Q, e, l, n, R, o, S, q, T, r, f, U, V, W, s, X i
	var Y, Z, t, aa, ab, w, ac, ad, x, ae, af, y, ag, ah, g, z i
	var ai, aj, A, C, ak, al, am, an, b, ao, ap i
	h = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	E = Fn949(m, l0, l1, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = h
		goto b
	}
	j = *I(p.Add(a, v(u(c))+12))
	if j != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	k = 3
	if G&k != k {
		goto c
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 523954, 3616, 315928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 116, 199, d, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = d
b:
	ao = *I(p.Add(a, v(u(c))+12))
	Fn3229(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		m.G0 = c + 16
		return b
	}
a:
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if T != 4 {
		t = q
		goto d
	}
	r = 0
	f = Fn457(m, q, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 523954, 3637, 315928)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 80, 786688, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = r
	goto b
e:
	L = Fn194(m, l0, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < L {
		goto c
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 523954, 3622, 315928)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1968, 4)))
	e = 9374796
g:
	l = e + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if n == 0 {
		goto h
	}
	if n != Q {
		e = l
		goto g
	}
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = 0
	Fn863(m, l0, R, 134, o, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 0
	goto b
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 664, 4)))
	Fn5659(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 664, 4))) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 668, 4)))
	Fn4796(m, ac, 339)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 668, 4))) = 0
	ae = *I(p.Add(a, v(u(x))+660))
	Fn3229(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+1880))
	ag = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 660, 4))) = ag
	ah = *I(p.Add(a, v(u(l0))+1968))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 672, 4))) = ah
	*I(p.Add(a, v(u(c))+12)) = 0
	g = 3
	z = *I(p.Add(a, v(u(l0))+12))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 1))))
	if aj&8 != 0 {
		b = g
		goto b
	}
	A = *I(p.Add(a, u(z)))
	if A < 772 {
		b = g
		goto b
	}
	if A == 65536 {
		b = g
		goto b
	}
	C = 0
	ak = Fn139(m, l0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		b = C
		goto b
	}
	am = Fn359(m, l0, l0+1772, 64, l0+1836)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		b = C
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4))) = 0
	b = 3
	goto b
f:
	Y = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1880)) = f
	t = f
	goto d
}
func Fn1388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, b, J, j, k, ad, ae, l, n, c, K, L, o, q, r, s i
	var t, w, x, y, z, A, af, C, ag, N, ah, ai, O, D, aj, g i
	var ak, al, d, e, P, Q, R, am, E, S, T, an, ao, h, ap, aq i
	var F, ar, U, V, G, W, H, X, Y, Z, aa, ab, f i
	ac = m.G0
	b = ac - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	J = 0
	f = base.B2i32(l1 == J) - base.B2i32(l0 == J)
a:
	m.G0 = b + 16
	return f
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if ad&4 != 0 {
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if ae&4 == 0 {
		goto e
	}
d:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l < n {
		goto f
	}
	c = n
g:
	K = 0
	if K < c {
		goto h
	}
	L = K
i:
	o = 0
	q = L
	r = j
	s = k
j:
	if q != 0 {
		goto k
	}
	t = l - c
	w = k + c<<2
	x = o
l:
	if t != 0 {
		goto m
	}
	y = n - c
	z = j + c<<2
	A = x
n:
	if y == 0 {
		f = A
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if af != 0 {
		goto o
	}
	C = -1
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = C
	ag = *I(p.Add(a, v(u(b))+12))
	N = -1
	*I(p.Add(a, v(u(b))+12)) = C ^ N
	ah = *I(p.Add(a, v(u(b))+12))
	y = y + N
	z = z + 4
	A = ah | ag&A
	goto n
e:
	F = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, v(u(l1))+4))
	U = F - ar
	if U != 0 {
		f = U
		goto a
	}
	V = F<<2 + -4
	G = j + V
	W = F + 1
	H = k + V
q:
	X = W + -1
	if 1 <= X {
		goto r
	}
	f = 0
	goto a
f:
	c = l
	goto g
h:
	L = c
	goto i
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = e ^ d
	Q = 31
	R = (d - e ^ e | P ^ d) >> (uint(Q) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = R
	am = *I(p.Add(a, v(u(b))+12))
	E = -1
	*I(p.Add(a, v(u(b))+12)) = R ^ E
	S = 4
	T = (e ^ (d ^ (e - d) | P)) >> (uint(Q) % 32)
	an = *I(p.Add(a, v(u(b))+12))
	ao = m.G0
	h = ao - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = T
	ap = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = T ^ E
	aq = *I(p.Add(a, v(u(h))+12))
	o = aq&(am|an&o) | ap&1
	q = q + E
	r = r + S
	s = s + S
	goto j
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = -1
	if ai != 0 {
		goto s
	}
	D = O
t:
	aj = m.G0
	g = aj - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = D
	ak = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = D ^ -1
	al = *I(p.Add(a, v(u(g))+12))
	t = t + O
	w = w + 4
	x = al&1 | ak&x
	goto l
o:
	C = 0
	goto p
s:
	D = 0
	goto t
u:
	if u(Y) < u(Z) {
		goto v
	}
	ab = -1
w:
	f = ab
	goto a
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aa = -4
	if Z == Y {
		G = G + aa
		W = X
		H = H + aa
		goto q
	}
	goto u
v:
	ab = 1
	goto w
}
func Fn1693(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, b, t, w, d, x, y, z, e, A, B, C, f i
	var D, E, F, g, G, H, J, h, K, L, N, j, O, P, Q, k i
	var R, S, T, l, U, V, W, n, X, o i
	q = m.G0
	c = q - 16
	m.G0 = c
	r = Fn1694(m, l0, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	o = 0
c:
	m.G0 = c + 16
	return o
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if b&8 == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 526715, 128, 38253)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 5, 120, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	if b&16 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 526715, 130, 38253)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 5, 119, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	if b&32 == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 526715, 132, 38253)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 116, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	if b&64 == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 526715, 134, 38253)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 5, 115, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	if b&4 == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 526715, 136, 38253)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 5, 121, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	if b&1 == 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 526715, 138, 38253)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 5, 117, j, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	if b&2 == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 526715, 140, 38253)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 5, 118, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	if b&128 == 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 526715, 142, 38253)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 5, 126, l, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	if b&256 == 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 526715, 144, 38253)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 5, 103, n, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	o = base.B2i32(b == 0)
	goto c
a:
	return 0
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, g, e, ag, c, ah, ai, aj, ak, al, am, o, an, ao, ap, F i
	var aq, ar, as, G, at, au, av, H, J, h, q, aw, K, ax, ay, r i
	var az, aA, L, aB, aC, aD, N, aE, k, aF, O, aG, P, Q, b, s i
	var d, t, l, w, aH, R, j, x, aI, S, aJ, aK, y, aL, aM, aN i
	var aO, aP, T, aQ, z, U, aR, aS, aT, aU, aV, n, aW, aX, aY, V i
	var aZ, a0, W, X, A, a1, a2, a3, a4, B, Y, f, Z, a5, aa, a6 i
	var C, ab, ac, ad, D, E, a7, a8, ae i
	Fn1421(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = -2
	e = Fn1423(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = Fn1423(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		f = g
		goto b
	}
	ai = Fn1369(m, e, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		f = g
		goto b
	}
	ak = Fn1369(m, c, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = g
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if base.B2i32(am == 0) == 0 {
		goto i
	}
	o = 1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if an != o {
		goto j
	}
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ap == o {
		F = o
		goto k
	}
j:
	F = 0
k:
	f = F
b:
	if l2 == 0 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if Z == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l2))+36)) = Z + -1
m:
	return f
a:
	return 0
i:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 <= aq {
		goto n
	}
	G = 0
o:
	if G != 0 {
		goto p
	}
	at = *I(p.Add(a, v(u(c))+4))
	if 1 <= at {
		goto q
	}
	H = 0
r:
	if H == 0 {
		f = 0
		goto b
	}
p:
	J = -1
s:
	h = J + 1
	q = 0
	if h < q {
		r = q
		goto e
	}
	aw = *I(p.Add(a, v(u(c))+4))
	K = i(u(h) >> 5)
	if aw <= K {
		r = q
		goto e
	}
	ax = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+K<<2)), 0, 4)))
	r = i(u(ay)>>(uint(h)%32)) & 1
e:
	if r == 0 {
		J = h
		goto s
	}
	az = Fn1477(m, c, c, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = g
		goto b
	}
	L = 1
	if h&L == 0 {
		k = L
		goto t
	}
	aB = *I(p.Add(a, v(u(e))+4))
	if aB != 0 {
		goto u
	}
	N = 0
v:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 9419504, 4)))
	k = aE
t:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aF == 0 {
		Q = k
		goto w
	}
	O = 0
	*I(p.Add(a, v(u(c))+12)) = O
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aG != 0 {
		goto x
	}
	P = k
y:
	Q = P
w:
	s = e
	t = c
	w = Q
	b = s
	d = t
	l = w
z:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aH == 0 {
		goto A
	}
	R = -1
B:
	j = R + 1
	x = 0
	if j < x {
		y = x
		goto f
	}
	aI = *I(p.Add(a, v(u(b))+4))
	S = i(u(j) >> 5)
	if aI <= S {
		y = x
		goto f
	}
	aJ = *I(p.Add(a, u(b)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+S<<2)), 0, 4)))
	y = i(u(aK)>>(uint(j)%32)) & 1
f:
	if y == 0 {
		R = j
		goto B
	}
	aL = Fn1477(m, b, b, j)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		f = g
		goto b
	}
	if j&1 == 0 {
		z = l
		goto C
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aN != 0 {
		goto D
	}
	T = 0
E:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 9419504, 4)))
	z = aQ * l
C:
	U = *I(p.Add(a, v(u(b))+4))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aR == 0 {
		goto F
	}
	if U != 0 {
		goto G
	}
	n = -1
c:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aW != 0 {
		goto H
	}
	V = 0
I:
	aZ = Fn1440(m, d, d, b, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		f = g
		goto b
	}
	W = 0
	*I(p.Add(a, v(u(b))+12)) = W
	if n&V&2 != 0 {
		goto J
	}
	X = z
K:
	s = d
	t = b
	w = X
	b = s
	d = t
	l = w
	goto z
n:
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	G = as & 1
	goto o
q:
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	H = av & 1
	goto r
u:
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	N = aD & 7
	goto v
x:
	P = O - k
	goto y
A:
	A = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if a1 != 1 {
		B = A
		goto g
	}
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if a3 != 1 {
		B = A
		goto g
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	B = base.B2i32(a4 == 0)
g:
	if B != 0 {
		goto L
	}
	Y = A
M:
	f = Y
	goto b
D:
	aO = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	T = aP & 7
	goto E
F:
	if U != 0 {
		goto N
	}
	n = 0
	goto c
G:
	aS = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	n = aT ^ -1
	goto c
N:
	aU = *I(p.Add(a, u(b)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	n = aV
	goto c
H:
	aX = *I(p.Add(a, u(d)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	V = aY
	goto I
J:
	X = W - z
	goto K
L:
	Y = l
	goto M
d:
	goto m
l:
	a5 = *I(p.Add(a, v(u(l2))+24))
	aa = a5 + -1
	*I(p.Add(a, v(u(l2))+24)) = aa
	a6 = *I(p.Add(a, v(u(l2))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a6+aa<<2)), 0, 4)))
	ab = *I(p.Add(a, v(u(l2))+32))
	if u(ab) <= u(C) {
		goto h
	}
	ac = *I(p.Add(a, v(u(l2))+12))
	ad = C - ab
	*I(p.Add(a, v(u(l2))+12)) = ac + ad
	D = ad
	E = (ac + -1) & 15
O:
	if D == 0 {
		goto h
	}
	if E != 0 {
		goto P
	}
	a7 = *I(p.Add(a, v(u(l2))+4))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 320, 4)))
	*I(p.Add(a, v(u(l2))+4)) = a8
	ae = 15
Q:
	D = D + 1
	E = ae
	goto O
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
	*I(p.Add(a, v(u(l2))+32)) = C
	goto d
P:
	ae = E + -1
	goto Q
}
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, K, k, L, s, t, N, w, l, O, P, Q, R, S, x i
	var f, T, y, z, A, V, n, B, C, d, o, q, W, X, Y, c i
	var Z, aa, D, ab, ac, ad, ae, af, ag, ah, e, ai, aj, r, ak, al i
	var E, F, am, an, ao, ap, g, h, aq, G, ar, as, H, at, au, av i
	var aw, j i
	_, _ = ae, an
	J = m.G0
	b = J - 16
	m.G0 = b
	if l0 != 0 {
		goto i
	}
	k = 0
j:
	if l0 != 0 {
		goto k
	}
	s = 0
l:
	t = Fn2373(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = Fn3819(m, l1, 390063)
	a = m.M
	if w == 0 {
		goto m
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	O = Fn3856(m, w, b+4, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = l
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn3734(m, Q, 520464, 100)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l2))+16)) = S
m:
	x = 0
	f = Fn3819(m, l1, 436237)
	a = m.M
	if f == 0 {
		j = x
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if T != 5 {
		j = x
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	z = *I(p.Add(a, v(u(f))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if A != 0 {
		goto n
	}
	n = -1
o:
	B = 0
	if B < n {
		goto p
	}
	C = B
q:
	d = 0
r:
	if C == d {
		goto s
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = 0
	if o == q {
		c = q
		goto c
	}
	if d < 0 {
		c = q
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W <= d {
		c = 0
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+d<<2)), 0, 4)))
	c = Y
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if Z != t {
		goto e
	}
	if c != 0 {
		goto t
	}
	D = 0
u:
	if D == 0 {
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ac = Fn2985(m, c, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto v
	}
e:
	d = d + 1
	goto r
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = K
	goto j
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = L
	goto l
a:
	return 0
b:
	m.G0 = b + 16
	return j
n:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	n = V
	goto o
p:
	C = n
	goto q
d:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	j = base.B2i32(aw != 0)
	goto b
f:
	if g != 0 {
		goto w
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4))) = 1
g:
	H = 0
x:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = H
	Fn2977(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = e
	E = *I(p.Add(a, v(u(l2))+8))
	if E != 0 {
		goto z
	}
	F = 135
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i, i, i) i)(m, s, z, y, 751, b+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(b))+8))
	g = ap
	h = e
	goto f
h:
	ak = Fn2996(m, r, z, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = ak
	h = r
	goto f
s:
	af = *I(p.Add(a, u(l2)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ah = *I(p.Add(a, v(u(l2))+4))
	e = Fn2980(m, af, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if aj != t {
		goto y
	}
	r = e
	goto h
v:
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4))), base.Ui32(i(1))))
	if c != 0 {
		r = c
		goto h
	}
	goto d
t:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	D = base.B2i32(aa != 0)
	goto u
z:
	F = E
	goto A
w:
	G = Fn2958(m, h, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if G != 0 {
		H = G
		goto x
	}
	Fn2988(m, h, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2458(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, h, F, G, H, J, K, j, L, l, N, O, n, d, e i
	var P, Q, R, S, T, b, V, o, q, W, X, Y, r, s, Z, aa i
	var ab, t, w, ac, x, ad, f, ae, c, y, z, af, ag, g, ah, ai i
	var aj, A, ak, B, al, am, C i
	_, _, _, _ = S, T, ae, am
	if l0 != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 522091, 343, 487684)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 38, 786690, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if H != 0 {
		goto i
	}
h:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 522091, 347, 487684)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 38, 108, j, j)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return 0
	}
a:
	return 0
i:
	l = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	O = Fn9564(m, N)
	a = m.M
	if base.B2i32(O == l) == 0 {
		C = l
		goto c
	}
	n = 17636784
	d = 1
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if e == 0 {
		goto d
	}
	if d&1 == 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, u(l0)))
	R = Fn9471(m, P, Q)
	a = m.M
	n = e + 100
	d = base.B2i32(R != 0)
	goto j
c:
	return C
d:
	if d&1 != 0 {
		goto k
	}
	y = 73
	z = 103
l:
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 522091, y, 487592)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 38, z, g, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 522091, 353, 487684)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 38, 110, A, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = g
m:
	al = *I(p.Add(a, k[0]))
	am = Fn9562(m, al)
	a = m.M
	C = B
	goto c
k:
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(i(1))))
	T = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17636788, 4)))
	V = *I(p.Add(a, k[1]))
	if V != 0 {
		goto n
	}
	if b == 0 {
		goto o
	}
	o = 89
	q = 1
	W = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(q)))
	if W != q {
		c = o
		goto b
	}
	f = o
e:
	ae = base.AtomicFence(m)
	c = f
b:
	y = c
	z = 110
	goto l
f:
	ad = 0
	*I(p.Add(a, k[2])) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = ad
	B = 1
	goto m
n:
	if b == 0 {
		goto p
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if ab == 0 {
		goto q
	}
p:
	t = 106
	w = 1
	ac = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(w)))
	if ac == w {
		f = t
		goto e
	}
	c = t
	goto b
o:
	X = Fn2439(m, 757)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto r
	}
	r = 97
	s = 1
	Z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(s)))
	if Z == s {
		f = r
		goto e
	}
	c = r
	goto b
r:
	aa = 0
	*I(p.Add(a, k[1])) = l0
	x = aa
	goto f
q:
	*I(p.Add(a, v(u(b))+100)) = l0
	x = b
	goto f
}
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var t, b, e, w, x, y, h, z, A, B, C, D, j, E, F, G i
	var H, n, J, K, L, N, O, P, Q, k, R, S, T, f, U, o i
	var V, W, X, Y, Z, l, aa, q, ab, ac, g, ad, ae, af, ag, ah i
	var ai, aj, ak, r, al, am, an, s, ao, ap, aq, c, d, ar, as i
	_, _, _ = S, W, ab
	t = m.G0
	b = t - 96
	m.G0 = b
	e = Fn1098(m, 9493496, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 532169, 128, 38057)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 114, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = h
	d = 0
b:
	Fn2711(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn3111(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = b + 96
	return d
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = Fn4149(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	E = Fn3088(m, 2, C, j, j, j, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 532169, 135, 38057)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 124, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		c = 0
		d = 0
		goto b
	}
a:
	return 0
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = Fn4148(m, b+16, 80, L, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < N {
		goto f
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 532169, 143, 38057)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 107, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = k
	d = 0
	goto b
f:
	S = Fn2576(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = Fn2718(m, l7, b+16, l8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if f != 0 {
		q = f
		goto c
	}
	o = Fn3095(m, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o != 0 {
		q = o
		goto c
	}
	W = Fn2580(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 532169, 155, 38057)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 107, l, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = l
	d = 0
	goto b
c:
	ab = Fn2578(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = 0
	ad = Fn2723(m, l0, q, g, g, g, l6)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		c = f
		d = g
		goto b
	}
	af = *I(p.Add(a, v(u(e))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ah = Fn2790(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto g
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 532169, 164, 38057)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 6, 122, r, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = f
	d = 0
	goto b
g:
	am = *I(p.Add(a, u(e)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	s = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, l2, an, s, s, l6, l7, l8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = f
	d = ap
	goto b
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, w, x, e, y, c, z, A, C, D, E, d, f, F, G i
	var g, H, J, K, L, N, O, P, h, Q, j, R, S, k, T, U i
	var V, W, X, Y, Z, aa, l, ab, ac, ad, ae, n, af, ag, o, ah i
	var q, ai, aj, r, ak i
	if l3 == 15 {
		goto c
	}
	if l3 != -1 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
	s = Fn9471(m, l4, 452719)
	a = m.M
	if s == 0 {
		goto c
	}
	t = Fn9471(m, l4, 452716)
	a = m.M
	if t == 0 {
		goto c
	}
e:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531420, 1461, 537699)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 147, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return -2
c:
	if l1 == -1 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto i
	}
	d = 0
f:
	if d != 2 {
		goto j
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531420, 1469, 537699)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 147, g, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return -2
	}
a:
	return 0
d:
	if l2 == -1 {
		goto g
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ac&l2 != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531420, 1492, 537699)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 148, n, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return -1
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if j != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 531420, 1481, 537699)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 147, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return -2
i:
	if c&2048 == 0 {
		goto m
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if z != 0 {
		goto b
	}
m:
	if c&49648 == 0 {
		goto n
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if A != 0 {
		goto b
	}
n:
	if c&1536 == 0 {
		goto o
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if C != 0 {
		goto b
	}
o:
	if c&6 == 0 {
		goto p
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if D != 0 {
		goto b
	}
p:
	if c&12288 == 0 {
		goto q
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if E != 0 {
		goto b
	}
q:
	d = 1
	goto f
b:
	d = 2
	goto f
k:
	J = Fn3257(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn2985(m, f, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531420, 1474, 537699)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 148, h, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return -1
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	V = Fn3239(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn3239(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if V == X {
		goto d
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 531420, 1485, 537699)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 148, l, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return -1
g:
	Fn3354(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l4 == 0 {
		goto r
	}
	o = Fn3747(m, l4, 531420, 1500)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = o
	if o == 0 {
		goto h
	}
r:
	if l6 == 0 {
		goto s
	}
	q = Fn3750(m, l5, l6, 531420, 1505)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = q
	if q == 0 {
		goto h
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l6
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	r = 1
	ak = aj | r
	*B(p.Add(a, v(u(l0))+40)) = b(ak)
	return r
h:
	return 0
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, c, l, n, e, f, C, o, q, r, D, E, F, G, H, J i
	var K, L, N, O, P, s, k, t, g, Q, R, w, S, T, U, V i
	var W, X, Y, Z, h, aa, ab, x, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, y, z, j, ao, ap, d i
	A = m.G0
	c = A - 304
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l3 == 0 {
		goto f
	}
	if l3 == l {
		goto g
	}
	n = 0
	if l1 == n {
		d = n
		goto b
	}
	if l2 < 0 {
		d = n
		goto b
	}
g:
	*I(p.Add(a, u(l0))) = l3
	e = l3
h:
	f = 0
	if e != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		d = f
		goto b
	}
	if l1 == 0 {
		goto d
	}
	r = Fn2820(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 144 < u(r) {
		d = f
		goto b
	}
	if l2 <= r {
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = Fn2614(m, E, e, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = f
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn2615(m, H, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = f
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = Fn2617(m, L, c, c+156)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = f
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	k = P
l:
	if k == 144 {
		goto e
	}
	t = 144 - k
	if t == 0 {
		goto e
	}
	base.MemoryFill(m, c+k, i(0), t)
e:
	g = 0
m:
	if g == 144 {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))))
	R = Q ^ 54
	*B(p.Add(a, base.MemoryEA(m, v(u(c+160+g)), 0, 1))) = b(R)
	g = g + 1
	goto m
b:
	m.G0 = c + 304
	return d
f:
	if l != 0 {
		e = l
		goto h
	}
	d = 0
	goto b
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	o = 1
	q = i(u(C)>>(uint(o)%32)) & o
	goto j
c:
	Fn3737(m, c, 144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn3737(m, c+160, 144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = j
	goto b
d:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	am = Fn2621(m, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 0
	z = base.B2i32(am != y)
	if l1 == y {
		d = z
		goto b
	}
	j = z
	goto c
a:
	return 0
k:
	s = 0
	if l2 < s {
		d = s
		goto b
	}
	if l2 == 0 {
		goto o
	}
	base.MemoryCopy(m, c, l1, l2)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = l2
	k = l2
	goto l
n:
	w = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = Fn2614(m, S, e, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = w
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+8))
	W = Fn2820(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn2615(m, V, c+160, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		j = w
		goto c
	}
	h = 0
p:
	if h != 144 {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))))
		ab = aa ^ 92
		*B(p.Add(a, base.MemoryEA(m, v(u(c+160+h)), 0, 1))) = b(ab)
		h = h + 1
		goto p
	}
	x = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ad = Fn2614(m, ac, e, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		j = x
		goto c
	}
	af = *I(p.Add(a, v(u(l0))+12))
	ag = Fn2820(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn2615(m, af, c+160, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		j = x
		goto c
	}
	goto d
	goto d
}
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, D, o, E, F, q j
	var r, G, n, c, h, d, e, s, H, K, L, N, O, f, t, P i
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	var k, w, x, y, g, ag, ah, ai, z, A, C i
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 8))) = l
	*J(p.Add(a, v(u(l0))+48)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = l
	if l2 != 12 {
		goto c
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = D
	r = 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4))) = G
	*I(p.Add(a, v(u(l0))+12)) = 16777216
	g = 2
d:
	q = 0
	*J(p.Add(a, v(u(l0))+64)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = q
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	ah = *I(p.Add(a, v(u(l0))+372))
	m.T0[ah].(func(*base.Module, i, i, i))(m, l0, l0+32, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, v(u(l0))+12)) = g<<(uint(z)%32) | g&A<<(uint(C)%32) | (i(u(g)>>(uint(C)%32))&A | i(u(g)>>(uint(z)%32)))
	return
c:
	o = 0
	*J(p.Add(a, v(u(l0))+64)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = o
	n = l0 + 96
	c = l0 + 64
	h = l1
	d = l2
e:
	if u(d) < 16 {
		goto f
	}
	e = 0
g:
	if e == 16 {
		goto h
	}
	s = c + e
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 1))))
	L = H ^ K
	*B(p.Add(a, u(s))) = b(L)
	e = e + 1
	goto g
f:
	if d == 0 {
		goto b
	}
	f = 0
i:
	if u(d) <= u(f) {
		goto j
	}
	t = c + f
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+f)), 0, 1))))
	R = P ^ Q
	*B(p.Add(a, u(t))) = b(R)
	f = f + 1
	goto i
h:
	N = *I(p.Add(a, v(u(l0))+360))
	m.T0[N].(func(*base.Module, i, i))(m, c, n)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		h = h + 16
		d = d + -16
		goto e
	}
a:
	return
b:
	U = i(*B(p.Add(a, v(u(l0))+75)))
	V = U ^ i(u(l2)>>29)
	*B(p.Add(a, v(u(l0))+75)) = b(V)
	W = i(*B(p.Add(a, v(u(l0))+76)))
	X = W ^ i(u(l2)>>21)
	*B(p.Add(a, v(u(l0))+76)) = b(X)
	Y = i(*B(p.Add(a, v(u(l0))+77)))
	Z = Y ^ i(u(l2)>>13)
	*B(p.Add(a, v(u(l0))+77)) = b(Z)
	aa = i(*B(p.Add(a, v(u(l0))+78)))
	ab = aa ^ i(u(l2)>>5)
	*B(p.Add(a, v(u(l0))+78)) = b(ab)
	ac = i(*B(p.Add(a, v(u(l0))+79)))
	ad = ac ^ l2<<3
	*B(p.Add(a, v(u(l0))+79)) = b(ad)
	ae = *I(p.Add(a, v(u(l0))+360))
	m.T0[ae].(func(*base.Module, i, i))(m, c, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *J(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, u(l0))) = E
	F = *J(p.Add(a, v(u(l0))+72))
	*J(p.Add(a, v(u(l0))+8)) = F
	k = *I(p.Add(a, v(u(l0))+76))
	w = 24
	x = 65280
	y = 8
	g = k<<(uint(w)%32) | k&x<<(uint(y)%32) | (i(u(k)>>(uint(y)%32))&x | i(u(k)>>(uint(w)%32))) + 1
	goto d
j:
	S = *I(p.Add(a, v(u(l0))+360))
	m.T0[S].(func(*base.Module, i, i))(m, c, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, C, f, b, D, s, g, E, F, G, H, k, J, l, K, L i
	var N, O, P, Q, R, n, S, t, T, w, x, c, U, y, h, o i
	var z, V, q, W, A, j, X, Y, Z, aa, ab, ac, ad, ae, d, af i
	var ag, ah, B, ai, aj, ak, al, am, e i
	_, _, _, _, _, _ = N, ab, ac, ag, ai, am
	r = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	b = Fn3499(m, l0, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		e = r
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l3
	if l1 != 0 {
		goto e
	}
	s = 8
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = Fn9558(m, E)
	a = m.M
	if F == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 528139, 158, 348549)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 786703, k, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = k
b:
	m.G0 = f + 16
	return e
a:
	return 0
e:
	s = 4
	goto f
g:
	l = Fn3458(m, g, f+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l2 == 0 {
		d = l
		goto c
	}
	if l != 0 {
		d = l
		goto c
	}
	L = *I(p.Add(a, u(b)))
	N = Fn9562(m, L)
	a = m.M
	O = *I(p.Add(a, u(b)))
	P = Fn9564(m, O)
	a = m.M
	if P == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 528139, 165, 348549)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 15, 786704, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = n
	goto b
i:
	if j == 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if B == 0 {
		goto d
	}
	ai = Fn4787(m, j, B+-1)
	a = m.M
d:
	Fn4428(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = ak + -1
	al = *I(p.Add(a, u(b)))
	am = Fn9562(m, al)
	a = m.M
	e = 0
	goto b
c:
	af = *I(p.Add(a, u(b)))
	ag = Fn9562(m, af)
	a = m.M
	if d == 0 {
		e = r
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = ah
	goto b
h:
	t = Fn3458(m, g, f+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto c
	}
	w = 0
	x = Fn9478(m, l3)
	a = m.M
	c = Fn3730(m, x+12, 528139, 129)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		d = w
		goto c
	}
	if l1 != 0 {
		goto j
	}
	y = 16
k:
	h = b + y
	o = c + 8
	z = x + 1
	if z == 0 {
		goto l
	}
	base.MemoryCopy(m, o, l3, z)
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = V + 1
	*I(p.Add(a, u(h))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = q
	if q != 0 {
		goto m
	}
	Fn3734(m, c, 528139, 136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = w
	goto c
j:
	y = 12
	goto k
m:
	if l1 != 0 {
		goto n
	}
	A = 24
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4)))
	X = Fn4792(m, j, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 < X {
		goto p
	}
	Fn4428(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(b)))
	ab = Fn9562(m, aa)
	a = m.M
	e = 0
	goto b
p:
	ac = Fn3455(m, g, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	if ae != 0 {
		goto i
	}
	d = c
	goto c
n:
	A = 20
	goto o
}
func Fn5428(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, j, y, z, A, B, C, D, e, E, F, f, G, c i
	var k, H, l, K, L, n, N, O, P, g, Q, R, S, o, T, U i
	var V, h, W, q, X, r, s, Y, t, Z, d i
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	j = Fn5629(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 4294967295
	*J(p.Add(a, v(u(l0))+96)) = 0
	z = *I(p.Add(a, v(u(l0))+72))
	A = Fn4149(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn4168(m, A, b+8, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e != 0 {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 523008, 225, 85695)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 11, 144, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
a:
	return 0
j:
	*I(p.Add(a, v(u(l0))+100)) = e
	c = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+96)) = c
	switch c {
	case 0:
		goto k
	case 1, 2, 3:
		goto e
	case 4:
		goto l
	default:
	}
	if c == 64 {
		goto m
	}
	if c != 809 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+104)) = 105
c:
	t = 1
	Z = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+108)) = Z | t
	d = t
	goto b
d:
	Y = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+108)) = Y | 2
	goto c
f:
	s = *I(p.Add(a, v(u(b))+8))
	if u(s+-672) < 3 {
		goto d
	}
	if s != 64 {
		goto c
	}
	goto d
g:
	*I(p.Add(a, v(u(l0))+104)) = r
	goto f
e:
	R = Fn4140(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = Fn3098(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 523008, 279, 85695)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 11, 141, h, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = h
	goto b
l:
	*I(p.Add(a, v(u(l0))+104)) = 39
	goto c
m:
	*I(p.Add(a, v(u(l0))+104)) = 63
	goto d
k:
	k = Fn1057(m, 0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	if l == 0 {
		goto h
	}
	K = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0+96, l0+72, l0+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
h:
	if j == 0 {
		goto o
	}
	n = Fn3221(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n != 0 {
		r = n
		goto g
	}
o:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 523008, 247, 85695)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 11, 142, g, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = g
	goto b
n:
	q = Fn2821(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if !(1 <= q) {
		d = 0
		goto b
	}
	r = q << 2
	goto g
}
func Fn5471(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, s, ac, ad, E, F, ae, G, af, ag, ah, e i
	var H, ai, t, h, aj, J, K, ak, L, d, j, f, w, x, al, am i
	var an, c, ao, ap, k, N, aq, ar, O, P, as, at, g, l, y, au i
	var av, z, A, C, Q, R, S, T, U, D, V, W, aw, ax, n, o i
	var ay, az, q, aA, aB, X, r i
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	aa = Fn5473(m, l0, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	s = 0
	ac = Fn5474(m, l0, s, s, 66)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		r = s
		goto c
	}
i:
	*I(p.Add(a, v(u(l0))+96)) = 95
	E = *I(p.Add(a, v(u(l0))+132))
	if E == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F != 0 {
		goto j
	}
	G = -1
k:
	if G < 1 {
		goto e
	}
	af = *I(p.Add(a, v(u(l0))+132))
	Fn5475(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+140))
	e = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if H != 0 {
		goto l
	}
	t = -1
m:
	h = Fn5634(m, ah, b+92)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h < 1 {
		goto f
	}
	*I(p.Add(a, v(u(b))+12)) = h
	J = 0
	if J < t {
		goto n
	}
	K = J
o:
	ak = *I(p.Add(a, v(u(b))+92))
	L = 0
	d = L
	j = ak
	f = L
p:
	if K != d {
		goto q
	}
	W = 65
r:
	aw = *I(p.Add(a, v(u(b))+92))
	Fn3734(m, aw, 520340, 3348)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = W
	*I(p.Add(a, v(u(l0))+92)) = 0
e:
	q = Fn5476(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < q {
		r = q
		goto c
	}
	aB = *I(p.Add(a, v(u(l0))+96))
	if aB != 0 {
		r = q
		goto c
	}
	X = q
s:
	*I(p.Add(a, v(u(l0))+96)) = 1
	r = X
c:
	m.G0 = b + 96
	return r
a:
	return 0
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ae
	goto k
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	t = ai
	goto m
f:
	*I(p.Add(a, v(u(l0))+92)) = 0
	X = -1
	goto s
n:
	K = t
	goto o
t:
	ay = *I(p.Add(a, v(u(b))+92))
	Fn3734(m, ay, 520340, 3348)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
b:
	d = d + 1
	j = n
	f = o
	goto p
q:
	w = *I(p.Add(a, v(u(e))+4))
	x = 0
	if w == x {
		c = x
		goto d
	}
	if d < 0 {
		c = x
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if al <= d {
		c = 0
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+d<<2)), 0, 4)))
	c = an
d:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ao != 3 {
		n = j
		o = f
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if ap != 1 {
		n = j
		o = f
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if f == k {
		g = j
		l = f
		goto g
	}
	*I(p.Add(a, v(u(b))+12)) = h
	N = *I(p.Add(a, v(u(b))+92))
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ar+k<<2)), 0, 4)))
	if O != 0 {
		goto u
	}
	g = N
	l = k
g:
	y = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if y != au {
		n = g
		o = l
		goto b
	}
	av = *I(p.Add(a, v(u(c))+4))
	z = 0
	if y == z {
		D = z
		goto h
	}
	A = g
	C = av
	Q = y
v:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if R != S {
		goto w
	}
	T = 1
	U = Q + -1
	if U != 0 {
		A = A + T
		C = C + T
		Q = U
		goto v
	}
	D = z
h:
	if D != 0 {
		n = g
		o = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = V
	W = V
	goto r
u:
	P = b + 16
	as = Fn2624(m, N, h, P, b+12, O, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto t
	}
	g = P
	l = k
	goto g
w:
	D = R - S
	goto h
}
func Fn5472(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, w, x, j, y, z, A, C, k, D, l, E, F, G, H, K i
	var n, L, N, O, o, q, P, r, c, d, Q, R, g, S, T, U i
	var V, W, X, s, Y, Z, aa, ab, ac, ad, ae, af, t, ag, ah, ai i
	var aj, ak, al, e, b, am, f i
	h = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	if h != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 520340, 338, 1031006)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, 105, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 96, 100))) = 69
	return -1
f:
	z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 80, 84)))
	if z == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 520340, 348, 1031006)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 11, 786689, k, k)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, base.MemoryEA32(m, u(l0), 96, 100))) = 69
		return -1
	}
a:
	return 0
g:
	l = l0 + 80
	E = Fn5345(m, l, h, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		*I(p.Add(a, base.MemoryEA32(m, u(l0), 96, 100))) = 17
		return -1
	}
	*I(p.Add(a, v(u(l0))+76)) = 1
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn5477(m, l0, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	n = 0
	L = *I(p.Add(a, v(u(l0))+4))
	N = Fn5474(m, l0, L, n, 66)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = n
		goto d
	}
h:
	o = *I(p.Add(a, base.MemoryEA32(m, u(l0), 132, 136)))
	if o == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA32(m, u(o), 4, 8)))
	if q != 0 {
		goto i
	}
	r = -1
j:
	if r < 1 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, v(u(l0))+132))
	Fn5475(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+4))
	g = Fn5478(m, l0, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	if d == 0 {
		goto l
	}
	T = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 20, 21))))
	if T&5 != 0 {
		goto c
	}
l:
	U = *I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28)))
	if -1 < U {
		goto c
	}
k:
	V = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	W = Fn5479(m, 0, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto m
	}
	b = -1
b:
	am = *I(p.Add(a, v(u(l0))+96))
	if am != 0 {
		f = b
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 1
	f = b
d:
	return f
e:
	if 0 < e {
		f = e
		goto d
	}
	b = e
	goto b
c:
	ak = Fn5482(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
	goto e
i:
	P = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	r = P
	goto j
m:
	if g < 1 {
		goto n
	}
	s = 0
	Y = Fn5480(m, l0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		b = s
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 32, 33))))
	if aa&1 != 0 {
		goto o
	}
	ab = Fn5481(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		b = s
		goto b
	}
o:
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+92)) = 0
	ad = *I(p.Add(a, v(u(l0))+28))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, 1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto e
n:
	t = -1
	if !(t < g) {
		*I(p.Add(a, v(u(l0))+100)) = c
		*J(p.Add(a, v(u(l0))+92)) = 73014444032
		b = t
		goto b
	}
	ag = Fn5480(m, l0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = 0
		goto b
	}
	ai = Fn5474(m, l0, c, 0, 65)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto e
}
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, d, k, z, g, l, n, A, C, D, e, E, o, F, G i
	var H, J, K, L, N, O, P, Q, R, S, c, T, U, V, W, X i
	var Y, q, Z, aa, ab, ac, ad, ae, h, af, ag, r, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, s, as, t, at, w, au, av, aw, f i
	var ax, ay i
	var az j
	_, _, _, _, _ = A, G, L, P, ak
	x = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(x)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	g = l1 + z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if l != 0 {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if n == 0 {
		e = k
		goto j
	}
	A = Fn8097(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l1)))
	e = D
j:
	if l2 != 0 {
		f = e
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	o = l1 + E
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	if F&16 == 0 {
		f = e
		goto b
	}
	G = Fn8422(m, d+12, o+28)
	a = m.M
	H = Fn8427(m, d+12, 17640416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	P = Fn8423(m, d+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-12)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+S)), 24, 4)))
	if c == 0 {
		goto c
	}
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if T != U {
		goto l
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 36, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto c
	}
l:
	q = *I(p.Add(a, v(u(c))+12))
	Z = *I(p.Add(a, v(u(c))+16))
	if q != Z {
		goto m
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 36, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = ac
n:
	if base.I32_extend8_s(h) < 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+h&255<<2)), 0, 1))))
	if ag&1 == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(c))+12))
	ah = *I(p.Add(a, v(u(c))+16))
	if r != ah {
		goto o
	}
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
f:
	m.G0 = d + 16
	return l0
b:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ax)), 16, 4)))
	*B(p.Add(a, u(l0))) = b(base.B2i32(ay == 0))
	goto f
i:
	Fn8069(m, g, l|4)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto f
	}
a:
	return 0
k:
	K = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	L = Fn8423(m, d+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
g:
	aw = *I(p.Add(a, u(l1)))
	f = aw
	goto b
h:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	w = l1 + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	Fn8069(m, w, au|6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
c:
	as = *I(p.Add(a, u(l1)))
	t = as
	goto h
p:
	am = *I(p.Add(a, v(u(c))+12))
	an = *I(p.Add(a, v(u(c))+16))
	if am != an {
		goto g
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 36, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	if aq != -1 {
		f = s
		goto b
	}
	t = s
	goto h
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	h = ae
	goto n
e:
	goto p
o:
	*I(p.Add(a, v(u(c))+12)) = r + 1
	goto d
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var R, f, t, T, U, w, x, j, V, W, y, z, X, l, Y, A i
	var g, C, Z, D, n, E, F, o, c, h, G, q, H, r, J, aa i
	var d, ab, K, ac, L, ad, N, O, s, ae, P, Q, af, e i
	if l0 != l5 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if R == 1 {
		goto e
	}
	return -1
a:
	return e
d:
	if l0 != l6 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if y < 0 {
		goto f
	}
	z = y
g:
	if z == 0 {
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if X == 1 {
		goto h
	}
	return -1
e:
	f = 0
	*B(p.Add(a, u(l1))) = b(f)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = t + 1
	T = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(T)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if w < f {
		goto i
	}
	x = w
j:
	if x == 0 {
		e = f
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if 159 < j-l8 {
		e = f
		goto a
	}
	*I(p.Add(a, u(l9))) = j + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = V
	return 0
i:
	x = U
	goto j
c:
	g = l11
	C = 28
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if Z != l0 {
		goto l
	}
	n = g
m:
	if n != 0 {
		goto n
	}
	E = l11 + 112
o:
	F = E - l11
	o = F >> 2
	if o <= 27 {
		goto p
	}
	return -1
f:
	z = W
	goto g
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if !(l-l8 <= 159) {
		return 0
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Y
	*I(p.Add(a, u(l9))) = l + 4
	A = 0
	*I(p.Add(a, u(l10))) = A
	return A
p:
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+i(k[3]))), 0, 1))))
	switch F&-5 + -88 {
	case 0:
		goto q
	default:
	case 8:
		goto r
	}
	if u(c+-97) < 26 {
		goto s
	}
	d = c
t:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if d != ab {
		goto b
	}
	if u(d+-65) < 26 {
		goto u
	}
	K = d
v:
	*B(p.Add(a, u(l2))) = b(K)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if ac != 1 {
		goto b
	}
	L = 0
	*B(p.Add(a, u(l1))) = b(L)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if N < L {
		goto w
	}
	O = N
x:
	if O == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if 159 < s-l8 {
		goto b
	}
	*I(p.Add(a, u(l9))) = s + 4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = ae
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = P + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(c)
	Q = 0
	if 21 < o {
		e = Q
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, u(l10))) = af + 1
	e = Q
	goto a
y:
	n = 0
	goto m
l:
	D = C + -1
	if D != 0 {
		g = g + 4
		C = D
		goto k
	}
	goto y
n:
	E = n
	goto o
q:
	aa = 80
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(aa)
	goto b
r:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if h == l3 {
		goto z
	}
	G = -1
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+G)), 0, 1))))
	if u(q+-97) < 26 {
		goto A
	}
	H = q
B:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if u(r+-97) < 26 {
		goto C
	}
	J = r
D:
	if H != J {
		e = G
		goto a
	}
z:
	*I(p.Add(a, u(l4))) = h + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(c)
	return 0
A:
	H = q & 95
	goto B
C:
	J = r & 95
	goto D
s:
	d = c & 95
	goto t
u:
	K = d | 32
	goto v
w:
	O = ad
	goto x
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, s, f, t, J, K, L, N, O, P, w, x, y, g, j, n i
	var z, Q, R, S, T, U, V, W, o, q, X, r, k, h, A, Y i
	var Z, aa, ab, ac, ad, B, ae, af, ag, ah, e, C, ai, aj, ak, al i
	var am, c, d, D, E, an, ao, ap, aq, ar, as, F, at, l, G, au i
	var av, aw, ax, ay, az, H, aA i
	_ = al
	b = l2
b:
	s = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == s {
		g = s
		j = 1
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if t != J {
		goto i
	}
	K = *I(p.Add(a, u(f)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
j:
	if w == -1 {
		goto k
	}
	x = *I(p.Add(a, u(l1)))
	g = x
	j = base.B2i32(x == 0)
c:
	if b != 0 {
		goto l
	}
	n = 0
	if j == n {
		k = n
		h = g
		goto d
	}
	c = n
	d = g
e:
	D = 1
	if d == 0 {
		l = D
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if E != an {
		goto m
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 36, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = aq
n:
	if F == -1 {
		goto o
	}
	at = *I(p.Add(a, u(l1)))
	l = base.B2i32(at == 0)
f:
	if c != 0 {
		goto p
	}
	if l != 0 {
		goto g
	}
h:
	return
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = P
	goto j
a:
	return
k:
	y = 0
	*I(p.Add(a, u(l1))) = y
	g = y
	j = 1
	goto c
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if A != Y {
		goto q
	}
	Z = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = ab
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, l4, 1, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l1)))
	if ag == 0 {
		c = k
		d = e
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if C != ai {
		goto s
	}
	aj = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = k
	goto b
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if z != Q {
		goto t
	}
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 36, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l1)))
	o = V
	q = T
u:
	X = base.B2i32(q == -1)
	if q == -1 {
		goto v
	}
	r = b
w:
	if j == X {
		c = r
		d = o
		goto e
	}
	k = r
	h = o
	goto d
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	o = g
	q = W
	goto u
v:
	r = 0
	goto w
q:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	B = ad
	goto r
s:
	*I(p.Add(a, v(u(e))+12)) = C + 4
	b = k
	goto b
m:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = as
	goto n
o:
	*I(p.Add(a, u(l1))) = 0
	l = D
	goto f
g:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = aA | 2
	goto h
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if G != au {
		goto x
	}
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 36, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	H = ax
y:
	if l^base.B2i32(H == -1) != 0 {
		goto h
	}
	goto g
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = az
	goto y
}
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, z, b, A, C, c, g, h, N, O, s, P, Q, d, D, k i
	var e, l, R, f, E, n, S, t, T, o, w, q, F, G, x, H i
	var U, V, K, W, X, Y, y i
	var r, Z j
	L = m.G0
	z = 64
	b = L - z
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = A
	C = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = C
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = r
	*I(p.Add(a, v(u(b))+28)) = b + z
	c = b + 32
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	g = C
	h = A
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	s = m.T0[O].(func(*base.Module, i, i) i)(m, g, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))))
	if Q != 13 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if D < h {
		goto g
	}
	k = h
h:
	*I(p.Add(a, u(l0))) = k
	e = *I(p.Add(a, v(u(b))+20))
	l = *I(p.Add(a, v(u(b))+24))
	R = *I(p.Add(a, v(u(b))+28))
	if l == R {
		goto i
	}
	w = l
	q = e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = d
	F = w + 4
	*I(p.Add(a, v(u(b))+24)) = F
	G = 2
	x = (F - q) >> (uint(G) % 32)
	if u(x) < u(G) {
		g = d
		h = k
		goto b
	}
	H = i(u(x+-1) >> 1)
	if u(H) < u(x) {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = 1503053
	*I(p.Add(a, v(u(b))+4)) = 148
	*I(p.Add(a, u(b))) = 340370
	Fn8984(m, 196563, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if y == c {
		goto l
	}
	Fn9058(m, y)
	a = m.M
l:
	m.G0 = b + 64
	return
m:
	*I(p.Add(a, v(u(l0))+4)) = 0
	y = q
	goto c
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q+H<<2)), 0, 4)))
	if d != Y {
		g = d
		h = k
		goto b
	}
	goto m
d:
	Fn9185(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = *I(p.Add(a, v(u(b))+20))
	y = W
	goto c
a:
	V = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if K == c {
		goto o
	}
	Fn9058(m, K)
	a = m.M
o:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
n:
	return
g:
	k = D
	goto h
i:
	f = l - e
	E = f << 1
	if e != c {
		goto p
	}
	n = Fn9055(m, E)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l == c {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, n, e, f)
e:
	*I(p.Add(a, v(u(b))+20)) = n
	o = n
q:
	*I(p.Add(a, v(u(b))+28)) = o + f>>1<<2
	w = o + f
	q = o
	goto j
p:
	t = Fn9061(m, e, E)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = t
	if t == 0 {
		goto d
	}
	o = t
	goto q
}
func Fn12034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, f, w, x, e, y, z, j, A, b, h, k, C, D, E, F i
	var G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var c, l, Z, aa, ab, ac, g, ad, ae, n, af, ag, ah, o, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, q, as, at, r, au, av, aw, s i
	var d i
	t = m.G0
	f = t - 16
	m.G0 = f
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 284, 4)))
	e = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if l2 != 0 {
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 98, 1))))
	if A == 245 {
		d = 0
		goto b
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 119
	*J(p.Add(a, v(u(f))+4)) = 206158430254
	b = j
	h = 0
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f+4+h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 116, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 2 {
		c = b
		goto c
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 672, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != k {
		c = b
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 2 {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 672, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == k {
		c = b
		goto c
	}
h:
	V = *I(p.Add(a, u(b)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 676, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
c:
	l = h + 4
	if l != 12 {
		b = c
		h = l
		goto g
	}
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 376, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 284, 4)))
	n = m.T0[ae].(func(*base.Module, i) i)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 116, 4)))
	o = m.T0[ah].(func(*base.Module, i) i)(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	switch o + -1 {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
	if o == 12 {
		goto d
	}
	d = g
b:
	m.G0 = f + 16
	return d
a:
	return 0
d:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 84, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l2 != am {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 80, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, e, c, base.B2i32(aj&255 == 245))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l1))+24))
	if l3 == 0 {
		goto j
	}
	Fn28159(m, q, l1, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	d = g
	goto b
i:
	if ab == 0 {
		d = g
		goto b
	}
	goto d
e:
	if l3 == 0 {
		d = g
		goto b
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = s
	d = s
	goto b
j:
	Fn28159(m, q, l1, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = Fn9798(m, 212)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if r == 0 {
		d = g
		goto b
	}
	av = Fn13131(m, r, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto b
}
func Fn12080(m *base.Module, l0 int32) int64 {
	a := m.M
	var F, q, G, H, J, K, r, L, N, O, P, Q, s, R, S, T i
	var U, V, W, X, t, w, Y, x, y, z, Z, A, aa, C, ab, c i
	var o, h, ac, ad, k, l, n, D, E, ae i
	var d, e, f, g j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	d = m.T0[H].(func(*base.Module, i) j)(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = m.G1
	r = K + 384
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8964, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if O != 3 {
		goto j
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
b:
	g = 0
c:
	return g
a:
	return 0
j:
	Q = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	e = m.T0[S].(func(*base.Module, i) j)(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(r)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8964, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 72, 4)))
	if W == 3 {
		X = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(X)
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	if Y != 0 {
		goto k
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y != 0 {
		g = 0
		goto c
	}
	f = e + d
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 107, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 107, 1))))
	if Z != 1 {
		goto l
	}
	if -1 < e {
		goto m
	}
	if z&1 == 0 {
		goto n
	}
m:
	if v(e) <= v(d^-1) {
		goto f
	}
g:
	aa = i(*B(p.Add(a, v(u(l0))+107)))
	if aa != 0 {
		goto o
	}
	C = 774777
p:
	Fn13471(m, l0, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	Fn13471(m, l0, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
i:
	E = 984066
	goto h
d:
	if k == 0 {
		g = f
		goto c
	}
	if n == 0 {
		g = f
		goto c
	}
	D = l & 1
	if D != 0 {
		g = f
		goto c
	}
	if D == 0 {
		E = 774777
		goto h
	}
	goto i
f:
	ad = i(*B(p.Add(a, v(u(l0))+107)))
	k = 1
	l = ad
	n = base.I32_wrap_i64(j(v(f) >> 63))
	goto d
k:
	ac = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	goto b
e:
	o = base.I32_wrap_i64(j(v(f) >> 63))
	h = i(*B(p.Add(a, v(u(l0))+107)))
	if -1 < f {
		k = c
		l = h
		n = o
		goto d
	}
	if c != 0 {
		k = c
		l = h
		n = o
		goto d
	}
	if h&1 != 0 {
		goto i
	}
	k = c
	l = h
	n = o
	goto d
n:
	c = base.I32_wrap_i64(j(v(d) >> 63))
	goto e
l:
	if z&1 == 0 {
		goto q
	}
	if d < 0 {
		goto r
	}
	if v(d^-1) < v(e) {
		goto g
	}
	goto f
q:
	if -1 < e|d {
		goto f
	}
	A = 0
	if -1 < e&d {
		c = A
		goto e
	}
	if f <= -1 {
		c = A
		goto e
	}
	goto g
r:
	c = base.I32_wrap_i64(j(v(e) >> 63))
	goto e
o:
	C = 984066
	goto p
}
func Fn12295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, c, L, af, N, ag, ah, O, ai, aj, P, Q, R, ak, al, T i
	var am, y, U, an, e, ao, z, A, ap, aq, ar, V, as, at, au, av i
	var aw, q, n, C, ax, W, D, E, d, g, F, X, ay, az, aA, Y i
	var aB, aC, aD, f, r, s, t, w, x, aE, aF, aG, Z, aH, aa, aI i
	var aJ, ab, aK, G, aL, aM, ac, aN, aO, ad, aP, K, aQ, aR, aS, l i
	var aT, aU, o i
	var aV j
	ae = m.G0
	c = ae - 80
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if L != 0 {
		U = L
		goto f
	}
	af = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1024, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	O = l0 + 164
	ai = Fn12296(m, N, ah, l0+172, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto l
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P == 0 {
		goto g
	}
h:
	o = 0
a:
	m.G0 = c + 80
	return o
f:
	an = i(*B(p.Add(a, v(u(l0))+104)))
	e = Fn12281(m, U, l0+106, l1, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if e == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	A = *I(p.Add(a, v(u(l0))+44))
	if z == A {
		goto i
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ar = Fn9471(m, ap, aq)
	a = m.M
	if ar == 0 {
		goto i
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(V)
	*I(p.Add(a, v(u(c))+72)) = V
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	as = *I(p.Add(a, u(e)))
	at = *I(p.Add(a, v(u(e))+4))
	au = Fn28755(m, c+60, as, at, z, A, c+56)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(c))+56))
	if au|base.B2i32(aw != 0) != 1 {
		goto m
	}
	q = c + 16
	n = *I(p.Add(a, u(e)))
	C = *I(p.Add(a, v(u(e))+4))
	ax = *I(p.Add(a, v(u(e))+8))
	W = 6
	if n == 0 {
		goto j
	}
	if u(W) < u(C) {
		goto n
	}
	D = C
o:
	if D == 0 {
		t = q
		w = n
		x = q
		goto e
	}
	E = c + 47
	d = q
	g = n
	F = q
p:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if X < 32 {
		goto k
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 84, 4)))
	if ay != 1 {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(X)
	f = d + 1
q:
	if 2 < E-f {
		goto r
	}
	r = F
s:
	s = g + 1
	if u(E) <= u(f) {
		t = f
		w = s
		x = r
		goto e
	}
	if u(s) < u(n+D) {
		d = f
		g = s
		F = r
		goto p
	}
	t = f
	w = s
	x = r
e:
	if u(n+C) <= u(w) {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 3026478
j:
	aF = *I(p.Add(a, v(u(l0))+44))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 4)))
	*I(p.Add(a, u(c))) = aG
	*I(p.Add(a, v(u(c))+4)) = c + 16
	Z = 0
	Fn52178(m, 1300, Z, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		l = Z
		goto b
	}
	aI = *I(p.Add(a, v(u(l0))+44))
	aJ = i(*B(p.Add(a, v(u(l0))+40)))
	if aJ != 1 {
		goto u
	}
	ab = 0
	*I(p.Add(a, v(u(l0))+36)) = ab
	*B(p.Add(a, v(u(l0))+40)) = b(ab)
	aK = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aK)
	a = m.M
u:
	G = 0
	*B(p.Add(a, v(u(l0))+40)) = b(G)
	*I(p.Add(a, v(u(l0))+36)) = G
	*I(p.Add(a, v(u(l0))+28)) = G
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aI
	l = l0 + 24
b:
	aT = i(*B(p.Add(a, v(u(c))+76)))
	if aT != 1 {
		o = l
		goto a
	}
	aU = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aU)
	a = m.M
	o = l
	goto a
g:
	ak = *I(p.Add(a, v(u(l0))+44))
	al = i(*B(p.Add(a, v(u(l0))+40)))
	if al != 1 {
		goto v
	}
	T = 0
	*I(p.Add(a, v(u(l0))+36)) = T
	*B(p.Add(a, v(u(l0))+40)) = b(T)
	am = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, am)
	a = m.M
v:
	y = 0
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	*I(p.Add(a, v(u(l0))+36)) = y
	*I(p.Add(a, v(u(l0))+28)) = y
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ak
	o = l0 + 24
	goto a
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if Q != 0 {
		U = Q
		goto f
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	if R != 0 {
		goto h
	}
	goto g
c:
	return 0
i:
	o = e
	goto a
d:
	aQ = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aR != 1 {
		goto w
	}
	aS = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aS)
	a = m.M
w:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
m:
	aL = Fn28758(m, l1, c+60)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	if aL == 0 {
		l = l1
		goto b
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		l = 0
		goto b
	}
	aN = *I(p.Add(a, v(u(l0))+44))
	aO = i(*B(p.Add(a, v(u(l0))+40)))
	if aO != 1 {
		goto x
	}
	ad = 0
	*I(p.Add(a, v(u(l0))+36)) = ad
	*B(p.Add(a, v(u(l0))+40)) = b(ad)
	aP = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aP)
	a = m.M
x:
	K = 0
	*B(p.Add(a, v(u(l0))+40)) = b(K)
	*I(p.Add(a, v(u(l0))+36)) = K
	*I(p.Add(a, v(u(l0))+28)) = K
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aN
	l = l0 + 24
	goto b
n:
	D = W
	goto o
k:
	if E-d < 4 {
		t = d
		w = g
		x = F
		goto e
	}
	az = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(az)
	aA = i(*B(p.Add(a, u(g))))
	Y = 4
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(aA)>>(uint(Y)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aB)
	aC = i(*B(p.Add(a, u(g))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC&15+i(k[4]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(aD)
	f = d + Y
	goto q
r:
	r = f
	goto s
t:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aE)
	goto j
}
func Fn13407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, G, H, K, L, aN, aO, aP, aQ, aR, N, aS, O, z, P i
	var aT, Q, R, aU, aV, aW, S, n, aX, g, aY, T, U, V, W, aZ i
	var a0, X, Y, Z, aa, ab, ac, a1, ad, ae, af, ag, ah, ai, a2, a3 i
	var a4, aj, ak, a5, a6, t, A, al, a7, o, w, a8, am, a9, an, ao i
	var d, h, ap, aq, ar, as, at, au, ba, bb, bc, av, aw, bd, be, x i
	var C, ax, bf, q, y, bg, ay, bh, az, aA, e, l, f i
	var D, aB, bi, aC, aD, bj, aE, aF, aG, aH, bk, E, aI, bl, aJ, r j
	var F, aK, bm, aL, s j
	aM = m.G0
	c = aM - 48
	m.G0 = c
	G = 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if (K|L)&G == 0 {
		goto h
	}
	if H&1 != 0 {
		f = G
		goto c
	}
h:
	if L&1 == 0 {
		goto i
	}
	aN = Fn13068(m, l0, l1, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	f = aN
c:
	m.G0 = c + 48
	return f
i:
	if K&1 != 0 {
		goto j
	}
	aP = Fn13402(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	if aP == 0 {
		goto g
	}
	aR = i(*B(p.Add(a, v(u(l0))+106)))
	if aR&1 != 0 {
		goto g
	}
k:
	aS = i(*B(p.Add(a, v(u(l0))+98)))
	switch aS + -7 {
	case 0, 5:
		goto l
	default:
		f = 1
		goto c
	case 3:
		goto m
	case 4:
		goto n
	}
f:
	return 0
g:
	N = 1
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	f = N
	goto c
j:
	if H&1 == 0 {
		goto k
	}
	goto g
l:
	F = *J(p.Add(a, v(u(l0))+168))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
	aK = 63
	bm = j(v(F) >> (uint(aK) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(bm)
	aL = F >> (uint(aK) % 64)
	s = F ^ aL - aL
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(s) & 16777215
	ap = 31
	*I(p.Add(a, v(u(l1))+8)) = base.I32_wrap_i64(j(v(s)>>41)) & ap
	aq = base.I32_wrap_i64(j(v(s) >> 24))
	ar = 63
	*I(p.Add(a, v(u(l1))+20)) = aq & ar
	as = base.I32_wrap_i64(j(v(s) >> 46))
	at = 13
	au = base.I32_div_u_s(as, at)
	*I(p.Add(a, u(l1))) = au
	*I(p.Add(a, v(u(l1))+12)) = base.I32_wrap_i64(j(v(s)>>36)) & ap
	*I(p.Add(a, v(u(l1))+16)) = i(u(aq)>>6) & ar
	*I(p.Add(a, v(u(l1))+4)) = as - au*at
	ba = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, v(u(l1))+4))
	if ba|bb != 0 {
		av = 1
		goto o
	}
	bc = *I(p.Add(a, v(u(l1))+8))
	av = base.B2i32(bc != 0)
o:
	if av == 0 {
		goto p
	}
	if l2&17 == 1 {
		goto q
	}
	aw = 32
	bd = *I(p.Add(a, v(u(l1))+4))
	if bd == 0 {
		e = aw
		goto a
	}
	be = *I(p.Add(a, v(u(l1))+8))
	if be == 0 {
		e = aw
		goto a
	}
q:
	x = 0
	if l2&64 != 0 {
		l = x
		goto d
	}
	C = *I(p.Add(a, v(u(l1))+4))
	if C == 0 {
		l = x
		goto d
	}
	ax = *I(p.Add(a, v(u(l1))+8))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[5]))), 0, 1))))
	if u(ax) <= u(bf) {
		l = x
		goto d
	}
	q = 2
	if C != q {
		e = q
		goto a
	}
	y = *I(p.Add(a, u(l1)))
	if y&3 != 0 {
		e = q
		goto a
	}
	bg = base.I32_rem_u_s(y, i(100))
	if bg != 0 {
		az = 1
		goto r
	}
	ay = 0
	bh = base.I32_rem_u_s(y, i(400))
	az = base.B2i32(y != ay) & base.B2i32(bh == ay)
r:
	if ax != 29 {
		e = q
		goto a
	}
	if az == 0 {
		e = q
		goto a
	}
	l = x
d:
	f = l
	goto c
m:
	E = *J(p.Add(a, v(u(l0))+168))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
	aI = 63
	bl = j(v(E) >> (uint(aI) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(bl)
	aJ = E >> (uint(aI) % 64)
	r = E ^ aJ - aJ
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(r) & 16777215
	ad = 31
	*I(p.Add(a, v(u(l1))+8)) = base.I32_wrap_i64(j(v(r)>>41)) & ad
	ae = base.I32_wrap_i64(j(v(r) >> 24))
	af = 63
	*I(p.Add(a, v(u(l1))+20)) = ae & af
	ag = base.I32_wrap_i64(j(v(r) >> 46))
	ah = 13
	ai = base.I32_div_u_s(ag, ah)
	*I(p.Add(a, u(l1))) = ai
	*I(p.Add(a, v(u(l1))+12)) = base.I32_wrap_i64(j(v(r)>>36)) & ad
	*I(p.Add(a, v(u(l1))+16)) = i(u(ae)>>6) & af
	*I(p.Add(a, v(u(l1))+4)) = ag - ai*ah
	*I(p.Add(a, v(u(l1))+32)) = 0
	a2 = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+4))
	if a2|a3 != 0 {
		aj = 1
		goto s
	}
	a4 = *I(p.Add(a, v(u(l1))+8))
	aj = base.B2i32(a4 != 0)
s:
	if aj == 0 {
		goto t
	}
	if l2&17 == 1 {
		goto u
	}
	ak = 32
	a5 = *I(p.Add(a, v(u(l1))+4))
	if a5 == 0 {
		d = ak
		goto b
	}
	a6 = *I(p.Add(a, v(u(l1))+8))
	if a6 == 0 {
		d = ak
		goto b
	}
u:
	t = 0
	if l2&64 != 0 {
		h = t
		goto e
	}
	A = *I(p.Add(a, v(u(l1))+4))
	if A == 0 {
		h = t
		goto e
	}
	al = *I(p.Add(a, v(u(l1))+8))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[5]))), 0, 1))))
	if u(al) <= u(a7) {
		h = t
		goto e
	}
	o = 2
	if A != o {
		d = o
		goto b
	}
	w = *I(p.Add(a, u(l1)))
	if w&3 != 0 {
		d = o
		goto b
	}
	a8 = base.I32_rem_u_s(w, i(100))
	if a8 != 0 {
		an = 1
		goto v
	}
	am = 0
	a9 = base.I32_rem_u_s(w, i(400))
	an = base.B2i32(w != am) & base.B2i32(a9 == am)
v:
	if al != 29 {
		d = o
		goto b
	}
	if an == 0 {
		d = o
		goto b
	}
	h = t
e:
	f = h
	goto c
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 2
	O = 0
	*I(p.Add(a, v(u(c))+16)) = O
	*J(p.Add(a, v(u(c))+8)) = 0
	D = *J(p.Add(a, v(u(l0))+168))
	aB = 63
	bi = j(v(D) >> (uint(aB) % 64))
	*B(p.Add(a, v(u(c))+36)) = b(bi)
	aC = D >> (uint(aB) % 64)
	aD = D ^ aC - aC
	*I(p.Add(a, v(u(c))+32)) = base.I32_wrap_i64(aD) & 16777215
	z = base.I32_wrap_i64(j(v(aD) >> 24))
	P = 63
	*I(p.Add(a, v(u(c))+28)) = z & P
	*I(p.Add(a, v(u(c))+24)) = i(u(z)>>6) & P
	*I(p.Add(a, v(u(c))+20)) = i(u(z)>>12) & 1023
	aT = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aT+384)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1764, 4)))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 4528, 8)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	m.T0[aV].(func(*base.Module, i, i, j))(m, R, l1, bj)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto f
	}
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = aE
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = aE
	n = c + 8
	aX = m.G0
	g = aX - 16
	m.G0 = g
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 1))))
	if aY == S {
		goto w
	}
	U = 1
x:
	V = 8
	W = 4
	aZ = Fn65711(m, l1, n, U, g+V, g+W)
	a = m.M
	*B(p.Add(a, v(u(l1))+28)) = b(aZ)
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(l1))+24)) = a0
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	aG = 86400
	aH = base.I64_div_s(aF, aG)
	X = base.I32_wrap_i64(aF - aH*aG)
	Y = 3600
	Z = base.I32_div_s(X, Y)
	*I(p.Add(a, v(u(l1))+12)) = Z
	aa = X - Z*Y
	ab = 60
	ac = base.I32_div_s(base.I32_extend16_s(aa), ab)
	*I(p.Add(a, v(u(l1))+16)) = base.I32_extend16_s(ac)
	*I(p.Add(a, v(u(l1))+20)) = base.I32_extend16_s(aa - ac*ab)
	Fn65706(m, base.I64_extend32_s(aH), l1, l1+W, l1+V)
	a = m.M
y:
	*I(p.Add(a, v(u(l1))+32)) = 1
	m.G0 = g + 16
	f = O
	goto c
z:
	*I(p.Add(a, v(u(l1))+12)) = T
	a1 = *I(p.Add(a, v(u(n))+16))
	*I(p.Add(a, v(u(l1))+16)) = a1
	bk = *J(p.Add(a, v(u(n))+20))
	*J(p.Add(a, v(u(l1))+20)) = bk
	goto y
w:
	T = *I(p.Add(a, v(u(n))+12))
	if u(T) <= 23 {
		goto z
	}
	U = -1
	goto x
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = d
	h = 1
	goto e
t:
	ao = 0
	if l2&32 == ao {
		h = ao
		goto e
	}
	d = 8
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = e
	l = 1
	goto d
p:
	aA = 0
	if l2&32 == aA {
		l = aA
		goto d
	}
	e = 8
	goto a
}
func Fn15123(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, d, O, L, as, P, Q, at, au, av, aw, c, ax, ay, az, l i
	var aA, aB, h, e, N, R, x, T, aC, V, n, W, aD, y, aE, aF i
	var aG, X, z, o, f, q, k, aH, A, aI, Y, aJ, C, aK, Z, aL i
	var r, aM, s, aa, ab, ac, D, ad, ae, aN, E, aO, af, aP, F, aQ i
	var ag, aR, t, aS, w, ah, ai, aj, G, ak, al, am, aT, H, K, g i
	var aU, an, ao, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ap i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs i
	var aq, bt, bu, bv, bw j
	_, _, _, _ = aI, aK, aO, aQ
	ar = m.G0
	d = ar - 64
	m.G0 = d
	O = d + 12
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if L != 0 {
		goto k
	}
	aq = 0
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aq | base.I64_extend_i32_u(L)
	bt = j(*U(p.Add(a, v(u(l0))+4)))
	P = *I(p.Add(a, u(l0)))
	if P != 0 {
		goto m
	}
	Q = 9359917
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = bt<<32 | base.I64_extend_i32_u(Q)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	c = Fn15509(m, d+28, at, au, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	Fn15124(m, d+12, ay, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = l1 + 4
	aA = *I(p.Add(a, v(u(d))+16))
	aB = *I(p.Add(a, v(u(d))+12))
	h = aB
o:
	if h == aA {
		goto p
	}
	e = h + 44
	N = l1 + 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if R == 0 {
		goto d
	}
	x = R
	T = N
q:
	aC = Fn15126(m, x+16, e)
	a = m.M
	V = base.I32_extend8_s(aC)
	if V < 0 {
		goto r
	}
	n = x
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(V)>>29)&4)), 0, 4)))
	if W != 0 {
		x = W
		T = n
		goto q
	}
	if n == N {
		goto d
	}
	aD = Fn15126(m, e, n+16)
	a = m.M
	if -1 < base.I32_extend8_s(aD) {
		y = n
		goto t
	}
d:
	y = N
t:
	if y == l {
		goto e
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 1))))
	if aE == aF {
		goto e
	}
	aG = 1
	*B(p.Add(a, v(u(y))+28)) = b(aG)
f:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	h = a9
	goto o
k:
	as = Fn9478(m, L)
	a = m.M
	aq = base.I64_extend_i32_u(as) << 32
	goto l
m:
	Q = P
	goto n
c:
	return
a:
	bj = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bk {
		goto u
	}
	bl = *I(p.Add(a, v(u(c))+24))
	bm = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
u:
	bn = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bn {
		goto v
	}
	bo = *I(p.Add(a, v(u(c))+12))
	bp = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
v:
	bq = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bq {
		goto w
	}
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto c
p:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ba {
		goto x
	}
	bb = *I(p.Add(a, v(u(c))+24))
	bc = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
x:
	bd = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bd {
		goto y
	}
	be = *I(p.Add(a, v(u(c))+12))
	bf = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, be, bf&2147483647)
	a = m.M
y:
	bg = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bg {
		goto z
	}
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
z:
	m.G0 = d + 64
	return
r:
	n = T
	goto s
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if X == 0 {
		H = l
		K = l
		goto b
	}
	o = l
	q = X
	z = o
	f = q
g:
	k = f + 16
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aI = base.B2i32(A < 0)
	if A < 0 {
		goto A
	}
	Y = e
B:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	aK = base.B2i32(C < 0)
	if C < 0 {
		goto C
	}
	Z = k
D:
	aL = *I(p.Add(a, v(u(k))+4))
	if C < 0 {
		goto E
	}
	r = C
F:
	aM = *I(p.Add(a, v(u(e))+4))
	if A < 0 {
		goto G
	}
	s = A
H:
	if u(r) < u(s) {
		goto I
	}
	aa = s
J:
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		D = ab
		goto h
	}
	if s == r {
		D = 0
		goto h
	}
	if u(s) < u(r) {
		goto K
	}
	ac = 1
L:
	D = ac
h:
	ad = 0
	if -1 < base.I32_extend8_s(base.B2i32(ad < D)-base.B2i32(D < ad)) {
		goto M
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ae != 0 {
		o = f
		q = ae
		z = o
		f = q
		goto g
	}
	H = f
	K = f
b:
	g = Fn9012(m, 32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l1
	an = g + 16
	ao = 0
	*B(p.Add(a, v(u(d))+20)) = b(ao)
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 55, 1))))
	if aV < ao {
		goto N
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bu
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = aW
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = H
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(a5)
	a6 = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if ap == 0 {
		goto P
	}
	*I(p.Add(a, u(l1))) = ap
P:
	a7 = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, a7, g)
	a = m.M
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = a8 + 1
	goto f
Q:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aT != 0 {
		goto f
	}
	H = f
	K = z
	goto b
M:
	aN = *I(p.Add(a, u(k)))
	E = i(*S(p.Add(a, v(u(k))+11)))
	aO = base.B2i32(E < 0)
	if E < 0 {
		goto R
	}
	af = k
S:
	aP = *I(p.Add(a, u(e)))
	F = i(*S(p.Add(a, v(u(e))+11)))
	aQ = base.B2i32(F < 0)
	if F < 0 {
		goto T
	}
	ag = e
U:
	aR = *I(p.Add(a, v(u(e))+4))
	if F < 0 {
		goto V
	}
	t = F
W:
	aS = *I(p.Add(a, v(u(k))+4))
	if E < 0 {
		goto X
	}
	w = E
Y:
	if u(t) < u(w) {
		goto Z
	}
	ah = w
aa:
	ai = Fn9463(m, af, ag, ah)
	a = m.M
	if ai != 0 {
		G = ai
		goto i
	}
	if w == t {
		G = 0
		goto i
	}
	if u(w) < u(t) {
		goto ab
	}
	aj = 1
ac:
	G = aj
i:
	ak = 0
	if -1 < base.I32_extend8_s(base.B2i32(ak < G)-base.B2i32(G < ak)) {
		goto Q
	}
	al = f + 4
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if am != 0 {
		o = al
		q = am
		z = o
		f = q
		goto g
	}
	H = f
	K = al
	goto b
A:
	Y = aH
	goto B
C:
	Z = aJ
	goto D
E:
	r = aL
	goto F
G:
	s = aM
	goto H
I:
	aa = r
	goto J
K:
	ac = -1
	goto L
R:
	af = aN
	goto S
T:
	ag = aP
	goto U
V:
	t = aR
	goto W
X:
	w = aS
	goto Y
Z:
	ah = t
	goto aa
ab:
	aj = -1
	goto ac
N:
	aX = *I(p.Add(a, v(u(h))+44))
	aY = *I(p.Add(a, v(u(h))+48))
	Fn7948(m, an, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		goto O
	}
	a0 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+16)), 4, 1))))
	if a1 != 1 {
		goto j
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
	if -1 < a2 {
		goto j
	}
	a3 = *I(p.Add(a, v(u(g))+16))
	a4 = *I(p.Add(a, v(u(g))+24))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
j:
	Fn9018(m, g, 32)
	a = m.M
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
}
func Fn15247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, c, al, am, C, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, D, E, aP, aQ, F, G, H, K, aR i
	var aS, n, L, h, aT, o, aU, N, q, aV, O, aW, P, aX, Q, r i
	var R, s, t, aY, w, x, aZ, a0, a1, a2, a3, T, a4, e, d, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, U, k, f, V, y, br, W, bs, z, X, bt i
	var Y, bu, Z, l, g, aa, A, bv, ab, bw, B, ac, bx i
	var by, bz, ad, ae, bA, bB j
	af = m.G0
	b = af - 96
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn15509(m, b+44, ah, ai, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	Fn15515(m, b+80, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	C = Fn15069(m, ag, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < aC {
		goto g
	}
	aD = *I(p.Add(a, v(u(b))+80))
	aE = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
g:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aF {
		goto h
	}
	aG = *I(p.Add(a, v(u(c))+24))
	aH = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
h:
	aI = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aI {
		goto i
	}
	aJ = *I(p.Add(a, v(u(c))+12))
	aK = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
i:
	aL = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aL {
		goto j
	}
	aM = *I(p.Add(a, u(c)))
	aN = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ad
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = ae
	*J(p.Add(a, v(u(b))+16)) = ad
	*J(p.Add(a, v(u(b))+24)) = ae
	D = b + 16
	E = b + 8
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	G = F + aO*272
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = G + 4
	if H == K {
		x = aP
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	h = H
l:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	o = F + aT*272
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	N = *I(p.Add(a, v(u(o))+24))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	if q != 0 {
		goto m
	}
	O = 0
n:
	if L != O {
		goto a
	}
	if n != aU {
		goto a
	}
	aW = Fn9481(m, aS, q, L)
	a = m.M
	if aW != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	if N != 0 {
		goto p
	}
	P = 9359917
q:
	aX = Fn9481(m, aR, P, n)
	a = m.M
	if aX != 0 {
		goto a
	}
o:
	x = 1
e:
	if x != 0 {
		Y = 1
		goto r
	}
k:
	*I(p.Add(a, v(u(b))+88)) = 0
	*J(p.Add(a, v(u(b))+80)) = 0
	Fn15062(m, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	a1 = *I(p.Add(a, u(l3)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a3 = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, v(u(b))+84))
	a4 = *I(p.Add(a, v(u(b))+80))
	e = a4
s:
	if e == T {
		goto t
	}
	d = Fn15509(m, b+44, a3, a2, a1, a0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn15110(m, e, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto u
	}
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bi {
		goto v
	}
	bj = *I(p.Add(a, v(u(d))+24))
	bk = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
v:
	bl = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bl {
		goto w
	}
	bm = *I(p.Add(a, v(u(d))+12))
	bn = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
w:
	bo = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bo {
		goto x
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
x:
	if a6 == 0 {
		e = e + 36
		goto s
	}
t:
	*I(p.Add(a, v(u(b))+44)) = b + 80
	U = b + 44
	k = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		goto y
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f == V {
		z = f
		X = k
		goto z
	}
	y = V + -36
A:
	br = Fn15513(m, y)
	a = m.M
	if f != br {
		y = y + -36
		goto A
	}
	W = *I(p.Add(a, u(U)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	z = bs
	X = W
z:
	*I(p.Add(a, v(u(k))+4)) = f
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Fn9018(m, z, bt-z)
	a = m.M
y:
	Y = base.B2i32(e != T)
r:
	m.G0 = b + 96
	return Y
d:
	as = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < at {
		goto B
	}
	au = *I(p.Add(a, v(u(c))+24))
	av = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, au, av&2147483647)
	a = m.M
B:
	aw = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aw {
		goto C
	}
	ax = *I(p.Add(a, v(u(c))+12))
	ay = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
C:
	az = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < az {
		goto D
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
c:
	return 0
f:
	ao = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < ap {
		goto E
	}
	aq = *I(p.Add(a, v(u(b))+80))
	ar = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto d
b:
	bu = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = b + 80
	Z = b + 92
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g == 0 {
		goto F
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if g == aa {
		B = g
		ac = l
		goto G
	}
	A = aa + -36
H:
	bv = Fn15513(m, A)
	a = m.M
	if g != bv {
		A = A + -36
		goto H
	}
	ab = *I(p.Add(a, u(Z)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	B = bw
	ac = ab
G:
	*I(p.Add(a, v(u(l))+4)) = g
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	Fn9018(m, B, bx-B)
	a = m.M
F:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto c
I:
	x = 0
	goto e
m:
	aV = Fn9478(m, q)
	a = m.M
	O = aV
	goto n
a:
	Q = *I(p.Add(a, v(u(h))+4))
	if Q == 0 {
		goto J
	}
	r = Q
K:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if R != 0 {
		r = R
		goto K
	}
	w = r
L:
	if w != K {
		h = w
		goto l
	}
	goto I
p:
	P = N
	goto q
J:
	s = h
M:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != aY {
		s = t
		goto M
	}
	w = t
	goto L
u:
	a8 = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < a9 {
		goto N
	}
	ba = *I(p.Add(a, v(u(d))+24))
	bb = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
N:
	bc = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bc {
		goto O
	}
	bd = *I(p.Add(a, v(u(d))+12))
	be = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bd, be&2147483647)
	a = m.M
O:
	bf = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bf {
		goto P
	}
	bg = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto b
}
func Fn15323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, h, e, ar, F, G, H, as, at, J, K, o, au, av, aw, k i
	var l, ax, ay, L, N, O, az, aA, P, Q, q, aB, R, T, aC, aD i
	var U, V, r, aE, W, X, aF, aG, Y, Z, s, aH, aI, aa, aJ, aK i
	var ab, n, t, f, w, x, y, ac, ad, ae, aL, aM, af, ag, z, c i
	var aN, aO, A, C, g, D, aP, aQ, aR, ah, ai, aj, aS, aT, ak, al i
	var E, am, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, an i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, ao, ap, d i
	var bp j
	_, _, _, _, _ = av, ax, aJ, aP, aU
	aq = m.G0
	h = aq - 48
	m.G0 = h
	e = 1
	ar = base.I32_div_s(l1-l0, i(40))
	switch ar {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	aa = l0 + 80
	aJ = Fn15316(m, l0, l0+40, aa, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	ab = l0 + 120
	if ab == l1 {
		d = e
		goto a
	}
	t = aa
	w = ab
	y = 0
	n = t
	f = w
	x = y
o:
	ac = 24
	ad = f + ac
	ae = n + ac
	aL = Fn15126(m, ad, ae)
	a = m.M
	if 0 <= base.I32_extend8_s(aL) {
		goto p
	}
	z = 255
c:
	if -1 < base.I32_extend8_s(z) {
		ao = x
		goto d
	}
	c = Fn15512(m, h+8, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 1))) = b(aO)
	C = f
	D = n
	A = C
	g = D
q:
	aP = Fn15324(m, A, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto e
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 1))) = b(aR)
	if g != l0 {
		goto r
	}
	am = l0
s:
	aU = Fn15324(m, am, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	a6 = i(*B(p.Add(a, v(u(h))+44)))
	*B(p.Add(a, v(u(g))+36)) = b(a6)
	an = x + 1
	if an != 8 {
		goto t
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < a7 {
		goto u
	}
	a8 = *I(p.Add(a, v(u(c))+24))
	a9 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
u:
	ba = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ba {
		goto v
	}
	bb = *I(p.Add(a, v(u(c))+12))
	bc = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
v:
	bd = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bd {
		goto w
	}
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
w:
	d = base.B2i32(f+40 == l1)
a:
	m.G0 = h + 48
	return d
n:
	Fn15317(m, l0, l0+40, l0+80, l0+120, l1+-40, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	d = e
	goto a
m:
	k = l0 + 40
	l = l0 + 80
	ax = Fn15316(m, l0, k, l, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	L = l1 + -40
	N = l1 + -16
	O = l0 + 104
	az = Fn15126(m, N, O)
	a = m.M
	if 0 <= base.I32_extend8_s(az) {
		goto x
	}
	q = 255
f:
	if -1 < base.I32_extend8_s(q) {
		d = e
		goto a
	}
	Fn15315(m, l, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	R = l0 + 104
	T = l0 + 64
	aC = Fn15126(m, R, T)
	a = m.M
	if 0 <= base.I32_extend8_s(aC) {
		goto y
	}
	r = 255
g:
	if -1 < base.I32_extend8_s(r) {
		d = e
		goto a
	}
	Fn15315(m, k, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	W = l0 + 64
	X = l0 + 24
	aF = Fn15126(m, W, X)
	a = m.M
	if 0 <= base.I32_extend8_s(aF) {
		goto z
	}
	s = 255
h:
	if -1 < base.I32_extend8_s(s) {
		d = e
		goto a
	}
	Fn15315(m, l0, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	d = e
	goto a
l:
	av = Fn15316(m, l0, l0+40, l1+-40, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	d = e
	goto a
k:
	F = l1 + -40
	G = l1 + -16
	H = l0 + 24
	as = Fn15126(m, G, H)
	a = m.M
	if 0 <= base.I32_extend8_s(as) {
		goto A
	}
	o = 255
i:
	if -1 < base.I32_extend8_s(o) {
		d = e
		goto a
	}
	Fn15315(m, l0, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	d = e
	goto a
A:
	at = Fn15126(m, H, G)
	a = m.M
	if !(0 <= base.I32_extend8_s(at)) {
		o = 1
		goto i
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	o = base.B2i32(u(K) < u(J)) - base.B2i32(u(J) < u(K))
	goto i
b:
	return 0
x:
	aA = Fn15126(m, O, N)
	a = m.M
	if !(0 <= base.I32_extend8_s(aA)) {
		q = 1
		goto f
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 1))))
	q = base.B2i32(u(Q) < u(P)) - base.B2i32(u(P) < u(Q))
	goto f
y:
	aD = Fn15126(m, T, R)
	a = m.M
	if !(0 <= base.I32_extend8_s(aD)) {
		r = 1
		goto g
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))))
	r = base.B2i32(u(V) < u(U)) - base.B2i32(u(U) < u(V))
	goto g
z:
	aG = Fn15126(m, X, W)
	a = m.M
	if !(0 <= base.I32_extend8_s(aG)) {
		s = 1
		goto h
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	s = base.B2i32(u(Z) < u(Y)) - base.B2i32(u(Y) < u(Z))
	goto h
B:
	d = 1
	goto a
d:
	ap = f + 40
	if ap != l1 {
		t = f
		w = ap
		y = ao
		n = t
		f = w
		x = y
		goto o
	}
	goto B
p:
	aM = Fn15126(m, ae, ad)
	a = m.M
	if !(0 <= base.I32_extend8_s(aM)) {
		z = 1
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))))
	z = base.B2i32(u(ag) < u(af)) - base.B2i32(u(af) < u(ag))
	goto c
e:
	aW = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aX {
		goto C
	}
	aY = *I(p.Add(a, v(u(c))+24))
	aZ = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
C:
	a0 = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < a0 {
		goto D
	}
	a1 = *I(p.Add(a, v(u(c))+12))
	a2 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
D:
	a3 = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < a3 {
		goto E
	}
	a4 = *I(p.Add(a, u(c)))
	a5 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto b
F:
	am = g
	goto s
r:
	ah = g + -40
	ai = c + 24
	aj = g + -16
	aS = Fn15126(m, ai, aj)
	a = m.M
	if 0 <= base.I32_extend8_s(aS) {
		goto G
	}
	E = 255
j:
	if base.I32_extend8_s(E) < 0 {
		C = g
		D = ah
		A = C
		g = D
		goto q
	}
	goto F
G:
	aT = Fn15126(m, aj, ai)
	a = m.M
	if !(0 <= base.I32_extend8_s(aT)) {
		E = 1
		goto j
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 1))))
	E = base.B2i32(u(al) < u(ak)) - base.B2i32(u(ak) < u(al))
	goto j
t:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bg {
		goto H
	}
	bh = *I(p.Add(a, v(u(c))+24))
	bi = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
H:
	bj = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bj {
		goto I
	}
	bk = *I(p.Add(a, v(u(c))+12))
	bl = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
I:
	bm = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bm {
		goto J
	}
	bn = *I(p.Add(a, u(c)))
	bo = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
J:
	ao = an
	goto d
}
func Fn15786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, s, U, aH, V, W, X, Y, aI, aJ, aK, aL, j, Z, aa i
	var ab, ac, G, ad, ae, H, af, f, g, t, b, ag, aM, ah, ai, aj i
	var ak, aN, aO, aP, aQ, k, J, C, w, al, aR, am, an, ao, ap, aS i
	var aT, aU, aV, l, K, D, L, aq, ar, as, aW, aX, x, y, N, e i
	var h, E, z, c, at, aY, au, av, aw, ax, aZ, a0, a1, a2, n, O i
	var F, A, ay, a3, az, aA, aB, aC, a4, a5, a6, a7, o, P, B, Q i
	var aD, aE, aF, a8, aG, a9, R, S, T, q i
	switch l2 {
	case 0, 1:
		q = l0
		goto a
	case 2:
		goto i
	default:
	}
	ac = 1
	G = i(u(l2) >> (uint(ac) % 32))
	ad = l0
	ae = G + ac
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	af = ae + -1
	if 1 < u(af) {
		ad = H
		ae = af
		goto j
	}
	f = Fn15786(m, l0, H, G)
	a = m.M
	g = Fn15786(m, H, l1, l2-G)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if aM == 0 {
		goto k
	}
	if ag != 0 {
		goto l
	}
	k = 1
b:
	if k == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(g))+4))
	if J == l1 {
		D = J
		goto g
	}
	C = J
n:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	al = *I(p.Add(a, v(u(b))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aR == 0 {
		goto o
	}
	if al != 0 {
		goto p
	}
	l = 1
c:
	if l == 0 {
		D = C
		goto g
	}
	K = *I(p.Add(a, v(u(C))+4))
	if K != l1 {
		C = K
		goto n
	}
	D = K
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = aq
	as = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(g))) = as
	aW = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = g
	*I(p.Add(a, u(f))) = L
	*I(p.Add(a, v(u(L))+4)) = f
	x = g
	y = D
	N = aW
q:
	if N == y {
		q = x
		goto a
	}
	if y == l1 {
		q = x
		goto a
	}
	e = y
	h = N
	E = y
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if aY == 0 {
		goto s
	}
	if at != 0 {
		goto t
	}
	n = 1
d:
	if n == 0 {
		goto u
	}
	O = *I(p.Add(a, v(u(e))+4))
	if O == l1 {
		B = O
		goto h
	}
	F = O
v:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	ay = *I(p.Add(a, v(u(c))+8))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if a3 == 0 {
		goto w
	}
	if ay != 0 {
		goto x
	}
	o = 1
e:
	if o == 0 {
		B = F
		goto h
	}
	P = *I(p.Add(a, v(u(F))+4))
	if P != l1 {
		F = P
		goto v
	}
	B = P
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	aE = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4))) = aD
	aF = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = aF
	a8 = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = e
	*I(p.Add(a, u(h))) = Q
	*I(p.Add(a, v(u(Q))+4)) = h
	if E == e {
		goto y
	}
	aG = E
z:
	R = a8
	S = B
	T = aG
A:
	if R == T {
		q = x
		goto a
	}
	if S != l1 {
		e = S
		h = R
		E = T
		goto r
	}
	q = x
a:
	return q
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aH == 0 {
		goto B
	}
	if U != 0 {
		goto C
	}
	j = 1
f:
	if j == 0 {
		q = l0
		goto a
	}
	Z = *I(p.Add(a, v(u(d))+4))
	aa = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = Z
	ab = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(d))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = d
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(d))+4)) = l0
	return d
B:
	if U == 0 {
		goto D
	}
	j = 0
	goto f
C:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if V != W {
		j = base.B2i32(V < W)
		goto f
	}
	X = *I(p.Add(a, v(u(r))+12))
	Y = *I(p.Add(a, v(u(s))+12))
	if X == Y {
		aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
		j = base.B2i32(u(aJ) < u(aI))
		goto f
	}
	j = base.B2i32(Y < X)
	goto f
D:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	j = base.B2i32(u(aL) < u(aK))
	goto f
m:
	aX = *I(p.Add(a, v(u(f))+4))
	x = f
	y = g
	N = aX
	goto q
k:
	if ag == 0 {
		goto E
	}
	k = 0
	goto b
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if ah != ai {
		k = base.B2i32(ah < ai)
		goto b
	}
	aj = *I(p.Add(a, v(u(t))+12))
	ak = *I(p.Add(a, v(u(b))+12))
	if aj == ak {
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
		k = base.B2i32(u(aO) < u(aN))
		goto b
	}
	k = base.B2i32(ak < aj)
	goto b
E:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	k = base.B2i32(u(aQ) < u(aP))
	goto b
o:
	if al == 0 {
		goto F
	}
	l = 0
	goto c
p:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if am != an {
		l = base.B2i32(am < an)
		goto c
	}
	ao = *I(p.Add(a, v(u(w))+12))
	ap = *I(p.Add(a, v(u(b))+12))
	if ao == ap {
		aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
		aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
		l = base.B2i32(u(aT) < u(aS))
		goto c
	}
	l = base.B2i32(ap < ao)
	goto c
F:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	l = base.B2i32(u(aV) < u(aU))
	goto c
u:
	a9 = *I(p.Add(a, v(u(h))+4))
	R = a9
	S = e
	T = E
	goto A
s:
	if at == 0 {
		goto G
	}
	n = 0
	goto d
t:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		n = base.B2i32(au < av)
		goto d
	}
	aw = *I(p.Add(a, v(u(z))+12))
	ax = *I(p.Add(a, v(u(c))+12))
	if aw == ax {
		aZ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
		a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
		n = base.B2i32(u(a0) < u(aZ))
		goto d
	}
	n = base.B2i32(ax < aw)
	goto d
G:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	n = base.B2i32(u(a2) < u(a1))
	goto d
w:
	if ay == 0 {
		goto H
	}
	o = 0
	goto e
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if az != aA {
		o = base.B2i32(az < aA)
		goto e
	}
	aB = *I(p.Add(a, v(u(A))+12))
	aC = *I(p.Add(a, v(u(c))+12))
	if aB == aC {
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
		o = base.B2i32(u(a5) < u(a4))
		goto e
	}
	o = base.B2i32(aC < aB)
	goto e
H:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	o = base.B2i32(u(a7) < u(a6))
	goto e
y:
	aG = B
	goto z
}
func Fn16675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, T, U, V, W, X, Y, g, Z, q, aa, ab, ac, d, ad i
	var z, ae, A, C, k, af, r, ag, D, ah, ai, E, aj, ak, l, al i
	var s, am, an, ao, c, F, G, ap, K, L, n, aq, t, ar, N, as i
	var at, O, au, av, aw, ax, w, ay, az, x, o, aA, aB, e i
	var P, Q, R, S j
	f = 0
	y = m.G0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	switch V {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = f
	case 4:
		goto g
	}
b:
	return e
c:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 336, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, o, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = o
	goto b
g:
	w = Fn10671(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if w == 0 {
		e = f
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = az
	o = w
	goto c
d:
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return aw
f:
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	if u(al-s) < 152 {
		goto h
	}
	*I(p.Add(a, v(u(l))+4)) = s + 152
	c = s
i:
	if c == 0 {
		e = f
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	G = 0
	ap = *I(p.Add(a, v(u(l0))+80))
	K = i(*B(p.Add(a, v(u(l0))+105)))
	if K != 0 {
		goto j
	}
	L = G
k:
	n = 0
	aq = *I(p.Add(a, v(u(l0))+56))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = R
	*H(p.Add(a, v(u(c))+16)) = h(n)
	*I(p.Add(a, v(u(c))+12)) = L
	*I(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+4)) = G
	*I(p.Add(a, u(c))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = n
	base.MemoryFill(m, c+56, i(0), i(40))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = t
	ar = 1
	*B(p.Add(a, v(u(c))+136)) = b(ar)
	*J(p.Add(a, v(u(c))+128)) = 0
	S = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(c))+120)) = S
	*J(p.Add(a, v(u(c))+112)) = S
	*H(p.Add(a, v(u(c))+108)) = h(t)
	*B(p.Add(a, v(u(c))+107)) = b(n)
	*B(p.Add(a, v(u(c))+106)) = b(n)
	*I(p.Add(a, v(u(c))+100)) = t
	*I(p.Add(a, v(u(c))+96)) = ap
	if K != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+100)) = 1
l:
	N = 0
	*H(p.Add(a, v(u(c))+104)) = h(N)
	*I(p.Add(a, v(u(c))+48)) = N
	*I(p.Add(a, v(u(c))+44)) = 9767320
	as = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 145, 2))) = h(as)
	*B(p.Add(a, v(u(c))+144)) = b(F)
	if F != 1 {
		goto m
	}
	at = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = at | 32
m:
	O = 9779320
	*I(p.Add(a, u(c))) = O
	x = O
	o = c
	goto c
e:
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, v(u(g))+4))
	if u(Z-q) < 152 {
		goto n
	}
	*I(p.Add(a, v(u(g))+4)) = q + 152
	d = q
o:
	if d == 0 {
		e = f
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	z = 0
	ae = *I(p.Add(a, v(u(l0))+80))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if A != 0 {
		goto p
	}
	C = z
q:
	k = 0
	af = *I(p.Add(a, v(u(l0))+56))
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = P
	*H(p.Add(a, v(u(d))+16)) = h(k)
	*I(p.Add(a, v(u(d))+12)) = C
	*I(p.Add(a, v(u(d))+8)) = 1
	*I(p.Add(a, v(u(d))+4)) = z
	*I(p.Add(a, u(d))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4))) = k
	base.MemoryFill(m, d+56, i(0), i(40))
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = r
	ag = 1
	*B(p.Add(a, v(u(d))+136)) = b(ag)
	*J(p.Add(a, v(u(d))+128)) = 0
	Q = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(d))+120)) = Q
	*J(p.Add(a, v(u(d))+112)) = Q
	*H(p.Add(a, v(u(d))+108)) = h(r)
	*B(p.Add(a, v(u(d))+107)) = b(k)
	*B(p.Add(a, v(u(d))+106)) = b(k)
	*I(p.Add(a, v(u(d))+100)) = r
	*I(p.Add(a, v(u(d))+96)) = ae
	if A != 0 {
		goto r
	}
	*I(p.Add(a, v(u(d))+100)) = 1
r:
	D = 0
	*H(p.Add(a, v(u(d))+104)) = h(D)
	*I(p.Add(a, v(u(d))+48)) = D
	*I(p.Add(a, v(u(d))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 145, 1))) = b(ad)
	ah = 0
	*B(p.Add(a, v(u(d))+144)) = b(ah)
	ai = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 146, 2))) = h(ai)
	E = 9780520
	*I(p.Add(a, u(d))) = E
	x = E
	o = d
	goto c
a:
	return 0
n:
	aa = Fn52150(m, g, 152)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = aa
		goto o
	}
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	C = 14770904
	goto q
h:
	am = Fn52150(m, l, 152)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		c = am
		goto i
	}
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = 14770904
	goto k
}
func Fn16718(m *base.Module, l0 int32) float64 {
	a := m.M
	var C, c, E, f, F, G, H, K, L, N, O, h, k, P, Q, R i
	var S, T, l, U, V, W, X, n, Y, Z, aa, g, ab, ac, ad, ae i
	var af, ag, ah, ai i
	var o, q, aj, r d
	var ak, s, al, t, w, x, y, am, z, A, an, e, ao j
	_, _ = R, ag
	C = m.G0
	c = C - 64
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if E != 1 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 369, 1))))
	if F != 0 {
		goto f
	}
	G = i(*B(p.Add(a, v(u(f))+272)))
	if G != 1 {
		goto d
	}
	H = i(*B(p.Add(a, v(u(f))+57)))
	if H != 0 {
		goto d
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 776, 4)))
	m.T0[L].(func(*base.Module, i))(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if O != 4 {
		goto g
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(h)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	k = Fn16717(m, l0, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	Q = i(*B(p.Add(a, v(u(l0))+106)))
	if Q&1 != 0 {
		goto b
	}
	R = Fn52025(m, k, l0+216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	r = aj
h:
	m.G0 = c + 64
	return r
f:
	ai = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	r = d(0)
	goto h
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if g == 0 {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	m.T0[ac].(func(*base.Module, i))(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if ae != 4 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	ag = Fn52025(m, l0+af*56+224, l0+216)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto b
	}
a:
	return d(0)
g:
	T = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 128, 4)))
	o = m.T0[V].(func(*base.Module, i) d)(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+164))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 370, 1))))
	Y = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 106, 1))))
	if aa != 0 {
		goto j
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	if n&1 == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l0))+216)) = base.F64_sub(q, o)
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	s = ak + -1
	*J(p.Add(a, v(u(l0))+344)) = s
	e = s
c:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e == ao))
	goto b
j:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	if n&1 == 0 {
		goto l
	}
	x = -1
	y = w + x
	*J(p.Add(a, v(u(l0))+344)) = y
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*J(p.Add(a, v(u(l0))+352)) = am + x
	e = y
	goto c
k:
	*D(p.Add(a, v(u(l0))+216)) = base.F64_add(o, q)
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	t = al + 1
	*J(p.Add(a, v(u(l0))+344)) = t
	e = t
	goto c
l:
	z = 1
	A = w + z
	*J(p.Add(a, v(u(l0))+344)) = A
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*J(p.Add(a, v(u(l0))+352)) = an + z
	e = A
	goto c
}
func Fn16795(m *base.Module, l0 int32) {
	a := m.M
	var bi, f, bj, g, bk, an, bl, ao, bm, bn, U, bo, bp, bq, br, c i
	var bs, V, bt, t, ap, aq, ar, l, as, A, W, at, C, X, bu, Y i
	var n, bv, bw, Z, aa, w, au, ab, o, e, E, F, q, x, av, r i
	var aw, bx, ax, ay, by, az, aA, aB, bz, bA, aC, aD, G, aE, aF, aG i
	var s, aH, bB, aI, bC, aJ, ac, K, aK, y, ad, ae, L, aL, aM, aN i
	var aO, bD, af, ag, ah, N, aP, ai, aj, ak, O, aQ, aR, aS, aT, aU i
	var al, aV, h, bE, bF, aW, aX, aY, bG, bH, aZ, a0, P, a1, a2, a3 i
	var z, bI, a4, bJ, bK, Q, a5, a6, a7, bL, bM, bN, R, bO, bP, bQ i
	var bR, a8, bS, bT, a9, ba, am, bb, bc, bd, bU, be, bf, bV, bg, bW i
	var bX, T, bY, bZ, b0, b1, b2, b3, b4, b5, bh, b6, b7, b8, b9, ca i
	var cb i
	var cc, cd j
	var ce, cf d
	_, _ = bL, b2
	bi = m.G0
	f = bi - 64
	m.G0 = f
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if bk != 4 {
		goto l
	}
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = an
	*I(p.Add(a, v(u(f))+16)) = 9
	*B(p.Add(a, v(u(f))+20)) = b(an)
	*J(p.Add(a, v(u(f))+8)) = 1
	*I(p.Add(a, v(u(f))+24)) = f + 28
	bl = *I(p.Add(a, v(u(l0))+116))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 152, 4)))
	U = m.T0[bn].(func(*base.Module, i, i) i)(m, ao, f+8)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(l0))+116))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 106, 1))))
	if br != 0 {
		goto e
	}
	c = l0 + 280
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	bt = m.G0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aq = bs - V
	ar = 9
	l = base.I32_div_s(aq, ar)
	as = -9
	A = l*as + aq
	W = 2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(W)%32)+i(k[6]))), 0, 4)))
	C = base.I32_div_s(V, ar)
	X = C*as + V
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(X<<(uint(W)%32)+i(k[6]))), 0, 4)))
	Y = at + (l+C)<<(uint(W)%32) + bu
	n = bt - (Y+15)&-16
	if Y == 0 {
		goto m
	}
	base.MemoryCopy(m, n, g, Y)
m:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	bw = bv ^ 128
	*B(p.Add(a, u(n))) = b(bw)
	Z = 0
	aa = l + base.B2i32(Z < A)
	w = *I(p.Add(a, v(u(c))+8))
	if C+base.B2i32(Z < X)+aa <= w {
		o = A
		e = n
		E = l
		F = C
		q = X
		x = Z
		goto g
	}
	if w < aa {
		goto n
	}
	o = A
	e = n
	E = l
	F = w - aa
	q = 0
	x = 1
g:
	av = -1
	r = ap>>7 ^ av
	aw = 9
	*I(p.Add(a, v(u(c))+4)) = F*aw + q
	*I(p.Add(a, u(c))) = E*aw + o
	bx = i(u((ap^av)&128) >> 7)
	*B(p.Add(a, v(u(c))+12)) = b(bx)
	if o == 0 {
		aJ = e
		goto h
	}
	ax = o << 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(k[6]))), 0, 4)))
	switch ay + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
		s = 0
	}
b:
	aH = s ^ r
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = aH
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(k[7]))), 0, 4)))
	if u(bB) <= u(aH) {
		goto i
	}
	aI = e + ay
	if s == r {
		goto s
	}
	ac = t + 4
	K = aI
t:
	aK = E << 2
	if aK == 0 {
		ah = ac
		N = K
		goto u
	}
	y = ac
	ad = K
v:
	ae = 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aL = 24
	aM = 65280
	aN = L<<(uint(aL)%32) | L&aM<<(uint(ae)%32) | (i(u(L)>>(uint(ae)%32))&aM | i(u(L)>>(uint(aL)%32)))
	aO = aN ^ r
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aO
	if 999999999 < u(aO) {
		Q = ae
		goto c
	}
	if u(t) < u(y) {
		goto w
	}
	if aN == r {
		goto x
	}
w:
	af = y + 4
y:
	ag = ad + 4
	if u(ag) < u(K+aK) {
		y = af
		ad = ag
		goto v
	}
	ah = af
	N = ag
u:
	aP = F << 2
	if aP == 0 {
		aV = ah
		h = N
		goto z
	}
	ai = ah
	aj = N
A:
	ak = 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aQ = 24
	aR = 65280
	aS = O<<(uint(aQ)%32) | O&aR<<(uint(ak)%32) | (i(u(O)>>(uint(ak)%32))&aR | i(u(O)>>(uint(aQ)%32))) ^ r
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = aS
	if 999999999 < u(aS) {
		Q = ak
		goto c
	}
	aT = 4
	aU = ai + aT
	al = aj + aT
	if u(al) < u(N+aP) {
		ai = aU
		aj = al
		goto A
	}
	aV = aU
	h = al
z:
	if q == 0 {
		goto B
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2+i(k[6]))), 0, 4)))
	switch bE + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		z = 0
	}
d:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u((9-q)<<2+i(k[8]))), 0, 4)))
	a4 = (z ^ r) * bI
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = a4
	if 999999999 < u(a4) {
		goto i
	}
B:
	bJ = *I(p.Add(a, u(c)))
	if bJ == 0 {
		goto G
	}
	a7 = x
H:
	bL = Fn28811(m, c, 30, a7)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(g+bN)), 0, 8)))
	R = l0 + 224
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 1))))
	bP = i(*B(p.Add(a, v(u(c))+12)))
	if bO != bP {
		goto I
	}
	bQ = Fn52036(m, U, c, R)
	a = m.M
	a8 = bQ
J:
	bS = Fn28811(m, R, 30, a8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a9 = i(*B(p.Add(a, v(u(l0))+236)))
	if bS&2 != 0 {
		goto K
	}
	if a9&1 != 0 {
		goto j
	}
f:
	b0 = *I(p.Add(a, v(u(l0))+364))
	b1 = *I(p.Add(a, v(u(l0))+368))
	b2 = Fn28814(m, 30, R, g, b0, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, v(u(l0))+372))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+b4)), 0, 8))) = cc + 1
e:
	m.G0 = f + 64
	return
l:
	b5 = *I(p.Add(a, v(u(l0))+116))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 128, 4)))
	ce = m.T0[b7].(func(*base.Module, i) d)(m, bh)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(l0))+116))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 106, 1))))
	if cb != 0 {
		goto e
	}
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(g))+8)) = cd + 1
	cf = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_add(ce, cf)
	goto e
a:
	return
n:
	au = 2
	ab = 0
	o = ab
	e = n + at + (l-w)<<(uint(au)%32)
	E = w
	F = ab
	q = ab
	x = au
	goto g
k:
	a7 = a6
	goto H
c:
	a5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = a5
	*B(p.Add(a, v(u(c))+12)) = b(a5)
	*J(p.Add(a, u(c))) = 1
	a6 = Q
	goto k
i:
	Q = 8
	goto c
h:
	ac = t
	K = aJ
	goto t
r:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aE = 24
	aF = 65280
	aG = 8
	s = G<<(uint(aE)%32) | G&aF<<(uint(aG)%32) | (i(u(G)>>(uint(aG)%32))&aF | i(u(G)>>(uint(aE)%32)))
	goto b
q:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	bA = i(*B(p.Add(a, v(u(e))+1)))
	aC = aB&255<<16 | bz | bA<<8
	if aB < 0 {
		goto L
	}
	aD = aC
M:
	s = aD
	goto b
p:
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	aA = 8
	s = base.I32_extend16_s(az<<(uint(aA)%32) | i(u(az)>>(uint(aA)%32)))
	goto b
o:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = by
	goto b
L:
	aD = aC | -16777216
	goto M
s:
	bC = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = bC - o
	aJ = aI
	goto h
x:
	bD = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = bD + -9
	af = y
	goto y
F:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a1 = 24
	a2 = 65280
	a3 = 8
	z = P<<(uint(a1)%32) | P&a2<<(uint(a3)%32) | (i(u(P)>>(uint(a3)%32))&a2 | i(u(P)>>(uint(a1)%32)))
	goto d
E:
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	bH = i(*B(p.Add(a, v(u(h))+1)))
	aZ = aY&255<<16 | bG | bH<<8
	if aY < 0 {
		goto N
	}
	a0 = aZ
O:
	z = a0
	goto d
D:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	aX = 8
	z = base.I32_extend16_s(aW<<(uint(aX)%32) | i(u(aW)>>(uint(aX)%32)))
	goto d
C:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	z = bF
	goto d
N:
	a0 = aZ | -16777216
	goto O
G:
	bK = *I(p.Add(a, v(u(c))+4))
	if bK != 0 {
		a6 = x
		goto k
	}
	Q = x
	goto c
I:
	bR = Fn52037(m, U, c, R)
	a = m.M
	a8 = bR
	goto J
j:
	bd = *I(p.Add(a, v(u(l0))+240))
	bU = *I(p.Add(a, v(u(l0))+224))
	be = 8
	bf = 9
	bV = base.I32_div_s(bU+be, bf)
	bg = 2
	bW = *I(p.Add(a, v(u(l0))+228))
	bX = base.I32_div_s(bW+be, bf)
	T = bd
P:
	if u(bd+bV<<(uint(bg)%32)+bX<<(uint(bg)%32)) <= u(T) {
		goto Q
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bY == 0 {
		T = T + 4
		goto P
	}
	goto f
K:
	*I(p.Add(a, v(u(l0))+224)) = 65
	ba = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4))) = 99
	am = 4
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(ba+am)), 0, 4))) = 999999999
	bb = am + 4
	if bb != 32 {
		am = bb
		goto R
	}
	bc = 0
	*I(p.Add(a, v(u(l0))+228)) = bc
	if a9&1 == bc {
		goto f
	}
	goto j
Q:
	bZ = 0
	*B(p.Add(a, v(u(l0))+236)) = b(bZ)
	goto f
}
func Fn16848(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, h, C, D, E, F, k, f, l, G, e, H, J, K i
	var L, N, c, O, n, P, Q, R, S, T, U, V, W, o, X, q i
	var Y, r, Z, aa, ab, d, s, ac, ad, ae, af, ag, ah, ai, aj, g i
	var t, ak, al, am, an, ao, ap, aq, w, ar, as, x, at, au, av, aw i
	var ax, ay, az, aA i
	var aB j
	_, _ = ag, aw
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))))
	if y != 0 {
		goto a
	}
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = z + 384
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = Fn25240(m, A, C, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+216))
	if F == 0 {
		goto e
	}
	k = 0
	f = k
	l = k
f:
	G = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(G+f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 188, 4)))
	aB = m.T0[J].(func(*base.Module, i) j)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if aB&-2305843009213693953 == 0 {
		goto c
	}
	L = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 176, 4)))
	c = m.T0[N].(func(*base.Module, i) i)(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if n == 0 {
		goto g
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 56, 4)))
	S = *I(p.Add(a, v(u(c))+24))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 56, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+(n-T))), 0, 1))))
	if P&U == 0 {
		goto c
	}
a:
	return 0
d:
	return 1
b:
	return 0
e:
	q = 0
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	Y = i(*B(p.Add(a, v(u(l0))+211)))
	if Y != 1 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	aa = *I(p.Add(a, u(r)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 356, 4)))
	d = *I(p.Add(a, v(u(l0))+608))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1380, 4)))
	ac = *I(p.Add(a, v(u(d))+904))
	if u(s) <= u(ac) {
		goto i
	}
	ad = Fn28405(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		goto j
	}
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1400, 4)))
	ag = Fn52312(m, d+1104, Z+ab, 0, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
j:
	ai = *I(p.Add(a, v(u(l0))+608))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 1380, 4)))
	if s == aj {
		goto a
	}
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if g == 0 {
		w = q
		goto k
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	al = *I(p.Add(a, u(t)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 356, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 296, 4)))
	ao = Fn52312(m, g, ak+am, 0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto d
	}
	aq = *I(p.Add(a, v(u(l0))+604))
	w = base.B2i32(aq != 0)
k:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 1))))
	if ar != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	as = i(*B(p.Add(a, v(u(l0))+211)))
	if as&1 != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+612))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	au = *I(p.Add(a, u(x)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 356, 4)))
	aw = Fn16837(m, at+av, l0, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8964, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 72, 4)))
	if aA == 3 {
		goto d
	}
	goto a
c:
	o = l + 1
	X = *I(p.Add(a, v(u(l0))+216))
	if u(o) < u(X) {
		f = f + 4
		l = o
		goto f
	}
	goto e
g:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if V != 1 {
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if W&1 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var l, y, c, z, A, d, C, D, E, F, G, H, K, L, f, N i
	var O, n, P, Q, R, S, T, o, U, V, W, X, Y, Z, aa, ab i
	var q, ac, ad, ae, r, af, s, g, h, ag, t, ah, w, e, ai, x i
	var aj i
	var ak, al j
	l = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(l)
	*I(p.Add(a, v(u(c))+40)) = l
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	d = m.T0[A].(func(*base.Module, i, i) i)(m, l2, c+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 72, 4)))
	if E == 3 {
		e = 1
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	if F == 0 {
		goto g
	}
	w = 1
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(w)
	e = 0
b:
	ai = i(*B(p.Add(a, v(u(c))+44)))
	if ai != 1 {
		goto i
	}
	x = 0
	*I(p.Add(a, v(u(c))+40)) = x
	*B(p.Add(a, v(u(c))+44)) = b(x)
	aj = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aj)
	a = m.M
i:
	m.G0 = c + 48
	return e
d:
	w = 0
	goto h
c:
	ag = i(*B(p.Add(a, v(u(c))+24)))
	if ag != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(c))+20)) = t
	*B(p.Add(a, v(u(c))+24)) = b(t)
	ah = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ah)
	a = m.M
j:
	if g == 0 {
		e = h
		goto b
	}
	goto d
e:
	s = 1
	g = Y ^ s
	h = s
	goto c
a:
	ad = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if ae != 1 {
		goto k
	}
	r = 0
	*I(p.Add(a, v(u(c))+40)) = r
	*B(p.Add(a, v(u(c))+44)) = b(r)
	af = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, af)
	a = m.M
k:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	return 0
g:
	if l4 == 0 {
		goto l
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	K = Fn17582(m, l4, G, H, l3, l6, l7)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = 1
		goto b
	}
	goto d
l:
	f = 0
	*B(p.Add(a, v(u(c))+24)) = b(f)
	*I(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	n = m.T0[O].(func(*base.Module, i, i) i)(m, l1, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[9])))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 72, 4)))
	if R == 3 {
		g = f
		h = 1
		goto c
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if S != 1 {
		goto m
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(T)
	o = 0
	g = o
	h = o
	goto c
f:
	aa = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ab != 1 {
		goto n
	}
	q = 0
	*I(p.Add(a, v(u(c))+20)) = q
	*B(p.Add(a, v(u(c))+24)) = b(q)
	ac = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ac)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
n:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Y = Fn17577(m, U, V, W, X, l3, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	goto e
	goto e
}
func Fn17325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, r, s, t, w, x, y, z, A, C, h, D, E, F i
	var k, G, H, J, K, l, L, N, O, P, Q, R, d, S, T, U i
	var V, n, W, X, Y, Z, o, aa, ab, ac, e, ad, ae, f, af, ag i
	var ah i
	var ai, aj j
	q = m.G0
	c = q - 64
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(g)
	*B(p.Add(a, v(u(c))+36)) = b(g)
	*I(p.Add(a, v(u(c))+32)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 160, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, l0, c+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 9780968
	*I(p.Add(a, v(u(c))+24)) = 5071
	*I(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, v(u(c))+12)) = 9781020
	*I(p.Add(a, v(u(c))+8)) = 5072
	h = Fn28923(m, c+32, c+16, c, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(c))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if n == 0 {
		goto h
	}
	W = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto i
	}
h:
	Z = *I(p.Add(a, v(u(c))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if o == 0 {
		e = h
		goto f
	}
	aa = *I(p.Add(a, v(u(c))+16))
	m.T0[o].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	e = h
f:
	ad = i(*B(p.Add(a, v(u(c))+56)))
	if ad != 1 {
		goto c
	}
	ae = i(*B(p.Add(a, v(u(c))+36)))
	if ae&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+32))
	if f == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	m.T0[ag].(func(*base.Module, i))(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
c:
	m.G0 = c + 64
	return e
e:
	e = 1
	goto f
a:
	P = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if Q != 1 {
		goto d
	}
	R = i(*B(p.Add(a, v(u(c))+36)))
	if R&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+32))
	if d == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	m.T0[T].(func(*base.Module, i))(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
b:
	return 0
g:
	E = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if k == 0 {
		goto k
	}
	G = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto l
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if l == 0 {
		goto m
	}
	L = *I(p.Add(a, v(u(c))+16))
	m.T0[l].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
l:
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
n:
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
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, j, O, r, P, s, k, d, c, Q, R, t, l, S, T, U i
	var V, W, C, X, Y, Z, n, aa, o, ab, w, ac, D, x, E, g i
	var e, F, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h, G, y i
	var q, ao, ap, aq, ar, z, as, f, at, au, av, aw, H, J, ax, ay i
	var az, A, K, L i
	_, _ = O, ab
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	O = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	r = j
f:
	if r == 0 {
		L = l1
		goto g
	}
	P = *I(p.Add(a, v(u(l0))+8))
	if j < 0 {
		goto h
	}
	s = l0 + 8
i:
	k = l1
	d = s
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 1))))
	if Q == 1 {
		goto k
	}
	t = 0
	l = k
l:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(S)
	T = i(*B(p.Add(a, v(u(c))+1689)))
	U = T & 223
	*B(p.Add(a, v(u(c))+1689)) = b(U)
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))))
	if V != 1 {
		n = l
		goto m
	}
	W = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 356, 4)))
	if C == 0 {
		goto n
	}
	X = *I(p.Add(a, v(u(c))+236))
	base.MemoryCopy(m, X, l, C)
n:
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 356, 4)))
	n = l + Z
m:
	if t == 1 {
		q = n
		goto o
	}
	aa = *I(p.Add(a, v(u(d))+16))
	o = *I(p.Add(a, v(u(d))+8))
	ab = base.B2i32(o < 0)
	if o < 0 {
		goto p
	}
	w = o
q:
	if w == 0 {
		y = n
		goto r
	}
	ac = *I(p.Add(a, v(u(d))+12))
	if o < 0 {
		goto s
	}
	D = d + 12
t:
	x = D
	E = w << 3
	g = n
u:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if F == 0 {
		goto v
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ad&ae == 0 {
		goto a
	}
	h = g
b:
	G = E + -8
	if G != 0 {
		x = x + 8
		E = G
		g = h
		goto u
	}
	y = h
r:
	if t == 0 {
		f = y
		goto c
	}
	q = y
o:
	ao = 1
	*B(p.Add(a, v(u(c))+1690)) = b(ao)
	ap = i(*B(p.Add(a, v(u(c))+1689)))
	aq = ap | 32
	*B(p.Add(a, v(u(c))+1689)) = b(aq)
	ar = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 356, 4)))
	if z == 0 {
		f = q
		goto c
	}
	if z == 0 {
		f = q
		goto c
	}
	as = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, as, i(255), z)
	f = q
c:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 341, 1))))
	if at != 1 {
		goto d
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1695, 1))))
	if au != 0 {
		goto d
	}
	av = i(*B(p.Add(a, v(u(c))+1688)))
	if av != 1 {
		goto w
	}
	aw = i(*B(p.Add(a, v(u(c))+1690)))
	if aw != 0 {
		goto d
	}
w:
	H = *I(p.Add(a, v(u(c))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 280, 4)))
	if J == 0 {
		goto x
	}
	ax = *I(p.Add(a, v(u(H))+36))
	base.MemoryCopy(m, ax, f, J)
x:
	ay = *I(p.Add(a, v(u(c))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 280, 4)))
	A = f + az
y:
	K = d + 80
	if K != s+r*80 {
		k = A
		d = K
		goto j
	}
	L = A
g:
	return L
e:
	r = N
	goto f
h:
	s = P
	goto i
k:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	t = R
	l = k + 1
	goto l
p:
	w = aa
	goto q
s:
	D = ac
	goto t
a:
	aj = *I(p.Add(a, v(u(e))+4))
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 284, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, e, aj, g, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto z
	}
	h = am
	goto b
v:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if af != 1 {
		goto A
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if ag == 0 {
		goto a
	}
	h = g
	goto b
A:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 1690, 1))))
	if ai != 0 {
		h = g
		goto b
	}
	goto a
z:
	return 0
d:
	A = f
	goto y
}
func Fn20707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, h, q, r, b, F, k, s, c, t, w, d, x, l, G, y i
	var H, K, L, N, e, O, n, z, f, A, B, g, C, o, P, D i
	var Q, R, T, U i
	var V, W j
	E = m.G0
	h = E - 16
	m.G0 = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, h+4, 124171)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = r + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 4, 4)))
	if s == 0 {
		goto b
	}
	c = s
	t = k
d:
	w = Fn28863(m, c, c+16, b)
	a = m.M
	if w != 0 {
		goto e
	}
	d = c
f:
	if w != 0 {
		goto g
	}
	x = 0
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4)))
	if l != 0 {
		c = l
		t = d
		goto d
	}
	if d == k {
		goto b
	}
	G = Fn28863(m, l, b, d+16)
	a = m.M
	if G == 0 {
		y = d
		goto i
	}
b:
	y = k
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	e = Fn9646(m, h+4, 124171)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = q + 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 4, 4)))
	if z == 0 {
		goto c
	}
	f = z
	A = n
k:
	B = Fn28863(m, f, f+16, e)
	a = m.M
	if B != 0 {
		goto l
	}
	g = f
m:
	if B != 0 {
		goto n
	}
	C = 0
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+C)), 0, 4)))
	if o != 0 {
		f = o
		A = g
		goto k
	}
	if g == n {
		goto c
	}
	P = Fn28863(m, o, e, g+16)
	a = m.M
	if P == 0 {
		D = g
		goto p
	}
c:
	D = n
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto q
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
q:
	m.G0 = h + 16
	return base.B2i32(V < W)
a:
	return 0
e:
	d = t
	goto f
g:
	x = 4
	goto h
l:
	g = A
	goto m
n:
	C = 4
	goto o
}
func Fn22628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aa, o, ab, ac, c, E, ad, y, ae, z, F, G, af, ag, ah, ai i
	var aj, J, ak, al, am, d, an, ao, A, q, ap, K, L, aq, ar, as i
	var r, at, au, e, N, av, aw, ax, g, ay, az, C, s, aA, O, P i
	var aB, aC, aD, aE, Q, R, h, t, aF, w, aG, aH, f, T, aI, aJ i
	var aK, j, aL, aM, D, x, aN, U, V, aO, aP, aQ, aR, W, X, l i
	var Y, Z, n i
	aa = m.G0
	o = aa - 16
	m.G0 = o
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = ac
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if E != ab {
		c = E
		goto g
	}
	ad = i(*B(p.Add(a, v(u(c))+3)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+ad*20)), 4, 2))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = 0
	F = i(*S(p.Add(a, u(c))))
	if F < z {
		goto h
	}
	if ae&5 != 0 {
		d = z
		goto e
	}
	if F&1 != 0 {
		d = z
		goto e
	}
h:
	G = *I(p.Add(a, v(u(c))+12))
	af = *I(p.Add(a, v(u(c))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	if ag == 0 {
		goto f
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ah == 0 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aj)
	J = y + -1
	if J == 0 {
		goto d
	}
	ak = *I(p.Add(a, u(l2)))
	base.MemoryFill(m, ak+1, i(0), J)
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = am + y
	d = 1
e:
	an = *I(p.Add(a, u(l3)))
	ao = i(*B(p.Add(a, u(c))))
	A = an | ao
	*I(p.Add(a, u(l3))) = A
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if q == 0 {
		n = d
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ap != 2 {
		n = d
		goto a
	}
	K = i(*B(p.Add(a, v(u(c))+3)))
	if l4 == K {
		n = d
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 3, 1))))
	if K+1 != aq {
		n = d
		goto a
	}
	if A&5 != 0 {
		n = d
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 1))))
	if l5 != ar {
		goto i
	}
	as = m.G0
	r = as - 16
	m.G0 = r
	at = *I(p.Add(a, k[10]))
	au = *I(p.Add(a, v(u(q))+4))
	e = au
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if N != at {
		e = N
		goto j
	}
	av = i(*B(p.Add(a, v(u(e))+3)))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+av*20)), 4, 2))))
	ax = *I(p.Add(a, u(l3)))
	g = Fn22521(m, e, aw, l2, ax)
	a = m.M
	ay = *I(p.Add(a, u(l3)))
	az = i(*B(p.Add(a, u(e))))
	C = ay | az
	*I(p.Add(a, u(l3))) = C
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if s == 0 {
		h = g
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aA != 2 {
		h = g
		goto b
	}
	O = i(*B(p.Add(a, v(u(e))+3)))
	if l4 == O {
		h = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	if O+1 != aB {
		h = g
		goto b
	}
	if C&5 != 0 {
		h = g
		goto b
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 1))))
	if l5 != aC {
		goto k
	}
	aD = Fn22628(m, s, l1, l2, l3, l4, l5)
	a = m.M
	R = aD
l:
	h = R + g
b:
	m.G0 = r + 16
	Z = h
m:
	n = Z + d
a:
	m.G0 = o + 16
	return n
f:
	if y == 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	base.MemoryCopy(m, al, G, y)
	goto d
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = A
	t = o + 12
	aF = m.G0
	w = aF - 16
	m.G0 = w
	aG = *I(p.Add(a, k[10]))
	aH = *I(p.Add(a, v(u(q))+4))
	f = aH
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if T != aG {
		f = T
		goto n
	}
	aI = i(*B(p.Add(a, v(u(f))+3)))
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aI*20)), 4, 2))))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	j = Fn22522(m, f, aJ, l2, aK)
	a = m.M
	aL = *I(p.Add(a, u(t)))
	aM = i(*B(p.Add(a, v(u(f))+1)))
	D = aL | aM
	*I(p.Add(a, u(t))) = D
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if x == 0 {
		l = j
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aN != 2 {
		l = j
		goto c
	}
	U = i(*B(p.Add(a, v(u(f))+3)))
	if l4 == U {
		l = j
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 3, 1))))
	if U+1 != aO {
		l = j
		goto c
	}
	if D&10 != 0 {
		l = j
		goto c
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 1))))
	if l5 == aP {
		goto o
	}
	aQ = Fn22629(m, x, l1, l2, t, l4, l5)
	a = m.M
	X = aQ
p:
	l = X + j
c:
	m.G0 = w + 16
	Y = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, u(l3))) = i(u(Y)>>1)&5 | Y&-11
	Z = l
	goto m
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = C
	aE = Fn22629(m, s, l1, l2, r+12, l4, l5)
	a = m.M
	Q = *I(p.Add(a, v(u(r))+12))
	*I(p.Add(a, u(l3))) = i(u(Q)>>1)&5 | Q&-11
	R = aE
	goto l
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = D
	aR = Fn22628(m, x, l1, l2, w+12, l4, l5)
	a = m.M
	W = *I(p.Add(a, v(u(w))+12))
	*I(p.Add(a, u(t))) = W<<1&10 | W&-6
	X = aR
	goto p
}
func Fn22629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Y, o, Z, aa, c, D, ab, y, ac, E, ad, F, ae, af, ag, ah i
	var ai, G, aj, ak, al, d, am, an, z, q, ao, J, K, ap, aq, ar i
	var r, as, at, e, L, au, av, aw, g, ax, ay, A, s, az, N, O i
	var aA, aB, aC, aD, P, Q, h, t, aE, w, aF, aG, f, R, aH, aI i
	var aJ, j, aK, aL, C, x, aM, S, T, aN, aO, aP, aQ, U, V, l i
	var W, X, n i
	Y = m.G0
	o = Y - 16
	m.G0 = o
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = aa
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if D != Z {
		c = D
		goto g
	}
	ab = i(*B(p.Add(a, v(u(c))+3)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+ab*20)), 4, 2))))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	E = 0
	if ac&10 != 0 {
		d = E
		goto e
	}
	ad = i(*B(p.Add(a, v(u(c))+1)))
	if ad&2 != 0 {
		d = E
		goto e
	}
	F = *I(p.Add(a, v(u(c))+16))
	ae = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	if af == 0 {
		goto f
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ag == 0 {
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(ai)
	G = y + -1
	if G == 0 {
		goto d
	}
	aj = *I(p.Add(a, u(l2)))
	base.MemoryFill(m, aj+1, i(0), G)
d:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = al + y
	d = 1
e:
	am = *I(p.Add(a, u(l3)))
	an = i(*B(p.Add(a, v(u(c))+1)))
	z = am | an
	*I(p.Add(a, u(l3))) = z
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if q == 0 {
		n = d
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ao != 2 {
		n = d
		goto a
	}
	J = i(*B(p.Add(a, v(u(c))+3)))
	if l4 == J {
		n = d
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 3, 1))))
	if J+1 != ap {
		n = d
		goto a
	}
	if z&10 != 0 {
		n = d
		goto a
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 1))))
	if l5 == aq {
		goto h
	}
	ar = m.G0
	r = ar - 16
	m.G0 = r
	as = *I(p.Add(a, k[10]))
	at = *I(p.Add(a, v(u(q))+4))
	e = at
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if L != as {
		e = L
		goto i
	}
	au = i(*B(p.Add(a, v(u(e))+3)))
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+au*20)), 4, 2))))
	aw = *I(p.Add(a, u(l3)))
	g = Fn22522(m, e, av, l2, aw)
	a = m.M
	ax = *I(p.Add(a, u(l3)))
	ay = i(*B(p.Add(a, v(u(e))+1)))
	A = ax | ay
	*I(p.Add(a, u(l3))) = A
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if s == 0 {
		h = g
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if az != 2 {
		h = g
		goto b
	}
	N = i(*B(p.Add(a, v(u(e))+3)))
	if l4 == N {
		h = g
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 3, 1))))
	if N+1 != aA {
		h = g
		goto b
	}
	if A&10 != 0 {
		h = g
		goto b
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 1))))
	if l5 == aB {
		goto j
	}
	aC = Fn22629(m, s, l1, l2, l3, l4, l5)
	a = m.M
	Q = aC
k:
	h = Q + g
b:
	m.G0 = r + 16
	X = h
l:
	n = X + d
a:
	m.G0 = o + 16
	return n
f:
	if y == 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	base.MemoryCopy(m, ak, F, y)
	goto d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = z
	t = o + 12
	aE = m.G0
	w = aE - 16
	m.G0 = w
	aF = *I(p.Add(a, k[10]))
	aG = *I(p.Add(a, v(u(q))+4))
	f = aG
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if R != aF {
		f = R
		goto m
	}
	aH = i(*B(p.Add(a, v(u(f))+3)))
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aH*20)), 4, 2))))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	j = Fn22521(m, f, aI, l2, aJ)
	a = m.M
	aK = *I(p.Add(a, u(t)))
	aL = i(*B(p.Add(a, u(f))))
	C = aK | aL
	*I(p.Add(a, u(t))) = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if x == 0 {
		l = j
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aM != 2 {
		l = j
		goto c
	}
	S = i(*B(p.Add(a, v(u(f))+3)))
	if l4 == S {
		l = j
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 3, 1))))
	if S+1 != aN {
		l = j
		goto c
	}
	if C&5 != 0 {
		l = j
		goto c
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 1))))
	if l5 != aO {
		goto n
	}
	aP = Fn22628(m, x, l1, l2, t, l4, l5)
	a = m.M
	V = aP
o:
	l = V + j
c:
	m.G0 = w + 16
	W = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, u(l3))) = W<<1&10 | W&-6
	X = l
	goto l
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = A
	aD = Fn22628(m, s, l1, l2, r+12, l4, l5)
	a = m.M
	P = *I(p.Add(a, v(u(r))+12))
	*I(p.Add(a, u(l3))) = P<<1&10 | P&-6
	Q = aD
	goto k
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = C
	aQ = Fn22629(m, x, l1, l2, w+12, l4, l5)
	a = m.M
	U = *I(p.Add(a, v(u(w))+12))
	*I(p.Add(a, u(t))) = i(u(U)>>1)&5 | U&-11
	V = aQ
	goto o
}
func Fn22638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, L, N, O, x, P, Q, R, S, T, V, W, X, Y, c, n i
	var y, e, Z, z, f, aa, o, ab, ac, A, g, ad, C, ae, D, d i
	var af, q, E, r, ag, ah, ai, s, aj, ak, F, al, am, an, ao, ap i
	var aq, h i
	var G, k, t, l, H, ar, K j
	w = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if L != 0 {
		h = w
		goto a
	}
	if l1 != 0 {
		goto d
	}
	if l2 == 0 {
		h = w
		goto a
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(N)
	return l2
a:
	return h
d:
	if l2 != 0 {
		goto e
	}
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(O)
b:
	h = l1
	goto a
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x == 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch P {
	case 0:
		h = l2
		goto a
	case 1:
		goto f
	default:
	}
	if x == 1 {
		goto g
	}
	T = *I(p.Add(a, v(u(l0))+24))
	if T != 0 {
		goto h
	}
	K = 0
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = K
	aj = i(*B(p.Add(a, v(u(l1))+4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if F == 14814388 {
		goto j
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = F
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*I(p.Add(a, v(u(l1))+36)) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	*I(p.Add(a, v(u(l1))+40)) = an + ao
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aq = aj | ak | base.B2i32(ap != 14814388)
	*B(p.Add(a, v(u(l1))+4)) = b(aq)
	goto b
f:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	S = Q | R
	*B(p.Add(a, v(u(l1))+4)) = b(S)
	goto b
k:
	*I(p.Add(a, u(l1))) = 0
	goto b
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = 0
	c = 0
	k = G
	n = Y
	t = G
l:
	y = n + c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if e != 0 {
		goto m
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	z = Z + c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if f == 0 {
		l = k
		s = n
		goto c
	}
	*I(p.Add(a, u(z))) = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = aa + -1
	C = f
n:
	ae = 1
	*B(p.Add(a, v(u(l1))+4)) = b(ae)
	D = C
o:
	d = Fn22639(m, l0, e, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	q = *I(p.Add(a, v(u(l1))+12))
	E = q + c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if r == 0 {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, v(u(r))+8)) = ag + -1
q:
	*I(p.Add(a, u(E))) = d
	if d == 0 {
		l = k
		s = q
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = ah + 1
	ai = *I(p.Add(a, u(d)))
	if ai == 0 {
		goto k
	}
	l = j(1)<<(uint(t)%64) | k
	s = q
c:
	H = t + 1
	ar = j(*U(p.Add(a, v(u(l0))+24)))
	if v(H) < v(ar) {
		c = c + 4
		k = l
		n = s
		t = H
		goto l
	}
	K = l
	goto i
g:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	X = V | W
	*B(p.Add(a, v(u(l2))+4)) = b(X)
	return l2
m:
	o = 0
	*I(p.Add(a, u(y))) = o
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = ab + -1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	A = ac + c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if g == o {
		C = o
		goto n
	}
	*I(p.Add(a, u(A))) = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, v(u(g))+8)) = ad + -1
	D = g
	goto o
p:
	return 0
}
func Fn23115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, H, d, s, K, t, L, e, N, l, O, w, P, Q, R, n i
	var S, T, U, c, x, g, h, V, W, X, y, z, Y, A, o, C i
	var q, D, E, Z, F, r, G i
	var f, aa j
	k = 0
	H = m.G0
	d = H - 48
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 1))) = b(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = 0
	*J(p.Add(a, v(u(d))+20)) = 35184372097024
	s = 18399584
	*I(p.Add(a, v(u(d))+16)) = s
	*I(p.Add(a, v(u(d))+12)) = s
	*I(p.Add(a, v(u(d))+8)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 4192
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17901736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = K
	t = Fn52150(m, d+8, 1440)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t == 0 {
		q = k
		goto b
	}
	e = Fn23203(m, t, d+8, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 4))) = l
	O = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 4))) = O
	w = e + 1300
	*I(p.Add(a, v(u(l0))+12)) = w
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1320, 4))) = P
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1328, 1))) = b(Q)
	R = *I(p.Add(a, v(u(e))+1308))
	n = *I(p.Add(a, v(u(e))+1304))
	if u(R-n) < 144 {
		goto c
	}
	*I(p.Add(a, v(u(e))+1304)) = n + 144
	c = n
d:
	if c != 0 {
		goto e
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1340, 4))) = x
	q = x
b:
	D = *I(p.Add(a, v(u(d))+8))
	if D == 0 {
		goto f
	}
	E = 0
	*I(p.Add(a, v(u(d))+8)) = E
	Z = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(d))+20)) = Z
	*I(p.Add(a, v(u(d))+32)) = E
	F = 18399584
	*I(p.Add(a, v(u(d))+16)) = F
	*I(p.Add(a, v(u(d))+12)) = F
	r = D
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if G != 0 {
		r = G
		goto g
	}
f:
	m.G0 = d + 48
	return q
a:
	X = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if y == 0 {
		goto h
	}
	z = 0
	*I(p.Add(a, v(u(d))+8)) = z
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(d))+20)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = z
	A = 18399584
	*I(p.Add(a, v(u(d))+16)) = A
	*I(p.Add(a, v(u(d))+12)) = A
	o = y
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if C != 0 {
		o = C
		goto i
	}
h:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return 0
c:
	S = Fn52150(m, w, 144)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		c = S
		goto d
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = g
	*J(p.Add(a, v(u(c))+100)) = f
	*I(p.Add(a, v(u(c))+92)) = g
	*J(p.Add(a, v(u(c))+84)) = f
	*I(p.Add(a, v(u(c))+76)) = g
	*J(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+60)) = g
	*J(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+44)) = g
	*J(p.Add(a, v(u(c))+36)) = f
	h = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = h
	*I(p.Add(a, v(u(c))+96)) = h
	*I(p.Add(a, v(u(c))+80)) = h
	*I(p.Add(a, v(u(c))+64)) = h
	*I(p.Add(a, v(u(c))+48)) = h
	*I(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, v(u(c))+120)) = g
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+16)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = f
	*I(p.Add(a, v(u(c))+116)) = c + 112
	*I(p.Add(a, v(u(c))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1340, 4))) = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 1108, 4))) = c
	Fn23210(m, e, l0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = e
	goto b
}
func Fn23313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, aI, c, o, aJ, K, L, N, aK, O, P, q, aL, Q, R, aM i
	var aN, aO, S, aP, aQ, r, T, V, aR, aS, aT, W, aU, aV, aW, X i
	var Y, aX, s, aY, t, aZ, g, Z, k, aa, a0, w, ab, x, a1, a2 i
	var ac, ad, ae, af, ag, y, d, ah, a3, a4, ai, a5, a6, a7, a8, aj i
	var ak, a9, ba, al, am, an, ao, bb, bc, bd, ap, be, bf, bg, aq, bh i
	var z, bi, A, ar, l, as, bj, C, at, D, bk, bl, au, av, aw, ax i
	var E, e, ay, az, aA, F, aB, aC, f, aD, aE, aF, G, aG, aH j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	aI = *I(p.Add(a, v(u(l0))+32))
	c = aI
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(n) < u(o) {
		goto d
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(n) < u(aJ+o) {
		goto e
	}
d:
	K = *I(p.Add(a, v(u(c))+12))
	if K != 0 {
		c = K
		goto c
	}
f:
	O = 16
	P = 1
	q = 0
g:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Q = *I(p.Add(a, v(u(l2))+4))
	R = Q + O
	if u(R) <= u(aL) {
		S = Q
		goto h
	}
	aM = Fn28751(m, l2, R, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l2))+4))
	S = aO
h:
	aP = *I(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP+S)), 0, 8))) = 9121975618594403
	aQ = *I(p.Add(a, v(u(l2))+4))
	r = aQ + 7
	*I(p.Add(a, v(u(l2))+4)) = r
	if P != 0 {
		Y = r
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	V = T + 1
	if V == 0 {
		goto j
	}
	aR = *I(p.Add(a, u(l2)))
	aS = *I(p.Add(a, u(q)))
	base.MemoryCopy(m, aR+r, aS, V)
j:
	aT = *I(p.Add(a, v(u(l2))+4))
	W = aT + T
	*I(p.Add(a, v(u(l2))+4)) = W
	aU = *I(p.Add(a, u(l2)))
	aV = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(aU+W)), 0, 1))) = b(aV)
	aW = *I(p.Add(a, v(u(l2))+4))
	X = aW + 1
	*I(p.Add(a, v(u(l2))+4)) = X
	Y = X
i:
	E = j(*I(p.Add(a, v(u(l0))+48)))
	aX = *I(p.Add(a, u(l2)))
	s = aX + Y
	aY = m.G0
	t = aY - 16
	m.G0 = t
	if -1 < E {
		e = E
		g = s
		goto k
	}
	aZ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aZ)
	e = 0 - E
	g = s + 1
k:
	Z = Fn65655(m, t+15, e)
	a = m.M
	k = g + Z
	if Z&1 != 0 {
		goto l
	}
	w = k
	aA = e
m:
	if u(w) <= u(g) {
		goto n
	}
	ab = w
	F = aA
o:
	x = ab + -2
	aB = 100
	aC = base.I64_div_u_s(F, aB)
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(F-aC*aB)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(a1)
	if u(g) < u(x) {
		ab = x
		F = aC
		goto o
	}
n:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(a2)
	m.G0 = t + 16
	ac = *I(p.Add(a, u(l2)))
	ad = k - ac
	*I(p.Add(a, v(u(l2))+4)) = ad
	ae = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if af == 0 {
		goto a
	}
	ag = ae
	y = ad
	d = af
	ah = ac
p:
	a3 = *I(p.Add(a, v(u(l2))+12))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ai = a4 + y + 10
	if u(ai) <= u(a3) {
		aj = y
		ak = ah
		goto q
	}
	a5 = Fn28751(m, l2, ai, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, u(l2)))
	a8 = *I(p.Add(a, v(u(l2))+4))
	aj = a8
	ak = a7
q:
	a9 = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+aj)), 0, 1))) = b(a9)
	ba = *I(p.Add(a, v(u(l2))+4))
	al = 1
	am = ba + al
	*I(p.Add(a, v(u(l2))+4)) = am
	an = *I(p.Add(a, v(u(d))+4))
	ao = an + al
	if ao == 0 {
		goto r
	}
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, bb+am, bc, ao)
r:
	bd = *I(p.Add(a, v(u(l2))+4))
	ap = bd + an
	*I(p.Add(a, v(u(l2))+4)) = ap
	be = *I(p.Add(a, u(l2)))
	bf = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(be+ap)), 0, 1))) = b(bf)
	bg = *I(p.Add(a, v(u(l2))+4))
	aq = bg + 1
	*I(p.Add(a, v(u(l2))+4)) = aq
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))))
	bh = *I(p.Add(a, u(l2)))
	z = bh + aq
	bi = m.G0
	A = bi - 16
	m.G0 = A
	if !(-1 < f) {
	}
	ar = Fn65655(m, A+15, f)
	a = m.M
	l = z + ar
	if ar&1 != 0 {
		goto s
	}
	C = l
	aF = f
t:
	if u(C) <= u(z) {
		goto u
	}
	at = C
	G = aF
v:
	D = at + -2
	aG = 100
	aH = base.I64_div_u_s(G, aG)
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(G-aH*aG)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(bk)
	if u(z) < u(D) {
		at = D
		G = aH
		goto v
	}
u:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(bl)
	m.G0 = A + 16
	au = *I(p.Add(a, u(l2)))
	av = l - au
	*I(p.Add(a, v(u(l2))+4)) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	if ax != 0 {
		ag = aw
		y = av
		d = ax
		ah = au
		goto p
	}
a:
	return
e:
	L = *I(p.Add(a, v(u(c))+84))
	if L == 0 {
		goto f
	}
	N = L + (n-o)<<3
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = aK + 16
	P = 0
	q = N
	goto g
b:
	return
l:
	aa = k + -1
	ay = 10
	az = base.I64_div_u_s(e, ay)
	a0 = base.I32_wrap_i64(e-az*ay) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(a0)
	w = aa
	aA = az
	goto m
s:
	as = l + -1
	aD = 10
	aE = base.I64_div_u_s(f, aD)
	bj = base.I32_wrap_i64(f-aE*aD) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(bj)
	C = as
	aF = aE
	goto t
}
func Fn23570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, c, T, U, V, W, X, Y, A, C, Z, D, aa, ab, ac, E i
	var t, k, ad, l, ae, af, n, e, F, f, ag, ah, w, ai, G, aj i
	var d, o, H, K, L, ak, al, am, N, an, x, ao, O, ap, aq, q i
	var ar, as, at, au, av, P, aw, ax, y, z, ay, r, az, aA, s, h i
	var Q, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, R i
	var aK j
	_, _, _ = ar, aG, aI
	S = m.G0
	c = S - 32
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	U = Fn16390(m, T, 20000, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if U != 0 {
		R = 1
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	*J(p.Add(a, v(u(c))+16)) = 27
	*I(p.Add(a, u(c))) = 10277712
	X = Fn23741(m, l1, 40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 1
	if X != 0 {
		g = A
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Z = *I(p.Add(a, v(u(l2))+4))
	D = Z + 4
	if u(D) <= u(C) {
		E = D
		goto l
	}
	aa = Fn28751(m, l2, C+511, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		g = A
		goto b
	}
	ac = *I(p.Add(a, v(u(l2))+4))
	E = ac + 4
l:
	*I(p.Add(a, v(u(l2))+4)) = E
	t = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	if u(k) <= u(t) {
		e = t
		goto f
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	l = t
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+1+ae)), 0, 1))))
	if af&8 == 0 {
		e = l
		goto f
	}
	n = l + 1
	*I(p.Add(a, u(l1))) = n
	if n != k {
		l = n
		goto m
	}
	e = n
f:
	if u(k) <= u(e) {
		d = 1
		goto c
	}
	F = 2
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f == 95 {
		d = F
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+f)), 1, 1))))
	if ah&3 != 0 {
		d = F
		goto c
	}
	w = 3
	if u((f+-48)&255) < 10 {
		d = w
		goto c
	}
	switch f + -43 {
	case 0, 2:
		d = w
		goto c
	default:
	}
	if u(k-e) < 2 {
		goto g
	}
	if f != 46 {
		goto g
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 10 <= u((ai+-48)&255) {
		goto h
	}
	d = w
c:
	o = d
n:
	H = 0
o:
	K = *I(p.Add(a, v(u(l2))+12))
	L = *I(p.Add(a, v(u(l2))+4))
	if u(L+5) <= u(K) {
		N = L
		goto p
	}
	ak = Fn28751(m, l2, K+511, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto i
	}
	am = *I(p.Add(a, v(u(l2))+4))
	N = am
p:
	an = *I(p.Add(a, u(l2)))
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(an+N)), 0, 1))) = b(x)
	ao = *I(p.Add(a, v(u(l2))+4))
	O = ao + x
	*I(p.Add(a, v(u(l2))+4)) = O
	ap = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+O)), 0, 4))) = x
	aq = *I(p.Add(a, v(u(l2))+4))
	q = 4
	*I(p.Add(a, v(u(l2))+4)) = aq + q
	ar = base.B2i32(o != q)
	if o != q {
		goto q
	}
	as = Fn23741(m, l1, 40)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto i
	}
q:
	au = Fn23512(m, l1, l2, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = 1
	if au != 0 {
		g = P
		goto b
	}
	if o != q {
		goto r
	}
	aw = Fn23741(m, l1, 41)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		g = P
		goto b
	}
r:
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, v(u(l1))+4))
	if u(z) <= u(y) {
		h = y
		goto j
	}
	ay = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	r = y
s:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+1+az)), 0, 1))))
	if aA&8 == 0 {
		h = r
		goto j
	}
	s = r + 1
	*I(p.Add(a, u(l1))) = s
	if s != z {
		r = s
		goto s
	}
	h = s
j:
	Q = H + 1
	if u(z) <= u(h) {
		goto k
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aB != 44 {
		goto k
	}
	*I(p.Add(a, u(l1))) = h + 1
	H = Q
	goto o
e:
	m.G0 = c + 32
	return R
d:
	return 0
b:
	aI = Fn23508(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	R = g
	goto e
i:
	g = 1
	goto b
a:
	aF = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn23508(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto d
t:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G<<2)), 10279788, 4)))
	d = aj
	goto c
h:
	o = 0
	goto n
g:
	G = (f + -40) & 255
	if u(G) < 5 {
		goto t
	}
	goto h
u:
	aC = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+W)), 0, 4))) = Q
	aD = Fn23741(m, l1, 41)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = aD
	goto b
k:
	goto u
}
func Fn24405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, c, q, y, r, z, f, A, s, C, g, D, n, E, F i
	var G, d, H, K, L, N, O, t, P, Q, h, R, o, S, T, V i
	var e, W, X, Y i
	var w, Z, x, aa j
	k = 0
	l = m.G0
	w = 0
	c = Fn12992(m, l0, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = k
	y = 8
	*B(p.Add(a, v(u(c))+98)) = b(y)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = w
	Z = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	x = Z * 21
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto a
	}
	r = base.I32_wrap_i64(x)
b:
	*I(p.Add(a, v(u(c))+80)) = r
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = f
	*I(p.Add(a, u(c))) = 9762024
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(f)
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, v(u(c))+168)) = c + 164
	A = m.G1
	s = A + 380
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	n = *I(p.Add(a, v(u(g))+4))
	if u(D-n) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(g))+4)) = n + 8
	d = n
d:
	if d != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
f:
	Q = *I(p.Add(a, u(s)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	if u(R-o) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(h))+4)) = o + 8
	e = o
h:
	if e != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 0
	return c
a:
	r = -1
	goto b
j:
	N = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if O != 1 {
		goto k
	}
	t = 0
	*I(p.Add(a, v(u(c))+36)) = t
	*B(p.Add(a, v(u(c))+40)) = b(t)
	P = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, P)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
l:
	return 0
c:
	E = Fn52150(m, g, 8)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	K = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = d
	L = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = L + 1
	goto f
g:
	S = Fn52150(m, h, 8)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = S
		goto h
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l3
	X = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = e
	Y = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = Y + 1
	return c
}
func Fn25095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, c, R, b, S, T, U, V, W, r, X, Y, Z, aa, ab, l i
	var f, g, d, ac, ad, s, t, ae, af, ag, e, w, ah, ai, aj, n i
	var x, ak, h, o, al, y, am, an, z, ao, ap, k, aq, ar, as, at i
	var au, q, A, C, av, D, E, aw, F, ax, ay, az, G, aA, aB, aC i
	var aD, H, aE, aF, aG, aH, K, aI, L, aJ, aK, aL, aM, N, aN i
	var O, P, aO j
	Q = m.G0
	c = Q - 64
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*I(p.Add(a, v(u(l1))+12)) = S
	T = *I(p.Add(a, v(u(l1))+8))
	U = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, v(u(l1))+8)) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	*I(p.Add(a, v(u(l1))+20)) = W
	r = b + 228
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4)))
	Y = *I(p.Add(a, v(u(b))+232))
	if X != Y {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+224))
	aa = Fn28125(m, Z, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		N = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	l = c + 48
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	O = 32
	P = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(O)%64) | P
	d = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(l))) = base.I64_extend_i32_u(d)<<(uint(O)%64) | P
	if d == g {
		goto e
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	s = 2
	t = ac + ad<<(uint(s)%32)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(d)>>6)&67108860)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+d&255<<(uint(s)%32))), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 109, 1))))
	if ag != 1 {
		n = d
		goto c
	}
	e = d + 1
f:
	if g == e {
		goto g
	}
	w = 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>6)&67108860)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+e&255<<2)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 109, 1))))
	if aj != w {
		goto h
	}
	e = e + w
	goto f
d:
	aO = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(b))+48)) = aO
	aN = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+60)) = aN
	*I(p.Add(a, v(u(l1))+8)) = T
	*I(p.Add(a, v(u(l1))+20)) = V
	*I(p.Add(a, v(u(l1))+12)) = R
	m.G0 = c + 64
	return N
a:
	L = *I(p.Add(a, v(u(b))+64))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 36, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, L, l1, r, 1)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		N = aL
		goto d
	}
b:
	return 0
i:
	x = *I(p.Add(a, v(u(b))+232))
	ak = *I(p.Add(a, v(u(b))+236))
	if x == ak {
		goto a
	}
	h = x
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if o == al {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+48))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = am + an<<2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
k:
	ap = *I(p.Add(a, v(u(c))+52))
	k = ap + 1
	*I(p.Add(a, v(u(c))+52)) = k
	if k == ao {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(k)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+k&255<<2)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 109, 1))))
	if as != 0 {
		goto k
	}
l:
	at = *I(p.Add(a, v(u(b))+228))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4)))
	q = 2
	A = 6
	C = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at+au<<(uint(q)%32)+i(u(h)>>(uint(A)%32))&C)), 0, 4)))
	D = 255
	E = *I(p.Add(a, base.MemoryEA(m, v(u(av+h&D<<(uint(q)%32))), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>(uint(A)%32))&C)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aw+o&D<<(uint(q)%32))), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 36, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, F, c+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(c))+4))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = Fn9478(m, G)
	a = m.M
	aC = Fn52155(m, aA, G, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4))) = aC
	H = *I(p.Add(a, v(u(c))+8))
	aE = *I(p.Add(a, v(u(l1))+12))
	aF = Fn9478(m, H)
	a = m.M
	aG = Fn52155(m, aE, H, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 136, 4))) = aG
	K = h + 1
	aI = *I(p.Add(a, v(u(b))+236))
	if K != aI {
		h = K
		goto j
	}
	goto a
e:
	goto i
c:
	*I(p.Add(a, v(u(l))+4)) = n
	goto e
h:
	n = e + 0
	goto c
g:
	n = g
	goto c
}
func Fn25354(m *base.Module, l0 int32, l1 int32) int32 {
	var av u
	a := m.M
	var aw, c, O, d, ax, P, ay, az, Q, aA, R, S, f, aB, aC, r i
	var aD, aE, aF, aG, aH, l, z, aI, T, s, o, aJ, aK, aL, W, aM i
	var aN, aO, aP, X, aQ, aR, Y, aS, aT, aU, Z, aa, aV, ab, aW, aX i
	var aY, ac, k, aZ, n, ad, ae, af, A, a0, a1, ag, ah, a2, C, D i
	var t, a3, E, w, a4, a5, a6, a7, F, ai, aj, ak, x, a8, al, e i
	var G, q, K, a9, ba, g, bb, bc, am, bd, L, be, bf, bg, bh, bi i
	var bj, bk, an, ao, bl, bm, bn, bo, ap, aq, bp, bq, ar i
	var as, N, at, y, au j
	_, _, _, _, _, _, _, _, _, _ = az, aA, aT, aU, aX, aY, a5, bd, bi, bj
	aw = m.G0
	c = aw - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = l0 + 3128
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ax&15 != 0 {
		goto h
	}
	P = 0
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if ay == P {
		goto i
	}
h:
	az = Fn9547(m, d, 0)
	a = m.M
i:
	Q = 0
	*I(p.Add(a, v(u(l0))+48)) = Q
	aA = Fn9550(m, d)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4)))
	S = *I(p.Add(a, v(u(l0))+860))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 10282684
	f = l0 + 776
	aB = Fn23960(m, l0, c+8, c+4, Q, c+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(c))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 18, 1))))
	if aF&64 != 0 {
		goto j
	}
	aG = *I(p.Add(a, v(u(r))+20))
	*I(p.Add(a, u(c))) = aG
	Fn52178(m, 1031, 0, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	Fn23920(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15023(m, f, 0, S)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = 1
	Fn15023(m, f, X, R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(*B(p.Add(a, u(d))))
	if aR&15 != 0 {
		goto k
	}
	Y = 0
	aS = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if aS == Y {
		goto l
	}
k:
	aT = Fn9547(m, d, 0)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+48)) = O
	aU = Fn9550(m, d)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+8))
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 644, 4))) = aa
	*I(p.Add(a, v(u(Z))+100)) = aa
	ar = X
m:
	m.G0 = c + 16
	return ar
b:
	aV = i(*B(p.Add(a, u(d))))
	if aV&15 != 0 {
		goto n
	}
	ab = 0
	aW = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(ab), base.Ui32(i(10))))
	if aW == ab {
		goto o
	}
n:
	aX = Fn9547(m, d, 0)
	a = m.M
o:
	*I(p.Add(a, v(u(l0))+48)) = O
	aY = Fn9550(m, d)
	a = m.M
	ac = *I(p.Add(a, v(u(c))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 644, 4)))
	if k == 0 {
		ap = ac
		goto p
	}
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	ae = ad + -1
	*I(p.Add(a, v(u(l))+32)) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	A = *I(p.Add(a, v(u(k))+4))
	if A == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = af
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = A
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+868)), 4, 4)))
	if a0 != k {
		goto r
	}
	a1 = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4))) = a1
r:
	ag = *I(p.Add(a, v(u(l))+24))
	if u(ae) < u(ag+-1) {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	if ad != ag {
		goto s
	}
	Fn15029(m, ah)
	a = m.M
c:
	m.G0 = n + 16
	Fn15012(m, l, 2, k)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 904, 1))) = b(a7)
	F = 0
t:
	ai = F << 3
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0+864+ai)), 0, 4)))
	ak = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+860+ai)), 0, 4)))
	if x == ak {
		al = ak
		goto u
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	al = a8
u:
	if x == aj {
		goto v
	}
	G = x
	K = al
	e = G
	q = K
w:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if a9 != 1 {
		goto x
	}
	ba = 0
	*B(p.Add(a, v(u(e))+32)) = b(ba)
	g = *I(p.Add(a, v(u(e))+28))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 536, 4)))
	bc = *I(p.Add(a, v(u(e))+20))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(bb+bc<<3)), 112, 8)))
	am = g + 396
	bd = Fn52307(m, am)
	a = m.M
	L = *I(p.Add(a, v(u(g))+488))
	*I(p.Add(a, v(u(e))+16)) = L
	be = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, v(u(e))+12)) = be
	*I(p.Add(a, v(u(g))+488)) = e + 12
	*I(p.Add(a, u(L))) = e
	bf = i(*H(p.Add(a, v(u(g))+496)))
	bg = *I(p.Add(a, v(u(e))+20))
	bh = i(j(bf) | j(i(1)<<(uint(bg)%32)))
	*H(p.Add(a, v(u(g))+496)) = h(bh)
	bi = 528
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8)))))
	at = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8))), base.Ui64(N), base.Ui64(N-as|1152921504606846976)))
	if N == at {
		goto y
	}
	y = at
z:
	av++
	if av&16383 == 0 {
		base.SpinRelax()
	}
	au = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8))), base.Ui64(y), base.Ui64(y-as|1152921504606846976)))
	if au != y {
		y = au
		goto z
	}
y:
	bj = Fn52308(m, am)
	a = m.M
x:
	if q != 0 {
		goto A
	}
	an = 0
B:
	if base.B2i32(q == aj) == 0 {
		G = q
		K = an
		e = G
		q = K
		goto w
	}
v:
	ao = F + 1
	if ao != 3 {
		F = ao
		goto t
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4))) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = bm
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4))) = bn
	bo = *I(p.Add(a, v(u(c))+8))
	ap = bo
p:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 100, 4)))
	bp = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 1700, 1))) = b(bp)
	Fn28124(m, aq)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		ar = 0
		goto m
	}
a:
	return 0
j:
	l = l0 + 860
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 644, 4)))
	if z == 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(l0))+868))
	T = l
C:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if s == 0 {
		goto e
	}
	if s == S {
		goto e
	}
	if s != z {
		T = s + 4
		goto C
	}
	goto b
e:
	o = aI
D:
	if o == 0 {
		goto f
	}
	if o == R {
		goto f
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if o == z {
		goto b
	}
	o = aJ
	goto D
f:
	aK = Fn15010(m, f, r+628)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+8))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 100, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 1808, 4))) = aN
	if aK == 0 {
		goto b
	}
	goto d
s:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = a2
	Fn15030(m, n+8, ah, n+4)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if C == D {
		w = C
		goto g
	}
	t = C
E:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if a3 == k {
		w = t
		goto g
	}
	E = *I(p.Add(a, u(t)))
	if E != D {
		t = E
		goto E
	}
	w = E
g:
	if w == D {
		goto c
	}
	a4 = *I(p.Add(a, v(u(l))+36))
	a5 = Fn15031(m, a4, w)
	a = m.M
	goto c
A:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	an = bk
	goto B
}
func Fn26455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, c, e, w, x, y, z, n, A, C, D, E, o, F, G, H i
	var K, L, q, N, O, P, Q, R, S, d, T, V, W, X, r, f i
	var Y, Z, aa, ab, g, s, ac, ad, ae, af, ag, ah, ai, aj, ak, h i
	var al, am, an, l, ao, ap, aq, ar, as i
	var at, au j
	_ = af
	t = m.G0
	c = t - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9012, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if w != 1 {
		goto f
	}
	x = *I(p.Add(a, u(e)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	at = *J(p.Add(a, base.MemoryEA(m, 0, 10807888, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = at
	m.T0[y].(func(*base.Module, i, i, i))(m, e, l0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	n = *I(p.Add(a, v(u(l0))+v(k[11])))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 1 {
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+v(k[11])))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		g = 0
		goto c
	}
g:
	L = *I(p.Add(a, v(u(l0))+v(k[12])))
	q = Fn24176(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 76, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = Q
	S = *I(p.Add(a, v(u(l0))+v(k[11])))
	d = *I(p.Add(a, v(u(l0))+v(k[12])))
	*I(p.Add(a, v(u(l0))+v(k[11]))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = S
	T = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.AtomicStore32_8(m, l0, i(3296), W)
	r = 1
	f = *I(p.Add(a, v(u(l0))+v(k[11])))
	if f == 0 {
		g = r
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(aa))
	g = r
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9076, 4))) = 1
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(s)
	*I(p.Add(a, v(u(c))+24)) = s
	*J(p.Add(a, v(u(c))+12)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	*I(p.Add(a, v(u(c))+20)) = ac
	ad = Fn26456(m, l1, l0, c+12, l2, l4, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		goto h
	}
	af = Fn26457(m, l1, l0, c+12, l3&1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
h:
	if g == 0 {
		goto i
	}
	Fn24177(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
i:
	h = *I(p.Add(a, v(u(l0))+v(k[13])))
	if h == 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17708196, 4)))
	if u(al) <= u(am) {
		goto d
	}
	Fn23191(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	l = *I(p.Add(a, v(u(l0))+v(k[14])))
	if l == 0 {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17708196, 4)))
	if u(ao) <= u(ap) {
		goto e
	}
	Fn23191(m, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = i(*B(p.Add(a, v(u(c))+28)))
	if ar != 1 {
		goto j
	}
	as = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, as)
	a = m.M
j:
	m.G0 = c + 32
	return
a:
	return
b:
	ai = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aj != 1 {
		goto k
	}
	ak = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ak)
	a = m.M
k:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
}
func Fn27027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, q, r, s, c, t, d, w, x, y, z, A, B, C, D i
	var E, F, G, H, J, h, k, K, L, l, e, N, f, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag i
	var ah, g i
	var ai, aj, ak, al j
	_ = q
	o = m.G0
	b = o - 560
	m.G0 = b
	q = Fn26991(m, b+32, 512, l2, l3, 9359917, l4, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	c = Fn11138(m, b+16, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn11138(m, b+4, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = Fn46957(m, s, c, d, b+28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(d)))
	Fn9058(m, G)
	a = m.M
g:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto h
	}
	J = *I(p.Add(a, u(c)))
	Fn9058(m, J)
	a = m.M
h:
	h = 1
	if x != 0 {
		g = h
		goto c
	}
	k = *I(p.Add(a, v(u(b))+28))
	if k == 0 {
		goto b
	}
	K = Fn14697(m, l0, l1, b+32, l2, l3, k, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		g = h
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	e = Fn11138(m, b+16, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = Fn11138(m, b+4, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i) i)(m, l, e, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(f)))
	Fn9058(m, ab)
	a = m.M
j:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, u(e)))
	Fn9058(m, ad)
	a = m.M
k:
	if R != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(b))+28))
	n = Fn46360(m, l0, l2, l3, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l4&8 != 0 {
		goto l
	}
	ag = Fn27026(m, l0, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	g = h
c:
	m.G0 = b + 560
	return g
a:
	return 0
d:
	C = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto m
	}
	E = *I(p.Add(a, u(c)))
	Fn9058(m, E)
	a = m.M
m:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
f:
	z = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < A {
		goto n
	}
	B = *I(p.Add(a, u(d)))
	Fn9058(m, B)
	a = m.M
n:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto d
b:
	g = 0
	goto c
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Y {
		goto o
	}
	Z = *I(p.Add(a, u(e)))
	Fn9058(m, Z)
	a = m.M
o:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
i:
	U = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto p
	}
	W = *I(p.Add(a, u(f)))
	Fn9058(m, W)
	a = m.M
p:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto e
l:
	if n != 0 {
		g = h
		goto c
	}
	goto b
	goto b
}
func Fn28249(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, s, c, o, d, e, t, w, x, y, z, A, C, D, q, E i
	var F, G, K, f, L, N, O, P, r, Q, R, S, T, g, U, V i
	var W, X, Y, Z, aa, h, ab, ac, ad, ae, af, k, ag, ah, ai i
	var l j
	_, _, _, _, _ = x, A, E, Q, X
	n = 0
	s = m.G0
	c = s - 96
	m.G0 = c
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = l
	*J(p.Add(a, v(u(c))+60)) = 1099511628032
	o = 18399584
	*I(p.Add(a, v(u(c))+56)) = o
	*I(p.Add(a, v(u(c))+52)) = o
	*I(p.Add(a, v(u(c))+48)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 4192
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = d
	e = l0 + 232
	if c+8 == e {
		goto g
	}
	t = Fn17281(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = Fn17280(m, t, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
g:
	A = Fn17281(m, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 142, 2))))
	if D != 2 {
		goto b
	}
	q = 1
	*B(p.Add(a, v(u(c))+32)) = b(q)
	*B(p.Add(a, v(u(c))+12)) = b(q)
	*I(p.Add(a, v(u(c))+8)) = 0
	E = Fn28887(m, l0+152, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(c))+32)))
	if G != 1 {
		goto b
	}
	K = i(*B(p.Add(a, v(u(c))+12)))
	if K&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+8))
	if f == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = i(*H(p.Add(a, v(u(l0))+140)))
	if P != 2 {
		goto c
	}
	r = 1
	*B(p.Add(a, v(u(c))+32)) = b(r)
	*B(p.Add(a, v(u(c))+12)) = b(r)
	*I(p.Add(a, v(u(c))+8)) = 0
	Q = Fn28887(m, l0+192, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+32)))
	if S != 1 {
		goto c
	}
	T = i(*B(p.Add(a, v(u(c))+12)))
	if T&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+8))
	if g == 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	m.T0[V].(func(*base.Module, i))(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = Fn17281(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if Z != 1 {
		goto d
	}
	aa = i(*B(p.Add(a, v(u(l0))+196)))
	if aa&1 != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+192))
	if h == 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	m.T0[ac].(func(*base.Module, i))(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = i(*B(p.Add(a, v(u(l0))+176)))
	if ae != 1 {
		goto e
	}
	af = i(*B(p.Add(a, v(u(l0))+156)))
	if af&1 != 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+152))
	if k == 0 {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	m.G0 = c + 96
	return l0
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn28702(m *base.Module) int32 {
	a := m.M
	var Z, c, aa, ab, ac, e, z, A, s, C, ad, ae, D, af, E, ag i
	var ah, ai, F, f, t, aj, ak, G, al, H, am, K, an, ao, d, ap i
	var aq, ar, as, at, au, av, g, h, l, L, aw, N, O, ax, ay, n i
	var az, P, Q, aA, o, q, R, T, aB, aC, w, V, W, aD, r, X i
	var Y, aE, aF, aG i
	var x, aH, aI, aJ, y j
	_, _, _, _, _ = ah, aj, al, aB, aE
	Z = m.G0
	c = Z - 912
	m.G0 = c
	aa = i(*B(p.Add(a, base.MemoryEA(m, 0, 18366772, 1))))
	if aa != 0 {
		goto d
	}
	base.MemoryFill(m, c+8, i(0), i(904))
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18366800, 4))) = ab
	ac = m.G0
	e = ac - 32
	z = e + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = x
	A = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = x
	aH = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, 18366776, 0, 8))) = aH
	aI = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, 18366784, 0, 8))) = aI
	aJ = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, 18366792, 0, 8))) = aJ
	s = 0
	y = 0
	*J(p.Add(a, k[15])) = y
	*J(p.Add(a, k[16])) = 549755814016
	C = 18399584
	*I(p.Add(a, k[17])) = C
	*I(p.Add(a, k[18])) = C
	*I(p.Add(a, k[19])) = 4192
	*J(p.Add(a, k[20])) = y
	*J(p.Add(a, k[21])) = y
	ad = 1
	*B(p.Add(a, k[22])) = b(ad)
	ae = *I(p.Add(a, k[23]))
	*I(p.Add(a, k[24])) = ae
	*I(p.Add(a, k[25])) = s
	*B(p.Add(a, k[26])) = b(s)
	*I(p.Add(a, k[27])) = s
	D = 18366776
	af = i(*B(p.Add(a, k[28])))
	if af&15 != 0 {
		goto e
	}
	E = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ag == E {
		goto f
	}
e:
	ah = Fn9547(m, D, 0)
	a = m.M
f:
	ai = 0
	F = *I(p.Add(a, k[29]))
	if F == ai {
		goto g
	}
	f = F
	t = 14842628
h:
	aj = Fn28703(m, c+8, f, f, f, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if G != 0 {
		f = G
		t = t + 4
		goto h
	}
g:
	al = Fn9550(m, 18366776)
	a = m.M
	H = Fn9252(m, 799743)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = Fn9252(m, 859726)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	ao = 33545
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, 33545, 0, 1))))
	if ap != d&255 {
		goto i
	}
	g = ao
	h = 4
b:
	l = g
	L = h
j:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aw != d&255 {
		goto k
	}
	O = l
l:
	if O == 0 {
		goto c
	}
	ax = 1
	*B(p.Add(a, k[30])) = b(ax)
c:
	if H == 0 {
		goto m
	}
	ay = *I(p.Add(a, k[31]))
	n = Fn52209(m, ay, H, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = 59
	Q = Fn9470(m, n, P)
	a = m.M
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aA == P {
		goto n
	}
	o = 0
o:
	if o == 0 {
		X = o
		Y = n
		goto p
	}
	q = o
	R = n
q:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(T)
	aB = Fn28704(m, c+8, R, -1, q, T)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	w = q + 1
	V = 59
	W = Fn9470(m, w, V)
	a = m.M
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aD == V {
		goto r
	}
	r = 0
s:
	if r != 0 {
		q = r
		R = w
		goto q
	}
	X = r
	Y = w
p:
	aE = Fn28704(m, c+8, Y, -1, X, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9058(m, n)
	a = m.M
m:
	Fn28673(m, c+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	m.G0 = c + 912
	return 0
a:
	return 0
t:
	O = 0
	goto l
u:
	av = i(*B(p.Add(a, base.MemoryEA(m, 33548, 0, 1))))
	if av != d&255 {
	}
	g = au
	h = 1
	goto b
i:
	aq = 33546
	ar = i(*B(p.Add(a, base.MemoryEA(m, 33546, 0, 1))))
	if ar == d&255 {
		g = aq
		h = 3
		goto b
	}
	as = 33547
	at = i(*B(p.Add(a, base.MemoryEA(m, 33547, 0, 1))))
	if at == d&255 {
		g = as
		h = 2
		goto b
	}
	au = 33548
	goto u
k:
	N = L + -1
	if N != 0 {
		l = l + 1
		L = N
		goto j
	}
	goto t
n:
	o = Q
	goto o
r:
	r = W
	goto s
}
func Fn29072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var s, b, l, n, o, f, t, w, c, x, y, d, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, g, q, P, Q, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, e, ad, ae i
	var r, h, af, ag, ah j
	_, _, _, _ = R, U, ab, ad
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 != 0 {
		goto e
	}
	h = 0
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	n = 1
	*I(p.Add(a, v(u(l0))+v(k[32]))) = n
	o = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 0
	f = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(b))+28)) = f
	base.MemoryFill(m, b+32, i(0), i(40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(f))+184)) = b + 28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn11138(m, b+16, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn11138(m, b+4, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = Fn47015(m, f, c, d, b+76)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
h:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, u(c)))
	Fn9058(m, O)
	a = m.M
i:
	g = 1
	if A != 0 {
		e = g
		goto b
	}
	q = *I(p.Add(a, v(u(b))+76))
	if q == 0 {
		e = g
		goto b
	}
	P = Fn46322(m, l0, q, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	R = Fn28317(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn28314(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = g
b:
	ad = Fn46843(m, b+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+1640)) = o
	if l != 2 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+v(k[32]))) = 2
k:
	*J(p.Add(a, v(u(l0))+1440)) = h
	m.G0 = b + 80
	return e
e:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = r&-524545 | 524288
	h = r
	goto f
a:
	aa = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = Fn46843(m, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = o
	if l != 2 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
l:
	*J(p.Add(a, v(u(l0))+1440)) = h
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
d:
	return 0
c:
	F = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto m
	}
	H = *I(p.Add(a, u(c)))
	Fn9058(m, H)
	a = m.M
m:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
g:
	C = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto n
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
n:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto c
j:
	W = Fn28316(m, l0, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		e = g
		goto b
	}
	Y = Fn28312(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto b
}
func Fn29099(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, d, F, G, H, K, t, L, N, O, w, P, Q, x, R, c i
	var S, T, f, y, V, g, z, W, h, A, e, C, l, D, n, X i
	var o, q, Y, r, s, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak j
	_, _, _, _, _, _ = N, Z, ac, af, ag, aj
	E = m.G0
	d = E - 16
	m.G0 = d
	F = 372318
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(F))
	G = 120
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(G))
	H = 1
	base.AtomicStore32_8(m, l0, i(137), H)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if K&15 != 0 {
		goto c
	}
	t = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if L == t {
		goto d
	}
c:
	N = Fn9547(m, l0, 0)
	a = m.M
d:
	O = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(O))
	w = 0
	P = 120
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(w))
	base.AtomicStore32_8(m, l0, i(137), w)
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(Q)
	*I(p.Add(a, v(u(l0))+112)) = P
	*I(p.Add(a, v(u(l0))+124)) = 372318
	x = Fn29100(m, l0+80, 30)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	c = Fn9626(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = 0
	y = Fn64572(m, T, 65536, f, f)
	a = m.M
	if y == f {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 1
f:
	V = *I(p.Add(a, u(c)))
	g = 0
	z = Fn64572(m, V, 2, g, g)
	a = m.M
	if z == g {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 10042
g:
	W = *I(p.Add(a, u(c)))
	h = 0
	A = Fn64572(m, W, 128, h, h)
	a = m.M
	if A == h {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 123
h:
	e = 31
i:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[33]))), 0, 1))))
	if C == 47 {
		goto b
	}
	if C == 92 {
		goto b
	}
	l = -1
	D = e + l
	if D != l {
		e = D
		goto i
	}
	n = l
j:
	X = *I(p.Add(a, u(c)))
	o = 0
	q = Fn64572(m, X, 64, o, o)
	a = m.M
	if q == o {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 30 - n
	*I(p.Add(a, u(q))) = n + 514083
k:
	Y = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, Y, 256, r, r)
	a = m.M
	if s == r {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 10
	*I(p.Add(a, u(s))) = 372318
l:
	Z = Fn9627(m, c, 10042, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	ag = Fn9629(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	*B(p.Add(a, v(u(l0))+136)) = b(ai)
	*I(p.Add(a, v(u(l0))+116)) = 131
	*I(p.Add(a, v(u(l0))+128)) = 372318
	aj = Fn9550(m, l0)
	a = m.M
n:
	m.G0 = d + 16
	return x
e:
	ae = 0
	*B(p.Add(a, v(u(l0))+136)) = b(ae)
	*I(p.Add(a, v(u(l0))+116)) = 127
	*I(p.Add(a, v(u(l0))+128)) = 372318
	af = Fn9550(m, l0)
	a = m.M
	goto n
a:
	return 0
b:
	n = e
	goto j
m:
	ab = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ac = Fn9629(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
}
func Fn29137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, c, O, P, r, e, s, Q, R, t, w, S, f, T, l i
	var V, x, n, y, W, z, A, X, C, Y, Z, aa, ab, ac, ad, D i
	var g, o, ae, E, af, ag, ah, ai, b, q, aj, ak, F, G, al, h i
	var H, am, an, J, j, K, ao, ap, L i
	_, _, _, _, _ = T, Z, ad, ak, al
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = N + 12
	c = 0
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8+c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 4)))
	r = O & P
	if r != 0 {
		goto d
	}
	if c != 48 {
		c = c + 4
		goto c
	}
d:
	if r != 0 {
		goto e
	}
	e = 0
f:
	s = l2 + 112 + e
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	*I(p.Add(a, u(s))) = Q | R
	t = e + 4
	if t != 52 {
		e = t
		goto f
	}
a:
	return 0
e:
	w = l0 + 6468
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6472, 4)))
	f = *I(p.Add(a, v(u(l0))+v(k[34])))
	T = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	l = f
h:
	if l == 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l0))+v(k[35])))
	if f < 0 {
		goto j
	}
	x = w
k:
	n = x
	y = l << 2
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if W == l1 {
		goto b
	}
	z = y + -4
	if z != 0 {
		n = n + 4
		y = z
		goto l
	}
i:
	A = 17906692
	X = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if X&15 != 0 {
		goto m
	}
	C = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if Y == C {
		goto n
	}
m:
	Z = Fn9547(m, A, 0)
	a = m.M
n:
	aa = i(*B(p.Add(a, v(u(l1))+16)))
	if aa&12 == 0 {
		goto o
	}
	ab = *I(p.Add(a, v(u(l1))+12))
	if ab == 0 {
		goto p
	}
	ac = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ac + 1
p:
	ad = Fn9550(m, 17906692)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+v(k[36])))
	g = *I(p.Add(a, v(u(l0))+v(k[34])))
	if g < 0 {
		goto q
	}
	o = g
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6476, 4)))
	if -1 < g {
		goto s
	}
	E = ae
t:
	if o != E {
		b = g
		q = D
		goto u
	}
	af = Fn29138(m, l0+6460, o<<1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto v
	}
	if af != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+v(k[36])))
	ai = *I(p.Add(a, v(u(l0))+v(k[34])))
	b = ai
	q = ah
u:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[35]))), 0, 4)))
	ak = base.B2i32(b < 0)
	if b < 0 {
		goto w
	}
	F = w
x:
	if b < 0 {
		goto y
	}
	G = b
z:
	if b < 0 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+v(k[34]))) = b + 1
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(F+G<<2)), 0, 4))) = l1
b:
	j = 0
C:
	K = l2 + 60 + j
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 4)))
	*I(p.Add(a, u(K))) = ao | ap
	L = j + 4
	if L != 52 {
		j = L
		goto C
	}
	goto a
g:
	l = S
	goto h
j:
	x = V
	goto k
A:
	*I(p.Add(a, v(u(l0))+v(k[36]))) = q + 1
	goto B
o:
	al = Fn9550(m, 17906692)
	a = m.M
	h = 0
D:
	H = l2 + 112 + h
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 4)))
	*I(p.Add(a, u(H))) = am | an
	J = h + 4
	if J != 52 {
		h = J
		goto D
	}
	goto a
q:
	o = D
	goto r
s:
	E = 2
	goto t
v:
	return 0
w:
	F = aj
	goto x
y:
	G = q
	goto z
}
func Fn31383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, X, s, aZ, Y, a0, Z, aa, ab, g, ac, h, t, a1, ad, a2 i
	var a3, a4, A, ae, a5, a6, B, af, ag, a7, a8, ah, ai, aj, k, l i
	var n, w, a9, ak, ba, bb, C, al, bc, bd, E, am, an, be, bf, F i
	var ao, ap, bg, bh, aq, ar, as, e, b, bi, bj, G, at, bk, bl, au i
	var av, aw, x, bm, bn, ax, ay, az, bo, aA, H, bp, aB, aC, aD, aE i
	var o, K, aF, L, N, O, P, Q, bq, y, r, br, aG, aH, R, aI i
	var aJ, aK, f, c, bs, bt, S, aL, bu, bv, aM, aN, aO, z, bw, bx i
	var aP, aQ, aR, by, aS, T, bz, aT, aU, aV, q i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP d
	var aW, U, bQ, bR, bS, bT, bU, V, bV, bW, aX, W, bX, bY, bZ, b0 d
	var b1 d
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch j
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx j
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 j
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de j
	_ = a2
	aY = m.G0
	X = aY - 32
	m.G0 = X
	s = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		q = s
		goto a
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
	e = l0 + 32
	b = l0 + 64
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(U, bQ) != 0 {
		goto m
	}
	if base.F64_gt(aW, U) == 0 {
		goto b
	}
	bi = *I(p.Add(a, u(e)))
	bj = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bj
	G = l0 + 56
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	at = l0 + 88
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(G))) = cz
	cA = *J(p.Add(a, v(u(e))+16))
	cB = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(e))+16)) = cB
	*J(p.Add(a, u(at))) = cy
	*I(p.Add(a, u(b))) = bi
	*J(p.Add(a, v(u(b))+16)) = cA
	bR = *D(p.Add(a, u(G)))
	bS = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bR, bS) == 0 {
		goto b
	}
	bk = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bl
	au = l0 + 24
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	av = l0 + 48
	aw = l0 + 56
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = cD
	cE = *J(p.Add(a, v(u(l0))+16))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cF
	*I(p.Add(a, u(e))) = bk
	*J(p.Add(a, u(aw))) = cC
	*J(p.Add(a, u(av))) = cE
f:
	aE = 0
	K = l0 + 96
	L = b
	O = aE
	Q = aE
	o = K
	aF = L
	N = O
	P = Q
n:
	if o == l1 {
		q = 1
		goto a
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 8)))
	if base.F64_gt(V, bV) == 0 {
		aJ = P
		goto g
	}
	cS = *J(p.Add(a, v(u(o))+16))
	bq = *I(p.Add(a, u(o)))
	y = N
o:
	r = l0 + y
	br = *I(p.Add(a, base.MemoryEA(m, v(u(r+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+96)), 0, 4))) = br
	aG = r + 80
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+112)), 0, 8))) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+120)), 0, 8))) = cU
	if y != -64 {
		goto p
	}
	R = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bq
	*J(p.Add(a, u(aG))) = cS
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8))) = V
	aI = P + 1
	if aI != 8 {
		aJ = aI
		goto g
	}
	q = base.B2i32(o+32 == l1)
a:
	m.G0 = X + 32
	return q
j:
	f = l0 + 32
	c = l1 + -32
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(W, bX) != 0 {
		goto r
	}
	if base.F64_gt(aX, W) == 0 {
		goto c
	}
	bs = *I(p.Add(a, u(f)))
	bt = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = bt
	S = l0 + 56
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	aL = l1 + -8
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(S))) = cW
	cX = *J(p.Add(a, v(u(f))+16))
	cY = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(f))+16)) = cY
	*J(p.Add(a, u(aL))) = cV
	*I(p.Add(a, u(c))) = bs
	*J(p.Add(a, v(u(c))+16)) = cX
	bY = *D(p.Add(a, u(S)))
	bZ = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bY, bZ) == 0 {
		goto c
	}
	bu = *I(p.Add(a, u(l0)))
	bv = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = bv
	aM = l0 + 24
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	aN = l0 + 48
	aO = l0 + 56
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(aM))) = c0
	c1 = *J(p.Add(a, v(u(l0))+16))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = c2
	*I(p.Add(a, u(f))) = bu
	*J(p.Add(a, u(aO))) = cZ
	*J(p.Add(a, u(aN))) = c1
h:
	q = s
	goto a
l:
	k = l0 + 32
	l = l0 + 64
	n = l0 + 96
	w = l1 + -32
	a9 = m.G0
	ak = a9 - 80
	m.G0 = ak
	Fn31376(m, l0, k, l, n, l2)
	a = m.M
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	if base.F64_gt(bI, bJ) == 0 {
		goto d
	}
	ba = *I(p.Add(a, u(n)))
	bb = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(n))) = bb
	C = l0 + 120
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	al = l1 + -8
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(C))) = cj
	ck = *J(p.Add(a, v(u(n))+16))
	cl = *J(p.Add(a, v(u(w))+16))
	*J(p.Add(a, v(u(n))+16)) = cl
	*J(p.Add(a, u(al))) = ci
	*I(p.Add(a, u(w))) = ba
	*J(p.Add(a, v(u(w))+16)) = ck
	bK = *D(p.Add(a, u(C)))
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	if base.F64_gt(bK, bL) == 0 {
		goto d
	}
	bc = *I(p.Add(a, u(l)))
	bd = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(l))) = bd
	E = l0 + 88
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	am = l0 + 112
	an = l0 + 120
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(E))) = cn
	co = *J(p.Add(a, v(u(l))+16))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, v(u(l))+16)) = cp
	*I(p.Add(a, u(n))) = bc
	*J(p.Add(a, u(an))) = cm
	*J(p.Add(a, u(am))) = co
	bM = *D(p.Add(a, u(E)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	if base.F64_gt(bM, bN) == 0 {
		goto d
	}
	be = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(k))) = bf
	F = l0 + 56
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ao = l0 + 80
	ap = l0 + 88
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(F))) = cr
	cs = *J(p.Add(a, v(u(k))+16))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, v(u(k))+16)) = ct
	*I(p.Add(a, u(l))) = be
	*J(p.Add(a, u(ap))) = cq
	*J(p.Add(a, u(ao))) = cs
	bO = *D(p.Add(a, u(F)))
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bO, bP) == 0 {
		goto d
	}
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = bh
	aq = l0 + 24
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + 48
	as = l0 + 56
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(aq))) = cv
	cw = *J(p.Add(a, v(u(l0))+16))
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cx
	*I(p.Add(a, u(k))) = bg
	*J(p.Add(a, u(as))) = cu
	*J(p.Add(a, u(ar))) = cw
d:
	m.G0 = ak + 80
	q = s
	goto a
k:
	g = l0 + 32
	ac = 64
	h = l0 + ac
	t = l1 + -32
	a1 = m.G0
	ad = a1 - ac
	m.G0 = ad
	a2 = Fn31375(m, l0, g, h, l2)
	a = m.M
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(bC, bD) == 0 {
		goto e
	}
	a3 = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(h))) = a4
	A = l0 + 88
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ae = l1 + -8
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(A))) = b7
	b8 = *J(p.Add(a, v(u(h))+16))
	b9 = *J(p.Add(a, v(u(t))+16))
	*J(p.Add(a, v(u(h))+16)) = b9
	*J(p.Add(a, u(ae))) = b6
	*I(p.Add(a, u(t))) = a3
	*J(p.Add(a, v(u(t))+16)) = b8
	bE = *D(p.Add(a, u(A)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(bE, bF) == 0 {
		goto e
	}
	a5 = *I(p.Add(a, u(g)))
	a6 = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(g))) = a6
	B = l0 + 56
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	af = l0 + 80
	ag = l0 + 88
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(B))) = cb
	cc = *J(p.Add(a, v(u(g))+16))
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, v(u(g))+16)) = cd
	*I(p.Add(a, u(h))) = a5
	*J(p.Add(a, u(ag))) = ca
	*J(p.Add(a, u(af))) = cc
	bG = *D(p.Add(a, u(B)))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bG, bH) == 0 {
		goto e
	}
	a7 = *I(p.Add(a, u(l0)))
	a8 = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = a8
	ah = l0 + 24
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 48
	aj = l0 + 56
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(ah))) = cf
	cg = *J(p.Add(a, v(u(l0))+16))
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ch
	*I(p.Add(a, u(g))) = a7
	*J(p.Add(a, u(aj))) = ce
	*J(p.Add(a, u(ai))) = cg
e:
	m.G0 = ad + 64
	q = s
	goto a
i:
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bA, bB) == 0 {
		q = s
		goto a
	}
	aZ = *I(p.Add(a, u(l0)))
	Y = l1 + -32
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(l0))) = a0
	Z = l0 + 24
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = l1 + -16
	ab = l1 + -8
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(Z))) = b3
	b4 = *J(p.Add(a, v(u(l0))+16))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b5
	*I(p.Add(a, u(Y))) = aZ
	*J(p.Add(a, u(ab))) = b2
	*J(p.Add(a, u(aa))) = b4
	q = s
	goto a
b:
	goto f
m:
	x = l0 + 16
	if base.F64_gt(aW, U) != 0 {
		bm = *I(p.Add(a, u(l0)))
		bn = *I(p.Add(a, u(b)))
		*I(p.Add(a, u(l0))) = bn
		ax = l0 + 24
		cG = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		ay = l0 + 88
		cH = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ax))) = cH
		cI = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		cJ = *J(p.Add(a, v(u(b))+16))
		*J(p.Add(a, u(x))) = cJ
		*J(p.Add(a, u(ay))) = cG
		*I(p.Add(a, u(b))) = bm
		*J(p.Add(a, v(u(b))+16)) = cI
		goto f
	}
	az = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bo
	aA = l0 + 24
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	H = l0 + 56
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(aA))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	cN = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, u(x))) = cN
	*J(p.Add(a, u(H))) = cK
	*I(p.Add(a, u(e))) = az
	*J(p.Add(a, v(u(e))+16)) = cM
	bT = *D(p.Add(a, v(u(b))+24))
	bU = *D(p.Add(a, u(H)))
	if base.F64_gt(bT, bU) == 0 {
		goto b
	}
	bp = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bp
	aB = l0 + 48
	aC = l0 + 56
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 88
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cR = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(aB))) = cR
	*J(p.Add(a, v(u(b))+16)) = cQ
	*J(p.Add(a, u(aD))) = cO
	*I(p.Add(a, u(b))) = az
	goto b
g:
	aK = 32
	K = o + aK
	L = o
	O = N + aK
	Q = aJ
	o = K
	aF = L
	N = O
	P = Q
	goto n
s:
	R = l0 + aH + 96
	goto q
p:
	aH = y + -32
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8)))
	if base.F64_gt(V, bW) != 0 {
		y = aH
		goto o
	}
	goto s
c:
	goto h
r:
	z = l0 + 16
	if base.F64_gt(aX, W) != 0 {
		bw = *I(p.Add(a, u(l0)))
		bx = *I(p.Add(a, u(c)))
		*I(p.Add(a, u(l0))) = bx
		aP = l0 + 24
		c3 = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
		aQ = l1 + -8
		c4 = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
		*J(p.Add(a, u(aP))) = c4
		c5 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		c6 = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, u(z))) = c6
		*J(p.Add(a, u(aQ))) = c3
		*I(p.Add(a, u(c))) = bw
		*J(p.Add(a, v(u(c))+16)) = c5
		goto h
	}
	aR = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = by
	aS = l0 + 24
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	T = l0 + 56
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(aS))) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	da = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, u(z))) = da
	*J(p.Add(a, u(T))) = c7
	*I(p.Add(a, u(f))) = aR
	*J(p.Add(a, v(u(f))+16)) = c9
	b0 = *D(p.Add(a, v(u(c))+24))
	b1 = *D(p.Add(a, u(T)))
	if base.F64_gt(b0, b1) == 0 {
		goto c
	}
	bz = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = bz
	aT = l0 + 48
	aU = l0 + 56
	db = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	aV = l1 + -8
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aU))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	de = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(aT))) = de
	*J(p.Add(a, v(u(c))+16)) = dd
	*J(p.Add(a, u(aV))) = db
	*I(p.Add(a, u(c))) = aR
	goto c
}
func Fn31849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, f, b, r, c, s, C, t, S, w, T, k, U, V, x, E i
	var W, l, X, Y, Z, g, aa, h, n, y, z, A, F, o, q, ab i
	var G, ac, H, ad, ae, af, e, ag, K, ah, L, ai, aj, N, ak, O i
	var al, am, an, ao, ap, aq, ar, as i
	var at, au, P, av, aw, Q, ax, ay, az, aA, aB d
	var aC j
	R = m.G0
	f = R - 16
	m.G0 = f
	r = l1
	s = l2
	t = l3
	b = r
	c = s
	C = t
f:
	if C&1 == 0 {
		goto g
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_lt(at, au) != 0 {
		r = c
		s = b
		t = 0
		b = r
		c = s
		C = t
		goto f
	}
g:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if S != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	w = 16
	T = m.G0
	k = T - w
	m.G0 = k
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_convert_i32_s(U)
	V = Fn29584(m, k+8, b+w)
	a = m.M
	m.G0 = k + w
	if V == 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	x = 16
	E = 8
	W = m.G0
	l = W - x
	m.G0 = l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(X)
	Y = Fn29584(m, c+x, l+E)
	a = m.M
	m.G0 = l + x
	if Y == 0 {
		goto a
	}
h:
	Z = *I(p.Add(a, v(u(l0))+12))
	g = Fn30633(m, Z, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	h = g + 8
	n = b + 32
	y = 0
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_ge(P, av) == y {
		z = y
		goto e
	}
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	if base.F64_le(P, aw) == 0 {
		z = y
		goto e
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	ax = *D(p.Add(a, v(u(n))+16))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	z = base.F64_ge(Q, ax) & base.F64_le(Q, ay)
e:
	if z == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch ab {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.G0 = f + 16
	return 1
c:
	return 0
b:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch ag {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		goto a
	}
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	af = Fn31840(m, F, ae)
	a = m.M
	e = af
	goto b
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < H {
		goto o
	}
	e = o + 4
	goto b
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < G) {
		e = q + 4
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	e = ac + G*24
	goto b
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	e = ad + H*24
	goto b
d:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if ar == -1 {
		goto p
	}
	az = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if base.F64_lt(az, aA) == 0 {
		goto a
	}
p:
	aC = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 8))) = aC
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+52)), 0, 4))) = as
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = aB
	goto a
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ao = Fn31840(m, F, an)
	a = m.M
	ap = Fn31859(m, h, e, ao, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap < 0 {
		goto a
	}
	goto d
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < N {
		goto q
	}
	O = o + 4
r:
	al = Fn31859(m, h, e, O, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if -1 < al {
		goto d
	}
	goto a
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < K {
		goto s
	}
	L = q + 4
t:
	ai = Fn31859(m, h, e, L, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if -1 < ai {
		goto d
	}
	goto a
s:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	L = ah + K*24
	goto t
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	O = ak + N*24
	goto r
}
func Fn33368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, X, s, aZ, Y, a0, Z, aa, ab, g, ac, h, t, a1, ad, a2 i
	var a3, a4, A, ae, a5, a6, B, af, ag, a7, a8, ah, ai, aj, k, l i
	var n, w, a9, ak, ba, bb, C, al, bc, bd, E, am, an, be, bf, F i
	var ao, ap, bg, bh, aq, ar, as, e, b, bi, bj, G, at, bk, bl, au i
	var av, aw, x, bm, bn, ax, ay, az, bo, aA, H, bp, aB, aC, aD, aE i
	var o, K, aF, L, N, O, P, Q, bq, y, r, br, aG, aH, R, aI i
	var aJ, aK, f, c, bs, bt, S, aL, bu, bv, aM, aN, aO, z, bw, bx i
	var aP, aQ, aR, by, aS, T, bz, aT, aU, aV, q i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP d
	var aW, U, bQ, bR, bS, bT, bU, V, bV, bW, aX, W, bX, bY, bZ, b0 d
	var b1 d
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch j
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx j
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 j
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de j
	_ = a2
	aY = m.G0
	X = aY - 32
	m.G0 = X
	s = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		q = s
		goto a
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
	e = l0 + 32
	b = l0 + 64
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(U, bQ) != 0 {
		goto m
	}
	if base.F64_gt(aW, U) == 0 {
		goto b
	}
	bi = *I(p.Add(a, u(e)))
	bj = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bj
	G = l0 + 56
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	at = l0 + 88
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(G))) = cz
	cA = *J(p.Add(a, v(u(e))+16))
	cB = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(e))+16)) = cB
	*J(p.Add(a, u(at))) = cy
	*I(p.Add(a, u(b))) = bi
	*J(p.Add(a, v(u(b))+16)) = cA
	bR = *D(p.Add(a, u(G)))
	bS = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bR, bS) == 0 {
		goto b
	}
	bk = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bl
	au = l0 + 24
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	av = l0 + 48
	aw = l0 + 56
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = cD
	cE = *J(p.Add(a, v(u(l0))+16))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cF
	*I(p.Add(a, u(e))) = bk
	*J(p.Add(a, u(aw))) = cC
	*J(p.Add(a, u(av))) = cE
f:
	aE = 0
	K = l0 + 96
	L = b
	O = aE
	Q = aE
	o = K
	aF = L
	N = O
	P = Q
n:
	if o == l1 {
		q = 1
		goto a
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 8)))
	if base.F64_gt(V, bV) == 0 {
		aJ = P
		goto g
	}
	cS = *J(p.Add(a, v(u(o))+16))
	bq = *I(p.Add(a, u(o)))
	y = N
o:
	r = l0 + y
	br = *I(p.Add(a, base.MemoryEA(m, v(u(r+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+96)), 0, 4))) = br
	aG = r + 80
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+112)), 0, 8))) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+120)), 0, 8))) = cU
	if y != -64 {
		goto p
	}
	R = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bq
	*J(p.Add(a, u(aG))) = cS
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8))) = V
	aI = P + 1
	if aI != 8 {
		aJ = aI
		goto g
	}
	q = base.B2i32(o+32 == l1)
a:
	m.G0 = X + 32
	return q
j:
	f = l0 + 32
	c = l1 + -32
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(W, bX) != 0 {
		goto r
	}
	if base.F64_gt(aX, W) == 0 {
		goto c
	}
	bs = *I(p.Add(a, u(f)))
	bt = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = bt
	S = l0 + 56
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	aL = l1 + -8
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(S))) = cW
	cX = *J(p.Add(a, v(u(f))+16))
	cY = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(f))+16)) = cY
	*J(p.Add(a, u(aL))) = cV
	*I(p.Add(a, u(c))) = bs
	*J(p.Add(a, v(u(c))+16)) = cX
	bY = *D(p.Add(a, u(S)))
	bZ = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bY, bZ) == 0 {
		goto c
	}
	bu = *I(p.Add(a, u(l0)))
	bv = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = bv
	aM = l0 + 24
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	aN = l0 + 48
	aO = l0 + 56
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(aM))) = c0
	c1 = *J(p.Add(a, v(u(l0))+16))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = c2
	*I(p.Add(a, u(f))) = bu
	*J(p.Add(a, u(aO))) = cZ
	*J(p.Add(a, u(aN))) = c1
h:
	q = s
	goto a
l:
	k = l0 + 32
	l = l0 + 64
	n = l0 + 96
	w = l1 + -32
	a9 = m.G0
	ak = a9 - 80
	m.G0 = ak
	Fn33361(m, l0, k, l, n, l2)
	a = m.M
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	if base.F64_gt(bI, bJ) == 0 {
		goto d
	}
	ba = *I(p.Add(a, u(n)))
	bb = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(n))) = bb
	C = l0 + 120
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	al = l1 + -8
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(C))) = cj
	ck = *J(p.Add(a, v(u(n))+16))
	cl = *J(p.Add(a, v(u(w))+16))
	*J(p.Add(a, v(u(n))+16)) = cl
	*J(p.Add(a, u(al))) = ci
	*I(p.Add(a, u(w))) = ba
	*J(p.Add(a, v(u(w))+16)) = ck
	bK = *D(p.Add(a, u(C)))
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	if base.F64_gt(bK, bL) == 0 {
		goto d
	}
	bc = *I(p.Add(a, u(l)))
	bd = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(l))) = bd
	E = l0 + 88
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	am = l0 + 112
	an = l0 + 120
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(E))) = cn
	co = *J(p.Add(a, v(u(l))+16))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, v(u(l))+16)) = cp
	*I(p.Add(a, u(n))) = bc
	*J(p.Add(a, u(an))) = cm
	*J(p.Add(a, u(am))) = co
	bM = *D(p.Add(a, u(E)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	if base.F64_gt(bM, bN) == 0 {
		goto d
	}
	be = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(k))) = bf
	F = l0 + 56
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ao = l0 + 80
	ap = l0 + 88
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(F))) = cr
	cs = *J(p.Add(a, v(u(k))+16))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, v(u(k))+16)) = ct
	*I(p.Add(a, u(l))) = be
	*J(p.Add(a, u(ap))) = cq
	*J(p.Add(a, u(ao))) = cs
	bO = *D(p.Add(a, u(F)))
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bO, bP) == 0 {
		goto d
	}
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = bh
	aq = l0 + 24
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + 48
	as = l0 + 56
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(aq))) = cv
	cw = *J(p.Add(a, v(u(l0))+16))
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cx
	*I(p.Add(a, u(k))) = bg
	*J(p.Add(a, u(as))) = cu
	*J(p.Add(a, u(ar))) = cw
d:
	m.G0 = ak + 80
	q = s
	goto a
k:
	g = l0 + 32
	ac = 64
	h = l0 + ac
	t = l1 + -32
	a1 = m.G0
	ad = a1 - ac
	m.G0 = ad
	a2 = Fn33360(m, l0, g, h, l2)
	a = m.M
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(bC, bD) == 0 {
		goto e
	}
	a3 = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(h))) = a4
	A = l0 + 88
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ae = l1 + -8
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(A))) = b7
	b8 = *J(p.Add(a, v(u(h))+16))
	b9 = *J(p.Add(a, v(u(t))+16))
	*J(p.Add(a, v(u(h))+16)) = b9
	*J(p.Add(a, u(ae))) = b6
	*I(p.Add(a, u(t))) = a3
	*J(p.Add(a, v(u(t))+16)) = b8
	bE = *D(p.Add(a, u(A)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(bE, bF) == 0 {
		goto e
	}
	a5 = *I(p.Add(a, u(g)))
	a6 = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(g))) = a6
	B = l0 + 56
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	af = l0 + 80
	ag = l0 + 88
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(B))) = cb
	cc = *J(p.Add(a, v(u(g))+16))
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, v(u(g))+16)) = cd
	*I(p.Add(a, u(h))) = a5
	*J(p.Add(a, u(ag))) = ca
	*J(p.Add(a, u(af))) = cc
	bG = *D(p.Add(a, u(B)))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bG, bH) == 0 {
		goto e
	}
	a7 = *I(p.Add(a, u(l0)))
	a8 = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = a8
	ah = l0 + 24
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 48
	aj = l0 + 56
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(ah))) = cf
	cg = *J(p.Add(a, v(u(l0))+16))
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ch
	*I(p.Add(a, u(g))) = a7
	*J(p.Add(a, u(aj))) = ce
	*J(p.Add(a, u(ai))) = cg
e:
	m.G0 = ad + 64
	q = s
	goto a
i:
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bA, bB) == 0 {
		q = s
		goto a
	}
	aZ = *I(p.Add(a, u(l0)))
	Y = l1 + -32
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(l0))) = a0
	Z = l0 + 24
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = l1 + -16
	ab = l1 + -8
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(Z))) = b3
	b4 = *J(p.Add(a, v(u(l0))+16))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b5
	*I(p.Add(a, u(Y))) = aZ
	*J(p.Add(a, u(ab))) = b2
	*J(p.Add(a, u(aa))) = b4
	q = s
	goto a
b:
	goto f
m:
	x = l0 + 16
	if base.F64_gt(aW, U) != 0 {
		bm = *I(p.Add(a, u(l0)))
		bn = *I(p.Add(a, u(b)))
		*I(p.Add(a, u(l0))) = bn
		ax = l0 + 24
		cG = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		ay = l0 + 88
		cH = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ax))) = cH
		cI = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		cJ = *J(p.Add(a, v(u(b))+16))
		*J(p.Add(a, u(x))) = cJ
		*J(p.Add(a, u(ay))) = cG
		*I(p.Add(a, u(b))) = bm
		*J(p.Add(a, v(u(b))+16)) = cI
		goto f
	}
	az = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bo
	aA = l0 + 24
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	H = l0 + 56
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(aA))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	cN = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, u(x))) = cN
	*J(p.Add(a, u(H))) = cK
	*I(p.Add(a, u(e))) = az
	*J(p.Add(a, v(u(e))+16)) = cM
	bT = *D(p.Add(a, v(u(b))+24))
	bU = *D(p.Add(a, u(H)))
	if base.F64_gt(bT, bU) == 0 {
		goto b
	}
	bp = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bp
	aB = l0 + 48
	aC = l0 + 56
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 88
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cR = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(aB))) = cR
	*J(p.Add(a, v(u(b))+16)) = cQ
	*J(p.Add(a, u(aD))) = cO
	*I(p.Add(a, u(b))) = az
	goto b
g:
	aK = 32
	K = o + aK
	L = o
	O = N + aK
	Q = aJ
	o = K
	aF = L
	N = O
	P = Q
	goto n
s:
	R = l0 + aH + 96
	goto q
p:
	aH = y + -32
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8)))
	if base.F64_gt(V, bW) != 0 {
		y = aH
		goto o
	}
	goto s
c:
	goto h
r:
	z = l0 + 16
	if base.F64_gt(aX, W) != 0 {
		bw = *I(p.Add(a, u(l0)))
		bx = *I(p.Add(a, u(c)))
		*I(p.Add(a, u(l0))) = bx
		aP = l0 + 24
		c3 = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
		aQ = l1 + -8
		c4 = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
		*J(p.Add(a, u(aP))) = c4
		c5 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		c6 = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, u(z))) = c6
		*J(p.Add(a, u(aQ))) = c3
		*I(p.Add(a, u(c))) = bw
		*J(p.Add(a, v(u(c))+16)) = c5
		goto h
	}
	aR = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = by
	aS = l0 + 24
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	T = l0 + 56
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(aS))) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	da = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, u(z))) = da
	*J(p.Add(a, u(T))) = c7
	*I(p.Add(a, u(f))) = aR
	*J(p.Add(a, v(u(f))+16)) = c9
	b0 = *D(p.Add(a, v(u(c))+24))
	b1 = *D(p.Add(a, u(T)))
	if base.F64_gt(b0, b1) == 0 {
		goto c
	}
	bz = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = bz
	aT = l0 + 48
	aU = l0 + 56
	db = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	aV = l1 + -8
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aU))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	de = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(aT))) = de
	*J(p.Add(a, v(u(c))+16)) = dd
	*J(p.Add(a, u(aV))) = db
	*I(p.Add(a, u(c))) = aR
	goto c
}
func Fn33820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, g, b, s, c, t, A, w, U, x, V, l, W, X, y, C i
	var Y, n, Z, aa, ab, h, ac, E, k, F, o, G, ad, e, ae, H i
	var z, K, q, r, af, L, ag, N, ah, ai, aj, f, ak, O, al, P i
	var am, an, Q, ao, R, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, S, aC, aD, aE, aF, aG d
	var aH j
	T = m.G0
	g = T - 16
	m.G0 = g
	s = l1
	t = l2
	w = l3
	b = s
	c = t
	A = w
e:
	if A&1 == 0 {
		goto f
	}
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_lt(ax, ay) != 0 {
		s = c
		t = b
		w = 0
		b = s
		c = t
		A = w
		goto e
	}
f:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if U != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	x = 16
	V = m.G0
	l = V - x
	m.G0 = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(W)
	X = Fn29584(m, l+8, b+x)
	a = m.M
	m.G0 = l + x
	if X == 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	y = 16
	C = 8
	Y = m.G0
	n = Y - y
	m.G0 = n
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.F64_convert_i32_s(Z)
	aa = Fn29584(m, c+y, n+C)
	a = m.M
	m.G0 = n + y
	if aa == 0 {
		goto a
	}
g:
	ab = *I(p.Add(a, v(u(l0))+12))
	h = Fn30573(m, ab, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	E = 8
	k = h + E
	F = 32
	o = b + F
	G = 0
	ad = m.G0
	e = ad - F
	m.G0 = e
	az = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(e))+16)) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8)))
	*D(p.Add(a, v(u(e))+8)) = aB
	ae = Fn32949(m, e+24, e+16, e+E)
	a = m.M
	if ae == G {
		H = G
		goto h
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	aC = *D(p.Add(a, v(u(o))+16))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	H = base.F64_ge(S, aC) & base.F64_le(S, aD)
h:
	m.G0 = e + 32
	if H == 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch af {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.G0 = g + 16
	return 1
c:
	return 0
b:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch ak {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		goto a
	}
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aj = Fn33797(m, K, ai)
	a = m.M
	f = aj
	goto b
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < N {
		goto o
	}
	f = q + 4
	goto b
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < L) {
		f = r + 4
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	f = ag + L*24
	goto b
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	f = ah + N*24
	goto b
d:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if av == -1 {
		goto p
	}
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if base.F64_lt(aE, aF) == 0 {
		goto a
	}
p:
	aH = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+44)), 0, 8))) = aH
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+52)), 0, 4))) = aw
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aG
	goto a
n:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	as = Fn33797(m, K, ar)
	a = m.M
	at = Fn33828(m, k, f, as, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if at < 0 {
		goto a
	}
	goto d
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < Q {
		goto q
	}
	R = q + 4
r:
	ap = Fn33828(m, k, f, R, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if -1 < ap {
		goto d
	}
	goto a
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < O {
		goto s
	}
	P = r + 4
t:
	am = Fn33828(m, k, f, P, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if -1 < am {
		goto d
	}
	goto a
s:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	P = al + O*24
	goto t
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	R = ao + Q*24
	goto r
}
func Fn37859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, d, c, h, r, g, s, t, w, x, f, y, z, A, C i
	var D, E, F, G, e, H, j, J, K, L, N, O, P, Q, R, S i
	var k, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, l, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, n i
	o = 0
	q = m.G0
	d = q - 32
	m.G0 = d
	c = Fn29445(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*B(p.Add(a, v(u(c))+9)) = b(o)
	h = Fn30694(m, l0, l1, d+19)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if h < 1 {
		goto g
	}
	g = *I(p.Add(a, v(u(c))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s != 70 {
		goto h
	}
	t = 1
	*B(p.Add(a, v(u(c))+9)) = b(t)
	e = g
a:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	j = H + -48
	if 22 < u(j) {
		goto d
	}
	if i(1)<<(uint(j)%32)&4194307 == 0 {
		goto d
	}
	J = 1
	*B(p.Add(a, v(u(c))+9)) = b(J)
e:
	N = i(*B(p.Add(a, v(u(c))+9)))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(c))+12))
	P = Fn37986(m, O, c)
	a = m.M
	if P != 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(c))+12))
	R = Fn37987(m, Q, c)
	a = m.M
	if R == 0 {
		goto b
	}
i:
	if h != 0 {
		goto j
	}
	S = *I(p.Add(a, v(u(c))+12))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 1))))
	if k == 70 {
		goto k
	}
	if k != 48 {
		goto l
	}
k:
	T = 1
	*B(p.Add(a, v(u(c))+9)) = b(T)
m:
	W = *I(p.Add(a, v(u(c))+12))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 7, 1))))
	if X != 70 {
		goto n
	}
	Y = 1
	*B(p.Add(a, v(u(c))+9)) = b(Y)
b:
	ap = i(*B(p.Add(a, v(u(c))+9)))
	if ap != 0 {
		n = 0
		goto o
	}
	aq = *I(p.Add(a, v(u(c))+12))
	ar = Fn37966(m, aq, c)
	a = m.M
	n = ar
o:
	m.G0 = d + 32
	return n
g:
	f = *I(p.Add(a, v(u(c))+12))
	if h != 0 {
		goto p
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if y != 70 {
		goto q
	}
	z = 1
	*B(p.Add(a, v(u(c))+9)) = b(z)
	e = f
	goto a
c:
	return 0
h:
	w = i(*B(p.Add(a, u(c))))
	if 245 < u((w+-58)&255) {
		e = g
		goto a
	}
	x = 48
	*B(p.Add(a, u(c))) = b(x)
	e = g
	goto a
p:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if D != 70 {
		goto r
	}
	E = 1
	*B(p.Add(a, v(u(c))+9)) = b(E)
	e = f
	goto a
q:
	A = i(*B(p.Add(a, v(u(c))+1)))
	if 245 < u((A+-58)&255) {
		e = f
		goto a
	}
	C = 48
	*B(p.Add(a, v(u(c))+1)) = b(C)
	e = f
	goto a
r:
	F = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((F+-58)&255) {
		e = f
		goto a
	}
	G = 48
	*B(p.Add(a, v(u(c))+2)) = b(G)
	e = f
	goto a
d:
	K = i(*B(p.Add(a, v(u(c))+8)))
	if 247 < u((K+-58)&255) {
		goto e
	}
	L = 50
	*B(p.Add(a, v(u(c))+8)) = b(L)
	goto e
j:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(ab)
	*I(p.Add(a, v(u(d))+20)) = l1
	*I(p.Add(a, v(u(d))+24)) = d + 19
	Fn37914(m, d+20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 29, 1))))
	if ad != 1 {
		goto f
	}
	ae = *I(p.Add(a, v(u(c))+12))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 6, 1))))
	if l == 70 {
		goto s
	}
	if l != 48 {
		goto t
	}
s:
	af = 1
	*B(p.Add(a, v(u(c))+9)) = b(af)
f:
	Fn37914(m, d+20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 1))))
	if aj != 1 {
		goto b
	}
	ak = *I(p.Add(a, v(u(c))+12))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 7, 1))))
	if al != 70 {
		goto u
	}
	am = 1
	*B(p.Add(a, v(u(c))+9)) = b(am)
	goto b
l:
	U = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((U+-58)&255) {
		goto v
	}
	V = 49
	*B(p.Add(a, v(u(c))+6)) = b(V)
v:
	goto m
n:
	Z = i(*B(p.Add(a, v(u(c))+7)))
	if 245 < u((Z+-58)&255) {
		goto b
	}
	aa = 48
	*B(p.Add(a, v(u(c))+7)) = b(aa)
	goto b
t:
	ag = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((ag+-58)&255) {
		goto w
	}
	ah = 49
	*B(p.Add(a, v(u(c))+6)) = b(ah)
w:
	goto f
u:
	an = i(*B(p.Add(a, v(u(c))+7)))
	if 245 < u((an+-58)&255) {
		goto b
	}
	ao = 48
	*B(p.Add(a, v(u(c))+7)) = b(ao)
	goto b
}
func Fn38246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, d, n, o, e, q, r, f, g, s, t, h, w, x i
	var j, k, y, z i
	l = m.G0
	b = l - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if c < d {
		goto b
	}
	if c != d {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if n < o {
		goto b
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < c {
		goto e
	}
	if e != c {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if r <= q {
		goto a
	}
e:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	f = *I(p.Add(a, v(u(l1))+104))
	g = *I(p.Add(a, v(u(l0))+104))
	if f < g {
		goto f
	}
	if f != g {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if t <= s {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if h < c {
		goto g
	}
	if h != c {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if x <= w {
		goto c
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
c:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	j = *I(p.Add(a, v(u(l2))+104))
	k = *I(p.Add(a, v(u(l1))+104))
	if j < k {
		goto h
	}
	if j != k {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if z <= y {
		goto a
	}
h:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn38559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, d, n, o, e, q, r, f, g, s, t, h, w, x i
	var j, k, y, z i
	l = m.G0
	b = l - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if c < d {
		goto b
	}
	if c != d {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if n < o {
		goto b
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < c {
		goto e
	}
	if e != c {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if r <= q {
		goto a
	}
e:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	f = *I(p.Add(a, v(u(l1))+104))
	g = *I(p.Add(a, v(u(l0))+104))
	if f < g {
		goto f
	}
	if f != g {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if t <= s {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if h < c {
		goto g
	}
	if h != c {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if x <= w {
		goto c
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
c:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	j = *I(p.Add(a, v(u(l2))+104))
	k = *I(p.Add(a, v(u(l1))+104))
	if j < k {
		goto h
	}
	if j != k {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if z <= y {
		goto a
	}
h:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
}
func Fn39738(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var b, g, h, k, l, n, o, q, r, s, t, w, x, y, z, c i
	var A, B, C, D, E, F, G, H, J, K, L, N, O, P, Q, e i
	var R, S, T, U, f, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq d
	var ar, as, at j
	_, _, _, _, _, _, _, _, _, _ = ad, ae, af, ag, ah, aj, ak, am, an, ao
	b = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch k {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	f = Fn9036(m, 20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn30681(m, f, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	Fn9040(m, f, 10755152, 16196)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9040(m, c, 10755152, 16196)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9040(m, e, 10755152, 16196)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = Fn39743(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return aq
c:
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	e = Fn9036(m, 20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn30681(m, e, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
	goto f
b:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	switch q + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto g
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	default:
	}
	c = Fn9036(m, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn30681(m, c, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto v
	}
	goto e
a:
	return d(0)
t:
	ai = Fn39740(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return ai
s:
	ah = Fn39739(m, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ag = Fn39739(m, l1, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = Fn39739(m, l1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ae = Fn39739(m, l1, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ad = Fn39739(m, l1, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
m:
	ap = Fn39742(m, l1, l0+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return ap
l:
	ao = Fn39739(m, l1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = Fn39739(m, l1, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	am = Fn39739(m, l1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	al = Fn39741(m, l1, l0+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return al
i:
	ak = Fn39739(m, l1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aj = Fn39739(m, l1, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	T = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
d:
	X = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn39762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, f, x, y, z, c, A, C, E, F, n, l, g, G, e i
	var H, K, L, N, O, P, Q, R, S, T, o, U, V, W, X, Y i
	var Z, aa, ab, q, ac, ad, ae, af, ag i
	var ah, r, s, ai, aj, h, ak, al, am d
	var k, t, an, ao j
	_ = O
	w = m.G0
	b = w - 80
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if x != 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 33, 1))))
	if y != 0 {
		goto c
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 34, 1))))
	if z != 0 {
		goto c
	}
	ah = *D(p.Add(a, v(u(f))+24))
	if base.F64_lt(ah, d(0)) != 0 {
		goto c
	}
	c = Fn30554(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	m.T0[E].(func(*base.Module, i))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 4708583521799411664
	*J(p.Add(a, v(u(b))+8)) = 4708606483430899712
	k = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = k
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = k
	*J(p.Add(a, v(u(b))+64)) = k
	n = 10841392
	*I(p.Add(a, v(u(b))+32)) = n
	*I(p.Add(a, v(u(b))+56)) = n
	l = 32
	g = b + l
	G = m.G0
	e = G - l
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = t
	*J(p.Add(a, v(u(e))+16)) = t
	*I(p.Add(a, v(u(e))+8)) = 10841392
	Fn32869(m, l1, e+8)
	a = m.M
	r = *D(p.Add(a, v(u(e))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = r
	s = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(g))+32)) = s
	*D(p.Add(a, v(u(g))+16)) = r
	*D(p.Add(a, v(u(g))+8)) = s
	m.G0 = e + l
	ai = *D(p.Add(a, v(u(b))+40))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	h = base.F64_abs(aj)
	*D(p.Add(a, v(u(b))+40)) = base.F64_sub(ai, h)
	ak = *D(p.Add(a, v(u(b))+48))
	*D(p.Add(a, v(u(b))+48)) = base.F64_sub(ak, h)
	al = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+64)) = base.F64_add(h, al)
	am = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, v(u(b))+72)) = base.F64_add(h, am)
	Fn39845(m, l1, c, l0+16, l0+56, b+8, b+31)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = 10889400
	K = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+36)) = K
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, c, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = Fn9012(m, 44)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn30508(m, o, S)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	m.T0[af].(func(*base.Module, i))(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 80
	return V
c:
	q = Fn9036(m, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10889380
	Fn9040(m, q, 10755200, 3542)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
d:
	X = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, o, 44)
	a = m.M
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto b
}
func Fn40126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, h, C, g, b, aj, y, ak, n, al, am, z, E, an, o, ao i
	var ap, aq, c, ar, F, l, G, q, H, as, e, at, K, f, A, r i
	var s, au, av, aw, ax, ay, az, aA, aB, aC, L, aD, k, aE, aF, aG i
	var N, O, P, Q, t, R, S, T, aH, aI, U, V, W, X, w, Y i
	var Z, aa, aJ, ab, ac, aK, ad, ae, x, af, aL, ag, aM, aN i
	var aO, aP, aQ, aR, aS, ah, aT, aU, aV, aW, aX d
	var aY j
	ai = m.G0
	h = ai - 16
	m.G0 = h
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	C = base.F64_lt(aO, aP)
	if C != 0 {
		goto f
	}
	g = l2
g:
	if C != 0 {
		goto h
	}
	b = l1
i:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if aj != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 0
	y = 16
	ak = m.G0
	n = ak - y
	m.G0 = n
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.F64_convert_i32_s(al)
	am = Fn29584(m, n+8, b+y)
	a = m.M
	m.G0 = n + y
	if am == 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+8)) = 0
	z = 16
	E = 8
	an = m.G0
	o = an - z
	m.G0 = o
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h+E)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.F64_convert_i32_s(ao)
	ap = Fn29584(m, g+z, o+E)
	a = m.M
	m.G0 = o + z
	if ap == 0 {
		goto a
	}
j:
	aq = *I(p.Add(a, v(u(l0))+12))
	c = Fn30573(m, aq, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	F = 8
	l = c + F
	G = 32
	q = b + G
	H = 0
	as = m.G0
	e = as - G
	m.G0 = e
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, v(u(e))+16)) = aR
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
	*D(p.Add(a, v(u(e))+8)) = aS
	at = Fn32949(m, e+24, e+16, e+F)
	a = m.M
	if at == H {
		K = H
		goto k
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	aT = *D(p.Add(a, v(u(q))+16))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	K = base.F64_ge(ah, aT) & base.F64_le(ah, aU)
k:
	m.G0 = e + 32
	if K == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch au {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	m.G0 = h + 16
	return
f:
	g = l1
	goto g
h:
	b = l2
	goto i
c:
	return
b:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if aM == -1 {
		goto o
	}
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if base.F64_lt(aV, aW) == 0 {
		goto a
	}
o:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = aY
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aN
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = aX
	goto a
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	k = L + aD*24
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch aE {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		goto a
	}
m:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aB = Fn40264(m, c, az+aA*28, b, s, r, A, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if aB != 0 {
		goto b
	}
	goto a
l:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ax = Fn40264(m, c, av+aw*28, b, s, r, A, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	if ax != 0 {
		goto b
	}
	goto a
r:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ab = L + aJ*24
	ac = Fn40266(m, l, ab, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if ac != 0 {
		ag = ac
		goto s
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if ad == ae {
		goto b
	}
	x = ad + 24
t:
	if x == ae {
		goto b
	}
	af = Fn40266(m, x, ab, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if af == 0 {
		x = x + 24
		goto t
	}
	ag = af
s:
	if ag < 0 {
		goto a
	}
	goto b
q:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	U = aH + aI*28
	V = Fn40278(m, l, U, f)
	a = m.M
	if V != 0 {
		Z = V
		goto u
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if W == X {
		goto d
	}
	w = W + 24
v:
	if w == X {
		goto d
	}
	Y = Fn40278(m, w, U, f)
	a = m.M
	if Y == 0 {
		w = w + 24
		goto v
	}
	Z = Y
u:
	aa = Z
w:
	if -1 < aa {
		goto b
	}
	goto a
p:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = aF + aG*28
	O = Fn40278(m, l, N, f)
	a = m.M
	if O != 0 {
		S = O
		goto x
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if P == Q {
		goto e
	}
	t = P + 24
y:
	if t == Q {
		goto e
	}
	R = Fn40278(m, t, N, f)
	a = m.M
	if R == 0 {
		t = t + 24
		goto y
	}
	S = R
x:
	T = S
z:
	if -1 < T {
		goto b
	}
	goto a
e:
	T = 0
	goto z
d:
	aa = 0
	goto w
}
func Fn40461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, P, c, w, x, g, Q, R, y, z, A, S, T, e, f, U i
	var V, W, n, k, X, C, Y, l, o, q, r, s, t, E, Z, aa i
	var ab, F, G, ac, ad, H, K, ae, L, N, O i
	var af, ag, ah, ai, aj, ak d
	var al, am, an, ao j
	h = 0
	P = m.G0
	c = P - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*J(p.Add(a, u(l0))) = 0
	w = l2 - l1
	x = 24
	g = base.I32_div_s(w, x)
	if w < x {
		L = h
		N = h
		O = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	*J(p.Add(a, v(u(c))+100)) = 0
	Q = Fn40636(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = g
	y = 0
	*I(p.Add(a, v(u(c))+56)) = y
	*I(p.Add(a, v(u(c))+108)) = g
	*I(p.Add(a, v(u(c))+100)) = Q
	*I(p.Add(a, v(u(c))+60)) = c + 100
	z = c + 56
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == y {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, A, S*24)
	a = m.M
d:
	T = 0
	*B(p.Add(a, v(u(c))+89)) = b(T)
	e = l1
e:
	if e == l2 {
		goto f
	}
	f = c + 56
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 33, 1))))
	if U != 0 {
		goto g
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(f))) = af
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(f))+8)) = ag
	ah = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, v(u(f))+16)) = ah
	V = 1
	*B(p.Add(a, v(u(f))+33)) = b(V)
	ai = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(f))+24)) = ai
h:
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*I(p.Add(a, v(u(c))+24)) = e
	*D(p.Add(a, v(u(c))+16)) = ak
	*D(p.Add(a, v(u(c))+8)) = aj
	W = *I(p.Add(a, v(u(c))+100))
	n = *I(p.Add(a, v(u(c))+104))
	k = W + n*24
	X = *I(p.Add(a, v(u(c))+108))
	if n == X {
		goto i
	}
	al = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = al
	C = 16
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+C)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = an
	*I(p.Add(a, v(u(c))+104)) = n + 1
j:
	e = e + 24
	goto e
b:
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, v(u(l0))+8)) = O
	m.G0 = c + 112
	return l0
c:
	ad = *I(p.Add(a, v(u(c))+40))
	H = c + 100
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if K == 0 {
		goto k
	}
	ae = *I(p.Add(a, u(H)))
	Fn9018(m, ae, K*24)
	a = m.M
k:
	L = g
	N = s
	O = ad
	goto b
a:
	ab = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = c + 100
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto l
	}
	ac = *I(p.Add(a, u(F)))
	Fn9018(m, ac, G*24)
	a = m.M
l:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	return 0
f:
	o = 8
	r = 1
	t = 0
	l = o
	q = r
	s = t
m:
	if u(g) <= u(l) {
		goto n
	}
	o = l << 3
	r = l
	t = s + 1
	l = o
	q = r
	s = t
	goto m
g:
	Fn32292(m, f, e)
	a = m.M
	goto h
i:
	Fn40639(m, c+48, c+100, k, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
n:
	*I(p.Add(a, v(u(c))+48)) = q
	*I(p.Add(a, v(u(c))+52)) = i(u(q) >> 2)
	E = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+4)) = E
	Z = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, u(c))) = E + Z*24
	Fn40640(m, c+8, c+4, c, c+56, g, c+48, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn41052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, h, k, l, t, w, x, y, z, A, c i
	var B, C, D, E, F, e, G, H, K, L, N, O, P, Q, R, S i
	var d, T, U, V, W, X, f, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, g, al, am, an i
	var ao, ap, aq, ar, as, at j
	_, _, _, _ = H, Z, aj, am
	n = m.G0
	b = n - 48
	m.G0 = b
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	l = base.I32_div_s(h-k, i(24))
	if u(r) <= u(l) {
		goto e
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < u(l) {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, b+12, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		g = c
		goto b
	}
	F = *I(p.Add(a, u(l1)))
	e = F
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if e != G {
		goto g
	}
	H = Fn30377(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		g = c
		goto b
	}
h:
	m.G0 = b + 48
	return l2
b:
	al = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn30377(m, g)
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
a:
	return 0
e:
	d = Fn30374(m, b+12, k, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn30375(m, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = X
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != Y {
		goto j
	}
	Z = Fn30377(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto h
g:
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+4))
	O = Fn30376(m, L, N, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		g = c
		goto b
	}
	if O == 0 {
		goto k
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841392
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, l2, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		g = c
		goto b
	}
k:
	e = e + 24
	goto f
c:
	ai = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn30377(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		g = d
		goto b
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
j:
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, v(u(d))+4))
	ad = Fn30376(m, ab, ac, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == 0 {
		goto l
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841392
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, l2, b+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
l:
	f = f + 24
	goto i
}
func Fn41136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, E, F, G, o, q, r, H, K, L, N, O, P, c i
	var Q, R, S, T, s, g, U, d, V, W, X, Y, t, Z, h, w i
	var aa, x, ab, ac, ad, e, ae, af, ag, ah, y, k, ai, f, aj, ak i
	var al, am, z, an, l, A, ao, B, ap, aq, ar, as, at, au, n, av i
	var aw, ax i
	var ay, az, aA, aB, aC, aD j
	_, _, _, _ = W, ak, at, aw
	C = m.G0
	b = C - 48
	m.G0 = b
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, u(l1)))
	r = base.I32_div_s(o-q, i(24))
	if u(F) <= u(r) {
		goto e
	}
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 44, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u(L) < u(r) {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn29796(m, b+12, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	T = m.G0
	s = 16
	g = T - s
	m.G0 = g
	Fn29801(m, R, S, g+15)
	a = m.M
	m.G0 = g + s
	U = *I(p.Add(a, u(l1)))
	d = U
f:
	V = *I(p.Add(a, v(u(l1))+4))
	if d != V {
		goto g
	}
	W = Fn29799(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		n = c
		goto b
	}
h:
	m.G0 = b + 48
	return l2
b:
	av = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn29799(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
a:
	return 0
e:
	e = Fn29796(m, b+12, q, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ah = m.G0
	y = 16
	k = ah - y
	m.G0 = k
	Fn29801(m, af, ag, k+15)
	a = m.M
	m.G0 = k + y
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = ai
i:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != aj {
		goto j
	}
	ak = Fn29799(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto h
g:
	Y = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+4))
	Z = m.G0
	h = Z - 16
	m.G0 = h
	w = Fn29802(m, Y, t, d, h+15)
	a = m.M
	if w != t {
		goto k
	}
	x = 0
l:
	m.G0 = h + 16
	if x == 0 {
		goto m
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841320
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	m.T0[ac].(func(*base.Module, i, i))(m, l2, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		n = c
		goto b
	}
m:
	d = d + 24
	goto f
k:
	aa = Fn29593(m, d, w)
	a = m.M
	x = aa ^ 1
	goto l
c:
	as = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn29799(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		n = e
		goto b
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
j:
	am = *I(p.Add(a, u(e)))
	z = *I(p.Add(a, v(u(e))+4))
	an = m.G0
	l = an - 16
	m.G0 = l
	A = Fn29802(m, am, z, f, l+15)
	a = m.M
	if A != z {
		goto n
	}
	B = 0
o:
	m.G0 = l + 16
	if B == 0 {
		goto p
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841320
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 28, 4)))
	m.T0[aq].(func(*base.Module, i, i))(m, l2, b+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
p:
	f = f + 24
	goto i
n:
	ao = Fn29593(m, f, A)
	a = m.M
	B = ao ^ 1
	goto o
}
func Fn41568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, c, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, d, ad, ae, af i
	var ag, e, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as j
	_, _, _, _, _, _, _, _, _, _, _, _ = r, t, x, z, B, D, P, T, V, X, Z, ab
	b = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	e = Fn9036(m, 20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn30681(m, e, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	Fn9040(m, e, 10755152, 16196)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9040(m, c, 10755152, 16196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9040(m, d, 10755152, 16196)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = Fn41571(m, l0, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
c:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	switch N + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	d = Fn9036(m, 20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn30681(m, d, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto o
	}
	goto f
b:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch o + -1 {
	case 0:
		goto p
	case 1:
		goto g
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	default:
	}
	c = Fn9036(m, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn30681(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto v
	}
	goto e
a:
	return 0
t:
	D = Fn41569(m, l1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	B = Fn41569(m, l1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	z = Fn41569(m, l1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	x = Fn41569(m, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	t = Fn41569(m, l1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r = Fn41569(m, l1, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	H = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
m:
	ab = Fn41569(m, l1, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = Fn41569(m, l1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = Fn41569(m, l1, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = Fn41569(m, l1, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = Fn41569(m, l1, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = Fn41570(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
h:
	P = Fn41569(m, l1, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	af = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
d:
	aj = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn42357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, c, A, B, C, E, F, G, H, K, L, N, e, O, P i
	var Q, R, T, U, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, af i
	var g, ag, ah, ai, aj, ak, n, x, o i
	var al, am, an, ao, ap, aq, ar j
	var as, h, q, r, k, s, t, l, at, au, w, av, y d
	_, _, _, _ = ad, ae, aj, ak
	z = m.G0
	b = z - 48
	m.G0 = b
	c = Fn9646(m, b+8, 387857)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn42364(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = B
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto c
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
c:
	e = Fn9646(m, b+8, 387844)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn42364(m, l0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = P
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto e
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
e:
	Z = *I(p.Add(a, v(u(l2))+32))
	if u(Z) < 4 {
		goto f
	}
	f = Fn41819(m, b+8, -47)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 330712482498
	*I(p.Add(a, v(u(b))+36)) = 563319
	*I(p.Add(a, v(u(b))+32)) = 241977
	Fn41820(m, f, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto i
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
a:
	return
d:
	R = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto j
	}
	U = *I(p.Add(a, u(e)))
	V = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
f:
	af = *I(p.Add(a, v(u(l2))+36))
	if u(af) < 4 {
		goto k
	}
	g = Fn41819(m, b+8, -47)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 330712482501
	*I(p.Add(a, v(u(b))+36)) = 563319
	*I(p.Add(a, v(u(b))+32)) = 241977
	Fn41820(m, g, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	goto h
g:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	ad = Fn8971(m, f+8)
	a = m.M
	ae = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
k:
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_eq(as, d(0)) != 0 {
		goto m
	}
	n = b + 8
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	q = base.F64_mul(h, h)
	r = base.F64_mul(h, q)
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = base.F64_mul(r, d(0.016415012942191543))
	*D(p.Add(a, v(u(n))+8)) = base.F64_add(base.F64_mul(r, d(0.0664021164021164)), base.F64_mul(q, d(0.06388888888888888)))
	*D(p.Add(a, u(n))) = base.F64_add(base.F64_mul(r, d(0.10257936507936508)), base.F64_add(base.F64_mul(q, d(0.17222222222222222)), base.F64_mul(h, d(0.3333333333333333))))
	x = 24
	o = 16
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+x)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ar
	*J(p.Add(a, v(u(b))+8)) = 4607182418800017408
	k = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	if base.F64_ge(s, d(1e-07)) == 0 {
		goto n
	}
	t = d(1)
	l = base.F64_mul(s, k)
	at = Fn9283(m, base.F64_div(base.F64_sub(t, l), base.F64_add(l, t)))
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	w = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), s), at), base.F64_div(k, base.F64_sub(t, base.F64_mul(l, l)))), au)
o:
	*D(p.Add(a, u(l2))) = w
	av = *D(p.Add(a, u(l1)))
	y = base.F64_mul(base.F64_sqrt(base.F64_mul(w, d(0.5))), av)
	*D(p.Add(a, u(l1))) = y
	*D(p.Add(a, v(u(l1))+8)) = base.F64_div(d(1), y)
m:
	m.G0 = b + 48
	return
l:
	ai = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	aj = Fn8971(m, g+8)
	a = m.M
	ak = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
n:
	w = base.F64_add(k, k)
	goto o
}
func Fn45031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, F, b, G, n, o, c, H, q, K, L, N, O, P, r, s i
	var Q, t, w, x, g, R, T, U, V, h, W, X, y, Y, Z, e i
	var aa, k, ab, f, ac, z, ad, A, ae, C, af, ag, D, E, ah, ai i
	var aj, ak, al, am, an, ao, ap, l, aq, ar, as, at, au, av i
	var aw, ax, ay j
	_, _, _ = aa, ac, aj
	d = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if n < d {
		goto f
	}
	o = n
g:
	if o == 0 {
		goto d
	}
	c = Fn9646(m, b, 807329)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		l = d
		goto a
	}
	q = l1 + 8
	Fn45004(m, b+32, q, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if r != 0 {
		g = r
		goto e
	}
	s = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if t < s {
		goto i
	}
	w = t
j:
	if w == 32 {
		g = s
		goto e
	}
	x = 3
	*I(p.Add(a, v(u(b))+32)) = x
	g = x
e:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < R {
		h = g
		goto k
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
	V = *I(p.Add(a, v(u(b))+32))
	h = V
k:
	if h == 0 {
		goto l
	}
	W = *I(p.Add(a, v(u(l1))+8))
	X = i(*S(p.Add(a, v(u(l1))+19)))
	if X < 0 {
		goto m
	}
	y = q
n:
	Fn44998(m, h, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < at {
		goto d
	}
	au = *I(p.Add(a, v(u(b))+36))
	av = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, au, av&2147483647)
	a = m.M
d:
	m.G0 = b + 48
	return
f:
	o = G
	goto g
a:
	aq = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if -1 < base.I32_extend8_s(l) {
		goto o
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, ar, as&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	return
h:
	L = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < N {
		goto p
	}
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	l = d
	goto a
i:
	w = Q
	goto j
b:
	al = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < am {
		goto q
	}
	an = *I(p.Add(a, v(u(b))+36))
	ao = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, an, ao&2147483647)
	a = m.M
q:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	l = ap
	goto a
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	aa = base.B2i32(e < 0)
	if e < 0 {
		goto r
	}
	k = e
s:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto t
	}
	z = l1 + 20
u:
	ad = *I(p.Add(a, v(u(l1))+24))
	if f < 0 {
		goto v
	}
	A = f
w:
	ae = *I(p.Add(a, v(u(b))+36))
	if e < 0 {
		goto x
	}
	C = b + 36
y:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if ag < 0 {
		goto z
	}
	D = l1 + 32
A:
	E = 0
	ah = Fn52392(m, z, A, b, C, k, 5, D, E, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto c
	}
	aj = Fn43963(m, l0, b, 32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
m:
	y = W
	goto n
r:
	k = Z
	goto s
t:
	z = ab
	goto u
v:
	A = ad
	goto w
x:
	C = ae
	goto y
z:
	D = af
	goto A
}
func Fn45335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, f, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, d, P, Q, R, T, e i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq, ar j
	h = m.G0
	c = h - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(f)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+s<<(uint(f)%32))), 0, 4)))
	w = *I(p.Add(a, u(l0)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if x < 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = y
	an = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = an
c:
	D = Fn45981(m, w, t, c+32, 15060140)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < L {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+32))
	O = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, N, O&2147483647)
	a = m.M
e:
	if D == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = *I(p.Add(a, u(l1)))
	e = R + T*12
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if U < 0 {
		goto g
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = V
	ap = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+8)) = ap
h:
	Fn45987(m, c+20, P, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto j
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
j:
	ar = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(d))) = ar
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ah
	g = 0
	*B(p.Add(a, v(u(c))+31)) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	ai = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, v(u(c))+8))
	ak = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(am)
f:
	m.G0 = c + 48
	return
b:
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+32, z, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
d:
	F = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, v(u(c))+32))
	K = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, H, K&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
g:
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c+8, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
i:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ab {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+8))
	ad = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn45342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, f, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, d, P, Q, R, T, e i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq, ar j
	h = m.G0
	c = h - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(f)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+s<<(uint(f)%32))), 0, 4)))
	w = *I(p.Add(a, u(l0)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if x < 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = y
	an = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = an
c:
	D = Fn45981(m, w, t, c+32, 15060140)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < L {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+32))
	O = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, N, O&2147483647)
	a = m.M
e:
	if D == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = *I(p.Add(a, u(l1)))
	e = R + T*12
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if U < 0 {
		goto g
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = V
	ap = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+8)) = ap
h:
	Fn45987(m, c+20, P, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto j
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
j:
	ar = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(d))) = ar
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ah
	g = 0
	*B(p.Add(a, v(u(c))+31)) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	ai = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, v(u(c))+8))
	ak = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(am)
f:
	m.G0 = c + 48
	return
b:
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+32, z, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
d:
	F = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, v(u(c))+32))
	K = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, H, K&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
g:
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c+8, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
i:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ab {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+8))
	ad = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn45344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, f, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, d, P, Q, R, T, e i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq, ar j
	h = m.G0
	c = h - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(f)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+s<<(uint(f)%32))), 0, 4)))
	w = *I(p.Add(a, u(l0)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if x < 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = y
	an = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = an
c:
	D = Fn45981(m, w, t, c+32, 15060140)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < L {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+32))
	O = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, N, O&2147483647)
	a = m.M
e:
	if D == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = *I(p.Add(a, u(l1)))
	e = R + T*12
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if U < 0 {
		goto g
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = V
	ap = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+8)) = ap
h:
	Fn45987(m, c+20, P, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto j
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
j:
	ar = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(d))) = ar
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ah
	g = 0
	*B(p.Add(a, v(u(c))+31)) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	ai = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, v(u(c))+8))
	ak = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(am)
f:
	m.G0 = c + 48
	return
b:
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+32, z, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
d:
	F = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, v(u(c))+32))
	K = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, H, K&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
g:
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c+8, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
i:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ab {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+8))
	ad = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn45349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, f, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, d, P, Q, R, T, e i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq, ar j
	h = m.G0
	c = h - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(f)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+s<<(uint(f)%32))), 0, 4)))
	w = *I(p.Add(a, u(l0)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if x < 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = y
	an = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = an
c:
	D = Fn45981(m, w, t, c+32, 15060140)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < L {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+32))
	O = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, N, O&2147483647)
	a = m.M
e:
	if D == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = *I(p.Add(a, u(l1)))
	e = R + T*12
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if U < 0 {
		goto g
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = V
	ap = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+8)) = ap
h:
	Fn45987(m, c+20, P, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto j
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
j:
	ar = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(d))) = ar
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ah
	g = 0
	*B(p.Add(a, v(u(c))+31)) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	ai = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, v(u(c))+8))
	ak = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(am)
f:
	m.G0 = c + 48
	return
b:
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+32, z, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
d:
	F = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, v(u(c))+32))
	K = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, H, K&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
g:
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c+8, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
i:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ab {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+8))
	ad = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn45804(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, g, d, C, U, D, E, V, W, X, Y, b, Z, aa, l, F i
	var ab, n, G, c, H, o, ac, ad, ae, K, e, af, q, r, ag, ah i
	var s, L, h, N, t, O, P, Q, w, ai, x, y, aj, R, z, ak i
	var A, al, am, an, ao, ap, aq, S, ar, as, at, au, f i
	var av j
	_, _, _ = am, ap, at
	T = m.G0
	g = T - 16
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	C = Fn45797(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12960, 4)))
	E = C | base.B2i32(D == 0)
	if C != 0 {
		f = E
		goto b
	}
	if D != 0 {
		f = E
		goto b
	}
	V = i(*B(p.Add(a, v(u(d))+v(k[37]))))
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(d))+v(k[38])))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 10272, 1))))
	if X != 0 {
		goto c
	}
	Y = i(*B(p.Add(a, v(u(d))+1848)))
	if Y != 1 {
		goto i
	}
	b = Fn9626(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = 0
	F = Fn64572(m, aa, 65536, l, l)
	a = m.M
	if F == l {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
j:
	ab = *I(p.Add(a, u(b)))
	n = 0
	G = Fn64572(m, ab, 2, n, n)
	a = m.M
	if G == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10540
k:
	c = 35
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[39]))), 0, 1))))
	if H == 47 {
		goto e
	}
	if H == 92 {
		goto e
	}
	c = c + -1
	goto l
a:
	return 0
b:
	m.G0 = g + 16
	return f
m:
	at = Fn9629(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = 1
	goto b
f:
	f = 0
	goto b
c:
	Fn45806(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
i:
	S = Fn45805(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	switch S {
	case 0:
		goto c
	default:
		f = S
		goto b
	case 2:
		goto f
	}
e:
	o = 0
	if (c+-3)&-5 != 17 {
		e = o
		goto d
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 1))))
	if ac != 112 {
		e = o
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[41]))), 0, 1))))
	if ad != 108 {
		e = o
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[42]))), 0, 1))))
	if ae == 95 {
		goto n
	}
	K = 0
o:
	e = K
d:
	if e == 0 {
		goto g
	}
	af = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, af, 512, q, q)
	a = m.M
	if r == q {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ag = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ag
g:
	ah = *I(p.Add(a, u(b)))
	s = 0
	L = Fn64572(m, ah, 128, s, s)
	a = m.M
	if L == s {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 1191
p:
	h = 31
q:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[42]))), 0, 1))))
	if N == 47 {
		goto h
	}
	if N == 92 {
		goto h
	}
	t = -1
	O = h + t
	if O != t {
		h = O
		goto q
	}
	P = t
r:
	Q = P + 519067
	w = 0
	ai = *I(p.Add(a, u(b)))
	x = Fn64572(m, ai, 64, w, w)
	a = m.M
	if x == w {
		goto s
	}
	if Q != 0 {
		goto t
	}
	y = 9359917
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = y
	aj = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aj
s:
	R = 20792
	z = 0
	ak = *I(p.Add(a, u(b)))
	A = Fn64572(m, ak, 256, z, z)
	a = m.M
	if A == z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = R
	al = Fn9478(m, R)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = al
v:
	am = Fn9627(m, b, 10540, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto w
	}
	goto m
n:
	K = 305676
	goto o
w:
	ao = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ap = Fn9629(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
h:
	P = h
	goto r
t:
	y = Q
	goto u
}
func Fn46980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, b, f, w, H, J, h, K, j, d, L, N, g, O, P i
	var Q, R, S, T, U, V, x, k, y, l, n, W, z, X, Y, A i
	var Z, aa, ab, o, ac, q, e, ad, ae, B, af, C, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, D, r, E, s, t, as, F, at i
	var au, av i
	G = m.G0
	c = G - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	b = l0 + 88
	f = l0 + 52
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if w != 0 {
		h = w
		goto c
	}
	Fn46458(m, f, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = J
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = h
	d = K
d:
	if j != 0 {
		g = j
		goto e
	}
	Fn46458(m, f, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = N
e:
	if d == g+4 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = Fn47844(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(d))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn47924(m, Q, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn46981(m, l0, P)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(d))+4))
	if x == 0 {
		goto g
	}
	k = x
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if y != 0 {
		k = y
		goto h
	}
	z = k
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = X
	d = z
	goto d
b:
	Fn46982(m, l0+52)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn46982(m, l0+92)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6224, 4)))
	if A == 1024 {
		goto j
	}
	if A != 512 {
		goto b
	}
j:
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 9 < Z {
		goto b
	}
	if g != 0 {
		o = g
		goto k
	}
	Fn46458(m, f, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = ab
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = o
	e = ac
l:
	if q != 0 {
		B = q
		goto m
	}
	Fn46458(m, f, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = ae
m:
	if e == B+4 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	ag = Fn47833(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 112, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn47736(m, ag+2160, 0, ak, c+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+12))
	Fn46972(m, l0+12, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aq = *I(p.Add(a, v(u(c))+12))
	Fn46972(m, ap+4, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(e))+4))
	if D == 0 {
		goto n
	}
	r = D
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if E != 0 {
		r = E
		goto o
	}
	F = r
p:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = at
	e = F
	goto l
g:
	l = d
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != W {
		l = n
		goto q
	}
	z = n
	goto i
n:
	s = e
r:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != as {
		s = t
		goto r
	}
	F = t
	goto p
}
func Fn51171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, c, h, d, aa, G, k, ab, H, l, K, ac, ad, L, ae, e i
	var af, N, O, ag, n, ah, f, g, o, q, ai, P, aj, r, ak, al i
	var Q, am, s, an, ao, ap, t, w, R, aq, T, x, ar, as, at, y i
	var U, au, V, av, aw, ax, ay, z, A, W, az, X, C, aA, aB, aC i
	var D, Y, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var E i
	var F, aR j
	_, _, _, _, _, _ = af, aH, aK, aL, aM, aN
	Z = m.G0
	c = Z - 96
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	G = c + 12
	*I(p.Add(a, v(u(c))+16)) = G
i:
	k = 11089750
	ab = Fn51155(m, l4, G, l2, k, k, k)
	a = m.M
	if ab != 0 {
		goto i
	}
	H = 12
	l = d + H
	K = c + H
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ad < 0 {
		goto j
	}
	L = l
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	af = base.B2i32(e < 0)
	if e < 0 {
		goto l
	}
	N = d
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ag = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto n
	}
	n = e
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = n
	g = O
	o = L
	q = N
p:
	if f == 0 {
		goto q
	}
	if g == ah {
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ai == P {
		goto r
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aj != P {
		goto c
	}
r:
	r = 1
	f = f + -1
	g = g + r
	o = o + r
	q = q + r
	goto p
d:
	m.G0 = c + 96
	return E
a:
	E = 0
	goto d
s:
	if base.B2i32(f == 0) == 0 {
		goto a
	}
	ak = Fn51172(m, c+16, d+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if am == 0 {
		goto a
	}
t:
	s = 11089750
	an = Fn51155(m, l4, c+12, l2, s, s, s)
	a = m.M
	if an != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	ao = Fn51157(m, Q+16, c+12, l2, c+32, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto a
	}
	t = c + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn51151(m, w, R, aq)
	a = m.M
	T = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if x == ar {
		y = T
		goto f
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if as != at {
		y = T
		goto f
	}
	*I(p.Add(a, u(w))) = x + 1
	y = 0
f:
	if y != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	if au == 0 {
		goto a
	}
	V = 16
	*I(p.Add(a, v(u(c))+32)) = h + V
	av = Fn51174(m, U+V, c+12, l2, c+32, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto a
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = F
	ax = 0
	*B(p.Add(a, v(u(c))+32)) = b(ax)
	ay = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l4
	*I(p.Add(a, v(u(c))+72)) = l3
	*I(p.Add(a, v(u(c))+68)) = l2
	*I(p.Add(a, v(u(c))+64)) = c + 60
	z = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn51151(m, A, W, az)
	a = m.M
	X = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if C == aA {
		D = X
		goto g
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aB != aC {
		D = X
		goto g
	}
	*I(p.Add(a, u(A))) = C + 1
	D = 0
g:
	if D != 0 {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	if aD == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 32
	aE = Fn51175(m, Y+16, c+60, l2, c+84, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto h
	}
	if aE == 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+12)) = aG
	aH = Fn51176(m, h+24, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto h
	}
e:
	aM = Fn7946(m, c+48)
	a = m.M
	aN = Fn7946(m, c+36)
	a = m.M
	aO = Fn51172(m, c+16, d+52)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		E = 0
		goto d
	}
	aQ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = aQ
	E = 1
	goto d
j:
	L = ac
	goto k
l:
	N = ae
	goto m
n:
	n = ag
	goto o
c:
	goto s
q:
	*I(p.Add(a, u(K))) = O + n
	goto c
b:
	return 0
h:
	aJ = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn7946(m, c+48)
	a = m.M
	aL = Fn7946(m, c+36)
	a = m.M
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
}
func Fn51194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, c, h, d, aa, G, k, ab, H, l, K, ac, ad, L, ae, e i
	var af, N, O, ag, n, ah, f, g, o, q, ai, P, aj, r, ak, al i
	var Q, am, s, an, ao, ap, t, w, R, aq, T, x, ar, as, at, y i
	var U, au, V, av, aw, ax, ay, z, A, W, az, X, C, aA, aB, aC i
	var D, Y, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var E i
	var F, aR j
	_, _, _, _, _, _ = af, aH, aK, aL, aM, aN
	Z = m.G0
	c = Z - 96
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	G = c + 12
	*I(p.Add(a, v(u(c))+16)) = G
i:
	k = 11089750
	ab = Fn51155(m, l4, G, l2, k, k, k)
	a = m.M
	if ab != 0 {
		goto i
	}
	H = 12
	l = d + H
	K = c + H
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ad < 0 {
		goto j
	}
	L = l
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	af = base.B2i32(e < 0)
	if e < 0 {
		goto l
	}
	N = d
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ag = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto n
	}
	n = e
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = n
	g = O
	o = L
	q = N
p:
	if f == 0 {
		goto q
	}
	if g == ah {
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ai == P {
		goto r
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aj != P {
		goto c
	}
r:
	r = 1
	f = f + -1
	g = g + r
	o = o + r
	q = q + r
	goto p
d:
	m.G0 = c + 96
	return E
a:
	E = 0
	goto d
s:
	if base.B2i32(f == 0) == 0 {
		goto a
	}
	ak = Fn51195(m, c+16, d+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if am == 0 {
		goto a
	}
t:
	s = 11089750
	an = Fn51155(m, l4, c+12, l2, s, s, s)
	a = m.M
	if an != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	ao = Fn51157(m, Q+16, c+12, l2, c+32, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto a
	}
	t = c + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn51151(m, w, R, aq)
	a = m.M
	T = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if x == ar {
		y = T
		goto f
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if as != at {
		y = T
		goto f
	}
	*I(p.Add(a, u(w))) = x + 1
	y = 0
f:
	if y != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	if au == 0 {
		goto a
	}
	V = 16
	*I(p.Add(a, v(u(c))+32)) = h + V
	av = Fn51174(m, U+V, c+12, l2, c+32, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto a
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = F
	ax = 0
	*B(p.Add(a, v(u(c))+32)) = b(ax)
	ay = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l4
	*I(p.Add(a, v(u(c))+72)) = l3
	*I(p.Add(a, v(u(c))+68)) = l2
	*I(p.Add(a, v(u(c))+64)) = c + 60
	z = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn51151(m, A, W, az)
	a = m.M
	X = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if C == aA {
		D = X
		goto g
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aB != aC {
		D = X
		goto g
	}
	*I(p.Add(a, u(A))) = C + 1
	D = 0
g:
	if D != 0 {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	if aD == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 32
	aE = Fn51175(m, Y+16, c+60, l2, c+84, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto h
	}
	if aE == 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+12)) = aG
	aH = Fn51176(m, h+24, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto h
	}
e:
	aM = Fn7946(m, c+48)
	a = m.M
	aN = Fn7946(m, c+36)
	a = m.M
	aO = Fn51195(m, c+16, d+52)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		E = 0
		goto d
	}
	aQ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = aQ
	E = 1
	goto d
j:
	L = ac
	goto k
l:
	N = ae
	goto m
n:
	n = ag
	goto o
c:
	goto s
q:
	*I(p.Add(a, u(K))) = O + n
	goto c
b:
	return 0
h:
	aJ = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn7946(m, c+48)
	a = m.M
	aL = Fn7946(m, c+36)
	a = m.M
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
}
func Fn51211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, c, h, d, aa, G, k, ab, H, l, K, ac, ad, L, ae, e i
	var af, N, O, ag, n, ah, f, g, o, q, ai, P, aj, r, ak, al i
	var Q, am, s, an, ao, ap, t, w, R, aq, T, x, ar, as, at, y i
	var U, au, V, av, aw, ax, ay, z, A, W, az, X, C, aA, aB, aC i
	var D, Y, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var E i
	var F, aR j
	_, _, _, _, _, _ = af, aH, aK, aL, aM, aN
	Z = m.G0
	c = Z - 96
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	G = c + 12
	*I(p.Add(a, v(u(c))+16)) = G
i:
	k = 11089750
	ab = Fn51155(m, l4, G, l2, k, k, k)
	a = m.M
	if ab != 0 {
		goto i
	}
	H = 12
	l = d + H
	K = c + H
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ad < 0 {
		goto j
	}
	L = l
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	af = base.B2i32(e < 0)
	if e < 0 {
		goto l
	}
	N = d
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ag = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto n
	}
	n = e
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = n
	g = O
	o = L
	q = N
p:
	if f == 0 {
		goto q
	}
	if g == ah {
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ai == P {
		goto r
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aj != P {
		goto c
	}
r:
	r = 1
	f = f + -1
	g = g + r
	o = o + r
	q = q + r
	goto p
d:
	m.G0 = c + 96
	return E
a:
	E = 0
	goto d
s:
	if base.B2i32(f == 0) == 0 {
		goto a
	}
	ak = Fn51212(m, c+16, d+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if am == 0 {
		goto a
	}
t:
	s = 11089750
	an = Fn51155(m, l4, c+12, l2, s, s, s)
	a = m.M
	if an != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	ao = Fn51157(m, Q+16, c+12, l2, c+32, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto a
	}
	t = c + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn51151(m, w, R, aq)
	a = m.M
	T = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if x == ar {
		y = T
		goto f
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if as != at {
		y = T
		goto f
	}
	*I(p.Add(a, u(w))) = x + 1
	y = 0
f:
	if y != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	if au == 0 {
		goto a
	}
	V = 16
	*I(p.Add(a, v(u(c))+32)) = h + V
	av = Fn51174(m, U+V, c+12, l2, c+32, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto a
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = F
	ax = 0
	*B(p.Add(a, v(u(c))+32)) = b(ax)
	ay = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l4
	*I(p.Add(a, v(u(c))+72)) = l3
	*I(p.Add(a, v(u(c))+68)) = l2
	*I(p.Add(a, v(u(c))+64)) = c + 60
	z = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn51151(m, A, W, az)
	a = m.M
	X = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if C == aA {
		D = X
		goto g
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aB != aC {
		D = X
		goto g
	}
	*I(p.Add(a, u(A))) = C + 1
	D = 0
g:
	if D != 0 {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	if aD == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 32
	aE = Fn51175(m, Y+16, c+60, l2, c+84, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto h
	}
	if aE == 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+12)) = aG
	aH = Fn51176(m, h+24, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto h
	}
e:
	aM = Fn7946(m, c+48)
	a = m.M
	aN = Fn7946(m, c+36)
	a = m.M
	aO = Fn51212(m, c+16, d+52)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		E = 0
		goto d
	}
	aQ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = aQ
	E = 1
	goto d
j:
	L = ac
	goto k
l:
	N = ae
	goto m
n:
	n = ag
	goto o
c:
	goto s
q:
	*I(p.Add(a, u(K))) = O + n
	goto c
b:
	return 0
h:
	aJ = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn7946(m, c+48)
	a = m.M
	aL = Fn7946(m, c+36)
	a = m.M
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
}
func Fn51910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, L, c, N, d, r, s, t, O, P, g, Q, w, R, x, T i
	var U, y, z, l, V, W, X, n, Y, Z, aa, A, ab, ac, ad, ae i
	var C, o, af, ag, ah, ai, aj, ak, al, am, D, an, ao, e, ap, f i
	var aq, ar, as, E, F, at, au i
	var G, av, aw, K j
	_, _, _, _ = Q, Z, ak, ar
	q = 0
	L = m.G0
	c = L - 1664
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6384, 4)))
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1640)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1632, 8))) = G
	*I(p.Add(a, v(u(c))+1628)) = -1
	*H(p.Add(a, v(u(c))+1500)) = h(q)
	d = c + 1636
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == q {
		goto c
	}
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, u(d))) = 0
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if s == 0 {
		goto d
	}
	Fn9058(m, s)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if t == 0 {
		goto e
	}
	Fn9058(m, t)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = 12884901889
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1660, 1))) = b(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	Q = base.B2i32(g < 0)
	if g < 0 {
		goto f
	}
	w = l2
g:
	R = *I(p.Add(a, v(u(l2))+4))
	if g < 0 {
		goto h
	}
	x = g
i:
	T = Fn25465(m, c+1504, l0, w, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		E = 1
		goto j
	}
	y = *I(p.Add(a, v(u(l0))+1076))
	z = *I(p.Add(a, v(u(l0))+1072))
	l = Fn25539(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+1024))
	if l1 != 0 {
		goto k
	}
	n = 0
l:
	*I(p.Add(a, v(u(l0))+1076)) = n
	*I(p.Add(a, v(u(l0))+1072)) = l1
	Fn61439(m, l1, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1024)) = l
	Z = Fn25475(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 0
	*I(p.Add(a, v(u(c))+1624)) = A
	*I(p.Add(a, v(u(l0))+v(k[43]))) = c + 1500
	ab = Fn24171(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		C = A
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 600, 4)))
	C = base.B2i32(ae == 1064)
m:
	o = *I(p.Add(a, v(u(l0))+1024))
	Fn25478(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1084, 4)))
	Fn23201(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1076)) = y
	*I(p.Add(a, v(u(l0))+1072)) = z
	*I(p.Add(a, v(u(l0))+1024)) = W
	*I(p.Add(a, v(u(o))+1084)) = 0
	Fn61439(m, z, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[43]))) = N
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if ap != 3 {
		goto n
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = f
	*I(p.Add(a, v(u(e))+588)) = f
	*B(p.Add(a, v(u(e))+76)) = b(f)
	*H(p.Add(a, v(u(e))+68)) = h(f)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = K
	*I(p.Add(a, v(u(e))+72)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = f
n:
	aq = 0
	*B(p.Add(a, v(u(l0))+v(k[44]))) = b(aq)
	ar = Fn25468(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto o
	}
	E = C
j:
	F = *I(p.Add(a, u(d)))
	if F == 0 {
		goto p
	}
	Fn9058(m, F)
	a = m.M
	at = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, at)
	a = m.M
	au = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, au)
	a = m.M
p:
	m.G0 = c + 1664
	return E
b:
	am = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if D == 0 {
		goto q
	}
	Fn9058(m, D)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn9058(m, an)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, ao)
	a = m.M
q:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
o:
	return 0
f:
	w = P
	goto g
h:
	x = R
	goto i
k:
	X = Fn9478(m, l1)
	a = m.M
	n = X
	goto l
a:
	aj = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn25468(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
}
func Fn52325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, y, c, g, z, A, C, o, q, h, D, E, F, r, G, l i
	var H, s, J, n, K, L, t, N, w, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, aa, ab, k, d, x, ac, ad, ae, af, ag, e i
	var ah j
	_, _ = Y, ae
	f = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	if l4 == f {
		e = f
		goto a
	}
	if l0 == 0 {
		e = f
		goto a
	}
	if l3 == 0 {
		e = f
		goto a
	}
	if l5 == 0 {
		e = f
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+20)) = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, l1, l2, c+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if A != 0 {
		e = -1
		goto a
	}
	o = 0
	q = *I(p.Add(a, v(u(c))+20))
	if q == o {
		e = o
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 20
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, q, l4, c+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		d = h
		goto b
	}
	r = *I(p.Add(a, u(l4)))
	if r == 0 {
		d = h
		goto b
	}
	G = *I(p.Add(a, v(u(c))+24))
	if G == 0 {
		d = h
		goto b
	}
	l = Fn52206(m, r, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, u(l3))) = l
	if l == 0 {
		d = h
		goto b
	}
	s = *I(p.Add(a, u(l4)))
	if s == 0 {
		goto e
	}
	base.MemoryFill(m, l, i(0), s)
e:
	J = *I(p.Add(a, v(u(c))+24))
	n = Fn52206(m, J+1, 16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, u(l5))) = n
	if n != 0 {
		goto f
	}
	L = *I(p.Add(a, u(l3)))
	Fn9058(m, L)
	a = m.M
	t = 0
	*I(p.Add(a, u(l3))) = t
	d = t
b:
	x = *I(p.Add(a, v(u(c))+20))
	if x == 0 {
		e = d
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+28))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	e = d
a:
	m.G0 = c + 32
	return e
c:
	return 0
h:
	if V != 0 {
		goto i
	}
	d = 1
	goto b
d:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn52326(m, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
f:
	N = *I(p.Add(a, v(u(c))+24))
	w = N + 1
	if w == 0 {
		goto j
	}
	base.MemoryFill(m, n, i(0), w)
j:
	O = *I(p.Add(a, v(u(c))+20))
	P = *I(p.Add(a, u(l3)))
	Q = *I(p.Add(a, u(l4)))
	R = *I(p.Add(a, u(l5)))
	S = *I(p.Add(a, v(u(c))+24))
	T = *I(p.Add(a, v(u(c))+28))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i, i, i, i) i)(m, O, P, Q, l4, R, S, c+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto h
i:
	aa = *I(p.Add(a, u(l3)))
	Fn9058(m, aa)
	a = m.M
	ab = *I(p.Add(a, u(l5)))
	Fn9058(m, ab)
	a = m.M
	k = 0
	*I(p.Add(a, u(l3))) = k
	*I(p.Add(a, u(l4))) = k
	*I(p.Add(a, u(l5))) = k
	d = k
	goto b
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53736(m *base.Module, l0 int32) int32 {
	var R u
	a := m.M
	var S, T, b, V, W, f, n, X, t, Y, Z, aa, c, w, g, o i
	var ab, ac, ad, ae, af, ag, q, ah, x, ai, aj, y, ak, al, am, an i
	var ao, ap, aq, ar, z i
	var A, as, at, au, r, B, e, d, l, C, D, E, F, G, K, L j
	var s, av, N, O, P, Q j
	_, _, _, _, _ = S, aa, af, am, aq
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	as = j(*U(p.Add(a, u(l0))))
	W = *I(p.Add(a, v(u(l0))+4))
	at = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	au = base.I64_rem_u_s(as*1048577+base.I64_extend_i32_u(i(u(W)>>6))^1653893711, at)
	f = V + base.I32_wrap_i64(au)*9120
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 252, 4)))
	Fn52871(m, b+40, n+16, b+63)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = b + 16
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	B = 0
	e = 4294967295
	d = 32
	l = A&e*1048577 + j(v(A)>>(uint(d)%64)) ^ 1653893711
	C = j(v(l) >> (uint(d) % 64))
	D = j(v(r) >> (uint(d) % 64))
	E = l & e
	F = r & e
	G = E * F
	K = j(v(G)>>(uint(d)%64)) + E*D
	L = K&e + C*F
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = B*r + B*l + C*D + j(v(K)>>(uint(d)%64)) + j(v(L)>>(uint(d)%64))
	*J(p.Add(a, u(t))) = L<<(uint(d)%64) | G&e
	s = *J(p.Add(a, v(u(b))+40))
	av = *J(p.Add(a, v(u(b))+24))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	aa = base.AtomicFence(m)
	N = l - s*av
	if v(N) < v(s) {
		goto b
	}
	O = s
c:
	c = Z + (Y+-1)&base.I32_wrap_i64(N-O)*72
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if w < 1 {
		goto d
	}
	g = w
e:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(g), base.Ui32(g+-1)))
	if o == g {
		goto f
	}
	if 0 < o {
		g = o
		goto e
	}
d:
	P = base.I64_extend_i32_u(i(513838)) | 13623636262912
	*J(p.Add(a, v(u(b))+8)) = P
	*J(p.Add(a, v(u(b))+40)) = P
	Fn58609(m, c, 0, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	ag = *I(p.Add(a, v(u(f))+252))
	Q = *J(p.Add(a, u(l0)))
	q = Fn53737(m, c, ag, Q&4294967295*1048577+j(v(Q)>>32)^1653893711)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = Fn53734(m, f, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, k[45]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 9112, 4)))
	ak = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+376)), 0, 4)))
	am = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, q, i(20), 4))), base.Ui32(al)))
	an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(i(1))))
	if an|268435456 != -1 {
		goto h
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = ar + 1
h:
	m.G0 = b + 64
	z = 112
	return base.B2i32(u(x) < u(y)) | base.B2i32(u(y+aj*z+z) <= u(x))
a:
	return 0
f:
	ac = 3172
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 2))) = h(ac)
	*I(p.Add(a, v(u(c))+40)) = 513838
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+376)), 0, 4)))
	af = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(ae)))
	goto g
b:
	O = 0
	goto c
}
func Fn54083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, K, c, r, s, L, N, t, O, w, x, P, Q, R, l, S i
	var T, W, n, f, y, z, X, Y, Z, A, C, aa, ab, ac, ad, ae i
	var D, af, ag, ah, k, ai, E, aj, ak, F, al, am, an, G, ao, ap i
	var aq, ar, as, o, q, at, au i
	var g, av, d, aw, ax, ay, az, aA, aB, aC, aD j
	_, _, _, _, _, _, _, _, _, _, _ = L, P, X, aa, ar, at, aw, ax, ay, az, aA
	e = 0
	K = m.G0
	c = K - 1136
	m.G0 = c
	r = c + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	s = c + 20
	*I(p.Add(a, u(r))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = e
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, v(u(c))+4)) = s
	L = 12
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	t = 1
	O = N + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(O))
	w = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = e
	x = c + 564
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = e
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = x
	P = 556
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	R = Q + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(R))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = e
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = e
	l = 10
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if S&65472 == 2048 {
		q = l
		goto c
	}
	T = *I(p.Add(a, v(u(l0))+20))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 49, 2))))
	if W&4128 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+28)) = -1
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = av
	q = l
c:
	at = Fn53157(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	m.G0 = c + 1136
	return q
g:
	n = 1
	f = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	y = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(n)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = d
	z = c + 564
	*I(p.Add(a, v(u(c))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(y))) = z
	X = 556
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	Z = Y + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(Z))
	*J(p.Add(a, u(c))) = d
	A = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	C = c + 20
	*I(p.Add(a, v(u(c))+4)) = C
	*I(p.Add(a, u(A))) = C
	aa = 12
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ac = ab + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(ac))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ad = *I(p.Add(a, v(u(l0))+20))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 49, 1))))
	if ae&1 == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(c))+1100))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 14862258, 1))))
	if af != 1 {
		goto h
	}
	*I(p.Add(a, v(u(c))+1100)) = 2
h:
	if D != 2 {
		goto e
	}
	ag = i(*B(p.Add(a, v(u(c))+1090)))
	if ag != 1 {
		goto i
	}
	ah = *I(p.Add(a, v(u(c))+1092))
	k = ah<<6&8128 + 18416584
	ai = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ai + -1 {
	case 0, 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
	aw = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
a:
	E = 0
	*I(p.Add(a, v(u(c))+1092)) = E
	*B(p.Add(a, v(u(c))+1090)) = b(E)
i:
	*I(p.Add(a, v(u(c))+1100)) = 2
e:
	aj = *I(p.Add(a, v(u(l0))+32))
	ak = *I(p.Add(a, v(u(l0))+24))
	aB = *J(p.Add(a, u(l0)))
	F = Fn54455(m, i(u(aj)>>6)&1023, ak, aB, l0, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+28)) = F
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = aC
	Fn57561(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if F != -1 {
		goto n
	}
	o = 14
f:
	q = o
	goto c
b:
	aq = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn53157(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
d:
	return 0
m:
	aA = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto a
l:
	az = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto a
k:
	ay = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto a
j:
	ax = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto a
n:
	an = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411668, 4)))
	if G == an {
		o = l
		goto f
	}
	ao = Fn57172(m, G, l1, l0, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	o = ao
	goto f
}
func Fn54130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, g, E, F, G, H, K, L, N, O, P, Q, R, T i
	var U, V, W, X, d, Y, r, s, c, Z, t, aa, e, ab, f, h i
	var k, l, n, w, x, y, z, A, o, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al i
	var q, am, an j
	_, _ = Y, Z
	C = m.G0
	b = C - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = 0
	Fn54116(m, l1, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = g
	q = 0
	*J(p.Add(a, v(u(b))+32)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = g
	*J(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = g
	*J(p.Add(a, u(b))) = q
	Fn54118(m, l0, 0, b+32, b+16, b, b+15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(b))+48))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	Y = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	r = b + 48
e:
	s = *I(p.Add(a, u(b)))
	c = i(*S(p.Add(a, v(u(b))+11)))
	Z = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	t = b
g:
	aa = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto h
	}
	e = c
i:
	ab = *I(p.Add(a, v(u(b))+52))
	if d < 0 {
		goto j
	}
	f = d
k:
	if u(e) < u(f) {
		goto l
	}
	h = f
m:
	k = 0
	if h == k {
		o = k
		goto b
	}
	l = r
	n = t
	w = h
n:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if x != y {
		goto o
	}
	z = 1
	A = w + -1
	if A != 0 {
		l = l + z
		n = n + z
		w = A
		goto n
	}
	o = k
b:
	if -1 < c {
		goto p
	}
	ac = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, ac&2147483647)
	a = m.M
p:
	ad = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < ad {
		goto q
	}
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ae, af&2147483647)
	a = m.M
q:
	ag = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < ag {
		goto r
	}
	ah = *I(p.Add(a, v(u(b))+32))
	ai = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
r:
	aj = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < aj {
		goto s
	}
	ak = *I(p.Add(a, v(u(b))+48))
	al = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ak, al&2147483647)
	a = m.M
s:
	m.G0 = b + 64
	return base.B2i32(f == e) & base.B2i32(o == 0)
a:
	T = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < U {
		goto t
	}
	V = *I(p.Add(a, v(u(b))+48))
	W = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, V, W&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	return 0
c:
	F = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < G {
		goto u
	}
	H = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
u:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < L {
		goto v
	}
	N = *I(p.Add(a, v(u(b))+16))
	O = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, N, O&2147483647)
	a = m.M
v:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < P {
		goto w
	}
	Q = *I(p.Add(a, v(u(b))+32))
	R = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, Q, R&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
d:
	r = X
	goto e
f:
	t = s
	goto g
h:
	e = aa
	goto i
j:
	f = ab
	goto k
l:
	h = e
	goto m
o:
	o = x - y
	goto b
}
func Fn54219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, r, d, s, e, h, t, k, w, l, x, y, z, A i
	var C, D, g, E, F, G, H, c, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, f, ab, ac i
	var n, ad, ae j
	_, _ = T, ab
	o = m.G0
	b = o - 80
	m.G0 = b
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	base.MemoryFill(m, b+36, i(0), i(40))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = s
	*I(p.Add(a, v(u(d))+184)) = b + 32
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if e == 0 {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if u(e+51200015) < 399999 {
		goto d
	}
	if e == h {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if t&128 != 0 {
		goto d
	}
	k = Fn53405(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	x = *I(p.Add(a, v(u(l1))+36))
	y = *I(p.Add(a, v(u(l1))+20))
	z = Fn54173(m, d, x, y, k, l, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9058(m, k)
	a = m.M
	if z == 0 {
		goto b
	}
	f = l
e:
	ab = Fn46843(m, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	m.G0 = b + 80
	return f
b:
	f = 1
	goto e
c:
	f = 0
	goto e
h:
	if L != 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l1))+36))
	W = *I(p.Add(a, v(u(b))+24))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < X {
		goto j
	}
	Y = *I(p.Add(a, u(c)))
	Fn9058(m, Y)
	a = m.M
j:
	if W == V {
		goto b
	}
	f = 0
	goto e
g:
	*J(p.Add(a, u(l2))) = 2
	goto b
a:
	R = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn46843(m, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
f:
	return 0
d:
	if e == h {
		goto b
	}
	*J(p.Add(a, u(l2))) = n
	*I(p.Add(a, v(u(b))+28)) = 0
	C = Fn46975(m, d, n, b+28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(b))+28))
	if g == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn11138(m, b+12, 459957)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn46405(m, G, c, b+24)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto h
	}
	O = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < P {
		goto k
	}
	Q = *I(p.Add(a, u(c)))
	Fn9058(m, Q)
	a = m.M
k:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
i:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Z {
		goto c
	}
	aa = *I(p.Add(a, u(c)))
	Fn9058(m, aa)
	a = m.M
	goto c
}
func Fn54331(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn54357(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn54428(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn54450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, c, E, F, G, d, e, n, o, q, g, K, L, N, O, P i
	var Q, r, R, S, T, s, k, U, l, t, V, W, X, w, x, Y i
	var Z, f, y, z, A, aa, ab, ac, ad, C, ae, af, ag i
	var ah, ai j
	_ = R
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	F = Fn54443(m, l0, 4, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	if E&512 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 78, 4)))
	n = 24
	o = 65280
	q = 8
	g = e<<(uint(n)%32) | e&o<<(uint(q)%32) | (i(u(e)>>(uint(q)%32))&o | i(u(e)>>(uint(n)%32)))
	if g == -1 {
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 82, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 83, 1))))
	if u(K<<8|L) <= 37 {
		goto d
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((N+-1)&(d+78)) <= 37 {
		goto e
	}
	if g == -1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	O = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+16)) = O
	P = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	r = i(u(Q)>>1) & 15
	if r != 0 {
		goto g
	}
	ah = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+8)) = ah
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 391
	*I(p.Add(a, v(u(c))+24)) = 507366
	ai = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = ai
	l = 0
	t = Fn53750(m, c+16, c+8, 2, l, l, c, l4, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	Fn54504(m, d+74, W+74, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = t
i:
	m.G0 = c + 32
	return C
a:
	return 0
f:
	Fn58989(m, 869985, 507366, 387)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l3 != 0 {
		goto j
	}
	w = 74
k:
	x = d + w
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x&(Y-Z))), 34, 4)))
	y = 24
	z = 65280
	A = 8
	aa = Fn53484(m, f<<(uint(y)%32)|f&z<<(uint(A)%32)|(i(u(f)>>(uint(A)%32))&z|i(u(f)>>(uint(y)%32))))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn53317(m, x, l1, l2, base.B2i32(aa != 0), l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = ac
	goto i
g:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(r) % 32) & 130048
	R = 0
	S = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	s = (S | T<<16) & 131071
	if s != 0 {
		goto l
	}
	k = 147456
m:
	*H(p.Add(a, v(u(c))+12)) = h(k)
	U = i(u(k) >> 16)
	*B(p.Add(a, v(u(c))+14)) = b(U)
	goto h
l:
	k = s | 131072
	goto m
j:
	w = 84
	goto k
}
func Fn54496(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn55271(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn55524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, P, H, Q, R, K, T, V, L, N, O, n, o, h, k, l i
	var q, r, W, s, c, d, e, X, t, Y, w, Z, x, aa, ab, ac i
	var ad, S, ae, af i
	var ag, f, y, z, A, C, D, E, F, g j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if P != 0 {
		n = P
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	R = (G + 7) & -8
	ag = j(*U(p.Add(a, v(u(H))+28)))
	if v(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(R)) <= v(ag) {
		L = H
		N = Q
		goto a
	}
	K = Fn59052(m, l3, G)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if K != 0 {
		goto d
	}
	O = 0
e:
	*I(p.Add(a, u(l1))) = O
	n = O
b:
	o = *I(p.Add(a, u(l0)))
	h = 24
	k = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = o<<(uint(h)%32) | o&k<<(uint(l)%32) | (i(u(o)>>(uint(l)%32))&k | i(u(o)>>(uint(h)%32)))
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = q<<(uint(h)%32) | q&k<<(uint(l)%32) | (i(u(q)>>(uint(l)%32))&k | i(u(q)>>(uint(h)%32)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = r<<(uint(h)%32) | r&k<<(uint(l)%32) | (i(u(r)>>(uint(l)%32))&k | i(u(r)>>(uint(h)%32)))
	W = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = s<<(uint(c)%32) | s&d<<(uint(e)%32) | (i(u(s)>>(uint(e)%32))&d | i(u(s)>>(uint(c)%32)))
	X = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4))) = t<<(uint(c)%32) | t&d<<(uint(e)%32) | (i(u(t)>>(uint(e)%32))&d | i(u(t)>>(uint(c)%32)))
	Y = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4))) = w<<(uint(c)%32) | w&d<<(uint(e)%32) | (i(u(w)>>(uint(e)%32))&d | i(u(w)>>(uint(c)%32)))
	Z = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4))) = x<<(uint(c)%32) | x&d<<(uint(e)%32) | (i(u(x)>>(uint(e)%32))&d | i(u(x)>>(uint(c)%32)))
	aa = *I(p.Add(a, u(l1)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	y = 56
	z = 65280
	A = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 8))) = f<<(uint(y)%64) | f&z<<(uint(A)%64) | (f&C<<(uint(D)%64) | f&E<<(uint(F)%64)) | (j(v(f)>>(uint(F)%64))&E | j(v(f)>>(uint(D)%64))&C | (j(v(f)>>(uint(A)%64))&z | j(v(f)>>(uint(y)%64))))
	ab = *I(p.Add(a, u(l1)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 8))) = g<<(uint(y)%64) | g&z<<(uint(A)%64) | (g&C<<(uint(D)%64) | g&E<<(uint(F)%64)) | (j(v(g)>>(uint(F)%64))&E | j(v(g)>>(uint(D)%64))&C | (j(v(g)>>(uint(A)%64))&z | j(v(g)>>(uint(y)%64))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	S = *I(p.Add(a, u(l1)))
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 1))) = b(ae)
	af = ac | ad<<1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 45, 1))) = b(af)
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4))) = N + R
	O = L + N
	goto e
d:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	L = K
	N = V
	goto a
c:
	return
}
func Fn55580(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, n, E, F, G, H, K, L, N, O, P, Q, R, T, U i
	var V, W, o, X, Y, q, Z, aa, ab, ac, ad, ae, af, r, ag, ah i
	var s, ai, aj, ak, al, g, d, am, t, an, f, h, l, w, x, ao i
	var ap, aq, ar, e, y, as, z, at, A, au, av, aw, ax, ay, C, az i
	var aA, aB i
	var aC j
	_, _, _, _, _, _, _ = O, Q, T, aa, ac, ae, ap
	D = m.G0
	c = D - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	E = *I(p.Add(a, u(l0)))
	if E == 1 {
		goto e
	}
	if n == 0 {
		goto f
	}
e:
	F = Fn57585(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 10 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+176))
	K = Fn57588(m, H, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+176))
	O = Fn7951(m, c+144, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn7953(m, c+144, 1089853, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	T = Fn7953(m, c+144, 305464, 5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+144))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if W < 0 {
		goto g
	}
	o = c + 144
h:
	X = Fn57588(m, o, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = X
i:
	Z = *I(p.Add(a, v(u(l0))+176))
	aa = Fn7951(m, c+144, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn7953(m, c+144, 1089853, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
f:
	ae = Fn7953(m, c+144, 1089394, 7)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 0
	ag = *I(p.Add(a, v(u(c))+144))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if ah < r {
		goto k
	}
	s = c + 144
l:
	ai = Fn57588(m, s, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		C = r
		goto m
	}
j:
	ak = *I(p.Add(a, v(u(l0))+176))
	al = m.G4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	d = c + 16
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(am)
	t = g + -120
	if 89 < u(t) {
		goto n
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11141184, 4)))
	f = d
	h = an
	l = 127
o:
	if l == 0 {
		goto p
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(w)
	x = 1
	if w != 0 {
		f = f + x
		h = h + x
		l = l + -1
		goto o
	}
c:
	aq = i(*B(p.Add(a, u(d))))
	if aq == 0 {
		goto q
	}
	ar = Fn9471(m, d, 276951)
	a = m.M
	if ar != 0 {
		goto d
	}
q:
	e = 0
r:
	y = d + e
	if 127 == e {
		goto s
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[49]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(as)
	z = e + 1
	if z != 14 {
		e = z
		goto r
	}
d:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = ak
	A = 1006
	Fn52178(m, A, 0, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = A
m:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < az {
		goto t
	}
	aA = *I(p.Add(a, v(u(c))+144))
	aB = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
t:
	m.G0 = c + 160
	return C
a:
	av = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < aw {
		goto u
	}
	ax = *I(p.Add(a, v(u(c))+144))
	ay = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	return 0
b:
	q = 0
	goto i
g:
	o = V
	goto h
k:
	s = ag
	goto l
n:
	ap = Fn9475(m, g, d, 128)
	a = m.M
	goto c
p:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ao)
	goto c
s:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(at)
	goto d
}
func Fn55635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, b, A, f, B, c, h, l, t, C, g, D, w, x, E, F i
	var n, G, o, H, K, L, N, O, P, Q, R, S, T, V, W, q i
	var y, d, e, r, X, s, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah j
	_, _ = V, ae
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1099
	*I(p.Add(a, v(u(b))+8)) = 504916
	ag = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ag
	Fn52839(m, l0+20, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = f
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = B
	h = f
i:
	if u(c+-1) < 2 {
		goto j
	}
	if c != 3 {
		d = f
		e = h
		goto a
	}
	if 8 < u(l1) {
		goto f
	}
	if i(1)<<(uint(l1)%32)&304 == 0 {
		goto f
	}
	l = 0
	t = Fn55617(m, l0, 2, l, l, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, u(l5))) = t
	if h&1 != 0 {
		r = t
		goto d
	}
	s = l
g:
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(Y))
	Z = base.AtomicLoad32_8u(m, l0, i(48))
	if Z != 1 {
		goto k
	}
	aa = 0
	base.AtomicStore32_8(m, l0, i(48), aa)
	ab = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = af + 1
k:
	m.G0 = b + 16
	return s
c:
	return 0
e:
	s = 0
	goto g
d:
	if r != 0 {
		goto m
	}
	s = 1
	goto g
a:
	if e&1 == 0 {
		goto e
	}
	r = d
	goto d
h:
	*I(p.Add(a, u(l5))) = q
	if y == 0 {
		goto e
	}
	r = q
	goto d
b:
	N = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(O))
	P = base.AtomicLoad32_8u(m, l0, i(48))
	if P != 1 {
		goto n
	}
	Q = 0
	base.AtomicStore32_8(m, l0, i(48), Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = W + 1
n:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
f:
	n = Fn55636(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = *I(p.Add(a, u(l5)))
	if o != 0 {
		d = o
		e = n
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+68))
	if H != 3 {
		d = o
		e = n
		goto a
	}
	K = Fn55637(m, l0, l1, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	q = K
	y = n
	goto h
p:
	if c != 2 {
		d = f
		e = g
		goto a
	}
	E = Fn55637(m, l0, l1, l2, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = E
	y = g
	goto h
j:
	g = Fn55636(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	w = *I(p.Add(a, u(l5)))
	if w != 0 {
		d = w
		e = g
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+68))
	if c != x {
		c = x
		h = g
		goto i
	}
	goto p
o:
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
m:
	X = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = X + -1
	goto e
l:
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
func Fn55814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, w, x, b, y, f, h, z, A, C, d, l, D, n i
	var E, F, o, G, H, K, L, N, e, O, g, P, Q, R, S, q i
	var T, V, W, X, Y, Z, r, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an i
	var ao j
	_, _, _, _ = ad, ag, ak, al
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 320, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1227
	*I(p.Add(a, v(u(c))+8)) = 513946
	ao = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ao
	Fn58611(m, b, 0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if h == 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	C = *I(p.Add(a, v(u(f))+4))
	d = C
	l = h
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if D == z {
		goto g
	}
	n = l + -1
	if n == 0 {
		goto e
	}
	d = d + A
	l = n
	goto f
a:
	return
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 206813, 513946, 1233)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 1))))
	if F != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if o == 16 {
		goto c
	}
	if o == 32 {
		goto c
	}
	Fn55820(m, l0, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if V != 0 {
		goto i
	}
	W = 0
	base.AtomicStore32_8(m, b, i(5), W)
i:
	X = 0
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if Y == X {
		goto j
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if Z != -268435456 {
		goto k
	}
j:
	r = 536870912
	aa = 0
	ab = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(r)))
	if ab+r <= aa {
		goto h
	}
	ac = base.AtomicLoad32_8u(m, b, i(4))
	if ac != 1 {
		goto d
	}
	ad = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ae = *I(p.Add(a, v(u(b))+24))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = ah + 1
d:
	m.G0 = c + 16
	return
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	K = Fn59005(m, H, c+8, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	if e == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if O == 0 {
		goto b
	}
	g = 0
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if P != 10 {
		goto b
	}
	Q = *I(p.Add(a, v(u(e))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Fn55821(m, l0, l1, Q+R*g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = g + 1
	T = *I(p.Add(a, v(u(e))+8))
	if u(q) < u(T) {
		g = q
		goto l
	}
	goto b
k:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if ai == -536870912 {
		goto m
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aj != -805306368 {
		goto n
	}
m:
	ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto d
n:
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto d
}
func Fn55850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, y, z, h, A, C, D, E, F, G, l, H, g, J, K i
	var L, N, O, P, Q, R, s, S, n, T, e, U, V, W, X, Y i
	var o, Z, f, aa, ab, ac, ad, ae, t, j, af, q, ag, r, w, x i
	var k, ah i
	_, _, _, _, _, _ = F, L, O, Q, W, ac
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	switch y + -1 {
	case 0:
		goto d
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		k = 0
	}
c:
	return k
e:
	Fn58989(m, 1426214, 511144, 188)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	goto c
h:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4))) = t
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if j == t {
		r = d
		goto f
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 1))))
	if af == 1 {
		goto j
	}
	r = j
f:
	*I(p.Add(a, v(u(c))+24)) = r
	w = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if x < w {
		k = w
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = x + -1
	goto b
g:
	s = 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(s) < u(S+-5) {
		k = s
		goto c
	}
	n = Fn55853(m, l3, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if n != 0 {
		goto k
	}
	o = d
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	f = Fn9060(m, 1, 56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = -1
	*I(p.Add(a, u(f))) = 4
n:
	Fn55834(m, c, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn55836(m, o, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4))) = o
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = ae + 1
	goto b
d:
	h = Fn55837(m, c, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 13, 1))))
	if C == 0 {
		goto o
	}
	Fn55841(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E != 4 {
		goto p
	}
	F = Fn55836(m, d, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if z != 4 {
		goto b
	}
	goto d
a:
	return 0
p:
	l = Fn55853(m, l3, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto q
	}
	g = Fn9060(m, 1, 56)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = l
	*I(p.Add(a, u(g))) = 5
	*I(p.Add(a, v(u(g))+24)) = l
	Fn55834(m, c, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn55836(m, g, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn55836(m, d, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	Q = Fn55836(m, d, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	e = Fn9060(m, 1, 56)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = n
	*I(p.Add(a, u(e))) = 5
	*I(p.Add(a, v(u(e))+24)) = n
	Fn55834(m, c, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn55836(m, d, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = d
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 1))) = b(Y)
	o = e
	goto l
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 6
	goto n
j:
	q = *I(p.Add(a, v(u(j))+48))
	if q == 0 {
		goto e
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 1))))
	if ag != 0 {
		goto e
	}
	r = q
	goto f
}
func Fn56338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, e, f, C, D, E, F, G, H, l, J, K, h, L, n, o i
	var b, q, r, N, O, s, g, P, t, w, Q, R, T, U, V, W i
	var X, Y, Z, aa, x, ab, ac, ad, ae, k, af, ag, y, ah, ai, aj i
	var ak, al, am, an, ao, z, c, ap, aq, ar, as, at, au, av, A, aw i
	var d, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI j
	_, _ = P, T
	B = m.G0
	e = B - 16
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = *I(p.Add(a, u(f)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-148)), 0, 4)))
	l = f + H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	h = m.T0[K].(func(*base.Module, i) i)(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if n == o {
		goto b
	}
	b = n
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q != 0 {
		goto f
	}
	r = 0
g:
	N = Fn54099(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto h
	}
	s = b + 4
	g = *I(p.Add(a, v(u(h))+4))
	P = base.B2i32(b == g)
	if b == g {
		goto i
	}
	t = s
j:
	if b == g {
		goto k
	}
	w = s
l:
	if w != o {
		b = t
		goto e
	}
b:
	if l1 != 0 {
		goto m
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	W = *I(p.Add(a, v(u(l0))+48))
	Fn54169(m, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Z = *I(p.Add(a, v(u(l0))+48))
	Fn54139(m, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+52))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 232, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	k = *I(p.Add(a, v(u(l0))+52))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 36, 4)))
	y = m.T0[ag].(func(*base.Module, i) i)(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 344, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if k != an {
		goto c
	}
n:
	ao = *I(p.Add(a, v(u(l0))+24))
	z = *I(p.Add(a, v(u(l0))+52))
	c = *I(p.Add(a, v(u(l0))+48))
	Fn54143(m, ao, z, c, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 132, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto c
	}
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 192, 4)))
	A = m.T0[av].(func(*base.Module, i) i)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	d = Fn11138(m, e+4, 307376)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, A, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aF {
		goto p
	}
	aG = *I(p.Add(a, u(d)))
	Fn9058(m, aG)
	a = m.M
p:
	if aA == 0 {
		goto c
	}
	Fn54138(m, z, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
a:
	return
h:
	Q = *I(p.Add(a, v(u(l0))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	T = Fn54150(m, Q, R, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	r = q + 32
	goto g
i:
	t = b
	goto j
k:
	w = g
	goto l
o:
	aC = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, u(d)))
	Fn9058(m, aE)
	a = m.M
q:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
}
func Fn56618(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn56621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, b, g, h, j, K, L, N, k, O, P, Q, d, l, n, o i
	var q, R, S, T, e, r, s, t, U, V, W, w, x, y, z, A i
	var B, C, f, D, E, F, G, c, X, Y, Z, aa, ab i
	_ = K
	J = m.G0
	b = J - 16
	m.G0 = b
	g = -1
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	j = (h + g) & l2
	if j&-5 == 112 {
		c = g
		goto b
	}
	switch j + -99 {
	case 0, 2:
		goto c
	default:
	}
	K = Fn57956(m, 0, l2, 1, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if N != 1 {
		goto d
	}
	k = 0
	O = Fn57956(m, k, l2, k, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+12))
	if Q != 4 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2+O)), 0, 4)))
	l = 24
	n = 65280
	o = 8
	if d<<(uint(l)%32)|d&n<<(uint(o)%32)|(i(u(d)>>(uint(o)%32))&n|i(u(d)>>(uint(l)%32))) == l0 {
		goto f
	}
	c = 0
b:
	m.G0 = b + 16
	return c
g:
	Fn58989(m, 905428, 513745, 2911)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 0, 513745, 2904)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1056917, 513745, 2893)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1056917, 513745, 2885)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1076434, 513745, 2880)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 != 0 {
		c = 0
		goto b
	}
	B = -1
	C = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u((C-h)&l2)), 8, 4)))
	D = 24
	E = 65280
	F = 8
	if f<<(uint(D)%32)|f&E<<(uint(F)%32)|(i(u(f)>>(uint(F)%32))&E|i(u(f)>>(uint(D)%32))) != B {
		goto j
	}
	G = C
k:
	c = G
	goto b
a:
	return 0
f:
	q = 0
	R = Fn57956(m, q, l2, 2, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(b))+12))
	if T != 4 {
		goto i
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2+R)), 0, 4)))
	r = 24
	s = 65280
	t = 8
	if e<<(uint(r)%32)|e&s<<(uint(t)%32)|(i(u(e)>>(uint(t)%32))&s|i(u(e)>>(uint(r)%32))) != l1 {
		c = q
		goto b
	}
	U = Fn57956(m, 0, l2, 3, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+12))
	w = base.I32_rem_u_s(W, i(6))
	if !(2 <= u(w)) {
		c = -1
		goto b
	}
	if w != 4 {
		goto h
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+U)), 0, 2))))
	y = 8
	z = 65535
	A = (x<<(uint(y)%32) | i(u(x)>>(uint(y)%32))) & z
	if A == z {
		goto g
	}
	c = A + 1
	goto b
j:
	G = B
	goto k
}
func Fn56861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, n, d, e, C, b, o, D, E, F, G, K, L, N, O, P i
	var Q, R, S, T, V, W, X, q, r, Y, s, t, g, Z, f, c i
	var aa, w, ab, ac, ad, x, ae, af, y, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, z, l, ar i
	var A, as j
	_, _, _, _, _, _ = V, X, ai, al, ap, aq
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B == 0 {
		return 1
	}
	n = 0
	d = n
	e = n
f:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	C = *I(p.Add(a, u(l0)))
	b = C + d
	o = 536870912
	D = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(o), base.Ui32(D)))
	if E != o {
		goto g
	}
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+376)), 0, 4)))
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4))), u(G))
	L = 1
	base.AtomicStore32_8(m, b+5, K, L)
c:
	as = j(v(A) >> 32)
	*H(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 2))) = h(as)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = base.I32_wrap_i64(A)
	q = 1
	r = e + q
	Y = *I(p.Add(a, v(u(l0))+4))
	if u(r) < u(Y) {
		d = d + 136
		e = r
		goto f
	}
	l = q
d:
	return l
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = 0
	if e == s {
		l = s
		goto d
	}
	t = 0 - e
	g = d
i:
	Z = *I(p.Add(a, u(l0)))
	f = Z + g
	c = f + -136
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aa != 0 {
		goto j
	}
	w = 0
	base.AtomicStore32_8(m, f+-131, w, w)
j:
	ab = 0
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ac == ab {
		goto k
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ad != -268435456 {
		goto l
	}
k:
	x = 536870912
	ae = 0
	af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(x)))
	if af+x <= ae {
		goto h
	}
	y = f + -132
	ag = base.AtomicLoad32_8u(m, y, i(0))
	if ag != 1 {
		goto b
	}
	ah = 0
	ai = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, y, i(0), 1)), 255, base.Ui32(i(1)), base.Ui32(ah)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+-112)), 0, 4)))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = am + 1
b:
	z = t + 1
	if z != 0 {
		t = z
		g = g + -136
		goto i
	}
	l = 0
	goto d
g:
	N = base.AtomicLoad32_8u(m, b+5, i(0))
	if N != 1 {
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4)))))
	P = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+376)), 0, 4)))
	if O != Q {
		goto a
	}
	R = 0
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if S == R {
		goto m
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if T != -268435456 {
		goto n
	}
m:
	V = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto c
n:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if -536870912 < W {
		goto a
	}
	X = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto c
l:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if an == -536870912 {
		goto o
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ao != -805306368 {
		goto p
	}
o:
	ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
e:
	return 0
p:
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn56990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, l, d, c, e, n, f, o, q, r, s, t, w, x, g i
	var y, z, A, B, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai j
	_, _, _, _, _, _ = w, A, K, W, Y, aa
	h = m.G0
	b = h - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 155
	*I(p.Add(a, v(u(b))+40)) = 500476
	af = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = af
	Fn52839(m, l1, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if d == 0 {
		goto c
	}
	c = d
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if e&240 != 16 {
		goto c
	}
	if e&13 != 1 {
		goto f
	}
	n = *I(p.Add(a, v(u(c))+20))
	if l0 == n {
		goto g
	}
f:
	f = *I(p.Add(a, v(u(c))+8))
	if f != 0 {
		c = f
		goto e
	}
c:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l1, i(28))
	if q != 1 {
		goto h
	}
	r = 0
	base.AtomicStore32_8(m, l1, i(28), r)
	s = *I(p.Add(a, v(u(l1))+4))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = x + 1
h:
	*I(p.Add(a, v(u(b))+36)) = 3652
	*I(p.Add(a, v(u(b))+32)) = 512797
	ag = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = ag
	g = Fn56888(m, b+40, b+8, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 3658
	*I(p.Add(a, v(u(b))+24)) = 512797
	ah = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = ah
	Fn52839(m, l1, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn56989(m, l0, 1, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(C))
	D = base.AtomicLoad32_8u(m, l1, i(28))
	if D != 1 {
		goto i
	}
	E = 0
	base.AtomicStore32_8(m, l1, i(28), E)
	F = *I(p.Add(a, v(u(l1))+4))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = Z + 1
i:
	aa = Fn56864(m, g+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, ac+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto j
	}
d:
	m.G0 = b + 48
	return
a:
	return
g:
	Q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(Q))
	R = base.AtomicLoad32_8u(m, l1, i(28))
	if R != 1 {
		goto d
	}
	S = 0
	base.AtomicStore32_8(m, l1, i(28), S)
	T = *I(p.Add(a, v(u(l1))+4))
	Fn57688(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = X + 1
	goto d
b:
	H = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn56864(m, g+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, N+64)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		{
			m.ExcTag = u(H)
			m.ExcVals[0] = v(ai)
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
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57022(m *base.Module, l0 int32) {
	a := m.M
	var Y, b, w, Z, aa, x, g, ab, ac, ad, ae, y, d, z, af, ag i
	var ah, A, e, C, ai, aj, ak, l, D, al, am, E, an, ao, ap, F i
	var aq i
	var n, o, G, f, c, H, h, K, L, N, O, P, Q, R, q, ar j
	var S, T, r, s, U, as, t, at, W, X, au j
	_, _ = an, aq
	Y = m.G0
	b = Y - 48
	m.G0 = b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if w&8192 == 0 {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	g = Z + 98392
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn52871(m, b+24, ab+16, b+47)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	G = 0
	f = 4294967295
	c = 32
	H = j(v(n) >> (uint(c) % 64))
	h = n&f*1048577 + H ^ 1653893711
	K = j(v(h) >> (uint(c) % 64))
	L = j(v(o) >> (uint(c) % 64))
	N = h & f
	O = o & f
	P = N * O
	Q = j(v(P)>>(uint(c)%64)) + N*L
	R = Q&f + K*O
	*J(p.Add(a, v(u(b))+8)) = G*o + G*h + K*L + j(v(Q)>>(uint(c)%64)) + j(v(R)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = R<<(uint(c)%64) | P&f
	ad = *I(p.Add(a, u(g)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	q = *J(p.Add(a, v(u(b))+24))
	ar = *J(p.Add(a, v(u(b))+8))
	S = h - q*ar
	if v(S) < v(q) {
		goto g
	}
	T = q
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ae+base.I32_wrap_i64(S-T)<<2)), 0, 4)))
	if y == 0 {
		goto a
	}
	d = y
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if af != base.I32_wrap_i64(n) {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if ag != base.I32_wrap_i64(H) {
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if ah&1 == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+28))
	if A != 0 {
		goto j
	}
	U = 0
k:
	al = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427021, 1))))
	if am&128 == al {
		goto a
	}
	E = 0
	an = 18428536
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, E, i(18428536), 8)))))
	t = as + U
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, E, i(18428536), 8))), v(t))
	at = *J(p.Add(a, base.MemoryEA(m, 0, 18428544, 8)))
	if t <= at {
		goto a
	}
	*J(p.Add(a, k[50])) = t
a:
	ao = 0
	ap = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427021, 1))))
	if ap&64 == ao {
		goto e
	}
	F = 0
	aq = 18428440
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, F, i(18428440), 8)))))
	X = W + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, F, i(18428440), 8))), v(X))
	au = *J(p.Add(a, base.MemoryEA(m, 0, 18428448, 8)))
	if W < au {
		goto e
	}
	*J(p.Add(a, k[51])) = X
e:
	m.G0 = b + 48
	return
f:
	aa = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if w&16384 != aa {
		g = x + 98408
		goto c
	}
	g = x + 98376
	goto c
d:
	return
g:
	T = 0
	goto h
b:
	if z != 0 {
		d = z
		goto i
	}
	goto a
j:
	r = 0
	e = 0
	C = A
l:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+56+i(u(e)>>3))), 0, 1))))
	if i(u(ai)>>(uint(e&7)%32))&1 == 0 {
		s = r
		l = C
		goto m
	}
	Fn56994(m, l0, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, v(u(l0))+28))
	s = r + 1
	l = ak
m:
	D = e + 1
	if u(l) <= u(D) {
		U = s
		goto k
	}
	r = s
	e = D
	C = l
	goto l
}
func Fn57074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, S, D, o, h, E, T, q, U, V, r, s, W, c, b, k i
	var d, X, t, w, Y, x, F, l, y, G, z, H, K, e, Z, f i
	var A, L, B, aa, N, O, C, g, P, ab, Q, ac, R i
	var ad j
	n = 0
	S = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = n
	*J(p.Add(a, u(l0))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = *I(p.Add(a, u(l2)))
	if D == o {
		c = n
		b = n
		goto b
	}
	h = D - o
	E = h >> 2
	if u(E) < 1073741824 {
		goto e
	}
	Fn53493(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l1 == 0 {
		goto a
	}
	k = l1 << 2
	d = b + k
	if d == c {
		goto a
	}
	if l1 != 1 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = c - d
	if t == 0 {
		goto g
	}
	base.MemoryCopy(m, b, b+4, t)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = X
	return
h:
	*I(p.Add(a, u(l0))) = q
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, q, o, h)
i:
	*I(p.Add(a, v(u(l0))+4)) = s
	W = *I(p.Add(a, u(l0)))
	c = s
	b = W
	goto b
c:
	V = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = S
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = r
	Fn9058(m, r)
	a = m.M
j:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	return
e:
	q = Fn53492(m, l0, E, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto h
a:
	return
f:
	if d+4 != c {
		goto k
	}
	w = c + -4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if w == b {
		goto d
	}
	x = w - b
	if x == 0 {
		goto d
	}
	base.MemoryCopy(m, c-x, b, x)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = Y
	return
k:
	F = (c - d) >> 2
	if l1 == F {
		goto l
	}
	y = F
	z = l1
	l = y
	G = z
m:
	H = base.I32_rem_s(G, l)
	if H != 0 {
		y = H
		z = l
		l = y
		G = z
		goto m
	}
	K = b + l<<2
n:
	e = K + -4
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = e + k
	B = e
	f = A
	L = B
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aa
	N = 2
	O = (c - f) >> (uint(N) % 32)
	if l1 < O {
		goto p
	}
	C = b + (l1-O)<<(uint(N)%32)
q:
	if C != e {
		A = C
		B = f
		f = A
		L = B
		goto o
	}
	*I(p.Add(a, u(f))) = Z
	if e != b {
		K = e
		goto n
	}
	goto a
l:
	g = 0
r:
	P = b + g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = d + g
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(P))) = ac
	*I(p.Add(a, u(Q))) = ab
	if k+-4 == g {
		goto a
	}
	R = g + 4
	if R+d != c {
		g = R
		goto r
	}
	goto a
p:
	C = f + k
	goto q
}
func Fn57286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, h, o, q, r, c, F, G, s, H, K, L, N, e, O i
	var k, l, n, P, Q, R, T, U, V, W, X, Y, t, f i
	var d, w, x, y, z, A, C, D, Z, aa, ab, ac, ad, ae j
	E = m.G0
	g = E - 16
	m.G0 = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h<<(uint(o)%32) | h&q<<(uint(r)%32) | (i(u(h)>>(uint(r)%32))&q | i(u(h)>>(uint(o)%32)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	C = 4278190080
	D = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = d<<(uint(w)%64) | d&x<<(uint(y)%64) | (d&z<<(uint(A)%64) | d&C<<(uint(D)%64)) | (j(v(d)>>(uint(D)%64))&C | j(v(d)>>(uint(A)%64))&z | (j(v(d)>>(uint(y)%64))&x | j(v(d)>>(uint(w)%64))))
	c = Fn9012(m, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(G)
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0+39)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, u(c))) = ac
	s = Fn9646(m, g+4, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	if -1 < K {
		goto d
	}
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, v(u(l1))+24))
	Fn9018(m, L, N&2147483647)
	a = m.M
d:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = ad
	e = 8
	f = 24
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4))) = O
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	l = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = k<<(uint(f)%32) | k&l<<(uint(e)%32) | (i(u(k)>>(uint(e)%32))&l | i(u(k)>>(uint(f)%32)))
	n = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = n<<(uint(f)%32) | n&l<<(uint(e)%32) | (i(u(n)>>(uint(e)%32))&l | i(u(n)>>(uint(f)%32)))
	P = *I(p.Add(a, u(l1)))
	if P != 0 {
		goto e
	}
	t = 1
f:
	Fn9018(m, c, 32)
	a = m.M
	m.G0 = g + 16
	return t
a:
	return 0
c:
	t = base.B2i32(T<<16|U<<24|R<<8|Q == W)
	goto f
b:
	Y = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, c, 32)
	a = m.M
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 511, 1))))
	R = i(*B(p.Add(a, v(u(l0))+510)))
	T = i(*B(p.Add(a, v(u(l0))+509)))
	U = i(*B(p.Add(a, v(u(l0))+508)))
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, l0, 508)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn57324(m *base.Module, l0 int32) {
	a := m.M
	var A, c, C, D, E, F, G, H, K, g, L, N, O, P, h, Q i
	var R, S, T, l, W, X, Y, Z, n, aa, ab, ac, ad, o, d, q i
	var ae, af, ag, r, ah, ai, s, e, t, aj, ak, al, w, am, an, x i
	var ao, ap, y, aq, ar, b, as, at, au, av, aw i
	var ax, ay, az, f, z, aA j
	_ = ax
	A = m.G0
	c = A - 16
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459671, 1))))
	if C != 1 {
		goto k
	}
	Fn57327(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
k:
	E = base.AtomicLoad32_8u(m, l0, i(320))
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	ax = Fn57690(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 1
	base.AtomicStore32_8(m, l0, i(320), H)
	K = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if g == K {
		goto c
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if L&-2 != 2 {
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+1280))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18514432, 4)))
	if h == P {
		goto d
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if Q&-2 != 2 {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+1024))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	T = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18514444, 4)))
	if l == T {
		goto e
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if W&-2 != 2 {
		goto e
	}
	X = *I(p.Add(a, v(u(l0))+1536))
	Fn57688(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	Z = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18514456, 4)))
	if n == Z {
		goto f
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if aa&-2 != 2 {
		goto f
	}
	ab = *I(p.Add(a, v(u(l0))+1408))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *I(p.Add(a, v(u(l0))+644))
	if ad == 0 {
		goto l
	}
	o = 0
	d = o
	q = o
m:
	ae = *I(p.Add(a, v(u(l0))+640))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+d)), 0, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = q + 1
	ah = *I(p.Add(a, v(u(l0))+644))
	if u(r) < u(ah) {
		d = d + 4
		q = r
		goto m
	}
l:
	ai = *I(p.Add(a, v(u(l0))+836))
	if ai == 0 {
		goto g
	}
	s = 0
	e = s
	t = s
n:
	aj = *I(p.Add(a, v(u(l0))+832))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+e)), 0, 4)))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = t + 1
	am = *I(p.Add(a, v(u(l0))+836))
	if u(w) < u(am) {
		e = e + 4
		t = w
		goto n
	}
g:
	ay = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2568), 8)))))
	if ay == 0 {
		goto o
	}
	az = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2576), 8)))))
	if az != 0 {
		goto b
	}
o:
	an = 0
	x = *I(p.Add(a, k[52]))
	if x == an {
		goto h
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if ao&-2 != 2 {
		goto h
	}
	ap = 0
	y = *I(p.Add(a, k[53]))
	if y == ap {
		goto i
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	if aq&-2 != 2 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1000000
	ar = m.G0
	b = ar - 16
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if f < 1 {
		goto j
	}
	z = base.I64_div_u_s(f, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = z
	aA = z*3294967296 + f
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(aA)
	as = m.G1
p:
	at = Fn9094(m, b, b)
	a = m.M
	if at != -1 {
		goto j
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+28)), 0, 4)))
	if au == 27 {
		goto p
	}
j:
	m.G0 = b + 16
	goto g
a:
	return
i:
	Fn58989(m, 1469303, 513418, 1096)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 1469335, 513418, 1095)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto q
}
func Fn57681(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var W, b, o, q, X, Y, e, r, Z, s, t, h, w, x, y, z i
	var A, C, aa, ab, ac, D, ad, ae, af, ag, c, ah, ai, aj, l, ak i
	var d, al, am, an, E, ao i
	var F, G, K, ap, n, L, aq, ar, f, as, N, O, P, at, Q, au j
	var g, R, S, T, V j
	_, _ = ae, al
	W = m.G0
	b = W - 336
	m.G0 = b
	o = m.G4
	q = 10
d:
	X = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424932, 1))))
	if X != 1 {
		goto e
	}
	Y = m.G0
	e = Y - 16
	m.G0 = e
	r = Fn9115(m, 1, 1, e+8)
	a = m.M
	if r == 0 {
		goto f
	}
	Z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = r
	t = -1
g:
	m.G0 = e + 16
	if t != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	w = *I(p.Add(a, k[54]))
	if w != 0 {
		y = w
		goto i
	}
	x = 17643464
	*I(p.Add(a, k[54])) = x
	y = x
i:
	z = h >> 31
	A = h ^ z - z
	if 79 < u(A) {
		goto j
	}
	C = A
k:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(C<<1)), 9714976, 2))))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	ac = Fn9264(m, aa+9713392, ab)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = ac
	D = Fn57682(m, b+176, 1, 13420, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150416
	ae = Fn59015(m, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = 100000000
	ag = m.G0
	c = ag - 16
	m.G0 = c
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8)))
	if n < 1 {
		goto b
	}
	L = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = L
	aq = L*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(aq)
	ah = m.G1
l:
	ai = Fn9094(m, c, c)
	a = m.M
	if ai != -1 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah+28)), 0, 4)))
	if aj == 27 {
		goto l
	}
b:
	m.G0 = c + 16
	*I(p.Add(a, u(o))) = h
	E = q + -1
	if E != 0 {
		q = E
		goto d
	}
	Fn58989(m, 1080721, 505084, 388)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 336
	return
m:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	g = au + l2
	if g < 1000000 {
		T = g
		V = Q
		goto n
	}
	R = 1000000
	S = base.I64_div_u_s(g, R)
	T = g - S*R
	V = S + Q
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = base.I32_wrap_i64(T) * 1000
	goto c
e:
	l = b + 160
	ak = m.G0
	d = ak - 16
	m.G0 = d
	if l == 0 {
		goto o
	}
	al = Fn9092(m, 0, d)
	a = m.M
	at = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = at
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	an = base.I32_div_s(am, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.I64_extend_i32_s(an)
o:
	m.G0 = d + 16
	goto m
h:
	ar = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	f = l2*1000 + ar
	if f < 1000000000 {
		P = f
		goto p
	}
	as = *J(p.Add(a, u(l0)))
	N = 1000000000
	O = base.I64_div_u_s(f, N)
	*J(p.Add(a, u(l0))) = as + O
	P = f - O*N
p:
	*U(p.Add(a, v(u(l0))+8)) = u(P)
	goto c
f:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = s
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	G = 1000000000
	K = base.I64_div_u_s(F, G)
	*J(p.Add(a, u(l0))) = K
	ap = F - K*G
	*U(p.Add(a, v(u(l0))+8)) = u(ap)
	t = s
	goto g
j:
	C = 0
	goto k
a:
	return
}
func Fn57730(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, q, z, e, A, C, r, ab, ac, g, ad, c i
	var s, ae, af, h, t, D, d, w, E, F, G, f, x, J, ag, j i
	var K, L, N, l, O, P, Q, ah, ai, aj, ak, n, R, T, U, o i
	var V, W, X, al, am, an, ao, ap i
	_, _ = ai, am
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = Fn57716(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	q = 0
	z = (q - Z) & l0
	e = *I(p.Add(a, k[47]))
	A = z + (e - y<<1)
	C = A + -8
	r = q - e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-7)), 0, 1))))
	g = C&r + ab<<8 + ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if ad < q {
		goto d
	}
	if l0 == g {
		goto b
	}
	c = g
e:
	s = c & r
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	h = ae<<8 | af
	if u(e) <= u(h) {
		goto f
	}
	if h != 0 {
		goto g
	}
	t = 0
h:
	if l0 != t {
		c = t
		goto e
	}
	J = c
i:
	m.G0 = b + 64
	return J
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 34, 4)))
	R = 24
	T = 65280
	U = 8
	o = *I(p.Add(a, v(u(s))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(V)%32) | o&W<<(uint(X)%32) | (i(u(o)>>(uint(X)%32))&W | i(u(o)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(R)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	al = *I(p.Add(a, k[48]))
	am = Fn9386(m, al, 1557723, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	K = 24
	L = 65280
	N = 8
	l = *I(p.Add(a, v(u(w))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j<<(uint(K)%32) | j&L<<(uint(N)%32) | (i(u(j)>>(uint(N)%32))&L | i(u(j)>>(uint(K)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = D & d
	ah = *I(p.Add(a, k[48]))
	ai = Fn9386(m, ah, 1557723, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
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
d:
	if l0 == g {
		goto b
	}
	D = e + -1
	d = g
k:
	w = d & r
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	if G != 0 {
		goto l
	}
	f = 0
m:
	if u(e) <= u(f) {
		goto j
	}
	if f != 0 {
		goto n
	}
	x = 0
o:
	if l0 != x {
		d = x
		goto k
	}
	J = d
	goto i
g:
	t = s + h
	goto h
l:
	f = D & (d + G)
	goto m
n:
	x = w + f
	goto o
}
func Fn58113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, X, Y, aP, aQ, aR j
	var aS, b, x, h, aT, c, aU, aV, aW, aX, aY, aZ, Z, a0, l, a1 i
	var a2, a3, a4, a5, a6, a7, aa, ab, a8, a9, ac, ad, ae, g, f, n i
	var o, af, ag, ah, ai, ba, y, bb, q, aj, bc, z, ak, al, bd, am i
	var A, an, be, ao, ap, aq, bf, ar, as, at, C, D, r, au, E, av i
	var F, G, bg, K, aw, bh, bi, bj, bk, bl, bm, bn, bo, d, ax, L i
	var ay, az, bp, bq, s, aA, aB, aC, N, O, aD, aE, P, br, aF, bs i
	var Q, bt, bu, e, aG, R, aH, aI, bv, bw, t, aJ, aK, aL, S, T i
	var aM, aN, W, bx, aO, by i
	_, _, _, _, _, _, _ = aQ, a0, a6, bn, bs, bt, by
	w = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = 1
	*I(p.Add(a, v(u(l0))+216)) = 101221
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1028, 4)))
	*I(p.Add(a, u(b))) = h
	base.MemoryFill(m, b+4, i(0), i(40))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(b))+44)) = aT
	*I(p.Add(a, v(u(h))+184)) = b
	c = Fn58111(m, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 62, 1))))
	if aV&16 == 0 {
		goto l
	}
	Fn53909(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	Fn52872(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if aZ&16 == aY {
		goto e
	}
	Z = 0
	a0 = 18427480
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(18427480), 8)))))
	Y = X + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Z, i(18427480), 8))), v(Y))
	aP = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if X < aP {
		goto e
	}
	*J(p.Add(a, k[55])) = Y
e:
	aQ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	l = *I(p.Add(a, u(c)))
	a1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(a1))
	a2 = base.AtomicLoad32_8u(m, l, i(28))
	if a2 != 1 {
		goto d
	}
	a3 = 0
	base.AtomicStore32_8(m, l, i(28), a3)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = a7 + 1
d:
	aa = 1
	ab = Fn54183(m, h, l1, 0, c, l2, x, aa, aa, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ab == 10 {
		goto m
	}
	Fn53890(m, c, 1, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = ab
f:
	*I(p.Add(a, v(u(l0))+232)) = 0
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	bt = Fn46843(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto g
	}
	e = b + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 0
	aG = *I(p.Add(a, v(u(e))+8))
	R = *I(p.Add(a, v(u(e))+4))
	aH = (aG - R) >> 2
	if u(aH) < 3 {
		S = aG
		T = R
		aM = aH
		goto n
	}
	aI = R
o:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	Fn9058(m, bv)
	a = m.M
	bw = *I(p.Add(a, v(u(e))+4))
	t = bw + 4
	*I(p.Add(a, v(u(e))+4)) = t
	aJ = *I(p.Add(a, v(u(e))+8))
	aK = 2
	aL = (aJ - t) >> (uint(aK) % 32)
	if u(aK) < u(aL) {
		aI = t
		goto o
	}
	S = aJ
	T = t
	aM = aL
n:
	switch aM + -1 {
	case 0:
		aN = 512
		goto h
	case 1:
		goto p
	default:
	}
q:
	if T == S {
		goto r
	}
	W = T
s:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, bx)
	a = m.M
	aO = W + 4
	if aO != S {
		W = aO
		goto s
	}
r:
	by = Fn52881(m, e)
	a = m.M
	m.G0 = b + 80
	return Q
t:
	Q = 10
	goto f
a:
	bm = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = Fn46843(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto g
	}
	d = b + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	ax = *I(p.Add(a, v(u(d))+8))
	L = *I(p.Add(a, v(u(d))+4))
	ay = (ax - L) >> 2
	if u(ay) < 3 {
		N = ax
		O = L
		aD = ay
		goto u
	}
	az = L
v:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	Fn9058(m, bp)
	a = m.M
	bq = *I(p.Add(a, v(u(d))+4))
	s = bq + 4
	*I(p.Add(a, v(u(d))+4)) = s
	aA = *I(p.Add(a, v(u(d))+8))
	aB = 2
	aC = (aA - s) >> (uint(aB) % 32)
	if u(aB) < u(aC) {
		az = s
		goto v
	}
	N = aA
	O = s
	aD = aC
u:
	switch aD + -1 {
	case 0:
		aE = 512
		goto i
	case 1:
		goto w
	default:
	}
x:
	if O == N {
		goto y
	}
	P = O
z:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, br)
	a = m.M
	aF = P + 4
	if aF != N {
		P = aF
		goto z
	}
y:
	bs = Fn52881(m, d)
	a = m.M
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
g:
	return 0
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if ac == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4)))
	ae = c + 180
	if ad == ae {
		goto b
	}
	g = c
	f = ac
	n = ad
	o = ae
A:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 2))))
	if ag&15360 == 0 {
		C = g
		D = f
		r = o
		goto c
	}
	ah = ag & 1023
	if ah == 0 {
		C = g
		D = f
		r = o
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	y = 0
B:
	if ai == f {
		goto j
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+y<<2)), 0, 4)))
	q = ai
C:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if aj == 0 {
		goto D
	}
	bc = *I(p.Add(a, v(u(q))+12))
	z = 0
E:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bc+z<<2)), 0, 4)))
	if ak == 0 {
		goto F
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 2))))
	am = bd & 1023
	if am == 0 {
		aq = al
		goto G
	}
	A = al
	an = am
H:
	be = Fn9478(m, A)
	a = m.M
	ao = A + be + 1
	ap = an + -1
	if ap != 0 {
		A = ao
		an = ap
		goto H
	}
	aq = ao
G:
	bf = Fn9471(m, bb, aq)
	a = m.M
	if bf == 0 {
		goto I
	}
F:
	ar = z + 1
	if ar != aj {
		z = ar
		goto E
	}
D:
	as = *I(p.Add(a, v(u(q))+4))
	if as == f {
		goto j
	}
	q = as
	goto C
J:
	Fn54275(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn54272(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn54110(m, b+48, 1, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn53890(m, c, 1, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto t
k:
	if aw == 0 {
		goto J
	}
	Fn53890(m, c, 1, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Q = 112
	goto f
b:
	aw = 0
	goto k
c:
	au = *I(p.Add(a, v(u(n))+4))
	if au == 0 {
		goto K
	}
	E = au
L:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if av != 0 {
		E = av
		goto L
	}
	K = E
M:
	if K != r {
		g = C
		f = D
		n = K
		o = r
		goto A
	}
	goto b
N:
	C = g
	D = f
	r = o
	goto c
j:
	at = y + 1
	if at != ah {
		y = at
		goto B
	}
	goto N
I:
	aw = 1
	goto k
K:
	F = n
O:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != bg {
		F = G
		goto O
	}
	K = G
	goto M
i:
	*I(p.Add(a, v(u(d))+16)) = aE
	goto x
w:
	aE = 1024
	goto i
h:
	*I(p.Add(a, v(u(e))+16)) = aN
	goto q
p:
	aN = 1024
	goto h
}
func Fn58481(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, h, c, H, f, K, t, w, l, o, L, N, O, P, x, Q i
	var R, S, T, V, n, y, q, W, X, Y, Z, r, g, z, aa, d i
	var ab, ac, ad, ae, A, af, ag, C, ah, D, E, ai, aj, e, ak i
	var s, F, al j
	_, _, _, _, _, _ = S, X, Y, af, ai, aj
	G = m.G0
	h = G - 16
	m.G0 = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))))
	if H != 0 {
		goto g
	}
	f = 10
	K = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18426996, 4)))
	if t == K {
		e = f
		goto a
	}
	w = t
	l = 1
	o = 0
h:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426988), 4)))))
	if w <= L {
		goto b
	}
	N = 0
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, N, i(18426988), 4))), base.Ui32(i(1))))
	P = *I(p.Add(a, k[56]))
	if P <= O {
		goto i
	}
	x = 1
	*B(p.Add(a, v(u(c))+239)) = b(x)
	Q = 0
	R = *I(p.Add(a, k[57]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = R
	if o&x == Q {
		goto j
	}
	S = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426992), 4))), base.Ui32(i(1))))
j:
	T = 0
	V = *I(p.Add(a, k[58]))
	if V == T {
		e = f
		goto a
	}
	n = *I(p.Add(a, k[59]))
	if u(n) < 21 {
		q = n
		goto c
	}
	if l != 2 {
		q = n
		goto c
	}
	y = n + -1
	*I(p.Add(a, k[59])) = y
	q = y
c:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426992), 4)))))
	if W != 0 {
		e = f
		goto a
	}
	*I(p.Add(a, k[59])) = i(u(q) >> 1)
	e = f
a:
	m.G0 = h + 16
	return e
g:
	Fn58989(m, 534555, 517898, 119)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426992), 4))), base.Ui32(i(1))))
	e = 12
	goto a
m:
	ai = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426992), 4))), base.Ui32(i(1))))
	e = f
	goto a
b:
	if o&1 != 0 {
		goto n
	}
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426992), 4))), base.Ui32(i(1))))
n:
	*I(p.Add(a, v(u(c))+216)) = 1007567
	Z = 0
	r = *I(p.Add(a, k[59]))
	g = *I(p.Add(a, k[58]))
	if g == Z {
		goto d
	}
	if u(r) <= u(g) {
		goto d
	}
	*I(p.Add(a, k[59])) = g
	z = g
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.I64_extend_i32_u(z) * 1000
	aa = m.G0
	d = aa - 16
	m.G0 = d
	s = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	if s < 1 {
		goto e
	}
	F = base.I64_div_u_s(s, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
	al = F*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(al)
	ab = m.G1
p:
	ac = Fn9094(m, d, d)
	a = m.M
	if ac != -1 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+28)), 0, 4)))
	if ad == 27 {
		goto p
	}
e:
	m.G0 = d + 16
	ae = *I(p.Add(a, k[58]))
	A = ae
q:
	*I(p.Add(a, v(u(c))+216)) = 9359917
	if A == 0 {
		goto f
	}
	if u(l) < 2 {
		goto f
	}
	af = 0
	ag = *I(p.Add(a, k[59]))
	*I(p.Add(a, k[59])) = ag + 1
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	if C == 0 {
		goto r
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(6288), 4)))))
	if ah != 0 {
		goto l
	}
r:
	D = 1
	E = *I(p.Add(a, k[56]))
	if E != 0 {
		w = E
		l = l + D
		o = D
		goto h
	}
	goto m
i:
	X = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426988), 4))), base.Ui32(i(1))))
	goto b
d:
	if r == 0 {
		A = g
		goto q
	}
	z = r
	goto o
k:
	return 0
}
func Fn58703(m *base.Module, l0 int32) {
	a := m.M
	var E, c, F, g, r, G, K, L, d, N, O, P, Q, l, R, S i
	var T, U, s, e, t, n, V, w, o, x, y, z, f, W, X, Y i
	var Z, A, q, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao i
	var C, D, ap j
	_, _, _, _, _, _, _, _ = T, W, Y, ad, af, ai, al, an
	E = m.G0
	c = E - 80
	m.G0 = c
	if 50799999 < u(l0+50800016) {
		g = l0
		goto e
	}
	F = base.I32_rem_u_s(-17-l0, i(127))
	g = F + 1
e:
	r = c + 64
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = C
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = C
	K = 1
	*H(p.Add(a, v(u(c))+52)) = h(K)
	*I(p.Add(a, v(u(c))+48)) = g
	*I(p.Add(a, v(u(c))+44)) = g
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18514344, 4)))
	d = Fn58700(m, c, g, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*I(p.Add(a, u(r))) = d
	O = Fn57620(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	l = Fn57600(m, d, 51, 444, Q, -1, c+43)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+43)))
	if S != 0 {
		goto f
	}
	T = Fn57601(m, d, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	an = Fn52847(m, c+44)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		m.G0 = c + 80
		return
	}
c:
	return
a:
	ak = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn52847(m, c+44)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
f:
	s = 1
	e = *I(p.Add(a, k[47]))
	t = e << (uint(s) % 32)
	n = Fn9060(m, s, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	*I(p.Add(a, u(c))) = n + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = t + -1
	w = c + 76
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(o) < u(e) {
		goto d
	}
	x = *I(p.Add(a, u(c)))
	y = (x + e + -1) & (0 - e)
	z = y - x
	if u(o-e) < u(z) {
		goto d
	}
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, u(w))) = o - z
d:
	f = *I(p.Add(a, u(c)))
	if f != 0 {
		goto h
	}
g:
	W = Fn57604(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn57601(m, d, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 1687262212
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4))) = e
	A = f + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = f - n
	q = 0
	*I(p.Add(a, v(u(c))+36)) = q
	D = 0
	*J(p.Add(a, v(u(c))+28)) = D
	*I(p.Add(a, v(u(c))+12)) = q
	*B(p.Add(a, v(u(c))+8)) = b(q)
	*J(p.Add(a, u(c))) = 2207613190656
	aa = Fn57613(m, c, d, l, f, D, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 10 {
		goto i
	}
	Fn58989(m, 795263, 515630, 1028)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = Fn57595(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn57604(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(A)))
	Fn9058(m, f-ah)
	a = m.M
	ai = Fn57601(m, d, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn58710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, c, e, S, k, G, T, V, z, l, b, H, A, K, n i
	var L, B, W, X, C, D, g, o, q, N, Y, r, O, d, s, t i
	var w, Z, h, x, aa, ab, ac, ad, ae, y, E, P i
	var af f
	var ag j
	if l1 == 1 {
		c = 2
		goto b
	}
	if l1&(l1+-1) != 0 {
		goto i
	}
	c = l1
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto j
	}
	if u(e) <= u(c) {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(S), af)))
	if u(e) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto c
	}
	if u(k) < 2 {
		goto k
	}
	G = i(1) << (uint(32-base.I32_clz(k+-1)) % 32)
l:
	z = G
m:
	if u(z) < u(c) {
		goto n
	}
	l = z
o:
	if u(e) <= u(l) {
		goto a
	}
	if l == 0 {
		goto p
	}
	b = l
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	n = b << 2
	L = (n + 7) & -8
	ag = j(*U(p.Add(a, v(u(A))+28)))
	if v(base.I64_extend_i32_u(K)+base.I64_extend_i32_u(L)) <= v(ag) {
		C = A
		D = K
		goto d
	}
	B = Fn59052(m, H, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if B != 0 {
		goto q
	}
	g = 0
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = g
	if n == 0 {
		goto s
	}
	base.MemoryFill(m, g, i(0), n)
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = base.I32_popcnt(b)
	if 1 < u(N) {
		goto t
	}
	r = q & (b + -1)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+r<<2)), 0, 4))) = l0 + 12
	O = *I(p.Add(a, u(o)))
	if O == 0 {
		goto a
	}
	d = O
	s = o
	t = r
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(N) {
		goto v
	}
	h = w & (b + -1)
g:
	if h != t {
		goto w
	}
	y = d
	E = t
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if P != 0 {
		d = P
		s = y
		t = E
		goto u
	}
a:
	return
i:
	Q = Fn7927(m, l1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = Q
		goto b
	}
e:
	return
p:
	*J(p.Add(a, u(l0))) = 0
	goto a
c:
	T = Fn7927(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	z = T
	goto m
k:
	G = k
	goto l
n:
	l = c
	goto o
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4))) = D + L
	g = C + D
	goto r
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 40, 4)))
	C = B
	D = X
	goto d
t:
	if u(q) < u(b) {
		r = q
		goto f
	}
	Y = base.I32_rem_u_s(q, b)
	r = Y
	goto f
v:
	if u(w) < u(b) {
		h = w
		goto g
	}
	Z = base.I32_rem_u_s(w, b)
	h = Z
	goto g
w:
	x = g + h<<2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aa == 0 {
		*I(p.Add(a, u(x))) = s
		y = d
		E = h
		goto h
	}
	ab = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = ab
	ac = *I(p.Add(a, u(x)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(d))) = ad
	ae = *I(p.Add(a, u(x)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = d
	y = s
	E = t
	goto h
}
func Fn58898(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var E, F, G, H, b, f, K, g, L, h, N, O, P, Q, l, R i
	var S, c, n, T, o, U, q, W i
	var r, s, t, X, w, x, Y, Z, d, aa, y, z, A, ab, C, D j
	var ac, ad, e, ae j
	_, _, _, _, _, _, _ = K, L, N, O, T, U, W
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4))) = 343840
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if E != 0 {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 237, 1))))
	if F != 1 {
		goto g
	}
f:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	r = Fn57512(m, G, l0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18427040, 4)))
	if r != 0 {
		goto h
	}
	if b&16 == 0 {
		goto a
	}
	f = 0
	K = 18442840
	s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(18442840), 8)))))
	t = s + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(18442840), 8))), v(t))
	X = *J(p.Add(a, base.MemoryEA(m, 0, 18442848, 8)))
	if s < X {
		goto a
	}
	*J(p.Add(a, k[62])) = t
a:
	*I(p.Add(a, v(u(l1))+216)) = 9359917
	return
g:
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	Q = *I(p.Add(a, k[63]))
	switch Q + -1 {
	case 0:
		l = base.B2i32(P != 3)
		goto c
	case 1:
		goto i
	default:
		goto a
	}
b:
	return
h:
	if b&32 == 0 {
		goto d
	}
	g = 0
	L = 18442936
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(18442936), 8)))))
	x = w + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, g, i(18442936), 8))), v(x))
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 18442944, 8)))
	if w < Y {
		goto d
	}
	*J(p.Add(a, k[60])) = x
d:
	if b&64 == 0 {
		goto a
	}
	h = 0
	N = 18443032
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, h, i(18443032), 8)))))
	d = Z + r
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, h, i(18443032), 8))), v(d))
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 18443040, 8)))
	if d <= aa {
		goto a
	}
	*J(p.Add(a, k[61])) = d
	goto a
c:
	R = *I(p.Add(a, k[64]))
	y = Fn57512(m, R, l0, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = *I(p.Add(a, k[65]))
	if y != 0 {
		goto j
	}
	if c&16 == 0 {
		goto a
	}
	n = 0
	T = 18442840
	z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(18442840), 8)))))
	A = z + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, n, i(18442840), 8))), v(A))
	ab = *J(p.Add(a, k[62]))
	if z < ab {
		goto a
	}
	*J(p.Add(a, k[62])) = A
	goto a
i:
	l = 0
	goto c
j:
	if c&32 == 0 {
		goto e
	}
	o = 0
	U = 18442936
	C = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(18442936), 8)))))
	D = C + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(18442936), 8))), v(D))
	ac = *J(p.Add(a, k[60]))
	if C < ac {
		goto e
	}
	*J(p.Add(a, k[60])) = D
e:
	if c&64 == 0 {
		goto a
	}
	q = 0
	W = 18443032
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(18443032), 8)))))
	e = ad + y
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, q, i(18443032), 8))), v(e))
	ae = *J(p.Add(a, k[61]))
	if e <= ae {
		goto a
	}
	*J(p.Add(a, k[61])) = e
	goto a
}
func Fn58970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, f, g, y, z, A, h, C, D, c, E, F, d, l, n i
	var o, q, G, H, K, L, N, k, O, P, r, e, s, t, w, Q i
	var R, S, T i
	var U, V, W j
	x = m.G0
	b = x - 48
	m.G0 = b
	if l3 == l4 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l4
	*I(p.Add(a, v(u(b))+32)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 127
	*I(p.Add(a, v(u(b))+40)) = 501171
	U = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+24)) = U
	f = l0 + 44
	g = 0
	y = Fn53750(m, b+32, f, 2, g, g, b+24, l5, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l2
	*I(p.Add(a, v(u(b))+44)) = 127
	*I(p.Add(a, v(u(b))+40)) = 501171
	V = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = V
	h = 0
	C = Fn53750(m, b+32, f, 2, h, h, b+16, l5, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	Fn54504(m, c+70, A+44, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn53320(m, c+60, l2, l4, 0, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	l = 24
	n = 65280
	o = 8
	q = d<<(uint(l)%32) | d&n<<(uint(o)%32) | (i(u(d)>>(uint(o)%32))&n | i(u(d)>>(uint(l)%32)))
	if q == -1 {
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 85, 1))))
	if u(G<<8|H) <= 37 {
		goto d
	}
c:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((K+-1)&(c+80)) <= 37 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = L + -1
	if l1 == 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(b))+36)) = N
	*I(p.Add(a, v(u(b))+32)) = l2
	*I(p.Add(a, v(u(b))+44)) = 52
	*I(p.Add(a, v(u(b))+40)) = 501370
	W = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = W
	k = 0
	O = Fn53750(m, b+32, f, 2, k, k, b+8, l5, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 4)))
	s = 24
	t = 65280
	w = 8
	Fn57541(m, r+42, e<<(uint(s)%32)|e&t<<(uint(w)%32)|(i(u(e)>>(uint(w)%32))&t|i(u(e)>>(uint(s)%32)))+-1, 4, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	m.G0 = b + 48
	return q
e:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 254604, 510481, 1001)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, c, x, y, z, A, B, C, D, E, F, g, G, k, K i
	var L, N, O, l, P, Q, d, R, S, T, U, n, V, W, o, f i
	var X, Y, Z, aa, q, ab, ac, ad, ae, af, r, e, ag, ah, ai, aj i
	var s, ak, al, am i
	var an, ao, t j
	w = m.G0
	b = w - 32
	m.G0 = b
	c = l3 - l2
	if c < 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if c <= x {
		goto e
	}
d:
	y = Fn60648(m, l4, c, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
e:
	if c < 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if c <= A {
		goto g
	}
f:
	B = Fn60648(m, l5, c, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if D < 1 {
		goto c
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = g
	G = *I(p.Add(a, u(l6)))
	if g < G {
		goto b
	}
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	K = *I(p.Add(a, v(u(l1))+28))
	if K < k {
		goto i
	}
	an = *J(p.Add(a, v(u(l1))+32))
	t = an + base.I64_extend_i32_u(k)
j:
	l = base.I32_wrap_i64(t)
	if l3 <= l {
		goto b
	}
	P = Fn60581(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*H(p.Add(a, v(u(b))+20)) = h(P)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if d < -1 {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if d < R {
		n = d
		goto l
	}
k:
	S = Fn60648(m, l4, d+1, l6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	U = *I(p.Add(a, v(u(l4))+4))
	n = U
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V+n<<2)), 0, 4))) = l
	W = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = W + 1
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = b + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	*I(p.Add(a, v(u(b))+24)) = f
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(b))+16)) = f
	Y = m.T0[X].(func(*base.Module, i) i)(m, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+12)) = aa
	q = Fn60056(m, o, b+12, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ac <= -1 {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = ad
o:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if e < -1 {
		goto p
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if e < ag {
		s = e
		goto q
	}
p:
	ah = Fn60648(m, l5, e+1, l6)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto r
	}
	aj = *I(p.Add(a, v(u(l5))+4))
	s = aj
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+s<<2)), 0, 4))) = r
	al = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, v(u(l5))+4)) = al + 1
r:
	am = *I(p.Add(a, u(l6)))
	if am < 1 {
		goto h
	}
	goto b
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if 0 < E {
		goto b
	}
	goto c
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	ao = m.T0[N].(func(*base.Module, i) j)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = ao
	goto j
n:
	ae = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	r = af
	goto o
}
func Fn59909(m *base.Module, l0 int32) float64 {
	c := m.M
	var A, j, B, C, D, f, b, a, k, l, n, o, h, q, r, E i
	var s, t i
	var w, x, y, z, e, g d
	if 55295 < u(l0) {
		goto c
	}
	A = i(*H(p.Add(c, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
	f = A<<2 + l0&31
b:
	w = d(-1.23456789e+08)
	b = i(*H(p.Add(c, base.MemoryEA(m, v(u(f<<1)), 11355840, 2))))
	if u(b) < 64 {
		g = w
		goto a
	}
	a = i(u(b) >> 6)
	if 703 < u(b) {
		goto d
	}
	return base.F64_convert_i32_u(a + -1)
c:
	if 65535 < u(l0) {
		goto e
	}
	if u(l0) < 56320 {
		goto f
	}
	j = 0
g:
	B = i(*H(p.Add(c, base.MemoryEA(m, v(u(j+i(u(l0)>>4)&268435454)), 11355840, 2))))
	f = B<<2 + l0&31
	goto b
e:
	if 1114111 < u(l0) {
		f = 4876
		goto b
	}
	C = i(*H(p.Add(c, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
	D = i(*H(p.Add(c, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+C<<1)), 11355840, 2))))
	f = D<<2 + l0&31
	goto b
f:
	j = 640
	goto g
a:
	return g
d:
	if !(1343 < u(b)) {
		return base.F64_convert_i32_u(a + -11)
	}
	if !(11263 < u(b)) {
		return base.F64_convert_i32_u(a + -21)
	}
	if !(30719 < u(b)) {
		return base.F64_div(base.F64_convert_i32_s(i(u(a)>>4)+-12), base.F64_convert_i32_u(a&15+1))
	}
	if 49151 < u(b) {
		goto h
	}
	k = a & 31
	l = 2
	n = k + l
	x = base.F64_convert_i32_u(i(u(a)>>5) + -14)
	if u(k) < u(l) {
		q = n
		e = x
		goto i
	}
	o = n
	y = x
j:
	z = base.F64_mul(y, d(10000))
	h = o + -4
	if 3 < u(h) {
		o = h
		y = z
		goto j
	}
	q = h
	e = z
i:
	switch q {
	default:
		g = e
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
h:
	if 51455 < u(b) {
		goto n
	}
	r = 2
	E = *I(p.Add(c, base.MemoryEA(m, v(u(a&3<<(uint(r)%32))), 11475848, 4)))
	return base.F64_convert_i32_u(E * (i(u(a)>>(uint(r)%32)) + -191))
k:
	return base.F64_mul(e, d(10))
l:
	return base.F64_mul(e, d(100))
m:
	return base.F64_mul(e, d(1000))
n:
	if !(52991 < u(b)) {
		s = 1
		return base.F64_div(base.F64_convert_i32_u(a<<(uint(s)%32)&6|s), base.F64_convert_i32_u(i(20)<<(uint(i(u(a+-804)>>2))%32)))
	}
	if 54015 < u(b) {
		g = w
		goto a
	}
	t = 1
	g = base.F64_div(base.F64_convert_i32_u(a<<(uint(t)%32)&6|t), base.F64_convert_i32_u(i(32)<<(uint(i(u(a+-828)>>2))%32)))
	goto a
}
func Fn60234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, G, c, d, n, b, o, j, q, e, r, f, g, H, s, t i
	var K, L, N, O, w, P, x, Q, R, y, z, A, C, D, S, T i
	var E, U, h, V, F, W, X, Y, Z, aa i
	_ = Z
	l = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	if l < l1 {
		goto f
	}
	d = l
g:
	n = 1114111
	if d < n {
		goto h
	}
	b = n
i:
	o = 0
	if o < l2 {
		goto j
	}
	j = o
k:
	q = 1114111
	if j < q {
		goto l
	}
	e = q
m:
	if u(e) <= u(d) {
		goto n
	}
	r = 1
	f = e + r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g&r == 0 {
		goto c
	}
	if g == 1 {
		t = -2
		goto o
	}
	H = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(H+g<<2+-8)), 0, 4)))
	if b < s {
		goto c
	}
	t = s
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if K|L != 0 {
		goto c
	}
	N = i(*B(p.Add(a, v(u(l0))+20)))
	if N&1 != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+8))
	w = O + g<<2
	if t != b {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 4))) = f
	if f != 1114112 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = P + -1
a:
	h = *I(p.Add(a, v(u(l0))+36))
	if h == 0 {
		goto d
	}
	if h == 11206224 {
		goto e
	}
	V = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if F == V {
		goto q
	}
	W = *I(p.Add(a, k[66]))
	m.T0[F].(func(*base.Module, i, i))(m, W, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
e:
	*J(p.Add(a, v(u(l0))+36)) = 0
d:
	m.G0 = c + 16
	return l0
f:
	d = l1
	goto g
h:
	b = d
	goto i
n:
	if b != e {
		goto d
	}
	Z = Fn60237(m, l0, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto d
j:
	j = l2
	goto k
l:
	e = j
	goto m
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1114112
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = b
	Fn60236(m, l0, c+4, 2, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto d
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4))) = b
	x = *I(p.Add(a, v(u(l0))+16))
	if 1114110 < l2 {
		goto r
	}
	Q = Fn60235(m, l0, x+2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = 1
	*I(p.Add(a, v(u(l0))+16)) = y + z
	A = *I(p.Add(a, v(u(l0))+8))
	C = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(A+y<<(uint(C)%32))), 0, 4))) = f
	D = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = D + z
	*I(p.Add(a, base.MemoryEA(m, v(u(A+D<<(uint(C)%32))), 0, 4))) = 1114112
	goto a
r:
	S = Fn60235(m, l0, x+1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = E + 1
	U = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+E<<2)), 0, 4))) = 1114112
	goto a
b:
	return 0
q:
	Fn9058(m, h)
	a = m.M
	goto e
}
func Fn60245(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, g, q, h, r, s, e, t, w, x, c, y, j, z, A i
	var f, B, C, D, l, E, F, G, d, H, n, K, L, N i
	o = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = l0 + 52
	if b == g {
		goto c
	}
	if b == 11206224 {
		goto c
	}
	q = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == q {
		goto f
	}
	r = *I(p.Add(a, k[66]))
	m.T0[h].(func(*base.Module, i, i))(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == g {
		goto d
	}
	if c == 11206224 {
		goto d
	}
	y = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if j == y {
		goto h
	}
	z = *I(p.Add(a, k[66]))
	m.T0[j].(func(*base.Module, i, i))(m, z, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f == 0 {
		goto i
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l == 0 {
		goto j
	}
	E = Fn60328(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn60393(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto k
	}
	if d == 11206224 {
		goto e
	}
	H = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == H {
		goto l
	}
	K = *I(p.Add(a, k[66]))
	m.T0[n].(func(*base.Module, i, i))(m, K, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	*J(p.Add(a, v(u(l0))+36)) = 0
k:
	return l0
l:
	Fn9058(m, d)
	a = m.M
	goto e
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9058(m, b)
	a = m.M
	goto c
b:
	return 0
h:
	Fn9058(m, c)
	a = m.M
	goto d
	goto b
}
func Fn60328(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, c, g, h, j, b, l, e, n, o, q, r, s i
	_ = r
	f = m.G0
	d = l0 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if c == 0 {
		goto c
	}
	if c == d {
		goto c
	}
	g = Fn60245(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn60393(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == 11206224 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if b == l0+192 {
		goto a
	}
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if e == l {
		goto d
	}
	n = *I(p.Add(a, k[66]))
	m.T0[e].(func(*base.Module, i, i))(m, n, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	r = Fn60245(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
b:
	return 0
d:
	Fn9058(m, b)
	a = m.M
	goto a
e:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn61084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var O, q, P, c, Q, R, S, T, f, V, r, W, s, t, X, Y i
	var w, Z, g, x, y, aa, h, ab, ac, ad, ae, af, ag, e, z, A i
	var C, l, D, o, ah, ai, E, aj, F, ak, al, am, an, ao, G, ap i
	var J, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, K, L, n, aG, aH, aI, aJ, aK, aL, aM, aN, N, aO, aP, aQ i
	var aR i
	var d, aS, aT, aU, aV, aW, aX, aY j
	_, _, _, _, _, _ = ar, ax, aD, aM, aP, aR
	O = l0
	d = l3
	q = l4
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18527620, 4)))
	if Q != 1 {
		goto c
	}
	R = *I(p.Add(a, k[67]))
	f = R
d:
	V = m.G1
	r = V + 496
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 268, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 312, 4)))
	if X == 0 {
		l = t
		goto e
	}
	Y = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 312, 4)))
	if w != 0 {
		goto f
	}
	C = 0
g:
	l = C + t
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(O)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(D)
	o = 8
	ah = i(u(D) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(f)
	ai = i(u(f) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(ai)
	E = 16
	aj = i(u(f) >> (uint(E) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(aj)
	F = 24
	ak = i(u(f) >> (uint(F) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(ak)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(d)
	aS = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+12)) = b(aS)
	*B(p.Add(a, v(u(c))+8)) = b(q)
	al = i(u(q) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(al)
	aT = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+11)) = b(aT)
	aU = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+10)) = b(aU)
	aV = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+9)) = b(aV)
	aW = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+15)) = b(aW)
	aX = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+14)) = b(aX)
	aY = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+13)) = b(aY)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(l)
	am = i(u(l) >> (uint(E) % 32))
	*B(p.Add(a, v(u(c))+18)) = b(am)
	an = i(u(l) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+19)) = b(an)
	ao = i(u(l) >> (uint(F) % 32))
	*B(p.Add(a, v(u(c))+17)) = b(ao)
	G = 18400732
	ap = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if ap&15 != 0 {
		goto h
	}
	J = 0
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(4), 4))), base.Ui32(J), base.Ui32(i(10))))
	if aq == J {
		goto i
	}
h:
	ar = Fn9547(m, G, 0)
	a = m.M
i:
	as = *I(p.Add(a, k[68]))
	at = Fn61012(m, as, 1, 32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, k[68]))
	ax = Fn52246(m, aw, c, 21, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *I(p.Add(a, k[68]))
	aB = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 268, 4)))
	aD = Fn52246(m, aA, l2, aC, az)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 312, 4)))
	if K == 0 {
		goto j
	}
	L = *I(p.Add(a, v(u(l1))+64))
	n = L
k:
	aG = 0
	aH = *I(p.Add(a, k[68]))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aI+aJ)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	aM = Fn52246(m, aH, aK, aL, aG)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = n + 12
	if N != L+K*12 {
		n = N
		goto k
	}
j:
	if at != 0 {
		goto l
	}
	aO = *I(p.Add(a, k[68]))
	aP = Fn61012(m, aO, 2, 32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	aR = Fn9550(m, 18400732)
	a = m.M
	*I(p.Add(a, u(r))) = W
	m.G0 = c + 32
	return
c:
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+376)), 0, 4)))
	f = T
	goto d
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	g = Z
	x = w * 12
	y = 0
m:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = l2 + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	switch ab + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		e = 0
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = e
	z = e + y
	A = x + -12
	if A != 0 {
		g = g + 12
		x = A
		y = z
		goto m
	}
	C = z
	goto g
q:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	e = ag
	goto b
p:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	e = ae | af<<16
	goto b
o:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	e = ad
	goto b
n:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	e = ac
	goto b
a:
	return
}
func Fn61470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, y, z, q, A, f, C, g, n, D, c, r, E, e, F, G i
	var H, K, L, N, O, P, Q, R, o, S, b, T, V, s, t, W i
	var X, w, d i
	var Y, h, Z, x j
	l = 0
	if l1 == l {
		d = l
		goto a
	}
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if z&1 == y {
		d = l
		goto a
	}
	q = 0
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18701396), 4)))))
	if u(A) < u(l1) {
		d = q
		goto a
	}
	f = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	g = C + l1*320
	n = g + -320
	if n == f {
		d = f
		goto a
	}
	D = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D+544)), 0, 4)))
	if c == 0 {
		d = f
		goto a
	}
	if l2 != 14 {
		goto b
	}
	r = 0
	E = Fn9478(m, l3)
	a = m.M
	e = Fn61837(m, c, r, l3, E, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	if e == 0 {
		goto b
	}
	Fn61841(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-316)), 0, 1))))
	if H != 1 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if K != 0 {
		goto b
	}
e:
	Fn61842(m, c, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	return 0
a:
	return d
b:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-316)), 0, 1))))
	if N != 1 {
		d = f
		goto a
	}
	O = 0
	P = i(*B(p.Add(a, k[69])))
	if P != 1 {
		goto f
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if Q != 1 {
		d = O
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-315)), 0, 1))))
	if R != 0 {
		goto g
	}
	o = 2
h:
	S = i(*B(p.Add(a, k[70])))
	if S != 1 {
		w = o
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	if u(b) < u(c+1360) {
		goto i
	}
	T = 0
	V = *I(p.Add(a, k[71]))
	*I(p.Add(a, k[71])) = V + 1
	return T
c:
	return 0
g:
	o = 3
	goto h
d:
	*I(p.Add(a, u(l0))) = w
	if l2 == 14 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
j:
	*I(p.Add(a, v(u(l0))+16)) = n
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	d = l0
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = b
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = h
	s = 4
	*I(p.Add(a, v(u(b))+24)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = h
	*I(p.Add(a, v(u(b))+48)) = n
	t = 0
	*I(p.Add(a, v(u(b))+104)) = t
	*I(p.Add(a, v(u(b))+92)) = t
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, u(b))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = Z
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-112)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2+i(k[72]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = X
	x = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(b))+8)) = x
	*J(p.Add(a, v(u(c))+456)) = x + 1
	*I(p.Add(a, v(u(c))+448)) = b + 136
	*I(p.Add(a, v(u(b))+80)) = 5
	w = o | s
	goto d
}
func Fn63745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, q, g, G, H, K, L, r, N, O, s, P, h, Q, t i
	var R, S, w, l, x, y, n, z, A, T, e, f, V, d, W, C i
	var X, Y, Z, aa, ab, ac, ad, ae i
	var D, af, ag, o, E j
	_, _, _ = S, T, Y
	F = m.G0
	c = F - 2240
	m.G0 = c
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = D
	q = l1 + 1516
	g = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, v(u(l0))+216)) = g
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+24, q, g)
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(1500), 4)))))
	if H == 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+v(k[73])))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1492, 4)))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(6932), 4)))))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+240)) = 0
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 504, 8)))
	*J(p.Add(a, v(u(l0))+232)) = af
a:
	N = *I(p.Add(a, v(u(l1))+v(k[73])))
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(1500), 4)))))
	if O != 0 {
		goto d
	}
	s = 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = s
	P = *I(p.Add(a, v(u(l1))+v(k[73])))
	h = P + 4
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if Q&15 != 0 {
		goto f
	}
	t = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if R == t {
		goto g
	}
f:
	S = Fn9547(m, h, 0)
	a = m.M
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 8))) = 0
	w = 0
	*I(p.Add(a, v(u(l0))+1276)) = w
	l = *I(p.Add(a, v(u(l1))+v(k[73])))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	*I(p.Add(a, v(u(l0))+248)) = x
	if x == w {
		A = l
		goto h
	}
	y = l + 36
	n = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, v(u(l0))+1276)) = n
	if n == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+252, y, n)
i:
	z = *I(p.Add(a, v(u(l1))+v(k[73])))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 1128, 8)))
	*J(p.Add(a, v(u(l0))+1280)) = ag
	A = z
h:
	T = Fn9550(m, A+4)
	a = m.M
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2212, 1))) = b(e)
	*I(p.Add(a, v(u(c))+2208)) = e
	*J(p.Add(a, v(u(c))+2200)) = 0
	*B(p.Add(a, v(u(c))+1176)) = b(e)
	*I(p.Add(a, v(u(c))+1172)) = e
	*I(p.Add(a, v(u(c))+1120)) = e
	base.MemoryFill(m, c+1128, i(0), i(42))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2232)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2224, 8))) = o
	*I(p.Add(a, v(u(c))+2216)) = 255
	f = 0
	*B(p.Add(a, v(u(c))+1092)) = b(f)
	*I(p.Add(a, v(u(c))+1088)) = f
	*J(p.Add(a, v(u(c))+1080)) = o
	*B(p.Add(a, v(u(c))+56)) = b(f)
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, u(c))) = f
	base.MemoryFill(m, c+8, i(0), i(42))
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 8))) = E
	*J(p.Add(a, v(u(c))+1104)) = E
	*I(p.Add(a, v(u(c))+1096)) = 255
	V = *I(p.Add(a, v(u(l1))+v(k[73])))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 6896, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if W != 0 {
		goto b
	}
	C = 0
	X = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(C), base.Ui32(i(1))))
	if X == C {
		goto b
	}
j:
	Y = Fn9073(m)
	a = m.M
	Z = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if Z != 0 {
		goto j
	}
b:
	aa = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, c+1120, aa, i(1120))
	ab = *I(p.Add(a, v(u(d))+4))
	base.MemoryCopy(m, c, ab, i(1120))
	ac = *I(p.Add(a, v(u(d))+8))
	if ac != 0 {
		goto k
	}
	ad = 0
	base.AtomicStore32_8(m, d, i(12), ad)
k:
	Fn63748(m, l0, c+1120, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
	m.G0 = c + 2240
	return
d:
	s = 1
	goto e
l:
	return
}
func Fn66421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, d, o, e, E, F, G, H, K, L, N, O, f, c, P i
	var q, r, g, h, s, t, k, l, n, Q, R, w, T, U, x, y i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var z, A, ai, aj, C j
	D = m.G0
	b = D - 80
	m.G0 = b
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if -1 < e {
		goto c
	}
	if d == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn66403(m, E, 1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = z
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*J(p.Add(a, v(u(b))+8)) = z
	Fn66401(m, G, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+12))
	Fn66403(m, K, l3, 48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = A
	N = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, u(b))) = A
	Fn66401(m, N, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
f:
	Fn12960(m, 202978)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	q = l3 + base.B2i32(d != f) + c + P
	if u(q) < u(e) {
		goto g
	}
	r = 0
	k = r
	l = r
	n = f
b:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn66403(m, Q, l, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = i(*S(p.Add(a, u(l0))))
	if w == 0 {
		goto h
	}
	T = *I(p.Add(a, v(u(l0))+12))
	Fn66403(m, T, 1, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	x = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = x
	if u(c) < u(l2) {
		goto i
	}
	y = l2
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = y
	V = *I(p.Add(a, v(u(l0))+12))
	ai = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+32)) = ai
	Fn66401(m, V, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+12))
	Fn66403(m, X, n, 48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u(c) < u(l2) {
		goto f
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+52)) = c - l2
	*I(p.Add(a, v(u(b))+48)) = x + l2
	aj = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = aj
	Fn66401(m, Z, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+12))
	Fn66403(m, ab, l3, 48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *J(p.Add(a, u(l4)))
	*J(p.Add(a, v(u(b))+40)) = C
	ad = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, v(u(b))+16)) = C
	Fn66401(m, ad, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+12))
	Fn66403(m, af, k, 32)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto e
	}
a:
	return
g:
	g = e - q
	h = i(*B(p.Add(a, v(u(o))+1)))
	if h&1 != 0 {
		k = g
		l = 0
		n = f
		goto b
	}
	s = 0
	if h&16 != 0 {
		goto k
	}
	t = g
l:
	k = s
	l = t
	n = h << 27 >> 31 & g
	goto b
k:
	t = s
	goto l
i:
	y = c
	goto j
}
func Fn66525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, w, ag, z, x, ah, A, C, D, q, E, F, b, G, ai, aj i
	var ak, al, r, c, J, h, j, s, K, am, an, ao, ap, aq, ar, n i
	var d, L, N, as, e, at, O, P, au, av, Q, R, aw, ax, S, T i
	var ay, az, U, V, aA, aB, W, X, aC, aD, Y, Z, aE, aF, aa, ab i
	var aG, aH, f, ac, o, aI, aJ, g, k, l, ad, ae, t, af i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	w = *I(p.Add(a, v(u(l0))+120))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if u(w) < u(ag) {
		goto d
	}
	z = i(u(y) >> 2)
e:
	x = *I(p.Add(a, v(u(l0))+108))
	ah = *I(p.Add(a, v(u(l0))+44))
	A = x - ah + 262
	if u(x) < u(A) {
		goto f
	}
	C = A
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	q = *I(p.Add(a, v(u(l0))+116))
	if u(D) < u(q) {
		goto h
	}
	E = q
i:
	F = *I(p.Add(a, v(u(l0))+56))
	b = F + x
	G = b + w
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-1)), 0, 1))))
	ak = *I(p.Add(a, v(u(l0))+52))
	al = *I(p.Add(a, v(u(l0))+64))
	r = l1
	c = w
	J = z
	h = ai
	j = aj
j:
	s = F + r
	K = s + c
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if am != h&255 {
		g = c
		k = h
		l = j
		goto b
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+-1)), 0, 1))))
	if an != j&255 {
		g = c
		k = h
		l = j
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ao != ap {
		g = c
		k = h
		l = j
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if aq != ar {
		g = c
		k = h
		l = j
		goto b
	}
	n = 0
k:
	d = b + n
	L = 3
	N = d + L
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	e = s + n
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 1))))
	if as != at {
		f = N
		goto a
	}
	O = 4
	P = d + O
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 1))))
	if au != av {
		f = P
		goto a
	}
	Q = 5
	R = d + Q
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+Q)), 0, 1))))
	if aw != ax {
		f = R
		goto a
	}
	S = 6
	T = d + S
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+S)), 0, 1))))
	if ay != az {
		f = T
		goto a
	}
	U = 7
	V = d + U
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+U)), 0, 1))))
	if aA != aB {
		f = V
		goto a
	}
	W = 8
	X = d + W
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 1))))
	if aC != aD {
		f = X
		goto a
	}
	Y = 9
	Z = d + Y
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 1))))
	if aE != aF {
		f = Z
		goto a
	}
	aa = n + 8
	ab = 10
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 1))))
	if aG != aH {
		goto l
	}
	if u(n+2) < 250 {
		n = aa
		goto k
	}
l:
	f = b + aa + 2
a:
	ac = f - (b + 258)
	o = ac + 258
	if o <= c {
		g = c
		k = h
		l = j
		goto b
	}
	*I(p.Add(a, v(u(l0))+112)) = r
	if o < E {
		goto m
	}
	t = o
c:
	if u(t) < u(q) {
		goto n
	}
	af = q
o:
	return af
d:
	z = y
	goto e
f:
	C = 0
	goto g
h:
	E = D
	goto i
p:
	t = g
	goto c
b:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(al+r&ak<<1)), 0, 2))))
	if u(ad) <= u(C) {
		t = g
		goto c
	}
	ae = J + -1
	if ae != 0 {
		r = ad
		c = g
		J = ae
		h = k
		j = l
		goto j
	}
	goto p
m:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+257+ac)), 0, 1))))
	g = o
	k = aI
	l = aJ
	goto b
n:
	af = t
	goto o
}
