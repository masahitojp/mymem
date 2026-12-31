package p220

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p219"
	"sync/atomic"
	p "unsafe"
)

func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, T, U, V, f, c, l, t, w, r, s, d, W, X, Y i
	var Z, x, aa, y, z, n, A, B, C, D, ab, ac, g, ad, E, ae i
	var af, ag, F, ah, G, H, J, K, L, N, q, o, h, O, ai, j i
	var aj, P, ak, al, am, Q, R, S, e i
	k = 0
	if l1 == k {
		e = k
		goto a
	}
	if l2 < 1 {
		e = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		e = k
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if T == 0 {
		e = k
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = U & -16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = l1
	c = l2
	l = 0
	t = V
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	r = *I(p.Add(a, v(u(b))+24))
	s = w + r
	d = t - s
	if d < c {
		goto e
	}
	if c == 0 {
		goto f
	}
	W = *I(p.Add(a, v(u(b))+20))
	base.MemoryCopy(m, W+s, f, c)
f:
	X = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+24)) = X + c
	return l + c
a:
	return e
g:
	e = R
	goto a
e:
	if r == 0 {
		K = f
		L = c
		N = l
		goto b
	}
	if d < 1 {
		y = f
		z = c
		n = l
		A = w
		B = r
		goto h
	}
	if d == 0 {
		goto i
	}
	Y = *I(p.Add(a, v(u(b))+20))
	base.MemoryCopy(m, Y+s, f, d)
i:
	Z = *I(p.Add(a, v(u(b))+24))
	x = Z + d
	*I(p.Add(a, v(u(b))+24)) = x
	aa = *I(p.Add(a, v(u(b))+28))
	y = f + d
	z = c - d
	n = d + l
	A = aa
	B = x
h:
	C = A
	D = B
j:
	ab = *I(p.Add(a, v(u(l0))+44))
	ac = *I(p.Add(a, v(u(b))+20))
	g = Fn1274(m, ab, ac+C, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if 0 < g {
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+44))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = ae
	af = *I(p.Add(a, v(u(l0))+28))
	ag = *I(p.Add(a, v(u(E))+28))
	*I(p.Add(a, v(u(l0))+28)) = af | ag&15
	if -1 < g {
		e = n
		goto a
	}
	if 0 < n {
		goto l
	}
	F = g
m:
	return F
b:
	*I(p.Add(a, v(u(b))+28)) = 0
	q = K
	o = L
	h = N
n:
	O = *I(p.Add(a, v(u(b))+4))
	if o < O {
		f = q
		c = o
		l = h
		t = O
		goto d
	}
	ai = *I(p.Add(a, v(u(l0))+44))
	j = Fn1274(m, ai, q, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if 0 < j {
		goto o
	}
	P = *I(p.Add(a, v(u(l0))+44))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = ak
	al = *I(p.Add(a, v(u(l0))+28))
	am = *I(p.Add(a, v(u(P))+28))
	*I(p.Add(a, v(u(l0))+28)) = al | am&15
	if -1 < j {
		e = h
		goto a
	}
	if 0 < h {
		goto p
	}
	Q = j
q:
	return Q
r:
	K = y
	L = z
	N = n
	goto b
k:
	ah = *I(p.Add(a, v(u(b))+28))
	G = ah + g
	*I(p.Add(a, v(u(b))+28)) = G
	H = *I(p.Add(a, v(u(b))+24))
	J = H - g
	*I(p.Add(a, v(u(b))+24)) = J
	if H != g {
		C = G
		D = J
		goto j
	}
	goto r
c:
	return 0
l:
	F = n
	goto m
o:
	R = j + h
	S = o - j
	if S != 0 {
		q = q + j
		o = S
		h = R
		goto n
	}
	goto g
p:
	Q = h
	goto q
}
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aw, d, z, g, ax, S, T, U, o, e, A, C, V, ay, D, az i
	var aA, aB, W, X, aC, aD, aE, q, Y, E, r, Z, aa, ab, ac, F i
	var ad, ae, s, af, aF, t, aG, w, G, aH, H, ag, h, K, k, aI i
	var ah, ai, aj, x, f, L, N, ak, aJ, O, aK, aL, aM, al, am, aN i
	var aO, aP, P, aQ, c, an, ao, ap, aq, Q, aR, R, y, ar, l, aS i
	var aT, as, at, au, av, n i
	var aU, aV j
	_, _ = ay, aJ
	aw = m.G0
	d = aw - 32
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = z + -1
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if ax&4 == 0 {
		goto e
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = 0
	if T < S {
		goto f
	}
	U = T
g:
	o = 0
	e = o
	A = o
	C = o
	V = o
h:
	if U == e {
		goto i
	}
	ay = base.B2i32(g == e)
	if g == e {
		goto j
	}
	D = V
k:
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+A)), 0, 4)))
	aB = Fn1357(m, aA)
	a = m.M
	if g == e {
		goto l
	}
	W = 0
m:
	e = e + 1
	A = A + 4
	C = (D^-1)&32 + C + W
	V = D
	goto h
b:
	Y = base.I32_div_s(q+7, i(8))
	E = 0
	if l4 != 0 {
		ab = E
		ac = E
		F = E
		goto n
	}
	r = *I(p.Add(a, v(u(l0))+12))
	if r != 0 {
		goto o
	}
	Z = 0
p:
	if Y<<3 == q {
		goto q
	}
	aa = r
r:
	ab = Z
	ac = r
	F = aa
n:
	ad = F + Y
	if l2 != -1 {
		goto s
	}
	c = ad
d:
	an = *I(p.Add(a, v(u(l0))+8))
	if an != 0 {
		goto t
	}
	if c != 0 {
		goto u
	}
	n = 0
a:
	m.G0 = d + 32
	return n
e:
	if z != 0 {
		goto v
	}
	q = 0
	goto b
f:
	U = S
	goto g
i:
	if z != 0 {
		goto w
	}
	X = 0
x:
	q = X
	goto b
j:
	D = -1
	goto k
l:
	W = aB
	goto m
w:
	X = C
	goto x
v:
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+g<<2)), 0, 4)))
	aE = Fn1357(m, aD)
	a = m.M
	q = aE + g<<5
	goto b
o:
	Z = 255
	goto p
q:
	aa = base.B2i32(r == 0)
	goto r
s:
	if ad <= l2 {
		c = l2
		goto d
	}
	ae = 8
	s = d + ae
	af = 16
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0+af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = aF
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l0+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+af)), 0, 8))) = aU
	aV = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aV
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t < 1 {
		ag = t
		goto y
	}
	aG = *I(p.Add(a, u(s)))
	w = t
	G = t<<2 + aG + -4
z:
	if 1 <= w {
		goto A
	}
	H = 0
B:
	*I(p.Add(a, v(u(s))+4)) = H
	ag = H
y:
	if ag != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = 0
C:
	h = d + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = K + -1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aI&4 == 0 {
		goto D
	}
	ah = *I(p.Add(a, v(u(h))+8))
	ai = 0
	if ai < ah {
		goto E
	}
	aj = ai
F:
	x = 0
	f = x
	L = x
	N = x
	ak = x
G:
	if aj == f {
		goto H
	}
	aJ = base.B2i32(k == f)
	if k == f {
		goto I
	}
	O = ak
J:
	aK = *I(p.Add(a, u(h)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+L)), 0, 4)))
	aM = Fn1357(m, aL)
	a = m.M
	if k == f {
		goto K
	}
	al = 0
L:
	f = f + 1
	L = L + 4
	N = (O^-1)&32 + N + al
	ak = O
	goto G
A:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aH != 0 {
		H = w
		goto B
	}
	w = w + -1
	G = G + -4
	goto z
c:
	aQ = base.I32_div_s(P+7, i(8))
	if aQ+F <= l2 {
		c = l2
		goto d
	}
	n = -1
	goto a
D:
	if K != 0 {
		goto M
	}
	P = 0
	goto c
E:
	aj = ah
	goto F
H:
	if K != 0 {
		goto N
	}
	am = 0
O:
	P = am
	goto c
I:
	O = -1
	goto J
K:
	al = aM
	goto L
N:
	am = N
	goto O
M:
	aN = *I(p.Add(a, u(h)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+k<<2)), 0, 4)))
	aP = Fn1357(m, aO)
	a = m.M
	P = aP + k<<5
	goto c
t:
	if l3 != 0 {
		goto P
	}
	ao = -1
Q:
	if l3 != 0 {
		goto R
	}
	ap = l1 + c + -1
S:
	aq = 2
	Q = 0
	aR = *I(p.Add(a, v(u(l0))+4))
	R = ap
	y = Q
	ar = ac
	l = Q
T:
	if c == y {
		n = c
		goto a
	}
	aS = *I(p.Add(a, u(l0)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+l&-4)), 0, 4)))
	as = 31
	at = 255
	au = i(u(aT)>>(uint(l<<3)%32))&((Q-aR<<(uint(aq)%32)+y)>>(uint(as)%32))&at ^ ab
	av = au + ar
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(av)
	R = R + ao
	y = y + 1
	ar = base.B2i32(u(av&at) < u(au))
	l = i(u(1-an<<(uint(aq)%32)+l)>>(uint(as)%32)) + l
	goto T
u:
	if c == 0 {
		n = c
		goto a
	}
	base.MemoryFill(m, l1, i(0), c)
	n = c
	goto a
P:
	ao = 1
	goto Q
R:
	ap = l1
	goto S
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, T, U, A, c, B, C, D, f, d, j, k, e, l, V, E i
	var F, W, n, X, Y, o, G, q, Z, H, aa, J, K, g, r, s i
	var t, ab, L, w, ac, N, O, x, h, y, P, ad, Q, z, ae, R i
	var S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	T = Fn1370(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		return 0
	}
	if T != 0 {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if A != 0 {
			B = A
		} else {
			B = c
		}
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if C != 0 {
			D = C
		} else {
			D = c
		}
		f = 0
		d = f
		j = f
		k = c
		e = f
		l = f
		for {
			if b == d {
				break
			}
			V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			E = 31
			F = 2
			W = *I(p.Add(a, base.MemoryEA(m, v(u(D+l<<(uint(F)%32))), 0, 4)))
			n = (d - V) >> (uint(E) % 32) & W
			X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			Y = *I(p.Add(a, base.MemoryEA(m, v(u(B+j<<(uint(F)%32))), 0, 4)))
			o = (d - X) >> (uint(E) % 32) & Y
			*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = n - (e + o)
			if n == o {
				G = e
			} else {
				G = base.B2i32(u(n) < u(o))
			}
			q = d + 1
			Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
			H = 31
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			d = q
			j = i(u(q-Z)>>(uint(H)%32)) + j
			k = k + 4
			e = G
			l = i(u(q-aa)>>(uint(H)%32)) + l
			continue
			break
		}
		J = 0
		K = *I(p.Add(a, u(l3)))
		g = c
		r = b
		s = K
		t = J
		for {
			if r == 0 {
				break
			}
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			L = ab & (J - e)
			w = L + t
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			N = w + ac
			*I(p.Add(a, u(g))) = N
			O = 4
			g = g + O
			r = r + -1
			s = s + O
			t = base.B2i32(u(N) < u(w)) + base.B2i32(u(w) < u(L))
			continue
			break
		}
		x = b
		h = c
		y = K
		P = 0
		for {
			if x == 0 {
				break
			}
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
			Q = ad & (t - e)
			z = Q + P
			ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			R = z + ae
			*I(p.Add(a, u(h))) = R
			S = 4
			x = x + -1
			h = h + S
			y = y + S
			P = base.B2i32(u(R) < u(z)) + base.B2i32(u(z) < u(Q))
			continue
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
		*I(p.Add(a, v(u(l0))+4)) = b
		return 1
	}
	return 0
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, w, b, f, q, g, x, y, c, z, A, B, r, C, s, t i
	var D, E, F, G, H, J, K, h, L, N, O, P, Q, d, R, S i
	var T, U, V, W, j, X, k, l, n, Y, Z, o i
	e = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = e
	f = b + 12
	q = b + 8
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = -1
g:
	c = Fn1986(m, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = c
	if c != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 530143, 769, 214343)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 16, 524304, r, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	n = e
d:
	Fn1987(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2032(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
e:
	m.G0 = b + 16
	return o
b:
	goto g
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = x
	if q == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = y
	goto b
a:
	return 0
h:
	s = *I(p.Add(a, v(u(b))+12))
	if s == 6 {
		goto i
	}
	if s != 16 {
		goto j
	}
	t = *I(p.Add(a, v(u(b))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, u(b))) = D
	E = *I(p.Add(a, u(t)))
	F = Fn1890(m, b+4, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	H = *I(p.Add(a, v(u(b))+4))
	o = H
	goto e
c:
	l = k
	n = c
	goto d
j:
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 530143, 797, 214343)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 142, j, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = j
	goto c
i:
	O = *I(p.Add(a, v(u(b))+8))
	P = Fn4149(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = Fn1921(m, l1, l2, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	k = 0
	goto c
k:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 530143, 779, 214343)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 142, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(b))+4))
	l = h
	n = N
	goto d
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	S = Fn2006(m, c, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		k = d
		goto c
	}
	Fn2032(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = c
	goto e
}
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var P, c, d, Q, e, R, w, o, S, T, U, n, V, W, x, X i
	var Y, Z, y, h, z, A, C, aa, ab, q, j, D, ac, E, ad, ae i
	var r, f, af, F, s, ag, ah, ai, g, aj, ak, G, al, H, am, t i
	var k, J, an, K, ao, ap, L, aq, N, ar, O, as, at, au, av, aw i
	var l i
	_, _, _, _, _, _ = ab, ad, al, ao, ar, as
	P = m.G0
	c = P - 512
	m.G0 = c
	d = Fn1530(m, l4, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	e = 0
j:
	if l5 != 0 {
		goto k
	}
	w = -1
l:
	if w <= e {
		goto m
	}
	o = 0
	if l5 == o {
		n = o
		goto c
	}
	if e < 0 {
		n = o
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if S <= e {
		n = 0
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+e<<2)), 0, 4)))
	n = U
c:
	if n != l3 {
		e = e + 1
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 528539, 100, 313096)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 14, 126, x, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	l = -1
b:
	m.G0 = c + 512
	return l
i:
	if l0 == 0 {
		goto n
	}
	at = Fn3949(m, l0, l2, l3)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		l = at
		goto b
	}
a:
	return 0
m:
	Y = Fn4792(m, l5, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	y = 0
	if l2 == y {
		r = y
		goto o
	}
	h = 0
p:
	z = l2 + h
	A = c + h
	if 511 == h {
		goto q
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if C != 0 {
		goto r
	}
q:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aa)
	ab = Fn9478(m, z)
	a = m.M
	q = 512
	j = 0
s:
	if q != j {
		goto t
	}
	E = c + q
u:
	ad = Fn3751(m, E, 1409169, q-j)
	a = m.M
	ae = Fn9478(m, c)
	a = m.M
	r = ae
o:
	f = 0
v:
	if d != 0 {
		goto w
	}
	F = -1
x:
	if F <= f {
		goto y
	}
	s = 0
	if d == s {
		g = s
		goto d
	}
	if f < 0 {
		g = s
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ag <= f {
		g = 0
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+f<<2)), 0, 4)))
	g = ai
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ak = Fn9478(m, aj)
	a = m.M
	if u(ak+r) < 512 {
		goto z
	}
	if l5 == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if G == 0 {
		goto f
	}
	al = Fn4787(m, l5, G+-1)
	a = m.M
f:
	goto e
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	w = R
	goto l
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	h = h + 1
	goto p
A:
	E = D
	goto u
t:
	D = c + j
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ac == 0 {
		goto A
	}
	j = j + 1
	goto s
y:
	if l5 == 0 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if O == 0 {
		goto g
	}
	as = Fn4787(m, l5, O+-1)
	a = m.M
g:
	l = 1
	goto b
B:
	if l5 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if N == 0 {
		goto h
	}
	ar = Fn4787(m, l5, N+-1)
	a = m.M
h:
	l = L
	goto b
w:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = af
	goto x
z:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 1))) = b(H)
	am = *I(p.Add(a, v(u(g))+4))
	t = 512
	k = H
C:
	if t != k {
		goto D
	}
	K = c + t
E:
	ao = Fn3751(m, K, am, t-k)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	L = Fn3923(m, l0, l1, c, ap, l4, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if -1 < L {
		f = f + 1
		goto v
	}
	goto B
F:
	K = J
	goto E
D:
	J = c + k
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if an == 0 {
		goto F
	}
	k = k + 1
	goto C
n:
	av = Fn3944(m, l1, l2, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = av
	goto b
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, w, c, x, n, y, z, A, e, O, P, Q, H, o, C, d i
	var D, q, E, F, G, f, R, S, T, U, K, L, r, s, g, h i
	var k, V, W, X, Y, Z, t, N i
	var aa, ab j
	if l2 == 0 {
		goto a
	}
	if (l1|l0|l4)&3 != 0 {
		goto d
	}
	w = l0
	x = l1
	y = l2
	A = l4
	l = w
	c = x
	n = y
	z = A
e:
	if u(n) < 16 {
		L = l
		r = n
		s = z
		g = c
		goto b
	}
	e = 0
f:
	if 15 < u(e) {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = O ^ P
	e = e + 4
	goto f
a:
	return
b:
	if r != 0 {
		goto h
	}
	t = s
i:
	if l4 == t {
		goto a
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aa
	N = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(t+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8))) = ab
	goto a
d:
	C = l0
	D = l1
	E = l2
	G = l4
	o = C
	d = D
	q = E
	F = G
j:
	if u(q) < 16 {
		L = o
		r = q
		s = F
		g = d
		goto b
	}
	f = 0
k:
	if f == 16 {
		goto l
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+f)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+f)), 0, 1))))
	T = R ^ S
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))) = b(T)
	f = f + 1
	goto k
g:
	m.T0[l5].(func(*base.Module, i, i, i))(m, c, c, l3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		H = 16
		w = l + H
		x = c + H
		y = n + -16
		A = c
		l = w
		c = x
		n = y
		z = A
		goto e
	}
c:
	return
l:
	m.T0[l5].(func(*base.Module, i, i, i))(m, d, d, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	K = 16
	C = o + K
	D = d + K
	E = q + -16
	G = d
	o = C
	d = D
	q = E
	F = G
	goto j
h:
	h = 0
m:
	if r != h {
		goto n
	}
	k = r
o:
	if k == 16 {
		goto p
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+k)), 0, 1))) = b(V)
	k = k + 1
	goto o
n:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+h)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+h)), 0, 1))))
	Z = X ^ Y
	*B(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 1))) = b(Z)
	h = h + 1
	goto m
p:
	m.T0[l5].(func(*base.Module, i, i, i))(m, g, g, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	t = g
	goto i
}
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aw, c, ax, l, r, F, e, x, O, P, f, Q, R, T, U i
	var V, G, J, W, X, Y, Z, aa, y, z, n, g, ay, az, ab, ac i
	var ad, s, aA, d, t, j, A, ae, af, k, ag, ah, ai, aj, ak, K i
	var L, al, am, an, ao, ap, C, D, o, q, w, aq, ar, aB, as, aC i
	var aD, aE, at, au, av, E i
	N = 0
	aw = m.G0
	c = aw - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = N
	if l1 != -1 {
		l = l1
		goto p
	}
	ax = Fn9478(m, l0)
	a = m.M
	l = ax
p:
	r = N
	F = 0
q:
	if l <= r {
		goto r
	}
	e = l0 + r
	x = l - r
	O = 1
	if O <= x {
		goto s
	}
	g = 0
c:
	if -1 < g {
		goto t
	}
	ay = Fn4266(m, l0, l, l2, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto l
	}
	E = ay
g:
	m.G0 = c + 16
	return E
m:
	E = 0
	goto g
r:
	ad = F + 2
	s = Fn3730(m, ad, 526049, 132)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto l
	}
	if s == 0 {
		goto m
	}
	d = s
	t = 0
u:
	if l <= t {
		goto v
	}
	j = l0 + t
	A = l - t
	ae = 1
	if ae <= A {
		goto w
	}
	q = 0
d:
	w = *I(p.Add(a, v(u(c))+12))
	if u(w) < 65536 {
		goto x
	}
	aq = w + -65536
	*I(p.Add(a, v(u(c))+12)) = aq
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(w)
	ar = 8
	aB = i(u(w)>>(uint(ar)%32))&3 | 220
	*B(p.Add(a, v(u(d))+2)) = b(aB)
	as = i(u(aq) >> 10)
	aC = i(u(as+55296) >> (uint(ar) % 32))
	*B(p.Add(a, u(d))) = b(aC)
	at = as
	au = d + 4
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(at)
	d = au
	t = q + t
	goto u
t:
	ab = *I(p.Add(a, v(u(c))+12))
	if 1114111 < u(ab) {
		goto m
	}
	if 65535 < u(ab) {
		goto z
	}
	ac = 2
A:
	r = g + r
	F = ac + F
	goto q
s:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = P & 255
	if -1 < P {
		y = O
		z = f
		goto e
	}
	if f&224 != 192 {
		goto B
	}
	if x == 1 {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if Q&192 == 128 {
		goto C
	}
	g = -3
	goto c
h:
	g = -1
	goto c
i:
	g = -4
	goto c
a:
	g = n
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = z
	n = y
	goto a
B:
	if f&240 != 224 {
		goto D
	}
	if u(x) < 3 {
		goto h
	}
	T = -3
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if U&192 != 128 {
		n = T
		goto a
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if -65 < V {
		n = T
		goto a
	}
	G = U<<6&4032 | f<<12&61440
	if u(G) < 2048 {
		goto i
	}
	if G&63488 == 55296 {
		goto n
	}
	y = 3
	z = G | V&63
	goto e
C:
	R = f << 6 & 1984
	if u(R) < 128 {
		goto i
	}
	y = 2
	z = Q&63 | R
	goto e
E:
	if u(x) < 4 {
		goto h
	}
	J = -3
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if W&192 != 128 {
		n = J
		goto a
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if -65 < X {
		n = J
		goto a
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if -65 < Y {
		n = J
		goto a
	}
	Z = W<<12&258048 | f<<18&1835008
	if u(Z+-1114112) < 4293918720 {
		goto i
	}
	aa = 63
	y = 4
	z = X&aa<<6 | Y&aa | Z
	goto e
n:
	g = -2
	goto c
D:
	if f&248 == 240 {
		goto E
	}
	goto n
l:
	return 0
z:
	ac = 4
	goto A
v:
	av = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(av)
	if l3 == av {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ad
F:
	if l2 == 0 {
		E = s
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = s
	E = s
	goto g
w:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	k = af & 255
	if -1 < af {
		C = ae
		D = k
		goto f
	}
	if k&224 != 192 {
		goto G
	}
	if A == 1 {
		goto j
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if ag&192 == 128 {
		goto H
	}
	q = -3
	goto d
j:
	q = -1
	goto d
k:
	q = -4
	goto d
b:
	q = o
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = D
	o = C
	goto b
G:
	if k&240 != 224 {
		goto I
	}
	if u(A) < 3 {
		goto j
	}
	ai = -3
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if aj&192 != 128 {
		o = ai
		goto b
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	if -65 < ak {
		o = ai
		goto b
	}
	K = aj<<6&4032 | k<<12&61440
	if u(K) < 2048 {
		goto k
	}
	if K&63488 == 55296 {
		goto o
	}
	C = 3
	D = K | ak&63
	goto f
H:
	ah = k << 6 & 1984
	if u(ah) < 128 {
		goto k
	}
	C = 2
	D = ag&63 | ah
	goto f
J:
	if u(A) < 4 {
		goto j
	}
	L = -3
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if al&192 != 128 {
		o = L
		goto b
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	if -65 < am {
		o = L
		goto b
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	if -65 < an {
		o = L
		goto b
	}
	ao = al<<12&258048 | k<<18&1835008
	if u(ao+-1114112) < 4293918720 {
		goto k
	}
	ap = 63
	C = 4
	D = am&ap<<6 | an&ap | ao
	goto f
o:
	q = -2
	goto d
I:
	if k&248 == 240 {
		goto J
	}
	goto o
x:
	aD = i(u(w) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aD)
	aE = *I(p.Add(a, v(u(c))+12))
	at = aE
	au = d + 2
	goto y
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, c, s, t, w, f, x, y, z, A, B, C, D, g, E i
	var h, d, F, j, G, H, J, K, L, k, N, l, O, P, Q, R i
	var S, T, n, U, V, W, o, X, Y, Z, aa, q, ab, ac, ad, e i
	_, _, _, _, _ = z, B, H, O, ac
	r = m.G0
	b = r - 64
	m.G0 = b
	c = Fn1259(m, 9585324)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 522849, 103, 65926)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 33, 524320, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	ac = Fn1260(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 64
	return e
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = Fn4148(m, b, 50, y, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn2576(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	g = 0
g:
	if l2 != 0 {
		goto h
	}
	h = 0
i:
	d = Fn2612(m, g, b, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		l = d
		goto d
	}
	j = Fn3098(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		l = j
		goto d
	}
	H = Fn2580(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 522849, 119, 65926)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 33, 109, k, k)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return 0
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = D
	goto g
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = E
	goto i
d:
	O = Fn2578(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn1277(m, c, 111, 0, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < Q {
		goto j
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 522849, 125, 65926)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 33, 524320, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2603(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	Fn2603(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		*I(p.Add(a, u(l0))) = c
		e = 1
		goto c
	}
	X = Fn1283(m, o, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		e = 1
		goto c
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 522849, 133, 65926)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 33, 524320, q, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4328(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, b, e, s, t, w, x, y, z, h, A, c, B, C, D i
	var j, E, F, G, H, k, J, l, K, L, N, O, n, P, o, Q i
	var R, S, T, q, U, V, W, f, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, g i
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = Fn4149(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn4140(m, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = Fn3098(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		g = d
		goto c
	}
	c = Fn2607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 522849, 977, 292132)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 33, 524294, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	af = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, af, 522849, 1011)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2608(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 16
	return g
a:
	return 0
d:
	F = Fn2817(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	k = 0
f:
	if e != 0 {
		goto g
	}
	l = 0
h:
	K = *I(p.Add(a, v(u(l0))+28))
	L = Fn3053(m, c, b+12, F, k, l, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+12))
	n = Fn1124(m, O, b+8, 9585024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n < 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		goto b
	}
	Q = Fn3060(m, c, o, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 1 {
		goto b
	}
	S = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, S, 522849, 994)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, v(u(b))+8)) = q
	U = Fn3062(m, c, q, b+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 1 {
		goto b
	}
	W = *I(p.Add(a, v(u(b))+4))
	f = Fn3730(m, W, 522849, 998)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = f
	if f == 0 {
		goto b
	}
	Y = Fn3062(m, c, f, b+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		goto b
	}
	Fn2608(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+20))
	ac = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, v(u(b))+4))
	Fn1074(m, ab, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 1
	goto c
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = H
	goto f
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = J
	goto h
}
func Fn5897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, c, j, q, d, k, r, s, t, w, x, y, z, A, C i
	var D, e, E, l, F, G, H, J, f, K, L, N, O, P, n, Q i
	var R, S, T, g, U, V, W, b i
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	j = 1
	if l1 == h {
		b = j
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q == 0 {
		b = j
		goto b
	}
	d = Fn3819(m, l1, 356095)
	a = m.M
	if d == 0 {
		goto d
	}
	k = 1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if r&k != 0 {
		b = k
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if s != 5 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l0, t, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
f:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 521724, 206, 132273)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 103, e, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
d:
	l = Fn3819(m, l1, 484680)
	a = m.M
	if l == 0 {
		goto e
	}
	F = Fn3829(m, l, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 521724, 213, 132273)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 103, f, f)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = f
		goto b
	}
a:
	return 0
e:
	n = Fn3819(m, l1, 293991)
	a = m.M
	if n == 0 {
		goto c
	}
	Q = Fn3847(m, n, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 521724, 223, 132273)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 103, g, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = g
	goto b
g:
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, l0, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = -1
	b = 1
	goto b
h:
	V = *I(p.Add(a, v(u(c))+8))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if V != W {
		b = 0
		goto b
	}
	goto c
	goto c
}
func Fn8673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, q, r, s, e, f, D, E, t, w, g, F, G, b, K i
	var L, N, O, P, Q, R, x, h, y, z, A, l, n, S, T, B i
	var C, U, c, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af j
	_ = F
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+24) <= u(q) {
		t = o
		w = d
		goto c
	}
	r = q << 1
	s = d + 1016
	if u(s) < u(r) {
		goto d
	}
	e = s
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, o, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	t = f
	w = E
c:
	g = t + w
	F = 0
	ad = *J(p.Add(a, base.MemoryEA(m, 0, 1514692, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, 0, 1514708, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = ae
	af = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = af
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = G + 24
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if O&192 == 64 {
		goto f
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	x = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	y = *I(p.Add(a, v(u(l1))+8))
	if u(h+4) <= u(y) {
		B = x
		C = h
		goto g
	}
	z = y << 1
	A = h + 996
	if u(A) < u(z) {
		goto h
	}
	l = A
i:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, x, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	B = n
	C = T
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(B+C)), 0, 4))) = 762210605
	U = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = U + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	m.T0[W].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if Y&192 == 64 {
		goto j
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	return
b:
	Fn9185(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = r
	goto e
a:
	return
h:
	l = z
	goto i
}
func Fn8791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, f, s, t, w, g, h, S, T, x, y, z, U, V, W, X i
	var c, A, d, C, D, E, F, k, l, Y, Z, G, H, aa, K, e i
	var L, N, O, P, n, o, ab, ac, Q, R, ad, ae, af, ag i
	var q j
	_ = U
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+7) <= u(s) {
		x = r
		y = f
		goto c
	}
	t = s << 1
	w = f + 999
	if u(w) < u(t) {
		goto d
	}
	g = w
e:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, r, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	x = h
	y = T
c:
	z = x + y
	U = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 543833, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = V
	W = *I(p.Add(a, base.MemoryEA(m, 0, 543836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+3)), 0, 4))) = W
	X = *I(p.Add(a, v(u(l1))+4))
	c = X + 7
	*I(p.Add(a, v(u(l1))+4)) = c
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(q) < 4294967296 {
		e = c
		goto f
	}
	A = *I(p.Add(a, u(l1)))
	d = base.I32_wrap_i64(j(v(q) >> 32))
	C = c + d
	D = *I(p.Add(a, v(u(l1))+8))
	if u(C) <= u(D) {
		G = c
		H = A
		goto g
	}
	E = D << 1
	F = C + 992
	if u(F) < u(E) {
		goto h
	}
	k = F
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, A, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	G = Z
	H = l
g:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, H+G, base.I32_wrap_i64(q), d)
j:
	aa = *I(p.Add(a, v(u(l1))+4))
	K = aa + d
	*I(p.Add(a, v(u(l1))+4)) = K
	e = K
f:
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, v(u(l1))+8))
	if u(e+1) <= u(N) {
		Q = e
		R = L
		goto k
	}
	O = N << 1
	P = e + 993
	if u(P) < u(O) {
		goto l
	}
	n = P
m:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, L, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(l1))+4))
	Q = ac
	R = o
k:
	ad = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(R+Q)), 0, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ae + 1
	Fn8792(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
b:
	Fn9185(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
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
	k = E
	goto i
l:
	n = O
	goto m
}
func Fn8905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, G, K, L, N, O, P, Q, q, f, r, s, t, g, h, R i
	var S, w, x, T, U, k, y, e, z, A, C, D, l, n, V, W i
	var E, F, X, c, Y, Z, aa, ab, ac, ad, ae, af i
	var o j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if N&192 == 64 {
		goto d
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+1) <= u(r) {
		w = q
		x = f
		goto e
	}
	s = r << 1
	t = f + 993
	if u(t) < u(s) {
		goto f
	}
	g = t
g:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, q, g)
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
	w = h
	x = S
e:
	T = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(w+x)), 0, 1))) = b(T)
	U = *I(p.Add(a, v(u(l1))+4))
	k = U + 1
	*I(p.Add(a, v(u(l1))+4)) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if v(o) < 4294967296 {
		goto h
	}
	y = *I(p.Add(a, u(l1)))
	e = base.I32_wrap_i64(j(v(o) >> 32))
	z = k + e
	A = *I(p.Add(a, v(u(l1))+8))
	if u(z) <= u(A) {
		E = k
		F = y
		goto i
	}
	C = A << 1
	D = z + 992
	if u(D) < u(C) {
		goto j
	}
	l = D
k:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, y, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l1))+4))
	E = W
	F = n
i:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, F+E, base.I32_wrap_i64(o), e)
l:
	X = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = X + e
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	m.T0[Z].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if ab&192 == 64 {
		goto c
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	m.T0[ad].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	return
a:
	return
b:
	Fn9185(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = s
	goto g
j:
	l = C
	goto k
}
func Fn9358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, d, ay, h, az, aA, aB, aC, aD, o, q, l, z, aE, A, C i
	var aF, D, b, aG, E, F, aH, G, r, s, K, L, aI, N, O, t i
	var aJ, e, P, aK, aL, aM, Q, aN, R, aO, aP, aQ, T, aR, aS, U i
	var aT, aU, aV, V, aW, W, aX, aY, f, X, aZ, a0, a1, Y, a2, Z i
	var a3, n, a4, aa, a5, ab, a6, ac, a7, a8, a9, ad, c, ba, g, ae i
	var bb, bc, bd, af, be, ag, bf, bg, bh, ah, bi, ai, bj, aj, bk, bl i
	var bm, ak, al, am, bn, k, an, ao, bo, bp, w, bq, ap, br, aq, x i
	var y i
	var ar, as, at, au, av, aw j
	_, _, _, _, _, _, _ = aL, aP, aU, aX, bc, bg, bl
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = 535674
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, 535674, 0, 1))))
	if az != h&255 {
		goto h
	}
	o = ay
	q = 4
e:
	l = o
	z = q
i:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aE != h&255 {
		goto j
	}
	C = l
k:
	if C != 0 {
		goto l
	}
	aF = m.G1
	D = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+D)), 0, 4))) = D
	y = 0
f:
	m.G0 = d + 32
	return y
l:
	b = Fn9055(m, 1168)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto m
	}
	if b != 0 {
		goto n
	}
	y = 0
	goto f
o:
	C = 0
	goto k
p:
	aD = i(*B(p.Add(a, base.MemoryEA(m, 535676, 0, 1))))
	if aD != h&255 {
	}
	o = aC
	q = 2
	goto e
h:
	aA = 535675
	aB = i(*B(p.Add(a, base.MemoryEA(m, 535675, 0, 1))))
	if aB == h&255 {
		o = aA
		q = 3
		goto e
	}
	aC = 535676
	goto p
j:
	A = z + -1
	if A != 0 {
		l = l + 1
		z = A
		goto i
	}
	goto o
n:
	base.MemoryFill(m, b, i(0), i(136))
	E = 43
	F = Fn9470(m, l1, E)
	a = m.M
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aH == E {
		goto q
	}
	G = 0
r:
	if G != 0 {
		s = 0
		goto s
	}
	if h == 114 {
		goto t
	}
	r = 4
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	s = r
s:
	K = 101
	L = Fn9470(m, l1, K)
	a = m.M
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aI == K {
		goto v
	}
	N = 0
w:
	if N == 0 {
		W = h
		goto x
	}
	O = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = O
	t = d + 16
	aJ = m.G0
	e = aJ - 32
	m.G0 = e
	switch O {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4, 5:
		goto C
	default:
	}
	aV = m.G1
	V = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aV+V)), 0, 4))) = V
a:
	m.G0 = e + 32
	aW = i(*B(p.Add(a, u(l1))))
	W = aW
x:
	if W&255 != 97 {
		am = s
		goto D
	}
	aX = 0
	aY = m.G0
	f = aY - 32
	m.G0 = f
	switch i(2) {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4, 5:
		goto I
	default:
	}
	a9 = m.G1
	ad = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+ad)), 0, 4))) = ad
	c = -1
b:
	m.G0 = f + 32
	if c&1 != 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c | 1
	ba = m.G0
	g = ba - 32
	m.G0 = g
	switch i(3) {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4, 5:
		goto O
	default:
	}
	bm = m.G1
	ak = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+ak)), 0, 4))) = ak
c:
	m.G0 = g + 32
J:
	al = s | 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = al
	am = al
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = -1
	*I(p.Add(a, v(u(b))+44)) = 1024
	*I(p.Add(a, v(u(b))+56)) = l0
	*I(p.Add(a, v(u(b))+40)) = b + 144
	if am&8 != 0 {
		goto g
	}
	bn = m.G0
	k = bn - 32
	m.G0 = k
	an = Fn9120(m, l0, k+8)
	a = m.M
	if an != 0 {
		w = an
		goto d
	}
	ao = 59
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))))
	if bo != 2 {
		w = ao
		goto d
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bp&36 != 0 {
		w = ao
		goto d
	}
	ap = 1
P:
	m.G0 = k + 32
	if ap == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+76)) = 10
g:
	*I(p.Add(a, v(u(b))+36)) = 4183
	*I(p.Add(a, v(u(b))+32)) = 4184
	*I(p.Add(a, v(u(b))+28)) = 4185
	*I(p.Add(a, v(u(b))+12)) = 4186
	br = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643456, 1))))
	if br != 0 {
		goto Q
	}
	*I(p.Add(a, v(u(b))+72)) = -1
Q:
	aq = Fn9410(m)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = x
	if x == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4))) = b
R:
	*I(p.Add(a, u(aq))) = b
	Fn9411(m)
	a = m.M
	y = b
	goto f
m:
	return 0
q:
	G = F
	goto r
t:
	r = 8
	goto u
v:
	N = L
	goto w
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = d + 20
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	U = Fn9149(m, l0, aS, 0, e+4)
	a = m.M
	if U == 0 {
		goto S
	}
	aT = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+28)), 0, 4))) = U
	goto a
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = d + 20
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = Fn9121(m, l0, aQ&4095)
	a = m.M
	if T != 0 {
		goto T
	}
	goto a
A:
	R = Fn9120(m, l0, e+8)
	a = m.M
	if R == 0 {
		goto U
	}
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+28)), 0, 4))) = R
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = d + 20
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Q = Fn9163(m, l0, aM&1)
	a = m.M
	if Q != 0 {
		goto V
	}
	goto a
y:
	P = Fn9162(m, l0, e+8)
	a = m.M
	if P != 0 {
		aK = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aK+28)), 0, 4))) = P
		goto a
	}
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))))
	goto a
V:
	aN = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+28)), 0, 4))) = Q
	goto a
U:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	as = ar & 64
	aP = i(*H(p.Add(a, v(u(e))+10)))
	if ar&16386 == 0 {
		goto W
	}
	if as == 0 {
		goto a
	}
	goto a
W:
	if as == 0 {
		goto a
	}
	goto a
T:
	aR = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+28)), 0, 4))) = T
	goto a
S:
	aU = *I(p.Add(a, v(u(e))+4))
	goto a
I:
	ab = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = ab
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 0, 4)))
	ac = Fn9149(m, l0, a6, 0, f+ab)
	a = m.M
	if ac == 0 {
		goto X
	}
	a7 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+28)), 0, 4))) = ac
	c = -1
	goto b
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 4
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 0, 4)))
	aa = Fn9121(m, l0, a4&4095)
	a = m.M
	if aa != 0 {
		goto Y
	}
	c = 0
	goto b
G:
	Z = Fn9120(m, l0, f+8)
	a = m.M
	if Z == 0 {
		goto Z
	}
	a3 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+28)), 0, 4))) = Z
	c = -1
	goto b
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 0, 4)))
	Y = Fn9163(m, l0, a1&1)
	a = m.M
	if Y != 0 {
		goto aa
	}
	c = 0
	goto b
E:
	X = Fn9162(m, l0, f+8)
	a = m.M
	if X != 0 {
		aZ = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aZ+28)), 0, 4))) = X
		c = -1
		goto b
	}
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
	c = a0 & 1
	goto b
aa:
	a2 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+28)), 0, 4))) = Y
	c = -1
	goto b
Z:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	au = at & 64
	n = i(*H(p.Add(a, v(u(f))+10)))
	if at&16386 == 0 {
		goto ab
	}
	if au == 0 {
		goto ac
	}
	c = n | 335544320
	goto b
ab:
	if au == 0 {
		goto ad
	}
	c = n | 268435456
	goto b
ac:
	c = n | 67108864
	goto b
ad:
	c = n | 134217728
	goto b
Y:
	a5 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+28)), 0, 4))) = aa
	c = -1
	goto b
X:
	a8 = *I(p.Add(a, v(u(f))+4))
	c = a8
	goto b
O:
	ai = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = d + ai
	bj = *I(p.Add(a, u(d)))
	aj = Fn9149(m, l0, bj, 0, g+ai)
	a = m.M
	if aj == 0 {
		goto ae
	}
	bk = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bk+28)), 0, 4))) = aj
	goto c
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = d + 4
	bh = *I(p.Add(a, u(d)))
	ah = Fn9121(m, l0, bh&4095)
	a = m.M
	if ah != 0 {
		goto af
	}
	goto c
M:
	ag = Fn9120(m, l0, g+8)
	a = m.M
	if ag == 0 {
		goto ag
	}
	bf = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+28)), 0, 4))) = ag
	goto c
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = d + 4
	bd = *I(p.Add(a, u(d)))
	af = Fn9163(m, l0, bd&1)
	a = m.M
	if af != 0 {
		goto ah
	}
	goto c
K:
	ae = Fn9162(m, l0, g+8)
	a = m.M
	if ae != 0 {
		bb = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(bb+28)), 0, 4))) = ae
		goto c
	}
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 2))))
	goto c
ah:
	be = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(be+28)), 0, 4))) = af
	goto c
ag:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aw = av & 64
	bg = i(*H(p.Add(a, v(u(g))+10)))
	if av&16386 == 0 {
		goto ai
	}
	if aw == 0 {
		goto c
	}
	goto c
ai:
	if aw == 0 {
		goto c
	}
	goto c
af:
	bi = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+28)), 0, 4))) = ah
	goto c
ae:
	bl = *I(p.Add(a, v(u(g))+4))
	goto c
d:
	bq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bq+28)), 0, 4))) = w
	ap = 0
	goto P
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K u
	a := m.M
	var aN, L, aO, aP, aQ, N, af, n, ag, aR, ah, ai, aj, h, ak, aS i
	var al, aT, am, O, P, an, ao, ap, aq, Q, R, aU, aV, aW, S, aX i
	var ar, as, A, o, c, at, f, au, aY, q, av, aw, r, aZ, s, ax i
	var ay, t, a0, w, az, aA, aB, x, a1, aC, g, d, e, a2, C, T i
	var a3, aD, aE, aF, V, W, D, j, k, E, aG, a4, aH, F, X, l i
	var a5, G, H, Y, a6, a7, J, aI, aJ, a8, aK, a9, Z, aL, aa, ab i
	var aM, y, ba, z, ac, ad, bb, bc, bd, ae i
	_, _ = aW, bd
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	if aN < 0 {
		goto l
	}
	L = l1 + -1
	aO = *I(p.Add(a, v(u(l2))+72))
	aP = m.G1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+376)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	if aO&-1073741825 != N {
		goto m
	}
	P = 0
n:
	if l1 < 2 {
		goto o
	}
	ar = L
	as = base.B2i32(P == 0)
p:
	A = l0
	o = ar
q:
	c = *I(p.Add(a, v(u(l2))+4))
	at = *I(p.Add(a, v(u(l2))+8))
	if c == at {
		J = A
		aI = o
		goto g
	}
	f = at - c
	au = 0
	if c&3 == au {
		goto h
	}
	if f == 0 {
		goto h
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aY != 10 {
		goto r
	}
	j = c
	k = f
b:
	E = j
	aG = k
s:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if a4 != 10 {
		goto t
	}
	F = E
u:
	if F != 0 {
		goto v
	}
	X = f
w:
	if u(X) < u(o) {
		goto x
	}
	l = o
y:
	if l == 0 {
		goto z
	}
	base.MemoryCopy(m, A, c, l)
z:
	a5 = *I(p.Add(a, v(u(l2))+4))
	G = a5 + l
	*I(p.Add(a, v(u(l2))+4)) = G
	H = A + l
	if F != 0 {
		y = H
		goto c
	}
	Y = o - l
	if Y == 0 {
		y = H
		goto c
	}
	a6 = *I(p.Add(a, v(u(l2))+8))
	if G == a6 {
		J = H
		aI = Y
		goto g
	}
	*I(p.Add(a, v(u(l2))+4)) = G + 1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	Z = H
	aL = Y
	aa = a7
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aa)
	ab = Z + 1
	if aa&255 == 10 {
		y = ab
		goto c
	}
	aM = aL + -1
	if aM != 0 {
		A = ab
		o = aM
		goto q
	}
	y = ab
c:
	if l0 != 0 {
		goto B
	}
	z = 0
d:
	if as != 0 {
		ae = z
		goto i
	}
	ac = l2 + 72
C:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bb = 0
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(ad), base.Ui32(bb)))
	if ad != bc {
		goto C
	}
	if ad&1073741824 == 0 {
		goto D
	}
	bd = Fn9368(m, ac, 1)
	a = m.M
D:
	ae = z
i:
	return ae
e:
	if S != 0 {
		ae = 0
		goto i
	}
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(aX)
	return l0
o:
	aq = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = aq + -1 | aq
	if P == 0 {
		S = L
		goto e
	}
	Q = l2 + 72
E:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aU = 0
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), base.Ui32(R), base.Ui32(aU)))
	if R != aV {
		goto E
	}
	if R&1073741824 == 0 {
		goto F
	}
	aW = Fn9368(m, Q, 1)
	a = m.M
F:
	S = L
	goto e
l:
	an = l1 + -1
	ao = 1
	if ao < l1 {
		ar = an
		as = ao
		goto p
	}
	ap = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = ap + -1 | ap
	S = an
	goto e
m:
	af = 1
	n = l2 + 72
	ag = 0
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(ag), base.Ui32(N)))
	if aR == ag {
		O = af
		goto j
	}
	ah = 0
	ai = N | 1073741824
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(ah), base.Ui32(ai)))
	if aj == ah {
		O = af
		goto j
	}
	h = aj
G:
	if h&1073741824 == 0 {
		goto H
	}
	al = h
I:
	Fn9503(m, n, 0, al, 1)
	a = m.M
J:
	aT = 0
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(aT), base.Ui32(ai)))
	if am != 0 {
		h = am
		goto G
	}
	O = 1
j:
	P = O
	goto n
H:
	ak = h | 1073741824
	aS = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(h), base.Ui32(ak)))
	if aS != h {
		goto J
	}
	al = ak
	goto I
g:
	aJ = Fn9379(m, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto K
	}
	if -1 < aJ {
		Z = J
		aL = aI
		aa = aJ
		goto A
	}
	aK = 0
	if J == l0 {
		z = aK
		goto d
	}
	a9 = i(*B(p.Add(a, u(l2))))
	if a9&16 == 0 {
		z = aK
		goto d
	}
	y = J
	goto c
f:
	F = 0
	goto u
a:
	if g == 0 {
		goto f
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if a2 == 10 {
		W = d
		D = e
		goto k
	}
	if u(e) < 4 {
		W = d
		D = e
		goto k
	}
	C = d
	T = e
L:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aD = a3 ^ 168430090
	aE = -2139062144
	if (16843008-aD|aD)&aE != aE {
		j = C
		k = T
		goto b
	}
	aF = C + 4
	V = T + -4
	if 3 < u(V) {
		C = aF
		T = V
		goto L
	}
	W = aF
	D = V
k:
	if D == 0 {
		goto f
	}
	j = W
	k = D
	goto b
h:
	g = base.B2i32(f != au)
	d = c
	e = f
	goto a
r:
	q = f + -1
	av = 0
	aw = base.B2i32(q != av)
	r = c + 1
	if r&3 == av {
		g = aw
		d = r
		e = q
		goto a
	}
	if q == 0 {
		g = aw
		d = r
		e = q
		goto a
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aZ == 10 {
		j = r
		k = q
		goto b
	}
	s = f + -2
	ax = 0
	ay = base.B2i32(s != ax)
	t = c + 2
	if t&3 == ax {
		g = ay
		d = t
		e = s
		goto a
	}
	if s == 0 {
		g = ay
		d = t
		e = s
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if a0 == 10 {
		j = t
		k = s
		goto b
	}
	w = f + -3
	az = 0
	aA = base.B2i32(w != az)
	aB = 3
	x = c + aB
	if x&aB == az {
		g = aA
		d = x
		e = w
		goto a
	}
	if w == 0 {
		g = aA
		d = x
		e = w
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if a1 == 10 {
		j = x
		k = w
		goto b
	}
	aC = f + -4
	g = base.B2i32(aC != 0)
	d = c + 4
	e = aC
	goto a
t:
	aH = aG + -1
	if aH != 0 {
		E = E + 1
		aG = aH
		goto s
	}
	goto f
v:
	X = F - c + 1
	goto w
x:
	l = X
	goto y
K:
	return 0
B:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(ba)
	z = l0
	goto d
}
func Fn9828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var f, t, c, w, d, g, x, y, z, h, A, C, k, D, l, E i
	var F, G, H, n, K, L, N, O, P, Q, R, S, T, V, o, W i
	var X, q, Y, Z, r, s, e j
	f = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(f)
	*I(p.Add(a, v(u(c))+56)) = f
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if g == 11 {
		goto d
	}
	if g != 6 {
		goto e
	}
d:
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 140, 4)))
	X = m.T0[y].(func(*base.Module, i) j)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(h)
	if h != 0 {
		goto f
	}
	q = X
g:
	e = q
b:
	V = i(*B(p.Add(a, v(u(c))+60)))
	if V != 1 {
		goto h
	}
	o = 0
	*I(p.Add(a, v(u(c))+56)) = o
	*B(p.Add(a, v(u(c))+60)) = b(o)
	W = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, W)
	a = m.M
h:
	m.G0 = c + 64
	return e
c:
	e = -1
	goto b
i:
	if E == 0 {
		goto j
	}
	L = 1
	*B(p.Add(a, u(l4))) = b(L)
	goto c
a:
	G = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if H != 1 {
		goto k
	}
	n = 0
	*I(p.Add(a, v(u(c))+56)) = n
	*B(p.Add(a, v(u(c))+60)) = b(n)
	K = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, K)
	a = m.M
k:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	return 0
e:
	A = *I(p.Add(a, u(d)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	k = m.T0[C].(func(*base.Module, i, i) i)(m, d, c+44)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(l)
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto l
	}
	e = 0
	goto b
f:
	q = -1
	goto g
l:
	E = Fn27293(m, k, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	N = *I(p.Add(a, v(u(c))+20))
	O = *I(p.Add(a, v(u(c))+16))
	P = *I(p.Add(a, v(u(c))+24))
	Q = *I(p.Add(a, v(u(c))+4))
	R = *I(p.Add(a, v(u(c))+8))
	S = *I(p.Add(a, v(u(c))+12))
	Z = j(*U(p.Add(a, v(u(c))+28)))
	r = base.I64_extend_i32_u(N<<6|O<<12|P)<<24 | base.I64_extend_i32_u((Q*13+R)<<5|S)<<41 + Z
	T = i(*B(p.Add(a, v(u(c))+32)))
	if T != 0 {
		goto m
	}
	s = r
n:
	e = s
	goto b
m:
	s = 0 - r
	goto n
}
func Fn9886(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var r, b, s, t, w, x, y, z, A, B, C, g, D, E, F, G i
	var h, H, J, K, L, c, N, O, P, Q, R, S, T, U, V, k i
	var W, X, Y, Z, l, aa, ab, ac, e, ad, ae, af, ag, ah, n, ai i
	var o, aj, ak, al i
	var am, an j
	var ao, ap, aq f
	var q d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 2 {
		goto b
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 672, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 8 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 188, 4)))
	am = m.T0[E].(func(*base.Module, i) j)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 164, 4)))
	ao = m.T0[J].(func(*base.Module, i, i, j, j, i, d) f)(m, h, l1, l2, l3, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return ao
b:
	L = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 2 {
		goto c
	}
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 672, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 8 {
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	an = m.T0[X].(func(*base.Module, i) j)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if an != 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 164, 4)))
	ap = m.T0[ab].(func(*base.Module, i, i, j, j, i, d) f)(m, l, l1, l2, l3, l4, l5)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return ap
	}
a:
	return f(0)
c:
	e = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		return f(1)
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 672, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = ag + -4
	if 2 < u(n) {
		o = 1
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 9762840, 4)))
	o = ai
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	q = Fn9879(m, l1, aj, o, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if base.F64_ne(q, d(-1)) != 0 {
		goto e
	}
	aq = Fn13329(m, e, l5, f(0.3333))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return aq
e:
	return base.F32_demote_f64(q)
}
func Fn10429(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, d, q, r, e, s, t, f, w, x, g, y, z i
	var h, A, C, j, D, E, k, F i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 1))))
	if l != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+468)) = c
		*B(p.Add(a, v(u(l0))+472)) = b(c)
		n = *I(p.Add(a, v(u(l0))+456))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+456)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+452)))
	if o != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+448)) = d
		*B(p.Add(a, v(u(l0))+452)) = b(d)
		q = *I(p.Add(a, v(u(l0))+436))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+436)) = 0
	}
	r = i(*B(p.Add(a, v(u(l0))+352)))
	if r != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+348)) = e
		*B(p.Add(a, v(u(l0))+352)) = b(e)
		s = *I(p.Add(a, v(u(l0))+336))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+336)) = 0
	}
	t = i(*B(p.Add(a, v(u(l0))+332)))
	if t != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+328)) = f
		*B(p.Add(a, v(u(l0))+332)) = b(f)
		w = *I(p.Add(a, v(u(l0))+316))
		Fn9058(m, w)
		a = m.M
		*J(p.Add(a, v(u(l0))+316)) = 0
	}
	x = i(*B(p.Add(a, v(u(l0))+236)))
	if x != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+232)) = g
		*B(p.Add(a, v(u(l0))+236)) = b(g)
		y = *I(p.Add(a, v(u(l0))+220))
		Fn9058(m, y)
		a = m.M
		*J(p.Add(a, v(u(l0))+220)) = 0
	}
	z = i(*B(p.Add(a, v(u(l0))+216)))
	if z != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(l0))+212)) = h
		*B(p.Add(a, v(u(l0))+216)) = b(h)
		A = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, A)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	C = i(*B(p.Add(a, v(u(l0))+196)))
	if C != 1 {
	} else {
		j = 0
		*I(p.Add(a, v(u(l0))+192)) = j
		*B(p.Add(a, v(u(l0))+196)) = b(j)
		D = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, D)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	E = i(*B(p.Add(a, v(u(l0))+40)))
	if E != 1 {
	} else {
		k = 0
		*I(p.Add(a, v(u(l0))+36)) = k
		*B(p.Add(a, v(u(l0))+40)) = b(k)
		F = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, F)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn10996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, x, d, y, g, k, l, z, A, C, D, E, n, F, o, G i
	var q, K, L, N, r, O, P, Q, R, S, T, V, W, s, e, X i
	var Y, Z, aa, ab, f, ac i
	var t, w j
	_ = T
	c = l2
	x = m.G0
	d = x - 16
	m.G0 = d
	if u(c) < 13 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17902216, 4)))
	if l1 == y {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 4)))
	if u(g+-1) < 7 {
		goto f
	}
	if g != 31 {
		goto c
	}
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	if u(k+-1) < 7 {
		goto g
	}
	l = 0
h:
	z = Fn23496(m, l1, c, l, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	n = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	base.MemoryFill(m, C, i(0), n)
j:
	o = 0
	Fn52178(m, 1416, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 7
d:
	m.G0 = d + 16
	return f
k:
	Fn10997(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = *J(p.Add(a, v(u(l0))+224))
	if t&4294967296 == 0 {
		goto e
	}
	q = *I(p.Add(a, u(l1)))
	if q == base.I32_wrap_i64(t) {
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 108, 4)))
	r = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
	base.MemoryFill(m, K, i(0), r)
l:
	w = *J(p.Add(a, v(u(l0))+224))
	if w&4294967296 == 0 {
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+40))
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(w)
	*I(p.Add(a, v(u(d))+4)) = q
	*I(p.Add(a, u(d))) = P
	Fn52178(m, 3643, 0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 7
	goto d
g:
	l = k
	goto h
a:
	return 0
e:
	if u(c) < 767 {
		goto m
	}
	R = *I(p.Add(a, v(u(l0))+24))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1691, 1))))
	if S&1 == 0 {
		s = l1
		goto n
	}
m:
	T = Fn28756(m, l0+160, l1, c, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+160))
	s = W
n:
	e = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, v(u(l0))+156))
	switch X + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
b:
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+ab)), 0, 4))) = s
	f = 0
	goto d
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	goto b
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
	Y = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(Y)
	Z = i(u(c) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(Z)
	goto b
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(c)
	goto b
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
	goto b
}
func Fn11014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, c, e, C, n, h, k, o, D, q, g, f, E, r, F i
	var G, s, t, w, x, H, J, K, L, N, O, P, y, Q, l, R i
	var z, S i
	var T j
	d = 0
	A = m.G0
	c = A - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(c))+40)) = 80
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*I(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+28)) = c + 45
	e = l0 + 160
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if C != 0 {
		g = d
		f = e
		goto a
	}
	n = i(*B(p.Add(a, v(u(l1))+20)))
	if 9 < u(n) {
		g = d
		f = e
		goto a
	}
	if i(1)<<(uint(n)%32)&519 == 0 {
		g = d
		f = e
		goto a
	}
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(h) < u(k) {
		g = d
		f = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	D = base.B2i32(u(h) < u(k+o))
	if u(h) < u(k+o) {
		goto d
	}
	q = e
e:
	g = D
	f = q
a:
	E = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = r
	*I(p.Add(a, v(u(c))+20)) = 10839184
	F = Fn28890(m, l1, c+20, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	s = 7
	if F != 0 {
		l = s
		goto c
	}
	if g != 0 {
		goto f
	}
	t = l0 + 164
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1504, 4)))
	if u(w) <= u(x) {
		goto h
	}
	*I(p.Add(a, v(u(c))+4)) = x
	*I(p.Add(a, u(c))) = 367165
	Fn52178(m, 1301, 0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	l = s
c:
	R = i(*B(p.Add(a, v(u(c))+44)))
	if R != 1 {
		goto i
	}
	z = 0
	*I(p.Add(a, v(u(c))+40)) = z
	*B(p.Add(a, v(u(c))+44)) = b(z)
	S = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, S)
	a = m.M
i:
	m.G0 = c + 128
	return l
d:
	q = c + 28
	goto e
b:
	O = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if P != 1 {
		goto j
	}
	y = 0
	*I(p.Add(a, v(u(c))+40)) = y
	*B(p.Add(a, v(u(c))+44)) = b(y)
	Q = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, Q)
	a = m.M
j:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return 0
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	L = Fn10965(m, l0, J, w, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	l = L
	goto c
f:
	t = c + 32
	goto g
}
func Fn14596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, T, U, V, W, X, w, x, y, Y, Z, aa, aw i
	var d, b, e, ab, ax, z, ac, f, A, C, ay, ad, g, h, ae, az i
	var aA, af, D, aB, E, ag, ah, F, G, H, c, k, K, L, N, O i
	var ai, aj, ak, al, am, l, aC, n, o, an, ao, ap, P, Q, aq, ar i
	var as, at, au, av, R i
	var S j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q == 0 {
		goto f
	}
	r = 0
	if q == r {
		w = r
		goto a
	}
	s = l1
	t = l2
	T = q
g:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if U != V {
		goto h
	}
	W = 1
	X = T + -1
	if X != 0 {
		s = s + W
		t = t + W
		T = X
		goto g
	}
	w = r
a:
	return base.B2i32(0 < w)
f:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y == x {
		R = x
		goto b
	}
	Y = 4
	Z = l1 + Y
	aa = l2 + Y
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 1))))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 8)))
	if v(S) < 4294967296 {
		ao = Z
		ap = aa
		goto i
	}
	d = Z
	b = base.I32_wrap_i64(S) + 16
	e = aa
	ab = base.I32_wrap_i64(j(v(S)>>32)) * 20
j:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if ax != 1 {
		g = d
		h = e
		goto c
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if z != ac {
		goto k
	}
	f = 1
	A = d + f
	C = e + f
	if u(f) < u((z+f)&255) {
		g = A
		h = C
		goto c
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if ay != 0 {
		n = A
		o = C
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	n = A + ad
	o = C + ad
d:
	an = ab + -20
	if an != 0 {
		d = n
		b = b + 20
		e = o
		ab = an
		goto j
	}
	ao = n
	ap = o
i:
	if aw&1 == 0 {
		R = x
		goto b
	}
	P = ap
	Q = ao
	aq = 8
l:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ar != as {
		goto m
	}
	at = 1
	au = aq + -1
	if au != 0 {
		P = P + at
		Q = Q + at
		aq = au
		goto l
	}
	av = 0
n:
	R = i(u(av) >> 31)
b:
	return R
h:
	w = U - V
	goto a
o:
	n = G + c
	o = H + c
	goto d
k:
	return base.B2i32(u(z) < u(ac))
c:
	ae = 1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+ae)), 0, 1))))
	if az != ae {
		goto p
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	af = -4
	D = aA + af
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = aB + af
	if u(D) < u(E) {
		goto q
	}
	ag = E
r:
	ah = 4
	G = g + ah
	H = h + ah
	c = E
	k = D
	K = ag
s:
	L = 0
	if K == L {
		l = L
		goto e
	}
	N = H
	O = G
	ai = K
t:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aj != ak {
		goto u
	}
	al = 1
	am = ai + -1
	if am != 0 {
		N = N + al
		O = O + al
		ai = am
		goto t
	}
	l = L
e:
	if l == 0 {
		goto v
	}
	return i(u(l) >> 31)
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	G = g
	H = h
	c = F
	k = F
	K = F
	goto s
q:
	ag = D
	goto r
v:
	if c == k {
		goto o
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aC != 1 {
		goto w
	}
	return base.B2i32(u(k) < u(c))
u:
	l = aj - ak
	goto e
w:
	return base.B2i32(u(c) < u(k))
m:
	av = ar - as
	goto n
}
func Fn15656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, q, g, r, s, t, w, x, y, z, A, C, e, h, D i
	var E, F, f, d, G, H, K, L, N, O, P, Q, R, k, T, U i
	var V, W, X, l, Y, n i
	var Z, aa j
	_ = w
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if q != 0 {
		goto c
	}
	n = 0
d:
	m.G0 = c + 32
	return n
c:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(g)
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn26874(m, c+12, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28764(m, c+12, 1015363, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn26874(m, c+12, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+848))
	e = *I(p.Add(a, v(u(c))+12))
	if e != 0 {
		goto e
	}
	f = 0
b:
	d = Fn9646(m, c, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn15171(m, C+84, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < U {
		goto g
	}
	V = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
g:
	X = i(*B(p.Add(a, v(u(c))+28)))
	if X != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	Y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Y)
	a = m.M
h:
	n = base.B2i32(H != 0)
	goto d
a:
	Q = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if R != 1 {
		goto i
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	T = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, T)
	a = m.M
i:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return 0
e:
	h = *I(p.Add(a, v(u(c))+16))
	D = *I(p.Add(a, v(u(c))+24))
	if u(D) <= u(h) {
		f = e
		goto b
	}
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))) = b(E)
	F = *I(p.Add(a, v(u(c))+12))
	f = F
	goto b
f:
	L = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < N {
		goto j
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn15773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, c, T, U, V, t, W, X, Y, w, Z, aa, ab, ac, ad, x i
	var ae, y, af, z, ag, j, ah, A, e, l, C, D, f, b, n, g i
	var ai, aj, E, o, F, G, H, h, q, J, K, r, s, L, N, ak i
	var al, O, am, an, ao, P, ap, aq, ar, as, d, at, au, av, aw, Q i
	var ax, ay, az, aA, R, aB, aC, aD, aE i
	_, _, _, _, _ = ab, ar, au, ay, aC
	S = m.G0
	c = S - 16
	m.G0 = c
	Fn15759(m, l0+4, l1, 17822332)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if U == l2 {
		goto c
	}
	V = Fn9478(m, l2)
	a = m.M
	t = Fn52155(m, 17822332, l2, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = t
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if Y == X {
		goto c
	}
	w = *I(p.Add(a, k[1]))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, w, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = Fn9478(m, l3)
	a = m.M
	x = Fn52155(m, 17822332, l3, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = x
	y = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = x
	*I(p.Add(a, v(u(c))+4)) = af
	if y != 0 {
		goto i
	}
	z = 9359917
j:
	*I(p.Add(a, u(c))) = z
	ag = m.G0
	j = ag - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = c
	ah = *I(p.Add(a, v(u(j))+12))
	A = 3
	e = 0
	l = ah
k:
	C = l + 4
	*I(p.Add(a, v(u(j))+12)) = C
	D = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if f == D {
		F = D
		goto d
	}
	b = f
	n = 0
l:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch g + -92 {
	case 0:
		goto m
	case 1, 2:
		o = b
		goto b
	case 3:
		goto n
	default:
	}
	if g == 0 {
		F = n
		goto d
	}
	if g != 37 {
		o = b
		goto b
	}
n:
	if b != f {
		goto o
	}
	if g != 37 {
		goto e
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if ai != 0 {
		goto e
	}
	h = 1
	q = e << 8
f:
	J = 127
	if u(h) < u(J) {
		goto p
	}
	K = J
q:
	r = K
	s = q
g:
	L = r + s
	N = A + -1
	if N != 0 {
		A = N
		e = L
		l = C
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = L
	ak = *I(p.Add(a, v(u(l0))+32))
	if ak == l4 {
		goto h
	}
	al = Fn9478(m, l4)
	a = m.M
	O = Fn52155(m, 17822332, l4, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = O
	if l5 != 0 {
		goto r
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if ao == an {
		goto h
	}
r:
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, P, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	d = l0 + 44
	at = *I(p.Add(a, v(u(l0))+28))
	au = Fn7951(m, d, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn7959(m, d, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+24))
	ax = Fn9478(m, Q)
	a = m.M
	ay = Fn7953(m, d, Q, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn7959(m, d, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+32))
	aB = Fn9478(m, R)
	a = m.M
	aC = Fn7953(m, d, R, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn7959(m, d, 0)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
i:
	z = y
	goto j
o:
	G = e << 8
	H = b - f + 2
	if H == 0 {
		r = n
		s = G
		goto g
	}
	h = H
	q = G
	goto f
e:
	h = 2
	q = e << 8
	goto f
d:
	r = F
	s = e << 8
	goto g
b:
	b = o + 1
	n = 128
	goto l
m:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if aj != 0 {
		goto s
	}
	E = b
t:
	o = E
	goto b
s:
	E = b + 1
	goto t
p:
	K = h
	goto q
}
func Fn16104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, d, l, n, c, o, f, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, g, e, J, K, L, N, O, P, Q, R i
	var T, U, V, h, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak j
	k = m.G0
	d = k - 48
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 47, 1))))
	if n != 1 {
		goto a
	}
	c = Fn9646(m, d+8, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = Fn9646(m, c+12, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	t = Fn9646(m, c+24, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = H
	g = 0
	e = Fn16105(m, l1, g, g, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = e
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 47, 1))) = b(X)
	*I(p.Add(a, u(l1))) = e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = Y + 1
	Z = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < Z {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
f:
	ac = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ac {
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
g:
	af = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < af {
		goto a
	}
	ag = *I(p.Add(a, u(c)))
	ah = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
a:
	m.G0 = d + 48
	return
c:
	C = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
b:
	return
d:
	x = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < y {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, z, A&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
e:
	K = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, v(u(c))+24))
	O = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	P = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < P {
		goto k
	}
	Q = *I(p.Add(a, v(u(c))+12))
	R = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, Q, R&2147483647)
	a = m.M
k:
	T = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < T {
		goto l
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto b
}
func Fn16701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, x, y, z, A, C, g, D, c, E, h, F, d, G i
	var H, k, o, e, J, K, L, N, O, P, Q, l, R, S, T, U i
	var V, W, X, Y, q, r, Z, n, aa, ab, ac, ad, ae, af, ag, ah i
	var f i
	var ai j
	s = m.G0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if t == 0 {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if w != 0 {
		goto d
	}
	x = Fn13831(m, l1, l0, l0+164)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto e
	}
	z = 1
	*B(p.Add(a, v(u(l0))+168)) = b(z)
d:
	A = Fn16660(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if A != 0 {
		goto e
	}
	g = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4)))
	if c == g {
		h = g
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	*I(p.Add(a, v(u(c))+476)) = 0
	h = E
h:
	F = 0
	*B(p.Add(a, v(u(l0))+105)) = b(F)
	d = g
i:
	G = *I(p.Add(a, v(u(l0))+128))
	if u(G) <= u(d) {
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+116))
	k = d << 2
	o = H + k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if J != 0 {
		l = e
		goto k
	}
	K = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, e, l1, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+k)), 0, 4)))
	l = Q
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 544, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, l, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	V = i(*B(p.Add(a, v(u(l0))+105)))
	if V != 0 {
		q = 1
		goto l
	}
	W = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+k)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 105, 1))))
	q = Y
l:
	r = 1
	Z = q & r
	*B(p.Add(a, v(u(l0))+105)) = b(Z)
	d = d + r
	goto i
e:
	return 1
c:
	return 0
b:
	if c == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
m:
	return f
f:
	f = 1
	goto b
g:
	if ae != 0 {
		f = n
		goto b
	}
	ah = 1
	*B(p.Add(a, v(u(l0))+103)) = b(ah)
	f = 0
	goto b
a:
	ag = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	if c == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
n:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
j:
	n = 1
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 660, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		f = n
		goto b
	}
	ae = Fn16661(m, l0, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn17329(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, c, h, r, s, t, w, x, y, z, A, C, D, E, F, k i
	var G, H, J, K, L, N, f, O, P, Q, R, l, S, T, U, V i
	var W, g, X, Y, Z i
	var n, o, e d
	var aa, ab j
	q = m.G0
	c = q - 48
	m.G0 = c
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(h)
	*B(p.Add(a, v(u(c))+20)) = b(h)
	*I(p.Add(a, v(u(c))+16)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 160, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, l0, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = d(0)
	if t != 0 {
		e = n
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if x != 0 {
		e = n
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = A
	o = Fn28920(m, c+16, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	R = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if l == 0 {
		e = o
		goto b
	}
	S = *I(p.Add(a, u(c)))
	m.T0[l].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	e = o
b:
	V = i(*B(p.Add(a, v(u(c))+40)))
	if V != 1 {
		goto c
	}
	W = i(*B(p.Add(a, v(u(c))+20)))
	if W&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+16))
	if g == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i))(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
c:
	m.G0 = c + 48
	return e
a:
	K = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if L != 1 {
		goto e
	}
	N = i(*B(p.Add(a, v(u(c))+20)))
	if N&1 != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
e:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
d:
	return d(0)
f:
	E = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if k == 0 {
		goto h
	}
	G = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
i:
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
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17981(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var w, b, x, n, d, y, o, z, A, q, e, B, r, C, D, c i
	var E, F, G, K, L, N, O, P, Q, s, f, R, t, S, T, U i
	var V, W, X, Y, Z i
	var g, l, aa, ab j
	_, _, _, _, _, _, _ = z, C, N, P, S, W, Y
	w = m.G0
	b = w - 48
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	x = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(x)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		o = n
		goto d
	}
	d = Fn9012(m, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	o = d
d:
	z = Fn17982(m, b+24, l1, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+20))
	if q != 0 {
		r = q
		goto e
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	r = e
e:
	C = Fn17982(m, b+24, l2, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn17561(m, l0+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = l
	F = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(F)
	G = base.AtomicLoad32_8u(m, i(0), i(17825976))
	if G&1 != 0 {
		goto b
	}
	K = Fn8947(m, 17825976)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825968, 8))) = 10
	*I(p.Add(a, k[2])) = 10041731
	Fn8949(m, 17825976)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17825960, 4)))
	*I(p.Add(a, v(u(b))+8)) = Q
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 17825968, 8)))
	*J(p.Add(a, v(u(b))+16)) = aa
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	f = Fn9012(m, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	t = f
f:
	S = Fn17708(m, c, b+8, b+24, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn17976(m, l0, 11, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Y = Fn17561(m, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	m.G0 = b + 48
	return
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn17561(m, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
c:
	return
}
func Fn18010(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var w, b, x, n, d, y, o, z, A, q, e, B, r, C, D, c i
	var E, F, G, K, L, N, O, P, Q, s, f, R, t, S, T, U i
	var V, W, X, Y, Z i
	var g, l, aa, ab j
	_, _, _, _, _, _, _ = z, C, N, P, S, W, Y
	w = m.G0
	b = w - 48
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	x = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(x)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		o = n
		goto d
	}
	d = Fn9012(m, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	o = d
d:
	z = Fn17982(m, b+24, l1, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+20))
	if q != 0 {
		r = q
		goto e
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	r = e
e:
	C = Fn17982(m, b+24, l2, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn17561(m, l0+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = l
	F = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(F)
	G = base.AtomicLoad32_8u(m, i(0), i(17826048))
	if G&1 != 0 {
		goto b
	}
	K = Fn8947(m, 17826048)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17826040, 8))) = 7
	*I(p.Add(a, k[3])) = 10041757
	Fn8949(m, 17826048)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17826032, 4)))
	*I(p.Add(a, v(u(b))+8)) = Q
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 17826040, 8)))
	*J(p.Add(a, v(u(b))+16)) = aa
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	f = Fn9012(m, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	t = f
f:
	S = Fn17708(m, c, b+8, b+24, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn17976(m, l0, 22, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Y = Fn17561(m, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	m.G0 = b + 48
	return
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn17561(m, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
c:
	return
}
func Fn18222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, w, f, x, y, k, z, A, C, D, c, E, F, g, G i
	var H, J, K, L, N, O, h, P, l, Q, R, S, n, T, j, U i
	var V, W, o, X, q, Y, Z, aa, ab, ac, ad, r, ae, s, af, ag i
	var ah, d i
	e = 1
	t = Fn12006(m, l0, l1, 0, e, e, 246)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	f = 1
	x = Fn12006(m, l0, l1, f, 2, f, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = f
		goto b
	}
	k = 1
	z = Fn12006(m, l0, l1, 2, 3, k, 15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = k
		goto b
	}
	C = 30
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if F == 5 {
		goto d
	}
	g = E
e:
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		h = g
		goto f
	}
	L = *I(p.Add(a, v(u(c))+44))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 88, 4)))
	O = base.I32_div_u_s(g, N)
	h = O
f:
	P = base.I32_div_u_s(h, i(3))
	l = i(*B(p.Add(a, v(u(l0))+104)))
	Q = 31
	*B(p.Add(a, v(u(l0))+104)) = b(Q)
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = n
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	j = T * (h + P + l + base.B2i32(l != 0) + 1)
	*I(p.Add(a, v(u(l0))+80)) = j
	if 65535 < u(j) {
		goto g
	}
	U = 15
	*B(p.Add(a, v(u(l0))+98)) = b(U)
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o != 3 {
		goto h
	}
	X = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 196, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		r = 0
		goto i
	}
	ac = Fn18221(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = ac
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = r
	ae = *I(p.Add(a, v(u(l0))+128))
	s = ae
j:
	af = *I(p.Add(a, v(u(l0))+116))
	ag = Fn12049(m, s, af, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = ag
b:
	return d
a:
	return 0
d:
	g = 22
	goto e
g:
	if !(16777215 < u(j)) {
		V = 250
		*B(p.Add(a, v(u(l0))+98)) = b(V)
		goto c
	}
	W = 251
	*B(p.Add(a, v(u(l0))+98)) = b(W)
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 14816032
	s = o
	goto j
}
func Fn18290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, A, C, f, D, E, h, F, G, H, k, l, J, K, L, N i
	var g, n, O, P, Q, R, S, o, T, U, V, W, q, X, r, Y i
	var Z, aa, ab, ac, ad, ae, s, af, ag, t, ah, d, ai, aj, ak, al i
	var am, w, c i
	var x, y, z j
	e = 1
	A = Fn12006(m, l0, l1, 0, e, e, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		c = e
		goto b
	}
	f = 1
	D = Fn12006(m, l0, l1, f, 4, f, 15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = f
		goto b
	}
	h = 1
	F = Fn12006(m, l0, l1, 4, 5, h, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = h
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	l = l0 + 44
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 664, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 4
	if u(k) < u(g) {
		goto d
	}
	n = g
e:
	O = Fn13022(m, l, L, H+g, n+-1, 11, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = 1
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	S = *I(p.Add(a, v(u(l0))+44))
	o = Fn18181(m, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = *I(p.Add(a, v(u(l0))+44))
	q = Fn18181(m, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u(q) < u(o) {
		goto f
	}
	r = q
g:
	Y = *I(p.Add(a, v(u(l0))+128))
	if u(Y) < 4 {
		x = 63
		goto h
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	ab = *I(p.Add(a, v(u(l0))+44))
	ac = Fn18181(m, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = base.I64_extend_i32_u(ac) * 63
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 88, 4)))
	y = (x + base.I64_extend_i32_u(r)<<6) * base.I64_extend_i32_u(s)
	if v(y) < 16777217 {
		z = y
		goto i
	}
	af = 1
	*B(p.Add(a, v(u(l0))+105)) = b(af)
	z = 16777216
i:
	ag = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ag)
	t = base.I32_wrap_i64(z)
	ah = base.I32_rem_u_s(t, s)
	d = t - ah
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto j
	}
	ai = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ai)
c:
	al = i(*B(p.Add(a, v(u(l0))+105)))
	if al != 0 {
		w = 1
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	w = base.B2i32(u(am) < u(d))
k:
	*B(p.Add(a, v(u(l0))+105)) = b(w)
	c = 0
b:
	return c
a:
	return 0
d:
	n = k
	goto e
f:
	r = o
	goto g
j:
	if !(16777215 < u(d)) {
		aj = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aj)
		goto c
	}
	ak = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ak)
	goto c
}
func Fn19035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, d, l, n, o, q, r, s, t, w, x, y, z i
	var e, A, B, C, D, E, F, G, f, H, K, L, N, O, P, Q i
	var R, T, U, V, W, c, X, Y, Z i
	var aa, ab j
	g = m.G0
	b = g - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = 1090921693184
	*I(p.Add(a, v(u(b))+24)) = 10839004
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn9782(m, b+36, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	q = *I(p.Add(a, v(u(b))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28843(m, l2, (o-n)>>2, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = 1
		goto c
	}
	*J(p.Add(a, v(u(b))+4)) = 1090921693184
	*I(p.Add(a, u(b))) = 10839004
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn9782(m, b+12, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l2))+8))
	C = *I(p.Add(a, v(u(l2))+12))
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = Fn28843(m, l2, (C-B)>>2, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	U = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < U {
		c = f
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, V, W&2147483647)
	a = m.M
	c = f
c:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < X {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
e:
	m.G0 = b + 48
	return c
b:
	return 0
a:
	P = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < Q {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, R, T&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto b
d:
	K = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < L {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, N, O&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn19546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, s, t, w, h, x, y, e, z, c, A, f, C, k, D i
	var E, F, G, H, l, K, L, n, N, g i
	var o, O, q, P j
	_ = E
	r = m.G0
	d = r - 32
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if 2 < u(t-w) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	h = 0
	Fn52178(m, 1582, h, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = h
b:
	m.G0 = d + 32
	return g
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 904, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = o
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	C = 8
	*B(p.Add(a, v(u(c))+98)) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 4
	*B(p.Add(a, v(u(c))+176)) = b(f)
	*I(p.Add(a, v(u(c))+172)) = f
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10014888
	O = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = O * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto e
	}
	k = base.I32_wrap_i64(q)
f:
	*I(p.Add(a, v(u(c))+80)) = k
	D = *I(p.Add(a, v(u(c))+128))
	E = Fn17274(m, c+184, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	g = e
	goto b
a:
	return 0
e:
	k = -1
	goto f
g:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
	if H != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+172)) = l
	*B(p.Add(a, v(u(c))+176)) = b(l)
	K = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, v(u(c))+160)) = 0
h:
	*I(p.Add(a, u(c))) = 9948048
	L = i(*B(p.Add(a, v(u(c))+40)))
	if L != 1 {
		goto i
	}
	n = 0
	*I(p.Add(a, v(u(c))+36)) = n
	*B(p.Add(a, v(u(c))+40)) = b(n)
	N = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn20034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, D, r, E, s, F, G, H, K, t, L, N, f, O, P i
	var Q, e, l, g, n, o, R, q, S, w, T, V, x, W, X, d i
	var Y, Z, aa, y, h i
	var z, ab, A j
	C = m.G0
	c = C - 48
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if D != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+v(k[4])))
	if r == 512 {
		goto a
	}
	if r == 1024 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = E
	s = 0
	Fn52178(m, 3566, s, c+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	h = s
c:
	m.G0 = c + 48
	return h
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if H-K == 3 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = G
	t = 0
	Fn52178(m, 1582, t, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		h = t
		goto c
	}
b:
	return 0
e:
	N = *I(p.Add(a, v(u(l1))+12))
	f = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if f == 0 {
		h = f
		goto c
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = z
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	e = 2
	l = P + Q<<(uint(e)%32)
	g = *I(p.Add(a, v(u(l3))+24))
	n = 6
	o = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>(uint(n)%32))&o)), 0, 4)))
	q = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+g&q<<(uint(e)%32))), 0, 4)))
	w = g + 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(w)>>(uint(n)%32))&o)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+w&q<<(uint(e)%32))), 0, 4)))
	x = g + e
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(x)>>(uint(n)%32))&o)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+x&q<<(uint(e)%32))), 0, 4)))
	d = Fn19406(m, f, c+32, S, V, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(Z)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	aa = 8
	*B(p.Add(a, v(u(d))+98)) = b(aa)
	*I(p.Add(a, u(d))) = 9883872
	ab = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = ab * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto f
	}
	y = base.I32_wrap_i64(A)
g:
	*I(p.Add(a, v(u(d))+80)) = y
	h = f
	goto c
f:
	y = -1
	goto g
}
func Fn20567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, L, h, y, j, k, z, N, l, A, e, B, C, D, n, f i
	var o, E, F, b, O, c, q, G, r, P, H, J, s, g, t, Q i
	var w, R, K, d i
	if l1 == l2 {
		d = l3
		goto a
	}
	if l2 != l3 {
		goto c
	}
	d = l1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = d
	return
c:
	x = l1 + 4
	if x != l2 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l3 - l2
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, l1, x, h)
e:
	y = l1 + h
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = L
	d = y
	goto a
d:
	if l2+4 != l3 {
		goto f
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
f:
	l = l2 - l1
	A = 2
	e = l >> (uint(A) % 32)
	B = l3 - l2
	C = B >> (uint(A) % 32)
	if e == C {
		goto g
	}
	n = e
	o = C
	D = n
	f = o
h:
	E = base.I32_rem_s(D, f)
	if E != 0 {
		n = f
		o = E
		D = n
		f = o
		goto h
	}
	F = l1 + f<<2
i:
	b = F + -4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = b + l
	r = b
	c = q
	G = r
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = P
	H = 2
	J = (l3 - c) >> (uint(H) % 32)
	if e < J {
		goto k
	}
	s = l1 + (e-J)<<(uint(H)%32)
l:
	if s != b {
		q = s
		r = c
		c = q
		G = r
		goto j
	}
	*I(p.Add(a, u(c))) = O
	if b != l1 {
		F = b
		goto i
	}
	d = l1 + B
	goto a
g:
	g = 0
m:
	t = l1 + g
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = l2 + g
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(t))) = R
	*I(p.Add(a, u(w))) = Q
	if t+4 == l2 {
		goto n
	}
	K = 4
	if w+K != l3 {
		g = g + K
		goto m
	}
n:
	d = l2
	goto a
k:
	s = c + l
	goto l
}
func Fn20568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, L, h, y, j, k, z, N, l, A, e, B, C, D, n, f i
	var o, E, F, b, O, c, q, G, r, P, H, J, s, g, t, Q i
	var w, R, K, d i
	if l1 == l2 {
		d = l3
		goto a
	}
	if l2 != l3 {
		goto c
	}
	d = l1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = d
	return
c:
	x = l1 + 4
	if x != l2 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l3 - l2
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, l1, x, h)
e:
	y = l1 + h
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = L
	d = y
	goto a
d:
	if l2+4 != l3 {
		goto f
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
f:
	l = l2 - l1
	A = 2
	e = l >> (uint(A) % 32)
	B = l3 - l2
	C = B >> (uint(A) % 32)
	if e == C {
		goto g
	}
	n = e
	o = C
	D = n
	f = o
h:
	E = base.I32_rem_s(D, f)
	if E != 0 {
		n = f
		o = E
		D = n
		f = o
		goto h
	}
	F = l1 + f<<2
i:
	b = F + -4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = b + l
	r = b
	c = q
	G = r
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = P
	H = 2
	J = (l3 - c) >> (uint(H) % 32)
	if e < J {
		goto k
	}
	s = l1 + (e-J)<<(uint(H)%32)
l:
	if s != b {
		q = s
		r = c
		c = q
		G = r
		goto j
	}
	*I(p.Add(a, u(c))) = O
	if b != l1 {
		F = b
		goto i
	}
	d = l1 + B
	goto a
g:
	g = 0
m:
	t = l1 + g
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = l2 + g
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(t))) = R
	*I(p.Add(a, u(w))) = Q
	if t+4 == l2 {
		goto n
	}
	K = 4
	if w+K != l3 {
		g = g + K
		goto m
	}
n:
	d = l2
	goto a
k:
	s = c + l
	goto l
}
func Fn20911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, D, E, e, n, F, o, q, r, k, f, G, s, H, K i
	var L, t, w, g, N, l, O, P, Q, c, x, d, y i
	var z, h j
	A = m.G0
	C = Fn20910(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		y = 1
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1024, 4)))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1040, 1))) = b(n)
	F = *I(p.Add(a, v(u(e))+76))
	if F == n {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	r = *I(p.Add(a, v(u(e))+64))
	if q == r {
		goto b
	}
	k = o
	f = q
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 488, 1))))
	s = 4
	H = G | s
	*B(p.Add(a, v(u(k))+488)) = b(H)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	L = K | s
	*B(p.Add(a, v(u(f))+56)) = b(L)
	t = *I(p.Add(a, v(u(f))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 524, 4)))
	if w != r {
		k = t
		f = w
		goto d
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(N-l) < 768 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = l + 768
	c = l
f:
	if c == 0 {
		goto g
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = -1
	x = 20
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = z
	*I(p.Add(a, v(u(c))+24)) = l0 + x
	base.MemoryFill(m, c+32, i(0), i(56))
	base.MemoryFill(m, c+112, i(0), i(52))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = d
	*B(p.Add(a, v(u(c))+172)) = b(d)
	*J(p.Add(a, v(u(c))+164)) = 4294967295
	h = 0
	*J(p.Add(a, v(u(c))+176)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 1))) = b(d)
	*J(p.Add(a, v(u(c))+196)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 1))) = b(d)
	*J(p.Add(a, v(u(c))+216)) = h
	*I(p.Add(a, u(c))) = 10269684
g:
	*I(p.Add(a, v(u(e))+132)) = c
	y = base.B2i32(c == 0)
c:
	return y
a:
	return 0
e:
	O = Fn52150(m, g, 768)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto f
	}
	m.ExcPending = 0
	m.G0 = A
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
func Fn20912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, D, E, e, n, F, o, q, r, k, f, G, s, H, K i
	var L, t, w, g, N, l, O, P, Q, c, x, d, y i
	var z, h j
	A = m.G0
	C = Fn20910(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		y = 1
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1024, 4)))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1040, 1))) = b(n)
	F = *I(p.Add(a, v(u(e))+76))
	if F == n {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	r = *I(p.Add(a, v(u(e))+64))
	if q == r {
		goto b
	}
	k = o
	f = q
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 488, 1))))
	s = 4
	H = G | s
	*B(p.Add(a, v(u(k))+488)) = b(H)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	L = K | s
	*B(p.Add(a, v(u(f))+56)) = b(L)
	t = *I(p.Add(a, v(u(f))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 524, 4)))
	if w != r {
		k = t
		f = w
		goto d
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(N-l) < 736 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = l + 736
	c = l
f:
	if c == 0 {
		goto g
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = -1
	x = 20
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = z
	*I(p.Add(a, v(u(c))+24)) = l0 + x
	base.MemoryFill(m, c+32, i(0), i(56))
	base.MemoryFill(m, c+112, i(0), i(52))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = d
	*B(p.Add(a, v(u(c))+172)) = b(d)
	*J(p.Add(a, v(u(c))+164)) = 4294967295
	h = 0
	*J(p.Add(a, v(u(c))+176)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 1))) = b(d)
	*J(p.Add(a, v(u(c))+196)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 1))) = b(d)
	*J(p.Add(a, v(u(c))+216)) = h
	*I(p.Add(a, u(c))) = 10269808
g:
	*I(p.Add(a, v(u(e))+132)) = c
	y = base.B2i32(c == 0)
c:
	return y
a:
	return 0
e:
	O = Fn52150(m, g, 736)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto f
	}
	m.ExcPending = 0
	m.G0 = A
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
func Fn21927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, h, L, N, O, P, f, k, s, Q, l, t, R, w, x, S i
	var b, T, y, V, W, z, X, n, Y, Z, aa, ab, A, ac, o, q i
	var C, D, c, ad, ae, r, af, ag, ah, ai, d i
	var E, e, aj, ak, al, F, am, g, G, an, ao, H j
	K = m.G0
	h = K - 16
	m.G0 = h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = Fn16390(m, L, 20000, h+15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = 1
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if P == 0 {
		goto e
	}
	f = 0
	k = f
	s = f
f:
	Q = *I(p.Add(a, v(u(l0))+40))
	l = Q + k
	t = l + 8
	R = *I(p.Add(a, v(u(l0))+32))
	if R != 0 {
		goto g
	}
	w = t
h:
	x = Fn21918(m, l1, w, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x == 0 {
		o = f
		q = 1
		goto c
	}
	b = Fn21928(m, l1, l, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	y = 1
	o = y
	q = y
c:
	d = q & o
b:
	m.G0 = h + 16
	return d
a:
	return 0
e:
	C = 0
	D = l0 + 28
	c = Fn21918(m, l1, D, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		d = C
		goto b
	}
	am = j(*U(p.Add(a, v(u(l0))+20)))
	g = j(1) << (uint(am) % 64)
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if g&G != 0 {
		goto j
	}
	ae = i(*B(p.Add(a, v(u(l0))+24)))
	if ae != 1 {
		goto k
	}
	an = *J(p.Add(a, v(u(c))+16))
	H = an | g
l:
	*J(p.Add(a, v(u(c))+16)) = H
	*J(p.Add(a, v(u(c))+24)) = g | G
	d = C
	goto b
m:
	o = f
	q = 0
	goto c
g:
	w = l0 + 28
	goto h
i:
	V = i(*B(p.Add(a, v(u(l0))+24)))
	W = *I(p.Add(a, v(u(l0))+20))
	z = 1
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = j(1) << (uint(base.I64_extend_i32_u(W)) % 64)
	if E&e != 0 {
		n = z
		goto d
	}
	X = *I(p.Add(a, v(u(b))+8))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 8)))
	if aj&e != 0 {
		n = z
		goto d
	}
	if V == 0 {
		goto n
	}
	ak = *J(p.Add(a, v(u(b))+16))
	F = ak | e
o:
	*J(p.Add(a, v(u(b))+16)) = F
	*J(p.Add(a, v(u(b))+24)) = E | e
	n = 0
d:
	if n == 0 {
		goto p
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	m.T0[aa].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, Y, 3126, t, l, 0, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	A = s + 1
	ac = *I(p.Add(a, v(u(l0))+44))
	if u(A) < u(ac) {
		k = k + 16
		s = A
		goto f
	}
	goto m
n:
	al = *J(p.Add(a, v(u(b))+16))
	F = al & (e ^ -1)
	goto o
j:
	r = 0
	af = *I(p.Add(a, v(u(l1))+4))
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	m.T0[ah].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, af, 3126, D, r, r, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = r
	goto b
k:
	ao = *J(p.Add(a, v(u(c))+16))
	H = ao & (g ^ -1)
	goto l
}
func Fn22711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, b, c, w, x, y, z, A, C, D, d, e, f, E, g, k i
	var l, n, o, q, F, r, G, J i
	var K, L, s j
	t = m.G0
	b = t - 832
	m.G0 = b
	base.MemoryFill(m, b+438, i(0), i(393))
	c = Fn11138(m, b+12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn50429(m, c, b+438)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto d
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
d:
	base.MemoryFill(m, b+20, i(0), i(405))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 444, 1))))
	if u(d+-5) < 4 {
		goto e
	}
	if d != 15 {
		goto f
	}
e:
	e = i(*H(p.Add(a, v(u(b))+438)))
	f = i(*H(p.Add(a, v(u(b))+442)))
	k = e
	l = f
	n = e + f + 1
g:
	o = n & 65535
	if o == 0 {
		goto h
	}
	base.MemoryCopy(m, b+38, b+444, o)
h:
	*H(p.Add(a, v(u(b))+32)) = h(k)
	*H(p.Add(a, v(u(b))+36)) = h(l)
	*I(p.Add(a, v(u(b))+432)) = 264
	*I(p.Add(a, v(u(b))+428)) = 507717
	q = 0
	*I(p.Add(a, v(u(b))+28)) = q
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = q
	F = i(*H(p.Add(a, v(u(b))+440)))
	*H(p.Add(a, v(u(b))+34)) = h(F)
	if l5 != 0 {
		s = 0
		goto i
	}
	L = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	s = L
i:
	r = Fn15017(m, l1+776, b+12, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if r != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = J
b:
	m.G0 = b + 832
	return r
c:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(c)))
	Fn9058(m, A)
	a = m.M
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return 0
f:
	E = i(*H(p.Add(a, v(u(b))+442)))
	g = i(*H(p.Add(a, v(u(b))+438)))
	k = g
	l = E
	n = g
	goto g
}
func Fn22838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, g, h, c, J, j, y, e, z, K, A, d, B, L, k, C i
	var N, l, b, f, O, n, D, o, q, P, E, Q, R, T, U, r i
	var F, s, t, V, w, x, G, W, X, Y i
	_ = Q
	H = m.G0
	g = H - 16
	m.G0 = g
	h = l0 + 20
	c = Fn9646(m, g+4, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	j = l0 + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if y == 0 {
		goto c
	}
	e = y
	z = j
e:
	K = Fn15126(m, e+16, c)
	a = m.M
	A = base.I32_extend8_s(K)
	if A < 0 {
		goto f
	}
	d = e
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(u(A)>>29)&4)), 0, 4)))
	if B != 0 {
		e = B
		z = d
		goto e
	}
	if d == j {
		goto c
	}
	L = Fn15126(m, c, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		k = d
		goto h
	}
c:
	k = j
h:
	C = l0 + 24
	if k == C {
		goto a
	}
	N = *I(p.Add(a, u(h)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	b = N
b:
	if b == C {
		goto i
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if u(O) <= u(l) {
		goto j
	}
	if f == 0 {
		goto k
	}
	n = f
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if D != 0 {
		n = D
		goto l
	}
	E = n
m:
	Q = Fn22846(m, h, b)
	a = m.M
	R = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < R {
		goto n
	}
	T = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, T, U&2147483647)
	a = m.M
n:
	Fn9018(m, b, 32)
	a = m.M
	b = E
	goto b
d:
	return
f:
	d = z
	goto g
a:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto o
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
o:
	m.G0 = g + 16
	return
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	if w == x {
		goto a
	}
	if u((w-x)>>3) <= u(l) {
		goto a
	}
	G = x + l<<3
	if G == w {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = G
	goto a
j:
	if f == 0 {
		goto p
	}
	r = f
q:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if F != 0 {
		r = F
		goto q
	}
	b = r
	goto b
k:
	o = b
r:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != P {
		o = q
		goto r
	}
	E = q
	goto m
p:
	s = b
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if base.B2i32(s == V) == 0 {
		s = t
		goto s
	}
	b = t
	goto b
}
func Fn24219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, l, c, E, n, d, o, q, r, s, F, h, t, w, x i
	var y, z, e, G, H, f, A, k, B, g, C, K, L, N, O, P i
	var Q, R i
	var S j
	_, _ = N, Q
	D = m.G0
	b = D - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	E = base.I32_div_s(l-c, i(12))
	if u(E) < u(l1) {
		goto b
	}
	if l1 == 0 {
		q = c
		goto c
	}
	n = c + l1*12
	d = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10283884
	*J(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 8))) = 0
	o = d + 12
	if o != n {
		d = o
		goto d
	}
	q = n
c:
	*I(p.Add(a, v(u(l0))+4)) = q
e:
	m.G0 = b + 32
	return
b:
	r = *I(p.Add(a, u(l0)))
	s = c - r
	F = base.I32_div_s(s, i(12))
	h = F + l1
	if 357913942 <= u(h) {
		goto f
	}
	t = 12
	w = l0 + t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = w
	x = base.I32_div_s(l-r, t)
	y = x << 1
	if u(h) < u(y) {
		goto g
	}
	z = h
h:
	if u(x) < 178956970 {
		goto i
	}
	e = 357913941
j:
	if e != 0 {
		goto k
	}
	f = 0
l:
	*I(p.Add(a, v(u(b))+12)) = f
	A = 12
	*I(p.Add(a, v(u(b))+24)) = f + e*A
	k = f + s
	*I(p.Add(a, v(u(b))+16)) = k
	B = k + l1*A
	g = k
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10283884
	*J(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 8))) = 0
	C = g + 12
	if C != B {
		g = C
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = B
	Fn24221(m, l0, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto n
	}
	Q = Fn24222(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
f:
	Fn24223(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = Fn24220(m, w, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
	goto l
g:
	z = y
	goto h
i:
	e = z
	goto j
a:
	return
n:
	L = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn24222(m, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn24905(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var w, b, x, n, d, y, o, z, A, q, e, B, r, C, D, c i
	var E, F, G, K, L, N, O, P, Q, s, f, R, t, S, T, U i
	var V, W, X, Y, Z i
	var g, l, aa, ab j
	_, _, _, _, _, _, _ = z, C, N, P, S, W, Y
	w = m.G0
	b = w - 48
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	x = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(x)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		o = n
		goto d
	}
	d = Fn9012(m, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	o = d
d:
	z = Fn17982(m, b+24, l1, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+20))
	if q != 0 {
		r = q
		goto e
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	r = e
e:
	C = Fn17982(m, b+24, l2, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn17561(m, l0+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = l
	F = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(F)
	G = base.AtomicLoad32_8u(m, i(0), i(17903496))
	if G&1 != 0 {
		goto b
	}
	K = Fn8947(m, 17903496)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903488, 8))) = 10
	*I(p.Add(a, k[5])) = 10738699
	Fn8949(m, 17903496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17903480, 4)))
	*I(p.Add(a, v(u(b))+8)) = Q
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 17903488, 8)))
	*J(p.Add(a, v(u(b))+16)) = aa
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	f = Fn9012(m, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	t = f
f:
	S = Fn17708(m, c, b+8, b+24, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn24900(m, l0, 11, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Y = Fn17561(m, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	m.G0 = b + 48
	return
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn17561(m, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
c:
	return
}
func Fn24934(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var w, b, x, n, d, y, o, z, A, q, e, B, r, C, D, c i
	var E, F, G, K, L, N, O, P, Q, s, f, R, t, S, T, U i
	var V, W, X, Y, Z i
	var g, l, aa, ab j
	_, _, _, _, _, _, _ = z, C, N, P, S, W, Y
	w = m.G0
	b = w - 48
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	x = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(x)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		o = n
		goto d
	}
	d = Fn9012(m, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	o = d
d:
	z = Fn17982(m, b+24, l1, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+20))
	if q != 0 {
		r = q
		goto e
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	r = e
e:
	C = Fn17982(m, b+24, l2, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn17561(m, l0+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = l
	F = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(F)
	G = base.AtomicLoad32_8u(m, i(0), i(17903568))
	if G&1 != 0 {
		goto b
	}
	K = Fn8947(m, 17903568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903560, 8))) = 7
	*I(p.Add(a, k[6])) = 10738725
	Fn8949(m, 17903568)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17903552, 4)))
	*I(p.Add(a, v(u(b))+8)) = Q
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 17903560, 8)))
	*J(p.Add(a, v(u(b))+16)) = aa
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	f = Fn9012(m, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	t = f
f:
	S = Fn17708(m, c, b+8, b+24, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn24900(m, l0, 22, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Y = Fn17561(m, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	m.G0 = b + 48
	return
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn17561(m, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
c:
	return
}
func Fn25190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, c, l, t, w, n, x, y, z, A, f, C, D, E, g i
	var F, d, G, H, K, L, N, O, P, Q, e, R, S, T, h i
	var U, o, q, r j
	_ = x
	k = 0
	s = m.G0
	c = s - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+44)) = c + 55
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = k
	*I(p.Add(a, v(u(c))+56)) = 14770
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 300, 4)))
	U = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = U
	n = 1
	x = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, l, c+32, n, c+44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(c))+60)) = z
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+56)) = A
	f = *I(p.Add(a, u(l1)))
	C = i(*B(p.Add(a, v(u(c))+55)))
	if C != 1 {
		d = f
		goto c
	}
	o = 4294967812
	*J(p.Add(a, v(u(c))+44)) = o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 304, 4)))
	*J(p.Add(a, v(u(c))+24)) = o
	g = m.T0[E].(func(*base.Module, i, i, i) i)(m, f, c+24, c+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		h = n
		goto b
	}
	d = g
c:
	if l2 == 0 {
		goto d
	}
	q = 4294967808
	*J(p.Add(a, v(u(c))+44)) = q
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 304, 4)))
	*J(p.Add(a, v(u(c))+8)) = q
	K = m.T0[H].(func(*base.Module, i, i, i) i)(m, d, c+8, c+56)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
e:
	if e != 0 {
		goto f
	}
	h = 1
b:
	m.G0 = c + 64
	return h
a:
	return 0
d:
	r = 4294967804
	*J(p.Add(a, v(u(c))+44)) = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 304, 4)))
	*J(p.Add(a, v(u(c))+16)) = r
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, d, c+16, c+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
	goto e
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 224, 4)))
	m.T0[S].(func(*base.Module, i))(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	h = 0
	goto b
}
func Fn25205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e i
	var d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = l1
	*I(p.Add(a, v(u(l0))+232)) = 2
	c = 0
	*I(p.Add(a, v(u(l0))+220)) = c
	*B(p.Add(a, v(u(l0))+216)) = b(c)
	*I(p.Add(a, v(u(l0))+212)) = c
	*I(p.Add(a, v(u(l0))+208)) = 15060140
	d = 0
	*J(p.Add(a, v(u(l0))+200)) = d
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	e = 16044116
	*I(p.Add(a, v(u(l0))+188)) = e
	*J(p.Add(a, v(u(l0))+180)) = d
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = e
	*J(p.Add(a, v(u(l0))+160)) = d
	*B(p.Add(a, v(u(l0))+156)) = b(c)
	*I(p.Add(a, v(u(l0))+152)) = c
	*I(p.Add(a, v(u(l0))+148)) = e
	*J(p.Add(a, v(u(l0))+140)) = d
	*B(p.Add(a, v(u(l0))+136)) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = c
	*I(p.Add(a, v(u(l0))+128)) = e
	*J(p.Add(a, v(u(l0))+120)) = d
	*B(p.Add(a, v(u(l0))+116)) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+108)) = e
	*J(p.Add(a, v(u(l0))+100)) = d
	*B(p.Add(a, v(u(l0))+96)) = b(c)
	*I(p.Add(a, v(u(l0))+92)) = c
	*I(p.Add(a, v(u(l0))+88)) = e
	*J(p.Add(a, v(u(l0))+80)) = d
	*B(p.Add(a, v(u(l0))+76)) = b(c)
	*I(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+68)) = e
	*J(p.Add(a, v(u(l0))+60)) = d
	*B(p.Add(a, v(u(l0))+56)) = b(c)
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+48)) = e
	*J(p.Add(a, v(u(l0))+40)) = d
	*B(p.Add(a, v(u(l0))+36)) = b(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*B(p.Add(a, v(u(l0))+16)) = b(c)
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, u(l0))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+224)) = c
	return l0
}
func Fn25410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var x, X, Y, Z, y, q, aa, ab, ac, ad, ae, af, z, ag, j, A i
	var C, ah, ai, aj, ak, D, al, am, an, ao, ap, aq, ar, E, r, s i
	var as, F, at, au, av, aw, G, ax, ay, az, k, aA, H, J, c, aB i
	var d, e, aC, aD, l, t, K, aE, aF, L, N, aG, O, aH, aI, P i
	var aJ, aK, n, aL, Q, R, f, aM, g, h, aN, aO, o, w, S, aP i
	var aQ, T, U, aR, V, aS, aT, W, aU, aV, aW i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 1800, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	y = 2
	q = *I(p.Add(a, v(u(l0))+64))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y+Z<<(uint(y)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+q&255<<(uint(y)%32))), 0, 4)))
	ac = Fn22122(m, x, l1, l3, ab, l6, l2, l4, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 72, 4)))
	if af == 3 {
		goto c
	}
f:
	z = q + 1
	ag = *I(p.Add(a, v(u(l0))+68))
	if z == ag {
		goto g
	}
	j = z
	A = 1
h:
	C = A + 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if ah != 2 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l5))+1800))
	aj = *I(p.Add(a, v(u(l0))+60))
	ak = *I(p.Add(a, v(u(l0))+80))
	D = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<(uint(D)%32)+i(u(j)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+j&255<<(uint(D)%32))), 0, 4)))
	an = Fn22122(m, ai, l1, l3, am, l6, l2, l4, l8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto i
	}
	*I(p.Add(a, u(l7))) = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 72, 4)))
	if aq == 3 {
		goto c
	}
i:
	ar = base.I32_rem_u_s(C, X)
	if ar != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if u(r) <= u(E) {
		goto j
	}
	s = E
k:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if as != -1 {
		goto a
	}
	F = s + 4
	if u(F) < u(r) {
		s = F
		goto k
	}
j:
	at = *I(p.Add(a, v(u(l4))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if at|au != -1 {
		goto a
	}
	*I(p.Add(a, u(l7))) = 0
	av = *I(p.Add(a, v(u(l5))+1800))
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 309, 1))) = b(aw)
a:
	G = j + 1
	ax = *I(p.Add(a, v(u(l0))+68))
	if G != ax {
		j = G
		A = C
		goto h
	}
g:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if ay == 0 {
		goto l
	}
	az = *I(p.Add(a, v(u(l5))+1800))
	k = az + 132
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	H = 31
	J = 5
	c = i(u(aA+H) >> (uint(J) % 32))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	d = i(u(aB+H) >> (uint(J) % 32))
	if u(c) < u(d) {
		goto m
	}
	e = d
n:
	if e == 0 {
		goto o
	}
	aC = *I(p.Add(a, u(k)))
	aD = *I(p.Add(a, u(l4)))
	l = aC
	t = aD
	K = e
p:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(l))) = aE & aF
	L = 4
	N = K + -1
	if N != 0 {
		l = l + L
		t = t + L
		K = N
		goto p
	}
o:
	if u(d) < u(c) {
		goto q
	}
	aG = *I(p.Add(a, u(k)))
	O = aG + c<<2 + -4
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, u(O))) = aH & (aI ^ -1)
q:
	if u(d) <= u(c) {
		goto d
	}
	P = (d - e) << 2
	if P == 0 {
		goto d
	}
	aJ = *I(p.Add(a, u(k)))
	base.MemoryFill(m, aJ+e<<2, i(0), P)
d:
	aK = *I(p.Add(a, v(u(l5))+1800))
	n = aK + 148
	aL = *I(p.Add(a, v(u(l4))+4))
	Q = 31
	R = 5
	f = i(u(aL+Q) >> (uint(R) % 32))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	g = i(u(aM+Q) >> (uint(R) % 32))
	if u(f) < u(g) {
		goto r
	}
	h = g
s:
	if h == 0 {
		goto t
	}
	aN = *I(p.Add(a, u(n)))
	aO = *I(p.Add(a, u(l4)))
	o = aN
	w = aO
	S = h
u:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(o))) = aP & aQ
	T = 4
	U = S + -1
	if U != 0 {
		o = o + T
		w = w + T
		S = U
		goto u
	}
t:
	if u(g) < u(f) {
		goto v
	}
	aR = *I(p.Add(a, u(n)))
	V = aR + f<<2 + -4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, u(V))) = aS & (aT ^ -1)
v:
	if u(g) <= u(f) {
		goto e
	}
	W = (g - h) << 2
	if W == 0 {
		goto e
	}
	aU = *I(p.Add(a, u(n)))
	base.MemoryFill(m, aU+h<<2, i(0), W)
e:
	aV = *I(p.Add(a, v(u(l5))+1800))
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 309, 1))) = b(aW)
l:
	return 0
c:
	return 1
b:
	return 0
m:
	e = c
	goto n
r:
	h = f
	goto s
}
func Fn25583(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, e, g, S, y, b, h, j, z, T, A, C, c, D, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, k, ag, ah, E, F, ai i
	var aj, G, l, H, J, n, K, o, L, ak, al, N, q, r, s, t i
	var am, O, P, w, d, Q, R, f i
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = x
	e = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+44)) = e
	*I(p.Add(a, v(u(l0))+40)) = e
	g = *I(p.Add(a, v(u(l0))+24))
	if u(g) <= u(e) {
		f = x
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, v(u(l0))+16))
	b = e
	h = S
	j = 0
i:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 1))))
	switch T {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		f = 0
		goto c
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 13:
		C = h
		goto d
	}
	R = 1
	*I(p.Add(a, v(u(l0))+48)) = R
	*I(p.Add(a, v(u(l0))+28)) = b + R
e:
	f = z
c:
	return f
n:
	l = *I(p.Add(a, v(u(l0))+48))
	H = 1
	*I(p.Add(a, v(u(l0))+48)) = l + H
	J = *I(p.Add(a, v(u(l0))+28))
	n = J + H
	*I(p.Add(a, v(u(l0))+28)) = n
	K = 1038
	o = *I(p.Add(a, v(u(l0))+24))
	if u(o) <= u(n) {
		d = K
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+16))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+ak)), 0, 1))))
	if al != 4 {
		d = K
		goto b
	}
	N = 2
	q = J + N
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+48)) = l + N
	r = 1049
	if u(o) <= u(q) {
		d = r
		goto b
	}
	s = l + 3
	t = q
t:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+am)), 0, 1))))
	if O == 4 {
		goto u
	}
	if 2 <= u(O+-8) {
		d = r
		goto b
	}
	Q = 1038
v:
	return Q
k:
	F = *I(p.Add(a, v(u(l0))+32))
	if F == 40 {
		goto w
	}
	if F != 1033 {
		goto f
	}
	if j != 0 {
		goto f
	}
w:
	ai = Fn25590(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return ai
j:
	k = b + 1
	if u(g) <= u(k) {
		goto g
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+ag)), 0, 1))))
	if ah != 12 {
		goto g
	}
	E = b + 2
	*I(p.Add(a, v(u(l0))+24)) = E
	*I(p.Add(a, v(u(l0))+28)) = E
	return 1037
o:
	ae = Fn25589(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
l:
	ac = Fn25588(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
s:
	aa = Fn25587(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return aa
q:
	Y = Fn25586(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
p:
	W = Fn25585(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return W
m:
	U = Fn25584(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return U
d:
	c = b + 1
	*I(p.Add(a, v(u(l0))+28)) = c
	D = 0
	*I(p.Add(a, v(u(l0))+48)) = D
	*I(p.Add(a, v(u(l0))+44)) = c
	*I(p.Add(a, v(u(l0))+40)) = c
	if u(c) < u(g) {
		b = c
		h = C
		j = j + -1
		goto i
	}
	f = D
	goto c
r:
	A = h + 1
	*I(p.Add(a, v(u(l0))+12)) = A
	C = A
	goto d
a:
	return 0
g:
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+48)) = 1
	goto e
f:
	G = 1
	*I(p.Add(a, v(u(l0))+48)) = G
	*I(p.Add(a, v(u(l0))+28)) = b + G
	goto e
b:
	Q = d
	goto v
h:
	d = r
	goto b
u:
	*I(p.Add(a, v(u(l0))+48)) = s
	P = 1
	w = t + P
	*I(p.Add(a, v(u(l0))+28)) = w
	if w != o {
		s = s + P
		t = w
		goto t
	}
	goto h
	goto h
}
func Fn25946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, L, h, y, j, k, z, N, l, A, e, B, C, D, n, f i
	var o, E, F, b, O, c, q, G, r, P, H, J, s, g, t, Q i
	var w, R, K, d i
	if l1 == l2 {
		d = l3
		goto a
	}
	if l2 != l3 {
		goto c
	}
	d = l1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = d
	return
c:
	x = l1 + 4
	if x != l2 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l3 - l2
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, l1, x, h)
e:
	y = l1 + h
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = L
	d = y
	goto a
d:
	if l2+4 != l3 {
		goto f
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
f:
	l = l2 - l1
	A = 2
	e = l >> (uint(A) % 32)
	B = l3 - l2
	C = B >> (uint(A) % 32)
	if e == C {
		goto g
	}
	n = e
	o = C
	D = n
	f = o
h:
	E = base.I32_rem_s(D, f)
	if E != 0 {
		n = f
		o = E
		D = n
		f = o
		goto h
	}
	F = l1 + f<<2
i:
	b = F + -4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = b + l
	r = b
	c = q
	G = r
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = P
	H = 2
	J = (l3 - c) >> (uint(H) % 32)
	if e < J {
		goto k
	}
	s = l1 + (e-J)<<(uint(H)%32)
l:
	if s != b {
		q = s
		r = c
		c = q
		G = r
		goto j
	}
	*I(p.Add(a, u(c))) = O
	if b != l1 {
		F = b
		goto i
	}
	d = l1 + B
	goto a
g:
	g = 0
m:
	t = l1 + g
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = l2 + g
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(t))) = R
	*I(p.Add(a, u(w))) = Q
	if t+4 == l2 {
		goto n
	}
	K = 4
	if w+K != l3 {
		g = g + K
		goto m
	}
n:
	d = l2
	goto a
k:
	s = c + l
	goto l
}
func Fn26008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, s, k, l, t, F, G, d, w, H, x, y, n, z, e i
	var f, K, L, A, N, O, C, g, h, o, q, D, P, Q, R, S i
	var T, U, r, V, W i
	var X j
	E = m.G0
	c = E - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if s == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	t = k + l<<3
	F = *I(p.Add(a, v(u(l0))+72))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	d = 0
e:
	w = F + d*48
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 1))))
	if H != G&255 {
		goto a
	}
	x = w + 20
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != l {
		goto a
	}
	n = *I(p.Add(a, u(x)))
	z = n + y<<3
	if l != 0 {
		goto f
	}
	o = k
	q = n
c:
	if q != z {
		goto a
	}
	if o == t {
		r = d
		goto g
	}
a:
	D = d + 1
	if D != s {
		d = D
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn25988(m, c+16, l4, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	*B(p.Add(a, v(u(c))+60)) = b(R)
	X = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+52)) = X
	*I(p.Add(a, v(u(c))+48)) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+32)) = 1
	S = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+36)) = S
	*I(p.Add(a, v(u(c))+64)) = -1
	Fn26006(m, l0+68, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+76))
	r = U + -1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	if r == l2 {
		goto h
	}
	V = *I(p.Add(a, v(u(l0))+72))
	Fn26007(m, V+l2*48+4, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
h:
	m.G0 = c + 80
	return
f:
	e = k
	f = n
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if K != L {
		goto a
	}
	A = 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+A)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 4)))
	if N != O {
		goto a
	}
	C = 8
	g = e + C
	h = f + C
	if h == z {
		o = g
		q = h
		goto c
	}
	if g != t {
		e = g
		f = h
		goto i
	}
	o = g
	q = h
	goto c
b:
	return
}
func Fn26341(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, c, G, w, x, f, H, K, b, L, N, g, y, O, h i
	var z, P, l, A, d, C, n, D, o, Q, q, r, R, s, t, S i
	var T, U, V, W, X, Y, e i
	var Z j
	_, _, _ = S, V, X
	E = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818920, 1))))
	if G != 1 {
		e = E
		goto b
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17901484, 4)))
	if x == w {
		e = w
		goto b
	}
	f = 0
	H = Fn22262(m, x, 1, f, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		e = f
		goto b
	}
	b = Fn9626(m, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	y = Fn64572(m, N, 65536, g, g)
	a = m.M
	if y == g {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 1
d:
	O = *I(p.Add(a, u(b)))
	h = 0
	z = Fn64572(m, O, 2, h, h)
	a = m.M
	if z == h {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 10749
e:
	P = *I(p.Add(a, u(b)))
	l = 0
	A = Fn64572(m, P, 128, l, l)
	a = m.M
	if A == l {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 1541
f:
	d = 30
g:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 1))))
	if C == 47 {
		goto c
	}
	if C == 92 {
		goto c
	}
	n = -1
	D = d + n
	if D != n {
		d = D
		goto g
	}
	o = n
h:
	Q = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, Q, 64, q, q)
	a = m.M
	if r == q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 29 - o
	*I(p.Add(a, u(r))) = o + 511114
i:
	R = *I(p.Add(a, u(b)))
	s = 0
	t = Fn64572(m, R, 256, s, s)
	a = m.M
	if t == s {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 31
	*I(p.Add(a, u(t))) = 122526
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	S = Fn9627(m, b, 10749, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	X = Fn9629(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 32
	return e
a:
	return 0
c:
	o = d
	goto h
k:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn26551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, d, h, y, z, A, C, j, D, E, F, G, H, k, J, o i
	var l, K, f, L, N, O, P, Q, R, S, e, q, T, r, n, s i
	var U, V, W, X, Y, t, g, Z, aa, w, ab, ac, c i
	x = m.G0
	d = x - 16
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != l2 {
		goto e
	}
	*I(p.Add(a, u(l1))) = l3
	if l4 == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, l3, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		c = 1
		goto a
	}
f:
	j = 0
	if l5 == j {
		c = j
		goto a
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(D)
	c = j
a:
	m.G0 = d + 16
	return c
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	if G != 12 {
		goto g
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(J)
	o = k + 164
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if K == 0 {
		goto c
	}
	f = Fn26551(m, l0, l+4, l2, l3, l4, d+15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if f != 0 {
		c = f
		goto a
	}
	N = i(*B(p.Add(a, v(u(d))+15)))
	if N != 1 {
		o = l
		goto h
	}
	if l5 == 0 {
		c = f
		goto a
	}
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(O)
	c = f
	goto a
b:
	return 0
c:
	c = base.B2i32(l5 == 0)
	goto a
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 2 {
		goto c
	}
	e = *I(p.Add(a, u(l1)))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(q)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	if T == q {
		goto c
	}
	r = 0
	n = r
	s = r
i:
	U = *I(p.Add(a, u(e)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 668, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(e))+116))
	if W != 0 {
		goto j
	}
	t = 0
k:
	g = Fn26551(m, l0, t+n, l2, l3, l4, d+14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	aa = i(*B(p.Add(a, v(u(d))+14)))
	if aa == 1 {
		goto d
	}
	w = s + 1
	ab = *I(p.Add(a, v(u(e))+128))
	if u(ab) <= u(w) {
		goto c
	}
	n = n + 4
	s = w
	goto i
d:
	if l5 == 0 {
		c = g
		goto a
	}
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(ac)
	c = g
	goto a
j:
	t = Y
	goto k
	goto d
}
func Fn26890(m *base.Module, l0 int32) {
	a := m.M
	var aE, Y, aF, Z, D, aa, ab, ac, E, ad, r, ae, aG, aH, af, ag i
	var aI, h, b, s, aJ, F, d, ah, l, t, ai, aK, G, aj, e, H i
	var K, aL, ak, al, L, w, am, aM, aN, an, aO, ao, aP, aQ, ap, aR i
	var aS, N, O, P, aq, Q, ar, n, as, aT, at, x, y, au, av, R i
	var aw, ax, aU, o, c, z, aV, S, f, ay, q, A, az, aW, T, aA i
	var g, V, W, aX, aB, aC, X, C, aD, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6 j
	_, _, _, _, _, _, _, _ = aF, aI, aN, aQ, aR, aU, aZ, a0
	aE = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906812, 1))))
	if aE != 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if Y == 0 {
		goto b
	}
	aF = 0
	Z = *I(p.Add(a, k[8]))
	D = *I(p.Add(a, k[9]))
	aa = (Z - D) >> 4
	ab = 1
	if u(ab) < u(aa) {
		goto k
	}
	ac = ab
l:
	E = l0
	ad = Y
m:
	if Z == D {
		goto a
	}
	r = D
	ae = ac
n:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aH = Fn9471(m, ad, aG)
	a = m.M
	if aH == 0 {
		goto o
	}
	af = ae + -1
	if af == 0 {
		goto a
	}
	r = r + 16
	ae = af
	goto n
j:
	an = 17820884
	aO = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if aO&15 != 0 {
		goto p
	}
	ao = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, an, i(4), 4))), base.Ui32(ao), base.Ui32(i(10))))
	if aP == ao {
		goto q
	}
p:
	aQ = Fn9547(m, an, 0)
	a = m.M
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ap == 0 {
		goto r
	}
	aR = 0
	aS = *I(p.Add(a, k[8]))
	N = *I(p.Add(a, k[9]))
	O = (aS - N) >> 4
	P = l0
	aq = ap
	Q = i(u(O) >> 1)
s:
	if u(O) < 2 {
		R = Q
		goto c
	}
	ar = O
	n = Q
	as = 0
t:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(N+n<<4)), 0, 4)))
	at = Fn9471(m, aq, aT)
	a = m.M
	if 0 <= at {
		goto u
	}
	x = n
	y = as
v:
	au = 1
	av = i(u(x+y) >> (uint(au) % 32))
	if u(au) < u(x-y) {
		ar = x
		n = av
		as = y
		goto t
	}
	aw = av
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if ax != 0 {
		P = P + 16
		aq = ax
		Q = aw
		goto s
	}
r:
	aU = 0
	o = *I(p.Add(a, k[9]))
	c = *I(p.Add(a, k[8]))
	if o == c {
		f = o
		goto d
	}
	z = o
x:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4)))
	if aV == 0 {
		f = z
		goto d
	}
	S = z + 16
	if S != c {
		z = S
		goto x
	}
	f = S
d:
	if f == c {
		g = f
		goto e
	}
	ay = f + 16
	if ay == c {
		g = f
		goto e
	}
	q = f
	A = ay
y:
	az = A + 8
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if aW == 0 {
		T = q
		goto z
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = a5
	T = q + 16
z:
	aA = A + 16
	if aA != c {
		q = T
		A = aA
		goto y
	}
	g = T
e:
	if g == c {
		X = o
		C = c
		goto A
	}
	V = g + (c - g)
	W = c - V
	if c == V {
		aB = o
		goto B
	}
	if W == 0 {
		goto C
	}
	base.MemoryCopy(m, g, V, W)
C:
	aX = *I(p.Add(a, k[9]))
	aB = aX
B:
	aC = g + W
	*I(p.Add(a, k[8])) = aC
	X = aB
	C = aC
A:
	if X != C {
		goto f
	}
	aD = 0
	*J(p.Add(a, k[9])) = 0
	aY = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = aD
	if C == aD {
		goto f
	}
	Fn9018(m, X, aY-C)
	a = m.M
f:
	aZ = 0
	a6 = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[11])) = a6 + 1
	a0 = Fn9550(m, 17820884)
	a = m.M
	return
b:
	aI = 0
	h = *I(p.Add(a, k[9]))
	b = *I(p.Add(a, k[8]))
	if h == b {
		d = h
		goto g
	}
	s = h
D:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4)))
	if aJ == 0 {
		d = s
		goto g
	}
	F = s + 16
	if F != b {
		s = F
		goto D
	}
	d = F
g:
	if d == b {
		e = d
		goto h
	}
	ah = d + 16
	if ah == b {
		e = d
		goto h
	}
	l = d
	t = ah
E:
	ai = t + 8
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aK == 0 {
		G = l
		goto F
	}
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = a2
	G = l + 16
F:
	aj = t + 16
	if aj != b {
		l = G
		t = aj
		goto E
	}
	e = G
h:
	if e == b {
		L = h
		w = b
		goto G
	}
	H = e + (b - e)
	K = b - H
	if b == H {
		ak = h
		goto H
	}
	if K == 0 {
		goto I
	}
	base.MemoryCopy(m, e, H, K)
I:
	aL = *I(p.Add(a, k[9]))
	ak = aL
H:
	al = e + K
	*I(p.Add(a, k[8])) = al
	L = ak
	w = al
G:
	if L != w {
		goto i
	}
	am = 0
	*J(p.Add(a, k[9])) = 0
	aM = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = am
	if w == am {
		goto i
	}
	Fn9018(m, L, aM-w)
	a = m.M
i:
	aN = 0
	a3 = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[11])) = a3 + 1
	return
k:
	ac = aa
	goto l
a:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if ag != 0 {
		E = E + 16
		ad = ag
		goto m
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4))) = 0
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+R<<4)), 8, 4))) = 0
	aw = R
	goto w
u:
	if at == 0 {
		R = n
		goto c
	}
	x = ar
	y = n
	goto v
}
func Fn27063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, x, y, z, A, C, D, E, d, F, g i
	var G, H, K, L, h, N, O, P, k, Q, R, e, T, U, V, W i
	var X, l, Y, Z, f, aa, ab, ac, n, o, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq j
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = t
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = z
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	ap = m.T0[D].(func(*base.Module, i) j)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn52007(m, base.I32_wrap_i64(ap), 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	g = *I(p.Add(a, u(l1)))
	if d != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	aq = m.T0[G].(func(*base.Module, i) j)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	h = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	k = h + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	e = m.T0[R].(func(*base.Module, i) i)(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	V = *I(p.Add(a, u(e)))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-48)), 0, 4)))
	l = l1 + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	f = m.T0[Z].(func(*base.Module, i) i)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if U < 0 {
		goto c
	}
	n = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = n
	*J(p.Add(a, u(c))) = aq
	if ac < 0 {
		goto e
	}
	o = f
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	Fn52179(m, 1273, 181607, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return base.B2i32(d == 0)
a:
	return 0
b:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 332, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = af
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 128, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = aj
	al = *I(p.Add(a, u(l1)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 84, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(an)
	goto g
c:
	n = V
	goto d
e:
	o = ab
	goto f
}
func Fn27276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k j
	var n, c, o, q, r, s, d, e, f, t, w, x, y, z, A, C i
	var D, E, l, F, G, H, K, L, N, O, P, Q, R, S, T, U i
	var g i
	h = 0
	n = m.G0
	c = n - 592
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = h
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+4))
	d = o + 384
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 1432, 8)))
	f = Fn27275(m, q, r, s, l1, i(u(base.I32_wrap_i64(k))>>19)&96|l2|base.I32_wrap_i64(j(v(k)>>30))&4, c+528)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn27277(m, e, c+528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(c))+528))
	if x == 0 {
		goto e
	}
d:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	D = Fn25226(m, c+12, 512, z, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+524)) = D
	l = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	G = Fn27278(m, y, l, c+12, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		g = l
		goto c
	}
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = 0
e:
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn25231(m, K, L, c+528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = 1
c:
	m.G0 = c + 592
	return g
a:
	return 0
b:
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6328, 1))) = b(R)
	S = *I(p.Add(a, v(u(e))+1764))
	T = Fn28349(m, S, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
	goto c
f:
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, v(u(l0))+8))
	Fn25231(m, O, P, c+528)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, F, G, H, r, s, K, L, k, l, d, e, f, t, N i
	var g, O, w, P, Q, R, S, T, h, U, n, x, y, W, z, X i
	var Y, Z, o, A, aa, ab, ac, ad, C, ae, af, ag, ah, q i
	var ai, D, aj j
	_ = aj
	E = m.G0
	c = E - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	switch F + -2 {
	case 0, 2:
		q = 1
		goto b
	default:
	}
	G = 2
	*B(p.Add(a, v(u(l0))+76)) = b(G)
	Fn28730(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(l0))+78)))
	if r != 1 {
		k = l1
		l = l2
		goto g
	}
	s = Fn28735(m, l0, l1, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	L = *I(p.Add(a, v(u(c))+12))
	k = s
	l = L
g:
	if l == 0 {
		goto c
	}
	d = l
	e = 0
	f = k
i:
	t = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	g = m.T0[N].(func(*base.Module, i, i, i) i)(m, t, f, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g != -1 {
		goto j
	}
	w = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 180, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+64))
	if u(S) <= u(e) {
		goto d
	}
	n = d
	x = e + 1
	y = f
k:
	if n == 0 {
		goto c
	}
	d = n
	e = x
	f = y
	goto i
b:
	m.G0 = c + 16
	return q
a:
	return 0
e:
	q = 1
	goto b
f:
	if r == 0 {
		goto l
	}
	Fn9058(m, k)
	a = m.M
l:
	ae = 0
	*B(p.Add(a, v(u(l0))+76)) = b(ae)
	Fn28730(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(l0))+84)))
	if ag != 3 {
		q = C
		goto b
	}
	ah = 2
	*B(p.Add(a, v(u(l0))+84)) = b(ah)
	goto e
c:
	C = 0
	goto f
h:
	*I(p.Add(a, v(u(l0))+80)) = 1041
	ab = 2
	*B(p.Add(a, v(u(l0))+84)) = b(ab)
	ac = 0
	*B(p.Add(a, v(u(l0))+76)) = b(ac)
	Fn28730(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
d:
	W = 2
	*B(p.Add(a, v(u(l0))+84)) = b(W)
	z = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto m
	}
	o = 1160
n:
	*I(p.Add(a, v(u(l0))+80)) = o
	A = 0
	Fn52178(m, o, A, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = 1
	goto f
j:
	T = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	if h == 0 {
		goto o
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 2368, 8)))
	D = base.I64_extend_i32_u(g)
	*J(p.Add(a, v(u(h))+2368)) = ai + D
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6208, 4)))
	aj = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, U&63*1680, i(17712736), 8))), base.Ui64(D)))
o:
	n = d - g
	x = e
	y = f + g
	goto k
m:
	o = 1161
	goto n
}
func Fn28813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a8, cS, c, cT, cU, d, cV, cW, am, cX, a9, ba, F, an, s, f i
	var cY, bb, cZ, bc, A, g, bd, Q, G, n, ao, ap, q, be, bf, aq i
	var bg, ar, bh, as, c0, c1, bi, bj, bk, bl, bm, c2, w, bn, x, bo i
	var at, bp, au, c3, bq, br, av, c4, bs, R, bt, c5, aw, ax, c6, C i
	var bu, ay, bv, bw, bx, by, bz, bA, bB, az, L, aa, c7, bC, bD, bE i
	var c8, aA, bF, bG, bH, bI, aB, S, bJ, c9, aC, aD, ab, bK, aE, bL i
	var aF, aG, da, ac, bM, aH, bN, bO, bP, bQ, bR, bS, aI, T, U, N i
	var bT, bU, db, dc, bV, bW, ad, ae, af, dd, de, bX, aJ, df, dg, bY i
	var dh, e, di, dj, aK, dk, bZ, b0, H, aL, t, h, dl, b1, dm, b2 i
	var D, l, b3, V, K, o, aM, aN, r, b4, b5, aO, b6, aP, b7, aQ i
	var dn, do, b8, b9, ca, cb, cc, dp, y, cd, z, ce, aR, cf, aS, dq i
	var cg, ch, aT, dr, ci, W, cj, ds, aU, aV, dt, E, ck, aW, cl, cm i
	var cn, co, cp, cq, cr, aX, O, ag, du, cs, ct, cu, dv, aY, cv, cw i
	var cx, cy, aZ, X, cz, dw, a0, a1, ah, cA, a2, cB, a3, a4, dx, ai i
	var cC, a5, cD, cE, cF, cG, cH, cI, a6, Y, Z, P, cJ, cK, dy, dz i
	var cL, cM, aj, ak, al, dA, dB, cN, cO, dC, dD, dE, dF, cP, dG, dH i
	var dI, cQ, dJ, dK, cR, dL, a7 i
	var dM j
	_, _, _, _, _, _, _, _ = c7, c8, dd, df, du, dv, dA, dC
	a8 = 0
	cS = m.G0
	c = cS - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = a8
	*I(p.Add(a, v(u(c))+128)) = 9
	*B(p.Add(a, v(u(c))+132)) = b(a8)
	*J(p.Add(a, v(u(c))+120)) = 1
	*I(p.Add(a, v(u(c))+136)) = c + 140
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 13, 1))))
	if cT&32 != 0 {
		goto z
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if cU <= l4 {
		bX = l1
		goto A
	}
	d = c + 120
	if l4 < 1 {
		goto B
	}
	cV = base.I32_div_u_s(l4+8, i(9))
	am = cV
C:
	cX = *I(p.Add(a, v(u(l1))+4))
	a9 = 8
	ba = 9
	F = base.I32_div_s(cX+a9, ba)
	an = *I(p.Add(a, u(l1)))
	s = base.I32_div_s(an+a9, ba)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	switch i(2) {
	case 0:
		goto D
	case 1, 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
		A = 0
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bd = f - s
	Q = s + am
	G = base.B2i32(f < Q)
	if f < Q {
		goto H
	}
	n = l4
I:
	if -1 < n+an {
		goto J
	}
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ao
	*B(p.Add(a, v(u(d))+12)) = b(ao)
	*J(p.Add(a, u(d))) = 1
	af = ao
i:
	dd = Fn28811(m, l1, 30, af)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto j
	}
	bX = c + 120
A:
	aJ = 0
	df = Fn28812(m, l0, bX, aJ, aJ, l2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = l3
	a7 = aJ
s:
	m.G0 = c + 176
	return a7
z:
	bY = 0
	*B(p.Add(a, v(u(c))+32)) = b(bY)
	*I(p.Add(a, v(u(c))+28)) = 84
	*I(p.Add(a, v(u(c))+24)) = 15078284
	*I(p.Add(a, v(u(c))+20)) = bY
	*I(p.Add(a, v(u(c))+16)) = c + 33
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l4 < dh {
		goto K
	}
	cN = l1
L:
	cO = 0
	dC = Fn28812(m, l0, cN, cO, cO, c+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto k
	}
	dE = *I(p.Add(a, v(u(c))+16))
	dF = *I(p.Add(a, v(u(c))+20))
	cP = Fn28755(m, l2, dE, dF, 15078284, l3, c+12)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto k
	}
	dK = i(*B(p.Add(a, v(u(c))+32)))
	if dK != 1 {
		a7 = cP
		goto s
	}
	cR = 0
	*I(p.Add(a, v(u(c))+28)) = cR
	*B(p.Add(a, v(u(c))+32)) = b(cR)
	dL = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, dL)
	a = m.M
	a7 = cP
	goto s
B:
	cW = base.I32_div_s(l4+1, i(9))
	am = cW
	goto C
D:
	A = 10
	goto c
G:
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if cZ != 0 {
		goto M
	}
	bc = 10
N:
	A = bc
	goto c
F:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if cY != 0 {
		goto O
	}
	bb = 0
P:
	A = bb
	goto c
E:
	A = 5
	goto c
O:
	bb = 10
	goto P
M:
	bc = 0
	goto N
J:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if f < Q {
		goto Q
	}
	q = am
R:
	if d == l1 {
		bj = ap
		goto S
	}
	if q < F {
		goto T
	}
	be = q
U:
	bf = 2
	aq = be<<(uint(bf)%32) + s<<(uint(bf)%32)
	if aq < 1 {
		goto V
	}
	bg = aq + ap
	ar = aq + g + -4
W:
	bh = -4
	as = bg + bh
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = c0
	if u(ap) < u(as) {
		bg = as
		ar = ar + bh
		goto W
	}
V:
	c1 = i(*B(p.Add(a, v(u(l1))+12)))
	*B(p.Add(a, v(u(d))+12)) = b(c1)
	if f < s {
		goto X
	}
	bi = s
Y:
	*I(p.Add(a, u(d))) = bi * 9
	bj = g
S:
	if q <= F {
		goto Z
	}
	if f < Q {
		goto aa
	}
	bk = Q
ab:
	bl = (bk - (s + F)) << 2
	if bl == 0 {
		ad = G
		ae = n
		goto l
	}
	bm = 2
	base.MemoryFill(m, g+s<<(uint(bm)%32)+F<<(uint(bm)%32), i(0), bl)
	ad = G
	ae = n
l:
	*I(p.Add(a, v(u(d))+4)) = ae
	af = ad
	goto i
H:
	n = bd * 9
	goto I
Q:
	q = bd
	goto R
T:
	be = F
	goto U
X:
	bi = f
	goto Y
Z:
	c2 = *I(p.Add(a, v(u(l1))+4))
	if c2 <= n {
		ad = G
		ae = n
		goto l
	}
	w = q + s
	bn = w<<2 + -4
	x = g + bn
	bo = q * 9
	if n != bo {
		goto ac
	}
	at = bj + bn
	if A == 5 {
		goto ad
	}
	if A != 0 {
		goto d
	}
	bp = F - q
	if bp < 1 {
		goto d
	}
	au = at + bp<<2
ae:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if c3 != 0 {
		goto m
	}
	bq = au + -4
	if u(bq) <= u(at) {
		goto d
	}
	au = bq
	goto ae
aa:
	bk = f
	goto ab
e:
	if F <= q {
		goto n
	}
	if u(an+16) < 17 {
		goto af
	}
	bu = w
ag:
	if n != 0 {
		goto ah
	}
	ay = bu
ai:
	if f <= ay {
		goto n
	}
	bv = 2
	bw = ay << (uint(bv) % 32)
	bx = g + bw
	by = bx + 4
	bz = f<<(uint(bv)%32) + g
	if u(bz) < u(by) {
		goto aj
	}
	bA = bz
ak:
	bB = (g^-1-bw+bA)&-4 + 4
	if bB == 0 {
		goto n
	}
	base.MemoryFill(m, bx, i(0), bB)
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 999999999 < az {
		goto al
	}
	if az != 0 {
		T = C
		U = G
		N = n
		goto a
	}
	aF = C
am:
	if aF == g {
		goto an
	}
	aG = aF + -4
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if da != 0 {
		T = aG
		U = G
		N = n
		goto a
	}
	aF = aG
	goto am
ao:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = c6 + 1
	C = x
	goto e
m:
	if 1 <= w {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 1000000000
	C = x + 4
	goto e
ac:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u((bo+(n^-1))<<2+i(k[12]))), 0, 4)))
	R = base.I32_div_s(c4, bs)
	bt = 10
	c5 = base.I32_div_s(R, bt)
	aw = R - c5*bt
	if A < aw {
		goto ap
	}
	if A != 5 {
		ax = R
		goto t
	}
	if aw != 5 {
		ax = R
		goto t
	}
ap:
	ax = R + 10
t:
	*I(p.Add(a, u(x))) = (ax - aw) * bs
	C = x
	goto e
d:
	if q != 0-s {
		C = x
		goto e
	}
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = av
	*B(p.Add(a, v(u(d))+12)) = b(av)
	*J(p.Add(a, u(d))) = 1
	af = av
	goto i
ad:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if 599999999 < br {
		goto m
	}
	if 99999999 < u(br+-500000000) {
		goto d
	}
	goto m
af:
	bu = 1
	goto ag
ah:
	ay = w
	goto ai
aj:
	bA = by
	goto ak
a:
	bT = *I(p.Add(a, u(d)))
	bU = base.I32_rem_s(bT, i(9))
	if bU == 0 {
		goto u
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(bU<<2+i(k[12]))), 0, 4)))
	if db < dc {
		goto u
	}
	*I(p.Add(a, u(d))) = bT + 1
u:
	bV = 0
	if bV < N {
		goto aq
	}
	bW = bV
ar:
	ad = U
	ae = bW
	goto l
al:
	*I(p.Add(a, u(C))) = az + -1000000000
	L = C + -4
as:
	if u(L) < u(g) {
		goto at
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	c7 = base.B2i32(999999998 < aa)
	if 999999998 < aa {
		goto au
	}
	bC = 1
av:
	*I(p.Add(a, u(L))) = bC + aa
	if 999999998 < aa {
		L = L + -4
		goto as
	}
	T = L + 0
	U = G
	N = n
	goto a
at:
	bD = s << 2
	bE = q + -1
	c8 = base.B2i32(w < f)
	if w < f {
		goto aw
	}
	aA = bE
ax:
	bF = 0
	if bF < aA {
		goto ay
	}
	bG = bF
az:
	bH = bG << 2
	bI = g + bD + bH
	if w < f {
		goto aA
	}
	aB = 1
aB:
	if 1 <= bH+bD {
		goto aC
	}
	ab = bI
	bK = aB
aD:
	if w < f {
		goto aE
	}
	aE = bE * 9
aF:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 1
	bL = *I(p.Add(a, u(d)))
	if bL < f*9 {
		goto aG
	}
	T = ab
	U = 2
	N = aE
	goto a
au:
	bC = -999999999
	goto av
aw:
	aA = q
	goto ax
ay:
	bG = aA
	goto az
aA:
	aB = G
	goto aB
aC:
	S = bI
	bJ = aB
aH:
	if u(g+f<<2) <= u(S) {
		aC = 2
		goto aI
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(S+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = c9
	aC = bJ
aI:
	aD = S + -4
	if u(g) < u(aD) {
		S = aD
		bJ = aC
		goto aH
	}
	ab = aD
	bK = aC
	goto aD
aE:
	aE = n
	goto aF
aG:
	*I(p.Add(a, u(d))) = bL + 1
	T = ab
	U = bK
	N = aE
	goto a
an:
	ac = 0
	*B(p.Add(a, v(u(d))+12)) = b(ac)
	*I(p.Add(a, u(d))) = 1
	if ac < n {
		goto aJ
	}
	bM = ac
aK:
	*I(p.Add(a, v(u(d))+4)) = bM
	if q < 0 {
		aI = ac
		goto v
	}
	aH = 0
	bN = 2
	bO = w << (uint(bN) % 32)
	bP = s << (uint(bN) % 32)
	bQ = bO - bP
	if u(g-bP+bO) < u(bQ) {
		goto aL
	}
	bR = bQ
aM:
	bS = bR + 4
	if bS == 0 {
		aI = aH
		goto v
	}
	base.MemoryFill(m, g, i(0), bS)
	aI = aH
v:
	af = aI
	goto i
aJ:
	bM = n
	goto aK
aL:
	bR = aH
	goto aM
aq:
	bW = N
	goto ar
j:
	return 0
k:
	dH = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if dI != 1 {
		goto aN
	}
	cQ = 0
	*I(p.Add(a, v(u(c))+28)) = cQ
	*B(p.Add(a, v(u(c))+32)) = b(cQ)
	dJ = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, dJ)
	a = m.M
aN:
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto j
K:
	e = c + 120
	if l4 < 1 {
		goto aO
	}
	di = base.I32_div_u_s(l4+8, i(9))
	aK = di
aP:
	dk = *I(p.Add(a, v(u(l1))+4))
	bZ = 8
	b0 = 9
	H = base.I32_div_s(dk+bZ, b0)
	aL = *I(p.Add(a, u(l1)))
	t = base.I32_div_s(aL+bZ, b0)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto aQ
	case 1, 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	default:
		D = 0
	}
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	b3 = h - t
	V = t + aK
	K = base.B2i32(h < V)
	if h < V {
		goto aU
	}
	o = l4
aV:
	if -1 < o+aL {
		goto aW
	}
	aM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aM
	*B(p.Add(a, v(u(e))+12)) = b(aM)
	*J(p.Add(a, u(e))) = 1
	al = aM
o:
	dA = Fn28811(m, l1, 30, al)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto k
	}
	cN = c + 120
	goto L
aO:
	dj = base.I32_div_s(l4+1, i(9))
	aK = dj
	goto aP
aQ:
	D = 10
	goto f
aT:
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if dm != 0 {
		goto aX
	}
	b2 = 10
aY:
	D = b2
	goto f
aS:
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if dl != 0 {
		goto aZ
	}
	b1 = 0
a0:
	D = b1
	goto f
aR:
	D = 5
	goto f
aZ:
	b1 = 10
	goto a0
aX:
	b2 = 0
	goto aY
aW:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if h < V {
		goto a1
	}
	r = aK
a2:
	if e == l1 {
		b9 = aN
		goto a3
	}
	if r < H {
		goto a4
	}
	b4 = r
a5:
	b5 = 2
	aO = b4<<(uint(b5)%32) + t<<(uint(b5)%32)
	if aO < 1 {
		goto a6
	}
	b6 = aO + aN
	aP = aO + l + -4
a7:
	b7 = -4
	aQ = b6 + b7
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = dn
	if u(aN) < u(aQ) {
		b6 = aQ
		aP = aP + b7
		goto a7
	}
a6:
	do = i(*B(p.Add(a, v(u(l1))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(do)
	if h < t {
		goto a8
	}
	b8 = t
a9:
	*I(p.Add(a, u(e))) = b8 * 9
	b9 = l
a3:
	if r <= H {
		goto ba
	}
	if h < V {
		goto bb
	}
	ca = V
bc:
	cb = (ca - (t + H)) << 2
	if cb == 0 {
		aj = K
		ak = o
		goto p
	}
	cc = 2
	base.MemoryFill(m, l+t<<(uint(cc)%32)+H<<(uint(cc)%32), i(0), cb)
	aj = K
	ak = o
p:
	*I(p.Add(a, v(u(e))+4)) = ak
	al = aj
	goto o
aU:
	o = b3 * 9
	goto aV
a1:
	r = b3
	goto a2
a4:
	b4 = H
	goto a5
a8:
	b8 = h
	goto a9
ba:
	dp = *I(p.Add(a, v(u(l1))+4))
	if dp <= o {
		aj = K
		ak = o
		goto p
	}
	y = r + t
	cd = y<<2 + -4
	z = l + cd
	ce = r * 9
	if o != ce {
		goto bd
	}
	aR = b9 + cd
	if D == 5 {
		goto be
	}
	if D != 0 {
		goto g
	}
	cf = H - r
	if cf < 1 {
		goto g
	}
	aS = aR + cf<<2
bf:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if dq != 0 {
		goto q
	}
	cg = aS + -4
	if u(cg) <= u(aR) {
		goto g
	}
	aS = cg
	goto bf
bb:
	ca = h
	goto bc
h:
	if H <= r {
		goto r
	}
	if u(aL+16) < 17 {
		goto bg
	}
	ck = y
bh:
	if o != 0 {
		goto bi
	}
	aW = ck
bj:
	if h <= aW {
		goto r
	}
	cl = 2
	cm = aW << (uint(cl) % 32)
	cn = l + cm
	co = cn + 4
	cp = h<<(uint(cl)%32) + l
	if u(cp) < u(co) {
		goto bk
	}
	cq = cp
bl:
	cr = (l^-1-cm+cq)&-4 + 4
	if cr == 0 {
		goto r
	}
	base.MemoryFill(m, cn, i(0), cr)
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 999999999 < aX {
		goto bm
	}
	if aX != 0 {
		Y = E
		Z = K
		P = o
		goto b
	}
	a3 = E
bn:
	if a3 == l {
		goto bo
	}
	a4 = a3 + -4
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if dx != 0 {
		Y = a4
		Z = K
		P = o
		goto b
	}
	a3 = a4
	goto bn
bp:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = dt + 1
	E = z
	goto h
q:
	if 1 <= y {
		goto bp
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 1000000000
	E = z + 4
	goto h
bd:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u((ce+(o^-1))<<2+i(k[12]))), 0, 4)))
	W = base.I32_div_s(dr, ci)
	cj = 10
	ds = base.I32_div_s(W, cj)
	aU = W - ds*cj
	if D < aU {
		goto bq
	}
	if D != 5 {
		aV = W
		goto w
	}
	if aU != 5 {
		aV = W
		goto w
	}
bq:
	aV = W + 10
w:
	*I(p.Add(a, u(z))) = (aV - aU) * ci
	E = z
	goto h
g:
	if r != 0-t {
		E = z
		goto h
	}
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aT
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	*J(p.Add(a, u(e))) = 1
	al = aT
	goto o
be:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	if 599999999 < ch {
		goto q
	}
	if 99999999 < u(ch+-500000000) {
		goto g
	}
	goto q
bg:
	ck = 1
	goto bh
bi:
	aW = y
	goto bj
bk:
	cq = co
	goto bl
b:
	cJ = *I(p.Add(a, u(e)))
	cK = base.I32_rem_s(cJ, i(9))
	if cK == 0 {
		goto x
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(cK<<2+i(k[12]))), 0, 4)))
	if dy < dz {
		goto x
	}
	*I(p.Add(a, u(e))) = cJ + 1
x:
	cL = 0
	if cL < P {
		goto br
	}
	cM = cL
bs:
	aj = Z
	ak = cM
	goto p
bm:
	*I(p.Add(a, u(E))) = aX + -1000000000
	O = E + -4
bt:
	if u(O) < u(l) {
		goto bu
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	du = base.B2i32(999999998 < ag)
	if 999999998 < ag {
		goto bv
	}
	cs = 1
bw:
	*I(p.Add(a, u(O))) = cs + ag
	if 999999998 < ag {
		O = O + -4
		goto bt
	}
	Y = O + 0
	Z = K
	P = o
	goto b
bu:
	ct = t << 2
	cu = r + -1
	dv = base.B2i32(y < h)
	if y < h {
		goto bx
	}
	aY = cu
by:
	cv = 0
	if cv < aY {
		goto bz
	}
	cw = cv
bA:
	cx = cw << 2
	cy = l + ct + cx
	if y < h {
		goto bB
	}
	aZ = 1
bC:
	if 1 <= cx+ct {
		goto bD
	}
	ah = cy
	cA = aZ
bE:
	if y < h {
		goto bF
	}
	a2 = cu * 9
bG:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 1
	cB = *I(p.Add(a, u(e)))
	if cB < h*9 {
		goto bH
	}
	Y = ah
	Z = 2
	P = a2
	goto b
bv:
	cs = -999999999
	goto bw
bx:
	aY = r
	goto by
bz:
	cw = aY
	goto bA
bB:
	aZ = K
	goto bC
bD:
	X = cy
	cz = aZ
bI:
	if u(l+h<<2) <= u(X) {
		a0 = 2
		goto bJ
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = dw
	a0 = cz
bJ:
	a1 = X + -4
	if u(l) < u(a1) {
		X = a1
		cz = a0
		goto bI
	}
	ah = a1
	cA = a0
	goto bE
bF:
	a2 = o
	goto bG
bH:
	*I(p.Add(a, u(e))) = cB + 1
	Y = ah
	Z = cA
	P = a2
	goto b
bo:
	ai = 0
	*B(p.Add(a, v(u(e))+12)) = b(ai)
	*I(p.Add(a, u(e))) = 1
	if ai < o {
		goto bK
	}
	cC = ai
bL:
	*I(p.Add(a, v(u(e))+4)) = cC
	if r < 0 {
		a6 = ai
		goto y
	}
	a5 = 0
	cD = 2
	cE = y << (uint(cD) % 32)
	cF = t << (uint(cD) % 32)
	cG = cE - cF
	if u(l-cF+cE) < u(cG) {
		goto bM
	}
	cH = cG
bN:
	cI = cH + 4
	if cI == 0 {
		a6 = a5
		goto y
	}
	base.MemoryFill(m, l, i(0), cI)
	a6 = a5
y:
	al = a6
	goto o
bK:
	cC = o
	goto bL
bM:
	cH = a5
	goto bN
br:
	cM = P
	goto bs
}
func Fn28916(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var bl, c, av, bm, aw, ax, bn, ay, bo, bp, L, az, bq, aA, N, aB i
	var aC, aD, br, bs, aE, aF, w, ac, bt, O, bu, bv, bw, aG, aH, aI i
	var x, y, aJ, aK, ad, bx, k, by, P, f, ae, af, bz, l, bA, Q i
	var ag, g, ah, n, aL, bB, ai, o, aM, bC, R, aj, bD, aN, aO, z i
	var aP, A, aQ, S, T, U, C, bE, aR, aS, bF, ak, aT, bG, aU, aV i
	var aW, aX, aY, aZ, a0, D, al, bH, V, bI, bJ, bK, a1, a2, a3, E i
	var F, a4, a5, am, bL, q, bM, W, h, an, ao, bN, r, bO, X, ap i
	var j, aq, s, a6, bP, ar, t, a7, bQ, Y, as, bR, a8, a9, G, ba i
	var H, bb, Z, aa, ab, K, bS, bc, bd, bT, at, be, bU, bf, bg, bh i
	var au, bi, bj, bk, e i
	bl = m.G0
	c = bl - 64
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bm = *I(p.Add(a, u(l0)))
	aw = 8
	ax = 9
	bn = base.I32_div_s(bm+aw, ax)
	ay = 2
	bo = *I(p.Add(a, v(u(l0))+4))
	bp = base.I32_div_s(bo+aw, ax)
	L = av
l:
	if u(L) < u(av+bn<<(uint(ay)%32)+bp<<(uint(ay)%32)) {
		goto m
	}
	if base.F64_lt(l1, d(0)) != 0 {
		e = 1
		goto a
	}
	if base.F64_ne(l1, d(0)) != 0 {
		goto n
	}
	az = 0
o:
	e = az
a:
	m.G0 = c + 64
	return e
p:
	aA = 1
	N = i(*B(p.Add(a, v(u(l0))+12)))
	if (base.F64_lt(l1, d(0))^N^-1)&aA != 0 {
		goto q
	}
	aB = 1
	if N&aB != 0 {
		goto r
	}
	aC = aB
s:
	e = aC
	goto a
m:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if bq == 0 {
		L = L + 4
		goto l
	}
	goto p
n:
	az = -1
	goto o
q:
	if base.F64_eq(l1, d(0)) != 0 {
		e = aA
		goto a
	}
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aD
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(aD)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	br = Fn52026(m, l1, c+8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto t
	}
	switch br {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		e = 1
		goto a
	}
r:
	aC = -1
	goto s
v:
	aZ = i(*B(p.Add(a, v(u(l0))+12)))
	a0 = i(*B(p.Add(a, v(u(c))+20)))
	if aZ != a0 {
		goto x
	}
	D = 8
	al = c + D
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	V = 9
	bI = base.I32_div_s(bH+D, V)
	bJ = *I(p.Add(a, v(u(l0))+4))
	bK = base.I32_div_s(bJ+D, V)
	a1 = *I(p.Add(a, u(al)))
	a2 = base.I32_div_s(a1+D, V)
	a3 = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	F = *I(p.Add(a, v(u(l0))+16))
	a4 = *I(p.Add(a, u(l0)))
	a5 = base.I32_div_s(a4+D, V)
	am = F + a5<<(uint(a3)%32)
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if bL != 0 {
		h = F
		an = a5
		goto y
	}
	if a4 < 1 {
		W = F
		goto d
	}
	q = F + 4
z:
	if u(am) <= u(q) {
		W = q
		goto d
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bM == 0 {
		q = q + 4
		goto z
	}
	W = q
d:
	h = W
	an = (am - W) >> 2
y:
	ao = E + a2<<(uint(a3)%32)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bN != 0 {
		ap = a2
		j = E
		goto A
	}
	if a1 < 1 {
		X = E
		goto e
	}
	r = E + 4
B:
	if u(ao) <= u(r) {
		X = r
		goto e
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bO == 0 {
		r = r + 4
		goto B
	}
	X = r
e:
	ap = (ao - X) >> 2
	j = X
A:
	if ap <= an {
		goto C
	}
	at = 1
f:
	be = at
D:
	bU = i(*B(p.Add(a, v(u(l0))+12)))
	if bU == be {
		goto E
	}
	bf = -1
F:
	bg = bf
G:
	au = bg
H:
	bi = 1
	if N&bi != 0 {
		goto I
	}
	bj = -1
J:
	if au != 0 {
		goto K
	}
	bk = bj
L:
	e = bk
	goto a
w:
	aX = 1
	if N&aX != 0 {
		goto M
	}
	aY = -1
N:
	e = aY
	goto a
u:
	aE = i(*B(p.Add(a, v(u(l0))+12)))
	aF = i(*B(p.Add(a, v(u(c))+20)))
	if aE != aF {
		goto O
	}
	w = 8
	ac = c + w
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	O = 9
	bu = base.I32_div_s(bt+w, O)
	bv = *I(p.Add(a, v(u(l0))+4))
	bw = base.I32_div_s(bv+w, O)
	aG = *I(p.Add(a, u(ac)))
	aH = base.I32_div_s(aG+w, O)
	aI = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	y = *I(p.Add(a, v(u(l0))+16))
	aJ = *I(p.Add(a, u(l0)))
	aK = base.I32_div_s(aJ+w, O)
	ad = y + aK<<(uint(aI)%32)
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if bx != 0 {
		f = y
		ae = aK
		goto P
	}
	if aJ < 1 {
		P = y
		goto g
	}
	k = y + 4
Q:
	if u(ad) <= u(k) {
		P = k
		goto g
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if by == 0 {
		k = k + 4
		goto Q
	}
	P = k
g:
	f = P
	ae = (ad - P) >> 2
P:
	af = x + aH<<(uint(aI)%32)
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bz != 0 {
		ag = aH
		g = x
		goto R
	}
	if aG < 1 {
		Q = x
		goto h
	}
	l = x + 4
S:
	if u(af) <= u(l) {
		Q = l
		goto h
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bA == 0 {
		l = l + 4
		goto S
	}
	Q = l
h:
	ag = (af - Q) >> 2
	g = Q
R:
	if ag <= ae {
		goto T
	}
	ak = 1
i:
	aT = ak
U:
	bG = i(*B(p.Add(a, v(u(l0))+12)))
	if bG == aT {
		goto V
	}
	aU = -1
W:
	aV = aU
X:
	e = aV
	goto a
t:
	return 0
O:
	if u(aF) < u(aE) {
		goto Y
	}
	aW = 1
Z:
	e = aW
	goto a
T:
	if ag != ae {
		goto j
	}
	ah = bw<<2 + -4
aa:
	n = ad + ah
	aL = base.B2i32(u(n) < u(f))
	if u(n) < u(f) {
		goto ab
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bB == 0 {
		ah = ah + -4
		goto aa
	}
ab:
	ai = bu<<2 + -4
ac:
	o = af + ai
	aM = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto ad
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bC == 0 {
		ai = ai + -4
		goto ac
	}
ad:
	if u(f) <= u(n) {
		goto ae
	}
	S = f
	T = g
	U = aL
	C = aM
b:
	if U != 0 {
		goto af
	}
	if C != 0 {
		goto j
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aR = S
	aS = bE
ag:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	ak = base.B2i32(bF < aS)
	goto i
j:
	aT = 0
	goto U
af:
	if C != 0 {
		goto ah
	}
	ak = 1
	goto i
ae:
	if u(o) < u(g) {
		S = f
		T = g
		U = aL
		C = aM
		goto b
	}
	R = f
	aj = g
ai:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if bD != aN {
		aR = R
		aS = aN
		goto ag
	}
	aO = 4
	z = aj + aO
	aP = base.B2i32(u(o) < u(z))
	A = R + aO
	aQ = base.B2i32(u(n) < u(A))
	if u(n) < u(A) {
		S = A
		T = z
		U = aQ
		C = aP
		goto b
	}
	if u(z) <= u(o) {
		R = A
		aj = z
		goto ai
	}
	S = A
	T = z
	U = aQ
	C = aP
	goto b
ah:
	aV = 0
	goto X
V:
	aU = 1
	goto W
Y:
	aW = -1
	goto Z
M:
	aY = aX
	goto N
x:
	if u(a0) < u(aZ) {
		goto aj
	}
	bh = 1
ak:
	au = bh
	goto H
C:
	if ap != an {
		goto k
	}
	aq = bK<<2 + -4
al:
	s = am + aq
	a6 = base.B2i32(u(s) < u(h))
	if u(s) < u(h) {
		goto am
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bP == 0 {
		aq = aq + -4
		goto al
	}
am:
	ar = bI<<2 + -4
an:
	t = ao + ar
	a7 = base.B2i32(u(t) < u(j))
	if u(t) < u(j) {
		goto ao
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bQ == 0 {
		ar = ar + -4
		goto an
	}
ao:
	if u(h) <= u(s) {
		goto ap
	}
	Z = h
	aa = j
	ab = a6
	K = a7
c:
	if ab != 0 {
		goto aq
	}
	if K != 0 {
		goto k
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bc = Z
	bd = bS
ar:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	at = base.B2i32(bT < bd)
	goto f
k:
	be = 0
	goto D
aq:
	if K != 0 {
		goto as
	}
	at = 1
	goto f
ap:
	if u(t) < u(j) {
		Z = h
		aa = j
		ab = a6
		K = a7
		goto c
	}
	Y = h
	as = j
at:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if bR != a8 {
		bc = Y
		bd = a8
		goto ar
	}
	a9 = 4
	G = as + a9
	ba = base.B2i32(u(t) < u(G))
	H = Y + a9
	bb = base.B2i32(u(s) < u(H))
	if u(s) < u(H) {
		Z = H
		aa = G
		ab = bb
		K = ba
		goto c
	}
	if u(G) <= u(t) {
		Y = H
		as = G
		goto at
	}
	Z = H
	aa = G
	ab = bb
	K = ba
	goto c
as:
	bg = 0
	goto G
E:
	bf = 1
	goto F
aj:
	bh = -1
	goto ak
I:
	bj = bi
	goto J
K:
	bk = au
	goto L
}
func Fn29529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, d, o, q, r, H, K, s, t, L, N, O, P, Q i
	var b, w, R, S, T, U, c, x, y, V, W, X, e, z, Y, Z i
	var aa, ab, ac, f, ad, A, B, g, h, C, ae, D, E, af, F, G i
	var ag, ah, ai, aj, ak, al, am, an j
	_, _, _ = ad, ae, af
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 6
	l = l3 + k<<4
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ah
	n = 56
	d = l3 + k*n
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = aj
	o = 72
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = an
	q = 0
	r = Fn29563(m, l0)
	a = m.M
	H = base.B2i32(r == 2)
	K = Fn29563(m, l1)
	a = m.M
	s = base.B2i32(K == 2)
	t = H | s
	if t != 0 {
		b = q
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn29557(m, l5)
	a = m.M
	P = Fn29554(m, l5)
	a = m.M
	Q = Fn29558(m, N, O, P)
	a = m.M
	b = Q
c:
	if r == 2 {
		c = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	T = Fn29554(m, l5)
	a = m.M
	U = Fn29558(m, R, S, T)
	a = m.M
	c = U
d:
	if s == 0 {
		goto e
	}
	x = 0
	g = base.B2i32(c == x)
	h = x
a:
	if b != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	C = 4
	*I(p.Add(a, v(u(l2))+96)) = C
	*I(p.Add(a, v(u(l2))+32)) = C
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	X = Fn29557(m, l5)
	a = m.M
	e = Fn29558(m, V, W, X)
	a = m.M
	z = base.B2i32(c == e)
	if c != e {
		g = z
		h = e
		goto a
	}
	if t^1 == 0 {
		g = z
		h = e
		goto a
	}
	Y = *I(p.Add(a, v(u(l5))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn29554(m, l5)
	a = m.M
	ab = Fn29557(m, l5)
	a = m.M
	ac = Fn29558(m, Z, aa, ab)
	a = m.M
	if ac*b != -1 {
		g = 1
		h = c
		goto a
	}
	f = 1
	ad = base.B2i32(b == f)
	if b == f {
		goto f
	}
	A = f
g:
	*I(p.Add(a, v(u(l2))+96)) = A
	if b == f {
		goto h
	}
	B = 2
i:
	*I(p.Add(a, v(u(l2))+32)) = B
	return
f:
	A = 2
	goto g
h:
	B = 1
	goto i
b:
	if h*c == -1 {
		goto j
	}
	ae = base.B2i32(b == -1)
	if b == -1 {
		goto k
	}
	D = 2
l:
	*I(p.Add(a, v(u(l2))+96)) = D
	if b == -1 {
		goto m
	}
	E = 1
n:
	*I(p.Add(a, v(u(l2))+32)) = E
	return
j:
	af = base.B2i32(c == -1)
	if c == -1 {
		goto o
	}
	F = 2
p:
	*I(p.Add(a, v(u(l2))+96)) = F
	if c == -1 {
		goto q
	}
	G = 1
r:
	*I(p.Add(a, v(u(l2))+32)) = G
	return
k:
	D = 1
	goto l
m:
	E = 2
	goto n
o:
	F = 1
	goto p
q:
	G = 2
	goto r
}
func Fn29674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn29685(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn29685(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn29685(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn29685(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn29714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn29723(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn29723(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn29723(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn29723(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn29793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, B, C, E, t, c, F, o, av, G, H, aw, I, K, ax i
	var k, L, N, g, O, ay, P, Q, R, az, S, T, U, aA, q, V i
	var W, X, l, w, e, x, y, z, Y, Z, aa, ab, ac, A, f, ad i
	var r, aB, ae, af, aC, ag, ah, aD, n, ai, aj, h, ak, aE, al, am i
	var an, aF, ao, ap, aq, aG, s, ar, as, at i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW d
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc d
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo j
	au = m.G0
	b = au - 32
	m.G0 = b
	if l1 < 2 {
		goto a
	}
	B = i(u(l1+-2) >> 1)
	C = l2 - l0
	if B < C>>5 {
		goto a
	}
	E = C >> 4
	t = E + 1
	c = l0 + t<<5
	F = E + 2
	if l1 <= F {
		g = c
		O = t
		goto f
	}
	o = c + 32
	av = Fn29370(m, c, o)
	a = m.M
	if av == 0 {
		goto g
	}
	G = c + 8
	H = c + 40
	aw = Fn29370(m, G, H)
	a = m.M
	if aw == 0 {
		goto h
	}
	I = c + 16
	K = c + 48
	ax = Fn29370(m, I, K)
	a = m.M
	if ax == 0 {
		goto i
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	k = base.F64_lt(aH, aI)
b:
	if k != 0 {
		goto j
	}
	L = c
k:
	if k != 0 {
		goto l
	}
	N = t
m:
	g = L
	O = N
f:
	ay = Fn29370(m, g, l2)
	a = m.M
	if ay == 0 {
		goto n
	}
	P = 8
	Q = g + P
	R = l2 + P
	az = Fn29370(m, Q, R)
	a = m.M
	if az == 0 {
		goto o
	}
	S = 16
	T = g + S
	U = l2 + S
	aA = Fn29370(m, T, U)
	a = m.M
	if aA == 0 {
		goto p
	}
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	q = base.F64_lt(aP, aQ)
c:
	if q != 0 {
		goto a
	}
	V = 24
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l2+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+V)), 0, 8))) = bd
	W = 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l2+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+W)), 0, 8))) = be
	X = 8
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l2+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8))) = bf
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = bg
	w = l2
	x = g
	z = O
	l = w
	e = x
	y = z
q:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bh
	Y = 24
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+Y)), 0, 8))) = bi
	Z = 16
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+Z)), 0, 8))) = bj
	aa = 8
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aa)), 0, 8))) = bk
	if B < y {
		goto r
	}
	ab = 1
	ac = y << (uint(ab) % 32)
	A = ac | ab
	f = l0 + A<<5
	ad = ac + 2
	if l1 <= ad {
		h = f
		ak = A
		goto s
	}
	r = f + 32
	aB = Fn29370(m, f, r)
	a = m.M
	if aB == 0 {
		goto t
	}
	ae = f + 8
	af = f + 40
	aC = Fn29370(m, ae, af)
	a = m.M
	if aC == 0 {
		goto u
	}
	ag = f + 16
	ah = f + 48
	aD = Fn29370(m, ag, ah)
	a = m.M
	if aD == 0 {
		goto v
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	n = base.F64_lt(aX, aY)
d:
	if n != 0 {
		goto w
	}
	ai = f
x:
	if n != 0 {
		goto y
	}
	aj = A
z:
	h = ai
	ak = aj
s:
	aE = Fn29370(m, h, b)
	a = m.M
	if aE == 0 {
		goto A
	}
	al = 8
	am = h + al
	an = b + al
	aF = Fn29370(m, am, an)
	a = m.M
	if aF == 0 {
		goto B
	}
	ao = 16
	ap = h + ao
	aq = b + ao
	aG = Fn29370(m, ap, aq)
	a = m.M
	if aG == 0 {
		goto C
	}
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	s = base.F64_lt(a5, a6)
e:
	if s == 0 {
		w = e
		x = h
		z = ak
		l = w
		e = x
		y = z
		goto q
	}
r:
	bl = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(e))) = bl
	ar = 24
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(b+ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ar)), 0, 8))) = bm
	as = 16
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(b+as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+as)), 0, 8))) = bn
	at = 8
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(b+at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+at)), 0, 8))) = bo
a:
	m.G0 = b + 32
	return
g:
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	k = base.F64_lt(aN, aO)
	goto b
h:
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	k = base.F64_lt(aL, aM)
	goto b
i:
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	k = base.F64_lt(aJ, aK)
	goto b
j:
	L = o
	goto k
l:
	N = F
	goto m
n:
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	q = base.F64_lt(aV, aW)
	goto c
o:
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	q = base.F64_lt(aT, aU)
	goto c
p:
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	q = base.F64_lt(aR, aS)
	goto c
t:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	n = base.F64_lt(a3, a4)
	goto d
u:
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	n = base.F64_lt(a1, a2)
	goto d
v:
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	n = base.F64_lt(aZ, a0)
	goto d
w:
	ai = r
	goto x
y:
	aj = ad
	goto z
A:
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bc = *D(p.Add(a, u(b)))
	s = base.F64_lt(bb, bc)
	goto e
B:
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	s = base.F64_lt(a9, ba)
	goto e
C:
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	s = base.F64_lt(a7, a8)
	goto e
}
func Fn30012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, d, o, q, r, H, K, s, t, L, N, O, P, Q i
	var b, w, R, S, T, U, c, x, y, V, W, X, e, z, Y, Z i
	var aa, ab, ac, f, ad, A, B, g, h, C, ae, D, E, af, F, G i
	var ag, ah, ai, aj, ak, al, am, an j
	_, _, _ = ad, ae, af
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 6
	l = l3 + k<<4
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ah
	n = 56
	d = l3 + k*n
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = aj
	o = 72
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = an
	q = 0
	r = Fn30044(m, l0)
	a = m.M
	H = base.B2i32(r == 2)
	K = Fn30044(m, l1)
	a = m.M
	s = base.B2i32(K == 2)
	t = H | s
	if t != 0 {
		b = q
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn30038(m, l5)
	a = m.M
	P = Fn30035(m, l5)
	a = m.M
	Q = Fn30039(m, l5, N, O, P)
	a = m.M
	b = Q
c:
	if r == 2 {
		c = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	T = Fn30035(m, l5)
	a = m.M
	U = Fn30039(m, l5, R, S, T)
	a = m.M
	c = U
d:
	if s == 0 {
		goto e
	}
	x = 0
	g = base.B2i32(c == x)
	h = x
a:
	if b != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	C = 4
	*I(p.Add(a, v(u(l2))+96)) = C
	*I(p.Add(a, v(u(l2))+32)) = C
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	X = Fn30038(m, l5)
	a = m.M
	e = Fn30039(m, l5, V, W, X)
	a = m.M
	z = base.B2i32(c == e)
	if c != e {
		g = z
		h = e
		goto a
	}
	if t^1 == 0 {
		g = z
		h = e
		goto a
	}
	Y = *I(p.Add(a, v(u(l5))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn30035(m, l5)
	a = m.M
	ab = Fn30038(m, l5)
	a = m.M
	ac = Fn30039(m, l5, Z, aa, ab)
	a = m.M
	if ac*b != -1 {
		g = 1
		h = c
		goto a
	}
	f = 1
	ad = base.B2i32(b == f)
	if b == f {
		goto f
	}
	A = f
g:
	*I(p.Add(a, v(u(l2))+96)) = A
	if b == f {
		goto h
	}
	B = 2
i:
	*I(p.Add(a, v(u(l2))+32)) = B
	return
f:
	A = 2
	goto g
h:
	B = 1
	goto i
b:
	if h*c == -1 {
		goto j
	}
	ae = base.B2i32(b == -1)
	if b == -1 {
		goto k
	}
	D = 2
l:
	*I(p.Add(a, v(u(l2))+96)) = D
	if b == -1 {
		goto m
	}
	E = 1
n:
	*I(p.Add(a, v(u(l2))+32)) = E
	return
j:
	af = base.B2i32(c == -1)
	if c == -1 {
		goto o
	}
	F = 2
p:
	*I(p.Add(a, v(u(l2))+96)) = F
	if c == -1 {
		goto q
	}
	G = 1
r:
	*I(p.Add(a, v(u(l2))+32)) = G
	return
k:
	D = 1
	goto l
m:
	E = 2
	goto n
o:
	F = 1
	goto p
q:
	G = 2
	goto r
}
func Fn30117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn30126(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn30126(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn30126(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn30126(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn30152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn30161(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn30161(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn30161(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn30161(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn30306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 144
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn30315(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn30315(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn30315(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn30315(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
				b = q
			}
		}
	}
	m.G0 = a + 144
	return b
}
func Fn30339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 144
	m.G0 = a
	g = 92
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn30348(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 92
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn30348(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			u = 1
			v = 92
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn30348(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			q = 1
			r = 92
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn30348(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
				b = q
			}
		}
	}
	m.G0 = a + 144
	return b
}
func Fn30752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn30761(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn30761(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn30761(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn30761(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn32789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn32798(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn32798(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn32798(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn32798(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn35205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, l, L, n, b, N, O, o, c, q, g, r, s, P, e, Q i
	var t, w, x, y, h, z, A, B, C, R, f, S, E, F, G, k i
	var H, I i
	var T, U, V, W, X, Y, Z, aa d
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	var ar, as, at, au j
	K = m.G0
	l = K - 112
	m.G0 = l
	L = m.G0
	n = 16
	b = L - n
	m.G0 = b
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(b))) = U
	N = Fn29584(m, b+8, b)
	a = m.M
	m.G0 = b + n
	O = m.G0
	o = 16
	c = O - o
	m.G0 = c
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = V
	W = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(c))) = W
	q = Fn29584(m, c+8, c)
	a = m.M
	m.G0 = c + o
	if N != 0 {
		h = l0 + 8
		if q == 0 {
			an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			ao = *J(p.Add(a, v(u(l1))+8))
			*J(p.Add(a, u(h))) = ao
			k = 16
			B = l0 + k
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			C = l1 + k
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			*J(p.Add(a, u(B))) = aq
			*J(p.Add(a, v(u(l1))+8)) = an
			*J(p.Add(a, u(C))) = ap
			R = m.G0
			f = R - k
			m.G0 = f
			Z = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = Z
			aa = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, u(f))) = aa
			S = Fn29584(m, f+8, f)
			a = m.M
			m.G0 = f + k
			if S == 0 {
			} else {
				E = l1 + 8
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				as = *J(p.Add(a, v(u(l2))+8))
				*J(p.Add(a, u(E))) = as
				I = 16
				F = l1 + I
				at = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				G = l2 + I
				au = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
				*J(p.Add(a, u(F))) = au
				*J(p.Add(a, v(u(l2))+8)) = ar
				*J(p.Add(a, u(G))) = at
			}
		} else {
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			ak = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, u(h))) = ak
			H = 16
			z = l0 + H
			al = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			A = l2 + H
			am = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			*J(p.Add(a, u(z))) = am
			*J(p.Add(a, v(u(l2))+8)) = aj
			*J(p.Add(a, u(A))) = al
		}
	} else {
		if q == 0 {
		} else {
			ab = *J(p.Add(a, v(u(l1))+8))
			ac = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, v(u(l1))+8)) = ac
			g = 16
			r = l1 + g
			ad = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			s = l2 + g
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, u(r))) = ae
			*J(p.Add(a, v(u(l2))+8)) = ab
			*J(p.Add(a, u(s))) = ad
			P = m.G0
			e = P - g
			m.G0 = e
			X = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = X
			Y = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, u(e))) = Y
			Q = Fn29584(m, e+8, e)
			a = m.M
			m.G0 = e + g
			if Q == 0 {
			} else {
				af = *J(p.Add(a, v(u(l0))+8))
				t = l1 + 8
				ag = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = ag
				w = 16
				x = l0 + w
				ah = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				y = l1 + w
				ai = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, u(x))) = ai
				*J(p.Add(a, u(t))) = af
				*J(p.Add(a, u(y))) = ah
			}
		}
	}
	m.G0 = l + 112
	return
}
func Fn36104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn36100(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn36104(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn36124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn36121(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn36124(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn36131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn36128(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn36131(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn36151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn36147(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn36151(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn36172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn36169(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn36172(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn36179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn36176(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn36179(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn37230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 144
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn37239(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn37239(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn37239(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn37239(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
				b = q
			}
		}
	}
	m.G0 = a + 144
	return b
}
func Fn37252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 144
	m.G0 = a
	g = 92
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn37261(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 92
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn37261(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			u = 1
			v = 92
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn37261(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			q = 1
			r = 92
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn37261(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
				b = q
			}
		}
	}
	m.G0 = a + 144
	return b
}
func Fn37637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, n, N, b, O, P, o, Q, c, R, S, h, k, q, r, T i
	var e, U, V, s, t, w, x, y, g, z, A, B, C, W, f, X i
	var Y, E, F, G, H, l, I, K i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao d
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG, aH, aI j
	L = m.G0
	n = L - 112
	m.G0 = n
	N = m.G0
	b = N - 16
	m.G0 = b
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(b))) = aa
	O = Fn29370(m, b+8, b)
	a = m.M
	if O == 0 {
		ab = *D(p.Add(a, v(u(b))+8))
		ac = *D(p.Add(a, u(b)))
		o = base.F64_lt(ab, ac)
	} else {
		P = Fn29595(m, l1, l0)
		a = m.M
		o = P
	}
	m.G0 = b + 16
	Q = m.G0
	c = Q - 16
	m.G0 = c
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	ae = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(c))) = ae
	R = Fn29370(m, c+8, c)
	a = m.M
	if R == 0 {
		af = *D(p.Add(a, v(u(c))+8))
		ag = *D(p.Add(a, u(c)))
		h = base.F64_lt(af, ag)
	} else {
		S = Fn29595(m, l2, l1)
		a = m.M
		h = S
	}
	m.G0 = c + 16
	if o != 0 {
		g = l0 + 8
		if h == 0 {
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			aC = *J(p.Add(a, v(u(l1))+8))
			*J(p.Add(a, u(g))) = aC
			l = 16
			B = l0 + l
			aD = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			C = l1 + l
			aE = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			*J(p.Add(a, u(B))) = aE
			*J(p.Add(a, v(u(l1))+8)) = aB
			*J(p.Add(a, u(C))) = aD
			W = m.G0
			f = W - l
			m.G0 = f
			al = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = al
			am = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, u(f))) = am
			X = Fn29370(m, f+8, f)
			a = m.M
			if X == 0 {
				an = *D(p.Add(a, v(u(f))+8))
				ao = *D(p.Add(a, u(f)))
				E = base.F64_lt(an, ao)
			} else {
				Y = Fn29595(m, l2, l1)
				a = m.M
				E = Y
			}
			m.G0 = f + 16
			if E == 0 {
			} else {
				F = l1 + 8
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				aG = *J(p.Add(a, v(u(l2))+8))
				*J(p.Add(a, u(F))) = aG
				K = 16
				G = l1 + K
				aH = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
				H = l2 + K
				aI = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
				*J(p.Add(a, u(G))) = aI
				*J(p.Add(a, v(u(l2))+8)) = aF
				*J(p.Add(a, u(H))) = aH
			}
		} else {
			ax = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			ay = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, u(g))) = ay
			I = 16
			z = l0 + I
			az = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			A = l2 + I
			aA = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			*J(p.Add(a, u(z))) = aA
			*J(p.Add(a, v(u(l2))+8)) = ax
			*J(p.Add(a, u(A))) = az
		}
	} else {
		if h == 0 {
		} else {
			ap = *J(p.Add(a, v(u(l1))+8))
			aq = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, v(u(l1))+8)) = aq
			k = 16
			q = l1 + k
			ar = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			r = l2 + k
			as = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(q))) = as
			*J(p.Add(a, v(u(l2))+8)) = ap
			*J(p.Add(a, u(r))) = ar
			T = m.G0
			e = T - k
			m.G0 = e
			ah = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ah
			ai = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, u(e))) = ai
			U = Fn29370(m, e+8, e)
			a = m.M
			if U == 0 {
				aj = *D(p.Add(a, v(u(e))+8))
				ak = *D(p.Add(a, u(e)))
				s = base.F64_lt(aj, ak)
			} else {
				V = Fn29595(m, l1, l0)
				a = m.M
				s = V
			}
			m.G0 = e + 16
			if s == 0 {
			} else {
				at = *J(p.Add(a, v(u(l0))+8))
				t = l1 + 8
				au = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = au
				w = 16
				x = l0 + w
				av = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				y = l1 + w
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, u(x))) = aw
				*J(p.Add(a, u(t))) = at
				*J(p.Add(a, u(y))) = av
			}
		}
	}
	m.G0 = n + 112
	return
}
func Fn37711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, c, C, D, d, E, e, f, g, F, G, h, k, l, n, b i
	var o, q, r, s, H, I, t, w, x, y, z, A i
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa j
	var ab, ac, ad, ae j
	B = m.G0
	c = B - 112
	m.G0 = c
	C = Fn30381(m, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = Fn30381(m, l2, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if C != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = L
	e = 16
	f = l1 + e
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	g = l2 + e
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = O
	*J(p.Add(a, v(u(l2))+8)) = K
	*J(p.Add(a, u(g))) = N
	F = Fn30381(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	h = l1 + 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = Q
	k = 16
	l = l0 + k
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	n = l1 + k
	S = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = S
	*J(p.Add(a, u(h))) = P
	*J(p.Add(a, u(n))) = R
a:
	m.G0 = c + 112
	return
b:
	return
c:
	b = l0 + 8
	if d != 0 {
		T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*J(p.Add(a, u(b))) = U
		z = 16
		o = l0 + z
		V = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		q = l2 + z
		W = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		*J(p.Add(a, u(o))) = W
		*J(p.Add(a, v(u(l2))+8)) = T
		*J(p.Add(a, u(q))) = V
		goto a
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(b))) = Y
	y = 16
	r = l0 + y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	s = l1 + y
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(r))) = aa
	*J(p.Add(a, v(u(l1))+8)) = X
	*J(p.Add(a, u(s))) = Z
	H = Fn30381(m, l2, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto a
	}
	t = l1 + 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(t))) = ac
	A = 16
	w = l1 + A
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	x = l2 + A
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = ae
	*J(p.Add(a, v(u(l2))+8)) = ab
	*J(p.Add(a, u(x))) = ad
	goto a
}
func Fn38816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38825(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38825(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38825(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38825(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn39066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn39075(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn39075(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn39075(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn39075(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn39668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, d, o, q, r, H, K, s, t, L, N, O, P, Q i
	var b, w, R, S, T, U, c, x, y, V, W, X, e, z, Y, Z i
	var aa, ab, ac, f, ad, A, B, g, h, C, ae, D, E, af, F, G i
	var ag, ah, ai, aj, ak, al, am, an j
	_, _, _ = ad, ae, af
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 6
	l = l3 + k<<4
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ah
	n = 56
	d = l3 + k*n
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = aj
	o = 72
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = an
	q = 0
	r = Fn39690(m, l0)
	a = m.M
	H = base.B2i32(r == 2)
	K = Fn39690(m, l1)
	a = m.M
	s = base.B2i32(K == 2)
	t = H | s
	if t != 0 {
		b = q
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn39688(m, l5)
	a = m.M
	P = Fn39686(m, l5)
	a = m.M
	Q = Fn30039(m, l5, N, O, P)
	a = m.M
	b = Q
c:
	if r == 2 {
		c = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	T = Fn39686(m, l5)
	a = m.M
	U = Fn30039(m, l5, R, S, T)
	a = m.M
	c = U
d:
	if s == 0 {
		goto e
	}
	x = 0
	g = base.B2i32(c == x)
	h = x
a:
	if b != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	C = 4
	*I(p.Add(a, v(u(l2))+96)) = C
	*I(p.Add(a, v(u(l2))+32)) = C
	return
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	X = Fn39688(m, l5)
	a = m.M
	e = Fn30039(m, l5, V, W, X)
	a = m.M
	z = base.B2i32(c == e)
	if c != e {
		g = z
		h = e
		goto a
	}
	if t^1 == 0 {
		g = z
		h = e
		goto a
	}
	Y = *I(p.Add(a, v(u(l5))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn39686(m, l5)
	a = m.M
	ab = Fn39688(m, l5)
	a = m.M
	ac = Fn30039(m, l5, Z, aa, ab)
	a = m.M
	if ac*b != -1 {
		g = 1
		h = c
		goto a
	}
	f = 1
	ad = base.B2i32(b == f)
	if b == f {
		goto f
	}
	A = f
g:
	*I(p.Add(a, v(u(l2))+96)) = A
	if b == f {
		goto h
	}
	B = 2
i:
	*I(p.Add(a, v(u(l2))+32)) = B
	return
f:
	A = 2
	goto g
h:
	B = 1
	goto i
b:
	if h*c == -1 {
		goto j
	}
	ae = base.B2i32(b == -1)
	if b == -1 {
		goto k
	}
	D = 2
l:
	*I(p.Add(a, v(u(l2))+96)) = D
	if b == -1 {
		goto m
	}
	E = 1
n:
	*I(p.Add(a, v(u(l2))+32)) = E
	return
j:
	af = base.B2i32(c == -1)
	if c == -1 {
		goto o
	}
	F = 2
p:
	*I(p.Add(a, v(u(l2))+96)) = F
	if c == -1 {
		goto q
	}
	G = 1
r:
	*I(p.Add(a, v(u(l2))+32)) = G
	return
k:
	D = 1
	goto l
m:
	E = 2
	goto n
o:
	F = 1
	goto p
q:
	G = 2
	goto r
}
func Fn39699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn39708(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn39708(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn39708(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn39708(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn39718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 160
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn39727(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn39727(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn39727(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				b = u
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn39727(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
				b = q
			}
		}
	}
	m.G0 = a + 160
	return b
}
func Fn39792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var n, a, d, g, h, o, q, r, s, k, t, w, l, e, x, y i
	var z, A, B, C, D, E, F, G, f i
	var H, K, L, c, N j
	_, _, _, _, _ = r, t, B, D, F
	n = m.G0
	a = n - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	d = l2 + -24
	g = l2 + -48
	h = Fn40028(m, d, g, l3, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(a))+64))
	K = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = K
	L = *J(p.Add(b, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = L
	t = Fn29799(m, a+64)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	l = 10841320
	*I(p.Add(b, v(u(a))+40)) = l
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = l
	e = Fn40029(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, g, d, a+88, 0, l3, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn40031(m, l0, a+4, d)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	F = Fn29799(m, a+4)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
b:
	m.G0 = a + 112
	return f
d:
	q = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return 0
e:
	D = Fn29799(m, a+64)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = h
	goto b
c:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	B = Fn29799(m, a+4)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn39797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var n, a, d, g, h, o, q, r, s, k, t, w, l, e, x, y i
	var z, A, B, C, D, E, F, G, f i
	var H, K, L, c, N j
	_, _, _, _, _ = r, t, B, D, F
	n = m.G0
	a = n - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	d = l2 + -24
	g = l2 + -48
	h = Fn40028(m, d, g, l3, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(a))+64))
	K = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = K
	L = *J(p.Add(b, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = L
	t = Fn29799(m, a+64)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	l = 10841320
	*I(p.Add(b, v(u(a))+40)) = l
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = l
	e = Fn40048(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, g, d, a+88, 0, l3, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn40031(m, l0, a+4, d)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	F = Fn29799(m, a+4)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
b:
	m.G0 = a + 112
	return f
d:
	q = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return 0
e:
	D = Fn29799(m, a+64)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = h
	goto b
c:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	B = Fn29799(m, a+4)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn39836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var n, a, d, g, h, o, q, r, s, k, t, w, l, e, x, y i
	var z, A, B, C, D, E, F, G, f i
	var H, K, L, c, N j
	_, _, _, _, _ = r, t, B, D, F
	n = m.G0
	a = n - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	d = l2 + -24
	g = l2 + -48
	h = Fn40028(m, d, g, l3, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(a))+64))
	K = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = K
	L = *J(p.Add(b, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = L
	t = Fn29799(m, a+64)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	l = 10841320
	*I(p.Add(b, v(u(a))+40)) = l
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = l
	e = Fn40029(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, g, d, a+88, 0, l3, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn40031(m, l0, a+4, d)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	F = Fn29799(m, a+4)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
b:
	m.G0 = a + 112
	return f
d:
	q = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return 0
e:
	D = Fn29799(m, a+64)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = h
	goto b
c:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	B = Fn29799(m, a+4)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn39841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var n, a, d, g, h, o, q, r, s, k, t, w, l, e, x, y i
	var z, A, B, C, D, E, F, G, f i
	var H, K, L, c, N j
	_, _, _, _, _ = r, t, B, D, F
	n = m.G0
	a = n - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	d = l2 + -24
	g = l2 + -48
	h = Fn40028(m, d, g, l3, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(a))+64))
	K = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = K
	L = *J(p.Add(b, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = L
	t = Fn29799(m, a+64)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	l = 10841320
	*I(p.Add(b, v(u(a))+40)) = l
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = l
	e = Fn40048(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, g, d, a+88, 0, l3, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn40031(m, l0, a+4, d)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	F = Fn29799(m, a+4)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
b:
	m.G0 = a + 112
	return f
d:
	q = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return 0
e:
	D = Fn29799(m, a+64)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = h
	goto b
c:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	B = Fn29799(m, a+4)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn39882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, O, k, t, al, g, am, an, ao, d, ap, w, x, aq i
	var ar, as, l, P, at, au, Q, f, n, y, z, R, S, T, U, av i
	var aw, o, V, W, A, C, X, Y, Z, aa, ax, ay, D, E, az, c i
	var aA, ab, F, G, aB, q, aC, aD, aE, e, aF, H, K, aG, aH, aI i
	var r, ac, aJ, aK, ad, h, s, ae, af, ag, aL, aM, ah, aN, L, N i
	var aO, ai i
	var aP, aQ j
	aj = m.G0
	b = aj - 16
	m.G0 = b
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ak {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = O + 1
	k = O
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = al
l:
	if g == l3+8 {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	d = an + ao*280
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if ap != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4)))
	x = *I(p.Add(a, v(u(d))+40))
	if x != 3 {
		goto m
	}
	if w == 3 {
		goto a
	}
m:
	aq = *I(p.Add(a, v(u(d))+32))
	if 0 < aq {
		goto n
	}
	if x != 1 {
		goto o
	}
	if w == 1 {
		goto a
	}
o:
	if x != 2 {
		goto f
	}
	if w == 2 {
		goto a
	}
f:
	l = 40
p:
	if l == 264 {
		goto a
	}
	P = d + l
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = at
	aP = *J(p.Add(a, v(u(P))+4))
	*J(p.Add(a, v(u(b))+4)) = aP
	au = Fn31588(m, b+4, l2)
	a = m.M
	if au^1 == 0 {
		goto c
	}
	Q = t
	f = t
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if n == 0 {
		goto r
	}
	y = n + 16
	z = b + 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if R == S {
		goto s
	}
	o = base.B2i32(R < S)
g:
	if o != 0 {
		goto t
	}
	V = n
u:
	if o != 0 {
		goto v
	}
	W = 0
w:
	Q = n + W
	f = V
	goto q
e:
	m.G0 = b + 16
	return
a:
	ah = *I(p.Add(a, v(u(g))+4))
	if ah == 0 {
		goto x
	}
	aN = Fn31424(m, ah)
	a = m.M
	ai = aN
y:
	g = ai
	goto l
n:
	ar = *I(p.Add(a, v(u(d))+124))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4)))
	if ar != as {
		goto a
	}
	goto f
c:
	l = l + 112
	goto p
r:
	if f == t {
		goto c
	}
	A = b + 4
	C = f + 16
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if X == Y {
		goto z
	}
	D = base.B2i32(X < Y)
h:
	if D != 0 {
		goto c
	}
	E = f + 28
	az = m.G0
	c = az - 16
	m.G0 = c
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aA {
		goto i
	}
	if k != -1 {
		F = k
		goto A
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ab + 1
	F = ab
A:
	*I(p.Add(a, u(E))) = F
	G = l0 + 20
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = aB
B:
	if q == f+36 {
		goto i
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	e = aD + aE*280
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aF != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	K = *I(p.Add(a, v(u(e))+40))
	if K != 3 {
		goto C
	}
	if H == 3 {
		goto b
	}
C:
	aG = *I(p.Add(a, v(u(e))+32))
	if 0 < aG {
		goto D
	}
	if K != 1 {
		goto E
	}
	if H == 1 {
		goto b
	}
E:
	if K != 2 {
		goto j
	}
	if H == 2 {
		goto b
	}
j:
	r = 40
F:
	if r == 264 {
		goto b
	}
	ac = e + r
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aJ
	aQ = *J(p.Add(a, v(u(ac))+4))
	*J(p.Add(a, v(u(c))+4)) = aQ
	aK = Fn31568(m, c+4, b+4)
	a = m.M
	if aK == 0 {
		goto d
	}
	ad = G
	h = G
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if s == 0 {
		goto H
	}
	ae = Fn31465(m, s+16, c+4)
	a = m.M
	if ae != 0 {
		goto I
	}
	af = s
J:
	if ae != 0 {
		goto K
	}
	ag = 0
L:
	ad = s + ag
	h = af
	goto G
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if T != U {
		o = base.B2i32(T < U)
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	o = base.B2i32(av < aw)
	goto g
t:
	V = f
	goto u
v:
	W = 4
	goto w
z:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if Z != aa {
		D = base.B2i32(Z < aa)
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	D = base.B2i32(ax < ay)
	goto h
i:
	m.G0 = c + 16
	goto c
b:
	aM = Fn31077(m, q)
	a = m.M
	q = aM
	goto B
D:
	aH = *I(p.Add(a, v(u(e))+124))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if aH != aI {
		goto b
	}
	goto j
d:
	r = r + 112
	goto F
H:
	if h == G {
		goto d
	}
	aL = Fn31465(m, c+4, h+16)
	a = m.M
	if aL != 0 {
		goto d
	}
	Fn39882(m, l0, l1, c+4, h+28, F)
	a = m.M
	goto d
I:
	af = h
	goto J
K:
	ag = 4
	goto L
x:
	L = g
M:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aO {
		L = N
		goto M
	}
	ai = N
	goto y
}
func Fn39906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, q, g, h, k, l, n, o i
	var r, s, t, w, x, y, z, A, B, C, D, E, F, G, H, K j
	var L j
	base.MemoryCopy(m, l0, l1, i(47))
	d = 56
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	b = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = b
	e = 80
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = b
	c = 10841320
	*I(p.Add(a, v(u(l0))+64)) = c
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = x
	f = 104
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = y
	*I(p.Add(a, v(u(l0))+88)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = q
	g = 136
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = b
	*I(p.Add(a, v(u(l0))+120)) = c
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = B
	h = 160
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = C
	*I(p.Add(a, v(u(l0))+144)) = c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = D
	k = 176
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = E
	l = 184
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = b
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = G
	n = 208
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = b
	*I(p.Add(a, v(u(l0))+192)) = c
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = K
	o = 232
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = L
	*I(p.Add(a, v(u(l0))+216)) = c
	return l0
}
func Fn40088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, q, g, h, k, l, n, o i
	var r, s, t, w, x, y, z, A, B, C, D, E, F, G, H, K j
	var L j
	base.MemoryCopy(m, l0, l1, i(47))
	d = 56
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	b = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = b
	e = 80
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = b
	c = 10841392
	*I(p.Add(a, v(u(l0))+64)) = c
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = x
	f = 104
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = y
	*I(p.Add(a, v(u(l0))+88)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = q
	g = 136
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = b
	*I(p.Add(a, v(u(l0))+120)) = c
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = B
	h = 160
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = C
	*I(p.Add(a, v(u(l0))+144)) = c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = D
	k = 176
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = E
	l = 184
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = b
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = G
	n = 208
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = b
	*I(p.Add(a, v(u(l0))+192)) = c
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = K
	o = 232
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = L
	*I(p.Add(a, v(u(l0))+216)) = c
	return l0
}
func Fn40130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, O, k, t, al, g, am, an, ao, d, ap, w, x, aq i
	var ar, as, l, P, at, au, Q, f, n, y, z, R, S, T, U, av i
	var aw, o, V, W, A, C, X, Y, Z, aa, ax, ay, D, E, az, c i
	var aA, ab, F, G, aB, q, aC, aD, aE, e, aF, H, K, aG, aH, aI i
	var r, ac, aJ, aK, ad, h, s, ae, af, ag, aL, aM, ah, aN, L, N i
	var aO, ai i
	var aP, aQ j
	aj = m.G0
	b = aj - 16
	m.G0 = b
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ak {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = O + 1
	k = O
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = al
l:
	if g == l3+8 {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	d = an + ao*280
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if ap != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4)))
	x = *I(p.Add(a, v(u(d))+40))
	if x != 3 {
		goto m
	}
	if w == 3 {
		goto a
	}
m:
	aq = *I(p.Add(a, v(u(d))+32))
	if 0 < aq {
		goto n
	}
	if x != 1 {
		goto o
	}
	if w == 1 {
		goto a
	}
o:
	if x != 2 {
		goto f
	}
	if w == 2 {
		goto a
	}
f:
	l = 40
p:
	if l == 264 {
		goto a
	}
	P = d + l
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = at
	aP = *J(p.Add(a, v(u(P))+4))
	*J(p.Add(a, v(u(b))+4)) = aP
	au = Fn31588(m, b+4, l2)
	a = m.M
	if au^1 == 0 {
		goto c
	}
	Q = t
	f = t
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if n == 0 {
		goto r
	}
	y = n + 16
	z = b + 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if R == S {
		goto s
	}
	o = base.B2i32(R < S)
g:
	if o != 0 {
		goto t
	}
	V = n
u:
	if o != 0 {
		goto v
	}
	W = 0
w:
	Q = n + W
	f = V
	goto q
e:
	m.G0 = b + 16
	return
a:
	ah = *I(p.Add(a, v(u(g))+4))
	if ah == 0 {
		goto x
	}
	aN = Fn31424(m, ah)
	a = m.M
	ai = aN
y:
	g = ai
	goto l
n:
	ar = *I(p.Add(a, v(u(d))+124))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4)))
	if ar != as {
		goto a
	}
	goto f
c:
	l = l + 112
	goto p
r:
	if f == t {
		goto c
	}
	A = b + 4
	C = f + 16
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if X == Y {
		goto z
	}
	D = base.B2i32(X < Y)
h:
	if D != 0 {
		goto c
	}
	E = f + 28
	az = m.G0
	c = az - 16
	m.G0 = c
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aA {
		goto i
	}
	if k != -1 {
		F = k
		goto A
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ab + 1
	F = ab
A:
	*I(p.Add(a, u(E))) = F
	G = l0 + 20
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = aB
B:
	if q == f+36 {
		goto i
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	e = aD + aE*280
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aF != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	K = *I(p.Add(a, v(u(e))+40))
	if K != 3 {
		goto C
	}
	if H == 3 {
		goto b
	}
C:
	aG = *I(p.Add(a, v(u(e))+32))
	if 0 < aG {
		goto D
	}
	if K != 1 {
		goto E
	}
	if H == 1 {
		goto b
	}
E:
	if K != 2 {
		goto j
	}
	if H == 2 {
		goto b
	}
j:
	r = 40
F:
	if r == 264 {
		goto b
	}
	ac = e + r
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aJ
	aQ = *J(p.Add(a, v(u(ac))+4))
	*J(p.Add(a, v(u(c))+4)) = aQ
	aK = Fn31568(m, c+4, b+4)
	a = m.M
	if aK == 0 {
		goto d
	}
	ad = G
	h = G
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if s == 0 {
		goto H
	}
	ae = Fn31465(m, s+16, c+4)
	a = m.M
	if ae != 0 {
		goto I
	}
	af = s
J:
	if ae != 0 {
		goto K
	}
	ag = 0
L:
	ad = s + ag
	h = af
	goto G
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if T != U {
		o = base.B2i32(T < U)
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	o = base.B2i32(av < aw)
	goto g
t:
	V = f
	goto u
v:
	W = 4
	goto w
z:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if Z != aa {
		D = base.B2i32(Z < aa)
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	D = base.B2i32(ax < ay)
	goto h
i:
	m.G0 = c + 16
	goto c
b:
	aM = Fn31077(m, q)
	a = m.M
	q = aM
	goto B
D:
	aH = *I(p.Add(a, v(u(e))+124))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if aH != aI {
		goto b
	}
	goto j
d:
	r = r + 112
	goto F
H:
	if h == G {
		goto d
	}
	aL = Fn31465(m, c+4, h+16)
	a = m.M
	if aL != 0 {
		goto d
	}
	Fn40130(m, l0, l1, c+4, h+28, F)
	a = m.M
	goto d
I:
	af = h
	goto J
K:
	ag = 4
	goto L
x:
	L = g
M:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aO {
		L = N
		goto M
	}
	ai = N
	goto y
}
func Fn40624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, d, n, B, C, o, h, j, q, k, f, e, D, b, r i
	var l, g, s, t, w, E, F, x, y, z, G, H, J i
	A = m.G0
	c = A - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(33554431-d) < u(n-d+1) {
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	C = base.I32_div_u_s(d<<3, i(5))
	h = C
f:
	j = n + 1
	if 33554432 <= u(j) {
		goto b
	}
	q = 33554431
	if u(h) < u(q) {
		goto g
	}
	k = q
h:
	if u(k) < u(j) {
		goto i
	}
	f = k
j:
	e = Fn9012(m, f<<6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = l1
	r = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		g = e
		goto d
	}
	if b == l2 {
		g = e
		goto d
	}
	l = l2 - b
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, e, b, l)
k:
	g = e + l
d:
	base.MemoryCopy(m, g, l3, i(64))
	if l2 == 0 {
		goto a
	}
	s = b + r<<6
	if l2 == s {
		goto a
	}
	t = s - l2
	if t == 0 {
		goto a
	}
	base.MemoryCopy(m, g+64, l2, t)
a:
	w = 0
	*I(p.Add(a, v(u(c))+4)) = w
	if b == w {
		x = r
		goto l
	}
	E = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, E<<6)
	a = m.M
	F = *I(p.Add(a, v(u(l1))+4))
	x = F
l:
	*I(p.Add(a, v(u(l1))+8)) = f
	*I(p.Add(a, u(l1))) = e
	*I(p.Add(a, v(u(l1))+4)) = x + 1
	y = c + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, z, G<<6)
	a = m.M
m:
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H + (l2 - B)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	o = d << 3
o:
	h = o
	goto f
n:
	o = -1
	goto o
g:
	k = h
	goto h
i:
	f = j
	goto j
c:
	return
}
func Fn40684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, d, n, B, C, o, h, j, q, k, f, e, D, b, r i
	var l, g, s, t, w, E, F, x, y, z, G, H, J i
	A = m.G0
	c = A - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(29826161-d) < u(n-d+1) {
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	C = base.I32_div_u_s(d<<3, i(5))
	h = C
f:
	j = n + 1
	if 29826162 <= u(j) {
		goto b
	}
	q = 29826161
	if u(h) < u(q) {
		goto g
	}
	k = q
h:
	if u(k) < u(j) {
		goto i
	}
	f = k
j:
	e = Fn9012(m, f*72)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = l1
	r = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		g = e
		goto d
	}
	if b == l2 {
		g = e
		goto d
	}
	l = l2 - b
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, e, b, l)
k:
	g = e + l
d:
	base.MemoryCopy(m, g, l3, i(72))
	if l2 == 0 {
		goto a
	}
	s = b + r*72
	if l2 == s {
		goto a
	}
	t = s - l2
	if t == 0 {
		goto a
	}
	base.MemoryCopy(m, g+72, l2, t)
a:
	w = 0
	*I(p.Add(a, v(u(c))+4)) = w
	if b == w {
		x = r
		goto l
	}
	E = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, E*72)
	a = m.M
	F = *I(p.Add(a, v(u(l1))+4))
	x = F
l:
	*I(p.Add(a, v(u(l1))+8)) = f
	*I(p.Add(a, u(l1))) = e
	*I(p.Add(a, v(u(l1))+4)) = x + 1
	y = c + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, z, G*72)
	a = m.M
m:
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H + (l2 - B)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	o = d << 3
o:
	h = o
	goto f
n:
	o = -1
	goto o
g:
	k = h
	goto h
i:
	f = j
	goto j
c:
	return
}
func Fn40874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, d, n, B, C, o, h, j, q, k, f, e, D, b, r i
	var l, g, s, t, w, E, F, x, y, z, G, H, J i
	A = m.G0
	c = A - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(33554431-d) < u(n-d+1) {
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	C = base.I32_div_u_s(d<<3, i(5))
	h = C
f:
	j = n + 1
	if 33554432 <= u(j) {
		goto b
	}
	q = 33554431
	if u(h) < u(q) {
		goto g
	}
	k = q
h:
	if u(k) < u(j) {
		goto i
	}
	f = k
j:
	e = Fn9012(m, f<<6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = l1
	r = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		g = e
		goto d
	}
	if b == l2 {
		g = e
		goto d
	}
	l = l2 - b
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, e, b, l)
k:
	g = e + l
d:
	base.MemoryCopy(m, g, l3, i(64))
	if l2 == 0 {
		goto a
	}
	s = b + r<<6
	if l2 == s {
		goto a
	}
	t = s - l2
	if t == 0 {
		goto a
	}
	base.MemoryCopy(m, g+64, l2, t)
a:
	w = 0
	*I(p.Add(a, v(u(c))+4)) = w
	if b == w {
		x = r
		goto l
	}
	E = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, E<<6)
	a = m.M
	F = *I(p.Add(a, v(u(l1))+4))
	x = F
l:
	*I(p.Add(a, v(u(l1))+8)) = f
	*I(p.Add(a, u(l1))) = e
	*I(p.Add(a, v(u(l1))+4)) = x + 1
	y = c + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, z, G<<6)
	a = m.M
m:
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H + (l2 - B)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	o = d << 3
o:
	h = o
	goto f
n:
	o = -1
	goto o
g:
	k = h
	goto h
i:
	f = j
	goto j
c:
	return
}
func Fn40938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, d, n, B, C, o, h, j, q, k, f, e, D, b, r i
	var l, g, s, t, w, E, F, x, y, z, G, H, J i
	A = m.G0
	c = A - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(29826161-d) < u(n-d+1) {
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	if 536870911 < u(d) {
		goto e
	}
	C = base.I32_div_u_s(d<<3, i(5))
	h = C
f:
	j = n + 1
	if 29826162 <= u(j) {
		goto b
	}
	q = 29826161
	if u(h) < u(q) {
		goto g
	}
	k = q
h:
	if u(k) < u(j) {
		goto i
	}
	f = k
j:
	e = Fn9012(m, f*72)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	b = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = l1
	r = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		g = e
		goto d
	}
	if b == l2 {
		g = e
		goto d
	}
	l = l2 - b
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, e, b, l)
k:
	g = e + l
d:
	base.MemoryCopy(m, g, l3, i(72))
	if l2 == 0 {
		goto a
	}
	s = b + r*72
	if l2 == s {
		goto a
	}
	t = s - l2
	if t == 0 {
		goto a
	}
	base.MemoryCopy(m, g+72, l2, t)
a:
	w = 0
	*I(p.Add(a, v(u(c))+4)) = w
	if b == w {
		x = r
		goto l
	}
	E = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, b, E*72)
	a = m.M
	F = *I(p.Add(a, v(u(l1))+4))
	x = F
l:
	*I(p.Add(a, v(u(l1))+8)) = f
	*I(p.Add(a, u(l1))) = e
	*I(p.Add(a, v(u(l1))+4)) = x + 1
	y = c + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, z, G*72)
	a = m.M
m:
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H + (l2 - B)
	m.G0 = c + 16
	return
b:
	Fn40532(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2684354559 < u(d) {
		goto n
	}
	o = d << 3
o:
	h = o
	goto f
n:
	o = -1
	goto o
g:
	k = h
	goto h
i:
	f = j
	goto j
c:
	return
}
func Fn41501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, c, C, D, d, E, e, f, g, F, G, h, k, l, n, b i
	var o, q, r, s, H, I, t, w, x, y, z, A i
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa j
	var ab, ac, ad, ae j
	B = m.G0
	c = B - 112
	m.G0 = c
	C = Fn30381(m, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = Fn30381(m, l2, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if C != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = L
	e = 16
	f = l1 + e
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	g = l2 + e
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = O
	*J(p.Add(a, v(u(l2))+8)) = K
	*J(p.Add(a, u(g))) = N
	F = Fn30381(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	h = l1 + 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = Q
	k = 16
	l = l0 + k
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	n = l1 + k
	S = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = S
	*J(p.Add(a, u(h))) = P
	*J(p.Add(a, u(n))) = R
a:
	m.G0 = c + 112
	return
b:
	return
c:
	b = l0 + 8
	if d != 0 {
		T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*J(p.Add(a, u(b))) = U
		z = 16
		o = l0 + z
		V = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		q = l2 + z
		W = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		*J(p.Add(a, u(o))) = W
		*J(p.Add(a, v(u(l2))+8)) = T
		*J(p.Add(a, u(q))) = V
		goto a
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(b))) = Y
	y = 16
	r = l0 + y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	s = l1 + y
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(r))) = aa
	*J(p.Add(a, v(u(l1))+8)) = X
	*J(p.Add(a, u(s))) = Z
	H = Fn30381(m, l2, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto a
	}
	t = l1 + 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(t))) = ac
	A = 16
	w = l1 + A
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	x = l2 + A
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = ae
	*J(p.Add(a, v(u(l2))+8)) = ab
	*J(p.Add(a, u(x))) = ad
	goto a
}
func Fn41635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn41632(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn41635(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn41724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, c, ap, H, k, t, aq, g, K, ar, as, at, L, au, b, av i
	var aw, ax, ay, az, aA, N, O, P, Q, R, l, S, aB, aC, T, f i
	var n, w, x, U, V, W, X, aD, aE, o, Y, Z, y, z, aa, ab i
	var ac, ad, aF, aG, A, C, aH, d, aI, ae, D, E, aJ, q, af, aK i
	var aL, aM, ag, aN, e, aO, aP, aQ, aR, aS, aT, aU, r, ah, aV, aW i
	var ai, h, s, aj, ak, al, aX, aY, am, aZ, F, G, a0, an i
	var a1, a2 j
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ap {
		goto e
	}
	if l4 != -1 {
		k = l4
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = H + 1
	k = H
k:
	*I(p.Add(a, u(l3))) = k
	t = l0 + 20
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = aq
l:
	if g == l3+8 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	L = as + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(L)>>2)&1073741820)), 0, 4)))
	b = au + L&15*248
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aw != 3 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if ax == 3 {
		goto a
	}
m:
	ay = *I(p.Add(a, v(u(b))+32))
	if ay < 1 {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if az == aA {
		goto f
	}
a:
	am = *I(p.Add(a, v(u(g))+4))
	if am == 0 {
		goto o
	}
	aZ = Fn31424(m, am)
	a = m.M
	an = aZ
p:
	g = an
	goto l
e:
	m.G0 = c + 16
	return
f:
	l = 40
q:
	if l == 248 {
		goto a
	}
	S = b + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aB
	a1 = *J(p.Add(a, v(u(S))+4))
	*J(p.Add(a, v(u(c))+4)) = a1
	aC = Fn31588(m, c+4, l2)
	a = m.M
	if aC^1 == 0 {
		goto b
	}
	T = t
	f = t
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if n == 0 {
		goto s
	}
	w = n + 16
	x = c + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if U == V {
		goto t
	}
	o = base.B2i32(U < V)
g:
	if o != 0 {
		goto u
	}
	Y = n
v:
	if o != 0 {
		goto w
	}
	Z = 0
x:
	T = n + Z
	f = Y
	goto r
n:
	N = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	if P != N {
		goto y
	}
	if O == 1 {
		R = N
		goto z
	}
y:
	Q = 2
	R = base.B2i32(P == Q) & base.B2i32(O == Q)
z:
	if R != 0 {
		goto a
	}
	goto f
b:
	l = l + 104
	goto q
s:
	if f == t {
		goto b
	}
	y = c + 4
	z = f + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == ab {
		goto A
	}
	A = base.B2i32(aa < ab)
h:
	if A != 0 {
		goto b
	}
	C = f + 28
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < aI {
		goto i
	}
	if k != -1 {
		D = k
		goto B
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ae + 1
	D = ae
B:
	*I(p.Add(a, u(C))) = D
	E = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = aJ
C:
	if q == f+36 {
		goto i
	}
	af = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ag = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(ag)>>2)&1073741820)), 0, 4)))
	e = aN + ag&15*248
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if aP != 3 {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if aQ == 3 {
		goto c
	}
D:
	aR = *I(p.Add(a, v(u(e))+32))
	if aR < 1 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if aS == aT {
		goto j
	}
c:
	aY = Fn31077(m, q)
	a = m.M
	q = aY
	goto C
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if W != X {
		o = base.B2i32(W < X)
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	o = base.B2i32(aD < aE)
	goto g
u:
	Y = f
	goto v
w:
	Z = 4
	goto x
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac != ad {
		A = base.B2i32(ac < ad)
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = base.B2i32(aF < aG)
	goto h
i:
	m.G0 = d + 16
	goto b
j:
	r = 40
F:
	if r == 248 {
		goto c
	}
	ah = e + r
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aV
	a2 = *J(p.Add(a, v(u(ah))+4))
	*J(p.Add(a, v(u(d))+4)) = a2
	aW = Fn31568(m, d+4, c+4)
	a = m.M
	if aW == 0 {
		goto d
	}
	ai = E
	h = E
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if s == 0 {
		goto H
	}
	aj = Fn31465(m, s+16, d+4)
	a = m.M
	if aj != 0 {
		goto I
	}
	ak = s
J:
	if aj != 0 {
		goto K
	}
	al = 0
L:
	ai = s + al
	h = ak
	goto G
E:
	aU = Fn41721(m, e)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto j
d:
	r = r + 104
	goto F
H:
	if h == E {
		goto d
	}
	aX = Fn31465(m, d+4, h+16)
	a = m.M
	if aX != 0 {
		goto d
	}
	Fn41724(m, l0, l1, d+4, h+28, D)
	a = m.M
	goto d
I:
	ak = h
	goto J
K:
	al = 4
	goto L
o:
	F = g
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto M
	}
	an = G
	goto p
}
func Fn42530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, x, aa, aL, aM, y, ab, aN, q, z i
	var ao, aO, A, ac, aP, ap, aQ, B, ad, aR, aS, C, ae, aT, aU, aq i
	var aV, E, af, aW, H, ar, ag, K, ah, ai, aj i
	var as, r, aX, L, N, aY, aZ, a0, a1, s, at, au, av, aw, a2, w d
	var a3, a4, a5, a6, O, k, l, f, ak, g, ax, ay, a7, a8, az, aA d
	var al, P, aB, c, a9, Q, R, ba, bb, bc, bd, n, aC, be, S, T d
	var bf, bg, bh, bi, h, e, bj, U, V, bk, bl, bm, bn, o, aD, bo d
	var W, X, bp, bq, br, bs, t, bt, Y, Z, bu, F, am, G, an, bv d
	var bw, bx, by d
	var aE, bz, bA, bB, bC j
	aF = m.G0
	b = aF - 48
	m.G0 = b
	aG = base.AtomicLoad32_8u(m, i(0), i(18375216))
	if aG&1 != 0 {
		goto i
	}
	aH = Fn8947(m, 18375216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto j
	}
	if aH == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375208, 8))) = 4609753056924675352
	Fn8949(m, 18375216)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto j
	}
i:
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aK = m.G0
	x = aK - 16
	m.G0 = x
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto l
	}
	if u(aa) < 1045430272 {
		s = r
		goto a
	}
	aX = Fn11985(m, r, d(0), 0)
	a = m.M
	s = aX
a:
	m.G0 = x + 16
	at = *D(p.Add(a, base.MemoryEA(m, 0, 18375208, 8)))
	au = d(1)
	av = base.F64_mul(as, s)
	aw = d(0.5)
	a2 = Fn9793(m, base.F64_div(base.F64_sub(au, av), base.F64_add(av, au)), base.F64_mul(as, aw))
	a = m.M
	w = base.F64_mul(base.F64_add(r, at), aw)
	aM = m.G0
	y = aM - 16
	m.G0 = y
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto m
	}
	if u(ab) < 1044381696 {
		O = w
		goto g
	}
	a3 = Fn11988(m, w, d(0), 0)
	a = m.M
	O = a3
g:
	m.G0 = y + 16
	k = base.F64_mul(a2, O)
	aE = base.I64_reinterpret_f64(k)
	q = base.I32_wrap_i64(j(v(aE)>>32)) & 2147483647
	if u(q) < 1141899264 {
		goto n
	}
	if base.F64_ne(k, k) != 0 {
		al = k
		goto h
	}
	P = base.F64_copysign(d(1.5707963267948966), k)
k:
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = base.F64_sub(base.F64_add(P, P), at)
	aO = m.G0
	A = aO - 16
	m.G0 = A
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto o
	}
	if u(ac) < 1045430272 {
		n = c
		goto b
	}
	a9 = Fn11985(m, c, d(0), 0)
	a = m.M
	n = a9
b:
	m.G0 = A + 16
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ap = b + 24
	aQ = m.G0
	B = aQ - 16
	m.G0 = B
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto p
	}
	if u(ad) < 1044816030 {
		h = d(1)
		goto c
	}
	be = Fn11982(m, c, d(0))
	a = m.M
	h = be
c:
	m.G0 = B + 16
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aS = m.G0
	C = aS - 16
	m.G0 = C
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto q
	}
	if u(ae) < 1044816030 {
		o = d(1)
		goto d
	}
	bj = Fn11982(m, e, d(0))
	a = m.M
	o = bj
d:
	m.G0 = C + 16
	aD = base.F64_div(d(2), base.F64_add(base.F64_mul(base.F64_mul(aB, h), o), base.F64_add(base.F64_mul(aC, n), d(1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = base.F64_mul(aD, base.F64_sub(base.F64_mul(aB, n), base.F64_mul(base.F64_mul(aC, h), o)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bz = *J(p.Add(a, u(ap)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = bz
	aV = m.G0
	E = aV - 16
	m.G0 = E
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto r
	}
	if u(af) < 1045430272 {
		t = e
		goto e
	}
	bo = Fn11985(m, e, d(0), 0)
	a = m.M
	t = bo
e:
	m.G0 = E + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = base.F64_mul(t, base.F64_mul(h, aD))
	bA = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = bA
	H = b + 32
	ar = b + 40
	ag = aU + aq<<4
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(ag+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = bC
	bt = *D(p.Add(a, u(ar)))
	Y = *D(p.Add(a, u(b)))
	Z = *D(p.Add(a, v(u(b))+8))
	bu = *D(p.Add(a, u(H)))
	ah = ag + -16
	aj = aq
	am = bt
	an = bu
	K = ah
	ai = aj
	F = am
	G = an
s:
	if ai < 1 {
		goto t
	}
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8)))
	ah = K + -16
	aj = ai + -1
	am = base.F64_add(base.F64_mul(Z, G), base.F64_add(base.F64_mul(Y, F), bw))
	an = base.F64_add(base.F64_mul(base.F64_neg(Z), F), base.F64_add(bv, base.F64_mul(Y, G)))
	K = ah
	ai = aj
	F = am
	G = an
	goto s
j:
	return
l:
	if !(u(aa) < 2146435072) {
		s = base.F64_sub(r, r)
		goto a
	}
	aL = Fn11984(m, r, x)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	N = *D(p.Add(a, u(x)))
	switch aL & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aY = Fn11985(m, N, L, 1)
	a = m.M
	s = aY
	goto a
w:
	a1 = Fn11982(m, N, L)
	a = m.M
	s = base.F64_neg(a1)
	goto a
v:
	a0 = Fn11985(m, N, L, 1)
	a = m.M
	s = base.F64_neg(a0)
	goto a
u:
	aZ = Fn11982(m, N, L)
	a = m.M
	s = aZ
	goto a
m:
	if !(u(ab) < 2146435072) {
		O = base.F64_sub(w, w)
		goto g
	}
	aN = Fn11984(m, w, y)
	a = m.M
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	a6 = Fn11988(m, a4, a5, aN&1)
	a = m.M
	O = a6
	goto g
h:
	P = al
	goto k
n:
	if 1071382527 < u(q) {
		goto x
	}
	if 1044381696 <= u(q) {
		f = k
		z = -1
		goto f
	}
	al = k
	goto h
f:
	ak = base.F64_mul(f, f)
	g = base.F64_mul(ak, ak)
	ax = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ay = base.F64_mul(ak, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(q) {
		goto y
	}
	P = base.F64_sub(f, base.F64_mul(f, base.F64_add(ax, ay)))
	goto k
x:
	l = base.F64_abs(k)
	if 1072889855 < u(q) {
		goto z
	}
	if 1072037887 < u(q) {
		goto A
	}
	f = base.F64_div(base.F64_add(base.F64_add(l, l), d(-1)), base.F64_add(l, d(2)))
	z = 0
	goto f
z:
	if 1073971199 < u(q) {
		goto B
	}
	f = base.F64_div(base.F64_add(l, d(-1.5)), base.F64_add(base.F64_mul(l, d(1.5)), d(1)))
	z = 2
	goto f
A:
	f = base.F64_div(base.F64_add(l, d(-1)), base.F64_add(l, d(1)))
	z = 1
	goto f
B:
	f = base.F64_div(d(-1), l)
	z = 3
	goto f
y:
	ao = z << 3
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 9826080, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 9826112, 8)))
	az = base.F64_sub(a7, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(ax, ay)), a8), f))
	if aE < 0 {
		goto C
	}
	aA = az
D:
	al = aA
	goto h
C:
	aA = base.F64_neg(az)
	goto D
o:
	if !(u(ac) < 2146435072) {
		n = base.F64_sub(c, c)
		goto b
	}
	aP = Fn11984(m, c, A)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	R = *D(p.Add(a, u(A)))
	switch aP & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	ba = Fn11985(m, R, Q, 1)
	a = m.M
	n = ba
	goto b
G:
	bd = Fn11982(m, R, Q)
	a = m.M
	n = base.F64_neg(bd)
	goto b
F:
	bc = Fn11985(m, R, Q, 1)
	a = m.M
	n = base.F64_neg(bc)
	goto b
E:
	bb = Fn11982(m, R, Q)
	a = m.M
	n = bb
	goto b
p:
	if !(u(ad) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	aR = Fn11984(m, c, B)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	T = *D(p.Add(a, u(B)))
	switch aR & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	bf = Fn11982(m, T, S)
	a = m.M
	h = bf
	goto c
J:
	bi = Fn11985(m, T, S, 1)
	a = m.M
	h = bi
	goto c
I:
	bh = Fn11982(m, T, S)
	a = m.M
	h = base.F64_neg(bh)
	goto c
H:
	bg = Fn11985(m, T, S, 1)
	a = m.M
	h = base.F64_neg(bg)
	goto c
q:
	if !(u(ae) < 2146435072) {
		o = base.F64_sub(e, e)
		goto d
	}
	aT = Fn11984(m, e, C)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	V = *D(p.Add(a, u(C)))
	switch aT & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	bk = Fn11982(m, V, U)
	a = m.M
	o = bk
	goto d
M:
	bn = Fn11985(m, V, U, 1)
	a = m.M
	o = bn
	goto d
L:
	bm = Fn11982(m, V, U)
	a = m.M
	o = base.F64_neg(bm)
	goto d
K:
	bl = Fn11985(m, V, U, 1)
	a = m.M
	o = base.F64_neg(bl)
	goto d
r:
	if !(u(af) < 2146435072) {
		t = base.F64_sub(e, e)
		goto e
	}
	aW = Fn11984(m, e, E)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	X = *D(p.Add(a, u(E)))
	switch aW & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bp = Fn11985(m, X, W, 1)
	a = m.M
	t = bp
	goto e
P:
	bs = Fn11982(m, X, W)
	a = m.M
	t = base.F64_neg(bs)
	goto e
O:
	br = Fn11985(m, X, W, 1)
	a = m.M
	t = base.F64_neg(br)
	goto e
N:
	bq = Fn11982(m, X, W)
	a = m.M
	t = bq
	goto e
Q:
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	by = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = by
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bx
	m.G0 = b + 48
	return
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_add(base.F64_mul(Y, F), base.F64_mul(Z, G))
	*D(p.Add(a, u(H))) = base.F64_sub(base.F64_mul(Y, G), base.F64_mul(Z, F))
	goto Q
}
func Fn43631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, X, c, g, Y, t, Z, aa, ab, ac, ad, ae, h, af, w, ag i
	var x, ah, ai, y, z, aj, ak, al, d, k, A, C, D, l, n, E i
	var F, o, G, H, K, q, r, L, N, s, O, P, am, Q, R, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, S, e, ay i
	var T, V, W, az j
	_, _ = aa, ay
	f = 0
	X = m.G0
	c = X - 1024
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 1))) = b(f)
	if l3 == f {
		goto c
	}
	g = l0 + 844
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Y&15 != 0 {
		goto f
	}
	t = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if Z == t {
		goto c
	}
f:
	aa = Fn9547(m, g, 0)
	a = m.M
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	if ab != 0 {
		goto g
	}
	e = -2
b:
	if l3 == 0 {
		goto h
	}
	ay = Fn9550(m, l0+844)
	a = m.M
h:
	m.G0 = c + 1024
	return e
g:
	if l2 == 0 {
		goto i
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	ad = Fn43604(m, c+512, l2, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto d
	}
i:
	h = l0 + 1080
	Fn52072(m, h, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	T = *J(p.Add(a, v(u(l0))+1080))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1128, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = Fn52073(m, h, c, 512)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if u(ah) < 2 {
		goto e
	}
	y = w
	z = x
	V = T
j:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	ak = Fn43604(m, l1, c, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto d
	}
	if l2 != 0 {
		goto k
	}
	Q = w
	R = x
	W = T
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 8))) = base.I64_extend_i32_s(R + base.I32_wrap_i64(W) - Q)
	an = *I(p.Add(a, v(u(l0))+1128))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, v(u(l0))+1080))
	aq = *I(p.Add(a, v(u(l0))+1108))
	*J(p.Add(a, v(u(l1))+512)) = base.I64_extend_i32_s(ao + ap - aq)
	e = 0
	goto b
d:
	e = -1
	goto b
a:
	return 0
e:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 4)))
	if ax != 0 {
		goto m
	}
	S = -1
n:
	e = S
	goto b
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	*I(p.Add(a, v(u(l1))+540)) = ar + 1
	az = *J(p.Add(a, v(u(l0))+1080))
	as = *I(p.Add(a, v(u(l0))+1108))
	at = *I(p.Add(a, v(u(l0))+1128))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = Fn52073(m, h, c, 512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 2 <= u(av) {
		y = as
		z = au
		V = az
		goto j
	}
	goto e
k:
	d = c + 512
	k = 0
	A = i(*B(p.Add(a, u(l1))))
	if A == k {
		o = k
		goto p
	}
	C = 0
	D = A
	l = l1
q:
	if D&255 == 47 {
		goto r
	}
	n = C
s:
	E = l + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 0 {
		C = n
		D = F
		l = E
		goto q
	}
	o = n
p:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if G == 0 {
		s = k
		goto t
	}
	H = 0
	K = G
	q = d
u:
	if K&255 == 47 {
		goto v
	}
	r = H
w:
	L = q + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if N != 0 {
		H = r
		K = N
		q = L
		goto u
	}
	s = r
t:
	if o != 0 {
		goto x
	}
	O = 0
y:
	if s != 0 {
		goto z
	}
	P = 0
A:
	am = Fn9471(m, l1+O, d+P)
	a = m.M
	if am != 0 {
		goto o
	}
	Q = y
	R = z
	W = V
	goto l
r:
	n = l
	goto s
v:
	r = q
	goto w
x:
	O = o - l1 + 1
	goto y
z:
	P = s - d + 1
	goto A
m:
	S = -2
	goto n
}
func Fn43725(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, c, g, r, s, t, w, x, y, k, l, n, o, d, z i
	var A, C, D, E, F, G, K i
	var e, L, N, O j
	_ = s
	f = 0
	q = m.G0
	c = q - 208
	m.G0 = c
	g = l0 + 1776
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	if r == f {
		k = f
		goto b
	}
	s = Fn52094(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1908, 4)))
	x = Fn52215(m, w, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = x
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = e
	l = c + 14
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = e
	*J(p.Add(a, v(u(c))+48)) = e
	*J(p.Add(a, v(u(c))+24)) = e
	*H(p.Add(a, v(u(c))+12)) = h(n)
	base.MemoryFill(m, c+72, i(0), i(56))
	base.MemoryFill(m, c+152, i(0), i(52))
	o = c + 40
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+64)) = d
	*I(p.Add(a, v(u(c))+68)) = -1
	*B(p.Add(a, v(u(c))+60)) = b(d)
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+51)) = d
	*B(p.Add(a, v(u(c))+55)) = b(d)
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+27)) = d
	*B(p.Add(a, v(u(c))+31)) = b(d)
	*I(p.Add(a, v(u(c))+16)) = d
	base.MemoryCopy(m, g, c+72, i(132))
	z = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1908, 4))) = z
	A = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1912, 4))) = A
	C = i(*B(p.Add(a, v(u(c))+60)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1916, 1))) = b(C)
	L = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1917, 8))) = L
	D = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1933)), 0, 4))) = D
	N = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1925, 8))) = N
	O = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1937, 8))) = O
	E = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1945, 4))) = E
	F = i(*B(p.Add(a, u(l))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1951)), 0, 1))) = b(F)
	G = i(*H(p.Add(a, v(u(c))+12)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1949, 2))) = h(G)
	K = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1952, 4))) = K
	m.G0 = c + 208
	return k
a:
	return 0
}
func Fn43765(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var o, c, k, b, q, r, s, t, g, h, w, x, y, l, z, A i
	var e, C, D, E, F, G, J, K, f, L, N, O, P, Q, R, d i
	var n, S, T, U, V, W, X i
	var Y, Z j
	_, _ = T, W
	o = m.G0
	c = o - 96
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn43999(m, c+12, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	Fn44004(m, b, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 4)))
	g = s<<1 + t
	h = 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 400, 4)))
	if u(w) <= u(h) {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	y = *I(p.Add(a, v(u(k))+124))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(l)>>3))), 0, 1))))
	if i(u(z)>>(uint(l&7)%32))&1 != 0 {
		n = g
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A+l<<2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 168, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2&1 == 0 {
		goto d
	}
	if E != 245 {
		goto d
	}
	Y = Fn11023(m, e, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = base.I32_wrap_i64(Y)
b:
	n = d + g
g:
	g = n
	h = h + 1
	goto e
a:
	V = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn43819(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
c:
	return 0
f:
	*I(p.Add(a, u(b))) = 11000608
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = b + 68
	Fn43817(m, c+92)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn43818(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = c + 96
	return g
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	f = l1 + (J - K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	switch L + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
	default:
		d = 0
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = R
	goto b
j:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	d = P | Q<<16
	goto b
i:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	d = O
	goto b
h:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	d = N
	goto b
}
func Fn44285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, o, q, c, x, r, d, y, z, A, C, D, E, F, G, K i
	var s, g, L, k, N, l, O, t, n, P, w, Q, R i
	var e, S, T, U, V j
	_ = F
	f = 0
	e = 0
	o = m.G0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 2))) = h(f)
	*J(p.Add(a, v(u(l0))+424)) = e
	*I(p.Add(a, v(u(l0))+416)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = f
	*J(p.Add(a, v(u(l0))+448)) = e
	*I(p.Add(a, v(u(l0))+352)) = 11147672
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1672, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+376)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = e
	*J(p.Add(a, v(u(l0))+360)) = e
	*J(p.Add(a, v(u(l0))+392)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = e
	if S == e {
		goto b
	}
	q = 39
c:
	*I(p.Add(a, v(u(l0))+408)) = q
	base.MemoryFill(m, l0+472, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4))) = 0
	*J(p.Add(a, v(u(l0))+508)) = 9223372034707292159
	c = l0 + 352
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 340, 4)))
	T = *J(p.Add(a, v(u(l1))+1672))
	if T == 0 {
		goto d
	}
	r = 39
e:
	d = Fn44193(m, l0, 11002840, l1, l2, l3, x, l4, r, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11002828
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11002684
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = 11002808
	z = *I(p.Add(a, v(u(d))+40))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 344, 4)))
	Fn44284(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	t = 0
	n = *I(p.Add(a, v(u(d))+40))
	if n == t {
		w = t
		goto g
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	w = P
g:
	Q = *I(p.Add(a, v(u(d))+204))
	R = w & base.B2i32(Q != 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))) = b(R)
	return d
b:
	q = 31
	goto c
a:
	K = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147672
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	if s == 0 {
		goto h
	}
	Fn9058(m, s)
	a = m.M
	*I(p.Add(a, v(u(c))+164)) = 0
h:
	g = *I(p.Add(a, v(u(c))+144))
	if g == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+148)) = g
	L = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, g, L-g)
	a = m.M
i:
	k = *I(p.Add(a, v(u(c))+132))
	if k == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+136)) = k
	N = *I(p.Add(a, v(u(c))+140))
	Fn9018(m, k, N-k)
	a = m.M
j:
	l = *I(p.Add(a, v(u(c))+120))
	if l == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+124)) = l
	O = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, l, O-l)
	a = m.M
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
d:
	r = 31
	goto e
f:
	E = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	F = Fn44199(m, d, 11002840)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn44360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, g, e, q, r, k, s, t, l, w, f, x, y, z, n i
	var A, C, D i
	var d, E j
	c = 0
	o = m.G0
	g = 16
	e = o - g
	m.G0 = e
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = d
	*I(p.Add(a, v(u(l0))+64)) = c
	*J(p.Add(a, v(u(l0))+40)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = c
	*I(p.Add(a, v(u(l0))+136)) = c
	*J(p.Add(a, v(u(l0))+128)) = 8589934595
	*I(p.Add(a, v(u(l0))+116)) = c
	q = 1
	*B(p.Add(a, v(u(l0))+112)) = b(q)
	*I(p.Add(a, v(u(l0))+108)) = c
	*J(p.Add(a, v(u(l0))+84)) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	*I(p.Add(a, v(u(l0))+148)) = l0 + 88
	*I(p.Add(a, v(u(l0))+144)) = l0 + 40
	*I(p.Add(a, u(l0))) = 11002996
	*I(p.Add(a, v(u(l0))+104)) = 11003044
	*I(p.Add(a, v(u(l0))+56)) = 35
	r = 128
	*H(p.Add(a, v(u(l0))+80)) = h(r)
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*I(p.Add(a, v(u(l0))+120)) = k
	*I(p.Add(a, v(u(l0))+60)) = k
	s = Fn44934(m, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(s)
	l = Fn44936(m, l1, e+15, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = l
	f = Fn52206(m, l, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	Fn44933(m, l1, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+108)) = f
	C = 1
	*B(p.Add(a, v(u(l0))+112)) = b(C)
b:
	*I(p.Add(a, v(u(l0))+96)) = f
	D = *I(p.Add(a, v(u(l0))+144))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 42, 1))) = b(base.B2i32(f != 0))
	m.G0 = e + 16
	return l0
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 11011844
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if n == 0 {
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	if A != 1 {
		goto d
	}
	Fn9058(m, n)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+108)) = 0
c:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return 0
}
func Fn44644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, C, t, D, d, w, e, f, x, E, g, y, b, h, j, k i
	var F, c, l, G, q, n, H, J, K, L, N, o, r, z, A, B i
	if l1 == 0 {
		goto e
	}
	s = Fn44645(m, l0+8, l1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = s
	if t == 0 {
		d = s
		goto g
	}
	Fn9058(m, t)
	a = m.M
	D = *I(p.Add(a, u(l0)))
	d = D
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	w = l1 << 2
	if w == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), w)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = base.I32_popcnt(l1)
	if 1 < u(x) {
		goto i
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	y = *I(p.Add(a, u(e)))
	if y == 0 {
		goto a
	}
	b = y
	h = e
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(x) {
		goto k
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto l
	}
	o = b
	r = j
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if z != 0 {
		b = z
		h = o
		j = r
		goto j
	}
a:
	return
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = 0
	*I(p.Add(a, u(l0))) = B
	if A == B {
		goto m
	}
	Fn9058(m, A)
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
	E = base.I32_rem_u_s(f, l1)
	g = E
	goto b
k:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	F = base.I32_rem_u_s(k, l1)
	c = F
	goto c
l:
	l = d + c<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if G == 0 {
		*I(p.Add(a, u(l))) = h
		o = b
		r = c
		goto d
	}
	q = b
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if n == 0 {
		goto o
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if H == J {
		q = n
		goto n
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = n
	K = *I(p.Add(a, u(l)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(q))) = L
	N = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = b
	o = h
	r = j
	goto d
}
func Fn45004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, o, b, q, r, s, t, g, h, w, x, y, z, A, B, k i
	var d, l, e, C, D, E, n, F, f, G, H, K, L, N, O, P i
	var Q, R, T, U i
	var V, W j
	_ = D
	c = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 23988100, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < q {
		goto d
	}
	g = l1
e:
	h = 0
	w = Fn52325(m, r, g, h, b+20, b+28, b+24, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto f
	}
	d = 1
b:
	l = *I(p.Add(a, v(u(b))+24))
	if l == 0 {
		goto g
	}
	Fn9058(m, l)
	a = m.M
g:
	e = *I(p.Add(a, v(u(b))+20))
	if e != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	f = l0 + 4
i:
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = V
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = G
c:
	m.G0 = b + 32
	return
j:
	R = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < R {
		goto c
	}
	T = *I(p.Add(a, v(u(b))+8))
	U = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
	goto c
a:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < O {
		goto k
	}
	P = *I(p.Add(a, v(u(b))+8))
	Q = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, P, Q&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return
d:
	g = s
	goto e
f:
	y = *I(p.Add(a, v(u(b))+20))
	if y == 0 {
		d = 2
		goto b
	}
	z = *I(p.Add(a, v(u(b))+24))
	A = Fn7962(m, l2, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto l
	}
	k = 0
m:
	d = k
	goto b
l:
	k = 4
	goto m
n:
	H = *I(p.Add(a, v(u(b))+8))
	K = *I(p.Add(a, v(u(b))+12))
	Fn20482(m, n, H, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
h:
	C = *I(p.Add(a, v(u(b))+28))
	D = Fn43963(m, b+8, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9058(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	n = l0 + 4
	F = i(*S(p.Add(a, v(u(b))+19)))
	if F < 0 {
		goto n
	}
	f = n
	goto i
}
func Fn45036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O i
	var P, Q, R, T j
	_ = g
	c = m.G0
	b = c - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = 0
	d = Fn4485(m, b+16, 32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn2549(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < L {
		goto b
	}
	N = *I(p.Add(a, v(u(b))+48))
	O = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, N, O&2147483647)
	a = m.M
b:
	m.G0 = b + 64
	return
e:
	F = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	if t != 0 {
		goto d
	}
	T = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = T
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = K
	goto b
a:
	B = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+48))
	E = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, D, E&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
c:
	g = Fn43963(m, b+48, b+16, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if k < 0 {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = l
	P = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, u(b))) = P
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	goto e
h:
	n = *I(p.Add(a, v(u(b))+48))
	o = *I(p.Add(a, v(u(b))+52))
	Fn20482(m, b, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
j:
	x = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto k
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn45238(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, o, d, z, A, c, h, B, C, q, r, D, E, F, G i
	var H, e, K, L, N, O, P, Q, R, T, g, V, s, W, t, X i
	var Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, w, k, x, l, n i
	var ai i
	var aj j
	_, _, _ = Q, V, X
	y = m.G0
	b = y - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o != 0 {
		goto b
	}
	d = Fn45244(m, b+20, l0+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = A
	h = 1
d:
	if c != d+4 {
		goto e
	}
	B = *I(p.Add(a, v(u(b))+8))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if C < 0 {
		goto f
	}
	q = b + 8
g:
	r = 0
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(14844664), 4)))))
	m.T0[D].(func(*base.Module, i, i, i))(m, 1236, q, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, G, H&2147483647)
	a = m.M
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15219(m, d, K)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn15219(m, d, L)
	a = m.M
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, v(u(e))+16))
	P = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, O, P&2147483647)
	a = m.M
i:
	Fn9018(m, e, 28)
	a = m.M
b:
	m.G0 = b + 32
	return base.B2i32(o != 0)
c:
	return 0
j:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto k
	}
	k = w
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if x != 0 {
		k = x
		goto l
	}
	c = k
	h = 0
	goto d
a:
	Z = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aa {
		goto m
	}
	ab = *I(p.Add(a, v(u(b))+8))
	ac = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
m:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f == 0 {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn15219(m, d, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn15219(m, d, ae)
	a = m.M
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < af {
		goto o
	}
	ag = *I(p.Add(a, v(u(f))+16))
	ah = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
o:
	Fn9018(m, f, 28)
	a = m.M
n:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
e:
	if h&1 != 0 {
		goto p
	}
	Q = Fn7953(m, b+8, 1555618, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	V = base.B2i32(g < 0)
	if g < 0 {
		goto q
	}
	s = c + 16
r:
	W = *I(p.Add(a, v(u(c))+20))
	if g < 0 {
		goto s
	}
	t = g
t:
	X = Fn7953(m, b+8, s, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
f:
	q = B
	goto g
q:
	s = T
	goto r
s:
	t = W
	goto t
k:
	l = c
u:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if base.B2i32(l == ai) == 0 {
		l = n
		goto u
	}
	c = n
	h = 0
	goto d
}
func Fn45451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aq, c, ar, as, t, w, at, x, y, k, V, W, au, z, A, av i
	var C, D, l, X, Y, aw, ax, ay, d, az, aA, Z, aa, E, F, ab i
	var ac, G, K, ad, L, N, O, ae, af, f, e, n, ag, P, ah, ai i
	var aj, ak, Q, o, al, g, R, q, S, am, an, T, ao, r, s, aB i
	var aC, U, aD, aE, aF, aG, aH i
	var ap, aI j
	_, _ = aC, aF
	aq = m.G0
	c = Fn45448(m, l0, l1, l6)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(as)
	*I(p.Add(a, u(c))) = 11016868
	ap = 0
	*J(p.Add(a, v(u(c))+48)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = ap
	t = Fn9478(m, l2)
	a = m.M
	w = Fn52206(m, t+1, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = w
	if w == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+52)) = t
	x = l2
	y = t
	k = w
i:
	if y == 0 {
		goto j
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(V)
	W = 1
	if V != 0 {
		x = x + W
		y = y + -1
		k = k + W
		goto i
	}
e:
	z = Fn9478(m, l3)
	a = m.M
	A = Fn52206(m, z+1, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = A
	if A == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+60)) = z
	C = l3
	D = z
	l = A
k:
	if D == 0 {
		goto l
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		C = C + Y
		D = D + -1
		l = l + Y
		goto k
	}
f:
	ax = *I(p.Add(a, v(u(c))+52))
	ay = *I(p.Add(a, v(u(c))+60))
	d = Fn52206(m, ax+ay+2, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+64)) = d
	if d == 0 {
		goto m
	}
	if (l2^d)&3 == 0 {
		goto n
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	g = d
	R = l2
	q = aA
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	if q&255 != 0 {
		goto o
	}
	s = g
h:
	aB = 46
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(aB)
	aC = Fn9465(m, s+1, l3)
	a = m.M
m:
	*I(p.Add(a, v(u(c))+72)) = l5
	*I(p.Add(a, v(u(c))+68)) = l4
	U = Fn9012(m, 12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 1))) = b(aH)
	*I(p.Add(a, u(U))) = 11017028
	*I(p.Add(a, v(u(c))+76)) = U
	return c
d:
	return 0
b:
	aE = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = aq
	aF = Fn45449(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto d
j:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(au)
	goto e
l:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aw)
	goto f
c:
	s = r
	goto h
n:
	if l2&3 == 0 {
		f = d
		e = l2
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Z)
	if Z != 0 {
		goto p
	}
	s = d
	goto h
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ag = -2139062144
	if (16843008-n|n)&ag != ag {
		g = f
		R = e
		q = n
		goto g
	}
	P = f
	ah = e
	ai = n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ai
	aj = 4
	ak = P + aj
	Q = ah + aj
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	al = -2139062144
	if (16843008-o|o)&al == al {
		P = ak
		ah = Q
		ai = o
		goto q
	}
	g = ak
	R = Q
	q = o
	goto g
p:
	aa = 1
	E = d + aa
	F = l2 + aa
	if F&3 == 0 {
		f = E
		e = F
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ab)
	if ab == 0 {
		r = E
		goto c
	}
	ac = 2
	G = d + ac
	K = l2 + ac
	if K&3 == 0 {
		f = G
		e = K
		goto a
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ad)
	if ad == 0 {
		r = G
		goto c
	}
	L = 3
	N = d + L
	O = l2 + L
	if O&L == 0 {
		f = N
		e = O
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(ae)
	if ae == 0 {
		r = N
		goto c
	}
	af = 4
	f = d + af
	e = l2 + af
	goto a
o:
	S = R + 1
	am = g
r:
	an = 1
	T = am + an
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(ao)
	if ao != 0 {
		S = S + an
		am = T
		goto r
	}
	r = T
	goto c
}
func Fn49479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, n, b, Y, Z, o, aa, ab, ac, q, r, ad, s, t, w, ae i
	var af, ag, x, y, ah, z, A, C, ai, aj, ak, D, E, al, F, G i
	var am, an, ao, ap, aq, ar, as, at, K, au, L, c, av, N, aw, ax i
	var ay, az, O, aA, d, aB, P, aC, Q, aD, aE, f, R, e, aF, S i
	var aG, g, k, aH, aI, T, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, V, W, l j
	_, _, _, _, _ = Y, am, ao, aq, as
	X = m.G0
	n = 16
	b = X - n
	m.G0 = b
	Y = Fn48773(m, l0+n, l2, 406314)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	o = 263498
	aa = Fn17637(m, l2, o)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ac = *I(p.Add(a, u(l2)))
	if aa != ab+ac*48 {
		goto c
	}
	t = 1
d:
	if t != 0 {
		goto e
	}
	aP = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(aP)
e:
	*J(p.Add(a, v(u(b))+8)) = 0
	w = 407144
	ae = Fn17637(m, l2, w)
	a = m.M
	af = *I(p.Add(a, v(u(l2))+16))
	ag = *I(p.Add(a, u(l2)))
	if ae != af+ag*48 {
		goto f
	}
	A = 1
g:
	if A != 0 {
		goto h
	}
	aR = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(aR)
h:
	*J(p.Add(a, v(u(b))+8)) = 0
	C = 407129
	ai = Fn17637(m, l2, C)
	a = m.M
	aj = *I(p.Add(a, v(u(l2))+16))
	ak = *I(p.Add(a, u(l2)))
	if ai != aj+ak*48 {
		goto i
	}
	G = 1
j:
	if G != 0 {
		goto k
	}
	aT = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = u(aT)
k:
	am = Fn48773(m, l0+48, l2, 399502)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn48773(m, l0+60, l2, 404175)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn48773(m, l0+72, l2, 404823)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn48773(m, l0+84, l2, 404539)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 110997
	au = m.G0
	L = 32
	c = au - L
	m.G0 = c
	av = Fn9478(m, K)
	a = m.M
	N = c + 24
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = V
	*I(p.Add(a, u(N))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	aw = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 2))) = h(aw)
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(av)
	Fn17639(m, c+4, l2, c+8)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+4))
	m.G0 = c + L
	ay = *I(p.Add(a, v(u(l2))+16))
	az = *I(p.Add(a, u(l2)))
	if ax == ay+az*48 {
		goto b
	}
	O = 110997
	aA = m.G0
	d = aA - 32
	m.G0 = d
	aB = Fn9478(m, O)
	a = m.M
	P = d + 16
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = W
	*I(p.Add(a, u(P))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = W
	aC = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))) = h(aC)
	*J(p.Add(a, u(d))) = base.I64_extend_i32_u(aB)
	Fn17639(m, d+28, l2, d)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aD = *I(p.Add(a, v(u(l2))+16))
	aE = *I(p.Add(a, u(l2)))
	if Q == aD+aE*48 {
		goto l
	}
	e = Q + 24
m:
	m.G0 = d + 32
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if aF != 4 {
		goto b
	}
	S = *I(p.Add(a, u(e)))
	if S == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(e))+16))
	g = aG
	k = S*24 + -24
n:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 160, 4)))
	T = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 48, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i) i)(m, T, l1, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	if k != 0 {
		g = g + 24
		k = k + -24
		goto n
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
c:
	q = 1
	r = Fn25611(m, l2, o)
	a = m.M
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 23, 1))))
	if ad&q == 0 {
		s = q
		goto o
	}
	aO = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = aO
	s = 0
o:
	t = s
	goto d
f:
	x = 1
	y = Fn25611(m, l2, w)
	a = m.M
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 23, 1))))
	if ah&x == 0 {
		z = x
		goto p
	}
	aQ = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = aQ
	z = 0
p:
	A = z
	goto g
i:
	D = 1
	E = Fn25611(m, l2, C)
	a = m.M
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 23, 1))))
	if al&D == 0 {
		F = D
		goto q
	}
	aS = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = aS
	F = 0
q:
	G = F
	goto j
l:
	f = m.G1
	R = f + 400
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+416)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 8))) = l
	e = R
	goto m
}
func Fn50547(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, x, y, b, z, h, k, A, l, n, B, o, C, D, E i
	var e, F, G, g, H, q, r, K, s, L, N, O, f, P, Q, R i
	var T, U, V, W, t, X, Y, Z, aa, ab, ac, ad, ae, af, w i
	var ag, ah, ai, aj, ak, al, am, an j
	_, _, _ = C, L, W
	d = m.G0
	c = Fn52206(m, 136, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 11082732
	b = Fn48790(m, c, 11082140, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+32)) = 11081984
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11081748
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ag
	h = 48
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = ah
	k = 56
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 11021644
	l = 64
	n = Fn48791(m, b+l, l0+l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 76
	C = Fn48792(m, b+o, l0+o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	g = b + 60
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 11021644
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(b))+88)) = H
	q = 96
	r = Fn48791(m, b+q, l0+q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	s = 108
	L = Fn48792(m, b+s, l0+s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = af
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = an
f:
	if c != 0 {
		goto i
	}
	w = 0
j:
	return w
e:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
b:
	ae = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto d
a:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	W = 11082140
	t = *I(p.Add(a, base.MemoryEA(m, 11082140, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t+-24)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, 11082140, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 4))) = Y
	Z = *I(p.Add(a, u(b)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-20)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, 11082140, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aa)), 0, 4))) = ab
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, ad)
	a = m.M
k:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
g:
	E = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if e == 0 {
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46564(m, n, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46564(m, n, G)
	a = m.M
	Fn46582(m, e+16)
	a = m.M
	Fn9018(m, e, 40)
	a = m.M
l:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
c:
	R = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11021644
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn46572(m, b+76, T)
	a = m.M
	U = *I(p.Add(a, v(u(g))+8))
	Fn46564(m, b+64, U)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
h:
	O = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if f == 0 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46564(m, r, P)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46564(m, r, Q)
	a = m.M
	Fn46582(m, f+16)
	a = m.M
	Fn9018(m, f, 40)
	a = m.M
m:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
i:
	w = c + 32
	goto j
}
func Fn51952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, O, P, Q, d, R, e, s, k, f, T, U, t, V, g i
	var c, W, h, X, w, Y, x, l, n, o, y, z, A, C, D, q i
	var E, r, Z, F, G, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, H, ap, aq, ar, K i
	var L, as j
	_, _, _, _ = U, X, am, ap
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	if O == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn18321(m, b+8, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	s = *I(p.Add(a, v(u(l2))+84))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if k == f {
		r = k
		goto b
	}
	T = *I(p.Add(a, u(d)))
	U = base.B2i32(e < 0)
	if e < 0 {
		goto f
	}
	t = d
g:
	V = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto h
	}
	g = e
i:
	c = k
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	X = base.B2i32(h < 0)
	if h < 0 {
		goto k
	}
	w = h
l:
	if w != g {
		goto m
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h < 0 {
		goto n
	}
	x = c
o:
	l = 0
	if g == l {
		q = l
		goto c
	}
	n = x
	o = t
	y = g
p:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if z != A {
		goto q
	}
	C = 1
	D = y + -1
	if D != 0 {
		n = n + C
		o = o + C
		y = D
		goto p
	}
	q = l
c:
	if q == 0 {
		r = c
		goto b
	}
m:
	E = c + 12
	if E != f {
		c = E
		goto j
	}
	r = f
b:
	if -1 < e {
		goto r
	}
	Z = *I(p.Add(a, u(d)))
	Fn9058(m, Z)
	a = m.M
r:
	if r != f {
		K = 0
		goto s
	}
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(F))+4)) = 115
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = L
	*I(p.Add(a, v(u(b))+8)) = l0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ab = *I(p.Add(a, v(u(l1))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 4)))
	ad = Fn51948(m, l0, l2, aa, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	if ad != 0 {
		H = 1
		goto t
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
	ah = *I(p.Add(a, v(u(l1))+24))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aj = Fn18583(m, l0, ag, ai, af, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	H = aj
t:
	ap = Fn18578(m, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = G
	K = H
s:
	m.G0 = b + 32
	return K
a:
	return 0
f:
	t = T
	goto g
h:
	g = V
	goto i
k:
	w = W
	goto l
n:
	x = Y
	goto o
q:
	q = z - A
	goto c
d:
	al = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn18578(m, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = G
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
}
func Fn53183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294980884
	d = 13588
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = O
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[15]))), 0, 4)))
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
func Fn53653(m *base.Module, l0 int32) {
	a := m.M
	var C, D, E, F, G, H, w, x, y, j, l, c, d, n, J, o i
	var q, K, r, L, z, s, A, t, N, O, P, f, g, h, e, Q i
	var R i
	_ = E
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9020, 4)))
	if C == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9024, 4)))
	E = 9016
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	G = *I(p.Add(a, v(u(l0))+220))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	w = *I(p.Add(a, v(u(l0))+v(k[16])))
	if w == 0 {
		goto d
	}
	x = H + -25
	y = i(u(G*F) >> 10)
	if u(x) < u(y) {
		goto e
	}
	j = y
f:
	l = D
	c = w
g:
	if u(j) <= u(l+20) {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(l0))+v(k[16]))) = d
	n = 1
	J = *I(p.Add(a, v(u(l0))+v(k[17])))
	o = J + n
	*I(p.Add(a, v(u(l0))+v(k[17]))) = o
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if 2 <= u(q+-1) {
		goto i
	}
	f = o
	g = d
	h = n
	e = d
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))) = b(h)
	if e != 0 {
		l = f
		c = e
		goto g
	}
d:
	Fn58989(m, 448243, 504031, 1468)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 448233, 504031, 1444)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = x
	goto f
j:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if u(l) <= u(j+20) {
		goto l
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, v(u(l0))+v(k[16]))) = r
	L = *I(p.Add(a, v(u(l0))+v(k[17])))
	z = -1
	s = L + z
	*I(p.Add(a, v(u(l0))+v(k[17]))) = s
	A = 0
	t = i(*B(p.Add(a, v(u(c))+21)))
	if 2 <= u(t+z) {
		goto m
	}
	f = s
	g = c
	h = A
	e = r
	goto b
i:
	if q == 5 {
		f = o
		g = d
		h = n
		e = d
		goto b
	}
	if q == 0 {
		goto k
	}
	Fn58989(m, 1434845, 501420, 538)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	return
m:
	if t == 5 {
		f = s
		g = c
		h = A
		e = r
		goto b
	}
	if t == 0 {
		goto j
	}
	Fn58989(m, 1434845, 501420, 538)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, q, r, d, e, s, f, t, w, x, g, y, h, F i
	var c, z, A, B, C, k, l, G, D, H, K, E, L, N i
	var O, P, Q, R, S, T, U, V j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(b) {
		goto c
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = O
	o = 24
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = P
	q = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = Q
	r = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = R
	l = b + 32
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	E = Fn9036(m, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9706628
	Fn9040(m, E, 9706744, 3542)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = Fn9036(m, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9706648
	Fn9040(m, D, 9706704, 3542)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn54419(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, u(l0)))
	e = b - d
	s = e >> 5
	f = s + 1
	if 134217728 <= u(f) {
		goto f
	}
	t = n - d
	w = t >> 4
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483616 {
		goto i
	}
	g = 134217727
j:
	if 134217728 <= u(g) {
		goto e
	}
	y = g << 5
	h = Fn9055(m, y)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	c = h + e
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
	z = 24
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = T
	A = 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = U
	B = 8
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 8))) = V
	C = c - s<<5
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, C, d, e)
k:
	*I(p.Add(a, v(u(l0))+8)) = h + y
	k = c + 32
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = C
	if d == 0 {
		l = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	l = k
	goto b
g:
	x = w
	goto h
i:
	g = x
	goto j
a:
	return
}
func Fn54766(m *base.Module) int32 {
	a := m.M
	var w, b, L, x, g, N, O, P, h, y, k, Q, R, l, n, e i
	var f, z, A, S, T, B, o, q, r, c, C, D, E, V, W, X i
	var s, t, F, d, Y, Z i
	var G, aa, H, ab, K j
	w = 0
	b = Fn59055(m, w, 512, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	x = b + 16
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
	g = b + 24
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = N
	*I(p.Add(a, u(x))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	P = O + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(P))
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	aa = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(y)+8) <= v(aa) {
		l = y
		n = h
		goto b
	}
	k = Fn59052(m, b, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	e = 0
e:
	f = *I(p.Add(a, v(u(b))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	H = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(z)+16) <= v(H) {
		o = f
		q = f
		r = z
		K = H
		goto f
	}
	A = Fn59052(m, b, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	B = *I(p.Add(a, v(u(b))+20))
	ab = j(*U(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4))))
	o = B
	q = A
	r = T
	K = ab
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = r + 16
	c = q + r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	*I(p.Add(a, v(u(c))+4)) = 23251
	*I(p.Add(a, v(u(c))+8)) = 23252
	C = 23253
	*I(p.Add(a, u(c))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if v(base.I64_extend_i32_u(D)+24) <= v(K) {
		s = o
		t = D
		F = C
		goto g
	}
	E = Fn59052(m, b, 20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	X = *I(p.Add(a, u(c)))
	s = E
	t = W
	F = X
g:
	d = s + t
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 137438953472
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 16
	*I(p.Add(a, u(d))) = c
	Y = m.T0[F].(func(*base.Module, i, i) i)(m, c, 512)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		*I(p.Add(a, u(e))) = d
		*I(p.Add(a, v(u(d))+4)) = Y
		return e
	}
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + 8
	e = n + l
	goto e
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = R
	n = k
	goto b
}
func Fn54768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, n, A, C, D, E, F, G, K, L, N, O, e, f, o i
	var g, P, Q, h, k, l, R, S, T, V, W i
	var X, c, Y, q, r, s, t, w, x, y j
	_, _ = E, G
	z = m.G0
	d = z - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	if A == -1 {
		goto d
	}
	C = i(*B(p.Add(a, v(u(l0))+49)))
	if C&2 != 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(n))+44))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 296, 8)))
	if X != 0 {
		goto b
	}
	E = Fn54762(m, l0, d+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return 10
f:
	Fn58989(m, 295395, 505868, 3228)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1084151, 505868, 3221)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 983195, 505868, 3206)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn54762(m, l0, d+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if c == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = *I(p.Add(a, v(u(l0))+320))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	e = L + O*20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	Y = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(o)+8) <= v(Y) {
		h = o
		k = f
		goto c
	}
	g = Fn59052(m, l2, 8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	l = 0
i:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 2))))
	if R<<8 != 2048 {
		goto f
	}
	q = 56
	r = 65280
	s = 40
	t = 16711680
	w = 24
	x = 4278190080
	y = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c<<(uint(q)%64) | c&r<<(uint(s)%64) | (c&t<<(uint(w)%64) | c&x<<(uint(y)%64)) | (j(v(c)>>(uint(y)%64))&x | j(v(c)>>(uint(w)%64))&t | (j(v(c)>>(uint(s)%64))&r | j(v(c)>>(uint(q)%64))))
	*I(p.Add(a, v(u(e))+8)) = 8
	S = 0
	*B(p.Add(a, v(u(e))+4)) = b(S)
	*I(p.Add(a, u(e))) = l
	goto b
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = h + 8
	l = k + h
	goto i
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = Q
	k = g
	goto c
}
func Fn54924(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, f, b, o, c, q, r, s, t, w, x, y, z, A, C i
	var D, E, F, l, G, H, g, K, L, N, h, O, k, P, e, Q i
	var R, S, T, V, W i
	var X j
	_, _, _, _, _, _, _, _ = q, s, w, z, C, E, P, V
	n = m.G0
	d = n - 160
	m.G0 = d
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if u(f+-1) < 2 {
		goto d
	}
	if f == 5 {
		goto d
	}
	if f == 0 {
		goto e
	}
	b = Fn52838(m, d, 1, 11948)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 688
	*I(p.Add(a, v(u(b))+152)) = 504076
	*I(p.Add(a, u(b))) = 11200404
	c = b + 4
	q = Fn9639(m, c, 1519121, 13)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn8133(m, c, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9639(m, c, 1521510, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(l0))+21)))
	z = Fn8119(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = Fn9639(m, c, 1501708, 17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	V = Fn59017(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = 0
	G = base.AtomicLoad32_8u(m, l0, i(20))
	if G != 0 {
		e = l
		goto c
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	if H != 0 {
		e = l
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if g == 0 {
		goto h
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if K != L {
		goto g
	}
	N = base.AtomicLoad32_8u(m, g, i(32))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	O = *I(p.Add(a, v(u(l0))+80))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(24), 4)))))
	P = base.B2i32(h != k)
	if h != k {
		goto i
	}
	if N != 0 {
		goto f
	}
i:
	if h != k {
		e = 1
		goto c
	}
	X = *J(p.Add(a, v(u(l0))+48))
	e = base.B2i32(X == 0)
c:
	m.G0 = d + 160
	return e
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = d
	E = Fn59017(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, w, x, c, h, l, g, n, y, d, z, A, o, B i
	var q, C, r, D, e, E, F, G, H, K, L, N i
	var O, P, f, Q j
	_ = L
	s = m.G0
	b = s - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 235
	*I(p.Add(a, v(u(b))+16)) = 340505
	O = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = O
	Fn52839(m, l0+72, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	x = *I(p.Add(a, v(u(l0))+48))
	P = *J(p.Add(a, v(u(l0))+40))
	c = x
	f = P
c:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if v(f) < v(Q) {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if u(h) < u(c) {
		goto d
	}
	l = h - c
	if l != 0 {
		g = l
		goto e
	}
	e = 0
b:
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(E))
	F = base.AtomicLoad32_8u(m, l0, i(100))
	if F != 1 {
		goto g
	}
	G = 0
	base.AtomicStore32_8(m, l0, i(100), G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = N + 1
g:
	m.G0 = b + 32
	return e
a:
	return 0
h:
	c = 32
	f = f + 1
	goto c
d:
	*I(p.Add(a, u(b))) = 90691
	r = 1815
	Fn52178(m, r, 0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = r
	goto b
e:
	n = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = w
	*I(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = f
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	if u(g) < u(l4) {
		goto i
	}
	d = l4
j:
	z = Fn54994(m, y, n, b+16, d, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto k
	}
	o = Fn54995(m, n, b+16, d, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto b
	}
k:
	q = m.T0[l1].(func(*base.Module, i, i, i) i)(m, l2, l3, i(u(d)>>3))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == 0 {
		c = d + c
		goto c
	}
	e = q
	goto b
f:
	if 16384 < u(c) {
		goto d
	}
	if c == 16384 {
		goto h
	}
	g = 16384 - c
	goto e
i:
	d = g
	goto j
}
func Fn55166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, l, n, o, c, q, r, s, t, w, x, y, z, A, d i
	var C, D, E, F, G, H, K, L, N, O, e, f, P, Q, R i
	var S, g, T j
	_, _, _ = G, P, Q
	h = m.G0
	b = h - 16
	m.G0 = b
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if l != 1 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+32))
	o = *I(p.Add(a, v(u(l0))+28))
	if n != o {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 486
	*I(p.Add(a, v(u(b))+8)) = 503434
	S = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = S
	c = l1 + 472
	Fn58611(m, c, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if r&12582912 == 4194304 {
		goto c
	}
	Fn58989(m, 853491, 503434, 488)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
e:
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = R + 1
	goto a
f:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if N == -536870912 {
		f = 536870912
		goto g
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if O == -805306368 {
		goto h
	}
	e = 1
i:
	f = e
g:
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(f)))
	goto a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 440, 8)))
	if v(g) <= v(T) {
		goto k
	}
	*J(p.Add(a, v(u(l1))+440)) = g
k:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if w != 0 {
		goto l
	}
	x = 0
	base.AtomicStore32_8(m, l1, i(477), x)
l:
	y = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if z == y {
		goto m
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if A != -268435456 {
		goto f
	}
m:
	d = 536870912
	C = 0
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d)))
	if C < D+d {
		goto n
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto d
n:
	F = base.AtomicLoad32_8u(m, l1, i(476))
	if F != 1 {
		goto a
	}
	G = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l1, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 496, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto e
j:
	return
h:
	e = 536870912
	goto i
}
func Fn55270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, c, r, A, s, B, C, t, w, x, y, D, e, f, E i
	var d, g, h, l, n, o, F, G, K, L, N, q i
	var O j
	_ = G
	z = m.G0
	b = z - 48
	m.G0 = b
	c = l1
	r = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 677
	*I(p.Add(a, v(u(b))+40)) = 517310
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+32)) = O
	s = Fn59087(m, c, A, r, -1, b+32, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn55264(m, l0, c, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	D = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = (D - e) & c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if -1 < E {
		d = y
		goto b
	}
	if x&65535 != 0 {
		goto d
	}
	d = 0
b:
	if u(d) < u(e) {
		goto e
	}
	g = *I(p.Add(a, v(u(f))+34))
	h = *I(p.Add(a, v(u(f))+4))
	l = 24
	n = 65280
	o = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h<<(uint(l)%32) | h&n<<(uint(o)%32) | (i(u(h)>>(uint(o)%32))&n | i(u(h)>>(uint(l)%32)))
	*I(p.Add(a, u(b))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = (e + -1) & c
	*I(p.Add(a, v(u(b))+12)) = g<<(uint(l)%32) | g&n<<(uint(o)%32) | (i(u(g)>>(uint(o)%32))&n | i(u(g)>>(uint(l)%32)))
	F = *I(p.Add(a, k[19]))
	G = Fn9386(m, F, 1557723, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 48
	return
e:
	if d != 0 {
		goto g
	}
	q = 0
h:
	if (e+-1)&q&-5 != 112 {
		c = q
		r = s
		goto c
	}
	goto f
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = (e + -1) & (c + y)
	goto b
i:
	return
g:
	q = f + d
	goto h
}
func Fn55733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, c, H, K, s, l, f, L, n, N, t, d, O, P, Q i
	var w, R, x, y, T, z, g, A, o, e, C, V, W, X, Y, Z i
	var aa, q, h, ab, D, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, r, E, as j
	F = 0
	G = m.G0
	c = G - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(F)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 453, 1))))
	if H != 1 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+264))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = K
	s = c + 40
	l = c + 47
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(f)
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if L != 3 {
		d = n
		goto c
	}
	if n != 0 {
		d = n
		goto c
	}
	N = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	*I(p.Add(a, u(s))) = t
	d = t
c:
	if d == 0 {
		g = f
		goto b
	}
	O = i(*B(p.Add(a, v(u(l1))+452)))
	if O != 0 {
		g = f
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5848, 4)))
	if P != 0 {
		g = f
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6588, 1))))
	if Q&16 != 0 {
		goto d
	}
	w = i(*B(p.Add(a, v(u(d))+v(k[20]))))
	R = i(*B(p.Add(a, v(u(d))+v(k[21]))))
	if R == 0 {
		goto e
	}
	y = w
f:
	*B(p.Add(a, u(l))) = b(y)
	A = 0
g:
	if A == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4))) = 2
	o = l2 + 1
	e = *I(p.Add(a, v(u(c))+40))
	base.MemoryFill(m, o, i(0), i(64))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[22]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = am
	*I(p.Add(a, u(c))) = 14721240
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 6560, 8)))
	*J(p.Add(a, v(u(c))+4)) = an
	C = c + 20
	ao = *J(p.Add(a, v(u(e))+v(k[23])))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 6587, 1))))
	if V < 0 {
		goto h
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[24]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = ap
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[25]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = W
i:
	*J(p.Add(a, v(u(c))+32)) = ao
	aa = m.G0
	q = 16
	h = aa - q
	m.G0 = h
	aq = *J(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+9)), 0, 8))) = ar
	ab = Fn44344(m, l2+17, c+20)
	a = m.M
	r = *J(p.Add(a, v(u(c))+32))
	E = 63
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = (r>>(uint(E)%64)^r)<<1 | j(v(r)>>(uint(E)%64))
	D = ab + q
	ac = Fn66015(m, o+D, h+8)
	a = m.M
	m.G0 = h + q
	if u(ac+D) < 65 {
		goto j
	}
	Fn58989(m, 907717, 512047, 372)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	return
b:
	A = g
	goto g
d:
	T = 1
	*B(p.Add(a, u(l))) = b(T)
	z = *I(p.Add(a, v(u(d))+v(k[26])))
	g = base.B2i32(z != 0) & base.B2i32(z != -2)
	goto b
e:
	x = 1
	if w&x == 0 {
		goto d
	}
	y = x
	goto f
h:
	X = *I(p.Add(a, v(u(e))+v(k[24])))
	Y = *I(p.Add(a, v(u(e))+v(k[27])))
	Fn7948(m, C, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto i
	}
l:
	return
j:
	ai = 1
	*B(p.Add(a, u(l2))) = b(ai)
	*I(p.Add(a, u(c))) = 14721240
	aj = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aj {
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+20))
	al = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ak, al&2147483647)
	a = m.M
	goto a
k:
	ae = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14721240
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < af {
		goto m
	}
	ag = *I(p.Add(a, v(u(c))+20))
	ah = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto l
}
func Fn56002(m *base.Module, l0 int32) {
	a := m.M
	var G, H, j, J, e, d, q, K, f, r, L, k, s, N, c, t i
	var O, g, w, P, l, x, Q, R, n, y, z, S, A, T, C, U i
	var h, D, V, o, E, W, F, X i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	if G == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+572))
	if H == 0 {
		goto b
	}
	j = 0
c:
	J = *I(p.Add(a, v(u(l0))+692))
	e = J + j<<5
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if q == 0 {
		goto e
	}
	Fn57884(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+48)) = 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if f == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	k = r
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn59057(m, f, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s != 0 {
		k = s
		goto h
	}
g:
	*I(p.Add(a, v(u(d))+100)) = 0
f:
	*I(p.Add(a, u(e))) = 0
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if t == 0 {
		goto j
	}
	Fn55925(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	g = *I(p.Add(a, v(u(c))+48))
	if g == 0 {
		goto k
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn59059(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
	l = w
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn59057(m, g, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		l = x
		goto m
	}
l:
	*I(p.Add(a, v(u(c))+48)) = 0
k:
	R = i(*B(p.Add(a, v(u(c))+38)))
	if R != 1 {
		goto n
	}
	n = c + 56
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 140, 4)))
	Fn9058(m, S)
	a = m.M
	*I(p.Add(a, v(u(z))+140)) = y
	A = *I(p.Add(a, u(n)))
	if A == y {
		goto o
	}
	Fn9058(m, A)
	a = m.M
o:
	*I(p.Add(a, u(n))) = 0
	T = 0
	*B(p.Add(a, v(u(c))+38)) = b(T)
n:
	C = *I(p.Add(a, v(u(c))+52))
	if C == 0 {
		goto p
	}
	Fn57884(m, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = 0
p:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if h == 0 {
		goto q
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Fn59059(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if D == 0 {
		goto r
	}
	o = D
s:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, h, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if E != 0 {
		o = E
		goto s
	}
r:
	*I(p.Add(a, v(u(c))+116)) = 0
q:
	*I(p.Add(a, v(u(e))+4)) = 0
i:
	F = j + 1
	X = *I(p.Add(a, v(u(l0))+572))
	if u(F) < u(X) {
		j = F
		goto c
	}
b:
	return
a:
	return
}
func Fn56206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, f, c, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, d, H, J, K, L, N, O, P i
	var Q, R, T, U, e, V, W, X, Y, Z, aa, ab i
	var ac, ad j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+-48)), 0, 4)))
	f = l0 + k
	c = Fn11138(m, b+4, 762230)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, f, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
c:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 128, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, l0, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 120, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn11138(m, b+4, 11171673)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, l0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto e
	}
	R = *I(p.Add(a, u(d)))
	Fn9058(m, R)
	a = m.M
e:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 164, 4)))
	e = m.T0[U].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 60, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(e)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, e, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
b:
	r = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	Fn9058(m, t)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
a:
	return 0
d:
	N = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto g
	}
	P = *I(p.Add(a, u(d)))
	Fn9058(m, P)
	a = m.M
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn56340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, f, c, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, d, H, J, K, L, N, O, P i
	var Q, R, T, U, e, V, W, X, Y, Z, aa, ab i
	var ac, ad j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+-48)), 0, 4)))
	f = l0 + k
	c = Fn11138(m, b+4, 762230)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, f, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
c:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 128, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, l0, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 120, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn11138(m, b+4, 11172076)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, l0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto e
	}
	R = *I(p.Add(a, u(d)))
	Fn9058(m, R)
	a = m.M
e:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 164, 4)))
	e = m.T0[U].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 60, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(e)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, e, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
b:
	r = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	Fn9058(m, t)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
a:
	return 0
d:
	N = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto g
	}
	P = *I(p.Add(a, u(d)))
	Fn9058(m, P)
	a = m.M
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn56629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294979741
	d = 12445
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = O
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[15]))), 0, 4)))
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
func Fn56642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, f, z, g, A, h, d, C, e, D, E, F, k i
	var G, l, K, n, c, L, o, q, r, s, t, N, O, P i
	var Q j
	w = m.G0
	b = w - 16
	m.G0 = b
	if l0 == 0 {
		d = l2
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if x&4 == 0 {
		d = l2
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = y + l2*12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
	if A&4095 != 0 {
		goto e
	}
	h = g & 32767
f:
	d = h
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 156
	*I(p.Add(a, v(u(b))+8)) = 340804
	Q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = Q
	Fn57954(m, l0, l1, d, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = l1 + 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+d<<2+4)), 0, 4)))
	if D&1073741824 == 0 {
		goto g
	}
	if l0 == 0 {
		c = l2
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if E&4 == 0 {
		c = l2
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	k = F + l2*12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 2))))
	if K&4095 != 0 {
		goto h
	}
	n = l & 32767
i:
	c = n
c:
	if c != 0 {
		goto j
	}
	o = 0
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+c<<2+4)), 0, 4)))
	if q&-1342177280 != 0 {
		goto d
	}
	r = q & 268435455
	s = r - o
	t = s + 5
	if 4 < u(t) {
		goto l
	}
	if i(1)<<(uint(t)%32)&25 != 0 {
		goto d
	}
l:
	if u(s) <= 19 {
		goto m
	}
	m.G0 = b + 16
	return r + -20
e:
	h = i(u(g) >> 16)
	goto f
a:
	return 0
m:
	Fn58989(m, 909173, 518164, 65)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1428186, 518164, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1428626, 518164, 62)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = i(u(l) >> 16)
	goto i
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e+c<<2)), 0, 4)))
	o = L & 268435455
	goto k
}
func Fn56905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, o, K, q, r, L, N, O, P, Q, R, S, T, U, V i
	var s, d, t, W, X, Y, g, Z, aa, ab, ac, ad i
	var ae, h, af, l, w, e, c, x, f, y, z, A, B, C, D, E j
	var n, ag, F, G j
	_, _ = P, Z
	H = m.G0
	b = H - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 719
	*I(p.Add(a, v(u(b))+24)) = 505535
	ae = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = ae
	o = Fn54415(m, b+32, b+16, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 98408, 4)))
	Fn52871(m, b+40, L+16, b+63)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	w = 0
	e = 4294967295
	c = 32
	x = j(v(h) >> (uint(c) % 64))
	f = h&e*1048577 + x ^ 1653893711
	y = j(v(f) >> (uint(c) % 64))
	z = j(v(l) >> (uint(c) % 64))
	A = f & e
	B = l & e
	C = A * B
	D = j(v(C)>>(uint(c)%64)) + A*z
	E = D&e + y*B
	*J(p.Add(a, v(u(b))+8)) = w*l + w*f + y*z + j(v(D)>>(uint(c)%64)) + j(v(E)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = E<<(uint(c)%64) | C&e
	U = *I(p.Add(a, v(u(r))+v(k[28])))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	n = *J(p.Add(a, v(u(b))+40))
	ag = *J(p.Add(a, v(u(b))+8))
	F = f - n*ag
	if v(F) < v(n) {
		goto e
	}
	G = n
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(V+base.I32_wrap_i64(F-G)<<2)), 0, 4)))
	if s == 0 {
		g = q
		goto c
	}
	d = s
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if W != base.I32_wrap_i64(h) {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if X != base.I32_wrap_i64(x) {
		goto b
	}
	Y = *I(p.Add(a, u(d)))
	if Y == l0 {
		goto b
	}
	g = 1
c:
	Z = Fn56864(m, o+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, k[29]))
	Fn56866(m, ab+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
	m.G0 = b + 64
	return g
a:
	return 0
d:
	O = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn56864(m, o+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, R+64)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		{
			m.ExcTag = u(O)
			m.ExcVals[0] = v(af)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = 0
	goto f
i:
	g = q
	goto c
b:
	if t != 0 {
		d = t
		goto g
	}
	goto i
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, Q, R, S, t, T, g, w, U, V, W, X, x, d, y i
	var Y, Z, aa, ab, n, ac, o, h, ad, z i
	var q, r, A, f, e, C, l, D, E, F, G, H, K, L, s, ae j
	var N, O j
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if Q != 1 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	z = R
e:
	m.G0 = c + 48
	return z & 1
d:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l2 + 56
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = i(u(S) >> 3)
	t = c + 24
	T = 0
	g = Fn56943(m, t, T)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 98376, 4)))
	Fn52871(m, t, U+16, c+47)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	A = 0
	f = 4294967295
	e = 32
	C = j(v(q) >> (uint(e) % 64))
	l = q&f*1048577 + C ^ 1653893711
	D = j(v(l) >> (uint(e) % 64))
	E = j(v(r) >> (uint(e) % 64))
	F = l & f
	G = r & f
	H = F * G
	K = j(v(H)>>(uint(e)%64)) + F*E
	L = K&f + D*G
	*J(p.Add(a, v(u(c))+8)) = A*r + A*l + D*E + j(v(K)>>(uint(e)%64)) + j(v(L)>>(uint(e)%64))
	*J(p.Add(a, u(c))) = L<<(uint(e)%64) | H&f
	W = *I(p.Add(a, v(u(w))+v(k[30])))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	s = *J(p.Add(a, v(u(c))+24))
	ae = *J(p.Add(a, v(u(c))+8))
	N = l - s*ae
	if v(N) < v(s) {
		goto g
	}
	O = s
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(X+base.I32_wrap_i64(N-O)<<2)), 0, 4)))
	if x == 0 {
		goto b
	}
	d = x
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if Y != base.I32_wrap_i64(q) {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z != base.I32_wrap_i64(C) {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if u(aa) <= u(g) {
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(g)>>3))), 56, 1))))
	if i(1)<<(uint(g&7)%32)&ab == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if n&256 != 0 {
		goto b
	}
	if n&2062 != 2 {
		goto a
	}
	ac = *I(p.Add(a, u(d)))
	if ac != l1 {
		goto a
	}
	o = 1
	if g == o {
		h = o
		goto c
	}
	if n&512 == 0 {
		h = o
		goto c
	}
a:
	if y != 0 {
		d = y
		goto i
	}
b:
	h = 0
c:
	ad = 1
	*B(p.Add(a, u(l0))) = b(ad)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(h)
	z = h
	goto e
f:
	return 0
g:
	O = 0
	goto h
}
func Fn56999(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, l, n, o, q, r, s, t, w, c, x i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, U, W, X, Y i
	var Z, aa, ab, ac j
	_, _, _, _, _, _, _, _, _, _, _, _ = g, q, t, x, C, E, G, K, P, R, T, X
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18411424, 1))))
	if f == d {
		goto c
	}
	g = Fn9391(m, 9330175, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, k[31]))
	Fn59011(m, l0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = Fn9391(m, 9330497, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(184), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = Z
	t = Fn9386(m, l0, 1556667, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *I(p.Add(a, k[32]))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8)))
	ab = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(b))+16)) = ab
	*J(p.Add(a, v(u(b))+24)) = aa
	x = Fn9386(m, l0, 1543516, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, k[32]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 92, 4)))
	switch A {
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
	default:
	}
b:
	T = Fn9389(m, 10, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, k[33]))
	ac = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, W, i(112), 8)))))
	*J(p.Add(a, u(b))) = ac
	X = Fn9386(m, l0, 1556688, b)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
f:
	R = Fn9405(m, 473124, 7, 1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	K = Fn9405(m, 351303, 7, 1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, k[32]))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 88, 1))))
	if O != 0 {
		goto b
	}
	P = Fn9405(m, 412469, 9, 1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	G = Fn9405(m, 481183, 8, 1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	E = Fn9405(m, 467271, 6, 1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	C = Fn9405(m, 346377, 12, 1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn57394(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, l, n, o, e, f, q, r, s, t, w, x, y, z i
	var A, B, C, D, g, d, E, F, G, H, K, L, N, O, P, Q i
	var R, S i
	var T, V j
	_, _, _ = r, C, R
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1703
	*I(p.Add(a, v(u(b))+8)) = 518255
	T = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = T
	Fn52839(m, c+1600, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18416192, 4)))
	e = base.B2i32(l0 == n) | base.B2i32(o != l0)
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, k[34]))
	if f != 0 {
		goto d
	}
	Fn58989(m, 207174, 518255, 1709)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(K))
	L = base.AtomicLoad32_8u(m, c, i(1628))
	if L != 1 {
		goto e
	}
	N = 0
	base.AtomicStore32_8(m, c, i(1628), N)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = S + 1
e:
	m.G0 = b + 16
	return e
g:
	g = 0
	d = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = g
	if d == g {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	H = 0
	*I(p.Add(a, k[35])) = H
	goto b
c:
	t = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(w))
	x = base.AtomicLoad32_8u(m, c, i(1628))
	if x != 1 {
		goto i
	}
	y = 0
	base.AtomicStore32_8(m, c, i(1628), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = D + 1
i:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	*I(p.Add(a, v(u(b))+8)) = f
	r = Fn57139(m, c+2484, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto g
j:
	m.ExcPending = 0
	m.G0 = b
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
	m.ExcPending = 0
	m.G0 = b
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
func Fn57527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981160
	d = 13864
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = O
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[15]))), 0, 4)))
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
func Fn57622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, w, x, y, h, k, z, A, f, C, d, e, l, n, D i
	var o, q, E, F, G, r, H, g i
	var s, K, L, N, O j
	_ = z
	t = m.G0
	c = t - 160
	m.G0 = c
	w = Fn9213(m, l0, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if h != 44 {
		goto f
	}
g:
	g = 1504
d:
	m.G0 = c + 160
	return g
e:
	f = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	switch i(u(C&57344+-8192) >> 13) {
	case 0, 2, 3:
		goto h
	case 1:
		d = 6
		e = f
		goto b
	case 4:
		goto i
	default:
	}
	d = 4
	e = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4000, 4))) = d
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4008, 8))) = s
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if l != 0 {
		goto j
	}
	n = 4096
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4024, 4))) = n
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(l1))+4016)) = K << 9
	if l2 == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14862276, 4)))
	*I(p.Add(a, u(c))) = D
	if l3 != 0 {
		goto l
	}
	o = 335544320
m:
	q = Fn9209(m, l0, o, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != -1 {
		goto n
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4056, 1))) = b(F)
c:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4032, 8))) = L
	N = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4048, 8))) = N
	O = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(l1))+4040)) = O
	*J(p.Add(a, v(u(l1))+4008)) = s
	g = 10
	goto d
a:
	return 0
f:
	if h == 54 {
		goto g
	}
	k = 0
	z = Fn57589(m, l0, 99032, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 1000
	goto d
h:
	d = 5
	e = 1
	goto b
i:
	d = 7
	e = f
	goto b
j:
	n = l
	goto k
n:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4056, 1))) = b(G)
	r = Fn9118(m, q)
	a = m.M
	if r != 0 {
		goto o
	}
p:
	goto c
l:
	o = 67108864
	goto m
o:
	H = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(H+28)), 0, 4))) = r
	goto p
}
func Fn57795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, s, g, P, t, Q, R, h, d, S, w, j, k, c, x, l i
	var y, T, z, A, e, U, V, n, o, q, C, D, E, F, G, r i
	var W, X, Y, f, Z, J, aa, ab, K, ac, L, N, ad i
	if l1 == 0 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch O + -14 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	Fn58989(m, 868954, 506371, 657)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 427846, 506371, 641)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	if l0 == 0 {
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 1))))
	if R&1 != 0 {
		goto a
	}
	h = l0
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	w = i(u(S)>>10) & 1023
	if w == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	c = 0
k:
	x = 0
	if k == x {
		e = x
		goto d
	}
	if c == 0 {
		e = k
		goto d
	}
	l = k
	y = c
l:
	T = Fn9478(m, l)
	a = m.M
	z = l + T + 1
	A = y + -1
	if A != 0 {
		l = z
		y = A
		goto l
	}
	e = z
d:
	U = Fn9478(m, e)
	a = m.M
	if j != U {
		goto e
	}
	V = *I(p.Add(a, v(u(l1))+72))
	n = 0
	if j == n {
		r = n
		goto f
	}
	o = V
	q = e
	C = j
m:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if D != E {
		goto n
	}
	F = 1
	G = C + -1
	if G != 0 {
		o = o + F
		q = q + F
		C = G
		goto m
	}
	r = n
f:
	if r != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = 0
	*I(p.Add(a, v(u(l1))+84)) = c
	*I(p.Add(a, v(u(l1))+80)) = d
	*I(p.Add(a, v(u(l1))+68)) = 96
	W = 1
	*B(p.Add(a, v(u(l1))+64)) = b(W)
	X = *I(p.Add(a, v(u(l1))+28))
	Y = *I(p.Add(a, v(u(d))+64))
	f = Y + c*24
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	J = X&-256 | Z
	*I(p.Add(a, v(u(l1))+28)) = J
	aa = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(l1))+24)) = aa
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 2))))
	K = ab<<8 | J&-16776961
	*I(p.Add(a, v(u(l1))+28)) = K
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(l1))+28)) = K&-520093697 | ac&520093696
	return
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if s == 0 {
		goto a
	}
	g = s
o:
	Fn57795(m, l0, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if t != 0 {
		g = t
		goto o
	}
	goto a
b:
	return
c:
	N = *I(p.Add(a, v(u(h))+8))
	if N != 0 {
		h = N
		goto j
	}
	goto a
e:
	L = c + 1
	if L != w {
		c = L
		goto k
	}
	goto c
n:
	r = D - E
	goto f
}
func Fn58053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, c, w, d, x, Q, e, y, z, A, R, l, S, C, D i
	var f, b, T, V, E, F, G, W, X, Y, Z, aa, ab, n, H, ac i
	var K, ad, ae, af, g, L, o, N, q, r, ag, s, h i
	var k, t, ah j
	_, _, _ = Q, W, Z
	O = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA32(m, 0, 18406848, 18406852)))
	if w == O {
		goto c
	}
	k = *J(p.Add(a, base.MemoryEA32(m, u(l0), 8, 16)))
	d = w
	x = 18406848
e:
	t = *J(p.Add(a, base.MemoryEA32(m, u(d), 16, 24)))
	Q = base.B2i32(v(t) < v(k))
	if v(t) < v(k) {
		goto f
	}
	e = d
g:
	if v(t) < v(k) {
		goto h
	}
	y = 0
i:
	z = *I(p.Add(a, base.MemoryEA32(m, u(d+y), 0, 4)))
	if z != 0 {
		d = z
		x = e
		goto e
	}
	if e == 18406848 {
		goto c
	}
	ah = *J(p.Add(a, base.MemoryEA32(m, u(e), 16, 24)))
	if v(ah) <= v(k) {
		goto j
	}
c:
	A = 10
	R = *I(p.Add(a, base.MemoryEA32(m, u(l3), 44, 48)))
	l = *I(p.Add(a, base.MemoryEA32(m, u(R), 48, 52)))
	S = i(*B(p.Add(a, base.MemoryEA32(m, u(l), 224, 225))))
	if S == 0 {
		h = A
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA32(m, u(l0), 176, 180)))
	D = l0 + 180
	if C == D {
		h = A
		goto a
	}
	f = C
k:
	b = *I(p.Add(a, base.MemoryEA32(m, u(f), 16, 20)))
	T = *I(p.Add(a, base.MemoryEA32(m, u(b), 44, 48)))
	if T != l1 {
		goto l
	}
	V = *I(p.Add(a, v(u(b))+36))
	E = *I(p.Add(a, v(u(b))+20))
	F = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = F
	if V == F {
		goto m
	}
	G = 1
	W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, E, i(164), 4))), base.Ui32(G)))
	X = Fn58035(m, G, b, l0, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, E, i(164), 4))), base.Ui32(i(1))))
	g = X
d:
	if g != 10 {
		h = g
		goto a
	}
l:
	L = *I(p.Add(a, v(u(f))+4))
	if L == 0 {
		goto n
	}
	o = L
o:
	N = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	if N != 0 {
		o = N
		goto o
	}
	s = o
p:
	if s != D {
		f = s
		goto k
	}
j:
	h = 10
a:
	m.G0 = c + 16
	return h
f:
	e = x
	goto g
h:
	y = 4
	goto i
m:
	aa = *I(p.Add(a, base.MemoryEA32(m, u(l), 264, 268)))
	ab = *I(p.Add(a, v(u(b))+32))
	n = 0
	H = Fn54127(m, aa, c+12, ab, n, n, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	K = Fn58035(m, 1, b, l0, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if H == 0 {
		g = K
		goto d
	}
	ae = *I(p.Add(a, v(u(l))+264))
	Fn54131(m, H, ae, c+12, 0)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		g = K
		goto d
	}
b:
	return 0
n:
	q = f
q:
	r = *I(p.Add(a, base.MemoryEA32(m, u(q), 8, 12)))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	if q != ag {
		q = r
		goto q
	}
	s = r
	goto p
}
func Fn58336(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, g, e, c, z, A, C, o, k, q, d, l, f, D, E, r i
	var s, F, G, H, t, w, x, J, K, L, N, O, P, h, Q, R i
	var S, T, U, V, W, X, Y, Z, n i
	var aa j
	_, _, _ = R, U, W
	y = m.G0
	g = y - 160
	m.G0 = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	A = *I(p.Add(a, v(u(e))+4))
	if z == A {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if C == 3 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if o == 0 {
		goto f
	}
	k = o
	q = c + 40
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f != -1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = -1
	D = 0
	*B(p.Add(a, v(u(d))+16)) = b(D)
c:
	w = *I(p.Add(a, v(u(k))+8))
	if w != 0 {
		k = w
		q = l + 8
		goto g
	}
b:
	O = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(l0))+56)) = O
	n = l0
d:
	m.G0 = g + 160
	return n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if P != 0 {
		goto i
	}
	h = Fn52838(m, g+8, 1, 12852)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	R = Fn9639(m, h+4, 209663, 31)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	W = Fn59015(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+44))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 296, 4))) = 11
	n = 0
	goto d
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	K = *I(p.Add(a, v(u(x))+4))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, c, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+36)) = 3
	goto b
h:
	E = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = f
	r = 0
	*B(p.Add(a, v(u(d))+16)) = b(r)
	s = *I(p.Add(a, v(u(d))+12))
	if s == r {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if u(f) <= u(F) {
		t = s
		goto l
	}
k:
	G = Fn57873(m, d, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
l:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, t, E, f)
	goto c
a:
	return 0
i:
	*I(p.Add(a, v(u(l0))+56)) = c
	n = l0
	goto d
j:
	T = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	U = Fn59015(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn58450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, l, G, n, J, o, K, q, L, r, e, N, h, f, s, t i
	var w, O, P, x, Q, R, j, y, S, T, z, k, A, U, d, g i
	var C, D, V, W, X, E, F i
	if l3 == 0 {
		goto c
	}
	c = l3
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	n = G & 67108864
	if n == 0 {
		e = l
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	o = J + l*12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 2))))
	if L&4095 != 0 {
		goto f
	}
	r = q & 32767
g:
	e = r
e:
	if e != 0 {
		goto h
	}
	h = 0
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12+e<<2)), 0, 4)))
	if 0 <= f {
		goto j
	}
	z = -1
k:
	k = z
	A = l0 + h
l:
	if k != -1 {
		d = k
		g = A
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = -1
	U = 0
	*B(p.Add(a, v(u(c))+16)) = b(U)
b:
	F = *I(p.Add(a, v(u(c))+48))
	if F != 0 {
		c = F
		goto d
	}
c:
	return
f:
	r = i(u(q) >> 16)
	goto g
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8+e<<2)), 0, 4)))
	h = N & 268435455
	goto i
a:
	*I(p.Add(a, v(u(c))+20)) = d
	C = 0
	*B(p.Add(a, v(u(c))+16)) = b(C)
	D = *I(p.Add(a, v(u(c))+12))
	if D == C {
		goto m
	}
	V = *I(p.Add(a, v(u(c))+32))
	if u(d) <= u(V) {
		E = D
		goto n
	}
m:
	W = Fn57873(m, c, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto o
	}
	E = W
n:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, E, g, d)
	goto b
j:
	if f&536870912 != 0 {
		goto p
	}
	s = 0
	if f&268435456 != 0 {
		d = s
		g = s
		goto a
	}
	t = 0
	w = f&268435455 - h
	switch w + 5 {
	case 0:
		d = t
		g = t
		goto a
	default:
		z = w
		goto k
	case 3:
	}
p:
	if n == 0 {
		x = e
		goto q
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+e<<1)), 0, 2))))
	x = P
q:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+x*12)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if j == 0 {
		y = 0
		d = y
		g = y
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = T
	A = S
	goto l
o:
	return
}
func Fn58557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, l, z, P, Q, R, T, U, V, W, X i
	var Y, Z, c, A, C, aa, D, E, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq j
	_, _, _, _ = Q, aa, ab, ai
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 12884914864
	d = 12976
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = an
	*I(p.Add(a, u(b))) = 1060156
	N = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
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
	D = b + 16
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
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(b))+16))
	am = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, al, am&2147483647)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[15]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ah = i(m.ExcTag)
	aq = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	P = Fn9478(m, z)
	a = m.M
	Q = Fn7953(m, b+16, z, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		X = *I(p.Add(a, v(u(b))+20))
		Y = *I(p.Add(a, v(u(b))+16))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = Z
		A = X
		C = Y
		goto f
	}
	T = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, v(u(b))+16))
	W = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, V, W&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto d
k:
	ad = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ae {
		goto r
	}
	af = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, af, ag&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ap)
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
func Fn58746(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, f i
	var g, k, l, n, o, q, r, s, t, w, x, y, z, A, C, D j
	var E, h, e, F, G, H, J j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = base.I64_extend_i32_u(c) & 255
	if c < 0 {
		goto b
	}
	d = 1
	e = g
a:
	f = b + d
	*I(p.Add(a, u(l0))) = f
	F = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	G = j(*B(p.Add(a, v(u(f))+2)))
	H = j(*B(p.Add(a, v(u(f))+1)))
	J = j(*B(p.Add(a, u(f))))
	*I(p.Add(a, u(l0))) = f + 4
	return F | (H<<16 | J<<24 | G<<8) | e<<32
b:
	if !(4294967231 < u(c)) {
		k = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = 2
		e = g<<8&16128 | k
		goto a
	}
	if !(4294967263 < u(c)) {
		l = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		n = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		d = 3
		e = l<<8 | g<<16&2031616 | n
		goto a
	}
	if 4294967279 < u(c) {
		goto c
	}
	o = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	q = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	r = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	h = o<<16 | g<<24&251658240 | q<<8 | r
d:
	d = 4
	e = h
	goto a
c:
	if !(4294967287 < u(c)) {
		s = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		t = j(*B(p.Add(a, v(u(b))+1)))
		w = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		x = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		d = 5
		e = s<<16 | t<<24 | w<<8 | x
		goto a
	}
	if !(4294967291 < u(c)) {
		y = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = 2
		e = g<<8 | y | 4294966272
		goto a
	}
	if !(4294967293 < u(c)) {
		z = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		A = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		d = 3
		e = g<<16 | z<<8 | A | 4294836224
		goto a
	}
	C = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	D = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	E = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	h = C<<16 | D<<8 | E | 4278190080
	goto d
}
func Fn59068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, n, d, e, o, f, q, g, r, s, h, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, k, N, O i
	var P, Q, R, T, U, V, W, X i
	var Y, Z, aa j
	_, _, _, _, _, _ = w, A, D, F, U, W
	l = m.G0
	c = l - 160
	m.G0 = c
	b = Fn15194(m, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	d = 8
	e = b + d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = o + -12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = e + q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = r&-75 | d
	s = *I(p.Add(a, u(f)))
	h = e + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, v(u(h))+4)) = t | 512
d:
	w = Fn58500(m, b+8, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	Fn15195(m, l0, b+12, c+159)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9686584
	P = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(b))+8)) = P
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < Q {
		goto e
	}
	R = *I(p.Add(a, v(u(b))+44))
	T = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, R, T&2147483647)
	a = m.M
e:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	U = Fn8423(m, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8075(m, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	m.G0 = c + 160
	return
b:
	C = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
c:
	z = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn15197(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto b
g:
	m.G0 = c
	D = Fn9042(m, i(Z))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9646(m, l0, 457011)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
h:
	H = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		{
			m.ExcTag = u(H)
			m.ExcVals[0] = v(aa)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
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
func Fn59236(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, W, c, X, Y, g, Z, aa, ab, ac, ad, s, ae, af, ag, k i
	var ah, t, ai, d, l, f, F, aj, G, n, ak, J, al, w, K, L i
	var N, am, x, o, y, O, z, e, an, P, Q, A, C, R, q, ao i
	var S, U, V, ap, aq, ar, as, at, au, av, aw, ax, ay, az, D, aA i
	var aB, E i
	var aC j
	_, _, _ = af, ay, aA
	r = 0
	W = m.G0
	c = W - 176
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if r < Y {
		E = r
		goto c
	}
	g = l0 + 56
	Fn59214(m, l0, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if aa == 123 {
		goto h
	}
	Fn59216(m, l0, 66308)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	E = r
c:
	m.G0 = c + 176
	return E
b:
	return 0
h:
	ac = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 2))) = h(ac)
	*I(p.Add(a, v(u(c))+112)) = 11515044
i:
	Fn59214(m, l0, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if s == 125 {
		goto j
	}
	if s != -1 {
		goto k
	}
	Fn59216(m, l0, 66308)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = 0
d:
	aA = Fn60353(m, c+112)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	E = D
	goto c
a:
	ax = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn60353(m, c+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
j:
	k = i(*T(p.Add(a, v(u(c))+116)))
	if k&17 != 0 {
		t = 0
		goto e
	}
	if k&2 == 0 {
		goto l
	}
	t = c + 118
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	if k < 0 {
		goto m
	}
	d = k >> 5
n:
	l = t
	f = d
o:
	if -1 < f {
		goto p
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if F != 0 {
		G = f
		n = F
		goto f
	}
q:
	J = 1
r:
	if J == 0 {
		goto s
	}
	if u(d) < 100 {
		goto t
	}
s:
	Fn59216(m, l0, 66308)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	goto d
k:
	af = Fn60361(m, c+112, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto i
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	t = ah
	goto e
t:
	w = c + 112
	K = 0
	L = 100
	if c != 0 {
		goto u
	}
g:
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = Fn60176(m, 0, c, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if au < 1 {
		goto v
	}
	Fn59216(m, l0, 66308)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
v:
	Fn59214(m, l0, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = ar
	goto d
m:
	d = ai
	goto n
w:
	J = 0
	goto r
f:
	if 127 < u(n&65535) {
		goto x
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>3)&8188)), 11477312, 4)))
	if i(u(ak)>>(uint(n)%32))&1 != 0 {
		l = l + 2
		f = G
		goto o
	}
x:
	goto w
p:
	if f == 0 {
		goto q
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	G = f + -1
	n = aj
	goto f
u:
	N = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	x = i(*T(p.Add(a, v(u(w))+4)))
	if x < N {
		goto y
	}
	o = x >> 5
z:
	if K < o {
		goto A
	}
	y = o
B:
	O = o - y
	if d < O {
		goto C
	}
	z = O
D:
	if d < 0 {
		goto E
	}
	e = z
F:
	if L < e {
		goto G
	}
	if e < 1 {
		goto H
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if x&2 != 0 {
		goto I
	}
	P = an
J:
	Q = 1
	A = c
	C = P + y<<(uint(Q)%32)
	R = z + Q
K:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if 127 < u(q) {
		goto L
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>3)&8188)), 11477312, 4)))
	if i(u(ao)>>(uint(q)%32))&1 != 0 {
		S = q
		goto M
	}
L:
	S = 0
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(S)
	U = 1
	V = R + -1
	if U < V {
		A = A + U
		C = C + 2
		R = V
		goto K
	}
H:
	if e < 0 {
		goto g
	}
G:
	if L <= e {
		goto N
	}
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(ap)
N:
	goto g
y:
	o = am
	goto z
A:
	y = K
	goto B
C:
	z = d
	goto D
E:
	e = N
	goto F
I:
	P = c + 118
	goto J
}
func Fn60467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, N, O, P, y, Q, c, z, A, g, e, h, R, C, j, S i
	var D, d, k, f, l, E, n, F, T, G, o, w, q, x, H, U i
	var r, J, s, V, K, L, W, X i
	_, _ = O, W
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 52, 4))) = t
	N = *I(p.Add(a, u(l5)))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(t)
	if l3 < 1 {
		goto l
	}
	O = Fn59301(m, l5, l2, l3, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	y = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if y < Q {
		r = l4
		goto a
	}
	c = l2 + l3
	if l1 < 1 {
		k = l2
		goto d
	}
	z = l0 + l1
	A = l2 + l3
	g = l0
	e = l2
e:
	h = g + 1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if R == 47 {
		goto m
	}
	if u(h) < u(z) {
		g = h
		goto e
	}
m:
	if u(c) <= u(e) {
		d = e
		goto f
	}
	C = A - e
	j = e
n:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if S == 47 {
		goto o
	}
	D = C + -1
	if D != 0 {
		C = D
		j = j + 1
		goto n
	}
	d = A
f:
	if u(z) <= u(h) {
		k = d
		goto d
	}
	if u(d) < u(c) {
		g = h
		e = d
		goto e
	}
	k = d
d:
	if u(c) <= u(k) {
		r = l4
		goto a
	}
	f = k
	l = l4
p:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if E == 0 {
		s = l
		goto b
	}
	if u(c) <= u(f) {
		o = f
		goto g
	}
	n = f
	F = c - f
q:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if T == 47 {
		goto r
	}
	G = F + -1
	if G != 0 {
		n = n + 1
		F = G
		goto q
	}
	o = c
g:
	w = E
	q = l
s:
	x = w & 255
	if x == 0 {
		goto h
	}
	if x == 47 {
		goto h
	}
	H = q + 1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	w = U
	q = H
	goto s
i:
	W = Fn59301(m, l5, K, L, l6)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	return
b:
	V = Fn9478(m, s)
	a = m.M
	K = s
	L = V
	goto i
j:
	K = 0
	L = J
	goto i
a:
	if r != 0 {
		s = r
		goto b
	}
	J = y
	goto j
l:
	if l4 == 0 {
		J = t
		goto j
	}
	s = l4
	goto b
c:
	return
o:
	d = j + 1
	goto f
k:
	r = q + base.B2i32(w&255 == 47)
	goto a
r:
	o = n + 1
	goto g
h:
	if u(o) < u(c) {
		f = o
		l = q + base.B2i32(x == 47)
		goto p
	}
	goto k
	goto k
}
func Fn61546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, b, o, c, q, r, s, t, h, w, x, d, y, z, A i
	var j, B, C, e, D, E, l, F, G, H, J, K, f i
	_, _ = s, J
	g = 0
	n = m.G0
	b = n - 112
	m.G0 = b
	o = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+544)), 0, 4)))
	if c == g {
		f = g
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18695420, 4)))
	if r == q {
		f = g
		goto a
	}
	s = 1408
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	h = t & -4
	w = h | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(w))
	x = *I(p.Add(a, k[36]))
	if u(l1) <= u(x) {
		goto d
	}
	*I(p.Add(a, k[36])) = l1
d:
	d = *I(p.Add(a, k[37]))
	if u(d) < u(l1) {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3828, 4)))
	base.MemoryCopy(m, y, l0, l1)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3832, 4))) = l1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3836, 4))) = z
	A = h + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(A))
	f = 0
a:
	m.G0 = b + 112
	return f
e:
	j = l1 - d + 18
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = j
	B = Fn9423(m, b+105, 6, 497770, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = B
	*I(p.Add(a, v(u(b))+4)) = 469515
	*I(p.Add(a, u(b))) = 10
	*I(p.Add(a, v(u(b))+12)) = b + 105
	e = Fn9423(m, b+32, 64, 172940, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if u(d) < u(e) {
		goto b
	}
	if e == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3828, 4)))
	base.MemoryCopy(m, E, b+32, e)
g:
	if d == e {
		goto b
	}
	l = d - e
	if l == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3828, 4)))
	base.MemoryCopy(m, F+e, l0, l)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3832, 4))) = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3836, 4))) = G
	H = h + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(H))
	J = 0
	K = *I(p.Add(a, k[38]))
	*I(p.Add(a, k[38])) = K + 1
	f = j
	goto a
c:
	return 0
}
func Fn61636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, l, af, ag, ah, ai, aj, ak, al, b, N, n, am, an, o, ao i
	var ap, aq, ar, as, at, O, c, P, q, au, av, r, aw, ax, ay, az i
	var aA, aB, Q, d, R, s, aC, aD, t, aE, aF, aG, aH, aI, aJ, S i
	var e, T, w, aK, aL, x, aM, aN, aO, aP, aQ, aR, V, f, W, y i
	var aS, aT, z, aU, aV, aW, aX, aY, aZ, X, A, J, K, Y, a0, Z i
	var aa, L, g, a1, B, a2, a3, C, a4, a5, a6, a7, a8, a9, ab, ba i
	var D, h, E, bb, bc, F, bd, be, bf, bg, bh, bi, ac, j, ad, G i
	var bj, bk, H, bl, bm, bn, bo, bp, bq i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = am, an, ao, ap, ar, au, av, aw, ax, az, aC, aD, aE, aF, aH, aK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aP, aS, aT, aU, aV, aX, a2, a3, a4, a5, a7, bb, bc
	_, _, _, _, _, _, _, _ = bd, be, bg, bj, bk, bl, bm, bo
	ae = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	ag = *I(p.Add(a, k[39]))
	ah = *I(p.Add(a, k[40]))
	ai = *I(p.Add(a, k[41]))
	aj = *I(p.Add(a, k[42]))
	ak = *I(p.Add(a, k[43]))
	al = *I(p.Add(a, k[44]))
	b = 18648192
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if N == ae {
	} else {
		Fn9058(m, N)
		a = m.M
		n = 1
		base.AtomicStore32_8(m, b, i(192), n)
		am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(n)))
		an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(n)))
		o = 896 * l
		ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(o)))
		ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(o)))
		aq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(n)))
		if aq != 0 {
		} else {
			ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		as = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(o)))
		if u(o) <= u(as) {
		} else {
			at = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(at))
		}
	}
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(O))
	c = 18648448
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if P == O {
	} else {
		Fn9058(m, P)
		a = m.M
		q = 1
		base.AtomicStore32_8(m, c, i(192), q)
		au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(q)))
		av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(q)))
		r = 32 * (al * l)
		aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(r)))
		ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(r)))
		ay = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(q)))
		if ay != 0 {
		} else {
			az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		aA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(r)))
		if u(r) <= u(aA) {
		} else {
			aB = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(aB))
		}
	}
	Q = 0
	*I(p.Add(a, v(u(l1))+80)) = Q
	d = 18648704
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if R == Q {
	} else {
		Fn9058(m, R)
		a = m.M
		s = 1
		base.AtomicStore32_8(m, d, i(192), s)
		aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(s)))
		aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(s)))
		t = 32 * (ak * l)
		aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(t)))
		aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(t)))
		aG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(s)))
		if aG != 0 {
		} else {
			aH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		aI = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(t)))
		if u(t) <= u(aI) {
		} else {
			aJ = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(aJ))
		}
	}
	S = 0
	*I(p.Add(a, v(u(l1))+84)) = S
	e = 18648960
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if T == S {
	} else {
		Fn9058(m, T)
		a = m.M
		w = 1
		base.AtomicStore32_8(m, e, i(192), w)
		aK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(200), 4))), base.Ui32(w)))
		aL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(212), 4))), base.Ui32(w)))
		x = 216 * (aj * l)
		aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(208), 4))), base.Ui32(x)))
		aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(220), 4))), base.Ui32(x)))
		aO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(w)))
		if aO != 0 {
		} else {
			aP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(i(1))))
		}
		aQ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), base.Ui32(x)))
		if u(x) <= u(aQ) {
		} else {
			aR = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(aR))
		}
	}
	V = 0
	*I(p.Add(a, v(u(l1))+88)) = V
	f = 18649216
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if W == V {
	} else {
		Fn9058(m, W)
		a = m.M
		y = 1
		base.AtomicStore32_8(m, f, i(192), y)
		aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(y)))
		aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(y)))
		z = 88 * (ai * l)
		aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(z)))
		aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(z)))
		aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(y)))
		if aW != 0 {
		} else {
			aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
		}
		aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(z)))
		if u(z) <= u(aY) {
		} else {
			aZ = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(aZ))
		}
	}
	X = 0
	*I(p.Add(a, v(u(l1))+92)) = X
	if ag != 0 {
		A = ah * l
	} else {
		A = X
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if J == 0 {
		D = J
	} else {
		if A == 0 {
			D = J
		} else {
			K = 0
			Y = A
			for {
				a0 = *I(p.Add(a, v(u(l1))+96))
				Z = a0 + K
				aa = Z + 4
				L = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
				if L == 0 {
				} else {
					g = 18649472
					a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
					if L == 0 {
					} else {
						Fn9058(m, L)
						a = m.M
						B = 1
						base.AtomicStore32_8(m, g, i(192), B)
						a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(200), 4))), base.Ui32(B)))
						a3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(212), 4))), base.Ui32(B)))
						C = 32 * a1
						a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(208), 4))), base.Ui32(C)))
						a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(220), 4))), base.Ui32(C)))
						a6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(B)))
						if a6 != 0 {
						} else {
							a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(i(1))))
						}
						a8 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), base.Ui32(C)))
						if u(C) <= u(a8) {
						} else {
							a9 = 0
							atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), u(a9))
						}
					}
					*I(p.Add(a, u(aa))) = 0
				}
				ab = Y + -1
				if ab != 0 {
					K = K + 8
					Y = ab
					continue
				}
				break
				break
			}
			ba = *I(p.Add(a, v(u(l1))+96))
			D = ba
		}
	}
	h = 18649472
	if D == 0 {
	} else {
		Fn9058(m, D)
		a = m.M
		E = 1
		base.AtomicStore32_8(m, h, i(192), E)
		bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(E)))
		bc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(E)))
		F = 8 * A
		bd = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(F)))
		be = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(F)))
		bf = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(E)))
		if bf != 0 {
		} else {
			bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
		}
		bh = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(F)))
		if u(F) <= u(bh) {
		} else {
			bi = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(bi))
		}
	}
	ac = 0
	*I(p.Add(a, v(u(l1))+96)) = ac
	j = 18649728
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if ad == ac {
	} else {
		Fn9058(m, ad)
		a = m.M
		G = 1
		base.AtomicStore32_8(m, j, i(192), G)
		bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(200), 4))), base.Ui32(G)))
		bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(212), 4))), base.Ui32(G)))
		H = 36 * (af * l)
		bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(208), 4))), base.Ui32(H)))
		bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(220), 4))), base.Ui32(H)))
		bn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(G)))
		if bn != 0 {
		} else {
			bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(i(1))))
		}
		bp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), base.Ui32(H)))
		if u(H) <= u(bp) {
		} else {
			bq = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), u(bq))
		}
	}
	*I(p.Add(a, v(u(l1))+100)) = 0
	return
}
func Fn61638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, l, af, ag, ah, ai, aj, ak, al, b, N, n, am, an, o, ao i
	var ap, aq, ar, as, at, O, c, P, q, au, av, r, aw, ax, ay, az i
	var aA, aB, Q, d, R, s, aC, aD, t, aE, aF, aG, aH, aI, aJ, S i
	var e, T, w, aK, aL, x, aM, aN, aO, aP, aQ, aR, V, f, W, y i
	var aS, aT, z, aU, aV, aW, aX, aY, aZ, X, A, J, K, Y, a0, Z i
	var aa, L, g, a1, B, a2, a3, C, a4, a5, a6, a7, a8, a9, ab, ba i
	var D, h, E, bb, bc, F, bd, be, bf, bg, bh, bi, ac, j, ad, G i
	var bj, bk, H, bl, bm, bn, bo, bp, bq i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = am, an, ao, ap, ar, au, av, aw, ax, az, aC, aD, aE, aF, aH, aK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aP, aS, aT, aU, aV, aX, a2, a3, a4, a5, a7, bb, bc
	_, _, _, _, _, _, _, _ = bd, be, bg, bj, bk, bl, bm, bo
	ae = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	ag = *I(p.Add(a, k[39]))
	ah = *I(p.Add(a, k[40]))
	ai = *I(p.Add(a, k[41]))
	aj = *I(p.Add(a, k[42]))
	ak = *I(p.Add(a, k[43]))
	al = *I(p.Add(a, k[44]))
	b = 18651008
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if N == ae {
	} else {
		Fn9058(m, N)
		a = m.M
		n = 1
		base.AtomicStore32_8(m, b, i(192), n)
		am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(n)))
		an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(n)))
		o = 768 * l
		ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(o)))
		ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(o)))
		aq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(n)))
		if aq != 0 {
		} else {
			ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		as = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(o)))
		if u(o) <= u(as) {
		} else {
			at = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(at))
		}
	}
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(O))
	c = 18651264
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if P == O {
	} else {
		Fn9058(m, P)
		a = m.M
		q = 1
		base.AtomicStore32_8(m, c, i(192), q)
		au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(q)))
		av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(q)))
		r = 32 * (al * l)
		aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(r)))
		ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(r)))
		ay = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(q)))
		if ay != 0 {
		} else {
			az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		aA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(r)))
		if u(r) <= u(aA) {
		} else {
			aB = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(aB))
		}
	}
	Q = 0
	*I(p.Add(a, v(u(l1))+80)) = Q
	d = 18651520
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if R == Q {
	} else {
		Fn9058(m, R)
		a = m.M
		s = 1
		base.AtomicStore32_8(m, d, i(192), s)
		aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(s)))
		aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(s)))
		t = 32 * (ak * l)
		aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(t)))
		aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(t)))
		aG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(s)))
		if aG != 0 {
		} else {
			aH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		aI = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(t)))
		if u(t) <= u(aI) {
		} else {
			aJ = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(aJ))
		}
	}
	S = 0
	*I(p.Add(a, v(u(l1))+84)) = S
	e = 18651776
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if T == S {
	} else {
		Fn9058(m, T)
		a = m.M
		w = 1
		base.AtomicStore32_8(m, e, i(192), w)
		aK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(200), 4))), base.Ui32(w)))
		aL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(212), 4))), base.Ui32(w)))
		x = 216 * (aj * l)
		aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(208), 4))), base.Ui32(x)))
		aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(220), 4))), base.Ui32(x)))
		aO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(w)))
		if aO != 0 {
		} else {
			aP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(i(1))))
		}
		aQ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), base.Ui32(x)))
		if u(x) <= u(aQ) {
		} else {
			aR = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(aR))
		}
	}
	V = 0
	*I(p.Add(a, v(u(l1))+88)) = V
	f = 18652032
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if W == V {
	} else {
		Fn9058(m, W)
		a = m.M
		y = 1
		base.AtomicStore32_8(m, f, i(192), y)
		aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(y)))
		aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(y)))
		z = 88 * (ai * l)
		aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(z)))
		aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(z)))
		aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(y)))
		if aW != 0 {
		} else {
			aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
		}
		aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(z)))
		if u(z) <= u(aY) {
		} else {
			aZ = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(aZ))
		}
	}
	X = 0
	*I(p.Add(a, v(u(l1))+92)) = X
	if ag != 0 {
		A = ah * l
	} else {
		A = X
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if J == 0 {
		D = J
	} else {
		if A == 0 {
			D = J
		} else {
			K = 0
			Y = A
			for {
				a0 = *I(p.Add(a, v(u(l1))+96))
				Z = a0 + K
				aa = Z + 4
				L = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
				if L == 0 {
				} else {
					g = 18652288
					a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
					if L == 0 {
					} else {
						Fn9058(m, L)
						a = m.M
						B = 1
						base.AtomicStore32_8(m, g, i(192), B)
						a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(200), 4))), base.Ui32(B)))
						a3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(212), 4))), base.Ui32(B)))
						C = 32 * a1
						a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(208), 4))), base.Ui32(C)))
						a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(220), 4))), base.Ui32(C)))
						a6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(B)))
						if a6 != 0 {
						} else {
							a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(i(1))))
						}
						a8 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), base.Ui32(C)))
						if u(C) <= u(a8) {
						} else {
							a9 = 0
							atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), u(a9))
						}
					}
					*I(p.Add(a, u(aa))) = 0
				}
				ab = Y + -1
				if ab != 0 {
					K = K + 8
					Y = ab
					continue
				}
				break
				break
			}
			ba = *I(p.Add(a, v(u(l1))+96))
			D = ba
		}
	}
	h = 18652288
	if D == 0 {
	} else {
		Fn9058(m, D)
		a = m.M
		E = 1
		base.AtomicStore32_8(m, h, i(192), E)
		bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(E)))
		bc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(E)))
		F = 8 * A
		bd = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(F)))
		be = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(F)))
		bf = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(E)))
		if bf != 0 {
		} else {
			bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
		}
		bh = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(F)))
		if u(F) <= u(bh) {
		} else {
			bi = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(bi))
		}
	}
	ac = 0
	*I(p.Add(a, v(u(l1))+96)) = ac
	j = 18652544
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if ad == ac {
	} else {
		Fn9058(m, ad)
		a = m.M
		G = 1
		base.AtomicStore32_8(m, j, i(192), G)
		bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(200), 4))), base.Ui32(G)))
		bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(212), 4))), base.Ui32(G)))
		H = 36 * (af * l)
		bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(208), 4))), base.Ui32(H)))
		bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(220), 4))), base.Ui32(H)))
		bn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(G)))
		if bn != 0 {
		} else {
			bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(i(1))))
		}
		bp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), base.Ui32(H)))
		if u(H) <= u(bp) {
		} else {
			bq = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), u(bq))
		}
	}
	*I(p.Add(a, v(u(l1))+100)) = 0
	return
}
func Fn61642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, l, af, ag, ah, ai, aj, ak, al, b, N, n, am, an, o, ao i
	var ap, aq, ar, as, at, O, c, P, q, au, av, r, aw, ax, ay, az i
	var aA, aB, Q, d, R, s, aC, aD, t, aE, aF, aG, aH, aI, aJ, S i
	var e, T, w, aK, aL, x, aM, aN, aO, aP, aQ, aR, V, f, W, y i
	var aS, aT, z, aU, aV, aW, aX, aY, aZ, X, A, J, K, Y, a0, Z i
	var aa, L, g, a1, B, a2, a3, C, a4, a5, a6, a7, a8, a9, ab, ba i
	var D, h, E, bb, bc, F, bd, be, bf, bg, bh, bi, ac, j, ad, G i
	var bj, bk, H, bl, bm, bn, bo, bp, bq i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = am, an, ao, ap, ar, au, av, aw, ax, az, aC, aD, aE, aF, aH, aK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aP, aS, aT, aU, aV, aX, a2, a3, a4, a5, a7, bb, bc
	_, _, _, _, _, _, _, _ = bd, be, bg, bj, bk, bl, bm, bo
	ae = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	ag = *I(p.Add(a, k[39]))
	ah = *I(p.Add(a, k[40]))
	ai = *I(p.Add(a, k[41]))
	aj = *I(p.Add(a, k[42]))
	ak = *I(p.Add(a, k[43]))
	al = *I(p.Add(a, k[44]))
	b = 18657152
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if N == ae {
	} else {
		Fn9058(m, N)
		a = m.M
		n = 1
		base.AtomicStore32_8(m, b, i(192), n)
		am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(n)))
		an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(n)))
		o = 576 * l
		ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(o)))
		ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(o)))
		aq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(n)))
		if aq != 0 {
		} else {
			ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		as = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(o)))
		if u(o) <= u(as) {
		} else {
			at = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(at))
		}
	}
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(O))
	c = 18657408
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if P == O {
	} else {
		Fn9058(m, P)
		a = m.M
		q = 1
		base.AtomicStore32_8(m, c, i(192), q)
		au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(q)))
		av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(q)))
		r = 32 * (al * l)
		aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(r)))
		ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(r)))
		ay = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(q)))
		if ay != 0 {
		} else {
			az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		aA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(r)))
		if u(r) <= u(aA) {
		} else {
			aB = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(aB))
		}
	}
	Q = 0
	*I(p.Add(a, v(u(l1))+80)) = Q
	d = 18657664
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if R == Q {
	} else {
		Fn9058(m, R)
		a = m.M
		s = 1
		base.AtomicStore32_8(m, d, i(192), s)
		aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(s)))
		aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(s)))
		t = 32 * (ak * l)
		aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(t)))
		aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(t)))
		aG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(s)))
		if aG != 0 {
		} else {
			aH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		aI = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(t)))
		if u(t) <= u(aI) {
		} else {
			aJ = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(aJ))
		}
	}
	S = 0
	*I(p.Add(a, v(u(l1))+84)) = S
	e = 18657920
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if T == S {
	} else {
		Fn9058(m, T)
		a = m.M
		w = 1
		base.AtomicStore32_8(m, e, i(192), w)
		aK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(200), 4))), base.Ui32(w)))
		aL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(212), 4))), base.Ui32(w)))
		x = 216 * (aj * l)
		aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(208), 4))), base.Ui32(x)))
		aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(220), 4))), base.Ui32(x)))
		aO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(w)))
		if aO != 0 {
		} else {
			aP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(i(1))))
		}
		aQ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), base.Ui32(x)))
		if u(x) <= u(aQ) {
		} else {
			aR = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(aR))
		}
	}
	V = 0
	*I(p.Add(a, v(u(l1))+88)) = V
	f = 18658176
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if W == V {
	} else {
		Fn9058(m, W)
		a = m.M
		y = 1
		base.AtomicStore32_8(m, f, i(192), y)
		aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(y)))
		aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(y)))
		z = 88 * (ai * l)
		aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(z)))
		aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(z)))
		aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(y)))
		if aW != 0 {
		} else {
			aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
		}
		aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(z)))
		if u(z) <= u(aY) {
		} else {
			aZ = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(aZ))
		}
	}
	X = 0
	*I(p.Add(a, v(u(l1))+92)) = X
	if ag != 0 {
		A = ah * l
	} else {
		A = X
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if J == 0 {
		D = J
	} else {
		if A == 0 {
			D = J
		} else {
			K = 0
			Y = A
			for {
				a0 = *I(p.Add(a, v(u(l1))+96))
				Z = a0 + K
				aa = Z + 4
				L = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
				if L == 0 {
				} else {
					g = 18658432
					a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
					if L == 0 {
					} else {
						Fn9058(m, L)
						a = m.M
						B = 1
						base.AtomicStore32_8(m, g, i(192), B)
						a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(200), 4))), base.Ui32(B)))
						a3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(212), 4))), base.Ui32(B)))
						C = 32 * a1
						a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(208), 4))), base.Ui32(C)))
						a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(220), 4))), base.Ui32(C)))
						a6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(B)))
						if a6 != 0 {
						} else {
							a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(i(1))))
						}
						a8 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), base.Ui32(C)))
						if u(C) <= u(a8) {
						} else {
							a9 = 0
							atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), u(a9))
						}
					}
					*I(p.Add(a, u(aa))) = 0
				}
				ab = Y + -1
				if ab != 0 {
					K = K + 8
					Y = ab
					continue
				}
				break
				break
			}
			ba = *I(p.Add(a, v(u(l1))+96))
			D = ba
		}
	}
	h = 18658432
	if D == 0 {
	} else {
		Fn9058(m, D)
		a = m.M
		E = 1
		base.AtomicStore32_8(m, h, i(192), E)
		bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(E)))
		bc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(E)))
		F = 8 * A
		bd = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(F)))
		be = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(F)))
		bf = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(E)))
		if bf != 0 {
		} else {
			bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
		}
		bh = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(F)))
		if u(F) <= u(bh) {
		} else {
			bi = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(bi))
		}
	}
	ac = 0
	*I(p.Add(a, v(u(l1))+96)) = ac
	j = 18658688
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if ad == ac {
	} else {
		Fn9058(m, ad)
		a = m.M
		G = 1
		base.AtomicStore32_8(m, j, i(192), G)
		bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(200), 4))), base.Ui32(G)))
		bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(212), 4))), base.Ui32(G)))
		H = 36 * (af * l)
		bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(208), 4))), base.Ui32(H)))
		bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(220), 4))), base.Ui32(H)))
		bn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(G)))
		if bn != 0 {
		} else {
			bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(i(1))))
		}
		bp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), base.Ui32(H)))
		if u(H) <= u(bp) {
		} else {
			bq = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), u(bq))
		}
	}
	*I(p.Add(a, v(u(l1))+100)) = 0
	return
}
func Fn61734(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, C, h, D, E, F, c, l, f, G, H, n, o i
	var q, d, K, L, N, O, r, s, t, g, e, w, P i
	var Q, R, S, T j
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18690432, 4)))
	if y == x {
	} else {
		z = 0
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(18690112), 4))), base.Ui32(i(1))))
		C = *I(p.Add(a, k[45]))
		h = base.I32_rem_u_s(A, C)
		if h != 0 {
		} else {
			D = 1
			*B(p.Add(a, k[46])) = b(D)
		}
		E = 0
		F = *I(p.Add(a, k[47]))
		c = F + h*1456
		base.MemoryCopy(m, c, l0, i(80))
		l = 80
		base.MemoryCopy(m, c+l, l0+l, i(796))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4)))
		if f < 1 {
			n = E
		} else {
			if f == 0 {
			} else {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4)))
				H = *I(p.Add(a, v(u(l0))+876))
				base.MemoryCopy(m, G, H, f)
			}
			n = f
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 880, 4))) = n
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 932, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 4)))
		if u(o) < u(q) {
			d = o
		} else {
			d = q
		}
		if d == 0 {
			g = 0
			*I(p.Add(a, v(u(c))+924)) = g
			*I(p.Add(a, v(u(c))+888)) = g
			*B(p.Add(a, v(u(c))+884)) = b(g)
		} else {
			*I(p.Add(a, v(u(c))+888)) = d
			K = i(*B(p.Add(a, v(u(l0))+884)))
			*B(p.Add(a, v(u(c))+884)) = b(K)
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
			*I(p.Add(a, v(u(c))+924)) = L
			if d == 0 {
			} else {
				N = *I(p.Add(a, v(u(c))+928))
				O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
				base.MemoryCopy(m, N, O, d)
			}
			r = 916
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = Q
			s = 908
			R = *J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = R
			t = 900
			S = *J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = S
			T = *J(p.Add(a, v(u(l0))+892))
			*J(p.Add(a, v(u(c))+892)) = T
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
		if e == 0 {
		} else {
			if e == 0 {
			} else {
				w = 940
				base.MemoryCopy(m, c+w, l0+w, e)
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 936, 4))) = e
		P = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 940, 1))) = b(P)
	}
	return
}
func Fn61836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var D, a, E, d, s, n, t, w, g, x, y, e, o, F, z, G i
	var J, A, K, L, f, C, N, O, q, r, P, j, k, l i
	_ = P
	D = m.G0
	a = D - 1552
	m.G0 = a
	if u(l1) < 512 {
		d = l0
		goto c
	}
	base.MemoryCopy(m, a+528, l0, i(511))
	E = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1039, 1))) = b(E)
	d = a + 528
c:
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s == 0 {
		goto b
	}
	n = d
	t = s
	w = 0
d:
	if t&255 == 47 {
		goto e
	}
	g = w
f:
	x = n + 1
	y = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))))
	if y != 0 {
		n = x
		t = y
		w = g
		goto d
	}
	e = g - d + 1
	o = 0
	F = base.B2i32(e == o)
	if g == o {
		goto b
	}
	if F == 0 {
		goto g
	}
b:
	z = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 1))) = b(z)
	G = 12078
	*H(p.Add(c, u(a))) = h(G)
	A = z
h:
	K = Fn52236(m, a+1040, a, 0)
	c = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	if K != 0 {
		l = 1
		goto a
	}
	f = Fn9478(m, a+1040)
	c = m.M
	if 510 < u(f) {
		q = f
		goto j
	}
	C = a + 1040 + f
	N = i(*B(p.Add(c, base.MemoryEA(m, v(u(C+-1)), 0, 1))))
	if N == 47 {
		r = f
		goto k
	}
	O = 47
	*B(p.Add(c, base.MemoryEA(m, v(u(C)), 0, 1))) = b(O)
	q = f + 1
j:
	if 510 < q {
		goto l
	}
	r = q
k:
	P = Fn9466(m, a+1040+r, d+A, 511-r)
	c = m.M
l:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1551, 1))) = b(j)
	k = Fn9478(m, a+1040)
	c = m.M
	if 511 < u(k+-1) {
		goto m
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 512, 4))) = k
	if k == 0 {
		l = j
		goto a
	}
	base.MemoryCopy(m, l2, a+1040, k)
	l = j
a:
	m.G0 = a + 1552
	return l
g:
	if e == o {
		goto n
	}
	base.MemoryCopy(m, a, d, e)
n:
	J = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+e)), 0, 1))) = b(J)
	A = e
	goto h
e:
	g = n
	goto f
i:
	return 0
m:
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 512, 4))) = 0
	l = j
	goto a
}
func Fn62481(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, s, k, t, c, w, x, d, y, e, l, f, g, z, h, A i
	var n, B, o, C, D, E, F, G, H, J, b, K, L, q, N, r i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+24)) = j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+28)) = s
	if j != 0 {
		goto c
	}
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	if k != 0 {
		e = k
		goto f
	}
	t = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	if c == t {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	d = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+360)) = d
	if d == 0 {
		goto a
	}
	e = d
f:
	l = 0
g:
	f = *I(p.Add(a, v(u(l0))+28))
	g = *I(p.Add(a, v(u(l0))+308))
	if u(f) < u(g) {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+316))
	h = *I(p.Add(a, v(u(l0))+312))
	A = base.I32_div_s(z-h, i(336))
	if h == 0 {
		goto d
	}
	n = f - g
	if u(n) < u(A) {
		goto h
	}
d:
	if l&1 != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+316))
	o = *I(p.Add(a, v(u(l0))+312))
	*I(p.Add(a, v(u(l0))+316)) = o
	C = base.I32_div_s(B-o, i(336))
	*I(p.Add(a, v(u(l0))+308)) = C + g
	Fn62547(m, l0+328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, e, l0+304)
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
	N = *I(p.Add(a, v(u(l0))+24))
	r = N + 1
	*I(p.Add(a, v(u(l0))+24)) = r
	if r == q {
		goto e
	}
	goto c
b:
	return 0
h:
	*I(p.Add(a, v(u(l0))+36)) = f + 1
	J = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = J
	b = h + n*336
	*I(p.Add(a, v(u(l0))+20)) = b
	base.MemoryCopy(m, l0+40, b+4, i(128))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	*I(p.Add(a, v(u(l0))+168)) = K
	base.MemoryCopy(m, l0+172, b+136, i(128))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	*I(p.Add(a, v(u(l0))+300)) = L
	return 0
}
func Fn63581(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var g, w, x, y, d, G, h, k, z, H, K, A, L, N, l, O i
	var P, n, o, B, Q, R, b, S, T, q, V, W, X, Y, Z, C i
	var aa, r, ab, ac, s i
	var t, D, E, e, F, ad, f j
	_, _ = X, Z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	*I(p.Add(a, v(u(l0))+464)) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	*I(p.Add(a, v(u(l0))+468)) = w
	x = 137
	if 2 < u(g) {
		s = x
		goto b
	}
	y = g
	d = w
e:
	c++
	if c&2047 == 0 {
		base.SpinRelax()
	}
	switch y + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	C = 0
	*I(p.Add(a, v(u(l0))+468)) = C
	aa = *I(p.Add(a, v(u(l0))+464))
	r = aa + 1
	*I(p.Add(a, v(u(l0))+464)) = r
	if u(r) < 3 {
		y = r
		d = C
		goto e
	}
	s = x
b:
	return s
c:
	ab = *I(p.Add(a, v(u(l0))+464))
	*I(p.Add(a, v(u(l0))+472)) = ab
	ac = *I(p.Add(a, v(u(l0))+468))
	*I(p.Add(a, v(u(l0))+476)) = ac + 1
	s = 0
	goto b
h:
	n = d
i:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>8)&16777212, i(18642268), 4)))))
	if o == 0 {
		goto a
	}
	B = n & 1023
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(Q) <= u(B) {
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	b = R + B*704
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if S&3 == 2 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+468))
	q = T + 1
	*I(p.Add(a, v(u(l0))+468)) = q
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642128), 4)))))
	if u(q) < u(V) {
		n = q
		goto i
	}
	goto a
k:
	Fn63582(m, l0, A)
	a = m.M
	goto c
g:
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642128), 4)))))
	if u(d) < u(P) {
		goto h
	}
	goto a
f:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if u(G) <= u(d) {
		goto a
	}
	h = d
l:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(h)>>10)&4194300, i(18576192), 4)))))
	if k == 0 {
		goto a
	}
	z = h & 4095
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(72), 4)))))
	if u(H) <= u(z) {
		goto a
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	A = K + z*704
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	if L&3 == 2 {
		goto k
	}
	N = *I(p.Add(a, v(u(l0))+468))
	l = N + 1
	*I(p.Add(a, v(u(l0))+468)) = l
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if u(l) < u(O) {
		h = l
		goto l
	}
	goto a
j:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	X = Fn63361(m, l0+24, b)
	a = m.M
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 624, 8)))
	*J(p.Add(a, v(u(l0))+424)) = t
	if t == 0 {
		goto d
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 8)))
	if v(E) < v(D) {
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	*J(p.Add(a, v(u(l0))+456)) = e * E
	*J(p.Add(a, v(u(l0))+440)) = e * D
	F = *J(p.Add(a, v(u(b))+632))
	*J(p.Add(a, v(u(l0))+432)) = e * F
	ad = base.I64_div_u_s(F, t)
	*J(p.Add(a, v(u(l0))+448)) = e * ad
m:
	if W&3 != 2 {
		goto n
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
n:
	goto c
d:
	f = 0
	*J(p.Add(a, v(u(l0))+432)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = f
	goto m
}
func Fn63693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, e, z, f, o, c, g, A, C, D, k, E, q, F, G, K i
	var L, N, O, r, P, Q, R, S, T, V, W, X, l, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, s, n i
	var d, ah, ai, t, w, x, aj j
	_, _, _, _ = G, N, S, af
	y = m.G0
	e = y - 16
	m.G0 = e
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 1))))
	if z != 1 {
		n = 134
		goto d
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == f {
		n = f
		goto d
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
	case 4:
		goto l
	case 5:
		goto m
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
d:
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
m:
	aj = *J(p.Add(a, v(u(l0))+448))
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, j, i) i)(m, c, aj, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto a
l:
	t = *J(p.Add(a, v(u(l0))+440))
	w = 1000000
	x = base.I64_div_u_s(t, w)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = t - x*w
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 144, 4)))
	m.T0[ab].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto a
k:
	d = j(*U(p.Add(a, v(u(l0))+436)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch V + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	case 7:
		goto r
	}
b:
	goto a
j:
	r = *I(p.Add(a, v(u(l0))+420))
	if r == 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+416))
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, c, P, r, 16044356)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto a
i:
	L = *I(p.Add(a, v(u(l0))+412))
	N = Fn10906(m, c, l0+220, L, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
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
c:
	return 0
r:
	Z = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = d
	goto b
q:
	Y = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = u(d)
	goto b
p:
	l = *I(p.Add(a, v(u(c))+4))
	ah = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(ah)
	ai = j(v(d) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(ai)
	*B(p.Add(a, u(l))) = b(d)
	goto b
o:
	X = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(d)
	goto b
n:
	W = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(d)
	goto b
}
func Fn65297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, o, f, g, d, q, w, r, x, h, s, y, z, t, A i
	var C, D, E, j, l, n i
	a = l1
	if !(u(l2) < u(l3)) {
		return -101
	}
	if !(127 < u(a)) {
		*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
		return 1
	}
	if 40869 < u(a) {
		goto d
	}
	e = i(*H(p.Add(c, base.MemoryEA(m, v(u(a<<1+i(k[48]))), 0, 2))))
	if u(e) <= 33023 {
		d = e
		goto a
	}
	l = e
	n = i(u(e) >> 8)
c:
	if u(l2+2) <= u(l3) {
		goto e
	}
	return -102
b:
	return j
a:
	q = 4
	if u(l2+q) <= u(l3) {
		goto f
	}
	return -104
d:
	if !(55295 < u(a)) {
		d = a + -21827
		goto a
	}
	o = 0
	if u(a) < 57344 {
		j = o
		goto b
	}
	if 59492 < u(a) {
		goto g
	}
	f = i(*H(p.Add(c, base.MemoryEA(m, v(u(a<<1+i(k[49]))), 0, 2))))
	if !(u(f) <= 33023) {
		l = f
		n = i(u(f) >> 8)
		goto c
	}
	d = f + 7456
	goto a
g:
	if !(63787 < u(a)) {
		d = a + -25943
		goto a
	}
	if 65535 < u(a) {
		goto h
	}
	g = i(*H(p.Add(c, base.MemoryEA(m, v(u(a<<1+i(k[50]))), 0, 2))))
	if u(g) <= 33023 {
		goto i
	}
	l = g
	n = i(u(g) >> 8)
	goto c
h:
	if 1114111 < u(a) {
		j = o
		goto b
	}
	d = a + 123464
	goto a
i:
	d = g + 7456
	goto a
f:
	w = base.I32_div_u_s(d, i(12600))
	r = -127
	x = w + r
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(x)
	h = 10
	s = base.I32_div_u_s(d, h)
	y = base.I32_rem_u_s(s, i(126))
	z = y + r
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(z)
	t = 48
	A = d - s*h | t
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(A)
	C = base.I32_div_u_s(d, i(1260))
	D = base.I32_rem_u_s(C&65535, h)
	E = D | t
	*B(p.Add(c, v(u(l2))+1)) = b(E)
	j = q
	goto b
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(l)
	*B(p.Add(c, u(l2))) = b(n)
	return 2
}
func Fn65445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, e, d, c, r, j, D, E, F, G, H, s, J, l, n i
	var K, L, t, N, f, w, O, P, Q, R, T, x, U, o, g, V i
	var W, y, X, k, h, z, A, Y, q i
	C = m.G0
	b = C - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	c = l2
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	if base.I32_extend8_s(j) < 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+j*12)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	f = d + 1
a:
	w = i(*S(p.Add(a, u(c))))
	if w < 0 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+w*12)), 4, 4)))
	k = c + 1
	h = Q
b:
	z = *I(p.Add(a, v(u(b))+12))
	if z == h {
		d = f
		c = k
		goto g
	}
	q = z - h
d:
	m.G0 = b + 16
	return q
c:
	q = j - r
	goto d
e:
	Y = Fn9471(m, A, c)
	a = m.M
	q = Y
	goto d
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	s = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, d, d+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	if s < 1 {
		A = d
		goto e
	}
	l = d + s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(K) < u(n) {
		f = l
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(n)>>6)&67108860)), 0, 4)))
	if t == 0 {
		f = l
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t+n&255*12)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = N
	f = l
	goto a
f:
	return 0
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	x = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, c, c+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	if x < 1 {
		A = f
		goto e
	}
	o = c + x
	g = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, u(e)))
	if u(V) < u(g) {
		k = o
		h = g
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(g)>>6)&67108860)), 0, 4)))
	if y == 0 {
		k = o
		h = g
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y+g&255*12)), 4, 4)))
	k = o
	h = X
	goto b
}
func Fn65667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, q, j, r, e, s, E, k, F, t, G, H, w, J i
	var c, x, f, y, K, L, z, A, N, C, g, h, O, P, Q, D i
	var R, S, T, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	o = *I(p.Add(a, v(u(l0))+272))
	d = n - o
	q = l2 + 2
	j = *I(p.Add(a, v(u(l0))+268))
	if u(d+q) <= u(j) {
		f = n
		y = o
		goto c
	}
	r = 1
	if u(j) < u(i(u(-3-l2)>>(uint(r)%32))) {
		goto e
	}
	e = -1
f:
	*I(p.Add(a, v(u(l0))+268)) = e
	s = *I(p.Add(a, v(u(l0))+264))
	if s != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, 0, 16063696, 4)))
	k = m.T0[E].(func(*base.Module, i) i)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+264)) = k
	if k != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+276)) = d
	*I(p.Add(a, v(u(l0))+272)) = 0
i:
	return 1
c:
	if u(f) <= u(y) {
		A = f
		goto j
	}
	K = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(K)
	L = *I(p.Add(a, v(u(l0))+276))
	z = L + 1
	*I(p.Add(a, v(u(l0))+276)) = z
	A = z
j:
	if l2 == 0 {
		goto k
	}
	base.MemoryCopy(m, A, l1, l2)
k:
	N = *I(p.Add(a, v(u(l0))+276))
	C = N + l2
	*I(p.Add(a, v(u(l0))+276)) = C
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	O = i(*B(p.Add(a, u(l0))))
	if O&1 == g {
		goto l
	}
	if h == 0 {
		l = g
		goto b
	}
	P = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
e:
	e = j<<(uint(r)%32) + q
	goto f
d:
	*I(p.Add(a, v(u(l0))+272)) = c
	x = c + d
	*I(p.Add(a, v(u(l0))+276)) = x
	if c != 0 {
		f = x
		y = c
		goto c
	}
	goto i
g:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 16063704, 4)))
	w = m.T0[H].(func(*base.Module, i, i) i)(m, s, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*I(p.Add(a, v(u(l0))+264)) = w
		c = w
		goto d
	}
a:
	return 0
h:
	t = d + 1
	if t == 0 {
		goto m
	}
	base.MemoryCopy(m, k, l0+136, t)
m:
	G = *I(p.Add(a, v(u(l0))+264))
	c = G
	goto d
b:
	return l
l:
	if h == 0 {
		l = g
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+272))
	R = *I(p.Add(a, v(u(l0))+276))
	S = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, D, R-D)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = S
	goto b
}
func Fn66145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var z, A, B, C, D, E, l, n, b, o, q, r, s, F, t, w i
	var G i
	var k, J, g, K, h, L, c, N, f, d, e, x, y j
	if l3&255 == 0 {
		goto b
	}
	z = Fn66141(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
b:
	k = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if k <= -1 {
		goto d
	}
	q = l1 + 2
	y = k
e:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0+base.I32_wrap_i64(j(v(l3)>>48)))), 0, 4))) = u(y)
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if r == 0 {
		goto f
	}
	s = l0 + r
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = F | base.I32_wrap_i64(j(1)<<(uint(j(v(l3)>>16)&255)%64)|l5)
f:
	return q
c:
	return 0
g:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if t == 0 {
		goto h
	}
	w = l0 + t
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(w))) = G | base.I32_wrap_i64(l5)
h:
	return 0
d:
	J = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	g = J<<7 | 127
	if g <= -1 {
		goto i
	}
	o = l1 + 3
	x = g
j:
	q = o
	y = x & k
	goto e
i:
	K = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	h = K<<14 | 16383
	if h <= -1 {
		goto k
	}
	b = l1 + 4
	d = g
	e = h
a:
	o = b
	x = d & e
	goto j
k:
	L = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	c = (L<<21 | 2097151) & g
	if !(c <= -1) {
		b = l1 + 5
		d = c
		e = h
		goto a
	}
	N = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	f = (N<<28 | 268435455) & h
	if !(f <= -1) {
		b = l1 + 6
		d = c
		e = f
		goto a
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if !(B <= -1) {
		b = l1 + 7
		d = c
		e = f
		goto a
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	if !(C <= -1) {
		b = l1 + 8
		d = c
		e = f
		goto a
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if !(D <= -1) {
		b = l1 + 9
		d = c
		e = f
		goto a
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	if !(E <= -1) {
		b = l1 + 10
		d = c
		e = f
		goto a
	}
	l = l1 + 11
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))))
	if n == 1 {
		b = l
		d = c
		e = f
		goto a
	}
	if n < 0 {
		goto g
	}
	b = l
	d = c
	e = f
	goto a
}
