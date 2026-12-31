package p199

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p198"
	"sync/atomic"
	p "unsafe"
)

func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, z, b, A, B, n, C, o, D, E, e, F, G, H, q, J i
	var K, r, L, N, O, k, P, c, Q, R, d, S, T, U, l, V i
	var W, X, Y, Z, s, aa, ab, ac, ad, ae, t, w, x, af, f, g i
	var h, ag, ah, ai, aj, y i
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = j
	if l1 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531707, 5523, 375860)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 80, 786691, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	y = j
f:
	m.G0 = b + 16
	return y
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 560, 4)))
	e = Fn3352(m, D, l1, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn2946(m, e, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 1 {
		goto b
	}
	q = 0
	J = Fn2947(m, e, q, b+8, q, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 1 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	if r == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(b))+8))
	if L != 0 {
		goto g
	}
b:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 531707, 5532, 375860)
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
	t = k
	w = 0
h:
	f = 0
	g = t
	h = w
c:
	ag = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, g, ag, 531707, 5567)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn3734(m, h, 531707, 5568)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn3351(m, e)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		y = f
		goto f
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	af = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = af
	f = 1
	g = x
	h = 0
	goto c
g:
	c = Fn3730(m, r, 531707, 5536)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+8))
	d = Fn3730(m, R, 531707, 5537)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if d != 0 {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 531707, 5539, 375860)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 80, 524303, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = l
	g = c
	h = d
	goto c
j:
	W = Fn2947(m, e, d, b+8, c, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < W {
		goto k
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 531707, 5544, 375860)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 47, 108, s, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 0
	g = c
	h = d
	goto c
k:
	if l4 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4))) = c
		ab = *I(p.Add(a, v(u(b))+12))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4))) = ab
		x = 0
		goto d
	}
	ac = *I(p.Add(a, v(u(b))+12))
	ad = Fn173(m, l0, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		x = c
		goto d
	}
	t = c
	w = d
	goto h
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, S, T, q, U, B, C, d, D, V, W, r, e, X, Y i
	var E, F, G, s, Z, aa, ab, ac, ad, t, ae, af, ag, c, ah, f i
	var w, ai, aj, ak, al, am, H, x, J, K, an, y, ao, z, ap, L i
	var aq, N, ar, as, A, g, at, O, au, av, aw, ax, ay, az, P, aA i
	var aB, Q, h, j, l, n, o, aC, aD, aE i
	_ = aC
	R = m.G0
	b = R - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l2
	if l0|l1 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 528599, 36, 355153)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 20, 786690, q, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = 0
	h = 1
	j = q
	l = l3
	n = B
	o = B
b:
	aC = Fn3496(m, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn388(m, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.G0 = b + 32
	return j | h&base.B2i32(l != 0)
e:
	if l2 != 0 {
		d = l2
		goto c
	}
	if l3 == 0 {
		d = l2
		goto c
	}
	C = 84345
	*I(p.Add(a, v(u(b))+28)) = C
	d = C
c:
	if d != 0 {
		goto f
	}
	F = 0
g:
	if F != 0 {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	G = 1
	s = 0
	h = G
	j = s
	l = G
	n = s
	o = s
	goto b
a:
	return 0
j:
	if l3 != 0 {
		goto k
	}
	w = 98
l:
	if l0 == 0 {
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn391(m, c, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	H = ak
	x = ai
n:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = Fn3503(m, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if K != 0 {
		goto o
	}
	y = w
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	if ao == 38 {
		goto q
	}
	z = y | 8
r:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	if ap == 38 {
		goto s
	}
	L = z | 4
t:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = aq | L
	N = 0
	ar = Fn3496(m, J)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	g = N
u:
	at = *I(p.Add(a, v(u(b))+20))
	if u(at) <= u(g) {
		goto v
	}
	O = ag + g<<3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = av
	aw = *I(p.Add(a, v(u(b))+16))
	ax = *I(p.Add(a, v(u(b))+12))
	ay = Fn381(m, c, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = 1
	A = A + base.B2i32(ay < P)
	g = g + P
	goto u
d:
	f = 0
	h = 1
	j = f
	l = f
	n = f
	o = f
	goto b
h:
	ac = *I(p.Add(a, v(u(b))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17636744, 4)))
	t = ad + ac*12
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = af
	ag = *I(p.Add(a, v(u(t))+4))
	c = Fn385(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	goto d
f:
	D = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17636748, 4)))
	W = *I(p.Add(a, k[0]))
	r = W
	e = D
w:
	if V == e {
		E = D
		goto x
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = Fn9471(m, X, d)
	a = m.M
	if Y != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	E = 1
x:
	F = E
	goto g
y:
	r = r + 12
	e = e + 1
	goto w
i:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 528599, 44, 355153)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = d
	Fn2574(m, 20, 113, 173533, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
k:
	w = 2
	goto l
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn392(m, c, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = l1
	x = al
	goto n
o:
	y = w | 16
	goto p
q:
	z = y
	goto r
s:
	L = z
	goto t
v:
	aA = Fn386(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = 0
	h = base.B2i32(K == N)
	j = base.B2i32(A|base.B2i32(aA == Q) == Q)
	l = l3
	n = c
	o = ar
	goto b
}
func Fn534(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, z, e, ae, af, ag, k, ah, A, ai, C, aj, c, f, ak i
	var al, D, am, E, an, F, ao, ap, d, g, G, K, h, L, N, O i
	var l, P, Q, n, R, aq, S, o, ar, as, at, T, q, au, r, s i
	var U, t, w, V, av, W, x, X, aw, ax, Y, ay, Z, az, aa, ab i
	var aA, aB, y, aC, ac i
	var aD j
	ad = m.G0
	b = ad - 16
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	Fn3734(m, af, 531720, 3506)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 8))) = 0
	k = ae & 196608
	ah = *I(p.Add(a, v(u(l0))+60))
	if ah != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if A == 0 {
		goto c
	}
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	g = ai
f:
	G = 0
	K = l0 + 712
	aD = *J(p.Add(a, v(u(l0))+1984))
	h = base.I32_wrap_i64(j(v(aD&4194304)>>22)) | base.B2i32(k != G)
	if h != 0 {
		goto j
	}
	L = K
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+720))
	if h != 0 {
		goto l
	}
	l = O
m:
	if h != 0 {
		goto n
	}
	P = b + 12
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if h != 0 {
		goto p
	}
	n = g
q:
	R = Fn535(m, l0, G, N, l, Q, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if R != 0 {
		goto r
	}
	S = 0
	T = S
	q = S
s:
	*I(p.Add(a, v(u(l0))+3756)) = q
	*I(p.Add(a, v(u(l0))+3752)) = T
	au = *I(p.Add(a, v(u(l0))+184))
	r = z
	s = au
t:
	if s != 0 {
		goto u
	}
	U = 0
	t = U
	w = U
	V = q
v:
	if u(V) <= u(w) {
		ac = 1
		goto g
	}
	av = *I(p.Add(a, v(u(l0))+3752))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(av+t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	X = *I(p.Add(a, v(u(l0))+12))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 1))))
	if ax&8 != 0 {
		goto d
	}
	Y = *I(p.Add(a, u(X)))
	if Y < 772 {
		goto d
	}
	if Y == 65536 {
		goto d
	}
	ay = *I(p.Add(a, v(u(W))+20))
	if ay == 6 {
		goto e
	}
d:
	Z = z + x<<2
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if az != 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	if u(x) <= 8 {
		goto w
	}
	y = 0
h:
	if y != 0 {
		goto e
	}
	*I(p.Add(a, u(Z))) = 258
e:
	aC = *I(p.Add(a, v(u(l0))+3756))
	t = t + 4
	w = w + 1
	V = aC
	goto v
b:
	return 0
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if C == 0 {
		goto x
	}
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = C
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
		g = aj
		goto f
	}
x:
	c = b + 12
	f = *I(p.Add(a, v(u(l0))+1768))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 18, 2))))
	switch ak & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	al = *I(p.Add(a, v(u(l0))+60))
	if al != 0 {
		goto i
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if D == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = D
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	d = am
a:
	g = d
	goto f
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370524
	d = 1
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 1
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 2
	goto a
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if E != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = E
		an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
		d = an
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ao
	ap = *I(p.Add(a, v(u(F))+832))
	d = ap
	goto a
g:
	m.G0 = b + 16
	return ac
r:
	o = Fn3730(m, R<<2, 531720, 3531)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if o != 0 {
		goto B
	}
	ac = 0
	goto g
j:
	L = b + 12
	goto k
l:
	l = g
	goto m
n:
	P = K
	goto o
p:
	n = O
	goto q
B:
	as = Fn535(m, l0, o, N, l, Q, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	T = o
	q = as
	goto s
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	r = r + 4
	s = s + -1
	goto t
w:
	ab = Fn222(m, x, aa)
	a = m.M
	if ab == 0 {
		y = 1
		goto h
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 880, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	y = base.B2i32(aA&aB != 0)
	goto h
}
func Fn930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, w, c, x, g, y, h, z, A, C, D, E, j, F, G, H i
	var k, J, K, L, N, O, P, Q, R, S, T, U, l, V, W, X i
	var Y, Z, aa, n, ab, ac, o, ad, q, ae, af, ag, ah, ai, aj, r i
	var e, ak, al, s, t, am, an, ao, ap, aq, ar, as, d i
	f = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if g == f {
		goto c
	}
	if l1 != 22 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if y&1 != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(h) < 4 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+168))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	C = *I(p.Add(a, v(u(l0))+156))
	D = m.T0[g].(func(*base.Module, i, i, i, i, i) i)(m, A, h, c+8, c+4, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	j = *I(p.Add(a, v(u(c))+4))
	if u(j) < 4 {
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+168))
	G = Fn1491(m, F, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(c))+4))
	if k == 0 {
		goto g
	}
	J = *I(p.Add(a, v(u(l0))+168))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = *I(p.Add(a, v(u(c))+8))
	base.MemoryCopy(m, K, L, k)
g:
	N = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l0))+176)) = N
	O = *I(p.Add(a, v(u(l0))+168))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, v(u(l0))+172)) = P + 4
	Q = *I(p.Add(a, v(u(l0))+156))
	R = *I(p.Add(a, v(u(l0))+152))
	m.T0[R].(func(*base.Module, i))(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(l0))+160)))
	U = T | 1
	*B(p.Add(a, v(u(l0))+160)) = b(U)
c:
	l = -1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	Y = *I(p.Add(a, v(u(l0))+176))
	Z = Fn622(m, l0, l1, W+X, Y, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		d = l
		goto b
	}
	if l1 != 22 {
		goto f
	}
	n = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 1))))
	if ac&8 != 0 {
		goto d
	}
	o = *I(p.Add(a, u(n)))
	if o < 772 {
		goto d
	}
	if o == 65536 {
		goto d
	}
	ad = *I(p.Add(a, v(u(l0))+116))
	q = ad + -37
	if 10 < u(q) {
		goto d
	}
	if i(1)<<(uint(q)%32)&1537 != 0 {
		goto f
	}
d:
	ae = *I(p.Add(a, v(u(l0))+168))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	ag = *I(p.Add(a, v(u(l0))+180))
	ah = *I(p.Add(a, v(u(c))+12))
	ai = Fn138(m, l0, af+ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		d = l
		goto b
	}
f:
	r = *I(p.Add(a, v(u(l0))+176))
	e = *I(p.Add(a, v(u(c))+12))
	if r != e {
		goto h
	}
	ak = i(*B(p.Add(a, v(u(l0))+160)))
	al = ak & 254
	*B(p.Add(a, v(u(l0))+160)) = b(al)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if s != 0 {
		goto i
	}
	d = 1
b:
	m.G0 = c + 16
	return d
e:
	d = -1
	goto b
a:
	return 0
h:
	*I(p.Add(a, v(u(l0))+176)) = r - e
	as = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+180)) = as + e
	d = 0
	goto b
i:
	t = 1
	am = *I(p.Add(a, v(u(l0))+36))
	an = *I(p.Add(a, v(u(l0))+168))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ap = *I(p.Add(a, v(u(l0))+180))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[s].(func(*base.Module, i, i, i, i, i, i, i))(m, t, am, l1, ao, ap+e, x, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn1034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, b, n, f, o, q, e, r, z, A, C, D, E, F, G i
	var H, J, K, L, s, g, h, j, t, N, w, O, P, k, Q, R i
	var S, l, T, U, V, W, X, Y, x, Z, aa, ab, ac, ad, c i
	d = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	*I(p.Add(a, v(u(b))+40)) = d
	*I(p.Add(a, v(u(b))+28)) = d
	*I(p.Add(a, v(u(b))+24)) = d
	if l1 == d {
		c = d
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 6 < u(n) {
		goto d
	}
	f = 1
	if f<<(uint(n)%32)&70 == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		s = f
		goto e
	}
	q = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if e == q {
		g = l1
		h = f
		j = q
		goto f
	}
	r = 0
	z = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 14, b+44, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	C = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 16, b+44, l0, b+28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 17, b+44, l0, b+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+44))
	g = G
	h = 0
	j = e
f:
	t = Fn1124(m, g, b+40, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t < 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(b))+40))
	if w != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 524492, 79, 240966)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 13, 524301, k, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 48
	return c
e:
	g = l1
	h = s
	j = 0
	goto f
d:
	s = 1
	goto e
c:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 524492, 98, 240966)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(b))+16)) = K
	Fn2574(m, 13, 100, 173506, b+16)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = r
		goto b
	}
a:
	return 0
h:
	*I(p.Add(a, v(u(b))+36)) = w
	R = *I(p.Add(a, v(u(b))+28))
	S = *I(p.Add(a, v(u(b))+24))
	l = Fn1115(m, 0, b+36, t, l0, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = l
	U = *I(p.Add(a, v(u(b))+40))
	Fn3734(m, U, 524492, 84)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.B2i32(l == 0)|h != 0 {
		c = l
		goto b
	}
	W = *I(p.Add(a, v(u(b))+44))
	X = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, 15, b+32, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+32))
	if X != 0 {
		c = x
		goto b
	}
	Fn1129(m, x, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 524492, 91, 240966)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, u(b))) = ac
	Fn2574(m, 13, 100, 173506, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, b, r, s, t, e, h, d, j, C, D, E, F, k, G, f i
	var H, J, K, L, l, N, O, P, Q, n, R, T, U, V, W, g i
	var w, X, Y, Z, aa, o, ab, x, ac, y, ad, ae, q, af, z, c i
	A = m.G0
	b = A - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	s = 1
	t = l3 & s
	h = l2
	j = r
	e = h
	d = j
e:
	if e < 1 {
		goto f
	}
	if e == 1 {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C != 0 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if D != 0 {
		goto c
	}
	if t == 0 {
		goto g
	}
	z = d + 2
h:
	*I(p.Add(a, u(l1))) = z
	c = 1
b:
	m.G0 = b + 16
	return c
f:
	if t == 0 {
		z = d
		goto h
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 530909, 1133, 97455)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 13, 137, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = q
	goto b
c:
	f = 0
	H = Fn1119(m, b+8, f, f, b+6, b+7, b+12, e, -1, f, f, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 530909, 1116, 97455)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, 524554, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = l
	goto b
g:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 530909, 1107, 97455)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 13, 159, k, k)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = k
		goto b
	}
a:
	return 0
i:
	O = i(*B(p.Add(a, v(u(b))+7)))
	if O == 0 {
		goto j
	}
	if u(l4) < 5 {
		goto k
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 530909, 1123, 97455)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 13, 197, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = n
	goto b
d:
	y = *I(p.Add(a, v(u(b))+12))
	h = e + d - y
	j = y
	e = h
	d = j
	goto e
j:
	g = *I(p.Add(a, v(u(b))+8))
	if g == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = Fn1493(m, l0, w+g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 530909, 1146, 537424)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 13, 524295, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = o
	goto b
k:
	T = *I(p.Add(a, v(u(b))+8))
	U = i(*S(p.Add(a, v(u(b))+6)))
	V = Fn1121(m, l0, b+12, T, U, l4+s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	c = 0
	goto b
l:
	x = *I(p.Add(a, v(u(b))+12))
	if g == 0 {
		goto m
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	base.MemoryCopy(m, ac+w, x, g)
m:
	*I(p.Add(a, v(u(b))+12)) = x + g
	goto d
}
func Fn1673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, P, Q, x, y, z, A, l, e, B, f, n, o, R, C i
	var S, T, D, E, g, h, F, G, H, J, d, q, r, k, c, s i
	var t, w, U, V, W, X, Y, Z, aa, ab, K, ac, L, ad, N i
	O = m.G0
	b = O - 16
	m.G0 = b
	P = Fn1370(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	if P != 0 {
		x = i(1) << (uint(l4) % 32)
		if 3 < u(l4) {
			D = 0
			if D < l1 {
				E = l1
			} else {
				E = D
			}
			g = l4 + -2
			h = l3 >> (uint(g) % 32)
			if h != 0 {
				F = 0
			} else {
				F = -1
			}
			if h == 3 {
				G = -1
			} else {
				G = 0
			}
			if h == 2 {
				H = -1
			} else {
				H = 0
			}
			if h == 1 {
				J = -1
			} else {
				J = 0
			}
			d = 2
			q = i(1) << (uint(g) % 32)
			r = l2
			k = 0
			for {
				if k == E {
					break
				}
				c = r
				s = q
				t = i(j(q)+j(i(-1))) & l3
				w = 0
				for {
					if s == 0 {
						break
					}
					U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
					V = *I(p.Add(a, v(u(b))+12))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(c+q<<(uint(d)%32))), 0, 4)))
					*I(p.Add(a, v(u(b))+12)) = J
					X = *I(p.Add(a, v(u(b))+12))
					Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+d<<(uint(g)%32)<<(uint(d)%32))), 0, 4)))
					*I(p.Add(a, v(u(b))+12)) = H
					Z = *I(p.Add(a, v(u(b))+12))
					aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(3)<<(uint(g)%32)<<(uint(d)%32))), 0, 4)))
					*I(p.Add(a, v(u(b))+12)) = G
					ab = *I(p.Add(a, v(u(b))+12))
					if t != 0 {
						K = 0
					} else {
						K = -1
					}
					*I(p.Add(a, v(u(b))+12)) = K
					ac = *I(p.Add(a, v(u(b))+12))
					L = -1
					c = c + 4
					s = s + L
					t = t + L
					w = ac&(X&W|V&U|Z&Y|ab&aa) | w
					continue
					break
				}
				ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(ad+k<<2)), 0, 4))) = w
				r = r + x<<(uint(d)%32)
				k = k + 1
				continue
				break
			}
		} else {
			y = 0
			if y < l1 {
				z = l1
			} else {
				z = y
			}
			A = x << 2
			l = l2
			e = 0
			for {
				if e == z {
					break
				}
				B = 0
				f = B
				n = l3
				o = B
				for {
					if A == f {
						break
					}
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 4)))
					if n != 0 {
						C = 0
					} else {
						C = -1
					}
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = C
					S = *I(p.Add(a, v(u(b))+12))
					f = f + 4
					n = n + -1
					o = R&S | o
					continue
					break
				}
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(T+e<<2)), 0, 4))) = o
				l = l + A
				e = e + 1
				continue
				break
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
		N = 1
	} else {
		N = 0
	}
	m.G0 = b + 16
	return N
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, C, h, r, l, s, d, c, D, E, F, e, G, H, t i
	var w, J, x, K, L, N, O, n, P, y, Q, R, S, T, k, U i
	var z, V, W, X, Y, f, Z, aa, ab, o, ac, q i
	A = m.G0
	g = A - 16
	m.G0 = g
	if l6 != 0 {
		goto i
	}
	h = 0
j:
	if l2 != 0 {
		goto k
	}
	if l3 != -1 {
		goto c
	}
	if l4 != 0 {
		goto c
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = r
	q = 1
g:
	m.G0 = g + 16
	return q
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 48, 4)))
	h = C
	goto j
c:
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 530238, 98, 447040)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 3, 118, o, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = o
	goto g
k:
	if l2 < 0 {
		goto c
	}
	if l2 != 1 {
		goto l
	}
	if 0 < l3 {
		goto c
	}
l:
	l = 0
	s = l2 + 7
	d = i(u(s) >> 3)
	c = Fn3730(m, d, 530238, 45)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		f = l
		goto b
	}
	if l0 == 0 {
		goto m
	}
	E = Fn4478(m, h, c, d, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		f = l
		goto b
	}
	if l0 != 1 {
		goto d
	}
	e = 0
n:
	if d == e {
		goto d
	}
	G = Fn4483(m, h, g+15, 1, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 1 {
		goto o
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))))
	if e == 0 {
		goto h
	}
	if -1 < base.I32_extend8_s(t) {
		goto h
	}
	w = c + e
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+-1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(J)
e:
	e = e + 1
	goto n
b:
	Fn3736(m, c, d, 530238, 93)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		q = f
		goto g
	}
a:
	return 0
d:
	n = s & 7
	if -1 < l3 {
		goto p
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = P
f:
	U = k & i(j(i(510)<<(uint(n)%32))^j(i(-1)))
	*B(p.Add(a, u(c))) = b(U)
	if l4 == 0 {
		goto q
	}
	z = c + d + -1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	W = V | 1
	*B(p.Add(a, u(z))) = b(W)
q:
	X = Fn1374(m, c, d, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = base.B2i32(X != 0)
	goto b
m:
	N = Fn4483(m, h, c, d, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 1 {
		f = l
		goto b
	}
	goto d
o:
	f = 0
	goto b
h:
	x = t & 255
	if !(41 < u(x)) {
		K = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(K)
		goto e
	}
	if 83 < u(x) {
		goto e
	}
	L = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(L)
	goto e
p:
	if l3 == 0 {
		goto r
	}
	y = 1
	if l2&7 != y {
		goto s
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	R = Q | 128
	*B(p.Add(a, v(u(c))+1)) = b(R)
	k = y
	goto f
r:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = i(j(T) | j(i(1)<<(uint(n)%32)))
	goto f
s:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = i(j(S) | j(i(3)<<(uint(n+-1)%32)))
	goto f
}
func Fn2745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, j, C, D, E, F, G, k, H, J, K, l, e, L i
	var N, O, P, Q, n, R, S, T, o, V, q, W, X, Y, Z, r i
	var aa, ab, ac, f, ad, s, g, ae, t, h, w, af, b, x, ag, ah i
	var ai, aj, ak, al, y, am, c i
	_, _, _ = J, N, ab
	if l1 == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 530709, 1783, 23368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 111, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if D == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	if E != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 530709, 1791, 23368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 190, k, k)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return 0
	}
a:
	return 0
b:
	return c
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q == 0 {
		goto d
	}
	W = Fn2429(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 530709, 1819, 23368)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 6, 524326, r, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
i:
	J = Fn2710(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, i(156))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	if e == l {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if L != 0 {
		goto e
	}
	N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4))), base.Ui32(i(1))))
e:
	O = *I(p.Add(a, v(u(l1))+148))
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 120, 4)))
	n = m.T0[Q].(func(*base.Module, i) i)(m, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+148)) = n
	if n != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 530709, 1807, 23368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 190, o, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
d:
	ab = Fn2710(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, i(156))
	f = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if ad == 0 {
		b = f
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if s == 0 {
		b = f
		goto c
	}
	g = Fn3730(m, s, 530709, 1828)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = g
	if g != 0 {
		goto j
	}
	t = 0
	*I(p.Add(a, u(l0))) = t
	return t
c:
	x = 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if ag&4 == 0 {
		c = x
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, l1, 8, 0, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		c = x
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 530709, 1839, 23368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 6, 134, y, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = 0
	goto b
j:
	h = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	if w == 0 {
		b = h
		goto c
	}
	af = *I(p.Add(a, v(u(l1))+100))
	base.MemoryCopy(m, g, af, w)
	b = h
	goto c
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, A, B, C, D, s, E, F, o, c, d, e, j, G i
	var H, J, K, L, N, O, P, Q, R, S, T, V, W, X, Y, Z i
	var aa, ab, ac, ad, f, g, h, q, r, k, l, n, ae, af, t, ag i
	var w, ah, x i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn3731(m, 60, 529822, 33)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	A = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(A))
	B = Fn3937(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto f
	}
	Fn3734(m, b, 529822, 41)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
e:
	k = 524294
	l = 58
	n = 0
c:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn2573(m, 529822, l, 300525)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	t = 0
	Fn2574(m, 6, k, t, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	w = n
g:
	Fn2913(m, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	x = 0
h:
	return x
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	s = Fn3507(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = s
	if s == 0 {
		w = b
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+8)) = F
	o = 0
	c = o
	d = o
	e = o
	j = y
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	switch G {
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
	default:
		f = c
		g = d
		h = e
	}
a:
	c = f
	d = g
	e = h
	j = j + 8
	goto i
j:
	q = 193
	r = 142
	if d != 4 {
		k = q
		l = r
		n = b
		goto c
	}
	if e&-3 != 0 {
		k = q
		l = r
		n = b
		goto c
	}
	if c&-3 == 0 {
		x = b
		goto h
	}
	k = q
	l = r
	n = b
	goto c
d:
	f = c + 1
	g = d
	h = e
	goto a
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if ac != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = ad
	goto d
q:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if aa != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = ab
	goto d
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if Y != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+56)) = Z
	f = c
	g = d
	h = e + 1
	goto a
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if W != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = X
	f = c
	g = d
	h = e + 1
	goto a
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if T != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = V
	f = c
	g = d
	h = e
	goto a
o:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if R != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = S
	f = c
	g = d + 1
	h = e
	goto a
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if P != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+32)) = Q
	f = c
	g = d + 1
	h = e
	goto a
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if N != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = O
	f = c
	g = d
	h = e
	goto a
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if K != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = L
	f = c
	g = d + 1
	h = e
	goto a
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if H != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = J
	f = c
	g = d + 1
	h = e
	goto a
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, o, D, t, g, E, F, G, h, c, H, e, f i
	var J, w, q, K, L, N, O, x, P, j, Q, y, R, k, l, S i
	var T, U, V, W, X, r, Y, Z, s, aa, ab, ac, n i
	_ = ab
	z = m.G0
	d = z - 32
	m.G0 = d
	if l0 != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 524769, 314, 150148)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 786690, o, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
h:
	t = 0
	g = Fn3747(m, l2, 524769, 318)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		n = t
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = Fn9564(m, F)
	a = m.M
	if base.B2i32(G == 0) == 0 {
		goto i
	}
	h = l1
	c = g
c:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if H != 0 {
		goto j
	}
	e = h
	f = g
d:
	if u(f) < u(c) {
		goto k
	}
	s = e
e:
	aa = *I(p.Add(a, v(u(l0))+8))
	ab = Fn9562(m, aa)
	a = m.M
	Fn3734(m, g, 524769, 381)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		n = s
		goto b
	}
a:
	return 0
i:
	Fn3734(m, g, 524769, 322)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = t
	goto b
l:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 524769, 342, 150148)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 15, 117, r, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = r
	goto e
f:
	s = 0
	goto e
g:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 524769, 352, 150148)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = l2
	*I(p.Add(a, v(u(d))+20)) = l
	*I(p.Add(a, v(u(d))+16)) = c
	Fn2574(m, 15, 118, 1475544, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
j:
	x = Fn9470(m, c, l3)
	a = m.M
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if P == l3&255 {
		goto m
	}
	j = 0
n:
	if j != 0 {
		goto o
	}
	Q = Fn9478(m, c)
	a = m.M
	k = c + Q
p:
	l = Fn3536(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h != 0 {
		goto q
	}
	h = l
	c = k
	goto c
r:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 524769, 371, 150148)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, u(d))) = q
	Fn2574(m, 15, 786691, 495165, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
k:
	J = Fn9478(m, f)
	a = m.M
	w = f + J + 1
	q = Fn3545(m, l0, e, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		e = q
		f = w
		goto d
	}
	if q == e {
		f = w
		goto d
	}
	goto r
o:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(y)
	R = i(*B(p.Add(a, u(c))))
	if R == y {
		goto l
	}
	k = j + 1
	goto p
m:
	j = x
	goto n
q:
	if l == 0 {
		c = k
		goto c
	}
	if l == h {
		c = k
		goto c
	}
	goto g
	goto g
}
func Fn4568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, C, D, E, n, F, b, G, H, K, L, N, O, P, o, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, q, ak, r, s, al, f, t, w, am, c, e, an, ao i
	var ap, aq, g, h, ar, as, at, d, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, x, y, aF, aG, z, aH, A, aI, aJ, B, aK, aL, k i
	var aM i
	var aN, aO j
	_ = ap
	l = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if C != 0 {
		n = 1
		goto g
	}
	D = Fn4603(m, l0)
	a = m.M
	E = Fn4662(m)
	a = m.M
	n = base.B2i32(D != E)
g:
	if n != 0 {
		k = l
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+4))
	b = Fn4604(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		k = l
		goto d
	}
	if l1&3 == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	K = Fn4569(m, b+20, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	O = Fn4569(m, b+24, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
h:
	o = l1 & 1
	if o == 0 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	R = Fn4569(m, b+28, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	U = Fn4569(m, b+32, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	X = Fn4569(m, b+36, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aa = Fn4569(m, b+40, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ad = Fn4569(m, b+44, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ag = Fn4569(m, b+48, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
i:
	ai = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = aj
	q = 68
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4))) = ak
	r = 60
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = aN
	aO = *J(p.Add(a, v(u(l0))+52))
	*J(p.Add(a, v(u(b))+52)) = aO
	if o == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+76))
	if s != 0 {
		goto j
	}
	f = -1
k:
	if f < 1 {
		goto c
	}
	t = 0
	w = Fn4781(m, t, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+76)) = w
	if w == 0 {
		goto b
	}
	c = t
l:
	if f == c {
		goto m
	}
	e = Fn3731(m, 20, 530166, 524)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	ao = *I(p.Add(a, v(u(b))+76))
	ap = Fn4792(m, ao, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+76))
	h = 0
	if g == h {
		d = h
		goto e
	}
	if c < 0 {
		d = h
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ar <= c {
		d = 0
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+c<<2)), 0, 4)))
	d = at
e:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	av = Fn4569(m, e, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ay = Fn4569(m, e+4, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aB = Fn4569(m, e+8, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = c + 1
		goto l
	}
b:
	Fn4602(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 0
d:
	return k
a:
	return 0
c:
	x = *I(p.Add(a, v(u(l0))+72))
	if x == 0 {
		goto f
	}
	y = Fn4555(m, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+72)) = y
	aG = *I(p.Add(a, v(u(l0))+72))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	if z == 0 {
		goto f
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if aH != 0 {
		goto f
	}
	A = Fn1207(m, z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4))) = A
	if A == 0 {
		goto b
	}
f:
	B = 80
	aK = Fn3574(m, 9, b+B, l0+B)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
	k = b
	goto d
j:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	f = al
	goto k
m:
	aD = Fn4651(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, c, aj, aX, aY, f, H, ak, al, aZ, l, a0, J, am, an, K i
	var h, L, n, ao, ap, aq, ar, z, A, as, at, a1, a2, a3, au, N i
	var O, av, aw, ax, ay, g, o, a4, az, aA, P, Q, R, aB, aC, aD i
	var q, T, U, C, D, r, s, t, V, aE, E, aF, aG, k, F, a5 i
	var w, aH, W, aI, a6, X, aJ, G, a7, x, Y, a8, aK, Z, aa, aL i
	var ab, aM, aN, a9, e, ba, ac, ad, ae, d, bb, bc, aO, aP, bd, be i
	var bf, af, ag, bg, bh, bi, bj, y, aQ, aR, bk, bl, aS, ah, bm, bn i
	var aT, bo, bp, aU, aV, bq, ai i
	aW = m.G0
	c = aW - 2096
	m.G0 = c
	aj = -1
	if l1 == 0 {
		ai = aj
		goto c
	}
	aX = Fn3778(m, c+20, l1, l2, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		ai = aj
		goto c
	}
	f = l0
	H = 1
j:
	ak = 46
	al = Fn9470(m, f, ak)
	a = m.M
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if aZ == ak {
		goto k
	}
	l = 0
l:
	if l == 0 {
		goto m
	}
	J = l - f
n:
	am = 1409295
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if an != 0 {
		goto o
	}
	as = am
	at = 0
p:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if at-a1 == 0 {
		goto q
	}
	a2 = Fn3792(m, c+20, f, J)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		goto r
	}
	au = 0
s:
	ah = au
t:
	if l == 0 {
		goto u
	}
	bm = Fn3788(m, c+20, 46, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm != 0 {
		goto v
	}
	aT = 0
w:
	f = l + 1
	H = aT
	goto j
c:
	m.G0 = c + 2096
	return ai
b:
	return 0
f:
	Fn3797(m, c+20)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	ai = aV
	goto c
u:
	bo = Fn3788(m, c+20, 0, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto x
	}
	aU = 0
y:
	aV = aU
	goto f
m:
	a0 = Fn9478(m, f)
	a = m.M
	J = a0
	goto n
k:
	l = al
	goto l
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 512
	N = f + 4
	O = J + -4
	av = c + 48
	aw = c + 16
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	g = ax
	o = ax
z:
	if O == o {
		goto A
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+o)), 0, 1))))
	if a4 == 45 {
		goto B
	}
	az = g
C:
	g = az
	o = o + 1
	goto z
o:
	K = f + 1
	h = am
	L = 3
	n = an
D:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if n&255 != ao {
		z = h
		A = n
		goto d
	}
	if ao == 0 {
		z = h
		A = n
		goto d
	}
	if L == 0 {
		z = h
		A = n
		goto d
	}
	ap = 1
	aq = h + ap
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ar != 0 {
		K = K + ap
		h = aq
		L = L + -1
		n = ar
		goto D
	}
	z = aq
	A = 0
d:
	as = z
	at = A & 255
	goto p
r:
	au = H
	goto s
g:
	aV = -1
	goto f
E:
	if e == 0 {
		goto g
	}
	ba = *I(p.Add(a, v(u(c))+16))
	ac = ba
	ad = H
	ae = c + 48
F:
	if ac == 0 {
		ah = ad
		goto t
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if 127 < u(d) {
		goto G
	}
	*B(p.Add(a, v(u(c))+10)) = b(d)
	y = 1
e:
	aQ = c + 10
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ+y)), 0, 1))) = b(aR)
	bk = Fn3792(m, c+20, aQ, y)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto H
	}
	aS = aR
I:
	ac = ac + -1
	ad = aS
	ae = ae + 4
	goto F
A:
	aA = 0
	if g == aA {
		aD = aA
		goto h
	}
	if u(ay) < u(g) {
		e = 0
		goto a
	}
	P = g
	Q = N
	R = av
J:
	if P == 0 {
		goto K
	}
	aB = 0
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aC < aB {
		e = aB
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aC
	P = P + -1
	Q = Q + 1
	R = R + 4
	goto J
B:
	az = o
	goto C
a:
	goto E
h:
	q = g
	T = aD
	U = 128
	C = 72
	D = 0
L:
	if u(O) <= u(T) {
		goto M
	}
	r = T
	s = 1
	t = 36
	V = D
N:
	aE = 0
	if O == r {
		e = aE
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+r)), 0, 1))))
	aF = E + -65
	if u(aF&255) <= 25 {
		k = aF
		goto i
	}
	aG = E + -97
	if u(aG&255) <= 25 {
		k = aG
		goto i
	}
	if 9 < u((E+-48)&255) {
		e = aE
		goto a
	}
	k = E + -22
i:
	F = 0
	if k < F {
		e = F
		goto a
	}
	a5 = base.I32_div_u_s(V^-1, s)
	if u(a5) < u(k) {
		e = F
		goto a
	}
	w = k*s + V
	if u(t) < u(C+26) {
		goto O
	}
	aH = 26
P:
	if u(C) < u(t) {
		goto Q
	}
	W = 1
R:
	if u(k) < u(W) {
		goto S
	}
	aI = 36 - W
	if base.I32_wrap_i64(j(v(base.I64_extend_i32_u(aI)*base.I64_extend_i32_u(s))>>32)) != 0 {
		e = F
		goto a
	}
	r = r + 1
	s = aI * s
	t = t + 36
	V = w
	goto N
K:
	aD = g + 1
	goto h
M:
	*I(p.Add(a, u(aw))) = q
	e = 1
	goto a
S:
	if D != 0 {
		goto T
	}
	a6 = base.I32_div_u_s(w, i(700))
	X = a6
U:
	aJ = 1
	G = q + aJ
	a7 = base.I32_div_u_s(X, G)
	x = a7 + X
	Y = 0
V:
	if u(x) < 456 {
		goto W
	}
	a8 = base.I32_div_u_s(x, i(35))
	x = a8
	Y = Y + 36
	goto V
O:
	aH = 0 - C + t
	goto P
Q:
	W = aH
	goto R
T:
	X = i(u(w-D) >> 1)
	goto U
W:
	aK = 0
	Z = base.I32_div_u_s(w, G)
	if u(U^-1) < u(Z) {
		e = aK
		goto a
	}
	if u(ay) <= u(q) {
		e = aK
		goto a
	}
	aa = w - Z*G
	aL = 2
	ab = av + aa<<(uint(aL)%32)
	aM = (q - aa) << (uint(aL) % 32)
	if aM == 0 {
		goto X
	}
	base.MemoryCopy(m, ab+4, ab, aM)
X:
	aN = Z + U
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aN
	a9 = base.I32_div_u_s(x*36&65532, (x+38)&65535)
	q = G
	T = r + aJ
	U = aN
	C = Y + a9
	D = aa + 1
	goto L
G:
	if !(2047 < u(d)) {
		bb = d&63 | 128
		*B(p.Add(a, v(u(c))+11)) = b(bb)
		bc = i(u(d)>>6) | 192
		*B(p.Add(a, v(u(c))+10)) = b(bc)
		y = 2
		goto e
	}
	if !(65535 < u(d)) {
		aO = 63
		aP = 128
		bd = d&aO | aP
		*B(p.Add(a, v(u(c))+12)) = b(bd)
		be = i(u(d)>>12) | 224
		*B(p.Add(a, v(u(c))+10)) = b(be)
		bf = i(u(d)>>6)&aO | aP
		*B(p.Add(a, v(u(c))+11)) = b(bf)
		y = 3
		goto e
	}
	if 1114111 < u(d) {
		goto g
	}
	af = 63
	ag = 128
	bg = d&af | ag
	*B(p.Add(a, v(u(c))+13)) = b(bg)
	bh = i(u(d)>>18) | 240
	*B(p.Add(a, v(u(c))+10)) = b(bh)
	bi = i(u(d)>>6)&af | ag
	*B(p.Add(a, v(u(c))+12)) = b(bi)
	bj = i(u(d)>>12)&af | ag
	*B(p.Add(a, v(u(c))+11)) = b(bj)
	y = 4
	goto e
H:
	aS = ad
	goto I
v:
	aT = ah
	goto w
x:
	aU = ah
	goto y
}
func Fn6050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, e, y, l, z, A, C, D, f, E, F, G, H, n, J i
	var K, L, N, g, O, P, Q, o, R, q, S, T, U, V, h, W i
	var r, X, Y, Z, aa, j, ab, s, ac, ad, ae, t, w, af, ag, k i
	var ah, c i
	x = m.G0
	d = x - 16
	m.G0 = d
	e = 1
	if l1 == 0 {
		c = e
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if y == 0 {
		c = e
		goto b
	}
	l = Fn3819(m, l1, 354523)
	a = m.M
	if l == 0 {
		goto c
	}
	z = Fn3829(m, l, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 525066, 659, 132713)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 103, f, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 16
	return c
c:
	n = Fn3819(m, l1, 112157)
	a = m.M
	if n == 0 {
		goto d
	}
	J = Fn3829(m, n, d+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 525066, 669, 132713)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 103, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = g
	goto b
g:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	H = F&254 | base.B2i32(G != 0)
	*B(p.Add(a, v(u(l0))+80)) = b(H)
	goto c
a:
	return 0
d:
	q = Fn3819(m, l1, 283505)
	a = m.M
	if q == 0 {
		goto e
	}
	S = Fn3829(m, q, l0+84)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 525066, 677, 132713)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 103, h, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = h
	goto b
h:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if Q != 0 {
		goto i
	}
	o = 0
j:
	R = P&127 | o
	*B(p.Add(a, v(u(l0))+80)) = b(R)
	goto d
i:
	o = -128
	goto j
e:
	r = Fn3819(m, l1, 365938)
	a = m.M
	if r == 0 {
		goto f
	}
	X = Fn3847(m, r, l0+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 525066, 684, 132713)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 103, j, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = j
	goto b
f:
	s = Fn3819(m, l1, 298618)
	a = m.M
	if s == 0 {
		c = e
		goto b
	}
	ac = Fn3829(m, s, d+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto k
	}
	w = 693
l:
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 525066, w, 132713)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 103, k, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = k
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = t
	c = e
	goto b
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(t) <= u(ae+-1) {
		goto m
	}
	w = 697
	goto l
}
func Fn7883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, f, S, T, g, r, c, U, s, D, V, E, F, G, h, W i
	var H, e, X, Y, K, L, l, n, t, N, w, O, x, y, Z, o i
	var z, q, P, d, Q, R i
	var A j
	_ = Z
	C = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17639964, 4)))
	if f == C {
		goto a
	}
	S = 0
	T = *I(p.Add(a, k[1]))
	g = C
	r = S
d:
	c = T + g
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if U != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if u(s) < u(l0) {
		goto b
	}
	D = c + 12
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if u(s) <= u(l0) {
		goto e
	}
	E = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = s - l0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = F + l0
	G = f*48 - g
	if G == 0 {
		goto f
	}
	base.MemoryCopy(m, c+48, c, G)
f:
	*I(p.Add(a, u(E))) = l0
	*I(p.Add(a, u(c))) = F
	*I(p.Add(a, k[2])) = f + 1
e:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = l2
	*B(p.Add(a, u(D))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = l1
	if V&1 == h {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	base.MemoryFill(m, W, i(0), l0)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = r
	return 0
a:
	e = Fn9230(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	if e != -1 {
		goto h
	}
	Y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+28)), 0, 4))) = 48
	return -1
b:
	H = r + 1
	if f != H {
		g = g + 48
		r = H
		goto d
	}
	goto a
h:
	K = 0
	L = *I(p.Add(a, k[1]))
	l = *I(p.Add(a, k[2]))
	if l == K {
		q = K
		goto i
	}
	n = 0
	t = l
j:
	N = 1
	w = i(u(t-n)>>(uint(N)%32)) + n
	O = L + w*48
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	y = *I(p.Add(a, u(O)))
	Z = base.B2i32(u(e) < u(x+y))
	if u(e) < u(x+y) {
		goto k
	}
	o = w + N
l:
	if u(e) < u(x+y) {
		goto m
	}
	z = t
n:
	if u(o) < u(z) {
		n = o
		t = z
		goto j
	}
	q = o
i:
	P = 48
	d = L + q*P
	Q = (l - q) * P
	if Q == 0 {
		goto o
	}
	base.MemoryCopy(m, d+48, d, Q)
o:
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = R
	*I(p.Add(a, v(u(d))+4)) = l0
	*I(p.Add(a, u(d))) = e
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = A
	*I(p.Add(a, k[2])) = l + 1
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+20)) = l3
	*I(p.Add(a, v(u(d))+16)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = q
	return R
g:
	return 0
k:
	o = n
	goto l
m:
	z = w
	goto n
}
func Fn8159(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, C, b, D, g, l, E, F, n, G, H, K, L, o, q, N i
	var O, P, r, Q, s, R, t, S, T, U, V, W, X, Y, Z, aa i
	var ab, ac, w, ad, ae, x, af, ag, y, ah, z, ai, aj, ak, al, am i
	var an, ao, ap, d, aq, ar, as, h, A, at, c i
	var au, k, e, av j
	f = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if D == f {
		c = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if g == 0 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if l&16 == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, v(u(l0))+20))
	if E == F {
		goto e
	}
	n = -1
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, l0, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		c = n
		goto b
	}
e:
	o = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+32))
	N = *I(p.Add(a, v(u(l0))+52))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	r = m.T0[P].(func(*base.Module, i, i, i, i, i) i)(m, o, l0+72, q, q+N, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+32))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	t = R - s
	S = *I(p.Add(a, v(u(l0))+64))
	T = Fn9405(m, s, 1, t, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != t {
		goto c
	}
	if r == 1 {
		goto e
	}
	if r == 2 {
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+64))
	W = Fn9376(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = 0
		goto b
	}
c:
	c = -1
b:
	m.G0 = b + 16
	return c
f:
	Fn8163(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l&8 == 0 {
		c = f
		goto b
	}
	au = *J(p.Add(a, v(u(l0))+80))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = au
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if Y != 1 {
		goto h
	}
	Z = *I(p.Add(a, v(u(l0))+16))
	aa = *I(p.Add(a, v(u(l0))+12))
	d = 0
	e = base.I64_extend_i32_s(Z - aa)
d:
	aq = *I(p.Add(a, v(u(l0))+64))
	ar = Fn9398(m, aq, 0-e, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto c
	}
	if d == 0 {
		goto i
	}
	av = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(l0))+72)) = av
i:
	h = 0
	*I(p.Add(a, v(u(l0))+92)) = h
	*I(p.Add(a, v(u(l0))+16)) = h
	*J(p.Add(a, v(u(l0))+8)) = 0
	A = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+40)) = A
	*I(p.Add(a, v(u(l0))+36)) = A
	c = h
	goto b
a:
	return 0
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	w = m.T0[ac].(func(*base.Module, i) i)(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+40))
	x = *I(p.Add(a, v(u(l0))+36))
	k = base.I64_extend_i32_s(ae - x)
	if !(w < 1) {
		af = *I(p.Add(a, v(u(l0))+16))
		ag = *I(p.Add(a, v(u(l0))+12))
		d = 0
		e = base.I64_extend_i32_s((af-ag)*w) + k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+12))
	ah = *I(p.Add(a, v(u(l0))+16))
	if y == ah {
		d = 0
		e = k
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+68))
	ai = *I(p.Add(a, v(u(l0))+32))
	aj = *I(p.Add(a, v(u(l0))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i, i) i)(m, z, b, ai, x, y-aj)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+36))
	ap = *I(p.Add(a, v(u(l0))+32))
	d = 1
	e = base.I64_extend_i32_s(ao-(am+ap)) + k
	goto d
}
func Fn8481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var x, y, z, l, e, a, g, c, n, o, h, q, r, s, j, t i
	var f, k, w, b i
	if l1-l0 < 3 {
		e = l0
		goto b
	}
	if l4&4 == 0 {
		e = l0
		goto b
	}
	x = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if x != 239 {
		e = l0
		goto b
	}
	y = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if y != 187 {
		e = l0
		goto b
	}
	z = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if z == 191 {
		goto f
	}
	l = 0
g:
	e = l0 + l
b:
	if u(l1) <= u(e) {
		b = e
		goto a
	}
	if l2 == 0 {
		b = e
		goto a
	}
	a = e
	g = 0
h:
	c = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if u(l3) < u(c) {
		b = a
		goto a
	}
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	f = a + 1
	k = g
c:
	if u(l1) <= u(f) {
		b = f
		goto a
	}
	w = k + 1
	if u(w) < u(l2) {
		a = f
		g = w
		goto h
	}
	b = f
a:
	return b - l0
f:
	l = 3
	goto g
i:
	if u(c) < 194 {
		b = a
		goto a
	}
	if 223 < u(c) {
		goto j
	}
	if l1-a < 2 {
		b = a
		goto a
	}
	n = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))))
	if n&192 != 128 {
		b = a
		goto a
	}
	if u(l3) < u(n&63|c<<6&1984) {
		b = a
		goto a
	}
	f = a + 2
	k = g
	goto c
j:
	if 239 < u(c) {
		goto k
	}
	if l1-a < 3 {
		b = a
		goto a
	}
	o = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))))
	h = i(*S(p.Add(d, v(u(a))+1)))
	switch c + -224 {
	case 0:
		goto l
	default:
	case 13:
		goto m
	}
	if -65 < h {
		b = a
		goto a
	}
d:
	if o&192 != 128 {
		b = a
		goto a
	}
	q = 63
	if u(l3) < u(h&q<<6|c<<12&61440|o&q) {
		b = a
		goto a
	}
	f = a + 3
	k = g
	goto c
k:
	if 244 < u(c) {
		b = a
		goto a
	}
	if l1-a < 4 {
		b = a
		goto a
	}
	if u(l2-g) < 2 {
		b = a
		goto a
	}
	r = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 3, 1))))
	s = i(*B(p.Add(d, v(u(a))+2)))
	j = i(*S(p.Add(d, v(u(a))+1)))
	switch c + -240 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	}
	if -65 < j {
		b = a
		goto a
	}
e:
	if s&192 != 128 {
		b = a
		goto a
	}
	if r&192 != 128 {
		b = a
		goto a
	}
	t = 63
	if u(l3) < u(j&t<<12|c<<18&1835008|s<<6&4032|r&t) {
		b = a
		goto a
	}
	f = a + 4
	k = g + 1
	goto c
m:
	if h < -96 {
		goto d
	}
	b = a
	goto a
l:
	if h&-32 == -96 {
		goto d
	}
	b = a
	goto a
o:
	if j < -112 {
		goto e
	}
	b = a
	goto a
n:
	if u((j+112)&255) < 48 {
		goto e
	}
	b = a
	goto a
}
func Fn8536(m *base.Module) {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I i
	var J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, g, j, l, o, r, t, v, x, z, B, D, F, H, J, L
	_, _, _, _, _, _, _, _, _ = N, P, R, T, V, X, Z, ab, ad
	a = base.AtomicLoad32_8u(m, i(0), i(17641584))
	if a&1 != 0 {
		goto b
	}
	b = Fn8947(m, 17641584)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn9255(m, 3648, 0, 1024)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn8949(m, 17641584)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = Fn7973(m, 17641296, 9694320, 7)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn7973(m, 17641308, 9694352, 8)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn7973(m, 17641320, 9694388, 5)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn7973(m, 17641332, 9694412, 5)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn7973(m, 17641344, 9694436, 3)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn7973(m, 17641356, 9694452, 4)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn7973(m, 17641368, 9694472, 4)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn7973(m, 17641380, 9694492, 6)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn7973(m, 17641392, 9694520, 9)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn7973(m, 17641404, 9694560, 7)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn7973(m, 17641416, 9694592, 8)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn7973(m, 17641428, 9694628, 8)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn7973(m, 17641440, 9694664, 3)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn7973(m, 17641452, 9694680, 3)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn7973(m, 17641464, 9694696, 3)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn7973(m, 17641476, 9694712, 3)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn7973(m, 17641488, 9694436, 3)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn7973(m, 17641500, 9694728, 3)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn7973(m, 17641512, 9694744, 3)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn7973(m, 17641524, 9694760, 3)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn7973(m, 17641536, 9694776, 3)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn7973(m, 17641548, 9694792, 3)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn7973(m, 17641560, 9694808, 3)
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn7973(m, 17641572, 9694824, 3)
	ae = m.ExcPending
	if ae == 0 {
		return
	}
a:
	return
}
func Fn8743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ae, w, x, y, z, g, j, af, ag, A, C, ah, ai, D, e i
	var E, F, G, J, k, l, aj, ak, K, L, N, al, am, an, n, o i
	var ao, O, P, Q, R, q, r, ap, aq, S, T, ar, as, U, f, V i
	var W, X, Y, Z, s, t, at, aa, ab, ac, ad, au, c, av, aw, ax i
	var ay, az, aA, aB, aC i
	_ = al
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if ae != 1 {
		e = d
		goto c
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+2) <= u(x) {
		A = d
		C = w
		goto d
	}
	y = x << 1
	z = d + 994
	if u(z) < u(y) {
		goto e
	}
	g = z
f:
	*I(p.Add(a, v(u(l1))+8)) = g
	j = Fn9061(m, w, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+4))
	A = ag
	C = j
d:
	ah = 14906
	*H(p.Add(a, base.MemoryEA(m, v(u(C+A)), 0, 2))) = h(ah)
	ai = *I(p.Add(a, v(u(l1))+4))
	D = ai + 2
	*I(p.Add(a, v(u(l1))+4)) = D
	e = D
c:
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(e+6) <= u(F) {
		K = e
		L = E
		goto g
	}
	G = F << 1
	J = e + 998
	if u(J) < u(G) {
		goto h
	}
	k = J
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, E, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(l1))+4))
	K = ak
	L = l
g:
	N = L + K
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 374163, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = am
	an = i(*H(p.Add(a, base.MemoryEA(m, 0, 374167, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(N+4)), 0, 2))) = h(an)
	n = *I(p.Add(a, v(u(l1))+4))
	o = n + 6
	*I(p.Add(a, v(u(l1))+4)) = o
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if ao != 1 {
		f = o
		goto j
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+8))
	if u(n+8) <= u(P) {
		S = o
		T = O
		goto k
	}
	Q = P << 1
	R = n + 1000
	if u(R) < u(Q) {
		goto l
	}
	q = R
m:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, O, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(l1))+4))
	S = aq
	T = r
k:
	ar = 23899
	*H(p.Add(a, base.MemoryEA(m, v(u(T+S)), 0, 2))) = h(ar)
	as = *I(p.Add(a, v(u(l1))+4))
	U = as + 2
	*I(p.Add(a, v(u(l1))+4)) = U
	f = U
j:
	V = *I(p.Add(a, u(l1)))
	W = f + 1
	X = *I(p.Add(a, v(u(l1))+8))
	if u(W) <= u(X) {
		ab = f
		ac = V
		ad = W
		goto n
	}
	Y = X << 1
	Z = f + 993
	if u(Z) < u(Y) {
		goto o
	}
	s = Z
p:
	*I(p.Add(a, v(u(l1))+8)) = s
	t = Fn9061(m, V, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = t
	if t == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = aa
	ac = t
	ad = aa + 1
n:
	*I(p.Add(a, v(u(l1))+4)) = ad
	au = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+ab)), 0, 1))) = b(au)
	c = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if ay&192 == 64 {
		goto q
	}
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
q:
	return
b:
	Fn9185(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = y
	goto f
a:
	return
h:
	k = G
	goto i
l:
	q = Q
	goto m
o:
	s = Y
	goto p
}
func Fn9648(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, F, G, H, K, L, N, w, O, c, P, Q, e, x, R i
	var f, y, S, g, h, T, l, z, d, A, n, C, o, U, q, r i
	var V, s, t, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var D i
	var aj j
	_, _, _, _, _, _, _, _ = F, H, L, W, Z, ab, af, ah
	E = m.G0
	b = E - 1200
	m.G0 = b
	F = Fn52070(m, b+688, 65396, l0, 65467, 7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn52070(m, b+176, 65396, l0, 770108, 7)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn52175(m, b+176, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = Fn52174(m, b+688, 438, 335544320, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if -1 < w {
		goto c
	}
	c = Fn9626(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	x = Fn64572(m, Q, 65536, e, e)
	a = m.M
	if x == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 2
d:
	R = *I(p.Add(a, u(c)))
	f = 0
	y = Fn64572(m, R, 2, f, f)
	a = m.M
	if y == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 10091
e:
	S = *I(p.Add(a, u(c)))
	g = 0
	h = Fn64572(m, S, 512, g, g)
	a = m.M
	if h == g {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 6
	*I(p.Add(a, u(h))) = 224781
f:
	T = *I(p.Add(a, u(c)))
	l = 0
	z = Fn64572(m, T, 128, l, l)
	a = m.M
	if z == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 13557
g:
	d = 26
h:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 1))))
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
	U = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, U, 64, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 25 - o
	*I(p.Add(a, u(r))) = o + 517038
j:
	V = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, V, 256, s, s)
	a = m.M
	if t == s {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 24
	*I(p.Add(a, u(t))) = 367950
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = b + 688
	W = Fn9627(m, c, 10091, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto l
	}
	ah = Fn9629(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = -1
m:
	m.G0 = b + 1200
	return D
a:
	return 0
c:
	ab = Fn52215(m, w, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn52202(m, b+176, b+32, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn52175(m, b+688, 16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = base.B2i32(ad != 0)
	goto m
b:
	o = d
	goto i
l:
	Y = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn9629(m, c)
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
}
func Fn12196(m *base.Module, l0 int32) int64 {
	a := m.M
	var N, g, w, c, O, h, x, P, Q, R, S, T, V, W, X, Y i
	var d, Z, y, aa, k, z, ab, ac, ad, ae, af, ag, ah, ai, aj, f i
	var ak, al, am, an, ao, A, ap, aq, ar, as, at, C, D, E, F, au i
	var av, aw, ax, G, l, ay, H, az, aA, aB, aC, aD, aE i
	var n, o, q, J, r, aF, s, K, L, t, aG, e j
	N = m.G0
	g = N - 16
	m.G0 = g
	w = l0 + 160
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if c == x {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	R = Fn9471(m, P, Q)
	a = m.M
	if R != 0 {
		goto e
	}
d:
	S = *I(p.Add(a, u(h)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 144, 4)))
	V = m.T0[T].(func(*base.Module, i, i) i)(m, h, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
f:
	if d != 0 {
		goto g
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
c:
	e = 0
b:
	m.G0 = g + 16
	return e
e:
	X = Fn11996(m, c, h, w)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		d = X
		goto f
	}
a:
	return 0
h:
	aG = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))))
	e = L + aG
	goto b
g:
	y = l0 + 180
	aa = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if c == z {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	ad = Fn9471(m, ab, ac)
	a = m.M
	if ad != 0 {
		goto j
	}
i:
	ae = *I(p.Add(a, u(k)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 144, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, k, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = ag
k:
	if f != 0 {
		goto l
	}
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	goto c
j:
	ai = Fn11996(m, c, k, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
	goto k
l:
	al = 0
	*B(p.Add(a, v(u(l0))+106)) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if am == 3 {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = an
	L = 1
	t = 0
n:
	if l != 0 {
		goto o
	}
	e = t + 1
	goto b
m:
	ao = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 132, 4)))
	n = m.T0[aq].(func(*base.Module, i) j)(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+116))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	o = 0
	if n < 1 {
		e = o
		goto b
	}
	if C&1 != 0 {
		e = o
		goto b
	}
	q = n + -1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	J = base.I64_extend_i32_u(D)
	if v(J) < v(q) {
		e = o
		goto b
	}
	r = 0
	if q == r {
		s = r
		K = J
		goto p
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	F = *I(p.Add(a, u(d)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, E, F, F+D, base.I32_wrap_i64(q))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aF = j(*U(p.Add(a, v(u(d))+4)))
	s = base.I64_extend_i32_u(aw)
	K = aF
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if v(K) < v(s+base.I64_extend_i32_u(G)) {
		e = r
		goto b
	}
	l = G
	L = n
	t = s
	goto n
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = base.I32_wrap_i64(t)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aA = *I(p.Add(a, u(f)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 36, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i, i, i, i, i) i)(m, c, ay+H, az-H, aA, l, g+4, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn13119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, n, y, z, o, q, A, c, b, r, h, C, D, E, F, f i
	var g, d, G, H, J, K, L, N, O, P, Q, R, s, S, T, U i
	var V, W, t, X, Y, Z, w, aa, e, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, x, ao i
	var ap j
	_ = ai
	l = 0
	n = l3 & -2
	if n != 2 {
		o = l
		q = l
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2+l5<<2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = y
	q = z
g:
	A = m.G1
	if l3 == 0 {
		goto h
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	b = l2
	r = l3
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l6 == 0 {
		f = h
		goto j
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 188, 4)))
	ap = m.T0[D].(func(*base.Module, i) j)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, u(b)))
	f = F
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == d {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d == 15060140 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	J = Fn9471(m, G, H)
	a = m.M
	if J == 0 {
		goto b
	}
	if g != 15060140 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if K == 1 {
		goto b
	}
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if L != 5 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	if N != 1 {
		goto c
	}
	O = i(*B(p.Add(a, v(u(g))+13)))
	if O&32 != 0 {
		goto c
	}
	P = i(*B(p.Add(a, v(u(d))+13)))
	if P&32 == 0 {
		goto b
	}
c:
	Q = *I(p.Add(a, u(f)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 596, 4)))
	s = m.T0[R].(func(*base.Module, i, i, i) i)(m, f, c, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8964, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 72, 4)))
	if U == 3 {
		goto d
	}
	if s != 0 {
		e = s
		goto l
	}
	V = *I(p.Add(a, u(b)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	if W != 1 {
		goto e
	}
	t = Fn9798(m, 216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, u(l0)))
	w = Fn13059(m, t, c, Y, Z, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10105204
	e = w
l:
	ab = *I(p.Add(a, v(u(c))+1024))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1105, 1))))
	if ac != 1 {
		goto f
	}
	ad = *I(p.Add(a, v(u(c))+v(k[4])))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	if ae == 3 {
		goto f
	}
	Fn24138(m, c, b, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	*I(p.Add(a, u(b))) = e
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 472, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, e, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 44, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, e, c, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto d
	}
b:
	x = r + -1
	if x != 0 {
		b = b + l5<<2
		r = x
		goto i
	}
h:
	return 0
d:
	return 1
e:
	if n != 2 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+l5<<2)), 0, 4))) = o
m:
	Fn13118(m, l2, l3, l1, l5)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto d
	}
a:
	return 0
}
func Fn13260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, K, e, c, t, L, N, O, P, h, w, Q, R, S, T, j i
	var f, x, y, U, V, W, X, z, Y, Z, A, k, l, aa, ab, ac i
	var ad, ae, af, ag, n, o, q, ah, ai, aj, ak, C, al, am, D, b i
	var an, ao, E, ap, aq, ar, as, at, F, au, av, aw, ax, r, G, ay i
	var az, aA, aB, s, g, H, J, aC, aD, aE, aF, aG i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if d == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	if c == 0 {
		goto j
	}
	t = *I(p.Add(a, v(u(l0))+88))
	if t != -1 {
		h = t
		goto k
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = O
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if w != -1 {
		j = w
		goto l
	}
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 84, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	j = S
l:
	if h == j {
		goto d
	}
	f = i(*B(p.Add(a, v(u(l0))+98)))
	if 18 < u(f) {
		goto f
	}
	if i(1)<<(uint(f)%32)&414848 == 0 {
		goto f
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 18 < u(x) {
		goto m
	}
	if i(1)<<(uint(x)%32)&414848 != 0 {
		goto d
	}
m:
	if j != 0 {
		goto a
	}
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 716, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, e, l0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto n
	}
	z = l0
o:
	return z
a:
	return l0
j:
	Y = *I(p.Add(a, v(u(l0))+156))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1708, 4)))
	if A == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if l == -2 {
		goto e
	}
	aa = *I(p.Add(a, u(k)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+l<<2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 60, 4)))
	if u(af) < 4 {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = d + 164
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q != 0 {
		goto p
	}
	b = 0
q:
	an = *I(p.Add(a, v(u(l0))+152))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	if an == ao {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+156))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 100, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, E, ap)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+88))
	if F != -1 {
		r = F
		goto r
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 84, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	r = aw
r:
	G = *I(p.Add(a, v(u(b))+88))
	if G != -1 {
		s = G
		goto s
	}
	ay = *I(p.Add(a, u(b)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 84, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	s = aA
s:
	if r == s {
		goto c
	}
	g = i(*B(p.Add(a, v(u(l0))+98)))
	if 18 < u(g) {
		goto h
	}
	if i(1)<<(uint(g)%32)&414848 == 0 {
		goto h
	}
	H = i(*B(p.Add(a, v(u(b))+98)))
	if 18 < u(H) {
		goto t
	}
	if i(1)<<(uint(H)%32)&414848 != 0 {
		goto c
	}
t:
	if s != 0 {
		goto a
	}
c:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 716, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, e, l0, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = aG
	return b
b:
	return 0
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 18 < u(y) {
		goto a
	}
	if i(1)<<(uint(y)%32)&414848 == 0 {
		goto a
	}
	if 14 < u(f) {
		goto u
	}
	if i(1)<<(uint(f)%32)&21632 != 0 {
		goto d
	}
u:
	if h != 0 {
		goto a
	}
	goto d
n:
	z = c
	goto o
i:
	b = D
	goto q
e:
	al = *I(p.Add(a, v(u(d))+164))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	D = am
	goto i
p:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 1708, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if C < l {
		n = o
		goto g
	}
	if ag < C {
		n = o
		goto g
	}
	D = q
	goto i
h:
	J = i(*B(p.Add(a, v(u(b))+98)))
	if 18 < u(J) {
		goto a
	}
	if i(1)<<(uint(J)%32)&414848 == 0 {
		goto a
	}
	if 14 < u(g) {
		goto v
	}
	if i(1)<<(uint(g)%32)&21632 != 0 {
		goto c
	}
v:
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, w, x, f, h, j, y, z, A, C, D, E, F, G, H i
	var J, K, L, e, k, N, O, P, Q, R, S, T, U, V, W, X i
	var Y, Z, l, aa, n, ab, g, o, q, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, r, s, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var c i
	_, _, _, _ = K, Y, am, av
	t = m.G0
	d = t - 64
	m.G0 = d
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto e
	}
	f = 0
	h = *I(p.Add(a, v(u(l0))+12))
	if h == f {
		goto f
	}
	j = h + f
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	A = y | z
	*B(p.Add(a, u(j))) = b(A)
g:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 136, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 64
	return c
e:
	e = 6
	if l1 != 0 {
		c = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 168, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 7 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1768, 1))))
	if R != 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if S == 0 {
		goto h
	}
	T = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = T
	Fn52178(m, 1048, 0, d+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = e
	goto b
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if C != 1 {
		goto i
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(D)
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = G
i:
	goto g
a:
	return 0
d:
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 136, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 168, 4)))
	if l0 != aa {
		goto j
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1701, 1))) = b(n)
	c = n
	goto b
h:
	Fn11614(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	goto b
j:
	ab = i(*B(p.Add(a, v(u(l0))+16)))
	if ab != 1 {
		goto k
	}
	g = 0
	o = *I(p.Add(a, v(u(l0))+12))
	if o == g {
		goto l
	}
	q = o + g
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	ae = ac | ad
	*B(p.Add(a, u(q))) = b(ae)
m:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 136, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = g
	goto b
k:
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 168, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 255 {
		goto n
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = as
	Fn52178(m, 3673, 0, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = e
	goto b
l:
	af = i(*B(p.Add(a, v(u(l0))+16)))
	if af != 1 {
		goto o
	}
	ag = 1
	*B(p.Add(a, v(u(l0))+17)) = b(ag)
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 6244, 4)))
	*I(p.Add(a, v(u(l0))+20)) = aj
o:
	goto m
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 6244, 4)))
	switch au {
	case 0:
		goto c
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aL
	Fn52178(m, 1048, 0, d+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = e
	goto b
q:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = aJ
	Fn52178(m, 1048, 0, d+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = e
	goto b
c:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 168, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 252 {
		c = 0
		goto b
	}
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 308, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, l0, 9359917, 0, aD)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = aH
	goto b
p:
	r = 1
	s = 0
	av = Fn10626(m, l0, r, 1048, r, s, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, Q, o, R, S, T, V, q, r, W, s, X, Y, Z i
	var aa, ab, ac, ad, ae, f, t, w, af, ag, ah, x, ai, aj, ak, al i
	var am, an, g, y, z, A, ao, ap, aq, C, ar, as, at, au, av, aw i
	var D, h, E, F, ax, ay, az, G, aA, aB, aC, aD, k, J, j, K i
	var L, N, aE, aF, aG, O, aH, aI, aJ, aK, l, aL, aM, aN, n, aO i
	var aP, aQ, aR, aS, P, aT, aU, aV i
	_, _, _, _, _, _, _ = S, V, Y, aa, aR, aU, aV
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = e + 396
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if Q&15 != 0 {
		goto k
	}
	o = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if R == o {
		goto l
	}
k:
	S = Fn9547(m, c, 0)
	a = m.M
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 468, 4)))
	*I(p.Add(a, v(u(e))+468)) = T + 1
	V = Fn9550(m, c)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 4)))
	r = *I(p.Add(a, v(u(e))+492))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if W&15 != 0 {
		goto m
	}
	s = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if X == s {
		goto n
	}
m:
	Y = Fn9547(m, d, 0)
	a = m.M
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	aa = Fn9550(m, d)
	a = m.M
	if Z != 0 {
		n = 0
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		n = 1
		goto e
	}
	if r == 0 {
		goto o
	}
	f = r
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if w == d {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 536, 4)))
	ah = *I(p.Add(a, v(u(l0))+20))
	x = 1
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+ah<<(uint(x)%32))), 0, 2))))
	aj = *I(p.Add(a, v(u(f))+20))
	if i(u(ai)>>(uint(aj)%32))&x == 0 {
		goto f
	}
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, l1, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
f:
	if t != 0 {
		f = t
		goto p
	}
o:
	if q == 0 {
		goto q
	}
	g = q
r:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if z == d {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 536, 4)))
	ap = *I(p.Add(a, v(u(A))+520))
	aq = *I(p.Add(a, v(u(l0))+20))
	C = 1
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao+ap*22+aq<<(uint(C)%32))), 22, 2))))
	as = *I(p.Add(a, v(u(g))+20))
	if i(u(ar)>>(uint(as)%32))&C == 0 {
		goto g
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	av = m.T0[au].(func(*base.Module, i, i) i)(m, l1, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
g:
	if y != 0 {
		g = y
		goto r
	}
q:
	D = *I(p.Add(a, v(u(e))+492))
	if D == 0 {
		goto s
	}
	h = D
t:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if F == d {
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 536, 4)))
	az = *I(p.Add(a, v(u(l0))+20))
	G = 1
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+az<<(uint(G)%32))), 0, 2))))
	aB = *I(p.Add(a, v(u(h))+20))
	if i(u(aA)>>(uint(aB)%32))&G == 0 {
		goto h
	}
	aC = Fn15019(m, F, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
h:
	if E != 0 {
		h = E
		goto t
	}
s:
	k = 0
	J = *I(p.Add(a, v(u(e))+504))
	if J == k {
		l = k
		goto i
	}
	j = J
u:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	if L == d {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 536, 4)))
	aF = *I(p.Add(a, v(u(N))+520))
	aG = *I(p.Add(a, v(u(l0))+20))
	O = 1
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE+aF*22+aG<<(uint(O)%32))), 22, 2))))
	aI = *I(p.Add(a, v(u(j))+20))
	if i(u(aH)>>(uint(aI)%32))&O == 0 {
		goto j
	}
	aJ = Fn15019(m, L, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
j:
	if K != 0 {
		j = K
		goto u
	}
	l = k
i:
	aL = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	m.T0[aM].(func(*base.Module, i, i))(m, l1, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = l
e:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if aO != 1 {
		goto v
	}
	aP = 0
	*B(p.Add(a, v(u(c))+80)) = b(aP)
	aQ = *I(p.Add(a, v(u(c))+76))
	if aQ != 0 {
		goto c
	}
d:
	aV = Fn9550(m, c)
	a = m.M
	return n
a:
	return 0
b:
	l = 1
	goto i
c:
	aU = Fn9517(m, e+420)
	a = m.M
	goto d
v:
	aR = Fn9546(m, c)
	a = m.M
	aS = *I(p.Add(a, v(u(c))+72))
	P = aS + -1
	*I(p.Add(a, v(u(c))+72)) = P
	if P != 0 {
		goto d
	}
	aT = *I(p.Add(a, v(u(c))+76))
	if aT == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn15063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, l, z, ab, ac, ad, A, B, ae, r, C, D, E, h, af i
	var ag, n, s, F, G, ah, H, t, o, e, ai, w, k, J, aj, ak i
	var al, c, am, an, ao, ap, aq, ar, as, at, au, K, d, av, aw, ax i
	var ay, az, aA, aB, aC, aD, L, aE, q, aF, f, N, O, P, Q, aG i
	var R, x, aH, aI, g, T, U, V, W, aJ, X, y, aK, aL, aM, Y i
	var Z i
	var aN, aO, aP j
	_, _, _ = aj, aG, aJ
	aa = m.G0
	b = aa - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(z) <= u(l) {
		goto c
	}
	ab = Fn15512(m, l, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	Y = ab + 36
	*I(p.Add(a, v(u(l0))+4)) = Y
	Z = Y
e:
	*I(p.Add(a, v(u(l0))+4)) = Z
	m.G0 = b + 32
	return
c:
	A = *I(p.Add(a, u(l0)))
	B = l - A
	ae = base.I32_div_s(B, i(36))
	r = ae + 1
	if 119304648 <= u(r) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	C = base.I32_div_s(z-A, i(36))
	D = C << 1
	if u(r) < u(D) {
		goto g
	}
	E = r
h:
	if u(C) < 59652323 {
		goto i
	}
	h = 119304647
j:
	if h != 0 {
		goto k
	}
	n = 0
l:
	*I(p.Add(a, v(u(b))+12)) = n
	s = n + B
	*I(p.Add(a, v(u(b))+20)) = s
	F = n + h*36
	*I(p.Add(a, v(u(b))+24)) = F
	*I(p.Add(a, v(u(b))+16)) = s
	G = Fn15512(m, s, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	H = 36
	t = G + H
	*I(p.Add(a, v(u(b))+20)) = t
	o = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	ai = base.I32_div_s(o-e, i(-36))
	w = G + ai*H
	if o == e {
		q = e
		goto m
	}
	k = 0
n:
	J = w + k
	aj = Fn15512(m, J, e+k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto o
	}
	K = k + 36
	if e+K != o {
		k = K
		goto n
	}
	d = e
p:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < av {
		goto q
	}
	aw = *I(p.Add(a, v(u(d))+24))
	ax = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
q:
	ay = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < ay {
		goto r
	}
	az = *I(p.Add(a, v(u(d))+12))
	aA = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, az, aA&2147483647)
	a = m.M
r:
	aB = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aB {
		goto s
	}
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
s:
	L = d + 36
	if L != o {
		d = L
		goto p
	}
	aE = *I(p.Add(a, u(l0)))
	q = aE
m:
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, v(u(l0))+4)) = t
	aF = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, v(u(b))+20)) = q
	*I(p.Add(a, v(u(b))+12)) = q
	*I(p.Add(a, v(u(b))+24)) = aF
	f = b + 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if N == O {
		goto t
	}
	P = O
u:
	Q = P + -36
	*I(p.Add(a, v(u(f))+8)) = Q
	aG = Fn15513(m, Q)
	a = m.M
	R = *I(p.Add(a, v(u(f))+8))
	if N != R {
		P = R
		goto u
	}
t:
	x = *I(p.Add(a, u(f)))
	if x == 0 {
		goto v
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn9018(m, x, aH-x)
	a = m.M
v:
	Z = t
	goto e
d:
	ad = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
a:
	return
f:
	Fn15259(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn9770(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 119304648 <= u(h) {
		goto w
	}
	af = Fn9012(m, h*36)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = af
	goto l
g:
	E = D
	goto h
i:
	h = E
	goto j
b:
	aI = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = b + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if T == U {
		goto x
	}
	V = U
y:
	W = V + -36
	*I(p.Add(a, v(u(g))+8)) = W
	aJ = Fn15513(m, W)
	a = m.M
	X = *I(p.Add(a, v(u(g))+8))
	if T != X {
		V = X
		goto y
	}
x:
	y = *I(p.Add(a, u(g)))
	if y == 0 {
		goto z
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, y, aK-y)
	a = m.M
z:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
o:
	al = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if k == 0 {
		goto A
	}
	c = J + -36
B:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < am {
		goto C
	}
	an = *I(p.Add(a, v(u(c))+24))
	ao = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, an, ao&2147483647)
	a = m.M
C:
	ap = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ap {
		goto D
	}
	aq = *I(p.Add(a, v(u(c))+12))
	ar = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
D:
	as = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < as {
		goto E
	}
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
E:
	if c != w {
		c = c + -36
		goto B
	}
A:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
}
func Fn15634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, e, f, h, y, z, k, A, l, C, n, o, D, g, E i
	var F, q, G, H, r, K, L, s, N, O, t, P, Q, w, R i
	var d, S j
	c = 0
	x = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4))) = c
	*I(p.Add(a, v(u(l0))+864)) = c
	*I(p.Add(a, v(u(l0))+860)) = 9968728
	*I(p.Add(a, v(u(l0))+856)) = c
	*I(p.Add(a, v(u(l0))+844)) = c
	d = 0
	*J(p.Add(a, v(u(l0))+836)) = d
	*B(p.Add(a, v(u(l0))+96)) = b(c)
	*I(p.Add(a, v(u(l0))+92)) = c
	e = 15060140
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
	f = l0 + 860
	h = l0 + 856
	Fn15635(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return l0
	}
	z = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if k == 0 {
		goto a
	}
	A = Fn15674(m, k)
	a = m.M
	Fn9018(m, A, 20)
	a = m.M
a:
	*I(p.Add(a, v(u(f))+4)) = 0
	l = *I(p.Add(a, v(u(f))+4))
	if l == 0 {
		goto b
	}
	C = Fn15674(m, l)
	a = m.M
	Fn9018(m, C, 20)
	a = m.M
b:
	*I(p.Add(a, v(u(f))+4)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
	*I(p.Add(a, u(h))) = o
	if n == o {
		goto c
	}
	Fn15632(m, h, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 836, 4)))
	if g == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4))) = g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	Fn9018(m, g, E-g)
	a = m.M
e:
	F = i(*B(p.Add(a, v(u(l0))+96)))
	if F != 1 {
		goto f
	}
	q = 0
	*I(p.Add(a, v(u(l0))+92)) = q
	*B(p.Add(a, v(u(l0))+96)) = b(q)
	G = *I(p.Add(a, v(u(l0))+80))
	Fn9058(m, G)
	a = m.M
	*J(p.Add(a, v(u(l0))+80)) = 0
f:
	H = i(*B(p.Add(a, v(u(l0))+76)))
	if H != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(l0))+72)) = r
	*B(p.Add(a, v(u(l0))+76)) = b(r)
	K = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, v(u(l0))+60)) = 0
g:
	L = i(*B(p.Add(a, v(u(l0))+56)))
	if L != 1 {
		goto h
	}
	s = 0
	*I(p.Add(a, v(u(l0))+52)) = s
	*B(p.Add(a, v(u(l0))+56)) = b(s)
	N = *I(p.Add(a, v(u(l0))+40))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(l0))+40)) = 0
h:
	O = i(*B(p.Add(a, v(u(l0))+36)))
	if O != 1 {
		goto i
	}
	t = 0
	*I(p.Add(a, v(u(l0))+32)) = t
	*B(p.Add(a, v(u(l0))+36)) = b(t)
	P = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, P)
	a = m.M
	*J(p.Add(a, v(u(l0))+20)) = 0
i:
	Q = i(*B(p.Add(a, v(u(l0))+16)))
	if Q != 1 {
		goto j
	}
	w = 0
	*I(p.Add(a, v(u(l0))+12)) = w
	*B(p.Add(a, v(u(l0))+16)) = b(w)
	R = *I(p.Add(a, u(l0)))
	Fn9058(m, R)
	a = m.M
	*J(p.Add(a, u(l0))) = 0
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn16696(m *base.Module, l0 int32) {
	a := m.M
	var z, c, A, C, q, D, E, F, G, r, H, K, L, N, s, O i
	var P, Q, R, h, k, S, T, t, V, W, X, Y, Z, d, aa, ab i
	var ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, w, am, e, x, an i
	var ao, ap, aq, y, ar, l, as, at, au, g, n, av, aw, ax, ay, az i
	var aA, o, aB, aC, aD, aE, aF i
	var aG, aH, aI j
	_, _, _, _ = X, ac, ak, aC
	z = m.G0
	c = z - 16
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if C == 2 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 776, 4)))
	m.T0[E].(func(*base.Module, i))(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+32))
	if G == 1 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 732, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 732, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		goto d
	}
g:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+24))
	if k == 0 {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1464, 4)))
	if S != 0 {
		goto d
	}
	aG = j(*U(p.Add(a, v(u(k))+1380)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 216, 8))) = aG
e:
	ar = 1
	*B(p.Add(a, v(u(l0))+8)) = b(ar)
d:
	l = *I(p.Add(a, v(u(l0))+24))
	if l == 0 {
		goto b
	}
	as = i(*B(p.Add(a, v(u(l0))+8)))
	if as&1 != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+12))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if n == 0 {
		goto i
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	ax = av & (aw ^ -1)
	*B(p.Add(a, u(n))) = b(ax)
	ay = *I(p.Add(a, v(u(l0))+24))
	o = ay
f:
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(aB)
	aC = Fn28408(m, o, 9224, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	*B(p.Add(a, v(u(l0))+36)) = b(aE)
b:
	aF = 1
	*B(p.Add(a, v(u(l0))+8)) = b(aF)
c:
	m.G0 = c + 16
	return
a:
	return
h:
	T = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 252, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, t, 18)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	if aa&32 != 0 {
		aH = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 216, 8))) = aH
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	if ab == 0 {
		f = d
		goto j
	}
	ac = Fn13846(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	f = af
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 128, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, f, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn14718(m, f, ai, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	if am == 0 {
		goto k
	}
	e = *I(p.Add(a, v(u(w))+4))
	x = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 468, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, e, x, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4))) = 1
l:
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = y
	*B(p.Add(a, v(u(e))+177)) = b(y)
k:
	aI = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 216, 8))) = aI
	goto e
i:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if az != 1 {
		o = l
		goto f
	}
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(aA)
	o = l
	goto f
}
func Fn18648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, A, c, C, D, E, F, G, H, k, K, L, l, N, O, P i
	var n, Q, o, R, S, T, U, V, q, W, e, r, s, X, Y, t i
	var w, Z, aa, ab, ac, ad, d, f, x, ae, af, ag, ah, ai, y, aj i
	var z, ak, g i
	var al j
	h = l2
	A = m.G0
	c = A - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	C = Fn20685(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	E = Fn20684(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = E
	Fn52178(m, 1037, 1024, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	g = 1
d:
	m.G0 = c + 16
	return g
e:
	al = *J(p.Add(a, v(u(l0))+352))
	*J(p.Add(a, v(u(l0))+352)) = al + 1
	g = 0
	goto d
f:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 1))))
	if H != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+400))
	K = *I(p.Add(a, v(u(l0))+404))
	if u(K) < u(k+1) {
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(h)
	L = *I(p.Add(a, v(u(l0))+400))
	*I(p.Add(a, v(u(l0))+400)) = L + 1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = e
	r = l0 + 360
	s = *I(p.Add(a, v(u(l0))+400))
	X = *I(p.Add(a, v(u(l0))+404))
	if u(X) < u(s+4) {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	Y = *I(p.Add(a, v(u(l0))+400))
	t = Y + 4
	*I(p.Add(a, v(u(l0))+400)) = t
	d = e
	f = t
j:
	x = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, v(u(l0))+404))
	if u(ae) < u(f+d) {
		goto k
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, f, x, d)
l:
	af = *I(p.Add(a, v(u(l0))+400))
	*I(p.Add(a, v(u(l0))+400)) = af + d
	goto e
a:
	return 0
g:
	if l3 == -1 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+400))
	R = *I(p.Add(a, v(u(l0))+404))
	if u(R) < u(o+4) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l3
	S = *I(p.Add(a, v(u(l0))+400))
	*I(p.Add(a, v(u(l0))+400)) = S + 4
	goto c
h:
	l = 1
	N = *I(p.Add(a, v(u(l0))+452))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l0+360, c+15, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	n = 0
	Fn52178(m, 1878, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = l
	goto d
m:
	T = *I(p.Add(a, v(u(l0))+452))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, l0+360, c+8, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	q = 0
	Fn52178(m, 1878, q, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	z = 0
	Fn52178(m, 1878, z, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
i:
	w = 4
	Z = *I(p.Add(a, v(u(l0))+452))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, r, c+w, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto n
	}
	ac = *I(p.Add(a, v(u(l0))+400))
	ad = *I(p.Add(a, v(u(c))+4))
	d = ad
	f = ac
	goto j
k:
	ag = *I(p.Add(a, v(u(l0))+452))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, r, x, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto e
	}
	y = 0
	Fn52178(m, 1878, y, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, C, g, D, E, F, h, G, H, J, j, K, k, L, N i
	var O, P, Q, R, l, S, n, o, q, T, r, U, V, W, X, e i
	var Y, Z, s, aa, ab, t, ac, d, w, x, ad, ae, af, ag, ah, y i
	var ai, z, aj, ak, al, am, f i
	_ = al
	A = m.G0
	c = A - 16
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 1))))
	if C != 1 {
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+376))
	D = *I(p.Add(a, v(u(l0))+380))
	if u(D) < u(g+1) {
		goto h
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+376))
	*I(p.Add(a, v(u(l0))+376)) = F + 1
b:
	n = l0 + 360
	o = *I(p.Add(a, v(u(l0))+376))
	q = o + 4
	T = *I(p.Add(a, v(u(l0))+380))
	if u(T) < u(q) {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(l0))+376)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	e = r
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Z = *I(p.Add(a, v(u(l1))+4))
	s = Z + e
	if u(s) <= u(Y) {
		d = e
		goto d
	}
	aa = Fn28751(m, l1, s, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	if aa == 0 {
		d = t
		goto d
	}
	*I(p.Add(a, u(c))) = t
	Fn52178(m, 1037, 1024, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	f = 1
e:
	m.G0 = c + 16
	return f
f:
	ak = *I(p.Add(a, u(l1)))
	al = Fn20686(m, l0, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
	goto e
g:
	if l3 == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+376))
	L = *I(p.Add(a, v(u(l0))+380))
	if u(L) < u(k+4) {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = N
	O = *I(p.Add(a, v(u(l0))+376))
	*I(p.Add(a, v(u(l0))+376)) = O + 4
	goto b
h:
	h = 1
	G = *I(p.Add(a, v(u(l0))+448))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, l0+360, l2, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	j = 0
	Fn52178(m, 1878, j, j)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		f = h
		goto e
	}
a:
	return 0
k:
	P = *I(p.Add(a, v(u(l0))+448))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, l0+360, l3, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	l = 0
	Fn52178(m, 1878, l, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	z = 0
	Fn52178(m, 1878, z, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
i:
	U = *I(p.Add(a, v(u(l0))+448))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, n, c+12, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = X
	goto j
d:
	*I(p.Add(a, v(u(l1))+4)) = d
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, v(u(l0))+376))
	ad = *I(p.Add(a, v(u(l0))+380))
	if u(ad) < u(x+d) {
		goto m
	}
	if d == 0 {
		goto n
	}
	base.MemoryCopy(m, w, x, d)
n:
	ae = *I(p.Add(a, v(u(l0))+376))
	*I(p.Add(a, v(u(l0))+376)) = ae + d
	goto f
m:
	af = *I(p.Add(a, v(u(l0))+448))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, n, w, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	y = 0
	Fn52178(m, 1878, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, d, x, g, e, f, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, aj, l i
	var n, o, ak, al, am j
	q = m.G0
	b = q - 64
	m.G0 = b
	r = Fn18717(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		l = 1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = n
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = b + 20
	x = *I(p.Add(a, v(u(l0))+76))
	g = b + 44
	e = w << 5
	f = x
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	o = 0
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+24)) = o
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+32)) = y
	z = Fn19032(m, f, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn28843(m, b+36, (C-B)>>2, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if H == 0 {
		e = e + -32
		f = f + 32
		goto g
	}
d:
	h = 1
j:
	*I(p.Add(a, v(u(b))+12)) = g
	Fn12948(m, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = h
f:
	m.G0 = b + 64
	return l
b:
	return 0
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
h:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = Fn28845(m, l1, c, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	if V != 0 {
		goto d
	}
	ae = Fn18722(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
c:
	L = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn18958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, d, x, g, e, f, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, aj, l i
	var n, o, ak, al, am j
	q = m.G0
	b = q - 64
	m.G0 = b
	r = Fn18717(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		l = 1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = n
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = b + 20
	x = *I(p.Add(a, v(u(l0))+76))
	g = b + 44
	e = w * 56
	f = x
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	o = 0
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+24)) = o
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+32)) = y
	z = Fn19034(m, f, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn28843(m, b+36, (C-B)>>2, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if H == 0 {
		e = e + -56
		f = f + 56
		goto g
	}
d:
	h = 1
j:
	*I(p.Add(a, v(u(b))+12)) = g
	Fn12948(m, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = h
f:
	m.G0 = b + 64
	return l
b:
	return 0
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
h:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = Fn28845(m, l1, c, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	if V != 0 {
		goto d
	}
	ae = Fn18722(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
c:
	L = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn18972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, d, x, g, e, f, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, aj, l i
	var n, o, ak, al, am j
	q = m.G0
	b = q - 64
	m.G0 = b
	r = Fn18717(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		l = 1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = n
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = b + 20
	x = *I(p.Add(a, v(u(l0))+76))
	g = b + 44
	e = w << 5
	f = x
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	o = 0
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+24)) = o
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+32)) = y
	z = Fn19037(m, f, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn28843(m, b+36, (C-B)>>2, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if H == 0 {
		e = e + -32
		f = f + 32
		goto g
	}
d:
	h = 1
j:
	*I(p.Add(a, v(u(b))+12)) = g
	Fn12948(m, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = h
f:
	m.G0 = b + 64
	return l
b:
	return 0
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
h:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = Fn28845(m, l1, c, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	if V != 0 {
		goto d
	}
	ae = Fn18722(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
c:
	L = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn18986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, d, x, g, e, f, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, aj, l i
	var n, o, ak, al, am j
	q = m.G0
	b = q - 64
	m.G0 = b
	r = Fn18717(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		l = 1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = n
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = b + 20
	x = *I(p.Add(a, v(u(l0))+76))
	g = b + 44
	e = w << 5
	f = x
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	o = 0
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+24)) = o
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+32)) = y
	z = Fn19039(m, f, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn28843(m, b+36, (C-B)>>2, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if H == 0 {
		e = e + -32
		f = f + 32
		goto g
	}
d:
	h = 1
j:
	*I(p.Add(a, v(u(b))+12)) = g
	Fn12948(m, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = h
f:
	m.G0 = b + 64
	return l
b:
	return 0
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
h:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = Fn28845(m, l1, c, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	if V != 0 {
		goto d
	}
	ae = Fn18722(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
c:
	L = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn19001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, d, x, g, e, f, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, aj, l i
	var n, o, ak, al, am j
	q = m.G0
	b = q - 64
	m.G0 = b
	r = Fn18717(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		l = 1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = n
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = b + 20
	x = *I(p.Add(a, v(u(l0))+76))
	g = b + 44
	e = w * 96
	f = x
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	o = 0
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+24)) = o
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+32)) = y
	z = Fn19041(m, f, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn28843(m, b+36, (C-B)>>2, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if H == 0 {
		e = e + -96
		f = f + 96
		goto g
	}
d:
	h = 1
j:
	*I(p.Add(a, v(u(b))+12)) = g
	Fn12948(m, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = h
f:
	m.G0 = b + 64
	return l
b:
	return 0
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
h:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = Fn28845(m, l1, c, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	if V != 0 {
		goto d
	}
	ae = Fn18722(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
c:
	L = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn19016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, d, x, g, e, f, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, aj, l i
	var n, o, ak, al, am j
	q = m.G0
	b = q - 64
	m.G0 = b
	r = Fn18717(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		l = 1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = n
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = b + 20
	x = *I(p.Add(a, v(u(l0))+76))
	g = b + 44
	e = w << 7
	f = x
g:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	o = 0
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+24)) = o
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+32)) = y
	z = Fn19045(m, f, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn28843(m, b+36, (C-B)>>2, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if H == 0 {
		e = e + -128
		f = f + 128
		goto g
	}
d:
	h = 1
j:
	*I(p.Add(a, v(u(b))+12)) = g
	Fn12948(m, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = h
f:
	m.G0 = b + 64
	return l
b:
	return 0
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
h:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = Fn28845(m, l1, c, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	if V != 0 {
		goto d
	}
	ae = Fn18722(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
c:
	L = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	Fn12948(m, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
}
func Fn19250(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, Z, aa, d, ab, ac, ad, f, ae, af, C, ag, ah, ai, g, k i
	var aj, ak, D, al, c, am, an, ao, ap, E, n, o, q, F, G, K i
	var L, N, r, O, aq, P, ar, as, at, au, s, av, aw, ax, ay, t i
	var Q, R, az, aA, S, T, U, aB, aC, V, aD, aE, w, aF, x, aG i
	var aH, aI, aJ, l, aK, aL, y, aM, aN, aO, z, aP, aQ, W, A, X i
	var Y i
	var aR, aS, aT j
	e = 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if Z != e {
		Y = -1
		goto d
	}
	aa = 0
	*B(p.Add(a, v(u(l0))+16)) = b(aa)
	d = *I(p.Add(a, v(u(l0))+8))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1689, 1))))
	if ab&1 != 0 {
		g = e
		k = d
		goto c
	}
	ac = *I(p.Add(a, v(u(d))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 296, 4)))
	if ad != 0 {
		g = e
		k = d
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+12))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 1))))
	if ae != 0 {
		g = e
		k = d
		goto c
	}
	af = i(*B(p.Add(a, u(f))))
	if af != 0 {
		g = e
		k = d
		goto c
	}
	C = *I(p.Add(a, v(u(f))+8))
	if C == 0 {
		goto h
	}
	ag = *I(p.Add(a, v(u(f))+20))
	ah = *I(p.Add(a, v(u(f))+16))
	base.MemoryCopy(m, ag, ah, C)
h:
	ai = *I(p.Add(a, v(u(l0))+8))
	g = 0
	k = ai
c:
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, v(u(l0))+12))
	D = Fn25299(m, aj, k, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(D)
	if D == 0 {
		goto i
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(am)), 1689, 2))) = h(an)
	return -1
d:
	return Y
a:
	return 0
i:
	if g != 0 {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	ap = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+8))
	n = 0
	if E == n {
		r = n
		goto e
	}
	o = ao
	q = ap
	F = E
k:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if G != K {
		goto l
	}
	L = 1
	N = F + -1
	if N != 0 {
		o = o + L
		q = q + L
		F = N
		goto k
	}
	r = n
e:
	if r == 0 {
		goto m
	}
j:
	O = *I(p.Add(a, v(u(l0))+8))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1689, 1))))
	if aq&2 != 0 {
		s = c
		goto f
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if aR != 0 {
		s = c
		goto f
	}
	P = *I(p.Add(a, v(u(O))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 288, 4)))
	m.T0[as].(func(*base.Module, i))(m, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+12))
	s = au
f:
	av = Fn19251(m, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto n
	}
	ax = *I(p.Add(a, v(u(l0))+8))
	ay = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 1689, 2))) = h(ay)
	return -1
b:
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 1689, 1))))
	W = aQ & 2
	if W != 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if A == 0 {
		goto g
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(A))) = aT + 1
g:
	if W != 0 {
		goto o
	}
	X = 0
p:
	Y = X
	goto d
m:
	l = *I(p.Add(a, v(u(l0))+8))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1689, 1))))
	if aK&2 != 0 {
		goto b
	}
	aL = *I(p.Add(a, u(l)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 356, 4)))
	if y == 0 {
		z = c
		goto q
	}
	if y == 0 {
		goto r
	}
	aM = *I(p.Add(a, v(u(l))+236))
	aN = *I(p.Add(a, v(u(l))+240))
	base.MemoryCopy(m, aM, aN, y)
r:
	aO = *I(p.Add(a, v(u(l0))+12))
	z = aO
q:
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 8)))
	*J(p.Add(a, v(u(z))+56)) = aS + 1
	goto b
l:
	r = G - K
	goto e
n:
	t = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	if Q != 0 {
		S = 1
		T = Q
		goto s
	}
	R = -1
	az = *I(p.Add(a, v(u(t))+4))
	aA = *I(p.Add(a, v(u(t))+16))
	S = i(j(R<<(uint(az)%32)) ^ j(R))
	T = aA
s:
	U = *I(p.Add(a, v(u(l0))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 56, 4)))
	V = Fn14719(m, aB, aC, T, S, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if V != 0 {
		goto t
	}
	aE = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 56, 8))) = 1
	w = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 356, 4)))
	if x == 0 {
		goto b
	}
	if x == 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 240, 4)))
	aH = *I(p.Add(a, v(u(w))+236))
	base.MemoryCopy(m, aG, aH, x)
	goto b
t:
	aI = Fn18612(m, l0, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return aI
o:
	X = -1
	goto p
}
func Fn19843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, d, X, w, x, y, z, Y, Z, c, aa, A, ab, ac, C, D i
	var ad, ae, af, E, n, ag, ah, o, ai, F, k, aj, ak, G, al, am i
	var q, K, r, L, N, an, O, ao, l, P, ap, aq, ar, Q, s, as i
	var at, au, R, t, g i
	var e, av, aw, S, T, f, ax, ay, U, V j
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	x = *I(p.Add(a, v(u(l3))+24))
	if w == x {
		goto b
	}
	y = w - x
	if u(y) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	z = 0
	Fn52178(m, 1582, z, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	g = z
a:
	m.G0 = d + 32
	return g
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, Z, 9685386)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if y != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	A = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ab = *I(p.Add(a, v(u(l3))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	C = 2
	D = *I(p.Add(a, v(u(l3))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(C)%32)+i(u(D)>>6)&67108860)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+D&255<<(uint(C)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = av
	af = 12
	aw = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	E = 15060140
	*I(p.Add(a, v(u(c))+44)) = E
	n = 0
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ag = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ag)
	ah = 256
	*H(p.Add(a, v(u(c))+96)) = h(ah)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	o = 1
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = e
	ai = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ai&4096 != 0 {
		goto f
	}
	F = 3
g:
	*I(p.Add(a, v(u(c))+52)) = F
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = S
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = T
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ae
	aj = 31
	*B(p.Add(a, v(u(c))+104)) = b(aj)
	ak = 5
	*B(p.Add(a, v(u(c))+98)) = b(ak)
	*I(p.Add(a, v(u(c))+80)) = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10154412
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = T
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	K = al + am<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	L = 6
	N = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(r)>>(uint(L)%32))&N)), 0, 4)))
	O = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+r&O<<(uint(q)%32))), 0, 4)))
	l = 1
	P = r + l
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(P)>>(uint(L)%32))&N)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+P&O<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	ar = 12
	ay = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Q = 15060140
	*I(p.Add(a, v(u(c))+44)) = Q
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = Q
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	R = 3
i:
	*I(p.Add(a, v(u(c))+52)) = R
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = U
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = V
	t = 1
	*I(p.Add(a, v(u(c))+136)) = t
	*B(p.Add(a, v(u(c))+132)) = b(t)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*I(p.Add(a, v(u(c))+124)) = aq
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, u(c))) = 10155204
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = V
	g = c
	goto a
f:
	F = o
	goto g
h:
	R = l
	goto i
}
func Fn19880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, d, X, w, x, y, z, Y, Z, c, aa, A, ab, ac, C, D i
	var ad, ae, af, E, n, ag, ah, o, ai, F, k, aj, ak, G, al, am i
	var q, K, r, L, N, an, O, ao, l, P, ap, aq, ar, Q, s, as i
	var at, au, R, t, g i
	var e, av, aw, S, T, f, ax, ay, U, V j
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	x = *I(p.Add(a, v(u(l3))+24))
	if w == x {
		goto b
	}
	y = w - x
	if u(y) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	z = 0
	Fn52178(m, 1582, z, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	g = z
a:
	m.G0 = d + 32
	return g
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, Z, 9685386)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if y != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	A = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ab = *I(p.Add(a, v(u(l3))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	C = 2
	D = *I(p.Add(a, v(u(l3))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(C)%32)+i(u(D)>>6)&67108860)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+D&255<<(uint(C)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = av
	af = 12
	aw = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	E = 15060140
	*I(p.Add(a, v(u(c))+44)) = E
	n = 0
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ag = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ag)
	ah = 256
	*H(p.Add(a, v(u(c))+96)) = h(ah)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	o = 1
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = e
	ai = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ai&4096 != 0 {
		goto f
	}
	F = 3
g:
	*I(p.Add(a, v(u(c))+52)) = F
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = S
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = T
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ae
	aj = 31
	*B(p.Add(a, v(u(c))+104)) = b(aj)
	ak = 5
	*B(p.Add(a, v(u(c))+98)) = b(ak)
	*I(p.Add(a, v(u(c))+80)) = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10159560
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = T
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	K = al + am<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	L = 6
	N = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(r)>>(uint(L)%32))&N)), 0, 4)))
	O = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+r&O<<(uint(q)%32))), 0, 4)))
	l = 1
	P = r + l
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(P)>>(uint(L)%32))&N)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+P&O<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	ar = 12
	ay = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Q = 15060140
	*I(p.Add(a, v(u(c))+44)) = Q
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = Q
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	R = 3
i:
	*I(p.Add(a, v(u(c))+52)) = R
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = U
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = V
	t = 1
	*I(p.Add(a, v(u(c))+136)) = t
	*B(p.Add(a, v(u(c))+132)) = b(t)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*I(p.Add(a, v(u(c))+124)) = aq
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, u(c))) = 10160352
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = V
	g = c
	goto a
f:
	F = o
	goto g
h:
	R = l
	goto i
}
func Fn19964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, d, Z, t, w, x, y, aa, ab, c, ac, z, ad, ae, A, C i
	var af, ag, ah, D, l, ai, aj, n, ak, E, o, F, al, am, G, an i
	var ao, q, K, r, L, N, ap, O, aq, k, P, ar, as, at, Q, s i
	var au, av, aw, R, S, T, g i
	var e, ax, ay, U, V, f, az, aA, W, X j
	Y = m.G0
	d = Y - 32
	m.G0 = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto b
	}
	x = t - w
	if u(x) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	y = 0
	Fn52178(m, 1582, y, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	g = y
a:
	m.G0 = d + 32
	return g
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, ab, 9685386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if x != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	z = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ad = *I(p.Add(a, v(u(l3))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	A = 2
	C = *I(p.Add(a, v(u(l3))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<(uint(A)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+C&255<<(uint(A)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	ah = 12
	ay = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(c))+44)) = D
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ai = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ai)
	aj = 256
	*H(p.Add(a, v(u(c))+96)) = h(aj)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	n = 1
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = e
	ak = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ak&4096 != 0 {
		goto f
	}
	E = 3
g:
	*I(p.Add(a, v(u(c))+52)) = E
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = U
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = V
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = o
	F = 0
	*I(p.Add(a, v(u(c))+112)) = F
	*I(p.Add(a, v(u(c))+120)) = ag
	al = 31
	*B(p.Add(a, v(u(c))+104)) = b(al)
	am = 5
	*B(p.Add(a, v(u(c))+98)) = b(am)
	*I(p.Add(a, v(u(c))+80)) = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(F)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10868960
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = V
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	an = *I(p.Add(a, v(u(l3))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	K = an + ao<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	L = 6
	N = 67108860
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(r)>>(uint(L)%32))&N)), 0, 4)))
	O = 255
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+r&O<<(uint(q)%32))), 0, 4)))
	k = 1
	P = r + k
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(P)>>(uint(L)%32))&N)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+P&O<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = az
	at = 12
	aA = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 8))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Q = 15060140
	*I(p.Add(a, v(u(c))+44)) = Q
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = Q
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	au = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(au)
	av = 256
	*H(p.Add(a, v(u(c))+96)) = h(av)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = f
	aw = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aw&4096 != 0 {
		goto h
	}
	R = 3
i:
	*I(p.Add(a, v(u(c))+52)) = R
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = W
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = X
	S = 1
	*I(p.Add(a, v(u(c))+136)) = S
	*B(p.Add(a, v(u(c))+132)) = b(S)
	*I(p.Add(a, v(u(c))+128)) = 2
	T = 0
	*I(p.Add(a, v(u(c))+112)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(T)
	*I(p.Add(a, v(u(c))+124)) = as
	*I(p.Add(a, v(u(c))+120)) = aq
	*I(p.Add(a, u(c))) = 10868176
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = X
	g = c
	goto a
f:
	E = n
	goto g
h:
	R = k
	goto i
}
func Fn19966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, d, Z, t, w, x, y, aa, ab, c, ac, z, ad, ae, A, C i
	var af, ag, ah, D, l, ai, aj, n, ak, E, o, F, al, am, G, an i
	var ao, q, K, r, L, N, ap, O, aq, k, P, ar, as, at, Q, s i
	var au, av, aw, R, S, T, g i
	var e, ax, ay, U, V, f, az, aA, W, X j
	Y = m.G0
	d = Y - 32
	m.G0 = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto b
	}
	x = t - w
	if u(x) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	y = 0
	Fn52178(m, 1582, y, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	g = y
a:
	m.G0 = d + 32
	return g
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, ab, 9685386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if x != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	z = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ad = *I(p.Add(a, v(u(l3))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	A = 2
	C = *I(p.Add(a, v(u(l3))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<(uint(A)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+C&255<<(uint(A)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	ah = 12
	ay = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(c))+44)) = D
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ai = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ai)
	aj = 256
	*H(p.Add(a, v(u(c))+96)) = h(aj)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	n = 1
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = e
	ak = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ak&4096 != 0 {
		goto f
	}
	E = 3
g:
	*I(p.Add(a, v(u(c))+52)) = E
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = U
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = V
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = o
	F = 0
	*I(p.Add(a, v(u(c))+112)) = F
	*I(p.Add(a, v(u(c))+120)) = ag
	al = 31
	*B(p.Add(a, v(u(c))+104)) = b(al)
	am = 5
	*B(p.Add(a, v(u(c))+98)) = b(am)
	*I(p.Add(a, v(u(c))+80)) = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(F)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10870528
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = V
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	an = *I(p.Add(a, v(u(l3))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	K = an + ao<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	L = 6
	N = 67108860
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(r)>>(uint(L)%32))&N)), 0, 4)))
	O = 255
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+r&O<<(uint(q)%32))), 0, 4)))
	k = 1
	P = r + k
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(P)>>(uint(L)%32))&N)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+P&O<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = az
	at = 12
	aA = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 8))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Q = 15060140
	*I(p.Add(a, v(u(c))+44)) = Q
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = Q
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	au = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(au)
	av = 256
	*H(p.Add(a, v(u(c))+96)) = h(av)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = f
	aw = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aw&4096 != 0 {
		goto h
	}
	R = 3
i:
	*I(p.Add(a, v(u(c))+52)) = R
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = W
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = X
	S = 1
	*I(p.Add(a, v(u(c))+136)) = S
	*B(p.Add(a, v(u(c))+132)) = b(S)
	*I(p.Add(a, v(u(c))+128)) = 2
	T = 0
	*I(p.Add(a, v(u(c))+112)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(T)
	*I(p.Add(a, v(u(c))+124)) = as
	*I(p.Add(a, v(u(c))+120)) = aq
	*I(p.Add(a, u(c))) = 10869744
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = X
	g = c
	goto a
f:
	E = n
	goto g
h:
	R = k
	goto i
}
func Fn20438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, g, x, y, z, A, l, C, D, n, E, F, G, K i
	var L, d, N, O, P, e, Q, o, R, q, T, U, V, W, X, Y i
	var f, Z, aa, ab, ac, ad, r, ae, af, ag, ah, s, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA j
	_, _, _ = Q, T, ak
	t = m.G0
	c = t - 32
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if w < 0 {
		goto d
	}
	ax = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ax
	g = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = x
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 2))) = h(l)
	C = *I(p.Add(a, u(l0)))
	D = i(*S(p.Add(a, v(u(l0))+11)))
	if D < l {
		goto f
	}
	n = l0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	E = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, c+20, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(L)
	d = Fn9646(m, c+20, 488272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn7974(m, c+8, 1409169, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+8))
	e = i(*S(p.Add(a, v(u(c))+19)))
	Q = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	o = c + 8
i:
	R = *I(p.Add(a, v(u(c))+12))
	if e < 0 {
		goto j
	}
	q = e
k:
	T = Fn7953(m, d, o, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto l
	}
	f = l0 + 12
	Z = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < Z {
		goto m
	}
	aa = *I(p.Add(a, v(u(c))+8))
	ab = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if ad < 0 {
		goto n
	}
	r = d
o:
	ae = *I(p.Add(a, k[6]))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, r, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto p
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		goto q
	}
	ai = *I(p.Add(a, k[6]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
q:
	*I(p.Add(a, u(f))) = 0
p:
	au = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < au {
		goto c
	}
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
c:
	m.G0 = c + 32
	return l0
d:
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, y, z)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto e
	}
r:
	return 0
f:
	n = C
	goto g
b:
	aq = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < ar {
		goto s
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto r
a:
	am = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < an {
		goto t
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
l:
	V = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < W {
		goto u
	}
	X = *I(p.Add(a, v(u(c))+8))
	Y = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, X, Y&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
h:
	o = P
	goto i
j:
	q = R
	goto k
n:
	r = ac
	goto o
}
func Fn20449(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, e, L, N, z, O, P, Q, R, S, b, T, U, g, A, V i
	var h, C, c, D, l, W, X, Y, E, d, Z, n, o, aa, ab, q i
	var F, f, G, r, H, s, ac, t, w, ad, x, y, ae, af, ag, ah i
	var ai, aj, ak, al, am i
	var an j
	_, _, _ = ae, ah, ak
	K = m.G0
	e = K - 16
	m.G0 = e
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if L != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if z == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	b = Fn9626(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	A = Fn64572(m, U, 65536, g, g)
	a = m.M
	if A == g {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 1
i:
	V = *I(p.Add(a, u(b)))
	h = 0
	C = Fn64572(m, V, 2, h, h)
	a = m.M
	if C == h {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 15122
j:
	c = 39
k:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[7]))), 0, 1))))
	if D == 47 {
		goto e
	}
	if D == 92 {
		goto e
	}
	c = c + -1
	goto k
d:
	m.G0 = e + 16
	return l0
b:
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 0
	goto d
l:
	ak = Fn9629(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	goto b
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = 0
	if (c+-3)&-9 != 20 {
		d = l
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 1))))
	if W != 112 {
		d = l
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 1))))
	if X != 108 {
		d = l
		goto c
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 1))))
	if Y == 95 {
		goto m
	}
	E = 0
n:
	d = E
c:
	if d == 0 {
		goto g
	}
	Z = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, Z, 512, n, n)
	a = m.M
	if o == n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = d
	aa = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aa
g:
	ab = *I(p.Add(a, u(b)))
	q = 0
	F = Fn64572(m, ab, 128, q, q)
	a = m.M
	if F == q {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 568
o:
	f = 35
p:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[10]))), 0, 1))))
	if G == 47 {
		goto h
	}
	if G == 92 {
		goto h
	}
	r = -1
	H = f + r
	if H != r {
		f = H
		goto p
	}
	s = r
q:
	ac = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, ac, 64, t, t)
	a = m.M
	if w == t {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 34 - s
	*I(p.Add(a, u(w))) = s + 513522
r:
	ad = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, ad, 256, x, x)
	a = m.M
	if y == x {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 10
	*I(p.Add(a, u(y))) = 1466707
s:
	ae = Fn9627(m, b, 15122, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto t
	}
	goto l
m:
	E = 305676
	goto n
t:
	ag = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ah = Fn9629(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
h:
	s = f
	goto q
f:
	return 0
}
func Fn21864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, d, t, w, x, y, z, A, C, D, g, E, F, G, H i
	var h, K, k, l, L, N, n, o, e, O, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, q, ai, aj i
	var ak, al, am, an, ao, ap, r, aq, ar, as, c i
	var at, au j
	_, _ = Y, ab
	s = m.G0
	b = s - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if d == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = 1
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
c:
	m.G0 = b + 32
	return c
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if E == 0 {
		goto e
	}
	Fn20658(m, b+16, l1, 1, 10231787, 128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(b))+16)))
	if G&1 == 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(b))+20))
	h = 0
	Fn20661(m, H, 10242896, 383293, 5, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
h:
	k = *I(p.Add(a, u(l1)))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = l
	*J(p.Add(a, u(b))) = 0
	if k == l {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L == 0 {
		goto d
	}
	Fn20658(m, b, l1, 0, 10231536, 128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
d:
	n = l0 + 116
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if e == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	if Q == 0 {
		n = o
		goto i
	}
	f = 1
k:
	ad = i(*B(p.Add(a, u(b))))
	if ad&1 == 0 {
		goto l
	}
	ae = *I(p.Add(a, v(u(b))+4))
	af = *I(p.Add(a, v(u(b))+8))
	ag = i(*B(p.Add(a, v(u(b))+2)))
	ah = i(*B(p.Add(a, v(u(b))+1)))
	if ah != 0 {
		goto m
	}
	q = 2
n:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 10214465, 1))))
	Fn20663(m, ae, af, ag, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto o
	}
l:
	al = i(*B(p.Add(a, v(u(b))+16)))
	if al&1 == 0 {
		c = f
		goto c
	}
	am = *I(p.Add(a, v(u(b))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ao = i(*B(p.Add(a, v(u(b))+18)))
	ap = i(*B(p.Add(a, v(u(b))+17)))
	if ap != 0 {
		goto p
	}
	r = 2
q:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 10214465, 1))))
	Fn20663(m, am, an, ao, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto r
	}
	c = f
	goto c
a:
	return 0
b:
	aa = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = Fn10058(m, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	goto d
s:
	f = V
	goto k
f:
	X = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = Fn10058(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
j:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	goto s
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = 3
	goto n
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r = 3
	goto q
}
func Fn22622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, b, c, D, E, aj, F, ak, al, am, an, G, o, ao, d, ap i
	var aq, ar, H, K, L, as, N, aW, O, aX, at, aY, P, q, r, e i
	var s, au, av, aw, f, t, Q, R, S, T, ax, U, ay, az, aA, aB i
	var V, w, aC, g, aD, aE, aF, W, X, Y, aG, Z, aZ, aa, a0, aH i
	var a1, ab, x, y, h, z, aI, aJ, aK, k, A, ac, ad, ae i
	var a2, a3, af, a4, aL, a5, a6, aM, ag, a7, aN, B, aO, a8, a9, aP j
	var l, ba, bb, ah, bc, aQ, bd, be, aR, ai, bf, aS, C, aT, bg, bh j
	var aU, n, bi, bj j
	aV = m.G0
	b = aV - 112
	m.G0 = b
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, v(u(b))+88)) = a3
	c = b + 56
	D = b + 88
	af = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	if af&1 == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, u(c))) = b + 104
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = j(v(a4&af) >> 1)
i:
	as = 0
	a7 = *J(p.Add(a, v(u(b))+88))
	N = base.I32_wrap_i64(a7)
	if N&1 != 0 {
		O = as
		goto j
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = N + aW<<3 + 8
j:
	aX = *I(p.Add(a, v(u(b))+80))
	at = *I(p.Add(a, v(u(b))+72))
	aN = *J(p.Add(a, v(u(b))+64))
	if aN != 0 {
		goto k
	}
	if at == O {
		R = as
		goto l
	}
k:
	aY = *I(p.Add(a, v(u(b))+76))
	P = 0
	q = at
	B = aN
	r = aY
a:
	aO = (B + -1) & B
	if aO != 0 {
		f = q
		l = aO
		t = r
		goto b
	}
	e = q
	s = r
m:
	if e != aX {
		goto n
	}
	f = e
	l = 0
	t = s
b:
	Q = P + 1
	if l != 0 {
		P = Q
		q = f
		B = l
		r = t
		goto a
	}
	if f != O {
		P = Q
		q = f
		B = l
		r = t
		goto a
	}
	R = Q
l:
	ba = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+40)) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(b))+32)) = bb
	S = b + 32
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if ah&1 == 0 {
		goto o
	}
	*J(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, u(b))) = b + 48
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = j(v(bc&ah) >> 1)
p:
	aG = 0
	bf = *J(p.Add(a, v(u(b))+32))
	Z = base.I32_wrap_i64(bf)
	if Z&1 != 0 {
		aa = aG
		goto q
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = Z + aZ<<3 + 8
q:
	a0 = *I(p.Add(a, v(u(b))+24))
	aH = *I(p.Add(a, v(u(b))+16))
	aS = *J(p.Add(a, v(u(b))+8))
	if aS != 0 {
		goto r
	}
	if aH == aa {
		ad = aG
		goto s
	}
r:
	a1 = *I(p.Add(a, v(u(b))+20))
	ab = 0
	x = aH
	C = aS
	y = a1
c:
	aT = (C + -1) & C
	if aT != 0 {
		k = x
		n = aT
		A = y
		goto d
	}
	h = x
	z = y
t:
	if h != a0 {
		goto u
	}
	k = h
	n = 0
	A = z
d:
	ac = ab + 1
	if n != 0 {
		ab = ac
		x = k
		C = n
		y = A
		goto c
	}
	if k != aa {
		ab = ac
		x = k
		C = n
		y = A
		goto c
	}
	ad = ac
s:
	if u(ad) <= u(R) {
		goto v
	}
	ae = 0
e:
	m.G0 = b + 112
	return ae
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = b + 104
	E = base.I32_wrap_i64(af)
	aj = E + 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ak = F << 3
	al = aj + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aL = 0
	if F != 0 {
		goto w
	}
	H = -64
	K = am + 8
	L = aj
	ag = aL
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = H
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, v(u(c))+16)) = L
	*J(p.Add(a, v(u(c))+8)) = ag
	goto i
w:
	an = 16
	G = 0
	o = E + an
	ao = ak
	d = am + an
x:
	ap = -8
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+ap)), 0, 8)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(o+ap)), 0, 8)))
	aM = a5 & a6
	if base.B2i32(aM == 0) == 0 {
		goto y
	}
	aq = 8
	ar = ao + -8
	if ar != 0 {
		G = G + 64
		o = o + aq
		ao = ar
		d = d + aq
		goto x
	}
	H = F<<6 + -64
	K = d
	L = al
	ag = aL
	goto f
y:
	H = G
	K = d
	L = o
	ag = aM
	goto f
z:
	f = aw
	l = aP
	t = av
	goto b
n:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	au = 8
	av = s + au
	aw = e + au
	aP = a9 & a8
	if aP == 0 {
		e = aw
		s = av
		goto m
	}
	goto z
o:
	*I(p.Add(a, u(b))) = b + 48
	T = base.I32_wrap_i64(ah)
	ax = T + 8
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ay = U << 3
	az = ax + ay
	*I(p.Add(a, v(u(b))+24)) = az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = 0
	if U != 0 {
		goto A
	}
	W = -64
	X = aA + 8
	Y = ax
	ai = aQ
g:
	*I(p.Add(a, v(u(b))+28)) = W
	*I(p.Add(a, v(u(b))+20)) = X
	*I(p.Add(a, v(u(b))+16)) = Y
	*J(p.Add(a, v(u(b))+8)) = ai
	goto p
A:
	aB = 16
	V = 0
	w = T + aB
	aC = ay
	g = aA + aB
B:
	aD = -8
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(g+aD)), 0, 8)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(w+aD)), 0, 8)))
	aR = bd & be
	if base.B2i32(aR == 0) == 0 {
		goto C
	}
	aE = 8
	aF = aC + -8
	if aF != 0 {
		V = V + 64
		w = w + aE
		aC = aF
		g = g + aE
		goto B
	}
	W = U<<6 + -64
	X = g
	Y = az
	ai = aQ
	goto g
C:
	W = V
	X = g
	Y = w
	ai = aR
	goto g
D:
	k = aK
	n = aU
	A = aJ
	goto d
u:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aI = 8
	aJ = z + aI
	aK = h + aI
	aU = bh & bg
	if aU == 0 {
		h = aK
		z = aJ
		goto t
	}
	goto D
v:
	if !(u(R) <= u(ad)) {
		ae = 1
		goto e
	}
	bi = *J(p.Add(a, v(u(l1))+8))
	bj = *J(p.Add(a, v(u(l2))+8))
	ae = base.B2i32(v(bi) < v(bj))
	goto e
}
func Fn23845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, d, J, b, e, K, n, t, A, B, h, L, c, j, N i
	var w, O, P, Q, C, o, R, f, D, S, g, E, q, T, x, k i
	var U, y, V, r, W, l, F, X, s, Y, z, Z i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	d = Fn23846(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = base.I32_popcnt(b)
	if 1 < u(e) {
		goto l
	}
	n = (b + -1) & d
b:
	t = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t+n<<2)), 0, 4)))
	if A == 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if B == 0 {
		goto a
	}
	h = b + -1
	L = *I(p.Add(a, u(l1)))
	c = B
m:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if j == d {
		goto n
	}
	if 1 < u(e) {
		goto o
	}
	w = j & h
c:
	if w == n {
		goto d
	}
a:
	return
k:
	return
l:
	if u(d) < u(b) {
		n = d
		goto b
	}
	K = base.I32_rem_u_s(d, b)
	n = K
	goto b
p:
	o = *I(p.Add(a, u(c)))
	if 1 < u(e) {
		goto q
	}
	f = h & d
e:
	D = t + f<<2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	g = S
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if E != c {
		g = E
		goto r
	}
	if g == l0+8 {
		goto s
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(e) {
		goto t
	}
	x = q & h
f:
	if x == f {
		r = o
		goto u
	}
s:
	if o == 0 {
		goto v
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(e) {
		goto w
	}
	y = k & h
g:
	if y == f {
		l = k
		F = o
		goto h
	}
v:
	*I(p.Add(a, u(D))) = 0
	V = *I(p.Add(a, u(c)))
	r = V
u:
	if r != 0 {
		goto x
	}
	z = 0
i:
	*I(p.Add(a, u(g))) = z
	*I(p.Add(a, u(c))) = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = Z + -1
	Fn9018(m, c, 12)
	a = m.M
	goto a
d:
	C = *I(p.Add(a, u(c)))
	if C != 0 {
		c = C
		goto m
	}
	goto a
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	if P == Q {
		goto p
	}
	goto d
o:
	if u(j) < u(b) {
		w = j
		goto c
	}
	N = base.I32_rem_u_s(j, b)
	w = N
	goto c
q:
	if u(d) < u(b) {
		f = d
		goto e
	}
	R = base.I32_rem_u_s(d, b)
	f = R
	goto e
h:
	if 1 < u(e) {
		goto y
	}
	s = l & h
j:
	if s == f {
		z = F
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t+s<<2)), 0, 4))) = g
	Y = *I(p.Add(a, u(c)))
	z = Y
	goto i
t:
	if u(q) < u(b) {
		x = q
		goto f
	}
	T = base.I32_rem_u_s(q, b)
	x = T
	goto f
w:
	if u(k) < u(b) {
		y = k
		goto g
	}
	U = base.I32_rem_u_s(k, b)
	y = U
	goto g
x:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	l = W
	F = r
	goto h
y:
	if u(l) < u(b) {
		s = l
		goto j
	}
	X = base.I32_rem_u_s(l, b)
	s = X
	goto j
}
func Fn25223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, l, n, f, E, o, V, F, W, G, H, X, c i
	var Y, Z, q, K, aa, r, L, d, N, g, ab, ac, ad, O, e, ae i
	var s, t, af, ag, w, P, h, Q, x, R, y, ah, z, A, ai, C i
	var D, aj, ak, al, am, an, ao, ap i
	var aq j
	_, _, _ = aj, am, ao
	S = m.G0
	b = S - 48
	m.G0 = b
	if l0 == 0 {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	l = 1287
	n = 0
	f = -40
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 4)))
	if l < o {
		goto c
	}
	if E+o <= l {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	F = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+(l-o)<<(uint(F)%32)+n<<(uint(F)%32))), 0, 4)))
	H = W
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l2
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn25222(m, l0, 1, 1287, H, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	m.G0 = b + 48
	return
g:
	c = Fn9626(m, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	K = Fn64572(m, Z, 65536, q, q)
	a = m.M
	if K == q {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 2
k:
	aa = *I(p.Add(a, u(c)))
	r = 0
	L = Fn64572(m, aa, 2, r, r)
	a = m.M
	if L == r {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 11068
l:
	d = 33
m:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if N == 47 {
		goto d
	}
	if N == 92 {
		goto d
	}
	d = d + -1
	goto m
n:
	H = 433701
	goto i
c:
	G = f + 4
	if G != 0 {
		n = E + n
		f = G
		goto h
	}
	goto n
a:
	return
d:
	g = 0
	if i(1)<<(uint(d+-3)%32)&46137344 == g {
		e = g
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if ab != 112 {
		e = g
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 1))))
	if ac != 108 {
		e = g
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 1))))
	if ad == 95 {
		goto o
	}
	O = 0
p:
	e = O
b:
	if e == 0 {
		goto e
	}
	ae = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, ae, 512, s, s)
	a = m.M
	if t == s {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	af = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = af
e:
	ag = *I(p.Add(a, u(c)))
	w = 0
	P = Fn64572(m, ag, 128, w, w)
	a = m.M
	if P == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 714
q:
	h = 29
r:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[16]))), 0, 1))))
	if Q == 47 {
		goto f
	}
	if Q == 92 {
		goto f
	}
	x = -1
	R = h + x
	if R != x {
		h = R
		goto r
	}
	y = x
s:
	ah = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, ah, 64, z, z)
	a = m.M
	if A == z {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 28 - y
	*I(p.Add(a, u(A))) = y + 507632
t:
	ai = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, ai, 256, C, C)
	a = m.M
	if D == C {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 20
	*I(p.Add(a, u(D))) = 261667
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	*I(p.Add(a, u(b))) = l1
	aj = Fn9627(m, c, 11068, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto v
	}
	ao = Fn9629(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
o:
	O = 305676
	goto p
v:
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
f:
	y = h
	goto s
}
func Fn25490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, bv, bw, ar, ac, bx, by, bz, as, bA, bB, bC, at, bD, bE, bF i
	var au, bG, f, av, aw, bH, ax, c, ay, bI, az, bJ, w, k, bK, ad i
	var aA, bL, ae, aB, bM, W, bN, aC, bO, X, bP, aD, q, aE, aF, aG i
	var bQ, bR, bS, aH, x, K, bT, bU, aI, bV, bW, bX, aJ, y, aK, aL i
	var L, aM, af, aN, aO, bY, bZ, N, aP, ag, aQ, aR, b0, b1, Y, O i
	var ah, z, aS, b2, b3, b4, P, b5, b6, aT, b7, aU, b8, aV, ai, b9 i
	var ca, aW, cb, aX, cc, cd, ce, cf, A, s, cg, ch, ci, cj, aj, g i
	var ck, cl, cm, aY, cn, co, cp, n, cq, cr, aZ, cs, ct, cu, cv, a0 i
	var cw, cx, cy, o, cz, cA, a1, cB, cC, cD, cE, a2, cF, cG, cH, d i
	var a3, cI, a4, cJ, C, l, cK, ak, a5, cL, al, a6, cM, Z, cN, a7 i
	var cO, aa, cP, a8, r, a9, ba, bb, cQ, cR, cS, bc, D, Q, cT, cU i
	var bd, cV, cW, cX, be, E, bf, bg, R, bh, am, bi, bj, cY, cZ, S i
	var bk, an, bl, bm, c0, c1, ab, T, ao, F, bn, c2, c3, c4, V, c5 i
	var c6, bo, c7, bp, c8, bq, ap, c9, da, br, db, bs, dc, dd, de, df i
	var G, t, dg, dh, di, dj, aq, dk, bt i
	var dl, dm, bu, dn j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 6384, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8964, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 72, 4)))
	if bw != 3 {
		goto w
	}
	ar = l2 + 7700
I:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if ac == 0 {
		goto w
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 220, 4)))
	if bx != 3170 {
		ar = ac + 236
		goto I
	}
x:
	return 258
w:
	by = *I(p.Add(a, v(u(l2))+1036))
	if u(by) < 1048577 {
		goto n
	}
	bz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(6288), 4)))))
	if bz == 0 {
		goto J
	}
	as = 0
	Fn52178(m, 1317, as, as)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto k
	}
	goto x
n:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if f < 0 {
		goto K
	}
	*I(p.Add(a, v(u(e))+20)) = -1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = dl
	aw = 8
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(av+aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aw)), 0, 4))) = bH
	ax = 0
	*I(p.Add(a, v(u(e))+24)) = ax
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 8)))
	bu = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.I64_rotl(dm, bu)
	dn = *J(p.Add(a, v(u(e))+36))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.I64_rotl(dn, bu)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	if c == ax {
		bt = f
		goto y
	}
	ay = 0
	if f == 411 {
		aj = ay
		goto z
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if bI&1 != 0 {
		aj = ay
		goto z
	}
	if 528 < f {
		goto L
	}
	if 442 < f {
		goto M
	}
	if 291 < f {
		goto N
	}
	if f == 0 {
		goto O
	}
	az = 41
	if f != az {
		goto c
	}
	bJ = *I(p.Add(a, u(c)))
	w = bJ + 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(w) <= u(k) {
		goto P
	}
o:
	A = az
	s = k
i:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(cg) < u(s+2) {
		goto Q
	}
	ch = *I(p.Add(a, v(u(c))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(ch+s)), 0, 2))) = h(A)
	ci = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = ci + 2
a:
	aj = c
z:
	*I(p.Add(a, v(u(e))+124)) = aj
	return f
J:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	at = bB - bC
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if u(at) < u(bD) {
		goto n
	}
	*I(p.Add(a, v(u(e))+132)) = at + 65536
	bE = Fn24175(m, l2, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto k
	}
	if bE != 0 {
		goto n
	}
	au = 0
	Fn52178(m, 1317, au, au)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		goto x
	}
k:
	return 0
y:
	return bt
K:
	g = Fn25491(m, l0, l2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto k
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = cl
	cm = *I(p.Add(a, v(u(e))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = cm
	if g != 892 {
		goto R
	}
	aY = Fn25491(m, l0, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto k
	}
	if aY != 734 {
		goto S
	}
	co = *I(p.Add(a, v(u(e))+68))
	*I(p.Add(a, v(u(l1))+4)) = co
	cp = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = cp
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	if n != 0 {
		goto T
	}
	return 894
c:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(cc) < u(aX+2) {
		goto U
	}
	cd = *I(p.Add(a, v(u(c))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(cd+aX)), 0, 2))) = h(f)
	ce = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = ce + 2
	goto a
O:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(ai) < 2 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(b9) < u(ai) {
		goto a
	}
	ca = *I(p.Add(a, v(u(c))+48))
	aW = ai + -2
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(ca+aW)), 0, 2))))
	if cb != 59 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = aW
	goto a
A:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	aS = z + 4
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(b2) < u(ah+aS) {
		goto V
	}
	b3 = *I(p.Add(a, u(l0)))
	b4 = *I(p.Add(a, v(u(c))+48))
	P = b4 + ah
	b5 = i(u(z) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))) = b(b5)
	*B(p.Add(a, v(u(P))+2)) = b(z)
	b6 = 4
	*B(p.Add(a, v(u(P))+1)) = b(b6)
	if f == 1107 {
		goto W
	}
	aT = 82
X:
	*B(p.Add(a, u(P))) = b(aT)
	if z == 0 {
		goto B
	}
	if z == 0 {
		goto B
	}
	base.MemoryCopy(m, P+4, b3, z)
B:
	b7 = *I(p.Add(a, v(u(c))+8))
	aU = b7 + aS
	*I(p.Add(a, v(u(c))+8)) = aU
	aV = aU
Y:
	*I(p.Add(a, u(c))) = aV
	goto a
P:
	aJ = k + -2
	if u(aJ) < u(w) {
		goto o
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+k+-4)), 0, 2))))
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+aJ)), 0, 2))))
	if aL != 1100 {
		goto C
	}
	if aK != 40 {
		goto C
	}
	L = k + -4
	*I(p.Add(a, v(u(c))+8)) = L
	aM = 1102
	if u(L) < u(w) {
		A = aM
		s = L
		goto i
	}
	af = k + -6
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+af)), 0, 2))))
	if u(af) < u(w) {
		goto p
	}
	aO = y + L
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+-3)), 0, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+-4)), 0, 1))))
	if bY<<8|bZ&254 != 1102 {
		goto p
	}
	if aN != 44 {
		goto p
	}
	Y = 1103
	O = k + -8
q:
	*I(p.Add(a, v(u(c))+8)) = O
	A = Y
	s = O
	goto i
d:
	X = 76
	bP = *I(p.Add(a, u(c)))
	aD = bP + 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(q) < u(aD) {
		x = q
		K = X
		goto l
	}
	aE = q + -2
	if u(aE) < u(aD) {
		x = q
		K = X
		goto l
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aG = aF + q
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG+-3)), 0, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG+-4)), 0, 1))))
	if bQ<<8|bR&254 != 1100 {
		x = q
		K = X
		goto l
	}
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF+aE)), 0, 2))))
	if bS != 44 {
		x = q
		K = X
		goto l
	}
	aH = q + -4
	*I(p.Add(a, v(u(c))+8)) = aH
	x = aH
	K = 77
l:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(bT) < u(x+2) {
		goto Z
	}
	bU = *I(p.Add(a, v(u(c))+48))
	aI = bU + x
	bV = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 1, 1))) = b(bV)
	*B(p.Add(a, u(aI))) = b(K)
	bW = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = bW + 2
	goto a
g:
	bK = *I(p.Add(a, u(c)))
	ad = bK + 2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(aA) < u(ad) {
		goto d
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	ae = aA
aa:
	aB = bL + -4 + ae
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB+2)), 0, 2))))
	W = ae + -2
	if u(W) < u(ad) {
		aC = 1111
		goto ab
	}
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	aC = bN
ab:
	switch bM&65535 + -43 {
	case 0, 2:
		goto ac
	default:
		goto d
	}
L:
	if 651 < f {
		goto ad
	}
	if 610 < f {
		goto ae
	}
	if f == 529 {
		goto d
	}
	if f != 545 {
		goto c
	}
	goto g
M:
	switch f + -482 {
	case 0, 2:
		goto A
	case 1:
		goto c
	default:
	}
	if f == 443 {
		goto g
	}
	if f != 474 {
		goto c
	}
	goto g
N:
	if f == 292 {
		goto g
	}
	if f != 377 {
		goto c
	}
	goto g
ad:
	if 848 < f {
		goto af
	}
	if f == 652 {
		goto d
	}
	if f == 827 {
		goto d
	}
	goto c
ae:
	if f == 611 {
		goto d
	}
	if f != 628 {
		goto c
	}
	goto g
af:
	if f == 1107 {
		goto A
	}
	if f != 849 {
		goto c
	}
	goto g
ac:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC*12)), 10740233, 1))))
	if bO != 1 {
		goto d
	}
	*I(p.Add(a, v(u(c))+8)) = W
	if u(ad) <= u(W) {
		ae = W
		goto aa
	}
	goto d
Z:
	bX = 1
	*B(p.Add(a, v(u(c))+4)) = b(bX)
	goto a
C:
	if aL != 1101 {
		goto o
	}
	if aK != 40 {
		goto o
	}
	N = k + -4
	*I(p.Add(a, v(u(c))+8)) = N
	aP = 1104
	if u(N) < u(w) {
		A = aP
		s = N
		goto i
	}
	ag = k + -6
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+ag)), 0, 2))))
	if u(ag) < u(w) {
		goto r
	}
	aR = y + N
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+-3)), 0, 1))))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+-4)), 0, 1))))
	if b0<<8|b1&254 != 1104 {
		goto r
	}
	if aQ != 44 {
		goto r
	}
	Y = 1105
	O = k + -8
	goto q
p:
	if aN != 504 {
		A = aM
		s = L
		goto i
	}
	Y = 1110
	O = af
	goto q
r:
	if aQ != 504 {
		A = aP
		s = N
		goto i
	}
	Y = 1110
	O = ag
	goto q
V:
	b8 = 1
	*B(p.Add(a, v(u(c))+4)) = b(b8)
	aV = ah
	goto Y
W:
	aT = 83
	goto X
U:
	cf = 1
	*B(p.Add(a, v(u(c))+4)) = b(cf)
	goto a
Q:
	cj = 1
	*B(p.Add(a, v(u(c))+4)) = b(cj)
	goto a
R:
	cF = *I(p.Add(a, v(u(e))+68))
	*I(p.Add(a, v(u(l1))+4)) = cF
	cG = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = cG
	cH = i(*B(p.Add(a, v(u(e))+28)))
	if cH != 0 {
		goto D
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	if d == 0 {
		goto D
	}
	a3 = 0
	if g == 411 {
		aq = a3
		goto E
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if cI&1 != 0 {
		aq = a3
		goto E
	}
	if 528 < g {
		goto ag
	}
	if 442 < g {
		goto ah
	}
	if 291 < g {
		goto ai
	}
	if g == 0 {
		goto aj
	}
	a4 = 41
	if g != a4 {
		goto e
	}
	cJ = *I(p.Add(a, u(d)))
	C = cJ + 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(C) <= u(l) {
		goto ak
	}
s:
	G = a4
	t = l
j:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if u(dg) < u(t+2) {
		goto al
	}
	dh = *I(p.Add(a, v(u(d))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(dh+t)), 0, 2))) = h(G)
	di = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = di + 2
b:
	aq = d
E:
	*I(p.Add(a, v(u(e))+124)) = aq
D:
	dk = 0
	*B(p.Add(a, v(u(e))+28)) = b(dk)
	bt = g
	goto y
S:
	*I(p.Add(a, v(u(e))+20)) = aY
	cw = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(e))+24)) = cw
	*I(p.Add(a, v(u(e))+16)) = 0
	cx = *I(p.Add(a, v(u(e))+68))
	*I(p.Add(a, v(u(l1))+4)) = cx
	cy = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = cy
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	if o != 0 {
		goto am
	}
	return 892
T:
	cq = 894
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if cr&1 != 0 {
		a0 = 0
		goto an
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	if u(cs) < u(aZ+2) {
		goto ao
	}
	ct = *I(p.Add(a, v(u(n))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(ct+aZ)), 0, 2))) = h(cq)
	cu = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(n))+8)) = cu + 2
ap:
	a0 = n
an:
	*I(p.Add(a, v(u(e))+124)) = a0
	return 894
ao:
	cv = 1
	*B(p.Add(a, v(u(n))+4)) = b(cv)
	goto ap
am:
	cz = 892
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	if cA&1 != 0 {
		a2 = 0
		goto aq
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	if u(cB) < u(a1+2) {
		goto ar
	}
	cC = *I(p.Add(a, v(u(o))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(cC+a1)), 0, 2))) = h(cz)
	cD = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, v(u(o))+8)) = cD + 2
as:
	a2 = o
aq:
	*I(p.Add(a, v(u(e))+124)) = a2
	return 892
ar:
	cE = 1
	*B(p.Add(a, v(u(o))+4)) = b(cE)
	goto as
e:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if u(dc) < u(bs+2) {
		goto at
	}
	dd = *I(p.Add(a, v(u(d))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(dd+bs)), 0, 2))) = h(g)
	de = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = de + 2
	goto b
aj:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(ap) < 2 {
		goto b
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if u(c9) < u(ap) {
		goto b
	}
	da = *I(p.Add(a, v(u(d))+48))
	br = ap + -2
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(da+br)), 0, 2))))
	if db != 59 {
		goto b
	}
	*I(p.Add(a, v(u(d))+8)) = br
	goto b
F:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bn = F + 4
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if u(c2) < u(ao+bn) {
		goto au
	}
	c3 = *I(p.Add(a, u(l0)))
	c4 = *I(p.Add(a, v(u(d))+48))
	V = c4 + ao
	c5 = i(u(F) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 3, 1))) = b(c5)
	*B(p.Add(a, v(u(V))+2)) = b(F)
	c6 = 4
	*B(p.Add(a, v(u(V))+1)) = b(c6)
	if g == 1107 {
		goto av
	}
	bo = 82
aw:
	*B(p.Add(a, u(V))) = b(bo)
	if F == 0 {
		goto G
	}
	if F == 0 {
		goto G
	}
	base.MemoryCopy(m, V+4, c3, F)
G:
	c7 = *I(p.Add(a, v(u(d))+8))
	bp = c7 + bn
	*I(p.Add(a, v(u(d))+8)) = bp
	bq = bp
ax:
	*I(p.Add(a, u(d))) = bq
	goto b
ak:
	be = l + -2
	if u(be) < u(C) {
		goto s
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+l+-4)), 0, 2))))
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+be)), 0, 2))))
	if bg != 1100 {
		goto H
	}
	if bf != 40 {
		goto H
	}
	R = l + -4
	*I(p.Add(a, v(u(d))+8)) = R
	bh = 1102
	if u(R) < u(C) {
		G = bh
		t = R
		goto j
	}
	am = l + -6
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+am)), 0, 2))))
	if u(am) < u(C) {
		goto t
	}
	bj = E + R
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+-3)), 0, 1))))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+-4)), 0, 1))))
	if cY<<8|cZ&254 != 1102 {
		goto t
	}
	if bi != 44 {
		goto t
	}
	ab = 1103
	T = l + -8
u:
	*I(p.Add(a, v(u(d))+8)) = T
	G = ab
	t = T
	goto j
f:
	aa = 76
	cP = *I(p.Add(a, u(d)))
	a8 = cP + 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(r) < u(a8) {
		D = r
		Q = aa
		goto m
	}
	a9 = r + -2
	if u(a9) < u(a8) {
		D = r
		Q = aa
		goto m
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	bb = ba + r
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb+-3)), 0, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb+-4)), 0, 1))))
	if cQ<<8|cR&254 != 1100 {
		D = r
		Q = aa
		goto m
	}
	cS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ba+a9)), 0, 2))))
	if cS != 44 {
		D = r
		Q = aa
		goto m
	}
	bc = r + -4
	*I(p.Add(a, v(u(d))+8)) = bc
	D = bc
	Q = 77
m:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if u(cT) < u(D+2) {
		goto ay
	}
	cU = *I(p.Add(a, v(u(d))+48))
	bd = cU + D
	cV = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 1, 1))) = b(cV)
	*B(p.Add(a, u(bd))) = b(Q)
	cW = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = cW + 2
	goto b
h:
	cK = *I(p.Add(a, u(d)))
	ak = cK + 2
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(a5) < u(ak) {
		goto f
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	al = a5
az:
	a6 = cL + -4 + al
	cM = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6+2)), 0, 2))))
	Z = al + -2
	if u(Z) < u(ak) {
		a7 = 1111
		goto aA
	}
	cN = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	a7 = cN
aA:
	switch cM&65535 + -43 {
	case 0, 2:
		goto aB
	default:
		goto f
	}
ag:
	if 651 < g {
		goto aC
	}
	if 610 < g {
		goto aD
	}
	if g == 529 {
		goto f
	}
	if g != 545 {
		goto e
	}
	goto h
ah:
	switch g + -482 {
	case 0, 2:
		goto F
	case 1:
		goto e
	default:
	}
	if g == 443 {
		goto h
	}
	if g != 474 {
		goto e
	}
	goto h
ai:
	if g == 292 {
		goto h
	}
	if g != 377 {
		goto e
	}
	goto h
aC:
	if 848 < g {
		goto aE
	}
	if g == 652 {
		goto f
	}
	if g == 827 {
		goto f
	}
	goto e
aD:
	if g == 611 {
		goto f
	}
	if g != 628 {
		goto e
	}
	goto h
aE:
	if g == 1107 {
		goto F
	}
	if g != 849 {
		goto e
	}
	goto h
aB:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7*12)), 10740233, 1))))
	if cO != 1 {
		goto f
	}
	*I(p.Add(a, v(u(d))+8)) = Z
	if u(ak) <= u(Z) {
		al = Z
		goto az
	}
	goto f
ay:
	cX = 1
	*B(p.Add(a, v(u(d))+4)) = b(cX)
	goto b
H:
	if bg != 1101 {
		goto s
	}
	if bf != 40 {
		goto s
	}
	S = l + -4
	*I(p.Add(a, v(u(d))+8)) = S
	bk = 1104
	if u(S) < u(C) {
		G = bk
		t = S
		goto j
	}
	an = l + -6
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+an)), 0, 2))))
	if u(an) < u(C) {
		goto v
	}
	bm = E + S
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm+-3)), 0, 1))))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm+-4)), 0, 1))))
	if c0<<8|c1&254 != 1104 {
		goto v
	}
	if bl != 44 {
		goto v
	}
	ab = 1105
	T = l + -8
	goto u
t:
	if bi != 504 {
		G = bh
		t = R
		goto j
	}
	ab = 1110
	T = am
	goto u
v:
	if bl != 504 {
		G = bk
		t = S
		goto j
	}
	ab = 1110
	T = an
	goto u
au:
	c8 = 1
	*B(p.Add(a, v(u(d))+4)) = b(c8)
	bq = ao
	goto ax
av:
	bo = 83
	goto aw
at:
	df = 1
	*B(p.Add(a, v(u(d))+4)) = b(df)
	goto b
al:
	dj = 1
	*B(p.Add(a, v(u(d))+4)) = b(dj)
	goto b
}
func Fn25809(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, g, c, n, O, P, Q, R, S, T, o, U, q, V i
	var W, X, Y, Z, r, aa, e, s, t, w, ab, x, h, k, y, z i
	var A, B i
	var C, ac, E, ad, f, ae, F, G, H, l, K, af, ag j
	L = m.G0
	b = L - 112
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = N
	c = 0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = 0
	*J(p.Add(a, v(u(b))+88)) = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 324, 4)))
	if 63 < u(n) {
		goto e
	}
	C = 1
	*J(p.Add(a, v(u(b))+96)) = C
	f = C
d:
	*J(p.Add(a, v(u(b))+80)) = f
	ae = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+40)) = ae
	*J(p.Add(a, v(u(b))+32)) = f
	q = c & 1
	Fn25807(m, l0, l1, b+40, b+32, q, l4, b+104)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	F = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+64)) = F
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*J(p.Add(a, v(u(b))+24)) = F
	Y = Fn26021(m, X, W, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l4))+4)) = Y
	if base.F64_ge(l2, d(0)) == 0 {
		goto f
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 8))) = l2
f:
	G = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+56)) = G
	H = 0
	*J(p.Add(a, v(u(b))+48)) = H
	*J(p.Add(a, v(u(b))+16)) = G
	*J(p.Add(a, v(u(b))+8)) = H
	if q != 0 {
		goto g
	}
	r = l3
h:
	Fn25808(m, l0, j(1)<<(uint(base.I64_extend_i32_u(l1))%64), b+16, b+8, l4, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8)))
	if l == 1 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+40))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 336, 8)))
	if K == 1 {
		goto a
	}
	if l&1 == 0 {
		goto i
	}
	s = 1
	if (c|base.B2i32(K&l == 1))&s == 0 {
		g = e
		c = s
		goto c
	}
a:
	m.G0 = b + 112
	return
e:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Fn19048(m, b+88, P, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	ac = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+96)) = ac
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = *I(p.Add(a, v(u(l0))+40))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 324, 4)))
	E = 1
	*J(p.Add(a, v(u(b))+72)) = E
	if u(o) < 64 {
		f = E
		goto d
	}
	Fn19048(m, b+72, S, o)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		ad = *J(p.Add(a, v(u(b))+72))
		f = ad
		goto d
	}
b:
	return
g:
	r = 238906
	goto h
i:
	t = *I(p.Add(a, v(u(l4))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(e))+336))
	x = 8
	h = ab + x
	k = t + x
	y = w
j:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.B2i32(af&ag == 0) == 0 {
		goto k
	}
	z = 8
	A = y + -1
	if A == 0 {
		goto a
	}
	h = h + z
	k = k + z
	y = A
	goto j
k:
	B = 1
	if c&B == 0 {
		g = e
		c = B
		goto c
	}
	goto a
	goto a
}
func Fn26024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, x, d, b, f, H, e, y, z, J, K, L, g, h, A, N i
	var O, P, Q, R, B, S, C, j, k, D, T, U, l, c, V, n i
	var o, E, W, X, Y, Z, q, r, F, aa, ab, ac, ad, s, t, G i
	var ae, af i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = *I(p.Add(a, u(l1)))
	if d == b {
		goto c
	}
	f = base.B2i32(d < b)
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	if b == e {
		goto e
	}
	y = base.B2i32(b < e)
f:
	if y != 0 {
		goto g
	}
	if f == 0 {
		c = w
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	*I(p.Add(a, u(l2))) = b
	z = *I(p.Add(a, v(u(l1))+4))
	J = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l1))+4)) = J
	*I(p.Add(a, v(u(l2))+4)) = z
	K = *I(p.Add(a, v(u(l1))+4))
	L = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, u(l0)))
	if g == h {
		goto h
	}
	A = base.B2i32(g < h)
i:
	if A != 1 {
		c = z
		goto a
	}
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, u(l1))) = h
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = O
	*I(p.Add(a, v(u(l1))+4)) = N
	P = *I(p.Add(a, v(u(l2))+4))
	c = P
a:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	n = *I(p.Add(a, u(l3)))
	o = *I(p.Add(a, u(l2)))
	if n == o {
		goto j
	}
	E = base.B2i32(n < o)
k:
	if E != 1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = n
	*I(p.Add(a, u(l3))) = o
	W = *I(p.Add(a, v(u(l2))+4))
	X = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(l2))+4)) = X
	*I(p.Add(a, v(u(l3))+4)) = W
	Y = *I(p.Add(a, v(u(l2))+4))
	Z = *I(p.Add(a, v(u(l1))+4))
	q = *I(p.Add(a, u(l2)))
	r = *I(p.Add(a, u(l1)))
	if q == r {
		goto l
	}
	F = base.B2i32(q < r)
m:
	if F != 1 {
		goto b
	}
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = r
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l1))+4)) = ab
	*I(p.Add(a, v(u(l2))+4)) = aa
	ac = *I(p.Add(a, v(u(l1))+4))
	ad = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, u(l0)))
	if s == t {
		goto n
	}
	G = base.B2i32(s < t)
o:
	if G != 1 {
		goto b
	}
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, u(l1))) = t
	ae = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = af
	*I(p.Add(a, v(u(l1))+4)) = ae
b:
	return
c:
	f = base.B2i32(w < x)
	goto d
g:
	if f == 0 {
		goto p
	}
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, u(l2))) = e
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l0))+4)) = R
	l = Q
q:
	*I(p.Add(a, v(u(l2))+4)) = l
	c = l
	goto a
e:
	y = base.B2i32(x < H)
	goto f
h:
	A = base.B2i32(K < L)
	goto i
p:
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, u(l1))) = e
	B = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(l1))+4)) = B
	C = *I(p.Add(a, v(u(l2))+4))
	j = *I(p.Add(a, u(l2)))
	k = *I(p.Add(a, u(l1)))
	if j == k {
		goto r
	}
	D = base.B2i32(j < k)
s:
	if D != 1 {
		c = C
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	*I(p.Add(a, u(l2))) = k
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l1))+4)) = U
	l = T
	goto q
r:
	D = base.B2i32(C < B)
	goto s
j:
	E = base.B2i32(V < c)
	goto k
l:
	F = base.B2i32(Y < Z)
	goto m
n:
	G = base.B2i32(ac < ad)
	goto o
}
func Fn27435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, aD, k, ad, ae, aE, e, s, aF, f, aG, af, H, c, l, t i
	var w, x, y, ag, J, K, L, ah, N, aH, O, P, Q, z, R, S i
	var T, ai, U, aI, V, W, A, aj, X, C, D, Y, aJ, aK, d, aL i
	var Z, aa, ak, g, aM, al, E, aN, h, F, aO, aP, n, am, G, aQ i
	var an, aR, ao, ap, aS, aq, ar, as, at, au, av, aw, aT, o, aU, aV i
	var ab, j, aW, ax, ay, az, q, aX, aY, aZ, ac, a0, a1, aA, aB, aC i
	_, _, _, _, _, _ = aF, aH, aI, aL, aP, aV
	r = 0
	aD = m.G0
	k = aD - 16
	m.G0 = k
	ad = 8
	ae = k + ad
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = l1 + ad
	s = *I(p.Add(a, v(u(l1))+4))
	aF = base.B2i32(s < r)
	if s < r {
		goto f
	}
	f = e
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if s < r {
		goto h
	}
	af = s
i:
	H = f + af<<2
	if H != f {
		goto j
	}
	C = f
	D = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = D
	*I(p.Add(a, u(ae))) = C
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if Y != aJ {
		aB = r
		aC = Y
		goto k
	}
	aK = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	aL = base.B2i32(d < 0)
	if d < 0 {
		goto l
	}
	Z = e
m:
	aa = Y - Z
	ak = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto n
	}
	g = d
o:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if -1 < d {
		goto p
	}
	al = aM
q:
	if g != al {
		goto b
	}
	if g < 1 {
		goto b
	}
	E = Fn52206(m, g<<3, 16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto r
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if E != 0 {
		goto s
	}
	o = h
t:
	aU = *I(p.Add(a, v(u(l1))+8))
	aV = base.B2i32(o < 0)
	if o < 0 {
		goto u
	}
	ab = e
v:
	j = ab + aa
	aW = *I(p.Add(a, v(u(l1))+12))
	if o < 0 {
		goto w
	}
	ax = o
x:
	ay = ax << 2
	az = ab + ay
	q = az + -4
	if j == q {
		goto c
	}
	if j+4 != q {
		goto y
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(j))) = aY
	*I(p.Add(a, u(q))) = aX
c:
	a0 = *I(p.Add(a, v(u(l1))+8))
	a1 = *I(p.Add(a, v(u(l1))+4))
	if a1 < 0 {
		goto z
	}
	aA = e
A:
	aB = 1
	aC = aA + aa
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aB)
	*I(p.Add(a, u(l0))) = aC
	m.G0 = k + 16
	return
f:
	f = aE
	goto g
h:
	af = aG
	goto i
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = f
	t = H
	w = (H - f) >> 2
B:
	x = i(u(w) >> 1)
	y = l + x<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(c) <= u(ag) {
		goto C
	}
	A = y + 4
	aj = t
	X = w + (x ^ -1)
D:
	if X != 0 {
		l = A
		t = aj
		w = X
		goto B
	}
	C = A
	D = A
	goto a
C:
	if !(u(ag) <= u(c)) {
		A = l
		aj = y
		X = x
		goto D
	}
	if w == 1 {
		Q = l
		goto E
	}
	J = l
	K = x
F:
	L = i(u(K) >> 1)
	ah = J + L<<2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aH = base.B2i32(u(N) < u(c))
	if u(N) < u(c) {
		goto G
	}
	O = J
H:
	if u(N) < u(c) {
		goto I
	}
	P = L
J:
	if P != 0 {
		J = O
		K = P
		goto F
	}
	Q = O
E:
	z = y + 4
	if t == z {
		C = Q
		D = z
		goto a
	}
	R = z
	S = (t - z) >> 2
K:
	T = i(u(S) >> 1)
	ai = R + T<<2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aI = base.B2i32(u(c) < u(U))
	if u(c) < u(U) {
		goto L
	}
	V = ai + 4
M:
	if u(c) < u(U) {
		goto N
	}
	W = S + (T ^ -1)
O:
	if W != 0 {
		R = V
		S = W
		goto K
	}
	C = Q
	D = V
	goto a
G:
	O = ah + 4
	goto H
I:
	P = K + (L ^ -1)
	goto J
L:
	V = R
	goto M
N:
	W = T
	goto O
l:
	Z = aK
	goto m
d:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = aT
	o = av
	goto t
e:
	*I(p.Add(a, v(u(l1))+12)) = au + 1
	av = as
	aw = at
	goto d
b:
	aq = Z + g<<2
	if d < 0 {
		as = d
		at = aq
		au = ak
		goto e
	}
	ar = d + 1
	*I(p.Add(a, v(u(l1))+4)) = ar
	av = ar
	aw = aq
	goto d
n:
	g = ak
	goto o
p:
	al = 8
	goto q
r:
	return
s:
	F = 0
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = base.B2i32(h < F)
	if h < F {
		goto P
	}
	n = h
Q:
	if n == 0 {
		goto R
	}
	am = n
	G = F
S:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h < F {
		goto T
	}
	an = e
U:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(an+G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+G)), 0, 4))) = aR
	ao = am + -1
	if ao != 0 {
		am = ao
		G = G + 4
		goto S
	}
R:
	ap = -1
	if ap < h {
		goto V
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, aS)
	a = m.M
V:
	*I(p.Add(a, v(u(l1))+16)) = g << 1
	*I(p.Add(a, v(u(l1))+8)) = E
	*I(p.Add(a, v(u(l1))+4)) = -1
	as = ap
	at = E + n<<2
	au = n
	goto e
P:
	n = aO
	goto Q
T:
	an = aQ
	goto U
u:
	ab = aU
	goto v
w:
	ax = aW
	goto x
y:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ac = ay - aa + -4
	if ac == 0 {
		goto W
	}
	base.MemoryCopy(m, az-ac, j, ac)
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = aZ
	goto c
z:
	aA = a0
	goto A
}
func Fn28010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var au u
	a := m.M
	var av, aw, e, c, G, ax, H, ay, g, az, s, aA, K, L, N, t i
	var aB, O, P, Q, R, T, h, aC, V, W, X, aD, Y, Z, l, n i
	var aa, aE, aF, ab, ac, aG, ad, d, w, ae, af, aH, aI, aJ, o, x i
	var aK, aL, ag, ah, ai, aM, aj, aN, ak, y, aO, aP, aQ, al, am, q i
	var an, z, ao, A, C, aR, D, ap, aS, aq, aT, aU, ar, r, f, aV i
	var as, E, at, F, aW, aX i
	var aY j
	_, _, _, _ = ax, az, aK, aX
	av = 0
	aw = m.G0
	e = aw - 16
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	G = *I(p.Add(a, k[17]))
	ax = Fn9563(m, G+4, av)
	a = m.M
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(H)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	g = *I(p.Add(a, v(u(c))+464))
	az = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	s = g
e:
	if s < 1 {
		T = H
		goto f
	}
	aA = *I(p.Add(a, v(u(c))+468))
	if g < 0 {
		goto g
	}
	K = c + 468
h:
	L = 0
	N = s
	t = K
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	if O != 0 {
		goto j
	}
	P = 0
k:
	Q = P + L
	R = N + -1
	if R != 0 {
		L = Q
		N = R
		t = t + 4
		goto i
	}
	T = Q + 1
f:
	h = Fn13858(m, l1+4, T)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	V = *I(p.Add(a, k[18]))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	X = V + 52
	if W == X {
		ap = h
		goto m
	}
	aD = *I(p.Add(a, v(u(c))+472))
	Y = *I(p.Add(a, v(u(c))+464))
	if Y < 0 {
		goto n
	}
	Z = Y
o:
	l = h
	n = W
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if Z < aa {
		q = l
		goto b
	}
	aE = *I(p.Add(a, v(u(c))+468))
	aF = *I(p.Add(a, v(u(c))+464))
	if aF < 0 {
		goto q
	}
	ab = c + 468
r:
	ac = aa << 2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac+-4)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	if ad == 0 {
		q = l
		goto b
	}
	d = l
	w = ad
	ae = 0
s:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if ae&1 != 0 {
		y = d
		goto t
	}
	aH = 0
	aI = *I(p.Add(a, k[18]))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+ac+-4)), 0, 4)))
	x = 1028868
	aK = Fn65747(m, o, d)
	a = m.M
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 27, 1))))
	if ag < aH {
		goto u
	}
	ah = ag
v:
	if ah != 0 {
		goto w
	}
	ak = 36
x:
	y = d + ak
t:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = aO
	*J(p.Add(a, u(e))) = aY
	aP = Fn9424(m, y, 51190, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	al = y + aP
	am = *I(p.Add(a, u(w)))
	if am != 0 {
		d = al
		w = am
		ae = 1
		goto s
	}
	q = al
b:
	an = *I(p.Add(a, v(u(n))+4))
	if an == 0 {
		goto y
	}
	z = an
z:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ao != 0 {
		z = ao
		goto z
	}
	D = z
A:
	if D != X {
		l = q
		n = D
		goto p
	}
	ap = q
m:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(aS)
B:
	aU = 0
	ar = *I(p.Add(a, k[17]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(aU)
	r = ar + 4
C:
	au++
	if au&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	as = 0
	E = f & 2147483647
	if E == 1 {
		goto D
	}
	at = f + -1
E:
	if E == 2147483647 {
		goto F
	}
	F = at
G:
	aW = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(f), base.Ui32(F)))
	if f != aW {
		goto C
	}
	if F != 0 {
		goto c
	}
	if aV != 0 {
		goto H
	}
	if -1 < f {
		goto c
	}
H:
	aX = Fn9368(m, r, E)
	a = m.M
c:
	m.G0 = e + 16
	return h
d:
	s = ay
	goto e
g:
	K = aA
	goto h
j:
	P = O*40 + 69
	goto k
l:
	aq = 0
	Fn52178(m, 1041, aq, aq)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		goto B
	}
a:
	return 0
n:
	Z = aD
	goto o
q:
	ab = aE
	goto r
w:
	ai = Fn9478(m, x)
	a = m.M
	if ai == 0 {
		goto I
	}
	base.MemoryCopy(m, d+36, x, ai)
I:
	aM = Fn9478(m, x)
	a = m.M
	aj = aM + 36
	aN = Fn65732(m, o+16, d+aj)
	a = m.M
	ak = aj + aN
	goto x
u:
	ah = aL
	goto v
y:
	A = n
J:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A != aR {
		A = C
		goto J
	}
	D = C
	goto A
D:
	at = as
	goto E
F:
	F = as
	goto G
}
func Fn28449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, k, h, l, y, z, A, B, C, D, E, F, n, G, H i
	var J, K, L, N, O, o, P, Q, R, T, U, V, W, X, Y, f i
	var Z, q, aa, r, ab, ac, ad, ae, af, ag, e, c, j, ah, ai, aj i
	var ak, al, am, an, ao, s, ap, aq, ar, as, at, au, av, t, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, g, aF, w, aG, x, aH, aI, aJ, aK i
	var aL, aM i
	_, _, _, _, _, _, _, _, _, _, _, _ = A, E, L, U, Z, af, aj, an, at, aA, aF, aL
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = *I(p.Add(a, v(u(l0))+12))
	k = d + b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = 0 - h
	if k == l {
		goto b
	}
	y = Fn9639(m, l2, 25123, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn8097(m, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	C = Fn9639(m, l2, 1527959, 11)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8123(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	if d == 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
	n = 9359917
f:
	G = Fn9639(m, l2, n, base.B2i32(b != 0))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn9639(m, G, 1519198, 13)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn8123(m, J, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	if h == 0 {
		goto g
	}
	O = base.B2i32(b != 0-d)
	if b != 0-d {
		goto h
	}
	o = 9359917
i:
	P = Fn9639(m, l2, o, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9639(m, P, 1528171, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn8123(m, R, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	W = Fn9639(m, l2, 1555618, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	Z = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	q = l1
k:
	aa = *I(p.Add(a, v(u(l1))+4))
	if f < 0 {
		goto l
	}
	r = f
m:
	ab = Fn9639(m, W, q, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9639(m, ab, 1553562, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn8097(m, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+8))
	if e+c != 0-j {
		goto n
	}
	return base.B2i32(k != l)
a:
	return 0
e:
	n = 1409934
	goto f
h:
	o = 1409934
	goto i
j:
	q = Y
	goto k
l:
	r = aa
	goto m
n:
	ah = Fn9639(m, l2, 253450, 9)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn8097(m, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	al = Fn9639(m, l2, 1511902, 8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn8123(m, al, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	if e == 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
	s = 9359917
r:
	ap = Fn9639(m, l2, s, base.B2i32(c != 0))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9639(m, ap, 1519187, 10)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn8123(m, ar, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
p:
	if j == 0 {
		goto s
	}
	av = base.B2i32(c != 0-e)
	if c != 0-e {
		goto t
	}
	t = 9359917
u:
	aw = Fn9639(m, l2, t, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9639(m, aw, 1521751, 9)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn8123(m, ay, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
s:
	aC = Fn9639(m, l2, 1555618, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	aF = base.B2i32(g < 0)
	if g < 0 {
		goto v
	}
	w = l1
w:
	aG = *I(p.Add(a, v(u(l1))+4))
	if g < 0 {
		goto x
	}
	x = g
y:
	aH = Fn9639(m, aC, w, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9639(m, aH, 1409169, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn8097(m, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 1
q:
	s = 1409934
	goto r
t:
	t = 1409934
	goto u
v:
	w = aE
	goto w
x:
	x = aG
	goto y
}
func Fn28743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, K, c, k, L, d, N, O, P, Q, R, l, S, T, U, V i
	var n, e, W, o, q, r, X, Y, g, s, Z, aa, ab, t, w, x i
	var ac, y, ad, ae, af, ag, ah, ai, aj, z, ak, al, A, h, am, an i
	var C, D, E, ao, ap, aq, ar, as, F, G, at, J, au, av, f i
	j = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if k == j {
		d = j
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = L
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	switch N {
	case 0:
		goto j
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = z
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, v(u(l0))+36))
	A = ak + al
	*I(p.Add(a, v(u(l0))+16)) = A
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+z)), 0, 1))) = b(h)
	*B(p.Add(a, v(u(l0))+76)) = b(h)
	Fn28730(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*B(p.Add(a, v(u(l0))+78)))
	if an != 1 {
		f = h
		goto b
	}
	C = 0
	D = *I(p.Add(a, v(u(l0))+604))
	if D != 0 {
		goto k
	}
	E = C
l:
	ao = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+36))
	aq = *I(p.Add(a, v(u(d))+32))
	ar = Fn52173(m, E, ao+ap, aq, c+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto m
	}
	F = 1157
n:
	G = 0
	Fn52178(m, F, G, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	J = 0
	*B(p.Add(a, v(u(l0))+76)) = b(J)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = -1
	Fn28730(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = J
b:
	m.G0 = c + 16
	return f
h:
	f = 1
	goto b
m:
	av = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = av
	f = C
	goto b
f:
	*I(p.Add(a, v(u(d))+28)) = 0
	goto g
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	ah = Fn28748(m, l0, ag, c+11)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(c))+11)))
	if aj != 0 {
		goto c
	}
	goto f
d:
	Q = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+52)) = Q
	R = i(*B(p.Add(a, v(u(l0))+78)))
	if R != 0 {
		goto o
	}
	l = 4
p:
	S = Fn28748(m, l0, l, c+11)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto h
	}
	U = i(*B(p.Add(a, v(u(c))+11)))
	if U != 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+36))
	e = V + n
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	o = *I(p.Add(a, v(u(l0))+48))
	if W == o&255 {
		goto q
	}
	F = 1156
	goto n
j:
	O = 0
	*B(p.Add(a, v(u(l0))+76)) = b(O)
	*I(p.Add(a, v(u(d))+28)) = 1
	Fn28730(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	return 0
o:
	l = 7
	goto p
q:
	q = 1
	r = o + q
	*I(p.Add(a, v(u(l0))+48)) = r
	*I(p.Add(a, v(u(l0))+52)) = r
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	g = X | Y<<16
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = g
	s = 0
	*B(p.Add(a, v(u(c))+11)) = b(s)
	Z = i(*B(p.Add(a, v(u(l0))+78)))
	if Z != q {
		w = s
		goto r
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	t = aa | ab<<16
	*I(p.Add(a, v(u(c))+12)) = t
	w = t
r:
	if g == 0 {
		goto g
	}
	if u(g) < u(w) {
		goto s
	}
	x = d + 32
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = ac + n
	ad = *I(p.Add(a, v(u(l0))+40))
	if u(y) < u(ad) {
		goto u
	}
	ae = Fn28732(m, l0, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
u:
	*I(p.Add(a, v(u(d))+28)) = 2
	goto e
s:
	x = c + 12
	goto t
k:
	E = D + 52
	goto l
}
func Fn28809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, a3, c, Z, aa, t, a4, E, ab, ac, ad, ae, k, af, ag, l i
	var F, ah, ai, G, aj, ak, al, J, a5, a6, am, n, an, ao, ap, aq i
	var K, a7, ar, L, a8, as, N, at, a9, e, O, au, P, Q, av, aw i
	var ax, ay, az, aA, ba, bb, bc, R, aB, bd, f, w, aC, aD, aE, be i
	var g, x, aF, o, aG, bf, aH, bg, aI, S, y, z, A, T, bh, aJ i
	var bi, aK, bj, h, aL, bk, bl, bm, bn, bo, q, U, aM, aN, d, bp i
	var aO, aP, bq, br, j, aQ, bs, aR, r, C, aS, aT, bt, aU, aV, D i
	var V, aW, bu, aX, bv, s, aY, bw, aZ, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, W, a0, bI, bJ, a1, a2, bK, bL, bM, bN, bO, bP i
	var bQ, bR, bS, bT, X i
	Y = 0
	a3 = m.G0
	c = a3 - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Y
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if 1 < u(Z) {
		X = Y
		goto f
	}
	aa = 0
	if Z != 0 {
		N = aa
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+8))
	if t == 0 {
		N = aa
		goto g
	}
	a4 = *I(p.Add(a, u(l0)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if E != 0 {
		goto s
	}
	ab = 4
t:
	if E != 0 {
		goto u
	}
	ac = 4
v:
	if E != 0 {
		goto w
	}
	ad = 3
x:
	ae = 0
	k = ae
	af = a4 + ab + ac*t + ad*t
	ag = ae
y:
	l = c + 24
	F = *I(p.Add(a, v(u(l0))+8))
	if u(k) < u(F) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	K = 10
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))) = b(K)
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if a7 == 10 {
		goto A
	}
	ar = *I(p.Add(a, v(u(c))+24))
	L = ar - af + ag
	*I(p.Add(a, u(l2))) = L
	a8 = *I(p.Add(a, v(u(c))+36))
	as = k + 1
	if t != as {
		k = as
		af = ar + a8
		ag = L
		goto y
	}
	N = L
g:
	at = c + 20
	a9 = m.G0
	e = a9 - 32
	m.G0 = e
	O = *I(p.Add(a, v(u(l0))+8))
	au = i(*B(p.Add(a, v(u(l0))+20)))
	if au == 1 {
		P = O
		goto B
	}
	if O != 0 {
		goto C
	}
	P = 0
B:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if Q != 0 {
		goto D
	}
	av = 3
E:
	if Q != 0 {
		goto F
	}
	aw = 4
G:
	if Q != 0 {
		goto H
	}
	ax = 4
I:
	if au != 0 {
		goto J
	}
	ay = ax * P
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = av*P + aw + ay
	R = 0
i:
	m.G0 = e + 32
	if R != 0 {
		goto L
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	bd = *I(p.Add(a, v(u(l0))+8))
	if bd == 0 {
		a1 = aB
		a2 = N
		goto j
	}
	f = 0
	w = aB
M:
	aC = c + 16
	aD = c + 12
	aE = c + 11
	be = m.G0
	g = be - 32
	m.G0 = g
	x = 1
	aF = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if o != 0 {
		goto N
	}
	aG = 4
O:
	bf = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
		goto P
	}
	aH = 4
Q:
	bg = i(*B(p.Add(a, v(u(l0))+20)))
	if bg != 0 {
		goto R
	}
	aI = bf * aH
S:
	if o != 0 {
		goto T
	}
	S = 3
U:
	y = aF + aG + aI + S*f
	z = *I(p.Add(a, v(u(l0))+12))
	if u(aF+z) < u(y+S) {
		d = x
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	switch A + -4 {
	case 0, 1, 2:
		goto k
	case 3, 4:
		goto V
	default:
	}
	aJ = y + 1
	if o == 0 {
		aK = aJ
		goto l
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	h = bi
W:
	if u(z) <= u(h) {
		d = x
		goto a
	}
	if 15 < u(A) {
		d = x
		goto a
	}
	aL = i(1) << (uint(A) % 32)
	if aL&36879 != 0 {
		goto X
	}
	if aL&3584 != 0 {
		goto Y
	}
	if i(1)<<(uint(A)%32)&384 == 0 {
		d = x
		goto a
	}
	q = h + 4
	U = z
m:
	aM = 1
	if u(q) < u(h) {
		d = aM
		goto a
	}
	if u(U) < u(q) {
		d = aM
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = h
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(aN)
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = q
	d = aN
a:
	m.G0 = g + 32
	if d != 0 {
		goto d
	}
	bp = i(*B(p.Add(a, v(u(c))+11)))
	if bp != 0 {
		W = w
		goto n
	}
	aO = *I(p.Add(a, v(u(c))+16))
	if u(aO) < u(w) {
		goto d
	}
	aP = *I(p.Add(a, v(u(c))+12))
	bq = *I(p.Add(a, v(u(l0))+12))
	if u(bq) < u(aP) {
		goto d
	}
	br = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = aO - w + br
	j = c + 24
	aQ = *I(p.Add(a, v(u(l0))+8))
	if u(f) < u(aQ) {
		goto Z
	}
	bs = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 1))) = b(bs)
	*I(p.Add(a, u(j))) = 0
e:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if u(aZ) < 2 {
		goto aa
	}
	if aZ != 10 {
		goto o
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	m.T0[by].(func(*base.Module, i))(m, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
c:
	X = 1
f:
	m.G0 = c + 48
	return X
L:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 20, 4)))
	m.T0[bS].(func(*base.Module, i))(m, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto c
A:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 20, 4)))
	m.T0[bP].(func(*base.Module, i))(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto c
s:
	ab = 8
	goto t
u:
	ac = 6
	goto v
w:
	ad = 5
	goto x
z:
	ah = 6
	ai = *I(p.Add(a, u(l0)))
	G = i(*B(p.Add(a, v(u(l0))+21)))
	if G != 0 {
		goto ab
	}
	aj = 4
ac:
	if G != 0 {
		goto ad
	}
	ak = 4
ae:
	al = aj*k + ak
	J = ai + al
	if G == 0 {
		goto af
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	am = ah
	n = a5
	an = 4
	ao = 5
ag:
	if u(n) < u(ao*F+al+am*(F-k)) {
		goto p
	}
	ap = *I(p.Add(a, v(u(l0))+12))
	if u(ap) < u(n) {
		goto p
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+an)), 0, 2))))
	if u(aq) <= u(ap-n) {
		goto ah
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	K = 10
	goto h
ab:
	aj = ah
	goto ac
ad:
	ak = 8
	goto ae
af:
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	am = 4
	n = a6
	an = 2
	ao = 3
	goto ag
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = aq
	*I(p.Add(a, u(l))) = ai + n
	K = 2
	goto h
C:
	Fn28797(m, e+8, l0, O+-1)
	a = m.M
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	aA = base.B2i32(az == 10)
	if az == 10 {
		R = aA
		goto i
	}
	ba = *I(p.Add(a, v(u(e))+8))
	bb = *I(p.Add(a, v(u(e))+20))
	bc = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = ba + bb - bc
	R = aA
	goto i
D:
	av = 5
	goto E
F:
	aw = 8
	goto G
H:
	ax = 6
	goto I
J:
	ay = 0
	goto K
d:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 20, 4)))
	m.T0[bM].(func(*base.Module, i))(m, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto c
j:
	bK = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(l2))) = a2 - a1 + bK
	X = 0
	goto f
ai:
	bJ = *I(p.Add(a, u(l2)))
	a1 = W
	a2 = bJ
	goto j
N:
	aG = 8
	goto O
P:
	aH = 6
	goto Q
R:
	aI = 0
	goto S
T:
	S = 5
	goto U
l:
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 2))))
	h = bj
	goto W
k:
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = T
	bh = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(bh)
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = T
	d = T
	goto a
V:
	if o != 0 {
		goto k
	}
	aK = y + 1
	goto l
X:
	Fn28794(m, g+8, l0, f)
	a = m.M
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))))
	if bk != 10 {
		goto aj
	}
	d = 1
	goto a
Y:
	q = h + 8
	U = z
	goto m
aj:
	bl = *I(p.Add(a, v(u(g))+8))
	bm = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, v(u(g))+20))
	bo = *I(p.Add(a, v(u(l0))+12))
	q = bl - bm + bn
	U = bo
	goto m
n:
	a0 = f + 1
	bI = *I(p.Add(a, v(u(l0))+8))
	if u(a0) < u(bI) {
		f = a0
		w = W
		goto M
	}
	goto ai
Z:
	aR = *I(p.Add(a, u(l0)))
	r = i(*B(p.Add(a, v(u(l0))+21)))
	if r != 0 {
		goto ak
	}
	C = 3
al:
	if r != 0 {
		goto am
	}
	aS = 4
an:
	if r != 0 {
		goto ao
	}
	aT = 4
ap:
	bt = i(*B(p.Add(a, v(u(l0))+20)))
	if bt != 0 {
		goto aq
	}
	aU = aT * aQ
ar:
	aV = C*f + aS + aU
	D = aR + aV
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	switch V + -4 {
	case 0, 1, 2:
		goto q
	case 3, 4:
		goto as
	default:
	}
	aW = D + 1
	if r == 0 {
		aX = aW
		goto r
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	s = bu
at:
	aY = *I(p.Add(a, v(u(l0))+12))
	if u(aY) < u(s) {
		goto au
	}
	if u(aV+C) <= u(s) {
		goto av
	}
au:
	bw = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 1))) = b(bw)
	*I(p.Add(a, u(j))) = 0
	goto e
r:
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))))
	s = bv
	goto at
q:
	Fn28795(m, j, V, D+1, C+-1)
	a = m.M
	goto e
as:
	if r != 0 {
		goto q
	}
	aX = D + 1
	goto r
ak:
	C = 5
	goto al
am:
	aS = 8
	goto an
ao:
	aT = 6
	goto ap
aq:
	aU = 0
	goto ar
av:
	Fn28796(m, j, V, aR+s, aY-s)
	a = m.M
	goto e
o:
	W = aP
	goto n
aa:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 28, 4)))
	bC = m.T0[bB].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC != 0 {
		goto c
	}
	bE = Fn28809(m, c+24, l1, c+4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto c
	}
	bG = *I(p.Add(a, u(l2)))
	bH = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l2))) = bG + bH
	goto o
b:
	return 0
}
func Fn31072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, c, aj, f, R, ak, al, g, z, am, d, S, T, an, ao, ap i
	var n, o, q, A, aq, ar, U, as, at, C, D, E, V, au, k, r i
	var F, av, W, aw, G, ax, K, ay, az, aA, X, aB, s, aC, aD, Y i
	var aE, t, aF, aG, L, aH, aI, Z, w, aJ, aa, aK, aL, aM, e, N i
	var aN, ab, aO, O, aP, l, aQ, aR, ac, ad, aS, aT, aU, aV, ae, x i
	var af, aW, P, Q, aX, ag i
	var y, ah, aY, aZ j
	_, _ = aC, aD
	ai = m.G0
	c = ai - 80
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = aj
e:
	if f == l0+4 {
		goto f
	}
	y = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = y
	*J(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+32)) = 0
	ah = 0
	*J(p.Add(a, v(u(c))+24)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	R = 10841320
	*I(p.Add(a, v(u(c))+40)) = R
	*J(p.Add(a, v(u(c))+16)) = y
	*J(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, u(c))) = R
	ak = Fn31309(m, c+24, c, f+20, l1, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	if ak == 0 {
		goto c
	}
	g = c + 24
	z = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	S = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
	T = c + 40
	*I(p.Add(a, v(u(d))+4)) = T
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = S
	*I(p.Add(a, v(u(d))+20)) = c
	*I(p.Add(a, v(u(d))+16)) = T
	Fn31504(m, an, ao, d+16)
	a = m.M
	ap = *I(p.Add(a, u(g)))
	n = z
	o = z
	q = ap
	A = z
h:
	aq = *I(p.Add(a, v(u(g))+4))
	ar = base.I32_div_s(aq-q, i(80))
	if u(ar) <= u(n) {
		goto i
	}
	if n == 0 {
		C = q
		D = A
		goto j
	}
	U = q + o
	as = Fn31505(m, d+4, U+-80, U)
	a = m.M
	at = *I(p.Add(a, u(g)))
	C = at
	D = A + as
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+o+24)), 0, 4))) = D
	n = n + 1
	o = o + 80
	q = C
	A = D
	goto h
c:
	aV = m.G0
	ae = 16
	x = aV - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 24
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if af == 0 {
		goto k
	}
	aW = Fn31424(m, af)
	a = m.M
	ag = aW
l:
	f = ag
	goto e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = L
	aJ = *I(p.Add(a, v(u(c))+28))
	aa = *I(p.Add(a, v(u(c))+24))
	aK = base.I32_div_s(aJ-aa, i(80))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = aa
	N = aK
n:
	if N == 0 {
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	ab = aN + aM
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ab)>>2)&1073741820)), 0, 4)))
	O = aO + ab&15*248
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	l = O + aP*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(L == 0) == 0 {
		goto o
	}
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 1))) = b(aQ)
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if aR != 1 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = ad
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 8))) = aZ
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 148, 4)))
	if aS == aT {
		goto a
	}
	if l2 != 1 {
		goto p
	}
	if ac != 0 {
		goto d
	}
a:
	e = e + 80
	N = N + -1
	goto n
f:
	m.G0 = c + 80
	return
g:
	aH = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = m.G0
	Z = 16
	w = aI - Z
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = c + 24
	Fn31510(m, w+12)
	a = m.M
	m.G0 = w + Z
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return
q:
	E = c + 24
	V = 0
	au = m.G0
	k = au - 16
	m.G0 = k
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))) = h(V)
	r = V
	F = 56
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	W = *I(p.Add(a, u(E)))
	aw = base.I32_div_s(av-W, i(80))
	if u(aw) <= u(r) {
		goto s
	}
	G = W + F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G+-16)), 0, 4)))
	if ax != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 1 < u(K) {
		goto b
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+14+K)), 0, 1))))
	if ay != 0 {
		goto b
	}
	Fn31547(m, E, K, r)
	a = m.M
	az = *I(p.Add(a, u(G)))
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+14+az)), 0, 1))) = b(aA)
b:
	r = r + 1
	F = F + 80
	goto r
i:
	m.G0 = d + 32
	goto q
t:
	X = c + 24
	aB = m.G0
	s = aB - 16
	m.G0 = s
	if l2 != 1 {
		goto u
	}
	aC = Fn31506(m, X, s+15)
	a = m.M
v:
	m.G0 = s + 16
	Y = c + 24
	aE = m.G0
	t = aE - 16
	m.G0 = t
	if l2 != 1 {
		goto w
	}
	aF = Fn31508(m, Y, t+15)
	a = m.M
	L = aF
x:
	m.G0 = t + 16
	goto m
s:
	m.G0 = k + 16
	goto t
u:
	aD = Fn31507(m, X, s+14)
	a = m.M
	goto v
w:
	aG = Fn31509(m, Y, t+14)
	a = m.M
	L = aG
	goto x
d:
	aU = 0
	*B(p.Add(a, v(u(l))+68)) = b(aU)
	goto a
p:
	if l2 != 2 {
		goto a
	}
	if ad == 2 {
		goto a
	}
	goto d
k:
	P = f
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != aX {
		P = Q
		goto y
	}
	ag = Q
	goto l
}
func Fn31932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, c, aj, f, R, ak, al, g, z, am, d, S, T, an, ao, ap i
	var n, o, q, A, aq, ar, U, as, at, C, D, E, V, au, k, r i
	var F, av, W, aw, G, ax, K, ay, az, aA, X, aB, s, aC, aD, Y i
	var aE, t, aF, aG, L, aH, aI, Z, w, aJ, aa, aK, aL, aM, e, N i
	var aN, ab, aO, O, aP, l, aQ, aR, ac, ad, aS, aT, aU, aV, ae, x i
	var af, aW, P, Q, aX, ag i
	var y, ah, aY, aZ j
	_, _ = aC, aD
	ai = m.G0
	c = ai - 80
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = aj
e:
	if f == l0+4 {
		goto f
	}
	y = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = y
	*J(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+32)) = 0
	ah = 0
	*J(p.Add(a, v(u(c))+24)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	R = 10841320
	*I(p.Add(a, v(u(c))+40)) = R
	*J(p.Add(a, v(u(c))+16)) = y
	*J(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, u(c))) = R
	ak = Fn31980(m, c+24, c, f+20, l1, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	if ak == 0 {
		goto c
	}
	g = c + 24
	z = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	S = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
	T = c + 40
	*I(p.Add(a, v(u(d))+4)) = T
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = S
	*I(p.Add(a, v(u(d))+20)) = c
	*I(p.Add(a, v(u(d))+16)) = T
	Fn31504(m, an, ao, d+16)
	a = m.M
	ap = *I(p.Add(a, u(g)))
	n = z
	o = z
	q = ap
	A = z
h:
	aq = *I(p.Add(a, v(u(g))+4))
	ar = base.I32_div_s(aq-q, i(80))
	if u(ar) <= u(n) {
		goto i
	}
	if n == 0 {
		C = q
		D = A
		goto j
	}
	U = q + o
	as = Fn31505(m, d+4, U+-80, U)
	a = m.M
	at = *I(p.Add(a, u(g)))
	C = at
	D = A + as
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+o+24)), 0, 4))) = D
	n = n + 1
	o = o + 80
	q = C
	A = D
	goto h
c:
	aV = m.G0
	ae = 16
	x = aV - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 24
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if af == 0 {
		goto k
	}
	aW = Fn31424(m, af)
	a = m.M
	ag = aW
l:
	f = ag
	goto e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = L
	aJ = *I(p.Add(a, v(u(c))+28))
	aa = *I(p.Add(a, v(u(c))+24))
	aK = base.I32_div_s(aJ-aa, i(80))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = aa
	N = aK
n:
	if N == 0 {
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	ab = aN + aM
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ab)>>2)&1073741820)), 0, 4)))
	O = aO + ab&15*248
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	l = O + aP*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(L == 0) == 0 {
		goto o
	}
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 1))) = b(aQ)
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if aR != 1 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = ad
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 8))) = aZ
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 148, 4)))
	if aS == aT {
		goto a
	}
	if l2 != 1 {
		goto p
	}
	if ac != 0 {
		goto d
	}
a:
	e = e + 80
	N = N + -1
	goto n
f:
	m.G0 = c + 80
	return
g:
	aH = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = m.G0
	Z = 16
	w = aI - Z
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = c + 24
	Fn31510(m, w+12)
	a = m.M
	m.G0 = w + Z
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return
q:
	E = c + 24
	V = 0
	au = m.G0
	k = au - 16
	m.G0 = k
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))) = h(V)
	r = V
	F = 56
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	W = *I(p.Add(a, u(E)))
	aw = base.I32_div_s(av-W, i(80))
	if u(aw) <= u(r) {
		goto s
	}
	G = W + F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G+-16)), 0, 4)))
	if ax != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 1 < u(K) {
		goto b
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+14+K)), 0, 1))))
	if ay != 0 {
		goto b
	}
	Fn31547(m, E, K, r)
	a = m.M
	az = *I(p.Add(a, u(G)))
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+14+az)), 0, 1))) = b(aA)
b:
	r = r + 1
	F = F + 80
	goto r
i:
	m.G0 = d + 32
	goto q
t:
	X = c + 24
	aB = m.G0
	s = aB - 16
	m.G0 = s
	if l2 != 1 {
		goto u
	}
	aC = Fn31506(m, X, s+15)
	a = m.M
v:
	m.G0 = s + 16
	Y = c + 24
	aE = m.G0
	t = aE - 16
	m.G0 = t
	if l2 != 1 {
		goto w
	}
	aF = Fn31508(m, Y, t+15)
	a = m.M
	L = aF
x:
	m.G0 = t + 16
	goto m
s:
	m.G0 = k + 16
	goto t
u:
	aD = Fn31507(m, X, s+14)
	a = m.M
	goto v
w:
	aG = Fn31509(m, Y, t+14)
	a = m.M
	L = aG
	goto x
d:
	aU = 0
	*B(p.Add(a, v(u(l))+68)) = b(aU)
	goto a
p:
	if l2 != 2 {
		goto a
	}
	if ad == 2 {
		goto a
	}
	goto d
k:
	P = f
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != aX {
		P = Q
		goto y
	}
	ag = Q
	goto l
}
func Fn32406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, c, aj, f, R, ak, al, g, z, am, d, S, T, an, ao, ap i
	var n, o, q, A, aq, ar, U, as, at, C, D, E, V, au, k, r i
	var F, av, W, aw, G, ax, K, ay, az, aA, X, aB, s, aC, aD, Y i
	var aE, t, aF, aG, L, aH, aI, Z, w, aJ, aa, aK, aL, aM, e, N i
	var aN, ab, aO, O, aP, l, aQ, aR, ac, ad, aS, aT, aU, aV, ae, x i
	var af, aW, P, Q, aX, ag i
	var y, ah, aY, aZ j
	_, _ = aC, aD
	ai = m.G0
	c = ai - 80
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = aj
e:
	if f == l0+4 {
		goto f
	}
	y = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = y
	*J(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+32)) = 0
	ah = 0
	*J(p.Add(a, v(u(c))+24)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	R = 10841320
	*I(p.Add(a, v(u(c))+40)) = R
	*J(p.Add(a, v(u(c))+16)) = y
	*J(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, u(c))) = R
	ak = Fn32473(m, c+24, c, f+20, l1, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	if ak == 0 {
		goto c
	}
	g = c + 24
	z = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	S = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
	T = c + 40
	*I(p.Add(a, v(u(d))+4)) = T
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = S
	*I(p.Add(a, v(u(d))+20)) = c
	*I(p.Add(a, v(u(d))+16)) = T
	Fn31504(m, an, ao, d+16)
	a = m.M
	ap = *I(p.Add(a, u(g)))
	n = z
	o = z
	q = ap
	A = z
h:
	aq = *I(p.Add(a, v(u(g))+4))
	ar = base.I32_div_s(aq-q, i(80))
	if u(ar) <= u(n) {
		goto i
	}
	if n == 0 {
		C = q
		D = A
		goto j
	}
	U = q + o
	as = Fn31505(m, d+4, U+-80, U)
	a = m.M
	at = *I(p.Add(a, u(g)))
	C = at
	D = A + as
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+o+24)), 0, 4))) = D
	n = n + 1
	o = o + 80
	q = C
	A = D
	goto h
c:
	aV = m.G0
	ae = 16
	x = aV - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 24
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if af == 0 {
		goto k
	}
	aW = Fn31424(m, af)
	a = m.M
	ag = aW
l:
	f = ag
	goto e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = L
	aJ = *I(p.Add(a, v(u(c))+28))
	aa = *I(p.Add(a, v(u(c))+24))
	aK = base.I32_div_s(aJ-aa, i(80))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = aa
	N = aK
n:
	if N == 0 {
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	ab = aN + aM
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ab)>>2)&1073741820)), 0, 4)))
	O = aO + ab&15*248
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	l = O + aP*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(L == 0) == 0 {
		goto o
	}
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 1))) = b(aQ)
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if aR != 1 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = ad
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 8))) = aZ
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 148, 4)))
	if aS == aT {
		goto a
	}
	if l2 != 1 {
		goto p
	}
	if ac != 0 {
		goto d
	}
a:
	e = e + 80
	N = N + -1
	goto n
f:
	m.G0 = c + 80
	return
g:
	aH = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = m.G0
	Z = 16
	w = aI - Z
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = c + 24
	Fn31510(m, w+12)
	a = m.M
	m.G0 = w + Z
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return
q:
	E = c + 24
	V = 0
	au = m.G0
	k = au - 16
	m.G0 = k
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))) = h(V)
	r = V
	F = 56
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	W = *I(p.Add(a, u(E)))
	aw = base.I32_div_s(av-W, i(80))
	if u(aw) <= u(r) {
		goto s
	}
	G = W + F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G+-16)), 0, 4)))
	if ax != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 1 < u(K) {
		goto b
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+14+K)), 0, 1))))
	if ay != 0 {
		goto b
	}
	Fn31547(m, E, K, r)
	a = m.M
	az = *I(p.Add(a, u(G)))
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+14+az)), 0, 1))) = b(aA)
b:
	r = r + 1
	F = F + 80
	goto r
i:
	m.G0 = d + 32
	goto q
t:
	X = c + 24
	aB = m.G0
	s = aB - 16
	m.G0 = s
	if l2 != 1 {
		goto u
	}
	aC = Fn31506(m, X, s+15)
	a = m.M
v:
	m.G0 = s + 16
	Y = c + 24
	aE = m.G0
	t = aE - 16
	m.G0 = t
	if l2 != 1 {
		goto w
	}
	aF = Fn31508(m, Y, t+15)
	a = m.M
	L = aF
x:
	m.G0 = t + 16
	goto m
s:
	m.G0 = k + 16
	goto t
u:
	aD = Fn31507(m, X, s+14)
	a = m.M
	goto v
w:
	aG = Fn31509(m, Y, t+14)
	a = m.M
	L = aG
	goto x
d:
	aU = 0
	*B(p.Add(a, v(u(l))+68)) = b(aU)
	goto a
p:
	if l2 != 2 {
		goto a
	}
	if ad == 2 {
		goto a
	}
	goto d
k:
	P = f
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != aX {
		P = Q
		goto y
	}
	ag = Q
	goto l
}
func Fn32595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, c, aj, f, R, ak, al, g, z, am, d, S, T, an, ao, ap i
	var n, o, q, A, aq, ar, U, as, at, C, D, E, V, au, k, r i
	var F, av, W, aw, G, ax, K, ay, az, aA, X, aB, s, aC, aD, Y i
	var aE, t, aF, aG, L, aH, aI, Z, w, aJ, aa, aK, aL, aM, e, N i
	var aN, ab, aO, O, aP, l, aQ, aR, ac, ad, aS, aT, aU, aV, ae, x i
	var af, aW, P, Q, aX, ag i
	var y, ah, aY, aZ j
	_, _ = aC, aD
	ai = m.G0
	c = ai - 80
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = aj
e:
	if f == l0+4 {
		goto f
	}
	y = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = y
	*J(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+32)) = 0
	ah = 0
	*J(p.Add(a, v(u(c))+24)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	R = 10841320
	*I(p.Add(a, v(u(c))+40)) = R
	*J(p.Add(a, v(u(c))+16)) = y
	*J(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, u(c))) = R
	ak = Fn32621(m, c+24, c, f+20, l1, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	if ak == 0 {
		goto c
	}
	g = c + 24
	z = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	S = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
	T = c + 40
	*I(p.Add(a, v(u(d))+4)) = T
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = S
	*I(p.Add(a, v(u(d))+20)) = c
	*I(p.Add(a, v(u(d))+16)) = T
	Fn31504(m, an, ao, d+16)
	a = m.M
	ap = *I(p.Add(a, u(g)))
	n = z
	o = z
	q = ap
	A = z
h:
	aq = *I(p.Add(a, v(u(g))+4))
	ar = base.I32_div_s(aq-q, i(80))
	if u(ar) <= u(n) {
		goto i
	}
	if n == 0 {
		C = q
		D = A
		goto j
	}
	U = q + o
	as = Fn31505(m, d+4, U+-80, U)
	a = m.M
	at = *I(p.Add(a, u(g)))
	C = at
	D = A + as
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+o+24)), 0, 4))) = D
	n = n + 1
	o = o + 80
	q = C
	A = D
	goto h
c:
	aV = m.G0
	ae = 16
	x = aV - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 24
	Fn31510(m, x+12)
	a = m.M
	m.G0 = x + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if af == 0 {
		goto k
	}
	aW = Fn31424(m, af)
	a = m.M
	ag = aW
l:
	f = ag
	goto e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = L
	aJ = *I(p.Add(a, v(u(c))+28))
	aa = *I(p.Add(a, v(u(c))+24))
	aK = base.I32_div_s(aJ-aa, i(80))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = aa
	N = aK
n:
	if N == 0 {
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	ab = aN + aM
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ab)>>2)&1073741820)), 0, 4)))
	O = aO + ab&15*248
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	l = O + aP*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(L == 0) == 0 {
		goto o
	}
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 1))) = b(aQ)
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if aR != 1 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = ad
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 8))) = aZ
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 148, 4)))
	if aS == aT {
		goto a
	}
	if l2 != 1 {
		goto p
	}
	if ac != 0 {
		goto d
	}
a:
	e = e + 80
	N = N + -1
	goto n
f:
	m.G0 = c + 80
	return
g:
	aH = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = m.G0
	Z = 16
	w = aI - Z
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = c + 24
	Fn31510(m, w+12)
	a = m.M
	m.G0 = w + Z
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return
q:
	E = c + 24
	V = 0
	au = m.G0
	k = au - 16
	m.G0 = k
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))) = h(V)
	r = V
	F = 56
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	W = *I(p.Add(a, u(E)))
	aw = base.I32_div_s(av-W, i(80))
	if u(aw) <= u(r) {
		goto s
	}
	G = W + F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G+-16)), 0, 4)))
	if ax != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 1 < u(K) {
		goto b
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+14+K)), 0, 1))))
	if ay != 0 {
		goto b
	}
	Fn31547(m, E, K, r)
	a = m.M
	az = *I(p.Add(a, u(G)))
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+14+az)), 0, 1))) = b(aA)
b:
	r = r + 1
	F = F + 80
	goto r
i:
	m.G0 = d + 32
	goto q
t:
	X = c + 24
	aB = m.G0
	s = aB - 16
	m.G0 = s
	if l2 != 1 {
		goto u
	}
	aC = Fn31506(m, X, s+15)
	a = m.M
v:
	m.G0 = s + 16
	Y = c + 24
	aE = m.G0
	t = aE - 16
	m.G0 = t
	if l2 != 1 {
		goto w
	}
	aF = Fn31508(m, Y, t+15)
	a = m.M
	L = aF
x:
	m.G0 = t + 16
	goto m
s:
	m.G0 = k + 16
	goto t
u:
	aD = Fn31507(m, X, s+14)
	a = m.M
	goto v
w:
	aG = Fn31509(m, Y, t+14)
	a = m.M
	L = aG
	goto x
d:
	aU = 0
	*B(p.Add(a, v(u(l))+68)) = b(aU)
	goto a
p:
	if l2 != 2 {
		goto a
	}
	if ad == 2 {
		goto a
	}
	goto d
k:
	P = f
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != aX {
		P = Q
		goto y
	}
	ag = Q
	goto l
}
func Fn37869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, d, c, h, s, g, t, w, x, y, f, z, A, C, D i
	var E, F, G, H, e, K, k, L, N, O, P, Q, R, S, T, U i
	var l, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, n, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, o i
	var au, av j
	q = 0
	r = m.G0
	d = r - 48
	m.G0 = d
	c = Fn29445(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*B(p.Add(a, v(u(c))+9)) = b(q)
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = av
	h = Fn32739(m, l0, l1, d+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if h < 1 {
		goto g
	}
	g = *I(p.Add(a, v(u(c))+12))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if t != 70 {
		goto h
	}
	w = 1
	*B(p.Add(a, v(u(c))+9)) = b(w)
	e = g
a:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	k = K + -48
	if 22 < u(k) {
		goto d
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto d
	}
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
e:
	P = i(*B(p.Add(a, v(u(c))+9)))
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+12))
	R = Fn37986(m, Q, c)
	a = m.M
	if R != 0 {
		goto i
	}
	S = *I(p.Add(a, v(u(c))+12))
	T = Fn37987(m, S, c)
	a = m.M
	if T == 0 {
		goto b
	}
i:
	if h != 0 {
		goto j
	}
	U = *I(p.Add(a, v(u(c))+12))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 6, 1))))
	if l == 70 {
		goto k
	}
	if l != 48 {
		goto l
	}
k:
	V = 1
	*B(p.Add(a, v(u(c))+9)) = b(V)
m:
	Y = *I(p.Add(a, v(u(c))+12))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 7, 1))))
	if Z != 70 {
		goto n
	}
	aa = 1
	*B(p.Add(a, v(u(c))+9)) = b(aa)
b:
	ar = i(*B(p.Add(a, v(u(c))+9)))
	if ar != 0 {
		o = 0
		goto o
	}
	as = *I(p.Add(a, v(u(c))+12))
	at = Fn37966(m, as, c)
	a = m.M
	o = at
o:
	m.G0 = d + 48
	return o
g:
	f = *I(p.Add(a, v(u(c))+12))
	if h != 0 {
		goto p
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if z != 70 {
		goto q
	}
	A = 1
	*B(p.Add(a, v(u(c))+9)) = b(A)
	e = f
	goto a
c:
	return 0
h:
	x = i(*B(p.Add(a, u(c))))
	if 245 < u((x+-58)&255) {
		e = g
		goto a
	}
	y = 48
	*B(p.Add(a, u(c))) = b(y)
	e = g
	goto a
p:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if E != 70 {
		goto r
	}
	F = 1
	*B(p.Add(a, v(u(c))+9)) = b(F)
	e = f
	goto a
q:
	C = i(*B(p.Add(a, v(u(c))+1)))
	if 245 < u((C+-58)&255) {
		e = f
		goto a
	}
	D = 48
	*B(p.Add(a, v(u(c))+1)) = b(D)
	e = f
	goto a
r:
	G = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((G+-58)&255) {
		e = f
		goto a
	}
	H = 48
	*B(p.Add(a, v(u(c))+2)) = b(H)
	e = f
	goto a
d:
	N = i(*B(p.Add(a, v(u(c))+8)))
	if 247 < u((N+-58)&255) {
		goto e
	}
	O = 50
	*B(p.Add(a, v(u(c))+8)) = b(O)
	goto e
j:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 1))) = b(ad)
	*I(p.Add(a, v(u(d))+36)) = l1
	*I(p.Add(a, v(u(d))+40)) = d + 16
	Fn38861(m, d+36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 45, 1))))
	if af != 1 {
		goto f
	}
	ag = *I(p.Add(a, v(u(c))+12))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 6, 1))))
	if n == 70 {
		goto s
	}
	if n != 48 {
		goto t
	}
s:
	ah = 1
	*B(p.Add(a, v(u(c))+9)) = b(ah)
f:
	Fn38861(m, d+36)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	if al != 1 {
		goto b
	}
	am = *I(p.Add(a, v(u(c))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 7, 1))))
	if an != 70 {
		goto u
	}
	ao = 1
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	goto b
l:
	W = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((W+-58)&255) {
		goto v
	}
	X = 49
	*B(p.Add(a, v(u(c))+6)) = b(X)
v:
	goto m
n:
	ab = i(*B(p.Add(a, v(u(c))+7)))
	if 245 < u((ab+-58)&255) {
		goto b
	}
	ac = 48
	*B(p.Add(a, v(u(c))+7)) = b(ac)
	goto b
t:
	ai = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((ai+-58)&255) {
		goto w
	}
	aj = 49
	*B(p.Add(a, v(u(c))+6)) = b(aj)
w:
	goto f
u:
	ap = i(*B(p.Add(a, v(u(c))+7)))
	if 245 < u((ap+-58)&255) {
		goto b
	}
	aq = 48
	*B(p.Add(a, v(u(c))+7)) = b(aq)
	goto b
}
func Fn38182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, d, e, s, t, f, g, w, x, h, j, k, y, z, l i
	var A, B, n, o, q, C, D, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto b
	}
	if d != e {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if s < t {
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if f < d {
		goto f
	}
	g = 0
	if f != d {
		c = g
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if x <= w {
		c = g
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	k = 1
	if h != j {
		c = k
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z <= y {
		c = k
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
c:
	c = 1
a:
	m.G0 = b + 176
	return c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if l < d {
		goto h
	}
	if l != d {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B <= A {
		goto d
	}
h:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	n = *I(p.Add(a, v(u(l2))+104))
	o = *I(p.Add(a, v(u(l1))+104))
	if n < o {
		goto i
	}
	q = 1
	if n != o {
		c = q
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		c = q
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
}
func Fn38484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, d, e, s, t, f, g, w, x, h, j, k, y, z, l i
	var A, B, n, o, q, C, D, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto b
	}
	if d != e {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if s < t {
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if f < d {
		goto f
	}
	g = 0
	if f != d {
		c = g
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if x <= w {
		c = g
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	k = 1
	if h != j {
		c = k
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z <= y {
		c = k
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
c:
	c = 1
a:
	m.G0 = b + 176
	return c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if l < d {
		goto h
	}
	if l != d {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B <= A {
		goto d
	}
h:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	n = *I(p.Add(a, v(u(l2))+104))
	o = *I(p.Add(a, v(u(l1))+104))
	if n < o {
		goto i
	}
	q = 1
	if n != o {
		c = q
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		c = q
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
}
func Fn38762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, d, e, s, t, f, g, w, x, h, j, k, y, z, l i
	var A, B, n, o, q, C, D, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto b
	}
	if d != e {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if s < t {
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if f < d {
		goto f
	}
	g = 0
	if f != d {
		c = g
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if x <= w {
		c = g
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	k = 1
	if h != j {
		c = k
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z <= y {
		c = k
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
c:
	c = 1
a:
	m.G0 = b + 176
	return c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if l < d {
		goto h
	}
	if l != d {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B <= A {
		goto d
	}
h:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	n = *I(p.Add(a, v(u(l2))+104))
	o = *I(p.Add(a, v(u(l1))+104))
	if n < o {
		goto i
	}
	q = 1
	if n != o {
		c = q
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		c = q
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
}
func Fn39005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, d, e, s, t, f, g, w, x, h, j, k, y, z, l i
	var A, B, n, o, q, C, D, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto b
	}
	if d != e {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if s < t {
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if f < d {
		goto f
	}
	g = 0
	if f != d {
		c = g
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if x <= w {
		c = g
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	k = 1
	if h != j {
		c = k
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z <= y {
		c = k
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
c:
	c = 1
a:
	m.G0 = b + 176
	return c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if l < d {
		goto h
	}
	if l != d {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B <= A {
		goto d
	}
h:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
d:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	n = *I(p.Add(a, v(u(l2))+104))
	o = *I(p.Add(a, v(u(l1))+104))
	if n < o {
		goto i
	}
	q = 1
	if n != o {
		c = q
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		c = q
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto c
}
func Fn39414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, g, E, F, G, H, J, e, K, L, N, h, O, P i
	var Q, R, S, T, j, k, U, s, t, V, W, X, Y, Z, aa, ab i
	var ac, w, ad, ae, af, ag, ah, l, n, ai, x, y, aj, ak, al, am i
	var an, o, ao, ap, aq, q, ar, as, at, z, au, r, av, aw, f i
	var ax, ay d
	A = m.G0
	c = A - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != E {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ay
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn35449(m, c, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if H < 1 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((K+-58)&255) {
		h = e
		goto i
	}
	L = 50
	*B(p.Add(a, u(e))) = b(L)
	N = *I(p.Add(a, u(l0)))
	h = N
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((O+-58)&255) {
		goto j
	}
	P = 49
	*B(p.Add(a, v(u(h))+3)) = b(P)
j:
	Q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Q | 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	S = *I(p.Add(a, v(u(l1))+28))
	T = base.I32_div_s(R-S, i(24))
	j = T
	k = 8
k:
	if j == 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(l1))+28))
	s = U + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == V {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	Y = Fn30703(m, t, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if -1 < Y {
		goto d
	}
	aa = *I(p.Add(a, u(l0)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 9, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l0))+12))
	w = ac | 2
	*I(p.Add(a, v(u(l0))+12)) = w
	r = w
e:
	if r != 3 {
		goto l
	}
	f = 0
	goto a
b:
	return 0
c:
	au = *I(p.Add(a, v(u(l0))+12))
	r = au
	goto e
h:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ae | 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ag = *I(p.Add(a, v(u(l1))+28))
	ah = base.I32_div_s(af-ag, i(24))
	l = ah
	n = 8
m:
	if l == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l1))+28))
	x = ai + n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == aj {
		goto f
	}
	ak = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, v(u(l0))+4))
	am = Fn30703(m, y, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((ao+-58)&255) {
		q = o
		goto n
	}
	ap = 50
	*B(p.Add(a, u(o))) = b(ap)
	aq = *I(p.Add(a, u(l0)))
	q = aq
n:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	if 246 < u((ar+-58)&255) {
		goto o
	}
	as = 49
	*B(p.Add(a, v(u(q))+3)) = b(as)
o:
	at = *I(p.Add(a, v(u(l0))+12))
	z = at | 1
	*I(p.Add(a, v(u(l0))+12)) = z
	r = z
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto m
l:
	av = *I(p.Add(a, u(l0)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 9, 1))))
	f = aw ^ 1
	goto a
}
func Fn39415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, h, J, K, L, N, O, j, P, Q, R, e, S, T i
	var U, s, t, V, W, X, Y, k, l, Z, w, x, aa, ab, ac, ad i
	var ae, af, y, ag, ah, ai, aj, n, o, ak, z, A, al, am, an, ao i
	var ap, q, aq, ar, as, f, at, au, av, C, E, aw, F, ax, r, ay i
	var az, g i
	var aA, aB d
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if H == 3 {
		g = 0
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h != J {
		goto g
	}
	g = 1
a:
	m.G0 = c + 16
	return g & 1
g:
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aB
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, v(u(l0))+4))
	N = Fn35519(m, c, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 1 {
		goto h
	}
	j = *I(p.Add(a, u(l0)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 247 < u((P+-58)&255) {
		e = j
		goto i
	}
	Q = 50
	*B(p.Add(a, u(j))) = b(Q)
	R = *I(p.Add(a, u(l0)))
	e = R
i:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 246 < u((S+-58)&255) {
		s = e
		goto j
	}
	T = 49
	*B(p.Add(a, v(u(e))+1)) = b(T)
	U = *I(p.Add(a, u(l0)))
	s = U
j:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 9, 1))) = b(t)
	V = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = V | t
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	X = *I(p.Add(a, v(u(l1))+28))
	Y = base.I32_div_s(W-X, i(24))
	k = Y
	l = 8
k:
	if k == 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l1))+28))
	w = Z + l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == aa {
		goto d
	}
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = Fn30711(m, x, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if -1 < ad {
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+12))
	y = af | 2
	*I(p.Add(a, v(u(l0))+12)) = y
	r = y
e:
	if r != 3 {
		goto l
	}
	g = 0
	goto a
c:
	ax = *I(p.Add(a, v(u(l0))+12))
	r = ax
	goto e
h:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	n = aj
	o = 8
m:
	if n == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	z = ak + o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30711(m, A, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	q = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		f = q
		goto n
	}
	ar = 50
	*B(p.Add(a, u(q))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	f = as
n:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if 246 < u((at+-58)&255) {
		C = f
		goto o
	}
	au = 49
	*B(p.Add(a, v(u(f))+1)) = b(au)
	av = *I(p.Add(a, u(l0)))
	C = av
o:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 9, 1))) = b(E)
	aw = *I(p.Add(a, v(u(l0))+12))
	F = aw | E
	*I(p.Add(a, v(u(l0))+12)) = F
	r = F
	goto e
b:
	return 0
d:
	k = k + -1
	l = l + 24
	goto k
f:
	n = n + -1
	o = o + 24
	goto m
l:
	ay = *I(p.Add(a, u(l0)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 9, 1))))
	g = az ^ 1
	goto a
}
func Fn39439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, g, E, F, G, H, J, e, K, L, N, h, O, P i
	var Q, R, S, T, j, k, U, s, t, V, W, X, Y, Z, aa, ab i
	var ac, w, ad, ae, af, ag, ah, l, n, ai, x, y, aj, ak, al, am i
	var an, o, ao, ap, aq, q, ar, as, at, z, au, r, av, aw, f i
	var ax, ay d
	A = m.G0
	c = A - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != E {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ay
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn35519(m, c, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if H < 1 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((K+-58)&255) {
		h = e
		goto i
	}
	L = 50
	*B(p.Add(a, u(e))) = b(L)
	N = *I(p.Add(a, u(l0)))
	h = N
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((O+-58)&255) {
		goto j
	}
	P = 49
	*B(p.Add(a, v(u(h))+3)) = b(P)
j:
	Q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Q | 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	S = *I(p.Add(a, v(u(l1))+28))
	T = base.I32_div_s(R-S, i(24))
	j = T
	k = 8
k:
	if j == 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(l1))+28))
	s = U + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == V {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	Y = Fn30711(m, t, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if -1 < Y {
		goto d
	}
	aa = *I(p.Add(a, u(l0)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 9, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l0))+12))
	w = ac | 2
	*I(p.Add(a, v(u(l0))+12)) = w
	r = w
e:
	if r != 3 {
		goto l
	}
	f = 0
	goto a
b:
	return 0
c:
	au = *I(p.Add(a, v(u(l0))+12))
	r = au
	goto e
h:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ae | 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ag = *I(p.Add(a, v(u(l1))+28))
	ah = base.I32_div_s(af-ag, i(24))
	l = ah
	n = 8
m:
	if l == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l1))+28))
	x = ai + n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == aj {
		goto f
	}
	ak = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, v(u(l0))+4))
	am = Fn30711(m, y, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((ao+-58)&255) {
		q = o
		goto n
	}
	ap = 50
	*B(p.Add(a, u(o))) = b(ap)
	aq = *I(p.Add(a, u(l0)))
	q = aq
n:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	if 246 < u((ar+-58)&255) {
		goto o
	}
	as = 49
	*B(p.Add(a, v(u(q))+3)) = b(as)
o:
	at = *I(p.Add(a, v(u(l0))+12))
	z = at | 1
	*I(p.Add(a, v(u(l0))+12)) = z
	r = z
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto m
l:
	av = *I(p.Add(a, u(l0)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 9, 1))))
	f = aw ^ 1
	goto a
}
func Fn39546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, g, E, F, G, H, J, e, K, L, N, h, O, P i
	var Q, R, S, T, j, k, U, s, t, V, W, X, Y, Z, aa, ab i
	var ac, w, ad, ae, af, ag, ah, l, n, ai, x, y, aj, ak, al, am i
	var an, o, ao, ap, aq, q, ar, as, at, z, au, r, av, aw, f i
	var ax, ay d
	A = m.G0
	c = A - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != E {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ay
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn29356(m, c, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if H < 1 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((K+-58)&255) {
		h = e
		goto i
	}
	L = 50
	*B(p.Add(a, u(e))) = b(L)
	N = *I(p.Add(a, u(l0)))
	h = N
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((O+-58)&255) {
		goto j
	}
	P = 49
	*B(p.Add(a, v(u(h))+3)) = b(P)
j:
	Q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Q | 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	S = *I(p.Add(a, v(u(l1))+28))
	T = base.I32_div_s(R-S, i(24))
	j = T
	k = 8
k:
	if j == 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(l1))+28))
	s = U + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == V {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	Y = Fn29357(m, t, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if -1 < Y {
		goto d
	}
	aa = *I(p.Add(a, u(l0)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 9, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l0))+12))
	w = ac | 2
	*I(p.Add(a, v(u(l0))+12)) = w
	r = w
e:
	if r != 3 {
		goto l
	}
	f = 0
	goto a
b:
	return 0
c:
	au = *I(p.Add(a, v(u(l0))+12))
	r = au
	goto e
h:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ae | 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ag = *I(p.Add(a, v(u(l1))+28))
	ah = base.I32_div_s(af-ag, i(24))
	l = ah
	n = 8
m:
	if l == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l1))+28))
	x = ai + n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == aj {
		goto f
	}
	ak = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, v(u(l0))+4))
	am = Fn29357(m, y, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((ao+-58)&255) {
		q = o
		goto n
	}
	ap = 50
	*B(p.Add(a, u(o))) = b(ap)
	aq = *I(p.Add(a, u(l0)))
	q = aq
n:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	if 246 < u((ar+-58)&255) {
		goto o
	}
	as = 49
	*B(p.Add(a, v(u(q))+3)) = b(as)
o:
	at = *I(p.Add(a, v(u(l0))+12))
	z = at | 1
	*I(p.Add(a, v(u(l0))+12)) = z
	r = z
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto m
l:
	av = *I(p.Add(a, u(l0)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 9, 1))))
	f = aw ^ 1
	goto a
}
func Fn39547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, h, J, K, L, N, O, j, P, Q, R, e, S, T i
	var U, s, t, V, W, X, Y, k, l, Z, w, x, aa, ab, ac, ad i
	var ae, af, y, ag, ah, ai, aj, n, o, ak, z, A, al, am, an, ao i
	var ap, q, aq, ar, as, f, at, au, av, C, E, aw, F, ax, r, ay i
	var az, g i
	var aA, aB d
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if H == 3 {
		g = 0
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h != J {
		goto g
	}
	g = 1
a:
	m.G0 = c + 16
	return g & 1
g:
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aB
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, v(u(l0))+4))
	N = Fn30372(m, c, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 1 {
		goto h
	}
	j = *I(p.Add(a, u(l0)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 247 < u((P+-58)&255) {
		e = j
		goto i
	}
	Q = 50
	*B(p.Add(a, u(j))) = b(Q)
	R = *I(p.Add(a, u(l0)))
	e = R
i:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 246 < u((S+-58)&255) {
		s = e
		goto j
	}
	T = 49
	*B(p.Add(a, v(u(e))+1)) = b(T)
	U = *I(p.Add(a, u(l0)))
	s = U
j:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 9, 1))) = b(t)
	V = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = V | t
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	X = *I(p.Add(a, v(u(l1))+28))
	Y = base.I32_div_s(W-X, i(24))
	k = Y
	l = 8
k:
	if k == 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l1))+28))
	w = Z + l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == aa {
		goto d
	}
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = Fn30373(m, x, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if -1 < ad {
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+12))
	y = af | 2
	*I(p.Add(a, v(u(l0))+12)) = y
	r = y
e:
	if r != 3 {
		goto l
	}
	g = 0
	goto a
c:
	ax = *I(p.Add(a, v(u(l0))+12))
	r = ax
	goto e
h:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	n = aj
	o = 8
m:
	if n == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	z = ak + o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30373(m, A, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	q = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		f = q
		goto n
	}
	ar = 50
	*B(p.Add(a, u(q))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	f = as
n:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if 246 < u((at+-58)&255) {
		C = f
		goto o
	}
	au = 49
	*B(p.Add(a, v(u(f))+1)) = b(au)
	av = *I(p.Add(a, u(l0)))
	C = av
o:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 9, 1))) = b(E)
	aw = *I(p.Add(a, v(u(l0))+12))
	F = aw | E
	*I(p.Add(a, v(u(l0))+12)) = F
	r = F
	goto e
b:
	return 0
d:
	k = k + -1
	l = l + 24
	goto k
f:
	n = n + -1
	o = o + 24
	goto m
l:
	ay = *I(p.Add(a, u(l0)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 9, 1))))
	g = az ^ 1
	goto a
}
func Fn39571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, g, E, F, G, H, J, e, K, L, N, h, O, P i
	var Q, R, S, T, j, k, U, s, t, V, W, X, Y, Z, aa, ab i
	var ac, w, ad, ae, af, ag, ah, l, n, ai, x, y, aj, ak, al, am i
	var an, o, ao, ap, aq, q, ar, as, at, z, au, r, av, aw, f i
	var ax, ay d
	A = m.G0
	c = A - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != E {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ay
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn30372(m, c, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if H < 1 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((K+-58)&255) {
		h = e
		goto i
	}
	L = 50
	*B(p.Add(a, u(e))) = b(L)
	N = *I(p.Add(a, u(l0)))
	h = N
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((O+-58)&255) {
		goto j
	}
	P = 49
	*B(p.Add(a, v(u(h))+3)) = b(P)
j:
	Q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Q | 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	S = *I(p.Add(a, v(u(l1))+28))
	T = base.I32_div_s(R-S, i(24))
	j = T
	k = 8
k:
	if j == 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(l1))+28))
	s = U + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == V {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	Y = Fn30373(m, t, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if -1 < Y {
		goto d
	}
	aa = *I(p.Add(a, u(l0)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 9, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l0))+12))
	w = ac | 2
	*I(p.Add(a, v(u(l0))+12)) = w
	r = w
e:
	if r != 3 {
		goto l
	}
	f = 0
	goto a
b:
	return 0
c:
	au = *I(p.Add(a, v(u(l0))+12))
	r = au
	goto e
h:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ae | 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ag = *I(p.Add(a, v(u(l1))+28))
	ah = base.I32_div_s(af-ag, i(24))
	l = ah
	n = 8
m:
	if l == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l1))+28))
	x = ai + n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == aj {
		goto f
	}
	ak = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, v(u(l0))+4))
	am = Fn30373(m, y, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((ao+-58)&255) {
		q = o
		goto n
	}
	ap = 50
	*B(p.Add(a, u(o))) = b(ap)
	aq = *I(p.Add(a, u(l0)))
	q = aq
n:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	if 246 < u((ar+-58)&255) {
		goto o
	}
	as = 49
	*B(p.Add(a, v(u(q))+3)) = b(as)
o:
	at = *I(p.Add(a, v(u(l0))+12))
	z = at | 1
	*I(p.Add(a, v(u(l0))+12)) = z
	r = z
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto m
l:
	av = *I(p.Add(a, u(l0)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 9, 1))))
	f = aw ^ 1
	goto a
}
func Fn39785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, c, X, Y, Z, aa, ab, A, e, o, C, q, ac, ad, r, ae i
	var af, ag, ah, x, s, ai, aj, f, E, ak, F, G, al, K, L, am i
	var N, an, ao, k, ap, aq, ar, as, t, at, au, g, av, aw, ax, ay i
	var az, aA, l, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var w, O, P, y, Q, R, aK j
	var S, T, aL, U, z, aM, V, n, aN, aO, aP d
	_, _, _ = aD, aG, aI
	W = m.G0
	c = W - 208
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	m.T0[Y].(func(*base.Module, i))(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if aa == ab {
		goto c
	}
	w = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = w
	*J(p.Add(a, v(u(c))+24)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = w
	*J(p.Add(a, v(u(c))+48)) = w
	A = 10841320
	*I(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, v(u(c))+40)) = A
	e = c + 16
	O = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = O
	P = 9218868437227405311
	*J(p.Add(a, v(u(e))+8)) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = O
	*J(p.Add(a, v(u(e))+16)) = P
	o = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	if o == C {
		goto d
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = T
	*D(p.Add(a, v(u(e))+40)) = T
	*D(p.Add(a, v(u(e))+32)) = S
	q = o + 24
f:
	if q == C {
		goto d
	}
	Fn30812(m, e, q)
	a = m.M
	q = q + 24
	goto f
b:
	return
c:
	m.G0 = c + 208
	return
g:
	aL = *D(p.Add(a, v(u(c))+24))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = base.F64_abs(U)
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	V = base.F64_mul(z, aM)
	if base.F64_lt(V, z) != 0 {
		goto h
	}
	n = V
i:
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(aL, n)
	aN = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aN, n)
	aO = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+48)) = base.F64_add(n, aO)
	aP = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(n, aP)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	ac = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(ac)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	Q = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Q
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = R
	*J(p.Add(a, v(u(c))+168)) = R
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = U
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	ad = *I(p.Add(a, v(u(l0))+4))
	r = ad
j:
	ae = *I(p.Add(a, v(u(l0))+8))
	if r == ae {
		goto k
	}
	Fn39776(m, r, c+64, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = r + 24
	goto j
d:
	goto g
h:
	n = z
	goto i
l:
	aI = Fn39775(m, c+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto c
a:
	aF = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn39775(m, c+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
k:
	Fn39767(m, c+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = c + 64
	s = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	ai = *I(p.Add(a, v(u(x))+16))
	aj = *I(p.Add(a, v(u(x))+12))
	f = aj
m:
	if f == ai {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if ak != 1 {
		goto o
	}
	F = 28
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+E*F)), 25, 1))) = b(G)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+al*F)), 25, 1))) = b(G)
p:
	f = f + 280
	goto m
n:
	N = c + 64
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	ao = *I(p.Add(a, v(u(N))+12))
	k = ao
q:
	if k == an {
		goto r
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if ap != 0 {
		goto s
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))) = b(aq)
s:
	k = k + 280
	goto q
o:
	K = 28
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+E*K)), 26, 1))) = b(L)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+am*K)), 26, 1))) = b(L)
	goto p
r:
	Fn39771(m, c+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn39772(m, c+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = c + 64
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	au = *I(p.Add(a, v(u(t))+32))
	g = au
t:
	if g != at {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	aw = *I(p.Add(a, v(u(t))+68))
	l = aw
v:
	if l != av {
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
		Fn31897(m, aB, aC)
		a = m.M
		l = l + 24
		goto v
	}
w:
	aD = Fn39774(m, c+64, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto l
u:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if ax != 0 {
		goto e
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if ay&1 != 0 {
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, az, aA)
	a = m.M
e:
	g = g + 28
	goto t
	goto w
}
func Fn39786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, c, X, Y, Z, aa, ab, A, e, o, C, q, ac, ad, r, ae i
	var af, ag, ah, x, s, ai, aj, f, E, ak, F, G, al, K, L, am i
	var N, an, ao, k, ap, aq, ar, as, t, at, au, g, av, aw, ax, ay i
	var az, aA, l, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var w, O, P, y, Q, R, aK j
	var S, T, aL, U, z, aM, V, n, aN, aO, aP d
	_, _, _ = aD, aG, aI
	W = m.G0
	c = W - 208
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	m.T0[Y].(func(*base.Module, i))(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if aa == ab {
		goto c
	}
	w = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = w
	*J(p.Add(a, v(u(c))+24)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = w
	*J(p.Add(a, v(u(c))+48)) = w
	A = 10841320
	*I(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, v(u(c))+40)) = A
	e = c + 16
	O = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = O
	P = 9218868437227405311
	*J(p.Add(a, v(u(e))+8)) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = O
	*J(p.Add(a, v(u(e))+16)) = P
	o = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	if o == C {
		goto d
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = T
	*D(p.Add(a, v(u(e))+40)) = T
	*D(p.Add(a, v(u(e))+32)) = S
	q = o + 24
f:
	if q == C {
		goto d
	}
	Fn30812(m, e, q)
	a = m.M
	q = q + 24
	goto f
b:
	return
c:
	m.G0 = c + 208
	return
g:
	aL = *D(p.Add(a, v(u(c))+24))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = base.F64_abs(U)
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	V = base.F64_mul(z, aM)
	if base.F64_lt(V, z) != 0 {
		goto h
	}
	n = V
i:
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(aL, n)
	aN = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aN, n)
	aO = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+48)) = base.F64_add(n, aO)
	aP = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(n, aP)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	ac = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(ac)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	Q = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Q
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = R
	*J(p.Add(a, v(u(c))+168)) = R
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = U
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	ad = *I(p.Add(a, v(u(l0))+4))
	r = ad
j:
	ae = *I(p.Add(a, v(u(l0))+8))
	if r == ae {
		goto k
	}
	Fn39776(m, r, c+64, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = r + 24
	goto j
d:
	goto g
h:
	n = z
	goto i
l:
	aI = Fn39775(m, c+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto c
a:
	aF = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn39775(m, c+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
k:
	Fn39767(m, c+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = c + 64
	s = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	ai = *I(p.Add(a, v(u(x))+16))
	aj = *I(p.Add(a, v(u(x))+12))
	f = aj
m:
	if f == ai {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if ak != 1 {
		goto o
	}
	F = 28
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+E*F)), 25, 1))) = b(G)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+al*F)), 25, 1))) = b(G)
p:
	f = f + 280
	goto m
n:
	N = c + 64
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	ao = *I(p.Add(a, v(u(N))+12))
	k = ao
q:
	if k == an {
		goto r
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if ap != 0 {
		goto s
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))) = b(aq)
s:
	k = k + 280
	goto q
o:
	K = 28
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+E*K)), 26, 1))) = b(L)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+am*K)), 26, 1))) = b(L)
	goto p
r:
	Fn39771(m, c+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn39772(m, c+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = c + 64
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	au = *I(p.Add(a, v(u(t))+32))
	g = au
t:
	if g != at {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	aw = *I(p.Add(a, v(u(t))+68))
	l = aw
v:
	if l != av {
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
		Fn31897(m, aB, aC)
		a = m.M
		l = l + 24
		goto v
	}
w:
	aD = Fn39774(m, c+64, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto l
u:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if ax != 0 {
		goto e
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if ay&1 != 0 {
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, az, aA)
	a = m.M
e:
	g = g + 28
	goto t
	goto w
}
func Fn40416(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var r, Q, R, S, T, U, s, V, W, e d
	var X, b, t, w, f, Y, Z, g, l, aa, ab, ac, n, ad, x, ae i
	var af, h, o, ag, k, y, ah, z, A, C, ai, E, aj, F, c, G i
	var H, K, L, ak, N, q, al, am, an, ao, ap, aq, ar i
	var O, as, at, P, au, av, aw j
	_, _, _ = ag, ao, aq
	r = d(0)
	X = m.G0
	b = X - 192
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == w {
		e = r
		goto b
	}
	f = t
f:
	if f == w {
		goto g
	}
	Y = Fn40884(m, f, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		f = f + 24
		goto f
	}
	e = r
b:
	m.G0 = b + 192
	return e
g:
	g = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, v(u(l0))+8))
	if g == l {
		goto c
	}
	if g+24 != l {
		goto c
	}
	Q = Fn40385(m, g, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		e = Q
		goto b
	}
a:
	return d(0)
c:
	Fn40440(m, b+80, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn40441(m, b+16, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = O
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+128)) = at
	n = Fn40885(m, b+152, g, l, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	P = 9221120237041090560
	*J(p.Add(a, v(u(b))+144)) = P
	*J(p.Add(a, v(u(b))+136)) = P
	*I(p.Add(a, v(u(b))+128)) = 10841392
	x = 1
h:
	ae = Fn40752(m, b+80, b+16)
	a = m.M
	if ae^1 == 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(b))+120))
	h = *I(p.Add(a, v(u(b))+80))
	o = *I(p.Add(a, v(u(b))+88))
	ag = base.B2i32(h == o)
	if h == o {
		goto i
	}
	k = h
j:
	*I(p.Add(a, v(u(b))+68)) = k
	if h == o {
		goto k
	}
	y = b + 80 | 4
l:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	z = 1
	*I(p.Add(a, v(u(b))+76)) = z
	if ah&z != 0 {
		goto m
	}
	A = 24
n:
	C = k + A
	*I(p.Add(a, v(u(b))+72)) = C
	Fn40886(m, n, b+68, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+72)) = C
	*I(p.Add(a, v(u(b))+68)) = k
	E = b + 68
	aj = m.G0
	F = 64
	c = aj - F
	m.G0 = c
	G = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = G
	*I(p.Add(a, v(u(c))+16)) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = S
	K = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = U
	L = 8
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l2+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = au
	av = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(c))) = av
	s = Fn40730(m, c, b+128, c+16, c+40)
	a = m.M
	m.G0 = c + F
	V = *D(p.Add(a, v(u(b))+8))
	if (x|base.F64_lt(s, V))&1 == 0 {
		goto o
	}
	*D(p.Add(a, v(u(b))+8)) = s
	ak = m.G0
	N = 16
	q = ak - N
	m.G0 = q
	al = Fn29441(m, b+8, b+184, q+15)
	a = m.M
	m.G0 = q + N
	if al != 0 {
		goto d
	}
o:
	Fn40751(m, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	x = 0
	goto h
d:
	aq = Fn40888(m, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	W = *D(p.Add(a, v(u(b))+8))
	e = W
	goto b
e:
	an = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn40888(m, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
i:
	k = af
	goto j
k:
	y = b + 124
	goto l
m:
	A = 0
	goto n
}
func Fn42336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ar, b, as, at, au, av, B, aw, ax, ay, az, aA, t, aB, w, N i
	var aC, aD, x, O, aE, C, aF, aG, aH, aI, aJ, y i
	var T, U, e, V, W, X, h, Y, f, Z, r, aa, ab, z, ac, P d
	var ad, ae, E, l, aK, aL, F, G, aM, aN, aO, aP, n, aQ, o, aR d
	var H, K, aS, aT, aU, aV, q, af, c, ag, ah, ai, k, aj, g, ak d
	var s, al, am, A, an, Q, ao, ap, L, aq d
	var aW, R, aX, S j
	_, _, _, _ = az, aA, aI, aJ
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = base.AtomicLoad32_8u(m, i(0), i(18373168))
	if as&1 != 0 {
		goto f
	}
	at = Fn8947(m, 18373168)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373160, 8))) = 4609753056924675352
	Fn8949(m, 18373168)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_lt(T, d(0)) != 0 {
		goto k
	}
	U = d(0.5686373742600607)
l:
	e = base.F64_mul(T, U)
	V = base.F64_abs(e)
	if base.F64_gt(V, d(1)) == 0 {
		goto m
	}
	if base.F64_gt(V, d(1.000001)) == 0 {
		goto n
	}
	B = Fn41819(m, b+16, -20)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729703
	*I(p.Add(a, v(u(b))+4)) = 578832
	*I(p.Add(a, u(b))) = 243981
	Fn41820(m, B, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto o
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aB = m.G0
	w = aB - 16
	m.G0 = w
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto q
	}
	if u(N) < 1044816030 {
		n = d(1)
		goto b
	}
	aL = Fn11982(m, l, d(0))
	a = m.M
	n = aL
b:
	m.G0 = w + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(aK, d(1.1764705882352942)), n)
	aQ = *D(p.Add(a, u(l3)))
	o = base.F64_add(l, l)
	aD = m.G0
	x = aD - 16
	m.G0 = x
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto r
	}
	if u(O) < 1045430272 {
		q = o
		goto c
	}
	aR = Fn11985(m, o, d(0), 0)
	a = m.M
	q = aR
c:
	m.G0 = x + 16
	if base.F64_lt(aQ, d(0)) != 0 {
		goto s
	}
	af = d(0.3736990601468637)
t:
	c = base.F64_mul(base.F64_add(o, q), af)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	ag = base.F64_abs(c)
	if base.F64_gt(ag, d(1)) == 0 {
		goto u
	}
	if base.F64_gt(ag, d(1.000001)) == 0 {
		goto v
	}
	C = Fn41819(m, b+16, -20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729716
	*I(p.Add(a, v(u(b))+4)) = 578832
	*I(p.Add(a, u(b))) = 243981
	Fn41820(m, C, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto w
	}
	goto p
m:
	R = base.I64_reinterpret_f64(e)
	t = base.I32_wrap_i64(j(v(R)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto x
	}
	if t+-1072693248|base.I32_wrap_i64(R) != 0 {
		goto y
	}
	E = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	l = E
	goto g
k:
	U = d(0.5179951515653813)
	goto l
n:
	W = *D(p.Add(a, base.MemoryEA(m, 0, 18373160, 8)))
	if base.F64_gt(e, d(0)) != 0 {
		goto z
	}
	X = base.F64_neg(W)
A:
	l = X
	goto g
o:
	ay = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 10891920
	az = Fn8971(m, B+8)
	a = m.M
	aA = Fn8959(m, B)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
z:
	X = W
	goto A
x:
	if 1071644671 < u(t) {
		goto B
	}
	if u(t+-1048576) < 1044381696 {
		ae = e
		goto h
	}
	h = base.F64_mul(e, e)
	E = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto d
y:
	E = base.F64_div(d(0), base.F64_sub(e, e))
	goto d
h:
	E = ae
	goto d
B:
	Y = d(1)
	f = base.F64_mul(base.F64_sub(Y, base.F64_abs(e)), d(0.5))
	Z = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Y))
	r = base.F64_sqrt(f)
	if u(t) < 1072640819 {
		goto C
	}
	aa = base.F64_add(base.F64_mul(r, Z), r)
	P = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aa, aa), d(-6.123233995736766e-17)))
D:
	if R < 0 {
		goto E
	}
	ad = P
F:
	ae = ad
	goto h
C:
	ab = d(0.7853981633974483)
	z = base.F64_reinterpret_i64(base.I64_reinterpret_f64(r) & -4294967296)
	ac = base.F64_div(base.F64_sub(f, base.F64_mul(z, z)), base.F64_add(r, z))
	P = base.F64_add(base.F64_sub(base.F64_sub(ab, base.F64_add(z, z)), base.F64_sub(base.F64_mul(base.F64_add(r, r), Z), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ac, ac)))), ab)
	goto D
E:
	ad = base.F64_neg(P)
	goto F
q:
	if !(u(N) < 2146435072) {
		n = base.F64_sub(l, l)
		goto b
	}
	aC = Fn11984(m, l, w)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	G = *D(p.Add(a, u(w)))
	switch aC & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aM = Fn11982(m, G, F)
	a = m.M
	n = aM
	goto b
I:
	aP = Fn11985(m, G, F, 1)
	a = m.M
	n = aP
	goto b
H:
	aO = Fn11982(m, G, F)
	a = m.M
	n = base.F64_neg(aO)
	goto b
G:
	aN = Fn11985(m, G, F, 1)
	a = m.M
	n = base.F64_neg(aN)
	goto b
r:
	if !(u(O) < 2146435072) {
		q = base.F64_sub(o, o)
		goto c
	}
	aE = Fn11984(m, o, x)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	K = *D(p.Add(a, u(x)))
	switch aE & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	aS = Fn11985(m, K, H, 1)
	a = m.M
	q = aS
	goto c
L:
	aV = Fn11982(m, K, H)
	a = m.M
	q = base.F64_neg(aV)
	goto c
K:
	aU = Fn11985(m, K, H, 1)
	a = m.M
	q = base.F64_neg(aU)
	goto c
J:
	aT = Fn11982(m, K, H)
	a = m.M
	q = aT
	goto c
s:
	af = d(0.4102345310814193)
	goto t
i:
	*D(p.Add(a, u(l5))) = aq
	m.G0 = b + 32
	return
u:
	S = base.I64_reinterpret_f64(c)
	y = base.I32_wrap_i64(j(v(S)>>32)) & 2147483647
	if u(y) < 1072693248 {
		goto M
	}
	if y+-1072693248|base.I32_wrap_i64(S) != 0 {
		goto N
	}
	L = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	aq = L
	goto i
v:
	ah = *D(p.Add(a, base.MemoryEA(m, 0, 18373160, 8)))
	if base.F64_gt(c, d(0)) != 0 {
		goto O
	}
	ai = base.F64_neg(ah)
P:
	aq = ai
	goto i
w:
	aH = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 10891920
	aI = Fn8971(m, C+8)
	a = m.M
	aJ = Fn8959(m, C)
	a = m.M
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
O:
	ai = ah
	goto P
M:
	if 1071644671 < u(y) {
		goto Q
	}
	if u(y+-1048576) < 1044381696 {
		ap = c
		goto j
	}
	k = base.F64_mul(c, c)
	L = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto e
N:
	L = base.F64_div(d(0), base.F64_sub(c, c))
	goto e
j:
	L = ap
	goto e
Q:
	aj = d(1)
	g = base.F64_mul(base.F64_sub(aj, base.F64_abs(c)), d(0.5))
	ak = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aj))
	s = base.F64_sqrt(g)
	if u(y) < 1072640819 {
		goto R
	}
	al = base.F64_add(base.F64_mul(s, ak), s)
	Q = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(al, al), d(-6.123233995736766e-17)))
S:
	if S < 0 {
		goto T
	}
	ao = Q
U:
	ap = ao
	goto j
R:
	am = d(0.7853981633974483)
	A = base.F64_reinterpret_i64(base.I64_reinterpret_f64(s) & -4294967296)
	an = base.F64_div(base.F64_sub(g, base.F64_mul(A, A)), base.F64_add(s, A))
	Q = base.F64_add(base.F64_sub(base.F64_sub(am, base.F64_add(A, A)), base.F64_sub(base.F64_mul(base.F64_add(s, s), ak), base.F64_sub(d(6.123233995736766e-17), base.F64_add(an, an)))), am)
	goto S
T:
	ao = base.F64_neg(Q)
	goto U
}
func Fn43004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, c, e, J, h, z, K, L, r, j, b, A, N, O, s i
	var t, w, x, k, B, P, l, n, y, d, o, Q, g, q, R, S i
	var T, U, V, C, D, W, X, E, Y, Z, aa i
	var ab f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ab = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(J), ab)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	z = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	r = z
l:
	if u(r) < u(c) {
		goto m
	}
	j = r
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	A = Fn52206(m, b<<2, 1040)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if A == 0 {
		goto q
	}
	O = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	Fn9058(m, O)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = b
	s = *I(p.Add(a, u(l0)))
	t = b
	w = s
r:
	if t != 0 {
		goto s
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	B = base.I32_popcnt(b)
	if 1 < u(B) {
		goto t
	}
	l = k & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(s+l<<2)), 0, 4))) = l0 + 12
	n = x
	y = l
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if d == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(B) {
		goto u
	}
	g = o & (b + -1)
g:
	if g == y {
		C = y
		goto v
	}
	q = s + g<<2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if R != 0 {
		goto w
	}
	*I(p.Add(a, u(q))) = n
	C = g
v:
	n = d
	y = C
	goto f
h:
	G = Fn7927(m, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = G
		goto c
	}
a:
	return
b:
	return
o:
	aa = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = 0
	Fn9058(m, aa)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	K = Fn7927(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = K
	goto l
j:
	z = h
	goto k
m:
	j = c
	goto n
p:
	E = Fn9036(m, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9706628
	Fn9040(m, E, 9706744, 3542)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = Fn9036(m, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9706628
	Fn9040(m, D, 9706744, 3542)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	t = t + -1
	w = w + 4
	goto r
t:
	if u(k) < u(b) {
		l = k
		goto e
	}
	P = base.I32_rem_u_s(k, b)
	l = P
	goto e
u:
	if u(o) < u(b) {
		g = o
		goto g
	}
	Q = base.I32_rem_u_s(o, b)
	g = Q
	goto g
w:
	S = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(n))) = S
	T = *I(p.Add(a, u(q)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(d))) = U
	V = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = d
	goto f
}
func Fn44356(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var w, d, x, y, z, A i
	var e, f, B, g, h, k, C, D, l, n, o, q, b, r, s, t j
	var c j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if w != 42 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	e = 0
d:
	d = base.I32_wrap_i64(e+l1) + 19
	f = base.I64_extend_i32_u(d)
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = f
	x = Fn52623(m, 0, l0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	B = *J(p.Add(a, v(u(l0))+152))
	g = base.I64_extend_i32_u(x + d)
	if B != g {
		f = g
		goto e
	}
g:
	return
b:
	if l2 != 0 {
		goto h
	}
	h = 0
i:
	if l2 != 0 {
		goto j
	}
	k = 0
k:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	if C == D {
		goto l
	}
	l = 14
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if z == A {
		goto n
	}
	n = 8
o:
	o = l1 + h + k + l + n
	q = o + 62
	if v(q) < 251 {
		c = q
		goto a
	}
	b = o + 61
	r = b + 3
	if v(r) < 65536 {
		c = r
		goto a
	}
	s = b + 4
	if 16777215 < v(s) {
		goto p
	}
	t = s
q:
	c = t
a:
	*J(p.Add(a, v(u(l0))+152)) = c
	goto g
c:
	e = base.I64_extend_i32_u(l3<<2 + 4)
	goto d
f:
	return
h:
	h = 4
	goto i
j:
	k = base.I64_extend_i32_s(l3 << 2)
	goto k
l:
	l = 7
	goto m
n:
	n = 4
	goto o
p:
	t = b + 9
	goto q
}
func Fn45354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, w, R, g, x, y, S, z, A, T, U, V, B, C i
	var W, h, D, E, F, d, X, Y, k, c, G, H, Z, f, K, L i
	var aa, N, O, ab, ac, ad, ae, e, l, af, P, Q, n, ag, o, ah i
	var ai i
	var aj, q, ak, al, am, r, an, ao j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(b) {
		goto c
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aj
	t = 8
	w = l1 + t
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = R
	q = 0
	*J(p.Add(a, u(l1))) = q
	g = 0
	*I(p.Add(a, u(w))) = g
	x = 20
	y = l1 + x
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 4))) = S
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = ak
	*J(p.Add(a, v(u(l1))+12)) = q
	*I(p.Add(a, u(y))) = g
	z = 32
	A = l1 + z
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = T
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = al
	*J(p.Add(a, v(u(l1))+24)) = q
	*I(p.Add(a, u(A))) = g
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = V
	o = b + 44
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	Fn9770(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn45371(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *I(p.Add(a, u(l0)))
	C = b - B
	W = base.I32_div_s(C, i(44))
	h = W + 1
	if 97612894 <= u(h) {
		goto e
	}
	D = base.I32_div_s(s-B, i(44))
	E = D << 1
	if u(h) < u(E) {
		goto f
	}
	F = h
g:
	if u(D) < 48806446 {
		goto h
	}
	d = 97612893
i:
	if d == 0 {
		k = 0
		goto j
	}
	if 97612894 <= u(d) {
		goto d
	}
	X = Fn9012(m, d*44)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
j:
	c = k + C
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = am
	r = 0
	*J(p.Add(a, u(l1))) = r
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, v(u(l1))+12)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ao
	*J(p.Add(a, v(u(l1))+24)) = r
	G = 8
	H = l1 + G
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 4))) = Z
	f = 0
	*I(p.Add(a, u(H))) = f
	K = 20
	L = l1 + K
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(L))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4))) = aa
	N = 32
	O = l1 + N
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 4))) = ab
	*I(p.Add(a, u(O))) = f
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = ad
	ae = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	l = ae - e
	af = base.I32_div_s(l, i(-44))
	P = c + af*44
	if l == f {
		goto k
	}
	base.MemoryCopy(m, P, e, l)
k:
	Q = 44
	n = c + Q
	*I(p.Add(a, v(u(l0))+4)) = n
	*I(p.Add(a, u(l0))) = P
	ag = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = k + d*Q
	if e == 0 {
		o = n
		goto b
	}
	Fn9018(m, e, ag-e)
	a = m.M
	o = n
	goto b
f:
	F = E
	goto g
h:
	d = F
	goto i
a:
	return
}
func Fn45954(m *base.Module, l0 int32, l1 int32) int32 {
	var l u
	a := m.M
	var N, c, O, P, Q, R, S, w, T, x, V, W, X, Y, Z, aa i
	var ab, ac, y, g, d, ad, z, n, A, o, ae, af, ag, ah, ai, C i
	var aj, D, ak, al, am, an, E, ao, F, ap, q, aq, G, ar, as, at i
	var au, H, J, h, e, av, K, r, L, s, aw, ax, ay, az, aA, aB i
	var aC, t, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, f i
	var aU, aV, aW j
	_, _, _, _, _, _, _, _, _, _, _ = T, X, af, aj, am, ax, aD, aH, aN, aQ, aS
	N = m.G0
	c = N - 16
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 33 {
		goto f
	}
	S = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	T = Fn9563(m, w+4, S)
	a = m.M
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	X = Fn44920(m, V, W+168)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+104))
	aa = Fn44930(m, l0+8, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto g
	}
	ac = 0
	y = *I(p.Add(a, k[17]))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(ac)
	g = y + 4
h:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	z = 0
	n = d & 2147483647
	if n == 1 {
		goto i
	}
	A = d + -1
j:
	if n == 2147483647 {
		goto k
	}
	o = A
l:
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != ae {
		goto h
	}
	if o != 0 {
		goto c
	}
	if ad != 0 {
		goto m
	}
	if -1 < d {
		goto c
	}
m:
	af = Fn9368(m, g, n)
	a = m.M
c:
	ag = Fn45955(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		f = x
		goto b
	}
	ai = 0
	C = *I(p.Add(a, k[17]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = C
	aj = Fn9559(m, C+4, ai)
	a = m.M
	D = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = D
	Fn45951(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto n
	}
	aS = Fn20357(m, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = D
b:
	m.G0 = c + 16
	return f
f:
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 64, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		f = 0
		goto b
	}
	aC = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = t
	aD = Fn9563(m, t+4, aC)
	a = m.M
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aE)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	aH = Fn44920(m, aF, aG+168)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(l0))+104))
	aK = Fn44930(m, l0+8, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if aK == 0 {
		goto o
	}
	aP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(aP)
o:
	aQ = Fn20357(m, c+8)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		f = 0
		goto b
	}
a:
	return 0
g:
	E = l1 + -224
	ao = *I(p.Add(a, v(u(l0))+104))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if -1 < F {
		G = F
		goto p
	}
	ap = *I(p.Add(a, k[18]))
	q = Fn44950(m, ap, l1+200)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4))) = q
	*I(p.Add(a, v(u(l1))+144)) = q
	G = q
p:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	aV = m.T0[as].(func(*base.Module, i) j)(m, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn43718(m, ao, G, aV)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 0
	J = *I(p.Add(a, k[17]))
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(H)
	h = J + 4
q:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	K = 0
	r = e & 2147483647
	if r == 1 {
		goto r
	}
	L = e + -1
s:
	if r == 2147483647 {
		goto t
	}
	s = L
u:
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(s)))
	if e != aw {
		goto q
	}
	if s != 0 {
		goto e
	}
	if av != 0 {
		goto v
	}
	if -1 < e {
		goto e
	}
v:
	ax = Fn9368(m, h, r)
	a = m.M
e:
	f = H
	goto b
i:
	A = z
	goto j
k:
	o = z
	goto l
n:
	al = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn20357(m, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
r:
	L = K
	goto s
t:
	s = K
	goto u
d:
	aM = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = Fn20357(m, c+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
}
func Fn46290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, T, U, A, k, V, W, B, X, Y, Z, aa, ab i
	var ac, ad, C, ae, D, E, F, l, b, n, o, q, r, s, G, t i
	var af, ag, H, w, ah, ai, J, aj, ak, c, d, x, al, y, am, an i
	var K, z, ao, ap, L, N, aq, ar, O, P, Q, R, S, e i
	f = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		e = f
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
	C = l0 + 8
	Fn46289(m, l0, l0+4, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = l0 + 12
	if D == l1 {
		e = f
		goto b
	}
	E = 0
	l = C
	n = D
	q = E
	s = E
	F = l
	b = n
	o = q
	r = s
i:
	G = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t == G {
		H = G
		goto j
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+-164)), 0, 4)))
	H = t + ag
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if w != 0 {
		goto k
	}
	J = 0
l:
	aj = Fn46286(m, H, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		Q = r
		goto c
	}
	c = *I(p.Add(a, u(b)))
	d = o
m:
	x = l0 + d
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 4))) = al
	if d != -8 {
		goto n
	}
	O = l0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = c
	P = r + 1
	if P != 8 {
		Q = P
		goto c
	}
	return base.B2i32(b+4 == l1)
b:
	return e
h:
	Fn46288(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return 1
g:
	Fn46287(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 1
f:
	Fn46289(m, l0, l0+4, l1+-4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 1
e:
	g = 0
	h = l1 + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == g {
		A = g
		goto p
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-164)), 0, 4)))
	A = j + U
p:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 0 {
		B = g
		goto q
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+-164)), 0, 4)))
	B = k + W
q:
	X = Fn46286(m, A, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = f
		goto b
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l0))) = aa
	*I(p.Add(a, u(h))) = Z
	return 1
a:
	return 0
r:
	e = 1
	goto b
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-164)), 0, 4)))
	J = w + ai
	goto l
c:
	R = 4
	S = b + R
	if S != l1 {
		l = b
		n = S
		q = o + R
		s = Q
		F = l
		b = n
		o = q
		r = s
		goto i
	}
	goto r
d:
	O = l0 + N + 12
	goto o
n:
	y = 0
	if c == y {
		K = y
		goto s
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-164)), 0, 4)))
	K = c + an
s:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+4)), 0, 4)))
	if z == 0 {
		L = y
		goto t
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-164)), 0, 4)))
	L = z + ap
t:
	N = d + -4
	aq = Fn46286(m, K, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		d = N
		goto m
	}
	goto d
	goto d
}
func Fn49011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, c, o, k, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, K, L, N, O, l, P, Q, R, T, U, V, W, g i
	var e, X, d j
	_, _ = q, O
	f = 0
	n = m.G0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = -1
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = e
	*I(p.Add(a, v(u(l0))+48)) = c
	*I(p.Add(a, v(u(l0))+41)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = 4
	*I(p.Add(a, v(u(l0))+32)) = 11063908
	*I(p.Add(a, u(l0))) = 11063464
	o = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(o)
	*J(p.Add(a, v(u(l0))+72)) = 4294967296
	*B(p.Add(a, v(u(l0))+68)) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 4))) = f
	k = l0 + 100
	base.MemoryFill(m, k, i(0), i(72))
	q = Fn49010(m, l0+172)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		s = i(m.ExcTag)
		X = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
		if -1 < t {
		} else {
			w = *I(p.Add(a, v(u(l0))+160))
			Fn9058(m, w)
			a = m.M
		}
		x = i(*S(p.Add(a, v(u(l0))+159)))
		if -1 < x {
		} else {
			y = *I(p.Add(a, v(u(l0))+148))
			Fn9058(m, y)
			a = m.M
		}
		z = i(*S(p.Add(a, v(u(l0))+147)))
		if -1 < z {
		} else {
			A = *I(p.Add(a, v(u(l0))+136))
			Fn9058(m, A)
			a = m.M
		}
		C = i(*S(p.Add(a, v(u(l0))+135)))
		if -1 < C {
		} else {
			D = *I(p.Add(a, v(u(l0))+124))
			Fn9058(m, D)
			a = m.M
		}
		E = i(*S(p.Add(a, v(u(l0))+123)))
		if -1 < E {
		} else {
			F = *I(p.Add(a, v(u(l0))+112))
			Fn9058(m, F)
			a = m.M
		}
		G = i(*S(p.Add(a, v(u(l0))+111)))
		if -1 < G {
		} else {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			Fn9058(m, K)
			a = m.M
		}
		L = i(*S(p.Add(a, v(u(l0))+95)))
		if -1 < L {
		} else {
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 4)))
			Fn9058(m, N)
			a = m.M
		}
		O = 11064260
		l = *I(p.Add(a, base.MemoryEA(m, 11064260, 0, 4)))
		*I(p.Add(a, u(l0))) = l
		P = *I(p.Add(a, base.MemoryEA(m, v(u(l+-24)), 0, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, 11064260, 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 4))) = Q
		R = *I(p.Add(a, u(l0)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-20)), 0, 4)))
		U = *I(p.Add(a, base.MemoryEA(m, 11064260, 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 4))) = U
		V = i(*S(p.Add(a, v(u(l0))+27)))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(l0))+16))
			Fn9058(m, W)
			a = m.M
		}
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(X)
			m.ExcPending = 1
		}
		return 0
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 8))) = d
	*I(p.Add(a, v(u(l0))+204)) = 11021644
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = l1
	*I(p.Add(a, v(u(l0))+208)) = l0 + 212
	*I(p.Add(a, v(u(l0))+220)) = l0 + 224
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+256)), 0, 4))) = 0
	base.MemoryFill(m, l0+264, i(0), i(36))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 1))) = b(g)
	*B(p.Add(a, v(u(l0))+320)) = b(g)
	*I(p.Add(a, v(u(l0))+316)) = 1
	*B(p.Add(a, v(u(l0))+312)) = b(g)
	*J(p.Add(a, v(u(l0))+304)) = -1
	return l0
}
func Fn50127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, z, aa, ab, ac, A, ad, o, B, h, C, ae, D, c, E, af i
	var q, r, ag, F, ah, ai, aj, d, ak, G, al, am, H, an, ao, ap i
	var K, aq, s, L, k, N, ar, O, e, P, as, t, at, Q, au, av i
	var aw, f, ax, ay, az, R, aA, aB, aC, S, aD, w, T, l, U, aE i
	var V, g, W, aF, x, aG, X, aH, aI, Y, aJ, aK, aL, Z, aM, aN i
	var aO, aP, aQ, aR, b, aS, aT, aU, y i
	var aV, aW, aX, aY j
	n = l1 + 12
	z = Fn48542(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	A = m.T0[ac].(func(*base.Module, i) i)(m, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = l1 + 16
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if B == 0 {
		goto b
	}
	h = B
	C = o
f:
	ae = Fn25398(m, h+16, A)
	a = m.M
	D = base.I32_extend8_s(ae)
	if D < 0 {
		goto g
	}
	c = h
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		h = E
		C = c
		goto f
	}
	if c == o {
		goto b
	}
	af = Fn25398(m, A, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(af) {
		q = c
		goto i
	}
b:
	q = o
i:
	r = l1 + 16
	if q != r {
		goto j
	}
	F = 0
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 60, 4)))
	aV = m.T0[ai].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = Fn9013(m, 24, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aV
	*J(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, u(d))) = 11027352
l:
	G = 1
	al = Fn46164(m, l0+172, l1, F, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		y = G
		goto c
	}
	H = Fn48450(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	K = m.T0[ap].(func(*base.Module, i) i)(m, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = l1 + 16
	L = *I(p.Add(a, v(u(n))+4))
	if L == 0 {
		goto d
	}
	k = L
	N = s
m:
	ar = Fn25398(m, k+16, K)
	a = m.M
	O = base.I32_extend8_s(ar)
	if O < 0 {
		goto n
	}
	e = k
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(O)>>29)&4)), 0, 4)))
	if P != 0 {
		k = P
		N = e
		goto m
	}
	if e == s {
		goto d
	}
	as = Fn25398(m, K, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(as) {
		t = e
		goto p
	}
d:
	t = s
p:
	if t != r {
		goto q
	}
	Q = 0
r:
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 60, 4)))
	aW = m.T0[av].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn9013(m, 24, 9685386)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aW
	*J(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(f))) = 11027352
s:
	ay = Fn46163(m, l0+196, l1, Q, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		y = G
		goto c
	}
	R = Fn48523(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	S = m.T0[aC].(func(*base.Module, i) i)(m, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = l1 + 16
	T = *I(p.Add(a, v(u(n))+4))
	if T == 0 {
		goto e
	}
	l = T
	U = w
t:
	aE = Fn25398(m, l+16, S)
	a = m.M
	V = base.I32_extend8_s(aE)
	if V < 0 {
		goto u
	}
	g = l
v:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(V)>>29)&4)), 0, 4)))
	if W != 0 {
		l = W
		U = g
		goto t
	}
	if g == w {
		goto e
	}
	aF = Fn25398(m, S, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(aF) {
		x = g
		goto w
	}
e:
	x = w
w:
	if x != r {
		goto x
	}
	X = 0
y:
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 96, 4)))
	Y = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+-48)), 0, 4)))
	Z = Y + aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aX = m.T0[aN].(func(*base.Module, i) j)(m, Z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, u(l0)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 60, 4)))
	aY = m.T0[aQ].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = Fn9013(m, 40, 9685386)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if b == 0 {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aY
	*I(p.Add(a, v(u(b))+24)) = 2
	*J(p.Add(a, v(u(b))+16)) = aX
	*J(p.Add(a, v(u(b))+4)) = 4294967298
	*I(p.Add(a, u(b))) = 11028052
z:
	aT = Fn46162(m, l0+220, l1, X, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = aT
c:
	return y
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	F = ag
	goto k
a:
	return 0
g:
	c = C
	goto h
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	Q = at
	goto r
n:
	e = N
	goto o
x:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	X = aG
	goto y
u:
	g = U
	goto v
}
func Fn51276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, s, ae, af, ag i
	var ah, k, ai, t, w, b, x, aj, ak, y, al, am, z, an, ao, ap i
	var A, g, aq, C, D, E, ar, as, at, F, au, av, G, aw, l, H i
	var h, K, ax, L, e, N, ay, n, az, O, aA, aB, aC, f, aD, aE i
	var aF, o, P, q, r, aG, aH, aI, Q, aJ, R, S, aK, aL, aM, c i
	var aN, aO j
	_, _ = T, aq
	T = 0
	U = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17818900, 17818901))))
	V = *I(p.Add(a, base.MemoryEA32(m, 0, 18385916, 18385920)))
	d = 1
	W = Fn46138(m, l0+92, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		c = d
		goto b
	}
	Y = Fn46142(m, l0+292, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		c = d
		goto b
	}
	aa = Fn46140(m, l0+316, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = d
		goto b
	}
	ac = Fn46146(m, l0+352, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		c = d
		goto b
	}
	s = l0 + 388
	ae = *I(p.Add(a, base.MemoryEA32(m, u(l0), 400, 404)))
	af = *I(p.Add(a, base.MemoryEA32(m, u(l0), 404, 408)))
	if ae != af {
		goto c
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA32(m, u(ag), 412, 416)))
	k = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA32(m, u(k), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA32(m, u(k), 4, 8)))
	if t == w {
		goto d
	}
	b = t
f:
	x = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA32(m, u(aj+-164), 0, 4)))
	y = x + ak
	al = *I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA32(m, u(al+-48), 0, 4)))
	z = y + am
	an = *I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA32(m, u(an), 12, 16)))
	aN = m.T0[ao].(func(*base.Module, i) j)(m, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if aN != -1 {
		goto c
	}
	A = b + 4
	g = *I(p.Add(a, v(u(k))+4))
	aq = base.B2i32(b == g)
	if b == g {
		goto g
	}
	C = A
h:
	if b == g {
		goto i
	}
	D = A
j:
	if D != w {
		b = C
		goto f
	}
d:
	S = Fn46152(m, s, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if (U^-1)&base.B2i32(u(V) < 80016)|S != 0 {
		c = S
		goto b
	}
	aL = Fn46153(m, l0+412, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = aL
b:
	return c
a:
	return 0
c:
	E = Fn46598(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA32(m, u(as+-60), 0, 4)))
	F = E + at
	au = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA32(m, u(au), 0, 4)))
	G = m.T0[av].(func(*base.Module, i) i)(m, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = l1 + 16
	H = *I(p.Add(a, base.MemoryEA32(m, u(l1+12), 4, 8)))
	if H == 0 {
		goto e
	}
	h = H
	K = l
k:
	ax = Fn25398(m, h+16, G)
	a = m.M
	L = base.I32_extend8_s(ax)
	if L < 0 {
		goto l
	}
	e = h
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		h = N
		K = e
		goto k
	}
	if e == l {
		goto e
	}
	ay = Fn25398(m, G, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ay) {
		n = e
		goto n
	}
e:
	n = l
n:
	if n != l1+16 {
		goto o
	}
	O = 0
p:
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA32(m, u(aA), 60, 64)))
	aO = m.T0[aB].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = Fn9013(m, 24, 9685386)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA32(m, u(f), 16, 24))) = aO
	*J(p.Add(a, v(u(f))+4)) = 17179869186
	*I(p.Add(a, u(f))) = 11027352
q:
	aE = Fn46168(m, s, l1, O, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+400))
	P = *I(p.Add(a, v(u(l0))+404))
	if o == P {
		R = o
		goto r
	}
	q = o
s:
	r = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	if r == 0 {
		goto t
	}
	aG = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA32(m, u(aG), 8, 12)))
	m.T0[aH].(func(*base.Module, i))(m, r)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
t:
	Q = q + 4
	if Q != P {
		q = Q
		goto s
	}
	aJ = *I(p.Add(a, v(u(l0))+400))
	R = aJ
r:
	*I(p.Add(a, v(u(l0))+404)) = R
	goto d
g:
	C = b
	goto h
i:
	D = g
	goto j
o:
	az = *I(p.Add(a, base.MemoryEA32(m, u(n), 28, 32)))
	O = az
	goto p
l:
	e = K
	goto m
}
func Fn52394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, c, N, g, O, t, P, Q, R, T, w, l, x, y, U, z i
	var V, f, W, X, e, Y, n, o, A, C, D, E, F, G, h, Z i
	var H, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, k, al, am i
	var an, ao, ap, aq, ar, q, as, at, au, av, aw, ax, r i
	var ay, s, K, az j
	L = m.G0
	c = L - 16
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	g = *I(p.Add(a, u(l4)))
	if N-g < 12 {
		r = 1
		goto d
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if O < 0 {
		goto f
	}
	t = 8
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))) = P
	ay = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ay
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if l < 0 {
		goto h
	}
	x = l
i:
	if x != 4 {
		e = 0
		goto e
	}
	y = 0
	U = *I(p.Add(a, u(c)))
	if l < y {
		goto j
	}
	z = c
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if V != 1717857128 {
		e = y
		goto e
	}
	f = Fn9012(m, 36)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		k = 0
		goto b
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = s
	*I(p.Add(a, u(f))) = 11143904
	X = 0
	*B(p.Add(a, v(u(f))+8)) = b(X)
	*I(p.Add(a, v(u(f))+4)) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 8))) = s
	e = f
e:
	if -1 < l {
		d = e
		goto c
	}
	if w != 11 {
		d = e
		goto c
	}
	Y = *I(p.Add(a, u(c)))
	n = Y
	o = 519727
	A = 11
l:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if C != D {
		goto m
	}
	E = 1
	F = A + -1
	if F != 0 {
		n = n + E
		o = o + E
		A = F
		goto l
	}
	G = 0
n:
	if G != 0 {
		d = e
		goto c
	}
	h = Fn9012(m, 28)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		k = e
		goto b
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8))) = K
	*I(p.Add(a, u(h))) = 11143928
	H = 0
	*B(p.Add(a, v(u(h))+8)) = b(H)
	*I(p.Add(a, v(u(h))+4)) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 8))) = K
	if e == H {
		goto o
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	d = h
c:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		k = d
		goto b
	}
	if af != 0 {
		q = 1
		goto p
	}
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, i, i) i)(m, d, l0, l1, l2, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		k = d
		goto b
	}
	q = aj
p:
	as = *I(p.Add(a, u(d)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	m.T0[at].(func(*base.Module, i))(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < av {
		r = q
		goto d
	}
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
	r = q
d:
	m.G0 = c + 16
	return r
f:
	Q = *I(p.Add(a, u(g)))
	R = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, c, Q, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto g
	}
a:
	return 0
b:
	al = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if k == 0 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	m.T0[an].(func(*base.Module, i))(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ap {
		goto r
	}
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
h:
	x = w
	goto i
j:
	z = U
	goto k
m:
	G = C - D
	goto n
	goto a
}
func Fn52590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, k, c, D, E, F, r, G, d, H, s, K, l, L, t, n i
	var w, o, q, h, e i
	var N, f, g, x, y, z, A j
	C = m.G0
	k = C - 16
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l1
	c = Fn52576(m, l0, k+12, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11144880
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))))
	if E != 1 {
		goto d
	}
	F = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, v(u(c))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	N = j(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 37, 1))))
	f = base.I64_extend_i32_s(F-r) + N
	g = *J(p.Add(a, v(u(c))+24))
	if v(f) < v(g) {
		goto e
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	e = 0
a:
	*B(p.Add(a, v(u(c))+82)) = b(e)
d:
	m.G0 = k + 16
	return c
c:
	return 0
e:
	d = r + base.I32_wrap_i64(f)
	*I(p.Add(a, v(u(c))+12)) = d
	H = *I(p.Add(a, v(u(c))+32))
	if H != 0 {
		e = 0
		goto a
	}
	if g == base.I64_extend32_s(f) {
		s = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 1))) = b(s)
		*I(p.Add(a, v(u(c))+32)) = 163899
		e = s
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*I(p.Add(a, v(u(c))+12)) = d + 1
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 1))) = b(base.B2i32(K != l))
	x = 32
	y = f << (uint(x) % 64)
	if !(3 < v(g-(y+4294967296)>>(uint(x)%64))) {
		*I(p.Add(a, v(u(c))+92)) = 0
		*I(p.Add(a, v(u(c))+32)) = 163899
		e = l
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	*I(p.Add(a, v(u(c))+92)) = L
	*I(p.Add(a, v(u(c))+12)) = d + 5
	if !(3 < v(g-(y+21474836480)>>32)) {
		t = 0
		*I(p.Add(a, v(u(c))+96)) = t
		*I(p.Add(a, v(u(c))+32)) = 163899
		e = t
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 4)))
	*I(p.Add(a, v(u(c))+96)) = n
	*I(p.Add(a, v(u(c))+12)) = d + 9
	z = 32
	if !(3 < v(g-(f<<(uint(z)%64)+38654705664)>>(uint(z)%64))) {
		w = 0
		*I(p.Add(a, v(u(c))+100)) = w
		*I(p.Add(a, v(u(c))+32)) = 163899
		e = w
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 4)))
	*I(p.Add(a, v(u(c))+100)) = o
	q = d + 13
	*I(p.Add(a, v(u(c))+12)) = q
	if 64 < u(o) {
		goto b
	}
	if 64 < u(n) {
		goto b
	}
	h = o + n
	if 128 < h {
		goto b
	}
	A = 32
	if v(base.I64_extend_i32_u(h)) <= v(g-(f<<(uint(A)%64)+55834574848)>>(uint(A)%64)) {
		goto f
	}
	*I(p.Add(a, v(u(c))+32)) = 163899
	e = l
	goto a
b:
	*I(p.Add(a, v(u(c))+32)) = 388007
	e = l
	goto a
f:
	if h == 0 {
		goto g
	}
	base.MemoryCopy(m, c+104, q, h)
g:
	*I(p.Add(a, v(u(c))+12)) = q + h
	e = 1
	goto a
}
func Fn53775(m *base.Module) {
	a := m.M
	var C, D, b, l, n, f, E, F, d, o, G, q, e, H, r, K i
	var c, s, L, N, O, P, Q, g, R, S, T, V, W, t, w, X i
	var x, Y, Z, aa, ab, y, ac, ad, ae, af, ag, ah, ai, z, aj, h i
	var A, ak, al i
	var am, an j
	_, _, _, _, _ = S, V, aa, ah, ak
	C = 0
	D = m.G0
	b = D - 192
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if l == C {
		goto c
	}
	n = l
	f = 0
d:
	E = 0
	F = *I(p.Add(a, k[19]))
	d = F + f*9120
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4)))
	if o == E {
		h = n
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	q = o
	e = G
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 6106
	*I(p.Add(a, v(u(b))+16)) = 513838
	am = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = am
	Fn52839(m, d+32, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if r == 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	c = K + 240
	s = r
h:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-219)), 0, 1))))
	switch L {
	case 0, 1, 2:
		goto i
	default:
	case 5:
		goto j
	}
b:
	y = s + -1
	if y != 0 {
		c = c + 264
		s = y
		goto h
	}
g:
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(ac))
	ad = base.AtomicLoad32_8u(m, d, i(60))
	if ad != 1 {
		goto k
	}
	ae = 0
	base.AtomicStore32_8(m, d, i(60), ae)
	af = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = ai + 1
k:
	z = q + -1
	if z != 0 {
		q = z
		e = e + 12
		goto f
	}
	aj = *I(p.Add(a, k[21]))
	h = aj
e:
	A = f + 1
	if u(A) < u(h) {
		n = h
		f = A
		goto d
	}
c:
	m.G0 = b + 192
	return
l:
	ak = Fn59017(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = 1213
	*I(p.Add(a, v(u(b))+184)) = 513838
	an = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(b))) = an
	Fn53641(m, c, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn54924(m, c+-240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	g = Fn52838(m, b+24, 1, 11908)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11200404
	*I(p.Add(a, v(u(b))+180)) = 1217
	*I(p.Add(a, v(u(b))+176)) = 513838
	S = Fn53776(m, b+28, c+-240)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto n
	}
	goto l
i:
	Fn58989(m, 0, 513838, 1203)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
	w = c + 16
	X = base.AtomicLoad32_8u(m, w, t)
	if X != 1 {
		goto b
	}
	x = 0
	base.AtomicStore32_8(m, w, x, x)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	Fn57688(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = ab + 1
	goto b
n:
	m.ExcPending = 0
	m.G0 = b
	V = Fn59017(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, c, o, d, q, r, s, t, w, x, y, z, e i
	var A, B, C, D, E, F, G, H, f, J, K, L, N, O, P, Q i
	var R, g, T, U, V, W, X, Y, Z, aa, ab, h, ac, ad, ae, af i
	var ag, ah, ai, aj i
	var ak, al, am, an, ao j
	_, _, _, _, _ = r, B, K, U, ad
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	c = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = Fn11138(m, b+4, 459957)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn46345(m, c, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto d
	}
	z = *I(p.Add(a, u(d)))
	Fn9058(m, z)
	a = m.M
d:
	e = Fn11138(m, b+4, 140802)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn46345(m, c, e, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(e)))
	Fn9058(m, H)
	a = m.M
f:
	f = Fn11138(m, b+4, 283266)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn46345(m, c, f, 80413)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(f)))
	Fn9058(m, R)
	a = m.M
h:
	g = Fn11138(m, b+4, 283403)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn46345(m, c, g, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2)), 11153744, 4)))
	h = Fn11138(m, b+4, 375309)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn27220(m, c, h, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ai {
		goto l
	}
	aj = *I(p.Add(a, u(h)))
	Fn9058(m, aj)
	a = m.M
l:
	m.G0 = b + 16
	return
c:
	t = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto m
	}
	x = *I(p.Add(a, u(d)))
	Fn9058(m, x)
	a = m.M
m:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
e:
	D = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < E {
		goto n
	}
	F = *I(p.Add(a, u(e)))
	Fn9058(m, F)
	a = m.M
n:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto o
	}
	P = *I(p.Add(a, u(f)))
	Fn9058(m, P)
	a = m.M
o:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < X {
		goto p
	}
	Y = *I(p.Add(a, u(g)))
	Fn9058(m, Y)
	a = m.M
p:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
k:
	af = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ag {
		goto q
	}
	ah = *I(p.Add(a, u(h)))
	Fn9058(m, ah)
	a = m.M
q:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, o, c, ab, q, C, ac, r, D, d, s, ad, t, E, F i
	var G, h, ae, af, w, x, y, H, ag, z, ah, K, L, e, f, ai i
	var N, O, aj, P, Q, R, ak, T, U, k, al, am, an, V, ao, ap i
	var W, n, g, X, Y, l, Z, aq, ar, as, at, A, B, au, av, aw i
	var ax j
	aa = m.G0
	b = aa - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	ab = base.I32_div_s(o-c, i(20))
	if u(ab) < u(l1) {
		goto b
	}
	if l1 == 0 {
		D = c
		goto c
	}
	q = 20
	C = l1*q + -20
	ac = base.I32_rem_u_s(C, q)
	r = C - ac + q
	if r == 0 {
		goto d
	}
	base.MemoryFill(m, c, i(0), r)
d:
	D = c + r
c:
	*I(p.Add(a, v(u(l0))+4)) = D
e:
	m.G0 = b + 32
	return
f:
	Fn9770(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn54627(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *I(p.Add(a, u(l0)))
	s = c - d
	ad = base.I32_div_s(s, i(20))
	t = ad + l1
	if 214748365 <= u(t) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	E = base.I32_div_s(o-d, i(20))
	F = E << 1
	if u(t) < u(F) {
		goto h
	}
	G = t
i:
	if u(E) < 107374182 {
		goto j
	}
	h = 214748364
k:
	if h == 0 {
		w = 0
		goto l
	}
	if 214748365 <= u(h) {
		goto f
	}
	ae = Fn9012(m, h*20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = ae
l:
	x = w + s
	y = 20
	H = l1*y + -20
	ag = base.I32_rem_u_s(H, y)
	z = H - ag + y
	if z == 0 {
		goto m
	}
	base.MemoryFill(m, x, i(0), z)
m:
	ah = base.I32_div_s(s, i(-20))
	K = 20
	L = x + ah*K
	if d == c {
		W = o
		n = d
		goto n
	}
	e = d
	f = L
o:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ai
	N = 12
	O = e + N
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 4))) = aj
	P = 4
	Q = e + P
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+P)), 0, 8))) = ax
	*J(p.Add(a, u(Q))) = 0
	*I(p.Add(a, u(O))) = 0
	R = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+R)), 0, 4))) = ak
	T = 20
	U = e + T
	if U != c {
		e = U
		f = f + T
		goto o
	}
	k = d
p:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(k+15)), 0, 1))))
	if -1 < al {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	Fn9018(m, am, an&2147483647)
	a = m.M
q:
	V = k + 20
	if V != c {
		k = V
		goto p
	}
	ao = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, u(l0)))
	W = ao
	n = ap
n:
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, v(u(l0))+4)) = x + z
	*I(p.Add(a, v(u(l0))+8)) = w + h*K
	*I(p.Add(a, v(u(b))+16)) = n
	*I(p.Add(a, v(u(b))+20)) = n
	*I(p.Add(a, v(u(b))+24)) = W
	*I(p.Add(a, v(u(b))+12)) = n
	g = b + 12
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if X == Y {
		goto r
	}
	l = Y
s:
	Z = l + -20
	*I(p.Add(a, v(u(g))+8)) = Z
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+-5)), 0, 1))))
	if -1 < aq {
		A = Z
		goto t
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 4)))
	Fn9018(m, ar, as&2147483647)
	a = m.M
	at = *I(p.Add(a, v(u(g))+8))
	A = at
t:
	if X != A {
		l = A
		goto s
	}
r:
	B = *I(p.Add(a, u(g)))
	if B == 0 {
		goto u
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, B, au-B)
	a = m.M
u:
	goto e
h:
	G = F
	goto i
j:
	h = G
	goto k
a:
	return
}
func Fn55698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, c, R, S, x, T, y, g, W, z, f, d, h, A, X i
	var o, Y, C, D, l, n, Z, s, E, e, aa, F, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, G, am, H, K, an, L, N, ao, t i
	var q, ap, aq, ar, as, at, au, av, aw, r i
	var w, ax, ay, O, az, aA j
	_, _, _, _ = ah, aq, at, av
	P = 0
	Q = m.G0
	c = Q - 160
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	x = base.I32_wrap_i64(w) & 255 * 192
	ax = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, S+x+824, i(0), 8)))))
	if v(w) < v(ax) {
		goto g
	}
	T = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 226
	*I(p.Add(a, v(u(c))+8)) = 500776
	ay = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ay
	y = T + x
	g = y + 704
	Fn52839(m, g, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = w
	z = y + 800
	f = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if d == f {
		e = f
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	h = base.I32_wrap_i64(j(v(O) >> 8))
	A = base.I32_popcnt(d)
	if 1 < u(A) {
		goto h
	}
	o = (d + -1) & h
d:
	Y = *I(p.Add(a, u(z)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y+o<<2)), 0, 4)))
	if C == 0 {
		e = f
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		e = f
		goto b
	}
	l = D
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == h {
		goto j
	}
	if 1 < u(A) {
		goto k
	}
	s = n & (d + -1)
e:
	if s != o {
		e = f
		goto b
	}
l:
	E = *I(p.Add(a, u(l)))
	if E != 0 {
		l = E
		goto i
	}
	e = f
b:
	if e == 0 {
		F = 1
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = base.B2i32(aa == 0)
m:
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, g, i(28))
	if ac != 1 {
		goto n
	}
	ad = 0
	base.AtomicStore32_8(m, g, i(28), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto o
	}
	ah = 0
	ai = *I(p.Add(a, k[20]))
	*I(p.Add(a, k[20])) = ai + 1
n:
	if F == 0 {
		goto p
	}
g:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(aj)
	r = P
c:
	m.G0 = c + 160
	return r
p:
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ak)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if G != 0 {
		K = G
		goto q
	}
	am = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	if H == 0 {
		goto f
	}
	K = H
q:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(6288), 4)))))
	if an == 0 {
		goto f
	}
	L = 1317
	N = 0
	Fn52178(m, L, N, N)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		r = L
		goto c
	}
a:
	return 0
h:
	if u(h) < u(d) {
		o = h
		goto d
	}
	X = base.I32_rem_u_s(h, d)
	o = X
	goto d
j:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if az != O {
		goto l
	}
	e = l
	goto b
k:
	if u(n) < u(d) {
		s = n
		goto e
	}
	Z = base.I32_rem_u_s(n, d)
	s = Z
	goto e
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	if l1 == t {
		r = t
		goto c
	}
	q = Fn52838(m, c+8, 2, 11975)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150336
	aq = Fn9639(m, q+4, 84886, 40)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto r
	}
	av = Fn59015(m, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = t
	goto c
r:
	as = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn59015(m, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
}
func Fn55753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, L, t, N, l, n, e, O, P, Q, R, S, d, w, x i
	var y, z, T, f, A, V, W, X, B, C, D, g, Y, Z, o, aa i
	var E, F, ab, ac, ad, ae, af, ag, q, ah, ai, c, G, r, aj, ak i
	var al, am, H, an, ao, ap, aq, ar, as, at, s, h i
	var au, av j
	_, _, _, _ = O, af, ak, as
	K = m.G0
	b = K - 32
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	if u(L+-10) <= u(l1) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 282
	*I(p.Add(a, v(u(b))+24)) = 503253
	au = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = au
	t = l0 + 96
	Fn52839(m, t, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = l0 + l1*12
	h = l + i(k[23])
	n = l + 9040
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 9040, 4)))
	O = base.AtomicFence(m)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if u(Q) <= u(P) {
		goto b
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8964), 4)))))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8968, 4)))
	if u(S) <= u(R) {
		goto b
	}
	if e == 0 {
		goto b
	}
	d = e
h:
	w = *I(p.Add(a, v(u(l0))+228))
	x = *I(p.Add(a, v(u(l0))+224))
	if u(x) <= u(w) {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+232))
	z = 12
	T = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = y + w*z
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	if u(d) < u(V) {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A+W*264+-80)), 0, 4)))
	if u(X+T) <= u(d) {
		goto d
	}
	C = 1
j:
	if C == 0 {
		g = d
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if D != 0 {
		d = D
		goto h
	}
k:
	o = 0
	aa = *I(p.Add(a, k[24]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(o))
	E = 1
	F = l1 + E
	ab = base.AtomicLoad32_8u(m, l0, i(124))
	if ab != E {
		goto l
	}
	ac = 0
	base.AtomicStore32_8(m, l0, i(124), ac)
	ad = *I(p.Add(a, v(u(l0))+100))
	Fn57688(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = ag + 1
l:
	if u(aa+-10) <= u(F) {
		s = o
		goto f
	}
	q = Fn55753(m, l0, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q == 0 {
		s = o
		goto f
	}
	*I(p.Add(a, v(u(b))+20)) = 309
	*I(p.Add(a, v(u(b))+16)) = 503253
	av = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = av
	Fn52839(m, t, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = i(j(q) + j(i(1024)<<(uint(l1)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 4))) = -251658241
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = G
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = r
	if r == G {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 152, 4))) = c
m:
	*I(p.Add(a, u(h))) = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if aj != 0 {
		goto n
	}
	*I(p.Add(a, v(u(h))+4)) = c
n:
	ak = 8
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(8), 4)))))
	am = al + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(8), 4))), u(am))
	H = q
o:
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(an))
	ao = base.AtomicLoad32_8u(m, l0, i(124))
	if ao != 1 {
		goto p
	}
	ap = 0
	base.AtomicStore32_8(m, l0, i(124), ap)
	aq = *I(p.Add(a, v(u(l0))+100))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = at + 1
p:
	s = H
f:
	m.G0 = b + 32
	return s
g:
	Fn58989(m, 801903, 503253, 279)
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
	Fn55756(m, n, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 34, 4))) = -1
	H = g
	goto o
b:
	if e == 0 {
		goto k
	}
	g = e
	goto e
c:
	C = 0
	goto j
d:
	B = f + 12
	if u(B) < u(y+x*z) {
		f = B
		goto i
	}
	goto c
	goto c
}
func Fn56241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, af, ag, E, ah, F, G, g, h, d, y, e i
	var k, H, J, ai, z, K, aj, ak, L, al, am, an, ao, ap, aq, l i
	var A, f, N, ar, O, P, as, at, Q, au, n, R, C, o, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, q, r, s, c, aG, t, S i
	var aH, T, aI, w, x, aJ, aK, aL, U, V, aM, W, aN, aO, X, aP i
	var aQ, aR, Y, aS, Z, D i
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 344, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 348, 4)))
	E = m.T0[ag].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == G {
		goto e
	}
	g = 0
	h = g
	d = ae
	y = F
	e = g
	k = g
	H = g
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = e << 2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ai+z)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	L = m.T0[ak].(func(*base.Module, i) i)(m, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if L == 6 {
		goto g
	}
	if L != 0 {
		goto h
	}
g:
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 344, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if d == aq {
		q = h
		r = d
		s = k
		c = H
		goto c
	}
	l = h
	A = d
	f = k
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	O = *I(p.Add(a, v(u(l0))+52))
	if u((ar-O)>>2) <= u(f) {
		n = f
		R = 1
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+f<<2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	Q = m.T0[at].(func(*base.Module, i) i)(m, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = f + base.B2i32(l == Q)
	R = base.B2i32(l != Q)
j:
	C = l + 1
	o = A + 4
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 344, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if o == az {
		q = C
		r = o
		s = n
		c = N
		goto c
	}
	if R == 0 {
		l = C
		A = o
		f = n
		goto i
	}
	q = C
	r = o
	s = n
	c = N
c:
	aG = *I(p.Add(a, v(u(l0))+40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aG+z)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if l4 == 0 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	T = m.T0[aH].(func(*base.Module, i, i, i, i) i)(m, t, l3, c, J)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if T != 0 {
		D = T
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+16))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if x == 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+z)), 0, 4))) = x
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	*I(p.Add(a, v(u(x))+48)) = aK | 524288
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	U = i(u(e) >> 3)
	V = aL + U
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	W = e & 7
	aN = aM & base.I32_rotl(i(-2), W)
	*B(p.Add(a, u(V))) = b(aN)
	aO = *I(p.Add(a, v(u(w))+12))
	X = aO + U
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aQ = i(j(aP) | j(i(1)<<(uint(W)%32)))
	*B(p.Add(a, u(X))) = b(aQ)
b:
	Z = y + 4
	if Z != G {
		h = q
		d = r
		y = Z
		e = e + 1
		k = s
		H = c
		goto f
	}
e:
	D = 0
d:
	return D
a:
	return 0
h:
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 344, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	q = h
	r = d
	s = k
	c = aF
	goto c
k:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	Y = m.T0[aR].(func(*base.Module, i, i, i, i, i) i)(m, t, 0, l3, c, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if Y != 0 {
		D = Y
		goto d
	}
	goto b
	goto b
}
func Fn56813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, c, k, C, D, d, l, n, o, E, F, G, e, f, q i
	var r, s, H, J, g, t, w, x, K, L, h, y, z, A, N, O i
	var P, Q, R, S, T, U, V, W, X, Y i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = c + j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57543(m, b+j, k, 16, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = 24
	n = 65280
	o = 8
	if d<<(uint(l)%32)|d&n<<(uint(o)%32)|(i(u(d)>>(uint(o)%32))&n|i(u(d)>>(uint(l)%32))) == -1 {
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if u(E<<8|F) <= 37 {
		goto c
	}
b:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = G + -1
	if u(e&(c+16)) <= 37 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	q = 24
	r = 65280
	s = 8
	if f<<(uint(q)%32)|f&r<<(uint(s)%32)|(i(u(f)>>(uint(s)%32))&r|i(u(f)>>(uint(q)%32))) == -1 {
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 21, 1))))
	if u(H<<8|J) <= 37 {
		goto f
	}
e:
	if u(e&(b+16)) <= 37 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 4)))
	t = 24
	w = 65280
	x = 8
	if g<<(uint(t)%32)|g&w<<(uint(x)%32)|(i(u(g)>>(uint(x)%32))&w|i(u(g)>>(uint(t)%32))) == -1 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if u(K<<8|L) <= 37 {
		goto i
	}
h:
	if u(e&(c+22)) <= 37 {
		goto j
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 4)))
	y = 24
	z = 65280
	A = 8
	if h<<(uint(y)%32)|h&z<<(uint(A)%32)|(i(u(h)>>(uint(A)%32))&z|i(u(h)>>(uint(y)%32))) == -1 {
		goto k
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 26, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if u(N<<8|O) <= 37 {
		goto l
	}
k:
	if u(e&(b+22)) <= 37 {
		goto m
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Fn56814(m, k, P)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return
	}
a:
	return
m:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
}
func Fn57323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, c, r, f, s, g, h, t, k, w, l, x, y, d, z i
	var A, n, B, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, V, W, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah i
	var ai i
	var aj, ak, al, o, am, an, ao, ap, aq j
	_, _, _, _, _, _, _, _, _ = s, t, O, R, T, W, Y, aa, ah
	q = m.G0
	b = q - 48
	m.G0 = b
	c = Fn53168(m, b+16, l1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	if f == 0 {
		goto g
	}
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	if h == 0 {
		goto h
	}
	t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(1))))
h:
	k = Fn9012(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = Fn8057(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l
	d = Fn9012(m, 36)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = l2
	ak = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(d))+4)) = ak
	al = *J(p.Add(a, v(u(c))+8))
	o = 0
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, v(u(d))+12)) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = o
	*J(p.Add(a, v(u(d))+20)) = am
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = A
	*I(p.Add(a, v(u(b))+44)) = 0
	n = Fn9533(m, b+12, 0, 23949, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if n == 0 {
		goto j
	}
	Fn8001(m, n, 476932)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	Y = Fn8048(m, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn8028(m, c+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto e
	}
	ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if ac != 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	m.T0[ae].(func(*base.Module, i))(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = Fn8033(m, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.G0 = b + 48
	return
b:
	Q = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn53173(m, l0+4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn8033(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn53174(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
i:
	y = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, k, 4)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
j:
	Fn8050(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	if g == 0 {
		goto m
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if K == 1 {
		goto l
	}
m:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	goto k
c:
	F = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+44, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
d:
	D = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn57326(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto c
f:
	N = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn8048(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto b
}
func Fn57491(m *base.Module) {
	a := m.M
	var t, c, w, x, y, z, f, A, C, D, E, F, G, H, l, n i
	var K, d, L, N, O, P, Q, R, S, g, T, V, W, X, Y, Z i
	var aa, o, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, al, e, am i
	var an, ao, ap, aq, ar, as, r, at i
	var au, h, s, av, aw, ax j
	_, _, _, _ = F, Y, ar, ax
	t = m.G0
	c = t - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 736
	*I(p.Add(a, v(u(c))+32)) = 503985
	au = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+16)) = au
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	Fn52839(m, w+32, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = i(*B(p.Add(a, k[25])))
	f = *I(p.Add(a, k[26]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), u(y))
	A = base.AtomicLoad32_8u(m, f, i(60))
	if A != 1 {
		goto e
	}
	C = 0
	base.AtomicStore32_8(m, f, i(60), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = G + 1
e:
	if z&1 == 0 {
		goto b
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if H != 0 {
		goto b
	}
f:
	l = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18515076), 4)))))
	if n == l {
		goto g
	}
	if n != 9 {
		goto h
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 100000000
	K = m.G0
	d = K - 16
	m.G0 = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	if h < 1 {
		goto c
	}
	s = base.I64_div_u_s(h, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	av = s*3294967296 + h
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(av)
	L = m.G1
i:
	N = Fn9094(m, d, d)
	a = m.M
	if N != -1 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4)))
	if O == 27 {
		goto i
	}
c:
	m.G0 = d + 16
	*I(p.Add(a, v(u(c))+28)) = 751
	*I(p.Add(a, v(u(c))+24)) = 503985
	aw = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aw
	P = *I(p.Add(a, k[26]))
	Fn52839(m, P+32, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, k[25])))
	if R != 0 {
		goto j
	}
	S = 0
	g = *I(p.Add(a, k[26]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), u(S))
	T = base.AtomicLoad32_8u(m, g, i(60))
	if T != 1 {
		goto b
	}
	V = 0
	base.AtomicStore32_8(m, g, i(60), V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	Fn57688(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = Z + 1
b:
	m.G0 = c + 48
	return
a:
	return
d:
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), u(am))
	an = base.AtomicLoad32_8u(m, e, i(60))
	if an != 1 {
		goto k
	}
	ao = 0
	base.AtomicStore32_8(m, e, i(60), ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	Fn57688(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = as + 1
k:
	r = 0
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(18515076), 4)))))
	if at == r {
		goto f
	}
	goto b
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 68, 4)))
	ax = Fn57690(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	q = *I(p.Add(a, k[26]))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 1))) = b(af)
	ag = *I(p.Add(a, v(u(q))+64))
	Fn57688(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, k[26]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 68, 4)))
	Fn57679(m, aj, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, k[26]))
	e = al
	goto d
h:
	Fn58989(m, 1410674, 503985, 747)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = 0
	o = *I(p.Add(a, k[26]))
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if ab == aa {
		goto l
	}
	e = o
	goto d
}
func Fn57927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, h, j, S, k, w, T, x, b, y, U, q, l, z, A, C i
	var V, W, D, X, r, E, Y, Z, F, d, e, G, aa, J, c, K i
	var ab, s, n, L, N, O, ac, ad, P, ae, t, Q, af, ag, R, f i
	var g, ah, ai, aj, ak, al i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	h = o + l5*12
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, v(u(l4))+44))
	k = S & 67108864
	if k == 0 {
		b = l5
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 2))))
	if T&4095 != 0 {
		goto d
	}
	x = w & 32767
e:
	b = x
c:
	y = 0
	if b == y {
		q = y
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b<<2)), 8, 4)))
	q = U & 268435455
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b<<2+12)), 0, 4)))
	if 0 <= l {
		goto g
	}
	F = -1
h:
	d = l0 + q
	e = F
a:
	if k == 0 {
		c = l5
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 2))))
	if aa&4095 != 0 {
		goto j
	}
	J = G & 32767
k:
	c = J
i:
	K = 0
	if c == K {
		s = K
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3+c<<2)), 8, 4)))
	s = ab & 268435455
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3+c<<2+12)), 0, 4)))
	if 0 <= n {
		goto m
	}
	R = -1
n:
	f = R
	g = l1 + s
b:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 1))))
	ai = *I(p.Add(a, v(u(j))+4))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+10)), 0, 1))))
	ak = Fn57921(m, ah, ai, i(u(aj)>>6)&1, d, e, g, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto o
	}
	return ak
d:
	x = i(u(w) >> 16)
	goto e
g:
	if l&536870912 != 0 {
		goto p
	}
	z = 0
	if l&268435456 != 0 {
		d = z
		e = z
		goto a
	}
	A = 0
	C = l&268435455 - q
	switch C + 5 {
	case 0:
		d = A
		e = A
		goto a
	default:
		F = C
		goto h
	case 3:
	}
p:
	if k == 0 {
		D = b
		goto q
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 64, 4)))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+b<<1)), 0, 2))))
	D = W
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o+D*12)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if r == 0 {
		E = 0
		d = E
		e = E
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	d = Y
	e = Z
	goto a
j:
	J = i(u(G) >> 16)
	goto k
m:
	if n&536870912 != 0 {
		goto r
	}
	L = 0
	if n&268435456 != 0 {
		f = L
		g = L
		goto b
	}
	N = 0
	O = n&268435455 - s
	switch O + 5 {
	case 0:
		f = N
		g = N
		goto b
	default:
		R = O
		goto n
	case 3:
	}
r:
	if k == 0 {
		P = c
		goto s
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 64, 4)))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+c<<1)), 0, 2))))
	P = ad
s:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o+P*12)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if t == 0 {
		Q = 0
		f = Q
		g = Q
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	f = ag
	g = af
	goto b
o:
	return 0
}
func Fn58175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, F, c, q, r, G, K, s, L, t, w, N, O, P, d, o i
	var g, x, y, Q, R, S, z, A, T, V, W, k, X, Y, Z, C i
	var aa, ab, ac, ad, ae, af, ag, n, ah, ai, aj, ak, al, am, an, D i
	var ao, ap i
	var l, e, E, aq j
	_, _, _, _, _, _, _ = G, N, Q, T, ah, al, ao
	f = 0
	F = m.G0
	c = F - 1152
	m.G0 = c
	q = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	r = c + 28
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = l
	*I(p.Add(a, v(u(c))+12)) = r
	G = 20
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	s = 1
	L = K + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(L))
	t = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	w = c + 572
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = l
	*I(p.Add(a, v(u(c))+556)) = w
	N = 564
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	P = O + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(P))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	d = c + 8
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	x = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	y = c + 572
	*I(p.Add(a, v(u(d))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(x))) = y
	Q = 556
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	S = R + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(S))
	*J(p.Add(a, u(d))) = e
	z = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	A = c + 28
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	T = 12
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	W = V + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(W))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4))) = k
	*B(p.Add(a, v(u(l2))+92)) = b(k)
	*J(p.Add(a, v(u(l2))+84)) = 141733920768
	*I(p.Add(a, v(u(l2))+96)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 148, 8))) = 0
	*I(p.Add(a, v(u(l2))+76)) = k
	*I(p.Add(a, v(u(l2))+132)) = 4
	*I(p.Add(a, v(u(l2))+108)) = k
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 49, 1))))
	if Y&128 == k {
		goto d
	}
	Fn54359(m, l0, 0, l1, 4, l2, 513281, 1694, c+8, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	ab = 0
	*I(p.Add(a, v(u(l2))+136)) = ab
	*I(p.Add(a, v(u(l2))+128)) = 3
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ad = *I(p.Add(a, v(u(l2))+8))
	switch (ac+-1)&ad + -99 {
	case 0, 2:
		goto f
	default:
	}
	ae = *I(p.Add(a, v(u(l2))+48))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(i(u(af)>>13)&1023) <= u(ae) {
		goto g
	}
f:
	Fn57561(m, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = 55
h:
	ao = Fn53157(m, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	m.G0 = c + 1152
	return D
c:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4)))
	D = an
	goto h
a:
	ak = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn53157(m, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
b:
	return 0
d:
	C = 0
	Fn54348(m, l0, C, l1, 4, 65569, l2, C, 513281, 1694, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
g:
	n = 0
	E = 0
	ah = Fn54390(m, c+1148, n, l2, 16, n, E, E, n, c+8, l2, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn57561(m, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn58613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, c, ah, ai, q, g, h, aj, r, ak, al, s, t, am, an, w i
	var ao, x, ap, y, aq, l, ar, as, z, A, at, au, C, av, D, aw i
	var E, ax, ay, az, F, G, aA, aB, H, aC, K, aD, L, aE, aF, aG i
	var N, O, P, aH, aI, aJ, aK, Q, R, S, T, aL, aM, V, W, aN i
	var X, aO, aP, aQ, aR, aS, Y, n, d, aT, Z, aU, aa, aV, aW, aX i
	var aY, aZ, a0 i
	var e, a1, a2, ab, o, ac, a3, ad, ae, a4, a5, a6, a7, a8, af, f j
	_, _ = ah, aI
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = base.AtomicFence(m)
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if l1 <= ai {
		goto b
	}
	q = m.G1
	g = q + 528
	e = 0
g:
	h = 0
h:
	aj = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	if r == aj {
		goto c
	}
	ak = m.G1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+536)), 0, 1))))
	if al != 0 {
		goto i
	}
	s = m.G1
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+536)), 0, 1))) = b(t)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+512)), 0, 1))))
	if am&t == 0 {
		goto j
	}
	an = m.G1
	y = an + 508
k:
	aq = m.G1
	Fn53267(m)
	a = m.M
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq+528)), 0, 8))) = a1
i:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	ab = 0
	l = 14870720
	o = ab
	ac = ab
l:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(a2)>>(uint(o)%64)))&255<<6)), 0, 8)))
	ad = a3 ^ ac
	ae = o + 8
	if ae != 64 {
		l = l + 8
		o = ae
		ac = ad
		goto l
	}
	ar = m.G1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar+536)), 0, 1))))
	if as != 0 {
		goto m
	}
	z = m.G1
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z+536)), 0, 1))) = b(A)
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+512)), 0, 1))))
	if at&A == 0 {
		goto n
	}
	au = m.G1
	E = au + 508
o:
	ax = m.G1
	Fn53267(m)
	a = m.M
	a4 = j(*U(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+528)), 0, 8))) = a4
m:
	*J(p.Add(a, u(g))) = ad
	ay = m.G1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+536)), 0, 1))))
	if az != 0 {
		goto p
	}
	F = m.G1
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F+536)), 0, 1))) = b(G)
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+512)), 0, 1))))
	if aA&G == 0 {
		goto q
	}
	aB = m.G1
	L = aB + 508
r:
	aE = m.G1
	Fn53267(m)
	a = m.M
	a5 = j(*U(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE+528)), 0, 8))) = a5
p:
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	a6 = *J(p.Add(a, u(g)))
	a7 = base.I64_rem_u_s(a6, base.I64_extend_i32_u(r))
	N = aG * base.I32_wrap_i64(a7)
	if N == aF {
		goto c
	}
	O = N
s:
	P = O + -1
	if P != 0 {
		O = P
		goto s
	}
c:
	aH = *I(p.Add(a, k[27]))
	if u(aH) <= u(h) {
		goto t
	}
	aI = base.AtomicFence(m)
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if aJ < l1 {
		h = h + 1
		goto h
	}
	f = e
d:
	if f == 0 {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = aZ + base.I32_wrap_i64(f)
b:
	m.G0 = c + 32
	return
e:
	Fn58989(m, 206055, 500973, 69)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aK = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if Q == aK {
		goto e
	}
	R = 0
	S = base.B2i32(Q == 1)
u:
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if S&1 != 0 {
		Y = T
		goto v
	}
	aL = m.G1
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+504)), 0, 1))))
	if aM != 0 {
		goto f
	}
	V = m.G1
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V+504)), 0, 1))) = b(W)
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+512)), 0, 1))))
	if aN&W != 0 {
		goto f
	}
	X = m.G1
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X+512)), 0, 1))) = b(aO)
	aP = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(X+508)), 0, 4))) = aP
f:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q+508)), 0, 4)))
	aR = *I(p.Add(a, k[28]))
	aS = base.I32_rem_u_s(aQ, aR)
	Y = T + aS<<2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a8 = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = a8
	d = Fn58592(m, n, l0, 3, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = R + 1
	aU = *I(p.Add(a, k[28]))
	if u(aU) <= u(Z) {
		goto w
	}
	aa = 0
	if d == aa {
		R = Z
		S = aa
		goto u
	}
	*I(p.Add(a, v(u(c))+20)) = d
x:
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if aV < l1 {
		goto y
	}
	Fn58593(m, n, c+20)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = e
	goto d
j:
	w = m.G1
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w+512)), 0, 1))) = b(ao)
	x = w + 508
	ap = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ap
	y = x
	goto k
n:
	C = m.G1
	av = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C+512)), 0, 1))) = b(av)
	D = C + 508
	aw = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = aw
	E = D
	goto o
q:
	H = m.G1
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H+512)), 0, 1))) = b(aC)
	K = H + 508
	aD = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aD
	L = K
	goto r
w:
	*I(p.Add(a, v(u(c))+20)) = d
	if d == 0 {
		goto e
	}
	goto x
a:
	return
y:
	Fn58598(m, n, c+20)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = e + 1
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if aY < l1 {
		e = af
		goto g
	}
	f = af
	goto d
}
func Fn58680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, aA, O, aB, P, aC, Q, f, aD, q, r, s, t, R, S i
	var T, V, W, w, X, x, y, Y, aE, aF, aG, z, aH, aI, aJ, A i
	var C, Z, aa, D, aK, aL, E, F, c, g, aM, ab, aN, aO, ac, ad i
	var G, ae, h i
	var k, H, af, d, ag, ah, l, ai, aj, ak, al, am, K, aP, an, ao j
	var aQ, n, L, ap, e, aq, ar, o, as, at, au, av, aw, N, aR, ax j
	var ay j
	az = m.G0
	b = az - 64
	m.G0 = b
	k = Fn58681(m, l1, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn52871(m, b+40, O+16, b+63)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = b + 16
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	af = 0
	d = 32
	ag = j(v(k) >> (uint(d) % 64))
	ah = j(v(H) >> (uint(d) % 64))
	l = 4294967295
	ai = k & l
	aj = H & l
	ak = ai * aj
	al = j(v(ak)>>(uint(d)%64)) + ai*ah
	am = al&l + ag*aj
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = af*H + af*k + ag*ah + j(v(al)>>(uint(d)%64)) + j(v(am)>>(uint(d)%64))
	*J(p.Add(a, u(P))) = am<<(uint(d)%64) | ak&l
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+40))
	aP = *J(p.Add(a, v(u(b))+24))
	an = k - K*aP
	if v(an) < v(K) {
		goto g
	}
	ao = K
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aC+base.I32_wrap_i64(an-ao)<<2)), 0, 4)))
	if Q == 0 {
		goto c
	}
	f = Q
i:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aD != l2 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = 0
	if l2 == r {
		w = r
		goto d
	}
	s = q
	t = l1
	R = l2
k:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if S != T {
		goto l
	}
	V = 1
	W = R + -1
	if W != 0 {
		s = s + V
		t = t + V
		R = W
		goto k
	}
	w = r
d:
	if w == 0 {
		goto m
	}
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if X != 0 {
		f = X
		goto i
	}
c:
	x = *I(p.Add(a, u(l0)))
	if l3 == 0 {
		A = x
		goto n
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	if Y == 0 {
		z = y
		goto e
	}
	aE = 0
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(0), 4)))))
	if aF == aE {
		z = y
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	z = aG + y
e:
	aH = *I(p.Add(a, v(u(l0))+4))
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aH, i(4), 4)))))
	if u(l3) < u(l2+z+aI<<2+56) {
		h = 0
		goto b
	}
	aJ = *I(p.Add(a, u(l0)))
	A = aJ
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	aa = (l2 + 19) & -8
	aQ = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(Z)+base.I64_extend_i32_u(aa)) <= v(aQ) {
		E = Z
		F = C
		goto f
	}
	D = Fn59052(m, A, l2+12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if D != 0 {
		goto o
	}
	c = 0
p:
	g = c + 12
	if l2 == 0 {
		goto q
	}
	base.MemoryCopy(m, g, l1, l2)
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	*I(p.Add(a, u(c))) = l2
	n = Fn58681(m, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	ab = *I(p.Add(a, v(u(l0))+4))
	Fn52871(m, b+40, ab+16, b+63)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = *J(p.Add(a, v(u(b))+48))
	ap = 0
	e = 32
	aq = j(v(n) >> (uint(e) % 64))
	ar = j(v(L) >> (uint(e) % 64))
	o = 4294967295
	as = n & o
	at = L & o
	au = as * at
	av = j(v(au)>>(uint(e)%64)) + as*ar
	aw = av&o + aq*at
	*J(p.Add(a, v(u(b))+8)) = ap*L + ap*n + aq*ar + j(v(av)>>(uint(e)%64)) + j(v(aw)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = aw<<(uint(e)%64) | au&o
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	N = *J(p.Add(a, v(u(b))+40))
	aR = *J(p.Add(a, v(u(b))+8))
	ax = n - N*aR
	if v(ax) < v(N) {
		goto r
	}
	ay = N
s:
	ac = aO + base.I32_wrap_i64(ax-ay)<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad != 0 {
		goto t
	}
	*I(p.Add(a, u(ac))) = c
	h = g
b:
	m.G0 = b + 64
	return h
a:
	return 0
g:
	ao = 0
	goto h
m:
	if q != 0 {
		h = q
		goto b
	}
	goto c
l:
	w = S - T
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = E + aa
	c = F + E
	goto p
o:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	E = aL
	F = D
	goto f
t:
	G = ad
u:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if ae != 0 {
		G = ae
		goto u
	}
	*I(p.Add(a, v(u(G))+8)) = c
	h = g
	goto b
r:
	ay = 0
	goto s
}
func Fn58763(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var e, T, c, y, z, V, W, A, X, C, D, Y, Z, aa, ab, g i
	var ac, ad, E, q, o, F, ae, r, G, af, K, L, N, ag, ah, ai i
	var n, aj, d, s, k, O, P, ak, al, am, Q, R, an, ao, ap, t i
	var aq, ar, as, w, x, at, au, S, av, aw, ax, ay, az, aA, aB, aC i
	var aD i
	var l, f, aE, aF j
	_, _, _, _, _, _ = V, Y, ak, an, aA, aC
	e = 0
	T = m.G0
	c = T - 1184
	m.G0 = c
	y = c + 48
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = e
	z = c + 60
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4))) = e
	*J(p.Add(a, v(u(c))+572)) = l
	*I(p.Add(a, v(u(c))+44)) = z
	V = 52
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4)))))
	A = 1
	X = W + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4))), u(X))
	C = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = e
	D = c + 604
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1124, 4))) = e
	*J(p.Add(a, v(u(c))+1116)) = l
	*I(p.Add(a, v(u(c))+588)) = D
	Y = 596
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4)))))
	aa = Z + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4))), u(aa))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4))) = e
	*B(p.Add(a, v(u(c))+1130)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1144, 4))) = e
	if l2 == e {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	n = ab
b:
	Fn53413(m, c+28, n, c+39)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = c + 40
	s = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	O = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	P = c + 604
	*I(p.Add(a, v(u(d))+548)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = k
	*I(p.Add(a, u(O))) = P
	ak = 556
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	am = al + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(am))
	*J(p.Add(a, u(d))) = f
	Q = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = k
	R = c + 60
	*I(p.Add(a, v(u(d))+4)) = R
	*I(p.Add(a, u(Q))) = R
	an = 12
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ap = ao + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ap))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = base.I32_wrap_i64(j(v(l0) >> 16))
	*I(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 142
	*I(p.Add(a, v(u(c))+1176)) = 501171
	aE = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+8)) = aE
	t = 0
	aq = Fn53750(m, c+20, c+28, 1, t, t, c+8, c+40, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 184, 4)))
	w = base.I32_wrap_i64(l0) & 65535
	x = as + w
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	S = at<<8 | au
	if u(w) < u(S) {
		goto i
	}
	Fn58989(m, 90551, 501768, 93)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = base.I32_wrap_i64(j(v(l0)>>48)) & 127
	if g == 0 {
		n = e
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514352, 1))))
	if ac != 1 {
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	E = ad + 68
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	o = *I(p.Add(a, u(E)))
	if u((q-o)>>2) <= u(g) {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o+g<<2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ae == g {
		L = F
		goto c
	}
k:
	if o == q {
		goto d
	}
	r = o
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if af == g {
		L = G
		goto c
	}
	K = r + 4
	if K == q {
		goto d
	}
	r = K
	goto l
j:
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18516452, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+g<<3+-8)), 0, 4)))
	n = ai
	goto b
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 36, 4)))
	n = ag
	goto b
d:
	N = 0
	goto e
c:
	N = L
	goto e
f:
	aC = Fn53157(m, c+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	m.G0 = c + 1184
	return aw
a:
	az = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn53157(m, c+40)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
g:
	return 0
i:
	aw = Fn59051(m, l1, x, S-w)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn57561(m, c+40)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn59061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, f, G, e, J, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, g, an, ao, ap, aq, ar, as, at, au, av i
	var aw j
	_, _, _, _ = ah, al, as, au
	h = m.G0
	d = h - 144
	m.G0 = d
	c = Fn15420(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn9639(m, c, 1540958, 9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	q = Fn8117(m, l, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9639(m, q, 1555618, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9639(m, s, 1541281, 11)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 143, 1))) = b(y)
	z = Fn9639(m, w, d+143, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn9639(m, z, 1555618, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9639(m, C, 1476967, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l1))+1)))
	if 2 < u(f) {
		e = 1017866
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 11200844, 4)))
	e = G
c:
	J = Fn9478(m, e)
	a = m.M
	K = Fn9639(m, E, e, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9639(m, K, 1554748, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9639(m, N, 1544009, 14)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	T = Fn8115(m, P, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1555618, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9639(m, V, 1543112, 15)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	aa = Fn8115(m, X, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9639(m, aa, 1555618, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9639(m, ac, 1543128, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 2))))
	ah = Fn8115(m, ae, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15195(m, l0, c+4, d+143)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+an)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < ap {
		goto d
	}
	aq = *I(p.Add(a, v(u(c))+36))
	ar = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
d:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	as = Fn8423(m, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = Fn8075(m, c+56)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	m.G0 = d + 144
	return
a:
	ak = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	al = Fn15421(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn59126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, l, c, z, A, C, D, E, F, G, H, K, L, N, n, O i
	var o, P, Q, R, e, f, S, q, T, U, V, W, X, g, b, r i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, s, am i
	var an i
	var d, h, ao, ap, aq, t, w, ar, as, at, x j
	_, _, _ = L, aa, aj
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < y {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if l < 1 {
		goto e
	}
	*I(p.Add(a, u(l2))) = l
	return l1
b:
	return l1
e:
	d = *J(p.Add(a, v(u(l0))+24))
	h = *J(p.Add(a, v(u(l0))+136))
	if d <= h {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+16))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if ao != 0 {
		goto c
	}
	ap = *J(p.Add(a, v(u(c))+16))
	if d != ap {
		goto c
	}
	aq = j(*I(p.Add(a, v(u(c))+28)))
	if d != aq {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	t = m.T0[A].(func(*base.Module, i) j)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l2)))
	if 0 < D {
		goto b
	}
	E = i(*B(p.Add(a, v(u(l1))+8)))
	if E&8 != 0 {
		goto f
	}
	*I(p.Add(a, u(l2))) = 30
	return l1
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if O != 0 {
		goto g
	}
	e = base.I32_wrap_i64(d - h)
h:
	f = e << 1
	if f != 0 {
		goto i
	}
	b = 11206224
j:
	r = *I(p.Add(a, v(u(l0))+16))
	as = *J(p.Add(a, v(u(l0))+136))
	at = *J(p.Add(a, v(u(l0))+24))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, j, i, i, i) i)(m, r, as, at, b, e, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	x = m.T0[ad].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l2)))
	if 0 < af {
		goto d
	}
	ag = i(*B(p.Add(a, v(u(l1))+8)))
	if ag&8 != 0 {
		goto k
	}
	*I(p.Add(a, u(l2))) = 30
d:
	if b == 11206224 {
		goto b
	}
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == al {
		goto l
	}
	am = *I(p.Add(a, k[29]))
	m.T0[s].(func(*base.Module, i, i))(m, am, b)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		return l1
	}
a:
	return 0
f:
	F = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	w = *J(p.Add(a, v(u(l0))+136))
	ar = *J(p.Add(a, v(u(l0))+24))
	H = *I(p.Add(a, v(u(l1))+52))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, t, t, G+base.I32_wrap_i64(w)<<1, base.I32_wrap_i64(ar-w), l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return l1
g:
	o = 0
	P = *I(p.Add(a, v(u(n))+28))
	Q = m.T0[P].(func(*base.Module, i, j, j, i, i, i) i)(m, c, h, d, o, o, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = 0
	e = Q
	goto h
i:
	S = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == S {
		goto m
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	U = m.T0[q].(func(*base.Module, i, i) i)(m, T, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = U
n:
	if g != 0 {
		b = g
		goto j
	}
	*I(p.Add(a, v(u(l0))+260)) = 7
	return l1
m:
	W = Fn9055(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
	goto n
k:
	ah = *I(p.Add(a, v(u(l1))+52))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	aj = m.T0[ai].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, x, x, b, e, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
l:
	Fn9058(m, b)
	a = m.M
	goto b
}
func Fn59552(m *base.Module, l0 float32) float32 {
	var j, d, q, k, b, r i
	var s, g, h, t, a, l, v, e, w, x, y, c, z, A, n, B f
	var C, D, o f
	j = base.I32_reinterpret_f32(l0)
	d = j & 2147483647
	if u(d) < 1100331076 {
		goto e
	}
	if 2139095040 < u(d) {
		o = l0
		goto a
	}
	if 0 <= j {
		goto f
	}
	return f(-1)
a:
	return o
c:
	v = base.F32_mul(a, f(0.5))
	e = base.F32_mul(a, v)
	w = base.F32_add(base.F32_mul(e, base.F32_add(base.F32_mul(e, f(0.001580717)), f(-0.033333212))), f(1))
	x = base.F32_sub(f(3), base.F32_mul(w, v))
	y = base.F32_mul(e, base.F32_div(base.F32_sub(w, x), base.F32_sub(f(6), base.F32_mul(a, x))))
	if b != 0 {
		goto g
	}
	return base.F32_sub(a, base.F32_sub(base.F32_mul(a, y), e))
h:
	if u(d) < 855638016 {
		o = l0
		goto a
	}
	a = l0
	b = 0
	l = f(0)
	goto c
b:
	t = base.F32_sub(g, h)
	a = t
	b = k
	l = base.F32_sub(base.F32_sub(g, t), h)
	goto c
d:
	q = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l0, f(1.442695)), base.F32_copysign(f(0.5), l0)))
	s = base.F32_convert_i32_s(q)
	k = q
	g = base.F32_add(l0, base.F32_mul(s, f(-0.6931381)))
	h = base.F32_mul(s, f(9.058001e-06))
	goto b
e:
	if u(d) < 1051816473 {
		goto h
	}
	if 1065686417 < u(d) {
		goto d
	}
	if j < 0 {
		goto i
	}
	k = 1
	g = base.F32_add(l0, f(-0.6931381))
	h = f(9.058001e-06)
	goto b
f:
	if base.F32_gt(l0, f(88.72168)) == 0 {
		goto d
	}
	return base.F32_mul(l0, f(1.7014118e+38))
i:
	k = -1
	g = base.F32_add(l0, f(0.6931381))
	h = f(-9.058001e-06)
	goto b
g:
	c = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(y, l)), l), e)
	switch b + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	r = b << 23
	A = base.F32_reinterpret_i32(r + 1065353216)
	if u(b) < 57 {
		goto l
	}
	n = base.F32_add(base.F32_sub(a, c), f(1))
	if b == 128 {
		goto m
	}
	B = base.F32_mul(n, A)
n:
	return base.F32_add(B, f(-1))
k:
	if base.F32_lt(a, f(-0.25)) == 0 {
		goto o
	}
	return base.F32_mul(base.F32_sub(c, base.F32_add(a, f(0.5))), f(-2))
j:
	return base.F32_add(base.F32_mul(base.F32_sub(a, c), f(0.5)), f(-0.5))
o:
	z = base.F32_sub(a, c)
	return base.F32_add(base.F32_add(z, z), f(1))
l:
	C = base.F32_reinterpret_i32(1065353216 - r)
	if 22 < u(b) {
		goto p
	}
	D = base.F32_add(base.F32_sub(f(1), C), base.F32_sub(a, c))
q:
	o = base.F32_mul(D, A)
	goto a
m:
	B = base.F32_mul(base.F32_add(n, n), f(1.7014118e+38))
	goto n
p:
	D = base.F32_add(base.F32_sub(a, base.F32_add(c, C)), f(1))
	goto q
}
func Fn61047(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var P, c, Q, R, S, n, T, h, U, V, k, W, X, Y, Z, aa i
	var ab, q, r, g, ac, ad, s, ae, af, ag, ah, ai, l, aj, ak, t i
	var o, w i
	var al, f, am, d, x, y, z, A, C, D, E, e, F, G, H, K j
	var L, N, O, an, ao, ap j
	_ = ae
	P = m.G0
	c = P - 144
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 8)))
	R = Fn61046(m, l0, al, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = l2
	f = l1
	n = R
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	h = Fn61044(m, c+72, T, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 3 < u(h) {
		goto c
	}
	V = *I(p.Add(a, v(u(c))+100))
	am = *J(p.Add(a, v(u(c))+112))
	k = V + base.I32_wrap_i64(am-f)
	if 19 < u(k) {
		goto d
	}
c:
	W = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+496)), 0, 4))) = 127
e:
	w = 1
f:
	m.G0 = c + 144
	return w
a:
	return 0
g:
	w = o
	goto f
h:
	ai = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 88, 8))) = f
	l = *I(p.Add(a, v(u(l0))+4))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(l))+8)) = an + 1
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = ao + base.I64_extend_i32_u(g)
	ap = *J(p.Add(a, v(u(c))+120))
	if r == 0 {
		o = n
		goto i
	}
	aj = Fn61045(m, l0, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto j
	}
	t = n
k:
	o = t
i:
	if u(h) < 2 {
		f = ap
		n = o
		goto b
	}
	goto g
d:
	*I(p.Add(a, v(u(c))+64)) = 0
	X = *I(p.Add(a, v(u(l0))+292))
	Y = Fn61044(m, c, X, f+base.I64_extend_i32_u(k))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, v(u(c))+72)) = b(aa)
	ab = *I(p.Add(a, v(u(c))+28))
	q = ab + k
	r = i(u(Y)>>2) & base.B2i32(u(q) < 16777212)
	if r != 0 {
		goto l
	}
	g = k
m:
	*B(p.Add(a, v(u(c))+75)) = b(g)
	ac = i(u(g) >> 8)
	*B(p.Add(a, v(u(c))+74)) = b(ac)
	ad = i(u(g) >> 16)
	*B(p.Add(a, v(u(c))+73)) = b(ad)
	s = *I(p.Add(a, u(l0)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 8)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	C = 24
	D = 4278190080
	E = 8
	*J(p.Add(a, v(u(c))+76)) = d<<(uint(x)%64) | d&y<<(uint(z)%64) | (d&A<<(uint(C)%64) | d&D<<(uint(E)%64)) | (j(v(d)>>(uint(E)%64))&D | j(v(d)>>(uint(C)%64))&A | (j(v(d)>>(uint(z)%64))&y | j(v(d)>>(uint(x)%64))))
	ae = base.B2i32(u(h) < 2)
	if u(h) < 2 {
		goto n
	}
	*J(p.Add(a, v(u(c))+84)) = -1
o:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 512, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, j, i) i)(m, l0, c+72, 20, f, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto h
	}
	goto e
l:
	g = q
	goto m
n:
	e = *J(p.Add(a, v(u(c))+120))
	F = 56
	G = 65280
	H = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	*J(p.Add(a, v(u(c))+84)) = e<<(uint(F)%64) | e&G<<(uint(H)%64) | (e&K<<(uint(L)%64) | e&N<<(uint(O)%64)) | (j(v(e)>>(uint(O)%64))&N | j(v(e)>>(uint(L)%64))&K | (j(v(e)>>(uint(H)%64))&G | j(v(e)>>(uint(F)%64))))
	goto o
j:
	t = 1
	goto k
}
func Fn61469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, z, d, t, A, h, l, e, C, n, D, E, o, F, c, G i
	var H, q, r, w, K, L, N, O, P, Q, f, g i
	var R, s, S, T, x j
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if y != 1 {
		g = 0
		goto a
	}
	z = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z+544)), 0, 4)))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		e = 0
	}
c:
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if C != 1 {
		goto f
	}
	n = 0
	if d == n {
		g = n
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 436, 1))))
	if D != 1 {
		g = n
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if E != 1 {
		o = 2
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	o = 3
g:
	F = i(*B(p.Add(a, k[30])))
	if F != 1 {
		f = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 4)))
	if u(c) < u(d+1360) {
		goto h
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18695404, 4)))
	*I(p.Add(a, k[31])) = H + 1
	return G
a:
	return g
e:
	if l3 != 2 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9204, 4))) = 99
	return 0
d:
	t = l3 + -3
	if 8 < u(t) {
		h = 0
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11541112, 4)))
	h = A
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9200, 4))) = h
	e = h
	goto c
i:
	if l3 != 0 {
		goto k
	}
	l = 8
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9204, 4))) = l
	e = l
	goto c
k:
	l = 9
	goto l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = e
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = f
	g = l0
	goto a
f:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if Q != 1 {
		f = 0
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	f = 1
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = s
	r = 4
	*I(p.Add(a, v(u(c))+24)) = r
	*I(p.Add(a, v(u(c))+48)) = 18700224
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = w
	*J(p.Add(a, v(u(c))+16)) = s
	*J(p.Add(a, u(c))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c+-128)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = S
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+-112)), 0, 4)))
	*I(p.Add(a, v(u(c))+40)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 11539776, 4)))
	*I(p.Add(a, v(u(c))+120)) = L
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(c))+112)) = T
	x = *J(p.Add(a, v(u(d))+456))
	*J(p.Add(a, v(u(c))+8)) = x
	*J(p.Add(a, v(u(d))+456)) = x + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))))
	*I(p.Add(a, v(u(c))+88)) = q
	*B(p.Add(a, v(u(c))+84)) = b(N)
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	*I(p.Add(a, v(u(c))+128)) = w
	*I(p.Add(a, v(u(c))+80)) = r
	*I(p.Add(a, v(u(c))+76)) = l5
	*I(p.Add(a, v(u(c))+72)) = l4
	*I(p.Add(a, v(u(c))+104)) = O & -4
	P = *I(p.Add(a, v(u(d))+448))
	*I(p.Add(a, v(u(d))+448)) = P + 136
	f = o | r
	goto b
}
func Fn62206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, F, c, G, o, q, r, d, H, s, J, t, K, L, f, w i
	var N, O, P, e, g, x, y, z, Q, R, A, S, T, C, V, W i
	var X, Y, D, Z, E, aa, h, ab, l, ac, ad i
	var ae, af j
	_, _, _ = L, V, aa
	n = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+16)) = l1
	G = *I(p.Add(a, v(u(l0))+36))
	if G < n {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
e:
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4588, 4)))
	*I(p.Add(a, v(u(o))+v(k[32]))) = q + 1
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	if q != 0 {
		f = r
		goto f
	}
	d = Fn9012(m, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 1324
	*I(p.Add(a, v(u(d))+4)) = 515311
	*I(p.Add(a, u(d))) = 17820884
	s = 17820884
	J = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if J&15 != 0 {
		goto g
	}
	t = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if K == t {
		goto h
	}
g:
	L = Fn9547(m, s, 0)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+12)) = d
	f = d
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3752, 4)))
	if w != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	N = *I(p.Add(a, v(u(l0))+12))
	h = N
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4588, 4)))
	*I(p.Add(a, v(u(h))+v(k[32]))) = ab + -1
	l = 1
b:
	if f == 0 {
		goto k
	}
	ac = Fn12971(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	Fn9018(m, ac, 12)
	a = m.M
k:
	m.G0 = c + 16
	return l
d:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto e
l:
	Y = 1
	*B(p.Add(a, v(u(l0))+v(k[33]))) = b(Y)
	D = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4588, 4)))
	*I(p.Add(a, v(u(D))+v(k[32]))) = Z + -1
	E = *I(p.Add(a, v(u(c))+8))
	if E == 0 {
		l = z
		goto b
	}
	aa = Fn9550(m, E+3128)
	a = m.M
	l = z
	goto b
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn62204(m, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
c:
	return 0
i:
	*I(p.Add(a, v(u(l0))+28)) = w
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+8, O, l0+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+4)) = e
	g = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		h = g
		goto j
	}
	if e != g {
		goto m
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 3084, 4)))
	if x != 0 {
		y = x
		goto n
	}
m:
	y = e + 2024
n:
	z = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 211252, 4)))
	R = *I(p.Add(a, v(u(l0))+v(k[34])))
	if R < 0 {
		goto o
	}
	A = l0 + 211252
p:
	Fn62189(m, l0, e, A, y, 9359917, 0, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto l
	}
	T = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if C == 0 {
		goto q
	}
	V = Fn9550(m, C+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = 0
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
o:
	A = Q
	goto p
}
func Fn63923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, c, n, Z, aa, ab, o, ac, C, k, D, ad, ae, af, E i
	var ag, F, ah, q, r, G, ai, K, L, aj, ak, N, al, O, P, Q i
	var R, S, am, an, ao, ap, aq, ar, as, at, au, av, s, aw, ax, ay i
	var az, aA, aB, aC, aD, t, aE, aF, aG, l, T, aH, aI, aJ, w, aK i
	var aL, aM, aN, aO, aP, aQ, x, aR, aS, aT, aU, aV, aW, aX, aY, y i
	var aZ, a0, a1, a2, a3, V, W, X, a4, a5, a6, a7, a8, a9, ba, bb i
	var Y i
	var d, bc, bd, e, be, bf, f, bg, bh, bi, g, bj, bk, bl j
	_, _, _ = ap, aW, a2
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if A == z {
		goto h
	}
	c = A
	n = l3 + 4
i:
	if l4 == 0 {
		goto j
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	C = Z
k:
	switch C & 65535 {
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
	case 5:
		goto q
	case 6:
		goto r
	default:
	}
a:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if Y != 0 {
		c = Y
		n = n + 4
		goto i
	}
h:
	return 0
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(o)>>3))), 0, 1))))
	if i(u(ac)>>(uint(o&7)%32))&1 == 0 {
		goto a
	}
	C = o
	goto k
f:
	V = 0
	W = *I(p.Add(a, v(u(c))+12))
	if W == V {
		goto s
	}
	X = W + V
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	a6 = a4 | a5
	*B(p.Add(a, u(X))) = b(a6)
t:
	goto a
r:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 168, 4)))
	if y == 0 {
		goto f
	}
	aZ = Fn9478(m, y)
	a = m.M
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 24, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i, i) i)(m, c, y, aZ, 16044356)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto g
	}
	goto a
q:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bl = j(*U(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4))))
	aU = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 32, 4)))
	aW = m.T0[aV].(func(*base.Module, i, j, i) i)(m, c, bl, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	goto a
p:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if aM != 1 {
		goto f
	}
	aN = *I(p.Add(a, v(u(l0))+20))
	bi = j(*U(p.Add(a, base.MemoryEA(m, v(u(aN)), 12, 4))))
	g = j(v(bi)>>12) & 1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aO + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	default:
	case 7:
		goto y
	}
b:
	goto a
o:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	T = 2
	f = base.I64_extend_i32_u(l<<3&16 | l&1 | i(u(l)>>(uint(T)%32))&T | i(u(l)>>4)&12 | i(u(l)>>7)&32)
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aH + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
	case 7:
		goto D
	}
c:
	goto a
n:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	if ay != 1 {
		goto f
	}
	az = *I(p.Add(a, v(u(l0))+20))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 5, 1))))
	if aA != 0 {
		goto E
	}
	e = 2
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aB + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	case 7:
		goto K
	}
d:
	goto a
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 1))))
	if as != 0 {
		goto L
	}
	d = 2
M:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch at + -1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	case 7:
		goto R
	}
e:
	goto a
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	D = k + 24
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	if ad != 0 {
		goto S
	}
	K = k + 24
	L = D
T:
	Q = K
	R = L
	S = 128
U:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q+S)), 0, 4)))
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, c, R, am, 16044356)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	goto a
V:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 164, 4)))
	ak = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ak+384)), 0, 4)))
	if N != 0 {
		goto W
	}
	O = 0
X:
	if u(O+-1) < u(aj) {
		goto Y
	}
	P = 128
Z:
	Q = G
	R = q
	S = P
	goto U
S:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 164, 4)))
	af = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	if E != 0 {
		goto aa
	}
	F = 0
ab:
	ah = *I(p.Add(a, v(u(k))+156))
	if u(F+-1) < u(ae) {
		goto ac
	}
	q = D
ad:
	r = *I(p.Add(a, v(u(l0))+20))
	G = r + 24
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	if ai != 0 {
		goto V
	}
	K = G
	L = q
	goto T
aa:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1968, 4)))
	F = ag
	goto ab
ac:
	q = ah
	goto ad
W:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1968, 4)))
	O = al
	goto X
Y:
	P = 136
	goto Z
g:
	return 0
L:
	d = 1
	goto M
R:
	ax = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = d
	goto e
Q:
	aw = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = u(d)
	goto e
P:
	s = *I(p.Add(a, v(u(c))+4))
	bc = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(bc)
	bd = j(v(d) >> 8)
	*B(p.Add(a, v(u(s))+1)) = b(bd)
	*B(p.Add(a, u(s))) = b(d)
	goto e
O:
	av = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))) = h(d)
	goto e
N:
	au = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(d)
	goto e
E:
	e = 1
	goto F
K:
	aF = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = e
	goto d
J:
	aE = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = u(e)
	goto d
I:
	t = *I(p.Add(a, v(u(c))+4))
	be = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(be)
	bf = j(v(e) >> 8)
	*B(p.Add(a, v(u(t))+1)) = b(bf)
	*B(p.Add(a, u(t))) = b(e)
	goto d
H:
	aD = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))) = h(e)
	goto d
G:
	aC = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(e)
	goto d
D:
	aL = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = f
	goto c
C:
	aK = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = u(f)
	goto c
B:
	w = *I(p.Add(a, v(u(c))+4))
	bg = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))) = b(bg)
	bh = j(v(f) >> 8)
	*B(p.Add(a, v(u(w))+1)) = b(bh)
	*B(p.Add(a, u(w))) = b(f)
	goto c
A:
	aJ = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 2))) = h(f)
	goto c
z:
	aI = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))) = b(f)
	goto c
y:
	aS = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = g
	goto b
x:
	aR = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = u(g)
	goto b
w:
	x = *I(p.Add(a, v(u(c))+4))
	bj = j(v(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))) = b(bj)
	bk = j(v(g) >> 8)
	*B(p.Add(a, v(u(x))+1)) = b(bk)
	*B(p.Add(a, u(x))) = b(g)
	goto b
v:
	aQ = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 2))) = h(g)
	goto b
u:
	aP = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(g)
	goto b
s:
	a7 = i(*B(p.Add(a, v(u(c))+16)))
	if a7 != 1 {
		goto ae
	}
	a8 = 1
	*B(p.Add(a, v(u(c))+17)) = b(a8)
	a9 = m.G1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+384)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = bb
ae:
	goto t
}
func Fn64390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, l, n, A, B, o, C, c, D, q, r, E, F, G, H i
	var J, K, L, N, O, d, P, Q, R, T, U, V, W, X, Y, s i
	var t, w, f, g, Z, aa, x, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var h, ak, e i
	var al, am, y j
	_, _ = Z, af
	z = m.G0
	b = z - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if n != 0 {
		o = n
		goto f
	}
e:
	A = m.G1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	o = B
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 6208, 4)))
	c = Fn9646(m, b+4, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	q = C&16383*192 + 18744832
	r = Fn64391(m, q, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
h:
	if r != 0 {
		goto i
	}
	e = 155
c:
	m.G0 = b + 16
	return e
d:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 9264, 4)))
	*I(p.Add(a, v(u(h))+v(k[35]))) = ak + -1
	e = 0
	goto c
j:
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	h = aj
	goto d
b:
	w = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if w == 0 {
		goto k
	}
	m.ExcPending = 1
a:
	return 0
g:
	F = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if O == r {
		e = 138
		goto c
	}
	d = Fn9646(m, b+4, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn64385(m, q, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto m
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
n:
	s = *I(p.Add(a, v(u(l0))+8))
	if s == 0 {
		goto o
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	if t != 0 {
		h = t
		goto d
	}
o:
	goto j
m:
	R = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto p
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
k:
	f = i(y)
	m.G0 = b
	g = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 11577220
	*I(p.Add(a, u(g))) = 0
	Z = Fn9026(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if x != 2 {
		goto q
	}
	ab = Fn9042(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ad
	goto c
q:
	if x != 1 {
		goto r
	}
	af = Fn9042(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = 128
	goto c
r:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn64554(m *base.Module) {
	a := m.M
	var L, c, N, b, O, P, h, C, f, Q, D, d, E, l, R, S i
	var T, F, e, U, n, o, V, W, q, r, X, s, G, g, H, t i
	var K, w, Y, x, y, Z, z, A, aa, ab, ac, ad, ae, af, ag, ah i
	var ai j
	_, _, _ = aa, ad, af
	L = m.G0
	c = L - 32
	m.G0 = c
	N = base.AtomicLoad32_8u(m, i(0), i(23987728))
	if N != 0 {
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = 0
	C = Fn64572(m, P, 65536, h, h)
	a = m.M
	if C == h {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 2
g:
	f = 0
	Q = *I(p.Add(a, u(b)))
	D = Fn64572(m, Q, 2, f, f)
	a = m.M
	if D == f {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 13360
h:
	d = f
i:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if E == 47 {
		goto d
	}
	if E == 92 {
		goto d
	}
	d = d + -1
	goto i
c:
	m.G0 = c + 32
	return
a:
	return
d:
	l = 0
	if d != -6 {
		e = l
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if R != 112 {
		e = l
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[38]))), 0, 1))))
	if S != 108 {
		e = l
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[39]))), 0, 1))))
	if T == 95 {
		goto j
	}
	F = 0
k:
	e = F
b:
	if e == 0 {
		goto e
	}
	U = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, U, 512, n, n)
	a = m.M
	if o == n {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	V = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = V
e:
	W = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, W, 1024, q, q)
	a = m.M
	if r == q {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 28
	*I(p.Add(a, u(r))) = 441589
l:
	X = *I(p.Add(a, u(b)))
	s = 0
	G = Fn64572(m, X, 128, s, s)
	a = m.M
	if G == s {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 100
m:
	g = 46
n:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[40]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	t = -1
	K = g + t
	if K != t {
		g = K
		goto n
	}
	w = t
o:
	Y = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, Y, 64, x, x)
	a = m.M
	if y == x {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 45 - w
	*I(p.Add(a, u(y))) = w + 516803
p:
	Z = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, Z, 256, z, z)
	a = m.M
	if A == z {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 50
	*I(p.Add(a, u(A))) = 350246
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 441722
	*I(p.Add(a, u(c))) = 441596
	aa = Fn15986(m, b, 13360, 465051, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto r
	}
	af = Fn9629(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 1
	base.AtomicStore32_8(m, i(0), i(23987728), ah)
	goto c
j:
	F = 305676
	goto k
r:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn9629(m, b)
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
f:
	w = g
	goto o
}
func Fn64671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, G, c, H, K, L, n, r, N, s, t, e, d, k, w, f i
	var O, P, Q, R, x, y, o, S, T, V, W, X, Y, Z, g, h i
	var l, z, aa, ab, A, ac, C, D i
	var E, ad, ae, af, ag, ah, F j
	_ = T
	q = 0
	G = m.G0
	c = G - 64
	m.G0 = c
	base.MemoryFill(m, c+8, i(0), i(56))
	if l1 == 0 {
		n = q
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if H != 5 {
		n = q
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = K
	L = *I(p.Add(a, v(u(l1))+32))
	n = L
c:
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if r <= N {
		goto f
	}
	D = 0
g:
	m.G0 = c + 64
	return D
f:
	s = c + 44
	t = 0
	e = n
	d = l1 + 76
	E = 0
	k = t
	w = t
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
	if 65535 < f {
		goto i
	}
	if f == 2 {
		goto j
	}
	if f == 512 {
		goto k
	}
	if f != 8192 {
		h = e
		l = k
		goto b
	}
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))))
	*J(p.Add(a, v(u(c))+16)) = ad
	g = e
a:
	h = g
	l = k + 1
b:
	F = E | base.I64_extend_i32_u(f)
	z = w + 1
	aa = *I(p.Add(a, v(u(l1))+48))
	if z < aa {
		e = h
		d = d + 32
		E = F
		k = l
		w = z
		goto h
	}
	if F&524288 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if ab != 0 {
		A = h
		goto l
	}
d:
	*I(p.Add(a, v(u(c))+24)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 86
	A = 1504558
l:
	ac = Fn64667(m, c+8, A)
	a = m.M
	if ac != 0 {
		goto m
	}
	C = l
n:
	D = C
	goto g
o:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = Fn64578(m, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	*J(p.Add(a, v(u(c))+8)) = ah
	g = e
	goto a
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = 6
	if u(x) < u(y) {
		goto p
	}
	o = y
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = o
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	T = Fn9466(m, s, S, o)
	a = m.M
	V = *I(p.Add(a, v(u(c))+52))
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+V)), 0, 1))) = b(W)
	g = e
	goto a
r:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 8)))
	*U(p.Add(a, v(u(c))+24)) = u(ag)
	g = e
	goto a
j:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 8)))
	*U(p.Add(a, u(c))) = u(af)
	Q = Fn9423(m, c+28, 10, 50433, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = Q
	g = e
	goto a
i:
	if 2097151 < f {
		goto s
	}
	if f == 65536 {
		goto r
	}
	if f != 524288 {
		h = e
		l = k
		goto b
	}
	if e != 0 {
		g = e
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	g = P
	goto a
s:
	if f == 2097152 {
		goto o
	}
	if f != 8388608 {
		h = e
		l = k
		goto b
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ae
	g = e
	goto a
e:
	return 0
p:
	o = x
	goto q
m:
	C = 0
	goto n
}
func Fn64812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, h, k, f, d, l, e, C, n, D, E, F, o, G, H i
	var g, J, q, K, L, r, N, s, O, P, Q, R, S, t, T, V i
	var W, X, Y, Z, w, aa, ab, ac, ad, ae, x, y, z, af, ag, ah i
	var ai, aj j
	_, _, _ = P, S, W
	A = m.G0
	c = A - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = f
	g = f
b:
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(J)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if q == 0 {
		goto d
	}
	m.T0[q].(func(*base.Module, i))(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
d:
	if l1 == 0 {
		goto f
	}
	r = 17708308
	N = i(*B(p.Add(a, base.MemoryEA(m, 17708308, 0, 1))))
	if N&15 != 0 {
		goto g
	}
	s = 0
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if O == s {
		goto h
	}
g:
	P = Fn9547(m, r, 0)
	a = m.M
h:
	Q = 0
	R = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770598, 1))))
	S = Fn9550(m, 17708308)
	a = m.M
	t = 1
	if R&t == Q {
		x = d
		y = t
		goto i
	}
f:
	T = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 28209
	W = Fn26360(m, V, c+24, 10, 8, c+4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
	ad = *I(p.Add(a, v(u(c))+16))
	ae = i(*B(p.Add(a, v(u(c))+20)))
	x = ad
	y = ae
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if z == 0 {
		goto k
	}
	af = *I(p.Add(a, v(u(c))+4))
	m.T0[z].(func(*base.Module, i))(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto l
	}
k:
	m.G0 = c + 32
	return y & 1
c:
	e = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	n = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = e
	if n == 0 {
		g = e
		goto b
	}
	D = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+4)) = D
	g = e
	goto b
a:
	return 0
m:
	F = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto n
	}
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
o:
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
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if w == 0 {
		goto p
	}
	aa = *I(p.Add(a, v(u(c))+4))
	m.T0[w].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
q:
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
l:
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
}
func Fn64924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, c, D, E, F, d, G, H, J, K, e, f, L, N, O i
	var P, g, h, Q, R, S, T, l, n, U, V, W, X, o, q, Y i
	var Z, aa, ab, r, s, ac, ad, ae, af, t, w, ag, ah, ai, aj, x i
	var y, ak, al, am, an, ao, z, ap, aq, ar, as, at, A, B, au, av i
	var aw, ax, ay i
	var az j
	_, _, _, _, _, _, _, _, _, _ = J, O, S, W, aa, ae, ai, am, ar, aw
	C = m.G0
	b = C - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, 275229, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = 0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto d
	}
	G = *I(p.Add(a, k[6]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	e = 0
	*I(p.Add(a, u(l0))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == e {
		goto e
	}
	L = *I(p.Add(a, k[6]))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	g = 0
	*I(p.Add(a, u(l1))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if h == g {
		goto f
	}
	Q = *I(p.Add(a, k[6]))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	l = 0
	*I(p.Add(a, u(l2))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == l {
		goto g
	}
	U = *I(p.Add(a, k[6]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	o = 0
	*I(p.Add(a, u(l3))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q == o {
		goto h
	}
	Y = *I(p.Add(a, k[6]))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	r = 0
	*I(p.Add(a, u(l4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if s == r {
		goto i
	}
	ac = *I(p.Add(a, k[6]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	t = 0
	*I(p.Add(a, u(l5))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if w == t {
		goto j
	}
	ag = *I(p.Add(a, k[6]))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	x = 0
	*I(p.Add(a, u(l6))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if y == x {
		goto k
	}
	ak = *I(p.Add(a, k[6]))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
k:
	A = 0
	*I(p.Add(a, u(l7))) = A
	B = *I(p.Add(a, v(u(b))+8))
	if B == A {
		goto l
	}
	au = *I(p.Add(a, v(u(b))+12))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto m
	}
l:
	m.G0 = b + 16
	return
b:
	return
a:
	ao = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if z == 0 {
		goto n
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65636(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, d, Y, e, Z, D, aa, ab, ac, ad, j, f, ae, E, F i
	var G, n, J, k, t, af, K, L, o, ag, ah, q, ai, w, x, y i
	var z, N, aj, O, P, Q, R, A, g, ak, al, S, r, T, U, V i
	var s, l, W, am, C i
	X = m.G0
	c = X - 1856
	m.G0 = c
	d = Fn65637(m, l0, 5, l1, c+1852, c+1848, c+1844, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1852, 4)))
	if e != 9999 {
		goto f
	}
	if u(d) < u(c) {
		goto g
	}
	if u(d) < u(c+1840) {
		goto h
	}
g:
	Fn9058(m, d)
	a = m.M
h:
	Z = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(Z)
	D = 1
	if l4 == 0 {
		C = D
		goto b
	}
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aa)
	C = D
b:
	m.G0 = c + 1856
	return C
e:
	return 0
f:
	ab = *I(p.Add(a, v(u(c))+1844))
	ac = *I(p.Add(a, v(u(c))+1848))
	if ac == 0 {
		j = l3
		goto i
	}
	ad = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ad)
	j = l3 + 1
i:
	f = ab - d
	if 0 < e {
		n = j
		goto c
	}
	ae = 11824
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(ae)
	E = j + 2
	if e <= -1 {
		goto j
	}
	n = E
c:
	J = 1
	if f < J {
		w = e
		x = n
		y = J
		goto k
	}
	k = n
	t = 0
l:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(af)
	K = 1
	L = k + K
	o = t + K
	ag = *I(p.Add(a, v(u(c))+1852))
	if o != ag {
		q = L
		goto d
	}
	if f <= o {
		q = L
		goto d
	}
	ah = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(ah)
	q = k + 2
d:
	if f != o {
		k = q
		t = o
		goto l
	}
	ai = *I(p.Add(a, v(u(c))+1852))
	w = ai
	x = q
	y = f + 1
k:
	if w < y {
		A = w
		g = x
		goto m
	}
	z = x
	N = y + -1
n:
	aj = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aj)
	O = 1
	P = z + O
	Q = N + O
	R = *I(p.Add(a, v(u(c))+1852))
	if Q < R {
		z = P
		N = Q
		goto n
	}
	A = R
	g = P
m:
	if l1 < 1 {
		l = g
		goto a
	}
	if l2 != 0 {
		l = g
		goto a
	}
	if A < f {
		S = A
		r = g
		goto o
	}
	ak = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(ak)
	al = *I(p.Add(a, v(u(c))+1852))
	S = al
	r = g + 1
o:
	T = f - S
	U = 0
	if U < T {
		goto p
	}
	V = U
q:
	s = l1 - V
	if s < 1 {
		l = r
		goto a
	}
	if s == 0 {
		goto r
	}
	base.MemoryFill(m, r, i(48), s)
r:
	l = r + s
a:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(W)
	if l4 == W {
		goto s
	}
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(am)
s:
	if u(d) < u(c) {
		goto t
	}
	if u(d) < u(c+1840) {
		goto u
	}
t:
	Fn9058(m, d)
	a = m.M
u:
	C = l - l3
	goto b
j:
	F = 0
	G = F - e
	if G == F {
		goto v
	}
	base.MemoryFill(m, E, i(48), G)
v:
	n = j - e + 2
	goto c
p:
	V = T
	goto q
}
func Fn65783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a7, h, a8, a9, ba, bb, U, j, b, r, w, x, y, bc, bd, V i
	var be, z, d, c, s, bf, bg, bh, t, W, X, Y, A, C, Z, aa i
	var bi, bj, ab, ac, ad, D, bk, E, ae, l, af, ag, ah, ai, bl, e i
	var bm, bn, F, aj, ak, al, am, G, J, an, ao, ap, bo, bp, aq, ar i
	var bq, as, n, K, at, br, au, av, aw, ax, ay, az, bs, f, bt, bu i
	var L, aA, aB, aC, aD, N, O, aE, aF, aG, bv, bw, aH, aI, bx, aJ i
	var o, P, aK, by, bz, aL, aM, aN, aO, aP, aQ, bA, g, bB, bC, Q i
	var aR, aS, aT, aU, R, S, aV, aW, aX, bD, bE, aY, aZ, bF, a0, q i
	var T, a1, bG, bH, a2, a3, a4, a5, bI, a6 i
	_, _, _ = bm, bt, bB
	a7 = m.G0
	h = a7 - 16
	m.G0 = h
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2152, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2156, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2384, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2388, 4)))
	U = Fn65757(m, l0, a8, a9, l1+192, l1+3500, ba, bb)
	a = m.M
	if 4294967176 < u(U) {
		a6 = U
		goto f
	}
	j = *I(p.Add(a, v(u(l1))+2388))
	b = *I(p.Add(a, v(u(l1))+2384))
	r = *I(p.Add(a, v(u(l1))+2156))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3500, 4)))
	be = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 255
	d = be - z
	c = (bd - bc) >> 3
	switch V {
	case 0:
		l = d
		goto a
	case 1:
		goto g
	case 2, 3:
		goto h
	default:
	}
	l = 0
a:
	if 32511 < u(c) {
		goto i
	}
	af = 3
j:
	if 127 < u(c) {
		goto k
	}
	ag = 2
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3640, 4)))
	ai = 0
	bl = m.G0
	e = bl - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 31
	bm = Fn65809(m, b, e+12, y, c, b, j)
	a = m.M
	switch ah {
	case 0:
		goto m
	case 1:
		n = ai
		goto b
	default:
	}
	if ah&-2 != 2 {
		n = ai
		goto b
	}
	bq = *I(p.Add(a, v(u(e))+12))
	as = Fn65819(m, r+1032, b, bq)
	a = m.M
	if 4294967176 < u(as) {
		goto n
	}
	n = as
b:
	if c == 0 {
		aw = n
		goto o
	}
	K = y
	at = n
p:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	au = at + br
	av = K + 1
	if u(av) < u(y+c) {
		K = av
		at = au
		goto p
	}
	aw = au
o:
	ax = i(u(aw) >> 3)
q:
	m.G0 = e + 16
	ay = *I(p.Add(a, v(u(l1))+3636))
	az = 0
	bs = m.G0
	f = bs - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 35
	bt = Fn65809(m, b, f+12, x, c, b, j)
	a = m.M
	switch ay {
	case 0:
		goto r
	case 1:
		o = az
		goto c
	default:
	}
	if ay&-2 != 2 {
		o = az
		goto c
	}
	bx = *I(p.Add(a, v(u(f))+12))
	aJ = Fn65819(m, r+3256, b, bx)
	a = m.M
	if 4294967176 < u(aJ) {
		goto s
	}
	o = aJ
c:
	if c == 0 {
		aN = o
		goto t
	}
	P = x
	aK = o
u:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by+i(k[41]))), 0, 1))))
	aL = aK + bz
	aM = P + 1
	if u(aM) < u(x+c) {
		P = aM
		aK = aL
		goto u
	}
	aN = aL
t:
	aO = i(u(aN) >> 3)
v:
	m.G0 = f + 16
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3644, 4)))
	aQ = 0
	bA = m.G0
	g = bA - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 52
	bB = Fn65809(m, b, g+12, w, c, b, j)
	a = m.M
	switch aP {
	case 0:
		goto w
	case 1:
		q = aQ
		goto d
	default:
	}
	if aP&-2 != 2 {
		q = aQ
		goto d
	}
	bF = *I(p.Add(a, v(u(g))+12))
	a0 = Fn65819(m, r+1804, b, bF)
	a = m.M
	if 4294967176 < u(a0) {
		goto x
	}
	q = a0
d:
	if c == 0 {
		a4 = q
		goto y
	}
	T = w
	a1 = q
z:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+i(k[42]))), 0, 1))))
	a2 = a1 + bH
	a3 = T + 1
	if u(a3) < u(w+c) {
		T = a3
		a1 = a2
		goto z
	}
	a4 = a2
y:
	a5 = i(u(a4) >> 3)
A:
	m.G0 = g + 16
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3784, 4)))
	a6 = af + ag + l + ax + aO + a5 + bI
f:
	m.G0 = h + 16
	return a6
h:
	s = h + 12
	if b&3 == 0 {
		goto B
	}
	t = -1
e:
	if 4294967176 < u(t) {
		l = d
		goto a
	}
	if 1023 < u(d) {
		goto C
	}
	W = 3
D:
	X = 0
	Y = *I(p.Add(a, v(u(h))+12))
	if Y < X {
		D = X
		goto E
	}
	A = r + 4
	C = b
	Z = 0
	aa = Y + 1
F:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ab = bi*bj + Z
	ac = 4
	ad = aa + -1
	if ad != 0 {
		A = A + ac
		C = C + ac
		Z = ab
		aa = ad
		goto F
	}
	D = i(u(ab) >> 3)
E:
	if V != 2 {
		E = D
		goto G
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3632, 4)))
	E = bk + D
G:
	if u(d) < 256 {
		goto H
	}
	ae = E + 6
I:
	l = W + base.B2i32(16383 < u(d)) + ae
	goto a
g:
	l = 1
	goto a
B:
	if !(4096 <= u(j)) {
		t = -66
		goto e
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if !(254 < u(bf)) {
		bg = Fn65810(m, b, s, z, d, 1, b)
		a = m.M
		t = bg
		goto e
	}
	*I(p.Add(a, u(s))) = 255
	bh = Fn65809(m, b, s, z, d, b, j)
	a = m.M
	t = bh
	goto e
C:
	W = 4
	goto D
H:
	ae = E
	goto I
i:
	af = 4
	goto j
k:
	ag = 3
	goto l
n:
	ax = c * 10
	goto q
m:
	bn = *I(p.Add(a, v(u(e))+12))
	F = 1
	aj = bn + F
	if u(F) < u(aj) {
		goto J
	}
	ak = F
K:
	al = ak
	am = 0
	G = 14722912
	J = b
L:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if an == 65535 {
		goto M
	}
	ao = an
N:
	ap = 2
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_extend16_s(ao)<<3<<(uint(ap)%32))), 14726176, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	aq = bo*bp + am
	ar = al + -1
	if ar != 0 {
		al = ar
		am = aq
		G = G + ap
		J = J + 4
		goto L
	}
	n = i(u(aq) >> 8)
	goto b
J:
	ak = aj
	goto K
M:
	ao = 1
	goto N
s:
	aO = c * 10
	goto v
r:
	bu = *I(p.Add(a, v(u(f))+12))
	L = 1
	aA = bu + L
	if u(L) < u(aA) {
		goto O
	}
	aB = L
P:
	aC = aB
	aD = 0
	N = 14722832
	O = b
Q:
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if aE == 65535 {
		goto R
	}
	aF = aE
S:
	aG = 2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_extend16_s(aF)<<2<<(uint(aG)%32))), 14726176, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aH = bv*bw + aD
	aI = aC + -1
	if aI != 0 {
		aC = aI
		aD = aH
		N = N + aG
		O = O + 4
		goto Q
	}
	o = i(u(aH) >> 8)
	goto c
O:
	aB = aA
	goto P
R:
	aF = 1
	goto S
x:
	a5 = c * 10
	goto A
w:
	bC = *I(p.Add(a, v(u(g))+12))
	Q = 1
	aR = bC + Q
	if u(Q) < u(aR) {
		goto T
	}
	aS = Q
U:
	aT = aS
	aU = 0
	R = 14722976
	S = b
V:
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if aV == 65535 {
		goto W
	}
	aW = aV
X:
	aX = 2
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_extend16_s(aW)<<2<<(uint(aX)%32))), 14726176, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aY = bD*bE + aU
	aZ = aT + -1
	if aZ != 0 {
		aT = aZ
		aU = aY
		R = R + aX
		S = S + 4
		goto V
	}
	q = i(u(aY) >> 8)
	goto d
T:
	aS = aR
	goto U
W:
	aW = 1
	goto X
}
func Fn65820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var b1, b, aJ, b2, aK, Z, aL, aM, aa, ab, aN, aO, aP, aQ, aR, b3 i
	var b4, aS, aT, ac, b5, b6, x, l, aU, ad, ae, aV, af, aW, aX, aY i
	var aZ, a0, ag, a1, a2, a3, ah, a4, a5, ai, a6, aj, ak, al, a7, am i
	var a8, d, a9, c, ba, bb, bc, an, bd, y, ao, ap, n, z, A, B i
	var aq, C, b7, be, ar, bf, o, D, b8, bg, bh, q, as, E, bi, bj i
	var bk, bl, bm, at, F, g, G, bn, J, b9, ca, cb, e, k, bo, K i
	var au, cc, cd, L, N, av, bp, O, ce, bq, br, P, r, bs, aw, s i
	var bt, ax, ay, az, t, bu, Q, cf, bv, aA, bw, bx, cg, ch, R, aB i
	var by, bz, bA, ci, aC, bB, S, bC, aD, cj, ck, bD, cl, V, W, bE i
	var bF, bG, cm, aE, bH, aF, bI, bJ, aG, bK, bL, aH, bM, bN, bO, bP i
	var cn, bQ, bR, bS, bT, bU, w i
	var co, f, bV, X, cp, aI, bW, cq, Y, bX, cr, bY, bZ, b0 j
	_, _ = b8, cf
	b1 = m.G0
	b = b1 - 624
	m.G0 = b
	if l3 != l4 {
		goto n
	}
	aJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aJ
	w = base.B2i32(2 < u(l3)) | base.B2i32(l9 == aJ)
b:
	m.G0 = b + 624
	return w
n:
	if 3 < u(l10) {
		goto o
	}
	if l9 == 0 {
		goto d
	}
	if 999 < u(l4) {
		goto p
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b2 == 2 {
		w = 3
		goto b
	}
p:
	if u(l4) < u(i(u((10-l10)<<(uint(l8)%32))>>3)) {
		goto e
	}
	if u(i(u(l4)>>(uint(l8+-1)%32))) <= u(l3) {
		goto d
	}
e:
	bU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = bU
	w = bU
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	w = 2
	goto b
o:
	aK = -1
	if l9 == 0 {
		ac = aK
		goto q
	}
	Z = 1
	aL = l2 + Z
	if u(Z) < u(aL) {
		goto r
	}
	aM = Z
s:
	aa = l1
	ab = l7
	aN = 0
	aO = aM
t:
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	if aP == 65535 {
		goto u
	}
	aQ = aP
v:
	aR = 2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_extend16_s(aQ)<<(uint(8-l8)%32)<<(uint(aR)%32))), 14726176, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aS = b3*b4 + aN
	aT = aO + -1
	if aT != 0 {
		aa = aa + 4
		ab = ab + aR
		aN = aS
		aO = aT
		goto t
	}
	ac = i(u(aS) >> 8)
q:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b5 == 0 {
		ah = aK
		goto w
	}
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l6)), 2, 2))))
	if u(b6) < u(l2) {
		a2 = -1
		goto f
	}
	x = 1
	l = i(*H(p.Add(a, u(l6))))
	if l != 0 {
		goto x
	}
	aU = x
y:
	ad = aU<<2 + l6 + 8
	ae = l1
	aV = l2 + x
	af = 0
z:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aW == 0 {
		ag = af
		goto g
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aY = i(u(aX)>>16) + 1
	aZ = 8
	a0 = aY<<(uint(aZ)%32) - i(u(aY<<24-i(j(aX)+j(x<<(uint(l)%32)))<<(uint(aZ)%32))>>(uint(l)%32))
	if u(a0) < u(l<<8+256) {
		goto A
	}
	a3 = -1
B:
	ah = a3
w:
	a4 = 32 - base.I32_clz(l4)
	a5 = 33 - base.I32_clz(l2)
	if u(a4) < u(a5) {
		goto C
	}
	ai = a5
D:
	a6 = 29 - base.I32_clz(l4+-1)
	if l5 != 0 {
		goto E
	}
	aj = 11
F:
	if u(a6) < u(aj) {
		goto G
	}
	ak = aj
H:
	if u(ak) < u(ai) {
		goto I
	}
	al = ak
J:
	a7 = 5
	if u(a7) < u(al) {
		goto K
	}
	am = a7
L:
	a8 = 12
	if u(am) < u(a8) {
		goto M
	}
	d = a8
N:
	a9 = -1
	if d != 0 {
		goto O
	}
	c = 11
P:
	if u(c) < 5 {
		V = a9
		goto c
	}
	if u(c) <= 12 {
		goto Q
	}
	W = -44
h:
	if 4294967176 < u(W) {
		bH = W
		goto R
	}
	bE = 512
	if u(d) <= 12 {
		goto S
	}
	aE = -44
i:
	bH = aE
R:
	aF = 1
	bI = l2 + aF
	if u(aF) < u(bI) {
		goto T
	}
	bJ = aF
U:
	aG = l1
	bK = 0
	bL = bJ
V:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	bM = aH << 8
	bN = base.I32_div_u_s(bM, l4)
	if u(bM) < u(l4) {
		goto W
	}
	bO = bN
X:
	if aH != 0 {
		goto Y
	}
	bP = bN
Z:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<2)), 14726176, 4)))
	bQ = cn*aH + bK
	bR = bL + -1
	if bR != 0 {
		aG = aG + 4
		bK = bQ
		bL = bR
		goto V
	}
	bS = 3
	bT = i(u(bQ)>>8) + bH<<(uint(bS)%32)
	if u(ah) < u(ac) {
		goto aa
	}
	if u(ac) <= u(bT) {
		goto e
	}
aa:
	if u(ah) <= u(bT) {
		w = bS
		goto b
	}
	goto d
r:
	aM = aL
	goto s
u:
	aQ = 1
	goto v
f:
	a3 = a2
	goto B
x:
	aU = x << (uint(l+-1) % 32)
	goto y
ab:
	a2 = i(u(ag) >> 8)
	goto f
g:
	a1 = aV + -1
	if a1 != 0 {
		ad = ad + 8
		ae = ae + 4
		aV = a1
		af = ag
		goto z
	}
	goto ab
A:
	ag = a0*aW + af
	goto g
C:
	ai = a4
	goto D
E:
	aj = l5
	goto F
G:
	ak = a6
	goto H
I:
	al = ai
	goto J
K:
	am = al
	goto L
M:
	d = am
	goto N
c:
	W = V
	goto h
O:
	c = d
	goto P
Q:
	ba = 32 - base.I32_clz(l4)
	bb = 33 - base.I32_clz(l2)
	if u(ba) < u(bb) {
		goto ac
	}
	bc = bb
ad:
	if u(c) < u(bc) {
		V = a9
		goto c
	}
	if 2047 < u(l4) {
		goto ae
	}
	an = 1
af:
	bd = i(u(l4) >> (uint(c) % 32))
	co = base.I64_div_u_s(j(4611686018427387904), base.I64_extend_i32_u(l4))
	f = base.I64_extend_i32_u(62 - c)
	y = 0
	ao = i(1) << (uint(c) % 32)
	ap = l1
	n = b
	z = ao
	A = y
	B = y
	aq = y
ag:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if C == l4 {
		V = y
		goto c
	}
	if C != 0 {
		goto ah
	}
	b7 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(b7)
	q = z
	as = A
	E = B
j:
	bi = aq + 1
	if u(bi) <= u(l2) {
		ap = ap + 4
		n = n + 2
		z = q
		A = as
		B = E
		aq = bi
		goto ag
	}
	bj = 1
	bk = b + E<<(uint(bj)%32)
	bl = i(*T(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 2))))
	if 0-q < bl>>(uint(bj)%32) {
		goto ai
	}
	bm = i(u(l4*3) >> (uint(c+1) % 32))
	at = l1
	F = l4
	g = b
	G = 0
	bn = -1
aj:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if J != 0 {
		goto ak
	}
	b9 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(b9)
	e = F
	k = G
k:
	bo = bn + 1
	if l2 != bo {
		at = at + 4
		F = e
		g = g + 2
		G = k
		bn = bo
		goto aj
	}
	K = ao - k
	if K == 0 {
		goto a
	}
	au = l2 + 1
	cc = base.I32_div_u_s(e, K)
	if u(cc) <= u(bm) {
		aw = e
		s = K
		bt = k
		goto al
	}
	cd = base.I32_div_u_s(e*3, K<<1)
	L = b
	N = e
	av = l1
	bp = au
	O = k
am:
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if ce != 65534 {
		P = N
		r = O
		goto l
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if u(cd) < u(bq) {
		P = N
		r = O
		goto l
	}
	br = 1
	*H(p.Add(a, u(L))) = h(br)
	P = N - bq
	r = O + br
l:
	bs = bp + -1
	if bs != 0 {
		L = L + 2
		N = P
		av = av + 4
		bp = bs
		O = r
		goto am
	}
	aw = P
	s = ao - r
	bt = r
al:
	if bt != au {
		goto an
	}
	ax = 0
	ay = ax
	az = l1
	t = ax
	bu = ax
ao:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	cf = base.B2i32(u(t) < u(Q))
	if u(t) < u(Q) {
		goto ap
	}
	bv = t
aq:
	if u(t) < u(Q) {
		goto ar
	}
	aA = bu
as:
	bw = ay + 1
	if au != bw {
		ay = bw
		az = az + 4
		t = bv
		bu = aA
		goto ao
	}
	bx = b + aA<<1
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 2))))
	ch = cg + s
	*H(p.Add(a, u(bx))) = h(ch)
a:
	V = c
	goto c
ac:
	bc = ba
	goto ad
ae:
	an = -1
	goto af
ah:
	if !(u(bd) < u(C)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(an)
		q = z + -1
		as = A
		E = B
		goto j
	}
	bV = co * base.I64_extend_i32_u(C)
	X = j(v(bV) >> (uint(f) % 64))
	if v(X) <= 7 {
		goto at
	}
	ar = base.I32_wrap_i64(X)
au:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(ar)
	bf = 65535
	o = ar & bf
	D = A & bf
	b8 = base.B2i32(u(D) < u(o))
	if u(D) < u(o) {
		goto av
	}
	bg = D
aw:
	if u(D) < u(o) {
		goto ax
	}
	bh = B
ay:
	q = z - o
	as = bg
	E = bh
	goto j
at:
	be = base.I32_wrap_i64(X)
	cp = j(*U(p.Add(a, base.MemoryEA(m, v(u(be<<2)), 14726016, 4))))
	ar = base.B2i32(v(cp<<(uint(f+-20)%64)) < v(bV-X<<(uint(f)%64))) + be
	goto au
av:
	bg = o
	goto aw
ax:
	bh = aq
	goto ay
ai:
	cl = bl + q
	*H(p.Add(a, u(bk))) = h(cl)
	goto a
ak:
	if u(bd) < u(J) {
		goto az
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(an)
aA:
	e = F - J
	k = G + 1
	goto k
az:
	if !(u(bm) < u(J)) {
		ca = 1
		*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(ca)
		goto aA
	}
	cb = 65534
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(cb)
	e = F
	k = G
	goto k
an:
	if aw != 0 {
		goto aB
	}
	if s == 0 {
		goto a
	}
	R = 0
	aB = s
aC:
	by = 1
	bz = b + R<<(uint(by)%32)
	bA = i(*T(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 2))))
	if bA < by {
		aC = aB
		goto aD
	}
	ci = bA + 1
	*H(p.Add(a, u(bz))) = h(ci)
	aC = aB + -1
aD:
	if R == l2 {
		goto aE
	}
	bB = R + 1
aF:
	if aC != 0 {
		R = bB
		aB = aC
		goto aC
	}
	goto a
ap:
	bv = Q
	goto aq
ar:
	aA = ay
	goto as
aB:
	aI = -1
	bW = aI<<(uint(f+aI)%64) ^ aI
	cq = base.I64_div_u_s(base.I64_extend_i32_u(s)<<(uint(f)%64)+bW, base.I64_extend_i32_u(aw))
	S = b
	bC = 0
	aD = l1
	Y = bW
aG:
	cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if cj != 65534 {
		b0 = Y
		goto m
	}
	bX = j(v(Y) >> (uint(f) % 64))
	cr = j(*U(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))))
	bY = cq*cr + Y
	bZ = j(v(bY) >> (uint(f) % 64))
	if bX != bZ {
		goto aH
	}
	W = -1
	goto h
aE:
	bB = 0
	goto aF
m:
	bD = bC + 1
	if u(bD) <= u(l2) {
		S = S + 2
		bC = bD
		aD = aD + 4
		Y = b0
		goto aG
	}
	goto a
aH:
	ck = base.I32_wrap_i64(bZ) - base.I32_wrap_i64(bX)
	*H(p.Add(a, u(S))) = h(ck)
	b0 = bY
	goto m
S:
	if !(5 <= u(d)) {
		aE = -1
		goto i
	}
	bF = 3
	if l2 != 0 {
		goto aI
	}
	bG = 512
aJ:
	cm = Fn65805(m, b+112, bE, b, l2, d, base.B2i32(u(bG) <= u(bE)))
	a = m.M
	aE = cm
	goto i
aI:
	bG = i(u((l2+1)*d+6)>>(uint(bF)%32)) + bF
	goto aJ
T:
	bJ = bI
	goto U
W:
	bO = 1
	goto X
Y:
	bP = bO
	goto Z
}
func Fn66267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, f, g, z, A, k, C, l, n, d, D, e, E, F, G, H i
	var ag, ah, K, L, o, q, r, N, O, P, Q, R, c, s, S, T i
	var U, ai, V, t, W, aj, w, X, x, ak, Y, Z, h, aa, ab, ac i
	var y, al, ad, ae, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	f = 24
	g = l0 + af*f
	z = *I(p.Add(a, u(l0)))
	A = i(*B(p.Add(a, v(u(l0))+4)))
	k = z + A*f
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aq
	C = 16
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(k+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+f)), 0, 8))) = as
	l = l2 + 8
	n = l1 + -1
	if n == 0 {
		K = z
		L = A
	} else {
		d = g + 32
		D = n * 24
		e = l
		for {
			at = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = at
			E = 16
			au = *J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = au
			F = 8
			av = *J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = av
			G = 24
			H = D + -24
			if H != 0 {
				d = d + G
				D = H
				e = e + G
				continue
			}
			break
			break
		}
		ag = i(*B(p.Add(a, v(u(l0))+4)))
		ah = *I(p.Add(a, u(l0)))
		K = ah
		L = ag
	}
	o = 24
	q = K + L*o
	r = l + n*o
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aw
	N = 16
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(r+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+o)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+N)), 0, 8))) = ay
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if O == l1 {
	} else {
		P = 24
		Q = l1 * P
		R = O * P
		c = l
		for {
			s = c + Q
			az = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
			S = 16
			aA = *J(p.Add(a, base.MemoryEA(m, v(u(s+S)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 8))) = aA
			T = 8
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(s+T)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8))) = aB
			U = R + -24
			if Q != U {
				R = U
				c = c + 24
				continue
			}
			break
			break
		}
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if ai != 0 {
	} else {
		if l1 == 0 {
		} else {
			V = 248
			t = l2 + V
			W = 0
			for {
				aj = i(*B(p.Add(a, v(u(l0))+6)))
				w = W + 1
				X = aj + w
				x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0+V+X&255<<2)), 0, 4))) = x
				*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = l0
				*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(X)
				if l1 != w {
					t = t + 4
					W = w
					continue
				}
				break
				break
			}
		}
		ak = i(*B(p.Add(a, v(u(l2))+6)))
		if u(ak) < u(l1) {
		} else {
			Y = l2 + 248
			Z = 0
			h = Z
			aa = Z
			for {
				ab = 2
				ac = 255
				y = *I(p.Add(a, base.MemoryEA(m, v(u(Y+(h+l1)&ac<<(uint(ab)%32))), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(Y+aa<<(uint(ab)%32))), 0, 4))) = y
				*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
				*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(h)
				al = i(*B(p.Add(a, v(u(l2))+6)))
				ad = h + 1
				ae = ad & ac
				if ae <= al-l1 {
					h = ad
					aa = ae
					continue
				}
				break
				break
			}
		}
	}
	am = i(*B(p.Add(a, v(u(l0))+6)))
	an = am + l1
	*B(p.Add(a, v(u(l0))+6)) = b(an)
	ao = i(*B(p.Add(a, v(u(l2))+6)))
	ap = ao - l1
	*B(p.Add(a, v(u(l2))+6)) = b(ap)
	return
}
