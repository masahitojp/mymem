package p192

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p191"
	"sync/atomic"
	p "unsafe"
)

func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, aC, b, Y, Z, z, aD, aE, A, aa, C, ab, aF, aG, D, aH i
	var ac, aI, t, ad, ae, E, aJ, aK, F, af, G, aL, aM, H, aN, aO i
	var ag, aP, aQ, ah, e, aR, aS, J, aT, K, f, aU, l, ai, aj, n i
	var aV, o, ak, al, q, aW, r, am, an, ao, s, aX, ap, g, c, d i
	var aY, w, L, aZ, aq, ar, as, N, O, x, j, k, y, at, a0, au i
	var av, a1, a2, aw, a3, a4, a5, P, a6, ax, a7, a8, a9, ay, ba, az i
	var Q, bb, R, bc, aA, bd, S, T, U, V, be, bf, aB, W, h i
	X = 0
	aC = m.G0
	b = aC - 16
	m.G0 = b
	Y = b + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(Z) < 2 {
		C = X
		goto h
	}
	z = *I(p.Add(a, u(l1)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
	A = aD<<8 | aE
	if Z+-2 != A {
		C = X
		goto h
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	aa = z + 2
	*I(p.Add(a, u(l1))) = aa + A
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = A
	*I(p.Add(a, u(Y))) = aa
	C = 1
h:
	if C == 0 {
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ab != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 523925, 114, 403455)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = 0
	Fn863(m, l0, 50, 110, D, D)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	h = D
c:
	m.G0 = b + 16
	return h
n:
	*I(p.Add(a, v(u(b))+12)) = ab + -1
	ac = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = ac + 1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if aI != 0 {
		goto o
	}
	t = b + 8
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(ae) < 2 {
		G = ad
		goto i
	}
	E = *I(p.Add(a, u(t)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	F = aJ<<8 | aK
	if ae+-2 != F {
		G = ad
		goto i
	}
	*I(p.Add(a, v(u(t))+4)) = 0
	af = E + 2
	*I(p.Add(a, u(t))) = af + F
	*I(p.Add(a, v(u(b))+4)) = F
	*I(p.Add(a, u(b))) = af
	G = 1
i:
	if G != 0 {
		goto p
	}
o:
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2573(m, 523925, 132, 403455)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	H = 0
	Fn863(m, l0, 50, 110, H, H)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		h = H
		goto c
	}
a:
	return 0
p:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if aO == 0 {
		goto q
	}
	ag = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 116, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 1))))
	if aQ&8 != 0 {
		goto e
	}
	ah = *I(p.Add(a, u(ag)))
	if ah < 772 {
		goto e
	}
	if ah == 65536 {
		goto e
	}
q:
	e = *I(p.Add(a, v(u(b))+4))
	if u(e) < 256 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 523925, 142, 403455)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = 0
	Fn863(m, l0, 112, 110, J, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = J
	goto c
e:
	Q = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 728, 4)))
	if R == Q {
		W = Q
		goto f
	}
	bc = *I(p.Add(a, v(u(b))+4))
	aA = Fn9478(m, R)
	a = m.M
	if bc != aA {
		W = Q
		goto f
	}
	bd = *I(p.Add(a, u(b)))
	S = bd
	T = R
	U = aA
	V = 0
s:
	if U == 0 {
		goto j
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aB = 1
	S = S + aB
	T = T + aB
	U = U + -1
	V = be ^ bf | V
	goto s
r:
	K = 0
	f = *I(p.Add(a, u(b)))
	if f&3 == K {
		goto k
	}
	if e == 0 {
		goto k
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aU != 0 {
		goto t
	}
	j = f
	k = e
d:
	y = j
	at = k
u:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if a0 != 0 {
		goto v
	}
	av = y
w:
	if av == 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 523925, 147, 403455)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aw = 0
	Fn863(m, l0, 112, 110, aw, aw)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = K
	goto c
x:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2068, 4)))
	Fn3734(m, a4, 523925, 155)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = 0
	*I(p.Add(a, v(u(l0))+2068)) = P
	Fn3734(m, P, 338166, 483)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ax = Fn3748(m, f, e, 338166, 486)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2068)) = ax
	if ax != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 523925, 158, 403455)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ay = 0
	Fn863(m, l0, 80, 786691, ay, ay)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = P
	goto c
g:
	av = 0
	goto w
b:
	if g == 0 {
		goto g
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aY == 0 {
		O = c
		x = d
		goto l
	}
	if u(d) < 4 {
		O = c
		x = d
		goto l
	}
	w = c
	L = d
z:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aq = aZ ^ 0
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		j = w
		k = L
		goto d
	}
	as = w + 4
	N = L + -4
	if 3 < u(N) {
		w = as
		L = N
		goto z
	}
	O = as
	x = N
l:
	if x == 0 {
		goto g
	}
	j = O
	k = x
	goto d
k:
	g = base.B2i32(e != K)
	c = f
	d = e
	goto b
t:
	l = e + -1
	ai = 0
	aj = base.B2i32(l != ai)
	n = f + 1
	if n&3 == ai {
		g = aj
		c = n
		d = l
		goto b
	}
	if l == 0 {
		g = aj
		c = n
		d = l
		goto b
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aV == 0 {
		j = n
		k = l
		goto d
	}
	o = e + -2
	ak = 0
	al = base.B2i32(o != ak)
	q = f + 2
	if q&3 == ak {
		g = al
		c = q
		d = o
		goto b
	}
	if o == 0 {
		g = al
		c = q
		d = o
		goto b
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aW == 0 {
		j = q
		k = o
		goto d
	}
	r = e + -3
	am = 0
	an = base.B2i32(r != am)
	ao = 3
	s = f + ao
	if s&ao == am {
		g = an
		c = s
		d = r
		goto b
	}
	if r == 0 {
		g = an
		c = s
		d = r
		goto b
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aX == 0 {
		j = s
		k = r
		goto d
	}
	ap = e + -4
	g = base.B2i32(ap != 0)
	c = f + 4
	d = ap
	goto b
v:
	au = at + -1
	if au != 0 {
		y = y + 1
		at = au
		goto u
	}
	goto g
y:
	az = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2260, 4))) = az
	h = az
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2260, 4))) = W
	h = 1
	goto c
j:
	W = base.B2i32(V&255 == 0)
	goto f
	goto j
}
func Fn976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, z, A, C, D, E, F, g, G, H, J, K, h i
	var L, N, O, P, Q, R, S, j, T, U, k, V, W, l, X, Y i
	var n, o, Z, q, r, s, t, aa, ab, w, ac, ad, ae, x, af, y i
	var ag, ah, ai, aj, ak, al, am, an, b i
	c = 2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch d + -21 {
	case 0:
		goto f
	case 1:
		b = c
		goto a
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	switch d + -37 {
	case 0:
		goto i
	case 1:
		b = c
		goto a
	case 2:
		goto j
	default:
	}
	if d == 1 {
		goto c
	}
	if d != 50 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	f = *I(p.Add(a, v(u(l0))+164))
	if f == 9 {
		goto k
	}
	if e&2048 == 0 {
		b = c
		goto a
	}
k:
	if e&8192 == 0 {
		goto c
	}
	if f == 12 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2204, 4)))
	if z != 2 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+164)) = 12
	A = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l0, 161)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	return 3
a:
	return b
d:
	ai = *I(p.Add(a, u(o)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto m
	}
	return 0
c:
	y = 1
	ag = Fn954(m, l0, l1, y, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	b = ag
	goto a
l:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn2573(m, 523954, 849, 315519)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	x = 0
	Fn863(m, l0, 80, 786691, x, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	return 0
j:
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 1))))
	if Z&8 != 0 {
		goto e
	}
	q = *I(p.Add(a, u(n)))
	if q < 772 {
		goto e
	}
	if q != 65536 {
		b = c
		goto a
	}
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 708, 4)))
	if t != 0 {
		goto n
	}
	*I(p.Add(a, v(u(s))+708)) = r
	goto d
i:
	j = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 1))))
	if U&8 != 0 {
		goto o
	}
	k = *I(p.Add(a, u(j)))
	if k < 772 {
		b = c
		goto a
	}
	if k == 65536 {
		b = c
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4)))
	if V != 0 {
		b = c
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+2108))
	if W != 0 {
		b = c
		goto a
	}
	l = 0
	X = Fn954(m, l0, l1, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return X
h:
	Q = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 1))))
	if S&8 == 0 {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 1
	return 2
g:
	h = 0
	*I(p.Add(a, v(u(l0))+72)) = h
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 1))))
	if O&8 == h {
		b = c
		goto a
	}
	Fn95(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 0
	return 2
f:
	g = 0
	*I(p.Add(a, v(u(l0))+72)) = g
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 1))))
	if J&8 == g {
		b = c
		goto a
	}
	Fn95(m, l0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return 2
	}
b:
	return 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 0
	return 2
n:
	if t == r {
		goto d
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn2573(m, 523954, 818, 315519)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	return 0
m:
	al = *I(p.Add(a, v(u(l0))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 116, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 1))))
	if an&8 == 0 {
		b = c
		goto a
	}
	*I(p.Add(a, v(u(l0))+144)) = 0
	return 2
}
func Fn2035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, F, G, H, q, K, L, N, O, r, P, Q, R, S, c, d i
	var T, s, e, t, f, V, W, w, x, X, Y, Z, g, y, h, aa i
	var ab, z, A, ac, ad, ae, af, ag, C, ah, ai, aj, ak, al, am, an i
	var ao, ap, D, aq, ar, as, k, at, b, au, av, E, l, aw, ax, ay i
	var az, n i
	var aA j
	_ = T
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if F != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 531602, 165, 23402)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 16, 786689, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o == L {
		goto f
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 531602, 169, 23402)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 16, 101, r, r)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return 0
	}
a:
	return 0
f:
	if l0 == l1 {
		return 1
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = Q
	R = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+16)) = R
	Fn2031(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l1))+96))
	*I(p.Add(a, v(u(l0))+96)) = c
	if c != 0 {
		goto g
	}
	s = 0
h:
	*I(p.Add(a, v(u(l0))+100)) = s
i:
	e = *I(p.Add(a, v(u(l0))+92))
	t = *I(p.Add(a, v(u(l1))+92))
	if t == 0 {
		goto j
	}
	if e != 0 {
		w = e
		x = t
		goto k
	}
	f = Fn1461(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = f
	if f == 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l1))+92))
	w = f
	x = W
k:
	X = Fn1465(m, w, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
l:
	g = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l1))+4))
	if y == 0 {
		goto m
	}
	if g != 0 {
		z = g
		A = y
		goto n
	}
	h = Fn2036(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = h
	if h == 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l1))+4))
	z = h
	A = ab
n:
	ac = Fn2037(m, z, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
o:
	af = *I(p.Add(a, u(l1)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if ag&2 != 0 {
		goto p
	}
	C = 0
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, v(u(l1))+8))
	aj = Fn1369(m, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		n = C
		goto c
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = *I(p.Add(a, v(u(l1))+12))
	an = Fn1369(m, al, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		n = C
		goto c
	}
p:
	aA = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, v(u(l0))+20)) = aA
	ap = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+28)) = ap
	D = *I(p.Add(a, v(u(l0))+32))
	aq = *I(p.Add(a, v(u(l1))+32))
	if aq == 0 {
		goto q
	}
	Fn3734(m, D, 531602, 256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l1))+36))
	k = Fn3730(m, as, 531602, 257)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = k
	if k == 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l1))+36))
	if b == 0 {
		l = b
		goto d
	}
	au = *I(p.Add(a, v(u(l1))+32))
	base.MemoryCopy(m, k, au, b)
	l = b
d:
	*I(p.Add(a, v(u(l0))+36)) = l
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
c:
	return n
g:
	if c != 6 {
		goto i
	}
	d = *I(p.Add(a, v(u(l1))+100))
	if d == 0 {
		goto r
	}
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4))), base.Ui32(i(1))))
r:
	s = d
	goto h
b:
	return 0
j:
	Fn1463(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = 0
	goto l
m:
	Fn2034(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto o
q:
	Fn3734(m, D, 531602, 263)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(l0))+32)) = E
	l = E
	goto d
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var S, c, w, T, x, d, U, H, J, y, k, l, n, z, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, K, L, o, ag, ah, ai, aj i
	var ak, al, am, N, e, f, A, an, O, ao, C, P, q, D, r, ap i
	var s, E, g, aq, F, ar, G, Q, t, h, as, at, au, j, av, aw i
	var R i
	S = m.G0
	c = S - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l0 != 0 {
		goto g
	}
	x = 0
h:
	if 65 <= w {
		goto i
	}
	if 17 <= u(x) {
		goto j
	}
	if l3 == 0 {
		R = w
		goto k
	}
	d = Fn2607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	H = 1
	if u(H) < u(l5) {
		goto l
	}
	J = H
m:
	y = l6
	k = l7
	l = w
	n = x
	z = 0
n:
	V = Fn2614(m, d, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	if z == 0 {
		goto o
	}
	X = *I(p.Add(a, v(u(c))+12))
	Y = Fn2615(m, d, c+16, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
o:
	aa = Fn2615(m, d, l3, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	if l2 == 0 {
		goto p
	}
	ac = Fn2615(m, d, l2, 8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
p:
	ae = Fn2617(m, d, c+16, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	K = J
q:
	L = K + -1
	if L == 0 {
		goto r
	}
	o = 0
	ag = Fn2614(m, d, l1, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		j = o
		goto c
	}
	ai = *I(p.Add(a, v(u(c))+12))
	aj = Fn2615(m, d, c+16, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		j = o
		goto c
	}
	al = Fn2617(m, d, c+16, c+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		K = L
		goto q
	}
	j = o
c:
	Fn2608(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn3737(m, c+16, 64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = j
k:
	m.G0 = c + 80
	return R
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = T
	goto h
b:
	j = 0
	goto c
j:
	Fn3552(m, 887523, 520637, 93)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3552(m, 887280, 520637, 92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	J = l5
	goto m
s:
	as = *I(p.Add(a, v(u(l0))+8))
	j = as
	goto c
r:
	if l != 0 {
		goto t
	}
	N = 0
	q = N
	D = y
	r = N
e:
	if n != 0 {
		goto u
	}
	t = k
	h = 0
d:
	if r|h != 0 {
		y = D
		k = t
		l = r
		n = h
		z = z + 1
		goto n
	}
	goto s
t:
	e = 0
	f = y
	A = l
v:
	an = *I(p.Add(a, v(u(c))+12))
	if e == an {
		q = e
		D = f
		r = A
		goto e
	}
	O = 0
	if f == O {
		C = O
		goto w
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ao)
	C = f + 1
w:
	P = A + -1
	if P != 0 {
		e = e + 1
		f = C
		A = P
		goto v
	}
	q = l
	D = C
	r = 0
	goto e
u:
	ap = *I(p.Add(a, v(u(c))+12))
	if q == ap {
		t = k
		h = n
		goto d
	}
	s = q
	E = n
	g = k
x:
	aq = *I(p.Add(a, v(u(c))+12))
	if s != aq {
		goto y
	}
	t = g
	h = E
	goto d
f:
	t = G
	h = F
	goto d
y:
	F = 0
	if g == F {
		G = F
		goto z
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(ar)
	G = g + 1
z:
	Q = E + -1
	if Q != 0 {
		s = s + 1
		E = Q
		g = G
		goto x
	}
	goto f
	goto f
}
func Fn3223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, b, A, B, e, h, n, o, C, D, E, F, G, j, q i
	var f, H, J, K, k, L, N, O, r, l, P, Q, R, S, T, U i
	var V, W, s, X, t, Y, g, Z, aa, ab, w, ac, ad, ae, af, ag i
	var ah, x, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, y, c i
	d = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	if l0 == d {
		c = d
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if A != 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if B == 0 {
		c = d
		goto b
	}
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if e == 0 {
		c = d
		goto b
	}
	h = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	switch h + 1 {
	case 0:
		j = o
		goto f
	case 1:
		goto g
	default:
	}
	F = Fn4140(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		goto h
	}
	f = Fn3230(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
	if f != 0 {
		r = f
		l = f
		goto c
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531237, 2113, 486946)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 524294, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 48
	return c
g:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 531237, 2099, 486946)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = o
	Fn2574(m, 6, 786691, 925076, b+32)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = d
		goto b
	}
a:
	return 0
c:
	P = Fn3224(m, r, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	if n == 0 {
		goto d
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 152, 4)))
	if T != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 531237, 2126, 486946)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = j
	Fn2574(m, 6, 206, 185348, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 531237, 2153, 486946)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	Fn2574(m, 6, 205, 185348, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	if l == 0 {
		c = d
		goto b
	}
	Fn3229(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	*I(p.Add(a, u(l0))) = y
	c = y
	goto b
h:
	Fn3231(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	r = O
	l = 0
	goto c
d:
	c = 1
	goto b
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if s != 0 {
		goto l
	}
	t = 0
m:
	Y = *I(p.Add(a, u(l0)))
	g = Fn3352(m, t, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 531237, 2137, 486946)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 524294, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	Fn3351(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
n:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 152, 4)))
	ag = Fn3003(m, e, n, 135, af, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto o
	}
	x = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 72, 4))) = ak
	Fn3351(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = X
	goto m
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, R, q, S, T, d, U, r, V, W, A, X, h, C, l i
	var Y, D, Z, aa, e, s, E, ab, ac, ad, ae, t, af, ag, ah, ai i
	var w, F, aj, ak, al, G, am, f, x, y, H, K, g, an, ao, ap i
	var L, aq, N, ar, as, n, z, at, au, av, aw, ax, O, P, ay, az i
	var o i
	var aA, aB, aC j
	_, _ = ak, as
	Q = m.G0
	c = Q - 64
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = Fn4832(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	d = Fn3537(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 527599, 300, 334518)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 44, 524550, A, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	C = 1
	if l1 != 0 {
		goto i
	}
	e = 0
	s = C
d:
	E = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 9590112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ab
	aA = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aA
	aB = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aB
	aC = *J(p.Add(a, k[2]))
	*J(p.Add(a, v(u(c))+32)) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	ad = ac & 254
	*B(p.Add(a, v(u(l0))+20)) = b(ad)
	*I(p.Add(a, v(u(c))+28)) = E
	ae = *I(p.Add(a, u(l0)))
	t = Fn3508(m, ae, 22, c+28, E, c+32, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = t
	if t == 0 {
		G = e
		goto j
	}
	if s == 0 {
		w = e
		F = t
		goto k
	}
	ag = Fn3536(m, d, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(c))+60))
	w = ag
	F = ai
k:
	aj = *I(p.Add(a, v(u(c))+28))
	ak = Fn4399(m, q, aj, w, h, F, 1370, 1371)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = w
j:
	am = i(*B(p.Add(a, v(u(l0))+20)))
	f = G
	x = am & 1
l:
	y = *I(p.Add(a, v(u(c))+60))
	if l1|f == 0 {
		o = y
		goto b
	}
	if y != 0 {
		o = y
		goto b
	}
	if x != 0 {
		goto m
	}
	H = 1540319
n:
	if x != 0 {
		goto o
	}
	K = 524556
p:
	if l1 != 0 {
		z = l1
		goto q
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
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ao = Fn4026(m, an)
	a = m.M
	if ao == 0 {
		n = g
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = Fn4798(m, ap, f+-1)
	a = m.M
	if L != 0 {
		goto r
	}
	N = 0
s:
	ar = *I(p.Add(a, v(u(d))+8))
	as = Fn4028(m, ar)
	a = m.M
	n = N
c:
	z = n
q:
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 527599, 362, 334518)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(l0)))
	aw = Fn3501(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
	O = 1017381
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = O
	*I(p.Add(a, v(u(c))+12)) = f
	if z != 0 {
		goto v
	}
	P = 1017381
w:
	*I(p.Add(a, v(u(c))+8)) = P
	*I(p.Add(a, v(u(c))+4)) = aw
	*I(p.Add(a, u(c))) = H
	Fn2574(m, 44, K, 1422184, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+60))
	o = az
	goto b
g:
	h = l2
	goto h
i:
	l = Fn3536(m, d, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l == 0 {
		e = 0
		s = C
		goto d
	}
	D = 0
	Z = Fn4398(m, q, D, l, h, c+60)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		f = l
		x = 1
		goto l
	}
	e = l
	s = D
	goto d
m:
	H = 9359917
	goto n
o:
	K = 524557
	goto p
r:
	aq = Fn4798(m, L, g)
	a = m.M
	N = aq
	goto s
t:
	O = l2
	goto u
v:
	P = z
	goto w
}
func Fn5025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, O, P, Q, e, R, E, S, d, T, c, U, f, V, F, t i
	var W, X, Y, b, G, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, l, aq, w, g, ar, H, as, at, J i
	var j, au, x, av, n, o, q, r, s, aw, ax, K, ay, az, aA, y i
	var aB, z, L, N, A, B, C, aC, aD, aE, D i
	k = 0
	if l2 == k {
		e = k
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if O <= k {
		e = 0
		goto h
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+0)), 0, 4)))
	e = Q
h:
	if e == 0 {
		D = k
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if R != 0 {
		goto k
	}
	E = 0
	S = *I(p.Add(a, v(u(e))+4))
	d = Fn4952(m, l1, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		L = E
		goto i
	}
	c = Fn5023(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = 0
l:
	if d != 0 {
		goto m
	}
	F = -1
n:
	if F <= f {
		y = c
		goto j
	}
	t = 0
	if d == t {
		b = t
		goto e
	}
	if f < 0 {
		b = t
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if W <= f {
		b = 0
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+f<<2)), 0, 4)))
	b = Y
e:
	G = Fn5002(m, c, l1, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < G {
		goto c
	}
	if G < 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aa = Fn9471(m, h, 124595)
	a = m.M
	if aa != 0 {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ac = Fn5003(m, c+4, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
c:
	f = f + 1
	goto l
d:
	return D
f:
	Fn5024(m, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn4988(m, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn4991(m, B)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = 0
	goto d
i:
	N = 0
	A = N
	B = N
	C = L
	goto f
j:
	Fn4953(m, l1, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	if y == z {
		A = z
		B = z
		C = E
		goto f
	}
	D = y
	goto d
b:
	Fn5024(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = 0
	goto j
k:
	l = Fn5239(m, l0, l1, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l != 0 {
		goto p
	}
	L = 0
	goto i
a:
	return 0
m:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = V
	goto n
o:
	ae = Fn9471(m, h, 867701)
	a = m.M
	if ae != 0 {
		goto q
	}
	af = Fn5301(m, b, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	goto c
q:
	ah = Fn9471(m, h, 105805)
	a = m.M
	if ah != 0 {
		goto r
	}
	ai = Fn5301(m, b, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	goto c
r:
	ak = Fn9471(m, h, 105846)
	a = m.M
	if ak != 0 {
		goto s
	}
	al = Fn5301(m, b, c+20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	goto b
s:
	an = Fn9471(m, h, 105749)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = Fn5301(m, b, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto c
p:
	w = 524301
	g = Fn4990(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
	H = 0
	n = H
	o = 645
	q = H
	r = w
	s = l
g:
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 530282, o, 251187)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 34, r, K, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = n
	B = q
	C = s
	goto f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = g
	az = *I(p.Add(a, u(j)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = 0
	return j
t:
	as = Fn4792(m, g, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		n = 0
		o = 649
		q = g
		r = 524303
		s = l
		goto g
	}
	J = 0
	j = Fn5023(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		n = 0
		o = 654
		q = g
		r = w
		s = J
		goto g
	}
	x = Fn5005(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = x
	if x != 0 {
		goto u
	}
	n = j
	o = 658
	q = g
	r = w
	s = J
	goto g
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, k, H, h, w, K, L, x, g, N, O, P, Q, R, S, T i
	var y, o, q, z, A, U, V, W, X, Y, Z, C, aa, D, r, E i
	var f, ab, ac, ad, ae, af, ag, ah, ai, s, l, aj, ak, al, am, an i
	var ao, ap, aq, ar, F, n, c, d, e, G i
	var as, at j
	t = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k&2 == t {
		G = t
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if H == -1 {
		goto f
	}
	h = 0
	if l1 != l3 {
		c = h
		goto a
	}
	if l3 == 0 {
		c = h
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if u(l4) < u(w+8) {
		c = h
		goto a
	}
	K = i(*B(p.Add(a, u(l0))))
	if K&1 == 0 {
		x = w
		goto g
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = as
	L = *I(p.Add(a, v(u(l0))+8))
	x = L
g:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = at
	g = l4 - x + -8
	N = Fn6074(m, l0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		c = h
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, l0, l0+40, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = h
		goto a
	}
	y = 8
	o = l1 + y
	q = l3 + y
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+108))
	U = i(*B(p.Add(a, u(l0))))
	if U&1 == 0 {
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, q, o, g, o+g, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		d = 0
		e = h
		goto c
	}
	Y = *I(p.Add(a, v(u(l0))+8))
	d = 1
	e = g + Y + 8
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	G = d
e:
	return G
a:
	d = 0
	e = c
	goto c
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l1 == 0 {
		goto i
	}
	E = 0
	if l3 == E {
		n = E
		goto d
	}
i:
	f = 0
	if k&4 == f {
		c = f
		goto a
	}
	if l1 != 0 {
		goto j
	}
	if l3 != 0 {
		goto k
	}
	ab = Fn6074(m, l0, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		n = l4
		goto d
	}
	d = 0
	e = f
	goto c
b:
	return 0
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[Z].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, q, o, g, q+g, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if C != 0 {
		goto l
	}
	D = 0
m:
	d = base.B2i32(C != 0)
	e = D
	goto c
l:
	D = g
	goto m
d:
	d = 1
	e = n
	goto c
j:
	if k&16 != 0 {
		s = k
		goto n
	}
	ag = Fn6074(m, l0, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		c = f
		goto a
	}
	ai = i(*B(p.Add(a, u(l0))))
	s = ai
n:
	if s&1 == 0 {
		goto o
	}
	l = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l3, l1, l4, l, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		d = l
		e = l
		goto c
	}
	am = i(*B(p.Add(a, u(l0))))
	F = am | 8
p:
	*B(p.Add(a, u(l0))) = b(F)
	n = l4
	goto d
k:
	if l4 == 0 {
		goto q
	}
	if k&16 == 0 {
		c = f
		goto a
	}
q:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, l0, l3, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		n = l4
		goto d
	}
	d = 0
	e = f
	goto c
o:
	if s&8 == 0 {
		c = f
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l3, l1, l4, l0+40, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		d = 0
		e = f
		goto c
	}
	ar = i(*B(p.Add(a, u(l0))))
	F = ar & -29
	goto p
}
func Fn6841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, b, g, z, h, A, C, k, l, D, E, F, n, o, G i
	var H, q, K, L, N, O, P, d, Q, R, r, s, S, T, t, U i
	var w, V, W, X, x, e, Y, Z, aa, ab, ac, ad, c i
	var ae j
	f = 0
	y = m.G0
	b = y - 192
	m.G0 = b
	base.MemoryFill(m, b+112, i(0), i(80))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = g
	if l0 == g {
		c = f
		goto c
	}
	if l1 == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if z == 0 {
		goto d
	}
	h = Fn3819(m, l1, 428624)
	a = m.M
	if h == 0 {
		goto f
	}
	A = Fn3822(m, h, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(b))+16))
	if u(k+-2) < 4294967293 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
f:
	l = Fn3819(m, l1, 390032)
	a = m.M
	if l == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+108)) = b + 112
	D = Fn3856(m, l, b+108, 80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = f
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 1))))
	if F != 0 {
		goto h
	}
	n = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
g:
	o = Fn3819(m, l1, 66015)
	a = m.M
	if o == 0 {
		goto e
	}
	base.MemoryFill(m, b+16, i(0), i(80))
	*I(p.Add(a, v(u(b))+108)) = b + 112
	G = Fn3856(m, o, b+108, 80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+108)) = b + 16
	q = Fn3819(m, l1, 123179)
	a = m.M
	if q == 0 {
		goto j
	}
	K = Fn3856(m, q, b+108, 80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn2603(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	d = Fn2612(m, P, b+112, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	if d == 0 {
		goto b
	}
	if d != 0 {
		goto k
	}
	s = 0
l:
	if s == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 527889, 312, 132525)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 183, t, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	c = 0
c:
	m.G0 = b + 192
	return c
d:
	c = 1
	goto c
a:
	return 0
h:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	if ae != 19778338142173528 {
		c = 0
		goto c
	}
	n = 1
	goto i
e:
	w = Fn3819(m, l1, 294011)
	a = m.M
	if w == 0 {
		goto m
	}
	V = Fn3847(m, w, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = X
m:
	x = Fn3819(m, l1, 300084)
	a = m.M
	if x == 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(b))+16)) = e
	Y = Fn3858(m, x, b+16, e, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = e
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, aa, 527889, 342)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(l0))+24)) = ac
	ad = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = ad
	goto d
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = 1
	s = i(u(R)>>(uint(r)%32)) & r
	goto l
}
func Fn6981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, r, K, c, L, s, N, e, f, O, g, P, t, w, Q i
	var x, R, T, U, V, W, X, h, Y, Z, aa, ab, y, ac, z, A i
	var ad, ae, C, af, ag, ah, D, ai, aj, ak, j, al, am, E, d, an i
	var ao, F, ap, aq, k, ar, l, as, n, at, o, au, av, G, q i
	H = m.G0
	b = H - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r != 0 {
		goto i
	}
	c = 0
j:
	if l1 == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if L == 0 {
		goto c
	}
	s = Fn3819(m, l1, 66308)
	a = m.M
	if s == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	e = N
	f = 1072091
k:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	g = Fn3556(m, O)
	a = m.M
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = Fn3556(m, P)
	a = m.M
	if g != t {
		x = t
		goto l
	}
	w = 1
	Q = i(*B(p.Add(a, u(e))))
	if Q != 0 {
		e = e + w
		f = f + w
		goto k
	}
	x = g
l:
	if g-x != 0 {
		goto m
	}
	R = Fn5722(m, l0+4, l1, 1005045, 0, 1047563, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	U = Fn5722(m, l0+8, l1, 1005045, 0, 1072115, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto e
	}
b:
	q = 0
f:
	m.G0 = b + 32
	return q
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	c = K
	goto j
c:
	q = 1
	goto f
d:
	D = Fn3819(m, l1, 93195)
	a = m.M
	if D == 0 {
		goto n
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3736(m, ai, aj, 528497, 346)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, v(u(l0))+12)) = j
	al = Fn3858(m, D, l0+12, j, l0+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		q = j
		goto f
	}
n:
	E = Fn3819(m, l1, 484675)
	a = m.M
	if E == 0 {
		goto c
	}
	d = E
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if an == 0 {
		goto g
	}
	ao = *I(p.Add(a, v(u(d))+8))
	if ao == 0 {
		goto g
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = F
	*I(p.Add(a, v(u(b))+12)) = F
	ap = Fn3878(m, d, b+16, b+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ar = *I(p.Add(a, v(u(b))+12))
	l = k + ar
	if u(l) < u(k) {
		goto b
	}
	as = *I(p.Add(a, v(u(l0))+20))
	n = Fn3735(m, as, k, l, 528497, 374)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = n
	o = *I(p.Add(a, v(u(b))+12))
	if o == 0 {
		goto h
	}
	if o == 0 {
		goto h
	}
	au = *I(p.Add(a, v(u(l0))+24))
	av = *I(p.Add(a, v(u(b))+16))
	base.MemoryCopy(m, n+au, av, o)
h:
	*I(p.Add(a, v(u(l0))+24)) = l
g:
	G = Fn3819(m, d+20, 484675)
	a = m.M
	if G == 0 {
		goto c
	}
	d = G
	goto o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	aa = Fn5717(m, b+16, l1, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if y != 0 {
		goto p
	}
	A = 0
q:
	if A == 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 528497, 330, 132545)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 57, 183, C, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn5714(m, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3067(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, v(u(l0))+8)) = h
	Y = Fn5722(m, l0+4, l1, 1005045, h, h, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	goto e
a:
	return 0
r:
	Fn5714(m, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	z = 1
	A = i(u(ac)>>(uint(z)%32)) & z
	goto q
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var F, a, g, e, o, G, d, H, h, q, k, l, r, s, t, w i
	var x, y, z, n, K, L, N, O, P, Q, R, S, A, T, C, U i
	var D, V, E, W, f, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj j
	_, _, _ = X, aa, ac
	F = m.G0
	a = F - 64
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = 37
	g = a + 56 | 1
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&2048 == 0 {
		d = g
		goto b
	}
	o = e & 74
	if o == 8 {
		d = g
		goto b
	}
	if o == 64 {
		d = g
		goto b
	}
	G = 43
	*B(p.Add(c, v(u(a))+57)) = b(G)
	d = a + 56 | 2
b:
	if e&512 == 0 {
		h = d
		goto g
	}
	H = 35
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(H)
	h = d + 1
g:
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if q == 0 {
		x = h
		goto h
	}
	k = l5 + 1
	l = h
	r = q
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))) = b(r)
	s = 1
	t = l + s
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w != 0 {
		k = k + s
		l = t
		r = w
		goto i
	}
	x = t
h:
	y = e & 74
	if y != 64 {
		goto j
	}
	n = 111
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))) = b(n)
	K = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if K&1 != 0 {
		goto f
	}
	L = Fn8947(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	O = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = O
	Fn8949(m, 17640228)
	c = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*I(p.Add(c, u(a))) = l4
	A = a + 43
	T = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	C = Fn8261(m, A, 13, T, a+56, a)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = A + C
	V = *I(p.Add(c, v(u(l2))+4))
	switch V&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		f = D
		goto c
	}
d:
	f = a + 43
c:
	X = Fn8422(m, a+4, l2+28)
	c = m.M
	Fn8262(m, a+43, f, D, a+16, a+12, a+8, a+4)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto m
	}
	ac = Fn8423(m, a+4)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(c, v(u(a))+12))
	af = *I(p.Add(c, v(u(a))+8))
	ag = Fn9780(m, l1, a+16, ae, af, l2, l3)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = a + 64
	return ag
j:
	if y != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	z = 120
p:
	n = z
	goto e
n:
	n = 100
	goto e
o:
	z = 88
	goto p
a:
	return 0
k:
	Q = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
l:
	E = i(*B(p.Add(c, v(u(a))+43)))
	switch E + -43 {
	case 0, 2:
		goto q
	default:
	}
	if C < 2 {
		goto d
	}
	if E != 48 {
		goto d
	}
	W = i(*B(p.Add(c, v(u(a))+44)))
	if W|32 != 120 {
		goto d
	}
	f = a + 45
	goto c
q:
	f = a + 44
	goto c
m:
	Z = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aa = Fn8423(m, a+4)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
}
func Fn8753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, y, d, z, A, C, D, h, k, am, an, E, F, ao, G, e i
	var ap, K, L, N, O, P, Q, l, n, aq, R, S, T, U, ar, c i
	var as, at, au, av, aw, ax, ay, az, V, o, W, X, Y, Z, q, r i
	var aA, aa, ab, ac, ad, aB, ae, af, f, ag, ah, ai, aj, s, t, aC i
	var aD, ak, al, aE, aF i
	var w, x j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(w) < 4294967296 {
		e = g
		goto c
	}
	y = *I(p.Add(a, u(l1)))
	d = base.I32_wrap_i64(j(v(w) >> 32))
	z = g + d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(z) <= u(A) {
		E = g
		F = y
		goto d
	}
	C = A << 1
	D = z + 992
	if u(D) < u(C) {
		goto e
	}
	h = D
f:
	*I(p.Add(a, v(u(l1))+8)) = h
	k = Fn9061(m, y, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(l1))+4))
	E = an
	F = k
d:
	if d == 0 {
		goto g
	}
	base.MemoryCopy(m, F+E, base.I32_wrap_i64(w), d)
g:
	ao = *I(p.Add(a, v(u(l1))+4))
	G = ao + d
	*I(p.Add(a, v(u(l1))+4)) = G
	e = G
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	K = 1
	*I(p.Add(a, v(u(l1))+20)) = ap + K
	L = *I(p.Add(a, u(l1)))
	N = e + K
	O = *I(p.Add(a, v(u(l1))+8))
	if u(N) <= u(O) {
		S = e
		T = N
		U = L
		goto h
	}
	P = O << 1
	Q = e + 993
	if u(Q) < u(P) {
		goto i
	}
	l = Q
j:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, L, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l1))+4))
	S = R
	T = R + 1
	U = n
h:
	*I(p.Add(a, v(u(l1))+4)) = T
	ar = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(U+S)), 0, 1))) = b(ar)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	m.T0[at].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if av&192 == 64 {
		goto k
	}
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	m.T0[ax].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	az = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = az + -1
	V = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	W = o + 1
	X = *I(p.Add(a, v(u(l1))+8))
	if u(W) <= u(X) {
		ab = V
		ac = W
		ad = o
		goto l
	}
	Y = X << 1
	Z = o + 993
	if u(Z) < u(Y) {
		goto m
	}
	q = Z
n:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, V, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = r
	ac = aa + 1
	ad = aa
l:
	*I(p.Add(a, v(u(l1))+4)) = ac
	aB = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+ad)), 0, 1))) = b(aB)
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	if v(x) < 4294967296 {
		goto o
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, v(u(l1))+4))
	f = base.I32_wrap_i64(j(v(x) >> 32))
	ag = af + f
	ah = *I(p.Add(a, v(u(l1))+8))
	if u(ag) <= u(ah) {
		ak = ae
		al = af
		goto p
	}
	ai = ah << 1
	aj = ag + 992
	if u(aj) < u(ai) {
		goto q
	}
	s = aj
r:
	*I(p.Add(a, v(u(l1))+8)) = s
	t = Fn9061(m, ae, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = t
	if t == 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(l1))+4))
	ak = t
	al = aD
p:
	if f == 0 {
		goto s
	}
	base.MemoryCopy(m, ak+al, base.I32_wrap_i64(x), f)
s:
	aE = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aE + f
o:
	return
b:
	Fn9185(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = C
	goto f
a:
	return
i:
	l = P
	goto j
m:
	q = Y
	goto n
q:
	s = ai
	goto r
}
func Fn9870(m *base.Module, l0 int32) int64 {
	a := m.M
	var w, R, c, S, T, U, V, x, W, X, Y, Z, h, aa, ab, ac i
	var ad, ae, e, af, d, y, z, ag, ah, ai, aj, ak, A, al, C, D i
	var k, l, am, an, E, ao, ap, aq, ar, n, o, as, F, at, f, q i
	var G, H, au, av, g, aw, ax, ay, az, r, K, s, L, aA, N, O i
	var aB, aC, aD, aE, P, aF, aG, aH, Q i
	var aI, t j
	_, _ = Y, aw
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	R = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 668, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, w, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+164))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 672, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+164))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	if aa != 1 {
		goto j
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 191, 1))))
	if ab != 1 {
		goto k
	}
	ac = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
e:
	O = *I(p.Add(a, v(u(l0))+164))
	aB = *I(p.Add(a, v(u(c))+164))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 668, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, O, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+184))
	aF = i(*B(p.Add(a, v(u(l0))+106)))
	if aF != 1 {
		goto l
	}
	switch P {
	case 0, 1:
		goto m
	default:
		t = 0
	case 3, 4:
		goto n
	}
f:
	return t
a:
	return 0
c:
	if e == 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	s = K
	L = e
o:
	if K == 0 {
		goto p
	}
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aA)
p:
	N = L + -1
	if N != 0 {
		s = s + 1
		L = N
		goto o
	}
	goto e
b:
	aw = Fn19148(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*B(p.Add(a, v(u(c))+190)))
	if ay != 0 {
		r = 1
		goto q
	}
	az = i(*B(p.Add(a, v(u(c))+106)))
	r = az
q:
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if g == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = r & 255
	goto c
g:
	G = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if H == -1 {
		g = G
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))))
	if av != 0 {
		g = G
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(H != 0))
	goto c
j:
	l = Fn19148(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*B(p.Add(a, v(u(c))+106)))
	*B(p.Add(a, v(u(l0))+106)) = b(an)
	E = *I(p.Add(a, v(u(l0))+164))
	ao = *I(p.Add(a, v(u(c))+164))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 668, 4)))
	m.T0[aq].(func(*base.Module, i, i))(m, E, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = l0 + 106
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if as != 1 {
		goto r
	}
	switch o {
	case 0, 1:
		goto s
	default:
		f = 0
	case 3, 4:
		goto t
	}
d:
	q = f
h:
	return base.I64_extend_i32_u(q)
k:
	ad = *I(p.Add(a, u(h)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 532, 4)))
	e = m.T0[ae].(func(*base.Module, i) i)(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	d = 0
	y = 1
i:
	z = *I(p.Add(a, v(u(l0))+164))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 536, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, z, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 106, 1))))
	if ak != 1 {
		goto u
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	if A == 0 {
		goto v
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+d)), 0, 1))) = b(al)
v:
	C = d + 1
	if e != C {
		d = C
		goto i
	}
	D = 0
	if y&1 == D {
		g = D
		goto b
	}
	goto g
u:
	k = 0
	if base.B2i32(e+-1 == d) == k {
		d = d + 1
		y = k
		goto i
	}
	g = k
	goto b
r:
	if 7 < u(o) {
		f = l
		goto d
	}
	if i(1)<<(uint(o)%32)&138 == 0 {
		f = l
		goto d
	}
	f = l ^ 1
	goto d
t:
	at = 0
	*B(p.Add(a, u(n))) = b(at)
	q = 1
	goto h
s:
	F = 0
	*B(p.Add(a, u(n))) = b(F)
	q = F
	goto h
l:
	Q = P + -1
	if 7 <= u(Q) {
		t = 0
		goto f
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(Q<<3)), 9762784, 8)))
	t = aI
	goto f
n:
	aH = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aH)
	return 1
m:
	aG = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aG)
	return 0
}
func Fn12055(m *base.Module, l0 int32) int64 {
	a := m.M
	var ax, G, ay, bV, R, az, S, T, aA, aB, H, aC, aD, K, aE, bW j
	var bX, bY, bZ, b0, n j
	var b1, c, b2, aF, b3, b4, q, b5, b6, U, e, aG, b7, aH, aI, x i
	var V, o, g, b8, aJ, b9, aK, s, f, aL, C, ca, h, aM, W, l i
	var aN, aO, X, aP, Y, aQ, Z, cb, cc, aR, aS, aT, aU, aV, cd, t i
	var aW, r, aX, aa, aY, ab, ce, aZ, a0, a1, cf, a2, D, a3, cg, ac i
	var ad, ch, w, a4, ae, a5, a6, a7, a8, a9, ba, bb, af, y, L, ci i
	var bc, bd, be, cj, ag, bf, bg, bh, bi, E, ck, ah, N, ai, bj, aj i
	var ak, cl, al, bk, bl, bm, bn, bo, bp, bq, F, z, br, bs, cm, cn i
	var bt, bu, O, P, bv, co, bw, bx, am, by, bz, bA, bB, bC, bD, an i
	var bE, cp, bF, ao, bG, A, bH, bI, bJ, ap, bK, aq, bL, ar, cq, cr i
	var as, at, bM, bN, au, bO, cs, bP, av, bQ, bR, ct, cu, cv, cw, cx i
	var cy, cz, cA, cB, bS, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM i
	var cN, cO, cP, Q, cQ, bT, cR, bU, cS, cT, cU i
	var aw d
	_, _, _, _ = ca, ci, cj, ct
	ax = 0
	b1 = m.G0
	c = b1 - 128
	m.G0 = c
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch b2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		n = ax
	case 4:
		goto x
	}
a:
	m.G0 = c + 128
	return n
n:
	n = 0
	goto a
u:
	cE = i(*B(p.Add(a, v(u(l0))+98)))
	switch cE + -7 {
	case 0, 5:
		goto y
	default:
	case 3:
		goto z
	case 4:
		goto A
	}
	cO = *I(p.Add(a, u(l0)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 748, 4)))
	Q = m.T0[cP].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if Q == 0 {
		goto n
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = bT + cR
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 108, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 96, 4)))
	b0 = m.T0[cT].(func(*base.Module, i, i, i, i) j)(m, bU, bT, c+16, c+72)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	n = b0
	goto a
v:
	cy = *I(p.Add(a, u(l0)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 740, 4)))
	aw = m.T0[cz].(func(*base.Module, i) d)(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if base.F64_lt(aw, d(-9.223372036854776e+18)) != 0 {
		goto B
	}
	if base.F64_gt(aw, d(9.223372036854775e+18)) == 0 {
		goto C
	}
B:
	cB = i(*B(p.Add(a, v(u(l0))+107)))
	if cB != 0 {
		goto D
	}
	bS = 774777
E:
	Fn13471(m, l0, bS)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	cD = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cD)
	n = ax
	goto a
w:
	cv = *I(p.Add(a, u(l0)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 736, 4)))
	bX = m.T0[cw].(func(*base.Module, i) j)(m, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	n = bX
	goto a
x:
	aF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aF
	*I(p.Add(a, v(u(c))+24)) = 9
	*B(p.Add(a, v(u(c))+28)) = b(aF)
	*J(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	b3 = *I(p.Add(a, u(l0)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 744, 4)))
	q = m.T0[b4].(func(*base.Module, i, i) i)(m, l0, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if q == 0 {
		goto n
	}
	b6 = i(*B(p.Add(a, v(u(l0))+107)))
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = U
	e = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(U)
	*J(p.Add(a, v(u(c))+72)) = 1
	aG = base.I32_div_s(i(1), i(9))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aH = 8
	aI = 9
	x = base.I32_div_s(b7+aH, aI)
	V = *I(p.Add(a, u(q)))
	o = base.I32_div_s(V+aH, aI)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto F
	case 1, 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
		s = 0
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aL = g - o
	C = o + aG
	ca = base.B2i32(g < C)
	if g < C {
		goto J
	}
	h = U
K:
	if -1 < h+V {
		goto L
	}
	aM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aM
	*B(p.Add(a, v(u(e))+12)) = b(aM)
	*J(p.Add(a, u(e))) = 1
g:
	if b6 != 1 {
		goto M
	}
	P = c + 72
	bv = c + 8
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 1))))
	if co != 0 {
		S = 0
		goto h
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	bx = *I(p.Add(a, u(P)))
	if 1 <= bx {
		goto N
	}
	bB = bw
	az = 0
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = az
	bC = 0
	bD = *I(p.Add(a, v(u(P))+4))
	if bD < 1 {
		ao = bC
		goto i
	}
	an = bB
	bE = bD + 9
P:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if cp == 0 {
		goto Q
	}
	bG = 1
R:
	bR = bG
S:
	ct = Fn28811(m, q, 30, bR)
	a = m.M
	cu = m.ExcPending
	if cu == 0 {
		bW = *J(p.Add(a, v(u(c))+8))
		n = bW
		goto a
	}
b:
	return 0
F:
	s = 10
	goto d
I:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if b9 != 0 {
		goto T
	}
	aK = 10
U:
	s = aK
	goto d
H:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if b8 != 0 {
		goto V
	}
	aJ = 0
W:
	s = aJ
	goto d
G:
	s = 5
	goto d
V:
	aJ = 10
	goto W
T:
	aK = 0
	goto U
L:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if g < C {
		goto X
	}
	l = aG
Y:
	if e == q {
		aS = W
		goto Z
	}
	if l < x {
		goto aa
	}
	aN = l
ab:
	aO = 2
	X = aN<<(uint(aO)%32) + o<<(uint(aO)%32)
	if X < 1 {
		goto ac
	}
	aP = X + W
	Y = X + f + -4
ad:
	aQ = -4
	Z = aP + aQ
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = cb
	if u(W) < u(Z) {
		aP = Z
		Y = Y + aQ
		goto ad
	}
ac:
	cc = i(*B(p.Add(a, v(u(q))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(cc)
	if g < o {
		goto ae
	}
	aR = o
af:
	*I(p.Add(a, u(e))) = aR * 9
	aS = f
Z:
	if l <= x {
		goto ag
	}
	if g < C {
		goto ah
	}
	aT = C
ai:
	aU = (aT - (o + x)) << 2
	if aU == 0 {
		O = h
		goto j
	}
	aV = 2
	base.MemoryFill(m, f+o<<(uint(aV)%32)+x<<(uint(aV)%32), i(0), aU)
	O = h
j:
	*I(p.Add(a, v(u(e))+4)) = O
	goto g
J:
	h = aL * 9
	goto K
X:
	l = aL
	goto Y
aa:
	aN = x
	goto ab
ae:
	aR = g
	goto af
ag:
	cd = *I(p.Add(a, v(u(q))+4))
	if cd <= h {
		O = h
		goto j
	}
	t = l + o
	aW = t<<2 + -4
	r = f + aW
	aX = l * 9
	if h != aX {
		goto aj
	}
	aa = aS + aW
	if s == 5 {
		goto ak
	}
	if s != 0 {
		goto e
	}
	aY = x - l
	if aY < 1 {
		goto e
	}
	ab = aa + aY<<2
al:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ce != 0 {
		goto k
	}
	aZ = ab + -4
	if u(aZ) <= u(aa) {
		goto e
	}
	ab = aZ
	goto al
ah:
	aT = g
	goto ai
f:
	if x <= l {
		goto l
	}
	if u(V+16) < 17 {
		goto am
	}
	a4 = t
an:
	if h != 0 {
		goto ao
	}
	ae = a4
ap:
	if g <= ae {
		goto l
	}
	a5 = 2
	a6 = ae << (uint(a5) % 32)
	a7 = f + a6
	a8 = a7 + 4
	a9 = g<<(uint(a5)%32) + f
	if u(a9) < u(a8) {
		goto aq
	}
	ba = a9
ar:
	bb = (f^-1-a6+ba)&-4 + 4
	if bb == 0 {
		goto l
	}
	base.MemoryFill(m, a7, i(0), bb)
l:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 999999999 < af {
		goto as
	}
	if af != 0 {
		F = w
		z = h
		goto c
	}
	aj = w
at:
	if aj == f {
		goto au
	}
	ak = aj + -4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if cl != 0 {
		F = ak
		z = h
		goto c
	}
	aj = ak
	goto at
av:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = ch + 1
	w = r
	goto f
k:
	if 1 <= t {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 1000000000
	w = r + 4
	goto f
aj:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u((aX+(h^-1))<<2+i(k[3]))), 0, 4)))
	D = base.I32_div_s(cf, a2)
	a3 = 10
	cg = base.I32_div_s(D, a3)
	ac = D - cg*a3
	if s < ac {
		goto aw
	}
	if s != 5 {
		ad = D
		goto o
	}
	if ac != 5 {
		ad = D
		goto o
	}
aw:
	ad = D + 10
o:
	*I(p.Add(a, u(r))) = (ad - ac) * a2
	w = r
	goto f
e:
	if l != 0-o {
		w = r
		goto f
	}
	a1 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a1
	*B(p.Add(a, v(u(e))+12)) = b(a1)
	*J(p.Add(a, u(e))) = 1
	goto g
ak:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if 599999999 < a0 {
		goto k
	}
	if 99999999 < u(a0+-500000000) {
		goto e
	}
	goto k
am:
	a4 = 1
	goto an
ao:
	ae = t
	goto ap
aq:
	ba = a8
	goto ar
c:
	br = *I(p.Add(a, u(e)))
	bs = base.I32_rem_s(br, i(9))
	if bs == 0 {
		goto p
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bs<<2+i(k[3]))), 0, 4)))
	if cm < cn {
		goto p
	}
	*I(p.Add(a, u(e))) = br + 1
p:
	bt = 0
	if bt < z {
		goto ax
	}
	bu = bt
ay:
	O = bu
	goto j
as:
	*I(p.Add(a, u(w))) = af + -1000000000
	y = w + -4
az:
	if u(y) < u(f) {
		goto aA
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ci = base.B2i32(999999998 < L)
	if 999999998 < L {
		goto aB
	}
	bc = 1
aC:
	*I(p.Add(a, u(y))) = bc + L
	if 999999998 < L {
		y = y + -4
		goto az
	}
	F = y + 0
	z = h
	goto c
aA:
	bd = o << 2
	be = l + -1
	cj = base.B2i32(t < g)
	if t < g {
		goto aD
	}
	ag = be
aE:
	bf = 0
	if bf < ag {
		goto aF
	}
	bg = bf
aG:
	bh = bg << 2
	bi = f + bd + bh
	if 1 <= bh+bd {
		goto aH
	}
	N = bi
aI:
	if t < g {
		goto aJ
	}
	ai = be * 9
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 1
	bj = *I(p.Add(a, u(e)))
	if bj < g*9 {
		goto aL
	}
	F = N
	z = ai
	goto c
aB:
	bc = -999999999
	goto aC
aD:
	ag = l
	goto aE
aF:
	bg = ag
	goto aG
aH:
	E = bi
aM:
	if u(f+g<<2) <= u(E) {
		goto aN
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(E+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = ck
aN:
	ah = E + -4
	if u(f) < u(ah) {
		E = ah
		goto aM
	}
	N = ah
	goto aI
aJ:
	ai = h
	goto aK
aL:
	*I(p.Add(a, u(e))) = bj + 1
	F = N
	z = ai
	goto c
au:
	al = 0
	*B(p.Add(a, v(u(e))+12)) = b(al)
	*I(p.Add(a, u(e))) = 1
	if al < h {
		goto aO
	}
	bk = al
aP:
	*I(p.Add(a, v(u(e))+4)) = bk
	if l < 0 {
		goto q
	}
	bl = 2
	bm = t << (uint(bl) % 32)
	bn = o << (uint(bl) % 32)
	bo = bm - bn
	if u(f-bn+bm) < u(bo) {
		goto aQ
	}
	bp = bo
aR:
	bq = bp + 4
	if bq == 0 {
		goto q
	}
	base.MemoryFill(m, f, i(0), bq)
q:
	goto g
aO:
	bk = h
	goto aP
aQ:
	bp = 0
	goto aR
ax:
	bu = z
	goto ay
M:
	A = c + 72
	bH = c + 8
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	bJ = *I(p.Add(a, u(A)))
	if bJ < 1 {
		goto aS
	}
	ap = bI
	bK = bJ + 9
	T = 0
aT:
	if T < -9223372036 {
		goto r
	}
	aA = T * 1000000000
	aB = j(*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))))
	if aA < aB|j(-9223372036854775807-1) {
		goto r
	}
	H = aA - aB
	aq = ap + 4
	bL = bK + -9
	if 9 < bL {
		ap = aq
		bK = bL
		T = H
		goto aT
	}
	ar = i(*B(p.Add(a, v(u(A))+12)))
	if ar != 0 {
		as = aq
		at = ar
		K = H
		goto s
	}
	if H == j(-9223372036854775807-1) {
		aD = 9223372036854775807
		goto t
	}
	as = aq
	at = ar
	K = H
s:
	if at&1 != 0 {
		goto aU
	}
	aE = 0 - K
aV:
	*J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8))) = aE
	bM = 0
	bN = *I(p.Add(a, v(u(A))+4))
	if bN < 1 {
		av = bM
		goto m
	}
	au = as
	bO = bN + 9
aW:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if cs == 0 {
		goto aX
	}
	bQ = 1
aY:
	bR = bQ
	goto S
i:
	bG = ao
	goto R
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = S
	ao = 2
	goto i
N:
	am = bw
	by = bx + 9
	G = 0
aZ:
	ay = -1
	if 18446744073 < v(G) {
		S = ay
		goto h
	}
	bV = j(*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))))
	R = G*1000000000 + bV
	if v(R) < v(G) {
		S = ay
		goto h
	}
	bz = am + 4
	bA = by + -9
	if 9 < bA {
		am = bz
		by = bA
		G = R
		goto aZ
	}
	bB = bz
	az = R
	goto O
Q:
	bF = bE + -9
	if 9 < bF {
		an = an + 4
		bE = bF
		goto P
	}
	ao = bC
	goto i
m:
	bQ = av
	goto aY
aS:
	cr = i(*B(p.Add(a, v(u(A))+12)))
	as = bI
	at = cr
	K = 0
	goto s
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8))) = aD
	av = 2
	goto m
r:
	cq = i(*B(p.Add(a, v(u(A))+12)))
	if cq != 0 {
		goto a0
	}
	aC = 9223372036854775807
a1:
	aD = aC
	goto t
a0:
	aC = j(-9223372036854775807 - 1)
	goto a1
aU:
	aE = K
	goto aV
a2:
	av = bM
	goto m
aX:
	bP = bO + -9
	if 9 < bP {
		au = au + 4
		bO = bP
		goto aW
	}
	goto a2
C:
	n = base.I64_trunc_sat_f64_s(base.F64_nearest(aw))
	goto a
D:
	bS = 984066
	goto E
A:
	bZ = Fn13011(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	n = bZ
	goto a
y:
	bY = Fn13012(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	n = bY
	goto a
z:
	cF = *I(p.Add(a, u(l0)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 232, 4)))
	cH = m.T0[cG].(func(*base.Module, i, i, i) i)(m, l0, c+72, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if cH != 0 {
		n = 0
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	cK = *I(p.Add(a, v(u(c))+72))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	n = base.I64_extend_i32_u(cJ*100 + cK*10000 + cL)
	goto a
}
func Fn13364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, q, r, C, s, g, D, l, E, F, G, H, J, K, n i
	var L, N, o, O, P, Q, R, S, h, T, U, V, d, W, X, Y i
	var Z, aa, t, ab, ac, ad, ae, e, af, w, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, x, at, au, av, aw, y, ax, ay, f i
	var az, z, aA, aB i
	var aC j
	A = m.G0
	c = A - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+28)) = l1
	*I(p.Add(a, v(u(c))+36)) = 9975944
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 1))))
	*B(p.Add(a, v(u(c))+32)) = b(r)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = C
	if r != 1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if s == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+40)) = s
f:
	*I(p.Add(a, v(u(l1))+v(k[4]))) = c + 36
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if g != 0 {
		goto g
	}
	D = 1
	*B(p.Add(a, v(u(l0))+103)) = b(D)
c:
	f = 0
b:
	az = i(*B(p.Add(a, v(u(c))+32)))
	if az != 1 {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+28))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 6944, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	*I(p.Add(a, v(u(z))+v(k[4]))) = aB
h:
	m.G0 = c + 48
	return f
g:
	l = l0 + 212
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 103, 1))))
	if E != 0 {
		n = g
		goto d
	}
	F = *I(p.Add(a, u(g)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, g, l1, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	f = 1
	goto b
a:
	av = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if aw != 1 {
		goto j
	}
	y = *I(p.Add(a, v(u(c))+28))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6944, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	*I(p.Add(a, v(u(y))+v(k[4]))) = ay
j:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	return 0
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 280, 4)))
	o = m.T0[N].(func(*base.Module, i) i)(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 1
	if R == h {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 56, 4)))
	*I(p.Add(a, v(u(c))+16)) = U
	Fn52178(m, 1364, 0, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = h
	goto b
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = K
	goto d
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 101, 1))))
	if W&16 != 0 {
		goto l
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if X == 0 {
		goto m
	}
l:
	Y = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, u(c))) = Y
	Fn52178(m, 1364, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = h
	goto b
m:
	aa = i(*B(p.Add(a, v(u(d))+107)))
	if aa&8 == 0 {
		goto n
	}
	t = 0
	Fn52178(m, 3773, t, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = h
	goto b
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 252, 4)))
	e = m.T0[ae].(func(*base.Module, i, i) i)(m, d, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e == 0 {
		f = h
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 128, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	aj = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 256, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, e, ah-ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(e))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = ao
	Fn13124(m, l0, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, v(u(l0))+144)) = aq
	ar = *I(p.Add(a, v(u(l0))+212))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 56, 4)))
	*I(p.Add(a, v(u(l0))+140)) = as
	x = *I(p.Add(a, v(u(l0))+156))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	Fn28159(m, at, x, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, J, K, L, N, c, O, P, Q, R, e, f, T i
	var U, V, W, d, X, Y, Z, aa, ab, ac, ad, ae, af, g, h, ag i
	var ah, ai, aj, ak, k, l, al, n, o, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, q, r, ax, ay, az, aA, s, t, aB, w, x, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, y, z, aM, aN, aO, aP, A i
	var B, aQ, C, D, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, E, a1 i
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf j
	_ = ad
	F = m.G0
	b = F - 288
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	base.MemoryCopy(m, b+56, H+l1*272+24, i(232))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if J == 14771376 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn15128(m, b+56, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = Fn15511(m, b+20, b+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17822376, 4)))
	Fn15809(m, b+12, P, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(b))+80))
	e = 233258047
	f = R & e
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	W = *I(p.Add(a, v(u(l0))+8))
	d = Fn15697(m, c, l0+40, f, U&e, b+12, V, f, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if d == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+4)) = 9968728
	*I(p.Add(a, v(u(b))+8)) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, d, b+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	if aa != 0 {
		goto g
	}
	ac = *I(p.Add(a, v(u(l0))+36))
	ad = Fn15676(m, ac, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	y = b + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z == 0 {
		goto h
	}
	aM = Fn15674(m, z)
	a = m.M
	Fn9018(m, aM, 20)
	a = m.M
h:
	*I(p.Add(a, v(u(y))+4)) = 0
	aN = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	m.T0[aO].(func(*base.Module, i))(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	A = b + 12
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if B == 0 {
		goto i
	}
	aQ = Fn15674(m, B)
	a = m.M
	Fn9018(m, aQ, 20)
	a = m.M
i:
	*I(p.Add(a, v(u(A))+4)) = 0
	C = b + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == 0 {
		goto j
	}
	aR = Fn15674(m, D)
	a = m.M
	Fn9018(m, aR, 20)
	a = m.M
j:
	*I(p.Add(a, v(u(C))+4)) = 0
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aS {
		goto k
	}
	aT = *I(p.Add(a, v(u(c))+24))
	aU = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
k:
	aV = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aV {
		goto l
	}
	aW = *I(p.Add(a, v(u(c))+12))
	aX = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
l:
	aY = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aY {
		goto m
	}
	aZ = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
m:
	E = *I(p.Add(a, v(u(l0))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a2 = *I(p.Add(a, v(u(b))+80))
	*I(p.Add(a, u(E))) = a1 | a2
	a3 = *I(p.Add(a, v(u(l0))+16))
	Fn15113(m, b+56, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+20))
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17822432, 4)))
	Fn15111(m, b+56, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(l0))+24))
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 17822436, 4)))
	Fn15111(m, b+56, a8, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l0))+32))
	Fn15123(m, b+56, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.G0 = b + 288
	return
a:
	return
g:
	q = b + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == 0 {
		goto n
	}
	ax = Fn15674(m, r)
	a = m.M
	Fn9018(m, ax, 20)
	a = m.M
n:
	*I(p.Add(a, v(u(q))+4)) = 0
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = b + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == 0 {
		goto o
	}
	aB = Fn15674(m, t)
	a = m.M
	Fn9018(m, aB, 20)
	a = m.M
o:
	*I(p.Add(a, v(u(s))+4)) = 0
	w = b + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == 0 {
		goto p
	}
	aC = Fn15674(m, x)
	a = m.M
	Fn9018(m, aC, 20)
	a = m.M
p:
	*I(p.Add(a, v(u(w))+4)) = 0
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, v(u(c))+24))
	aF = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
q:
	aG = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aG {
		goto r
	}
	aH = *I(p.Add(a, v(u(c))+12))
	aI = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
r:
	aJ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aJ {
		goto s
	}
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
s:
	goto b
c:
	an = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ao {
		goto t
	}
	ap = *I(p.Add(a, v(u(c))+24))
	aq = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
t:
	ar = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ar {
		goto u
	}
	as = *I(p.Add(a, v(u(c))+12))
	at = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, as, at&2147483647)
	a = m.M
u:
	au = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < au {
		goto v
	}
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
d:
	ak = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = b + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		goto w
	}
	al = Fn15674(m, l)
	a = m.M
	Fn9018(m, al, 20)
	a = m.M
w:
	*I(p.Add(a, v(u(k))+4)) = 0
	n = b + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == 0 {
		goto x
	}
	am = Fn15674(m, o)
	a = m.M
	Fn9018(m, am, 20)
	a = m.M
x:
	*I(p.Add(a, v(u(n))+4)) = 0
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto c
e:
	af = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = b + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		goto y
	}
	ag = Fn15674(m, h)
	a = m.M
	Fn9018(m, ag, 20)
	a = m.M
y:
	*I(p.Add(a, v(u(g))+4)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	m.T0[ai].(func(*base.Module, i))(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto d
	goto a
}
func Fn15877(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var w, ag, H, c, K, L, N, O, P, Q, n, x, l, y, z, R i
	var A, C, ah, ai, aj, ak, al, T, am, an, ao, U, s, o, V, D i
	var ap, W, aq, E, X, ar, as, at, au, Y, av, Z, aw, e, ax, ay i
	var az, aA, aB, aa, aC, ab, aD, f, aE, aF, aG, aH, aI, g, aJ, aK i
	var aL, aM, aN, q, aO, aP, h, aQ, aR, aS, aT, aU, k, aV, aW, aX i
	var aY, aZ, ac, t, r, ad, F, a0, ae, a1, G, af, a2, a3, a4 i
	var d, a5, a6 j
	_, _ = at, a3
	w = 0
	ag = m.G0
	H = 32
	c = ag - H
	m.G0 = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, u(l0))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = d
	*I(p.Add(a, v(u(l0))+40)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = d
	*I(p.Add(a, v(u(l0))+100)) = 1065353216
	K = l0 + 20
	*I(p.Add(a, v(u(l0))+16)) = K
	L = l0 + H
	*I(p.Add(a, v(u(l0))+28)) = L
	N = l0 + 48
	*I(p.Add(a, v(u(l0))+44)) = N
	O = l0 + 64
	*I(p.Add(a, v(u(l0))+60)) = O
	P = l0 + 76
	*I(p.Add(a, v(u(l0))+72)) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = w
	*I(p.Add(a, v(u(l0))+116)) = 9968728
	Q = l0 + 108
	*I(p.Add(a, v(u(l0))+104)) = Q
	n = l0 + 116
	x = l0 + 104
	l = l0 + 84
	y = l0 + 72
	z = l0 + 60
	R = l0 + 44
	A = l0 + 28
	C = l0 + 16
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(ah)
	*I(p.Add(a, v(u(c))+20)) = 1
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = aj
	ak = Fn15792(m, c+16, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
	T = Fn15790(m, l1+564, l1+100, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	Fn15200(m, T, l1+836, l0+56, C, A, l0+40, z, y, c+4, l, x, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 4
	ac = c + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if r == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if r == ad {
		G = r
		af = t
		goto e
	}
	F = ad + -40
f:
	a0 = Fn15513(m, F)
	a = m.M
	if r != a0 {
		F = F + -40
		goto f
	}
	ae = *I(p.Add(a, u(ac)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	G = a1
	af = ae
e:
	*I(p.Add(a, v(u(t))+4)) = r
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	Fn9018(m, G, a2-G)
	a = m.M
b:
	a3 = Fn15793(m, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	m.G0 = c + 32
	return l0
a:
	as = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn15793(m, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if Y == 0 {
		goto g
	}
	av = Fn15674(m, Y)
	a = m.M
	Fn9018(m, av, 20)
	a = m.M
g:
	*I(p.Add(a, v(u(n))+4)) = 0
	Z = *I(p.Add(a, v(u(n))+4))
	if Z == 0 {
		goto h
	}
	aw = Fn15674(m, Z)
	a = m.M
	Fn9018(m, aw, 20)
	a = m.M
h:
	*I(p.Add(a, v(u(n))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if e == 0 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15220(m, x, ax)
	a = m.M
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn15220(m, x, ay)
	a = m.M
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < az {
		goto j
	}
	aA = *I(p.Add(a, v(u(e))+16))
	aB = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
j:
	Fn9018(m, e, 32)
	a = m.M
i:
	aa = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn15409(m, l, aC)
	a = m.M
	ab = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aa
	if ab == aa {
		goto k
	}
	aD = *I(p.Add(a, v(u(l))+4))
	Fn9018(m, ab, aD<<2)
	a = m.M
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if f == 0 {
		goto l
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn15122(m, y, aE)
	a = m.M
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn15122(m, y, aF)
	a = m.M
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < aG {
		goto m
	}
	aH = *I(p.Add(a, v(u(f))+16))
	aI = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
m:
	Fn9018(m, f, 32)
	a = m.M
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if g == 0 {
		goto n
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn15122(m, z, aJ)
	a = m.M
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn15122(m, z, aK)
	a = m.M
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
	if -1 < aL {
		goto o
	}
	aM = *I(p.Add(a, v(u(g))+16))
	aN = *I(p.Add(a, v(u(g))+24))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
o:
	Fn9018(m, g, 32)
	a = m.M
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if q == 0 {
		goto p
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn15222(m, R, aO)
	a = m.M
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn15222(m, R, aP)
	a = m.M
	Fn15335(m, q+16)
	a = m.M
	Fn9018(m, q, 48)
	a = m.M
p:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if h == 0 {
		goto q
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn15122(m, A, aQ)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn15122(m, A, aR)
	a = m.M
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if -1 < aS {
		goto r
	}
	aT = *I(p.Add(a, v(u(h))+16))
	aU = *I(p.Add(a, v(u(h))+24))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
r:
	Fn9018(m, h, 32)
	a = m.M
q:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if k == 0 {
		goto s
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn15122(m, C, aV)
	a = m.M
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn15122(m, C, aW)
	a = m.M
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 27, 1))))
	if -1 < aX {
		goto t
	}
	aY = *I(p.Add(a, v(u(k))+16))
	aZ = *I(p.Add(a, v(u(k))+24))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
t:
	Fn9018(m, k, 32)
	a = m.M
s:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
c:
	return 0
d:
	ao = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 4
	U = c + 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if o == 0 {
		goto u
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if o == V {
		E = o
		X = s
		goto v
	}
	D = V + -40
w:
	ap = Fn15513(m, D)
	a = m.M
	if o != ap {
		D = D + -40
		goto w
	}
	W = *I(p.Add(a, u(U)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	E = aq
	X = W
v:
	*I(p.Add(a, v(u(s))+4)) = o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Fn9018(m, E, ar-E)
	a = m.M
u:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn15907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, k, aa, l, n, o, q, ab, ac, ad, ae, d, r, af, s i
	var t, w, x, ag, ah, ai, aj, c, y, ak, z, A, B, C, al, am i
	var an, ao, e, D, ap, E, F, G, H, aq, ar, as, at, f, J, au i
	var K, L, N, O, av, aw, ax, ay, g, P, az, Q, R, S, T, aA i
	var aB, aC, aD, h, U, aE, V, W, X, Y, aF, aG, aH, aI, j i
	Z = m.G0
	b = Z - 48
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if aa == 0 {
		if k == 0 {
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			d = base.B2i32(u(ae) < u(ad))
		} else {
			d = 0
		}
	} else {
		if k != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			if l == n {
				o = *I(p.Add(a, v(u(l1))+12))
				q = *I(p.Add(a, v(u(l0))+12))
				if o == q {
					ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					d = base.B2i32(u(ac) < u(ab))
				} else {
					d = base.B2i32(q < o)
				}
			} else {
				d = base.B2i32(l < n)
			}
		} else {
			d = 1
		}
	}
	r = *I(p.Add(a, v(u(l1))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if af == 0 {
		if r == 0 {
			ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			c = base.B2i32(u(aj) < u(ai))
		} else {
			c = 0
		}
	} else {
		if r != 0 {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			if s == t {
				w = *I(p.Add(a, v(u(l2))+12))
				x = *I(p.Add(a, v(u(l1))+12))
				if w == x {
					ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					c = base.B2i32(u(ah) < u(ag))
				} else {
					c = base.B2i32(x < w)
				}
			} else {
				c = base.B2i32(s < t)
			}
		} else {
			c = 1
		}
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, b+12, l0, i(36))
			base.MemoryCopy(m, l0, l1, i(36))
			base.MemoryCopy(m, l1, b+12, i(36))
			D = *I(p.Add(a, v(u(l1))+8))
			ap = *I(p.Add(a, v(u(l2))+8))
			if ap == 0 {
				if D == 0 {
					as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					f = base.B2i32(u(at) < u(as))
				} else {
					f = 0
				}
			} else {
				if D != 0 {
					E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					if E == F {
						G = *I(p.Add(a, v(u(l2))+12))
						H = *I(p.Add(a, v(u(l1))+12))
						if G == H {
							aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
							ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
							f = base.B2i32(u(ar) < u(aq))
						} else {
							f = base.B2i32(H < G)
						}
					} else {
						f = base.B2i32(E < F)
					}
				} else {
					f = 1
				}
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+12, l1, i(36))
				base.MemoryCopy(m, l1, l2, i(36))
				base.MemoryCopy(m, l2, b+12, i(36))
			}
		} else {
			base.MemoryCopy(m, b+12, l0, i(36))
			base.MemoryCopy(m, l0, l2, i(36))
			base.MemoryCopy(m, l2, b+12, i(36))
		}
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, b+12, l1, i(36))
			base.MemoryCopy(m, l1, l2, i(36))
			base.MemoryCopy(m, l2, b+12, i(36))
			y = *I(p.Add(a, v(u(l0))+8))
			ak = *I(p.Add(a, v(u(l1))+8))
			if ak == 0 {
				if y == 0 {
					an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					e = base.B2i32(u(ao) < u(an))
				} else {
					e = 0
				}
			} else {
				if y != 0 {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if z == A {
						B = *I(p.Add(a, v(u(l1))+12))
						C = *I(p.Add(a, v(u(l0))+12))
						if B == C {
							al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
							am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
							e = base.B2i32(u(am) < u(al))
						} else {
							e = base.B2i32(C < B)
						}
					} else {
						e = base.B2i32(z < A)
					}
				} else {
					e = 1
				}
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b+12, l0, i(36))
				base.MemoryCopy(m, l0, l1, i(36))
				base.MemoryCopy(m, l1, b+12, i(36))
			}
		}
	}
	J = *I(p.Add(a, v(u(l2))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if au == 0 {
		if J == 0 {
			ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
			ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			g = base.B2i32(u(ay) < u(ax))
		} else {
			g = 0
		}
	} else {
		if J != 0 {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			if K == L {
				N = *I(p.Add(a, v(u(l3))+12))
				O = *I(p.Add(a, v(u(l2))+12))
				if N == O {
					av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
					aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					g = base.B2i32(u(aw) < u(av))
				} else {
					g = base.B2i32(O < N)
				}
			} else {
				g = base.B2i32(K < L)
			}
		} else {
			g = 1
		}
	}
	if g == 0 {
	} else {
		base.MemoryCopy(m, b+12, l2, i(36))
		base.MemoryCopy(m, l2, l3, i(36))
		base.MemoryCopy(m, l3, b+12, i(36))
		P = *I(p.Add(a, v(u(l1))+8))
		az = *I(p.Add(a, v(u(l2))+8))
		if az == 0 {
			if P == 0 {
				aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				h = base.B2i32(u(aD) < u(aC))
			} else {
				h = 0
			}
		} else {
			if P != 0 {
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
				R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				if Q == R {
					S = *I(p.Add(a, v(u(l2))+12))
					T = *I(p.Add(a, v(u(l1))+12))
					if S == T {
						aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
						aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
						h = base.B2i32(u(aB) < u(aA))
					} else {
						h = base.B2i32(T < S)
					}
				} else {
					h = base.B2i32(Q < R)
				}
			} else {
				h = 1
			}
		}
		if h == 0 {
		} else {
			base.MemoryCopy(m, b+12, l1, i(36))
			base.MemoryCopy(m, l1, l2, i(36))
			base.MemoryCopy(m, l2, b+12, i(36))
			U = *I(p.Add(a, v(u(l0))+8))
			aE = *I(p.Add(a, v(u(l1))+8))
			if aE == 0 {
				if U == 0 {
					aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					j = base.B2i32(u(aI) < u(aH))
				} else {
					j = 0
				}
			} else {
				if U != 0 {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if V == W {
						X = *I(p.Add(a, v(u(l1))+12))
						Y = *I(p.Add(a, v(u(l0))+12))
						if X == Y {
							aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
							aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
							j = base.B2i32(u(aG) < u(aF))
						} else {
							j = base.B2i32(Y < X)
						}
					} else {
						j = base.B2i32(V < W)
					}
				} else {
					j = 1
				}
			}
			if j == 0 {
			} else {
				base.MemoryCopy(m, b+12, l0, i(36))
				base.MemoryCopy(m, l0, l1, i(36))
				base.MemoryCopy(m, l1, b+12, i(36))
			}
		}
	}
	m.G0 = b + 48
	return
}
func Fn15910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, k, aa, l, n, o, q, ab, ac, ad, ae, d, r, af, s i
	var t, w, x, ag, ah, ai, aj, c, y, ak, z, A, B, C, al, am i
	var an, ao, e, D, ap, E, F, G, H, aq, ar, as, at, f, J, au i
	var K, L, N, O, av, aw, ax, ay, g, P, az, Q, R, S, T, aA i
	var aB, aC, aD, h, U, aE, V, W, X, Y, aF, aG, aH, aI, j i
	Z = m.G0
	b = Z - 64
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if aa == 0 {
		if k == 0 {
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			d = base.B2i32(u(ae) < u(ad))
		} else {
			d = 0
		}
	} else {
		if k != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			if l == n {
				o = *I(p.Add(a, v(u(l1))+12))
				q = *I(p.Add(a, v(u(l0))+12))
				if o == q {
					ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					d = base.B2i32(u(ac) < u(ab))
				} else {
					d = base.B2i32(q < o)
				}
			} else {
				d = base.B2i32(l < n)
			}
		} else {
			d = 1
		}
	}
	r = *I(p.Add(a, v(u(l1))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if af == 0 {
		if r == 0 {
			ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			c = base.B2i32(u(aj) < u(ai))
		} else {
			c = 0
		}
	} else {
		if r != 0 {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			if s == t {
				w = *I(p.Add(a, v(u(l2))+12))
				x = *I(p.Add(a, v(u(l1))+12))
				if w == x {
					ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					c = base.B2i32(u(ah) < u(ag))
				} else {
					c = base.B2i32(x < w)
				}
			} else {
				c = base.B2i32(s < t)
			}
		} else {
			c = 1
		}
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, b+4, l0, i(60))
			base.MemoryCopy(m, l0, l1, i(57))
			base.MemoryCopy(m, l1, b+4, i(57))
			D = *I(p.Add(a, v(u(l1))+8))
			ap = *I(p.Add(a, v(u(l2))+8))
			if ap == 0 {
				if D == 0 {
					as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					f = base.B2i32(u(at) < u(as))
				} else {
					f = 0
				}
			} else {
				if D != 0 {
					E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					if E == F {
						G = *I(p.Add(a, v(u(l2))+12))
						H = *I(p.Add(a, v(u(l1))+12))
						if G == H {
							aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
							ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
							f = base.B2i32(u(ar) < u(aq))
						} else {
							f = base.B2i32(H < G)
						}
					} else {
						f = base.B2i32(E < F)
					}
				} else {
					f = 1
				}
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+4, l1, i(60))
				base.MemoryCopy(m, l1, l2, i(57))
				base.MemoryCopy(m, l2, b+4, i(57))
			}
		} else {
			base.MemoryCopy(m, b+4, l0, i(60))
			base.MemoryCopy(m, l0, l2, i(57))
			base.MemoryCopy(m, l2, b+4, i(57))
		}
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, b+4, l1, i(60))
			base.MemoryCopy(m, l1, l2, i(57))
			base.MemoryCopy(m, l2, b+4, i(57))
			y = *I(p.Add(a, v(u(l0))+8))
			ak = *I(p.Add(a, v(u(l1))+8))
			if ak == 0 {
				if y == 0 {
					an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					e = base.B2i32(u(ao) < u(an))
				} else {
					e = 0
				}
			} else {
				if y != 0 {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if z == A {
						B = *I(p.Add(a, v(u(l1))+12))
						C = *I(p.Add(a, v(u(l0))+12))
						if B == C {
							al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
							am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
							e = base.B2i32(u(am) < u(al))
						} else {
							e = base.B2i32(C < B)
						}
					} else {
						e = base.B2i32(z < A)
					}
				} else {
					e = 1
				}
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b+4, l0, i(60))
				base.MemoryCopy(m, l0, l1, i(57))
				base.MemoryCopy(m, l1, b+4, i(57))
			}
		}
	}
	J = *I(p.Add(a, v(u(l2))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if au == 0 {
		if J == 0 {
			ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
			ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			g = base.B2i32(u(ay) < u(ax))
		} else {
			g = 0
		}
	} else {
		if J != 0 {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			if K == L {
				N = *I(p.Add(a, v(u(l3))+12))
				O = *I(p.Add(a, v(u(l2))+12))
				if N == O {
					av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
					aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					g = base.B2i32(u(aw) < u(av))
				} else {
					g = base.B2i32(O < N)
				}
			} else {
				g = base.B2i32(K < L)
			}
		} else {
			g = 1
		}
	}
	if g == 0 {
	} else {
		base.MemoryCopy(m, b+4, l2, i(60))
		base.MemoryCopy(m, l2, l3, i(57))
		base.MemoryCopy(m, l3, b+4, i(57))
		P = *I(p.Add(a, v(u(l1))+8))
		az = *I(p.Add(a, v(u(l2))+8))
		if az == 0 {
			if P == 0 {
				aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				h = base.B2i32(u(aD) < u(aC))
			} else {
				h = 0
			}
		} else {
			if P != 0 {
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
				R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				if Q == R {
					S = *I(p.Add(a, v(u(l2))+12))
					T = *I(p.Add(a, v(u(l1))+12))
					if S == T {
						aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
						aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
						h = base.B2i32(u(aB) < u(aA))
					} else {
						h = base.B2i32(T < S)
					}
				} else {
					h = base.B2i32(Q < R)
				}
			} else {
				h = 1
			}
		}
		if h == 0 {
		} else {
			base.MemoryCopy(m, b+4, l1, i(60))
			base.MemoryCopy(m, l1, l2, i(57))
			base.MemoryCopy(m, l2, b+4, i(57))
			U = *I(p.Add(a, v(u(l0))+8))
			aE = *I(p.Add(a, v(u(l1))+8))
			if aE == 0 {
				if U == 0 {
					aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					j = base.B2i32(u(aI) < u(aH))
				} else {
					j = 0
				}
			} else {
				if U != 0 {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if V == W {
						X = *I(p.Add(a, v(u(l1))+12))
						Y = *I(p.Add(a, v(u(l0))+12))
						if X == Y {
							aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
							aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
							j = base.B2i32(u(aG) < u(aF))
						} else {
							j = base.B2i32(Y < X)
						}
					} else {
						j = base.B2i32(V < W)
					}
				} else {
					j = 1
				}
			}
			if j == 0 {
			} else {
				base.MemoryCopy(m, b+4, l0, i(60))
				base.MemoryCopy(m, l0, l1, i(57))
				base.MemoryCopy(m, l1, b+4, i(57))
			}
		}
	}
	m.G0 = b + 64
	return
}
func Fn18324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, k, y, l, z, A, C, D, E, n, h, F, o, G, H i
	var K, L, N, q, O, P, Q, R, T, U, d, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, f, ag, r, ah, s, ai, aj, ak, al, e i
	var am, an, ao, ap, aq, ar, as, at, t, au, av, aw, ax, ay, az, aA i
	var aB, w, aC, g i
	var aD, aE, aF j
	_, _, _ = K, ag, aj
	x = m.G0
	c = x - 64
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if k != 1 {
		n = k
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 244, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+128))
	n = E
c:
	h = 0
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(h)
	*I(p.Add(a, v(u(c))+56)) = h
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	if n != 0 {
		goto f
	}
	F = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 3580, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = Fn28756(m, l1, o+3484, G, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = l1
b:
	m.G0 = c + 64
	return g
g:
	av = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < av {
		goto h
	}
	aw = *I(p.Add(a, v(u(c))+32))
	ax = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
h:
	ay = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < ay {
		goto i
	}
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, az, aA&2147483647)
	a = m.M
i:
	aB = i(*B(p.Add(a, v(u(c))+60)))
	if aB != 1 {
		g = l1
		goto b
	}
	w = 0
	*I(p.Add(a, v(u(c))+56)) = w
	*B(p.Add(a, v(u(c))+60)) = b(w)
	aC = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aC)
	a = m.M
	g = l1
	goto b
a:
	as = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if at != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(c))+56)) = t
	*B(p.Add(a, v(u(c))+60)) = b(t)
	au = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, au)
	a = m.M
j:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
d:
	return 0
k:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto l
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
l:
	af = *I(p.Add(a, v(u(c))+20))
	f = i(*S(p.Add(a, v(u(c))+31)))
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto m
	}
	r = c + 20
n:
	ah = *I(p.Add(a, v(u(c))+24))
	if f < 0 {
		goto o
	}
	s = f
p:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aj = Fn28756(m, l1, r, s, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto q
	}
	goto g
e:
	ab = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	g = 0
	goto b
f:
	N = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 144, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, q, c+44)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn11009(m, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = Fn9646(m, c+8, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15199(m, c+20, d)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto k
	}
	X = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto r
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
q:
	al = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 20
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < am {
		goto s
	}
	an = *I(p.Add(a, v(u(e))+12))
	ao = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, an, ao&2147483647)
	a = m.M
s:
	ap = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < ap {
		goto t
	}
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
m:
	r = af
	goto n
o:
	s = ah
	goto p
}
func Fn18325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, k, y, l, z, A, C, D, E, n, h, F, o, G, H i
	var K, L, N, q, O, P, Q, R, T, U, d, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, f, ag, r, ah, s, ai, aj, ak, al, e i
	var am, an, ao, ap, aq, ar, as, at, t, au, av, aw, ax, ay, az, aA i
	var aB, w, aC, g i
	var aD, aE, aF j
	_, _, _ = K, ag, aj
	x = m.G0
	c = x - 64
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if k != 1 {
		n = k
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 244, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+128))
	n = E
c:
	h = 0
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(h)
	*I(p.Add(a, v(u(c))+56)) = h
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	if n != 0 {
		goto f
	}
	F = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4204, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = Fn28756(m, l1, o+3948, G, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = l1
b:
	m.G0 = c + 64
	return g
g:
	av = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < av {
		goto h
	}
	aw = *I(p.Add(a, v(u(c))+32))
	ax = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
h:
	ay = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < ay {
		goto i
	}
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, az, aA&2147483647)
	a = m.M
i:
	aB = i(*B(p.Add(a, v(u(c))+60)))
	if aB != 1 {
		g = l1
		goto b
	}
	w = 0
	*I(p.Add(a, v(u(c))+56)) = w
	*B(p.Add(a, v(u(c))+60)) = b(w)
	aC = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aC)
	a = m.M
	g = l1
	goto b
a:
	as = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if at != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(c))+56)) = t
	*B(p.Add(a, v(u(c))+60)) = b(t)
	au = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, au)
	a = m.M
j:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
d:
	return 0
k:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto l
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
l:
	af = *I(p.Add(a, v(u(c))+32))
	f = i(*S(p.Add(a, v(u(c))+43)))
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto m
	}
	r = c + 32
n:
	ah = *I(p.Add(a, v(u(c))+36))
	if f < 0 {
		goto o
	}
	s = f
p:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aj = Fn28756(m, l1, r, s, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto q
	}
	goto g
e:
	ab = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	g = 0
	goto b
f:
	N = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 144, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, q, c+44)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn11009(m, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = Fn9646(m, c+8, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15199(m, c+20, d)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto k
	}
	X = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto r
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
q:
	al = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 20
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < am {
		goto s
	}
	an = *I(p.Add(a, v(u(e))+12))
	ao = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, an, ao&2147483647)
	a = m.M
s:
	ap = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < ap {
		goto t
	}
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
m:
	r = af
	goto n
o:
	s = ah
	goto p
}
func Fn18738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, h, R, c, T, d, V, W, x, k, X, Y, l, Z i
	var aa, n, ab, ac, o, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, y, as, z, at, au, e, f, g, A, C, av, D i
	var q, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, E, aH, aI, aJ i
	var aK, r, F, G, aL, s, J, t, K, L, aM, w, N, O i
	var aN, aO, aP, aQ j
	_, _ = au, ax
	P = m.G0
	b = P - 48
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17901740, 4)))
	c = Fn16377(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	d = 0
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 364, 4)))
	if u(V) <= u(d) {
		goto k
	}
	W = *I(p.Add(a, v(u(h))+112))
	x = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(W+d<<(uint(x)%32))), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if X&-2 == x {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	Y = *I(p.Add(a, v(u(l1))+12))
	l = Fn9646(m, b+32, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+16))
	n = Fn9646(m, b+20, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	o = Fn9646(m, b+8, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	ae = Fn18739(m, l0, l, n, o, b+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	ay = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < ay {
		goto m
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aA = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, az, aA&2147483647)
	a = m.M
m:
	aB = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < aB {
		goto n
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aD = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
n:
	aE = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aE {
		goto o
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aG = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
o:
	if ae != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(b))+44))
	if E == 0 {
		goto e
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 2))))
	aI = Fn16381(m, c, aH, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto b
	}
e:
	d = d + 1
	goto j
h:
	m.G0 = b + 48
	return O
d:
	O = 1
	goto h
c:
	return 0
b:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = t
	K = 18399584
	*I(p.Add(a, v(u(c))+8)) = K
	*I(p.Add(a, v(u(c))+4)) = K
	L = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = t
	aM = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = aM
	if L == t {
		goto p
	}
	w = L
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, w)
	a = m.M
	if N != 0 {
		w = N
		goto q
	}
p:
	goto d
a:
	aK = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = r
	F = 18399584
	*I(p.Add(a, v(u(c))+8)) = F
	*I(p.Add(a, v(u(c))+4)) = F
	G = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = r
	aL = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = aL
	if G == r {
		goto r
	}
	s = G
s:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	if J != 0 {
		s = J
		goto s
	}
r:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto c
k:
	y = 17903192
	as = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if as&15 != 0 {
		goto t
	}
	z = 0
	at = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if at == z {
		goto u
	}
t:
	au = Fn9547(m, y, 0)
	a = m.M
u:
	e = *I(p.Add(a, u(h)))
	f = 0
	g = e
v:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		goto w
	}
	C = f + 1
	if C != 16 {
		f = C
		g = g + 4
		goto v
	}
x:
	ax = Fn9550(m, 17903192)
	a = m.M
	if A != 0 {
		goto b
	}
	O = 0
	goto h
f:
	ao = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ap {
		goto y
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ar = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	ak = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < al {
		goto z
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	an = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, am, an&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto f
l:
	ag = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < ah {
		goto A
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aj = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto g
w:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	D = e + av<<2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if q == 0 {
		goto i
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if aw != 0 {
		goto i
	}
	Fn16379(m, q)
	a = m.M
	*I(p.Add(a, u(D))) = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = f
	*I(p.Add(a, u(g))) = c
	*I(p.Add(a, v(u(e))+64)) = f
	goto x
}
func Fn19006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, E, c, F, h, G, H, K, k, f, L, l, n, N, O, P i
	var o, Q, q, r, s, t, e, w, x, y, z, R, S, T, U, A i
	var g, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag j
	var ah d
	_ = S
	C = 0
	E = m.G0
	c = E - 256
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(C)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(F-h) < 88 {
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
	m.G0 = c + 256
	return g
d:
	G = Fn52150(m, l1, 88)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		k = G
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	if W == 0 {
		goto g
	}
	*I(p.Add(a, v(u(f))+80)) = 0
g:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
f:
	f = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 8))) = 0
	*I(p.Add(a, v(u(f))+72)) = l1
	*I(p.Add(a, u(f))) = 10110800
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4))) = l
	n = f + 72
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	O = Fn19007(m, n, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	Q = *I(p.Add(a, v(u(l0))+80))
	q = c + 204
	r = c + 148
	s = c + 36
	t = c + 92
	e = o
h:
	if e == o+Q<<7 {
		goto i
	}
	w = e + 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = Y
	x = e + 20
	base.MemoryCopy(m, t, x, i(36))
	y = e + 64
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = t
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	*J(p.Add(a, v(u(c))+16)) = aa
	z = e + 76
	base.MemoryCopy(m, s, z, i(36))
	*I(p.Add(a, v(u(c))+32)) = s
	ab = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = ab
	ac = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = ac
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8)))
	base.MemoryCopy(m, r, x, i(36))
	ae = *J(p.Add(a, v(u(e))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ae
	af = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = r
	base.MemoryCopy(m, q, z, i(36))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = ad
	*D(p.Add(a, v(u(c))+240)) = ah
	*I(p.Add(a, v(u(c))+200)) = q
	R = i(*B(p.Add(a, v(u(c))+15)))
	if R != 0 {
		g = l
		goto a
	}
	S = Fn19008(m, n, c+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	e = e + 128
	goto h
i:
	U = i(*B(p.Add(a, v(u(c))+15)))
	if U != 0 {
		goto j
	}
	A = f
k:
	g = A
	goto a
j:
	A = 0
	goto k
}
func Fn19392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f j
	var t, c, g, h, w, x, y, z, A, C, D, l, E, F, G, H i
	var K, L, N, O, P, Q, R, S, T, U, n, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, o, ah, ai, aj, ak, al, am, an, q i
	var r, s, ao, d i
	e = 0
	t = m.G0
	c = t - 640
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	if f&8388608 == e {
		goto e
	}
	g = 17
f:
	h = g | i(u(base.I32_wrap_i64(f))>>19)&96
	switch l4 + -10 {
	case 0, 4:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
b:
	if l5 == 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	am = Fn25226(m, c+20, 512, l1, l2, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+532)) = am
	if l4 == 11 {
		goto j
	}
	q = 927802
k:
	if l4 == 10 {
		goto l
	}
	r = q
m:
	*I(p.Add(a, u(c))) = r
	*I(p.Add(a, v(u(c))+4)) = c + 20
	s = 0
	Fn52178(m, 1525, s, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = s
c:
	m.G0 = c + 640
	return d
e:
	g = 1
	goto f
d:
	d = 0
	goto c
h:
	ab = Fn27274(m, l3, l1, l2, c+536, 0, c+576)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(c))+568))
	if ad != 2 {
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+576))
	if ae != 0 {
		goto b
	}
	Fn25231(m, l0, l3, c+576)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+12))
	o = Fn9693(m, 256, ag, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(c))+580))
	aj = Fn19395(m, o, c+536, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = aj
	goto c
i:
	H = Fn27275(m, l3, l1, l2, c+536, h, c+576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn27277(m, l0, c+576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+568))
	if N&-3 != 1 {
		goto b
	}
	O = *I(p.Add(a, v(u(c))+576))
	if O != 0 {
		goto b
	}
	Fn25231(m, l0, l3, c+576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6328, 1))) = b(Q)
	R = *I(p.Add(a, v(u(l0))+1764))
	S = Fn28349(m, R, c+536)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+12))
	n = Fn9693(m, 256, U, 9685386)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	W = 1
	*B(p.Add(a, v(u(l0))+v(k[5]))) = b(W)
	X = *I(p.Add(a, v(u(c))+580))
	Y = *I(p.Add(a, v(u(l0))+1764))
	Z = Fn19394(m, n, c+536, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto c
g:
	w = Fn27275(m, l3, l1, l2, c+536, h, c+576)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn27277(m, l0, c+576)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+568))
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(c))+576))
	if A != 0 {
		goto b
	}
	Fn25231(m, l0, l3, c+576)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+12))
	l = Fn9693(m, 256, D, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	F = Fn19393(m, l, c+536)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		d = F
		goto c
	}
a:
	return 0
j:
	q = 927860
	goto k
l:
	r = 917621
	goto m
}
func Fn22125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, x, O, P, Q, R, o, y, S, T, z, A, C, D, d i
	var q, U, k, V, r, W, X, Y, c, g, E, Z, aa, ab, ac, ad i
	var ae, l, af, s, ag, ah, ai, f, aj, ak, al, am, F, an, t, w i
	var ao, ap, aq, ar, as, G, at, K, au, L, av, n i
	var aw, ax, ay j
	_ = aq
	N = m.G0
	e = N - 48
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if x != 0 {
		y = x
		goto d
	}
	if l1 != 0 {
		goto e
	}
	o = 1
f:
	*I(p.Add(a, v(u(l0))+264)) = o
	y = o
d:
	S = *I(p.Add(a, v(u(l0))+260))
	if 8192 < u(S*y) {
		goto g
	}
	T = m.G1
	z = T + 380
	A = 0
	C = l0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	q = 0
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	r = *I(p.Add(a, v(u(k))+4))
	if u(V-r) < 88 {
		goto j
	}
	*I(p.Add(a, v(u(k))+4)) = r + 88
	c = r
k:
	if c == 0 {
		goto l
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	E = 14814388
	*I(p.Add(a, u(c))) = E
	*I(p.Add(a, v(u(c))+8)) = g
	*I(p.Add(a, v(u(c))+12)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = g
	*J(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+16)) = c + 12
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, v(u(c))+24)) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = ax
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = Z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ay
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = aa
	*I(p.Add(a, v(u(c))+4)) = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = ac
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(g)
	*H(p.Add(a, v(u(c))+78)) = h(g)
	*H(p.Add(a, v(u(c))+76)) = h(ad)
	ae = *I(p.Add(a, u(z)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	if u(af-s) < 8 {
		goto m
	}
	*I(p.Add(a, v(u(l))+4)) = s + 8
	f = s
n:
	if f != 0 {
		goto o
	}
	aj = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 88
	Fn52178(m, 1037, 1024, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 1
b:
	m.G0 = e + 48
	return n
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		o = Q
		goto f
	}
a:
	return 0
g:
	L = 0
	Fn52178(m, 1499, L, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = 1
	goto b
p:
	n = 0
	goto b
c:
	K = A + 1
	au = *I(p.Add(a, v(u(l0))+260))
	if u(K) < u(au) {
		A = K
		C = D
		goto h
	}
	goto p
j:
	W = Fn52150(m, k, 88)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		c = W
		goto k
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = c
	al = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = f
	am = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = am + 1
	F = *I(p.Add(a, v(u(d))+48))
	an = Fn9478(m, F)
	a = m.M
	t = an + 8
	w = Fn28304(m, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if w != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = t
	Fn52178(m, 1037, 1024, e+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = 1
	goto b
m:
	ag = Fn52150(m, l, 8)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		f = ag
		goto n
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = q
	aq = Fn9423(m, w, t, 50684, e+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = w
	as = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, v(u(c))+68)) = as
	G = q + 1
	at = *I(p.Add(a, v(u(l0))+264))
	if u(G) < u(at) {
		q = G
		goto i
	}
	goto c
	goto c
}
func Fn22486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, F, c, G, H, J, h, K, j, k, l, n, L, N, O, P i
	var o, q, Q, R, S, T, U, V, W, X, r, Y, Z, aa, ab, ac i
	var s, e, t, ad, ae, af, ag, ah, w, ai, aj, d, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, x, az, aA, aB, y i
	var aC, aD, aE, aF, aG, aH, aI, aJ, z, aK, A, f, g, aL, aM, aN i
	var aO, aP, aQ, aR, aS, C, aT, aU, aV, D i
	_, _, _ = L, af, ap
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 280, 4)))
	c = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 116, 4)))
	h = m.T0[J].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	switch h + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if h != 12 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		goto b
	}
	l = k
	n = j
g:
	L = Fn22486(m, l, l1, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if O != 1 {
		goto h
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if P != 0 {
		goto c
	}
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q != 0 {
		l = q
		n = o
		goto g
	}
b:
	return 0
c:
	return 1
f:
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 668, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto i
	}
	s = 0
	e = s
	t = s
j:
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 668, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ah+e)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 280, 4)))
	d = m.T0[aj].(func(*base.Module, i) i)(m, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 116, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 2 {
		goto k
	}
	ap = Fn22486(m, d, l1, l2, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aA != 1 {
		goto l
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aB != 0 {
		goto c
	}
l:
	y = t + 1
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 668, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if u(y) < u(aE) {
		e = e + 4
		t = y
		goto j
	}
i:
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 672, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 19 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if z == A {
		goto b
	}
	f = z
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 116, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 1 {
		goto n
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 80, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, l1, g, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto o
	}
	C = l3
p:
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aT)
n:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aU != 1 {
		goto q
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aV != 0 {
		goto c
	}
q:
	D = *I(p.Add(a, u(f)))
	if D != A {
		f = D
		goto m
	}
	goto b
e:
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 1 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 80, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, l1, c, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto r
	}
	r = l3
s:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(Y)
	goto b
a:
	return 0
r:
	r = l2
	goto s
k:
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 116, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 1 {
		goto d
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 80, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, l1, d, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto t
	}
	x = l3
u:
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(az)
	goto d
t:
	x = l2
	goto u
o:
	C = l2
	goto p
}
func Fn23097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, w, c, x, y, d, z, A, C, D, E, F, G, J, K i
	var e, L, N, f, O, P, Q, R, T, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, g, k, l, ag, n, o, q, r, s, ah, ai, aj i
	var ak, al, am, an, ao j
	t = m.G0
	b = t - 832
	m.G0 = b
	base.MemoryFill(m, b+438, i(0), i(393))
	if l1 != 1 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = Fn11138(m, b, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	d = Fn11138(m, b+424, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	Fn50492(m, 1, c, d, b+438)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto g
	}
	ad = *I(p.Add(a, u(d)))
	Fn9058(m, ad)
	a = m.M
g:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ae {
		goto b
	}
	af = *I(p.Add(a, u(c)))
	Fn9058(m, af)
	a = m.M
b:
	base.MemoryFill(m, b+8, i(0), i(405))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 444, 1))))
	if u(g+-5) < 4 {
		goto h
	}
	if g != 15 {
		goto i
	}
h:
	k = i(*H(p.Add(a, v(u(b))+438)))
	l = i(*H(p.Add(a, v(u(b))+442)))
	o = l
	q = k
	r = k + l + 1
j:
	s = r & 65535
	if s == 0 {
		goto k
	}
	base.MemoryCopy(m, b+26, b+444, s)
k:
	*H(p.Add(a, v(u(b))+20)) = h(q)
	*H(p.Add(a, v(u(b))+24)) = h(o)
	*I(p.Add(a, v(u(b))+420)) = 284
	*I(p.Add(a, v(u(b))+416)) = 509695
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+4)) = 1
	*I(p.Add(a, u(b))) = l3
	ah = i(*H(p.Add(a, v(u(b))+440)))
	*H(p.Add(a, v(u(b))+22)) = h(ah)
	ao = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ai = Fn15017(m, l0+776, b, ao)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = b + 832
	return ai
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = Fn11138(m, b, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = Fn11138(m, b+424, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	Fn50492(m, 2, e, f, b+438)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto l
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto m
	}
	Z = *I(p.Add(a, u(f)))
	Fn9058(m, Z)
	a = m.M
m:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aa {
		goto b
	}
	ab = *I(p.Add(a, u(e)))
	Fn9058(m, ab)
	a = m.M
	goto b
a:
	return 0
c:
	F = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto n
	}
	J = *I(p.Add(a, u(c)))
	Fn9058(m, J)
	a = m.M
n:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
f:
	C = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto o
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
o:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto c
d:
	V = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto p
	}
	X = *I(p.Add(a, u(e)))
	Fn9058(m, X)
	a = m.M
p:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	Q = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < R {
		goto q
	}
	T = *I(p.Add(a, u(f)))
	Fn9058(m, T)
	a = m.M
q:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto d
i:
	ag = i(*H(p.Add(a, v(u(b))+442)))
	n = i(*H(p.Add(a, v(u(b))+438)))
	o = ag
	q = n
	r = n
	goto j
}
func Fn23870(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, h, D, k, E, F, G, l, d, H, K, L, N, O, P i
	var Q, R, T, V, W, X, Y, Z, n, aa, o, ab, ac, ad, ae, af i
	var q, r, ag, ah, s, t, w, ai, aj, ak, x, y, al, am, an, ao i
	var ap, z, e, aq, g, ar, f, as i
	var at, au, A j
	_, _, _ = F, ao, as
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 206
	*I(p.Add(a, v(u(c))+24)) = 516321
	*I(p.Add(a, v(u(c))+20)) = 17711096
	h = 17711096
	D = i(*B(p.Add(a, base.MemoryEA(m, 17711096, 0, 1))))
	if D&15 != 0 {
		goto e
	}
	k = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if E == k {
		goto f
	}
e:
	F = Fn9547(m, h, 0)
	a = m.M
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4260, 4)))
	d = Fn9646(m, c+8, 9359917)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 825, 1))))
	if K&128 != 0 {
		goto g
	}
	Fn15659(m, c+6, l, 859256, 23)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	W = i(*B(p.Add(a, v(u(c))+6)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
i:
	n = 1
	if W&n != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 859247
	Fn52178(m, 1227, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = n
b:
	as = Fn9550(m, 17711096)
	a = m.M
	m.G0 = c + 32
	return f
j:
	if al != 0 {
		f = x
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8964, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(aq+-3) < 2 {
		f = 0
		goto b
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = A
	g = 0
	*I(p.Add(a, v(u(e))+588)) = g
	*B(p.Add(a, v(u(e))+76)) = b(g)
	*I(p.Add(a, v(u(e))+72)) = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = A
	f = g
	goto b
a:
	an = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn12971(m, c+20)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto k
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
k:
	return 0
c:
	o = 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380704, 1))))
	if ab != o {
		goto d
	}
	ac = 0
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380706, 1))))
	if ad&1 == ac {
		goto d
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18380716, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if q < ae {
		goto l
	}
	r = q
m:
	if r == 0 {
		goto d
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18380728, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if s < ag {
		goto n
	}
	t = s
o:
	if t != 0 {
		goto p
	}
d:
	w = 0
	Fn52178(m, 3805, w, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = o
	goto b
g:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < R {
		goto c
	}
	T = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, T, V&2147483647)
	a = m.M
	goto c
h:
	N = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto q
	}
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
p:
	aj = Fn45016(m, 18380704)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = 1
	if aj != 0 {
		f = x
		goto b
	}
	y = 0
	al = Fn45001(m, 18380704, y, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
l:
	r = af
	goto m
n:
	t = ah
	goto o
}
func Fn25004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, g, q, c, r, s, t, w, x, y, z, A, B i
	var h, d, C, D, E, F, G, H, J, K, L, N, O, P, Q, R i
	var T, U, V, W, X, k, e, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, f, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, ay, az j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-48)), 0, 4)))
	g = l1 + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn11138(m, b+4, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto d
	}
	B = *I(p.Add(a, u(c)))
	Fn9058(m, B)
	a = m.M
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if h == 0 {
		goto e
	}
	d = Fn11138(m, b+4, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 68, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, l1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < R {
		goto g
	}
	T = *I(p.Add(a, u(d)))
	Fn9058(m, T)
	a = m.M
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 80, 4)))
	m.T0[W].(func(*base.Module, i, i))(m, l1, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if k == 0 {
		goto i
	}
	e = Fn11138(m, b+4, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 184, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, l1, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ai {
		goto b
	}
	aj = *I(p.Add(a, u(e)))
	Fn9058(m, aj)
	a = m.M
b:
	ak = *I(p.Add(a, v(u(l0))+32))
	f = Fn11138(m, b+4, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 92, 4)))
	m.T0[an].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto k
	}
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < as {
		goto l
	}
	at = *I(p.Add(a, u(f)))
	Fn9058(m, at)
	a = m.M
l:
	au = Fn50581(m, l1+-32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.G0 = b + 16
	return au
c:
	x = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto m
	}
	z = *I(p.Add(a, u(c)))
	Fn9058(m, z)
	a = m.M
m:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
a:
	return 0
e:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 84, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, l1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
f:
	G = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < H {
		goto n
	}
	J = *I(p.Add(a, u(d)))
	Fn9058(m, J)
	a = m.M
n:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
i:
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 188, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, l1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	ac = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ad {
		goto o
	}
	ae = *I(p.Add(a, u(e)))
	Fn9058(m, ae)
	a = m.M
o:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
k:
	ap = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aq {
		goto p
	}
	ar = *I(p.Add(a, u(f)))
	Fn9058(m, ar)
	a = m.M
p:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn25272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, g, Y, l, E, Z, aa, ab, ac, c, ad, F, ae, af, G, K i
	var ag, r, ah, ai, aj, ak, k, al, am, an, e, ao, L, ap, aq, ar i
	var as i
	var n, s, N, t, at, au, av, aw, w, x, o, O j
	var q, P, Q, R, y, f, ax, z, S, T, U, ay, V, W, X, az d
	var A d
	C = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	E = Y - l
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if Z != 1 {
		goto d
	}
	if u(E) < 136 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = l + 136
	c = l
f:
	if c != 0 {
		goto g
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	K = ad & -3
h:
	ag = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ag)
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = r
	*H(p.Add(a, v(u(c))+120)) = h(r)
	*J(p.Add(a, v(u(c))+112)) = 0
	*J(p.Add(a, v(u(c))+104)) = 1
	*I(p.Add(a, v(u(c))+96)) = l1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(ah)
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = ai
	aj = i(*B(p.Add(a, v(u(l1))+2)))
	ak = aj&2 | K
	*B(p.Add(a, v(u(c))+2)) = b(ak)
	k = *I(p.Add(a, v(u(c))+96))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	if base.F64_ge(q, d(0)) == r {
		y = d(-1)
		goto b
	}
	at = *J(p.Add(a, v(u(c))+112))
	P = base.F64_convert_i64_u(at)
	if base.F64_le(q, P) != 0 {
		y = d(0)
		goto b
	}
	au = *J(p.Add(a, v(u(c))+104))
	Q = base.F64_convert_i64_u(au)
	if base.F64_gt(q, Q) != 0 {
		goto i
	}
	R = q
j:
	y = base.F64_sub(R, P)
b:
	*D(p.Add(a, v(u(c))+56)) = y
	f = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 8)))
	if base.F64_lt(f, d(0)) == 0 {
		goto k
	}
	ax = *D(p.Add(a, v(u(k))+64))
	*D(p.Add(a, v(u(c))+64)) = ax
	A = d(-1e+12)
c:
	*D(p.Add(a, v(u(c))+72)) = A
	return c
d:
	if u(E) < 136 {
		goto l
	}
	*I(p.Add(a, v(u(g))+4)) = l + 136
	e = l
m:
	ao = 39
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(ao)
	w = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = w
	L = 0
	*I(p.Add(a, v(u(e))+112)) = L
	x = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = x
	o = 0
	*J(p.Add(a, v(u(e))+80)) = o
	*J(p.Add(a, v(u(e))+72)) = x
	*J(p.Add(a, v(u(e))+64)) = x
	O = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = O
	*I(p.Add(a, v(u(e))+48)) = L
	*J(p.Add(a, v(u(e))+40)) = o
	*J(p.Add(a, v(u(e))+32)) = w
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = O
	*J(p.Add(a, v(u(e))+4)) = o
	ap = 255
	*B(p.Add(a, v(u(e))+3)) = b(ap)
	*J(p.Add(a, v(u(e))+104)) = o
	*I(p.Add(a, v(u(e))+100)) = l2
	*I(p.Add(a, v(u(e))+96)) = l1
	aq = i(*B(p.Add(a, v(u(e))+2)))
	ar = aq & 252
	*B(p.Add(a, v(u(e))+2)) = b(ar)
	Fn13912(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return e
e:
	aa = Fn52150(m, g, 136)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = aa
		goto f
	}
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(F)
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = n
	s = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = s
	*J(p.Add(a, v(u(c))+80)) = n
	*J(p.Add(a, v(u(c))+72)) = s
	*J(p.Add(a, v(u(c))+64)) = s
	N = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = N
	*I(p.Add(a, v(u(c))+48)) = F
	*J(p.Add(a, v(u(c))+40)) = n
	t = 1
	*J(p.Add(a, v(u(c))+32)) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, v(u(c))+16)) = N
	*J(p.Add(a, v(u(c))+4)) = n
	ae = 255
	*B(p.Add(a, v(u(c))+3)) = b(ae)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = n
	af = i(*B(p.Add(a, v(u(c))+2)))
	G = af & -4
	*B(p.Add(a, v(u(c))+2)) = b(G)
	K = G
	goto h
i:
	R = Q
	goto j
k:
	z = *D(p.Add(a, v(u(k))+56))
	if base.F64_lt(z, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = f
		A = f
		goto c
	}
	av = *J(p.Add(a, v(u(c))+104))
	S = base.F64_div(base.F64_convert_i64_u(av), z)
	T = d(1)
	if base.F64_lt(S, T) != 0 {
		goto n
	}
	U = T
o:
	ay = *D(p.Add(a, v(u(k))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(U, base.F64_sub(ay, f)), f)
	aw = *J(p.Add(a, v(u(c))+112))
	V = base.F64_div(base.F64_convert_i64_u(aw), z)
	W = d(1)
	if base.F64_lt(V, W) != 0 {
		goto p
	}
	X = W
q:
	az = *D(p.Add(a, v(u(k))+64))
	A = base.F64_add(base.F64_mul(X, base.F64_sub(az, f)), f)
	goto c
n:
	U = S
	goto o
p:
	X = V
	goto q
l:
	al = Fn52150(m, g, 136)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		e = al
		goto m
	}
	m.ExcPending = 0
	m.G0 = C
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
func Fn25790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, w, x, y, z, n, h, A, o, q, C, j, r, e, D i
	var E, F, G, H, K, f, L, k, N, O, P, c, Q, R, S, T i
	var g, U, l, V, W, X, d, Y, Z, aa, s, ab, ac, ad, ae i
	_ = y
	t = m.G0
	b = t - 48
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	if w&8 != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
e:
	m.G0 = b + 48
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+32)) = x
	y = Fn25243(m, l1, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 14814388
	*I(p.Add(a, v(u(b))+20)) = n
	h = 0
	*I(p.Add(a, v(u(b))+28)) = h
	*I(p.Add(a, v(u(b))+24)) = b + 20
	*I(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, v(u(b))+16)) = h
	A = m.G1
	o = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, v(u(b))+12)) = b + 8
	if o == h {
		goto f
	}
	q = A + 380
	C = *I(p.Add(a, v(u(b))+36))
	j = C
	r = o << 2
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 111, 1))))
	if D&8 != 0 {
		goto h
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 616, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto i
	}
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(L-k) < 8 {
		goto j
	}
	*I(p.Add(a, v(u(f))+4)) = k + 8
	c = k
k:
	if c != 0 {
		goto l
	}
	Q = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 0
b:
	s = r + -4
	if s != 0 {
		j = j + 4
		r = s
		goto g
	}
f:
	ab = Fn25244(m, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ab
	ad = Fn25244(m, b+20)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ad
		goto e
	}
a:
	return
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(U-l) < 8 {
		goto m
	}
	*I(p.Add(a, v(u(g))+4)) = l + 8
	d = l
n:
	if d != 0 {
		goto o
	}
	Y = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
	goto b
j:
	N = Fn52150(m, f, 8)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto k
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
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	R = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	S = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = S + 1
	goto b
m:
	V = Fn52150(m, g, 8)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		d = V
		goto n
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
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	Z = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = d
	*I(p.Add(a, v(u(b))+12)) = d
	aa = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = aa + 1
	goto b
}
func Fn26296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, b, t, U, g, k, aA, w, l, n, aB, V, h, aC, aD, W i
	var f, e, aE, aF, x, aG, y, aH, aI, aJ, aK, c, X, z, Y, Z i
	var aL, aM, o, aa, ab, ac, A, B, ad, ae, C, aN, af, ag, D, E i
	var aO, F, G, ah, ai, aP, aQ, H, q, aj, r, aR, aS, ak, K, aT i
	var aU, al, aV, am, aW, an, L, ao, d, ap, N, aq, ar, aX, aY, s i
	var as, at, au, O, P, av, aw, Q, aZ, ax, ay, R, S, a0 i
	var a1, a2, a3, a4, T, a5, a6, a7, a8, a9 j
	az = m.G0
	b = az - 32
	m.G0 = b
	t = (l1 - l0) >> 2
	if 4 < u(t) {
		goto l
	}
	U = l0 + 4
	if u(l1) <= u(U) {
		goto d
	}
	g = U
m:
	if u(g) <= u(l0) {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 48, 8)))
	w = g
n:
	l = w + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 8)))
	if a2&a1 != 0 {
		goto o
	}
	if u(n) < u(k) {
		goto b
	}
	aB = *I(p.Add(a, v(u(n))+4))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 8)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 8)))
	if a3&a4 != 0 {
		goto b
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = n
	*I(p.Add(a, u(l))) = k
	if u(l0) < u(l) {
		w = l
		goto n
	}
b:
	V = g + 4
	if u(V) < u(l1) {
		g = V
		goto m
	}
d:
	m.G0 = b + 32
	return
l:
	h = l0 + t<<1&-4
	Fn26296(m, l0, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	Fn26296(m, h, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = T
	W = t
	f = l0
	e = h
p:
	if f != h {
		goto q
	}
	Fn26305(m, b+8, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	F = h
	G = e + 4
e:
	ah = W + -1
	if ah != 0 {
		W = ah
		f = F
		e = G
		goto p
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if ai == 0 {
		goto r
	}
	aP = *I(p.Add(a, v(u(b))+24))
	aQ = *I(p.Add(a, v(u(b))+12))
	H = l0
	q = aQ
	aj = ai
	r = aP
s:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(r)>>8)&16777212)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+r&1023<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aS
	ak = aj + -1
	*I(p.Add(a, v(u(b))+28)) = ak
	K = r + 1
	*I(p.Add(a, v(u(b))+24)) = K
	if u(K) < 2048 {
		an = q
		L = ak
		ao = K
		goto t
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, aT, 4096)
	a = m.M
	aU = *I(p.Add(a, v(u(b))+12))
	al = aU + 4
	*I(p.Add(a, v(u(b))+12)) = al
	aV = *I(p.Add(a, v(u(b))+24))
	am = aV + -1024
	*I(p.Add(a, v(u(b))+24)) = am
	aW = *I(p.Add(a, v(u(b))+28))
	an = al
	L = aW
	ao = am
t:
	if L != 0 {
		H = H + 4
		q = an
		aj = L
		r = ao
		goto s
	}
r:
	d = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	ap = *I(p.Add(a, v(u(d))+8))
	N = *I(p.Add(a, v(u(d))+4))
	aq = (ap - N) >> 2
	if u(aq) < 3 {
		O = ap
		P = N
		av = aq
		goto u
	}
	ar = N
v:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	Fn9018(m, aX, 4096)
	a = m.M
	aY = *I(p.Add(a, v(u(d))+4))
	s = aY + 4
	*I(p.Add(a, v(u(d))+4)) = s
	as = *I(p.Add(a, v(u(d))+8))
	at = 2
	au = (as - s) >> (uint(at) % 32)
	if u(at) < u(au) {
		ar = s
		goto v
	}
	O = as
	P = s
	av = au
u:
	switch av + -1 {
	case 0:
		aw = 512
		goto f
	case 1:
		goto w
	default:
	}
x:
	if P == O {
		goto g
	}
	Q = P
y:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9018(m, aZ, 4096)
	a = m.M
	ax = Q + 4
	if ax != O {
		Q = ax
		goto y
	}
	ay = *I(p.Add(a, v(u(d))+4))
	R = *I(p.Add(a, v(u(d))+8))
	if ay == R {
		goto g
	}
	*I(p.Add(a, v(u(d))+8)) = R + (ay-R+3)&-4
g:
	S = *I(p.Add(a, u(d)))
	if S == 0 {
		goto z
	}
	a0 = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, S, a0-S)
	a = m.M
z:
	goto d
c:
	return
h:
	F = f + 4
	G = e
	goto e
A:
	F = f
	G = e + 4
	goto e
a:
	aK = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	X = *I(p.Add(a, v(u(c))+8))
	z = *I(p.Add(a, v(u(c))+4))
	Y = (X - z) >> 2
	if u(Y) < 3 {
		A = X
		B = z
		ad = Y
		goto B
	}
	Z = z
C:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn9018(m, aL, 4096)
	a = m.M
	aM = *I(p.Add(a, v(u(c))+4))
	o = aM + 4
	*I(p.Add(a, v(u(c))+4)) = o
	aa = *I(p.Add(a, v(u(c))+8))
	ab = 2
	ac = (aa - o) >> (uint(ab) % 32)
	if u(ab) < u(ac) {
		Z = o
		goto C
	}
	A = aa
	B = o
	ad = ac
B:
	switch ad + -1 {
	case 0:
		ae = 512
		goto i
	case 1:
		goto D
	default:
	}
E:
	if B == A {
		goto j
	}
	C = B
F:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9018(m, aN, 4096)
	a = m.M
	af = C + 4
	if af != A {
		C = af
		goto F
	}
	ag = *I(p.Add(a, v(u(c))+4))
	D = *I(p.Add(a, v(u(c))+8))
	if ag == D {
		goto j
	}
	*I(p.Add(a, v(u(c))+8)) = D + (ag-D+3)&-4
j:
	E = *I(p.Add(a, u(c)))
	if E == 0 {
		goto G
	}
	aO = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, E, aO-E)
	a = m.M
G:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto c
q:
	if e != l1 {
		goto H
	}
	Fn26305(m, b+8, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto h
H:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 48, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 8)))
	if a5&a6 != 0 {
		goto k
	}
	if u(y) < u(x) {
		goto I
	}
	aH = *I(p.Add(a, v(u(y))+4))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 8)))
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 8)))
	if a7&a8 == 0 {
		goto k
	}
I:
	Fn26305(m, b+8, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto h
k:
	Fn26305(m, b+8, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
i:
	*I(p.Add(a, v(u(c))+16)) = ae
	goto E
D:
	ae = 1024
	goto i
f:
	*I(p.Add(a, v(u(d))+16)) = aw
	goto x
w:
	aw = 1024
	goto f
}
func Fn26567(m *base.Module, l0 int32) {
	a := m.M
	var ag, C, b, k, f, g, c, ah, ai, D, E, aj, ak, al, d, F i
	var am, an, ao, l, G, ap, H, aq, n, o, ar, as, K, at, L, au i
	var av, aw, ax, q, N, e, ay, az, O, aA, aB, aC, h, P, aD, r i
	var aE, aF, aG, Q, s, aH, R, aI, aJ, aK, S, t, aL, aM, aN, T i
	var w, aO, U, aP, aQ, aR, V, aS, x, y, W, X, z, aT, Y, aU i
	var aV, aW, Z, aa, ab, A, aX, ac, aY, aZ, a0, ad, a1 i
	var ae, af j
	ag = m.G0
	C = 32
	b = ag - C
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0 + C
	k = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ae = 32
	af = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(ae)%64) | af
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(k))) = base.I64_extend_i32_u(c)<<(uint(ae)%64) | af
	if c == g {
		goto c
	}
	ah = *I(p.Add(a, u(f)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	D = 2
	E = ah + ai<<(uint(D)%32)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(c)>>6)&67108860)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+c&255<<(uint(D)%32))), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 109, 1))))
	if al != 1 {
		l = c
		goto b
	}
	d = c + 1
f:
	if g == d {
		goto g
	}
	F = 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(d)>>6)&67108860)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+d&255<<2)), 0, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 109, 1))))
	if ao != F {
		goto h
	}
	d = d + F
	goto f
i:
	G = *I(p.Add(a, v(u(b))+16))
	ap = *I(p.Add(a, v(u(b))+28))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	if G == H {
		goto j
	}
	aq = *I(p.Add(a, v(u(b))+12))
	n = G
	o = aq
k:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	K = 2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar+as<<(uint(K)%32)+i(u(n)>>6)&67108860)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(at+n&255<<(uint(K)%32))), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 224, 4)))
	m.T0[av].(func(*base.Module, i))(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+12))
	N = *I(p.Add(a, v(u(b))+24))
	e = ax + 1
l:
	if N == e {
		h = N
		goto m
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	O = 2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ay+az<<(uint(O)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+e&255<<(uint(O)%32))), 0, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 109, 1))))
	if aC != 0 {
		e = e + 1
		goto l
	}
	h = e + 0
m:
	*I(p.Add(a, v(u(b))+16)) = h
	if h != H {
		n = h
		o = q
		goto k
	}
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if P == 0 {
		goto n
	}
	Fn26568(m, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if r == 0 {
		goto o
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 224, 4)))
	m.T0[aF].(func(*base.Module, i))(m, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
o:
	Q = *I(p.Add(a, v(u(l0))+160))
	if Q == 0 {
		goto p
	}
	s = Q
q:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 224, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, R)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	S = *I(p.Add(a, u(s)))
	if S != 0 {
		s = S
		goto q
	}
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if t == 0 {
		goto r
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 224, 4)))
	m.T0[aM].(func(*base.Module, i))(m, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
r:
	T = *I(p.Add(a, v(u(l0))+144))
	if T == 0 {
		goto s
	}
	w = T
t:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 224, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, U)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	V = *I(p.Add(a, u(w)))
	if V != 0 {
		w = V
		goto t
	}
s:
	aS = *I(p.Add(a, v(u(l0))+64))
	x = aS
u:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 0 {
		goto v
	}
	m.G0 = b + 32
	return
c:
	goto i
b:
	*I(p.Add(a, v(u(k))+4)) = l
	goto c
h:
	l = d + 0
	goto b
g:
	l = g
	goto b
a:
	return
v:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if W == 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if X == 0 {
		goto d
	}
	z = X
w:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 224, 4)))
	m.T0[aV].(func(*base.Module, i))(m, Y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(z)))
	if Z != 0 {
		z = Z
		goto w
	}
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if aa == 0 {
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	if ab == 0 {
		goto e
	}
	A = ab
x:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 224, 4)))
	m.T0[aZ].(func(*base.Module, i))(m, ac)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(A)))
	if ad != 0 {
		A = ad
		goto x
	}
e:
	a1 = *I(p.Add(a, u(x)))
	x = a1
	goto u
}
func Fn27034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, K, b, L, N, O, P, Q, R, f, S, x, g, T, U, V i
	var h, j, e, y, l, W, z, X, A, C, n, Y, Z, D, E, aa i
	var ab, o, ac, ad, ae, af, F, ag, q, ah, G, r, s, ai, aj, ak i
	var al, H, am, an, ao, ap, aq, ar, as, at, t, J, w, au, av, aw i
	var ax, ay, c i
	_, _, _ = Z, aa, ac
	d = 0
	K = m.G0
	b = K - 544
	m.G0 = b
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 1))))
	if L != 0 {
		c = d
		goto a
	}
	N = Fn16374(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if u(N) < 65536 {
		goto c
	}
	P = i(*B(p.Add(a, v(u(l1))+36)))
	if P&16 != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+24))
	if Q != 0 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	if R&96 != 0 {
		goto d
	}
	f = Fn16374(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if 256 <= u(f) {
		goto i
	}
	g = 249
e:
	*I(p.Add(a, v(u(l1))+28)) = g
	T = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l1))+36)) = T | 16
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	h = 1246
	j = 0
	e = -40
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	if h < l {
		goto f
	}
	if y+l <= h {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	z = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(h-l)<<(uint(z)%32)+j<<(uint(z)%32))), 0, 4)))
	C = X
k:
	n = *I(p.Add(a, v(u(l1))+60))
	Y = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = Y
	Z = base.B2i32(n == 15060140)
	if n == 15060140 {
		goto l
	}
	D = 766960
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = D
	if n == 15060140 {
		goto n
	}
	E = 833170
o:
	*I(p.Add(a, v(u(b))+4)) = E
	aa = Fn9423(m, b+32, 512, C, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	o = 0
	ac = Fn24115(m, l0, 1246, o, o, b+32, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	ae = i(*B(p.Add(a, v(u(l1))+36)))
	if ae&16 == 0 {
		c = d
		goto a
	}
	af = *I(p.Add(a, v(u(l1))+28))
	F = af + -249
	if 3 < u(F) {
		c = d
		goto a
	}
	if F == 2 {
		c = d
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 1))))
	if ag != 1 {
		goto p
	}
	q = Fn16374(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 256 <= u(q) {
		goto q
	}
	r = 249
g:
	*I(p.Add(a, v(u(l1))+28)) = r
	c = d
a:
	m.G0 = b + 544
	return c
d:
	au = *I(p.Add(a, v(u(l1))+60))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 88, 4)))
	aw = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = aw
	ax = base.I32_div_u_s(i(65535), av)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = ax
	Fn52178(m, 1074, 0, b+16)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		c = 1
		goto a
	}
b:
	return 0
i:
	if !(65536 <= u(f)) {
		g = 252
		goto e
	}
	if u(f) < 16777216 {
		goto r
	}
	x = 251
s:
	g = x
	goto e
r:
	x = 250
	goto s
t:
	C = 433701
	goto k
f:
	A = e + 4
	if A != 0 {
		j = y + j
		e = A
		goto j
	}
	goto t
l:
	D = 1006576
	goto m
n:
	E = 752174
	goto o
p:
	if l2 == 0 {
		c = d
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+72))
	if s == 0 {
		c = d
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 348, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+72))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 308, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(l1))+60))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 88, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 88, 4)))
	at = base.I32_div_u_s(ak, as)
	t = ar * at
	if 256 <= u(t) {
		goto u
	}
	w = 249
h:
	*I(p.Add(a, v(u(l1))+28)) = w
	c = d
	goto a
q:
	if !(65536 <= u(q)) {
		r = 252
		goto g
	}
	if u(q) < 16777216 {
		goto v
	}
	G = 251
w:
	r = G
	goto g
v:
	G = 250
	goto w
u:
	if !(65536 <= u(t)) {
		w = 252
		goto h
	}
	if u(t) < 16777216 {
		goto x
	}
	J = 251
y:
	w = J
	goto h
x:
	J = 250
	goto y
}
func Fn27135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var G, b, l, H, K, L, s, N, O, P, t, Q, R, T, e, w i
	var f, U, V, W, X, x, Y, Z, g, aa, ab, ac, ad, h, y, ae i
	var af, ag, ah, z, ai, aj, ak, al, A, am, an, ao, ap, B, C, aq i
	var ar, as, at, au, av, aw, D, ax, ay, az, aA, E, n, F, o, q i
	var aB, r, c, aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ j
	G = m.G0
	b = G - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	l = b + 40
	*I(p.Add(a, v(u(b))+36)) = l
	if l5 != 0 {
		goto g
	}
	t = 842672
h:
	Q = Fn27079(m, l0, l1, l2, t, b+36)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		r = 1
		goto c
	}
	T = *I(p.Add(a, v(u(b))+36))
	e = T
d:
	w = base.B2i32(e != l)
	if e == l {
		r = w
		goto c
	}
	f = Fn27002(m, b+12, e+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = i(*S(p.Add(a, v(u(b))+35)))
	W = *I(p.Add(a, v(u(b))+24))
	X = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = i(*S(p.Add(a, v(u(b))+23)))
	if Z < X {
		goto i
	}
	g = f
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, x, g, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if V < 0 {
		goto k
	}
	h = b + 24
l:
	if ac != 0 {
		goto m
	}
	y = *I(p.Add(a, k[8]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, y, h, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto e
	}
m:
	if l4 == 0 {
		goto f
	}
	z = *I(p.Add(a, k[8]))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, z, g, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	A = *I(p.Add(a, k[8]))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i) i)(m, A, h, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto e
	}
f:
	B = 1
	C = 0
	aq = Fn27083(m, l0, B, B, g, h, l1, l2, l5, l6, C, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = aq
n:
	ax = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < ax {
		goto o
	}
	ay = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ay)
	a = m.M
o:
	az = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < az {
		goto p
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
p:
	switch D {
	case 0, 3:
		goto q
	default:
		r = w
	}
c:
	c = *I(p.Add(a, v(u(b))+40))
	if c == 0 {
		goto r
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn27080(m, aC)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn27080(m, aD)
	a = m.M
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < aE {
		goto s
	}
	aF = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aF)
	a = m.M
s:
	aG = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aG {
		goto t
	}
	aH = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aH)
	a = m.M
t:
	Fn9018(m, c, 40)
	a = m.M
r:
	m.G0 = b + 48
	return r
g:
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	L = *I(p.Add(a, k[9]))
	if L < H {
		goto u
	}
	s = 17821000
v:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+N<<2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	t = P
	goto h
u:
	s = K
	goto v
b:
	aI = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if d == 0 {
		goto w
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn27080(m, aJ)
	a = m.M
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn27080(m, aK)
	a = m.M
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 39, 1))))
	if -1 < aL {
		goto x
	}
	aM = *I(p.Add(a, v(u(d))+28))
	Fn9058(m, aM)
	a = m.M
x:
	aN = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < aN {
		goto y
	}
	aO = *I(p.Add(a, v(u(d))+16))
	Fn9058(m, aO)
	a = m.M
y:
	Fn9018(m, d, 40)
	a = m.M
w:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	return 0
e:
	D = 3
	goto n
a:
	as = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < at {
		goto z
	}
	au = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, au)
	a = m.M
z:
	av = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < av {
		goto A
	}
	aw = *I(p.Add(a, u(f)))
	Fn9058(m, aw)
	a = m.M
A:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
i:
	g = Y
	goto j
k:
	h = W
	goto l
q:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if E == 0 {
		goto B
	}
	n = E
C:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if F != 0 {
		n = F
		goto C
	}
	e = n
	goto d
B:
	o = e
D:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if base.B2i32(o == aB) == 0 {
		o = q
		goto D
	}
	e = q
	goto d
}
func Fn27162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, o, a, e, q, f, k, r, l, s, t, w, x, y, z i
	var n, d, A j
	_ = x
	g = 0
	o = m.G0
	a = o - 416
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 1))) = b(g)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 272, 4))) = g
	n = 0
	*J(p.Add(c, v(u(a))+264)) = n
	*J(p.Add(c, v(u(a))+200)) = n
	base.MemoryFill(m, a+212, i(0), i(49))
	base.MemoryFill(m, a+280, i(0), i(60))
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+352)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+360)), 0, 8))) = d
	e = 0
	*H(p.Add(c, base.MemoryEA(m, v(u(a+368)), 0, 2))) = h(e)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+380)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 392, 8))) = d
	*I(p.Add(c, v(u(a))+340)) = a + 336
	*J(p.Add(c, v(u(a))+344)) = d
	*J(p.Add(c, v(u(a))+372)) = d
	q = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 400, 1))) = b(q)
	*I(p.Add(c, v(u(a))+128)) = e
	*I(p.Add(c, v(u(a))+116)) = e
	*J(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+100)) = e
	*J(p.Add(c, v(u(a))+92)) = d
	*I(p.Add(c, v(u(a))+84)) = e
	*J(p.Add(c, v(u(a))+76)) = d
	*I(p.Add(c, v(u(a))+68)) = e
	*J(p.Add(c, v(u(a))+60)) = d
	*I(p.Add(c, v(u(a))+52)) = e
	*J(p.Add(c, v(u(a))+44)) = d
	*I(p.Add(c, v(u(a))+36)) = e
	*J(p.Add(c, v(u(a))+28)) = d
	*I(p.Add(c, v(u(a))+20)) = e
	*J(p.Add(c, v(u(a))+12)) = d
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(c, v(u(a))+104)) = f
	*I(p.Add(c, v(u(a))+88)) = f
	*I(p.Add(c, v(u(a))+72)) = f
	*I(p.Add(c, v(u(a))+56)) = f
	*I(p.Add(c, v(u(a))+40)) = f
	*I(p.Add(c, v(u(a))+24)) = f
	*I(p.Add(c, v(u(a))+8)) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+140)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+148)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+176)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+184)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+192)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(l1)), 436, 8))) = 5
	*I(p.Add(c, base.MemoryEA(m, v(u(l1)), 628, 4))) = 8
	*I(p.Add(c, v(u(a))+164)) = e
	*I(p.Add(c, v(u(a))+124)) = a + 120
	k = 14814388
	*I(p.Add(c, v(u(a))+120)) = k
	*J(p.Add(c, v(u(a))+132)) = d
	*I(p.Add(c, v(u(a))+156)) = k
	*I(p.Add(c, v(u(a))+160)) = a + 156
	*J(p.Add(c, v(u(a))+168)) = d
	*I(p.Add(c, v(u(a))+348)) = -1
	*J(p.Add(c, v(u(a))+144)) = 1028
	r = *I(p.Add(c, base.MemoryEA(m, 0, 14844168, 4)))
	*I(p.Add(c, v(u(a))+204)) = r
	if l2 == e {
		goto b
	}
	*I(p.Add(c, v(u(a))+172)) = 3
b:
	l = 0
	s = Fn27120(m, l0, l, l, a+200, l1, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 412, 4))) = a + 132
	Fn20794(m, a+412)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = a + 416
	return s
c:
	w = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn23857(m, a+8)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn27505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, b, l, z, ao, ap, aq, A, B, ar, r, C, D, E, h, as i
	var at, n, s, F, G, au, av, f, H, K, L, N, O, t, aw, ax i
	var ay, P, Q, o, k, az, R, e, d, T, U, aA, w, V, W, aB i
	var X, Y, Z, aa, aC, ab, ac, ad, ae, c, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, af, aM, q, aN, g, ag, ah, ai, aj, ak, x, aO, al i
	var am i
	var aP, aQ, aR, y, aS, aT j
	an = m.G0
	b = an - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(z) <= u(l) {
		goto b
	}
	ao = Fn27512(m, l, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	al = ao + 36
	*I(p.Add(a, v(u(l0))+4)) = al
	am = al
d:
	*I(p.Add(a, v(u(l0))+4)) = am
	m.G0 = b + 32
	return
b:
	A = *I(p.Add(a, u(l0)))
	B = l - A
	ar = base.I32_div_s(B, i(36))
	r = ar + 1
	if 119304648 <= u(r) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	C = base.I32_div_s(z-A, i(36))
	D = C << 1
	if u(r) < u(D) {
		goto f
	}
	E = r
g:
	if u(C) < 59652323 {
		goto h
	}
	h = 119304647
i:
	if h != 0 {
		goto j
	}
	n = 0
k:
	*I(p.Add(a, v(u(b))+12)) = n
	s = n + B
	*I(p.Add(a, v(u(b))+20)) = s
	F = n + h*36
	*I(p.Add(a, v(u(b))+24)) = F
	*I(p.Add(a, v(u(b))+16)) = s
	G = Fn27512(m, s, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto l
	}
	P = 36
	Q = G + P
	o = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	az = base.I32_div_s(o-k, i(-36))
	R = G + az*P
	if o == k {
		q = k
		goto m
	}
	e = R
	d = k
n:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aR
	T = 8
	U = d + T
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 4))) = aA
	y = 0
	*J(p.Add(a, u(d))) = y
	w = 0
	*I(p.Add(a, u(U))) = w
	V = 20
	W = d + V
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 4))) = aB
	X = 12
	Y = d + X
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = aS
	*J(p.Add(a, u(Y))) = y
	*I(p.Add(a, u(W))) = w
	Z = 32
	aa = d + Z
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 4))) = aC
	ab = 24
	ac = d + ab
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aT
	*J(p.Add(a, u(ac))) = y
	*I(p.Add(a, u(aa))) = w
	ad = 36
	ae = d + ad
	if ae != o {
		e = e + ad
		d = ae
		goto n
	}
	c = k
o:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aD {
		goto p
	}
	aE = *I(p.Add(a, v(u(c))+24))
	aF = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
p:
	aG = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aG {
		goto q
	}
	aH = *I(p.Add(a, v(u(c))+12))
	aI = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
q:
	aJ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aJ {
		goto r
	}
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
r:
	af = c + 36
	if af != o {
		c = af
		goto o
	}
	aM = *I(p.Add(a, u(l0)))
	q = aM
m:
	*I(p.Add(a, u(l0))) = R
	*I(p.Add(a, v(u(l0))+4)) = Q
	aN = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, v(u(b))+20)) = q
	*I(p.Add(a, v(u(b))+12)) = q
	*I(p.Add(a, v(u(b))+24)) = aN
	g = b + 12
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if ag == ah {
		goto s
	}
	ai = ah
t:
	aj = ai + -36
	*I(p.Add(a, v(u(g))+8)) = aj
	Fn27515(m, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(g))+8))
	if ag != ak {
		ai = ak
		goto t
	}
s:
	x = *I(p.Add(a, u(g)))
	if x == 0 {
		goto u
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, x, aO-x)
	a = m.M
u:
	am = Q
	goto d
c:
	aq = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
a:
	return
e:
	Fn27514(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9770(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 119304648 <= u(h) {
		goto v
	}
	as = Fn9012(m, h*36)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
	goto k
f:
	E = D
	goto g
h:
	h = E
	goto i
l:
	av = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = b + 12
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if H == K {
		goto w
	}
	L = K
x:
	N = L + -36
	*I(p.Add(a, v(u(f))+8)) = N
	Fn27515(m, N)
	a = m.M
	O = *I(p.Add(a, v(u(f))+8))
	if H != O {
		L = O
		goto x
	}
w:
	t = *I(p.Add(a, u(f)))
	if t == 0 {
		goto y
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn9018(m, t, aw-t)
	a = m.M
y:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
}
func Fn28177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var C, D, E, F, g, h, G, K, L, N, k, ac, o, ad, ae, af i
	var c, d, q, O, P, l, Q, r, ag, R, ah, S, ai, T, aj, n i
	var ak, s, al, am, an, f, ao, ap, aq, e, t, w, x, y, U, z i
	var ar, V, W, X, as, at, au, Y, Z, av, aa, aw, ax, A i
	var ab, ay j
	C = m.G0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E != 0 {
		goto f
	}
	N = 0
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *I(p.Add(a, v(u(k))+4))
	if u(ac-o) < 544 {
		goto h
	}
	*I(p.Add(a, v(u(k))+4)) = o + 544
	c = o
i:
	if c == 0 {
		A = 1
		goto a
	}
	base.MemoryFill(m, c, i(0), i(544))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 4096
	*I(p.Add(a, v(u(c))+8)) = c + 24
	d = c + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	O = 7
	P = q + O
	l = i(-2) << (uint(P&O) % 32)
	Q = *I(p.Add(a, u(d)))
	if q != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = Q
k:
	*I(p.Add(a, v(u(d))+8)) = 0
	*B(p.Add(a, v(u(d))+11)) = b(l)
b:
	ag = *I(p.Add(a, v(u(c))+12))
	R = i(u(ag+31)>>3) & 536870908
	if R == 0 {
		goto l
	}
	ah = *I(p.Add(a, v(u(c))+8))
	base.MemoryFill(m, ah, i(0), R)
l:
	*J(p.Add(a, u(c))) = l3
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4))) = S
	ai = *I(p.Add(a, v(u(c))+12))
	T = i(u(ai+31)>>3) & 536870908
	if T == S {
		goto m
	}
	aj = *I(p.Add(a, v(u(c))+8))
	base.MemoryFill(m, aj, i(0), T)
m:
	n = *I(p.Add(a, v(u(l0))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	s = *I(p.Add(a, v(u(n))+4))
	if u(ak-s) < 8 {
		goto n
	}
	*I(p.Add(a, v(u(n))+4)) = s + 8
	f = s
o:
	if f != 0 {
		goto p
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 0
	return 1
a:
	return A
c:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if u(y) <= u(x) {
		X = w
		goto q
	}
	U = 0
	z = x
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	V = base.I32_popcnt(ar) + U
	W = z + 4
	if u(W) < u(y) {
		U = V
		z = W
		goto r
	}
	X = V
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	at = *I(p.Add(a, v(u(e))+16))
	if 15 < u(base.I32_popcnt(as&(at^-1))+X) {
		A = w
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	*I(p.Add(a, v(u(l2))+100)) = au | 16384
	ay = *J(p.Add(a, v(u(l2))+64))
	*J(p.Add(a, v(u(l2))+64)) = ay | j(1)<<(uint(base.I64_extend_i32_u(t))%64)
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 2))))
	Z = x + i(u(Y)>>3)
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aa = 1
	aw = i(j(av) | j(aa<<(uint(Y&7)%32)))
	*B(p.Add(a, u(Z))) = b(aw)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 4)))
	*I(p.Add(a, v(u(e))+536)) = ax + aa
	A = w
	goto a
f:
	F = D
	g = E
	h = 0
s:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if l3 == 0 {
		goto t
	}
	if ab&l3 == 0 {
		goto d
	}
	e = g
	t = h
	goto c
u:
	N = G
	goto g
d:
	G = h + 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if L != 0 {
		F = K
		g = L
		h = G
		goto s
	}
	goto u
t:
	if ab == 0 {
		e = g
		t = h
		goto c
	}
	goto d
h:
	ad = Fn52150(m, k, 544)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		c = ad
		goto i
	}
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
j:
	r = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = Q + i(u(q+31)>>(uint(r)%32))&536870908 + -4
	switch i(u(P)>>(uint(r)%32)) & r {
	default:
		goto k
	case 1:
		goto v
	case 2:
		goto w
	case 3:
	}
	*I(p.Add(a, v(u(d))+8)) = -16777216
	*B(p.Add(a, v(u(d))+10)) = b(l)
	goto b
w:
	*I(p.Add(a, v(u(d))+8)) = -256
	*B(p.Add(a, v(u(d))+9)) = b(l)
	goto b
v:
	*I(p.Add(a, v(u(d))+8)) = -1
	*B(p.Add(a, v(u(d))+8)) = b(l)
	goto b
n:
	al = Fn52150(m, n, 8)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		f = al
		goto o
	}
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = f
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aq + 1
	e = c
	t = N
	goto c
}
func Fn28805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a3, ag, c, ah, a4, j, S, ai, T, U, aj, ak, al, am, an i
	var ao, a5, a6, a7, V, ap, g, aq, ar, as, a8, k, y, at, q, au i
	var a9, av, ba, aw, W, z, A, C, X, bb, ax, bc, ay, bd, l, az i
	var be, bf, bg, bh, bi, r, Y, aA, aB, d, s, aC, D, Z, bj, E i
	var F, aD, G, aE, bk, aF, aG, aa, bl, t, ab, bm, aH, bn, bo, ac i
	var bp, aI, aJ, e, J, aK, aL, K, aM, aN, aO, aP, bq, n, L, aQ i
	var w, aR, br, aS, bs, aT, ad, N, O, P, ae, bt, aU, bu, aV, bv i
	var o, aW, bw, bx, by, bz, bA, x, af, aX, aY, f, bB, aZ, a0, a1 i
	var Q, a2, bC, h i
	R = 0
	a3 = m.G0
	ag = 32
	c = a3 - ag
	m.G0 = c
	ah = c + 28
	a4 = m.G0
	j = a4 - ag
	m.G0 = j
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if ai == 1 {
		T = S
		goto t
	}
	if S != 0 {
		goto u
	}
	T = 0
t:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if U != 0 {
		goto v
	}
	aj = 3
w:
	if U != 0 {
		goto x
	}
	ak = 4
y:
	if U != 0 {
		goto z
	}
	al = 4
A:
	if ai != 0 {
		goto B
	}
	am = al * T
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = aj*T + ak + am
	V = 0
g:
	m.G0 = j + 32
	if V != 0 {
		h = R
		goto d
	}
	ap = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(ap) < u(g) {
		h = R
		goto d
	}
	if u(ap-g) < u(l2) {
		h = R
		goto d
	}
	aq = c + 24
	ar = c + 20
	as = c + 19
	a8 = m.G0
	k = a8 - 32
	m.G0 = k
	y = 1
	at = *I(p.Add(a, u(l0)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if q != 0 {
		goto D
	}
	au = 4
E:
	a9 = *I(p.Add(a, v(u(l0))+8))
	if q != 0 {
		goto F
	}
	av = 4
G:
	ba = i(*B(p.Add(a, v(u(l0))+20)))
	if ba != 0 {
		goto H
	}
	aw = a9 * av
I:
	if q != 0 {
		goto J
	}
	W = 3
K:
	z = at + au + aw + W*l1
	A = *I(p.Add(a, v(u(l0))+12))
	if u(at+A) < u(z+W) {
		d = y
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	switch C + -4 {
	case 0, 1, 2:
		goto h
	case 3, 4:
		goto L
	default:
	}
	ax = z + 1
	if q == 0 {
		ay = ax
		goto i
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	l = bc
M:
	if u(A) <= u(l) {
		d = y
		goto b
	}
	if 15 < u(C) {
		d = y
		goto b
	}
	az = i(1) << (uint(C) % 32)
	if az&36879 != 0 {
		goto N
	}
	if az&3584 != 0 {
		goto O
	}
	if i(1)<<(uint(C)%32)&384 == 0 {
		d = y
		goto b
	}
	r = l + 4
	Y = A
j:
	aA = 1
	if u(r) < u(l) {
		d = aA
		goto b
	}
	if u(Y) < u(r) {
		d = aA
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = l
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(aB)
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = r
	d = aB
b:
	m.G0 = k + 32
	if d != 0 {
		goto a
	}
	s = l0 + 12
	aC = i(*B(p.Add(a, v(u(c))+19)))
	if aC != 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(c))+24))
	if u(D) < u(g) {
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+20))
	if u(Z-D) < u(l2) {
		goto e
	}
	if u(Z) < u(D) {
		goto e
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(bj) < u(Z) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = D
k:
	h = 1
d:
	m.G0 = c + 32
	return h
u:
	Fn28797(m, j+8, l0, S+-1)
	a = m.M
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 1))))
	ao = base.B2i32(an == 10)
	if an == 10 {
		V = ao
		goto g
	}
	a5 = *I(p.Add(a, v(u(j))+8))
	a6 = *I(p.Add(a, v(u(j))+20))
	a7 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = a5 + a6 - a7
	V = ao
	goto g
v:
	aj = 5
	goto w
x:
	ak = 8
	goto y
z:
	al = 6
	goto A
B:
	am = 0
	goto C
a:
	h = 0
	goto d
D:
	au = 8
	goto E
F:
	av = 6
	goto G
H:
	aw = 0
	goto I
J:
	W = 5
	goto K
i:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	l = bd
	goto M
h:
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = X
	bb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(bb)
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = X
	d = X
	goto b
L:
	if q != 0 {
		goto h
	}
	ay = z + 1
	goto i
N:
	Fn28794(m, k+8, l0, l1)
	a = m.M
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 1))))
	if be != 10 {
		goto P
	}
	d = 1
	goto b
O:
	r = l + 8
	Y = A
	goto j
P:
	bf = *I(p.Add(a, v(u(k))+8))
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, v(u(k))+20))
	bi = *I(p.Add(a, v(u(l0))+12))
	r = bf - bg + bh
	Y = bi
	goto j
e:
	E = l1 + 1
	F = *I(p.Add(a, v(u(l0))+8))
	if u(F) <= u(E) {
		aI = E
		goto Q
	}
	aD = i(*B(p.Add(a, v(u(l0))+21)))
	G = aD & 1
	if G != 0 {
		goto R
	}
	aE = 4
S:
	bk = i(*B(p.Add(a, v(u(l0))+20)))
	if bk != 0 {
		goto T
	}
	aF = aE * F
U:
	if G != 0 {
		goto V
	}
	aG = 4
W:
	if G != 0 {
		goto X
	}
	aa = 3
Y:
	bl = *I(p.Add(a, u(l0)))
	t = aF + aG + aa*E + bl + 1
	ab = E
Z:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+-1)), 0, 1))))
	switch bm + -4 {
	case 0, 1, 2:
		goto l
	case 3, 4:
		goto aa
	default:
	}
	if aD&1 == 0 {
		goto m
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ac = bn
ab:
	*I(p.Add(a, v(u(c))+20)) = ac
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(bp) < u(ac) {
		h = 0
		goto d
	}
	aI = ab
Q:
	if aI != F {
		aJ = c + 20
		goto ac
	}
ad:
	aJ = s
ac:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	J = *I(p.Add(a, v(u(c))+24))
	if u(e) < u(J) {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(e-J) < u(l2) {
		goto f
	}
	if u(J) < u(g) {
		goto f
	}
	if aC != 0 {
		goto f
	}
	if u(aK) < u(e) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = J
	goto k
R:
	aE = 6
	goto S
T:
	aF = 0
	goto U
V:
	aG = 8
	goto W
X:
	aa = 5
	goto Y
m:
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	ac = bo
	goto ab
l:
	aH = ab + 1
	if F != aH {
		t = t + aa
		ab = aH
		goto Z
	}
	goto ad
aa:
	if G == 0 {
		goto m
	}
	goto l
f:
	aL = e - g
	if u(aL) < u(l2) {
		goto a
	}
	if u(e) < u(g) {
		goto a
	}
	if u(aK) < u(e) {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	K = l1 + -1
ae:
	aM = c + 12
	aN = 8
	aO = c + aN
	aP = c + 7
	bq = m.G0
	n = bq - 32
	m.G0 = n
	L = 1
	aQ = *I(p.Add(a, u(l0)))
	w = i(*B(p.Add(a, v(u(l0))+21)))
	if w != 0 {
		goto af
	}
	aR = 4
ag:
	br = *I(p.Add(a, v(u(l0))+8))
	if w != 0 {
		goto ah
	}
	aS = 4
ai:
	bs = i(*B(p.Add(a, v(u(l0))+20)))
	if bs != 0 {
		goto aj
	}
	aT = br * aS
ak:
	if w != 0 {
		goto al
	}
	ad = 3
am:
	N = aQ + aR + aT + ad*K
	O = *I(p.Add(a, v(u(l0))+12))
	if u(aQ+O) < u(N+ad) {
		f = L
		goto c
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	switch P + -4 {
	case 0, 1, 2:
		goto o
	case 3, 4:
		goto an
	default:
	}
	aU = N + 1
	if w == 0 {
		aV = aU
		goto p
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	o = bu
ao:
	if u(O) <= u(o) {
		f = L
		goto c
	}
	if 15 < u(P) {
		f = L
		goto c
	}
	aW = i(1) << (uint(P) % 32)
	if aW&36879 != 0 {
		goto ap
	}
	if aW&3584 != 0 {
		goto aq
	}
	if i(1)<<(uint(P)%32)&384 == 0 {
		f = L
		goto c
	}
	x = o + 4
	af = O
q:
	aX = 1
	if u(x) < u(o) {
		f = aX
		goto c
	}
	if u(af) < u(x) {
		f = aX
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = o
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(aY)
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = x
	f = aY
c:
	m.G0 = n + 32
	if f != 0 {
		goto a
	}
	bB = i(*B(p.Add(a, v(u(c))+7)))
	if bB != 1 {
		goto r
	}
	aZ = -1
	a0 = K + aZ
	if a0 == aZ {
		goto n
	}
	K = a0
	goto ae
s:
	if u(a2) < u(l2) {
		goto a
	}
	if u(e) < u(Q) {
		goto a
	}
	if u(Q) < u(g) {
		goto a
	}
	bC = *I(p.Add(a, u(s)))
	if u(bC) < u(e) {
		h = 0
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = Q
	goto k
n:
	Q = g
	a2 = aL
	goto s
r:
	a1 = *I(p.Add(a, v(u(c))+8))
	Q = a1
	a2 = e - a1
	goto s
af:
	aR = aN
	goto ag
ah:
	aS = 6
	goto ai
aj:
	aT = 0
	goto ak
al:
	ad = 5
	goto am
p:
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 2))))
	o = bv
	goto ao
o:
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = ae
	bt = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(bt)
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = ae
	f = ae
	goto c
an:
	if w != 0 {
		goto o
	}
	aV = N + 1
	goto p
ap:
	Fn28794(m, n+8, l0, K)
	a = m.M
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 1))))
	if bw != 10 {
		goto ar
	}
	f = 1
	goto c
aq:
	x = o + 8
	af = O
	goto q
ar:
	bx = *I(p.Add(a, v(u(n))+8))
	by = *I(p.Add(a, u(l0)))
	bz = *I(p.Add(a, v(u(n))+20))
	bA = *I(p.Add(a, v(u(l0))+12))
	x = bx - by + bz
	af = bA
	goto q
	goto r
}
func Fn37590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, y, U, z, A, V, f, W, X, C, E, Y, Z, F, G i
	var aa, H, ab, K, e, ac, ad, ae, af, ag, L, g, N, h, O, k i
	var P, ah, ai, aj, ak, Q, l, al, n, am, an, o, ao, ap, aq, R i
	var q, ar, S, r, as, s, at, au, t, av, aw i
	var x, w, ax, ay, az j
	var aA, aB d
	_, _, _ = ad, ap, aw
	T = m.G0
	c = T - 160
	m.G0 = c
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = x
	*I(p.Add(a, v(u(c))+16)) = l0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = U + -24
	A = 0
	V = m.G0
	f = V - 16
	m.G0 = f
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*D(p.Add(a, u(f))) = aB
	W = Fn29370(m, f+8, f)
	a = m.M
	if W == A {
		C = A
		goto d
	}
	X = Fn29440(m, y, z)
	a = m.M
	C = X
d:
	m.G0 = f + 16
	*B(p.Add(a, v(u(c))+20)) = b(C)
	E = 0
	*B(p.Add(a, v(u(c))+8)) = b(E)
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = E
	*J(p.Add(a, v(u(c))+84)) = 0
	Fn30785(m, l0, c+7, c+84, l1, 0, 10)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 1
	*B(p.Add(a, v(u(c))+80)) = b(Z)
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+60)) = l1
	*I(p.Add(a, v(u(c))+56)) = l0
	*I(p.Add(a, v(u(c))+72)) = c + 8
	*I(p.Add(a, v(u(c))+68)) = c + 24
	*I(p.Add(a, v(u(c))+64)) = c + 7
	*I(p.Add(a, v(u(c))+52)) = l1
	*I(p.Add(a, v(u(c))+48)) = l1
	F = *I(p.Add(a, v(u(c))+88))
	G = *I(p.Add(a, v(u(c))+84))
	aa = base.I32_div_s(F-G, i(104))
	if u(aa) < 17 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 0
	*J(p.Add(a, v(u(c))+148)) = 0
	w = 9221120237041090560
	*J(p.Add(a, v(u(c))+112)) = w
	*J(p.Add(a, v(u(c))+104)) = w
	*J(p.Add(a, v(u(c))+136)) = w
	*J(p.Add(a, v(u(c))+128)) = w
	H = 10841320
	*I(p.Add(a, v(u(c))+96)) = H
	*I(p.Add(a, v(u(c))+120)) = H
	ab = m.G0
	K = 32
	e = ab - K
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(e))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = e
	*I(p.Add(a, v(u(e))+20)) = e + 8
	Fn30816(m, e+16)
	a = m.M
	m.G0 = e + K
	Fn30835(m, c+84, c+96, c+148, c+52)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = Fn37593(m, c+96, c+148, 0, c+56, c+52, c+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aq = m.G0
	R = 16
	q = aq - R
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 148
	Fn30847(m, q+12)
	a = m.M
	m.G0 = q + R
c:
	ar = m.G0
	S = 16
	r = ar - S
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = c + 84
	Fn30804(m, r+12)
	a = m.M
	m.G0 = r + S
	as = i(*B(p.Add(a, v(u(c))+8)))
	s = c + 24
	Fn31709(m, s)
	a = m.M
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	au = *I(p.Add(a, v(u(s))+4))
	t = au
f:
	if t == at {
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9018(m, av, 3952)
	a = m.M
	t = t + 4
	goto f
h:
	al = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 24
	Fn31709(m, n)
	a = m.M
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	an = *I(p.Add(a, v(u(n))+4))
	o = an
i:
	if o == am {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9018(m, ao, 3952)
	a = m.M
	o = o + 4
	goto i
a:
	aj = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = m.G0
	Q = 16
	l = ak - Q
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 84
	Fn30804(m, l+12)
	a = m.M
	m.G0 = l + Q
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto h
e:
	N = F
	h = G
k:
	if h == N {
		goto c
	}
	O = h + 104
	k = O
l:
	P = *I(p.Add(a, v(u(c))+88))
	if k != P {
		goto m
	}
	N = P
	h = O
	goto k
b:
	af = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	L = 16
	g = ag - L
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 148
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + L
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
m:
	ah = Fn37594(m, c+56, h, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		k = k + 104
		goto l
	}
	goto c
n:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	return 0
j:
	ap = Fn31710(m, n)
	a = m.M
	goto n
o:
	m.G0 = c + 160
	return as
g:
	aw = Fn31710(m, s)
	a = m.M
	goto o
}
func Fn37665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, Q, R, S, x, e, y, T, z, U, V, A, C, W, D i
	var X, E, d, Y, Z, aa, ab, ac, F, f, G, g, H, h, K, ad i
	var ae, af, ag, L, k, ah, l, ai, aj, n, ak, al, am, N, o, an i
	var O, q, ao, r, ap, aq, s, ar, as i
	var w, t, at, au, av j
	_, _, _ = Z, al, as
	P = m.G0
	c = P - 160
	m.G0 = c
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = w
	*I(p.Add(a, v(u(c))+16)) = l0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = m.G0
	x = 32
	e = S - x
	m.G0 = e
	y = e + 16
	Fn29839(m, Q, y)
	a = m.M
	Fn29839(m, R+-24, e)
	a = m.M
	T = Fn29840(m, y, e)
	a = m.M
	m.G0 = e + x
	*B(p.Add(a, v(u(c))+20)) = b(T)
	z = 0
	*B(p.Add(a, v(u(c))+8)) = b(z)
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = z
	*J(p.Add(a, v(u(c))+84)) = 0
	Fn32822(m, l0, c+7, c+84, l1, 0, 10)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 1
	*B(p.Add(a, v(u(c))+80)) = b(V)
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+60)) = l1
	*I(p.Add(a, v(u(c))+56)) = l0
	*I(p.Add(a, v(u(c))+72)) = c + 8
	*I(p.Add(a, v(u(c))+68)) = c + 24
	*I(p.Add(a, v(u(c))+64)) = c + 7
	*I(p.Add(a, v(u(c))+52)) = l1
	*I(p.Add(a, v(u(c))+48)) = l1
	A = *I(p.Add(a, v(u(c))+88))
	C = *I(p.Add(a, v(u(c))+84))
	W = base.I32_div_s(A-C, i(104))
	if u(W) < 17 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 0
	*J(p.Add(a, v(u(c))+148)) = 0
	t = 9221120237041090560
	*J(p.Add(a, v(u(c))+112)) = t
	*J(p.Add(a, v(u(c))+104)) = t
	*J(p.Add(a, v(u(c))+136)) = t
	*J(p.Add(a, v(u(c))+128)) = t
	D = 10841392
	*I(p.Add(a, v(u(c))+96)) = D
	*I(p.Add(a, v(u(c))+120)) = D
	X = m.G0
	E = 32
	d = X - E
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(d))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = d
	*I(p.Add(a, v(u(d))+20)) = d + 8
	Fn32855(m, d+16)
	a = m.M
	m.G0 = d + E
	Fn32890(m, c+84, c+96, c+148, c+52)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn37668(m, c+96, c+148, 0, c+56, c+52, c+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	am = m.G0
	N = 16
	o = am - N
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 148
	Fn32902(m, o+12)
	a = m.M
	m.G0 = o + N
c:
	an = m.G0
	O = 16
	q = an - O
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 84
	Fn32841(m, q+12)
	a = m.M
	m.G0 = q + O
	ao = i(*B(p.Add(a, v(u(c))+8)))
	r = c + 24
	Fn33635(m, r)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	aq = *I(p.Add(a, v(u(r))+4))
	s = aq
e:
	if s == ap {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9018(m, ar, 3952)
	a = m.M
	s = s + 4
	goto e
g:
	ah = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 24
	Fn33635(m, l)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aj = *I(p.Add(a, v(u(l))+4))
	n = aj
h:
	if n == ai {
		goto i
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9018(m, ak, 3952)
	a = m.M
	n = n + 4
	goto h
a:
	af = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	L = 16
	k = ag - L
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 84
	Fn32841(m, k+12)
	a = m.M
	m.G0 = k + L
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto g
d:
	G = A
	g = C
j:
	if g == G {
		goto c
	}
	H = g + 104
	h = H
k:
	K = *I(p.Add(a, v(u(c))+88))
	if h != K {
		goto l
	}
	G = K
	g = H
	goto j
b:
	ab = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = m.G0
	F = 16
	f = ac - F
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 148
	Fn32902(m, f+12)
	a = m.M
	m.G0 = f + F
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
l:
	ad = Fn37669(m, c+56, g, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		h = h + 104
		goto k
	}
	goto c
m:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	return 0
i:
	al = Fn33636(m, l)
	a = m.M
	goto m
n:
	m.G0 = c + 160
	return ao
f:
	as = Fn33636(m, r)
	a = m.M
	goto n
}
func Fn38621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, c, E, F, r, G, H, K, L, N, O, d, P, Q, R, S i
	var T, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, s, o, az, aA, aB, aC, aD, t, f, aE, w, g, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, x, q, aV i
	var aW, aX, aY, aZ, y, h, a0, a1, z, k, a2, A, l, a3, C, n i
	var a4, a5, a6 j
	_ = W
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	r = F + -48
	if 22 < u(r) {
		goto e
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(l4))+9)) = b(G)
f:
	L = i(*B(p.Add(a, v(u(l4))+9)))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, v(u(c))+64)) = l4
	Fn38622(m, c+68, l0, l1, c+64, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l4))+9)))
	if O != 0 {
		goto a
	}
	d = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = l2
	*I(p.Add(a, u(d))) = l4
	P = Fn38003(m, l4)
	a = m.M
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = Q | 1
h:
	R = *I(p.Add(a, u(d)))
	S = Fn38006(m, R)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = T | 2
i:
	U = *I(p.Add(a, v(u(c))+68))
	V = *I(p.Add(a, v(u(c))+72))
	if U != V {
		goto j
	}
	W = Fn38624(m, d, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
j:
	Y = i(*B(p.Add(a, v(u(l4))+9)))
	if Y != 0 {
		goto a
	}
	e = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = l3
	*I(p.Add(a, u(e))) = l4
	Z = Fn37891(m, l4)
	a = m.M
	if Z != 0 {
		goto k
	}
	aa = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = aa | 1
k:
	ab = *I(p.Add(a, u(e)))
	ac = Fn37893(m, ab)
	a = m.M
	if ac != 0 {
		goto l
	}
	ad = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = ad | 2
l:
	ae = *I(p.Add(a, v(u(c))+68))
	af = *I(p.Add(a, v(u(c))+72))
	Fn38002(m, ae, af, l1, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = i(*B(p.Add(a, v(u(l4))+9)))
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(c))+68))
	aj = *I(p.Add(a, v(u(c))+72))
	if ai == aj {
		goto a
	}
	ak = *I(p.Add(a, v(u(l4))+12))
	al = Fn38036(m, ak, l4)
	a = m.M
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(l4))+12))
	an = Fn38037(m, am, l4)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = *I(p.Add(a, v(u(l4))+12))
	ap = Fn38029(m, ao, l4)
	a = m.M
	if ap != 0 {
		goto c
	}
	aq = *I(p.Add(a, v(u(l4))+12))
	ar = Fn38038(m, aq, l4)
	a = m.M
	if ar != 0 {
		goto c
	}
	as = *I(p.Add(a, v(u(l4))+12))
	at = Fn38039(m, as, l4)
	a = m.M
	if at != 0 {
		goto c
	}
	au = *I(p.Add(a, v(u(l4))+12))
	av = Fn38030(m, au, l4)
	a = m.M
	if av == 0 {
		goto m
	}
c:
	aw = *I(p.Add(a, v(u(c))+68))
	ax = *I(p.Add(a, v(u(c))+72))
	ay = m.G0
	s = 16
	o = ay - s
	m.G0 = o
	Fn29446(m, aw, ax, o+15)
	a = m.M
	m.G0 = o + s
	base.MemoryFill(m, c, i(0), i(37))
	az = *I(p.Add(a, v(u(c))+68))
	aA = *I(p.Add(a, v(u(c))+72))
	Fn38625(m, l4, c, az, aA, l0, l1, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto n
	}
	aE = m.G0
	w = 16
	g = aE - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 8
	Fn29697(m, g+12)
	a = m.M
	m.G0 = g + w
m:
	aF = i(*B(p.Add(a, v(u(l4))+9)))
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l4))+12))
	aH = Fn38036(m, aG, l4)
	a = m.M
	if aH != 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(l4))+12))
	aJ = Fn38038(m, aI, l4)
	a = m.M
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, v(u(l4))+12))
	aL = Fn37986(m, aK, l4)
	a = m.M
	if aL != 0 {
		goto d
	}
	aM = *I(p.Add(a, v(u(l4))+12))
	aN = Fn38037(m, aM, l4)
	a = m.M
	if aN != 0 {
		goto d
	}
	aO = *I(p.Add(a, v(u(l4))+12))
	aP = Fn38039(m, aO, l4)
	a = m.M
	if aP != 0 {
		goto d
	}
	aQ = *I(p.Add(a, v(u(l4))+12))
	aR = Fn37987(m, aQ, l4)
	a = m.M
	if aR == 0 {
		goto a
	}
d:
	aS = *I(p.Add(a, v(u(c))+68))
	aT = *I(p.Add(a, v(u(c))+72))
	aU = m.G0
	x = 16
	q = aU - x
	m.G0 = q
	Fn29447(m, aS, aT, q+15)
	a = m.M
	m.G0 = q + x
	base.MemoryFill(m, c, i(0), i(37))
	aV = *I(p.Add(a, v(u(c))+68))
	aW = *I(p.Add(a, v(u(c))+72))
	Fn38626(m, l4, c, aV, aW, l1, l0, l3, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto o
	}
	a2 = m.G0
	A = 16
	l = a2 - A
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 8
	Fn29697(m, l+12)
	a = m.M
	m.G0 = l + A
a:
	a3 = m.G0
	C = 16
	n = a3 - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 68
	Fn29448(m, n+12)
	a = m.M
	m.G0 = n + C
g:
	m.G0 = c + 80
	return
e:
	H = i(*B(p.Add(a, v(u(l4))+8)))
	if 247 < u((H+-58)&255) {
		goto p
	}
	K = 50
	*B(p.Add(a, v(u(l4))+8)) = b(K)
p:
	goto f
b:
	a0 = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = m.G0
	z = 16
	k = a1 - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 68
	Fn29448(m, k+12)
	a = m.M
	m.G0 = k + z
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return
n:
	aC = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = m.G0
	t = 16
	f = aD - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 8
	Fn29697(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
o:
	aY = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = m.G0
	y = 16
	h = aZ - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 8
	Fn29697(m, h+12)
	a = m.M
	m.G0 = h + y
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
}
func Fn38864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, c, E, F, r, G, H, K, L, N, O, d, P, Q, R, S i
	var T, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, s, o, az, aA, aB, aC, aD, t, f, aE, w, g, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, x, q, aV i
	var aW, aX, aY, aZ, y, h, a0, a1, z, k, a2, A, l, a3, C, n i
	var a4, a5, a6 j
	_ = W
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	r = F + -48
	if 22 < u(r) {
		goto e
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(l4))+9)) = b(G)
f:
	L = i(*B(p.Add(a, v(u(l4))+9)))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, v(u(c))+64)) = l4
	Fn38865(m, c+68, l0, l1, c+64, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l4))+9)))
	if O != 0 {
		goto a
	}
	d = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = l2
	*I(p.Add(a, u(d))) = l4
	P = Fn38003(m, l4)
	a = m.M
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = Q | 1
h:
	R = *I(p.Add(a, u(d)))
	S = Fn38006(m, R)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = T | 2
i:
	U = *I(p.Add(a, v(u(c))+68))
	V = *I(p.Add(a, v(u(c))+72))
	if U != V {
		goto j
	}
	W = Fn38867(m, d, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
j:
	Y = i(*B(p.Add(a, v(u(l4))+9)))
	if Y != 0 {
		goto a
	}
	e = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = l3
	*I(p.Add(a, u(e))) = l4
	Z = Fn37891(m, l4)
	a = m.M
	if Z != 0 {
		goto k
	}
	aa = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = aa | 1
k:
	ab = *I(p.Add(a, u(e)))
	ac = Fn37893(m, ab)
	a = m.M
	if ac != 0 {
		goto l
	}
	ad = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = ad | 2
l:
	ae = *I(p.Add(a, v(u(c))+68))
	af = *I(p.Add(a, v(u(c))+72))
	Fn38327(m, ae, af, l1, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = i(*B(p.Add(a, v(u(l4))+9)))
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(c))+68))
	aj = *I(p.Add(a, v(u(c))+72))
	if ai == aj {
		goto a
	}
	ak = *I(p.Add(a, v(u(l4))+12))
	al = Fn38036(m, ak, l4)
	a = m.M
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(l4))+12))
	an = Fn38037(m, am, l4)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = *I(p.Add(a, v(u(l4))+12))
	ap = Fn38029(m, ao, l4)
	a = m.M
	if ap != 0 {
		goto c
	}
	aq = *I(p.Add(a, v(u(l4))+12))
	ar = Fn38038(m, aq, l4)
	a = m.M
	if ar != 0 {
		goto c
	}
	as = *I(p.Add(a, v(u(l4))+12))
	at = Fn38039(m, as, l4)
	a = m.M
	if at != 0 {
		goto c
	}
	au = *I(p.Add(a, v(u(l4))+12))
	av = Fn38030(m, au, l4)
	a = m.M
	if av == 0 {
		goto m
	}
c:
	aw = *I(p.Add(a, v(u(c))+68))
	ax = *I(p.Add(a, v(u(c))+72))
	ay = m.G0
	s = 16
	o = ay - s
	m.G0 = o
	Fn29846(m, aw, ax, o+15)
	a = m.M
	m.G0 = o + s
	base.MemoryFill(m, c, i(0), i(37))
	az = *I(p.Add(a, v(u(c))+68))
	aA = *I(p.Add(a, v(u(c))+72))
	Fn38868(m, l4, c, az, aA, l0, l1, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto n
	}
	aE = m.G0
	w = 16
	g = aE - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 8
	Fn30136(m, g+12)
	a = m.M
	m.G0 = g + w
m:
	aF = i(*B(p.Add(a, v(u(l4))+9)))
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l4))+12))
	aH = Fn38036(m, aG, l4)
	a = m.M
	if aH != 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(l4))+12))
	aJ = Fn38038(m, aI, l4)
	a = m.M
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, v(u(l4))+12))
	aL = Fn37986(m, aK, l4)
	a = m.M
	if aL != 0 {
		goto d
	}
	aM = *I(p.Add(a, v(u(l4))+12))
	aN = Fn38037(m, aM, l4)
	a = m.M
	if aN != 0 {
		goto d
	}
	aO = *I(p.Add(a, v(u(l4))+12))
	aP = Fn38039(m, aO, l4)
	a = m.M
	if aP != 0 {
		goto d
	}
	aQ = *I(p.Add(a, v(u(l4))+12))
	aR = Fn37987(m, aQ, l4)
	a = m.M
	if aR == 0 {
		goto a
	}
d:
	aS = *I(p.Add(a, v(u(c))+68))
	aT = *I(p.Add(a, v(u(c))+72))
	aU = m.G0
	x = 16
	q = aU - x
	m.G0 = q
	Fn29847(m, aS, aT, q+15)
	a = m.M
	m.G0 = q + x
	base.MemoryFill(m, c, i(0), i(37))
	aV = *I(p.Add(a, v(u(c))+68))
	aW = *I(p.Add(a, v(u(c))+72))
	Fn38869(m, l4, c, aV, aW, l1, l0, l3, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto o
	}
	a2 = m.G0
	A = 16
	l = a2 - A
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 8
	Fn30136(m, l+12)
	a = m.M
	m.G0 = l + A
a:
	a3 = m.G0
	C = 16
	n = a3 - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 68
	Fn29848(m, n+12)
	a = m.M
	m.G0 = n + C
g:
	m.G0 = c + 80
	return
e:
	H = i(*B(p.Add(a, v(u(l4))+8)))
	if 247 < u((H+-58)&255) {
		goto p
	}
	K = 50
	*B(p.Add(a, v(u(l4))+8)) = b(K)
p:
	goto f
b:
	a0 = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = m.G0
	z = 16
	k = a1 - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 68
	Fn29848(m, k+12)
	a = m.M
	m.G0 = k + z
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return
n:
	aC = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = m.G0
	t = 16
	f = aD - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 8
	Fn30136(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
o:
	aY = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = m.G0
	y = 16
	h = aZ - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 8
	Fn30136(m, h+12)
	a = m.M
	m.G0 = h + y
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
}
func Fn40043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var C, b, t, E, f, c, o, q, g, e, F, w, G, h, H, K i
	var L, N, O, k, l, x, y, z, r, A, P, Q, R, S, B, T i
	var U, s i
	var n, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah j
	var ai d
	_, _ = R, T
	C = m.G0
	b = C - 64
	m.G0 = b
	n = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = n
	*J(p.Add(a, v(u(b))+48)) = n
	t = 10841320
	*I(p.Add(a, v(u(b))+40)) = t
	*J(p.Add(a, v(u(b))+32)) = n
	*J(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn37562(m, b+4, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 8
	c = l1
	o = 2
	q = 1
b:
	g = c
f:
	e = g + 24
	if e == l2 {
		goto c
	}
	Fn29814(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	w = Fn40028(m, c, e, l3, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		goto g
	case 1:
		g = e
		goto f
	default:
	}
	h = q & 1
	if h != 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(b))+8))
	Fn40047(m, l0, b+40, c, l7, l8, e, H, K+-24, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, c, e, b+4, h, base.F64_eq(ai, d(0)))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	Fn40041(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = X
	k = 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = Y
	l = *I(p.Add(a, v(u(b))+4))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+k)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+f)), 0, 8))) = aa
	x = *I(p.Add(a, v(u(b))+8))
	y = x + -16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+f)), 0, 8))) = ab
	z = x + -8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+k)), 0, 8))) = ac
	r = 0
	if h == r {
		c = e
		o = r
		q = r
		goto b
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+f)), 0, 8))) = ad
	s = 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+s)), 0, 8))) = ae
	af = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+s)), 0, 8))) = af
	ag = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+f)), 0, 8))) = ag
	A = 0
	c = e
	o = A
	q = A
	goto b
d:
	T = Fn29799(m, b+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	m.G0 = b + 64
	return B
g:
	B = w
	goto d
a:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn29799(m, b+4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
e:
	return 0
c:
	Fn40042(m, l0, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = o
	goto d
	goto c
}
func Fn40052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var C, b, t, E, f, c, o, q, g, e, F, w, G, h, H, K i
	var L, N, O, k, l, x, y, z, r, A, P, Q, R, S, B, T i
	var U, s i
	var n, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah j
	var ai d
	_, _ = R, T
	C = m.G0
	b = C - 64
	m.G0 = b
	n = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = n
	*J(p.Add(a, v(u(b))+48)) = n
	t = 10841320
	*I(p.Add(a, v(u(b))+40)) = t
	*J(p.Add(a, v(u(b))+32)) = n
	*J(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn37562(m, b+4, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 8
	c = l1
	o = 2
	q = 1
b:
	g = c
f:
	e = g + 24
	if e == l2 {
		goto c
	}
	Fn29814(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	w = Fn40028(m, c, e, l3, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		goto g
	case 1:
		g = e
		goto f
	default:
	}
	h = q & 1
	if h != 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(b))+8))
	Fn40054(m, l0, b+40, c, l7, l8, e, H, K+-24, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, c, e, b+4, h, base.F64_eq(ai, d(0)))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	Fn40041(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = X
	k = 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = Y
	l = *I(p.Add(a, v(u(b))+4))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+k)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+f)), 0, 8))) = aa
	x = *I(p.Add(a, v(u(b))+8))
	y = x + -16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+f)), 0, 8))) = ab
	z = x + -8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+k)), 0, 8))) = ac
	r = 0
	if h == r {
		c = e
		o = r
		q = r
		goto b
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+f)), 0, 8))) = ad
	s = 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+s)), 0, 8))) = ae
	af = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+s)), 0, 8))) = af
	ag = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+f)), 0, 8))) = ag
	A = 0
	c = e
	o = A
	q = A
	goto b
d:
	T = Fn29799(m, b+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	m.G0 = b + 64
	return B
g:
	B = w
	goto d
a:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn29799(m, b+4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
e:
	return 0
c:
	Fn40042(m, l0, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = o
	goto d
	goto c
}
func Fn40161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var aB, b, aC, ak, Q, aD, aE, al, R, aF, aG, n, S, aH, aI, o i
	var T, aJ, aK, q, U, aL, aM, r, V, aN, aO, s, W, aP i
	var aQ, t, aR, aS, am, aT, x, X, Y, c, aU, y, z, aV, aW, aX d
	var aY, g, an, A, Z, ao, B, ap, w, C, aa, aq, aZ, E, F, a0 d
	var a1, a2, a3, h, ab, ac, ar, a4, G, H, a5, a6, a7, a8, k, as d
	var I, ad, ae, K, a9, ba, bb, at, bc, af, au, av, aw, ax, ag, ay d
	var ah, ai, aj, az, bd, be, e, bf, L, N, bg, bh, bi, bj, f, bk d
	var aA, bl, O, P, bm, bn, bo, bp, l d
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	t = base.F64_sub(d(1), aQ)
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+48)) = base.F64_mul(t, aR)
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	am = base.F64_mul(t, aS)
	*D(p.Add(a, v(u(b))+40)) = am
	aC = m.G0
	ak = 16
	Q = aC - ak
	m.G0 = Q
	aD = Fn29441(m, b+48, b+56, Q+15)
	a = m.M
	m.G0 = Q + ak
	if aD == 0 {
		x = am
		goto f
	}
	aE = m.G0
	al = 16
	R = aE - al
	m.G0 = R
	aF = Fn29441(m, b+40, b+56, R+15)
	a = m.M
	m.G0 = R + al
	if aF != 0 {
		goto g
	}
	aT = *D(p.Add(a, v(u(b))+40))
	x = aT
f:
	X = *D(p.Add(a, v(u(b))+48))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aG = m.G0
	n = aG - 16
	m.G0 = n
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto h
	}
	if u(S) < 1044816030 {
		g = d(1)
		goto a
	}
	aU = Fn11982(m, c, d(0))
	a = m.M
	g = aU
a:
	m.G0 = n + 16
	an = base.F64_sqrt(base.F64_add(base.F64_mul(Y, Y), base.F64_mul(X, X)))
	A = base.F64_div(X, an)
	*D(p.Add(a, v(u(b))+48)) = A
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ao = base.F64_sqrt(base.F64_add(base.F64_mul(x, x), base.F64_mul(Z, Z)))
	B = base.F64_div(x, ao)
	*D(p.Add(a, v(u(b))+40)) = B
	ap = *D(p.Add(a, u(l8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	C = base.F64_div(Y, an)
	aa = base.F64_mul(g, C)
	aq = base.F64_sqrt(base.F64_add(base.F64_mul(A, A), base.F64_mul(aa, aa)))
	*D(p.Add(a, v(u(b))+32)) = base.F64_div(A, aq)
	*D(p.Add(a, v(u(b))+24)) = base.F64_div(aa, aq)
	aI = m.G0
	o = aI - 16
	m.G0 = o
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto i
	}
	if u(T) < 1044816030 {
		h = d(1)
		goto b
	}
	aZ = Fn11982(m, w, d(0))
	a = m.M
	h = aZ
b:
	m.G0 = o + 16
	ab = base.F64_div(Z, ao)
	ac = base.F64_mul(h, ab)
	ar = base.F64_sqrt(base.F64_add(base.F64_mul(B, B), base.F64_mul(ac, ac)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_div(B, ar)
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(ac, ar)
	aK = m.G0
	q = aK - 16
	m.G0 = q
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto j
	}
	if u(U) < 1045430272 {
		k = c
		goto c
	}
	a4 = Fn11985(m, c, d(0), 0)
	a = m.M
	k = a4
c:
	m.G0 = q + 16
	as = base.F64_mul(k, C)
	*D(p.Add(a, u(b))) = base.F64_sub(d(1), base.F64_mul(as, as))
	I = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	a9 = Fn11981(m, base.F64_sub(base.F64_mul(I, ad), base.F64_mul(ae, K)), base.F64_add(base.F64_mul(I, K), base.F64_mul(ad, ae)))
	a = m.M
	ba = *D(p.Add(a, u(b)))
	bb = *D(p.Add(a, u(l8)))
	at = base.F64_mul(base.F64_mul(ba, bb), base.F64_add(a9, base.F64_mul(base.F64_sub(base.F64_mul(ad, base.F64_add(K, K)), base.F64_mul(ae, base.F64_add(I, I))), d(-0.5))))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	af = base.F64_div(base.F64_mul(ap, base.F64_sub(d(2), ap)), base.F64_mul(t, t))
	au = *D(p.Add(a, v(u(b))+40))
	av = d(1)
	aw = base.F64_sqrt(base.F64_add(base.F64_mul(af, base.F64_mul(au, au)), av))
	ax = *D(p.Add(a, v(u(b))+24))
	ag = *D(p.Add(a, v(u(b))+16))
	ay = *D(p.Add(a, v(u(b))+48))
	ah = base.F64_sqrt(base.F64_add(base.F64_mul(af, base.F64_mul(ay, ay)), av))
	ai = *D(p.Add(a, v(u(b))+32))
	aj = *D(p.Add(a, v(u(b))+8))
	az = base.F64_mul(ax, aj)
	*D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8))) = base.F64_mul(bc, base.F64_sub(base.F64_sub(base.F64_mul(aw, base.F64_mul(ax, ag)), base.F64_mul(ah, base.F64_mul(ai, aj))), base.F64_mul(at, az)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = base.F64_add(base.F64_add(az, base.F64_mul(ag, ai)), base.F64_div(base.F64_mul(ai, base.F64_sub(base.F64_mul(ag, base.F64_div(base.F64_mul(base.F64_add(ab, C), base.F64_mul(af, base.F64_sub(C, ab))), base.F64_add(ah, aw))), base.F64_mul(aj, at))), ah))
k:
	m.G0 = b + 64
	return
g:
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = base.F64_div(be, t)
	aM = m.G0
	r = aM - 16
	m.G0 = r
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto l
	}
	if u(V) < 1045430272 {
		f = e
		goto d
	}
	bf = Fn11985(m, e, d(0), 0)
	a = m.M
	f = bf
d:
	m.G0 = r + 16
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	if base.F64_lt(bd, d(0)) != 0 {
		goto m
	}
	aA = f
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8))) = base.F64_mul(bk, aA)
	aO = m.G0
	s = aO - 16
	m.G0 = s
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto o
	}
	if u(W) < 1044816030 {
		l = d(1)
		goto e
	}
	bl = Fn11982(m, e, d(0))
	a = m.M
	l = bl
e:
	m.G0 = s + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = l
	goto k
h:
	if !(u(S) < 2146435072) {
		g = base.F64_sub(c, c)
		goto a
	}
	aH = Fn11984(m, c, n)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	z = *D(p.Add(a, u(n)))
	switch aH & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	aV = Fn11982(m, z, y)
	a = m.M
	g = aV
	goto a
r:
	aY = Fn11985(m, z, y, 1)
	a = m.M
	g = aY
	goto a
q:
	aX = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(aX)
	goto a
p:
	aW = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(aW)
	goto a
i:
	if !(u(T) < 2146435072) {
		h = base.F64_sub(w, w)
		goto b
	}
	aJ = Fn11984(m, w, o)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	F = *D(p.Add(a, u(o)))
	switch aJ & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	a0 = Fn11982(m, F, E)
	a = m.M
	h = a0
	goto b
u:
	a3 = Fn11985(m, F, E, 1)
	a = m.M
	h = a3
	goto b
t:
	a2 = Fn11982(m, F, E)
	a = m.M
	h = base.F64_neg(a2)
	goto b
s:
	a1 = Fn11985(m, F, E, 1)
	a = m.M
	h = base.F64_neg(a1)
	goto b
j:
	if !(u(U) < 2146435072) {
		k = base.F64_sub(c, c)
		goto c
	}
	aL = Fn11984(m, c, q)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	H = *D(p.Add(a, u(q)))
	switch aL & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	a5 = Fn11985(m, H, G, 1)
	a = m.M
	k = a5
	goto c
x:
	a8 = Fn11982(m, H, G)
	a = m.M
	k = base.F64_neg(a8)
	goto c
w:
	a7 = Fn11985(m, H, G, 1)
	a = m.M
	k = base.F64_neg(a7)
	goto c
v:
	a6 = Fn11982(m, H, G)
	a = m.M
	k = a6
	goto c
l:
	if !(u(V) < 2146435072) {
		f = base.F64_sub(e, e)
		goto d
	}
	aN = Fn11984(m, e, r)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	N = *D(p.Add(a, u(r)))
	switch aN & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	bg = Fn11985(m, N, L, 1)
	a = m.M
	f = bg
	goto d
A:
	bj = Fn11982(m, N, L)
	a = m.M
	f = base.F64_neg(bj)
	goto d
z:
	bi = Fn11985(m, N, L, 1)
	a = m.M
	f = base.F64_neg(bi)
	goto d
y:
	bh = Fn11982(m, N, L)
	a = m.M
	f = bh
	goto d
m:
	aA = base.F64_neg(f)
	goto n
o:
	if !(u(W) < 2146435072) {
		l = base.F64_sub(e, e)
		goto e
	}
	aP = Fn11984(m, e, s)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	P = *D(p.Add(a, u(s)))
	switch aP & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	bm = Fn11982(m, P, O)
	a = m.M
	l = bm
	goto e
D:
	bp = Fn11985(m, P, O, 1)
	a = m.M
	l = bp
	goto e
C:
	bo = Fn11982(m, P, O)
	a = m.M
	l = base.F64_neg(bo)
	goto e
B:
	bn = Fn11985(m, P, O, 1)
	a = m.M
	l = base.F64_neg(bn)
	goto e
}
func Fn42010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, ah, aA, x, Z, aB, aC, y, aa, aD, aE i
	var z, ab, aF, F, aG, aH, aI, aJ, aK, G, aL, A, ac, aM, aN, B i
	var ad, aO, aP, H, aQ, aR, aS, aT, aU, aV, C, ae, aW i
	var c, E, aX, K, L, aY, aZ, a0, a1, l, a2, N, O, a3, a4, a5 d
	var a6, o, a7, P, Q, a8, a9, ba, bb, g, bc, bd, e, ai, n, aj d
	var h, ak, al, am, f, af, R, an, ao, k, be, S, T, bf, bg, bh d
	var bi, q, ap, t, bj, U, V, bk, bl, bm, bn, r, bo, bp, aq, bq d
	var ag, ar, as, at, w, br, W, X, bs, bt, bu, bv, s, bw d
	var bx, au, Y, by j
	_, _, _, _ = aJ, aK, aT, aU
	av = m.G0
	b = av - 32
	m.G0 = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aw = base.AtomicLoad32_8u(m, i(0), i(18372464))
	if aw&1 != 0 {
		goto j
	}
	ax = Fn8947(m, 18372464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372456, 8))) = 4609753056924675352
	Fn8949(m, 18372464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aA = m.G0
	x = aA - 16
	m.G0 = x
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto o
	}
	if u(Z) < 1044816030 {
		l = d(1)
		goto b
	}
	aX = Fn11982(m, c, d(0))
	a = m.M
	l = aX
b:
	m.G0 = x + 16
	aC = m.G0
	y = aC - 16
	m.G0 = y
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto p
	}
	if u(aa) < 1045430272 {
		o = c
		goto c
	}
	a2 = Fn11985(m, c, d(0), 0)
	a = m.M
	o = a2
c:
	m.G0 = y + 16
	aE = m.G0
	z = aE - 16
	m.G0 = z
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto q
	}
	if u(ab) < 1044816030 {
		g = d(1)
		goto d
	}
	a7 = Fn11982(m, E, d(0))
	a = m.M
	g = a7
d:
	m.G0 = z + 16
	switch ah {
	case 0:
		goto r
	case 1:
		ag = c
		ar = g
		goto k
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
i:
	m.G0 = b + 32
	return
a:
	return
o:
	if !(u(Z) < 2146435072) {
		l = base.F64_sub(c, c)
		goto b
	}
	aB = Fn11984(m, c, x)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	L = *D(p.Add(a, u(x)))
	switch aB & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aY = Fn11982(m, L, K)
	a = m.M
	l = aY
	goto b
w:
	a1 = Fn11985(m, L, K, 1)
	a = m.M
	l = a1
	goto b
v:
	a0 = Fn11982(m, L, K)
	a = m.M
	l = base.F64_neg(a0)
	goto b
u:
	aZ = Fn11985(m, L, K, 1)
	a = m.M
	l = base.F64_neg(aZ)
	goto b
p:
	if !(u(aa) < 2146435072) {
		o = base.F64_sub(c, c)
		goto c
	}
	aD = Fn11984(m, c, y)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	O = *D(p.Add(a, u(y)))
	switch aD & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	a3 = Fn11985(m, O, N, 1)
	a = m.M
	o = a3
	goto c
z:
	a6 = Fn11982(m, O, N)
	a = m.M
	o = base.F64_neg(a6)
	goto c
y:
	a5 = Fn11985(m, O, N, 1)
	a = m.M
	o = base.F64_neg(a5)
	goto c
x:
	a4 = Fn11982(m, O, N)
	a = m.M
	o = a4
	goto c
q:
	if !(u(ab) < 2146435072) {
		g = base.F64_sub(E, E)
		goto d
	}
	aF = Fn11984(m, E, z)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	Q = *D(p.Add(a, u(z)))
	switch aF & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	a8 = Fn11982(m, Q, P)
	a = m.M
	g = a8
	goto d
C:
	bb = Fn11985(m, Q, P, 1)
	a = m.M
	g = bb
	goto d
B:
	ba = Fn11982(m, Q, P)
	a = m.M
	g = base.F64_neg(ba)
	goto d
A:
	a9 = Fn11985(m, Q, P, 1)
	a = m.M
	g = base.F64_neg(a9)
	goto d
l:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aP = 0
	as = *D(p.Add(a, base.MemoryEA(m, 0, 18372456, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ag, as)), d(1e-10)) == aP {
		goto D
	}
	H = Fn41819(m, b+16, -20)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860655
	*I(p.Add(a, v(u(b))+4)) = 634160
	*I(p.Add(a, u(b))) = 246103
	Fn41820(m, H, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto E
	}
	goto l
r:
	ag = base.F64_neg(c)
	ar = base.F64_neg(g)
	goto k
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	if base.F64_lt(base.F64_abs(base.F64_add(base.F64_abs(e), d(-1))), d(1e-14)) == 0 {
		goto F
	}
	if base.F64_lt(e, d(0)) == 0 {
		goto G
	}
	F = Fn41819(m, b+16, -20)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729822
	*I(p.Add(a, v(u(b))+4)) = 634160
	*I(p.Add(a, u(b))) = 246103
	Fn41820(m, F, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto H
	}
	goto l
t:
	bc = *D(p.Add(a, v(u(l0))+296))
	bd = *D(p.Add(a, v(u(l0))+304))
	e = base.F64_add(base.F64_mul(bc, o), base.F64_mul(g, base.F64_mul(l, bd)))
	goto m
s:
	e = base.F64_mul(l, g)
	goto m
F:
	Y = base.I64_reinterpret_f64(e)
	G = base.I32_wrap_i64(j(v(Y)>>32)) & 2147483647
	if u(G) < 1072693248 {
		goto I
	}
	if G+-1072693248|base.I32_wrap_i64(Y) != 0 {
		goto J
	}
	if -1 < Y {
		goto K
	}
	ai = d(3.141592653589793)
L:
	k = ai
h:
	aL = m.G0
	A = aL - 16
	m.G0 = A
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto M
	}
	if u(ac) < 1045430272 {
		q = k
		goto e
	}
	be = Fn11985(m, k, d(0), 0)
	a = m.M
	q = be
e:
	m.G0 = A + 16
	ap = base.F64_div(k, q)
	*D(p.Add(a, u(l5))) = ap
	t = *D(p.Add(a, u(l2)))
	aN = m.G0
	B = aN - 16
	m.G0 = B
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto N
	}
	if u(ad) < 1045430272 {
		r = t
		goto f
	}
	bj = Fn11985(m, t, d(0), 0)
	a = m.M
	r = bj
f:
	m.G0 = B + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(l, ap), r)
	if ah == 2 {
		aq = o
		goto O
	}
	bo = *D(p.Add(a, v(u(l0))+304))
	bp = *D(p.Add(a, v(u(l0))+296))
	aq = base.F64_sub(base.F64_mul(bo, o), base.F64_mul(base.F64_mul(l, bp), g))
O:
	bq = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(aq, bq)
	goto i
G:
	au = 0
	*J(p.Add(a, u(l5))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = au
	goto i
H:
	aI = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 10891920
	aJ = Fn8971(m, F+8)
	a = m.M
	aK = Fn8959(m, F)
	a = m.M
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
I:
	if 1071644671 < u(G) {
		goto P
	}
	if u(G) < 1012924417 {
		ao = d(1.5707963267948966)
		goto n
	}
	n = base.F64_mul(e, e)
	k = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), e), d(1.5707963267948966))
	goto h
J:
	k = base.F64_div(d(0), base.F64_sub(e, e))
	goto h
K:
	ai = d(0)
	goto L
n:
	k = ao
	goto h
P:
	if !(-1 < Y) {
		aj = d(1)
		h = base.F64_mul(base.F64_add(e, aj), d(0.5))
		ak = base.F64_sqrt(h)
		al = base.F64_sub(d(1.5707963267948966), base.F64_add(ak, base.F64_add(base.F64_mul(ak, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aj))), d(-6.123233995736766e-17))))
		k = base.F64_add(al, al)
		goto h
	}
	am = d(1)
	f = base.F64_mul(base.F64_sub(am, e), d(0.5))
	af = base.F64_sqrt(f)
	R = base.F64_reinterpret_i64(base.I64_reinterpret_f64(af) & -4294967296)
	an = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), am)), af), base.F64_div(base.F64_sub(f, base.F64_mul(R, R)), base.F64_add(af, R))), R)
	ao = base.F64_add(an, an)
	goto n
M:
	if !(u(ac) < 2146435072) {
		q = base.F64_sub(k, k)
		goto e
	}
	aM = Fn11984(m, k, A)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	T = *D(p.Add(a, u(A)))
	switch aM & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	bf = Fn11985(m, T, S, 1)
	a = m.M
	q = bf
	goto e
S:
	bi = Fn11982(m, T, S)
	a = m.M
	q = base.F64_neg(bi)
	goto e
R:
	bh = Fn11985(m, T, S, 1)
	a = m.M
	q = base.F64_neg(bh)
	goto e
Q:
	bg = Fn11982(m, T, S)
	a = m.M
	q = bg
	goto e
N:
	if !(u(ad) < 2146435072) {
		r = base.F64_sub(t, t)
		goto f
	}
	aO = Fn11984(m, t, B)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	V = *D(p.Add(a, u(B)))
	switch aO & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	bk = Fn11985(m, V, U, 1)
	a = m.M
	r = bk
	goto f
V:
	bn = Fn11982(m, V, U)
	a = m.M
	r = base.F64_neg(bn)
	goto f
U:
	bm = Fn11985(m, V, U, 1)
	a = m.M
	r = base.F64_neg(bm)
	goto f
T:
	bl = Fn11982(m, V, U)
	a = m.M
	r = bl
	goto f
D:
	at = base.F64_add(ag, as)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = at
	w = *D(p.Add(a, u(l2)))
	aV = m.G0
	C = aV - 16
	m.G0 = C
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto W
	}
	if u(ae) < 1045430272 {
		s = w
		goto g
	}
	br = Fn11985(m, w, d(0), 0)
	a = m.M
	s = br
g:
	m.G0 = C + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(at, s)
	bw = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(ar, bw)
	goto i
E:
	aS = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 10891920
	aT = Fn8971(m, H+8)
	a = m.M
	aU = Fn8959(m, H)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
W:
	if !(u(ae) < 2146435072) {
		s = base.F64_sub(w, w)
		goto g
	}
	aW = Fn11984(m, w, C)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	X = *D(p.Add(a, u(C)))
	switch aW & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	bs = Fn11985(m, X, W, 1)
	a = m.M
	s = bs
	goto g
Z:
	bv = Fn11982(m, X, W)
	a = m.M
	s = base.F64_neg(bv)
	goto g
Y:
	bu = Fn11985(m, X, W, 1)
	a = m.M
	s = base.F64_neg(bu)
	goto g
X:
	bt = Fn11982(m, X, W)
	a = m.M
	s = bt
	goto g
}
func Fn42011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ay, e, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, H, aJ, aK, aL i
	var aM, aN, al, aO, t, Y, aP, aQ, w, Z, aR, aS, aT, aU, x, aa i
	var aV, ab, am, an, K, y, L, ac, ao, ap, N, z, O, ad, aq, ar i
	var P, A, Q i
	var l, b, R, ae, aW, c, aX, S, T, aY, aZ, a0, a1, n, a2, U d
	var V, a3, a4, a5, a6, k, a7, a8, a9, q, ba, bb, bc, W, X, bd d
	var be, bf, bg, r, as, at, au, s, o, bh, bi, bj, B, bk, af, f d
	var bl, C, bm, bn, bo, E, bp, ag, g, bq, br, bs, bt, F, bu, ah d
	var h, G d
	var bv, av, ai, aw, aj, ax, ak j
	_, _ = aM, aN
	ay = m.G0
	e = ay - 32
	m.G0 = e
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	az = base.AtomicLoad32_8u(m, i(0), i(18372480))
	if az&1 != 0 {
		goto i
	}
	aA = Fn8947(m, 18372480)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	if aA == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372472, 8))) = 4614256656552045848
	Fn8949(m, 18372480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
i:
	aD = base.AtomicLoad32_8u(m, i(0), i(18372496))
	if aD&1 != 0 {
		goto j
	}
	aE = Fn8947(m, 18372496)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if aE == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372488, 8))) = 4609753056924675352
	Fn8949(m, 18372496)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
j:
	R = Fn33775(m, b, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	aI = 0
	ae = *D(p.Add(a, base.MemoryEA(m, 0, 18372472, 8)))
	if base.F64_gt(R, ae) == aI {
		goto o
	}
	if base.F64_gt(base.F64_add(R, d(-1e-10)), ae) == 0 {
		c = ae
		goto k
	}
	H = Fn41819(m, e+16, -20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 412316860672
	*I(p.Add(a, v(u(e))+4)) = 633912
	*I(p.Add(a, u(e))) = 246103
	Fn41820(m, H, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = G
	m.G0 = e + 32
	return
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	switch al {
	case 0:
		goto q
	default:
	case 2, 3:
		goto r
	}
	bq = *D(p.Add(a, base.MemoryEA(m, 0, 18372488, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(c, bq)
	if base.F64_eq(l, l)&base.F64_eq(b, b) != 0 {
		goto s
	}
	h = base.F64_add(b, l)
a:
	G = h
	goto h
o:
	if base.F64_lt(R, d(1e-10)) == 0 {
		c = R
		goto k
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aW
	G = d(0)
	goto h
p:
	aL = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 10891920
	aM = Fn8971(m, H+8)
	a = m.M
	aN = Fn8959(m, H)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto d
q:
	bl = *D(p.Add(a, base.MemoryEA(m, 0, 18372488, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(bl, c)
	C = base.F64_neg(l)
	if base.F64_eq(C, C)&base.F64_eq(b, b) != 0 {
		goto t
	}
	g = base.F64_add(b, C)
b:
	G = g
	goto h
r:
	aO = m.G0
	t = aO - 16
	m.G0 = t
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto u
	}
	if u(Y) < 1044816030 {
		n = d(1)
		goto e
	}
	aX = Fn11982(m, c, d(0))
	a = m.M
	n = aX
e:
	m.G0 = t + 16
	aQ = m.G0
	w = aQ - 16
	m.G0 = w
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto v
	}
	if u(Z) < 1045430272 {
		k = c
		goto f
	}
	a2 = Fn11985(m, c, d(0), 0)
	a = m.M
	k = a2
f:
	m.G0 = w + 16
	if al != 2 {
		goto w
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = base.F64_div(base.F64_mul(l, k), c)
	a7 = Fn42012(m, e+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = a7
	as = n
	at = k
x:
	au = d(0)
	s = base.F64_mul(c, as)
	if base.F64_eq(s, au) != 0 {
		G = au
		goto h
	}
	o = base.F64_mul(b, at)
	if base.F64_eq(s, s)&base.F64_eq(o, o) != 0 {
		goto y
	}
	f = base.F64_add(o, s)
c:
	G = f
	goto h
u:
	if !(u(Y) < 2146435072) {
		n = base.F64_sub(c, c)
		goto e
	}
	aP = Fn11984(m, c, t)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	T = *D(p.Add(a, u(t)))
	switch aP & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aY = Fn11982(m, T, S)
	a = m.M
	n = aY
	goto e
B:
	a1 = Fn11985(m, T, S, 1)
	a = m.M
	n = a1
	goto e
A:
	a0 = Fn11982(m, T, S)
	a = m.M
	n = base.F64_neg(a0)
	goto e
z:
	aZ = Fn11985(m, T, S, 1)
	a = m.M
	n = base.F64_neg(aZ)
	goto e
v:
	if !(u(Z) < 2146435072) {
		k = base.F64_sub(c, c)
		goto f
	}
	aR = Fn11984(m, c, w)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	V = *D(p.Add(a, u(w)))
	switch aR & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	a3 = Fn11985(m, V, U, 1)
	a = m.M
	k = a3
	goto f
E:
	a6 = Fn11982(m, V, U)
	a = m.M
	k = base.F64_neg(a6)
	goto f
D:
	a5 = Fn11985(m, V, U, 1)
	a = m.M
	k = base.F64_neg(a5)
	goto f
C:
	a4 = Fn11982(m, V, U)
	a = m.M
	k = a4
	goto f
w:
	a8 = *D(p.Add(a, v(u(l0))+296))
	a9 = *D(p.Add(a, v(u(l0))+304))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = base.F64_add(base.F64_mul(n, a8), base.F64_div(base.F64_mul(base.F64_mul(l, k), a9), c))
	q = Fn42012(m, e+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = q
	ba = *D(p.Add(a, v(u(l0))+304))
	bb = *D(p.Add(a, v(u(l0))+296))
	aU = m.G0
	x = aU - 16
	m.G0 = x
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto F
	}
	if u(aa) < 1045430272 {
		r = q
		goto g
	}
	bc = Fn11985(m, q, d(0), 0)
	a = m.M
	r = bc
g:
	m.G0 = x + 16
	as = base.F64_sub(n, base.F64_mul(bb, r))
	at = base.F64_mul(k, ba)
	goto x
F:
	if !(u(aa) < 2146435072) {
		r = base.F64_sub(q, q)
		goto g
	}
	aV = Fn11984(m, q, x)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	X = *D(p.Add(a, u(x)))
	switch aV & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	bd = Fn11985(m, X, W, 1)
	a = m.M
	r = bd
	goto g
I:
	bg = Fn11982(m, X, W)
	a = m.M
	r = base.F64_neg(bg)
	goto g
H:
	bf = Fn11985(m, X, W, 1)
	a = m.M
	r = base.F64_neg(bf)
	goto g
G:
	be = Fn11982(m, X, W)
	a = m.M
	r = be
	goto g
y:
	av = base.I64_reinterpret_f64(s)
	ab = base.I32_wrap_i64(j(v(av) >> 32))
	am = base.I32_wrap_i64(av)
	if ab+-1072693248|am == 0 {
		bh = Fn11980(m, o)
		a = m.M
		f = bh
		goto c
	}
	an = i(u(ab)>>30) & 2
	ai = base.I64_reinterpret_f64(o)
	K = an | base.I32_wrap_i64(j(v(ai)>>63))
	y = base.I32_wrap_i64(j(v(ai)>>32)) & 2147483647
	if y|base.I32_wrap_i64(ai) != 0 {
		goto J
	}
	switch K {
	default:
		af = o
	case 2:
		goto K
	case 3:
		goto L
	}
l:
	f = af
	goto c
J:
	L = ab & 2147483647
	if L|am != 0 {
		goto M
	}
	f = base.F64_copysign(d(1.5707963267948966), o)
	goto c
L:
	f = d(-3.141592653589793)
	goto c
K:
	f = d(3.141592653589793)
	goto c
M:
	if L != 2146435072 {
		goto N
	}
	if y == 2146435072 {
		bi = *D(p.Add(a, base.MemoryEA(m, v(u(K<<3)), 9826144, 8)))
		f = bi
		goto c
	}
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(K<<3)), 9826176, 8)))
	af = bk
	goto l
N:
	if y == 2146435072 {
		goto O
	}
	if u(y) <= u(L+67108864) {
		goto P
	}
O:
	f = base.F64_copysign(d(1.5707963267948966), o)
	goto c
P:
	if an == 0 {
		goto Q
	}
	if u(y+67108864) < u(L) {
		B = d(0)
		goto R
	}
Q:
	bj = Fn11980(m, base.F64_abs(base.F64_div(o, s)))
	a = m.M
	B = bj
R:
	switch K {
	default:
		af = B
		goto l
	case 1:
		goto S
	case 2:
		goto T
	case 3:
	}
	f = base.F64_add(base.F64_add(B, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
T:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(B, d(-1.2246467991473532e-16)))
	goto c
S:
	f = base.F64_neg(B)
	goto c
t:
	aw = base.I64_reinterpret_f64(C)
	ac = base.I32_wrap_i64(j(v(aw) >> 32))
	ao = base.I32_wrap_i64(aw)
	if ac+-1072693248|ao == 0 {
		bm = Fn11980(m, b)
		a = m.M
		g = bm
		goto b
	}
	ap = i(u(ac)>>30) & 2
	aj = base.I64_reinterpret_f64(b)
	N = ap | base.I32_wrap_i64(j(v(aj)>>63))
	z = base.I32_wrap_i64(j(v(aj)>>32)) & 2147483647
	if z|base.I32_wrap_i64(aj) != 0 {
		goto U
	}
	switch N {
	default:
		ag = b
	case 2:
		goto V
	case 3:
		goto W
	}
m:
	g = ag
	goto b
U:
	O = ac & 2147483647
	if O|ao != 0 {
		goto X
	}
	g = base.F64_copysign(d(1.5707963267948966), b)
	goto b
W:
	g = d(-3.141592653589793)
	goto b
V:
	g = d(3.141592653589793)
	goto b
X:
	if O != 2146435072 {
		goto Y
	}
	if z == 2146435072 {
		bn = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826144, 8)))
		g = bn
		goto b
	}
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826176, 8)))
	ag = bp
	goto m
Y:
	if z == 2146435072 {
		goto Z
	}
	if u(z) <= u(O+67108864) {
		goto aa
	}
Z:
	g = base.F64_copysign(d(1.5707963267948966), b)
	goto b
aa:
	if ap == 0 {
		goto ab
	}
	if u(z+67108864) < u(O) {
		E = d(0)
		goto ac
	}
ab:
	bo = Fn11980(m, base.F64_abs(base.F64_div(b, C)))
	a = m.M
	E = bo
ac:
	switch N {
	default:
		ag = E
		goto m
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
	}
	g = base.F64_add(base.F64_add(E, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
ae:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(E, d(-1.2246467991473532e-16)))
	goto b
ad:
	g = base.F64_neg(E)
	goto b
s:
	ax = base.I64_reinterpret_f64(l)
	ad = base.I32_wrap_i64(j(v(ax) >> 32))
	aq = base.I32_wrap_i64(ax)
	if ad+-1072693248|aq == 0 {
		br = Fn11980(m, b)
		a = m.M
		h = br
		goto a
	}
	ar = i(u(ad)>>30) & 2
	ak = base.I64_reinterpret_f64(b)
	P = ar | base.I32_wrap_i64(j(v(ak)>>63))
	A = base.I32_wrap_i64(j(v(ak)>>32)) & 2147483647
	if A|base.I32_wrap_i64(ak) != 0 {
		goto af
	}
	switch P {
	default:
		ah = b
	case 2:
		goto ag
	case 3:
		goto ah
	}
n:
	h = ah
	goto a
af:
	Q = ad & 2147483647
	if Q|aq != 0 {
		goto ai
	}
	h = base.F64_copysign(d(1.5707963267948966), b)
	goto a
ah:
	h = d(-3.141592653589793)
	goto a
ag:
	h = d(3.141592653589793)
	goto a
ai:
	if Q != 2146435072 {
		goto aj
	}
	if A == 2146435072 {
		bs = *D(p.Add(a, base.MemoryEA(m, v(u(P<<3)), 9826144, 8)))
		h = bs
		goto a
	}
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(P<<3)), 9826176, 8)))
	ah = bu
	goto n
aj:
	if A == 2146435072 {
		goto ak
	}
	if u(A) <= u(Q+67108864) {
		goto al
	}
ak:
	h = base.F64_copysign(d(1.5707963267948966), b)
	goto a
al:
	if ar == 0 {
		goto am
	}
	if u(A+67108864) < u(Q) {
		F = d(0)
		goto an
	}
am:
	bt = Fn11980(m, base.F64_abs(base.F64_div(b, l)))
	a = m.M
	F = bt
an:
	switch P {
	default:
		ah = F
		goto n
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
	}
	h = base.F64_add(base.F64_add(F, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ap:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(F, d(-1.2246467991473532e-16)))
	goto a
ao:
	h = base.F64_neg(F)
	goto a
}
func Fn42646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, B, N, b, O, f, P, Q, g, R, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, q, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, n, x, aD, aE, o, y, aF i
	var C, E, aG, e, aH, r, s, aI, aJ, aK, aL, k, aM, t, w, aN d
	var aO, aP, aQ, l, F, G, z, H, A, K d
	var aR, aS, aT, aU, aV, aW j
	_, _, _ = au, av, ax
	L = m.G0
	c = L - 32
	m.G0 = c
	B = Fn9012(m, 384)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	b = Fn41958(m, B, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10951076
	f = Fn9646(m, c+16, 298090)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	C = Fn41896(m, l1, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8))) = C
	if base.F64_le(C, d(0)) != 0 {
		goto h
	}
	g = Fn9646(m, c, 304303)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	E = Fn41896(m, l1, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	*D(p.Add(a, v(u(b))+304)) = E
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < af {
		goto j
	}
	ag = *I(p.Add(a, u(g)))
	ah = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
j:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, u(f)))
	ak = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
k:
	if base.F64_le(E, d(0)) != 0 {
		goto f
	}
	h = Fn9646(m, c+16, 536267)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aG = Fn41900(m, l1, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	*D(p.Add(a, v(u(b))+296)) = aG
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto m
	}
	aA = *I(p.Add(a, u(h)))
	aB = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
m:
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, u(b))) = 10950620
	e = *D(p.Add(a, v(u(b))+80))
	aC = m.G0
	n = aC - 16
	m.G0 = n
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(x) {
		goto n
	}
	if u(x) < 1045430272 {
		k = e
		goto b
	}
	aH = Fn11985(m, e, d(0), 0)
	a = m.M
	k = aH
b:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 8))) = k
	aE = m.G0
	o = aE - 16
	m.G0 = o
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto o
	}
	if u(y) < 1044816030 {
		l = d(1)
		goto c
	}
	aM = Fn11982(m, e, d(0))
	a = m.M
	l = aM
c:
	m.G0 = o + 16
	*D(p.Add(a, v(u(b))+368)) = l
	F = d(1)
	G = *D(p.Add(a, v(u(b))+312))
	z = base.F64_div(F, G)
	*D(p.Add(a, v(u(b))+344)) = z
	H = *D(p.Add(a, v(u(b))+304))
	A = base.F64_div(F, H)
	*D(p.Add(a, v(u(b))+336)) = A
	K = d(0.5)
	*D(p.Add(a, v(u(b))+360)) = base.F64_mul(G, K)
	*D(p.Add(a, v(u(b))+352)) = base.F64_mul(H, K)
	*D(p.Add(a, v(u(b))+328)) = base.F64_add(z, z)
	*D(p.Add(a, v(u(b))+320)) = base.F64_add(A, A)
	m.G0 = c + 32
	return b
p:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, B, 384)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
g:
	return 0
a:
	aw = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	ax = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto e
f:
	q = Fn41819(m, c+16, -39)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 373662154875
	*I(p.Add(a, v(u(c))+4)) = 567673
	*I(p.Add(a, u(c))) = 247535
	Fn41820(m, q, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto q
	}
	goto p
h:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto r
	}
	ad = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
r:
	goto f
d:
	Y = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto s
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
i:
	U = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < V {
		goto t
	}
	W = *I(p.Add(a, u(g)))
	X = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto d
l:
	an = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ao {
		goto u
	}
	ap = *I(p.Add(a, u(h)))
	aq = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
q:
	at = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10891920
	au = Fn8971(m, q+8)
	a = m.M
	av = Fn8959(m, q)
	a = m.M
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
n:
	if !(u(x) < 2146435072) {
		k = base.F64_sub(e, e)
		goto b
	}
	aD = Fn11984(m, e, n)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	s = *D(p.Add(a, u(n)))
	switch aD & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	aI = Fn11985(m, s, r, 1)
	a = m.M
	k = aI
	goto b
x:
	aL = Fn11982(m, s, r)
	a = m.M
	k = base.F64_neg(aL)
	goto b
w:
	aK = Fn11985(m, s, r, 1)
	a = m.M
	k = base.F64_neg(aK)
	goto b
v:
	aJ = Fn11982(m, s, r)
	a = m.M
	k = aJ
	goto b
o:
	if !(u(y) < 2146435072) {
		l = base.F64_sub(e, e)
		goto c
	}
	aF = Fn11984(m, e, o)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	w = *D(p.Add(a, u(o)))
	switch aF & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	aN = Fn11982(m, w, t)
	a = m.M
	l = aN
	goto c
A:
	aQ = Fn11985(m, w, t, 1)
	a = m.M
	l = aQ
	goto c
z:
	aP = Fn11982(m, w, t)
	a = m.M
	l = base.F64_neg(aP)
	goto c
y:
	aO = Fn11985(m, w, t, 1)
	a = m.M
	l = base.F64_neg(aO)
	goto c
}
func Fn42655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var an, h, ao, ap, aq, ar, T, as, at, n, K, au, av, o, L, aw i
	var w, ax, ay, az, aA, aB, aC, q, N, aD, O, U, V, x, r, y i
	var W, aE i
	var f, aF, aG, aH, z, A, aI, aJ, aK, aL, l, aM, X, Y, Z, aa d
	var aN, aO, ab, aP, P, ac, ad, ae, af, ag, c, aQ, C, E, aR, aS d
	var aT, aU, k, Q, ah, ai, aV, aj, aW, F, G, aX, aY, aZ, a0, b d
	var a1, g, a2, a3, a4, s, a5, R, e, a6, a7, t, H, a8, a9, ak d
	var ba, bb, bc, al d
	var bd, am, S j
	_, _ = aA, aB
	an = m.G0
	h = an - 32
	m.G0 = h
	ao = base.AtomicLoad32_8u(m, i(0), i(18375520))
	if ao&1 != 0 {
		goto g
	}
	ap = Fn8947(m, 18375520)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	if ap == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375512, 8))) = 4609753056924675352
	Fn8949(m, 18375520)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
g:
	T = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	as = 0
	aF = *D(p.Add(a, base.MemoryEA(m, 0, 18375512, 8)))
	if base.F64_gt(base.F64_abs(base.F64_sub(base.F64_abs(f), aF)), d(1e-10)) == as {
		goto i
	}
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	at = m.G0
	n = at - 16
	m.G0 = n
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto j
	}
	if u(K) < 1045430272 {
		l = f
		goto b
	}
	aH = Fn11985(m, f, d(0), 0)
	a = m.M
	l = aH
b:
	m.G0 = n + 16
	aM = *D(p.Add(a, u(l3)))
	X = d(1)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	Z = base.F64_mul(l, Y)
	aa = d(0.5)
	aN = Fn9793(m, base.F64_div(base.F64_sub(X, Z), base.F64_add(Z, X)), base.F64_mul(Y, aa))
	a = m.M
	aO = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), aM), aa))
	a = m.M
	ab = *D(p.Add(a, v(u(l0))+304))
	aP = Fn9793(m, base.F64_div(aO, aN), ab)
	a = m.M
	P = base.F64_div(aG, aP)
	ac = base.F64_div(d(1), P)
	ad = base.F64_mul(base.F64_sub(P, ac), d(0.5))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = base.F64_mul(ab, ag)
	av = m.G0
	o = av - 16
	m.G0 = o
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto k
	}
	if u(L) < 1045430272 {
		k = c
		goto c
	}
	aQ = Fn11985(m, c, d(0), 0)
	a = m.M
	k = aQ
c:
	m.G0 = o + 16
	Q = base.F64_div(base.F64_sub(base.F64_mul(ad, ae), base.F64_mul(af, k)), base.F64_mul(base.F64_add(P, ac), d(0.5)))
	if base.F64_lt(base.F64_abs(base.F64_add(base.F64_abs(Q), d(-1))), d(1e-10)) == 0 {
		goto l
	}
	w = Fn41819(m, h+16, -20)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 429496729698
	*I(p.Add(a, v(u(h))+4)) = 580710
	*I(p.Add(a, u(h))) = 246517
	Fn41820(m, w, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
f:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	if aE != 1 {
		goto n
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = H
	al = t
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = al
	m.G0 = h + 32
	return
i:
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	if base.F64_gt(f, d(0)) != 0 {
		goto p
	}
	W = 96
q:
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(T+W)), 0, 8)))
	t = a7
	H = base.F64_mul(f, a6)
	goto f
l:
	ah = *D(p.Add(a, v(u(l0))+328))
	ai = d(1)
	aV = Fn9283(m, base.F64_div(base.F64_sub(ai, Q), base.F64_add(Q, ai)))
	a = m.M
	aj = base.F64_mul(aV, base.F64_mul(ah, d(0.5)))
	aC = m.G0
	q = aC - 16
	m.G0 = q
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto r
	}
	if u(N) < 1044816030 {
		b = d(1)
		goto d
	}
	aW = Fn11982(m, c, d(0))
	a = m.M
	b = aW
d:
	m.G0 = q + 16
	if base.F64_lt(base.F64_abs(b), d(1e-07)) == 0 {
		goto s
	}
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	t = aj
	H = base.F64_mul(ag, a1)
	goto f
j:
	if !(u(K) < 2146435072) {
		l = base.F64_sub(f, f)
		goto b
	}
	au = Fn11984(m, f, n)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	A = *D(p.Add(a, u(n)))
	switch au & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aI = Fn11985(m, A, z, 1)
	a = m.M
	l = aI
	goto b
v:
	aL = Fn11982(m, A, z)
	a = m.M
	l = base.F64_neg(aL)
	goto b
u:
	aK = Fn11985(m, A, z, 1)
	a = m.M
	l = base.F64_neg(aK)
	goto b
t:
	aJ = Fn11982(m, A, z)
	a = m.M
	l = aJ
	goto b
k:
	if !(u(L) < 2146435072) {
		k = base.F64_sub(c, c)
		goto c
	}
	aw = Fn11984(m, c, o)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	E = *D(p.Add(a, u(o)))
	switch aw & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aR = Fn11985(m, E, C, 1)
	a = m.M
	k = aR
	goto c
y:
	aU = Fn11982(m, E, C)
	a = m.M
	k = base.F64_neg(aU)
	goto c
x:
	aT = Fn11985(m, E, C, 1)
	a = m.M
	k = base.F64_neg(aT)
	goto c
w:
	aS = Fn11982(m, E, C)
	a = m.M
	k = aS
	goto c
m:
	az = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	aA = Fn8971(m, w+8)
	a = m.M
	aB = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto e
s:
	g = base.F64_add(base.F64_mul(ad, af), base.F64_mul(ae, k))
	if base.F64_eq(b, b)&base.F64_eq(g, g) != 0 {
		goto z
	}
	e = base.F64_add(g, b)
a:
	t = aj
	H = base.F64_mul(e, ah)
	goto f
r:
	if !(u(N) < 2146435072) {
		b = base.F64_sub(c, c)
		goto d
	}
	aD = Fn11984(m, c, q)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	G = *D(p.Add(a, u(q)))
	switch aD & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aX = Fn11982(m, G, F)
	a = m.M
	b = aX
	goto d
C:
	a0 = Fn11985(m, G, F, 1)
	a = m.M
	b = a0
	goto d
B:
	aZ = Fn11982(m, G, F)
	a = m.M
	b = base.F64_neg(aZ)
	goto d
A:
	aY = Fn11985(m, G, F, 1)
	a = m.M
	b = base.F64_neg(aY)
	goto d
z:
	am = base.I64_reinterpret_f64(b)
	O = base.I32_wrap_i64(j(v(am) >> 32))
	U = base.I32_wrap_i64(am)
	if O+-1072693248|U == 0 {
		a2 = Fn11980(m, g)
		a = m.M
		e = a2
		goto a
	}
	V = i(u(O)>>30) & 2
	S = base.I64_reinterpret_f64(g)
	x = V | base.I32_wrap_i64(j(v(S)>>63))
	r = base.I32_wrap_i64(j(v(S)>>32)) & 2147483647
	if r|base.I32_wrap_i64(S) != 0 {
		goto D
	}
	switch x {
	default:
		R = g
	case 2:
		goto E
	case 3:
		goto F
	}
h:
	e = R
	goto a
D:
	y = O & 2147483647
	if y|U != 0 {
		goto G
	}
	e = base.F64_copysign(d(1.5707963267948966), g)
	goto a
F:
	e = d(-3.141592653589793)
	goto a
E:
	e = d(3.141592653589793)
	goto a
G:
	if y != 2146435072 {
		goto H
	}
	if r == 2146435072 {
		a3 = *D(p.Add(a, base.MemoryEA(m, v(u(x<<3)), 9826144, 8)))
		e = a3
		goto a
	}
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(x<<3)), 9826176, 8)))
	R = a5
	goto h
H:
	if r == 2146435072 {
		goto I
	}
	if u(r) <= u(y+67108864) {
		goto J
	}
I:
	e = base.F64_copysign(d(1.5707963267948966), g)
	goto a
J:
	if V == 0 {
		goto K
	}
	if u(r+67108864) < u(y) {
		s = d(0)
		goto L
	}
K:
	a4 = Fn11980(m, base.F64_abs(base.F64_div(g, b)))
	a = m.M
	s = a4
L:
	switch x {
	default:
		R = s
		goto h
	case 1:
		goto M
	case 2:
		goto N
	case 3:
	}
	e = base.F64_add(base.F64_add(s, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
N:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(s, d(-1.2246467991473532e-16)))
	goto a
M:
	e = base.F64_neg(s)
	goto a
p:
	W = 88
	goto q
n:
	a8 = *D(p.Add(a, v(u(l0))+376))
	a9 = *D(p.Add(a, v(u(l0))+400))
	ak = base.F64_sub(H, a9)
	ba = *D(p.Add(a, v(u(l0))+368))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(base.F64_mul(t, a8), base.F64_mul(ak, ba))
	bb = *D(p.Add(a, v(u(l0))+376))
	bc = *D(p.Add(a, v(u(l0))+368))
	al = base.F64_sub(base.F64_mul(ak, bb), base.F64_mul(t, bc))
	goto o
}
func Fn43676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b, e, aj, N, ak, al, O, P, Q, g, o, q, R, r, d i
	var s, f, S, T, V, W, h, l, X, Y, am, Z, c, an, ao, t i
	var aa, ap, w, ab, aq, x, ac, n, ad, y, ae, z, ar, A, C, as i
	var D, E, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, F, af, G i
	var ag, H, K, aE, L, ah, aF i
	var aG, aH j
	_, _, _, _, _, _ = al, au, ax, aA, aC, aF
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 7529
	*I(p.Add(a, v(u(b))+24)) = 513227
	e = l0 + 3344
	*I(p.Add(a, v(u(b))+20)) = e
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aj&15 != 0 {
		goto e
	}
	N = 0
	ak = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(N), base.Ui32(i(10))))
	if ak == N {
		goto f
	}
e:
	al = Fn9547(m, e, 0)
	a = m.M
f:
	O = Fn9478(m, l1)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3372, 4)))
	Q = l0 + 3376
	if P != Q {
		goto g
	}
	ah = 0
h:
	aF = Fn9550(m, e)
	a = m.M
	m.G0 = b + 48
	return ah
g:
	g = P
	o = 0
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if O+1 != 0 {
		goto j
	}
	Z = 0
k:
	if Z != 0 {
		F = o
		goto l
	}
	c = Fn9626(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = 0
	aa = Fn64572(m, ao, 65536, t, t)
	a = m.M
	if aa == t {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 2
m:
	ap = *I(p.Add(a, u(c)))
	w = 0
	ab = Fn64572(m, ap, 2, w, w)
	a = m.M
	if ab == w {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 10809
n:
	aq = *I(p.Add(a, u(c)))
	x = 0
	ac = Fn64572(m, aq, 128, x, x)
	a = m.M
	if ac == x {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 7539
o:
	n = 26
p:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[10]))), 0, 1))))
	if ad == 47 {
		goto c
	}
	if ad == 92 {
		goto c
	}
	y = -1
	ae = n + y
	if ae != y {
		n = ae
		goto p
	}
	z = y
q:
	ar = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, ar, 64, A, A)
	a = m.M
	if C == A {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 25 - z
	*I(p.Add(a, u(C))) = z + 513228
r:
	as = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, as, 256, D, D)
	a = m.M
	if E == D {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 10
	*I(p.Add(a, u(E))) = 1466707
s:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 548, 4)))
	*I(p.Add(a, v(u(b))+4)) = at
	*I(p.Add(a, u(b))) = l1
	au = Fn9627(m, c, 10809, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto t
	}
	aC = Fn9629(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	F = o + 1
l:
	af = *I(p.Add(a, v(u(g))+4))
	if af == 0 {
		goto u
	}
	G = af
v:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ag != 0 {
		G = ag
		goto v
	}
	L = G
w:
	if L != Q {
		g = L
		o = F
		goto i
	}
	ah = F
	goto h
j:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if R != 0 {
		goto x
	}
	X = q
	Y = 0
y:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Z = Y - am
	goto k
x:
	r = l1 + 1
	d = q
	s = O + 0
	f = R
z:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if f&255 != S {
		h = d
		l = f
		goto b
	}
	if S == 0 {
		h = d
		l = f
		goto b
	}
	if s == 0 {
		h = d
		l = f
		goto b
	}
	T = 1
	V = d + T
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if W != 0 {
		r = r + T
		d = V
		s = s + -1
		f = W
		goto z
	}
	h = V
	l = 0
b:
	X = h
	Y = l & 255
	goto y
a:
	az = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn12971(m, b+20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
d:
	return 0
c:
	z = n
	goto q
t:
	aw = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn9629(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
u:
	H = g
A:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != aE {
		H = K
		goto A
	}
	L = K
	goto w
}
func Fn43960(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, t, h, w, x, y, z, A, k, l, C, D, n, o i
	var d, E, F, G, H, J, e, K, L, N, O, P, Q, R, f, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, q, au, av, aw, ax, ay i
	var az, g i
	var aA, aB, aC, aD j
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if s == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if t == 0 {
		goto d
	}
	g = 0
b:
	m.G0 = c + 16
	return g
d:
	h = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380704, 1))))
	if w != 1 {
		g = h
		goto b
	}
	x = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380706, 1))))
	if y&1 == x {
		g = h
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18380716, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if k < z {
		goto g
	}
	l = k
h:
	if l == 0 {
		g = h
		goto b
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18380728, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if n < C {
		goto i
	}
	o = n
j:
	if o == 0 {
		g = h
		goto b
	}
	d = Fn9012(m, 44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(F)
	*I(p.Add(a, u(d))) = 11013432
	base.MemoryFill(m, d+8, i(0), i(36))
	Fn45036(m, c+4, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	H = *I(p.Add(a, u(d)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	e = m.T0[J].(func(*base.Module, i) i)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, e, c+4, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		goto k
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	f = m.T0[R].(func(*base.Module, i) i)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, f, c+4, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto l
	}
	if W == 0 {
		goto m
	}
	ao = *I(p.Add(a, u(f)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	m.T0[ap].(func(*base.Module, i))(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = 0
n:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < au {
		goto o
	}
	av = *I(p.Add(a, v(u(c))+4))
	aw = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, av, aw&2147483647)
	a = m.M
o:
	ax = *I(p.Add(a, u(d)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	m.T0[ay].(func(*base.Module, i))(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if q != 0 {
		g = h
		goto b
	}
	g = 1
	goto b
g:
	l = A
	goto h
i:
	o = D
	goto j
a:
	return 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = f
	*I(p.Add(a, v(u(l0))+172)) = e
	q = 1
	goto n
e:
	ak = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i))(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
f:
	ag = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < ah {
		goto p
	}
	ai = *I(p.Add(a, v(u(c))+4))
	aj = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto e
c:
	ac = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	m.T0[ae].(func(*base.Module, i))(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto f
l:
	Y = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn45294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a7, d, A, a8, au, a9, ba, bb, bc, C, bd, be, bf, bg, bh, l i
	var bi, bj, bk, bl, bm, bn, bo, bp, av, aw, ax, D, ay, bq, az, aA i
	var c, aB, s, aC, br, aD, aE, X, Y, bs, Z, aF, aG, bt, bu, aa i
	var aH, aI, ab, aJ, E, aK, bv, ac, ad, aL, g, F, G, aM, aN, bw i
	var H, ae, bx, L, by, aO, af, bz, aP, ag, t, k, aQ, e, w, bA i
	var aR, x, ah, N, bB, aS, aT, bC, ai, f, n, bD, aj, bE, bF, O i
	var bG, bH, ak, bI, aU, bJ, aV, al, P, bK, aW, am, q, bL, aX, y i
	var an, Q, bM, bN, aY, ao, R, bO, aZ, a0, bP, ap, h, K, bQ, o i
	var bR, bS, T, bT, bU, bV, bW, a1, aq, V, bX, a2, ar, a3, bY, a4 i
	var bZ, b0, a5, as, r, b1, a6, z, at, W, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci i
	var cj, ck, cl, cm j
	_, _, _ = ba, bo, ci
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 125
	*I(p.Add(a, v(u(d))+40)) = 510835
	A = l0 + 4
	*I(p.Add(a, v(u(d))+36)) = A
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if a8&15 != 0 {
		goto m
	}
	au = 0
	a9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(au), base.Ui32(i(10))))
	if a9 == au {
		goto n
	}
m:
	ba = Fn9547(m, A, 0)
	a = m.M
n:
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18381664, 4)))
	C = bc + l2*12
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if bd < bb {
		goto o
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = be
	cj = *J(p.Add(a, u(C)))
	*J(p.Add(a, v(u(d))+24)) = cj
p:
	l = Fn45295(m, d, l1, d+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto q
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if av == 0 {
		goto b
	}
	aw = l0 + 44
	ax = aw
	D = av
r:
	ay = Fn15126(m, D+16, l)
	a = m.M
	if ay&255 != 0 {
		az = ay
		goto s
	}
	bq = Fn15126(m, D+28, l+12)
	a = m.M
	az = bq
s:
	aA = base.I32_extend8_s(az)
	if aA < 0 {
		goto t
	}
	c = D
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(u(aA)>>29)&4)), 0, 4)))
	if aB != 0 {
		ax = c
		D = aB
		goto r
	}
	if c == aw {
		goto b
	}
	s = c + 16
	aC = Fn15126(m, l, s)
	a = m.M
	if aC&255 != 0 {
		aD = aC
		goto v
	}
	br = Fn15126(m, l+12, c+28)
	a = m.M
	aD = br
v:
	if base.I32_extend8_s(aD) < 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if aE != 0 {
		goto w
	}
	X = c
x:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X != bs {
		X = Y
		goto x
	}
	aG = Y
y:
	bt = *I(p.Add(a, v(u(l0))+40))
	if bt != c {
		goto z
	}
	*I(p.Add(a, v(u(l0))+40)) = aG
z:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = bu + -1
	aa = *I(p.Add(a, v(u(l0))+44))
	aH = *I(p.Add(a, u(c)))
	if aH == 0 {
		E = c
		goto A
	}
	aI = *I(p.Add(a, v(u(c))+4))
	if aI == 0 {
		ac = c
		ad = aH
		goto d
	}
	ab = aI
B:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aJ != 0 {
		ab = aJ
		goto B
	}
	E = ab
A:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if aK != 0 {
		ac = E
		ad = aK
		goto d
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	g = E
	F = 0
	G = bv
	aM = 1
C:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if g != aN {
		goto D
	}
	*I(p.Add(a, u(G))) = F
	if g != aa {
		goto E
	}
	H = F
	ae = 0
e:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if g == c {
		ag = H
		goto F
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(g))+8)) = L
	by = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if c != by {
		goto G
	}
	*I(p.Add(a, u(L))) = g
H:
	aO = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4))) = g
	*I(p.Add(a, u(g))) = aO
	af = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(g))+4)) = af
	if af == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = g
I:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(g))+12)) = b(bz)
	if H == c {
		goto J
	}
	aP = H
K:
	ag = aP
F:
	if ag == 0 {
		goto c
	}
	if bx&1 == 0 {
		goto c
	}
	if aM == 0 {
		goto L
	}
	t = ag
	k = ae
M:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	e = *I(p.Add(a, v(u(k))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == w {
		goto N
	}
	if aQ&1 != 0 {
		ai = t
		f = k
		goto O
	}
	bA = 1
	*B(p.Add(a, v(u(k))+12)) = b(bA)
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aR)
	x = *I(p.Add(a, v(u(e))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(e))+4)) = ah
	if ah == aR {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = e
P:
	N = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = N
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if e != bB {
		goto Q
	}
	*I(p.Add(a, u(N))) = x
R:
	*I(p.Add(a, u(x))) = e
	*I(p.Add(a, v(u(e))+8)) = x
	aS = *I(p.Add(a, u(k)))
	if t == aS {
		goto S
	}
	aT = t
T:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	ai = aT
	f = bC
O:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n == 0 {
		goto U
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bD != 1 {
		goto V
	}
U:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if aj == 0 {
		goto W
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))))
	if bE != 1 {
		aU = aj
		goto f
	}
W:
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bF)
	O = *I(p.Add(a, v(u(f))+8))
	if O == ai {
		goto X
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 1))))
	if bG != 0 {
		a2 = ai
		ar = O
		goto g
	}
X:
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 1))) = b(bH)
a:
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 23, 1))))
	if -1 < b3 {
		goto Y
	}
	b4 = *I(p.Add(a, v(u(s))+12))
	b5 = *I(p.Add(a, v(u(s))+20))
	Fn9018(m, b4, b5&2147483647)
	a = m.M
Y:
	b6 = i(*S(p.Add(a, v(u(s))+11)))
	if -1 < b6 {
		goto Z
	}
	b7 = *I(p.Add(a, u(s)))
	b8 = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
Z:
	Fn9018(m, c, 44)
	a = m.M
	cm = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = cm + 1
b:
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 23, 1))))
	if -1 < b9 {
		goto aa
	}
	ca = *I(p.Add(a, v(u(l))+12))
	cb = *I(p.Add(a, v(u(l))+20))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
aa:
	cc = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < cc {
		goto ab
	}
	cd = *I(p.Add(a, u(l)))
	ce = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
ab:
	cf = i(*S(p.Add(a, v(u(d))+35)))
	if -1 < cf {
		goto ac
	}
	cg = *I(p.Add(a, v(u(d))+24))
	ch = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
ac:
	ci = Fn9550(m, A)
	a = m.M
	m.G0 = d + 48
	return
h:
	bn = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bo = Fn12971(m, d+36)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto ad
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
ad:
	return
o:
	bf = *I(p.Add(a, u(C)))
	bg = *I(p.Add(a, v(u(C))+4))
	Fn7948(m, d+24, bf, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	goto p
q:
	bj = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bk {
		goto ae
	}
	bl = *I(p.Add(a, v(u(d))+24))
	bm = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
ae:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto h
t:
	c = ax
	goto u
w:
	Z = aE
af:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aF != 0 {
		Z = aF
		goto af
	}
	aG = Z
	goto y
d:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = aL
	g = ac
	F = ad
	G = aL
	aM = 0
	goto C
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = F
	H = aa
	ae = aN
	goto e
E:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = aa
	ae = bw
	goto e
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = g
	goto H
J:
	aP = g
	goto K
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 1))) = b(b1)
	a6 = 1
	*B(p.Add(a, v(u(r))+12)) = b(a6)
	z = *I(p.Add(a, u(r)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, u(r))) = at
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 1))) = b(a6)
	if at == 0 {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = r
ag:
	W = *I(p.Add(a, v(u(r))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = W
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if r != b2 {
		goto ah
	}
	*I(p.Add(a, u(W))) = z
ai:
	*I(p.Add(a, v(u(r))+8)) = z
	*I(p.Add(a, v(u(z))+4)) = r
	goto a
j:
	a5 = K
	as = h
	goto i
c:
	goto a
L:
	b0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))) = b(b0)
	goto c
g:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if ar == bY {
		goto aj
	}
	a4 = 0
ak:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(a3+a4)), 0, 4)))
	t = a2
	k = bZ
	goto M
N:
	if aQ&1 != 0 {
		ap = t
		h = k
		goto al
	}
	bN = 1
	*B(p.Add(a, v(u(k))+12)) = b(bN)
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aY)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, u(e))) = ao
	if ao == aY {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4))) = e
am:
	R = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = R
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if e != bO {
		goto an
	}
	*I(p.Add(a, u(R))) = w
ao:
	*I(p.Add(a, v(u(w))+4)) = e
	*I(p.Add(a, v(u(e))+8)) = w
	aZ = *I(p.Add(a, v(u(k))+4))
	if t == aZ {
		goto ap
	}
	a0 = t
aq:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	ap = a0
	h = bP
al:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if K == 0 {
		goto ar
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if bQ != 1 {
		goto j
	}
ar:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if o == 0 {
		goto as
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if bR != 1 {
		goto at
	}
as:
	bS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(bS)
	T = *I(p.Add(a, v(u(h))+8))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 1))))
	if bT != 1 {
		goto au
	}
	if T != ap {
		a2 = ap
		ar = T
		goto g
	}
au:
	bU = 1
	*B(p.Add(a, v(u(T))+12)) = b(bU)
	goto a
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = x
	goto R
S:
	aT = k
	goto T
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 1))) = b(bL)
	aX = 1
	*B(p.Add(a, v(u(q))+12)) = b(aX)
	y = *I(p.Add(a, v(u(q))+4))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(q))+4)) = an
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 12, 1))) = b(aX)
	if an == 0 {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4))) = q
av:
	Q = *I(p.Add(a, v(u(q))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = Q
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if q != bM {
		goto aw
	}
	*I(p.Add(a, u(Q))) = y
ax:
	*I(p.Add(a, v(u(q))+8)) = y
	*I(p.Add(a, u(y))) = q
	goto a
l:
	bJ = 1
	*B(p.Add(a, v(u(n))+12)) = b(bJ)
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aV)
	al = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, u(f))) = al
	if al == aV {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4))) = f
ay:
	P = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(n))+8)) = P
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if f != bK {
		goto az
	}
	*I(p.Add(a, u(P))) = n
aA:
	*I(p.Add(a, v(u(f))+8)) = n
	*I(p.Add(a, v(u(n))+4)) = f
	aW = f
	am = n
	goto k
f:
	aW = aU
	am = f
	goto k
V:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ak == 0 {
		goto l
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 1))))
	if bI == 1 {
		goto l
	}
	aU = ak
	goto f
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = n
	goto aA
aw:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = y
	goto ax
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = w
	goto ao
ap:
	a0 = k
	goto aq
at:
	if K == 0 {
		goto aB
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if bV != 1 {
		goto j
	}
aB:
	bW = 1
	*B(p.Add(a, v(u(o))+12)) = b(bW)
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(a1)
	aq = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(h))+4)) = aq
	if aq == a1 {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4))) = h
aC:
	V = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(o))+8)) = V
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if h != bX {
		goto aD
	}
	*I(p.Add(a, u(V))) = o
aE:
	*I(p.Add(a, v(u(h))+8)) = o
	*I(p.Add(a, u(o))) = h
	a5 = h
	as = o
	goto i
aD:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = o
	goto aE
aj:
	a4 = 4
	goto ak
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = z
	goto ai
}
func Fn46094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, z, A, B, l, f, n, C, D, o, q, E, F, G, H i
	var c, d, J, K, L, N, O, P, Q, R, S, r, g, h, s, T i
	var U, k, V, W, X, Y, Z, aa, t, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, e, w, x, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av j
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	z = Fn48002(m, l3, l4, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = 1
		goto c
	}
	B = *I(p.Add(a, v(u(b))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = l
	f = l
d:
	if f == 0 {
		goto e
	}
	n = Fn52206(m, 256, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	k = Fn50114(m, n, U, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 236, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, k, l1+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = k
	Fn46090(m, l0, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, t, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto h
	}
	af = *I(p.Add(a, v(u(b))+12))
	ag = Fn47997(m, af, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto i
	}
h:
	Fn46088(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 1
c:
	w = *I(p.Add(a, v(u(b))+12))
	x = 0
	*I(p.Add(a, v(u(b))+12)) = x
	if w == x {
		goto j
	}
	ak = Fn47998(m, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9018(m, ak, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	m.T0[an].(func(*base.Module, i))(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return e
a:
	ap = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	m.T0[as].(func(*base.Module, i))(m, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
b:
	return 0
e:
	o = *I(p.Add(a, v(u(b))+12))
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if o == q {
		goto m
	}
	E = Fn47998(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9018(m, E, 12)
	a = m.M
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	c = H
n:
	if c == G {
		goto o
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, d, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto p
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = c + 4
		goto n
	}
p:
	Fn46088(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = 0
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	if h == g {
		goto q
	}
	s = 62 - base.I32_clz((h-g)>>2)<<1
r:
	Fn46089(m, g, h, s, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = r
	goto c
q:
	s = r
	goto r
g:
	W = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, n)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
i:
	aj = *I(p.Add(a, v(u(b))+8))
	f = aj
	goto d
	goto b
}
func Fn46102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, b, B, C, D, n, g, c, E, F, o, q, G, K, L, N i
	var d, e, O, P, Q, R, S, T, U, V, W, r, k, l, s, X i
	var t, Y, w, Z, aa, ab, ac, ad, ae, af, ag, ah, f, x, y, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar i
	var z, as j
	A = m.G0
	b = A - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	B = Fn48002(m, l3, l4, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		f = 1
		goto c
	}
	D = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = n
	g = n
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 36, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = z
	t = 0
	*H(p.Add(a, v(u(c))+8)) = h(t)
	*I(p.Add(a, v(u(c))+4)) = 11077776
	*I(p.Add(a, u(c))) = 11077636
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = t
g:
	*I(p.Add(a, v(u(b))+4)) = c
	Fn46105(m, l0, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, w, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto h
	}
	ad = *I(p.Add(a, v(u(b))+12))
	ae = Fn47997(m, ad, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto i
	}
h:
	Fn46103(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 1
c:
	x = *I(p.Add(a, v(u(b))+12))
	y = 0
	*I(p.Add(a, v(u(b))+12)) = y
	if x == y {
		goto j
	}
	ai = Fn47998(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9018(m, ai, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	m.T0[al].(func(*base.Module, i))(m, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return f
a:
	an = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	m.T0[aq].(func(*base.Module, i))(m, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
b:
	return 0
e:
	o = *I(p.Add(a, v(u(b))+12))
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if o == q {
		goto m
	}
	G = Fn47998(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9018(m, G, 12)
	a = m.M
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = *I(p.Add(a, u(l0)))
	d = N
n:
	if d == L {
		goto o
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto p
	}
	S = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = d + 4
		goto n
	}
p:
	Fn46103(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 1
	goto c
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
o:
	r = 0
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	if l == k {
		goto q
	}
	s = 62 - base.I32_clz((l-k)>>2)<<1
r:
	Fn46104(m, k, l, s, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = r
	goto c
q:
	s = r
	goto r
i:
	ah = *I(p.Add(a, v(u(b))+8))
	g = ah
	goto d
	goto b
}
func Fn46115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, g, c, B, C, n, o, D, E, F, G i
	var d, e, H, J, K, L, N, O, P, Q, R, h, k, q, r, S i
	var T, s, U, V, W, X, Y, Z, aa, ab, ac, f, t, w, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am i
	var an j
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	y = Fn48002(m, l3, l4, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
	A = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 48, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 11110460
	*I(p.Add(a, u(c))) = 11110344
	base.MemoryFill(m, c+8, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46118(m, l0, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto h
	}
	Y = *I(p.Add(a, v(u(b))+8))
	Z = Fn47997(m, Y, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto i
	}
h:
	Fn46116(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto j
	}
	ad = Fn47998(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9018(m, ad, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	m.T0[ag].(func(*base.Module, i))(m, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return f
a:
	ai = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	m.T0[al].(func(*base.Module, i))(m, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto m
	}
	D = Fn47998(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9018(m, D, 12)
	a = m.M
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, u(l0)))
	d = G
n:
	if d == F {
		goto o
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
		goto p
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
		goto n
	}
p:
	Fn46116(m, l0)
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
o:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	q = 0
	if h == k {
		goto q
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
r:
	Fn46117(m, k, h, b+12, r, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
	goto c
q:
	r = q
	goto r
i:
	ac = *I(p.Add(a, v(u(b))+4))
	g = ac
	goto d
	goto b
}
func Fn46120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, g, c, B, C, n, o, D, E, F, G i
	var d, e, H, J, K, L, N, O, P, Q, R, h, k, q, r, S i
	var T, s, U, V, W, X, Y, Z, aa, ab, ac, f, t, w, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am i
	var an j
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	y = Fn48002(m, l3, l4, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
	A = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 48, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 11110744
	*I(p.Add(a, u(c))) = 11110628
	base.MemoryFill(m, c+8, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46123(m, l0, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto h
	}
	Y = *I(p.Add(a, v(u(b))+8))
	Z = Fn47997(m, Y, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto i
	}
h:
	Fn46121(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto j
	}
	ad = Fn47998(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9018(m, ad, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	m.T0[ag].(func(*base.Module, i))(m, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return f
a:
	ai = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	m.T0[al].(func(*base.Module, i))(m, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto m
	}
	D = Fn47998(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9018(m, D, 12)
	a = m.M
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, u(l0)))
	d = G
n:
	if d == F {
		goto o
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
		goto p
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
		goto n
	}
p:
	Fn46121(m, l0)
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
o:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	q = 0
	if h == k {
		goto q
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
r:
	Fn46122(m, k, h, b+12, r, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
	goto c
q:
	r = q
	goto r
i:
	ac = *I(p.Add(a, v(u(b))+4))
	g = ac
	goto d
	goto b
}
func Fn46355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, G, b, H, J, K, t, L, N, w, x, q, c, r, e, y i
	var z, A, C, l, n, D, E, O, o, P, f, Q, R, T, U, V i
	var W, g, X, Y, Z, aa, ab, ac, ad, ae, af, ag, s, ah, ai, aj i
	var F, ak, al, am, an, ao, ap, aq, ar, as, at, au, h, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, k i
	var aF, aG, aH, aI, aJ j
	_, _, _, _, _ = Y, ar, at, aw, aD
	d = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	if l3 == d {
		k = d
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if H == 0 {
		k = d
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 88, 4)))
	t = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 4)))
	if N == 0 {
		goto d
	}
	w = 414075
	x = i(*B(p.Add(a, u(l3))))
	if x != 0 {
		goto g
	}
	D = w
	E = 0
h:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if E-O == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = o
	base.MemoryFill(m, b+36, i(0), i(40))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = P
	*I(p.Add(a, v(u(o))+184)) = b + 32
	*I(p.Add(a, v(u(b))+28)) = 0
	f = Fn11138(m, b+16, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn46967(m, o, f, b+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < af {
		goto j
	}
	ag = *I(p.Add(a, u(f)))
	Fn9058(m, ag)
	a = m.M
j:
	if R != 0 {
		goto k
	}
	s = *I(p.Add(a, v(u(b))+28))
	if s != 0 {
		goto l
	}
	*I(p.Add(a, u(b))) = l3
	Fn52178(m, 3510, 0, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
k:
	aD = Fn46843(m, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = 1
c:
	m.G0 = b + 80
	return k
a:
	return 0
e:
	h = Fn11138(m, b+32, 438499)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn27109(m, t, h, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto m
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aB {
		k = d
		goto c
	}
	aC = *I(p.Add(a, u(h)))
	Fn9058(m, aC)
	a = m.M
	k = d
	goto c
n:
	at = Fn46843(m, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
b:
	aq = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn46843(m, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
d:
	g = Fn11138(m, b+32, 439765)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn27220(m, t, g, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto o
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ad {
		goto e
	}
	ae = *I(p.Add(a, u(g)))
	Fn9058(m, ae)
	a = m.M
	goto e
g:
	q = l3 + 1
	c = w
	r = 20
	e = x
p:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != y {
		l = c
		n = e
		goto f
	}
	if y == 0 {
		l = c
		n = e
		goto f
	}
	if r == 0 {
		l = c
		n = e
		goto f
	}
	z = 1
	A = c + z
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if C != 0 {
		q = q + z
		c = A
		r = r + -1
		e = C
		goto p
	}
	l = A
	n = 0
f:
	D = l
	E = n & 255
	goto h
i:
	U = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto q
	}
	W = *I(p.Add(a, u(f)))
	Fn9058(m, W)
	a = m.M
q:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
o:
	aa = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto r
	}
	ac = *I(p.Add(a, u(g)))
	Fn9058(m, ac)
	a = m.M
r:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-48)), 0, 4)))
	F = s + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aH = m.T0[al].(func(*base.Module, i) j)(m, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 128, 4)))
	m.T0[ao].(func(*base.Module, i, j))(m, l1, aH)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto n
m:
	ay = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto s
	}
	aA = *I(p.Add(a, u(h)))
	Fn9058(m, aA)
	a = m.M
s:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn46534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ac, ad, c, ae, F, af, d, e, G, K, ag, t, o, L, N, O i
	var ah, ai, aj, ak, w, A, f, g, P, Q, al, x, q, R, S, T i
	var am, an, ao, ap, U, C, aq, V, j, l, W, X, ar, y, r, Y i
	var Z, aa, as, at, au, av, ab, D, s, aw, z, ax, ay, az, aA, aB i
	var aC, aD, aE, E, aF, n i
	ac = l1
	ad = m.G0
	c = ad - 1280
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1264, 8))) = 0
	base.MemoryFill(m, c+848, i(0), i(413))
	*J(p.Add(a, v(u(c))+840)) = 0
	base.MemoryFill(m, c+424, i(0), i(413))
	*J(p.Add(a, v(u(c))+416)) = 0
	base.MemoryFill(m, c, i(0), i(413))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if ae == 0 {
		goto d
	}
	F = 0
	Fn52178(m, 1223, F, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	n = 1
a:
	m.G0 = c + 1280
	return n
d:
	d = c + 868
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(ac)
	e = 0
e:
	G = d + e
	if e == 192 {
		goto f
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G+7)), 0, 1))) = b(K)
	if K != 0 {
		e = e + 1
		goto e
	}
g:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	t = 0
	o = e + 8
h:
	L = d + o
	if t == 192 {
		goto i
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		t = t + O
		o = o + O
		goto h
	}
j:
	ai = o + -5
	*H(p.Add(a, u(d))) = h(ai)
	aj = i(*H(p.Add(a, v(u(d))+2)))
	ak = o - aj + -8
	*H(p.Add(a, v(u(d))+4)) = h(ak)
	*I(p.Add(a, v(u(c))+1268)) = 460
	*I(p.Add(a, v(u(c))+1264)) = 511775
	w = 0
	*I(p.Add(a, v(u(c))+864)) = w
	*I(p.Add(a, v(u(c))+852)) = l6
	*I(p.Add(a, v(u(c))+848)) = 10
	*I(p.Add(a, v(u(c))+856)) = w
	A = c + 1276
	*I(p.Add(a, v(u(c))+860)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = c + 848
	f = c + 444
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(w)
	g = w
k:
	P = f + g
	if g == 192 {
		goto l
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P+7)), 0, 1))) = b(Q)
	if Q != 0 {
		g = g + 1
		goto k
	}
m:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	x = 0
	q = g + 8
n:
	R = f + q
	if x == 192 {
		goto o
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(S)
	T = 1
	if S != 0 {
		x = x + T
		q = q + T
		goto n
	}
p:
	an = q + -5
	*H(p.Add(a, u(f))) = h(an)
	ao = i(*H(p.Add(a, v(u(f))+2)))
	ap = q - ao + -8
	*H(p.Add(a, v(u(f))+4)) = h(ap)
	*I(p.Add(a, v(u(c))+844)) = 464
	*I(p.Add(a, v(u(c))+840)) = 511775
	U = 0
	*I(p.Add(a, v(u(c))+440)) = U
	*J(p.Add(a, v(u(c))+424)) = 4294967296
	C = *I(p.Add(a, v(u(c))+1276))
	*I(p.Add(a, v(u(c))+432)) = C
	if C == U {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = c + 432
q:
	*I(p.Add(a, v(u(c))+436)) = A
	aq = *I(p.Add(a, v(u(c))+1272))
	V = 1
	*I(p.Add(a, v(u(c))+1272)) = aq + V
	*I(p.Add(a, v(u(c))+1276)) = c + 424
	j = c + 20
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))) = b(V)
	l = 0
r:
	W = j + l
	if l == 192 {
		goto s
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W+7)), 0, 1))) = b(X)
	if X != 0 {
		l = l + 1
		goto r
	}
t:
	*H(p.Add(a, v(u(j))+2)) = h(l)
	y = 0
	r = l + 8
u:
	Y = j + r
	if y == 192 {
		goto v
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(Z)
	aa = 1
	if Z != 0 {
		y = y + aa
		r = r + aa
		goto u
	}
w:
	at = r + -5
	*H(p.Add(a, u(j))) = h(at)
	au = i(*H(p.Add(a, v(u(j))+2)))
	av = r - au + -8
	*H(p.Add(a, v(u(j))+4)) = h(av)
	*I(p.Add(a, v(u(c))+420)) = 468
	*I(p.Add(a, v(u(c))+416)) = 511775
	ab = 0
	*I(p.Add(a, v(u(c))+16)) = ab
	*J(p.Add(a, u(c))) = 4294967296
	D = *I(p.Add(a, v(u(c))+1276))
	*I(p.Add(a, v(u(c))+8)) = D
	if D == ab {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = c + 8
x:
	*I(p.Add(a, v(u(c))+12)) = A
	s = 1
	aw = *I(p.Add(a, v(u(c))+1272))
	*I(p.Add(a, v(u(c))+1272)) = aw + s
	z = l0 + 776
	*I(p.Add(a, v(u(c))+1276)) = c
	if l4 == 0 {
		goto y
	}
	ax = Fn15008(m, z, c+848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		n = s
		goto a
	}
	az = Fn15008(m, z, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		n = s
		goto a
	}
	aB = Fn15008(m, z, c+424)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		goto c
	}
	n = s
	goto a
b:
	return 0
f:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+7)), 0, 1))) = b(ag)
	goto g
i:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ah)
	goto j
l:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+7)), 0, 1))) = b(al)
	goto m
o:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(am)
	goto p
s:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W+7)), 0, 1))) = b(ar)
	goto t
v:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(as)
	goto w
c:
	E = 0
	if l7 == E {
		n = E
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+864))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = aF
	n = E
	goto a
y:
	aD = Fn15020(m, z, c+1272, base.I64_extend_i32_u(l5))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD != 0 {
		n = s
		goto a
	}
	goto c
	goto c
}
func Fn46552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, z, R, c, T, U, g, A, V, h, C, d, D i
	var l, W, X, Y, E, e, Z, n, o, aa, ab, q, F, f, G, r i
	var H, s, ac, t, w, ad, x, y, ae, af, K, ag, ah, ai, aj, ak i
	var al, L, N, am, an, ao, ap, aq, ar i
	var as j
	_, _, _, _ = ag, aj, ao, aq
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	z = m.T0[Q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	c = Fn9626(m, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 0
	A = Fn64572(m, U, 65536, g, g)
	a = m.M
	if A == g {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 2
h:
	V = *I(p.Add(a, u(c)))
	h = 0
	C = Fn64572(m, V, 2, h, h)
	a = m.M
	if C == h {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 13321
i:
	d = 47
j:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 1))))
	if D == 47 {
		goto d
	}
	if D == 92 {
		goto d
	}
	d = d + -1
	goto j
b:
	m.G0 = b + 32
	return z ^ 1
k:
	aq = Fn9629(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
g:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if L < 0 {
		goto l
	}
	N = L
m:
	if N == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	Fn46553(m, b+8, l0+4, l1, 9958345, b+28, b+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(b))+8))
	ao = Fn12400(m, an+28, l2)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto b
	}
a:
	return 0
d:
	l = 0
	if (d+-3)&-5 != 26 {
		e = l
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if W != 112 {
		e = l
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if X != 108 {
		e = l
		goto c
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 1))))
	if Y == 95 {
		goto n
	}
	E = 0
o:
	e = E
c:
	if e == 0 {
		goto e
	}
	Z = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, Z, 512, n, n)
	a = m.M
	if o == n {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	aa = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aa
e:
	ab = *I(p.Add(a, u(c)))
	q = 0
	F = Fn64572(m, ab, 128, q, q)
	a = m.M
	if F == q {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 96
p:
	f = 43
q:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 1))))
	if G == 47 {
		goto f
	}
	if G == 92 {
		goto f
	}
	r = -1
	H = f + r
	if H != r {
		f = H
		goto q
	}
	s = r
r:
	ac = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, ac, 64, t, t)
	a = m.M
	if w == t {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 42 - s
	*I(p.Add(a, u(w))) = s + 511871
s:
	ad = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ad, 256, x, x)
	a = m.M
	if y == x {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 3
	*I(p.Add(a, u(y))) = 93010
t:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if af < 0 {
		goto u
	}
	K = l1
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = K
	ag = Fn9627(m, c, 13321, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto w
	}
	goto k
n:
	E = 305676
	goto o
w:
	ai = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn9629(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
f:
	s = f
	goto r
u:
	K = ae
	goto v
l:
	N = al
	goto m
}
func Fn46715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, C, D, R, g, S, j, T, k, U, E, F, G i
	var l, n, I, e, V, J, W, K, X, o, Y, q, Z, d, aa, ab i
	var ac, L, r, s, ad, ae, c, af, f, ag, N, O, t, w, ah, ai i
	var P, Q, aj, ak i
	if 9999 < u(l0) {
		goto a
	}
	x = 65535
	y = 100
	z = base.I32_div_u_s(l0&x, y)
	A = 1
	C = z << (uint(A) % 32)
	D = (l0 - z*y) & x << (uint(A) % 32)
	if u(l0) < 1000 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(R)
	g = l1 + 1
c:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(S)
	j = g + 1
d:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(T)
	k = j + 1
e:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(U)
	return k + 1
a:
	if 99999999 < u(l0) {
		goto f
	}
	E = 10000
	F = base.I32_div_u_s(l0, E)
	G = l0 - F*E
	l = 65535
	n = 100
	I = base.I32_div_u_s(G&l, n)
	e = 1
	V = base.I32_div_u_s(l0, i(1000000))
	J = V << (uint(e) % 32)
	W = base.I32_rem_u_s(F&l, n)
	K = W << (uint(e) % 32)
	if u(l0) < 10000000 {
		goto g
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(X)
	o = l1 + 1
h:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(Y)
	q = o + 1
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(Z)
	d = q + 1
j:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u((G-I*n)&l<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 2))) = h(aa)
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(I<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+1)) = h(ab)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 10039569, 1))))
	*B(p.Add(a, u(d))) = b(ac)
	return d + 5
k:
	if u(l0) < 10 {
		k = l1
		goto e
	}
	j = l1
	goto d
b:
	if u(l0) < 100 {
		goto k
	}
	g = l1
	goto c
f:
	L = 100000000
	r = base.I32_div_u_s(l0, L)
	s = l0 - r*L
	if u(l0) < 1000000000 {
		goto l
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(r<<1)), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(ad)
	c = l1 + 2
m:
	af = base.I32_div_u_s(s, i(1000000))
	f = 1
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(af<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(ag)
	N = 10000
	O = base.I32_div_u_s(s, N)
	t = 65535
	w = 100
	ah = base.I32_rem_u_s(O&t, w)
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(ai)
	P = s - O*N
	Q = base.I32_div_u_s(P&t, w)
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(aj)
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u((P-Q*w)&t<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(ak)
	return c + 8
n:
	if u(l0) < 100000 {
		d = l1
		goto j
	}
	q = l1
	goto i
g:
	if u(l0) < 1000000 {
		goto n
	}
	o = l1
	goto h
l:
	ae = r | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(ae)
	c = l1 + 1
	goto m
}
func Fn46716(m *base.Module) {
	a := m.M
	var g, h, l, n, o, q, r, s, t, u, v, w, e, x, y, d i
	var z, A i
	var f, c j
	_, _, _, _, _, _, _, _ = g, l, o, r, t, v, x, z
	g = Fn11138(m, 18385532, 323657)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = Fn9255(m, 19201, 0, 1024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn11138(m, 18385544, 9359917)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9255(m, 19202, 0, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn11138(m, 18385556, 540602)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9255(m, 19203, 0, 1024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18385576, 8))) = f
	*J(p.Add(a, k[16])) = f
	*I(p.Add(a, base.MemoryEA(m, 0, 18385612, 4))) = 18385556
	*I(p.Add(a, k[17])) = e
	*B(p.Add(a, base.MemoryEA(m, 0, 18385616, 1))) = b(e)
	*I(p.Add(a, k[18])) = e
	x = Fn9255(m, 19204, e, 1024)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18385632, 8))) = c
	*J(p.Add(a, k[19])) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18385664, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18385672, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18385736, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18385744, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18385828, 8))) = c
	*J(p.Add(a, k[20])) = c
	*J(p.Add(a, k[21])) = c
	*I(p.Add(a, k[22])) = d
	*I(p.Add(a, k[23])) = d
	*I(p.Add(a, k[24])) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 18385836, 4))) = d
	*B(p.Add(a, k[25])) = b(d)
	z = Fn9255(m, 19205, d, 1024)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
}
func Fn46746(m *base.Module, l0 int32) int64 {
	a := m.M
	var al, am, an, ao, ap, r, aq, z, A, b, B, ar, as, at, C, k i
	var au, D, E, av, aw, s, ax, F, G, c, H, h, ay, az, aA, aB i
	var aC, t, aD, J, K, d, L, aE, aF, aG, N, l, aH, O, P, aI i
	var aJ, w, aK, Q, R, e, S, x, aL, aM, aN, aO, aP, y, aQ, T i
	var U, f, V, aR, aS, aT, W, n, aU, X, Y, Z, o, aV, aa, ab i
	var ac, q, aW, ad, ae i
	var af, ag, ah, ai, aj, ak, g j
	_, _, _, _, _ = au, aH, aU, aV, aW
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 148, 4)))
	af = m.T0[am].(func(*base.Module, i) j)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if af != -1 {
		g = af
		goto b
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 304, 4)))
	r = m.T0[ap].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if z == A {
		goto c
	}
	b = z
d:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 100, 4)))
	ag = m.T0[as].(func(*base.Module, i) j)(m, B+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if ag != -1 {
		g = ag
		goto b
	}
	C = b + 4
	k = *I(p.Add(a, v(u(r))+4))
	au = base.B2i32(b == k)
	if b == k {
		goto e
	}
	D = C
f:
	if b == k {
		goto g
	}
	E = C
h:
	if E != A {
		b = D
		goto d
	}
c:
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 336, 4)))
	s = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if F == G {
		goto i
	}
	c = F
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = H + 32
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 124, 4)))
	ah = m.T0[az].(func(*base.Module, i) j)(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if ah != -1 {
		g = ah
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 144, 4)))
	t = m.T0[aC].(func(*base.Module, i) i)(m, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if J == K {
		goto k
	}
	d = J
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 60, 4)))
	ai = m.T0[aF].(func(*base.Module, i) j)(m, L+4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ai != -1 {
		g = ai
		goto b
	}
	N = d + 4
	l = *I(p.Add(a, v(u(t))+4))
	aH = base.B2i32(d == l)
	if d == l {
		goto m
	}
	O = N
n:
	if d == l {
		goto o
	}
	P = N
p:
	if P != K {
		d = O
		goto l
	}
k:
	aI = *I(p.Add(a, u(h)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 156, 4)))
	w = m.T0[aJ].(func(*base.Module, i) i)(m, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if Q == R {
		goto q
	}
	e = Q
r:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = S + 32
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 124, 4)))
	aj = m.T0[aM].(func(*base.Module, i) j)(m, x)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aj != -1 {
		g = aj
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 144, 4)))
	y = m.T0[aP].(func(*base.Module, i) i)(m, x)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if T == U {
		goto s
	}
	f = T
t:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 60, 4)))
	ak = m.T0[aS].(func(*base.Module, i) j)(m, V+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ak != -1 {
		g = ak
		goto b
	}
	W = f + 4
	n = *I(p.Add(a, v(u(y))+4))
	aU = base.B2i32(f == n)
	if f == n {
		goto u
	}
	X = W
v:
	if f == n {
		goto w
	}
	Y = W
x:
	if Y != U {
		f = X
		goto t
	}
s:
	Z = e + 4
	o = *I(p.Add(a, v(u(w))+4))
	aV = base.B2i32(e == o)
	if e == o {
		goto y
	}
	aa = Z
z:
	if e == o {
		goto A
	}
	ab = Z
B:
	if ab != R {
		e = aa
		goto r
	}
q:
	ac = c + 4
	q = *I(p.Add(a, v(u(s))+4))
	aW = base.B2i32(c == q)
	if c == q {
		goto C
	}
	ad = ac
D:
	if c == q {
		goto E
	}
	ae = ac
F:
	if ae != G {
		c = ad
		goto j
	}
i:
	g = -1
b:
	return g
a:
	return 0
e:
	D = b
	goto f
g:
	E = k
	goto h
m:
	O = d
	goto n
o:
	P = l
	goto p
u:
	X = f
	goto v
w:
	Y = n
	goto x
y:
	aa = e
	goto z
A:
	ab = o
	goto B
C:
	ad = c
	goto D
E:
	ae = q
	goto F
}
func Fn47052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, k, l, w, x, y, n, z, A, o, B, C, f, D, E i
	var q, F, G, H, K, L, d, r, N, O, g, P, h, Q, R, e i
	var T, U, V, s, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var c, ai, aj, ak, al i
	var am, an, ao, ap j
	_, _, _, _, _ = K, ac, ae, ai, ak
	t = m.G0
	b = t - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+116)) = k
	*I(p.Add(a, v(u(b))+68)) = l0
	base.MemoryFill(m, b+72, i(0), i(40))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(b))+112)) = w
	*I(p.Add(a, v(u(l0))+184)) = b + 68
	*I(p.Add(a, v(u(b))+64)) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto g
	}
	n = l1
h:
	z = Fn46334(m, k, n, 2, b+120)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	o = 1
	if z != 0 {
		c = o
		goto a
	}
	B = Fn46840(m, l0, l1, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		c = o
		goto a
	}
	f = *I(p.Add(a, v(u(b))+64))
	if f != 0 {
		goto i
	}
	c = 0
a:
	ai = Fn46843(m, b+68)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn46335(m, b+116)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.G0 = b + 128
	return c
f:
	*I(p.Add(a, v(u(d))+1764)) = r
	*I(p.Add(a, v(u(b))+8)) = 11027920
	ag = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < ag {
		c = g
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, ah)
	a = m.M
	c = g
	goto a
c:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn46843(m, b+68)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn46335(m, b+116)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
b:
	return 0
g:
	n = x
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+44)) = 0
	*I(p.Add(a, v(u(b))+8)) = 11027920
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-48)), 0, 4)))
	q = f + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	am = m.T0[G].(func(*base.Module, i) j)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	K = Fn48501(m, b+8, am, 1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(l0))+132))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = O
	*I(p.Add(a, v(u(b))+4)) = N
	g = Fn47030(m, l0, b+8, b+4, b+3, b+2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+4))
	if g|base.B2i32(h == 0) != 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 196, 4)))
	e = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	*I(p.Add(a, u(l3))) = e
	if e != 0 {
		goto j
	}
	s = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = s
	Fn46851(m, l0, b+124)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	goto f
d:
	Y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11027920
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, aa)
	a = m.M
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
e:
	X = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = r
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto d
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	s = e + V
	goto k
}
func Fn47053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, k, l, w, x, y, n, z, A, o, B, C, f, D, E i
	var q, F, G, H, K, L, d, r, N, O, g, P, h, Q, R, e i
	var T, U, V, s, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var c, ai, aj, ak, al i
	var am, an, ao, ap j
	_, _, _, _, _ = K, ac, ae, ai, ak
	t = m.G0
	b = t - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+116)) = k
	*I(p.Add(a, v(u(b))+68)) = l0
	base.MemoryFill(m, b+72, i(0), i(40))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(b))+112)) = w
	*I(p.Add(a, v(u(l0))+184)) = b + 68
	*I(p.Add(a, v(u(b))+64)) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto g
	}
	n = l1
h:
	z = Fn46334(m, k, n, 2, b+120)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	o = 1
	if z != 0 {
		c = o
		goto a
	}
	B = Fn46840(m, l0, l1, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		c = o
		goto a
	}
	f = *I(p.Add(a, v(u(b))+64))
	if f != 0 {
		goto i
	}
	c = 0
a:
	ai = Fn46843(m, b+68)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn46335(m, b+116)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.G0 = b + 128
	return c
f:
	*I(p.Add(a, v(u(d))+1764)) = r
	*I(p.Add(a, v(u(b))+8)) = 11027920
	ag = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < ag {
		c = g
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, ah)
	a = m.M
	c = g
	goto a
c:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn46843(m, b+68)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn46335(m, b+116)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
b:
	return 0
g:
	n = x
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+44)) = 0
	*I(p.Add(a, v(u(b))+8)) = 11027920
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-48)), 0, 4)))
	q = f + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	am = m.T0[G].(func(*base.Module, i) j)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	K = Fn48501(m, b+8, am, 2, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(l0))+132))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = O
	*I(p.Add(a, v(u(b))+4)) = N
	g = Fn47030(m, l0, b+8, b+4, b+3, b+2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+4))
	if g|base.B2i32(h == 0) != 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 196, 4)))
	e = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	*I(p.Add(a, u(l3))) = e
	if e != 0 {
		goto j
	}
	s = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = s
	Fn46851(m, l0, b+124)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	goto f
d:
	Y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11027920
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, aa)
	a = m.M
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
e:
	X = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = r
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto d
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	s = e + V
	goto k
}
func Fn47110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, E, F, q, G, H, K, c, L, d, N, O, r, P, Q i
	var R, s, T, h, t, g, w, U, x, e, y, V, k, W, z, X i
	var Y, Z, aa, A, B, f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, l, n, C, aq, ar, o, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK j
	_, _ = as, aA
	D = m.G0
	b = D - 80
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	q = l1 + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aG = m.T0[H].(func(*base.Module, i) j)(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if c == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aG
	*J(p.Add(a, v(u(c))+4)) = 4294967297
	*I(p.Add(a, u(c))) = 11027352
j:
	d = Fn46828(m, b+32, l0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	Fn50490(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	r = Fn48497(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	s = m.T0[R].(func(*base.Module, i) i)(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	h = d + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 4, 4)))
	if t == 0 {
		goto f
	}
	g = t
	w = h
k:
	U = Fn25398(m, g+16, s)
	a = m.M
	x = base.I32_extend8_s(U)
	if x < 0 {
		goto l
	}
	e = g
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(x)>>29)&4)), 0, 4)))
	if y != 0 {
		g = y
		w = e
		goto k
	}
	if e == h {
		goto f
	}
	V = Fn25398(m, s, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(V) {
		k = e
		goto n
	}
f:
	k = h
n:
	if k != d+16 {
		goto o
	}
	z = 0
p:
	X = Fn47146(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		o = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	Z = Fn48002(m, z, c, b+28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+28))
	if Z != 0 {
		l = A
		n = 1
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(b))+24)) = B
	f = B
q:
	if f == 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l3, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto i
	}
	Fn47992(m, b+12, f, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn46373(m, l2, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto r
	}
	aj = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < aj {
		goto i
	}
	ak = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, ak)
	a = m.M
i:
	al = *I(p.Add(a, v(u(b))+28))
	am = Fn47997(m, al, b+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
	ao = *I(p.Add(a, v(u(b))+24))
	f = ao
	goto q
b:
	return 0
d:
	aC = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto s
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	m.T0[aE].(func(*base.Module, i))(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
s:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
c:
	az = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn46829(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto d
l:
	e = w
	goto m
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	z = W
	goto p
a:
	ax = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+28, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto c
e:
	as = Fn46829(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	m.T0[av].(func(*base.Module, i))(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
t:
	m.G0 = b + 80
	return o
g:
	C = 0
	*I(p.Add(a, v(u(b))+28)) = C
	if l == C {
		o = n
		goto e
	}
	aq = Fn47998(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9018(m, aq, 12)
	a = m.M
	o = n
	goto e
h:
	ap = *I(p.Add(a, v(u(b))+28))
	l = ap
	n = base.B2i32(f != 0)
	goto g
r:
	ag = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ah {
		goto u
	}
	ai = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, ai)
	a = m.M
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn52406(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, x, o, y, z, q, A, C, D, E, F, G, H, e, K i
	var f, L, N, O, P, Q, R, S, r, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var g, ak, al, am, h, an, d, ao, l, s, n, t, ap, aq j
	_, _, _ = an, ap, aq
	w = m.G0
	c = w - 16
	m.G0 = c
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(x)
	o = 18402644
	*I(p.Add(a, v(u(c))+8)) = o
	Fn8039(m, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402717, 1))))
	if z != 0 {
		goto k
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18402724, 4)))
	if q != 0 {
		goto l
	}
	Fn8007(m, 18402668, c+8)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	return 0
f:
	aq = Fn7923(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
g:
	Fn8008(m, 18402668, c+8, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ap = Fn7923(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
d:
	t = n + h
	goto g
h:
	s = 9223372036854775807
	if h^s < l {
		t = s
		goto g
	}
	n = l
	goto d
i:
	l = d * 1000
	goto h
e:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ae = 0
	*I(p.Add(a, k[26])) = ae
	af = 1
	*B(p.Add(a, v(u(c))+12)) = b(af)
	Fn8006(m, 18402668)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
k:
	ab = i(*B(p.Add(a, v(u(c))+12)))
	if ab != 1 {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+8))
	Fn8040(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	m.G0 = c + 16
	return 0
l:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	ak = Fn7923(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= ak {
		goto n
	}
	al = Fn7923(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g <= al {
		goto c
	}
	am = Fn7923(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = g - am
	if h < 1 {
		goto f
	}
	an = Fn7923(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn7920(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if base.B2i32(d == 0) == 0 {
		goto o
	}
	n = 0
	goto d
n:
	H = 0
	e = *I(p.Add(a, k[27]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, k[27])) = K
	*I(p.Add(a, v(u(e))+16)) = H
	f = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18402728, 4))) = f
	L = i(*B(p.Add(a, v(u(c))+12)))
	if L != 0 {
		goto p
	}
	Fn8001(m, 63, 482176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto e
o:
	if d < 1 {
		goto q
	}
	if 9223372036854775 < v(d) {
		l = 9223372036854775807
		goto h
	}
	goto i
q:
	if 18437520701672696841 <= v(d) {
		goto i
	}
	n = j(-9223372036854775807 - 1)
	goto d
b:
	X = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if Y != 1 {
		goto r
	}
	Z = *I(p.Add(a, v(u(c))+8))
	Fn8040(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
r:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
p:
	O = *I(p.Add(a, v(u(c))+8))
	Fn8040(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = 0
	*B(p.Add(a, v(u(c))+12)) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+8))
	if r != 0 {
		goto s
	}
	Fn8001(m, 63, 34946)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto e
s:
	U = i(*B(p.Add(a, v(u(c))+12)))
	if U != 1 {
		goto t
	}
	Fn8001(m, 16, 482050)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto e
t:
	Fn8039(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn53104(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, r, s, t, c, w, x, y, z, A, B, e, C, f i
	var D, E, F, G, H, K, L, g, h, N, O, P, d, Q, R, T i
	var V, W, X, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am i
	var an, n, ao j
	_, _, _ = A, N, af
	o = m.G0
	b = o - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 23791
	*I(p.Add(a, v(u(b))+40)) = 518332
	an = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = an
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if s == 0 {
		goto d
	}
	t = 0
	c = *I(p.Add(a, k[28]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
	w = base.AtomicLoad32_8u(m, c, i(28))
	if w != 1 {
		goto b
	}
	x = 0
	base.AtomicStore32_8(m, c, i(28), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = B + 1
b:
	m.G0 = b + 48
	return
a:
	return
d:
	e = Fn9055(m, 56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, e, i(0), i(56))
	*I(p.Add(a, v(u(l0))+400)) = e
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = f
	n = 0
	*J(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = f
	*J(p.Add(a, v(u(b))+8)) = n
	Fn54231(m, l0, b+24, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = i(*S(p.Add(a, v(u(b))+19)))
	F = *I(p.Add(a, v(u(b))+8))
	G = i(*S(p.Add(a, v(u(b))+35)))
	H = *I(p.Add(a, v(u(b))+24))
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	if G < 0 {
		goto f
	}
	g = b + 24
g:
	if E < 0 {
		goto h
	}
	h = b + 8
i:
	N = Fn14824(m, L, g, h, 22833, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = 0
	d = *I(p.Add(a, k[28]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, d, i(28))
	if Q != 1 {
		goto j
	}
	R = 0
	base.AtomicStore32_8(m, d, i(28), R)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = ag + 1
j:
	ah = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < ah {
		goto k
	}
	ai = *I(p.Add(a, v(u(b))+8))
	aj = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
k:
	ak = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < ak {
		goto b
	}
	al = *I(p.Add(a, v(u(b))+24))
	am = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, al, am&2147483647)
	a = m.M
	goto b
e:
	l = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706628
	Fn9040(m, l, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < X {
		goto l
	}
	Y = *I(p.Add(a, v(u(b))+8))
	Z = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
l:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aa {
		goto m
	}
	ab = *I(p.Add(a, v(u(b))+24))
	ac = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
f:
	g = H
	goto g
h:
	h = F
	goto i
}
func Fn54186(m *base.Module, l0 int32) {
	a := m.M
	var F, b, r, s, G, H, g, t, K, w, h, x, y, L, N, O i
	var z, k, l, P, d, A, Q, R, S, c, B, n, T, e, C, U i
	var o, V, W, X, f, q, Y, D, Z, aa, ab, E, ac, ad i
	var ae, af, ag, ah j
	F = m.G0
	b = F - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(r) < 1024 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = r + -1024
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = G
	Fn54242(m, l0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	g = l0 + 24
	t = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+4))
	w = t - K
	h = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, u(l0)))
	y = h - x
	if u(y) <= u(w) {
		goto f
	}
	if h == t {
		goto g
	}
	L = Fn54243(m, g, 1024, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = L
	Fn54244(m, l0, b+12)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
g:
	Z = Fn54243(m, g, 1024, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Z
	Fn54248(m, l0, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = E + 4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = ac
	Fn54242(m, l0, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	z = 1
	if h == x {
		goto h
	}
	k = y >> (uint(z) % 32)
i:
	l = Fn54245(m, l0, k, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l
	d = l + w
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+24)) = l + k<<2
	*I(p.Add(a, v(u(b))+16)) = d
	A = Fn54243(m, g, 1024, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		f = d
		q = d
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = A
	Fn54246(m, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		o = A
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	c = S
j:
	B = *I(p.Add(a, v(u(l0))+4))
	if c != B {
		goto k
	}
	n = *I(p.Add(a, u(l0)))
	ae = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l0))) = ae
	T = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+8))
	af = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(l0))+8)) = af
	*I(p.Add(a, v(u(b))+16)) = B
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+24)) = T
	if c == e {
		goto l
	}
	*I(p.Add(a, v(u(b))+20)) = e + (c-e+3)&-4
l:
	if n == 0 {
		goto b
	}
	Fn9058(m, n)
	a = m.M
	goto b
h:
	k = z
	goto i
c:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if q == f {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f + (q-f+3)&-4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D == 0 {
		goto n
	}
	Fn9058(m, D)
	a = m.M
n:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
d:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if o == 0 {
		goto o
	}
	Fn9058(m, o)
	a = m.M
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	X = *I(p.Add(a, v(u(b))+16))
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	f = W
	q = X
	goto c
k:
	C = c + -4
	Fn54247(m, b+12, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		o = 0
		goto d
	}
	c = C
	goto j
}
func Fn54671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, s, b, t, w, j, k, N, O, P, Q, R, S, l, T i
	var f, U, V, g, W, X, x, Y, c, n, y, Z, z, aa, A, B i
	var ab, C, ac, ad, D, E, o, q, ae, af, F, G, ag, e, ah, r i
	var ai, aj, J, ak, K, al, am, an, ao, ap i
	L = m.G0
	d = L - 16
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(w)
	j = *I(p.Add(a, v(u(t))+12))
	k = w & 65535
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i, i, i) i)(m, s, j, k, N, O, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	K = 1
d:
	m.G0 = d + 16
	return K
e:
	Fn58989(m, 0, 504776, 749)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 861820, 504776, 740)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 204270, 504776, 714)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1085480, 504776, 713)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 861820, 504776, 708)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if 337 <= u(k) {
		goto i
	}
	l = k & 511
	if l == 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(b))+32))
	base.MemoryCopy(m, T, j, l)
j:
	*I(p.Add(a, v(u(b))+36)) = l
	f = *I(p.Add(a, v(u(b))+28))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if U != 0 {
		goto h
	}
	V = *I(p.Add(a, u(f)))
	if V != 0 {
		goto g
	}
	*I(p.Add(a, v(u(f))+4)) = 2
	*I(p.Add(a, u(f))) = d + 14
	g = f
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if W != 0 {
		F = g
		goto k
	}
	X = *I(p.Add(a, v(u(b))+8))
	x = Fn9055(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = x
	c = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(y) <= u(n) {
		goto l
	}
	Z = *I(p.Add(a, v(u(c))+4))
	D = n
	E = Z
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if o == 0 {
		goto n
	}
	base.MemoryCopy(m, E+o*D, d+8, o)
n:
	q = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = x
	ae = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = ae
	af = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = af + 1
	F = q
k:
	G = Fn66518(m, F, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = G
	if G != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(b))+28))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ah != 0 {
		g = e
		goto b
	}
	*I(p.Add(a, u(e))) = j
	r = i(*H(p.Add(a, v(u(d))+14)))
	*I(p.Add(a, v(u(e))+4)) = r
	if 337 <= u(r) {
		goto f
	}
	ai = 0
	*H(p.Add(a, v(u(d))+14)) = h(ai)
	if r != 0 {
		g = e
		goto b
	}
	*I(p.Add(a, u(e))) = 0
	aj = *I(p.Add(a, v(u(b))+4))
	J = aj + 1
	*I(p.Add(a, v(u(b))+4)) = J
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	K = base.B2i32(u(J) < u(ak))
	goto d
a:
	return 0
l:
	z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	B = y << 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, z, aa, A*n, A*B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = B
	*I(p.Add(a, v(u(c))+4)) = C
	ad = *I(p.Add(a, v(u(c))+8))
	D = ad
	E = C
	goto m
}
func Fn54735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, K, c, L, N, O, P, w, l, s, Q, R, n, x, S, y i
	var f, g, T, V, W, X, z, A, Y, o, d, e, Z, B, t, C i
	var D, h, q, E, aa, F, ab, ac, ad, G, b, ae, af, ag, ah, H i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av j
	_, _, _, _ = ak, an, ar, as
	r = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 910
	*I(p.Add(a, v(u(c))+8)) = 505868
	av = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = av
	Fn58611(m, N+72, r, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+320))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 244, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if s == 0 {
		f = r
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	R = *I(p.Add(a, v(u(l))+4))
	n = R
	x = s
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if S == l1 {
		goto f
	}
	y = x + -1
	if y == 0 {
		f = r
		goto b
	}
	n = n + Q
	x = y
	goto e
a:
	return
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		o = w
		d = l
		e = s
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	V = *I(p.Add(a, u(g)))
	Fn58995(m, T, V)
	a = m.M
	W = *I(p.Add(a, u(g)))
	Fn9058(m, W)
	a = m.M
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(f))+4)) = 0
	X = *I(p.Add(a, v(u(l0))+320))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 244, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	o = z
	d = A
	e = Y
g:
	if e == 0 {
		b = o
		goto c
	}
	Z = *I(p.Add(a, u(f)))
	B = e + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	C = *I(p.Add(a, v(u(d))+4))
	D = 0
	h = D
	q = D
h:
	E = C + h
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aa != Z {
		goto i
	}
	if e+-1 != q {
		goto j
	}
	*I(p.Add(a, v(u(d))+8)) = B
	b = o
c:
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	if ae != 0 {
		goto k
	}
	af = 0
	base.AtomicStore32_8(m, b, i(77), af)
k:
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	if ag == 0 {
		goto l
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	if ah != -268435456 {
		goto m
	}
l:
	H = 536870912
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4))), base.Ui32(H)))
	if ai+H <= 0 {
		goto n
	}
	aj = base.AtomicLoad32_8u(m, b, i(76))
	if aj != 1 {
		goto d
	}
	ak = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(76), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn57688(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = ao + 1
d:
	m.G0 = c + 16
	return
f:
	f = n
	goto b
n:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b = o
	goto c
i:
	G = q + 1
	if e != G {
		h = h + t
		q = G
		goto h
	}
	goto p
j:
	if u(e) <= u(q+1) {
		goto o
	}
	F = t*B - h
	if F == 0 {
		goto q
	}
	base.MemoryCopy(m, E, C+t+h, F)
q:
	ab = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = ab + -1
	ac = *I(p.Add(a, v(u(l0))+320))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 44, 4)))
	b = ad
	goto c
m:
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	if ap == -536870912 {
		goto r
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	if aq != -805306368 {
		goto s
	}
r:
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4))), base.Ui32(i(536870912))))
	goto d
s:
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4))), base.Ui32(i(1))))
	goto d
}
func Fn54817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, c, n, S, T, V, e, W, X, x, y, z, Y, A, o, C i
	var q, Z, aa, r, s, f, D, E, ab, ac, ad, ae, af, l, F, ag i
	var ah, ai, aj, ak, al, am, g, an, h, ao, ap, aq, ar, as, at, au i
	var G, d, t, H, av, K, aw, L, N, ax, O, ay, az, P, Q, w i
	var aA i
	var aB j
	R = m.G0
	c = R - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if S != 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18408204, 4)))
	if u(n) < u(T) {
		goto b
	}
	V = *I(p.Add(a, k[30]))
	if u(V) < u(n) {
		goto b
	}
d:
	*I(p.Add(a, v(u(c))+40)) = n
	e = *I(p.Add(a, v(u(l1))+4))
	W = *I(p.Add(a, v(u(l0))+24))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 81, 1))))
	x = e * X
	y = x + 1
	z = x&-8 + 8
	Y = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	aB = j(*U(p.Add(a, v(u(o))+28)))
	if v(base.I64_extend_i32_u(z)+base.I64_extend_i32_u(C)) <= v(aB) {
		r = o
		s = C
		goto c
	}
	q = Fn59052(m, A, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	f = 0
f:
	*I(p.Add(a, v(u(c))+32)) = f
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, v(u(l0))+24))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))))
	if ab&16 == 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, f, D, e)
h:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 1))) = b(ac)
	ad = *I(p.Add(a, v(u(c))+32))
	l = e
	F = ad
i:
	*I(p.Add(a, v(u(c))+36)) = l
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+l)), 0, 1))) = b(ag)
	ah = *I(p.Add(a, v(u(l0))+16))
	ai = Fn59005(m, ah, c+24, c+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto j
	}
	ak = *I(p.Add(a, v(u(c))+24))
	G = ak
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(H) <= u(t) {
		goto l
	}
	av = *I(p.Add(a, v(u(d))+4))
	P = t
	Q = av
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if w == 0 {
		goto n
	}
	base.MemoryCopy(m, Q+w*P, c+44, w)
n:
	aA = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = aA + 1
b:
	m.G0 = c + 48
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = s + z
	f = r + s
	goto f
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = q
	s = aa
	goto c
a:
	return
g:
	ae = Fn52888(m, E, D, e, f, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = ae
	F = f
	goto i
j:
	*I(p.Add(a, v(u(c))+12)) = l
	al = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+8)) = al
	am = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+16)) = am
	g = *I(p.Add(a, v(u(l0))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = m.T0[an].(func(*base.Module, i, i) i)(m, g, 20)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 4
	*I(p.Add(a, u(h))) = g
	*J(p.Add(a, v(u(h))+8)) = 137438953472
	ap = *I(p.Add(a, u(g)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, g, 128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+4)) = aq
	*I(p.Add(a, v(u(c))+20)) = h
	as = *I(p.Add(a, v(u(l0))+16))
	at = Fn59001(m, as, c+24, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = at
	goto k
l:
	K = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, v(u(d))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	N = H << 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	O = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, K, aw, L*t, L*N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = N
	*I(p.Add(a, v(u(d))+4)) = O
	az = *I(p.Add(a, v(u(d))+8))
	P = az
	Q = O
	goto m
}
func Fn55200(m *base.Module, l0 int32) {
	a := m.M
	var F, b, r, s, G, H, g, t, K, w, h, x, y, L, N, O i
	var z, k, l, P, d, A, Q, R, S, c, B, n, T, e, C, U i
	var o, V, W, X, f, q, Y, D, Z, aa, ab, E, ac, ad i
	var ae, af, ag, ah j
	F = m.G0
	b = F - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(r) < 512 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = r + -512
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = G
	Fn55239(m, l0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	g = l0 + 24
	t = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+4))
	w = t - K
	h = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, u(l0)))
	y = h - x
	if u(y) <= u(w) {
		goto f
	}
	if h == t {
		goto g
	}
	L = Fn55240(m, g, 512, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = L
	Fn55241(m, l0, b+12)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
g:
	Z = Fn55240(m, g, 512, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Z
	Fn55245(m, l0, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = E + 4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = ac
	Fn55239(m, l0, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	z = 1
	if h == x {
		goto h
	}
	k = y >> (uint(z) % 32)
i:
	l = Fn55242(m, l0, k, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l
	d = l + w
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+24)) = l + k<<2
	*I(p.Add(a, v(u(b))+16)) = d
	A = Fn55240(m, g, 512, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		f = d
		q = d
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = A
	Fn55243(m, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		o = A
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	c = S
j:
	B = *I(p.Add(a, v(u(l0))+4))
	if c != B {
		goto k
	}
	n = *I(p.Add(a, u(l0)))
	ae = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l0))) = ae
	T = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+8))
	af = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(l0))+8)) = af
	*I(p.Add(a, v(u(b))+16)) = B
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+24)) = T
	if c == e {
		goto l
	}
	*I(p.Add(a, v(u(b))+20)) = e + (c-e+3)&-4
l:
	if n == 0 {
		goto b
	}
	Fn9058(m, n)
	a = m.M
	goto b
h:
	k = z
	goto i
c:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if q == f {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f + (q-f+3)&-4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D == 0 {
		goto n
	}
	Fn9058(m, D)
	a = m.M
n:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
d:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if o == 0 {
		goto o
	}
	Fn9058(m, o)
	a = m.M
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	X = *I(p.Add(a, v(u(b))+16))
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	f = W
	q = X
	goto c
k:
	C = c + -4
	Fn55244(m, b+12, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		o = 0
		goto d
	}
	c = C
	goto j
}
func Fn55588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, c, K, L, N, r, O, P, s, Q, t, R, T, w, x, y i
	var f, U, z, V, W, X, Y, Z, aa, ab, l, ac, ad, ae, n, d i
	var af, A, ag, g, o, q, C, D, ah, ai, aj, ak, e, E, al, F i
	var am, G, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, h, az i
	var aA, aB i
	var aC j
	_, _, _, _ = aa, ai, ao, aq
	H = m.G0
	c = H - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = 0
	Fn55634(m, l2, c+152)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+152))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if N < 0 {
		goto h
	}
	r = c + 152
i:
	O = Fn57587(m, r, c+171, c+172)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	if O == s {
		h = s
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	t = 0
	*B(p.Add(a, v(u(c))+151)) = b(t)
	R = *I(p.Add(a, v(u(c))+152))
	T = i(*S(p.Add(a, v(u(c))+163)))
	if T < t {
		goto j
	}
	w = c + 152
k:
	if Q != 0 {
		goto l
	}
	x = 182
m:
	if l4 != 0 {
		goto n
	}
	y = 179
o:
	f = Fn57598(m, w, y, l3, l4^1, c+151)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(c))+151)))
	if l4 == 0 {
		goto d
	}
	if z&1 == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 1))))
	if W != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = f
	X = *I(p.Add(a, v(u(l5))+8))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, l5, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 10 {
		goto c
	}
	aa = Fn57604(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 1026
p:
	ac = i(*S(p.Add(a, v(u(c))+163)))
	ad = *I(p.Add(a, v(u(c))+152))
	ae = m.G4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	d = c + 16
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(af)
	A = n + -120
	if 89 < u(A) {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A<<2)), 11141184, 4)))
	g = d
	o = ag
	q = 127
r:
	if q == 0 {
		goto s
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(C)
	D = 1
	if C != 0 {
		g = g + D
		o = o + D
		q = q + -1
		goto r
	}
e:
	aj = i(*B(p.Add(a, u(d))))
	if aj == 0 {
		goto t
	}
	ak = Fn9471(m, d, 276951)
	a = m.M
	if ak != 0 {
		goto f
	}
t:
	e = 0
u:
	E = d + e
	if 127 == e {
		goto v
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(al)
	F = e + 1
	if F != 14 {
		e = F
		goto u
	}
f:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = n
	if ac < 0 {
		goto w
	}
	G = c + 152
x:
	*I(p.Add(a, u(c))) = G
	Fn52178(m, l, 0, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = l
b:
	az = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < az {
		goto y
	}
	aA = *I(p.Add(a, v(u(c))+152))
	aB = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
y:
	m.G0 = c + 176
	return h
g:
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))) = b(aw)
	*I(p.Add(a, v(u(l1))+28)) = f
	if l3 != 104 {
		goto z
	}
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	*B(p.Add(a, v(u(l1))+36)) = b(base.B2i32(ax&-2 != 4))
z:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	*I(p.Add(a, v(u(l1))+32)) = ay
	h = 0
	goto b
a:
	as = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < at {
		goto A
	}
	au = *I(p.Add(a, v(u(c))+152))
	av = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, au, av&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	return 0
h:
	r = L
	goto i
j:
	w = R
	goto k
l:
	x = 179
	goto m
n:
	y = x
	goto o
c:
	if l1 != 0 {
		goto B
	}
	ao = Fn57604(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = 0
	goto b
d:
	if z&1 != 0 {
		goto c
	}
	l = 1004
	goto p
q:
	ai = Fn9475(m, n, d, 128)
	a = m.M
	goto e
s:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(ah)
	goto e
v:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(am)
	goto f
w:
	G = ad
	goto x
B:
	aq = Fn55584(m, c, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn55687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, l, D, r, c, E, n, f, s, F, t, G, H, w, K i
	var L, o, N, x, O, P, Q, R, S, y, T, U, V, W, z, X i
	var Y, Z, g, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, q, h, e i
	var az, aA i
	var aB, A, aC, aD, k, aE, aF, aG, aH, B, aI, aJ j
	_, _, _, _, _, _, _, _, _, _ = ab, ae, ag, ai, am, ao, ar, au, aw, az
	C = m.G0
	b = C - 160
	m.G0 = b
	l = Fn55616(m, b+152, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if r != 0 {
		e = r
		goto c
	}
	c = l0 + 376
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	switch E + -1 {
	case 0:
		f = 2
		goto e
	case 1:
		goto i
	default:
	}
j:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = s
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = s
	F = *I(p.Add(a, v(u(l0))+4))
	switch F {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 3:
		goto m
	default:
		e = 1815
	}
c:
	az = Fn55619(m, l)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		m.G0 = b + 160
		return e
	}
d:
	return 0
e:
	*I(p.Add(a, v(u(c))+40)) = f
	goto j
i:
	n = 0
	aB = *J(p.Add(a, v(u(c))+32))
	if aB == 0 {
		f = n
		goto e
	}
	A = *J(p.Add(a, v(u(c))+8))
	aC = *J(p.Add(a, u(c)))
	aD = *J(p.Add(a, v(u(c))+24))
	if v(aC+base.I64_extend_i32_u(base.B2i32(aD != 0))) <= v(A) {
		f = n
		goto e
	}
	*J(p.Add(a, v(u(c))+8)) = A + 1
	f = n
	goto e
n:
	aw = Fn59015(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	ay = *I(p.Add(a, v(u(c))+40))
	switch ay + -1 {
	case 0:
		h = 2
		goto f
	case 1:
		goto o
	default:
	}
p:
	e = 0
	goto c
a:
	at = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn55619(m, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto d
g:
	Fn55688(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = Fn55682(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11164748
	*I(p.Add(a, v(u(b))+8)) = 23480
	*I(p.Add(a, u(b))) = l0
	P = Fn53423(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto q
	}
	W = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if z == 0 {
		goto r
	}
	X = *I(p.Add(a, u(b)))
	m.T0[z].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto s
	}
r:
	if P != 10 {
		e = 1815
		goto c
	}
	g = Fn52838(m, b, 3, 13458)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	d = g + 4
	ab = Fn9639(m, d, 1549584, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+88))
	ae = Fn8119(m, d, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn9639(m, d, 1553712, 9)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn9639(m, d, 1549267, 14)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	al = *I(p.Add(a, v(u(l0))+80))
	am = Fn8123(m, d, i(u(ak<<(uint(al)%32))>>20))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = Fn9639(m, d, 867393, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto n
h:
	if o != 0 {
		e = o
		goto c
	}
	goto g
m:
	w = 0
	K = Fn55000(m, l0+152, w, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = K
	goto h
l:
	G = Fn55686(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
	goto h
k:
	*J(p.Add(a, v(u(l0))+360)) = 0
	t = 0
	*I(p.Add(a, v(u(l0))+340)) = t
	*I(p.Add(a, v(u(l0))+348)) = t
	goto g
q:
	R = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if y == 0 {
		goto t
	}
	T = *I(p.Add(a, u(b)))
	m.T0[y].(func(*base.Module, i))(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto u
	}
t:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
u:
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
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn59015(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
f:
	*I(p.Add(a, v(u(c))+40)) = h
	goto p
o:
	q = 0
	aH = *J(p.Add(a, v(u(c))+32))
	if aH == 0 {
		h = q
		goto f
	}
	B = *J(p.Add(a, v(u(c))+8))
	aI = *J(p.Add(a, u(c)))
	aJ = *J(p.Add(a, v(u(c))+24))
	if v(aI+base.I64_extend_i32_u(base.B2i32(aJ != 0))) <= v(B) {
		h = q
		goto f
	}
	*J(p.Add(a, v(u(c))+8)) = B + 1
	h = q
	goto f
}
func Fn56211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, aE, aF, aG, aH, F, h, q, G, aI, e, aJ, J, r, K i
	var aK, g, L, N, s, aL, aM, t, w, k, O, P, x, l, d, y i
	var z, Q, aN, R, T, V, A, W, X, Y, Z, aa, ab, ac, aO, ad i
	var ae, aP, af, ag, ah, C, ai, aj, ak, al, am, an, aQ, aR, aS, aT i
	var n, f, aU, aV, D, o, aW, ao, ap, aX, aq, ar, as, aY, at, au i
	var aZ, a0, a1, a2, a3, a4, a5, av, aw, a6, ax, a7, a8, ay, a9, ba i
	var bb, bc, az, bd, aA, aB, be, bf, bg, aC, bh, bi, bj, E i
	var bk j
	_, _, _, _, _ = aU, aW, a0, a3, a4
	aD = m.G0
	c = aD - 416
	m.G0 = c
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	aF = Fn53957(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+52))
	if aH == 0 {
		goto d
	}
	F = 0
	h = aF + 1
	q = F
	G = F
h:
	aI = *I(p.Add(a, v(u(l0))+48))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aI+q)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aJ != 0 {
		ay = h
		goto i
	}
	J = *I(p.Add(a, u(e)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	aK = *I(p.Add(a, v(u(l0))+68))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	L = Fn9478(m, g)
	a = m.M
	N = (L + 27) & -8
	bk = j(*U(p.Add(a, v(u(r))+28)))
	if v(base.I64_extend_i32_u(K)+base.I64_extend_i32_u(N)) <= v(bk) {
		t = r
		w = K
		goto e
	}
	s = Fn59052(m, J, L+20)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if s != 0 {
		goto j
	}
	k = 0
k:
	O = 305588
	P = i(*S(p.Add(a, base.MemoryEA(m, 305588, 0, 1))))
	x = P & 255
	if x != 0 {
		goto l
	}
	f = g
b:
	if f == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = h
	*I(p.Add(a, v(u(c))+48)) = g
	aU = Fn9424(m, k, 47709, c+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
n:
	*I(p.Add(a, v(u(e))+4)) = k
	ay = h + 1
i:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if a9 != 0 {
		goto f
	}
	ba = *I(p.Add(a, v(u(l0))+72))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	bc = *I(p.Add(a, v(u(e))+24))
	az = i(*H(p.Add(a, v(u(e))+8)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	aA = 10
	aB = Fn53950(m, ba, bb, bc, az&1023, bd, 1, i(u(az)>>(uint(aA)%32))&aA)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+44)) = aB
	if aB != 0 {
		goto f
	}
	bf = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = bf
	*I(p.Add(a, v(u(c))+16)) = l1
	Fn52178(m, 1825, 0, c+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = 1
g:
	m.G0 = c + 416
	return E
a:
	return 0
o:
	bi = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, u(c))) = bi
	Fn52178(m, 1059, 0, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = 1
	goto g
d:
	E = 0
	goto g
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = w + N
	k = t + w
	goto k
j:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = s
	w = aM
	goto e
m:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+400)), 0, 4))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(c+404)), 0, 1))) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = D
	o = c + 64
	aW = Fn9466(m, o, g, 340)
	a = m.M
	ao = 47
	ap = Fn9470(m, o, ao)
	a = m.M
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if aX == ao {
		goto p
	}
	aq = 0
q:
	ar = 47
	as = Fn9470(m, g, ar)
	a = m.M
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if aY == ar {
		goto r
	}
	at = 0
s:
	au = 1
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a0 = Fn27606(m, 16043552, at+au, aZ, aq+au, 320, c+60)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+60))
	if a2 != 0 {
		a3 = Fn9466(m, o, g, 340)
		a = m.M
	}
	*I(p.Add(a, v(u(c))+36)) = h
	*I(p.Add(a, v(u(c))+32)) = o
	a4 = Fn9424(m, k, 47709, c+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	av = 47
	aw = Fn9470(m, k, av)
	a = m.M
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if a6 == av {
		goto t
	}
	ax = 0
u:
	a7 = Fn52804(m, ax+1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto o
	}
	goto n
l:
	l = 0
	d = Fn9469(m, g, P)
	a = m.M
	if d == l {
		n = l
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, 305588, 1, 1))))
	if y != 0 {
		goto v
	}
	f = d
	goto b
c:
	f = n
	goto b
v:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if z == 0 {
		n = l
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, 305588, 2, 1))))
	if Q != 0 {
		goto w
	}
	aN = i(*B(p.Add(a, u(d))))
	R = 8
	T = aN<<(uint(R)%32) | z
	V = x<<(uint(R)%32) | y
	if T != V {
		goto x
	}
	f = d
	goto b
w:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if ac == 0 {
		n = l
		goto c
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, 305588, 3, 1))))
	if aO != 0 {
		goto y
	}
	ad = 8
	ae = 16
	aP = i(*B(p.Add(a, u(d))))
	af = 24
	ag = ac<<(uint(ad)%32) | z<<(uint(ae)%32) | aP<<(uint(af)%32)
	ah = y<<(uint(ae)%32) | x<<(uint(af)%32) | Q<<(uint(ad)%32)
	if ag != ah {
		goto z
	}
	f = d
	goto b
x:
	A = d
	W = T
A:
	X = A + 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+2)), 0, 1))))
	Z = Y & 255
	if Z == 0 {
		goto B
	}
	aa = W<<8&65280 | Z
	if aa != V {
		A = X
		W = aa
		goto A
	}
B:
	if Y&255 != 0 {
		goto C
	}
	ab = 0
D:
	f = ab
	goto b
C:
	ab = X
	goto D
y:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if aQ == 0 {
		n = l
		goto c
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, 305588, 4, 1))))
	if aR != 0 {
		goto E
	}
	aS = Fn9490(m, d, O)
	a = m.M
	f = aS
	goto b
z:
	C = d
	ai = ag
F:
	aj = C + 1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+3)), 0, 1))))
	al = ak & 255
	if al == 0 {
		goto G
	}
	am = (ai | al) << 8
	if am != ah {
		C = aj
		ai = am
		goto F
	}
G:
	if ak&255 != 0 {
		goto H
	}
	an = 0
I:
	f = an
	goto b
H:
	an = aj
	goto I
E:
	aT = Fn9491(m, d, O)
	a = m.M
	n = aT
	goto c
p:
	aq = ap
	goto q
r:
	at = as
	goto s
t:
	ax = aw
	goto u
f:
	aC = G + 1
	bh = *I(p.Add(a, v(u(l0))+52))
	if u(aC) < u(bh) {
		h = ay
		q = q + 4
		G = aC
		goto h
	}
	goto d
	goto d
}
func Fn56543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, c, aa, ab, l, ac, ad, s, d, t, f, w, ae, af, ag, ah i
	var x, y, ai, aj, ak, al, am, z, an, e, ao, n, A, g, C, ap i
	var aq, D, ar, as, E, F, at, G, au, av, o, aw, k, K, ax, L i
	var N, O, P, ay, Q, q, R, az, aA, aB, T, aC, aD, aE, aF, aG i
	var U, aH, aI, V, W, r, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, X i
	var Y, aV, aW j
	_, _ = ao, aM
	Z = m.G0
	c = Z - 32
	m.G0 = c
	if l1 == l2 {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ab = *I(p.Add(a, u(l3)))
	l = l1
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, t, base.I64_extend_i32_u(w), 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	y = *I(p.Add(a, u(f)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, x, base.I64_extend_i32_u(y), 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto d
	}
	Fn58574(m, c+20, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	ao = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	n = e
i:
	if n == 0 {
		E = e
		F = z
		goto j
	}
	if e < 0 {
		goto k
	}
	A = c + 20
l:
	g = A
	C = n
m:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ap != 92 {
		goto n
	}
	aq = 47
	*B(p.Add(a, u(g))) = b(aq)
n:
	D = C + -1
	if D != 0 {
		g = g + 1
		C = D
		goto m
	}
	ar = *I(p.Add(a, v(u(c))+20))
	as = i(*B(p.Add(a, v(u(c))+31)))
	E = as
	F = ar
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if base.I32_extend8_s(E) < 0 {
		goto o
	}
	G = c + 20
p:
	au = Fn56519(m, at, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto c
	}
	o = Fn53374(m, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
	Y = 0
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, j, i) i)(m, T, Y, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if w != 0 {
		goto s
	}
	U = 911526
t:
	aH = Fn56519(m, aG, U)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	switch V {
	case 0:
		r = 925420
		goto e
	case 1:
		goto u
	default:
	}
	if V == 2 {
		goto v
	}
	W = 911963
w:
	r = W
e:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aK = Fn56519(m, aJ, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
	aM = Fn26892(m, ac, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	aS = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aS {
		goto d
	}
	aT = *I(p.Add(a, v(u(c))+20))
	aU = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
d:
	X = *I(p.Add(a, v(u(l))+4))
	if X != l2 {
		l = X
		goto g
	}
f:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aW
	m.G0 = c + 32
	return
b:
	return
h:
	n = an
	goto i
k:
	A = z
	goto l
a:
	aO = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aP {
		goto x
	}
	aQ = *I(p.Add(a, v(u(c))+20))
	aR = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto b
o:
	G = F
	goto p
q:
	k = c + 12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))))
	L = i(u(K)>>6) & 15
	if L != 0 {
		goto y
	}
	N = 16384
z:
	O = N & 130560
	P = ax<<16&-131072 | O
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = i(u(K)>>1) & 15
	if Q != 0 {
		goto A
	}
	q = P & 16645632
	R = O
B:
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 2))) = h(q)
	az = i(u(q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))) = b(az)
	*I(p.Add(a, u(k))) = R | ay&-131072
	aA = *I(p.Add(a, u(k)))
	aB = *I(p.Add(a, v(u(o))+88))
	Y = base.I64_extend_i32_u(aA & 131071 * aB)
	goto r
y:
	N = i(512) << (uint(L) % 32)
	goto z
A:
	q = P | 131072
	R = i(512) << (uint(Q) % 32) & 130048
	goto B
s:
	U = 911528
	goto t
u:
	r = 827964
	goto e
v:
	W = 1003789
	goto w
}
func Fn56668(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, aa, d, ab, ac, c, ad, e, f, y, F, z, ae, af, ag, ah i
	var G, ai, n, o, aj, ak, K, al, L, am, N, q, O, an, ao, P i
	var ap, aq, ar, as, Q, at, R, au, av, S, T, g, r, h, k, l i
	var s, t, w, aw, ax, ay, az, U, aA, aB, aC, aD, V, aE, aF, A i
	var C, aG, D, W, aH, x, aI, X, Y, Z i
	var aJ, aK j
	E = 0
	aa = m.G0
	d = aa - 112
	m.G0 = d
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	c = Fn56665(m, d+12, l0, E, E, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	e = c + 56
	f = 0
e:
	if u(f) < u(ac) {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if y == F {
		n = y
		goto g
	}
	z = y
h:
	ae = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ag = *I(p.Add(a, u(c)))
	Fn54452(m, ae, af, -1, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = z + 4
	if G != F {
		z = G
		goto h
	}
	ai = *I(p.Add(a, v(u(c))+80))
	n = ai
g:
	if n == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+84)) = n
	Fn9058(m, n)
	a = m.M
i:
	m.G0 = d + 112
	return
c:
	return
b:
	f = f + 1
	goto e
j:
	C = *I(p.Add(a, v(u(l0))+4))
	if C == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if aG == D {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = D
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = W
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 184, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = (aI + -1) & D
	X = 24
	Y = 65280
	Z = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = x<<(uint(X)%32) | x&Y<<(uint(Z)%32) | (i(u(x)>>(uint(Z)%32))&Y | i(u(x)>>(uint(X)%32)))
	goto b
a:
	aF = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if A == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = A
	Fn9058(m, A)
	a = m.M
k:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto c
f:
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		q = f
		goto d
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 47, 1))))
	if aj&4 == 0 {
		q = f
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 60, 4)))
	K = ak + f*12
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 2))))
	if am&4095 != 0 {
		goto l
	}
	N = L & 32767
m:
	q = N
d:
	O = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = 156
	*I(p.Add(a, v(u(d))+104)) = 340804
	aJ = *J(p.Add(a, v(u(d))+104))
	*J(p.Add(a, u(d))) = aJ
	Fn57954(m, o, O, q, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(O+q<<2+12)), 0, 4)))
	if ao&1073741824 == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, v(u(l0))+16))
	ar = Fn56642(m, ap, aq, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 60, 4)))
	R = at + f*12
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = P + ar
	av = *I(p.Add(a, u(R)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	if au&4095 != 0 {
		goto n
	}
	T = S & 32767
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = T
	if P == 0 {
		V = Q
		goto p
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = 24
	k = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = r<<(uint(h)%32) | r&k<<(uint(l)%32) | (i(u(r)>>(uint(l)%32))&k | i(u(r)>>(uint(h)%32)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = s<<(uint(h)%32) | s&k<<(uint(l)%32) | (i(u(s)>>(uint(l)%32))&k | i(u(s)>>(uint(h)%32)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = t<<(uint(h)%32) | t&k<<(uint(l)%32) | (i(u(t)>>(uint(l)%32))&k | i(u(t)>>(uint(h)%32)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = w<<(uint(h)%32) | w&k<<(uint(l)%32) | (i(u(w)>>(uint(l)%32))&k | i(u(w)>>(uint(h)%32)))
	aw = Fn9463(m, 11179840, g, 20)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(base.B2i32(aw == 0))
	ax = i(*B(p.Add(a, v(u(g))+12)))
	ay = i(u((ax^-1)&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ay)
	az = i(*B(p.Add(a, v(u(g))+12)))
	U = 1
	aA = i(u(az)>>6) & U
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 1))) = b(aA)
	aB = i(*B(p.Add(a, v(u(g))+12)))
	aC = i(u(aB)>>5) & U
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))) = b(aC)
	aD = *I(p.Add(a, v(u(l0))+8))
	V = aD
p:
	Fn56788(m, c, V, l1, l2, l4, 0, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto j
l:
	N = i(u(L) >> 16)
	goto m
n:
	T = i(u(S) >> 16)
	goto o
}
func Fn56850(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, S, c, w, x, T, W, y, X, z, A, Y, Z, aa, d, q i
	var g, C, D, ab, ac, ad, E, F, ae, af, ag, G, ah, r, ai, aj i
	var ak, l, al, K, am, s, an, ao, n, L, N, O, P, ap, aq, ar i
	var as, at, t, au, av, o, Q, R, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH i
	var k, e, aI, aJ, aK, aL, aM, aN j
	_, _, _, _, _, _, _, _, _, _, _, _ = T, Y, ab, ae, aq, aE, aG, aI, aJ, aK, aL, aM
	f = 0
	S = m.G0
	c = S - 1152
	m.G0 = c
	w = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	x = c + 36
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = x
	T = 28
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	y = 1
	X = W + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(X))
	z = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	A = c + 580
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = A
	Y = 572
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	aa = Z + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(aa))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	d = c + 16
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	C = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	D = c + 580
	*I(p.Add(a, v(u(d))+548)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(C))) = D
	ab = 556
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ad = ac + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ad))
	*J(p.Add(a, u(d))) = e
	E = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	F = c + 36
	*I(p.Add(a, v(u(d))+4)) = F
	*I(p.Add(a, u(E))) = F
	ae = 12
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ag = af + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ag))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	G = *I(p.Add(a, v(u(c))+1116))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 1100, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G<<2+r)), 14862256, 1))))
	if ai != 1 {
		goto f
	}
	*I(p.Add(a, v(u(c))+1116)) = r
f:
	if r != 2 {
		goto c
	}
	if G != 2 {
		goto c
	}
	aj = i(*B(p.Add(a, v(u(c))+1106)))
	if aj != 1 {
		goto g
	}
	ak = *I(p.Add(a, v(u(c))+1108))
	l = ak<<6&8128 + 18416584
	al = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch al + -1 {
	case 0, 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	aI = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	K = 0
	*I(p.Add(a, v(u(c))+1108)) = K
	*B(p.Add(a, v(u(c))+1106)) = b(K)
g:
	*I(p.Add(a, v(u(c))+1116)) = 2
c:
	Fn56841(m, l0, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = 0
l:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 184, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	L = 24
	N = 65280
	O = 8
	P = n<<(uint(L)%32) | n&N<<(uint(O)%32) | (i(u(n)>>(uint(O)%32))&N | i(u(n)>>(uint(L)%32)))
	if P == -1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+12)) = ap
	*I(p.Add(a, v(u(c))+8)) = c + 16
	aq = Fn56692(m, c+4, P)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 184, 4)))
	t = 8
	au = *I(p.Add(a, v(u(c))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 184, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	Q = 24
	R = 65280
	Fn57541(m, at+t, o<<(uint(Q)%32)|o&R<<(uint(t)%32)|(i(u(o)>>(uint(t)%32))&R|i(u(o)>>(uint(Q)%32))), 4, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(c))+12))
	ay = *I(p.Add(a, v(u(c))+4))
	az = *I(p.Add(a, v(u(c))+8))
	Fn54452(m, ax, ay, -1, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	Fn56842(m, l0, c+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = s + 1
	goto l
d:
	aG = Fn53157(m, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	m.G0 = c + 1152
	return s
a:
	aD = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn53157(m, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
e:
	return 0
k:
	aM = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	aL = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aK = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	aJ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
m:
	Fn57561(m, c+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn57062(m *base.Module) {
	a := m.M
	var L, c, y, N, O, P, Q, q, z, f, b, g, h, l, A, R i
	var r, d, B, C, D, s, E, n, o, e, S, T, U, V, F, W i
	var X, Y, G, Z, aa, t, w, x, H, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, K j
	_, _, _, _, _, _ = N, P, W, ab, ae, ag
	L = m.G0
	c = L - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11176236), i(96))
	y = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = y
	*I(p.Add(a, v(u(c))+104)) = c + y
	ai = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = ai
	N = Fn52780(m, 18411344, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9255(m, 23893, 0, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18411368, 8))) = 0
	z = 18411368
	*I(p.Add(a, k[32])) = z
	f = q
	b = q
	g = z
	h = q
g:
	if g == 18411368 {
		goto h
	}
	if b == 0 {
		goto c
	}
	l = b
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if A != 0 {
		l = A
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[33]))), 0, 4)))
	if u(R) < u(r) {
		s = l
		goto d
	}
	d = b
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(B) <= u(r) {
		goto j
	}
	C = *I(p.Add(a, u(d)))
	if C != 0 {
		d = C
		goto e
	}
	n = d
	o = d
b:
	e = Fn9012(m, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[33]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+8)) = n
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if F == 0 {
		goto l
	}
	*I(p.Add(a, k[32])) = F
l:
	W = 0
	X = *I(p.Add(a, k[34]))
	Fn13373(m, X, e)
	a = m.M
	Y = *I(p.Add(a, k[35]))
	G = Y + 1
	*I(p.Add(a, k[35])) = G
	Z = *I(p.Add(a, k[34]))
	aa = *I(p.Add(a, k[32]))
	t = G
	w = Z
	x = aa
f:
	H = h + 8
	if H != 40 {
		f = t
		b = w
		g = x
		h = H
		goto g
	}
	ab = Fn9255(m, 23894, 0, 1024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	K = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18411384, 8))) = K
	*J(p.Add(a, k[36])) = K
	*I(p.Add(a, base.MemoryEA(m, 0, 18411392, 4))) = 1065353216
	ae = Fn9255(m, 23895, ad, 1024)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9255(m, 23896, 0, 1024)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = c + 112
		return
	}
a:
	return
c:
	E = 18411368
	n = E
	o = E
	goto b
h:
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto m
	}
	t = f
	w = b
	x = 18411368
	goto f
d:
	n = s
	o = s + 4
	goto b
n:
	s = d
	goto d
j:
	if u(r) <= u(B) {
		t = f
		w = b
		x = g
		goto f
	}
	D = *I(p.Add(a, v(u(d))+4))
	if D != 0 {
		d = D
		goto e
	}
	goto n
m:
	n = 18411368
	o = 18411372
	goto b
k:
	T = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if b == 0 {
		goto o
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn56919(m, U)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn56919(m, V)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
o:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
}
func Fn57589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, c, o, w, E, F, G, h, H, q, K, L, N, O, P, Q i
	var R, S, T, V, l, W, d, X, Y, r, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, x, y, an, ao, ap, aq, ar, as i
	var at, z, au, av, f, aw, ax, ay, az, g, aA, aB, aC, aD, aE, n i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, e i
	var aP, aQ, s, A, aR, t, C, aS, aT j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, O, Q, T, X, aa, ac, af, ah, aj, al, an, aq, as, aD, aG
	_, _ = aJ, aL
	D = m.G0
	c = D - 160
	m.G0 = c
	o = 1
	w = Fn57611(m, 0, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch w + -72 {
	case 0:
		goto h
	case 1, 2, 9, 10:
		goto i
	case 3, 7, 8:
		e = o
		goto c
	case 4:
		goto j
	default:
	case 6:
		goto k
	}
	if l3 == 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
l:
	l = Fn52838(m, c+8, 1, 12646)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150416
	d = l + 4
	X = Fn9639(m, d, 1523098, 5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if l0 != 0 {
		goto n
	}
	r = 1426752
o:
	Z = Fn9478(m, r)
	a = m.M
	aa = Fn9639(m, d, r, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn9639(m, d, 1498845, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn9478(m, l1)
	a = m.M
	af = Fn9639(m, d, l1, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = Fn9639(m, d, 1514133, 20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn8123(m, d, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn9639(m, d, 1409169, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if l2 != 0 {
		goto p
	}
	x = 9359917
q:
	if l2 != 0 {
		goto r
	}
	y = 0
s:
	an = Fn9639(m, d, x, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	as = Fn59015(m, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	z = 0
	if l2 == z {
		e = z
		goto c
	}
	Fn58565(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 160
	return e
e:
	n = Fn52838(m, c+8, 1, 12645)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150416
	aG = Fn9639(m, n+4, 1304041, 50)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto t
	}
	aL = Fn59015(m, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = 1
	*B(p.Add(a, k[37])) = b(aO)
	e = aN
	goto c
u:
	aD = Fn59015(m, h)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 10000000000
	az = m.G0
	g = az - 16
	m.G0 = g
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if t < 1 {
		goto f
	}
	C = base.I64_div_u_s(t, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = C
	aS = C*3294967296 + t
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = u(aS)
	aA = m.G1
v:
	aB = Fn9094(m, g, g)
	a = m.M
	if aB != -1 {
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA+28)), 0, 4)))
	if aC == 27 {
		goto v
	}
f:
	m.G0 = g + 16
	e = o
	goto c
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 100000000
	av = m.G0
	f = av - 16
	m.G0 = f
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if s < 1 {
		goto g
	}
	A = base.I64_div_u_s(s, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = A
	aR = A*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(aR)
	aw = m.G1
w:
	ax = Fn9094(m, f, f)
	a = m.M
	if ax != -1 {
		goto g
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(aw+28)), 0, 4)))
	if ay == 27 {
		goto w
	}
g:
	m.G0 = f + 16
	e = o
	goto c
i:
	e = 0
	goto c
h:
	F = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424816, 1))))
	if G != 0 {
		e = F
		goto c
	}
	if l0 == 0 {
		goto e
	}
	h = Fn52838(m, c+8, 1, 12644)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	q = h + 4
	K = Fn9639(m, q, 1497400, 33)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = Fn9478(m, l0)
	a = m.M
	O = Fn9639(m, q, l0, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = Fn9639(m, q, 1498852, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto u
a:
	return 0
d:
	S = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn59015(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
b:
	ap = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = Fn59015(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
n:
	r = l0
	goto o
p:
	x = 275970
	goto q
r:
	y = 26
	goto s
t:
	aI = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59015(m, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
}
func Fn58268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, q, r, s, t, e, c, w, d, x, y, z i
	var A, B, C, f, D, E, g, F, G, H, h, J, K, L, N, O i
	var P, Q, R, S, T, U, V, j, W, X, Y, Z, aa i
	_, _ = F, T
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if l&130944 == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if n != o {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if q != r {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if s != t {
		goto e
	}
	e = 0
	c = 32
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = w + c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	Fn57073(m, l0+64, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(b))) = z
	Fn57073(m, l0+76, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	*I(p.Add(a, u(b))) = B
	Fn57073(m, l0+88, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = e + 1
	D = *I(p.Add(a, v(u(l1))+16))
	if u(f) < u(i(u(D)>>7)&1023) {
		e = f
		c = c + 72
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if E != 0 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+100)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11196320
	*I(p.Add(a, v(u(b))+8)) = 24137
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	F = Fn58270(m, l0+204, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if h == 0 {
		goto i
	}
	J = *I(p.Add(a, u(b)))
	m.T0[h].(func(*base.Module, i))(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
i:
	*I(p.Add(a, v(u(b))+12)) = 11196400
	*I(p.Add(a, v(u(b))+8)) = 24138
	*I(p.Add(a, u(b))) = l0
	T = Fn58270(m, l0+220, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(b))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if j == 0 {
		goto k
	}
	W = *I(p.Add(a, u(b)))
	m.T0[j].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto l
	}
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Z != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+104)) = l1
	m.G0 = b + 16
	return
b:
	Fn58989(m, 1083954, 507991, 56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1464379, 507991, 57)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1464867, 507991, 58)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1085599, 507991, 75)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1083435, 507991, 76)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1464340, 507991, 59)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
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
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 203352, 507991, 97)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58914(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var O, c, P, Q, s, f, t, R, S, w, T, x, y, W, X, Y i
	var n, d, q, g, z, A, Z, aa, ab, C, D, ac, ad, ae, E, af i
	var ag, ah, o, ai, F, aj, G, ak, al, r, am, an, K, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var l, e, aD, aE, aF, aG, aH, aI, aJ, aK, L, N j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, W, Z, ac, ak, ao, av, az, aB, aD, aE, aF, aG, aH
	O = m.G0
	c = O - 1152
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if Q != 0 {
		goto c
	}
	N = 0
f:
	m.G0 = c + 1152
	return N
c:
	s = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	t = c + 28
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = l
	*I(p.Add(a, v(u(c))+12)) = t
	R = 20
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	w = 1
	T = S + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(T))
	x = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	y = c + 572
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = l
	*I(p.Add(a, v(u(c))+556)) = y
	W = 564
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	Y = X + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(Y))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	n = *I(p.Add(a, u(l1)))
	d = c + 8
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	z = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	A = c + 572
	*I(p.Add(a, v(u(d))+548)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(z))) = A
	Z = 556
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ab = aa + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ab))
	*J(p.Add(a, u(d))) = e
	C = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	D = c + 28
	*I(p.Add(a, v(u(d))+4)) = D
	*I(p.Add(a, u(C))) = D
	ac = 12
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ae = ad + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ae))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	if l2 == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(c))+1108))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 14862258, 1))))
	if af != 1 {
		goto g
	}
	*I(p.Add(a, v(u(c))+1108)) = 2
g:
	if E != 2 {
		goto d
	}
	ag = i(*B(p.Add(a, v(u(c))+1098)))
	if ag != 1 {
		goto h
	}
	ah = *I(p.Add(a, v(u(c))+1100))
	o = ah<<6&8128 + 18416584
	ai = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ai + -1 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	}
	aD = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
b:
	F = 0
	*I(p.Add(a, v(u(c))+1100)) = F
	*B(p.Add(a, v(u(c))+1098)) = b(F)
h:
	*I(p.Add(a, v(u(c))+1108)) = 2
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = 224
	*I(p.Add(a, v(u(c))+1144)) = 338445
	aI = *J(p.Add(a, v(u(c))+1144))
	*J(p.Add(a, u(c))) = aI
	Fn52839(m, n+4, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+4))
	if G == 0 {
		goto m
	}
	ak = Fn58978(m, l0, G, 0, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r == 0 {
		goto n
	}
	if l2 != 0 {
		K = r
		goto o
	}
	Fn58963(m, l0, r, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l1))+8))
	K = an
o:
	ao = Fn58978(m, l0, K, 0, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), u(aq))
	ar = base.AtomicLoad32_8u(m, n, i(32))
	if ar != 1 {
		goto p
	}
	as = 0
	base.AtomicStore32_8(m, n, i(32), as)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn57688(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = aw + 1
p:
	Fn57561(m, c+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aK = *J(p.Add(a, v(u(c))+1128))
	if l2 != 0 {
		goto q
	}
	L = aK
r:
	aB = Fn53157(m, c+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	N = L
	goto f
a:
	ay = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn53157(m, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
e:
	return 0
l:
	aH = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	aG = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	aF = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aE = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
q:
	L = 0
	goto r
}
func Fn59000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, w, E, S, n, k, b, e, o, F, T, f, x, G, U, H i
	var y, J, K, V, h, g, L, N, z, q, W, X, c, A, Y, l i
	var Z, aa, O, d, P, j, B, r, ab, Q, s, C, R, ac, t i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if l1 == w {
		t = w
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if S != 0 {
		t = w
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	k = l1
	b = E
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if b != o {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if T != 0 {
		goto e
	}
	*I(p.Add(a, u(F))) = 1
f:
	*I(p.Add(a, u(b))) = 1
	*I(p.Add(a, u(e))) = 0
	s = e
g:
	C = *I(p.Add(a, v(u(D))+4))
	if s == C {
		t = C
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ac == 0 {
		k = s
		b = R
		goto c
	}
	t = C
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 1
	return
b:
	s = Q
	goto g
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X != 0 {
		goto h
	}
	*I(p.Add(a, u(o))) = 1
	goto f
e:
	f = *I(p.Add(a, v(u(b))+8))
	if k == f {
		goto i
	}
	h = o
	g = e
	L = k
	N = b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = z
	if z == n {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = g
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = q
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if g != W {
		goto l
	}
	*I(p.Add(a, v(u(q))+8)) = h
m:
	*I(p.Add(a, v(u(g))+12)) = h
	*I(p.Add(a, v(u(h))+8)) = g
	Q = L
	goto b
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = x
	if x == n {
		H = b
		y = e
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b
	G = *I(p.Add(a, v(u(b))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = U
	y = G
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = y
	if b == H {
		goto o
	}
	J = 8
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(y+J)), 0, 4))) = f
	*I(p.Add(a, v(u(b))+12)) = f
	*I(p.Add(a, v(u(f))+4)) = b
	K = *I(p.Add(a, v(u(f))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	h = V
	g = K
	L = b
	N = f
	goto j
o:
	J = 4
	goto p
l:
	*I(p.Add(a, v(u(q))+4)) = h
	goto m
h:
	c = *I(p.Add(a, v(u(b))+4))
	if k == c {
		goto q
	}
	O = b
	d = e
	P = k
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, v(u(d))+8)) = B
	if B == n {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = d
s:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = r
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if d != ab {
		goto t
	}
	*I(p.Add(a, v(u(r))+4)) = j
u:
	*I(p.Add(a, v(u(d))+12)) = j
	*I(p.Add(a, v(u(j))+4)) = d
	Q = P
	goto b
q:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = A
	if A == n {
		l = e
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b
	Y = *I(p.Add(a, v(u(b))+12))
	l = Y
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if b != Z {
		goto w
	}
	*I(p.Add(a, v(u(l))+8)) = c
x:
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(c))+8)) = b
	aa = *I(p.Add(a, v(u(c))+12))
	O = c
	d = aa
	P = b
	goto r
w:
	*I(p.Add(a, v(u(l))+4)) = c
	goto x
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = j
	goto u
}
func Fn59528(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, U, b, g, B, V, j, k, W, X, Y, Z, C, D, E, r i
	var aa, F, l, ab, s, t, ac, ad, ae, af, ag, ah, ai, w, x, G i
	var y, aj, J, z, K, d, ak, al, L, N, O, P, am, A, an, ao i
	var Q, n, ap, R, S, c, o, e, T, f i
	q = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	g = l0 + 536
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+B<<1)), 0, 2))))
	j = l0 + 24
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+B<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	*I(p.Add(a, v(u(b))+8)) = q
	W = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 148, 4)))
	Y = Fn59521(m, X, k, b+12, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(b))+8))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, v(u(l0))+12))
	r = (E + 1) & 127
	aa = *I(p.Add(a, v(u(l0))+8))
	if r != aa {
		c = r
		o = C
		e = D
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = (E + 7) & 127
	c = r
	o = C
	e = D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+16)) = e
	T = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(g+c<<(uint(T)%32))), 0, 2))) = h(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(j+c<<2)), 0, 4))) = e
	f = T
b:
	m.G0 = b + 16
	return f
e:
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 136, 4))) = k
	l = Fn59511(m, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l
	if l == -1 {
		f = q
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 140, 4)))
	*I(p.Add(a, v(u(b))+8)) = t
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 160, 4)))
	if ac == 0 {
		J = t
		z = l
		goto d
	}
	ad = *I(p.Add(a, v(u(s))+148))
	Fn59522(m, ad, k, l, V, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 148, 4)))
	ah = Fn59521(m, ag, k, b+12, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+8))
	x = *I(p.Add(a, v(u(b))+12))
	if ah == 0 {
		J = w
		z = x
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+12))
	y = (G + 1) & 127
	aj = *I(p.Add(a, v(u(l0))+8))
	if y != aj {
		c = y
		o = w
		e = x
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = (G + 7) & 127
	c = y
	o = w
	e = x
	goto c
a:
	return 0
d:
	K = *I(p.Add(a, v(u(l0))+12))
	d = (K + 1) & 127
	ak = *I(p.Add(a, v(u(l0))+8))
	if d != ak {
		goto f
	}
	*I(p.Add(a, v(u(l0))+8)) = (K + 7) & 127
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	*I(p.Add(a, v(u(l0))+16)) = z
	*H(p.Add(a, base.MemoryEA(m, v(u(g+d<<1)), 0, 2))) = h(J)
	*I(p.Add(a, base.MemoryEA(m, v(u(j+d<<2)), 0, 4))) = z
	al = *I(p.Add(a, v(u(l0))+4))
	L = 6
	N = al
g:
	O = 1
	P = Fn59511(m, N)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if P == -1 {
		f = O
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	if an != 0 {
		f = O
		goto b
	}
	ao = *I(p.Add(a, v(u(A))+140))
	Q = *I(p.Add(a, v(u(l0))+12))
	n = (Q + 1) & 127
	ap = *I(p.Add(a, v(u(l0))+8))
	if n != ap {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = (Q + 7) & 127
h:
	*I(p.Add(a, v(u(l0))+12)) = n
	R = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(g+n<<(uint(R)%32))), 0, 2))) = h(ao)
	*I(p.Add(a, base.MemoryEA(m, v(u(j+n<<2)), 0, 4))) = P
	S = L + -1
	if S != 0 {
		L = S
		N = A
		goto g
	}
	f = R
	goto b
}
func Fn59541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, b, n, z, E, A, B, C, o, F, g, e, G, q, J i
	var K, h, L, N, O, P, Q, R, S, T, U, V, c, W, r, X i
	var Y, Z, aa, ab, s, ac, ad, ae, af, ag, t, ah, ai, aj, ak, al i
	var w, am, an, ao, ap, aq, x, ar, as, at, au, av, y, aw, ax, ay i
	var az, aA, f, aB, d, aC, aD, aE, k i
	var aF, aG, aH, aI, aJ, aK j
	l = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	n = b + 12
	z = -1
	if n == l {
		g = z
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 0 < E {
		g = z
		goto c
	}
	if u(l1) < 1114112 {
		goto h
	}
	*I(p.Add(a, u(n))) = 1
	e = -1
g:
	G = *I(p.Add(a, v(u(b))+12))
	if 0 < G {
		k = l
		goto e
	}
	q = Fn59577(m, e, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	K = *I(p.Add(a, v(u(b))+12))
	if 0 < K {
		goto f
	}
	h = Fn59579(m, e, q, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	N = *I(p.Add(a, v(u(b))+12))
	if N < 1 {
		k = h
		goto e
	}
i:
	if h == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(b))+12)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	c = m.T0[V].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	switch e + -17 {
	case 0, 3, 5:
		goto l
	case 1:
		goto m
	case 2, 4, 8, 9, 10:
		d = c
		goto b
	case 6:
		goto n
	case 7:
		goto o
	case 11:
		goto p
	default:
	}
	if e != 38 {
		d = c
		goto b
	}
	r = Fn60392(m, 768)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	Y = Fn59594(m, r, c, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
	f = Y
d:
	aB = *I(p.Add(a, v(u(b))+12))
	if aB < 1 {
		k = f
		goto e
	}
	d = f
b:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	m.T0[aD].(func(*base.Module, i))(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	k = 0
e:
	m.G0 = b + 16
	return k
c:
	e = g
	goto g
h:
	A = 0
	B = Fn59903(m, l1, A)
	a = m.M
	C = B & 1023
	o = B & 4095
	if !(1024 <= u(o)) {
		e = C
		goto g
	}
	if u(o) < 2048 {
		g = A
		goto c
	}
	if u(o) < 3072 {
		g = 1
		goto c
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(C<<1)), 11354736, 2))))
	g = F
	goto c
a:
	return 0
j:
	R = Fn59561(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn60393(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
l:
	y = Fn60392(m, 684)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if y == 0 {
		d = c
		goto b
	}
	ax = Fn59611(m, y, c, 1, b+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto r
	}
	f = ax
	goto d
m:
	x = Fn60392(m, 684)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x == 0 {
		d = c
		goto b
	}
	as = Fn59611(m, x, c, 0, b+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto s
	}
	f = as
	goto d
n:
	w = Fn60392(m, 616)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if w == 0 {
		d = c
		goto b
	}
	an = Fn59607(m, w, c, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto t
	}
	f = an
	goto d
p:
	t = Fn60392(m, 616)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
	ai = Fn59603(m, t, c, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto u
	}
	f = ai
	goto d
o:
	s = Fn60392(m, 616)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s == 0 {
		d = c
		goto b
	}
	ad = Fn59599(m, s, c, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto v
	}
	f = ad
	goto d
q:
	aa = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
v:
	af = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
u:
	ak = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
t:
	ap = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
s:
	au = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
r:
	az = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
}
func Fn60020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, A, C, e, n, f, g, t, D, d, j, E, F, G, J, w i
	var K, L, N, O, P, c, x, y, Q, o, z, k, l, R, S, T i
	var q, r i
	s = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if s < A {
		r = s
		goto a
	}
	if l3 < 1 {
		goto b
	}
	if u(l1+-3) < 4294967292 {
		goto b
	}
	if u(l0+-2) < 4294967293 {
		goto b
	}
	if l2&3 == 0 {
		goto f
	}
b:
	*I(p.Add(a, u(l5))) = 1
	return 0
a:
	return r
f:
	if !(15 < u(l3)) {
		*I(p.Add(a, u(l5))) = 3
		return 0
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C != 1416784179 {
		*I(p.Add(a, u(l5))) = 3
		return 0
	}
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if e&56 != 0 {
		goto c
	}
	n = i(u(e)>>6) & 3
	if 1 < u(n) {
		goto c
	}
	f = e & 7
	if u(f) < 3 {
		goto g
	}
c:
	*I(p.Add(a, u(l5))) = 3
	return 0
g:
	if base.B2i32(-1 < l1)&base.B2i32(l1 != f) != 0 {
		goto h
	}
	if base.B2i32(l0 < 0)|base.B2i32(l0 == n) != 0 {
		goto i
	}
h:
	*I(p.Add(a, u(l5))) = 3
	return 0
i:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 2))))
	t = g<<1 + 16
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 2))))
	d = e<<4&983040 | D
	switch f {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	j = t + d
d:
	if u(j) <= u(l3) {
		goto l
	}
	*I(p.Add(a, u(l5))) = 3
	return 0
k:
	j = d<<2 + t
	goto d
j:
	j = (d+g)<<1 + 16
	goto d
l:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 14, 2))))
	F = i(*H(p.Add(a, v(u(l2))+12)))
	G = i(*H(p.Add(a, v(u(l2))+10)))
	J = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if w == J {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	L = m.T0[w].(func(*base.Module, i, i) i)(m, K, 40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	c = L
o:
	if c != 0 {
		goto p
	}
	*I(p.Add(a, u(l5))) = 7
	return 0
m:
	O = Fn9055(m, 40)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto o
	}
n:
	return 0
p:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = x
	*B(p.Add(a, v(u(c))+23)) = b(f)
	*B(p.Add(a, v(u(c))+22)) = b(n)
	y = E << 9
	Q = i(u(y+4095) >> 12)
	*H(p.Add(a, v(u(c))+20)) = h(Q)
	*I(p.Add(a, v(u(c))+16)) = y
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = g
	o = e<<8&983040 | F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = o
	*H(p.Add(a, v(u(c))+30)) = h(G)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 2))) = h(x)
	z = l2 + 16
	*I(p.Add(a, u(c))) = z
	k = z + g<<1
	*I(p.Add(a, v(u(c))+4)) = k
	if u(o) < u(d) {
		goto q
	}
	l = d + -2
r:
	switch f {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+l<<1)), 0, 2))))
	q = R
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = q
	if l4 == 0 {
		r = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = j
	r = c
	goto a
q:
	l = o
	goto r
t:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 1))))
	q = T
	goto e
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<2)), 0, 4)))
	q = S
	goto e
}
func Fn60810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, d, y, z, af, A, ag, b, ah, c, ai, C, D, E, n, F i
	var h, s, j, G, k, aj, H, J, K, L, o, t, N, w, O, ak i
	var al, l, P, Q, q, R, e, S, x, T, U, am, an, ao, ap, aq i
	var ar, f, as, at, au, V, av, W, aw, ax, ay, az, aA, aB, X, aC i
	var aD, aE, aF, aG, aH, g, aI, Y, Z, aa, ab, ac, r, ad i
	ae = m.G0
	d = ae - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if -1 < y {
		goto g
	}
	z = 124
	af = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(af+496)), 0, 4))) = z
	r = z
d:
	m.G0 = d + 16
	return r
g:
	A = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 80, 4)))
	b = ag + y*480
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if ah != 1 {
		goto h
	}
	c = l0 + 312
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	if ai == 0 {
		goto i
	}
	C = b + 112
	D = 0
	E = 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F+E)), 0, 4)))
	s = b + 116
	if h != s {
		goto j
	}
	j = n + -4
	G = F
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k == h {
		goto l
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if G == aj {
		j = j + -4
		G = k
		goto k
	}
	ad = 0
	*I(p.Add(a, u(c))) = j + ad
	H = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 272, 4)))
	if H == ad {
		goto m
	}
	l = k + H
b:
	f = l
e:
	if f == 0 {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, b, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = V
	g = V
c:
	if g != 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+36)) = 16
	aI = m.G1
	Y = aI + 496
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z != 120 {
		r = Z
		goto d
	}
	aa = Y
o:
	ab = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = ab
	r = ab
	goto d
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4)))
	if ac == 0 {
		goto p
	}
	base.MemoryCopy(m, l1, g, ac)
p:
	*I(p.Add(a, v(u(l0))+36)) = 18
	r = 0
	goto d
h:
	W = *I(p.Add(a, v(u(l0))+8))
	if W == 0 {
		goto q
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ax = Fn60793(m, l0, b, aw, W)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = ax
	goto c
f:
	av = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(av+496)), 0, 4))) = 120
	g = 0
	goto c
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = R
	goto f
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if P != 0 {
		goto s
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	q = b + 116
	*I(p.Add(a, v(u(l0))+52)) = q
	R = l0 + 52
	if Q == q {
		goto r
	}
	e = Q
	S = R
t:
	x = S + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = e
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if T != q {
		e = T
		S = x
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	if e == q {
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	if U == 0 {
		goto u
	}
	f = e + U
	goto e
l:
	*I(p.Add(a, u(c))) = j
	l = 0
	goto b
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = al
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = h
	J = n + 4
	*I(p.Add(a, u(c))) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 4)))
	if K == s {
		w = h
		goto v
	}
	L = J
	o = K
w:
	t = L + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = o
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o+D)), 0, 4)))
	if N != s {
		L = t
		o = N
		goto w
	}
	*I(p.Add(a, u(c))) = t
	w = o
v:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 272, 4)))
	if O != 0 {
		l = w + O
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	l = ak
	goto b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 5
	*I(p.Add(a, v(u(d))+8)) = P
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(d))+4)) = an
	ao = *I(p.Add(a, v(u(l0))+40))
	ap = *I(p.Add(a, v(u(l0))+48))
	aq = Fn52315(m, b+112, ao, l0+52, c, ap, d+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = aq
	goto e
u:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = am
	goto e
a:
	return 0
q:
	az = *I(p.Add(a, v(u(l0))+4))
	if az != 0 {
		goto x
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aA&16 == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 16
	aB = m.G1
	X = aB + 496
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 120
	aa = X
	goto o
x:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aG = Fn60790(m, l0, b, aF, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = aG
	goto c
y:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aD = Fn60790(m, l0, b, aC, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = aD
	goto c
}
func Fn60819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var y, z, o, A, e, ad, j, ae, q, C, af, r, D, E, s, F i
	var ag, k, l, t, G, J, c, n, ah, w, ai, K, aj, L, N, ak i
	var O, f, P, al, g, am, an, Q, ao, ap, R, aq, ar, S, T, as i
	var at, U, d, V, h, W, X, au, x, av, Y, Z, aw, aa, ax, ay i
	var ab, ac, b i
	if l8 == 0 {
		goto h
	}
	y = 1
	if l2 != l6 {
		b = y
		goto b
	}
	if l3 == l7 {
		goto e
	}
	b = y
b:
	return b
f:
	return 0
a:
	return 1
e:
	if l2 == 0 {
		goto g
	}
	o = 0
i:
	A = o * 68
	e = l4 + A
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	j = l0 + A
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	q = i(*H(p.Add(a, v(u(j))+6)))
	C = q & 128
	if C == 0 {
		goto j
	}
	af = i(*B(p.Add(a, v(u(e))+6)))
	if af&128 != 0 {
		goto d
	}
j:
	if C != 0 {
		goto a
	}
	r = i(*H(p.Add(a, v(u(e))+6)))
	if r&128 != 0 {
		goto a
	}
	if q&r&1024 != 0 {
		goto d
	}
	if (r|q)&1024 != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(j))+8)))
	E = i(*B(p.Add(a, v(u(e))+8)))
	if D == E {
		goto k
	}
	s = 1
	if D != s {
		b = s
		goto b
	}
	if E != 3 {
		b = s
		goto b
	}
k:
	F = i(*H(p.Add(a, v(u(j))+4)))
	ag = i(*H(p.Add(a, v(u(e))+4)))
	if F != ag {
		goto a
	}
	k = F * 28
	l = ad
	t = ae
	G = -28
l:
	J = G + 28
	if k == J {
		goto d
	}
	c = t + k
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-14)), 0, 1))))
	if ah&32 == 0 {
		f = n
		goto c
	}
	w = l + k
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+-14)), 0, 1))))
	if ai&32 == 0 {
		f = n
		goto c
	}
	switch n + -17 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		f = n
	}
c:
	P = -10
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 2))))
	g = l + k
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 2))))
	if al != am {
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 1))))
	if f != an {
		goto a
	}
	Q = -7
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 1))))
	if ao != ap {
		goto a
	}
	R = -12
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 2))))
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+R)), 0, 2))))
	if aq != ar {
		goto a
	}
	S = -28
	T = -24
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 4)))
	if as == at {
		l = l + S
		t = t + S
		G = J
		goto l
	}
	goto a
h:
	z = 1
	if u(l6) < u(l2) {
		b = z
		goto b
	}
	if l3 != l7 {
		b = z
		goto b
	}
	goto e
g:
	if l3 == 0 {
		goto f
	}
	d = l1
	V = l3
	h = l5
o:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	if W != X {
		goto p
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 2))))
	Y = au
q:
	Z = 1
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+2)), 0, 2))))
	if Y&65535 != aw {
		b = Z
		goto b
	}
	aa = 8
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+aa)), 0, 1))))
	if ax != ay {
		b = Z
		goto b
	}
	ab = 32
	ac = V + -1
	if ac == 0 {
		goto f
	}
	d = d + ab
	V = ac
	h = h + ab
	goto o
d:
	U = o + 1
	if U != l2 {
		o = U
		goto i
	}
	goto g
n:
	N = 16
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 1))))
	if ak == N {
		goto r
	}
	O = 18
s:
	f = O
	goto c
m:
	K = 15
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 1))))
	if aj == K {
		goto t
	}
	L = 17
u:
	f = L
	goto c
t:
	L = K
	goto u
r:
	O = N
	goto s
p:
	if W != 3 {
		goto a
	}
	x = 1
	if X != 0 {
		b = x
		goto b
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 2))))
	if av&65535 != 1 {
		b = x
		goto b
	}
	Y = x
	goto q
}
func Fn60944(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var aj, b, x, y, ak, al, am, D, an, h, ao, ap, E, aq, z, G i
	var K, A, L, N, O, ar, as, at, P, au, av, Q, R, c, S, aw i
	var ax, T, k, U, V, ay, az, aA, e, W, X, aB, aC, Y, Z, aD i
	var aE, aF, aG, aH, o, aI, aJ, q, aa, aK, aL, aM, aN, d, ab, l i
	var ac, ad, aO, aP, aQ, g, ae, af, aR, aS, ag, ah, aT, aU, aV, aW i
	var aX, r, aY, aZ, s, t, a0, a1, a2 i
	var w, a3, a4, a5, a6 j
	var C, ai, n f
	aj = m.G0
	b = aj - 48
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 224, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	if y != -1 {
		goto m
	}
	D = 14890192
n:
	if w != -1 {
		goto o
	}
	n = f(-2)
a:
	m.G0 = b + 48
	return n
m:
	ak = *I(p.Add(a, u(x)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 412, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+y*68)), 40, 4)))
	D = am
	goto n
o:
	C = f(0)
	an = *I(p.Add(a, v(u(l0))+72))
	if an == 0 {
		n = C
		goto a
	}
	h = Fn60914(m, x, y, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto h
	}
	if h == 0 {
		n = C
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	if ap == 2 {
		goto f
	}
	a3 = *J(p.Add(a, v(u(l0))+448))
	if v(a3) < v(w) {
		goto f
	}
	E = *I(p.Add(a, v(u(l0))+72))
	if E == 0 {
		goto f
	}
	aq = *I(p.Add(a, v(u(l0))+16))
	z = 0
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aq+z<<2)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8))) = -1
	K = *I(p.Add(a, u(G)))
	if K == 0 {
		goto q
	}
	A = K
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = -1
	L = *I(p.Add(a, u(A)))
	if L != 0 {
		A = L
		goto r
	}
q:
	N = z + 1
	if N != E {
		z = N
		goto p
	}
f:
	*J(p.Add(a, v(u(l0))+448)) = w
	O = *I(p.Add(a, v(u(l0))+456))
	if O != -1 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	Q = 0
	R = 1
t:
	c = b + 28
	S = b + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = Q
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aw
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = a4
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 8))) = 0
	*I(p.Add(a, u(b))) = l0
	ax = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(h))+16)) = ax
	*I(p.Add(a, v(u(b))+28)) = R
	a5 = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = a5
	*I(p.Add(a, u(h))) = 25241
	*I(p.Add(a, v(u(h))+4)) = 25242
	*I(p.Add(a, v(u(h))+12)) = b
	*I(p.Add(a, v(u(b))+4)) = b + 8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if T != 0 {
		goto u
	}
	q = 0
b:
	if q == 0 {
		goto v
	}
w:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if aa == 0 {
		goto x
	}
	*I(p.Add(a, v(u(h))+20)) = aa
	aK = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(h))+24)) = aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto h
	}
	if aM != 0 {
		n = C
		goto a
	}
x:
	d = b + 28
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ab != 0 {
		goto y
	}
	s = 0
c:
	if s != 0 {
		goto w
	}
v:
	t = *I(p.Add(a, v(u(l0))+12))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	if a6 != w {
		goto g
	}
	ai = *F(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	if base.F32_gt(ai, f(0)) == 0 {
		goto g
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	if u(a0) < u(a1) {
		goto g
	}
	a2 = *I(p.Add(a, v(u(t))+52))
	if a2 == 0 {
		n = ai
		goto a
	}
g:
	n = f(0)
	goto a
h:
	return f(0)
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	ar = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 412, 4)))
	P = at + O*68
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	av = i(*H(p.Add(a, v(u(P))+4)))
	Q = au
	R = av
	goto t
u:
	*I(p.Add(a, u(c))) = T + -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if k == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = k + -28
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-7)), 0, 1))))
	if V == 0 {
		goto j
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k+-20)), 0, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+ay)), 0, 1))))
	if az&V == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	q = 1
	goto b
i:
	q = 1
	goto b
j:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 4)))
	e = U + aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = e
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-14)), 0, 2))))
	if W&8 == 0 {
		goto z
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	if X != 1 {
		goto A
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	Y = aB
B:
	*I(p.Add(a, v(u(c))+4)) = Y
	*I(p.Add(a, v(u(c))+16)) = e + X
	q = 1
	goto b
z:
	if W&32 == 0 {
		goto C
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	switch Z + -1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		o = 0
	}
d:
	*I(p.Add(a, v(u(c))+4)) = o
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = aI
	q = 1
	goto b
A:
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	Y = aC
	goto B
C:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 2))))
	*I(p.Add(a, v(u(c))+4)) = aJ
	goto i
G:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = aH
	goto d
F:
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	o = aF | aG<<16
	goto d
E:
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	o = aE
	goto d
D:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = aD
	goto d
y:
	*I(p.Add(a, u(d))) = ab + -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l == 0 {
		goto k
	}
	*I(p.Add(a, v(u(d))+8)) = l + -28
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-7)), 0, 1))))
	if ad == 0 {
		goto l
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l+-20)), 0, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+aO)), 0, 1))))
	if aP&ad == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 0
	s = 1
	goto c
k:
	s = 1
	goto c
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l+-24)), 0, 4)))
	g = ac + aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = g
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-14)), 0, 2))))
	if ae&8 == 0 {
		goto H
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-6)), 0, 1))))
	if af != 1 {
		goto I
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ag = aR
J:
	*I(p.Add(a, v(u(d))+4)) = ag
	*I(p.Add(a, v(u(d))+16)) = g + af
	s = 1
	goto c
H:
	if ae&32 == 0 {
		goto K
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-6)), 0, 1))))
	switch ah + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		r = 0
	}
e:
	*I(p.Add(a, v(u(d))+4)) = r
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g+ah)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = aY
	s = 1
	goto c
I:
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	ag = aS
	goto J
K:
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 2))))
	*I(p.Add(a, v(u(d))+4)) = aZ
	goto k
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = aX
	goto e
N:
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	r = aV | aW<<16
	goto e
M:
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	r = aU
	goto e
L:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	r = aT
	goto e
}
func Fn60956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, Y, C, h, j, D, Z, E, k, aa, ab, ac, F, ad, ae, af i
	var ag, ah, ai, aj, ak, G, al, H, J, b, l, e, n, o, q, f i
	var r, am, K, s, L, an, N, t, ao, ap, aq, O, ar, as, at, g i
	var au, w, x, av, P, aw, Q, y, R, z, ax, ay, az, S, aA, aB i
	var aC, T, aD, U, A, V, B, W, X, c i
	d = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		c = d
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
	G = l0 + 8
	Fn60955(m, l0, l0+4, G, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = l0 + 12
	if H == l1 {
		c = d
		goto b
	}
	J = 0
	l = H
	n = G
	q = J
	r = J
	b = l
	e = n
	o = q
	f = r
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = 58
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	N = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	O = m.T0[aq].(func(*base.Module, i, i, i, i, i) i)(m, K, s+L, an+N, t+L, ao+N)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if O == 0 {
		goto l
	}
	if O < 0 {
		goto d
	}
	B = f
e:
	W = 4
	X = b + W
	if X != l1 {
		l = X
		n = b
		q = o + W
		r = B
		b = l
		e = n
		o = q
		f = r
		goto k
	}
	return 1
b:
	return c
j:
	Fn60954(m, l0, l0+4, l0+8, l0+12, l1+-4, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 1
i:
	Fn60953(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return 1
h:
	Fn60955(m, l0, l0+4, l1+-4, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 1
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	h = l1 + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = 58
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	E = -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	F = m.T0[ac].(func(*base.Module, i, i, i, i, i) i)(m, C, j+D, Z+E, k+D, aa+E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if F == 0 {
		goto m
	}
	if !(F < 0) {
		c = d
		goto b
	}
n:
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l0))) = ah
	*I(p.Add(a, u(h))) = ag
	return 1
m:
	ae = *I(p.Add(a, v(u(j))+48))
	af = *I(p.Add(a, v(u(k))+48))
	if u(af) <= u(ae) {
		c = d
		goto b
	}
	goto n
a:
	return 0
d:
	g = *I(p.Add(a, u(b)))
	au = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(b))) = au
	w = o
	x = e
o:
	av = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	Q = -1
	y = l0 + w
	R = y + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	S = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, P, g+58, aw+Q, z+58, ax+Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	if S < 0 {
		goto c
	}
	A = y + 8
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = g
	V = f + 1
	if V != 8 {
		B = V
		goto e
	}
	c = base.B2i32(b+4 == l1)
	goto b
l:
	as = *I(p.Add(a, v(u(s))+48))
	at = *I(p.Add(a, v(u(t))+48))
	if u(at) <= u(as) {
		B = f
		goto e
	}
	goto d
q:
	A = l0
	goto f
c:
	T = -4
	aD = *I(p.Add(a, u(R)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4))) = aD
	U = w + T
	if U != -8 {
		w = U
		x = x + T
		goto o
	}
	goto q
p:
	aB = *I(p.Add(a, v(u(g))+48))
	aC = *I(p.Add(a, v(u(z))+48))
	if u(aC) <= u(aB) {
		A = x
		goto f
	}
	goto c
	goto c
}
func Fn61054(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var a2, e, O, am, P, a3, ac, an, ao, Q, a4, a5, a6, a7, ap, a8 i
	var ad, aq, a9, ba, ar, bb, bc, bd, z, A, R, as, at, n, be, ae i
	var au, av, aw, af, T, bf, bg, bh, bi, ag, bj, bk, bl, bm, ax, ah i
	var ay, bn, bo, bp, bq, br, U, V, t, az, l, bs, aA, aB, aC, aD i
	var aE, w, f, k, c, C, D, W, d, o, E, ai, bt, bu, X, aF i
	var Y, aj, aG, aH, aI, bv, bw, F, g, aJ, aK, aL, x, bx, by, bz i
	var bA, bB, q, aM, aN, aO, aP, r, s, aQ, aR, bC, Z, aa, G, K i
	var L, aS, aT, bD, aU, aV, aW, aX, ak, bE, aY, bF, al, aZ, a0, bG i
	var bH, bI, bJ, N, bK, bL, bM, ab i
	var y, bN, bO, a1, bP, bQ j
	_, _, _ = bq, bI, bL
	a2 = m.G0
	e = a2 - 80
	m.G0 = e
	if l1 == -1 {
		goto o
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4))) = O
	am = l0 + 184
	P = l0 + 368
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	y = l1
	ac = O
	an = O
	ao = O
p:
	Q = 127
	if y == -1 {
		N = Q
		goto d
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if a4&16 == 0 {
		goto j
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	if v(y+20) <= v(bN) {
		goto j
	}
	a5 = Fn52085(m, P, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto e
	}
j:
	a7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(a7)
	ap = Fn61044(m, e+8, a3, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if u(ap) < 4 {
		goto q
	}
	if ap&20 == 0 {
		goto e
	}
	N = 134
d:
	bK = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bK+496)), 0, 4))) = N
e:
	bL = Fn61078(m, l0, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	ab = -1
g:
	m.G0 = e + 80
	return ab
o:
	a0 = -1
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 580, 4)))
	if bH != 0 {
		ab = a0
		goto g
	}
	bI = Fn61078(m, l0, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	ab = a0
	goto g
r:
	bn = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = bn | 2
	bo = *I(p.Add(a, u(l0)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 580, 4)))
	if bp != 0 {
		goto s
	}
	bq = Fn61078(m, l0, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
s:
	U = *I(p.Add(a, v(u(l0))+184))
	V = *I(p.Add(a, v(u(e))+28))
	t = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 276, 4)))
	if u(V) < u(az) {
		goto a
	}
	l = U + V
	bs = *I(p.Add(a, v(u(t))+268))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 316, 4)))
	aB = U + aA
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aD = *I(p.Add(a, v(u(t))+288))
	if aD != 0 {
		goto t
	}
	aU = t
	aV = l2
	aW = aB
	aX = aC
	ak = 1
u:
	if aV != l2+bs {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 500, 4)))
	if aW+base.B2i32(bE != 0) != l {
		goto a
	}
	if ak == 1 {
		al = V
		goto k
	}
	aY = 0
	if aX&(aY-ak) == aY {
		al = V
		goto k
	}
a:
	bF = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+496)), 0, 4))) = 127
	al = -1
k:
	if al == -1 {
		goto v
	}
	aZ = 0
w:
	ab = aZ
	goto g
b:
	return 0
q:
	if ac != 0 {
		z = an
		A = ao
		goto l
	}
	ad = *I(p.Add(a, v(u(e))+28))
	aq = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 280, 4)))
	if u(a9) < u(ad) {
		N = Q
		goto d
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 312, 4)))
	if ba == 0 {
		goto x
	}
	ar = Fn61095(m, l0, ad, am)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ar == 0 {
		goto e
	}
	bc = *I(p.Add(a, v(u(e))+28))
	z = bc
	A = ar
l:
	R = *I(p.Add(a, v(u(e))+32))
	if u(z) <= u(R+-1) {
		N = Q
		goto d
	}
	bO = *J(p.Add(a, v(u(e))+48))
	as = base.I32_wrap_i64(bO - y)
	at = 20 - as
	if u(at) < u(R) {
		goto y
	}
	n = R
z:
	if n == 0 {
		aw = z
		af = A
		T = R
		goto A
	}
	if n == 0 {
		goto B
	}
	base.MemoryCopy(m, A, e+8+as, n)
B:
	be = *I(p.Add(a, v(u(e))+32))
	ae = be - n
	*I(p.Add(a, v(u(e))+32)) = ae
	au = A + n
	av = z - n
	if ae == 0 {
		ah = av
		ay = au
		goto C
	}
	aw = av
	af = au
	T = ae
A:
	a1 = y + 20
	bf = i(*B(p.Add(a, v(u(l0))+296)))
	if bf&16 == 0 {
		ag = T
		goto m
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	if v(a1+base.I64_extend_i32_u(T)) <= v(bP) {
		ag = T
		goto m
	}
	bg = Fn52085(m, P, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto e
	}
	bi = *I(p.Add(a, v(u(e))+32))
	ag = bi
m:
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 508, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i, j, i) i)(m, l0, af, ag, a1, 4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		N = Q
		goto d
	}
	ax = *I(p.Add(a, v(u(e))+32))
	ah = aw - ax
	ay = af + ax
C:
	bQ = *J(p.Add(a, v(u(e))+56))
	if ah != 0 {
		y = bQ
		ac = ac + -1
		an = ah
		ao = ay
		goto p
	}
	goto r
x:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	z = ad
	A = bd
	goto l
y:
	n = at
	goto z
t:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 424, 4)))
	w = U
	f = l2
	k = az - aA
	c = aB
	C = aC
	D = 1
	W = aE
D:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(W+2)), 0, 2))))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	switch o + -8 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if o != 0 {
		goto G
	}
F:
	if u(l-c) < u(k) {
		goto a
	}
	if d == 0 {
		goto H
	}
	base.MemoryCopy(m, f, c, d)
H:
	Z = w
	aa = k - d
	G = c + d
	K = C
	L = D
h:
	aS = f + d
	aT = W + 32
	if u(aT) < u(aE+aD<<5) {
		w = Z
		f = aS
		k = aa
		c = G
		C = K
		D = L
		W = aT
		goto D
	}
	bD = *I(p.Add(a, u(l0)))
	aU = bD
	aV = aS
	aW = G
	aX = K
	ak = L
	goto u
G:
	if D&C == 0 {
		goto I
	}
	if 1 < u((o+-3)&65535) {
		goto J
	}
	if d == 0 {
		r = k
		s = c
		goto c
	}
	base.MemoryFill(m, f, i(0), d)
	r = k
	s = c
c:
	aQ = D << 1
	if u(aQ) < 256 {
		Z = w
		aa = r
		G = s
		K = C
		L = aQ
		goto h
	}
	aR = 1
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	Z = w + aR
	aa = r
	G = s
	K = bC
	L = aR
	goto h
E:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	ai = d + -1
	if 255 < u(ai) {
		goto K
	}
	if u(ai) < u(E) {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(E)
	Y = E
	aj = c + 1
L:
	aG = aj + Y
	if u(l) < u(aG) {
		goto a
	}
	if Y == 0 {
		goto M
	}
	if u(ai) < 256 {
		goto N
	}
	aH = 2
O:
	base.MemoryCopy(m, f+aH, aj, Y)
M:
	Z = w
	aa = k + -1
	G = aG
	K = C
	L = D
	goto h
K:
	if E == 255 {
		goto P
	}
	X = E
	aF = c + 1
Q:
	if u(d+-2) < u(X) {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(X)
	Y = X
	aj = aF
	goto L
P:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	X = bt<<8 | bu
	aF = c + 3
	goto Q
N:
	aH = 1
	goto O
I:
	if o != 4 {
		goto R
	}
	x = d + -8
	switch d + -9 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		q = 0
	}
f:
	aM = l - c
	if u(aM) < u(x) {
		goto a
	}
	aN = aM - x
	if u(aN) < u(q) {
		goto a
	}
	if u(aN-q) < u(k) {
		goto a
	}
	if x == 0 {
		goto W
	}
	base.MemoryCopy(m, f, c, x)
W:
	aO = c + x
	*I(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 4))) = aO
	r = k
	s = aO + q
	goto c
J:
	if 2 < u(o) {
		r = k
		s = c
		goto c
	}
	if u(d) < 256 {
		goto n
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if -1 < aI {
		goto n
	}
	if u(l) <= u(c+1) {
		goto a
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	F = c + 2
	g = bv<<7 | aI&127
X:
	if u(d) <= u(g) {
		goto a
	}
	aJ = k + -1
	if u(l-F) < u(g+aJ) {
		goto a
	}
	if o != 1 {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	base.MemoryCopy(m, f, F, g)
Z:
	aK = d - g
	if aK == 0 {
		goto i
	}
	base.MemoryFill(m, f+g, i(32), aK)
i:
	r = aJ
	s = F + g
	goto c
n:
	if c == l {
		goto a
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	F = c + 1
	g = bw
	goto X
Y:
	aL = d - g
	if aL == 0 {
		goto aa
	}
	base.MemoryFill(m, f, i(32), aL)
aa:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, f+d-g, F, g)
	goto i
R:
	aP = k - base.B2i32(u(o) < 3)
	if u(l-c) < u(aP+d) {
		goto a
	}
	if d == 0 {
		goto ab
	}
	base.MemoryCopy(m, f, c, d)
ab:
	r = aP
	s = c + d
	goto c
V:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = bB
	goto f
U:
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	q = bz | bA<<16
	goto f
T:
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	q = by
	goto f
S:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = bx
	goto f
v:
	aZ = -1
	goto w
}
func Fn61479(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, w, P, Q, R, x, S, d, y, n, T, V, W, X j
	var Y, Z, aa, ab, ac j
	var ad, f, o, q, z, ae, h, A, af, c, ag, ah, C, D, g, E i
	var ai, e, l, aj, ak, F, G, al, H, K, am, L, an, ao, ap, aq i
	var ar, as, N, at, au, O, av, aw, ax i
	_ = ax
	r = 0
	ad = m.G0
	f = ad - 16
	m.G0 = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = o & 1
	if q == 0 {
		d = r
		y = r
	} else {
		z = 0
		ae = m.G0
		h = ae - 16
		m.G0 = h
		A = Fn9115(m, z, 1, h+8)
		a = m.M
		if A == z {
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
			s = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			t = 1000000000
			w = base.I64_div_u_s(s, t)
			*J(p.Add(a, u(f))) = w
			P = s - w*t
			*U(p.Add(a, v(u(f))+8)) = u(P)
		} else {
			af = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(af+28)), 0, 4))) = A
		}
		m.G0 = h + 16
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		R = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))))
		x = Q*1000000000 + R
		S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		d = x - S
		y = x
	}
	if o&2 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		if ag != 0 {
		} else {
			ah = 0
			C = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if C == ah {
			} else {
				D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				g = D
				for {
					n = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = n
					*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = n
					*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = n
					*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
					E = g + 32
					if u(E) < u(D+C<<5) {
						g = E
						continue
					}
					break
					break
				}
			}
			ai = 1
			*B(p.Add(a, v(u(c))+1)) = b(ai)
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		T = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
		*J(p.Add(a, v(u(e))+64)) = T + 1
		if q == 0 {
		} else {
			V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
			*J(p.Add(a, v(u(e))+72)) = V + d
			W = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
			if v(W) <= v(d) {
			} else {
				*J(p.Add(a, v(u(e))+80)) = d
			}
			X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8)))
			if v(d) <= v(X) {
			} else {
				*J(p.Add(a, v(u(e))+88)) = d
			}
		}
		if o&4 == 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = y
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
			*J(p.Add(a, v(u(l))+16)) = Y
			aj = i(*B(p.Add(a, v(u(c))+438)))
			if aj != 1 {
			} else {
				ak = 0
				F = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if F == ak {
				} else {
					G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4)))
					al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
					H = 136
					base.MemoryCopy(m, al+G*H, l, H)
					K = G + 1
					if u(K) < u(F) {
						L = K
					} else {
						am = 1
						*B(p.Add(a, v(u(c))+1360)) = b(am)
						L = 0
					}
					*I(p.Add(a, v(u(c))+1364)) = L
				}
			}
			an = i(*B(p.Add(a, v(u(c))+439)))
			if an != 1 {
			} else {
				ao = 0
				ap = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if ap == ao {
				} else {
					aq = 0
					ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aq, i(18691008), 4))), base.Ui32(i(1))))
					as = *I(p.Add(a, k[38]))
					N = base.I32_rem_u_s(ar, as)
					if N != 0 {
					} else {
						at = 1
						*B(p.Add(a, k[39])) = b(at)
					}
					au = *I(p.Add(a, k[40]))
					O = 136
					base.MemoryCopy(m, au+N*O, l, O)
				}
			}
			av = *I(p.Add(a, v(u(c))+448))
			*I(p.Add(a, v(u(c))+448)) = av + -136
		}
	}
	aw = 0
	Z = *J(p.Add(a, base.MemoryEA(m, 0, 18699200, 8)))
	*J(p.Add(a, k[41])) = Z + 1
	if q == aw {
	} else {
		ax = 0
		aa = *J(p.Add(a, base.MemoryEA(m, 0, 18699208, 8)))
		*J(p.Add(a, k[42])) = aa + d
		ab = *J(p.Add(a, base.MemoryEA(m, 0, 18699216, 8)))
		if v(ab) <= v(d) {
		} else {
			*J(p.Add(a, k[43])) = d
		}
		ac = *J(p.Add(a, base.MemoryEA(m, 0, 18699224, 8)))
		if v(d) <= v(ac) {
		} else {
			*J(p.Add(a, k[44])) = d
		}
	}
	m.G0 = f + 16
	return
}
func Fn61618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, c, aN, h, aO, d, aP, l, aQ, e, L, N, O, aR, n, aS i
	var f, aT, P, Q, R, aU, o, aV, g, S, T, U, aW, V, W, X i
	var q, Y, r, Z, aa, A, aX, aY, aZ, a0, ab, a1, ac, a2, C, a3 j
	var a4, a5, a6, ad, a7, ae, a8, a9, ba, bb, bc, bd, af, be, bf, bg j
	var bh, ag, bi, ah, ai, bj, bk, bl, bm, aj, bn, ak, bo, bp, bq, br j
	var bs, bt, al, s, t, am, an, D, bu, bv, bw, bx, ao, by, ap, bz j
	var E, bA, bB, bC, bD, aq, bE, ar, bF, bG, bH, bI, bJ, bK, as, bL j
	var bM, bN, bO, at, bP, au, av, bQ, bR, bS, bT, aw, bU, ax, bV, bW j
	var bX, bY, bZ, b0, ay, w, x, az, aA, F, b1, b2, b3, b4, aB, b5 j
	var aC, b6, G, b7, b8, b9, ca, aD, cb, aE, cc, cd, ce, cf, cg, ch j
	var aF, y, aG, H, ci, cj, ck, cl, aH, cm, aI, cn, K, co, cp, cq j
	var cr, aJ, cs, aK, ct, cu, cv, cw, cx, cy, aL, z j
	_, _ = aT, aW
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if aM != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if aN != 0 {
		goto k
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if h == 0 {
		goto l
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = q
	Y = -1
	*J(p.Add(a, v(u(h))+16)) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = q
	*J(p.Add(a, v(u(h))+48)) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+40)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+64)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+72)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+80)), 0, 8))) = q
l:
	aO = 1
	*B(p.Add(a, v(u(l1))+4)) = b(aO)
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if aP != 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if l == 0 {
		goto n
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = r
	Z = -1
	*J(p.Add(a, v(u(l))+16)) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = r
	*J(p.Add(a, v(u(l))+48)) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+40)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+64)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+72)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+80)), 0, 8))) = r
n:
	aQ = 1
	*B(p.Add(a, v(u(l2))+4)) = b(aQ)
m:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	A = *J(p.Add(a, u(c)))
	if aa == 0-A {
		goto o
	}
	if A == 0 {
		C = aa
		goto p
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = aX + A
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(d))+8)) = aY + aZ
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	ab = *J(p.Add(a, v(u(c))+16))
	if v(a0) <= v(ab) {
		goto q
	}
	*J(p.Add(a, v(u(d))+16)) = ab
q:
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	ac = *J(p.Add(a, v(u(c))+24))
	if v(ac) <= v(a1) {
		goto r
	}
	*J(p.Add(a, v(u(d))+24)) = ac
r:
	a2 = *J(p.Add(a, v(u(c))+32))
	C = a2
p:
	if C == 0 {
		goto c
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(d))+32)) = a3 + C
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(d))+40)) = a4 + a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(a6) <= v(ad) {
		goto s
	}
	*J(p.Add(a, v(u(d))+48)) = ad
s:
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(ae) <= v(a7) {
		goto c
	}
	*J(p.Add(a, v(u(d))+56)) = ae
c:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, v(u(d))+64)) = a8 + a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(d))+72)) = ba + bb
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(d))+80)) = bc + bd
	af = *J(p.Add(a, u(c)))
	if af == 0 {
		goto d
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = be + af
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	bg = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(e))+8)) = bf + bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	ag = *J(p.Add(a, v(u(c))+16))
	if v(bh) <= v(ag) {
		goto t
	}
	*J(p.Add(a, v(u(e))+16)) = ag
t:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ah = *J(p.Add(a, v(u(c))+24))
	if v(ah) <= v(bi) {
		goto d
	}
	*J(p.Add(a, v(u(e))+24)) = ah
d:
	ai = *J(p.Add(a, v(u(c))+32))
	if ai == 0 {
		goto e
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(e))+32)) = bj + ai
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	bl = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(e))+40)) = bk + bl
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	aj = *J(p.Add(a, v(u(c))+48))
	if v(bm) <= v(aj) {
		goto u
	}
	*J(p.Add(a, v(u(e))+48)) = aj
u:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	ak = *J(p.Add(a, v(u(c))+56))
	if v(ak) <= v(bn) {
		goto e
	}
	*J(p.Add(a, v(u(e))+56)) = ak
e:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	L = c + 64
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, v(u(e))+64)) = bo + bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	N = c + 72
	br = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, v(u(e))+72)) = bq + br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	O = c + 80
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, v(u(e))+80)) = bs + bt
	al = -1
	*J(p.Add(a, v(u(c))+16)) = al
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
	*J(p.Add(a, u(c))) = s
	*J(p.Add(a, v(u(c))+24)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, v(u(c))+56)) = s
	*J(p.Add(a, u(L))) = s
	*J(p.Add(a, u(N))) = s
	*J(p.Add(a, u(O))) = s
	*J(p.Add(a, v(u(c))+48)) = al
o:
	return
a:
	return
b:
	if l1 == 0 {
		goto v
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if aR != 0 {
		goto w
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if n == 0 {
		goto x
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = t
	am = -1
	*J(p.Add(a, v(u(n))+16)) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = t
	*J(p.Add(a, v(u(n))+48)) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n+40)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n+64)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n+72)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n+80)), 0, 8))) = t
x:
	aS = 1
	*B(p.Add(a, v(u(l1))+4)) = b(aS)
w:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aT = 18699840
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	D = *J(p.Add(a, u(c)))
	if an == 0-D {
		goto y
	}
	if D == 0 {
		E = an
		goto z
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = bu + D
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	bw = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(f))+8)) = bv + bw
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	ao = *J(p.Add(a, v(u(c))+16))
	if v(bx) <= v(ao) {
		goto A
	}
	*J(p.Add(a, v(u(f))+16)) = ao
A:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	ap = *J(p.Add(a, v(u(c))+24))
	if v(ap) <= v(by) {
		goto B
	}
	*J(p.Add(a, v(u(f))+24)) = ap
B:
	bz = *J(p.Add(a, v(u(c))+32))
	E = bz
z:
	if E == 0 {
		goto f
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	*J(p.Add(a, v(u(f))+32)) = bA + E
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(f))+40)) = bB + bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(bD) <= v(aq) {
		goto C
	}
	*J(p.Add(a, v(u(f))+48)) = aq
C:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(ar) <= v(bE) {
		goto f
	}
	*J(p.Add(a, v(u(f))+56)) = ar
f:
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, v(u(f))+64)) = bF + bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(f))+72)) = bH + bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(f))+80)) = bJ + bK
	as = *J(p.Add(a, u(c)))
	if as == 0 {
		goto g
	}
	bL = *J(p.Add(a, base.MemoryEA(m, 18699840, 0, 8)))
	*J(p.Add(a, k[45])) = bL + as
	bM = *J(p.Add(a, base.MemoryEA(m, 18699840, 8, 8)))
	bN = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, k[46])) = bM + bN
	bO = *J(p.Add(a, base.MemoryEA(m, 18699840, 16, 8)))
	at = *J(p.Add(a, v(u(c))+16))
	if v(bO) <= v(at) {
		goto D
	}
	*J(p.Add(a, k[47])) = at
D:
	bP = *J(p.Add(a, base.MemoryEA(m, 18699840, 24, 8)))
	au = *J(p.Add(a, v(u(c))+24))
	if v(au) <= v(bP) {
		goto g
	}
	*J(p.Add(a, k[48])) = au
g:
	av = *J(p.Add(a, v(u(c))+32))
	if av == 0 {
		goto h
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, 18699840, 32, 8)))
	*J(p.Add(a, k[49])) = bQ + av
	bR = *J(p.Add(a, base.MemoryEA(m, 18699840, 40, 8)))
	bS = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, k[50])) = bR + bS
	bT = *J(p.Add(a, base.MemoryEA(m, 18699840, 48, 8)))
	aw = *J(p.Add(a, v(u(c))+48))
	if v(bT) <= v(aw) {
		goto E
	}
	*J(p.Add(a, k[51])) = aw
E:
	bU = *J(p.Add(a, base.MemoryEA(m, 18699840, 56, 8)))
	ax = *J(p.Add(a, v(u(c))+56))
	if v(ax) <= v(bU) {
		goto h
	}
	*J(p.Add(a, k[52])) = ax
h:
	bV = *J(p.Add(a, base.MemoryEA(m, 18699840, 64, 8)))
	P = c + 64
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, k[53])) = bV + bW
	bX = *J(p.Add(a, base.MemoryEA(m, 18699840, 72, 8)))
	Q = c + 72
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, k[54])) = bX + bY
	bZ = *J(p.Add(a, base.MemoryEA(m, 18699840, 80, 8)))
	R = c + 80
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, k[55])) = bZ + b0
	ay = -1
	*J(p.Add(a, v(u(c))+16)) = ay
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = w
	*J(p.Add(a, u(c))) = w
	*J(p.Add(a, v(u(c))+24)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = w
	*J(p.Add(a, v(u(c))+56)) = w
	*J(p.Add(a, u(P))) = w
	*J(p.Add(a, u(Q))) = w
	*J(p.Add(a, u(R))) = w
	*J(p.Add(a, v(u(c))+48)) = ay
y:
	return
v:
	if l2 == 0 {
		goto F
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if aU != 0 {
		goto G
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if o == 0 {
		goto H
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = x
	az = -1
	*J(p.Add(a, v(u(o))+16)) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = x
	*J(p.Add(a, v(u(o))+48)) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+64)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+72)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+80)), 0, 8))) = x
H:
	aV = 1
	*B(p.Add(a, v(u(l2))+4)) = b(aV)
G:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	F = *J(p.Add(a, u(c)))
	if aA == 0-F {
		goto I
	}
	if F == 0 {
		G = aA
		goto J
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = b1 + F
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	b3 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(g))+8)) = b2 + b3
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aB = *J(p.Add(a, v(u(c))+16))
	if v(b4) <= v(aB) {
		goto K
	}
	*J(p.Add(a, v(u(g))+16)) = aB
K:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	aC = *J(p.Add(a, v(u(c))+24))
	if v(aC) <= v(b5) {
		goto L
	}
	*J(p.Add(a, v(u(g))+24)) = aC
L:
	b6 = *J(p.Add(a, v(u(c))+32))
	G = b6
J:
	if G == 0 {
		goto i
	}
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	*J(p.Add(a, v(u(g))+32)) = b7 + G
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(g))+40)) = b8 + b9
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(ca) <= v(aD) {
		goto M
	}
	*J(p.Add(a, v(u(g))+48)) = aD
M:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(aE) <= v(cb) {
		goto i
	}
	*J(p.Add(a, v(u(g))+56)) = aE
i:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8)))
	S = c + 64
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, v(u(g))+64)) = cc + cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8)))
	T = c + 72
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, v(u(g))+72)) = ce + cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	U = c + 80
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, v(u(g))+80)) = cg + ch
	aF = -1
	*J(p.Add(a, v(u(c))+16)) = aF
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = y
	*J(p.Add(a, u(c))) = y
	*J(p.Add(a, v(u(c))+24)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = y
	*J(p.Add(a, u(S))) = y
	*J(p.Add(a, u(T))) = y
	*J(p.Add(a, u(U))) = y
	*J(p.Add(a, v(u(c))+48)) = aF
I:
	return
F:
	aW = 18699840
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	H = *J(p.Add(a, u(c)))
	if aG == 0-H {
		goto N
	}
	if H == 0 {
		K = aG
		goto O
	}
	ci = *J(p.Add(a, base.MemoryEA(m, 18699840, 0, 8)))
	*J(p.Add(a, k[45])) = ci + H
	cj = *J(p.Add(a, base.MemoryEA(m, 18699840, 8, 8)))
	ck = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, k[46])) = cj + ck
	cl = *J(p.Add(a, base.MemoryEA(m, 18699840, 16, 8)))
	aH = *J(p.Add(a, v(u(c))+16))
	if v(cl) <= v(aH) {
		goto P
	}
	*J(p.Add(a, k[47])) = aH
P:
	cm = *J(p.Add(a, base.MemoryEA(m, 18699840, 24, 8)))
	aI = *J(p.Add(a, v(u(c))+24))
	if v(aI) <= v(cm) {
		goto Q
	}
	*J(p.Add(a, k[48])) = aI
Q:
	cn = *J(p.Add(a, v(u(c))+32))
	K = cn
O:
	if K == 0 {
		goto j
	}
	co = *J(p.Add(a, base.MemoryEA(m, 18699840, 32, 8)))
	*J(p.Add(a, k[49])) = co + K
	cp = *J(p.Add(a, base.MemoryEA(m, 18699840, 40, 8)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, k[50])) = cp + cq
	cr = *J(p.Add(a, base.MemoryEA(m, 18699840, 48, 8)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(cr) <= v(aJ) {
		goto R
	}
	*J(p.Add(a, k[51])) = aJ
R:
	cs = *J(p.Add(a, base.MemoryEA(m, 18699840, 56, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(aK) <= v(cs) {
		goto j
	}
	*J(p.Add(a, k[52])) = aK
j:
	ct = *J(p.Add(a, base.MemoryEA(m, 18699840, 64, 8)))
	V = c + 64
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, k[53])) = ct + cu
	cv = *J(p.Add(a, base.MemoryEA(m, 18699840, 72, 8)))
	W = c + 72
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, k[54])) = cv + cw
	cx = *J(p.Add(a, base.MemoryEA(m, 18699840, 80, 8)))
	X = c + 80
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, k[55])) = cx + cy
	aL = -1
	*J(p.Add(a, v(u(c))+16)) = aL
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = z
	*J(p.Add(a, u(c))) = z
	*J(p.Add(a, v(u(c))+24)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	*J(p.Add(a, u(V))) = z
	*J(p.Add(a, u(W))) = z
	*J(p.Add(a, u(X))) = z
	*J(p.Add(a, v(u(c))+48)) = aL
N:
	goto a
	goto a
}
func Fn63012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, e, z, A, C, f, D, n, E, F, G, K, L, N i
	var O, P, Q, R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, g, aJ i
	var aK, o, q, r, aL, aM, aN, aO, aP, aQ, aR, aS, s i
	var aT, aU, t, w, x, aV, aW, aX, aY, y, aZ, d, a0, a1 j
	_, _, _, _, _, _, _, _, _, _, _ = G, O, S, Z, ae, ai, am, aq, av, aA, aE
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l == k {
		goto e
	}
	c = l
	e = l3 + 4
f:
	if l4 == 0 {
		goto g
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	n = z
h:
	switch n & 65535 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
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
	default:
	}
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s != 0 {
		c = s
		e = e + 4
		goto f
	}
e:
	return 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(u(f)>>3))), 0, 1))))
	if i(u(D)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	n = f
	goto h
c:
	o = 0
	q = *I(p.Add(a, v(u(c))+12))
	if q == o {
		goto u
	}
	r = q + o
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aN = aL | aM
	*B(p.Add(a, u(r))) = b(aN)
v:
	goto a
t:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if aZ == 0 {
		goto c
	}
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aG + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	case 7:
		goto A
	}
d:
	goto a
s:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if y == 0 {
		goto c
	}
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, j, i) i)(m, c, y, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
r:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if ax != 1 {
		goto c
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, j, i) i)(m, c, aY, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
q:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if as != 1 {
		goto c
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 4)))
	av = m.T0[au].(func(*base.Module, i, j, i) i)(m, c, aX, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
p:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if aV == 0 {
		goto c
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	aq = m.T0[ap].(func(*base.Module, i, j, i) i)(m, c, aW, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
o:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if x == 0 {
		goto c
	}
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, j, i) i)(m, c, x, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
n:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if w == 0 {
		goto c
	}
	ag = *I(p.Add(a, u(c)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, j, i) i)(m, c, w, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, c, l0+96, ab, 16044356)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, c, V, W, 16044356)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
k:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if t == 0 {
		goto c
	}
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i, j, i) i)(m, c, t+-1, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
j:
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, c, aU, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
i:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	G = m.T0[F].(func(*base.Module, i, j, i) i)(m, c, aT, 1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto a
	}
b:
	return 0
A:
	aK = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = d
	goto d
z:
	aJ = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = u(d)
	goto d
y:
	g = *I(p.Add(a, v(u(c))+4))
	a0 = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(a0)
	a1 = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(a1)
	*B(p.Add(a, u(g))) = b(d)
	goto d
x:
	aI = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 2))) = h(d)
	goto d
w:
	aH = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))) = b(d)
	goto d
u:
	aO = i(*B(p.Add(a, v(u(c))+16)))
	if aO != 1 {
		goto B
	}
	aP = 1
	*B(p.Add(a, v(u(c))+17)) = b(aP)
	aQ = m.G1
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+384)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = aS
B:
	goto v
}
func Fn63751(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, t, S, w, T, e, x, c, V, y, f, W, z, X, Y i
	var h, Z, aa, A, C, ab, ac, n, ad, l, D, ae, af, ag, ah, ai i
	var aj, d, q, ak, E, al, r, F, am, G, H, J, s, K, an, g i
	var L, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, N, az, aA, o i
	var O, aB, aC, P, aD, Q, aE, aF i
	var aG j
	_, _, _, _, _, _ = Y, au, aw, az, aD, aE
	R = m.G0
	b = R - 32
	m.G0 = b
	t = Fn63744(m, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3640, 4)))
	*I(p.Add(a, v(u(l0))+3632)) = w
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3644, 4)))
	e = w
	x = T
g:
	*I(p.Add(a, v(u(l0))+3636)) = x
	if u(e) <= 255 {
		goto h
	}
	Q = 137
i:
	aE = Fn28279(m, t)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		m.G0 = b + 32
		return Q
	}
b:
	return 0
f:
	*I(p.Add(a, v(u(l0))+3644)) = P
	aD = Fn9550(m, f)
	a = m.M
	Q = 0
	goto i
j:
	aB = *I(p.Add(a, v(u(l0))+3632))
	*I(p.Add(a, v(u(l0))+3640)) = aB
	aC = *I(p.Add(a, v(u(l0))+3636))
	P = aC + 1
	goto f
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 18381868, 4)))
	if c == 0 {
		o = e
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1710, 1))))
	if V == 0 {
		o = e
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 7988, 4)))
	if y == 0 {
		o = e
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 374
	*I(p.Add(a, v(u(b))+4)) = 508796
	f = y + 1140
	*I(p.Add(a, u(b))) = f
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if W&15 != 0 {
		goto k
	}
	z = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if X == z {
		goto l
	}
k:
	Y = Fn9547(m, f, 0)
	a = m.M
l:
	h = *I(p.Add(a, v(u(c))+v(k[56])))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8412, 1))))
	if Z != 1 {
		goto m
	}
	aa = *I(p.Add(a, v(u(h))+v(k[57])))
	A = *I(p.Add(a, v(u(h))+v(k[58])))
	if A < 0 {
		goto n
	}
	C = A
o:
	n = C
p:
	ad = *I(p.Add(a, v(u(l0))+3636))
	l = ad
q:
	if u(n+1) <= u(l) {
		goto r
	}
	if l != 0 {
		goto s
	}
	if n != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3648, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, D, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if ag == 0 {
		goto a
	}
	Fn63745(m, l0, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(l0))+3632))
	*I(p.Add(a, v(u(l0))+3640)) = aj + 1
	P = 0
	goto f
c:
	O = o + 1
	*I(p.Add(a, v(u(l0))+3632)) = O
	e = O
	x = 0
	goto g
m:
	ab = *I(p.Add(a, v(u(h))+v(k[59])))
	ac = *I(p.Add(a, v(u(h))+v(k[60])))
	n = (ab - ac) >> 2
	goto p
n:
	C = aa
	goto o
r:
	az = Fn9550(m, f)
	a = m.M
	aA = *I(p.Add(a, v(u(l0))+3632))
	o = aA
	goto c
a:
	ay = *I(p.Add(a, v(u(l0))+3636))
	N = ay + 1
	*I(p.Add(a, v(u(l0))+3636)) = N
	l = N
	goto q
d:
	at = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn12971(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = Fn28279(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
s:
	if u(n) < u(l) {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+v(k[56])))
	q = l + -1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8412, 1))))
	if ak != 1 {
		goto t
	}
	E = 0
	al = *I(p.Add(a, v(u(d))+v(k[57])))
	r = *I(p.Add(a, v(u(d))+v(k[58])))
	if r < E {
		goto u
	}
	F = r
v:
	if u(F) <= u(q) {
		g = E
		goto e
	}
	am = *I(p.Add(a, v(u(d))+v(k[61])))
	if r < 0 {
		goto w
	}
	G = d + 8272
x:
	K = G
y:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K+q<<2)), 0, 4)))
	g = an
e:
	if g == 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3648, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, L, c, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq == 0 {
		goto a
	}
	Fn63746(m, l0, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	goto j
t:
	H = 0
	J = *I(p.Add(a, v(u(d))+v(k[59])))
	s = *I(p.Add(a, v(u(d))+v(k[60])))
	if J == s {
		g = H
		goto e
	}
	if u((J-s)>>2) <= u(q) {
		g = H
		goto e
	}
	K = s
	goto y
u:
	F = al
	goto v
w:
	G = am
	goto x
}
func Fn64673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c9, c, x, da, bA, db, ad, bB, bC, ae, dc, af, bD, bE, ag, dd i
	var ah, bF, bG, bH, ai, de, bI, y, d, e, df, aL, bb, dg, bJ, bK i
	var bL, bc, bd, aM, P, Q, aN, bM, dh, bN, z, L, aj, bO, di, dj i
	var N, ak, be, aO, bP, bQ, dk, bR, bS, bT, bU, bf, bV, bW, bX, bY i
	var dl, bZ, bg, b0, A, b1, dm, al, b2, b3, am, dn, an, b4, b5, ao i
	var do, ap, b6, b7, aq, dp, b8, C, f, g, dq, aP, bh, dr, b9, ca i
	var cb, bi, bj, aQ, R, T, aR, cc, ds, cd, t, U, D, ce, dt, ar i
	var cf, cg, as, du, at, ch, ci, au, dv, av, cj, ck, aw, dw, cl, E i
	var h, k, dx, aS, bk, dy, cm, cn, co, bl, bm, aT, V, W, aU, cp i
	var dz, cq, s, aV, bn, aW, dA, dB, dC, dD, cr, bo, O, F, cs, dE i
	var ax, ct, cu, ay, dF, az, cv, cw, aA, dG, aB, cx, cy, aC, dH, cz i
	var G, l, n, dI, aX, bp, dJ, cA, cB, cC, bq, br, aY, X, Y, aZ i
	var cD, dK, cE, w, a0, cF, cG, bs, Z, bt, aD, cH, cI, cJ, cK, a1 i
	var a2, cL, cM, dL, cN, bu, dM, bv, aa, H, dN, aE, cO, cP, aF, dO i
	var aG, cQ, cR, aH, dP, aI, cS, cT, aJ, dQ, cU, K, o, q, dR, a3 i
	var bw, dS, cV, cW, cX, bx, by, a4, ab, ac, a5, cY, dT, cZ, a6, a7 i
	var c0, a8, dU, bz, a9, c1, aK, dV, c2, c3, c4, ba, dW, dX, dY, r i
	var c5, c6, c7, c8 i
	var dZ j
	_, _, _ = dM, dV, dW
	c9 = m.G0
	c = c9 - 8320
	m.G0 = c
	base.MemoryFill(m, c+24, i(0), i(40))
	x = -32
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if da != 50 {
		r = x
		goto a
	}
	bA = 0
	if l0&3 == bA {
		goto s
	}
	if l1 == 0 {
		goto s
	}
	db = i(*B(p.Add(a, u(l0))))
	if db != 32 {
		goto F
	}
	P = l0
	Q = l1
g:
	aN = P
	bM = Q
G:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if dh != 32 {
		goto H
	}
	z = aN
I:
	if z != 0 {
		goto J
	}
	L = -1
K:
	if L < 1 {
		r = x
		goto a
	}
	if 32 < u(L) {
		goto l
	}
	aj = l0 + l1
	if L == 0 {
		goto L
	}
	base.MemoryCopy(m, c+8272, l0, L)
L:
	bO = c + 8272
	di = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bO+L)), 0, 1))) = b(di)
	dZ = Fn64578(m, bO, L)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = dZ
	N = z + 1
	ak = N
t:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	aO = ak + 1
	bP = be & 255
	if bP == 32 {
		ak = aO
		goto t
	}
	if 4294967290 < u(be+-14) {
		ak = aO
		goto t
	}
	switch bP + -43 {
	case 0:
		bQ = 1
		goto u
	default:
	case 2:
		goto N
	}
	bR = be
	bS = ak + 0
	bT = 1
O:
	bU = bR + -48
	if 9 < u(bU) {
		bg = 0
		goto P
	}
	bf = bS + 1
	bV = bU
	bW = 0
Q:
	bX = 10
	bY = bW*bX - bV
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	bZ = dl + -48
	if u(bZ) < u(bX) {
		bf = bf + 1
		bV = bZ
		bW = bY
		goto Q
	}
	bg = bY
P:
	if bT != 0 {
		goto R
	}
	b0 = bg
S:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.I64_extend_i32_s(b0)
	A = aj - N
	b1 = 0
	if N&3 == b1 {
		goto v
	}
	if A == 0 {
		goto v
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if dm != 32 {
		goto T
	}
	R = N
	T = A
h:
	aR = R
	cc = T
U:
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if ds != 32 {
		goto V
	}
	t = aR
W:
	if t == 0 {
		r = x
		goto a
	}
	if t-N < 1 {
		r = x
		goto a
	}
	U = t + 1
	D = aj - U
	ce = 0
	if U&3 == ce {
		goto w
	}
	if D == 0 {
		goto w
	}
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if dt != 32 {
		goto X
	}
	V = U
	W = D
i:
	aU = V
	cp = W
Y:
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if dz != 32 {
		goto Z
	}
	s = aU
aa:
	if s != 0 {
		goto ab
	}
	aV = -1
ac:
	if aV < 1 {
		r = x
		goto a
	}
	if u(aV+-17) < 4294967282 {
		goto l
	}
	bn = aV + -2
	if bn == 0 {
		goto ad
	}
	base.MemoryCopy(m, c+8256, t+2, bn)
ad:
	aW = c + 8256
	dA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW+bn)), 0, 1))) = b(dA)
	dB = Fn9467(m, aW, 865711)
	a = m.M
	if dB != 0 {
		goto ae
	}
	bo = 0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = bo
	O = s + 1
	F = aj - O
	cs = 0
	if O&3 == cs {
		goto y
	}
	if F == 0 {
		goto y
	}
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if dE != 32 {
		goto af
	}
	X = O
	Y = F
j:
	aZ = X
	cD = Y
ag:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if dK != 32 {
		goto ah
	}
	w = aZ
ai:
	if w != 0 {
		goto aj
	}
	a0 = -1
ak:
	if a0 < 4 {
		r = x
		goto a
	}
	cF = 1409257
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if cG != 0 {
		goto al
	}
	cL = cF
	cM = 0
am:
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))))
	if cM-dL != 0 {
		r = x
		goto a
	}
	if 11 < u(a0) {
		goto l
	}
	cN = c + 28
	bu = a0 + -2
	dM = Fn9466(m, cN, s+2, bu)
	a = m.M
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cN+bu)), 0, 1))) = b(bv)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = bu
	aa = w + 1
	H = aj - aa
	if aa&3 == bv {
		goto z
	}
	if H == 0 {
		goto z
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if dN != 32 {
		goto an
	}
	ab = aa
	ac = H
k:
	a5 = ab
	cY = ac
ao:
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if dT != 32 {
		goto ap
	}
	a6 = a5
aq:
	if a6 != 0 {
		goto ar
	}
	a7 = -1
as:
	if a7 < 1 {
		r = x
		goto a
	}
	if 8 < u(a7) {
		r = -31
		goto a
	}
	c0 = c + 44
	a8 = a7 + -2
	if a8 == 0 {
		goto at
	}
	base.MemoryCopy(m, c0, w+2, a8)
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = a8
	dU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c0+a8)), 0, 1))) = b(dU)
	bz = c + 64
	a9 = 1
	c1 = a6 + a9
	aK = aj - c1
	dV = base.B2i32(aK < a9)
	if aK < a9 {
		goto au
	}
	c2 = c1
av:
	c3 = 8191
	if u(aK) < u(c3) {
		goto aw
	}
	c4 = c3
ax:
	if aK < a9 {
		goto ay
	}
	ba = c4
az:
	dW = Fn9466(m, bz, c2, ba)
	a = m.M
	dX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bz+ba)), 0, 1))) = b(dX)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = ba
	dY = Fn64667(m, c+8, bz)
	a = m.M
	r = dY
a:
	m.G0 = c + 8320
	return r
m:
	z = 0
	goto I
b:
	if y == 0 {
		goto m
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if df == 32 {
		bd = d
		aM = e
		goto A
	}
	if u(e) < 4 {
		bd = d
		aM = e
		goto A
	}
	aL = d
	bb = e
aA:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	bJ = dg ^ 538976288
	bK = -2139062144
	if (16843008-bJ|bJ)&bK != bK {
		P = aL
		Q = bb
		goto g
	}
	bL = aL + 4
	bc = bb + -4
	if 3 < u(bc) {
		aL = bL
		bb = bc
		goto aA
	}
	bd = bL
	aM = bc
A:
	if aM == 0 {
		goto m
	}
	P = bd
	Q = aM
	goto g
s:
	y = base.B2i32(l1 != bA)
	d = l0
	e = l1
	goto b
F:
	ad = l1 + -1
	bB = 0
	bC = base.B2i32(ad != bB)
	ae = l0 + 1
	if ae&3 == bB {
		y = bC
		d = ae
		e = ad
		goto b
	}
	if ad == 0 {
		y = bC
		d = ae
		e = ad
		goto b
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if dc == 32 {
		P = ae
		Q = ad
		goto g
	}
	af = l1 + -2
	bD = 0
	bE = base.B2i32(af != bD)
	ag = l0 + 2
	if ag&3 == bD {
		y = bE
		d = ag
		e = af
		goto b
	}
	if af == 0 {
		y = bE
		d = ag
		e = af
		goto b
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if dd == 32 {
		P = ag
		Q = af
		goto g
	}
	ah = l1 + -3
	bF = 0
	bG = base.B2i32(ah != bF)
	bH = 3
	ai = l0 + bH
	if ai&bH == bF {
		y = bG
		d = ai
		e = ah
		goto b
	}
	if ah == 0 {
		y = bG
		d = ai
		e = ah
		goto b
	}
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if de == 32 {
		P = ai
		Q = ah
		goto g
	}
	bI = l1 + -4
	y = base.B2i32(bI != 0)
	d = l0 + 4
	e = bI
	goto b
H:
	bN = bM + -1
	if bN != 0 {
		aN = aN + 1
		bM = bN
		goto G
	}
	goto m
J:
	L = z - l0
	goto K
l:
	r = -31
	goto a
M:
	return 0
u:
	dk = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	bR = dk
	bS = aO
	bT = bQ
	goto O
N:
	bQ = 0
	goto u
R:
	b0 = 0 - bg
	goto S
n:
	t = 0
	goto W
c:
	if C == 0 {
		goto n
	}
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if dq == 32 {
		bj = f
		aQ = g
		goto B
	}
	if u(g) < 4 {
		bj = f
		aQ = g
		goto B
	}
	aP = f
	bh = g
aB:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	b9 = dr ^ 538976288
	ca = -2139062144
	if (16843008-b9|b9)&ca != ca {
		R = aP
		T = bh
		goto h
	}
	cb = aP + 4
	bi = bh + -4
	if 3 < u(bi) {
		aP = cb
		bh = bi
		goto aB
	}
	bj = cb
	aQ = bi
B:
	if aQ == 0 {
		goto n
	}
	R = bj
	T = aQ
	goto h
v:
	C = base.B2i32(A != b1)
	f = N
	g = A
	goto c
T:
	al = A + -1
	b2 = 0
	b3 = base.B2i32(al != b2)
	am = z + 2
	if am&3 == b2 {
		C = b3
		f = am
		g = al
		goto c
	}
	if al == 0 {
		C = b3
		f = am
		g = al
		goto c
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if dn == 32 {
		R = am
		T = al
		goto h
	}
	an = A + -2
	b4 = 0
	b5 = base.B2i32(an != b4)
	c5 = 3
	ao = z + c5
	if ao&c5 == b4 {
		C = b5
		f = ao
		g = an
		goto c
	}
	if an == 0 {
		C = b5
		f = ao
		g = an
		goto c
	}
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if do == 32 {
		R = ao
		T = an
		goto h
	}
	ap = A + -3
	b6 = 0
	b7 = base.B2i32(ap != b6)
	aq = z + 4
	if aq&3 == b6 {
		C = b7
		f = aq
		g = ap
		goto c
	}
	if ap == 0 {
		C = b7
		f = aq
		g = ap
		goto c
	}
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if dp == 32 {
		R = aq
		T = ap
		goto h
	}
	b8 = A + -4
	C = base.B2i32(b8 != 0)
	f = z + 5
	g = b8
	goto c
V:
	cd = cc + -1
	if cd != 0 {
		aR = aR + 1
		cc = cd
		goto U
	}
	goto n
o:
	s = 0
	goto aa
d:
	if E == 0 {
		goto o
	}
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if dx == 32 {
		bm = h
		aT = k
		goto C
	}
	if u(k) < 4 {
		bm = h
		aT = k
		goto C
	}
	aS = h
	bk = k
aC:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cm = dy ^ 538976288
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		V = aS
		W = bk
		goto i
	}
	co = aS + 4
	bl = bk + -4
	if 3 < u(bl) {
		aS = co
		bk = bl
		goto aC
	}
	bm = co
	aT = bl
C:
	if aT == 0 {
		goto o
	}
	V = bm
	W = aT
	goto i
w:
	E = base.B2i32(D != ce)
	h = U
	k = D
	goto d
X:
	ar = D + -1
	cf = 0
	cg = base.B2i32(ar != cf)
	as = t + 2
	if as&3 == cf {
		E = cg
		h = as
		k = ar
		goto d
	}
	if ar == 0 {
		E = cg
		h = as
		k = ar
		goto d
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if du == 32 {
		V = as
		W = ar
		goto i
	}
	at = D + -2
	ch = 0
	ci = base.B2i32(at != ch)
	c6 = 3
	au = t + c6
	if au&c6 == ch {
		E = ci
		h = au
		k = at
		goto d
	}
	if at == 0 {
		E = ci
		h = au
		k = at
		goto d
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if dv == 32 {
		V = au
		W = at
		goto i
	}
	av = D + -3
	cj = 0
	ck = base.B2i32(av != cj)
	aw = t + 4
	if aw&3 == cj {
		E = ck
		h = aw
		k = av
		goto d
	}
	if av == 0 {
		E = ck
		h = aw
		k = av
		goto d
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if dw == 32 {
		V = aw
		W = av
		goto i
	}
	cl = D + -4
	E = base.B2i32(cl != 0)
	h = t + 5
	k = cl
	goto d
Z:
	cq = cp + -1
	if cq != 0 {
		aU = aU + 1
		cp = cq
		goto Y
	}
	goto o
ab:
	aV = s - U
	goto ac
ae:
	dC = Fn9467(m, aW, 900639)
	a = m.M
	if dC == 0 {
		bo = 2
		goto x
	}
	dD = Fn9467(m, aW, 914315)
	a = m.M
	if dD != 0 {
		goto aD
	}
	cr = 3
aE:
	bo = cr
	goto x
aD:
	cr = 1
	goto aE
p:
	w = 0
	goto ai
e:
	if G == 0 {
		goto p
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if dI == 32 {
		br = l
		aY = n
		goto D
	}
	if u(n) < 4 {
		br = l
		aY = n
		goto D
	}
	aX = l
	bp = n
aF:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cA = dJ ^ 538976288
	cB = -2139062144
	if (16843008-cA|cA)&cB != cB {
		X = aX
		Y = bp
		goto j
	}
	cC = aX + 4
	bq = bp + -4
	if 3 < u(bq) {
		aX = cC
		bp = bq
		goto aF
	}
	br = cC
	aY = bq
D:
	if aY == 0 {
		goto p
	}
	X = br
	Y = aY
	goto j
y:
	G = base.B2i32(F != cs)
	l = O
	n = F
	goto e
af:
	ax = F + -1
	ct = 0
	cu = base.B2i32(ax != ct)
	ay = s + 2
	if ay&3 == ct {
		G = cu
		l = ay
		n = ax
		goto e
	}
	if ax == 0 {
		G = cu
		l = ay
		n = ax
		goto e
	}
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if dF == 32 {
		X = ay
		Y = ax
		goto j
	}
	az = F + -2
	cv = 0
	cw = base.B2i32(az != cv)
	c7 = 3
	aA = s + c7
	if aA&c7 == cv {
		G = cw
		l = aA
		n = az
		goto e
	}
	if az == 0 {
		G = cw
		l = aA
		n = az
		goto e
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if dG == 32 {
		X = aA
		Y = az
		goto j
	}
	aB = F + -3
	cx = 0
	cy = base.B2i32(aB != cx)
	aC = s + 4
	if aC&3 == cx {
		G = cy
		l = aC
		n = aB
		goto e
	}
	if aB == 0 {
		G = cy
		l = aC
		n = aB
		goto e
	}
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if dH == 32 {
		X = aC
		Y = aB
		goto j
	}
	cz = F + -4
	G = base.B2i32(cz != 0)
	l = s + 5
	n = cz
	goto e
ah:
	cE = cD + -1
	if cE != 0 {
		aZ = aZ + 1
		cD = cE
		goto ag
	}
	goto p
aj:
	a0 = w - O
	goto ak
al:
	bs = s + 2
	Z = cF
	bt = 3
	aD = cG
aG:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aD&255 != cH {
		a1 = Z
		a2 = aD
		goto q
	}
	if cH == 0 {
		a1 = Z
		a2 = aD
		goto q
	}
	if bt == 0 {
		a1 = Z
		a2 = aD
		goto q
	}
	cI = 1
	cJ = Z + cI
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	if cK != 0 {
		bs = bs + cI
		Z = cJ
		bt = bt + -1
		aD = cK
		goto aG
	}
	a1 = cJ
	a2 = 0
q:
	cL = a1
	cM = a2 & 255
	goto am
r:
	a6 = 0
	goto aq
f:
	if K == 0 {
		goto r
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if dR == 32 {
		by = o
		a4 = q
		goto E
	}
	if u(q) < 4 {
		by = o
		a4 = q
		goto E
	}
	a3 = o
	bw = q
aH:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cV = dS ^ 538976288
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		ab = a3
		ac = bw
		goto k
	}
	cX = a3 + 4
	bx = bw + -4
	if 3 < u(bx) {
		a3 = cX
		bw = bx
		goto aH
	}
	by = cX
	a4 = bx
E:
	if a4 == 0 {
		goto r
	}
	ab = by
	ac = a4
	goto k
z:
	K = base.B2i32(H != bv)
	o = aa
	q = H
	goto f
an:
	aE = H + -1
	cO = 0
	cP = base.B2i32(aE != cO)
	aF = w + 2
	if aF&3 == cO {
		K = cP
		o = aF
		q = aE
		goto f
	}
	if aE == 0 {
		K = cP
		o = aF
		q = aE
		goto f
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if dO == 32 {
		ab = aF
		ac = aE
		goto k
	}
	aG = H + -2
	cQ = 0
	cR = base.B2i32(aG != cQ)
	c8 = 3
	aH = w + c8
	if aH&c8 == cQ {
		K = cR
		o = aH
		q = aG
		goto f
	}
	if aG == 0 {
		K = cR
		o = aH
		q = aG
		goto f
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if dP == 32 {
		ab = aH
		ac = aG
		goto k
	}
	aI = H + -3
	cS = 0
	cT = base.B2i32(aI != cS)
	aJ = w + 4
	if aJ&3 == cS {
		K = cT
		o = aJ
		q = aI
		goto f
	}
	if aI == 0 {
		K = cT
		o = aJ
		q = aI
		goto f
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if dQ == 32 {
		ab = aJ
		ac = aI
		goto k
	}
	cU = H + -4
	K = base.B2i32(cU != 0)
	o = w + 5
	q = cU
	goto f
ap:
	cZ = cY + -1
	if cZ != 0 {
		a5 = a5 + 1
		cY = cZ
		goto ao
	}
	goto r
ar:
	a7 = a6 - aa
	goto as
au:
	c2 = 1282641
	goto av
aw:
	c4 = aK
	goto ax
ay:
	ba = 180
	goto az
}
func Fn64760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, V, d, W, X, g, f, Y, Z, aa, y, z, ab, A, n, ac i
	var C, ad, ae, q, af, ag, ah, D, ai, aj, ak, al, am, an, E, e i
	var ao, l, ap, r, c, aq, ar, as, F, at, au, s, av, G, aw, ax i
	var ay, az, K, L, aA, aB, t, N, aC, O, o, aD, P, aE, aF, w i
	var aG, aH, aI, Q, aJ, aK, x i
	var aL, aM, R, S j
	_, _, _, _, _, _, _ = ae, ag, ai, ak, aF, aH, aJ
	T = l1
	V = m.G0
	d = V - 544
	m.G0 = d
	W = Fn24124(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	if l2 != 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5296, 4)))
	if Y == 0 {
		goto e
	}
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if Z != 3 {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	A = aa
g:
	n = l0 + 3128
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ac&15 != 0 {
		goto h
	}
	C = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if ad == C {
		goto i
	}
h:
	ae = Fn9547(m, n, 0)
	a = m.M
i:
	q = *I(p.Add(a, v(u(l0))+v(k[62])))
	if q == 0 {
		goto j
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(l0))+v(k[63]))) = D
	*I(p.Add(a, v(u(l0))+v(k[62]))) = D
j:
	ai = Fn9550(m, n)
	a = m.M
	x = A
b:
	m.G0 = d + 544
	return x
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(T)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if aj == 3 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 4))) = 1815
	ak = 0
	aL = *J(p.Add(a, base.MemoryEA(m, 0, 213935, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, 0, 213941, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 8))) = aM
	r = 18
	c = g
c:
	aq = 0
	*B(p.Add(a, v(u(l0))+v(k[64]))) = b(aq)
	ar = *I(p.Add(a, v(u(l0))+1024))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 1096, 4)))
	if as != 2 {
		goto m
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = F
	at = *I(p.Add(a, v(u(c))+632))
	au = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = F + at + au
m:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = s
	*I(p.Add(a, v(u(c))+44)) = s
	*I(p.Add(a, v(u(c))+52)) = s
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	*J(p.Add(a, v(u(f))+v(k[65]))) = 0
	av = *I(p.Add(a, v(u(f))+v(k[66])))
	*I(p.Add(a, v(u(f))+v(k[67]))) = av
	G = f + 5216
	aw = Fn28736(m, G, d+16, r)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto n
	}
	ay = Fn28733(m, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = 0
	if ay == K {
		x = K
		goto b
	}
n:
	L = *I(p.Add(a, v(u(f))+v(k[68])))
	if L == 0 {
		goto o
	}
	aA = *I(p.Add(a, v(u(l0))+v(k[69])))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 72, 4)))
	if aB == 3 {
		O = L
		goto p
	}
o:
	t = 1156
	*I(p.Add(a, v(u(f))+v(k[68]))) = t
	N = 0
	Fn52178(m, t, N, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = t
p:
	o = l0 + 3128
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aD&15 != 0 {
		goto q
	}
	P = 0
	aE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aE == P {
		goto r
	}
q:
	aF = Fn9547(m, o, 0)
	a = m.M
r:
	w = *I(p.Add(a, v(u(l0))+v(k[62])))
	if w == 0 {
		goto s
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+v(k[63]))) = Q
	*I(p.Add(a, v(u(l0))+v(k[62]))) = Q
s:
	aJ = Fn9550(m, o)
	a = m.M
	x = O
	goto b
f:
	y = 1160
	z = 0
	Fn52178(m, y, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = y
	goto g
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 4))) = al
	*I(p.Add(a, u(d))) = g + 76
	am = Fn9423(m, d+16|5, 512, 202486, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = am + 5
	e = *I(p.Add(a, v(u(l0))+v(k[69])))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if ao != 3 {
		r = E
		c = e
		goto c
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = R
	l = 0
	*B(p.Add(a, v(u(e))+76)) = b(l)
	*H(p.Add(a, v(u(e))+68)) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = l
	*I(p.Add(a, v(u(e))+600)) = l
	*I(p.Add(a, v(u(e))+588)) = l
	*I(p.Add(a, v(u(e))+72)) = l
	ap = *I(p.Add(a, v(u(l0))+v(k[69])))
	r = E
	c = ap
	goto c
k:
	return 0
}
func Fn65296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, g, e, l, h, n, o, q, r, s, d, a, y, z, A, C i
	var D, E, t, w, x, c, f i
	if !(u(l2) < u(l3)) {
		return -101
	}
	j = i(*S(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 1))))
	g = j & 255
	e = 0
	if !(j < e) {
		*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
		return 1
	}
	if g == 128 {
		f = e
		goto b
	}
	if g == 255 {
		f = e
		goto b
	}
	l = l2 + 2
	if u(l) <= u(l3) {
		goto c
	}
	return -102
b:
	return f
c:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 1, 1))))
	n = base.I32_extend8_s(h)
	if n < -1 {
		goto d
	}
	if u((h+-127)&255) < 193 {
		goto e
	}
d:
	o = i(*H(p.Add(b, base.MemoryEA(m, v(u((g*192+h)<<1+i(k[70]))), 0, 2))))
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if o != 0 {
		goto f
	}
	q = 0
g:
	return q
e:
	if 9 < u((n+-48)&255) {
		f = e
		goto b
	}
	if u(l2+4) <= u(l3) {
		goto h
	}
	return -104
f:
	q = 2
	goto g
h:
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 1))))
	if u((r+1)&255) < 130 {
		f = e
		goto b
	}
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 3, 1))))
	if 9 < u((s+-48)&255) {
		f = e
		goto b
	}
	d = g*12600 + h*1260 + r*10 + s
	a = d + -1687218
	if 819 < u(a) {
		goto i
	}
	y = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1)), 12826944, 2))))
	c = y
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	f = 4
	goto b
i:
	if !(7456 < u(a)) {
		c = d + -1686932
		goto a
	}
	if !(9218 < u(a)) {
		z = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1+i(k[71]))), 0, 2))))
		c = z
		goto a
	}
	if !(11328 < u(a)) {
		c = d + -1686642
		goto a
	}
	if !(19042 < u(a)) {
		A = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1+i(k[72]))), 0, 2))))
		c = A
		goto a
	}
	if !(33468 < u(a)) {
		c = d + -1665391
		goto a
	}
	if !(33549 < u(a)) {
		C = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1+i(k[73]))), 0, 2))))
		c = C
		goto a
	}
	if !(37844 < u(a)) {
		c = d + -1661275
		goto a
	}
	if !(38077 < u(a)) {
		D = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1+i(k[74]))), 0, 2))))
		c = D
		goto a
	}
	if !(39107 < u(a)) {
		c = d + -1661254
		goto a
	}
	if !(39419 < u(a)) {
		E = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1+i(k[75]))), 0, 2))))
		c = E
		goto a
	}
	if !(1048575 < u(d+-1876218)) {
		c = d + -1810682
		goto a
	}
	t = 63
	if u(d+-2924794) < 350024 {
		goto j
	}
	w = 0
k:
	if u(a) < 189000 {
		goto l
	}
	x = w
m:
	c = x
	goto a
j:
	w = t
	goto k
l:
	x = t
	goto m
}
func Fn65504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var U, b, l, V, W, x, X, d, F, e, y, Y, Z, z, aa, n i
	var A, ab, ac, B, ad, G, H, o, g, h, J, f, K, q, ae, af i
	var C, ag, L, N, O, P, D, Q, r, E i
	var R, s, c, t, S, w, T, k j
	U = m.G0
	b = U - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	l = l1 + l2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	x = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x < 1 {
		L = l1
		N = x
		goto d
	}
	d = l1
	F = x
	e = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	switch y + -43 {
	case 0:
		n = e
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if y == 9 {
		n = e
		goto b
	}
	if y == 32 {
		n = e
		goto b
	}
i:
	R = base.I64_extend_i32_u(l3)
	s = base.I64_div_u_s(j(-1), R)
	Y = *I(p.Add(a, v(u(l0))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	z = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, d, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 1 <= z {
		goto k
	}
	P = z
	D = d
	S = 0
	Q = 0
l:
	if P == 0 {
		goto m
	}
	r = D
	w = S
	E = Q
e:
	if l4 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = r
n:
	if r != d {
		goto o
	}
	*I(p.Add(a, u(l5))) = 18
	k = 0
c:
	m.G0 = b + 16
	return k
o:
	if E == 0 {
		goto p
	}
	*I(p.Add(a, u(l5))) = 68
	k = -1
	goto c
m:
	if l4 == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = D
q:
	*I(p.Add(a, u(l5))) = 25
	k = 0
	goto c
d:
	if l4 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = L
r:
	if N != 0 {
		goto s
	}
	O = 25
t:
	*I(p.Add(a, u(l5))) = O
	k = 0
	goto c
a:
	return 0
k:
	G = z
	H = d
	c = 0
	o = 0
u:
	g = H + G
	h = *I(p.Add(a, v(u(b))+12))
	J = h + -48
	if u(J) < 10 {
		f = J
		goto f
	}
	if 25 < u(h+-65) {
		goto v
	}
	f = h + -55
f:
	*I(p.Add(a, v(u(b))+12)) = f
	if l3 <= f {
		r = g
		w = c
		E = o
		goto e
	}
	K = 1
	if v(c) <= v(s) {
		goto w
	}
	t = c
	q = K
g:
	ae = *I(p.Add(a, v(u(l0))+108))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	C = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, g, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if C <= 0 {
		P = C
		D = g
		S = t
		Q = q
		goto l
	}
	G = C
	H = g
	c = t
	o = q
	goto u
b:
	A = d + F
	ab = *I(p.Add(a, v(u(l0))+108))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	B = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, A, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < B {
		d = A
		F = B
		e = n
		goto h
	}
	L = A
	N = B
	goto d
j:
	n = base.B2i32(e == 0)
	goto b
v:
	if 25 < u(h+-97) {
		r = g
		w = c
		E = o
		goto e
	}
	f = h + -87
	goto f
w:
	if c != s {
		goto x
	}
	if u(base.I32_wrap_i64(s*R)^-1) < u(f) {
		t = s
		q = K
		goto g
	}
x:
	t = c*base.I64_extend_i32_s(l3) + base.I64_extend_i32_u(f)
	q = o
	goto g
s:
	O = 18
	goto t
p:
	if e != 0 {
		goto y
	}
	T = w
z:
	k = T
	goto c
y:
	T = 0 - w
	goto z
}
func Fn65840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, A, C, D, E, q, ag, F, G, ah, r, s, J, ai, K i
	var aj, t, L, ak, N, c, O, al, P, am, an, Q, R, S, T, U i
	var d, e, V, w, ao, ap, W, X, o, Y, x, Z, aa, ab, f, k i
	var aq, ar, ac, g, y, as, at, ad, h, l, ae, af, z i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	C = i(1) << (uint(A) % 32)
	D = b - C
	if u(b) < u(D) {
		goto f
	}
	E = D
g:
	q = *I(p.Add(a, v(u(l0))+16))
	ag = *I(p.Add(a, v(u(l0))+184))
	F = i(1) << (uint(ag) % 32)
	if u(F) < u(b-q) {
		goto h
	}
	G = q
i:
	ah = *I(p.Add(a, v(u(l0))+24))
	if ah != 0 {
		goto j
	}
	r = G
k:
	s = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(s) {
		goto l
	}
	J = b
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	K = 32 - ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	t = -1
	L = *I(p.Add(a, v(u(l0))+92))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	N = *I(p.Add(a, v(u(l0))+100))
	c = s
n:
	if J == c {
		goto o
	}
	O = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 4)))
	P = L + i(u(al*-1640531535)>>(uint(K)%32))<<(uint(O)%32)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+c&i(j(t<<(uint(A)%32))^j(t))<<(uint(O)%32))), 0, 4))) = am
	*I(p.Add(a, u(P))) = c
	if ak == 0 {
		c = c + 1
		goto n
	}
o:
	*I(p.Add(a, v(u(l0))+28)) = b
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(an*-1640531535)>>(uint(K)%32))<<2)), 0, 4)))
	if u(Q) < u(r) {
		z = 3
		goto a
	}
	R = -3
	S = 4
	T = 3
	U = l2 + R
	d = Q
	e = T
	V = i(1) << (uint(aj) % 32)
p:
	w = n + d
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w+e+-3)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1+R+e)), 0, 4)))
	if ao != ap {
		l = e
		goto b
	}
	if u(l1) < u(U) {
		goto q
	}
	f = l1
	k = w
r:
	if u(l2+-1) <= u(f) {
		g = f
		y = k
		goto c
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if aq != ar {
		g = f
		y = k
		goto c
	}
	ac = 2
	g = f + ac
	y = k + ac
c:
	if u(l2) <= u(g) {
		ad = g
		goto s
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ad = g + base.B2i32(as == at)
s:
	h = ad - l1
d:
	if u(h) <= u(e) {
		l = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + T - d
	if l1+h == l2 {
		z = h
		goto a
	}
	l = h
b:
	if u(d) <= u(E) {
		goto e
	}
	ae = V + -1
	if ae == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(N+d&i(j(C)+j(t))<<2)), 0, 4)))
	if u(r) <= u(af) {
		d = af
		e = l
		V = ae
		goto p
	}
	z = l
a:
	return z
f:
	E = 0
	goto g
h:
	G = b - F
	goto i
j:
	r = q
	goto k
l:
	J = s
	goto m
e:
	return l
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = *I(p.Add(a, u(l1)))
	if W != X {
		goto t
	}
	o = 0
u:
	Y = n + S + d + o
	x = l1 + S + o
	if u(U) <= u(x) {
		f = x
		k = Y
		goto r
	}
	Z = o + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aa == ab {
		o = Z
		goto u
	}
	h = i(u(base.I32_ctz(ab^aa))>>3) + Z
	goto d
t:
	h = i(u(base.I32_ctz(X^W)) >> 3)
	goto d
}
func Fn66333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, A, n, C, D, E, F, G, H, K, L, N, O, o, P, Q i
	var q, R, T, e, r, s, f, g, U, h, l, V, W, t, w, X i
	var Y, Z, aa, x, ab, ac, y, z i
	var d, ad, ae j
	_ = E
	c = 0
	A = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = d
	*I(p.Add(a, v(u(l0))+40)) = c
	*J(p.Add(a, v(u(l0))+32)) = d
	*J(p.Add(a, u(l0))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = c
	*B(p.Add(a, v(u(l0))+152)) = b(c)
	*I(p.Add(a, v(u(l0))+84)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 4))) = c
	*I(p.Add(a, v(u(l0))+160)) = 9686568
	*I(p.Add(a, v(u(l0))+156)) = 9686548
	n = l0 + 160
	Fn8070(m, n, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))) = b(o)
	*J(p.Add(a, v(u(l0))+232)) = -4294967296
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 15248, 4))) = 15000
	*I(p.Add(a, v(u(l0))+v(k[76]))) = l0 + 244
	P = *I(p.Add(a, v(u(l0))+156))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-12)), 0, 4)))
	q = l0 + 156 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(q))+4)) = R | 513
	T = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = T
	*I(p.Add(a, u(l0))) = l1
	e = Fn9478(m, l1)
	a = m.M
	if e == o {
		h = l1
		l = c
		goto a
	}
	r = 0
	s = e + l1
	f = r
d:
	if r-e == f {
		goto b
	}
	g = f + -1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-1+f)), 0, 1))))
	if U != 47 {
		f = g
		goto d
	}
	if e^-1 == g {
		goto b
	}
	h = s + g + 1
	l = g ^ -1
a:
	*I(p.Add(a, v(u(l0))+28)) = -1
	V = 1
	*B(p.Add(a, v(u(l0))+20)) = b(V)
	*I(p.Add(a, v(u(l0))+16)) = l2
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = ae
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = W
	if 3 < u(l3) {
		goto e
	}
	t = l3
f:
	if l3 < 0 {
		goto g
	}
	w = t
h:
	*I(p.Add(a, v(u(l0))+24)) = w
	*J(p.Add(a, v(u(l0))+8)) = base.I64_extend_i32_u(l)<<32 | base.I64_extend_i32_u(h)
	X = m.G1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+648)), 0, 1))))
	if Y == 0 {
		goto i
	}
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+644)), 0, 4)))
	z = aa
j:
	*I(p.Add(a, v(u(l0))+44)) = z
	return l0
c:
	D = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	E = Fn8075(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto k
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if G&1 == 0 {
		goto l
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn9018(m, H, K<<2)
	a = m.M
l:
	L = i(*S(p.Add(a, v(u(l0))+79)))
	if -1 < L {
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+68))
	O = *I(p.Add(a, v(u(l0))+76))
	Fn9018(m, N, O&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
k:
	return 0
b:
	h = l1
	l = e
	goto a
e:
	t = 2
	goto f
g:
	w = 0
	goto h
i:
	x = m.G1
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x+648)), 0, 1))) = b(ab)
	ac = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ac+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+644)), 0, 4))) = y
	z = y
	goto j
}
func Fn66402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, ag, b, K, s, t, L, N, k, l, O, w, c, d, x, n i
	var f, P, Q, y, z, o, R, A, C, T, D, U, V, W, E, F i
	var ah, e, ai, X, Y, g, G, Z, q, aa, H, ab, r, ac, ad, ae i
	var aj, ak, al, am, an, af, ao i
	var ap, aq, ar j
	h = 0
	ag = m.G0
	b = ag - 48
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h < K {
		goto f
	}
	s = h
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	k = base.B2i32(N < 49)
	l = t - k
	O = s - l
	if u(s) < u(O) {
		goto h
	}
	w = O
i:
	c = i(*B(p.Add(a, v(u(l1))+1)))
	d = i(*B(p.Add(a, u(l1))))
	if d&254 != 2 {
		goto d
	}
	x = 1
	if N != 45 {
		goto j
	}
	n = 1409390
	f = x
b:
	P = 0
	Q = w - f
	if u(w) < u(Q) {
		goto k
	}
	y = Q
l:
	if 17 < u(d) {
		goto m
	}
	if i(1)<<(uint(d)%32)&131264 != 0 {
		goto n
	}
m:
	A = P
	C = c & 8
e:
	T = A
	D = 0
	U = C
o:
	V = L + k
	W = y - D
	if u(y) < u(W) {
		goto p
	}
	E = W
q:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ah = base.B2i32(-1 < F)
	if -1 < F {
		goto r
	}
	e = 1
s:
	if d != 4 {
		g = e
		goto c
	}
	if U == 0 {
		g = e
		goto c
	}
	if t == k {
		goto t
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if ai == 48 {
		g = e
		goto c
	}
t:
	X = l + 1
	if u(X) < u(e) {
		goto u
	}
	Y = X
v:
	g = Y
c:
	G = 0
	Z = g - l
	if u(g) < u(Z) {
		goto w
	}
	q = Z
x:
	aa = E - q
	if u(E) < u(aa) {
		goto y
	}
	H = aa
z:
	ab = c & 1
	if ab != 0 {
		goto A
	}
	r = H
B:
	if ah == 0 {
		goto C
	}
	ad = q
	ae = r
D:
	Fn66403(m, l2, ae, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = n
	ap = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = ap
	Fn66401(m, l2, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = D
	*I(p.Add(a, v(u(b))+32)) = T
	aq = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = aq
	Fn66401(m, l2, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn66403(m, l2, ad, 48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = l
	*I(p.Add(a, v(u(b))+24)) = V
	ar = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = ar
	Fn66401(m, l2, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if ab != 0 {
		goto E
	}
	af = 0
F:
	Fn66403(m, l2, af, 32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.G0 = b + 48
	return
f:
	s = K
	goto g
h:
	w = h
	goto i
d:
	n = h
	f = 0
	goto b
j:
	if c&2 != 0 {
		n = 1409995
		f = x
		goto b
	}
	if c&4 == 0 {
		goto d
	}
	n = 1555618
	f = x
	goto b
k:
	y = P
	goto l
n:
	z = 0
	o = c & 8
	if base.B2i32(d != 17)&base.B2i32(o == z) != 0 {
		A = z
		C = o
		goto e
	}
	if t == k {
		A = z
		C = o
		goto e
	}
	if d == 7 {
		goto G
	}
	R = 40081
H:
	T = R
	D = 2
	U = o
	goto o
G:
	R = 763975
	goto H
p:
	E = 0
	goto q
r:
	e = F
	goto s
u:
	Y = e
	goto v
w:
	q = G
	goto x
y:
	H = G
	goto z
A:
	r = G
	goto B
C:
	if c&16 != 0 {
		goto I
	}
	ac = r
J:
	ad = c<<27>>31&r + q
	ae = ac
	goto D
I:
	ac = 0
	goto J
a:
	return
E:
	af = H
	goto F
}
