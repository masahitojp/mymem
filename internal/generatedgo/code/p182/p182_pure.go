package p182

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p181"
	"sync/atomic"
	p "unsafe"
)

func Fn983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, f, q, J, K, r, L, N, O, s, g, P, t, Q, R, w i
	var S, x, T, U, V, W, X, Y, Z, aa, ab, ac, ad, y, ae, af i
	var ag, ah, ai, aj, ak, h, al, am, an, ao, ap, aq, ar, as, at, j i
	var au, av, aw, ax, c, e, ay, az, z, aA, A, aB, C, aC, aD, d i
	var aE, aF, D, E, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, l, aP i
	var aQ, F, aR, aS, n, aT, aU, o, aV, b i
	G = m.G0
	f = G - 16
	m.G0 = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 40, 1))))
	if K&8 != 0 {
		goto d
	}
	r = *I(p.Add(a, u(q)))
	if r < 772 {
		goto d
	}
	if r == 65536 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if L != 3 {
		goto m
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2292, 4)))
	Fn3734(m, N, 523954, 2913)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2296, 4))) = s
	g = Fn3730(m, s, 523954, 2915)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2292)) = g
	if g != 0 {
		goto n
	}
	t = 0
	*I(p.Add(a, v(u(l0))+2296)) = t
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 523954, 2917, 64934)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = t
b:
	m.G0 = f + 16
	return b
f:
	b = 0
	goto b
g:
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4))) = o
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2300, 4)))
	*I(p.Add(a, v(u(l0))+2300)) = aV + o
	b = o
	goto b
h:
	n = 0
	aT = Fn719(m, l0, l1, 16384, n, n)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = n
		goto b
	}
	goto g
d:
	am = Fn3774(m, l1, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto i
	}
	ao = Fn159(m, l0, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto i
	}
	aq = Fn3775(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
i:
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 523954, 2952, 64934)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = j
	goto b
m:
	ah = Fn3788(m, l1, 0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 523954, 2935, 64934)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		b = h
		goto b
	}
a:
	return 0
n:
	x = 0
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, v(u(l0))+2296))
	W = Fn4483(m, U, g, V, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 1 {
		goto p
	}
	Y = *I(p.Add(a, v(u(l0))+2292))
	Z = *I(p.Add(a, v(u(l0))+2296))
	aa = Fn3793(m, l1, Y, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto q
	}
p:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 523954, 2925, 64934)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	Fn863(m, l0, 80, 786691, y, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = x
	goto b
q:
	af = Fn972(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto h
	}
	goto f
o:
	av = *I(p.Add(a, v(u(l0))+12))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 1))))
	if ax&2 == 0 {
		goto j
	}
	c = f + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 2))))
	switch ay & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	az = *I(p.Add(a, v(u(l0))+60))
	if az != 1 {
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if z == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = z
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	d = aA
c:
	aE = Fn3774(m, l1, 2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if D != 0 {
		goto u
	}
	E = 0
v:
	if E == 0 {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aH = Fn545(m, l0, l1, aG, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto e
	}
	aJ = Fn3775(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto j
	}
e:
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2573(m, 523954, 2964, 64934)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b = k
	goto b
j:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if aO == 0 {
		goto l
	}
	l = Fn201(m, l0)
	a = m.M
	if l == 0 {
		goto l
	}
	aP = Fn4797(m, l)
	a = m.M
	if aP != 0 {
		F = l
		goto w
	}
l:
	aQ = Fn200(m, l0)
	a = m.M
	F = aQ
w:
	aR = Fn970(m, l0, F, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto f
	}
	goto g
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370524
	d = 1
	goto c
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 1
	goto c
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 2
	goto c
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if A != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = A
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
		d = aB
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aC
	aD = *I(p.Add(a, v(u(C))+832))
	d = aD
	goto c
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4))) = 1
	E = 1
	goto v
}
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, Q, R, B, n, S, T, e, U, V, W, X, b, o, C, c i
	var Y, Z, aa, D, ab, E, F, q, ac, G, ad, ae, af, ag, ah, ai i
	var r, aj, ak, al, am, H, K, an, ao, ap, aq, f, s, t, L, ar i
	var d, N, as, O, at, au, w, av, g, aw, P, h, ax, ay, x, y i
	var az, aA, z, aB, aC, aD, j, l i
	_ = ax
	A = 0
	Q = Fn3692(m, 256, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		l = A
		goto b
	}
	B = Fn4012(m, 17636696)
	a = m.M
	if B != 0 {
		b = B
		goto f
	}
	n = 0
	S = Fn3725(m, n, n, 380)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		l = n
		goto b
	}
	e = Fn3730(m, 12, 530688, 42)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = 0
	V = *I(p.Add(a, base.MemoryEA(m, 17636696, 0, 4)))
	W = Fn9568(m, V, e)
	a = m.M
	if W == 0 {
		b = e
		goto f
	}
i:
	Fn3734(m, e, 530688, 54)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
b:
	return l
a:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	c = o
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	switch Y + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 530688, 243, 533135)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 51, 786691, r, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+4))
	Fn1231(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = r
o:
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(l0))) = j
	l = j
	goto b
c:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 530688, y, 533135)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 51, x, z, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(b))+4))
	Fn1231(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	j = z
	goto o
p:
	am = *I(p.Add(a, base.MemoryEA(m, 17636700, 0, 4)))
	H = Fn9536(m, am)
	a = m.M
	if H != 0 {
		f = H
		goto q
	}
	K = 0
	an = Fn1232(m, K, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto d
	}
	ap = *I(p.Add(a, k[0]))
	aq = Fn9536(m, ap)
	a = m.M
	f = aq
q:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = 0
	if s == t {
		d = t
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if L == 0 {
		d = t
		goto g
	}
	ar = Fn4787(m, s, L+-1)
	a = m.M
	d = ar
g:
	if d != 0 {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if N == 0 {
		goto s
	}
	as = *I(p.Add(a, v(u(f))+4))
	if u(N) <= u(as) {
		goto d
	}
s:
	O = Fn1233(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	Fn1234(m, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(b))+4)) = 0
	return 1
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if C == 0 {
		goto p
	}
	c = C
	goto k
m:
	F = 0
	q = *I(p.Add(a, u(l0)))
	if q == F {
		l = F
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = q
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	G = Fn3496(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != 0 {
		goto t
	}
	x = 786691
	y = 223
	goto c
l:
	*I(p.Add(a, u(l0))) = c
	ab = *I(p.Add(a, v(u(b))+4))
	E = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4))) = E
	*I(p.Add(a, v(u(b))+4)) = 0
	return E
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	Z = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Z
	Fn1231(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(b))+4)) = D
	*I(p.Add(a, u(l0))) = D
	return 3
t:
	ae = Fn3496(m, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4))) = ae
	x = 102
	y = 230
	goto c
r:
	*I(p.Add(a, v(u(b))+4)) = d
	if l4 == 0 {
		goto h
	}
	if l5 == 0 {
		goto h
	}
	w = Fn3730(m, l5, 530688, 256)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = w
	if w != 0 {
		goto u
	}
	Fn1231(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	P = 0
	*I(p.Add(a, v(u(b))+4)) = P
	return P
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = l1
	*I(p.Add(a, v(u(h))+4)) = l3
	ax = Fn3481(m, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	x = 102
	y = 272
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	h = d
	goto e
u:
	if l5 == 0 {
		h = g
		goto e
	}
	base.MemoryCopy(m, w, l4, l5)
	h = g
	goto e
}
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ao, d, k, ap, C, q, aq, T, U, V, x, l, D, E, W, ar i
	var F, as, at, au, X, Y, av, aw, ax, G, ay, r, az, H, c, aA i
	var aB, aC, aD, aE, J, aF, Z, h, aG, K, s, aa, ab, aH, aI, n i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, ac, aT, aU, ad, ae, y i
	var aV, aW, aX, aY, L, t, aZ, af, ag, ah, z, o, N, O, ai, a0 i
	var P, a1, a2, a3, aj, ak, a4, a5, a6, w, A, a7, al, a8, am, a9 i
	var an, ba, bb, bc, Q, bd, be, bf, R, bg, S, e, f, g, bh, bi i
	var bj, bk, bl, bm i
	_, _ = ar, a0
	ao = m.G0
	d = ao - 240
	m.G0 = d
	k = Fn2607(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = C + -1
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aq&4 == 0 {
		goto g
	}
	T = *I(p.Add(a, v(u(l1))+8))
	U = 0
	if U < T {
		goto h
	}
	V = U
i:
	x = 0
	l = x
	D = x
	E = x
	W = x
j:
	if V == l {
		goto k
	}
	ar = base.B2i32(q == l)
	if q == l {
		goto l
	}
	F = W
m:
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+D)), 0, 4)))
	au = Fn1357(m, at)
	a = m.M
	if q == l {
		goto n
	}
	X = 0
o:
	l = l + 1
	D = D + 4
	E = (F^-1)&32 + E + X
	W = F
	goto j
a:
	return 0
c:
	ay = base.I32_div_s(G+7, i(8))
	r = ay + 1
	if l5 != 0 {
		goto p
	}
	H = 0
q:
	if k == 0 {
		goto f
	}
	c = Fn3730(m, r, 530238, 319)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	aB = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aB)
	aC = Fn1378(m, l2, d+16, 96, 0, 1)
	a = m.M
	if -1 < aC {
		goto r
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 530238, 332, 248839)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 3, 117, J, J)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = J
	f = c
	g = 0
b:
	Fn2608(m, k)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2603(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn3736(m, f, r, 530238, 390)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn3737(m, d+112, 64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn3737(m, d+176, 64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn3737(m, d+16, 96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.G0 = d + 240
	return e
g:
	if C != 0 {
		goto s
	}
	G = 0
	goto c
h:
	V = T
	goto i
k:
	if C != 0 {
		goto t
	}
	Y = 0
u:
	G = Y
	goto c
l:
	F = -1
	goto m
n:
	X = au
	goto o
t:
	Y = E
	goto u
s:
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+q<<2)), 0, 4)))
	ax = Fn1357(m, aw)
	a = m.M
	G = ax + q<<5
	goto c
p:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 48, 4)))
	H = az
	goto q
f:
	S = 0
	e = S
	f = S
	g = S
	goto b
r:
	Z = 0
	h = Fn2612(m, H, 1067314, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if h == 0 {
		goto v
	}
	K = Z
w:
	if K == 64 {
		goto x
	}
	s = 1
	aa = 0
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(aa)
	if u(r) <= u(s) {
		goto z
	}
	ab = 0
	aH = Fn4478(m, H, d+176, 64, ab)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 1 {
		e = ab
		f = c
		g = h
		goto b
	}
	n = 0
	aJ = Fn2614(m, k, h, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = n
		f = c
		g = h
		goto b
	}
	aL = Fn2615(m, k, d+15, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		e = n
		f = c
		g = h
		goto b
	}
	aN = Fn2615(m, k, d+16, 96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		e = n
		f = c
		g = h
		goto b
	}
	aP = Fn2615(m, k, l3, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		e = n
		f = c
		g = h
		goto b
	}
	aR = Fn2615(m, k, d+176, 64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		e = n
		f = c
		g = h
		goto b
	}
	ac = 0
	aT = Fn2617(m, k, d+112, ac)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		e = ac
		f = c
		g = h
		goto b
	}
	ad = r - s
	ae = 64
	if u(ad) < u(ae) {
		goto A
	}
	y = ae
B:
	if y == 0 {
		goto C
	}
	base.MemoryCopy(m, c+s, d+112, y)
C:
	aV = i(*B(p.Add(a, v(u(d))+15)))
	s = y + s
	aa = aV + 1
	goto y
v:
	Fn2571(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn2573(m, 530238, 338, 248839)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 3, 120, R, R)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = R
	f = c
	g = 0
	goto b
x:
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 530238, 385, 248839)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 3, 786691, Q, Q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = Q
	f = c
	g = h
	goto b
z:
	aW = Fn1374(m, c, r, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto D
	}
	e = 0
	f = c
	g = h
	goto b
A:
	y = ad
	goto B
D:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = aY | 4
	L = *I(p.Add(a, v(u(l1))+4))
	t = L + -1
	aZ = i(*B(p.Add(a, v(u(l1))+16)))
	if aZ&4 == 0 {
		goto E
	}
	af = *I(p.Add(a, v(u(l1))+8))
	ag = 0
	if ag < af {
		goto F
	}
	ah = ag
G:
	z = 0
	o = z
	N = z
	O = z
	ai = z
H:
	if ah == o {
		goto I
	}
	a0 = base.B2i32(t == o)
	if t == o {
		goto J
	}
	P = ai
K:
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+N)), 0, 4)))
	a3 = Fn1357(m, a2)
	a = m.M
	if t == o {
		goto L
	}
	aj = 0
M:
	o = o + 1
	N = N + 4
	O = (P^-1)&32 + O + aj
	ai = P
	goto H
d:
	if w < 0 {
		goto e
	}
	A = i(u(w) >> 5)
	a7 = *I(p.Add(a, v(u(l0))+4))
	if a7 <= A {
		goto e
	}
	al = w & 31
	if al != 0 {
		goto N
	}
	*I(p.Add(a, v(u(l0))+4)) = A
O:
	ba = Fn1388(m, l0, l1)
	a = m.M
	if -1 < ba {
		goto P
	}
	e = 1
	f = c
	g = h
	goto b
E:
	if L != 0 {
		goto Q
	}
	w = 0
	goto d
F:
	ah = af
	goto G
I:
	if L != 0 {
		goto R
	}
	ak = 0
S:
	w = ak
	goto d
J:
	P = -1
	goto K
L:
	aj = a3
	goto M
R:
	ak = O
	goto S
Q:
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+t<<2)), 0, 4)))
	a6 = Fn1357(m, a5)
	a = m.M
	w = a6 + t<<5
	goto d
e:
	goto O
N:
	*I(p.Add(a, v(u(l0))+4)) = A + 1
	a8 = *I(p.Add(a, u(l0)))
	am = a8 + A<<2
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = -1
	*I(p.Add(a, u(am))) = a9 & i(j(an<<(uint(al)%32))^j(an))
	goto e
P:
	K = K + 1
	goto w
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aT, aU, z, aV, aW, aX, aY, aZ, af, a0, a1, l, A, n, a2, ag i
	var ah, ai, s, g, C, D, aj, a3, E, a4, a5, a6, ak, al, a7, a8 i
	var a9, F, e, G, H, t, ba, bb, J, bc, bd, K, be, L, c, bf i
	var f, bg, d, bh, bi, bj, bk, bl, bm, am, an, N, o, bn, ao, ap i
	var aq, w, h, O, P, ar, bo, Q, bp, bq, br, as, at, bs, bt, bu i
	var R, bv, au, j, bw, av, bx, S, q, by, aw, ax, ay, x, k, T i
	var U, az, bz, V, bA, bB, bC, aA, aB, bD, bE, bF, W, bG, aC, X i
	var r, bH, bI, aD, aE, bJ, aF, bK, Y, aG, aH, aI, Z, aa, bL, bM i
	var aJ, aK, bN, aL, y, bO, bP, aM, bQ, aN, bR, aO, bS, ab, aP, aQ i
	var aR, ac, ad, bT, bU, aS, ae, bV i
	_, _, _ = a3, bo, bz
	if 6 < u(l2) {
		goto m
	}
	if i(1)<<(uint(l2)%32)&84 != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 523070, 172, 96594)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 16, 104, z, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = z
g:
	Fn1420(m, ae)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
o:
	return 0
n:
	aW = Fn2069(m, l0, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto p
	}
	if l3 == 0 {
		aL = 1
		goto h
	}
	if l4 != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2573(m, 523070, 180, 96594)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = 0
	Fn2574(m, 16, 100, af, af)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		return 0
	}
a:
	return 0
c:
	if c == 0 {
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if aN == 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+36)) = aN + -1
s:
	ae = L
	goto g
b:
	Fn2571(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn2573(m, 523070, y, 96594)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aM = 0
	Fn2574(m, 16, 786691, aM, aM)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
h:
	return aL
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = A + -1
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if a2&4 == 0 {
		goto t
	}
	ag = *I(p.Add(a, v(u(l))+8))
	ah = 0
	if ah < ag {
		goto u
	}
	ai = ah
v:
	s = 0
	g = s
	C = s
	D = s
	aj = s
w:
	if ai == g {
		goto x
	}
	a3 = base.B2i32(n == g)
	if n == g {
		goto y
	}
	E = aj
z:
	a4 = *I(p.Add(a, u(l)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+C)), 0, 4)))
	a6 = Fn1357(m, a5)
	a = m.M
	if n == g {
		goto A
	}
	ak = 0
B:
	g = g + 1
	C = C + 4
	D = (E^-1)&32 + D + ak
	aj = E
	goto w
q:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(a1)
	return 1
d:
	e = base.I32_div_s(F+7, i(8))
	G = 1
	H = e + G
	if l2 == 2 {
		goto C
	}
	t = e<<(uint(G)%32) | G
D:
	if l3 != 0 {
		goto E
	}
	aK = 0
F:
	Fn1420(m, aK)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aL = t
	goto h
t:
	if A != 0 {
		goto G
	}
	F = 0
	goto d
u:
	ai = ag
	goto v
x:
	if A != 0 {
		goto H
	}
	al = 0
I:
	F = al
	goto d
y:
	E = -1
	goto z
A:
	ak = a6
	goto B
H:
	al = D
	goto I
G:
	a7 = *I(p.Add(a, u(l)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+n<<2)), 0, 4)))
	a9 = Fn1357(m, a8)
	a = m.M
	F = a9 + n<<5
	goto d
C:
	t = H
	goto D
E:
	if u(t) <= u(l4) {
		goto J
	}
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 523070, 195, 96594)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 16, 100, J, J)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = J
	goto g
J:
	if l5 != 0 {
		L = 0
		c = l5
		goto K
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	K = Fn1416(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if K == 0 {
		goto o
	}
	L = K
	c = K
K:
	Fn1421(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = Fn1423(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = Fn1423(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	bi = Fn2068(m, l0, l1, f, d, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto c
	}
	switch l2 + -2 {
	case 0, 4:
		goto L
	default:
		an = l2
	}
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(an)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	o = N + -1
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bn&4 == 0 {
		goto N
	}
	ao = *I(p.Add(a, v(u(f))+8))
	ap = 0
	if ap < ao {
		goto O
	}
	aq = ap
P:
	w = 0
	h = w
	O = w
	P = w
	ar = w
Q:
	if aq == h {
		goto R
	}
	bo = base.B2i32(o == h)
	if o == h {
		goto S
	}
	Q = ar
T:
	bp = *I(p.Add(a, u(f)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp+O)), 0, 4)))
	br = Fn1357(m, bq)
	a = m.M
	if o == h {
		goto U
	}
	as = 0
V:
	h = h + 1
	O = O + 4
	P = (Q^-1)&32 + P + as
	ar = Q
	goto Q
L:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 <= bk {
		goto W
	}
	am = 0
X:
	an = l2 | base.B2i32(am != 0)
	goto M
W:
	bl = *I(p.Add(a, u(d)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	am = bm & 1
	goto X
Y:
	j = 0
Z:
	if au == j {
		goto aa
	}
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+1+j)), 0, 1))) = b(bw)
	j = j + 1
	goto Z
e:
	bv = base.I32_div_s(R+7, i(-8))
	au = bv + e
	if u(au) <= u(e) {
		goto Y
	}
	y = 226
	goto b
N:
	if N != 0 {
		goto ab
	}
	R = 0
	goto e
O:
	aq = ao
	goto P
R:
	if N != 0 {
		goto ac
	}
	at = 0
ad:
	R = at
	goto e
S:
	Q = -1
	goto T
U:
	as = br
	goto V
ac:
	at = P
	goto ad
ab:
	bs = *I(p.Add(a, u(f)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+o<<2)), 0, 4)))
	bu = Fn1357(m, bt)
	a = m.M
	R = bu + o<<5
	goto e
aa:
	av = 1
	bx = Fn1378(m, f, l3+j+av, -1, 0, av)
	a = m.M
	if e-bx != j {
		y = 236
		goto b
	}
	switch l2 + -4 {
	case 0, 2:
		goto ae
	default:
		aD = H
	}
af:
	if aD == t {
		goto ag
	}
	y = 256
	goto b
ae:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = S + -1
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if by&4 == 0 {
		goto ah
	}
	aw = *I(p.Add(a, v(u(d))+8))
	ax = 0
	if ax < aw {
		goto ai
	}
	ay = ax
aj:
	x = 0
	k = x
	T = x
	U = x
	az = x
ak:
	if ay == k {
		goto al
	}
	bz = base.B2i32(q == k)
	if q == k {
		goto am
	}
	V = az
an:
	bA = *I(p.Add(a, u(d)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+T)), 0, 4)))
	bC = Fn1357(m, bB)
	a = m.M
	if q == k {
		goto ao
	}
	aA = 0
ap:
	k = k + 1
	T = T + 4
	U = (V^-1)&32 + U + aA
	az = V
	goto ak
aq:
	X = aC
	r = H
ar:
	if X == 0 {
		goto as
	}
	bH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+r)), 0, 1))) = b(bH)
	X = X + -1
	r = r + 1
	goto ar
f:
	bG = base.I32_div_s(W+7, i(-8))
	aC = bG + e
	if u(aC) <= u(e) {
		goto aq
	}
	y = 244
	goto b
ah:
	if S != 0 {
		goto at
	}
	W = 0
	goto f
ai:
	ay = aw
	goto aj
al:
	if S != 0 {
		goto au
	}
	aB = 0
av:
	W = aB
	goto f
am:
	V = -1
	goto an
ao:
	aA = bC
	goto ap
au:
	aB = U
	goto av
at:
	bD = *I(p.Add(a, u(d)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+q<<2)), 0, 4)))
	bF = Fn1357(m, bE)
	a = m.M
	W = bF + q<<5
	goto f
as:
	bI = Fn1378(m, d, l3+r, -1, 0, 1)
	a = m.M
	aD = bI + r
	goto af
ag:
	if c == 0 {
		goto j
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if aE == 0 {
		goto aw
	}
	*I(p.Add(a, v(u(c))+36)) = aE + -1
ax:
	aK = L
	goto F
j:
	goto ax
aw:
	bJ = *I(p.Add(a, v(u(c))+24))
	aF = bJ + -1
	*I(p.Add(a, v(u(c))+24)) = aF
	bK = *I(p.Add(a, v(u(c))+20))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bK+aF<<2)), 0, 4)))
	aG = *I(p.Add(a, v(u(c))+32))
	if u(aG) <= u(Y) {
		goto k
	}
	aH = *I(p.Add(a, v(u(c))+12))
	aI = Y - aG
	*I(p.Add(a, v(u(c))+12)) = aH + aI
	Z = aI
	aa = (aH + -1) & 15
ay:
	if Z == 0 {
		goto k
	}
	if aa != 0 {
		goto az
	}
	bL = *I(p.Add(a, v(u(c))+4))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = bM
	aJ = 15
aA:
	Z = Z + 1
	aa = aJ
	goto ay
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = Y
	goto j
az:
	aJ = aa + -1
	goto aA
i:
	goto s
r:
	bR = *I(p.Add(a, v(u(c))+24))
	aO = bR + -1
	*I(p.Add(a, v(u(c))+24)) = aO
	bS = *I(p.Add(a, v(u(c))+20))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bS+aO<<2)), 0, 4)))
	aP = *I(p.Add(a, v(u(c))+32))
	if u(aP) <= u(ab) {
		goto l
	}
	aQ = *I(p.Add(a, v(u(c))+12))
	aR = ab - aP
	*I(p.Add(a, v(u(c))+12)) = aQ + aR
	ac = aR
	ad = (aQ + -1) & 15
aB:
	if ac == 0 {
		goto l
	}
	if ad != 0 {
		goto aC
	}
	bT = *I(p.Add(a, v(u(c))+4))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = bU
	aS = 15
aD:
	ac = ac + 1
	ad = aS
	goto aB
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = ab
	goto i
aC:
	aS = ad + -1
	goto aD
}
func Fn2952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, E, F, G, H, y, J, K, x, e, c, d, o, f i
	var g, L, N, O, P, Q, R, S, T, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h, j, k, l i
	var n, t, w, q, r, s, ao, ap, z, aq, A, ar, B i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn3731(m, 72, 525735, 287)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	E = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(E))
	F = Fn3937(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto f
	}
	Fn3734(m, b, 525735, 295)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
e:
	q = 524294
	r = 312
	s = 0
c:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Fn2573(m, 525735, r, 300502)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	z = 0
	Fn2574(m, 6, q, z, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	A = s
g:
	Fn2943(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	B = 0
h:
	return B
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	y = Fn3507(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = y
	if y == 0 {
		A = b
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+8)) = K
	x = 0
	e = x
	c = x
	d = x
	o = C
	f = x
	g = x
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	switch L {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	default:
		h = e
		j = c
		k = d
		l = f
		n = g
	}
a:
	e = h
	c = j
	d = k
	o = o + 8
	f = l
	g = n
	goto i
j:
	t = 193
	w = 423
	if e != 2 {
		q = t
		r = w
		s = b
		goto c
	}
	if 3 < u(c) {
		q = t
		r = w
		s = b
		goto c
	}
	if c == 1 {
		q = t
		r = w
		s = b
		goto c
	}
	if 3 < u(d) {
		q = t
		r = w
		s = b
		goto c
	}
	if d == 1 {
		q = t
		r = w
		s = b
		goto c
	}
	if c != d {
		q = t
		r = w
		s = b
		goto c
	}
	if f&-3 != 0 {
		q = t
		r = w
		s = b
		goto c
	}
	if g&-3 == 0 {
		B = b
		goto h
	}
	q = t
	r = w
	s = b
	goto c
d:
	h = e
	j = c
	k = d
	l = f
	n = g + 1
	goto a
u:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if am != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+60)) = an
	goto d
t:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if ak != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+56)) = al
	goto d
s:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if ai != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = aj
	h = e
	j = c
	k = d
	l = f + 1
	n = g
	goto a
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if ag != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = ah
	h = e
	j = c
	k = d
	l = f + 1
	n = g
	goto a
q:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if ae != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = af
	h = e
	j = c
	k = d
	l = f
	n = g
	goto a
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if ac != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = ad
	h = e + 1
	j = c
	k = d
	l = f
	n = g
	goto a
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aa != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = ab
	h = e
	j = c
	k = d + 1
	l = f
	n = g
	goto a
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if Y != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+68)) = Z
	h = e
	j = c
	k = d + 1
	l = f
	n = g
	goto a
n:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if W != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+32)) = X
	h = e
	j = c
	k = d + 1
	l = f
	n = g
	goto a
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if T != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = V
	h = e
	j = c + 1
	k = d
	l = f
	n = g
	goto a
v:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if R != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+64)) = S
	h = e
	j = c + 1
	k = d
	l = f
	n = g
	goto a
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if P != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = Q
	h = e
	j = c + 1
	k = d
	l = f
	n = g
	goto a
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if N != 0 {
		h = e
		j = c
		k = d
		l = f
		n = g
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = O
	h = e + 1
	j = c
	k = d
	l = f
	n = g
	goto a
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, F, b, k, G, H, K, L, l, r, N, O, P, Q, s, g i
	var R, t, S, T, U, V, W, X, w, Y, Z, aa, ab, x, ac, ad i
	var ae, af, d, c, ag, ah, ai, n, aj, ak, al, o, y, am, an, z i
	var ao, ap, aq, ar, as, A, at, B, au, av, C, aw, ax, ay, az, aA i
	var D, aB, e, f, aC, h, aD, aE i
	var E j
	_, _, _, _ = N, S, W, ae
	q = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = q
	if l4 != 0 {
		d = q
		goto c
	}
	k = 0
	*I(p.Add(a, u(b))) = k
	if l1 == k {
		goto f
	}
	G = Fn1059(m, b, l1, -1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = G
e:
	r = *I(p.Add(a, u(b)))
	N = Fn2430(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	if l != 0 {
		d = 0
		goto c
	}
g:
	if l1 != 0 {
		s = l1
		goto h
	}
	P = Fn4140(m, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = P
h:
	g = Fn3349(m, l0, s, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	t = 0
	e = t
	f = t
b:
	Fn3229(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+44)) = 0
	h = f
d:
	Fn3351(m, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(b))+44))
	m.G0 = b + 48
	return aE
c:
	c = Fn3230(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+44)) = c
	if c != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 531237, 482, 77206)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 524294, n, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = n
	f = d
	goto b
f:
	if l3 == 0 {
		l = k
		goto e
	}
	K = Fn1057(m, b, l3)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		l = K
		goto e
	}
a:
	return 0
i:
	S = Fn2576(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn3293(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 1 {
		goto k
	}
	W = Fn2580(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l7 != 0 {
		goto l
	}
	w = 532576
m:
	*I(p.Add(a, v(u(b))+16)) = -1
	*I(p.Add(a, v(u(b))+12)) = l6
	*I(p.Add(a, v(u(b))+8)) = l5
	*I(p.Add(a, v(u(b))+4)) = 5
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = 0
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = E
	*J(p.Add(a, v(u(b))+20)) = E
	Y = Fn3295(m, g, b+44, 135, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 1 {
		h = g
		goto d
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 531237, 466, 77206)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 6, 180, x, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(b))+44))
	e = ad
	f = g
	goto b
k:
	ae = Fn2578(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = g
	goto c
l:
	w = 43428
	goto m
j:
	ak = Fn3232(m, c, l4, l3, l1, -1, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = c
		f = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == 0 {
		e = c
		f = d
		goto b
	}
	if l7 == 0 {
		goto n
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	if y != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 531237, 496, 77206)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 150, z, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = c
	f = d
	goto b
n:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	if B != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 531237, 506, 77206)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 6, 150, C, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = c
	f = d
	goto b
o:
	ap = m.T0[y].(func(*base.Module, i, i, i) i)(m, c, l5, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		h = d
		goto d
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 531237, 501, 77206)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 6, 180, A, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = c
	f = d
	goto b
p:
	ax = m.T0[B].(func(*base.Module, i, i, i) i)(m, c, l5, l6)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		h = d
		goto d
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 531237, 511, 77206)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 6, 180, D, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = c
	f = d
	goto b
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, af, c, C, ag, ah, D, ai, b, aj, ak, al, am, E, g, s i
	var t, w, an, ao, x, F, d, G, H, K, L, e, k, f, ap, N i
	var aq, ar, as, O, P, Q, y, R, S, T, at, au, l, h, av, aw i
	var W, ax, ay, X, az, aA, Y, aB, aC, z, Z, aa, aD, ab, ac, aE i
	var aF, aG, aH, ad, aI, aJ, aK, A, aL, n i
	var o, aM, B, q, aN, aO, aP, ae j
	_, _, _ = ar, ax, aE
	r = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C == r {
		n = r
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if ag != 1 {
		D = 20
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = ah + 20
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = Fn3730(m, D, 529714, 632)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		n = r
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = ai
	*I(p.Add(a, u(b))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	ak = *I(p.Add(a, v(u(l0))+16))
	if ak != 0 {
		goto i
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = al
	w = am
f:
	an = *I(p.Add(a, v(u(l0))+8))
	o = m.T0[an].(func(*base.Module, i, i) j)(m, w, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	B = aM & o
	G = -1
	q = B
k:
	H = base.I32_wrap_i64(q)
	K = H << 6
	L = 0
	e = L
	k = L
	f = G
l:
	if e == 64 {
		goto m
	}
	ap = *I(p.Add(a, u(d)))
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap+K+e+8, i(0), 4)))))
	if N != 0 {
		goto n
	}
	if F == 0 {
		z = k
		goto c
	}
	Z = k
	aa = H
o:
	aD = *I(p.Add(a, u(d)))
	ab = aa << 6
	ac = Z << 4
	aE = *I(p.Add(a, v(u(l0))+28))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aD+ab+ac, i(0), 8))), v(o))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = aF + 1
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aG+ab+ac+8, i(0), 4))), u(aH))
p:
	n = 1
b:
	m.G0 = c + 16
	return n
a:
	return 0
i:
	E = b + 20
	*I(p.Add(a, v(u(b))+12)) = E
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		t = g
		w = s
		goto f
	}
	base.MemoryCopy(m, E, s, g)
	t = g
	w = s
	goto f
d:
	Fn3523(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = A
	goto b
q:
	A = 0
	goto d
g:
	goto q
r:
	ad = -1
	if x == 5 {
		A = ad
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aJ = Fn3527(m, l0, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		x = x + 1
		goto j
	}
	A = ad
	goto d
s:
	if f == -1 {
		goto r
	}
	Z = f
	aa = base.I32_wrap_i64(B)
	goto o
m:
	if F == 0 {
		goto t
	}
	aP = *J(p.Add(a, v(u(d))+8))
	ae = aP & (q + 1)
	if ae != B {
		G = f
		q = ae
		goto k
	}
t:
	goto s
c:
	e = e + 16
	k = k + 1
	f = z
	goto l
n:
	aq = *I(p.Add(a, u(d)))
	ar = *I(p.Add(a, v(u(l0))+28))
	aN = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aq+K+e, i(0), 8)))))
	*J(p.Add(a, u(c))) = aN
	aO = *J(p.Add(a, u(c)))
	if o != aO {
		z = f
		goto c
	}
	as = *I(p.Add(a, v(u(c))+12))
	O = 8
	P = as + O
	Q = N + O
	y = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if R == 0 {
		l = y
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if S == 0 {
		l = y
		goto e
	}
	T = *I(p.Add(a, u(P)))
	at = *I(p.Add(a, u(Q)))
	if T != at {
		l = y
		goto e
	}
	au = Fn9463(m, R, S, T)
	a = m.M
	l = base.B2i32(au == 0)
e:
	if l == 0 {
		z = f
		goto c
	}
	if l3 == 0 {
		goto g
	}
	h = Fn4019(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	aw = *I(p.Add(a, u(d)))
	W = base.I32_wrap_i64(q) << 6
	ax = *I(p.Add(a, v(u(l0))+28))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aw+W+e, i(0), 8))), v(o))
	ay = *I(p.Add(a, u(d)))
	X = ay + W + e + 8
	az = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, X, i(0), 4))), u(aA))
	Y = *I(p.Add(a, v(u(l0))+24))
	aB = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = aB
	*I(p.Add(a, u(h))) = 1044
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(Y))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 1
	goto p
}
func Fn4534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, g, t, w, x, y, z, A, B, C, D, E, f, F, G, H i
	var J, l, K, L, N, O, P, Q, R, S, T, U, V, n, W, X i
	var Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al i
	var e, am, an, o, ao, ap, q, aq, ar, as, at, au, av, aw, ax, ay i
	var az, r, aA, aB, aC, aD, aE, aF, k, b, c, aG, j i
	_, _, _ = ak, au, aE
	s = m.G0
	g = s - 16
	m.G0 = g
	t = Fn1280(m, l0, l3, 128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	if l1 == 0 {
		goto k
	}
	if l2 != 0 {
		goto l
	}
	x = Fn1278(m, l0, 1559847)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = base.B2i32(0 < x)
d:
	m.G0 = g + 16
	return j
c:
	Fn1199(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = b
	goto d
e:
	b = k
	c = 0
	goto c
b:
	k = 0
	goto e
a:
	return 0
g:
	D = Fn1278(m, l0, 9359890)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		goto b
	}
	if l1 != 0 {
		goto m
	}
	f = l3
n:
	F = Fn1280(m, l0, f, 128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = Fn1278(m, l0, 1541325)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H < 1 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l == 0 {
		goto o
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = Fn1106(m, l0, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto b
	}
p:
	Q = Fn1278(m, l0, 9359890)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 1 {
		goto b
	}
	S = Fn1280(m, l0, f, 128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn1278(m, l0, 1541308)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if n == 0 {
		goto q
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = Fn1106(m, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		goto b
	}
	Z = Fn1278(m, l0, 1519559)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l2))+4))
	h = Fn1207(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		goto r
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ae = Fn1106(m, l0, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 1 <= ae {
		d = h
		goto h
	}
	b = 0
	c = h
	goto c
k:
	if l2 != 0 {
		goto g
	}
	B = Fn1278(m, l0, 9331319)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = base.B2i32(0 < B)
	goto d
l:
	z = Fn1278(m, l0, 1027098)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= z {
		goto g
	}
	j = 0
	goto d
m:
	f = l3 + 2
	goto n
o:
	O = Fn1278(m, l0, 1415649)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		goto b
	}
	goto p
h:
	ak = Fn1278(m, l0, 9359890)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = 0
	am = Fn1280(m, l0, f, 128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		b = e
		c = d
		goto c
	}
	if l1 != 0 {
		goto s
	}
	o = 9359917
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	ao = Fn1302(m, l0, 40047, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 1 {
		b = e
		c = d
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if q == 0 {
		goto u
	}
	aq = Fn4516(m, l0, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 1 <= aq {
		goto i
	}
	b = e
	c = d
	goto c
j:
	d = 0
	goto h
q:
	ai = Fn1278(m, l0, 1415639)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 1 {
		k = 0
		goto e
	}
	goto j
r:
	ag = Fn1278(m, l0, 970390)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 1 {
		k = 0
		goto e
	}
	goto j
s:
	o = 298644
	goto t
i:
	au = Fn1278(m, l0, 9359890)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn1280(m, l0, f, 128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = e
		c = d
		goto c
	}
	ay = Fn1278(m, l0, 40066)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 1 {
		b = e
		c = d
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if r == 0 {
		goto v
	}
	aA = Fn4516(m, l0, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 1 <= aA {
		goto f
	}
	b = e
	c = d
	goto c
u:
	as = Fn1278(m, l0, 1415626)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		b = e
		c = d
		goto c
	}
	goto i
f:
	aE = Fn1278(m, l0, 9359890)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = 1
	c = d
	goto c
v:
	aC = Fn1278(m, l0, 1415664)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 1 {
		b = e
		c = d
		goto c
	}
	goto f
	goto f
}
func Fn4676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, e, o, af, ag, F, ah, c, ai, G, q, r, H, J, K, aj i
	var L, ak, al, N, h, x, y, z, d, A, O, P, Q, C, am, s i
	var an, ao, D, R, ap, t, aq, ar, S, f, w, T, U, j, k, V i
	var W, g, X, Y, as, at, au, av, Z, aa, ab, ac, l, E, aw, ax i
	var ay, az, aA, aB, aC, ad, aD, aE, aF, aG, n i
	ae = m.G0
	e = ae - 16
	m.G0 = e
	o = -1
	if l1 < 1 {
		n = o
		goto b
	}
	if l3 < 1 {
		n = o
		goto b
	}
	if l4 < l3 {
		goto c
	}
	if 10 < l4 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 532353, 189, 1063044)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 4, 159, F, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = o
b:
	m.G0 = e + 16
	return n
d:
	c = Fn3730(m, l4, 532353, 193)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		n = o
		goto b
	}
	G = l2 + l3
	q = l3
	r = l4 + -1
e:
	if r == -1 {
		goto f
	}
	H = 0
	J = base.B2i32(q != H)
	K = G - J
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if q != 0 {
		goto g
	}
	L = H
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 1))) = b(L)
	G = K
	q = q - J
	r = r + -1
	goto e
a:
	return 0
f:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	al = i(*B(p.Add(a, u(c))))
	N = 0
	x = 2
	z = N
	A = N
	h = x
	y = z
	d = A
i:
	if l4 == h {
		goto j
	}
	O = -1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))))
	if P != 0 {
		goto k
	}
	Q = O
l:
	if P != 0 {
		goto m
	}
	C = y ^ O
n:
	am = m.G0
	s = am - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = C
	an = *I(p.Add(a, v(u(s))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = C ^ -1
	ao = *I(p.Add(a, v(u(s))+12))
	x = h + 1
	z = Q
	A = ao&d | an&h
	h = x
	y = z
	d = A
	goto i
g:
	L = aj
	goto h
j:
	D = l4 + -11
	R = (D - l1) & (10 - l4) >> 31
	ap = m.G0
	t = ap - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = R
	aq = *I(p.Add(a, v(u(t))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = R ^ -1
	ar = *I(p.Add(a, v(u(t))+12))
	S = ar&l1 | aq&D
	f = 1
o:
	if f < D {
		goto p
	}
	w = 0
	if ak&255 == 2 {
		goto q
	}
	T = w
r:
	if al&255 != 0 {
		goto s
	}
	U = T
t:
	j = l4 + (d ^ -1)
	if l1-j^j|(j^l1)^l1 < 0 {
		goto u
	}
	k = U
v:
	V = 0
	if V < S {
		goto w
	}
	W = V
x:
	g = w
y:
	if W == g {
		goto z
	}
	X = l0 + g
	Y = 255
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+g+11)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	au = Fn4677(m, (d-l4+1+g|j)>>31&k&Y, as, at)
	a = m.M
	av = au & Y
	*B(p.Add(a, u(X))) = b(av)
	g = g + 1
	goto y
k:
	Q = y
	goto l
m:
	C = 0
	goto n
z:
	Fn3736(m, c, l4, 532353, 263)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 532353, 270, 1063044)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 4, 159, ad, ad)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2570(m, k&1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = k
	aF = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = k ^ -1
	aG = *I(p.Add(a, v(u(e))+12))
	n = aG | aF&j
	goto b
p:
	Z = l4 - f
	aa = 11
	if aa < Z {
		goto A
	}
	ab = aa
B:
	if f&(d+-10) != 0 {
		goto C
	}
	ac = 0
D:
	l = c + 11
	E = ab + -11
E:
	if E == 0 {
		goto F
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	ay = Fn4677(m, ac&255, aw, ax)
	a = m.M
	az = ay & 255
	*B(p.Add(a, u(l))) = b(az)
	l = l + 1
	E = E + -1
	goto E
q:
	T = (9 - d | d) >> 31
	goto r
s:
	U = w
	goto t
u:
	k = w
	goto v
w:
	W = S
	goto x
A:
	ab = Z
	goto B
C:
	ac = -1
	goto D
F:
	f = f << 1
	goto o
}
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, R, e, S, T, f, g, h, U, V, j, k, l, n, o, q i
	var r, s, t, w, x, y, z, A, B, C, D, E, F, G, b, W i
	var X, Y, Z, aa, ab, ac, H, ad, ae, c, af, J, ag, ah, K, d i
	var ai, aj, ak, al, L, N, am, an, O, ao, ap, P i
	if l0 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 520340, 2702, 86091)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 11, 786690, e, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
e:
	Fn5499(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = f
	*I(p.Add(a, v(u(l0))+12)) = f
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	g = 72
	base.MemoryFill(m, l0+g, i(0), g)
	if l1 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 1646
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = h
	*I(p.Add(a, v(u(l0))+32)) = 1647
	*I(p.Add(a, v(u(l0))+28)) = 1648
	*I(p.Add(a, v(u(l0))+60)) = 1649
	*I(p.Add(a, v(u(l0))+56)) = 1650
	*I(p.Add(a, v(u(l0))+52)) = 1651
	*I(p.Add(a, v(u(l0))+48)) = 1652
	*I(p.Add(a, v(u(l0))+44)) = h
	*I(p.Add(a, v(u(l0))+40)) = 1653
	*I(p.Add(a, v(u(l0))+24)) = 1654
g:
	G = 1655
h:
	*I(p.Add(a, v(u(l0))+64)) = G
	b = Fn5521(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = b
	if b != 0 {
		goto i
	}
	L = 524301
	N = 2794
j:
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 520340, N, 86091)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 11, L, O, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	Fn5499(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	P = 0
k:
	return P
a:
	return 0
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = U
	V = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l0))+44)) = V
	j = *I(p.Add(a, v(u(l1))+28))
	if j != 0 {
		goto l
	}
	k = 1646
m:
	*I(p.Add(a, v(u(l0))+36)) = k
	l = *I(p.Add(a, v(u(l1))+24))
	if l != 0 {
		goto n
	}
	n = 1647
o:
	*I(p.Add(a, v(u(l0))+32)) = n
	o = *I(p.Add(a, v(u(l1))+20))
	if o != 0 {
		goto p
	}
	q = 1648
q:
	*I(p.Add(a, v(u(l0))+28)) = q
	r = *I(p.Add(a, v(u(l1))+16))
	if r != 0 {
		goto r
	}
	s = 1654
s:
	*I(p.Add(a, v(u(l0))+24)) = s
	t = *I(p.Add(a, v(u(l1))+32))
	if t != 0 {
		goto t
	}
	w = 1653
u:
	*I(p.Add(a, v(u(l0))+40)) = w
	x = *I(p.Add(a, v(u(l1))+40))
	if x != 0 {
		goto v
	}
	y = 1652
w:
	*I(p.Add(a, v(u(l0))+48)) = y
	z = *I(p.Add(a, v(u(l1))+44))
	if z != 0 {
		goto x
	}
	A = 1651
y:
	*I(p.Add(a, v(u(l0))+52)) = A
	B = *I(p.Add(a, v(u(l1))+48))
	if B != 0 {
		goto z
	}
	C = 1650
A:
	*I(p.Add(a, v(u(l0))+56)) = C
	D = *I(p.Add(a, v(u(l1))+52))
	if D != 0 {
		goto B
	}
	E = 1649
C:
	*I(p.Add(a, v(u(l0))+60)) = E
	F = *I(p.Add(a, v(u(l1))+56))
	if F != 0 {
		G = F
		goto h
	}
	goto g
l:
	k = j
	goto m
n:
	n = l
	goto o
p:
	q = o
	goto q
r:
	s = r
	goto s
t:
	w = t
	goto u
v:
	y = x
	goto w
x:
	A = z
	goto y
z:
	C = B
	goto A
B:
	E = D
	goto C
i:
	if l1 != 0 {
		goto D
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = X | 17
E:
	ab = Fn5509(m, l0, 84561)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+16))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	if ad != 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(H))+24))
	c = Fn5207(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = 0
	if c < J {
		K = J
		goto d
	}
	if 9 < u(c) {
		goto F
	}
	d = c*28 + 14760272
G:
	if d == 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aj = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4))) = ai
c:
	ak = Fn3573(m, 5, l0, l0+124)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		P = 1
		goto k
	}
	L = 524303
	N = 2822
	goto j
D:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Z = Fn5524(m, b, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	goto E
d:
	d = K
	goto G
F:
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17638564, 4)))
	ah = Fn4798(m, ag, c+-10)
	a = m.M
	K = ah
	goto d
}
func Fn5524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, T, U, c, b, f, d, V, g, W, X, w, x, Y, y, z i
	var Z, h, A, B, aa, C, k, D, E, F, G, H, ab, K, ac, ad i
	var ae, l, af, L, N, ag, O, ah, ai, aj, ak, n, P, Q, al, am i
	var R, o, S, an, q, ao, ap, aq, ar, r, as, s, at, au, av, e i
	var aw, ax j
	t = 1
	if l1 == 0 {
		e = t
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = T | U
	if c&16 == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
o:
	if c&8 != 0 {
		e = t
		goto c
	}
	b = c & 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = c & 2
	if d != 0 {
		goto p
	}
	if f == 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if V != 0 {
		goto s
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
q:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if g == 0 {
		goto d
	}
	if b != 0 {
		y = g
		goto t
	}
	x = g
u:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if Y != 0 {
		goto d
	}
	y = x
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = y
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if z == -1 {
		goto v
	}
	if b != 0 {
		goto w
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if Z != -1 {
		goto x
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = z
v:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if h == -1 {
		goto e
	}
	if b != 0 {
		C = h
		goto y
	}
	B = h
z:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aa != -1 {
		goto e
	}
	C = B
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = C
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k&2 != 0 {
		F = k
		goto A
	}
	D = k
B:
	E = D & -3
	*I(p.Add(a, v(u(l0))+20)) = E
	ax = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+8)) = ax
	F = E
A:
	if c&4 == 0 {
		H = F
		goto C
	}
	G = 0
	*I(p.Add(a, v(u(l0))+20)) = G
	H = G
C:
	ab = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l0))+20)) = H | ab
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if d != 0 {
		goto h
	}
	if K == 0 {
		goto D
	}
	if b != 0 {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if ac != 0 {
		goto E
	}
h:
	ad = Fn5525(m, l0, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto f
	}
	if d != 0 {
		goto F
	}
D:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if l == 0 {
		goto g
	}
	if b != 0 {
		O = l
		goto G
	}
	N = l
H:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ag != 0 {
		goto g
	}
	O = N
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = O
g:
	ah = *I(p.Add(a, v(u(l1))+44))
	if ah == 0 {
		goto i
	}
	if b != 0 {
		goto j
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if ai != 0 {
		goto I
	}
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn4796(m, aj, 1656)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, v(u(l0))+44)) = n
	P = *I(p.Add(a, v(u(l1))+44))
	if P == n {
		goto J
	}
	Q = Fn4779(m, P, 1657, 1656)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = Q
	if Q == 0 {
		e = n
		goto c
	}
J:
	if d == 0 {
		goto i
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	q = am
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	ap = Fn5527(m, l0, q, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto f
	}
	if d == 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	s = ar
l:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	au = Fn5528(m, l0, s, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
m:
	e = 1
c:
	return e
f:
	return 0
s:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if w == 0 {
		goto d
	}
	x = w
	goto u
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = W
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = aw
	X = *I(p.Add(a, v(u(l0))+20))
	D = X
	goto B
x:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if A == -1 {
		goto e
	}
	B = A
	goto z
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if r == 0 {
		goto m
	}
	if b != 0 {
		s = r
		goto l
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if as != 0 {
		goto m
	}
	s = r
	goto l
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if an != 0 {
		goto b
	}
	q = S
	goto k
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if o == 0 {
		goto b
	}
	if b != 0 {
		q = o
		goto k
	}
	S = o
	goto n
I:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if R != 0 {
		S = R
		goto n
	}
	goto b
E:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if L == 0 {
		goto g
	}
	N = L
	goto H
F:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = af
	goto j
a:
	return 0
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, j, f, r, s, P, Q, R, S, T, U, t, V, k, W, X i
	var g, Y, c, w, Z, aa, ab, ac, ad, ae, x, y, z, A, af, d i
	var ag, ah, C, D, ai, aj, ak, al, am, an, E, F, G, H, ao, n i
	var ap, l, e, b, J, aq, ar, as, K, at, au, av, aw, ax, ay, az i
	var aA, aB, L, N, aC, o, q, aD, h i
	O = m.G0
	j = O - 16
	m.G0 = j
	f = 0
	if l0 == f {
		h = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r != 0 {
		goto l
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(s) < 4 {
		goto m
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 522599, 722, 295925)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = R
	Fn2574(m, 57, 786691, 495287, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = f
b:
	m.G0 = j + 16
	return h
c:
	Fn1411(m, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = q
	goto b
f:
	Fn1721(m, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = L
	q = 0
	goto c
g:
	aq = i(*B(p.Add(a, v(u(l0))+8)))
	if aq&3 == 0 {
		goto n
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ar == 0 {
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if as == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if !(K < 1) {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = K
		at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
		*I(p.Add(a, v(u(b))+112)) = at + 1
	}
	au = *I(p.Add(a, v(u(l0))+36))
	if base.B2i32(au == 1) == 0 {
		goto o
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	*I(p.Add(a, v(u(e))+40)) = av | 4
p:
	ax = Fn1710(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 1 {
		goto d
	}
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*I(p.Add(a, v(u(b))+76)) = az & -61441
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	aB = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, v(u(b))+76)) = aB | aA
	o = l
	q = b
	goto c
h:
	ao = *I(p.Add(a, u(l0)))
	n = Fn1700(m, ao, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if n == 0 {
		h = f
		goto b
	}
	l = 0
	e = n + 8
	b = n
	J = 1
	goto g
e:
	X = *I(p.Add(a, u(l0)))
	g = Fn1722(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g == 0 {
		h = f
		goto b
	}
	c = g + 8
	w = *I(p.Add(a, v(u(l0))+4))
	if w == 0 {
		goto q
	}
	Z = Fn3424(m, c, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto i
	}
q:
	ab = *I(p.Add(a, v(u(l0))+24))
	ac = *I(p.Add(a, v(u(l0))+28))
	ad = Fn3416(m, c, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
	x = *I(p.Add(a, v(u(l0))+32))
	if x == -1 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if y != -1 {
		*I(p.Add(a, v(u(c))+24)) = y
	}
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if A != 0 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = af
		*I(p.Add(a, v(u(c))+44)) = A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = l2
	*I(p.Add(a, v(u(l0))+64)) = l1
	d = Fn1410(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 2915
		*I(p.Add(a, v(u(d))+4)) = l0
		*I(p.Add(a, u(d))) = 2
	}
	ah = i(*B(p.Add(a, v(u(l0))+8)))
	if ah&4 != 0 {
		goto s
	}
	F = 1
t:
	l = d
	e = c
	b = g
	J = F
	goto g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 3
	W = *I(p.Add(a, v(u(l0))+4))
	if W == 0 {
		H = r
		goto h
	}
	goto e
m:
	if s != 3 {
		goto e
	}
	T = *I(p.Add(a, v(u(l0))+4))
	if T != 0 {
		goto e
	}
	U = *I(p.Add(a, v(u(l0))+16))
	t = base.I32_rotl(U+-2048, i(22))
	if 6 < u(t) {
		k = 0
		goto u
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 9499248, 4)))
	k = V
u:
	*I(p.Add(a, v(u(l0))+12)) = k
	if k == 0 {
		h = f
		goto b
	}
	H = k
	goto h
a:
	return 0
k:
	L = G
	N = g
	goto f
i:
	G = 0
	goto k
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if z == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = z
	goto j
s:
	C = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, v(u(l0))+36))
	if D != 0 {
		goto v
	}
	ai = *I(p.Add(a, v(u(l0))+40))
	aj = Fn3298(m, g, C, ai, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = aj
w:
	if E < 1 {
		G = d
		goto k
	}
	F = 0
	goto t
v:
	al = *I(p.Add(a, v(u(l0))+20))
	am = Fn3296(m, g, D, C, al, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = am
	goto w
d:
	if J == 0 {
		o = l
		q = b
		goto c
	}
	L = l
	N = b
	goto f
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	*I(p.Add(a, v(u(e))+40)) = aw & -5
	goto p
}
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, K, L, N, O, P, Q, e, R, S, T, f, U, V, W, X i
	var g, Y, Z, aa, ab, h, ac, ad, ae, af, k, ag, w, ah, l, x i
	var ai, y, n, aj, c, ak, d, al, am, an, ao, z, A, o, ap, aq i
	var ar, as, q, at, B, C, au, av, aw, ax, ay, r, az, D, aA, b i
	var E, aB, s i
	var aC, F, aD, G, H, aE j
	_, _ = ak, aB
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		goto e
	}
	K = Fn9564(m, t)
	a = m.M
	if base.B2i32(K == 0) == 0 {
		s = 0
		goto c
	}
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if L == 1 {
		goto f
	}
	Fn7328(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+136))
	switch O {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
f:
	V = *I(p.Add(a, v(u(l0))+64))
	if u(l3) <= u(V) {
		goto i
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 528414, 649, 375452)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 181, g, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = g
b:
	E = *I(p.Add(a, u(l0)))
	if E == 0 {
		s = b
		goto c
	}
	aB = Fn9562(m, E)
	a = m.M
	s = b
c:
	return s
a:
	return 0
g:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 528414, 644, 375452)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 193, f, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = f
	goto b
h:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 528414, 640, 375452)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 192, e, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = e
	goto b
i:
	Z = *I(p.Add(a, v(u(l0))+68))
	if u(l2) <= u(Z) {
		goto j
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 528414, 654, 375452)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 196, h, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = h
	goto b
j:
	ad = *I(p.Add(a, v(u(l0))+92))
	if u(l6) <= u(ad) {
		goto k
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 528414, 658, 375452)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 184, k, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = k
	goto b
k:
	w = Fn9206(m)
	a = m.M
	ah = *I(p.Add(a, v(u(l0))+56))
	if w == ah {
		l = 0
		goto l
	}
	*I(p.Add(a, v(u(l0))+56)) = w
	l = 1
l:
	x = *I(p.Add(a, v(u(l0))+100))
	if x == 0 {
		n = l
		goto m
	}
	ai = *I(p.Add(a, v(u(l0))+96))
	if u(ai) < u(x) {
		goto n
	}
	y = 1
o:
	n = y
m:
	aC = *J(p.Add(a, v(u(l0))+112))
	if aC < 1 {
		d = n
		goto d
	}
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	F = 1000000000
	ak = Fn9115(m, 0, F, c+8)
	a = m.M
	aD = *J(p.Add(a, v(u(c))+8))
	G = base.I64_div_u_s(aD, F)
	m.G0 = c + 16
	H = *J(p.Add(a, v(u(l0))+104))
	if G < H {
		goto p
	}
	aE = *J(p.Add(a, v(u(l0))+112))
	if G-H < aE {
		d = n
		goto d
	}
p:
	d = 1
d:
	al = *I(p.Add(a, v(u(l0))+24))
	if al == 0 {
		A = d
		goto q
	}
	am = Fn7329(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+128))
	if am == ao {
		goto r
	}
	z = 1
s:
	A = z
q:
	if A|l4 != 0 {
		goto t
	}
	B = l5
	C = l6
u:
	au = *I(p.Add(a, v(u(l0))+20))
	av = m.T0[au].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, B, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+136)) = 2
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 528414, 695, 375452)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 191, r, r)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = r
	goto b
n:
	y = l
	goto o
r:
	z = d
	goto s
t:
	o = 0
	ap = Fn7330(m, l0, l4, o, o, l5, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		B = 0
		C = o
		goto u
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 528414, 686, 375452)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 197, q, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = q
	goto b
v:
	D = 1
	aA = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = aA + D
	b = D
	goto b
}
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, k, O, P, Q, R, S, t, T, d, U, V, W, X, l i
	var Y, Z, aa, ab, w, ac, ad, x, y, ae, af, z, ag, ah, ai, A i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, f, n, C, at, au, av i
	var aw, ax, ay, az, aA, e, D, o, E, F, q, aB, aC, aD, aE, r i
	var G, g, aF, s, H, h, J, K, L, aG, aH, aI, j i
	_ = aH
	N = m.G0
	c = N - 96
	m.G0 = c
	k = 1
	if l1 == 0 {
		j = k
		goto c
	}
	O = Fn9478(m, l1)
	a = m.M
	if u(O) < 50 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 528320, 181, 447803)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn2574(m, 57, 122, 330729, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	j = 0
c:
	m.G0 = c + 96
	return j
i:
	if l2 != 0 {
		t = l2
		goto j
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = S
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn2612(m, T, l1, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 528320, 189, 447803)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn2574(m, 57, 122, 483470, c+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto f
	}
a:
	return 0
k:
	l = Fn2821(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 < l {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 528320, 195, 447803)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l
	*I(p.Add(a, v(u(c))+32)) = l1
	Fn2574(m, 57, 122, 495261, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	Fn2603(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
l:
	w = Fn7454(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	y = 0
n:
	if y == 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 528320, 209, 447803)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 183, z, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
o:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if ah&2 != 0 {
		goto p
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 1))))
	if ai == 0 {
		goto h
	}
	A = l0 + 280
	aj = Fn2816(m, d, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 528320, 231, 447803)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = A
	*I(p.Add(a, v(u(c))+48)) = l1
	Fn2574(m, 57, 174, 185231, c+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	x = 1
	y = i(u(ad)>>(uint(x)%32)) & x
	goto n
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	Fn2608(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+332))
	Fn2603(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, v(u(l0))+276)) = f
	if w == f {
		goto b
	}
	n = l0 + 276
	C = l0 + 17
	at = Fn3780(m, c+68, C, 256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		g = f
		goto d
	}
	av = *I(p.Add(a, v(u(l0))+8))
	aw = Fn7842(m, c+68, -1, av, w)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		g = f
		goto d
	}
	ay = Fn3789(m, c+68)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		g = f
		goto d
	}
	if n != 0 {
		goto q
	}
r:
	e = c + 68
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if D != 0 {
		q = D
		goto s
	}
	o = 0
	E = *I(p.Add(a, u(e)))
	if E == o {
		r = o
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == 0 {
		r = o
		goto e
	}
	q = F
s:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if aB&1 == 0 {
		goto t
	}
	aC = *I(p.Add(a, v(u(e))+16))
	aD = *I(p.Add(a, v(u(e))+8))
	G = q + aC - aD
u:
	g = G
d:
	Fn3797(m, c+68)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if s == 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, C, g, s)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4))) = l
	*I(p.Add(a, v(u(l0))+332)) = d
	H = 0
	*I(p.Add(a, v(u(l0))+336)) = H
	h = H
v:
	J = l1 + h
	K = l0 + 280 + h
	if 49 == h {
		goto w
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if L != 0 {
		goto x
	}
w:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aG)
	aH = Fn9478(m, J)
	a = m.M
	j = k
	goto c
h:
	Fn2603(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = k
	goto c
q:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = aA
	goto r
e:
	G = r
	goto u
t:
	aE = *I(p.Add(a, v(u(e))+8))
	r = q + aE
	goto e
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	h = h + 1
	goto v
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, c, n, ab, ac, s, t, ad, ae, af, l, w, x, ag, ah, f i
	var o, ai, d, y, aj, ak, al, am, an, ao, z, ap, aq, A, C, ar i
	var as, D, at, au, E, g, av, aw, F, ax, ay, G, K, L, N, az i
	var O, q, aA, aB, P, aC, aD, aE, Q, aF, aG, R, S, T, U, V i
	var r, aH, W, X, aI, Y, e i
	var Z, aJ, aK j
	aa = m.G0
	c = aa - 240
	m.G0 = c
	n = Fn9170(m, l0, c+2)
	a = m.M
	if n == 0 {
		goto f
	}
	if n != 57 {
		goto g
	}
	ab = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2
	e = 0
a:
	m.G0 = c + 240
	return e
f:
	s = 0
	if l1 == s {
		goto b
	}
	t = 1
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643116, 1))))
	if ad&t != 0 {
		goto b
	}
	ae = 1
	*B(p.Add(a, k[1])) = b(ae)
	af = m.G0
	l = af - 32
	m.G0 = l
	w = 1
	x = Fn9172(m, w, w, 6, l+28)
	a = m.M
	if x == 0 {
		goto h
	}
	ag = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+28)), 0, 4))) = x
	f = -1
i:
	m.G0 = l + 32
	if f < 0 {
		E = t
		goto c
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = Z
	*I(p.Add(a, v(u(c))+224)) = 589824001
	o = c + 224
	ai = m.G0
	d = ai - 112
	m.G0 = d
	base.MemoryFill(m, d+2, i(0), i(110))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if y&65535 != 1 {
		goto j
	}
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aj)
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))))
	al = Fn9318(m, ak)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 4))) = am
k:
	z = Fn9179(m, f, d+2)
	a = m.M
	if z != 0 {
		goto l
	}
	A = 0
m:
	m.G0 = d + 112
	if -1 < A {
		goto n
	}
	C = Fn9118(m, f)
	a = m.M
	if C != 0 {
		goto o
	}
p:
	*I(p.Add(a, k[2])) = 1
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == 0 {
		goto q
	}
	base.MemoryFill(m, l1, i(0), g)
q:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	switch av + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*I(p.Add(a, u(l2))) = 16
	Y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(Y)
	e = Y
	goto a
g:
	ac = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+28)), 0, 4))) = n
	e = -1
	goto a
b:
	if l1 == 0 {
		e = s
		goto a
	}
	goto d
c:
	*I(p.Add(a, k[2])) = E
	goto d
h:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	f = ah
	goto i
n:
	as = Fn9170(m, f, c+112)
	a = m.M
	D = Fn9118(m, f)
	a = m.M
	if D != 0 {
		goto u
	}
v:
	au = i(*H(p.Add(a, v(u(c))+114)))
	E = base.B2i32(as != 0) | base.B2i32(au&65535 == 10275)
	goto c
e:
	A = -1
	goto m
w:
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = 65535
	goto e
j:
	if y&65535 != 3 {
		goto w
	}
	an = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(an)
	base.MemoryCopy(m, d+4, c+226, i(14))
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+18)), 0, 1))) = b(ao)
	goto k
l:
	ap = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+28)), 0, 4))) = z
	goto e
o:
	ar = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+28)), 0, 4))) = C
	goto p
u:
	at = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(at+28)), 0, 4))) = D
	goto v
t:
	aH = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 2))) = h(aH)
	W = c + 112 | 2
	base.MemoryCopy(m, W, c+4, i(108))
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 221, 1))) = b(X)
	aI = Fn9478(m, W)
	a = m.M
	*I(p.Add(a, u(l2))) = aI + 2
	e = X
	goto a
s:
	aA = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 2))) = h(aA)
	aB = i(*H(p.Add(a, v(u(c))+22)))
	P = 16
	aC = i(*H(p.Add(a, v(u(c))+24)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = aB<<(uint(P)%32) | aC
	aD = i(*H(p.Add(a, v(u(c))+26)))
	aE = i(*H(p.Add(a, v(u(c))+28)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = aD<<(uint(P)%32) | aE
	Q = i(*H(p.Add(a, v(u(c))+4)))
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 14761832, 4)))
	if aG == aF {
		U = Q
		goto x
	}
	R = 65535
	S = Q & R
	T = 8
	U = (S<<(uint(T)%32) | i(u(S)>>(uint(T)%32))) & R
x:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aJ
	*H(p.Add(a, v(u(c))+114)) = h(U)
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 8)))
	*J(p.Add(a, v(u(c))+120)) = aK
	V = 32
	if u(g) < u(V) {
		goto y
	}
	r = V
z:
	if r == 0 {
		goto A
	}
	base.MemoryCopy(m, l1, c+112, r)
A:
	*I(p.Add(a, u(l2))) = 32
	e = 0
	goto a
r:
	aw = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 2))) = h(aw)
	F = i(*H(p.Add(a, v(u(c))+4)))
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 14761832, 4)))
	if ay == ax {
		N = F
		goto B
	}
	G = 65535
	K = F & G
	L = 8
	N = (K<<(uint(L)%32) | i(u(K)>>(uint(L)%32))) & G
B:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 114, 2))) = h(N)
	az = *I(p.Add(a, v(u(c))+6))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = az
	O = 16
	if u(g) < u(O) {
		goto C
	}
	q = O
D:
	if q == 0 {
		goto E
	}
	base.MemoryCopy(m, l1, c+112, q)
E:
	*I(p.Add(a, u(l2))) = 16
	e = 0
	goto a
C:
	q = g
	goto D
y:
	r = g
	goto z
}
func Fn9156(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	a = m.Wasix_32v1.Thread_signal(m, l0, l1)
	return a & 65535
}
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, f, K, L, N, a, aD, e, g, O, P, Q, s, R, h, S i
	var T, U, t, V, W, X, j, Y, Z, aa, aE, w, k, ab, ac, ad i
	var A, aF, ae, C, af, ag, ah, D, ai, aj, ak, aG, x, al, am, l i
	var an, ao, ap, aH, y, n, aq, ar, as, E, at, aI, au, o, aJ, F i
	var G, av, H, aw, q, ax, ay, az, z, r, aA, aB, aC, J, c i
	_, _, _, _, _ = aD, aE, aF, aH, aJ
	d = 0
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = 24
	L = 65280
	N = 8
	a = *I(p.Add(b, u(l0)))
	aD = base.B2i32(a == -1794895138)
	if a == -1794895138 {
		goto b
	}
	e = f<<(uint(K)%32) | f&L<<(uint(N)%32) | (i(u(f)>>(uint(N)%32))&L | i(u(f)>>(uint(K)%32)))
c:
	if u(i(u(l1)>>2)) <= u(e) {
		c = d
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 24
	P = 65280
	Q = 8
	if a == -1794895138 {
		goto d
	}
	s = g<<(uint(O)%32) | g&P<<(uint(Q)%32) | (i(u(g)>>(uint(Q)%32))&P | i(u(g)>>(uint(O)%32)))
e:
	R = l1 - e<<2
	if u(R) <= u(s) {
		c = d
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = 24
	T = 65280
	U = 8
	if a == -1794895138 {
		goto f
	}
	t = h<<(uint(S)%32) | h&T<<(uint(U)%32) | (i(u(h)>>(uint(U)%32))&T | i(u(h)>>(uint(S)%32)))
g:
	if u(R) <= u(t) {
		c = d
		goto a
	}
	if (t|s)&3 != 0 {
		c = d
		goto a
	}
	V = l0 + s&-4
	W = e & -2
	X = V + W<<2
	j = *I(p.Add(b, base.MemoryEA(m, v(u(X+4)), 0, 4)))
	Y = 24
	Z = 65280
	aa = 8
	aE = base.B2i32(a == -1794895138)
	if a == -1794895138 {
		goto h
	}
	w = j<<(uint(Y)%32) | j&Z<<(uint(aa)%32) | (i(u(j)>>(uint(aa)%32))&Z | i(u(j)>>(uint(Y)%32)))
i:
	if u(l1) <= u(w) {
		c = d
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(X)), 0, 4)))
	ab = 24
	ac = 65280
	ad = 8
	if a == -1794895138 {
		goto j
	}
	A = k<<(uint(ab)%32) | k&ac<<(uint(ad)%32) | (i(u(k)>>(uint(ad)%32))&ac | i(u(k)>>(uint(ab)%32)))
k:
	if u(l1-w) <= u(A) {
		c = d
		goto a
	}
	aF = base.B2i32(a == -1794895138)
	ae = i(u(e) >> 1)
	C = e
	af = w
	ag = A
	ah = ae
	D = ae
	ai = 0
	aj = W
l:
	ak = l0 + af
	aG = i(*B(p.Add(b, base.MemoryEA(m, v(u(ak+ag)), 0, 1))))
	if aG == 0 {
		goto m
	}
	return 0
a:
	return c
b:
	e = f
	goto c
d:
	s = g
	goto e
f:
	t = h
	goto g
h:
	w = j
	goto i
j:
	A = k
	goto k
n:
	c = o
	goto a
m:
	x = Fn9471(m, l2, ak)
	b = m.M
	if x != 0 {
		goto o
	}
	al = 2
	am = l0 + i(u(t)>>2)<<(uint(al)%32) + aj<<(uint(al)%32)
	l = *I(p.Add(b, base.MemoryEA(m, v(u(am+4)), 0, 4)))
	an = 24
	ao = 65280
	ap = 8
	aH = base.B2i32(a == -1794895138)
	if a == -1794895138 {
		goto p
	}
	y = l<<(uint(an)%32) | l&ao<<(uint(ap)%32) | (i(u(l)>>(uint(ap)%32))&ao | i(u(l)>>(uint(an)%32)))
q:
	if u(y) < u(l1) {
		goto r
	}
	return 0
o:
	if C != 1 {
		goto s
	}
	return 0
r:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(am)), 0, 4)))
	aq = 24
	ar = 65280
	as = 8
	if a == -1794895138 {
		goto t
	}
	E = n<<(uint(aq)%32) | n&ar<<(uint(as)%32) | (i(u(n)>>(uint(as)%32))&ar | i(u(n)>>(uint(aq)%32)))
u:
	if u(l1-y) <= u(E) {
		c = 0
		goto a
	}
	at = l0 + y
	aI = i(*B(p.Add(b, base.MemoryEA(m, v(u(at+E)), 0, 1))))
	if aI != 0 {
		goto v
	}
	au = at
w:
	return au
p:
	y = l
	goto q
t:
	E = n
	goto u
v:
	au = 0
	goto w
s:
	o = 0
	aJ = base.B2i32(x < o)
	if x < o {
		goto x
	}
	F = ah
y:
	if x < o {
		goto z
	}
	G = C - D
A:
	av = i(u(G) >> 1)
	H = F + av
	aw = V + H<<3
	q = *I(p.Add(b, base.MemoryEA(m, v(u(aw+4)), 0, 4)))
	ax = 24
	ay = 65280
	az = 8
	if a == -1794895138 {
		goto B
	}
	z = q<<(uint(ax)%32) | q&ay<<(uint(az)%32) | (i(u(q)>>(uint(az)%32))&ay | i(u(q)>>(uint(ax)%32)))
C:
	if u(l1) <= u(z) {
		c = o
		goto a
	}
	r = *I(p.Add(b, base.MemoryEA(m, v(u(aw)), 0, 4)))
	aA = 24
	aB = 65280
	aC = 8
	if a == -1794895138 {
		goto D
	}
	J = r<<(uint(aA)%32) | r&aB<<(uint(aC)%32) | (i(u(r)>>(uint(aC)%32))&aB | i(u(r)>>(uint(aA)%32)))
E:
	if u(J) < u(l1-z) {
		C = G
		af = z
		ag = J
		ah = H
		D = av
		ai = F
		aj = H << 1
		goto l
	}
	goto n
x:
	F = ai
	goto y
z:
	G = D
	goto A
B:
	z = q
	goto C
D:
	J = r
	goto E
}
func Fn9319(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, Q, R, S, T, U, V, W, h, X, aL, n, aM, aN, Y i
	var Z, o, q, r, aa, s, t, w, j, x, ab, ac, H, f, ad, d i
	var ae, b, c, aO, af, aP, ag, aQ, ah, aR, ai, aj, aS, ak, al, aT i
	var am, an, aU, ao, ap, aV, aq, ar, as, aW, at, au, av, aX, aw, ax i
	var ay, aY, az, J, k, y, aZ, aA, z, A, C, aB, D, E, F, K i
	var aC, aD, a0, aE, a1, g, a2, a3, a4, L, N, O, aF, aG, aH, aI i
	var aJ, P, aK, a5, G i
	l = 0
	e = Fn9478(m, l0)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17643924, 4)))
	if Q == l {
		G = l
		goto a
	}
	if 12 <= u(e) {
		goto n
	}
	R = -1640531527
	f = R
	ad = -17973521
	d = R
	ae = e
	b = l0
o:
	c = ad + e
	switch ae + -1 {
	case 0:
		aw = f
		ax = d
		ay = c
		goto c
	case 1:
		at = f
		au = d
		av = c
		goto d
	case 2:
		aq = f
		ar = d
		as = c
		goto e
	case 3:
		ao = d
		ap = c
		goto f
	case 4:
		am = d
		an = c
		goto g
	case 5:
		ak = d
		al = c
		goto h
	case 6:
		ai = d
		aj = c
		goto i
	case 7:
		ah = c
		goto j
	case 8:
		ag = c
		goto k
	case 9:
		af = c
		goto l
	case 10:
		goto p
	default:
		az = f
		J = d
		k = c
	}
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aA = 13
	z = az - (k + J) ^ i(u(k)>>(uint(aA)%32))
	A = J - (k + z) ^ z<<8
	C = k - (z + A) ^ i(u(A)>>(uint(aA)%32))
	aB = 12
	D = z - (A + C) ^ i(u(C)>>(uint(aB)%32))
	E = A - (C + D) ^ D<<16
	F = C - (D + E) ^ i(u(E)>>5)
	K = D - (E + F) ^ i(u(F)>>3)
	aC = E - (F + K) ^ K<<10
	aD = F - (K + aC) ^ i(u(aC)>>15)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+aD&(a0+-1)*aB)), 0, 4)))
	if aE == 0 {
		G = l
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	g = aE - a1
r:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if a2 != aD {
		goto b
	}
	a3 = *I(p.Add(a, v(u(g))+36))
	if a3 != e {
		goto b
	}
	a4 = *I(p.Add(a, v(u(g))+32))
	L = 0
	if e == L {
		P = L
		goto m
	}
	N = a4
	O = l0
	aF = e
s:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aG != aH {
		goto t
	}
	aI = 1
	aJ = aF + -1
	if aJ != 0 {
		N = N + aI
		O = O + aI
		aF = aJ
		goto s
	}
	P = L
m:
	if P != 0 {
		goto b
	}
	G = g
a:
	return G
n:
	S = -1640531527
	T = S
	U = -17973521
	V = S
	W = e
	h = l0
u:
	X = 8
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h+X)), 0, 4)))
	n = aL + U
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	Y = aN + V
	Z = 13
	o = aM + T - (n + Y) ^ i(u(n)>>(uint(Z)%32))
	q = Y - (n + o) ^ o<<(uint(X)%32)
	r = n - (o + q) ^ i(u(q)>>(uint(Z)%32))
	aa = 12
	s = o - (q + r) ^ i(u(r)>>(uint(aa)%32))
	t = q - (r + s) ^ s<<16
	w = r - (s + t) ^ i(u(t)>>5)
	j = s - (t + w) ^ i(u(w)>>3)
	x = t - (w + j) ^ j<<10
	ab = w - (j + x) ^ i(u(x)>>15)
	ac = h + aa
	H = W + -12
	if 11 < u(H) {
		T = j
		U = ab
		V = x
		W = H
		h = ac
		goto u
	}
	f = j
	ad = ab
	d = x
	ae = H
	b = ac
	goto o
c:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	az = aw + aY
	J = ax
	k = ay
	goto q
d:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	aw = aX<<8 + at
	ax = au
	ay = av
	goto c
e:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	at = aW<<16 + aq
	au = ar
	av = as
	goto d
f:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aq = aV<<24 + f
	ar = ao
	as = ap
	goto e
g:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	ao = am + aU
	ap = an
	goto f
h:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	am = aT<<8 + ak
	an = al
	goto g
i:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	ak = aS<<16 + ai
	al = aj
	goto h
j:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	ai = aR<<24 + d
	aj = ah
	goto i
k:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	ah = aQ<<8 + ag
	goto j
l:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
	ag = aP<<16 + af
	goto k
p:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	af = aO<<24 + c
	goto l
b:
	aK = *I(p.Add(a, v(u(g))+28))
	if aK == 0 {
		G = l
		goto a
	}
	a5 = *I(p.Add(a, v(u(y))+20))
	g = aK - a5
	goto r
t:
	P = aG - aH
	goto m
}
func Fn10676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, S, c, T, e, d, U, V, W, X, Y, Z, aa, ab, l, n i
	var g, x, o, ac, y, ad, z, A, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, C, D, E, ao, ap, h, aq, ar, as, F, at, G, au, H i
	var q, av, aw, ax, ay, K, az, aA, L, aB, aC, aD, aE, r, s, j i
	var N, t, aF, O, aG, P, Q, aH, aI, aJ, aK, aL, R, aM, aN, f i
	_, _, _, _, _ = am, ao, av, ax, az
	w = 0
	S = m.G0
	c = S - 608
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = w
	*I(p.Add(a, v(u(c))+44)) = 9
	*B(p.Add(a, v(u(c))+48)) = b(w)
	*J(p.Add(a, v(u(c))+36)) = 1
	*I(p.Add(a, v(u(c))+52)) = c + 56
	T = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	d = Fn28815(m, 20, l1, l2, l3, c+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1042, 1))))
	if W != 0 {
		goto d
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1434, 1))))
	if X&96 == 0 {
		goto d
	}
	Y = Fn25226(m, c+92, 512, l1, l2, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = Y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	l = 1366
	n = 0
	g = -40
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	if l < o {
		goto e
	}
	if x+o <= l {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	y = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+(l-o)<<(uint(y)%32)+n<<(uint(y)%32))), 0, 4)))
	A = ad
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 644, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	*I(p.Add(a, v(u(c))+24)) = ae
	*I(p.Add(a, v(u(c))+16)) = 313876
	*I(p.Add(a, v(u(c))+20)) = c + 92
	Fn25222(m, e, 1, 1366, A, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d != 8 {
		goto n
	}
	ai = Fn10675(m, l0, c+36)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
b:
	m.G0 = c + 608
	return f
f:
	f = 7
	goto b
g:
	f = 2
	goto b
c:
	aM = Fn10675(m, l0, c+36)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		f = aM
		goto b
	}
a:
	return 0
d:
	switch d + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	K = 8
	if d == K {
		goto q
	}
	az = Fn10675(m, l0, c+36)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if d&16 != 0 {
		f = K
		goto b
	}
r:
	if d&12 != 0 {
		goto f
	}
	if d&1 != 0 {
		goto g
	}
	if d&2 != 0 {
		goto s
	}
	L = 7
t:
	f = L
	goto b
u:
	A = 433701
	goto m
e:
	z = g + 4
	if z != 0 {
		n = x + n
		g = z
		goto l
	}
	goto u
n:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if ak == 0 {
		goto h
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if al&1 != 0 {
		goto h
	}
	am = Fn10675(m, l0, c+36)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	if d&16 != 0 {
		f = 8
		goto b
	}
	if d&12 != 0 {
		goto f
	}
	if d&1 != 0 {
		goto g
	}
	if d&2 != 0 {
		goto v
	}
	C = 7
w:
	f = C
	goto b
v:
	C = 3
	goto w
q:
	aB = Fn25226(m, c+92, 512, l1, l2, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = aB
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 52, 4)))
	r = 1366
	s = 0
	j = -40
x:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[3]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[4]))), 0, 4)))
	if r < t {
		goto i
	}
	if N+t <= r {
		goto i
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	O = 2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+(r-t)<<(uint(O)%32)+s<<(uint(O)%32))), 0, 4)))
	Q = aG
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 644, 4)))
	*I(p.Add(a, v(u(c))+12)) = aJ
	*I(p.Add(a, v(u(c))+8)) = aH
	*I(p.Add(a, u(c))) = 313876
	*I(p.Add(a, v(u(c))+4)) = c + 92
	Fn25222(m, e, 1, 1366, Q, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(c))+52))
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = R
	*B(p.Add(a, v(u(c))+48)) = b(R)
	*J(p.Add(a, v(u(c))+36)) = 1
	goto c
j:
	ax = Fn10675(m, l0, c+36)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto r
o:
	q = 0
	av = Fn10626(m, l0, q, 1265, 1, q, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto j
p:
	D = 1
	E = 0
	ao = Fn10626(m, l0, D, 1264, D, E, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = c + 36
	aq = i(*B(p.Add(a, v(u(c))+48)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	as = i(*B(p.Add(a, v(u(l0))+145)))
	Fn52017(m, ar, as, h)
	a = m.M
	if aq == 0 {
		goto z
	}
	F = 1
	at = i(*B(p.Add(a, v(u(l0))+144)))
	if at != F {
		H = F
		goto A
	}
	G = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = G
	*J(p.Add(a, u(h))) = 1
	H = G
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(H)
z:
	goto j
s:
	L = 3
	goto t
k:
	Q = 433701
	goto y
i:
	P = j + 4
	if P != 0 {
		s = N + s
		j = P
		goto x
	}
	goto k
	goto k
}
func Fn15108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, c, w, x, d, k, y, W, X, z, Y, Z, A, C, e, l i
	var n, aa, ab, D, o, ac, f, ad, g, ae, E, af, F, ag, ah, G i
	var H, ai, aj, ak, al, am, an, h, ao, K, ap, L, aq, ar, as, at i
	var au, av, aw, ax, N, ay, az, aA, O, aB, aC, aD, aE, aF, aG, aH i
	var P, aI, aJ, aK, aL, aM, aN, Q, aO, aP, R, aQ, T, q, U, r i
	var s, aR, t i
	var aS j
	_, _, _, _, _, _, _, _, _, _, _, _ = W, Y, aa, ae, ag, ai, ak, ao, ar, aw, aG, aK
	V = m.G0
	c = V - 32
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = l1 + 4
	if w == x {
		goto c
	}
	d = w
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(y)
	*I(p.Add(a, v(u(c))+24)) = y
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	W = Fn28764(m, c+12, 1529709, 6)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 233257023
	if k&z != z {
		goto e
	}
	Y = Fn28764(m, c+12, 806173, 14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	ak = Fn28764(m, c+12, 1531814, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	an = *I(p.Add(a, v(u(d))+16))
	h = i(*S(p.Add(a, v(u(d))+27)))
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto f
	}
	K = d + 16
g:
	ap = *I(p.Add(a, v(u(d))+20))
	if h < 0 {
		goto h
	}
	L = h
i:
	Fn26873(m, am, c+12, K, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn28764(m, c+12, 1531693, 6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn15772(m, at, au, c+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if k&1024 == 0 {
		goto j
	}
	aw = Fn28764(m, c+12, 846785, 18)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 88, 4)))
	m.T0[az].(func(*base.Module, i))(m, N)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+8))
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, v(u(c))+16))
	aD = *I(p.Add(a, v(u(c))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 48, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, O, aB, aC, aD)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 92, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, P)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aP = i(*B(p.Add(a, v(u(c))+28)))
	if aP != 1 {
		goto k
	}
	R = 0
	*I(p.Add(a, v(u(c))+24)) = R
	*B(p.Add(a, v(u(c))+28)) = b(R)
	aQ = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aQ)
	a = m.M
k:
	T = *I(p.Add(a, v(u(d))+4))
	if T == 0 {
		goto l
	}
	q = T
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if U != 0 {
		q = U
		goto m
	}
	t = q
n:
	if t != x {
		d = t
		goto d
	}
c:
	m.G0 = c + 32
	return
a:
	aM = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aN != 1 {
		goto o
	}
	Q = 0
	*I(p.Add(a, v(u(c))+24)) = Q
	*B(p.Add(a, v(u(c))+28)) = b(Q)
	aO = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aO)
	a = m.M
o:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return
e:
	A = k & -1025
	if A == 0 {
		goto p
	}
	C = 0
	e = 1
	l = C
	n = C
q:
	if 233257023 < u(e) {
		goto b
	}
	if e&A == 0 {
		G = n
		goto r
	}
	if n == 0 {
		goto s
	}
	aa = Fn28764(m, c+12, 1553880, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
s:
	D = 12
	o = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	f = ac + l*D
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	ae = base.B2i32(g < o)
	if g < o {
		goto t
	}
	E = f
u:
	af = *I(p.Add(a, v(u(f))+4))
	if g < o {
		goto v
	}
	F = g
w:
	ag = Fn28764(m, c+D, E, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = 1
r:
	H = 1
	e = e << (uint(H) % 32)
	l = l + H
	n = G
	goto q
p:
	ai = Fn28764(m, c+12, 945989, 5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
t:
	E = ad
	goto u
v:
	F = af
	goto w
f:
	K = an
	goto g
h:
	L = ap
	goto i
l:
	r = d
x:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != aR {
		r = s
		goto x
	}
	t = s
	goto n
}
func Fn16793(m *base.Module, l0 int32) {
	a := m.M
	var R, c, S, t, T, w, U, V, f, W, X, Y, Z, e, x, aa i
	var ab, ac, ad, ae, af, y, g, ag, ah, n, ai, aj, ak, al, am, z i
	var an, ao, A, C, o, E, F, G, ap, H, K, aq, L, ar, as, h i
	var at, au, N, av, aw, ax, ay, az, O, aA, P, aB, aC, aD, aE, aF i
	var aG, j, q, aH, aI, aJ, aK, aL, aM, aN, aO, aP, k, r, aQ, aR i
	var aS, aT, aU i
	var Q, aV, s, l d
	_, _ = ax, aO
	R = m.G0
	c = R - 112
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if S != 4 {
		goto h
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = t
	*I(p.Add(a, v(u(c))+64)) = 9
	*B(p.Add(a, v(u(c))+68)) = b(t)
	*J(p.Add(a, v(u(c))+56)) = 1
	*I(p.Add(a, v(u(c))+72)) = c + 76
	T = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 152, 4)))
	f = m.T0[V].(func(*base.Module, i, i) i)(m, w, c+56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 106, 1))))
	if Z != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+112))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if x == 0 {
		goto i
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aa&ab == 0 {
		goto c
	}
f:
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 40, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, e, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+112))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if r == 0 {
		goto j
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	aS = aQ & (aR ^ -1)
	*B(p.Add(a, u(r))) = b(aS)
b:
	m.G0 = c + 112
	return
h:
	az = *I(p.Add(a, v(u(l0))+112))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	aA = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 128, 4)))
	aV = m.T0[aC].(func(*base.Module, i) d)(m, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+116))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 106, 1))))
	if aG != 0 {
		l = Q
		goto d
	}
	s = base.F64_add(Q, aV)
	j = *I(p.Add(a, v(u(l0))+112))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if q == 0 {
		goto k
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 106, 1))))
	aJ = aH & (aI ^ -1)
	*B(p.Add(a, u(q))) = b(aJ)
	l = s
d:
	*D(p.Add(a, u(O))) = l
	goto b
a:
	return
c:
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(y)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
	g = l0 + 224
	ag = *I(p.Add(a, u(e)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 72, 4)))
	n = m.T0[ah].(func(*base.Module, i, i) i)(m, e, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if aj != ak {
		goto l
	}
	al = Fn52036(m, f, n, g)
	a = m.M
	z = al
m:
	an = Fn28811(m, g, 30, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 1))))
	if an&2 != 0 {
		goto n
	}
	if A&1 != 0 {
		goto g
	}
e:
	N = *I(p.Add(a, v(u(l0))+112))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, N, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
i:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ac != 1 {
		goto o
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if ad != 0 {
		goto f
	}
	goto c
o:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 1690, 1))))
	if af != 0 {
		goto f
	}
	goto c
l:
	am = Fn52037(m, f, n, g)
	a = m.M
	z = am
	goto m
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	ap = *I(p.Add(a, v(u(l0))+224))
	H = 8
	K = 9
	aq = base.I32_div_s(ap+H, K)
	L = 2
	ar = *I(p.Add(a, v(u(l0))+228))
	as = base.I32_div_s(ar+H, K)
	h = G
p:
	if u(G+aq<<(uint(L)%32)+as<<(uint(L)%32)) <= u(h) {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if at == 0 {
		h = h + 4
		goto p
	}
	goto e
n:
	*I(p.Add(a, v(u(l0))+224)) = 65
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 99
	o = 4
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+o)), 0, 4))) = 999999999
	E = o + 4
	if E != 32 {
		o = E
		goto r
	}
	F = 0
	*I(p.Add(a, v(u(l0))+228)) = F
	if A&1 == F {
		goto e
	}
	goto g
q:
	au = 0
	*B(p.Add(a, v(u(l0))+236)) = b(au)
	goto e
k:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 1))))
	if aK != 1 {
		l = s
		goto d
	}
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 17, 1))) = b(aL)
	l = s
	goto d
j:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if aT != 1 {
		goto b
	}
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(aU)
	goto b
}
func Fn18682(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var Y, b, C, o, q, D, r, c, Z, aa, ab, k, ac, E, ad, F i
	var ae, af, s, ag, ah, ai, G, aj, ak, al, am, an, ao, ap, aq, ar i
	var l, as, H, at, J, au, av, t, aw, ax, ay, K, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, L, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY i
	var e, N, O, g, w, x, P, Q, R, y, z, h, T, U, n, V d
	var aZ, A d
	var f, W, X, B, a0, a1, a2 j
	_, _, _, _, _, _, _ = ac, ak, as, aA, aO, aV, aX
	Y = m.G0
	b = Y - 160
	m.G0 = b
	e = base.F64_abs(l1)
	f = base.I64_reinterpret_f64(e)
	if 4503599627370495 < f {
		goto i
	}
	if base.F64_ne(e, d(0)) != 0 {
		goto j
	}
	n = base.F64_div(d(-1), base.F64_mul(e, e))
c:
	V = d(3)
	r = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(n, V)), V))
	aZ = Fn9793(m, d(10), base.F64_convert_i32_s(r))
	a = m.M
	c = Fn15420(m, b+20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = base.F64_div(l1, aZ)
	if base.F64_lt(base.F64_add(A, d(0.5)), d(1000)) == 0 {
		goto k
	}
	Fn18683(m, b+8, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	ac = base.B2i32(k < 0)
	if k < 0 {
		goto l
	}
	E = b + 8
m:
	ad = *I(p.Add(a, v(u(b))+12))
	if k < 0 {
		goto n
	}
	F = k
o:
	ae = Fn9639(m, c, E, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	s = Fn9639(m, ae, 441262, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-12)), 0, 4)))
	G = s + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(G))+4)) = aj | 2048
	ak = Fn8117(m, s, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	aJ = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < aJ {
		goto e
	}
	aK = *I(p.Add(a, v(u(b))+8))
	aL = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
e:
	Fn15195(m, l0, c+4, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = L
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aQ)), 0, 4))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < aS {
		goto p
	}
	aT = *I(p.Add(a, v(u(c))+36))
	aU = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
p:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	aV = Fn8423(m, c+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn8075(m, c+56)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.G0 = b + 160
	return
h:
	n = U
	goto c
f:
	D = q + 614242
	N = base.F64_convert_i32_s(o + i(u(D)>>20))
	O = base.F64_mul(N, d(0.30102999566361177))
	g = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(D&1048575+1072079006)<<32|B&4294967295), d(-1))
	w = base.F64_mul(g, base.F64_mul(g, d(0.5)))
	x = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(g, w)) & -4294967296)
	P = d(0.4342944818781689)
	Q = base.F64_mul(x, P)
	R = base.F64_add(O, Q)
	y = base.F64_div(g, base.F64_add(g, d(2)))
	z = base.F64_mul(y, y)
	h = base.F64_mul(z, z)
	T = base.F64_add(base.F64_mul(y, base.F64_add(w, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(z, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_sub(base.F64_sub(g, x), w))
	U = base.F64_add(R, base.F64_add(base.F64_add(Q, base.F64_sub(O, R)), base.F64_add(base.F64_mul(T, P), base.F64_add(base.F64_mul(N, d(3.694239077158931e-13)), base.F64_mul(base.F64_add(T, x), d(2.5082946711645275e-11))))))
	goto h
q:
	X = base.I64_reinterpret_f64(base.F64_mul(e, d(1.8014398509481984e+16)))
	B = X
	o = -1077
	q = base.I32_wrap_i64(j(v(X) >> 32))
	goto f
i:
	if 9218868437227405311 < v(f) {
		U = e
		goto h
	}
	C = -1023
	W = j(v(f) >> 32)
	if W == 1072693248 {
		goto r
	}
	B = f
	o = C
	q = base.I32_wrap_i64(W)
	goto f
j:
	if -1 < f {
		goto q
	}
	n = base.F64_div(base.F64_sub(e, e), d(0))
	goto c
r:
	if base.I32_wrap_i64(f) != 0 {
		B = f
		o = C
		q = 1072693248
		goto f
	}
	n = d(0)
	goto c
a:
	return
b:
	aN = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = Fn15421(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
k:
	Fn18683(m, b+8, base.F64_div(A, d(1000)))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	as = base.B2i32(l < 0)
	if l < 0 {
		goto s
	}
	H = b + 8
t:
	at = *I(p.Add(a, v(u(b))+12))
	if l < 0 {
		goto u
	}
	J = l
v:
	au = Fn9639(m, c, H, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	t = Fn9639(m, au, 441262, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+-12)), 0, 4)))
	K = t + ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(K))+4)) = az | 2048
	aA = Fn8117(m, t, r+3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	aG = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < aG {
		goto e
	}
	aH = *I(p.Add(a, v(u(b))+8))
	aI = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
	goto e
d:
	am = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < an {
		goto w
	}
	ao = *I(p.Add(a, v(u(b))+8))
	ap = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto b
l:
	E = ab
	goto m
n:
	F = ad
	goto o
g:
	aC = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aD {
		goto x
	}
	aE = *I(p.Add(a, v(u(b))+8))
	aF = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
s:
	H = ar
	goto t
u:
	J = at
	goto v
}
func Fn19501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, e, af, A, C, D, E, ag, ah, c, ai, F, aj, ak, G, K i
	var al, am, an, L, q, ao, ap, r, aq, N, s, ar, O, as, at, P i
	var Q, au, av, aw, R, t, ax, ay, w, az, S, x, aA, aB, d, aC i
	var T, aD, aE, U, aF, l, V, aG, aH, aI, W, y, aJ, aK, aL, X i
	var Y, n, o i
	var f, aM, aN, Z, aa, g, aO, aP, ab, ac, k, aQ, aR, ad, z j
	ae = m.G0
	e = ae - 32
	m.G0 = e
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	C = *I(p.Add(a, v(u(l3))+24))
	if A == C {
		goto c
	}
	D = A - C
	if u(D) < 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = af
	E = 0
	Fn52178(m, 1582, E, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = E
b:
	m.G0 = e + 32
	return o
d:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, ah, 9685386)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != 1 {
		goto e
	}
	if c == 0 {
		o = c
		goto b
	}
	F = e + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = f
	aj = *I(p.Add(a, v(u(l3))+20))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	G = 2
	K = *I(p.Add(a, v(u(l3))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<(uint(G)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+K&255<<(uint(G)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	an = 12
	aN = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+an)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	L = 15060140
	*I(p.Add(a, v(u(c))+44)) = L
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = L
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	ao = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ao)
	ap = 256
	*H(p.Add(a, v(u(c))+96)) = h(ap)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = f
	aq = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aq&4096 != 0 {
		goto f
	}
	N = 3
g:
	*I(p.Add(a, v(u(c))+52)) = N
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = Z
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aa
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = am
	ar = 12
	*B(p.Add(a, v(u(c))+98)) = b(ar)
	*I(p.Add(a, u(c))) = 9808048
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aa
	o = c
	goto b
a:
	return 0
e:
	if c == 0 {
		goto h
	}
	O = e + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = g
	as = *I(p.Add(a, v(u(l3))+20))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	P = 2
	Q = *I(p.Add(a, v(u(l3))+24))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+at<<(uint(P)%32)+i(u(Q)>>6)&67108860)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+Q&255<<(uint(P)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	aw = 12
	aP = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aw)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	R = 15060140
	*I(p.Add(a, v(u(c))+44)) = R
	t = 0
	*B(p.Add(a, v(u(c))+40)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(c))+32)) = R
	*I(p.Add(a, v(u(c))+28)) = t
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	ax = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ax)
	ay = 256
	*H(p.Add(a, v(u(c))+96)) = h(ay)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	w = 1
	*B(p.Add(a, v(u(c))+76)) = b(w)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(w)
	*J(p.Add(a, v(u(c))+56)) = g
	az = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if az&4096 != 0 {
		goto i
	}
	S = 3
j:
	*I(p.Add(a, v(u(c))+52)) = S
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	x = 1
	*I(p.Add(a, v(u(c))+136)) = x
	*B(p.Add(a, v(u(c))+132)) = b(x)
	*I(p.Add(a, v(u(c))+128)) = x
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = av
	aA = 12
	*B(p.Add(a, v(u(c))+98)) = b(aA)
	*I(p.Add(a, u(c))) = 9808048
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
h:
	aB = *I(p.Add(a, v(u(l1))+12))
	d = Fn9693(m, 192, aB, 9685386)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	T = e + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = k
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	U = 2
	aF = *I(p.Add(a, v(u(l3))+24))
	l = 1
	V = aF + l
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aD+aE<<(uint(U)%32)+i(u(V)>>6)&67108860)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+V&255<<(uint(U)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aQ
	aI = 12
	aR = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aI)), 0, 8))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	W = 15060140
	*I(p.Add(a, v(u(d))+44)) = W
	y = 0
	*B(p.Add(a, v(u(d))+40)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = y
	*I(p.Add(a, v(u(d))+32)) = W
	*I(p.Add(a, v(u(d))+28)) = y
	*J(p.Add(a, v(u(d))+20)) = k
	*I(p.Add(a, u(d))) = 9948048
	aJ = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aJ)
	aK = 256
	*H(p.Add(a, v(u(d))+96)) = h(aK)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = k
	*B(p.Add(a, v(u(d))+76)) = b(l)
	*J(p.Add(a, v(u(d))+68)) = k
	*B(p.Add(a, v(u(d))+64)) = b(l)
	*J(p.Add(a, v(u(d))+56)) = k
	aL = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aL&4096 != 0 {
		goto l
	}
	X = 3
m:
	*I(p.Add(a, v(u(d))+52)) = X
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ad
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = z
	Y = 1
	*I(p.Add(a, v(u(d))+136)) = Y
	*B(p.Add(a, v(u(d))+132)) = b(Y)
	*I(p.Add(a, v(u(d))+128)) = 2
	n = 0
	*I(p.Add(a, v(u(d))+112)) = n
	*I(p.Add(a, v(u(d))+124)) = aH
	*I(p.Add(a, v(u(d))+120)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 1))) = b(n)
	*I(p.Add(a, v(u(d))+180)) = n
	*I(p.Add(a, v(u(d))+176)) = 15060140
	*J(p.Add(a, v(u(d))+168)) = z
	*B(p.Add(a, v(u(d))+164)) = b(n)
	*I(p.Add(a, u(d))) = 9807272
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = z
k:
	o = d
	goto b
f:
	N = r
	goto g
i:
	S = w
	goto j
l:
	X = l
	goto m
}
func Fn20211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, c, W, t, X, Y, Z, aa, w, ab, ac, ad, x, ae, af, ag i
	var ah, d, ai, y, z, aj, n, A, C, ak, D, E, F, al, o, G i
	var H, am, K, an, q, ao, L, N, e, f, O, P, ap, aq, ar, as i
	var Q, at, R, au, S, r, s, T, av, aw, U, ax, g, ay, h, az i
	var aA, k, aB, aC, l, aD i
	var aE, aF, aG j
	V = m.G0
	c = V - 48
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*J(p.Add(a, v(u(c))+36)) = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 732, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, t, c+36)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(c))+32)) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 732, 4)))
	m.T0[ac].(func(*base.Module, i, i))(m, w, c+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ag = 0
	*B(p.Add(a, u(c))) = b(ag)
	ah = base.I32_div_s(af-ae, i(24))
	d = Fn13838(m, c+12, ah, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+36))
	z = *I(p.Add(a, v(u(c))+40))
	if y == z {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = y
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = aj + i(u(A)>>3)&536870908
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(C))) = i(j(i(1)<<(uint(A)%32)) | j(ak))
	D = n + 12
	if D != z {
		n = D
		goto d
	}
c:
	E = *I(p.Add(a, v(u(c))+24))
	F = *I(p.Add(a, v(u(c))+28))
	if E == F {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = E
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = al + i(u(G)>>3)&536870908
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(H))) = i(j(i(1)<<(uint(G)%32)) | j(am))
	K = o + 12
	if K != F {
		o = K
		goto f
	}
e:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = an
	q = *I(p.Add(a, v(u(l0))+160))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	L = *I(p.Add(a, u(q)))
	if ao == L {
		goto g
	}
	N = 0
	e = N
	f = N
	O = L
	P = q
h:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(aq)>>(uint(e)%32))&1 == 0 {
		S = f
		r = O
		s = P
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = e
	Fn20209(m, l1, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(l0))+160))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = f + 1
	r = au
	s = R
i:
	T = e + 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aw = base.I32_div_s(av-r, i(24))
	if u(T) < u(aw) {
		e = T
		f = S
		O = r
		P = s
		goto h
	}
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if U == 0 {
		goto k
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, U, ax<<2)
	a = m.M
k:
	g = *I(p.Add(a, v(u(c))+24))
	if g == 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+28)) = g
	ay = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, g, ay-g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(c))+36))
	if h == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+40)) = h
	az = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, h, az-h)
	a = m.M
m:
	m.G0 = c + 48
	return
b:
	aC = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if l == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	Fn9018(m, l, aD-l)
	a = m.M
n:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return
a:
	aA = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if k == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = k
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9018(m, k, aB-k)
	a = m.M
o:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
j:
	as = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if Q == 0 {
		goto p
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, Q, at<<2)
	a = m.M
p:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
}
func Fn20606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, e, V, W, X, Y, Z, aa, ab, ac, f, ad, g, k, x, ae i
	var af, ag, ah, ai, aj, y, ak, z, A, l, C, d, al, am, n, o i
	var D, an, E, ao, ap, F, aq, G, ar, as, at, au, av, aw, H, ax i
	var ay, az, aA, c, aB, K, aC, aD, h, L, q, N, O, aE, P, aF i
	var b, Q, aG, aH, r, aI, aJ, s, aK, aL, t, aM, aN, w, aO, aP j
	var R, aQ, S, aR j
	_ = ah
	T = m.G0
	e = T - 16
	m.G0 = e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	m.T0[W].(func(*base.Module, i))(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if Y == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l1))+120))
	if ab != 0 {
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1070, 1))))
	if ac&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+100))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 372, 4)))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = k
	if g == k {
		goto c
	}
	x = l0 + 56
	ae = Fn20607(m, x, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+64))
	if g == ag {
		goto c
	}
f:
	ah = Fn20608(m, x, e+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+64))
	if g != aj {
		goto f
	}
c:
	y = *I(p.Add(a, v(u(l0))+40))
	if y == 0 {
		O = k
		goto g
	}
	ak = *I(p.Add(a, u(f)))
	z = *I(p.Add(a, v(u(l0))+36))
	A = y
	l = ak
	C = z
	d = z
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 372, 4)))
	if al == 0 {
		h = A
		L = l
		q = C
		goto i
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	n = am + 56
	o = 0
	b = 0
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	an = Fn9478(m, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	F = m.T0[ap].(func(*base.Module, i) i)(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i, i, i) i)(m, G, ar, as, D, an)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto d
	}
	H = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	m.T0[ay].(func(*base.Module, i))(m, H)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+60))
	c = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+o)), 0, 4))) = c
	aB = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = aB + 1
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if Q&16384 == 0 {
		r = Q
		goto k
	}
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, v(u(l0))+80)) = aG | j(1)<<(uint(b)%64)
	aH = *J(p.Add(a, v(u(c))+24))
	r = aH
k:
	if r&65536 == 0 {
		s = r
		goto l
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	*J(p.Add(a, v(u(l0))+104)) = aI | j(1)<<(uint(b)%64)
	aJ = *J(p.Add(a, v(u(c))+24))
	s = aJ
l:
	if s&262144 == 0 {
		t = s
		goto m
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = aK | j(1)<<(uint(b)%64)
	aL = *J(p.Add(a, v(u(c))+24))
	t = aL
m:
	if t&524288 == 0 {
		w = t
		goto n
	}
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	*J(p.Add(a, v(u(l0))+152)) = aM | j(1)<<(uint(b)%64)
	aN = *J(p.Add(a, v(u(c))+24))
	w = aN
n:
	if w&1048576 == 0 {
		R = w
		goto o
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	*J(p.Add(a, v(u(l0))+176)) = aO | j(1)<<(uint(b)%64)
	aP = *J(p.Add(a, v(u(c))+24))
	R = aP
o:
	if R&2097152 == 0 {
		goto d
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	*J(p.Add(a, v(u(l0))+200)) = aQ | j(1)<<(uint(b)%64)
d:
	S = b + 1
	K = *I(p.Add(a, u(f)))
	aR = j(*U(p.Add(a, base.MemoryEA(m, v(u(K)), 372, 4))))
	if v(S) < v(aR) {
		n = n + 112
		o = o + 4
		b = S
		goto j
	}
	aC = *I(p.Add(a, v(u(l0))+40))
	aD = *I(p.Add(a, v(u(l0))+36))
	h = aC
	L = K
	q = aD
i:
	N = d + 4
	if u(N) < u(q+h<<2) {
		A = h
		l = L
		C = q
		d = N
		goto h
	}
	O = h
g:
	aE = *I(p.Add(a, v(u(l0))+52))
	if O != aE {
		goto b
	}
e:
	P = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	*I(p.Add(a, v(u(P))+52)) = aF + 1
b:
	m.G0 = e + 16
	return
a:
	return
}
func Fn22600(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, L, c, N, O, n, P, Q, o, R, S, T, U, V, W, X i
	var Y, Z, aa, ab, q, ac, ad, ae, af, ag, ah, ai, r, aj, ak, al i
	var s, t, d, w, x, am, h, b, an, ao, ap, aq, ar, y, as, at i
	var z, au, av, A, aw, ax, ay, C, az, aA, aB, aC, aD, aE, D, aF i
	var aG, E, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, aS, aT i
	var aU, aV, aW, aX, aY, aZ, F, a0, a1, a2, a3, G, k, H, J, a4 i
	var K, a5, a6, a7, g, a8, a9, ba, l, bb, bc, bd, be, bf, e i
	f = 0
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L+f<<2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	n = m.T0[O].(func(*base.Module, i) i)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if Q == 0 {
		goto c
	}
j:
	o = *I(p.Add(a, v(u(l0))+28))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn22516(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	m.T0[Y].(func(*base.Module, i))(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	q = m.T0[ab].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
	e = q
b:
	return e
d:
	bb = *I(p.Add(a, v(u(l0))+4))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 6324, 1))))
	if bc != 0 {
		e = l
		goto b
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	m.T0[be].(func(*base.Module, i))(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return l
e:
	if g == 0 {
		e = g
		goto b
	}
	a9 = Fn18612(m, l0, g)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		e = a9
		goto b
	}
a:
	return 0
c:
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 280, 4)))
	if r == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 36, 4)))
	base.MemoryCopy(m, aj, al, r)
k:
	s = *I(p.Add(a, v(u(l0))+20))
	if u(s) < 2 {
		J = f
		goto f
	}
	t = f
	d = c
	w = s
	x = 1
l:
	am = *I(p.Add(a, v(u(l0))+16))
	h = base.I32_rem_u_s(t+1, w)
	b = *I(p.Add(a, base.MemoryEA(m, v(u(am+h<<2)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 36, 4)))
	as = *I(p.Add(a, u(b)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	z = m.T0[at].(func(*base.Module, i) i)(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if z != 0 {
		l = z
		goto d
	}
m:
	av = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 384, 4)))
	C = m.T0[ay].(func(*base.Module, i, i, i) i)(m, A, y, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if -1 < C {
		goto n
	}
	aA = *I(p.Add(a, u(b)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	m.T0[aB].(func(*base.Module, i))(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, u(b)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	D = m.T0[aE].(func(*base.Module, i) i)(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if D != 0 {
		l = D
		goto d
	}
	goto m
f:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if a4 == 1 {
		goto o
	}
	return 0
p:
	J = h
	goto f
n:
	if C == 0 {
		goto q
	}
	aG = *I(p.Add(a, v(u(l0))+28))
	if aG == 0 {
		goto g
	}
r:
	E = *I(p.Add(a, v(u(l0))+28))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn22516(m, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto g
	}
	aN = *I(p.Add(a, u(b)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	m.T0[aO].(func(*base.Module, i))(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, u(b)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	j = m.T0[aR].(func(*base.Module, i) i)(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if j == 0 {
		goto r
	}
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 6324, 1))))
	if aU != 0 {
		e = j
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	m.T0[aW].(func(*base.Module, i))(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return j
h:
	H = *I(p.Add(a, v(u(l0))+20))
	if u(k) < u(H) {
		t = h
		d = G
		w = H
		x = k
		goto l
	}
	goto p
q:
	G = d
	k = x + 1
	goto h
g:
	aY = *I(p.Add(a, v(u(l0))+8))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 280, 4)))
	if F == 0 {
		goto s
	}
	a0 = *I(p.Add(a, v(u(l0))+36))
	base.MemoryCopy(m, a0, y, F)
s:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 20, 4)))
	m.T0[a2].(func(*base.Module, i))(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	G = b
	k = 1
	goto h
o:
	K = *I(p.Add(a, v(u(l0))+8))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = Fn14705(m, a5, a6, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if g == 134 {
		f = J
		goto i
	}
	goto e
	goto e
}
func Fn22611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, U, V, x, W, y, X, z, Y, A, c, Z, av, aa, ab i
	var d, B, n, aw, ac, ax, ay, ad, az, ae, aA, aB, o, C, D, q i
	var af, E, e, ag, ah, F, G, ai, H, aj, K, f, r, L, s, N i
	var ak, O, g, al, am, t, h, an, ao i
	var aC, w, P, ap, aq, Q, R, k, ar, S, as, at, l, T j
	au = m.G0
	b = au - 16
	m.G0 = b
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if U == 0 {
		goto a
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	V = U
	w = aC
	x = 0
j:
	W = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	y = 2
	X = V << (uint(y) % 32)
	z = x << (uint(y) % 32)
	Y = 0
	A = (X - z) >> (uint(y) % 32)
	if A < 129 {
		d = Y
		B = Y
		goto b
	}
	c = A
k:
	Z = Fn9013(m, c<<2, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if Z == 0 {
		goto l
	}
	d = Z
	B = c
b:
	Fn22612(m, W+z, W+X, b+8, A, d, B)
	a = m.M
	if d != 0 {
		Fn9058(m, d)
		a = m.M
	}
	n = base.I32_wrap_i64(w)
	if n&1 != 0 {
		goto m
	}
	*J(p.Add(a, v(u(b))+8)) = 1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = aw << 6
	if ac != 0 {
		goto n
	}
	ad = 1
o:
	az = *I(p.Add(a, u(n)))
	ae = az<<3 | 4
	if ae == 0 {
		goto d
	}
	base.MemoryCopy(m, ad, n, ae)
d:
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+z)), 0, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 24, 8)))
	if P&1 == 0 {
		goto p
	}
	o = 0
	ai = o
	R = j(v(P) >> 1)
	H = o
	aj = o
	K = o
q:
	if R != 0 {
		goto r
	}
	if K == H {
		goto s
	}
r:
	f = ai
	k = R
	r = K
e:
	L = b + 8
	s = f + base.I32_wrap_i64(base.I64_ctz(k))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if ar&1 == 0 {
		goto t
	}
	N = s + 1
	ak = s + 2
	if ak != 64 {
		goto u
	}
	if N == 64 {
		S = 0
		goto f
	}
	S = j(-1) << (uint(base.I64_extend_i32_u(N)) % 64)
f:
	*J(p.Add(a, u(L))) = ar & (S ^ -1)
v:
	as = (k + -1) & k
	if as != 0 {
		t = f
		l = as
		h = r
		goto g
	}
	O = f
	g = r
w:
	if g != aj {
		goto x
	}
	t = O
	l = 0
	h = g
g:
	if l != 0 {
		f = t
		k = l
		r = h
		goto e
	}
	if h != H {
		f = t
		k = l
		r = h
		goto e
	}
s:
	T = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(l1))) = T
	if T == 1 {
		goto a
	}
	an = x + 1
	ao = *I(p.Add(a, v(u(l0))+8))
	if u(an) < u(ao) {
		V = ao
		w = T
		x = an
		goto j
	}
a:
	m.G0 = b + 16
	return
y:
	d = 0
	B = ab
	goto b
l:
	aa = 1
	ab = i(u(c) >> (uint(aa) % 32))
	if u(aa) < u(c) {
		c = ab
		goto k
	}
	goto y
c:
	return
n:
	Fn19048(m, b+8, l2, ac)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = *I(p.Add(a, v(u(b))+8))
	ad = ay
	goto o
m:
	*J(p.Add(a, v(u(b))+8)) = w
	goto d
p:
	C = base.I32_wrap_i64(P)
	D = C + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	af = q << 3
	ap = 0
	if q != 0 {
		goto z
	}
	F = -64
	Q = ap
	G = D
h:
	ai = F
	R = Q
	H = D + q<<3
	aj = D + af
	K = G
	goto q
z:
	E = 0
	e = C + 16
	ag = af
A:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	if base.B2i32(aq == 0) == 0 {
		goto B
	}
	ah = ag + -8
	if ah != 0 {
		E = E + 64
		e = e + 8
		ag = ah
		goto A
	}
	F = q<<6 + -64
	Q = ap
	G = e
	goto h
B:
	F = E
	Q = aq
	G = e
	goto h
t:
	Fn19051(m, L, s, s+1)
	a = m.M
	goto v
u:
	S = j(1)<<(uint(base.I64_extend_i32_u(ak))%64) + j(-1)<<(uint(base.I64_extend_i32_u(N))%64)
	goto f
i:
	t = al
	l = at
	h = am
	goto g
x:
	al = O + 64
	at = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	am = g + 8
	if at == 0 {
		O = al
		g = am
		goto w
	}
	goto i
	goto i
}
func Fn25854(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32 {
	a := m.M
	var F, c, o, d, G, g, H, ay, az, aA, h, K, L, N, O, P j
	var Q, b, k, e, q, R, S, T, l, U, aB, V, r, s, t, W j
	var X, Y, Z, w, aa, ab, ac, ad, ae, af j
	var aC, n, aD, aE, x, ag, y, ah, ai, z, aF, aj, ak, al, aG, aH i
	var am, aI, A, an, ao, ap, B, aJ, aq, ar, as, aK, aL, at, aM, aN i
	var C, au, av, D, aO, aw, ax, E, aP, aQ, f i
	_ = aQ
	F = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	c = l4 & (F - l4)
	if base.B2i32(c == F) == 0 {
		goto g
	}
	f = 0
a:
	m.G0 = n + 16
	return f
g:
	o = c
h:
	d = o | l3
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = d
	aD = Fn25816(m, l6+8, n+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	G = d & l2
	if G == 0 {
		goto d
	}
	if aD == 0 {
		goto d
	}
	g = G
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = base.I64_ctz(g)
	ag = base.I32_wrap_i64(H) << 6
	y = x + ag
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	if ay&l1 == 0 {
		A = x
		goto e
	}
	ah = *I(p.Add(a, v(u(y))+12))
	ai = *I(p.Add(a, v(u(y))+16))
	if ah == ai {
		A = x
		goto e
	}
	z = ah
j:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ak = aF + aj<<4
	az = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	if az&l1 == 0 {
		goto f
	}
	aA = *J(p.Add(a, u(ak)))
	if aA&d == 0 {
		goto f
	}
	al = 1
	aG = Fn25853(m, l6, l1, d, i(u(aj)>>(uint(al)%32)))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		f = al
		goto a
	}
f:
	am = z + 4
	if am != ai {
		z = am
		goto j
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	A = aI
e:
	an = A + ag
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if ao == ap {
		goto k
	}
	B = ao
l:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ar = aJ + aq<<4
	h = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if h&(0-h) != j(1)<<(uint(H)%64) {
		goto c
	}
	if h&d != h {
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	if K&l1 != K {
		goto c
	}
	as = 1
	aK = Fn25853(m, l6, l1, d, i(u(aq)>>(uint(as)%32)))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		f = as
		goto a
	}
c:
	at = B + 4
	if at != ap {
		B = at
		goto l
	}
k:
	L = (g + -1) & g
	if L != 0 {
		g = L
		goto i
	}
d:
	N = (o - l4) & l4
	if base.B2i32(N == 0) == 0 {
		o = N
		goto h
	}
	O = l5 | l4
	P = O | l3
	Q = -1
	b = c
	k = 0
	e = Q
m:
	q = b | l3
	if e&b != e {
		S = b
		T = 0
		goto n
	}
	R = b & (e ^ -1)
	if R == 0 {
		ab = k
		goto o
	}
	S = R
	T = k
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aN = *I(p.Add(a, v(u(l0))+4))
	l = S
	U = T
p:
	C = aN + base.I32_wrap_i64(base.I64_ctz(l))<<6
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	V = aB | U
	au = *I(p.Add(a, u(C)))
	av = *I(p.Add(a, v(u(C))+4))
	if au == av {
		w = V
		goto q
	}
	D = au
	r = V
r:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aw = aM + aO<<4
	s = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	t = 0
	if s&(P|r) == t {
		goto s
	}
	W = t
t:
	X = *J(p.Add(a, u(aw)))
	if X&q == X {
		goto u
	}
	Y = 0
v:
	Z = Y | r
	ax = D + 4
	if ax != av {
		D = ax
		r = Z
		goto r
	}
	w = Z
q:
	aa = (l + -1) & l
	if base.B2i32(aa == 0) == 0 {
		l = aa
		U = w
		goto p
	}
	ab = w
o:
	ac = ab & (P ^ Q)
	E = Fn25854(m, l0, l1, l2, q, ac, O&(q^-1), l6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if E != 0 {
		f = E
		goto a
	}
	aQ = base.B2i32(b&c == 0)
	if b&c == 0 {
		goto w
	}
	ad = e
x:
	if b&c == 0 {
		goto y
	}
	ae = k
z:
	af = (b - l4) & l4
	if af != 0 {
		b = af
		k = ae
		e = ad
		goto m
	}
	f = E
	goto a
b:
	return 0
s:
	W = s & (t - s)
	goto t
u:
	Y = W
	goto v
w:
	ad = b
	goto x
y:
	ae = ac
	goto z
}
func Fn26317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, Q, b, R, w, T, U, V, x, W, A, X, Y, Z, aa, ab i
	var ac, ad, ae, C, af, f, ag, ah, c, ai, y, aj, ak, o, al, D i
	var am, E, an, ao, d, h, F, ap, q, aq, G, H, e, l, ar, z i
	var as, at, r, au, K, av, L, aw, s, ax, N, ay, O, az, aA, aB i
	var P, aC, aD, aE, aF, aG, g, aH, aI, aJ, n i
	var aK, aL j
	_, _, _ = al, au, ax
	t = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	R = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906097, 1))))
	if R == t {
		n = t
		goto a
	}
	if l1 != -1 {
		goto h
	}
	w = -48
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[5]))), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn9782(m, b+4, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	A = Fn26322(m, T, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ae = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
k:
	if A != 0 {
		goto l
	}
	C = w + 4
	if C == 0 {
		n = t
		goto a
	}
	w = C
	goto i
a:
	m.G0 = b + 32
	return n
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2+i(k[6]))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn9782(m, b+4, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 1
	*J(p.Add(a, v(u(b))+16)) = 4
	y = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	al = base.B2i32(o < 0)
	if o < 0 {
		goto m
	}
	D = c
n:
	am = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto o
	}
	E = o
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	m.T0[an].(func(*base.Module, i, i, i, i, i))(m, aj, D, E, b+24, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(f))+4))
	if d == 0 {
		g = y
		goto b
	}
	h = *I(p.Add(a, v(u(b))+24))
	F = base.I32_popcnt(d)
	if 1 < u(F) {
		goto q
	}
	q = (d + -1) & h
e:
	aq = *I(p.Add(a, u(f)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aq+q<<2)), 0, 4)))
	if G == 0 {
		g = y
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		g = y
		goto b
	}
	e = H
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if l == h {
		goto s
	}
	if 1 < u(F) {
		goto t
	}
	z = l & (d + -1)
f:
	if z == q {
		goto g
	}
u:
	g = 0
b:
	aH = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aH {
		n = g
		goto a
	}
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
	n = g
	goto a
l:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	n = af
	goto a
j:
	Y = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < Z {
		goto v
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ab = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
c:
	return 0
d:
	aD = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aE {
		goto w
	}
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto c
m:
	D = ak
	goto n
o:
	E = am
	goto p
q:
	if u(h) < u(d) {
		q = h
		goto e
	}
	ap = base.I32_rem_u_s(h, d)
	q = ap
	goto e
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = aC
	goto b
g:
	P = *I(p.Add(a, u(e)))
	if P != 0 {
		e = P
		goto r
	}
	goto u
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	au = base.B2i32(r < 0)
	if r < 0 {
		goto y
	}
	K = e + 8
z:
	av = *I(p.Add(a, v(u(e))+12))
	if r < 0 {
		goto A
	}
	L = r
B:
	aw = *I(p.Add(a, u(c)))
	s = i(*S(p.Add(a, v(u(c))+11)))
	ax = base.B2i32(s < 0)
	if s < 0 {
		goto C
	}
	N = c
D:
	ay = *I(p.Add(a, v(u(c))+4))
	if s < 0 {
		goto E
	}
	O = s
F:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, as, K, L, N, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	if aA == 0 {
		goto x
	}
	goto g
t:
	if u(l) < u(d) {
		z = l
		goto f
	}
	ar = base.I32_rem_u_s(l, d)
	z = ar
	goto f
y:
	K = at
	goto z
A:
	L = av
	goto B
C:
	N = aw
	goto D
E:
	O = ay
	goto F
}
func Fn26326(m *base.Module) {
	var ap u
	a := m.M
	var aq, ar, d, as, O, q, at, r, g, h, P, Q, R, s, S, e i
	var au, T, l, av, aw, n, V, t, ax, w, W, X, x, ay, c, az i
	var aA, y, Y, aB, z, Z, aC, A, aa, o, ab, C, ac, D, aD, E i
	var F, aE, G, H, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ad, ae, af i
	var aO, ag, aP, aQ, aR, ah, aS, ai, aT, aU, aj, ak, K, aV, al, am i
	var f, aW, an, L, ao, N, aX, aY, aZ i
	var a0 j
	_, _, _, _, _, _, _, _, _ = ax, aG, aJ, aL, aQ, aR, aU, aY, aZ
	aq = 0
	ar = m.G0
	d = ar - 32
	m.G0 = d
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))))
	if as == aq {
		goto e
	}
	O = 0
	*B(p.Add(a, k[7])) = b(O)
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17906100, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	r = *I(p.Add(a, v(u(q))+4))
	if r < O {
		goto f
	}
	g = r
g:
	h = d - (g<<2+19)&-16
	m.G0 = h
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = P
	Q = h + 4
	if g == P {
		t = Q
		goto h
	}
	R = q + 8
	s = 0
	S = g
	e = Q
i:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if r < 0 {
		goto j
	}
	T = R
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T+s)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if av != 2 {
		n = e
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if aw != 0 {
		n = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l
	*I(p.Add(a, v(u(l))+16)) = 16
	n = e + 4
b:
	V = S + -1
	if V != 0 {
		s = s + 4
		S = V
		e = n
		goto i
	}
	t = n
h:
	ax = Fn9550(m, 17906692)
	a = m.M
	w = t + -4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if W == 0 {
		goto l
	}
	X = w
	x = W
m:
	ay = i(*B(p.Add(a, k[8])))
	if ay != 0 {
		goto n
	}
	c = Fn9626(m, d+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = 0
	Y = Fn64572(m, aA, 65536, y, y)
	a = m.M
	if Y == y {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 3
o:
	aB = *I(p.Add(a, u(c)))
	z = 0
	Z = Fn64572(m, aB, 2, z, z)
	a = m.M
	if Z == z {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 10733
p:
	aC = *I(p.Add(a, u(c)))
	A = 0
	aa = Fn64572(m, aC, 128, A, A)
	a = m.M
	if aa == A {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 1202
q:
	o = 30
r:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[9]))), 0, 1))))
	if ab == 47 {
		goto c
	}
	if ab == 92 {
		goto c
	}
	C = -1
	ac = o + C
	if ac != C {
		o = ac
		goto r
	}
	D = C
s:
	aD = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aD, 64, E, E)
	a = m.M
	if F == E {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 29 - D
	*I(p.Add(a, u(F))) = D + 511114
t:
	aE = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aE, 256, G, G)
	a = m.M
	if H == G {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 12
	*I(p.Add(a, u(H))) = 131127
u:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aF
	aG = Fn9627(m, c, 10733, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto v
	}
	aL = Fn9629(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	Fn26327(m, x, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ad = X + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae != 0 {
		X = ad
		x = ae
		goto m
	}
l:
	af = 17905996
	aO = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if aO&15 != 0 {
		goto w
	}
	ag = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, af, i(4), 4))), base.Ui32(ag), base.Ui32(i(10))))
	if aP == ag {
		goto x
	}
w:
	aQ = Fn9547(m, af, 0)
	a = m.M
x:
	aR = Fn9563(m, 17820816, 0)
	a = m.M
	ah = 17906692
	aS = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if aS&15 != 0 {
		goto y
	}
	ai = 0
	aT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if aT == ai {
		goto z
	}
y:
	aU = Fn9547(m, ah, 0)
	a = m.M
z:
	aj = *I(p.Add(a, u(w)))
	if aj == 0 {
		goto A
	}
	ak = aj
	K = t + -8
B:
	Fn26328(m, ak)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if al != 0 {
		ak = al
		K = K + -4
		goto B
	}
A:
	am = 17820816
C:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	an = 0
	L = f & 2147483647
	if L == 1 {
		goto D
	}
	ao = f + -1
E:
	if L == 2147483647 {
		goto F
	}
	N = ao
G:
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4))), base.Ui32(f), base.Ui32(N)))
	if f != aX {
		goto C
	}
	if N != 0 {
		goto d
	}
	if aW != 0 {
		goto H
	}
	if -1 < f {
		goto d
	}
H:
	aY = Fn9368(m, am, L)
	a = m.M
d:
	aZ = Fn9550(m, 17905996)
	a = m.M
e:
	m.G0 = d + 32
	return
f:
	g = at
	goto g
j:
	T = au
	goto k
a:
	return
c:
	D = o
	goto s
v:
	aI = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	aJ = Fn9629(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
D:
	ao = an
	goto E
F:
	N = an
	goto G
}
func Fn26360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, o, ao, ap, H, aq, J, ar, as, K, q, L, e, at, r, d i
	var f, au, N, g, O, P, av, Q, R, S, T, s, h, V, t, w i
	var W, aw, X, Y, b, c, ax, x, y, z, Z, ay, az, aa, ab, A i
	var C, ac, ad, j, ae, af, aA, aB, D, E, F, aC, ag, aD, ah, aE i
	var aF, l, ai, aj, aG, ak, aH, al, aI, aJ, aK, am, an, n i
	_, _, _, _ = as, ax, aF, aH
	G = 0
	o = m.G0
	ao = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17906097, 17906098))))
	if ao == G {
		n = G
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA32(m, 0, 17906172, 17906176)))
	H = 17906692
	aq = i(*B(p.Add(a, base.MemoryEA32(m, 17906692, 0, 1))))
	if aq&15 != 0 {
		goto i
	}
	J = 0
	ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(4), 4))), base.Ui32(J), base.Ui32(i(10))))
	if ar == J {
		goto j
	}
i:
	as = Fn9547(m, H, 0)
	a = m.M
j:
	K = -1
	q = l3 ^ K
	if l2 != K {
		goto k
	}
	L = 0
	e = *I(p.Add(a, k[10]))
	at = *I(p.Add(a, base.MemoryEA32(m, u(e), 12, 16)))
	r = *I(p.Add(a, v(u(e))+4))
	if r < L {
		goto l
	}
	d = r
m:
	f = o - (d<<2+15)&-16
	m.G0 = f
	if d == 0 {
		b = L
		c = f
		goto b
	}
	au = *I(p.Add(a, v(u(e))+8))
	if r < 0 {
		goto n
	}
	N = e + 8
o:
	g = 0
	O = d
p:
	P = *I(p.Add(a, base.MemoryEA32(m, u(N+g), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA32(m, u(P), 16, 20)))
	if av&q != 0 {
		goto q
	}
	Q = P
r:
	*I(p.Add(a, base.MemoryEA32(m, u(f+g), 0, 4))) = Q
	R = O + -1
	if R != 0 {
		g = g + 4
		O = R
		goto p
	}
	b = d
	c = f
b:
	ax = Fn9550(m, 17906692)
	a = m.M
	if l2 != 1 {
		goto c
	}
	x = 0
	if b == x {
		A = x
		C = x
		goto d
	}
	y = c
	z = 0
s:
	Z = *I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4)))
	if Z == 0 {
		goto e
	}
	ay = *I(p.Add(a, base.MemoryEA32(m, u(Z), 0, 4)))
	az = Fn9471(m, ay, 342109)
	a = m.M
	if az != 0 {
		goto e
	}
	A = z
	C = 1
d:
	ac = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	if ac == 0 {
		n = 0
		goto a
	}
	ad = c + A<<2
	j = l1
	ae = ac
t:
	if C == 0 {
		goto u
	}
	af = *I(p.Add(a, base.MemoryEA32(m, u(ad), 0, 4)))
	if af == 0 {
		goto v
	}
	aA = m.T0[ae].(func(*base.Module, i, i, i) i)(m, l0, af, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	if aA != 0 {
		goto g
	}
v:
	*I(p.Add(a, u(ad))) = 0
u:
	if b == 0 {
		goto w
	}
	D = c
	E = 0
	F = b
x:
	aC = *I(p.Add(a, k[11]))
	if ap == aC {
		goto y
	}
	ag = 17906692
	aD = i(*B(p.Add(a, k[12])))
	if aD&15 != 0 {
		goto z
	}
	ah = 0
	aE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(4), 4))), base.Ui32(ah), base.Ui32(i(10))))
	if aE == ah {
		goto A
	}
z:
	aF = Fn9547(m, ag, 0)
	a = m.M
A:
	l = D
	ai = F
B:
	aj = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	if aj == 0 {
		goto h
	}
	aG = *I(p.Add(a, base.MemoryEA32(m, u(aj), 16, 20)))
	if aG&q == 0 {
		goto h
	}
	*I(p.Add(a, u(l))) = 0
h:
	ak = ai + -1
	if ak != 0 {
		l = l + 4
		ai = ak
		goto B
	}
	aH = Fn9550(m, 17906692)
	a = m.M
y:
	al = *I(p.Add(a, base.MemoryEA32(m, u(c+E<<2), 0, 4)))
	if al == 0 {
		goto C
	}
	aI = *I(p.Add(a, base.MemoryEA32(m, u(j), 0, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i) i)(m, l0, al, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto f
	}
	if aJ != 0 {
		goto g
	}
C:
	am = E + 1
	if am != b {
		D = D + 4
		E = am
		F = F + -1
		goto x
	}
w:
	an = *I(p.Add(a, base.MemoryEA32(m, u(j), 4, 8)))
	if an != 0 {
		j = j + 4
		ae = an
		goto t
	}
	n = 0
a:
	m.G0 = o
	return n
k:
	S = 2
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<(uint(S)%32)+i(k[6]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA32(m, u(T), 20, 24)))
	h = o - (s<<(uint(S)%32)+15)&-16
	m.G0 = h
	V = *I(p.Add(a, v(u(T))+12))
	if V == 0 {
		b = s
		c = h
		goto b
	}
	t = V
	w = h
D:
	W = *I(p.Add(a, base.MemoryEA32(m, u(t), 20, 24)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(W), 16, 20)))
	if aw&q != 0 {
		goto E
	}
	X = W
F:
	*I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	if Y != 0 {
		t = Y
		w = w + 4
		goto D
	}
	b = s
	c = h
	goto b
l:
	d = at
	goto m
n:
	N = au
	goto o
q:
	Q = 0
	goto r
E:
	X = 0
	goto F
c:
	ab = 0
	A = ab
	C = ab
	goto d
e:
	aa = z + 1
	if b != aa {
		y = y + 4
		z = aa
		goto s
	}
	goto c
g:
	n = 1
	goto a
f:
	return 0
}
func Fn26618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, S, T, U, E, V, F, W, X, Y, Z, aa, d, ab, ac i
	var n, G, ad, o, H, f, K, q, ae, af, ag, L, g, ah, r, s i
	var ai, aj, t, N, h, O, w, P, x, ak, y, z, al, A, C, am i
	var an, ao, ap, aq, ar, as, at, au, e, av, D, aw, l i
	var ax, Q j
	_, _, _, _ = W, ao, ar, at
	R = m.G0
	c = R - 48
	m.G0 = c
	S = i(*B(p.Add(a, base.MemoryEA(m, 0, 17820752, 1))))
	if S != 0 {
		goto d
	}
	T = Fn15245(m, l1, 128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	l = 1
b:
	m.G0 = c + 48
	return l
d:
	E = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1029, 1))) = b(E)
	F = 0
	W = Fn16042(m, 17823484, l1, 3, F, F)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9630(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 477121
	Fn52178(m, 3707, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		l = E
		goto b
	}
a:
	return 0
g:
	d = Fn9626(m, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	G = Fn64572(m, ac, 65536, n, n)
	a = m.M
	if G == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 0
h:
	ad = *I(p.Add(a, u(d)))
	o = 0
	H = Fn64572(m, ad, 2, o, o)
	a = m.M
	if H == o {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 11086
i:
	f = 42
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 1))))
	if K == 47 {
		goto k
	}
	if K != 92 {
		f = f + -1
		goto j
	}
k:
	q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&19396558848 == 0 {
		g = q
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 1))))
	if ae != 112 {
		g = q
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 1))))
	if af != 108 {
		g = q
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 1))))
	if ag == 95 {
		goto l
	}
	L = 0
m:
	g = L
c:
	if g == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(d)))
	r = 0
	s = Fn64572(m, ah, 512, r, r)
	a = m.M
	if s == r {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = g
	ai = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ai
e:
	aj = *I(p.Add(a, u(d)))
	t = 0
	N = Fn64572(m, aj, 128, t, t)
	a = m.M
	if N == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 85
n:
	h = 38
o:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[16]))), 0, 1))))
	if O == 47 {
		goto f
	}
	if O == 92 {
		goto f
	}
	w = -1
	P = h + w
	if P != w {
		h = P
		goto o
	}
	x = w
p:
	ak = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, ak, 64, y, y)
	a = m.M
	if z == y {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 37 - x
	*I(p.Add(a, u(z))) = x + 507816
q:
	al = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, al, 256, A, A)
	a = m.M
	if C == A {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 7
	*I(p.Add(a, u(C))) = 372824
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 17818768
	*I(p.Add(a, v(u(c))+16)) = an
	ao = Fn9627(m, d, 11086, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto s
	}
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if 2 <= u(av+-3) {
		goto t
	}
	l = 0
	goto b
l:
	L = 305676
	goto m
s:
	aq = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn9629(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
f:
	x = h
	goto p
t:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = Q
	D = 0
	*I(p.Add(a, v(u(e))+588)) = D
	*B(p.Add(a, v(u(e))+76)) = b(D)
	*I(p.Add(a, v(u(e))+72)) = 1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = Q
	l = D
	goto b
}
func Fn26724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var E, c, F, s, G, K, L, t, N, O, P, Q, g, R, k, S i
	var T, U, l, V, w, W, h, X, Y, d, Z, f, x, aa, ab, ac i
	var n, ad, y, ae, o, af, ag, ah, ai, q, aj, z, ak, al, am, e i
	var an, ao, ap, aq, ar, as, A, at, au, av, aw, ax, ay, az, aA, C i
	var r i
	var D j
	_, _ = av, ax
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 28, 4)))
	s = l1 << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(F+s)), 0, 4))) = l2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+s)), 0, 4))) = l3
	if l4 == 0 {
		goto c
	}
	if l7 != 0 {
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))))
	if K != 1 {
		goto c
	}
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 36, 4)))
	*I(p.Add(a, v(u(l10))+36)) = i(j(L) | j(i(1)<<(uint(l1)%32)))
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 376, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto h
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = *I(p.Add(a, v(u(g))+4))
	if u(R-k) < 24 {
		goto i
	}
	*I(p.Add(a, v(u(g))+4)) = k + 24
	l = k
j:
	if l == 0 {
		goto b
	}
	V = *I(p.Add(a, u(l8)))
	if l7 != 0 {
		goto k
	}
	w = 0
l:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 2))))
	h = Fn26727(m, l, l0, V, l9+l7, w, W, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(Y)
	*I(p.Add(a, u(h))) = 10811940
	*B(p.Add(a, v(u(h))+16)) = b(base.B2i32(l6&(l5^-1) == 0))
	e = h
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 72, 4)))
	if ao == 3 {
		goto b
	}
	if l6&-2305843009213693953 != 0 {
		goto m
	}
	ap = *I(p.Add(a, v(u(l0))+1024))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 1168, 4)))
	if aq == 0 {
		goto e
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	if ar&2 == 0 {
		goto e
	}
m:
	as = *I(p.Add(a, v(u(l10))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(as+l1<<2)), 0, 4))) = e
	r = 0
f:
	m.G0 = c + 32
	return r
b:
	r = 1
	goto f
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	x = Z - f
	if l6&(l5^-1) != 0 {
		goto n
	}
	if u(x) < 24 {
		goto o
	}
	*I(p.Add(a, v(u(d))+4)) = f + 24
	n = f
p:
	if n == 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l8)))
	if l7 != 0 {
		goto q
	}
	y = 0
r:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 2))))
	o = Fn26727(m, n, l0, ad, l9+l7, y, ae, l2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = -1
		*I(p.Add(a, u(o))) = 10812016
		e = o
		goto d
	}
a:
	return 0
i:
	S = Fn52150(m, g, 24)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		l = S
		goto j
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = l9
	goto l
n:
	if u(x) < 16 {
		goto s
	}
	*I(p.Add(a, v(u(d))+4)) = f + 16
	q = f
t:
	if q == 0 {
		goto b
	}
	aj = *I(p.Add(a, u(l8)))
	if l7 != 0 {
		goto u
	}
	z = 0
v:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 2))))
	al = Fn26727(m, q, l0, aj, l9+l7, z, ak, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
	goto d
o:
	aa = Fn52150(m, d, 24)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		n = aa
		goto p
	}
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
q:
	y = l9
	goto r
s:
	ag = Fn52150(m, d, 16)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		q = ag
		goto t
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	z = l9
	goto v
e:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(A)
	D = 4294967928
	*J(p.Add(a, v(u(c))+20)) = D
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = D
	av = m.T0[au].(func(*base.Module, i, i, i, i) i)(m, l2, c+8, 1, c+31)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26728(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l10))+24))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if aA != 0 {
		goto w
	}
	C = 0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(az+l1<<2)), 0, 4))) = C
	r = A
	goto f
w:
	C = e
	goto x
}
func Fn26823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, E, c, F, o, G, H, J, K, L, N, q, O, P, r, Q i
	var R, S, T, e, f, l, s, U, V, W, X, t, Y, Z, w, aa i
	var ab, ac, ad, ae, x, d, y, af, ag, g, ah, ai, aj, ak, al, am i
	var z, h, A, an, ao, ap, aq, ar, as, at, au, C, av, aw, D, ax i
	var ay, az j
	_, _, _, _, _, _, _, _, _ = G, J, W, aa, ad, ai, al, ao, ar
	n = 0
	E = m.G0
	c = E - 816
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 1))) = b(n)
	*I(p.Add(a, v(u(c))+804)) = n
	*I(p.Add(a, v(u(c))+800)) = l4
	*I(p.Add(a, v(u(c))+796)) = l3
	*I(p.Add(a, v(u(c))+792)) = l2
	if l5 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	if l4 == l5 {
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(c))+20)) = b(o)
	*I(p.Add(a, v(u(c))+16)) = 766
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*I(p.Add(a, v(u(c))+4)) = c + 21
	*I(p.Add(a, v(u(c))+8)) = o
	G = Fn28755(m, c+4, l2, l3, l4, l5, c+788)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	J = Fn28758(m, c+792, c+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	P = i(*B(p.Add(a, v(u(c))+20)))
	if P != 1 {
		goto d
	}
	r = 0
	*I(p.Add(a, v(u(c))+16)) = r
	*B(p.Add(a, v(u(c))+20)) = b(r)
	Q = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, Q)
	a = m.M
d:
	R = Fn9694(m, c+792)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(c))+796))
	e = R
	f = T
	l = l5
g:
	if l0 != 0 {
		goto h
	}
	t = 96
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Z = *I(p.Add(a, v(u(l1))+4))
	w = f<<1 + Z + 2
	if u(w) <= u(Y) {
		goto j
	}
	aa = Fn28751(m, l1, w, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 815, 1))) = b(t)
	ac = *I(p.Add(a, k[17]))
	ad = Fn28767(m, l1, c+815, 1, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = e + f
	d = e
k:
	if u(x) <= u(d) {
		goto l
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	g = m.T0[ag].(func(*base.Module, i, i) i)(m, l, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = base.B2i32(1 < u(g))
	if 1 < u(g) {
		goto e
	}
	aj = i(*B(p.Add(a, v(u(c))+815)))
	if y != aj&255 {
		goto e
	}
	ak = *I(p.Add(a, k[17]))
	al = Fn28767(m, l1, c+815, 1, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	z = x - d
	if 1 < u(g) {
		goto m
	}
	h = 1
n:
	if u(z) < u(h) {
		goto o
	}
	A = h
p:
	an = *I(p.Add(a, k[17]))
	ao = Fn28767(m, l1, d, A, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = d + h
	goto k
f:
	aw = i(*B(p.Add(a, v(u(c))+808)))
	if aw != 1 {
		goto q
	}
	D = 0
	*I(p.Add(a, v(u(c))+804)) = D
	*B(p.Add(a, v(u(c))+808)) = b(D)
	ax = *I(p.Add(a, v(u(c))+792))
	Fn9058(m, ax)
	a = m.M
q:
	m.G0 = c + 816
	return
a:
	at = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 1))))
	if au != 1 {
		goto r
	}
	C = 0
	*I(p.Add(a, v(u(c))+804)) = C
	*B(p.Add(a, v(u(c))+808)) = b(C)
	av = *I(p.Add(a, v(u(c))+792))
	Fn9058(m, av)
	a = m.M
r:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	return
b:
	if l5 == 0 {
		e = l2
		f = l3
		l = F
		goto g
	}
	goto d
c:
	L = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if N != 1 {
		goto s
	}
	q = 0
	*I(p.Add(a, v(u(c))+16)) = q
	*B(p.Add(a, v(u(c))+20)) = b(q)
	O = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, O)
	a = m.M
s:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
h:
	s = Fn26876(m, l0, e, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if s != -1 {
		t = s
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	W = Fn28767(m, l1, e, f, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
l:
	aq = *I(p.Add(a, k[17]))
	ar = Fn28767(m, l1, c+815, 1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
m:
	h = g
	goto n
o:
	A = z
	goto p
}
func Fn28691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, e, T, D, E, U, V, b, W, g, l, n, o, X, Y, q i
	var Z, aa, ab, ac, ad, r, s, t, ae, af, d, ag, ah, ai, aj, ak i
	var al, F, am, w, x, an, ao, f, G, y, ap, aq, ar, as, at, J i
	var au, K, av, aw, z, ax, ay, az, L, c, N, O, P, aA, A, Q i
	var C i
	var R j
	_, _, _, _ = aa, ac, ah, ai
	S = m.G0
	e = S - 16
	m.G0 = e
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 695, 1))))
	if T&2 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 852, 4))) = 1
h:
	U = *I(p.Add(a, v(u(l0))+696))
	Fn28629(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+652))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	if U&512 != 0 {
		goto i
	}
	l = 5
j:
	n = l << 2
	o = (n + 7) & 56
	if u(W-g) < u(o) {
		goto k
	}
	*I(p.Add(a, v(u(b))+4)) = g + o
	q = g
l:
	if q != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+80)) = 2008
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	aa = Fn9465(m, l0+85, Z)
	a = m.M
c:
	ai = 0
	aj = i(*H(p.Add(a, k[18])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aj)
	ak = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(l0))+597)) = ak
	Fn28610(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	L = 0
	*I(p.Add(a, v(u(l0))+648)) = L
	c = *I(p.Add(a, v(u(l0))+652))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if N == L {
		goto d
	}
	O = 0
	*I(p.Add(a, u(c))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = O
	P = 18399584
	*I(p.Add(a, v(u(c))+8)) = P
	*I(p.Add(a, v(u(c))+4)) = P
	aA = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = aA
	A = N
n:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if Q != 0 {
		A = Q
		goto n
	}
d:
	C = 1
e:
	m.G0 = e + 16
	return C
g:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 852, 4))) = D
	switch D {
	case 0:
		goto o
	case 1:
		goto h
	default:
	}
	*I(p.Add(a, v(u(l0))+648)) = 0
	goto d
o:
	E = 0
	*I(p.Add(a, v(u(l0))+648)) = E
	C = E
	goto e
a:
	return 0
k:
	X = Fn52150(m, b, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = X
	goto l
i:
	l = 7
	goto j
p:
	if s == 0 {
		goto q
	}
	base.MemoryFill(m, d, i(0), s)
q:
	F = n + 4
	am = *I(p.Add(a, v(u(b))+8))
	w = *I(p.Add(a, v(u(b))+4))
	x = (n + 11) & 56
	if u(am-w) < u(x) {
		goto r
	}
	*I(p.Add(a, v(u(b))+4)) = w + x
	f = w
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = f
	if F == 0 {
		goto t
	}
	base.MemoryFill(m, f, i(0), F)
t:
	if l2 == 0 {
		goto u
	}
	G = l2
	y = d
v:
	ap = Fn28627(m, l0, l, f, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	ar = *I(p.Add(a, v(u(l0))+696))
	as = Fn28626(m, l0, b, ar, e+4, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto b
	}
	J = G + -1
	if J != 0 {
		G = J
		y = y + 84
		goto v
	}
u:
	au = i(*B(p.Add(a, v(u(l0))+699)))
	if au&1 != 0 {
		goto f
	}
	K = 0
	av = Fn28611(m, l0, K, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+16))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ax != 254 {
		goto f
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 2))))
	*I(p.Add(a, v(u(l0))+716)) = ay
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = az
f:
	*I(p.Add(a, v(u(l0))+648)) = d
	C = 0
	goto e
m:
	R = base.I64_extend_i32_u(l2) * 84
	if base.I32_wrap_i64(j(v(R)>>32)) != 0 {
		*I(p.Add(a, v(u(l0))+80)) = 2027
		ab = *I(p.Add(a, base.MemoryEA(m, 0, 14841932, 4)))
		ac = Fn9465(m, l0+85, ab)
		a = m.M
		goto c
	}
	ad = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, v(u(b))+4))
	s = base.I32_wrap_i64(R)
	t = (s + 7) & -8
	if u(ad-r) < u(t) {
		goto w
	}
	*I(p.Add(a, v(u(b))+4)) = r + t
	d = r
x:
	if d != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+80)) = 2008
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	ah = Fn9465(m, l0+85, ag)
	a = m.M
	goto c
w:
	ae = Fn52150(m, b, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	goto x
r:
	an = Fn52150(m, b, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
	goto s
}
func Fn28903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, c, z, A, C, o, P, D, Q, R, T, U, q, d, E, g i
	var V, F, r, G, s, t, W, h, e, f, X, k, Y, H, Z, K i
	var L, aa, ab, ac, ad, ae, af, ag, w, l, ah, N, x, n, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var y, ax, ay, az j
	_, _, _, _ = Y, ab, ai, ap
	O = m.G0
	c = O - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if z != 0 {
		goto f
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = y
	*J(p.Add(a, v(u(l0))+52)) = 1099511628032
	A = 18399584
	*I(p.Add(a, v(u(l0))+48)) = A
	*I(p.Add(a, v(u(l0))+44)) = A
	C = 0
	*I(p.Add(a, v(u(l0))+40)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 4192
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 1))) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = o
a:
	m.G0 = c + 32
	return
f:
	Fn28903(m, l0, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(l1))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if T != 6 {
		goto g
	}
	E = q + 12
	if d == E {
		e = d
		goto d
	}
	g = d
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if V == l1 {
		e = g
		goto d
	}
	F = *I(p.Add(a, v(u(g))+4))
	if F == 0 {
		goto i
	}
	r = F
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if G != 0 {
		r = G
		goto j
	}
	h = r
k:
	if h != E {
		g = h
		goto h
	}
	e = h
d:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*J(p.Add(a, u(c))) = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(f)
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	Y = base.B2i32(k < f)
	if k < f {
		goto l
	}
	H = e + 16
m:
	Z = *I(p.Add(a, v(u(e))+20))
	if k < f {
		goto n
	}
	K = k
o:
	L = Fn9782(m, c+20, H, K)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = Fn18712(m, l0, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto p
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < au {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aw = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, av, aw&2147483647)
	a = m.M
	goto a
c:
	return
q:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < ar {
		goto a
	}
	as = *I(p.Add(a, v(u(c))+20))
	at = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, as, at&2147483647)
	a = m.M
	goto a
b:
	ao = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn17281(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto c
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if d == w {
		x = d
		goto e
	}
	l = d
r:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ah == l1 {
		x = l
		goto e
	}
	N = l + 4
	if N != w {
		l = N
		goto r
	}
	x = w
e:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = 0
	*B(p.Add(a, v(u(c))+16)) = b(n)
	*I(p.Add(a, v(u(c))+12)) = n
	*B(p.Add(a, v(u(c))+8)) = b(n)
	*I(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+4)) = (x - d) >> 2
	ai = Fn18712(m, l0, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto s
	}
	goto q
i:
	s = g
t:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != W {
		s = t
		goto t
	}
	h = t
	goto k
l:
	H = X
	goto m
n:
	K = Z
	goto o
p:
	ad = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < ae {
		goto u
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ag = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, af, ag&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto b
s:
	ak = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < al {
		goto v
	}
	am = *I(p.Add(a, v(u(c))+20))
	an = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, am, an&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
}
func Fn29149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var G, w, K, c, L, N, l, O, P, n, Q, o, R, S, T, q i
	var r, U, s, V, x, W, y, t, X, z, Y, Z, aa, ab, A, ac i
	var ad, d, ae, af, e, ag, ah, C, ai, aj, ak, f, al, g, am, D i
	var E i
	var F, an, ao j
	G = l7
	w = 0
	K = m.G0
	c = K - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = l6
	L = Fn24184(m, l0, w, l1, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		E = w
		goto c
	}
	*I(p.Add(a, v(u(c))+100)) = l3
	*I(p.Add(a, v(u(c))+96)) = l1
	if l4 != 0 {
		goto d
	}
	l = 9359917
e:
	*I(p.Add(a, v(u(c))+108)) = l
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, v(u(c))+104)) = O
	P = Fn9478(m, l)
	a = m.M
	if l5 != 0 {
		goto f
	}
	n = 9359917
g:
	*I(p.Add(a, v(u(c))+116)) = n
	*I(p.Add(a, v(u(c))+112)) = P
	Q = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, v(u(c))+120)) = Q
	o = 0
	*I(p.Add(a, v(u(c))+92)) = o
	*J(p.Add(a, v(u(c))+84)) = 0
	if l6 == 0 {
		q = o
		r = o
		goto h
	}
	Fn24838(m, c+84, c+124)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(c))+88))
	T = *I(p.Add(a, v(u(c))+84))
	q = T
	r = S
h:
	*I(p.Add(a, v(u(c))+60)) = 0
	F = 0
	*J(p.Add(a, v(u(c))+52)) = F
	*I(p.Add(a, v(u(c))+48)) = l1
	*I(p.Add(a, v(u(c))+36)) = 10283704
	*J(p.Add(a, v(u(c))+40)) = F
	Fn24187(m, c+52, q, r, (r-q)>>2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = l8
	*B(p.Add(a, v(u(c))+64)) = b(G)
	s = 0
	if l8 == s {
		x = s
		goto i
	}
	V = Fn9478(m, l8)
	a = m.M
	x = V
i:
	*I(p.Add(a, v(u(c))+76)) = l9
	*I(p.Add(a, v(u(c))+72)) = x
	if l9 == 0 {
		y = s
		goto j
	}
	W = Fn9478(m, l9)
	a = m.M
	y = W
j:
	*I(p.Add(a, v(u(c))+80)) = y
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, v(u(c))+28)) = c + 96
	X = 256
	*H(p.Add(a, v(u(c))+16)) = h(X)
	*I(p.Add(a, v(u(c))+12)) = 9359917
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, v(u(c))+8)) = l0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if z == t {
		goto k
	}
	*I(p.Add(a, v(u(c))+4)) = z
k:
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, u(c))) = 10840108
	*I(p.Add(a, v(u(l0))+v(k[20]))) = c
	Y = Fn29150(m, l0, l2, c+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto l
	}
	ah = i(*B(p.Add(a, v(u(c))+17)))
	if ah != 1 {
		goto m
	}
	C = *I(p.Add(a, v(u(c))+8))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 6944, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	*I(p.Add(a, v(u(C))+v(k[20]))) = aj
m:
	ak = i(*B(p.Add(a, v(u(c))+16)))
	f = *I(p.Add(a, v(u(c))+52))
	if f == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+56)) = f
	al = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, f, al-f)
	a = m.M
n:
	g = *I(p.Add(a, v(u(c))+84))
	if g == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+88)) = g
	am = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, g, am-g)
	a = m.M
o:
	if ak != 0 {
		goto p
	}
	D = Y
q:
	E = D
c:
	m.G0 = c + 128
	return E
b:
	return 0
d:
	l = l4
	goto e
f:
	n = l5
	goto g
a:
	af = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if e == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = e
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	Fn9018(m, e, ag-e)
	a = m.M
r:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
l:
	aa = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if ab != 1 {
		goto s
	}
	A = *I(p.Add(a, v(u(c))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6944, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(A))+v(k[20]))) = ad
s:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if d == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	Fn9018(m, d, ae-d)
	a = m.M
t:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
p:
	D = 0
	goto q
}
func Fn29758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var de, q, af, f, ag, ah, z, A, l, c, ac, ai, aj, ak, df, C i
	var dg, dh, bk, bl, bm, bn, bo, r, E, di, bp, dj, bq, al, br, dk i
	var bs, bt, bu, bv, am, dl, bw, O, P, aO, dm, bx, dn, do, an, by i
	var dp, bz, dq, bA, bB, Q, R, S, aP, dr, bC, ds, ao, bD, dt, bE i
	var du, ap, bF, dv, bG, dw, T, aQ, aq, ar, dx, bH, as, at, bI, bJ i
	var dy, aR, dz, U, au, aS, av, dA, bK, w, dB, dC, e, dD, bL, dE i
	var bM, aw, bN, dF, bO, bP, bQ, bR, bS, ax, dG, bT, F, h, dH, bU i
	var dI, bV, ay, bW, dJ, bX, bY, bZ, b0, az, dK, b1, G, k, dL, b2 i
	var dM, b3, aA, b4, dN, b5, b6, b7, b8, aB, dO, b9, dP, ca, dQ, cb i
	var aC, cc, dR, cd, ce, cf, cg, aD, dS, ch, aT, ci, cj, ck, dT, cl i
	var dU, cm, aE, cn, dV, co, cp, cq, cr, cs, aF, dW, ct, cu, cv, dX i
	var H, dY, dZ, cw, d0, n, cx, d1, V, d2, cy, aU, d3, aG, cz, aV i
	var d4, cA, W, t, cB, cC, cD, cE, cF, aW, d5, cG, aX, d6, aY, d7 i
	var o, cH, cI, aZ, aH, d8, cJ, a0, d9, aI, a1, ea, aJ, x, X, cK i
	var cL, cM, cN, cO, a2, eb, cP, a3, ec, aK, aL, g, ed, ee, Y, Z i
	var a4, ef, cQ, cR, cS, eg, cT, K, a5, cU, a6, a7, a8, a9, ba, eh i
	var cV, cW, aM, ad, cX, ei, bb, cY, cZ, c0, c1, ej, y, s, ek, aa i
	var ab, bc, el, c2, c3, c4, em, c5, L, bd, c6, be, bf, bg, bh, bi i
	var en, c7, c8, aN, ae, c9, eo, bj, da, db, dc, dd, ep, N i
	var eq, er, es, et, eu, ev, ew, ex d
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN j
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 j
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj j
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz j
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP j
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 j
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl j
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC j
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS j
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 j
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho j
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE j
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU j
	var hV, hW, hX, hY, hZ, h0, h1, h2 j
	_, _, _, _, _, _ = dn, dC, eg, ej, em, ep
	de = m.G0
	q = de - 16
	m.G0 = q
	af = l0
	f = l1
	ag = l3
	ah = l4
k:
	z = f + -48
	A = f + -32
	l = f + -16
	c = af
	ac = ah
	ai = 1 - ag
v:
	aj = (f - c) >> 4
	switch aj {
	case 0, 1:
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	}
	if 23 < aj {
		goto A
	}
	if ac&1 == 0 {
		goto B
	}
	dw = m.G0
	T = dw - 16
	m.G0 = T
	if c == f {
		goto m
	}
	aQ = 0
	aq = c
C:
	ar = aq + 16
	if ar == f {
		goto m
	}
	dx = Fn29759(m, ar, aq)
	a = m.M
	if dx == 0 {
		goto D
	}
	bH = T + 8
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(aq+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8))) = fq
	fr = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = fr
	as = aQ
E:
	at = c + as
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at+16)), 0, 8))) = fs
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(at+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at+24)), 0, 8))) = ft
	if as != 0 {
		goto F
	}
	aR = c
G:
	fu = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = fu
	fv = *J(p.Add(a, u(bH)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR+8)), 0, 8))) = fv
D:
	aQ = aQ + 16
	aq = ar
	goto C
H:
	m.G0 = q + 16
	return
a:
	goto H
I:
	d7 = m.G0
	o = d7 - 32
	m.G0 = o
	cH = 8
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(c+cH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+cH)), 0, 8))) = hx
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = hy
	cI = 0
J:
	aZ = cI + 16
	aH = aZ + c
	d8 = Fn29759(m, aH, o)
	a = m.M
	if d8 != 0 {
		cI = aZ
		goto J
	}
	if aZ == 16 {
		goto K
	}
	cJ = f
L:
	a0 = cJ + -16
	d9 = Fn29759(m, a0, o)
	a = m.M
	if d9 == 0 {
		cJ = a0
		goto L
	}
	aJ = a0
n:
	x = aH
	X = aJ
M:
	if u(X) <= u(x) {
		goto N
	}
	cK = 8
	cL = o + 24
	cM = x + cK
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 8))) = hz
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = hA
	cN = X + cK
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 8)))
	*J(p.Add(a, u(cM))) = hB
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(x))) = hC
	hD = *J(p.Add(a, u(cL)))
	*J(p.Add(a, u(cN))) = hD
	hE = *J(p.Add(a, v(u(o))+16))
	*J(p.Add(a, u(X))) = hE
	cO = x
O:
	a2 = cO + 16
	eb = Fn29759(m, a2, o)
	a = m.M
	if eb != 0 {
		cO = a2
		goto O
	}
	cP = X
P:
	a3 = cP + -16
	ec = Fn29759(m, a3, o)
	a = m.M
	if ec == 0 {
		cP = a3
		goto P
	}
	x = a2
	X = a3
	goto M
z:
	Q = c + 16
	R = c + 32
	S = c + 48
	aP = f + -16
	dr = m.G0
	bC = dr - 64
	m.G0 = bC
	Fn29761(m, c, Q, R, S, l2)
	a = m.M
	ds = Fn29759(m, aP, S)
	a = m.M
	if ds == 0 {
		goto j
	}
	fa = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	fb = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	*J(p.Add(a, u(S))) = fb
	ao = c + 56
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	bD = f + -8
	fd = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	*J(p.Add(a, u(ao))) = fd
	*J(p.Add(a, u(aP))) = fa
	*J(p.Add(a, u(bD))) = fc
	dt = Fn29759(m, S, R)
	a = m.M
	if dt == 0 {
		goto j
	}
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	ff = *J(p.Add(a, u(S)))
	*J(p.Add(a, u(R))) = ff
	bE = c + 40
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	fh = *J(p.Add(a, u(ao)))
	*J(p.Add(a, u(bE))) = fh
	*J(p.Add(a, u(S))) = fe
	*J(p.Add(a, u(ao))) = fg
	du = Fn29759(m, R, Q)
	a = m.M
	if du == 0 {
		goto j
	}
	fi = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	fj = *J(p.Add(a, u(R)))
	*J(p.Add(a, u(Q))) = fj
	ap = c + 24
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	bF = c + 40
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	*J(p.Add(a, u(ap))) = fl
	*J(p.Add(a, u(R))) = fi
	*J(p.Add(a, u(bF))) = fk
	dv = Fn29759(m, Q, c)
	a = m.M
	if dv == 0 {
		goto j
	}
	fm = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fn = *J(p.Add(a, u(Q)))
	*J(p.Add(a, u(c))) = fn
	bG = c + 8
	fo = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	fp = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(bG))) = fp
	*J(p.Add(a, u(Q))) = fm
	*J(p.Add(a, u(ap))) = fo
j:
	m.G0 = bC + 64
	goto a
y:
	O = c + 16
	P = c + 32
	aO = f + -16
	dm = m.G0
	bx = dm - 48
	m.G0 = bx
	dn = Fn29760(m, c, O, P, l2)
	a = m.M
	do = Fn29759(m, aO, P)
	a = m.M
	if do == 0 {
		goto l
	}
	eY = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(P))) = eZ
	an = c + 40
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	by = f + -8
	e1 = *J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8)))
	*J(p.Add(a, u(an))) = e1
	*J(p.Add(a, u(aO))) = eY
	*J(p.Add(a, u(by))) = e0
	dp = Fn29759(m, P, O)
	a = m.M
	if dp == 0 {
		goto l
	}
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	e3 = *J(p.Add(a, u(P)))
	*J(p.Add(a, u(O))) = e3
	bz = c + 24
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	e5 = *J(p.Add(a, u(an)))
	*J(p.Add(a, u(bz))) = e5
	*J(p.Add(a, u(P))) = e2
	*J(p.Add(a, u(an))) = e4
	dq = Fn29759(m, O, c)
	a = m.M
	if dq == 0 {
		goto l
	}
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	e7 = *J(p.Add(a, u(O)))
	*J(p.Add(a, u(c))) = e7
	bA = c + 8
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	bB = c + 24
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	*J(p.Add(a, u(bA))) = e9
	*J(p.Add(a, u(O))) = e6
	*J(p.Add(a, u(bB))) = e8
l:
	m.G0 = bx + 48
	goto a
x:
	r = c + 16
	E = f + -16
	di = m.G0
	bp = di - 80
	m.G0 = bp
	dj = Fn29759(m, r, c)
	a = m.M
	bq = Fn29759(m, E, r)
	a = m.M
	if dj != 0 {
		goto Q
	}
	if bq == 0 {
		goto d
	}
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(r))) = eF
	al = c + 24
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	br = f + -8
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	*J(p.Add(a, u(al))) = eH
	*J(p.Add(a, u(E))) = eE
	*J(p.Add(a, u(br))) = eG
	dk = Fn29759(m, r, c)
	a = m.M
	if dk == 0 {
		goto d
	}
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	eJ = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(c))) = eJ
	bs = c + 8
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	eL = *J(p.Add(a, u(al)))
	*J(p.Add(a, u(bs))) = eL
	*J(p.Add(a, u(r))) = eI
	*J(p.Add(a, u(al))) = eK
d:
	m.G0 = bp + 80
	goto a
w:
	ak = f + -16
	df = m.G0
	C = df - 16
	m.G0 = C
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = eq
	er = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, u(C))) = er
	dg = Fn29370(m, C+8, C)
	a = m.M
	if dg == 0 {
		goto R
	}
	dh = Fn29770(m, ak, c)
	a = m.M
	bk = dh
S:
	m.G0 = C + 16
	if bk == 0 {
		goto a
	}
	bl = 8
	bm = q + bl
	bn = c + bl
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = ey
	ez = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = ez
	bo = f + -8
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8)))
	*J(p.Add(a, u(bn))) = eA
	eB = *J(p.Add(a, u(ak)))
	*J(p.Add(a, u(c))) = eB
	eC = *J(p.Add(a, u(bm)))
	*J(p.Add(a, u(bo))) = eC
	eD = *J(p.Add(a, u(q)))
	*J(p.Add(a, u(ak))) = eD
	goto a
R:
	es = *D(p.Add(a, v(u(C))+8))
	et = *D(p.Add(a, u(C)))
	bk = base.F64_lt(es, et)
	goto S
Q:
	if bq != 0 {
		eM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		eN = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(c))) = eN
		bt = c + 8
		eO = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8)))
		bu = f + -8
		eP = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
		*J(p.Add(a, u(bt))) = eP
		*J(p.Add(a, u(E))) = eM
		*J(p.Add(a, u(bu))) = eO
		goto d
	}
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	eR = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(c))) = eR
	bv = c + 8
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	am = c + 24
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, u(bv))) = eT
	*J(p.Add(a, u(r))) = eQ
	*J(p.Add(a, u(am))) = eS
	dl = Fn29759(m, E, r)
	a = m.M
	if dl == 0 {
		goto d
	}
	eU = *J(p.Add(a, u(r)))
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(r))) = eV
	eW = *J(p.Add(a, u(am)))
	bw = f + -8
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	*J(p.Add(a, u(am))) = eX
	*J(p.Add(a, u(E))) = eU
	*J(p.Add(a, u(bw))) = eW
	goto d
A:
	if ai != 1 {
		goto T
	}
	if c == f {
		goto U
	}
	dC = Fn29769(m, c, f, f, l2)
	a = m.M
U:
	goto a
B:
	dz = m.G0
	U = dz - 16
	m.G0 = U
	if c == f {
		goto o
	}
	au = c
	aS = c + -16
V:
	av = au + 16
	if av == f {
		goto o
	}
	dA = Fn29759(m, av, au)
	a = m.M
	if dA == 0 {
		goto W
	}
	bK = U + 8
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(au+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = fw
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = fx
	w = aS
X:
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+40)), 0, 8))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+32)), 0, 8))) = fz
	dB = Fn29759(m, U, w)
	a = m.M
	if dB != 0 {
		w = w + -16
		goto X
	}
	fA = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = fA
	fB = *J(p.Add(a, u(bK)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8))) = fB
W:
	au = av
	aS = aS + 16
	goto V
m:
	m.G0 = T + 16
	goto a
Y:
	aR = bJ + 16
	goto G
F:
	bI = as + -16
	bJ = bI + c
	dy = Fn29759(m, T, bJ)
	a = m.M
	if dy != 0 {
		as = bI
		goto E
	}
	goto Y
o:
	m.G0 = U + 16
	goto a
T:
	e = c + aj<<3&-16
	if u(aj) < 129 {
		goto Z
	}
	dD = m.G0
	bL = dD - 80
	m.G0 = bL
	dE = Fn29759(m, e, c)
	a = m.M
	bM = Fn29759(m, l, e)
	a = m.M
	if dE != 0 {
		goto aa
	}
	if bM == 0 {
		goto e
	}
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(e))) = fD
	aw = e + 8
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	bN = f + -8
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 8)))
	*J(p.Add(a, u(aw))) = fF
	*J(p.Add(a, u(l))) = fC
	*J(p.Add(a, u(bN))) = fE
	dF = Fn29759(m, e, c)
	a = m.M
	if dF == 0 {
		goto e
	}
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fH = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(c))) = fH
	bO = c + 8
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8)))
	fJ = *J(p.Add(a, u(aw)))
	*J(p.Add(a, u(bO))) = fJ
	*J(p.Add(a, u(e))) = fG
	*J(p.Add(a, u(aw))) = fI
e:
	m.G0 = bL + 80
	F = c + 16
	h = e + -16
	dH = m.G0
	bU = dH - 80
	m.G0 = bU
	dI = Fn29759(m, h, F)
	a = m.M
	bV = Fn29759(m, A, h)
	a = m.M
	if dI != 0 {
		goto ab
	}
	if bV == 0 {
		goto f
	}
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(h))) = fX
	ay = e + -8
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	bW = f + -24
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 8)))
	*J(p.Add(a, u(ay))) = fZ
	*J(p.Add(a, u(A))) = fW
	*J(p.Add(a, u(bW))) = fY
	dJ = Fn29759(m, h, F)
	a = m.M
	if dJ == 0 {
		goto f
	}
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	f1 = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(F))) = f1
	bX = c + 24
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8)))
	f3 = *J(p.Add(a, u(ay)))
	*J(p.Add(a, u(bX))) = f3
	*J(p.Add(a, u(h))) = f0
	*J(p.Add(a, u(ay))) = f2
f:
	m.G0 = bU + 80
	G = c + 32
	k = e + 16
	dL = m.G0
	b2 = dL - 80
	m.G0 = b2
	dM = Fn29759(m, k, G)
	a = m.M
	b3 = Fn29759(m, z, k)
	a = m.M
	if dM != 0 {
		goto ac
	}
	if b3 == 0 {
		goto g
	}
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(k))) = gh
	aA = e + 24
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	b4 = f + -40
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 8)))
	*J(p.Add(a, u(aA))) = gj
	*J(p.Add(a, u(z))) = gg
	*J(p.Add(a, u(b4))) = gi
	dN = Fn29759(m, k, G)
	a = m.M
	if dN == 0 {
		goto g
	}
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	gl = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(G))) = gl
	b5 = c + 40
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 8)))
	gn = *J(p.Add(a, u(aA)))
	*J(p.Add(a, u(b5))) = gn
	*J(p.Add(a, u(k))) = gk
	*J(p.Add(a, u(aA))) = gm
g:
	m.G0 = b2 + 80
	dP = m.G0
	ca = dP - 80
	m.G0 = ca
	dQ = Fn29759(m, e, h)
	a = m.M
	cb = Fn29759(m, k, e)
	a = m.M
	if dQ != 0 {
		goto ad
	}
	if cb == 0 {
		goto h
	}
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(e))) = gC
	aC = e + 8
	gD = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	cc = e + 24
	gE = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	*J(p.Add(a, u(aC))) = gE
	*J(p.Add(a, u(k))) = gB
	*J(p.Add(a, u(cc))) = gD
	dR = Fn29759(m, e, h)
	a = m.M
	if dR == 0 {
		goto h
	}
	gF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	gG = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(h))) = gG
	cd = e + -8
	gH = *J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8)))
	gI = *J(p.Add(a, u(aC)))
	*J(p.Add(a, u(cd))) = gI
	*J(p.Add(a, u(e))) = gF
	*J(p.Add(a, u(aC))) = gH
h:
	m.G0 = ca + 80
	aT = 8
	ci = q + aT
	cj = c + aT
	gV = *J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = gV
	gW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = gW
	ck = e + aT
	gX = *J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8)))
	*J(p.Add(a, u(cj))) = gX
	gY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = gY
	gZ = *J(p.Add(a, u(ci)))
	*J(p.Add(a, u(ck))) = gZ
	g0 = *J(p.Add(a, u(q)))
	*J(p.Add(a, u(e))) = g0
ae:
	cu = ac & 1
	if cu != 0 {
		goto p
	}
	cv = c + -16
	dX = m.G0
	H = dX - 16
	m.G0 = H
	eu = *D(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = eu
	ev = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, u(H))) = ev
	dY = Fn29370(m, H+8, H)
	a = m.M
	if dY == 0 {
		goto af
	}
	dZ = Fn29770(m, cv, c)
	a = m.M
	cw = dZ
ag:
	m.G0 = H + 16
	if cw != 0 {
		goto p
	}
	d0 = m.G0
	n = d0 - 32
	m.G0 = n
	cx = 8
	hl = *J(p.Add(a, base.MemoryEA(m, v(u(c+cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+cx)), 0, 8))) = hl
	hm = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = hm
	d1 = Fn29759(m, n, f+-16)
	a = m.M
	if d1 != 0 {
		goto ah
	}
	V = c + 16
ai:
	if u(f) <= u(V) {
		aG = V
		goto q
	}
	d2 = Fn29759(m, n, V)
	a = m.M
	if d2 == 0 {
		V = V + 16
		goto ai
	}
	aG = V
q:
	if u(f) <= u(aG) {
		cA = f
		goto aj
	}
	cz = f
ak:
	aV = cz + -16
	d4 = Fn29759(m, n, aV)
	a = m.M
	if d4 != 0 {
		cz = aV
		goto ak
	}
	cA = aV
aj:
	W = cA
	t = aG
al:
	if u(W) <= u(t) {
		goto am
	}
	cB = 8
	cC = n + 24
	cD = t + cB
	hn = *J(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 8))) = hn
	ho = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = ho
	cE = W + cB
	hp = *J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8)))
	*J(p.Add(a, u(cD))) = hp
	hq = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(t))) = hq
	hr = *J(p.Add(a, u(cC)))
	*J(p.Add(a, u(cE))) = hr
	hs = *J(p.Add(a, v(u(n))+16))
	*J(p.Add(a, u(W))) = hs
	cF = t
an:
	aW = cF + 16
	d5 = Fn29759(m, n, aW)
	a = m.M
	if d5 == 0 {
		cF = aW
		goto an
	}
	cG = W
ao:
	aX = cG + -16
	d6 = Fn29759(m, n, aX)
	a = m.M
	if d6 != 0 {
		cG = aX
		goto ao
	}
	W = aX
	t = aW
	goto al
Z:
	dT = m.G0
	cl = dT - 80
	m.G0 = cl
	dU = Fn29759(m, c, e)
	a = m.M
	cm = Fn29759(m, l, c)
	a = m.M
	if dU != 0 {
		goto ap
	}
	if cm == 0 {
		goto i
	}
	g1 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	g2 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(c))) = g2
	aE = c + 8
	g3 = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	cn = f + -8
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8)))
	*J(p.Add(a, u(aE))) = g4
	*J(p.Add(a, u(l))) = g1
	*J(p.Add(a, u(cn))) = g3
	dV = Fn29759(m, c, e)
	a = m.M
	if dV == 0 {
		goto i
	}
	g5 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	g6 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = g6
	co = e + 8
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8)))
	g8 = *J(p.Add(a, u(aE)))
	*J(p.Add(a, u(co))) = g8
	*J(p.Add(a, u(c))) = g5
	*J(p.Add(a, u(aE))) = g7
i:
	m.G0 = cl + 80
	goto ae
aa:
	if bM != 0 {
		fK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		fL = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
		*J(p.Add(a, u(c))) = fL
		bP = c + 8
		fM = *J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8)))
		bQ = f + -8
		fN = *J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8)))
		*J(p.Add(a, u(bP))) = fN
		*J(p.Add(a, u(l))) = fK
		*J(p.Add(a, u(bQ))) = fM
		goto e
	}
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fP = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = fP
	bR = 8
	bS = c + bR
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8)))
	ax = e + bR
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, u(bS))) = fR
	*J(p.Add(a, u(e))) = fO
	*J(p.Add(a, u(ax))) = fQ
	dG = Fn29759(m, l, e)
	a = m.M
	if dG == 0 {
		goto e
	}
	fS = *J(p.Add(a, u(e)))
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(e))) = fT
	fU = *J(p.Add(a, u(ax)))
	bT = f + -8
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	*J(p.Add(a, u(ax))) = fV
	*J(p.Add(a, u(l))) = fS
	*J(p.Add(a, u(bT))) = fU
	goto e
ab:
	if bV != 0 {
		f4 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		f5 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		*J(p.Add(a, u(F))) = f5
		bY = c + 24
		f6 = *J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
		bZ = f + -24
		f7 = *J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8)))
		*J(p.Add(a, u(bY))) = f7
		*J(p.Add(a, u(A))) = f4
		*J(p.Add(a, u(bZ))) = f6
		goto f
	}
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(F))) = f9
	b0 = c + 24
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8)))
	az = e + -8
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(b0))) = gb
	*J(p.Add(a, u(h))) = f8
	*J(p.Add(a, u(az))) = ga
	dK = Fn29759(m, A, h)
	a = m.M
	if dK == 0 {
		goto f
	}
	gc = *J(p.Add(a, u(h)))
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(h))) = gd
	ge = *J(p.Add(a, u(az)))
	b1 = f + -24
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 8)))
	*J(p.Add(a, u(az))) = gf
	*J(p.Add(a, u(A))) = gc
	*J(p.Add(a, u(b1))) = ge
	goto f
ac:
	if b3 != 0 {
		gp = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
		gq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		*J(p.Add(a, u(G))) = gq
		b6 = c + 40
		gr = *J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8)))
		b7 = f + -40
		gs = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8)))
		*J(p.Add(a, u(b6))) = gs
		*J(p.Add(a, u(z))) = gp
		*J(p.Add(a, u(b7))) = gr
		goto g
	}
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(G))) = gu
	b8 = c + 40
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8)))
	aB = e + 24
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, u(b8))) = gw
	*J(p.Add(a, u(k))) = gt
	*J(p.Add(a, u(aB))) = gv
	dO = Fn29759(m, z, k)
	a = m.M
	if dO == 0 {
		goto g
	}
	gx = *J(p.Add(a, u(k)))
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(k))) = gy
	gz = *J(p.Add(a, u(aB)))
	b9 = f + -40
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8)))
	*J(p.Add(a, u(aB))) = gA
	*J(p.Add(a, u(z))) = gx
	*J(p.Add(a, u(b9))) = gz
	goto g
ad:
	if cb != 0 {
		gJ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		gK = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, u(h))) = gK
		ce = e + -8
		gL = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8)))
		cf = e + 24
		gM = *J(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 8)))
		*J(p.Add(a, u(ce))) = gM
		*J(p.Add(a, u(k))) = gJ
		*J(p.Add(a, u(cf))) = gL
		goto h
	}
	gN = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(h))) = gO
	cg = e + -8
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8)))
	aD = e + 8
	gQ = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(cg))) = gQ
	*J(p.Add(a, u(e))) = gN
	*J(p.Add(a, u(aD))) = gP
	dS = Fn29759(m, k, e)
	a = m.M
	if dS == 0 {
		goto h
	}
	gR = *J(p.Add(a, u(e)))
	gS = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(e))) = gS
	gT = *J(p.Add(a, u(aD)))
	ch = e + 24
	gU = *J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8)))
	*J(p.Add(a, u(aD))) = gU
	*J(p.Add(a, u(k))) = gR
	*J(p.Add(a, u(ch))) = gT
	goto h
ap:
	if cm != 0 {
		g9 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		ha = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
		*J(p.Add(a, u(e))) = ha
		cp = e + 8
		hb = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
		cq = f + -8
		hc = *J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8)))
		*J(p.Add(a, u(cp))) = hc
		*J(p.Add(a, u(l))) = g9
		*J(p.Add(a, u(cq))) = hb
		goto i
	}
	hd = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	he = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(e))) = he
	cr = 8
	cs = e + cr
	hf = *J(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 8)))
	aF = c + cr
	hg = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*J(p.Add(a, u(cs))) = hg
	*J(p.Add(a, u(c))) = hd
	*J(p.Add(a, u(aF))) = hf
	dW = Fn29759(m, l, c)
	a = m.M
	if dW == 0 {
		goto i
	}
	hh = *J(p.Add(a, u(c)))
	hi = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(c))) = hi
	hj = *J(p.Add(a, u(aF)))
	ct = f + -8
	hk = *J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8)))
	*J(p.Add(a, u(aF))) = hk
	*J(p.Add(a, u(l))) = hh
	*J(p.Add(a, u(ct))) = hj
	goto i
p:
	goto I
af:
	ew = *D(p.Add(a, v(u(H))+8))
	ex = *D(p.Add(a, u(H)))
	cw = base.F64_lt(ew, ex)
	goto ag
aq:
	c = t
	ac = 0
	ai = ai + 1
	goto v
ah:
	cy = c
ar:
	aU = cy + 16
	d3 = Fn29759(m, n, aU)
	a = m.M
	if d3 == 0 {
		cy = aU
		goto ar
	}
	aG = aU
	goto q
am:
	aY = t + -16
	if c == aY {
		goto as
	}
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	*J(p.Add(a, u(c))) = ht
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = hu
as:
	hv = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = hv
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8))) = hw
	m.G0 = n + 32
	goto aq
at:
	aL = 0 - ai
	g = *I(p.Add(a, u(q)))
	ed = i(*B(p.Add(a, v(u(q))+4)))
	if ed != 1 {
		goto r
	}
	ee = m.G0
	Y = ee - 32
	m.G0 = Y
	Z = 1
	switch (g - c) >> 4 {
	case 0, 1:
		y = Z
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	cS = c + 32
	eg = Fn29760(m, c, c+16, cS, l2)
	a = m.M
	cT = 0
	a5 = c + 48
	a6 = cS
	a8 = cT
	ba = cT
	K = a5
	cU = a6
	a7 = a8
	a9 = ba
ay:
	if K == g {
		y = 1
		goto b
	}
	eh = Fn29759(m, K, cU)
	a = m.M
	if eh == 0 {
		c0 = a9
		goto s
	}
	cV = 8
	cW = Y + cV
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(K+cV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 8))) = hN
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = hO
	aM = a7
az:
	ad = c + aM
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(ad+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+56)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(ad+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+48)), 0, 8))) = hQ
	if aM != -32 {
		goto aA
	}
	bb = c
aB:
	hR = *J(p.Add(a, u(Y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8))) = hR
	cY = 8
	hS = *J(p.Add(a, u(cW)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bb+cY)), 0, 8))) = hS
	cZ = a9 + 1
	if cZ != cY {
		c0 = cZ
		goto s
	}
	y = base.B2i32(K+16 == g)
b:
	m.G0 = Y + 32
	s = g + 16
	ek = m.G0
	aa = ek - 32
	m.G0 = aa
	ab = 1
	switch (f - s) >> 4 {
	case 0, 1:
		N = ab
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	c4 = g + 48
	em = Fn29760(m, s, g+32, c4, l2)
	a = m.M
	c5 = 0
	bd = g + 64
	be = c4
	bg = c5
	bi = c5
	L = bd
	c6 = be
	bf = bg
	bh = bi
aG:
	if L == f {
		N = 1
		goto c
	}
	en = Fn29759(m, L, c6)
	a = m.M
	if en == 0 {
		dc = bh
		goto t
	}
	c7 = 8
	c8 = aa + c7
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(L+c7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 8))) = hX
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = hY
	aN = bf
aH:
	ae = s + aN
	hZ = *J(p.Add(a, base.MemoryEA(m, v(u(ae+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+56)), 0, 8))) = hZ
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(ae+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+48)), 0, 8))) = h0
	if aN != -32 {
		goto aI
	}
	bj = s
aJ:
	h1 = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = h1
	da = 8
	h2 = *J(p.Add(a, u(c8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bj+da)), 0, 8))) = h2
	db = bh + 1
	if db != da {
		dc = db
		goto t
	}
	N = base.B2i32(L+16 == f)
c:
	m.G0 = aa + 32
	if N == 0 {
		goto aK
	}
	if y == 0 {
		af = c
		f = g
		ag = aL
		ah = ac
		goto k
	}
	goto a
K:
	aI = f
aL:
	if u(aI) <= u(aH) {
		aJ = aI
		goto n
	}
	a1 = aI + -16
	ea = Fn29759(m, a1, o)
	a = m.M
	if ea == 0 {
		aI = a1
		goto aL
	}
	aJ = a1
	goto n
N:
	aK = x + -16
	if c == aK {
		goto aM
	}
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
	*J(p.Add(a, u(c))) = hF
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(x+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = hG
aM:
	hH = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = hH
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))) = b(base.B2i32(u(aJ) <= u(aH)))
	*I(p.Add(a, u(q))) = aK
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+-8)), 0, 8))) = hI
	m.G0 = o + 32
	goto at
r:
	Fn29758(m, c, g, l2, aL, cu)
	a = m.M
	af = g + 16
	ag = aL
	ah = 0
	goto k
av:
	ej = Fn29760(m, c, c+16, g+-16, l2)
	a = m.M
	y = Z
	goto b
ax:
	Fn29762(m, c, c+16, c+32, c+48, g+-16, l2)
	a = m.M
	y = Z
	goto b
aw:
	Fn29761(m, c, c+16, c+32, g+-16, l2)
	a = m.M
	y = Z
	goto b
au:
	a4 = g + -16
	ef = Fn29759(m, a4, c)
	a = m.M
	if ef == 0 {
		y = Z
		goto b
	}
	hJ = *J(p.Add(a, u(c)))
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	*J(p.Add(a, u(c))) = hK
	cQ = c + 8
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8)))
	cR = g + -8
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 8)))
	*J(p.Add(a, u(cQ))) = hM
	*J(p.Add(a, u(a4))) = hJ
	*J(p.Add(a, u(cR))) = hL
	y = Z
	goto b
s:
	c1 = 16
	a5 = K + c1
	a6 = K
	a8 = a7 + c1
	ba = c0
	K = a5
	cU = a6
	a7 = a8
	a9 = ba
	goto ay
aN:
	bb = c + cX + 48
	goto aB
aA:
	cX = aM + -16
	ei = Fn29759(m, Y, ad+16)
	a = m.M
	if ei != 0 {
		aM = cX
		goto az
	}
	goto aN
aK:
	if y == 0 {
		goto r
	}
	af = s
	ag = aL
	ah = ac
	goto k
aD:
	ep = Fn29760(m, s, g+32, f+-16, l2)
	a = m.M
	N = ab
	goto c
aF:
	Fn29762(m, s, g+32, g+48, g+64, f+-16, l2)
	a = m.M
	N = ab
	goto c
aE:
	Fn29761(m, s, g+32, g+48, f+-16, l2)
	a = m.M
	N = ab
	goto c
aC:
	bc = f + -16
	el = Fn29759(m, bc, s)
	a = m.M
	if el == 0 {
		N = ab
		goto c
	}
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	*J(p.Add(a, u(s))) = hU
	c2 = g + 24
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 8)))
	c3 = f + -8
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 8)))
	*J(p.Add(a, u(c2))) = hW
	*J(p.Add(a, u(bc))) = hT
	*J(p.Add(a, u(c3))) = hV
	N = ab
	goto c
t:
	dd = 16
	bd = L + dd
	be = L
	bg = bf + dd
	bi = dc
	L = bd
	c6 = be
	bf = bg
	bh = bi
	goto aG
u:
	bj = s + c9 + 48
	goto aJ
aI:
	c9 = aN + -16
	eo = Fn29759(m, aa, ae+16)
	a = m.M
	if eo != 0 {
		aN = c9
		goto aH
	}
	goto u
	goto u
}
func Fn30196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, d, h, c, k, l, t, b, f, n, o, r, N, O, w, x i
	var y, z, P, Q, R, S, T, U, V, W, e, X, Y, A, Z, aa i
	var C, ab, ac, ad, ae, s, D, E, F, af, ag, G, ah, ai, aj, ak i
	var al, q, g, am, H, an, K, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC j
	_, _, _, _, _, _, _ = P, V, X, Z, ab, ad, af
	L = m.G0
	d = L - 16
	m.G0 = d
	h = l0
	c = l1
	k = l3
	l = l4
c:
	t = c + -16
	b = h
	f = l
	n = 1 - k
f:
	o = (c - b) >> 4
	switch o {
	case 0, 1:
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
	if 23 < o {
		goto k
	}
	if f&1 == 0 {
		goto l
	}
	Fn30201(m, b, c, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
m:
	Fn30205(m, d, b, c, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 0 - n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if am != 1 {
		goto d
	}
	H = Fn30206(m, b, g, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	K = g + 16
	ao = Fn30206(m, K, c, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto n
	}
	if H == 0 {
		h = b
		c = g
		k = q
		l = f
		goto c
	}
	goto b
j:
	Fn30200(m, b, b+16, b+32, b+48, c+-16, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	Fn30199(m, b, b+16, b+32, c+-16, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	P = Fn30198(m, b, b+16, c+-16, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	r = c + -16
	N = Fn30197(m, r, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	w = 8
	x = d + w
	y = b + w
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = as
	z = c + -8
	at = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(y))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	av = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(z))) = av
	aw = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(r))) = aw
	goto b
a:
	return
k:
	if n != 1 {
		goto o
	}
	V = Fn30203(m, b, c, c, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
l:
	Fn30202(m, b, c, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
o:
	e = b + o<<3&-16
	if u(o) < 129 {
		goto p
	}
	X = Fn30198(m, b, e, t, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = e + -16
	Z = Fn30198(m, b+16, A, c+-32, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = e + 16
	ab = Fn30198(m, b+32, C, c+-48, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn30198(m, A, e, C, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = 8
	D = d + s
	E = b + s
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ay
	F = e + s
	az = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = aA
	aB = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(F))) = aB
	aC = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(e))) = aC
q:
	G = f & 1
	if G != 0 {
		goto e
	}
	ah = Fn30197(m, b+-16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto e
	}
	aj = Fn30204(m, b, c, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = aj
	f = 0
	n = n + 1
	goto f
p:
	af = Fn30198(m, e, b, t, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
e:
	goto m
d:
	Fn30196(m, b, g, l2, q, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = g + 16
	k = q
	l = 0
	goto c
n:
	if H == 0 {
		goto d
	}
	h = K
	k = q
	l = f
	goto c
}
func Fn35183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, o, q, H, r, K, L, s, e, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, t, f, c, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, w, h, ay, az, k, aA, l, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, x, y, z, A, aK, n, aL, B, aM, aN, aO, aP, aQ, aR i
	var aS, aT, C, g i
	var aU, aV, aW, aX, aY, aZ, a0, a1, E, a2, a3, a4, a5, a6, a7 d
	var F, a8 j
	_, _, _ = aM, aO, aQ
	G = m.G0
	b = G - 64
	m.G0 = b
	o = l0 + 112
	q = Fn35189(m, l0, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	r = Fn35190(m, l0, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	aU = Fn29895(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 4614256656552045848
	s = 0
	*I(p.Add(a, v(u(b))+52)) = s
	*J(p.Add(a, v(u(b))+44)) = 0
	e = s
d:
	if e != 112 {
		goto e
	}
	F = 0
	*J(p.Add(a, u(b))) = F
	*J(p.Add(a, v(u(b))+32)) = F
	Fn29896(m, b+44, b, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aV = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = aV
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8))) = aW
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aX = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = aX
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 8))) = aY
	am = m.G0
	t = 16
	f = am - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 44
	Fn29909(m, f+12)
	a = m.M
	m.G0 = f + t
	m.G0 = b + 64
	return
c:
	return
b:
	e = e + 56
	goto d
a:
	aS = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = m.G0
	C = 16
	g = aT - C
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 44
	Fn29909(m, g+12)
	a = m.M
	m.G0 = g + C
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto c
e:
	c = l0 + e
	an = Fn35185(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = aZ
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = a0
	*J(p.Add(a, u(b))) = 4609753056924675352
	ax = m.G0
	w = 16
	h = ax - w
	m.G0 = h
	ay = Fn29441(m, b+32, b, h+15)
	a = m.M
	m.G0 = h + w
	if ay != 0 {
		goto b
	}
	a1 = Fn29898(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+16)) = a1
	k = 16
	aA = m.G0
	l = aA - k
	m.G0 = l
	aB = Fn29441(m, b+24, b+k, l+15)
	a = m.M
	m.G0 = l + k
	if aB != 0 {
		goto b
	}
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = a2
	x = b + 56
	y = 16
	z = b + y
	A = 0
	aK = m.G0
	n = aK - y
	m.G0 = n
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if base.F64_lt(a3, a4) == A {
		B = A
		goto f
	}
	aL = Fn29441(m, z, x, n+15)
	a = m.M
	B = aL ^ 1
f:
	m.G0 = n + 16
	if B == 0 {
		goto g
	}
	*D(p.Add(a, u(b))) = E
	a5 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, v(u(b))+8)) = a5
	aM = Fn29899(m, b+44, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	a6 = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(a6, d(-6.283185307179586))
	*D(p.Add(a, u(b))) = aU
	aO = Fn29899(m, b+44, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
g:
	*D(p.Add(a, u(b))) = E
	a7 = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = a7
	aQ = Fn29899(m, b+44, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn35223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, b, s, t, w, c, x, y, z, A, B, h, C, k, E, F i
	var G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, l, e i
	var f, g, af, ag, n, o j
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, q d
	_ = Z
	r = m.G0
	b = r - 64
	m.G0 = b
	if l5 == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = s
f:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	c = Fn36530(m, w, l0, l1+4, l2+-4, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if c != 0 {
		goto g
	}
	e = -1
c:
	m.G0 = b + 64
	return e
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	l = 0
	q = *D(p.Add(a, u(l4)))
	if base.F64_eq(q, q) != 0 {
		e = l
		goto c
	}
	n = 9218868437227405311
	*J(p.Add(a, v(u(l4))+24)) = n
	o = -4503599627370497
	*J(p.Add(a, v(u(l4))+16)) = o
	*J(p.Add(a, v(u(l4))+8)) = n
	*J(p.Add(a, u(l4))) = o
	e = l
	goto c
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8))) = as
	goto e
d:
	Y = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	if Y == 0 {
		goto i
	}
	m.ExcPending = 1
b:
	return 0
g:
	if l0 == 0 {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
j:
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = f
	*J(p.Add(a, v(u(b))+24)) = f
	*I(p.Add(a, v(u(b))+8)) = 10841228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	*J(p.Add(a, v(u(b))+48)) = f
	h = 10841320
	*I(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(b))+40)) = h
	Fn35141(m, c, l0, b+8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		ah = *D(p.Add(a, v(u(b))+24))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ah
		ai = *D(p.Add(a, v(u(b))+48))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = ai
		aj = *D(p.Add(a, v(u(b))+32))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8))) = aj
		ak = *D(p.Add(a, v(u(b))+56))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8))) = ak
		goto e
	}
a:
	U = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	m.T0[W].(func(*base.Module, i))(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto d
k:
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+8)) = 10841468
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	*J(p.Add(a, v(u(b))+48)) = g
	k = 10841392
	*I(p.Add(a, v(u(b))+16)) = k
	*I(p.Add(a, v(u(b))+40)) = k
	Fn35141(m, c, l0, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	al = *D(p.Add(a, v(u(b))+24))
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 152, 4)))
	am = m.T0[G].(func(*base.Module, i, d) d)(m, l0, al)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = am
	an = *D(p.Add(a, v(u(b))+48))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 152, 4)))
	ao = m.T0[L].(func(*base.Module, i, d) d)(m, l0, an)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = ao
	ap = *D(p.Add(a, v(u(b))+32))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 152, 4)))
	aq = m.T0[P].(func(*base.Module, i, d) d)(m, l0, ap)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8))) = aq
	ar = *D(p.Add(a, v(u(b))+56))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 152, 4)))
	as = m.T0[S].(func(*base.Module, i, d) d)(m, l0, ar)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
i:
	m.G0 = b
	Z = Fn9042(m, i(ag))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = -1
	goto c
}
func Fn36532(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, q, r, s, e, t, w, x, f, y, z, A, g, B, C i
	var D, h, E, F, G, k, H, J, K, l, L, N, O, n, P, Q i
	var R, o, S, T, d i
	var U, V, W, X, Y, Z, aa j
	c = m.G0
	b = Fn36535(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn36536(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r + -1 {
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
	default:
	}
	o = Fn9036(m, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706668
	Fn9040(m, o, 9706680, 3542)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return d
i:
	n = Fn9012(m, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn36543(m, n, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	d = n
	goto b
h:
	l = Fn9012(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn36542(m, l, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto k
	}
	d = l
	goto b
g:
	k = Fn9012(m, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn36541(m, k, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	d = k
	goto b
f:
	h = Fn9012(m, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn36540(m, h, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	d = h
	goto b
e:
	g = Fn9012(m, 44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn36539(m, g, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto n
	}
	d = g
	goto b
d:
	f = Fn9012(m, 20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn36538(m, f, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto o
	}
	d = f
	goto b
c:
	e = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn36537(m, e, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto p
	}
	d = e
	goto b
a:
	return 0
p:
	x = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
o:
	A = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, f, 20)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
n:
	D = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 44)
	a = m.M
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
m:
	G = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, h, 20)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
l:
	K = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, k, 20)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
k:
	O = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, l, 20)
	a = m.M
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
j:
	R = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, n, 20)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn36534(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, q, r, s, e, t, w, x, f, y, z, A, g, B, C i
	var D, h, E, F, G, k, H, J, K, l, L, N, O, n, P, Q i
	var R, o, S, T, d i
	var U, V, W, X, Y, Z, aa j
	c = m.G0
	b = Fn36544(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn36545(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r + -1 {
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
	default:
	}
	o = Fn9036(m, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706668
	Fn9040(m, o, 9706680, 3542)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return d
i:
	n = Fn9012(m, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn36552(m, n, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	d = n
	goto b
h:
	l = Fn9012(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn36551(m, l, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto k
	}
	d = l
	goto b
g:
	k = Fn9012(m, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn36550(m, k, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	d = k
	goto b
f:
	h = Fn9012(m, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn36549(m, h, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	d = h
	goto b
e:
	g = Fn9012(m, 44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn36548(m, g, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto n
	}
	d = g
	goto b
d:
	f = Fn9012(m, 20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn36547(m, f, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto o
	}
	d = f
	goto b
c:
	e = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn36546(m, e, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto p
	}
	d = e
	goto b
a:
	return 0
p:
	x = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
o:
	A = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, f, 20)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
n:
	D = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 44)
	a = m.M
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
m:
	G = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, h, 20)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
l:
	K = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, k, 20)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
k:
	O = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, l, 20)
	a = m.M
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
j:
	R = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, n, 20)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn36543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, h, k, e, l, n, o, b, c, q, r, s, t, w, f i
	var x, y, z, A, B i
	var C j
	_ = A
	g = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto d
	}
	h = Fn16390(m, d, 20000, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if h != 0 {
		goto f
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842616
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	*J(p.Add(a, v(u(l0))+4)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l
	n = Fn36599(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = e
g:
	if u(n) <= u(b) {
		goto h
	}
	c = Fn36532(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn34772(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = b + 1
	goto g
b:
	z = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	A = Fn34957(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
f:
	f = Fn9036(m, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto a
h:
	return
c:
	goto a
}
func Fn36552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, h, k, e, l, n, o, b, c, q, r, s, t, w, f i
	var x, y, z, A, B i
	var C j
	_ = A
	g = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto d
	}
	h = Fn16390(m, d, 20000, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if h != 0 {
		goto f
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842696
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	*J(p.Add(a, v(u(l0))+4)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l
	n = Fn36606(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = e
g:
	if u(n) <= u(b) {
		goto h
	}
	c = Fn36534(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn34787(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = b + 1
	goto g
b:
	z = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	A = Fn34973(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
f:
	f = Fn9036(m, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto a
h:
	return
c:
	goto a
}
func Fn36803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, G, o, H, J, q, K, L, N, k, O, P, Q, R, S i
	var T, r, U, V, W, s, X, Y, Z, aa, ab, f, ac, ad, ae, af i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, l, d, as, at i
	var au, g, av, aw, ax, ay, az, t, aA, aB, aC, w, aD, x, y, aE i
	var aF, aG, aH, e, aI, z, aJ, aK, aL, aM, A, aN, aO, n, C, aP i
	var aQ, aR, D, aS, E, h i
	var aT, aU j
	_, _ = aF, aN
	F = m.G0
	c = F - 64
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 144, 4)))
	q = m.T0[J].(func(*base.Module, i, i) i)(m, o, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	k = l0 + 106
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 664, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn36646(m, N, c+60, k, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))))
	if V != 0 {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(s)
	if s != 0 {
		h = 0
		goto c
	}
	if q != 0 {
		goto i
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 664, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = Z
	Fn52178(m, 3037, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D != 0 {
		E = 0
		goto j
	}
	aS = Fn9923(m, l0)
	a = m.M
	E = aS
j:
	h = E
c:
	m.G0 = c + 64
	return h
a:
	return 0
e:
	aN = Fn35208(m, c+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+52))
	C = 0
	*I(p.Add(a, v(u(c))+52)) = C
	if n == C {
		goto k
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	h = A
	goto c
h:
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(aM)
	h = 0
	goto c
i:
	f = *I(p.Add(a, v(u(c))+60))
	if f == 0 {
		goto f
	}
	ac = 0
	*B(p.Add(a, v(u(c))+56)) = b(ac)
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	af = Fn43028(m, ae, f, c+56)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	ah = i(*B(p.Add(a, v(u(c))+56)))
	if ah != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+32)) = f
	Fn52178(m, 3548, 0, c+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
f:
	aj = Fn28758(m, l1, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 3 < u(al) {
		goto l
	}
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 664, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = ao
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
l:
	ar = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = f
	l = 0
	*I(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+52)) = l
	d = Fn9012(m, 48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		e = l
		goto d
	}
	at = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	base.MemoryFill(m, d+4, i(0), i(40))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = av
	*I(p.Add(a, v(u(g))+184)) = d
	*I(p.Add(a, v(u(c))+48)) = d
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 664, 4)))
	t = m.T0[az].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		y = g
		goto g
	}
	aB = Fn36553(m, ax, t, l1, c+56, c+52, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		y = t
		goto g
	}
	if aB == 0 {
		A = l1
		goto e
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 0 {
		x = 0
		goto m
	}
	aD = Fn9923(m, l0)
	a = m.M
	x = aD
m:
	A = x
	goto e
d:
	aI = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = z
	if e == z {
		goto n
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	m.T0[aK].(func(*base.Module, i))(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
g:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn35208(m, c+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		e = y
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	e = aH
	goto d
}
func Fn40834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, c, r, l, C, e, E, F, ak, al, G, am, K, n, s, f i
	var t, q, an, ao, ap, aq, ar, L, as, at, w, au, N, av, O, aw i
	var ax, x, P, ay, g, az, aA, Q, R, S, aB, y, T, aC, k, aD i
	var aE, aF, aG, U, o, V, aH, aI, aJ, aK, aL, aM, aN, aO, z, aP i
	var aQ, W, X, aR, Y, aS, aT, Z, aU, aa, aV, ab, ac, A, ad, aW i
	var ae, af, ag, ah, aX, aY, aZ, a0 j
	var a1, a2, a3, a4, a5, a6, ai, a7, a8 d
	_, _ = as, aP
	aj = m.G0
	c = aj - 224
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	C = base.I32_div_s(r-l, i(24))
	if u(C) < 2 {
		goto a
	}
	if r == l {
		goto a
	}
	e = c + 136
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ae
	af = -1
	*J(p.Add(a, v(u(e))+56)) = af
	E = -1
	*I(p.Add(a, v(u(e))+16)) = E
	*J(p.Add(a, v(u(e))+8)) = af
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(F)
	*I(p.Add(a, v(u(e))+76)) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(F)
	Fn29300(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ae
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = a1
	a2 = *D(p.Add(a, v(u(l))+8))
	*D(p.Add(a, v(u(c))+120)) = a2
	G = c + 160
	am = base.I32_div_s(al-ak, i(88))
	K = 0
	n = l + 40
	s = K
	f = am
	t = K
	q = 1
f:
	if n+-16 != r {
		goto g
	}
	an = *I(p.Add(a, v(u(e))+64))
	if an == 0 {
		w = f
		goto h
	}
	ao = i(*B(p.Add(a, v(u(e))+72)))
	if ao != 0 {
		L = f
		goto i
	}
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = *I(p.Add(a, u(l1)))
	ar = base.I32_div_s(ap-aq, i(88))
	L = ar
i:
	as = Fn29855(m, l1, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	w = L
h:
	au = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, u(l1)))
	av = base.I32_div_s(au-N, i(88))
	if u(av) <= u(w) {
		goto a
	}
	O = N + w*88
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 1))))
	if aw != 0 {
		goto a
	}
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 81, 1))) = b(ax)
a:
	m.G0 = c + 224
	return
g:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a3
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = a4
	*I(p.Add(a, v(u(c))+100)) = c + 104
	*I(p.Add(a, v(u(c))+96)) = c + 120
	*J(p.Add(a, v(u(c))+88)) = 0
	x = c + 96
	P = c + 88
	ay = m.G0
	g = ay - 16
	m.G0 = g
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = a5
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*D(p.Add(a, u(g))) = a6
	ai = Fn29860(m, g+8, g)
	a = m.M
	if base.F64_lt(ai, d(0)) != 0 {
		goto j
	}
	Q = 0
k:
	if base.F64_gt(ai, d(0)) != 0 {
		goto l
	}
	R = Q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = R
	Fn29861(m, x, P)
	a = m.M
	m.G0 = g + 16
	S = 0
	aB = *I(p.Add(a, v(u(c))+88))
	if aB != 0 {
		o = S
		goto c
	}
	y = c + 96
	T = 0
	aC = m.G0
	k = aC - 16
	m.G0 = k
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a7
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*D(p.Add(a, u(k))) = a8
	aF = Fn29370(m, k+8, k)
	a = m.M
	if aF == T {
		U = T
		goto n
	}
	aG = Fn29862(m, y)
	a = m.M
	U = aG
n:
	m.G0 = k + 16
	if U == 0 {
		o = S
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	o = 1
c:
	V = *I(p.Add(a, v(u(e))+64))
	if V == 0 {
		Y = f
		goto o
	}
	aH = *I(p.Add(a, v(u(c))+88))
	aI = *I(p.Add(a, u(e)))
	if aH != aI {
		goto d
	}
	if 10 < u(V) {
		goto d
	}
	aJ = *I(p.Add(a, v(u(c))+92))
	aK = *I(p.Add(a, v(u(e))+4))
	if aJ == aK {
		aa = f
		goto e
	}
d:
	aL = i(*B(p.Add(a, v(u(e))+72)))
	if aL != 0 {
		z = f
		goto p
	}
	aM = *I(p.Add(a, v(u(l1))+4))
	aN = *I(p.Add(a, u(l1)))
	aO = base.I32_div_s(aM-aN, i(88))
	z = aO
p:
	aP = Fn29855(m, l1, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	ag = 0
	*J(p.Add(a, v(u(c))+64)) = ag
	ah = -1
	*J(p.Add(a, v(u(c))+56)) = ah
	W = -1
	*I(p.Add(a, v(u(c))+16)) = W
	*J(p.Add(a, v(u(c))+8)) = ah
	X = 0
	*H(p.Add(a, v(u(c))+80)) = h(X)
	*I(p.Add(a, v(u(c))+76)) = W
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(X)
	Fn29300(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ag
	base.MemoryCopy(m, e, c, i(82))
	aR = *I(p.Add(a, v(u(e))+64))
	if aR != 0 {
		aa = z
		goto e
	}
	Y = z
o:
	*I(p.Add(a, v(u(e))+56)) = s
	*I(p.Add(a, v(u(e))+76)) = t
	*B(p.Add(a, v(u(e))+72)) = b(o)
	*I(p.Add(a, v(u(e))+68)) = C
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aX
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aS
	if (o|(q^-1))&1 != 0 {
		Z = q
		goto q
	}
	aT = 1
	*B(p.Add(a, v(u(e))+80)) = b(aT)
	Z = 0
q:
	aY = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aY
	Fn40837(m, G, c+120, c+104, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ab = Y
	ac = Z
r:
	A = 1
	ad = s + A
	*I(p.Add(a, v(u(e))+60)) = ad
	aW = *I(p.Add(a, v(u(e))+64))
	*I(p.Add(a, v(u(e))+64)) = aW + A
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aZ
	a0 = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = a0
	n = n + 24
	s = ad
	f = ab
	t = t + (o ^ A)
	q = ac
	goto f
b:
	return
j:
	Q = -1
	goto k
l:
	R = 1
	goto m
e:
	Fn40838(m, G, c+120, c+104, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	ab = aa
	ac = q
	goto r
}
func Fn40840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, c, r, l, C, e, E, F, al, am, G, an, K, n, s, f i
	var t, q, ao, ap, aq, ar, as, L, at, au, w, av, N, aw, O, ax i
	var ay, P, x, Q, az, g, aA, aB, R, S, T, aC, y, U, aD, k i
	var aE, aF, aG, aH, V, o, W, aI, aJ, aK, aL, aM, aN, aO, aP, z i
	var aQ, aR, X, Y, aS, Z, aT, aU, aa, aV, ab, aW, ac, ad, A, ae i
	var aX i
	var af, ag, ah, ai, aY, aZ, a0, a1 j
	var a2, a3, a4, a5, a6, a7, aj, a8, a9 d
	_, _ = at, aQ
	ak = m.G0
	c = ak - 224
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = base.I32_div_s(r-l, i(-24))
	if u(C) < 2 {
		goto a
	}
	if r == l {
		goto a
	}
	e = c + 136
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = af
	ag = -1
	*J(p.Add(a, v(u(e))+56)) = ag
	E = -1
	*I(p.Add(a, v(u(e))+16)) = E
	*J(p.Add(a, v(u(e))+8)) = ag
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(F)
	*I(p.Add(a, v(u(e))+76)) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(F)
	Fn29300(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = af
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+120)) = a3
	G = c + 160
	an = base.I32_div_s(am-al, i(88))
	K = 0
	n = l + -40
	s = K
	f = an
	t = K
	q = 1
f:
	if n+16 != r {
		goto g
	}
	ao = *I(p.Add(a, v(u(e))+64))
	if ao == 0 {
		w = f
		goto h
	}
	ap = i(*B(p.Add(a, v(u(e))+72)))
	if ap != 0 {
		L = f
		goto i
	}
	aq = *I(p.Add(a, v(u(l1))+4))
	ar = *I(p.Add(a, u(l1)))
	as = base.I32_div_s(aq-ar, i(88))
	L = as
i:
	at = Fn29855(m, l1, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	w = L
h:
	av = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, u(l1)))
	aw = base.I32_div_s(av-N, i(88))
	if u(aw) <= u(w) {
		goto a
	}
	O = N + w*88
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 1))))
	if ax != 0 {
		goto a
	}
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 81, 1))) = b(ay)
a:
	m.G0 = c + 224
	return
g:
	P = 8
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(n+P)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a4
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = a5
	*I(p.Add(a, v(u(c))+100)) = c + 104
	*I(p.Add(a, v(u(c))+96)) = c + 120
	*J(p.Add(a, v(u(c))+88)) = 0
	x = c + 96
	Q = c + 88
	az = m.G0
	g = az - 16
	m.G0 = g
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = a6
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*D(p.Add(a, u(g))) = a7
	aj = Fn29860(m, g+P, g)
	a = m.M
	if base.F64_lt(aj, d(0)) != 0 {
		goto j
	}
	R = 0
k:
	if base.F64_gt(aj, d(0)) != 0 {
		goto l
	}
	S = R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = S
	Fn29861(m, x, Q)
	a = m.M
	m.G0 = g + 16
	T = 0
	aC = *I(p.Add(a, v(u(c))+88))
	if aC != 0 {
		o = T
		goto c
	}
	y = c + 96
	U = 0
	aD = m.G0
	k = aD - 16
	m.G0 = k
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a8
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*D(p.Add(a, u(k))) = a9
	aG = Fn29370(m, k+8, k)
	a = m.M
	if aG == U {
		V = U
		goto n
	}
	aH = Fn29862(m, y)
	a = m.M
	V = aH
n:
	m.G0 = k + 16
	if V == 0 {
		o = T
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	o = 1
c:
	W = *I(p.Add(a, v(u(e))+64))
	if W == 0 {
		Z = f
		goto o
	}
	aI = *I(p.Add(a, v(u(c))+88))
	aJ = *I(p.Add(a, u(e)))
	if aI != aJ {
		goto d
	}
	if 10 < u(W) {
		goto d
	}
	aK = *I(p.Add(a, v(u(c))+92))
	aL = *I(p.Add(a, v(u(e))+4))
	if aK == aL {
		ab = f
		goto e
	}
d:
	aM = i(*B(p.Add(a, v(u(e))+72)))
	if aM != 0 {
		z = f
		goto p
	}
	aN = *I(p.Add(a, v(u(l1))+4))
	aO = *I(p.Add(a, u(l1)))
	aP = base.I32_div_s(aN-aO, i(88))
	z = aP
p:
	aQ = Fn29855(m, l1, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ah = 0
	*J(p.Add(a, v(u(c))+64)) = ah
	ai = -1
	*J(p.Add(a, v(u(c))+56)) = ai
	X = -1
	*I(p.Add(a, v(u(c))+16)) = X
	*J(p.Add(a, v(u(c))+8)) = ai
	Y = 0
	*H(p.Add(a, v(u(c))+80)) = h(Y)
	*I(p.Add(a, v(u(c))+76)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(Y)
	Fn29300(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ah
	base.MemoryCopy(m, e, c, i(82))
	aS = *I(p.Add(a, v(u(e))+64))
	if aS != 0 {
		ab = z
		goto e
	}
	Z = z
o:
	*I(p.Add(a, v(u(e))+56)) = s
	*I(p.Add(a, v(u(e))+76)) = t
	*B(p.Add(a, v(u(e))+72)) = b(o)
	*I(p.Add(a, v(u(e))+68)) = C
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aY
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aT
	if (o|(q^-1))&1 != 0 {
		aa = q
		goto q
	}
	aU = 1
	*B(p.Add(a, v(u(e))+80)) = b(aU)
	aa = 0
q:
	aZ = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aZ
	Fn40837(m, G, c+120, c+104, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	ac = Z
	ad = aa
r:
	A = 1
	ae = s + A
	*I(p.Add(a, v(u(e))+60)) = ae
	aX = *I(p.Add(a, v(u(e))+64))
	*I(p.Add(a, v(u(e))+64)) = aX + A
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = a0
	a1 = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = a1
	n = n + -24
	s = ae
	f = ac
	t = t + (o ^ A)
	q = ad
	goto f
b:
	return
j:
	R = -1
	goto k
l:
	S = 1
	goto m
e:
	Fn40838(m, G, c+120, c+104, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	ac = ab
	ad = q
	goto r
}
func Fn42371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, k, ac, ap, b, aq, B, ar, as, at, au, av, aw, C, ax, ay i
	var az, aA, aB, aC, E, aD, aE, aF, aG, aH, aI, F, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, s, T, aT, aU, t, U, aV, aW, w, V i
	var aX, x, aY, y, W, aZ, a0, z, X, a1 i
	var a2, a3, Y j
	var Z, c, a4, G, H, a5, a6, a7, a8, l, a9, aa, ad, K, ba, L d
	var N, bb, bc, bd, be, f, bf, n, bg, bh, bi, bj, O, g, h, ae d
	var e, af, o, ag, ah, A, ai, ab, aj, ak, P, q, bk, bl, bm, bn d
	var Q, r, bo, bp, bq, br, R, bs, al, am, an, bt d
	_ = aL
	ao = m.G0
	k = ao - 16
	m.G0 = k
	ac = Fn9012(m, 344)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto j
	}
	b = Fn41958(m, ac, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 4574345049428108594
	*J(p.Add(a, v(u(b))+8)) = 4708605689028379935
	*I(p.Add(a, u(b))) = 10927648
	*J(p.Add(a, v(u(b))+24)) = 4590551297761058952
	B = Fn9646(m, k+4, 1077510)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = Fn41910(m, l1, B)
	a = m.M
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < au {
		goto k
	}
	av = *I(p.Add(a, u(B)))
	aw = *I(p.Add(a, v(u(B))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
k:
	if as != at {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 4605956881072507699
l:
	C = Fn9646(m, k+4, 1077516)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = Fn41910(m, l1, C)
	a = m.M
	az = *I(p.Add(a, v(u(l1))+4))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < aA {
		goto m
	}
	aB = *I(p.Add(a, u(C)))
	aC = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
m:
	if ay != az {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 4601479482325700271
n:
	E = Fn9646(m, k+4, 322719)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = Fn41910(m, l1, E)
	a = m.M
	aF = *I(p.Add(a, v(u(l1))+4))
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < aG {
		goto o
	}
	aH = *I(p.Add(a, u(E)))
	aI = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
o:
	if aE != aF {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = 4607181518080091934
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4))) = 1
	F = Fn9646(m, k+4, 337401)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aN = Fn41910(m, l1, F)
	a = m.M
	aO = *I(p.Add(a, v(u(l1))+4))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < aP {
		goto q
	}
	aQ = *I(p.Add(a, u(F)))
	aR = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
q:
	if aN != aO {
		goto r
	}
	*I(p.Add(a, v(u(b))+336)) = -1
r:
	*J(p.Add(a, v(u(b))+312)) = 4607001596614439442
	*J(p.Add(a, v(u(b))+328)) = 4602936675138116746
	*I(p.Add(a, u(b))) = 10927172
	Z = *D(p.Add(a, v(u(b))+32))
	c = *D(p.Add(a, v(u(b))+80))
	aS = m.G0
	s = aS - 16
	m.G0 = s
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto s
	}
	if u(T) < 1044816030 {
		l = d(1)
		goto a
	}
	a4 = Fn11982(m, c, d(0))
	a = m.M
	l = a4
a:
	m.G0 = s + 16
	a9 = Fn9793(m, l, d(4))
	a = m.M
	aa = d(1)
	ad = base.F64_sub(aa, Z)
	K = base.F64_sqrt(base.F64_add(base.F64_div(base.F64_mul(Z, a9), ad), aa))
	*D(p.Add(a, v(u(b))+296)) = K
	aU = m.G0
	t = aU - 16
	m.G0 = t
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto t
	}
	if u(U) < 1045430272 {
		f = c
		goto b
	}
	ba = Fn11985(m, c, d(0), 0)
	a = m.M
	f = ba
b:
	m.G0 = t + 16
	bf = *D(p.Add(a, v(u(b))+104))
	n = d(1.37008346281555)
	aW = m.G0
	w = aW - 16
	m.G0 = w
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto u
	}
	if u(V) < 1044381696 {
		O = n
		goto d
	}
	bg = Fn11988(m, n, d(0), 0)
	a = m.M
	O = bg
d:
	m.G0 = w + 16
	*D(p.Add(a, v(u(b))+320)) = base.F64_div(base.F64_mul(base.F64_div(base.F64_sqrt(ad), base.F64_sub(aa, base.F64_mul(Z, base.F64_mul(f, f)))), bf), O)
	g = base.F64_div(f, K)
	Y = base.I64_reinterpret_f64(g)
	x = base.I32_wrap_i64(j(v(Y)>>32)) & 2147483647
	if u(x) < 1072693248 {
		goto v
	}
	if x+-1072693248|base.I32_wrap_i64(Y) != 0 {
		goto w
	}
	P = base.F64_add(base.F64_mul(g, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	q = base.F64_add(base.F64_mul(P, d(0.5)), d(0.785398163397448))
	aY = m.G0
	y = aY - 16
	m.G0 = y
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto x
	}
	if u(W) < 1044381696 {
		Q = q
		goto f
	}
	bk = Fn11988(m, q, d(0), 0)
	a = m.M
	Q = bk
f:
	m.G0 = y + 16
	r = base.F64_add(base.F64_mul(c, d(0.5)), d(0.785398163397448))
	a0 = m.G0
	z = a0 - 16
	m.G0 = z
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto y
	}
	if u(X) < 1044381696 {
		R = r
		goto g
	}
	bo = Fn11988(m, r, d(0), 0)
	a = m.M
	R = bo
g:
	m.G0 = z + 16
	bs = Fn9793(m, R, K)
	a = m.M
	al = *D(p.Add(a, v(u(b))+24))
	am = base.F64_mul(f, al)
	an = d(1)
	bt = Fn9793(m, base.F64_div(base.F64_add(am, an), base.F64_sub(an, am)), base.F64_mul(base.F64_mul(al, K), d(0.5)))
	a = m.M
	*D(p.Add(a, v(u(b))+304)) = base.F64_mul(bt, base.F64_div(Q, bs))
	m.G0 = k + 16
	return b
h:
	aM = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn9018(m, ac, 344)
	a = m.M
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
j:
	return 0
c:
	aK = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	aL = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto h
s:
	if !(u(T) < 2146435072) {
		l = base.F64_sub(c, c)
		goto a
	}
	aT = Fn11984(m, c, s)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	H = *D(p.Add(a, u(s)))
	switch aT & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	a5 = Fn11982(m, H, G)
	a = m.M
	l = a5
	goto a
B:
	a8 = Fn11985(m, H, G, 1)
	a = m.M
	l = a8
	goto a
A:
	a7 = Fn11982(m, H, G)
	a = m.M
	l = base.F64_neg(a7)
	goto a
z:
	a6 = Fn11985(m, H, G, 1)
	a = m.M
	l = base.F64_neg(a6)
	goto a
t:
	if !(u(U) < 2146435072) {
		f = base.F64_sub(c, c)
		goto b
	}
	aV = Fn11984(m, c, t)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	N = *D(p.Add(a, u(t)))
	switch aV & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	bb = Fn11985(m, N, L, 1)
	a = m.M
	f = bb
	goto b
E:
	be = Fn11982(m, N, L)
	a = m.M
	f = base.F64_neg(be)
	goto b
D:
	bd = Fn11985(m, N, L, 1)
	a = m.M
	f = base.F64_neg(bd)
	goto b
C:
	bc = Fn11982(m, N, L)
	a = m.M
	f = bc
	goto b
u:
	if !(u(V) < 2146435072) {
		O = base.F64_sub(n, n)
		goto d
	}
	aX = Fn11984(m, n, w)
	a = m.M
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	bj = Fn11988(m, bh, bi, aX&1)
	a = m.M
	O = bj
	goto d
v:
	if 1071644671 < u(x) {
		goto F
	}
	if u(x+-1048576) < 1044381696 {
		ak = g
		goto i
	}
	h = base.F64_mul(g, g)
	P = base.F64_add(base.F64_mul(g, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), g)
	goto e
w:
	P = base.F64_div(d(0), base.F64_sub(g, g))
	goto e
i:
	P = ak
	goto e
F:
	ae = d(1)
	e = base.F64_mul(base.F64_sub(ae, base.F64_abs(g)), d(0.5))
	af = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ae))
	o = base.F64_sqrt(e)
	if u(x) < 1072640819 {
		goto G
	}
	ag = base.F64_add(base.F64_mul(o, af), o)
	ab = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ag, ag), d(-6.123233995736766e-17)))
H:
	if Y < 0 {
		goto I
	}
	aj = ab
J:
	ak = aj
	goto i
G:
	ah = d(0.7853981633974483)
	A = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & -4294967296)
	ai = base.F64_div(base.F64_sub(e, base.F64_mul(A, A)), base.F64_add(o, A))
	ab = base.F64_add(base.F64_sub(base.F64_sub(ah, base.F64_add(A, A)), base.F64_sub(base.F64_mul(base.F64_add(o, o), af), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ai, ai)))), ah)
	goto H
I:
	aj = base.F64_neg(ab)
	goto J
x:
	if !(u(W) < 2146435072) {
		Q = base.F64_sub(q, q)
		goto f
	}
	aZ = Fn11984(m, q, y)
	a = m.M
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	bn = Fn11988(m, bl, bm, aZ&1)
	a = m.M
	Q = bn
	goto f
y:
	if !(u(X) < 2146435072) {
		R = base.F64_sub(r, r)
		goto g
	}
	a1 = Fn11984(m, r, z)
	a = m.M
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	br = Fn11988(m, bp, bq, a1&1)
	a = m.M
	R = br
	goto g
}
func Fn44907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, d, n, o, aF, e, aG, aH, y, Y, aI, z, Z, f, aa, A i
	var aJ, aK, aL, ab, g, aM, C, D, aN, aO, E, ac, q, ad, F, ae i
	var G, aP, K, L, aQ, N, O, aR, aS, aT, aU, aV, aW, l, aX, aY i
	var aZ, af, a0, a1, a2, ag, ah, r, ai, aj, a3, ak, a4, c, P, al i
	var am, Q, an, R, a5, ao, S, a6, a7, ap, T, a8, aq, a9, ba, V i
	var bb, ar, bc, bd, be, as, s, at, bf, bg, bh i
	var bi, W, au, bj, av, aw, t, ax, ay, X, w, az, aA, aB, x, aC j
	var aD j
	_, _, _, _, _ = aR, aU, a0, bd, bg
	aE = m.G0
	d = aE - 48
	m.G0 = d
	n = 1
i:
	o = Fn52206(m, l1*24+8, 16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	if n == 1 {
		goto c
	}
	e = Fn9626(m, d+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
	Y = Fn64572(m, aH, 65536, y, y)
	a = m.M
	if Y == y {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 2
k:
	aI = *I(p.Add(a, u(e)))
	z = 0
	Z = Fn64572(m, aI, 2, z, z)
	a = m.M
	if Z == z {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 10432
l:
	f = 0
m:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if aa == 47 {
		goto d
	}
	if aa == 92 {
		goto d
	}
	f = f + -1
	goto m
e:
	ak = 0
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	P = 12336
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(P)
	*H(p.Add(a, v(u(c))+24)) = h(P)
	*H(p.Add(a, v(u(c))+20)) = h(P)
	av = Fn9095(m, ak)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))) = b(ak)
	aw = base.I64_div_s(av, j(60))
	al = base.I32_wrap_i64(aw)
	am = base.I32_div_s(al, i(60))
	Q = base.I32_rem_s(am, i(24))
	an = Q >> 31
	R = c + 28 | 1
	t = base.I64_extend_i32_u(Q ^ an - an)
n:
	ax = 10
	ay = base.I64_div_u_s(t, ax)
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(t-ay*ax))), 11141552, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(a5)
	ao = R + -1
	if 9 < v(t) {
		R = ao
		t = ay
		goto n
	}
	S = al - am*60
	if -1 < Q {
		goto o
	}
	a6 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(a6)
o:
	X = av - aw*60
	a7 = 0
	*B(p.Add(a, v(u(c))+26)) = b(a7)
	ap = S >> 31
	T = c + 24 | 1
	w = base.I64_extend_i32_u(S ^ ap - ap)
p:
	az = 10
	aA = base.I64_div_u_s(w, az)
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-aA*az))), 11141552, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a8)
	aq = T + -1
	if 9 < v(w) {
		T = aq
		w = aA
		goto p
	}
	if -1 < S {
		goto q
	}
	a9 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(a9)
q:
	ba = 0
	*B(p.Add(a, v(u(c))+22)) = b(ba)
	aB = X >> 63
	V = c + 20 | 1
	x = X ^ aB - aB
r:
	aC = 10
	aD = base.I64_div_u_s(x, aC)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(x-aD*aC))), 11141552, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(bb)
	ar = V + -1
	if 9 < v(x) {
		V = ar
		x = aD
		goto r
	}
	if -1 < X {
		goto s
	}
	bc = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bc)
s:
	*I(p.Add(a, v(u(c))+8)) = c + 20
	*I(p.Add(a, v(u(c))+4)) = c + 24
	*I(p.Add(a, u(c))) = c + 28
	bd = Fn52293(m, 1553576, c)
	a = m.M
	m.G0 = c + 32
	*I(p.Add(a, u(d))) = 9328333
	be = m.G0
	as = 528
	s = be - as
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = d
	at = s + 16
	bf = Fn52292(m, at, 512, 202486, d)
	a = m.M
	bg = Fn9108(m, 2, at, bf)
	a = m.M
	m.G0 = s + as
	Fn9074(m, 2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = a2
	*I(p.Add(a, v(u(l0))+80)) = o
	ag = l1 + -1
	ah = o + 8
	if l1 < 2 {
		goto t
	}
	r = o + 24
	ai = ag
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = r + 8
	aj = ai + -1
	if aj != 0 {
		r = r + 24
		ai = aj
		goto u
	}
t:
	a3 = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+ag*24+16)), 0, 4))) = a3
	*I(p.Add(a, v(u(l0))+76)) = ah
	m.G0 = d + 48
	return
v:
	a0 = Fn9629(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if n == 11 {
		goto e
	}
	goto c
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = 1000
	aW = m.G0
	l = aW - 16
	m.G0 = l
	W = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	if W < 1 {
		goto f
	}
	au = base.I64_div_u_s(W, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = au
	bj = au*3294967296 + W
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = u(bj)
	aX = m.G1
w:
	aY = Fn9094(m, l, l)
	a = m.M
	if aY != -1 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX+28)), 0, 4)))
	if aZ == 27 {
		goto w
	}
f:
	m.G0 = l + 16
	af = n + 1
	if af != 11 {
		n = af
		goto i
	}
	goto e
a:
	return
d:
	A = 0
	if f != -16 {
		g = A
		goto b
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if aJ != 112 {
		g = A
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[23]))), 0, 1))))
	if aK != 108 {
		g = A
		goto b
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	if aL == 95 {
		goto x
	}
	ab = 0
y:
	g = ab
b:
	if g == 0 {
		goto g
	}
	aM = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, aM, 512, C, C)
	a = m.M
	if D == C {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = g
	aN = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = aN
g:
	aO = *I(p.Add(a, u(e)))
	E = 0
	ac = Fn64572(m, aO, 128, E, E)
	a = m.M
	if ac == E {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 225
z:
	q = 32
A:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[25]))), 0, 1))))
	if ad == 47 {
		goto h
	}
	if ad == 92 {
		goto h
	}
	F = -1
	ae = q + F
	if ae != F {
		q = ae
		goto A
	}
	G = F
B:
	aP = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, aP, 64, K, K)
	a = m.M
	if L == K {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 31 - G
	*I(p.Add(a, u(L))) = G + 505503
C:
	aQ = *I(p.Add(a, u(e)))
	N = 0
	O = Fn64572(m, aQ, 256, N, N)
	a = m.M
	if O == N {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 16
	*I(p.Add(a, u(O))) = 316374
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = n
	aR = Fn9627(m, e, 10432, d+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto E
	}
	goto v
x:
	ab = 305676
	goto y
E:
	aT = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aU = Fn9629(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
h:
	G = q
	goto B
}
func Fn45034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, c, A, C, D, E, F, G, H, l, K, L, N, O, P i
	var Q, R, T, U, V, W, X, n, Y, Z, o, aa, ab, f, ac, ad i
	var ae, af, ag, ah, g, ai, q, aj, r, ak, h, al, s, am, t, w i
	var an, ao, d, ap, aq, e, ar, as, at, au, av, aw, ax, ay, az, aA i
	var x, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	_, _, _, _, _, _, _ = C, E, N, P, Y, ai, al
	y = 0
	z = m.G0
	c = z - 80
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if A < y {
		goto c
	}
	C = 0
	D = *I(p.Add(a, k[30]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = D
	aH = *J(p.Add(a, k[26]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aH
d:
	l = c + 20
	K = 0
	L = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if L < K {
		goto e
	}
	N = 0
	O = *I(p.Add(a, k[31]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = O
	aI = *J(p.Add(a, k[28]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aI
f:
	n = 8
	Y = Fn9696(m, l0+n, c+n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = Fn4485(m, c+32, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o != 0 {
		goto g
	}
	Fn2549(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	f = Fn9012(m, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aK
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(ad)
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aL
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < ae {
		goto h
	}
	af = *I(p.Add(a, v(u(l0))+32))
	ag = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, af, ag&2147483647)
	a = m.M
h:
	*J(p.Add(a, v(u(l0))+36)) = -9223371933775560688
	*I(p.Add(a, v(u(l0))+32)) = f
	if o != 0 {
		goto i
	}
	x = 1
j:
	aB = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aB {
		goto k
	}
	aC = *I(p.Add(a, v(u(c))+20))
	aD = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
k:
	aE = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aE {
		goto l
	}
	aF = *I(p.Add(a, v(u(c))+8))
	aG = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
l:
	m.G0 = c + 80
	return x
c:
	E = 0
	F = *I(p.Add(a, k[26]))
	G = *I(p.Add(a, k[27]))
	Fn7948(m, c+8, F, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto d
	}
b:
	return 0
e:
	P = 0
	Q = *I(p.Add(a, k[28]))
	R = *I(p.Add(a, k[29]))
	Fn20482(m, l, Q, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto f
	}
	U = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, v(u(c))+8))
	X = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, W, X&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto b
n:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aN
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))) = b(ax)
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = aQ
	ay = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < ay {
		goto o
	}
	az = *I(p.Add(a, v(u(l0))+20))
	aA = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, az, aA&2147483647)
	a = m.M
o:
	*J(p.Add(a, v(u(l0))+24)) = -9223371865056083936
	*I(p.Add(a, v(u(l0))+20)) = d
	x = base.B2i32(an == -1)
	goto j
a:
	aq = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 8
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < ar {
		goto p
	}
	as = *I(p.Add(a, v(u(e))+12))
	at = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, as, at&2147483647)
	a = m.M
p:
	au = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < au {
		goto q
	}
	av = *I(p.Add(a, u(e)))
	aw = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
i:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	ai = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	q = l1
s:
	aj = *I(p.Add(a, v(u(l1))+4))
	if g < 0 {
		goto t
	}
	r = g
u:
	ak = *I(p.Add(a, v(u(c))+20))
	h = i(*S(p.Add(a, v(u(c))+31)))
	al = base.B2i32(h < 0)
	if h < 0 {
		goto v
	}
	s = l
w:
	am = *I(p.Add(a, v(u(c))+24))
	if h < 0 {
		goto x
	}
	t = h
y:
	w = 0
	an = Fn52390(m, q, r, c+48, s, t, 5, c+32, w, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = Fn9012(m, 40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto n
r:
	q = ah
	goto s
t:
	r = aj
	goto u
v:
	s = ak
	goto w
x:
	t = am
	goto y
}
func Fn45133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, Q, x, R, S, T, V, h, y, f, z, A, W, X i
	var Y, Z, C, aa, ab, d, ac, ad, l, D, ae, n, E, c, F, o i
	var af, ag, ah, G, e, ai, q, r, aj, ak, s, t, al, am, an, ao i
	var ap, aq, ar, H, as, at, au, K, av, aw, ax, g, ay, w, az, L i
	var aA, aB, aC, aD, aE i
	var N, aF, aG j
	_, _, _, _, _ = an, aq, at, av, ay
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if P != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < S {
		h = 1
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if T != 1 {
		h = 0
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(V == 0)
d:
	y = x
	f = R
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if C == 0 {
		goto b
	}
	aa = m.T0[C].(func(*base.Module, i) i)(m, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	ae = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ae, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aE = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aC {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aD)
	a = m.M
q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	av = Fn45111(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = *I(p.Add(a, v(u(b))+36))
	ay = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
v:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = as
	goto j
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Y == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if af != 112 {
		e = o
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if ag != 108 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ah == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ak, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 24
	*I(p.Add(a, u(t))) = 269791
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(b))) = am
	an = Fn45122(m, d, 480065, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	ap = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
r:
	w = ax
	goto s
t:
	L = az
	goto u
}
func Fn45134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, Q, x, R, S, T, V, h, y, f, z, A, W, X i
	var Y, Z, C, aa, ab, d, ac, ad, l, D, ae, n, E, c, F, o i
	var af, ag, ah, G, e, ai, q, r, aj, ak, s, t, al, am, an, ao i
	var ap, aq, ar, H, as, at, au, K, av, aw, ax, g, ay, w, az, L i
	var aA, aB, aC, aD, aE i
	var N, aF, aG j
	_, _, _, _, _ = an, aq, at, av, ay
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if P != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < S {
		h = 1
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if T != 1 {
		h = 0
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(V == 0)
d:
	y = x
	f = R
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if C == 0 {
		goto b
	}
	aa = m.T0[C].(func(*base.Module, i) i)(m, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	ae = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ae, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aE = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aC {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aD)
	a = m.M
q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	av = Fn45111(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = *I(p.Add(a, v(u(b))+36))
	ay = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
v:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = as
	goto j
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Y == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if af != 112 {
		e = o
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if ag != 108 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ah == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ak, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 15
	*I(p.Add(a, u(t))) = 20867
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(b))) = am
	an = Fn45122(m, d, 479040, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	ap = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
r:
	w = ax
	goto s
t:
	L = az
	goto u
}
func Fn45135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, Q, x, R, S, T, V, h, y, f, z, A, W, X i
	var Y, Z, C, aa, ab, d, ac, ad, l, D, ae, n, E, c, F, o i
	var af, ag, ah, G, e, ai, q, r, aj, ak, s, t, al, am, an, ao i
	var ap, aq, ar, H, as, at, au, K, av, aw, ax, g, ay, w, az, L i
	var aA, aB, aC, aD, aE i
	var N, aF, aG j
	_, _, _, _, _ = an, aq, at, av, ay
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if P != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < S {
		h = 1
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if T != 1 {
		h = 0
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(V == 0)
d:
	y = x
	f = R
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	if C == 0 {
		goto b
	}
	aa = m.T0[C].(func(*base.Module, i) i)(m, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	ae = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ae, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aE = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aC {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aD)
	a = m.M
q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	av = Fn45111(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = *I(p.Add(a, v(u(b))+36))
	ay = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
v:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = as
	goto j
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Y == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if af != 112 {
		e = o
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if ag != 108 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ah == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ak, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 21
	*I(p.Add(a, u(t))) = 20883
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(b))) = am
	an = Fn45122(m, d, 479093, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	ap = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
r:
	w = ax
	goto s
t:
	L = az
	goto u
}
func Fn45136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, Q, x, R, S, T, V, h, y, f, z, A, W, X i
	var Y, Z, C, aa, ab, d, ac, ad, l, D, ae, n, E, c, F, o i
	var af, ag, ah, G, e, ai, q, r, aj, ak, s, t, al, am, an, ao i
	var ap, aq, ar, H, as, at, au, K, av, aw, ax, g, ay, w, az, L i
	var aA, aB, aC, aD, aE i
	var N, aF, aG j
	_, _, _, _, _ = an, aq, at, av, ay
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if P != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < S {
		h = 1
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if T != 1 {
		h = 0
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(V == 0)
d:
	y = x
	f = R
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	if C == 0 {
		goto b
	}
	aa = m.T0[C].(func(*base.Module, i) i)(m, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	ae = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ae, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aE = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aC {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aD)
	a = m.M
q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	av = Fn45111(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = *I(p.Add(a, v(u(b))+36))
	ay = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
v:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = as
	goto j
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Y == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if af != 112 {
		e = o
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if ag != 108 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ah == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ak, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 14
	*I(p.Add(a, u(t))) = 20806
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(b))) = am
	an = Fn45122(m, d, 478988, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	ap = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
r:
	w = ax
	goto s
t:
	L = az
	goto u
}
func Fn45137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, Q, x, R, S, T, V, h, y, f, z, A, W, X i
	var Y, Z, C, aa, ab, d, ac, ad, l, D, ae, n, E, c, F, o i
	var af, ag, ah, G, e, ai, q, r, aj, ak, s, t, al, am, an, ao i
	var ap, aq, ar, H, as, at, au, K, av, aw, ax, g, ay, w, az, L i
	var aA, aB, aC, aD, aE i
	var N, aF, aG j
	_, _, _, _, _ = an, aq, at, av, ay
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if P != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < S {
		h = 1
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if T != 1 {
		h = 0
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(V == 0)
d:
	y = x
	f = R
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	if C == 0 {
		goto b
	}
	aa = m.T0[C].(func(*base.Module, i) i)(m, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	ae = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ae, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aE = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aC {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aD)
	a = m.M
q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	av = Fn45111(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = *I(p.Add(a, v(u(b))+36))
	ay = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
v:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = as
	goto j
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Y == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if af != 112 {
		e = o
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if ag != 108 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ah == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ak, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 22
	*I(p.Add(a, u(t))) = 258431
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(b))) = am
	an = Fn45122(m, d, 480005, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	ap = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
r:
	w = ax
	goto s
t:
	L = az
	goto u
}
func Fn45138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, Q, x, R, S, T, V, h, y, f, z, A, W, X i
	var Y, Z, C, aa, ab, d, ac, ad, l, D, ae, n, E, c, F, o i
	var af, ag, ah, G, e, ai, q, r, aj, ak, s, t, al, am, an, ao i
	var ap, aq, ar, H, as, at, au, K, av, aw, ax, g, ay, w, az, L i
	var aA, aB, aC, aD, aE i
	var N, aF, aG j
	_, _, _, _, _ = an, aq, at, av, ay
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if P != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < S {
		h = 1
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if T != 1 {
		h = 0
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(V == 0)
d:
	y = x
	f = R
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	if C == 0 {
		goto b
	}
	aa = m.T0[C].(func(*base.Module, i) i)(m, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	ae = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ae, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aE = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aC {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aD)
	a = m.M
q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	av = Fn45111(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = *I(p.Add(a, v(u(b))+36))
	ay = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
v:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = as
	goto j
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Y == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if af != 112 {
		e = o
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if ag != 108 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ah == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ak, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 21
	*I(p.Add(a, u(t))) = 258409
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(b))) = am
	an = Fn45122(m, d, 479946, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	ap = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
r:
	w = ax
	goto s
t:
	L = az
	goto u
}
func Fn47092(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var R, b, T, f, U, s, V, t, l, n, w, x, y, z, A, C i
	var o, D, E, F, W, G, X, d, Y, Z, aa, ab, g, ac, ad, ae i
	var H, K, c, af, L, N, ag, h, ah, O, ai, aj, ak, q, al, am i
	var an, P, ao, r, ap, aq, ar, as, at, au, av, aw, ax, e, ay, az i
	var Q i
	var k, aA j
	_, _, _ = U, Y, aa
	R = m.G0
	b = R - 64
	m.G0 = b
	if l4 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	d = 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = 0
	*I(p.Add(a, v(u(b))+16)) = 11027536
	if l2 == -1 {
		goto f
	}
	*J(p.Add(a, v(u(b))+20)) = 17179869186
	Y = Fn12400(m, b+28, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = l2
	*I(p.Add(a, v(u(b))+40)) = 12
f:
	*I(p.Add(a, v(u(b))+12)) = 0
	aa = Fn47833(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	ad = Fn47855(m, ac, b+16, g, 0, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		e = g
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	if H != 0 {
		goto g
	}
	if d != 0 {
		e = 0
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if K != 0 {
		L = K
		goto h
	}
	c = Fn9012(m, 36)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1065353216
	*I(p.Add(a, v(u(l0))+188)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = k
	L = c
h:
	N = 0
	Fn47094(m, L, l2, N)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = N
c:
	*I(p.Add(a, v(u(b))+16)) = 11027536
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < ay {
		goto i
	}
	az = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, az)
	a = m.M
i:
	Q = e
j:
	m.G0 = b + 64
	return Q
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	U = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	s = f
l:
	if s != 6 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
		d = 1
		goto b
	}
	V = *I(p.Add(a, u(l1)))
	if f < 0 {
		goto m
	}
	t = l1
n:
	l = 1007706
	n = t
	w = 6
o:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if x != y {
		goto p
	}
	z = 1
	A = w + -1
	if A != 0 {
		l = l + z
		n = n + z
		w = A
		goto o
	}
	C = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	if C != 0 {
		d = 1
		goto b
	}
	o = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if D == o {
		d = o
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l2
	E = 16
	F = Fn47093(m, D+E, b+E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if F == 0 {
		d = o
		goto b
	}
	G = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if X&1 != 0 {
		Q = G
		goto j
	}
	d = G
	goto b
k:
	s = T
	goto l
m:
	t = V
	goto n
p:
	C = x - y
	goto q
d:
	return 0
r:
	e = 0
	goto c
a:
	av = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027536
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < aw {
		goto s
	}
	ax = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, ax)
	a = m.M
s:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto d
g:
	h = Fn8999(m, H, 10282704, 10282752, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = h
	if h != 0 {
		goto t
	}
	O = Fn48549(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	q = m.T0[ak].(func(*base.Module, i) i)(m, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	*I(p.Add(a, v(u(b))+4)) = 1138042
	if an < 0 {
		goto u
	}
	P = q
v:
	*I(p.Add(a, u(b))) = P
	Fn52178(m, 3506, 0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	if r == 0 {
		e = g
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	m.T0[aq].(func(*base.Module, i))(m, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	e = g
	goto c
t:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h + at
	Fn46851(m, l0, b+60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
u:
	P = am
	goto v
	goto d
}
func Fn48061(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, n, c, s, t, w, e, x, f, y, q, z, A, B, C i
	var D, E, F, G, H, K, L, g, N, h, O, P, Q, R, T, U i
	var V, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, ag, ah, l, ai i
	var aj, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, aw i
	var o, ax, ay, az, aA, aB, aC, aD j
	_ = t
	r = m.G0
	b = r - 32
	m.G0 = b
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = o
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	n = l0 + 44
	base.MemoryFill(m, n, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11029492
	c = l0 + 4
	Fn48062(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn12400(m, l0+8, 18388596)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 929233)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 405223)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = 0
	Fn48023(m, c, q, e, f, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, u(f)))
	Fn9058(m, H)
	a = m.M
e:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
f:
	g = Fn11138(m, b+20, 928405)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 405079)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < X {
		goto h
	}
	Y = *I(p.Add(a, u(h)))
	Fn9058(m, Y)
	a = m.M
h:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto i
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
i:
	k = Fn11138(m, b+20, 167731)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn25388(m, n, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ag {
		goto k
	}
	ah = *I(p.Add(a, u(k)))
	Fn9058(m, ah)
	a = m.M
k:
	l = Fn11138(m, b+20, 1527499)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn25388(m, n, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto l
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < av {
		goto m
	}
	aw = *I(p.Add(a, u(l)))
	Fn9058(m, aw)
	a = m.M
m:
	m.G0 = b + 32
	return l0
a:
	an = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11029540
	ao = m.G0
	d = ao - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < ap {
		goto n
	}
	aq = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aq)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, as)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	at = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, au)
	a = m.M
o:
	m.G0 = d + 16
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
b:
	D = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < E {
		goto p
	}
	F = *I(p.Add(a, u(e)))
	Fn9058(m, F)
	a = m.M
p:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < B {
		goto q
	}
	C = *I(p.Add(a, u(f)))
	Fn9058(m, C)
	a = m.M
q:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto b
c:
	U = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < V {
		goto r
	}
	W = *I(p.Add(a, u(g)))
	Fn9058(m, W)
	a = m.M
r:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
g:
	Q = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < R {
		goto s
	}
	T = *I(p.Add(a, u(h)))
	Fn9058(m, T)
	a = m.M
s:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto c
j:
	ad = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ae {
		goto t
	}
	af = *I(p.Add(a, u(k)))
	Fn9058(m, af)
	a = m.M
t:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
l:
	ak = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < al {
		goto u
	}
	am = *I(p.Add(a, u(l)))
	Fn9058(m, am)
	a = m.M
u:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
}
func Fn50721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, t, r, w, x, y, z, A, B, o, C, E, F, q i
	var G, H, J, e, K, L, N, O, P, Q, R, T, U, f, V, W i
	var X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, h, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh j
	var bi, bj, bk, bl d
	_, _, _, _ = w, z, a5, a7
	s = m.G0
	b = s - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	r = c + 8
	w = Fn29411(m, r, 502834)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn41845(m, r, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	q = b + 16
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(q)))
	J = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	bj = m.T0[ag].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(bi, bj)
	Fn50683(m, c, g, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 4)))
	bl = m.T0[as].(func(*base.Module, i) d)(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(bk, bl)
	Fn50683(m, c, h, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto l
	}
	aA = *I(p.Add(a, u(h)))
	aB = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aI {
		goto n
	}
	aJ = *I(p.Add(a, u(k)))
	aK = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1020507)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto p
	}
	aS = *I(p.Add(a, u(l)))
	aT = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
p:
	n = Fn9646(m, b+16, 1020486)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn50683(m, c, n, l1+152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto q
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a0 {
		goto r
	}
	a1 = *I(p.Add(a, u(n)))
	a2 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
r:
	Fn29412(m, l0, c+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a7 = Fn15197(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	a4 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = Fn15197(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
b:
	return
e:
	B = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 16
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < C {
		goto s
	}
	E = *I(p.Add(a, u(o)))
	F = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto t
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
i:
	X = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto u
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
c:
	aj = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto v
	}
	al = *I(p.Add(a, u(g)))
	am = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
d:
	av = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aw {
		goto w
	}
	ax = *I(p.Add(a, u(h)))
	ay = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
m:
	aE = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aF {
		goto x
	}
	aG = *I(p.Add(a, u(k)))
	aH = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
o:
	aN = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aO {
		goto y
	}
	aP = *I(p.Add(a, u(l)))
	aQ = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
q:
	aW = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aX {
		goto z
	}
	aY = *I(p.Add(a, u(n)))
	aZ = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
}
func Fn50760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, t, r, w, x, y, z, A, B, o, C, E, F, q i
	var G, H, J, e, K, L, N, O, P, Q, R, T, U, f, V, W i
	var X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, h, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh j
	var bi, bj, bk, bl d
	_, _, _, _ = w, z, a5, a7
	s = m.G0
	b = s - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	r = c + 8
	w = Fn29411(m, r, 357923)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn41845(m, r, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	q = b + 16
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(q)))
	J = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1019540)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	bj = m.T0[ag].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(bi, bj)
	Fn50683(m, c, g, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 4)))
	bl = m.T0[as].(func(*base.Module, i) d)(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(bk, bl)
	Fn50683(m, c, h, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto l
	}
	aA = *I(p.Add(a, u(h)))
	aB = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aI {
		goto n
	}
	aJ = *I(p.Add(a, u(k)))
	aK = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1019562)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto p
	}
	aS = *I(p.Add(a, u(l)))
	aT = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
p:
	n = Fn9646(m, b+16, 1019553)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn50683(m, c, n, l1+152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto q
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a0 {
		goto r
	}
	a1 = *I(p.Add(a, u(n)))
	a2 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
r:
	Fn29412(m, l0, c+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a7 = Fn15197(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	a4 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = Fn15197(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
b:
	return
e:
	B = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 16
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < C {
		goto s
	}
	E = *I(p.Add(a, u(o)))
	F = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto t
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
i:
	X = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto u
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
c:
	aj = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto v
	}
	al = *I(p.Add(a, u(g)))
	am = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
d:
	av = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aw {
		goto w
	}
	ax = *I(p.Add(a, u(h)))
	ay = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
m:
	aE = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aF {
		goto x
	}
	aG = *I(p.Add(a, u(k)))
	aH = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
o:
	aN = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aO {
		goto y
	}
	aP = *I(p.Add(a, u(l)))
	aQ = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
q:
	aW = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aX {
		goto z
	}
	aY = *I(p.Add(a, u(n)))
	aZ = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
}
func Fn50766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, t, r, w, x, y, z, A, B, o, C, E, F, q i
	var G, H, J, e, K, L, N, O, P, Q, R, T, U, f, V, W i
	var X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, h, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh j
	var bi, bj, bk, bl d
	_, _, _, _ = w, z, a5, a7
	s = m.G0
	b = s - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	r = c + 8
	w = Fn29411(m, r, 498219)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn41845(m, r, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	q = b + 16
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(q)))
	J = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1019540)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	bj = m.T0[ag].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(bi, bj)
	Fn50683(m, c, g, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 4)))
	bl = m.T0[as].(func(*base.Module, i) d)(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(bk, bl)
	Fn50683(m, c, h, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto l
	}
	aA = *I(p.Add(a, u(h)))
	aB = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aI {
		goto n
	}
	aJ = *I(p.Add(a, u(k)))
	aK = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1019562)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto p
	}
	aS = *I(p.Add(a, u(l)))
	aT = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
p:
	n = Fn9646(m, b+16, 1019553)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn50683(m, c, n, l1+152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto q
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a0 {
		goto r
	}
	a1 = *I(p.Add(a, u(n)))
	a2 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
r:
	Fn29412(m, l0, c+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a7 = Fn15197(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	a4 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = Fn15197(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
b:
	return
e:
	B = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 16
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < C {
		goto s
	}
	E = *I(p.Add(a, u(o)))
	F = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto t
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
i:
	X = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto u
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
c:
	aj = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto v
	}
	al = *I(p.Add(a, u(g)))
	am = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
d:
	av = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aw {
		goto w
	}
	ax = *I(p.Add(a, u(h)))
	ay = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
m:
	aE = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aF {
		goto x
	}
	aG = *I(p.Add(a, u(k)))
	aH = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
o:
	aN = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aO {
		goto y
	}
	aP = *I(p.Add(a, u(l)))
	aQ = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
q:
	aW = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aX {
		goto z
	}
	aY = *I(p.Add(a, u(n)))
	aZ = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
}
func Fn53062(m *base.Module) {
	a := m.M
	var A, b, C, D, h, l, e, E, n, f, o, q, c, F, d, G i
	var H, K, L, N, O, r, P, g, Q, R, T, W, X, Y, Z, aa i
	var ab, ac, ad, ae, s, af, ag, ah, ai, t, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, w, aA i
	var aB, x, aC, y, z, aD, aE, aF j
	_, _, _ = N, aj, aE
	A = m.G0
	b = A - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 4010
	*I(p.Add(a, v(u(b))+56)) = 518332
	aB = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, u(b))) = aB
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, C, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	h = 0
	l = *I(p.Add(a, k[36]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	if e == h {
		n = h
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	n = E
e:
	f = n
	o = e
f:
	if f != 0 {
		goto g
	}
	q = l + 88
h:
	c = o
i:
	if c != 0 {
		goto j
	}
	F = 0
	d = *I(p.Add(a, k[36]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(F))
	G = base.AtomicLoad32_8u(m, d, i(28))
	if G != 1 {
		goto k
	}
	H = 0
	base.AtomicStore32_8(m, d, i(28), H)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[37])) = O + 1
k:
	m.G0 = b + 64
	return
c:
	return
g:
	q = f + 116
	goto h
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	f = c
	o = aA
	goto f
j:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = r
	x = 0
	*J(p.Add(a, v(u(b))+40)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = r
	*J(p.Add(a, v(u(b))+24)) = x
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	g = Fn9646(m, b+12, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn54115(m, g, b+40, b+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	Z = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < Z {
		goto n
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
n:
	ac = Fn7962(m, b+40, 305464)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 1))))
	if ae != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+100))
	if s == 0 {
		goto o
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 33, 1))))
	if af&4 != 0 {
		goto b
	}
o:
	ag = i(*B(p.Add(a, v(u(c))+50)))
	if ag&4 != 0 {
		goto b
	}
	ah = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if ai&16 == ah {
		goto d
	}
	t = 0
	aj = 18427480
	y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(18427480), 8)))))
	z = y + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, t, i(18427480), 8))), v(z))
	aD = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if y < aD {
		goto d
	}
	*J(p.Add(a, k[38])) = z
d:
	aE = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	Fn53842(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn53890(m, c, 1, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn53918(m, c, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	au = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < au {
		goto p
	}
	av = *I(p.Add(a, v(u(b))+24))
	aw = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, av, aw&2147483647)
	a = m.M
p:
	ax = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < ax {
		goto q
	}
	ay = *I(p.Add(a, v(u(b))+40))
	az = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, ay, az&2147483647)
	a = m.M
q:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if w != c {
		c = w
		goto i
	}
	goto l
a:
	an = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ao {
		goto r
	}
	ap = *I(p.Add(a, v(u(b))+24))
	aq = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
r:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < ar {
		goto s
	}
	as = *I(p.Add(a, v(u(b))+40))
	at = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, as, at&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto c
m:
	T = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < W {
		goto t
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, X, Y&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
}
func Fn53285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, d, f, aa, z, ab, A, ac, C, l, D, ad, E, F, G, K i
	var ae, L, w, N, af, e, ag, ah, g, O, ai, aj, P, n, o, q i
	var r, s, Q, x, ak, al, am, an, ao, ap, aq, ar, c, as, at, au i
	var R, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, y, S, T, U, aM, aN, V, W, aO, aP, aQ, X, aR, aS i
	var aT, t i
	var aU, Y, aV j
	Z = m.G0
	d = Z - 144
	m.G0 = d
	f = Fn53374(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1018
	*I(p.Add(a, v(u(d))+16)) = 509650
	aU = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(d))+8)) = aU
	z = f + 128
	Fn58611(m, z, 0, d+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = Fn53755(m, l2, 8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = z
	C = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = 0
	*I(p.Add(a, v(u(d))+136)) = l0
	l = d + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+134)), 0, 1))))
	E = i(u(D)>>6) & 15
	if E != 0 {
		goto d
	}
	F = 16384
e:
	G = F & 130560
	K = ad<<16&-131072 | G
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = i(u(D)>>1) & 15
	if L != 0 {
		goto f
	}
	w = K & 16645632
	N = G
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))) = h(w)
	af = i(u(w) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+134)), 0, 1))) = b(af)
	*I(p.Add(a, u(l))) = N | ae&-131072
	e = Fn53761(m, d+136, l, 4, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Y = 0
	*J(p.Add(a, v(u(f))+96)) = Y
	*I(p.Add(a, v(u(f))+92)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 8))) = Y
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	O = *I(p.Add(a, u(e)))
	if u(O+51200015) < 399999 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if O == ai {
		goto b
	}
	aj = 0
	P = *I(p.Add(a, k[39]))
	if P == aj {
		goto b
	}
	base.MemoryFill(m, g, i(0), P)
b:
	n = *I(p.Add(a, v(u(e))+4))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n<<(uint(o)%32) | n&q<<(uint(r)%32) | (i(u(n)>>(uint(r)%32))&q | i(u(n)>>(uint(o)%32)))
	s = *I(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 34, 4))) = s<<(uint(o)%32) | s&q<<(uint(r)%32) | (i(u(s)>>(uint(r)%32))&q | i(u(s)>>(uint(o)%32)))
	if ah == 0 {
		goto h
	}
	Q = i(*B(p.Add(a, v(u(e))+73)))
	if Q != 0 {
		goto i
	}
	x = 0
j:
	if x == 0 {
		goto k
	}
	ak = *I(p.Add(a, v(u(e))+64))
	base.MemoryFill(m, ak, i(0), x)
k:
	al = *I(p.Add(a, v(u(e))+64))
	am = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = am
	an = *I(p.Add(a, v(u(e))+64))
	ao = *I(p.Add(a, v(u(g))+34))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 34, 4))) = ao
	ap = *I(p.Add(a, v(u(e))+64))
	aV = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 8))) = aV
h:
	aq = *I(p.Add(a, v(u(e))+184))
	Fn57536(m, aq, 59, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(e))+184))
	Fn57541(m, c+24, 8, 2, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn57541(m, c+8, 80413, 4, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn57541(m, c+12, 1, 4, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = c + 38
	Fn57541(m, R, l0, 4, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn57541(m, c+42, 0, 4, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn57541(m, c+46, l1, 4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn57541(m, c+50, 0, 4, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(f))+112))
	Fn57541(m, c+54, az, 4, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn57541(m, c+58, 0, 4, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn53286(m, c+62, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn53286(m, c+78, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn53286(m, c+94, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn53286(m, c+118, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn53286(m, c+134, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn57542(m, c+110, 1, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	Fn53287(m, base.B2i32(l0 != aI)&base.B2i32(l0 != aJ), f, R, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = i(*B(p.Add(a, v(u(f))+113)))
	if aL&32 == 0 {
		goto l
	}
	y = *I(p.Add(a, k[39]))
	if u(y) < 32769 {
		goto m
	}
	S = 4194304
n:
	if u(y) < 16385 {
		goto o
	}
	T = S
p:
	U = base.I32_div_u_s(T, y)
	aM = *I(p.Add(a, u(l)))
	aN = base.I32_div_u_s(aM&131071, U)
	V = (i(u(U<<1+7)>>3)+24)*aN + 150
	if V == 0 {
		goto q
	}
	W = f + 212
	aO = Fn57668(m, W, 1, d+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto r
	}
	Fn57543(m, c+V, d+16, 111, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 284, 4))) = 2
	if l0 != 0 {
		goto s
	}
	X = 0
	aR = *I(p.Add(a, k[40]))
	aS = Fn54455(m, 9, X, -4294967296, aR, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		t = X
		goto c
	}
s:
	t = 1
c:
	m.G0 = d + 144
	return t
a:
	return 0
d:
	F = i(512) << (uint(E) % 32)
	goto e
f:
	w = K | 131072
	N = i(512) << (uint(L) % 32) & 130048
	goto g
i:
	x = i(512) << (uint(Q) % 32)
	goto j
q:
	t = 0
	goto c
r:
	base.MemoryFill(m, W, i(0), i(72))
	t = 0
	goto c
m:
	S = 2097152
	goto n
o:
	T = 1048576
	goto p
}
func Fn53312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, T, b, U, V, c, x, l, W, e, X, n, y, z, A, Y i
	var f, C, D, E, Z, o, aa, F, g, G, K, q, ab, L, ac, ad i
	var r, ae, N, h, O, P, s, af, Q, R, t, ag, ah, ai, w, aj i
	var ak, S, al, am, an, ao, ap i
	var aq, ar j
	d = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = d
	*I(p.Add(a, v(u(b))+32)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 204
	*I(p.Add(a, v(u(b))+40)) = 509650
	aq = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = aq
	U = Fn53750(m, b+32, l1, 4, d, d, b+16, l3, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 184, 4)))
	x = c + 38
	l = Fn53289(m, x, l0, l2, l3, b+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = Fn53374(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(b))+28))
	if n == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 2))))
	A = 8
	if (z<<(uint(A)%32)|i(u(z)>>(uint(A)%32)))&65535 == 9 {
		goto b
	}
	Fn53495(m, n, y, 9, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	if l == 0 {
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	C = 24
	D = 65280
	E = 8
	if f<<(uint(C)%32)|f&D<<(uint(E)%32)|(i(u(f)>>(uint(E)%32))&D|i(u(f)>>(uint(C)%32))) == 1 {
		w = l
		goto c
	}
f:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 70, 1))))
	o = 8
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	F = Z<<(uint(o)%32) | aa
	g = *I(p.Add(a, v(u(c))+66))
	G = 24
	K = 65280
	q = g<<(uint(G)%32) | g&K<<(uint(o)%32) | (i(u(g)>>(uint(o)%32))&K | i(u(g)>>(uint(G)%32)))
	if q == -1 {
		goto g
	}
	if u(F) <= 37 {
		goto h
	}
g:
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	L = c + 66
	if u((ab+-1)&L) <= 37 {
		goto i
	}
	if q != -1 {
		Q = q
		R = F
		goto d
	}
	Fn53287(m, 0, e, x, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = i(*B(p.Add(a, v(u(c))+70)))
	r = 8
	ae = i(*B(p.Add(a, v(u(c))+71)))
	N = ad<<(uint(r)%32) | ae
	h = *I(p.Add(a, v(u(c))+66))
	O = 24
	P = 65280
	s = h<<(uint(O)%32) | h&P<<(uint(r)%32) | (i(u(h)>>(uint(r)%32))&P | i(u(h)>>(uint(O)%32)))
	if s == -1 {
		goto j
	}
	if u(N) <= 37 {
		goto k
	}
j:
	af = *I(p.Add(a, k[39]))
	if u((af+-1)&L) <= 37 {
		goto l
	}
	if s != -1 {
		Q = s
		R = N
		goto d
	}
	S = 0
m:
	m.G0 = b + 48
	return S
a:
	return 0
l:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 206920, 509650, 1606)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn54504(m, c+62, w+8, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	*I(p.Add(a, v(u(e))+104)) = ak + -1
	S = w
	goto m
d:
	*I(p.Add(a, v(u(b))+36)) = Q
	*I(p.Add(a, v(u(b))+32)) = l0
	*I(p.Add(a, v(u(b))+44)) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	ar = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = ar
	t = 0
	ag = Fn53750(m, b+32, l1, 4, t, t, b+8, l3, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 184, 4)))
	w = ai + R + -8
	goto c
}
func Fn53335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, c, E, l, t, x, ak, F, G, K, L, al, N, y, O, am i
	var P, n, Q, an, ao, R, ap, S, T, aq, ar, as, at, au, av, z i
	var d, A, o, V, W, aw, ax, ay, X, Y, az, aA, aB, q, Z, aa i
	var w, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, C, aL, ab, ac, aM i
	var aN, aO, aP, aQ, aR, e, D, r, ad, ae, aS, aT, aU, af, ag, aV i
	var aW, aX, ah, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ai, a7 i
	var s, g, a8, k, a9 j
	_, _, _, _, _, _, _, _, _ = an, aq, aw, az, aS, aV, aY, a2, a4
	aj = m.G0
	c = aj - 1168
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	l = *I(p.Add(a, v(u(l0))+20))
	t = c + 1160
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1166)), 0, 1))))
	F = i(u(x)>>6) & 15
	if F != 0 {
		goto f
	}
	G = 16384
g:
	K = G & 130560
	L = ak<<16&-131072 | K
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	N = i(u(x)>>1) & 15
	if N != 0 {
		goto h
	}
	y = L & 16645632
	O = K
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 2))) = h(y)
	am = i(u(y) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1166)), 0, 1))) = b(am)
	*I(p.Add(a, u(t))) = O | al&-131072
	P = c + 32
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = s
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = n
	Q = c + 44
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = n
	*J(p.Add(a, v(u(c))+556)) = s
	*I(p.Add(a, v(u(c))+28)) = Q
	an = 36
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	R = 1
	ap = ao + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(ap))
	S = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = n
	T = c + 588
	*I(p.Add(a, u(S))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = n
	*J(p.Add(a, v(u(c))+1100)) = s
	*I(p.Add(a, v(u(c))+572)) = T
	aq = 580
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	as = ar + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(as))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = n
	*B(p.Add(a, v(u(c))+1114)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = n
	at = i(u(l) >> 8)
	au = i(u(l) >> 16)
	av = i(u(l) >> 24)
	z = l1
j:
	if u(E) <= u(z) {
		goto k
	}
	d = c + 24
	A = 1
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	V = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(A)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = g
	W = c + 588
	*I(p.Add(a, v(u(d))+548)) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = o
	*I(p.Add(a, u(V))) = W
	aw = 556
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ay = ax + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ay))
	*J(p.Add(a, u(d))) = g
	X = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = o
	Y = c + 44
	*I(p.Add(a, v(u(d))+4)) = Y
	*I(p.Add(a, u(X))) = Y
	az = 12
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aB = aA + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aB))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	q = z
	Z = 1
l:
	if Z&1 == 0 {
		goto d
	}
	if u(E) <= u(q) {
		goto d
	}
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+12)) = 4159
	*I(p.Add(a, v(u(c))+8)) = 509650
	a8 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = a8
	aa = 0
	w = Fn53750(m, c+16, t, 2, aa, 6, c, c+24, aa)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	aE = i(*B(p.Add(a, v(u(f))+34)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 37, 1))))
	if aD|aE|aF|aG == 0 {
		goto b
	}
	aH = i(*B(p.Add(a, v(u(f))+5)))
	aI = i(*B(p.Add(a, v(u(f))+4)))
	aJ = i(*B(p.Add(a, v(u(f))+6)))
	aK = i(*B(p.Add(a, v(u(f))+7)))
	if aH|aI|aJ|aK == 0 {
		goto b
	}
	C = f + 34
	aL = *I(p.Add(a, v(u(w))+64))
	if aL == 0 {
		goto e
	}
	ab = i(*H(p.Add(a, v(u(f))+24)))
	ac = 8
	if 2 < u((ab<<(uint(ac)%32)|i(u(ab)>>(uint(ac)%32))+-17853)&65535) {
		goto e
	}
	*B(p.Add(a, v(u(f))+37)) = b(l)
	*B(p.Add(a, v(u(f))+36)) = b(at)
	*B(p.Add(a, v(u(f))+35)) = b(au)
	*B(p.Add(a, v(u(f))+34)) = b(av)
	aM = *I(p.Add(a, v(u(w))+64))
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aO = *I(p.Add(a, v(u(f))+34))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+(aN+-1)&C)), 0, 4))) = aO
	Fn57774(m, C, 4, c+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	q = q + 1
	Z = 0
	goto l
f:
	G = i(512) << (uint(F) % 32)
	goto g
h:
	y = L | 131072
	O = i(512) << (uint(N) % 32) & 130048
	goto i
k:
	a4 = Fn53157(m, c+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	a6 = *I(p.Add(a, v(u(l0))+20))
	ai = 0
	Fn53640(m, a6, 3, ai, ai)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	m.G0 = c + 1168
	return
a:
	a1 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn53157(m, c+24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
c:
	return
d:
	Fn57561(m, c+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = c + 24
	D = 1
	r = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = k
	ad = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(e))+1084)) = r
	*J(p.Add(a, v(u(e))+1076)) = k
	ae = c + 588
	*I(p.Add(a, v(u(e))+548)) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = r
	*I(p.Add(a, u(ad))) = ae
	aS = 556
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	aU = aT + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(aU))
	*J(p.Add(a, u(e))) = k
	af = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = k
	*I(p.Add(a, v(u(e))+540)) = r
	*J(p.Add(a, v(u(e))+532)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = r
	ag = c + 44
	*I(p.Add(a, v(u(e))+4)) = ag
	*I(p.Add(a, u(af))) = ag
	aV = 12
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	aX = aW + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(aX))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = k
	*H(p.Add(a, v(u(e))+1088)) = h(r)
	*B(p.Add(a, v(u(e))+1090)) = b(r)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	ah = 0
	aY = Fn53281(m, l, x, q+-1, ah, ah, c+24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn57561(m, c+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = q
	goto j
e:
	Fn57541(m, C, l, 4, c+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn53594(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, K, L, N, O, P, e, c, Q, R, f, y, T, g, z i
	var U, h, l, V, n, A, d, C, o, D, q, W, r, s, X, t i
	var w, Y, Z, aa, x, ab, E, ac, F, ad, ae, G, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az i
	var aA, aB, aC, aD j
	_, _, _ = af, aq, ay
	H = m.G0
	b = H - 48
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, 13504, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if N != 0 {
		goto e
	}
	e = P
f:
	if e != 0 {
		goto g
	}
	c = Fn9626(m, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = 0
	y = Fn64572(m, R, 65536, f, f)
	a = m.M
	if y == f {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 2
h:
	T = *I(p.Add(a, u(c)))
	g = 0
	z = Fn64572(m, T, 2, g, g)
	a = m.M
	if z == g {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 11066
i:
	U = *I(p.Add(a, u(c)))
	h = 0
	l = Fn64572(m, U, 512, h, h)
	a = m.M
	if l == h {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 6
	*I(p.Add(a, u(l))) = 1007706
j:
	V = *I(p.Add(a, u(c)))
	n = 0
	A = Fn64572(m, V, 128, n, n)
	a = m.M
	if A == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 177
k:
	d = 62
l:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[41]))), 0, 1))))
	if C == 47 {
		goto b
	}
	if C == 92 {
		goto b
	}
	o = -1
	D = d + o
	if D != o {
		d = D
		goto l
	}
	q = o
m:
	W = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, W, 64, r, r)
	a = m.M
	if s == r {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 61 - q
	*I(p.Add(a, u(s))) = q + 338383
n:
	X = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, X, 256, t, t)
	a = m.M
	if w == t {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 18
	*I(p.Add(a, u(w))) = 13449
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	m.T0[Z].(func(*base.Module, i, i))(m, b+4, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	x = Fn7953(m, b+4, 870299, 46)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	E = x + 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ac
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = aA
	*J(p.Add(a, u(x))) = 0
	F = 0
	*I(p.Add(a, u(E))) = F
	ad = *I(p.Add(a, v(u(b))+16))
	ae = i(*S(p.Add(a, v(u(b))+27)))
	if ae < F {
		goto p
	}
	G = b + 16
q:
	*I(p.Add(a, u(b))) = G
	af = Fn9627(m, c, 11066, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto r
	}
	as = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < as {
		goto s
	}
	at = *I(p.Add(a, v(u(b))+16))
	au = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, at, au&2147483647)
	a = m.M
s:
	av = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < av {
		goto t
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
t:
	ay = Fn9629(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return e
a:
	return 0
e:
	e = 0
	goto f
b:
	q = d
	goto m
c:
	ap = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
d:
	al = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < am {
		goto u
	}
	an = *I(p.Add(a, v(u(b))+4))
	ao = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, an, ao&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
p:
	G = ad
	goto q
r:
	ah = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ai {
		goto v
	}
	aj = *I(p.Add(a, v(u(b))+16))
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto d
}
func Fn54208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, ab, b, ac, z, ad, A, ae, af, ag, h, d, ah, ai, aj, ak i
	var al, am, an, ao, C, ap, D, E, aq, ar, F, G, r, c, s, e i
	var H, K, L, N, k, l, O, P, as, f, at, au, av, aw, ax, ay i
	var az, aA, Q, t, aB, w, R, aC, aD, n, aE, T, U, o, aF, q i
	var V, W, aG, aH, aI, X, aJ, Y, Z, aK, aa i
	var aL, aM, aN, aO, aP, aQ, aR, g, x, aS j
	_ = aF
	y = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5539
	*I(p.Add(a, v(u(b))+20)) = 517148
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	aL = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, u(b))) = aL
	z = Fn59087(m, l1, ac, y, -1, b, b+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = Fn48549(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+-60)), 0, 4)))
	h = A + ag
	d = Fn11138(m, b+8, 927083)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, h, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	C = ak + 2
	if C == 0 {
		D = y
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z+C<<2)), 8, 4)))
	D = ap & 268435455
g:
	E = l1 + D
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aq {
		goto h
	}
	ar = *I(p.Add(a, u(d)))
	Fn9058(m, ar)
	a = m.M
h:
	F = 11153792
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if G != 0 {
		goto i
	}
	O = F
	P = 0
j:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if P-as != 0 {
		goto b
	}
	f = Fn11138(m, b+8, 966744)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(h)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 28, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, h, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto k
	}
	Q = z + 8
	t = aw + 2
	if t != 0 {
		goto l
	}
	w = 0
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t<<2+4)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aC {
		goto n
	}
	aD = *I(p.Add(a, u(f)))
	Fn9058(m, aD)
	a = m.M
n:
	if base.B2i32(R&-1342177280 == 0)&base.B2i32(R&268435455-w == 8) == 0 {
		goto b
	}
	n = l1 + w
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	aP = j(*B(p.Add(a, v(u(n))+4)))
	aQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	aR = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))))
	g = aO<<16 | aP<<24 | aQ<<8 | aR
	aE = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if T == aE {
		goto e
	}
	U = 18406848
	o = T
o:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aF = base.B2i32(v(x) < v(g))
	if v(x) < v(g) {
		goto p
	}
	q = o
q:
	if v(x) < v(g) {
		goto r
	}
	V = 0
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o+V)), 0, 4)))
	if W != 0 {
		U = q
		o = W
		goto o
	}
	if q == 18406848 {
		goto e
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if v(aS) <= v(g) {
		goto b
	}
e:
	Fn57561(m, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	X = Fn54112(m, g, aI, l4, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = X
	if X != 0 {
		goto t
	}
	Y = 444920
u:
	aa = Y
v:
	m.G0 = b + 32
	return aa
a:
	return 0
f:
	am = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < an {
		goto w
	}
	ao = *I(p.Add(a, u(d)))
	Fn9058(m, ao)
	a = m.M
w:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
b:
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Z
	Fn57561(m, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = Z
	goto v
i:
	r = E + 1
	c = F
	s = 5
	e = G
x:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != H {
		k = c
		l = e
		goto c
	}
	if H == 0 {
		k = c
		l = e
		goto c
	}
	if s == 0 {
		k = c
		l = e
		goto c
	}
	K = 1
	L = c + K
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if N != 0 {
		r = r + K
		c = L
		s = s + -1
		e = N
		goto x
	}
	k = L
	l = 0
c:
	O = k
	P = l & 255
	goto j
k:
	ay = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto y
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
y:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
l:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t<<2)), 0, 4)))
	w = aB & 268435455
	goto m
p:
	q = U
	goto q
r:
	V = 4
	goto s
t:
	Y = 0
	goto u
}
func Fn54209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, ab, b, ac, z, ad, A, ae, af, ag, h, d, ah, ai, aj, ak i
	var al, am, an, ao, C, ap, D, E, aq, ar, F, G, r, c, s, e i
	var H, K, L, N, k, l, O, P, as, f, at, au, av, aw, ax, ay i
	var az, aA, Q, t, aB, w, R, aC, aD, n, aE, T, U, o, aF, q i
	var V, W, aG, aH, aI, X, aJ, Y, Z, aK, aa i
	var aL, aM, aN, aO, aP, aQ, aR, g, x, aS j
	_ = aF
	y = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5610
	*I(p.Add(a, v(u(b))+20)) = 517148
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	aL = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, u(b))) = aL
	z = Fn59087(m, l1, ac, y, -1, b, b+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = Fn48523(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+-60)), 0, 4)))
	h = A + ag
	d = Fn11138(m, b+8, 927083)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, h, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	C = ak + 2
	if C == 0 {
		D = y
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z+C<<2)), 8, 4)))
	D = ap & 268435455
g:
	E = l1 + D
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aq {
		goto h
	}
	ar = *I(p.Add(a, u(d)))
	Fn9058(m, ar)
	a = m.M
h:
	F = 11153792
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if G != 0 {
		goto i
	}
	O = F
	P = 0
j:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if P-as != 0 {
		goto b
	}
	f = Fn11138(m, b+8, 966744)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(h)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 28, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, h, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto k
	}
	Q = z + 8
	t = aw + 2
	if t != 0 {
		goto l
	}
	w = 0
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t<<2+4)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aC {
		goto n
	}
	aD = *I(p.Add(a, u(f)))
	Fn9058(m, aD)
	a = m.M
n:
	if base.B2i32(R&-1342177280 == 0)&base.B2i32(R&268435455-w == 8) == 0 {
		goto b
	}
	n = l1 + w
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	aP = j(*B(p.Add(a, v(u(n))+4)))
	aQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	aR = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))))
	g = aO<<16 | aP<<24 | aQ<<8 | aR
	aE = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if T == aE {
		goto e
	}
	U = 18406848
	o = T
o:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aF = base.B2i32(v(x) < v(g))
	if v(x) < v(g) {
		goto p
	}
	q = o
q:
	if v(x) < v(g) {
		goto r
	}
	V = 0
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o+V)), 0, 4)))
	if W != 0 {
		U = q
		o = W
		goto o
	}
	if q == 18406848 {
		goto e
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if v(aS) <= v(g) {
		goto b
	}
e:
	Fn57561(m, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	X = Fn54112(m, g, aI, l4, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = X
	if X != 0 {
		goto t
	}
	Y = 444920
u:
	aa = Y
v:
	m.G0 = b + 32
	return aa
a:
	return 0
f:
	am = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < an {
		goto w
	}
	ao = *I(p.Add(a, u(d)))
	Fn9058(m, ao)
	a = m.M
w:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
b:
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Z
	Fn57561(m, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = Z
	goto v
i:
	r = E + 1
	c = F
	s = 5
	e = G
x:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != H {
		k = c
		l = e
		goto c
	}
	if H == 0 {
		k = c
		l = e
		goto c
	}
	if s == 0 {
		k = c
		l = e
		goto c
	}
	K = 1
	L = c + K
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if N != 0 {
		r = r + K
		c = L
		s = s + -1
		e = N
		goto x
	}
	k = L
	l = 0
c:
	O = k
	P = l & 255
	goto j
k:
	ay = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto y
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
y:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
l:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t<<2)), 0, 4)))
	w = aB & 268435455
	goto m
p:
	q = U
	goto q
r:
	V = 4
	goto s
t:
	Y = 0
	goto u
}
func Fn55766(m *base.Module, l0 int32) {
	var ak u
	a := m.M
	var al, c, E, am, an, F, ao, ap, aq, G, o, q, r, s, K, L i
	var f, N, ar, as, O, at, P, Q, au, av, aw, d, t, g, R, S i
	var ax, ay, az, T, W, aA, aB, aC, aD, aE, X, aF, aG, aH, l, aI i
	var Y, aJ, w, aK, Z, n, x, aL, aM, aN, aO, aP, aa, ab, aQ, ac i
	var aR, ad, aS, aT, y, aU, aV, ae, aW, aX, aY, af, z, A, C, D i
	var ag, ah, aZ, a0, a1, a2, a3, a4, a5 i
	var ai, k, e, a6, a7, a8, a9, ba, bb, aj, bc j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, au, ax, aA, aK, aP, aZ, a2, a4, a6, a7, a8, a9, ba
	al = m.G0
	c = al - 1152
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA32(m, 0, 18514680, 18514684)))
	if u(E) < 3 {
		goto c
	}
	if 5 < u(E) {
		goto g
	}
	am = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 32, 33))))
	if am&64 != 0 {
		goto c
	}
g:
	an = *I(p.Add(a, base.MemoryEA32(m, u(l0), 36, 40)))
	F = i(u(an)>>13) & 1023
	if F == 0 {
		goto h
	}
	ao = *I(p.Add(a, base.MemoryEA32(m, u(l0), 368, 372)))
	ap = *I(p.Add(a, v(u(l0))+364))
	aq = *I(p.Add(a, v(u(l0))+360))
	G = F
	o = ao
	q = ap
	r = aq
i:
	ai = 0
	*J(p.Add(a, base.MemoryEA32(m, u(r), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA32(m, u(q), 0, 8))) = 1
	*J(p.Add(a, base.MemoryEA32(m, u(o), 0, 8))) = ai
	s = 8
	K = G + -1
	if K != 0 {
		G = K
		o = o + s
		q = q + s
		r = r + s
		goto i
	}
h:
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 372, 380))) = 4294967297
j:
	m.G0 = c + 1152
	return
c:
	L = c + 16
	k = 0
	*J(p.Add(a, base.MemoryEA32(m, u(L), 0, 8))) = k
	f = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = f
	N = c + 28
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, base.MemoryEA32(m, u(c), 8, 16))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c), 548, 552))) = f
	*J(p.Add(a, v(u(c))+540)) = k
	*I(p.Add(a, v(u(c))+12)) = N
	ar = 20
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	O = 1
	at = as + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(at))
	P = c + 560
	*J(p.Add(a, base.MemoryEA32(m, u(P), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c+568), 0, 4))) = f
	Q = c + 572
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, base.MemoryEA32(m, u(c), 552, 560))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1092, 1096))) = f
	*J(p.Add(a, v(u(c))+1084)) = k
	*I(p.Add(a, v(u(c))+556)) = Q
	au = 564
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	aw = av + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(aw))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1100, 1104))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1112, 1116))) = f
	d = c + 8
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d), 544, 552))) = e
	R = c + 560
	*J(p.Add(a, base.MemoryEA32(m, u(R), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(d), 1120, 1128))) = e
	*B(p.Add(a, base.MemoryEA32(m, u(d), 1128, 1129))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	S = c + 572
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA32(m, u(c+568), 0, 4))) = g
	*I(p.Add(a, u(R))) = S
	ax = 556
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	az = ay + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(az))
	*J(p.Add(a, u(d))) = e
	T = c + 16
	*J(p.Add(a, base.MemoryEA32(m, u(T), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = g
	W = c + 28
	*I(p.Add(a, v(u(d))+4)) = W
	*I(p.Add(a, u(T))) = W
	aA = 12
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aC = aB + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aC))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24)))
	aE = i(*B(p.Add(a, base.MemoryEA32(m, u(aD), 49, 50))))
	if aE&1 == 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(c))+1108))
	aF = i(*B(p.Add(a, base.MemoryEA32(m, u(X<<2), 14862258, 14862259))))
	if aF != 1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+1108)) = 2
k:
	if X != 2 {
		goto d
	}
	aG = i(*B(p.Add(a, v(u(c))+1098)))
	if aG != 1 {
		goto l
	}
	aH = *I(p.Add(a, v(u(c))+1100))
	l = aH<<6&8128 + 18416584
	aI = *I(p.Add(a, base.MemoryEA32(m, 18416520, 8200, 8204)))
	switch aI + -1 {
	case 0, 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
	a6 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	Y = 0
	*I(p.Add(a, v(u(c))+1100)) = Y
	*B(p.Add(a, v(u(c))+1098)) = b(Y)
l:
	*I(p.Add(a, v(u(c))+1108)) = 2
d:
	aJ = 472
	w = l0 + aJ
	aK = base.AtomicFence(m)
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(472), 4)))))
	if Z < 1 {
		goto q
	}
	n = Z
r:
	ak++
	if ak&16383 == 0 {
		base.SpinRelax()
	}
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(n), base.Ui32(n+-1)))
	if x == n {
		goto s
	}
	if 0 < x {
		n = x
		goto r
	}
q:
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1144, 1152))) = base.I64_extend_i32_u(i(506096)) | 2830383448064
	bb = *J(p.Add(a, v(u(c))+1144))
	*J(p.Add(a, u(c))) = bb
	Fn58609(m, w, 0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
t:
	aa = 8
	ab = Fn53755(m, c+aa, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ab), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA32(m, u(ab), 4, 8))) = 64
	ac = Fn54451(m, l0, 2, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ad = -1
	if ac == ad {
		y = ad
		goto u
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 372, 376))) = ac
	aS = Fn54451(m, l0, 1, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = aS
u:
	Fn57561(m, c+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	switch y + 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		ah = y
	}
x:
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 376, 380))) = ah
	aZ = Fn54395(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
e:
	a4 = Fn53157(m, c+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto f
	}
	goto j
a:
	a1 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn53157(m, c+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
f:
	return
p:
	ba = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
o:
	a9 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
n:
	a8 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
m:
	a7 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
s:
	aM = 659
	*H(p.Add(a, base.MemoryEA32(m, u(l0), 522, 524))) = h(aM)
	*I(p.Add(a, v(u(l0))+512)) = 506096
	aN = m.G1
	aO = *I(p.Add(a, base.MemoryEA32(m, u(aN+376), 0, 4)))
	aP = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(492), 4))), base.Ui32(aO)))
	goto t
w:
	ah = 1
	goto x
v:
	aV = *I(p.Add(a, base.MemoryEA32(m, u(l0), 36, 40)))
	ae = i(u(aV)>>13) & 1023
	if ae == 0 {
		goto y
	}
	aW = *I(p.Add(a, base.MemoryEA32(m, u(l0), 368, 372)))
	aX = *I(p.Add(a, v(u(l0))+364))
	aY = *I(p.Add(a, v(u(l0))+360))
	af = ae
	z = aW
	A = aX
	C = aY
z:
	aj = 0
	*J(p.Add(a, base.MemoryEA32(m, u(C), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA32(m, u(A), 0, 8))) = 1
	*J(p.Add(a, base.MemoryEA32(m, u(z), 0, 8))) = aj
	D = 8
	ag = af + -1
	if ag != 0 {
		af = ag
		z = z + D
		A = A + D
		C = C + D
		goto z
	}
y:
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 372, 380))) = 4294967297
	goto e
	goto e
}
func Fn56235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, y, z, f, A, g, C, l, D, E, n, F, c, G, H, K i
	var L, N, O, P, Q, R, o, S, T, e, U, V, W, X, h, Y i
	var Z, d, aa, q, ab, ac, ad, ae, af, ag, ah, ai, r, s, aj, ak i
	var t, al, am, w, an, ao, x, ap, aq i
	var ar, as j
	_, _ = R, ai
	k = l5
	switch l3 {
	case 0:
		goto b
	default:
		r = 0
	case 2, 4, 5:
		goto c
	case 3:
		goto d
	case 6:
		goto e
	}
f:
	return r
g:
	x = Fn9036(m, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = Fn9036(m, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706628
	Fn9040(m, w, 9706744, 3542)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = Fn9036(m, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	s = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9706628
	Fn9040(m, s, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	d = Fn9055(m, 568)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = q
	*I(p.Add(a, v(u(d))+12)) = 6
	*I(p.Add(a, u(d))) = 11171308
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 220, 4)))
	*I(p.Add(a, v(u(d))+16)) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = ac
	ad = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(d))+4)) = ad
	as = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = as
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	*B(p.Add(a, v(u(d))+32)) = b(ae)
	af = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(d))+28)) = af
	*I(p.Add(a, v(u(d))+20)) = Y + l2<<2
	if l4 == q {
		goto k
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if ag != 0 {
		goto l
	}
k:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))) = b(ah)
	return d
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	e = Fn9055(m, 32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 0
	*I(p.Add(a, v(u(e))+12)) = l3
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(k)
	*I(p.Add(a, u(e))) = 11171824
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 220, 4)))
	*I(p.Add(a, v(u(e))+16)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(e))+8)) = W
	X = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(e))+4)) = X
	*I(p.Add(a, v(u(e))+20)) = S + l2<<2
	return e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	c = Fn9055(m, 568)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = 0
	*I(p.Add(a, v(u(c))+12)) = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(k)
	*I(p.Add(a, u(c))) = 11171756
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 220, 4)))
	*I(p.Add(a, v(u(c))+16)) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = K
	L = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = L
	ar = *J(p.Add(a, v(u(n))+16))
	*J(p.Add(a, v(u(c))+40)) = ar
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	*B(p.Add(a, v(u(c))+32)) = b(N)
	O = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+28)) = O
	if l4 == 0 {
		goto m
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if P != 0 {
		goto n
	}
m:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))) = b(Q)
	return c
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	f = Fn9055(m, 28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = g
	*I(p.Add(a, v(u(f))+12)) = g
	*I(p.Add(a, v(u(f))+4)) = g
	*I(p.Add(a, u(f))) = 11171688
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(f))+8)) = C
	l = z + l2<<2
	*I(p.Add(a, v(u(f))+20)) = l
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	*I(p.Add(a, v(u(f))+16)) = E
	return f
a:
	return 0
n:
	R = Fn9465(m, c+49, l4)
	a = m.M
	return c
l:
	ai = Fn9465(m, d+48, l4)
	a = m.M
	r = d
	goto f
}
func Fn56286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, Q, F, R, aK, aL, T, aM, aN, aO, U, aP, aQ, j, aR, aS i
	var aT, V, aU, aV, aW, W, aX, aY, k, aZ, a0, l, a1, X, a2, n i
	var a3, Y, a4, c, a5, d, Z, aa, ab, o, ac, a6, a7, a8, a9, ba i
	var ad, bb, ae, af, ag, G, b, H, J, K, L, N, ah, ai, bc, bd i
	var aj, be, bf, bg, ak, bh, bi, q, bj, bk, bl, al, bm, bn, bo, am i
	var bp, bq, r, br, bs, s, bt, an, bu, t, bv, ao, bw, e, bx, f i
	var ap, aq, ar, w, as, O, x, P, by, at, au, bz, bA, av, bB, bC i
	var bD, aw, bE, bF, y, bG, bH, bI, ax, bJ, bK, bL, ay, bM, bN, z i
	var bO, bP, A, bQ, az, bR, B, bS, aA, bT, g, bU, h, aB, aC, aD i
	var C, aE, aF, aG, aH, aI, aJ, D i
	_, _, _, _, _, _ = a1, a3, bt, bv, bQ, bS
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
	ad = l0 + 8
	Fn56285(m, l0, l0+4, ad)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = l0 + 12
	if ae == l1 {
		D = E
		goto b
	}
	af = 0
	G = ad
	H = ae
	K = af
	N = af
	ag = G
	b = H
	J = K
	L = N
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 20, 4)))
	aj = m.T0[bd].(func(*base.Module, i) i)(m, ai)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+-48)), 0, 4)))
	ak = aj + bg
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 20, 4)))
	q = m.T0[bi].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 20, 4)))
	al = m.T0[bl].(func(*base.Module, i) i)(m, ah)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+-48)), 0, 4)))
	am = al + bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 20, 4)))
	r = m.T0[bq].(func(*base.Module, i) i)(m, am)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	bt = base.B2i32(s < 0)
	if s < 0 {
		goto l
	}
	an = q
m:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	bv = base.B2i32(t < 0)
	if t < 0 {
		goto n
	}
	ao = r
o:
	bw = *I(p.Add(a, v(u(r))+4))
	if t < 0 {
		goto p
	}
	e = t
q:
	bx = *I(p.Add(a, v(u(q))+4))
	if s < 0 {
		goto r
	}
	f = s
s:
	if u(e) < u(f) {
		goto t
	}
	ap = f
u:
	aq = Fn9463(m, an, ao, ap)
	a = m.M
	if aq != 0 {
		w = aq
		goto c
	}
	if f == e {
		w = 0
		goto c
	}
	if u(f) < u(e) {
		goto v
	}
	ar = 1
w:
	w = ar
c:
	as = 0
	if -1 < base.I32_extend8_s(base.B2i32(as < w)-base.B2i32(w < as)) {
		aH = L
		goto d
	}
	O = *I(p.Add(a, u(b)))
	x = J
x:
	P = l0 + x
	by = *I(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+12)), 0, 4))) = by
	if x != -8 {
		goto y
	}
	aF = l0
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = O
	aG = L + 1
	if aG != 8 {
		aH = aG
		goto d
	}
	return base.B2i32(b+4 == l1)
b:
	return D
j:
	Fn56284(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return 1
i:
	Fn56283(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return 1
h:
	Fn56285(m, l0, l0+4, l1+-4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return 1
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = l1 + -4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	T = m.T0[aL].(func(*base.Module, i) i)(m, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-48)), 0, 4)))
	U = T + aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 20, 4)))
	j = m.T0[aQ].(func(*base.Module, i) i)(m, U)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	V = m.T0[aT].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+-48)), 0, 4)))
	W = V + aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4)))
	k = m.T0[aY].(func(*base.Module, i) i)(m, W)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	a1 = base.B2i32(l < 0)
	if l < 0 {
		goto A
	}
	X = j
B:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	a3 = base.B2i32(n < 0)
	if n < 0 {
		goto C
	}
	Y = k
D:
	a4 = *I(p.Add(a, v(u(k))+4))
	if n < 0 {
		goto E
	}
	c = n
F:
	a5 = *I(p.Add(a, v(u(j))+4))
	if l < 0 {
		goto G
	}
	d = l
H:
	if u(c) < u(d) {
		goto I
	}
	Z = d
J:
	aa = Fn9463(m, X, Y, Z)
	a = m.M
	if aa != 0 {
		o = aa
		goto e
	}
	if d == c {
		o = 0
		goto e
	}
	if u(d) < u(c) {
		goto K
	}
	ab = 1
L:
	o = ab
e:
	ac = 0
	if -1 < base.I32_extend8_s(base.B2i32(ac < o)-base.B2i32(o < ac)) {
		D = E
		goto b
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(l0))) = a7
	*I(p.Add(a, u(F))) = a6
	return 1
a:
	return 0
A:
	X = a0
	goto B
C:
	Y = a2
	goto D
E:
	c = a4
	goto F
G:
	d = a5
	goto H
I:
	Z = c
	goto J
K:
	ab = -1
	goto L
M:
	D = 1
	goto b
d:
	aI = 4
	aJ = b + aI
	if aJ != l1 {
		G = b
		H = aJ
		K = J + aI
		N = aH
		ag = G
		b = H
		J = K
		L = N
		goto k
	}
	goto M
l:
	an = bs
	goto m
n:
	ao = bu
	goto o
p:
	e = bw
	goto q
r:
	f = bx
	goto s
t:
	ap = e
	goto u
v:
	ar = -1
	goto w
N:
	aF = l0 + au + 12
	goto z
y:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P+4)), 0, 4)))
	au = x + -4
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 20, 4)))
	av = m.T0[bA].(func(*base.Module, i) i)(m, O)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+-48)), 0, 4)))
	aw = av + bD
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	y = m.T0[bF].(func(*base.Module, i) i)(m, aw)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 20, 4)))
	ax = m.T0[bI].(func(*base.Module, i) i)(m, at)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK+-48)), 0, 4)))
	ay = ax + bL
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 20, 4)))
	z = m.T0[bN].(func(*base.Module, i) i)(m, ay)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	bQ = base.B2i32(A < 0)
	if A < 0 {
		goto O
	}
	az = y
P:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	bS = base.B2i32(B < 0)
	if B < 0 {
		goto Q
	}
	aA = z
R:
	bT = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto S
	}
	g = B
T:
	bU = *I(p.Add(a, v(u(y))+4))
	if A < 0 {
		goto U
	}
	h = A
V:
	if u(g) < u(h) {
		goto W
	}
	aB = h
X:
	aC = Fn9463(m, az, aA, aB)
	a = m.M
	if aC != 0 {
		C = aC
		goto f
	}
	if h == g {
		C = 0
		goto f
	}
	if u(h) < u(g) {
		goto Y
	}
	aD = 1
Z:
	C = aD
f:
	aE = 0
	if base.I32_extend8_s(base.B2i32(aE < C)-base.B2i32(C < aE)) < 0 {
		x = au
		goto x
	}
	goto N
O:
	az = bP
	goto P
Q:
	aA = bR
	goto R
S:
	g = bT
	goto T
U:
	h = bU
	goto V
W:
	aB = g
	goto X
Y:
	aD = -1
	goto Z
}
func Fn57451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, c, r, d, e, s, t, w, x, y, z, f, g, A, B i
	var C, h, D, k, E, F, G, H, K, L, N, O, l, n, P, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, o, ak, al, am i
	var an, ao, ap, aq, ar, as, at j
	_, _ = aa, af
	q = m.G0
	b = q - 384
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == r {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+352)), 0, 8))) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4))) = d
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 8))) = ao
	e = b + 360
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if s < 0 {
		goto e
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ap
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+368)), 0, 4))) = t
	f = d
f:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 8))) = aq
	if f != 0 {
		goto g
	}
	g = *I(p.Add(a, v(u(b))+344))
	if 5 < u(g) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	o = 1
i:
	ak = i(*S(p.Add(a, v(u(b))+371)))
	if -1 < ak {
		goto j
	}
	al = *I(p.Add(a, v(u(b))+360))
	am = *I(p.Add(a, v(u(b))+368))
	Fn9018(m, al, am&2147483647)
	a = m.M
j:
	m.G0 = b + 384
	return o
a:
	o = 0
	goto i
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150416
	af = Fn59015(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = i(*S(p.Add(a, v(u(b))+335)))
	if -1 < ah {
		goto a
	}
	ai = *I(p.Add(a, v(u(b))+324))
	aj = *I(p.Add(a, v(u(b))+332))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150416
	aa = Fn59015(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = i(*S(p.Add(a, v(u(b))+335)))
	if -1 < ac {
		goto a
	}
	ad = *I(p.Add(a, v(u(b))+324))
	ae = *I(p.Add(a, v(u(b))+332))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
	goto a
d:
	Fn58989(m, 1464762, 519098, 104)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *I(p.Add(a, v(u(c))+24))
	x = *I(p.Add(a, v(u(c))+28))
	Fn7948(m, e, w, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, v(u(b))+336))
		f = z
		goto f
	}
b:
	return 0
c:
	V = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 371, 1))))
	if -1 < W {
		goto m
	}
	X = *I(p.Add(a, v(u(b))+360))
	Y = *I(p.Add(a, v(u(b))+368))
	Fn9018(m, X, Y&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
g:
	Fn57278(m, b+324, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+324))
	O = i(*S(p.Add(a, v(u(b))+335)))
	if O < 0 {
		goto n
	}
	l = b + 324
o:
	*I(p.Add(a, v(u(b))+168)) = l
	n = Fn52841(m, b+12, 1, 13897, b+168)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto p
	}
	goto l
h:
	Fn57275(m, b+324, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+324))
	C = i(*S(p.Add(a, v(u(b))+335)))
	if C < 0 {
		goto q
	}
	h = b + 324
r:
	*I(p.Add(a, v(u(b))+168)) = h
	D = *I(p.Add(a, v(u(b))+344))
	*I(p.Add(a, v(u(b))+164)) = D
	k = Fn57360(m, b+172, 1, 13894, b+168, b+164)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto s
	}
	goto k
q:
	h = B
	goto r
s:
	F = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 335, 1))))
	if -1 < G {
		goto t
	}
	H = *I(p.Add(a, v(u(b))+324))
	K = *I(p.Add(a, v(u(b))+332))
	Fn9018(m, H, K&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto c
n:
	l = N
	goto o
p:
	Q = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 335, 1))))
	if -1 < R {
		goto u
	}
	T = *I(p.Add(a, v(u(b))+324))
	U = *I(p.Add(a, v(u(b))+332))
	Fn9018(m, T, U&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto c
}
func Fn57467(m *base.Module) {
	a := m.M
	var K, e, t, L, N, O, P, Q, R, S, T, V, W, w, d, x i
	var y, q, X, Y, z, f, Z, n, o, aa, ab, ac, c, A, r, ad i
	var C, g, ae, af, ag, ah, ai, aj, ak, al, D, am, an, E, ao, ap i
	var F, aq, ar, G, as, at i
	var au, s, l j
	_ = ak
	K = m.G0
	e = K - 16
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	if L != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 540
	*I(p.Add(a, v(u(e))+8)) = 503985
	au = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = au
	Fn52839(m, t, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if O != 1 {
		goto c
	}
	P = *I(p.Add(a, k[42]))
	d = P
d:
	x = *I(p.Add(a, k[43]))
	y = 2097152
	if u(x) < u(y) {
		goto e
	}
	q = y
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4))) = q
	X = Fn9055(m, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4))) = z
	*I(p.Add(a, v(u(d))+84)) = z
	*I(p.Add(a, v(u(d))+76)) = X
	f = Fn9055(m, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 1065353216
	n = 0
	*J(p.Add(a, k[44])) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = n
	*I(p.Add(a, v(u(d))+160)) = f
	*B(p.Add(a, v(u(d))+154)) = b(n)
	*H(p.Add(a, v(u(d))+73)) = h(n)
	*H(p.Add(a, v(u(d))+152)) = h(n)
	o = Fn9055(m, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	Fn54619(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	c = *I(p.Add(a, k[42]))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = l
	*I(p.Add(a, v(u(c))+168)) = o
	A = 1065353216
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = A
	*J(p.Add(a, v(u(c))+180)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = ac
	*J(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+196)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+188)), 0, 8))) = l
	r = Fn9060(m, 1, 163840)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+220)) = r
	C = r + 163840
	*I(p.Add(a, v(u(c))+228)) = C
	*I(p.Add(a, v(u(c))+224)) = C
	g = Fn9055(m, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = 0
	*I(p.Add(a, u(g))) = g + 4
	*I(p.Add(a, v(u(c))+172)) = g
	af = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(af))
	ag = base.AtomicLoad32_8u(m, c, i(28))
	if ag != 1 {
		goto b
	}
	ah = 0
	base.AtomicStore32_8(m, c, i(28), ah)
	ai = *I(p.Add(a, v(u(c))+4))
	Fn57688(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[37])) = al + 1
b:
	m.G0 = e + 16
	return
j:
	G = Fn9036(m, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = Fn9036(m, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 9706628
	Fn9040(m, F, 9706744, 3542)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = Fn9036(m, 4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9706628
	Fn9040(m, E, 9706744, 3542)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = Fn9036(m, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9706628
	Fn9040(m, D, 9706744, 3542)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Q = Fn57687(m, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, k[42]))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 4))) = Q
	V = Fn57687(m, S)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *I(p.Add(a, k[42]))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4))) = V
	d = w
	goto d
e:
	q = x
	goto f
}
func Fn57776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, r, Y, Z, aa, s, t, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, w, ak, x, y, al, am, z, A, c, d, C, an, D, E i
	var F, G, g, ao, K, ap, aq, L, ar, as, e, N, O, P, f, Q i
	var R, S, at, au, T, U, V, l, W, X, av, aw, ax, ay, az, aA i
	var aB i
	var aC, aD, aE, aF, aG, aH, aI j
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if n != 0 {
		goto d
	}
	o = 0
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	if q != 0 {
		goto f
	}
	r = 0
g:
	if o != r {
		goto h
	}
	Y = i(*H(p.Add(a, v(u(l2))+6)))
	if Y != 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	t = Z
j:
	if t&64 != 0 {
		goto c
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 2))))
	if ab != 0 {
		goto c
	}
	ac = i(*B(p.Add(a, v(u(l3))+57)))
	ad = i(*B(p.Add(a, v(u(l3))+56)))
	ae = i(*B(p.Add(a, v(u(l3))+58)))
	af = i(*B(p.Add(a, v(u(l3))+59)))
	ag = i(*B(p.Add(a, v(u(l3))+60)))
	ah = i(*B(p.Add(a, v(u(l3))+61)))
	ai = i(*B(p.Add(a, v(u(l3))+62)))
	aj = i(*B(p.Add(a, v(u(l3))+63)))
	if ac|ad|ae|af|ag|ah|ai|aj == 0 {
		goto k
	}
c:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 38, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 38, 8))) = aC
	w = 62
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3+w)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 2))) = h(ak)
	x = 54
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8))) = aD
	y = 46
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l3+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8))) = aE
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	z = am + -102
	if z == al {
		goto l
	}
	A = 94
	base.MemoryCopy(m, l1+A, l3+A, z)
l:
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, u(l2)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 38, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 38, 8))) = aF
	C = 62
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 2))) = h(an)
	D = 54
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8))) = aG
	E = 46
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 8))) = aH
	F = i(*B(p.Add(a, v(u(l0))+9)))
	G = -94
	if F != 0 {
		goto m
	}
	g = G
n:
	if g == 0 {
		goto o
	}
	ao = *I(p.Add(a, u(l0)))
	K = 94
	ap = *I(p.Add(a, u(l2)))
	base.MemoryCopy(m, ao+K, ap+K, g)
o:
	aq = *I(p.Add(a, u(l0)))
	aI = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l0))) = aI
	L = 8
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 4))) = ar
	*I(p.Add(a, u(l0))) = aq
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 2))))
	if as == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l3))+8))
	N = 24
	O = 65280
	P = 8
	if e<<(uint(N)%32)|e&O<<(uint(P)%32)|(i(u(e)>>(uint(P)%32))&O|i(u(e)>>(uint(N)%32))) != -1 {
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+8))
	Q = 24
	R = 65280
	S = 8
	if f<<(uint(Q)%32)|f&R<<(uint(S)%32)|(i(u(f)>>(uint(S)%32))&R|i(u(f)>>(uint(Q)%32))) == -1 {
		goto b
	}
	at = 0
	au = *I(p.Add(a, k[39]))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 97, 2))))
	U = 8
	V = (T<<(uint(U)%32) | i(u(T)>>(uint(U)%32))) & 65535
	if V != 0 {
		goto p
	}
	l = at
q:
	if l == 112 {
		goto b
	}
	W = l1 + l + -5
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if X&16 == 0 {
		goto r
	}
	av = X & 239
	*B(p.Add(a, u(W))) = b(av)
b:
	Fn57756(m, l0, l1, l4, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return
r:
	Fn58989(m, 903394, 510303, 2701)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1444034, 510303, 2662)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1471016, 510303, 2657)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 1444016, 510303, 2656)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1426410, 510303, 2654)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(512) << (uint(n) % 32)
	goto e
f:
	r = i(512) << (uint(q) % 32)
	goto g
i:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 2))))
	if aa != 0 {
		goto t
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if s&64 == 0 {
		goto s
	}
	t = s
	goto j
m:
	g = i(j(i(512)<<(uint(F)%32)) + j(G))
	goto n
p:
	l = (au + -1) & (l1 + V + 99)
	goto q
a:
	return
}
func Fn57911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, R, S, D, b, T, E, W, X, f, Y, Z, aa, ab, ac i
	var ad, g, ae, af, F, ag, ah, h, ai, aj, ak, al, am, an, l, ao i
	var ap, G, n, o, q, r, s, t, H, aq, w, x, e, K, ar, as i
	var at, au, y, av, aw i
	var ax, ay, az, aA, aB, d, aC, z, L, N, O, A, P, C, aD j
	_, _, _ = ac, am, aq
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 599
	*I(p.Add(a, v(u(c))+8)) = 338297
	ax = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ax
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, R+440, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if D == 0 {
		goto g
	}
	b = D
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if T != 1 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if E != 0 {
		b = E
		goto h
	}
g:
	Fn57910(m, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	f = *I(p.Add(a, k[45]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(440), 4))), u(X))
	Y = base.AtomicLoad32_8u(m, f, i(468))
	if Y != 1 {
		goto c
	}
	Z = 0
	base.AtomicStore32_8(m, f, i(468), Z)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 444, 4)))
	Fn57688(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *I(p.Add(a, k[37]))
	*I(p.Add(a, k[37])) = ad + 1
c:
	y = *I(p.Add(a, k[46]))
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(152), 8)))))
	if A == -1 {
		goto d
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(160), 4)))))
	if av != 0 {
		C = A
		goto j
	}
	aw = base.AtomicLoad32_8u(m, y, i(164))
	if aw != 0 {
		goto k
	}
	P = -1
l:
	C = P
j:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if v(aD) <= v(C) {
		goto d
	}
	*J(p.Add(a, v(u(l1))+40)) = C
d:
	m.G0 = c + 16
	return
a:
	return
i:
	g = *I(p.Add(a, v(u(b))+28))
	if g == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = 0
	ae = *I(p.Add(a, v(u(b))+24))
	Fn57904(m, l1+24, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+28)) = g
	F = g << 3
	if F == 0 {
		goto e
	}
	ag = *I(p.Add(a, v(u(l1))+24))
	base.MemoryCopy(m, ag, ae, F)
e:
	ay = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l1))+8)) = ay
	az = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = az
	aA = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l1))) = aA
	aB = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l1))+16)) = aB
	ah = 0
	h = *I(p.Add(a, k[45]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(440), 4))), u(ah))
	ai = base.AtomicLoad32_8u(m, h, i(468))
	if ai != 1 {
		goto n
	}
	aj = 0
	base.AtomicStore32_8(m, h, i(468), aj)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 444, 4)))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *I(p.Add(a, k[37]))
	*I(p.Add(a, k[37])) = an + 1
n:
	d = *J(p.Add(a, v(u(l1))+16))
	if d == 0 {
		goto f
	}
	l = l1 + 24
	ao = *I(p.Add(a, v(u(l1))+28))
	Fn57904(m, l, ao+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+28))
	if G == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = G << 3
	q = n + o
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 8)))
	if v(aC) < v(d) {
		goto b
	}
	if o == 0 {
		e = n
		goto o
	}
	r = n
	s = o >> 3
p:
	t = i(u(s) >> 1)
	H = r + t<<3
	z = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	aq = base.B2i32(v(d) < v(z))
	if v(d) < v(z) {
		goto q
	}
	w = H + 8
r:
	if v(d) < v(z) {
		goto s
	}
	x = s + (t ^ -1)
t:
	if x != 0 {
		r = w
		s = x
		goto p
	}
	e = w
o:
	if e == q {
		goto b
	}
	K = q - e
	if K == 0 {
		goto u
	}
	base.MemoryCopy(m, e+8, e, K)
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	ar = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = ar + 1
f:
	at = *I(p.Add(a, v(u(l1))+28))
	if at == 0 {
		goto v
	}
	L = *J(p.Add(a, v(u(l1))+8))
	au = *I(p.Add(a, v(u(l1))+24))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	if v(L) < v(N) {
		goto w
	}
	O = N
x:
	*J(p.Add(a, v(u(l1))+8)) = O
v:
	*J(p.Add(a, v(u(l1))+16)) = 0
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = 0
	goto e
b:
	Fn57905(m, l, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
q:
	w = r
	goto r
s:
	x = t
	goto t
w:
	O = L
	goto x
k:
	P = A
	goto l
}
func Fn57950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, c, h, k, A, r, s, C, D, E, F, G, H, K, L, N i
	var O, P, Q, d, e, l, R, t, S, T, U, V, w, W, X, Y i
	var n, f, x, Z, aa, g, ab, o, ac, ad, ae, af, q, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, y, aB, aC i
	var aD, aE, aF j
	_, _, _, _, _, _, _, _ = A, P, T, W, Z, ao, ay, aB
	z = m.G0
	c = z - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	A = base.B2i32(k < 0)
	if k < 0 {
		goto e
	}
	r = 955078
f:
	if k < 0 {
		goto g
	}
	s = 6
h:
	C = Fn9639(m, l0, r, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9639(m, C, 1018488, 11)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn8123(m, E, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1553880, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn8123(m, K, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9639(m, N, 10660, 11)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	d = 0
	e = l3 + 8
j:
	if d != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 140
	*I(p.Add(a, v(u(c))+24)) = 517987
	aD = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aD
	l = 0
	Fn57954(m, l, l3, l, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3+12)), 0, 4)))
	if t&536870912 != 0 {
		goto c
	}
	n = l
	f = t
l:
	if f < 0 {
		goto m
	}
	if f&268435456 != 0 {
		g = -5
		goto d
	}
	x = f&268435455 - n
	if x != -1 {
		g = x
		goto d
	}
m:
	Z = Fn9639(m, l0, 878768, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	y = d + 1
	if h != y {
		d = y
		e = e + 4
		goto j
	}
i:
	aB = Fn9639(m, l0, 10485, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.G0 = c + 32
	return
e:
	r = 955070
	goto f
g:
	s = 14
	goto h
a:
	return
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = Y & 268435455
	f = w
	goto l
c:
	W = Fn9639(m, l0, 780750, 7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	S = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(S)
	T = Fn9639(m, l0, c+24, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 140
	*I(p.Add(a, v(u(c))+24)) = 517987
	aE = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = aE
	Fn57954(m, 0, l3, d, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if w&536870912 == 0 {
		goto n
	}
	goto c
d:
	*I(p.Add(a, v(u(c))+28)) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	aF = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = aF
	Fn57954(m, 0, l3, d, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = l1 + n
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if ac&1073741824 == 0 {
		goto o
	}
	ad = 91
	*B(p.Add(a, v(u(c))+24)) = b(ad)
	ae = Fn9639(m, l0, c+24, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = g + -20
	ag = Fn8123(m, ae, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 43
	*B(p.Add(a, v(u(c))+24)) = b(ai)
	aj = Fn9639(m, ag, c+24, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn8119(m, aj, 20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 93
	*B(p.Add(a, v(u(c))+24)) = b(an)
	ao = Fn9639(m, al, c+24, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn59097(m, l0, o, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn59096(m, l0, o+q, 20)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	as = 91
	*B(p.Add(a, v(u(c))+24)) = b(as)
	at = Fn9639(m, l0, c+24, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn8123(m, at, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 93
	*B(p.Add(a, v(u(c))+24)) = b(ax)
	ay = Fn9639(m, av, c+24, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn59097(m, l0, o, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn58034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, aa, n, D, f, ab, E, ac, c, ad, F, ae, af, ag, G i
	var K, L, o, ah, ai, h, aj, N, q, ak, al, am, an, O, ao, d i
	var ap, aq, k, P, Q, r, R, s, ar, as, t, w, g, x, at, S i
	var au, T, av, y, z, aw, ax, V, ay, W, az, X, Y, A, aA, aB i
	var aC, Z, aD, C, aE i
	var aF j
	_ = al
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l
	*J(p.Add(a, v(u(l0))+56)) = 1
	*I(p.Add(a, v(u(l0))+40)) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	n = e + aa
	D = *I(p.Add(a, v(u(e))+20))
	if D == l {
		c = l
		goto c
	}
	f = D
f:
	if u(n) < u(f) {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if u(f+ab) < u(n) {
		goto d
	}
	c = f
c:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if n == c+ad {
		goto b
	}
	F = n - c
	*I(p.Add(a, v(u(c))+40)) = F
	if e == c {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if F != ae {
		goto b
	}
	Fn59057(m, e, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	Fn59059(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 4))) = G
	*J(p.Add(a, v(u(l0))+68)) = 0
	K = *I(p.Add(a, v(u(l0))+44))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 100, 4)))
	if L == G {
		d = K
		goto g
	}
	o = L
h:
	ah = *I(p.Add(a, v(u(l0))+40))
	ai = *I(p.Add(a, v(u(l0))+100))
	h = Fn58294(m, ah, 0, o, ai, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = N
	q = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(h))+20)) = q
	if q == N {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = h
i:
	*I(p.Add(a, v(u(l0))+72)) = h
	ak = *I(p.Add(a, v(u(l0))+68))
	if ak != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = h
j:
	al = 76
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4)))))
	an = am + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(an))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 348, 4)))
	if O != 0 {
		o = O
		goto h
	}
	ao = *I(p.Add(a, v(u(l0))+44))
	d = ao
g:
	ap = *I(p.Add(a, v(u(l0))+40))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if aq&128 != 0 {
		goto k
	}
	k = 19
l:
	P = (k + 7) & 56
	Q = *I(p.Add(a, v(u(l0))+100))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	aF = j(*U(p.Add(a, v(u(r))+28)))
	if v(base.I64_extend_i32_u(P)+base.I64_extend_i32_u(R)) <= v(aF) {
		t = R
		w = r
		goto e
	}
	s = Fn59052(m, Q, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if s != 0 {
		goto m
	}
	g = 0
n:
	if k == 0 {
		goto o
	}
	base.MemoryFill(m, g, i(0), k)
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	at = *I(p.Add(a, v(u(d))+48))
	if at&32768 != 0 {
		goto p
	}
	S = -72
q:
	au = *I(p.Add(a, v(u(d))+52))
	T = 1023
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+S+i(u(au)>>10)&T*24+12)), 0, 2))))
	*I(p.Add(a, v(u(l0))+80)) = g
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	z = y + av&T*20
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = 6
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+4)), 0, 1))) = b(aw)
	ax = *I(p.Add(a, v(u(d))+48))
	if ax&32768 != 0 {
		goto r
	}
	V = -72
s:
	ay = *I(p.Add(a, v(u(d))+52))
	W = 1023
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+V+i(u(ay)>>10)&W*24+36)), 0, 2))))
	X = 6
	Y = g + X
	*I(p.Add(a, v(u(l0))+96)) = Y
	A = y + az&W*20
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = X
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+4)), 0, 1))) = b(aA)
	aB = i(*B(p.Add(a, v(u(d))+49)))
	if aB&128 != 0 {
		goto t
	}
	aC = *I(p.Add(a, v(u(d))+52))
	Z = 1023
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+i(u(aC)>>10)&Z*24+-12)), 0, 2))))
	C = y + aD&Z*20
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = 7
	*I(p.Add(a, u(C))) = g + 12
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 1))) = b(aE)
t:
	*J(p.Add(a, v(u(l0))+88)) = 0
	return
u:
	c = l
	goto c
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, e, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E != 0 {
		f = E
		goto f
	}
	goto u
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = t + P
	g = w + t
	goto n
k:
	k = 12
	goto l
m:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = as
	w = s
	goto e
p:
	S = -48
	goto q
r:
	V = -48
	goto s
}
func Fn58042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var av, b, aw, Q, c, ax, ay, az, e, aA, w, aB, aC, aD, x, y i
	var aE, aF, z, f, l, R, aG, d, S, n, A, aH, o, T, V, aI i
	var W, aJ, aK, q, g, aL, aM, h, X, B, Y, Z, aN, aO, C, D i
	var r, aa, aP, ab, aQ, aR, ac, ad, aS, aT, ae, E, F, aU, af, aV i
	var ag, G, aW, aX, ah, K, ai, aY, aj, ak, al, aZ, am, an, L, ao i
	var ap, a0, a1, N, aq, a2, s, a3, k, ar, as, O, t, at, a4, P i
	var au, a5 i
	var a6, a7, a8, a9, ba, bb j
	_ = aH
	av = m.G0
	b = av - 448
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 930
	*I(p.Add(a, v(u(b))+20)) = 506572
	aw = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 100
	*I(p.Add(a, v(u(b))+28)) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	a6 = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = a6
	ax = Fn59087(m, l1, l2, b+32, -1, b+8, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	w = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aC = Fn58296(m, 2, l2, l1, ax, e, w, w, w, b+444, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aC
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	y = i(u(aA)>>20) & 1023
	*I(p.Add(a, v(u(c))+24)) = x + y
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 400, 4)))
	if aE != 0 {
		goto e
	}
	Fn53104(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	if y == 0 {
		as = x
		goto f
	}
	z = az + 4
	f = x
	l = 0
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if R == 0 {
		k = f
		goto b
	}
	aG = *I(p.Add(a, v(u(e))+68))
	d = aG + l*40
	S = z
	n = R
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	aH = base.B2i32(u(A) < u(d))
	if u(A) < u(d) {
		goto i
	}
	o = n
j:
	if u(A) < u(d) {
		goto k
	}
	T = 0
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n+T)), 0, 4)))
	if V != 0 {
		S = o
		n = V
		goto h
	}
	if o == z {
		k = f
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if u(d) < u(aI) {
		k = f
		goto b
	}
	W = 111
	aJ = *I(p.Add(a, v(u(c))+12))
	aK = *I(p.Add(a, u(c)))
	q = 0
	g = Fn53106(m, aJ, d, e, b+28, aK, Q, q, q, q, q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if g == 0 {
		O = W
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	h = aM + f*96
	X = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 40, 4)))
	a7 = j(*U(p.Add(a, v(u(B))+28)))
	if v(base.I64_extend_i32_u(Y)+24) <= v(a7) {
		C = B
		D = Y
		goto m
	}
	Z = Fn59052(m, X, 20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	C = Z
	D = aO
m:
	r = C + D
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4))) = D + 24
	aa = 16
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g+aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+aa)), 0, 4))) = aP
	ab = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(g+ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+ab)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = a9
	Fn58061(m, h, l, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(*H(p.Add(a, v(u(l3))+8)))
	ac = aR & 1023
	if ac != 0 {
		goto n
	}
	ap = 0
o:
	if ap == 0 {
		s = g
		goto p
	}
	a0 = *I(p.Add(a, v(u(c))+12))
	a1 = *I(p.Add(a, u(c)))
	N = 0
	aq = Fn53106(m, a0, d, e, b+28, a1, Q, N, N, N, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aq == 0 {
		O = W
		goto c
	}
	s = aq
p:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, v(u(h))+28)) = ba
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+44)), 0, 4))) = a3
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+36)), 0, 8))) = bb
	k = f + 1
b:
	ar = l + 1
	if ar != y {
		f = k
		l = ar
		goto g
	}
	as = k
f:
	*I(p.Add(a, v(u(c))+24)) = as
	O = 10
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = O
	t = *I(p.Add(a, v(u(b))+28))
	if t == 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Fn59059(m, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	P = at
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Fn59057(m, t, P)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if au != 0 {
		P = au
		goto q
	}
d:
	m.G0 = b + 448
	return
a:
	return
i:
	o = S
	goto j
k:
	T = 4
	goto l
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aS = *I(p.Add(a, v(u(l3))+24))
	aT = *I(p.Add(a, v(u(l3))+20))
	ae = 0
	E = ae
	F = ae
r:
	if ad == 0 {
		L = E
		goto s
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aS+F<<2)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 76, 4)))
	aV = *I(p.Add(a, v(u(d))+24))
	ag = E
	G = 0
t:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+G<<2)), 0, 4)))
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(aW)), 12, 2))))
	ah = aX & 1023
	if ah == 0 {
		al = af
		goto u
	}
	K = af
	ai = ah
v:
	aY = Fn9478(m, K)
	a = m.M
	aj = K + aY + 1
	ak = ai + -1
	if ak != 0 {
		K = aj
		ai = ak
		goto v
	}
	al = aj
u:
	aZ = Fn9471(m, aU, al)
	a = m.M
	am = ag + base.B2i32(aZ == 0)
	an = G + 1
	if an != ad {
		ag = am
		G = an
		goto t
	}
	L = am
s:
	ao = F + 1
	if ao != ac {
		E = L
		F = ao
		goto r
	}
	ap = L
	goto o
}
func Fn58360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ab, ac, w, ad, d, ae, h, l, x, e, af, y, ag, c, ah i
	var z, ai, aj, ak, A, C, D, E, n, F, al, o, am, G, H, an i
	var ao, ap, aq, q, K, ar, as, at, r, au, av, g, aw, ax, ay, az i
	var L, aA, N, aB, s, aC, aD, aE, aF, O, aG, t, P, Q, aH, f i
	var R, S, aI, T, U, aJ, W, X, aK, Y, Z, aL j
	_, _, _, _ = ad, aA, aC, aG
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 1))))
	if aa != 1 {
		goto c
	}
	ab = 0
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427059, 1))))
	if ac&4 == ab {
		goto e
	}
	w = 0
	ad = 18457240
	R = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(18457240), 8)))))
	S = R + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(18457240), 8))), v(S))
	aI = *J(p.Add(a, base.MemoryEA(m, 0, 18457248, 8)))
	if R < aI {
		goto e
	}
	*J(p.Add(a, k[47])) = S
e:
	d = *I(p.Add(a, v(u(l1))+184))
	if d == 0 {
		goto i
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	h = d + ae
	l = 0
	x = *I(p.Add(a, v(u(d))+20))
	if x == l {
		c = l
		goto f
	}
	e = x
j:
	if u(h) < u(e) {
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if u(e+af) < u(h) {
		goto g
	}
	c = e
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if h == c+ah {
		goto d
	}
	z = h - c
	*I(p.Add(a, v(u(c))+40)) = z
	if d == c {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if z != ai {
		goto d
	}
	Fn59057(m, d, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
d:
	Fn59059(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
i:
	A = l1 + 184
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	if C == 0 {
		goto k
	}
	D = 0
	E = C
	n = D
	F = D
l:
	al = *I(p.Add(a, v(u(l1))+20))
	o = al + n
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o+64)), 0, 4)))
	if am != 0 {
		q = E
		goto m
	}
	G = 0
	H = *I(p.Add(a, v(u(l1))+8))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	ao = Fn58343(m, l0, l1, l2, H, H, l3, an, o, -1, G, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		f = G
		goto a
	}
	aq = *I(p.Add(a, v(u(l1))+232))
	q = aq
m:
	K = F + 1
	if u(K) < u(q) {
		E = q
		n = n + 72
		F = K
		goto l
	}
k:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	as = Fn53103(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	switch as {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	N = 0
	aB = i(*B(p.Add(a, k[48])))
	if aB&8 == N {
		f = N
		goto a
	}
	s = 0
	aC = 18457336
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(18457336), 8)))))
	X = W + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(18457336), 8))), v(X))
	aK = *J(p.Add(a, base.MemoryEA(m, 0, 18457344, 8)))
	if W < aK {
		f = s
		goto a
	}
	aD = 0
	*J(p.Add(a, k[49])) = X
	return aD
c:
	return 1
p:
	c = l
	goto f
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if y != 0 {
		e = y
		goto j
	}
	goto p
b:
	return 0
a:
	return f
o:
	aE = 0
	aF = i(*B(p.Add(a, k[48])))
	if aF&16 == aE {
		goto h
	}
	O = 0
	aG = 18457432
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(18457432), 8)))))
	Z = Y + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, O, i(18457432), 8))), v(Z))
	aL = *J(p.Add(a, base.MemoryEA(m, 0, 18457440, 8)))
	if Y < aL {
		goto h
	}
	*J(p.Add(a, k[50])) = Z
h:
	t = 2
	P = *I(p.Add(a, v(u(l1))+292))
	if P == 0 {
		f = t
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 220, 4)))
	if Q == 0 {
		f = t
		goto a
	}
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 1))) = b(aH)
	f = t
	goto a
n:
	r = *I(p.Add(a, v(u(l1))+8))
	au = i(*B(p.Add(a, v(u(l1))+19)))
	if au&8 == 0 {
		goto q
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if av&64 == 0 {
		goto r
	}
q:
	g = 0
	aw = Fn58339(m, l0, l1, l2, g, g, r, r, l3, g, g, A)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		f = g
		goto a
	}
r:
	ay = 0
	az = i(*B(p.Add(a, k[48])))
	if az&32 == ay {
		goto c
	}
	L = 0
	aA = 18457528
	T = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, L, i(18457528), 8)))))
	U = T + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, L, i(18457528), 8))), v(U))
	aJ = *J(p.Add(a, base.MemoryEA(m, 0, 18457536, 8)))
	if T < aJ {
		goto c
	}
	*J(p.Add(a, k[51])) = U
	goto c
}
func Fn58777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, H, n, f, K, L, N, d, O, P, Q, R, S, T, W i
	var g, X, Y, Z, aa, ab, o, ac, ad, ae, af, ag, q, e, ah, ai i
	var aj, ak, r, al, s, am, t, an, ao, ap, w, aq, h, x, ar, as i
	var at, au, av, y, aw, ax, ay, az, aA, aB i
	var z, aC, A, C, aD, D, E, aE, F, G, aF j
	_, _, _ = al, an, aw
	l = 0
	c = Fn59055(m, l, 512, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	n = c + 16
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	f = c + 24
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = K
	*I(p.Add(a, u(n))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	N = L + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(N))
e:
	d = Fn58778(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(P)
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = aC
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if 3 <= u(Q+-2) {
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = 10
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if R != 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if S != 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if T != 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if W == 0 {
		goto h
	}
c:
	g = Fn57815(m, d, l0, c, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Z = Fn57883(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g != Z {
		goto i
	}
	Fn57892(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if o == 0 {
		goto j
	}
	Fn57892(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(d))+56))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	Fn57887(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	if l1 != 0 {
		goto k
	}
	Fn58899(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = l0 + 476
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	if e == 0 {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn58779(m, q, ah)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn58779(m, q, ai)
	a = m.M
	Fn9058(m, e)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+476)) = l0 + 480
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8))) = 0
	aj = 0
	*I(p.Add(a, v(u(l0))+100)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18427036, 4)))
	if -1 < ak {
		goto b
	}
	r = 0
	al = 18442360
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(18442360), 8)))))
	C = A + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, r, i(18442360), 8))), v(C))
	aD = *J(p.Add(a, base.MemoryEA(m, 0, 18442368, 8)))
	if A < aD {
		goto b
	}
	*J(p.Add(a, k[52])) = C
b:
	ao = *I(p.Add(a, v(u(l0))+296))
	if ao != 10 {
		goto m
	}
	ap = *I(p.Add(a, v(u(l0))+100))
	if ap != 0 {
		goto n
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if w == 0 {
		goto o
	}
	h = w
p:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, c, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x != 0 {
		h = x
		goto p
	}
o:
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if as != 0 {
		goto q
	}
	Fn58504(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
q:
	au = 0
	av = i(*B(p.Add(a, k[53])))
	if av&4 == au {
		goto d
	}
	y = 0
	aw = 18442648
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(18442648), 8)))))
	G = F + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, y, i(18442648), 8))), v(G))
	aF = *J(p.Add(a, k[54]))
	if aF < F {
		goto d
	}
	*J(p.Add(a, k[54])) = G
d:
	return
a:
	return
n:
	Fn58989(m, 901470, 512156, 130)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 795324, 512156, 129)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 205728, 512156, 114)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1460158, 512156, 110)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = 0
	*I(p.Add(a, v(u(l0))+100)) = s
	am = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427040, 1))))
	if am&1 == s {
		goto b
	}
	t = 0
	an = 18442456
	D = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(18442456), 8)))))
	E = D + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, t, i(18442456), 8))), v(E))
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 18442464, 8)))
	if D < aE {
		goto b
	}
	*J(p.Add(a, k[55])) = E
	goto b
}
func Fn59652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, E, F, W, e, ax, ay, az, aA, X, G, aB, f, t, Y, J i
	var K, L, N, Z, l, aa, n, ab, g, c, ac, ad, aC, aD, h, ae i
	var O, w, af, d, aE, aF, x, aG, ag, aH, ah, ai, P, aj, ak, aI i
	var Q, al, am, aJ, an, aK, ao, ap, aq, r, o, j, s, k, b, q i
	var aL, aM, ar, as, at, au, y, av, z, aw, A, aN, C, R, S, U i
	var aO, aP, D i
	_ = ax
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if l2 == 0 {
		goto k
	}
	f = l2
	t = l1
e:
	Y = 0
	J = Y
	K = t
	L = t
	N = Y
f:
	Z = J
	l = L
l:
	if l == f {
		D = l
		goto b
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 2))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ab = Z
	g = l
m:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if u(c) < u(V&65535) {
		O = ab
		goto g
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ad = 1
	aC = *I(p.Add(a, u(n)))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC+i(u(c)>>5)&2046)), 0, 2))))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+c&63<<(uint(ad)%32)+aD<<(uint(ad)%32))), 0, 2))))
	if h&65023 == 64512 {
		O = h
		goto g
	}
	ae = aa & 65535
	if u(ae) <= u(h) {
		goto n
	}
	O = h
g:
	o = O
	j = g + 2
	s = c
a:
	if j != f {
		ab = o
		g = j
		goto m
	}
	k = o
	b = j
	q = s
h:
	if b == l {
		goto o
	}
	if l3 == 0 {
		goto p
	}
	aL = Fn59639(m, l3, l, b, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if b == f {
		goto d
	}
	if aL == 0 {
		goto d
	}
	if u(q) < 65536 {
		goto q
	}
	ar = 4
r:
	U = b + ar
s:
	aO = Fn59653(m, l0, q, k&65535, l3, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO != 0 {
		Z = k
		l = U
		goto l
	}
	D = U
b:
	return D
k:
	E = 0
t:
	F = E + 2
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+E)), 0, 2))))
	if W == 0 {
		goto u
	}
	if u(W) < u(V&65535) {
		E = F
		goto t
	}
u:
	e = l1 + F + -2
	if l3 == 0 {
		goto i
	}
	if F == 2 {
		goto i
	}
	ax = Fn59639(m, l3, l1, e, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
i:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if az <= 0 {
		goto v
	}
	return e
c:
	return 0
v:
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if aA == 0 {
		f = e
		t = e
		goto e
	}
	X = e
w:
	G = X + 2
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if aB != 0 {
		X = G
		goto w
	}
	f = G
	t = e
	goto e
d:
	return b
n:
	if c&64512 != 55296 {
		k = h
		b = g
		q = c
		goto h
	}
	w = g + 2
	if w == f {
		o = h
		j = w
		s = c
		goto a
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if af&64512 != 56320 {
		o = h
		j = w
		s = c
		goto a
	}
	d = c<<10 + af + -56613888
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if d < aE {
		goto x
	}
	aF = *I(p.Add(a, v(u(n))+12))
	ap = aF + -2
y:
	aq = g + 4
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+ap<<1)), 0, 2))))
	if u(r) < u(ae) {
		o = r
		j = aq
		s = d
		goto a
	}
	if r&65023 != 64512 {
		k = r
		b = g
		q = d
		goto h
	}
	o = r
	j = aq
	s = d
	goto a
x:
	x = *I(p.Add(a, u(n)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 1))))
	if aG != 0 {
		goto z
	}
	ag = 2040
A:
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+d>>14<<1+ag)), 0, 2))))
	ah = i(*T(p.Add(a, base.MemoryEA(m, v(u(x+i(u(d)>>8)&62+aH<<1)), 0, 2))))
	ai = ah & 65535
	P = i(u(d) >> 4)
	aj = P & 31
	if ah < 0 {
		goto B
	}
	ak = 1
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+aj<<(uint(ak)%32)+ai<<(uint(ak)%32))), 0, 2))))
	ao = aI
C:
	ap = ao + d&15
	goto y
z:
	ag = 128
	goto A
B:
	Q = 1
	al = 2
	am = x + ai&32767<<(uint(Q)%32) + P&24<<(uint(Q)%32) + i(u(aj)>>(uint(al)%32))&6
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	an = P & 7 << (uint(Q) % 32)
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(am+an)), 2, 2))))
	ao = aJ<<(uint(an+al)%32)&196608 | aK
	goto C
j:
	aw = 65535
	A = k & aw
	if u(A) < u(aa&aw) {
		goto D
	}
	aN = i(*H(p.Add(a, v(u(l0))+30)))
	if u(A) < u(aN&65535) {
		D = z
		goto b
	}
D:
	if 64511 < u(A) {
		goto E
	}
	C = 0
F:
	R = C & 255
	if u(R) < 2 {
		goto G
	}
	S = z
H:
	if R == 0 {
		J = k
		K = S
		L = y
		N = C
		goto f
	}
	if u(av&255) <= u(R) {
		J = k
		K = S
		L = y
		N = C
		goto f
	}
	D = z
	goto b
o:
	if u(q) < 65536 {
		goto I
	}
	at = 4
J:
	au = b + at
	if l3 != 0 {
		U = au
		goto s
	}
	y = au
	av = N
	z = K
	goto j
p:
	if b == f {
		goto d
	}
	if u(q) < 65536 {
		goto K
	}
	as = 4
L:
	y = b + as
	av = 0
	z = b
	goto j
q:
	ar = 2
	goto r
K:
	as = 2
	goto L
I:
	at = 2
	goto J
E:
	C = i(u(A) >> 1)
	goto F
G:
	S = y
	goto H
}
func Fn60794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, C, b, o, D, ap, E, aq, F, G, g, h, c, J, ar, q i
	var K, L, as, at, N, au, r, O, av, aw, P, ax, Q, R, S, s i
	var t, ay, az, aA, aB, aC, aD, aE, aF, aG, T, U, aH, aI, aJ, aK i
	var V, j, k, aL, W, aM, aN, X, aO, aP, e, f, l, n, d, Y i
	var aQ, aR, Z, aS, aT, aa, aU, ab, aV, aW, ac, aX, ad, aY, ae, af i
	var w, x, y, ag, ah, ai, aj, ak, z, al, am, an, aZ, a0, a1, a2 i
	var ao i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = C
i:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if o == 0 {
		goto j
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 1))))
	E = ap & o
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+D)), 0, 1))))
	if E != aq&o {
		goto b
	}
	if E != 0 {
		goto c
	}
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if F == 15 {
		goto k
	}
	if F != 1 {
		goto l
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	g = l2 + G
	h = l1 + G
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(J) < 2 {
		goto d
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 1))))
	if ar&4 == 0 {
		goto d
	}
	q = b + 16
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	L = base.I32_div_u_s(K, J)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	N = m.T0[at].(func(*base.Module, i, i, i, i) i)(m, c, h, h+K, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = i(*H(p.Add(a, u(q))))
	if u(N) < u(r) {
		goto m
	}
	O = r
n:
	av = *I(p.Add(a, v(u(c))+108))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	P = m.T0[aw].(func(*base.Module, i, i, i, i) i)(m, c, g, g+r, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = i(*H(p.Add(a, u(q))))
	if u(P) < u(Q) {
		goto o
	}
	R = Q
p:
	s = O
	t = R
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if ay != 1 {
		T = s
		U = t
		goto r
	}
	az = *I(p.Add(a, v(u(c))+108))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i) i)(m, c, h, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(c))+108))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 24, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i) i)(m, c, g, t)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = aB
	U = aF
r:
	aH = *I(p.Add(a, v(u(c))+112))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i, i, i) i)(m, c, h, T, g, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
c:
	ao = b + 28
	if u(ao) < u(C+A*28) {
		b = ao
		goto i
	}
h:
	return 0
b:
	return 1
e:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i, i, i) i)(m, an, n, al, l, am)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto b
	}
	goto c
f:
	al = e
	am = f
	an = d
	goto e
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	w = 0
	if af == w {
		z = w
		goto g
	}
	x = l1 + ae
	y = l2 + ae
	ag = af
s:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ah != ai {
		goto t
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		x = x + aj
		y = y + aj
		ag = ak
		goto s
	}
	z = w
g:
	if z != 0 {
		goto b
	}
	goto c
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	j = l2 + V
	k = l1 + V
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+22)), 0, 1))))
	if aL != 1 {
		goto u
	}
	W = 1
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	e = aN
	f = aM
	l = j + W
	n = k + W
v:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if u(Y) < 2 {
		goto f
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 1))))
	if aQ&4 == 0 {
		goto f
	}
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	Z = base.I32_div_u_s(aR, Y)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 4)))
	aa = m.T0[aT].(func(*base.Module, i, i, i, i) i)(m, d, n, n+e, Z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if u(e) < u(aa) {
		goto w
	}
	ab = aa
x:
	aV = *I(p.Add(a, v(u(d))+108))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 4)))
	ac = m.T0[aW].(func(*base.Module, i, i, i, i) i)(m, d, l, l+f, Z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if u(f) < u(ac) {
		goto y
	}
	ad = ac
z:
	aY = *I(p.Add(a, u(b)))
	al = ab
	am = ad
	an = aY
	goto e
d:
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	s = S
	t = S
	goto q
a:
	return 0
m:
	O = N
	goto n
o:
	R = P
	goto p
u:
	X = 2
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	e = aP
	f = aO
	l = j + X
	n = k + X
	goto v
w:
	ab = e
	goto x
y:
	ad = f
	goto z
t:
	z = ah - ai
	goto g
}
func Fn61162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, t, f, ad, az, aA, w, c, d, aB, E, F, G, aC, x, g i
	var h, j, ae, af, aD, J, ag, K, ah, ai, aj, aE, ak, e, k, l i
	var aF, L, N, n, q, aG, O, al, y, r, aH, P, am, an, Q, ao i
	var ap, aq, aI, aJ, z, R, S, T, U, s, V, W, ar, X, Y, Z i
	var as, aK, A, C, aa, ab, aL, o, D, at, au, aM, aN, ac, av, aw i
	var aO, aP, ax i
	_, _, _, _ = aD, aF, aG, aH
	ay = m.G0
	t = ay - 16
	m.G0 = t
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ad == 255 {
		goto d
	}
	w = ad
	c = f + 1
e:
	d = f + 1113
	if w == 0 {
		E = c
		F = d
		goto f
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 2))))
	if u(aB) < u(w) {
		goto a
	}
	E = l3
	F = l3 + w
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 1))))
	if aC != 0 {
		goto g
	}
	A = l3
	C = E
	aa = F
	ab = G
h:
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 2))))
	o = l1 + aL
	D = aa - C
	if u(o) < u(D) {
		goto i
	}
	at = o - D
	if at == 0 {
		goto j
	}
	base.MemoryCopy(m, A+D, c, at)
j:
	au = c + o - D
k:
	*I(p.Add(a, u(l2))) = au
	aM = i(*H(p.Add(a, v(u(ab))+16)))
	ax = A - l3 + aM
l:
	m.G0 = t + 16
	return ax
d:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	w = az<<8 | aA
	c = f + 3
	goto e
a:
	aN = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 456, 4)))
	av = Fn9478(m, ac)
	a = m.M
	if 64 < u(av) {
		goto m
	}
	aw = ac
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = aw
	Fn52178(m, 126, 64, t)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto o
	}
	aP = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aP+496)), 0, 4))) = 126
	ax = 0
	goto l
g:
	x = l3
	g = E
	h = F
	j = G
p:
	ae = j + 14
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	if af&16 == 0 {
		ak = af
		e = x
		k = g
		l = h
		goto q
	}
	aD = base.B2i32(g == h)
	if g == h {
		goto r
	}
	J = g
s:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ag)
	if g == h {
		goto t
	}
	K = h
u:
	ah = 1
	ai = x + ah
	aj = J + ah
	if ag == 0 {
		X = ai
		Y = aj
		Z = K
		goto b
	}
	aE = i(*H(p.Add(a, u(ae))))
	ak = aE
	e = ai
	k = aj
	l = K
q:
	if ak&41 == 0 {
		goto v
	}
	aF = base.B2i32(k == l)
	if k == l {
		goto w
	}
	L = k
x:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(N)
	if k == l {
		goto y
	}
	n = l
z:
	q = L + 1
	if N == 255 {
		goto A
	}
	Q = N
	ao = e + 1
	ap = q
	aq = n
B:
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+16)), 0, 2))))
	if u(Q) <= u(aI) {
		z = Q
		R = ao
		S = ap
		T = aq
		goto c
	}
	goto a
C:
	A = X
	C = Y
	aa = Z
	ab = as
	goto h
b:
	as = j + 28
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+48)), 0, 1))))
	if aK != 0 {
		x = X
		g = Y
		h = Z
		j = as
		goto p
	}
	goto C
r:
	J = c
	goto s
t:
	K = d
	goto u
c:
	U = T - S
	if u(z) < u(U) {
		s = z
		V = R
		W = S
		ar = T
		goto D
	}
	s = z - U
	V = R + U
	W = c
	ar = d
D:
	if s == 0 {
		goto E
	}
	base.MemoryCopy(m, V, W, s)
E:
	X = V + s
	Y = W + s
	Z = ar
	goto b
v:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+16)), 0, 2))))
	z = aJ
	R = e
	S = k
	T = l
	goto c
w:
	L = c
	goto x
y:
	n = d
	goto z
A:
	aG = base.B2i32(q == n)
	if q == n {
		goto F
	}
	O = q
G:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(al)
	y = O + 1
	if q == n {
		goto H
	}
	r = n
I:
	aH = base.B2i32(y == r)
	if y == r {
		goto J
	}
	P = y
K:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(am)
	if y == r {
		goto L
	}
	an = r
M:
	Q = am | al<<8
	ao = e + 3
	ap = P + 1
	aq = an
	goto B
F:
	O = c
	goto G
H:
	r = d
	goto I
J:
	P = c
	goto K
L:
	an = d
	goto M
i:
	if aa != d {
		goto a
	}
	if o == 0 {
		goto N
	}
	base.MemoryCopy(m, A, C, o)
N:
	au = C + o
	goto k
m:
	aw = ac + av + -64
	goto n
o:
	return 0
}
func Fn61175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, k, J, K, d, L, N, t, O, w, x, P, y, Q, R, e i
	var S, l, T, U, c, V, n, W, X, Y, f, z, Z, A, C, aa i
	var ab, ac, o, ad, ae, af, g, D, ag, q, ah, ai, aj, j, ak, al i
	var E, am, F, G, an, ao, ap, r, aq, ar, as i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	k = *I(p.Add(a, u(l2)))
	if k == 0 {
		goto d
	}
	if s != 128 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(k)
	d = l1 + 1
f:
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, v(u(l2))+28))
	if L == N {
		e = d
		goto a
	}
	t = *I(p.Add(a, v(u(l2))+4))
	if 254 < u(t) {
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(t)
	e = d + 1
a:
	S = *I(p.Add(a, v(u(l2))+16))
	l = l1 - e + S
	if l == 0 {
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	base.MemoryCopy(m, e, T, l)
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if U == 0 {
		goto b
	}
	c = e + l
	V = *I(p.Add(a, v(u(l2))+24))
	if V == 0 {
		goto i
	}
	n = *I(p.Add(a, v(u(l2))+20))
	if n == 0 {
		goto j
	}
	W = *I(p.Add(a, v(u(l2))+28))
	if W != 128 {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(n)
	f = c + 1
l:
	z = *I(p.Add(a, v(u(l2))+12))
	if 254 < u(z) {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(z)
	g = f + 1
c:
	D = *I(p.Add(a, v(u(l2))+24))
	if D == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l2))+36))
	base.MemoryCopy(m, g, ag, D)
	return
d:
	y = *I(p.Add(a, v(u(l2))+4))
	if s != 128 {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(y)
	e = l1 + 1
	goto a
e:
	J = i(u(k) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(J)
	K = *I(p.Add(a, u(l2)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(K)
	d = l1 + 2
	goto f
g:
	O = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(O)
	w = i(*H(p.Add(a, v(u(l2))+4)))
	x = 8
	P = w<<(uint(x)%32) | i(u(w)>>(uint(x)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(P)
	e = d + 3
	goto a
n:
	Q = i(u(y) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(Q)
	R = *I(p.Add(a, v(u(l2))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(R)
	e = l1 + 2
	goto a
b:
	return
i:
	q = *I(p.Add(a, v(u(l2))+8))
	if q == 0 {
		goto o
	}
	ah = *I(p.Add(a, v(u(l2))+28))
	if ah != 128 {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(q)
	j = c + 1
q:
	ak = *I(p.Add(a, v(u(l2))+8))
	al = *I(p.Add(a, v(u(l2))+28))
	if ak == al {
		goto b
	}
	E = *I(p.Add(a, v(u(l2))+12))
	if 254 < u(E) {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(E)
	return
j:
	ab = *I(p.Add(a, v(u(l2))+12))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 1))))
	o = ab + ac
	*I(p.Add(a, v(u(l2))+12)) = o
	ad = *I(p.Add(a, v(u(l2))+28))
	if ad != 128 {
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(o)
	g = c + 1
	goto c
k:
	X = i(u(n) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(X)
	Y = *I(p.Add(a, v(u(l2))+20))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(Y)
	f = c + 2
	goto l
m:
	Z = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(Z)
	A = i(*H(p.Add(a, v(u(l2))+12)))
	C = 8
	aa = A<<(uint(C)%32) | i(u(A)>>(uint(C)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(aa)
	g = f + 3
	goto c
s:
	ae = i(u(o) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ae)
	af = *I(p.Add(a, v(u(l2))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(af)
	g = c + 2
	goto c
o:
	ao = *I(p.Add(a, v(u(l2))+12))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 1))))
	r = ao + ap
	*I(p.Add(a, v(u(l2))+12)) = r
	aq = *I(p.Add(a, v(u(l2))+28))
	if aq != 128 {
		goto t
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(r)
	return
p:
	ai = i(u(q) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ai)
	aj = *I(p.Add(a, v(u(l2))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(aj)
	j = c + 2
	goto q
r:
	am = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(am)
	F = i(*H(p.Add(a, v(u(l2))+12)))
	G = 8
	an = F<<(uint(G)%32) | i(u(F)>>(uint(G)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 2))) = h(an)
	return
t:
	ar = i(u(r) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ar)
	as = *I(p.Add(a, v(u(l2))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(as)
	goto b
}
func Fn61178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, c, H, n, K, L, N, O, P, Q, k, l, R, S, T i
	var V, W, X, Y, t, w, g, Z, aa, ab, ac, ad, o, ae, af, ag i
	var ah, ai, h, x, y, q, aj, ak, al, am, an, z, A, C, e, ao i
	var D, ap, aq, ar, as, at, E, r, f i
	var s, au, av, aw, ax, F, ay, az, aA, aB, aC, aD, aE j
	_ = ao
	G = m.G0
	d = G - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	if s == -1 {
		goto d
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))))
	if H != 0 {
		goto d
	}
	n = 1
	*B(p.Add(a, v(u(l0))+508)) = b(n)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, j, i) i)(m, l0, d+8, K, s+1, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		f = n
		goto b
	}
	P = *I(p.Add(a, u(l0)))
	au = Fn61158(m, P, d+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 8))) = au
	l = *I(p.Add(a, v(u(l0))+4))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(l))+8)) = av + -1
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	ax = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 272, 4))))
	*J(p.Add(a, v(u(l))+16)) = aw - ax
	R = *I(p.Add(a, v(u(k))+268))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 512, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, j, i) i)(m, l0, l1, R, s, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	f = n
b:
	m.G0 = d + 16
	return f
f:
	f = 1
	goto b
e:
	f = 0
	goto b
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 8)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8)))
	az = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4))))
	if v(F) <= v(ay-az) {
		goto g
	}
	X = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(X+496)), 0, 4))) = 135
	f = 2
	goto b
a:
	return 0
g:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if Y&16 == 0 {
		goto h
	}
	t = l0 + 368
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	g = *I(p.Add(a, v(u(c))+268))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	if u(Z) < u(w+g) {
		goto i
	}
	if g == 0 {
		goto j
	}
	base.MemoryCopy(m, w, l1, g)
j:
	aa = *I(p.Add(a, v(u(l0))+408))
	*I(p.Add(a, v(u(l0))+408)) = aa + g
k:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 272, 4)))
	C = *I(p.Add(a, v(u(z))+268))
	if A == C {
		goto c
	}
	e = A - C
	ao = base.B2i32(e == 0)
	if e == 0 {
		goto l
	}
	base.MemoryFill(m, d+8, i(0), e)
l:
	D = *I(p.Add(a, v(u(l0))+408))
	ap = *I(p.Add(a, v(u(l0))+412))
	if u(ap) < u(D+e) {
		goto m
	}
	if e == 0 {
		goto n
	}
	base.MemoryFill(m, D, i(0), e)
n:
	aq = *I(p.Add(a, v(u(l0))+408))
	*I(p.Add(a, v(u(l0))+408)) = aq + e
c:
	E = *I(p.Add(a, v(u(l0))+4))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 8)))
	r = *I(p.Add(a, u(l0)))
	aD = j(*U(p.Add(a, base.MemoryEA(m, v(u(r)), 272, 4))))
	*J(p.Add(a, v(u(E))+40)) = aC + aD
	aE = *J(p.Add(a, v(u(r))+80))
	*J(p.Add(a, v(u(r))+80)) = aE + 1
	goto e
h:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(o)
	ae = *I(p.Add(a, v(u(c))+268))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4)))
	ag = *I(p.Add(a, v(u(c))+512))
	ah = m.T0[ag].(func(*base.Module, i, i, i, j, i) i)(m, l0, l1, ae, F, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = o
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 272, 4)))
	y = *I(p.Add(a, v(u(h))+268))
	if x == y {
		goto c
	}
	q = x - y
	if q == 0 {
		goto o
	}
	base.MemoryFill(m, d+8, i(0), q)
o:
	aj = *I(p.Add(a, v(u(l0))+4))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 8)))
	aB = j(*U(p.Add(a, v(u(h))+268)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 588, 4)))
	al = *I(p.Add(a, v(u(h))+512))
	am = m.T0[al].(func(*base.Module, i, i, i, j, i) i)(m, l0, d+8, q, aA+aB, ak)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		f = o
		goto b
	}
	goto c
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, t, l1, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	goto f
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i) i)(m, t, d+8, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn64533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, Y, s, b, A, Z, e, aa, B, C, o, l, ab, t, ac i
	var ad, ae, D, n, E, c, af, G, ag, K, L, N, ah, ai, aj, O i
	var P, w, ak, al, am, an, ao, ap, aq, g, ar, k, q, Q, R, x i
	var as, S, r, T, at, y, au, av, aw, U i
	var ax, ay, V j
	var W, X f
	_ = ak
	z = m.G0
	d = Fn64457(m, l0+448, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = l0 + 400
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if b != 0 {
		goto i
	}
	n = 0
b:
	E = l0 + 428
	c = Fn64519(m, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	G = 0
	*I(p.Add(a, u(c))) = G
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ax
	W = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	ag = *I(p.Add(a, v(u(l0))+444))
	X = base.F32_convert_i32_u(ag + 1)
	if b == G {
		goto j
	}
	if base.F32_lt(base.F32_mul(W, base.F32_convert_i32_u(b)), X) == 0 {
		k = b
		q = n
		goto d
	}
j:
	K = b<<1 | (base.B2i32(u(b) < 3) | base.B2i32(b&(b+-1) != 0))
	L = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(X, W)))
	if u(L) < u(K) {
		goto k
	}
	N = L
l:
	Fn64532(m, s, N)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto m
	}
	g = *I(p.Add(a, v(u(l0))+404))
	if g&(g+-1) != 0 {
		goto n
	}
	k = g
	q = (g + -1) & d
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	R = Q + q<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if x != 0 {
		goto o
	}
	as = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, u(c))) = as
	*I(p.Add(a, v(u(l0))+424)) = c
	*I(p.Add(a, u(R))) = l0 + 424
	S = *I(p.Add(a, u(c)))
	if S == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	T = k + -1
	if k&T != 0 {
		goto p
	}
	y = r & T
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+y<<2)), 0, 4))) = c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = c
	av = 256
	*H(p.Add(a, u(l2))) = h(av)
	aw = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+444)) = aw + 1
	U = 0
q:
	return U
a:
	O = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto r
	}
	m.ExcPending = 1
c:
	return 0
i:
	A = base.I32_popcnt(b)
	if 1 < u(A) {
		goto s
	}
	e = (b + -1) & d
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(aa+e<<2)), 0, 4)))
	if B == 0 {
		n = e
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if C == 0 {
		n = e
		goto b
	}
	o = C
t:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if l == d {
		goto u
	}
	if 1 < u(A) {
		goto v
	}
	t = l & (b + -1)
h:
	if t != e {
		n = e
		goto b
	}
w:
	D = *I(p.Add(a, u(o)))
	if D != 0 {
		o = D
		goto t
	}
	n = e
	goto b
s:
	if u(d) < u(b) {
		e = d
		goto g
	}
	Z = base.I32_rem_u_s(d, b)
	e = Z
	goto g
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	ad = Fn64455(m, o+8, l1, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto w
	}
	return 121
v:
	if u(l) < u(b) {
		t = l
		goto h
	}
	ab = base.I32_rem_u_s(l, b)
	t = ab
	goto h
m:
	ai = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	Fn64520(m, E, c, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
k:
	N = K
	goto l
r:
	P = i(V)
	m.G0 = z
	w = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 11578300
	*I(p.Add(a, u(w))) = 0
	ak = Fn9026(m, P)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if am != 1 {
		goto x
	}
	an = Fn9042(m, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	Fn9043(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	U = ap
	goto q
x:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto c
n:
	if !(u(g) <= u(d)) {
		k = g
		q = d
		goto d
	}
	ar = base.I32_rem_u_s(d, g)
	k = g
	q = ar
	goto d
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	*I(p.Add(a, u(x))) = c
	goto e
p:
	if u(r) < u(k) {
		y = r
		goto f
	}
	at = base.I32_rem_u_s(r, k)
	y = at
	goto f
}
func Fn65665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, aB, aC, T, U, aD, h, C, D, V, W, X, Y i
	var Z, aa, ab, E, ac, q, F, G, H, ad, ae, af, ag, ah, ai, aj i
	var r, j, aE, aF, aG, ak, al, am, s, an, aH, t, J, aI, ao, ap i
	var aq, K, ar, L, as, at, w, au, aJ, av, aw, ax, aK, ay, N, d i
	var aL, az, aM, aN, e, aO, aP, O, k, x, aQ, aR, P, y, l, aS i
	var aT, aU, Q, n, z, aV, aW, R, A, o, aX, aY, aA i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	if u(b) <= u(f) {
		goto l
	}
	g = 0
m:
	c = f + g
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 14720720, 1))))
	if aC&8 == 0 {
		goto n
	}
	T = 1
	*I(p.Add(a, v(u(l0))+284)) = c + T
	U = g + T
	if f+U != b {
		g = U
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
	*I(p.Add(a, u(l1))) = b
	return 69
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
	*I(p.Add(a, u(l1))) = c
	if u(b) < u(c+4) {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aD != 757932348 {
		goto a
	}
	h = c
o:
	if u(b) < u(h+3) {
		goto b
	}
	C = h
	D = 1018333
	V = 3
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if W != X {
		goto q
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		C = C + Y
		D = D + Y
		V = Z
		goto p
	}
	aa = 0
r:
	if aa != 0 {
		goto b
	}
	ab = h + 3
	*I(p.Add(a, v(u(l0))+284)) = ab
	ac = ab
s:
	*I(p.Add(a, v(u(l1))+4)) = ac
	return 67
a:
	q = f + g
	F = q + 9
	if u(b) < u(F) {
		goto c
	}
	G = c
	H = 747431
	ad = 9
t:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ae != af {
		goto u
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		G = G + ag
		H = H + ag
		ad = ah
		goto t
	}
	ai = 0
v:
	if ai != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+284)) = F
	aj = b + -2
	if u(aj) <= u(F) {
		goto d
	}
	r = 0
w:
	j = q + r
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+9)), 0, 1))))
	if aE != 93 {
		goto e
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+10)), 0, 1))))
	if aF != 93 {
		goto e
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+11)), 0, 1))))
	if aG == 62 {
		goto x
	}
e:
	ak = j + 10
	*I(p.Add(a, v(u(l0))+284)) = ak
	if u(ak) < u(aj) {
		r = r + 1
		goto w
	}
d:
	*I(p.Add(a, v(u(l1))+4)) = b
	*I(p.Add(a, v(u(l0))+284)) = b
	return 256
y:
	ac = c + (b - f - g)
	goto s
b:
	E = h + 1
	*I(p.Add(a, v(u(l0))+284)) = E
	if E != b {
		h = E
		goto o
	}
	goto y
q:
	aa = W - X
	goto r
c:
	am = 1508652
	s = i(*S(p.Add(a, u(c))))
	an = 7
	aH = i(*B(p.Add(a, base.MemoryEA(m, 1508652, 0, 1))))
	if aH == s&255 {
		ar = am
		L = an
		goto z
	}
	t = am
	J = an
A:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ao = aI ^ s&255*16843009
	ap = -2139062144
	if (16843008-ao|ao)&ap != ap {
		as = t
		at = J
		goto B
	}
	aq = t + 4
	K = J + -4
	if 3 < u(K) {
		t = aq
		J = K
		goto A
	}
	ar = aq
	L = K
z:
	if L == 0 {
		goto f
	}
	as = ar
	at = L
B:
	w = as
	au = at
C:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aJ != s&255 {
		goto D
	}
	aw = w
E:
	if aw == 0 {
		goto F
	}
	ax = q + 1
	*I(p.Add(a, v(u(l1))+4)) = ax
	*I(p.Add(a, v(u(l0))+284)) = ax
	aK = i(*S(p.Add(a, u(c))))
	return aK
u:
	ai = ae - af
	goto v
x:
	al = j + 12
	*I(p.Add(a, v(u(l1))+4)) = al
	*I(p.Add(a, v(u(l0))+284)) = al
	if r == -12 {
		goto d
	}
	return 68
F:
	ay = c + 1
	N = s & 255
	if N == 39 {
		goto G
	}
	if N != 34 {
		goto H
	}
G:
	d = ay
I:
	*I(p.Add(a, v(u(l0))+284)) = d
	if u(b) <= u(d) {
		goto J
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	az = d + 1
	aM = i(*B(p.Add(a, u(c))))
	if aL != aM {
		d = az
		goto I
	}
	*I(p.Add(a, v(u(l0))+284)) = az
	*I(p.Add(a, v(u(l1))+4)) = d + 0
K:
	*I(p.Add(a, u(l1))) = q + 1
	aU = i(*B(p.Add(a, u(l0))))
	if aU&2 != 0 {
		aA = 83
		goto g
	}
	Q = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(n) <= u(Q) {
		A = Q
		goto h
	}
	z = Q
L:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 14720720, 1))))
	if aW&8 == 0 {
		A = z
		goto h
	}
	R = z + 1
	*I(p.Add(a, u(l1))) = R
	if R != n {
		z = R
		goto L
	}
	A = n
h:
	if u(n) <= u(A) {
		goto i
	}
	o = n + -1
M:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 14720720, 1))))
	if aY&8 == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = o
	if u(A) < u(o) {
		o = o + -1
		goto M
	}
i:
	return 83
f:
	aw = 0
	goto E
D:
	av = au + -1
	if av != 0 {
		w = w + 1
		au = av
		goto C
	}
	goto f
g:
	return aA
J:
	*I(p.Add(a, v(u(l1))+4)) = d
	goto K
H:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 14720720, 1))))
	if aN&1 == 0 {
		return 85
	}
	e = ay
N:
	*I(p.Add(a, v(u(l0))+284)) = e
	if u(b) <= u(e) {
		goto O
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 14720720, 1))))
	if aP&2 != 0 {
		e = e + 1
		goto N
	}
O:
	*I(p.Add(a, v(u(l1))+4)) = e
	O = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	if u(k) <= u(O) {
		y = O
		goto j
	}
	x = O
P:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 14720720, 1))))
	if aR&8 == 0 {
		y = x
		goto j
	}
	P = x + 1
	*I(p.Add(a, u(l1))) = P
	if P != k {
		x = P
		goto P
	}
	y = k
j:
	if u(k) <= u(y) {
		goto k
	}
	l = k + -1
Q:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 14720720, 1))))
	if aT&8 == 0 {
		goto k
	}
	*I(p.Add(a, v(u(l1))+4)) = l
	if u(y) < u(l) {
		l = l + -1
		goto Q
	}
k:
	aA = 73
	goto g
}
func Fn65761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, y, ay, f, az, z, aA, A, d, B, C, D, E, F, G, H i
	var aB, b, J, K, c, L, N, O, aC, P, Q, aD, aE, g, R, h i
	var S, T, U, V, W, aF, e, aG, aH, aI, k, X, Y, l, Z, n i
	var aa, o, ab, ac, ad, ae, q, af, r, ag, ah, ai, aj, ak, al, am i
	var an, aJ, aK, s, ao, t, ap, aq, ar, as, at, au, w, av, aw, ax i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l4-x) < 2097152001 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = y
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = 1
	*I(p.Add(a, v(u(l0))+20)) = ay + f
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = f << (uint(az) % 32)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	d = f << (uint(aA-base.B2i32(5 < u(A))) % 32)
	if u(d) < u(z) {
		goto e
	}
	B = d
f:
	C = l3 - x
	D = i(j(d)+j(i(-1))) & C
	E = 2
	if u(E) < u(d) {
		goto g
	}
	F = E
h:
	if u(D) < 2 {
		goto i
	}
	G = 0
j:
	H = B + D + G
	*I(p.Add(a, v(u(l0))+4)) = l3 - H
	aB = *I(p.Add(a, v(u(l0))+8))
	b = C - H
	*I(p.Add(a, v(u(l0))+8)) = aB + b
	J = 2
	K = *I(p.Add(a, v(u(l0))+16))
	c = b + J
	if u(K) < u(c) {
		goto k
	}
	L = K - b
l:
	*I(p.Add(a, v(u(l0))+16)) = L
	N = *I(p.Add(a, v(u(l0))+12))
	if u(N) < u(c) {
		goto m
	}
	O = N - b
n:
	*I(p.Add(a, v(u(l0))+12)) = O
	aC = *I(p.Add(a, v(u(l2))+12))
	P = i(1) << (uint(aC) % 32)
	Q = 16
	aD = base.I32_div_s(P, Q)
	if P < Q {
		e = A
		goto o
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	g = aE
	R = 0
p:
	h = 0
q:
	S = g + h
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if u(T) < u(c) {
		goto r
	}
	U = T - b
s:
	*I(p.Add(a, u(S))) = U
	V = h + 4
	if V != 64 {
		h = V
		goto q
	}
	W = R + 1
	if W != aD {
		g = g + 64
		R = W
		goto p
	}
	aF = *I(p.Add(a, v(u(l2))+28))
	e = aF
o:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aG != 0 {
		goto b
	}
	if e == 1 {
		goto a
	}
	if 2 < u(e+-3) {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4)))
	if aH == 1 {
		goto a
	}
b:
	aI = *I(p.Add(a, v(u(l2))+8))
	k = i(1) << (uint(aI) % 32)
	X = base.I32_div_s(k, i(16))
	Y = *I(p.Add(a, v(u(l0))+100))
	if e != 6 {
		goto t
	}
	if k < 16 {
		goto a
	}
	l = Y
	Z = 0
u:
	n = 0
v:
	aa = l + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if u(o) < u(c) {
		goto w
	}
	ab = o - b
x:
	if o == 1 {
		goto y
	}
	ac = ab
z:
	*I(p.Add(a, u(aa))) = ac
	ad = n + 4
	if ad != 64 {
		n = ad
		goto v
	}
	ae = Z + 1
	if ae != X {
		l = l + 64
		Z = ae
		goto u
	}
a:
	al = *I(p.Add(a, v(u(l0))+32))
	if al == 0 {
		goto c
	}
	am = i(1) << (uint(al) % 32)
	an = 16
	aJ = base.I32_div_s(am, an)
	if am < an {
		goto c
	}
	aK = *I(p.Add(a, v(u(l0))+96))
	s = aK
	ao = 0
A:
	t = 0
B:
	ap = s + t
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if u(aq) < u(c) {
		goto C
	}
	ar = aq - b
D:
	*I(p.Add(a, u(ap))) = ar
	as = t + 4
	if as != 64 {
		t = as
		goto B
	}
	at = ao + 1
	if at != aJ {
		s = s + 64
		ao = at
		goto A
	}
c:
	au = *I(p.Add(a, v(u(l1))+12))
	if u(au) <= u(y) {
		goto E
	}
	*I(p.Add(a, v(u(l1))+16)) = au
E:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = w
	*I(p.Add(a, v(u(l0))+24)) = w
	av = *I(p.Add(a, v(u(l0))+28))
	aw = av - b
	if u(av) < u(aw) {
		goto F
	}
	ax = aw
G:
	*I(p.Add(a, v(u(l0))+28)) = ax
d:
	return
e:
	B = z
	goto f
g:
	F = d
	goto h
i:
	G = F
	goto j
k:
	L = J
	goto l
m:
	O = 2
	goto n
r:
	U = 0
	goto s
t:
	if k < 16 {
		goto a
	}
	q = Y
	af = 0
H:
	r = 0
I:
	ag = q + r
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if u(ah) < u(c) {
		goto J
	}
	ai = ah - b
K:
	*I(p.Add(a, u(ag))) = ai
	aj = r + 4
	if aj != 64 {
		r = aj
		goto I
	}
	ak = af + 1
	if ak != X {
		q = q + 64
		af = ak
		goto H
	}
	goto a
w:
	ab = 0
	goto x
y:
	ac = 1
	goto z
J:
	ai = 0
	goto K
C:
	ar = 0
	goto D
F:
	ax = w
	goto G
}
func Fn65904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, Y, Z, aa, ab, K, a1, ac, ad, a2, L, N, ae, a3, af i
	var O, ag, D, P, a4, ah, a5, ai, h, aj, ak, a6, al, am, an, ao i
	var b, ap, d, aq, e, Q, a7, a8, ar, as, E, at, R, au, av, aw i
	var S, a9, ba, y, ax, F, ay, az, aA, k, aB, aC, aD, aE, aF, z i
	var l, bb, bc, aG, T, n, bd, be, aH, f, G, aI, aJ, aK, aL, aM i
	var o, aN, aO, aP, aQ, aR, A, q, bf, bg, aS, U, r, bh, bi, aT i
	var V, aU, s, C, bj, bk, aV, t, W, bl, bm, aW, g, w, aX, aY i
	var X, aZ i
	var a0, bn, bo j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - x
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	Z = i(1) << (uint(Y) % 32)
	aa = c - Z
	if u(c) < u(aa) {
		goto k
	}
	ab = aa
l:
	K = *I(p.Add(a, v(u(l0))+16))
	a1 = *I(p.Add(a, v(u(l0))+184))
	ac = i(1) << (uint(a1) % 32)
	if u(ac) < u(c-K) {
		goto m
	}
	ad = K
n:
	a2 = *I(p.Add(a, v(u(l0))+24))
	if a2 != 0 {
		goto o
	}
	L = ad
p:
	N = *I(p.Add(a, v(u(l0))+28))
	if u(c) < u(N) {
		goto q
	}
	ae = c
r:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	af = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, v(u(l0))+12))
	ag = af + O
	D = x + O
	P = -1
	a4 = *I(p.Add(a, v(u(l0))+192))
	a0 = base.I64_extend_i32_u(64 - a4)
	ah = *I(p.Add(a, v(u(l0))+92))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	ai = *I(p.Add(a, v(u(l0))+100))
	h = N
s:
	if ae == h {
		goto t
	}
	aj = 2
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(x+h)), 0, 8)))
	ak = ah + base.I32_wrap_i64(j(v(bn*-3523014627271114752)>>(uint(a0)%64)))<<(uint(aj)%32)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+h&i(j(P<<(uint(Y)%32))^j(P))<<(uint(aj)%32))), 0, 4))) = a6
	*I(p.Add(a, u(ak))) = h
	if a5 == 0 {
		h = h + 1
		goto s
	}
t:
	*I(p.Add(a, v(u(l0))+28)) = c
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ah+base.I32_wrap_i64(j(v(bo*-3523014627271114752)>>(uint(a0)%64)))<<2)), 0, 4)))
	if u(al) < u(L) {
		X = 3
		goto c
	}
	am = -3
	an = 4
	ao = 3
	b = l1 + an
	ap = l2 + am
	d = al
	aq = i(1) << (uint(a3) % 32)
	e = ao
u:
	if u(d) < u(O) {
		goto v
	}
	Q = x + d
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q+e+-3)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+am+e)), 0, 4)))
	if a7 != a8 {
		w = e
		goto a
	}
	if u(l1) < u(ap) {
		goto w
	}
	s = l1
	C = Q
x:
	if u(l2+-1) <= u(s) {
		t = s
		W = C
		goto d
	}
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if bj != bk {
		t = s
		W = C
		goto d
	}
	aV = 2
	t = s + aV
	W = C + aV
d:
	if u(l2) <= u(t) {
		aW = t
		goto y
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aW = t + base.B2i32(bl == bm)
y:
	g = aW - l1
b:
	if u(g) <= u(e) {
		w = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + ao - d
	if l1+g == l2 {
		X = g
		goto c
	}
	w = g
a:
	if u(d) <= u(ab) {
		goto e
	}
	aX = aq + -1
	if aX == 0 {
		goto e
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ai+d&i(j(Z)+j(P))<<2)), 0, 4)))
	if u(L) <= u(aY) {
		d = aY
		aq = aX
		e = w
		goto u
	}
	X = w
c:
	return X
k:
	ab = 0
	goto l
m:
	ad = c - ac
	goto n
o:
	L = K
	goto p
q:
	ae = N
	goto r
e:
	return w
z:
	g = i(u(base.I32_ctz(as^ar)) >> 3)
	goto b
v:
	S = af + d
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ba = *I(p.Add(a, u(l1)))
	if a9 != ba {
		w = e
		goto a
	}
	y = S + 4
	ax = b + (ag - y)
	if u(ax) < u(l2) {
		goto A
	}
	F = l2
B:
	ay = F + -3
	if u(ay) <= u(b) {
		z = y
		l = b
		goto f
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if az != aA {
		goto C
	}
	aZ = 8
	k = 0
D:
	aB = l1 + aZ + k
	if u(ay) <= u(aB) {
		goto E
	}
	aC = k + 4
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S+aZ+k)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if aD == aE {
		k = aC
		goto D
	}
	f = i(u(base.I32_ctz(aE^aD))>>3) + aC
g:
	if y+f != ag {
		aU = f
		goto F
	}
	G = b + f
	aI = l2 + -3
	if u(G) < u(aI) {
		goto G
	}
	A = D
	q = G
H:
	if u(l2+-1) <= u(q) {
		U = A
		r = q
		goto h
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if bf != bg {
		U = A
		r = q
		goto h
	}
	aS = 2
	U = A + aS
	r = q + aS
h:
	if u(l2) <= u(r) {
		aT = r
		goto I
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aT = r + base.B2i32(bh == bi)
I:
	V = aT - G
i:
	aU = V + f
F:
	g = aU + 4
	goto b
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	as = *I(p.Add(a, u(l1)))
	if ar != as {
		goto z
	}
	E = 0
J:
	at = x + an + d + E
	R = b + E
	if u(ap) <= u(R) {
		s = R
		C = at
		goto x
	}
	au = E + 4
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if av == aw {
		E = au
		goto J
	}
	g = i(u(base.I32_ctz(aw^av))>>3) + au
	goto b
C:
	f = i(u(base.I32_ctz(aA^az)) >> 3)
	goto g
f:
	if u(F+-1) <= u(l) {
		T = z
		n = l
		goto j
	}
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if bb != bc {
		T = z
		n = l
		goto j
	}
	aG = 2
	T = z + aG
	n = l + aG
j:
	if u(F) <= u(n) {
		aH = n
		goto K
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aH = n + base.B2i32(bd == be)
K:
	f = aH - b
	goto g
A:
	F = ax
	goto B
E:
	aF = 4
	z = y + k + aF
	l = b + k + aF
	goto f
L:
	V = i(u(base.I32_ctz(aK^aJ)) >> 3)
	goto i
G:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aJ != aK {
		goto L
	}
	aL = 4
	aM = b + f
	o = 0
M:
	aN = aM + aL + o
	if u(aI) <= u(aN) {
		goto N
	}
	aO = o + 4
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(D+aL+o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if aP == aQ {
		o = aO
		goto M
	}
	V = i(u(base.I32_ctz(aQ^aP))>>3) + aO
	goto i
N:
	aR = 4
	A = D + o + aR
	q = aM + o + aR
	goto H
}
func Fn65905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, Y, Z, aa, ab, K, a1, ac, ad, a2, L, N, ae, a3, af i
	var O, ag, D, P, a4, ah, a5, ai, h, aj, ak, a6, al, am, an, ao i
	var b, ap, d, aq, e, Q, a7, a8, ar, as, E, at, R, au, av, aw i
	var S, a9, ba, y, ax, F, ay, az, aA, k, aB, aC, aD, aE, aF, z i
	var l, bb, bc, aG, T, n, bd, be, aH, f, G, aI, aJ, aK, aL, aM i
	var o, aN, aO, aP, aQ, aR, A, q, bf, bg, aS, U, r, bh, bi, aT i
	var V, aU, s, C, bj, bk, aV, t, W, bl, bm, aW, g, w, aX, aY i
	var X, aZ i
	var a0, bn, bo j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - x
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	Z = i(1) << (uint(Y) % 32)
	aa = c - Z
	if u(c) < u(aa) {
		goto k
	}
	ab = aa
l:
	K = *I(p.Add(a, v(u(l0))+16))
	a1 = *I(p.Add(a, v(u(l0))+184))
	ac = i(1) << (uint(a1) % 32)
	if u(ac) < u(c-K) {
		goto m
	}
	ad = K
n:
	a2 = *I(p.Add(a, v(u(l0))+24))
	if a2 != 0 {
		goto o
	}
	L = ad
p:
	N = *I(p.Add(a, v(u(l0))+28))
	if u(c) < u(N) {
		goto q
	}
	ae = c
r:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	af = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, v(u(l0))+12))
	ag = af + O
	D = x + O
	P = -1
	a4 = *I(p.Add(a, v(u(l0))+192))
	a0 = base.I64_extend_i32_u(64 - a4)
	ah = *I(p.Add(a, v(u(l0))+92))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	ai = *I(p.Add(a, v(u(l0))+100))
	h = N
s:
	if ae == h {
		goto t
	}
	aj = 2
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(x+h)), 0, 8)))
	ak = ah + base.I32_wrap_i64(j(v(bn*-3523014627193847808)>>(uint(a0)%64)))<<(uint(aj)%32)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+h&i(j(P<<(uint(Y)%32))^j(P))<<(uint(aj)%32))), 0, 4))) = a6
	*I(p.Add(a, u(ak))) = h
	if a5 == 0 {
		h = h + 1
		goto s
	}
t:
	*I(p.Add(a, v(u(l0))+28)) = c
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ah+base.I32_wrap_i64(j(v(bo*-3523014627193847808)>>(uint(a0)%64)))<<2)), 0, 4)))
	if u(al) < u(L) {
		X = 3
		goto c
	}
	am = -3
	an = 4
	ao = 3
	b = l1 + an
	ap = l2 + am
	d = al
	aq = i(1) << (uint(a3) % 32)
	e = ao
u:
	if u(d) < u(O) {
		goto v
	}
	Q = x + d
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q+e+-3)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+am+e)), 0, 4)))
	if a7 != a8 {
		w = e
		goto a
	}
	if u(l1) < u(ap) {
		goto w
	}
	s = l1
	C = Q
x:
	if u(l2+-1) <= u(s) {
		t = s
		W = C
		goto d
	}
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if bj != bk {
		t = s
		W = C
		goto d
	}
	aV = 2
	t = s + aV
	W = C + aV
d:
	if u(l2) <= u(t) {
		aW = t
		goto y
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aW = t + base.B2i32(bl == bm)
y:
	g = aW - l1
b:
	if u(g) <= u(e) {
		w = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + ao - d
	if l1+g == l2 {
		X = g
		goto c
	}
	w = g
a:
	if u(d) <= u(ab) {
		goto e
	}
	aX = aq + -1
	if aX == 0 {
		goto e
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ai+d&i(j(Z)+j(P))<<2)), 0, 4)))
	if u(L) <= u(aY) {
		d = aY
		aq = aX
		e = w
		goto u
	}
	X = w
c:
	return X
k:
	ab = 0
	goto l
m:
	ad = c - ac
	goto n
o:
	L = K
	goto p
q:
	ae = N
	goto r
e:
	return w
z:
	g = i(u(base.I32_ctz(as^ar)) >> 3)
	goto b
v:
	S = af + d
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ba = *I(p.Add(a, u(l1)))
	if a9 != ba {
		w = e
		goto a
	}
	y = S + 4
	ax = b + (ag - y)
	if u(ax) < u(l2) {
		goto A
	}
	F = l2
B:
	ay = F + -3
	if u(ay) <= u(b) {
		z = y
		l = b
		goto f
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if az != aA {
		goto C
	}
	aZ = 8
	k = 0
D:
	aB = l1 + aZ + k
	if u(ay) <= u(aB) {
		goto E
	}
	aC = k + 4
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S+aZ+k)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if aD == aE {
		k = aC
		goto D
	}
	f = i(u(base.I32_ctz(aE^aD))>>3) + aC
g:
	if y+f != ag {
		aU = f
		goto F
	}
	G = b + f
	aI = l2 + -3
	if u(G) < u(aI) {
		goto G
	}
	A = D
	q = G
H:
	if u(l2+-1) <= u(q) {
		U = A
		r = q
		goto h
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if bf != bg {
		U = A
		r = q
		goto h
	}
	aS = 2
	U = A + aS
	r = q + aS
h:
	if u(l2) <= u(r) {
		aT = r
		goto I
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aT = r + base.B2i32(bh == bi)
I:
	V = aT - G
i:
	aU = V + f
F:
	g = aU + 4
	goto b
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	as = *I(p.Add(a, u(l1)))
	if ar != as {
		goto z
	}
	E = 0
J:
	at = x + an + d + E
	R = b + E
	if u(ap) <= u(R) {
		s = R
		C = at
		goto x
	}
	au = E + 4
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if av == aw {
		E = au
		goto J
	}
	g = i(u(base.I32_ctz(aw^av))>>3) + au
	goto b
C:
	f = i(u(base.I32_ctz(aA^az)) >> 3)
	goto g
f:
	if u(F+-1) <= u(l) {
		T = z
		n = l
		goto j
	}
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if bb != bc {
		T = z
		n = l
		goto j
	}
	aG = 2
	T = z + aG
	n = l + aG
j:
	if u(F) <= u(n) {
		aH = n
		goto K
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aH = n + base.B2i32(bd == be)
K:
	f = aH - b
	goto g
A:
	F = ax
	goto B
E:
	aF = 4
	z = y + k + aF
	l = b + k + aF
	goto f
L:
	V = i(u(base.I32_ctz(aK^aJ)) >> 3)
	goto i
G:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aJ != aK {
		goto L
	}
	aL = 4
	aM = b + f
	o = 0
M:
	aN = aM + aL + o
	if u(aI) <= u(aN) {
		goto N
	}
	aO = o + 4
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(D+aL+o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if aP == aQ {
		o = aO
		goto M
	}
	V = i(u(base.I32_ctz(aQ^aP))>>3) + aO
	goto i
N:
	aR = 4
	A = D + o + aR
	q = aM + o + aR
	goto H
}
func Fn66516(m *base.Module, l0 int32) {
	a := m.M
	var d, ap, K, aq, w, x, ar, L, N, as, at, n, au, av, aw, O i
	var o, q, P, Q, R, S, T, ax, r, U, V, W, X, Y, Z, y i
	var b, ay, az, aA, z, A, c, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, f, C, aa, aL, ab, ac, ad, ae, aM, af, ag, g, D, ah, aN i
	var aO, E, aP, aQ, F, ai, aR, G, aS, aT, J, e, aU, aV, l, aj i
	var ak, s, aW, al, am, an, t, aX, aY, ao i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	K = ap
e:
	aq = *I(p.Add(a, v(u(l0))+60))
	w = *I(p.Add(a, v(u(l0))+108))
	x = aq - (K + w)
	ar = *I(p.Add(a, v(u(l0))+44))
	if u(w) < u(d+-262+ar) {
		Z = w
		y = x
		goto f
	}
	L = d - x
	if L == 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+56))
	base.MemoryCopy(m, N, N+d, L)
g:
	as = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, v(u(l0))+112)) = as - d
	at = *I(p.Add(a, v(u(l0))+108))
	n = at - d
	*I(p.Add(a, v(u(l0))+108)) = n
	au = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = au - d
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5812, 4)))
	if u(av) <= u(n) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+v(k[56]))) = n
h:
	aw = *I(p.Add(a, v(u(l0))+68))
	O = *I(p.Add(a, v(u(l0))+76))
	o = *I(p.Add(a, v(u(l0))+44))
	q = aw + O<<1 + -2
	P = O
i:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	R = Q - o
	if u(Q) < u(R) {
		goto j
	}
	S = R
k:
	*H(p.Add(a, u(q))) = h(S)
	T = P + -1
	if T != 0 {
		q = q + -2
		P = T
		goto i
	}
	ax = *I(p.Add(a, v(u(l0))+64))
	r = ax + o<<1 + -2
	U = o
l:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	W = V - o
	if u(V) < u(W) {
		goto m
	}
	X = W
n:
	*H(p.Add(a, u(r))) = h(X)
	Y = U + -1
	if Y != 0 {
		r = r + -2
		U = Y
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5832, 4))) = 1
	Z = n
	y = x + d
f:
	b = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if ay == 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+56))
	aA = *I(p.Add(a, v(u(l0))+116))
	z = az + Z + aA
	A = *I(p.Add(a, v(u(b))+4))
	if u(A) < u(y) {
		goto o
	}
	c = y
p:
	if c == 0 {
		goto q
	}
	*I(p.Add(a, v(u(b))+4)) = A - c
	if c == 0 {
		goto r
	}
	aB = *I(p.Add(a, u(b)))
	base.MemoryCopy(m, z, aB, c)
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 24, 4)))
	switch aD + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	aI = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = aI + c
	aJ = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = aJ + c
q:
	aK = *I(p.Add(a, v(u(l0))+116))
	f = c + aK
	*I(p.Add(a, v(u(l0))+116)) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5812, 4)))
	if u(C+f) < 3 {
		goto c
	}
	aa = *I(p.Add(a, v(u(l0))+56))
	aL = *I(p.Add(a, v(u(l0))+108))
	ab = aL - C
	ac = aa + ab
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*I(p.Add(a, v(u(l0))+72)) = ad
	ae = *I(p.Add(a, v(u(l0))+88))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+1)), 0, 1))))
	af = *I(p.Add(a, v(u(l0))+84))
	ag = i(j(ad<<(uint(ae)%32))^j(aM)) & af
	*I(p.Add(a, v(u(l0))+72)) = ag
	g = ab
	D = C
	ah = ag
u:
	if D == 0 {
		goto c
	}
	aN = *I(p.Add(a, v(u(l0))+64))
	aO = *I(p.Add(a, v(u(l0))+52))
	E = 1
	aP = *I(p.Add(a, v(u(l0))+68))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+2+g)), 0, 1))))
	F = i(j(ah<<(uint(ae)%32))^j(aQ)) & af
	ai = aP + F<<(uint(E)%32)
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aN+aO&g<<(uint(E)%32))), 0, 2))) = h(aR)
	G = D + -1
	*I(p.Add(a, v(u(l0))+v(k[56]))) = G
	*I(p.Add(a, v(u(l0))+72)) = F
	*H(p.Add(a, u(ai))) = h(g)
	if 2 < u(f+G) {
		g = g + E
		D = G
		ah = F
		goto u
	}
c:
	if 261 < u(f) {
		goto a
	}
	aS = *I(p.Add(a, u(l0)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	if aT != 0 {
		K = f
		goto e
	}
a:
	J = *I(p.Add(a, v(u(l0))+60))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5828, 4)))
	if u(J) <= u(e) {
		goto d
	}
	aU = *I(p.Add(a, v(u(l0))+116))
	aV = *I(p.Add(a, v(u(l0))+108))
	l = aU + aV
	if u(l) <= u(e) {
		goto v
	}
	aj = J - l
	ak = 258
	if u(aj) < u(ak) {
		goto w
	}
	s = ak
x:
	if s == 0 {
		goto y
	}
	aW = *I(p.Add(a, v(u(l0))+56))
	base.MemoryFill(m, aW+l, i(0), s)
y:
	ao = s + l
z:
	*I(p.Add(a, v(u(l0))+v(k[57]))) = ao
d:
	return
j:
	S = 0
	goto k
m:
	X = 0
	goto n
o:
	c = A
	goto p
t:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	aH = Fn66510(m, aG, z, c)
	a = m.M
	*I(p.Add(a, v(u(b))+48)) = aH
	goto b
s:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	aF = Fn66508(m, aE, z, c)
	a = m.M
	*I(p.Add(a, v(u(b))+48)) = aF
	goto b
v:
	al = l + 258
	if u(al) <= u(e) {
		goto d
	}
	am = al - e
	an = J - e
	if u(am) < u(an) {
		goto A
	}
	t = an
B:
	if t == 0 {
		goto C
	}
	aX = *I(p.Add(a, v(u(l0))+56))
	base.MemoryFill(m, aX+e, i(0), t)
C:
	aY = *I(p.Add(a, v(u(l0))+v(k[57])))
	ao = aY + t
	goto z
w:
	s = aj
	goto x
A:
	t = am
	goto B
}
